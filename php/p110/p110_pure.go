//go:build !arm64 && !amd64

package p110

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p109"
	"unsafe"
)

func Fn128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, aR, b, h, P, aS, y, aT, aU, Q, aV, aW, d, z, R, S int32
	var aX, T, aY, aZ, f, A, U, V, a0, W, a1, a2, e, B, X, Y int32
	var a3, Z, a4, a5, g, C, D, E, aa, ab, a6, ac, a7, a8, i, F int32
	var ad, ae, a9, af, ba, bb, j, k, l, ag, ah, ai, aj, bc, n, o int32
	var p, q, r, c, bd, G, be, s, bf, bg, H, ak, al, bh, bi, bj int32
	var I, bk, J, bl, t, bm, bn, bo, am, w, an, ao, ap, bp, x, aq int32
	var ar, as, bq, br, at, bs int32
	var au, av, aw, K, L, ax, ay, az, aA, aB, N, aC, aD, aE, u, bt int64
	var bu, aF, bv, O, bw, bx, aG, aH, aI, aJ, aK, aL, aM, by, aN, aO int64
	var aP, bz, bA, bB, bC, bD, bE, aQ int64
	_, _ = bf, bm
	v = 0
	aR = m.G0
	b = aR - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-7) <= 4294967289 {
		goto k
	}
	y = l0 + 48
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 4 {
		goto l
	}
	Q = 1
	aV = Fn9548(m, y, b+28, Q)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		goto e
	}
	j = y
	k = v
	l = Q
c:
	ag = 9
	ah = j
	ai = k
	aj = l
m:
	Fn9525(m, ag, aj, 0, ai, ah)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
b:
	c = Fn319(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	if l2 != 0 {
		goto n
	}
	I = Fn117(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if I == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	J = b + 32
	bl = m.G0
	t = bl - 16
	m.G0 = t
	if J != 0 {
		goto o
	}
p:
	m.G0 = t + 16
	bz = *(*int64)(unsafe.Add(a, uint32(b)+32))
	Fn342(m, c, bz)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	am = I
q:
	bA = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bA
	if o == 0 {
		goto r
	}
s:
	if p == 0 {
		goto t
	}
u:
	if n == 0 {
		goto v
	}
w:
	if q == 0 {
		goto x
	}
y:
	if r == 0 {
		goto z
	}
A:
	Fn338(m, c, am)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	x = b + 32
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if uint64(aQ-2147483648) <= 18446744069414584319 {
		goto B
	}
	if x != 0 {
		goto C
	}
D:
	ar = base.I32_wrap_i64(aQ)
E:
	as = ar
F:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn320(m, c)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if bq != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto d
H:
	n = g
	o = f
	p = e
	q = i
	r = 0
	goto b
k:
	P = 1
	Fn9524(m, P, 6)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		ag = P
		ah = v
		ai = v
		aj = v
		goto m
	}
a:
	return
e:
	d = 1
	if h == d {
		n = d
		o = d
		p = d
		q = d
		r = d
		goto b
	}
	z = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R != 4 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aX
	f = 0
f:
	if uint32(h) < 3 {
		goto J
	}
	A = l0 + 80
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if U != 4 {
		goto K
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a0
	e = 0
g:
	if h == 3 {
		goto L
	}
	B = l0 + 96
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if X != 4 {
		goto M
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a3
	g = 0
h:
	if 5 <= uint32(h) {
		goto N
	}
	C = g
	D = e
i:
	n = C
	o = f
	p = D
	q = d
	r = 1
	goto b
l:
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	goto e
O:
	T = 2
	aY = Fn9548(m, z, b+24, T)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == 0 {
		j = z
		k = S
		l = T
		goto c
	}
	f = 0
	goto f
I:
	S = 1
	if R != S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	f = 1
	goto f
N:
	E = l0 + 112
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aa != 4 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	i = 0
j:
	if h != 6 {
		n = g
		o = f
		p = e
		q = i
		r = 1
		goto b
	}
	F = l0 + 128
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if ad != 4 {
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	n = g
	o = f
	p = e
	q = i
	r = 0
	goto b
J:
	C = d
	D = d
	goto i
R:
	W = 3
	a1 = Fn9548(m, A, b+20, W)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 == 0 {
		j = A
		k = V
		l = W
		goto c
	}
	e = 0
	goto g
K:
	V = 1
	if U != V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e = 1
	goto g
L:
	C = d
	D = e
	goto i
S:
	Z = 4
	a4 = Fn9548(m, B, b+16, Z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if a4 == 0 {
		j = B
		k = Y
		l = Z
		goto c
	}
	g = 0
	goto h
M:
	Y = 1
	if X != Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = 1
	goto h
T:
	ac = 5
	a7 = Fn9548(m, E, b+12, ac)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		j = E
		k = ab
		l = ac
		goto c
	}
	i = 0
	goto j
P:
	ab = 1
	if aa != ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = 1
	goto j
U:
	af = 6
	ba = Fn9548(m, F, b+8, af)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if ba != 0 {
		goto H
	}
	j = F
	k = ae
	l = af
	goto c
Q:
	ae = 1
	if ad != ae {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = g
	o = f
	p = e
	q = i
	r = 1
	goto b
n:
	G = b + 32
	be = m.G0
	s = be - 16
	m.G0 = s
	if G != 0 {
		goto V
	}
W:
	m.G0 = s + 16
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = H
	*(*int64)(unsafe.Add(a, uint32(c)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = H
	L = 86400
	ax = base.I64_div_s(K, L)
	ay = K - ax*L
	az = ay >> 63
	aA = az&L + ay
	ak = base.I32_wrap_i64(aA)
	al = 60
	bh = base.I32_rem_u_s(ak, al)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(bh)
	bi = base.I32_div_u_s(ak, int32(3600))
	aB = base.I64_extend_i32_u(bi)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aB
	bj = base.I32_div_s(base.I32_wrap_i64(aB*4294963696+aA), al)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_s(bj)
	N = ax + az
	aC = N + 719468
	if N < -719468 {
		goto X
	}
	aD = aC
Y:
	aE = base.I64_div_s(aD, int64(146097))
	u = aE*-146097 + aC
	bt = base.I64_div_u_s(u, int64(36524))
	bu = base.I64_div_u_s(u, int64(146096))
	aF = 1460
	bv = base.I64_div_u_s(u, aF)
	O = u + bt - (bu + bv)
	bw = base.I64_div_u_s(O, aF)
	bx = base.I64_div_u_s(O, int64(36500))
	aG = base.I64_div_u_s(O, int64(365))
	aH = u - bw + bx + aG*-365
	aI = aH*5 + 2
	if uint64(aI) < 1530 {
		goto Z
	}
	aJ = -9
aa:
	aK = 153
	aL = base.I64_div_u_s(aI, aK)
	aM = aJ + aL
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	by = base.I64_div_u_s(aL*aK+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aH - by + 1
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(base.B2i32(aM < 3)) + (aG + aE*400)
	am = 0
	goto q
V:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 0
	bf = Fn27713(m, 0, 1000, s+8)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(s)+8))
	av = 1000000000
	aw = base.I64_div_u_s(au, av)
	*(*int64)(unsafe.Add(a, uint32(G))) = aw
	bg = base.I32_div_u_s(base.I32_wrap_i64(au-aw*av), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = base.I64_extend_i32_u(bg)
	goto W
X:
	aD = N + 573372
	goto Y
Z:
	aJ = 3
	goto aa
o:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	bm = Fn27713(m, 0, 1000, t+8)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(t)+8))
	aO = 1000000000
	aP = base.I64_div_u_s(aN, aO)
	*(*int64)(unsafe.Add(a, uint32(J))) = aP
	bn = base.I32_div_u_s(base.I32_wrap_i64(aN-aP*aO), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = base.I64_extend_i32_u(bn)
	goto p
r:
	bB = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bB
	goto s
t:
	bC = int64(*(*int32)(unsafe.Add(a, uint32(b)+20)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bC
	goto u
v:
	bD = int64(*(*int32)(unsafe.Add(a, uint32(b)+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bD
	goto w
x:
	bE = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bE
	goto y
z:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(w) < 70 {
		goto ab
	}
	if 100 < uint32(w) {
		ap = w
		goto ac
	}
	an = 1900
ad:
	ao = w + an
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = ao
ac:
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_s(ap)
	goto A
ab:
	an = 2000
	goto ad
B:
	aq = 0
	if x == aq {
		ar = aq
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	as = 0
	goto F
C:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto D
G:
	at = 0
	Fn8924(m, at, 2, 8608460, at)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, P, b, k, l, o, g, y, z, Q, i, R, A, S, B, j int32
	var T, C, U, p, V, W, X, D, E, c, d, e, q, F, Y, n int32
	var Z, aa, r, ab, ac, s, G, ad, ae, H, af, f, t, ag, ah, ai int32
	var aj, ak, I, al, am, u, an, ao, v, ap, aq, J, K, w, L, N int32
	var ar, x, as, at, au, av, aw, O int32
	var ax int64
	_ = W
	h = 0
	P = m.G0
	b = P - 256
	m.G0 = b
	k = h
	l = h
	o = h
	g = h
	y = -1
	z = h
d:
	if y != 1 {
		goto e
	}
	c = k
	d = l
	e = o
	q = z
f:
	if q == 0 {
		goto g
	}
	f = g
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = c
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if t != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11796(m, b+208)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11796(m, e)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if q != 0 {
		goto k
	}
	I = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	if al != 0 {
		v = I
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if am != 4 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+192))
	v = ao
b:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11796(m, b+192)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = v
m:
	m.G0 = b + 256
	return O
a:
	aq = int32(m.ExcTag)
	ax = int64(m.ExcVals[0])
	m.ExcPending = 0
	if aq == 0 {
		goto n
	}
	m.ExcPending = 1
o:
	return 0
e:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = o
	i = Fn9485(m, l1&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	A = i + 16
	if l1 != 0 {
		goto q
	}
r:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+A))) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l
	B = b + 224
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = B
	j = Fn9485(m, l3&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	C = j + 16
	if l3 != 0 {
		goto s
	}
t:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+C))) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = j
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto u
	}
v:
	W = 25636280
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[0])) = b + 16
	D = b + 16
	E = b + 12
	if E == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	c = X
	d = l0 + 28
	e = B
	q = 0
	goto f
p:
	O = 0
	goto m
q:
	base.MemoryCopy(m, A, l2, l1)
	goto r
s:
	base.MemoryCopy(m, C, l4, l3)
	goto t
u:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F)+6)))
	if Y&4 != 0 {
		goto x
	}
	s = g
	G = F
y:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 0
	Fn10032(m, G, ad, ae, b+192, 2, b+208, H, H)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	f = s
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	n = Fn9469(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, n, aa, int32(156))
	r = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if ab&64 == 0 {
		goto z
	}
A:
	s = n
	G = n
	goto y
z:
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	goto A
i:
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ag - 1
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11796(m, b+192)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	Fn11853(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	u = 0
	Fn692(m, u, u, 9222987, u)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	v = I
	goto b
n:
	J = int32(ax)
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	w = *(*int32)(unsafe.Add(a, uint32(J)))
	L = b + 12
	N = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if N == 0 {
		goto c
	}
	if L == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if ar == L {
		goto B
	}
	x = 0
C:
	if x != 0 {
		goto D
	}
	Fn12098(m, w, K)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	x = N
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(b)+252))
	at = *(*int32)(unsafe.Add(a, uint32(b)+248))
	au = *(*int32)(unsafe.Add(a, uint32(b)+244))
	av = *(*int32)(unsafe.Add(a, uint32(b)+240))
	k = au
	l = at
	o = as
	g = av
	y = x
	z = K
	goto d
}
func Fn731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, ab, b, x, ac, j, k, y, ad, z, ae, af, ag, n, ah, ai int32
	var A, aj, ak, B, C, D, E, F, G, H, al, am, an, I, ao, J int32
	var ap, K, aq, L, ar, o, as, at, au, N, av, O, P, Q, p, aw int32
	var ax, e, c, ay, az, R, d, aA, aB, S, T, aC, U, aD, aE, h int32
	var V, q, aF, r, W, aG, s, t, X, aH, aI, aJ, aK, Y, u, aL int32
	var v, i, aM, aN, Z, aO, aP, aQ, aR, aS, aa, aT, aU, aV, aW, aX int32
	var f, aY, aZ, a0, a1, a2, a3, a4, a5, g, a6, a7 int32
	var l, a8, a9, ba, bb, bc, bd, be, bf int64
	_, _, _ = aR, aY, a6
	w = 0
	ab = m.G0
	b = ab - 48
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x&-2 != 2 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
g:
	if x == 2 {
		goto d
	}
	n = l0 + 80
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ah == 4 {
		goto k
	}
	A = 3
	aj = Fn9548(m, n, b+8, A)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	B = n
	C = A
	D = 9
l:
	E = D
	F = B
	G = C
	H = 0
m:
	Fn9525(m, E, G, 0, H, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	am = *(*int32)(unsafe.Add(a, uint32(j-12)))
	if am != 0 {
		goto n
	}
o:
	I = 0
	Fn11869(m, I, 8915167, I)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
i:
	Fn9524(m, 2, 3)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		B = w
		C = w
		D = 1
		goto l
	}
a:
	return
j:
	if y == 4 {
		goto p
	}
	z = 1
	ae = Fn9555(m, k, b|4, b, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto g
	}
	E = 9
	F = k
	G = z
	H = 28
	goto m
p:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto g
k:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	goto d
q:
	J = j - 16
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if ap == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	if L&65280 != 0 {
		goto s
	}
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(at) <= 2 {
		goto u
	}
v:
	P = j - 4
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q == 0 {
		goto w
	}
	e = Q
x:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	v = aL
z:
	if v <= 0 {
		goto A
	}
	aR = Fn11311(m, e, v)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if a1&128 != 0 {
		goto C
	}
	a4 = Fn9460(m)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	g = a4
D:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	a6 = Fn11302(m, e, a0, b+32)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j-8))))
	if an != 0 {
		goto q
	}
	goto o
r:
	K = 0
	Fn11869(m, K, 8915007, K)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
s:
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = as + 1
	goto t
u:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	N = (au - 1) & 255
	if uint32(N) <= 4 {
		goto F
	}
	O = 3
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto v
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[2]))))
	O = av
	goto G
w:
	p = Fn9462(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn11252(m, p, 13, 369, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = p
	e = p
	goto x
y:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	switch ay - 58 {
	case 0, 6:
		goto H
	default:
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = az + 1
	d = Fn9485(m, R&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = 58
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	S = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = aC + 1
	if U == S {
		h = d
		goto e
	}
	base.MemoryCopy(m, d+17, T+16, U)
	h = d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	q = h + 16
	if q == 0 {
		goto c
	}
	aF = Fn27955(m, q)
	a = m.M
	if V == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(V)+128))
	if r == 0 {
		goto c
	}
	W = aF & 1073741823
	aG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = 2
I:
	t = r + s<<2
	X = t + 8
	aH = Fn27958(m, X, q, W)
	a = m.M
	if aH != 0 {
		goto h
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(W+X))))
	if aI != 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	u = aJ
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = u
	goto z
H:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		h = c
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
	h = c
	goto e
c:
	u = 0
	goto J
h:
	aK = *(*int32)(unsafe.Add(a, uint32(t+4)))
	Y = aK + s
	if Y < aG {
		s = Y
		goto I
	}
	goto c
A:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		goto f
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aM&64 != 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = aN - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		goto f
	}
	Fn9438(m, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
f:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aP != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
K:
	Fn11796(m, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto L
B:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aT&128 != 0 {
		goto M
	}
	aW = Fn9460(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	f = aW
N:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	aY = Fn11285(m, e, aa, b+32)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto E
M:
	aU = Fn9436(m, 32)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	f = aU
	goto N
C:
	a2 = Fn9436(m, 32)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	g = a2
	goto D
}
func Fn1399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aQ, g, aR, ae, aS, l, aT, n, e, aU, aV, o, aW, af, aX, x int32
	var y, ag, ah, ai, p, aj, q, ak, aY, z, aZ, a0, a1, A, al, am int32
	var a2, a3, a4, an, ao, a5, a6, a7, b, d, ap, B, aq, ar, as, C int32
	var a8, a9, ba, at, bb, bc, c, D, bd, be, E, bf, au, r, F, bg int32
	var bh, av, G, H, bi, bj, aw, ax, I, ay, i, J, bk, bl, K, bm int32
	var az, s, L, bn, bo, aA, N, O, bp, bq, aB, aC, P, aD, t, br int32
	var aE, Q, aF, R, aG, bs, j, S, bt, bu, T, bv, aH, u, U, bw int32
	var bx, aI, V, W, by, bz, aJ, aK, X, aL, bA, bB, bC, v, bD, bE int32
	var bF, aM, bG, aN, k, bH, bI, bJ, bK, Y, bL, bM, Z, f, aa, w int32
	var aO, bN, bO, bP, bQ, bR, ab, bS, bT, ac, bU, bV, bW, h, ad, bX int32
	var aP, bY, bZ int32
	_ = bb
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aR != 1 {
		goto u
	}
	n = l0 + 48
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aU == 8 {
		goto v
	}
	z = e
w:
	if z == 0 {
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Fn9525(m, 3, 1, a0+16, 0, n)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
b:
	m.G0 = g + 32
	return
u:
	ae = 1
	Fn9524(m, ae, ae)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	l = 0
	Fn9525(m, 1, l, l, l, l)
	a = m.M
	aT = m.ExcPending
	if aT == 0 {
		goto b
	}
a:
	return
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	al = A - 16
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	ao = *(*int32)(unsafe.Add(a, uint32(an-16)))
	if ao == 0 {
		goto z
	}
	b = *(*int32)(unsafe.Add(a, uint32(ao)))
	d = *(*int32)(unsafe.Add(a, uint32(am)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if (base.B2i32(14 < uint32(ap))|int32(base.Ui32(int32(10855))>>(uint(ap)%32)))&1 == 0 {
		goto A
	}
	B = A - 12
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if aq != 0 {
		goto B
	}
C:
	as = 9908232
D:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(as)+9)))
	a8 = Fn1391(m, d, b, C, 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto E
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ba != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if at == 0 {
		goto c
	}
	bb = Fn12438(m, b, at)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	if c == 0 {
		goto c
	}
	D = Fn1500(m, b)
	a = m.M
	if D != 0 {
		goto F
	}
G:
	E = 1
	bf = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if bf != E {
		I = E
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if au == 0 {
		I = E
		goto i
	}
	r = au
H:
	F = Fn1500(m, r)
	a = m.M
	if F == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if bg != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bh + 1
j:
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if av != 0 {
		goto I
	}
J:
	ax = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if ax != 0 {
		r = ax
		goto H
	}
	I = 1
i:
	ay = I
K:
	if ay == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto c
	}
	J = Fn1500(m, i)
	a = m.M
	if J != 0 {
		goto L
	}
M:
	K = 1
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if bm != K {
		P = K
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if az == 0 {
		P = K
		goto k
	}
	s = az
N:
	L = Fn1500(m, s)
	a = m.M
	if L == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if bn != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	bo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bo + 1
l:
	aA = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aA != 0 {
		goto O
	}
P:
	aC = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aC != 0 {
		s = aC
		goto N
	}
	P = 1
k:
	aD = P
Q:
	if aD == 0 {
		goto c
	}
	t = i
R:
	br = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if br == 1 {
		goto S
	}
T:
	Q = t
U:
	aF = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if aF != 0 {
		j = aF
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if R == b {
		goto c
	}
	if R != 0 {
		Q = R
		goto U
	}
	aG = 0
	Fn11869(m, aG, 9223788, aG)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
c:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bA != 0 {
		goto V
	}
W:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch bC - 2 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	case 9:
		goto Z
	case 12:
		goto aa
	}
n:
	ac = Fn12447(m, d, b)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	if ac == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1546(m, bV, ac)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	h = ac
d:
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == 0 {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	aP = bX + 1
	if aP == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aP
o:
	Fn1506(m, h, l1, al)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
v:
	if e == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if o == e {
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aW&1 != 0 {
		goto ab
	}
	ai = o
ac:
	p = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	aj = base.B2i32(p == e)
	if p == e {
		q = aj
		goto g
	}
	if p != 0 {
		ai = p
		goto ac
	}
	q = aj
g:
	ak = q
ad:
	if ak != 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, _consts[3]))
	z = aY
	goto w
ab:
	af = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if af == 0 {
		goto ae
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)+288))
	x = aX
	y = af - 1
af:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	ah = base.B2i32(ag == e)
	if ag == e {
		q = ah
		goto g
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto af
	}
	q = ah
	goto g
ae:
	ak = 0
	goto ad
x:
	Fn9525(m, 9, 1, 0, 18, n)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	Fn11869(m, 0, 9034556, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(an)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a6
	Fn11869(m, 0, 9034556, g+16)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
B:
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar != 0 {
		as = ar
		goto D
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
F:
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if bd == 0 {
		*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
		be = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = be + 1
		goto G
	}
	ay = 0
	goto K
I:
	G = av
ag:
	H = Fn1500(m, G)
	a = m.M
	if H == 0 {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if bi != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bj + 1
p:
	aw = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aw != 0 {
		G = aw
		goto ag
	}
	goto J
L:
	bk = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bk == 0 {
		*(*int32)(unsafe.Add(a, uint32(J)+4)) = c
		bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bl + 1
		goto M
	}
	aD = 0
	goto Q
O:
	N = aA
ah:
	O = Fn1500(m, N)
	a = m.M
	if O == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bp != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = c
	bq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bq + 1
q:
	aB = *(*int32)(unsafe.Add(a, uint32(N)+24))
	if aB != 0 {
		N = aB
		goto ah
	}
	goto P
m:
	S = Fn1500(m, j)
	a = m.M
	if S != 0 {
		goto ai
	}
aj:
	T = 1
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bv != T {
		X = T
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if aH == 0 {
		X = T
		goto r
	}
	u = aH
ak:
	U = Fn1500(m, u)
	a = m.M
	if U == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if bw != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = c
	bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx + 1
s:
	aI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aI != 0 {
		goto al
	}
am:
	aK = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aK != 0 {
		u = aK
		goto ak
	}
	X = 1
r:
	aL = X
an:
	if aL != 0 {
		t = j
		goto R
	}
	goto c
S:
	aE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if aE != 0 {
		j = aE
		goto m
	}
	goto T
ai:
	bt = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bt == 0 {
		*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
		bu = *(*int32)(unsafe.Add(a, uint32(c)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu + 1
		goto aj
	}
	aL = 0
	goto an
al:
	V = aI
ao:
	W = Fn1500(m, V)
	a = m.M
	if W == 0 {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if by != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = c
	bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bz + 1
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if aJ != 0 {
		V = aJ
		goto ao
	}
	goto am
V:
	Fn12449(m, b)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto W
f:
	Fn1201(m, 11, C)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	if bQ != 0 {
		goto ap
	}
	ab = Fn12447(m, d, b)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	if ab == 0 {
		goto f
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(bT)+44)) = ab
	h = ab
	goto d
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto aq
	}
ar:
	bN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn1547(m, bN, f, Z)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	h = f
	goto d
X:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aM != 0 {
		goto as
	}
	aN = 0
at:
	k = Fn12483(m, d, bF, aN)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	if k == 0 {
		goto h
	}
	if b == k {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bI == 16 {
		goto h
	}
	Fn12449(m, k)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	Fn396(m, k)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
h:
	Y = Fn12447(m, d, b)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	if Y == 0 {
		goto f
	}
	Fn1354(m, Y)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	h = Y
	goto d
Y:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v == 0 {
		goto n
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if bD != 3 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bE != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(v)+24)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
		h = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	h = b
	goto d
as:
	bG = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	aN = bG
	goto at
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aa == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = f
av:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aa
	w = f
aw:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = d
	if w == Z {
		goto ax
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if aO != 0 {
		w = aO
		goto aw
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto ar
au:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	goto av
ap:
	Fn1200(m, 3, 8810234, C)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, b, H, I, w, j, n, h, as, at, o, J, x, au, y, av int32
	var aw, K, ax, L, p, N, O, z, ay, az, aA, P, aB, Q, R, aC int32
	var A, aD, S, B, T, q, U, V, aE, W, X, r, Y, s, aF, aG int32
	var aH, Z, aI, aa, ab, ac, t, aJ, aK, aL, aM, ad, aN, ae, d, u int32
	var af, C, aO, aP, ag, aQ, aR, aS, v, ah, D, aT, E, aU, aV, ai int32
	var aW, aj, ak, al, aX, aY, F, G, aZ, k, c, e, a0, a1, a2, l int32
	var a3, a4, i, a5, am, an, ao, ap, a6, a7, a8, f, g, aq int32
	_, _, _, _, _ = av, az, aG, aK, aU
	ar = m.G0
	b = ar - 48
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != 0 {
		goto e
	}
	aq = 1
f:
	m.G0 = b + 48
	return aq
e:
	w = H + 16
	j = 0
	n = w
	h = w
g:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1+as))))
	if at != 0 {
		goto h
	}
	d = j
	u = n
i:
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	if af == 0 {
		goto j
	}
	if d != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn11796(m, l0)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	f = aS
	g = 6
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	aq = base.B2i32(af == 0)
	goto f
m:
	v = C - u
	if d != 0 {
		goto n
	}
	E = v
o:
	aU = Fn11736(m, b+8, E, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = ai
	ak = E
	al = aW
p:
	if v != 0 {
		goto q
	}
r:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = ak
	Fn11796(m, l0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[5]))
	f = a8
	g = 262
	goto b
h:
	o = h - n
	if j != 0 {
		goto t
	}
	y = o
u:
	av = Fn11736(m, b+8, y, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = K
	p = y
	N = ax
v:
	if o != 0 {
		goto w
	}
x:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = p
	z = p + 2
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ay) <= uint32(z) {
		goto y
	}
	Q = O
	R = p
z:
	aC = 8998
	*(*uint16)(unsafe.Add(a, uint32(R+Q)+16)) = uint16(aC)
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(S)
	B = b + 16
	T = S
	q = aD
A:
	U = 10
	V = base.I32_div_u_s(q, U)
	aE = q - V*U | 48
	*(*uint8)(unsafe.Add(a, uint32(B+30))) = uint8(aE)
	W = 1
	X = B - W
	r = T + W
	if 9 < uint32(q) {
		B = X
		T = r
		q = V
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = Y + r
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aF) <= uint32(s) {
		goto B
	}
	aa = Y
	ab = A
C:
	if r != 0 {
		goto D
	}
E:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = s
	t = s + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aJ) <= uint32(t) {
		goto F
	}
	ad = ac
G:
	aN = 59
	*(*uint8)(unsafe.Add(a, uint32(ad+t+15))) = uint8(aN)
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = t
	d = ae
	u = h + 1
	goto i
t:
	J = *(*int32)(unsafe.Add(a, uint32(j)+12))
	x = J + o
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(x) < uint32(au) {
		L = j
		p = x
		N = J
		goto v
	}
	y = x
	goto u
a:
	return 0
w:
	base.MemoryCopy(m, L+N+16, n, o)
	goto x
y:
	az = Fn11736(m, b+8, z, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = P
	R = aB
	goto z
B:
	aG = Fn11736(m, b+8, s, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = aI
	ab = Z
	goto C
D:
	base.MemoryCopy(m, aa+ab+16, X+31, r)
	goto E
F:
	aK = Fn11736(m, b+8, t, 0)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = aM
	goto G
j:
	C = h + 1
	if uint32(w+I) <= uint32(C) {
		goto m
	}
	j = d
	n = u
	h = C
	goto g
k:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aO&64 != 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = aP - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto l
n:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = ah + v
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(D) < uint32(aT) {
		aj = d
		ak = D
		al = ah
		goto p
	}
	E = D
	goto o
q:
	base.MemoryCopy(m, aj+al+16, u, v)
	goto r
s:
	G = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*uint8)(unsafe.Add(a, uint32(F+aZ)+16)) = uint8(G)
	k = 262
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == G {
		f = G
		g = k
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(a0) <= uint32(e) {
		goto H
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a1&64 != 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a2 != 1 {
		goto d
	}
	l = Fn9490(m, c, 1, e, 24)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a4 & -513
	f = l
	g = k
	goto b
H:
	f = c
	g = k
	goto b
d:
	i = Fn9485(m, e&-8+24)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(am) {
		goto I
	}
	an = am
J:
	ao = an + 1
	if ao != 0 {
		goto K
	}
L:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a6&64 != 0 {
		f = i
		g = k
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 - 1
	f = i
	g = k
	goto b
I:
	an = e
	goto J
K:
	ap = 16
	base.MemoryCopy(m, i+ap, c+ap, ao)
	goto L
}
func Fn1928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aD, b, J, aE, q, aF, r, d, aG, aH, s, aI, K, aJ, A, B int32
	var L, N, O, t, P, u, Q, aK, C, aL, aM, aN, j, aO, aP, D int32
	var aQ, aR, R, aS, aT, E, S, T, U, aU, aV, V, W, X, aW, Y int32
	var aX, v, aY, Z, aZ, aa, a0, a1, a2, a3, a4, F, c, G, a5, ab int32
	var a6, a7, a8, ac, e, f, a9, g, w, ad, k, x, ae, ba, bb, bc int32
	var af, bd, ag, be, ah, ai, y, bf, bg, aj, H, h, bh, bi, bj, bk int32
	var ak, l, al, bl, bm, bn, am, bo, an, bp, ao, ap, z, bq, br, aq int32
	var I, i, ar, bs, bt, bu, bv, as, at, bw, n, au, o, av, bx, by int32
	var bz, aw, bA, ax, bB, bC, ay, bD, bE, p, az, aA, bF, bG, bH, aB int32
	var bI, aC, bJ, bK int32
	aD = m.G0
	b = aD - 16
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(J-5) <= 4294967293 {
		goto q
	}
	r = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aG == 8 {
		goto r
	}
	C = d
s:
	if C == 0 {
		goto t
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9525(m, 3, 1, aM+16, 0, r)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
q:
	Fn9524(m, 3, 4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	q = 0
	Fn9525(m, 1, q, q, q, q)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		goto b
	}
a:
	return
d:
	j = l0 - -64
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aO != 7 {
		goto u
	}
	D = l0 + 80
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aQ == 4 {
		goto v
	}
	R = 3
	aS = Fn9548(m, D, b+12, R)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if aS != 0 {
		goto h
	}
	V = D
	W = R
	X = 0
w:
	Fn9525(m, 9, W, 0, X, V)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
r:
	if d == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if s == d {
		goto d
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aI&1 != 0 {
		goto x
	}
	O = s
y:
	t = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(t == d)
	if t == d {
		u = P
		goto e
	}
	if t != 0 {
		O = t
		goto y
	}
	u = P
e:
	Q = u
z:
	if Q != 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[6]))
	C = aK
	goto s
x:
	K = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if K == 0 {
		goto A
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+288))
	A = aJ
	B = K - 1
B:
	L = *(*int32)(unsafe.Add(a, uint32(A)))
	N = base.B2i32(L == d)
	if L == d {
		u = N
		goto e
	}
	if B != 0 {
		A = A + 4
		B = B - 1
		goto B
	}
	u = N
	goto e
A:
	Q = 0
	goto z
t:
	Fn9525(m, 9, 1, 0, 18, r)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
u:
	Fn9525(m, 9, 2, 0, 6, j)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto b
i:
	if c <= 2 {
		goto C
	}
	ab = 1
	if F < c<<(uint(ab)%32) {
		goto D
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = 8
	e = *(*int32)(unsafe.Add(a, uint32(a8-ac)))
	f = Fn9488(m, c, ac, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	g = ab
	w = f
	ad = c
E:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	x = g - 1
	ae = 0
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ba&4 != 0 {
		goto F
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+(be|x)<<2)))
	if ah == -1 {
		H = ae
		goto f
	}
	ai = ah
G:
	y = ai + ag
	bf = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bf != x {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if bg != 0 {
		goto j
	}
	h = y
k:
	if h != 0 {
		goto H
	}
I:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	al = 0
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if bl&4 != 0 {
		goto J
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an+(bp|g)<<2)))
	if ao == -1 {
		I = al
		goto g
	}
	ap = ao
K:
	z = ap + an
	bq = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bq != g {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if br != 0 {
		goto l
	}
	i = z
m:
	if i != 0 {
		goto L
	}
M:
	at = ad - 1
	if at != 0 {
		g = g + 2
		w = w + 8
		ad = at
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	if bw != 0 {
		goto N
	}
	n = G
O:
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	default:
	}
	if 2 <= c {
		goto R
	}
c:
	Fn9438(m, f)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	aa = 0
	Fn8924(m, aa, 8192, 8910260, aa)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = a2
	c = a4
	G = a3
	goto i
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	goto n
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	v = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if v&1 != 0 {
		goto T
	}
	Z = v >> 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	F = v
	c = Z
	G = Y
	goto i
h:
	if J == 3 {
		goto o
	}
	E = l0 + 96
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if S == 4 {
		goto S
	}
	T = 1
	if S == T {
		goto o
	}
	U = 4
	aU = Fn9548(m, E, b+8, U)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU != 0 {
		goto n
	}
	V = E
	W = U
	X = T
	goto w
v:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR
	goto h
T:
	Fn9533(m, 2, 8504826, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
C:
	Fn9533(m, 3, 9188097, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	a6 = base.I32_div_s(F, int32(2))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	Fn11873(m, 8502049, b)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
f:
	h = H
	goto k
F:
	bb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(x) < uint32(bb) {
		goto U
	}
V:
	h = 0
	goto k
U:
	bc = *(*int32)(unsafe.Add(a, uint32(k)+16))
	af = bc + x<<4
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	if bd != 0 {
		H = af
		goto f
	}
	goto V
W:
	H = ae
	goto f
j:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aj != -1 {
		ai = aj
		goto G
	}
	goto W
H:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if bh == 4 {
		goto X
	}
	bj = Fn11633(m, h, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ak = bj
Y:
	*(*int32)(unsafe.Add(a, uint32(w))) = ak
	goto I
X:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = bi
	goto Y
g:
	i = I
	goto m
J:
	bm = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if uint32(g) < uint32(bm) {
		goto Z
	}
aa:
	i = 0
	goto m
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+16))
	am = bn + g<<4
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if bo != 0 {
		I = am
		goto g
	}
	goto aa
ab:
	I = al
	goto g
l:
	aq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aq != -1 {
		ap = aq
		goto K
	}
	goto ab
L:
	ar = 4
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if bs == ar {
		goto ac
	}
	bu = Fn11633(m, i, 0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	as = bu
ad:
	*(*int32)(unsafe.Add(a, uint32(w+ar))) = as
	goto M
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	as = bt
	goto ad
N:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = 1
	n = -7
	goto O
Q:
	Fn2127(m, e, f, c, n)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto c
P:
	if c <= 0 {
		goto p
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = f + c<<3
	bD = *(*int32)(unsafe.Add(a, uint32(ay-8)))
	bE = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	Fn2119(m, e, bB, bC, bD, bE, n)
	a = m.M
	if c == 1 {
		goto p
	}
	p = f + 4
	az = c - 1
ae:
	aA = 4
	bF = *(*int32)(unsafe.Add(a, uint32(p-aA)))
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	bH = *(*int32)(unsafe.Add(a, uint32(p+aA)))
	aB = p + 8
	bI = *(*int32)(unsafe.Add(a, uint32(aB)))
	Fn2119(m, e, bF, bG, bH, bI, n)
	a = m.M
	aC = az - 1
	if aC != 0 {
		p = aB
		az = aC
		goto ae
	}
p:
	goto c
R:
	au = c - 1
	o = f + 4
af:
	av = 4
	bx = *(*int32)(unsafe.Add(a, uint32(o-av)))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	bz = *(*int32)(unsafe.Add(a, uint32(o+av)))
	aw = o + 8
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	Fn2119(m, e, bx, by, bz, bA, n)
	a = m.M
	ax = au - 1
	if ax != 0 {
		au = ax
		o = aw
		goto af
	}
	goto c
	goto c
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aw, b, d, f, v, U, V, W, ax, g, X, w, ay, Y, x, h int32
	var y, Z, z, i, az, A, aa, B, j, aA, C, k, ab, D, aB, E int32
	var l, ac, F, aC, G, ad, aD, ae, af, n, e, o, ag, c, ah, ai int32
	var aE, p, aj, H, aF, ak, I, q, J, al, K, r, aG, L, am, N int32
	var s, aH, O, t, an, P, aI, Q, u, ao, R, aJ, S, ap, aK, aq int32
	var ar, as, at, au, av, T int32
	var aL int64
	aw = m.G0
	b = aw - 32
	m.G0 = b
	aL = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aL + base.I64_extend_i32_u(l2)<<3
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	f = l2 + d
	if uint32(f) <= 31 {
		if l2 == 0 {
			T = f
		} else {
			base.MemoryCopy(m, l0+d+73, l1, l2)
			T = f
		}
	} else {
		if d == 0 {
			n = 0
		} else {
			v = 32 - d
			if v != 0 {
				base.MemoryCopy(m, l0+73+d, l1, v)
			} else {
			}
			U = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			V = *(*int32)(unsafe.Add(a, uint32(l0)+73))
			W = U + V
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = W
			ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			g = *(*int32)(unsafe.Add(a, uint32(l0)+77))
			X = base.B2i32(uint32(W) < uint32(U))
			w = ax + (g + X)
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
			ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			if g == w {
				Y = X
			} else {
				Y = 0
			}
			if uint32(w) < uint32(g) {
				x = 1
			} else {
				x = Y
			}
			h = *(*int32)(unsafe.Add(a, uint32(l0)+81))
			y = ay + (x + h)
			*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
			if h == y {
				Z = x
			} else {
				Z = 0
			}
			if uint32(y) < uint32(h) {
				z = 1
			} else {
				z = Z
			}
			i = *(*int32)(unsafe.Add(a, uint32(l0)+85))
			az = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			A = z + (i + az)
			*(*int32)(unsafe.Add(a, uint32(l0)+44)) = A
			if i == A {
				aa = z
			} else {
				aa = 0
			}
			if uint32(A) < uint32(i) {
				B = 1
			} else {
				B = aa
			}
			j = *(*int32)(unsafe.Add(a, uint32(l0)+89))
			aA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			C = B + (j + aA)
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
			*(*int32)(unsafe.Add(a, uint32(b))) = V
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
			k = *(*int32)(unsafe.Add(a, uint32(l0)+93))
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
			if j == C {
				ab = B
			} else {
				ab = 0
			}
			if uint32(C) < uint32(j) {
				D = 1
			} else {
				D = ab
			}
			aB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			E = D + (k + aB)
			*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E
			l = *(*int32)(unsafe.Add(a, uint32(l0)+97))
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
			if k == E {
				ac = D
			} else {
				ac = 0
			}
			if uint32(E) < uint32(k) {
				F = 1
			} else {
				F = ac
			}
			aC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			G = F + (l + aC)
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = G
			ad = *(*int32)(unsafe.Add(a, uint32(l0)+101))
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
			aD = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			if G == l {
				ae = F
			} else {
				ae = 0
			}
			if uint32(G) < uint32(l) {
				af = 1
			} else {
				af = ae
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ad + aD + af
			Fn2171(m, l0, b)
			a = m.M
			n = v
		}
		e = f & 31
		if uint32(n+32) <= uint32(l2) {
			o = n
			for {
				ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
				c = l1 + o
				ah = *(*int32)(unsafe.Add(a, uint32(c)))
				ai = ag + ah
				*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ai
				aE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
				p = *(*int32)(unsafe.Add(a, uint32(c+4)))
				aj = base.B2i32(uint32(ai) < uint32(ag))
				H = aE + (p + aj)
				*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
				aF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
				if p == H {
					ak = aj
				} else {
					ak = 0
				}
				if uint32(H) < uint32(p) {
					I = 1
				} else {
					I = ak
				}
				q = *(*int32)(unsafe.Add(a, uint32(c+8)))
				J = aF + (I + q)
				*(*int32)(unsafe.Add(a, uint32(l0)+40)) = J
				if q == J {
					al = I
				} else {
					al = 0
				}
				if uint32(J) < uint32(q) {
					K = 1
				} else {
					K = al
				}
				r = *(*int32)(unsafe.Add(a, uint32(c+12)))
				aG = *(*int32)(unsafe.Add(a, uint32(l0)+44))
				L = K + (r + aG)
				*(*int32)(unsafe.Add(a, uint32(l0)+44)) = L
				if r == L {
					am = K
				} else {
					am = 0
				}
				if uint32(L) < uint32(r) {
					N = 1
				} else {
					N = am
				}
				s = *(*int32)(unsafe.Add(a, uint32(c+16)))
				aH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
				O = N + (s + aH)
				*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O
				*(*int32)(unsafe.Add(a, uint32(b))) = ah
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
				t = *(*int32)(unsafe.Add(a, uint32(c+20)))
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
				if s == O {
					an = N
				} else {
					an = 0
				}
				if uint32(O) < uint32(s) {
					P = 1
				} else {
					P = an
				}
				aI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				Q = P + (t + aI)
				*(*int32)(unsafe.Add(a, uint32(l0)+52)) = Q
				u = *(*int32)(unsafe.Add(a, uint32(c+24)))
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
				if t == Q {
					ao = P
				} else {
					ao = 0
				}
				if uint32(Q) < uint32(t) {
					R = 1
				} else {
					R = ao
				}
				aJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				S = R + (u + aJ)
				*(*int32)(unsafe.Add(a, uint32(l0)+56)) = S
				ap = *(*int32)(unsafe.Add(a, uint32(c+28)))
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = ap
				aK = *(*int32)(unsafe.Add(a, uint32(l0)+60))
				if S == u {
					aq = R
				} else {
					aq = 0
				}
				if uint32(S) < uint32(u) {
					ar = 1
				} else {
					ar = aq
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ap + aK + ar
				Fn2171(m, l0, b)
				a = m.M
				as = o + 32
				if uint32(o - -64) <= uint32(l2) {
					o = as
					continue
				}
				break
				break
			}
			at = as
		} else {
			at = n
		}
		au = l0 + 73
		if e != 0 {
			base.MemoryCopy(m, au, l1+at, e)
		} else {
		}
		av = 32 - e
		if av != 0 {
			base.MemoryFill(m, au+e, int32(0), av)
		} else {
		}
		T = e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(T)
	m.G0 = b + 32
	return
}
func Fn2285(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, A, B, C, D, e, f, b, g, aq, E, u, ar, F, v, G int64
	var as, H, I, h, J, K, at, L, N, w, au, i, av, x, O, aw int64
	var P, ax, Q, R, S, j, T, c, k, U, V, W, X, Y, Z, aa int64
	var ab, l, ac, n, y, ad, o, ae, af, ag, z, ah, ai, p, q, aj int32
	var d, r, ak, al, am, s, an, ao, ap int32
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 32 <= uint64(t) {
		goto b
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	E = aq + 2870177450012600261
c:
	ab = l1 + 40
	u = E + t
	l = base.I32_wrap_i64(t) & 31
	if 8 <= uint32(l) {
		goto d
	}
	N = u
	ah = ab
	ai = l
e:
	w = N
	p = ah
	q = ai
f:
	if uint32(q) < 4 {
		goto g
	}
	aj = 4
	au = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	i = base.I64_rotl(au*-7046029288634856825^w, int64(23))*-4417276706812531889 + 1609587929392839161
	d = q - aj
	r = p + aj
h:
	if d == 0 {
		j = i
		goto a
	}
	if d&1 == 0 {
		goto i
	}
	ak = 1
	av = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
	x = base.I64_rotl(av*2870177450012600261^i, int64(11)) * -7046029288634856825
	al = r + ak
	am = d - ak
j:
	if d == 1 {
		j = x
		goto a
	}
	O = x
	s = al
	an = am
k:
	aw = int64(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	P = 2870177450012600261
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	Q = 11
	R = -7046029288634856825
	S = base.I64_rotl(aw*P^base.I64_rotl(ax*P^O, Q)*R, Q) * R
	ao = 2
	ap = an - ao
	if ap != 0 {
		O = S
		s = s + ao
		an = ap
		goto k
	}
	j = S
a:
	T = (int64(uint64(j)>>33) ^ j) * -4417276706812531889
	c = (int64(uint64(T)>>29) ^ T) * 1609587929392839161
	k = int64(uint64(c)>>32) ^ c
	U = 56
	V = 65280
	W = 40
	X = 16711680
	Y = 24
	Z = 4278190080
	aa = 8
	*(*int64)(unsafe.Add(a, uint32(l0))) = k<<(uint(U)%64) | k&V<<(uint(W)%64) | (k&X<<(uint(Y)%64) | k&Z<<(uint(aa)%64)) | (int64(uint64(c)>>(uint(aa)%64))&Z | int64(uint64(c)>>(uint(Y)%64))&X | (int64(uint64(c)>>(uint(W)%64))&V | int64(uint64(c)>>(uint(U)%64))))
	return
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	e = -4417276706812531889
	f = 31
	b = -7046029288634856825
	g = 8796714831421723037
	E = ((((base.I64_rotl(A, int64(7))+base.I64_rotl(B, int64(1))+base.I64_rotl(C, int64(12))+base.I64_rotl(D, int64(18))^base.I64_rotl(B*e, f)*b)*b-g^base.I64_rotl(A*e, f)*b)*b-g^base.I64_rotl(C*e, f)*b)*b-g^base.I64_rotl(D*e, f)*b)*b - g
	goto c
d:
	ac = 8
	n = l - ac
	if n&ac == 0 {
		goto l
	}
	v = u
	y = ab
	ad = l
m:
	if uint32(n) < 8 {
		w = v
		p = y
		q = n
		goto f
	}
	G = v
	o = y
	ae = ad
n:
	as = *(*int64)(unsafe.Add(a, uint32(o)))
	H = -4417276706812531889
	I = 31
	h = -7046029288634856825
	J = 27
	K = 8796714831421723037
	at = *(*int64)(unsafe.Add(a, uint32(o+8)))
	L = base.I64_rotl(base.I64_rotl(base.I64_rotl(as*H, I)*h^G, J)*h-K^base.I64_rotl(at*H, I)*h, J)*h - K
	af = 16
	ag = o + af
	z = ae - af
	if 7 < uint32(z) {
		G = L
		o = ag
		ae = z
		goto n
	}
	N = L
	ah = ag
	ai = z
	goto e
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	F = -7046029288634856825
	v = base.I64_rotl(base.I64_rotl(ar*-4417276706812531889, int64(31))*F^u, int64(27))*F - 8796714831421723037
	y = l1 + 48
	ad = n
	goto m
g:
	i = w
	d = q
	r = p
	goto h
i:
	x = i
	al = r
	am = d
	goto j
}
func Fn2761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, Z, c, x, aa, y, ab, z, ac, A, B, C, D, ad, k, E int32
	var l, ae, g, af, F, G, q, ag, i, H, n, I, ah, J, K, L int32
	var b, d, e, N, f, O, ai, aj, j, o, P, Q, ak, r, al, s int32
	var h, am, an, ao, ap, aq, R, ar, S, as, T, U, t, at, au, V int32
	var av, u, aw, ax, ay, az, W, v, aA, aB, X, Y, w, aC, aD, aE int32
	_, _ = an, aA
	p = 0
	Z = m.G0
	c = Z - 80
	m.G0 = c
	x = 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != x {
		goto h
	}
	z = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 7 {
		goto i
	}
	A = z
	B = 9
	C = 6
	D = 1
j:
	Fn9525(m, B, D, 0, C, A)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	m.G0 = c + 80
	return
i:
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = E - 16
	Fn2380(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if g == 0 {
		goto k
	}
	F = g << 6
	if 67108863 < uint32(g) {
		goto l
	}
	G = F | 4
m:
	q = Fn25405(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if q == 0 {
		f = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	i = q + 4
	H = g & 7
	if H != 0 {
		goto n
	}
	L = i
o:
	if uint32((g-1)&67108863) < 7 {
		f = i
		goto d
	}
	b = L
p:
	d = 2
	*(*uint16)(unsafe.Add(a, uint32(b+452))) = uint16(d)
	e = 24307284
	*(*int32)(unsafe.Add(a, uint32(b+448))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+388))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+384))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+324))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+320))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+260))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+256))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+196))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+192))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+132))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b+128))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+68))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = e
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	N = b + 512
	if N != i+F {
		b = N
		goto p
	}
	f = i
d:
	O = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if O != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 24307284
	at = *(*int32)(unsafe.Add(a, uint32(E-8)))
	Fn23404(m, at, f, g, c+12, c+76)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 < V {
		goto s
	}
	u = Fn2391(m, c+12, c+76)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if az&64 != 0 {
		goto u
	}
	W = 262
v:
	v = W
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	aA = Fn26647(m, c+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	if f == 0 {
		goto b
	}
	X = f - 4
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto w
	}
g:
	Fn24872(m, X)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
h:
	y = 1
	Fn9524(m, y, y)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		A = p
		B = x
		C = p
		D = 0
		goto j
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = af
	goto b
l:
	G = -1
	goto m
n:
	n = i
	I = H
x:
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(n+4))) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(n))) = 24307284
	J = n - -64
	K = I - 1
	if K != 0 {
		n = J
		I = K
		goto x
	}
	L = J
	goto o
q:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	j = aj
	o = 0
	P = O
y:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j+8))))
	if Q != 0 {
		goto z
	}
	T = o
A:
	U = P - 1
	if U != 0 {
		j = j + (ai<<1&8 ^ 24)
		o = T
		P = U
		goto y
	}
	goto r
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if Q == 6 {
		goto B
	}
	r = Fn11641(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if r == 0 {
		goto f
	}
	s = r
	h = r
C:
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	an = Fn2390(m, f+o<<6, s+16, am, c+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ap&64 != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	R = aq - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto c
	}
	Fn9438(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 0 < S {
		goto D
	}
	T = o + 1
	goto A
B:
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	s = ak
	h = 0
	goto C
D:
	Fn2377(m, l, S, 9173070)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
s:
	Fn2377(m, l, V, 8442582)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	v = t
	goto e
t:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Fn2377(m, l, ax, 9163795)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	v = t
	goto e
u:
	W = 6
	goto v
w:
	w = Y<<6 + f + -64
E:
	aC = Fn26647(m, w)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != f {
		w = w + -64
		goto E
	}
	goto g
	goto g
}
func Fn2907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, T, b, U, t, V, u, W, j, v, w, x, y, X, Y, z int32
	var A, B, C, Z, D, aa, ab, n, o, ac, ad, c, ae, E, af, ag int32
	var ah, g, h, p, F, k, e, G, H, ai, I, aj, ak, q, J, K int32
	var L, N, al, O, am, an, r, d, ao, ap, aq, P, Q, R, ar, s int32
	var as, f, at, i, au, S, av int32
	l = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	Fn2371(m, l)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = -1
	t = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if V != t {
		goto h
	}
	j = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto i
	}
	if v == 4 {
		goto j
	}
	y = 1
	X = Fn9555(m, j, b+24, b+20, y)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto k
	}
	z = j
	A = y
	B = 9
	C = 28
l:
	Fn9525(m, B, A, 0, C, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return
a:
	return
d:
	ac = Fn2850(m, b+28, n, o)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac == -1 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(c) <= 55295 {
		goto n
	}
	if uint32(c) <= 65535 {
		goto o
	}
	if 1114111 < uint32(c) {
		g = 3596
		goto b
	}
	if 919551 < uint32(c) {
		g = 13540
		goto b
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[10]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ag<<1)+uint32(_consts[11]))))
	g = c&31 + ah<<2
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[11]))))
	if h&8 == 0 {
		goto p
	}
	p = 3
	F = int32(uint32(h)>>(uint(p)%32)) & 8190
	k = F + 24075186
	e = int32(*(*uint16)(unsafe.Add(a, uint32(F)+uint32(_consts[12]))))
	if h&p != 1 {
		goto g
	}
	if e&16 == 0 {
		goto g
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e&15)+uint32(_consts[13]))))
	H = 0
	if e&256 == H {
		goto q
	}
	I = k + G<<2
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	q = aj<<16 | ak
r:
	if e&1024 != 0 {
		goto s
	}
	J = q
t:
	d = J + c
e:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ao != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto c
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = ab
	o = aa
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	n = D
	o = -1
	goto d
h:
	u = 1
	Fn9524(m, u, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = l
	A = l
	B = t
	C = 0
	goto l
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	n = w
	o = x
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
f:
	d = r
	goto e
n:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[11]))))
	g = c&31 + ae<<2
	goto b
o:
	if uint32(c) < 56320 {
		goto v
	}
	E = 0
w:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+E)+uint32(_consts[11]))))
	g = c&31 + af<<2
	goto b
v:
	E = 640
	goto w
p:
	if h&3 != 1 {
		r = c
		goto f
	}
	d = c + base.I32_extend16_s(h)>>7
	goto e
g:
	if e&8 == 0 {
		goto x
	}
	K = p
y:
	L = -1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(L<<(uint(K)%32))^int64(L))&e)+uint32(_consts[13]))))
	if e&256 == 0 {
		goto z
	}
	O = k + N<<2
	am = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	r = am<<16 | an
	goto f
q:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(k+G<<1))))
	q = ai
	goto r
s:
	J = H - q
	goto t
x:
	if e&4 == 0 {
		r = c
		goto f
	}
	K = 2
	goto y
z:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(k+N<<1))))
	d = al
	goto e
u:
	if uint32(d) <= 127 {
		goto A
	}
	if uint32(d) <= 2047 {
		goto B
	}
	if uint32(d) <= 65535 {
		goto C
	}
	aq = int32(uint32(d)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aq)
	P = b + 17
	Q = int32(uint32(d)>>18) | -16
	R = 3
D:
	ar = int32(uint32(d)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(Q)
	s = R
E:
	as = d&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+15+s))) = uint8(as)
	f = s + 1
F:
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(f+(b+15)))) = uint8(at)
	i = Fn9459(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	S = i + 16
	if f != 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(f+S))) = uint8(av)
	goto c
A:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	f = 1
	goto F
B:
	ap = int32(uint32(d)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ap)
	s = 1
	goto E
C:
	P = b + 16
	Q = int32(uint32(d)>>12) | -32
	R = 2
	goto D
G:
	base.MemoryCopy(m, S, b+15, f)
	goto H
}
func Fn3155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, t, u, af, i, v, ag, w, x, y, z, ah, ai, aj, ak, A int32
	var B, C, al, D, E, F, G, j, b, d, f, H, I, am, g, c int32
	var k, h, l, n, J, an, K, L, N, ao, ap, aq, O, ar, P, o int32
	var Q, R, p, S, T, U, V, W, as, at, au, q, X, Y, Z, aa int32
	var av, aw, ax, r, ab, ac, ad, ae, ay, az, aA, aB, s int32
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t != 0 {
		goto e
	}
f:
	D = e
	E = e
	F = e
	G = 0
g:
	j = G
	b = D
	d = E
	f = F
	H = t
c:
	if j == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = base.I32_extend8_s(R)
	S = R - 65
	if 190 <= uint32(S) {
		goto i
	}
	q = H&255*190 + S - 24510
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	if 23750 <= uint32(q) {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	if r == 2097151 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aB+b<<2))) = r
a:
	j = 0
	goto c
b:
	return s
l:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(ak) {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(C) <= uint32(B) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = B
	E = al
	F = C
	G = 1
	goto g
e:
	u = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if af != u {
		goto l
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(i)
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == i {
		s = u
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(ag) < uint32(w+x) {
		goto o
	}
	z = w << 2
	if z != 0 {
		goto p
	}
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ai + aj
	goto f
o:
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(y)
	return 15
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ah+x<<2, v, z)
	goto q
m:
	A = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	s = A
	goto b
n:
	return 15
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(I) {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = I
	c = am
s:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(k) <= uint32(c) {
		s = 15
		goto b
	}
	h = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	n = base.I32_extend8_s(l)
	if 0 <= n {
		goto t
	}
	if uint32((n+1)&255) <= 129 {
		goto u
	}
	if l2 == h {
		goto v
	}
	j = 1
	b = c
	d = h
	f = k
	H = n
	goto c
r:
	return 0
w:
	return 0
d:
	if uint32(o) < uint32(l2) {
		g = o
		c = Q
		goto s
	}
	goto w
t:
	J = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = J
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(an+c<<2))) = l
	o = h
	Q = J
	goto d
u:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(L+c) {
		goto y
	}
	N = L << 2
	if N != 0 {
		goto z
	}
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = ap + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = ar
	Q = O
	goto d
x:
	return 1
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ao+c<<2, K, N)
	goto A
v:
	P = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	return P
i:
	if 0 <= p {
		goto B
	}
C:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if T == 0 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(U+b) {
		goto E
	}
	W = U << 2
	if W != 0 {
		goto F
	}
G:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at + au
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto C
D:
	return 1
E:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = V
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(V)
	return 15
F:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, as+b<<2, T, W)
	goto G
j:
	if 0 <= p {
		goto H
	}
I:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(Y+b) {
		goto K
	}
	aa = Y << 2
	if aa != 0 {
		goto L
	}
M:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aw + ax
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto I
J:
	return 1
K:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(Z)
	return 15
L:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, av+b<<2, X, aa)
	goto M
k:
	if 0 <= p {
		goto N
	}
O:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ab == 0 {
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(f) < uint32(ac+b) {
		goto Q
	}
	ae = ac << 2
	if ae != 0 {
		goto R
	}
S:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az + aA
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto O
P:
	return 1
Q:
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ad
	*(*uint8)(unsafe.Add(a, uint32(l0)+33)) = uint8(ad)
	return 15
R:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, ay+b<<2, ab, ae)
	goto S
}
func Fn3515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, c, d, aC, j, v, w, k, aD, l, x, n, y, z, aE, aF int32
	var A, B, aG, C, o, aH, p, D, q, E, F, aI, G, H, aJ, e int32
	var aK, aL, I, J, K, L, N, aM, O, P, r, Q, h, aN, aO, R int32
	var S, T, U, V, aP, W, aQ, aR, aS, aT, aU, i, aV, aW, X, Y int32
	var Z, aa, ab, aX, ac, aY, aZ, a0, a1, ad, ae, s, a2, t, af, u int32
	var ag, ah, a3, a4, ai, aj, a5, f, a6, a7, ak, al, am, an, ao, a8 int32
	var ap, aq, g, a9, ba, ar, as, at, au, av, bb, aw, ax, ay, az, aA int32
	var bc, bd, be, b int32
	var bf, bg, bh, bi, bj int64
	aB = m.G0
	c = aB - 48
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if aC&1 != 0 {
		goto o
	}
	r = d - 179
	if 10 < uint32(r) {
		goto e
	}
	Q = int32(1) << (uint(r) % 32)
	if Q&161 != 0 {
		goto f
	}
	if Q&66 == 0 {
		goto p
	}
	Fn3467(m, l0, l1, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(aV+aW<<2-4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z = Y - 179
	if int32(1)<<(uint(Z)%32)&165 != 0 {
		goto r
	}
	aa = 0
s:
	ab = 0
	if base.B2i32(aa == ab)&base.B2i32(Y != 101) == ab {
		goto t
	}
u:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ac == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac - 1
v:
	goto q
a:
	m.G0 = c + 48
	return b
c:
	bd = Fn3517(m, l0, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	b = bd
	goto a
d:
	aA = 1
	Fn3467(m, l0, l1, aA)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
	b = aA
	goto a
g:
	ay = d - 31
	if int32(1)<<(uint(ay)%32)&1553 != 0 {
		goto w
	}
	az = 0
x:
	if az != 0 {
		goto d
	}
	if d != 101 {
		goto c
	}
	goto d
h:
	b = 0
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(a9+ba<<2-4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = as - 179
	if int32(1)<<(uint(at)%32)&165 != 0 {
		goto y
	}
	au = 0
z:
	av = 0
	if base.B2i32(au == av)&base.B2i32(as != 101) == av {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aw == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aw - 1
C:
	goto i
o:
	j = d - 178
	if 11 < uint32(j) {
		goto g
	}
	v = int32(1) << (uint(j) % 32)
	if v&322 == 0 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if o == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C)))
	p = aH + o<<2 - 4
	D = o
E:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if base.B2i32(d == F)&base.B2i32(E == 2) != 0 {
		H = q
		goto F
	}
	aI = Fn3350(m, F, E, 64)
	a = m.M
	if aI != 0 {
		goto j
	}
	G = D - 1
	if G != 0 {
		p = p - 4
		D = G
		goto E
	}
j:
	H = 0
F:
	if H == 0 {
		goto G
	}
H:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(aK+aL<<2-4)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = J - 179
	if int32(1)<<(uint(K)%32)&165 != 0 {
		goto I
	}
	L = 0
J:
	N = 0
	if base.B2i32(L == N)&base.B2i32(J != 101) == N {
		goto K
	}
L:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O - 1
M:
	goto H
D:
	if v&2180 != 0 {
		goto d
	}
	if j != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if k == 0 {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	l = aD + k<<2 - 4
	x = k
N:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = y - 179
	if 7 < uint32(z) {
		goto l
	}
	if int32(1)<<(uint(z)%32)&161 == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if aE == 2 {
		B = n
		goto O
	}
l:
	aF = Fn3350(m, y, 2, 64)
	a = m.M
	if aF != 0 {
		goto k
	}
	A = x - 1
	if A != 0 {
		l = l - 4
		x = A
		goto N
	}
k:
	B = 0
O:
	if B != 0 {
		goto i
	}
	Fn3467(m, l0, l1, 25)
	a = m.M
	aG = m.ExcPending
	if aG == 0 {
		b = 1
		goto a
	}
b:
	return 0
G:
	Fn3467(m, l0, l1, 25)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	b = 1
	goto a
P:
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if P == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P - 1
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	b = 1
	goto a
I:
	L = base.B2i32(uint32(K) <= 7)
	goto J
K:
	aM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if aM == 2 {
		goto P
	}
	goto L
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if s == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = a2 + s<<2 - 4
	af = s
R:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ah = ag - 179
	if 7 < uint32(ah) {
		goto n
	}
	if int32(1)<<(uint(ah)%32)&161 == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if a3 == 2 {
		aj = u
		goto S
	}
n:
	a4 = Fn3350(m, ag, 2, 64)
	a = m.M
	if a4 != 0 {
		goto m
	}
	ai = af - 1
	if ai != 0 {
		t = t - 4
		af = ai
		goto R
	}
m:
	aj = 0
S:
	if aj == 0 {
		goto T
	}
U:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(a6+a7<<2-4)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	am = al - 179
	if int32(1)<<(uint(am)%32)&165 != 0 {
		goto V
	}
	an = 0
W:
	ao = 0
	if base.B2i32(an == ao)&base.B2i32(al != 101) == ao {
		goto X
	}
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ap == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ap - 1
Z:
	goto U
e:
	ad = d - 35
	if 6 < uint32(ad) {
		goto c
	}
	if int32(1)<<(uint(ad)%32)&97 == 0 {
		goto c
	}
	goto f
p:
	if r != 10 {
		goto e
	}
aa:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(aN+aO<<2-4)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	T = S - 179
	if int32(1)<<(uint(T)%32)&165 != 0 {
		goto ab
	}
	U = 0
ac:
	V = 0
	if base.B2i32(U == V)&base.B2i32(S != 101) == V {
		goto ad
	}
ae:
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if W == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = W - 1
af:
	goto aa
ag:
	aQ = Fn3470(m, l0, l1, 2)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if aQ == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	b = 1
	goto a
ab:
	U = base.B2i32(uint32(T) <= 7)
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if aP == 2 {
		goto ag
	}
	goto ae
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aT)+144)) = 3
	b = 1
	goto a
ai:
	bf = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bf
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 189
	aY = Fn3470(m, l0, c, 2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if aY == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2610
	b = 0
	goto a
r:
	aa = base.B2i32(uint32(Z) <= 7)
	goto s
t:
	aX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if aX == 2 {
		goto ai
	}
	goto u
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a1)+144)) = 3
	b = 1
	goto a
T:
	Fn3467(m, l0, l1, 25)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	b = 1
	goto a
ak:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aq == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq - 1
al:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto h
V:
	an = base.B2i32(uint32(am) <= 7)
	goto W
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if a8 == 2 {
		goto ak
	}
	goto Y
am:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ax == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ax - 1
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2614
	goto h
y:
	au = base.B2i32(uint32(at) <= 7)
	goto z
A:
	bb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if bb == 2 {
		goto am
	}
	goto B
w:
	az = base.B2i32(uint32(ay) <= 10)
	goto x
}
func Fn3643(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, E, F, af, r, ag, ah, G, H, ai, e, s, I, J, K, aj int32
	var t, u, v, w, ak, al, p, f, am, i, j, an, ao, x, ap, g int32
	var k, aq, L, ar, as, at, au, av, b, N, aw, ax, ay, c, az, y int32
	var aA, z, A, B, O, P, Q, C, R, D, aB, aC, S, aD, aE, aF int32
	var T, aG, aH, aI, aJ, U, q, aK, aL, l, aM, V, W, X, h, n int32
	var aN, Y, aO, aP, aQ, aR, aS, d, Z, aT, aU, aa, aV, aW, aX, ab int32
	var aY, aZ, a0, ac, a1, a2, a3, ad, a4, a5, ae int32
	o = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(E-3) <= 4294967293 {
		goto p
	}
	r = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto q
	}
	G = 1
	H = Fn9542(m, r, G)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if H != 0 {
		e = H
		goto e
	}
	t = 9
	u = r
	v = G
	w = 4
f:
	Fn9525(m, t, v, 0, w, u)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
b:
	f = Fn3616(m, p, 2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f != 0 {
		goto r
	}
s:
	return
t:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	p = al
	goto b
p:
	F = 1
	Fn9524(m, F, 2)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		t = F
		u = o
		v = o
		w = 0
		goto f
	}
a:
	return
e:
	if E == 1 {
		p = o
		goto b
	}
	s = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto t
	}
	if I == 1 {
		p = o
		goto b
	}
	J = 2
	K = Fn9542(m, s, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if K != 0 {
		p = K
		goto b
	}
	t = 9
	u = s
	v = J
	w = 5
	goto f
q:
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	e = ah
	goto e
r:
	i = e + 16
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 22404112 {
		goto g
	}
	if j != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	b = an
c:
	N = b + 16
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, _consts[15]))
	ay = *(*int32)(unsafe.Add(a, _consts[16]))
	c = Fn3691(m, l2, N, aw, f, f, ax, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c != b {
		goto u
	}
v:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aB&64 != 0 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	S = aC - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
h:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aE&64 != 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	T = aF - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto i
	}
	Fn9438(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
i:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aH&64 == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aJ&64 != 0 {
		goto y
	}
	U = 262
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	return
g:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+20))
	x = ao & 7
	if x != 0 {
		goto A
	}
	au = Fn3626(m, i, j, 0, 1, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	b = au
	goto c
A:
	if j == 0 {
		goto B
	}
	if uint32(x) < uint32(j) {
		goto C
	}
	g = j
D:
	if 2 <= uint32(g) {
		goto E
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	at = *(*int32)(unsafe.Add(a, uint32(as<<2)+uint32(_consts[17])))
	b = at
	goto c
B:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	b = ap
	goto c
C:
	g = x
	goto D
E:
	k = Fn9488(m, g, 1, 24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	L = k + 16
	if g != 0 {
		goto F
	}
G:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(g+L))) = uint8(ar)
	b = k
	goto c
F:
	base.MemoryCopy(m, L, i, g)
	goto G
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 22404112 {
		goto k
	}
	if 1 < uint32(q) {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	d = aK
d:
	Z = 16
	aT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = Fn11778(m, c+Z, aT, d+Z, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aW&64 != 0 {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	ab = aX - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	if ab != 0 {
		goto l
	}
	Fn9438(m, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
l:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aZ&64 != 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	Fn9438(m, c)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
m:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a2&64 != 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = a3 - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto n
	}
	Fn9438(m, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if a5&64 != 0 {
		goto H
	}
	ae = 262
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto s
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != aA {
		goto j
	}
	z = 0
	if y == z {
		D = z
		goto o
	}
	A = N
	B = c + 16
	O = y
J:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if P == Q {
		goto K
	}
	D = P - Q
o:
	if D != 0 {
		goto j
	}
	goto v
K:
	C = 1
	R = O - C
	if R != 0 {
		A = A + C
		B = B + C
		O = R
		goto J
	}
	D = z
	goto o
w:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
	goto x
y:
	U = 6
	goto z
k:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = aL & 7
	if l != 0 {
		goto L
	}
	aR = Fn3626(m, i, q, 1, -1, f)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	d = aR
	goto d
L:
	if uint32(q) <= uint32(l) {
		goto M
	}
	V = l + i
	W = 0 - l
	X = q - l
	if uint32(W) < uint32(X) {
		goto N
	}
	h = X
O:
	if 2 <= uint32(h) {
		goto P
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP<<2)+uint32(_consts[17])))
	d = aQ
	goto d
M:
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	d = aM
	goto d
N:
	h = W
	goto O
P:
	n = Fn9488(m, h, 1, 24)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	Y = n + 16
	if h != 0 {
		goto Q
	}
R:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+h))) = uint8(aO)
	d = n
	goto d
Q:
	base.MemoryCopy(m, Y, V, h)
	goto R
H:
	ae = 6
	goto I
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, g, al, am, z, A, an, b, B, C, ao, ap, aq, D, ar, as int32
	var at, au, av, aw, E, ax, ay, az, aA, aB, F, aC, aD, aE, aF, c int32
	var s, aG, aH, k, aI, G, aJ, aK, aL, aM, t, i, H, e, I, aN int32
	var aO, o, J, aP, d, aQ, aR, aS, l, aT, j, u, K, aU, aV, L int32
	var N, v, aW, aX, aY, O, aZ, p, P, a0, a1, Q, R, a2, q, a3 int32
	var a4, S, T, U, a5, r, V, a6, W, a7, X, Y, Z, w, x, a8 int32
	var a9, ba, n, bb, bc, aa, y, ab, ac, ad, ae, af, bd, ag, ah, be int32
	var bf, bg, ai, f, bh, bi, aj, h int32
	_ = as
	ak = m.G0
	g = ak - 32
	m.G0 = g
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	if uint32(g) <= uint32(al) {
		goto q
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z == 10 {
		goto r
	}
	b = l1
	B = z
s:
	switch B & 255 {
	case 0:
		goto b
	default:
	case 6:
		goto t
	case 7:
		goto h
	case 8:
		goto u
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ae == 10 {
		goto v
	}
	ag = b
	ah = ae
w:
	switch ah&255 - 2 {
	case 0, 1, 16:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto B
	case 6:
		goto C
	case 7:
		goto D
	case 8, 9, 13, 15:
		goto E
	case 10:
		goto F
	case 11:
		goto G
	case 12:
		goto H
	case 14:
		goto I
	case 17:
		goto J
	default:
		ai = 8710061
	}
K:
	f = ai
a:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	Fn8924(m, 0, 2, 8678759, g)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	if bi == 0 {
		goto b
	}
	h = 1
d:
	m.G0 = g + 32
	return h
q:
	Fn10088(m)
	a = m.M
	am = m.ExcPending
	if am == 0 {
		h = 1
		goto d
	}
c:
	return 0
b:
	h = 0
	goto d
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj&64 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj & -97
	goto b
L:
	if c == 0 {
		goto b
	}
	goto i
f:
	I = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if I != 0 {
		goto M
	}
N:
	if e == c {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ad&64 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ad & -97
j:
	if c == 0 {
		goto b
	}
	goto i
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(aI) < 2 {
		goto O
	}
	G = Fn11278(m, k)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aK&64 == 0 {
		goto P
	}
	t = G
Q:
	if t == 0 {
		goto L
	}
	i = t
R:
	if i == c {
		e = i
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if H&96 != 0 {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H | 32
	e = i
	goto f
l:
	if c != 0 {
		goto S
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aH != 7 {
		goto b
	}
	goto k
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	aE = m.T0[aD].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto c
	}
	c = aE
	goto l
h:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	c = aB
	goto l
u:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l0
	Fn8924(m, 0, 8192, 8938349, g+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	if az != 0 {
		goto U
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch aA - 7 {
	case 0:
		goto h
	case 1:
		goto T
	default:
		goto b
	}
t:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	ap = *(*int32)(unsafe.Add(a, _consts[16]))
	aq = *(*int32)(unsafe.Add(a, _consts[15]))
	D = Fn3931(m, C+16, ao, l2, l3, ap, aq, g+28)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = 25538248
	at = *(*int32)(unsafe.Add(a, _consts[19]))
	au = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, _consts[19])) = at + au
	Fn11796(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	aw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aw&64 != 0 {
		goto V
	}
	E = 262
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	ax = *(*int32)(unsafe.Add(a, _consts[4]))
	if ax == 0 {
		goto b
	}
	h = 1
	goto d
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	b = A + 8
	B = an
	goto s
V:
	E = 6
	goto W
U:
	h = 1
	goto d
S:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&32 != 0 {
		goto X
	}
	if s&64 == 0 {
		goto Y
	}
Z:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aG == 7 {
		goto k
	}
	e = c
	goto f
X:
	h = 1
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s | 32
	goto Z
O:
	i = k
	goto R
P:
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aL - 1
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	t = aM
	goto Q
M:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = aO
	J = I
aa:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o+8))))
	switch aP {
	case 0:
		goto m
	default:
	case 12:
		goto ab
	}
	n = o
e:
	bb = Fn3658(m, l0, n, l2, l3)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if bb == 0 {
		goto m
	}
	if e == c {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aa&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa & -97
n:
	y = 1
	if c == 0 {
		h = y
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ab&64 != 0 {
		h = y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab & -97
	h = y
	goto d
m:
	ac = J - 1
	if ac != 0 {
		o = o + (aN<<1&8 ^ 24)
		J = ac
		goto aa
	}
	goto N
ab:
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aQ != 10 {
		n = d
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+16)))
	if aS != 6 {
		n = d
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	if aT&64 != 0 {
		goto ac
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+184))
	S = *(*int32)(unsafe.Add(a, uint32(a4+(d-l-32)>>2)))
	if S != 0 {
		x = S
		goto ad
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+108))
	if U != 0 {
		goto ae
	}
af:
	Z = 0
ag:
	w = Z
ah:
	if w == 0 {
		n = d
		goto e
	}
	x = w
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if a8&33554431 == 0 {
		n = d
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn10104(m, a9+24, x)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto c
	}
	n = d
	goto e
ac:
	j = l
ai:
	u = (d - j - 32) >> 4
	if u < 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if aU <= u {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(K)+184))
	L = *(*int32)(unsafe.Add(a, uint32(aV+u<<2)))
	if L == 0 {
		R = j
		goto p
	}
	q = L
g:
	w = q
	goto ah
p:
	a2 = Fn11592(m, R, d)
	a = m.M
	q = a2
	goto g
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+184))
	Q = *(*int32)(unsafe.Add(a, uint32(a1+(d-p-32)>>2)))
	if Q != 0 {
		q = Q
		goto g
	}
	R = p
	goto p
o:
	N = 0
	v = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if v < N {
		q = N
		goto g
	}
	if 1073741824 <= uint32(v) {
		goto ak
	}
	p = j
	P = v
al:
	if P&1073741824 != 0 {
		j = p
		goto ai
	}
	goto aj
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = Fn11325(m, 25636660, aW)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	O = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	p = O
	P = aZ
	goto al
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+104))
	r = a5
	V = U * 24
am:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	if a6 != 0 {
		goto an
	}
ao:
	X = 24
	Y = V - X
	if Y != 0 {
		r = r + X
		V = Y
		goto am
	}
	goto af
an:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if a7 == d-l {
		Z = W
		goto ag
	}
	goto ao
x:
	ai = 8704188
	goto K
E:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	f = 8493834
	goto a
I:
	f = 8894789
	goto a
H:
	f = 8890053
	goto a
B:
	f = 8414624
	goto a
G:
	f = 8837936
	goto a
F:
	f = 8838188
	goto a
D:
	f = 8868385
	goto a
A:
	f = 8757634
	goto a
z:
	f = 8493975
	goto a
y:
	f = 8459706
	goto a
C:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	f = bg + 16
	goto a
v:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	ag = af + 8
	ah = bd
	goto w
}
func Fn4447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, i, j, v, w, x, y, z, A, B, d, k, C, l, D int32
	var E, e, F, G, f, H, I, g, J, K, n, L, o, b, N, O int32
	var p, q, P, r, Q, R, s, t, S, h int32
	u = m.G0
	c = u - 16
	m.G0 = c
	i = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v == 0 {
		h = i
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w <= l1 {
		h = i
		goto c
	}
	x = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	z = Fn11253(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = B + l1*96
	k = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if k != 0 {
		goto d
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if l&1 != 0 {
		goto f
	}
	e = l
g:
	if e&2 != 0 {
		goto h
	}
	f = e
i:
	if f&8 != 0 {
		goto j
	}
	g = f
k:
	if g&4 != 0 {
		goto l
	}
	n = g
m:
	if n&16 != 0 {
		goto n
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(d)+84))
	switch o {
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
		goto x
	case 9:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 13:
		goto C
	case 14:
		goto D
	default:
		p = o
	case 16:
		goto E
	case 242:
		goto F
	case 245:
		goto G
	case 246:
		goto H
	case 247:
		goto I
	case 248:
		goto J
	case 249:
		goto K
	case 250:
		goto L
	case 251:
		goto M
	case 252:
		goto N
	case 253:
		goto O
	case 254:
		b = 9095953
		goto a
	case 255:
		goto P
	}
Q:
	q = p - 1
	if uint32(q) <= 15 {
		goto R
	}
	r = 2
S:
	Fn9572(m, l2, 8808118, 8, r)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	Fn9579(m, l2, 8537363, 5, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s != 0 {
		goto T
	}
	t = 9355702
U:
	Fn9577(m, l2, 8837524, 5, t)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	h = 0
c:
	m.G0 = c + 16
	return h
b:
	return 0
d:
	Fn9577(m, l2, 8770912, 9, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
f:
	Fn9592(m, c, 8709481)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+72))
	e = E
	goto g
h:
	Fn9592(m, c, 8406767)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+72))
	f = G
	goto i
j:
	Fn9592(m, c, 8407437)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+72))
	g = I
	goto k
l:
	Fn9592(m, c, 8407078)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+72))
	n = K
	goto m
n:
	Fn9592(m, c, 8991177)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto o
a:
	Fn9577(m, l2, 8808405, 11, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+84))
	p = O
	goto Q
v:
	b = 9081039
	goto a
N:
	b = 9129974
	goto a
M:
	b = 9129809
	goto a
L:
	b = 9129785
	goto a
K:
	b = 9129569
	goto a
B:
	b = 9109442
	goto a
A:
	b = 9109568
	goto a
G:
	b = 9068804
	goto a
F:
	b = 9053696
	goto a
D:
	b = 9105120
	goto a
z:
	b = 9105146
	goto a
I:
	b = 9075658
	goto a
J:
	b = 9027697
	goto a
C:
	b = 9062259
	goto a
w:
	b = 9064412
	goto a
P:
	b = 9007565
	goto a
H:
	b = 9083983
	goto a
p:
	b = 9083986
	goto a
u:
	b = 9112600
	goto a
t:
	b = 9029490
	goto a
y:
	b = 9181320
	goto a
x:
	b = 9094305
	goto a
s:
	b = 9094309
	goto a
r:
	b = 9020602
	goto a
E:
	b = 9026838
	goto a
q:
	b = 9008394
	goto a
O:
	b = 9094790
	goto a
R:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[20]))))
	r = P
	goto S
T:
	t = s
	goto U
}
func Fn4583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, e, B, o, aq, ar, C, D, as, h, c, at, au, i, av, E int32
	var aw, p, q, F, G, H, j, I, k, J, ax, r, ay, az, aA, s int32
	var aB, aC, K, aD, aE, aF, L, N, aG, aH, aI, O, P, aJ, Q, R int32
	var aK, S, T, U, aL, V, W, aM, aN, X, b, Y, aO, aP, Z, aQ int32
	var aa, aR, ab, aS, ac, aT, aU, g, aV, ad, l, t, u, aW, aX, aY int32
	var ae, aZ, a0, v, a1, a2, d, a3, af, ag, a4, a5, ah, w, x, ai int32
	var y, aj, n, a6, ak, a7, al, a8, a9, ba, z, f, bb, bc, am, bd int32
	var an, be, bf, bg, bh, bi, A, bj, ao, bk int32
	_ = bh
	ap = m.G0
	e = ap - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 3 {
		goto o
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[21]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	r = c
q:
	if r == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, az+16, 0, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
s:
	ao = 0
	Fn8924(m, ao, 8, 8853225, ao)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	if l != 0 {
		goto t
	}
u:
	Fn9438(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 7 < uint32(w) {
		goto h
	}
	if int32(1)<<(uint(w)%32)&225 == 0 {
		goto h
	}
	if b == 0 {
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if a9 == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+724))
	z = ba
i:
	f = Fn4567(m, z)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	Fn8924(m, 0, 2, 8575593, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am&64 != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	an = bd - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto d
	}
	if am&128 != 0 {
		goto x
	}
	Fn9438(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	Fn27076(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	if b == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ah = a5
A:
	w = ah
	goto g
B:
	ag = 0
	Fn11869(m, ag, 8479551, ag)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
j:
	aO = Fn27124(m, b, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto s
	}
	Z = Fn27096(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if Z != 0 {
		goto C
	}
D:
	aU = *(*int32)(unsafe.Add(a, uint32(X)))
	g = Fn4584(m, aU, e+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	ad = Y + 16
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	t = 0
	u = Fn27100(m, b, ad, l, t, g, t, t)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if aX&2 == 0 {
		d = u
		goto k
	}
	if b == 0 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ae = aY
F:
	if ae == 0 {
		d = u
		goto k
	}
	Fn27076(m, u)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn27062(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	v = 0
	a1 = Fn27100(m, b, ad, l, v, g, v, v)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = a1
k:
	if d == 0 {
		goto y
	}
	if d == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	af = a3
H:
	w = af
	goto g
I:
	V = *(*int32)(unsafe.Add(a, _consts[23]))
	W = 0
	Fn8924(m, W, 8192, 8910371, W)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if V == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(V-16)))
	X = R
	b = aN
	Y = Q
	goto j
l:
	Fn9525(m, 9, T, 0, U, S)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
m:
	R = l0 - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aK == 7 {
		goto I
	}
	S = R
	T = 2
	U = 6
	goto l
n:
	N = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aG != 7 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(aI-16)))
	if O != 0 {
		X = N
		b = O
		Y = L
		goto j
	}
	P = 0
	Fn11869(m, P, 8915501, P)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
K:
	Fn9524(m, 2, 3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
o:
	if B != 2 {
		goto K
	}
	o = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto L
	}
	C = 1
	D = Fn9542(m, o, C)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if D != 0 {
		Q = D
		goto m
	}
	S = o
	T = C
	U = 4
	goto l
L:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = ar
	goto m
a:
	return
e:
	s = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto M
	}
	K = Fn9542(m, s, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if K != 0 {
		L = K
		goto n
	}
	Fn9525(m, 9, 2, 0, 4, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if c == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if i == c {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if av&1 != 0 {
		goto N
	}
	H = i
O:
	j = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(j == c)
	if j == c {
		k = I
		goto f
	}
	if j != 0 {
		H = j
		goto O
	}
	k = I
f:
	J = k
P:
	if J != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[21]))
	r = ax
	goto q
N:
	E = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if E == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+288))
	p = aw
	q = E - 1
R:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = base.B2i32(F == c)
	if F == c {
		k = G
		goto f
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto R
	}
	k = G
	goto f
Q:
	J = 0
	goto P
r:
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
M:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	L = aC
	goto n
J:
	Fn9525(m, 9, 3, 0, 6, N)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
C:
	aa = Z
S:
	Fn27076(m, aa)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	ab = Fn27096(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if ab != 0 {
		aa = ab
		goto S
	}
	ac = 0
	Fn8924(m, ac, 8, 8438276, ac)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto D
E:
	ae = 1
	goto F
G:
	af = 7
	goto H
z:
	ah = 1
	goto A
t:
	x = g
	ai = l
T:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y-12)))
	if aj&64 != 0 {
		goto c
	}
	n = y - 16
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto c
	}
	if aj&128 != 0 {
		goto U
	}
	Fn9438(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	al = ai - 1
	if al != 0 {
		x = x + 4
		ai = al
		goto T
	}
	goto u
U:
	Fn27978(m, n)
	a = m.M
	goto c
h:
	if d != 0 {
		goto V
	}
	Fn27076(m, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	z = 9327185
	goto i
w:
	z = 9301590
	goto i
x:
	Fn27978(m, f)
	a = m.M
	goto d
V:
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
	bh = Fn9569(m, l1, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(A-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(A-12))) = d
	*(*int32)(unsafe.Add(a, uint32(A-16))) = b
	goto b
}
func Fn4586(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, e, z, o, aq, ar, A, B, as, h, c, at, au, i, av, C int32
	var aw, p, q, D, E, F, j, G, k, H, ax, r, ay, az, aA, s int32
	var aB, aC, I, aD, aE, aF, J, K, aG, aH, aI, L, N, aJ, O, P int32
	var aK, Q, R, S, aL, T, U, aM, aN, V, b, W, aO, aP, X, aQ int32
	var Y, aR, Z, aS, aa, aT, aU, g, aV, ab, l, ac, t, aW, aX, aY int32
	var ad, aZ, a0, ae, a1, a2, d, a3, af, ag, a4, a5, ah, u, v, ai int32
	var w, aj, n, a6, ak, a7, al, a8, a9, ba, x, f, bb, bc, am, bd int32
	var an, be, bf, bg, bh, bi, y, bj, ao, bk int32
	_ = bh
	ap = m.G0
	e = ap - 16
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 3 {
		goto o
	}
	h = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[21]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	r = c
q:
	if r == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9525(m, 3, 1, az+16, 0, h)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
s:
	ao = 0
	Fn8924(m, ao, 8, 8853225, ao)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	if l != 0 {
		goto t
	}
u:
	Fn9438(m, g)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if 7 < uint32(u) {
		goto h
	}
	if int32(1)<<(uint(u)%32)&225 == 0 {
		goto h
	}
	if b == 0 {
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+732))
	if a9 == 0 {
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+724))
	x = ba
i:
	f = Fn4567(m, x)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 16
	Fn8924(m, 0, 2, 8575593, e)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am&64 != 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	an = bd - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto d
	}
	if am&128 != 0 {
		goto x
	}
	Fn9438(m, f)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
d:
	Fn27076(m, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	if b == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ah = a5
A:
	u = ah
	goto g
B:
	ag = 0
	Fn11869(m, ag, 8479551, ag)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
j:
	aO = Fn27124(m, b, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if aO != 0 {
		goto s
	}
	X = Fn27096(m, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if X != 0 {
		goto C
	}
D:
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	g = Fn4584(m, aU, e+12)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	ab = W + 16
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = 0
	t = Fn27102(m, b, ab, l, g, ac, ac)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if aX&2 == 0 {
		d = t
		goto k
	}
	if b == 0 {
		goto E
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ad = aY
F:
	if ad == 0 {
		d = t
		goto k
	}
	Fn27076(m, t)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Fn27062(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	ae = 0
	a1 = Fn27102(m, b, ab, l, g, ae, ae)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	d = a1
k:
	if d == 0 {
		goto y
	}
	if d == 0 {
		goto G
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	af = a3
H:
	u = af
	goto g
I:
	T = *(*int32)(unsafe.Add(a, _consts[23]))
	U = 0
	Fn8924(m, U, 8192, 8910371, U)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if T == 0 {
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T-16)))
	V = P
	b = aN
	W = O
	goto j
l:
	Fn9525(m, 9, R, 0, S, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
m:
	P = l0 - -64
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aK == 7 {
		goto I
	}
	Q = P
	R = 2
	S = 6
	goto l
n:
	K = l0 + 80
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aG != 7 {
		goto J
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(aI-16)))
	if L != 0 {
		V = K
		b = L
		W = J
		goto j
	}
	N = 0
	Fn11869(m, N, 8915501, N)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	goto b
K:
	Fn9524(m, 2, 3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
o:
	if z != 2 {
		goto K
	}
	o = l0 + 48
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aq == 6 {
		goto L
	}
	A = 1
	B = Fn9542(m, o, A)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if B != 0 {
		O = B
		goto m
	}
	Q = o
	R = A
	S = 4
	goto l
L:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	O = ar
	goto m
a:
	return
e:
	s = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto M
	}
	I = Fn9542(m, s, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if I != 0 {
		J = I
		goto n
	}
	Fn9525(m, 9, 2, 0, 4, s)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if c == 0 {
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if i == c {
		goto e
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if av&1 != 0 {
		goto N
	}
	F = i
O:
	j = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(j == c)
	if j == c {
		k = G
		goto f
	}
	if j != 0 {
		F = j
		goto O
	}
	k = G
f:
	H = k
P:
	if H != 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[21]))
	r = ax
	goto q
N:
	C = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if C == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+288))
	p = aw
	q = C - 1
R:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	E = base.B2i32(D == c)
	if D == c {
		k = E
		goto f
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto R
	}
	k = E
	goto f
Q:
	H = 0
	goto P
r:
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
M:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	J = aC
	goto n
J:
	Fn9525(m, 9, 3, 0, 6, K)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
C:
	Y = X
S:
	Fn27076(m, Y)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	Z = Fn27096(m, b)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if Z != 0 {
		Y = Z
		goto S
	}
	aa = 0
	Fn8924(m, aa, 8, 8438276, aa)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto D
E:
	ad = 1
	goto F
G:
	af = 7
	goto H
z:
	ah = 1
	goto A
t:
	v = g
	ai = l
T:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w-12)))
	if aj&64 != 0 {
		goto c
	}
	n = w - 16
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto c
	}
	if aj&128 != 0 {
		goto U
	}
	Fn9438(m, n)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	al = ai - 1
	if al != 0 {
		v = v + 4
		ai = al
		goto T
	}
	goto u
U:
	Fn27978(m, n)
	a = m.M
	goto c
h:
	if d != 0 {
		goto V
	}
	Fn27076(m, 0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
v:
	x = 9327185
	goto i
w:
	x = 9301590
	goto i
x:
	Fn27978(m, f)
	a = m.M
	goto d
V:
	bg = *(*int32)(unsafe.Add(a, _consts[24]))
	bh = Fn9569(m, l1, bg)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(y-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(y-12))) = d
	*(*int32)(unsafe.Add(a, uint32(y-16))) = b
	goto b
}
func Fn4655(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, h, aq, G, ar, i, as, j, d, at, au, k, av, H, aw, r int32
	var s, I, J, K, l, L, n, N, ax, t, ay, az, aA, u, aB, aC int32
	var O, aD, aE, P, Q, aF, aG, aH, b, R, aI, v, aJ, aK, g, aL int32
	var aM, S, aN, T, aO, aP, U, aQ, aR, c, aS, V, e, w, aT, aU int32
	var W, x, y, X, o, aV, Y, aW, Z, aX, aY, aZ, aa, z, A, ab int32
	var p, a0, ac, a1, ad, a2, a3, a4, ae, a5, B, a6, a7, af, C, D int32
	var ag, q, a8, ah, a9, ai, ba, E, bb, aj, bc, f, ak, al, am, an int32
	var bd, be, bf, ao, bg, F int32
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq != 3 {
		goto o
	}
	j = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	t = d
q:
	if t == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn9525(m, 3, 1, az+16, 0, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
o:
	G = 3
	Fn9524(m, G, G)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	return
f:
	u = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto s
	}
	O = Fn9542(m, u, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if O != 0 {
		P = O
		goto j
	}
	Fn9525(m, 9, 2, 0, 4, u)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if d == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if k == d {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if av&1 != 0 {
		goto t
	}
	K = k
u:
	l = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(l == d)
	if l == d {
		n = L
		goto g
	}
	if l != 0 {
		K = l
		goto u
	}
	n = L
g:
	N = n
v:
	if N != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, _consts[21]))
	t = ax
	goto q
t:
	H = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if H == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = aw
	s = H - 1
x:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = base.B2i32(I == d)
	if I == d {
		n = J
		goto g
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto x
	}
	n = J
	goto g
w:
	N = 0
	goto v
r:
	Fn9525(m, 9, 1, 0, 18, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	Q = l0 + 80
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aF != 7 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(aH-16)))
	if b == 0 {
		goto z
	}
	v = 0
	if b == v {
		g = v
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aJ == 1 {
		g = v
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	g = aK
k:
	if g != 0 {
		goto l
	}
	aL = Fn27124(m, b, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto l
	}
	S = 0
	Fn8924(m, S, 8, 8853183, S)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	P = aC
	goto j
y:
	Fn9525(m, 9, 3, 0, 6, Q)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
z:
	R = 0
	Fn11869(m, R, 8915501, R)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	T = Fn27096(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if T != 0 {
		goto A
	}
B:
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = Fn4584(m, aR, h+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	V = P + 16
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	w = 0
	aT = Fn27088(m, b, V, e, w, c, w, w)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto C
	}
	if g != 0 {
		goto D
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if a3&2 == 0 {
		goto m
	}
	if b == 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ae = a4
F:
	if ae == 0 {
		goto m
	}
	Fn27062(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
m:
	B = 0
	a6 = Fn27088(m, b, V, e, B, c, B, B)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto h
	}
	if e != 0 {
		goto G
	}
H:
	Fn9438(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	Fn27076(m, T)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	U = 0
	Fn8924(m, U, 8, 9105924, U)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto B
i:
	switch F + 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
h:
	E = Fn27126(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	switch E + 1 {
	case 0:
		goto K
	case 1:
		goto n
	default:
	}
	aj = 10000
	bc = m.G0
	f = bc - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ak = 1000000
	al = base.I32_div_u_s(aj, ak)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(al)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = (aj - al*ak) * 1000
	am = Fn27707(m, f)
	a = m.M
	if am != 0 {
		goto L
	}
M:
	m.G0 = f + 16
	goto h
C:
	if e != 0 {
		goto N
	}
O:
	Fn9438(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	aY = Fn27126(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	F = aY
	goto i
N:
	W = e
	x = c
P:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(y-12)))
	if X&64 != 0 {
		goto c
	}
	o = y - 16
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	Y = aV - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto c
	}
	if X&128 != 0 {
		goto Q
	}
	Fn9438(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	Z = W - 1
	if Z != 0 {
		W = Z
		x = x + 4
		goto P
	}
	goto O
Q:
	Fn27978(m, o)
	a = m.M
	goto c
D:
	if e != 0 {
		goto R
	}
S:
	Fn9438(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	aa = e
	z = c
T:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A-12)))
	if ab&64 != 0 {
		goto d
	}
	p = A - 16
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	ac = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto d
	}
	if ab&128 != 0 {
		goto U
	}
	Fn9438(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	ad = aa - 1
	if ad != 0 {
		aa = ad
		z = z + 4
		goto T
	}
	goto S
U:
	Fn27978(m, p)
	a = m.M
	goto d
E:
	ae = 1
	goto F
G:
	af = e
	C = c
V:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D-12)))
	if ag&64 != 0 {
		goto e
	}
	q = D - 16
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto e
	}
	if ag&128 != 0 {
		goto W
	}
	Fn9438(m, q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	ai = af - 1
	if ai != 0 {
		af = ai
		C = C + 4
		goto V
	}
	goto H
W:
	Fn27978(m, q)
	a = m.M
	goto e
n:
	be = Fn27124(m, b, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		F = E
		goto i
	}
	ao = 0
	Fn8924(m, ao, 8, 8853225, ao)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	F = E
	goto i
K:
	an = 0
	Fn8924(m, an, 8, 8609577, an)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
L:
	*(*int32)(unsafe.Add(a, _consts[25])) = am
	goto M
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn4657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ap, h, aq, E, ar, i, as, j, d, at, au, k, av, F, aw, r int32
	var s, G, H, I, l, J, n, K, ax, t, ay, az, aA, u, aB, aC int32
	var L, aD, aE, N, O, aF, aG, aH, b, P, aI, v, aJ, aK, g, aL int32
	var aM, Q, aN, R, aO, aP, S, aQ, aR, c, aS, T, e, U, aT, aU int32
	var V, w, x, W, o, aV, X, aW, Y, aX, aY, aZ, Z, y, z, aa int32
	var p, a0, ab, a1, ac, a2, a3, a4, ad, a5, ae, a6, a7, af, A, B int32
	var ag, q, a8, ah, a9, ai, ba, C, bb, aj, bc, f, ak, al, am, an int32
	var bd, be, bf, ao, bg, D int32
	ap = m.G0
	h = ap - 16
	m.G0 = h
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aq != 3 {
		goto o
	}
	j = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[21]))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	t = d
q:
	if t == 0 {
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)+4))
	Fn9525(m, 3, 1, az+16, 0, j)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
o:
	E = 3
	Fn9524(m, E, E)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	as = m.ExcPending
	if as == 0 {
		goto b
	}
a:
	return
f:
	u = l0 - -64
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aB == 6 {
		goto s
	}
	L = Fn9542(m, u, 2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if L != 0 {
		N = L
		goto j
	}
	Fn9525(m, 9, 2, 0, 4, u)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto b
p:
	if d == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if k == d {
		goto f
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if av&1 != 0 {
		goto t
	}
	I = k
u:
	l = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(l == d)
	if l == d {
		n = J
		goto g
	}
	if l != 0 {
		I = l
		goto u
	}
	n = J
g:
	K = n
v:
	if K != 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, _consts[21]))
	t = ax
	goto q
t:
	F = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if F == 0 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = aw
	s = F - 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	H = base.B2i32(G == d)
	if G == d {
		n = H
		goto g
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto x
	}
	n = H
	goto g
w:
	K = 0
	goto v
r:
	Fn9525(m, 9, 1, 0, 18, j)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	O = l0 + 80
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aF != 7 {
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(aH-16)))
	if b == 0 {
		goto z
	}
	v = 0
	if b == v {
		g = v
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if aJ == 1 {
		g = v
		goto k
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+275)))
	g = aK
k:
	if g != 0 {
		goto l
	}
	aL = Fn27124(m, b, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != -1 {
		goto l
	}
	Q = 0
	Fn8924(m, Q, 8, 8853183, Q)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	N = aC
	goto j
y:
	Fn9525(m, 9, 3, 0, 6, O)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto b
z:
	P = 0
	Fn11869(m, P, 8915501, P)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto b
l:
	R = Fn27096(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if R != 0 {
		goto A
	}
B:
	aR = *(*int32)(unsafe.Add(a, uint32(O)))
	c = Fn4584(m, aR, h+12)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	T = N + 16
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = 0
	aT = Fn27092(m, b, T, e, c, U, U)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto C
	}
	if g != 0 {
		goto D
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if a3&2 == 0 {
		goto m
	}
	if b == 0 {
		goto E
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ad = a4
F:
	if ad == 0 {
		goto m
	}
	Fn27062(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
m:
	ae = 0
	a6 = Fn27092(m, b, T, e, c, ae, ae)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	if a6 != 0 {
		goto h
	}
	if e != 0 {
		goto G
	}
H:
	Fn9438(m, c)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	Fn27076(m, R)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	S = 0
	Fn8924(m, S, 8, 9105924, S)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto B
i:
	switch D + 1 {
	case 0:
		goto I
	case 1:
		goto J
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
h:
	C = Fn27126(m, b)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	switch C + 1 {
	case 0:
		goto K
	case 1:
		goto n
	default:
	}
	aj = 10000
	bc = m.G0
	f = bc - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ak = 1000000
	al = base.I32_div_u_s(aj, ak)
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(al)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = (aj - al*ak) * 1000
	am = Fn27707(m, f)
	a = m.M
	if am != 0 {
		goto L
	}
M:
	m.G0 = f + 16
	goto h
C:
	if e != 0 {
		goto N
	}
O:
	Fn9438(m, c)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	aY = Fn27126(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	D = aY
	goto i
N:
	V = e
	w = c
P:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(x-12)))
	if W&64 != 0 {
		goto c
	}
	o = x - 16
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	X = aV - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		goto c
	}
	if W&128 != 0 {
		goto Q
	}
	Fn9438(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
c:
	Y = V - 1
	if Y != 0 {
		V = Y
		w = w + 4
		goto P
	}
	goto O
Q:
	Fn27978(m, o)
	a = m.M
	goto c
D:
	if e != 0 {
		goto R
	}
S:
	Fn9438(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
R:
	Z = e
	y = c
T:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z-12)))
	if aa&64 != 0 {
		goto d
	}
	p = z - 16
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ab
	if ab != 0 {
		goto d
	}
	if aa&128 != 0 {
		goto U
	}
	Fn9438(m, p)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
d:
	ac = Z - 1
	if ac != 0 {
		Z = ac
		y = y + 4
		goto T
	}
	goto S
U:
	Fn27978(m, p)
	a = m.M
	goto d
E:
	ad = 1
	goto F
G:
	af = e
	A = c
V:
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B-12)))
	if ag&64 != 0 {
		goto e
	}
	q = B - 16
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	ah = a8 - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto e
	}
	if ag&128 != 0 {
		goto W
	}
	Fn9438(m, q)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
e:
	ai = af - 1
	if ai != 0 {
		af = ai
		A = A + 4
		goto V
	}
	goto H
W:
	Fn27978(m, q)
	a = m.M
	goto e
n:
	be = Fn27124(m, b, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if be == 0 {
		D = C
		goto i
	}
	ao = 0
	Fn8924(m, ao, 8, 8853225, ao)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	D = C
	goto i
K:
	an = 0
	Fn8924(m, an, 8, 8609577, an)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto n
L:
	*(*int32)(unsafe.Add(a, _consts[25])) = am
	goto M
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
}
func Fn5344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var W, aQ, X, b, Y, s, f, aR, t, u, v, w, l, aS, Z, aa int32
	var x, aT, ab, aU, ac, n, y, d, aV, z, g, aW, aX, ad, ae, aY int32
	var c, A, B, aZ, a0, a1, a2, h, i, j, k, a3, a4, af, a5, a6 int32
	var ag, a7, C, ah, ai, D, E, aj, a8, ak, a9, al, F, am, G, ba int32
	var an, ao, ap, H, I, aq, bb, ar, bc, as, J, at, K, au, bd, o int32
	var av, L, N, aw, be, ax, bf, ay, O, az, P, bg, aA, Q, R, aB int32
	var bh, aC, bi, aD, S, aE, T, aF, bj, bk, bl, aG, bm, bn, bo, bp int32
	var bq, br, aH, bs, bt, p, aI, q, bu, bv, aJ, aK, U, aL, bw, bx int32
	var by, r, aM, bz, bA, bB, bC, bD, aN, bE, bF, e int32
	var bG, V, aO, aP float64
	W = 0
	aQ = m.G0
	X = 32
	b = aQ - X
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	s = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if uint32(s-65) < 26 {
		goto o
	}
	f = s
p:
	aR = base.B2i32(f == 98)
	if f == 98 {
		goto q
	}
	t = 3
r:
	u = int32(*(*int8)(unsafe.Add(a, uint32(l2+aR))))
	if uint32(u-65) < 26 {
		goto s
	}
	v = u
t:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 98 {
		goto u
	}
	l = 2
v:
	if base.B2i32(uint32(l) <= uint32(w))&base.B2i32(uint32(w) <= uint32(t)) == 0 {
		goto w
	}
	if f != 98 {
		goto x
	}
	aa = 48
	x = l0 + aa
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aT == 5 {
		goto y
	}
	ab = 1
	V = Fn9551(m, x, ab)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if base.F64_eq(V, V) != 0 {
		aO = V
		goto g
	}
	h = x
	i = ab
	j = 9
	k = 20
c:
	Fn9525(m, j, i, 0, k, h)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 32
	return e
o:
	f = s | X
	goto p
q:
	t = 4
	goto r
s:
	v = u | 32
	goto t
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if a4 == 0 {
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if a6 <= 0 {
		goto A
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != 122 {
		goto B
	}
	if C != 3 {
		goto h
	}
	o = c + 16
	av = 9073137
	if o == av {
		goto C
	}
	L = o
	N = av
	aw = 3
D:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[26]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[26]))))
	if ax == ay {
		goto E
	}
	P = ax - ay
i:
	if P == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bg != 3 {
		goto h
	}
	aA = 9014512
	if o == aA {
		goto F
	}
	Q = o
	R = aA
	aB = 3
G:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[26]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[26]))))
	if aC == aD {
		goto H
	}
	T = aC - aD
j:
	if T == 0 {
		goto d
	}
h:
	aF = 0
	Fn8924(m, aF, 2, 9267805, aF)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	e = -1
	goto b
u:
	l = 3
	goto v
w:
	Fn9524(m, l, t)
	a = m.M
	aS = m.ExcPending
	if aS == 0 {
		Z = 0
		h = Z
		i = W
		j = Y
		k = Z
		goto c
	}
a:
	return 0
k:
	y = 9
	d = l0 + ac
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if aV != 7 {
		goto I
	}
	z = d + 32
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if aW == 6 {
		goto J
	}
	ad = n + 1
	ae = Fn9542(m, z, ad)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ae != 0 {
		c = ae
		goto l
	}
	h = z
	i = ad
	j = y
	k = 4
	goto c
x:
	ac = 32
	aP = float64(0)
	n = 1
	goto k
g:
	ac = aa
	aP = aO
	n = 2
	goto k
y:
	bG = *(*float64)(unsafe.Add(a, uint32(x)))
	aO = bG
	goto g
I:
	h = d + 16
	i = n
	j = y
	k = 6
	goto c
l:
	A = n + 2
	if uint32(w) < uint32(A) {
		goto f
	}
	B = d + 48
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if aZ == 4 {
		goto K
	}
	a1 = Fn9548(m, B, b+12, A)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	if a1 != 0 {
		goto f
	}
	h = B
	i = A
	j = y
	k = 0
	goto c
J:
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	c = aX
	goto l
K:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a0
	goto f
z:
	af = 0
	Fn8924(m, af, 2, 8409200, af)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	e = -1
	goto b
A:
	ag = 0
	Fn8924(m, ag, 2, 9212072, ag)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	e = -1
	goto b
d:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bl != 1 {
		goto L
	}
	aG = 0
M:
	bm = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, bk+l+aG, l2, bm)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if f == 98 {
		goto N
	}
O:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn5476(m, b+16, bp)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if l5 != 0 {
		goto P
	}
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if aH != 0 {
		goto R
	}
S:
	Fn5479(m, b+16, c)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bA != 1 {
		goto T
	}
U:
	if v == 122 {
		goto V
	}
	aN = 0
W:
	*(*int32)(unsafe.Add(a, uint32(l6))) = aN
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bF
	e = 0
	goto b
B:
	if C == 4 {
		goto X
	}
	an = C
Y:
	if an == 5 {
		goto Z
	}
aa:
	au = 0
	Fn8924(m, au, 2, 9268024, au)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	e = -1
	goto b
X:
	ah = c + 16
	ai = 9027155
	if ah == ai {
		goto ab
	}
	D = ah
	E = ai
	aj = 4
ac:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[26]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[26]))))
	if ak == al {
		goto ad
	}
	G = ak - al
m:
	if G == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = ba
	goto Y
ab:
	G = 0
	goto m
ae:
	G = 0
	goto m
ad:
	F = 1
	am = aj - F
	if am != 0 {
		D = D + F
		E = E + F
		aj = am
		goto ac
	}
	goto ae
Z:
	ao = c + 16
	ap = 9027046
	if ao == ap {
		goto af
	}
	H = ao
	I = ap
	aq = 5
ag:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[26]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[26]))))
	if ar == as {
		goto ah
	}
	K = ar - as
n:
	if K == 0 {
		goto d
	}
	goto aa
af:
	K = 0
	goto n
ai:
	K = 0
	goto n
ah:
	J = 1
	at = aq - J
	if at != 0 {
		H = H + J
		I = I + J
		aq = at
		goto ag
	}
	goto ai
C:
	P = 0
	goto i
aj:
	P = 0
	goto i
E:
	O = 1
	az = aw - O
	if az != 0 {
		L = L + O
		N = N + O
		aw = az
		goto D
	}
	goto aj
F:
	T = 0
	goto j
ak:
	T = 0
	goto j
H:
	S = 1
	aE = aB - S
	if aE != 0 {
		Q = Q + S
		R = R + S
		aB = aE
		goto G
	}
	goto ak
L:
	aG = 2
	goto M
N:
	Fn5475(m, b+16, aP)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto O
P:
	br = 65535
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(br)
	goto Q
R:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	p = bt
	aI = aH
	q = 65535
al:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if bu == 0 {
		r = q
		goto e
	}
	Fn5482(m, b+16, p, l1, l5)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if l5 == 0 {
		r = q
		goto e
	}
	aJ = 65535
	aK = q & aJ
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if aK == aJ {
		r = U
		goto e
	}
	if U&65535 == aK {
		r = U
		goto e
	}
	aL = 0
	Fn8924(m, aL, 2, 8454614, aL)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, bx)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	e = -1
	goto b
e:
	aM = aI - 1
	if aM != 0 {
		p = p + (bs<<1&8 ^ 24)
		aI = aM
		q = r
		goto al
	}
	goto S
T:
	Fn5441(m, b+16, 9022587, 5)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, bC)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	goto U
V:
	aN = -559038242
	goto W
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, c, aq, ar, as, at, e, au, H, av, I, aw, ax, h, n int32
	var J, o, ay, p, az, aA, K, aB, L, N, O, P, aC, i, q, Q int32
	var r, aD, s, aE, aF, R, aG, t, S, T, U, V, u, aH, v, W int32
	var w, aI, x, aJ, aK, X, aL, Y, y, Z, aM, j, aN, aO, aP, aa int32
	var aQ, aR, aS, aT, z, aU, aV, aW, aX, ab, d, aY, A, ac, k, l int32
	var ad, aZ, a0, B, a1, a2, ae, a3, a4, a5, af, a6, ag, a7, f, a8 int32
	var a9, ah, ba, C, bb, bc, D, bd, E, be, bf, bg, g, ai, bh, aj int32
	var F, G, bi, bj, bk, ak, bl, al, am, bm, an, bn, ao, bo int32
	_, _, _, _, _, _ = aw, az, aE, aJ, be, bj
	ap = m.G0
	b = ap - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l1|l2 == 0 {
		goto b
	}
	c = Fn9459(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = as
	at = int32(*(*uint16)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(at)
	e = Fn2297(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	aw = Fn11736(m, b+8, 256, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if l1 != 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = aH
	W = u
j:
	w = v + 65
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(w) < uint32(aI) {
		Y = v
		y = W
		Z = w
		goto k
	}
	x = w
l:
	aJ = Fn11736(m, b+8, x, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = aL
	y = X
	Z = x
k:
	base.MemoryCopy(m, Y+y+16, int32(25548812), int32(65))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Z
	aM = *(*int32)(unsafe.Add(a, uint32(e)+40))
	j = Fn9485(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.T0[aO].(func(*base.Module, int32, int32))(m, j, 0)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	m.T0[aR].(func(*base.Module, int32, int32, int32))(m, j, aa+16, aQ)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)+32))
	z = Fn9485(m, aT)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.T0[aV].(func(*base.Module, int32, int32))(m, z, j)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn9438(m, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d = Fn9488(m, ab, 2, 24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab << 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	A = d + 16
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if ac != 0 {
		goto m
	}
n:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(A+a3<<1))) = uint8(a4)
	Fn9438(m, z)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af&64 != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = a6 - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	if ag != 0 {
		goto c
	}
	if af&128 != 0 {
		goto o
	}
	Fn9438(m, c)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a8&64 != 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto d
	}
	Fn9438(m, f)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto p
	}
	E = 1
q:
	be = Fn11736(m, l0, E, 0)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = E
	ai = bg
r:
	bh = 58
	*(*uint8)(unsafe.Add(a, uint32(g+ai+15))) = uint8(bh)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = g
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = F + g
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(bi) <= uint32(G) {
		goto s
	}
	al = g
	am = aj
t:
	if F != 0 {
		goto u
	}
v:
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = G
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if an&64 != 0 {
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = bn - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto b
	}
	if an&128 != 0 {
		goto w
	}
	Fn9438(m, d)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
p:
	bc = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bc + 1
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(D) < uint32(bd) {
		g = D
		ai = C
		goto r
	}
	E = D
	goto q
x:
	Fn9438(m, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H&64 != 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	I = av - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto b
	}
	if H&128 == 0 {
		goto x
	}
	Fn27978(m, c)
	a = m.M
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto y
	}
	p = h
z:
	az = Fn11736(m, b+8, p, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = p
	N = K
	O = aB
A:
	if h != 0 {
		goto B
	}
C:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = L
	goto g
y:
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = J + h
	ay = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(o) < uint32(ay) {
		L = o
		N = n
		O = J
		goto A
	}
	p = o
	goto z
B:
	P = 16
	base.MemoryCopy(m, N+O+P, l1+P, h)
	goto C
h:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto D
	}
	s = i
E:
	aE = Fn11736(m, b+8, s, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = s
	S = R
	T = aG
F:
	if i != 0 {
		goto G
	}
H:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = t
	v = t
	W = V
	goto j
D:
	Q = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = Q + i
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) < uint32(aD) {
		t = r
		S = q
		T = Q
		goto F
	}
	s = r
	goto E
G:
	U = 16
	base.MemoryCopy(m, S+T+U, l2+U, i)
	goto H
i:
	x = 65
	goto l
m:
	k = A
	l = z
	ad = ac
I:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>4))+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(a0)
	B = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1&15)+uint32(_consts[29]))))
	*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(a2)
	ae = ad - B
	if ae != 0 {
		k = k + 2
		l = l + B
		ad = ae
		goto I
	}
	goto n
o:
	Fn27978(m, c)
	a = m.M
	goto c
s:
	bj = Fn11736(m, l0, G, 0)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = bl
	am = ak
	goto t
u:
	base.MemoryCopy(m, al+am+16, A, F)
	goto v
w:
	Fn27978(m, d)
	a = m.M
	goto b
}
func Fn6517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, p, d, am, g, q, an, r, n, s, h, ao, c, ap, aq, t int32
	var u, i, ar, as, at, au, av, aw int32
	var v, w, o, x, j, y, e, z, A, f, B, k, C, D, E, l int64
	_ = at
	F = m.G0
	b = F - 96
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+56))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 84
	H = Fn9560(m, G, 8710249, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L <= 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q <= 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if U <= 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto j
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa != 32 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if uint32(ae) <= 524287 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if uint32(ai) <= 16777215 {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = Fn9485(m, p&-8+24)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w = int64(*(*int32)(unsafe.Add(a, uint32(b)+76)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	o = int64(*(*int32)(unsafe.Add(a, uint32(b)+84)))
	n = base.I32_wrap_i64(o)
	if n != 0 {
		goto o
	}
p:
	if 4294967296 <= uint64(o|v) {
		goto q
	}
	if 16 <= uint64(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	i = -1
c:
	if i != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aw = 0
	*(*uint8)(unsafe.Add(a, uint32(g+av))) = uint8(aw)
b:
	m.G0 = b + 96
	return
a:
	return
f:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	Fn9533(m, 1, 9211844, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
h:
	Fn9533(m, 4, 9211844, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
i:
	Fn9533(m, 5, 9211844, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	Fn11863(m, 2, 8876846, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	Fn9533(m, 3, 8748094, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 524288
	Fn9533(m, 4, 8955406, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16777216
	Fn9533(m, 5, 8955406, b+16)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
o:
	base.MemoryFill(m, g, int32(0), n)
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[25])) = 22
	i = -1
	goto c
r:
	x = 32768
	if uint64(w) <= uint64(x) {
		goto t
	}
	j = w
u:
	if uint64(base.I64_extend_i32_u(int32(uint32(r)>>5))) <= uint64(j) {
		goto v
	}
	A = int64(uint64(j) >> 6)
	f = 2
w:
	if int64(uint64(A)>>(uint(f-1)%64)) == 0 {
		goto x
	}
	s = 1
	if int64(uint64(A)>>(uint(f)%64)) == 0 {
		l = f
		h = s
		goto d
	}
	B = f + 2
	if B != 64 {
		f = B
		goto w
	}
	l = 63
	h = s
d:
	if g == q {
		goto y
	}
	ao = m.G0
	c = ao - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	ap = Fn27501(m, c+4, q, base.I32_wrap_i64(v), an, 32, int64(1)<<(uint(l)%64), 8, h, g, n)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	t = c + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		goto z
	}
A:
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	m.G0 = c + 16
	i = ap
	goto c
x:
	l = f - 1
	h = 1
	goto d
e:
	C = 1073741823
	D = int64(uint64(int64(uint64(j)>>2)) >> (uint(k) % 64))
	if uint64(C) <= uint64(D) {
		goto B
	}
	E = D
C:
	l = k
	h = int32(uint32(base.I32_wrap_i64(E)) >> 3)
	goto d
D:
	k = e - 1
	goto e
t:
	j = x
	goto u
v:
	y = base.I64_extend_i32_u(int32(uint32(r) >> 11))
	e = 2
E:
	if int64(uint64(y)>>(uint(e-1)%64)) == 0 {
		goto D
	}
	if int64(uint64(y)>>(uint(e)%64)) == 0 {
		k = e
		goto e
	}
	z = e + 2
	if z != 64 {
		e = z
		goto E
	}
	k = 63
	goto e
B:
	E = C
	goto C
y:
	*(*int32)(unsafe.Add(a, _consts[25])) = 28
	i = -1
	goto c
z:
	Fn27978(m, u)
	a = m.M
	goto A
s:
	Fn9438(m, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	at = Fn9980(m, as, 8590594, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var at, b, au, av, aw, K, t, u, ax, L, N, v, ay, az, O, h int32
	var aA, P, Q, R, aB, w, x, y, aC, aD, S, T, aE, aF, aG, d int32
	var i, z, aH, aI, aJ, U, V, aK, j, A, c, aL, W, X, Y, p int32
	var aM, Z, g, aN, aO, aa, aP, ab, k, e, B, l, aQ, q, aR, ac int32
	var aS, aT, aU, aV, ad, C, aW, ae, aX, f, af, aY, aZ, a0, a1, a2 int32
	var a3, n, a4, a5, ag, a6, ah, a7, a8, a9, ba, bb, ai, aj, bc, bd int32
	var D, E, be, ak, F, al, r, s, bf, am, bg, bh, an, G, ao, H int32
	var I, J, bi, ap, bj, aq, bk, ar, bl, as, bm int32
	var o int64
	_, _ = aU, bc
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	av = Fn9560(m, au, 9289552, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if K != 0 {
		u = K
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if t != 0 {
		u = t
		goto f
	}
	L = 9
	N = 8629357
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if ay == 92 {
		goto l
	}
	aF = Fn11703(m, v, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = aF
m:
	i = N
	z = L
n:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aH == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	if aI != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = 44
	V = Fn27947(m, i, U)
	a = m.M
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aK == U {
		goto o
	}
	j = 0
p:
	if j != 0 {
		goto q
	}
	A = z
r:
	c = Fn11778(m, d+16, aJ, i, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	W = c + 16
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = Fn27941(m, W, 92, X)
	a = m.M
	if Y != 0 {
		goto s
	}
t:
	g = b + 40
	o = 0
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(g))) = o
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aN&64 == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	aa = 0
	aP = m.G0
	ab = 16
	k = aP - ab
	m.G0 = k
	e = b + 40
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	l = Fn9264(m, B+ab, 8990680, 65665, k+12, aa)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if l == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	q = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	aR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7097
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 7098
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 7099
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ac)
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+64)))
	aT = aS | 16
	*(*uint16)(unsafe.Add(a, uint32(l)+64)) = uint16(aT)
	aU = Fn9238(m, l, ac, q, q)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ad = aa
x:
	m.G0 = k + 16
	if ad != 0 {
		J = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C != 0 {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ae&64 == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	f = c
	af = ae
B:
	if af&64 == 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aZ = Fn11283(m, 25636236, f, b+80)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto E
	}
	n = 0
F:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if a4&64 != 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	ag = a5 - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto h
	}
	Fn9438(m, f)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
h:
	ah = 0
	if n == ah {
		J = ah
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[32]))
	Fn10120(m, n, b+24)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = a7
	Fn11612(m, n)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn9438(m, n)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn11796(m, b+24)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj == 0 {
		goto G
	}
	D = aj
H:
	E = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	be = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(E+(be|D)<<2)))
	if ak == -1 {
		goto I
	}
	F = ak + E
	al = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if al == d {
		H = F
		goto i
	}
	r = F
	s = al
J:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if bf != D {
		goto d
	}
	if s == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if am != bg {
		goto d
	}
	bh = Fn27942(m, s+16, d+16, am)
	a = m.M
	if bh == 0 {
		H = r
		goto i
	}
d:
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if an == -1 {
		goto K
	}
	G = an + E
	ao = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if ao != d {
		r = G
		s = ao
		goto J
	}
	H = G
i:
	I = H
j:
	J = base.B2i32(I != 0)
g:
	Fn11761(m, b+40)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = bj - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto e
	}
	if ap&128 != 0 {
		goto L
	}
	Fn9438(m, c)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
e:
	if J != 0 {
		goto c
	}
	if j != 0 {
		i = j + 1
		z = z + (A ^ -1)
		goto n
	}
c:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar&64 != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	as = bl - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto b
	}
	if ar&128 != 0 {
		goto M
	}
	Fn9438(m, d)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
f:
	ax = *(*int32)(unsafe.Add(a, uint32(u)+12))
	L = ax
	N = u + 16
	goto k
l:
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	O = az - 1
	h = Fn9485(m, O&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	P = h + 16
	Q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	R = Q + 17
	aB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	w = aB - 1
	if w != 0 {
		goto N
	}
O:
	aE = 0
	*(*uint8)(unsafe.Add(a, uint32(P+w))) = uint8(aE)
	d = h
	goto m
N:
	x = R
	y = P
P:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+uint32(_consts[26]))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aD)
	S = 1
	T = x + S
	if uint32(T) < uint32(R+w) {
		x = T
		y = y + S
		goto P
	}
	goto O
o:
	j = V
	goto p
q:
	A = j - i
	goto r
s:
	p = Y
Q:
	aM = 47
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aM)
	Z = Fn27941(m, p, 92, W+X-p)
	a = m.M
	if Z != 0 {
		p = Z
		goto Q
	}
	goto t
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
	goto v
w:
	ad = -1
	goto x
y:
	aW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = C
	af = aW
	goto B
z:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
	goto A
C:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aY + 1
	goto D
E:
	a1 = *(*int32)(unsafe.Add(a, _consts[34]))
	a2 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b+40, 8)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	n = a2
	goto F
G:
	bc = Fn11765(m, d)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = bd
	goto H
I:
	I = 0
	goto j
K:
	I = 0
	goto j
L:
	Fn27978(m, c)
	a = m.M
	goto e
M:
	Fn27978(m, d)
	a = m.M
	goto b
}
func Fn6987(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, e, P, Q, c, R, p, S, k, q, f, l, T, r, U, g int32
	var V, W, X, Y, h, Z, aa, ab, ac, b, ad, s, ae, af, t, n int32
	var ag, ah, u, ai, aj, ak, v, al, am, w, an, ao, ap, aq, ar, x int32
	var as, at, au, av, y, aw, z, A, ax, ay, o, az, aA, i, aB, aC int32
	var aD, aE, d, aF, aG, j, aH, B, aI, C, aJ, aK, aL, D, aM, aN int32
	var E, aO, aP, F, aQ, aR, G, H, aS, I, aT, aU, J, aV, K, aW int32
	var L, aX, aY, N, aZ int32
	O = m.G0
	e = O - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if R == -1 {
		goto j
	}
	k = c - 80
	q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if q == 0 {
		goto k
	}
	f = c - 88
	l = c - 40
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if T&1 != 0 {
		goto l
	}
	switch q - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	ab = Fn11646(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = ab
c:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad != 0 {
		goto b
	}
	s = c - 24
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	switch ae {
	case 0, 5:
		goto o
	case 1, 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	default:
	}
d:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aV&2 != 0 {
		goto s
	}
t:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aX&64 != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	N = aY - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
b:
	m.G0 = e + 32
	return
i:
	Fn9523(m)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto b
	}
a:
	return
j:
	p = 0
	Fn11869(m, p, 8922423, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	r = c - 72
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+-64))))
	if U == 6 {
		goto u
	}
	X = Fn11646(m, r)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	b = X
	goto c
u:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 != 0 {
		b = g
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	b = g
	goto c
m:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		b = h
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	b = h
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn9654(m, ax, ay, 8469220, 11, 1, e+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aA == 6 {
		goto v
	}
	aD = Fn11641(m, o)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	d = aD
g:
	aF = *(*int32)(unsafe.Add(a, uint32(c-32)))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = Fn654(m, aF, b, b+16, aG, d, -1, e+28)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if j == 0 {
		goto w
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aN&1 != 0 {
		goto x
	}
	Fn11796(m, f)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	aR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aR&64 != 0 {
		goto y
	}
	G = 262
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H&64 != 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	I = aS - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto e
	}
	if H&128 != 0 {
		goto B
	}
	Fn9438(m, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
e:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aU != 0 {
		goto C
	}
	J = 2
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	goto d
q:
	Fn11796(m, f)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	at = *(*int32)(unsafe.Add(a, uint32(c-32)))
	au = *(*int32)(unsafe.Add(a, uint32(c-36)))
	Fn666(m, at, b, f, -1, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	y = 2
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(aw)+24))
	if uint32(z) < uint32(y) {
		goto E
	}
	A = 3
F:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	goto d
p:
	Fn11796(m, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	an = *(*int32)(unsafe.Add(a, uint32(c-32)))
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = *(*int32)(unsafe.Add(a, uint32(c-36)))
	Fn646(m, an, b, e+8, f, base.B2i32(ao == 2), ap, w)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < ar {
		goto G
	}
	x = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto d
o:
	af = *(*int32)(unsafe.Add(a, uint32(c-32)))
	t = *(*int32)(unsafe.Add(a, uint32(af)))
	n = Fn644(m, 0, t)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if n == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 0
	ai = *(*int32)(unsafe.Add(a, _consts[35]))
	aj = Fn624(m, t, b+16, ah, u, u, n, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		goto J
	}
	v = 2
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	Fn645(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
J:
	v = 3
	goto K
G:
	x = 3
	goto H
E:
	A = y
	goto F
v:
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aB&64 != 0 {
		d = i
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aC + 1
	d = i
	goto g
w:
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aI - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto f
	}
	if B&128 != 0 {
		goto L
	}
	Fn9438(m, d)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
f:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aK&64 != 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	D = aL - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
L:
	Fn27978(m, d)
	a = m.M
	goto f
x:
	E = c - 72
	Fn11796(m, E)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aP&64 != 0 {
		goto M
	}
	F = 262
N:
	*(*int32)(unsafe.Add(a, uint32(c+-64))) = F
	goto A
M:
	F = 6
	goto N
y:
	G = 6
	goto z
B:
	Fn27978(m, d)
	a = m.M
	goto e
C:
	J = 3
	goto D
s:
	K = 3
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aW == K {
		goto O
	}
	L = K
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto t
O:
	L = 2
	goto P
}
func Fn7673(m *base.Module, l0 float64, l1 int32, l2 int32) float64 {
	e := m.M
	var k, f, n, h, o, i, T, U, p, V int32
	var l, q int64
	var W, X, b, r, s, t, u, v, j, w, a, d, x, y, z, A float64
	var B, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, c float64
	var R, S, g float64
	_ = T
	k = m.G0
	f = k + -64
	m.G0 = f
	l = base.I64_reinterpret_f64(l0) & 9223372036854775807
	q = 9218868437227405312
	if base.B2i32(l == 0)|base.B2i32(l == q)|base.B2i32(uint64(q) < uint64(l)) != 0 {
		g = l0
		goto b
	}
	if base.B2i32(l1 == 0)&base.F64_eq(l0, base.F64_trunc(l0)) != 0 {
		g = l0
		goto b
	}
	n = -2147483647
	if l1 <= n {
		goto d
	}
	h = l1
e:
	o = h >> 31
	i = h ^ o - o
	if 23 <= uint32(i) {
		goto f
	}
	X = *(*float64)(unsafe.Add(e, uint32(i<<3)+uint32(_consts[36])))
	b = X
g:
	if base.F64_ge(l0, float64(0)) != 0 {
		goto h
	}
	if 0 < l1 {
		goto i
	}
	t = base.F64_div(l0, b)
j:
	u = base.F64_ceil(t)
	v = u
	j = base.F64_add(u, float64(-1))
k:
	if 0 < l1 {
		goto l
	}
	w = base.F64_mul(b, j)
m:
	if base.F64_eq(w, l0) != 0 {
		goto n
	}
	a = v
o:
	if base.F64_ge(base.F64_abs(a), float64(1e+16)) != 0 {
		g = l0
		goto b
	}
	d = base.F64_abs(l0)
	switch l2 - 2 {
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
		c = a
		goto a
	case 6:
		goto u
	default:
	}
	x = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto v
	}
	y = base.F64_mul(b, x)
w:
	if base.F64_ge(d, base.F64_abs(y)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
a:
	if uint32(i) <= 22 {
		goto x
	}
	*(*float64)(unsafe.Add(e, uint32(f))) = c
	*(*int32)(unsafe.Add(e, uint32(f)+8)) = 0 - h
	T = Fn9111(m, k+-48, 39, 8949559, f)
	e = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	p = 0
	*(*uint8)(unsafe.Add(e, uint32(f)+55)) = uint8(p)
	R = Fn11780(m, k+-48, p)
	e = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if uint64(base.I64_reinterpret_f64(R)<<1) < 18437736874454810624 {
		goto y
	}
	S = l0
z:
	g = S
b:
	m.G0 = f - -64
	return g
d:
	h = n
	goto e
f:
	W = Fn27848(m, float64(10), base.F64_convert_i32_u(i))
	e = m.M
	b = W
	goto g
h:
	if 0 < l1 {
		goto A
	}
	r = base.F64_div(l0, b)
B:
	s = base.F64_floor(r)
	v = s
	j = base.F64_add(s, float64(1))
	goto k
A:
	r = base.F64_mul(l0, b)
	goto B
i:
	t = base.F64_mul(l0, b)
	goto j
l:
	w = base.F64_div(j, b)
	goto m
n:
	a = j
	goto o
r:
	N = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto C
	}
	O = base.F64_mul(b, N)
D:
	P = base.F64_abs(O)
	if base.F64_lt(P, d) != 0 {
		goto E
	}
	if base.F64_ne(d, P) != 0 {
		c = a
		goto a
	}
	Q = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_ne(base.F64_sub(a, base.F64_add(Q, Q)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
q:
	I = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto F
	}
	J = base.F64_mul(b, I)
G:
	K = base.F64_abs(J)
	if base.F64_lt(K, d) != 0 {
		goto H
	}
	if base.F64_ne(d, K) != 0 {
		c = a
		goto a
	}
	L = base.F64_trunc(base.F64_mul(a, float64(0.5)))
	if base.F64_eq(base.F64_sub(a, base.F64_add(L, L)), float64(0)) != 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
u:
	if 0 < l1 {
		goto I
	}
	H = base.F64_mul(b, a)
J:
	if base.F64_gt(d, base.F64_abs(H)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
t:
	if 0 < l1 {
		goto K
	}
	E = base.F64_mul(b, a)
L:
	if base.F64_gt(d, base.F64_abs(E)) != 0 {
		goto M
	}
	F = a
N:
	if base.F64_lt(l0, float64(0)) != 0 {
		goto O
	}
	G = a
P:
	c = G
	goto a
s:
	if 0 < l1 {
		goto Q
	}
	B = base.F64_mul(b, a)
R:
	if base.F64_gt(d, base.F64_abs(B)) != 0 {
		goto S
	}
	C = a
T:
	if base.F64_gt(l0, float64(0)) != 0 {
		goto U
	}
	D = a
V:
	c = D
	goto a
p:
	z = base.F64_add(a, base.F64_copysign(float64(0.5), a))
	if 0 < l1 {
		goto W
	}
	A = base.F64_mul(b, z)
X:
	if base.F64_gt(d, base.F64_abs(A)) == 0 {
		c = a
		goto a
	}
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
v:
	y = base.F64_div(x, b)
	goto w
W:
	A = base.F64_div(z, b)
	goto X
Q:
	B = base.F64_div(a, b)
	goto R
S:
	C = base.F64_add(a, float64(1))
	goto T
U:
	D = C
	goto V
K:
	E = base.F64_div(a, b)
	goto L
M:
	F = base.F64_add(a, float64(-1))
	goto N
O:
	G = F
	goto P
I:
	H = base.F64_div(a, b)
	goto J
F:
	J = base.F64_div(I, b)
	goto G
H:
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
C:
	O = base.F64_div(N, b)
	goto D
E:
	c = base.F64_add(a, base.F64_copysign(float64(1), a))
	goto a
x:
	if !(0 < l1) {
		g = base.F64_mul(b, c)
		goto b
	}
	g = base.F64_div(c, b)
	goto b
c:
	return float64(0)
y:
	S = R
	goto z
}
func Fn8010(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, K, ay, L, az, w, aA, aB, N, O, aC, P, Q, R, S, aD int32
	var x, y, r, T, b, aE, d, j, s, e, z, U, t, aF, u, c int32
	var V, k, i, aG, W, X, aH, Y, Z, aI, aa, ab, aJ, ac, ad, aK int32
	var ae, af, A, aL, ag, ah, B, C, f, ai, aM, l, D, E, aj, aN int32
	var g, h, ak, F, G, aO, al, am, aP, an, aQ, ao, ap, aR, aS, aT int32
	var aq, ar, aU, as, at, H, v, au, aV, n, aW, aX, o, aY, aZ, p int32
	var a0, a1, q, a2, av, a3, a4, I, a5, aw int32
	var ax float64
	J = 0
	K = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ay != K {
		goto g
	}
	w = l0 + 48
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aA == 6 {
		goto h
	}
	N = 1
	O = Fn9542(m, w, N)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if O != 0 {
		x = O
		goto b
	}
	P = 9
	Q = N
	R = w
	S = 4
i:
	Fn9525(m, P, Q, 0, S, R)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return
b:
	y = x + 16
	r = *(*int32)(unsafe.Add(a, uint32(x)+12))
	T = int32(uint32(r) >> 1)
	b = Fn9488(m, T, 3, 64)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T*3 + 46
	d = y + r
	j = b + 16
	if 4 <= uint32(r) {
		goto j
	}
	if r == 0 {
		n = j
		goto c
	}
	D = j
	E = y
k:
	aj = d - E
	aN = aj&63 + 32
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aN)
	g = D + 1
	h = E
	ak = 0
	F = aj
l:
	G = 96
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	al = int32(uint32(aO) >> 2)
	if al != 0 {
		goto m
	}
	am = G
n:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(am)
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	an = 4
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ao = aP<<(uint(an)%32)&48 | int32(uint32(aQ)>>(uint(an)%32))
	if ao != 0 {
		goto o
	}
	ap = 96
p:
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ap)
	if F <= 1 {
		goto q
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	aq = aS<<2&60 | int32(uint32(aT)>>6)
	if aq != 0 {
		goto r
	}
	ar = 96
s:
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(ar)
	if F == 2 {
		H = G
		goto d
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	as = aU & 63
	if as != 0 {
		goto t
	}
	at = 96
u:
	H = at
d:
	*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(H)
	v = g + 4
	au = ak
v:
	if 44 < uint32(au) {
		n = v
		goto c
	}
	aV = 10
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aV)
	n = v + 1
c:
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(aW)
	aX = 2656
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aX)
	o = n + 2 - j
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aY&64 != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aZ != 1 {
		goto e
	}
	p = Fn9490(m, b, 1, o, 24)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a1 & -513
	I = p
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if a5&64 != 0 {
		goto x
	}
	aw = 262
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aw
	return
g:
	L = 1
	Fn9524(m, L, L)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		P = K
		Q = J
		R = J
		S = 0
		goto i
	}
a:
	return
h:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	x = aB
	goto b
j:
	s = j
	e = y
	z = 45
z:
	U = e + z
	if uint32(U) <= uint32(d) {
		u = U
		c = z
		goto f
	}
	t = d - e
	aF = base.I32_rem_u_s(t, int32(3))
	if aF == 0 {
		goto A
	}
	ax = float64(3)
	u = e + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_floor(base.F64_div(base.F64_convert_i32_u(t), ax)), ax))
	c = t
f:
	if c != 0 {
		goto B
	}
	V = 96
C:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(V)
	if uint32(e) < uint32(u) {
		goto D
	}
	C = s
	f = e
E:
	ai = C + 1
	if c != 45 {
		goto F
	}
	aM = 10
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(aM)
	l = C + 2
G:
	if uint32(f+3) < uint32(d) {
		s = l
		e = f
		z = c
		goto z
	}
	if uint32(d) <= uint32(f) {
		v = l
		au = c
		goto v
	}
	if c == 45 {
		D = l
		E = f
		goto k
	}
	g = l
	h = f
	ak = c
	F = d - f
	goto l
A:
	u = d
	c = t
	goto f
B:
	V = c&63 + 32
	goto C
D:
	k = s
	i = e
H:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	W = int32(uint32(aG) >> 2)
	if W != 0 {
		goto I
	}
	X = 96
J:
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(X)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Y = 4
	Z = i + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = aH<<(uint(Y)%32)&48 | int32(uint32(aI)>>(uint(Y)%32))
	if aa != 0 {
		goto K
	}
	ab = 96
L:
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(ab)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ac = 2
	ad = i + ac
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = aJ<<(uint(ac)%32)&60 | int32(uint32(aK)>>6)
	if ae != 0 {
		goto M
	}
	af = 96
N:
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(af)
	A = k + 4
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ag = aL & 63
	if ag != 0 {
		goto O
	}
	ah = 96
P:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(ah)
	B = i + 3
	if uint32(B) < uint32(u) {
		k = A
		i = B
		goto H
	}
	C = A
	f = B
	goto E
I:
	X = W + 32
	goto J
K:
	ab = aa + 32
	goto L
M:
	af = ae + 32
	goto N
O:
	ah = ag + 32
	goto P
F:
	l = ai
	goto G
m:
	am = al + 32
	goto n
o:
	ap = ao + 32
	goto p
q:
	aR = 96
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aR)
	H = G
	goto d
r:
	ar = aq + 32
	goto s
t:
	at = as + 32
	goto u
e:
	q = Fn9485(m, o&-8+24)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 94489280513
	av = o + 1
	if av != 0 {
		goto Q
	}
R:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a3&64 == 0 {
		goto S
	}
T:
	I = q
	goto w
Q:
	base.MemoryCopy(m, q+16, j, av)
	goto R
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 - 1
	goto T
x:
	aw = 6
	goto y
}
func Fn8139(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, ad, k, ae, f, z, e, af, l, ag, A, ah, q, r, B, C int32
	var D, n, E, o, F, ai, G, H, aj, ak, al, g, c, I, am, an int32
	var s, J, ao, ap, K, L, aq, ar, t, N, as, at, O, P, au, av int32
	var u, Q, aw, ax, R, S, ay, az, T, aA, aB, v, U, aC, h, b int32
	var aD, V, w, W, aE, i, X, aF, aG, aH, j, aI, aJ, aK, aL, aM int32
	var d, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, Y int32
	var Z, aa, a1, a2, a3, a4, a5, a6, a7, a8, a9, ab, x, ba, bb, bc int32
	var bd, be, p, bf, bg, bh, ac int32
	_, _, _, _, _, _ = aG, aL, a5, a8, ba, bg
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(y) {
		goto i
	}
	if y == 0 {
		goto j
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 8 {
		goto k
	}
	G = z
l:
	if G&255 == 1 {
		g = 0
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[37]))
	if H == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)+4))
	Fn9525(m, 4, 1, ak+16, 0, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return
i:
	Fn9524(m, 0, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	k = 0
	Fn9525(m, 1, k, k, k, k)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		return
	}
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = c + 32
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if am == 10 {
		goto n
	}
	s = I
o:
	J = c + 48
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if ao == 10 {
		goto p
	}
	K = J
q:
	L = c - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aq == 10 {
		goto r
	}
	t = L
s:
	N = c + 80
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if as == 10 {
		goto t
	}
	O = N
u:
	P = c + 96
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+104)))
	if au == 10 {
		goto v
	}
	u = P
w:
	Q = c + 112
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if aw == 10 {
		goto x
	}
	R = Q
y:
	S = c + 128
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+136)))
	if ay == 10 {
		goto z
	}
	T = S
A:
	if g != 0 {
		goto B
	}
	v = 0
C:
	U = 0
	aC = m.G0
	h = aC - 96
	m.G0 = h
	b = Fn9493(m, 1, 176)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+172)) = uint8(V)
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if W == V {
		d = U
		goto d
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	if aE != 1 {
		j = U
		goto e
	}
	i = w + 16
D:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch X - 47 {
	case 0:
		j = i
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		goto E
	case 11:
		goto F
	default:
	}
	if X == 0 {
		j = i
		goto e
	}
E:
	i = i + 1
	goto D
j:
	g = 0
	goto c
k:
	e = *(*int32)(unsafe.Add(a, _consts[37]))
	if e == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if e == l {
		goto H
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if ag&1 != 0 {
		goto I
	}
	D = l
J:
	n = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(n == e)
	if n == e {
		o = E
		goto f
	}
	if n != 0 {
		D = n
		goto J
	}
	o = E
f:
	F = o
K:
	if F != 0 {
		goto L
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	G = ai
	goto l
G:
	g = f
	goto c
H:
	g = f
	goto c
I:
	A = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if A == 0 {
		goto M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+288))
	q = ah
	r = A - 1
N:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	C = base.B2i32(B == e)
	if B == e {
		o = C
		goto f
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto N
	}
	o = C
	goto f
M:
	F = 0
	goto K
L:
	g = f
	goto c
m:
	Fn9525(m, 9, 1, 0, 19, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
n:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	s = an + 8
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	K = ap + 8
	goto q
r:
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	t = ar + 8
	goto s
t:
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	O = at + 8
	goto u
v:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	u = av + 8
	goto w
x:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = ax + 8
	goto y
z:
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	T = az + 8
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA-4)))
	v = aB
	goto C
g:
	m.G0 = h + 96
	if p != 0 {
		goto O
	}
P:
	return
b:
	Fn8267(m, b, 23095016)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	p = 0
	goto g
d:
	aN = Fn8166(m, b, s, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == -1 {
		goto b
	}
	aP = Fn8167(m, b, t, d)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if aP == -1 {
		goto b
	}
	aR = Fn8165(m, b, K)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if aR == -1 {
		goto b
	}
	aT = Fn8168(m, b, O, d)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT == -1 {
		goto b
	}
	aV = Fn8169(m, b, u, d)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == -1 {
		goto b
	}
	aX = Fn8170(m, b, R, d)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if aX == -1 {
		goto b
	}
	aZ = Fn8171(m, b, T, d)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == -1 {
		goto b
	}
	if v == 0 {
		p = b
		goto g
	}
	Y = h + 12
	Z = 0
	base.MemoryFill(m, Y, Z, int32(84))
	aa = Fn8278(m, Y, b, v)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if aa != 0 {
		goto Q
	}
	ab = Z
R:
	x = ab
h:
	if x == -1 {
		goto b
	}
	ba = Fn8258(m, h+12, 23095016)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	Fn8267(m, b, 23095016)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	base.MemoryCopy(m, b, h+12, int32(84))
	p = b
	goto g
e:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if aI != 1 {
		d = j
		goto d
	}
	if W == 1 {
		d = j
		goto d
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(w)+16)))
	if aJ != 12079 {
		d = j
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, _consts[38]))
	aL = Fn9980(m, aK, 8438897, 0)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto b
F:
	aF = *(*int32)(unsafe.Add(a, _consts[38]))
	aG = Fn9980(m, aF, 8821891, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
Q:
	a2 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a2 != 0 {
		goto S
	}
	if aa == 5 {
		goto T
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[39]))
	a8 = Fn9980(m, a7, 9087726, 0)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ab = -1
	goto R
S:
	Fn9513(m)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	x = -1
	goto h
T:
	a4 = *(*int32)(unsafe.Add(a, _consts[38]))
	a5 = Fn9980(m, a4, 8784703, 0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	x = -1
	goto h
O:
	bf = *(*int32)(unsafe.Add(a, _consts[37]))
	bg = Fn9569(m, l1, bf)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(ac-4))) = p
	*(*int32)(unsafe.Add(a, uint32(ac-8))) = 23095040
	goto P
}
func Fn9296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, k, r, D, s, E, t, F, G, H, c, I, u, J, o int32
	var K, L, e, f, N, v, O, g, h, P, w, Q, i, R, S, d int32
	var T, U, V, W, X, Y, Z, aa, x, ab, y, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, j, al, am, z, an, l, ao, ap, p, aq, A, ar int32
	var as, at, au, B, av, n, aw, ax, ay, az, aA, aB, aC, aD, q int32
	var aE, aF int64
	C = m.G0
	b = C - 112
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, _consts[40]))
	if r == 0 {
		goto d
	}
	D = Fn27948(m, l1, r)
	a = m.M
	if D != 0 {
		goto d
	}
	s = 0
	Fn9217(m, l0, l5, l3, 38, 8903699, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = s
e:
	m.G0 = b + 112
	return q
d:
	*(*int32)(unsafe.Add(a, _consts[40])) = l1
	t = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	F = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if F != 0 {
		goto b
	}
	if l3&128 == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if G&1 != 0 {
		goto b
	}
	H = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(H)
b:
	c = Fn9459(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	u = *(*int32)(unsafe.Add(a, uint32(k)+16))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	o = c + 8
	Fn9297(m, k, l5, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if L != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(t)
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
k:
	Fn11796(m, o)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	Fn11497(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		q = 0
		goto e
	}
a:
	return 0
i:
	e = Fn27955(m, l1)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	v = f + 16
	if e != 0 {
		goto l
	}
m:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	g = Fn27955(m, l2)
	a = m.M
	h = Fn9485(m, g&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	w = h + 16
	if g != 0 {
		goto n
	}
o:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(g+w))) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	i = Fn9460(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	S = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = S
	aE = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	d = Fn9460(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(U)
	aF = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aF
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(d)+23)) = V
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	X = Fn10034(m, W, d, b+96, 4, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if Z&64 != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	x = aa - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto f
	}
	Fn9438(m, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
f:
	y = b + 80
	Fn11796(m, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if X == -1 {
		goto p
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if ai == 0 {
		goto g
	}
	aj = Fn11659(m, b+96)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto q
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	B = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au + B
	Fn9217(m, l0, l5, l3, 78, 8924938, b+B)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	n = 0
h:
	Fn11796(m, b+96)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn11796(m, y)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(t)
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	if n != 0 {
		q = n
		goto e
	}
	goto k
l:
	base.MemoryCopy(m, v, l1, e)
	goto m
n:
	base.MemoryCopy(m, w, l2, g)
	goto o
g:
	Fn11796(m, y)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto j
p:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 16
	Fn9217(m, l0, l5, l3, 39, 8903951, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
q:
	j = Fn9228(m, 23126556, c, 0, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if am != 10 {
		goto c
	}
	if l4 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if an != 6 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ao&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = p
	if A&65280 == 0 {
		n = j
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	n = j
	goto h
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ap + 1
	goto s
}
func Fn10298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, f, V, p, y, z, W, k, n, A, B, C, D, b, q, E int32
	var X, Y, Z, g, aa, ab, F, ac, ad, G, ae, af, ag, H, ah, I int32
	var ai, aj, ak, J, al, am, an, ao, h, ap, aq, ar, as, at, K, au int32
	var av, L, aw, ax, c, i, ay, N, az, aA, aB, aC, r, aD, d, aE int32
	var o, aF, aG, s, aH, aI, aJ, aK, aL, O, aM, t, aN, e, u, aO int32
	var P, aP, l, aQ, v, aR, aS, w, Q, aT, j, aU, R, aV, aW, aX int32
	var aY, aZ, a0, x, a1, S, a2, T, a3, a4, a5 int32
	U = m.G0
	f = U - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + V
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
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aa + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = l0 + ab
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if ac != 0 {
		goto q
	}
	Fn10093(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	G = 25636024
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, g, G, ae, l1, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	H = ag - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto b
	}
	Fn11591(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = l0 + a0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+9)))
	if a1 == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)))
	T = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn11795(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return a5 + 56
k:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	k = z
	n = W
	goto l
c:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aY == 0 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aZ)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ay) < 2 {
		goto s
	}
	N = Fn11278(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aA&64 != 0 {
		r = N
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aB - 1
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	r = aC
g:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10291(m, r, l0+aD, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if aF == 0 {
		e = d
		goto h
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aG == 10 {
		goto t
	}
	t = d
u:
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aN
	e = t
h:
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if P&65280 == 0 {
		l = e
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
	l = e
i:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aQ == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + aS
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	if Q&65280 == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aT + 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	R = aU - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R == 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aW&-1008 != 0 {
		goto b
	}
	Fn11207(m, j)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	goto b
m:
	c = k
	goto d
n:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = B + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if D == 7 {
		c = C
		goto d
	}
	b = C
	q = D
	goto o
w:
	if uint32(q&255) <= 2 {
		goto x
	}
	Fn10286(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0+L)+8)))
	if aw != 0 {
		goto c
	}
	Fn10097(m, L, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
p:
	if E != 6 {
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, l0+X, Y, l1, l0)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		goto b
	}
a:
	return 0
q:
	G = F
	goto r
x:
	if n&255 != 10 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if ai == 0 {
		goto e
	}
	aj = Fn10094(m, I)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+J)+8)))
	if al == 0 {
		goto y
	}
z:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if an&6 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ao)+8)) = 0
	goto b
e:
	h = Fn11253(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if aq != 2 {
		c = b
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	K = at - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		c = b
		goto d
	}
	Fn11314(m, h)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto c
y:
	Fn10097(m, J, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto z
s:
	r = i
	goto g
t:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if aH != 0 {
		goto A
	}
	O = s + 8
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+17)))
	if aM == 0 {
		e = O
		goto h
	}
	t = O
	goto u
A:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = Fn10099(m, d, o, 1, int32(uint32(aJ)>>31), f+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	l = aK
	goto i
v:
	Fn11795(m, j)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, f, S, k, o, A, B, C, b, p, T, U, V, g, W, X int32
	var D, r, Y, Z, aa, s, ab, ac, E, ad, F, ae, af, ag, ah, ai int32
	var h, aj, ak, al, am, an, G, ao, ap, c, i, aq, H, ar, as, at int32
	var au, t, av, d, aw, I, J, ax, ay, l, az, aA, u, aB, aC, aD int32
	var aE, aF, K, aG, v, aH, e, aI, aJ, q, w, aK, L, aL, n, aM int32
	var x, aN, aO, y, N, aP, j, aQ, O, aR, aS, aT, aU, aV, aW, z int32
	var aX, P, aY, Q, aZ, a0, a1 int32
	R = m.G0
	f = R - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + S
	o = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if o == 7 {
		goto l
	}
	if o == 10 {
		goto m
	}
	b = k
	p = o
n:
	if p != 8 {
		goto o
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	r = l0 + D
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	switch Y {
	case 0:
		goto p
	default:
		s = r
	case 10:
		goto q
	}
f:
	Fn10285(m, g, l0+X, s, l1, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	E = ac - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto b
	}
	Fn11591(m, g)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l0 + aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if aX == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aY - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn11795(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
g:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = f + 16
	return a1 + 56
d:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aU == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aV)+8)) = 1
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(aq) < 2 {
		goto r
	}
	H = Fn11278(m, i)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if as&64 != 0 {
		t = H
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = at - 1
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	t = au
h:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = Fn10291(m, t, l0+av, l0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	J = l0 + I
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if ax == 0 {
		goto s
	}
	l = J
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if az == 0 {
		e = d
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if aA == 10 {
		goto u
	}
	v = d
v:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aH
	e = v
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aI == 10 {
		goto w
	}
	q = l
x:
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if L&65280 == 0 {
		n = e
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aL + 1
	n = e
j:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aM == 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + aO
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	if N&65280 == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aP + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 0 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	O = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O == 0 {
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aS&-1008 != 0 {
		goto b
	}
	Fn11207(m, j)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
l:
	c = k
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	B = A + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if C == 7 {
		c = B
		goto c
	}
	b = B
	p = C
	goto n
z:
	if uint32(p) <= 2 {
		goto A
	}
	Fn10286(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
o:
	if p != 6 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10284(m, b, l0+T, l0+U, l1, l0)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto b
	}
a:
	return 0
q:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aa + 8
	goto f
p:
	Fn10097(m, D, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	s = 25636024
	goto f
A:
	if o != 10 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if ae == 0 {
		goto e
	}
	af = Fn10094(m, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ah&6 == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ai)+8)) = 0
	goto b
e:
	h = Fn11253(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if ak != 2 {
		c = b
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	G = an - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		c = b
		goto c
	}
	Fn11314(m, h)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto d
r:
	t = i
	goto h
s:
	Fn10097(m, I, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = 25636024
	goto t
u:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if aB != 0 {
		goto B
	}
	K = u + 8
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if aG == 0 {
		e = K
		goto i
	}
	v = K
	goto v
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = Fn10099(m, d, l, 8, int32(uint32(aD)>>31), f+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	n = aE
	goto j
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	q = aJ + 8
	goto x
y:
	Fn11795(m, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var al, e, b, c, O, am, an, o, ao, p, ap, aq, h, ar, u, as int32
	var at, d, v, au, av, aw, ax, i, P, ay, Q, az, w, x, R, aA int32
	var S, y, T, q, r, aB, U, aC, aD, V, z, W, A, s, X, aE int32
	var aF, aG, Y, aH, aI, aJ, aK, aL, B, aM, aN, C, Z, aO, D, aP int32
	var aa, aQ, aR, E, ab, F, aS, aT, aU, f, aV, aW, G, aX, aY, aZ int32
	var a0, a1, ac, a2, H, a3, g, I, a4, ad, a5, l, a6, J, a7, a8 int32
	var K, ae, a9, j, ba, bb, bc, bd, be, bf, bg, bh, L, bi, n, af int32
	var ag, ah, bj, N, ai, bk, t, bl, aj, bm, k, bn, ak, bo, bp, bq int32
	var br int32
	var bs int64
	_, _ = aw, aJ
	al = m.G0
	e = al - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = am + an
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if O != ao {
		j = c
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 16 <= p {
		goto m
	}
	if p < 0 {
		goto n
	}
	if p&4 == 0 {
		j = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if aP&33554431 != 0 {
		goto o
	}
	aa = 0
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aa
	ab = aQ
q:
	F = c + ab
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if aS == 0 {
		j = c
		goto c
	}
	if E == 0 {
		f = F
		goto f
	}
	aT = Fn10315(m, E, F, b, e+12, 0, l0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	L = aT
r:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if bi == 0 {
		goto b
	}
	if L == 0 {
		goto b
	}
	n = L
s:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if af&65280 == 0 {
		t = n
		goto g
	}
	if af&255 == 10 {
		goto t
	}
	N = n
u:
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	bk = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bk + 1
	t = N
g:
	bs = *(*int64)(unsafe.Add(a, uint32(t)))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = l0 + bl
	bm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(aj))) = bs
b:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if k == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = bn - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	if ak == 0 {
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bp&-1008 != 0 {
		goto d
	}
	Fn11207(m, k)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
d:
	br = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = e + 16
	return br + 56
c:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	be = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+24))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, bb, b, bc+bd)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	L = bg
	goto r
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aV == 0 {
		g = f
		goto h
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aW == 10 {
		goto w
	}
	H = f
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a3
	g = H
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if ad&65280 == 0 {
		l = g
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a5 + 1
	l = g
i:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if a6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	K = l0 + a8
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	if ae&65280 == 0 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a9 + 1
	goto b
m:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	E = ap
	ab = p
	goto q
y:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aR == 0 {
		goto b
	}
	n = 25636024
	goto s
n:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 1073741824 <= uint32(ar) {
		goto z
	}
	d = c
	v = O
A:
	au = *(*int32)(unsafe.Add(a, uint32(v)+204))
	if au != 0 {
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if av&128 == 0 {
		goto j
	}
	aw = Fn11534(m, d)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if i != 0 {
		goto B
	}
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(X)+204))
	if aE != 0 {
		j = d
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(X)+17)))
	if aF&128 == 0 {
		j = d
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aG != 0 {
		goto D
	}
E:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aJ = Fn11284(m, aI, h, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aL == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + aN
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if Z&65280 == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aO + 1
	goto b
z:
	u = Fn11492(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if u == 0 {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = u
	v = at
	goto A
a:
	return 0
B:
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(P) {
		goto F
	}
	w = i
G:
	x = *(*int32)(unsafe.Add(a, uint32(w)+16))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	S = *(*int32)(unsafe.Add(a, uint32(x+(R|aA)<<2)))
	if S == -1 {
		goto H
	}
	y = S + x
	T = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if T == h {
		A = y
		goto k
	}
	q = y
	r = T
I:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aB != R {
		goto e
	}
	if r == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if U != aC {
		goto e
	}
	aD = Fn27942(m, r+16, h+16, U)
	a = m.M
	if aD == 0 {
		A = q
		goto k
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if V == -1 {
		goto J
	}
	z = V + x
	W = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if W != h {
		q = z
		r = W
		goto I
	}
	A = z
k:
	s = A
l:
	if s != 0 {
		f = s
		goto f
	}
	goto C
F:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ay&64 == 0 {
		goto K
	}
L:
	Q = Fn11278(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	w = Q
	goto G
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = P - 1
	goto L
H:
	s = 0
	goto l
J:
	s = 0
	goto l
D:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
	goto E
o:
	aa = D
	goto p
w:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if aX != 0 {
		goto M
	}
	ac = G + 8
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+17)))
	if a2 == 0 {
		g = ac
		goto h
	}
	H = ac
	goto x
M:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	a0 = Fn10099(m, f, b, 1, int32(uint32(aZ)>>31), e+12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	l = a0
	goto i
t:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = ag + 8
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+17)))
	if bj == 0 {
		t = ah
		goto g
	}
	N = ah
	goto u
v:
	Fn11795(m, k)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, v, l, Y, Z, n, aa, j, ab, w, x, ac, o, b, ad, y int32
	var c, ae, d, af, k, ag, i, p, ah, ai, q, aj, ak, al, e, r int32
	var am, z, an, ao, ap, s, aq, A, ar, B, as, at, C, au, f, av int32
	var D, aw, E, ax, F, ay, G, H, az, I, aA, aB, g, aC, J, aD int32
	var K, aE, L, aF, N, O, aG, aH, aI, aJ, t, aK, P, aL, Q, aM int32
	var aN, aO, h, aP, R, aQ, S, aR, T, aS, U, V, aT, u, aU, W int32
	var aV, aW int32
	var aX int64
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if l&1 != 0 {
		goto i
	}
	n = l
j:
	if n != 0 {
		o = n
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)+76))
	j = Fn11278(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)+72))
	if x&1 != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w)+72)) = j
	o = j
h:
	b = l0 + X
	ad = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = ad + y&-8
	if y&1 != 0 {
		goto l
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aO == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	R = aP - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S == 26 {
		goto n
	}
	U = h
	V = S
o:
	if V&-1008 != 0 {
		goto d
	}
	Fn11207(m, U)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if W&65280 == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aV + 1
b:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aW + 28
i:
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+l)))
	n = Z
	goto j
a:
	return 0
k:
	ac = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(ac+x))) = j
	o = j
	goto h
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ae != 10 {
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aA + 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if aB == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	J = aC - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if K == 26 {
		goto r
	}
	N = g
	O = K
s:
	if O&-1008 != 0 {
		goto e
	}
	Fn11207(m, N)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if aI&6 == 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aK == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aL - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11795(m, aM)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto b
p:
	d = Fn9460(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if k == 0 {
		goto t
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&6 != 0 {
		goto u
	}
	if k == 1 {
		goto v
	}
	q = l0 + i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	switch aj {
	case 0:
		goto w
	default:
		e = q
	case 10:
		goto x
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	if z&65280 != 0 {
		goto y
	}
z:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if ao&6 == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = l0 + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aq == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ar - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
f:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if au == C {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	D = av - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if E == 26 {
		goto B
	}
	G = f
	H = E
C:
	if H&-1008 != 0 {
		goto g
	}
	Fn11207(m, G)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	goto b
t:
	aX = *(*int64)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aX
	goto f
u:
	if k == 2 {
		goto D
	}
	p = l0 + i
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if ah != 10 {
		e = p
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	e = ai + 8
	goto c
D:
	e = l0 + i
	goto c
v:
	e = i
	goto c
x:
	al = *(*int32)(unsafe.Add(a, uint32(q)))
	e = al + 8
	goto c
w:
	Fn10097(m, i, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	e = 25636024
	goto c
y:
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto z
A:
	Fn11795(m, f)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto g
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if ax&2 == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = F
	H = ay
	goto C
q:
	Fn11795(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto e
r:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if aE&2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = L
	O = aF
	goto s
m:
	Fn11795(m, h)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto d
n:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aR&2 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = T
	V = aS
	goto o
}
func Fn11310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, k, G, c, H, I, J, aC, aD, aE, aF, aG, aH, aI, aJ, g int32
	var K, L, N, p, e, f, O, aK, q, P, aL, r, Q, aM, s, R int32
	var aN, t, S, aO, u, T, aP, U, V, aQ, v, W, X, aR, Y, w int32
	var x, b, aS, h, aT, y, z, A, Z, aa, ab, B, ac, C, ad, aU int32
	var ae, aV, af, aW, aX, aY, aZ, ag, ah, l, a0, a1, D, E, a2, n int32
	var d, ai, aj, a3, ak, i, F, al, am, a4, a5, an, ao, ap, j, a6 int32
	var aq, ar, as, a7, at, au, av, aw, a8, a9, ax, ba, bb, ay, az, aA int32
	var o int32
	var bc int64
	aB = m.G0
	k = aB - 16
	m.G0 = k
	G = 5381
	if 8 <= uint32(l2) {
		goto n
	}
	e = l1
	f = G
	O = l2
o:
	switch O - 1 {
	case 0:
		U = e
		V = f
		goto e
	case 1:
		u = e
		T = f
		goto f
	case 2:
		t = e
		S = f
		goto g
	case 3:
		s = e
		R = f
		goto h
	case 4:
		r = e
		Q = f
		goto i
	case 5:
		q = e
		P = f
		goto j
	case 6:
		goto p
	default:
		v = f
	}
q:
	W = -1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(v|aR)<<2)))
	if Y == W {
		o = W
		goto c
	}
	w = 0
	x = Y
r:
	b = x + X
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aS != v|-2147483648 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if h == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aT != l2 {
		goto a
	}
	y = 0
	if l2 == y {
		C = y
		goto k
	}
	z = h + 16
	A = l1
	Z = l2
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aa == ab {
		goto t
	}
	C = aa - ab
k:
	if C != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ad&64 != 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = aU - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto d
	}
	if ad&128 != 0 {
		goto u
	}
	Fn9438(m, h)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != 0 {
		goto v
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(aW+(aX|aY)<<2))) = af
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aZ - ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = ah - ag
	a0 = base.I32_div_u_s(x, int32(24))
	if l != a0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	if l == 0 {
		d = l
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = l
	E = a1 + ah*24 - 40
x:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a2 != 0 {
		d = D
		goto m
	}
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	if n != 0 {
		D = n
		E = E - 24
		goto x
	}
	d = n
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ai) < uint32(d) {
		goto y
	}
	aj = d
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aj
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a3 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[48]))
	if ak == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	F = 12
	al = ak * F
	am = al - F
	a4 = base.I32_div_u_s(am, F)
	if a4&1 == 0 {
		goto A
	}
	ap = i
B:
	if uint32(am) < 12 {
		goto b
	}
	j = ap
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == a6 {
		goto D
	}
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if l0 == a7 {
		goto F
	}
G:
	aw = j + 24
	if aw != i+al {
		j = aw
		goto C
	}
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if a8 != 0 {
		goto H
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ay
	o = ay
c:
	m.G0 = k + 16
	return o
n:
	c = l1
	H = G
	I = l2
I:
	J = 7
	aC = int32(*(*int8)(unsafe.Add(a, uint32(c+J))))
	aD = int32(*(*int8)(unsafe.Add(a, uint32(c+6))))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c+5))))
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c+4))))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c+3))))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c+1))))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	g = 33
	K = aC + (aD+(aE+(aF+(aG+(aH+(aI+(aJ+H*g)*g)*g)*g)*g)*g)*g)*g
	L = 8
	N = c + L
	p = I - L
	if uint32(J) < uint32(p) {
		c = N
		H = K
		I = p
		goto I
	}
	e = N
	f = K
	O = p
	goto o
e:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	v = aQ + V*33
	goto q
f:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	U = u + 1
	V = aP + T*33
	goto e
g:
	aO = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	u = t + 1
	T = aO + S*33
	goto f
h:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	t = s + 1
	S = aN + R*33
	goto g
i:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	s = r + 1
	R = aM + Q*33
	goto h
j:
	aL = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	r = q + 1
	Q = aL + P*33
	goto i
p:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	q = e + 1
	P = aK + f*33
	goto j
J:
	o = az
	goto c
a:
	az = -1
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aA != az {
		w = b
		x = aA
		goto r
	}
	goto J
t:
	B = 1
	ac = Z - B
	if ac != 0 {
		z = z + B
		A = A + B
		Z = ac
		goto s
	}
	C = y
	goto k
u:
	Fn27978(m, h)
	a = m.M
	goto d
l:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = af
	goto w
y:
	aj = ai
	goto z
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == a5 {
		goto K
	}
L:
	ap = i + 12
	goto B
K:
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(an) < uint32(d) {
		goto M
	}
	ao = d
N:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ao
	goto L
M:
	ao = an
	goto N
D:
	aq = j + 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(ar) < uint32(d) {
		goto O
	}
	as = d
P:
	*(*int32)(unsafe.Add(a, uint32(aq))) = as
	goto E
O:
	as = ar
	goto P
F:
	at = j + 16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(au) < uint32(d) {
		goto Q
	}
	av = d
R:
	*(*int32)(unsafe.Add(a, uint32(at))) = av
	goto G
Q:
	av = au
	goto R
H:
	bc = *(*int64)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	*(*int64)(unsafe.Add(a, uint32(k))) = bc
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[ba].(func(*base.Module, int32))(m, k)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto l
	}
	o = ax
	goto c
}
func Fn11311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var av, e, A, B, q, C, k, aw, ax, D, l, E, ay, r, s, az int32
	var o, b, F, G, H, g, t, I, J, aA, aB, K, L, N, h, aC int32
	var O, P, Q, aD, R, S, T, U, aE, aF, V, aG, aH, W, u, X int32
	var aI, Y, Z, v, w, d, aJ, aK, aa, aL, ab, ac, n, aM, aN, x int32
	var y, aO, p, c, ad, ae, aP, af, i, z, ag, ah, aQ, aR, ai, aj int32
	var ak, j, aS, al, am, an, aT, ao, ap, aq, ar, aU, aV, as, aW, aX int32
	var at, au, f int32
	var aY, aZ int64
	av = m.G0
	e = av - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A&4 != 0 {
		goto g
	}
	u = -1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = X + (aI|l1)<<2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == u {
		f = u
		goto a
	}
	v = Z
	w = 0
h:
	d = v + X
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aJ != l1 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if aK != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa
j:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aL - ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = ac - ab
	aM = base.I32_div_u_s(v, int32(24))
	if n != aM {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	if n == 0 {
		c = n
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = n
	y = aN + ac*24 - 40
k:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aO != 0 {
		c = x
		goto e
	}
	p = x - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	if p != 0 {
		x = p
		y = y - 24
		goto k
	}
	c = p
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(ad) < uint32(c) {
		goto l
	}
	ae = c
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ae
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aP == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[48]))
	if af == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[49]))
	z = 12
	ag = af * z
	ah = ag - z
	aQ = base.I32_div_u_s(ah, z)
	if aQ&1 == 0 {
		goto n
	}
	ak = i
o:
	if uint32(ah) < 12 {
		goto b
	}
	j = ak
p:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == aS {
		goto q
	}
r:
	aT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if l0 == aT {
		goto s
	}
t:
	ar = j + 24
	if ar != i+ag {
		j = ar
		goto p
	}
b:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aU != 0 {
		goto u
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	f = at
a:
	m.G0 = e + 16
	return f
g:
	B = -1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(q) <= uint32(l1) {
		f = B
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = C + l1<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aw == 0 {
		f = B
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ax - D
	l = q - D
	E = 24
	ay = base.I32_div_u_s(l1*E, E)
	if l != ay {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	if l == 0 {
		b = l
		goto f
	}
	r = q<<4 + C - 24
	s = l
v:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az != 0 {
		b = s
		goto f
	}
	o = s - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	if o != 0 {
		r = r - 16
		s = o
		goto v
	}
	b = o
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(F) < uint32(b) {
		goto w
	}
	G = b
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = G
	if A&16711680 == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	if H == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[49]))
	t = 12
	I = H * t
	J = I - t
	aA = base.I32_div_u_s(J, t)
	if aA&1 == 0 {
		goto y
	}
	N = g
z:
	if uint32(J) < 12 {
		goto c
	}
	h = N
A:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == aC {
		goto B
	}
C:
	aD = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if l0 == aD {
		goto D
	}
E:
	U = h + 24
	if U != g+I {
		h = U
		goto A
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aE != 0 {
		goto F
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W
	f = W
	goto a
w:
	G = F
	goto x
y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if l0 == aB {
		goto G
	}
H:
	N = g + 12
	goto z
G:
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(K) < uint32(b) {
		goto I
	}
	L = b
J:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	goto H
I:
	L = K
	goto J
B:
	O = h + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(P) < uint32(b) {
		goto K
	}
	Q = b
L:
	*(*int32)(unsafe.Add(a, uint32(O))) = Q
	goto C
K:
	Q = P
	goto L
D:
	R = h + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(S) < uint32(b) {
		goto M
	}
	T = b
N:
	*(*int32)(unsafe.Add(a, uint32(R))) = T
	goto E
M:
	T = S
	goto N
F:
	aY = *(*int64)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(e))) = aY
	V = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aG].(func(*base.Module, int32))(m, e)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		f = V
		goto a
	}
O:
	return 0
P:
	f = u
	goto a
d:
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if au != -1 {
		v = au
		w = d
		goto h
	}
	goto P
i:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aa
	goto j
l:
	ae = ad
	goto m
n:
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == aR {
		goto Q
	}
R:
	ak = i + 12
	goto o
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(ai) < uint32(c) {
		goto S
	}
	aj = c
T:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aj
	goto R
S:
	aj = ai
	goto T
q:
	al = j + 4
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(am) < uint32(c) {
		goto U
	}
	an = c
V:
	*(*int32)(unsafe.Add(a, uint32(al))) = an
	goto r
U:
	an = am
	goto V
s:
	ao = j + 16
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(ap) < uint32(c) {
		goto W
	}
	aq = c
X:
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq
	goto t
W:
	aq = ap
	goto X
u:
	aZ = *(*int64)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aV
	*(*int64)(unsafe.Add(a, uint32(e))) = aZ
	as = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = as
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aW].(func(*base.Module, int32))(m, e)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto O
	}
	f = as
	goto a
}
func Fn11620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, w, x, c, y, d, n, h, e, i, z, j, k, V, A, W int32
	var B, X, Y, C, o, D, E, F, Z, l, G, p, aa, ab, ac, ad int32
	var ae, af, H, q, I, r, J, K, ag, ah, L, ai, s, b, aj, ak int32
	var al, N, am, an, ao, ap, aq, ar, O, P, t, as, at, au, Q, f int32
	var g, av, R, aw, S, ax, ay, T, u, U, az int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	w = 28
	x = l3 * w
	c = v + x
	y = l2 * w
	d = v + y
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	switch n - 46 {
	case 0, 1, 6, 63:
		goto b
	case 2, 3, 4, 5, 7, 9, 10, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78:
		l = l2
		goto d
	case 8:
		f = l2
		g = 3
		goto c
	case 11:
		goto j
	case 22:
		goto k
	case 31, 79:
		goto l
	default:
	}
	switch n - 146 {
	case 0, 16:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 17, 18, 19, 20:
		l = l2
		goto d
	case 21:
		goto m
	default:
	}
	if n != 14 {
		l = l2
		goto d
	}
b:
	return
c:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	R = av + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = R
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	S = Fn9486(m, aw, R*12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	T = 12
	u = S + ay*T
	U = 4
	*(*int32)(unsafe.Add(a, uint32(u-U))) = l3
	*(*int32)(unsafe.Add(a, uint32(u-8))) = f
	az = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(u-T))) = (az+l1)<<(uint(U)%32) | g + 48
	goto b
n:
	f = l2 + 1
	g = 0
	goto c
l:
	Q = 1
	f = l2 + Q
	g = Q
	goto c
j:
	f = l2 + 1
	g = 2
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l4 != 0 {
		goto o
	}
p:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if af != 70 {
		goto n
	}
	H = 4
	q = (l1+ac)<<(uint(H)%32) + 48
	I = c + 28
	r = c - H
q:
	J = 28
	K = I - J
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ag == 70 {
		I = K
		r = r - J
		goto q
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	L = base.I32_div_s(K-ah, int32(28))
	if l3 != L {
		goto r
	}
s:
	s = c - 28
	b = c - 24
t:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if aj != 167 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ak != q {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	N = 28
	am = base.I32_div_s(d-al+N, N)
	Fn11621(m, l0, l1, 0, am, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return
d:
	G = l + 1
	p = 0
	if l4 == p {
		f = G
		g = p
		goto c
	}
	aa = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		f = G
		g = p
		goto c
	}
	goto b
k:
	if uint32(x) <= uint32(y+28) {
		k = l2
		goto g
	}
	h = d + 52
	e = 0
	i = l2 + 1
u:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 59 {
	case 0, 2, 9, 10, 53, 54, 59, 69:
		goto v
	case 1, 70, 71, 72:
		goto w
	case 3, 4, 5, 6, 7, 8, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 55, 56, 57, 58, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		j = e
		goto e
	default:
	}
	if z != 209 {
		j = e
		goto e
	}
v:
	j = e + 1
e:
	if uint32(h+4) < uint32(c) {
		h = h + 28
		e = j
		i = i + 1
		goto u
	}
	k = i
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	A = V + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = A
	W = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	B = Fn9486(m, W, A*12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = B
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = 12
	o = B + Y*C
	D = 4
	E = 1
	F = k + E
	*(*int32)(unsafe.Add(a, uint32(o-D))) = F
	*(*int32)(unsafe.Add(a, uint32(o-8))) = l2 + E
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(o-C))) = (Z+l1)<<(uint(D)%32) + 52
	if l3 == F {
		goto b
	}
	l = k
	goto d
w:
	if e == 0 {
		k = i
		goto g
	}
	j = e - 1
	goto e
a:
	return
o:
	ad = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto b
	}
	goto p
r:
	Fn11621(m, l0, l1, 0, L, l3)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
x:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = 28
	as = base.I32_div_s(d-P+t, t)
	at = base.I32_div_s(s-P, t)
	Fn11621(m, l0, l1, 0, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	return
f:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b+21))))
	if ao&6 != 0 {
		goto y
	}
z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b+22))))
	if aq&6 != 0 {
		goto A
	}
h:
	O = 28
	s = s - O
	b = b - O
	goto t
i:
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	if ap == q {
		goto i
	}
	goto z
A:
	ar = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ar == q {
		goto i
	}
	goto h
	goto h
}
func Fn12429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn12158(m, n, l2, -1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if o == 0 {
		j = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[50]))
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
	x = Fn12418(m, l0, b, l3, -1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 <= x {
		goto f
	}
	g = b
	h = 25496368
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
	l = Fn12622(m, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == 0 {
		j = d
		goto b
	}
	q = 25496368
	C = *(*int32)(unsafe.Add(a, _consts[50]))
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
	E = Fn12418(m, l0, c, l3, -1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 <= E {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[51]))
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
	z = *(*int32)(unsafe.Add(a, _consts[52]))
	if z == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	if A == 0 {
		goto j
	}
	g = b
	h = 25695204
	i = b
	goto c
i:
	k = b
	goto d
j:
	k = b
	goto d
g:
	I = *(*int32)(unsafe.Add(a, _consts[52]))
	if I == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, _consts[53]))
	if J == 0 {
		goto l
	}
	g = c
	h = 25695204
	i = c
	goto c
k:
	k = c
	goto d
l:
	k = c
	goto d
}
func Fn12580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bT, c, d, b, q, bU, w, bV, aq, ar, e, x, u, as, at, bW int32
	var au, av, r, j, aw, ax, ay, az, aA, aB, C, aC, aD, D, aE, aF int32
	var E, aG, aH, aI, aJ, F, G, H, I, aK, aL, J, aM, aN, aO, g int32
	var aP, K, aQ, bX, bY, bZ, b0, b1, b2, aR, L, N, aS, b3, k, aT int32
	var aU, aV, b4, b5, O, P, aW, b6, b7, b8, b9, aX, s, l, aY, aZ int32
	var a0, a1, a2, a3, Q, a4, a5, R, a6, a7, S, a8, a9, ba, bb, T int32
	var U, V, W, bc, bd, X, be, bf, bg, h, bh, Y, bi, ca, cb, cc int32
	var cd, ce, cf, bj, Z, aa, bk, cg, n, ch, bl, ab, ci, cj, y, ck int32
	var bm, bn, f, v, z, bo, bp, cl, bq, br, t, o, bs, bt, bu, bv int32
	var bw, bx, ac, by, bz, ad, bA, bB, ae, bC, bD, bE, bF, af, ag, ah int32
	var ai, bG, bH, aj, bI, bJ, bK, i, bL, ak, bM, cm, cn, co, cp, cq int32
	var cr, bN, al, am, bO, cs, p, ct, bP, an, cu, cv, ao, ap, bQ, cw int32
	var cx, cy, cz, cA, cB, bR, cC, cD, cE, A, cF, cG, cH, cI, bS, cJ int32
	var cK, cL, B, cM int32
	_, _, _ = b4, ci, cu
	bT = m.G0
	c = bT - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+40))
	switch b9 - 3 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
b:
	m.G0 = c + 48
	return 1
x:
	if b != 0 {
		goto y
	}
	B = 0
	Fn12202(m, B, B, B, 23, B)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	goto b
u:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if bU == 0 {
		goto b
	}
	w = Fn12622(m, d)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	if w == 0 {
		goto x
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aq == 0 {
		goto f
	}
	ar = aq
	e = w
z:
	x = ar
	u = e
A:
	as = x & 255
	switch as {
	case 0, 9, 10, 13, 32:
		goto B
	default:
	}
	at = u + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	x = bW
	u = at
	goto A
a:
	return 0
f:
	b7 = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[b7].(func(*base.Module, int32))(m, w)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto b
C:
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(au)
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if av == au {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(av)+64))
	if r == 0 {
		goto o
	}
	j = 0
	if r == j {
		k = j
		goto c
	}
	if e == 0 {
		k = j
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if aw == 0 {
		k = j
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ay = base.I32_rotl(ax, int32(15))
	az = ax ^ 15104
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aA != 0 {
		goto D
	}
	E = az
	aG = ay
E:
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	aI = E * 81
	aJ = 7
	F = 5
	G = base.I32_rotl(aI+base.I32_rotl(aG+E*9, aJ)*F, aJ) * F
	H = G ^ aI + base.I32_rotl(G, int32(14))
	I = H ^ G + base.I32_rotl(H, int32(26))
	aK = I ^ H + base.I32_rotl(I, F)
	aL = aK ^ I + base.I32_rotl(aK, int32(24))
	J = aw - 1
	aM = aL & J
	aN = aH + aM*20
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO == 0 {
		k = j
		goto c
	}
	g = aN
	aP = aO
	K = 0
F:
	if aP != aL|-2147483648 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if bX == 0 {
		goto h
	}
	if e != aQ {
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bY != 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bZ == 0 {
		goto p
	}
h:
	b0 = Fn27948(m, aQ, e)
	a = m.M
	if b0 != 0 {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b1 != 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if b2 == 0 {
		goto p
	}
g:
	aR = K + (aM + 1)
	if aR&J != 0 {
		goto G
	}
	L = aH
H:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		k = j
		goto c
	}
	aS = K + 1
	if uint32(aS) <= uint32((aR-N)&J) {
		g = L
		aP = N
		K = aS
		goto F
	}
	k = j
c:
	if k != 0 {
		goto I
	}
o:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	aV = 0
	b4 = Fn12533(m, b, aV, 536, 2, aT, e, aV, aU, 9347536, c)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
I:
	if as == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(x)
	O = x
	P = u
J:
	switch O & 255 {
	case 0:
		goto f
	default:
		ar = O
		e = P
		goto z
	case 9, 10, 13, 32:
		goto K
	}
B:
	goto C
D:
	aB = aA
	C = e + 1
	aC = az
	aD = ay
L:
	D = (aC + aB&255) * 9
	aE = base.I32_rotl(D+aD, int32(7)) * 5
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aF != 0 {
		aB = aF
		C = C + 1
		aC = D
		aD = aE
		goto L
	}
	E = D
	aG = aE
	goto E
M:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = b3
	goto c
p:
	goto M
G:
	L = g + 20
	goto H
K:
	aW = P + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	O = b6
	P = aW
	goto J
w:
	y = Fn12622(m, d)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	if y != 0 {
		goto N
	}
	if b != 0 {
		goto O
	}
	A = 0
	Fn12202(m, A, A, A, 23, A)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto b
v:
	if d == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aX == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(aX)+64))
	if s == 0 {
		goto i
	}
	l = 0
	if s == l {
		n = l
		goto d
	}
	if d == 0 {
		n = l
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if aY == 0 {
		n = l
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a0 = base.I32_rotl(aZ, int32(15))
	a1 = aZ ^ 15104
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a2 != 0 {
		goto P
	}
	S = a1
	a8 = a0
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = S * 81
	bb = 7
	T = 5
	U = base.I32_rotl(ba+base.I32_rotl(a8+S*9, bb)*T, bb) * T
	V = U ^ ba + base.I32_rotl(U, int32(14))
	W = V ^ U + base.I32_rotl(V, int32(26))
	bc = W ^ V + base.I32_rotl(W, T)
	bd = bc ^ W + base.I32_rotl(bc, int32(24))
	X = aY - 1
	be = bd & X
	bf = a9 + be*20
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg == 0 {
		n = l
		goto d
	}
	h = bf
	bh = bg
	Y = 0
R:
	if bh != bd|-2147483648 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if ca == 0 {
		goto k
	}
	if d != bi {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cb != 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cc == 0 {
		goto r
	}
k:
	cd = Fn27948(m, bi, d)
	a = m.M
	if cd != 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ce != 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if cf == 0 {
		goto r
	}
j:
	bj = Y + (be + 1)
	if bj&X != 0 {
		goto S
	}
	Z = a9
T:
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa == 0 {
		n = l
		goto d
	}
	bk = Y + 1
	if uint32(bk) <= uint32((bj-aa)&X) {
		h = Z
		bh = aa
		Y = bk
		goto R
	}
	n = l
d:
	if n != 0 {
		goto b
	}
i:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bl
	ci = Fn12533(m, b, ch, 536, 2, bl, d, ab, ab, 9347486, c+16)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto b
P:
	a3 = a2
	Q = d + 1
	a4 = a1
	a5 = a0
U:
	R = (a4 + a3&255) * 9
	a6 = base.I32_rotl(R+a5, int32(7)) * 5
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if a7 != 0 {
		a3 = a7
		Q = Q + 1
		a4 = R
		a5 = a6
		goto U
	}
	S = R
	a8 = a6
	goto Q
V:
	cg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	n = cg
	goto d
r:
	goto V
S:
	Z = h + 20
	goto T
N:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bm == 0 {
		goto l
	}
	bn = bm
	f = y
W:
	v = f
	z = bn
X:
	bo = z & 255
	switch bo {
	case 0, 9, 10, 13, 32:
		goto Y
	default:
	}
	bp = v + 1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	v = bp
	z = cl
	goto X
l:
	cx = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[cx].(func(*base.Module, int32))(m, y)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto b
Z:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bq)
	br = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if br == bq {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(br)+64))
	if t == 0 {
		goto s
	}
	o = 0
	if t == o {
		p = o
		goto e
	}
	if f == 0 {
		p = o
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if bs == 0 {
		p = o
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bu = base.I32_rotl(bt, int32(15))
	bv = bt ^ 15104
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bw != 0 {
		goto aa
	}
	ae = bv
	bC = bu
ab:
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	bE = ae * 81
	bF = 7
	af = 5
	ag = base.I32_rotl(bE+base.I32_rotl(bC+ae*9, bF)*af, bF) * af
	ah = ag ^ bE + base.I32_rotl(ag, int32(14))
	ai = ah ^ ag + base.I32_rotl(ah, int32(26))
	bG = ai ^ ah + base.I32_rotl(ai, af)
	bH = bG ^ ai + base.I32_rotl(bG, int32(24))
	aj = bs - 1
	bI = bH & aj
	bJ = bD + bI*20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if bK == 0 {
		p = o
		goto e
	}
	i = bJ
	bL = bK
	ak = 0
ac:
	if bL != bH|-2147483648 {
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cm == 0 {
		goto n
	}
	if f != bM {
		goto n
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cn != 0 {
		goto n
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if co == 0 {
		goto t
	}
n:
	cp = Fn27948(m, bM, f)
	a = m.M
	if cp != 0 {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cq != 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if cr == 0 {
		goto t
	}
m:
	bN = ak + (bI + 1)
	if bN&aj != 0 {
		goto ad
	}
	al = bD
ae:
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if am == 0 {
		p = o
		goto e
	}
	bO = ak + 1
	if uint32(bO) <= uint32((bN-am)&aj) {
		i = al
		bL = am
		ak = bO
		goto ac
	}
	p = o
e:
	if p != 0 {
		goto af
	}
s:
	ct = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bP
	cu = Fn12533(m, b, ct, 536, 2, bP, f, an, an, 9347435, c+32)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
af:
	if bo == 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(z)
	ao = z
	ap = v
ag:
	switch ao & 255 {
	case 0:
		goto l
	default:
		bn = ao
		f = ap
		goto W
	case 9, 10, 13, 32:
		goto ah
	}
Y:
	goto Z
aa:
	bx = bw
	ac = f + 1
	by = bv
	bz = bu
ai:
	ad = (by + bx&255) * 9
	bA = base.I32_rotl(ad+bz, int32(7)) * 5
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bB != 0 {
		bx = bB
		ac = ac + 1
		by = ad
		bz = bA
		goto ai
	}
	ae = ad
	bC = bA
	goto ab
aj:
	cs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	p = cs
	goto e
t:
	goto aj
ad:
	al = i + 20
	goto ae
ah:
	bQ = ap + 1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	ao = cw
	ap = bQ
	goto ag
O:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cz&2 != 0 {
		goto ak
	}
	bR = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12202(m, bR, cC, cD, 23, bR)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto q
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12324(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto q
y:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if cG&2 != 0 {
		goto al
	}
	bS = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12202(m, bS, cJ, cK, 23, bS)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto b
al:
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12324(m, cH)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12737(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, n, d, A, o, Z, B, C, aa, ab, ac, ad, D, ae, af, p int32
	var ag, q, ah, ai, aj, ak, E, al, am, an, r, ao, ap, F, j, b int32
	var aq, t, ar, G, u, as, H, v, w, at, I, J, au, av, aw, ax int32
	var K, L, N, ay, az, aA, aB, aC, x, aD, O, aE, P, Q, s, R int32
	var f, S, aF, aG, e, T, aH, aI, U, y, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, g, h, k, c, aR, aS, z, aT, aU, aV, aW, aX, V, W int32
	var aY, aZ, l, X, a0, i int32
	Y = m.G0
	n = Y + -64
	m.G0 = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 1 {
		goto m
	}
	F = A
n:
	j = 0
	if F != 2 {
		i = j
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if b == 0 {
		i = j
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aq != 0 {
		i = j
		goto b
	}
	t = -1
	if b == 0 {
		s = t
		goto h
	}
	if d == 0 {
		s = t
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ar == 0 {
		goto o
	}
p:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	ax = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	N = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if N != 0 {
		goto q
	}
	aB = Fn12776(m, L, K, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	x = aB
r:
	if x < 0 {
		goto s
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == P {
		f = P
		goto c
	}
	if Q < 0 {
		R = -1
		goto i
	}
	s = 1
h:
	f = s
c:
	if f == 0 {
		goto t
	}
	X = f
u:
	if X != 1 {
		goto d
	}
	i = j
b:
	m.G0 = n - -64
	return i
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)+104))
	if Z != 1 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if B != 0 {
		goto v
	}
w:
	aa = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = Fn12571(m, o+108, aa, d, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+100))
	*(*int32)(unsafe.Add(a, uint32(D)+100)) = ac & ae
e:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = ap
	goto n
x:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = Fn12397(m, af, C, n, 50)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aj = Fn12571(m, q+108, ai, d, p)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(E)+100))
	*(*int32)(unsafe.Add(a, uint32(E)+100)) = aj & al
	if p == n {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[51]))
	m.T0[am].(func(*base.Module, int32))(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto e
v:
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if C != 0 {
		goto x
	}
	goto w
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	i = -1
	goto b
z:
	r = 0
	Fn12202(m, r, r, r, 1, r)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
y:
	if q == 0 {
		goto z
	}
	Fn12324(m, q)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = a0 + 1
	i = j
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	f = R
	goto c
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G == 0 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H != 0 {
		goto C
	}
D:
	w = 0
	Fn12864(m, b, 34, w, w, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	f = -1
	goto c
B:
	u = 0
	Fn12864(m, b, 34, u, u, u)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	f = -1
	goto c
E:
	I = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if I == 0 {
		goto F
	}
	J = Fn12774(m, I, 8876, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if J == 0 {
		s = t
		goto h
	}
	Fn12866(m, b, J)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto p
C:
	v = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if v != 0 {
		goto E
	}
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	f = 0
	goto c
q:
	ay = *(*int32)(unsafe.Add(a, uint32(N)+8))
	az = Fn12780(m, L, K, ay, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	x = az
	goto r
s:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = 0
	Fn12864(m, b, 38, aD, O, O)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	R = x
	goto i
t:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if S == 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aG != 0 {
		h = S
		goto k
	}
	if aF == 0 {
		goto d
	}
G:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(T)+212))
	if 1 < aH {
		g = e
		goto f
	}
	if e == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aI != 0 {
		h = e
		goto k
	}
	U = e
H:
	y = *(*int32)(unsafe.Add(a, uint32(U)+20))
	if y == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if aJ == 0 {
		U = y
		goto H
	}
	g = e
f:
	if g == 0 {
		goto d
	}
	h = g
k:
	k = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c == 0 {
		l = k
		goto g
	}
	if h == 0 {
		l = k
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if aR == 0 {
		l = k
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	z = Fn12870(m, c, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if z == 0 {
		l = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)+108))
	aV = Fn12877(m, c, aU)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto I
	}
	W = k
J:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Fn12873(m, c, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	l = W
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = h
	X = l
	goto u
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = aQ
	goto f
l:
	aK = *(*int32)(unsafe.Add(a, uint32(T)+56))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if aK < aL {
		g = e
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aM == 3 {
		g = e
		goto f
	}
	aN = Fn12730(m, l0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN < 0 {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aP != 3 {
		goto G
	}
	goto K
I:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aX != 0 {
		goto L
	}
	V = 1
M:
	W = V
	goto J
L:
	V = -1
	goto M
}
func Fn12844(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, ae, i, j, D, r, af, s, E, t, u, ag, F, ah, G, g int32
	var k, ai, aj, H, ak, al, I, am, an, ao, v, ap, aq, ar, as, J int32
	var at, K, L, au, w, av, aw, N, ax, e, ay, l, O, az, P, aA int32
	var aB, aC, aD, Q, aE, x, aF, aG, n, aH, R, o, aI, aJ, aK, aL int32
	var aM, b, S, p, aN, T, y, U, aO, aP, aQ, aR, aS, V, q, aT int32
	var W, z, X, Y, aU, aV, aW, c, aX, aY, aZ, Z, aa, a0, a1, a2 int32
	var ab, a3, ac, A, a4, h, a5, B, a6, a7, C, a8, a9, ad, ba, bb int32
	var bc, d int32
	var bd int64
	_ = a8
	f = 0
	ae = m.G0
	i = ae - 16
	m.G0 = i
	j = 9026590
	Fn27733(m)
	a = m.M
	D = Fn27947(m, j, 61)
	a = m.M
	if j == D {
		goto k
	}
	r = D - j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[54]))))
	if af != 0 {
		g = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	if s == 0 {
		g = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E == 0 {
		g = f
		goto c
	}
	t = E
	u = s + 4
l:
	ag = Fn27958(m, j, t, r)
	a = m.M
	if ag == 0 {
		goto m
	}
n:
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if G != 0 {
		t = G
		u = u + 4
		goto l
	}
	g = f
c:
	k = g
o:
	Fn12395(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aj == 0 {
		goto p
	}
q:
	if l0 == 0 {
		d = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if ao != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 1000
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = 0
	v = Fn27939(m, k, i+12, 10)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, _consts[25]))
	if aq != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as != 0 {
		goto f
	}
	if 0 <= v {
		goto r
	}
f:
	J = 0
	Fn12845(m, l0, J, 1065, 9311899, k, J)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	d = f
b:
	m.G0 = i + 16
	return d
k:
	k = 0
	goto o
s:
	g = F + 1
	goto c
m:
	F = t + r
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ah == 61 {
		goto s
	}
	goto n
a:
	return 0
p:
	H = Fn12218(m, 10)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = H
	if H == 0 {
		goto t
	}
	Fn12835(m, 8544670, 8864, 8865, 8866, 8867, 8868)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	I = 0
	Fn12835(m, 9210462, 8869, 8870, 8871, I, I)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = 1
	*(*uint8)(unsafe.Add(a, _consts[56])) = uint8(an)
t:
	goto q
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if K != 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if N != 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if R != 0 {
		b = R
		goto e
	}
	o = 0
	Fn12845(m, l0, o, 1022, 9319748, o, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	d = o
	goto b
r:
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = v
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	if b == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 0 {
		goto g
	}
	p = S
w:
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aN == 1 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if T != 0 {
		p = T
		goto w
	}
g:
	y = 0
y:
	if y == 0 {
		goto z
	}
	Fn12847(m, l0, y)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == 0 {
		goto h
	}
	q = V
A:
	aT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aT == 1 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if W != 0 {
		q = W
		goto A
	}
h:
	z = 0
C:
	if z == 0 {
		goto D
	}
	c = Fn12848(m, l0, z)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if c == 0 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aa != 0 {
		goto F
	}
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 0 < a1 {
		goto H
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a4 == 20 {
		C = A
		goto j
	}
	h = Fn12850(m, l0, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 20
	a7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a7
	C = h
j:
	a8 = Fn12851(m, l0, C)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
i:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	bd = *(*int64)(unsafe.Add(a, uint32(l0)+60))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bd
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if bc != 1 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	d = c
	goto b
u:
	L = Fn12846(m, l0, K)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if L != 0 {
		b = L
		goto e
	}
	w = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn12845(m, l0, w, 1065, 9311783, av, w)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = w
	goto b
J:
	aJ = Fn12622(m, 8608828)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = aJ
	aL = Fn12622(m, 8608828)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aL
	b = x
	goto e
v:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	e = Fn12356(m)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto K
	}
	if l != 0 {
		goto L
	}
M:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if Q != 0 {
		goto N
	}
O:
	x = Fn12320(m, e, N, ax, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn12355(m, e)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if x != 0 {
		goto J
	}
P:
	n = 0
	Fn12845(m, l0, n, 1065, 9307790, n, n)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	d = n
	goto b
K:
	O = 0
	if l == O {
		goto Q
	}
	P = O
R:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, l, P, aB, 18, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto P
Q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = az
	goto R
L:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto S
	}
T:
	goto M
S:
	*(*int32)(unsafe.Add(a, uint32(e)+500)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+496)) = l
	goto T
N:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if e != 0 {
		goto U
	}
V:
	goto O
U:
	*(*int32)(unsafe.Add(a, uint32(e)+508)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+504)) = Q
	goto V
x:
	y = p
	goto y
z:
	U = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn12845(m, l0, b, 1022, 9300803, aO, U)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn12417(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	d = U
	goto b
B:
	z = q
	goto C
D:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if X != 0 {
		goto W
	}
	Y = 8555886
X:
	Fn12845(m, l0, b, 1022, 9300803, Y, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn12417(m, aV)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	d = 0
	goto b
W:
	Y = X
	goto X
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn12417(m, aY)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = Z
	d = Z
	goto b
F:
	Fn12233(m, aa, 8873, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto G
H:
	Fn12826(m, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ab
	Fn12417(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	d = ab
	goto b
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = a6
	goto j
}
func Fn13651(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, k, as, at, au, t, F, G, av, H, aw, I, l, ax, J int32
	var ay, K, az, L, aA, aB, b, c, N, aC, p, q, n, O, u, v int32
	var r, P, f, Q, R, aD, aE, o, S, aF, T, aG, aH, aI, aJ, w int32
	var U, aK, V, d, W, x, aL, X, Y, g, s, e, Z, aa, aM, aN int32
	var j, ab, aO, ac, aP, aQ, aR, aS, y, ad, aT, ae, h, i, af, z int32
	var ag, ah, ai, aj, A, ak, aU, al, B, am, aV, aW, an, aX, ao, aY int32
	var ap, aq, aZ, a0, C, ar, a1 int32
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+744))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	as = *(*int32)(unsafe.Add(a, uint32(k)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58])))
	Fn15841(m, at, 8987455, 3635)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = 0
	t = as & 196608
	F = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+44))
	if G == 0 {
		goto e
	}
	if t != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+48))
	b = G
	c = av
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+732))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2010)))
	p = aC&64 | t
	if p != 0 {
		goto l
	}
	q = N
m:
	if q == 0 {
		goto h
	}
	if p != 0 {
		goto n
	}
	n = c
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	if p != 0 {
		goto p
	}
	u = b
q:
	if p != 0 {
		goto r
	}
	v = O
s:
	r = v
	P = 0
	f = D
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+960))
	if R == 0 {
		d = f
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+968))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	o = aD
	S = R
u:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(o+8))))
	if aE != aF {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o+36)))
	if aG == 0 {
		d = f
		goto b
	}
	aH = Fn13641(m, l0, 327692, o)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	if n == 0 {
		d = f
		goto b
	}
	if aH == 0 {
		d = f
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	w = u
	U = n
w:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aK == aJ {
		goto x
	}
	V = U - 1
	if V != 0 {
		w = w + 2
		U = V
		goto w
	}
	d = f
b:
	W = P + 1
	if W != q {
		r = r + 2
		P = W
		f = d
		goto t
	}
	if d == 0 {
		goto h
	}
	x = Fn15743(m, d, 4, 8987455, 3660)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	if x == 0 {
		goto y
	}
	X = 0
	Y = X
	g = X
	s = v
	e = x
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+960))
	if aa == 0 {
		h = g
		i = e
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(Z)+968))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	j = aM
	ab = aa
A:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(j+8))))
	if aN != aO {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if aP == 0 {
		h = g
		i = e
		goto c
	}
	aQ = Fn13641(m, l0, 327692, j)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto d
	}
	if n == 0 {
		h = g
		i = e
		goto c
	}
	if aQ == 0 {
		h = g
		i = e
		goto c
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	y = u
	ad = n
C:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aT == aS {
		goto D
	}
	ae = ad - 1
	if ae != 0 {
		y = y + 2
		ad = ae
		goto C
	}
	h = g
	i = e
c:
	af = Y + 1
	if af != q {
		Y = af
		g = h
		s = s + 2
		e = i
		goto z
	}
	z = h
	ag = x
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if ah == 0 {
		goto i
	}
	ai = ah << 2
	if ai == 0 {
		goto i
	}
	base.MemoryFill(m, E, int32(0), ai)
i:
	if z == 0 {
		goto F
	}
	aj = 0
	A = aj
	ak = aj
G:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58])))
	al = *(*int32)(unsafe.Add(a, uint32(aU+A)))
	B = *(*int32)(unsafe.Add(a, uint32(al)+24))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(am)+116))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+40)))
	if aW&8 != 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an < 772 {
		goto f
	}
	if an == 65536 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if aX == 6 {
		goto g
	}
f:
	ao = E + B<<2
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aY != 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 8 < uint32(B) {
		goto H
	}
	aq = Fn13425(m, B, ap)
	a = m.M
	if aq == 0 {
		goto I
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)+1012))
	a0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	C = base.B2i32(aZ&a0 != 0)
j:
	if C != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 258
g:
	ar = ak + 1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	if uint32(ar) < uint32(a1) {
		A = A + 4
		ak = ar
		goto G
	}
	return 1
d:
	return 0
e:
	H = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if H == 0 {
		goto J
	}
	if t == 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(k)+40))
		b = H
		c = aw
		goto a
	}
J:
	I = 23321668
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l)+18)))
	switch ax&3 - 1 {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		b = I
		c = 2
		goto a
	default:
	}
	if F != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if J == 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l)+48))
	b = J
	c = ay
	goto a
L:
	b = 23321670
	c = 1
	goto a
K:
	b = I
	c = 1
	goto a
k:
	K = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		aA = *(*int32)(unsafe.Add(a, uint32(L)+964))
		aB = *(*int32)(unsafe.Add(a, uint32(L)+972))
		b = aB
		c = aA
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+40))
	b = K
	c = az
	goto a
h:
	z = 0
	ag = D
	goto E
l:
	q = c
	goto m
n:
	n = N
	goto o
p:
	u = O
	goto q
r:
	v = b
	goto s
v:
	T = S - 1
	if T != 0 {
		o = o + 60
		S = T
		goto u
	}
	d = f
	goto b
x:
	d = f + 1
	goto b
y:
	return 0
B:
	ac = ab - 1
	if ac != 0 {
		j = j + 60
		ab = ac
		goto A
	}
	h = g
	i = e
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	h = g + 1
	i = e + 4
	goto c
F:
	return 1
H:
	C = 0
	goto j
I:
	C = 1
	goto j
}
func Fn13970(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, ao, ap, aq, E, F, w, G, k, f, x, g, l, y, H int32
	var z, ar, I, as, J, at, K, L, N, O, P, d, n, h, o, Q int32
	var au, av, R, aw, b, i, ax, ay, az, aA, S, T, U, aB, aC, aD int32
	var A, B, aE, aF, aG, aH, V, aI, aJ, aK, W, X, Y, c, aL, Z int32
	var C, j, p, aM, aN, aO, q, aP, aQ, aR, D, aa, e, r, ab, ac int32
	var ad, aS, ae, aT, aU, aV, aW, aX, af, aY, ag, aZ, ah, a0, a1, ai int32
	var aj, a2, ak, a3, al, a4, a5, a6, am, an int32
	var s, t int64
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = Fn13356(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if ao == 0 {
		goto m
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2075)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+2068)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+2060)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+2052)) = s
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(aq)))
	if E == 65536 {
		goto n
	}
	if E != 131071 {
		goto o
	}
	w = 23326528
p:
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	if G != 0 {
		goto q
	}
r:
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8987079, 156, 8841484)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	R = 0
	Fn13931(m, l0, 70, 191, R, R)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		return 0
	}
a:
	return 0
m:
	return 0
j:
	ax = *(*int32)(unsafe.Add(a, uint32(v)+876))
	if ax != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+116))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+40))
	S = aA & 8
	if S != 0 {
		goto s
	}
	T = 770
t:
	if b == T {
		goto e
	}
	if S == 0 {
		goto u
	}
	if b == 256 {
		goto e
	}
	if b < 65280 {
		goto v
	}
e:
	Fn14959(m)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn14960(m, 8987079, 169, 8841484)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn13931(m, l0, 40, 297, 8520410, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 0
n:
	w = 23326464
	goto p
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = F
	i = F
	goto j
q:
	k = w + 12
	f = u
	x = G
	g = u
	l = u
	y = 1
w:
	H = *(*int32)(unsafe.Add(a, uint32(k-8)))
	if H == 0 {
		goto x
	}
	z = m.T0[H].(func(*base.Module) int32)(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = Fn13971(m, l0, z)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	J = 0
	if base.B2i32(g == J)&base.B2i32(y == 1) == J {
		goto y
	}
	if I != 0 {
		d = f
		n = x
		h = l
		o = 1
		goto f
	}
	K = x
z:
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	N = L
	O = K
	P = L
A:
	d = N
	n = O
	h = P
	o = 0
f:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if Q != 0 {
		k = k + 12
		f = d
		x = Q
		g = n
		l = h
		y = o
		goto w
	}
	if d != 0 {
		b = d
		i = h
		goto j
	}
	goto r
x:
	d = f
	n = 0
	h = l
	o = 1
	goto f
y:
	if I != 0 {
		d = f
		n = g
		h = l
		o = 1
		goto f
	}
	if y == 0 {
		at = *(*int32)(unsafe.Add(a, uint32(z)))
		N = f
		O = g
		P = at
		goto A
	}
	K = g
	goto z
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aJ != 0 {
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if a0 != 0 {
		goto C
	}
	aj = 68
D:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	ak = aj + a2
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+284)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+276)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+268)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = t
	al = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+644)) = al
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+116))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+40)))
	if a6&8 != 0 {
		goto E
	}
	an = 1
F:
	return an
g:
	aE = Fn13470(m, l0, 123, B, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn14960(m, 8987079, 186, 8841484)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	V = 0
	Fn13931(m, l0, 40, 786691, V, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	return 0
v:
	A = 65277
	if i == A {
		goto b
	}
	if i == 256 {
		B = A
		goto g
	}
	if i < 65278 {
		goto b
	}
	B = A
	goto g
s:
	T = 65279
	goto t
u:
	if b < 770 {
		goto e
	}
	U = 771
	if i < U {
		B = U
		goto g
	}
	goto b
B:
	if l0 == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aK != 0 {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	if W != 0 {
		c = W
		goto k
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y != 0 {
		c = Y
		goto k
	}
h:
	c = 0
k:
	if c == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = aL
H:
	if 0 < Z {
		goto I
	}
J:
	Fn14959(m)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn14960(m, 8987079, 217, 8841484)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn13931(m, l0, 40, 181, 8669855, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	return 0
c:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if aW != 0 {
		goto K
	}
L:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	aY = *(*int32)(unsafe.Add(a, uint32(af)+80))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(af)+80)) = aY + ag
	return ag
G:
	Z = -1
	goto H
I:
	if b == 256 {
		goto M
	}
	C = b
N:
	j = 0
O:
	p = 0
	if c == p {
		q = p
		goto i
	}
	if j < 0 {
		q = p
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= j {
		q = p
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+j<<2)))
	q = aO
i:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+116))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+40))
	D = aR & 8
	aa = q + D
	e = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	r = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	if r != b {
		goto P
	}
	if e == b {
		goto c
	}
	if D != 0 {
		goto l
	}
	if b < e {
		goto c
	}
d:
	ad = j + 1
	if c == 0 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = aS
R:
	if ad < ae {
		j = ad
		goto O
	}
	goto J
M:
	C = 65280
	goto N
l:
	if e == 256 {
		goto S
	}
	ac = e
T:
	if ac < C {
		goto c
	}
	goto d
P:
	if D == 0 {
		goto U
	}
	if r == 256 {
		goto V
	}
	ab = r
W:
	if ab < C {
		goto d
	}
	if e == b {
		goto c
	}
	goto l
U:
	if b < r {
		goto d
	}
	if e < b {
		goto d
	}
	goto c
V:
	ab = 65280
	goto W
S:
	ac = 65280
	goto T
Q:
	ae = -1
	goto R
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+84))
	ah = 1
	*(*int32)(unsafe.Add(a, uint32(v)+84)) = aZ + ah
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = 0
	return ah
K:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if aX != 0 {
		goto X
	}
	goto L
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if a1 != 0 {
		goto Y
	}
	ai = 68
Z:
	aj = ai
	goto D
Y:
	ai = 72
	goto Z
E:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = am
	an = am
	goto F
}
func Fn16128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var h, L, c, j, d, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, w, x, aa, y, ab, b, ac, ad, ae, af, k, z, ag, ah int32
	var A, ai, l, n, o, aj, B, ak, al, C, p, am, an, q, D, ao int32
	var ap, E, aq, r, s, t, ar, F, as, at, G, u, au, av, aw, H int32
	var ax, ay, az, v, aA, aB, aC, aD, aE, aF, aG, aH, I, J, g, aI int32
	var aJ, K, aK, aL, aM, i, f, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, e int32
	h = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	j = l7 & 1
	d = h
c:
	if j != 0 {
		goto h
	}
	Fn15841(m, d, 8987103, 251)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15841(m, U, 8987103, 252)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15841(m, W, 8987103, 253)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
i:
	Y = Fn16129(m, l4, c+24, c+20, c+16, c+12, l7)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto j
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = Fn27948(m, b, l3)
	a = m.M
	if ac == 0 {
		goto b
	}
	ad = Fn27948(m, l3, 9010550)
	a = m.M
	if ad == 0 {
		goto k
	}
	an = Fn27948(m, l3, 9040213)
	a = m.M
	if an == 0 {
		goto l
	}
	av = Fn27948(m, b, 9040160)
	a = m.M
	if av == 0 {
		goto m
	}
n:
	H = Fn27948(m, b, 9105198)
	a = m.M
	if H == 0 {
		goto o
	}
p:
	ay = Fn27948(m, b, 9019643)
	a = m.M
	if ay == 0 {
		goto q
	}
r:
	v = Fn27948(m, b, 9105203)
	a = m.M
	if v == 0 {
		goto s
	}
t:
	if H == 0 {
		goto u
	}
v:
	if v == 0 {
		goto w
	}
x:
	aD = Fn27948(m, b, 9132596)
	a = m.M
	if aD == 0 {
		goto y
	}
z:
	if v == 0 {
		goto A
	}
B:
	aG = Fn27948(m, b, 9164731)
	a = m.M
	if aG != 0 {
		d = b
		goto c
	}
	aH = Fn27948(m, l3, 9042780)
	a = m.M
	if aH != 0 {
		d = b
		goto c
	}
b:
	I = 1
	J = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = Fn16130(m, g, c+28)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		i = I
		f = J
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = Fn16131(m, c+28, K, c+12, l5, l6)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK == 0 {
		i = I
		f = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = K
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aM
	if l2 != 0 {
		goto C
	}
	i = 0
	f = 1
e:
	if j == 0 {
		goto D
	}
	Fn15848(m, b, 0, 8987103, 275)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15848(m, g, 0, 8987103, 276)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15848(m, aP, aQ, 8987103, 278)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	e = f
d:
	m.G0 = c + 48
	return e
h:
	Fn15848(m, d, 0, 8987103, 251)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn15848(m, O, 0, 8987103, 252)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15848(m, Q, R, 8987103, 253)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto i
	}
a:
	return 0
j:
	w = 0
	x = Fn14951(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x < 0 {
		goto E
	}
	y = 8388607
F:
	if y&x != 108 {
		e = w
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 9296552
	Fn14957(m, 2, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = w
	goto d
E:
	y = 2147483647
	goto F
k:
	ae = Fn27948(m, b, 9010607)
	a = m.M
	if ae == 0 {
		goto b
	}
	af = Fn27948(m, b, 9010890)
	a = m.M
	if af == 0 {
		goto b
	}
	k = Fn27955(m, b)
	a = m.M
	if k < 13 {
		d = b
		goto c
	}
	z = b + k
	ag = Fn27948(m, z-11, 9010890)
	a = m.M
	if ag != 0 {
		d = b
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z-12))))
	if ah != 32 {
		d = b
		goto c
	}
	A = k - 12
	if A == -1 {
		goto G
	}
	l = A
H:
	n = 56
I:
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aj&1 != 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ak = Fn27955(m, B)
	a = m.M
	if ak != l {
		goto f
	}
	al = Fn15865(m, B, b, l)
	a = m.M
	if al == 0 {
		p = o
		goto J
	}
f:
	C = n - 4
	if C != -4 {
		n = C
		goto I
	}
	p = 0
J:
	if p == 0 {
		d = b
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if am == 0 {
		d = b
		goto c
	}
	goto b
G:
	ai = Fn27955(m, b)
	a = m.M
	l = ai
	goto H
l:
	q = Fn27955(m, b)
	a = m.M
	if q < 12 {
		d = b
		goto c
	}
	D = b + q
	ao = Fn27948(m, D-10, 9040213)
	a = m.M
	if ao != 0 {
		d = b
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(D-11))))
	if ap != 32 {
		d = b
		goto c
	}
	E = q - 11
	if E == -1 {
		goto K
	}
	r = E
L:
	s = 56
M:
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if ar&1 != 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)+12))
	as = Fn27955(m, F)
	a = m.M
	if as != r {
		goto g
	}
	at = Fn15865(m, F, b, r)
	a = m.M
	if at == 0 {
		u = t
		goto N
	}
g:
	G = s - 4
	if G != -4 {
		s = G
		goto M
	}
	u = 0
N:
	if u == 0 {
		d = b
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)+60))
	if au == 0 {
		d = b
		goto c
	}
	goto b
K:
	aq = Fn27955(m, b)
	a = m.M
	r = aq
	goto L
m:
	aw = Fn27948(m, l3, 9040166)
	a = m.M
	if aw == 0 {
		goto b
	}
	goto n
o:
	ax = Fn27948(m, l3, 9105203)
	a = m.M
	if ax == 0 {
		goto b
	}
	goto p
q:
	az = Fn27948(m, l3, 9019647)
	a = m.M
	if az == 0 {
		goto b
	}
	goto r
s:
	aA = Fn27948(m, l3, 9105178)
	a = m.M
	if aA == 0 {
		goto b
	}
	goto t
u:
	aB = Fn27948(m, l3, 9105178)
	a = m.M
	if aB == 0 {
		goto b
	}
	goto v
w:
	aC = Fn27948(m, l3, 9164731)
	a = m.M
	if aC == 0 {
		goto b
	}
	goto x
y:
	aE = Fn27948(m, l3, 9164731)
	a = m.M
	if aE == 0 {
		goto b
	}
	goto z
A:
	aF = Fn27948(m, l3, 9042780)
	a = m.M
	if aF == 0 {
		goto b
	}
	goto B
D:
	Fn15841(m, b, 8987103, 275)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	Fn15841(m, g, 8987103, 276)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if i == 0 {
		e = f
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn15841(m, aW, 8987103, 278)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	e = f
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if j != 0 {
		goto O
	}
	Fn15841(m, g, 8987103, 276)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	e = 1
	goto d
O:
	Fn15848(m, g, 0, 8987103, 276)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = 1
	goto d
}
func Fn17301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var B, an, ao, ap, aq, C, D, ar, as, l, at, n, o, au, p, E int64
	var F, G, H, I, J, av, aw, K, L, ax, ay, az, aA, aB, aC, aD int64
	var N, O, P, aE, Q, R, aF, aG, S, aH, T, aI, aJ, U, V, aK int64
	var aL, aM, aN, aO, aP, aQ, aR int64
	var aS, b, W, aT, aU, aV, X, h, i, j, q, aW, aX, aY, r, Y int32
	var Z, s, d, e, c, aa, f, ab, aZ, ac, t, a0, u, a1, ad, a2 int32
	var v, k, a3, ae, a4, a5, a6, a7, w, a8, a9, ba, bb, g, af, ag int32
	var bc, ah, x, bd, ai, be, aj, bf, y, z, ak, bg, al, bh, bi, bj int32
	var bk, A, am int32
	B = 0
	aS = m.G0
	b = aS - 32
	m.G0 = b
	if uint32(l4) < 16 {
		goto b
	}
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	W = b + 16
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[aU].(func(*base.Module, int32, int32, int32))(m, W, W, aT)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if l4&15 != 0 {
		goto c
	}
	X = l4
d:
	if l5 != 0 {
		goto e
	}
	h = X
f:
	if 16 <= uint32(h) {
		goto g
	}
	d = l2
	e = l3
	c = h
	I = B
	J = B
h:
	if l5 != 0 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+24))
	N = 1
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	P = aD<<(uint(N)%64) | int64(uint64(O)>>63)
	aE = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P ^ aE
	w = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a8 < w {
		goto j
	}
	Q = 0
k:
	R = O<<(uint(N)%64) ^ Q
	aF = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R ^ aF
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[ba].(func(*base.Module, int32, int32, int32))(m, b, b, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	S = aG ^ R
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	T = aH ^ P
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	if c != 0 {
		goto l
	}
	U = S
	V = T
m:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = U ^ aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V ^ aL
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[bj].(func(*base.Module, int32, int32, int32))(m, b, b, bi)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)))
	aN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aM ^ aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO ^ aP
	A = e
n:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(A))) = aR
o:
	am = 0
p:
	m.G0 = b + 32
	return am
b:
	am = -1
	goto p
a:
	return 0
c:
	X = l4 - 16
	goto d
e:
	h = l4
	goto f
g:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	i = l2
	j = l3
	q = h
	C = aq
	D = ap
q:
	ar = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar ^ C
	as = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as ^ D
	aW = *(*int32)(unsafe.Add(a, uint32(l0)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[aX].(func(*base.Module, int32, int32, int32))(m, b, b, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	at = *(*int64)(unsafe.Add(a, uint32(b)))
	n = l ^ at
	*(*int64)(unsafe.Add(a, uint32(j))) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = o ^ au
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	if q == 16 {
		goto o
	}
	E = 1
	F = 63
	G = o<<(uint(E)%64) | int64(uint64(l)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = o>>(uint(F)%64)&135 ^ l<<(uint(E)%64)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	r = 16
	Y = i + r
	Z = j + r
	s = q - r
	if 15 < uint32(s) {
		i = Y
		j = Z
		q = s
		C = H
		D = G
		goto q
	}
	d = Y
	e = Z
	c = s
	I = n
	J = p
	goto h
i:
	if c != 0 {
		goto r
	}
	K = I
	L = J
s:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = K ^ ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L ^ ay
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.T0[a6].(func(*base.Module, int32, int32, int32))(m, b, b, a5)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = az ^ aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB ^ aC
	A = e - 16
	goto n
r:
	aa = 0
	if c != 1 {
		goto t
	}
	k = aa
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	ae = k + b
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(k+e))) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(a3)
v:
	av = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aw = *(*int64)(unsafe.Add(a, uint32(b)))
	K = aw
	L = av
	goto s
t:
	f = aa
w:
	ab = f + d
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	ac = f + e
	t = f + b
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aZ)
	u = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+u))))
	ad = t + u
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac+u))) = uint8(a2)
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a1)
	v = f + 2
	if c&14 != v {
		f = v
		goto w
	}
	if c&1 == 0 {
		goto v
	}
	k = v
	goto u
j:
	Q = 135
	goto k
l:
	if c != 1 {
		goto x
	}
	z = w
y:
	ak = z + 16
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d+ak))))
	al = z + b
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(e+ak))) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bg)
z:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(b)))
	U = aJ
	V = aI
	goto m
x:
	g = w
A:
	af = g + d
	ag = 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(af+ag))))
	ah = g + e
	x = g + b
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(ah+ag))) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(bc)
	ai = 17
	be = int32(*(*uint8)(unsafe.Add(a, uint32(af+ai))))
	aj = x + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	*(*uint8)(unsafe.Add(a, uint32(ah+ai))) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(be)
	y = g + 2
	if c&14 != y {
		g = y
		goto A
	}
	if c&1 == 0 {
		goto z
	}
	z = y
	goto y
}
func Fn17609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, ad, b, L, N, d, j, k, l, n, o, p, q, r, w, ae int32
	var af, ag, ah, ai, aj, x, ak, al, am, s, t, u, v, e, f, g int32
	var i, O, P, an, ao, ap, y, B, aq, ar, as, at, au, av, aw, ax int32
	var C, ay, az, D, E, Q, z, F, A, G, aA, H, aB, R, S, aC int32
	var T, aD, aE, aF, U, V, I, aG, aH, W, J, X, aI, aJ, Y, aK int32
	var Z, aL, aM, aa, ab, aN, aO, aP, K, aQ, c int32
	var ac, aR, aS int64
	h = 0
	ad = m.G0
	b = ad - 80
	m.G0 = b
	if l0 == h {
		c = h
		goto b
	}
	L = 1
	if l1 == 0 {
		c = L
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	if N == 0 {
		c = L
		goto b
	}
	d = l1
	j = 0
	k = N
	l = h
	n = h
	o = h
	p = h
	q = h
	r = h
	w = h
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch ae - 99 {
	case 0:
		goto l
	default:
		s = j
		t = l
		u = n
		v = o
		e = p
		f = q
		g = r
		i = w
	case 3:
		goto m
	case 13:
		goto n
	case 16:
		goto o
	case 21:
		goto p
	}
c:
	O = d + 20
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P != 0 {
		d = O
		j = s
		k = P
		l = t
		n = u
		o = v
		p = e
		q = f
		r = g
		w = i
		goto k
	}
	if i == 0 {
		goto f
	}
	an = Fn15912(m, i, b+8)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto q
	}
r:
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8973925, 309, 8529739)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 103, C, C)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = C
b:
	m.G0 = b + 80
	return c
d:
	Fn14959(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14960(m, 8963670, x, 8612046)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	c = 0
	goto b
s:
	if o == 0 {
		s = j
		t = l
		u = n
		v = d
		e = p
		f = q
		g = r
		i = d
		goto c
	}
	x = 92
	goto d
e:
	s = j
	t = l
	u = n
	v = o
	e = p
	f = q
	g = r
	i = w
	goto c
p:
	aj = Fn27948(m, 8685916, k+1)
	a = m.M
	if aj == 0 {
		goto s
	}
	goto e
o:
	ai = Fn27948(m, 8774342, k+1)
	a = m.M
	if ai != 0 {
		goto e
	}
	if o == 0 {
		s = j
		t = l
		u = n
		v = d
		e = p
		f = q
		g = r
		i = d
		goto c
	}
	x = 81
	goto d
n:
	ah = Fn27948(m, 8549525, k+1)
	a = m.M
	if ah != 0 {
		goto e
	}
	if n == 0 {
		s = j
		t = l
		u = d
		v = o
		e = p
		f = q
		g = d
		i = w
		goto c
	}
	x = 70
	goto d
m:
	ag = Fn27948(m, 8824620, k+1)
	a = m.M
	if ag != 0 {
		goto e
	}
	if l == 0 {
		s = j
		t = d
		u = n
		v = o
		e = p
		f = d
		g = r
		i = w
		goto c
	}
	x = 59
	goto d
l:
	af = Fn27948(m, 8655880, k+1)
	a = m.M
	if af != 0 {
		goto e
	}
	if j == 0 {
		s = d
		t = l
		u = n
		v = o
		e = d
		f = q
		g = r
		i = w
		goto c
	}
	x = 48
	goto d
a:
	return 0
f:
	if f == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if az != 4 {
		goto t
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if E == D {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	switch Q - 75 {
	case 0:
		z = 23640444
		F = 9128458
		goto h
	case 1, 2, 3, 4, 6, 7, 8:
		goto i
	case 5:
		goto u
	case 9:
		goto v
	default:
	}
	if Q != 0 {
		goto i
	}
g:
	if e == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aF != 4 {
		goto w
	}
	U = l0 + 540
	V = l0 + 20
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+540))
	if aG != 0 {
		goto x
	}
y:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = W
	if I == W {
		goto j
	}
	J = Fn27955(m, I)
	a = m.M
	if J == 0 {
		goto j
	}
	X = 0
	if 511 < uint32(J) {
		c = X
		goto b
	}
	aI = Fn17605(m, V, U, I, J)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI == 0 {
		c = X
		goto b
	}
j:
	Y = 1
	if g == 0 {
		c = Y
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aK != 4 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, aL, 8973925, 286)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	if Z == aa {
		c = Y
		goto b
	}
	ab = Fn15852(m, Z, 8973925, 289)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	c = base.B2i32(ab != 0)
	goto b
q:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	y = b + 32
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(y))) = 8685915
	B = b + 12
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(B))) = ac
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	aR = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aS
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+548)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if as == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	au = Fn15027(m, at, b+32)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		goto f
	}
	goto r
i:
	Fn14959(m)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn14960(m, 8973925, 317, 8529739)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	K = 0
	Fn14961(m, 57, 258, K, K)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	c = K
	goto b
t:
	c = 0
	goto b
h:
	A = F
	G = E
A:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	H = Fn15801(m, aA)
	a = m.M
	aB = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	R = Fn15801(m, aB)
	a = m.M
	if H != R {
		T = R
		goto B
	}
	S = 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC != 0 {
		A = A + S
		G = G + S
		goto A
	}
	T = H
B:
	if H-T != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aE
	goto g
u:
	z = 23640468
	F = 8740306
	goto h
v:
	z = 23640456
	F = 8740334
	goto h
w:
	c = 0
	goto b
x:
	Fn15844(m, V, 516)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto y
z:
	c = 0
	goto b
}
func Fn19010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, Y, N, Q, d, b, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, Z, aa, ab, ac, ad, ae, af, R, S, ag, O, T int32
	var ah, U, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, I, at, au int32
	var av, A, B, C, D, E, F, G, e, f, g, h, i, j, k, V int32
	var W, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, J, K, L, aM, P, aN, aO, aP, aQ, X, aR, aS, aT, aU, aV int32
	var aW, H int32
	c = 0
	Y = m.G0
	N = Y - 16
	m.G0 = N
	if l0 == c {
		H = c
		goto d
	}
	if l1 == 0 {
		J = c
		K = c
		L = c
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 0 {
		J = c
		K = c
		L = c
		goto f
	}
	d = l1
	b = Q
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
	s = c
	t = c
	u = c
	v = c
	w = c
	x = c
	y = c
	z = c
k:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Z - 98 {
	case 0:
		goto l
	default:
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
	case 11:
		goto m
	case 14:
		goto n
	case 17:
		goto o
	}
b:
	V = d + 20
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		d = V
		b = W
		l = A
		n = B
		o = C
		p = D
		q = E
		r = F
		s = G
		t = e
		u = f
		v = g
		w = h
		x = i
		y = j
		z = k
		goto k
	}
	if e == 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ay = Fn15914(m, e, ax<<1<<3)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	if ay != 0 {
		goto i
	}
	H = 0
d:
	m.G0 = N + 16
	return H
f:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aM != 0 {
		goto p
	}
	P = 0
q:
	if P == 0 {
		goto g
	}
	if K == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aP = Fn15929(m, K, P, aO<<2)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto c
	}
	if aP != 0 {
		goto g
	}
	H = 0
	goto d
a:
	A = l
	B = n
	C = o
	D = p
	E = q
	F = r
	G = s
	e = t
	f = u
	g = v
	h = w
	i = x
	j = y
	k = z
	goto b
e:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto c
	}
	Fn14960(m, 8964595, I, 8614735)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	Fn14961(m, 57, 252, 8908320, N)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	H = 0
	goto d
o:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ai != 101 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aj != 99 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ak != 117 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al != 114 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if am != 105 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if an != 116 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if ao != 121 {
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ap != 45 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	switch aq - 98 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	}
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch af - 114 {
	case 0:
		goto t
	default:
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	case 3:
		goto u
	}
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ab != 97 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch ac - 110 {
	case 0:
		goto v
	default:
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	case 10:
		goto w
	}
l:
	aa = Fn27948(m, 8507876, b+1)
	a = m.M
	if aa != 0 {
		goto a
	}
	if l == 0 {
		A = d
		B = n
		C = o
		D = p
		E = q
		F = r
		G = s
		e = d
		f = u
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	}
	I = 114
	goto e
w:
	ae = Fn27948(m, 8773032, b+3)
	a = m.M
	if ae != 0 {
		goto a
	}
	if q == 0 {
		A = l
		B = n
		C = o
		D = p
		E = d
		F = r
		G = s
		e = t
		f = u
		g = d
		h = w
		i = x
		j = y
		k = z
		goto b
	}
	I = 144
	goto e
v:
	ad = Fn27948(m, 8445162, b+3)
	a = m.M
	if ad != 0 {
		goto a
	}
	if r == 0 {
		A = l
		B = n
		C = o
		D = p
		E = q
		F = d
		G = s
		e = t
		f = d
		g = v
		h = w
		i = x
		j = y
		k = z
		goto b
	}
	I = 133
	goto e
u:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T != 98 {
		goto x
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	U = ah
y:
	if U != 0 {
		goto a
	}
	if p == 0 {
		A = l
		B = n
		C = o
		D = d
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = d
		j = y
		k = z
		goto b
	}
	I = 172
	goto e
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if R != 105 {
		goto z
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if S != 118 {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	O = ag
j:
	if O != 0 {
		goto a
	}
	if s == 0 {
		A = l
		B = n
		C = o
		D = p
		E = q
		F = r
		G = d
		e = t
		f = u
		g = v
		h = d
		i = x
		j = y
		k = z
		goto b
	}
	I = 161
	goto e
z:
	O = 105 - R
	goto j
A:
	O = 118 - S
	goto j
x:
	U = 98 - T
	goto y
s:
	as = Fn27948(m, 8398961, b+10)
	a = m.M
	if as != 0 {
		goto a
	}
	if n == 0 {
		A = l
		B = d
		C = o
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = y
		k = d
		goto b
	}
	I = 231
	goto e
r:
	ar = Fn27948(m, 8507876, b+10)
	a = m.M
	if ar != 0 {
		goto a
	}
	if o == 0 {
		A = l
		B = n
		C = d
		D = p
		E = q
		F = r
		G = s
		e = t
		f = u
		g = v
		h = w
		i = x
		j = d
		k = z
		goto b
	}
	I = 220
	goto e
c:
	return 0
i:
	if j == 0 {
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = Fn15914(m, j, aB<<3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto c
	}
	if aC == 0 {
		H = 0
		goto d
	}
B:
	if g == 0 {
		goto C
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+48))
	aG = Fn15914(m, g, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto c
	}
	if aG == 0 {
		H = 0
		goto d
	}
C:
	if k == 0 {
		J = f
		K = h
		L = i
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+40))
	aK = Fn15909(m, k, aJ)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto c
	}
	if aK != 0 {
		J = f
		K = h
		L = i
		goto f
	}
	H = 0
	goto d
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if X == 0 {
		goto h
	}
	if L == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = Fn15929(m, L, X, aS<<1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto c
	}
	if aT != 0 {
		goto h
	}
	H = 0
	goto d
p:
	P = l0
	goto q
h:
	if J == 0 {
		goto D
	}
	aV = Fn15927(m, J, 9355702)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto c
	}
	if aV == 0 {
		H = 0
		goto d
	}
D:
	H = 1
	goto d
}
func Fn19952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, e, ar, b, h, as, at, B, k, au, av, C, aw, d, D, E int32
	var ax, ay, F, az, G, aA, aB, aC, H, I, J, K, aD, L, aE, aF int32
	var aG, q, N, f, O, P, r, s, t, aH, Q, u, aI, aJ, R, aK int32
	var v, aL, w, i, aM, l, aN, aO, S, aP, T, U, V, W, aQ, X int32
	var Y, x, Z, aa, aR, ab, y, c, ac, ad, aS, ae, af, ag, ah, ai int32
	var aT, aj, z, ak, aU, A, n, aV, al, am, o, g, aW, aX, aY, aZ int32
	var a0, a1, an, a2, a3, a4, a5, ao, a6, p, a7, ap, a8, a9, ba, bb int32
	var j int32
	aq = m.G0
	e = aq - 32
	m.G0 = e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ar != 2 {
		j = 0
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if as == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != 0 {
		goto h
	}
i:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if aw != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 2 <= uint32(d) {
		goto j
	}
	I = 0
k:
	if I != d {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 77455
	*(*int32)(unsafe.Add(a, uint32(e))) = 8645452
	L = 11
	Fn19851(m, L, 9005116, e)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	j = L
b:
	m.G0 = e + 32
	return j
c:
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if a8 != 0 {
		goto n
	}
o:
	ba = Fn19949(m, ap, l1, 0)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	j = ba
	goto b
h:
	k = B
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	av = au & 251
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(av)
	C = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if C != 0 {
		k = C
		goto p
	}
	goto i
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+56))
	q = *(*int32)(unsafe.Add(a, uint32(aG)+36))
	N = 8
	f = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(N)%32)) ^ base.I32_rotr(q, N)
	O = *(*int32)(unsafe.Add(a, uint32(h)+264))
	if O != 0 {
		goto r
	}
	w = J
	i = f
s:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = base.I32_div_u_s(aM, int32(5))
	if uint32(d) <= 1 {
		goto t
	}
	S = 2
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = base.I32_div_u_s(w, aP)
	U = d - S
	V = 1
	W = l + V
	aQ = base.I32_rem_u_s(U, W)
	X = U - aQ
	if T == X+V {
		goto u
	}
	Y = S
v:
	x = T
	Z = W
	aa = Y + X
w:
	aR = base.I32_div_u_s(aa+(l+(i-d)), l)
	ab = d - (i + aR)
	y = x + 1
	c = ab - base.B2i32(uint32(y) < uint32(d))&base.B2i32(uint32(ab) < uint32(y))
e:
	if 2 <= uint32(c) {
		goto x
	}
	ag = 0
y:
	ah = c - 1
	if ag == c {
		c = ah
		goto e
	}
	if c == y {
		c = ah
		goto e
	}
	if uint32(d) < uint32(c) {
		goto z
	}
	if uint32(d) <= uint32(c) {
		o = 1
		g = 0
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aj != 0 {
		goto A
	}
B:
	A = d
C:
	n = Fn19969(m, b, c, A, base.B2i32(i == f))
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	al = base.B2i32(n == 0)
	am = A - 1
	if uint32(am) <= uint32(c) {
		o = al
		g = n
		goto d
	}
	if n == 0 {
		A = am
		goto C
	}
	o = al
	g = n
d:
	if (o^1)&base.B2i32(g != 101) != 0 {
		p = g
		goto f
	}
	if f == 0 {
		p = g
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	aY = Fn19956(m, aX)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if i == f {
		goto D
	}
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+56))
	ao = 8
	*(*int32)(unsafe.Add(a, uint32(a5)+28)) = int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(ao)%32)) ^ base.I32_rotr(c, ao)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a6)
	p = aY
f:
	if p == 0 {
		goto c
	}
	Fn19970(m, at)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	j = p
	goto b
j:
	D = 2
	E = d - D
	ax = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay = base.I32_div_u_s(ax, int32(5))
	F = 1
	az = base.I32_rem_u_s(E, ay+F)
	G = E - az
	aA = *(*int32)(unsafe.Add(a, _consts[61]))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aC = base.I32_div_u_s(aA, aB)
	if G+F == aC {
		goto F
	}
	H = D
G:
	I = H + G
	goto k
F:
	H = 3
	goto G
l:
	J = *(*int32)(unsafe.Add(a, _consts[61]))
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = base.I32_div_u_s(J, K)
	if d != aD+1 {
		goto q
	}
	goto m
a:
	return 0
r:
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	r = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if r <= 0 {
		goto H
	}
	s = P + 4
	t = 0
I:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if aH == l0 {
		u = t
		goto g
	}
	Q = t + 1
	if r != Q {
		s = s + 16
		t = Q
		goto I
	}
	u = r
g:
	aI = *(*int32)(unsafe.Add(a, uint32(h)+256))
	aJ = *(*int32)(unsafe.Add(a, uint32(P+u<<4)))
	R = m.T0[O].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, aI, aJ, d, f, K)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if uint32(R) < uint32(f) {
		goto J
	}
	v = f
K:
	if v == 0 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, _consts[61]))
	w = aL
	i = v
	goto s
H:
	u = 0
	goto g
J:
	v = R
	goto K
t:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aO = base.I32_div_u_s(w, aN)
	x = aO
	Z = l + 1
	aa = 0
	goto w
u:
	Y = 3
	goto v
x:
	ac = 2
	ad = c - ac
	aS = base.I32_rem_u_s(ad, Z)
	ae = ad - aS
	if ae+1 == x {
		goto L
	}
	af = ac
M:
	ag = af + ae
	goto y
L:
	af = 3
	goto M
z:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 77482
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 8645452
	ai = 11
	Fn19851(m, ai, 9005116, e+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	j = ai
	goto b
A:
	z = 0
	ak = Fn19968(m, aj, z, z)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if ak != 0 {
		o = z
		g = ak
		goto d
	}
	goto B
D:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+56))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = an
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+56))
	*(*int32)(unsafe.Add(a, uint32(a3)+36)) = an
	goto E
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = a9
	goto o
}
func Fn20794(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, aG, aH, o, z, Y, aI, aJ, aK, aL, c, e, p, aM, aN, Z int32
	var aO, aP, aQ, b, k, aa, ab, aR, aS, aT, aU, f, ac, A, ad, ae int32
	var af, aV, ag, B, ah, ai, C, D, aj, aW, aX, aY, q, aZ, a0, a1 int32
	var ak, g, E, al, a2, am, F, a3, r, an, a4, l, G, H, a5, ao int32
	var s, t, I, J, ap, n, a6, K, L, N, aq, ar, as, O, at, P int32
	var au, av, aw, ax, h, d, u, Q, R, ay, v, S, a7, T, U, V int32
	var az, aA, aB, W, aC, X, aD, aE, i, j, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, w, x, bi, bj int32
	var aF, bk int64
	_, _, _ = aX, bc, be
	y = 0
	aG = m.G0
	m.G0 = aG - 32
	aH = m.G0
	if aH < y {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(o)+16)))
	if int64(1)<<(uint(base.I64_extend_i32_u(z))%64)&-6148914691236517206 != 0 {
		goto a
	}
	Y = 514
	if z&Y != Y {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+18)))
	if aI != 1 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = aJ
m:
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if p&2 == 0 {
		goto g
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aM != 1 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = aN
c:
	if l1 == 1 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k == 0 {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ab = 514
	if aa&ab != ab {
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aR != 1 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = aS
o:
	if f == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ac == 0 {
		goto p
	}
	A = f
	ad = ac
	ae = 0
q:
	if uint32(ad&255) < 192 {
		goto r
	}
	ag = A
s:
	B = ag + 1
	ah = int32(*(*int8)(unsafe.Add(a, uint32(B))))
	if ah < -64 {
		ag = B
		goto s
	}
	ai = B
	C = ah
t:
	D = ae + 1
	if C&255 != 0 {
		A = ai
		ad = C
		ae = D
		goto q
	}
	aF = base.I64_extend_i32_u(D) << 3
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	bk = int64(*(*int32)(unsafe.Add(a, uint32(aW)+120)))
	if bk < aF {
		goto u
	}
	q = Fn19863(m, aF)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	if q == 0 {
		goto v
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a1 == 0 {
		goto w
	}
	ak = q + D<<2
	g = f
	E = y
x:
	al = E << 2
	*(*int32)(unsafe.Add(a, uint32(q+al))) = g
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(a2) < 192 {
		goto y
	}
	am = g
z:
	F = am + 1
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if a3 < -64 {
		am = F
		goto z
	}
	r = F
A:
	*(*int32)(unsafe.Add(a, uint32(al+ak))) = r - g
	an = E + 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a4 != 0 {
		g = r
		E = an
		goto x
	}
	l = q
	G = an
	H = ak
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if ao&1 == 0 {
		h = b
		d = c
		goto i
	}
	if b == 0 {
		h = b
		d = c
		goto i
	}
	s = b
	t = c
C:
	I = H
	J = l
	ap = G
D:
	n = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(n) <= uint32(s) {
		goto E
	}
F:
	au = 4
	av = ap - 1
	if av != 0 {
		I = I + au
		J = J + au
		ap = av
		goto D
	}
	h = s
	d = t
i:
	if ao&2 == 0 {
		goto G
	}
	if h == 0 {
		goto H
	}
	u = h
I:
	Q = H
	R = l
	ay = G
J:
	v = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(v) <= uint32(u) {
		goto K
	}
L:
	aD = 4
	aE = ay - 1
	if aE != 0 {
		Q = Q + aD
		R = R + aD
		ay = aE
		goto J
	}
	i = u
	j = d
d:
	if l1 == 1 {
		w = i
		x = j
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[62]))
	if a8 != 0 {
		goto M
	}
N:
	bg = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[bg].(func(*base.Module, int32))(m, l)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto b
	}
	w = i
	x = j
e:
	Fn19995(m, l0, x, w, 1, -1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
a:
	bj = m.G0
	m.G0 = bj + 32
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if z&1 != 0 {
		goto a
	}
	aK = Fn19870(m, o, 1)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		c = aK
		goto m
	}
b:
	return
g:
	if p&16 != 0 {
		goto O
	}
	if p&1 != 0 {
		b = 0
		goto c
	}
	aP = Fn19987(m, e, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	b = aP
	goto c
O:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p&1024 == 0 {
		b = Z
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	b = aO + Z
	goto c
n:
	l = 23786036
	G = 1
	H = 23786032
	goto B
h:
	if aa&1 != 0 {
		goto a
	}
	aT = Fn19870(m, k, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	f = aT
	goto o
p:
	w = b
	x = c
	goto e
r:
	af = A + 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ai = af
	C = aV
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	aX = Fn19921(m, aj, 8765921, -1, 1, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	goto a
v:
	Fn19997(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto b
	}
	goto a
w:
	w = b
	x = c
	goto e
y:
	r = g + 1
	goto A
P:
	i = y
	j = aw
	goto d
Q:
	aw = n + t
	ax = s - n
	if ax != 0 {
		s = ax
		t = aw
		goto C
	}
	goto P
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 0
	if n == K {
		P = K
		goto j
	}
	L = t
	N = a6
	aq = n
R:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ar == as {
		goto S
	}
	P = ar - as
j:
	if P == 0 {
		goto Q
	}
	goto F
S:
	O = 1
	at = aq - O
	if at != 0 {
		L = L + O
		N = N + O
		aq = at
		goto R
	}
	P = K
	goto j
G:
	i = h
	j = d
	goto d
H:
	i = h
	j = d
	goto d
T:
	i = 0
	j = d
	goto d
U:
	if S != 0 {
		u = S
		goto I
	}
	goto T
K:
	S = u - v
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	T = 0
	if v == T {
		X = T
		goto k
	}
	U = d + S
	V = a7
	az = v
V:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aA == aB {
		goto W
	}
	X = aA - aB
k:
	if X == 0 {
		goto U
	}
	goto L
W:
	W = 1
	aC = az - W
	if aC != 0 {
		U = U + W
		V = V + W
		az = aC
		goto V
	}
	X = T
	goto k
M:
	a9 = *(*int32)(unsafe.Add(a, _consts[64]))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto b
	}
	bc = 25702016
	bd = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = bd - ba
	be = 25702052
	bf = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = bf - 1
	goto N
}
func Fn20826(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, i, aq, ar, P, Q, as, at, au, av, j, e, r, aw, ax, R int32
	var ay, az, aA, b, k, S, T, aB, aC, aD, aE, l, aF, aG, f, s int32
	var aH, aI, U, aJ, aK, aL, c, n, V, W, aM, aN, aO, aP, x, g int32
	var t, aQ, aR, X, aS, aT, aU, d, Y, aV, aW, aX, aY, y, aZ, a0 int32
	var z, Z, h, u, o, p, aa, ab, a1, A, B, C, ac, ad, ae, D int32
	var af, E, a2, a3, a4, F, ag, a5, a6, a7, ah, G, ai, H, I, aj int32
	var J, ak, v, K, L, N, al, a8, a9 int32
	var am, w, ba, q, an, ao, ap int64
	_, _ = aX, a3
	O = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == O {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+20))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	Q = 514
	if P&Q != Q {
		goto f
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	if as != 1 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = at
o:
	if j == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if r&2 == 0 {
		goto g
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if aw != 1 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = ax
c:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k == 0 {
		goto b
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	T = 514
	if S&T != T {
		goto h
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if aB != 1 {
		goto h
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	l = aC
p:
	if l == 0 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aF == 0 {
		goto q
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if s&2 == 0 {
		goto i
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aH != 1 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c = aI
d:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto b
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(n)+16)))
	W = 514
	if V&W != W {
		goto j
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(n)+18)))
	if aM != 1 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	x = aN
r:
	if x == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	if t&2 == 0 {
		goto k
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if aQ != 1 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d = aR
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	aV = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+120))
	if aW <= b {
		goto s
	}
	am = base.I64_extend_i32_s(b + 1)
	y = Fn19863(m, am)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if y == 0 {
		goto t
	}
	z = 0
	Z = b - c
	if Z < z {
		goto u
	}
	h = y
	u = z
	o = 0
	w = am
	p = O
v:
	aa = u + j
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ab == a1 {
		goto w
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(h+o))) = uint8(ab)
	H = h
	I = o + 1
	ap = w
	aj = p
	J = u
y:
	ak = J + 1
	if J < Z {
		h = H
		u = ak
		o = I
		w = ap
		p = aj
		goto v
	}
	v = H
	K = ak
	L = I
z:
	N = b - K
	if N != 0 {
		goto A
	}
B:
	al = L + N
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(v+al))) = uint8(a8)
	Fn19995(m, l0, v, al, 1, 14029)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
b:
	return
f:
	if P&1 != 0 {
		goto b
	}
	au = Fn19870(m, i, 1)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		j = au
		goto o
	}
a:
	return
g:
	if r&16 != 0 {
		goto C
	}
	if r&1 != 0 {
		b = 0
		goto c
	}
	az = Fn19987(m, e, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	b = az
	goto c
C:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if r&1024 == 0 {
		b = R
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	b = ay + R
	goto c
h:
	if S&1 != 0 {
		goto b
	}
	aD = Fn19870(m, k, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	l = aD
	goto p
q:
	Fn19995(m, l0, j, b, 1, -1)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return
i:
	if s&16 != 0 {
		goto D
	}
	if s&1 != 0 {
		c = 0
		goto d
	}
	aK = Fn19987(m, f, 1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	c = aK
	goto d
D:
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s&1024 == 0 {
		c = U
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	c = aJ + U
	goto d
j:
	if V&1 != 0 {
		goto b
	}
	aO = Fn19870(m, n, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	x = aO
	goto r
k:
	if t&16 != 0 {
		goto E
	}
	if t&1 != 0 {
		d = 0
		goto e
	}
	aT = Fn19987(m, g, 1)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	d = aT
	goto e
E:
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t&1024 == 0 {
		d = X
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	d = aS + X
	goto e
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	aX = Fn19921(m, Y, 8765921, -1, 1, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	return
t:
	Fn19997(m, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	return
u:
	v = y
	K = z
	L = 0
	goto z
F:
	if d <= c {
		an = w
		ah = p
		goto l
	}
	ba = int64(*(*int32)(unsafe.Add(a, uint32(ar)+120)))
	q = w + base.I64_extend_i32_u(d-c)
	if ba < q-1 {
		goto G
	}
	F = p + 1
	if p&F != 0 {
		an = q
		ah = F
		goto l
	}
	ag = Fn19865(m, h, base.I64_extend32_s(q)+(q+base.I64_extend_i32_s(b^-1)))
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if ag != 0 {
		G = ag
		ao = q
		ai = F
		goto m
	}
	Fn19997(m, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
H:
	Fn19864(m, h)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
w:
	A = 0
	if c == A {
		E = A
		goto n
	}
	B = aa
	C = l
	ac = c
I:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ad == ae {
		goto J
	}
	E = ad - ae
n:
	if E == 0 {
		goto F
	}
	goto x
J:
	D = 1
	af = ac - D
	if af != 0 {
		B = B + D
		C = C + D
		ac = af
		goto I
	}
	E = A
	goto n
m:
	if d != 0 {
		goto K
	}
L:
	H = G
	I = o + d
	ap = ao
	aj = ai
	J = u + (c - 1)
	goto y
l:
	G = h
	ao = an
	ai = ah
	goto m
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a3 = Fn19921(m, a2, 8765921, -1, 1, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto H
K:
	base.MemoryCopy(m, o+G, x, d)
	goto L
A:
	base.MemoryCopy(m, v+L, K+j, N)
	goto B
}
func Fn21064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, ae, j, af, G, H, ag, f, ah, ai, b, aj, ak, al, I, k int32
	var J, l, q, r, n, K, am, L, s, N, O, t, an, u, ao, o int32
	var P, v, w, x, Q, ap, aq, R, S, g, ar, as, c, at, au, T int32
	var av, d, aw, U, y, z, A, V, W, e, B, X, p, Y, ax, Z int32
	var C, h, aa, ab, ac, ad, i, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, D, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, E int32
	var aS, aT int64
	_, _, _, _ = aC, aE, aM, aO
	F = 0
	ae = m.G0
	j = ae - 16
	m.G0 = j
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if af != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H < 0 {
		goto n
	}
	f = H
o:
	ah = Fn19861(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
c:
	D = 0
	if l1 == D {
		E = D
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, _consts[62]))
	if aI != 0 {
		goto r
	}
s:
	aQ = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[aQ].(func(*base.Module, int32))(m, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	E = D
d:
	m.G0 = j + 16
	return E
n:
	ag = Fn27955(m, G)
	a = m.M
	f = ag
	goto o
t:
	if f != 0 {
		goto u
	}
v:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(f+b))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch k - 34 {
	case 0, 5:
		goto e
	case 1, 2, 3, 4:
		goto f
	default:
	}
	switch k - 91 {
	case 0, 5:
		goto e
	default:
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if u <= 0 {
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)+20))
	o = 0
x:
	P = *(*int32)(unsafe.Add(a, uint32(ao+o<<2)))
	if P == 0 {
		goto g
	}
	v = P
	w = b
y:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == Q {
		goto z
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[67]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[67]))))
	if ap != aq {
		goto g
	}
A:
	R = 1
	v = v + R
	w = w + R
	goto y
a:
	return 0
p:
	b = Fn19863(m, base.I64_extend_i32_s(f)+1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if b != 0 {
		goto t
	}
	goto q
u:
	base.MemoryCopy(m, b, G, f)
	goto v
e:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if J == 0 {
		t = F
		goto h
	}
	if k == 91 {
		goto B
	}
	l = k
C:
	q = J
	r = 1
	n = F
D:
	K = r + 1
	if l != q&255 {
		goto E
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+K))))
	if am != l {
		t = n
		goto h
	}
	L = l
	s = r + 2
F:
	*(*uint8)(unsafe.Add(a, uint32(n+b))) = uint8(L)
	N = n + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
	if O != 0 {
		q = O
		r = s
		n = N
		goto D
	}
	t = N
h:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(t+b))) = uint8(an)
	goto f
B:
	l = 93
	goto C
E:
	L = q
	s = K
	goto F
b:
	ay = *(*int32)(unsafe.Add(a, _consts[62]))
	if ay != 0 {
		goto G
	}
H:
	aG = *(*int32)(unsafe.Add(a, _consts[63]))
	m.T0[aG].(func(*base.Module, int32))(m, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if i != 0 {
		E = i
		goto d
	}
	goto c
i:
	at = Fn19861(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	i = 0
	goto b
K:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = as
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	Fn21061(m, l0, 8572698, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	i = 0
	goto b
k:
	if g == u {
		goto j
	}
	if l1 != 0 {
		goto K
	}
	c = 0
	goto i
w:
	g = 0
	goto k
g:
	S = o + 1
	if S != u {
		o = S
		goto x
	}
	goto j
z:
	if x == 0 {
		g = o
		goto k
	}
	goto A
L:
	U = d + 4
	y = 0
	if c <= y {
		e = y
		goto l
	}
	z = U
	A = y
M:
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if V == g {
		i = d
		goto b
	}
	if g < V {
		e = A
		goto l
	}
	W = A + 1
	if c != W {
		z = z + 4
		A = W
		goto M
	}
	e = c
l:
	if c <= e {
		goto m
	}
	B = (c - e) & 3
	if B != 0 {
		goto N
	}
	C = c
O:
	if 4294967292 < uint32(e-c) {
		goto m
	}
	h = C<<2 + d + 4
	aa = C
P:
	ab = 4
	aS = *(*int64)(unsafe.Add(a, uint32(h-8)))
	*(*int64)(unsafe.Add(a, uint32(h-ab))) = aS
	ac = h - 16
	aT = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(h-12))) = aT
	ad = aa - ab
	if e < ad {
		h = ac
		aa = ad
		goto P
	}
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(U+e<<2))) = g
	i = d
	goto b
I:
	T = 3
	av = base.I32_div_s(c+T, int32(2))
	d = Fn19865(m, l1, base.I64_extend_i32_u(av<<(uint(T)%32)))
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if d != 0 {
		goto L
	}
	goto J
N:
	X = B
	p = d + c<<2
Q:
	Y = 4
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p+Y))) = ax
	Z = X - 1
	if Z != 0 {
		X = Z
		p = p - Y
		goto Q
	}
	C = c - B
	goto O
G:
	az = *(*int32)(unsafe.Add(a, _consts[64]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 25702016
	aD = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = aD - aA
	aE = 25702052
	aF = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = aF - 1
	goto H
r:
	aJ = *(*int32)(unsafe.Add(a, _consts[64]))
	aK = m.T0[aJ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = 25702016
	aN = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, _consts[65])) = aN - aK
	aO = 25702052
	aP = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = aP - 1
	goto s
}
func Fn21219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, aq, c, j, G, H, i, I, J, o, ar, K, as, L, at, N int32
	var au, p, u, O, P, v, Q, R, av, w, S, T, aw, x, f, g int32
	var k, l, y, U, V, ax, z, W, d, X, h, Y, A, Z, aa, q int32
	var ab, ac, ad, r, ae, B, s, ay, az, af, ag, aA, ah, C, ai, aj int32
	var aB, aC, ak, al, am, aD, b, an, aE, aF, D, E, aG, t, aH, F int32
	var n, ao, aI, aJ, aK, ap int64
	e = 0
	n = 0
	aq = m.G0
	c = aq - 48
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(e)
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= e {
		goto g
	}
	G = j & 3
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 4 <= uint32(j) {
		goto h
	}
	O = e
	P = e
i:
	v = P*12 + H + 4
	Q = O
	R = G
j:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if av == 64 {
		goto k
	}
	w = Q
l:
	S = R - 1
	if S != 0 {
		v = v + 12
		Q = w
		R = S
		goto j
	}
	T = w
m:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = 0
	f = aw
	g = e
	k = x
	l = x
	y = x
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if T == 0 {
		goto o
	}
	if U&255 == 0 {
		b = g
		goto a
	}
p:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B <= 0 {
		af = B
		goto c
	}
	s = B
q:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(ay) < uint32(s) {
		af = s
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	ah = s
	C = az
r:
	if base.I32_popcnt(C) != 1 {
		b = g
		goto a
	}
	ai = base.I32_ctz(C) - 1
	if 5 < uint32(ai) {
		b = g
		goto a
	}
	aj = g + c
	aB = ah + 47
	*(*uint8)(unsafe.Add(a, uint32(aj+1))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = aC + l
	al = 2
	am = g + al
	aD = base.I32_div_s(am, al)
	*(*int32)(unsafe.Add(a, uint32(ak))) = aD
	ao = base.I64_extend_i32_u(ai << 3)
	aI = int64(base.Ui64(int64(77259000137025)) >> (uint(ao) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(aI)
	aJ = int64(base.Ui64(int64(1103806660608)) >> (uint(ao) % 64))
	*(*uint8)(unsafe.Add(a, uint32(ak+4))) = uint8(aJ)
	b = am
a:
	an = k + 1
	if an < j {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
	if b <= 0 {
		t = b
		goto b
	}
	aE = Fn19861(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto d
	}
	if aE != 0 {
		goto u
	}
	D = b + 1
	E = Fn19863(m, base.I64_extend_i32_u(D))
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = E
	if E == 0 {
		F = 7
		goto e
	}
	if D == 0 {
		t = b
		goto b
	}
	base.MemoryCopy(m, E, c, D)
	t = b
b:
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	aH = base.I32_div_s(t, int32(2))
	ap = aK >> (uint(base.I64_extend_i32_u(aH)) % 64)
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ap
	*(*float64)(unsafe.Add(a, uint32(l1)+40)) = base.F64_mul(base.F64_convert_i64_s(ap), float64(6))
v:
	F = 0
e:
	m.G0 = c + 48
	return F
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 2
	t = e
	goto b
h:
	i = H + 40
	I = e
	J = e
w:
	o = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i-36))))
	if ar == 64 {
		goto x
	}
	K = I
y:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i-24))))
	if as == 64 {
		goto z
	}
	L = K
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i-12))))
	if at == 64 {
		goto B
	}
	N = L
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if au == 64 {
		goto D
	}
	p = N
E:
	u = J + 4
	if j&2147483644 != u {
		i = i + 48
		I = p
		J = u
		goto w
	}
	if G == 0 {
		T = p
		goto m
	}
	O = p
	P = u
	goto i
x:
	K = o
	goto y
z:
	L = o
	goto A
B:
	N = o
	goto C
D:
	p = o
	goto E
k:
	w = 1
	goto l
c:
	ag = 64
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if aA != ag {
		b = g
		goto a
	}
	ah = af
	C = ag
	goto r
o:
	if U&255 == 0 {
		b = g
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < V {
		s = V
		goto q
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	if ax != 2 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l == 0 {
		goto f
	}
	W = 0
	if 4 <= uint32(k) {
		goto F
	}
	Z = W
G:
	aa = 3
	q = z + Z<<(uint(aa)%32)
	ab = y & aa
H:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	*(*uint8)(unsafe.Add(a, uint32(q+4))) = uint8(ac)
	ad = ab - 1
	if ad != 0 {
		q = q + 8
		ab = ad
		goto H
	}
f:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4629137466983448576
	ae = z + l
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	*(*uint8)(unsafe.Add(a, uint32(ae+4))) = uint8(r)
	goto v
F:
	d = z
	X = W
I:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*uint8)(unsafe.Add(a, uint32(d+28))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d+24))) = h
	*(*uint8)(unsafe.Add(a, uint32(d+20))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d+16))) = h
	*(*uint8)(unsafe.Add(a, uint32(d+12))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	Y = 4
	*(*uint8)(unsafe.Add(a, uint32(d+Y))) = uint8(h)
	A = X + Y
	if k&-4 != A {
		d = d + 32
		X = A
		goto I
	}
	if k&3 == 0 {
		goto f
	}
	Z = A
	goto G
s:
	if b < 40 {
		f = f + 12
		g = b
		k = an
		l = l + 8
		y = y + 1
		goto n
	}
	goto t
d:
	return 0
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	F = 7
	goto e
}
func Fn21254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aJ, t, D, E, i, j, F, u, f, v, w, x, y, aK, aL, G int32
	var aM, b, H, I, J, d, K, k, L, N, e, O, P, z, A, Q int32
	var B, R, S, l, n, T, U, aN, aO, aP, aQ, V, W, o, p, X int32
	var Y, Z, aa, q, g, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var r, h, am, an, ao, ap, aq, aR, s, ar, as, C, at, au, aS, av int32
	var c, aT, aU, aV, aW, aX, aY, aZ, a0, aw, ax, ay, az, aA, aB, aC int64
	var a1, a2, a3, a4, aD, aE, aF, aG, aH, aI float32
	aJ = m.G0
	t = aJ - 48
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto c
	}
	E = 12
	i = l2 + E
	j = t + E
	u = l1
	v = D
	x = 1
	F = u
	f = v
	w = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y)+3)))
	G = aK<<8 | aL
	if G == 0 {
		goto d
	}
	c = *(*int64)(unsafe.Add(a, uint32(F)+8))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	b = y
	H = G
g:
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	I = b + 4
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(I))))
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c != aT+(aU<<48|aV<<56|aW<<40|aX<<32|aY<<24|aZ<<16|a0<<8) {
		goto h
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	K = 0
	k = K
	L = K
i:
	N = k + t
	e = 8
	O = b + k
	P = 12
	z = *(*int32)(unsafe.Add(a, uint32(O+P)))
	A = 16
	Q = -16711936
	*(*int32)(unsafe.Add(a, uint32(N+e))) = int32(uint32((z^base.I32_rotr(z, A))&Q)>>(uint(e)%32)) ^ base.I32_rotr(z, e)
	B = *(*int32)(unsafe.Add(a, uint32(O+A)))
	*(*int32)(unsafe.Add(a, uint32(N+P))) = int32(uint32((B^base.I32_rotr(B, A))&Q)>>(uint(e)%32)) ^ base.I32_rotr(B, e)
	R = L + 2
	if uint32(R) < uint32(d) {
		k = k + e
		L = R
		goto i
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if S != 1 {
		goto j
	}
	if d == 0 {
		goto a
	}
	l = i
	n = j
	T = 0
k:
	U = 4
	aN = *(*int32)(unsafe.Add(a, uint32(l-U)))
	aO = *(*int32)(unsafe.Add(a, uint32(n-U)))
	if aN < aO {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if aQ < aP {
		goto b
	}
	V = 8
	W = T + 2
	if uint32(W) < uint32(d) {
		l = l + V
		n = n + V
		T = W
		goto k
	}
a:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		goto c
	}
	if base.B2i32(w == 100) == 0 {
		u = f
		v = av
		x = w + 1
		F = u
		f = v
		w = x
		goto f
	}
d:
	return 267
c:
	return 0
h:
	J = H - 1
	if J != 0 {
		b = aM + b
		H = J
		goto g
	}
	goto d
b:
	if S != 0 {
		goto l
	}
	r = i
	h = j
	am = 0
m:
	aD = *(*float32)(unsafe.Add(a, uint32(h)))
	aE = *(*float32)(unsafe.Add(a, uint32(r)))
	if base.F32_gt(aD, aE) != 0 {
		goto n
	}
	aF = aE
o:
	*(*float32)(unsafe.Add(a, uint32(h))) = aF
	an = 4
	ao = h - an
	aG = *(*float32)(unsafe.Add(a, uint32(ao)))
	aH = *(*float32)(unsafe.Add(a, uint32(r-an)))
	if base.F32_lt(aG, aH) != 0 {
		goto p
	}
	aI = aH
q:
	*(*float32)(unsafe.Add(a, uint32(ao))) = aI
	ap = 8
	aq = am + 2
	if uint32(aq) < uint32(d) {
		r = r + ap
		h = h + ap
		am = aq
		goto m
	}
r:
	aw = 56
	ax = 65280
	ay = 40
	az = 16711680
	aA = 24
	aB = 4278190080
	aC = 8
	*(*int64)(unsafe.Add(a, uint32(I))) = c<<(uint(aw)%64) | c&ax<<(uint(ay)%64) | (c&az<<(uint(aA)%64) | c&aB<<(uint(aC)%64)) | (int64(uint64(c)>>(uint(aC)%64))&aB | int64(uint64(c)>>(uint(aA)%64))&az | (int64(uint64(c)>>(uint(ay)%64))&ax | int64(uint64(c)>>(uint(aw)%64))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aR != 0 {
		goto s
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	goto a
t:
	o = i
	p = j
	X = 0
u:
	Y = 4
	a1 = *(*float32)(unsafe.Add(a, uint32(o-Y)))
	a2 = *(*float32)(unsafe.Add(a, uint32(p-Y)))
	if base.F32_lt(a1, a2) != 0 {
		goto b
	}
	a3 = *(*float32)(unsafe.Add(a, uint32(o)))
	a4 = *(*float32)(unsafe.Add(a, uint32(p)))
	if base.F32_gt(a3, a4) != 0 {
		goto b
	}
	Z = 8
	aa = X + 2
	if uint32(aa) < uint32(d) {
		o = o + Z
		p = p + Z
		X = aa
		goto u
	}
	goto a
j:
	if d == 0 {
		goto a
	}
	goto t
l:
	q = i
	g = j
	ab = 0
v:
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad < ac {
		goto w
	}
	ae = ad
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	af = 4
	ag = g - af
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(q-af)))
	if ah < ai {
		goto y
	}
	aj = ai
z:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aj
	ak = 8
	al = ab + 2
	if uint32(al) < uint32(d) {
		q = q + ak
		g = g + ak
		ab = al
		goto v
	}
	goto r
w:
	ae = ac
	goto x
y:
	aj = ah
	goto z
n:
	aF = aD
	goto o
p:
	aI = aG
	goto q
s:
	s = 8
	ar = 0
A:
	as = 4
	C = *(*int32)(unsafe.Add(a, uint32(s+t)))
	at = 8
	*(*int32)(unsafe.Add(a, uint32(b+s+as))) = int32(uint32((C^base.I32_rotr(C, int32(16)))&-16711936)>>(uint(at)%32)) ^ base.I32_rotr(C, at)
	au = ar + 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(au) < uint32(aS) {
		s = s + as
		ar = au
		goto A
	}
	goto e
	goto e
}
func Fn21258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, aE, d, i, j, aF, aG, k, E, l, n, F, G, u, H, I int32
	var e, v, J, K, L, w, aH, x, o, p, N, O, y, P, Q, f int32
	var z, R, g, q, S, T, U, V, W, X, Y, Z, aa, ab, ac, h int32
	var r, ad, ae, af, ag, ah, ai, aj, A, aI, aJ, ak, b, al, am, aK int32
	var B, an, C, D, ao, ap, aq, aL, aM, s int32
	var ar, as, at, au, av, aw float32
	var c, aN, aO, aP, aQ, aR, aS, aT, aU, ax, ay, az, aA, aB, aC, aD int64
	t = 0
	aE = m.G0
	d = aE - 96
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == t {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	l = j + 12
	n = d + 60
	F = t
d:
	G = 4
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	H = 16
	I = -16711936
	e = 8
	*(*int32)(unsafe.Add(a, uint32(n-G))) = int32(uint32((u^base.I32_rotr(u, H))&I)>>(uint(e)%32)) ^ base.I32_rotr(u, e)
	v = *(*int32)(unsafe.Add(a, uint32(l+G)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(uint32((v^base.I32_rotr(v, H))&I)>>(uint(e)%32)) ^ base.I32_rotr(v, e)
	J = F + 2
	if uint32(J) < uint32(k) {
		l = l + e
		n = n + e
		F = J
		goto d
	}
	K = aG<<8 | aF
	if 2 <= uint32(K) {
		goto e
	}
f:
	aj = 267
	A = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	ak = aI<<8 | aJ
	if ak == 0 {
		s = aj
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b = A
	al = ak
g:
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	aO = int64(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	aQ = int64(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c != aN+(aO<<48|aP<<56|aQ<<40|aR<<32|aS<<24|aT<<16|aU<<8) {
		goto h
	}
	ax = 56
	ay = 65280
	az = 40
	aA = 16711680
	aB = 24
	aC = 4278190080
	aD = 8
	*(*int64)(unsafe.Add(a, uint32(b+4))) = c<<(uint(ax)%64) | c&ay<<(uint(az)%64) | (c&aA<<(uint(aB)%64) | c&aC<<(uint(aD)%64)) | (int64(uint64(c)>>(uint(aD)%64))&aC | int64(uint64(c)>>(uint(aB)%64))&aA | (int64(uint64(c)>>(uint(az)%64))&ay | int64(uint64(c)>>(uint(ax)%64))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aK != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 1
	aM = Fn21258(m, l0, i)
	a = m.M
	s = aM
a:
	m.G0 = d + 96
	return s
c:
	s = t
	goto a
e:
	L = d + 60
	w = d + 12
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	x = 1
j:
	o = j + x*E + 12
	p = w
	N = 0
k:
	O = 4
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	P = 16
	Q = -16711936
	f = 8
	*(*int32)(unsafe.Add(a, uint32(p-O))) = int32(uint32((y^base.I32_rotr(y, P))&Q)>>(uint(f)%32)) ^ base.I32_rotr(y, f)
	z = *(*int32)(unsafe.Add(a, uint32(o+O)))
	*(*int32)(unsafe.Add(a, uint32(p))) = int32(uint32((z^base.I32_rotr(z, P))&Q)>>(uint(f)%32)) ^ base.I32_rotr(z, f)
	R = N + 2
	if uint32(R) < uint32(k) {
		o = o + f
		p = p + f
		N = R
		goto k
	}
	if aH != 0 {
		goto l
	}
	h = L
	r = w
	ad = 0
m:
	ar = *(*float32)(unsafe.Add(a, uint32(h)))
	as = *(*float32)(unsafe.Add(a, uint32(r)))
	if base.F32_gt(ar, as) != 0 {
		goto n
	}
	at = as
o:
	*(*float32)(unsafe.Add(a, uint32(h))) = at
	ae = 4
	af = h - ae
	au = *(*float32)(unsafe.Add(a, uint32(af)))
	av = *(*float32)(unsafe.Add(a, uint32(r-ae)))
	if base.F32_lt(au, av) != 0 {
		goto p
	}
	aw = av
q:
	*(*float32)(unsafe.Add(a, uint32(af))) = aw
	ag = 8
	ah = ad + 2
	if uint32(ah) < uint32(k) {
		h = h + ag
		r = r + ag
		ad = ah
		goto m
	}
r:
	ai = x + 1
	if ai != K {
		x = ai
		goto j
	}
	goto f
l:
	g = L
	q = w
	S = 0
s:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if U < T {
		goto t
	}
	V = U
u:
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	W = 4
	X = g - W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(q-W)))
	if Y < Z {
		goto v
	}
	aa = Z
w:
	*(*int32)(unsafe.Add(a, uint32(X))) = aa
	ab = 8
	ac = S + 2
	if uint32(ac) < uint32(k) {
		g = g + ab
		q = q + ab
		S = ac
		goto s
	}
	goto r
t:
	V = T
	goto u
v:
	aa = Y
	goto w
n:
	at = ar
	goto o
p:
	aw = au
	goto q
h:
	am = al - 1
	if am != 0 {
		b = b + E
		al = am
		goto g
	}
	s = aj
	goto a
i:
	B = b + 12
	an = 0
	C = d + 56
x:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ao = 8
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(uint32((D^base.I32_rotr(D, int32(16)))&-16711936)>>(uint(ao)%32)) ^ base.I32_rotr(D, ao)
	ap = 4
	aq = an + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if uint32(aq) < uint32(aL) {
		B = B + ap
		an = aq
		C = C + ap
		goto x
	}
	goto b
	goto b
}
func Fn22097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, an, b, ao, ap, K, aq, ar, as, at, au, av, L, j, N, k int32
	var O, aw, l, ax, s, ay, P, t, u, Q, v, w, R, S, T, x int32
	var U, y, az, V, W, X, z, A, e, d, aA, h, aB, aC, n, aD int32
	var B, aE, Y, C, D, Z, E, F, aa, ab, ac, G, ad, H, aF, I int32
	var aG, ae, aH, aI, o, aJ, af, aK, aL, aM, aN, p, aO, q, aP, aQ int32
	var r, aR, aS, ag, ah, aT, ai, aU, aj, i, ak, aV, aW, aX, f, al int32
	var aY, g, aZ, am, a0, a1, a2, a3, c int32
	var a4, a5, a6, a7, a8, a9, ba, bb int64
	J = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = J
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao != 922961 {
		c = 43
		goto a
	}
	if l0 == 0 {
		goto d
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ap&8 == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if K != 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, _consts[68]))
	if as <= 0 {
		goto d
	}
p:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	Fn21460(m, l0, 8501955, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
d:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if av == 0 {
		goto h
	}
	L = J
	j = 0
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = N + j
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == 0 {
		goto c
	}
	aw = Fn27948(m, l2, O)
	a = m.M
	if aw != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if l == 0 {
		goto i
	}
	if s == 0 {
		goto i
	}
	ay = Fn27948(m, l, s)
	a = m.M
	P = base.B2i32(ay == 0)
s:
	if P == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+8)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	Q = 0
	if t == Q {
		goto j
	}
	if u == 0 {
		goto j
	}
	v = t
	w = u
	R = Q
t:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	x = R | base.I32_extend8_s(S^T)
	if T == 0 {
		y = x
		goto k
	}
	U = 1
	if S != 0 {
		v = v + U
		w = w + U
		R = x
		goto t
	}
	y = x
k:
	if y != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = az
u:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + V
	c = 0
a:
	m.G0 = b + 80
	return c
o:
	aq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aq <= 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, _consts[68]))
	if 0 < ar {
		goto p
	}
	goto d
e:
	return 0
h:
	g = 0
	if l0 == g {
		c = g
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aZ&8 == 0 {
		c = g
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if am != 0 {
		goto v
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[68]))
	if a2 <= 0 {
		c = g
		goto a
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	Fn21460(m, l0, 8564802, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto e
	}
	c = g
	goto a
x:
	if X == 0 {
		goto h
	}
	z = 0
	A = z
	e = z
	d = z
y:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = aA + e
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if aB != 0 {
		f = d
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(h+108))))
	if aC&1 == 0 {
		f = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if l3 == 0 {
		goto z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if n == 0 {
		goto l
	}
	if B == 0 {
		goto l
	}
	aE = Fn27948(m, n, B)
	a = m.M
	Y = base.B2i32(aE == 0)
A:
	if Y == 0 {
		f = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+8)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)+48))
	Z = 0
	if C == Z {
		goto m
	}
	if D == 0 {
		goto m
	}
	E = C
	F = D
	aa = Z
B:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	G = aa | base.I32_extend8_s(ab^ac)
	if ac == 0 {
		H = G
		goto n
	}
	ad = 1
	if ab != 0 {
		E = E + ad
		F = F + ad
		aa = G
		goto B
	}
	H = G
n:
	if H != 0 {
		f = d
		goto b
	}
C:
	if d == 0 {
		goto D
	}
	I = d
E:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = Fn21543(m, aG+e+36, 32, l2, I, b+48)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto e
	}
	if ae != 0 {
		c = ae
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = aI + e
	a4 = *(*int64)(unsafe.Add(a, uint32(o+68)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a6 = *(*int64)(unsafe.Add(a, uint32(o+76)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	a8 = *(*int64)(unsafe.Add(a, uint32(o+84)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	ba = *(*int64)(unsafe.Add(a, uint32(o+92)))
	bb = *(*int64)(unsafe.Add(a, uint32(b+72)))
	if a4^a5|(a6^a7)|(a8^a9|(ba^bb)) != 0 {
		f = I
		goto b
	}
	if l0 == 0 {
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aJ&8 == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if af != 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, _consts[68]))
	if aM <= 0 {
		goto f
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	Fn21460(m, l0, 8575488, b+16)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
f:
	p = 0
	aO = *(*int32)(unsafe.Add(a, _consts[69]))
	q = m.T0[aO].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = aQ + e
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if q == 0 {
		goto H
	}
	aR = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if aR != 0 {
		i = p
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if aS != 0 {
		i = p
		goto g
	}
	ag = Fn27955(m, q)
	a = m.M
	if uint32(ag) < 3 {
		i = p
		goto g
	}
	ah = q + ag
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ah-1))))
	if aT != 71 {
		i = p
		goto g
	}
	ai = 2
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ah-ai))))
	if aU == 58 {
		goto I
	}
	aj = 0
J:
	i = aj
g:
	ak = r + 108
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	aW = aV&253 | i
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aX + e
	c = 0
	goto a
c:
	W = L + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(W) < uint32(X) {
		L = W
		j = j + 112
		goto q
	}
	goto x
r:
	if l != 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if ax != 0 {
		goto c
	}
	V = N
	goto u
i:
	P = base.B2i32(l|s == 0)
	goto s
j:
	y = base.B2i32(t|u != 0)
	goto k
b:
	al = A + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(al) < uint32(aY) {
		A = al
		e = e + 112
		d = f
		goto y
	}
	goto h
z:
	if n != 0 {
		f = d
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aD != 0 {
		f = d
		goto b
	}
	goto C
l:
	Y = base.B2i32(n|B == 0)
	goto A
m:
	H = base.B2i32(C|D != 0)
	goto n
D:
	aF = Fn27955(m, l2)
	a = m.M
	I = aF
	goto E
F:
	aK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aK <= 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, _consts[68]))
	if 0 < aL {
		goto G
	}
	goto f
H:
	c = 27
	goto a
I:
	aj = ai
	goto J
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a0 <= 0 {
		c = g
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[68]))
	if 0 < a1 {
		goto w
	}
	c = g
	goto a
}
func Fn22452(m *base.Module, l0 int32) {
	a := m.M
	var ag, ah, s, l, ai, aj, t, ak, al, am, an, u, ao, ap, n, v int32
	var aq, ar, as, w, at, x, y, f, d, b, g, h, e, au, av, z int32
	var A, aw, B, C, ax, D, ay, az, E, F, G, H, I, J, K, L int32
	var i, j, N, O, P, Q, R, S, T, o, aA, aB, c, U, aC, V int32
	var W, X, Y, aD, aE, aF, Z, aa, ab, p, ac, q, aG, k, aH, ad int32
	var aI, aJ, aK, aL, aM, ae, aN, aO, aP, r, af, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ int32
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < 0 {
		goto e
	}
	s = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if l != s {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	U = 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = U
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aC
	V = *(*int32)(unsafe.Add(a, uint32(c)+32))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = base.I32_rem_u_s(V, W)
	if X != 0 {
		goto g
	}
	Y = W
h:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Y
	aD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = V
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF != 0 {
		goto b
	}
	Z = s
i:
	aa = l0 + 164
	ab = Z
	p = l0 + 332
	ac = 0
j:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if aG == 0 {
		goto k
	}
	r = ab
l:
	af = ac + 1
	if af < r {
		ab = r
		p = p + 4
		ac = af
		goto j
	}
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.T0[aR].(func(*base.Module, int32))(m, l0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	m.T0[aU].(func(*base.Module, int32))(m, l0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY
	aZ = m.G0
	m.G0 = aZ + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if uint32(l-5) <= 4294967291 {
		goto m
	}
n:
	u = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if aj != 0 {
		goto o
	}
	n = 3
p:
	v = ap << (uint(n) % 32)
	aq = base.I32_div_s(int32(int64(ao)+int64(v))-1, v)
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	w = as << (uint(n) % 32)
	at = base.I32_div_s(int32(int64(ar)+int64(w))-1, w)
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+352)) = at
	y = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if x < y {
		goto q
	}
	o = y
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if aB != 0 {
		goto b
	}
	if 0 < o {
		Z = o
		goto i
	}
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 26
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = 4
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.T0[am].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		goto n
	}
a:
	return
o:
	n = u
	goto p
q:
	f = l0 + 360
	d = u
s:
	b = *(*int32)(unsafe.Add(a, uint32(l0+332+d<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	e = g * h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g * au
	av = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = base.I32_rem_u_s(av, g)
	if z != 0 {
		goto t
	}
	A = g
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	aw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = base.I32_rem_u_s(aw, h)
	if B != 0 {
		goto v
	}
	C = h
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 11 <= ax+e {
		goto x
	}
y:
	if e <= 0 {
		goto c
	}
	E = e & 3
	if E != 0 {
		goto z
	}
	J = e
A:
	if uint32(e) < 4 {
		goto c
	}
	K = J + 4
B:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = L + i
	j = 2
	*(*int32)(unsafe.Add(a, uint32(f+L<<(uint(j)%32)))) = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = N + i
	*(*int32)(unsafe.Add(a, uint32(f+N<<(uint(j)%32)))) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = O + i
	*(*int32)(unsafe.Add(a, uint32(f+O<<(uint(j)%32)))) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = P + i
	*(*int32)(unsafe.Add(a, uint32(f+P<<(uint(j)%32)))) = d
	Q = 4
	R = K - Q
	if Q < R {
		K = R
		goto B
	}
c:
	S = d + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if S < T {
		d = S
		goto s
	}
	o = T
	goto r
t:
	A = z
	goto u
v:
	C = B
	goto w
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 13
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[ay].(func(*base.Module, int32))(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto y
z:
	F = E
C:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+356)) = G + H
	*(*int32)(unsafe.Add(a, uint32(f+G<<2))) = d
	I = F - H
	if I != 0 {
		F = I
		goto C
	}
	J = e & -4
	goto A
g:
	Y = X
	goto h
k:
	k = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if uint32(k) <= 3 {
		goto D
	}
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = 52
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.T0[aJ].(func(*base.Module, int32))(m, l0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
E:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	ae = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 132)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa+k<<2)))
	base.MemoryCopy(m, ae, aO, int32(132))
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = ae
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	r = aP
	goto l
D:
	aH = *(*int32)(unsafe.Add(a, uint32(aa+k<<2)))
	if aH != 0 {
		goto E
	}
	goto d
	goto d
}
func Fn22708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ah, t, ai, i, aj, ak, al, y, d, am, g, b, z, e, h, A int32
	var B, l, an, ao, ap, aq, ar, as, n, j, u, at, au, av, C, aw int32
	var ax, D, E, F, ay, az, G, aA, aB, H, aC, aD, I, J, aE, K int32
	var L, o, N, O, P, Q, R, S, v, w, aF, f, c, x, T, p int32
	var aG, aH, aI, aJ, aK, q, k, aL, U, aM, V, W, X, Y, Z, aa int32
	var ab, r, s, aN, aO, ac, ad, aP, aQ, ae, af, ag int32
	ah = m.G0
	t = ah - 128
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = ai + 4096
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+124))
	if ak == 8 {
		goto c
	}
	d = 1
d:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g = 0
	b = l2
	z = 9
e:
	if g != 16 {
		goto f
	}
g:
	R = 1
	S = z - R
	if uint32(R) < uint32(S) {
		g = g + 4
		b = b + 2
		z = S
		goto e
	}
	v = 0
	w = l3
h:
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	f = aF + l4<<1
	c = v + t
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x|T != 0 {
		k = T
		goto a
	}
	p = 0
	aG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aG != 0 {
		k = p
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aH != 0 {
		k = p
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aI != 0 {
		k = p
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aJ != 0 {
		k = p
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(aK+8)>>3)&32766))))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(q)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(q)
	ae = q
	af = 6
i:
	*(*uint16)(unsafe.Add(a, uint32(f+af))) = uint16(ae)
	ag = v + 32
	if ag != 128 {
		v = ag
		w = w + 4
		goto h
	}
	return
c:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if al == 12 {
		goto j
	}
	y = 1
k:
	d = y
	goto d
j:
	y = 16
	goto k
f:
	e = g + am
	h = g + t
	A = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b+32))))
	if (A|B)&65535 != 0 {
		j = B
		goto b
	}
	l = 0
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b+48))))
	if an != 0 {
		j = l
		goto b
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(b+80))))
	if ao != 0 {
		j = l
		goto b
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(b+96))))
	if ap != 0 {
		j = l
		goto b
	}
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b+112))))
	if aq != 0 {
		j = l
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	n = ar * (d << 1 * as)
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = n
	*(*int32)(unsafe.Add(a, uint32(h+32))) = n
	P = n
	Q = 96
l:
	*(*int32)(unsafe.Add(a, uint32(t+(Q+g)))) = P
	goto g
b:
	u = 96
	at = int32(*(*int16)(unsafe.Add(a, uint32(b+u))))
	au = *(*int32)(unsafe.Add(a, uint32(e+192)))
	av = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	C = (at*au*-6270 + av*base.I32_extend16_s(j)*15137) * d
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	D = aw * (d << 14 * ax)
	E = 4096
	F = C + D + E
	ay = *(*int32)(unsafe.Add(a, uint32(e+160)))
	az = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
	G = ay * (d * az)
	aA = *(*int32)(unsafe.Add(a, uint32(e+224)))
	aB = int32(*(*int16)(unsafe.Add(a, uint32(b+112))))
	H = aA * (d * aB)
	aC = *(*int32)(unsafe.Add(a, uint32(e+u)))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(b+48))))
	I = aC * (d * aD)
	J = 32
	aE = *(*int32)(unsafe.Add(a, uint32(e+J)))
	K = aE * (d * A)
	L = G*-4926 + H*-4176 + I*7373 + K*20995
	o = 13
	*(*int32)(unsafe.Add(a, uint32(h))) = (F + L) >> (uint(o) % 32)
	*(*int32)(unsafe.Add(a, uint32(h+u))) = (F - L) >> (uint(o) % 32)
	N = D - C + E
	O = G*11893 + H*-1730 + I*-17799 + K*8697
	*(*int32)(unsafe.Add(a, uint32(h+J))) = (N + O) >> (uint(o) % 32)
	P = (N - O) >> (uint(o) % 32)
	Q = 64
	goto l
a:
	aL = *(*int32)(unsafe.Add(a, uint32(c+24)))
	U = aL*-6270 + k*15137
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aM << 14
	W = 131072
	X = U + V + W
	Y = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = Y*-4176 + x*20995 + Z*-4926 + aa*7373
	r = 17
	s = 32766
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(X+ab)>>(uint(r)%32))&s))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aN)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(X-ab)>>(uint(r)%32))&s))))
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aO)
	ac = V - U + W
	ad = Y*-1730 + x*8697 + Z*11893 + aa*-17799
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(ac+ad)>>(uint(r)%32))&s))))
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(aP)
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(i+int32(uint32(ac-ad)>>(uint(r)%32))&s))))
	ae = aQ
	af = 4
	goto i
}
func Fn22739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, i, d, b, c, r, G, ay, az, H, aA, I, s, J, t, K int32
	var L, aB, N, aC, aD, aE, O, e, P, Q, aF, aG, u, R, S, T int32
	var U, V, W, X, aH, aI, v, k, w, x, Y, Z, aa, ab, y, aJ int32
	var j, aK, ac, ad, aL, aM, aN, l, ae, af, ag, ah, ai, aj, n, ak int32
	var al, z, aO, am, A, f, an, aP, g, o, aQ, aR, aS, B, ao, C int32
	var ap, aT, aq, ar, D, h, as, aU, p, aV, at, aW, aX, E, au, F int32
	var av, aY, aw, ax int32
	q = 0
	if l3 <= q {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = i << 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if c <= 0 {
		goto c
	}
	if i != 0 {
		goto d
	}
	ai = b + 72
	aj = b + 84
	n = c & 3
	ak = c & 2147483644
	al = base.B2i32(uint32(c) < 4)
	z = q
e:
	aO = *(*int32)(unsafe.Add(a, uint32(l2+z<<2)))
	if d != 0 {
		goto f
	}
g:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am != 0 {
		goto h
	}
	D = 0
	if al == D {
		goto i
	}
	au = D
j:
	F = ai + au<<2
	av = n
k:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aw = av - 1
	if aw != 0 {
		F = F + 4
		av = aw
		goto k
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(am == 0)
	ax = z + 1
	if ax != l3 {
		z = ax
		goto e
	}
a:
	return
c:
	r = l2
	G = l3
l:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if d != 0 {
		goto m
	}
n:
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(az == 0)
	H = G - 1
	if H != 0 {
		r = r + 4
		G = H
		goto l
	}
	goto a
m:
	base.MemoryFill(m, ay, int32(0), d)
	goto n
d:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	I = b + 72
	s = 1
	J = i - s
	t = q
o:
	K = t << 2
	L = l2 + K
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if d != 0 {
		goto p
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	aC = *(*int32)(unsafe.Add(a, uint32(K+l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = 0
r:
	P = aC + e<<1
	if O != 0 {
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I+e<<2)))
	u = 1
	R = aG
	S = P
	T = c
	U = N
t:
	V = 1
	W = 2
	X = e << (uint(W) % 32)
	aH = *(*int32)(unsafe.Add(a, uint32(aD+X)))
	aI = *(*int32)(unsafe.Add(a, uint32(X+aE)))
	v = 0
	k = U
	w = R
	x = S
	Y = v
	Z = v
	aa = v
	ab = i
u:
	y = w + u<<(uint(W)%32)
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	j = 1
	aK = int32(*(*int16)(unsafe.Add(a, uint32(x))))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(aA+(aa+aJ+8)>>4<<(uint(j)%32)+aK<<(uint(j)%32)))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(aI+ac<<(uint(j)%32)))))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	aM = ad + aL
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aM)
	aN = int32(*(*int16)(unsafe.Add(a, uint32(aH+ad<<(uint(j)%32)))))
	l = ac - aN
	*(*int32)(unsafe.Add(a, uint32(w))) = l*3 + Y
	ae = l*5 + Z
	af = ab - j
	if af != 0 {
		k = k + u<<(uint(V)%32)
		w = y
		x = x + T<<(uint(V)%32)
		Y = ae
		Z = l
		aa = l * 7
		ab = af
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	ag = e + 1
	if ag != c {
		e = ag
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = base.B2i32(O == 0)
	ah = t + 1
	if ah != l3 {
		t = ah
		goto o
	}
	goto a
p:
	base.MemoryFill(m, aB, int32(0), d)
	goto q
s:
	Q = 2
	aF = *(*int32)(unsafe.Add(a, uint32(I+e<<(uint(Q)%32))))
	u = -1
	R = aF + i<<(uint(Q)%32) + 4
	S = P + J*c<<(uint(s)%32)
	T = 0 - c
	U = N + J<<(uint(s)%32)
	goto t
f:
	base.MemoryFill(m, aO, int32(0), d)
	goto g
h:
	A = 0
	if al == A {
		goto v
	}
	ao = A
w:
	C = ai + ao<<2
	ap = n
x:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(aT+aq))) = 0
	ar = ap - 1
	if ar != 0 {
		C = C + aq
		ap = ar
		goto x
	}
	goto b
v:
	f = aj
	an = A
y:
	aP = *(*int32)(unsafe.Add(a, uint32(f-12)))
	g = 4
	o = 0
	*(*int32)(unsafe.Add(a, uint32(aP+g))) = o
	aQ = *(*int32)(unsafe.Add(a, uint32(f-8)))
	*(*int32)(unsafe.Add(a, uint32(aQ+g))) = o
	aR = *(*int32)(unsafe.Add(a, uint32(f-g)))
	*(*int32)(unsafe.Add(a, uint32(aR+g))) = o
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aS+g))) = o
	B = an + g
	if ak != B {
		f = f + 16
		an = B
		goto y
	}
	if n == 0 {
		goto b
	}
	ao = B
	goto w
i:
	h = aj
	as = D
z:
	aU = *(*int32)(unsafe.Add(a, uint32(h-12)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = p
	aV = *(*int32)(unsafe.Add(a, uint32(h-8)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = p
	at = 4
	aW = *(*int32)(unsafe.Add(a, uint32(h-at)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = p
	E = as + at
	if ak != E {
		h = h + 16
		as = E
		goto z
	}
	if n == 0 {
		goto b
	}
	au = E
	goto j
}
func Fn23684(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var a3, a4, b, a5, a6, a7, a8, g, a9, ba, bb, y, bc, bd, be, bf int32
	var bg, aa, bh, ab, ac, bi, h, bj, bk, bl, z, bm, bn, bo, bp, bq int32
	var ad, br, ae, af, bs, i, bt, bu, bv, bw, bx, by, bz, ag, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, j, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, A, t, b0, c, b1, ah, ai int32
	var k, J, aj, K, ak, b2, L, N, b3, al, b4, b5, am, an, b6, ao int32
	var ap, B, b7, b8, b9, aq, C, ar, as, l, u, ca, d, cb, at, au int32
	var n, O, av, P, aw, cc, Q, R, cd, ax, ce, cf, ay, az, cg, aA int32
	var aB, D, ch, ci, cj, aC, E, aD, aE, o, v, ck, e, cl, aF, aG int32
	var p, S, aH, T, aI, cm, U, V, cn, aJ, co, cp, aK, aL, cq, aM int32
	var aN, F, cr, cs, ct, aO, G, aP, aQ, q, w, cu, f, cv, aR, aS int32
	var r, W, aT, X, aU, cw, Y, Z, cx, aV, cy, cz, aW, aX, cA, aY int32
	var aZ, H, cB, cC, cD, a0, I, a1, a2, s, cE, x, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ba, bd, bk, bn, bu, bx, bF, bH, bJ, bM, bP, bU, bW, bY, cH, cJ
	_, _ = cL, cN
	a3 = 0
	a4 = m.G0
	b = a4 - 432
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+262)) = uint8(a3)
	Fn23492(m, b+360, l1+456)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn23492(m, b+296, l1+584)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Fn23492(m, b+232, l1+108)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn23492(m, b+168, l1+236)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	g = l1 + 520
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+460)))
	if a9&1 == 0 {
		goto w
	}
	y = l0 + 4
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+524)))
	if bc&1 == 0 {
		goto x
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if bf&1 != 0 {
		goto y
	}
z:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 23910354
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	cP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cP
	if ab < aa {
		goto A
	}
	ac = ab >> 5
B:
	Fn26685(m, y, ac, b+32)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
l:
	h = l1 + 648
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+588)))
	if bj&1 == 0 {
		goto C
	}
	z = l0 + 68
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+652)))
	if bm&1 == 0 {
		goto D
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if bp&1 != 0 {
		goto E
	}
F:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 23910354
	br = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l0)+72)))
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	if ae < ad {
		goto G
	}
	af = ae >> 5
H:
	Fn26685(m, z, af, b+24)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
m:
	i = l1 + 172
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+112)))
	if bt&1 == 0 {
		goto I
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+176)))
	if bw&1 == 0 {
		goto J
	}
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+524)))
	ag = bz & 1
	if ag != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 23910356
	bC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+44)) = uint16(bC)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 24307284
	cS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cS
	Fn26687(m, b+40, b+8)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	Fn26627(m, b+104, b+40, g)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
L:
	bF = Fn26655(m, l0+132, b+104)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	bH = Fn26647(m, b+104)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	if ag != 0 {
		goto k
	}
	bJ = Fn26647(m, b+40)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
k:
	j = l1 + 300
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+240)))
	if bL&1 == 0 {
		goto M
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+304)))
	if bO&1 == 0 {
		goto N
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+652)))
	if bR&1 != 0 {
		goto O
	}
	bU = Fn26640(m, b+104, h)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
P:
	bW = Fn26653(m, l0+196, b+104)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = Fn26647(m, b+104)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
n:
	A = 1
	t = 0
	b0 = m.G0
	c = b0 - 48
	m.G0 = c
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ah < t {
		goto Q
	}
	ai = ah >> 5
R:
	if ai == 0 {
		l = t
		goto b
	}
	k = 0
	J = t
	aj = t
	K = t
	ak = t
S:
	if k != 0 {
		goto T
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ao < 0 {
		goto U
	}
	ap = ao >> 5
V:
	if ap <= 0 {
		l = J
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	cU = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cV
	Fn23494(m, c+32, c, g, l2)
	a = m.M
	B = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B < b7 {
		l = B
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	C = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if 0 <= C {
		goto o
	}
	ar = 5
	if uint32(C+ar) < uint32(ar) {
		goto o
	}
	as = C + 15
	if 9 < uint32(as) {
		goto p
	}
	if int32(1)<<(uint(as)%32)&993 == 0 {
		goto p
	}
	l = 1
b:
	m.G0 = c + 48
	if l != 0 {
		x = A
		goto j
	}
	u = 0
	ca = m.G0
	d = ca - 48
	m.G0 = d
	cb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if at < u {
		goto W
	}
	au = at >> 5
X:
	if au == 0 {
		o = u
		goto c
	}
	n = 0
	O = u
	av = u
	P = u
	aw = u
Y:
	if n != 0 {
		goto Z
	}
	cg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if aA < 0 {
		goto aa
	}
	aB = aA >> 5
ab:
	if aB <= 0 {
		o = O
		goto c
	}
g:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	cW = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cX
	Fn23494(m, d+32, d, h, l2)
	a = m.M
	D = 0
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D < ch {
		o = D
		goto c
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	E = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if 0 <= E {
		goto q
	}
	aD = 5
	if uint32(E+aD) < uint32(aD) {
		goto q
	}
	aE = E + 15
	if 9 < uint32(aE) {
		goto r
	}
	if int32(1)<<(uint(aE)%32)&993 == 0 {
		goto r
	}
	o = 1
c:
	m.G0 = d + 48
	if o != 0 {
		x = A
		goto j
	}
	v = 0
	ck = m.G0
	e = ck - 48
	m.G0 = e
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aF < v {
		goto ac
	}
	aG = aF >> 5
ad:
	if aG == 0 {
		q = v
		goto d
	}
	p = 0
	S = v
	aH = v
	T = v
	aI = v
ae:
	if p != 0 {
		goto af
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aM < 0 {
		goto ag
	}
	aN = aM >> 5
ah:
	if aN <= 0 {
		q = S
		goto d
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = T
	cY = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cZ
	Fn23494(m, e+32, e, i, l2)
	a = m.M
	F = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < cr {
		q = F
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	G = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if 0 <= G {
		goto s
	}
	aP = 5
	if uint32(G+aP) < uint32(aP) {
		goto s
	}
	aQ = G + 15
	if 9 < uint32(aQ) {
		goto t
	}
	if int32(1)<<(uint(aQ)%32)&993 == 0 {
		goto t
	}
	q = 1
d:
	m.G0 = e + 48
	if q != 0 {
		x = A
		goto j
	}
	w = 0
	cu = m.G0
	f = cu - 48
	m.G0 = f
	cv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aR = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aR < w {
		goto ai
	}
	aS = aR >> 5
aj:
	if aS == 0 {
		s = w
		goto e
	}
	r = 0
	W = w
	aT = w
	X = w
	aU = w
ak:
	if r != 0 {
		goto al
	}
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aY < 0 {
		goto am
	}
	aZ = aY >> 5
an:
	if aZ <= 0 {
		s = W
		goto e
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = X
	c0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = c1
	Fn23494(m, f+32, f, j, l2)
	a = m.M
	H = 0
	cB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H < cB {
		s = H
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	I = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if 0 <= I {
		goto u
	}
	a1 = 5
	if uint32(I+a1) < uint32(a1) {
		goto u
	}
	a2 = I + 15
	if 9 < uint32(a2) {
		goto v
	}
	if int32(1)<<(uint(a2)%32)&993 == 0 {
		goto v
	}
	s = 1
e:
	m.G0 = f + 48
	if s != 0 {
		x = A
		goto j
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	x = cE
j:
	cF = x & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(cF)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+261)) = uint8(cG)
	cH = Fn26647(m, b+168)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	cJ = Fn26647(m, b+232)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	cL = Fn26647(m, b+296)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	cN = Fn26647(m, b+360)
	a = m.M
	cO = m.ExcPending
	if cO == 0 {
		m.G0 = b + 432
		return
	}
a:
	return
w:
	ba = Fn26653(m, l0+4, b+360)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto l
x:
	bd = Fn26653(m, y, g)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto l
y:
	bg = 2
	*(*uint16)(unsafe.Add(a, uint32(y)+4)) = uint16(bg)
	goto z
A:
	ac = bh
	goto B
C:
	bk = Fn26653(m, l0+68, b+296)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto m
D:
	bn = Fn26653(m, z, h)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	goto m
E:
	bq = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(bq)
	goto F
G:
	af = br
	goto H
I:
	bu = Fn26653(m, l0+132, b+232)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto k
J:
	bx = Fn26653(m, l0+132, i)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23910356
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(bA)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 24307284
	cR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cR
	Fn26687(m, b+104, b+16)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	goto L
M:
	bM = Fn26653(m, l0+196, b+168)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto n
N:
	bP = Fn26653(m, l0+196, j)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 23910354
	bS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 24307284
	cT = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b))) = cT
	Fn26687(m, b+104, b)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto P
Q:
	ai = b1
	goto R
ao:
	l = B
	goto b
T:
	switch K {
	case 0:
	default:
		goto f
	case 2:
		goto ap
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if am < 0 {
		goto aq
	}
	an = am >> 5
ar:
	if k < an {
		goto f
	}
	l = J
	goto b
ap:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if L < 0 {
		goto as
	}
	N = L >> 5
at:
	if uint32(N) <= uint32(k) {
		goto f
	}
	if k != N-1 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L&2 != 0 {
		goto au
	}
	al = b3
av:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+al))))
	if b4 != 39 {
		goto f
	}
	l = 0
	goto b
as:
	N = b2
	goto at
au:
	al = l1 + 526
	goto av
aq:
	an = b5
	goto ar
U:
	ap = b6
	goto V
o:
	if 0 <= aq {
		k = aq
		J = B
		aj = C
		K = b8
		ak = b9
		goto S
	}
	goto ao
p:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	au = cb
	goto X
aw:
	o = D
	goto c
Z:
	switch P {
	case 0:
	default:
		goto g
	case 2:
		goto ax
	}
	cf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ay = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ay < 0 {
		goto ay
	}
	az = ay >> 5
az:
	if n < az {
		goto g
	}
	o = O
	goto c
ax:
	cc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if Q < 0 {
		goto aA
	}
	R = Q >> 5
aB:
	if uint32(R) <= uint32(n) {
		goto g
	}
	if n != R-1 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if Q&2 != 0 {
		goto aC
	}
	ax = cd
aD:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1+ax))))
	if ce != 39 {
		goto g
	}
	o = 0
	goto c
aA:
	R = cc
	goto aB
aC:
	ax = l1 + 654
	goto aD
ay:
	az = cf
	goto az
aa:
	aB = cg
	goto ab
q:
	if 0 <= aC {
		n = aC
		O = D
		av = E
		P = ci
		aw = cj
		goto Y
	}
	goto aw
r:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aG = cl
	goto ad
aE:
	q = F
	goto d
af:
	switch T {
	case 0:
	default:
		goto h
	case 2:
		goto aF
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if aK < 0 {
		goto aG
	}
	aL = aK >> 5
aH:
	if p < aL {
		goto h
	}
	q = S
	goto d
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if U < 0 {
		goto aI
	}
	V = U >> 5
aJ:
	if uint32(V) <= uint32(p) {
		goto h
	}
	if p != V-1 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if U&2 != 0 {
		goto aK
	}
	aJ = cn
aL:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1+aJ))))
	if co != 39 {
		goto h
	}
	q = 0
	goto d
aI:
	V = cm
	goto aJ
aK:
	aJ = l1 + 178
	goto aL
aG:
	aL = cp
	goto aH
ag:
	aN = cq
	goto ah
s:
	if 0 <= aO {
		p = aO
		S = F
		aH = G
		T = cs
		aI = ct
		goto ae
	}
	goto aE
t:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aS = cv
	goto aj
aM:
	s = H
	goto e
al:
	switch X {
	case 0:
	default:
		goto i
	case 2:
		goto aN
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if aW < 0 {
		goto aO
	}
	aX = aW >> 5
aP:
	if r < aX {
		goto i
	}
	s = W
	goto e
aN:
	cw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if Y < 0 {
		goto aQ
	}
	Z = Y >> 5
aR:
	if uint32(Z) <= uint32(r) {
		goto i
	}
	if r != Z-1 {
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if Y&2 != 0 {
		goto aS
	}
	aV = cx
aT:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+aV))))
	if cy != 39 {
		goto i
	}
	s = 0
	goto e
aQ:
	Z = cw
	goto aR
aS:
	aV = l1 + 306
	goto aT
aO:
	aX = cz
	goto aP
am:
	aZ = cA
	goto an
u:
	if 0 <= a0 {
		r = a0
		W = H
		aT = I
		X = cC
		aU = cD
		goto ak
	}
	goto aM
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn24335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, a0, g, aq, ar, w, a1, x, y, n, z, as, A, at, a2, au int32
	var a3, h, B, a4, C, av, D, E, a5, F, G, o, H, a6, I, J int32
	var b, aw, ax, ay, az, aA, aB, K, aC, aD, p, L, a7, aE, c, aF int32
	var e, aG, a8, aH, aI, k, N, aJ, a9, O, q, aK, aL, P, aM, r int32
	var ba, aN, aO, aP, aQ, bb, Q, R, bc, l, s, S, bd, be, bf, bg int32
	var T, bh, U, V, d, i, t, W, bi, X, aR, bj, bk, bl, Y, bm int32
	var Z, aa, u, ab, aS, ac, aT, bn, aU, bo, j, ad, bp, ae, aV, af int32
	var ag, bq, ah, ai, aj, aW, aX, ak, br, bs, al, aY, am, an, bt, ao int32
	var ap, f int32
	var aZ int64
	_, _ = bk, br
	v = 0
	a0 = m.G0
	g = a0 - 16
	m.G0 = g
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aq&1 != 0 {
		goto r
	}
	ar = aq & 30
s:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ar)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = int32(*(*int16)(unsafe.Add(a, uint32(w)+4)))
	if x < 0 {
		goto t
	}
	y = x >> 5
u:
	if y <= l1 {
		o = l1
		goto e
	}
	n = l1
	z = w
	as = x
	A = l1 << 1
	at = y
v:
	if uint32(n) < uint32(at) {
		goto w
	}
	h = 65535
x:
	B = 0
	if h < B {
		C = B
		goto f
	}
	if uint32(h) <= 255 {
		goto y
	}
	if 27 < uint32(h-8206) {
		C = B
		goto f
	}
	C = base.B2i32(uint32(h-8232) < 4294967272)
f:
	av = C
z:
	if av == 0 {
		o = n
		goto e
	}
	D = n + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if F < 0 {
		goto A
	}
	G = F >> 5
B:
	if D < G {
		n = D
		z = E
		as = F
		A = A + 2
		at = G
		goto v
	}
	o = D
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if I < 0 {
		goto C
	}
	J = I >> 5
D:
	if J <= o {
		f = v
		goto a
	}
	b = o
	aw = H
	ax = I
	ay = J
	az = v
	aA = v
E:
	aB = b << 1
	K = aw
	aC = ax
	aD = ay
	p = aA
F:
	L = 0
	if uint32(aD) <= uint32(b) {
		goto G
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if aC&2 != 0 {
		goto H
	}
	aE = a7
I:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(aE+aB))))
	if 93 < uint32((c-33)&65535) {
		d = c
		i = L
		goto b
	}
	if 48 <= uint32(c) {
		goto J
	}
	e = base.B2i32(c != 45)
g:
	if c == 45 {
		goto K
	}
	if c == 95 {
		goto L
	}
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if uint32(aG) < 32 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aH = base.I32_extend16_s(aG)
	if aH < 0 {
		goto M
	}
	aI = aH >> 5
N:
	k = 1
	N = aI - k
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aJ&k != 0 {
		goto O
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	O = base.I32_extend16_s(aJ)
	if O < 0 {
		goto P
	}
	q = O >> 5
Q:
	if N < q {
		goto R
	}
	aK = q
S:
	aL = 0
	if aL <= N {
		goto T
	}
	P = aL
U:
	aM = q - P
	if k < aM {
		goto V
	}
	r = aM
W:
	ba = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aN = 23932284
	if k != r {
		goto X
	}
	aO = 1
	if r == 0 {
		Q = aO
		goto h
	}
	if O&2 != 0 {
		goto Y
	}
	aP = ba
Z:
	aQ = P<<1 + aP
	if aQ == aN {
		Q = aO
		goto h
	}
	bb = Fn26903(m, aQ, aN, r)
	a = m.M
	Q = base.B2i32(bb == 0)
h:
	R = Q
i:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 23932284
	if R == 0 {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if l < 0 {
		goto aa
	}
	s = l >> 5
ab:
	S = s - 1
	if S != 0 {
		goto j
	}
	if l&1 == 0 {
		goto j
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bd&1 != 0 {
		goto ac
	}
ad:
	if e&1 == 0 {
		goto d
	}
	f = b
a:
	m.G0 = g + 16
	return f
r:
	ar = 2
	goto s
t:
	y = a1
	goto u
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if as&2 != 0 {
		goto ae
	}
	au = a2
af:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(au+A))))
	h = a3
	goto x
ae:
	au = z + 6
	goto af
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[70]))))
	av = int32(uint32(a4)>>2) & 1
	goto z
A:
	G = a5
	goto B
C:
	J = a6
	goto D
ag:
	f = am
	goto a
k:
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(an)+4)))
	if ao < am {
		goto ah
	}
	ap = ao >> 5
ai:
	if al < ap {
		b = al
		aw = an
		ax = ao
		ay = ap
		az = am
		aA = aY
		goto E
	}
	goto ag
aj:
	*(*uint16)(unsafe.Add(a, uint32(g)+14)) = uint16(d)
	br = Fn26628(m, l2, g+14, 0, 1)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto l
	}
	if i&1 != 0 {
		f = p
		goto a
	}
	al = t
	aY = p
	goto k
m:
	if aX&1 != 0 {
		f = ak
		goto a
	}
	al = aW
	aY = ak
	goto k
b:
	t = b + 1
	W = 0
	if d < W {
		X = W
		goto n
	}
	if uint32(d) <= 255 {
		goto ak
	}
	if 27 < uint32(d-8206) {
		X = W
		goto n
	}
	X = base.B2i32(uint32(d-8232) < 4294967272)
n:
	aR = X
al:
	if aR == 0 {
		goto aj
	}
	bj = 32
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(bj)
	bk = Fn26628(m, l2, g+12, 0, 1)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = int32(*(*int16)(unsafe.Add(a, uint32(Y)+4)))
	if Z < 0 {
		goto am
	}
	aa = Z >> 5
an:
	if aa <= t {
		aj = t
		goto o
	}
	u = t
	ab = Y
	aS = Z
	ac = aB + 2
	aT = aa
ao:
	if uint32(u) < uint32(aT) {
		goto ap
	}
	j = 65535
aq:
	ad = 0
	if j < ad {
		ae = ad
		goto p
	}
	if uint32(j) <= 255 {
		goto ar
	}
	if 27 < uint32(j-8206) {
		ae = ad
		goto p
	}
	ae = base.B2i32(uint32(j-8232) < 4294967272)
p:
	aV = ae
as:
	if aV == 0 {
		aj = u
		goto o
	}
	af = u + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ah = int32(*(*int16)(unsafe.Add(a, uint32(ag)+4)))
	if ah < 0 {
		goto at
	}
	ai = ah >> 5
au:
	if af < ai {
		u = af
		ab = ag
		aS = ah
		ac = ac + 2
		aT = ai
		goto ao
	}
	aj = af
o:
	aW = aj
	aX = i
	ak = p
	goto m
av:
	aW = b
	aX = e
	ak = b
	goto m
G:
	d = 65535
	i = L
	goto b
H:
	aE = K + 6
	goto I
q:
	if uint32(c) <= 122 {
		d = c
		i = L
		goto b
	}
	e = 1
	goto g
J:
	aF = c - 58
	if 39 <= uint32(aF&65535) {
		goto q
	}
	aZ = base.I64_extend_i32_u(aF) & 65535
	if base.I32_wrap_i64(int64(base.Ui64(int64(541165879423))>>(uint(aZ)%64)))&1 == 0 {
		goto q
	}
	e = base.I32_wrap_i64(int64(base.Ui64(int64(403726925951)) >> (uint(aZ) % 64)))
	goto g
K:
	d = c
	i = e
	goto b
L:
	d = c
	i = e
	goto b
c:
	goto av
M:
	aI = a8
	goto N
O:
	R = 0
	goto i
P:
	q = a9
	goto Q
R:
	aK = N
	goto S
T:
	P = aK
	goto U
V:
	r = k
	goto W
X:
	R = 0
	goto i
Y:
	aP = l2 + 6
	goto Z
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	U = int32(*(*int16)(unsafe.Add(a, uint32(T)+4)))
	if U < 0 {
		goto aw
	}
	V = U >> 5
ax:
	if b < V {
		K = T
		aC = U
		aD = V
		p = b
		goto F
	}
	f = az
	goto a
j:
	if s == 0 {
		goto c
	}
	if s <= 1024 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = S
	bg = l | 65504
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bg)
	if e&1 == 0 {
		goto d
	}
	f = b
	goto a
aa:
	s = bc
	goto ab
ac:
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(be)
	goto ad
ay:
	bf = l&31 | S<<5
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bf)
	if e&1 == 0 {
		goto d
	}
	f = b
	goto a
aw:
	V = bh
	goto ax
ak:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))))
	aR = int32(uint32(bi)>>2) & 1
	goto al
l:
	return 0
am:
	aa = bm
	goto an
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if aS&2 != 0 {
		goto az
	}
	aU = bn
aA:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aU+ac))))
	j = bo
	goto aq
az:
	aU = ab + 6
	goto aA
ar:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))))
	aV = int32(uint32(bp)>>2) & 1
	goto as
at:
	ai = bq
	goto au
ah:
	ap = bt
	goto ai
}
func Fn24439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, aa, d, e, ab, ac, ad, t, ae, af, ag, ah, u, ai, aj, ak int32
	var al, am, an, f, v, ao, b, w, x, c, ap, g, y, aq, ar, as int32
	var z, at, h, au, av, A, i, B, aw, ax, j, ay, az, aA, aB, aC int32
	var k, C, aD, D, aE, E, aF, aG, aH, F, aI, aJ, aK, G, l, H int32
	var aL, aM, n, aN, aO, aP, aQ, aR, o, I, aS, J, aT, K, aU, aV int32
	var aW, L, aX, aY, aZ, N, p, O, a0, a1, q, a2, a3, a4, a5, a6 int32
	var r, P, a7, Q, a8, R, a9, ba, bb, S, bc, T, bd, U, be, V int32
	var bf, W, bg, X, bh, Y, bi, Z, bj int32
	var bk, bl, bm, bn, bo, bp int64
	_, _, _ = aG, aV, ba
	s = 0
	aa = m.G0
	d = aa - 16
	m.G0 = d
	if l1 == s {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if e != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if t != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = 0
	Fn24408(m, l0, d+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if u != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = 0
	Fn24409(m, l0, d+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if an <= 0 {
		goto b
	}
	f = 0
	v = s
p:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = *(*int32)(unsafe.Add(a, uint32(ao+f)))
	w = 0
	x = m.G0
	c = x + -64
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap != 0 {
		goto q
	}
r:
	h = x + -58
	au = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if au == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if av == 0 {
		goto c
	}
	A = 0
	i = A
	B = A
s:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bk = *(*int64)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j = *(*int32)(unsafe.Add(a, uint32(ax+i)))
	bl = *(*int64)(unsafe.Add(a, uint32(j)))
	if bk != bl {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+168))
	aA = Fn26640(m, c, az+4)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if k < 0 {
		goto t
	}
	C = k >> 5
u:
	if C != 0 {
		goto v
	}
	E = 65535
w:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(j)+14)))
	aG = Fn26647(m, aA)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aF != E&65535 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
d:
	F = B + 1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(F) < uint32(aI) {
		i = i + 4
		B = F
		goto s
	}
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aJ == 0 {
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK == 0 {
		goto e
	}
	G = 0
	l = G
	H = G
x:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bm = *(*int64)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = *(*int32)(unsafe.Add(a, uint32(aM+l)))
	bn = *(*int64)(unsafe.Add(a, uint32(n)))
	if bm != bn {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+168))
	aP = Fn26640(m, c, aO+4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if o < 0 {
		goto y
	}
	I = o >> 5
z:
	if I != 0 {
		goto A
	}
	K = 65535
B:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(n)+14)))
	aV = Fn26647(m, aP)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aU != K&65535 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
f:
	L = H + 1
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(L) < uint32(aX) {
		l = l + 4
		H = L
		goto x
	}
e:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aY == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aZ == 0 {
		goto g
	}
	N = 0
	p = N
	O = N
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bo = *(*int64)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	q = *(*int32)(unsafe.Add(a, uint32(a1+p)))
	bp = *(*int64)(unsafe.Add(a, uint32(q)))
	if bo != bp {
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+168))
	a4 = Fn26640(m, c, a3+4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if r < 0 {
		goto D
	}
	P = r >> 5
E:
	if P != 0 {
		goto F
	}
	R = 65535
G:
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(q)+14)))
	ba = Fn26647(m, a4)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if a9 != R&65535 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
h:
	S = O + 1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if uint32(S) < uint32(bc) {
		p = p + 4
		O = S
		goto C
	}
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T != 0 {
		goto H
	}
I:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U != 0 {
		goto J
	}
K:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if V != 0 {
		goto L
	}
M:
	W = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if W != 0 {
		goto N
	}
O:
	X = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if X != 0 {
		goto P
	}
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Y != 0 {
		goto R
	}
i:
	m.G0 = c - -64
	Z = v + 1
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if Z < bj {
		f = f + 4
		v = Z
		goto p
	}
b:
	m.G0 = d + 16
	return
j:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	m.T0[ac].(func(*base.Module, int32))(m, e)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		goto k
	}
a:
	return
l:
	ae = Fn24207(m, t)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn24872(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto m
n:
	ai = Fn24207(m, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn24872(m, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto o
q:
	g = w
	y = w
S:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+g)))
	Fn24223(m, ar, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	z = y + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(z) < uint32(at) {
		g = g + 4
		y = z
		goto S
	}
	goto r
t:
	C = aC
	goto u
v:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k&2 != 0 {
		goto T
	}
	D = aD
U:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	E = aE
	goto w
T:
	D = h
	goto U
y:
	I = aR
	goto z
A:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if o&2 != 0 {
		goto V
	}
	J = aS
W:
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	K = aT
	goto B
V:
	J = h
	goto W
D:
	P = a6
	goto E
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if r&2 != 0 {
		goto X
	}
	Q = a7
Y:
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	R = a8
	goto G
X:
	Q = h
	goto Y
H:
	Fn24223(m, T, l1)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	goto I
J:
	Fn24223(m, U, l1)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto K
L:
	Fn24223(m, V, l1)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto M
N:
	Fn24223(m, W, l1)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	goto O
P:
	Fn24223(m, X, l1)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	goto Q
R:
	Fn24223(m, Y, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn24755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, k, aP, l, d, aQ, aR, n, aS, o, W, aT, E, p, X, Y int32
	var F, Z, aa, ab, q, r, aU, ac, ad, G, H, s, ae, aV, I, t int32
	var af, f, aW, b, ag, J, c, aX, ah, aY, ai, aj, aZ, ak, al, a0 int32
	var am, an, a1, ao, ap, a2, aq, ar, e, g, a3, u, K, a4, as, a5 int32
	var at, a6, au, a7, av, aw, a8, ax, ay, a9, az, aA, h, j, ba, bb int32
	var bc, L, N, bd, be, bf, aB, v, O, bg, w, i, bh, P, bi, x int32
	var bj, y, aC, bk, Q, z, aD, aE, R, aF, aG, aH, A, B, bl, aI int32
	var aJ, S, T, C, aK, bm, U, D, aL, V, aM, aN int32
	aO = m.G0
	k = aO - 16
	m.G0 = k
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+684)))
	if l < 0 {
		goto i
	}
	d = l >> 5
j:
	if 0 < d {
		goto k
	}
l:
	f = 0
	aW = m.G0
	b = aW - 32
	m.G0 = b
	ag = k + 12
	*(*int32)(unsafe.Add(a, uint32(ag))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	J = 1
	c = l2 + d
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	ah = Fn24759(m, l0, l1, c, aX, f, b+28, b+24, b+20)
	a = m.M
	if f < ah {
		e = ah
		g = J
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	ai = 0
	aj = Fn24759(m, l0, l1, c, aY, ai, b+28, b+24, b+20)
	a = m.M
	if ai < aj {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	ak = 0
	al = Fn24759(m, l0, l1, c, aZ, ak, b+28, b+24, b+20)
	a = m.M
	if ak < al {
		e = al
		g = J
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	am = 0
	an = Fn24759(m, l0, l1, c, a0, am, b+28, b+24, b+20)
	a = m.M
	if am < an {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	ao = 0
	ap = Fn24759(m, l0, l1, c, a1, ao, b+28, b+24, b+20)
	a = m.M
	if ao < ap {
		e = ap
		g = J
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	aq = 0
	ar = Fn24759(m, l0, l1, c, a2, aq, b+28, b+24, b+20)
	a = m.M
	if ar <= aq {
		v = f
		goto o
	}
	e = ar
	g = -1
a:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+832)))
	if a3 == 0 {
		L = e
		N = g
		goto f
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	K = 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+812))
	as = Fn24759(m, l0, l1, c, a4, K, b+16, b+12, b+8)
	a = m.M
	if u < as {
		h = as
		j = K
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+820))
	at = Fn24759(m, l0, l1, c, a5, 1, b+16, b+12, b+8)
	a = m.M
	if 0 < at {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+808))
	au = Fn24759(m, l0, l1, c, a6, 1, b+16, b+12, b+8)
	a = m.M
	if 0 < au {
		h = au
		j = K
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+816))
	av = Fn24759(m, l0, l1, c, a7, 1, b+16, b+12, b+8)
	a = m.M
	if 0 < av {
		h = av
		j = -1
		goto b
	}
	aw = 1
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+824))
	ax = Fn24759(m, l0, l1, c, a8, aw, b+16, b+12, b+8)
	a = m.M
	if 0 < ax {
		h = ax
		j = aw
		goto b
	}
	ay = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+828))
	az = Fn24759(m, l0, l1, c, a9, ay, b+16, b+12, b+8)
	a = m.M
	if az <= 0 {
		goto q
	}
	aA = -1
r:
	h = az
	j = aA
b:
	if h <= e {
		L = e
		N = g
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bc
	L = h
	N = j
f:
	*(*int32)(unsafe.Add(a, uint32(ag))) = L
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aB = 60
	v = N * (bd + (be+bf*aB)*aB) * 1000
o:
	m.G0 = b + 32
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if O == 0 {
		V = v
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l0)+748)))
	if w < 0 {
		goto s
	}
	i = w >> 5
t:
	if 0 < i {
		goto u
	}
v:
	aM = v
	aN = d + O + i
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = aN
	m.G0 = k + 16
	return aM
c:
	aM = V
	aN = 0
	goto w
i:
	d = aP
	goto j
k:
	if l&1 != 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	if l&2 != 0 {
		goto y
	}
	n = aR
z:
	aS = m.G0
	o = aS - 16
	m.G0 = o
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if W&1 != 0 {
		t = 255
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = base.I32_extend16_s(W)
	if E < 0 {
		goto A
	}
	p = E >> 5
B:
	if l2 < p {
		goto C
	}
	X = p
D:
	Y = 0
	if Y <= l2 {
		goto E
	}
	F = Y
F:
	Z = p - F
	if d < Z {
		goto G
	}
	aa = Z
H:
	ab = 0
	if ab <= d {
		goto I
	}
	q = ab
J:
	if n != 0 {
		goto K
	}
	r = 0
L:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E&2 != 0 {
		goto M
	}
	ac = aU
N:
	ad = F<<1 + ac
	if n != 0 {
		goto O
	}
	G = 0
P:
	H = n + G<<1
	if ad != H {
		goto Q
	}
	if r < 0 {
		goto R
	}
	I = r
S:
	if q == I {
		goto g
	}
	t = int32(uint32(q-I)>>24) | 1
d:
	m.G0 = o + 16
	af = base.I32_extend8_s(t)
T:
	if af != 0 {
		V = 0
		goto c
	}
	goto l
x:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	af = (aQ ^ -1) & 1
	goto T
y:
	n = l0 + 686
	goto z
A:
	p = aT
	goto B
C:
	X = l2
	goto D
E:
	F = X
	goto F
G:
	aa = d
	goto H
I:
	q = aa
	goto J
K:
	r = d
	goto L
g:
	t = 0
	goto d
M:
	ac = l1 + 6
	goto N
O:
	G = 0
	goto P
Q:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = s
	ae = Fn26873(m, ad, q, H, r, 65536, s, s, o+12)
	a = m.M
	if ae == s {
		goto g
	}
	t = int32(uint32(ae)>>24) | 1
	goto d
R:
	aV = Fn26892(m, H+G<<1)
	a = m.M
	I = aV
	goto S
m:
	e = aj
	g = -1
	goto a
n:
	e = an
	g = -1
	goto a
p:
	h = at
	j = -1
	goto b
q:
	aA = ay
	goto r
s:
	i = bg
	goto t
u:
	if w&1 != 0 {
		goto U
	}
	P = c + O
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if w&2 != 0 {
		goto V
	}
	x = bi
W:
	bj = m.G0
	y = bj - 16
	m.G0 = y
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if aC&1 != 0 {
		D = 255
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = base.I32_extend16_s(aC)
	if Q < 0 {
		goto X
	}
	z = Q >> 5
Y:
	if P < z {
		goto Z
	}
	aD = z
aa:
	aE = 0
	if aE <= P {
		goto ab
	}
	R = aE
ac:
	aF = z - R
	if i < aF {
		goto ad
	}
	aG = aF
ae:
	aH = 0
	if aH <= i {
		goto af
	}
	A = aH
ag:
	if x != 0 {
		goto ah
	}
	B = 0
ai:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q&2 != 0 {
		goto aj
	}
	aI = bl
ak:
	aJ = R<<1 + aI
	if x != 0 {
		goto al
	}
	S = 0
am:
	T = x + S<<1
	if aJ != T {
		goto an
	}
	if B < 0 {
		goto ao
	}
	U = B
ap:
	if A == U {
		goto h
	}
	D = int32(uint32(A-U)>>24) | 1
e:
	m.G0 = y + 16
	aL = base.I32_extend8_s(D)
aq:
	if aL != 0 {
		V = v
		goto c
	}
	goto v
U:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aL = (bh ^ -1) & 1
	goto aq
V:
	x = l0 + 750
	goto W
X:
	z = bk
	goto Y
Z:
	aD = P
	goto aa
ab:
	R = aD
	goto ac
ad:
	aG = i
	goto ae
af:
	A = aG
	goto ag
ah:
	B = i
	goto ai
h:
	D = 0
	goto e
aj:
	aI = l1 + 6
	goto ak
al:
	S = 0
	goto am
an:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	aK = Fn26873(m, aJ, A, T, B, 65536, C, C, y+12)
	a = m.M
	if aK == C {
		goto h
	}
	D = int32(uint32(aK)>>24) | 1
	goto e
ao:
	bm = Fn26892(m, T+S<<1)
	a = m.M
	U = bm
	goto ap
}
func Fn24871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var A, U, c, V, W, X, Y, Z, d, aa, B, ab, p, ac, b, ad int32
	var ae, af, C, ag, ah, ai, aj, D, ak, j, al, k, am, an, q, E int32
	var ao, ap, g, h, aq, r, s, t, u, F, v, G, ar, as, H, I int32
	var at, w, x, e, au, av, aw, J, K, ax, f, ay, az, aA, aB, aC int32
	var L, aD, aE, aF, aG, aH, N, y, aI, aJ, aK, aL, aM, aN, O, P int32
	var aO, Q, l, aP, n, aQ, aR, aS, aT, R, aU, o, aV, z, aW, aX int32
	var aY, i int32
	var S, T, aZ int64
	A = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l4)))
	if A < V {
		i = A
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[71]))
	if W == 2 {
		goto g
	}
	X = Fn26496(m, 25705196)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Z {
		goto e
	}
	d = Fn25405(m, 32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 16994
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23939836
	*(*int32)(unsafe.Add(a, _consts[72])) = d
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab <= 0 {
		goto k
	}
	y = d
l:
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	m.T0[aJ].(func(*base.Module, int32))(m, y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
e:
	aM = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, _consts[73])) = aM
	Fn26497(m, 25705196)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
n:
	P = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l4)))
	if P < aO {
		i = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if Q != 0 {
		goto o
	}
	l = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		goto q
	}
	aP = Fn27955(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aP
r:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23940104
	aZ = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aZ
	n = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn26494(m, 25705088)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aR != 0 {
		goto s
	}
t:
	aT = *(*int32)(unsafe.Add(a, _consts[74]))
	Fn27779(m, aT)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if R != 0 {
		goto u
	}
v:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aV <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 23940104
	z = 0
	if o == z {
		i = z
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	m.T0[aX].(func(*base.Module, int32))(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	i = z
c:
	m.G0 = c + 32
	return i
g:
	O = *(*int32)(unsafe.Add(a, _consts[73]))
	if O <= 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = O
	i = 0
	goto c
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	goto e
x:
	Fn24923(m, 16, 16993)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto e
k:
	p = Fn25328(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	b = Fn25405(m, 124)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if p == 0 {
		goto y
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939856
	ag = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ah <= 0 {
		goto z
	}
	if b != 0 {
		goto b
	}
A:
	N = *(*int32)(unsafe.Add(a, _consts[72]))
	if N == 0 {
		goto m
	}
	y = N
	goto l
y:
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939856
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = T
	goto f
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	m.T0[aF].(func(*base.Module, int32))(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aH <= 0 {
		goto x
	}
	goto A
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto b
z:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	D = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, b, l4)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	j = D
B:
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < al {
		goto b
	}
	k = Fn24867(m, j, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < an {
		goto b
	}
	if k == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if q == 0 {
		goto C
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	g = ao
	h = ap
D:
	if h|g == 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	r = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if r != 0 {
		goto E
	}
	s = 0
F:
	if h == 0 {
		goto i
	}
	if g == 0 {
		goto i
	}
	t = h
	u = g
G:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if v == 0 {
		goto H
	}
	G = 2
	if F == v {
		t = t + G
		u = u + G
		goto G
	}
H:
	ar = Fn25330(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	w = ar
	x = base.B2i32(v-F == 0)
I:
	e = Fn25405(m, 20)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	av = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn24817(m, av, h, e, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	J = w
	K = x
J:
	if g == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ax {
		goto d
	}
	f = Fn25405(m, 20)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	az = *(*int32)(unsafe.Add(a, _consts[72]))
	Fn24817(m, az, g, f, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
d:
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	L = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, b, l4)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if L != 0 {
		j = L
		goto B
	}
	goto b
C:
	E = 0
	g = E
	h = E
	goto D
E:
	s = aq
	goto F
i:
	H = 0
	I = Fn25330(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if h == 0 {
		J = I
		K = H
		goto J
	}
	w = I
	x = H
	goto I
o:
	l = Q
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto r
s:
	Fn24819(m, n, l4)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto t
u:
	Fn24821(m, n, R, l1, l2, l2, c+8, l4)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto v
w:
	i = o
	goto c
}
func Fn25333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, aw, b, ax, ay, az, L, N, O, P, i, aA, aB, j, aC, d int32
	var aD, aE, aF, aG, Q, R, e, S, aH, T, U, aI, aJ, aK, V, B int32
	var aL, aM, W, X, Y, Z, C, aa, ab, r, s, t, ac, u, aN, ad int32
	var v, aO, ae, D, af, ag, k, w, aP, ah, ai, aj, ak, x, y, al int32
	var z, aQ, am, A, aR, an, E, ao, ap, aS, l, n, aT, aU, F, aV int32
	var aW, aX, g, aY, aZ, h, a0, c, a1, a2, G, a3, a4, f, aq, a5 int32
	var a6, a7, a8, a9, ba, bb, bc, bd, be, ar, as, bf, at, bg, bh, bi int32
	var H, au, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, q, I, av, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, J, bF, o, bG, bH int32
	var bI int32
	var K int64
	_, _, _, _, _ = aL, bk, bm, bu, bw
	p = 0
	aw = m.G0
	b = aw - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = b + 285
	*(*uint16)(unsafe.Add(a, uint32(b)+284)) = uint16(p)
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p < ax {
		o = p
		goto c
	}
	base.MemoryFill(m, b+160, int32(0), int32(112))
	base.MemoryFill(m, b+48, int32(0), int32(112))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch ay {
	case 0:
		O = 9355702
		goto g
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+284)))
	if bG != 0 {
		goto r
	}
h:
	m.G0 = b + 592
	return o
i:
	i = Fn26804(m, 8581250, P, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aB {
		goto s
	}
	j = Fn26786(m, i, 8550502, b+160, l2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	d = Fn26786(m, j, l1, b+48, l2)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if l2 != 0 {
		goto t
	}
u:
	e = 0
j:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if 256 <= uint32(aH) {
		goto v
	}
	if 0 < S {
		l = d
		n = j
		goto d
	}
	if e == 0 {
		l = d
		n = j
		goto d
	}
	U = 0
	if l2 == U {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aI <= 0 {
		goto x
	}
	V = U
y:
	B = V
k:
	aL = Fn25397(m, b+276, B, -1, l2)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	W = 46
	X = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if X == W {
		ab = e
		goto z
	}
	Y = e
	Z = X
A:
	if Z == 0 {
		goto B
	}
	C = Y + 2
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aa != W {
		Y = C
		Z = aa
		goto A
	}
	ab = C
z:
	r = ab
C:
	if r != 0 {
		goto D
	}
	ap = 0
E:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(b+336+ap))) = uint8(aS)
	l = d
	n = j
d:
	Fn26767(m, n)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn26767(m, l)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	F = Fn26346(m, b+332, b+336, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aW {
		goto F
	}
	g = Fn25405(m, 304)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if g == 0 {
		goto l
	}
	aZ = Fn27963(m, l1, 8800164)
	a = m.M
	h = Fn25782(m, g, l2)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	c = Fn25405(m, 104)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if c != 0 {
		goto G
	}
	at = 0
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = at
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if at < bg {
		goto e
	}
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
e:
	*(*uint8)(unsafe.Add(a, uint32(h)+296)) = uint8(base.B2i32(aZ != 0))
	bh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bh {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+276))
	H = 0
	au = Fn25527(m, b+12, bi, H, H, H)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	bk = Fn25531(m, h+4, au)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	bm = Fn25523(m, au)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	if l2 == 0 {
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bo <= 0 {
		goto J
	}
K:
	q = 0
f:
	I = 0
	av = Fn25527(m, b+12, q, I, I, I)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	bu = Fn25531(m, h+40, av)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn25523(m, av)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn25530(m, h+76, l0)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
l:
	Fn26767(m, i)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bA <= 0 {
		goto m
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	m.T0[bC].(func(*base.Module, int32))(m, g)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	o = 0
	goto c
g:
	P = O
	goto i
p:
	O = l0 + 19
	goto g
q:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if L != 0 {
		goto L
	}
	N = 9355702
M:
	P = N
	goto i
L:
	N = L
	goto M
a:
	return 0
s:
	l = b + 48
	n = b + 160
	goto d
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aE {
		e = 0
		goto j
	}
	if d != 0 {
		goto N
	}
	R = 1
O:
	*(*int32)(unsafe.Add(a, uint32(l2))) = R
	goto u
N:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+88))
	Q = Fn26820(m, aF+20, aG, b+272)
	a = m.M
	if Q != 0 {
		e = Q
		goto j
	}
	R = 17
	goto O
v:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = T
	if T < S {
		l = d
		n = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	l = d
	n = j
	goto d
w:
	B = 0
	goto k
x:
	if d != 0 {
		aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
		aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
		V = aK
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	B = 0
	goto k
B:
	r = 0
	goto C
D:
	s = r + 2
	t = b + 332
	ac = 6
P:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if uint32(u) <= 127 {
		goto Q
	}
R:
	ad = 0
S:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ad)
	v = int32(*(*uint16)(unsafe.Add(a, uint32(s+2))))
	if uint32(v) <= 127 {
		goto T
	}
U:
	ae = 0
V:
	*(*uint8)(unsafe.Add(a, uint32(t+1))) = uint8(ae)
	D = 2
	af = ac - D
	if D < af {
		s = s + 4
		t = t + D
		ac = af
		goto P
	}
	ag = b + 336
	k = (r - e) >> 1
	if k <= 0 {
		goto n
	}
	if k&1 != 0 {
		goto W
	}
	ai = e
	aj = ag
	ak = k
X:
	if k == 1 {
		goto n
	}
	x = ai
	y = aj
	al = ak + 2
Y:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if uint32(z) <= 127 {
		goto Z
	}
aa:
	am = 0
ab:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(am)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(x+2))))
	if uint32(A) <= 127 {
		goto ac
	}
ad:
	an = 0
ae:
	*(*uint8)(unsafe.Add(a, uint32(y+1))) = uint8(an)
	E = 2
	ao = al - E
	if E < ao {
		x = x + 4
		y = y + E
		al = ao
		goto Y
	}
n:
	ap = k
	goto E
Q:
	aN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[75])))
	if int32(uint32(aN)>>(uint(u)%32))&1 != 0 {
		ad = u
		goto S
	}
	goto R
T:
	aO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[75])))
	if int32(uint32(aO)>>(uint(v)%32))&1 != 0 {
		ae = v
		goto V
	}
	goto U
W:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(w) <= 127 {
		goto af
	}
ag:
	ah = 0
ah:
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ah)
	ai = e + 2
	aj = b + 337
	ak = k - 1
	goto X
af:
	aP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>3)&8188)+uint32(_consts[75])))
	if int32(uint32(aP)>>(uint(w)%32))&1 != 0 {
		ah = w
		goto ah
	}
	goto ag
Z:
	aQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[75])))
	if int32(uint32(aQ)>>(uint(z)%32))&1 != 0 {
		am = z
		goto ab
	}
	goto aa
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>3)&8188)+uint32(_consts[75])))
	if int32(uint32(aR)>>(uint(A)%32))&1 != 0 {
		an = A
		goto ae
	}
	goto ad
F:
	Fn26767(m, i)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	o = 0
	goto c
G:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	a2 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(a2)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = G
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 24307284
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a4 <= G {
		goto ai
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+224)) = c
	bd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < bd {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(be)+12))
	if ar == 0 {
		goto e
	}
	as = Fn25405(m, ar<<2)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+292)) = as
	if as != 0 {
		goto e
	}
	goto H
ai:
	f = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(aq) < 20 {
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a5 != 0 {
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a6 != 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if a7 != 66 {
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+13)))
	if a8 != 114 {
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+14)))
	if a9 != 107 {
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f)+15)))
	if ba != 32 {
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bb == 6 {
		goto aj
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto o
aj:
	Fn25823(m, c, f+aq, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = F
	goto o
I:
	q = 0
	goto f
J:
	if i == 0 {
		goto ak
	}
	switch int32(1) {
	case 0:
		goto al
	case 1:
		goto am
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto K
ak:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	q = 0
	goto f
am:
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	q = bs
	goto f
al:
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	q = bq
	goto f
m:
	if g != 0 {
		o = g
		goto c
	}
	Fn26356(m, F)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	J = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < bF {
		o = J
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	o = J
	goto c
r:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn25407(m, bH)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn25942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, L, f, N, b, O, P, Q, R, d, S, r, T, k, U, V int32
	var W, s, t, X, l, Y, Z, u, aa, v, ab, ac, w, g, ad, ae int32
	var x, af, ag, c, ah, y, ai, n, aj, ak, al, z, am, an, ao, ap int32
	var A, h, aq, B, ar, i, as, C, at, o, D, E, au, F, av, aw int32
	var p, ax, ay, az, aA, aB, aC, G, aD, aE, H, aF, aG, aH, aI, I int32
	var aJ, aK, J, aL, aM, aN, aO, j, aP, aQ, aR, aS, e, K int32
	var aT int64
	_, _, _ = am, ay, aB
	q = 0
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L <= q {
		goto i
	}
	K = 0
j:
	return K
i:
	f = l0 + 72
	N = m.G0
	b = N - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[76]))
	if O == 2 {
		goto c
	}
	P = Fn26496(m, 25706060)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto c
	}
	Fn26125(m, 4, 17541)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = Fn25405(m, 56)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
	u = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = u
	aa = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if u < aa {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 7
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, _consts[78])) = ab
	Fn26497(m, 25706060)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	w = 0
	g = *(*int32)(unsafe.Add(a, _consts[77]))
	if g == w {
		e = w
		goto b
	}
	Fn26494(m, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	x = Fn26376(m, ae, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn27779(m, ag)
	a = m.M
	if x != 0 {
		e = x
		goto b
	}
	c = Fn25405(m, 56)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c == 0 {
		e = 0
		goto b
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	ai = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if y < ai {
		goto l
	}
	n = c + 4
	Fn26369(m, n, 15812, 15813, 0, b+132)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < ak {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 15796
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < al {
		goto n
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 85
	am = Fn25403(m, b+76, f, b+132)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ap != 0 {
		goto o
	}
	A = 0
p:
	h = Fn26807(m, A, b+132)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	B = Fn26363(m, h, 0, b+132)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if B != 0 {
		goto q
	}
r:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < aE {
		goto s
	}
	Fn26494(m, 0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	I = Fn26376(m, aI, f)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if I != 0 {
		goto t
	}
	Fn23042(m, g, f, c, b+132)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn27779(m, aO)
	a = m.M
	j = c
g:
	if h != 0 {
		goto u
	}
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if aQ == 0 {
		e = j
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn25407(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	e = j
b:
	m.G0 = b + 144
	K = e
	goto j
d:
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	goto e
c:
	v = *(*int32)(unsafe.Add(a, _consts[78]))
	if v <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	goto f
a:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 17301
	goto e
k:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T <= r {
		goto w
	}
	s = q
x:
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	l = s
y:
	if l != 0 {
		goto z
	}
A:
	Fn24872(m, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 15796
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if X <= 0 {
		goto v
	}
	l = t
	goto y
w:
	k = d + 4
	Fn26369(m, k, 15812, 15813, 0, b+132)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if V <= 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	s = W
	goto x
z:
	Fn26371(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto A
l:
	e = c
	goto b
m:
	e = c
	goto b
n:
	e = c
	goto b
o:
	A = ao
	goto p
q:
	i = B
C:
	as = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24307284
	C = 0
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if at != 0 {
		goto D
	}
	F = C
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	aT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b))) = aT
	Fn26687(m, b+12, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn25405(m, 64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if p != 0 {
		goto F
	}
G:
	Fn26378(m, aw, p, c, b+132)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn26647(m, b+12)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	G = Fn26363(m, h, 0, b+132)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if G != 0 {
		i = G
		goto C
	}
	goto r
D:
	o = i + 2
	D = C
H:
	E = D + 1
	au = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if au != 0 {
		o = o + 2
		D = E
		goto H
	}
	F = E
	goto E
F:
	ay = Fn26640(m, p, b+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto G
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H != 0 {
		goto I
	}
J:
	Fn24872(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	j = 0
	goto g
I:
	Fn26371(m, H)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto J
t:
	aK = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn27779(m, aK)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 0 {
		goto K
	}
L:
	Fn24872(m, c)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = I
	goto g
K:
	Fn26371(m, J)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto L
u:
	Fn26359(m, h)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn26982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var y, ao, ap, K, aq, z, ar, L, N, O, as, at, P, d, Q, au int32
	var R, av, b, c, i, q, g, aw, ax, S, T, ay, az, aA, aB, e int32
	var aC, aD, r, aE, U, j, aF, k, s, aG, A, B, V, t, W, aH int32
	var X, aI, aJ, aK, Y, aL, Z, aM, aN, C, aa, ab, f, ac, D, aO int32
	var E, ad, h, l, F, ae, n, af, ag, u, ah, ai, G, H, aP, aj int32
	var ak, aQ, aR, aS, v, aT, al, o, aU, p, w, aV, I, J, am, x int32
	var an, aW int32
	y = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l6)))
	if y < ao {
		goto q
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if K&17 != 0 {
		goto i
	}
	if l1 == l4 {
		goto i
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if K&2 != 0 {
		goto r
	}
	z = aq
s:
	if z != 0 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	Fn26629(m, l4)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	return l4
q:
	Fn26629(m, l4)
	a = m.M
	ap = m.ExcPending
	if ap == 0 {
		return l4
	}
e:
	return 0
t:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if L&1 != 0 {
		goto u
	}
	N = L & 30
v:
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(N)
	O = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+8)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(l5))) = 0
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+10)) = uint8(as)
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if P < O {
		goto w
	}
	d = P >> 5
x:
	if d == 0 {
		goto y
	}
	Q = Fn26651(m, l4, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto e
	}
	if Q == 0 {
		goto z
	}
	R = 2
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = y
	c = y
	i = z + R
	q = Q
A:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(i-2))))
	if 127 < uint32(g) {
		e = b
		goto b
	}
	if uint32((g-65)&65535) <= 25 {
		goto B
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(g)+uint32(_consts[80]))))
	S = 0
	if av&R != 0 {
		goto C
	}
	T = S
D:
	if T != 0 {
		e = b
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(g)
	switch g - 45 {
	case 0:
		goto E
	case 1:
		goto F
	default:
		f = c
	}
c:
	ac = 2
	D = b + 1
	if D != d {
		b = D
		c = f
		i = i + ac
		q = q + ac
		goto A
	}
	if l3 == 0 {
		goto d
	}
	if 64 <= d-f {
		goto G
	}
H:
	if l2 != 0 {
		goto d
	}
	aj = D - 1
	if uint32(aj) < 253 {
		goto d
	}
	ak = 253
	if base.B2i32(uint32(aj) <= uint32(ak))&base.B2i32(ak < f) != 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aQ | 4
d:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)))
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aR | aS
	if d < -1 {
		goto j
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if v&16 == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	al = v & 2
	if al != 0 {
		goto I
	}
	o = aT
J:
	if d == -1 {
		goto K
	}
	if d < o {
		goto L
	}
	am = o
M:
	x = am
N:
	if x <= 1023 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = x
	an = v | -32
P:
	aW = an & 65519
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aW)
j:
	return l4
r:
	z = l1 + 6
	goto s
u:
	N = 2
	goto v
w:
	d = at
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return l4
z:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	return l4
a:
	return l4
k:
	*(*int32)(unsafe.Add(a, uint32(l5))) = Y | 2048
	goto a
f:
	if H != 0 {
		goto a
	}
	goto k
g:
	ad = 0
	h = ad
	l = ad
	F = E - 2
Q:
	ae = F + 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if n == 46 {
		goto R
	}
	if h == l {
		goto S
	}
	if 32 < uint32(n) {
		u = l
		goto h
	}
	ag = 0
	if 27 < uint32(n) {
		G = ag
		goto l
	}
	if uint32((n-9)&65535) < 5 {
		G = ag
		goto l
	}
	u = l
h:
	ah = 1
	ai = h + ah
	if c != ai {
		h = ai
		l = u
		F = ae
		goto Q
	}
	G = ah
l:
	H = G
	goto f
T:
	aO = *(*int32)(unsafe.Add(a, uint32(X)+16))
	E = aO
	goto g
U:
	aM = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l5)))
	C = aM | base.B2i32(b == c)
	if 63 < b-c {
		goto V
	}
	aa = C
W:
	if l3 != 0 {
		goto X
	}
	ab = C
Y:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aN | ab
	f = b + 1
	goto c
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l5)))
	aD = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5))) = aC | aD
	if e < -1 {
		goto m
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if r&16 == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	U = r & 2
	if U != 0 {
		goto Z
	}
	j = aE
aa:
	if e == -1 {
		goto ab
	}
	if e < j {
		goto ac
	}
	V = j
ad:
	t = V
ae:
	if t <= 1023 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = t
	W = r | -32
ag:
	aH = W & 65519
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(aH)
m:
	X = Fn26983(m, l0, l1, c, e, l2, l3, l4, l5, l6)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto e
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+9)))
	if aJ == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aK {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if Y&1984 != 0 {
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+10)))
	if aL == 0 {
		goto k
	}
	if c <= 0 {
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l4)+4)))
	if Z&17 != 0 {
		E = 0
		goto g
	}
	if Z&2 == 0 {
		goto T
	}
	E = X + 6
	goto g
B:
	aw = g | 32
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aw)
	f = c
	goto c
C:
	T = base.B2i32(ax < S)
	goto D
F:
	if l2 == 0 {
		goto U
	}
	e = b + 1
	goto b
E:
	if b != c+3 {
		goto ah
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(i-4))))
	if ay == 45 {
		e = b + 1
		goto b
	}
ah:
	if b == c {
		goto ai
	}
aj:
	if b != d-1 {
		goto ak
	}
al:
	aB = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aB | 16
	f = c
	goto c
ai:
	az = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = az | 8
	goto aj
ak:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if aA != 46 {
		f = c
		goto c
	}
	goto al
Z:
	j = 29
	goto aa
ab:
	aF = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if U != 0 {
		goto am
	}
	k = aF
an:
	if j <= 0 {
		B = k
		goto n
	}
	s = k
ao:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aG == 0 {
		B = s
		goto n
	}
	A = s + 2
	if uint32(A) < uint32(k+j<<1) {
		s = A
		goto ao
	}
	B = A
n:
	t = (B - k) >> 1
	goto ae
am:
	k = l4 + 6
	goto an
ac:
	V = e
	goto ad
af:
	W = r&31 | t<<5
	goto ag
V:
	aa = C | 2
	goto W
X:
	ab = aa
	goto Y
R:
	if h <= l {
		goto o
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if uint32((af-97)&65535) < 26 {
		goto o
	}
	if !(uint32((af-48)&65535) <= 9) {
		H = 0
		goto f
	}
o:
	u = h + 1
	goto h
S:
	if uint32((n-97)&65535) < 26 {
		u = h
		goto h
	}
	H = 0
	goto f
G:
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aP | 2
	goto H
I:
	o = 29
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if al != 0 {
		goto ap
	}
	p = aU
aq:
	if o <= 0 {
		J = p
		goto p
	}
	w = p
ar:
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if aV == 0 {
		J = w
		goto p
	}
	I = w + 2
	if uint32(I) < uint32(p+o<<1) {
		w = I
		goto ar
	}
	J = I
p:
	x = (J - p) >> 1
	goto N
ap:
	p = l4 + 6
	goto aq
L:
	am = d
	goto M
O:
	an = v&31 | x<<5
	goto P
}
func Fn27048(m *base.Module, l0 int32) {
	a := m.M
	var j, z, c, A, d, k, B, l, n, C, D, E, F, G, H, o int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, e, p int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, f, q, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, r, aL, b, s, aM, aN int32
	var aO, aP, aQ, aR, aS, g, t, aT, aU, u, aV, aW, v, aX, w, aY int32
	var aZ, a0, a1, a2, a3, h, x, i, y int32
	_ = E
	j = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if j < A {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn27978(m, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn27978(m, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27978(m, L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn27978(m, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn27978(m, O)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn27978(m, P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn27978(m, Q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn27978(m, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn27978(m, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn27978(m, T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn27978(m, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn27978(m, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn27978(m, W)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e != 0 {
		goto c
	}
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn27978(m, Y)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn27978(m, Z)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn27978(m, aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Fn27978(m, ab)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn27978(m, ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn27978(m, ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn27978(m, ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn27978(m, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Fn27978(m, ag)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn27978(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Fn27978(m, ai)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if f != 0 {
		goto e
	}
f:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	Fn27978(m, ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn27978(m, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn27978(m, am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn27978(m, an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	Fn27978(m, ao)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	Fn27978(m, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	Fn27978(m, aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	Fn27978(m, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn27978(m, as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn27978(m, at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn27978(m, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Fn27978(m, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn27978(m, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn27978(m, ax)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn27978(m, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	Fn27978(m, az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Fn27978(m, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn27978(m, aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	Fn27978(m, aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	Fn27978(m, aD)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	Fn27978(m, aE)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	Fn27978(m, aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	Fn27978(m, aG)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	Fn27978(m, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	Fn27978(m, aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	Fn27978(m, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	Fn27978(m, aK)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if r != 0 {
		goto g
	}
h:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	Fn27978(m, aX)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	if w != 0 {
		goto i
	}
j:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+548))
	Fn27978(m, aY)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+556))
	Fn27978(m, aZ)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	Fn27978(m, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	Fn27978(m, a1)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	Fn27978(m, a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Fn27978(m, a3)
	a = m.M
	h = l0 + 724
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x != 24330144 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 24330144
	i = l0 + 740
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y != 24330144 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 24330144
	Fn27978(m, l0)
	a = m.M
	m.G0 = c + 16
	return
a:
	d = 4
	k = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	l = B + d
	n = 4
	C = *(*int32)(unsafe.Add(a, uint32(l+n)))
	D = *(*int32)(unsafe.Add(a, uint32(l-n)))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, 2, c+12, C)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	H = *(*int32)(unsafe.Add(a, uint32(G+d)))
	Fn27978(m, H)
	a = m.M
	o = k + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if o < I {
		d = d + 20
		k = o
		goto o
	}
	goto b
p:
	return
c:
	p = Fn27955(m, e)
	a = m.M
	if p != 0 {
		goto q
	}
r:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn27978(m, X)
	a = m.M
	goto d
q:
	base.MemoryFill(m, e, int32(0), p)
	goto r
e:
	q = Fn27955(m, f)
	a = m.M
	if q != 0 {
		goto s
	}
t:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn27978(m, aj)
	a = m.M
	goto f
s:
	base.MemoryFill(m, f, int32(0), q)
	goto t
g:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if 0 < aL {
		goto u
	}
	v = r
v:
	Fn27978(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 0
	goto h
u:
	b = 16
	s = 0
w:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+b-12)))
	Fn27978(m, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+b-8)))
	Fn27978(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+b-4)))
	Fn27978(m, aR)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	g = *(*int32)(unsafe.Add(a, uint32(aS+b)))
	if g != 0 {
		goto x
	}
y:
	u = s + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if u < aV {
		b = b + 20
		s = u
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	v = aW
	goto v
x:
	t = Fn27955(m, g)
	a = m.M
	if t != 0 {
		goto z
	}
A:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+b)))
	Fn27978(m, aU)
	a = m.M
	goto y
z:
	base.MemoryFill(m, g, int32(0), t)
	goto A
i:
	Fn27978(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+536)) = 0
	goto j
k:
	Fn27978(m, x)
	a = m.M
	goto l
m:
	Fn27978(m, y)
	a = m.M
	goto n
}
func Fn27329(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aU, b, i, aV, j, aW, k, aX, l, aY, n, aZ, aN, aO, a0, a1 int32
	var a2, a3, a4, aP, aQ, o, a5, p, a6, q, a7, r, a8, s, a9, aR int32
	var aS, aT, ba, bb, bc, bd, be, t, u, v, bf, w, x, c, bg, y int32
	var z, bh, A, B, bi, C, D, E, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, F, G, H, bz, I, J, d, bA int32
	var K, L, bB, N, O, bC, P, Q, R, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, S, T, U, bT, V, W, e int32
	var bU, X, Y, bV, Z, aa, bW, ab, ac, ad, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, ae, af, ag, cd, ah, ai int32
	var f, ce, aj, ak, cf, al, am, cg, an, ao, ap, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aq, ar, as, cx, at int32
	var au, g, cy, av, aw, cz, ax, ay, cA, az, aA, aB, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aC, aD, cR, aE int32
	var aF, h, cS, aG, aH, cT, aI, aJ, cU, aK, aL, aM, cV, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du int64
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, dM, dN, dO int64
	aU = m.G0
	b = aU - 224
	m.G0 = b
	i = l2 + 16
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	j = l2 - -64
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	k = l2 + 80
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	l = l2 + 32
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	n = l2 + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = 4
	aO = *(*int32)(unsafe.Add(a, uint32(l1+aN)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2+68)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l2+84)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	a4 = *(*int32)(unsafe.Add(a, uint32(l2+52)))
	aP = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+aP)))
	o = l2 + 24
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = l2 + 72
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	q = l2 + 88
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	r = l2 + 40
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	s = l2 + 56
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = 12
	aT = *(*int32)(unsafe.Add(a, uint32(l1+aS)))
	ba = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	bb = *(*int32)(unsafe.Add(a, uint32(l2+60)))
	bc = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(l2+92)))
	be = *(*int32)(unsafe.Add(a, uint32(l2+76)))
	*(*int32)(unsafe.Add(a, uint32(l0+aS))) = aT ^ (ba&bb ^ (bc ^ (bd ^ be)))
	*(*int32)(unsafe.Add(a, uint32(l0+aP))) = aQ ^ (a8&a9 ^ (a5 ^ (a6 ^ a7)))
	*(*int32)(unsafe.Add(a, uint32(l0+aN))) = aO ^ (a3&a4 ^ (a0 ^ (a1 ^ a2)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aR ^ (aY&aZ ^ (aV ^ (aW ^ aX)))
	df = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dk
	t = b + 192
	u = b + 176
	v = b + 160
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	x = 22
	c = 1020
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(x)%32))&c)+uint32(_consts[81])))
	y = *(*int32)(unsafe.Add(a, uint32(u)+8))
	z = 14
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(z)%32))&c)+uint32(_consts[82])))
	A = *(*int32)(unsafe.Add(a, uint32(u)+4))
	B = 6
	bi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(B)%32))&c)+uint32(_consts[83])))
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	D = 255
	E = 2
	bj = *(*int32)(unsafe.Add(a, uint32(C&D<<(uint(E)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(t))) = bf ^ (bg ^ (bh ^ (bi ^ bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(x)%32))&c)+uint32(_consts[81])))
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(z)%32))&c)+uint32(_consts[82])))
	bn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(B)%32))&c)+uint32(_consts[83])))
	bo = *(*int32)(unsafe.Add(a, uint32(A&D<<(uint(E)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bk ^ (bl ^ (bm ^ (bn ^ bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(x)%32))&c)+uint32(_consts[81])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(z)%32))&c)+uint32(_consts[82])))
	bs = *(*int32)(unsafe.Add(a, uint32(int32(uint32(w)>>(uint(B)%32))&c)+uint32(_consts[83])))
	bt = *(*int32)(unsafe.Add(a, uint32(y&D<<(uint(E)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bp ^ (bq ^ (br ^ (bs ^ bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>(uint(x)%32))&c)+uint32(_consts[81])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(z)%32))&c)+uint32(_consts[82])))
	bx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(B)%32))&c)+uint32(_consts[83])))
	by = *(*int32)(unsafe.Add(a, uint32(w&D<<(uint(E)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bu ^ (bv ^ (bw ^ (bx ^ by)))
	dl = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(q))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(k))) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dq
	F = b + 192
	G = b + 144
	H = b + 128
	bz = *(*int32)(unsafe.Add(a, uint32(H)))
	I = *(*int32)(unsafe.Add(a, uint32(G)+12))
	J = 22
	d = 1020
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(J)%32))&d)+uint32(_consts[81])))
	K = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = 14
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(L)%32))&d)+uint32(_consts[82])))
	N = *(*int32)(unsafe.Add(a, uint32(G)+4))
	O = 6
	bC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(O)%32))&d)+uint32(_consts[83])))
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	Q = 255
	R = 2
	bD = *(*int32)(unsafe.Add(a, uint32(P&Q<<(uint(R)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(F))) = bz ^ (bA ^ (bB ^ (bC ^ bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(J)%32))&d)+uint32(_consts[81])))
	bG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(L)%32))&d)+uint32(_consts[82])))
	bH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(O)%32))&d)+uint32(_consts[83])))
	bI = *(*int32)(unsafe.Add(a, uint32(N&Q<<(uint(R)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bE ^ (bF ^ (bG ^ (bH ^ bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(J)%32))&d)+uint32(_consts[81])))
	bL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(L)%32))&d)+uint32(_consts[82])))
	bM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(I)>>(uint(O)%32))&d)+uint32(_consts[83])))
	bN = *(*int32)(unsafe.Add(a, uint32(K&Q<<(uint(R)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bJ ^ (bK ^ (bL ^ (bM ^ bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(K)>>(uint(J)%32))&d)+uint32(_consts[81])))
	bQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(N)>>(uint(L)%32))&d)+uint32(_consts[82])))
	bR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(P)>>(uint(O)%32))&d)+uint32(_consts[83])))
	bS = *(*int32)(unsafe.Add(a, uint32(I&Q<<(uint(R)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bO ^ (bP ^ (bQ ^ (bR ^ bS)))
	dr = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(p))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(j))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	S = b + 192
	T = b + 112
	U = b + 96
	bT = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(T)+12))
	W = 22
	e = 1020
	bU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(W)%32))&e)+uint32(_consts[81])))
	X = *(*int32)(unsafe.Add(a, uint32(T)+8))
	Y = 14
	bV = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(Y)%32))&e)+uint32(_consts[82])))
	Z = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aa = 6
	bW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(aa)%32))&e)+uint32(_consts[83])))
	ab = *(*int32)(unsafe.Add(a, uint32(T)))
	ac = 255
	ad = 2
	bX = *(*int32)(unsafe.Add(a, uint32(ab&ac<<(uint(ad)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(S))) = bT ^ (bU ^ (bV ^ (bW ^ bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(W)%32))&e)+uint32(_consts[81])))
	b0 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(Y)%32))&e)+uint32(_consts[82])))
	b1 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(aa)%32))&e)+uint32(_consts[83])))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z&ac<<(uint(ad)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bY ^ (bZ ^ (b0 ^ (b1 ^ b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(W)%32))&e)+uint32(_consts[81])))
	b5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(Y)%32))&e)+uint32(_consts[82])))
	b6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(aa)%32))&e)+uint32(_consts[83])))
	b7 = *(*int32)(unsafe.Add(a, uint32(X&ac<<(uint(ad)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = b3 ^ (b4 ^ (b5 ^ (b6 ^ b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(W)%32))&e)+uint32(_consts[81])))
	ca = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(Y)%32))&e)+uint32(_consts[82])))
	cb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(aa)%32))&e)+uint32(_consts[83])))
	cc = *(*int32)(unsafe.Add(a, uint32(V&ac<<(uint(ad)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = b8 ^ (b9 ^ (ca ^ (cb ^ cc)))
	dx = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(s))) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(n))) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dC
	ae = b + 192
	af = b + 80
	ag = b - -64
	cd = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ai = 22
	f = 1020
	ce = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ai)%32))&f)+uint32(_consts[81])))
	aj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ak = 14
	cf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ak)%32))&f)+uint32(_consts[82])))
	al = *(*int32)(unsafe.Add(a, uint32(af)+4))
	am = 6
	cg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(am)%32))&f)+uint32(_consts[83])))
	an = *(*int32)(unsafe.Add(a, uint32(af)))
	ao = 255
	ap = 2
	ch = *(*int32)(unsafe.Add(a, uint32(an&ao<<(uint(ap)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ae))) = cd ^ (ce ^ (cf ^ (cg ^ ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ai)%32))&f)+uint32(_consts[81])))
	ck = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(ak)%32))&f)+uint32(_consts[82])))
	cl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(am)%32))&f)+uint32(_consts[83])))
	cm = *(*int32)(unsafe.Add(a, uint32(al&ao<<(uint(ap)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ci ^ (cj ^ (ck ^ (cl ^ cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	co = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ai)%32))&f)+uint32(_consts[81])))
	cp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(ak)%32))&f)+uint32(_consts[82])))
	cq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ah)>>(uint(am)%32))&f)+uint32(_consts[83])))
	cr = *(*int32)(unsafe.Add(a, uint32(aj&ao<<(uint(ap)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cn ^ (co ^ (cp ^ (cq ^ cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aj)>>(uint(ai)%32))&f)+uint32(_consts[81])))
	cu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(al)>>(uint(ak)%32))&f)+uint32(_consts[82])))
	cv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(an)>>(uint(am)%32))&f)+uint32(_consts[83])))
	cw = *(*int32)(unsafe.Add(a, uint32(ah&ao<<(uint(ap)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cs ^ (ct ^ (cu ^ (cv ^ cw)))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(r))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dI
	aq = b + 192
	ar = b + 48
	as = b + 32
	cx = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	au = 22
	g = 1020
	cy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(au)%32))&g)+uint32(_consts[81])))
	av = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	aw = 14
	cz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(aw)%32))&g)+uint32(_consts[82])))
	ax = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	ay = 6
	cA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(ay)%32))&g)+uint32(_consts[83])))
	az = *(*int32)(unsafe.Add(a, uint32(ar)))
	aA = 255
	aB = 2
	cB = *(*int32)(unsafe.Add(a, uint32(az&aA<<(uint(aB)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aq))) = cx ^ (cy ^ (cz ^ (cA ^ cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(au)%32))&g)+uint32(_consts[81])))
	cE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(aw)%32))&g)+uint32(_consts[82])))
	cF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(ay)%32))&g)+uint32(_consts[83])))
	cG = *(*int32)(unsafe.Add(a, uint32(ax&aA<<(uint(aB)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cC ^ (cD ^ (cE ^ (cF ^ cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(au)%32))&g)+uint32(_consts[81])))
	cJ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(aw)%32))&g)+uint32(_consts[82])))
	cK = *(*int32)(unsafe.Add(a, uint32(int32(uint32(at)>>(uint(ay)%32))&g)+uint32(_consts[83])))
	cL = *(*int32)(unsafe.Add(a, uint32(av&aA<<(uint(aB)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cH ^ (cI ^ (cJ ^ (cK ^ cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(as)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(av)>>(uint(au)%32))&g)+uint32(_consts[81])))
	cO = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ax)>>(uint(aw)%32))&g)+uint32(_consts[82])))
	cP = *(*int32)(unsafe.Add(a, uint32(int32(uint32(az)>>(uint(ay)%32))&g)+uint32(_consts[83])))
	cQ = *(*int32)(unsafe.Add(a, uint32(at&aA<<(uint(aB)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cM ^ (cN ^ (cO ^ (cP ^ cQ)))
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(o))) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(i))) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dO
	aC = b + 192
	aD = b + 16
	cR = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	aF = 22
	h = 1020
	cS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aF)%32))&h)+uint32(_consts[81])))
	aG = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aH = 14
	cT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aH)%32))&h)+uint32(_consts[82])))
	aI = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aJ = 6
	cU = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aJ)%32))&h)+uint32(_consts[83])))
	aK = *(*int32)(unsafe.Add(a, uint32(aD)))
	aL = 255
	aM = 2
	cV = *(*int32)(unsafe.Add(a, uint32(aK&aL<<(uint(aM)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cR ^ (cS ^ (cT ^ (cU ^ cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aF)%32))&h)+uint32(_consts[81])))
	cY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aH)%32))&h)+uint32(_consts[82])))
	cZ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aJ)%32))&h)+uint32(_consts[83])))
	c0 = *(*int32)(unsafe.Add(a, uint32(aI&aL<<(uint(aM)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = cW ^ (cX ^ (cY ^ (cZ ^ c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aF)%32))&h)+uint32(_consts[81])))
	c3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aH)%32))&h)+uint32(_consts[82])))
	c4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>(uint(aJ)%32))&h)+uint32(_consts[83])))
	c5 = *(*int32)(unsafe.Add(a, uint32(aG&aL<<(uint(aM)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = c1 ^ (c2 ^ (c3 ^ (c4 ^ c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aG)>>(uint(aF)%32))&h)+uint32(_consts[81])))
	c8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>(uint(aH)%32))&h)+uint32(_consts[82])))
	c9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aK)>>(uint(aJ)%32))&h)+uint32(_consts[83])))
	da = *(*int32)(unsafe.Add(a, uint32(aE&aL<<(uint(aM)%32))+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = c6 ^ (c7 ^ (c8 ^ (c9 ^ da)))
	db = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aT ^ db
	dc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = aQ ^ dc
	dd = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aO ^ dd
	de = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aR ^ de
	m.G0 = b + 224
	return
}
func Fn27626(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var T, c, p, U, V, W, X, q, Y, Z, aa, ab, ac, ad, r, ae int32
	var af, s, t, u, b, v, j, ag, w, ah, x, g, e, y, ai, aj int32
	var z, k, A, ak, h, al, am, an, ao, ap, aq, ar, as, at, au, av int32
	var B, aw, ax, ay, az, C, aA, aB, d int32
	var D, E, F, i, G, aC, H, l, I, J, K, aD, aE, aF, aG, aH int64
	var aI, n, aJ, L, N, aK, O, P, Q, o, R, S, f int64
	_ = al
	T = m.G0
	c = T - 48
	m.G0 = c
	if l4 == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l4)))
	if U == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if V == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if W == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if X != 0 {
		goto m
	}
e:
	q = 0
	if l5 != 0 {
		goto n
	}
o:
	d = q
a:
	m.G0 = c + 48
	return d
l:
	p = 0
	if l5 != 0 {
		goto p
	}
q:
	d = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto q
m:
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if Y == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aa == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	if ab == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	if ac == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+44))
	if ad != 0 {
		goto g
	}
c:
	r = 0
	if l5 != 0 {
		goto r
	}
s:
	d = r
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto o
g:
	if l0 != 0 {
		goto t
	}
	if l1 != 0 {
		goto h
	}
	t = 0
	if l5 != 0 {
		goto u
	}
v:
	d = t
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto s
h:
	if l2 < 0 {
		goto w
	}
	b = Fn27977(m, 176)
	a = m.M
	if b == 0 {
		goto x
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l0 == j {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	w = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	if w != 0 {
		goto i
	}
	x = 0
	if l5 != 0 {
		goto y
	}
z:
	Fn27978(m, b)
	a = m.M
	d = x
	goto a
t:
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if ae != 0 {
		goto A
	}
B:
	s = 0
	if l5 != 0 {
		goto C
	}
D:
	d = s
	goto a
A:
	af = *(*int32)(unsafe.Add(a, uint32(l4)+40))
	if af != 0 {
		goto h
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto D
u:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto v
w:
	u = 0
	if l5 != 0 {
		goto E
	}
F:
	d = u
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto F
x:
	v = 0
	if l5 != 0 {
		goto G
	}
H:
	d = v
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto H
i:
	D = 0
	if D < l3 {
		goto I
	}
	E = D
J:
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	g = b + 32
	F = -1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = i
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if G != 0 {
		goto K
	}
L:
	e = b + 120
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	y = b + 96
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = 85899345927
	aj = m.G0
	z = aj - 16
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	k = c
	l = int64(1) << (uint(base.I64_extend_i32_u(int32(14))) % 64)
M:
	A = k + 4
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	I = int64(*(*int32)(unsafe.Add(a, uint32(k))))
	if 0 <= I {
		k = A
		l = l | int64(1)<<(uint(I)%64)
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | 63
	J = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	ak = m.G0
	h = ak - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J
	K = 1000000000
	al = Fn27713(m, 0, K, h+8)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aE = base.I64_div_u_s(aD, K)
	m.G0 = h + 16
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aE
	an = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	ao = m.T0[an].(func(*base.Module, int32, int32) int32)(m, b, c+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto f
	}
	if ao == 0 {
		goto N
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ar == 0 {
		goto O
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if n&16 == 0 {
		goto P
	}
	N = n
Q:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if av == 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 16639
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	P = *(*int64)(unsafe.Add(a, uint32(b)+144))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if uint64(O) < uint64(P+Q) {
		goto S
	}
	o = 540927
	if P != 0 {
		f = o
		goto b
	}
	if l3 != -2 {
		goto T
	}
U:
	if l2 != 0 {
		f = o
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ax == 0 {
		f = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if ay != 0 {
		goto V
	}
	S = 540927
W:
	f = S
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | 262144
	az = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if az == 0 {
		goto j
	}
	if f&256 == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | 393216
j:
	C = Fn27634(m, 18408, b, l5)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto f
	}
	if C != 0 {
		d = C
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn27978(m, aB)
	a = m.M
k:
	Fn27978(m, b)
	a = m.M
	d = 0
	goto a
f:
	return 0
y:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto z
I:
	E = l3
	goto J
K:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC | 4
	goto L
N:
	if l5 != 0 {
		goto X
	}
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn27978(m, aq)
	a = m.M
	goto k
X:
	aF = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l5))) = aF
	goto Y
O:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if as == 0 {
		goto d
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if aG != 0 {
		goto d
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+144))
	if aH != 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4)+48))
	if at == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 65535
	if e != 0 {
		goto Z
	}
aa:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f = aI
	goto b
d:
	if e != 0 {
		goto ab
	}
ac:
	au = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn27978(m, au)
	a = m.M
	goto k
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 44
	*(*int32)(unsafe.Add(a, uint32(e))) = 5
	goto ac
P:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aJ
	L = n | 16
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = L
	goto Q
R:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f = aK | 524288
	goto b
S:
	B = 0
	if l5 != 0 {
		goto ad
	}
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn27978(m, aw)
	a = m.M
	Fn27978(m, b)
	a = m.M
	d = B
	goto a
ad:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto ae
T:
	R = O - Q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N | 4
	goto U
V:
	S = 589823
	goto W
}
func Fn27627(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var g, t, u, h, i, v, w, x, j, k, l, y, n, o, p, e int64
	var z, A, B, q, C, D, E, c, d, r, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, b int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, s, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, f, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6 int32
	g = 0
	switch l3 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	case 7:
		goto m
	case 8:
		goto n
	case 9:
		goto o
	case 10:
		goto p
	case 11:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	default:
	case 17:
		goto v
	case 18:
		b = g
		goto c
	case 19:
		goto w
	}
	if l0 != 0 {
		goto x
	}
b:
	b = -1
c:
	return b
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	S = m.T0[a5].(func(*base.Module, int32, int32, int64) int64)(m, l0, l1, l2)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	return S
s:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+44))
	R = m.T0[a2].(func(*base.Module, int32, int32) int64)(m, l0, a0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	return R
m:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	return Q
t:
	P = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	return P
i:
	if uint64(l2) < 64 {
		b = -1
		goto c
	}
	f = l0 + 120
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX != 0 {
		goto y
	}
	G = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = O
	return 64
r:
	if uint64(l2) <= 15 {
		goto z
	}
	if l1 == 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, aR, F, aS)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	return base.I64_extend_i32_u(aV) - 1
l:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if uint64(l2) < 16 {
		goto d
	}
	if l1 == 0 {
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch aL {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
	}
d:
	Fn27552(m, l0, 18, 0)
	a = m.M
A:
	d = -1
E:
	if d < 0 {
		b = -1
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if uint64(r^9223372036854775807) < uint64(d) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = d
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	aP = m.T0[aO].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, aM, d+r, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return base.I64_extend_i32_u(aP) - 1
p:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	m.T0[aI].(func(*base.Module, int32))(m, l0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = s
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn27978(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = s
	return 0
u:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	A = m.T0[aF].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	return A
g:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	if l != 0 {
		goto G
	}
	p = l2
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	e = m.T0[aB].(func(*base.Module, int32, int32, int64) int64)(m, l0, l1, p)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if e < 0 {
		goto I
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = z + e
	return e
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aq != 0 {
		goto J
	}
K:
	j = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto L
	}
M:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = k
	return k
w:
	if uint64(l2) <= 23 {
		goto N
	}
	v = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	return 24
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn27978(m, ak)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn27978(m, al)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if am != 0 {
		goto O
	}
P:
	Fn27978(m, l0)
	a = m.M
	return 0
j:
	if 8 <= uint64(l2) {
		goto Q
	}
	i = -1
R:
	return i
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	h = m.T0[af].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	if h != 0 {
		b = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	Fn27978(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	return 0
h:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa == 0 {
		b = g
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.T0[ac].(func(*base.Module, int32))(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	return 0
v:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == 0 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	u = m.T0[Z].(func(*base.Module, int32, int64) int64)(m, l0, l2)
	a = m.M
	return u
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if T == 0 {
		goto T
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	t = m.T0[V].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return t
T:
	if l0 != 0 {
		goto U
	}
V:
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto V
a:
	return 0
S:
	if l0 != 0 {
		goto W
	}
X:
	goto b
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 20
	goto X
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aj
	i = 8
	goto R
O:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	m.T0[ao].(func(*base.Module, int32))(m, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto P
N:
	if l0 != 0 {
		goto Y
	}
Z:
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto Z
J:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto b
	}
	goto K
L:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int64, int32) int32)(m, l0, av, j, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay == 0 {
		goto b
	}
	goto M
G:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	n = l - y
	if uint64(n) < uint64(l2) {
		goto aa
	}
	o = l2
ab:
	p = o
	goto H
aa:
	o = n
	goto ab
I:
	aD = *(*int32)(unsafe.Add(a, _consts[25]))
	if l0 != 0 {
		goto ac
	}
ad:
	return -1
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0))) = 5
	goto ad
e:
	if c < 0 {
		goto d
	}
	if uint64(c) <= uint64(q) {
		d = c
		goto E
	}
	goto d
B:
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = E
	goto e
D:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = D + q
	goto e
C:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = C + B
	goto e
F:
	if l0 != 0 {
		goto ae
	}
af:
	return -1
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 61
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	goto af
z:
	if l0 != 0 {
		goto ag
	}
ah:
	goto b
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 18
	goto ah
y:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l0 != 0 {
		goto ai
	}
aj:
	return -1
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = aY
	goto aj
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 28
	goto b
}
