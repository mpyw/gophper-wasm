//go:build !arm64 && !amd64

package p147

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p146"
	"unsafe"
)

func Fn191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, f, l, n, o, g, c, p, q, r, s int32
	var d, t int32
	var u, v, w int64
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9566(m, i, f, 8711470, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l != -1 {
		goto e
	}
f:
	m.G0 = b + 48
	return
c:
	f = l0 + e
	goto d
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto g
	}
	u = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	v = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	w = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	Fn343(m, c, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto f
g:
	p = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn151(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn371(m *base.Module, l0 int32) {
	a := m.M
	var aS, aT, b, aU, q, aV, aW, aX, Q, R, aY, aZ, a0, a1, k, l int32
	var n, e, S, T, U, V, W, X, s, Y, Z, t, aa, ab, u, ac int32
	var ad, ae, af, v, w, x, y, ag, ah, z, ai, aj, ak, c, al, A int32
	var am, a2, a3, a4, a5, a6, a7, an, B, C, ao, a8, f, a9, ba, bb int32
	var bc, o, p, g, ap, aq, ar, as, at, au, D, av, aw, E, ax, ay int32
	var F, az, aA, aB, aC, G, H, I, J, aD, aE, K, aF, aG, aH, d int32
	var aI, L, aJ, bd, be, bf, bg, bh, bi, aK, N, O, aL, bj, h, bk int32
	var bl, bm, bn, aM, bo, bp, bq, br, bs, bt, bu, bv, aN, bw, P, r int32
	var j, bx, aO, aP, aQ, by, aR, bz, bA, bB, bC, bD, i, bE int32
	_, _, _ = bb, bm, bz
	aS = m.G0
	m.G0 = aS - 32
	aT = m.G0
	if aT < 0 {
		goto o
	}
	if l0 != 0 {
		goto p
	}
q:
	bE = m.G0
	m.G0 = bE + 32
	return
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b = l0
r:
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU != 0 {
		goto s
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch a1 - 2 {
	case 0:
		goto t
	case 1, 8, 12, 14, 16:
		goto f
	default:
	case 3, 10:
		goto d
	case 15:
		goto u
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn371(m, bs)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn371(m, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
d:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12516(m, b)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if P == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if r != 0 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bC != 9 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
k:
	Fn373(m, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	i = aN
e:
	if i != 0 {
		b = i
		goto r
	}
	goto q
s:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12516(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aW != 1 {
		i = q
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if Q == 0 {
		i = q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if R != 0 {
		goto y
	}
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn12548(m, aZ, b)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		i = q
		goto e
	}
a:
	return
y:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(R)+24)))
	if aY&254 != 0 {
		i = q
		goto e
	}
	goto z
f:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn371(m, bq)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto d
t:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aM == 0 {
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bo != 2 {
		goto f
	}
	Fn12623(m, aM, b)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	goto f
u:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = 0
	if l == e {
		f = e
		goto b
	}
	if n == 0 {
		f = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if S == 0 {
		f = e
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	U = base.I32_rotl(T, int32(15))
	V = T ^ 15104
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W != 0 {
		goto A
	}
	u = V
	ac = U
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	ae = u * 81
	af = 7
	v = 5
	w = base.I32_rotl(ae+base.I32_rotl(ac+u*9, af)*v, af) * v
	x = w ^ ae + base.I32_rotl(w, int32(14))
	y = x ^ w + base.I32_rotl(x, int32(26))
	ag = y ^ x + base.I32_rotl(y, v)
	ah = ag ^ y + base.I32_rotl(ag, int32(24))
	z = S - 1
	ai = ah & z
	aj = ad + ai*20
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		f = e
		goto b
	}
	c = aj
	al = ak
	A = 0
C:
	if al != ah|-2147483648 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if a2 == 0 {
		goto h
	}
	if n != am {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a3 != 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 == 0 {
		goto l
	}
h:
	a5 = Fn28015(m, am, n)
	a = m.M
	if a5 != 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 != 0 {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a7 == 0 {
		goto l
	}
g:
	an = A + (ai + 1)
	if an&z != 0 {
		goto D
	}
	B = ad
E:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 0 {
		f = e
		goto b
	}
	ao = A + 1
	if uint32(ao) <= uint32((an-C)&z) {
		c = B
		al = C
		A = ao
		goto C
	}
	f = e
b:
	if f == b {
		goto F
	}
G:
	o = *(*int32)(unsafe.Add(a, uint32(k)+60))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = 0
	if o == g {
		h = g
		goto c
	}
	if p == 0 {
		h = g
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if ap == 0 {
		h = g
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ar = base.I32_rotl(aq, int32(15))
	as = aq ^ 15104
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if at != 0 {
		goto H
	}
	F = as
	az = ar
I:
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = F * 81
	aC = 7
	G = 5
	H = base.I32_rotl(aB+base.I32_rotl(az+F*9, aC)*G, aC) * G
	I = H ^ aB + base.I32_rotl(H, int32(14))
	J = I ^ H + base.I32_rotl(I, int32(26))
	aD = J ^ I + base.I32_rotl(J, G)
	aE = aD ^ J + base.I32_rotl(aD, int32(24))
	K = ap - 1
	aF = aE & K
	aG = aA + aF*20
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		h = g
		goto c
	}
	d = aG
	aI = aH
	L = 0
J:
	if aI != aE|-2147483648 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if bd == 0 {
		goto j
	}
	if p != aJ {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if be != 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bf == 0 {
		goto m
	}
j:
	bg = Fn28015(m, aJ, p)
	a = m.M
	if bg != 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bh != 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bi == 0 {
		goto m
	}
i:
	aK = L + (aF + 1)
	if aK&K != 0 {
		goto K
	}
	N = aA
L:
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		h = g
		goto c
	}
	aL = L + 1
	if uint32(aL) <= uint32((aK-O)&K) {
		d = N
		aI = O
		L = aL
		goto J
	}
	h = g
c:
	if h != b {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)+60))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bm = Fn12305(m, bk, bl, 0)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto d
A:
	X = W
	s = n + 1
	Y = V
	Z = U
M:
	t = (Y + X&255) * 9
	aa = base.I32_rotl(t+Z, int32(7)) * 5
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ab != 0 {
		X = ab
		s = s + 1
		Y = t
		Z = aa
		goto M
	}
	u = t
	ac = aa
	goto B
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = a8
	goto b
l:
	goto N
D:
	B = c + 20
	goto E
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = Fn12305(m, a9, ba, 0)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto G
H:
	au = at
	D = p + 1
	av = as
	aw = ar
O:
	E = (av + au&255) * 9
	ax = base.I32_rotl(E+aw, int32(7)) * 5
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ay != 0 {
		au = ay
		D = D + 1
		av = E
		aw = ax
		goto O
	}
	F = E
	az = ax
	goto I
P:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	h = bj
	goto c
m:
	goto P
K:
	N = d + 20
	goto L
v:
	j = *(*int32)(unsafe.Add(a, uint32(r)))
	if j == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aO = bx - 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aO
	if aO != 0 {
		goto n
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP != 0 {
		goto Q
	}
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aQ != 0 {
		goto S
	}
T:
	Fn9443(m, j)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
n:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aR == 0 {
		goto k
	}
	bz = Fn372(m, aR)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	Fn373(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	i = aN
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	goto T
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto x
}
func Fn454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, H, g, I, q, J, e, h, i, r, s, t int32
	var K, n, L, o, N, u, O, v, w, P, d, x, Q, j, R, S int32
	var y, T, p, U, V, z, A, c, f, W, B, X, Y, Z, aa, k int32
	var ab, C, l, ac, ad int32
	D = m.G0
	b = D - 16
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	F = Fn9565(m, E, 8580701, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn9490(m, H+1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = J
	h = g
	i = 0
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch r {
	case 0:
		goto g
	default:
	case 10, 13:
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(r)
	s = 1
	e = e + s
	h = h + s
	goto d
b:
	m.G0 = b + 16
	return
a:
	return
c:
	if g != 0 {
		goto i
	}
e:
	if l == 0 {
		goto b
	}
	Fn14272(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	if q == i {
		goto k
	}
	o = Fn17024(m, g, q-i)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if o == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(V)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	if 2 <= uint32(c) {
		goto m
	}
	if c == 0 {
		goto n
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aa = *(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[1])))
	k = aa
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ab = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ab&64 != 0 {
		goto o
	}
	C = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	l = o
	goto c
g:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(K)
	goto j
h:
	t = 1
	e = e + t
	i = i + t
	goto d
k:
	n = 0
	Fn8929(m, n, 2, 9130274, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = n
	goto c
l:
	u = Fn15016(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != 0 {
		goto q
	}
r:
	p = 0
	Fn8929(m, p, 2, 9130251, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = p
	goto c
q:
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if v == 0 {
		goto s
	}
	d = v
t:
	x = u
u:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+64))
	j = base.I32_rem_s(Q+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = j
	R = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if R == j {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(d+j<<2))) = x
	y = Fn15016(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if y != 0 {
		x = y
		goto u
	}
	goto r
s:
	w = Fn9519(m, 1, 72)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = w
	d = w
	goto t
v:
	S = base.I32_rem_s(base.I32_extend8_s(j+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = S
	goto w
m:
	f = Fn9493(m, c, 1, 24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	B = f + 16
	if c != 0 {
		goto x
	}
y:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+B))) = uint8(X)
	k = f
	goto f
x:
	base.MemoryCopy(m, B, A, c)
	goto y
n:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	k = Y
	goto f
o:
	C = 6
	goto p
i:
	Fn9443(m, g)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, Q, g, R, c, w, p, b, h, S, x, T, q, r, y int32
	var z, A, i, B, j, C, U, V, D, W, E, X, F, Y, Z, aa int32
	var G, k, d, s, t, ab, ac, H, ad, ae, I, l, J, K, L, af int32
	var ag, e, f, u, ah, N, ai, v, aj, ak, O, P, al int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto h
	}
	c = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 8 {
		goto i
	}
	D = w
j:
	if D&255 == 6 {
		goto k
	}
	E = Fn9547(m, c, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if E != 0 {
		G = E
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if F == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Fn9530(m, 5, 1, Z+16, 0, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
h:
	Fn9529(m, 1, 3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		return
	}
a:
	return
c:
	s = 0
	if o == 1 {
		goto m
	}
	t = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 6 {
		goto n
	}
	H = Fn9547(m, t, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if H != 0 {
		I = H
		goto f
	}
	Fn9530(m, 9, 2, 0, 4, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
e:
	k = 0
	d = G
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == 0 {
		k = p
		d = n
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if h == b {
		k = p
		d = n
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if S&1 != 0 {
		goto o
	}
	A = h
p:
	i = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(i == b)
	if i == b {
		j = B
		goto d
	}
	if i != 0 {
		A = i
		goto p
	}
	j = B
d:
	C = j
q:
	if C != 0 {
		goto r
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	D = V
	goto j
o:
	x = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if x == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+288))
	q = T
	r = x - 1
t:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = base.B2i32(y == b)
	if y == b {
		j = z
		goto d
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto t
	}
	j = z
	goto d
s:
	C = 0
	goto q
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	k = U
	d = n
	goto c
k:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	G = W
	goto e
l:
	Fn9530(m, 9, 1, 0, 34, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
b:
	u = Fn521(m, k, d, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if u == 0 {
		goto u
	}
	v = Fn523(m, u, f, e, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if v != 0 {
		goto v
	}
	P = 2
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	if d != 0 {
		goto x
	}
g:
	return
m:
	e = s
	f = 9202537
	goto b
f:
	l = I + 16
	if o != 3 {
		e = s
		f = l
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == 3 {
		goto y
	}
	if J == 2 {
		e = s
		f = l
		goto b
	}
	K = l0 + 80
	L = Fn9550(m, K, 3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if L == 2 {
		goto z
	}
	e = base.B2i32(L != 0)
	f = l
	goto b
n:
	ac = *(*int32)(unsafe.Add(a, uint32(t)))
	I = ac
	goto f
y:
	e = 1
	f = l
	goto b
z:
	Fn9530(m, 9, 3, 0, 2, K)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
u:
	N = 0
	Fn8929(m, N, 2, 8898850, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ak&64 != 0 {
		goto A
	}
	O = 262
B:
	P = O
	goto w
A:
	O = 6
	goto B
x:
	Fn17095(m, u)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, z, b, l, A, B, c, C, i, j, D, d, E, F, q, k int32
	var r, e, G, h, s, t, H, u, I, v, n, w, o, x, y, f int32
	var J, K, L, N, O, p, P, Q, R int32
	g = 0
	z = m.G0
	b = z - 192
	m.G0 = b
	l = Fn1484(m, b+24, b, l2, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	B = m.G0
	c = B - 48
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = C
	j = g
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn2968(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	if j != 0 {
		goto g
	}
h:
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if F == 1 {
		goto i
	}
j:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 8
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == k {
		f = g
		goto b
	}
	e = r
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if G == 1 {
		goto k
	}
l:
	if e == l0 {
		f = g
		goto b
	}
	o = e
m:
	x = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if x != 0 {
		e = x
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != l0 {
		o = y
		goto m
	}
	f = g
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2966(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2966(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	m.G0 = c + 48
	switch f {
	case 0, 19:
		p = 0
		goto d
	default:
	}
	Fn9538(m, 1, 8584925, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	p = f
d:
	Fn3038(m, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn1661(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn3014(m, b+24)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		m.G0 = b + 192
		return p
	}
a:
	return 0
e:
	p = 1
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = d
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if q != 0 {
		i = q
		j = d
		goto f
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1122
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = e
	t = s
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	u = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if u != 0 {
		t = u
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n != 0 {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w != 0 {
		e = w
		goto c
	}
	goto l
o:
	if n == 19 {
		f = g
		goto b
	}
	f = n
	goto b
}
func Fn1927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, q, G, d, H, e, c, I, J, f, K, r, L, i int32
	var j, s, t, u, g, v, h, w, N, k, O, l, P, Q, R, S int32
	var x, T, U, V, n, W, X, Y, Z, y, aa, o, ab, ac, z, ad int32
	var ae, A, af, p, ag, B, ah, ai, C, aj, ak, D, al, am, an, ao int32
	var ap int32
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 5 {
		goto h
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto i
	}
	k = c
j:
	if k != 0 {
		goto k
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	q = 5
	Fn9529(m, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
e:
	n = l0 + 80
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if W == 4 {
		goto l
	}
	Y = Fn9553(m, n, b+8, 3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto f
	}
	y = 0
	Fn9530(m, 9, 3, y, y, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, U+16, 0, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
c:
	l = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto m
	}
	R = Fn9553(m, l, b+12, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	x = 0
	Fn9530(m, 9, 2, x, x, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	if c == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if f == c {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if K&1 != 0 {
		goto n
	}
	u = f
o:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == c)
	if g == c {
		h = v
		goto d
	}
	if g != 0 {
		u = g
		goto o
	}
	h = v
d:
	w = h
p:
	if w != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	k = N
	goto j
n:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = L
	j = r - 1
r:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = base.B2i32(s == c)
	if s == c {
		h = t
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto r
	}
	h = t
	goto d
q:
	w = 0
	goto p
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	goto e
f:
	o = l0 + 96
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ab == 4 {
		goto s
	}
	z = 4
	ad = Fn9553(m, o, b+z, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	A = 0
	Fn9530(m, 9, 4, A, A, o)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
l:
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = X
	goto f
g:
	p = l0 + 112
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ag == 4 {
		goto t
	}
	ah = Fn9553(m, p, b, 5)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	D = ak
v:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(al-8)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn2133(m, am, an, ao, ap, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
s:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	goto g
t:
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	D = B
	goto v
u:
	C = 0
	Fn9530(m, 9, 5, C, C, p)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1950(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, Y, y, Z, e, aa, f, c, ab, ac, g, ad, z, ae, l int32
	var n, A, B, C, h, D, i, E, af, o, ag, p, ah, ai, aj, ak int32
	var F, al, am, an, q, ao, ap, aq, ar, G, as, r, at, au, H, av int32
	var aw, I, ax, s, ay, J, az, aA, K, aB, aC, t, aD, d, L, N int32
	var O, P, u, aE, j, Q, R, v, aF, k, S, T, w, U, V, x int32
	var W int32
	X = m.G0
	b = X - 16
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != 5 {
		goto h
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ab == 8 {
		goto i
	}
	o = c
j:
	if o != 0 {
		goto k
	}
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
h:
	y = 5
	Fn9529(m, y, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		goto b
	}
a:
	return
e:
	q = l0 + 80
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ao == 4 {
		goto l
	}
	aq = Fn9553(m, q, b+8, 3)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto f
	}
	G = 0
	Fn9530(m, 9, 3, G, G, q)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
k:
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, am+16, 0, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
c:
	p = l0 - -64
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ah == 4 {
		goto m
	}
	aj = Fn9553(m, p, b+12, 2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	F = 0
	Fn9530(m, 9, 2, F, F, p)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
i:
	if c == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if g == c {
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ad&1 != 0 {
		goto n
	}
	C = g
o:
	h = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(h == c)
	if h == c {
		i = D
		goto d
	}
	if h != 0 {
		C = h
		goto o
	}
	i = D
d:
	E = i
p:
	if E != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	o = af
	goto j
n:
	z = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if z == 0 {
		goto q
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+288))
	l = ae
	n = z - 1
r:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	B = base.B2i32(A == c)
	if A == c {
		i = B
		goto d
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto r
	}
	i = B
	goto d
q:
	E = 0
	goto p
m:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai
	goto e
f:
	r = l0 + 96
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if at == 4 {
		goto s
	}
	H = 4
	av = Fn9553(m, r, b+H, H)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto g
	}
	I = 0
	Fn9530(m, 9, 4, I, I, r)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
l:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	goto f
g:
	s = l0 + 112
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ay == 4 {
		goto t
	}
	az = Fn9553(m, s, b, 5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	t = aC
v:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(aD-8)))
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = 0
	if P < t {
		goto w
	}
	u = P
x:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = aE - 1
	if u < j {
		goto y
	}
	Q = j
z:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6]))) = Q
	R = 0
	if R < O {
		goto A
	}
	v = R
B:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aF - 1
	if v < k {
		goto C
	}
	S = k
D:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7]))) = S
	T = 0
	if T < N {
		goto E
	}
	w = T
F:
	if w < j {
		goto G
	}
	U = j
H:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))) = U
	V = 0
	if V < L {
		goto I
	}
	x = V
J:
	if x < k {
		goto K
	}
	W = k
L:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
s:
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	goto g
t:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	t = J
	goto v
u:
	K = 0
	Fn9530(m, 9, 5, K, K, s)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
w:
	u = t
	goto x
y:
	Q = u
	goto z
A:
	v = O
	goto B
C:
	S = v
	goto D
E:
	w = N
	goto F
G:
	U = w
	goto H
I:
	x = L
	goto J
K:
	W = x
	goto L
}
func Fn2579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, P, b, Q, g, s, R, h, S, T, t, U, V, e, i, u int32
	var v, w, W, x, y, d, j, z, A, X, B, k, l, n, f, o int32
	var C, Y, Z, p, q, r, D, E, F, G, aa, H, ab, I, J, K int32
	var L, N, O, ac, ad, ae, af, ag, ah, ai int32
	c = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	Fn2376(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto j
	}
	h = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 4 {
		goto k
	}
	t = 1
	U = Fn9553(m, h, b+12, t)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	p = h
	q = 0
	r = t
d:
	D = 9
	E = p
	F = q
	G = r
l:
	Fn9530(m, D, G, 0, F, E)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn9538(m, 1, 9072638, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	ac = Fn24775(m, L, N, O, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, _consts[10])) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < af {
		goto m
	}
	Fn2430(m, ac, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	L = J
	N = K
	O = b + 4
	goto f
n:
	if n != 0 {
		L = o
		N = f
		O = 0
		goto f
	}
	I = l
	J = o
	K = f
	goto g
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2 < uint32(H) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = ab
	J = H
	K = d
	goto g
j:
	s = 1
	Fn9529(m, s, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = s
	E = c
	F = 0
	G = c
	goto l
c:
	e = 1
	if g == e {
		l = l0
		n = e
		f = c
		goto h
	}
	i = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u != 6 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x == 0 {
		d = c
		goto i
	}
	y = x
q:
	d = y + 16
i:
	if g != 3 {
		l = l0
		n = e
		f = d
		goto h
	}
	j = l0 + 80
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 4 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	B = 0
	k = X
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = k
	n = B
	f = d
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(o) <= 2 {
		goto n
	}
	goto e
k:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	goto c
t:
	C = 3
	Y = Fn9553(m, j, b+8, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto o
	}
	p = j
	q = A
	r = C
	goto d
p:
	if u == 1 {
		d = c
		goto i
	}
	v = 2
	w = Fn9547(m, i, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if w != 0 {
		y = w
		goto q
	}
	p = i
	q = 5
	r = v
	goto d
r:
	A = 1
	if z != A {
		goto t
	}
	B = e
	k = 0
	goto s
m:
	Fn2377(m, 0, 8660922)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, A, b, B, l, C, n, D, e, E, o, p, F, q, G, f int32
	var r, s, H, g, h, i, j, I, k, t, u, J, K, v, w, L int32
	var N, O, P, Q, R, c, S, x, T, U, y, V, W, X, z, Y int32
	var Z, aa, ab, ac, ad int32
	_, _ = L, Y
	d = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2376(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if C != l {
		goto f
	}
	e = l1 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if E != 6 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != 0 {
		f = q
		goto e
	}
	G = *(*int32)(unsafe.Add(a, 12))
	k = G
	t = 0
h:
	if k != 0 {
		goto i
	}
	u = Fn2387(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn28022(m, u)
	a = m.M
	v = K
	w = u
j:
	if 157 <= uint32(v) {
		goto k
	}
	c = Fn2788(m, w, l0, b+28, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == -1 {
		goto l
	}
	if c != 0 {
		goto m
	}
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Y = Fn11852(m, b+24, 0, 8568560, b+16)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2381(m, 0, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9443(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9530(m, h, g, 0, j, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
f:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	h = l
	i = d
	j = d
	goto c
e:
	r = 16
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	H = Fn28022(m, f+r)
	a = m.M
	if s == H {
		k = s
		t = f
		goto h
	}
	g = 1
	h = 9
	i = e
	j = r
	goto c
g:
	o = 1
	p = Fn9547(m, e, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto e
	}
	g = o
	h = 9
	i = e
	j = 16
	goto c
i:
	v = k
	w = t + 16
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = 156
	L = Fn11852(m, b+20, 0, 8518154, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2381(m, 1, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9443(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto b
l:
	if c == 0 {
		goto d
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if T&64 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	y = U - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 6
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if X&64 != 0 {
		goto n
	}
	z = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = z
	goto b
n:
	z = 6
	goto o
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, D, E, F, c, G, H, r, s, e, I, b, J, j, K, L int32
	var k, l, d, g, N, t, u, O, v, P, n, Q, f, o, R, S int32
	var T, U, w, V, W, X, Y, Z, aa, p, x, ab, ac, ad, y, h int32
	var q, ae, z, af, ag, ah, A, ai, aj, ak, al, i, B, am int32
	_ = S
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	c = Fn3322(m, E, F, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = H
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if r != 0 {
		goto l
	}
	ai = Fn3477(m, l0, c, l1, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		i = c
		goto b
	}
c:
	ak = Fn3324(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = ak
b:
	B = i
m:
	am = m.G0
	m.G0 = am + 32
	return B
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	B = 0
	goto m
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)+64))
	if s == 0 {
		i = c
		goto b
	}
	e = s
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b = Fn3123(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	j = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	k = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if k == j {
		q = j
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		q = j
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(g)+80))
	t = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if t != 0 {
		goto o
	}
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v != 0 {
		f = v
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+84))
	n = Fn2987(m, P, 8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	if n != 0 {
		f = n
		goto f
	}
	h = 2
d:
	q = h
e:
	if q != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if z != 0 {
		goto q
	}
g:
	Fn3142(m, c, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if A != 0 {
		e = A
		goto n
	}
	i = c
	goto b
h:
	h = y
	goto d
o:
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, b, l, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if u != 0 {
		y = u
		goto h
	}
	goto p
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if uint32(d) < uint32(V) {
		p = o
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+88))
	X = Fn2998(m, f, W, d+1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		h = 2
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	p = aa
i:
	if d != 0 {
		goto s
	}
t:
	x = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*uint8)(unsafe.Add(a, uint32(ac+d))) = uint8(x)
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = d
	y = x
	goto h
r:
	R = *(*int32)(unsafe.Add(a, uint32(g)+88))
	S = Fn2995(m, f, R, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	w = *(*int32)(unsafe.Add(a, uint32(U)))
	if w != 0 {
		p = w
		goto i
	}
	h = 2
	goto d
s:
	base.MemoryCopy(m, p, l, d)
	goto t
q:
	af = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto c
	}
	goto g
	goto g
}
func Fn3505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, A, B, b, C, D, E, F, p, G, H, I, h, q, J, K int32
	var L, N, O, P, Q, R, S, e, i, f, j, T, v, w, x, k int32
	var l, U, V, W, X, c, Y, Z, aa, ab, r, ac, ad, ae, n, s int32
	var af, y, d, ag, ah, ai, aj, t, ak, al, am, o, u, an, z int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if A&1 != 0 {
		goto e
	}
	switch g - 2 {
	case 0:
		goto f
	case 1:
		goto c
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	if g == 101 {
		goto i
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn3322(m, X, 101, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = Fn2956(m, ab, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if r != 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if s != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = c
m:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = c
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
n:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = y
	return y
i:
	d = Fn3476(m, l0, l1, 2)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = Fn2956(m, aj, d)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if t != 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if u != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = d
r:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = d
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+43)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	return z
e:
	switch g - 97 {
	case 0, 4:
		goto s
	case 1, 2, 3:
		goto d
	default:
	}
	if 2 <= uint32(g-31) {
		goto d
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn3322(m, B, 101, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = Fn2956(m, F, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if p != 0 {
		goto u
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if q != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2617
	goto n
d:
	Fn3472(m, l0, l1, 7)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		return 1
	}
a:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+144)) = 3
	return 1
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = p
	if p == 0 {
		goto x
	}
y:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+144)) = 3
	return 1
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto y
v:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = b
	goto w
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(i) <= uint32(e) {
		goto z
	}
	f = e
	j = e
A:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = T - 9
	if 23 < uint32(v) {
		goto B
	}
	if int32(1)<<(uint(v)%32)&8388627 == 0 {
		goto C
	}
	w = 1
	x = f + w
	if x != i {
		f = x
		j = j + w
		goto A
	}
	k = i
	l = i
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = U + (k - e)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if V != W {
		goto c
	}
	return 1
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = Fn3481(m, l0, l1, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if Q == 0 {
		goto E
	}
F:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(S)+144)) = 3
	return 1
h:
	Fn3472(m, l0, l1, 6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 1
D:
	return 1
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto F
z:
	k = e
	l = e
	goto b
B:
	k = j
	l = f
	goto b
C:
	k = j
	l = f
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+144)) = 3
	return 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	if r == 0 {
		goto G
	}
H:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ae)+144)) = 3
	return 1
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto H
l:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ai)+144)) = 3
	return 1
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = t
	if t == 0 {
		goto I
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(am)+144)) = 3
	return 1
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto J
q:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
	goto r
}
func Fn3674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, B, b, k, l, C, g, D, E, n, o, F, h, p, i, q int32
	var r, s, G, t, u, v, w, x, y, z, H, I, d, J, A, e int32
	var K, L, N, O, P, Q, R, j, f int32
	c = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto f
	}
	g = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	n = 1
	o = Fn9547(m, g, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto e
	}
	t = g
	u = n
	v = 4
h:
	w = 9
	x = t
	y = v
	z = u
i:
	Fn9530(m, w, z, 0, y, x)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
c:
	if p == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	A = -2
	e = Fn3621(m, d, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		f = A
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	switch L + 1 {
	case 0, 1, 2, 3, 4, 5, 6, 27, 28, 42, 43, 44, 45, 46, 80, 81, 82:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)+32))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+44, b+40, b+16, 5, b+12)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 <= j {
		goto m
	}
	f = j
d:
	if f == -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	d = I
	goto c
f:
	l = 1
	Fn9529(m, l, 2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		w = l
		x = c
		y = c
		z = c
		goto i
	}
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k == 1 {
		d = c
		goto c
	}
	i = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 6 {
		goto n
	}
	if q == 1 {
		d = c
		goto c
	}
	r = 2
	s = Fn9547(m, i, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto c
	}
	t = i
	u = r
	v = 5
	goto h
g:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	h = E
	goto e
j:
	Fn9543(m, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	Fn11882(m, 8763690, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = A
	goto d
l:
	f = -1
	goto d
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, q, d, g, b, h, p, k, r, s, t, u, v, w, x, l int32
	var y, z, A, B, C, n, e, c, o, i, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = j + q
	if q == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	g = l2
	b = j
i:
	h = b + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = base.I32_extend8_s(p)
	if 0 <= k {
		e = p
		c = h
		goto a
	}
	if 93 < uint32((k+95)&255) {
		goto d
	}
	if uint32(d) <= uint32(h) {
		goto d
	}
	r = b + 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((s+95)&255) {
		goto e
	}
	t = p*94 + s - 15134
	if 7968 < uint32(t) {
		goto e
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[11]))))
	if u != 0 {
		goto j
	}
	v = -1
k:
	e = v
	c = r
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	o = g + 4
	if uint32(d) <= uint32(c) {
		i = o
		f = c
		goto b
	}
	if uint32(o) < uint32(l2+l3<<2) {
		g = o
		b = c
		goto i
	}
	i = o
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = d - f
	return (i - l2) >> 2
g:
	i = l2
	f = j
	goto b
h:
	i = l2
	f = j
	goto b
e:
	e = -1
	c = r
	goto a
d:
	if k != -114 {
		goto f
	}
	if uint32(d) <= uint32(h) {
		goto f
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 63 <= uint32((w+95)&255) {
		goto l
	}
	x = w + 65216
m:
	e = x
	c = b + 2
	goto a
j:
	v = u
	goto k
f:
	l = -1
	if k != -113 {
		e = l
		c = h
		goto a
	}
	if 2 <= d-h {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	i = g + 4
	f = d
	goto b
l:
	x = -1
	goto m
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 93 < uint32((y+95)&255) {
		n = l
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 93 < uint32((z+95)&255) {
		n = l
		goto c
	}
	A = z*94 + y - 15134
	if 7371 < uint32(A) {
		n = l
		goto c
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[12]))))
	if B != 0 {
		goto o
	}
	C = -1
p:
	n = C
c:
	e = n
	c = b + 3
	goto a
o:
	C = B
	goto p
}
func Fn3791(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, l, g, c, v, w, h, n, o, p, d, x, y, z, A int32
	var B, C, D, E, F, G, H, I, J, K, L, N, q, e, f, r int32
	var O, P, Q, R, S, T, U, V, W, i, j, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, k, s, aj, ak, al, b, am int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g != 1 {
		i = g
		goto d
	}
	if 25 < uint32(l) {
		i = g
		goto d
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[13]))))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	switch w - 30 {
	case 0:
		goto g
	default:
	case 7:
		goto h
	}
	d = -1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 27, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		b = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, 36, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		b = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 40, F)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H < 0 {
		b = d
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, 81, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L < 0 {
		b = d
		goto b
	}
	q = 127
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 512
	e = int32(uint32(c)>>8) & q
	f = c & q
c:
	r = -1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, e, O)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		b = r
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U < 0 {
		b = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = W
d:
	if i&65280 != 0 {
		goto i
	}
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == k {
		b = k
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ak = m.T0[s].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = ak
b:
	am = m.G0
	m.G0 = am + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	p = 128
	e = int32(uint32(c)>>8) | p
	f = c&127 | p
	goto c
h:
	h = c & 255
	n = 1
	o = (int32(uint32(c)>>8)-n)>>(uint(n)%32) + 113
	if c&256 != 0 {
		e = o
		f = h - base.B2i32(uint32(h) < 96) + 32
		goto c
	}
	e = o
	f = h + 126
	goto c
a:
	return 0
i:
	j = -1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, 27, X)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z < 0 {
		b = j
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, 40, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		b = j
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, 66, af)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah < 0 {
		b = j
		goto b
	}
	goto e
	goto e
}
func Fn3909(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, g, c, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, b, at int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = -1
	switch g - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	b = 0
a:
	at = m.G0
	m.G0 = at + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&63)+uint32(_consts[14]))))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, aa, ab)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad < 0 {
		b = c
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&63)+uint32(_consts[14]))))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, af, ag)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai < 0 {
		b = c
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d&63)+uint32(_consts[14]))))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, ak, al)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an < 0 {
		b = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, 45, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar < 0 {
		b = c
		goto a
	}
	goto c
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>14)&63)+uint32(_consts[14]))))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, B, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E < 0 {
		b = c
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>8)&63)+uint32(_consts[14]))))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J < 0 {
		b = c
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>2)&63)+uint32(_consts[14]))))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, L, N)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P < 0 {
		b = c
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d<<4&48)+uint32(_consts[14]))))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = m.T0[T].(func(*base.Module, int32, int32) int32)(m, R, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if U < 0 {
		b = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, 45, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	if 0 <= Y {
		goto c
	}
	b = c
	goto a
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>10)&63)+uint32(_consts[14]))))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, h, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k < 0 {
		b = c
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>4)&63)+uint32(_consts[14]))))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, n, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d<<2&60)+uint32(_consts[14]))))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v < 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, 45, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if 0 <= z {
		goto c
	}
	b = c
	goto a
b:
	return 0
}
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, q, ad, ae, d, r, af, ag, b, ah, ai, aj, ak, E, F, G int32
	var s, H, I, J, t, K, u, L, v, N, O, e, f, h, P, Q int32
	var R, w, S, T, x, i, U, y, j, k, z, V, W, X, Y, al int32
	var am, an, ao, ap, aq, Z, l, ar, as, at, au, A, av, g, aw, ax int32
	var aa, B, n, ay, ab, C, ac, D, az, aA, aB, aC, o, aD, p, aE int32
	var aF, aG, aH int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+732))
	if ad == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)+724))
	d = ae
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	r = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if r != 0 {
		goto k
	}
l:
	if l1 != 0 {
		goto m
	}
	b = l0 + 32
n:
	if l3 != 0 {
		goto o
	}
p:
	ai = int32(*(*uint16)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ai)
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
q:
	if l4 != 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	Z = aq & 1
	l = Fn28022(m, d)
	a = m.M
	if l == 0 {
		goto t
	}
	g = l - 1
	if 2 <= uint32(g) {
		goto u
	}
	if g != 0 {
		B = 1
		goto d
	}
v:
	C = 0
w:
	ac = C + 2
	D = C + 1
	if Z != 0 {
		goto x
	}
	aB = Fn9490(m, ac)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	o = aB
y:
	if D != 0 {
		goto z
	}
A:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(o+D))) = uint8(aD)
	p = o
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
s:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE == 0 {
		goto B
	}
g:
	return
i:
	d = 9328803
	goto f
j:
	d = 9303208
	goto f
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if af&1 != 0 {
		goto C
	}
	Fn9443(m, r)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto l
C:
	Fn28045(m, r)
	a = m.M
	goto D
a:
	return
m:
	b = l1 + 8
	goto n
E:
	if (l3^b)&3 != 0 {
		goto F
	}
	if l3&3 == 0 {
		e = l3
		f = b
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	if E == 0 {
		goto b
	}
	F = 1
	G = b + F
	s = l3 + F
	if s&3 == 0 {
		goto G
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(H)
	if H == 0 {
		goto b
	}
	I = 2
	J = b + I
	t = l3 + I
	if t&3 == 0 {
		goto H
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K == 0 {
		goto b
	}
	u = 3
	L = b + u
	v = l3 + u
	if v&u == 0 {
		goto I
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
	if N == 0 {
		goto b
	}
	O = 4
	e = l3 + O
	f = b + O
c:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	P = -2139062144
	if (16843008-h|h)&P != P {
		y = e
		j = h
		k = f
		goto h
	}
	Q = e
	R = h
	w = f
J:
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	S = 4
	T = w + S
	x = Q + S
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	U = -2139062144
	if (16843008-i|i)&U == U {
		Q = x
		R = i
		w = T
		goto J
	}
	y = x
	j = i
	k = T
h:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(j)
	if j&255 == 0 {
		goto b
	}
	z = y + 1
	V = k
K:
	W = 1
	X = V + W
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(Y)
	if Y != 0 {
		z = z + W
		V = X
		goto K
	}
b:
	goto q
o:
	ah = Fn28022(m, l3)
	a = m.M
	if uint32(ah) < 6 {
		goto E
	}
	goto p
F:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	y = l3
	j = ak
	k = b
	goto h
G:
	e = s
	f = G
	goto c
H:
	e = t
	f = J
	goto c
I:
	e = v
	f = L
	goto c
r:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if al&1 != 0 {
		goto L
	}
	ao = Fn9499(m, l4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	p = ao
	goto e
L:
	am = Fn9520(m, l4)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	p = am
	goto e
t:
	if Z != 0 {
		goto M
	}
	at = Fn9462(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	A = at
N:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(av)
	p = A
	goto e
M:
	ar = Fn9441(m, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = ar
	goto N
d:
	n = B
O:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(n+d))))
	switch ay - 10 {
	case 0, 3:
		goto P
	default:
		C = n
		goto w
	}
Q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g+d))))
	if ax == 46 {
		goto R
	}
	aa = g
S:
	B = aa
	goto d
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l+d-2))))
	switch aw - 10 {
	case 0, 3:
		goto Q
	default:
		B = g
		goto d
	}
R:
	aa = l - 2
	goto S
P:
	ab = n - 1
	if ab != 0 {
		n = ab
		goto O
	}
	goto v
x:
	az = Fn9441(m, ac)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	o = az
	goto y
z:
	base.MemoryCopy(m, o, d, D)
	goto A
B:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn4329(m, aF, aG, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, q, E, f, F, g, c, G, H, h, I, r, J, l, n int32
	var s, t, u, i, v, j, w, K, o, L, N, O, p, P, Q, R int32
	var S, x, T, U, d, y, V, W, X, Y, z, Z, aa, A, ab, k int32
	var B, ac, ad, e, ae, af, ag, ah, ai, aj, ak, al, C int32
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto g
	}
	g = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[17]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto h
	}
	o = c
i:
	if o == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9530(m, 3, 1, N+16, 0, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	Fn9529(m, 1, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
c:
	if q == 1 {
		goto d
	}
	p = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto k
	}
	R = Fn9553(m, p, b+12, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto d
	}
	x = 0
	Fn9530(m, 9, 2, x, x, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
h:
	if c == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if h == c {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if I&1 != 0 {
		goto l
	}
	u = h
m:
	i = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(i == c)
	if i == c {
		j = v
		goto e
	}
	if i != 0 {
		u = i
		goto m
	}
	j = v
e:
	w = j
n:
	if w != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	o = K
	goto i
l:
	r = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if r == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = J
	n = r - 1
p:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	t = base.B2i32(s == c)
	if s == c {
		j = t
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto p
	}
	j = t
	goto e
o:
	w = 0
	goto n
j:
	Fn9530(m, 9, 1, 0, 18, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
d:
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	d = *(*int32)(unsafe.Add(a, uint32(U-12)))
	if d == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if W < 0 {
		goto r
	}
	if d == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = Y
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z <= Z {
		goto u
	}
	A = 0
	if d == A {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	k = ab
w:
	if k <= 0 {
		goto x
	}
	B = Fn11264(m, k)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	Fn11270(m, B)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	e = A
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = Fn27190(m, d, e, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto z
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = Fn27188(m, d, e, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9589(m, l1, e, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	C = e + 1
	if k != C {
		e = C
		goto y
	}
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	goto d
q:
	y = 0
	Fn11878(m, y, 8916769, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
r:
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
s:
	z = 0
	goto t
u:
	Fn9538(m, 2, 8482156, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
v:
	k = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
	goto b
z:
	Fn9586(m, l1, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, f, w, x, c, d, y, g, z, A, B, C, D int32
	var h, E, F, i, G, H, I, j, J, K, k, l, L, N, n, O int32
	var P, Q, R, o, p, q, S, e, T, U, V, W, X, r, Y, Z int32
	var aa, ab, ac, s, ad, ae, af, ag, ah int32
	_, _, _, _, _, _, _ = z, E, J, Q, U, ab, ae
	t = m.G0
	b = t - 48
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	c = f - x
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto g
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	if B != 1 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if C&128 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[18]))
	h = 0
	E = Fn10008(m, D, h, 8668135, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
f:
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
g:
	y = *(*int32)(unsafe.Add(a, _consts[18]))
	g = 0
	z = Fn10008(m, y, g, 8490653, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 1
	i = 36
	Fn11326(m, d+i, 3603, b+i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if H == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k)+228)))
	if l&64 != 0 {
		goto i
	}
	if l&256 == 0 {
		o = k
		goto d
	}
	L = Fn4885(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if L != -1 {
		o = n
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int32)(unsafe.Add(a, _consts[20]))
	Q = Fn10008(m, P, 0, 8787984, b+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
h:
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	j = 0
	J = Fn10008(m, I, j, 8914847, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	p = 36
	q = o + p
	Fn11326(m, q, 3604, b+p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if e != 0 {
		goto j
	}
	Fn11326(m, q, 3605, b+44)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(r)+228)))
	Z = Y | 2
	*(*uint16)(unsafe.Add(a, uint32(r)+228)) = uint16(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = Fn4823(m, aa, b+36)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = *(*int32)(unsafe.Add(a, _consts[18]))
	U = Fn10008(m, T, 0, 8580673, b+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn9443(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	ad = *(*int32)(unsafe.Add(a, _consts[18]))
	ae = Fn10008(m, ad, 0, 8580673, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn9443(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, i, j, k, t, u, l, v, w, c, x int32
	var y, z, d, A, B, C, e, D, E, F, f, G, H, I, g, J int32
	var h, K, n, L, N, O, P int32
	var Q int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + i
	j = 0
	if r == 8 {
		goto f
	}
	k = j
g:
	t = Fn9566(m, j, k, 9069318, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if v != 8 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	c = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if c == 0 {
		goto c
	}
	x = Fn5550(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if 0 < z {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 32
	return
e:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
h:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A != 0 {
		goto i
	}
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if O&64 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto b
f:
	k = l0 + i
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
i:
	if d == 0 {
		goto d
	}
	B = Fn11261(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if D&64 == 0 {
		goto k
	}
l:
	Fn9596(m, b+16, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if G&64 == 0 {
		goto m
	}
n:
	Fn9596(m, b+16, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if J != 10 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if n&65280 != 0 {
		goto p
	}
q:
	Fn11805(m, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E + 1
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	goto n
o:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto b
p:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L + 1
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	goto b
}
func Fn5669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5402(m, l0, l1, p, 9093942, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5352(m, l0, p, 9065648, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5944(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4231
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5674(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5352(m, l0, p, 9065628, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5944(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4231
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5700(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5402(m, l0, l1, p, 9074014, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5701(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5402(m, l0, l1, p, 9108202, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5702(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5402(m, l0, l1, p, 9060063, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5402(m, l0, l1, p, 9108178, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5402(m, l0, l1, p, 9108240, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5722(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9045424, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5317(m, l0, h, 9029762, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5934(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5317(m, l0, h, 9029762, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5935(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4221
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9083310, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5964(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4240
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5728(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5317(m, l0, h, 9038975, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5954(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5397(m, l0, h, 9079740, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5737(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5397(m, l0, h, 9079726, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5397(m, l0, h, 9111016, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5739(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5397(m, l0, h, 9111003, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5381(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5938(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4241
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5360(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5985(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4242
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5747(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5363(m, l0, h, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9065741, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5933(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4243
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9111017, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5760(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9111004, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5762(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5320(m, l0, h, 9028387, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5368(m, l0, h, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5767(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5366(m, l0, h, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5320(m, l0, h, 9015023, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5934(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5322(m, l0, h, 9115985, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5934(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5364(m, l0, h, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5349(m, l0, p, 9065641, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5976(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4244
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5349(m, l0, p, 9065640, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5976(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4244
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5349(m, l0, p, 9065634, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5976(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4244
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5349(m, l0, p, 9065633, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5976(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4244
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5322(m, l0, h, 9115994, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5372(m, l0, h, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5328(m, l0, p, 9108259, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5332(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5949(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4246
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5331(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5938(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4247
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5800(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5341(m, l0, h, 9014833, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5341(m, l0, h, 9014845, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5946(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4233
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5342(m, l0, h, 9024089, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5808(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5384(m, l0, p, 9021750, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5810(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5387(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5952(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4249
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5339(m, l0, p, 9119044, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5956(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4250
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5812(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = Fn5339(m, l0, p, 9119017, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5956(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4250
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5343(m, l0, h, 9067860, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5961(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4251
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5819(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5343(m, l0, h, 9067868, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5961(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4251
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5865(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5344(m, l0, h, 9092603, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5942(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4239
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5866(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5344(m, l0, h, 9042714, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5391(m, l0, h, 9038695, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5391(m, l0, h, 9067817, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5394(m, l0, h, 9062720, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5394(m, l0, h, 9067830, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5395(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5948(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4256
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5427(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5957(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4245
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9120141, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9078201, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9068751, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5972(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4257
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5884(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5316(m, l0, h, 9062738, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5954(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4229
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5429(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5974(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4259
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5890(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5430(m, l0, h, b, b+8, b+6, b+12)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5973(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4260
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5323(m, l0, h, 9075432, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5951(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4224
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5407(m, l0, h, 9115926, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5968(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4264
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, f, h, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, c, G, i, H, I, j, J, k, K, e int32
	var L, N, l, O, g, P, n, Q, R, S int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	f = d - 83312
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h)+120)))
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(base.B2i32(p != 1))
	q = Fn5407(m, l0, h, 9115943, b, b+8, b+6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn5932(m, f, s, t, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto d
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D == 1 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5968(m, l0, l1, f, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
d:
	x = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if x == 0 {
		goto f
	}
	goto e
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4264
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	j = d - 17756
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == i {
		goto h
	}
	k = d - 17752
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto b
}
func Fn5908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, o, b, d, f, p, q, r, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, c, F, i, G, H, j, I, k, J, e, K int32
	var L, l, N, g, O, n, P, Q, R int32
	h = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint16)(unsafe.Add(a, uint32(d-83304))) = uint16(h)
	f = d - 83312
	p = Fn5403(m, l0, b, b+8, b+6, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto c
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn5932(m, f, r, s, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 <= u {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B)+120)))
	if C == 1 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5958(m, l0, l1, f, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(d-1328)))
	if w == 0 {
		goto f
	}
	goto e
g:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9464(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(H)
	j = d - 17756
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I == i {
		goto h
	}
	k = d - 17752
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if K != 10 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = P + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(d-17752))) = c
	goto i
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto b
}
func Fn6011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, e, O, r, P, f, Q, d, c, s, b, t, g, R, u, S int32
	var n, o, v, w, x, h, y, i, z, T, A, U, B, V, C, W int32
	var X, Y, D, j, E, Z, aa, ab, ac, p, k, q, F, G, H, ad int32
	var ae, af, ag, I, l, ah, ai, J, K, aj, L int32
	_ = ab
	N = m.G0
	e = N - 16
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 1 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 8 {
		goto i
	}
	A = s
j:
	if A&255 == 6 {
		goto k
	}
	B = Fn9547(m, c, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		j = B
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[22]))
	if C == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9530(m, 5, 1, X+16, 0, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
h:
	r = 1
	Fn9529(m, r, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = 0
	Fn9530(m, 1, f, f, f, f)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
e:
	G = d - 32
	H = d - 16
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad != 0 {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = l
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ah&64 != 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai + 1
	J = 262
p:
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	K = 0
	if F == K {
		goto q
	}
	L = K
r:
	*(*int32)(unsafe.Add(a, uint32(d-12))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-24))) = L
	goto b
f:
	k = p
	q = p + 48
	F = 0
	goto e
c:
	E = Fn10115(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if E != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	aa = *(*int32)(unsafe.Add(a, _consts[23]))
	ab = Fn10008(m, aa, 0, 8440635, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D != 0 {
		p = D
		goto f
	}
	j = 0
	goto c
i:
	b = *(*int32)(unsafe.Add(a, _consts[22]))
	if b == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	g = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if g == b {
		p = t
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if R&1 != 0 {
		goto t
	}
	x = g
u:
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == b)
	if h == b {
		i = y
		goto d
	}
	if h != 0 {
		x = h
		goto u
	}
	i = y
d:
	z = i
v:
	if z != 0 {
		goto g
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	A = T
	goto j
t:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+288))
	n = S
	o = u - 1
x:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	w = base.B2i32(v == b)
	if v == b {
		i = w
		goto d
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto x
	}
	i = w
	goto d
w:
	z = 0
	goto v
k:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	j = U
	goto c
l:
	Fn9530(m, 9, 1, 0, 34, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
s:
	k = 0
	q = E
	F = 1
	goto e
m:
	Fn11805(m, G)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11805(m, af+32)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	J = 6
	goto p
q:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	L = 776
	goto r
}
func Fn6515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, aW, aX, aY, aZ, a0, k, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var A, e, a9, B, C, n, l, f, ba, c, D, bb, E, bc, F, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, G, o, H, I, J, K, L int32
	var p, q, r, N, O, P, Q, R, S, T, U, g, V, W, h, X int32
	var Y, i, Z, aa, j, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, s, t, ay, az int32
	var aA, aB, aC, aD, aE, aF, u, v, aG, aH, aI, aJ, aK, aL, aM, w int32
	var x, aN, aO, aP, aQ, aR, aS, y, z, aT, aU, bn, bo, aV, bp, bq int32
	var br, bs, bt, bu, bv int32
	var bw int64
	_ = br
	d = m.G0
	b = d + -64
	m.G0 = b
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -12
	aX = Fn9565(m, aW, 8509740, d+-48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if k <= 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a3 != 24 {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a6 != 32 {
		goto g
	}
	A = k&2147483640 + 24
	if uint32(A) < uint32(k) {
		goto h
	}
	e = Fn9490(m, A)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	B = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = 16
	n = e + C
	*(*uint8)(unsafe.Add(a, uint32(k+n))) = uint8(B)
	bw = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ba = m.G0
	c = ba - 32
	m.G0 = c
	D = 12
	bb = *(*int32)(unsafe.Add(a, uint32(l+D)))
	E = 8
	bc = *(*int32)(unsafe.Add(a, uint32(l+E)))
	F = 4
	bd = *(*int32)(unsafe.Add(a, uint32(l+F)))
	be = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(f+C)))
	bi = *(*int32)(unsafe.Add(a, uint32(f+D)))
	bj = *(*int32)(unsafe.Add(a, uint32(f+E)))
	bk = *(*int32)(unsafe.Add(a, uint32(f+F)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	G = bl
	o = bm
	H = 857760878
	I = 1634760805
	J = 2036477234
	K = bb
	L = bd
	p = bi
	q = bj
	r = bk
	N = be
	O = bf
	P = bh
	Q = 1797285236
	R = bc
	S = bg
	T = 10
i:
	U = o + I
	g = 16
	V = base.I32_rotl(G^U, g)
	W = V + P
	h = 12
	X = base.I32_rotl(W^o, h)
	Y = X + U
	i = 8
	Z = base.I32_rotl(Y^V, i)
	aa = Z + W
	j = 7
	ab = base.I32_rotl(aa^X, j)
	ac = p + Q
	ad = base.I32_rotl(K^ac, g)
	ae = ad + N
	af = base.I32_rotl(ae^p, h)
	ag = af + ac
	ah = ab + ag
	ai = J + q
	aj = base.I32_rotl(R^ai, g)
	ak = aj + O
	al = base.I32_rotl(ak^q, h)
	am = al + ai
	an = base.I32_rotl(am^aj, i)
	ao = base.I32_rotl(ah^an, g)
	ap = H + r
	aq = base.I32_rotl(L^ap, g)
	ar = aq + S
	as = base.I32_rotl(ar^r, h)
	at = as + ap
	au = base.I32_rotl(at^aq, i)
	av = au + ar
	aw = ao + av
	ax = base.I32_rotl(aw^ab, h)
	s = ax + ah
	t = base.I32_rotl(s^ao, i)
	ay = t + aw
	az = base.I32_rotl(ad^ag, i)
	aA = az + ae
	aB = base.I32_rotl(aA^af, j)
	aC = aB + am
	aD = base.I32_rotl(aC^au, g)
	aE = aD + aa
	aF = base.I32_rotl(aE^aB, h)
	u = aF + aC
	v = base.I32_rotl(u^aD, i)
	aG = v + aE
	aH = ak + an
	aI = base.I32_rotl(aH^al, j)
	aJ = aI + at
	aK = base.I32_rotl(aJ^Z, g)
	aL = aK + aA
	aM = base.I32_rotl(aL^aI, h)
	w = aM + aJ
	x = base.I32_rotl(w^aK, i)
	aN = x + aL
	aO = base.I32_rotl(as^av, j)
	aP = aO + Y
	aQ = base.I32_rotl(aP^az, g)
	aR = aQ + aH
	aS = base.I32_rotl(aR^aO, h)
	y = aS + aP
	z = base.I32_rotl(y^aQ, i)
	aT = z + aR
	aU = T - 1
	if aU != 0 {
		G = x
		o = base.I32_rotl(ay^ax, j)
		H = w
		I = y
		J = u
		K = z
		L = v
		p = base.I32_rotl(aG^aF, j)
		q = base.I32_rotl(aN^aM, j)
		r = base.I32_rotl(aT^aS, j)
		N = aN
		O = aT
		P = aG
		Q = s
		R = t
		S = ay
		T = aU
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	*(*int32)(unsafe.Add(a, uint32(c+28))) = z
	*(*int32)(unsafe.Add(a, uint32(c+24))) = t
	*(*int32)(unsafe.Add(a, uint32(c+20))) = v
	*(*int32)(unsafe.Add(a, uint32(c+16))) = x
	*(*int32)(unsafe.Add(a, uint32(c+12))) = s
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u
	*(*int32)(unsafe.Add(a, uint32(c+4))) = w
	bn = Fn27515(m, n, bw, l+16, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.G0 = c + 32
	if bn != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(n+bt))) = uint8(bu)
b:
	m.G0 = b - -64
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn11874(m, 1, 9232184, b)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	aZ = *(*int32)(unsafe.Add(a, _consts[24]))
	Fn6481(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto b
e:
	a1 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn9541(m, a1, 1, 9213396, 0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto b
f:
	a4 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn9541(m, a4, 2, 8749896, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
g:
	a7 = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn9541(m, a7, 3, 8748254, 0)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto b
j:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aV&64 != 0 {
		goto c
	}
	if aV&128 != 0 {
		goto k
	}
	Fn9443(m, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	bq = *(*int32)(unsafe.Add(a, _consts[25]))
	br = Fn9987(m, bq, 8591181, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
k:
	Fn28045(m, e)
	a = m.M
	goto c
}
func Fn6711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, j, e, s, g, t, f, u, v, k, b, w, d, x, l, y int32
	var z, A, h, B, C, i, c, n, D, o, E, p, F, G, H, I int32
	var q, J, K, L, N, O, P int32
	_ = O
	r = m.G0
	j = 16
	e = r - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = l1 + j
	t = *(*int32)(unsafe.Add(a, _consts[26]))
	f = Fn9267(m, g, 8, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	if f != 0 {
		goto i
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(k) < 2 {
		goto d
	}
	b = k - 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	if w != 47 {
		goto d
	}
	d = Fn9490(m, b&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if b != 0 {
		goto k
	}
l:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l))) = uint8(y)
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	B = *(*int32)(unsafe.Add(a, _consts[24]))
	if B != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C == 0 {
		goto f
	}
	i = l0 - -64
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto m
	}
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p != 0 {
		goto o
	}
h:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(H)
p:
	if s&4096 == 0 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I != 46 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+65)))
	if q == 0 {
		goto g
	}
	if q != 46 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+66)))
	if J == 0 {
		goto g
	}
b:
	m.G0 = e + 16
	return
a:
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(f)+84))
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = v | 128
	goto j
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if z&64 != 0 {
		h = l1
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
	h = l1
	goto e
k:
	base.MemoryCopy(m, l, g, b)
	goto l
f:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, _consts[24]))
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	N = *(*int32)(unsafe.Add(a, _consts[27]))
	O = Fn10008(m, N, 0, 9284514, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	o = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto q
	}
	Fn9443(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto n
q:
	Fn28045(m, c)
	a = m.M
	goto c
o:
	F = Fn9268(m, p, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto p
	}
	goto h
	goto h
}
func Fn6769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, u, b, c, v, w, x, y, n, z, o, A, g, B, C, D int32
	var E, F, p, G, H, I, J, h, i, l, K, q, j, L, r, s int32
	var d, e, f, N, t, O int32
	var P, Q int64
	k = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	v = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	*(*uint8)(unsafe.Add(a, uint32(b)+35)) = uint8(k)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 35
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	x = Fn9565(m, w, 9289041, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	n = c - 4128
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if B&64 == 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c-4116))) = g
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c-4120))) = E
	*(*int32)(unsafe.Add(a, uint32(c-4152))) = D
	F = *(*int32)(unsafe.Add(a, _consts[29]))
	p = b + 24
	if p != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, _consts[30])) = F
	*(*int32)(unsafe.Add(a, _consts[31])) = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+35)))
	H = Fn6730(m, c-4168, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, _consts[30])) = base.I64_rotl(Q, int64(32))
	if H == -1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	h = *(*int32)(unsafe.Add(a, uint32(J)+96))
	i = Fn28022(m, h)
	a = m.M
	if uint32(i) < 2 {
		d = i
		goto c
	}
	l = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+h-l))))
	q = i - base.B2i32(K == 47)
	if uint32(q) < 2 {
		d = l
		goto c
	}
	j = q
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j+(h-1)))))
	if L == 47 {
		goto j
	}
	r = 1
	s = j - r
	if uint32(r) < uint32(s) {
		j = s
		goto i
	}
	d = l
c:
	e = d - base.B2i32(d != 0)
	f = Fn9490(m, e&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	t = f + 16
	if e != 0 {
		goto k
	}
l:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(c-4160))) = f
b:
	m.G0 = b + 48
	return
a:
	return
d:
	o = 0
	Fn11878(m, o, 8873261, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C + 1
	goto f
g:
	P = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(p))) = base.I64_rotl(P, int64(32))
	goto h
j:
	d = j
	goto c
k:
	base.MemoryCopy(m, t, h, e)
	goto l
}
func Fn6776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, g, u, v, b, i, w, j, x, c, d, y, z, k, e, A int32
	var B, l, C, n, D, E, o, F, p, G, H, I, J, K, L, N int32
	var O, P, Q, h, R, S, q, f, T, U, r, V, s, W, X int32
	_ = P
	t = m.G0
	g = t - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = b - 4128
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w == 0 {
		goto f
	}
	c = b - 4096
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto g
	}
	p = 1
	G = Fn6777(m, b-4168, p, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if R&64 != 0 {
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
	q = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto k
	}
l:
	s = b - 4104
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if W == 0 {
		goto b
	}
	Fn11805(m, b-4112)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
b:
	m.G0 = g + 16
	return
e:
	Fn9528(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
f:
	j = 0
	Fn11878(m, j, 8895340, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	k = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto o
	}
p:
	n = b - 4104
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D != 0 {
		goto q
	}
r:
	o = b - 4088
	F = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F + 1
	goto b
m:
	k = 6
	goto n
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto p
q:
	Fn11805(m, b-4112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto r
h:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = Fn9242(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(b-4152)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	O = *(*int32)(unsafe.Add(a, _consts[29]))
	P = Fn10008(m, O, 0, 9037401, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	goto b
i:
	q = 6
	goto j
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	r = U - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto d
	}
	Fn9443(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto l
}
func Fn6837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, e, f, t, u, l, c, v, h, w, n, x, i, y, o int32
	var z, A, g, B, d, C, j, D, p, E, k, F, q, G, H, I int32
	var J, r, K int32
	var L, N int64
	s = m.G0
	b = s - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	if l3&2 != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g != 0 {
		goto f
	}
g:
	if l3&1 != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
b:
	J = *(*int32)(unsafe.Add(a, uint32(e)+20))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	if r != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u - l
	if l3&l == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w - n
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	L = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = y - n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = o
	if o == i {
		goto n
	}
o:
	Fn11805(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = t + 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn11805(m, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto m
n:
	Fn9443(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
f:
	B = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = B + 1
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = D - p
	E = *(*int32)(unsafe.Add(a, uint32(d)+16))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
	N = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	F = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = F - p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	if q == k {
		goto s
	}
d:
	Fn11805(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn11805(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto r
s:
	Fn9443(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn7341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, G, b, H, p, I, n, J, K, q, L, N, g, O, r, s int32
	var P, t, h, u, Q, R, i, j, k, l, S, v, w, x, y, z int32
	var c, A, B, C, T, D, U, V, o, E, d, e, W, F, X int32
	f = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H != 2 {
		goto h
	}
	n = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 4 {
		goto i
	}
	q = 1
	L = Fn9553(m, n, b+12, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto c
	}
	i = n
	j = q
	k = f
	l = 9
b:
	Fn9530(m, l, j, 0, k, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	x = 8
	y = (w<<(uint(x)%32) | int32(uint32(w)>>(uint(x)%32))) & 65535
	z = v + 16
	c = -216
j:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))))
	B = 8
	if (A<<(uint(B)%32)|int32(uint32(A)>>(uint(B)%32)))&65535 == y {
		goto k
	}
l:
	D = c + 12
	if D != 0 {
		c = D
		goto j
	}
	o = 0
m:
	if o == 0 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	d = Fn28022(m, E)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	F = e + 16
	if d != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d+F))) = uint8(X)
	goto d
h:
	p = 2
	Fn9529(m, p, p)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		i = f
		j = f
		k = f
		l = 1
		goto b
	}
a:
	return
c:
	g = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O != 6 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t != 0 {
		h = t
		goto f
	}
	v = 0
	goto e
i:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	goto c
f:
	u = 16
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	R = Fn28022(m, h+u)
	a = m.M
	if Q == R {
		v = h
		goto e
	}
	i = g
	j = 2
	k = u
	l = 9
	goto b
q:
	r = 2
	s = Fn9547(m, g, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if s != 0 {
		h = s
		goto f
	}
	i = g
	j = r
	k = 16
	l = 9
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[33])) = C
	*(*int32)(unsafe.Add(a, _consts[34])) = y
	*(*int32)(unsafe.Add(a, _consts[35])) = 25667104
	U = 25667088
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, _consts[37])) = V
	o = U
	goto m
k:
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if z == 0 {
		goto g
	}
	T = Fn28015(m, C, z)
	a = m.M
	if T == 0 {
		goto g
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	base.MemoryCopy(m, F, E, d)
	goto p
}
func Fn7355(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, F, b, j, s, G, k, H, I, t, u, J, l, v, c, w int32
	var x, y, z, K, d, n, L, N, A, O, P, B, C, D, o, p int32
	var q, r, Q, f, E, g, R, h, S, T, U, V, W, X, Y, Z int32
	var i int64
	e = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-4) <= 4294967292 {
		goto f
	}
	k = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto g
	}
	t = 1
	u = Fn9547(m, k, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if u != 0 {
		l = u
		goto c
	}
	B = k
	C = t
	D = 4
h:
	o = 9
	p = B
	q = D
	r = C
d:
	Fn9530(m, o, r, 0, q, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
b:
	if c&-32 == 2147483616 {
		goto j
	}
k:
	if f != 0 {
		goto l
	}
	E = 5672
m:
	g = Fn9490(m, c+32)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
o:
	h = g + c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(h))) = i
	S = Fn11261(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn11404(m, g, 0, U, E, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto p
	}
q:
	Fn9443(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto i
f:
	s = 1
	Fn9529(m, s, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		o = s
		p = e
		q = e
		r = e
		goto d
	}
a:
	return
c:
	v = 1
	c = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if j == v {
		goto r
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 3 {
		d = v
		goto e
	}
	x = 2
	if w != x {
		goto s
	}
	d = 0
e:
	if j != 3 {
		f = d
		goto b
	}
	n = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto t
	}
	A = 3
	O = Fn9553(m, n, b+12, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		f = d
		goto b
	}
	B = n
	C = A
	D = 0
	goto h
g:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = I
	goto c
r:
	f = 0
	goto b
s:
	y = l0 - -64
	z = Fn9550(m, y, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if z != 2 {
		d = base.B2i32(z != 0)
		goto e
	}
	o = 9
	p = y
	q = x
	r = 2
	goto d
t:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	f = d
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
	E = 5673
	goto m
n:
	base.MemoryCopy(m, g, l+16, c)
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto q
}
func Fn7427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, K, b, i, r, L, j, N, s, t, O, u, k, v, P, Q int32
	var w, o, p, R, S, x, T, U, y, z, A, B, C, V, g, D int32
	var E, F, G, c, d, e, f, W, X, Y, Z, h, H, I, aa, l int32
	var q, ab, ac, ad, ae, J, af int32
	n = 0
	K = m.G0
	b = K - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 511
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-5) <= 4294967291 {
		goto h
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N != 6 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u != 0 {
		k = u
		goto e
	}
	w = 0
j:
	o = 0
	if i == 1 {
		h = o
		goto c
	}
	p = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto k
	}
	x = 2
	T = Fn9553(m, p, b+12, x)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto f
	}
	c = p
	d = 9
	e = o
	f = x
b:
	Fn9530(m, d, f, 0, e, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
d:
	Fn9213(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = Fn9265(m, w+16, ac, q|8, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto m
	}
	J = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	Fn9214(m, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
c:
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	if H != 0 {
		l = H
		q = h
		goto d
	}
	I = Fn9271(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = I
	l = I
	q = h
	goto d
o:
	X = *(*int32)(unsafe.Add(a, _consts[40]))
	Y = Fn11511(m, E, 8435396, X)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	l = Y
	q = g
	goto d
h:
	r = 1
	Fn9529(m, r, 4)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		c = n
		d = r
		e = n
		f = n
		goto b
	}
a:
	return
e:
	v = 16
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Q = Fn28022(m, k+v)
	a = m.M
	if P == Q {
		w = k
		goto j
	}
	c = j
	d = 9
	e = v
	f = 1
	goto b
i:
	s = 1
	t = Fn9547(m, j, s)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if t != 0 {
		k = t
		goto e
	}
	c = j
	d = 9
	e = 16
	f = s
	goto b
f:
	if uint32(i) < 3 {
		h = o
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y == 3 {
		g = 1
		goto g
	}
	z = 2
	if y != z {
		goto p
	}
	g = 0
g:
	D = 4
	if i != D {
		h = g
		goto c
	}
	E = l0 + 96
	F = 9
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if G == F {
		goto o
	}
	if G == 1 {
		h = g
		goto c
	}
	c = E
	d = F
	e = 15
	f = D
	goto b
k:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	goto f
p:
	A = 3
	B = l0 + 80
	C = Fn9550(m, B, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C != 2 {
		g = base.B2i32(C != 0)
		goto g
	}
	c = B
	d = 9
	e = z
	f = A
	goto b
m:
	J = 3
	goto n
}
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, t, u, aa, h, ab, F, v, e, i, w, d, j, G, H, ac int32
	var ad, I, ae, x, J, af, y, K, L, ag, N, ah, O, b, P, c int32
	var k, l, Q, R, f, n, S, z, A, T, ai, B, U, V, W, o int32
	var C, p, q, r, aj, X, ak, Y, al, Z, am, D, E, s int32
	g = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t == g {
		s = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		s = g
		goto c
	}
	if t != u {
		goto f
	}
g:
	s = 1
c:
	return s
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, l2, u-t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto h
	}
	if h == 0 {
		s = g
		goto c
	}
	F = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = v - e
	if 3 <= uint32(i) {
		goto i
	}
	f = F
	n = h
j:
	if uint32(i) <= uint32(f) {
		E = n
		goto d
	}
	S = (v - (f + e)) & 3
	if S == 0 {
		goto k
	}
	z = n
	A = f
	T = S
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A+e))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ai)
	B = 1
	U = A + B
	V = z + B
	W = T - B
	if W != 0 {
		z = V
		A = U
		T = W
		goto l
	}
	o = V
	C = U
m:
	if 4294967292 < uint32(f-v+e) {
		E = o
		goto d
	}
	p = 0
n:
	q = p + o
	r = p + (C + e)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aj)
	X = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r+X))))
	*(*uint8)(unsafe.Add(a, uint32(q+X))) = uint8(ak)
	Y = 2
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r+Y))))
	*(*uint8)(unsafe.Add(a, uint32(q+Y))) = uint8(al)
	Z = 3
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r+Z))))
	*(*uint8)(unsafe.Add(a, uint32(q+Z))) = uint8(am)
	D = p + 4
	if uint32(C+D) < uint32(i) {
		p = D
		goto n
	}
	E = D + o
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto g
h:
	return 0
i:
	w = F
	d = h
	j = 2
o:
	G = w + e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H != 37 {
		goto p
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(j+e))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(G+1))))
	I = (ad - 48) & 255
	if uint32(I) <= 54 {
		goto q
	}
	x = 0
r:
	J = (ac - 48) & 255
	if uint32(J) <= 54 {
		goto s
	}
	y = 0
t:
	K = x<<4 + y
	L = K - 45
	if uint32(L) <= 81 {
		goto u
	}
	N = 0
v:
	if N != 0 {
		goto w
	}
	ah = 37
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ah)
	switch x {
	case 0:
		O = 48
		goto x
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 9:
		goto G
	case 10:
		goto H
	case 11:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	default:
	}
	O = 70
x:
	b = O
a:
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(b)
	switch y {
	case 0:
		P = 48
		goto M
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 7:
		goto T
	case 8:
		goto U
	case 9:
		goto V
	case 10:
		goto W
	case 11:
		goto X
	case 12:
		goto Y
	case 13:
		goto Z
	case 14:
		goto aa
	default:
	}
	P = 70
M:
	c = P
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(c)
	k = j
	l = d + 3
e:
	Q = k + 1
	R = k + 3
	if uint32(R) < uint32(i) {
		w = Q
		d = l
		j = R
		goto o
	}
	f = Q
	n = l
	goto j
p:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	k = w
	l = d + 1
	goto e
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[41]))))
	x = ae
	goto r
s:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[41]))))
	y = af
	goto t
u:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[42]))))
	N = ag
	goto v
w:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	k = j
	l = d + 1
	goto e
L:
	b = 69
	goto a
K:
	b = 68
	goto a
J:
	b = 67
	goto a
I:
	b = 66
	goto a
H:
	b = 65
	goto a
G:
	b = 57
	goto a
F:
	b = 56
	goto a
E:
	b = 55
	goto a
D:
	b = 54
	goto a
C:
	b = 53
	goto a
B:
	b = 52
	goto a
A:
	b = 51
	goto a
z:
	b = 50
	goto a
y:
	b = 49
	goto a
aa:
	c = 69
	goto b
Z:
	c = 68
	goto b
Y:
	c = 67
	goto b
X:
	c = 66
	goto b
W:
	c = 65
	goto b
V:
	c = 57
	goto b
U:
	c = 56
	goto b
T:
	c = 55
	goto b
S:
	c = 54
	goto b
R:
	c = 53
	goto b
Q:
	c = 52
	goto b
P:
	c = 51
	goto b
O:
	c = 50
	goto b
N:
	c = 49
	goto b
k:
	o = n
	C = f
	goto m
}
func Fn8826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, C, D, b, h, E, q, e, F, r, G, H, I, J, K, L int32
	var k, c, i, s, t, N, O, P, u, Q, R, S, v, l, n, w int32
	var T, U, V, x, f, W, o, X, p, Y, y, z, d, A, Z int32
	var j, B, aa, ab int64
	g = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < g {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int64)(unsafe.Add(a, uint32(b)+624))
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(j) < uint64(B) {
		goto d
	}
	z = 0
	if j != B {
		d = z
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j + 1
	d = z
a:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	A = 0
e:
	Z = m.G0
	m.G0 = Z + 32
	return A
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(r)+716))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+52)))
	I = *(*int32)(unsafe.Add(a, uint32(r)+780))
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, E+base.I32_wrap_i64(j)<<3, h, e, F, H, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto f
	}
	if K != 0 {
		A = 1
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k == 0 {
		goto b
	}
	if e == 0 {
		goto b
	}
	if e != 1 {
		goto g
	}
	n = g
h:
	w = h + n<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if T == 6 {
		goto i
	}
	x = g
j:
	*(*int32)(unsafe.Add(a, uint32(k+n<<2))) = x
b:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aa + 1
	f = 1
	W = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if W != f {
		d = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	if o == 0 {
		d = f
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if X != 0 {
		goto k
	}
	p = 38
l:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == Y {
		d = f
		goto a
	}
	y = o + p<<3
	ab = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = ab + 1
	d = f
	goto a
f:
	return 0
g:
	c = h
	i = k
	s = g
m:
	t = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if N == 6 {
		goto n
	}
	u = t
o:
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if Q == 6 {
		goto p
	}
	v = t
q:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = v
	l = s + 2
	if e&-2 != l {
		c = c + 32
		i = i + 8
		s = l
		goto m
	}
	if e&1 == 0 {
		goto b
	}
	n = l
	goto h
n:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = P
	goto o
p:
	R = *(*int32)(unsafe.Add(a, uint32(c+16)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = S
	goto q
i:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = V
	goto j
k:
	p = 40
	goto l
}
func Fn9110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, o, p, q, r, s, f, t, u, h, d, v, b, c, e, w int32
	var x, y, z, i, j, k, l, A, n, B int32
	var C, D, E, F int64
	g = m.G0
	if uint32(l1) < 6 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o != 72 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if p != 84 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if q != 84 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if r != 80 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if s != 95 {
		goto a
	}
	f = l1 - 4
	if 32769 <= uint32(f) {
		goto f
	}
	h = g - (f+15)&-16
	m.G0 = h
	d = h
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	b = d + 1
	c = l0 + 6
c:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e != 95 {
		goto h
	}
	z = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	i = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if j == 0 {
		b = b + i
		c = c + i
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(j)
	k = 2
	b = b + k
	c = c + k
	goto c
b:
	m.G0 = g
	return
a:
	switch l1 - 12 {
	case 0:
		goto i
	default:
		goto b
	case 2:
		goto j
	}
f:
	t = Fn9490(m, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = t
		goto g
	}
d:
	return
k:
	l = c + 1
	if uint32((e-65)&255) <= 25 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(e)
	b = b + 1
	c = l
	goto c
h:
	if e != 0 {
		goto k
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	Fn9583(m, l4, d, l1-5, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	if uint32(f) < 32769 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	m.G0 = g
	return
l:
	A = e | 32
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	b = b + 1
	c = l
	goto c
e:
	Fn9583(m, l4, n, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	goto b
j:
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0+6)))
	if E^6869201391320977219|(F^5211869070270160724) != 0 {
		goto b
	}
	n = 8738228
	goto e
i:
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	D = int64(*(*uint32)(unsafe.Add(a, uint32(l0+8))))
	if C^6869201391320977219|(D^1162893652) != 0 {
		goto b
	}
	n = 8816243
	goto e
}
func Fn9787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, i, q, c, r, s, d, j, t, u, e, k, l, v, w int32
	var f, x, y, z, A, B, C, D, g, E, n, F, G, H, I, J int32
	var K, o, L, h, N, O int32
	_, _ = G, I
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 30719
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if uint32(i-3) <= 4294967293 {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 1 {
		goto g
	}
	j = l0 + 48
	t = Fn9633(m, j, b+32, b+12, b+4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto h
	}
	k = 9
i:
	if e != 0 {
		goto j
	}
	l = 13
k:
	Fn9530(m, k, 1, e, l, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
f:
	Fn9529(m, 1, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return
d:
	Fn9628(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 1 {
		goto c
	}
	f = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x == 4 {
		goto l
	}
	z = Fn9553(m, f, b+8, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9530(m, 9, 2, B, 0, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	goto d
h:
	k = 11
	goto i
j:
	l = 0
	goto k
c:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if D == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[46]))
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if n&65280 == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
e:
	G = Fn11755(m, 25638600, 25638560)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn11755(m, 25638616, 25638568)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K == 0 {
		goto m
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[45])) = o
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[47])) = L
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[46])) = h
	if o&65280 != 0 {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[48])) = O
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[45])) = 0
	goto b
n:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N + 1
	goto o
}
func Fn10729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, v, c, w, i, n, o, x, y, f, z, b, p, q, A, r int32
	var g, B, C, D, s, E, d, j, F, G, k, H, I, J, e, K int32
	var L, h, N, O, P, Q, R, t, S, T, u, U, V int32
	var W int64
	l = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + w
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + n
	x = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if x == l {
		goto e
	}
	f = o
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + z
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if p != 8 {
		goto g
	}
	r = i
h:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B != 6 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	d = l
	j = C
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+36))
	k = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, j, 5, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	switch R {
	case 0:
		goto l
	default:
		t = k
	case 15:
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = t
b:
	if d == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return V + 28
e:
	Fn10105(m, n, l0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = 25638056
		goto f
	}
a:
	return 0
i:
	s = Fn11655(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = s
	j = s
	goto j
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
o:
	Fn10099(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
g:
	switch p {
	case 0:
		goto o
	default:
		goto d
	case 10:
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if A != 8 {
		goto d
	}
	r = q + 8
	goto h
k:
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	e = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, j, 5, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b == e {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, _consts[24]))
	if Q == 0 {
		t = e
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L != 10 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N != 1 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(e))) = W
	Fn9486(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
}
func Fn10775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, f, g, z, A, o, B, C, i, D, E, F, b, G, H int32
	var I, J, K, L, N, O, P, Q, p, R, j, S, T, q, U, c int32
	var V, W, r, k, h, X, s, Y, Z, t, u, v, l, aa, n, ab int32
	var ac, e, w, ad, x int32
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = z + A
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == B {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+60))
	b = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, d+12, D, i+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if N&12 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O != f {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = P + Q
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p))) = g
c:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 2 {
		c = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j&1 != 0 {
		goto f
	}
	q = j
g:
	if q != 0 {
		c = b
		goto b
	}
	Fn10117(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = b
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&16 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	r = g
	k = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+44))
	s = h + X + 3
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Y != 1 {
		goto j
	}
	v = s
k:
	l = v << 4
	aa = *(*int32)(unsafe.Add(a, _consts[49]))
	n = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(aa-n) < uint32(l) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = n + l
	e = n
	w = k
m:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ad
	x = l1 + 28
n:
	m.G0 = d + 16
	return x
d:
	C = *(*int32)(unsafe.Add(a, uint32(o+4)))
	c = C
	goto b
a:
	return 0
e:
	H = *(*int32)(unsafe.Add(a, _consts[24]))
	if H == 0 {
		goto o
	}
p:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = L
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)+16))
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn10091(m, I, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
f:
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	T = *(*int32)(unsafe.Add(a, uint32(S+j)))
	q = T
	goto g
h:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = W
	k = 776
	goto i
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+60))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(t) < uint32(h) {
		goto q
	}
	u = h
r:
	v = Z + s - u
	goto k
q:
	u = t
	goto r
l:
	ab = Fn10060(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = ab
	w = k | 262144
	goto m
}
func Fn11230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, o, B, C, D, d, E, F, G, p, H, I, J, e, K int32
	var L, N, q, O, P, Q, f, R, S, T, r, U, V, W, g, X int32
	var Y, s, b, h, t, i, u, j, Z, aa, ab, c, k, v, l, w int32
	var x, y, ac, ad, ae, n, af int32
	var ag, ah, ai, aj int64
	z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+65)))
	if A != 0 {
		goto b
	}
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+81)))
	if G != 0 {
		goto d
	}
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+97)))
	if N != 0 {
		goto f
	}
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+121)))
	if T != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if s != 0 {
		goto j
	}
	j = 0
k:
	Z = Fn10123(m, z, j, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if ab != 0 {
		goto l
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if x != 0 {
		goto n
	}
o:
	return Z
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == B {
		goto p
	}
	d = o
q:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(d))) = ag
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 16
	goto c
p:
	Fn11225(m, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = D
		goto q
	}
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == H {
		goto r
	}
	e = p
s:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = ah
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = L + 16
	goto e
r:
	Fn11225(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = J
	goto s
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == O {
		goto t
	}
	f = q
u:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(f))) = ai
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 16
	goto g
t:
	Fn11225(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Q
	goto u
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == U {
		goto v
	}
	g = r
w:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+112))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(g))) = aj
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Y + 16
	goto i
v:
	Fn11225(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = W
	goto w
j:
	h = s
	i = 0
	b = h
	t = i
x:
	u = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	if u != 0 {
		h = u
		i = b
		b = h
		t = i
		goto x
	}
	j = b
	goto k
l:
	k = j
	l = 0
	c = k
	v = l
y:
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	if w != 0 {
		k = w
		l = c
		c = k
		v = l
		goto y
	}
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if y == ac {
		goto z
	}
	n = y
A:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af + 16
	goto o
z:
	Fn11225(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = ae
	goto A
}
func Fn11294(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, L, N, r, O, P, g, s, Q, t, h, u, d, e, R, i int32
	var S, j, k, l, v, w, x, n, y, o, z, p, A, b, T, U int32
	var f, B, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, C int32
	var D, ai, E, F, c, G, aj, H, ak, al, am, an, I, J, q int32
	_, _, _ = O, Z, ad
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto g
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r&12 != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(g+(s|Q)<<2)))
	if t == -1 {
		goto a
	}
	h = t + g
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if u == l1 {
		b = h
		goto e
	}
	d = h
	e = u
j:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if R != s {
		goto b
	}
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != S {
		goto b
	}
	j = 0
	if i == j {
		o = j
		goto f
	}
	k = e + 16
	l = l1 + 16
	v = i
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w == x {
		goto l
	}
	o = w - x
f:
	if o == 0 {
		b = d
		goto e
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == -1 {
		goto a
	}
	p = z + g
	A = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if A != l1 {
		d = p
		e = A
		goto j
	}
	b = p
e:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T == 12 {
		goto m
	}
	f = b
n:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B != 0 {
		goto o
	}
p:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y
	I = W
	J = X
	q = f
q:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	return
g:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = Fn11775(m, l1+16, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = N
	goto h
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if af&64 == 0 {
		goto r
	}
s:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = C + D
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ai + D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = C * 24
	c = E + F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = E + (G|aj)<<2
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(H))) = F
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	I = al
	J = am
	q = c
	goto q
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ab) < uint32(ac) {
		goto c
	}
	ad = Fn11295(m, l0, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	goto c
t:
	Z = Fn11274(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	goto a
i:
	if r&8 == 0 {
		goto t
	}
	O = Fn11273(m, l0, 0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto c
	}
d:
	return
l:
	n = 1
	y = v - n
	if y != 0 {
		k = k + n
		l = l + n
		v = y
		goto k
	}
	o = j
	goto f
m:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	f = U
	goto n
o:
	m.T0[B].(func(*base.Module, int32))(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	goto p
r:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah & -17
	goto s
}
func Fn11793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, O, d, P, l, n, u, c, Q, e, v, o, R, f, b int32
	var w, x, y, z, A, B, C, D, E, p, g, q, F, h, G, r int32
	var H, I, s, i, S, J, t, T int32
	var K, U, V, L, N int64
	_ = O
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = base.B2i32(j < k)
	if j < k {
		goto d
	}
	d = l0
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if j < k {
		goto f
	}
	l = l1
g:
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = n + u
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = P + base.B2i32(Q < c)
	if 7 < e {
		goto a
	}
	v = e << 2
	o = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	if o == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52]))) = R
	b = o
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	w = c << 2
	x = b + 20
	if c <= 0 {
		goto b
	}
	y = b + w + 20
	z = b + 24
	if uint32(z) < uint32(y) {
		goto i
	}
	A = z
j:
	B = (A-b-21)&-4 + 4
	if B == 0 {
		goto b
	}
	base.MemoryFill(m, x, int32(0), B)
b:
	if 0 < n {
		goto k
	}
l:
	if c <= 0 {
		t = c
		goto c
	}
	s = b + w + 16
	i = c
m:
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if S != 0 {
		t = i
		goto c
	}
	J = 1
	if J < i {
		s = s - 4
		i = i - J
		goto m
	}
	t = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	return b
n:
	Fn11874(m, 1, 8397417, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = Fn28044(m, int32(int64(int32(4)<<(uint(e)%32))+int64(int32(20))))
	a = m.M
	if f == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = int32(1) << (uint(e) % 32)
	b = f
	goto h
d:
	d = l1
	goto e
f:
	l = l0
	goto g
i:
	A = y
	goto j
k:
	C = 20
	D = l + C
	E = 2
	p = d + C
	g = x
	q = D
p:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F != 0 {
		goto q
	}
r:
	H = 4
	I = q + H
	if uint32(I) < uint32(D+n<<(uint(E)%32)) {
		g = g + H
		q = I
		goto p
	}
	goto l
q:
	h = 0
	K = 0
s:
	G = h + g
	U = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(p+h))))
	L = K + U + V*base.I64_extend_i32_u(F)
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(L)
	N = int64(uint64(L) >> 32)
	r = h + 4
	if uint32(p+r) < uint32(p+u<<(uint(E)%32)) {
		h = r
		K = N
		goto s
	}
	*(*uint32)(unsafe.Add(a, uint32(r+g))) = uint32(N)
	goto r
o:
	return 0
}
func Fn12030(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, v, c, w, h, f, n, x, y, z, A, i, o, j, B, k int32
	var l, C, d, D, E, b, F, G, p, H, I, J, q, r, s, K int32
	var L, N, O, t, g, P, Q, R, S, u int32
	_, _, _ = z, I, L
	e = 0
	v = m.G0
	c = v - 16
	m.G0 = c
	if l0 < e {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	if w <= l0 {
		d = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	if h == 0 {
		d = e
		goto a
	}
	f = h + l0*20
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	z = Fn27779(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	i = n
	o = A
f:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = i
	j = o + i*20
	B = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = 1
	l = B - k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*uint8)(unsafe.Add(a, uint32(c+11))) = uint8(base.B2i32(l == 0))
	if l != 0 {
		d = k
		goto a
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(C)
	d = k
a:
	if d != 0 {
		goto g
	}
	b = l0
h:
	if b < 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[55]))
	if F <= b {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	p = G + b*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != 1 {
		goto c
	}
	I = m.Gophper.Sock_close(m, b)
	a = m.M
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(J)
c:
	if 1023 < uint32(b) {
		goto d
	}
	q = int32(1) << (uint(b&7) % 32)
	r = int32(uint32(b) >> 3)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[57]))))
	if q&s == 0 {
		goto d
	}
	K = s & int32(int64(q)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[57]))) = uint8(K)
	L = m.Gophper.File_unlock(m, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, _consts[58]))
	if N == b {
		goto i
	}
j:
	if b < 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[53]))
	if O <= b {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	if t == 0 {
		goto b
	}
	g = t + b*20
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= P {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn28045(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
b:
	S = Fn27779(m, b)
	a = m.M
	u = S
k:
	m.G0 = c + 16
	return u
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if x == 0 {
		d = e
		goto a
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(y)
	i = l0
	o = h
	goto f
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if D != 1 {
		u = 0
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = E
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[58])) = -1
	goto j
}
func Fn12496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, s, t, n, o, u, v, b, w, p, x, y, z, A, l, B int32
	var q, C, c, D, r, E, F, G, H, I, J, g, h, i, K, L int32
	var j, k, N int32
	var e, f int64
	d = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < d {
		goto h
	}
	if l2 == 0 {
		j = d
		goto b
	}
	if l0 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n == 0 {
		goto e
	}
	o = Fn12225(m, n, l2, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if o == 0 {
		j = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[59]))
	b = m.T0[v].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		j = d
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if l3 == p {
		goto f
	}
	x = Fn12485(m, l0, b, l3, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= x {
		goto f
	}
	g = b
	h = 25498400
	i = d
c:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = i
b:
	k = j
d:
	N = m.G0
	m.G0 = N + 32
	return k
h:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = Fn12689(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		j = d
		goto b
	}
	q = 25498400
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	c = m.T0[C].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		g = l
		h = q
		i = d
		goto c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	if l3 == r {
		goto g
	}
	E = Fn12485(m, l0, c, l3, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= E {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[G].(func(*base.Module, int32))(m, c)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		g = l
		h = q
		i = d
		goto c
	}
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, _consts[61]))
	if z == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[62]))
	if A == 0 {
		goto j
	}
	g = b
	h = 25697604
	i = b
	goto c
i:
	k = b
	goto d
j:
	k = b
	goto d
g:
	I = *(*int32)(unsafe.Add(a, _consts[61]))
	if I == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, _consts[62]))
	if J == 0 {
		goto l
	}
	g = c
	h = 25697604
	i = c
	goto c
k:
	k = c
	goto d
l:
	k = c
	goto d
}
func Fn13120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, P, b, c, Q, s, d, e, R, t, u, l, v, n, w, x int32
	var f, o, S, T, y, U, V, z, A, W, B, X, C, Y, p, Z int32
	var aa, ab, ac, ad, ae, D, af, ag, ah, E, g, F, h, G, H, ai int32
	var I, aj, i, q, ak, al, am, an, ao, ap, aq, ar, J, as, at, au int32
	var av, aw, K, ax, L, ay, r, az, N, aA, aB, aC, aD, aE, aF, aG int32
	var j int32
	var O int64
	_ = at
	k = 0
	P = m.G0
	b = P - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	*(*int32)(unsafe.Add(a, uint32(l5))) = k
	if l3 == k {
		goto k
	}
	c = l3
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = Q - 9
	if 23 < uint32(s) {
		goto f
	}
	if int32(1)<<(uint(s)%32)&8388627 == 0 {
		goto f
	}
	c = c + 1
	goto l
c:
	m.G0 = b + 32
	return j
g:
	if 0 < o {
		goto m
	}
	if o < 0 {
		j = -1
		goto c
	}
	z = 58
	A = Fn28014(m, l3, z)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if W == z {
		goto n
	}
	B = 0
o:
	if B == 0 {
		goto p
	}
	E = b + 24
	g = 0
	if l3 == g {
		i = g
		goto d
	}
	if E == 0 {
		i = g
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if F == 58 {
		i = g
		goto d
	}
	h = g
	G = F
q:
	H = G & 255
	if H == 0 {
		goto h
	}
	if H != 58 {
		goto r
	}
	I = l3 + h + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aj == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	q = I
s:
	*(*int32)(unsafe.Add(a, uint32(l5))) = q
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	al = Fn12225(m, ak, q, -1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = al
	an = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ap = Fn12225(m, an, l3, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	J = Fn12546(m, ar, ap)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if J == 0 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aF = Fn12225(m, aD, aE, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = aF
u:
	j = 0
	goto c
k:
	o = -1
	goto g
f:
	d = 1
	e = Fn12324(m, c, -1, d)
	a = m.M
	if e == 0 {
		f = d
		goto b
	}
	if c == e {
		f = d
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if R == 58 {
		goto v
	}
	v = e
w:
	n = v
x:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	x = w - 9
	if 23 < uint32(x) {
		goto i
	}
	if int32(1)<<(uint(x)%32)&8388627 == 0 {
		goto i
	}
	n = n + 1
	goto x
b:
	o = f
	goto g
v:
	t = 1
	u = e + t
	l = Fn12324(m, u, -1, t)
	a = m.M
	if l == 0 {
		f = d
		goto b
	}
	if u == l {
		f = d
		goto b
	}
	v = l
	goto w
i:
	f = base.B2i32(w&255 != 0)
	goto b
m:
	S = Fn13157(m, 21)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = 0
	Fn13017(m, l0, 3037, l2, S, y, l3, y)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = l3
		V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		j = V
		goto c
	}
a:
	return 0
n:
	B = A
	goto o
p:
	X = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	C = Fn12546(m, X, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if C == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if p == 0 {
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ab = Fn12225(m, aa, p, -1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	D = ab
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
z:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ag = Fn12225(m, af, l3, -1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ag
	goto u
e:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if ad&2 == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	D = ae
	goto y
d:
	q = i
	goto s
h:
	i = 0
	goto d
r:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h+(l3+1)))))
	h = h + 1
	G = ai
	goto q
t:
	at = Fn13157(m, 21)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn13006(m, b+28, l0, l2)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = Fn12703(m, aw, 8816764)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K
	L = Fn12703(m, K, 9344683)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = O
	r = 0
	Fn13013(m, l0, l2, 3037, 2, r, r, r, L, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N != 0 {
		goto A
	}
j:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = aC
	goto c
A:
	aA = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[aA].(func(*base.Module, int32))(m, N)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto j
	goto j
}
func Fn13140(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, q, r, i, f, s, j, t, e, u, v, w, x, y, z, k int32
	var l, g, n, h, A, B, C, b, D, E, F, G, H, I, o, p int32
	var J, K, L, N, O, P int32
	var d int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if q < c {
		goto c
	}
	if c <= 0 {
		goto d
	}
	if 536870911 < uint32(c) {
		goto e
	}
	i = 1
	f = int32(uint32(c+i)>>(uint(i)%32)) + c
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	j = f << 2
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	e = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = e
	if f <= c {
		g = e
		goto b
	}
	k = c << 2
	l = j - k
	if l == 0 {
		g = e
		goto b
	}
	base.MemoryFill(m, k+e, int32(0), l)
	g = e
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	h = *(*int32)(unsafe.Add(a, uint32(g+n<<2)))
	if h != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[59]))
	b = m.T0[C].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = d
	o = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = p + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(J+p<<(uint(o)%32)))) = b
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, L, N, O, 17, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	g = r
	goto b
d:
	f = 5
	goto f
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, w, x, y, 17, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(h))) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+168)) = n + 1
		return h
	}
	Fn12994(m, l0, 8639512, 8920026)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, F, G, H, 17, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
}
func Fn13281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, d, b, l, o, u, v, h, w, x, y, z, i, A, B, C int32
	var D, E, p, F, j, G, H, I, e, q, r, J, K, s, L, c int32
	var N, t, O, P, Q, k, R, S, T, g int32
	var f int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)+200))
	if d == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E == 0 {
		goto c
	}
	p = Fn13239(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	r = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	J = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K - r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	return e
b:
	return g
c:
	s = 0
	L = *(*int32)(unsafe.Add(a, _consts[59]))
	c = m.T0[L].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		g = s
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+132))
	S = *(*int32)(unsafe.Add(a, uint32(k)+128))
	Fn12269(m, R, 0, S, 12, k+136)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = s
	goto b
d:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v - o
	if l1 == l {
		g = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 0 {
		goto h
	}
i:
	y = Fn13242(m, h, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		g = b
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+132))
	B = *(*int32)(unsafe.Add(a, uint32(i)+128))
	Fn12269(m, A, 0, B, 12, i+136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return b
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(D))) = l1
	return b
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != 18 {
		goto j
	}
	goto i
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+132))
	H = *(*int32)(unsafe.Add(a, uint32(j)+128))
	Fn12269(m, G, 0, H, 12, j+136)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
k:
	return 0
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	t = Fn13239(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	if t != 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, _consts[60]))
	m.T0[P].(func(*base.Module, int32))(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
l:
	return c
}
func Fn13363(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, b, g int32
	c = 0
	for {
		d = l0 + c
		e = 0
		*(*uint16)(unsafe.Add(a, uint32(d+152))) = uint16(e)
		*(*uint16)(unsafe.Add(a, uint32(d+148))) = uint16(e)
		f = c + 8
		if f != 1144 {
			c = f
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = 0
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = b
	return
}
func Fn14946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, Q, r, R, y, S, T, U, c, i, z, s, j, t, e int32
	var k, l, f, V, A, B, n, o, u, p, C, D, W, v, X, w int32
	var Y, Z, E, F, g, G, aa, x, H, ab, I, ac, ad, ae, J, K int32
	var L, af, ag, N, ah, q, O, P, ai, h, aj int32
	d = 0
	if l1 == d {
		h = d
		goto a
	}
	if l2 == 0 {
		h = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		h = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if Q == 0 {
		h = d
		goto a
	}
	r = l2 - 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R & -16
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y <= 0 {
		goto e
	}
	if l2 < 2 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c = 1
g:
	i = l1 + c
	z = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c+(T+U)-z))))
	*(*uint8)(unsafe.Add(a, uint32(i-z))) = uint8(s)
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = base.B2i32(s == 10)
	if s == 10 {
		e = c
		k = j
		l = t
		f = i
		goto b
	}
	if j <= c {
		e = c
		k = j
		l = t
		f = i
		goto b
	}
	if c < r {
		c = c + 1
		goto g
	}
	e = c
	k = j
	l = t
	f = i
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k - e
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = V + e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	if l != 0 {
		goto c
	}
	B = r - e
	if B == 0 {
		goto c
	}
	n = f
	o = e
	u = A
	p = B
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = 4096
	W = base.I32_div_s(u+p+D, D)
	v = W << 12
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if X < v {
		goto i
	}
	E = C
	F = u
j:
	if 0 < p {
		goto k
	}
	O = o
	P = n
l:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ai)
	h = O
a:
	return h
c:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(aj)
	return e
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = l1
	o = d
	u = S
	p = r
	goto h
f:
	e = d
	k = y
	l = d
	f = l1
	goto b
i:
	w = Fn15907(m, C, v, 8985400, 97)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	if w == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = w
	F = Z
	goto j
d:
	return 0
m:
	return 0
k:
	g = 0
n:
	G = n + g
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = g + (E + F)
	H = Fn14306(m, aa, x, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
	if H <= 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag + N
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	q = g + N
	if base.B2i32(ah != 10)&base.B2i32(q < p) != 0 {
		g = q
		goto n
	}
	O = o + q
	P = n + q
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(I)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ad | ae&15
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(J)
	K = o + g
	if J < K {
		goto p
	}
	L = H
q:
	return L
p:
	L = K
	goto q
}
func Fn14967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, r, s, f, t, b, u, i, v, w, d, g, x, y, z int32
	var A, B, C, D, j, E, k, F, G, H, I, J, l, K, L, N int32
	var n, O, o, P, Q, R, S, h, T, U, V, p, W, X, e int32
	q = m.G0
	c = q - 32
	m.G0 = c
	if l0 == 0 {
		goto e
	}
	b = Fn15906(m, 32, 8988405, 271)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	i = Fn14982(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+40))
	d = w
h:
	g = Fn14983(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	C = Fn16327(m, g, d, 8437056)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = Fn16328(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if j == k {
		goto j
	}
	o = Fn16327(m, g, d, 8803188)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if o != 0 {
		goto k
	}
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	e = b
b:
	m.G0 = c + 32
	return e
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8988405, 267, 8425146)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 60, 786690, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = f
		goto b
	}
a:
	return 0
f:
	e = 0
	goto b
g:
	d = 0
	goto h
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto m
	}
d:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	Fn14980(m, h)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn15908(m, b, 8988405, 324)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	e = p
	goto b
i:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8988405, 278, 8425146)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	Fn15028(m, 60, 524558, 8565462, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
j:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8988405, 289, 8425146)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l0 == 0 {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = N
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	Fn15028(m, 60, 524558, 9235313, c+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
n:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8983969, 473, 8549259)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 60, 786690, l, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 0
	goto o
k:
	Q = Fn16328(m, d, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	goto l
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(h)+28))
	m.T0[U].(func(*base.Module, int32))(m, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn15689(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, z, A, B, C, o, D, b, E, p, q, F, G, r, s, H int32
	var t, I, J, K, L, u, N, O, P, v, Q, R, c, S, d, T int32
	var j, k, e, g, U, V, W, h, X, Y, w, Z, aa, ab, i, x int32
	var y, ac, ad, ae, af, ag, ah, ai, l, n, aj int32
	f = 0
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < f {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	b = Fn15661(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		l = f
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		goto k
	}
	if p == 0 {
		goto l
	}
m:
	F = Fn15522(m, b, l0, 135)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
c:
	v = 40
	Q = Fn15877(m, 17, b+v, l0+v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c != 0 {
		goto n
	}
o:
	l = b
e:
	n = l
f:
	aj = m.G0
	m.G0 = aj + 32
	return n
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8988551, 1646, 8625433)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 6, 786690, o, o)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 0
		goto f
	}
a:
	return 0
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x - y
	if y < x {
		l = f
		goto e
	}
	Fn15660(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15879(m, 17, b, b+40)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn16110(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn16527(m, ag, 10073)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15908(m, b, 8988551, 1769)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = 0
	goto f
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r != 0 {
		goto p
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if H == 0 {
		goto r
	}
s:
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8988551, 1674, 8625433)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 6, 224, u, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
k:
	if p != 0 {
		goto m
	}
	goto c
t:
	O = m.T0[s].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	goto c
p:
	s = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if s != 0 {
		goto t
	}
	goto q
r:
	t = 0
	I = Fn15656(m, b, q, t, -1, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	goto s
n:
	S = m.G0
	d = S - 16
	m.G0 = d
	if c == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	j = T
v:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	if j <= k {
		i = k
		goto g
	}
	e = f
w:
	g = 0
	if c == g {
		h = g
		goto d
	}
	if e < 0 {
		h = g
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U <= e {
		h = g
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V+e<<2)))
	h = W
d:
	X = Fn16883(m, d+12, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn16527(m, Z, 10073)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	i = 0
g:
	m.G0 = d + 16
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i == 0 {
		goto b
	}
	goto o
u:
	j = -1
	goto v
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = ab
	goto g
x:
	w = e + 1
	if w != j {
		e = w
		goto w
	}
	goto h
	goto h
}
func Fn15842(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, z, i, A, j, k, l, B, n, C, o, e, p, q, r, s int32
	var t, c, D, d, E, u, v, F, f, G, g, w, H, x, I, J int32
	var y, K, L, N, O, P, h, Q, R, S, T int32
	var U, V, W int64
	b = Fn15906(m, 52, 8986696, 186)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	y = 0
f:
	return y
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K == 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if h != 0 {
		goto i
	}
c:
	Fn15908(m, h, 8986696, 245)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15908(m, b, 8986696, 246)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		return 0
	}
a:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A != 0 {
		goto j
	}
	j = l0 + 24
	if i != 0 {
		n = j
		goto k
	}
	k = j
l:
	l = Fn16108(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	if l == 0 {
		goto b
	}
	n = k
k:
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	V = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 0 {
		goto m
	}
	c = 16
n:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D == 0 {
		goto o
	}
p:
	d = Fn15906(m, 16, 8986696, 218)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	if d == 0 {
		goto b
	}
	u = d + 4
	v = Fn15812(m, c, u)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if v != 0 {
		g = v
		goto d
	}
	f = Fn15810(m, c, 64, 8986696, 166)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	if f != 0 {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto b
j:
	if i != 0 {
		goto b
	}
	k = l0 + 24
	goto l
m:
	e = 1
	p = o - e
	q = int32(uint32(p)>>(uint(e)%32)) | p
	r = int32(uint32(q)>>2) | q
	s = int32(uint32(r)>>4) | r
	t = int32(uint32(s)>>8) | s
	c = int32(uint32(t)>>16) | t + e
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 10097
	goto p
d:
	w = c << 6
	if w != 0 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(c - 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H == 0 {
		goto s
	}
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto u
	}
v:
	y = b
	goto f
q:
	base.MemoryFill(m, g, int32(0), w)
	goto r
s:
	x = Fn16102(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x
	if x == 0 {
		goto b
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 10098
	goto v
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn16110(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn16103(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn15908(m, Q, 8986696, 244)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, y, g, e, z, o, h, A, B, C, D, p, E, j, F, G int32
	var H, I, J, q, K, r, L, s, b, N, t, i, k, u, O, l int32
	var P, v, f, Q, R, S, T, U, V, n, W, X, Y, w, x, Z int32
	var c int32
	_ = T
	d = 0
	y = m.G0
	g = y - 16
	m.G0 = g
	e = Fn15829(m, l0, 3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	if l1 != 0 {
		goto g
	}
	o = 8
h:
	h = *(*int32)(unsafe.Add(a, uint32(e+o)))
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B == 1) == 0 {
		goto i
	}
	j = Fn15805(m, h, g+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if j != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if base.B2i32(H == 1) == 0 {
		goto j
	}
	r = Fn15805(m, h, g+4)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r != 0 {
		w = r
		goto d
	}
	s = Fn28022(m, l3)
	a = m.M
	b = Fn15905(m, s+12, 8984734, 129)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
l:
	c = d
b:
	m.G0 = g + 16
	return c
a:
	return 0
g:
	o = 4
	goto h
i:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8984734, 158, 8755056)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 15, 786703, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = d
	goto b
e:
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = Z
	goto b
c:
	if j == 0 {
		c = d
		goto b
	}
	x = j
	goto e
j:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8984734, 165, 8755056)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 15, 786704, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = d
	goto b
d:
	x = w
	goto e
m:
	if l1 != 0 {
		goto n
	}
	v = 24
o:
	f = *(*int32)(unsafe.Add(a, uint32(e+v)))
	Q = Fn16524(m, f, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q <= 0 {
		goto p
	}
	T = Fn15803(m, h, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+56))
	if V == 0 {
		w = b
		goto d
	}
	if f == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n - 1
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.B2i32(W != 0) | base.B2i32(n < 3)
f:
	Fn15908(m, b, 8984734, 62)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Y - 1
	c = d
	goto b
k:
	if l1 != 0 {
		goto q
	}
	t = 16
r:
	i = e + t
	k = b + 8
	u = s + 1
	if u != 0 {
		goto s
	}
t:
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	l = O + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l != 0 {
		goto m
	}
	Fn15908(m, b, 8984734, 136)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto l
q:
	t = 12
	goto r
s:
	base.MemoryCopy(m, k, l3, u)
	goto t
n:
	v = 20
	goto o
p:
	Fn15908(m, b, 8984734, 62)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn17269(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, s, b, t, f, u, c, v, n, g, w, o, x, y, z, A int32
	var h, B, C, D, E, i, F, G, H, I, j, k, l, J, K, L int32
	var p, N, O, P, Q, R, S, T, d, U, V, W, q int32
	var r, X, Y, Z, aa int64
	e = 0
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	switch t - 16 {
	case 0:
		f = 9132370
		goto c
	default:
		d = e
	case 8:
		goto e
	case 16:
		goto f
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15126(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15124(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	q = e
g:
	m.G0 = b + 48
	return q
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = Fn15145(m, u, f, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto h
	}
	o = n
i:
	x = Fn15137(m, o, c, l0+28, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = c
		goto b
	}
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = r
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	A = z & 251
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	h = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	X = *(*int64)(unsafe.Add(a, uint32(l0)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = X
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Fn15132(m, C, b+32, b+12, b+h, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		d = c
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	i = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Fn15132(m, F, b+32, b+12, b+i, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		d = c
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = Z
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I != 0 {
		goto j
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = Fn15137(m, O, c, l0+60, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		d = c
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	S = R & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(S)
	Fn15124(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	q = 1
	goto g
f:
	f = 9132412
	goto c
e:
	f = 9132501
	goto c
a:
	return 0
h:
	g = Fn15125(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		d = c
		goto b
	}
	o = g
	goto i
j:
	j = 2
	k = e
k:
	l = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = Fn15132(m, J, b+32, b+12, b+l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		d = c
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0+k+60))) = aa
	p = k + 8
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(p) < uint32(N) {
		j = j + 1
		k = p
		goto k
	}
	goto d
	goto d
}
func Fn17334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, X, b, Y, s, Z, d, t, u, i, c, v, aa, ab, ac, ad int32
	var ae, af, ag, ah, w, ai, x, y, z, A, B, C, e, D, E, aj int32
	var ak, al, am, F, G, H, j, I, J, an, K, ao, L, ap, aq, N int32
	var O, o, P, Q, f, R, k, g, h, S, T, ar, as, at, au, p int32
	var q, r, U, av, aw, V, W, ax, l int32
	var ay, az, aA, aB, aC, aD int64
	n = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	if uint32(l4) < 16 {
		l = n
		goto b
	}
	if l4&-2147483641 != 0 {
		l = n
		goto b
	}
	if l4 == 16 {
		goto d
	}
	if uint32(l4) < 24 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	d = l4 - 8
	if d != 0 {
		goto e
	}
f:
	t = int32(uint32(d)>>3) * 6
	u = n
g:
	i = l2 + l4 - 16
	c = t
	v = 0
h:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	ab = aa ^ c
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(ab)
	if 256 <= uint32(c) {
		goto i
	}
j:
	aB = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	w = b + 16
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, w, w, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i))) = aC
	x = 8
	y = c - 1
	z = v + x
	if uint32(z) < uint32(d) {
		i = i - x
		c = y
		v = z
		goto h
	}
	A = u + 1
	if A != 6 {
		t = y
		u = A
		goto g
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	B = d
k:
	if l1 == 0 {
		goto l
	}
	H = 0
	j = H
	I = H
m:
	J = b + 8 + j
	an = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = l1 + j
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J+L))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+L))))
	N = I | (an ^ ao) | (ap ^ aq)
	O = j + 2
	if 4 != O {
		j = O
		I = N
		goto m
	}
	if N != 0 {
		goto a
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = 16
	Q = 8
	f = int32(uint32((o^base.I32_rotr(o, P))&-16711936)>>(uint(Q)%32)) ^ base.I32_rotr(o, Q)
	if uint32(f) <= uint32(l4-P) {
		goto a
	}
	if uint32(l4&-8-8) < uint32(f) {
		goto a
	}
	R = l2 + f
	k = B - f
	g = 0
	if k == g {
		goto o
	}
	if k != 1 {
		goto p
	}
	r = g
	U = g
q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(R+r))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[67]))))
	V = U | (av ^ aw)
r:
	W = V
s:
	if W == 0 {
		l = f
		goto b
	}
a:
	Fn15911(m, l2, l4)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto c
	}
	l = 0
b:
	m.G0 = b + 32
	return l
d:
	m.T0[l5].(func(*base.Module, int32, int32, int32))(m, l3, b+16, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	s = 16
	Fn15911(m, b+s, s)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		B = 8
		goto k
	}
c:
	return 0
e:
	base.MemoryCopy(m, l2, l3+8, d)
	goto f
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	ad = ac ^ int32(uint32(c)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	af = ae ^ int32(uint32(c)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	ah = ag ^ int32(uint32(c)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(ah)
	goto j
l:
	C = 0
	e = C
	D = C
t:
	E = b + 8 + e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E+1))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))))
	F = D | (aj ^ ak) | (al ^ am)
	G = e + 2
	if 4 != G {
		e = G
		D = F
		goto t
	}
	if F == 0 {
		goto n
	}
	goto a
o:
	W = 0
	goto s
p:
	h = g
	S = g
u:
	T = R + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[67]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[70]))))
	p = S | (ar ^ as) | (at ^ au)
	q = h + 2
	if k&-2 != q {
		h = q
		S = p
		goto u
	}
	if k&1 == 0 {
		V = p
		goto r
	}
	r = q
	U = p
	goto q
}
func Fn17716(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, D, b, E, l, F, h, e, G, H, I, J, K, i, n, L int32
	var N, f, o, c, g, p, q, r, j, s, t, u, v, O, w, x int32
	var P, y, Q, z, R, A, B, S, C, T, U, V, W, X, Y, Z int32
	var aa, k int32
	_, _ = W, Y
	d = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	E = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+52))
	e = Fn15905(m, h, 8978442, 629)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		k = d
		goto c
	}
	H = Fn15941(m, b+12, e, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	J = Fn15951(m, b+12, l0+16, 32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	if l != 0 {
		goto d
	}
e:
	B = b + 40
	if B == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+12)+12))
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	C = 1
g:
	if C == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if T != h {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn15908(m, U, 8978442, 644)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	W = Fn15947(m, b+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = 1
c:
	m.G0 = b + 48
	return k
a:
	return 0
b:
	Y = Fn15947(m, b+12)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15908(m, e, 8978442, 650)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = d
	goto c
d:
	i = E
	n = d
h:
	L = Fn15934(m, b+12, 320, b+44)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	f = 0
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + c
	g = f + i
	p = *(*int32)(unsafe.Add(a, uint32(g+12)))
	q = 8
	r = *(*int32)(unsafe.Add(a, uint32(g+q)))
	j = 4
	s = *(*int32)(unsafe.Add(a, uint32(g+j)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + c
	v = 2
	O = s<<(uint(v)%32) | int32(uint32(t)>>(uint(q)%32))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(O)
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + c
	x = 6
	P = r<<(uint(j)%32) | int32(uint32(s)>>(uint(x)%32))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(P)
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + c
	Q = p<<(uint(x)%32) | int32(uint32(r)>>(uint(j)%32))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Q)
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + c
	R = int32(uint32(p) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(R)
	if uint32(f) < 1008 {
		f = f + 16
		goto i
	}
	A = n + 1
	if A != l {
		i = i + 1024
		n = A
		goto h
	}
	goto e
f:
	C = 0
	goto g
}
func Fn17717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, G, H, I, J, K, q, r, L, i, d, N, s, t, O int32
	var u, v, j, w, f, k, l, P, g, x, h, n, y, z, A, B int32
	var C, D, o, Q, R, S, T, U, V, W, p, E, X, c, Y, e int32
	var Z, aa, ab, ac int64
	b = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if F != 0 {
		e = b
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if G != 0 {
		e = b
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if l2 != I {
		e = b
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if J != 0 {
		i = b
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(K)+24))
	r = Fn15810(m, q, 1024, 8745561, 35)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = r
	if r == 0 {
		i = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = q
	i = 1
d:
	if i == 0 {
		e = b
		goto c
	}
	d = Fn15082(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l2 < 0 {
		c = b
		goto b
	}
	if d == 0 {
		c = b
		goto b
	}
	if uint32(l2) < 32 {
		c = b
		goto b
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ac
	s = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if s != 0 {
		goto g
	}
e:
	o = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = Fn15085(m, d, Q, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 1 {
		p = o
		goto f
	}
	T = Fn15090(m, d, l1, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 1 {
		p = o
		goto f
	}
	V = Fn15095(m, d, l0+48, 64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	p = base.B2i32(V == 1)
f:
	if p == 0 {
		c = b
		goto b
	}
	E = Fn15922(m, l1, l2, 8978442, 692)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = E
	c = base.B2i32(E != 0)
b:
	Fn15083(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = c
c:
	return e
a:
	return 0
g:
	t = 32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	u = l1 + t
	v = l2 - t
	j = O
	w = b
h:
	f = u
	k = v
	l = -16
i:
	if uint32(k) < 5 {
		c = b
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	g = j + l
	x = 16
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	n = 1023
	*(*int32)(unsafe.Add(a, uint32(g+x))) = h & n
	y = 20
	*(*int32)(unsafe.Add(a, uint32(g+24))) = int32(uint32(h)>>(uint(y)%32)) & n
	*(*int32)(unsafe.Add(a, uint32(g+y))) = int32(uint32(h)>>10) & n
	*(*int32)(unsafe.Add(a, uint32(g+28))) = P<<2 | int32(uint32(h)>>30)
	z = 5
	A = f + z
	B = k - z
	C = l + x
	if uint32(C) < 1008 {
		f = A
		k = B
		l = C
		goto i
	}
	D = w + 1
	if D != s {
		u = A
		v = B
		j = j + 1024
		w = D
		goto h
	}
	goto e
	goto e
}
func Fn17723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, c, I, J, d, e, k, v, f, g, l, h, w, x, n int32
	var y, o, z, A, p, B, q, C, r, s, D, t, E, i, j, F int32
	var u, K, L, G int32
	H = m.G0
	b = H - 16
	m.G0 = b
	c = 0
a:
	I = Fn15934(m, l1, 10, b+8)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I == 0 {
		goto c
	}
	d = 524288
	e = l0 + c
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	v = d - k
	f = 8904706
	g = 31
	l = v & (k - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	h = -1
	w = l ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	x = 4
	n = *(*int32)(unsafe.Add(a, uint32(e+x)))
	y = d - n
	o = y & (n - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	z = o ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = 8
	p = *(*int32)(unsafe.Add(a, uint32(e+A)))
	B = d - p
	q = B & (p - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	C = q ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(e+r)))
	D = d - s
	t = D & (s - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	E = t ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 8904705
	F = y&z | o&(j-n)
	*(*int32)(unsafe.Add(a, uint32(i))) = v&w | l&(j-k) | F<<20
	u = D&E | t&(j-s)
	K = int32(uint32(u) >> (uint(r) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(K)
	L = int32(uint32(u) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = (B&C|q&(j-p))<<(uint(A)%32) | int32(uint32(F)>>(uint(r)%32)) | u<<28
	if uint32(c) < 1008 {
		c = c + 16
		goto a
	}
	G = 1
d:
	m.G0 = b + 16
	return G
c:
	G = 0
	goto d
b:
	return 0
}
func Fn18628(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, d, q, e, f, r, g, h, c, i, s, t int32
	var j, u, k, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	b = Fn15906(m, 168, 8985796, 56)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto d
	}
e:
	g = 4
	h = b + g
	c = l0 + g
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto f
	}
	j = 0
g:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	k = 1
h:
	if k == 0 {
		goto b
	}
	S = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ah
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	y = Fn17145(m, w, x, b+148, b+156)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	C = Fn17145(m, A, B, b+152, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = E
	return b
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8985796, 58, 8425084)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 786688, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15554(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn17138(m, b+4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn15910(m, J, K, 8985796, 73)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+152))
	O = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn15910(m, N, O, 8985796, 74)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15911(m, b, 168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	Fn15908(m, b, 8985796, 85)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
d:
	f = Fn15555(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto b
	}
	goto e
f:
	s = Fn15087(m, i)
	a = m.M
	if s != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(c)+4))
		j = t
		goto g
	}
	k = 0
	goto h
}
func Fn19031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, x, b, p, y, z, j, A, q, B, r, C, D, E, k, l int32
	var n, s, F, G, t, u, H, f, c, I, J, K, v, L, N, O int32
	var w, P, Q, R, o, S, T, U, V, d, e, W, X, Y, Z, aa int32
	var g int32
	var h int64
	i = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	if l1&3 == i {
		g = i
		goto c
	}
	if l0 == 0 {
		g = i
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(r)+8))
	D = *(*int32)(unsafe.Add(a, uint32(q)+12))
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = E + B
	n = C + D
	if l1&2 != 0 {
		goto h
	}
	t = p
i:
	if l1&1 == 0 {
		goto d
	}
	if uint32(t) < 2 {
		goto d
	}
	u = Fn15906(m, l, 8977280, 292)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u != 0 {
		goto d
	}
	d = 0
	e = k
b:
	Fn15957(m, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15915(m, X, l, 8977280, 324)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, Z, n, 8977280, 325)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = d
c:
	m.G0 = b + 48
	return g
g:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8977280, 272, 8446602)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 128, j, j)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		g = j
		goto c
	}
a:
	return 0
h:
	s = Fn15905(m, n, 8977280, 280)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if s != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		t = G
		goto i
	}
	d = 0
	e = k
	goto b
d:
	f = 0
	c = Fn15956(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	J = Fn19015(m, b+8, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = f
		e = c
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if L != 2 {
		goto e
	}
	N = Fn15969(m, c, 0, 8991905, v, n)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto e
	}
	d = f
	e = c
	goto b
j:
	d = f
	e = 0
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P != 2 {
		goto f
	}
	Q = Fn15969(m, c, 0, 8426841, w, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		d = f
		e = c
		goto b
	}
f:
	o = Fn15966(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if o == 0 {
		d = f
		e = c
		goto b
	}
	T = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, o, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn16015(m, o)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = T
	e = c
	goto b
}
func Fn20120(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var w, b, d, g, x, y, z, A, B, C, D, E, F, j, l, G int32
	var h, H, n, c, o, p, q, I, J, K, L, N, O, P, Q, R int32
	var r, i, S, T, U, V, s, t, u, W, v, k, X, Y, Z, aa int32
	var ab, ac, e, f int32
	_ = N
	w = m.G0
	b = w - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+88))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+57)))
	if x&144 != 0 {
		goto c
	}
	z = 4
	*(*uint16)(unsafe.Add(a, uint32(g)+56)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = l1
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 5 <= A {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = Fn19972(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
f:
	if j == 100 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
		goto h
	}
	u = Fn19978(m, t)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u == v {
		goto i
	}
	Z = Fn19995(m, k)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	ab = Fn20114(m, k, 8580673, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	e = u
	f = ab
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	m.G0 = b + 48
	return e
c:
	Fn19987(m, g+40, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 4
	B = Fn19990(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
	goto f
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+96))
	h = *(*int32)(unsafe.Add(a, uint32(G)))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(h)+54)))
	if uint32(l) < uint32(H) {
		goto j
	}
	q = 8710982
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	J = Fn20114(m, I, 8567858, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = Fn19978(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e = 1
	f = J
	goto b
l:
	P = int32(*(*int16)(unsafe.Add(a, uint32(h)+52)))
	Q = *(*int32)(unsafe.Add(a, uint32(n+P<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = Q
	if 128 <= uint32(c) {
		goto m
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	r = R
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	i = *(*int32)(unsafe.Add(a, uint32(h)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+11)) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	V = U | 16
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(V)
	s = 0
	e = s
	f = s
	goto b
j:
	n = h + l<<2 + 84
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if 11 < uint32(c) {
		goto l
	}
	if c == 7 {
		goto o
	}
	o = 8609074
p:
	if c != 0 {
		goto q
	}
	p = 8710982
r:
	q = p
	goto k
o:
	o = 8719427
	goto p
q:
	p = o
	goto r
m:
	r = int32(uint32(c-12) >> 1)
	goto n
h:
	e = j
	f = 0
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l1
	X = Fn20114(m, k, 8887315, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = 1
	f = X
	goto b
}
func Fn20318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, s, t, d, h, u, v, w, x, i, j, y, z, A, B int32
	var c, C, D, E, e, F, k, G, H, I, J, K, l, L, n, o int32
	var N, O, P, p, q, Q, R, S, T, U, V, W, X, Y, Z, f int32
	var r, aa, ab, ac, ad int32
	_, _, _, _, _ = v, z, O, S, ab
	b = l1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if s == 0 {
		goto e
	}
	switch b - 2 {
	case 0, 2:
		goto e
	default:
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	return ad
e:
	if b == g {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(b)
	if b&1 != 0 {
		goto d
	}
	if g&5 != 1 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if t != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if 2 <= uint32(x) {
		goto k
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if c == 0 {
		goto l
	}
	if c != 1 {
		goto c
	}
m:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if 5 < uint32(e) {
		goto c
	}
	if int32(1)<<(uint(e)%32)&35 == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if F != 0 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+28))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, k, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	l = K
o:
	if l&255 == 5 {
		goto c
	}
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(L)
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if o != 0 {
		goto p
	}
q:
	if c != 1 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if Q == 0 {
		goto r
	}
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if U == 5 {
		goto g
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(V)
g:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	return X
d:
	switch b - 2 {
	case 0, 2:
		goto t
	default:
		goto b
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		goto j
	}
a:
	return 0
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if j == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	z = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, y, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	return B
h:
	Fn20239(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	return Z
f:
	if c != 0 {
		goto b
	}
	goto h
l:
	C = Fn20231(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if E == 1 {
		goto m
	}
	if C == 0 {
		goto c
	}
	goto h
n:
	l = e
	goto o
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	O = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, n, N, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto q
r:
	R = *(*int32)(unsafe.Add(a, uint32(q)+32))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, p, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto s
t:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto b
}
func Fn20396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, K, c, o, L, w, N, O, f, b, g, P, p, h, Q, R int32
	var i, j, k, x, S, T, y, z, q, A, r, B, U, V, W, C int32
	var D, l, E, s, d, e, F, t, G, u, H, X, Y, Z, I, J int32
	var v int32
	_, _ = V, Y
	n = 0
	K = m.G0
	c = K - 96
	m.G0 = c
	if l2 <= n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = *(*int32)(unsafe.Add(a, uint32(L)+40))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	f = l1
	b = n
	g = n
g:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	p = *(*int32)(unsafe.Add(a, uint32(P+f<<2)))
	if uint32(p) < uint32(N+(o+O)+8) {
		d = b
		e = g
		goto c
	}
	if uint32(o+w) <= uint32(p) {
		d = b
		e = g
		goto c
	}
	h = (p - o) & 65535
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+f<<1))))
	i = h + R
	if b <= 0 {
		l = b
		goto a
	}
	j = c + 48
	k = c
	x = b
h:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if i == S {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if h != T {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = i
	s = b
d:
	d = s
	e = g + 1
c:
	F = f + 1
	if F < l1+l2 {
		f = F
		b = d
		g = e
		goto g
	}
	if d <= 0 {
		v = e
		goto e
	}
	t = c + 48
	G = d
	u = c
k:
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	Y = Fn20392(m, l0, H, X-H)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto f
	}
	I = 4
	J = G - 1
	if J != 0 {
		t = t + I
		G = J
		u = u + I
		goto k
	}
	v = e
e:
	m.G0 = c + 96
	return v
b:
	v = 0
	goto e
a:
	E = l << 2
	*(*int32)(unsafe.Add(a, uint32(c+E))) = i
	*(*int32)(unsafe.Add(a, uint32(c+48+E))) = h
	if uint32(w) < uint32(i) {
		goto b
	}
	s = l + 1
	goto d
l:
	if b < 10 {
		l = b
		goto a
	}
	q = c + 48
	A = b
	r = c
m:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = Fn20392(m, l0, B, U-B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto f
	}
	C = 4
	D = A - 1
	if D != 0 {
		q = q + C
		A = D
		r = r + C
		goto m
	}
	l = 0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	s = b
	goto d
j:
	y = 4
	z = x - 1
	if z == 0 {
		goto l
	}
	j = j + y
	k = k + y
	x = z
	goto h
f:
	return 0
}
func Fn20525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aA, c, aB, J, aC, i, K, u, j, e, v, b, d, L, N, aD int32
	var O, P, aE, Q, R, aF, k, S, w, x, T, U, V, aG, aH, l int32
	var W, n, X, y, z, Y, Z, aa, aI, aJ, o, ab, p, ac, A, B int32
	var ad, ae, af, aK, aL, q, ag, ah, aM, f, C, D, g, ai, aj, r int32
	var aN, ak, al, E, F, am, an, s, h, ao, ap, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, G, H, aq, ar, I, as, at, aW, aX, au, av, aw, ax int32
	var ay, t, aY, az, aZ int32
	_ = aN
	aA = m.G0
	c = aA - 16
	m.G0 = c
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aB != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if J != 0 {
		goto m
	}
	i = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K == 0 {
		j = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if u <= i {
		j = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	j = u
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v&4096 != 0 {
		goto o
	}
	if e == 0 {
		t = j
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < f {
		goto p
	}
	ax = j
	ay = v
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ay
	t = ax
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = t + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(aY)+132))
	if t < az {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	Fn19984(m, l0, 9244169, c)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto r
	}
a:
	m.G0 = c + 16
	return
m:
	aC = *(*int32)(unsafe.Add(a, uint32(J)+24))
	i = aC
	goto n
o:
	b = c + 12
	if e != 0 {
		goto s
	}
t:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aM
	goto c
s:
	d = e
u:
	L = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if L == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if N <= aD {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N
d:
	O = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if O == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if P <= aE {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P
e:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if Q == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if R <= aF {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = R
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if k == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if S <= 0 {
		goto g
	}
	w = k + 8
	x = S
	T = 0
v:
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if U == 0 {
		l = x
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if V <= aG {
		l = x
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	l = aH
h:
	W = T + 1
	if W < l {
		w = w + 16
		x = l
		T = W
		goto v
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if n == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)))
	if X <= 0 {
		goto i
	}
	y = n + 8
	z = X
	Y = 0
w:
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if Z == 0 {
		o = z
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa <= aI {
		o = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	o = aJ
j:
	ab = Y + 1
	if ab < o {
		y = y + 16
		z = o
		Y = ab
		goto w
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if p == 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if ac <= 0 {
		goto k
	}
	A = p + 8
	B = ac
	ad = 0
x:
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if ae == 0 {
		q = B
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if af <= aK {
		q = B
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aL
l:
	ag = ad + 1
	if ag < q {
		A = A + 16
		B = q
		ad = ag
		goto x
	}
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if ah != 0 {
		d = ah
		goto u
	}
	goto t
p:
	C = e + 8
	D = f
	g = j
	ai = 0
y:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj != 0 {
		goto z
	}
	E = D
	F = g
A:
	am = ai + 1
	if am < E {
		C = C + 16
		D = E
		g = F
		ai = am
		goto y
	}
	an = f & 3
	s = 0
	if 4 <= uint32(f) {
		goto B
	}
	aq = s
	ar = s
C:
	I = ar<<4 + e + 8
	as = aq
	at = an
D:
	aW = *(*int32)(unsafe.Add(a, uint32(I)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	au = aX | as
	av = at - 1
	if av != 0 {
		I = I + 16
		as = au
		at = av
		goto D
	}
	aw = au
E:
	ax = F
	ay = aw&4194824 | v
	goto q
z:
	r = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	aN = base.B2i32(g < r)
	if g < r {
		goto F
	}
	ak = D
G:
	if g < r {
		goto H
	}
	al = g
I:
	E = ak
	F = al
	goto A
F:
	ak = f
	goto G
H:
	al = r
	goto I
B:
	h = e + 56
	ao = s
	ap = s
J:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(h-16)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(h-32)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(h-48)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	G = aP | (aR | (aT | (aV | ao)))
	H = ap + 4
	if f&2147483644 != H {
		h = h - -64
		ao = G
		ap = H
		goto J
	}
	if an == 0 {
		aw = G
		goto E
	}
	aq = G
	ar = H
	goto C
r:
	return
}
func Fn20877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, r, B, C, D, E, F, c, e, f, G, H, s, I, J int32
	var K, b, t, L, N, O, P, g, Q, u, v, h, i, j, R, S int32
	var w, T, U, x, V, W, y, X, Y, k, l, n, o, z, Z, aa int32
	var p, A, ab, ac int32
	_ = O
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	r = 514
	if q&r != r {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if B != 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = d
	e = C
d:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if f&2 == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if G != 1 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = H
b:
	if e != 0 {
		goto g
	}
h:
	return
c:
	if q&1 != 0 {
		c = d
		e = 0
		goto d
	}
	D = Fn19937(m, d, 1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l2)))
		c = F
		e = D
		goto d
	}
a:
	return
e:
	if f&16 != 0 {
		goto i
	}
	if f&1 != 0 {
		b = 0
		goto b
	}
	J = Fn20054(m, c, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = J
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f&1024 == 0 {
		b = s
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	b = I + s
	goto b
j:
	Fn20064(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+120))
	if N <= b {
		goto k
	}
	g = Fn19930(m, base.I64_extend_i32_s(b)+1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == 0 {
		goto j
	}
	if b <= 0 {
		goto f
	}
	u = b & 3
	v = 0
	if 4 <= uint32(b) {
		goto l
	}
	l = v
m:
	n = l + e
	o = l + g
	z = u
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aa)
	p = 1
	A = z - p
	if A != 0 {
		n = n + p
		o = o + p
		z = A
		goto n
	}
f:
	Fn20062(m, l0, g, b, 1, 14052)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	O = Fn19988(m, t, 8766842, -1, 1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
l:
	h = v
o:
	i = h + g
	j = h + e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	w = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+w))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(i+w))) = uint8(U)
	x = 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j+x))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(i+x))) = uint8(W)
	y = 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+y))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[72]))))
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(Y)
	k = h + 4
	if b&2147483644 != k {
		h = k
		goto o
	}
	if u == 0 {
		goto f
	}
	l = k
	goto m
}
func Fn21226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, h, v, c, w, i, x, y, z, A, j, B, C, k, D int32
	var E, F, d, G, H, I, J, K, f, L, N, O, g, P, Q, l int32
	var R, S, b, T, U, e, n, V int32
	var o, p, q, r, s int64
	_ = N
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if h != 0 {
		goto h
	}
i:
	x = Fn19928(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	if z == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	j = m.T0[A].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(C) <= 15 {
		goto k
	}
l:
	o = *(*int64)(unsafe.Add(a, _consts[76]))
	if o <= 0 {
		goto b
	}
	p = base.I64_extend_i32_s(j)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[77])))
	if q < o-p {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[79]))
	if r == 0 {
		goto b
	}
	if q < r-p {
		goto b
	}
c:
	if l2 != 0 {
		goto n
	}
f:
	n = 7
o:
	V = m.G0
	m.G0 = V + 32
	return n
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	n = 0
	goto o
e:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	e = b
	goto d
j:
	Q = *(*int32)(unsafe.Add(a, _consts[80]))
	l = m.T0[Q].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l != 0 {
		b = l
		goto e
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, _consts[80]))
	d = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[81]))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[77]))
	f = I + K
	*(*int32)(unsafe.Add(a, _consts[77])) = f
	L = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(L) < uint32(f) {
		goto p
	}
q:
	N = 25704452
	O = *(*int32)(unsafe.Add(a, _consts[83]))
	g = O + 1
	*(*int32)(unsafe.Add(a, _consts[83])) = g
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(g) <= uint32(P) {
		b = d
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = g
	b = d
	goto e
m:
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		e = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.T0[k].(func(*base.Module, int32))(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = c
	goto d
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = h
s:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w == v {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		c = i
		goto s
	}
	goto i
a:
	return 0
k:
	*(*int32)(unsafe.Add(a, _consts[75])) = 16
	goto l
p:
	*(*int32)(unsafe.Add(a, _consts[82])) = f
	goto q
n:
	m.T0[l2].(func(*base.Module, int32))(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn21316(m *base.Module, l0 int32, l1 float64, l2 int32) int32 {
	a := m.M
	var G, o, H, e, p, q, I, J, K, L, r, j, N, O, s, f int32
	var h, k, g, c, t, u, i, b, P, Q, v, l, R, n, w, S int32
	var x, T, U, V, y, z, W, A, X, d int32
	var B, C float64
	var D, Y, E, Z, F, aa int64
	_ = U
	G = l2
	o = 0
	H = m.G0
	e = H - 32
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p < q {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = Fn19928(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K != 0 {
		d = o
		goto a
	}
	r = q<<1 + 8
	j = Fn19932(m, J, base.I64_extend_i32_u(r*24))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if j == 0 {
		d = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = j
	f = O
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + 1
	h = s + f*24
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(G)
	*(*float64)(unsafe.Add(a, uint32(h))) = l1
	if f <= 0 {
		goto f
	}
	k = l0 - -64
	g = h
	c = f
g:
	B = *(*float64)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = 1
	i = int32(uint32(c-u) >> (uint(u) % 32))
	b = t + i*24
	C = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(B, C) == 0 {
		goto h
	}
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)))
	v = c * 24
	l = t + v
	Y = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Z = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = R + v
	*(*int64)(unsafe.Add(a, uint32(n))) = D
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	if 8 < uint32(c) {
		goto c
	}
	w = i + 1
	if 4 <= uint32(c) {
		goto j
	}
	y = 2
	z = k + w<<(uint(y)%32)
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	A = k + c<<(uint(y)%32) + 4
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	*(*int32)(unsafe.Add(a, uint32(A))) = W
c:
	if i != 0 {
		g = b
		c = i
		goto g
	}
	d = b
a:
	m.G0 = e + 32
	return d
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = I
	f = p
	goto e
b:
	return 0
f:
	d = h
	goto a
h:
	if base.F64_gt(B, C) != 0 {
		d = g
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if uint32(Q) <= uint32(P) {
		d = g
		goto a
	}
	goto i
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = k + w<<2
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = Fn21298(m, S, T)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto c
}
func Fn22048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, P, c, n, Q, t, i, u, j, R, o, h, f, S, T, v int32
	var w, x, y, z, A, U, V, B, W, X, Y, Z, e, p, q, r int32
	var aa, C, ab, D, ac, ad, ae, E, af, F, G, ag, H, ah, ai, aj int32
	var g, k, I, s, ak, J, al, am, an, l, K, L, ao, ap, N, O int32
	var aq, ar, as, b int32
	d = 0
	P = m.G0
	c = P - 32
	m.G0 = c
	n = l4 & 3
	if n == d {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(Q+l2<<2+192)))
	if t == 0 {
		goto e
	}
	i = t
	u = d
	j = n
j:
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R != 25521112 {
		g = u
		k = j
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = 0
	if h == l3 {
		goto k
	}
	if h == 0 {
		e = f
		goto b
	}
	if l3 == 0 {
		e = f
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+20)))
	if S != T {
		e = f
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+22)))
	w = 1
	x = v & w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+22)))
	if x != y&w {
		e = f
		goto b
	}
	if (v^y)&6 != 0 {
		e = f
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if x == 0 {
		goto l
	}
	V = Fn28015(m, A, z)
	a = m.M
	if V != 0 {
		e = f
		goto b
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if B != W {
		e = f
		goto b
	}
	if B != 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	Z = Fn21953(m, X, Y)
	a = m.M
	e = base.B2i32(Z != 0)
b:
	p = e
f:
	if p == 0 {
		goto o
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o)+28)))
	r = j & (q ^ -1)
	if r&255 == 0 {
		b = d
		goto a
	}
	if q&3 == 0 {
		goto g
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+30)))
	if aa&1 != 0 {
		goto g
	}
	C = j | q
	*(*uint8)(unsafe.Add(a, uint32(o)+28)) = uint8(C)
	if l0 == 0 {
		b = d
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ab&8 == 0 {
		b = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if D != 0 {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, _consts[85]))
	if ae <= 0 {
		b = d
		goto a
	}
q:
	E = C & 255
	if uint32(E) <= 7 {
		goto r
	}
	F = 9139163
s:
	G = r & 255
	if uint32(G) <= 7 {
		goto t
	}
	H = 9139163
u:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	Fn21525(m, l0, 8430843, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	b = d
a:
	m.G0 = c + 32
	return b
h:
	b = 0
	goto a
i:
	if l3 == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	if ao == l3 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	N = base.B2i32(l3 == ap)
x:
	O = Fn22049(m, c+28, l0, l3, L&255, l5, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	if O != 0 {
		b = O
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn21370(m, l0, l1, l2, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto c
	}
	goto h
e:
	if n == 0 {
		goto h
	}
	L = n
	goto i
y:
	if g == 0 {
		L = k
		goto i
	}
	s = Fn22049(m, c+28, l0, l3, k&255, l5, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	if s != 0 {
		b = s
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = J
z:
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if K != 0 {
		l = K
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = al
	b = s
	goto a
d:
	I = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if I != 0 {
		i = I
		u = g
		j = k
		goto j
	}
	goto y
k:
	p = 1
	goto f
l:
	U = Fn21953(m, A, z)
	a = m.M
	if U != 0 {
		goto m
	}
	e = f
	goto b
n:
	p = 1
	goto f
o:
	g = i
	k = j
	goto d
g:
	g = i
	k = r
	goto d
p:
	ac = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if ac <= 0 {
		b = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	if 0 < ad {
		goto q
	}
	b = d
	goto a
r:
	af = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[86])))
	F = af
	goto s
t:
	ag = *(*int32)(unsafe.Add(a, uint32(G<<2)+uint32(_consts[86])))
	H = ag
	goto u
c:
	return 0
v:
	b = 2
	goto a
w:
	N = 1
	goto x
}
func Fn22841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, u, v, b, w, j, x, y, z, A, k, B, C, D, e, f int32
	var l, n, E, F, G, H, c, g, I, J, K, L, o, p, N, O int32
	var q, P, Q, h, r, R, S, s, T, U, t, V, W int32
	var d int64
	i = 0
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < i {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if w != 0 {
		goto e
	}
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 0 < P {
		goto g
	}
h:
	W = m.G0
	m.G0 = W + 32
	return 1
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < D {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -16
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	q = O
n:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q - 1
	goto f
i:
	q = j
	goto n
a:
	return 0
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 24
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
l:
	e = b + 48
	f = l0 + 332
	l = i
o:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if E != 0 {
		goto p
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b+68+H<<2)))
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e-16))) = g
	I = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if I == g {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if J == 0 {
		goto c
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(n)+24))
	L = *(*int32)(unsafe.Add(a, uint32(b+132+K<<2)))
	base.MemoryFill(m, L, int32(0), int32(256))
c:
	o = 4
	p = l + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if p < N {
		e = e + o
		f = f + o
		l = p
		goto o
	}
	goto m
p:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if G != 0 {
		goto c
	}
	goto q
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	h = l1
	r = 0
r:
	R = Fn22844(m, l0, b+196)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto s
	}
t:
	t = r + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if t < V {
		h = h + 4
		r = t
		goto r
	}
	goto h
s:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	U = int32(int64(T) | int64(int32(1)<<(uint(Q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(U)
	goto t
}
func Fn23193(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, i, n, o, c, p, q, r, d, s, t, u, e, v int32
	var w, x, f, y, z, A, g, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, h, R, S, j, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = E, G, I, K, N, P, R, T, V, X, Z, ab, ad, af, ah, aj
	_, _, _, _, _, _, _, _ = al, an, ap, ar, at, av, ax, az
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23894420
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if b != 0 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		goto l
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if g != 0 {
		goto n
	}
b:
	E = Fn26714(m, l0+4480)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26714(m, l0+4408)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26714(m, l0+4344)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn26714(m, l0+4280)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26714(m, l0+4216)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn26714(m, l0+4152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	h = 4088
o:
	R = Fn26714(m, l0+h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = h + -64
	if j != 1016 {
		h = j
		goto o
	}
	T = Fn26714(m, l0+1016)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26714(m, l0+952)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn26714(m, l0+888)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = Fn26714(m, l0+824)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn26714(m, l0+760)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn26714(m, l0+696)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26714(m, l0+632)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26714(m, l0+568)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn26714(m, l0+504)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = Fn26714(m, l0+440)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn26714(m, l0+376)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn26714(m, l0+312)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26714(m, l0+248)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn26714(m, l0+184)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26714(m, l0+120)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26714(m, l0+56)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = Fn25590(m, l0+4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = m.G0
	m.G0 = aB + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != 0 {
		goto p
	}
q:
	Fn24939(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto e
p:
	Fn26438(m, i)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto q
	}
a:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32))(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto m
n:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32))(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24051(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, b, i, d, c, f, j, k, l, n, o, p, g, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = q, s, u, w, y, A, C, E, G, I, K, N, P, R, T, V
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = 23920756
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23919108
	Fn23811(m, l0+4384)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	b = l0 + 68
	Fn24046(m, l0+3096)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = e
c:
	c = b + d
	f = c + 2972
	*(*int32)(unsafe.Add(a, uint32(f))) = 23919316
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+3012))))
	if j != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = 23918308
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+2984))))
	if n != 0 {
		goto f
	}
g:
	g = d - 52
	if g != -624 {
		d = g
		goto c
	}
	q = Fn24049(m, l0+1340)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+832)) = 23919424
	s = Fn26714(m, l0+1276)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26714(m, l0+1212)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 23919564
	w = Fn26714(m, l0+1144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn24048(m, l0+968)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26714(m, l0+904)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn24048(m, l0+728)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 23919564
	E = Fn26714(m, l0+656)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 23919564
	G = Fn26714(m, l0+580)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 23919564
	I = Fn26714(m, l0+508)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 23919564
	K = Fn26714(m, l0+436)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 23919564
	N = Fn26714(m, l0+364)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 23919564
	P = Fn26714(m, l0+292)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 23919564
	R = Fn26714(m, l0+216)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23919564
	T = Fn26714(m, l0+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23919564
	V = Fn26714(m, l0+72)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if X != 0 {
		goto h
	}
b:
	return l0
a:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+3004)))
	Fn25474(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+2976)))
	Fn25474(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn25474(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, e, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = j, n, q, t, x, B, E, H, L, Q, T, W, aa, ae
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if g&1 != 0 {
		goto d
	}
e:
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	d = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if d < c {
		goto f
	}
	e = d >> 5
g:
	j = Fn26711(m, l4, c, e, 23940652, 0, 3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if l0|l1|l2 == 0 {
		goto b
	}
	if l3 != 0 {
		goto h
	}
	p = 43
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(p)
	q = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
i:
	if l0 <= 9 {
		goto j
	}
	v = base.I32_div_u_s(l0, int32(10))
	w = v + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(w)
	x = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
k:
	z = base.I32_rem_s(l0, int32(10))
	A = z + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	B = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(D)
	E = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l1 <= 9 {
		goto l
	}
	J = base.I32_div_u_s(l1, int32(10))
	K = J + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(K)
	L = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
m:
	O = base.I32_rem_s(l1, int32(10))
	P = O + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(P)
	Q = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	S = 58
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(S)
	T = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if l2 <= 9 {
		goto n
	}
	Y = base.I32_div_u_s(l2, int32(10))
	Z = Y + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(Z)
	aa = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
c:
	ac = base.I32_rem_s(l2, int32(10))
	ad = ac + 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(ad)
	ae = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return l4
d:
	h = 2
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(h)
	goto e
f:
	e = i
	goto g
a:
	return 0
h:
	l = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(l)
	n = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto i
j:
	s = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(s)
	t = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto k
l:
	G = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(G)
	H = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto m
n:
	V = 48
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(V)
	W = Fn26695(m, l4, b+14, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, d, g, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N int32
	var O, P, Q, R int64
	e = m.G0
	b = e - 192
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < f {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 8746366
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn25640(m, l0, l1, b+32, l3)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if i != 0 {
		goto b
	}
	if l1 == 0 {
		goto f
	}
	c = l1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	l = Fn28022(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn26499(m, b+128, b+24, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn25459(m, l0, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if p != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < s {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8877431
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	Fn25640(m, b+128, l1, b+16, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn25459(m, l0, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if w != 0 {
		goto j
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	Fn25636(m, b+128, l1, b+108)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if 0 < C {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	R = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn26499(m, b+52, b+8, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn25459(m, l0, b+52)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if H == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25474(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
d:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+136)))
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25474(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 192
	return
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	goto b
a:
	return
f:
	j = Fn25585(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = j
	goto g
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25474(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn25474(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25677(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, h, G, f, v, H, i, j, b, I, J, K, k, w, l int32
	var L, n, e, N, o, p, x, y, z, A, B, q, r, c, C, D int32
	var O, s, t, E, F, d int32
	_ = O
	g = 0
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	h = base.I32_extend16_s(u)
	if u&17 != 0 {
		f = g
		goto b
	}
	if h&2 != 0 {
		f = l0 + 6
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = G
b:
	v = -2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 0 {
		goto f
	}
	i = h >> 5
g:
	if i <= 0 {
		l = g
		goto c
	}
	j = f
h:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(b) <= 255 {
		goto i
	}
	if uint32(b) < 8206 {
		goto d
	}
	if uint32(b) <= 12336 {
		goto j
	}
	if 264 < uint32((b+706)&65535) {
		goto d
	}
	k = base.B2i32(uint32((b+443)&65535) < 65275)
e:
	if k != 0 {
		l = g
		goto c
	}
d:
	w = j + 2
	if uint32(w) < uint32(f+i<<1) {
		j = w
		goto h
	}
	l = 1
c:
	if l == 0 {
		d = v
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n < 0 {
		goto k
	}
	e = n >> 5
l:
	if e <= 0 {
		d = v
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto m
	}
	o = N
n:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if p == 48 {
		goto o
	}
	if 8 < uint32((p-49)&65535) {
		d = -1
		goto a
	}
	z = p - 48
	if e == 1 {
		d = z
		goto a
	}
	A = z
	B = 0
p:
	q = e - 1
	r = o + 2
	c = A
	C = B
q:
	if q == 0 {
		goto r
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if 9 < uint32((D-48)&65535) {
		goto s
	}
	O = base.B2i32(214748363 < c)
	if 214748363 < c {
		goto t
	}
	s = c*10 + D - 48
u:
	if 214748363 < c {
		goto v
	}
	t = C
w:
	E = q - 1
	if E != 0 {
		q = E
		r = r + 2
		c = s
		C = t
		goto q
	}
	if t&255 != 0 {
		goto x
	}
	F = s
y:
	d = F
a:
	return d
f:
	i = H
	goto g
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))))
	k = I & 1
	goto e
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+-8192)>>5))+uint32(_consts[91]))))
	K = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[92])))
	k = int32(uint32(K)>>(uint(b)%32)) & 1
	goto e
k:
	e = L
	goto l
m:
	o = l0 + 6
	goto n
o:
	x = 1
	y = 0
	if e != x {
		A = y
		B = x
		goto p
	}
	d = y
	goto a
r:
	return -1
s:
	return -1
t:
	s = c
	goto u
v:
	t = 1
	goto w
x:
	F = -2
	goto y
}
func Fn25850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, l, x, n, y, o, z, j, A, B, C, p, D, E, e int32
	var b, F, G, H, f, g, I, J, K, L, N, O, q, P, h, Q int32
	var R, S, r, s, T, t, U, V, k, u, W, c, i int32
	var X, Y, v int64
	_ = D
	w = m.G0
	d = w - 16
	m.G0 = d
	if l0 != l1 {
		goto e
	}
f:
	m.G0 = d + 16
	return
e:
	if l0 != l1 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if j != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	p = 112
	D = Fn26992(m, l0+p, l1+p, d+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	b = l0 + 264
	if e == b {
		goto b
	}
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = b
	f = l1 + 264
	g = *(*int32)(unsafe.Add(a, uint32(l1)+260))
	if g == 0 {
		goto c
	}
	if f == g {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = K
c:
	X = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = Y
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if O == 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if q != 0 {
		goto m
	}
n:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	if h != 0 {
		goto o
	}
p:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	Fn25474(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if s == r {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if t == 0 {
		goto d
	}
	U = Fn25472(m, t<<2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+292)) = U
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+232))
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = u
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+288)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+288)) = uint8(W)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*uint16)(unsafe.Add(a, uint32(c)+536)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	v = 0
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+36)) = v
	Fn21858(m, i+4)
	a = m.M
	goto f
g:
	l = 4
	Fn25597(m, l0+l, l1+l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 40
	Fn25597(m, l0+n, l1+n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 76
	Fn25597(m, l0+o, l1+o)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto h
	}
a:
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32))(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = b
	goto l
m:
	Fn25891(m, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = h
	goto p
}
func Fn26597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, x, c, d, b, j, h, e, k, f, g, y, l, n, z, A int32
	var B, C, o, D, p, E, F, q, r, s, t, u, G, H, v, I int32
	var w, J, K, L, N int32
	_ = L
	i = 0
	x = m.G0
	c = x - 16
	m.G0 = c
	if i < l1 {
		goto e
	}
	d = i
f:
	if 1114111 <= d {
		goto g
	}
	b = d
h:
	j = 0
	if j < l2 {
		goto i
	}
	h = j
j:
	if 1114111 <= h {
		goto k
	}
	e = h
l:
	if uint32(d) < uint32(e) {
		goto m
	}
	if b != e {
		goto c
	}
	L = Fn26600(m, l0, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return l0
e:
	d = l1
	goto f
g:
	b = 1114111
	goto h
i:
	h = l2
	goto j
k:
	e = 1114111
	goto l
m:
	k = 1
	f = e + k
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&k == 0 {
		goto d
	}
	if g != 1 {
		goto n
	}
	n = -2
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if z|A != 0 {
		goto d
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if B&1 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = C + g<<2
	if b == n {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o-4))) = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 <= 1114110 {
		goto q
	}
	G = Fn26598(m, l0, p+1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(I+v<<2))) = 1114112
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if w == 0 {
		goto c
	}
	Fn25474(m, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	Fn26599(m, l0, c+4, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(y+g<<2-8)))
	if b < l {
		goto d
	}
	n = l
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(o-8))) = f
	if f != 1114112 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D - 1
	goto b
q:
	E = Fn26598(m, l0, p+2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q + r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = 2
	*(*int32)(unsafe.Add(a, uint32(s+q<<(uint(t)%32)))) = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + r
	*(*int32)(unsafe.Add(a, uint32(s+u<<(uint(t)%32)))) = 1114112
	goto b
a:
	return 0
}
func Fn27075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, f, g, h, n, o, e, D, p, E, b, i, j, q, F, r int32
	var s, G, t, k, c, u, H, v, w, d, I, J, x, K, L, y int32
	var N, O, z, P, A, Q, R, S, l, B, T int32
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g <= f {
		goto g
	}
h:
	if l2 < 0 {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b < l2 {
		l = 1
		goto b
	}
	if uint32(b) <= uint32(l2) {
		goto c
	}
	i = (b - l2) & 3
	if i != 0 {
		goto j
	}
	k = b
k:
	if 4294967292 < uint32(l2-b) {
		goto c
	}
	c = k<<2 - 8
	u = k
l:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = H + c
	w = 8
	d = 4
	I = *(*int32)(unsafe.Add(a, uint32(v+d)))
	*(*int32)(unsafe.Add(a, uint32(v+w))) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = J + c
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x+d))) = K
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = L + c
	N = *(*int32)(unsafe.Add(a, uint32(y-d)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = O + c
	P = *(*int32)(unsafe.Add(a, uint32(z-w)))
	*(*int32)(unsafe.Add(a, uint32(z-d))) = P
	A = u - d
	if uint32(l2) < uint32(A) {
		c = c - 16
		u = A
		goto l
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(Q+l2<<2))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = R + 1
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	if S <= 0 {
		goto d
	}
a:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto d
	}
	m.T0[B].(func(*base.Module, int32))(m, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
d:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	goto a
g:
	if 1073741823 < g {
		goto m
	}
	h = 1
	n = g << (uint(h) % 32)
	o = f + h
	if o < n {
		goto n
	}
	e = o
o:
	if 536870911 < uint32(e) {
		l = h
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = Fn25473(m, D, e<<2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
	if p == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
n:
	e = n
	goto o
e:
	return
p:
	l = 7
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
j:
	j = b << 2
	q = i
q:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = F + j
	s = 4
	G = *(*int32)(unsafe.Add(a, uint32(r-s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	t = q - 1
	if t != 0 {
		j = j - s
		q = t
		goto q
	}
	k = b - i
	goto k
}
func Fn27840(m *base.Module, l0 int32) {
	a := m.M
	var t, W, X, c, u, A, b, B, C, g, Y, n, D, Z, aa, E int32
	var ab, ac, ad, v, F, o, G, d, p, w, x, H, ae, I, q, y int32
	var h, J, K, i, z, r, L, j, N, O, e, k, af, s, P, ag int32
	var ah, Q, ai, aj, ak, R, S, l, T, al, U, f, V int32
	_, _ = ac, aj
	t = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == t {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if al == 0 {
		goto g
	}
	U = l0 + 8
h:
	f = *(*int32)(unsafe.Add(a, uint32(U)))
	if f == f {
		goto i
	}
	V = f
j:
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	if f != f {
		goto h
	}
	return
f:
	X = m.G0
	c = X - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if u != 0 {
		goto k
	}
	A = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b = l0 + 32
	if u != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = 0
	if o == G {
		i = o
		z = base.B2i32(o != G)
		r = t
		goto c
	}
	d = o
	p = t
	w = -1
o:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x != 0 {
		goto p
	}
	H = 1
q:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = H
	if x != 0 {
		goto r
	}
	if p != 0 {
		goto s
	}
	I = d
t:
	q = I
	y = w - 1
u:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 0
	K = base.B2i32(h != J)
	if y == J {
		i = h
		z = K
		r = q
		goto c
	}
	if h != 0 {
		d = h
		p = q
		w = y
		goto o
	}
	i = h
	z = K
	r = q
c:
	if z != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i
x:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != j {
		goto y
	}
	N = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if j != j {
		goto x
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O != 0 {
		goto A
	}
B:
	if r == 0 {
		goto C
	}
	S = r + 12
D:
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	if l != l {
		goto E
	}
	T = 0
F:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if l != l {
		goto D
	}
C:
	m.G0 = c + 16
	return
k:
	A = u
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 1 {
		goto G
	}
	C = B
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = C
I:
	g = 2
	Y = m.G0
	n = Y - 16
	m.G0 = n
	D = -100
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z != g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if aa != g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	E = D + 2
	if E != 0 {
		D = E
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == ab {
		goto d
	}
a:
	m.G0 = n + 16
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		goto K
	}
	F = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if v != 0 {
		goto I
	}
	goto n
G:
	C = 2
	goto H
d:
	ac = Fn28033(m, b, g, 0)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad == g {
		goto d
	}
	goto a
K:
	F = v
	goto L
p:
	H = x
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c + 12
	ae = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae + 1
	q = p
	y = w
	goto u
s:
	I = p
	goto t
v:
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if L != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto w
M:
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	goto N
y:
	N = j
	goto z
A:
	e = O
O:
	k = c + 12
	af = m.G0
	s = af - 16
	m.G0 = s
	P = -100
P:
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if ag != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	Q = P + 2
	if Q != 0 {
		P = Q
		goto P
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == ai {
		goto e
	}
b:
	m.G0 = s + 16
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if R != 0 {
		e = R
		goto O
	}
	goto B
e:
	aj = Fn28033(m, k, e, 0)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak == e {
		goto e
	}
	goto b
E:
	T = l
	goto F
g:
	return
i:
	V = f + 1
	goto j
}
func Fn28021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, I, J, K, u, j, L, N, k, O, P, v, Q, l, R, S int32
	var n, T, C, w, o, U, V, p, W, X, Y, c, b, d, e, aj int32
	var x, y, D, E, Z, F, aa, ab, G, q, r, s, f, g, h, z int32
	var A, ac, ad, H, ae, af, ag, t, B, ak, ah, ai, al int32
	if l2 == 0 {
		goto f
	}
	i = l2 - 1
	if (l0^l1)&3 != 0 {
		goto g
	}
	I = 0
	if l1&3 == I {
		goto e
	}
	if i == 0 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
	if J == 0 {
		goto h
	}
	K = 1
	u = l0 + K
	j = l2 - 2
	L = 0
	N = base.B2i32(j != L)
	k = l1 + K
	if k&3 == L {
		c = u
		b = k
		d = j
		e = N
		goto a
	}
	if j == 0 {
		c = u
		b = k
		d = j
		e = N
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(O)
	if O == 0 {
		f = u
		g = k
		h = j
		goto b
	}
	P = 2
	v = l0 + P
	Q = 3
	l = l2 - Q
	R = 0
	S = base.B2i32(l != R)
	n = l1 + P
	if n&Q == R {
		c = v
		b = n
		d = l
		e = S
		goto a
	}
	if l == 0 {
		c = v
		b = n
		d = l
		e = S
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(T)
	if T == 0 {
		f = v
		g = n
		h = l
		goto b
	}
	C = 3
	w = l0 + C
	o = l2 - 4
	U = 0
	V = base.B2i32(o != U)
	p = l1 + C
	if p&C == U {
		c = w
		b = p
		d = o
		e = V
		goto a
	}
	if o == 0 {
		c = w
		b = p
		d = o
		e = V
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(W)
	if W == 0 {
		f = w
		g = p
		h = o
		goto b
	}
	X = 4
	Y = l2 - 5
	c = l0 + X
	b = l1 + X
	d = Y
	e = base.B2i32(Y != 0)
a:
	if e == 0 {
		t = c
		B = b
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aj == 0 {
		q = c
		r = b
		s = d
		goto d
	}
	if uint32(d) < 4 {
		q = c
		r = b
		s = d
		goto d
	}
	x = c
	y = b
	D = d
i:
	E = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = -2139062144
	if (16843008-E|E)&Z != Z {
		f = x
		g = y
		h = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = E
	F = 4
	aa = x + F
	ab = y + F
	G = D - F
	if 3 < uint32(G) {
		x = aa
		y = ab
		D = G
		goto i
	}
	q = aa
	r = ab
	s = G
d:
	if s == 0 {
		t = q
		B = r
		goto c
	}
	f = q
	g = r
	h = s
b:
	z = f
	A = g
	ac = h
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ad)
	if ad == 0 {
		t = z
		B = A
		goto c
	}
	H = 1
	ae = z + H
	af = A + H
	ag = ac - H
	if ag != 0 {
		z = ae
		A = af
		ac = ag
		goto j
	}
	t = ae
	B = af
c:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ak)
	ah = t
	ai = B
k:
	al = Fn28022(m, ai)
	a = m.M
	return al + (ah - l0)
f:
	ah = l0
	ai = l1
	goto k
g:
	q = l0
	r = l1
	s = i
	goto d
e:
	c = l0
	b = l1
	d = i
	e = base.B2i32(i != I)
	goto a
h:
	f = l0
	g = l1
	h = i
	goto b
}
