//go:build !arm64 && !amd64

package p171

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p170"
	"unsafe"
)

func Fn322(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var n, aB, c, H, aC, aD, aE, aF, aG, b, r, I, J, aH, aI, aJ int32
	var K, s, L, g, N, O, d, P, Q, R, t, S, h, T, U, e int32
	var V, W, X, u, Y, i, Z, aa, f, ab, ac, ad, k, ae, aK, aL int32
	var af, o int32
	var aM, v, ag, ah, ai, aj, ak, w, al, am, an, l, aN, aO, ao, aP int64
	var x, aQ, aR, ap, aq, ar, as, at, au, av, aS, j, aw, p, aT, y int64
	var aU, aV, aW, ax, aX, aY, z, aZ, a0, a1, A, a2, a3, a4, a5, a6 int64
	var B, a7, a8, a9, ay, ba, bb, C, bc, bd, be, D, bf, bg, bh, bi int64
	var az, q, bj, E, bk, bl, bm, aA, bn, bo, F, bp, bq, br, G, bs int64
	var bt, bu, bv, bw, bx int64
	n = 0
	aB = m.G0
	c = aB - 336
	m.G0 = c
	base.MemoryFill(m, c+8, n, int32(104))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	aC = *(*int32)(unsafe.Add(a, uint32(H)+36))
	if aC == n {
		goto b
	}
	b = c + 112
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	v = 86400
	ag = base.I64_div_s(l1, v)
	ah = l1 - ag*v
	ai = ah >> 63
	aj = ai&v + ah
	I = base.I32_wrap_i64(aj)
	J = 60
	aH = base.I32_rem_u_s(I, J)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(aH)
	aI = base.I32_div_u_s(I, int32(3600))
	ak = base.I64_extend_i32_u(aI)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	aJ = base.I32_div_s(base.I32_wrap_i64(ak*4294963696+aj), J)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(aJ)
	w = ag + ai
	al = w + 719468
	if w < -719468 {
		goto c
	}
	am = al
d:
	an = base.I64_div_s(am, int64(146097))
	l = an*-146097 + al
	aN = base.I64_div_u_s(l, int64(36524))
	aO = base.I64_div_u_s(l, int64(146096))
	ao = 1460
	aP = base.I64_div_u_s(l, ao)
	x = l + aN - (aO + aP)
	aQ = base.I64_div_u_s(x, ao)
	aR = base.I64_div_u_s(x, int64(36500))
	ap = base.I64_div_u_s(x, int64(365))
	aq = l - aQ + aR + ap*-365
	ar = aq*5 + 2
	if uint64(ar) < 1530 {
		goto e
	}
	as = -9
f:
	at = 153
	au = base.I64_div_u_s(ar, at)
	av = as + au
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aS = base.I64_div_u_s(au*at+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq - aS + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(base.B2i32(av < 3)) + (ap + an*400)
	j = *(*int64)(unsafe.Add(a, uint32(c)+112))
	aw = 1
	p = j - aw
	K = 8
	s = c + K
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	g = s + L<<3
	N = g + 56
	O = g + K
	d = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	P = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aT = Fn321(m, P, p)
	a = m.M
	y = p - aw
	aU = base.I64_div_s(y, int64(4))
	aV = base.I64_div_s(y, int64(-100))
	aW = base.I64_div_s(y, int64(400))
	ax = (p*365+aU+aV+aW)*86400 - 62167132800
	aX = int64(*(*int32)(unsafe.Add(a, uint32(P)+16)))
	aY = *(*int64)(unsafe.Add(a, uint32(d)+8))
	z = aT + ax + aX - aY
	Q = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aZ = Fn321(m, Q, p)
	a = m.M
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(Q)+16)))
	a1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	A = aZ + ax + a0 - a1
	if z < A {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = A
	*(*int64)(unsafe.Add(a, uint32(g+16))) = z
	a4 = int64(*(*int32)(unsafe.Add(a, uint32(d)+44)))
	*(*int64)(unsafe.Add(a, uint32(g+64))) = a4
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(d)+40)))
	*(*int64)(unsafe.Add(a, uint32(N))) = a5
h:
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 2
	R = 8
	t = c + R
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	h = t + S<<3
	T = h + 56
	U = h + R
	e = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	V = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a6 = Fn321(m, V, j)
	a = m.M
	B = j - 1
	a7 = base.I64_div_s(B, int64(4))
	a8 = base.I64_div_s(B, int64(-100))
	a9 = base.I64_div_s(B, int64(400))
	ay = (j*365+a7+a8+a9)*86400 - 62167132800
	ba = int64(*(*int32)(unsafe.Add(a, uint32(V)+16)))
	bb = *(*int64)(unsafe.Add(a, uint32(e)+8))
	C = a6 + ay + ba - bb
	W = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bc = Fn321(m, W, j)
	a = m.M
	bd = int64(*(*int32)(unsafe.Add(a, uint32(W)+16)))
	be = *(*int64)(unsafe.Add(a, uint32(e)+24))
	D = bc + ay + bd - be
	if C < D {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = D
	*(*int64)(unsafe.Add(a, uint32(h+16))) = C
	bh = int64(*(*int32)(unsafe.Add(a, uint32(e)+44)))
	*(*int64)(unsafe.Add(a, uint32(h+64))) = bh
	bi = int64(*(*int32)(unsafe.Add(a, uint32(e)+40)))
	*(*int64)(unsafe.Add(a, uint32(T))) = bi
j:
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 2
	az = 1
	q = j + az
	X = 8
	u = c + X
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	i = u + Y<<3
	Z = i + 56
	aa = i + X
	f = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bj = Fn321(m, ab, q)
	a = m.M
	E = q - az
	bk = base.I64_div_s(E, int64(4))
	bl = base.I64_div_s(E, int64(-100))
	bm = base.I64_div_s(E, int64(400))
	aA = (q*365+bk+bl+bm)*86400 - 62167132800
	bn = int64(*(*int32)(unsafe.Add(a, uint32(ab)+16)))
	bo = *(*int64)(unsafe.Add(a, uint32(f)+8))
	F = bj + aA + bn - bo
	ac = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bp = Fn321(m, ac, q)
	a = m.M
	bq = int64(*(*int32)(unsafe.Add(a, uint32(ac)+16)))
	br = *(*int64)(unsafe.Add(a, uint32(f)+24))
	G = bp + aA + bq - br
	if F < G {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(aa))) = G
	*(*int64)(unsafe.Add(a, uint32(i+16))) = F
	bu = int64(*(*int32)(unsafe.Add(a, uint32(f)+44)))
	*(*int64)(unsafe.Add(a, uint32(i+64))) = bu
	bv = int64(*(*int32)(unsafe.Add(a, uint32(f)+40)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bv
l:
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 2
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(ad) < 2 {
		o = n
		goto a
	}
	k = c - -64
	ae = ad - 1
m:
	bw = *(*int64)(unsafe.Add(a, uint32(k-40)))
	if l1 < bw {
		goto n
	}
	af = ae - 1
	if af != 0 {
		k = k + 8
		ae = af
		goto m
	}
	o = n
a:
	m.G0 = c + 336
	return o
b:
	if l2 != 0 {
		goto o
	}
p:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(H)+40))
	o = aF + aG*20
	goto a
o:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aM = *(*int64)(unsafe.Add(a, uint32(aD+aE<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aM
	goto p
c:
	am = w + 573372
	goto d
e:
	as = 3
	goto f
g:
	*(*int64)(unsafe.Add(a, uint32(O))) = z
	*(*int64)(unsafe.Add(a, uint32(g+16))) = A
	a2 = int64(*(*int32)(unsafe.Add(a, uint32(d)+44)))
	*(*int64)(unsafe.Add(a, uint32(N))) = a2
	a3 = int64(*(*int32)(unsafe.Add(a, uint32(d)+40)))
	*(*int64)(unsafe.Add(a, uint32(g+64))) = a3
	goto h
i:
	*(*int64)(unsafe.Add(a, uint32(U))) = C
	*(*int64)(unsafe.Add(a, uint32(h+16))) = D
	bf = int64(*(*int32)(unsafe.Add(a, uint32(e)+44)))
	*(*int64)(unsafe.Add(a, uint32(T))) = bf
	bg = int64(*(*int32)(unsafe.Add(a, uint32(e)+40)))
	*(*int64)(unsafe.Add(a, uint32(h+64))) = bg
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(aa))) = F
	*(*int64)(unsafe.Add(a, uint32(i+16))) = G
	bs = int64(*(*int32)(unsafe.Add(a, uint32(f)+44)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bs
	bt = int64(*(*int32)(unsafe.Add(a, uint32(f)+40)))
	*(*int64)(unsafe.Add(a, uint32(i+64))) = bt
	goto l
n:
	if l2 != 0 {
		goto q
	}
r:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	o = aK + aL*20
	goto a
q:
	bx = *(*int64)(unsafe.Add(a, uint32(k-48)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bx
	goto r
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, K, L, u, N, v, d, n, w, o, x, b, f, p, y, z int32
	var g, q, e, h, A, B, O, C, P, D, Q, R, r, s, t, E int32
	var S, T, F, G, H, I, i, j, k, l, J int32
	c = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = Fn15875(m, l0+24, K)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(L)+4))
	N = *(*int32)(unsafe.Add(a, uint32(u)+88))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+92)))
	d = 2
	if l4 <= 0 {
		i = c
		j = c
		k = d
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if n == 0 {
		i = c
		j = c
		k = d
		goto a
	}
	if uint32(l4-1) < uint32(n) {
		i = c
		j = c
		k = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l3 + 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	if v <= 0 {
		l = d
		goto b
	}
	w = v
	o = N
d:
	x = w - 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(x) < uint32(b) {
		l = d
		goto b
	}
	f = o + 1
	if b == 0 {
		goto c
	}
	p = l3
	y = l4
e:
	z = y - 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32(z) < uint32(g) {
		goto c
	}
	q = p + 1
	if g == b {
		goto f
	}
g:
	H = z - g
	if H == 0 {
		goto c
	}
	p = q + g
	y = H
	goto e
b:
	if l != 1 {
		goto h
	}
	J = 0
i:
	return J
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(i)
	l = k
	goto b
j:
	l = d
	goto b
c:
	I = x - b
	if I != 0 {
		w = I
		o = b + f
		goto d
	}
	goto j
k:
	i = b
	j = f
	k = 1
	goto a
f:
	e = 0
	if b == e {
		goto l
	}
	if b != 1 {
		goto m
	}
	t = e
	E = e
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q+t))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	F = E | (S ^ T)
o:
	G = F
p:
	if G == 0 {
		goto k
	}
	goto g
l:
	G = 0
	goto p
m:
	h = e
	A = e
q:
	B = q + h
	O = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = f + h
	P = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	D = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B+D))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(C+D))))
	r = A | (O ^ P) | (Q ^ R)
	s = h + 2
	if b&-2 != s {
		h = s
		A = r
		goto q
	}
	if b&1 == 0 {
		F = r
		goto o
	}
	t = s
	E = r
	goto n
h:
	J = 3
	goto i
}
func Fn1207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, d, c, I, J, o, K, L, N, p, q, r int32
	var e, f, s, O, t, P, u, g, v, h, Q, w, x, y, i, j int32
	var z, R, A, S, B, k, C, l, T, U, V, n, D int32
	E = m.G0
	b = E - 16
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	G = Fn9565(m, F, 9041110, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	if G != -1 {
		goto g
	}
h:
	m.G0 = b + 16
	return
f:
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch I {
	case 0:
		goto b
	default:
	case 3:
		goto i
	}
a:
	n = 0
c:
	if n != 0 {
		goto j
	}
	D = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto h
b:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if p == 3 {
		goto l
	}
	w = p
m:
	if w != 4 {
		goto a
	}
	x = d + 16
	y = 8807189
	if x == y {
		goto n
	}
	i = x
	j = y
	z = 4
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[1]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[1]))))
	if A == B {
		goto p
	}
	l = A - B
d:
	if l != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 3 {
		goto a
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+18))))
	if U^11825|(V^48) != 0 {
		goto a
	}
	n = 1
	goto c
i:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	o = c + 18
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if J^11825|(K^48) == 0 {
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if L^11826|(N^48) != 0 {
		goto a
	}
	goto b
l:
	q = d + 16
	r = 9081802
	if q == r {
		goto q
	}
	e = q
	f = r
	s = 3
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[1]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[1]))))
	if t == u {
		goto s
	}
	h = t - u
e:
	if h == 0 {
		n = 1
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = Q
	goto m
q:
	h = 0
	goto e
t:
	h = 0
	goto e
s:
	g = 1
	v = s - g
	if v != 0 {
		e = e + g
		f = f + g
		s = v
		goto r
	}
	goto t
n:
	l = 0
	goto d
u:
	l = 0
	goto d
p:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto o
	}
	goto u
j:
	D = 3
	goto k
}
func Fn1538(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j, k, l, n int32
	c = m.G0
	a = c - 128
	m.G0 = a
	Fn7601(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 9081764
	Fn7603(m, 2, a+112)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 9160319
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8671682
	Fn7603(m, 2, a+96)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = 9184152
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 8671465
	Fn7603(m, 2, a+80)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8447732
	Fn7603(m, 2, a - -64)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 8447444
	Fn7603(m, 2, a+48)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8447411
	Fn7603(m, 2, a+32)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 8447619
	Fn7603(m, 2, a+16)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 8930257
	*(*int32)(unsafe.Add(b, uint32(a))) = 8447760
	Fn7603(m, 2, a)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn7604(m)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		m.G0 = a + 128
		return
	}
a:
	return
}
func Fn1550(m *base.Module, l0 int32) {
	a := m.M
	var n, o, e, p, q, f, r, g, b, s, h, t, i, u, v, w int32
	var j, c, x, k, l, y, z, A, B, C, D, d, E int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto f
	}
	e = m.G0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(e) <= uint32(p) {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto c
	}
	b = g
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch s - 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = D
d:
	if d != 0 {
		b = d
		goto h
	}
c:
	m.G0 = e
k:
	E = m.G0
	m.G0 = E + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q != 0 {
		goto c
	}
	f = 0
	Fn11878(m, f, 9138415, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = e
		goto k
	}
a:
	return
i:
	Fn1550(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if h != 0 {
		goto l
	}
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12516(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		d = i
		goto d
	}
	Fn12477(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = i
	goto d
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto b
	}
	c = j
o:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 3 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	l = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if l != 0 {
		goto p
	}
q:
	Fn12516(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto r
	}
e:
	if k != 0 {
		c = k
		goto o
	}
	goto b
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto n
	}
	goto m
p:
	Fn12543(m, b, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto q
r:
	Fn12477(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, i, j, aq, f, t, ar, u, v, S, as, T, U, V, w, x int32
	var at, y, W, z, A, X, au, B, Y, av, k, c, aw, d, C, ax int32
	var ay, D, E, Z, az, aa, ab, ac, F, G, aA, H, ad, l, e, b int32
	var aB, n, aC, o, aD, aE, ae, aF, af, ag, g, aG, aH, aI, aJ, ah int32
	var aK, p, aL, h, I, aM, J, K, ai, aN, aj, ak, al, L, N, aO int32
	var O, am, P, Q, an, aP, R, ao, aQ int32
	var q, r, s int64
	_ = aG
	ap = m.G0
	i = ap - 16
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = m.G0
	f = aq - 32
	q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == 0 {
		goto h
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ar != 0 {
		goto i
	}
	A = 0
j:
	X = A + 1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	if au == t {
		A = X
		goto j
	}
	B = X - 1
c:
	Y = B + l1
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if av != 0 {
		goto k
	}
l:
	m.G0 = i + 16
	return
h:
	B = 0
	goto c
i:
	u = j + 1
	v = t
m:
	S = f + int32(uint32(v)>>3)&28
	as = *(*int32)(unsafe.Add(a, uint32(S)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(as) | int64(T<<(uint(v)%32)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if U != 0 {
		u = u + T
		v = U
		goto m
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V == 0 {
		z = l1
		goto d
	}
	w = l1
	x = V
n:
	at = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(x)>>3)&28)))
	if int32(uint32(at)>>(uint(x)%32))&1 == 0 {
		z = w
		goto d
	}
	y = w + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if W != 0 {
		w = y
		x = W
		goto n
	}
	z = y
d:
	B = z - l1
	goto c
k:
	k = j
	c = Y
o:
	aw = m.G0
	d = aw - 32
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C != 0 {
		goto p
	}
q:
	ay = Fn28014(m, c, base.I32_extend8_s(C))
	a = m.M
	l = ay
a:
	m.G0 = d + 32
	e = l - c
	b = Fn9490(m, e&-8+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	n = b + 16
	if e != 0 {
		goto r
	}
s:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(aC)
	if l2 != 0 {
		goto t
	}
	ag = 262
u:
	g = e + c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	aG = Fn11291(m, l0, b, i)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aI&64 != 0 {
		goto e
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
e:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	aL = m.G0
	h = aL - 32
	s = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(h))) = s
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I == 0 {
		goto v
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if aM != 0 {
		goto w
	}
	Q = 0
x:
	an = Q + 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g+Q))))
	if aP == I {
		Q = an
		goto x
	}
	R = an - 1
f:
	ao = R + g
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if aQ != 0 {
		k = p
		c = ao
		goto o
	}
	goto l
y:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	D = k + 1
	E = C
z:
	Z = d + int32(uint32(E)>>3)&28
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = int32(int64(az) | int64(aa<<(uint(E)%32)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ab != 0 {
		D = D + aa
		E = ab
		goto z
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac == 0 {
		l = c
		goto a
	}
	F = c
	G = ac
A:
	aA = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(G)>>3)&28)))
	if int32(uint32(aA)>>(uint(G)%32))&1 != 0 {
		l = F
		goto a
	}
	H = F + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ad != 0 {
		F = H
		G = ad
		goto A
	}
	l = H
	goto a
p:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ax != 0 {
		goto y
	}
	goto q
b:
	return
r:
	base.MemoryCopy(m, n, c, e)
	goto s
t:
	if e != 0 {
		goto B
	}
C:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aF&64 != 0 {
		goto D
	}
	af = 262
E:
	ag = af
	goto u
B:
	o = n
F:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aE)
	ae = o + 1
	if uint32(ae) < uint32(n+e) {
		o = ae
		goto F
	}
	goto C
D:
	af = 6
	goto E
v:
	R = 0
	goto f
w:
	J = p + 1
	K = I
G:
	ai = h + int32(uint32(K)>>3)&28
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = int32(int64(aN) | int64(aj<<(uint(K)%32)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ak != 0 {
		J = J + aj
		K = ak
		goto G
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al == 0 {
		P = g
		goto g
	}
	L = g
	N = al
H:
	aO = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(N)>>3)&28)))
	if int32(uint32(aO)>>(uint(N)%32))&1 == 0 {
		P = L
		goto g
	}
	O = L + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am != 0 {
		L = O
		N = am
		goto H
	}
	P = O
g:
	R = P - g
	goto f
}
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, n, b, o, p, d, e, q, c, r, s, h, f, i, t, j int32
	var u, k, v, w, x, y, z, l int32
	g = 0
	n = m.G0
	b = n - 48
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if o == 1 {
		goto c
	}
	l = g
d:
	m.G0 = b + 48
	return l
c:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = p
	e = g
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn2968(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if e != 0 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 1 {
		goto h
	}
b:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 758
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	i = c
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		i = j
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn2966(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn2966(m, y)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		l = v
		goto d
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	goto g
h:
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h != 0 {
		d = h
		e = c
		goto e
	}
	goto b
	goto b
}
func Fn2398(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, j, b, k, l, n, o, g, p, q, r, c, d, s, h, t int32
	var u, i, v, w, x, e, y, z, A, B int32
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn2376(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9566(m, l, g, 8713218, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	d = c - 16
	Fn2376(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if h == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = c - 12
	Fn24994(m, h, w, x, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[6])) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(c-12)))
	*(*int32)(unsafe.Add(a, _consts[6])) = t
	Fn2384(m, d, 8895340)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn11878(m, i, 8895340, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	Fn2384(m, d, 8783680)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, p, c, q, g, r, h, s, f, t, i, u, j, v, w int32
	var x, k, y, l, z, n, A, o, B, d int32
	e = -1
	b = Fn2407(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	c = Fn2407(m, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	i = 16
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = 1
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = Fn24383(m, t, b+i, int32(uint32(u)>>(uint(j)%32)), c+i, int32(uint32(v)>>(uint(j)%32)))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&64 != 0 {
		d = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = f
		goto b
	}
	if n&128 != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = f
b:
	return d
a:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		d = e
		goto b
	}
	if g&128 != 0 {
		goto g
	}
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return -1
g:
	Fn28045(m, b)
	a = m.M
	return -1
e:
	Fn28045(m, b)
	a = m.M
	goto c
f:
	Fn28045(m, c)
	a = m.M
	return 0
}
func Fn2470(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, j, q, r, s, t, k, g, i, l, u, h, v, w, x int32
	var y, b, z, A, B, C, D, E, F, G, n, d, H, e, f, I int32
	var o, J int32
	p = m.G0
	c = p - 144
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 127
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	Fn2385(m, j-8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = j - 56
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	if g == 0 {
		goto f
	}
	i = c + 15
	l = c + 8
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if u <= 0 {
		goto g
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < b {
		goto h
	}
	e = int32(*(*int8)(unsafe.Add(a, uint32(c)+15)))
	f = Fn9490(m, e&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	o = f + 16
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(J)
d:
	m.G0 = c + 144
	return
e:
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto d
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
g:
	h = int32(*(*int8)(unsafe.Add(a, uint32(g)+61)))
	if h <= 0 {
		goto k
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if w < h {
		goto l
	}
	if h != 0 {
		goto m
	}
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+61)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
	goto c
k:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(v)
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(g)+20))
	base.MemoryCopy(m, c+16, x, h)
	goto n
h:
	if uint32(b) <= 31 {
		goto o
	}
	if uint32(b+128) <= 8 {
		goto p
	}
	if uint32(b-65536) <= 34 {
		goto q
	}
	if uint32(b-65792) <= 32 {
		goto r
	}
	if uint32(b-66048) <= 13 {
		goto s
	}
	if uint32(b-66304) <= 21 {
		goto t
	}
	if uint32(b-66560) <= 8 {
		goto u
	}
	if b&-2 == 66816 {
		goto v
	}
	n = 9007263
w:
	d = n
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn2456(m, k, b, 8577432, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
o:
	z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[8])))
	d = z
	goto a
p:
	A = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[9])))
	d = A
	goto a
q:
	B = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[10])))
	d = B
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[11])))
	d = C
	goto a
s:
	D = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[12])))
	d = D
	goto a
t:
	E = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[13])))
	d = E
	goto a
u:
	F = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[14])))
	d = F
	goto a
v:
	G = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[15])))
	n = G
	goto w
i:
	base.MemoryCopy(m, o, c+16, e)
	goto j
}
func Fn2499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, w, x, y, g, z, h, A, c, f, i, B, j, k, C, l int32
	var n, o, p, D, E, d, e, q, r, F, s, G, t, H, u, I int32
	var v, J, K, L, N int32
	b = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < b {
		goto d
	}
	Fn2376(m, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != g {
		goto e
	}
	c = l0 + 48
	f = 0
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 8 {
		goto f
	}
	switch i - 1 {
	case 0:
		d = f
		e = b
		goto b
	default:
	case 5:
		goto g
	}
	j = 1
	k = Fn9547(m, c, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if k != 0 {
		d = f
		e = k
		goto b
	}
	l = 9
	n = c
	o = j
	p = 35
h:
	Fn9530(m, l, o, 0, p, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	N = m.G0
	m.G0 = N + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = q - 32
	Fn2376(m, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = q - 24
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G == 0 {
		goto i
	}
	u = Fn2564(m, d, e, r, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if u == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+92))
	m.T0[K].(func(*base.Module, int32, int32))(m, v, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
f:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	d = E
	e = b
	goto b
e:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = g
	n = b
	o = b
	p = 0
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	d = f
	e = B
	goto b
i:
	t = 0
	Fn11878(m, t, 8598238, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn2679(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, e, t, u, h, v int32
	var i, c, d, w, j, x int32
	f = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	Fn2376(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9566(m, n, g, 9069318, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn2376(m, e-32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e-24)))
	if u == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-20)))
	if i != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	h = 0
	Fn11878(m, h, 8598378, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(e-16)))
	d = Fn9490(m, c&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(x)
	goto b
g:
	base.MemoryCopy(m, j, i, c)
	goto h
}
func Fn2772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, v, b, w, h, i, x, d, y, z, j, k, A, e, B, f int32
	var C, l, n, D, E, o, p, q, r, s, t, u, F, G, g, H int32
	var I int32
	c = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Fn2376(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto f
	}
	j = 1
	k = Fn9547(m, d, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto c
	}
	o = d
	p = j
	q = 4
g:
	r = 9
	s = o
	t = q
	u = p
h:
	Fn9530(m, r, u, 0, t, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
b:
	H = Fn2773(m, e+16, B, g, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = G
	goto b
e:
	i = 1
	Fn9529(m, i, 2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	r = i
	s = c
	t = c
	u = c
	goto h
c:
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h == 1 {
		goto j
	}
	f = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto k
	}
	n = 2
	D = Fn9553(m, f, b+12, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	o = f
	p = n
	q = 0
	goto g
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = z
	goto c
j:
	g = 0
	goto b
k:
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	g = l
	goto b
}
func Fn3055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, S, d, T, b, U, V, W, X, v, p, g, w, e, x, y int32
	var Y, Z, z, q, A, aa, i, B, j, C, ab, D, ac, E, ad, c int32
	var ae, af, ag, k, r, l, ah, ai, aj, ak, F, G, al, am, H, an int32
	var ao, ap, s, h, I, f, J, K, aq, ar, L, t, N, as, n, O int32
	var o, P, at, Q, au, R int32
	_, _ = W, af
	u = 0
	S = m.G0
	d = S - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = u
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*uint8)(unsafe.Add(a, uint32(T)+51)) = uint8(u)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if U == 27 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if ap == 14 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s == 0 {
		goto a
	}
	if l2 == s {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(s)+24))
	I = 511
	f = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	J = 261632
	K = 133955584
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		t = h&I + f&I | (h&J + f&J | (h&K + f&K | f&-134217728))
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ar == 1 {
		t = f | h
		goto b
	}
	if uint32(f) < uint32(h) {
		goto l
	}
	L = f
m:
	t = L
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	n = l2
p:
	O = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if O != 0 {
		n = O
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if o != 0 {
		goto q
	}
	R = 0
r:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
s:
	m.G0 = d + 32
	return 0
g:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 20860240
	W = Fn3012(m, V, 8652658, d+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto h
	}
c:
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto d
	}
	if l2 == p {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(p)+24))
	w = 511
	e = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	x = 261632
	y = 133955584
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y == 0 {
		q = g&w + e&w | (g&x + e&x | (g&y + e&y | e&-134217728))
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z == 1 {
		q = e | g
		goto e
	}
	if uint32(e) < uint32(g) {
		goto t
	}
	z = e
u:
	q = z
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	i = l2
x:
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if B != 0 {
		i = B
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	if j != 0 {
		goto y
	}
	E = 0
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = 20860240
	af = Fn3012(m, ae, 9257928, d)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if r != 0 {
		goto A
	}
B:
	if k != 0 {
		goto C
	}
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == ah {
		goto E
	}
F:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if c == aj {
		goto G
	}
H:
	Fn3034(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = F - 52
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) <= uint32(al) {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(am) <= uint32(G) {
		goto f
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(F-H))) = uint8(H)
f:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+25)) = uint8(an)
	goto s
t:
	z = g
	goto u
v:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(aa)+28)) = A
	goto w
y:
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if ab == 7 {
		goto I
	}
	D = C*36 + 20860192
J:
	ac = *(*int32)(unsafe.Add(a, uint32(D)+16))
	E = ac
	goto z
I:
	D = C*36 + 20859488
	goto J
A:
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = k
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = r
	goto D
E:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = k
	goto H
j:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 0
	goto k
l:
	L = h
	goto m
n:
	as = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(as)+28)) = N
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(o)+24))
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at == 7 {
		goto K
	}
	Q = P*36 + 20860192
L:
	au = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	R = au
	goto r
K:
	Q = P*36 + 20859488
	goto L
}
func Fn3362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, q, r, s, c int64
	var d, e, f, g, t, i, j, k, b, h, u, l, v int32
	n = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e) <= uint32(d) {
		b = d
		h = d
		goto a
	}
	f = d
	g = d
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	i = t - 9
	if 23 < uint32(i) {
		b = f
		h = g
		goto a
	}
	if int32(1)<<(uint(i)%32)&8388627 == 0 {
		b = f
		h = g
		goto a
	}
	j = 1
	k = f + j
	if k != e {
		f = k
		g = g + j
		goto b
	}
	b = e
	h = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = u + (h - d)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if b != e {
		goto c
	}
d:
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if v != b {
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	return 0
}
func Fn3416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, l, g, j, d, n, e, o, p, h, k, f, q, i, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l == 45 {
		goto b
	}
	if uint32(c) < uint32(b+2) {
		goto c
	}
	i = b
d:
	r = 11553
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + 2
	return l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
b:
	if uint32(c) < uint32(b+3) {
		goto g
	}
	e = b
h:
	o = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(o)
	p = int32(*(*uint16)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2560
	return l1 + 1
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = c - g + 4099
	d = Fn3535(m, g, j)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d + j
	e = d + (b - g)
	goto h
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = c - h + 4098
	f = Fn3535(m, h, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + k
	i = f + (b - h)
	goto d
}
func Fn3500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, j, p, q, r, s, t, u, v, w, x, y, z, c, f int32
	var d, g, A, k, l, n, h, i, B, C, D, E, F, G, e int32
	var H, I, J, K, L, N int64
	o = m.G0
	b = o - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch j - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto c
	case 3:
		goto i
	case 4:
		goto f
	default:
	}
	if j == 101 {
		goto f
	}
	if j != 138 {
		goto c
	}
	p = Fn3518(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = p
b:
	m.G0 = b + 48
	return e
d:
	e = 1
	goto b
c:
	Fn3472(m, l0, l1, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
h:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(f) <= uint32(c) {
		goto j
	}
	d = c
	g = c
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	k = A - 9
	if 23 < uint32(k) {
		goto l
	}
	if int32(1)<<(uint(k)%32)&8388627 == 0 {
		goto m
	}
	l = 1
	n = d + l
	if n != f {
		d = n
		g = g + l
		goto k
	}
	h = f
	i = f
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B + (h - c)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if C != D {
		goto c
	}
	E = Fn3510(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = E
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	goto d
f:
	x = Fn3510(m, l0, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = x
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn3481(m, l0, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if u == 0 {
		goto n
	}
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+144)) = 3
	e = 1
	goto b
a:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto o
j:
	h = c
	i = c
	goto e
l:
	h = g
	i = d
	goto e
m:
	h = g
	i = d
	goto e
}
func Fn3549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, p, f, q, r, s, t, u, v, w, x, i, g, h, a, y int32
	var z, A, j, B, C, k, c, l, D, n, o, d int32
	e = 0
	p = m.G0
	f = p - 16
	m.G0 = f
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = l0
	if l2&4 != 0 {
		goto g
	}
	if uint32(l1) < 4 {
		goto d
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	if u|32 != 120 {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if v|32 != 110 {
		goto d
	}
	w = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if w != 45 {
		goto d
	}
	x = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if x != 45 {
		goto d
	}
	d = e
b:
	m.G0 = f + 16
	return d
e:
	d = 1
	goto b
d:
	i = l1 << 2
	if i == 0 {
		goto e
	}
	g = l0
h:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g + 4
	h = 0
	a = *(*int32)(unsafe.Add(b, uint32(g)))
	if a == 46 {
		d = h
		goto b
	}
	if 1114110 < uint32(a) {
		c = 21198224
		goto a
	}
	if uint32(a) <= 210041 {
		goto i
	}
	if uint32(a) < 917505 {
		goto c
	}
	if uint32(a) <= 983040 {
		goto j
	}
	if uint32(a) < 1048573 {
		goto c
	}
	k = 21198448
	if uint32(a) < 1048577 {
		c = k
		goto a
	}
	if uint32(a) < 1114109 {
		goto c
	}
	if a != 1114110 {
		c = k
		goto a
	}
c:
	c = 21198224
a:
	l = int32(*(*uint16)(unsafe.Add(b, uint32(c)+2)))
	if l != 0 {
		goto k
	}
	n = 2
l:
	switch n&255 - 1 {
	case 0:
		goto m
	default:
		d = h
		goto b
	case 4:
		goto f
	}
g:
	if 5 <= uint32(l1) {
		goto n
	}
	if l1 == 0 {
		goto e
	}
o:
	s = *(*int32)(unsafe.Add(b, uint32(l0)))
	if s == 45 {
		d = e
		goto b
	}
	t = *(*int32)(unsafe.Add(b, uint32(l0+l1<<2-4)))
	if t != 45 {
		goto d
	}
	d = e
	goto b
n:
	q = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if q == 45 {
		d = e
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if r != 45 {
		goto o
	}
	d = e
	goto b
f:
	o = *(*int32)(unsafe.Add(b, uint32(f)+12))
	if uint32(o) < uint32(l0+i) {
		g = o
		goto h
	}
	goto e
m:
	if l2&32 != 0 {
		d = h
		goto b
	}
	goto f
i:
	if uint32(a) <= 83526 {
		goto p
	}
	if uint32(a) < 90368 {
		goto c
	}
	if uint32(a) <= 101874 {
		goto q
	}
	if uint32(a) < 110576 {
		goto c
	}
	j = 2
	B = *(*int32)(unsafe.Add(b, uint32(a<<(uint(j)%32))+uint32(_consts[19])))
	c = B<<(uint(j)%32) + 21198224
	goto a
p:
	if uint32(a) <= 57344 {
		goto r
	}
	if uint32(a) < 63743 {
		goto c
	}
	z = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[20]))))
	c = z<<2 + 21198224
	goto a
r:
	y = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[21]))))
	c = y<<2 + 21198224
	goto a
q:
	A = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[22]))))
	c = A<<2 + 21198224
	goto a
j:
	if uint32(a) <= 917999 {
		goto s
	}
	if a != 983040 {
		goto c
	}
	c = 21198448
	goto a
s:
	C = int32(*(*uint16)(unsafe.Add(b, uint32(a<<1)+uint32(_consts[23]))))
	c = C<<2 + 21198224
	goto a
k:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[24]))))
	n = D
	goto l
}
func Fn3889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, c, g, q, k, r, d, l, s, A, B, t, C, u, v int32
	var w, x, e, y, h, f, b, i, z, j, n int32
	o = 0
	p = base.B2i32(l3 != o)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = g & -4
	k = c + q
	if q == o {
		goto c
	}
	if l3 == 0 {
		f = c
		b = l2
		i = p
		goto a
	}
	r = l2 + l3<<2
	d = c
	l = l2
d:
	s = -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	t = A<<24 | B<<16
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	u = t | C
	if 4294965248 <= uint32(u-57344) {
		goto e
	}
	v = u
f:
	if 1114112 <= uint32(t) {
		goto g
	}
	w = v
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	x = 4
	e = l + x
	y = base.B2i32(uint32(e) < uint32(r))
	h = d + x
	if uint32(k) <= uint32(h) {
		f = h
		b = e
		i = y
		goto a
	}
	if uint32(e) < uint32(r) {
		d = h
		l = e
		goto d
	}
	f = h
	b = e
	i = y
a:
	if f != k {
		j = f
		n = b
		goto b
	}
	z = 0
	if i&base.B2i32(g&3 != z) == z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	j = c + g
	n = b + 4
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + g - j
	return (n - l2) >> 2
c:
	f = c
	b = l2
	i = p
	goto a
e:
	v = s
	goto f
g:
	w = s
	goto h
i:
	j = k
	n = b
	goto b
}
func Fn3959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C, D int32
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9566(m, i, f, 9069318, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+68))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn3971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C, D int32
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9566(m, i, f, 9069318, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+132))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C int32
	var D int64
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9566(m, i, f, 9069318, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+80))
	D = m.T0[B].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(D)
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, i, j, k, f, l, n, o, d, e, p, q, r, s, t int32
	var u, v, w, g, x, y, z, h, A, B, C, D int32
	c = m.G0
	b = c + -64
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if j == 8 {
		goto c
	}
	f = 0
d:
	l = Fn9566(m, i, f, 9069318, c+-16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) <= 1 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(h)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+128))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
b:
	m.G0 = b - -64
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	Fn11878(m, 0, 8895217, c+-32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var I, g, J, K, u, L, l, v, N, O, c, d, w, x, P, y int32
	var h, e, Q, z, R, n, o, A, B, C, i, D, j, E, S, p int32
	var F, T, U, V, b, W, X, f, q, Y, r, Z, G, aa, s, t int32
	var k, H, ab, ac, ad, ae int32
	I = m.G0
	g = I - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	u = Fn11264(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if v != 0 {
		goto f
	}
g:
	Fn11805(m, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
h:
	m.G0 = g + 16
	return
a:
	return
i:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	Fn11878(m, 0, 8916315, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
f:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c = l0
	d = O
	w = v
j:
	x = 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	if P != x {
		k = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(y)+16))
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if h != e {
		goto k
	}
	p = y
l:
	F = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if F == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if U != V {
		k = c
		goto b
	}
	b = Fn11308(m, u, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b != 0 {
		goto m
	}
n:
	k = c + 4
b:
	H = w - 1
	if H != 0 {
		c = k
		d = d + (N<<1&8 ^ 24)
		w = H
		goto j
	}
	goto g
k:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if Q&1 != 0 {
		goto o
	}
	C = h
p:
	i = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(i == e)
	if i == e {
		j = D
		goto c
	}
	if i != 0 {
		C = i
		goto p
	}
	j = D
c:
	E = j
q:
	if E == 0 {
		k = c
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	p = S
	goto l
o:
	z = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if z == 0 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+288))
	n = R
	o = z - 1
s:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = base.B2i32(A == e)
	if A == e {
		j = B
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto s
	}
	j = B
	goto c
r:
	E = 0
	goto q
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if X == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if Y != 10 {
		goto t
	}
	if q != 1 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if G&65280 == 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	s = aa
	t = r
e:
	*(*int32)(unsafe.Add(a, uint32(t))) = s + 1
d:
	goto n
t:
	s = q
	t = f
	goto e
u:
	s = q
	t = f
	goto e
}
func Fn4076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, d, f, g, p, q, r, s, h, i, t, j, k, u, v int32
	var w, l, x, y, z, n, A, B, c int32
	var e int64
	o = m.G0
	b = o - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto c
	}
d:
	g = -1
	if l2 != 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11878(m, 0, 8916315, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 48
	return c
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= 1 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+856))
	y = *(*int32)(unsafe.Add(a, uint32(x)+120))
	e = m.T0[y].(func(*base.Module, int32) int64)(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if uint64(e) <= 2147483646 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	n = 0
	A = Fn11854(m, n, 8429447, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	c = n
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	h = -1
	if l2 != 0 {
		c = h
		goto a
	}
	i = 0
	Fn11878(m, i, 8479556, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = h
	goto a
g:
	k = -1
	if l2 != 0 {
		c = k
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = k
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(e)
	c = 0
	goto a
}
func Fn4239(m *base.Module) {
	a := m.M
	var g, b, c, l, n, o, d, p, e, f, x, y, h, z, A, q int32
	var B, C, r, D, E, i, s, t, j, k, u, F, G, v, w, H int32
	g = 0
	b = *(*int32)(unsafe.Add(a, _consts[26]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c <= g {
		goto a
	}
	l = c & 3
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 4 <= uint32(c) {
		goto b
	}
	s = g
c:
	t = s << 2
	j = o + t
	k = t + n
	u = l
d:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	v = 4
	w = u - 1
	if w != 0 {
		j = j + v
		k = k + v
		u = w
		goto d
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	return
b:
	d = 0
	p = g
e:
	e = d + n
	f = d + o
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	h = 4
	z = *(*int32)(unsafe.Add(a, uint32(f+h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(e+h))) = A
	q = 8
	B = *(*int32)(unsafe.Add(a, uint32(f+q)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(e+q))) = C
	r = 12
	D = *(*int32)(unsafe.Add(a, uint32(f+r)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(e+r))) = E
	i = p + h
	if c&2147483644 != i {
		d = d + 16
		p = i
		goto e
	}
	if l == 0 {
		goto a
	}
	s = i
	goto c
}
func Fn4269(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, q, r, g, j, s, t, k, h, b, u, v, l, w, d int32
	var e, x, n, y, i, z, A, o, B, f, C int32
	p = m.G0
	c = p - 4096
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, _consts[27]))
	m.T0[q].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == 0 {
		goto e
	}
	s = Fn28022(m, g)
	a = m.M
	if 4096 < uint32(s+1) {
		goto f
	}
	t = Fn28016(m, c, g)
	a = m.M
	k = t
g:
	h = k
d:
	b = *(*int32)(unsafe.Add(a, _consts[30]))
	if h != 0 {
		goto h
	}
	if b == 0 {
		goto i
	}
	i = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		f = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		f = i
		goto b
	}
	Fn9443(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = i
b:
	*(*int32)(unsafe.Add(a, _consts[30])) = f
i:
	C = 1
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(C)
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	m.G0 = c + 4096
	return
a:
	return
e:
	j = Fn28018(m, g)
	a = m.M
	if j != 0 {
		k = j
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	h = 0
	goto d
f:
	*(*int32)(unsafe.Add(a, _consts[29])) = 68
	h = 0
	goto d
h:
	if b == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if u&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	l = v - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	d = Fn28022(m, c)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto j
	}
k:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(y)
	f = e
	goto b
j:
	base.MemoryCopy(m, n, c, d)
	goto k
}
func Fn4288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, T, U, V, W, d, z, A, X, b, B, Y, Z, j, k int32
	var aa, C, l, D, e, f, ab, E, ac, ad, F, n, G, o, p, H int32
	var ae, af, I, g, J, K, ag, c, L, ah, ai, q, r, aj, N, s int32
	var O, h, i, ak, P, al, am, Q, t, R, u, v, S, an, ao, ap int32
	var w, aq int32
	_, _ = Y, ah
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == x {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[33]))
	U = Fn11259(m, T, y)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto i
	}
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9292470
	w = l1 + 8
d:
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq + 16
	return -1
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if W != 0 {
		goto j
	}
k:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	if af == 0 {
		goto l
	}
	I = 0
	g = I
	J = I
m:
	K = *(*int32)(unsafe.Add(a, _consts[33]))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	c = *(*int32)(unsafe.Add(a, uint32(ag+g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L == 0 {
		goto n
	}
	q = L
o:
	r = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(r+(aj|q)<<2)))
	if N == -1 {
		goto p
	}
	s = N + r
	O = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if O == c {
		u = s
		goto e
	}
	h = s
	i = O
q:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != q {
		goto a
	}
	if i == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if P != al {
		goto a
	}
	am = Fn28009(m, i+16, c+16, P)
	a = m.M
	if am == 0 {
		u = h
		goto e
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if Q == -1 {
		goto r
	}
	t = Q + r
	R = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if R != c {
		h = t
		i = R
		goto q
	}
	u = t
e:
	v = u
f:
	if v == 0 {
		goto s
	}
	S = J + 1
	an = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	if uint32(S) < uint32(an) {
		g = g + 8
		J = S
		goto m
	}
	return 0
i:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9294685
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	w = ap + d
	goto d
j:
	d = 0
	z = x
u:
	A = *(*int32)(unsafe.Add(a, _consts[33]))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	b = *(*int32)(unsafe.Add(a, uint32(X+d+4)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto v
	}
	j = B
w:
	k = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(k+(aa|j)<<2)))
	if C == -1 {
		goto x
	}
	l = C + k
	D = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if D == b {
		o = l
		goto g
	}
	e = l
	f = D
y:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ab != j {
		goto b
	}
	if f == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != ac {
		goto b
	}
	ad = Fn28009(m, f+16, b+16, E)
	a = m.M
	if ad == 0 {
		o = e
		goto g
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == -1 {
		goto z
	}
	n = F + k
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if G != b {
		e = n
		f = G
		goto y
	}
	o = n
g:
	p = o
h:
	if p == 0 {
		goto t
	}
	H = z + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if uint32(H) < uint32(ae) {
		d = d + 8
		z = H
		goto u
	}
	goto k
v:
	Y = Fn11774(m, b)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = Z
	goto w
x:
	p = 0
	goto h
z:
	p = 0
	goto h
l:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 9292509
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+292))
	w = ao + g
	goto d
n:
	ah = Fn11774(m, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = ai
	goto o
p:
	v = 0
	goto f
r:
	v = 0
	goto f
}
func Fn4339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, d, b, o, p, q, r, e, f, s, t, u, v int32
	var w, g, x, y, h, i, z, j, A, B, C, D, E, F, G, H int32
	_, _ = x, A
	k = m.G0
	c = k - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(d-8)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f != 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if v&16 == 0 {
		h = e
		goto c
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[34]))
	g = 0
	x = Fn10008(m, w, g, 8655900, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 16
	Fn11878(m, 0, 8895041, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if i == 0 {
		goto i
	}
	C = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	G = Fn28015(m, b+32, 9211274)
	a = m.M
	if G != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	s = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	h = u
	goto c
i:
	z = *(*int32)(unsafe.Add(a, _consts[34]))
	j = 0
	A = Fn10008(m, z, j, 8525651, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	F = E | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
k:
	Fn4332(m, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4350(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, g, T, U, s, b, V, W, X, Y, Z, aa, t, ab, u, v int32
	var w, l, c, n, e, x, o, y, z, h, i, A, B, ac, C, ad int32
	var D, E, p, d, q, f, F, r, G, H, j, k, I, J, ae, af int32
	var K, ag, ah, ai, L, N, O, P, Q, aj, R int32
	S = m.G0
	g = S - 16
	m.G0 = g
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(s-8)))
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		goto g
	}
	Z = Fn11261(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t != 0 {
		goto h
	}
	C = b + 32
	Fn9597(m, l1, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	D = 9211274
	E = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if E == 0 {
		goto i
	}
	p = b + 33
	d = D
	q = 5
	f = E
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != F {
		j = d
		k = f
		goto b
	}
	if F == 0 {
		j = d
		k = f
		goto b
	}
	if q == 0 {
		j = d
		k = f
		goto b
	}
	r = 1
	G = d + r
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if H != 0 {
		p = p + r
		d = G
		q = q - r
		f = H
		goto j
	}
	j = G
	k = 0
b:
	I = j
	J = k
k:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J-ae == 0 {
		goto c
	}
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(af)+36))
	if K == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.T0[K].(func(*base.Module, int32, int32, int32))(m, b, ag, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if 2 < L {
		goto d
	}
	N = 1
	O = 3 - L
	if O <= N {
		goto m
	}
	P = O
n:
	Q = P
o:
	Fn9592(m, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	R = Q - 1
	if R != 0 {
		Q = R
		goto o
	}
d:
	m.G0 = g + 16
	return
f:
	Fn9528(m)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto d
	}
a:
	return
g:
	W = *(*int32)(unsafe.Add(a, uint32(s)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 16
	Fn11878(m, 0, 8895041, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto d
h:
	Fn9597(m, l1, t+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	v = 9211274
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	if w == 0 {
		goto p
	}
	l = u + 9
	c = v
	n = 5
	e = w
q:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e != x {
		h = c
		i = e
		goto e
	}
	if x == 0 {
		h = c
		i = e
		goto e
	}
	if n == 0 {
		h = c
		i = e
		goto e
	}
	o = 1
	y = c + o
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z != 0 {
		l = l + o
		c = y
		n = n - o
		e = z
		goto q
	}
	h = y
	i = 0
e:
	A = h
	B = i
r:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B-ac != 0 {
		goto l
	}
	goto c
p:
	A = v
	B = 0
	goto r
i:
	I = D
	J = 0
	goto k
m:
	P = N
	goto n
}
func Fn4479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, c, d, e, r, j, k, l, s, f, t, u, g, v int32
	var w, h, x, y, i, z, A, n, B, o, C, D int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+44))
	if c == 0 {
		goto b
	}
	d = Fn28022(m, l1)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto d
	}
e:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if s&4 == k {
		h = l
		goto c
	}
	f = Fn9474(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, f, u, int32(156))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if v&64 != 0 {
		h = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
	h = f
c:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = 0
	Fn10039(m, h, x, y, i, 1, b, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if A == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	base.MemoryCopy(m, j, l1, d)
	goto e
}
func Fn4489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, f, k, t, u, v, w, h, x, y, b, z, i, l, A, B int32
	var n, d, C, e, D, o, E, c, p, g, F, j, G, q, H, r int32
	s = m.G0
	f = s - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1 + 16
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	h = 0
	x = Fn27167(m, w, 9249768, 1, h, f+12, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = x
e:
	if b == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = z
g:
	if b == 0 {
		goto b
	}
	if i != 2 {
		goto b
	}
	l = 0
	A = Fn27188(m, b, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	d = Fn27189(m, b, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = Fn9490(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto h
	}
i:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(E)
	q = e
j:
	Fn27143(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = q
k:
	m.G0 = f + 16
	return r
d:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = Fn27164(m, t, 9257987)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto e
	}
a:
	return 0
f:
	i = 7
	goto g
b:
	c = 0
	if b == c {
		j = c
		goto c
	}
	p = b + 132
l:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		j = c
		goto c
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	if 67 != F {
		p = g
		goto l
	}
	j = g + 5
c:
	Fn4470(m, l0, c, i, j, 0, 8979600, 491)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		r = c
		goto k
	}
	q = c
	goto j
h:
	base.MemoryCopy(m, o, A, d)
	goto i
}
func Fn4603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, G, ag, j, ah, k, b, ai, aj, l, ak, H, al, t, u, I int32
	var J, K, n, L, o, N, am, v, an, ao, ap, w, aq, ar, O, as int32
	var at, P, au, c, Q, av, g, h, aw, ax, x, p, R, ay, y, z int32
	var az, aA, S, aB, d, T, e, q, i, A, U, aC, V, aD, W, X int32
	var Y, r, s, B, Z, aa, C, ab, ac, aE, D, E, aF, aG, ad, F int32
	var f, ae int32
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if af != 2 {
		goto i
	}
	k = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[35]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai == 8 {
		goto j
	}
	v = b
k:
	if v == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn9530(m, 3, 1, ao+16, 0, k)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	return
i:
	G = 2
	Fn9529(m, G, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	j = 0
	Fn9530(m, 1, j, j, j, j)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		return
	}
a:
	return
c:
	w = l0 - -64
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aq == 6 {
		goto m
	}
	O = Fn9547(m, w, 2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if O != 0 {
		P = O
		goto f
	}
	Fn9530(m, 9, 2, 0, 4, w)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return
j:
	if b == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	l = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if l == b {
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ak&1 != 0 {
		goto n
	}
	K = l
o:
	n = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(n == b)
	if n == b {
		o = L
		goto d
	}
	if n != 0 {
		K = n
		goto o
	}
	o = L
d:
	N = o
p:
	if N != 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, _consts[35]))
	v = am
	goto k
n:
	H = *(*int32)(unsafe.Add(a, uint32(l)+272))
	if H == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)+288))
	t = al
	u = H - 1
r:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = base.B2i32(I == b)
	if I == b {
		o = J
		goto d
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto r
	}
	o = J
	goto d
q:
	N = 0
	goto p
l:
	Fn9530(m, 9, 1, 0, 18, k)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	return
f:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	c = *(*int32)(unsafe.Add(a, uint32(au-12)))
	if c == 0 {
		goto s
	}
	g = P + 16
	h = -1
	if c == 0 {
		f = h
		goto b
	}
	if g == 0 {
		f = h
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aw == 0 {
		f = h
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ax == 0 {
		f = h
		goto b
	}
	x = g
t:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if p == 34 {
		goto e
	}
	if p == 0 {
		goto u
	}
	aB = Fn25477(m, p)
	a = m.M
	if aB == base.I32_extend8_s(p) {
		x = x + 1
		goto t
	}
e:
	d = Fn28018(m, g)
	a = m.M
	if d == 0 {
		f = h
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if T != 0 {
		goto v
	}
	aa = d
w:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(C)
	ab = -1
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ac <= C {
		F = ab
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = aE
	E = C
x:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	aG = Fn28015(m, d, aF)
	a = m.M
	if aG == 0 {
		goto y
	}
	ad = E + 1
	if ac != ad {
		D = D + 28
		E = ad
		goto x
	}
	F = ab
g:
	Fn28045(m, d)
	a = m.M
	f = F
b:
	ae = f
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	return
m:
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	P = ar
	goto f
s:
	Q = 0
	Fn11878(m, Q, 8916769, Q)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
u:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R <= 0 {
		goto e
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = ay
	z = 0
A:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = Fn28015(m, g, az)
	a = m.M
	if aA == 0 {
		goto B
	}
	S = z + 1
	if R != S {
		y = y + 28
		z = S
		goto A
	}
	goto e
B:
	ae = z
	goto z
v:
	e = d
	q = T
	i = d
	A = 0
C:
	if A&1 != 0 {
		goto D
	}
	V = q & 255
	if V == 34 {
		goto E
	}
	aD = Fn25477(m, V)
	a = m.M
	W = aD
F:
	X = W
	Y = e
G:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(X)
	r = Y
	s = i + 1
	B = A
h:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if Z != 0 {
		e = r + 1
		q = Z
		i = s
		A = B
		goto C
	}
	aa = s
	goto w
D:
	if q&255 != 34 {
		W = q
		goto F
	}
	U = 34
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aC == U {
		X = U
		Y = e + 1
		goto G
	}
	r = e
	s = i
	B = 0
	goto h
E:
	r = e
	s = i
	B = 1
	goto h
y:
	F = E
	goto g
}
func Fn4620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, o, A, c, B, d, b, C, i, e, D, p, E, j, k, q int32
	var r, s, f, t, g, u, F, l, v, w, G, H, n, I, J, K int32
	var h, L, x, N, O, y int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[35]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, J+16, 0, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
d:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		return
	}
a:
	return
h:
	h = Fn27186(m, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	if h < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		l = i
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if e == b {
		l = i
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto k
	}
	s = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto l
	}
	g = t
b:
	u = g
m:
	if u == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	l = F
c:
	v = *(*int32)(unsafe.Add(a, uint32(l-12)))
	if v != 0 {
		goto h
	}
	w = 0
	Fn11878(m, w, 8916769, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
n:
	H = *(*int32)(unsafe.Add(a, _consts[35]))
	n = H
	goto f
k:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = E
	k = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto p
	}
	g = r
	goto b
o:
	u = 0
	goto m
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
j:
	x = Fn11718(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	O = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if O&64 != 0 {
		goto q
	}
	y = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	return
q:
	y = 6
	goto r
}
func Fn4663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, p, z, c, A, d, b, B, h, e, C, q, D, i, j, r int32
	var s, t, f, u, g, v, E, k, l, w, F, G, n, H, I, J int32
	var x, K, L, N, O, o int32
	_ = N
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[36]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto e
	}
	n = b
f:
	if n == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, I+16, 0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
d:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
h:
	x = Fn27163(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if x == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[35]))
	N = Fn9574(m, l1, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(o-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(o-12))) = x
	*(*int32)(unsafe.Add(a, uint32(o-16))) = l
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	t = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto b
	}
	if f != 0 {
		t = f
		goto k
	}
	g = u
b:
	v = g
l:
	if v == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	k = E
c:
	l = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if l != 0 {
		goto h
	}
	w = 0
	Fn11878(m, w, 8916859, w)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
m:
	G = *(*int32)(unsafe.Add(a, _consts[36]))
	n = G
	goto f
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = D
	j = q - 1
o:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto o
	}
	g = s
	goto b
n:
	v = 0
	goto l
g:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn4685(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, n, y, c, z, d, b, A, B, e, C, o, D, h, i, p int32
	var q, r, f, s, g, t, E, j, F, G, H, k, I, J, u, K int32
	var L, l, N, v, w, O, P, Q, R int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[36]))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 8 {
		goto f
	}
	j = b
g:
	if j == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Fn9530(m, 3, 1, G+16, 0, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
e:
	n = 2
	Fn9529(m, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		return
	}
a:
	return
b:
	k = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 6 {
		goto i
	}
	u = Fn9547(m, k, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if u != 0 {
		l = u
		goto d
	}
	Fn9530(m, 9, 2, 0, 4, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
f:
	if b == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if e == b {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if C&1 != 0 {
		goto j
	}
	r = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto c
	}
	if f != 0 {
		r = f
		goto k
	}
	g = s
c:
	t = g
l:
	if t != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[36]))
	j = E
	goto g
j:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+288))
	h = D
	i = o - 1
n:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto c
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto n
	}
	g = q
	goto c
m:
	t = 0
	goto l
h:
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(N-16)))
	if v == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Q = Fn27174(m, v, l+16, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	return
i:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	l = J
	goto d
o:
	w = 0
	Fn11878(m, w, 8916859, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
}
func Fn4769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, b, n, o, p, f, q, r, c, s, g, t, u, d, v int32
	var w, h, x, y, z, i, A, B, j, C, k, D int32
	_, _, _ = t, x, A
	e = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	o = Fn9565(m, n, 9288489, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = *(*int32)(unsafe.Add(a, uint32(f-r)))
	if c == 0 {
		goto d
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	v = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if v != 1 {
		goto c
	}
	if d&128 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[39]))
	h = 0
	x = Fn10008(m, w, h, 8402271, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[37]))
	g = 0
	t = Fn10008(m, s, g, 8490653, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
c:
	if d&32 != 0 {
		goto e
	}
	if d&64 != 0 {
		goto f
	}
	j = 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn4751(m, c, j, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	i = 0
	A = Fn10008(m, z, i, 8668001, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	j = 2
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
}
func Fn4870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, c, h, n, o, b, p, e, i, q, r, s, j, t, u int32
	var f, v, w, x, k, y, z, A, B, C, D, E, F, G, d int32
	_, _, _ = r, B, F
	g = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	h = l1 + 24
	Fn4827(m, h, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn4824(m, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if b != 0 {
		goto d
	}
	e = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if i == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if q != 2 {
		goto c
	}
	r = Fn9235(m, i, 3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	j = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = j
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+106)))
	u = t | j
	*(*uint16)(unsafe.Add(a, uint32(l1)+106)) = uint16(u)
	f = Fn9188(m, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = f
	if f == 0 {
		goto f
	}
	if b == 0 {
		d = g
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = Fn9245(m, f, b+16, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == k {
		d = g
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 16
	B = Fn11852(m, l2, 0, 9281905, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	F = Fn11316(m, D+36, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 2
b:
	m.G0 = c + 16
	return d
a:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = p
	goto e
f:
	w = Fn9499(m, 8832312)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	d = -1
	goto b
}
func Fn5245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, g, b, o, p, q, h, i, r, s, j, t, u, k, v, w int32
	var x, f, c, d, y, l, z, e int32
	_ = w
	n = m.G0
	g = 16
	b = n - g
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	h = 2
	if p == 8 {
		goto c
	}
	i = 0
d:
	r = Fn9566(m, o, i, 9069318, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		e = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t == 8 {
		goto e
	}
f:
	v = *(*int32)(unsafe.Add(a, _consts[41]))
	w = Fn9987(m, v, 8413250, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = h
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	m.G0 = b + 16
	return
c:
	i = l0 + g
	goto d
a:
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(k)+148))
	if f == 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn9490(m, c&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(z)
	e = 262
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if k != 0 {
		goto g
	}
	goto f
h:
	e = 1
	goto b
i:
	base.MemoryCopy(m, l, f+16, c)
	goto j
}
func Fn5260(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, h, b, n, o, p, i, q, r, j, s, t, e, u, v, w int32
	var f, c, d, x, k, y, g int32
	l = m.G0
	h = 16
	b = l - h
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if o == 8 {
		goto d
	}
	i = 0
e:
	q = Fn9566(m, n, i, 9069318, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q == -1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if s != 8 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if e == 0 {
		goto a
	}
	u = Fn5550(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u < 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if 0 < w {
		goto f
	}
a:
	g = 2
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	m.G0 = b + 16
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if f == 0 {
		g = 1
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = Fn9490(m, c&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(y)
	g = 262
	goto c
d:
	i = l0 + h
	goto e
b:
	return
g:
	base.MemoryCopy(m, k, f+16, c)
	goto h
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, f, p, g, h, q, r, c, i, d, s, t, u, v int32
	var j, w, x, y, k, z, A, l, B, C, e int32
	var D float64
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o != 6 {
		goto d
	}
	g = l1 - 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Fn5445(m, b, g, h+16, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if 2 <= l1 {
		goto e
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	f = 0
	Fn8929(m, f, 2, 9289372, f)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		e = -1
		goto c
	}
a:
	return 0
e:
	c = l0 + 24
	i = g
g:
	d = c - 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch s - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
	j = 0
	Fn8929(m, j, 2, 9288707, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9443(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = -1
	goto c
b:
	l = i - 1
	if l != 0 {
		c = c + 16
		i = l
		goto g
	}
	goto f
j:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	Fn5446(m, b, k+16, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
i:
	D = *(*float64)(unsafe.Add(a, uint32(d)))
	Fn5480(m, b, D)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn5481(m, b, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, u, b, g, h, v, i, j, w, e, k, l, n, x, o, p int32
	var q, r, y, s, f, c, z, A, B, C, D, E, t int32
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(g) {
		goto d
	}
	if g == 0 {
		goto e
	}
	j = 3
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	e = (w - 1) & 255
	if uint32(e) < uint32(j) {
		goto f
	}
	k = 1
	l = l0 + 48
	n = Fn9550(m, l, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 2 {
		goto g
	}
	o = 9
	p = k
	q = l
	r = j
h:
	Fn9530(m, o, p, 0, r, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	t = -1
i:
	m.G0 = b + 16
	return t
b:
	z = Fn28022(m, l1)
	a = m.M
	Fn5445(m, b, c^1, l1, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto c
	}
	if f != 0 {
		goto j
	}
	Fn5446(m, b, 9127925, 4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = E
	t = 0
	goto i
g:
	s = 0
	f = base.B2i32(n == s)
	c = s
	goto b
f:
	f = base.B2i32(e != 2)
	c = base.B2i32(e == 0)
	goto b
d:
	h = 1
	Fn9529(m, 0, h)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		o = h
		p = 0
		q = d
		r = d
		goto h
	}
a:
	return 0
e:
	i = 1
	f = i
	c = i
	goto b
j:
	Fn5446(m, b, 9127924, 5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, s, b, k, c, t, d, u, v, l, n, w, o, x, f, g int32
	var h, i, y, z, A, B, j, p, C, q, D, E, r int32
	e = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	k = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(c) <= uint32(k) {
		goto d
	}
	d = l0 + 48
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if u == 6 {
		goto e
	}
	l = 1
	n = Fn9547(m, d, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if n != 0 {
		o = n
		goto b
	}
	f = 9
	g = l
	h = d
	i = 4
c:
	Fn9530(m, f, g, 0, i, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	r = -1
f:
	m.G0 = b + 16
	return r
g:
	z = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b, c, l2, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn5486(m, b, o, l1, l5)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = l0 - -64
	p = c - 1
h:
	Fn5483(m, b, j, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	q = p - 1
	if q != 0 {
		j = j + 16
		p = q
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
	r = 0
	goto f
d:
	Fn9529(m, 2, -1)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		f = k
		g = e
		h = e
		i = 0
		goto c
	}
a:
	return 0
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if x&8 == 0 {
		goto g
	}
	f = 10
	g = c
	h = d
	i = 0
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	o = v
	goto b
}
func Fn5443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, d, j, k, b, c, l, n, o, p, q, e, r, f, s, g int32
	var t, h, u int32
	i = m.G0
	d = i - 16
	m.G0 = d
	j = Fn5444(m, l1, d+12, d+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j == -1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5442(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if b == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	f = r - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	if e&128 != 0 {
		goto f
	}
	Fn9443(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	if g&128 != 0 {
		goto g
	}
	Fn9443(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	return
b:
	return
f:
	Fn28045(m, c)
	a = m.M
	goto c
g:
	Fn28045(m, b)
	a = m.M
	goto a
}
func Fn5586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, d, p, g, ar, as, at, b, c, au, av, H, q, r, i, aw int32
	var I, h, J, e, ax, K, L, j, N, s, t, ay, az, O, k, P int32
	var aA, u, Q, R, S, T, v, aB, U, aC, V, l, W, w, x, aD int32
	var aE, X, n, Y, aF, y, Z, aa, ab, ac, z, aG, ad, aH, ae, af int32
	var A, ag, B, C, aI, ah, o, ai, aj, D, aJ, aK, E, ak, al, F int32
	var aL, am, aM, f, an, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var ao, aY, aZ, a0, ap, G int32
	aq = m.G0
	d = aq - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+108))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	b = p + at
	c = Fn9490(m, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(av)+108))
	q = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if q != 0 {
		goto f
	}
g:
	if p != 0 {
		goto h
	}
i:
	r = 0
	if b <= r {
		h = r
		goto d
	}
	i = r
j:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+i))))
	if aw == 123 {
		h = i
		goto d
	}
	I = i + 1
	if b != I {
		i = I
		goto j
	}
k:
	if b <= 0 {
		goto l
	}
	L = 0
	if b != 1 {
		goto m
	}
	T = c
	v = L
n:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = 8
	aC = int32(*(*uint16)(unsafe.Add(a, uint32((aB^int32(uint32(v&65280)>>(uint(U)%32)))<<1)+uint32(_consts[42]))))
	f = aC ^ v<<(uint(U)%32)
b:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	an = 0
	aN = Fn5476(m, an, an, d+12, 9084122, 8580701, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = Fn5932(m, g, base.I32_extend16_s(f&16383), aQ, aN)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if 0 <= aR {
		goto o
	}
p:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9443(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	G = -1
e:
	m.G0 = d + 16
	return G
a:
	return 0
f:
	base.MemoryCopy(m, c, H+16, q)
	goto g
h:
	base.MemoryCopy(m, c+q, l1+16, p)
	goto i
q:
	if e <= 0 {
		goto r
	}
	ae = c + h
	af = 0
	if e != 1 {
		goto s
	}
	al = ae
	F = af
t:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	am = 8
	aM = int32(*(*uint16)(unsafe.Add(a, uint32((aL^int32(uint32(F&65280)>>(uint(am)%32)))<<1)+uint32(_consts[42]))))
	f = aM ^ F<<(uint(am)%32)
	goto b
c:
	if b <= 0 {
		goto u
	}
	V = 0
	if b != 1 {
		goto v
	}
	ac = c
	z = V
w:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = 8
	aH = int32(*(*uint16)(unsafe.Add(a, uint32((aG^int32(uint32(z&65280)>>(uint(ad)%32)))<<1)+uint32(_consts[42]))))
	f = aH ^ z<<(uint(ad)%32)
	goto b
x:
	if h^-1+b == e {
		goto c
	}
	if e != 0 {
		goto q
	}
	goto c
d:
	if b == h {
		goto k
	}
	J = h + 1
	if b <= J {
		goto c
	}
	e = 0
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+(c+J)))))
	if ax == 125 {
		goto x
	}
	K = e + 1
	if h^-1+b != K {
		e = K
		goto y
	}
	goto c
l:
	f = 0
	goto b
m:
	j = c
	N = b & 2147483646
	s = L
z:
	t = 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(j+t))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = 65280
	k = 8
	P = int32(*(*uint16)(unsafe.Add(a, uint32((az^int32(uint32(s&O)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[42]))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32((ay^int32(uint32((P^s<<(uint(k)%32))&O)>>(uint(k)%32)))<<(uint(t)%32))+uint32(_consts[42]))))
	u = aA ^ P<<(uint(k)%32)
	Q = 2
	R = j + Q
	S = N - Q
	if S != 0 {
		j = R
		N = S
		s = u
		goto z
	}
	if b&1 == 0 {
		f = u
		goto b
	}
	T = R
	v = u
	goto n
u:
	f = 0
	goto b
v:
	l = c
	W = b & 2147483646
	w = V
A:
	x = 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+x))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = 65280
	n = 8
	Y = int32(*(*uint16)(unsafe.Add(a, uint32((aE^int32(uint32(w&X)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[42]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32((aD^int32(uint32((Y^w<<(uint(n)%32))&X)>>(uint(n)%32)))<<(uint(x)%32))+uint32(_consts[42]))))
	y = aF ^ Y<<(uint(n)%32)
	Z = 2
	aa = l + Z
	ab = W - Z
	if ab != 0 {
		l = aa
		W = ab
		w = y
		goto A
	}
	if b&1 == 0 {
		f = y
		goto b
	}
	ac = aa
	z = y
	goto w
r:
	f = 0
	goto b
s:
	A = ae
	ag = e & 2147483646
	B = af
B:
	C = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A+C))))
	ah = 65280
	o = 8
	ai = int32(*(*uint16)(unsafe.Add(a, uint32((aI^int32(uint32(B&ah)>>(uint(o)%32)))<<(uint(C)%32))+uint32(_consts[42]))))
	aj = 2
	D = A + aj
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32((int32(uint32((ai^B<<(uint(o)%32))&ah)>>(uint(o)%32))^aJ)<<(uint(C)%32))+uint32(_consts[42]))))
	E = aK ^ ai<<(uint(o)%32)
	ak = ag - aj
	if ak != 0 {
		A = D
		ag = ak
		B = E
		goto B
	}
	if e&1 == 0 {
		f = E
		goto b
	}
	al = D
	F = E
	goto t
C:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9443(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	ao = Fn5911(m, g, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if ao == 0 {
		G = -1
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	Fn5910(m, ao, 1)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		goto D
	}
	ap = 0
E:
	G = ap
	goto e
o:
	aT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	if aT == 0 {
		goto C
	}
	goto p
D:
	ap = -1
	goto E
}
func Fn5601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, b, k, l, n, f, g, o, p, h, q, r, d, s, i int32
	var t, u int32
	var c int64
	e = 0
	j = m.G0
	b = j - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + f
	if l == 8 {
		goto c
	}
	g = e
d:
	o = Fn9566(m, k, g, 8768511, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if q == 8 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 96
	return
c:
	g = l0 + f
	goto d
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		goto i
	}
	Fn5640(m, d, b+40, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(r-8)))
	if d != 0 {
		goto h
	}
	goto g
i:
	i = 0
	Fn5640(m, d, i, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6097(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, g, i, s, t, j, u, v, w, k, d, l, h, e int32
	var x, n, f, b, c, y, o, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if g == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v&12582912 == 4194304 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = k + 16
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = 0
	if l == h {
		f = h
		goto a
	}
	e = l
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+(d-1)))))
	if 92 != x {
		goto g
	}
	f = d + e - 1
a:
	if f != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
i:
	return
c:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[3]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	if s == t {
		goto i
	}
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	return
g:
	n = e - 1
	if n != 0 {
		e = n
		goto f
	}
	f = h
	goto a
h:
	b = f - d
	c = Fn9490(m, b&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = c + 16
	if b != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(z)
	return
l:
	base.MemoryCopy(m, o, d, b)
	goto m
}
func Fn6144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, e, g, r, s, h, t, b, u, v, w, f, i, c int32
	var j, x, y, k, l, z, d, A, B, n int32
	_ = v
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if e == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
e:
	return
b:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g != 0 {
		goto f
	}
g:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	if r == s {
		goto e
	}
	goto g
d:
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	v = Fn9574(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(f-16))) = b
	*(*int32)(unsafe.Add(a, uint32(f-12))) = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	j = 6
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	k = 262
i:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = d
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B + 1
	n = 262
k:
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = n
	return
h:
	k = j
	goto i
j:
	n = j
	goto k
}
func Fn6148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, o, b, g, p, q, r, s, h, i, c, k, t, u, v, j int32
	var l, w, d, x, y, n, z, A, e int32
	_, _ = r, z
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g&4 != 0 {
		goto d
	}
	if l3&g != 0 {
		goto b
	}
	e = f
a:
	m.G0 = b + 16
	return e
b:
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	r = Fn9574(m, b, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(h-16))) = l0
	*(*int32)(unsafe.Add(a, uint32(h-12))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = c
	k = 6
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 == 0 {
		goto e
	}
	j = i
	l = k
f:
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	n = 262
h:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = n
	z = Fn11309(m, l2, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	e = 1
	goto a
d:
	if l3&g == 0 {
		e = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != l1 {
		e = f
		goto a
	}
	goto b
c:
	return 0
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = v
	l = 262
	goto f
g:
	n = k
	goto h
}
func Fn6263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, j, k, s, t, l, u, v, b, g, h, i, f, w int32
	var n, c, d, e, x, o, y, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if j == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 0
	if h == i {
		c = i
		goto a
	}
	f = h
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+(g-1)))))
	if 92 != w {
		goto f
	}
	c = g + f - 1
a:
	if c != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
i:
	return
c:
	Fn9528(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
b:
	return
d:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if k != 0 {
		goto j
	}
k:
	l = 0
	Fn11878(m, l, 8491231, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return
j:
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	if s == t {
		goto i
	}
	goto k
f:
	n = f - 1
	if n != 0 {
		f = n
		goto e
	}
	c = i
	goto a
g:
	d = g + h + (c ^ -1)
	e = Fn9490(m, d&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(y)
	return
l:
	base.MemoryCopy(m, o, c+1, d)
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var N, q, O, P, Q, R, S, T, r, s, t, c, d, u, U, v int32
	var V, w, e, x, f, W, g, y, z, h, i, A, X, B, Y, C int32
	var j, D, k, Z, E, F, G, l, n, H, aa, I, ab, J, o, K int32
	var p, b, L, ac int32
	if l5 != 16 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if N&1 == 0 {
		goto d
	}
	q = 0
	Fn11878(m, q, 8689981, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return -1
d:
	P = *(*int32)(unsafe.Add(a, _consts[49]))
	if P == 2 {
		goto j
	}
	if l5 == 8 {
		goto e
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if R&1 == 0 {
		goto e
	}
	Fn6320(m, 8462171)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return -1
	}
a:
	return 0
j:
	Fn6322(m, 2, 8776889)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return -1
e:
	if l1 == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if T == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == 6 {
		goto k
	}
	g = r
l:
	if g == 3 {
		goto m
	}
	E = g
n:
	if E != 4 {
		b = 0
		goto c
	}
	F = l1 + 16
	G = 8818615
	if F == G {
		goto o
	}
	l = F
	n = G
	H = 4
p:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[1]))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[1]))))
	if I == J {
		goto q
	}
	p = I - J
f:
	b = base.B2i32(p == 0)
c:
	if b != 0 {
		goto b
	}
	L = 0
	Fn8929(m, L, 2, 9287627, L)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return -1
b:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	return 0
k:
	s = l1 + 16
	t = 8488349
	if s == t {
		goto r
	}
	c = s
	d = t
	u = 6
s:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[1]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[1]))))
	if v == w {
		goto t
	}
	f = v - w
g:
	if f == 0 {
		b = 1
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = W
	goto l
r:
	f = 0
	goto g
u:
	f = 0
	goto g
t:
	e = 1
	x = u - e
	if x != 0 {
		c = c + e
		d = d + e
		u = x
		goto s
	}
	goto u
m:
	y = l1 + 16
	z = 8421402
	if y == z {
		goto v
	}
	h = y
	i = z
	A = 3
w:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[1]))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[1]))))
	if B == C {
		goto x
	}
	k = B - C
h:
	if k == 0 {
		b = 1
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = Z
	goto n
v:
	k = 0
	goto h
y:
	k = 0
	goto h
x:
	j = 1
	D = A - j
	if D != 0 {
		h = h + j
		i = i + j
		A = D
		goto w
	}
	goto y
o:
	p = 0
	goto f
i:
	p = 0
	goto f
q:
	o = 1
	K = H - o
	if K != 0 {
		l = l + o
		n = n + o
		H = K
		goto p
	}
	goto i
	goto i
}
func Fn6398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, d, h, i, e, j, k, f, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = 6
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if h&64 != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	e = 262
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if j&64 != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
	f = 262
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	l = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if l == 1 {
		goto g
	}
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(o)
	p = Fn10036(m, 0, 25551768, b, 2, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
b:
	t = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(t)
i:
	Fn11805(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11805(m, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn6395(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	m.G0 = b + 48
	return w
c:
	e = d
	goto d
e:
	f = d
	goto f
g:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn8929(m, c, 2, 8603448, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto i
	}
a:
	return 0
h:
	Fn11805(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto b
}
func Fn6401(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, q, e, r, s, f, t, u, v, w, h, x, y, z int32
	var A, g, i, j, B, k, l, C, D, E, n, b, F, G, H, I int32
	var J, d int32
	o = m.G0
	c = o - 32
	m.G0 = c
	p = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if p != 0 {
		goto d
	}
	I = Fn6310(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = I
c:
	m.G0 = c + 32
	return d
d:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if q == 1 {
		goto e
	}
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(s)
	f = 0
	t = Fn10036(m, f, 25551816, c+16, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t == -1 {
		goto f
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if h == 0 {
		goto g
	}
	y = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(y)
	if h == 6 {
		goto h
	}
i:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if z == 0 {
		goto j
	}
k:
	Fn11805(m, c+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = 0
	goto c
e:
	e = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(e)
	Fn8929(m, e, 2, 8603448, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = e
		goto c
	}
b:
	return 0
f:
	Fn11805(m, c+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(w)
	d = f
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = H
	goto c
g:
	x = 0
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	goto i
j:
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	g = c + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if i == 10 {
		goto l
	}
	k = g
	l = i
m:
	switch l&255 - 2 {
	case 0, 1, 16:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	case 8, 9, 13, 15:
		goto u
	case 10:
		goto v
	case 11:
		goto w
	case 12:
		goto x
	case 14:
		goto y
	case 17:
		goto z
	default:
		n = 8710982
	}
A:
	b = n
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11878(m, A, 8681419, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto k
n:
	n = 8705109
	goto A
u:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = 8493992
	goto a
y:
	b = 8896023
	goto a
x:
	b = 8891287
	goto a
r:
	b = 8414685
	goto a
w:
	b = 8839066
	goto a
v:
	b = 8839331
	goto a
t:
	b = 8869551
	goto a
q:
	b = 8758555
	goto a
p:
	b = 8494133
	goto a
o:
	b = 8459864
	goto a
s:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b = E + 16
	goto a
l:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	k = j + 8
	l = B
	goto m
}
func Fn6410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, k, g, l, e, f, n, h, o, c, p, q, r, i, s int32
	var t, u, j, v int32
	d = Fn28022(m, l4)
	a = m.M
	b = Fn9490(m, d&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	g = b + 16
	if d != 0 {
		goto d
	}
e:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(l)
	if l5 != 0 {
		goto f
	}
	c = 0
g:
	Fn6411(m, l0, l1, l2, l3, b, c, l6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if t&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	j = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	return
a:
	return
d:
	base.MemoryCopy(m, g, l4, d)
	goto e
f:
	e = Fn28022(m, l5)
	a = m.M
	f = Fn9490(m, e&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = f + 16
	if e != 0 {
		goto h
	}
i:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(h+e))) = uint8(o)
	c = f
	goto g
h:
	base.MemoryCopy(m, h, l5, e)
	goto i
}
func Fn6418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, s, b, t, u, v, i, j, k, c, l, n, e, w, x, d int32
	var o, p, f, q, y, z, A, r, B, C, g, D, E, F int32
	h = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(h)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	u = Fn9565(m, t, 8994888, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = i - 44
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 3 {
		goto b
	}
	c = i - 72
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto c
	}
d:
	e = 0
	Fn11878(m, e, 8895068, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	d = x
	o = e
e:
	if d != 0 {
		goto f
	}
	g = o
g:
	if g == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	Fn6411(m, c, g, l1, 2, 0, D, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = k
		o = n
		goto e
	}
	goto d
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != 0 {
		goto h
	}
i:
	q = 0
	Fn11878(m, q, 8895068, q)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	if uint32(d) <= 3 {
		goto k
	}
	r = f
l:
	B = Fn6406(m, c, r, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = B
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f != 0 {
		goto j
	}
	goto i
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))))
	A = *(*int32)(unsafe.Add(a, uint32(f+z)))
	r = A
	goto l
}
func Fn6420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, r, b, s, t, u, i, c, j, k, d, v, l, n, e, o int32
	var f, p, w, x, y, q, z, A, g, B, C, D, E int32
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(h)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	t = Fn9565(m, s, 8994888, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = i - 72
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto c
	}
d:
	d = 0
	Fn11878(m, d, 8895068, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = d
e:
	n = i - 44
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if e != 0 {
		goto f
	}
	g = l
g:
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B == 3 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	Fn6411(m, c, g, l1, 3, 0, C, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		l = k
		goto e
	}
	goto d
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != 0 {
		goto h
	}
i:
	p = 0
	Fn11878(m, p, 8895068, p)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
j:
	if uint32(e) <= 3 {
		goto k
	}
	q = f
l:
	z = Fn6406(m, c, q, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto g
h:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f != 0 {
		goto j
	}
	goto i
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))))
	y = *(*int32)(unsafe.Add(a, uint32(f+x)))
	q = y
	goto l
}
func Fn6539(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, c, q, r int32
	var s, t, u, v, w, x, y, z int32
	_ = x
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	f = Fn9565(m, e, 8514543, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j != 32 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 32 {
		goto e
	}
	c = Fn9468(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = Fn27509(m, c+16, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(z)
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn6481(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn9541(m, k, 1, 8749421, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn9541(m, o, 2, 8747150, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	Fn9443(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	x = Fn9987(m, w, 8591181, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, D, E, F, G, H, i, I, J, K, L, d, N, n int32
	var b, o, p, j, O, e, P, q, r, Q, s, t, u, v, f, R int32
	var k, g, w, l, x, y, h, S, z, A, T, U int32
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	E = Fn9565(m, C, 8719932, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i <= 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = Fn9490(m, i&2147483640+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	b = L - 256
	o = 16
	p = d + o
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = m.G0
	e = O - o
	m.G0 = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if P == n {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(p+T))) = uint8(U)
b:
	m.G0 = c + 32
	return
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn6481(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn9541(m, I, 2, 9213396, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	q = b + 224
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	switch r - 167 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		t = r
	}
k:
	Fn27436(m, b, b+229, t, 1)
	a = m.M
	u = 128
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(u)
	v = 1
	Fn27436(m, b, e+15, 167, v)
	a = m.M
	Fn27435(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto f
j:
	Fn27435(m, b)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	t = s
	goto k
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	u = Q ^ -128
	goto l
g:
	f = b + 224
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	k = R
	g = 0
m:
	if k == 168 {
		goto n
	}
	l = k
o:
	x = 168 - l
	y = j - g
	if uint32(x) < uint32(y) {
		goto p
	}
	h = y
q:
	Fn27437(m, b, p+g, l, h)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	z = S + h
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = g + h
	if uint32(A) < uint32(j) {
		k = z
		g = A
		goto m
	}
	goto h
n:
	Fn27435(m, b)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	l = w
	goto o
p:
	h = x
	goto q
}
func Fn6593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, D, E, F, G, H, i, I, J, K, L, d, N, n int32
	var b, o, p, j, O, e, P, q, r, Q, s, t, u, v, f, R int32
	var k, g, w, l, x, y, h, S, z, A, T, U int32
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	E = Fn9565(m, C, 8719932, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i <= 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = Fn9490(m, i&2147483640+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	b = L - 256
	o = 16
	p = d + o
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = m.G0
	e = O - o
	m.G0 = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if P == n {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(p+T))) = uint8(U)
b:
	m.G0 = c + 32
	return
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn6481(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn9541(m, I, 2, 9213396, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	q = b + 224
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	switch r - 135 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		t = r
	}
k:
	Fn27436(m, b, b+229, t, 1)
	a = m.M
	u = 128
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(u)
	v = 1
	Fn27436(m, b, e+15, 135, v)
	a = m.M
	Fn27435(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto f
j:
	Fn27435(m, b)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	t = s
	goto k
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	u = Q ^ -128
	goto l
g:
	f = b + 224
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	k = R
	g = 0
m:
	if k == 136 {
		goto n
	}
	l = k
o:
	x = 136 - l
	y = j - g
	if uint32(x) < uint32(y) {
		goto p
	}
	h = y
q:
	Fn27437(m, b, p+g, l, h)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	z = S + h
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = g + h
	if uint32(A) < uint32(j) {
		k = z
		g = A
		goto m
	}
	goto h
n:
	Fn27435(m, b)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	l = w
	goto o
p:
	h = x
	goto q
}
func Fn6597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, D, E, F, G, H, i, I, J, K, L, d, N, n int32
	var b, o, p, j, O, e, P, q, r, Q, s, t, u, v, f, R int32
	var k, g, w, l, x, y, h, S, z, A, T, U int32
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	E = Fn9565(m, C, 8719932, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i <= 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = Fn9490(m, i&2147483640+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	b = L - 256
	o = 16
	p = d + o
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = m.G0
	e = O - o
	m.G0 = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if P == n {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(p+T))) = uint8(U)
b:
	m.G0 = c + 32
	return
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn6481(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn9541(m, I, 2, 9213396, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	q = b + 224
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	switch r - 167 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		t = r
	}
k:
	Fn27436(m, b, b+229, t, 1)
	a = m.M
	u = 128
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(u)
	v = 1
	Fn27436(m, b, e+15, 167, v)
	a = m.M
	Fn27438(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto f
j:
	Fn27438(m, b)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	t = s
	goto k
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	u = Q ^ -128
	goto l
g:
	f = b + 224
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	k = R
	g = 0
m:
	if k == 168 {
		goto n
	}
	l = k
o:
	x = 168 - l
	y = j - g
	if uint32(x) < uint32(y) {
		goto p
	}
	h = y
q:
	Fn27437(m, b, p+g, l, h)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	z = S + h
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = g + h
	if uint32(A) < uint32(j) {
		k = z
		g = A
		goto m
	}
	goto h
n:
	Fn27438(m, b)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	l = w
	goto o
p:
	h = x
	goto q
}
func Fn6601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, D, E, F, G, H, i, I, J, K, L, d, N, n int32
	var b, o, p, j, O, e, P, q, r, Q, s, t, u, v, f, R int32
	var k, g, w, l, x, y, h, S, z, A, T, U int32
	B = m.G0
	c = B - 32
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	D = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 24
	E = Fn9565(m, C, 8719932, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if i <= 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = Fn9490(m, i&2147483640+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	b = L - 256
	o = 16
	p = d + o
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	O = m.G0
	e = O - o
	m.G0 = e
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+228))))
	if P == n {
		goto e
	}
f:
	if j != 0 {
		goto g
	}
h:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	T = *(*int32)(unsafe.Add(a, uint32(c)+24))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(p+T))) = uint8(U)
b:
	m.G0 = c + 32
	return
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn6481(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
d:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	Fn9541(m, I, 2, 9213396, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	q = b + 224
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	switch r - 135 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		t = r
	}
k:
	Fn27436(m, b, b+229, t, 1)
	a = m.M
	u = 128
l:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(u)
	v = 1
	Fn27436(m, b, e+15, 135, v)
	a = m.M
	Fn27438(m, b)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b+228))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = 0
	goto f
j:
	Fn27438(m, b)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	t = s
	goto k
i:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+229))))
	u = Q ^ -128
	goto l
g:
	f = b + 224
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	k = R
	g = 0
m:
	if k == 136 {
		goto n
	}
	l = k
o:
	x = 136 - l
	y = j - g
	if uint32(x) < uint32(y) {
		goto p
	}
	h = y
q:
	Fn27437(m, b, p+g, l, h)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	z = S + h
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = g + h
	if uint32(A) < uint32(j) {
		k = z
		g = A
		goto m
	}
	goto h
n:
	Fn27438(m, b)
	a = m.M
	w = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	l = w
	goto o
p:
	h = x
	goto q
}
func Fn6619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, d, i, f, g, j, k, l, n, o, p, q, r, c int32
	var s, t, u, v int64
	_ = j
	e = 0
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 65536
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	d = -1
	if l1 == e {
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(i) < 11 {
		c = d
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	f = l1 + 24
	t = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s^7580242547573940516|(t^36) == 0 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	v = int64(*(*uint16)(unsafe.Add(a, uint32(f))))
	if u^7580242547573940516|(v^9316) != 0 {
		c = d
		goto b
	}
	g = 26
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	j = Fn27986(m, l1+g, 8952049, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn9577(m, l0, 8439220, 11, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9577(m, l0, 8439330, 9, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9577(m, l0, 8554352, 7, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 32
	return c
c:
	g = 25
	goto d
a:
	return 0
}
func Fn6869(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, c, g, p, h, q, r, s, t, u, d, v int32
	var w, x, y, i, e, f, z, j, A int32
	_ = x
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	n = Fn9565(m, l, 8389974, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n == -1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 4 {
		goto e
	}
	s = Fn6868(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u != 0 {
		goto a
	}
	d = s
f:
	v = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if uint32(v) <= uint32(d) {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if i == 0 {
		goto a
	}
	e = i + d<<4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if j&65280 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
c:
	m.G0 = b + 16
	return
b:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto c
d:
	g = 0
	Fn11878(m, g, 8414852, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	d = r
	goto f
g:
	w = *(*int32)(unsafe.Add(a, _consts[60]))
	x = Fn9987(m, w, 8846101, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, s, g, h, i, t, u, j, v, w, c, x, k, l int32
	var y, e, n, z, A, b, B, C, D, E, f, d, F, o, G int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(g-88)))
	if h == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(g-84)))
	j = *(*int32)(unsafe.Add(a, uint32(h+u*40)))
	v = *(*int32)(unsafe.Add(a, uint32(j)+64))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c = m.T0[w].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	G = m.G0
	m.G0 = G + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
f:
	i = 0
	Fn11878(m, i, 8923822, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F&64 != 0 {
		goto i
	}
	o = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto b
g:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 10 {
		goto k
	}
	e = c
	n = k
l:
	switch n&255 - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	D = Fn11655(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = D
o:
	if f != 0 {
		d = f
		goto c
	}
	goto h
m:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 != 0 {
		d = b
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
	d = b
	goto c
n:
	z = *(*int32)(unsafe.Add(a, _consts[61]))
	A = *(*int32)(unsafe.Add(a, uint32(z)+208))
	f = A
	goto o
k:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	e = l + 8
	n = y
	goto l
i:
	o = 6
	goto j
}
func Fn7020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, c, ae, af, ag, g, ah, E, ai, aj, ak, al, am, an, ao, d int32
	var b, o, h, ap, p, q, f, F, r, G, s, H, t, I, J, K int32
	var u, aq, L, v, N, O, i, ar, e, j, P, as, at, au, Q, av int32
	var R, aw, S, T, k, ax, ay, U, w, x, V, az, aA, y, z, aB int32
	var W, A, X, l, n, aC, Y, aD, aE, Z, B, aa, C, D, ab, ac int32
	_, _ = an, az
	ad = m.G0
	c = ad - 32
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	af = Fn9565(m, ae, 9053415, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto c
	}
	if af == -1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g-48)))
	if ah == -1 {
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g-39))))
	if aj&1 == 0 {
		goto l
	}
	d = *(*int32)(unsafe.Add(a, uint32(g-16)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	if 57 < o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o <= 47 {
		goto m
	}
n:
	p = b + 16
	q = c + 28
	f = 0
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(F == 45)
	G = p + r
	s = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if base.B2i32(s == 48)&base.B2i32(2 <= uint32(h)) != 0 {
		e = f
		goto a
	}
	H = h - r
	if 10 < H {
		e = f
		goto a
	}
	if base.B2i32(H == 10)&base.B2i32(51 <= s) != 0 {
		e = f
		goto a
	}
	t = s - 48
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	if F == 45 {
		goto o
	}
	I = 1
p:
	if h != I {
		goto q
	}
	i = t
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar == 45 {
		goto s
	}
	if i < 0 {
		e = f
		goto a
	}
t:
	e = 1
a:
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	P = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if as&4 != 0 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+(aw|j)<<2)))
	if S == -1 {
		w = P
		goto e
	}
	T = S
v:
	k = T + R
	ax = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ax != j {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if ay != 0 {
		goto g
	}
	x = k
h:
	ab = x
w:
	if ab != 0 {
		goto x
	}
	ac = 2
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ac
d:
	m.G0 = c + 32
	return
c:
	return
k:
	E = 0
	Fn11878(m, E, 8923822, E)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto d
l:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	am = *(*int32)(unsafe.Add(a, _consts[37]))
	an = Fn10008(m, am, 0, 9231555, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	goto d
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto z
	}
	y = V
A:
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(z+(aB|y)<<2)))
	if W == -1 {
		goto B
	}
	A = W + z
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X == b {
		C = A
		goto i
	}
	l = A
	n = X
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aC != y {
		goto f
	}
	if n == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y != aD {
		goto f
	}
	aE = Fn28009(m, n+16, b+16, Y)
	a = m.M
	if aE == 0 {
		C = l
		goto i
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == -1 {
		goto D
	}
	B = Z + z
	aa = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aa != b {
		l = B
		n = aa
		goto C
	}
	C = B
i:
	D = C
j:
	ab = D
	goto w
m:
	if o != 45 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if uint32((ap-58)&255) < 246 {
		goto b
	}
	goto n
o:
	I = 2
	goto p
q:
	J = r ^ -1 + h
	K = t
	u = G + 1
E:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	L = (aq - 48) & 255
	if 9 < uint32(L) {
		e = f
		goto a
	}
	v = K*10 + L
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	N = 1
	O = J - N
	if O != 0 {
		J = O
		K = v
		u = u + N
		goto E
	}
	i = v
	goto r
s:
	if i-1 < 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 0 - i
	goto t
e:
	x = w
	goto h
u:
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(j) < uint32(at) {
		goto F
	}
G:
	x = 0
	goto h
F:
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = au + j<<4
	av = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if av != 0 {
		w = Q
		goto e
	}
	goto G
H:
	w = P
	goto e
g:
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U != -1 {
		T = U
		goto v
	}
	goto H
z:
	az = Fn11774(m, b)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = aA
	goto A
B:
	D = 0
	goto j
D:
	D = 0
	goto j
x:
	ac = 3
	goto y
}
func Fn7110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, h, o, p, b, i, q, c, r, j, s, t, u, d, v int32
	var e, w, x, y, z, f, A, B, k, l, C, D, E int32
	var F int64
	g = 25639280
	n = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[63])) = n
	h = *(*int32)(unsafe.Add(a, uint32(l0-44)))
	if h != 0 {
		goto c
	}
d:
	l = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	C = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (C - l) >> 4
	D = Fn11544(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return D
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0-56)))
	p = *(*int32)(unsafe.Add(a, uint32(l0-48)))
	b = p
	i = h
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if q == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, _consts[63]))
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	if j == s {
		goto f
	}
	d = j
g:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	v = *(*int32)(unsafe.Add(a, _consts[63]))
	e = v + 16
	*(*int32)(unsafe.Add(a, _consts[63])) = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[64]))
	if x == e {
		goto h
	}
	f = e
i:
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	B = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = B + 16
b:
	k = i - 1
	if k != 0 {
		b = b + (o<<1&8 ^ 24)
		i = k
		goto e
	}
	goto d
f:
	Fn11225(m, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[63]))
		d = u
		goto g
	}
a:
	return 0
h:
	Fn11225(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[63]))
	f = z
	goto i
}
func Fn7270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, f, n, c, o, p, q, r, g, s, t, d, h, i int32
	var u, v, e, w, x, j int32
	var y, z, A, B, C, D int64
	k = m.G0
	b = k - 128
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if l != 2 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 7 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = l0 - -64
	s = Fn9633(m, g, b+80, b+60, b+56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	Fn9628(m, b+60)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	e = 0
	w = Fn7268(m, r, b+8, b+60, e, e, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 1 {
		goto f
	}
	j = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 128
	return
c:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
d:
	Fn9530(m, 9, 1, 0, 6, l0+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d != 0 {
		goto h
	}
	h = 9
i:
	if d != 0 {
		goto j
	}
	i = 12
k:
	Fn9530(m, h, 2, d, i, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 2
	goto i
j:
	i = 0
	goto k
f:
	j = 3
	goto g
}
func Fn7271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, e, n, c, o, p, q, r, f, s, t, d, g, h int32
	var u, v, i, w, x, j int32
	var y, z, A, B, C, D int64
	k = m.G0
	b = k - 128
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if l != 2 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p != 7 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f = l0 - -64
	s = Fn9633(m, f, b+80, b+60, b+56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	Fn9628(m, b+60)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	i = 0
	w = Fn7268(m, r, b+8, b+60, i, i, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto f
	}
	j = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 128
	return
c:
	e = 2
	Fn9529(m, e, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
d:
	Fn9530(m, 9, 1, 0, 6, l0+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d != 0 {
		goto h
	}
	g = 9
i:
	if d != 0 {
		goto j
	}
	h = 12
k:
	Fn9530(m, g, 2, d, h, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	g = 2
	goto i
j:
	h = 0
	goto k
f:
	j = 2
	goto g
}
func Fn7463(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, i, l, A, j, B, n, o, p, q, r, C, b, s, D, c int32
	var E, t, u, F, v, G, d, w, x, H, e, f, g, h, I, y int32
	var z, J int32
	k = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(i) {
		goto e
	}
	if i == 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 3 {
		b = 1
		goto c
	}
	o = 2
	if n != o {
		goto g
	}
	b = 0
c:
	if i != 2 {
		goto h
	}
	c = l0 - -64
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E != 6 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != 0 {
		d = v
		goto d
	}
	G = *(*int32)(unsafe.Add(a, 12))
	y = 0
	z = G
j:
	Fn7456(m, b, y+16, z)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
b:
	Fn9530(m, h, g, 0, f, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	l = 0
	Fn9529(m, l, 2)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		e = l
		f = k
		g = k
		h = 1
		goto b
	}
a:
	return
f:
	j = 0
	Fn7456(m, j, j, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
g:
	p = 1
	q = l0 + 48
	r = Fn9550(m, q, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r == 2 {
		e = q
		f = o
		g = p
		h = 9
		goto b
	}
	b = base.B2i32(r != 0)
	goto c
h:
	s = 0
	Fn7456(m, b, s, s)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
d:
	w = 16
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = Fn28022(m, d+w)
	a = m.M
	if x == H {
		y = d
		z = x
		goto j
	}
	e = c
	f = w
	g = 2
	h = 9
	goto b
i:
	t = 2
	u = Fn9547(m, c, t)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u != 0 {
		d = u
		goto d
	}
	e = c
	f = 16
	g = t
	h = 9
	goto b
}
func Fn7556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, y, b, g, h, z, c, A, B, i, j, C, k, d, D, l int32
	var n, E, F, o, p, q, r, s, t, u, G, H, e, v, w, I int32
	var J, x int32
	f = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto d
	}
	c = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	i = 1
	j = Fn9547(m, c, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j != 0 {
		k = j
		goto c
	}
	o = c
	p = i
	q = 4
f:
	r = 9
	s = q
	t = o
	u = p
g:
	Fn9530(m, r, u, 0, s, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
b:
	v = 0
	w = Fn7549(m, k, v, e, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	J = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if J&64 != 0 {
		goto i
	}
	x = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto h
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = H
	goto b
d:
	h = 1
	Fn9529(m, h, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		r = h
		s = 0
		t = f
		u = f
		goto g
	}
a:
	return
c:
	if g == 1 {
		goto l
	}
	d = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto m
	}
	n = 2
	E = Fn9553(m, d, b+12, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto k
	}
	o = d
	p = n
	q = 0
	goto f
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	k = B
	goto c
l:
	e = 11
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	e = l
	goto b
i:
	x = 6
	goto j
}
func Fn7640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, e, p, q, r, b, c, s, t, u, v, w, f, g int32
	var x, h, y, z, A, i, B, C, D, j, k, E, F, G, d, H int32
	_, _ = q, C
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if o == 1 {
		goto f
	}
g:
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	q = Fn9987(m, p, 8608183, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = -1
c:
	H = m.G0
	m.G0 = H + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 <= c {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	g = -1
k:
	if g == 0 {
		goto d
	}
	if b == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = x
m:
	if h == 5 {
		goto n
	}
o:
	if b == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = A
q:
	B = *(*int32)(unsafe.Add(a, _consts[66]))
	C = Fn9987(m, B, 8698888, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = -1
	goto c
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		goto h
	}
	goto g
a:
	return 0
d:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == j {
		goto b
	}
	if l1&65 != 1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(G)
b:
	d = 0
	goto c
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, c, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto s
	}
	f = 0
t:
	g = f
	goto k
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if s&1 != 0 {
		goto r
	}
	goto j
s:
	f = -1
	goto t
l:
	h = 3
	goto m
n:
	y = Fn9133(m, b, c, l1, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
	goto o
p:
	i = 3
	goto q
}
func Fn7718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, i, u, j, v, f, w, k, l, x, y, n, o, p, q int32
	var z, A, e, B, d, b, C, r, g, h, D, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != i {
		goto c
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto d
	}
	l = 1
	x = Fn9553(m, f, c+12, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	n = l
	o = f
	p = 9
f:
	q = 0
	Fn9530(m, p, n, q, q, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
b:
	if e != 0 {
		goto h
	}
	d = 1
i:
	b = Fn9490(m, d&120+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*uint8)(unsafe.Add(a, uint32(d+b)+16)) = uint8(r)
	g = e
	h = d + 15
j:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g&7)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(D)
	s = int32(uint32(g) >> 3)
	if s != 0 {
		g = s
		h = h - 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto g
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = A
	goto b
c:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		n = 0
		o = 0
		p = i
		goto f
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	e = k
	goto b
h:
	B = base.I32_div_u_s((34-base.I32_clz(e))&255, int32(3))
	d = B
	goto i
}
func Fn7719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, i, u, j, v, f, w, k, l, x, y, n, o, p, q int32
	var z, A, e, d, b, B, r, g, h, C, s int32
	t = m.G0
	c = t - 16
	m.G0 = c
	i = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != i {
		goto c
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto d
	}
	l = 1
	x = Fn9553(m, f, c+12, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	n = l
	o = f
	p = 9
f:
	q = 0
	Fn9530(m, p, n, q, q, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
g:
	m.G0 = c + 16
	return
b:
	if e != 0 {
		goto h
	}
	d = 1
i:
	b = Fn9490(m, d&8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(r)
	g = e
	h = d + 15
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(h+b))) = uint8(C)
	s = int32(uint32(g) >> 4)
	if s != 0 {
		g = s
		h = h - 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto g
e:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = A
	goto b
c:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		n = 0
		o = 0
		p = i
		goto f
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	e = k
	goto b
h:
	d = int32(uint32(35-base.I32_clz(e)) >> 2)
	goto i
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, b, n, o, g, h, c, p, q, r, d, s, t, u, v int32
	var w, x, e, y, z, A, B, C, i, f, D, j, E, F, G, H int32
	var I, J int64
	_, _, _, _ = q, t, w, A
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if n != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, _consts[69]))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.I64_extend_i32_u(o+l2) <= I {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[70]))
	if h == g {
		d = g
		goto d
	}
	c = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	if uint32(c) < uint32(l2) {
		goto g
	}
h:
	d = c
d:
	if d == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = Fn9253(m, s, 0, 2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn9245(m, v, l1, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if y != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = Fn9253(m, e, z, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	i = C
j:
	f = Fn9240(m, i, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 1
	if uint32(f+j) <= uint32(j) {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + f
l:
	H = m.G0
	m.G0 = H + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	q = 25636464
	J = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, _consts[69])) = J + base.I64_extend_i32_u(c)
	goto f
g:
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[68])) = uint8(r)
	goto h
i:
	i = e
	goto j
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	F = E | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(F)
	goto l
}
func Fn7816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, u, i, v, j, w, x, b, y, z, A, B, k, l, n, o int32
	var p, q, r, s, C, c, d, e, f, D, g, E, F, G, t, H int32
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	j = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 9 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	if k != 0 {
		goto h
	}
	l = 9
i:
	if k != 0 {
		goto j
	}
	n = 14
k:
	c = l
	d = j
	e = n
	f = 1
c:
	Fn9530(m, c, f, 0, e, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
b:
	Fn9213(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9243(m, o, 1, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == -1 {
		goto l
	}
	t = 3
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	Fn9216(m, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
n:
	g = base.B2i32(s != 0)
	goto b
o:
	g = 0
	goto b
e:
	i = 2
	Fn9529(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = 1
		d = h
		e = h
		f = 0
		goto c
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if p == 3 {
		g = 1
		goto b
	}
	q = 2
	if p == q {
		goto o
	}
	r = l0 - -64
	s = Fn9550(m, r, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if s != 2 {
		goto n
	}
	c = 9
	d = r
	e = q
	f = 2
	goto c
f:
	x = *(*int32)(unsafe.Add(a, _consts[71]))
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == y {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[72]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == A {
		goto d
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
h:
	l = 1
	goto i
j:
	n = 0
	goto k
l:
	t = 2
	goto m
}
func Fn8026(m *base.Module, l0 int32) int32 {
	g := m.M
	var k, b, l, c, d, n, o, p, h, e, f, q, r, s, t, u int32
	var v, w, i, x, a, j, y, B, z, A int32
	k = 0
	b = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if b == 45 {
		goto d
	}
	l = 2147483647
	if b != 43 {
		c = l0
		d = l
		goto b
	}
	c = l0 + 1
	d = l
b:
	n = c
	o = c - 1
e:
	p = 1
	h = n + p
	e = o + p
	f = int32(*(*uint8)(unsafe.Add(g, uint32(e))))
	if f == 48 {
		n = h
		o = e
		goto e
	}
	if uint32((f-48)&255) <= 9 {
		goto f
	}
	a = k
	j = e
g:
	if 10 < j-h+1 {
		goto a
	}
	if h == j-9 {
		goto h
	}
	if uint32(a) <= uint32(d) {
		goto c
	}
a:
	y = 0
	Fn8929(m, y, 2, 8845950, y)
	g = m.M
	B = m.ExcPending
	if B != 0 {
		goto i
	}
	if b == 45 {
		goto j
	}
	z = 2147483647
k:
	return z
d:
	c = l0 + 1
	d = -2147483648
	goto b
f:
	q = k
	r = e
	s = f
l:
	t = 10
	u = 255
	v = 48
	w = q*t + s&u - v
	i = r + 1
	x = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	if uint32((x-v)&u) < uint32(t) {
		q = w
		r = i
		s = x
		goto l
	}
	a = w
	j = i
	goto g
c:
	if b == 45 {
		goto m
	}
	A = a
n:
	return A
h:
	if 50 < uint32(f) {
		goto a
	}
	if uint32(d) < uint32(a) {
		goto a
	}
	goto c
i:
	return 0
j:
	z = -2147483648
	goto k
m:
	A = 0 - a
	goto n
}
func Fn8377(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, f, r, e, s, d, c, t, u int32
	var g, v, h, i, w, x int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	l = Fn9565(m, k, 8580701, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn12820(m, f, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	d = Fn28022(m, e)
	a = m.M
	c = Fn9504(m, d, 1, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if d != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(v)
	h = c
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	w = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	Fn9543(m, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	h = u
	i = 6
	goto h
f:
	base.MemoryCopy(m, g, e, d)
	goto g
}
func Fn8382(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, f, r, e, s, d, c, t, u int32
	var g, v, h, i, w, x int32
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	l = Fn9565(m, k, 8580701, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(q-16)))
	if f == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn12821(m, f, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	d = Fn28022(m, e)
	a = m.M
	c = Fn9504(m, d, 1, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = c + 16
	if d != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+g))) = uint8(v)
	h = c
	i = 262
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	w = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[w].(func(*base.Module, int32))(m, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	Fn9543(m, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	u = *(*int32)(unsafe.Add(a, _consts[45]))
	h = u
	i = 6
	goto h
f:
	base.MemoryCopy(m, g, e, d)
	goto g
}
func Fn8452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, c, i, aa, E, ab, ac, ad, ae, af, F, G, s, d, t, e int32
	var u, ag, ah, v, H, I, J, l, n, ai, aj, ak, al, K, L, w int32
	var f, x, g, y, am, an, z, N, O, P, o, p, ao, ap, aq, ar int32
	var h, as, at, au, av, j, b, Q, q, A, R, S, aw, B, T, ax int32
	var U, ay, r, az, V, aA, W, X, aB, aC, k, Y, aD, aE, C, aF int32
	var aG, D int32
	Z = m.G0
	c = Z - 4240
	m.G0 = c
	i = Fn12564(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	E = Fn12579(m, l0, 9159778)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn12575(m, i, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[ad].(func(*base.Module, int32))(m, E)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == 0 {
		h = l0
		goto f
	}
	F = 9216723
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G != 0 {
		goto j
	}
	J = F
k:
	l = J
	n = 0
d:
	ai = Fn27873(m, n)
	a = m.M
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ak = Fn27873(m, aj)
	a = m.M
	if ai-ak == 0 {
		goto l
	}
	K = 9213817
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L != 0 {
		goto m
	}
	P = K
n:
	o = P
	p = 0
e:
	ao = Fn27873(m, p)
	a = m.M
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aq = Fn27873(m, ap)
	a = m.M
	if ao-aq != 0 {
		goto o
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ar == 0 {
		goto b
	}
	h = l0 + 16
f:
	as = Fn11816(m, h, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto p
	}
q:
	j = Fn28022(m, h)
	a = m.M
	if j != 0 {
		goto r
	}
s:
	b = c + 144
	Q = 0
	if j == Q {
		goto t
	}
	q = b + j
	A = Q
u:
	R = A + (q - 1)
	if uint32(R) < uint32(b) {
		goto v
	}
	S = A - 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aw == 47 {
		A = S
		goto u
	}
	B = S
w:
	T = B + (q - 1)
	if uint32(T) < uint32(b) {
		goto x
	}
	U = B - 1
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ay != 47 {
		B = U
		goto w
	}
	r = U
y:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r+q))))
	if az != 47 {
		goto z
	}
	V = r - 1
	if uint32(b) <= uint32(q+V) {
		r = V
		goto y
	}
	aA = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aA)
	k = 1
c:
	if k == 0 {
		C = l1
		goto g
	}
	Y = 144
	base.MemoryFill(m, c, int32(0), Y)
	aD = Fn12073(m, c+Y, c)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD != 0 {
		goto b
	}
	C = l1
g:
	Fn12563(m, i)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	D = C
h:
	m.G0 = c + 4240
	return D
a:
	return 0
i:
	D = 0
	goto h
b:
	Fn12563(m, i)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	D = 0
	goto h
j:
	s = l0 + 1
	d = F
	t = 7
	e = G
A:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if u == 0 {
		l = d
		n = e
		goto d
	}
	if t == 0 {
		l = d
		n = e
		goto d
	}
	if e != u {
		goto B
	}
C:
	v = 1
	H = d + v
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if I != 0 {
		s = s + v
		d = H
		t = t - v
		e = I
		goto A
	}
	J = H
	goto k
B:
	ag = Fn27873(m, e)
	a = m.M
	ah = Fn27873(m, u)
	a = m.M
	if ag != ah {
		l = d
		n = e
		goto d
	}
	goto C
l:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if al == 0 {
		goto b
	}
	h = l0 + 7
	goto f
m:
	w = l0 + 1
	f = K
	x = 16
	g = L
D:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y == 0 {
		o = f
		p = g
		goto e
	}
	if x == 0 {
		o = f
		p = g
		goto e
	}
	if g != y {
		goto E
	}
F:
	z = 1
	N = f + z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != 0 {
		w = w + z
		f = N
		x = x - z
		g = O
		goto D
	}
	P = N
	goto n
E:
	am = Fn27873(m, g)
	a = m.M
	an = Fn27873(m, y)
	a = m.M
	if am != an {
		o = f
		p = g
		goto e
	}
	goto F
o:
	C = l0
	goto g
p:
	au = Fn8910(m, h, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	goto q
r:
	base.MemoryCopy(m, c+144, h, j)
	goto s
t:
	k = 0
	goto c
v:
	aC = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aC)
	k = 1
	goto c
x:
	ax = 46
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ax)
	k = 1
	goto c
z:
	W = j + r
	X = 1
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(W+b+X))) = uint8(aB)
	k = W + X
	goto c
}
func Fn8722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, f, j, b, k, l, n, o, d, g, p, q, r, h, e int32
	var s, t, u, v, w, x, y int64
	_ = q
	i = m.G0
	c = i - 16
	m.G0 = c
	f = 1
	j = *(*int32)(unsafe.Add(a, _consts[74]))
	b = m.T0[j].(func(*base.Module, int32, int32) int32)(m, f, 528)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	l = *(*int32)(unsafe.Add(a, _consts[75]))
	if l == 0 {
		goto c
	}
	n = Fn8909(m, l1, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != -1 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	h = 2000
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	e = 1
b:
	m.G0 = c + 16
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = l1
	d = 0
	g = Fn9269(m, l1, 8623239, d, d, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	q = Fn9116(m, b+8, 513, 9226517, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 7890
	goto d
}
func Fn8875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, c, l, n, o, p, q, d, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, e, G int32
	f = m.G0
	b = f - 560
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[g].(func(*base.Module, int32))(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	c = m.T0[k].(func(*base.Module, int32, int32) int32)(m, i, b+16)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 1 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	switch q - 254 {
	case 0:
		goto b
	case 1:
		goto e
	default:
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, l1, 2027, 9210829, 8485616)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn8929(m, 0, 2, 9016337, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if e != 0 {
		goto f
	}
c:
	m.G0 = b + 560
	return c
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, l1, 2027, 9210829, 8485616)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+556))
	if d != 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.T0[v].(func(*base.Module, int32))(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+556))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.T0[s].(func(*base.Module, int32, int32, int32, int32))(m, l1, d, b+547, b+34)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
f:
	m.T0[e].(func(*base.Module, int32))(m, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9018(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, l, e, b, n, d, o, f, p, q, r, g, h, s int32
	var t, i, u, v, w int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, _consts[83]))
	if e != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	Fn8929(m, 8704738, 8, 8739966, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
d:
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	s = Fn8995(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[83]))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 16
	Fn8929(m, 8704738, 8, 9242723, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[45]))
	g = r
	h = 6
	goto c
e:
	b = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if b == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Fn9490(m, b&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if b != 0 {
		goto g
	}
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(p)
	g = d
	h = 262
	goto c
g:
	base.MemoryCopy(m, f, n, b)
	goto h
}
func Fn9072(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, f, l, n, C, o, p, q, D, r, E, F, g, s, h int32
	var t, i, b, c, j, G, H, u, v, w, d, e, I, J, K, k int32
	var L, N, O, x, P, y, Q, R, S, T, U, V, z, W, X int32
	_ = U
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, _consts[84]))
	if f == 0 {
		goto a
	}
	l = 80
	n = Fn28014(m, f, l)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if C == l {
		goto g
	}
	o = 0
h:
	if o == 0 {
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if F != 0 {
		goto a
	}
j:
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	if g == 0 {
		goto a
	}
	s = 9020521
	h = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t == h {
		d = s
		e = h
		goto c
	}
	i = g + 1
	b = s
	c = t
k:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j == 0 {
		goto l
	}
	if c == j {
		goto d
	}
	G = Fn27873(m, c)
	a = m.M
	H = Fn27873(m, j)
	a = m.M
	if G == H {
		goto d
	}
	d = b
	e = c
c:
	I = Fn27873(m, e)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	K = Fn27873(m, J)
	a = m.M
	if I-K != 0 {
		goto a
	}
	k = 0
	L = *(*int32)(unsafe.Add(a, _consts[86]))
	m.T0[L].(func(*base.Module, int32, int32, int32))(m, k, k, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
m:
	U = Fn11293(m, 25638224, l0, 25635672)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[87]))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
	X = m.G0
	m.G0 = X + 32
	return 0
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if O == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	y = P - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, _consts[87]))
	Fn11804(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
e:
	S = Fn11261(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = 775
	*(*int32)(unsafe.Add(a, _consts[87])) = S
	goto m
g:
	o = n
	goto h
i:
	p = 112
	q = Fn28014(m, f, p)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if D == p {
		goto n
	}
	r = 0
o:
	if r == 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	if E&1 == 0 {
		goto j
	}
	goto a
n:
	r = q
	goto o
p:
	d = v
	e = h
	goto c
l:
	d = b
	e = c
	goto c
d:
	u = 1
	v = b + u
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w != 0 {
		i = i + u
		b = v
		c = w
		goto k
	}
	goto p
b:
	return 0
}
func Fn9267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, c, l, b, n, o, p, g, h, q, r, d, s, t, u int32
	var v, w, i, x, j, y, z, A, e int32
	_ = z
	f = 0
	k = m.G0
	c = k - 16
	m.G0 = c
	if l0 == f {
		e = f
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	b = Fn9264(m, l0, c+12, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if g == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, b, r, 8623239, l1&-9, 0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	if l1&8 == 0 {
		goto c
	}
	if b != 0 {
		goto h
	}
c:
	if b == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[90]))
	if i == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(x)+20))
	y = Fn28022(m, j)
	a = m.M
	z = Fn11318(m, i, j, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	e = d
b:
	m.G0 = c + 16
	return e
a:
	return 0
e:
	Fn9217(m, 9002701, l2, l1, 21, 8395912, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = f
	goto b
f:
	h = 0
	Fn9220(m, b, l2, l1, 2, 1, 40, 8905332, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = h
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = b
	t = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = t | 66
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	Fn9225(m, v, l2, 8395912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, d, r, f, s, t, g, u, c, e, v, h, i, j int32
	var w, k, x, l, y, n, z, o, A int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if q != 0 {
		goto b
	}
	d = Fn10027(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	if l1 == f {
		c = f
		goto c
	}
	if l2 == 0 {
		c = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(s) < uint32(l2) {
		c = f
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = 20
	u = *(*int32)(unsafe.Add(a, uint32(t+l2*g-g)))
	c = u + 16
c:
	e = Fn11853(m, 0, l3, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	if c != 0 {
		goto e
	}
	h = 9357320
f:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = h
	if c != 0 {
		goto g
	}
	i = 9357320
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	if c != 0 {
		goto i
	}
	j = 9357320
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn11878(m, l0, 9034824, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if k&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	if k&128 != 0 {
		goto k
	}
	Fn9443(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto l
	}
	Fn9443(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	h = 9260179
	goto f
g:
	i = c
	goto h
i:
	j = 9273926
	goto j
k:
	Fn28045(m, e)
	a = m.M
	goto d
l:
	Fn28045(m, d)
	a = m.M
	goto b
}
func Fn9546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, e, h, b, k, z, A, l, n, B, o, c, C, D, p, E int32
	var i, j, q, r, s, f, t, g, u, F, v, w, G, H, I, x int32
	var d int32
	y = m.G0
	e = y - 16
	m.G0 = e
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 == 0 {
		goto d
	}
	k = 1
	if h != k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = k
a:
	m.G0 = e + 16
	return d
d:
	if h == 6 {
		goto e
	}
	if h == 8 {
		goto g
	}
h:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	if l3 != 0 {
		goto i
	}
	n = 30
j:
	Fn9535(m, l2, n, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	d = l
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn10044(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if b != 0 {
		goto k
	}
	v = c
l:
	if v != 0 {
		goto m
	}
	if l3 != 0 {
		goto n
	}
	w = 30
o:
	Fn9535(m, l2, w, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	d = 0
	goto a
g:
	z = Fn9547(m, l0, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 0 {
		goto e
	}
	goto h
b:
	return 0
i:
	n = 31
	goto j
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	Fn9537(m, l2, 8684767, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	d = x
	goto a
k:
	if c == 0 {
		goto f
	}
	if c == b {
		goto p
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto q
	}
	s = c
r:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto c
	}
	if f != 0 {
		s = f
		goto r
	}
	g = t
c:
	u = g
s:
	if u == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = F
	goto l
p:
	d = 1
	goto a
q:
	p = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if p == 0 {
		goto t
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+288))
	i = E
	j = p - 1
u:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto u
	}
	g = r
	goto c
t:
	u = 0
	goto s
m:
	d = 1
	goto a
n:
	w = 31
	goto o
}
func Fn9567(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, n, f, o, p, q, e, c, r, g, s, t, h, b, u int32
	var i, v, w, x, j, y, z, k int32
	_, _, _, _ = o, s, v, y
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if l&4 == 0 {
		goto f
	}
g:
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+20))
	f = *(*int32)(unsafe.Add(a, uint32(n)+24))
	o = 25638380
	p = *(*int32)(unsafe.Add(a, _consts[91]))
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, _consts[91])) = q
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e&1 != 0 {
		goto h
	}
	h = c
i:
	if e&536870911 == 1 {
		goto b
	}
	b = h
j:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if u == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if i == 0 {
		goto c
	}
	v = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, i, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if x == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if j == 0 {
		goto d
	}
	y = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, j, b+24, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	k = b + 48
	if k != c+e*24 {
		b = k
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, _consts[91])) = p
	goto g
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto e
	}
	s = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, g, c, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	h = c + 24
	goto i
a:
	return
}
func Fn9657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, c, d, e, l, f, g, n, o, b, p, h, i, q, r, s int32
	var t, u, v, j, w int32
	_, _ = n, s
	k = m.G0
	c = k - 16
	m.G0 = c
	d = Fn28022(m, l4)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 22
	f = e + 16
	if d != 0 {
		goto c
	}
d:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(d+f))) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	n = 25638380
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	b = Fn9490(m, l3&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = b + 16
	if l3 != 0 {
		goto e
	}
f:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+h))) = uint8(i)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if u&64 != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[91])) = o
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, f, l4, d)
	goto d
e:
	base.MemoryCopy(m, h, l2, l3)
	goto f
}
func Fn9678(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, k, g, l, n, h, b, u, c, v, i, j, o, p, f int32
	var w, q, x, e, r, y, s int32
	t = l0
	d = *(*int32)(unsafe.Add(a, _consts[92]))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 32 <= uint32(k-g) {
		goto b
	}
	l = 48
	n = k - d
	if uint32(n) < uint32(l) {
		goto c
	}
	h = n
d:
	b = Fn9490(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[92])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	c = b + 16
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(t)
	v = 1536
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(v)
	i = -1
	j = c + 8
	o = 6
g:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 4
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if i != -1 {
		e = i
		goto a
	}
	if f == 0 {
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if w&65534 == 64 {
		goto i
	}
	q = 4
j:
	x = *(*int32)(unsafe.Add(a, uint32(f+q)))
	e = x
a:
	r = o - 1
	if r != 0 {
		i = e
		j = j + 4
		o = r
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	if e == -1 {
		goto k
	}
	s = e
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 32
	c = g
	goto f
c:
	h = l
	goto d
e:
	return 0
h:
	e = -1
	goto a
i:
	q = 20
	goto j
k:
	s = y
	goto l
}
func Fn9702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, l, c, r, s, t, d, u, e, v, f, w, x, y, g int32
	var n, z, A, B, h, C, i, D, j, E, F, G, o, k, H, I int32
	var p, J int32
	_, _ = w, E
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		goto b
	}
c:
	return
b:
	b = l2 + 12
	l = 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if r == 64 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e) < uint32(v) {
		g = e
		n = d
		goto g
	}
	f = e
h:
	w = Fn11745(m, l0, f, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = f
	n = y
g:
	z = 123
	*(*uint8)(unsafe.Add(a, uint32(g+n+15))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	Fn9694(m, l0, c, 0, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(D) {
		o = h
		k = i
		goto j
	}
	j = i
k:
	E = Fn11745(m, l0, j, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = G
	k = j
j:
	H = 125
	*(*uint8)(unsafe.Add(a, uint32(o+k+15))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
l:
	p = l + 1
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(p) < uint32(J) {
		b = b + 4
		l = p
		goto d
	}
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn9706(m, l0, l1, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto l
	}
a:
	return
f:
	f = 1
	goto h
i:
	j = 1
	goto k
}
func Fn9855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, d, s, t, u, g, h, v, N, w, O, x, i, y int32
	var j, P, Q, c, z, A, R, B, C, D, k, l, E, S, F, T int32
	var G, n, H, o, I, J, U, b, K, e, V, f, W, L, X, Y int32
	var Z int32
	if l1 == 0 {
		b = l0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, _consts[61]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+260))
	d = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if p == d {
		goto f
	}
	c = p
	z = q
g:
	A = *(*int32)(unsafe.Add(a, uint32(z)+264))
	R = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if R != c {
		b = l0
		goto a
	}
	B = 16
	C = l0 + B
	D = A + B
	if C == D {
		goto h
	}
	if c == 0 {
		goto b
	}
	k = C
	l = D
	E = c
i:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[1]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[1]))))
	if F == G {
		goto j
	}
	o = F - G
c:
	if o != 0 {
		b = l0
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I == 0 {
		b = l0
		goto a
	}
	J = I
k:
	U = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b = U
a:
	K = b + 16
	e = Fn28022(m, K)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != V {
		goto l
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Y&64 == 0 {
		goto m
	}
n:
	return b
f:
	s = 16
	t = l0 + s
	u = r + s
	if t == u {
		goto o
	}
	if d == 0 {
		goto d
	}
	g = t
	h = u
	v = d
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[1]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[1]))))
	if w == x {
		goto q
	}
	j = w - x
e:
	if j == 0 {
		J = l1
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, _consts[61]))
	c = P
	z = Q
	goto g
o:
	j = 0
	goto e
d:
	j = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto e
q:
	i = 1
	y = v - i
	if y != 0 {
		g = g + i
		h = h + i
		v = y
		goto p
	}
	goto d
h:
	o = 0
	goto c
b:
	o = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto c
j:
	n = 1
	H = E - n
	if H != 0 {
		k = k + n
		l = l + n
		E = H
		goto i
	}
	goto b
l:
	f = Fn9490(m, e&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	L = f + 16
	if e != 0 {
		goto s
	}
t:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(e+L))) = uint8(X)
	return f
r:
	return 0
s:
	base.MemoryCopy(m, L, K, e)
	goto t
m:
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	goto n
}
func Fn10135(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, c, i, j, r, s, d, e, f, k, l, n, t, u int32
	var o, v, w int32
	var x, y, z, A, g, h float64
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 4 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + s
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	k = f + e
	if base.B2i32(e < 0) != base.B2i32(k < f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	return l1 + 28
a:
	v = Fn10131(m, l0, l1, c, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	return v
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(g, h)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	g = z
	h = A
	goto b
c:
	if i == 5 {
		goto h
	}
	goto a
d:
	if j != 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	g = base.F64_convert_i32_s(r)
	h = x
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_add(base.F64_convert_i32_s(f), base.F64_convert_i32_s(e))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	g = y
	h = base.F64_convert_i32_s(t)
	goto b
g:
	return 0
}
func Fn10140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, c, i, j, r, s, d, e, f, k, l, n, t, u int32
	var o, v, w int32
	var x, y, z, A, g, h float64
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 4 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + s
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	k = e - f
	if base.B2i32(e < f) != base.B2i32(k < 0) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	return l1 + 28
a:
	v = Fn10137(m, l0, l1, c, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	return v
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_sub(g, h)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	g = z
	h = A
	goto b
c:
	if i == 5 {
		goto h
	}
	goto a
d:
	if j != 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	g = base.F64_convert_i32_s(r)
	h = x
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_sub(base.F64_convert_i32_s(e), base.F64_convert_i32_s(f))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	g = y
	h = base.F64_convert_i32_s(t)
	goto b
g:
	return 0
}
func Fn10143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, c, g, h, r, s, d, i, j, k, l, n, t, u, o int32
	var v, w int32
	var x, y, z, A, e, f float64
	var p int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g != 4 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 4 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	p = base.I64_extend_i32_s(i) * base.I64_extend_i32_s(j)
	k = base.I32_wrap_i64(p)
	if base.I32_wrap_i64(int64(uint64(p)>>32)) != k>>31 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	l = 4
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	return l1 + 28
a:
	v = Fn10142(m, l0, l1, c, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto g
	}
	return v
b:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_mul(e, f)
	return l1 + 28
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 5 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*float64)(unsafe.Add(a, uint32(b)))
	e = z
	f = A
	goto b
c:
	if g == 5 {
		goto h
	}
	goto a
d:
	if h != 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	e = base.F64_convert_i32_s(r)
	f = x
	goto b
e:
	*(*float64)(unsafe.Add(a, uint32(d))) = base.F64_mul(base.F64_convert_i32_s(i), base.F64_convert_i32_s(j))
	l = 5
	goto f
i:
	if n != 4 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	e = y
	f = base.F64_convert_i32_s(t)
	goto b
g:
	return 0
}
func Fn10267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, c, f, g, o, p, q, h, r, s, t, i, j, u int32
	var v, w, k, x, y int32
	var z, A, B, C, d, e float64
	_ = s
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= p {
		goto c
	}
h:
	s = 25493620
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	i = t - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if u != 1 {
		k = j
		goto d
	}
	v = Fn10127(m, l0, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	return v
a:
	x = Fn10258(m, l0, l1, c, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	return x
d:
	return k
c:
	k = l1 + 56
	goto d
b:
	if base.F64_gt(e, d) != 0 {
		goto h
	}
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*float64)(unsafe.Add(a, uint32(b)))
	d = B
	e = C
	goto b
f:
	if f == 5 {
		goto k
	}
	goto a
g:
	if g != 5 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(o)
	e = z
	goto b
l:
	if h != 4 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	d = A
	e = base.F64_convert_i32_s(r)
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
e:
	return 0
}
func Fn10278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, c, f, g, o, p, q, h, r, s, t, i, j, u int32
	var v, w, k, x, y int32
	var z, A, B, C, d, e float64
	_ = s
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + n
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f != 4 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 4 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < p {
		goto c
	}
h:
	s = 25493620
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	i = t - 1
	*(*int32)(unsafe.Add(a, _consts[94])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto i
	}
j:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if u != 1 {
		k = j
		goto d
	}
	v = Fn10127(m, l0, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	return v
a:
	x = Fn10269(m, l0, l1, c, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	return x
d:
	return k
c:
	k = l1 + 56
	goto d
b:
	if base.F64_ge(e, d) != 0 {
		goto h
	}
	goto c
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 5 {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	C = *(*float64)(unsafe.Add(a, uint32(b)))
	d = B
	e = C
	goto b
f:
	if f == 5 {
		goto k
	}
	goto a
g:
	if g != 5 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.F64_convert_i32_s(o)
	e = z
	goto b
l:
	if h != 4 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	d = A
	e = base.F64_convert_i32_s(r)
	goto b
i:
	*(*int32)(unsafe.Add(a, _consts[94])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
e:
	return 0
}
func Fn10494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, c, d, l, n, o, p, f, q, r, s, t, u, h, i int32
	var v, g, j, w, e, x, y, z int32
	var A int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto e
	}
	if b == 0 {
		goto b
	}
	if d&65280 == 0 {
		e = c
		goto c
	}
	if d&255 != 10 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if v == 0 {
		e = i
		goto c
	}
	g = i
g:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	e = g
c:
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = A
b:
	y = Fn10491(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10099(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	n = Fn10491(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
f:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if p&4097 != 0 {
		g = c
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&-1008 == 0 {
		goto h
	}
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	t = Fn10491(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return t
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn11215(m, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn10557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, q, d, r, s, e, t, g, u, h, v, w, x, b int32
	var i, y, z, A, B, C, j, D, E, F, k, G, H, f, I, l int32
	var J, n, K, L, N int32
	_ = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 6 {
		goto g
	}
	d = Fn11650(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d != 0 {
		b = d
		i = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if t == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	h = u - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if y&10 != 0 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if z&16 == 0 {
		goto i
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = C
j:
	Fn11317(m, j, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E&64 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	k = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	Fn9443(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if I == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	n = J - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N + 28
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	b = 0
	i = q
	goto c
a:
	return 0
h:
	j = 25638224
	goto j
i:
	A = Fn10057(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn10760(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, d, e, k, v, l, w, x, y, z, b, n, A, c, B, o int32
	var p, f, g, q, h, r, s, i, C, D, E, F, G, H, I, t int32
	var J, j int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if l == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n&1 != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == B {
		goto a
	}
	if n&4 == 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11581(m, b, C, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = F
c:
	m.G0 = d + 16
	return j
f:
	w = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	Fn11878(m, 0, 9034659, d)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = 0
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = z
		goto c
	}
b:
	return 0
a:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	t = l0 + G
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = J + 28
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto i
	}
	p = b
j:
	f = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if f != 0 {
		goto k
	}
l:
	if c == 0 {
		goto m
	}
	h = c
n:
	r = base.B2i32(f == h)
	if r == 0 {
		goto o
	}
d:
	i = r
e:
	if i != 0 {
		goto a
	}
	goto h
i:
	p = o
	goto j
k:
	g = f
p:
	if c == g {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != 0 {
		g = q
		goto p
	}
	goto l
q:
	i = 1
	goto e
m:
	i = 0
	goto e
o:
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if s != 0 {
		h = s
		goto n
	}
	goto d
	goto d
}
func Fn10815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, n, o, p, q, b, r, s, e, t, g, u, h, v, w int32
	var x, y, f, c, z, A, B, i, C, D, j, E, k int32
	var F, G int64
	l = m.G0
	d = l - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn10124(m, l0+4, o, d+12, p+q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + y
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if z == 10 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = c
a:
	k = l1 + 28
f:
	m.G0 = d + 16
	return k
b:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if t == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	h = u - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = x
	goto f
e:
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	i = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if D == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	goto a
g:
	Fn9486(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, B, q, C, b, D, E, F, G, H, I, J, K, L int32
	var N, O, c, P, Q, j, R, S, g, T, k, U, r, s, V, W int32
	var X, Y, t, l, Z, aa, e, ab, ac, ad, ae, af, d, ag, ah, n int32
	var ai, aj, h, ak, o, al, u, v, am, an, ao, ap, w, p, aq, ar int32
	var f, as, at, au, x, i, av int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	B = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[96])))
	q = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch q {
	case 0:
		x = b
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	default:
	}
	ae = *(*int32)(unsafe.Add(a, _consts[98]))
	af = *(*int32)(unsafe.Add(a, _consts[99]))
	d = *(*int32)(unsafe.Add(a, uint32(af+q&255<<2)))
	if d&65536 != 0 {
		goto k
	}
	n = 0
l:
	if d&131072 != 0 {
		goto m
	}
	h = n
n:
	if uint32(d) < 262144 {
		f = h
		goto a
	}
	if d&524288 != 0 {
		goto o
	}
	if d&1048576 != 0 {
		goto p
	}
	if d&262144 != 0 {
		goto q
	}
	if d&16777216 != 0 {
		goto r
	}
	if d&2097152 != 0 {
		goto s
	}
	if d&33554432 == 0 {
		f = h
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, _consts[100]))
	f = h<<1 | base.B2i32(ar != -1)
a:
	as = *(*int32)(unsafe.Add(a, uint32(ae+(f+d&65535)<<2)))
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto c
	}
	x = at
f:
	i = x
d:
	av = m.G0
	m.G0 = av + 32
	return i
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
h:
	L = *(*int32)(unsafe.Add(a, _consts[98]))
	N = *(*int32)(unsafe.Add(a, _consts[99]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	c = *(*int32)(unsafe.Add(a, uint32(N+O<<2)))
	if c&65536 != 0 {
		goto t
	}
	j = 0
u:
	if c&131072 != 0 {
		goto v
	}
	g = j
w:
	if uint32(c) < 262144 {
		e = g
		goto b
	}
	if c&524288 != 0 {
		goto x
	}
	if c&1048576 != 0 {
		goto y
	}
	if c&262144 != 0 {
		goto z
	}
	if c&16777216 != 0 {
		goto A
	}
	if c&2097152 != 0 {
		goto B
	}
	if c&33554432 == 0 {
		e = g
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[100]))
	e = g<<1 | base.B2i32(aa != -1)
b:
	ab = *(*int32)(unsafe.Add(a, uint32(L+(e+c&65535)<<2)))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	i = ac
	goto d
j:
	i = b | 1
	goto d
i:
	J = *(*int32)(unsafe.Add(a, _consts[97]))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K | 1
	goto d
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if D&1 != 0 {
		goto C
	}
	H = Fn10491(m, l0, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	i = H
	goto d
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[97])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11228(m, F, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	i = 1
	goto d
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	Q = *(*int32)(unsafe.Add(a, uint32(P<<2)+uint32(_consts[101])))
	j = Q
	goto u
v:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	S = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[101])))
	g = S + j*5
	goto w
x:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	k = g<<1 | base.B2i32(T != 0)
	U = *(*int32)(unsafe.Add(a, _consts[100]))
	if U != -1 {
		goto D
	}
	r = k
E:
	if int32(uint32(c&33554432)>>25) != 0 {
		goto F
	}
	s = k
G:
	e = s
	goto b
D:
	r = k + 2
	goto E
F:
	s = r
	goto G
y:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = g<<1 | base.B2i32(uint32(V) < 13)
	goto b
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	X = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[101])))
	e = X + g*5
	goto b
A:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = 1
	e = Y&t | g<<(uint(t)%32)
	goto b
B:
	l = g * 3
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	switch Z - 18 {
	case 0:
		goto H
	default:
		e = l
		goto b
	case 16:
	}
	e = l + 2
	goto b
H:
	e = l + 1
	goto b
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag<<2)+uint32(_consts[101])))
	n = ah
	goto l
m:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[101])))
	h = aj + n*5
	goto n
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	o = h<<1 | base.B2i32(ak != 0)
	al = *(*int32)(unsafe.Add(a, _consts[100]))
	if al != -1 {
		goto I
	}
	u = o
J:
	if int32(uint32(d&33554432)>>25) != 0 {
		goto K
	}
	v = o
L:
	f = v
	goto a
I:
	u = o + 2
	goto J
K:
	v = u
	goto L
p:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = h<<1 | base.B2i32(uint32(am) < 13)
	goto a
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+53)))
	ao = *(*int32)(unsafe.Add(a, uint32(an<<2)+uint32(_consts[101])))
	f = ao + h*5
	goto a
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = 1
	f = ap&w | h<<(uint(w)%32)
	goto a
s:
	p = h * 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	switch aq - 18 {
	case 0:
		goto M
	default:
		f = p
		goto a
	case 16:
	}
	f = p + 2
	goto a
M:
	f = p + 1
	goto a
}
func Fn11189(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, y, z, l, A, B, C, b, n, D, o, E, p, F, q, G int32
	var r, s, e, c, H, I, J, K, L, f, N, O, t, g, u, d int32
	var v, h, w, x, i, P, Q, R, j, S int32
	_, _, _ = H, J, Q
	k = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		j = k
		goto b
	}
	A = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		j = 1
		goto b
	}
	C = m.G0
	b = C - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Fn28022(m, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = Fn28022(m, o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = Fn28022(m, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = Fn28022(m, q)
	a = m.M
	r = D + E + F + G
	s = r + 21
	e = Fn28044(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	c = r + 20
	H = Fn9116(m, e, c, 9310555, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 25648916
	K = *(*int32)(unsafe.Add(a, _consts[102]))
	L = *(*int32)(unsafe.Add(a, _consts[103]))
	f = Fn9497(m, K, s+L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = f
	O = Fn28022(m, f)
	a = m.M
	t = O + f
	if c == 0 {
		i = t
		goto c
	}
	g = e
	u = c
	d = t
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if v == 0 {
		i = d
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(v)
	h = 1
	w = d + h
	x = u - h
	if x != 0 {
		g = g + h
		u = x
		d = w
		goto e
	}
	i = w
c:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(P)
	Q = 25648920
	R = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = R + c
	Fn28045(m, e)
	a = m.M
	m.G0 = b + 16
	j = 0
b:
	S = m.G0
	m.G0 = S + 32
	return j
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn11214(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, n, b, o, g, p, h, q, d, r, e, s, i int32
	var c, j, k, l, t, u, v int64
	_ = o
	f = l0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = 25641972
	g = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(f)
	if f == 0 {
		goto a
	}
	if g&1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[105]))
	if p != 0 {
		goto a
	}
	h = Fn9441(m, 65536)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, _consts[105])) = h
	*(*int64)(unsafe.Add(a, _consts[106])) = 70368744187665
	c = 0
	*(*int64)(unsafe.Add(a, _consts[107])) = c
	*(*int64)(unsafe.Add(a, _consts[108])) = c
	*(*int64)(unsafe.Add(a, _consts[109])) = 4294967296
	*(*int64)(unsafe.Add(a, _consts[110])) = c
	*(*int64)(unsafe.Add(a, _consts[111])) = c
	*(*int64)(unsafe.Add(a, _consts[112])) = c
	*(*int32)(unsafe.Add(a, _consts[113])) = 1
	*(*int32)(unsafe.Add(a, _consts[114])) = d
	*(*int32)(unsafe.Add(a, _consts[115])) = d
	*(*uint8)(unsafe.Add(a, _consts[116])) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	r = m.G0
	e = r - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, _consts[117]))
	i = Fn27780(m, s, 1, e+8)
	a = m.M
	if i != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int64)(unsafe.Add(a, uint32(e)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	t = j - l*k
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(t)
d:
	m.G0 = e + 16
	u = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[118])) = u + v*1000000000
a:
	m.G0 = b + 16
	return g & 1
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[29])) = i
	goto d
}
func Fn11257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, l, n, g, b, d, e, o, p, h, i, q, j, r, k int32
	var s int32
	f = m.G0
	c = l2 + 1
	if 32769 <= uint32(c) {
		goto b
	}
	g = f - (l2+16)&-16
	m.G0 = g
	b = g
c:
	if l2 != 0 {
		goto d
	}
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l2))) = uint8(q)
	j = Fn11258(m, l0, b, l2)
	a = m.M
	if j != 0 {
		goto f
	}
	k = 0
g:
	if 32769 <= uint32(c) {
		goto h
	}
a:
	m.G0 = f
	return k
b:
	l = Fn9490(m, c)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = l
		goto c
	}
i:
	return 0
d:
	d = l1
	e = b
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[1]))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	h = 1
	i = d + h
	if uint32(i) < uint32(l1+l2) {
		d = i
		e = e + h
		goto j
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	k = r
	goto g
h:
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	goto a
	goto a
}
func Fn11440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var e, b, l, n, o, c, g, h, p, q, r, i, s, d, f, t int32
	var j, k, u, v int32
	var w, x int64
	e = m.G0
	b = e + -64
	m.G0 = b
	if l6 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	w = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	if l6 == 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l8)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	x = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
b:
	if l1 != 0 {
		c = l1
		goto c
	}
	if l0 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = o
c:
	if l2 != 0 {
		goto f
	}
g:
	if c != 0 {
		goto h
	}
	i = Fn10116(m, l3, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == 0 {
		goto i
	}
	d = i
j:
	if l2 == 0 {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	f = d
d:
	if l0 != 0 {
		goto k
	}
	j = c
l:
	k = 0
	Fn10039(m, f, l0, j, l5, l6, e+-32, k, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	m.G0 = b - -64
	return l5
e:
	c = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn11874(m, 16, 8566133, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g != 0 {
		f = g
		goto d
	}
	goto g
h:
	h = Fn11257(m, c+44, l3, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	Fn11874(m, 16, 8561980, e+-48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = t
	goto l
}
func Fn11559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, g, i, j, o, p, c, q, r, s, t, u, v, k, h int32
	var w, x, y, z, e, A, B, f, C, D, l, E, F, G, d int32
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[97]))
	if g == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if j == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	p = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if o != p {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if l3 != c {
		goto d
	}
e:
	h = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if w&2 == h {
		d = h
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = 8695082
	Fn11878(m, 0, 9032998, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	d = h
b:
	m.G0 = b + 16
	return d
a:
	e = 1
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + e
	B = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = 0
	Fn10039(m, l2, l3, B, l4, f, f, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = D - 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	if l == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if F&-1008 != 0 {
		d = e
		goto b
	}
	Fn11215(m, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	d = e
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q&-1073741824 != 1073741824 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if r&64 != 0 {
		goto g
	}
	k = c
h:
	if k != l3 {
		goto a
	}
	goto e
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = Fn11333(m, 25638692, s)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	k = v
	goto h
c:
	return 0
f:
	Fn11600(m, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	d = e
	goto b
}
func Fn11580(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, p, f, q, r, g, s, t, d, u, e, v, h, w int32
	var x, b, i, y, j, z, k, l, A int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q)+68))
	g = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	d = m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, r, g, g, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if d == c {
		goto b
	}
	if h&65280 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(x)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto e
	}
	Fn9443(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 25639048 {
		goto f
	}
	Fn9443(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	m.G0 = c + 16
	return
d:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
e:
	Fn28045(m, b)
	a = m.M
	goto c
f:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[119])) = l
	*(*int32)(unsafe.Add(a, _consts[120])) = l
	goto g
}
func Fn11635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, i, b, f, c, j, g, k, l, d, h, n, o, p, q, r int32
	var s, t, u int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if e != 0 {
		goto d
	}
e:
	return
b:
	*(*int32)(unsafe.Add(a, _consts[121])) = l0
	r = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(r)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	t = *(*int32)(unsafe.Add(a, uint32(s+l1*28)+20))
	*(*int32)(unsafe.Add(a, _consts[93])) = t
	Fn11874(m, 64, 8896463, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[121])) = l0
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[122])) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	p = *(*int32)(unsafe.Add(a, uint32(o+l1*28)+20))
	*(*int32)(unsafe.Add(a, _consts[93])) = p
	Fn11874(m, 64, 8896423, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = i + 12
	f = e
g:
	c = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if c == 0 {
		goto a
	}
	j = base.B2i32(uint32(l1) < uint32(c))
	if j == 0 {
		goto h
	}
i:
	if uint32(c) <= uint32(l2) {
		goto j
	}
k:
	if uint32(l1) < uint32(c) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
l:
	if uint32(d) < uint32(l1) {
		goto a
	}
	if uint32(l2) < uint32(c) {
		goto b
	}
	if uint32(d) < uint32(l2) {
		goto b
	}
a:
	h = f - 1
	if h != 0 {
		b = b + 16
		f = h
		goto g
	}
	goto e
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l1) < uint32(g) {
		d = g
		goto l
	}
	goto i
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(l2) <= uint32(k) {
		goto f
	}
	goto k
c:
	return
}
func Fn11658(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, k, d, l, n, e, o, f, p, q, r, g, s, t int32
	var u, v, w, h, b int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch j - 3 {
	case 0:
		goto d
	case 1, 2:
		goto e
	case 3:
		goto f
	case 4, 6:
		b = -1
		goto a
	case 5:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	b = h
a:
	m.G0 = c + 16
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, 19)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	b = 0 - (base.B2i32(u == -1) | base.B2i32(w != 0))
	goto a
f:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 58 <= l {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = Fn11638(m, d+16, n, l1, l1, 1, 0, c+15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	f = -1
	if e == 0 {
		b = f
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if p == 1 {
		goto i
	}
c:
	b = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	b = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	b = -1
	goto a
b:
	return 0
i:
	Fn11872(m, 2, 8919432, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if r != 0 {
		b = f
		goto a
	}
	goto c
	goto c
}
func Fn11741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, k, f, l, n, o, c, p, q, r, g, s, t, u, d int32
	var v, w, x, h, y, z, A, e, B, C, i, D int32
	var E, F, G int64
	b = 25639280
	j = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[63])) = j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+57)))
	if k != 0 {
		goto b
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+89)))
	if r != 0 {
		goto d
	}
e:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+137)))
	if x != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	D = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (D - i) >> 4
	return 0
b:
	f = *(*int32)(unsafe.Add(a, _consts[63]))
	l = *(*int32)(unsafe.Add(a, _consts[64]))
	if f == l {
		goto h
	}
	c = f
i:
	E = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	q = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = q + 16
	goto c
h:
	Fn11225(m, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[63]))
		c = o
		goto i
	}
a:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, _consts[63]))
	s = *(*int32)(unsafe.Add(a, _consts[64]))
	if g == s {
		goto j
	}
	d = g
k:
	F = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = w + 16
	goto e
j:
	Fn11225(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	d = u
	goto k
f:
	h = *(*int32)(unsafe.Add(a, _consts[63]))
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	if h == y {
		goto l
	}
	e = h
m:
	G = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	C = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = C + 16
	goto g
l:
	Fn11225(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[63]))
	e = A
	goto m
}
func Fn11772(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, d, o, p, e, f, q, c, r, s, g, t, h, u int32
	var b, i, v, j, w, x int32
	_ = o
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto f
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	switch n - 1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c != 0 {
		goto i
	}
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h != 0 {
		goto k
	}
l:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b != 0 {
		goto m
	}
n:
	x = m.G0
	m.G0 = x + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto a
	}
	m.T0[e].(func(*base.Module, int32))(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto d
	}
	o = Fn27952(m, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	return
i:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if r&64 != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto j
k:
	Fn9443(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	goto l
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = v - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	if i&128 != 0 {
		goto o
	}
	Fn9443(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto n
o:
	Fn28045(m, b)
	a = m.M
	goto c
}
func Fn11816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, k, l, y, d, e, n, z, A, o, f, p, g, q, B int32
	var C, r, h, D, E, F, s, G, t, i, H, I, J, K, u, v int32
	var w, c, L, N, O, j int32
	x = m.G0
	b = x - 4112
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 47 {
		goto b
	}
	if k == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, _consts[28]))
	if b == 0 {
		goto h
	}
	B = Fn28022(m, g)
	a = m.M
	if 4096 < uint32(B+1) {
		goto i
	}
	C = Fn28016(m, b, g)
	a = m.M
	r = C
j:
	h = r
c:
	if h == 0 {
		goto b
	}
	D = Fn9499(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = D
	F = Fn28022(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = F
	i = l0
d:
	H = Fn11814(m, b+4104, i, 2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	j = O
e:
	m.G0 = b + 4112
	return j
b:
	s = Fn9462(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = t
	i = l0
	goto d
g:
	l = Fn9462(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = d
	e = *(*int32)(unsafe.Add(a, _consts[28]))
	if b == d {
		goto m
	}
	z = Fn28022(m, e)
	a = m.M
	if 4096 < uint32(z+1) {
		goto n
	}
	A = Fn28016(m, b, e)
	a = m.M
	o = A
o:
	f = o
f:
	if f != 0 {
		goto p
	}
	p = l0
q:
	i = p
	goto d
a:
	return 0
m:
	n = Fn28018(m, e)
	a = m.M
	if n != 0 {
		o = n
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	f = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, _consts[29])) = 68
	f = 0
	goto f
p:
	p = b
	goto q
h:
	q = Fn28018(m, g)
	a = m.M
	if q != 0 {
		r = q
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	h = 0
	goto c
i:
	*(*int32)(unsafe.Add(a, _consts[29])) = 68
	h = 0
	goto c
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	Fn9443(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = 0
	goto e
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	v = 4095
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if uint32(v) <= uint32(w) {
		goto r
	}
	c = w
s:
	if c != 0 {
		goto t
	}
u:
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(L)
	Fn9443(m, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	j = l1
	goto e
r:
	c = v
	goto s
t:
	base.MemoryCopy(m, l1, u, c)
	goto u
}
func Fn11893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, q, r, s, g, c, t, h, u, b, d, i, j, v, w int32
	var x, k, l, n, e, f, y int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if q != 1 {
		goto d
	}
	r = 25494000
	s = *(*int32)(unsafe.Add(a, _consts[126]))
	if s != 0 {
		goto e
	}
	g = 0
f:
	if g == 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	c = 0
i:
	if l1 != 0 {
		goto j
	}
	h = 0
k:
	u = m.G0
	b = u - 16
	m.G0 = b
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if c == d {
		goto l
	}
	j = -1
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	w = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, h, b+12, b+8, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto m
	}
	if w == -1 {
		e = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	if n != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[129])) = l
	*(*int32)(unsafe.Add(a, _consts[128])) = k
q:
	e = 0
a:
	m.G0 = b + 16
	f = e
b:
	y = m.G0
	m.G0 = y + 32
	return f
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = -1
	goto b
e:
	g = r
	goto f
g:
	f = 0
	goto b
h:
	c = l1 + 16
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = t
	goto k
l:
	i = *(*int32)(unsafe.Add(a, _consts[128]))
	if i != 0 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, _consts[128])) = 0
	goto q
r:
	Fn28045(m, i)
	a = m.M
	goto s
m:
	return 0
n:
	Fn28045(m, k)
	a = m.M
	e = j
	goto a
o:
	Fn28045(m, n)
	a = m.M
	goto p
}
func Fn11962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, d, e, b, f, p, g, q, r, h, i, s, t, j int32
	var k, u, l, v, w int32
	_, _ = q, u
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	if o != 0 {
		goto b
	}
c:
	if l1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < 0 {
		goto a
	}
	k = j
e:
	u = Fn12030(m, k)
	a = m.M
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	v = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	m.T0[v].(func(*base.Module))(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
a:
	m.G0 = c + 16
	return
b:
	base.MemoryFill(m, l0+8268, int32(0), int32(516))
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131]))) = e
	Fn28045(m, d)
	a = m.M
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = f
	Fn28045(m, b)
	a = m.M
	goto i
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g < 0 {
		goto a
	}
	q = Fn12029(m, g, 2)
	a = m.M
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = 8
	i = 0
	s = Fn12024(m, r, c+h, h, i)
	a = m.M
	if i < s {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = t
	goto e
f:
	return
}
func Fn12025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, h, i, j, s, d, b, t, u, k, v, l, n, o, w, p int32
	var e, f, x, c, y, q, z, g int32
	if l0 < 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	if r <= l0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[135]))
	if h == 0 {
		goto g
	}
	i = h + l0*20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 <= j {
		d = j
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if s != 1 {
		d = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 8
	d = -1
b:
	b = d
a:
	if b < 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, _consts[136]))
	if t <= b {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[137]))
	k = u + b*12
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if v != 1 {
		goto c
	}
	l = 2147483647
	if uint32(l) <= uint32(l2) {
		goto i
	}
	n = l2
j:
	o = l3 & 1
	if l3&64 == 0 {
		goto k
	}
l:
	p = o | 2
m:
	e = 0
	f = m.Gophper.Sock_send(m, b, l1, n, p, e, e)
	a = m.M
	if e <= f {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 0 - f
	return -1
e:
	b = l0
	goto a
f:
	b = l0
	goto a
g:
	b = l0
	goto a
h:
	return -1
c:
	x = m.G0
	c = x - 16
	m.G0 = c
	if l3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	y = m.Wasi_snapshot_preview1.Sock_send(m, b, c+8, int32(1), int32(0), c+4)
	a = m.M
	q = y & 65535
	if q != 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = z
d:
	m.G0 = c + 16
	return g
i:
	n = l
	goto j
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if w != 1 {
		p = o
		goto m
	}
	goto l
n:
	return f
o:
	*(*int32)(unsafe.Add(a, _consts[29])) = 58
	g = -1
	goto d
p:
	*(*int32)(unsafe.Add(a, _consts[29])) = q
	g = -1
	goto d
}
func Fn12026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, s, i, j, k, t, f, b, u, v, l, w, n, o, x int32
	var g, y, c, h, p, z, q, e int32
	r = m.G0
	d = r - 176
	m.G0 = d
	if l0 < 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	if s <= l0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, _consts[135]))
	if i == 0 {
		goto g
	}
	j = i + l0*20
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= k {
		f = k
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if t != 1 {
		f = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 8
	f = -1
c:
	b = f
a:
	if b < 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, _consts[136]))
	if u <= b {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[137]))
	l = v + b*12
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	n = 2147483647
	if uint32(n) <= uint32(l2) {
		goto i
	}
	o = l2
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	g = m.Gophper.Sock_recv(m, b, l1, o, x<<1&2, d+16, int32(159), d+12)
	a = m.M
	if 0 <= g {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 0 - g
	e = -1
b:
	m.G0 = d + 176
	return e
e:
	b = l0
	goto a
f:
	b = l0
	goto a
g:
	b = l0
	goto a
h:
	e = -1
	goto b
d:
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	h = Fn27782(m, b, c+8, 1, c+4)
	a = m.M
	if h != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = z
m:
	m.G0 = c + 16
	e = q
	goto b
i:
	o = n
	goto j
k:
	e = g
	goto b
l:
	if h == 76 {
		goto n
	}
	p = h
o:
	*(*int32)(unsafe.Add(a, _consts[29])) = p
	q = -1
	goto m
n:
	p = 8
	goto o
}
func Fn12169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, d, l, g, e, n, o, p, h, q, f, r int32
	var c int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == k {
		goto c
	}
	d = Fn12170(m, l1, 25494748, 25494760, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		f = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == 0 {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+75)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, d, b+20, g, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h == 1 {
		goto e
	}
f:
	f = base.B2i32(h == 1)
b:
	m.G0 = b + 80
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 486
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9138076
	*(*int32)(unsafe.Add(a, uint32(b))) = 8626402
	Fn12167(m, 8577262, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f = 1
	goto b
a:
	return 0
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	goto f
}
func Fn12178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, c, d, s, e, f int32
	var t, u, v, g, w, x, y, z int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l5 == 0 {
		goto f
	}
	if l0 == b {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Fn28015(m, l, n)
	a = m.M
	if o != 0 {
		goto c
	}
b:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+53)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l3 != q {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+52)) = uint8(r)
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if c == 0 {
		goto g
	}
	if c == l2 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = u + 1
d:
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+54)) = uint8(v)
a:
	z = m.G0
	m.G0 = z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, g, l1, l2, l3, l4, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j == k {
		goto b
	}
	goto c
g:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = l2
	if l4 != d {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if s == 1 {
		goto d
	}
	goto a
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 2 {
		goto j
	}
	f = e
k:
	if f != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if t == 1 {
		goto d
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = l4
	f = l4
	goto k
i:
	return
}
func Fn12253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, l, n, o, b, c, d, p, B, q, r, e, i, j, k int32
	var s, t, u, v, w, x, y, z, A, f int32
	g = -1
	if l1 == 0 {
		f = g
		goto a
	}
	if l2 == 0 {
		f = g
		goto a
	}
	if l4 == 0 {
		f = g
		goto a
	}
	if l3 == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l <= 0 {
		j = l3
		k = l1
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		goto f
	}
	o = l3 + l
	b = l3
	c = l1
g:
	d = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if d < 0 {
		goto h
	}
	q = b
	r = d
i:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	e = q + 1
	if uint32(e) < uint32(o) {
		goto j
	}
	j = e
	k = c + 1
b:
	s = k - l1
	y = j
	z = s
	A = s
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = z
	*(*int32)(unsafe.Add(a, uint32(l4))) = y - l3
	f = A
a:
	return f
e:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	return h
c:
	y = v
	z = w - l1
	A = x
	goto k
d:
	v = t
	w = u
	x = -3
	goto c
f:
	t = l3
	u = l1
	goto d
h:
	p = -2
	if d&p != -62 {
		v = b
		w = c
		x = p
		goto c
	}
	if o-b < 2 {
		j = b
		k = c
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = b + 1
	r = B&63 | d<<6
	goto i
j:
	i = c + 1
	if uint32(n+l1) <= uint32(i) {
		t = e
		u = i
		goto d
	}
	b = e
	c = i
	goto g
}
func Fn12287(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, d, b, o, e, p, q, r, f, s, t, g, u, v int32
	var h, w, x, i, y, j, z, A, k, B, C, D, E int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
g:
	E = m.G0
	m.G0 = E + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k != 0 {
		goto j
	}
c:
	C = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto k
	}
	j = c
l:
	z = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[z].(func(*base.Module, int32))(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto i
k:
	b = c
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto b
	}
	if l1 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m.T0[l1].(func(*base.Module, int32, int32))(m, e, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f != 0 {
		goto n
	}
o:
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g != 0 {
		goto p
	}
q:
	h = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if h == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[w].(func(*base.Module, int32))(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	i = b + 20
	if uint32(i) < uint32(c+d*20) {
		b = i
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = y
	goto l
a:
	return
n:
	s = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[s].(func(*base.Module, int32))(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
p:
	u = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[u].(func(*base.Module, int32))(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto q
j:
	Fn12220(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, q, c, d, b, r, s, e, l, n, o, h, t, u, i, v int32
	var w, x, f, p, j, y, g int32
	k = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 == k {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if d < b {
		goto d
	}
	if b <= 0 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if s&8 != 0 {
		goto f
	}
	e = 256
g:
	if uint32(e) <= uint32(b) {
		goto h
	}
	l = 1
	n = int32(uint32(b+l) >> (uint(l) % 32))
	if e-n < b {
		goto i
	}
	o = n + b
j:
	h = o
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	u = *(*int32)(unsafe.Add(a, _consts[138]))
	i = m.T0[u].(func(*base.Module, int32, int32) int32)(m, t, h<<2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = x
	p = i
m:
	*(*int32)(unsafe.Add(a, uint32(p+f<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = l1
	g = f
b:
	m.G0 = c + 16
	return g
c:
	g = k
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	j = 0
	Fn12393(m, l0, 1, 114, 3, j, j, j, d, 9316514, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = -1
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	f = d
	p = r
	goto m
e:
	h = 10
	goto k
f:
	e = 2048
	goto g
i:
	o = e
	goto j
a:
	return 0
l:
	Fn12391(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = -1
	goto b
}
func Fn12322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, k, f, c, l, n, o, p, g, q, d, r, s, t int32
	var h, u, v, w, x, y, z, i int32
	_ = n
	e = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	if k&524288 != 0 {
		goto c
	}
	f = 10000000
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = Fn12323(m, l0, b+12, l1, c, c, b+8, l, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto e
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(p+g))) = uint8(t)
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	switch h {
	case 0:
		goto g
	default:
	case 2:
		goto b
	}
	Fn12396(m, l0, h, 8751466)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
i:
	m.G0 = b + 32
	return i
c:
	f = 1000000000
	goto d
a:
	return 0
b:
	Fn12391(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
e:
	q = *(*int32)(unsafe.Add(a, _consts[139]))
	d = m.T0[q].(func(*base.Module, int32) int32)(m, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d != 0 {
		s = 0
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(s)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = u
	goto i
}
func Fn12365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, l, i, c, n, o, j, p, q, r, e, s, k, t, f, u int32
	var g, v, h, d, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if b <= l {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if k != 0 {
		g = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	f = m.T0[t].(func(*base.Module, int32) int32)(m, b<<4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	if f == 0 {
		goto b
	}
	g = f
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	*(*int32)(unsafe.Add(a, uint32(v+h<<2))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = h + 1
	d = g + h<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = l1
	return
b:
	Fn12391(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
d:
	if b <= 0 {
		goto e
	}
	if 107374182 < uint32(b) {
		goto b
	}
	i = 1
	c = int32(uint32(b+i)>>(uint(i)%32)) + b
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	o = *(*int32)(unsafe.Add(a, _consts[138]))
	j = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, c<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	r = *(*int32)(unsafe.Add(a, _consts[138]))
	e = m.T0[r].(func(*base.Module, int32, int32) int32)(m, q, c<<4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	g = e
	goto c
e:
	c = 10
	goto f
a:
	return
}
func Fn12501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, t, f, h, i, j, g, u, v, w, x, y, z, A int32
	var c, k, l, n, B, o, p, q, C, e, D, E, F, G, H, I int32
	var d int64
	if l1 != 0 {
		goto f
	}
g:
	return 0
f:
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, 60)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t == 38 {
		goto i
	}
	z = Fn12689(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = z
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c != 0 {
		goto j
	}
	Fn12477(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
h:
	goto g
a:
	return 0
i:
	f = l1 + 1
	if f == 0 {
		goto k
	}
	h = Fn28022(m, f)
	a = m.M
	i = 0
	if i < h {
		goto l
	}
	j = i
m:
	g = j
n:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if u == 59 {
		goto o
	}
	x = Fn12688(m, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto c
k:
	g = 0
	goto n
l:
	j = h
	goto m
o:
	v = Fn12688(m, f, g-1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
	goto c
j:
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if l == 0 {
		goto d
	}
	n = Fn12297(m, l, c)
	a = m.M
	if n != 0 {
		e = n
		goto e
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if B == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if p == 0 {
		goto b
	}
	q = Fn12297(m, p, c)
	a = m.M
	if q != 0 {
		e = q
		goto e
	}
b:
	C = Fn12234(m, c)
	a = m.M
	e = C
e:
	if e != 0 {
		goto p
	}
q:
	E = *(*int32)(unsafe.Add(a, _consts[140]))
	if E == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, _consts[141]))
	if F == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[G].(func(*base.Module, int32))(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	D = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	goto q
r:
	return b
s:
	return b
}
func Fn12517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, n, k, o, l, c, p, q, r, s, t, u, v, f, g int32
	var w, x, y, b, h, i, z, A, B, C, d int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	if l0 == l1 {
		d = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 18 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n == 0 {
		d = e
		goto a
	}
	if l1 != 0 {
		goto f
	}
g:
	Fn12516(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
e:
	d = l0
a:
	return d
h:
	l = 2
	if base.B2i32(k == l)^base.B2i32(j == l) != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != 0 {
		goto i
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g != 0 {
		goto k
	}
l:
	if f != 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	x = Fn12505(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if x < 0 {
		d = 0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = h
	if h != 0 {
		goto o
	}
p:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i
	if i != 0 {
		goto q
	}
r:
	if b == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z == 2 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l0 == B {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if C != l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k != 18 {
		goto h
	}
	goto g
d:
	return 0
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 2 {
		goto v
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l1 == s {
		goto w
	}
x:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u != l1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
	goto j
v:
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if q != l1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = r
	goto c
w:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	goto x
k:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = f
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = l1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = l1
	goto r
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if A != l0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	goto u
}
func Fn12568(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, j, V, v, e, k, W, l, w, x, y, z, A, B, c int32
	var n, X, o, C, D, E, F, Y, G, H, f, p, Z, q, I, J int32
	var K, L, N, O, d, r, aa, s, P, Q, R, ab, S, ac, ad, ae int32
	var g, h, T, af, ag, ah, ai, aj, t, u, i int32
	U = m.G0
	b = U - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if V != 47 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 1
	v = b + 12
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	W = Fn12569(m, l0, e)
	a = m.M
	if W != 0 {
		goto a
	}
	l = k - 33
	if 31 < uint32(l) {
		goto b
	}
	if int32(1)<<(uint(l)%32)&-1778380823 != 0 {
		goto a
	}
	if l != 4 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((w-48)&255) < 10 {
		goto j
	}
	switch w&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto j
	default:
	}
b:
	E = 1
r:
	if E != 0 {
		goto k
	}
s:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if Y != 47 {
		goto k
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + G
	H = b + 12
	f = *(*int32)(unsafe.Add(a, uint32(H)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Z = Fn12569(m, l0, f)
	a = m.M
	if Z != 0 {
		goto c
	}
	q = p - 33
	if 31 < uint32(q) {
		goto d
	}
	if int32(1)<<(uint(q)%32)&-1778380823 != 0 {
		goto c
	}
	if q != 4 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if uint32((I-48)&255) < 10 {
		goto l
	}
	switch I&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto l
	default:
	}
d:
	R = 0
t:
	if R == 0 {
		goto s
	}
	i = G
i:
	m.G0 = b + 16
	return i
q:
	i = 1
	goto i
k:
	if l0 == 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S != 0 {
		goto v
	}
	g = j
w:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != h {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	u = h
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	i = 0
	goto i
a:
	y = 0
	if k == y {
		goto b
	}
	z = e
	A = k
y:
	if A == 37 {
		goto z
	}
	B = 1
A:
	c = z + B
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	X = Fn12569(m, l0, c)
	a = m.M
	if X != 0 {
		goto e
	}
	o = n - 33
	if 31 < uint32(o) {
		goto f
	}
	if int32(1)<<(uint(o)%32)&-1778380823 != 0 {
		goto e
	}
	if o != 4 {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((C-48)&255) < 10 {
		goto n
	}
	switch C&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto n
	default:
	}
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	E = 0
	goto r
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((x-48)&255) < 10 {
		goto a
	}
	switch x&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto a
	default:
		goto b
	}
z:
	B = 3
	goto A
e:
	if y != n {
		z = c
		A = n
		goto y
	}
	goto f
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((D-48)&255) < 10 {
		goto e
	}
	switch D&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto e
	default:
		goto f
	}
c:
	K = 0
	if p == K {
		goto d
	}
	L = f
	N = p
B:
	if N == 37 {
		goto C
	}
	O = 1
D:
	d = L + O
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aa = Fn12569(m, l0, d)
	a = m.M
	if aa != 0 {
		goto g
	}
	s = r - 33
	if 31 < uint32(s) {
		goto h
	}
	if int32(1)<<(uint(s)%32)&-1778380823 != 0 {
		goto g
	}
	if s != 4 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32((P-48)&255) < 10 {
		goto o
	}
	switch P&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto o
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	R = 0
	goto t
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if uint32((J-48)&255) < 10 {
		goto c
	}
	switch J&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto c
	default:
		goto d
	}
C:
	O = 3
	goto D
g:
	if K != r {
		L = d
		N = r
		goto B
	}
	goto h
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if uint32((Q-48)&255) < 10 {
		goto g
	}
	switch Q&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto g
	default:
		goto h
	}
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = ab
	goto m
v:
	ac = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[ac].(func(*base.Module, int32))(m, S)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = ae
		goto w
	}
p:
	return 0
x:
	T = h - g
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if af&2 != 0 {
		goto E
	}
	ai = Fn12571(m, g, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto p
	}
	t = ai
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	if t != 0 {
		u = h
		goto m
	}
	i = -1
	goto i
E:
	ag = Fn12688(m, g, T)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto p
	}
	t = ag
	goto F
}
func Fn12751(m *base.Module, l0 int32) {
	a := m.M
	var l, g, c, n, o, p, q, r, s, b, d, t, u, e, v, f int32
	var w, h, i, j, k, x, y, z, A, B int32
	_ = q
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	if l&8 != 0 {
		goto e
	}
	g = 10000000
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if n&64 != 0 {
		b = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if 1 < o-p {
		b = c
		goto c
	}
	q = Fn12398(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = s
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch t - 45 {
	case 0:
		goto g
	default:
	case 17:
		e = 1
		goto d
	}
h:
	f = Fn12749(m, l0, 23285564, 1, 0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	h = f
	i = f
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+80))
	if k == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.T0[k].(func(*base.Module, int32, int32))(m, y, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[A].(func(*base.Module, int32))(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	return
e:
	g = 1000000000
	goto f
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e + d
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + e
	h = 9357320
	i = 0
	goto j
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if u != 62 {
		goto h
	}
	e = 2
	goto d
}
func Fn12847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, i, p, j, q, r, f, e, g, s, k, t, b, l, u int32
	var v, n, w, x, y, z, A, h, B, C, c int32
	o = m.G0
	d = o - 160
	m.G0 = d
	i = -1
	if l0 == 0 {
		c = i
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
		c = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		c = j
		goto a
	}
	if l2 == 0 {
		goto d
	}
	f = Fn28022(m, l2)
	a = m.M
	e = Fn28022(m, l1)
	a = m.M
	g = f + e
	if g < 149 {
		b = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	k = m.T0[s].(func(*base.Module, int32) int32)(m, g+2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if k != 0 {
		b = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	c = -1
a:
	m.G0 = d + 160
	return c
d:
	q = Fn12844(m, l0, l1, l3, 0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = q
		goto a
	}
b:
	return 0
c:
	if e != 0 {
		goto e
	}
f:
	l = e + b
	u = 124
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(u)
	if f != 0 {
		goto g
	}
h:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g+1))) = uint8(v)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if w != 0 {
		goto i
	}
	z = Fn12844(m, l0, b, l3, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	h = z
j:
	if b == d {
		c = h
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = h
	goto a
e:
	base.MemoryCopy(m, b, l1, e)
	goto f
g:
	base.MemoryCopy(m, l+1, l2, f)
	goto h
i:
	x = Fn12845(m, l0, n, b, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = x
	goto j
}
func Fn12947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, c, j, r, b, s, k, t, l, u, v int32
	var w, x, n, y, o, p, z, q, A, B, C, D, E int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if e == d {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(f <= 0) {
		g = f - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
		h = *(*int32)(unsafe.Add(a, uint32(e+g<<2)))
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		return h
	}
b:
	i = 16
	if l1 <= i {
		goto c
	}
	c = l1
d:
	j = c << 2
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	b = m.T0[r].(func(*base.Module, int32) int32)(m, j+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	x = *(*int32)(unsafe.Add(a, _consts[139]))
	n = m.T0[x].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if n != 0 {
		goto f
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == o {
		goto g
	}
	q = o
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, p, q, B, 19, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
c:
	c = i
	goto d
a:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto i
	}
	l = d
j:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = u + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, k, l, v, 19, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = t
	goto j
f:
	return b
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = z
	goto h
}
func Fn12965(m *base.Module, l0 int32) int32 {
	a := m.M
	var ao, ap, x, n, aq, d, ar, as, y, o, at, au, av, z, p, A int32
	var B, C, q, D, E, i, aw, F, G, ax, H, I, g, ay, J, b int32
	var az, aA, K, r, aB, aC, aD, L, s, N, O, P, t, Q, R, j int32
	var aE, S, T, aF, U, V, e, aG, W, X, c, aH, aI, Y, u, aJ int32
	var aK, aL, Z, v, aa, ab, ac, w, ad, ae, k, aM, af, ag, aN, ah int32
	var ai, f, aO, aj, l, aP, ak, al, aQ, am, an, h, aR int32
	ao = m.G0
	m.G0 = ao - 32
	ap = m.G0
	if ap < 0 {
		goto u
	}
	if l0 == 0 {
		h = -1
		goto a
	}
	x = 1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	if n&x != 0 {
		h = x
		goto a
	}
	if n&2 != 0 {
		h = 0
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch aq + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto v
	case 1, 4:
		ak = n
		goto m
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto e
	default:
		h = -1
	case 18:
		goto w
	case 19, 20, 21:
		goto x
	}
a:
	aR = m.G0
	m.G0 = aR + 32
	return h
u:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(an)
	h = am
	goto a
e:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	am = 0
	an = aQ | 2
	goto n
m:
	al = 1
	am = al
	an = ak | al
	goto n
i:
	switch l {
	case 0:
		goto e
	case 1:
		goto y
	default:
		h = l
		goto a
	}
x:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == 0 {
		h = 1
		goto a
	}
	c = X
z:
	aH = m.G0
	m.G0 = aH - 32
	aI = m.G0
	if aI < 0 {
		goto A
	}
	if c == 0 {
		f = -1
		goto b
	}
	Y = 1
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	if u&Y != 0 {
		f = Y
		goto b
	}
	if u&2 != 0 {
		f = 0
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch aJ + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto B
	case 1, 4:
		af = u
		goto o
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto f
	default:
		f = -1
	case 18:
		goto C
	case 19, 20, 21:
		goto D
	}
b:
	aO = m.G0
	m.G0 = aO + 32
	if f != 1 {
		l = f
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aj != 0 {
		c = aj
		goto z
	}
	h = 1
	goto a
w:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 0 {
		goto e
	}
	b = J
E:
	az = m.G0
	m.G0 = az - 32
	aA = m.G0
	if aA < 0 {
		goto F
	}
	if b == 0 {
		e = -1
		goto c
	}
	K = 1
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	if r&K != 0 {
		e = K
		goto c
	}
	if r&2 != 0 {
		e = 0
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aB + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto G
	case 1, 4:
		S = r
		goto p
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto g
	default:
		e = -1
	case 18:
		goto H
	case 19, 20, 21:
		goto I
	}
c:
	aG = m.G0
	m.G0 = aG + 32
	if e != 0 {
		l = e
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if W != 0 {
		b = W
		goto E
	}
	goto e
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ar = m.G0
	m.G0 = ar - 32
	as = m.G0
	if as < 0 {
		goto J
	}
	if d == 0 {
		g = -1
		goto d
	}
	y = 1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	if o&y != 0 {
		g = y
		goto d
	}
	if o&2 != 0 {
		g = 0
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	switch at + 1 {
	case 0, 11, 12, 13, 14, 17:
		goto K
	case 1, 4:
		F = o
		goto q
	case 2, 3, 5, 6, 7, 8, 9, 10:
		goto h
	default:
		g = -1
	case 18:
		goto L
	case 19, 20, 21:
		goto M
	}
d:
	ay = m.G0
	m.G0 = ay + 32
	l = g
	goto i
J:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(d)+50)) = uint16(I)
	g = H
	goto d
h:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	H = 0
	I = ax | 2
	goto r
q:
	G = 1
	H = G
	I = F | G
	goto r
j:
	switch i {
	case 0:
		goto h
	case 1:
		goto N
	default:
		g = i
		goto d
	}
M:
	C = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if C == 0 {
		g = 1
		goto d
	}
	q = C
O:
	D = Fn12965(m, q)
	a = m.M
	if D != 1 {
		i = D
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if E != 0 {
		q = E
		goto O
	}
	g = 1
	goto d
L:
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z == 0 {
		goto h
	}
	p = z
P:
	A = Fn12965(m, p)
	a = m.M
	if A != 0 {
		i = A
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if B != 0 {
		p = B
		goto P
	}
	goto h
K:
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = Fn12965(m, au)
	a = m.M
	i = av
	goto j
N:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+50)))
	F = aw
	goto q
F:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(V)
	e = U
	goto c
g:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	U = 0
	V = aF | 2
	goto s
p:
	T = 1
	U = T
	V = S | T
	goto s
k:
	switch j {
	case 0:
		goto g
	case 1:
		goto Q
	default:
		e = j
		goto c
	}
I:
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if P == 0 {
		e = 1
		goto c
	}
	t = P
R:
	Q = Fn12965(m, t)
	a = m.M
	if Q != 1 {
		j = Q
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(t)+32))
	if R != 0 {
		t = R
		goto R
	}
	e = 1
	goto c
H:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	s = L
S:
	N = Fn12965(m, s)
	a = m.M
	if N != 0 {
		j = N
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if O != 0 {
		s = O
		goto S
	}
	goto g
G:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aD = Fn12965(m, aC)
	a = m.M
	j = aD
	goto k
Q:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+50)))
	S = aE
	goto p
A:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*uint16)(unsafe.Add(a, uint32(c)+50)) = uint16(ai)
	f = ah
	goto b
f:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	ah = 0
	ai = aN | 2
	goto t
o:
	ag = 1
	ah = ag
	ai = af | ag
	goto t
l:
	switch k {
	case 0:
		goto f
	case 1:
		goto T
	default:
		f = k
		goto b
	}
D:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ac == 0 {
		f = 1
		goto b
	}
	w = ac
U:
	ad = Fn12965(m, w)
	a = m.M
	if ad != 1 {
		k = ad
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if ae != 0 {
		w = ae
		goto U
	}
	f = 1
	goto b
C:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Z == 0 {
		goto f
	}
	v = Z
V:
	aa = Fn12965(m, v)
	a = m.M
	if aa != 0 {
		k = aa
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if ab != 0 {
		v = ab
		goto V
	}
	goto f
B:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aL = Fn12965(m, aK)
	a = m.M
	k = aL
	goto l
T:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+50)))
	af = aM
	goto o
y:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	ak = aP
	goto m
}
func Fn13116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, d int32
	c = 0
	if l0 == c {
		d = c
		goto b
	}
	if l1 == 0 {
		d = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[139]))
	b = m.T0[e].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = Fn13035(m, n+48, 10, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		goto e
	}
	if 7 < uint32(l2) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = Fn13035(m, x+20, 10, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if 0 <= y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, B, C, D, 16, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	d = b
b:
	return d
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, h, i, j, 16, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, r, s, t, 16, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
}
func Fn13258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, T, j, U, D, V, E, q, F, W, k, c, X, G, H, d int32
	var u, I, v, J, Y, w, K, Z, L, g, h, i, N, x, r, O int32
	var e, l, y, aa, z, P, A, b, s, ab, ac, n, ad, t, ae, af int32
	var ag, B, C, Q, ah, R, o, ai, aj, S, ak, p int32
	f = 0
	if l2 == f {
		p = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch T - 1 {
	case 0, 8:
		goto l
	default:
		p = f
	}
b:
	return p
l:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		p = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if U <= 0 {
		p = f
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if D != 0 {
		goto m
	}
	E = f
n:
	q = 0
	F = f
o:
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = *(*int32)(unsafe.Add(a, uint32(W+q)))
	c = 0
	if k == c {
		b = c
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if X != 9 {
		goto p
	}
	G = Fn12533(m, k)
	a = m.M
	if G != 0 {
		d = G
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if H == 0 {
		b = c
		goto a
	}
	d = H
h:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 18 < uint32(u) {
		b = c
		goto a
	}
	I = int32(1) << (uint(u) % 32)
	if I&408 == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if w == 0 {
		b = c
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K == 0 {
		b = c
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	s = Z<<8 | K
d:
	if s == E {
		goto r
	}
	if l3 == 0 {
		goto e
	}
	return 1
m:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	E = V<<8 | D
	goto n
s:
	p = 0
	goto b
i:
	goto s
e:
	S = F + 1
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if S < ak {
		q = q + 4
		F = S
		goto o
	}
	goto i
a:
	s = b
	goto d
p:
	d = k
	goto h
t:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 0 {
		b = c
		goto a
	}
	g = L
	h = c
	i = 2
j:
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 1 < uint32(N-3) {
		e = h
		l = i
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if x == 0 {
		e = h
		l = i
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if r == 0 {
		e = h
		l = i
		goto f
	}
	if i == 1 {
		goto u
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if O != 0 {
		goto v
	}
	e = r
	l = 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == 0 {
		goto k
	}
	switch N - 5 {
	case 0, 9:
		goto k
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aa != 17 {
		g = y
		h = e
		i = l
		goto j
	}
k:
	if g == d {
		b = e
		goto a
	}
	z = g
w:
	P = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if P != 0 {
		g = P
		h = e
		i = l
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if A == 0 {
		b = e
		goto a
	}
	if A != d {
		z = A
		goto w
	}
	b = e
	goto a
q:
	if I&6 != 0 {
		goto t
	}
	if u != 18 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if v == 0 {
		b = c
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J == 0 {
		b = c
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	s = Y<<8 | J
	goto d
v:
	b = O<<8 | r
	goto a
u:
	s = r<<8 + h
	goto d
r:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+q)))
	n = Fn12523(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto g
	}
	if n == 0 {
		goto x
	}
	if l2 == n {
		goto y
	}
	if l2 == 0 {
		goto z
	}
	if n == 0 {
		goto A
	}
	B = l2
	C = n
B:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if Q != ah {
		goto C
	}
	R = 1
	if Q != 0 {
		B = B + R
		C = C + R
		goto B
	}
	o = 1
c:
	ai = *(*int32)(unsafe.Add(a, _consts[73]))
	m.T0[ai].(func(*base.Module, int32))(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	if o != 0 {
		goto D
	}
	if l3 == 0 {
		goto e
	}
	return 1
g:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)+132))
	af = *(*int32)(unsafe.Add(a, uint32(t)+128))
	Fn12269(m, ae, 0, af, 12, t+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto g
	}
	return 0
y:
	o = 1
	goto c
z:
	o = 0
	goto c
A:
	o = 0
	goto c
C:
	o = 0
	goto c
D:
	if l3 != 0 {
		goto e
	}
	return 1
}
func Fn13387(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, p, q, i, e, r, j, s, t, k, f, u, v, b, w int32
	var x, g, y, l, z, n, A, B, C, D, E, F, G, H, I, d int32
	var h, J int32
	c = 0
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < c {
		goto e
	}
	if l0 == 0 {
		d = c
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		d = c
		goto b
	}
	i = l0 + 2708
	e = Fn15905(m, 8, 8990385, 24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = e
	j = Fn13415(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	if j != 0 {
		f = 1
		goto c
	}
	Fn15908(m, e, 8990385, 32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = k
	f = k
c:
	if f == 0 {
		d = c
		goto b
	}
	u = Fn13431(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		d = c
		goto b
	}
	b = Fn15906(m, 384, 8989043, 79)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	g = Fn13415(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = g
	l = Fn13415(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l
	if l != 0 {
		goto g
	}
	n = 0
h:
	if n == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+940)) = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = *(*int32)(unsafe.Add(a, uint32(F)+32))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = base.B2i32(H != 0)
b:
	h = d
d:
	J = m.G0
	m.G0 = J + 32
	return h
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	Fn13432(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	goto d
g:
	n = g
	goto h
i:
	Fn13416(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+276))
	Fn13416(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, b, 8989043, 90)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn13432(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = 0
	goto d
}
func Fn13393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, l, n, o, p, q, r, s, t, u, v, w, b int32
	var x, y, f, g, d, h, i, e, j, k int64
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		b = c
		goto a
	}
	switch l1 - 73 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	switch l1 - 120 {
	case 0:
		goto e
	case 1:
		b = 256
		goto a
	default:
	}
	if l1 != 17 {
		goto f
	}
	if l2 < 208 {
		b = 0
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(w)+284)) = l2
	return l2
a:
	return b
e:
	if l2 < 256 {
		b = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(t)+280)) = l2
	return 1
d:
	r = Fn13394(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	return r
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	x = *(*int64)(unsafe.Add(a, uint32(n)+360))
	if x == 0 {
		b = c
		goto a
	}
	y = Fn16118(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	f = *(*int64)(unsafe.Add(a, uint32(p)+360))
	g = f - y
	if uint64(g) <= uint64(f) {
		goto g
	}
	d = 0
h:
	h = d + 999
	if uint64(h) < uint64(d) {
		goto i
	}
	i = h
j:
	if uint64(d) < 15000001 {
		goto k
	}
	e = i
l:
	j = 1000000000
	k = base.I64_div_u_s(e, j)
	*(*int64)(unsafe.Add(a, uint32(l3))) = k
	q = base.I32_div_u_s(base.I32_wrap_i64(e-k*j), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = base.I64_extend_i32_u(q)
	return 1
b:
	return 0
g:
	d = g
	goto h
i:
	i = -1
	goto j
k:
	e = 999
	goto l
f:
	u = Fn13434(m, l0, l1, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = u
	goto a
}
func Fn13647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, h, n, x, i, j, o, p, c, e, q int32
	var r, s, y, z, g, A, B, t, u, f int32
	k = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	if l0 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 80
	f = -1
b:
	m.G0 = b + 16
	return f
f:
	d = 0
	l = b + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if h == d {
		i = d
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if n == 0 {
		i = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = n
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	i = 1
c:
	if i == 0 {
		f = d
		goto b
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == j {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p <= 0 {
		goto a
	}
	c = o
	e = p
g:
	q = 0
	if e == q {
		f = q
		goto b
	}
	if uint32(e) < 6 {
		goto a
	}
	if e&-2 == 6 {
		goto a
	}
	r = 8
	s = e - r
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	g = y | z<<(uint(r)%32)
	if uint32(s) < uint32(g) {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	t = 8
	u = c + t
	if B|A<<(uint(t)%32) != l1 {
		c = u + g
		e = s - g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	f = 1
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto f
	}
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 80
	f = -1
	goto b
}
func Fn13917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, k, l, n, b, o, p, f, q, r, s, t, g, u, h, v int32
	var w, x, y, z, i, A, j, B, C, D, E, c, F, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2092))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if k == 0 {
		b = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2424))
	if l != 0 {
		b = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2292))
	b = n
b:
	if b == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 0 {
		goto e
	}
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if v != 0 {
		d = h
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	x = *(*int32)(unsafe.Add(a, uint32(w)+736))
	if x != 0 {
		goto f
	}
	j = Fn15919(m, b, 8976935, 1704)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*int32)(unsafe.Add(a, uint32(C)+736)) = j
	if j != 0 {
		d = h
		goto c
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1706, 8824952)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = c
c:
	return d
d:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1692, 8824952)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 786691, f, f)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1696, 8824952)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
	Fn13998(m, l0, 50, 110, g, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1701, 8824952)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 786691, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
}
func Fn13918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, b, j, k, f, l, g, n, o, p, h, q, r, s, c int32
	var t, u, v, i, w int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto c
	}
d:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1721, 8509393)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 110, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	g = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if n != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2152))
	Fn15908(m, r, 8976935, 1732)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = Fn15905(m, b, 8976935, 1733)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2152)) = c
	if c == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = b
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, c, g, b)
b:
	return 1
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d-1 == b {
		goto e
	}
	goto d
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1727, 8509393)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 0
	Fn13998(m, l0, 50, 271, h, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+2148)) = 0
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8976935, 1736, 8509393)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 80, 786691, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
}
func Fn14010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, g, h, i, j, k, l, b, n, o, p, q, r, s, t int32
	var u, v, c, f, w, x int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch e - 13 {
	case 0:
		goto e
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36:
		goto a
	case 5:
		goto f
	case 37:
		goto d
	case 38:
		goto g
	default:
	}
	if e == 1 {
		goto h
	}
a:
	c = 2
c:
	return c
h:
	f = 1
	w = Fn14056(m, l0, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	return w
d:
	u = Fn14056(m, l0, 0, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	return u
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	switch t {
	case 0, 7:
		c = 2
		goto c
	default:
		goto d
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)+116))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+40)))
	if r&8 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+952))
	if s == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto a
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(g)+116))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	if i&8 != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if l != 1 {
		goto a
	}
	b = 0
	n = Fn13767(m, l0, 65536, 1, b, b, b, b, b, b, b, b, b, b, b, b, b, b, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n != 0 {
		goto a
	}
	c = d
	goto c
i:
	j = Fn13423(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto a
	}
	c = d
	goto c
b:
	return 0
}
func Fn14110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, j, k, l, b, n, o, p, g, q, h, e, r, s, t int32
	var f, u, v, w, x, y, z, A, B, C, D, c int32
	_, _, _ = s, z, B
	i = m.G0
	d = i - 80
	m.G0 = d
	if l1 != 0 {
		goto c
	}
d:
	k = Fn14309(m, l0, 9082591, 4)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	m.G0 = d + 80
	return c
e:
	b = Fn16143(m, d, 80, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 80 <= b {
		goto f
	}
	if 0 < b {
		goto g
	}
	f = Fn14309(m, l0, 9156009, 9)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f <= 0 {
		c = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = Fn14293(m, l0, v, w, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x + f
	goto b
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j != 0 {
		goto e
	}
	goto d
a:
	return 0
h:
	z = Fn16143(m, e, h, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn14309(m, l0, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, e, 8978111, 214)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = b
	goto b
f:
	if b == 2147483647 {
		goto i
	}
	h = b + 1
	e = Fn15905(m, h, 8978111, 202)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e != 0 {
		goto h
	}
	c = -1
	goto b
i:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8978111, 199, 9030666)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 13, 231, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = -1
	goto b
g:
	s = Fn14309(m, l0, d, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = b
	goto b
}
func Fn14267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, e, k, l int64
	var q, b, d, n, f, r, o, s, t, g, u, p, v, w, h, x int32
	var y, z, i, A, c int32
	j = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == d {
		goto e
	}
	o = n
f:
	if l2 != 0 {
		goto g
	}
	l = j
h:
	*(*int64)(unsafe.Add(a, uint32(o))) = l
	c = 1
b:
	m.G0 = b + 32
	return c
e:
	f = Fn15906(m, 8, 8989783, 31)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f == 0 {
		c = d
		goto b
	}
	o = f
	goto f
a:
	return 0
g:
	s = Fn14106(m, b+16, b+12, b+28, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	p = u & 2
	if p != 0 {
		goto d
	}
	if g == 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8989783, 95, 8734151)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 13, 226, h, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = h
	goto b
i:
	c = d
	goto b
d:
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if p == 0 {
		goto c
	}
	if g != 0 {
		goto c
	}
	if 0 <= e {
		goto c
	}
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8989783, 100, 8734151)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 13, 223, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = i
	goto b
c:
	if g != 0 {
		goto j
	}
	k = e
k:
	l = k
	goto h
j:
	k = 0 - e
	goto k
}
func Fn14385(m *base.Module, l0 int32) {
	a := m.M
	var k, t, l, d, u, b, n, c, e, f, o, p, v, w, g, h int32
	var i, q, x, y, j, z, A, r, s int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = t - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(u+l<<2)))
	if uint32(d) <= uint32(b) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = d - b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - c
	e = 1
	f = (n - e) & 15
	if c&e == 0 {
		g = c
		h = f
		goto b
	}
	o = 1
	p = c - o
	if f != 0 {
		g = p
		h = f - o
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	g = p
	h = 15
b:
	if d == b+e {
		goto a
	}
	i = h
	q = g
f:
	if i == 0 {
		goto g
	}
	j = i - 1
h:
	if j != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	r = 15
j:
	s = q - 2
	if s != 0 {
		i = r
		q = s
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = k - 1
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+320))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	j = 15
	goto h
i:
	r = j - 1
	goto j
}
func Fn14410(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, d, o, e, c, p, q, r, f, g, s, t, u, h int32
	var v, i, j, w, x, y, z, A, k int32
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn15906(m, 20, 8988612, 246)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l&8 | 1
	if l0 == b {
		k = b
		goto d
	}
	d = 4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if o&d != 0 {
		goto e
	}
	e = d
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p < c {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < f {
		goto i
	}
	h = f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	return b
d:
	return k
b:
	k = 0
	goto d
a:
	return 0
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i&2 != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&8 != 0 {
		goto l
	}
	Fn15908(m, j, 8988612, 209)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&1 == 0 {
		goto b
	}
	Fn15908(m, b, 8988612, 231)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	e = 8
	goto f
g:
	q = Fn14409(m, b, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto k
	}
	goto h
i:
	g = c << 2
	if g != 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = u
	goto j
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, s, t, g)
	goto n
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15915(m, j, w<<2, 8988612, 205)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, j, k, l, n, d, o, b, p, e, q, r, f, s int32
	var g, t, u, v, w, x, y, z, A, B, C, D int32
	if l2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto e
	}
	b = Fn15906(m, 112, 8988868, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	return 0
d:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8988868, 36, 8419171)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 16, 108, c, c)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return 0
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8988868, 40, 8419171)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 16, 786689, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l0
	if l1 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if r&2 == 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		return b
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14406(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14406(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn15908(m, B, 8988868, 72)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15908(m, b, 8988868, 73)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	e = Fn15919(m, l1, 8988868, 50)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	if e == 0 {
		goto b
	}
	goto i
j:
	f = Fn14407(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f == 0 {
		goto b
	}
	g = Fn14407(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn14911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, s, t, u, v, w, i, x, d, j, c, y, z, A, B, C int32
	var k, D, e, E, F, G, l, n, H, I, J, K, L, o, p, q int32
	var r, f, g, h, N, O, P int32
	b = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn14472(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn14406(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	if l4 != 0 {
		d = l4
		j = b
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	i = Fn14379(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		d = i
		j = i
		goto c
	}
	return 0
a:
	return 0
c:
	c = Fn14471(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
	q = b
	r = b
e:
	f = q
	g = r
	h = 0
b:
	Fn14406(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14383(m, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14472(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return h
d:
	z = Fn14473(m, c, l1, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
	e = Fn14407(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	F = Fn14441(m, e, 23346280, c, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	l = 0
	n = Fn14926(m, l0, l1, l2, l3, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n != 0 {
		f = l
		g = b
		h = n
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn14472(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn14406(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	o = l
	p = b
i:
	q = o
	r = p
	goto e
f:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8976894, 166, 8775558)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 16, 524291, k, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	o = b
	p = c
	goto i
g:
	f = 0
	g = c
	h = b
	goto b
h:
	f = e
	g = c
	h = b
	goto b
}
func Fn15077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, f, n, o, p, g, q, r, h, d, e, s, i, t, u int32
	var v, j, w, x, c int32
	var k, y, z int64
	l = m.G0
	b = l - 80
	m.G0 = b
	f = -1
	if l2 < 0 {
		c = f
		goto b
	}
	if l0 != 0 {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8982509, 37, 8724300)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 147, g, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = b + 80
	return c
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h == 920 {
		goto c
	}
	if h != 28 {
		c = f
		goto b
	}
c:
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8695902
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	y = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = z
	i = Fn15721(m, l0, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	switch i + 2 {
	case 0:
		goto g
	default:
		c = i
		goto b
	case 3:
		goto h
	}
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if n&8 != 0 {
		goto f
	}
	goto e
a:
	return 0
h:
	Fn15908(m, l1, 8982509, 315)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 1
	goto b
g:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8982509, 313, 8695873)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 147, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = -2
	goto b
}
func Fn15685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, q, r, b, d, f, s, h, t, i, u, j, v, w, k, x int32
	var y, g, z, l, n, o, A, B, e int32
	var p, C, D int64
	c = 0
	if l0 == c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q != 0 {
		goto e
	}
	if l2 < 0 {
		e = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if o == 0 {
		e = c
		goto a
	}
	A = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 9, l2, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A <= 0 {
		e = c
		goto a
	}
	e = 1
a:
	return e
d:
	return 0
e:
	r = m.G0
	b = r - 80
	m.G0 = b
	d = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8407724
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(f))) = p
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = D
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = t + i
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if j == 0 {
		k = i
		goto f
	}
	v = m.T0[j].(func(*base.Module, int32, int32) int32)(m, u, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = v
f:
	l = k
g:
	m.G0 = b + 80
	return l
c:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	Fn15027(m, 8988551, 2368, 8531069)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	g = 0
	Fn15028(m, 6, 163, g, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		l = g
		goto g
	}
b:
	return 0
}
func Fn15859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, b, l, t, n, d, e, f, g, o, h, p, u, i, q int32
	var v, r, w, x, j int32
	var c int64
	k = 0
	s = m.G0
	b = s - 80
	m.G0 = b
	if l0 == k {
		goto d
	}
	n = l0
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+72))) = c
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	d = b + 16
	*(*int64)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = 64
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if uint32(e) <= uint32(l2) {
		goto f
	}
	f = l2
g:
	if l1 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	g = l1
	o = f
	h = d
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if p == 0 {
		goto a
	}
	u = p & 223
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(u)
	i = 1
	q = o - i
	if q != 0 {
		g = g + i
		o = q
		h = h + i
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	v = *(*int32)(unsafe.Add(a, uint32(n)+4))
	r = Fn15850(m, v, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if r == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	j = x
c:
	m.G0 = b + 80
	return j
d:
	l = Fn15854(m, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if l == 0 {
		j = k
		goto c
	}
	n = l
	goto e
b:
	return 0
f:
	f = e
	goto g
i:
	j = 0
	goto c
}
func Fn16052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, q, e, f, r, s, c, t, u, v, g, w, x, y, z, A int32
	var h, B, C, D, i, E, j, F, G, H, k, I, l, J, K, L int32
	var n, N, o, O, P, Q, p, b int32
	if l0 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
e:
	e = 1
	f = Fn16053(m, l0, e, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f <= 0 {
		goto f
	}
	if f != 1 {
		b = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn15829(m, s, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if base.B2i32(y == 1) == 0 {
		b = 0
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if z&2 != 0 {
		b = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = Fn15829(m, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
	i = 1
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = Fn15829(m, E, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	k = 1
k:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = Fn15829(m, I, 11)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		goto l
	}
	n = 1
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = Fn15829(m, N, 15)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if o != 0 {
		goto n
	}
	p = 1
o:
	b = base.B2i32(i+k+n+p == 4)
b:
	return b
c:
	return 0
d:
	d = 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if q&d == 0 {
		b = d
		goto b
	}
	goto e
a:
	return 0
f:
	return 0
g:
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8986368, 335, 8806453)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 15, 786691, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
h:
	C = Fn16308(m, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = C
	goto i
j:
	G = Fn16308(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = G
	goto k
l:
	K = Fn16308(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	n = K
	goto m
n:
	P = Fn16308(m, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = P
	goto o
}
func Fn16128(m *base.Module, l0 int32) {
	a := m.M
	var l, n, i, j, o, p, c, q, r, s, t, u, v, b, w, g int32
	var x, k, d, h, e, y, z, A, f, B, C, D, E, F, G, H int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto f
	}
	if l0 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[142]))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if base.B2i32(0 <= i)&base.B2i32(i != j) != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = m.G0
	c = p - 16
	m.G0 = c
	q = Fn16111(m, 25701632, 10215)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[143]))
	if s == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[144]))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if base.B2i32(u == 1) == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = j & -32769
	v = *(*int32)(unsafe.Add(a, _consts[145]))
	b = Fn15804(m, v, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
b:
	m.G0 = c + 16
d:
	H = m.G0
	m.G0 = H + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	if g == 0 {
		goto e
	}
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	k = x
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if k <= d {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	e = 0
	if h == e {
		f = e
		goto c
	}
	if d < 0 {
		f = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y <= d {
		f = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+d<<2)))
	f = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, B, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	Fn15908(m, b, 8978908, 272)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	k = -1
	goto i
}
func Fn16149(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, T, d, h, D, i, j, k, E, F, U, G, V, W, X int32
	var l, H, n, o, I, Y, Z, p, q, J, r, e, s, t, K, L int32
	var u, N, v, w, x, O, y, f, z, A, P, Q, B, R, C, aa int32
	var b, ab, S int32
	g = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch T {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
		S = g
	}
h:
	return S
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = b&1073741823 | ab<<30
	goto h
g:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = aa
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = 0
	if w == x {
		C = x
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O == 0 {
		C = x
		goto b
	}
	y = 0
	f = O
	z = w + 1
	A = 256
i:
	P = (int32(uint32(f)>>2) ^ f) & 15
	Q = A | base.I32_extend8_s(f)
	B = int32(int64(y<<(uint(P)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(y))>>(uint(base.I64_extend_i32_u(32-P))%64))))) ^ Q*Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if R != 0 {
		y = B
		f = R
		z = z + 1
		A = A + 256
		goto i
	}
	C = int32(uint32(B)>>16) ^ B
b:
	b = C
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = 0
	if p == q {
		v = q
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J == 0 {
		v = q
		goto c
	}
	r = 0
	e = J
	s = p + 1
	t = 256
j:
	K = (int32(uint32(e)>>2) ^ e) & 15
	L = t | base.I32_extend8_s(e)
	u = int32(int64(r<<(uint(K)%32))|int64(base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(r))>>(uint(base.I64_extend_i32_u(32-K))%64))))) ^ L*L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if N != 0 {
		r = u
		e = N
		s = s + 1
		t = t + 256
		goto j
	}
	v = int32(uint32(u)>>16) ^ u
c:
	b = v
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = d << 20
	if d <= 0 {
		b = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d != 1 {
		goto k
	}
	o = g
	I = h
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+D))))
	Z = base.I32_rem_u_s(o*3, int32(24))
	b = int32(int64(Y<<(uint(Z)%32)) ^ int64(I))
	goto a
k:
	i = 3
	j = g
	k = 0
	E = h
m:
	F = j + D
	U = int32(*(*uint8)(unsafe.Add(a, uint32(F+1))))
	G = 24
	V = base.I32_rem_u_s(i, G)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	X = base.I32_rem_u_s(k, G)
	l = int32(int64(U<<(uint(V)%32)) ^ int64(int32(int64(W<<(uint(X)%32))^int64(E))))
	H = 6
	n = j + 2
	if d&2147483646 != n {
		i = i + H
		j = n
		k = k + H
		E = l
		goto m
	}
	if d&1 == 0 {
		b = l
		goto a
	}
	o = n
	I = l
	goto l
}
func Fn16304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, i, p, j, w, x, q, y, r, b, z, A, B, C, k, d int32
	var f, D, E, F, c, s, G, l, e, n, g, H, I, J, h, K int32
	var L, N, t, u, O, v int32
	o = 0
	if l0 == o {
		goto b
	}
	i = o
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto b
	}
	j = p + i<<4
	w = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = y
g:
	b = Fn16512(m, r)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
i:
	if b != 0 {
		goto j
	}
k:
	if b == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn16095(m, A, 10322, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	k = C
n:
	if 0 < k {
		goto o
	}
p:
	if b != 0 {
		goto q
	}
r:
	Fn16527(m, b, 10323)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	v = i + 1
	if v != 4 {
		i = v
		goto e
	}
b:
	return
f:
	r = 0
	goto g
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10320
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10321
	goto k
l:
	return
m:
	k = -1
	goto n
o:
	d = 0
s:
	f = 0
	if b == f {
		c = f
		goto c
	}
	if d < 0 {
		c = f
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D <= d {
		c = f
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E+d<<2)))
	c = F
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s == 0 {
		goto t
	}
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	l = G
u:
	if 0 < l {
		goto v
	}
w:
	u = d + 1
	if u != k {
		d = u
		goto s
	}
	goto p
t:
	l = -1
	goto u
v:
	e = 0
x:
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = 0
	if n == g {
		h = g
		goto d
	}
	if e < 0 {
		h = g
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	if H <= e {
		h = g
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I+e<<2)))
	h = J
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, K, L, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	t = e + 1
	if l != t {
		e = t
		goto x
	}
	goto w
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10321
	goto r
}
func Fn16375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, l, e, f, b, n, o, p, q, r, c, g, i, j, s int32
	var t, u, v, w, k, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h-d) < uint32(l1) {
		goto d
	}
e:
	return 1
b:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8982718, 204, 8423592)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 36, 786691, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(e-d) < uint32(l1) {
		goto b
	}
	f = h
f:
	if uint32(f) < uint32(int32(uint32(e)>>1)) {
		goto g
	}
	b = e
h:
	if uint32(b-d) < uint32(l1) {
		f = b
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto i
	}
	q = Fn15906(m, b, 8982718, 215)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = q
j:
	if c == 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s != 0 {
		goto n
	}
	Fn15910(m, g, j, 8982718, 222)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto e
g:
	b = f << 1
	goto h
i:
	o = Fn15906(m, b, 8982718, 213)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = o
		goto j
	}
a:
	return 0
k:
	return 0
l:
	base.MemoryCopy(m, c, g, i)
	goto m
n:
	Fn15915(m, g, j, 8982718, 220)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16444(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, d, n, o, p, e, q, r, f, s, g, t, u int32
	var v, w, h, x, y, z, A, i, B, C, c, D int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	b = Fn15906(m, 116, 8988908, 74)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	c = 0
b:
	D = m.G0
	m.G0 = D + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	d = Fn16108(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 1
	f = Fn16092(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	g = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t & -1025
	u = Fn15876(m, 9, b, b+76)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if h == 0 {
		goto h
	}
	x = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8988908, 106, 8642985)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 4, 786693, i, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	Fn16445(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
g:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8988908, 81, 8642985)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 4, 524303, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15908(m, b, 8988908, 82)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = 0
	goto b
h:
	c = b
	goto b
i:
	c = b
	goto b
}
func Fn16646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, p, q, r, b, s, t, i, u, v, g, c, w, x, y int32
	var j, z, d, e, A, B, C, h, k, D, E, F, l, G, f, H int32
	var I, J int32
	_ = E
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n == 64 {
		goto d
	}
	q = Fn16863(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
e:
	if b == 0 {
		goto f
	}
	if b == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	g = v
h:
	c = Fn16512(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
j:
	if c != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8981350, 485, 9051159)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 34, 524303, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H == 64 {
		goto l
	}
	Fn16527(m, b, 9610)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return f
d:
	o = Fn16604(m, l0, l1+1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto e
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8987310, 56, 8823538)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 34, 150, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
m:
	d = 0
n:
	e = 0
	if b == e {
		h = e
		goto c
	}
	if d < 0 {
		h = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A <= d {
		h = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+d<<2)))
	h = C
c:
	k = Fn16816(m, e, l0, h, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	E = Fn16524(m, c, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = d + 1
	if g != l {
		d = l
		goto n
	}
	f = c
	goto b
g:
	g = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 10655
	goto j
k:
	if 0 < g {
		goto m
	}
	f = c
	goto b
o:
	Fn16527(m, c, 301)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	goto b
l:
	Fn16605(m, l0, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return f
}
func Fn16674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, p, C, D, d, E, q, e, g, F, G, H, f, r, I int32
	var J, h, i, j, s, t, u, k, v, l, w, K, x, b, L, N int32
	var y, O, z, n, P, A, Q, R, S, T, U, o int32
	B = m.G0
	c = B - 16
	m.G0 = c
	p = 8
	C = l1<<(uint(p)%32) | int32(uint32(l1&65280)>>(uint(p)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(C)
	if l2 != 0 {
		goto f
	}
	d = 2
g:
	if l0 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = E
i:
	if 0 < q {
		goto j
	}
k:
	b = Fn14198(m, 23556152)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N == 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == 0 {
		goto n
	}
	A = z
o:
	Q = Fn14148(m, A, c+13, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto b
	}
	S = Fn16524(m, l0, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		o = b
		goto d
	}
b:
	Fn14193(m, b, 23556152)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	o = 0
d:
	m.G0 = c + 16
	return o
f:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(D)
	d = 3
	goto g
h:
	q = -1
	goto i
j:
	e = 0
p:
	g = 0
	if l0 == g {
		f = g
		goto c
	}
	if e < 0 {
		f = g
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= e {
		f = g
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+e<<2)))
	f = H
c:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == I {
		goto q
	}
r:
	w = e + 1
	if l0 == 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = K
t:
	if w < x {
		e = w
		goto p
	}
	goto k
q:
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	h = 0
	if d == h {
		l = h
		goto e
	}
	i = J
	j = c + 13
	s = d
u:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t == u {
		goto v
	}
	l = t - u
e:
	if l == 0 {
		o = f
		goto d
	}
	goto r
v:
	k = 1
	v = s - k
	if v != 0 {
		i = i + k
		j = j + k
		s = v
		goto u
	}
	l = h
	goto e
s:
	x = -1
	goto t
a:
	return 0
l:
	y = Fn14198(m, 23556072)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if y == 0 {
		goto b
	}
	goto m
n:
	n = Fn14153(m, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n == 0 {
		goto b
	}
	A = n
	goto o
}
func Fn16702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, d, C, D, c int32
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o != 0 {
		goto f
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	x = Fn14335(m, l2, 9298408, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = Fn14586(m, l2, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	d = 1
	C = Fn14309(m, l2, 9356698, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		c = d
		goto c
	}
b:
	c = 0
c:
	m.G0 = b + 48
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	g = Fn14335(m, l2, 9298030, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g <= 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn16593(m, l2, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	l = Fn14309(m, l2, 9356698, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l <= 0 {
		goto b
	}
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	p = Fn14335(m, l2, 9297877, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = Fn14166(m, l2, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto b
	}
	u = Fn14309(m, l2, 9356698, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto b
	}
	goto g
h:
	c = 1
	goto c
}
func Fn16814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, A, e, b, B, d, f, C, D, E, c, h, i, j, k, l int32
	var n, o, F, G, H, p, q, r, s, t, u, v, I, J, K, w int32
	var x, L, N, O, y, P, Q, z, R, S int32
	_ = N
	g = 0
	if l2 == g {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = A
h:
	b = Fn16512(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
j:
	if b != 0 {
		goto k
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8981350, 388, 8473262)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 34, 524303, z, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
b:
	Fn16527(m, b, 301)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
g:
	e = -1
	goto h
a:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 10655
	goto j
k:
	if 0 < e {
		goto l
	}
m:
	return b
l:
	d = g
n:
	f = 0
	if l2 == f {
		c = f
		goto c
	}
	if d < 0 {
		c = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C <= d {
		c = f
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+d<<2)))
	c = E
c:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = 8713791
	j = Fn28022(m, i)
	a = m.M
	k = Fn28025(m, h, i, j)
	a = m.M
	if k != 0 {
		goto o
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h+j))))
	n = base.B2i32(l != 46) & base.B2i32(l != 0)
p:
	if n != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto d
	}
	F = Fn28015(m, o, 8400694)
	a = m.M
	if F != 0 {
		goto d
	}
	G = Fn16815(m, l1, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto b
	}
f:
	y = d + 1
	if e != y {
		d = y
		goto n
	}
	goto m
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = 8713791
	r = Fn28022(m, q)
	a = m.M
	s = Fn28025(m, p, q, r)
	a = m.M
	if s != 0 {
		goto q
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(p+r))))
	u = base.B2i32(t != 46) & base.B2i32(t != 0)
r:
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		goto e
	}
	I = Fn28015(m, v, 8776050)
	a = m.M
	if I != 0 {
		goto e
	}
	J = Fn16815(m, l1, b, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto b
	}
	goto f
o:
	n = k
	goto p
e:
	w = 0
	x = Fn16816(m, w, l1, c, w)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	N = Fn16524(m, b, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
q:
	u = s
	goto r
}
func Fn16824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, l, n, o, p, c, q, r, s, e, t, g, u, v, w int32
	var x, y, z, h, i, A, B, f, C, j, D, E, F, b int32
	k = m.G0
	d = k - 16
	m.G0 = d
	l = Fn28015(m, l2, 8818017)
	a = m.M
	if l == 0 {
		goto d
	}
	p = Fn28015(m, l2, 8741141)
	a = m.M
	if p != 0 {
		goto e
	}
	if l1 != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8987445, 103, 8893408)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 34, 125, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = f
b:
	m.G0 = d + 16
	return b
d:
	n = Fn14153(m, 4)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto b
	}
a:
	return 0
e:
	c = Fn14153(m, 4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	g = Fn15928(m, l2, d+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if g == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	b = c
	goto b
h:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8987445, 40, 9096169)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 34, 524301, e, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = e
	goto b
i:
	Fn14151(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = 0
	goto b
c:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = Fn16825(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	b = E
	goto b
j:
	j = i + 20
	goto c
k:
	j = h + 44
	goto c
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x&1 != 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i != 0 {
		goto j
	}
	goto g
l:
	y = Fn14153(m, 4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = y
	goto b
}
func Fn17162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, i, q, c, d, j, k, e, f, w, x, y, r, z, A int32
	var B, g, h, l, n, s, t, o, p, C, D, E, u int32
	b = 0
	v = m.G0
	i = v - 16
	m.G0 = i
	if l0 == b {
		goto c
	}
	if l1 == 0 {
		o = b
		p = b
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		o = b
		p = b
		goto d
	}
	c = l1
	d = q
	j = b
	k = b
	e = b
	f = b
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch w - 100 {
	case 0:
		goto h
	default:
		g = j
		h = k
		l = e
		n = f
	case 12:
		goto i
	}
b:
	s = c + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		c = s
		d = t
		j = g
		k = h
		e = l
		f = n
		goto g
	}
	o = g
	p = h
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = Fn17141(m, l0+8, p, o, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = base.B2i32(D != 0)
j:
	m.G0 = i + 16
	return u
c:
	u = 0
	goto j
e:
	g = j
	h = k
	l = e
	n = f
	goto b
f:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8968564, r, 8613106)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	Fn15028(m, 57, 252, 8909657, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
i:
	y = Fn28015(m, 8549721, d+1)
	a = m.M
	if y != 0 {
		goto e
	}
	if f == 0 {
		g = c
		h = k
		l = e
		n = c
		goto b
	}
	r = 92
	goto f
h:
	x = Fn28015(m, 8445725, d+1)
	a = m.M
	if x != 0 {
		goto e
	}
	if e == 0 {
		g = j
		h = c
		l = c
		n = f
		goto b
	}
	r = 81
	goto f
a:
	return 0
}
func Fn17295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, k, l, n, o, p, q, c, r, s, t int32
	var u, v, w, x, d, y, z, A, e, B int32
	if l4 == 0 {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+780)))
	if k&1 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	switch l {
	case 0, 3:
		goto b
	case 1:
		goto f
	default:
	}
g:
	c = l0 + 624
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if r&2 != 0 {
		goto h
	}
	u = Fn17285(m, c, l4, l1, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
i:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8989056, 523, 8607745)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 57, 102, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
d:
	f = Fn17294(m, l0, l1, l2, l0)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn15027(m, 8989056, 505, 8607745)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 57, 106, b, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	return 1
b:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8989056, 518, 8607745)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 102, e, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	p = Fn17282(m, l0+624, l0+32, n, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+776)) = 2
	goto g
h:
	s = Fn17284(m, c, l4, l1, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto i
	}
	goto c
	goto c
}
func Fn17651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, b, h, i, j, k, l, n, o, p, q, e int32
	var c, r, s, t, u int64
	f = Fn17644(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
		b = l0 + 120
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(b))) = 16842784
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
		if d != 0 {
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
		} else {
		}
		base.MemoryFill(m, l0+32, int32(0), int32(88))
		r = *(*int64)(unsafe.Add(a, _consts[148]))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
		s = *(*int64)(unsafe.Add(a, _consts[149]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
		t = *(*int64)(unsafe.Add(a, _consts[150]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		u = *(*int64)(unsafe.Add(a, _consts[151]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = u
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = i ^ 1779033703
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j ^ -1150833019
		k = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k ^ 1013904242
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l ^ -1521486534
		n = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n ^ 1359893119
		o = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o ^ -1694144372
		p = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p ^ 528734635
		q = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = q ^ 1541459225
		e = 1
	} else {
		e = 0
	}
	return e
}
func Fn17718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, x, c, d, i, e, j, k, l, f, n, o, g, p int32
	var h, q, r, s, t, y, u int32
	v = m.G0
	b = v - 16
	m.G0 = b
	w = Fn15934(m, l1, 128, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return 0
	}
	if w == 0 {
		u = 0
	} else {
		c = 0
		for {
			d = 4
			i = l0 + c
			e = *(*int32)(unsafe.Add(a, uint32(i)))
			j = d - e
			k = 8380422
			l = 31
			f = j & (e - k) >> (uint(l) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
			n = -1
			o = f ^ n
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
			g = *(*int32)(unsafe.Add(a, uint32(i+d)))
			p = d - g
			h = p & (g - k) >> (uint(l) % 32)
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
			q = h ^ n
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
			r = 1
			s = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = s + r
			t = 5
			y = j&o | f&(t-e) | (p&q|h&(t-g))<<(uint(d)%32)
			*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(y)
			if uint32(c) < 1016 {
				c = c + 8
				continue
			}
			break
			break
		}
		u = r
	}
	m.G0 = b + 16
	return u
}
func Fn17755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, f, o, p, g, q, h, i, r, s, b, t, j, u, v, w int32
	var k, x, c, y, z, d, A, B, C, D, E, F, l, G, H, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if n != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		j = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = Fn15101(m, r, 9169352, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	if b != 0 {
		j = b
		goto c
	}
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if !(uint32(f) < uint32(l2)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+356)) = f - l2
		goto e
	}
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8975264, 298, 8792722)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 115, g, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return 0
	}
a:
	return 0
b:
	return e
f:
	l = h
g:
	G = Fn15090(m, l, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = base.B2i32(G != 0)
	goto b
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if u == 0 {
		goto h
	}
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	d = Fn17748(m, j, l0+276, 1, base.B2i32(y != c), l0+16, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	if d == 0 {
		e = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	D = Fn15090(m, d, B, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		e = c
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = F
	goto g
h:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8975264, 277, 8474375)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 128, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return 0
}
func Fn17848(m *base.Module, l0 int32) {
	a := m.M
	var EN, b, aa, cS, cu, qt, cT, qu, cU, cV, qv, qw, qx, cW, qy, qz int32
	var qA, ab, cX, cv, qB, cY, qC, EO, cZ, c0, qD, qE, qF, c1, qG, qH int32
	var qI, ac, c2, cw, qJ, c3, qK, c4, c5, qL, qM, qN, c6, qO, qP, qQ int32
	var qR, ad, c7, cx, qS, c8, c9, da, qT, qU, qV, db, qW, qX, qY, qZ int32
	var ae, dc, cy, q0, dd, q1, de, df, q2, q3, dg, q4, q5, q6, q7, af int32
	var dh, cz, q8, di, q9, dj, dk, ra, rb, rc, dl, rd, re, ag, dm, cA int32
	var rf, dn, rg, do, dp, rh, ri, rj, dq, rk, rl, rm, dr, ah, cB, rn int32
	var ds, ro, dt, du, rp, rq, rr, dv, rs, rt, ru, ai, dw, cC, rv, dx int32
	var rw, dy, dz, rx, ry, rz, dA, rA, rB, rC, rD, aj, dB, cD, rE, dC int32
	var rF, dD, dE, rG, rH, dF, rI, rJ, rK, dG, ak, dH, cE, rL, rM, dI int32
	var dJ, rN, rO, rP, dK, rQ, rR, rS, al, dL, cF, rT, dM, rU, dN, dO int32
	var rV, rW, rX, dP, rY, rZ, r0, am, dQ, cG, r1, dR, r2, dS, dT, r3 int32
	var r4, r5, dU, r6, r7, r8, r9, an, dV, cH, sa, dW, sb, dX, dY, sc int32
	var sd, dZ, se, sf, sg, d0, ao, d1, cI, sh, d2, si, d3, sj, sk, sl int32
	var d4, sm, sn, so, ap, d5, cJ, sp, d6, sq, d7, d8, sr, ss, st, d9 int32
	var su, sv, sw, aq, ea, cK, sx, eb, sy, ec, ed, sz, sA, sB, ee, sC int32
	var sD, sE, ar, ef, cL, sF, eg, sG, eh, ei, sH, sI, sJ, ej, sK, sL int32
	var sM, sN, as, ek, cM, sO, el, sP, em, en, sQ, sR, sS, eo, sT, sU int32
	var at, ep, cN, sV, eq, sW, er, es, sX, sY, sZ, et, s0, s1, s2, s3 int32
	var au, eu, cO, s4, ev, s5, ew, ex, s6, s7, s8, ey, s9, ta, tb, av int32
	var ez, cP, eA, tc, eB, eC, td, te, tf, eD, tg, th, ti, cQ, aw, eE int32
	var tj, eF, tk, eG, eH, tl, tm, tn, eI, to, tp, tq, ax, eJ, cR, tr int32
	var eK, ts, eL, eM, tt, tu, tv, eN, tw, tx, ty int32
	var tz, tA, EP, EQ, ER, ES, eO, tB, ET, EU, EV, EW, eP, c, ay, tC int64
	var eQ, tD, EX, EY, EZ, E0, eR, az, tE, tF, eS, E1, E2, E3, E4, eT int64
	var E5, E6, E7, E8, eU, aA, eV, B, aB, tG, eW, aC, tH, eX, E9, Fa int64
	var Fb, Fc, tI, eY, Fd, tJ, eZ, Fe, tK, e0, tL, e1, tM, e2, Ff, Fg int64
	var Fh, tN, e3, Fi, tO, e4, Fj, tP, e5, tQ, e6, tR, e7, Fk, Fl, Fm int64
	var tS, e8, Fn, tT, e9, Fo, tU, fa, tV, fb, tW, fc, Fp, Fq, Fr, tX int64
	var fd, Fs, tY, fe, Ft, tZ, ff, t0, fg, t1, fh, t2, t3, Fu, Fv, Fw int64
	var Fx, fi, t4, Fy, Fz, FA, FB, fj, d, aD, t5, fk, t6, FC, FD, FE int64
	var FF, fl, aE, t7, t8, fm, FG, FH, FI, FJ, fn, FK, FL, FM, FN, fo int64
	var aF, fp, C, aG, t9, fq, aH, ua, fr, FO, FP, FQ, FR, ub, fs, FS int64
	var uc, ft, FT, ud, fu, ue, fv, uf, fw, FU, FV, FW, ug, fx, FX, uh int64
	var fy, FY, ui, fz, uj, fA, uk, fB, FZ, F0, F1, ul, fC, F2, um, fD int64
	var F3, un, fE, uo, fF, up, fG, F4, F5, F6, uq, fH, F7, ur, fI, F8 int64
	var us, fJ, ut, fK, uu, fL, uv, uw, F9, Ga, Gb, Gc, fM, ux, Gd, Ge int64
	var Gf, Gg, fN, e, aI, uy, fO, uz, Gh, Gi, Gj, Gk, fP, aJ, uA, uB int64
	var fQ, Gl, Gm, Gn, Go, fR, Gp, Gq, Gr, Gs, fS, aK, fT, D, aL, uC int64
	var fU, aM, uD, fV, Gt, Gu, Gv, Gw, uE, fW, Gx, uF, fX, Gy, uG, fY int64
	var uH, fZ, uI, f0, Gz, GA, GB, uJ, f1, GC, uK, f2, GD, uL, f3, uM int64
	var f4, uN, f5, GE, GF, GG, uO, f6, GH, uP, f7, GI, uQ, f8, uR, f9 int64
	var uS, ga, GJ, GK, GL, uT, gb, GM, uU, gc, GN, uV, gd, uW, ge, uX int64
	var gf, uY, uZ, GO, GP, GQ, GR, gg, u0, GS, GT, GU, GV, gh, f, aN int64
	var u1, gi, u2, GW, GX, GY, GZ, gj, aO, u3, u4, gk, G1, G2, G3, G4 int64
	var gl, G5, G6, G7, G8, gm, aP, gn, E, aQ, u5, gp, aR, u6, gq, G9 int64
	var Ha, Hb, Hc, u7, gr, Hd, u8, gs, He, u9, gt, va, gu, vb, gv, Hf int64
	var Hg, Hh, vc, gw, Hi, vd, gx, Hj, ve, gy, vf, gz, vg, gA, Hk, Hl int64
	var Hm, vh, gB, Hn, vi, gC, Ho, vj, gD, vk, gE, vl, gF, Hp, Hq, Hr int64
	var vm, gG, Hs, vn, gH, Ht, vo, gI, vp, gJ, vq, gK, vr, vs, Hu, Hv int64
	var Hw, Hx, gL, vt, Hy, Hz, HA, HB, gM, g, aS, vu, gN, vv, HC, HD int64
	var HE, HF, gO, aT, vw, vx, gP, HG, HH, HI, HJ, gQ, HK, HL, HM, HN int64
	var gR, aU, gS, F, aV, vy, gT, aW, vz, gU, HO, HP, HQ, HR, vA, gV int64
	var HS, vB, gW, HT, vC, gX, vD, gY, vE, gZ, HU, HV, HW, vF, g0, HX int64
	var vG, g1, HY, vH, g2, vI, g3, vJ, g4, HZ, H0, H1, vK, g5, H2, vL int64
	var g6, H3, vM, g7, vN, g8, vO, g9, H4, H5, H6, vP, ha, H7, vQ, hb int64
	var H8, vR, hc, vS, hd, vT, he, vU, vV, H9, Ia, Ib, Ic, hf, vW, Id int64
	var Ie, If, Ig, hg, h, aX, vX, hh, vY, Ih, Ii, Ij, Ik, hi, aY, vZ int64
	var v0, hj, Il, Im, In, Io, hk, Ip, Iq, Ir, Is, hl, aZ, hm, G, a0 int64
	var v1, hn, a1, v2, ho, It, Iu, Iv, Iw, v3, hp, Ix, v4, hq, Iy, v5 int64
	var hr, v6, hs, v7, ht, Iz, IA, IB, v8, hu, IC, v9, hv, ID, wa, hw int64
	var wb, hx, wc, hy, IE, IF, IG, wd, hz, IH, we, hA, II, wf, hB, wg int64
	var hC, wh, hD, IJ, IK, IL, wi, hE, IM, wj, hF, IN, wk, hG, wl, hH int64
	var wm, hI, wn, wo, IO, IP, IQ, IR, hJ, wp, IS, IT, IU, IV, hK, i int64
	var a2, wq, hL, wr, IW, IX, IY, IZ, hM, a3, ws, wt, hN, I0, I1, I2 int64
	var I3, hO, I4, I5, I6, I7, hP, a4, hQ, H, a5, wu, hR, a6, wv, hS int64
	var I8, I9, Ja, Jb, ww, hT, Jc, wx, hU, Jd, wy, hV, wz, hW, wA, hX int64
	var Je, Jf, Jg, wB, hY, Jh, wC, hZ, Ji, wD, h0, wE, h1, wF, h2, Jj int64
	var Jk, Jl, wG, h3, Jm, wH, h4, Jn, wI, h5, wJ, h6, wK, h7, Jo, Jp int64
	var Jq, wL, h8, Jr, wM, h9, Js, wN, ia, wO, ib, wP, ic, wQ, wR, Jt int64
	var Ju, Jv, Jw, id, wS, Jx, Jy, Jz, JA, ie, j, a7, wT, ig, wU, JB int64
	var JC, JD, JE, ih, a8, wV, wW, ii, JF, JG, JH, JI, ij, JJ, JK, JL int64
	var JM, ik, a9, il, I, ba, wX, im, bb, wY, in, JN, JO, JP, JQ, wZ int64
	var io, JR, w0, ip, JS, w1, iq, w2, ir, w3, is, JT, JU, JV, w4, it int64
	var JW, w5, iu, JX, w6, iv, w7, iw, w8, ix, JY, JZ, J0, w9, iy, J1 int64
	var xa, iz, J2, xb, iA, xc, iB, xd, iC, J3, J4, J5, xe, iD, J6, xf int64
	var iE, J7, xg, iF, xh, iG, xi, iH, xj, xk, J8, J9, Ka, Kb, iI, xl int64
	var Kc, Kd, Ke, Kf, iJ, k, bc, xm, iK, xn, Kg, Kh, Ki, Kj, iL, bd int64
	var xo, xp, iM, Kk, Kl, Km, Kn, iN, Ko, Kp, Kq, Kr, iO, be, iP, J int64
	var bf, xq, iQ, bg, xr, iR, Ks, Kt, Ku, Kv, xs, iS, Kw, xt, iT, Kx int64
	var xu, iU, xv, iV, xw, iW, Ky, Kz, KA, xx, iX, KB, xy, iY, KC, xz int64
	var iZ, xA, i0, xB, i1, KD, KE, KF, xC, i2, KG, xD, i3, KH, xE, i4 int64
	var xF, i5, xG, i6, KI, KJ, KK, xH, i7, KL, xI, i8, KM, xJ, i9, xK int64
	var ja, xL, jb, xM, xN, KN, KO, KP, KQ, jc, xO, KR, KS, KT, KU, jd int64
	var l, bh, xP, je, xQ, KV, KW, KX, KY, jf, bi, xR, xS, jg, KZ, K0 int64
	var K1, K2, jh, K3, K4, K5, K6, ji, bj, jj, K, bk, xT, jk, bl, xU int64
	var jl, K7, K8, K9, La, xV, jm, Lb, xW, jn, Lc, xX, jo, xY, jp, xZ int64
	var jq, Ld, Le, Lf, x0, jr, Lg, x1, js, Lh, x2, jt, x3, ju, x4, jv int64
	var Li, Lj, Lk, x5, jw, Ll, x6, jx, Lm, x7, jy, x8, jz, x9, jA, Ln int64
	var Lo, Lp, ya, jB, Lq, yb, jC, Lr, yc, jD, yd, jE, ye, jF, yf, yg int64
	var Ls, Lt, Lu, Lv, jG, yh, Lw, Lx, Ly, Lz, jH, n, bm, yi, jI, yj int64
	var LA, LB, LC, LD, jJ, bn, yk, yl, jK, LE, LF, LG, LH, jL, LI, LJ int64
	var LK, LL, jM, bo, jN, L, bp, ym, jO, bq, yn, jP, LM, LN, LO, LP int64
	var yo, jQ, LQ, yp, jR, LR, yq, jS, yr, jT, ys, jU, LS, LT, LU, yt int64
	var jV, LV, yu, jW, LW, yv, jX, yw, jY, yx, jZ, LX, LY, LZ, yy, j0 int64
	var L0, yz, j1, L1, yA, j2, yB, j3, yC, j4, L2, L3, L4, yD, j5, L5 int64
	var yE, j6, L6, yF, j7, yG, j8, yH, j9, yI, yJ, L7, L8, L9, Ma, ka int64
	var yK, Mb, Mc, Md, Me, kb, o, br, yL, kc, yM, Mf, Mg, Mh, Mi, kd int64
	var bs, yN, yO, ke, Mj, Mk, Ml, Mm, kf, Mn, Mo, Mp, Mq, kg, bt, kh int64
	var N, bu, yP, ki, bv, yQ, kj, Mr, Ms, Mt, Mu, yR, kk, Mv, yS, kl int64
	var Mw, yT, km, yU, kn, yV, ko, Mx, My, Mz, yW, kp, MA, yX, kq, MB int64
	var yY, kr, yZ, ks, y0, kt, MC, MD, ME, y1, ku, MF, y2, kv, MG, y3 int64
	var kw, y4, kx, y5, ky, MH, MI, MJ, y6, kz, MK, y7, kA, ML, y8, kB int64
	var y9, kC, za, kD, zb, zc, MM, MN, MO, MP, kE, zd, MQ, MR, MS, MT int64
	var kF, p, bw, ze, kG, zf, MU, MV, MW, MX, kH, bx, zg, zh, kI, MY int64
	var MZ, M0, M1, kJ, M2, M3, M4, M5, kK, by, kL, O, bz, zi, kM, bA int64
	var zj, kN, M6, M7, M8, M9, zk, kO, Na, zl, kP, Nb, zm, kQ, zn, kR int64
	var zo, kS, Nc, Nd, Ne, zp, kT, Nf, zq, kU, Ng, zr, kV, zs, kW, zt int64
	var kX, Nh, Ni, Nj, zu, kY, Nk, zv, kZ, Nl, zw, k0, zx, k1, zy, k2 int64
	var Nm, Nn, No, zz, k3, Np, zA, k4, Nq, zB, k5, zC, k6, zD, k7, zE int64
	var zF, Nr, Ns, Nt, Nu, k8, zG, Nv, Nw, Nx, Ny, k9, q, bB, zH, la int64
	var zI, Nz, NA, NB, NC, lb, bC, zJ, zK, lc, ND, NE, NF, NG, ld, NH int64
	var NI, NJ, NK, le, bD, lf, P, bE, zL, lg, bF, zM, lh, NL, NM, NN int64
	var NO, zN, li, NP, zO, lj, NQ, zP, lk, zQ, ll, zR, lm, NR, NS, NT int64
	var zS, ln, NU, zT, lo, NV, zU, lp, zV, lq, zW, lr, NW, NX, NY, zX int64
	var ls, NZ, zY, lt, N0, zZ, lu, z0, lv, z1, lw, N1, N2, N3, z2, lx int64
	var N4, z3, ly, N5, z4, lz, z5, lA, z6, lB, z7, z8, N6, N7, N8, N9 int64
	var lC, z9, Oa, Ob, Oc, Od, lD, r, bG, Aa, lE, Ab, Oe, Of, Og, Oh int64
	var lF, bH, Ac, Ad, lG, Oi, Oj, Ok, Ol, lH, Om, On, Oo, Op, lI, bI int64
	var lJ, Q, bJ, Ae, lK, bK, Af, lL, Oq, Or, Os, Ot, Ag, lM, Ou, Ah int64
	var lN, Ov, Ai, lO, Aj, lP, Ak, lQ, Ow, Ox, Oy, Al, lR, Oz, Am, lS int64
	var OA, An, lT, Ao, lU, Ap, lV, OB, OC, OD, Aq, lW, OE, Ar, lX, OF int64
	var As, lY, At, lZ, Au, l1, OG, OH, OI, Av, l2, OJ, Aw, l3, OK, Ax int64
	var l4, Ay, l5, Az, l6, AA, AB, OL, OM, ON, OO, l7, AC, OP, OQ, OR int64
	var OS, l8, s, bL, AD, l9, AE, OT, OU, OV, OW, ma, bM, AF, AG, mb int64
	var OX, OY, OZ, O0, mc, O1, O2, O3, O4, md, bN, me, R, bO, AH, mf int64
	var bP, AI, mg, O5, O6, O7, O8, AJ, mh, O9, AK, mi, Pa, AL, mj, AM int64
	var mk, AN, ml, Pb, Pc, Pd, AO, mm, Pe, AP, mn, Pf, AQ, mo, AR, mp int64
	var AS, mq, Pg, Ph, Pi, AT, mr, Pj, AU, ms, Pk, AV, mt, AW, mu, AX int64
	var mv, Pl, Pm, Pn, AY, mw, Po, AZ, mx, Pp, A0, my, A1, mz, A2, mA int64
	var A3, A4, Pq, Pr, Ps, Pt, mB, A5, Pu, Pv, Pw, Px, mC, t, bQ, A6 int64
	var mD, A7, Py, Pz, PA, PB, mE, bR, A8, A9, mF, PC, PD, PE, PF, mG int64
	var PG, PH, PI, PJ, mH, bS, mI, S, bT, Ba, mJ, bU, Bb, mK, PK, PL int64
	var PM, PN, Bc, mL, PO, Bd, mM, PP, Be, mN, Bf, mO, Bg, mP, PQ, PR int64
	var PS, Bh, mQ, PT, Bi, mR, PU, Bj, mS, Bk, mT, Bl, mU, PV, PW, PX int64
	var Bm, mV, PY, Bn, mW, PZ, Bo, mX, Bp, mY, Bq, mZ, P0, P1, P2, Br int64
	var m0, P3, Bs, m1, P4, Bt, m2, Bu, m3, Bv, m4, Bw, Bx, P5, P6, P7 int64
	var P8, m5, By, P9, Qa, Qb, Qc, m6, u, bV, Bz, m7, BA, Qd, Qe, Qf int64
	var Qg, m8, bW, BB, BC, m9, Qh, Qi, Qj, Qk, na, Ql, Qm, Qn, Qo, nb int64
	var bX, nc, T, bY, BD, nd, bZ, BE, ne, Qp, Qq, Qr, Qs, BF, nf, Qt int64
	var BG, ng, Qu, BH, nh, BI, ni, BJ, nj, Qv, Qw, Qx, BK, nk, Qy, BL int64
	var nl, Qz, BM, nm, BN, nn, BO, no, QA, QB, QC, BP, np, QD, BQ, nq int64
	var QE, BR, nr, BS, ns, BT, nt, QF, QG, QH, BU, nu, QI, BV, nv, QJ int64
	var BW, nw, BX, nx, BY, ny, BZ, B0, QK, QL, QM, QN, nz, B1, QO, QP int64
	var QQ, QR, nA, v, b0, B2, nB, B3, QS, QT, QU, QV, nC, b1, B4, B5 int64
	var nD, QW, QX, QY, QZ, nE, Q0, Q1, Q2, Q3, nF, b2, nG, U, b3, B6 int64
	var nH, b4, B7, nI, Q4, Q5, Q6, Q7, B8, nJ, Q8, B9, nK, Q9, Ca, nL int64
	var Cb, nM, Cc, nN, Ra, Rb, Rc, Cd, nO, Rd, Ce, nP, Re, Cf, nQ, Cg int64
	var nR, Ch, nS, Rf, Rg, Rh, Ci, nT, Ri, Cj, nU, Rj, Ck, nV, Cl, nW int64
	var Cm, nX, Rk, Rl, Rm, Cn, nY, Rn, Co, nZ, Ro, Cp, n0, Cq, n1, Cr int64
	var n2, Cs, Ct, Rp, Rq, Rr, Rs, n3, Cu, Rt, Ru, Rv, Rw, n4, w, b5 int64
	var Cv, n5, Cw, Rx, Ry, Rz, RA, n6, b6, Cx, Cy, n7, RB, RC, RD, RE int64
	var n8, RF, RG, RH, RI, n9, b7, oa, V, b8, Cz, ob, b9, CA, oc, RJ int64
	var RK, RL, RM, CB, od, RN, CC, oe, RO, CD, of, CE, og, CF, oh, RP int64
	var RQ, RR, CG, oi, RS, CH, oj, RT, CI, ok, CJ, ol, CK, om, RU, RV int64
	var RW, CL, on, RX, CM, oo, RY, CN, op, CO, oq, CP, or, RZ, R0, R1 int64
	var CQ, os, R2, CR, ot, R3, CS, ou, CT, ov, CU, ow, CV, CW, R4, R5 int64
	var R6, R7, ox, CX, R8, R9, Sa, Sb, oy, x, ca, CY, oz, CZ, Sc, Sd int64
	var Se, Sf, oA, cb, C0, C1, oB, Sg, Sh, Si, Sj, oC, Sk, Sl, Sm, Sn int64
	var oD, cc, oE, W, cd, C2, oF, ce, C3, oG, So, Sp, Sq, Sr, C4, oH int64
	var Ss, C5, oI, St, C6, oJ, C7, oK, C8, oL, Su, Sv, Sw, C9, oM, Sx int64
	var Da, oN, Sy, Db, oO, Dc, oP, Dd, oQ, Sz, SA, SB, De, oR, SC, Df int64
	var oS, SD, Dg, oT, Dh, oU, Di, oV, SE, SF, SG, Dj, oW, SH, Dk, oX int64
	var SI, Dl, oY, Dm, oZ, Dn, o0, Do, Dp, SJ, SK, SL, SM, o1, Dq, SN int64
	var SO, SP, SQ, o2, y, cf, Dr, o3, Ds, SR, SS, ST, SU, o4, cg, Dt int64
	var Du, o5, SV, SW, SX, SY, o6, SZ, S0, S1, S2, o7, ch, o8, X, ci int64
	var Dv, o9, cj, Dw, pa, S3, S4, S5, S6, Dx, pb, S7, Dy, pc, S8, Dz int64
	var pd, DA, pe, DB, pf, S9, Ta, Tb, DC, pg, Tc, DD, ph, Td, DE, pi int64
	var DF, pj, DG, pk, Te, Tf, Tg, DH, pl, Th, DI, pm, Ti, DJ, pn, DK int64
	var po, DL, pp, Tj, Tk, Tl, DM, pq, Tm, DN, pr, Tn, DO, ps, DP, pt int64
	var DQ, pu, DR, DS, To, Tp, Tq, Tr, pv, DT, Ts, Tt, Tu, Tv, pw, z int64
	var ck, DU, px, DV, Tw, Tx, Ty, Tz, py, cl, DW, DX, pz, TA, TB, TC int64
	var TD, pA, TE, TF, TG, TH, pB, cm, pC, Y, cn, DY, pD, co, DZ, pE int64
	var TI, TJ, TK, TL, D0, pF, TM, D1, pG, TN, D2, pH, D3, pI, D4, pJ int64
	var TO, TP, TQ, D5, pK, TR, D6, pL, TS, D7, pM, D8, pN, D9, pO, TT int64
	var TU, TV, Ea, pP, TW, Eb, pQ, TX, Ec, pR, Ed, pS, Ee, pT, TY, TZ int64
	var T0, Ef, pU, T1, Eg, pV, T2, Eh, pW, Ei, pX, Ej, pY, Ek, El, T3 int64
	var T4, T5, T6, pZ, Em, T7, T8, T9, Ua, p0, A, cp, En, p1, Eo, Ub int64
	var Uc, Ud, Ue, p2, cq, Ep, Eq, p3, Uf, Ug, Uh, Ui, p4, Uj, Uk, Ul int64
	var Um, p5, cr, p6, Z, cs, Er, p7, ct, Es, p8, Un, Uo, Up, Uq, Et int64
	var p9, Ur, Eu, qa, Us, Ev, qb, Ew, qc, Ex, qd, Ut, Uu, Uv, Ey, qe int64
	var Uw, Ez, qf, Ux, EA, qg, EB, qh, EC, qi, Uy, Uz, UA, ED, qj, UB int64
	var EE, qk, UC, EF, ql, EG, qm, EH, qn, UD, UE, UF, EI, qo, UG, EJ int64
	var qp, UH, EK, qq, EL, qr, EM, qs int64
	EN = m.G0
	b = EN - 208
	m.G0 = b
	tz = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	tA = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	EP = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	EQ = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	ER = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	ES = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	eO = tA ^ (EP ^ (EQ ^ (ER ^ ES)))
	tB = *(*int64)(unsafe.Add(a, uint32(l0)))
	ET = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	EU = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	EV = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	EW = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	eP = tB ^ (ET ^ (EU ^ (EV ^ EW)))
	c = 32
	aa = 1
	ay = eO ^ (eP<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eP)>>(uint(c)%64))), aa)))
	tC = tz ^ ay
	cS = 7
	eQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tC)>>(uint(c)%64))), cS))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tC), cS))
	tD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	EX = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	EY = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	EZ = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	E0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	eR = tD ^ (EX ^ (EY ^ (EZ ^ E0)))
	az = eR<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eR)>>(uint(c)%64))), aa)) ^ eP
	tE = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	tF = az ^ tE
	cu = 22
	eS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tF)>>(uint(c)%64))), cu))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tF), cu))
	E1 = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	E2 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	E3 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	E4 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	eT = E1 ^ (E2 ^ (E3 ^ E4)) ^ tz
	E5 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	E6 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	E7 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	E8 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	eU = E5 ^ (E6 ^ (E7 ^ E8)) ^ tE
	aA = eT ^ (eU<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eU)>>(uint(c)%64))), aa)))
	eV = aA ^ tB
	B = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eQ ^ eS&(eV^B)
	aB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eO)>>(uint(c)%64))), aa)) | eO<<(uint(c)%64) ^ eU
	tG = tD ^ aB
	qt = 21
	eW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tG), qt))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tG)>>(uint(c)%64))), cu))
	aC = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(eT)>>(uint(c)%64))), aa)) | eT<<(uint(c)%64) ^ eR
	tH = tA ^ aC
	cT = 10
	eX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tH), cT))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tH)>>(uint(c)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eW ^ eQ&(eX^B)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eX&(eW^B) ^ eS
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eX ^ eV&(eQ^B)
	qu = 3
	E9 = *(*int64)(unsafe.Add(a, _consts[152]))
	*(*int64)(unsafe.Add(a, uint32(b))) = E9 ^ eW&(eS^B) ^ eV
	Fa = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Fb = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	Fc = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	tI = Fc ^ az
	eY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tI), cu))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tI)>>(uint(c)%64))), int32(23)))
	Fd = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	tJ = Fd ^ aC
	cU = 14
	eZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tJ)>>(uint(c)%64))), cU))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tJ), cU))
	Fe = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	tK = Fe ^ aB
	cV = 31
	e0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tK), int32(30)))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tK)>>(uint(c)%64))), cV))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eY ^ eZ&(e0^B)
	tL = Fb ^ aA
	e1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tL), aa))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tL)>>(uint(c)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e1 ^ e0&(eY^B)
	tM = Fa ^ ay
	e2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tM)>>(uint(c)%64))), cT))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tM), cT))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eY&(e1^B) ^ e2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e0 ^ e2&(eZ^B)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e1&(e2^B) ^ eZ
	Ff = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Fg = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Fh = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	tN = Fh ^ aA
	qv = 9
	e3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tN)>>(uint(c)%64))), qv))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tN), qv))
	Fi = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	tO = Fi ^ aB
	e4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tO)>>(uint(c)%64))), qu))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tO), qu))
	Fj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	tP = Fj ^ az
	e5 = tP<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tP)>>(uint(c)%64))), aa))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e3 ^ e4&(e5^B)
	tQ = Ff ^ ay
	qw = 4
	e6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tQ)>>(uint(c)%64))), qw))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tQ), qw))
	tR = Fg ^ aC
	qx = 13
	e7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tR), int32(12)))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tR)>>(uint(c)%64))), qx))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e6&(e7^B) ^ e4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e5&(e3^B) ^ e6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e3&(e6^B) ^ e7
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e7&(e4^B) ^ e5
	Fk = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	Fl = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Fm = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	tS = Fm ^ aC
	cW = 28
	e8 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tS)>>(uint(c)%64))), cW))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tS), cW))
	Fn = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	tT = Fn ^ aA
	qy = 18
	e9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tT)>>(uint(c)%64))), qy))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tT), qy))
	Fo = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	tU = Fo ^ ay
	fa = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tU), qx))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tU)>>(uint(c)%64))), cU))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e8 ^ e9&(fa^B)
	tV = Fk ^ az
	qz = 5
	fb = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tV)>>(uint(c)%64))), qz))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tV), qz))
	tW = Fl ^ aB
	fc = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tW), cS))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tW)>>(uint(c)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fb ^ e8&(fc^B)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fa&(e8^B) ^ fc
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fc&(fb^B) ^ e9
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fb&(e9^B) ^ fa
	Fp = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Fq = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Fr = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	tX = Fr ^ ay
	qA = 20
	fd = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tX), int32(19)))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tX)>>(uint(c)%64))), qA))
	Fs = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	tY = Fs ^ az
	fe = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tY)>>(uint(c)%64))), aa))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tY), aa))
	Ft = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	tZ = Ft ^ aA
	ff = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(tZ), qA))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(tZ)>>(uint(c)%64))), qt))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd ^ fe&(ff^B)
	t0 = Fq ^ aC
	fg = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t0), int32(27)))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t0)>>(uint(c)%64))), cW))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fg ^ ff&(fd^B)
	t1 = Fp ^ aB
	fh = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t1)>>(uint(c)%64))), cV))<<(uint(c)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t1), cV))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fd&(fg^B) ^ fh
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fe ^ fg&(fh^B)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fh&(fe^B) ^ ff
	ab = 1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	Fu = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Fv = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Fw = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Fx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fi = t3 ^ (Fu ^ (Fv ^ (Fw ^ Fx)))
	t4 = *(*int64)(unsafe.Add(a, uint32(b)))
	Fy = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Fz = *(*int64)(unsafe.Add(a, uint32(b)+120))
	FA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	FB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	fj = t4 ^ (Fy ^ (Fz ^ (FA ^ FB)))
	d = 32
	aD = fi ^ (fj<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fj)>>(uint(d)%64))), ab)))
	t5 = t2 ^ aD
	cX = 7
	fk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t5)>>(uint(d)%64))), cX))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t5), cX))
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	FC = *(*int64)(unsafe.Add(a, uint32(b)+176))
	FD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	FE = *(*int64)(unsafe.Add(a, uint32(b)+56))
	FF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fl = t6 ^ (FC ^ (FD ^ (FE ^ FF)))
	aE = fl<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fl)>>(uint(d)%64))), ab)) ^ fj
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	t8 = aE ^ t7
	cv = 22
	fm = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t8)>>(uint(d)%64))), cv))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t8), cv))
	FG = *(*int64)(unsafe.Add(a, uint32(b)+152))
	FH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	FI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	FJ = *(*int64)(unsafe.Add(a, uint32(b)+32))
	fn = FG ^ (FH ^ (FI ^ FJ)) ^ t2
	FK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	FL = *(*int64)(unsafe.Add(a, uint32(b)+128))
	FM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	FN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	fo = FK ^ (FL ^ (FM ^ FN)) ^ t7
	aF = fn ^ (fo<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fo)>>(uint(d)%64))), ab)))
	fp = aF ^ t4
	C = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fk ^ fm&(fp^C)
	aG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fi)>>(uint(d)%64))), ab)) | fi<<(uint(d)%64) ^ fo
	t9 = t6 ^ aG
	qB = 21
	fq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(t9), qB))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(t9)>>(uint(d)%64))), cv))
	aH = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fn)>>(uint(d)%64))), ab)) | fn<<(uint(d)%64) ^ fl
	ua = t3 ^ aH
	cY = 10
	fr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ua), cY))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ua)>>(uint(d)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fq ^ fk&(fr^C)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fr&(fq^C) ^ fm
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fr ^ fp&(fk^C)
	qC = 3
	EO = 8
	FO = *(*int64)(unsafe.Add(a, _consts[153]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = FO ^ fq&(fm^C) ^ fp
	FP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	FQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	FR = *(*int64)(unsafe.Add(a, uint32(b)+128))
	ub = FR ^ aE
	fs = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ub), cv))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ub)>>(uint(d)%64))), int32(23)))
	FS = *(*int64)(unsafe.Add(a, uint32(b)+24))
	uc = FS ^ aH
	cZ = 14
	ft = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uc)>>(uint(d)%64))), cZ))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uc), cZ))
	FT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	ud = FT ^ aG
	c0 = 31
	fu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ud), int32(30)))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ud)>>(uint(d)%64))), c0))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = fs ^ ft&(fu^C)
	ue = FQ ^ aF
	fv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ue), ab))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ue)>>(uint(d)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = fv ^ fu&(fs^C)
	uf = FP ^ aD
	fw = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uf)>>(uint(d)%64))), cY))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uf), cY))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fs&(fv^C) ^ fw
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = fu ^ fw&(ft^C)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fv&(fw^C) ^ ft
	FU = *(*int64)(unsafe.Add(a, uint32(b)+152))
	FV = *(*int64)(unsafe.Add(a, uint32(b)+104))
	FW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	ug = FW ^ aF
	qD = 9
	fx = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ug)>>(uint(d)%64))), qD))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ug), qD))
	FX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	uh = FX ^ aG
	fy = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uh)>>(uint(d)%64))), qC))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uh), qC))
	FY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ui = FY ^ aE
	fz = ui<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ui)>>(uint(d)%64))), ab))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = fx ^ fy&(fz^C)
	uj = FU ^ aD
	qE = 4
	fA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uj)>>(uint(d)%64))), qE))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uj), qE))
	uk = FV ^ aH
	qF = 13
	fB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uk), int32(12)))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uk)>>(uint(d)%64))), qF))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = fA&(fB^C) ^ fy
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = fz&(fx^C) ^ fA
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fx&(fA^C) ^ fB
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = fB&(fy^C) ^ fz
	FZ = *(*int64)(unsafe.Add(a, uint32(b)+88))
	F0 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	F1 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ul = F1 ^ aH
	c1 = 28
	fC = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ul)>>(uint(d)%64))), c1))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ul), c1))
	F2 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	um = F2 ^ aF
	qG = 18
	fD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(um)>>(uint(d)%64))), qG))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(um), qG))
	F3 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	un = F3 ^ aD
	fE = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(un), qF))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(un)>>(uint(d)%64))), cZ))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = fC ^ fD&(fE^C)
	uo = FZ ^ aE
	qH = 5
	fF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uo)>>(uint(d)%64))), qH))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uo), qH))
	up = F0 ^ aG
	fG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(up), cX))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(up)>>(uint(d)%64))), EO))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = fF ^ fC&(fG^C)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = fE&(fC^C) ^ fG
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = fG&(fF^C) ^ fD
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = fF&(fD^C) ^ fE
	F4 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	F5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	F6 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	uq = F6 ^ aD
	qI = 20
	fH = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uq), int32(19)))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uq)>>(uint(d)%64))), qI))
	F7 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	ur = F7 ^ aE
	fI = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ur)>>(uint(d)%64))), ab))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ur), ab))
	F8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	us = F8 ^ aF
	fJ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(us), qI))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(us)>>(uint(d)%64))), qB))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = fH ^ fI&(fJ^C)
	ut = F5 ^ aH
	fK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ut), int32(27)))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ut)>>(uint(d)%64))), c1))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = fK ^ fJ&(fH^C)
	uu = F4 ^ aG
	fL = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uu)>>(uint(d)%64))), c0))<<(uint(d)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uu), c0))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = fH&(fK^C) ^ fL
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = fI ^ fK&(fL^C)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = fL&(fI^C) ^ fJ
	uv = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	uw = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	F9 = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Ga = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Gb = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Gc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	fM = uw ^ (F9 ^ (Ga ^ (Gb ^ Gc)))
	ux = *(*int64)(unsafe.Add(a, uint32(l0)))
	Gd = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Ge = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Gf = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Gg = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	fN = ux ^ (Gd ^ (Ge ^ (Gf ^ Gg)))
	e = 32
	ac = 1
	aI = fM ^ (fN<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fN)>>(uint(e)%64))), ac)))
	uy = uv ^ aI
	c2 = 7
	fO = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uy)>>(uint(e)%64))), c2))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uy), c2))
	uz = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	Gh = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Gi = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Gj = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Gk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	fP = uz ^ (Gh ^ (Gi ^ (Gj ^ Gk)))
	aJ = fP<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fP)>>(uint(e)%64))), ac)) ^ fN
	uA = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	uB = aJ ^ uA
	cw = 22
	fQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uB)>>(uint(e)%64))), cw))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uB), cw))
	Gl = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Gm = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Gn = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Go = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	fR = Gl ^ (Gm ^ (Gn ^ Go)) ^ uv
	Gp = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Gq = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	Gr = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Gs = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	fS = Gp ^ (Gq ^ (Gr ^ Gs)) ^ uA
	aK = fR ^ (fS<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fS)>>(uint(e)%64))), ac)))
	fT = aK ^ ux
	D = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fO ^ fQ&(fT^D)
	aL = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fM)>>(uint(e)%64))), ac)) | fM<<(uint(e)%64) ^ fS
	uC = uz ^ aL
	qJ = 21
	fU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uC), qJ))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uC)>>(uint(e)%64))), cw))
	aM = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(fR)>>(uint(e)%64))), ac)) | fR<<(uint(e)%64) ^ fP
	uD = uw ^ aM
	c3 = 10
	fV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uD), c3))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uD)>>(uint(e)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fU ^ fO&(fV^D)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fV&(fU^D) ^ fQ
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fV ^ fT&(fO^D)
	qK = 3
	Gt = *(*int64)(unsafe.Add(a, _consts[154]))
	*(*int64)(unsafe.Add(a, uint32(b))) = Gt ^ fU&(fQ^D) ^ fT
	Gu = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Gv = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	Gw = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	uE = Gw ^ aJ
	fW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uE), cw))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uE)>>(uint(e)%64))), int32(23)))
	Gx = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	uF = Gx ^ aM
	c4 = 14
	fX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uF)>>(uint(e)%64))), c4))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uF), c4))
	Gy = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	uG = Gy ^ aL
	c5 = 31
	fY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uG), int32(30)))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uG)>>(uint(e)%64))), c5))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fW ^ fX&(fY^D)
	uH = Gv ^ aK
	fZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uH), ac))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uH)>>(uint(e)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fZ ^ fY&(fW^D)
	uI = Gu ^ aI
	f0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uI)>>(uint(e)%64))), c3))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uI), c3))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fW&(fZ^D) ^ f0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fY ^ f0&(fX^D)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fZ&(f0^D) ^ fX
	Gz = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	GA = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	GB = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	uJ = GB ^ aK
	qL = 9
	f1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uJ)>>(uint(e)%64))), qL))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uJ), qL))
	GC = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	uK = GC ^ aL
	f2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uK)>>(uint(e)%64))), qK))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uK), qK))
	GD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	uL = GD ^ aJ
	f3 = uL<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uL)>>(uint(e)%64))), ac))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f1 ^ f2&(f3^D)
	uM = Gz ^ aI
	qM = 4
	f4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uM)>>(uint(e)%64))), qM))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uM), qM))
	uN = GA ^ aM
	qN = 13
	f5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uN), int32(12)))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uN)>>(uint(e)%64))), qN))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f4&(f5^D) ^ f2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f3&(f1^D) ^ f4
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f1&(f4^D) ^ f5
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f5&(f2^D) ^ f3
	GE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	GF = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	GG = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	uO = GG ^ aM
	c6 = 28
	f6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uO)>>(uint(e)%64))), c6))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uO), c6))
	GH = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	uP = GH ^ aK
	qO = 18
	f7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uP)>>(uint(e)%64))), qO))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uP), qO))
	GI = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	uQ = GI ^ aI
	f8 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uQ), qN))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uQ)>>(uint(e)%64))), c4))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f6 ^ f7&(f8^D)
	uR = GE ^ aJ
	qP = 5
	f9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uR)>>(uint(e)%64))), qP))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uR), qP))
	uS = GF ^ aL
	ga = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uS), c2))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uS)>>(uint(e)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f9 ^ f6&(ga^D)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f8&(f6^D) ^ ga
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ga&(f9^D) ^ f7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f9&(f7^D) ^ f8
	GJ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	GK = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	GL = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	uT = GL ^ aI
	qQ = 20
	gb = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uT), int32(19)))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uT)>>(uint(e)%64))), qQ))
	GM = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	uU = GM ^ aJ
	gc = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uU)>>(uint(e)%64))), ac))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uU), ac))
	GN = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	uV = GN ^ aK
	gd = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uV), qQ))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uV)>>(uint(e)%64))), qJ))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gb ^ gc&(gd^D)
	uW = GK ^ aM
	ge = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uW), int32(27)))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uW)>>(uint(e)%64))), c6))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ge ^ gd&(gb^D)
	uX = GJ ^ aL
	gf = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(uX)>>(uint(e)%64))), c5))<<(uint(e)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(uX), c5))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gb&(ge^D) ^ gf
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gc ^ ge&(gf^D)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gf&(gc^D) ^ gd
	qR = 3
	uY = *(*int64)(unsafe.Add(a, uint32(b)+192))
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	GO = *(*int64)(unsafe.Add(a, uint32(b)+184))
	GP = *(*int64)(unsafe.Add(a, uint32(b)+104))
	GQ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	GR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gg = uZ ^ (GO ^ (GP ^ (GQ ^ GR)))
	u0 = *(*int64)(unsafe.Add(a, uint32(b)))
	GS = *(*int64)(unsafe.Add(a, uint32(b)+160))
	GT = *(*int64)(unsafe.Add(a, uint32(b)+120))
	GU = *(*int64)(unsafe.Add(a, uint32(b)+40))
	GV = *(*int64)(unsafe.Add(a, uint32(b)+80))
	gh = u0 ^ (GS ^ (GT ^ (GU ^ GV)))
	f = 32
	ad = 1
	aN = gg ^ (gh<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gh)>>(uint(f)%64))), ad)))
	u1 = uY ^ aN
	c7 = 7
	gi = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u1)>>(uint(f)%64))), c7))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u1), c7))
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+96))
	GW = *(*int64)(unsafe.Add(a, uint32(b)+176))
	GX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	GY = *(*int64)(unsafe.Add(a, uint32(b)+56))
	GZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	gj = u2 ^ (GW ^ (GX ^ (GY ^ GZ)))
	aO = gj<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gj)>>(uint(f)%64))), ad)) ^ gh
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	u4 = aO ^ u3
	cx = 22
	gk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u4)>>(uint(f)%64))), cx))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u4), cx))
	G1 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	G2 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	G3 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	G4 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	gl = G1 ^ (G2 ^ (G3 ^ G4)) ^ uY
	G5 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	G6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	G7 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	G8 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	gm = G5 ^ (G6 ^ (G7 ^ G8)) ^ u3
	aP = gl ^ (gm<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gm)>>(uint(f)%64))), ad)))
	gn = aP ^ u0
	E = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = gi ^ gk&(gn^E)
	aQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gg)>>(uint(f)%64))), ad)) | gg<<(uint(f)%64) ^ gm
	u5 = u2 ^ aQ
	qS = 21
	gp = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u5), qS))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u5)>>(uint(f)%64))), cx))
	aR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gl)>>(uint(f)%64))), ad)) | gl<<(uint(f)%64) ^ gj
	u6 = uZ ^ aR
	c8 = 10
	gq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u6), c8))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u6)>>(uint(f)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = gp ^ gi&(gq^E)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gq&(gp^E) ^ gk
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = gq ^ gn&(gi^E)
	G9 = *(*int64)(unsafe.Add(a, _consts[155]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G9 ^ gp&(gk^E) ^ gn
	Ha = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Hb = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Hc = *(*int64)(unsafe.Add(a, uint32(b)+128))
	u7 = Hc ^ aO
	gr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u7), cx))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u7)>>(uint(f)%64))), int32(23)))
	Hd = *(*int64)(unsafe.Add(a, uint32(b)+24))
	u8 = Hd ^ aR
	c9 = 14
	gs = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u8)>>(uint(f)%64))), c9))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u8), c9))
	He = *(*int64)(unsafe.Add(a, uint32(b)+176))
	u9 = He ^ aQ
	da = 31
	gt = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(u9), int32(30)))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(u9)>>(uint(f)%64))), da))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = gr ^ gs&(gt^E)
	va = Hb ^ aP
	gu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(va), ad))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(va)>>(uint(f)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = gu ^ gt&(gr^E)
	vb = Ha ^ aN
	gv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vb)>>(uint(f)%64))), c8))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vb), c8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = gr&(gu^E) ^ gv
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = gt ^ gv&(gs^E)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = gu&(gv^E) ^ gs
	Hf = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Hg = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Hh = *(*int64)(unsafe.Add(a, uint32(b)+160))
	vc = Hh ^ aP
	qT = 9
	gw = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vc)>>(uint(f)%64))), qT))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vc), qT))
	Hi = *(*int64)(unsafe.Add(a, uint32(b)+56))
	vd = Hi ^ aQ
	gx = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vd)>>(uint(f)%64))), qR))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vd), qR))
	Hj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ve = Hj ^ aO
	gy = ve<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ve)>>(uint(f)%64))), ad))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = gw ^ gx&(gy^E)
	vf = Hf ^ aN
	qU = 4
	gz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vf)>>(uint(f)%64))), qU))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vf), qU))
	vg = Hg ^ aR
	qV = 13
	gA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vg), int32(12)))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vg)>>(uint(f)%64))), qV))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = gz&(gA^E) ^ gx
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = gy&(gw^E) ^ gz
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = gw&(gz^E) ^ gA
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = gA&(gx^E) ^ gy
	Hk = *(*int64)(unsafe.Add(a, uint32(b)+88))
	Hl = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Hm = *(*int64)(unsafe.Add(a, uint32(b)+184))
	vh = Hm ^ aR
	db = 28
	gB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vh)>>(uint(f)%64))), db))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vh), db))
	Hn = *(*int64)(unsafe.Add(a, uint32(b)+40))
	vi = Hn ^ aP
	qW = 18
	gC = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vi)>>(uint(f)%64))), qW))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vi), qW))
	Ho = *(*int64)(unsafe.Add(a, uint32(b)+32))
	vj = Ho ^ aN
	gD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vj), qV))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vj)>>(uint(f)%64))), c9))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = gB ^ gC&(gD^E)
	vk = Hk ^ aO
	qX = 5
	gE = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vk)>>(uint(f)%64))), qX))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vk), qX))
	vl = Hl ^ aQ
	gF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vl), c7))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vl)>>(uint(f)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = gE ^ gB&(gF^E)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = gD&(gB^E) ^ gF
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = gF&(gE^E) ^ gC
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = gE&(gC^E) ^ gD
	Hp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Hq = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Hr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	vm = Hr ^ aN
	qY = 20
	gG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vm), int32(19)))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vm)>>(uint(f)%64))), qY))
	Hs = *(*int64)(unsafe.Add(a, uint32(b)+168))
	vn = Hs ^ aO
	gH = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vn)>>(uint(f)%64))), ad))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vn), ad))
	Ht = *(*int64)(unsafe.Add(a, uint32(b)+120))
	vo = Ht ^ aP
	gI = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vo), qY))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vo)>>(uint(f)%64))), qS))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = gG ^ gH&(gI^E)
	vp = Hq ^ aR
	gJ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vp), int32(27)))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vp)>>(uint(f)%64))), db))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = gJ ^ gI&(gG^E)
	vq = Hp ^ aQ
	gK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vq)>>(uint(f)%64))), da))<<(uint(f)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vq), da))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = gG&(gJ^E) ^ gK
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = gH ^ gJ&(gK^E)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = gK&(gH^E) ^ gI
	qZ = 4
	vr = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	vs = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	Hu = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Hv = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Hw = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Hx = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	gL = vs ^ (Hu ^ (Hv ^ (Hw ^ Hx)))
	vt = *(*int64)(unsafe.Add(a, uint32(l0)))
	Hy = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Hz = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	HA = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	HB = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	gM = vt ^ (Hy ^ (Hz ^ (HA ^ HB)))
	g = 32
	ae = 1
	aS = gL ^ (gM<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gM)>>(uint(g)%64))), ae)))
	vu = vr ^ aS
	dc = 7
	gN = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vu)>>(uint(g)%64))), dc))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vu), dc))
	vv = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	HC = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	HD = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	HE = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	HF = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	gO = vv ^ (HC ^ (HD ^ (HE ^ HF)))
	aT = gO<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gO)>>(uint(g)%64))), ae)) ^ gM
	vw = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	vx = aT ^ vw
	cy = 22
	gP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vx)>>(uint(g)%64))), cy))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vx), cy))
	HG = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	HH = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	HI = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	HJ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	gQ = HG ^ (HH ^ (HI ^ HJ)) ^ vr
	HK = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	HL = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	HM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	HN = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	gR = HK ^ (HL ^ (HM ^ HN)) ^ vw
	aU = gQ ^ (gR<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gR)>>(uint(g)%64))), ae)))
	gS = aU ^ vt
	F = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gN ^ gP&(gS^F)
	aV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gL)>>(uint(g)%64))), ae)) | gL<<(uint(g)%64) ^ gR
	vy = vv ^ aV
	q0 = 21
	gT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vy), q0))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vy)>>(uint(g)%64))), cy))
	aW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(gQ)>>(uint(g)%64))), ae)) | gQ<<(uint(g)%64) ^ gO
	vz = vs ^ aW
	dd = 10
	gU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vz), dd))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vz)>>(uint(g)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gT ^ gN&(gU^F)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gU&(gT^F) ^ gP
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gU ^ gS&(gN^F)
	q1 = 3
	HO = *(*int64)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, uint32(b))) = HO ^ gT&(gP^F) ^ gS
	HP = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	HQ = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	HR = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	vA = HR ^ aT
	gV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vA), cy))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vA)>>(uint(g)%64))), int32(23)))
	HS = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	vB = HS ^ aW
	de = 14
	gW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vB)>>(uint(g)%64))), de))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vB), de))
	HT = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	vC = HT ^ aV
	df = 31
	gX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vC), int32(30)))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vC)>>(uint(g)%64))), df))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gV ^ gW&(gX^F)
	vD = HQ ^ aU
	gY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vD), ae))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vD)>>(uint(g)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gY ^ gX&(gV^F)
	vE = HP ^ aS
	gZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vE)>>(uint(g)%64))), dd))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vE), dd))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gV&(gY^F) ^ gZ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gX ^ gZ&(gW^F)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gY&(gZ^F) ^ gW
	HU = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	HV = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	HW = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	vF = HW ^ aU
	q2 = 9
	g0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vF)>>(uint(g)%64))), q2))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vF), q2))
	HX = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	vG = HX ^ aV
	g1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vG)>>(uint(g)%64))), q1))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vG), q1))
	HY = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	vH = HY ^ aT
	g2 = vH<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vH)>>(uint(g)%64))), ae))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g0 ^ g1&(g2^F)
	vI = HU ^ aS
	g3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vI)>>(uint(g)%64))), qZ))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vI), qZ))
	vJ = HV ^ aW
	q3 = 13
	g4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vJ), int32(12)))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vJ)>>(uint(g)%64))), q3))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g3&(g4^F) ^ g1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g2&(g0^F) ^ g3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g0&(g3^F) ^ g4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g4&(g1^F) ^ g2
	HZ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	H0 = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	H1 = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	vK = H1 ^ aW
	dg = 28
	g5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vK)>>(uint(g)%64))), dg))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vK), dg))
	H2 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	vL = H2 ^ aU
	q4 = 18
	g6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vL)>>(uint(g)%64))), q4))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vL), q4))
	H3 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	vM = H3 ^ aS
	g7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vM), q3))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vM)>>(uint(g)%64))), de))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g5 ^ g6&(g7^F)
	vN = HZ ^ aT
	q5 = 5
	g8 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vN)>>(uint(g)%64))), q5))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vN), q5))
	vO = H0 ^ aV
	g9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vO), dc))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vO)>>(uint(g)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g8 ^ g5&(g9^F)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g7&(g5^F) ^ g9
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g9&(g8^F) ^ g6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g8&(g6^F) ^ g7
	H4 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	H5 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	H6 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	vP = H6 ^ aS
	q6 = 20
	ha = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vP), int32(19)))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vP)>>(uint(g)%64))), q6))
	H7 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	vQ = H7 ^ aT
	hb = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vQ)>>(uint(g)%64))), ae))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vQ), ae))
	H8 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	vR = H8 ^ aU
	hc = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vR), q6))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vR)>>(uint(g)%64))), q0))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ha ^ hb&(hc^F)
	vS = H5 ^ aW
	hd = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vS), int32(27)))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vS)>>(uint(g)%64))), dg))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hd ^ hc&(ha^F)
	vT = H4 ^ aV
	he = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vT)>>(uint(g)%64))), df))<<(uint(g)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vT), df))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ha&(hd^F) ^ he
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hb ^ hd&(he^F)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = he&(hb^F) ^ hc
	q7 = 5
	vU = *(*int64)(unsafe.Add(a, uint32(b)+192))
	vV = *(*int64)(unsafe.Add(a, uint32(b)+144))
	H9 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Ia = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Ib = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Ic = *(*int64)(unsafe.Add(a, uint32(b)+24))
	hf = vV ^ (H9 ^ (Ia ^ (Ib ^ Ic)))
	vW = *(*int64)(unsafe.Add(a, uint32(b)))
	Id = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Ie = *(*int64)(unsafe.Add(a, uint32(b)+120))
	If = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Ig = *(*int64)(unsafe.Add(a, uint32(b)+80))
	hg = vW ^ (Id ^ (Ie ^ (If ^ Ig)))
	h = 32
	af = 1
	aX = hf ^ (hg<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hg)>>(uint(h)%64))), af)))
	vX = vU ^ aX
	dh = 7
	hh = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(vX)>>(uint(h)%64))), dh))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(vX), dh))
	vY = *(*int64)(unsafe.Add(a, uint32(b)+96))
	Ih = *(*int64)(unsafe.Add(a, uint32(b)+176))
	Ii = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Ij = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Ik = *(*int64)(unsafe.Add(a, uint32(b)+16))
	hi = vY ^ (Ih ^ (Ii ^ (Ij ^ Ik)))
	aY = hi<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hi)>>(uint(h)%64))), af)) ^ hg
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	v0 = aY ^ vZ
	cz = 22
	hj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v0)>>(uint(h)%64))), cz))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v0), cz))
	Il = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Im = *(*int64)(unsafe.Add(a, uint32(b)+112))
	In = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Io = *(*int64)(unsafe.Add(a, uint32(b)+32))
	hk = Il ^ (Im ^ (In ^ Io)) ^ vU
	Ip = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Iq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	Ir = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Is = *(*int64)(unsafe.Add(a, uint32(b)+88))
	hl = Ip ^ (Iq ^ (Ir ^ Is)) ^ vZ
	aZ = hk ^ (hl<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hl)>>(uint(h)%64))), af)))
	hm = aZ ^ vW
	G = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = hh ^ hj&(hm^G)
	a0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hf)>>(uint(h)%64))), af)) | hf<<(uint(h)%64) ^ hl
	v1 = vY ^ a0
	q8 = 21
	hn = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v1), q8))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v1)>>(uint(h)%64))), cz))
	a1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hk)>>(uint(h)%64))), af)) | hk<<(uint(h)%64) ^ hi
	v2 = vV ^ a1
	di = 10
	ho = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v2), di))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v2)>>(uint(h)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = hn ^ hh&(ho^G)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ho&(hn^G) ^ hj
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ho ^ hm&(hh^G)
	q9 = 3
	It = *(*int64)(unsafe.Add(a, _consts[157]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = It ^ hn&(hj^G) ^ hm
	Iu = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Iv = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Iw = *(*int64)(unsafe.Add(a, uint32(b)+128))
	v3 = Iw ^ aY
	hp = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v3), cz))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v3)>>(uint(h)%64))), int32(23)))
	Ix = *(*int64)(unsafe.Add(a, uint32(b)+24))
	v4 = Ix ^ a1
	dj = 14
	hq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v4)>>(uint(h)%64))), dj))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v4), dj))
	Iy = *(*int64)(unsafe.Add(a, uint32(b)+176))
	v5 = Iy ^ a0
	dk = 31
	hr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v5), int32(30)))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v5)>>(uint(h)%64))), dk))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = hp ^ hq&(hr^G)
	v6 = Iv ^ aZ
	hs = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v6), af))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v6)>>(uint(h)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = hs ^ hr&(hp^G)
	v7 = Iu ^ aX
	ht = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v7)>>(uint(h)%64))), di))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v7), di))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = hp&(hs^G) ^ ht
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = hr ^ ht&(hq^G)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = hs&(ht^G) ^ hq
	Iz = *(*int64)(unsafe.Add(a, uint32(b)+152))
	IA = *(*int64)(unsafe.Add(a, uint32(b)+104))
	IB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	v8 = IB ^ aZ
	ra = 9
	hu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v8)>>(uint(h)%64))), ra))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v8), ra))
	IC = *(*int64)(unsafe.Add(a, uint32(b)+56))
	v9 = IC ^ a0
	hv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(v9)>>(uint(h)%64))), q9))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(v9), q9))
	ID = *(*int64)(unsafe.Add(a, uint32(b)+8))
	wa = ID ^ aY
	hw = wa<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wa)>>(uint(h)%64))), af))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = hu ^ hv&(hw^G)
	wb = Iz ^ aX
	rb = 4
	hx = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wb)>>(uint(h)%64))), rb))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wb), rb))
	wc = IA ^ a1
	rc = 13
	hy = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wc), int32(12)))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wc)>>(uint(h)%64))), rc))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = hx&(hy^G) ^ hv
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = hw&(hu^G) ^ hx
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = hu&(hx^G) ^ hy
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = hy&(hv^G) ^ hw
	IE = *(*int64)(unsafe.Add(a, uint32(b)+88))
	IF = *(*int64)(unsafe.Add(a, uint32(b)+136))
	IG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	wd = IG ^ a1
	dl = 28
	hz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wd)>>(uint(h)%64))), dl))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wd), dl))
	IH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	we = IH ^ aZ
	rd = 18
	hA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(we)>>(uint(h)%64))), rd))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(we), rd))
	II = *(*int64)(unsafe.Add(a, uint32(b)+32))
	wf = II ^ aX
	hB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wf), rc))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wf)>>(uint(h)%64))), dj))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = hz ^ hA&(hB^G)
	wg = IE ^ aY
	hC = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wg)>>(uint(h)%64))), q7))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wg), q7))
	wh = IF ^ a0
	hD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wh), dh))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wh)>>(uint(h)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = hC ^ hz&(hD^G)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = hB&(hz^G) ^ hD
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = hD&(hC^G) ^ hA
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = hC&(hA^G) ^ hB
	IJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	IK = *(*int64)(unsafe.Add(a, uint32(b)+64))
	IL = *(*int64)(unsafe.Add(a, uint32(b)+112))
	wi = IL ^ aX
	re = 20
	hE = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wi), int32(19)))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wi)>>(uint(h)%64))), re))
	IM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	wj = IM ^ aY
	hF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wj)>>(uint(h)%64))), af))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wj), af))
	IN = *(*int64)(unsafe.Add(a, uint32(b)+120))
	wk = IN ^ aZ
	hG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wk), re))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wk)>>(uint(h)%64))), q8))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = hE ^ hF&(hG^G)
	wl = IK ^ a1
	hH = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wl), int32(27)))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wl)>>(uint(h)%64))), dl))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = hH ^ hG&(hE^G)
	wm = IJ ^ a0
	hI = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wm)>>(uint(h)%64))), dk))<<(uint(h)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wm), dk))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = hE&(hH^G) ^ hI
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = hF ^ hH&(hI^G)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = hI&(hF^G) ^ hG
	wn = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	wo = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	IO = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	IP = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	IQ = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	IR = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	hJ = wo ^ (IO ^ (IP ^ (IQ ^ IR)))
	wp = *(*int64)(unsafe.Add(a, uint32(l0)))
	IS = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	IT = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	IU = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	IV = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	hK = wp ^ (IS ^ (IT ^ (IU ^ IV)))
	i = 32
	ag = 1
	a2 = hJ ^ (hK<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hK)>>(uint(i)%64))), ag)))
	wq = wn ^ a2
	dm = 7
	hL = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wq)>>(uint(i)%64))), dm))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wq), dm))
	wr = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	IW = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	IX = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	IY = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	IZ = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	hM = wr ^ (IW ^ (IX ^ (IY ^ IZ)))
	a3 = hM<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hM)>>(uint(i)%64))), ag)) ^ hK
	ws = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	wt = a3 ^ ws
	cA = 22
	hN = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wt)>>(uint(i)%64))), cA))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wt), cA))
	I0 = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	I1 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	I2 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	I3 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	hO = I0 ^ (I1 ^ (I2 ^ I3)) ^ wn
	I4 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	I5 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	I6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	I7 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	hP = I4 ^ (I5 ^ (I6 ^ I7)) ^ ws
	a4 = hO ^ (hP<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hP)>>(uint(i)%64))), ag)))
	hQ = a4 ^ wp
	H = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hL ^ hN&(hQ^H)
	a5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hJ)>>(uint(i)%64))), ag)) | hJ<<(uint(i)%64) ^ hP
	wu = wr ^ a5
	rf = 21
	hR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wu), rf))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wu)>>(uint(i)%64))), cA))
	a6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(hO)>>(uint(i)%64))), ag)) | hO<<(uint(i)%64) ^ hM
	wv = wo ^ a6
	dn = 10
	hS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wv), dn))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wv)>>(uint(i)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hR ^ hL&(hS^H)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hS&(hR^H) ^ hN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hS ^ hQ&(hL^H)
	rg = 3
	I8 = *(*int64)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, uint32(b))) = I8 ^ hR&(hN^H) ^ hQ
	I9 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Ja = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	Jb = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	ww = Jb ^ a3
	hT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ww), cA))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ww)>>(uint(i)%64))), int32(23)))
	Jc = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	wx = Jc ^ a6
	do = 14
	hU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wx)>>(uint(i)%64))), do))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wx), do))
	Jd = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	wy = Jd ^ a5
	dp = 31
	hV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wy), int32(30)))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wy)>>(uint(i)%64))), dp))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hT ^ hU&(hV^H)
	wz = Ja ^ a4
	hW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wz), ag))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wz)>>(uint(i)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hW ^ hV&(hT^H)
	wA = I9 ^ a2
	hX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wA)>>(uint(i)%64))), dn))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wA), dn))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hT&(hW^H) ^ hX
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hV ^ hX&(hU^H)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hW&(hX^H) ^ hU
	Je = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Jf = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Jg = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	wB = Jg ^ a4
	rh = 9
	hY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wB)>>(uint(i)%64))), rh))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wB), rh))
	Jh = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	wC = Jh ^ a5
	hZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wC)>>(uint(i)%64))), rg))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wC), rg))
	Ji = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	wD = Ji ^ a3
	h0 = wD<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wD)>>(uint(i)%64))), ag))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hY ^ hZ&(h0^H)
	wE = Je ^ a2
	ri = 4
	h1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wE)>>(uint(i)%64))), ri))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wE), ri))
	wF = Jf ^ a6
	rj = 13
	h2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wF), int32(12)))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wF)>>(uint(i)%64))), rj))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h1&(h2^H) ^ hZ
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h0&(hY^H) ^ h1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hY&(h1^H) ^ h2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h2&(hZ^H) ^ h0
	Jj = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	Jk = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Jl = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	wG = Jl ^ a6
	dq = 28
	h3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wG)>>(uint(i)%64))), dq))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wG), dq))
	Jm = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	wH = Jm ^ a4
	rk = 18
	h4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wH)>>(uint(i)%64))), rk))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wH), rk))
	Jn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	wI = Jn ^ a2
	h5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wI), rj))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wI)>>(uint(i)%64))), do))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h3 ^ h4&(h5^H)
	wJ = Jj ^ a3
	rl = 5
	h6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wJ)>>(uint(i)%64))), rl))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wJ), rl))
	wK = Jk ^ a5
	h7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wK), dm))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wK)>>(uint(i)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h6 ^ h3&(h7^H)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h5&(h3^H) ^ h7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h7&(h6^H) ^ h4
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h6&(h4^H) ^ h5
	Jo = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Jp = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Jq = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	wL = Jq ^ a2
	rm = 20
	h8 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wL), int32(19)))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wL)>>(uint(i)%64))), rm))
	Jr = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	wM = Jr ^ a3
	h9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wM)>>(uint(i)%64))), ag))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wM), ag))
	Js = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	wN = Js ^ a4
	ia = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wN), rm))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wN)>>(uint(i)%64))), rf))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h8 ^ h9&(ia^H)
	wO = Jp ^ a6
	ib = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wO), int32(27)))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wO)>>(uint(i)%64))), dq))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ib ^ ia&(h8^H)
	wP = Jo ^ a5
	ic = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wP)>>(uint(i)%64))), dp))<<(uint(i)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wP), dp))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h8&(ib^H) ^ ic
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h9 ^ ib&(ic^H)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ic&(h9^H) ^ ia
	dr = 7
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	wR = *(*int64)(unsafe.Add(a, uint32(b)+144))
	Jt = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Ju = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Jv = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Jw = *(*int64)(unsafe.Add(a, uint32(b)+24))
	id = wR ^ (Jt ^ (Ju ^ (Jv ^ Jw)))
	wS = *(*int64)(unsafe.Add(a, uint32(b)))
	Jx = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Jy = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Jz = *(*int64)(unsafe.Add(a, uint32(b)+40))
	JA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	ie = wS ^ (Jx ^ (Jy ^ (Jz ^ JA)))
	j = 32
	ah = 1
	a7 = id ^ (ie<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ie)>>(uint(j)%64))), ah)))
	wT = wQ ^ a7
	ig = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wT)>>(uint(j)%64))), dr))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wT), dr))
	wU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	JB = *(*int64)(unsafe.Add(a, uint32(b)+176))
	JC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	JD = *(*int64)(unsafe.Add(a, uint32(b)+56))
	JE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ih = wU ^ (JB ^ (JC ^ (JD ^ JE)))
	a8 = ih<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ih)>>(uint(j)%64))), ah)) ^ ie
	wV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	wW = a8 ^ wV
	cB = 22
	ii = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wW)>>(uint(j)%64))), cB))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wW), cB))
	JF = *(*int64)(unsafe.Add(a, uint32(b)+152))
	JG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	JH = *(*int64)(unsafe.Add(a, uint32(b)+72))
	JI = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ij = JF ^ (JG ^ (JH ^ JI)) ^ wQ
	JJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	JK = *(*int64)(unsafe.Add(a, uint32(b)+128))
	JL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	JM = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ik = JJ ^ (JK ^ (JL ^ JM)) ^ wV
	a9 = ij ^ (ik<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ik)>>(uint(j)%64))), ah)))
	il = a9 ^ wS
	I = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ig ^ ii&(il^I)
	ba = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(id)>>(uint(j)%64))), ah)) | id<<(uint(j)%64) ^ ik
	wX = wU ^ ba
	rn = 21
	im = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wX), rn))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wX)>>(uint(j)%64))), cB))
	bb = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ij)>>(uint(j)%64))), ah)) | ij<<(uint(j)%64) ^ ih
	wY = wR ^ bb
	ds = 10
	in = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wY), ds))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wY)>>(uint(j)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = im ^ ig&(in^I)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = in&(im^I) ^ ii
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = in ^ il&(ig^I)
	ro = 3
	JN = *(*int64)(unsafe.Add(a, _consts[159]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = JN ^ im&(ii^I) ^ il
	JO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	JP = *(*int64)(unsafe.Add(a, uint32(b)+80))
	JQ = *(*int64)(unsafe.Add(a, uint32(b)+128))
	wZ = JQ ^ a8
	io = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(wZ), cB))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(wZ)>>(uint(j)%64))), int32(23)))
	JR = *(*int64)(unsafe.Add(a, uint32(b)+24))
	w0 = JR ^ bb
	dt = 14
	ip = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w0)>>(uint(j)%64))), dt))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w0), dt))
	JS = *(*int64)(unsafe.Add(a, uint32(b)+176))
	w1 = JS ^ ba
	du = 31
	iq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w1), int32(30)))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w1)>>(uint(j)%64))), du))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = io ^ ip&(iq^I)
	w2 = JP ^ a9
	ir = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w2), ah))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w2)>>(uint(j)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ir ^ iq&(io^I)
	w3 = JO ^ a7
	is = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w3)>>(uint(j)%64))), ds))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w3), ds))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = io&(ir^I) ^ is
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = iq ^ is&(ip^I)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ir&(is^I) ^ ip
	JT = *(*int64)(unsafe.Add(a, uint32(b)+152))
	JU = *(*int64)(unsafe.Add(a, uint32(b)+104))
	JV = *(*int64)(unsafe.Add(a, uint32(b)+160))
	w4 = JV ^ a9
	rp = 9
	it = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w4)>>(uint(j)%64))), rp))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w4), rp))
	JW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	w5 = JW ^ ba
	iu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w5)>>(uint(j)%64))), ro))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w5), ro))
	JX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w6 = JX ^ a8
	iv = w6<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w6)>>(uint(j)%64))), ah))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = it ^ iu&(iv^I)
	w7 = JT ^ a7
	rq = 4
	iw = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w7)>>(uint(j)%64))), rq))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w7), rq))
	w8 = JU ^ bb
	rr = 13
	ix = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w8), int32(12)))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w8)>>(uint(j)%64))), rr))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = iw&(ix^I) ^ iu
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = iv&(it^I) ^ iw
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = it&(iw^I) ^ ix
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = ix&(iu^I) ^ iv
	JY = *(*int64)(unsafe.Add(a, uint32(b)+88))
	JZ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	J0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	w9 = J0 ^ bb
	dv = 28
	iy = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(w9)>>(uint(j)%64))), dv))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(w9), dv))
	J1 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	xa = J1 ^ a9
	rs = 18
	iz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xa)>>(uint(j)%64))), rs))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xa), rs))
	J2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	xb = J2 ^ a7
	iA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xb), rr))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xb)>>(uint(j)%64))), dt))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = iy ^ iz&(iA^I)
	xc = JY ^ a8
	rt = 5
	iB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xc)>>(uint(j)%64))), rt))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xc), rt))
	xd = JZ ^ ba
	iC = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xd), dr))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xd)>>(uint(j)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = iB ^ iy&(iC^I)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = iA&(iy^I) ^ iC
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = iC&(iB^I) ^ iz
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = iB&(iz^I) ^ iA
	J3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	J4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	J5 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	xe = J5 ^ a7
	ru = 20
	iD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xe), int32(19)))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xe)>>(uint(j)%64))), ru))
	J6 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	xf = J6 ^ a8
	iE = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xf)>>(uint(j)%64))), ah))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xf), ah))
	J7 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	xg = J7 ^ a9
	iF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xg), ru))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xg)>>(uint(j)%64))), rn))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = iD ^ iE&(iF^I)
	xh = J4 ^ bb
	iG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xh), int32(27)))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xh)>>(uint(j)%64))), dv))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = iG ^ iF&(iD^I)
	xi = J3 ^ ba
	iH = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xi)>>(uint(j)%64))), du))<<(uint(j)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xi), du))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = iD&(iG^I) ^ iH
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = iE ^ iG&(iH^I)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = iH&(iE^I) ^ iF
	xj = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	xk = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	J8 = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	J9 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Ka = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Kb = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	iI = xk ^ (J8 ^ (J9 ^ (Ka ^ Kb)))
	xl = *(*int64)(unsafe.Add(a, uint32(l0)))
	Kc = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Kd = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Ke = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Kf = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	iJ = xl ^ (Kc ^ (Kd ^ (Ke ^ Kf)))
	k = 32
	ai = 1
	bc = iI ^ (iJ<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iJ)>>(uint(k)%64))), ai)))
	xm = xj ^ bc
	dw = 7
	iK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xm)>>(uint(k)%64))), dw))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xm), dw))
	xn = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	Kg = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Kh = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Ki = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Kj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	iL = xn ^ (Kg ^ (Kh ^ (Ki ^ Kj)))
	bd = iL<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iL)>>(uint(k)%64))), ai)) ^ iJ
	xo = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	xp = bd ^ xo
	cC = 22
	iM = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xp)>>(uint(k)%64))), cC))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xp), cC))
	Kk = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Kl = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Km = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Kn = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	iN = Kk ^ (Kl ^ (Km ^ Kn)) ^ xj
	Ko = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Kp = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	Kq = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Kr = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	iO = Ko ^ (Kp ^ (Kq ^ Kr)) ^ xo
	be = iN ^ (iO<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iO)>>(uint(k)%64))), ai)))
	iP = be ^ xl
	J = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iK ^ iM&(iP^J)
	bf = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iI)>>(uint(k)%64))), ai)) | iI<<(uint(k)%64) ^ iO
	xq = xn ^ bf
	rv = 21
	iQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xq), rv))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xq)>>(uint(k)%64))), cC))
	bg = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(iN)>>(uint(k)%64))), ai)) | iN<<(uint(k)%64) ^ iL
	xr = xk ^ bg
	dx = 10
	iR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xr), dx))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xr)>>(uint(k)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iQ ^ iK&(iR^J)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iR&(iQ^J) ^ iM
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iR ^ iP&(iK^J)
	rw = 3
	Ks = *(*int64)(unsafe.Add(a, _consts[160]))
	*(*int64)(unsafe.Add(a, uint32(b))) = Ks ^ iQ&(iM^J) ^ iP
	Kt = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Ku = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	Kv = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	xs = Kv ^ bd
	iS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xs), cC))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xs)>>(uint(k)%64))), int32(23)))
	Kw = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	xt = Kw ^ bg
	dy = 14
	iT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xt)>>(uint(k)%64))), dy))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xt), dy))
	Kx = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	xu = Kx ^ bf
	dz = 31
	iU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xu), int32(30)))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xu)>>(uint(k)%64))), dz))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iS ^ iT&(iU^J)
	xv = Ku ^ be
	iV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xv), ai))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xv)>>(uint(k)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iV ^ iU&(iS^J)
	xw = Kt ^ bc
	iW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xw)>>(uint(k)%64))), dx))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xw), dx))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iS&(iV^J) ^ iW
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iU ^ iW&(iT^J)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iV&(iW^J) ^ iT
	Ky = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Kz = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	KA = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	xx = KA ^ be
	rx = 9
	iX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xx)>>(uint(k)%64))), rx))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xx), rx))
	KB = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	xy = KB ^ bf
	iY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xy)>>(uint(k)%64))), rw))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xy), rw))
	KC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	xz = KC ^ bd
	iZ = xz<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xz)>>(uint(k)%64))), ai))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iX ^ iY&(iZ^J)
	xA = Ky ^ bc
	ry = 4
	i0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xA)>>(uint(k)%64))), ry))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xA), ry))
	xB = Kz ^ bg
	rz = 13
	i1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xB), int32(12)))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xB)>>(uint(k)%64))), rz))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i0&(i1^J) ^ iY
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iZ&(iX^J) ^ i0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iX&(i0^J) ^ i1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i1&(iY^J) ^ iZ
	KD = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	KE = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	KF = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	xC = KF ^ bg
	dA = 28
	i2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xC)>>(uint(k)%64))), dA))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xC), dA))
	KG = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	xD = KG ^ be
	rA = 18
	i3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xD)>>(uint(k)%64))), rA))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xD), rA))
	KH = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	xE = KH ^ bc
	i4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xE), rz))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xE)>>(uint(k)%64))), dy))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i2 ^ i3&(i4^J)
	xF = KD ^ bd
	rB = 5
	i5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xF)>>(uint(k)%64))), rB))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xF), rB))
	xG = KE ^ bf
	i6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xG), dw))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xG)>>(uint(k)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i5 ^ i2&(i6^J)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i4&(i2^J) ^ i6
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i6&(i5^J) ^ i3
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i5&(i3^J) ^ i4
	KI = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	KJ = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	KK = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	xH = KK ^ bc
	rC = 20
	i7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xH), int32(19)))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xH)>>(uint(k)%64))), rC))
	KL = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	xI = KL ^ bd
	i8 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xI)>>(uint(k)%64))), ai))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xI), ai))
	KM = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	xJ = KM ^ be
	i9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xJ), rC))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xJ)>>(uint(k)%64))), rv))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i7 ^ i8&(i9^J)
	xK = KJ ^ bg
	ja = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xK), int32(27)))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xK)>>(uint(k)%64))), dA))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ja ^ i9&(i7^J)
	xL = KI ^ bf
	jb = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xL)>>(uint(k)%64))), dz))<<(uint(k)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xL), dz))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i7&(ja^J) ^ jb
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i8 ^ ja&(jb^J)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jb&(i8^J) ^ i9
	rD = 9
	xM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	xN = *(*int64)(unsafe.Add(a, uint32(b)+144))
	KN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	KO = *(*int64)(unsafe.Add(a, uint32(b)+104))
	KP = *(*int64)(unsafe.Add(a, uint32(b)+64))
	KQ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jc = xN ^ (KN ^ (KO ^ (KP ^ KQ)))
	xO = *(*int64)(unsafe.Add(a, uint32(b)))
	KR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	KS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	KT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	KU = *(*int64)(unsafe.Add(a, uint32(b)+80))
	jd = xO ^ (KR ^ (KS ^ (KT ^ KU)))
	l = 32
	aj = 1
	bh = jc ^ (jd<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jd)>>(uint(l)%64))), aj)))
	xP = xM ^ bh
	dB = 7
	je = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xP)>>(uint(l)%64))), dB))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xP), dB))
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+96))
	KV = *(*int64)(unsafe.Add(a, uint32(b)+176))
	KW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	KX = *(*int64)(unsafe.Add(a, uint32(b)+56))
	KY = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jf = xQ ^ (KV ^ (KW ^ (KX ^ KY)))
	bi = jf<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jf)>>(uint(l)%64))), aj)) ^ jd
	xR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	xS = bi ^ xR
	cD = 22
	jg = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xS)>>(uint(l)%64))), cD))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xS), cD))
	KZ = *(*int64)(unsafe.Add(a, uint32(b)+152))
	K0 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	K1 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	K2 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	jh = KZ ^ (K0 ^ (K1 ^ K2)) ^ xM
	K3 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	K4 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	K5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	K6 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	ji = K3 ^ (K4 ^ (K5 ^ K6)) ^ xR
	bj = jh ^ (ji<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ji)>>(uint(l)%64))), aj)))
	jj = bj ^ xO
	K = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = je ^ jg&(jj^K)
	bk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jc)>>(uint(l)%64))), aj)) | jc<<(uint(l)%64) ^ ji
	xT = xQ ^ bk
	rE = 21
	jk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xT), rE))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xT)>>(uint(l)%64))), cD))
	bl = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jh)>>(uint(l)%64))), aj)) | jh<<(uint(l)%64) ^ jf
	xU = xN ^ bl
	dC = 10
	jl = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xU), dC))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xU)>>(uint(l)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = jk ^ je&(jl^K)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jl&(jk^K) ^ jg
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = jl ^ jj&(je^K)
	rF = 3
	K7 = *(*int64)(unsafe.Add(a, _consts[161]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K7 ^ jk&(jg^K) ^ jj
	K8 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	K9 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	La = *(*int64)(unsafe.Add(a, uint32(b)+128))
	xV = La ^ bi
	jm = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xV), cD))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xV)>>(uint(l)%64))), int32(23)))
	Lb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	xW = Lb ^ bl
	dD = 14
	jn = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xW)>>(uint(l)%64))), dD))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xW), dD))
	Lc = *(*int64)(unsafe.Add(a, uint32(b)+176))
	xX = Lc ^ bk
	dE = 31
	jo = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xX), int32(30)))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xX)>>(uint(l)%64))), dE))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = jm ^ jn&(jo^K)
	xY = K9 ^ bj
	jp = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xY), aj))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xY)>>(uint(l)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = jp ^ jo&(jm^K)
	xZ = K8 ^ bh
	jq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(xZ)>>(uint(l)%64))), dC))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(xZ), dC))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = jm&(jp^K) ^ jq
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = jo ^ jq&(jn^K)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = jp&(jq^K) ^ jn
	Ld = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Le = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Lf = *(*int64)(unsafe.Add(a, uint32(b)+160))
	x0 = Lf ^ bj
	jr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x0)>>(uint(l)%64))), rD))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x0), rD))
	Lg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	x1 = Lg ^ bk
	js = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x1)>>(uint(l)%64))), rF))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x1), rF))
	Lh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	x2 = Lh ^ bi
	jt = x2<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x2)>>(uint(l)%64))), aj))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = jr ^ js&(jt^K)
	x3 = Ld ^ bh
	rG = 4
	ju = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x3)>>(uint(l)%64))), rG))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x3), rG))
	x4 = Le ^ bl
	rH = 13
	jv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x4), int32(12)))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x4)>>(uint(l)%64))), rH))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ju&(jv^K) ^ js
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = jt&(jr^K) ^ ju
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = jr&(ju^K) ^ jv
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = jv&(js^K) ^ jt
	Li = *(*int64)(unsafe.Add(a, uint32(b)+88))
	Lj = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Lk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	x5 = Lk ^ bl
	dF = 28
	jw = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x5)>>(uint(l)%64))), dF))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x5), dF))
	Ll = *(*int64)(unsafe.Add(a, uint32(b)+40))
	x6 = Ll ^ bj
	rI = 18
	jx = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x6)>>(uint(l)%64))), rI))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x6), rI))
	Lm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	x7 = Lm ^ bh
	jy = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x7), rH))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x7)>>(uint(l)%64))), dD))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = jw ^ jx&(jy^K)
	x8 = Li ^ bi
	rJ = 5
	jz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x8)>>(uint(l)%64))), rJ))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x8), rJ))
	x9 = Lj ^ bk
	jA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(x9), dB))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(x9)>>(uint(l)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = jz ^ jw&(jA^K)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = jy&(jw^K) ^ jA
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = jA&(jz^K) ^ jx
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = jz&(jx^K) ^ jy
	Ln = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Lo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Lp = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ya = Lp ^ bh
	rK = 20
	jB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ya), int32(19)))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ya)>>(uint(l)%64))), rK))
	Lq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	yb = Lq ^ bi
	jC = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yb)>>(uint(l)%64))), aj))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yb), aj))
	Lr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	yc = Lr ^ bj
	jD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yc), rK))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yc)>>(uint(l)%64))), rE))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = jB ^ jC&(jD^K)
	yd = Lo ^ bl
	jE = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yd), int32(27)))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yd)>>(uint(l)%64))), dF))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = jE ^ jD&(jB^K)
	ye = Ln ^ bk
	jF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ye)>>(uint(l)%64))), dE))<<(uint(l)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ye), dE))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = jB&(jE^K) ^ jF
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = jC ^ jE&(jF^K)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = jF&(jC^K) ^ jD
	dG = 10
	yf = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	yg = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	Ls = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Lt = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Lu = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Lv = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	jG = yg ^ (Ls ^ (Lt ^ (Lu ^ Lv)))
	yh = *(*int64)(unsafe.Add(a, uint32(l0)))
	Lw = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Lx = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Ly = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Lz = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	jH = yh ^ (Lw ^ (Lx ^ (Ly ^ Lz)))
	n = 32
	ak = 1
	bm = jG ^ (jH<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jH)>>(uint(n)%64))), ak)))
	yi = yf ^ bm
	dH = 7
	jI = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yi)>>(uint(n)%64))), dH))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yi), dH))
	yj = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	LA = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	LB = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	LC = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	LD = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	jJ = yj ^ (LA ^ (LB ^ (LC ^ LD)))
	bn = jJ<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jJ)>>(uint(n)%64))), ak)) ^ jH
	yk = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	yl = bn ^ yk
	cE = 22
	jK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yl)>>(uint(n)%64))), cE))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yl), cE))
	LE = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	LF = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	LG = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	LH = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	jL = LE ^ (LF ^ (LG ^ LH)) ^ yf
	LI = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	LJ = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	LK = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	LL = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	jM = LI ^ (LJ ^ (LK ^ LL)) ^ yk
	bo = jL ^ (jM<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jM)>>(uint(n)%64))), ak)))
	jN = bo ^ yh
	L = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jI ^ jK&(jN^L)
	bp = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jG)>>(uint(n)%64))), ak)) | jG<<(uint(n)%64) ^ jM
	ym = yj ^ bp
	rL = 21
	jO = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ym), rL))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ym)>>(uint(n)%64))), cE))
	bq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(jL)>>(uint(n)%64))), ak)) | jL<<(uint(n)%64) ^ jJ
	yn = yg ^ bq
	jP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yn), dG))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yn)>>(uint(n)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jO ^ jI&(jP^L)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jP&(jO^L) ^ jK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jP ^ jN&(jI^L)
	rM = 3
	LM = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(b))) = LM ^ jO&(jK^L) ^ jN
	LN = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	LO = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	LP = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	yo = LP ^ bn
	jQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yo), cE))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yo)>>(uint(n)%64))), int32(23)))
	LQ = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	yp = LQ ^ bq
	dI = 14
	jR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yp)>>(uint(n)%64))), dI))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yp), dI))
	LR = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	yq = LR ^ bp
	dJ = 31
	jS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yq), int32(30)))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yq)>>(uint(n)%64))), dJ))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jQ ^ jR&(jS^L)
	yr = LO ^ bo
	jT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yr), ak))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yr)>>(uint(n)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jT ^ jS&(jQ^L)
	ys = LN ^ bm
	jU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ys)>>(uint(n)%64))), dG))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ys), dG))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jQ&(jT^L) ^ jU
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jS ^ jU&(jR^L)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jT&(jU^L) ^ jR
	LS = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	LT = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	LU = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	yt = LU ^ bo
	rN = 9
	jV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yt)>>(uint(n)%64))), rN))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yt), rN))
	LV = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	yu = LV ^ bp
	jW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yu)>>(uint(n)%64))), rM))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yu), rM))
	LW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	yv = LW ^ bn
	jX = yv<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yv)>>(uint(n)%64))), ak))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jV ^ jW&(jX^L)
	yw = LS ^ bm
	rO = 4
	jY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yw)>>(uint(n)%64))), rO))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yw), rO))
	yx = LT ^ bq
	rP = 13
	jZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yx), int32(12)))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yx)>>(uint(n)%64))), rP))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jY&(jZ^L) ^ jW
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jX&(jV^L) ^ jY
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jV&(jY^L) ^ jZ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jZ&(jW^L) ^ jX
	LX = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	LY = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	LZ = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	yy = LZ ^ bq
	dK = 28
	j0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yy)>>(uint(n)%64))), dK))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yy), dK))
	L0 = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	yz = L0 ^ bo
	rQ = 18
	j1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yz)>>(uint(n)%64))), rQ))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yz), rQ))
	L1 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	yA = L1 ^ bm
	j2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yA), rP))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yA)>>(uint(n)%64))), dI))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j0 ^ j1&(j2^L)
	yB = LX ^ bn
	rR = 5
	j3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yB)>>(uint(n)%64))), rR))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yB), rR))
	yC = LY ^ bp
	j4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yC), dH))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yC)>>(uint(n)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j3 ^ j0&(j4^L)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j2&(j0^L) ^ j4
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j4&(j3^L) ^ j1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j3&(j1^L) ^ j2
	L2 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L3 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	L4 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	yD = L4 ^ bm
	rS = 20
	j5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yD), int32(19)))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yD)>>(uint(n)%64))), rS))
	L5 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	yE = L5 ^ bn
	j6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yE)>>(uint(n)%64))), ak))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yE), ak))
	L6 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	yF = L6 ^ bo
	j7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yF), rS))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yF)>>(uint(n)%64))), rL))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j5 ^ j6&(j7^L)
	yG = L3 ^ bq
	j8 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yG), int32(27)))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yG)>>(uint(n)%64))), dK))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j8 ^ j7&(j5^L)
	yH = L2 ^ bp
	j9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yH)>>(uint(n)%64))), dJ))<<(uint(n)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yH), dJ))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j5&(j8^L) ^ j9
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j6 ^ j8&(j9^L)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j9&(j6^L) ^ j7
	yI = *(*int64)(unsafe.Add(a, uint32(b)+192))
	yJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	L7 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	L8 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	L9 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Ma = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ka = yJ ^ (L7 ^ (L8 ^ (L9 ^ Ma)))
	yK = *(*int64)(unsafe.Add(a, uint32(b)))
	Mb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Mc = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Md = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Me = *(*int64)(unsafe.Add(a, uint32(b)+80))
	kb = yK ^ (Mb ^ (Mc ^ (Md ^ Me)))
	o = 32
	al = 1
	br = ka ^ (kb<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kb)>>(uint(o)%64))), al)))
	yL = yI ^ br
	dL = 7
	kc = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yL)>>(uint(o)%64))), dL))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yL), dL))
	yM = *(*int64)(unsafe.Add(a, uint32(b)+96))
	Mf = *(*int64)(unsafe.Add(a, uint32(b)+176))
	Mg = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Mh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Mi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	kd = yM ^ (Mf ^ (Mg ^ (Mh ^ Mi)))
	bs = kd<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kd)>>(uint(o)%64))), al)) ^ kb
	yN = *(*int64)(unsafe.Add(a, uint32(b)+48))
	yO = bs ^ yN
	cF = 22
	ke = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yO)>>(uint(o)%64))), cF))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yO), cF))
	Mj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Mk = *(*int64)(unsafe.Add(a, uint32(b)+112))
	Ml = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Mm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	kf = Mj ^ (Mk ^ (Ml ^ Mm)) ^ yI
	Mn = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Mo = *(*int64)(unsafe.Add(a, uint32(b)+128))
	Mp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Mq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	kg = Mn ^ (Mo ^ (Mp ^ Mq)) ^ yN
	bt = kf ^ (kg<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kg)>>(uint(o)%64))), al)))
	kh = bt ^ yK
	N = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = kc ^ ke&(kh^N)
	bu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ka)>>(uint(o)%64))), al)) | ka<<(uint(o)%64) ^ kg
	yP = yM ^ bu
	rT = 21
	ki = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yP), rT))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yP)>>(uint(o)%64))), cF))
	bv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kf)>>(uint(o)%64))), al)) | kf<<(uint(o)%64) ^ kd
	yQ = yJ ^ bv
	dM = 10
	kj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yQ), dM))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yQ)>>(uint(o)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ki ^ kc&(kj^N)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kj&(ki^N) ^ ke
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = kj ^ kh&(kc^N)
	rU = 3
	Mr = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Mr ^ ki&(ke^N) ^ kh
	Ms = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Mt = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Mu = *(*int64)(unsafe.Add(a, uint32(b)+128))
	yR = Mu ^ bs
	kk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yR), cF))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yR)>>(uint(o)%64))), int32(23)))
	Mv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	yS = Mv ^ bv
	dN = 14
	kl = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yS)>>(uint(o)%64))), dN))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yS), dN))
	Mw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	yT = Mw ^ bu
	dO = 31
	km = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yT), int32(30)))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yT)>>(uint(o)%64))), dO))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = kk ^ kl&(km^N)
	yU = Mt ^ bt
	kn = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yU), al))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yU)>>(uint(o)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = kn ^ km&(kk^N)
	yV = Ms ^ br
	ko = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yV)>>(uint(o)%64))), dM))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yV), dM))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = kk&(kn^N) ^ ko
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = km ^ ko&(kl^N)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = kn&(ko^N) ^ kl
	Mx = *(*int64)(unsafe.Add(a, uint32(b)+152))
	My = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Mz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	yW = Mz ^ bt
	rV = 9
	kp = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yW)>>(uint(o)%64))), rV))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yW), rV))
	MA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	yX = MA ^ bu
	kq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yX)>>(uint(o)%64))), rU))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yX), rU))
	MB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	yY = MB ^ bs
	kr = yY<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yY)>>(uint(o)%64))), al))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = kp ^ kq&(kr^N)
	yZ = Mx ^ br
	rW = 4
	ks = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(yZ)>>(uint(o)%64))), rW))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(yZ), rW))
	y0 = My ^ bv
	rX = 13
	kt = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y0), int32(12)))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y0)>>(uint(o)%64))), rX))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ks&(kt^N) ^ kq
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = kr&(kp^N) ^ ks
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = kp&(ks^N) ^ kt
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = kt&(kq^N) ^ kr
	MC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	MD = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ME = *(*int64)(unsafe.Add(a, uint32(b)+184))
	y1 = ME ^ bv
	dP = 28
	ku = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y1)>>(uint(o)%64))), dP))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y1), dP))
	MF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	y2 = MF ^ bt
	rY = 18
	kv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y2)>>(uint(o)%64))), rY))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y2), rY))
	MG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	y3 = MG ^ br
	kw = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y3), rX))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y3)>>(uint(o)%64))), dN))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = ku ^ kv&(kw^N)
	y4 = MC ^ bs
	rZ = 5
	kx = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y4)>>(uint(o)%64))), rZ))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y4), rZ))
	y5 = MD ^ bu
	ky = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y5), dL))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y5)>>(uint(o)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = kx ^ ku&(ky^N)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = kw&(ku^N) ^ ky
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = ky&(kx^N) ^ kv
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = kx&(kv^N) ^ kw
	MH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	MI = *(*int64)(unsafe.Add(a, uint32(b)+64))
	MJ = *(*int64)(unsafe.Add(a, uint32(b)+112))
	y6 = MJ ^ br
	r0 = 20
	kz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y6), int32(19)))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y6)>>(uint(o)%64))), r0))
	MK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	y7 = MK ^ bs
	kA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y7)>>(uint(o)%64))), al))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y7), al))
	ML = *(*int64)(unsafe.Add(a, uint32(b)+120))
	y8 = ML ^ bt
	kB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y8), r0))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y8)>>(uint(o)%64))), rT))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = kz ^ kA&(kB^N)
	y9 = MI ^ bv
	kC = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(y9), int32(27)))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(y9)>>(uint(o)%64))), dP))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = kC ^ kB&(kz^N)
	za = MH ^ bu
	kD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(za)>>(uint(o)%64))), dO))<<(uint(o)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(za), dO))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = kz&(kC^N) ^ kD
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = kA ^ kC&(kD^N)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = kD&(kA^N) ^ kB
	zb = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	zc = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	MM = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	MN = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	MO = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	MP = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	kE = zc ^ (MM ^ (MN ^ (MO ^ MP)))
	zd = *(*int64)(unsafe.Add(a, uint32(l0)))
	MQ = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	MR = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	MS = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	MT = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	kF = zd ^ (MQ ^ (MR ^ (MS ^ MT)))
	p = 32
	am = 1
	bw = kE ^ (kF<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kF)>>(uint(p)%64))), am)))
	ze = zb ^ bw
	dQ = 7
	kG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ze)>>(uint(p)%64))), dQ))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ze), dQ))
	zf = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	MU = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	MV = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	MW = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	MX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	kH = zf ^ (MU ^ (MV ^ (MW ^ MX)))
	bx = kH<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kH)>>(uint(p)%64))), am)) ^ kF
	zg = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	zh = bx ^ zg
	cG = 22
	kI = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zh)>>(uint(p)%64))), cG))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zh), cG))
	MY = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	MZ = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	M0 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	M1 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	kJ = MY ^ (MZ ^ (M0 ^ M1)) ^ zb
	M2 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	M3 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	M4 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	M5 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	kK = M2 ^ (M3 ^ (M4 ^ M5)) ^ zg
	by = kJ ^ (kK<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kK)>>(uint(p)%64))), am)))
	kL = by ^ zd
	O = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kG ^ kI&(kL^O)
	bz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kE)>>(uint(p)%64))), am)) | kE<<(uint(p)%64) ^ kK
	zi = zf ^ bz
	r1 = 21
	kM = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zi), r1))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zi)>>(uint(p)%64))), cG))
	bA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(kJ)>>(uint(p)%64))), am)) | kJ<<(uint(p)%64) ^ kH
	zj = zc ^ bA
	dR = 10
	kN = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zj), dR))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zj)>>(uint(p)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kM ^ kG&(kN^O)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kN&(kM^O) ^ kI
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kN ^ kL&(kG^O)
	r2 = 3
	M6 = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(b))) = M6 ^ kM&(kI^O) ^ kL
	M7 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	M8 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	M9 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	zk = M9 ^ bx
	kO = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zk), cG))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zk)>>(uint(p)%64))), int32(23)))
	Na = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	zl = Na ^ bA
	dS = 14
	kP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zl)>>(uint(p)%64))), dS))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zl), dS))
	Nb = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	zm = Nb ^ bz
	dT = 31
	kQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zm), int32(30)))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zm)>>(uint(p)%64))), dT))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kO ^ kP&(kQ^O)
	zn = M8 ^ by
	kR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zn), am))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zn)>>(uint(p)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kR ^ kQ&(kO^O)
	zo = M7 ^ bw
	kS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zo)>>(uint(p)%64))), dR))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zo), dR))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kO&(kR^O) ^ kS
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kQ ^ kS&(kP^O)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kR&(kS^O) ^ kP
	Nc = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Nd = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Ne = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	zp = Ne ^ by
	r3 = 9
	kT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zp)>>(uint(p)%64))), r3))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zp), r3))
	Nf = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	zq = Nf ^ bz
	kU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zq)>>(uint(p)%64))), r2))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zq), r2))
	Ng = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	zr = Ng ^ bx
	kV = zr<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zr)>>(uint(p)%64))), am))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kT ^ kU&(kV^O)
	zs = Nc ^ bw
	r4 = 4
	kW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zs)>>(uint(p)%64))), r4))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zs), r4))
	zt = Nd ^ bA
	r5 = 13
	kX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zt), int32(12)))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zt)>>(uint(p)%64))), r5))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kW&(kX^O) ^ kU
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kV&(kT^O) ^ kW
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kT&(kW^O) ^ kX
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kX&(kU^O) ^ kV
	Nh = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	Ni = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Nj = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	zu = Nj ^ bA
	dU = 28
	kY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zu)>>(uint(p)%64))), dU))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zu), dU))
	Nk = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	zv = Nk ^ by
	r6 = 18
	kZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zv)>>(uint(p)%64))), r6))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zv), r6))
	Nl = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	zw = Nl ^ bw
	k0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zw), r5))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zw)>>(uint(p)%64))), dS))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kY ^ kZ&(k0^O)
	zx = Nh ^ bx
	r7 = 5
	k1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zx)>>(uint(p)%64))), r7))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zx), r7))
	zy = Ni ^ bz
	k2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zy), dQ))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zy)>>(uint(p)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k1 ^ kY&(k2^O)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k0&(kY^O) ^ k2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k2&(k1^O) ^ kZ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k1&(kZ^O) ^ k0
	Nm = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Nn = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	No = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	zz = No ^ bw
	r8 = 20
	k3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zz), int32(19)))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zz)>>(uint(p)%64))), r8))
	Np = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	zA = Np ^ bx
	k4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zA)>>(uint(p)%64))), am))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zA), am))
	Nq = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	zB = Nq ^ by
	k5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zB), r8))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zB)>>(uint(p)%64))), r1))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k3 ^ k4&(k5^O)
	zC = Nn ^ bA
	k6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zC), int32(27)))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zC)>>(uint(p)%64))), dU))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k6 ^ k5&(k3^O)
	zD = Nm ^ bz
	k7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zD)>>(uint(p)%64))), dT))<<(uint(p)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zD), dT))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k3&(k6^O) ^ k7
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k4 ^ k6&(k7^O)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k7&(k4^O) ^ k5
	r9 = 13
	zE = *(*int64)(unsafe.Add(a, uint32(b)+192))
	zF = *(*int64)(unsafe.Add(a, uint32(b)+144))
	Nr = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Ns = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Nt = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Nu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	k8 = zF ^ (Nr ^ (Ns ^ (Nt ^ Nu)))
	zG = *(*int64)(unsafe.Add(a, uint32(b)))
	Nv = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Nw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Nx = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Ny = *(*int64)(unsafe.Add(a, uint32(b)+80))
	k9 = zG ^ (Nv ^ (Nw ^ (Nx ^ Ny)))
	q = 32
	an = 1
	bB = k8 ^ (k9<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(k9)>>(uint(q)%64))), an)))
	zH = zE ^ bB
	dV = 7
	la = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zH)>>(uint(q)%64))), dV))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zH), dV))
	zI = *(*int64)(unsafe.Add(a, uint32(b)+96))
	Nz = *(*int64)(unsafe.Add(a, uint32(b)+176))
	NA = *(*int64)(unsafe.Add(a, uint32(b)+136))
	NB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	NC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	lb = zI ^ (Nz ^ (NA ^ (NB ^ NC)))
	bC = lb<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lb)>>(uint(q)%64))), an)) ^ k9
	zJ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	zK = bC ^ zJ
	cH = 22
	lc = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zK)>>(uint(q)%64))), cH))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zK), cH))
	ND = *(*int64)(unsafe.Add(a, uint32(b)+152))
	NE = *(*int64)(unsafe.Add(a, uint32(b)+112))
	NF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	NG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ld = ND ^ (NE ^ (NF ^ NG)) ^ zE
	NH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	NI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	NJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	NK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	le = NH ^ (NI ^ (NJ ^ NK)) ^ zJ
	bD = ld ^ (le<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(le)>>(uint(q)%64))), an)))
	lf = bD ^ zG
	P = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = la ^ lc&(lf^P)
	bE = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(k8)>>(uint(q)%64))), an)) | k8<<(uint(q)%64) ^ le
	zL = zI ^ bE
	sa = 21
	lg = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zL), sa))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zL)>>(uint(q)%64))), cH))
	bF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ld)>>(uint(q)%64))), an)) | ld<<(uint(q)%64) ^ lb
	zM = zF ^ bF
	dW = 10
	lh = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zM), dW))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zM)>>(uint(q)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lg ^ la&(lh^P)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lh&(lg^P) ^ lc
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = lh ^ lf&(la^P)
	sb = 3
	NL = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = NL ^ lg&(lc^P) ^ lf
	NM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	NN = *(*int64)(unsafe.Add(a, uint32(b)+80))
	NO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	zN = NO ^ bC
	li = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zN), cH))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zN)>>(uint(q)%64))), int32(23)))
	NP = *(*int64)(unsafe.Add(a, uint32(b)+24))
	zO = NP ^ bF
	dX = 14
	lj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zO)>>(uint(q)%64))), dX))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zO), dX))
	NQ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	zP = NQ ^ bE
	dY = 31
	lk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zP), int32(30)))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zP)>>(uint(q)%64))), dY))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = li ^ lj&(lk^P)
	zQ = NN ^ bD
	ll = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zQ), an))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zQ)>>(uint(q)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ll ^ lk&(li^P)
	zR = NM ^ bB
	lm = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zR)>>(uint(q)%64))), dW))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zR), dW))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = li&(ll^P) ^ lm
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = lk ^ lm&(lj^P)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ll&(lm^P) ^ lj
	NR = *(*int64)(unsafe.Add(a, uint32(b)+152))
	NS = *(*int64)(unsafe.Add(a, uint32(b)+104))
	NT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	zS = NT ^ bD
	sc = 9
	ln = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zS)>>(uint(q)%64))), sc))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zS), sc))
	NU = *(*int64)(unsafe.Add(a, uint32(b)+56))
	zT = NU ^ bE
	lo = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zT)>>(uint(q)%64))), sb))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zT), sb))
	NV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	zU = NV ^ bC
	lp = zU<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zU)>>(uint(q)%64))), an))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = ln ^ lo&(lp^P)
	zV = NR ^ bB
	sd = 4
	lq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zV)>>(uint(q)%64))), sd))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zV), sd))
	zW = NS ^ bF
	lr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zW), int32(12)))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zW)>>(uint(q)%64))), r9))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = lq&(lr^P) ^ lo
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lp&(ln^P) ^ lq
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ln&(lq^P) ^ lr
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = lr&(lo^P) ^ lp
	NW = *(*int64)(unsafe.Add(a, uint32(b)+88))
	NX = *(*int64)(unsafe.Add(a, uint32(b)+136))
	NY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	zX = NY ^ bF
	dZ = 28
	ls = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zX)>>(uint(q)%64))), dZ))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zX), dZ))
	NZ = *(*int64)(unsafe.Add(a, uint32(b)+40))
	zY = NZ ^ bD
	se = 18
	lt = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zY)>>(uint(q)%64))), se))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zY), se))
	N0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	zZ = N0 ^ bB
	lu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(zZ), r9))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(zZ)>>(uint(q)%64))), dX))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = ls ^ lt&(lu^P)
	z0 = NW ^ bC
	sf = 5
	lv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z0)>>(uint(q)%64))), sf))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z0), sf))
	z1 = NX ^ bE
	lw = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z1), dV))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z1)>>(uint(q)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = lv ^ ls&(lw^P)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = lu&(ls^P) ^ lw
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = lw&(lv^P) ^ lt
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = lv&(lt^P) ^ lu
	N1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	N2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	N3 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	z2 = N3 ^ bB
	sg = 20
	lx = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z2), int32(19)))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z2)>>(uint(q)%64))), sg))
	N4 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	z3 = N4 ^ bC
	ly = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z3)>>(uint(q)%64))), an))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z3), an))
	N5 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	z4 = N5 ^ bD
	lz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z4), sg))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z4)>>(uint(q)%64))), sa))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = lx ^ ly&(lz^P)
	z5 = N2 ^ bF
	lA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z5), int32(27)))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z5)>>(uint(q)%64))), dZ))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = lA ^ lz&(lx^P)
	z6 = N1 ^ bE
	lB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(z6)>>(uint(q)%64))), dY))<<(uint(q)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(z6), dY))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = lx&(lA^P) ^ lB
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = ly ^ lA&(lB^P)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = lB&(ly^P) ^ lz
	d0 = 14
	z7 = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	z8 = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	N6 = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	N7 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	N8 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	N9 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	lC = z8 ^ (N6 ^ (N7 ^ (N8 ^ N9)))
	z9 = *(*int64)(unsafe.Add(a, uint32(l0)))
	Oa = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Ob = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Oc = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Od = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	lD = z9 ^ (Oa ^ (Ob ^ (Oc ^ Od)))
	r = 32
	ao = 1
	bG = lC ^ (lD<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lD)>>(uint(r)%64))), ao)))
	Aa = z7 ^ bG
	d1 = 7
	lE = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Aa)>>(uint(r)%64))), d1))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Aa), d1))
	Ab = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	Oe = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Of = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Og = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Oh = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	lF = Ab ^ (Oe ^ (Of ^ (Og ^ Oh)))
	bH = lF<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lF)>>(uint(r)%64))), ao)) ^ lD
	Ac = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	Ad = bH ^ Ac
	cI = 22
	lG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ad)>>(uint(r)%64))), cI))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ad), cI))
	Oi = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Oj = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Ok = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Ol = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	lH = Oi ^ (Oj ^ (Ok ^ Ol)) ^ z7
	Om = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	On = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	Oo = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Op = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	lI = Om ^ (On ^ (Oo ^ Op)) ^ Ac
	bI = lH ^ (lI<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lI)>>(uint(r)%64))), ao)))
	lJ = bI ^ z9
	Q = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = lE ^ lG&(lJ^Q)
	bJ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lC)>>(uint(r)%64))), ao)) | lC<<(uint(r)%64) ^ lI
	Ae = Ab ^ bJ
	sh = 21
	lK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ae), sh))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ae)>>(uint(r)%64))), cI))
	bK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(lH)>>(uint(r)%64))), ao)) | lH<<(uint(r)%64) ^ lF
	Af = z8 ^ bK
	d2 = 10
	lL = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Af), d2))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Af)>>(uint(r)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = lK ^ lE&(lL^Q)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = lL&(lK^Q) ^ lG
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = lL ^ lJ&(lE^Q)
	si = 3
	Oq = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(b))) = Oq ^ lK&(lG^Q) ^ lJ
	Or = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Os = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	Ot = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	Ag = Ot ^ bH
	lM = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ag), cI))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ag)>>(uint(r)%64))), int32(23)))
	Ou = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	Ah = Ou ^ bK
	lN = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ah)>>(uint(r)%64))), d0))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ah), d0))
	Ov = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Ai = Ov ^ bJ
	d3 = 31
	lO = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ai), int32(30)))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ai)>>(uint(r)%64))), d3))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lM ^ lN&(lO^Q)
	Aj = Os ^ bI
	lP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Aj), ao))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Aj)>>(uint(r)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = lP ^ lO&(lM^Q)
	Ak = Or ^ bG
	lQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ak)>>(uint(r)%64))), d2))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ak), d2))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = lM&(lP^Q) ^ lQ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = lO ^ lQ&(lN^Q)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = lP&(lQ^Q) ^ lN
	Ow = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Ox = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Oy = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Al = Oy ^ bI
	sj = 9
	lR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Al)>>(uint(r)%64))), sj))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Al), sj))
	Oz = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Am = Oz ^ bJ
	lS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Am)>>(uint(r)%64))), si))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Am), si))
	OA = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	An = OA ^ bH
	lT = An<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(An)>>(uint(r)%64))), ao))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lR ^ lS&(lT^Q)
	Ao = Ow ^ bG
	sk = 4
	lU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ao)>>(uint(r)%64))), sk))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ao), sk))
	Ap = Ox ^ bK
	sl = 13
	lV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ap), int32(12)))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ap)>>(uint(r)%64))), sl))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lU&(lV^Q) ^ lS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = lT&(lR^Q) ^ lU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = lR&(lU^Q) ^ lV
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = lV&(lS^Q) ^ lT
	OB = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	OC = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	OD = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Aq = OD ^ bK
	d4 = 28
	lW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Aq)>>(uint(r)%64))), d4))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Aq), d4))
	OE = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Ar = OE ^ bI
	sm = 18
	lX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ar)>>(uint(r)%64))), sm))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ar), sm))
	OF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	As = OF ^ bG
	lY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(As), sl))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(As)>>(uint(r)%64))), d0))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lW ^ lX&(lY^Q)
	At = OB ^ bH
	sn = 5
	lZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(At)>>(uint(r)%64))), sn))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(At), sn))
	Au = OC ^ bJ
	l1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Au), d1))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Au)>>(uint(r)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lZ ^ lW&(l1^Q)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lY&(lW^Q) ^ l1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l1&(lZ^Q) ^ lX
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lZ&(lX^Q) ^ lY
	OG = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	OH = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	OI = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Av = OI ^ bG
	so = 20
	l2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Av), int32(19)))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Av)>>(uint(r)%64))), so))
	OJ = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Aw = OJ ^ bH
	l3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Aw)>>(uint(r)%64))), ao))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Aw), ao))
	OK = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Ax = OK ^ bI
	l4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ax), so))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ax)>>(uint(r)%64))), sh))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l2 ^ l3&(l4^Q)
	Ay = OH ^ bK
	l5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ay), int32(27)))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ay)>>(uint(r)%64))), d4))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l5 ^ l4&(l2^Q)
	Az = OG ^ bJ
	l6 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Az)>>(uint(r)%64))), d3))<<(uint(r)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Az), d3))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l2&(l5^Q) ^ l6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l3 ^ l5&(l6^Q)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l6&(l3^Q) ^ l4
	AA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	AB = *(*int64)(unsafe.Add(a, uint32(b)+144))
	OL = *(*int64)(unsafe.Add(a, uint32(b)+184))
	OM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	ON = *(*int64)(unsafe.Add(a, uint32(b)+64))
	OO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	l7 = AB ^ (OL ^ (OM ^ (ON ^ OO)))
	AC = *(*int64)(unsafe.Add(a, uint32(b)))
	OP = *(*int64)(unsafe.Add(a, uint32(b)+160))
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	OR = *(*int64)(unsafe.Add(a, uint32(b)+40))
	OS = *(*int64)(unsafe.Add(a, uint32(b)+80))
	l8 = AC ^ (OP ^ (OQ ^ (OR ^ OS)))
	s = 32
	ap = 1
	bL = l7 ^ (l8<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(l8)>>(uint(s)%64))), ap)))
	AD = AA ^ bL
	d5 = 7
	l9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AD)>>(uint(s)%64))), d5))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AD), d5))
	AE = *(*int64)(unsafe.Add(a, uint32(b)+96))
	OT = *(*int64)(unsafe.Add(a, uint32(b)+176))
	OU = *(*int64)(unsafe.Add(a, uint32(b)+136))
	OV = *(*int64)(unsafe.Add(a, uint32(b)+56))
	OW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ma = AE ^ (OT ^ (OU ^ (OV ^ OW)))
	bM = ma<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ma)>>(uint(s)%64))), ap)) ^ l8
	AF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	AG = bM ^ AF
	cJ = 22
	mb = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AG)>>(uint(s)%64))), cJ))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AG), cJ))
	OX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	OY = *(*int64)(unsafe.Add(a, uint32(b)+112))
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+72))
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	mc = OX ^ (OY ^ (OZ ^ O0)) ^ AA
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	md = O1 ^ (O2 ^ (O3 ^ O4)) ^ AF
	bN = mc ^ (md<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(md)>>(uint(s)%64))), ap)))
	me = bN ^ AC
	R = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l9 ^ mb&(me^R)
	bO = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(l7)>>(uint(s)%64))), ap)) | l7<<(uint(s)%64) ^ md
	AH = AE ^ bO
	sp = 21
	mf = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AH), sp))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AH)>>(uint(s)%64))), cJ))
	bP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mc)>>(uint(s)%64))), ap)) | mc<<(uint(s)%64) ^ ma
	AI = AB ^ bP
	d6 = 10
	mg = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AI), d6))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AI)>>(uint(s)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = mf ^ l9&(mg^R)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = mg&(mf^R) ^ mb
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = mg ^ me&(l9^R)
	sq = 3
	O5 = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O5 ^ mf&(mb^R) ^ me
	O6 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	O7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	O8 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	AJ = O8 ^ bM
	mh = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AJ), cJ))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AJ)>>(uint(s)%64))), int32(23)))
	O9 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	AK = O9 ^ bP
	d7 = 14
	mi = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AK)>>(uint(s)%64))), d7))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AK), d7))
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	AL = Pa ^ bO
	d8 = 31
	mj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AL), int32(30)))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AL)>>(uint(s)%64))), d8))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = mh ^ mi&(mj^R)
	AM = O7 ^ bN
	mk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AM), ap))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AM)>>(uint(s)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = mk ^ mj&(mh^R)
	AN = O6 ^ bL
	ml = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AN)>>(uint(s)%64))), d6))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AN), d6))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = mh&(mk^R) ^ ml
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = mj ^ ml&(mi^R)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = mk&(ml^R) ^ mi
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+160))
	AO = Pd ^ bN
	sr = 9
	mm = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AO)>>(uint(s)%64))), sr))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AO), sr))
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+56))
	AP = Pe ^ bO
	mn = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AP)>>(uint(s)%64))), sq))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AP), sq))
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+8))
	AQ = Pf ^ bM
	mo = AQ<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AQ)>>(uint(s)%64))), ap))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = mm ^ mn&(mo^R)
	AR = Pb ^ bL
	ss = 4
	mp = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AR)>>(uint(s)%64))), ss))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AR), ss))
	AS = Pc ^ bP
	st = 13
	mq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AS), int32(12)))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AS)>>(uint(s)%64))), st))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = mp&(mq^R) ^ mn
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = mo&(mm^R) ^ mp
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = mm&(mp^R) ^ mq
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = mq&(mn^R) ^ mo
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+88))
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+184))
	AT = Pi ^ bP
	d9 = 28
	mr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AT)>>(uint(s)%64))), d9))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AT), d9))
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	AU = Pj ^ bN
	su = 18
	ms = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AU)>>(uint(s)%64))), su))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AU), su))
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	AV = Pk ^ bL
	mt = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AV), st))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AV)>>(uint(s)%64))), d7))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = mr ^ ms&(mt^R)
	AW = Pg ^ bM
	sv = 5
	mu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AW)>>(uint(s)%64))), sv))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AW), sv))
	AX = Ph ^ bO
	mv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AX), d5))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AX)>>(uint(s)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = mu ^ mr&(mv^R)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = mt&(mr^R) ^ mv
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = mv&(mu^R) ^ ms
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = mu&(ms^R) ^ mt
	Pl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Pm = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Pn = *(*int64)(unsafe.Add(a, uint32(b)+112))
	AY = Pn ^ bL
	sw = 20
	mw = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AY), int32(19)))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AY)>>(uint(s)%64))), sw))
	Po = *(*int64)(unsafe.Add(a, uint32(b)+168))
	AZ = Po ^ bM
	mx = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(AZ)>>(uint(s)%64))), ap))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(AZ), ap))
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+120))
	A0 = Pp ^ bN
	my = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A0), sw))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A0)>>(uint(s)%64))), sp))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = mw ^ mx&(my^R)
	A1 = Pm ^ bP
	mz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A1), int32(27)))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A1)>>(uint(s)%64))), d9))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = mz ^ my&(mw^R)
	A2 = Pl ^ bO
	mA = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A2)>>(uint(s)%64))), d8))<<(uint(s)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A2), d8))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = mw&(mz^R) ^ mA
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = mx ^ mz&(mA^R)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = mA&(mx^R) ^ my
	A3 = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	A4 = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	Pq = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Pr = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Ps = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Pt = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	mB = A4 ^ (Pq ^ (Pr ^ (Ps ^ Pt)))
	A5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	Pu = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Pv = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Pw = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Px = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	mC = A5 ^ (Pu ^ (Pv ^ (Pw ^ Px)))
	t = 32
	aq = 1
	bQ = mB ^ (mC<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mC)>>(uint(t)%64))), aq)))
	A6 = A3 ^ bQ
	ea = 7
	mD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A6)>>(uint(t)%64))), ea))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A6), ea))
	A7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	Py = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Pz = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	PA = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	PB = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	mE = A7 ^ (Py ^ (Pz ^ (PA ^ PB)))
	bR = mE<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mE)>>(uint(t)%64))), aq)) ^ mC
	A8 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	A9 = bR ^ A8
	cK = 22
	mF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(A9)>>(uint(t)%64))), cK))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(A9), cK))
	PC = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	PD = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	PE = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	PF = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	mG = PC ^ (PD ^ (PE ^ PF)) ^ A3
	PG = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	PH = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	PI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	PJ = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	mH = PG ^ (PH ^ (PI ^ PJ)) ^ A8
	bS = mG ^ (mH<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mH)>>(uint(t)%64))), aq)))
	mI = bS ^ A5
	S = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mD ^ mF&(mI^S)
	bT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mB)>>(uint(t)%64))), aq)) | mB<<(uint(t)%64) ^ mH
	Ba = A7 ^ bT
	sx = 21
	mJ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ba), sx))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ba)>>(uint(t)%64))), cK))
	bU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(mG)>>(uint(t)%64))), aq)) | mG<<(uint(t)%64) ^ mE
	Bb = A4 ^ bU
	eb = 10
	mK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bb), eb))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bb)>>(uint(t)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = mJ ^ mD&(mK^S)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = mK&(mJ^S) ^ mF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = mK ^ mI&(mD^S)
	sy = 3
	PK = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(b))) = PK ^ mJ&(mF^S) ^ mI
	PL = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	PM = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	PN = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	Bc = PN ^ bR
	mL = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bc), cK))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bc)>>(uint(t)%64))), int32(23)))
	PO = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	Bd = PO ^ bU
	ec = 14
	mM = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bd)>>(uint(t)%64))), ec))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bd), ec))
	PP = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Be = PP ^ bT
	ed = 31
	mN = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Be), int32(30)))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Be)>>(uint(t)%64))), ed))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mL ^ mM&(mN^S)
	Bf = PM ^ bS
	mO = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bf), aq))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bf)>>(uint(t)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = mO ^ mN&(mL^S)
	Bg = PL ^ bQ
	mP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bg)>>(uint(t)%64))), eb))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bg), eb))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mL&(mO^S) ^ mP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mN ^ mP&(mM^S)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mO&(mP^S) ^ mM
	PQ = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	PR = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	PS = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Bh = PS ^ bS
	sz = 9
	mQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bh)>>(uint(t)%64))), sz))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bh), sz))
	PT = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Bi = PT ^ bT
	mR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bi)>>(uint(t)%64))), sy))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bi), sy))
	PU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Bj = PU ^ bR
	mS = Bj<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bj)>>(uint(t)%64))), aq))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mQ ^ mR&(mS^S)
	Bk = PQ ^ bQ
	sA = 4
	mT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bk)>>(uint(t)%64))), sA))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bk), sA))
	Bl = PR ^ bU
	sB = 13
	mU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bl), int32(12)))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bl)>>(uint(t)%64))), sB))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mT&(mU^S) ^ mR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mS&(mQ^S) ^ mT
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mQ&(mT^S) ^ mU
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mU&(mR^S) ^ mS
	PV = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	PW = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	PX = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Bm = PX ^ bU
	ee = 28
	mV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bm)>>(uint(t)%64))), ee))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bm), ee))
	PY = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Bn = PY ^ bS
	sC = 18
	mW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bn)>>(uint(t)%64))), sC))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bn), sC))
	PZ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	Bo = PZ ^ bQ
	mX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bo), sB))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bo)>>(uint(t)%64))), ec))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mV ^ mW&(mX^S)
	Bp = PV ^ bR
	sD = 5
	mY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bp)>>(uint(t)%64))), sD))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bp), sD))
	Bq = PW ^ bT
	mZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bq), ea))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bq)>>(uint(t)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mY ^ mV&(mZ^S)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mX&(mV^S) ^ mZ
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mZ&(mY^S) ^ mW
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mY&(mW^S) ^ mX
	P0 = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	P1 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	P2 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Br = P2 ^ bQ
	sE = 20
	m0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Br), int32(19)))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Br)>>(uint(t)%64))), sE))
	P3 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Bs = P3 ^ bR
	m1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bs)>>(uint(t)%64))), aq))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bs), aq))
	P4 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Bt = P4 ^ bS
	m2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bt), sE))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bt)>>(uint(t)%64))), sx))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = m0 ^ m1&(m2^S)
	Bu = P1 ^ bU
	m3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bu), int32(27)))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bu)>>(uint(t)%64))), ee))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = m3 ^ m2&(m0^S)
	Bv = P0 ^ bT
	m4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bv)>>(uint(t)%64))), ed))<<(uint(t)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bv), ed))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = m0&(m3^S) ^ m4
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = m1 ^ m3&(m4^S)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = m4&(m1^S) ^ m2
	Bw = *(*int64)(unsafe.Add(a, uint32(b)+192))
	Bx = *(*int64)(unsafe.Add(a, uint32(b)+144))
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	P8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	m5 = Bx ^ (P5 ^ (P6 ^ (P7 ^ P8)))
	By = *(*int64)(unsafe.Add(a, uint32(b)))
	P9 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Qa = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Qb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Qc = *(*int64)(unsafe.Add(a, uint32(b)+80))
	m6 = By ^ (P9 ^ (Qa ^ (Qb ^ Qc)))
	u = 32
	ar = 1
	bV = m5 ^ (m6<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(m6)>>(uint(u)%64))), ar)))
	Bz = Bw ^ bV
	ef = 7
	m7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Bz)>>(uint(u)%64))), ef))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Bz), ef))
	BA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	Qd = *(*int64)(unsafe.Add(a, uint32(b)+176))
	Qe = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Qf = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Qg = *(*int64)(unsafe.Add(a, uint32(b)+16))
	m8 = BA ^ (Qd ^ (Qe ^ (Qf ^ Qg)))
	bW = m8<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(m8)>>(uint(u)%64))), ar)) ^ m6
	BB = *(*int64)(unsafe.Add(a, uint32(b)+48))
	BC = bW ^ BB
	cL = 22
	m9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BC)>>(uint(u)%64))), cL))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BC), cL))
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Qi = *(*int64)(unsafe.Add(a, uint32(b)+112))
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	na = Qh ^ (Qi ^ (Qj ^ Qk)) ^ Bw
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+128))
	Qn = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+88))
	nb = Ql ^ (Qm ^ (Qn ^ Qo)) ^ BB
	bX = na ^ (nb<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nb)>>(uint(u)%64))), ar)))
	nc = bX ^ By
	T = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = m7 ^ m9&(nc^T)
	bY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(m5)>>(uint(u)%64))), ar)) | m5<<(uint(u)%64) ^ nb
	BD = BA ^ bY
	sF = 21
	nd = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BD), sF))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BD)>>(uint(u)%64))), cL))
	bZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(na)>>(uint(u)%64))), ar)) | na<<(uint(u)%64) ^ m8
	BE = Bx ^ bZ
	eg = 10
	ne = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BE), eg))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BE)>>(uint(u)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = nd ^ m7&(ne^T)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ne&(nd^T) ^ m9
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ne ^ nc&(m7^T)
	sG = 3
	Qp = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qp ^ nd&(m9^T) ^ nc
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+128))
	BF = Qs ^ bW
	nf = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BF), cL))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BF)>>(uint(u)%64))), int32(23)))
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+24))
	BG = Qt ^ bZ
	eh = 14
	ng = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BG)>>(uint(u)%64))), eh))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BG), eh))
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+176))
	BH = Qu ^ bY
	ei = 31
	nh = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BH), int32(30)))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BH)>>(uint(u)%64))), ei))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = nf ^ ng&(nh^T)
	BI = Qr ^ bX
	ni = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BI), ar))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BI)>>(uint(u)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ni ^ nh&(nf^T)
	BJ = Qq ^ bV
	nj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BJ)>>(uint(u)%64))), eg))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BJ), eg))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = nf&(ni^T) ^ nj
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = nh ^ nj&(ng^T)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = ni&(nj^T) ^ ng
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+160))
	BK = Qx ^ bX
	sH = 9
	nk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BK)>>(uint(u)%64))), sH))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BK), sH))
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	BL = Qy ^ bY
	nl = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BL)>>(uint(u)%64))), sG))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BL), sG))
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+8))
	BM = Qz ^ bW
	nm = BM<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BM)>>(uint(u)%64))), ar))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = nk ^ nl&(nm^T)
	BN = Qv ^ bV
	sI = 4
	nn = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BN)>>(uint(u)%64))), sI))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BN), sI))
	BO = Qw ^ bZ
	sJ = 13
	no = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BO), int32(12)))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BO)>>(uint(u)%64))), sJ))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = nn&(no^T) ^ nl
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = nm&(nk^T) ^ nn
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = nk&(nn^T) ^ no
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = no&(nl^T) ^ nm
	QA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	QB = *(*int64)(unsafe.Add(a, uint32(b)+136))
	QC = *(*int64)(unsafe.Add(a, uint32(b)+184))
	BP = QC ^ bZ
	ej = 28
	np = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BP)>>(uint(u)%64))), ej))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BP), ej))
	QD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	BQ = QD ^ bX
	sK = 18
	nq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BQ)>>(uint(u)%64))), sK))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BQ), sK))
	QE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	BR = QE ^ bV
	nr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BR), sJ))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BR)>>(uint(u)%64))), eh))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = np ^ nq&(nr^T)
	BS = QA ^ bW
	sL = 5
	ns = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BS)>>(uint(u)%64))), sL))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BS), sL))
	BT = QB ^ bY
	nt = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BT), ef))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BT)>>(uint(u)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = ns ^ np&(nt^T)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = nr&(np^T) ^ nt
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = nt&(ns^T) ^ nq
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = ns&(nq^T) ^ nr
	QF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	QG = *(*int64)(unsafe.Add(a, uint32(b)+64))
	QH = *(*int64)(unsafe.Add(a, uint32(b)+112))
	BU = QH ^ bV
	sM = 20
	nu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BU), int32(19)))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BU)>>(uint(u)%64))), sM))
	QI = *(*int64)(unsafe.Add(a, uint32(b)+168))
	BV = QI ^ bW
	nv = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BV)>>(uint(u)%64))), ar))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BV), ar))
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	BW = QJ ^ bX
	nw = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BW), sM))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BW)>>(uint(u)%64))), sF))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = nu ^ nv&(nw^T)
	BX = QG ^ bZ
	nx = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BX), int32(27)))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BX)>>(uint(u)%64))), ej))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = nx ^ nw&(nu^T)
	BY = QF ^ bY
	ny = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(BY)>>(uint(u)%64))), ei))<<(uint(u)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(BY), ei))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = nu&(nx^T) ^ ny
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = nv ^ nx&(ny^T)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = ny&(nv^T) ^ nw
	sN = 18
	BZ = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	B0 = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	QK = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	QL = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	QM = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	QN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	nz = B0 ^ (QK ^ (QL ^ (QM ^ QN)))
	B1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	QO = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	QP = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	QQ = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	QR = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	nA = B1 ^ (QO ^ (QP ^ (QQ ^ QR)))
	v = 32
	as = 1
	b0 = nz ^ (nA<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nA)>>(uint(v)%64))), as)))
	B2 = BZ ^ b0
	ek = 7
	nB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B2)>>(uint(v)%64))), ek))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B2), ek))
	B3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	QS = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	QT = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	QU = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	QV = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	nC = B3 ^ (QS ^ (QT ^ (QU ^ QV)))
	b1 = nC<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nC)>>(uint(v)%64))), as)) ^ nA
	B4 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	B5 = b1 ^ B4
	cM = 22
	nD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B5)>>(uint(v)%64))), cM))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B5), cM))
	QW = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	QX = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	QY = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	QZ = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	nE = QW ^ (QX ^ (QY ^ QZ)) ^ BZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Q1 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	Q2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Q3 = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	nF = Q0 ^ (Q1 ^ (Q2 ^ Q3)) ^ B4
	b2 = nE ^ (nF<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nF)>>(uint(v)%64))), as)))
	nG = b2 ^ B1
	U = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = nB ^ nD&(nG^U)
	b3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nz)>>(uint(v)%64))), as)) | nz<<(uint(v)%64) ^ nF
	B6 = B3 ^ b3
	sO = 21
	nH = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B6), sO))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B6)>>(uint(v)%64))), cM))
	b4 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(nE)>>(uint(v)%64))), as)) | nE<<(uint(v)%64) ^ nC
	B7 = B0 ^ b4
	el = 10
	nI = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B7), el))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B7)>>(uint(v)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = nH ^ nB&(nI^U)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = nI&(nH^U) ^ nD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = nI ^ nG&(nB^U)
	sP = 3
	Q4 = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q4 ^ nH&(nD^U) ^ nG
	Q5 = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Q6 = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	Q7 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	B8 = Q7 ^ b1
	nJ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B8), cM))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B8)>>(uint(v)%64))), int32(23)))
	Q8 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	B9 = Q8 ^ b4
	em = 14
	nK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(B9)>>(uint(v)%64))), em))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(B9), em))
	Q9 = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Ca = Q9 ^ b3
	en = 31
	nL = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ca), int32(30)))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ca)>>(uint(v)%64))), en))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nJ ^ nK&(nL^U)
	Cb = Q6 ^ b2
	nM = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cb), as))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cb)>>(uint(v)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nM ^ nL&(nJ^U)
	Cc = Q5 ^ b0
	nN = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cc)>>(uint(v)%64))), el))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cc), el))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nJ&(nM^U) ^ nN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nL ^ nN&(nK^U)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = nM&(nN^U) ^ nK
	Ra = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Rb = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Rc = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Cd = Rc ^ b2
	sQ = 9
	nO = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cd)>>(uint(v)%64))), sQ))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cd), sQ))
	Rd = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Ce = Rd ^ b3
	nP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ce)>>(uint(v)%64))), sP))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ce), sP))
	Re = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Cf = Re ^ b1
	nQ = Cf<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cf)>>(uint(v)%64))), as))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nO ^ nP&(nQ^U)
	Cg = Ra ^ b0
	sR = 4
	nR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cg)>>(uint(v)%64))), sR))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cg), sR))
	Ch = Rb ^ b4
	sS = 13
	nS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ch), int32(12)))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ch)>>(uint(v)%64))), sS))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nR&(nS^U) ^ nP
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = nQ&(nO^U) ^ nR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = nO&(nR^U) ^ nS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = nS&(nP^U) ^ nQ
	Rf = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	Rg = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Rh = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Ci = Rh ^ b4
	eo = 28
	nT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ci)>>(uint(v)%64))), eo))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ci), eo))
	Ri = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Cj = Ri ^ b2
	nU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cj)>>(uint(v)%64))), sN))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cj), sN))
	Rj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	Ck = Rj ^ b0
	nV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ck), sS))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ck)>>(uint(v)%64))), em))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = nT ^ nU&(nV^U)
	Cl = Rf ^ b1
	sT = 5
	nW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cl)>>(uint(v)%64))), sT))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cl), sT))
	Cm = Rg ^ b3
	nX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cm), ek))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cm)>>(uint(v)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nW ^ nT&(nX^U)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nV&(nT^U) ^ nX
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nX&(nW^U) ^ nU
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nW&(nU^U) ^ nV
	Rk = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	Rl = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Rm = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Cn = Rm ^ b0
	sU = 20
	nY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cn), int32(19)))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cn)>>(uint(v)%64))), sU))
	Rn = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Co = Rn ^ b1
	nZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Co)>>(uint(v)%64))), as))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Co), as))
	Ro = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Cp = Ro ^ b2
	n0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cp), sU))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cp)>>(uint(v)%64))), sO))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = nY ^ nZ&(n0^U)
	Cq = Rl ^ b4
	n1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cq), int32(27)))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cq)>>(uint(v)%64))), eo))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n1 ^ n0&(nY^U)
	Cr = Rk ^ b3
	n2 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cr)>>(uint(v)%64))), en))<<(uint(v)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cr), en))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = nY&(n1^U) ^ n2
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = nZ ^ n1&(n2^U)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n2&(nZ^U) ^ n0
	Cs = *(*int64)(unsafe.Add(a, uint32(b)+192))
	Ct = *(*int64)(unsafe.Add(a, uint32(b)+144))
	Rp = *(*int64)(unsafe.Add(a, uint32(b)+184))
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	n3 = Ct ^ (Rp ^ (Rq ^ (Rr ^ Rs)))
	Cu = *(*int64)(unsafe.Add(a, uint32(b)))
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Rw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	n4 = Cu ^ (Rt ^ (Ru ^ (Rv ^ Rw)))
	w = 32
	at = 1
	b5 = n3 ^ (n4<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n4)>>(uint(w)%64))), at)))
	Cv = Cs ^ b5
	ep = 7
	n5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cv)>>(uint(w)%64))), ep))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cv), ep))
	Cw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	Rx = *(*int64)(unsafe.Add(a, uint32(b)+176))
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+56))
	RA = *(*int64)(unsafe.Add(a, uint32(b)+16))
	n6 = Cw ^ (Rx ^ (Ry ^ (Rz ^ RA)))
	b6 = n6<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n6)>>(uint(w)%64))), at)) ^ n4
	Cx = *(*int64)(unsafe.Add(a, uint32(b)+48))
	Cy = b6 ^ Cx
	cN = 22
	n7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cy)>>(uint(w)%64))), cN))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cy), cN))
	RB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	RC = *(*int64)(unsafe.Add(a, uint32(b)+112))
	RD = *(*int64)(unsafe.Add(a, uint32(b)+72))
	RE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	n8 = RB ^ (RC ^ (RD ^ RE)) ^ Cs
	RF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	RG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	RH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	RI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	n9 = RF ^ (RG ^ (RH ^ RI)) ^ Cx
	b7 = n8 ^ (n9<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n9)>>(uint(w)%64))), at)))
	oa = b7 ^ Cu
	V = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n5 ^ n7&(oa^V)
	b8 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n3)>>(uint(w)%64))), at)) | n3<<(uint(w)%64) ^ n9
	Cz = Cw ^ b8
	sV = 21
	ob = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Cz), sV))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Cz)>>(uint(w)%64))), cN))
	b9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(n8)>>(uint(w)%64))), at)) | n8<<(uint(w)%64) ^ n6
	CA = Ct ^ b9
	eq = 10
	oc = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CA), eq))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CA)>>(uint(w)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ob ^ n5&(oc^V)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = oc&(ob^V) ^ n7
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oc ^ oa&(n5^V)
	sW = 3
	RJ = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = RJ ^ ob&(n7^V) ^ oa
	RK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	RL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	RM = *(*int64)(unsafe.Add(a, uint32(b)+128))
	CB = RM ^ b6
	od = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CB), cN))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CB)>>(uint(w)%64))), int32(23)))
	RN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	CC = RN ^ b9
	er = 14
	oe = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CC)>>(uint(w)%64))), er))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CC), er))
	RO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	CD = RO ^ b8
	es = 31
	of = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CD), int32(30)))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CD)>>(uint(w)%64))), es))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = od ^ oe&(of^V)
	CE = RL ^ b7
	og = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CE), at))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CE)>>(uint(w)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = og ^ of&(od^V)
	CF = RK ^ b5
	oh = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CF)>>(uint(w)%64))), eq))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CF), eq))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = od&(og^V) ^ oh
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = of ^ oh&(oe^V)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = og&(oh^V) ^ oe
	RP = *(*int64)(unsafe.Add(a, uint32(b)+152))
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+104))
	RR = *(*int64)(unsafe.Add(a, uint32(b)+160))
	CG = RR ^ b7
	sX = 9
	oi = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CG)>>(uint(w)%64))), sX))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CG), sX))
	RS = *(*int64)(unsafe.Add(a, uint32(b)+56))
	CH = RS ^ b8
	oj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CH)>>(uint(w)%64))), sW))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CH), sW))
	RT = *(*int64)(unsafe.Add(a, uint32(b)+8))
	CI = RT ^ b6
	ok = CI<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CI)>>(uint(w)%64))), at))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = oi ^ oj&(ok^V)
	CJ = RP ^ b5
	sY = 4
	ol = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CJ)>>(uint(w)%64))), sY))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CJ), sY))
	CK = RQ ^ b9
	sZ = 13
	om = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CK), int32(12)))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CK)>>(uint(w)%64))), sZ))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = ol&(om^V) ^ oj
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = ok&(oi^V) ^ ol
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = oi&(ol^V) ^ om
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = om&(oj^V) ^ ok
	RU = *(*int64)(unsafe.Add(a, uint32(b)+88))
	RV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	RW = *(*int64)(unsafe.Add(a, uint32(b)+184))
	CL = RW ^ b9
	et = 28
	on = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CL)>>(uint(w)%64))), et))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CL), et))
	RX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	CM = RX ^ b7
	s0 = 18
	oo = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CM)>>(uint(w)%64))), s0))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CM), s0))
	RY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	CN = RY ^ b5
	op = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CN), sZ))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CN)>>(uint(w)%64))), er))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = on ^ oo&(op^V)
	CO = RU ^ b6
	s1 = 5
	oq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CO)>>(uint(w)%64))), s1))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CO), s1))
	CP = RV ^ b8
	or = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CP), ep))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CP)>>(uint(w)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = oq ^ on&(or^V)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = op&(on^V) ^ or
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = or&(oq^V) ^ oo
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = oq&(oo^V) ^ op
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	R1 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	CQ = R1 ^ b5
	s2 = 20
	os = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CQ), int32(19)))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CQ)>>(uint(w)%64))), s2))
	R2 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	CR = R2 ^ b6
	ot = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CR)>>(uint(w)%64))), at))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CR), at))
	R3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	CS = R3 ^ b7
	ou = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CS), s2))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CS)>>(uint(w)%64))), sV))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = os ^ ot&(ou^V)
	CT = R0 ^ b9
	ov = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CT), int32(27)))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CT)>>(uint(w)%64))), et))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = ov ^ ou&(os^V)
	CU = RZ ^ b8
	ow = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CU)>>(uint(w)%64))), es))<<(uint(w)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CU), es))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = os&(ov^V) ^ ow
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = ot ^ ov&(ow^V)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = ow&(ot^V) ^ ou
	s3 = 20
	CV = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	CW = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	R4 = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	R5 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	R6 = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	R7 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	ox = CW ^ (R4 ^ (R5 ^ (R6 ^ R7)))
	CX = *(*int64)(unsafe.Add(a, uint32(l0)))
	R8 = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	R9 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Sa = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Sb = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	oy = CX ^ (R8 ^ (R9 ^ (Sa ^ Sb)))
	x = 32
	au = 1
	ca = ox ^ (oy<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(oy)>>(uint(x)%64))), au)))
	CY = CV ^ ca
	eu = 7
	oz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(CY)>>(uint(x)%64))), eu))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(CY), eu))
	CZ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	Sc = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Sd = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Se = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Sf = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	oA = CZ ^ (Sc ^ (Sd ^ (Se ^ Sf)))
	cb = oA<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(oA)>>(uint(x)%64))), au)) ^ oy
	C0 = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	C1 = cb ^ C0
	cO = 22
	oB = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C1)>>(uint(x)%64))), cO))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C1), cO))
	Sg = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Sh = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Si = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Sj = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	oC = Sg ^ (Sh ^ (Si ^ Sj)) ^ CV
	Sk = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Sl = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	Sm = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Sn = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	oD = Sk ^ (Sl ^ (Sm ^ Sn)) ^ C0
	cc = oC ^ (oD<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(oD)>>(uint(x)%64))), au)))
	oE = cc ^ CX
	W = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = oz ^ oB&(oE^W)
	cd = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ox)>>(uint(x)%64))), au)) | ox<<(uint(x)%64) ^ oD
	C2 = CZ ^ cd
	s4 = 21
	oF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C2), s4))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C2)>>(uint(x)%64))), cO))
	ce = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(oC)>>(uint(x)%64))), au)) | oC<<(uint(x)%64) ^ oA
	C3 = CW ^ ce
	ev = 10
	oG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C3), ev))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C3)>>(uint(x)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = oF ^ oz&(oG^W)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = oG&(oF^W) ^ oB
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = oG ^ oE&(oz^W)
	s5 = 3
	So = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b))) = So ^ oF&(oB^W) ^ oE
	Sp = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	Sq = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	Sr = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	C4 = Sr ^ cb
	oH = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C4), cO))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C4)>>(uint(x)%64))), int32(23)))
	Ss = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	C5 = Ss ^ ce
	ew = 14
	oI = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C5)>>(uint(x)%64))), ew))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C5), ew))
	St = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	C6 = St ^ cd
	ex = 31
	oJ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C6), int32(30)))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C6)>>(uint(x)%64))), ex))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oH ^ oI&(oJ^W)
	C7 = Sq ^ cc
	oK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C7), au))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C7)>>(uint(x)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oK ^ oJ&(oH^W)
	C8 = Sp ^ ca
	oL = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C8)>>(uint(x)%64))), ev))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C8), ev))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oH&(oK^W) ^ oL
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oJ ^ oL&(oI^W)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oK&(oL^W) ^ oI
	Su = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	Sv = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Sw = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	C9 = Sw ^ cc
	s6 = 9
	oM = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(C9)>>(uint(x)%64))), s6))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(C9), s6))
	Sx = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Da = Sx ^ cd
	oN = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Da)>>(uint(x)%64))), s5))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Da), s5))
	Sy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	Db = Sy ^ cb
	oO = Db<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Db)>>(uint(x)%64))), au))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oM ^ oN&(oO^W)
	Dc = Su ^ ca
	s7 = 4
	oP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dc)>>(uint(x)%64))), s7))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dc), s7))
	Dd = Sv ^ ce
	s8 = 13
	oQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dd), int32(12)))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dd)>>(uint(x)%64))), s8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oP&(oQ^W) ^ oN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oO&(oM^W) ^ oP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oM&(oP^W) ^ oQ
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oQ&(oN^W) ^ oO
	Sz = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	SA = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	SB = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	De = SB ^ ce
	ey = 28
	oR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(De)>>(uint(x)%64))), ey))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(De), ey))
	SC = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Df = SC ^ cc
	s9 = 18
	oS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Df)>>(uint(x)%64))), s9))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Df), s9))
	SD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	Dg = SD ^ ca
	oT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dg), s8))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dg)>>(uint(x)%64))), ew))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oR ^ oS&(oT^W)
	Dh = Sz ^ cb
	ta = 5
	oU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dh)>>(uint(x)%64))), ta))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dh), ta))
	Di = SA ^ cd
	oV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Di), eu))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Di)>>(uint(x)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oU ^ oR&(oV^W)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oT&(oR^W) ^ oV
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oV&(oU^W) ^ oS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oU&(oS^W) ^ oT
	SE = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	SF = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	SG = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Dj = SG ^ ca
	oW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dj), int32(19)))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dj)>>(uint(x)%64))), s3))
	SH = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Dk = SH ^ cb
	oX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dk)>>(uint(x)%64))), au))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dk), au))
	SI = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Dl = SI ^ cc
	oY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dl), s3))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dl)>>(uint(x)%64))), s4))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oW ^ oX&(oY^W)
	Dm = SF ^ ce
	oZ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dm), int32(27)))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dm)>>(uint(x)%64))), ey))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oZ ^ oY&(oW^W)
	Dn = SE ^ cd
	o0 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dn)>>(uint(x)%64))), ex))<<(uint(x)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dn), ex))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oW&(oZ^W) ^ o0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oX ^ oZ&(o0^W)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o0&(oX^W) ^ oY
	tb = 21
	Do = *(*int64)(unsafe.Add(a, uint32(b)+192))
	Dp = *(*int64)(unsafe.Add(a, uint32(b)+144))
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	SK = *(*int64)(unsafe.Add(a, uint32(b)+104))
	SL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	SM = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o1 = Dp ^ (SJ ^ (SK ^ (SL ^ SM)))
	Dq = *(*int64)(unsafe.Add(a, uint32(b)))
	SN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	SO = *(*int64)(unsafe.Add(a, uint32(b)+120))
	SP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	o2 = Dq ^ (SN ^ (SO ^ (SP ^ SQ)))
	y = 32
	av = 1
	cf = o1 ^ (o2<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o2)>>(uint(y)%64))), av)))
	Dr = Do ^ cf
	ez = 7
	o3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dr)>>(uint(y)%64))), ez))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dr), ez))
	Ds = *(*int64)(unsafe.Add(a, uint32(b)+96))
	SR = *(*int64)(unsafe.Add(a, uint32(b)+176))
	SS = *(*int64)(unsafe.Add(a, uint32(b)+136))
	ST = *(*int64)(unsafe.Add(a, uint32(b)+56))
	SU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	o4 = Ds ^ (SR ^ (SS ^ (ST ^ SU)))
	cg = o4<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o4)>>(uint(y)%64))), av)) ^ o2
	Dt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	Du = cg ^ Dt
	cP = 22
	o5 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Du)>>(uint(y)%64))), cP))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Du), cP))
	SV = *(*int64)(unsafe.Add(a, uint32(b)+152))
	SW = *(*int64)(unsafe.Add(a, uint32(b)+112))
	SX = *(*int64)(unsafe.Add(a, uint32(b)+72))
	SY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	o6 = SV ^ (SW ^ (SX ^ SY)) ^ Do
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+88))
	o7 = SZ ^ (S0 ^ (S1 ^ S2)) ^ Dt
	ch = o6 ^ (o7<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o7)>>(uint(y)%64))), av)))
	o8 = ch ^ Dq
	X = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o3 ^ o5&(o8^X)
	ci = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o1)>>(uint(y)%64))), av)) | o1<<(uint(y)%64) ^ o7
	Dv = Ds ^ ci
	o9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dv), tb))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dv)>>(uint(y)%64))), cP))
	cj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(o6)>>(uint(y)%64))), av)) | o6<<(uint(y)%64) ^ o4
	Dw = Dp ^ cj
	eA = 10
	pa = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dw), eA))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dw)>>(uint(y)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o9 ^ o3&(pa^X)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pa&(o9^X) ^ o5
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = pa ^ o8&(o3^X)
	tc = 3
	S3 = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S3 ^ o9&(o5^X) ^ o8
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	Dx = S6 ^ cg
	pb = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dx), cP))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dx)>>(uint(y)%64))), int32(23)))
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Dy = S7 ^ cj
	eB = 14
	pc = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dy)>>(uint(y)%64))), eB))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dy), eB))
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	Dz = S8 ^ ci
	eC = 31
	pd = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Dz), int32(30)))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Dz)>>(uint(y)%64))), eC))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = pb ^ pc&(pd^X)
	DA = S5 ^ ch
	pe = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DA), av))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DA)>>(uint(y)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = pe ^ pd&(pb^X)
	DB = S4 ^ cf
	pf = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DB)>>(uint(y)%64))), eA))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DB), eA))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = pb&(pe^X) ^ pf
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = pd ^ pf&(pc^X)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = pe&(pf^X) ^ pc
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+160))
	DC = Tb ^ ch
	td = 9
	pg = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DC)>>(uint(y)%64))), td))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DC), td))
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	DD = Tc ^ ci
	ph = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DD)>>(uint(y)%64))), tc))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DD), tc))
	Td = *(*int64)(unsafe.Add(a, uint32(b)+8))
	DE = Td ^ cg
	pi = DE<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DE)>>(uint(y)%64))), av))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = pg ^ ph&(pi^X)
	DF = S9 ^ cf
	te = 4
	pj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DF)>>(uint(y)%64))), te))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DF), te))
	DG = Ta ^ cj
	tf = 13
	pk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DG), int32(12)))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DG)>>(uint(y)%64))), tf))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = pj&(pk^X) ^ ph
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = pi&(pg^X) ^ pj
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = pg&(pj^X) ^ pk
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = pk&(ph^X) ^ pi
	Te = *(*int64)(unsafe.Add(a, uint32(b)+88))
	Tf = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Tg = *(*int64)(unsafe.Add(a, uint32(b)+184))
	DH = Tg ^ cj
	eD = 28
	pl = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DH)>>(uint(y)%64))), eD))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DH), eD))
	Th = *(*int64)(unsafe.Add(a, uint32(b)+40))
	DI = Th ^ ch
	tg = 18
	pm = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DI)>>(uint(y)%64))), tg))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DI), tg))
	Ti = *(*int64)(unsafe.Add(a, uint32(b)+32))
	DJ = Ti ^ cf
	pn = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DJ), tf))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DJ)>>(uint(y)%64))), eB))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = pl ^ pm&(pn^X)
	DK = Te ^ cg
	th = 5
	po = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DK)>>(uint(y)%64))), th))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DK), th))
	DL = Tf ^ ci
	pp = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DL), ez))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DL)>>(uint(y)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = po ^ pl&(pp^X)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = pn&(pl^X) ^ pp
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = pp&(po^X) ^ pm
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = po&(pm^X) ^ pn
	Tj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	Tk = *(*int64)(unsafe.Add(a, uint32(b)+64))
	Tl = *(*int64)(unsafe.Add(a, uint32(b)+112))
	DM = Tl ^ cf
	ti = 20
	pq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DM), int32(19)))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DM)>>(uint(y)%64))), ti))
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+168))
	DN = Tm ^ cg
	pr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DN)>>(uint(y)%64))), av))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DN), av))
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+120))
	DO = Tn ^ ch
	ps = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DO), ti))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DO)>>(uint(y)%64))), tb))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = pq ^ pr&(ps^X)
	DP = Tk ^ cj
	pt = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DP), int32(27)))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DP)>>(uint(y)%64))), eD))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = pt ^ ps&(pq^X)
	DQ = Tj ^ ci
	pu = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DQ)>>(uint(y)%64))), eC))<<(uint(y)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DQ), eC))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = pq&(pt^X) ^ pu
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = pr ^ pt&(pu^X)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = pu&(pr^X) ^ ps
	cQ = 22
	DR = *(*int64)(unsafe.Add(a, uint32(l0)+192))
	DS = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	To = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Tp = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	Tq = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	Tr = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	pv = DS ^ (To ^ (Tp ^ (Tq ^ Tr)))
	DT = *(*int64)(unsafe.Add(a, uint32(l0)))
	Ts = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	Tt = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Tu = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Tv = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	pw = DT ^ (Ts ^ (Tt ^ (Tu ^ Tv)))
	z = 32
	aw = 1
	ck = pv ^ (pw<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pw)>>(uint(z)%64))), aw)))
	DU = DR ^ ck
	eE = 7
	px = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DU)>>(uint(z)%64))), eE))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DU), eE))
	DV = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	Tw = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	Tx = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	Ty = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	Tz = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	py = DV ^ (Tw ^ (Tx ^ (Ty ^ Tz)))
	cl = py<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(py)>>(uint(z)%64))), aw)) ^ pw
	DW = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	DX = cl ^ DW
	pz = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DX)>>(uint(z)%64))), cQ))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DX), cQ))
	TA = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	TB = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	TC = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	TD = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	pA = TA ^ (TB ^ (TC ^ TD)) ^ DR
	TE = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	TF = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	TG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	TH = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	pB = TE ^ (TF ^ (TG ^ TH)) ^ DW
	cm = pA ^ (pB<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pB)>>(uint(z)%64))), aw)))
	pC = cm ^ DT
	Y = -1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = px ^ pz&(pC^Y)
	cn = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pv)>>(uint(z)%64))), aw)) | pv<<(uint(z)%64) ^ pB
	DY = DV ^ cn
	tj = 21
	pD = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DY), tj))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DY)>>(uint(z)%64))), cQ))
	co = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pA)>>(uint(z)%64))), aw)) | pA<<(uint(z)%64) ^ py
	DZ = DS ^ co
	eF = 10
	pE = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(DZ), eF))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(DZ)>>(uint(z)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = pD ^ px&(pE^Y)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = pE&(pD^Y) ^ pz
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = pE ^ pC&(px^Y)
	tk = 3
	TI = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b))) = TI ^ pD&(pz^Y) ^ pC
	TJ = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	TK = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	TL = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	D0 = TL ^ cl
	pF = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D0), cQ))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D0)>>(uint(z)%64))), int32(23)))
	TM = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	D1 = TM ^ co
	eG = 14
	pG = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D1)>>(uint(z)%64))), eG))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D1), eG))
	TN = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	D2 = TN ^ cn
	eH = 31
	pH = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D2), int32(30)))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D2)>>(uint(z)%64))), eH))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = pF ^ pG&(pH^Y)
	D3 = TK ^ cm
	pI = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D3), aw))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D3)>>(uint(z)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = pI ^ pH&(pF^Y)
	D4 = TJ ^ ck
	pJ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D4)>>(uint(z)%64))), eF))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D4), eF))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pF&(pI^Y) ^ pJ
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pH ^ pJ&(pG^Y)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pI&(pJ^Y) ^ pG
	TO = *(*int64)(unsafe.Add(a, uint32(l0)+152))
	TP = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	TQ = *(*int64)(unsafe.Add(a, uint32(l0)+160))
	D5 = TQ ^ cm
	tl = 9
	pK = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D5)>>(uint(z)%64))), tl))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D5), tl))
	TR = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	D6 = TR ^ cn
	pL = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D6)>>(uint(z)%64))), tk))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D6), tk))
	TS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	D7 = TS ^ cl
	pM = D7<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D7)>>(uint(z)%64))), aw))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pK ^ pL&(pM^Y)
	D8 = TO ^ ck
	tm = 4
	pN = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D8)>>(uint(z)%64))), tm))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D8), tm))
	D9 = TP ^ co
	tn = 13
	pO = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(D9), int32(12)))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(D9)>>(uint(z)%64))), tn))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = pN&(pO^Y) ^ pL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = pM&(pK^Y) ^ pN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = pK&(pN^Y) ^ pO
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pO&(pL^Y) ^ pM
	TT = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	TU = *(*int64)(unsafe.Add(a, uint32(l0)+136))
	TV = *(*int64)(unsafe.Add(a, uint32(l0)+184))
	Ea = TV ^ co
	eI = 28
	pP = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ea)>>(uint(z)%64))), eI))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ea), eI))
	TW = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Eb = TW ^ cm
	to = 18
	pQ = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eb)>>(uint(z)%64))), to))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eb), to))
	TX = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	Ec = TX ^ ck
	pR = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ec), tn))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ec)>>(uint(z)%64))), eG))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = pP ^ pQ&(pR^Y)
	Ed = TT ^ cl
	tp = 5
	pS = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ed)>>(uint(z)%64))), tp))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ed), tp))
	Ee = TU ^ cn
	pT = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ee), eE))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ee)>>(uint(z)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = pS ^ pP&(pT^Y)
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = pR&(pP^Y) ^ pT
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = pT&(pS^Y) ^ pQ
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pS&(pQ^Y) ^ pR
	TY = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	TZ = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	T0 = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	Ef = T0 ^ ck
	tq = 20
	pU = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ef), int32(19)))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ef)>>(uint(z)%64))), tq))
	T1 = *(*int64)(unsafe.Add(a, uint32(l0)+168))
	Eg = T1 ^ cl
	pV = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eg)>>(uint(z)%64))), aw))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eg), aw))
	T2 = *(*int64)(unsafe.Add(a, uint32(l0)+120))
	Eh = T2 ^ cm
	pW = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eh), tq))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eh)>>(uint(z)%64))), tj))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = pU ^ pV&(pW^Y)
	Ei = TZ ^ co
	pX = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ei), int32(27)))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ei)>>(uint(z)%64))), eI))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = pX ^ pW&(pU^Y)
	Ej = TY ^ cn
	pY = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ej)>>(uint(z)%64))), eH))<<(uint(z)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ej), eH))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pU&(pX^Y) ^ pY
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = pV ^ pX&(pY^Y)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = pY&(pV^Y) ^ pW
	Ek = *(*int64)(unsafe.Add(a, uint32(b)+192))
	El = *(*int64)(unsafe.Add(a, uint32(b)+144))
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+104))
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	pZ = El ^ (T3 ^ (T4 ^ (T5 ^ T6)))
	Em = *(*int64)(unsafe.Add(a, uint32(b)))
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+80))
	p0 = Em ^ (T7 ^ (T8 ^ (T9 ^ Ua)))
	A = 32
	ax = 1
	cp = pZ ^ (p0<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(p0)>>(uint(A)%64))), ax)))
	En = Ek ^ cp
	eJ = 7
	p1 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(En)>>(uint(A)%64))), eJ))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(En), eJ))
	Eo = *(*int64)(unsafe.Add(a, uint32(b)+96))
	Ub = *(*int64)(unsafe.Add(a, uint32(b)+176))
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+136))
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+16))
	p2 = Eo ^ (Ub ^ (Uc ^ (Ud ^ Ue)))
	cq = p2<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(p2)>>(uint(A)%64))), ax)) ^ p0
	Ep = *(*int64)(unsafe.Add(a, uint32(b)+48))
	Eq = cq ^ Ep
	cR = 22
	p3 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eq)>>(uint(A)%64))), cR))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eq), cR))
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+112))
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+32))
	p4 = Uf ^ (Ug ^ (Uh ^ Ui)) ^ Ek
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+128))
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Um = *(*int64)(unsafe.Add(a, uint32(b)+88))
	p5 = Uj ^ (Uk ^ (Ul ^ Um)) ^ Ep
	cr = p4 ^ (p5<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(p5)>>(uint(A)%64))), ax)))
	p6 = cr ^ Em
	Z = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p1 ^ p3&(p6^Z)
	cs = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(pZ)>>(uint(A)%64))), ax)) | pZ<<(uint(A)%64) ^ p5
	Er = Eo ^ cs
	tr = 21
	p7 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Er), tr))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Er)>>(uint(A)%64))), cR))
	ct = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(p4)>>(uint(A)%64))), ax)) | p4<<(uint(A)%64) ^ p2
	Es = El ^ ct
	eK = 10
	p8 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Es), eK))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Es)>>(uint(A)%64))), int32(11)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p7 ^ p1&(p8^Z)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p8&(p7^Z) ^ p3
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p8 ^ p6&(p1^Z)
	ts = 3
	Un = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Un ^ p7&(p3^Z) ^ p6
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Up = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	Et = Uq ^ cq
	p9 = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Et), cR))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Et)>>(uint(A)%64))), int32(23)))
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Eu = Ur ^ ct
	eL = 14
	qa = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Eu)>>(uint(A)%64))), eL))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Eu), eL))
	Us = *(*int64)(unsafe.Add(a, uint32(b)+176))
	Ev = Us ^ cs
	eM = 31
	qb = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ev), int32(30)))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ev)>>(uint(A)%64))), eM))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = p9 ^ qa&(qb^Z)
	Ew = Up ^ cr
	qc = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ew), ax))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ew)>>(uint(A)%64))), int32(2)))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = qc ^ qb&(p9^Z)
	Ex = Uo ^ cp
	qd = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ex)>>(uint(A)%64))), eK))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ex), eK))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = p9&(qc^Z) ^ qd
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = qb ^ qd&(qa^Z)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = qc&(qd^Z) ^ qa
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+152))
	Uu = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+160))
	Ey = Uv ^ cr
	tt = 9
	qe = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ey)>>(uint(A)%64))), tt))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ey), tt))
	Uw = *(*int64)(unsafe.Add(a, uint32(b)+56))
	Ez = Uw ^ cs
	qf = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(Ez)>>(uint(A)%64))), ts))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(Ez), ts))
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+8))
	EA = Ux ^ cq
	qg = EA<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EA)>>(uint(A)%64))), ax))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = qe ^ qf&(qg^Z)
	EB = Ut ^ cp
	tu = 4
	qh = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EB)>>(uint(A)%64))), tu))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EB), tu))
	EC = Uu ^ ct
	tv = 13
	qi = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EC), int32(12)))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EC)>>(uint(A)%64))), tv))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = qh&(qi^Z) ^ qf
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = qg&(qe^Z) ^ qh
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = qe&(qh^Z) ^ qi
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = qi&(qf^Z) ^ qg
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+136))
	UA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	ED = UA ^ ct
	eN = 28
	qj = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(ED)>>(uint(A)%64))), eN))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(ED), eN))
	UB = *(*int64)(unsafe.Add(a, uint32(b)+40))
	EE = UB ^ cr
	tw = 18
	qk = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EE)>>(uint(A)%64))), tw))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EE), tw))
	UC = *(*int64)(unsafe.Add(a, uint32(b)+32))
	EF = UC ^ cp
	ql = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EF), tv))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EF)>>(uint(A)%64))), eL))
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = qj ^ qk&(ql^Z)
	EG = Uy ^ cq
	tx = 5
	qm = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EG)>>(uint(A)%64))), tx))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EG), tx))
	EH = Uz ^ cs
	qn = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EH), eJ))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EH)>>(uint(A)%64))), int32(8)))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = qm ^ qj&(qn^Z)
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = ql&(qj^Z) ^ qn
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = qn&(qm^Z) ^ qk
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = qm&(qk^Z) ^ ql
	UD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	UE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	UF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	EI = UF ^ cp
	ty = 20
	qo = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EI), int32(19)))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EI)>>(uint(A)%64))), ty))
	UG = *(*int64)(unsafe.Add(a, uint32(b)+168))
	EJ = UG ^ cq
	qp = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EJ)>>(uint(A)%64))), ax))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EJ), ax))
	UH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	EK = UH ^ cr
	qq = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EK), ty))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EK)>>(uint(A)%64))), tr))
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = qo ^ qp&(qq^Z)
	EL = UE ^ ct
	qr = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EL), int32(27)))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EL)>>(uint(A)%64))), eN))
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = qr ^ qq&(qo^Z)
	EM = UD ^ cs
	qs = base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(int64(uint64(EM)>>(uint(A)%64))), eM))<<(uint(A)%64) | base.I64_extend_i32_u(base.I32_rotl(base.I32_wrap_i64(EM), eM))
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = qo&(qr^Z) ^ qs
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = qp ^ qr&(qs^Z)
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = qs&(qp^Z) ^ qq
	m.G0 = b + 208
	return
}
func Fn18535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, b, p, q, h, c, r, s, i, d, k, e, l, f, t int32
	var u, v, w, g, j, x int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto g
	}
	b = l0
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	switch p {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	b = b + 8
	goto h
g:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G0
	m.G0 = x + 32
	return j
c:
	c = l0
k:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	switch r {
	case 0:
		goto l
	default:
	case 10:
		goto m
	}
	c = c + 8
	goto k
i:
	h = 0
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	h = q
	goto c
d:
	d = l0
n:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto o
	}
	if k != 40 {
		goto p
	}
	e = 0
	if h == e {
		g = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if l == 0 {
		g = e
		goto a
	}
	if i == 0 {
		g = e
		goto a
	}
	f = m.T0[h].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	u = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, f, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	if u == 0 {
		goto f
	}
	j = f
	goto b
l:
	i = 0
	goto d
m:
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = s
	goto d
a:
	j = g
	goto b
o:
	g = 0
	goto a
p:
	d = d + 8
	goto n
f:
	m.T0[i].(func(*base.Module, int32))(m, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = 0
		goto b
	}
e:
	return 0
}
func Fn18604(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, d, e, c, f, J int32
	var K, g, L, h, N, O, P, Q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 68, 8985719, 110)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
d:
	return 0
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = Fn17145(m, k, l, b+16, b+20)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = Fn17145(m, p, q, b+24, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = Fn17145(m, t, u, b+32, b+36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	z = Fn17145(m, x, y, b+40, b+44)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = Fn17145(m, B, C, b+48, b+52)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = Fn17145(m, F, G, b+56, b+60)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto b
	}
	d = 8
	e = b + d
	c = l0 + d
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto e
	}
	g = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	h = 1
g:
	if h != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
		O = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
		return b
	}
b:
	Fn18605(m, b, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15908(m, b, 8985719, 123)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
e:
	J = Fn15087(m, f)
	a = m.M
	if J != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(c)+4))
		g = K
		goto f
	}
	h = 0
	goto g
}
func Fn18718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, c, k, h, d, e, t, u, b, l, n, v, o, w, x int32
	var i, y, p, z, q, r, j, A, B, C, D, E, f int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == g {
		f = g
		goto c
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	h = l1
	d = k
	e = g
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t != 115 {
		b = e
		goto d
	}
	u = Fn28015(m, 8775263, d+1)
	a = m.M
	if u != 0 {
		b = e
		goto d
	}
	if e != 0 {
		goto g
	}
	b = h
d:
	l = h + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		h = l
		d = n
		e = b
		goto f
	}
	if b == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != 0 {
		j = -1
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o == 0 {
		goto h
	}
	p = Fn15178(m, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 0
	if q < p {
		goto i
	}
	r = q
j:
	j = r
e:
	A = Fn15981(m, b, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 16
	return f
g:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8967904, 242, 8613851)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	goto c
b:
	f = 1
	goto c
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8985518, 432, 8773731)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 129, i, i)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = i
		goto e
	}
a:
	return 0
i:
	r = p
	goto j
}
func Fn18723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, c, k, h, d, e, t, u, b, l, n, v, o, w, x int32
	var i, y, p, z, q, r, j, A, B, C, D, E, f int32
	g = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == g {
		f = g
		goto c
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	h = l1
	d = k
	e = g
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t != 115 {
		b = e
		goto d
	}
	u = Fn28015(m, 8775263, d+1)
	a = m.M
	if u != 0 {
		b = e
		goto d
	}
	if e != 0 {
		goto g
	}
	b = h
d:
	l = h + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		h = l
		d = n
		e = b
		goto f
	}
	if b == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v != 0 {
		j = -1
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o == 0 {
		goto h
	}
	p = Fn15178(m, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 0
	if q < p {
		goto i
	}
	r = q
j:
	j = r
e:
	A = Fn15981(m, b, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	f = 0
c:
	m.G0 = c + 16
	return f
g:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8968287, 61, 8614007)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	goto c
b:
	f = 1
	goto c
h:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8985518, 432, 8773731)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 129, i, i)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		j = i
		goto e
	}
a:
	return 0
i:
	r = p
	goto j
}
func Fn18905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, S, T, d, U, A, V, B, i, j, W, X, e, Y, q, r int32
	var f, k, C, D, Z, E, aa, F, ab, ac, s, t, u, G, ad, ae int32
	var H, I, v, w, l, n, af, ag, g, ah, h, o, J, K, ai, L int32
	var aj, N, ak, al, x, y, z, O, am, an, P, Q, b, c, R int32
	p = 0
	if l2&4 != 0 {
		goto c
	}
	d = 1
d:
	if l2&3 != 0 {
		goto e
	}
	R = d
f:
	return R
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	d = base.B2i32(S == T)
	goto d
e:
	if l2&2 == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	A = U & 1
	if A == 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	B = V & 1
	if B == 0 {
		goto b
	}
	i = 0
	j = 1
	if d == i {
		b = i
		c = j
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if W != X {
		b = i
		c = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e != Y {
		b = i
		c = j
		goto a
	}
	if A != 0 {
		goto g
	}
	q = 0
h:
	if B != 0 {
		goto i
	}
	r = 0
j:
	f = 0
	if e == f {
		goto k
	}
	if e != 1 {
		goto l
	}
	u = f
	G = f
m:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(r+u))))
	H = G | (ad ^ ae)
n:
	I = H
o:
	b = base.B2i32(I == 0)
	c = j
a:
	R = b & c
	goto f
b:
	if l2&1 == 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if v == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if w == 0 {
		goto r
	}
	l = 0
	n = 1
	if d == l {
		b = l
		c = n
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if af != ag {
		b = l
		c = n
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if g != ah {
		b = l
		c = n
		goto a
	}
	h = 0
	if g == h {
		goto s
	}
	if g != 1 {
		goto t
	}
	z = h
	O = h
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(v+z))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(w+z))))
	P = O | (am ^ an)
v:
	Q = P
w:
	b = base.B2i32(Q == 0)
	c = n
	goto a
g:
	q = l0 + 9
	goto h
i:
	r = l1 + 9
	goto j
k:
	I = 0
	goto o
l:
	k = f
	C = f
x:
	D = q + k
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = r + k
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(D+F))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	s = C | (Z ^ aa) | (ab ^ ac)
	t = k + 2
	if e&-2 != t {
		k = t
		C = s
		goto x
	}
	if e&1 == 0 {
		H = s
		goto n
	}
	u = t
	G = s
	goto m
p:
	b = d
	c = p
	goto a
q:
	b = d
	c = p
	goto a
r:
	b = d
	c = p
	goto a
s:
	Q = 0
	goto w
t:
	o = h
	J = h
y:
	K = v + o
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	L = w + o
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(K+N))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L+N))))
	x = J | (ai ^ aj) | (ak ^ al)
	y = o + 2
	if g&-2 != y {
		o = y
		J = x
		goto y
	}
	if g&1 == 0 {
		P = x
		goto v
	}
	z = y
	O = x
	goto u
}
func Fn19018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var c, x, y, z, A, B, C, D, E, b, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, d, e, f int32
	if l4 != 0 {
		goto c
	}
	if l2 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	D = Fn19041(m, x, y, 8991905, l0, 0, l1, A, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	b = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+8))
	L = Fn19041(m, F, G, 8991905, l0, b, l1, I, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		e = b
		f = b
		goto e
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15665(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15665(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	d = 0
	e = d
	f = d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	return f
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = Fn19041(m, g, h, 8426841, l0, 0, l3, j, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = Fn19041(m, p, q, 8426841, l0, 1, l3, s, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 2
	return 1
a:
	return 0
d:
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	return c
}
func Fn19485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, o, b, h, p, d, q, r, s, t, u, v, w, x, i, e int32
	var y, z, A, j, l, B, n, C, k, D, f int32
	var g int64
	c = 0
	o = m.G0
	b = o - 96
	m.G0 = b
	if l0 == c {
		f = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if h == 0 {
		f = c
		goto b
	}
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	if s != 0 {
		i = h
		e = l0 + 268
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	if t == 1 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = Fn16356(m, u, b - -64, 32, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		f = c
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	i = x
	e = b - -64
c:
	y = Fn17749(m, i, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		k = c
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	l = Fn17750(m, A, 1, b, 64, j, j, e, j, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == l0+268 {
		k = l
		goto d
	}
	n = l
g:
	Fn15911(m, b - -64, 32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = n
d:
	Fn15911(m, b, 64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = k
b:
	m.G0 = b + 96
	return f
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 0
	q = Fn17750(m, p, 1, b, 64, d, d, d, d, d, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		n = q
		goto g
	}
a:
	return 0
f:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	i = h
	e = b - -64
	goto c
}
func Fn19511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, l, b, n, o, p, g, q, r, e, f, s, t, u, h, i int32
	var v, w, j, x, y, z, A, B, C, D, E, c int32
	var k, F, G int64
	d = 0
	l = m.G0
	b = l - 80
	m.G0 = b
	if l0 == d {
		c = d
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n&32 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 32768 {
		goto d
	}
	D = Fn19514(m, l0, l1, l2, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
b:
	m.G0 = b + 80
	return c
c:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8984821, 1203, 8404751)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 239, g, g)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = d
		goto b
	}
a:
	return 0
d:
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8804236
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = G
	t = Fn19512(m, l0, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		c = d
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if i&8 == 0 {
		goto e
	}
	y = i & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(y)
	z = Fn15090(m, h, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		c = d
		goto b
	}
	B = Fn19513(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
e:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8984821, 847, 8792959)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 240, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn19968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c, p, q, h, i, j, k, l, n, o int32
	if l1 != 0 {
		goto c
	}
	b = -336
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	if d != 0 {
		goto e
	}
f:
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	if e != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	if f != 0 {
		goto i
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	if g != 0 {
		goto k
	}
l:
	b = b + 48
	goto d
b:
	return o
a:
	o = 0
	goto b
c:
	c = -348
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	q = Fn28015(m, l1, p)
	a = m.M
	if q != 0 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	if j == 0 {
		goto o
	}
	l = j
p:
	if l2 != 0 {
		goto q
	}
	n = l
r:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = n
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = d
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = e
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = f
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = g
	goto l
n:
	h = 12
	i = c + h
	if i != 0 {
		c = i
		goto m
	}
	o = h
	goto b
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))) = k
	l = k
	goto p
q:
	n = l2
	goto r
}
func Fn19973(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var g, r, s, c int64
	var h, i, t, j, k, u, b, e, v, w, l, d, x, y, z, A int32
	var n, o, p, B, C, D, q int32
	var f float64
	_ = A
	g = 0
	h = 23768744
	if l0 == 0 {
		b = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i == 0 {
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(t) <= uint32(l1) {
		goto c
	}
	b = i + l1*40
b:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if e&36 != 0 {
		goto e
	}
	if e&8 != 0 {
		goto f
	}
	if e&18 == 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		c = g
		goto a
	}
	w = m.G0
	l = 16
	d = w - l
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	A = Fn20109(m, x, d+8, y, z)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + l
	c = s
a:
	if l0 != 0 {
		goto g
	}
h:
	return c
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 25
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = k
	Fn19992(m, j, k)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = h
		goto b
	}
i:
	return 0
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	c = r
	goto a
f:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
		goto j
	}
	if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
		goto k
	}
	c = base.I64_trunc_sat_f64_s(f)
	goto a
j:
	c = int64(-9223372036854775807 - 1)
	goto a
k:
	c = 9223372036854775807
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		goto l
	}
d:
	C = Fn19983(m, n, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	q = C
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	goto h
l:
	p = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if B == p {
		q = p
		goto m
	}
	goto d
	goto d
}
func Fn19976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, r, s, c int64
	var h, i, t, j, k, u, b, e, v, w, l, d, x, y, z, A int32
	var n, o, p, B, C, D, q int32
	var f float64
	_ = A
	g = 0
	h = 23768744
	if l0 == 0 {
		b = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i == 0 {
		goto c
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(t) <= uint32(l1) {
		goto c
	}
	b = i + l1*40
b:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if e&36 != 0 {
		goto e
	}
	if e&8 != 0 {
		goto f
	}
	if e&18 == 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 0 {
		c = g
		goto a
	}
	w = m.G0
	l = 16
	d = w - l
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	A = Fn20109(m, x, d+8, y, z)
	a = m.M
	s = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + l
	c = s
a:
	if l0 != 0 {
		goto g
	}
h:
	return base.I32_wrap_i64(c)
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 25
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = k
	Fn19992(m, j, k)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = h
		goto b
	}
i:
	return 0
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	c = r
	goto a
f:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
		goto j
	}
	if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
		goto k
	}
	c = base.I64_trunc_sat_f64_s(f)
	goto a
j:
	c = int64(-9223372036854775807 - 1)
	goto a
k:
	c = 9223372036854775807
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		goto l
	}
d:
	C = Fn19983(m, n, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto i
	}
	q = C
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
	goto h
l:
	p = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if B == p {
		q = p
		goto m
	}
	goto d
	goto d
}
func Fn20080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, l, e, f, n, o, p, g, h, q, r, i, d, s, t int32
	var j, u, v, w, x, c int32
	var y, z int64
	k = m.G0
	b = k - 16
	m.G0 = b
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(l)
	if 2147483390 < uint32(l2) {
		c = 7
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(e)+48)))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(e)+36)))
	if uint64(y*z) < uint64(base.I64_extend_i32_u(l2)+base.I64_extend_i32_u(l1)) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if l2 < o {
		goto e
	}
	h = Fn19985(m, l3, l2+1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if h != 0 {
		c = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = r
f:
	d = Fn20137(m, l0, l1, l2, i, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if d == 0 {
		goto g
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if v&144 == 0 {
		goto h
	}
c:
	Fn20049(m, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 87090
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	f = 11
	Fn19918(m, f, 9006668, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		c = f
		goto a
	}
b:
	return 0
e:
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(p)
	g = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = g
	i = g
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(t+l2))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = l2
	u = 16
	*(*uint16)(unsafe.Add(a, uint32(l3)+16)) = uint16(u)
	c = j
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	if w == 0 {
		c = d
		goto a
	}
	goto c
	goto c
}
func Fn20115(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, d, p, e, q, r, g, s, h, t, c, i int32
	var f, j, u, v int32
	_ = u
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+308)))
	if uint32(k) <= 231 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if d != 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if e != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = r + 1
a:
	g = Fn20126(m, b, 232)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g != 0 {
		c = g
		goto c
	}
h:
	return 0
c:
	base.MemoryFill(m, c+104, int32(0), int32(128))
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	i = b + 4
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	j = 0
	u = Fn20127(m, c, 8, j, 1, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	return c
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = t + 1
	c = h
	goto c
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if l == 0 {
		goto k
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if o == 0 {
		goto a
	}
	goto h
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = n + 1
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = p
	h = d
	goto d
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = q
	h = e
	goto d
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + 8
	goto j
}
func Fn20134(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, b, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, c, G int32
	_, _ = y, A
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto e
	}
	if l0 == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(g) <= uint32(l0) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(h) <= uint32(l0) {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(l0) < uint32(l) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = l0
	o = Fn19978(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = o
b:
	G = m.G0
	m.G0 = G + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 0
	goto b
c:
	u = *(*int32)(unsafe.Add(a, _consts[185]))
	if u != 0 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn19978(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	goto b
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if q == 0 {
		goto c
	}
	Fn19923(m, b, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn19978(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l0
	j = Fn19978(m, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = j
		goto b
	}
a:
	return 0
h:
	v = *(*int32)(unsafe.Add(a, _consts[186]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, _consts[188])) = B - 1
	goto i
}
func Fn20151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, i, f, j, k, g, l, n, o, p, q, r, e, s int32
	var d int32
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+404))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	switch l1 - 1 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 163260
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8796958
	Fn19918(m, 21, 9006668, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
h:
	e = 21
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	Fn19992(m, l0, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	d = e
a:
	m.G0 = b + 32
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 163238
	*(*int32)(unsafe.Add(a, uint32(b))) = 8796958
	Fn19918(m, 21, 9006668, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto h
	}
b:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+17)) = uint8(q)
	d = 0
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(o)
	d = 0
	goto a
e:
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(g)
	d = g
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f + 4
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(k)
	d = 0
	goto a
}
func Fn20403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var i, x, y, z, j, d, A, B, C, D, e, f, k, l, g, E int32
	var n, o, b, p, q, r, s, F, G, H, I, c int32
	var t, J, u, v, w, h int64
	i = *(*int32)(unsafe.Add(a, _consts[190]))
	if i != 0 {
		goto d
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if z != 0 {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = l3
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = t
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	J = int64(*(*int32)(unsafe.Add(a, uint32(A)+172)))
	if J < t {
		e = d
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 3 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = D
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = base.I64_extend_i32_s(f)
	v = base.I64_rem_s(l3, u)
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == k {
		goto h
	}
	o = l
	b = k
i:
	if v == 0 {
		c = b
		goto a
	}
	if b != 0 {
		c = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	q = base.I32_wrap_i64(v)
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	r = f - q
	if w < h+base.I64_extend_i32_s(r) {
		goto j
	}
	s = r
k:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int64) int32)(m, p, o+q, s, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = H
a:
	return c
d:
	x = m.T0[i].(func(*base.Module, int32) int32)(m, 201)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		c = 266
		goto a
	}
	goto e
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	goto g
h:
	g = Fn19930(m, u)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = g
	if g != 0 {
		goto l
	}
	n = 7
m:
	o = g
	b = n
	goto i
l:
	n = 0
	goto m
j:
	s = base.I32_wrap_i64(w - h)
	goto k
}
func Fn20599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, N, b, e, O, h, i, P, Q, j, R, k, u, v, w, S int32
	var T, c, f, U, l, n, V, W, o, X, p, x, y, Y, z, A int32
	var Z, aa, B, ab, C, D, ac, E, ad, ae, d, g, af, q, r, ag int32
	var ah, s, ai, t, F, G, aj, H, I, ak, al, J, am, K, an int32
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto g
	}
	if l0 != 0 {
		goto h
	}
i:
	an = m.G0
	m.G0 = an + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b = l0
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto k
	}
	h = e & -4
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = h
d:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch P - 168 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = m.G0
	m.G0 = ad - 32
	ae = m.G0
	if ae < 0 {
		goto o
	}
	if E != 0 {
		goto p
	}
q:
	am = m.G0
	m.G0 = am + 32
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if K != 0 {
		b = K
		goto j
	}
	goto i
k:
	if e&1 == 0 {
		i = e
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if O != l1 {
		i = e
		goto d
	}
	h = e&-4 | 2
	goto l
n:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if j == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R <= 0 {
		goto a
	}
	k = 8
	u = j
	v = 0
r:
	w = *(*int32)(unsafe.Add(a, uint32(k+u)))
	S = m.G0
	m.G0 = S - 32
	T = m.G0
	if T < 0 {
		goto s
	}
	if w != 0 {
		goto t
	}
u:
	ab = m.G0
	m.G0 = ab + 32
	C = v + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if C < ac {
		k = k + 16
		u = D
		v = C
		goto r
	}
	goto a
m:
	if l2 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Q != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i & -2097153
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c = w
v:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto w
	}
	l = f & -4
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	n = l
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch V - 168 {
	case 0:
		goto y
	default:
	case 4:
		goto z
	}
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn20599(m, aa, l1, l2)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if B != 0 {
		c = B
		goto v
	}
	goto u
w:
	if f&1 == 0 {
		n = f
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if U != l1 {
		n = f
		goto e
	}
	l = f&-4 | 2
	goto x
z:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if o == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if X <= 0 {
		goto b
	}
	p = 8
	x = o
	y = 0
A:
	Y = *(*int32)(unsafe.Add(a, uint32(p+x)))
	Fn20599(m, Y, l1, l2)
	a = m.M
	z = y + 1
	A = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if z < Z {
		p = p + 16
		x = A
		y = z
		goto A
	}
	goto b
y:
	if l2 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if W != l1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n & -2097153
	goto b
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = E
B:
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if base.B2i32(l1 < 0) == 0 {
		goto C
	}
	q = g & -4
D:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = q
f:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch ag - 168 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn20599(m, al, l1, l2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if J != 0 {
		d = J
		goto B
	}
	goto q
C:
	if g&1 == 0 {
		r = g
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if af != l1 {
		r = g
		goto f
	}
	q = g&-4 | 2
	goto D
F:
	s = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if s == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if ai <= 0 {
		goto c
	}
	t = 8
	F = s
	G = 0
G:
	aj = *(*int32)(unsafe.Add(a, uint32(t+F)))
	Fn20599(m, aj, l1, l2)
	a = m.M
	H = G + 1
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if H < ak {
		t = t + 16
		F = I
		G = H
		goto G
	}
	goto c
E:
	if l2 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ah != l1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r & -2097153
	goto c
}
func Fn20665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, h, o, p, q, e, r, s, t, u, i, b, j, f, v int32
	var w, c, x, y, z, A, B, C, k, l, g int32
	_ = y
	d = 0
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+28)))
	if n&8 == d {
		g = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if o&4 != 0 {
		g = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p+l1<<4)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if r&128 != 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if s == 1 {
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+34)))
	if t == 2 {
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 523
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = u + 1
	return 0
a:
	return g
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i != 0 {
		goto e
	}
	b = l0
f:
	j = b + 116
g:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v != l2 {
		j = f
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	return w
e:
	b = i
	goto f
h:
	c = Fn19943(m, h, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = Fn20582(m, b, 14121, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if B != 0 {
		g = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	C = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k + 4
	l = k + 2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	g = l
	goto a
c:
	return 0
}
func Fn20740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, r, s, f, b, t, d, j, u, e, k, l, n int32
	var v, o, w, p, x, y, z, A, q, B, C int32
	g = 0
	if l0 == g {
		goto a
	}
	c = l0 + 60
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h == 0 {
		goto e
	}
	i = 0
	r = Fn20725(m, i, h, l1, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if r != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = f
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l1 + 36
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	return
a:
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if b|d == 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != u {
		goto b
	}
	if j <= 0 {
		goto a
	}
	e = 0
	k = g
g:
	l = b + e
	n = 16
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l+n))))
	o = e + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	if v != w {
		goto b
	}
	p = 8
	x = *(*int32)(unsafe.Add(a, uint32(l+p)))
	y = *(*int32)(unsafe.Add(a, uint32(o+p)))
	z = Fn20718(m, 0, x, y, -1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z != 0 {
		goto b
	}
	q = k + 1
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if q < B {
		e = e + 16
		k = q
		goto g
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 0
	goto d
c:
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C | 33554432
	goto a
}
func Fn20742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, r, g, s, t, u, v, b, h, w, i, x, j, d, y, k int32
	var z, l, n, e, A, o, B, p, q, C, D, E int32
	var f int64
	c = l2
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if c <= r {
		goto a
	}
	f = base.I64_extend_i32_u(c) * 9
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	u = Fn19930(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	b = u
d:
	if b == 0 {
		goto e
	}
	h = base.I32_wrap_i64(f)
	if h != 0 {
		goto f
	}
g:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	i = w << 2
	if i != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = b
	j = 2
	d = b + c<<(uint(j)%32)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	k = y<<1 + j
	if k != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	l = 1
	n = c << (uint(l) % 32)
	e = d + n
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	o = A << (uint(l) % 32)
	if o != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	p = e + n
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if q != 0 {
		goto n
	}
o:
	*(*uint16)(unsafe.Add(a, uint32(l1)+52)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = p
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+55)))
	E = D | 16
	*(*uint16)(unsafe.Add(a, uint32(l1)+55)) = uint16(E)
	return 0
a:
	return 0
b:
	s = Fn19943(m, g, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		goto d
	}
c:
	return 0
e:
	return 7
f:
	base.MemoryFill(m, b, int32(0), h)
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, b, x, i)
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, d, z, k)
	goto k
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	base.MemoryCopy(m, e, B, o)
	goto m
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, p, C, q)
	goto o
}
func Fn20748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, d, b, r, s, t, u, v, w, x, i, y, g, j int32
	var k, l, z int32
	var n, o, h, A, p, q, B int64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = n + base.I64_extend_i32_s(f)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	h = o << 2
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(t) <= uint32(b) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(u) <= uint32(b) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(b) < uint32(v) {
		goto a
	}
	A = int64(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint64(h) <= uint64(A) {
		g = b
		j = f
		goto c
	}
a:
	w = Fn19944(m, d, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	i = w
g:
	if i == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	g = i
	j = y
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if j <= 0 {
		goto b
	}
	k = g + base.I32_wrap_i64(n)<<2
	l = e + 24
	p = 0
i:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	q = p + 1
	B = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if q < B {
		k = k + 4
		l = l + 48
		p = q
		goto i
	}
b:
	return 0
h:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	return 2
d:
	r = Fn19943(m, d, h)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		i = r
		goto g
	}
f:
	return 0
e:
	if 129 <= uint64(h) {
		goto a
	}
	g = b
	j = f
	goto c
}
func Fn20800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, A, l, B, n, C, g, o, p, d, q, e, D, E, F, G int32
	var b, H, f, I, r, h, s, i, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, t, aa, j, ab, ac, k, ad, ae int32
	var u, v, af, w, ag, ah, x, ai, aj, y, c int32
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A != 0 {
		c = 1
		goto a
	}
	l = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B != 168 {
		c = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n&(C|32) != 0 {
		c = l
		goto a
	}
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o <= 0 {
		c = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = 4
	q = o
i:
	e = *(*int32)(unsafe.Add(a, uint32(d+p-4)))
	if e == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+28))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if D != E {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+32)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if F != G {
		goto c
	}
	if l2 != 0 {
		goto j
	}
	u = p
	v = n
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v&-8388641 | 32
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = af + 1
	w = *(*int32)(unsafe.Add(a, uint32(d+u)))
	if w == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	x = 0
	ai = Fn20565(m, ah, w, x, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ai
	return 1
a:
	return c
n:
	c = g
	goto a
c:
	y = q - 1
	if y != 0 {
		d = d + 8
		q = y
		goto i
	}
	goto n
j:
	b = e
b:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	f = H
o:
	switch f - 139 {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto d
	case 29:
		goto q
	case 31:
		goto r
	case 33:
		goto s
	case 38:
		goto e
	case 39:
		goto t
	default:
	}
	if f == 36 {
		goto u
	}
d:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if Y&1056 != 0 {
		goto v
	}
	if f == 176 {
		goto w
	}
x:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	j = aa
f:
	k = base.I32_extend8_s(j)
g:
	if k < 66 {
		c = g
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = ae
	v = ad
	goto k
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = Fn20481(m, ab, 0)
	a = m.M
	k = base.I32_extend8_s(ac)
	goto g
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W+8)))
	b = X
	goto b
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if V != 88 {
		goto d
	}
	goto e
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	T = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	U = *(*int32)(unsafe.Add(a, uint32(S+T<<4+8)))
	b = U
	goto b
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	O = *(*int32)(unsafe.Add(a, uint32(N)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O+8)))
	b = P
	goto b
h:
	s = 68
	i = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if i < 0 {
		j = s
		goto f
	}
	J = int32(*(*int16)(unsafe.Add(a, uint32(h)+34)))
	if J <= i {
		j = s
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+i*12)+5)))
	k = base.I32_extend8_s(L)
	goto g
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if r == 0 {
		goto d
	}
	h = r
	goto h
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = I
	goto h
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = Z
	goto b
w:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if t != 176 {
		f = t
		goto o
	}
	goto x
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	return 1
m:
	return 0
}
func Fn20805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, c, b, h, d, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, e, B int32
	_, _ = v, x
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto f
	}
g:
	B = m.G0
	m.G0 = B + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = c
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto i
	}
j:
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(b) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(k) <= uint32(b) {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(n) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 0 {
		b = e
		goto h
	}
	goto g
i:
	Fn19924(m, l0, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto j
	}
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[185]))
	if r != 0 {
		goto l
	}
m:
	z = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if p == 0 {
		goto c
	}
	Fn19923(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto a
l:
	s = *(*int32)(unsafe.Add(a, _consts[186]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = 25704416
	w = *(*int32)(unsafe.Add(a, _consts[187]))
	*(*int32)(unsafe.Add(a, _consts[187])) = w - t
	x = 25704452
	y = *(*int32)(unsafe.Add(a, _consts[188]))
	*(*int32)(unsafe.Add(a, _consts[188])) = y - 1
	goto m
}
func Fn20810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, q, h, i, r, j, s, t, u, k, b, l, v, d, w, x int32
	var y, z, c, A, e, f, n, B, C, o, p, D int32
	_ = x
	if l1 == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if g == 176 {
		goto d
	}
	h = g
e:
	i = h & 255
	if i != 177 {
		goto f
	}
	j = l1
g:
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 2 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if u&16 != 0 {
		goto h
	}
	if l3 == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = A + 8
	f = l2
	n = l3
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn20546(m, l0, B, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = 1
	p = n - o
	if p != 0 {
		e = e + 16
		f = f + o
		n = p
		goto i
	}
c:
	return
b:
	Fn20546(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	h = q
	goto e
f:
	if i != 139 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = r
	goto g
h:
	k = l3 - 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn20709(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w <= d {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = z + d*20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = 82
	return
a:
	return
j:
	x = Fn20127(m, b, 82, l, l2, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
}
func Fn20811(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, r, s, t, h, u, v, b, w, i, j, e, c, k, x int32
	var y, l, z, n, A, B, d, C, o, p int32
	var q, D, E int64
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	if f&4 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	if q&D != 0 {
		goto a
	}
	t = f | 4
	*(*uint16)(unsafe.Add(a, uint32(l1)+10)) = uint16(t)
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if h < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	b = v + h*48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	i = w - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
	if i&255 != 0 {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if j&4 != 0 {
		goto a
	}
	e = j
	c = b
	k = b + 10
d:
	if g != 0 {
		goto e
	}
f:
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if E&q != 0 {
		goto a
	}
	if e&1024 != 0 {
		goto g
	}
	l = 4
h:
	z = l | e
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(z)
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n < 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	d = B + n*48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+14)))
	o = C - 1
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(o)
	if o&255 != 0 {
		goto a
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if p&4 == 0 {
		e = p
		c = d
		k = d + 10
		goto d
	}
a:
	return
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if s&1 == 0 {
		goto a
	}
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if y&1 == 0 {
		goto a
	}
	goto f
g:
	l = 512
	goto h
}
func Fn20833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, b, i, p, q, r, s, t, u, v, c, j, w, k, x int32
	var y, e, l, n, h, z, A, B, C, d, o, D int32
	_ = A
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto d
	}
	c = i
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j != 0 {
		goto f
	}
	k = 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x <= 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+76))
	e = 0
h:
	l = e + l2
	n = e + (k + y)
	h = *(*int32)(unsafe.Add(a, uint32(c)+108))
	z = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if z <= h {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + 1
	C = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = C + h*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 96
b:
	o = e + 1
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if o < D {
		e = o
		goto h
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+80)))
	if r&8 != 0 {
		goto c
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+27)))
	t = s | 128
	*(*uint16)(unsafe.Add(a, uint32(b)+27)) = uint16(t)
c:
	u = Fn20115(m, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		c = u
		goto e
	}
j:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w
	goto g
i:
	A = Fn20127(m, c, 96, l1, n, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn20952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, n, o, p, f, e, q int64
	var j, r, s, t, u, b, c, g, v, w, k, d, x, y, z, A int32
	var l, B, C, D int32
	var h float64
	_, _ = A, C
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(j)+16)))
	if 0 <= r {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b = u
e:
	if b != 0 {
		goto f
	}
g:
	return
d:
	s = Fn20083(m, l0, 24)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = s
		goto e
	}
h:
	return
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if g&36 != 0 {
		goto i
	}
	if g&8 != 0 {
		goto j
	}
	if g&18 == 0 {
		f = i
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v == 0 {
		f = i
		goto b
	}
	w = m.G0
	k = 16
	d = w - k
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	A = Fn20109(m, x, d+8, y, z)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	e = p
c:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	if 0 < e {
		goto a
	}
k:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn19988(m, B, 8608855, -1, l, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
a:
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q + 1
	goto g
i:
	o = *(*int64)(unsafe.Add(a, uint32(c)))
	e = o
	goto c
l:
	e = base.I64_trunc_sat_f64_s(h)
	goto c
b:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	goto k
j:
	h = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(h, float64(-9.223372036854775e+18)) != 0 {
		f = int64(-9223372036854775807 - 1)
		goto b
	}
	if base.F64_gt(h, float64(9.223372036854775e+18)) == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9223372036854775807
	goto a
}
func Fn20993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, l, b, n, f, o, g, c, h, i, p, q, r, s, d, t int32
	var j, u, v, k, w, x, y int32
	_ = u
	e = 0
	l = m.G0
	b = l - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn20981(m, l0, n, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if f != 0 {
		goto d
	}
e:
	m.G0 = b + 160
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 58
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	if l1 == g {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c == 0 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	i = 514
	if h&i != i {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if p != 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = q
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	if d != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9300056
	j = 4
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	u = Fn20994(m, b+12, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = 0
	Fn20469(m, b+32, k, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20477(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
g:
	t = Fn28022(m, d)
	a = m.M
	j = t
	goto h
c:
	if h&1 != 0 {
		goto b
	}
	r = Fn19937(m, c, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = r
	goto f
}
func Fn21064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var d, w, f, x, g, y, z, A, B, C, e int32
	_, _ = n, p
	h = m.G0
	b = h - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto d
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = Fn19928(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		e = 0
		goto c
	}
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, l1, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(g)
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if y == g {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if z&4 != 0 {
		goto b
	}
	A = Fn19946(m, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	m.G0 = b + 112
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[185]))
	if i != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, _consts[189]))
	m.T0[r].(func(*base.Module, int32))(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
f:
	j = *(*int32)(unsafe.Add(a, _consts[186]))
	k = m.T0[j].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		n = 25704416
		o = *(*int32)(unsafe.Add(a, _consts[187]))
		*(*int32)(unsafe.Add(a, _consts[187])) = o - k
		p = 25704452
		q = *(*int32)(unsafe.Add(a, _consts[188]))
		*(*int32)(unsafe.Add(a, _consts[188])) = q - 1
		goto g
	}
a:
	return
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = C
	goto c
}
func Fn21138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var k, l, b, n, o, f, p, q, r, g, s, t, h, u, v, w int32
	var c, x, y, d, e, i, z, A, B int32
	var j, C int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if l2 != 0 {
		goto e
	}
	v = Fn21145(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	c = v
f:
	if c != 0 {
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = *(*int32)(unsafe.Add(a, uint32(y)+12))
	e = *(*int32)(unsafe.Add(a, uint32(d)+36))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+68))
	if A == 0 {
		goto g
	}
h:
	C = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.B2i32(i == 0)
	return c
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n == 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
d:
	Fn21144(m, f, b, 1, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	j = *(*int64)(unsafe.Add(a, uint32(b+t*104)+168))
	if base.B2i32(g == 0)&base.B2i32(l3 <= j) != 0 {
		goto a
	}
	if g == 0 {
		goto d
	}
	if l3 < j {
		goto d
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = *(*int32)(unsafe.Add(a, uint32(h)+44))
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	c = u
	goto f
i:
	Fn21143(m, b, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto a
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	return c
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	goto h
}
func Fn21333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, i, e, p, q, r, j, h, s, t, k, l, u, n, v int32
	var w, x, y, f, c, z, g, A, B, C, d int32
	o = m.G0
	b = o - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p != 0 {
		goto c
	}
	q = Fn19928(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	j = 0
	if base.B2i32(q == j)&base.B2i32(-255 <= e) == j {
		goto d
	}
	h = Fn19930(m, base.I64_extend_i32_u(e+256))
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	if h == 0 {
		goto e
	}
	base.MemoryFill(m, e+h, int32(0), int32(256))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = t
f:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(l)+220))
	n = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, l1, b+12, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if n != 0 {
		d = n
		goto a
	}
	if e != 0 {
		goto g
	}
h:
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == f {
		d = f
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if z&32 != 0 {
		goto i
	}
	Fn19977(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = f
a:
	m.G0 = b + 16
	return d
c:
	k = i
	goto f
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	d = 7
	goto a
e:
	d = 7
	goto a
g:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	base.MemoryCopy(m, w, y, e)
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)+144))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(g)+128)) = B - 1
	d = f
	goto a
}
func Fn21448(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var f, q, g, H, I, h, e, r, s, t, u, i, J, K, L, j int64
	var k, v, w, l, N, O, P, n, x, b, c, y, z, o int64
	var d, Q, p, A, R, S, T, U, V, B, C, D, E, F, G int32
	f = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(d)+224))
	if 0 < q {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if Q <= 0 {
		goto b
	}
	if q != 0 {
		goto c
	}
	return 0
a:
	return o
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 7 <= uint32(U) {
		goto g
	}
	t = 0
	u = *(*int64)(unsafe.Add(a, uint32(l0)+928))
	if u <= t {
		goto h
	}
	i = u
i:
	if l1 == 0 {
		goto j
	}
	C = l1
k:
	switch int32(1) {
	case 0:
		D = 1320
		goto d
	case 1:
		goto l
	default:
		j = 0
	}
m:
	if i == j {
		goto n
	}
	k = i - j
o:
	v = *(*int64)(unsafe.Add(a, uint32(l0)+920))
	if v == 0 {
		b = t
		c = k
		goto p
	}
	w = k
	l = v
q:
	if l1 == 0 {
		goto r
	}
	F = l1
s:
	switch int32(0) {
	case 0:
		G = 1320
		goto e
	case 1:
		goto t
	default:
		n = 0
	}
u:
	if n == l {
		goto v
	}
	x = l - n
w:
	b = x
	c = w
p:
	if c == 0 {
		goto x
	}
	if c < b {
		goto y
	}
	y = b
z:
	if b == 0 {
		goto A
	}
	z = y
B:
	o = z
	goto a
c:
	g = *(*int64)(unsafe.Add(a, uint32(d)+256))
	if g <= 0 {
		o = f
		goto a
	}
	p = l0 + 1056
	Fn22200(m, p)
	a = m.M
	A = d + 224
	H = *(*int64)(unsafe.Add(a, uint32(p)))
	I = *(*int64)(unsafe.Add(a, uint32(A)))
	h = H - I
	if 9223372036854774 < h {
		goto C
	}
	if h < -9223372036854774 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	S = *(*int32)(unsafe.Add(a, uint32(A)+8))
	T = base.I32_div_s(R-S, int32(1000))
	e = base.I64_extend_i32_s(T) + h*1000
f:
	if g == e {
		goto E
	}
	r = g - e
F:
	return r
C:
	e = 9223372036854775807
	goto f
D:
	e = int64(-9223372036854775807 - 1)
	goto f
E:
	r = -1
	goto F
g:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+920))
	if s == 0 {
		goto G
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1029)))
	if V&1 == 0 {
		w = f
		l = s
		goto q
	}
	o = f
	goto a
G:
	return 0
h:
	i = 300000
	goto i
j:
	B = l0 + 1056
	Fn22200(m, B)
	a = m.M
	C = B
	goto k
d:
	J = Fn22202(m, C, l0+1072)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l0+D)))
	L = base.I64_div_s(J-K, int64(1000))
	j = L
	goto m
l:
	D = 1328
	goto d
n:
	k = -1
	goto o
r:
	E = l0 + 1056
	Fn22200(m, E)
	a = m.M
	F = E
	goto s
e:
	N = Fn22202(m, F, l0+1072)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(l0+G)))
	P = base.I64_div_s(N-O, int64(1000))
	n = P
	goto u
t:
	G = 1328
	goto e
v:
	x = -1
	goto w
x:
	return b
y:
	y = c
	goto z
A:
	z = c
	goto B
}
func Fn21484(m *base.Module, l0 int32) {
	a := m.M
	var g, o, c, p, f, h, d, b, i, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, j int32
	var k, G, l, n, e, H int64
	_ = p
	g = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	k = 1000000000
	p = Fn27780(m, g, k, c+8)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = base.I64_div_u_s(G, k)
	m.G0 = c + 16
	n = *(*int64)(unsafe.Add(a, uint32(l0)+1008))
	if base.B2i32(l < n)&base.B2i32(n != 9223372036854775807) == 0 {
		goto c
	}
d:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+1008)) = 9223372036854775807
	f = g
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0+f<<4)))
	if h != 0 {
		goto f
	}
g:
	j = f + 1
	if j != 63 {
		f = j
		goto e
	}
	goto d
f:
	d = h
h:
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if e == 0 {
		goto b
	}
	if e < l {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(l0)+1008))
	if H <= e {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1008)) = e
b:
	if i != 0 {
		d = i
		goto h
	}
	goto g
i:
	Fn21636(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, _consts[191]))
	m.T0[s].(func(*base.Module, int32))(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, _consts[191]))
	m.T0[v].(func(*base.Module, int32))(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, _consts[191]))
	m.T0[y].(func(*base.Module, int32))(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = *(*int32)(unsafe.Add(a, _consts[191]))
	m.T0[B].(func(*base.Module, int32))(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[191]))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, uint32(l0)+1016))
		*(*int32)(unsafe.Add(a, uint32(l0)+1016)) = F - 1
		goto b
	}
a:
	return
}
func Fn21561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, ad, j, ae, O, af, P, d, B, f, e, g, Q, ag, ah, ai int32
	var b, c, aj, k, ak, n, C, D, E, R, al, am, an, S, F, G int32
	var o, T, p, q, r, ao, ap, aq, U, s, V, W, X, h, i, t int32
	var H, I, J, Y, ar, as, at, Z, K, L, u, aa, v, w, x, au int32
	var av, aw, ab, y, z, N, A int32
	var ac, ax, ay, az int64
	_ = ae
	l = 0
	if l0 == l {
		goto j
	}
	ad = m.G0
	j = ad - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	ac = 1000000000
	ae = Fn27780(m, 0, ac, j+8)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ay = base.I64_div_u_s(ax, ac)
	m.G0 = j + 16
	O = l2 - 1
	if 2047 < uint32(O) {
		A = l
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P == 0 {
		A = l
		goto b
	}
	if af == 46 {
		goto k
	}
	d = l2
l:
	B = P
	f = 0
	e = l
m:
	g = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)+12))
	az = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if az <= ay {
		goto n
	}
	b = g + 25
	c = Fn28022(m, b)
	a = m.M
	if l3 == 0 {
		h = f
		i = e
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if aj&1 == 0 {
		h = f
		i = e
		goto a
	}
	if uint32(d) <= uint32(c) {
		h = f
		i = e
		goto a
	}
	k = l1 + (d - c)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k-1))))
	if ak != 46 {
		h = f
		i = e
		goto a
	}
	if k == 0 {
		goto g
	}
	if b == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c == 0 {
		goto o
	}
	if n == 0 {
		goto p
	}
	C = k + 1
	D = b
	E = c
	R = n
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[192]))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[192]))))
	if al != an {
		goto r
	}
	S = 1
	F = D + S
	G = E - S
	o = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if o == 0 {
		p = F
		q = o
		r = G
		goto c
	}
	T = 1
	if E != T {
		C = C + T
		D = F
		E = G
		R = o
		goto q
	}
	p = F
	q = o
	r = G
c:
	if r == 0 {
		goto s
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[192]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[192]))))
	s = base.B2i32(ao == aq)
d:
	V = base.B2i32(s != 0) & base.B2i32(uint32(e) < uint32(c))
	if V != 0 {
		goto t
	}
	W = f
u:
	if V != 0 {
		goto v
	}
	X = e
w:
	h = W
	i = X
a:
	if c != d {
		z = h
		N = i
		goto h
	}
	if l1 == 0 {
		goto i
	}
	if b == 0 {
		goto i
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d == 0 {
		goto x
	}
	if t == 0 {
		goto y
	}
	H = l1 + 1
	I = b
	J = d
	Y = t
z:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[192]))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[192]))))
	if ar != at {
		goto A
	}
	Z = 1
	K = I + Z
	L = J - Z
	u = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if u == 0 {
		v = K
		w = u
		x = L
		goto e
	}
	aa = 1
	if J != aa {
		H = H + aa
		I = K
		J = L
		Y = u
		goto z
	}
	v = K
	w = u
	x = L
e:
	if x == 0 {
		goto B
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[192]))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[192]))))
	y = base.B2i32(au == aw)
f:
	if y != 0 {
		A = g
		goto b
	}
	z = h
	N = i
h:
	if Q != 0 {
		B = Q
		f = z
		e = N
		goto m
	}
	A = z
b:
	return A
j:
	return 0
k:
	d = O
	goto l
n:
	Fn21636(m, g)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, _consts[191]))
	m.T0[ah].(func(*base.Module, int32))(m, g)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		z = f
		N = e
		goto h
	}
C:
	return 0
g:
	U = 0
	s = base.B2i32(k|b == U) & base.B2i32(c != U)
	goto d
o:
	p = b
	q = n
	r = c
	goto c
p:
	p = b
	q = n
	r = c
	goto c
r:
	s = 0
	goto d
s:
	s = 1
	goto d
t:
	W = g
	goto u
v:
	X = c
	goto w
i:
	ab = 0
	y = base.B2i32(l1|b == ab) & base.B2i32(d != ab)
	goto f
x:
	v = b
	w = t
	x = d
	goto e
y:
	v = b
	w = t
	x = d
	goto e
A:
	y = 0
	goto f
B:
	y = 1
	goto f
}
func Fn21597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, h, i, j, t, u, c, v, d, w, k, l, x int32
	var n, e, f, y, o, z, A, p, g int32
	q = m.G0
	b = q - 16
	m.G0 = b
	Fn21513(m, l0, 1, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	h = 100
	if uint32(s-h) < uint32(h) {
		goto e
	}
	i = 4
f:
	j = Fn21886(m, l0, i, l1, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto b
	}
	if uint32(l2) <= 307199 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	n = x + l2
	if n == 0 {
		goto c
	}
	e = n
	f = 307200
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn21514(m, l0, 8433034, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 56
b:
	m.G0 = b + 16
	return g
a:
	return 0
e:
	i = 36
	goto f
c:
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if uint32(z-100) <= 99 {
		goto h
	}
	p = o
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = p
	g = o
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2276))
	c = u + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+2276)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	d = v + l2
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	w = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = w + l2
	k = 307200
	if uint32(k) < uint32(d) {
		e = d
		f = k
		goto d
	}
	l = 6144000
	if uint32(l) < uint32(c) {
		e = c
		f = l
		goto d
	}
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	p = A
	goto i
}
func Fn21777(m *base.Module, l0 int32) int32 {
	a := m.M
	var T, b, U, k, l, n, o, p, q, r, s, c, t, u, e, v int32
	var w, x, V, y, z, A, B, C, D, E, F, d, G, H, f, I int32
	var J int32
	var K, g, L, W, N, O, h, P, X, Q, Y, i, R, j, S int64
	T = m.G0
	b = T - 32
	m.G0 = b
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2077)))
	if U&2 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1876))
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = b + 12
	n = b + 24
	K = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = K
	o = 8
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if uint32((q-58)&255) < 246 {
		e = o
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[193]))))
	if r == 0 {
		e = o
		goto d
	}
	s = r
	c = p + 1
	g = K
f:
	L = base.I64_extend_i32_u(s) & 15
	W = base.I64_div_s(9223372036854775807-L, int64(10))
	if W < g {
		goto g
	}
	N = g*10 + L
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((t-58)&255) < 246 {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[193]))))
	if u != 0 {
		s = u
		c = c + 1
		g = N
		goto f
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int64)(unsafe.Add(a, uint32(n))) = N
	e = 0
d:
	v = e
i:
	w = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if V == 45 {
		goto j
	}
	y = 5
k:
	if y != 0 {
		goto a
	}
	z = b + 12
	A = b + 16
	O = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = O
	B = 8
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32((D-58)&255) < 246 {
		f = B
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[193]))))
	if E == 0 {
		f = B
		goto e
	}
	F = E
	d = C + 1
	h = O
l:
	P = base.I64_extend_i32_u(F) & 15
	X = base.I64_div_s(9223372036854775807-P, int64(10))
	if X < h {
		goto m
	}
	Q = h*10 + P
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((G-58)&255) < 246 {
		goto n
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[193]))))
	if H != 0 {
		F = H
		d = d + 1
		h = Q
		goto l
	}
n:
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int64)(unsafe.Add(a, uint32(A))) = Q
	f = 0
e:
	I = f
o:
	if I != 0 {
		goto p
	}
	if v != 0 {
		goto q
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if R < j {
		goto a
	}
	S = R - j
	if S == 9223372036854775807 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = S + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = j
b:
	J = 0
r:
	m.G0 = b + 32
	return J
a:
	J = 33
	goto r
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = -1
	goto b
g:
	v = 7
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	y = 0
	goto k
m:
	I = 7
	goto o
p:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = Y
	goto b
q:
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if i == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+1880)) = 0 - i
	goto b
}
func Fn21848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, y, z int64
	var k, b, A, l, i, B, C, n, o, p, f, q, D, E, r, s int32
	var t, u, F, v, G, w, H, I, J, c, g, x, K, L, j, d int32
	var N, e int32
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	h = *(*int64)(unsafe.Add(a, uint32(l0)+464))
	if h != 0 {
		goto f
	}
	b = l2
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if A&32 != 0 {
		goto h
	}
i:
	u = Fn21965(m, l0, l1, b, 0, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if u == 0 {
		goto c
	}
	e = u
b:
	return e
f:
	if h < base.I64_extend_i32_u(l2-l3) {
		goto j
	}
	k = l2
k:
	b = k
	goto g
j:
	k = l3 + base.I32_wrap_i64(h)
	goto k
d:
	g = 0
	if c == g {
		e = g
		goto b
	}
	if l3 != 0 {
		goto l
	}
	j = c
m:
	if uint32(j) <= uint32(l3) {
		e = g
		goto b
	}
	d = j - l3
	Fn21513(m, l0, 4, l1+l3, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+144))
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = y + base.I64_extend_i32_u(d)
	if d != 0 {
		goto n
	}
o:
	e = g
	goto b
c:
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	c = J
	goto d
e:
	v = Fn21965(m, l0, l1, b, 1, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 0 {
		e = v
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if b != w {
		c = w
		goto d
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	I = H | 64
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(I)
	goto c
h:
	l = l0 + 212
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = base.B2i32(uint32(C) <= uint32(B))
q:
	if n != 0 {
		goto e
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == o {
		goto r
	}
	f = p
	q = o
s:
	D = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = D + q - E
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s != 0 {
		f = s
		q = r
		goto s
	}
	t = r
t:
	if t == b {
		goto e
	}
	goto i
p:
	n = 1
	goto q
r:
	t = 0
	goto t
a:
	return 0
l:
	if uint32(l3) < uint32(c) {
		goto u
	}
	x = c
v:
	Fn21513(m, l0, 2, l1, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l4)))
	j = L
	goto m
u:
	x = l3
	goto v
n:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+1096))
	*(*int64)(unsafe.Add(a, uint32(l0)+1096)) = z + base.I64_extend_i32_u(d)
	Fn21841(m, l0+1112, d)
	a = m.M
	goto o
}
func Fn22190(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var g, h, n, x, i, o, d, e int64
	var p, j, q, k, r, b, s, t, u, c, v, w, f, l int32
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	p = 8
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((q-58)&255) < 246 {
		l = p
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[193]))))
	if k == 0 {
		l = p
		goto b
	}
	if 10 <= l2 {
		goto c
	}
	u = k
	c = j + 1
	o = g
d:
	d = o*10 + base.I64_extend_i32_u(u)&15
	if l2 < d {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((v-58)&255) < 246 {
		f = c
		e = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[193]))))
	if w != 0 {
		u = w
		c = c + 1
		o = d
		goto d
	}
	f = c
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l1))) = e
	l = 0
b:
	return l
c:
	r = k
	b = j + 1
	h = g
f:
	n = base.I64_extend_i32_u(r) & 15
	x = base.I64_div_s(l2-n, int64(10))
	if x < h {
		goto g
	}
	i = h*10 + n
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((s-58)&255) < 246 {
		f = b
		e = i
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[193]))))
	if t != 0 {
		r = t
		b = b + 1
		h = i
		goto f
	}
	f = b
	e = i
	goto a
g:
	return 7
e:
	return 7
}
func Fn22268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, d, j, e, k, w, x, y, h, l, n, i, f, c, g int32
	var z, A, B, o, p, C, D, E, q, r, F, G, H, s, t, I int32
	var J, K, u int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	b = int32(uint32(v+7) >> 3)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) <= uint32(b) {
	} else {
		j = (d - b) & 3
		if j == 0 {
			n = b
			i = b + l1
		} else {
			e = 0
			for {
				k = e + (l1 + b)
				w = int32(*(*uint8)(unsafe.Add(a, uint32(e+l1))))
				x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
				y = w + x
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(y)
				h = e + 1
				if j != h {
					e = h
					continue
				}
				break
				break
			}
			l = h + b
			n = l
			i = l + l1
		}
		if 4294967292 < uint32(b-d) {
		} else {
			f = 0
			for {
				c = f + i
				g = i - b + f
				z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				B = z + A
				*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
				o = 1
				p = c + o
				C = int32(*(*uint8)(unsafe.Add(a, uint32(g+o))))
				D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				E = C + D
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(E)
				q = 2
				r = c + q
				F = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
				G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
				H = F + G
				*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(H)
				s = 3
				t = c + s
				I = int32(*(*uint8)(unsafe.Add(a, uint32(g+s))))
				J = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
				K = I + J
				*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(K)
				u = f + 4
				if d-n != u {
					f = u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22312(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, y, d, e, b, f, g, z, A, h, B, i, C, j, k int32
	var D, l, E, n, F, o, G, p, q, r, s, c, t, u, H, I int32
	var v int32
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if w != 16 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	d = x * y
	if d == 0 {
		goto a
	}
	e = d & 3
	if 4 <= uint32(d) {
		goto b
	}
	r = l1
c:
	s = e
	c = r
d:
	t = 1
	u = c + t
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(H)
	v = s - t
	if v != 0 {
		s = v
		c = c + 2
		goto d
	}
a:
	return
b:
	b = l1
	f = d & -4
e:
	g = b + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	h = b + 2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = b + 3
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(B)
	j = 4
	k = b + j
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = b + 5
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(D)
	n = b + 6
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = b + 7
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(F)
	p = b + 8
	q = f - j
	if q != 0 {
		b = p
		f = q
		goto e
	}
	if e == 0 {
		goto a
	}
	r = p
	goto c
}
func Fn22325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, c, r, b, e, s, h, t, i, u, v, w, x, y, f, z int32
	var j, k, A, l, B, C, D, n, o, E, p, F, G, g, q, H int32
	var I int32
	d = l1
	c = l3
	r = m.G0
	b = r - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
e:
	Fn22232(m, l0, 8693504)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if c < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(d)
	e = 8
	s = int32(uint32(d) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(s)
	h = 16
	t = int32(uint32(d) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(t)
	i = 24
	u = int32(uint32(d) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(c)
	v = int32(uint32(c) >> (uint(e) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(v)
	w = int32(uint32(c) >> (uint(h) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(w)
	x = int32(uint32(c) >> (uint(i) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(x)
	Fn22317(m, l0, b+4, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = d
	f = 0
	z = Fn13342(m, f, f, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = z
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	k = 768
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if A&32 != 0 {
		goto f
	}
	l = base.B2i32(j&2048 == 0)
g:
	if l == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	C = Fn13342(m, B, b+8, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = C
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	if l2 == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	Fn22317(m, l0, l2, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 768
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if E&32 != 0 {
		goto i
	}
	p = base.B2i32(n&2048 == 0)
j:
	if p == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	G = Fn13342(m, F, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = G
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	g = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(q)%32)) ^ base.I32_rotr(g, q)
	Fn22317(m, l0, b+12, 4)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto d
	}
b:
	return
f:
	l = base.B2i32(j&k != k)
	goto g
i:
	p = base.B2i32(n&o != o)
	goto j
}
func Fn22330(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, s, b, g, t, u, v, w, d, x, h, i, y, j, z, A int32
	var e, k, B, C, l, n, D, o, E, F, p, q, f, r, G int32
	c = l2
	s = m.G0
	b = s - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	if 0 < c {
		goto e
	}
f:
	if l0 != 0 {
		goto g
	}
b:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 34
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1716082789
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(c)
	g = 8
	t = int32(uint32(c) >> (uint(g) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(t)
	u = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(u)
	v = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(v)
	Fn22317(m, l0, b+4, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+388)) = 1700284774
	d = 0
	x = Fn13342(m, d, d, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = x
	h = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	i = 768
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if y&32 != 0 {
		goto h
	}
	j = base.B2i32(h&2048 == 0)
i:
	if j == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	A = Fn13342(m, z, b+8, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = A
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 66
	goto d
a:
	return
h:
	j = base.B2i32(h&i != i)
	goto i
e:
	e = l1
	k = c
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(B)
	if l0 != 0 {
		goto l
	}
m:
	p = 1
	q = k - p
	if q != 0 {
		e = e + p
		k = q
		goto k
	}
	goto f
l:
	Fn22317(m, l0, b+3, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	n = 768
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if D&32 != 0 {
		goto n
	}
	o = base.B2i32(l&2048 == 0)
o:
	if o == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	F = Fn13342(m, E, b+3, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = F
p:
	goto m
n:
	o = base.B2i32(l&n != n)
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 130
	f = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	r = 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(r)%32)) ^ base.I32_rotr(f, r)
	Fn22317(m, l0, b+12, 4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22338(m *base.Module, l0 int32) {
	a := m.M
	var b, q, r, s, t, u, n, v, d, e, f, g, h, i, j, k int32
	var l, c, o, p, w int32
	b = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < b {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+352))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		n = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 8192)
		a = m.M
		v = m.ExcPending
		if v != 0 {
			return
		}
		*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
		d = b
		e = 8421375
		f = b
		g = 32768
		h = b
		i = b
		j = b
		k = b
		l = b
		for {
			c = l + n
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = j
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = i
			*(*int32)(unsafe.Add(a, uint32(c+3072))) = h
			*(*int32)(unsafe.Add(a, uint32(c+2048))) = g
			o = 1024
			*(*int32)(unsafe.Add(a, uint32(c+o))) = f
			p = l + 4
			if p != o {
				d = d + 19595
				e = e + 32768
				f = f + 38470
				g = g + 7471
				h = h - 11059
				i = i - 21709
				j = j - 27439
				k = k - 5329
				l = p
				continue
			}
			break
			break
		}
		w = m.G0
		m.G0 = w + 32
		return
	}
}
func Fn22478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, i, c, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, b, f, B, C, D, g, E, F int32
	var G, H int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 0 {
		goto b
	}
	c = d
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(j)
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+15)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+14)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+13)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+11)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	b = k + (l + (n + (o + (p + (q + (r + (s + (t + (u + (v + (w + (x + (y + (z + A))))))))))))))
	if uint32(b-257) <= 4294967039 {
		goto d
	}
e:
	if b != 0 {
		goto f
	}
g:
	g = 256 - b
	if g != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(F)+276)) = 0
b:
	return
a:
	e = Fn22476(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = e
		c = e
		goto c
	}
j:
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 8
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto j
	}
	goto e
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, D+17, l3, b)
	goto g
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryFill(m, E+b+17, int32(0), g)
	goto i
}
func Fn22491(m *base.Module, l0 int32) {
	a := m.M
	var e, f, b, g, h, t, u, c, i, v, j, w, k, x, l, n int32
	var y, z, A, B, C, o, p, D, E, q, d, F, G, r, s int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		goto d
	}
e:
	return
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[198]))))
	b = f - 1
	if 16 <= uint32(f) {
		goto f
	}
g:
	c = b << 4
	i = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto h
	}
	l = 2
	n = *(*int32)(unsafe.Add(a, uint32(l0+i<<(uint(l)%32)+92)))
	y = *(*int32)(unsafe.Add(a, uint32(n+c<<(uint(l)%32))))
	z = int32(*(*int8)(unsafe.Add(a, uint32(c+n+1024))))
	Fn22490(m, l0, y, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
i:
	if b != 0 {
		goto j
	}
b:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if p == o {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	q = p
	d = E
k:
	F = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	Fn22490(m, l0, F, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 1
	s = q - r
	if s != 0 {
		q = s
		d = d + r
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	goto e
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 40
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[t].(func(*base.Module, int32))(m, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto g
	}
a:
	return
h:
	j = 2
	w = *(*int32)(unsafe.Add(a, uint32(l0+i<<(uint(j)%32)+108)))
	k = w + c<<(uint(j)%32)
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	Fn22490(m, l0, B, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn22541(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, u, v, w, x, y, h int32
	var z, A, B, C, c, d, e, f, g, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	h = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, 1024)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = 0
	d = -11728000
	e = -14831872
	f = 5990656
	g = 2919680
b:
	i = 16
	*(*int32)(unsafe.Add(a, uint32(c+C))) = d >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+A))) = f
	*(*int32)(unsafe.Add(a, uint32(c+B))) = e >> (uint(i) % 32)
	*(*int32)(unsafe.Add(a, uint32(c+h))) = g
	j = c + 4
	if j != 1024 {
		c = j
		d = d + 91881
		e = e + 116130
		f = f - 46802
		g = g - 22554
		goto b
	}
	return
a:
	return
}
func Fn22610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, F, k, l, f, G, n, o, g, p, q, r, s, t, u, h int32
	var v, b, c, d, w, x, i, H, y, z, A, B, I, C, D, j int32
	var E int32
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = e + F
	l = k & 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	f = l5 - 1
	if f == 0 {
	} else {
		if f&1 == 0 {
			p = e
			q = l2
			r = l3
			s = l4
			t = l
			u = f
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			n = *(*int32)(unsafe.Add(a, uint32(l3)+4))
			o = (G + k + int32(uint32(n-e)>>1)) & 65535
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = o
			g = 4
			p = n
			q = l2 + g
			r = l3 + g
			s = l4 + g
			t = o
			u = l5 - 2
		}
		if l5 == 2 {
		} else {
			h = 8
			v = p
			b = q + h
			c = r + h
			d = s + h
			w = t
			x = u
			for {
				i = 4
				H = *(*int32)(unsafe.Add(a, uint32(b-i)))
				y = *(*int32)(unsafe.Add(a, uint32(c-i)))
				z = 1
				A = H + w + int32(uint32(y-v)>>(uint(z)%32))
				B = 65535
				*(*int32)(unsafe.Add(a, uint32(d-i))) = A & B
				I = *(*int32)(unsafe.Add(a, uint32(b)))
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = (I + A + int32(uint32(C-y)>>(uint(z)%32))) & B
				*(*int32)(unsafe.Add(a, uint32(d))) = D
				j = 8
				E = x - 2
				if E != 0 {
					v = C
					b = b + j
					c = c + j
					d = d + j
					w = D
					x = E
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, h, i, j, k, l, f, g, C, D, n, o, p, q, r, s int32
	var t, c, u, d, v, e, E, F, w, G, H, x, I, J, y, K int32
	var L, z, A, B int32
	if l4 <= 0 {
	} else {
		b = l5 << 1
		h = 2
		i = l0 + l1<<(uint(h)%32)
		j = l2 + l3<<(uint(h)%32)
		k = l4 & 3
		if k == 0 {
			r = l4
			s = j
			t = i
		} else {
			l = k
			f = j
			g = i
			for {
				if b != 0 {
					C = *(*int32)(unsafe.Add(a, uint32(f)))
					D = *(*int32)(unsafe.Add(a, uint32(g)))
					base.MemoryCopy(m, C, D, b)
				} else {
				}
				n = 4
				o = f + n
				p = g + n
				q = l - 1
				if q != 0 {
					l = q
					f = o
					g = p
					continue
				}
				break
				break
			}
			r = l4 & -4
			s = o
			t = p
		}
		if uint32(l4) < 4 {
		} else {
			c = s
			u = r + 4
			d = t
			for {
				v = 0
				e = base.B2i32(b == v)
				if e == v {
					E = *(*int32)(unsafe.Add(a, uint32(c)))
					F = *(*int32)(unsafe.Add(a, uint32(d)))
					base.MemoryCopy(m, E, F, b)
				} else {
				}
				if e == 0 {
					w = 4
					G = *(*int32)(unsafe.Add(a, uint32(c+w)))
					H = *(*int32)(unsafe.Add(a, uint32(d+w)))
					base.MemoryCopy(m, G, H, b)
				} else {
				}
				if e == 0 {
					x = 8
					I = *(*int32)(unsafe.Add(a, uint32(c+x)))
					J = *(*int32)(unsafe.Add(a, uint32(d+x)))
					base.MemoryCopy(m, I, J, b)
				} else {
				}
				if e == 0 {
					y = 12
					K = *(*int32)(unsafe.Add(a, uint32(c+y)))
					L = *(*int32)(unsafe.Add(a, uint32(d+y)))
					base.MemoryCopy(m, K, L, b)
				} else {
				}
				z = 16
				A = 4
				B = u - A
				if A < B {
					c = c + z
					u = B
					d = d + z
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22955(m *base.Module, l0 float64, l1 int32, l2 int32) {
	a := m.M
	var B, C, D, E, v, b, Q, p, q, R, S, T, U, g, V, r float64
	var s, W, X, Y, Z, h, F, G, H, j, aa, ab, ac, ad, t, e float64
	var f, c, w, d, I, J, ae, af, K, L, x, u, N float64
	var ag, k, y, ah, ai, l, z, aj, ak, n, A, al, i, o, O int32
	var P int64
	B = base.F64_mul(base.F64_add(l0, float64(-2.4478915e+06)), float64(0.017202791632524146))
	C = float64(6.283185307179586)
	D = float64(-6.283185307179586)
	E = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(B, C)), D), B), float64(4.87650757829735)), float64(-4.935239984568769))
	v = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(E, C)), D), E)
	*(*float64)(unsafe.Add(a, uint32(l2))) = v
	b = v
g:
	ag = m.G0
	k = ag - 16
	m.G0 = k
	y = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(y) <= 1072243195 {
		goto h
	}
	if 2146435072 <= uint32(y) {
		g = base.F64_sub(b, b)
		goto a
	}
	ah = Fn27895(m, b, k)
	a = m.M
	p = *(*float64)(unsafe.Add(a, uint32(k)+8))
	q = *(*float64)(unsafe.Add(a, uint32(k)))
	switch ah&3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	R = Fn27894(m, q, p)
	a = m.M
	g = R
a:
	m.G0 = k + 16
	ai = m.G0
	l = ai - 16
	m.G0 = l
	z = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(z) <= 1072243195 {
		goto l
	}
	if 2146435072 <= uint32(z) {
		goto m
	}
	aj = Fn27895(m, b, l)
	a = m.M
	r = *(*float64)(unsafe.Add(a, uint32(l)+8))
	s = *(*float64)(unsafe.Add(a, uint32(l)))
	switch aj&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	W = Fn27896(m, s, r, 1)
	a = m.M
	h = W
b:
	m.G0 = l + 16
	F = float64(-0.016713)
	G = base.F64_sub(base.F64_add(base.F64_mul(h, F), b), v)
	H = base.F64_sub(b, base.F64_div(G, base.F64_add(base.F64_mul(g, F), float64(1))))
	if base.F64_gt(base.F64_abs(G), float64(1e-05)) != 0 {
		b = H
		goto g
	}
	j = base.F64_mul(H, float64(0.5))
	ak = m.G0
	n = ak - 16
	m.G0 = n
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if uint32(A) <= 1072243195 {
		goto q
	}
	if 2146435072 <= uint32(A) {
		goto r
	}
	al = Fn27895(m, j, n)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(n)))
	ac = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ad = Fn27921(m, ab, ac, al&1)
	a = m.M
	t = ad
d:
	m.G0 = n + 16
	e = base.F64_mul(t, float64(1.016855026112798))
	P = base.I64_reinterpret_f64(e)
	i = base.I32_wrap_i64(int64(uint64(P)>>32)) & 2147483647
	if 1141899264 <= uint32(i) {
		goto s
	}
	if uint32(i) <= 1071382527 {
		goto t
	}
	f = base.F64_abs(e)
	if uint32(i) <= 1072889855 {
		goto u
	}
	if uint32(i) <= 1073971199 {
		goto v
	}
	c = base.F64_div(float64(-1), f)
	o = 3
c:
	w = base.F64_mul(c, c)
	d = base.F64_mul(w, w)
	I = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	J = base.F64_mul(w, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(i) <= 1071382527 {
		goto w
	}
	O = o << 3
	ae = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[199])))
	af = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[200])))
	K = base.F64_sub(ae, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(I, J)), af), c))
	if P < 0 {
		goto x
	}
	L = K
y:
	x = L
e:
	u = x
f:
	N = base.F64_add(base.F64_add(u, u), float64(4.935239984568769))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(N, float64(6.283185307179586))), float64(-6.283185307179586)), N)
	return
h:
	if uint32(y) < 1044816030 {
		g = float64(1)
		goto a
	}
	Q = Fn27894(m, b, float64(0))
	a = m.M
	g = Q
	goto a
k:
	U = Fn27896(m, q, p, 1)
	a = m.M
	g = U
	goto a
j:
	T = Fn27894(m, q, p)
	a = m.M
	g = base.F64_neg(T)
	goto a
i:
	S = Fn27896(m, q, p, 1)
	a = m.M
	g = base.F64_neg(S)
	goto a
l:
	if uint32(z) < 1045430272 {
		h = b
		goto b
	}
	V = Fn27896(m, b, float64(0), 0)
	a = m.M
	h = V
	goto b
m:
	h = base.F64_sub(b, b)
	goto b
p:
	Z = Fn27894(m, s, r)
	a = m.M
	h = base.F64_neg(Z)
	goto b
o:
	Y = Fn27896(m, s, r, 1)
	a = m.M
	h = base.F64_neg(Y)
	goto b
n:
	X = Fn27894(m, s, r)
	a = m.M
	h = X
	goto b
q:
	if uint32(A) < 1044381696 {
		t = j
		goto d
	}
	aa = Fn27921(m, j, float64(0), 0)
	a = m.M
	t = aa
	goto d
r:
	t = base.F64_sub(j, j)
	goto d
s:
	if base.F64_ne(e, e) != 0 {
		x = e
		goto e
	}
	u = base.F64_copysign(float64(1.5707963267948966), e)
	goto f
t:
	if 1044381696 <= uint32(i) {
		c = e
		o = -1
		goto c
	}
	x = e
	goto e
u:
	if !(uint32(i) <= 1072037887) {
		c = base.F64_div(base.F64_add(f, float64(-1)), base.F64_add(f, float64(1)))
		o = 1
		goto c
	}
	c = base.F64_div(base.F64_add(base.F64_add(f, f), float64(-1)), base.F64_add(f, float64(2)))
	o = 0
	goto c
v:
	c = base.F64_div(base.F64_add(f, float64(-1.5)), base.F64_add(base.F64_mul(f, float64(1.5)), float64(1)))
	o = 2
	goto c
w:
	u = base.F64_sub(c, base.F64_mul(c, base.F64_add(I, J)))
	goto f
x:
	L = base.F64_neg(K)
	goto y
}
func Fn23140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, p, q, r, j, b, s, g, d, h, f, t, k, u, v int32
	var w, x, y, l, z, i, A, n, B, C, D, E, F, G, H int32
	var e int64
	_, _, _, _, _ = s, u, C, E, G
	o = m.G0
	c = o - 400
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q == 0 {
		goto d
	}
	j = 8
	b = c + j
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897712
	s = Fn23272(m, c+12)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23913396
	d = c + 296
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910404
	f = c + 360
	t = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(t)
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9357320
	u = Fn23600(m, d, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, w+752, b, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < y {
		goto c
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = Fn23308(m, c+376, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l < 0 {
		goto e
	}
	n = l >> 5
f:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	Fn23299(m, b, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn23309(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 24309368
	E = Fn23295(m, b, c+376, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn23827(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 400
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26696(m, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return 0
e:
	n = z
	goto f
}
func Fn23141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, q, r, s, t, i, c, j, h, u, k, v, w, x, y int32
	var z, l, A, B, C, d, e, n, f, D, o, E, F, G, H, I int32
	var g int64
	_, _, _, _ = t, v, F, H
	p = m.G0
	b = p - 384
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < q {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if r == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897712
	t = Fn23272(m, b+4)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23913396
	c = b + 288
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	h = b + 352
	u = 17
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(u)
	k = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9357320
	v = Fn23600(m, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, x+752, b, l4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < z {
		goto a
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	B = Fn23298(m, b, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l < 0 {
		goto e
	}
	d = l >> 5
f:
	if d == 0 {
		goto a
	}
	if B == 0 {
		goto a
	}
	e = b + 368
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = 23897860
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D == -1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o == -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + o
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E + d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 24309368
	F = Fn23295(m, b, b+368, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = Fn23827(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
c:
	m.G0 = b + 384
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26696(m, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
b:
	return 0
e:
	d = A
	goto f
}
func Fn23164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, d, o, f, B, p, C, i, D, j, q, E, r, F, G int32
	var s, H, I, h, J, t, u, v, K, k, l, L, n, c, w, g int32
	var e, N, O, x, y, z, P, Q, R, S, T, U, V, W int32
	_, _ = Q, S
	A = m.G0
	b = A + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto c
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	f = base.I32_extend16_s(o)
	if o&1 != 0 {
		goto e
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+384)))
	if p&1 != 0 {
		h = f
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f < 0 {
		goto f
	}
	i = f >> 5
g:
	D = *(*int32)(unsafe.Add(a, uint32(d)+388))
	j = base.I32_extend16_s(p)
	if j < 0 {
		goto h
	}
	q = j >> 5
i:
	if i != q {
		h = f
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+396))
	if j&2 != 0 {
		goto j
	}
	r = E
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if G&2 != 0 {
		goto l
	}
	s = F
m:
	H = Fn28009(m, s, r, i<<1)
	a = m.M
	if H == 0 {
		goto c
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	h = I
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = base.I32_extend16_s(h)
	if t < 0 {
		goto n
	}
	u = t >> 5
o:
	if 0 < u {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn26696(m, U+380)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	Fn23113(m, l0, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
e:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d)+384)))
	if B&1 == 0 {
		h = f
		goto d
	}
	goto c
f:
	i = C
	goto g
h:
	q = D
	goto i
j:
	r = d + 386
	goto k
l:
	s = l1 + 6
	goto m
n:
	u = J
	goto o
p:
	v = 0
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if k < v {
		goto r
	}
	l = k >> 5
s:
	if uint32(l) <= uint32(v) {
		g = 65535
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k&2 != 0 {
		goto t
	}
	n = L
u:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(n+0))))
	if c&63488 != 55296 {
		g = c
		goto b
	}
	if c&1024 == 0 {
		goto v
	}
	g = c
b:
	e = g
w:
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	if uint32(e) <= 65535 {
		goto x
	}
	if 1114111 < uint32(e) {
		goto y
	}
	O = int32(uint32(e)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(O)
	x = e&1023 | -9216
	y = 8
	z = 66
z:
	*(*uint16)(unsafe.Add(a, uint32(b+y))) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(z)
y:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = Fn26722(m, P+380, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = Fn26714(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto q
r:
	l = K
	goto s
t:
	n = l1 + 6
	goto u
v:
	if 1 == l {
		g = c
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(n+2))))
	if w&64512 != 56320 {
		g = c
		goto b
	}
	e = c<<10 + w - 56613888
	goto w
x:
	x = e
	y = 6
	z = 34
	goto z
a:
	return
}
func Fn23278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, j, d, k, f, h, s, i, t, g, e, b, l, u int32
	var n, o, c int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r != 0 {
		goto c
	}
	j = l0 + 4
d:
	d = p<<1 + j
	k = 1
	f = l1 - k
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d+f<<(uint(k)%32)))))
	if l1 < 2 {
		g = h
		e = f
		goto b
	}
	if h&64512 != 56320 {
		g = h
		e = f
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1<<1-4))))
	if s&64512 == 55296 {
		goto e
	}
	i = f
f:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+i<<1))))
	g = t
	e = i
b:
	b = g & 65535
	if g&63488 != 55296 {
		c = b
		goto a
	}
	if b&1024 == 0 {
		goto g
	}
	if e <= 0 {
		c = b
		goto a
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d+e<<1-2))))
	if o&64512 != 55296 {
		c = b
		goto a
	}
	c = b + o<<10 - 56613888
a:
	return c
c:
	j = q
	goto d
e:
	i = l1 - 2
	goto f
g:
	l = e + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if l == u {
		c = b
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d+l<<1))))
	if n&64512 != 56320 {
		c = b
		goto a
	}
	return b<<10 + n - 56613888
}
func Fn23315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F, G, f, H, I, J, K, g, b, L, N, h, i, O int32
	var P, d, Q, R int32
	var S, T, j, U int64
	var c, k, l, e float64
	_, _, _ = v, z, L
	n = Fn25586(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 0
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23884776
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	s = r & 65528
	*(*uint16)(unsafe.Add(a, uint32(l0)+141)) = uint16(s)
	t = Fn25608(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25595(m, l0+160, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn25608(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn25595(m, l0+196, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B <= 0 {
		goto e
	}
c:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+248)) = uint16(J)
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = 6794640561433
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = -4420782155791597568
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23898060
	K = m.G0
	g = 16
	b = K - g
	m.G0 = b
	L = Fn27771(m, b)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + g
	j = 1000
	U = base.I64_div_s(T, j)
	c = base.F64_convert_i64_s(S*j + U)
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= 0 {
		goto f
	}
b:
	return l0
a:
	return 0
e:
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	D = C & 240
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(D)
	E = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	f = m.T0[G].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = f
	if f == 0 {
		goto g
	}
	Fn22862(m, l0, n, 0, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
f:
	k = float64(1.838821689216e+17)
	if base.F64_gt(c, k) != 0 {
		goto i
	}
	l = float64(-1.84303902528e+17)
	if base.F64_lt(c, l) != 0 {
		goto j
	}
	O = Fn25785(m, c)
	a = m.M
	if O != 0 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	e = c
	d = P
d:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = e
	Q = d&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(Q)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(R)
	goto b
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if h&16 != 0 {
		e = k
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
j:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if i&16 != 0 {
		e = l
		d = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
}
func Fn23325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, e, r, s, t, u, v, w, x, y, g, z, A, B, C, h int32
	var D, E, b, i, j, F, d int32
	var c, k, G, l, H, n, o, I, p, J, q int64
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+249)) = uint8(f)
	e = Fn22932(m, l0, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		d = f
		goto a
	}
	if l1 != 3 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if t != u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if e < v {
		goto b
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+249)) = uint8(w)
	x = Fn22932(m, l0, 3, l2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		return x
	}
c:
	return 0
a:
	return d
b:
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0)+248)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if g != base.B2i32(z <= e) {
		goto d
	}
	b = e
	i = g
e:
	if i&255 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if j != F {
		goto g
	}
	c = base.I64_extend_i32_s(j) - 1
	k = 400
	if 0 <= c {
		goto h
	}
	l = 1
	H = base.I64_div_s(c+l, k)
	n = H - l
i:
	o = 100
	if 0 <= c {
		goto j
	}
	p = 1
	J = base.I64_div_s(c+p, o)
	q = J - p
k:
	switch l1 - 4 {
	case 0:
		goto l
	default:
		d = b
		goto a
	case 2:
		goto m
	}
d:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+249)) = uint8(A)
	B = Fn22932(m, l0, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	h = 0
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < D {
		d = h
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+248)))
	b = B
	i = E
	goto e
f:
	return b
g:
	return b
h:
	G = base.I64_div_s(c, k)
	n = G
	goto i
j:
	I = base.I64_div_s(c, o)
	q = I
	goto k
l:
	d = b + 14
	goto a
m:
	return b + base.I32_wrap_i64(q-n) - 2
}
func Fn23530(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, r, b, i, c, f, j, k, g, l, h, s, n, d, t, o int32
	var p, u, q, v, w, x, y int32
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	if l1 < e {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	c = e
	f = e
d:
	if c != 0 {
		goto e
	}
	g = 0
f:
	l = g
	h = i + 16 + g<<4
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	n = 1
	d = l + n
	switch s - n {
	case 0:
		goto b
	default:
		l = d
		h = h + 16
		goto g
	case 4:
		goto h
	}
c:
	m.G0 = b + 16
	return
b:
	if l2 == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32))(m, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn23525(m, l0, d, l2, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if o == 0 {
		goto j
	}
	q = o
k:
	Fn26450(m, q, d, 1, b+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(i+c<<4)+12))
	if c < j {
		goto l
	}
	k = c
m:
	g = k
	goto f
l:
	k = j
	goto m
h:
	if d-1 < -1 {
		goto b
	}
	if l1 != f {
		c = d
		f = f + 1
		goto d
	}
	goto i
a:
	return
j:
	p = Fn26433(m, 15621, 15622, 0, b+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = p
	q = p
	goto k
}
func Fn23665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, d, o, p, e, q, r, f, s, g, h, t, i, j, k int32
	var l, u, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o < 0 {
		goto d
	}
e:
	if o <= 0 {
		goto b
	}
	if 0 <= n {
		goto b
	}
	return -1
a:
	return b
d:
	if 0 < n {
		b = 1
		goto a
	}
	goto e
b:
	p = *(*int32)(unsafe.Add(a, _consts[201]))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 2
	r = *(*int32)(unsafe.Add(a, uint32(p+e<<(uint(q)%32))))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(p+f<<(uint(q)%32))))
	if r < s {
		goto f
	}
	g = 1
	if s < r {
		b = g
		goto a
	}
	if e < f {
		goto g
	}
	if f < e {
		b = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = h + 51
	if uint32(t) < 4294967288 {
		goto h
	}
	i = h*3 + 180
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = j + 59
	if uint32(k) < 8 {
		goto j
	}
	l = j - 30
k:
	if i < l {
		b = g
		goto a
	}
	if l < i {
		b = -1
		goto a
	}
	u = base.B2i32(4294967287 < uint32(t))
	if u == 0 {
		goto l
	}
c:
	b = 0 - u&base.B2i32(7 < uint32(k))
	goto a
f:
	return -1
g:
	return -1
h:
	i = h - 30
	goto i
j:
	l = j*3 + 180
	goto k
l:
	if uint32(k) < 8 {
		b = 1
		goto a
	}
	goto c
	goto c
}
func Fn23798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, H, d, I, J, K, L, t, u, v, b, w, N, x, y, e int32
	var z, O, P, Q, R, f, S, T, U, V, A, h, B, k, p, W int32
	var q, X, l, i, c, C, Y, D, E, g, F, Z, aa, ab, ac, j int32
	var G, n, ad, ae, af, r, ag, ah, ai, aj, s, ak, al int32
	_ = ai
	o = 0
	H = m.G0
	d = H + -64
	m.G0 = d
	if l3 <= l2 {
		j = o
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if I&1 != 0 {
		f = o
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if L != 0 {
		goto g
	}
	t = l1 + 4
h:
	u = J<<1 + t
	v = u + l2<<1
	b = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if b&63488 != 55296 {
		e = b
		goto b
	}
	if b&1024 == 0 {
		goto i
	}
	if l2 <= 0 {
		e = b
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(v-2))))
	if y&64512 != 55296 {
		e = b
		goto b
	}
	e = b + y<<10 - 56613888
b:
	z = e
j:
	O = Fn26618(m, l0+284, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		f = o
		goto e
	}
	Q = Fn23281(m, l1, l2, l0+436, 0, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	f = Q
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+520)))
	if S&1 != 0 {
		j = f
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V != 0 {
		goto k
	}
	A = l1 + 4
l:
	h = T<<1 + A
	B = 1
	k = l3 - B
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h+k<<(uint(B)%32)))))
	if l3 < 2 {
		l = p
		i = k
		goto f
	}
	if p&64512 != 56320 {
		l = p
		i = k
		goto f
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(h+l3<<1-4))))
	if W&64512 == 55296 {
		goto m
	}
	q = k
n:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(h+q<<1))))
	l = X
	i = q
f:
	c = l & 65535
	if l&63488 != 55296 {
		g = c
		goto c
	}
	if c&1024 == 0 {
		goto o
	}
	if i <= 0 {
		g = c
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(h+i<<1-2))))
	if E&64512 != 55296 {
		g = c
		goto c
	}
	g = c + E<<10 - 56613888
c:
	F = g
p:
	Z = Fn26618(m, l0+500, F)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		j = f
		goto d
	}
	ab = Fn23281(m, l1, l3+f, l0+652, 0, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	j = ab + f
d:
	G = l3 + j
	n = Fn23284(m, l1, l2, l0+4, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+268)))
	if ae == 1 {
		goto q
	}
	s = n
r:
	ak = Fn23284(m, l1, s+G, l0+136, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	m.G0 = d - -64
	return ak + (s + j)
g:
	t = K
	goto h
i:
	w = l2 + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if w == N {
		e = b
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(u+w<<1))))
	if x&64512 != 56320 {
		e = b
		goto b
	}
	z = b<<10 + x - 56613888
	goto j
a:
	return 0
k:
	A = U
	goto l
m:
	q = l3 - 2
	goto n
o:
	C = i + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	if C == Y {
		g = c
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(h+C<<1))))
	if D&64512 != 56320 {
		g = c
		goto c
	}
	F = c<<10 + D - 56613888
	goto p
q:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24309316
	r = 0
	ag = Fn23283(m, l1, l2+n, n+G, d, r, r, r, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26714(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	s = ag + n
	goto r
}
func Fn23929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, j, g, k, l, n, o, p, q, h, d, e, c, f, r, s int32
	var t, u, v, w, x, y, z, i, A int32
	var B float64
	var C int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2)+396)) = b
	j = *(*int32)(unsafe.Add(a, uint32(l2)+356))
	if j < b {
		goto d
	}
	h = b
e:
	if h <= 0 {
		goto a
	}
	d = 0
	e = d
	c = d
	f = d
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r+c)))
	t = *(*int32)(unsafe.Add(a, uint32(s+8)+24))
	switch t - 1 {
	case 0:
		goto g
	default:
	case 4:
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if b <= 0 {
		goto a
	}
	g = Fn25472(m, b<<3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+360)))
	if l != 0 {
		goto i
	}
j:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+360)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l2)+356)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+352)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	h = q
	goto e
b:
	return
i:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	Fn25474(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto j
c:
	if base.B2i32(l3 <= d) == 0 {
		goto a
	}
	i = e + 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+396))
	if i < A {
		e = i
		c = c + 4
		f = f + 8
		goto f
	}
	goto a
h:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+352))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+c)))
	C = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(x+f))) = C
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+c)))
	B = *(*float64)(unsafe.Add(a, uint32(v)+16))
	Fn23633(m, l1, B)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+392)) = e
	goto c
}
func Fn24188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 float64, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var h, b, i, j, k, e, l, n, o, p, c, q, r, s, t, u int32
	var v, w, x, d, y, z, A, B, C, D, E, F, f, G, g int32
	var H, I, J float64
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+48))
	H = m.T0[j].(func(*base.Module, int32, float64) float64)(m, l0, l4)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+80))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, d, l1, l8, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B != 0 {
		goto d
	}
	f = 0
	Fn23255(m, l8, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = f
e:
	m.G0 = b + 16
	return g
a:
	return 0
c:
	Fn24176(m, e, l1, l2, H, l6, l7, l8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l5 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+120)))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn23981(m, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r <= 0 {
		goto f
	}
	if c == 0 {
		goto b
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+80))
	m.T0[t].(func(*base.Module, int32, int32, int32, int32))(m, c, l1, l8, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	I = Fn23252(m, l8, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	J = m.T0[E].(func(*base.Module, int32, float64, float64) float64)(m, l0, I, l3)
	a = m.M
	Fn23254(m, l8, J)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 1
	goto e
}
func Fn24260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, f, h, b, q, g, r, s, e, i, t, j, k, u, v, w int32
	var d, x, l, c, y, z, A, n, B, C, o, D, E int32
	_, _, _ = r, u, D
	p = m.G0
	f = p + -64
	m.G0 = f
	if l3 != 0 {
		goto d
	}
e:
	m.G0 = f - -64
	return
d:
	if l1 < l2 {
		goto f
	}
	h = l1
g:
	b = Fn26707(m, f, l0+324)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = l1
h:
	r = Fn26725(m, b, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if e != 0 {
		goto i
	}
j:
	Fn26633(m, l3, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+328)))
	if l < 0 {
		goto k
	}
	c = l >> 5
l:
	if c != 0 {
		goto c
	}
	if d&1 == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&1 != 0 {
		goto m
	}
b:
	o = g + 1
	if h+1 != o {
		g = o
		goto h
	}
	D = Fn26714(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
f:
	h = l2
	goto g
a:
	return
i:
	i = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if j < i {
		goto n
	}
	k = j >> 5
o:
	u = Fn26753(m, b, e, i, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
n:
	k = t
	goto o
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d < 0 {
		goto p
	}
	n = d >> 5
q:
	if uint32(n) <= uint32(c) {
		goto b
	}
	if c <= 1023 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	C = d | 65504
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(C)
	goto b
k:
	c = x
	goto l
m:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(z)
	goto b
p:
	n = A
	goto q
r:
	B = d&31 | c<<5
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(B)
	goto b
}
func Fn24280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, s, t, u, j, v, k, w, l, d, x, e, n, o, y int32
	var p, z, A, q, B, f, g, C, D, E, F, h, i, G, H, I int32
	var J, b int32
	var K, L int64
	c = 0
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	if K != L {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != s {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if t != u {
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if j&1 != 0 {
		goto d
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if k&1 != 0 {
		b = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = base.I32_extend16_s(j)
	if l < 0 {
		goto e
	}
	d = l >> 5
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = base.I32_extend16_s(k)
	if e < 0 {
		goto g
	}
	n = e >> 5
h:
	if d != n {
		b = c
		goto b
	}
	o = l0 + 16
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e&2 != 0 {
		goto i
	}
	p = y
j:
	z = *(*int32)(unsafe.Add(a, uint32(o)+16))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if A&2 != 0 {
		goto k
	}
	q = z
l:
	B = Fn28009(m, q, p, d<<1)
	a = m.M
	if base.B2i32(B == 0) == 0 {
		b = c
		goto b
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if g != 0 {
		goto n
	}
	if f != 0 {
		goto a
	}
o:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i != 0 {
		goto p
	}
	if h != 0 {
		goto a
	}
	b = 1
b:
	return b
a:
	return 0
d:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+20)))
	if v&1 != 0 {
		goto m
	}
	goto a
e:
	d = w
	goto f
g:
	n = x
	goto h
i:
	p = l1 + 22
	goto j
k:
	q = l0 + 22
	goto l
n:
	if f == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, g, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		goto a
	}
	goto o
c:
	return 0
p:
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, i, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	return I
}
func Fn24472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, i, j, k, c, d, e, f, r, g, s, h, t, u int32
	var v, w, x, y, z, l, A, n, o, B, C, D, E, F, G int32
	_ = B
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < q {
		goto b
	}
	i = Fn28022(m, l2)
	a = m.M
	if 16 <= i {
		goto e
	}
	j = i + 1
	if j != 0 {
		goto f
	}
g:
	k = b + 16
	if k != 0 {
		goto h
	}
i:
	f = Fn26851(m, 8711367, l1, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = Fn26859(m, f, 23943416, 0, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = Fn26853(m, g, b+16, 0, l5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26861(m, h, 8870736, b+12, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if y&1 != 0 {
		goto j
	}
k:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if n < l {
		goto l
	}
	o = n >> 5
m:
	B = Fn26711(m, l3, l, o, u, 0, x)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if D&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 7
c:
	if h != 0 {
		goto n
	}
o:
	if g != 0 {
		goto p
	}
d:
	if f == 0 {
		goto b
	}
	Fn26834(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	goto b
f:
	base.MemoryCopy(m, b+16, l2, j)
	goto g
h:
	c = k
q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32((d-65)&255) < 26 {
		goto r
	}
	e = d
s:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(e)
	if e&255 != 0 {
		c = c + 1
		goto q
	}
	goto i
r:
	e = d | 32
	goto s
a:
	return
j:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(z)
	goto k
l:
	o = A
	goto m
n:
	Fn26834(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto o
p:
	Fn26834(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	d := m.M
	var l, n float64
	var o, t, p, u, j, e, k, f, g, b, c, h, q, r, i, s int32
	var a int32
	l = *(*float64)(unsafe.Add(d, uint32(l0)))
	if l1 != 0 {
		o = *(*int32)(unsafe.Add(d, uint32(l0)+8))
		t = *(*int32)(unsafe.Add(d, uint32(o)+68))
		p = *(*int32)(unsafe.Add(d, uint32(l0)+12))
		u = *(*int32)(unsafe.Add(d, uint32(p)+68))
		j = *(*int32)(unsafe.Add(d, uint32(o)+72))
		e = 0
		k = *(*int32)(unsafe.Add(d, uint32(p)+72))
		f = base.B2i32(j == e) & base.B2i32(k != e)
		g = base.B2i32(k == e) & base.B2i32(j != e)
		b = k + u
		c = j + t
		if c <= b {
			h = l2 & 3
			if base.B2i32(h == 1)&g != 0 {
				a = c
			} else {
				if base.B2i32(h == 3)&f != 0 {
					a = c
				} else {
					if f&base.B2i32(h == 1) != 0 {
						a = b
					} else {
						if g&base.B2i32(h == 3) != 0 {
							a = b
						} else {
							q = 12
							if l2&q == q {
								r = c
							} else {
								r = b
							}
							a = r
						}
					}
				}
			}
		} else {
			i = l3 & 3
			if g&base.B2i32(i == 1) != 0 {
				a = b
			} else {
				if f&base.B2i32(i == 3) != 0 {
					a = b
				} else {
					if base.B2i32(i == 1)&f != 0 {
						a = c
					} else {
						if base.B2i32(i == 3)&g != 0 {
							a = c
						} else {
							if l3&12 == 4 {
								s = c
							} else {
								s = b
							}
							a = s
						}
					}
				}
			}
		}
		n = base.F64_add(l, base.F64_convert_i32_s(a))
	} else {
		n = l
	}
	return n
}
func Fn24603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, c, d, l, e, n, o, p, q, r int32
	var s int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < g {
		goto d
	}
	if l1 != 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = i & -2147483648
b:
	m.G0 = b + 32
	return l3
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	h = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = h & -2147483648
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = j & -2147483648
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23936476
	k = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 0 <= c {
		goto e
	}
	d = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if c < 0 {
		goto g
	}
	e = l3 + 12
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn24604(m, l0, l1, l2, b+8, l4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < o {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 2 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = s&-2147483648 | r
c:
	goto b
e:
	d = 32
	goto f
g:
	e = l
	goto h
i:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = p & -2147483648
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto c
}
func Fn24827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, t, P, u, v, Q, n, o, R, p, w, d, x, y, z, f int32
	var b, S, T, U, V, W, X, Y, Z, aa, ab, ac, A, ad, ae, af int32
	var i, B, C, q, c, ag, D, E, g, F, G, H, ah, j, e, I int32
	var ai, J, K, h, aj, L, k, N, O, r, s int32
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = l
	t = -1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if u < l {
		goto g
	}
	v = u >> 5
h:
	if v <= l2 {
		s = t
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < 0 {
		goto i
	}
	o = n >> 5
j:
	if uint32(o) <= uint32(l2) {
		f = 65535
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto k
	}
	p = R
l:
	w = p + l2<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if d&63488 != 55296 {
		f = d
		goto b
	}
	if d&1024 == 0 {
		goto m
	}
	if l2 <= 0 {
		f = d
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if z&64512 != 55296 {
		f = d
		goto b
	}
	f = d + z<<10 - 56613888
b:
	b = f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+572))
	if b == S {
		c = l
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+576))
	if T == b {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+580))
	if U == b {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if V == b {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if W == b {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if X == b {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if Y == b {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if Z == b {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	if aa == b {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+608))
	if ab == b {
		goto w
	}
	if uint32(b) <= 55295 {
		goto x
	}
	if uint32(b) <= 65535 {
		goto y
	}
	if 1114111 < uint32(b) {
		i = 4756
		goto c
	}
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>10)&4194302)+uint32(_consts[202]))))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&126+ae<<1)+uint32(_consts[203]))))
	i = b&31 + af<<2
c:
	B = 1
	C = int32(*(*uint16)(unsafe.Add(a, uint32(i<<(uint(B)%32))+uint32(_consts[203]))))
	if 704 <= uint32(C) {
		goto z
	}
	q = int32(uint32(C)>>6) - B
A:
	if 9 < uint32(q) {
		s = t
		goto d
	}
	c = q
a:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	E = base.I32_extend16_s(D)
	if E < 0 {
		goto B
	}
	g = E >> 5
C:
	if l2 < g {
		goto D
	}
	F = g
E:
	G = 0
	if G <= l2 {
		goto F
	}
	H = G
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if D&2 != 0 {
		goto H
	}
	j = ah
I:
	e = H
	I = 2
J:
	if e < g {
		goto K
	}
	if 0 <= g {
		r = e
		goto e
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(j+e<<1))))
	if J == 0 {
		r = e
		goto e
	}
	K = J
L:
	h = e + 1
	if K&64512 != 55296 {
		k = h
		goto f
	}
	if h == g {
		k = h
		goto f
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j+h<<1))))
	if aj&64512 == 56320 {
		goto M
	}
	L = h
N:
	k = L
f:
	N = 1
	O = I - N
	if N < O {
		e = k
		I = O
		goto J
	}
	r = k
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = r - l2
	s = c
d:
	return s
g:
	v = P
	goto h
i:
	o = Q
	goto j
k:
	p = l1 + 6
	goto l
m:
	x = l2 + 1
	if x == o {
		f = d
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(p+x<<1))))
	if y&64512 != 56320 {
		f = d
		goto b
	}
	b = d<<10 + y - 56613888
	goto n
o:
	c = 1
	goto a
p:
	c = 2
	goto a
q:
	c = 3
	goto a
r:
	c = 4
	goto a
s:
	c = 5
	goto a
t:
	c = 6
	goto a
u:
	c = 7
	goto a
v:
	c = 8
	goto a
w:
	c = 9
	goto a
x:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454)+uint32(_consts[203]))))
	i = b&31 + ac<<2
	goto c
y:
	if uint32(b) < 56320 {
		goto O
	}
	A = 0
P:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(b)>>4)&268435454+A)+uint32(_consts[203]))))
	i = b&31 + ad<<2
	goto c
O:
	A = 640
	goto P
z:
	q = -1
	goto A
B:
	g = ag
	goto C
D:
	F = l2
	goto E
F:
	H = F
	goto G
H:
	j = l1 + 6
	goto I
K:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(j+e<<1))))
	K = ai
	goto L
M:
	L = e + 2
	goto N
}
func Fn25389(m *base.Module) int32 {
	a := m.M
	var j, k, e, l, f, n, g, o, b, p, q, r, h, c, s, t int32
	var u, d, v, w, x, i, y int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[204]))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, _consts[205])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[206]))
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[207])) = 0
	g = *(*int32)(unsafe.Add(a, _consts[208]))
	if g != 0 {
		goto h
	}
i:
	b = *(*int32)(unsafe.Add(a, _consts[209]))
	if b != 0 {
		goto j
	}
k:
	h = 0
	*(*int32)(unsafe.Add(a, _consts[210])) = h
	*(*int32)(unsafe.Add(a, _consts[209])) = h
	c = *(*int32)(unsafe.Add(a, _consts[211]))
	if c != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[211])) = 0
	d = *(*int32)(unsafe.Add(a, _consts[212]))
	if d != 0 {
		goto n
	}
b:
	i = 0
	*(*int32)(unsafe.Add(a, _consts[213])) = i
	*(*int32)(unsafe.Add(a, _consts[212])) = i
	y = m.G0
	m.G0 = y + 32
	return 1
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn26438(m, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		*(*int32)(unsafe.Add(a, _consts[204])) = 0
		goto e
	}
a:
	return 0
f:
	Fn26438(m, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[206])) = 0
	goto g
h:
	Fn26438(m, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[208])) = 0
	goto i
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto k
l:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto m
n:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn25568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, p, q, r, c, s, g, h, i, t, j, u, v, w, k int32
	var l, n, d, x, y, z, A, B, C, D, e, o, E, F, G, H int32
	var I, J, K int32
	_, _, _, _ = B, F, H, J
	f = m.G0
	b = f + -64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if p == 513 {
		goto g
	}
h:
	c = l0 + 44
	Fn25562(m, c, 8551572, 0, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if g&1 == 0 {
		e = g
		goto c
	}
	h = 95
	i = Fn28014(m, l1, h)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == h {
		goto i
	}
	j = 0
j:
	if j != 0 {
		e = 1
		goto c
	}
	Fn25606(m, b, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch v {
	case 0:
		n = 9357320
		goto d
	case 1:
		goto k
	case 2:
		goto l
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b - -64
	return
g:
	Fn25562(m, l0+44, 8448488, 0, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if r&1 == 0 {
		goto b
	}
	goto h
a:
	return
m:
	J = Fn25590(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
c:
	if l3 == 0 {
		goto b
	}
	if e&1 == 0 {
		goto b
	}
	o = Fn26705(m, b, l1, -1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn26708(m, l2, o, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn26714(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	j = i
	goto j
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if x == 513 {
		goto n
	}
f:
	Fn25562(m, c, 8551572, 0, d, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn25590(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	e = D
	goto c
d:
	d = n
	goto e
k:
	n = f + -45
	goto d
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if k != 0 {
		goto o
	}
	l = 9357320
p:
	d = l
	goto e
o:
	l = k
	goto p
n:
	Fn25562(m, c, 8448488, 0, d, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if z&1 == 0 {
		goto m
	}
	goto f
	goto f
}
func Fn26003(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, p, q, r, s, t, d, g, u, v, c, w, x, y int32
	var h, b, i, e, z, A, B, f, j, C, k, D, E, F, G, H int32
	var I int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto c
	}
	if l1 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	Fn26561(m, 25708884)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < h {
		goto h
	}
	k = d
i:
	Fn27071(m, k, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	H = *(*int32)(unsafe.Add(a, _consts[214]))
	Fn27846(m, H)
	a = m.M
c:
	I = m.G0
	m.G0 = I + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
a:
	return
j:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
g:
	g = Fn25472(m, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	c = Fn27065(m, g, 5, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	Fn27071(m, c, l1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
h:
	b = 0
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 0
	if b < e {
		f = e
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if z <= b {
		f = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+b<<2)))
	f = B
d:
	if f == l1 {
		goto b
	}
	j = b + 1
	if h != j {
		b = j
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = C
	goto i
}
func Fn26077(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, i, j, k, b, l, e, c, f, g, n int32
	if uint32(l0) <= 55295 {
		goto c
	}
	if uint32(l0) <= 65535 {
		goto d
	}
	if 1114111 < uint32(l0) {
		b = 3796
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[215]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+j<<1)+uint32(_consts[216]))))
	b = l0&31 + k<<2
a:
	l = int32(*(*int16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[216]))))
	e = l >> 13
	if e == -4 {
		goto e
	}
	return l0 + e
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[216]))))
	b = l0&31 + h<<2
	goto a
d:
	if uint32(l0) < 56320 {
		goto f
	}
	d = 0
g:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+d)+uint32(_consts[216]))))
	b = l0&31 + i<<2
	goto a
f:
	d = 640
	goto g
e:
	c = -156
h:
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217])))
	g = f & 2097151
	if g == l0 {
		goto i
	}
	if g <= l0 {
		goto j
	}
b:
	return l0
i:
	n = *(*int32)(unsafe.Add(a, uint32(int32(uint32(f)>>19)&8188)+uint32(_consts[218])))
	return n & 2097151
j:
	if c != 0 {
		c = c + 4
		goto h
	}
	goto b
	goto b
}
func Fn26434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, l, b, n, o, e, i, c, p, q, d, j, f, r, s int32
	var k, t int32
	g = l3
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l <= h {
		goto c
	}
	k = h
d:
	return k
b:
	Fn25474(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
c:
	b = Fn25472(m, 52)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l4)))
	if o <= 0 {
		goto f
	}
g:
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(q)
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	return 0
h:
	d = c
i:
	*(*int64)(unsafe.Add(a, uint32(d))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 0
	j = d + 12
	if uint32(j) < uint32(i+c) {
		d = j
		goto i
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+49)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(e), float32(0.5)))
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < s {
		goto b
	}
	k = b
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1056964608
	e = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	i = e * 12
	c = Fn25472(m, i)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto g
}
func Fn26438(m *base.Module, l0 int32) {
	a := m.M
	var g, x, y, h, z, A, i, j, k, c, l, n, d, e, f, B int32
	var o, p, q, r, C, s, t, D, u, v, w, b, E, F, G, H int32
	g = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < g {
		goto f
	}
	if l0 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto g
	}
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+49)))
	if F == 0 {
		goto c
	}
	Fn25474(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = m.G0
	m.G0 = H + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j <= 0 {
		b = i
		goto b
	}
	k = i
	c = g
	l = j
k:
	n = k
	d = c * 12
	e = c
l:
	f = n + d
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B < 0 {
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if r == 0 {
		goto d
	}
	m.T0[q].(func(*base.Module, int32))(m, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if t == 0 {
		goto e
	}
	m.T0[s].(func(*base.Module, int32))(m, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = e + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v < w {
		k = u
		c = v
		l = w
		goto k
	}
	b = u
b:
	Fn25474(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 0 {
		b = h
		goto b
	}
	goto j
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = e + 1
	if p < l {
		n = o
		d = d + 12
		e = p
		goto l
	}
	b = o
	goto b
a:
	return
}
func Fn26539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, o, d, e, p, j, f, k, l, q, r, s, t, u, b int32
	var v, g, w, x, y, z, n, A, h int32
	_ = y
	i = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == o {
		goto e
	}
f:
	b = Fn25472(m, 56)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A+n<<2))) = b
	h = b
c:
	return h
e:
	if c == 8 {
		goto h
	}
	d = c << 1
i:
	if d <= 0 {
		h = i
		goto c
	}
	e = Fn25472(m, d<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e == 0 {
		h = i
		goto c
	}
	if c <= 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < j {
		goto j
	}
	f = j
k:
	if f < d {
		goto l
	}
	k = d
m:
	l = k << 2
	if l == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, e, q, l)
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto n
	}
o:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	goto f
h:
	d = 32
	goto i
a:
	return 0
j:
	f = c
	goto k
l:
	k = f
	goto m
n:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto o
g:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 9
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(g)
	y = Fn25464(m, b, x, w, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn26849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, af, q, ag, ah, b, ai, r, E, t, F, aj, ak, d, n, al int32
	var am, an, ao, ap, u, aq, i, j, ar, c, k, h, o, G, H, v int32
	var I, w, J, x, as, K, at, au, L, N, O, P, y, av, aw, Q int32
	var R, z, S, ax, T, U, V, W, X, A, ay, Y, Z, az, g, B int32
	var aA, aB, aC, s, p, C, aD, aa, aE, aF, aG, ab, aH, D, ac, aI int32
	var ad, l, ae, aJ, aK, aL, aM, e int32
	f = 0
	af = m.G0
	q = af - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	if l3 == f {
		e = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ag {
		e = f
		goto a
	}
	if l0 == 0 {
		goto h
	}
	if l1 < 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if ah <= l1 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	switch int32(uint32(b) >> 28) {
	case 0, 6:
		goto i
	case 1, 7, 14:
		goto j
	case 2, 4, 5:
		goto k
	case 3:
		goto l
	case 8, 9:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	e = f
a:
	m.G0 = q + 16
	return e
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = f
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2
	e = f
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 17
	e = f
	goto a
l:
	aL = Fn26845(m, l0, b, l1, l2, l3)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto e
	}
	e = aL
	goto a
m:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = aC + 20
	p = -1
	if l1 < 0 {
		l = p
		goto c
	}
	C = b & 268435455
	switch int32(uint32(b)>>28) - 8 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		l = p
	}
c:
	ae = l
p:
	aJ = Fn26845(m, l0, ae, l1, l2, l3)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto e
	}
	e = aJ
	goto a
k:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = ar + 20
	k = q + 12
	h = -1
	if l1 < 0 {
		g = h
		goto b
	}
	o = b & 268435455
	switch int32(uint32(b)>>28) - 2 {
	case 0:
		goto q
	default:
		g = h
	case 2:
		goto r
	case 3:
		goto s
	}
b:
	B = g
g:
	aA = Fn26845(m, l0, B, l1, l2, l3)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	e = aA
	goto a
i:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = ai + 20
	E = 0
	if b&-268435456 == 1610612736 {
		goto t
	}
	if 268435455 < uint32(b) {
		i = E
		j = E
		goto d
	}
	if b != 0 {
		goto u
	}
	u = 24327680
v:
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	i = u + 4
	j = aq
d:
	if l2 != 0 {
		goto w
	}
x:
	e = i
	goto a
t:
	t = b & 268435455
	F = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if t < F {
		goto y
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = ak + (t-F)<<1
z:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if n&64512 != 56320 {
		goto A
	}
	if uint32(n) <= 57326 {
		goto B
	}
	if uint32(n) <= 57342 {
		goto C
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	i = d + 6
	j = an | ao<<16
	goto d
y:
	aj = *(*int32)(unsafe.Add(a, uint32(r)+24))
	d = aj + t<<1
	goto z
A:
	al = Fn26959(m, d)
	a = m.M
	i = d
	j = al
	goto d
B:
	i = d + 2
	j = n & 1023
	goto d
C:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	i = d + 4
	j = am | n<<16 + 537985024
	goto d
u:
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	u = ap + b<<2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	goto x
r:
	if o == 0 {
		g = h
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = U + o<<2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W <= l1 {
		g = h
		goto b
	}
	X = V + 4
	if k != 0 {
		goto D
	}
E:
	Z = 2
	az = *(*int32)(unsafe.Add(a, uint32(X+W<<(uint(Z)%32)+l1<<(uint(Z)%32))))
	g = az
	goto b
s:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = au + o<<1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(N) <= uint32(l1) {
		g = h
		goto b
	}
	O = L + 2
	if k != 0 {
		goto F
	}
G:
	R = 1
	z = int32(*(*uint16)(unsafe.Add(a, uint32(O+l1<<(uint(R)%32)+N<<(uint(R)%32)))))
	S = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if S <= z {
		goto H
	}
	T = z
I:
	B = T | 1610612736
	goto g
q:
	if o == 0 {
		g = h
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = G + o<<2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if uint32(v) <= uint32(l1) {
		g = h
		goto b
	}
	I = H + 2
	w = 1
	if k != 0 {
		goto J
	}
K:
	at = *(*int32)(unsafe.Add(a, uint32(I+v<<(uint(w)%32)+(v^-1)&w<<(uint(w)%32)+l1<<2)))
	B = at
	goto g
J:
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(I+l1<<1))))
	if x < J {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = as + x - J
M:
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	goto K
L:
	K = x + G
	goto M
F:
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(O+l1<<1))))
	if y < P {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Q = aw + y - P
O:
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	goto G
N:
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = av + y
	goto O
H:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = ax + (z - S)
	goto I
D:
	A = *(*int32)(unsafe.Add(a, uint32(X+l1<<2)))
	if 0 <= A {
		goto P
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = ay + A&2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	goto E
P:
	Y = A + U
	goto Q
e:
	return 0
o:
	aG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ab = aG + C<<1
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if uint32(aH) <= uint32(l1) {
		l = p
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(ab+l1<<1)+2)))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if ac <= D {
		goto R
	}
	ad = D
S:
	l = ad | 1610612736
	goto c
n:
	if C == 0 {
		l = p
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aa = aD + C<<2
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE <= l1 {
		l = p
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aa+l1<<2)+4))
	ae = aF
	goto p
R:
	aI = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ad = aI + (D - ac)
	goto S
}
func Fn26887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, f, j, l, n, b, e, g, k, o, p, q, r, s, h, t int32
	var c, d int32
	i = 0
	if l1&-268435456 == 1610612736 {
		f = l1 & 268435455
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if f < j {
			l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			b = l + f<<1
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			b = n + (f-j)<<1
		}
		e = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
		if e&64512 != 56320 {
			g = 0
			for {
				k = g + 2
				o = int32(*(*uint16)(unsafe.Add(a, uint32(b+g))))
				if o != 0 {
					g = k
					continue
				}
				break
				break
			}
			c = b
			d = (k - 2) >> 1
		} else {
			if uint32(e) <= 57326 {
				c = b + 2
				d = e & 1023
			} else {
				if uint32(e) <= 57342 {
					p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
					c = b + 4
					d = p | e<<16 + 537985024
				} else {
					q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
					r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
					c = b + 6
					d = q | r<<16
				}
			}
		}
	} else {
		if 268435455 < uint32(l1) {
			c = i
			d = i
		} else {
			if l1 != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				h = s + l1<<2
			} else {
				h = 24327680
			}
			t = *(*int32)(unsafe.Add(a, uint32(h)))
			c = h + 4
			d = t
		}
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
	} else {
	}
	return c
}
func Fn27323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, c, e, d, f, u, o, v, w, p, x, q, y, i int32
	var j, k, r, s, t, g, h int32
	l = 0
	if l2 <= l {
		goto c
	}
	b = l0
	c = l1
	e = l2
	d = l
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch f - 142 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if f == 0 {
		g = c
		h = d
		goto a
	}
	if base.I32_extend8_s(f) < 0 {
		goto g
	}
	i = f
	j = -1
	k = b + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	r = d + 1
	s = c + 4
	t = e + j
	if 0 < t {
		b = k
		c = s
		e = t
		d = r
		goto d
	}
	g = s
	h = r
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	return h
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return n
f:
	if uint32(e) < 3 {
		g = c
		h = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	p = w<<8 | 9371648
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	i = p | x
	j = -3
	k = b + 3
	goto b
e:
	if uint32(e) < 3 {
		g = c
		h = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = u<<8 | 9306112
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	i = o | v
	j = -3
	k = b + 3
	goto b
g:
	if e == 1 {
		g = c
		h = d
		goto a
	}
	q = f << 8
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	i = q | y
	j = -2
	k = b + 2
	goto b
}
func Fn27419(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var f, b, t, i, j, d, g, k, c, h, l, u, v, n, w, o int32
	var p int32
	var e, q, r, x, s int64
	if l2 != 0 {
		goto a
	}
b:
	p = 0
c:
	return p
a:
	f = l0 + 96
	b = l0 + 352
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	i = l0 - -64
	j = l0 + 72
	d = l1
	e = l2
	g = t
d:
	k = f + g
	c = 256 - g
	q = base.I64_extend_i32_u(c)
	if uint64(e) <= uint64(q) {
		goto e
	}
	if c != 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v + c
	r = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i))) = r + 128
	x = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j))) = x + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(r)))
	Fn27415(m, l0, f)
	a = m.M
	n = 128
	base.MemoryCopy(m, f, l0+224, n)
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	o = w - n
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	s = e - q
	if s != 0 {
		d = d + c
		e = s
		g = o
		goto d
	}
	goto b
e:
	h = base.I32_wrap_i64(e)
	if h != 0 {
		goto h
	}
i:
	l = l0 + 352
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u + h
	p = 0
	goto c
h:
	base.MemoryCopy(m, k, d, h)
	goto i
f:
	base.MemoryCopy(m, k, d, c)
	goto g
}
func Fn27807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, d, g, p, q, b, h, e, i, r, f, j int32
	var k, l, n, s int64
	o = m.G0
	c = o - 16
	m.G0 = c
	d = Fn27799(m, l0, c+12, 25711556, 25711560, 1)
	a = m.M
	g = -1
	if d == g {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[220]))
	q = m.G0
	b = q - 96
	m.G0 = b
	if 7 < uint32(l1) {
		goto d
	}
	h = Fn27785(m, d, 1, p, b+32)
	a = m.M
	if h != 0 {
		goto e
	}
	e = 0
	if l1 == e {
		f = e
		goto b
	}
	i = Fn27781(m, d, b+8)
	a = m.M
	if i != 0 {
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if r == 3 {
		goto g
	}
	k = 2
h:
	if 4 <= uint32(l1) {
		goto i
	}
	l = 0
j:
	n = base.I64_extend_i32_u(l1<<5&64) | l
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if n&s == n {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 2
a:
	f = -1
b:
	m.G0 = b + 96
	j = f
k:
	m.G0 = c + 16
	return j
c:
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	j = g
	goto k
d:
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	goto a
e:
	*(*int32)(unsafe.Add(a, _consts[29])) = h
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[29])) = i
	goto a
g:
	k = 16384
	goto h
i:
	l = k
	goto j
}
func Fn27821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, af, e, E, F, t, f, G, H, I, u, b, v, g, J, w int32
	var K, L, k, l, N, O, ag, P, n, ah, c, h, Q, R, o, S int32
	var x, ai, T, y, U, V, W, i, z, X, A, Y, B, p, Z, aa int32
	var q, aj, d, j, ab, ac, r, ad, C, ak, ae, D int32
	s = 0
	af = *(*int32)(unsafe.Add(a, _consts[221]))
	if af == -1 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, _consts[221]))
	if e == 0 {
		i = s
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == 0 {
		i = s
		goto d
	}
	F = l1 + 1
	t = e
	f = E
	G = s
k:
	if F == 0 {
		goto l
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H == 0 {
		goto m
	}
	I = 1
	u = l0 + I
	b = f
	v = F - I
	g = H
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != J {
		k = b
		l = g
		goto a
	}
	if J == 0 {
		k = b
		l = g
		goto a
	}
	if v == 0 {
		k = b
		l = g
		goto a
	}
	w = 1
	K = b + w
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if L != 0 {
		u = u + w
		b = K
		v = v - w
		g = L
		goto n
	}
	k = K
	l = 0
a:
	N = k
	O = l
o:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = O - ag
p:
	if P == 0 {
		goto q
	}
	U = G + 1
	V = t + 4
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 0 {
		t = V
		f = W
		G = U
		goto k
	}
	i = U
d:
	z = i << 2
	X = z + 8
	A = *(*int32)(unsafe.Add(a, _consts[222]))
	if A == e {
		goto r
	}
	B = Fn28044(m, X)
	a = m.M
	if B == 0 {
		goto e
	}
	if i == 0 {
		goto f
	}
	if z == 0 {
		goto f
	}
	base.MemoryCopy(m, B, e, z)
f:
	Fn28045(m, A)
	a = m.M
	p = B
s:
	*(*int32)(unsafe.Add(a, _consts[222])) = p
	*(*int32)(unsafe.Add(a, _consts[221])) = p
	Z = p + i<<2
	*(*int32)(unsafe.Add(a, uint32(Z))) = l0
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = 0
	if l2 != 0 {
		goto t
	}
u:
	return 0
i:
	Fn27801(m)
	a = m.M
	goto j
l:
	P = 0
	goto p
m:
	N = f
	O = 0
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(t))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[223]))
	if n != 0 {
		goto v
	}
	x = l2
w:
	if x == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[224]))
	T = n << 2
	y = Fn28047(m, ai, T+4)
	a = m.M
	if y == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = y
	*(*int32)(unsafe.Add(a, _consts[223])) = n + 1
	*(*int32)(unsafe.Add(a, uint32(y+T))) = x
b:
	return 0
v:
	ah = *(*int32)(unsafe.Add(a, _consts[224]))
	c = l2
	h = ah
	Q = n
x:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == R {
		goto y
	}
	if R != 0 {
		o = c
		goto g
	}
	if c == 0 {
		o = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	o = 0
g:
	S = Q - 1
	if S != 0 {
		c = o
		h = h + 4
		Q = S
		goto x
	}
	x = o
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	Fn28045(m, f)
	a = m.M
	goto b
e:
	Fn28045(m, l2)
	a = m.M
	return -1
r:
	Y = Fn28047(m, A, X)
	a = m.M
	if Y != 0 {
		p = Y
		goto s
	}
	goto e
t:
	aa = 0
	q = *(*int32)(unsafe.Add(a, _consts[223]))
	if q != 0 {
		goto z
	}
	C = l2
A:
	if C == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, _consts[224]))
	ae = q << 2
	D = Fn28047(m, ak, ae+4)
	a = m.M
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[224])) = D
	*(*int32)(unsafe.Add(a, _consts[223])) = q + 1
	*(*int32)(unsafe.Add(a, uint32(D+ae))) = C
c:
	goto u
z:
	aj = *(*int32)(unsafe.Add(a, _consts[224]))
	d = l2
	j = aj
	ab = q
B:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == ac {
		goto C
	}
	if ac != 0 {
		r = d
		goto h
	}
	if d == 0 {
		r = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	r = 0
h:
	ad = ab - 1
	if ad != 0 {
		d = r
		j = j + 4
		ab = ad
		goto B
	}
	C = r
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	Fn28045(m, aa)
	a = m.M
	goto c
}
func Fn27855(m *base.Module, l0 int32) int64 {
	a := m.M
	var y, e, b, a2, j, Y, f, k, z, Z, l, aa, A, B, C, ab int32
	var ac, ad, D, ae, c, a3, af, h, i, E, F, ag, ah, ai, G, aj int32
	var ak, H, I, J, K, a4, al, am, a5, n, o, p, an, a6, ao, ap int32
	var a7, aq, d, ar, as, at, a8, q, au, a9, r, L, av, ba, s, N int32
	var aw, bb, t, g, O, P, ax, Q, ay, az, aA, R, aB, u, aC, bc int32
	var aD, aE, aF, aG, aH, v, bd, aI, aJ, be, aK, S int32
	var aL, w, T, aM, aN, U, aO, bf, bg, bh, aP, aQ, aR, bi, aS, aT int64
	var aU, aV, V, W, aW, X, x, aX, aY, aZ, a0, bj, bk, bl, bm, bn int64
	var bo, a1 int64
	_ = a8
	y = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	a2 = m.G0
	j = a2 - 16
	m.G0 = j
	aL = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	Y = 12
	f = j + Y
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(Y) <= uint32(k) {
		goto g
	}
	w = aL
	A = k
h:
	if uint64(w-2) <= 136 {
		goto i
	}
	T = w - 100
	aM = 400
	aN = base.I64_div_s(T, aM)
	U = T - aN*aM
	ae = base.I32_wrap_i64(U)
	if U < 0 {
		goto j
	}
	c = ae
k:
	if c != 0 {
		goto l
	}
	E = y
	F = 1
m:
	if f != 0 {
		G = F
		aj = E
		ak = y
		goto a
	}
	H = F
	I = E
	J = y
b:
	aO = T*31536000 + base.I64_extend_i32_s(J+(I*24+(base.I32_wrap_i64(U>>63)+base.I32_wrap_i64(aN))*97)-H)*86400 + 946771200
n:
	K = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[225])))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if a4 != 0 {
		goto o
	}
	al = K
p:
	if 1 < A {
		goto q
	}
	am = K
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bf = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	bg = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = j + 16
	n = e + -16
	o = e + -12
	p = e + -8
	an = e + -52
	if n != 0 {
		goto s
	}
t:
	if o != 0 {
		goto u
	}
v:
	if an != 0 {
		goto w
	}
x:
	if p != 0 {
		goto y
	}
z:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ap != a7 {
		goto A
	}
	aP = 0
B:
	if 0 <= ap {
		goto C
	}
	aQ = 0
D:
	aR = bh + (aO + base.I64_extend_i32_s(am) + base.I64_extend_i32_s(a5-1)*86400 + bf*3600 + bg*60) - (aQ + base.I64_extend_i32_s(ao))
	aq = e + -52
	if n != 0 {
		goto E
	}
F:
	if o != 0 {
		goto G
	}
H:
	if aq != 0 {
		goto I
	}
J:
	if p != 0 {
		goto K
	}
L:
	bi = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aS = aR + bi
	d = e + -48
	ar = -1
	if uint64(aS-67908586878892801) < 18310926899920143615 {
		S = ar
		goto c
	}
	as = 3
	aT = aS - 951868800
	aU = 86400
	aV = base.I64_div_s(aT, aU)
	V = aT - aV*aU
	W = V>>63 + aV
	aW = 146097
	X = base.I64_div_s(W, aW)
	x = W - X*aW
	at = base.I32_wrap_i64(x)
	a8 = base.B2i32(x < 0)
	if x < 0 {
		goto M
	}
	q = at
N:
	au = 36524
	a9 = base.I32_div_u_s(q, au)
	if uint32(q-146096) < uint32(au) {
		goto O
	}
	r = a9
P:
	L = r*-36524 + q
	av = 1461
	ba = base.I32_div_s(L, av)
	if uint32(L-36525) < uint32(av) {
		goto Q
	}
	s = ba
R:
	N = s*-1461 + L
	aw = 365
	bb = base.I32_div_s(N, aw)
	if uint32(N-1460) < uint32(aw) {
		goto S
	}
	t = bb
T:
	g = t*-365 + N
	aX = base.I64_rem_s(W+3, int64(7))
	aY = 32
	if x < 0 {
		goto U
	}
	aZ = X
V:
	O = 0
	if t != 0 {
		P = O
		goto d
	}
	if s != 0 {
		P = 1
		goto d
	}
	P = base.B2i32(r == 0)
d:
	ax = 31
	if ax <= g {
		goto W
	}
	u = O
	aC = g
X:
	bc = base.B2i32(9 < uint32(u))
	a0 = base.I64_extend_i32_s(r*100+s<<2+t) + aZ*400 + base.I64_extend_i32_u(bc)
	if uint64(a0-2147483548) < 18446744069414584320 {
		S = ar
		goto c
	}
	aD = 306
	if g < aD {
		goto Y
	}
	aE = g - aD
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aE
	aF = base.I32_wrap_i64(aX)
	if aX < 0 {
		goto aa
	}
	aG = aF
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aC + 1
	aH = base.I32_wrap_i64(V)
	if V < 0 {
		goto ac
	}
	v = aH
ad:
	bd = base.I32_div_u_s(v, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(a0) + 100
	aI = 60
	aJ = base.I32_div_u_s(v, aI)
	be = base.I32_rem_u_s(aJ, aI)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = be
	if 9 < uint32(u) {
		goto ae
	}
	aK = 2
af:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK + u
	*(*int32)(unsafe.Add(a, uint32(d))) = v - aJ*60
	S = 0
c:
	if 0 <= S {
		goto ag
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 61
	a1 = -1
ah:
	m.G0 = b - -64
	return a1
g:
	z = 12
	Z = base.I32_div_s(k, z)
	l = k - Z*z
	if l < 0 {
		goto ai
	}
	aa = l
aj:
	w = base.I64_extend_i32_s(Z+l>>31) + aL
	A = aa
	goto h
ai:
	aa = l + z
	goto aj
i:
	B = base.I32_wrap_i64(w)
	C = (B - 68) >> 2
	if B&3 == 0 {
		goto ak
	}
	if f == 0 {
		D = C
		goto e
	}
	ac = C
	ad = 0
al:
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	D = ac
e:
	aO = base.I64_extend_i32_s(B*31536000 + D*86400 + 2087447296)
	goto n
ak:
	ab = C - 1
	if f == 0 {
		D = ab
		goto e
	}
	ac = ab
	ad = 1
	goto al
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = G
	I = aj
	J = ak
	goto b
am:
	ag = int32(uint32(i) >> 2)
	ah = 0
	ai = base.B2i32(i&3 == ah)
	if f == ah {
		H = ai
		I = h
		J = ag
		goto b
	}
	G = ai
	aj = h
	ak = ag
	goto a
j:
	c = ae + 400
	goto k
l:
	if 200 <= c {
		goto an
	}
	a3 = base.B2i32(99 < c)
	if 99 < c {
		goto ao
	}
	af = c
ap:
	h = a3
	i = af
f:
	if i != 0 {
		goto am
	}
	E = h
	F = 0
	goto m
an:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto f
	}
	h = 3
	i = c - 300
	goto f
ao:
	af = c - 100
	goto ap
o:
	al = K + 86400
	goto p
q:
	am = al
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = 24460886
	goto z
A:
	aP = base.I64_extend_i32_s(a6 - ao)
	goto B
C:
	aQ = aP
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = 24460886
	goto L
M:
	q = at + 146097
	goto N
O:
	r = as
	goto P
Q:
	s = 24
	goto R
S:
	t = as
	goto T
U:
	aZ = (X<<(uint(aY)%64) - 4294967296) >> (uint(aY) % 64)
	goto V
W:
	Q = O
	ay = g
	az = ax
aq:
	aA = Q + 1
	R = ay - az
	aB = int32(*(*int8)(unsafe.Add(a, uint32(Q)+uint32(_consts[226]))))
	if aB <= R {
		Q = aA
		ay = R
		az = aB
		goto aq
	}
	u = aA
	aC = R
	goto X
Y:
	aE = g + P + 59
	goto Z
aa:
	aG = aF + 7
	goto ab
ac:
	v = aH + 86400
	goto ad
ae:
	aK = -10
	goto af
ag:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	a1 = aR
	goto ah
}
func Fn27938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, l, n, K, L, o, p, d, e, q, r, f, s, N, t int32
	var u, g, v, b, w, x, O, h, y, c, z, P, Q, A, B, i int32
	var j, C, D, k, E, R, F, G, S, H int32
	switch l1 - 1 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	case 6:
		goto i
	case 7:
		goto j
	case 8:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	case 11:
		goto n
	default:
		H = 0
	}
o:
	return H
n:
	H = base.B2i32(uint32(l0-48) < 10) | base.B2i32(uint32(l0|32-97) < 6)
	goto o
m:
	S = Fn27933(m, l0, 0)
	a = m.M
	return base.B2i32(S != l0)
l:
	if l0 == 0 {
		goto p
	}
	if l0 != 0 {
		goto q
	}
	k = 0
r:
	E = k + 4
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[228])))
	if R != 0 {
		k = E
		goto r
	}
	F = (E-4)&-4 + 24626464
s:
	G = base.B2i32(F != 0)
t:
	return G
k:
	if uint32(l0) <= 131071 {
		goto u
	}
	A = 0
v:
	return A
j:
	if uint32(l0) <= 254 {
		goto w
	}
	h = 1
	if uint32(l0-57344) < 8185 {
		c = h
		goto a
	}
	if uint32(l0) < 8232 {
		c = h
		goto a
	}
	if uint32(l0-8234) < 47062 {
		c = h
		goto a
	}
	y = 65534
	c = base.B2i32(l0&y != y) & base.B2i32(uint32(l0-65532) < 1048580)
a:
	z = c
x:
	return z
i:
	O = Fn27933(m, l0, 1)
	a = m.M
	return base.B2i32(O != l0)
h:
	if l0 == 0 {
		goto y
	}
	if l0 != 0 {
		goto z
	}
	f = 0
A:
	s = f + 4
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	if N != 0 {
		f = s
		goto A
	}
	t = (s-4)&-4 + 24626464
B:
	u = base.B2i32(t != 0)
C:
	if u != 0 {
		goto D
	}
	if uint32(l0) <= 254 {
		goto E
	}
	g = 1
	if uint32(l0-57344) < 8185 {
		b = g
		goto b
	}
	if uint32(l0) < 8232 {
		b = g
		goto b
	}
	if uint32(l0-8234) < 47062 {
		b = g
		goto b
	}
	v = 65534
	b = base.B2i32(l0&v != v) & base.B2i32(uint32(l0-65532) < 1048580)
b:
	w = b
F:
	x = base.B2i32(w != 0)
G:
	return x
g:
	return base.B2i32(uint32(l0-48) < 10)
f:
	return base.B2i32(uint32(l0) < 32) | base.B2i32(uint32(l0-127) < 33) | base.B2i32(l0&-2 == 8232) | base.B2i32(uint32(l0-65529) < 3)
e:
	return base.B2i32(l0 == 32) | base.B2i32(l0 == 9)
d:
	if uint32(l0) <= 131071 {
		goto H
	}
	o = base.B2i32(uint32(l0) < 196606)
I:
	return o
c:
	if 10 <= uint32(l0-48) {
		goto J
	}
	n = 1
K:
	return n
J:
	if uint32(l0) <= 131071 {
		goto L
	}
	l = base.B2i32(uint32(l0) < 196606)
M:
	n = base.B2i32(l != 0)
	goto K
L:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>8))+uint32(_consts[227]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>3)&31|I<<5)+uint32(_consts[227]))))
	l = int32(uint32(J)>>(uint(l0&7)%32)) & 1
	goto M
H:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>8))+uint32(_consts[227]))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>3)&31|K<<5)+uint32(_consts[227]))))
	o = int32(uint32(L)>>(uint(l0&7)%32)) & 1
	goto I
y:
	u = 0
	goto C
z:
	p = 24626460
N:
	d = p + 4
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 != e {
		goto O
	}
	q = 0
P:
	if q != 0 {
		p = d
		goto N
	}
	if e != 0 {
		goto Q
	}
	r = 0
R:
	t = r
	goto B
O:
	q = e
	goto P
Q:
	r = d
	goto R
D:
	x = 0
	goto G
E:
	w = base.B2i32(32 < uint32((l0+1)&127))
	goto F
w:
	z = base.B2i32(32 < uint32((l0+1)&127))
	goto x
u:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>8))+uint32(_consts[229]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>3)&31|P<<5)+uint32(_consts[229]))))
	A = int32(uint32(Q)>>(uint(l0&7)%32)) & 1
	goto v
p:
	G = 0
	goto t
q:
	B = 24626460
S:
	i = B + 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 != j {
		goto T
	}
	C = 0
U:
	if C != 0 {
		B = i
		goto S
	}
	if j != 0 {
		goto V
	}
	D = 0
W:
	F = D
	goto s
T:
	C = j
	goto U
V:
	D = i
	goto W
}
func Fn27939(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch b - 97 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 6:
		goto f
	case 11:
		goto g
	case 15:
		goto h
	case 18:
		goto i
	case 20:
		goto j
	case 23:
		goto k
	}
a:
	return 0
k:
	o = Fn28015(m, l0, 24630626)
	a = m.M
	if o != 0 {
		goto a
	}
	return 12
j:
	n = Fn28015(m, l0, 24630620)
	a = m.M
	if n != 0 {
		goto a
	}
	return 11
i:
	l = Fn28015(m, l0, 24630614)
	a = m.M
	if l != 0 {
		goto a
	}
	return 10
h:
	j = Fn28015(m, l0, 24630602)
	a = m.M
	if j == 0 {
		goto l
	}
	k = Fn28015(m, l0, 24630608)
	a = m.M
	if k != 0 {
		goto a
	}
	return 9
g:
	i = Fn28015(m, l0, 24630596)
	a = m.M
	if i != 0 {
		goto a
	}
	return 7
f:
	h = Fn28015(m, l0, 24630590)
	a = m.M
	if h != 0 {
		goto a
	}
	return 6
e:
	g = Fn28015(m, l0, 24630584)
	a = m.M
	if g != 0 {
		goto a
	}
	return 5
d:
	f = Fn28015(m, l0, 24630578)
	a = m.M
	if f != 0 {
		goto a
	}
	return 4
c:
	e = Fn28015(m, l0, 24630572)
	a = m.M
	if e != 0 {
		goto a
	}
	return 3
b:
	c = Fn28015(m, l0, 24630560)
	a = m.M
	if c == 0 {
		goto m
	}
	d = Fn28015(m, l0, 24630566)
	a = m.M
	if d != 0 {
		goto a
	}
	return 2
m:
	return 1
l:
	return 8
}
func Fn27962(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, v, w, b, x, j, k, l, y, n, d, o, p, z, q, e int32
	var f, r, A, g, s, t, B, C, c, u, D, E, h int32
	_, _ = x, E
	i = 0
	v = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	w = Fn28008(m, 8995088, v, 4)
	a = m.M
	if w == i {
		goto b
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	x = base.B2i32(b == 114)
	if b == 114 {
		goto c
	}
	j = 268435456
d:
	k = 43
	l = Fn28014(m, l1, k)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y == k {
		goto e
	}
	n = 0
f:
	if n != 0 {
		goto g
	}
	d = j
h:
	o = 120
	p = Fn28014(m, l1, o)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z == o {
		goto i
	}
	q = 0
j:
	if q != 0 {
		goto k
	}
	e = d
l:
	if b == 114 {
		goto m
	}
	f = e | 4096
n:
	if b == 119 {
		goto o
	}
	r = f
p:
	A = m.G0
	g = A - 16
	m.G0 = g
	s = Fn27799(m, l0, g+12, 25711556, 25711560, 1)
	a = m.M
	t = -1
	if s == t {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, _consts[220]))
	C = Fn27792(m, s, B, r|base.B2i32(b == 97))
	a = m.M
	c = C
r:
	m.G0 = g + 16
	if c < 0 {
		h = i
		goto a
	}
	u = Fn27944(m, c, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto s
	}
	if u != 0 {
		h = u
		goto a
	}
	E = Fn12030(m, c)
	a = m.M
	h = 0
a:
	return h
b:
	*(*int32)(unsafe.Add(a, _consts[29])) = 28
	return 0
c:
	j = 67108864
	goto d
e:
	n = l
	goto f
g:
	d = 335544320
	goto h
i:
	q = p
	goto j
k:
	e = d | 16384
	goto l
m:
	f = e
	goto n
o:
	r = f | 32768
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	c = t
	goto r
s:
	return 0
}
func Fn27965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, x, y, c, j, k, l, z, d, A, B, n, e, b, o, C int32
	var D, f, E, g, p, F, h, q, r, s, t, u, v, G, w, H int32
	i = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < i {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		goto e
	}
	t = i
	u = 32
f:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G | u
	w = t
g:
	H = m.G0
	m.G0 = H + 32
	return w
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - base.B2i32(k != 0)
	if l != 0 {
		goto h
	}
	n = l2
	e = k
	b = 0
i:
	if 1 < uint32(n) {
		h = b
		goto a
	}
	if e == 0 {
		h = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, C, o, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f <= 0 {
		q = b
		r = f
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + f
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + p
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(F)
	h = b + p
a:
	w = h
	goto g
c:
	if r != 0 {
		goto j
	}
	s = 16
k:
	t = q
	u = s
	goto f
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, z, l1, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if d <= 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	n = l2 - d
	e = B
	b = d
	goto i
b:
	return 0
l:
	q = 0
	r = d
	goto c
j:
	s = 32
	goto k
}
