//go:build !arm64 && !amd64

package p124

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p123"
	"unsafe"
)

func Fn271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, J, h, s, K, t, L, j, N, O, u, v, P, w, x, y int32
	var z, Q, k, R, l, S, T, A, e, i, U, b, V, W, B, X int32
	var Y, d, Z, aa, ab, n, f, ac, g, C, ad, D, ae, E, af, ag int32
	var ah, F, ai, aj, ak, al, c, o, am, an, ao, p, ap, q, aq, ar int32
	var as, at, G int32
	var au, av, aw, ax, ay, az, H, aA, aB, I int64
	_, _ = ak, an
	r = 0
	J = m.G0
	h = J - 16
	m.G0 = h
	s = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != s {
		goto i
	}
	j = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto j
	}
	u = 1
	v = Fn9547(m, j, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if v != 0 {
		k = v
		goto e
	}
	w = j
	x = 9
	y = u
	z = 4
k:
	Fn9530(m, x, y, 0, z, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = h + 16
	return
e:
	R = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = k + 16
	S = Fn28022(m, l)
	a = m.M
	if R != S {
		goto l
	}
	A = 12
	e = h + A
	i = 0
	U = m.G0
	b = U - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	V = Fn28022(m, l)
	a = m.M
	Fn350(m, l, V, b+28, b+24, b+20, b+16, b+A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if X <= 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 17
	g = i
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if C != 0 {
		goto o
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D != 0 {
		goto q
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if E != 0 {
		goto s
	}
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn334(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	m.G0 = b + 32
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn9574(m, l1, aj)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = c - 16
	aA = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(o))) = aB
	Fn28045(m, g)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(o)))
	if 2147483648 <= uint64(I) {
		goto v
	}
	p = 4
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = p
	*(*uint32)(unsafe.Add(a, uint32(c)+32)) = uint32(I)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	q = -4
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ap & q
	aq = *(*int32)(unsafe.Add(a, uint32(c-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ar & q
	as = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = as & q
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c-p))))
	if at != 0 {
		goto w
	}
	G = 2
x:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = G
	goto b
i:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		w = r
		x = s
		y = r
		z = 0
		goto k
	}
a:
	return
j:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O
	goto e
l:
	Fn263(m, 17)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto z
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if Z != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aa != 0 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab == -1 {
		goto A
	}
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 14
c:
	g = 0
	goto f
m:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if Y <= 0 {
		goto y
	}
	goto n
z:
	*(*int32)(unsafe.Add(a, uint32(e))) = 15
	goto c
A:
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 < au {
		goto h
	}
	av = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if 0 < av {
		goto h
	}
	aw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if aw <= 0 {
		goto B
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16
	goto c
B:
	n = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(16)))
	f = Fn28044(m, n)
	a = m.M
	if f == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	if ac&3 == 0 {
		goto d
	}
	if n == 0 {
		goto d
	}
	base.MemoryFill(m, f, int32(0), n)
d:
	ax = *(*int64)(unsafe.Add(a, uint32(d)+40))
	ay = *(*int64)(unsafe.Add(a, uint32(d)+32))
	az = *(*int64)(unsafe.Add(a, uint32(d)+24))
	H = ax + (ay*60 + az*3600)
	if !(uint64(H) <= 9223372035) {
		*(*int32)(unsafe.Add(a, uint32(e))) = 10
		Fn28045(m, f)
		a = m.M
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	g = f
	goto f
o:
	Fn325(m, C)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto p
q:
	Fn325(m, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto r
s:
	Fn329(m, E)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto t
u:
	Fn263(m, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
v:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn9987(m, am, 9231871, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
w:
	G = 3
	goto x
}
func Fn318(m *base.Module, l0 int32) int64 {
	a := m.M
	var d, K, L, N, g, o, O, h, P, p, q, r, e int64
	var i, Q, R, aJ, s, f, j, S, T, t, k, l, U, V, W, X int32
	var Y, Z, u, aa, b, ab, v, ac, ad, w, ae, af, x, ag, y, n int32
	var ah, z, ai, aj, ak, al, am, an, ao, ap, A, B, aq, ar, c, C int32
	var as, at, D, au, av, E, aw, F, G, ax, H, ay, az, aA, aB, aC int32
	var aD, aE, aF, I, aG, aH, aI, J int32
	d = 0
	K = 4294967296
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch Q - 43 {
	case 0:
		L = K
		goto b
	default:
		s = Q
		f = i
		N = K
	case 2:
		goto d
	}
e:
	if s&255 == 48 {
		goto f
	}
	t = f
	k = s
g:
	g = -9999999
	if uint32((k-48)&255) <= 9 {
		goto h
	}
	b = t
	ab = k
	o = d
i:
	if b == f {
		e = g
		goto a
	}
	if o == -9999999 {
		e = g
		goto a
	}
	if ab&255 != 58 {
		goto j
	}
	v = 1
	ac = b + v
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ad == 48 {
		goto k
	}
	y = v
	n = ad
	ah = ac
l:
	if 9 < uint32((n-48)&255) {
		goto m
	}
	z = y
	ai = n
	aj = 0
n:
	ak = 1
	al = b + z + ak
	*(*int32)(unsafe.Add(a, uint32(l0))) = al
	am = 10
	an = 48
	ao = 255
	ap = aj*am + (ai-an)&ao
	A = z + ak
	B = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if uint32((B-an)&ao) < uint32(am) {
		z = A
		ai = B
		aj = ap
		goto n
	}
	aq = A
	ar = B
	O = base.I64_extend_i32_s(ap)
	c = b + A
o:
	if aq == 1 {
		goto p
	}
	h = O
q:
	if h == -9999999 {
		e = g
		goto a
	}
	if ar&255 != 58 {
		goto r
	}
	C = 1
	as = c + C
	*(*int32)(unsafe.Add(a, uint32(l0))) = as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if at == 48 {
		goto s
	}
	F = C
	G = at
	ax = as
t:
	if 9 < uint32((G-48)&255) {
		goto u
	}
	H = F
	ay = G
	az = 0
v:
	aA = 1
	aB = c + H + aA
	*(*int32)(unsafe.Add(a, uint32(l0))) = aB
	aC = 10
	aD = 48
	aE = 255
	aF = az*aC + (ay-aD)&aE
	I = H + aA
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if uint32((aG-aD)&aE) < uint32(aC) {
		H = I
		ay = aG
		az = aF
		goto v
	}
	aH = I
	P = base.I64_extend_i32_s(aF)
	aI = c + I
w:
	if aH == 1 {
		goto x
	}
	p = P
y:
	if p == -9999999 {
		e = g
		goto a
	}
	J = aI
	q = p
	r = h
c:
	if J == f {
		goto z
	}
	e = N * (r*4294967236 + o*4294963696 - q) >> 32
a:
	return e
b:
	R = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = R
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	s = aJ
	f = R
	N = L
	goto e
d:
	L = -4294967296
	goto b
f:
	j = f + 1
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	T = j + 1
	if S == 48 {
		j = T
		goto A
	}
	t = T - 1
	k = S
	goto g
h:
	l = t + 1
	U = k
	V = 0
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	W = 10
	X = 48
	Y = 255
	Z = V*W + (U-X)&Y
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aa = l + 1
	if uint32((u-X)&Y) < uint32(W) {
		l = aa
		U = u
		V = Z
		goto B
	}
	b = aa - 1
	ab = u
	o = base.I64_extend_i32_s(Z)
	goto i
j:
	J = b
	q = d
	r = d
	goto c
k:
	w = v
C:
	ae = 1
	af = b + w + ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	x = w + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ag == 48 {
		w = x
		goto C
	}
	y = x
	n = ag
	ah = b + x
	goto l
m:
	aq = y
	ar = n
	O = d
	c = ah
	goto o
p:
	h = -9999999
	goto q
r:
	J = c
	q = d
	r = h
	goto c
s:
	D = C
D:
	au = 1
	av = c + D + au
	*(*int32)(unsafe.Add(a, uint32(l0))) = av
	E = D + au
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if aw == 48 {
		D = E
		goto D
	}
	F = E
	G = aw
	ax = c + E
	goto t
u:
	aH = F
	P = d
	aI = ax
	goto w
x:
	p = -9999999
	goto y
z:
	return -9999999
}
func Fn447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, b, l, i, e, j, n, o, p, c, d, f, g, q, r, s int32
	var t, u, v, w, x, h int32
	k = m.G0
	b = k - 96
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	if l4 != 0 {
		goto f
	}
	e = l0
	j = l1
g:
	n = Fn28022(m, e)
	a = m.M
	if n != j {
		goto h
	}
	o = Fn8910(m, e, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto i
	}
	c = 8739154
	d = 2
j:
	if l3 == 0 {
		goto k
	}
	if l5 == 0 {
		goto c
	}
	if l6 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	Fn448(m, l3, d, 8567080, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
d:
	m.G0 = b + 96
	return h
e:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(l)
	h = 1
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn8929(m, 0, 2, 8564344, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	v = Fn8912(m, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	h = 1
	goto d
f:
	if uint32(l1) < 8 {
		goto b
	}
	i = 7
	e = l0 + i
	j = l1 - i
	goto g
h:
	c = 8540610
	d = 1
	goto j
a:
	return 0
k:
	if l5 != 0 {
		goto m
	}
	f = 8647016
n:
	if l6 != 0 {
		goto o
	}
	g = 8641315
p:
	if l7 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	Fn9221(m, l7, 0, 2, 1, 19, 8564344, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
m:
	f = 8699085
	goto n
o:
	g = l6
	goto p
c:
	if l5 != 0 {
		goto q
	}
	if l6 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	Fn448(m, l3, d, 8580673, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	Fn448(m, l3, d, 8567090, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l6
	Fn448(m, l3, d, 8564398, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	a := m.M
	var d, x, b, y, z, n, A, o, B, C, D, c, E, F, G, H int32
	var I, p, J, K, q, h, L, i, N, O, r, P, Q, R, S, T int32
	var e, U, V, W, X, Y, s, Z, aa, t, ab, ac, ad, ae, u, af int32
	var f, g, ag, ah, ai, v, aj, j, ak, al, am, an, ao, ap, aq, w int32
	var k, ar, as, at, au, av, l, aw int32
	_ = au
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(d)
	if l0 == d {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = x
k:
	if l12 == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l7)))
	if y != 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if z != 0 {
		goto d
	}
	n = 0
	Fn8929(m, n, 2, 8935242, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	o = 0
	B = Fn15127(m, l1, l0, o, o, l12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	D = m.G0
	c = D - 32
	m.G0 = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if E == 1 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(l7)))
	if K == b {
		e = d
		goto c
	}
	q = 1
	h = Fn9498(m, q, b+q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l7)))
	if i == 0 {
		goto m
	}
	if uint32(i) < uint32(b) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	Fn8929(m, 0, 2, 8753515, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	*(*int32)(unsafe.Add(a, uint32(l7))) = b
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(T)
	e = d
c:
	m.G0 = c + 32
	if e == -1 {
		l = -1
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if U == 0 {
		goto q
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	X = Fn15141(m, l1, W, l10, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 < X {
		goto g
	}
	s = 0
	Fn8929(m, s, 2, 8925094, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -1
j:
	b = 0
	goto k
a:
	return 0
f:
	Fn446(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	return -1
l:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	G = *(*int32)(unsafe.Add(a, uint32(l7)))
	H = Fn15141(m, l1, F, G, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		e = d
		goto c
	}
	p = 0
	Fn8929(m, p, 2, 8927455, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = -1
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	*(*int32)(unsafe.Add(a, uint32(l7))) = b
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(N)
	e = d
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	Fn8929(m, 0, 2, 9207997, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l7)))
	if r != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l6))) = h
	*(*int32)(unsafe.Add(a, uint32(l7))) = b
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l8))) = uint8(Q)
	e = d
	goto c
s:
	P = *(*int32)(unsafe.Add(a, uint32(l6)))
	base.MemoryCopy(m, h, P, r)
	goto t
o:
	S = *(*int32)(unsafe.Add(a, uint32(l6)))
	base.MemoryCopy(m, h, S, b)
	goto p
e:
	return l
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if g < f {
		goto u
	}
	if g <= f {
		goto h
	}
	an = Fn15139(m, l1, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto h
	}
	Fn446(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = aq
v:
	k = 0
	ar = *(*int32)(unsafe.Add(a, uint32(l6)))
	as = Fn15127(m, l1, k, w, ar, l12)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto f
	}
	if l11&2 == 0 {
		l = k
		goto e
	}
	au = Fn15140(m, l1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	l = k
	goto e
g:
	if l9 == 0 {
		goto b
	}
	if l10 <= 0 {
		goto b
	}
	if l12 != 0 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if aa == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ad = Fn15141(m, l1, ac, l10, l9)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 < ad {
		goto b
	}
	u = 0
	Fn8929(m, u, 2, 8925398, u)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return -1
q:
	if l12 == 0 {
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	if V != 1 {
		goto b
	}
	goto r
w:
	t = 0
	Fn8929(m, t, 2, 9126671, t)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
u:
	if l11&4 == 0 {
		goto i
	}
	ag = Fn15139(m, l1, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag != 0 {
		goto i
	}
	Fn446(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = 0
	Fn8929(m, v, 2, 8696987, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return -1
i:
	j = Fn9490(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f != 0 {
		goto x
	}
y:
	if g != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(am)
	w = j
	goto v
x:
	base.MemoryFill(m, j, int32(0), f)
	goto y
z:
	al = *(*int32)(unsafe.Add(a, uint32(l3)))
	base.MemoryCopy(m, j, al, g)
	goto A
}
func Fn724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, p, z, A, B, C, q, g, D, r, E, F, s, G, t int32
	var H, h, I, u, e, k, l, J, K, i, n, c, L, v, N, w int32
	var x, O, j, P, y, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, f, ad, ae, af, ag, ah, ai, aj, o, ak, al, am, an, ao int32
	var ap int32
	_, _ = W, Y
	d = m.G0
	b = d + -64
	m.G0 = b
	p = 8676233
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -8
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -12
	B = Fn9565(m, z, 8626301, d+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = q - 72
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s-72))))
	if G == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = 68
	e = *(*int32)(unsafe.Add(a, uint32(s-u)))
	k = q - u
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == l {
		goto i
	}
	if h != 0 {
		goto j
	}
	i = 0
k:
	n = i + 53
	c = Fn19930(m, base.I64_extend_i32_u(n))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	if n != 0 {
		goto m
	}
n:
	w = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if i != 0 {
		goto o
	}
p:
	x = Fn19998(m, e, e, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = Fn19998(m, e, l, I)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	if j == y {
		goto d
	}
	if x == 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if Q == 0 {
		goto q
	}
	Fn19997(m, e, 1, 8797881, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
d:
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	if S != 0 {
		goto r
	}
s:
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[aa].(func(*base.Module, int32))(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 0
c:
	if f != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	ai = Fn20170(m, ah)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	o = ai
t:
	switch o {
	case 0:
		goto u
	default:
	case 5:
		goto v
	case 6:
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = Fn19995(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	Fn697(m, g, o, 8576278, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b - -64
	return
a:
	return
g:
	r = 0
	Fn11878(m, r, 8916504, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	t = 0
	Fn11878(m, t, 8916504, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
w:
	Fn697(m, g, 6, 8930794, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
v:
	Fn697(m, g, 5, 8394567, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto f
i:
	Fn19997(m, e, 1, 8488281, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
	goto c
j:
	K = Fn28022(m, h)
	a = m.M
	i = K & 1073741823
	goto k
l:
	v = 7
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = v
	Fn19992(m, e, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 0
	goto c
m:
	base.MemoryFill(m, c, int32(0), n)
	goto n
o:
	base.MemoryCopy(m, w, h, i)
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ac + 1
	f = c
	goto c
r:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25704416
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = X - U
	Y = 25704452
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = Z - 1
	goto s
e:
	ad = Fn20004(m, f, -1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto e
	}
	af = Fn20038(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	o = af
	goto t
}
func Fn829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ad, b, w, x, k, i, ae, y, af, r, s, z, A, B, l int32
	var C, n, D, ag, ah, E, ai, aj, F, ak, al, e, f, G, H, o int32
	var j, am, I, an, t, u, J, K, L, p, N, q, O, ao, ap, P int32
	var aq, ar, Q, as, at, g, h, au, av, aw, ax, ay, R, S, T, az int32
	var aA, aB, aC, U, aD, aE, aF, V, W, X, aG, aH, aI, aJ, v, aK int32
	var aL, Y, Z, aa, ab, ac, aM, d, aN, aO, aP, aQ int32
	c = 0
	ad = m.G0
	b = ad - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w == 8 {
		goto i
	}
	E = w
j:
	switch E&255 - 1 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	case 5:
		goto m
	}
	F = 1
	ak = Fn9553(m, l0, b+28, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		d = F
		goto b
	}
	e = 0
	f = c
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if G == 8 {
		goto n
	}
	P = G
o:
	switch P&255 - 1 {
	case 0:
		goto p
	default:
	case 3:
		goto q
	case 5:
		goto r
	}
	Q = 1
	as = Fn9553(m, l1, b+24, Q)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		d = Q
		goto b
	}
	g = 0
	h = c
d:
	if e != 0 {
		goto s
	}
	if f != 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = Fn892(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	R = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
v:
	if g != 0 {
		goto w
	}
	if h == 0 {
		goto x
	}
	V = 1
	W = 16
	X = h + W
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = Fn910(m, b+W, X, X+aG, 0, b+8, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	if aH == 0 {
		d = V
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aJ
g:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aK|v < 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if uint32(ab) < uint32(aa) {
		goto z
	}
	ac = ab
A:
	aM = Fn881(m, Y, Z, ac, 1)
	a = m.M
	d = aM
b:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aN != 8 {
		goto B
	}
C:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aP != 8 {
		goto D
	}
h:
	m.G0 = b + 32
	return d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	d = 1
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
	f = aj
	goto c
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	e = 0
	f = c
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(x)+16))
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if k == i {
		e = x
		f = c
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if ae&1 != 0 {
		goto E
	}
	B = k
F:
	l = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(l == i)
	if l == i {
		n = C
		goto e
	}
	if l != 0 {
		B = l
		goto F
	}
	n = C
e:
	D = n
G:
	if D != 0 {
		goto H
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	E = ah
	goto j
E:
	y = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if y == 0 {
		goto I
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+288))
	r = af
	s = y - 1
J:
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	A = base.B2i32(z == i)
	if z == i {
		n = A
		goto e
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto J
	}
	n = A
	goto e
I:
	D = 0
	goto G
H:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = ag
	f = c
	goto c
a:
	return 0
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	d = 1
	goto b
r:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 0
	h = ar
	goto d
q:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aq
	g = 0
	h = c
	goto d
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(H)+16))
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if o == j {
		g = H
		h = c
		goto d
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if am&1 != 0 {
		goto K
	}
	L = o
L:
	p = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = base.B2i32(p == j)
	if p == j {
		q = N
		goto f
	}
	if p != 0 {
		L = p
		goto L
	}
	q = N
f:
	O = q
M:
	if O != 0 {
		goto N
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	P = ap
	goto o
K:
	I = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if I == 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+288))
	t = an
	u = I - 1
P:
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = base.B2i32(J == j)
	if J == j {
		q = K
		goto f
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto P
	}
	q = K
	goto f
O:
	O = 0
	goto M
N:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = ao
	h = c
	goto d
t:
	S = 1
	T = f + 16
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = Fn910(m, b+20, T, T+az, 0, b+12, S)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		d = S
		goto b
	}
	goto v
s:
	au = *(*int32)(unsafe.Add(a, uint32(e-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e-12)))
	R = av
	goto u
w:
	aC = *(*int32)(unsafe.Add(a, uint32(g-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	U = *(*int32)(unsafe.Add(a, uint32(g-12)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	v = U
	goto g
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = Fn892(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	v = 0
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn11882(m, 8959678, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	d = 1
	goto b
z:
	ac = aa
	goto A
B:
	Fn895(m, b+20)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto C
D:
	Fn895(m, b+16)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, af, ag, n, C, ah, ai, aj, d, o, D, ak, al, am int32
	var an, E, ao, F, ap, aq, ar, as, at, G, au, g, p, av, H, h int32
	var aw, ax, I, J, j, K, ay, L, c, q, r, s, t, N, az, O int32
	var i, P, aA, aB, Q, aC, aD, R, aE, u, v, aF, aG, aH, aI, S int32
	var k, aJ, T, U, f, aK, aL, V, l, aM, W, X, w, Y, x, Z int32
	var aN, y, aO, aa, e, aP, z, ab, aQ, A, aR, aS, aT, aU, aV, B int32
	var aW, ac int32
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	af = Fn9565(m, ae, 8580686, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if C == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	o = n - 12
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D == 0 {
		goto q
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+24)))
	if E != 2 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ao != 0 {
		goto f
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	ap = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aq = Fn12550(m, d, ap, F)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	e = aq
c:
	if e == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aP == 16 {
		goto b
	}
	z = 0
	if e == z {
		A = z
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if ab == 0 {
		A = z
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	A = aQ
g:
	if A == 0 {
		goto r
	}
	Fn12516(m, e)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B == 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ac = aW + 1
	if ac == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ac
b:
	m.G0 = b + 48
	return
a:
	return
p:
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	Fn11878(m, 0, 9036108, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if d == 0 {
		goto d
	}
	if p != 0 {
		goto s
	}
t:
	H = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if H == 0 {
		goto d
	}
	h = H
u:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aw != 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ax == 0 {
		goto j
	}
	c = h
k:
	if c == 0 {
		e = g
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == r {
		goto v
	}
	if q == 0 {
		goto w
	}
	if r == 0 {
		goto x
	}
	s = q
	t = r
y:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if N != az {
		goto z
	}
	O = 1
	if N != 0 {
		s = s + O
		t = t + O
		goto y
	}
	i = 1
e:
	if i == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 0 {
		goto A
	}
B:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 0 {
		goto C
	}
D:
	R = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if c == R {
		goto E
	}
	u = R
F:
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if c == v {
		goto G
	}
	if v != 0 {
		u = v
		goto F
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn370(m, aG, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if c == aI {
		goto H
	}
I:
	S = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if S != 0 {
		goto J
	}
K:
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if U == 0 {
		goto m
	}
	f = U
n:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aK == 1 {
		goto L
	}
M:
	w = f
N:
	Y = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if Y != 0 {
		f = Y
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if x == d {
		goto m
	}
	if x != 0 {
		w = x
		goto N
	}
	Z = 0
	Fn11878(m, Z, 9225340, Z)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y == 0 {
		e = g
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aa = aO + 1
	if aa == 0 {
		e = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	e = g
	goto c
q:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+36))
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	am = Fn12550(m, d, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	g = am
	goto i
f:
	as = *(*int32)(unsafe.Add(a, uint32(b)+36))
	at = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = Fn12550(m, d, as, at)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if E == 2 {
		e = G
		goto c
	}
	g = G
	goto i
d:
	c = 0
	goto k
O:
	J = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if J == 0 {
		goto d
	}
	j = J
P:
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if K == 0 {
		goto o
	}
	ay = Fn12692(m, p, K)
	a = m.M
	if ay == 0 {
		goto o
	}
	c = j
	goto k
s:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if av != 0 {
		goto O
	}
	goto t
j:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I != 0 {
		h = I
		goto u
	}
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	if L != 0 {
		j = L
		goto P
	}
	goto d
v:
	i = 1
	goto e
w:
	i = 0
	goto e
x:
	i = 0
	goto e
z:
	i = 0
	goto e
A:
	aA = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aA].(func(*base.Module, int32))(m, P)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto B
C:
	aC = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aC].(func(*base.Module, int32))(m, Q)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto D
E:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aE
	goto l
G:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	goto l
H:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 0
	goto I
J:
	k = S
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if c == aJ {
		goto R
	}
S:
	T = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if T != 0 {
		k = T
		goto Q
	}
	goto K
R:
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 0
	goto S
L:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c == aL {
		goto T
	}
U:
	V = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if V != 0 {
		goto V
	}
W:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if X != 0 {
		f = X
		goto n
	}
	goto M
T:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	goto U
V:
	l = V
X:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if c == aM {
		goto Y
	}
Z:
	W = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if W != 0 {
		l = W
		goto X
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = 0
	goto Z
r:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn1543(m, aR)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	Fn12516(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	Fn12481(m, e)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, e, p, X, y, d, q, c, r, l, n, z, A, B, Y, C int32
	var D, Z, b, aa, E, f, g, ab, F, ac, ad, G, s, ae, h, i int32
	var af, H, ag, ah, ai, I, J, K, aj, ak, L, al, N, O, P, t int32
	var am, o, an, ao, ap, aq, u, v, Q, ar, w, as, at, au, av, aw int32
	var R, S, ax, x, ay, j, k, az, T, aA, aB, aC, aD, U, V int32
	var aE float64
	_ = av
	W = m.G0
	e = W - 32
	m.G0 = e
	if l1 != 0 {
		goto f
	}
	V = 0
g:
	m.G0 = e + 32
	return V
f:
	p = Fn9493(m, l1, 16, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	y = p + l1<<4
	q = y
	r = y - 16
	d = q
	c = r
h:
	l = 0
	if l0 == l {
		b = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n <= 0 {
		b = l
		goto c
	}
	z = 1
	A = n - z
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != z {
		goto i
	}
	C = l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	D = B + A<<2
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	b = Z
c:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	switch aa - 1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
	x = Fn13238(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	j = Fn28022(m, x)
	a = m.M
	k = Fn9490(m, j&-8+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	T = k + 16
	if j != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(j+T))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aB].(func(*base.Module, int32))(m, x)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	Fn13232(m, b)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	U = c - 16
	if uint32(p) <= uint32(U) {
		q = c
		r = U
		d = q
		c = r
		goto h
	}
	V = p
	goto g
a:
	return 0
k:
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto b
	}
m:
	aE = *(*float64)(unsafe.Add(a, uint32(b)+16))
	*(*float64)(unsafe.Add(a, uint32(c))) = aE
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 5
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ad != 0 {
		goto s
	}
	G = 2
t:
	*(*int32)(unsafe.Add(a, uint32(d-8))) = G
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn28022(m, E)
	a = m.M
	g = Fn9490(m, f&-8+24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	F = g + 16
	if f != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(f+F))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	goto b
i:
	Y = *(*int32)(unsafe.Add(a, uint32(B+n<<2-8)))
	C = Y
	goto j
u:
	base.MemoryCopy(m, F, E, f)
	goto v
s:
	G = 3
	goto t
r:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if I == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J <= 0 {
		goto d
	}
	K = Fn11264(m, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 775
	Fn11270(m, K)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if al <= 0 {
		goto b
	}
	N = 0
	O = L
	P = N
	t = N
w:
	am = *(*int32)(unsafe.Add(a, uint32(O)+8))
	o = *(*int32)(unsafe.Add(a, uint32(am+t)))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if an == 18 {
		goto x
	}
	Fn1660(m, o, e+16, l3, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
y:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = Fn11309(m, au, e+16)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	R = P + 1
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if R < ax {
		O = S
		P = R
		t = t + 4
		goto w
	}
	goto b
q:
	s = Fn13238(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	h = Fn28022(m, s)
	a = m.M
	i = Fn9490(m, h&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	H = i + 16
	if h != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(h+H))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 262
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[ah].(func(*base.Module, int32))(m, s)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
z:
	base.MemoryCopy(m, H, s, h)
	goto A
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23161624
	*(*int32)(unsafe.Add(a, uint32(d-8))) = 7
	goto b
x:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn1660(m, ao, e, l3, l0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	u = aq - 16
	v = 0
	if u == v {
		w = v
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	if Q == 0 {
		w = v
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	w = ar
e:
	Fn1559(m, w, o, e+16, u)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto y
o:
	base.MemoryCopy(m, T, x, j)
	goto p
}
func Fn1656(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, u, Q, v, R, g, S, h, T, w, x, U, y, i, V int32
	var W, X, c, j, Y, z, A, Z, B, k, aa, ab, ac, e, C, ad int32
	var ae, n, D, E, af, ag, ah, ai, F, aj, o, ak, f, G, l, al int32
	var p, q, am, r, H, an, I, ao, d, ap, aq, J, ar, s, as, t int32
	var at, au, av, aw, K, ax, L, N, ay int32
	var az, aA, aB, aC, O int64
	_ = au
	P = m.G0
	b = P - 80
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if Q != 3 {
		goto i
	}
	h = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != 6 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y != 0 {
		i = y
		goto c
	}
	c = 0
k:
	j = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y != 6 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		k = B
		goto d
	}
	e = 0
m:
	C = l0 + 80
	ad = Fn9633(m, C, b+32, b+12, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag != 20 {
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int64)(unsafe.Add(a, uint32(c+24)))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(c+32))))
	if az^8083731784194618472|(aA^8660268587445809256)|(aB^1752457584) != 0 {
		goto e
	}
	Fn9628(m, b+12)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn9538(m, 1, 9066610, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
i:
	v = 3
	Fn9529(m, v, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
f:
	Fn9530(m, 9, N, 0, 16, L)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
c:
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	W = Fn28022(m, i+16)
	a = m.M
	if V == W {
		c = i
		goto k
	}
	Fn9530(m, 9, 1, 0, 16, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	w = 1
	x = Fn9547(m, h, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto c
	}
	L = h
	N = w
	goto f
d:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ab = Fn28022(m, k+16)
	a = m.M
	if aa == ab {
		e = k
		goto m
	}
	Fn9530(m, 9, 2, 0, 16, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	z = 2
	A = Fn9547(m, j, z)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if A == 0 {
		L = j
		N = z
		goto f
	}
	k = A
	goto d
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto o
	}
	D = 9
p:
	if n != 0 {
		goto q
	}
	E = 12
r:
	Fn9530(m, D, 3, n, E, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
o:
	D = 2
	goto p
q:
	E = 0
	goto r
e:
	F = 16
	aj = *(*int32)(unsafe.Add(a, uint32(u-F)))
	o = b + 12
	ak = m.G0
	f = ak - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if G == 0 {
		goto g
	}
	l = e + 16
	al = Fn28022(m, l)
	a = m.M
	if al != G {
		goto g
	}
	if l == 0 {
		goto s
	}
	p = 1
	q = Fn12324(m, l, -1, p)
	a = m.M
	if q == 0 {
		r = p
		goto h
	}
	if l == q {
		r = p
		goto h
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = base.B2i32(am&255 != 0)
h:
	H = r
t:
	if H == 0 {
		goto u
	}
g:
	Fn9538(m, 2, 8827262, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	K = -1
v:
	m.G0 = f + 16
	if K == 0 {
		goto b
	}
	Fn9628(m, b+12)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
u:
	I = Fn1634(m, u-40, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	d = Fn9464(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	aC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aC
	O = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d))) = O
	if base.I32_wrap_i64(O) == 25639048 {
		goto w
	}
x:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto y
	}
z:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if t != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	au = Fn11293(m, I, e, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn1657(m, aj, c, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = 2
	K = 0
	goto v
s:
	H = -1
	goto t
w:
	J = Fn9474(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.MemoryCopy(m, J, int32(25639048), int32(156))
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, _consts[10])) = 0
	goto x
y:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	goto z
A:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = at + 1
	goto B
}
func Fn1670(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, v, l, w, E, am, an, F, ao, n, G, H, ap, aq, i, I int32
	var ar, o, x, y, J, as, at, K, au, f, L, N, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, r, c, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var O, P, aN, Q, aO, j, R, aP, p, z, A, S, aQ, aR, T, aS int32
	var g, U, V, W, aT, X, aU, aV, aW, aX, aY, aZ, s, d, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, Y, Z, a9, aa, ba, k, ab, bb, q int32
	var B, C, ac, bc, bd, ad, be, h, ae, af, bf, t, ag, bg, u, ah int32
	var ai, aj, ak, al, bh, D, bi, bj, bk, e int32
	b = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == b {
		n = b
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if v == w {
		goto l
	}
	if w&1 != 0 {
		goto m
	}
	E = w
n:
	if E != 0 {
		n = b
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = Fn12692(m, am, v)
	a = m.M
	if an == 0 {
		n = b
		goto g
	}
	F = 1
	ao = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ao != 0 {
		n = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	n = F
g:
	G = n
o:
	if G == 0 {
		e = b
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ap = Fn28015(m, H, 8437056)
	a = m.M
	if ap != 0 {
		goto p
	}
q:
	i = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if I == i {
		f = i
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if ar != 13 {
		f = i
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o == 0 {
		f = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+16))
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	if x == y {
		goto r
	}
	if x&1 != 0 {
		goto s
	}
	J = x
t:
	if J != 0 {
		f = i
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)+8))
	at = Fn12692(m, as, y)
	a = m.M
	if at == 0 {
		f = i
		goto d
	}
	K = 1
	au = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if au != 0 {
		f = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	f = K
d:
	L = f
u:
	if L != 0 {
		goto v
	}
	P = Fn12549(m, l0, 8401880)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto h
	}
	if P == 0 {
		goto i
	}
	Q = P
w:
	aO = *(*int32)(unsafe.Add(a, uint32(Q)+36))
	if aO == 0 {
		e = b
		goto a
	}
i:
	j = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if R == j {
		g = j
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if aP != 13 {
		g = j
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if p == 0 {
		g = j
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)+16))
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	if z == A {
		goto x
	}
	if z&1 != 0 {
		goto y
	}
	S = z
z:
	if S != 0 {
		g = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aR = Fn12692(m, aQ, A)
	a = m.M
	if aR == 0 {
		g = j
		goto e
	}
	T = 1
	aS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aS != 0 {
		g = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = A
	g = T
e:
	U = g
A:
	if U != 0 {
		goto B
	}
	Z = Fn12549(m, l0, 8929587)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto h
	}
	if Z != 0 {
		aa = Z
		goto j
	}
	return 1
a:
	return e
l:
	G = 1
	goto o
m:
	E = 0
	goto n
C:
	k = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ab == k {
		h = k
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bb != 13 {
		h = k
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 0 {
		h = k
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(q)+16))
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	if B == C {
		goto D
	}
	if B&1 != 0 {
		goto E
	}
	ac = B
F:
	if ac != 0 {
		h = k
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = Fn12692(m, bc, C)
	a = m.M
	if bd == 0 {
		h = k
		goto f
	}
	ad = 1
	be = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if be != 0 {
		h = ad
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	h = ad
f:
	ae = h
G:
	if ae != 0 {
		goto H
	}
	al = Fn12549(m, l0, 8837764)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto h
	}
	if al == 0 {
		e = b
		goto a
	}
	D = al
I:
	bi = *(*int32)(unsafe.Add(a, uint32(D)+36))
	if bi != 0 {
		e = b
		goto a
	}
	bj = Fn1089(m, D, 8800673)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto h
	}
	e = bj ^ 1
	goto a
p:
	aq = Fn28015(m, H, 9005173)
	a = m.M
	if aq != 0 {
		goto C
	}
	goto q
r:
	L = 1
	goto u
s:
	J = 0
	goto t
v:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if N == 0 {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	az = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	r = N
J:
	c = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aE = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if aE != aD {
		goto b
	}
	aF = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if aF != aC {
		goto b
	}
	aG = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if aG != aB {
		goto b
	}
	aH = int32(*(*int8)(unsafe.Add(a, uint32(c)+3)))
	if aH != aA {
		goto b
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(c)+4)))
	if aI != az {
		goto b
	}
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(c)+5)))
	if aJ != ay {
		goto b
	}
	aK = int32(*(*int8)(unsafe.Add(a, uint32(c)+6)))
	if aK != ax {
		goto b
	}
	aL = int32(*(*int8)(unsafe.Add(a, uint32(c)+7)))
	if aL != aw {
		goto b
	}
	aM = int32(*(*int8)(unsafe.Add(a, uint32(c)+8)))
	if aM == av {
		Q = r
		goto w
	}
b:
	O = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if O != 0 {
		r = O
		goto J
	}
	goto i
h:
	return 0
j:
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	return base.B2i32(ba != 0)
x:
	U = 1
	goto A
y:
	S = 0
	goto z
B:
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if W == 0 {
		e = V
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	X = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	s = W
K:
	d = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if a0 != X {
		goto c
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if a1 != aZ {
		goto c
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if a2 != aY {
		goto c
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if a3 != aX {
		goto c
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	if a4 != aW {
		goto c
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	if a5 != aV {
		goto c
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	if a6 != aU {
		goto c
	}
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	if a7 != X {
		goto c
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	if a8 == aT {
		aa = s
		goto j
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if Y != 0 {
		s = Y
		goto K
	}
	e = V
	goto a
D:
	ae = 1
	goto G
E:
	ac = 0
	goto F
H:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if af == 0 {
		e = b
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	t = af
L:
	ag = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(ag))))
	if bf == bg {
		goto M
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if ak != 0 {
		t = ak
		goto L
	}
	e = b
	goto a
M:
	u = 1
N:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(u+ag))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[12]))))
	if ai == 0 {
		goto O
	}
	if aj == ah {
		u = u + 1
		goto N
	}
O:
	if aj == ah {
		D = t
		goto I
	}
	goto k
	goto k
}
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var X, A, B, C, Y, h, i, Z, s, t, D, E, F, G, H, I int32
	var b, u, aa, ab, j, v, ac, ad, w, x, J, ae, K, k, c, y int32
	var af, L, l, n, o, p, q, r, ag, N, O, ah, ai, aj, P, ak int32
	var Q, R, al, d, e, f, g, z, S, am, T, U, an, ao int32
	var V, W int64
	X = Fn28022(m, l6)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if A != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[26])) = 71
h:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l7))) = W
	return -1
e:
	an = Fn1742(m, l0, l1, l2, b, u, l7)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	return an
c:
	if h <= 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(i-16)))
	u = *(*int32)(unsafe.Add(a, uint32(i-12)))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(aa) <= uint32(u) {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ab == 0 {
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l7))) = j
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if b != -2 {
		goto i
	}
	k = j
j:
	c = int32(1) << (uint(v) % 32)
	*(*int32)(unsafe.Add(a, uint32(l7)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l7)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l7)+4)) = k
	y = Fn9504(m, k, c, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if y == 0 {
		goto k
	}
	L = k << (uint(v) % 32)
	if L != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l7))) = y
	if b < 0 {
		T = 0
		goto n
	}
	l = l7 + 12
	n = l7 + 8
	o = l7 + 4
	p = b
	q = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(l7)))
	ag = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	if uint32(ag) <= uint32(q) {
		d = l
		e = r
		f = o
		g = n
		goto a
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	if uint32(int32(base.Ui32(int32(-1))>>(uint(N)%32))) < uint32(p) {
		d = l
		e = r
		f = o
		g = n
		goto a
	}
	O = p << (uint(N) % 32)
	ah = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	if uint32(ah<<(uint(ai)%32)) < uint32(int32(int64(O)+int64(c))) {
		goto p
	}
	if c != 0 {
		goto q
	}
r:
	P = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	Q = *(*int32)(unsafe.Add(a, uint32(ak+p<<2)))
	if Q < P {
		U = P
		goto s
	}
	R = q + 1
	if R != 10000 {
		p = Q
		q = R
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(l7)))
	d = l
	e = al
	f = o
	g = n
a:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	S = e
t:
	Fn9443(m, S)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = 0
	T = -1
n:
	U = T
s:
	return U
f:
	B = 1
	C = X + B
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	h = B
u:
	i = Y + h*136
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i-70))))
	if Z == 2 {
		goto v
	}
w:
	I = h + 1
	if uint32(I) <= uint32(A) {
		h = I
		goto u
	}
	goto g
v:
	if C == 0 {
		goto c
	}
	s = i - 136
	t = l6
	D = C
x:
	E = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if E == F {
		goto y
	}
	if F == E&255 {
		goto c
	}
	goto w
y:
	G = 1
	H = D - G
	if H != 0 {
		s = s + 2
		t = t + G
		D = H
		goto x
	}
	goto c
k:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(l7))) = V
	S = 0
	goto t
d:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	d = l7 + 12
	e = j
	f = l7 + 4
	g = l7 + 8
	goto a
i:
	if b < 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	w = j
	x = b
z:
	if 9999 < uint32(w) {
		goto d
	}
	if uint32(int32(uint32(ac<<(uint(ad)%32))>>2)) <= uint32(x) {
		goto d
	}
	J = w + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	K = *(*int32)(unsafe.Add(a, uint32(ae+x<<2)))
	if 0 <= K {
		w = J
		x = K
		goto z
	}
	k = J
	goto j
b:
	return 0
l:
	base.MemoryFill(m, y, int32(0), L)
	goto m
p:
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	d = l
	e = r
	f = o
	g = n
	goto a
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	base.MemoryCopy(m, int32(int64(r)+int64(q<<(uint(v)%32))), int32(int64(aj)+int64(O)), c)
	goto r
}
func Fn1977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, b, o, R, h, S, e, c, T, U, i, V, z, W, p, q int32
	var A, B, C, j, D, k, E, X, r, Y, l, s, F, Z, G, H int32
	var aa, ab, ac, ad, ae, n, I, af, ag, t, J, ah, K, L, ai, aj int32
	var ak, u, al, v, w, am, x, an, d, y, N, O, f, ao, g, ap int32
	var P, aq, ar, as, at int32
	Q = m.G0
	b = Q - 96
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto i
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[27]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 8 {
		goto j
	}
	r = c
k:
	if r != 0 {
		goto l
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
i:
	Fn9529(m, 1, 3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 0
	Fn9530(m, 1, h, h, h, h)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		goto b
	}
a:
	return
e:
	O = N ^ 1
	if y == 0 {
		goto f
	}
	if O == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if f < 0 {
		goto m
	}
	if f != 0 {
		goto n
	}
o:
	if f != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
r:
	t = l0 + 80
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J != 4 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	K = 0
	L = ah
t:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	u = K
u:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(al-8)))
	if u|n != 0 {
		d = v
		y = u
		N = n
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w < 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x < 0 {
		goto w
	}
	if w != 0 {
		goto x
	}
y:
	if x != 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(af-8)))
	d = ag
	y = l
	N = I
	goto e
h:
	if o == 3 {
		goto r
	}
	I = n
	goto g
l:
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Fn9530(m, 3, 1, ad+16, 0, e)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
c:
	l = 1
	if o == l {
		I = l
		goto g
	}
	s = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F != 4 {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	G = Z
	H = 0
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	n = H
	goto h
j:
	if c == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if i == c {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if V&1 != 0 {
		goto D
	}
	C = i
E:
	j = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(j == c)
	if j == c {
		k = D
		goto d
	}
	if j != 0 {
		C = j
		goto E
	}
	k = D
d:
	E = k
F:
	if E != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[27]))
	r = X
	goto k
D:
	z = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if z == 0 {
		goto G
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+288))
	p = W
	q = z - 1
H:
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	B = base.B2i32(A == c)
	if A == c {
		k = B
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto H
	}
	k = B
	goto d
G:
	E = 0
	goto F
I:
	aa = Fn9553(m, s, b+92, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		n = 0
		goto h
	}
	Fn9530(m, 9, 2, 0, 1, s)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
B:
	if F != 1 {
		goto I
	}
	G = 0
	H = 1
	goto C
J:
	ai = Fn9553(m, t, b+88, 3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		u = 0
		goto u
	}
	Fn9530(m, 9, 3, 0, 1, t)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
s:
	if J != 1 {
		goto J
	}
	K = l
	L = 0
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	Fn9538(m, 2, 8432941, b+32)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	Fn9538(m, 3, 8432941, b+48)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[28]))) = w
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29]))) = x
	goto A
f:
	if y|O == 0 {
		goto K
	}
	P = 4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	as = Fn11266(m, b+72, b+56)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = as
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn9538(m, 2, 8432941, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = f
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = f
	goto q
K:
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g < 0 {
		goto L
	}
	if g != 0 {
		goto M
	}
N:
	if g != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	Fn9538(m, 3, 8432941, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = g
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = g
	goto P
}
func Fn2221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ae, x, c, j, g, y, q, k, e, z, h, af, ag, ah, A, ai int32
	var B, r, aj, C, D, s, ak, E, F, G, t, H, I, J, K, L int32
	var N, O, i, P, b, l, Q, n, o, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, f, p, d, u, v, w int32
	var ad int64
	ae = m.G0
	x = 16
	c = ae - x
	m.G0 = c
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(c))) = ad
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l1 + x
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	h = z & 15
	switch h - 1 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		goto e
	case 8, 9, 10, 11:
		goto f
	case 12, 13, 14:
		goto g
	default:
		H = y
		I = q
		J = k
		K = g
	}
h:
	L = j ^ J
	N = j ^ I
	O = j ^ K
	i = L + N + O + (H ^ j)
	P = i + N
	b = 16
	l = -2048144789
	Q = (int32(uint32(P)>>(uint(b)%32)) ^ P) * l
	n = 13
	o = -1028477387
	R = (int32(uint32(Q)>>(uint(n)%32)) ^ Q) * o
	S = int32(uint32(R)>>(uint(b)%32)) ^ R
	T = (int32(uint32(i)>>(uint(b)%32)) ^ i) * l
	U = (int32(uint32(T)>>(uint(n)%32)) ^ T) * o
	V = L + i
	W = (int32(uint32(V)>>(uint(b)%32)) ^ V) * l
	X = (int32(uint32(W)>>(uint(n)%32)) ^ W) * o
	Y = int32(uint32(X)>>(uint(b)%32)) ^ X
	Z = i + O
	aa = (int32(uint32(Z)>>(uint(b)%32)) ^ Z) * l
	ab = (int32(uint32(aa)>>(uint(n)%32)) ^ aa) * o
	ac = int32(uint32(ab)>>(uint(b)%32)) ^ ab
	f = S + (int32(uint32(U)>>(uint(b)%32)) ^ U) + Y + ac
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + ac
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + S
	p = -16711936
	d = 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32((f^base.I32_rotr(f, b))&p)>>(uint(d)%32)) ^ base.I32_rotr(f, d)
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = int32(uint32((u^base.I32_rotr(u, b))&p)>>(uint(d)%32)) ^ base.I32_rotr(u, d)
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = int32(uint32((v^base.I32_rotr(v, b))&p)>>(uint(d)%32)) ^ base.I32_rotr(v, d)
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = int32(uint32((w^base.I32_rotr(w, b))&p)>>(uint(d)%32)) ^ base.I32_rotr(w, d)
	m.G0 = c + b
	return
a:
	H = y ^ (t*-888307712|int32(uint32(t*597399067)>>17))*-1425107063
	I = E
	J = F
	K = G
	goto h
b:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	E = q ^ (s*-1752629248|int32(uint32(s*-1425107063)>>16))*951274213
	F = C
	G = D
	t = ak
	goto a
c:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = k ^ (r*-1781923840|int32(uint32(r*951274213)>>15))*-1578923117
	D = B
	s = aj
	goto b
g:
	A = int32(uint32(z) >> (uint(128-h<<3) % 32))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = (int32(uint32(A*-1578923117)>>14)|A*776732672)*597399067 ^ g
	r = ai
	goto c
f:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = g
	r = int32(uint32(ah) >> (uint(96-h<<3) % 32))
	goto c
e:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = k
	D = g
	s = int32(uint32(ag) >> (uint(64-h<<3) % 32))
	goto b
d:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	E = q
	F = k
	G = g
	t = int32(uint32(af) >> (uint(32-h<<3) % 32))
	goto a
}
func Fn2237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, p, j, d, q, e, r, s, t, f, u, g, v, w, k int32
	var x, h, y, l, C, i, n, o, z, A, D, E, F, b, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	B = m.G0
	c = B - 16
	m.G0 = c
	p = 56
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = int32(uint32(j)>>3) & 63
	if uint32(d) < uint32(p) {
		q = p
	} else {
		q = 120
	}
	e = q - d
	r = e << 3
	s = r + j
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = t + int32(uint32(e)>>29) + base.B2i32(uint32(s) < uint32(r))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	f = 64 - d
	if uint32(f) <= uint32(e) {
		u = l1 + 40
		if f != 0 {
			base.MemoryCopy(m, u+d, int32(20767584), f)
		} else {
		}
		Fn2236(m, l1, u)
		a = m.M
		if uint32(d^127) < uint32(e) {
			g = f
			for {
				Fn2236(m, l1, g+20767584)
				a = m.M
				v = g - -64
				if uint32(g+127) < uint32(e) {
					g = v
					continue
				}
				break
				break
			}
			w = v
		} else {
			w = f
		}
		k = w
		x = 0
	} else {
		k = 0
		x = d
	}
	h = l1 + 40
	y = e - k
	if y != 0 {
		base.MemoryCopy(m, x+h, k+20767584, y)
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l - -64
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = C + base.B2i32(4294967231 < uint32(l))
	i = int32(uint32(l)>>3) & 63
	if 56 <= uint32(i) {
		n = 64 - i
		if n != 0 {
			base.MemoryCopy(m, i+h, c+8, n)
		} else {
		}
		Fn2236(m, l1, h)
		a = m.M
		o = n
		z = 0
	} else {
		o = 0
		z = i
	}
	A = 8 - o
	if A != 0 {
		base.MemoryCopy(m, z+h, c+8+o, A)
	} else {
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(E)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	G = int32(uint32(F) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(G)
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(uint32(K) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(L)
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(O)
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = int32(uint32(Q) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	W = int32(uint32(V) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(Y)
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = int32(uint32(aa) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ad)
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ag = int32(uint32(af) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ai)
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	al = int32(uint32(ak) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+31)) = uint8(an)
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+30)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+30)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aq = int32(uint32(ap) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+29)) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(ar)
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = c + 16
	return
}
func Fn2247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c, r, f, d, s, e, t, u, h, v, w, i, g, x, j int32
	var y, z, n, A, k, B, o, F, l, p, q, C, D, G, H, I int32
	var b, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap int32
	E = m.G0
	c = E - 16
	m.G0 = c
	r = 56
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = int32(uint32(f)>>3) & 63
	if uint32(d) < uint32(r) {
		s = r
	} else {
		s = 120
	}
	e = s - d
	t = e << 3
	u = t + f
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = h + int32(uint32(e)>>29) + base.B2i32(uint32(u) < uint32(t))
	v = 16
	w = -16711936
	i = 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((f^base.I32_rotr(f, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(f, i)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((h^base.I32_rotr(h, v))&w)>>(uint(i)%32)) ^ base.I32_rotr(h, i)
	g = 64 - d
	if uint32(g) <= uint32(e) {
		x = l1 + 40
		if g != 0 {
			base.MemoryCopy(m, x+d, int32(20768272), g)
		} else {
		}
		Fn2244(m, l1, x)
		a = m.M
		if uint32(d^127) < uint32(e) {
			j = g
			for {
				Fn2244(m, l1, j+20768272)
				a = m.M
				y = j - -64
				if uint32(j+127) < uint32(e) {
					j = y
					continue
				}
				break
				break
			}
			z = y
		} else {
			z = g
		}
		n = z
		A = 0
	} else {
		n = 0
		A = d
	}
	k = l1 + 40
	B = e - n
	if B != 0 {
		base.MemoryCopy(m, A+k, n+20768272, B)
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o - -64
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = F + base.B2i32(4294967231 < uint32(o))
	l = int32(uint32(o)>>3) & 63
	if 56 <= uint32(l) {
		p = 64 - l
		if p != 0 {
			base.MemoryCopy(m, l+k, c+8, p)
		} else {
		}
		Fn2244(m, l1, k)
		a = m.M
		q = p
		C = 0
	} else {
		q = 0
		C = l
	}
	D = 8 - q
	if D != 0 {
		base.MemoryCopy(m, C+k, c+8+q, D)
	} else {
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 8
	J = int32(uint32(I) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(L)
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+6)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = int32(uint32(O) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+10)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = int32(uint32(T) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+15)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(W)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = int32(uint32(Y) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(ab)
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(uint32(ad) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+23)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+22)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+21)) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = int32(uint32(ai) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+22)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*uint8)(unsafe.Add(a, uint32(l0)+23)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(al)
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+26)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(am)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ao = int32(uint32(an) >> (uint(b) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*uint8)(unsafe.Add(a, uint32(l0)+27)) = uint8(ap)
	base.MemoryFill(m, l1, int32(0), int32(104))
	m.G0 = c + 16
	return
}
func Fn2255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, e, A, f, B, g, h, C, j, D, E, w, F, k, G, l int32
	var x, H, y, I, n, d, J, o, K, L, i, N, O int32
	var b, P, Q, p, q, r, s, t, u, v, c, z, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	R = m.G0
	e = R - 16
	m.G0 = e
	A = 112
	b = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	f = int32(uint32(base.I32_wrap_i64(b))>>3) & 127
	if uint32(f) < uint32(A) {
		B = A
	} else {
		B = 240
	}
	g = B - f
	P = base.I64_extend_i32_u(g) << 3
	Q = P + b
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = Q
	p = 56
	q = 65280
	r = 40
	s = 16711680
	t = 24
	u = 4278190080
	v = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = b<<(uint(p)%64) | b&q<<(uint(r)%64) | (b&s<<(uint(t)%64) | b&u<<(uint(v)%64)) | (int64(uint64(b)>>(uint(v)%64))&u | int64(uint64(b)>>(uint(t)%64))&s | (int64(uint64(b)>>(uint(r)%64))&q | int64(uint64(b)>>(uint(p)%64))))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(e))) = c<<(uint(p)%64) | c&q<<(uint(r)%64) | (c&s<<(uint(t)%64) | c&u<<(uint(v)%64)) | (int64(uint64(c)>>(uint(v)%64))&u | int64(uint64(c)>>(uint(t)%64))&s | (int64(uint64(c)>>(uint(r)%64))&q | int64(uint64(c)>>(uint(p)%64))))
	if uint64(Q) < uint64(P) {
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = c + 1
	} else {
	}
	h = 128 - f
	if uint32(h) <= uint32(g) {
		C = l1 + 80
		if h != 0 {
			base.MemoryCopy(m, C+f, int32(20768272), h)
		} else {
		}
		Fn2250(m, l1, C)
		a = m.M
		if uint32(f^255) < uint32(g) {
			j = h
			for {
				Fn2250(m, l1, j+20768272)
				a = m.M
				D = j + 128
				if uint32(j+255) < uint32(g) {
					j = D
					continue
				}
				break
				break
			}
			E = D
		} else {
			E = h
		}
		w = E
		F = 0
	} else {
		w = 0
		F = f
	}
	k = l1 + 80
	G = g - w
	if G != 0 {
		base.MemoryCopy(m, F+k, w+20768272, G)
	} else {
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = z + 128
	l = int32(uint32(base.I32_wrap_i64(z))>>3) & 127
	if 18446744073709551488 <= uint64(z) {
		S = *(*int64)(unsafe.Add(a, uint32(l1)+72))
		*(*int64)(unsafe.Add(a, uint32(l1)+72)) = S + 1
	} else {
	}
	if 112 <= uint32(l) {
		x = 128 - l
		if x != 0 {
			base.MemoryCopy(m, l+k, e, x)
		} else {
		}
		Fn2250(m, l1, k)
		a = m.M
		H = 0
		y = x
	} else {
		H = l
		y = 0
	}
	I = 16 - y
	if I != 0 {
		base.MemoryCopy(m, H+k, y+e, I)
	} else {
	}
	n = -64
	for {
		d = l0 + n
		J = -64
		o = l1 + n
		K = 71
		T = int64(*(*uint8)(unsafe.Add(a, uint32(o+K))))
		*(*uint8)(unsafe.Add(a, uint32(d-J))) = uint8(T)
		L = 70
		U = int64(*(*uint16)(unsafe.Add(a, uint32(o+L))))
		*(*uint8)(unsafe.Add(a, uint32(d+65))) = uint8(U)
		i = o - J
		V = *(*int64)(unsafe.Add(a, uint32(i)))
		W = int64(uint64(V) >> 40)
		*(*uint8)(unsafe.Add(a, uint32(d+66))) = uint8(W)
		N = 68
		X = int64(*(*uint32)(unsafe.Add(a, uint32(o+N))))
		*(*uint8)(unsafe.Add(a, uint32(d+67))) = uint8(X)
		Y = *(*int64)(unsafe.Add(a, uint32(i)))
		Z = int64(uint64(Y) >> 24)
		*(*uint8)(unsafe.Add(a, uint32(d+N))) = uint8(Z)
		aa = *(*int64)(unsafe.Add(a, uint32(i)))
		ab = int64(uint64(aa) >> 16)
		*(*uint8)(unsafe.Add(a, uint32(d+69))) = uint8(ab)
		ac = *(*int64)(unsafe.Add(a, uint32(i)))
		ad = int64(uint64(ac) >> 8)
		*(*uint8)(unsafe.Add(a, uint32(d+L))) = uint8(ad)
		ae = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*uint8)(unsafe.Add(a, uint32(d+K))) = uint8(ae)
		O = n + 8
		if O != 0 {
			n = O
			continue
		}
		break
		break
	}
	base.MemoryFill(m, l1, int32(0), int32(208))
	m.G0 = e + 16
	return
}
func Fn2319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, U, V, W, X, Y, h, d, Z, aa, c, ab, e, f int32
	var ac, i, ad, ae, af, ag, ah, v, l, w, x, j, y, g, ai, z int32
	var aj, n, ak, al, A, am, an, ao, B, ap, aq, ar, C, as, at, r int32
	var D, s, E, au, F, av, aw, G, H, ax, I, ay, az, aA, aB, o int32
	var aC, J, aD, aE, aF, aG, K, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var L, aQ, aR, aS, t, aT, aU, aV, N, aW, aX, k, aY, O, P, p int32
	var q, Q, aZ, a0, u, a1, a2, R, a3, a4 int32
	S = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*uint8)(unsafe.Add(a, uint32(b)+27)) = uint8(S)
	V = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 27
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	W = Fn9565(m, U, 8990917, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == -1 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = h - 12
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z == 0 {
		goto d
	}
	c = h - 16
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(ab)+32))
	f = Fn9490(m, e&-8+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	i = f + 16
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m.T0[af].(func(*base.Module, int32, int32))(m, i, ad)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h-8))))
	if ah&1 != 0 {
		goto e
	}
f:
	aS = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(aS)
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+48))
	if aU != 0 {
		goto g
	}
	N = t
h:
	Fn9443(m, N)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	if aX == 1 {
		goto i
	}
	k = Fn9493(m, e, 2, 24)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	O = e << 1
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 94489280513
	P = k + 16
	if e != 0 {
		goto j
	}
c:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(O+P))) = uint8(a3)
	Fn9443(m, f)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Fn9537(m, 1, 8435270, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(v)+36))
	if l != 0 {
		goto k
	}
	I = v
l:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.T0[az].(func(*base.Module, int32, int32))(m, ay, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	o = h - 4
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	m.T0[aE].(func(*base.Module, int32, int32, int32))(m, aB, aC, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	m.T0[aI].(func(*base.Module, int32, int32, int32))(m, aG, i, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	m.T0[aM].(func(*base.Module, int32, int32))(m, i, aK)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(aP)+36))
	if L != 0 {
		goto m
	}
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn9443(m, aQ)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto f
k:
	w = l & 3
	x = 4
	j = h - x
	y = 0
	if uint32(x) <= uint32(l) {
		goto o
	}
	D = y
p:
	s = D
	E = w
q:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	F = au + s
	av = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aw = av ^ 106
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aw)
	G = 1
	H = E - G
	if H != 0 {
		s = s + G
		E = H
		goto q
	}
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	I = ax
	goto l
o:
	g = y
s:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	z = ai + g
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	n = 106
	ak = aj ^ n
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	A = al + g + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	an = am ^ n
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	B = ao + g + 2
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aq = ap ^ n
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	C = ar + g + 3
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = as ^ n
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(at)
	r = g + 4
	if l&-4 != r {
		g = r
		goto s
	}
	if w == 0 {
		goto r
	}
	D = r
	goto p
m:
	base.MemoryFill(m, aO, int32(0), L)
	goto n
g:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(t-1))))
	N = t - aV
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto b
j:
	p = P
	q = i
	Q = e
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aZ)>>4))+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(a0)
	u = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1&15)+uint32(_consts[31]))))
	*(*uint8)(unsafe.Add(a, uint32(p+u))) = uint8(a2)
	R = Q - u
	if R != 0 {
		p = p + 2
		q = q + u
		Q = R
		goto t
	}
	goto c
	goto c
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, Q, p, g, c, q, h, F, l, R, S, T, U, x, y, G int32
	var i, j, V, W, X, Y, H, I, f, b, d, k, e, J, n, K int32
	var r, z, L, s, t, A, B, C, Z, aa, u, D, E, N, O, v int32
	var P, ab, w int32
	o = 0
	Q = m.G0
	p = Q - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l2
	g = l1
	c = l1
	q = o
	h = l2
d:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if F != 37 {
		goto k
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32(l) <= 82 {
		goto l
	}
	if l != 83 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	x = h + 4
	y = U + (c - g)
e:
	G = c + 2
	g = G
	c = G
	q = q + y
	h = x
	goto d
b:
	m.G0 = p + 16
	return w
c:
	if i == -1 {
		w = o
		goto b
	}
	j = Fn2951(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto f
	}
	if j == 0 {
		w = o
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = Fn2995(m, j, W, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto f
	}
	if X == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 3
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l2
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	f = i + I
	b = I
	d = l1
	k = l2
	e = l1
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J != 37 {
		goto o
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if uint32(n) <= 82 {
		goto p
	}
	if n != 83 {
		goto q
	}
	t = d - e
	if uint32(f-b) < uint32(t) {
		goto a
	}
	if t != 0 {
		goto r
	}
s:
	A = b + t
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(f-A) < uint32(C) {
		goto a
	}
	if C != 0 {
		goto t
	}
u:
	aa = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = k + 4
	E = A + aa
h:
	N = d + 2
	b = E
	d = N
	k = D
	e = N
	goto g
v:
	i = c - g + q
	goto c
w:
	i = -1
	goto c
k:
	if F == 0 {
		goto v
	}
	c = c + 1
	goto d
i:
	goto w
x:
	x = h
	y = c - g + 1
	goto e
l:
	if l == 37 {
		goto x
	}
	if l != 0 {
		goto i
	}
	i = c - g + q + 1
	goto c
m:
	if l != 115 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = Fn28022(m, R)
	a = m.M
	x = h + 4
	y = S + (c - g)
	goto e
f:
	return 0
n:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H - 1
y:
	w = o
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = i
	w = j
	goto b
j:
	if v != 0 {
		goto z
	}
A:
	P = b + v
	if 0 < f-P {
		goto B
	}
C:
	goto a
D:
	O = d - e
	if uint32(f-b) < uint32(O) {
		goto a
	}
	v = O
	goto j
o:
	if J == 0 {
		goto D
	}
	d = d + 1
	goto g
E:
	u = d - e + 1
	if uint32(f-b) < uint32(u) {
		goto a
	}
	if u != 0 {
		goto F
	}
G:
	D = k
	E = b + u
	goto h
p:
	if n == 37 {
		goto E
	}
	if n != 0 {
		goto a
	}
	K = d - e + 1
	if uint32(K) <= uint32(f-b) {
		v = K
		goto j
	}
	goto a
q:
	if n != 115 {
		goto a
	}
	r = d - e
	if uint32(f-b) < uint32(r) {
		goto a
	}
	if r != 0 {
		goto H
	}
I:
	z = b + r
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	s = Fn28022(m, L)
	a = m.M
	if uint32(f-z) < uint32(s) {
		goto a
	}
	if s != 0 {
		goto J
	}
K:
	D = k + 4
	E = s + z
	goto h
H:
	base.MemoryCopy(m, b, e, r)
	goto I
J:
	base.MemoryCopy(m, z, L, s)
	goto K
r:
	base.MemoryCopy(m, b, e, t)
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	base.MemoryCopy(m, A, Z, C)
	goto u
F:
	base.MemoryCopy(m, b, e, u)
	goto G
z:
	base.MemoryCopy(m, b, e, v)
	goto A
B:
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(ab)
	goto C
}
func Fn3588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, a1, j, Z, C, D, aa, ab, ac, ad, ae, af, k, t, E, d int32
	var F, a2, ag, ah, ai, aj, ak, e, l, u, G, H, a3, al, am, an int32
	var ao, ap, f, n, v, I, J, a4, aq, ar, as, at, au, g, o, w int32
	var K, L, a5, av, aw, ax, ay, az, h, p, x, N, O, a6, aA, aB int32
	var aC, aD, aE, i, q, y, P, a7, a8, aF, aG, aH, aI, aJ, r, s int32
	var aK, aL, a9, z, aM, aN, Q, aO, aP, c, b, aQ, aR, ba, aS, bb int32
	var bc, aT, R, aU, aV, S, aW, T, U, bd, aX, be, aY, aZ, V, bf int32
	var W, A, X, a0, Y, bg, bh, bi int32
	_, _, _, _, _, _, _ = a2, a3, a4, a5, a6, a8, a9
	B = 0
	a1 = m.G0
	j = a1 - 128
	m.G0 = j
	Z = l0 + 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	if D == B {
		goto b
	}
	ad = C & 65535
	if ad != 0 {
		goto c
	}
	ae = l0
d:
	af = base.B2i32(ad == 0)
	k = af
	t = l0
	E = ae
	d = af
e:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if F != 0 {
		goto f
	}
	if D != 0 {
		goto g
	}
	ai = t
h:
	aj = 1
	if D != 0 {
		goto i
	}
	ak = d + aj
j:
	e = ak
	l = k
	u = ai
	G = E
k:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+6)))
	if H != 0 {
		goto l
	}
	if F != 0 {
		goto m
	}
	an = u
n:
	ao = 1
	if F != 0 {
		goto o
	}
	ap = e + ao
p:
	f = ap
	n = l
	v = an
	I = G
q:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if J != 0 {
		goto r
	}
	if H != 0 {
		goto s
	}
	as = v
t:
	at = 1
	if H != 0 {
		goto u
	}
	au = f + at
v:
	g = au
	o = n
	w = as
	K = I
w:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if L != 0 {
		goto x
	}
	if J != 0 {
		goto y
	}
	ax = w
z:
	ay = 1
	if J != 0 {
		goto A
	}
	az = g + ay
B:
	h = az
	p = o
	x = ax
	N = K
C:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if O != 0 {
		goto D
	}
	if L != 0 {
		goto E
	}
	aC = x
F:
	aD = 1
	if L != 0 {
		goto G
	}
	aE = h + aD
H:
	i = aE
	q = p
	y = aC
	P = N
I:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if a7 != 0 {
		goto J
	}
	if O != 0 {
		goto K
	}
	aH = y
L:
	aI = 1
	if O != 0 {
		goto M
	}
	aJ = i + aI
N:
	r = aJ
	s = q
	aK = aH
	aL = P
O:
	a9 = base.B2i32(uint32(s) < uint32(r))
	if uint32(s) < uint32(r) {
		goto P
	}
	z = aL
Q:
	if C&65535 != 0 {
		goto R
	}
	aM = l0
S:
	if z == Z {
		goto T
	}
	aN = z
U:
	if uint32(s) < uint32(r) {
		goto V
	}
	Q = s
W:
	if 2 <= uint32(Q) {
		goto X
	}
	aO = 0
Y:
	aP = 0
	c = aP
	b = j
	aQ = aP
Z:
	if aQ&1 != 0 {
		goto aa
	}
ab:
	aS = l0 + c<<1
	if aS == aO {
		goto ac
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if R != 0 {
		goto ad
	}
	if j+128-b == 0 {
		goto ae
	}
	be = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(be)
	aY = 1
af:
	aZ = aY
ag:
	V = aZ + b
	if c == 7 {
		Y = V
		goto ah
	}
	bf = 58
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(bf)
	W = c
	A = V + 1
	X = 0
a:
	a0 = W + 1
	if uint32(a0) < 8 {
		c = a0
		b = A
		aQ = X
		goto Z
	}
	Y = A
ah:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(bg)
	bh = Fn8210(m, j, Y-j, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto ai
	}
	m.G0 = j + 128
	return bh
b:
	aa = C & 65535
	if aa != 0 {
		goto aj
	}
	ab = l0
ak:
	if aa != 0 {
		goto al
	}
	ac = 2
am:
	k = B
	t = ab
	E = B
	d = ac
	goto e
aj:
	ab = Z
	goto ak
al:
	ac = 1
	goto am
c:
	ae = 0
	goto d
f:
	a2 = base.B2i32(uint32(k) < uint32(d))
	if uint32(k) < uint32(d) {
		goto an
	}
	ag = E
ao:
	if uint32(k) < uint32(d) {
		goto ap
	}
	ah = k
aq:
	e = d
	l = ah
	u = t
	G = ag
	goto k
an:
	ag = t
	goto ao
ap:
	ah = d
	goto aq
g:
	ai = l0 + 4
	goto h
i:
	ak = aj
	goto j
l:
	a3 = base.B2i32(uint32(l) < uint32(e))
	if uint32(l) < uint32(e) {
		goto ar
	}
	al = G
as:
	if uint32(l) < uint32(e) {
		goto at
	}
	am = l
au:
	f = e
	n = am
	v = u
	I = al
	goto q
ar:
	al = u
	goto as
at:
	am = e
	goto au
m:
	an = l0 + 6
	goto n
o:
	ap = ao
	goto p
r:
	a4 = base.B2i32(uint32(n) < uint32(f))
	if uint32(n) < uint32(f) {
		goto av
	}
	aq = I
aw:
	if uint32(n) < uint32(f) {
		goto ax
	}
	ar = n
ay:
	g = f
	o = ar
	w = v
	K = aq
	goto w
av:
	aq = v
	goto aw
ax:
	ar = f
	goto ay
s:
	as = l0 + 8
	goto t
u:
	au = at
	goto v
x:
	a5 = base.B2i32(uint32(o) < uint32(g))
	if uint32(o) < uint32(g) {
		goto az
	}
	av = K
aA:
	if uint32(o) < uint32(g) {
		goto aB
	}
	aw = o
aC:
	h = g
	p = aw
	x = w
	N = av
	goto C
az:
	av = w
	goto aA
aB:
	aw = g
	goto aC
y:
	ax = l0 + 10
	goto z
A:
	az = ay
	goto B
D:
	a6 = base.B2i32(uint32(p) < uint32(h))
	if uint32(p) < uint32(h) {
		goto aD
	}
	aA = N
aE:
	if uint32(p) < uint32(h) {
		goto aF
	}
	aB = p
aG:
	i = h
	q = aB
	y = x
	P = aA
	goto I
aD:
	aA = x
	goto aE
aF:
	aB = h
	goto aG
E:
	aC = l0 + 12
	goto F
G:
	aE = aD
	goto H
J:
	a8 = base.B2i32(uint32(q) < uint32(i))
	if uint32(q) < uint32(i) {
		goto aH
	}
	aF = P
aI:
	if uint32(q) < uint32(i) {
		goto aJ
	}
	aG = q
aK:
	r = i
	s = aG
	aK = y
	aL = aF
	goto O
aH:
	aF = y
	goto aI
aJ:
	aG = i
	goto aK
K:
	aH = l0 + 14
	goto L
M:
	aJ = aI
	goto N
P:
	z = aK
	goto Q
R:
	aM = z
	goto S
T:
	aN = aM
	goto U
V:
	Q = r
	goto W
X:
	aO = aN
	goto Y
aa:
	aR = 1
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l0+c<<(uint(aR)%32)))))
	if ba == 0 {
		W = c
		A = b
		X = aR
		goto a
	}
	goto ab
ac:
	bb = 58
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bb)
	if c != 0 {
		goto aL
	}
	bc = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bc)
	aT = b + 2
aM:
	W = c + (Q - 1)
	A = aT
	X = 1
	goto a
aL:
	aT = b + 1
	goto aM
ad:
	aU = 0
	aV = R
aN:
	S = aU + 1
	aW = int32(uint32(aV) >> 4)
	if aW != 0 {
		aU = S
		aV = aW
		goto aN
	}
	T = R
	U = b + S - 1
aO:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(T&15)+uint32(_consts[32]))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(bd)
	aX = int32(uint32(T) >> 4)
	if aX != 0 {
		T = aX
		U = U - 1
		goto aO
	}
	aY = S
	goto af
ae:
	aZ = 0
	goto ag
ai:
	return 0
}
func Fn3616(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, ah, b, z, A, ai, B, g, C, D, E, aj, ak, F, G, H int32
	var I, al, am, d, an, ao, e, ap, aq, c, ar, as, at, au, av, aw int32
	var f, ax, J, K, L, i, j, N, ay, O, az, P, k, Q, l, n int32
	var R, S, T, o, p, U, aA, V, aB, W, q, X, r, Y, aC, s int32
	var t, Z, aa, u, v, ab, aD, ac, aE, ad, w, ae, x, af, aF, ag int32
	var h, aG int32
	y = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(z) {
		goto k
	}
	if z == 0 {
		goto c
	}
	g = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	f = D
m:
	if f == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if J != 4 {
		s = f
		t = J
		goto d
	}
	K = f + 16
	L = 8818017
	if K == L {
		goto o
	}
	i = K
	j = L
	N = 4
p:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+uint32(_consts[12]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[12]))))
	if O == P {
		goto q
	}
	l = O - P
e:
	if l == 0 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if R != 4 {
		s = n
		t = R
		goto d
	}
	S = n + 16
	T = 8751914
	if S == T {
		goto s
	}
	o = S
	p = T
	U = 4
t:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[12]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[12]))))
	if V == W {
		goto u
	}
	r = V - W
f:
	if r == 0 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	s = Y
	t = aC
d:
	if t != 6 {
		goto g
	}
	Z = s + 16
	aa = 8392832
	if Z == aa {
		goto w
	}
	u = Z
	v = aa
	ab = 6
x:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[12]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[12]))))
	if ac == ad {
		goto y
	}
	x = ac - ad
h:
	if x != 0 {
		goto g
	}
	af = 3
	*(*int32)(unsafe.Add(a, _consts[33])) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
a:
	m.G0 = b + 16
	return
v:
	*(*int32)(unsafe.Add(a, _consts[33])) = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
i:
	if base.B2i32(h&2095104 != 55296)&base.B2i32(uint32(h) <= 1114111) == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = h
	*(*int32)(unsafe.Add(a, _consts[33])) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	h = ag
	goto i
B:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = aw
	goto m
c:
	am = *(*int32)(unsafe.Add(a, _consts[33]))
	switch am {
	case 0:
		goto C
	default:
	case 2:
		goto D
	case 3:
		goto E
	}
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	goto a
j:
	Fn9530(m, F, H, 0, I, G)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	goto a
k:
	A = 1
	Fn9529(m, 0, A)
	a = m.M
	ai = m.ExcPending
	if ai == 0 {
		B = 0
		F = A
		G = B
		H = y
		I = B
		goto j
	}
b:
	return
F:
	E = 1
	aj = Fn9560(m, g, b+12, b+8, E)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj != 0 {
		goto B
	}
	F = 9
	G = g
	H = E
	I = 29
	goto j
l:
	switch C - 1 {
	case 0:
		goto c
	default:
		goto F
	case 3:
		goto A
	}
E:
	c = Fn9464(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	au = int32(*(*uint16)(unsafe.Add(a, _consts[36])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(au)
	goto a
D:
	e = Fn9464(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1735290732
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto a
C:
	d = Fn9464(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1701736302
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto a
n:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = ax
	goto i
o:
	l = 0
	goto e
G:
	l = 0
	goto e
q:
	k = 1
	Q = N - k
	if Q != 0 {
		i = i + k
		j = j + k
		N = Q
		goto p
	}
	goto G
r:
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
s:
	r = 0
	goto f
H:
	r = 0
	goto f
u:
	q = 1
	X = U - q
	if X != 0 {
		o = o + q
		p = p + q
		U = X
		goto t
	}
	goto H
g:
	Fn9538(m, 1, 8457430, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
w:
	x = 0
	goto h
I:
	x = 0
	goto h
y:
	w = 1
	ae = ab - w
	if ae != 0 {
		u = u + w
		v = v + w
		ab = ae
		goto x
	}
	goto I
z:
	Fn9538(m, 1, 8457405, 0)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, X, b, j, u, Y, k, Z, aa, v, w, ab, c, l, x, y int32
	var z, ac, ad, d, A, n, B, C, D, ae, E, F, o, p, q, r int32
	var af, ag, g, e, ah, G, H, I, ai, h, aj, J, ak, al, am, K int32
	var an, s, L, ao, ap, aq, N, ar, O, as, at, au, P, av, Q, R int32
	var aw, t, ax, ay, az, S, T, U, aA, aB, aC, V, aD, aE, f, aF int32
	var W int32
	_, _ = ap, ay
	i = 0
	X = m.G0
	b = X - 608
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-4) <= 4294967292 {
		goto j
	}
	k = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto k
	}
	v = 1
	w = Fn9547(m, k, v)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if w != 0 {
		c = w
		goto e
	}
	o = 9
	p = k
	q = v
	r = 4
f:
	Fn9530(m, o, q, 0, r, p)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
b:
	m.G0 = b + 608
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	aF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aF&64 != 0 {
		goto l
	}
	W = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = W
	goto b
n:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aD&64 != 0 {
		f = c
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
	f = c
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	R = 0
	Fn11260(m, b+80, 27, R, R)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	t = -108
o:
	ax = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	ay = Fn11307(m, b+80, ax, b+24)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	S = t + 4
	if S != 0 {
		t = S
		goto o
	}
	T = 0
	U = Fn3652(m, c, b+80, T, T, l2, Q)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn11320(m, b+80)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = U
	aC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if aC&64 != 0 {
		goto p
	}
	V = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V
	goto b
r:
	P = Fn3621(m, 0, 3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if P == 0 {
		goto b
	}
	Q = P
	goto g
d:
	e = Fn3621(m, g, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	if d == 0 {
		Q = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = d + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	if H == G {
		goto n
	}
	I = 0
s:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b+604, b+72, b+80, 128, b+76)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	J = I & 1
	if J != 0 {
		goto h
	}
	if 4 < uint32(h) {
		goto h
	}
	ak = Fn3652(m, c, 0, b+80, h, l2, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = ak
	goto c
t:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	g = ag
	goto d
j:
	u = 1
	Fn9529(m, u, 3)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		o = u
		p = i
		q = i
		r = 0
		goto f
	}
a:
	return
e:
	if j == 1 {
		goto r
	}
	l = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 6 {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	d = ad
i:
	A = 0
	if j != 3 {
		g = A
		goto d
	}
	n = l0 + 80
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B == 6 {
		goto t
	}
	if B == 1 {
		g = A
		goto d
	}
	C = 3
	D = Fn9547(m, n, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if D != 0 {
		g = D
		goto d
	}
	E = n
	F = C
v:
	o = 9
	p = E
	q = F
	r = 5
	goto f
k:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	c = aa
	goto e
u:
	if x == 1 {
		d = i
		goto i
	}
	y = 2
	z = Fn9547(m, l, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z != 0 {
		d = z
		goto i
	}
	E = l
	F = y
	goto v
w:
	O = 0
	as = Fn3652(m, c, b+24, O, O, l2, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn11320(m, b+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	f = as
	goto c
h:
	if J == 0 {
		goto x
	}
y:
	if h != 0 {
		goto z
	}
A:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ar != 0 {
		I = 1
		goto s
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	K = 0
	Fn11260(m, b+24, am, K, K)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto y
z:
	s = b + 80
	L = h
B:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	ap = Fn11304(m, b+24, ao, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	N = L - 1
	if N != 0 {
		s = s + 4
		L = N
		goto B
	}
	goto A
p:
	V = 6
	goto q
l:
	W = 6
	goto m
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, j, v, w, x, y, z, A, q, Q, R, B, C, r, s int32
	var t, D, e, d, k, b, S, T, U, V, E, W, c, X, l, n int32
	var F, G, H, I, J, K, u, Y, Z, L, N, O, aa, f, g, P int32
	var o, p int32
	h = l1 << 1
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(i-j) < uint32(h) {
		goto h
	}
	r = j
	s = i
i:
	if l1 == 0 {
		o = r
		p = s
		goto c
	}
	t = l0
	D = l1
	e = h - 2
	d = r
	k = s
j:
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(b) <= 1105 {
		goto k
	}
	if uint32(b+-8192) <= 1602 {
		goto l
	}
	if uint32(b-12288) <= 981 {
		goto m
	}
	if uint32(b-19968) <= 20991 {
		goto n
	}
	if 254 < uint32(b-65280) {
		goto f
	}
	E = b & 255
	if E == 4 {
		goto o
	}
	if E == 94 {
		goto p
	}
	if uint32(b-65281) <= 92 {
		goto q
	}
	if 5 < uint32(b-65504) {
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[38]))))
	c = W
a:
	if uint32(c) < 41216 {
		goto f
	}
	if 160 < uint32(c&255) {
		goto r
	}
f:
	if 127 < uint32(b) {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(b)
	f = d + 1
	g = k
d:
	P = D - 1
	if P != 0 {
		t = t + 4
		D = P
		e = e - 2
		d = f
		k = g
		goto j
	}
	o = f
	p = g
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
h:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	w = 1
	x = i - v - 16
	y = int32(uint32(x) >> (uint(w) % 32))
	if uint32(h) < uint32(y) {
		goto s
	}
	z = h
t:
	A = z + x
	q = Fn9507(m, v, w, A, 17)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	if q == 0 {
		o = j
		p = i
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	B = 16
	C = q + B
	r = C + (j - R) - B
	s = A + C
	goto i
s:
	z = y
	goto t
e:
	return
r:
	O = 8
	aa = c<<(uint(O)%32) | int32(uint32(c&65280)>>(uint(O)%32))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aa)
	f = d + 2
	g = k
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn3937(m, b, 2759, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e) <= uint32(l-n) {
		f = n
		g = l
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	G = 1
	H = l - F - 16
	I = int32(uint32(H) >> (uint(G) % 32))
	if uint32(e) < uint32(I) {
		goto u
	}
	J = e
v:
	K = J + H
	u = Fn9507(m, F, G, K, 17)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto e
	}
	if u == 0 {
		o = n
		p = l
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = u
	L = 16
	N = u + L
	f = N + (n - Z) - L
	g = N + K
	goto d
k:
	switch b - 324 {
	case 0, 4:
		goto b
	case 1, 2, 3:
		goto g
	default:
	}
	switch b - 593 {
	case 0, 16:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto g
	default:
	}
	if b == 183 {
		goto b
	}
g:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[39]))))
	c = S
	goto a
l:
	switch b - 8212 {
	case 0:
		goto b
	case 1:
		c = 41386
		goto a
	default:
	}
	if 4294967285 < uint32(b-8570) {
		goto b
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[40]))))
	c = T
	goto a
m:
	if b != 12539 {
		U = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[41]))))
		c = U
		goto a
	}
	c = 41380
	goto a
n:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[42]))))
	c = V
	goto a
o:
	c = 41447
	goto a
p:
	c = 41387
	goto a
q:
	c = b - 23392
	goto a
u:
	J = I
	goto v
}
func Fn4752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, C, b, l, D, E, F, n, G, H, c, g, I, o, J, K int32
	var L, N, h, i, p, j, e, O, P, q, Q, R, S, r, T, U int32
	var V, s, W, X, d, Y, t, Z, aa, ab, u, ac, ad, ae, af, v int32
	var ag, ah, ai, w, aj, ak, al, am, x, an, ao, ap, aq, f, y, z int32
	var ar, as, at, A, au, B, av, aw int32
	_, _, _, _, _, _, _, _, _ = J, Q, T, W, Z, ac, ag, aj, an
	k = 0
	C = m.G0
	b = C - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(l)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 30
	E = Fn9565(m, D, 9288995, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	c = n - H
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if L == 1 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+36))
	switch h {
	case 0:
		i = g
		goto d
	case 1:
		goto g
	case 2, 3:
		e = h
		goto h
	default:
	}
	if h != 9021976 {
		goto i
	}
	i = g
d:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(i)+228)))
	if p&64 != 0 {
		goto j
	}
	if p&32 == 0 {
		goto k
	}
	j = 3
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	e = j
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if O == 0 {
		goto m
	}
n:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+168))
	f = aq & 15728640
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y)+228)))
	ar = z | 128
	*(*uint16)(unsafe.Add(a, uint32(y)+228)) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = Fn4751(m, as, e, at, f)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(B)+228)))
	aw = av&65407 | z&128
	*(*uint16)(unsafe.Add(a, uint32(B)+228)) = uint16(aw)
	if A != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = b + 48
	return
a:
	return
e:
	I = *(*int32)(unsafe.Add(a, _consts[43]))
	o = 0
	J = Fn10008(m, I, o, 8490653, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if d <= 8191 {
		goto p
	}
	if d == 8192 {
		goto q
	}
	if d == 9021976 {
		goto n
	}
r:
	ab = *(*int32)(unsafe.Add(a, _consts[43]))
	u = 0
	ac = Fn10008(m, ab, u, 9191391, u)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
i:
	V = *(*int32)(unsafe.Add(a, _consts[43]))
	s = 0
	W = Fn10008(m, V, s, 9066262, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
g:
	S = *(*int32)(unsafe.Add(a, _consts[44]))
	r = 0
	T = Fn10008(m, S, r, 9066335, r)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
k:
	P = *(*int32)(unsafe.Add(a, _consts[44]))
	q = 0
	Q = Fn10008(m, P, q, 9066335, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	i = N
	goto d
j:
	j = 2
	goto l
q:
	if e == 3 {
		goto s
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if al != 0 {
		goto t
	}
	am = *(*int32)(unsafe.Add(a, _consts[43]))
	x = 0
	an = Fn10008(m, am, x, 8728516, x)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
u:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if ae != 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, _consts[43]))
	v = 0
	ag = Fn10008(m, af, v, 8728374, v)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	if d == 0 {
		f = d
		goto c
	}
	if d != 4096 {
		goto r
	}
	if e != 3 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, _consts[43]))
	t = 0
	Z = Fn10008(m, Y, t, 8667810, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
v:
	f = 1048576
	goto c
s:
	ai = *(*int32)(unsafe.Add(a, _consts[43]))
	w = 0
	aj = Fn10008(m, ai, w, 8667906, w)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	f = 2097152
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto b
}
func Fn5021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, ag, b, j, ah, ai, aj, C, D, ak, al, am, an, E, ao, q int32
	var r, k, ap, F, G, s, d, t, e, u, aq, ar, v, H, I, J int32
	var l, n, as, at, au, K, L, w, f, x, g, y, av, aw, z, N int32
	var O, P, o, p, ax, ay, az, A, aA, aB, aC, c, Q, aD, aE, aF int32
	var aG, aH, aI, R, S, aJ, aK, aL, T, aM, U, aN, V, aO, aP, aQ int32
	var aR, W, X, aS, aT, B, aU, aV, Y, Z, aW, aX, aY, aZ, aa, a0 int32
	var h int32
	var ab int64
	var ac, ad, a1, a2, ae, af float64
	_, _ = aD, aX
	i = 0
	ag = m.G0
	b = ag - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = -1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	aj = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	C = 16
	*(*int32)(unsafe.Add(a, uint32(b+C))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 68
	if ai == 8 {
		goto h
	}
	D = i
i:
	ak = Fn9566(m, ah, D, 9291125, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		h = j
		goto b
	}
	if l1 == 0 {
		goto j
	}
k:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+56))
	if base.F64_gt(ac, float64(2.147483647e+09)) != 0 {
		goto l
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_gt(ad, float64(2.147483647e+09)) != 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E < 0 {
		goto n
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if r == q {
		A = q
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ap == 47 {
		goto c
	}
	if uint32(r) < 7 {
		A = q
		goto f
	}
	F = 9215446
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if G != 0 {
		goto o
	}
	J = F
p:
	l = J
	n = 0
d:
	as = Fn27873(m, n)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	au = Fn27873(m, at)
	a = m.M
	if as-au == 0 {
		goto c
	}
	K = 9215624
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L != 0 {
		goto q
	}
	P = K
r:
	o = P
	p = 0
e:
	ax = Fn27873(m, p)
	a = m.M
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	az = Fn27873(m, ay)
	a = m.M
	A = base.B2i32(ax-az == 0)
f:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aA != -1 {
		goto c
	}
	if A != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 6379
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	c = aC - 8
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q != 0 {
		goto s
	}
	R = r
	S = E
	ae = ac
	af = ad
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	T = Fn5549(m, aJ, R, aK, ae, af, l1, aL, S)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		B = T
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	V = Fn11258(m, aN, 8702188, 6)
	a = m.M
	if V != 0 {
		goto u
	}
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	W = Fn11258(m, aR, 8734635, 4)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if W == 0 {
		B = X
		goto g
	}
	Fn5443(m, X, W)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aT
g:
	aU = Fn5453(m, B)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if aU == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+148))
	if Z != 0 {
		goto x
	}
	aa = Y
y:
	Fn5555(m, aa)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	h = -1
b:
	m.G0 = b + 96
	return h
h:
	D = l0 + C
	goto i
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto k
l:
	Fn11882(m, 8437522, 0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = j
	goto b
m:
	Fn11882(m, 8437719, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = j
	goto b
n:
	Fn11882(m, 8716091, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = j
	goto b
o:
	s = k + 1
	d = F
	t = 6
	e = G
z:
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
		goto A
	}
B:
	v = 1
	H = d + v
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if I != 0 {
		s = s + v
		d = H
		t = t - v
		e = I
		goto z
	}
	J = H
	goto p
A:
	aq = Fn27873(m, e)
	a = m.M
	ar = Fn27873(m, u)
	a = m.M
	if aq != ar {
		l = d
		n = e
		goto d
	}
	goto B
q:
	w = k + 1
	f = K
	x = 6
	g = L
C:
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
		goto D
	}
E:
	z = 1
	N = f + z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if O != 0 {
		w = w + z
		f = N
		x = x - z
		g = O
		goto C
	}
	P = N
	goto r
D:
	av = Fn27873(m, g)
	a = m.M
	aw = Fn27873(m, y)
	a = m.M
	if av != aw {
		o = f
		p = g
		goto e
	}
	goto E
s:
	aD = Fn5452(m, Q, 0, 1)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn5555(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+56))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = aI
	S = aH
	ae = a2
	af = a1
	goto t
u:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn5548(m, aO, V)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto v
w:
	h = 0
	goto b
x:
	aW = *(*int32)(unsafe.Add(a, _consts[48]))
	aX = Fn9987(m, aW, Z+16, 0)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = aZ
	goto y
}
func Fn5204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, x, y, z, i, A, B, j, C, D, b, E, F, G, H int32
	var I, J, K, k, l, L, N, n, o, O, p, P, Q, R, f, q int32
	var r, g, S, s, T, U, V, W, X, d, Y, Z, aa, ab, ac, t int32
	var ad, ae, af, ag, e, ah, ai, u, aj, h, ak, v, al int32
	var am, an int64
	_ = F
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 20
	if y == 8 {
		goto e
	}
	i = 0
f:
	A = Fn9566(m, x, i, 8702598, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if C == 8 {
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, _consts[48]))
	F = Fn9987(m, E, 8413250, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	return
e:
	i = l0 + 16
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	switch K - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	t = 0
	Fn8929(m, t, 2, 8727202, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	H = Fn5550(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		goto k
	}
	Fn5017(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto j
h:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if b != 0 {
		goto n
	}
	goto i
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ah != 10 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if v&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	goto b
p:
	Fn9443(m, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	ag = af | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(ag)
	goto c
l:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if n&1 != 0 {
		goto c
	}
	if n&2 != 0 {
		goto q
	}
	W = Fn5451(m, b, 9352080, 15)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		goto r
	}
	d = Fn5463(m, b, c+28)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if d == 0 {
		goto s
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Z != 43 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aa != 79 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ab == 75 {
		goto p
	}
d:
	Fn9443(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if k&1 != 0 {
		goto t
	}
	if k != 0 {
		goto c
	}
	N = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(N)
	goto c
t:
	l = 0
	Fn8929(m, l, 1, 9289875, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o != 0 {
		goto u
	}
v:
	Fn11750(m, b+136, 15)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	f = R
	q = Q
w:
	r = f + q
	am = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(r)+7)) = am
	an = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(r))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f + 15
	g = Fn5554(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	V = U | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+120)) = uint16(V)
	goto c
u:
	O = *(*int32)(unsafe.Add(a, uint32(b)+144))
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 15 < uint32(O-p) {
		f = p
		q = o
		goto w
	}
	goto v
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if u&65280 == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aj + 1
	goto b
}
func Fn5335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, c, b, L, l, N, O, P, Q, i, r, R, S, s, T, U int32
	var V, t, W, u, v, e, X, Y, w, Z, x, aa, y, ab, z, ac int32
	var ad, ae, af, n, A, ag, ah, f, B, j, ai, aj, C, ak, D, o int32
	var E, al, am, an, k, F, ao, ap, aq, p, G, ar, as, g, H, at int32
	var au, I, av, aw, ax, ay, J, K, az, aA, aB, aC, aD, aE, d int32
	var q int64
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + -12
	l = -1
	N = Fn9565(m, L, 9005957, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == -1 {
		d = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	i = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if i == 0 {
		d = l
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if S == i {
		goto f
	}
	s = 0
	Fn8929(m, s, 2, 9289528, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = l
b:
	m.G0 = b - -64
	return d
a:
	return 0
f:
	U = Fn28022(m, l2)
	a = m.M
	switch U - 6 {
	case 0:
		goto i
	case 1, 2, 4, 6, 9:
		goto j
	case 3:
		v = 34
		goto g
	case 5:
		goto k
	case 7, 10:
		goto l
	case 8:
		goto m
	default:
	}
	e = 2
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5327(m, c+-32, X, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	x = i + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aa != 0 {
		goto n
	}
	y = w
o:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ab != 0 {
		goto p
	}
	z = 0
q:
	ac = Fn28022(m, l2)
	a = m.M
	Fn5445(m, c+-48, Z+(y+x+z), l2, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn5481(m, c+-48, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if A != 0 {
		goto r
	}
s:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == 0 {
		goto e
	}
	Fn5446(m, c+-48, 9039775, 7)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p = *(*int32)(unsafe.Add(a, uint32(aq)))
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if G == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)+8))
	as = *(*int32)(unsafe.Add(a, uint32(p)+16))
	g = as
	H = G
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	switch at {
	case 0:
		goto h
	default:
		I = g
	case 10:
		goto u
	}
v:
	av = Fn5336(m, c+-48, I)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != -1 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = -1
	goto b
g:
	e = v
	goto c
k:
	W = Fn28023(m, l2, 9108259, 11)
	a = m.M
	if W != 0 {
		goto w
	}
	u = 31
x:
	v = u
	goto g
j:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e = 16
	goto c
l:
	e = 18
	goto c
i:
	V = Fn28023(m, l2, 9115919, 6)
	a = m.M
	if V != 0 {
		goto y
	}
	t = 30
z:
	e = t
	goto c
y:
	t = 66
	goto z
w:
	u = 16
	goto x
n:
	y = x
	goto o
p:
	z = 2
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = ah
	B = A
	j = w
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	switch ai {
	case 0:
		k = j
		goto d
	default:
		C = f
	case 10:
		goto B
	}
C:
	Fn5487(m, c+-48, C, l1, l5)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l5 == 0 {
		k = j
		goto d
	}
	D = j & 65535
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if D == 0 {
		k = o
		goto d
	}
	if D == o&65535 {
		k = o
		goto d
	}
	E = 0
	Fn8929(m, E, 2, 8454842, E)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	d = -1
	goto b
d:
	F = B - 1
	if F != 0 {
		f = f + (ag<<1&8 ^ 24)
		B = F
		j = k
		goto A
	}
	goto s
B:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	C = aj + 8
	goto C
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		goto D
	}
E:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if aB&1 != 0 {
		goto F
	}
G:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = aE
	d = 0
	goto b
h:
	J = H - 1
	if J != 0 {
		g = g + (ar<<1&8 ^ 24)
		H = J
		goto t
	}
	goto e
u:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	I = au + 8
	goto v
D:
	Fn5446(m, c+-48, 9106446, 9)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn5484(m, c+-48, K)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto E
F:
	Fn5446(m, c+-48, 9050932, 10)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = -559038242
	goto G
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, aF, b, aG, n, h, f, aH, o, aI, aJ, O, P, aK, Q, p int32
	var aL, aM, R, S, aN, T, q, aO, aP, U, V, aQ, c, r, aR, aS int32
	var W, X, aT, d, s, Y, aU, aV, Z, aa, ab, t, u, ac, aW, ad int32
	var aX, ae, v, af, w, aY, ag, ah, ai, x, y, aj, aZ, ak, a0, al int32
	var z, am, A, an, a1, ao, ap, aq, B, C, ar, a2, as, a3, at, D int32
	var au, E, a4, av, aw, ax, F, G, ay, a5, az, a6, aA, H, aB, I int32
	var aC, a7, a8, a9, ba, aD, bb, bc, bd, aE, be, bf, bg, bh, bi, bj int32
	var bk, bl, J, K, i, j, k, l, bm, g int32
	var bn, L, N float64
	e = 0
	aF = m.G0
	b = aF - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(e)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if uint32(n-97) < 26 {
		goto o
	}
	h = n
p:
	if h == 66 {
		goto q
	}
	f = 4
r:
	if aG != f {
		goto s
	}
	o = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto t
	}
	O = 1
	P = Fn9547(m, o, O)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if P == 0 {
		J = o
		K = O
		goto c
	}
	Q = P
u:
	p = l0 - -64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 6 {
		goto v
	}
	R = 2
	S = Fn9547(m, p, R)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if S == 0 {
		J = p
		K = R
		goto c
	}
	T = S
w:
	q = l0 + 80
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if aO == 6 {
		goto x
	}
	U = 3
	V = Fn9547(m, q, U)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	if V == 0 {
		J = q
		K = U
		goto c
	}
	c = V
y:
	r = l0 + 96
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if aR == 6 {
		goto z
	}
	W = 4
	X = Fn9547(m, r, W)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if X != 0 {
		d = X
		goto f
	}
	i = r
	j = 4
	k = W
	l = 9
d:
	Fn9530(m, l, j, 0, k, i)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = b + 32
	return g
o:
	h = n & 95
	goto p
q:
	f = 5
	goto r
s:
	Fn9529(m, f, f)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		i = e
		j = e
		k = e
		l = 1
		goto d
	}
a:
	return 0
c:
	i = J
	j = K
	k = 4
	l = 9
	goto d
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = aJ
	goto u
v:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	T = aM
	goto w
x:
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	c = aP
	goto y
f:
	if h != 66 {
		N = float64(0)
		goto e
	}
	s = l0 + 112
	Y = 5
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if aU == Y {
		goto A
	}
	L = Fn9556(m, s, 5)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	if base.F64_eq(L, L) != 0 {
		N = L
		goto e
	}
	i = s
	j = Y
	k = 20
	l = 9
	goto d
z:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	d = aS
	goto f
e:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z == 4 {
		goto B
	}
	ag = Z
C:
	if ag == 5 {
		goto D
	}
E:
	an = 0
	Fn8929(m, an, 2, 9269723, an)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	g = -1
	goto b
A:
	bn = *(*float64)(unsafe.Add(a, uint32(s)))
	N = bn
	goto e
g:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ao == 4 {
		goto F
	}
	av = ao
G:
	if av == 5 {
		goto H
	}
I:
	aC = 0
	Fn8929(m, aC, 2, 9269680, aC)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	g = -1
	goto b
B:
	aa = c + 16
	ab = 9028707
	if aa == ab {
		goto J
	}
	t = aa
	u = ab
	ac = 4
K:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[12]))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[12]))))
	if ad == ae {
		goto L
	}
	w = ad - ae
h:
	if w == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = aY
	goto C
J:
	w = 0
	goto h
M:
	w = 0
	goto h
L:
	v = 1
	af = ac - v
	if af != 0 {
		t = t + v
		u = u + v
		ac = af
		goto K
	}
	goto M
D:
	ah = c + 16
	ai = 9028598
	if ah == ai {
		goto N
	}
	x = ah
	y = ai
	aj = 5
O:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[12]))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[12]))))
	if ak == al {
		goto P
	}
	A = ak - al
i:
	if A == 0 {
		goto g
	}
	goto E
N:
	A = 0
	goto i
Q:
	A = 0
	goto i
P:
	z = 1
	am = aj - z
	if am != 0 {
		x = x + z
		y = y + z
		aj = am
		goto O
	}
	goto Q
j:
	a8 = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b+16, f, l2, a8)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn5486(m, b+16, Q, l1, l5)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	if l5 != 0 {
		goto R
	}
	aD = 0
S:
	Fn5486(m, b+16, T, l1, aD)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if l5 == 0 {
		goto k
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if bc == bd {
		goto k
	}
	aE = 0
	Fn8929(m, aE, 2, 9288194, aE)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, bf)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	g = -1
	goto b
F:
	ap = d + 16
	aq = 9028707
	if ap == aq {
		goto T
	}
	B = ap
	C = aq
	ar = 4
U:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[12]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[12]))))
	if as == at {
		goto V
	}
	E = as - at
l:
	if E == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = a4
	goto G
T:
	E = 0
	goto l
W:
	E = 0
	goto l
V:
	D = 1
	au = ar - D
	if au != 0 {
		B = B + D
		C = C + D
		ar = au
		goto U
	}
	goto W
H:
	aw = d + 16
	ax = 9028598
	if aw == ax {
		goto X
	}
	F = aw
	G = ax
	ay = 5
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[12]))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[12]))))
	if az == aA {
		goto Z
	}
	I = az - aA
m:
	if I == 0 {
		goto j
	}
	goto I
X:
	I = 0
	goto m
aa:
	I = 0
	goto m
Z:
	H = 1
	aB = ay - H
	if aB != 0 {
		F = F + H
		G = G + H
		ay = aB
		goto Y
	}
	goto aa
R:
	aD = b + 14
	goto S
k:
	Fn5484(m, b+16, c)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn5484(m, b+16, d)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if h == 66 {
		goto ab
	}
n:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = bl
	g = 0
	goto b
ab:
	Fn5480(m, b+16, N)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto n
	goto n
}
func Fn5404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, as, b, E, at, q, au, av, F, G, aw, H, r, ax, ay, I int32
	var J, az, K, L, N, O, l, P, aA, Q, R, e, h, f, aB, aC int32
	var g, S, T, aD, j, U, V, W, s, t, X, aE, Y, aF, Z, u int32
	var aa, v, aG, aH, aI, aJ, aK, ab, ac, ad, w, x, ae, aL, af, aM int32
	var ag, y, ah, z, aN, aO, c, d, ai, aj, ak, al, am, aP, n, k int32
	var o, an, aQ, aR, ao, aS, aT, aU, ap, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, aq, ar, A, B, C, D, a3, p int32
	i = 0
	as = m.G0
	b = as - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E&-2 != 2 {
		goto l
	}
	q = l0 + 48
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if au == 6 {
		goto m
	}
	F = 1
	G = Fn9547(m, q, F)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if G == 0 {
		aq = q
		ar = F
		goto f
	}
	H = G
n:
	r = l0 - -64
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ax == 6 {
		goto o
	}
	I = 2
	J = Fn9547(m, r, I)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if J == 0 {
		aq = r
		ar = I
		goto f
	}
	K = J
p:
	if E == 2 {
		goto c
	}
	L = l0 + 80
	N = 7
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if O != N {
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(L)))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if P != 0 {
		goto r
	}
c:
	n = base.B2i32(l4 != 0)
	k = -1
	o = i
g:
	if 0 <= k {
		goto s
	}
	an = 2
t:
	Fn5445(m, b+16, o&1|an, 9009897, 4)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	Fn5486(m, b+16, H, l1, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if n != 0 {
		goto u
	}
	ao = 0
v:
	Fn5486(m, b+16, K, l1, ao)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if n == 0 {
		goto h
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if aT == aU {
		goto h
	}
	ap = 0
	Fn8929(m, ap, 2, 9288232, ap)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, aW)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	p = -1
d:
	m.G0 = b + 32
	return p
e:
	Fn9530(m, D, C, 0, B, A)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	p = -1
	goto d
l:
	Fn9529(m, 2, 3)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		A = i
		B = 0
		C = i
		D = 1
		goto e
	}
a:
	return 0
f:
	A = aq
	B = 4
	C = ar
	D = 9
	goto e
m:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	H = av
	goto n
o:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	K = ay
	goto p
r:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Q = 0
	R = P
	e = aA
	h = -1
	f = i
w:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aB&4 != 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g = aC
	S = e + 24
y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T == 0 {
		c = h
		d = f
		goto b
	}
	if g == 0 {
		c = h
		d = f
		goto b
	}
	if T == 10 {
		goto z
	}
	j = e
A:
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U == 2 {
		goto B
	}
	ab = U
C:
	if ab != 7 {
		c = h
		d = f
		goto b
	}
	ac = g + 16
	ad = 8875896
	if ac == ad {
		goto D
	}
	w = ac
	x = ad
	ae = 7
E:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[12]))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[12]))))
	if af == ag {
		goto F
	}
	z = af - ag
i:
	if z != 0 {
		c = h
		d = f
		goto b
	}
	aN = Fn11668(m, j)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	c = h
	d = aN
b:
	ai = R - 1
	if ai != 0 {
		Q = g
		R = ai
		e = S
		h = c
		f = d
		goto w
	}
	aj = 0
	ak = base.B2i32(l4 != aj)
	if l4 == aj {
		n = ak
		k = c
		o = d
		goto g
	}
	al = -1
	if c == al {
		n = ak
		k = c
		o = d
		goto g
	}
	am = 0
	Fn8929(m, am, 2, 8854074, am)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	p = al
	goto d
q:
	if O == 1 {
		goto c
	}
	A = L
	B = N
	C = 3
	D = 9
	goto e
x:
	g = Q
	S = e + 16
	goto y
z:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	j = aD + 8
	goto A
B:
	V = g + 16
	W = 8994167
	if V == W {
		goto G
	}
	s = V
	t = W
	X = 2
H:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+uint32(_consts[12]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[12]))))
	if Y == Z {
		goto I
	}
	v = Y - Z
j:
	if v == 0 {
		goto J
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ab = aK
	goto C
G:
	v = 0
	goto j
K:
	v = 0
	goto j
I:
	u = 1
	aa = X - u
	if aa != 0 {
		s = s + u
		t = t + u
		X = aa
		goto H
	}
	goto K
J:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aG == 4 {
		goto L
	}
	aI = Fn11642(m, j, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	c = aI
	d = f
	goto b
L:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	c = aH
	d = f
	goto b
D:
	z = 0
	goto i
M:
	z = 0
	goto i
F:
	y = 1
	ah = ae - y
	if ah != 0 {
		w = w + y
		x = x + y
		ae = ah
		goto E
	}
	goto M
s:
	an = 4
	goto t
u:
	ao = b + 14
	goto v
h:
	if 0 <= k {
		goto N
	}
O:
	if o&1 != 0 {
		goto P
	}
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = a2
	p = 0
	goto d
N:
	Fn5446(m, b+16, 9132241, 2)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	Fn5481(m, b+16, k)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto O
P:
	Fn5446(m, b+16, 9118497, 7)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn5878(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, e, x, y, z, d, A, B, C, g, D, k, E, l, F int32
	var G, i, H, I, n, J, o, K, p, L, N, q, O, P, Q, R int32
	var S, T, U, V, W, r, X, Y, Z, h, c, aa, ab, ac, ad, s int32
	var ae, af, ag, ah, t, ai, f, aj, ak, u, al, j, am, v, an int32
	_ = R
	w = m.G0
	b = w - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	y = Fn9565(m, x, 9288441, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto d
	}
	d = e - 83312
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A)+120)))
	*(*uint16)(unsafe.Add(a, uint32(e-83304))) = uint16(base.B2i32(B != 1))
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = Fn5842(m, d, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if g < 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k != 0 {
		goto f
	}
	i = 0
	H = Fn5476(m, i, i, b+40, 9097785, 9357320, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	n = H
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	o = 43
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K != 0 {
		goto h
	}
	p = o
i:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(L)+120)))
	if N == 1 {
		goto j
	}
	q = p
k:
	O = Fn5914(m, d, g, J, n, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O < 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9443(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X)+120)))
	if Y != 1 {
		goto m
	}
	h = e - 17756
	c = Fn9464(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if r != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4235
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah == 0 {
		goto o
	}
	t = e - 17752
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = c
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if v&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = an + 1
b:
	m.G0 = b + 48
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	l = 0
	F = Fn5476(m, l, l, b+40, 9097785, 8580701, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = F
	goto g
h:
	p = 36
	goto i
j:
	q = o
	goto k
l:
	Q = *(*int32)(unsafe.Add(a, _consts[51]))
	R = Fn9987(m, Q, 8852137, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9443(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	if r == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
		goto b
	}
	Fn5934(m, l0, l1, d, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = 4220
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+172)))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad != 0 {
		s = e - 17752
		ae = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(ae)+12)) = c
		*(*int32)(unsafe.Add(a, uint32(s))) = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(e-17752))) = c
	goto c
p:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if u&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn6529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, p, K, L int32
	var N, n, d, O, j, P, Q, q, r, s, R, c, S, T, U, t int32
	var V, h, e, W, k, X, Y, Z, u, aa, ab, ac, ad, ae, af, ag int32
	var ah, i, f, ai, l, aj, ak, al, v, am, an, ao, ap, aq, w, ar int32
	var x, g, o int64
	_, _, _, _ = L, S, ac, ap
	y = m.G0
	b = y - 80
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 72
	A = Fn9565(m, z, 8509700, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E != 8 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != 32 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(p+41) <= 16 {
		goto f
	}
	n = p + 16
	d = Fn9490(m, n&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if uint64(g) < 4294967280 {
		goto g
	}
	Fn27549(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 80
	return
a:
	return
c:
	C = *(*int32)(unsafe.Add(a, _consts[52]))
	Fn6481(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9541(m, F, 3, 8750457, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9541(m, I, 4, 8748117, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	K = *(*int32)(unsafe.Add(a, _consts[53]))
	L = Fn9987(m, K, 8424513, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(uint64(o) <= uint64(base.I64_extend_i32_u(n)))&base.B2i32(18446744069414584345 < uint64(o-4294967271)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	w = base.I32_wrap_i64(o)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(w+j))) = uint8(ar)
	goto b
g:
	s = b + 56
	R = m.G0
	c = R - 336
	m.G0 = c
	S = Fn27515(m, c+16, 64, q, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn27454(m, c+80, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	t = 16
	V = m.G0
	h = V - t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + t
	e = 0
j:
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(W+e))) = uint8(k)
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(X+e+1))) = uint8(k)
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Y+e+2))) = uint8(k)
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Z+e+3))) = uint8(k)
	u = e + 4
	if 64 != u {
		e = u
		goto j
	}
	Fn27455(m, c+80, Q, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
	Fn27455(m, c+80, c+8, 8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn27516(m, j, P, g, q, 1, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	Fn27455(m, c+80, j, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	Fn27455(m, c+80, c+8, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn27456(m, c+80, j+base.I32_wrap_i64(g))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = m.G0
	i = ah - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c + 80
	f = 0
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+f))) = uint8(l)
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aj+f+1))) = uint8(l)
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+f+2))) = uint8(l)
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+f+3))) = uint8(l)
	v = f + 4
	if 256 != v {
		f = v
		goto k
	}
	m.G0 = c + 336
	if s != 0 {
		goto l
	}
m:
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(s))) = g + 16
	goto m
i:
	Fn9443(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[53]))
	ap = Fn9987(m, ao, 8424513, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, H, I, J, e, q, K, r, L, j, N, O, P, s, Q int32
	var R, S, t, u, T, k, U, v, V, l, W, b, n, w, X, Y int32
	var Z, aa, f, x, ab, y, ac, z, ad, A, d, ae, g, af, B, ag int32
	var ah, ai, o, aj, C, h, i, ak, D, al, am, an, ao, ap, aq, E int32
	var ar, F, p int32
	_, _ = O, Z
	G = m.G0
	c = G - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn7464(m, H, 13, c+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if J == 3 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if s != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, _consts[55]))
	if t != 0 {
		k = t
		goto d
	}
	u = Fn9271(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = u
	k = u
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = k
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 16
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	l = Fn9269(m, U+v, V+v, l1|8, 0, k)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto j
	}
	w = 0
k:
	if w == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)+84))
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = ad | 128
	if uint32(n) < 2 {
		goto e
	}
	A = b + 16
	d = n - 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A+d))))
	if ae != 47 {
		goto e
	}
	g = Fn9490(m, d&-8+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	B = g + 16
	if d != 0 {
		goto m
	}
n:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(d+B))) = uint8(ag)
	o = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+96))
	h = Fn28022(m, C)
	a = m.M
	i = Fn9490(m, h&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	D = i + 16
	if h != 0 {
		goto o
	}
p:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(h+D))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	am = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	an = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 265
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 92
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(ao)
	ap = 8748
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	E = Fn11258(m, aq+44, 8818967, 14)
	a = m.M
	if E != 0 {
		goto q
	}
	F = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = F
	p = 0
g:
	m.G0 = c + 32
	return p
a:
	return 0
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	r = K - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto b
	}
	if q&128 != 0 {
		goto s
	}
	Fn9443(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	O = Fn10008(m, N, j, 8550500, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	p = -1
	goto g
s:
	Fn28045(m, e)
	a = m.M
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, _consts[57]))
	R = Fn11511(m, s, 8435396, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
	goto d
j:
	w = n
	goto k
l:
	X = *(*int32)(unsafe.Add(a, _consts[52]))
	if X == 0 {
		goto t
	}
u:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if x&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	y = ab - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	if x&128 != 0 {
		goto v
	}
	Fn9443(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = z
	p = -1
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Y = *(*int32)(unsafe.Add(a, _consts[58]))
	Z = Fn10008(m, Y, 0, 9269990, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto u
v:
	Fn28045(m, f)
	a = m.M
	goto c
e:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ah&64 != 0 {
		o = b
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 1
	o = b
	goto f
m:
	base.MemoryCopy(m, B, A, d)
	goto n
o:
	base.MemoryCopy(m, D, C, h)
	goto p
q:
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ar
	goto r
}
func Fn7394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, bd, b, ab, ac, be, v, bf, ad, ae, bg, af, w, ag, bh, bi int32
	var H, I, J, K, bj, ah, ai, aj, bk, bl, x, bm, q, bn, bo, bp int32
	var L, ak, al, bq, br, y, bs, r, bt, bu, bv, z, am, c, an, ao int32
	var ap, aq, ar, as, j, at, g, A, au, av, B, aw, ax, bw, N, ay int32
	var az, aA, aB, k, O, h, C, aC, aD, D, l, bx, by, aE, aF, bz int32
	var bA, aG, bB, bC, aH, s, aI, P, f, n, o, aJ, E, aK, bD, aL int32
	var aM, bE, bF, t, Q, aN, u, F, aO, R, S, T, aP, bG, U, aQ int32
	var aR, aS, V, W, aT, d, e, aU, bH, aV, bI, aW, bJ, aX, bK, aY int32
	var bL, aZ, bM, a0, bN, a1, bO, X, a2, a3, a4, Y, Z, a5, a6, a7 int32
	var a8, i, a9, ba, aa, bP, bb, bQ, G, bR, bS, bc int32
	p = 0
	bd = m.G0
	b = bd - 66560
	m.G0 = b
	ab = 1024
	base.MemoryFill(m, b+ab, p, int32(65536))
	base.MemoryFill(m, b, p, ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac&-2 != 2 {
		goto n
	}
	v = l0 + 48
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if bf != 6 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af != 0 {
		w = af
		goto f
	}
	ah = 0
p:
	ai = l0 - -64
	aj = Fn11261(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if bl == 10 {
		goto q
	}
	q = ai
r:
	Fn11806(m, q)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	L = q
s:
	if ac == 2 {
		z = 0
		goto g
	}
	ak = l0 + 80
	al = Fn11261(m)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if br == 10 {
		goto t
	}
	r = ak
u:
	Fn11806(m, r)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(r))) = al
	z = r
g:
	am = Fn12080(m, ah+16, 15, b+1024)
	a = m.M
	if am < 0 {
		goto v
	}
	c = b + 1024 + am
	an = b + 1036
	ao = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	ap = 65535
	aq = ao & ap
	ar = 8
	as = (aq<<(uint(ar)%32) | int32(uint32(aq)>>(uint(ar)%32))) & ap
	if as != 0 {
		goto w
	}
	N = an
	ay = ao
x:
	az = int32(uint32(ay) >> 16)
	aA = 8
	aB = (az<<(uint(aA)%32) | int32(uint32(az)>>(uint(aA)%32))) & 65535
	if aB == 0 {
		goto d
	}
	if uint32(c) <= uint32(N) {
		goto d
	}
	k = N
	O = aB
y:
	if uint32(c) <= uint32(k) {
		goto h
	}
	h = k
z:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C == 0 {
		goto A
	}
	if 192 <= uint32(C) {
		goto B
	}
	if c-h <= C {
		goto h
	}
	aD = h + C + 1
	if uint32(aD) < uint32(c) {
		h = aD
		goto z
	}
h:
	D = -1
i:
	if D < 0 {
		goto C
	}
	l = k + D
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aE = 8
	aF = l + aE
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if (bx|by<<8)&65535 != 15 {
		goto D
	}
	aG = l + 10
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+1)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = b + 1024
	s = l + 12
	aI = -1
	if c == s {
		i = aI
		goto c
	}
	P = c - aH
	if P <= 0 {
		i = aI
		goto c
	}
	f = s
	n = b
	o = -1
	aJ = 0
E:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 64 <= uint32(E) {
		goto F
	}
	if E == 0 {
		goto G
	}
	if n != b {
		goto H
	}
	t = b
	Q = E
I:
	aN = -1
	u = Q & 255
	F = f + 1
	if c-F <= u {
		i = aN
		goto c
	}
	if b+254-t <= u {
		i = aN
		goto c
	}
	aO = Q & 255
	if aO == 0 {
		Y = F
		Z = t
		goto j
	}
	R = u & 7
	if R != 0 {
		goto J
	}
	V = F
	W = t
	aT = u
K:
	if uint32(aO) < 8 {
		Y = V
		Z = W
		goto j
	}
	d = V
	e = W
	aU = aT
L:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bH)
	aV = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+aV))))
	*(*uint8)(unsafe.Add(a, uint32(e+aV))) = uint8(bI)
	aW = 2
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+aW))))
	*(*uint8)(unsafe.Add(a, uint32(e+aW))) = uint8(bJ)
	aX = 3
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+aX))))
	*(*uint8)(unsafe.Add(a, uint32(e+aX))) = uint8(bK)
	aY = 4
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+aY))))
	*(*uint8)(unsafe.Add(a, uint32(e+aY))) = uint8(bL)
	aZ = 5
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+aZ))))
	*(*uint8)(unsafe.Add(a, uint32(e+aZ))) = uint8(bM)
	a0 = 6
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+a0))))
	*(*uint8)(unsafe.Add(a, uint32(e+a0))) = uint8(bN)
	a1 = 7
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+a1))))
	*(*uint8)(unsafe.Add(a, uint32(e+a1))) = uint8(bO)
	X = 8
	a2 = e + X
	a3 = d + X
	a4 = aU - X
	if a4 != 0 {
		d = a3
		e = a2
		aU = a4
		goto L
	}
	Y = a3
	Z = a2
j:
	a5 = Y
	a6 = Z
	a7 = o
M:
	a8 = aJ + 2
	if a8 < P {
		f = a5
		n = a6
		o = a7
		aJ = a8
		goto E
	}
	i = -1
c:
	aa = i
N:
	if aa < 0 {
		goto O
	}
	Fn9597(m, L, b)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	bb = s + aa
	if z == 0 {
		G = bb
		goto k
	}
	Fn9591(m, z, (bB|bC<<8)&65535)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	G = bb
k:
	if uint32(O) < 2 {
		goto d
	}
	if uint32(G) < uint32(c) {
		k = G
		O = O - 1
		goto y
	}
d:
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	if bS != 0 {
		goto P
	}
	bc = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bc
b:
	m.G0 = b + 66560
	return
e:
	Fn9530(m, K, I, 0, J, H)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto b
n:
	Fn9529(m, 2, 3)
	a = m.M
	be = m.ExcPending
	if be == 0 {
		H = p
		I = p
		J = p
		K = 1
		goto e
	}
a:
	return
f:
	ag = 16
	bh = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bi = Fn28022(m, w+ag)
	a = m.M
	if bh == bi {
		ah = w
		goto p
	}
	H = v
	I = 1
	J = ag
	K = 9
	goto e
o:
	ad = 1
	ae = Fn9547(m, v, ad)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if ae != 0 {
		w = ae
		goto f
	}
	H = v
	I = ad
	J = 16
	K = 9
	goto e
R:
	bo = Fn9646(m, x, aj)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == -1 {
		goto b
	}
	L = x + 8
	goto s
q:
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if bm != 0 {
		goto R
	}
	q = x + 8
	goto r
S:
	bu = Fn9646(m, y, al)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == -1 {
		goto b
	}
	z = y + 8
	goto g
t:
	y = *(*int32)(unsafe.Add(a, uint32(ak)))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if bs != 0 {
		goto S
	}
	r = y + 8
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	j = an
	at = as
T:
	if uint32(c) <= uint32(j) {
		goto l
	}
	g = j
U:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A == 0 {
		goto V
	}
	if 192 <= uint32(A) {
		goto W
	}
	if c-g <= A {
		goto l
	}
	av = g + A + 1
	if uint32(av) < uint32(c) {
		g = av
		goto U
	}
l:
	B = -1
m:
	if B < 0 {
		goto X
	}
	aw = j + B + 4
	ax = at - 1
	if ax != 0 {
		j = aw
		at = ax
		goto T
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	N = aw
	ay = bw
	goto x
V:
	B = g - j + 1
	goto m
W:
	if uint32(c) <= uint32(g+1) {
		goto Y
	}
	au = g - j + 2
Z:
	B = au
	goto m
Y:
	au = -1
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
A:
	D = h - k + 1
	goto i
B:
	if uint32(c) <= uint32(h+1) {
		goto aa
	}
	aC = h - k + 2
ab:
	D = aC
	goto i
aa:
	aC = -1
	goto ab
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
D:
	G = l + (bz | bA<<(uint(aE)%32)) + 10
	goto k
G:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a9)
	if o < a9 {
		goto ac
	}
	ba = o
ad:
	aa = ba
	goto N
F:
	aK = -1
	if f+1 == c {
		i = aK
		goto c
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	aL = bD | E&63<<8
	if P <= aL {
		i = aK
		goto c
	}
	if o < 0 {
		goto ae
	}
	aM = o
af:
	a5 = aH + aL
	a6 = n
	a7 = aM
	goto M
ae:
	aM = f - s + 2
	goto af
H:
	bE = 46
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(bE)
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = n + 1
	Q = bF
	goto I
J:
	S = F
	T = t
	aP = R
ag:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bG)
	U = 1
	aQ = T + U
	aR = S + U
	aS = aP - U
	if aS != 0 {
		S = aR
		T = aQ
		aP = aS
		goto ag
	}
	V = aR
	W = aQ
	aT = u - R
	goto K
ac:
	ba = f - s + 1
	goto ad
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
P:
	bc = 3
	goto Q
}
func Fn7789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, Q, b, i, R, s, S, T, k, U, V, W, X, t, u, v int32
	var w, x, Y, y, Z, l, aa, ab, ac, ad, z, A, B, ae, n, C int32
	var D, af, E, ag, ah, o, p, q, ai, aj, F, ak, al, G, H, I int32
	var J, c, d, e, f, am, g, K, r, an, ao, ap, aq, L, N, ar int32
	var j, O, as, at, au, av, aw, ax, ay, az, aA, P, aB int32
	h = 0
	Q = m.G0
	b = Q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-6) <= 4294967291 {
		goto m
	}
	s = l0 + 48
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if S == 9 {
		goto n
	}
o:
	t = 1
	u = *(*int32)(unsafe.Add(a, _consts[52]))
	if u != 0 {
		goto p
	}
	v = 9
q:
	if u != 0 {
		goto r
	}
	w = 14
s:
	c = s
	d = v
	e = w
	f = t
b:
	Fn9530(m, d, f, 0, e, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
e:
	Fn9213(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if r != 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, _consts[55]))
	if L != 0 {
		j = L
		goto f
	}
	N = Fn9271(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[55])) = N
	j = N
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O <= 0 {
		goto g
	}
	as = Fn9253(m, y, O, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if 0 <= as {
		goto g
	}
	Fn9214(m, j)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	Fn8929(m, 0, 2, 8701618, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	r = K
	goto e
c:
	if o == 0 {
		r = g
		goto e
	}
	K = g
	goto h
m:
	Fn9529(m, 2, 5)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		c = h
		d = 1
		e = h
		f = h
		goto b
	}
a:
	return
i:
	x = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 9 {
		goto u
	}
v:
	z = *(*int32)(unsafe.Add(a, _consts[52]))
	if z != 0 {
		goto w
	}
	A = 9
x:
	if z != 0 {
		goto y
	}
	B = 14
z:
	c = x
	d = A
	e = B
	f = 2
	goto b
n:
	T = *(*int32)(unsafe.Add(a, _consts[59]))
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if T == U {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, _consts[60]))
	W = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if V == W {
		goto i
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto o
p:
	v = t
	goto q
r:
	w = 0
	goto s
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if i == 2 {
		goto A
	}
	n = l0 + 80
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if C != 4 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	o = 0
k:
	p = 0
	if uint32(i) < 4 {
		g = p
		goto c
	}
	q = l0 + 96
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ai == 4 {
		goto C
	}
	F = 4
	ak = Fn9553(m, q, b+8, F)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto l
	}
	c = q
	d = 9
	e = 0
	f = F
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Z = *(*int32)(unsafe.Add(a, _consts[59]))
	l = *(*int32)(unsafe.Add(a, uint32(x)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Z == aa {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, _consts[60]))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ab == ac {
		goto j
	}
	Fn9537(m, 2, 8869335, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto v
w:
	A = 1
	goto x
y:
	B = 0
	goto z
A:
	K = 0
	goto h
D:
	E = 3
	ag = Fn9553(m, n, b+12, E)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		goto E
	}
	o = 0
	goto k
B:
	D = 1
	if C != D {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = 1
	goto k
E:
	c = n
	d = 9
	e = D
	f = E
	goto b
l:
	G = 5
	if i != G {
		g = p
		goto c
	}
	H = l0 + 112
	I = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if J == I {
		goto F
	}
	if J == 1 {
		g = p
		goto c
	}
	c = H
	d = I
	e = 15
	f = G
	goto b
C:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	goto l
F:
	g = H
	goto c
t:
	ao = *(*int32)(unsafe.Add(a, _consts[57]))
	ap = Fn11511(m, r, 8435396, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	j = ap
	goto f
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = Fn9258(m, y, ae, ax, b+4)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto G
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aA
	P = 4
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	Fn9214(m, j)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto d
G:
	P = 2
	goto H
}
func Fn7821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, T, b, k, U, r, V, W, l, X, Y, Z, aa, s, t, u int32
	var v, c, w, x, y, z, ab, d, n, A, B, ac, C, ad, ae, o int32
	var D, E, F, af, p, ag, ah, ai, aj, ak, G, H, I, e, f, g int32
	var h, al, am, j, an, ao, J, K, L, N, O, ap, aq, P, ar, as int32
	var at, q, au, av, Q, R, S, aw, ax, ay, az, aA, aB int32
	i = 0
	T = m.G0
	b = T - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-5) <= 4294967292 {
		goto m
	}
	r = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 9 {
		goto n
	}
o:
	s = 1
	t = *(*int32)(unsafe.Add(a, _consts[52]))
	if t != 0 {
		goto p
	}
	u = 9
q:
	if t != 0 {
		goto r
	}
	v = 14
s:
	e = u
	f = r
	g = s
	h = v
c:
	Fn9530(m, e, g, 0, h, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	az = Fn9283(m, c, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn9216(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	switch az + 1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	aw = Fn9282(m, c, R, S)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if 0 <= aw {
		goto d
	}
	Fn9216(m, c)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if K == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if L == 0 {
		goto h
	}
	N = 8703260
	O = 8879959
	ap = *(*int32)(unsafe.Add(a, uint32(L)+8))
	aq = Fn28022(m, N)
	a = m.M
	P = Fn11258(m, ap, N, aq)
	a = m.M
	if P == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	as = Fn28022(m, O)
	a = m.M
	at = Fn11258(m, ar, O, as)
	a = m.M
	q = at
w:
	if q != 0 {
		goto x
	}
h:
	Fn9216(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn9538(m, 3, 8645612, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
e:
	Fn9213(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	if o != 0 {
		J = j
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = ao
	S = j
	goto f
y:
	Fn9213(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if d != 0 {
		J = 0
		goto g
	}
	goto d
m:
	Fn9529(m, 2, 4)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		e = 1
		f = i
		g = i
		h = i
		goto c
	}
a:
	return
i:
	c = *(*int32)(unsafe.Add(a, uint32(l)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == 3 {
		d = 1
		goto j
	}
	x = 2
	if w != x {
		goto z
	}
	d = 0
j:
	if k == 2 {
		goto y
	}
	n = l0 + 80
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if A != 4 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	o = 0
k:
	D = 0
	if k != 4 {
		j = D
		goto e
	}
	E = l0 + 96
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if F != 9 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, _consts[59]))
	p = *(*int32)(unsafe.Add(a, uint32(E)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if af != ag {
		goto C
	}
D:
	aj = *(*int32)(unsafe.Add(a, uint32(p)+16))
	j = aj
	goto e
n:
	W = *(*int32)(unsafe.Add(a, _consts[59]))
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if W == X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[60]))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if Y == Z {
		goto i
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto o
p:
	u = s
	goto q
r:
	v = 0
	goto s
z:
	y = l0 - -64
	z = Fn9550(m, y, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if z != 2 {
		d = base.B2i32(z != 0)
		goto j
	}
	e = 9
	f = y
	g = 2
	h = x
	goto c
E:
	C = 3
	ad = Fn9553(m, n, b+12, C)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto F
	}
	o = 0
	goto k
A:
	B = 1
	if A != B {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	o = 1
	goto k
F:
	e = 9
	f = n
	g = C
	h = B
	goto c
l:
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	if G != 0 {
		goto G
	}
	H = 9
H:
	if G != 0 {
		goto I
	}
	I = 15
J:
	e = H
	f = E
	g = 4
	h = I
	goto c
B:
	if F != 1 {
		goto l
	}
	j = D
	goto e
K:
	Fn9537(m, 4, 8869335, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto l
C:
	ah = *(*int32)(unsafe.Add(a, _consts[60]))
	ai = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if ah != ai {
		goto K
	}
	goto D
G:
	H = 1
	goto H
I:
	I = 0
	goto J
x:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	R = Q
	S = J
	goto f
v:
	q = 0
	goto w
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7883(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, ae, f, k, z, af, l, ag, ah, A, B, ai, h, C, D, n int32
	var aj, ak, E, al, am, o, an, ao, F, G, ap, p, aq, b, i, d int32
	var ar, c, g, as, H, q, r, at, I, s, J, e, au, K, L, t int32
	var N, O, u, v, P, Q, w, j, R, x, S, T, av, aw, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ax int32
	y = 0
	ae = m.G0
	f = ae - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 76
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-4) <= 4294967292 {
		goto f
	}
	l = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag == 6 {
		goto g
	}
	A = 1
	B = Fn9547(m, l, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if B == 0 {
		V = l
		W = A
		goto d
	}
	h = B
h:
	C = 2
	D = 9352412
	if k == 1 {
		b = C
		i = D
		goto c
	}
	n = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 4 {
		goto i
	}
	E = 2
	al = Fn9553(m, n, f+12, E)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto e
	}
	X = 9
	Y = n
	Z = E
j:
	aa = X
	ab = Y
	ac = Z
	ad = 0
k:
	Fn9530(m, aa, ac, 0, ad, ab)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	m.G0 = f + 16
	return
f:
	z = 1
	Fn9529(m, z, 3)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		X = z
		Y = y
		Z = y
		goto j
	}
a:
	return
d:
	aa = 9
	ab = V
	ac = W
	ad = 4
	goto k
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	h = ah
	goto h
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d <= 0 {
		goto l
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(c) < uint32(d) {
		goto m
	}
	I = base.I32_div_u_s(c, d)
	s = d * I
	J = I + base.B2i32(c != s)
	e = Fn9504(m, J, b, c&-8+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	K = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J*b + c
	L = 16
	t = h + L
	N = e + L
	O = c - d
	if K <= O {
		goto n
	}
	j = N
	R = t
o:
	if c != s {
		goto p
	}
	T = j
q:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&64 != 0 {
		goto r
	}
	U = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	goto b
e:
	if k != 3 {
		b = C
		i = D
		goto c
	}
	o = l0 + 80
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if an == 6 {
		goto t
	}
	F = 3
	G = Fn9547(m, o, F)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if G == 0 {
		V = o
		W = F
		goto d
	}
	p = G
u:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = aq
	i = p + 16
	goto c
i:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ak
	goto e
t:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	p = ao
	goto u
l:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
m:
	g = Fn9504(m, c, 1, b&-8+24)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	H = c + b
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	q = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if r != 0 {
		goto v
	}
w:
	if b != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(q+H))) = uint8(at)
	goto b
v:
	base.MemoryCopy(m, q, h+16, r)
	goto w
x:
	base.MemoryCopy(m, q+r, i, b)
	goto y
n:
	u = N
	v = t
z:
	if d != 0 {
		goto A
	}
B:
	P = d + u
	if b != 0 {
		goto C
	}
D:
	Q = P + b
	w = d + v
	if uint32(w) < uint32(t+O+1) {
		u = Q
		v = w
		goto z
	}
	j = Q
	R = w
	goto o
A:
	base.MemoryCopy(m, u, v, d)
	goto B
C:
	base.MemoryCopy(m, P, i, b)
	goto D
p:
	x = c - s
	if x != 0 {
		goto E
	}
F:
	S = x + j
	if b != 0 {
		goto G
	}
H:
	T = S + b
	goto q
E:
	base.MemoryCopy(m, j, R, x)
	goto F
G:
	base.MemoryCopy(m, S, i, b)
	goto H
r:
	U = 6
	goto s
}
func Fn9205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, am, b, C, D, r, e, s, f, t, an, ao, u, E, F, G int32
	var l, n, ap, aq, ar, H, o, as, at, au, I, J, K, L, N, O int32
	var av, aw, ax, ay, v, az, aA, aB, aC, aD, P, Q, aE, p, R, w int32
	var S, aF, T, U, V, aG, W, g, x, X, y, z, q, aH, aI, Y int32
	var h, i, aJ, aK, aL, j, Z, aa, ab, ac, ad, A, B, ae, d, aM int32
	var aN, aO, af, ag, aP, ah, ai, aj, ak, al, aQ, aR, aS, c int32
	k = 0
	am = m.G0
	b = am - 4528
	m.G0 = b
	C = 9215624
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if D != 0 {
		goto h
	}
	G = C
i:
	l = G
	n = 0
d:
	ap = Fn27873(m, n)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ar = Fn27873(m, aq)
	a = m.M
	if ap-ar != 0 {
		goto j
	}
	H = 7
k:
	o = l1 + H
	if l3&1 == 0 {
		goto l
	}
	v = 0
	az = Fn8908(m, o, b+432, v, v, v)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		goto m
	}
	aC = Fn8912(m, b+432)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if aC != 0 {
		c = k
		goto a
	}
	P = Fn28022(m, o)
	a = m.M
	Q = b + 432
	aE = Fn28022(m, Q)
	a = m.M
	p = Fn28008(m, Q, 47, P)
	a = m.M
	if p != 0 {
		goto n
	}
	R = 0
o:
	if R != 0 {
		j = p
		goto c
	}
	if p != 0 {
		goto p
	}
	w = 0
q:
	S = w + (b + 432)
r:
	aF = Fn28022(m, S)
	a = m.M
	T = Fn28010(m, S, 47, aF+1)
	a = m.M
	if T == 0 {
		goto s
	}
	g = T
t:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(x)
	if uint32(g) <= uint32(b+432) {
		h = g
		i = x
		goto e
	}
	X = g - (b + 432)
	y = g
	z = x
u:
	q = y - 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aH != 47 {
		h = y
		i = z
		goto e
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aI)
	Y = z + 1
	if X != Y {
		y = q
		z = Y
		goto u
	}
	h = q
	i = X
e:
	aJ = Fn12073(m, b+432, b+288)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if aJ != 0 {
		goto r
	}
	aL = 47
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aL)
	if i == 0 {
		goto v
	}
	if i != 0 {
		goto w
	}
x:
	j = h + i
c:
	Z = Fn27813(m, b+432, l2)
	a = m.M
	if Z < 0 {
		goto y
	}
z:
	ab = b + 432
	ac = ab + aE
	if j != 0 {
		goto A
	}
	ad = ab
B:
	A = ad
	B = int32(uint32(Z) >> 31)
f:
	ae = A + 1
	if ac != ae {
		goto C
	}
D:
	ag = 1
	if B&ag == 0 {
		c = ag
		goto a
	}
	if l3&8 == 0 {
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, _consts[26]))
	al = aP
F:
	aQ = Fn8977(m, al, b+32, 256)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	Fn9220(m, l0, l4, l3, 2, 1, 26, 8580673, b+16)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	c = 0
a:
	m.G0 = b + 4528
	return c
h:
	r = l1 + 1
	e = C
	s = 6
	f = D
G:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t == 0 {
		l = e
		n = f
		goto d
	}
	if s == 0 {
		l = e
		n = f
		goto d
	}
	if f != t {
		goto H
	}
I:
	u = 1
	E = e + u
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F != 0 {
		r = r + u
		e = E
		s = s - u
		f = F
		goto G
	}
	G = E
	goto i
H:
	an = Fn27873(m, f)
	a = m.M
	ao = Fn27873(m, t)
	a = m.M
	if an != ao {
		l = e
		n = f
		goto d
	}
	goto I
j:
	H = k
	goto k
l:
	as = Fn8912(m, o)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as != 0 {
		c = k
		goto a
	}
	au = Fn27813(m, o, l2)
	a = m.M
	if 0 <= au {
		c = 1
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	if K == I {
		goto J
	}
	N = K
K:
	if uint32(J) <= 76 {
		goto L
	}
	O = 0
M:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[62]))))
	aw = *(*int32)(unsafe.Add(a, uint32(N)+20))
	ax = Fn27883(m, av+24459168, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	Fn9220(m, l0, l4, l3, 2, 1, 26, 8580673, b)
	a = m.M
	ay = m.ExcPending
	if ay == 0 {
		c = I
		goto a
	}
b:
	return 0
J:
	L = 25711880
	*(*int32)(unsafe.Add(a, _consts[61])) = L
	N = L
	goto K
L:
	O = J
	goto M
m:
	Fn9220(m, l0, l4, l3, 2, 1, 19, 8739206, 0)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	c = k
	goto a
n:
	R = base.B2i32(P == 1)
	goto o
p:
	w = p - b - 431
	goto q
s:
	U = 0
	if w == 1 {
		j = U
		goto c
	}
	V = b + 432
	aG = Fn28022(m, V)
	a = m.M
	W = Fn28010(m, V, 47, aG+1)
	a = m.M
	if W == 0 {
		j = U
		goto c
	}
	g = W
	goto t
v:
	j = h
	goto c
w:
	base.MemoryFill(m, h+1, int32(47), i)
	goto x
g:
	if l3&8 != 0 {
		al = ak
		goto F
	}
	c = 0
	goto a
y:
	aa = *(*int32)(unsafe.Add(a, _consts[26]))
	if aa != 20 {
		ak = aa
		goto g
	}
	goto z
A:
	ad = j
	goto B
N:
	ak = aj
	goto g
O:
	ah = Fn27813(m, b+432, l2)
	a = m.M
	ai = int32(uint32(ah) >> 31)
	if 0 <= ah {
		A = d
		B = ai
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	if aj == 20 {
		A = d
		B = ai
		goto f
	}
	goto N
C:
	d = ae
P:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aM == 0 {
		goto Q
	}
R:
	af = d + 1
	if af != ac {
		d = af
		goto P
	}
	goto D
Q:
	aN = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aN)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	if aO != 0 {
		goto O
	}
	goto R
E:
	c = 0
	goto a
}
func Fn10382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, G, c, H, u, v, I, J, f, h, i, w, x, K, L, b int32
	var y, z, N, A, l, O, P, Q, R, n, S, T, U, o, d, V int32
	var W, j, X, Y, Z, aa, p, B, ab, ac, e, q, ad, ae, af, ag int32
	var ah, ai, g, aj, r, ak, al, s, C, am, an, ao, ap, D, aq, ar int32
	var as, t, at, E, au, F, av, aw, ax int32
	_ = ah
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = l0 + u
	I = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if I == k {
		goto i
	}
	f = v
j:
	h = l0 + H
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if w&6 != 0 {
		goto k
	}
	switch w - 1 {
	case 0:
		goto l
	default:
		b = k
	case 7:
		goto m
	}
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if y != 8 {
		goto n
	}
	A = h
o:
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O != 6 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	o = P
	d = 0
q:
	V = *(*int32)(unsafe.Add(a, uint32(l)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+36))
	j = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, o, 2, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j != 0 {
		goto r
	}
	Fn10374(m, l, o, c, b, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	if d == 0 {
		goto b
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ao&64 != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	D = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto b
	}
	Fn9443(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if ar&6 == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if at == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	F = au - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ax + 56
i:
	Fn10105(m, u, l0)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		f = 25638056
		goto j
	}
a:
	return 0
k:
	b = l0 + i
	goto d
m:
	x = l0 + i
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if K != 0 {
		b = x
		goto d
	}
	Fn10105(m, i, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 25638056
	goto d
l:
	b = i
	goto d
p:
	n = Fn11650(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if n != 0 {
		o = n
		d = n
		goto q
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
f:
	Fn10322(m, h, f, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
s:
	Fn10099(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
n:
	switch y {
	case 0:
		goto s
	default:
		goto f
	case 10:
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if N != 8 {
		goto f
	}
	A = z + 8
	goto o
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch Y - 10 {
	case 0:
		goto t
	default:
		e = j
	case 5:
		goto u
	}
v:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if ad&33554431 == 0 {
		goto g
	}
	Fn10373(m, q, e, b, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	g = e
h:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = l0 + al
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if C&65280 == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
	goto c
t:
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	B = p + 8
	ab = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ab == 0 {
		e = B
		goto v
	}
	Fn10354(m, p, b, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = B
	goto h
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 1
	goto c
g:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[63])))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	g = e
	goto h
}
func Fn10552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aa, f, ab, ac, s, ad, b, i, ae, d, af, ag, A, ah, ai int32
	var t, u, aj, B, v, C, q, r, ak, D, al, am, E, w, F, x int32
	var y, z, an, ao, G, ap, aq, H, ar, I, as, at, au, c, j, av int32
	var aw, ax, ay, J, az, aA, K, aB, aC, L, N, aD, aE, aF, aG, O int32
	var aH, k, aI, aJ, aK, P, Q, R, aL, aM, S, aN, T, U, aO, aP int32
	var g, l, aQ, aR, aS, V, aT, aU, W, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, X, a3, a4, Y, a5, a6, a7, a8, a9, e, ba, bb, Z, bc, n int32
	var o, p int64
	_, _, _, _ = ag, ah, aV, aZ
	h = 0
	aa = m.G0
	f = aa - 48
	m.G0 = f
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab == 6 {
		goto j
	}
	s = Fn11650(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if s == 0 {
		n = h
		goto d
	}
	b = s
	i = s
k:
	switch base.I32_ctz(l1) - 1 {
	case 0, 2:
		goto l
	case 1, 3:
		goto m
	default:
	}
	Y = Fn11885(m, 8867163)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[64]))
	a7 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, b, Y, 2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn9443(m, Y)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	e = a7
b:
	if i == 0 {
		n = e
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ba&64 != 0 {
		n = e
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = bb - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		n = e
		goto d
	}
	Fn9443(m, i)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	n = e
d:
	m.G0 = f + 48
	return n
j:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = ac
	i = h
	goto k
a:
	return 0
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = b + 16
	aN = Fn28022(m, S)
	a = m.M
	if aM != aN {
		goto n
	}
	aP = m.G0
	g = aP - 48
	m.G0 = g
	l = g + 8
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l))) = p
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aQ&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = b
	aS = *(*int32)(unsafe.Add(a, _consts[65]))
	V = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g+8, l1)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	if V == 0 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aU == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if W != 0 {
		goto q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aX&64 == 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = b
	aZ = Fn11305(m, 25638268, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if a1&64 != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	X = a2 - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
c:
	Fn11770(m, g+8)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.G0 = g + 48
	e = V
	goto b
m:
	ae = *(*int32)(unsafe.Add(a, _consts[66]))
	d = m.T0[ae].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if d != 0 {
		goto t
	}
	ap = *(*int32)(unsafe.Add(a, _consts[52]))
	if ap != 0 {
		e = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = b + 16
	ar = Fn28022(m, H)
	a = m.M
	if aq != ar {
		goto u
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if at&64 != 0 {
		c = b
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 1
	c = b
g:
	j = f + 8
	o = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(j))) = o
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	ax = Fn11765(m, f+8)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		goto x
	}
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	if aG != 0 {
		k = h
		goto e
	}
	if l1 == 4 {
		goto y
	}
	O = 2
z:
	Fn11865(m, O, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	k = h
e:
	Fn11770(m, f+8)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aJ&64 != 0 {
		e = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aK - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		e = k
		goto b
	}
	Q = c
	R = k
A:
	Fn9443(m, Q)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	e = R
	goto b
t:
	ag = 25638268
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A == 0 {
		goto B
	}
	t = A
C:
	u = *(*int32)(unsafe.Add(a, _consts[67]))
	aj = *(*int32)(unsafe.Add(a, _consts[68]))
	B = *(*int32)(unsafe.Add(a, uint32(u+(aj|t)<<2)))
	if B == -1 {
		goto D
	}
	v = B + u
	C = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if C == d {
		x = v
		goto h
	}
	q = v
	r = C
E:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ak != t {
		goto f
	}
	if r == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if D != al {
		goto f
	}
	am = Fn28009(m, r+16, d+16, D)
	a = m.M
	if am == 0 {
		x = q
		goto h
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if E == -1 {
		goto F
	}
	w = E + u
	F = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if F != d {
		q = w
		r = F
		goto E
	}
	x = w
h:
	y = x
i:
	if y == 0 {
		c = d
		goto g
	}
	z = -1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if an&64 != 0 {
		e = z
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G == 0 {
		Q = d
		R = z
		goto A
	}
	e = z
	goto b
B:
	ah = Fn11774(m, d)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = ai
	goto C
D:
	y = 0
	goto i
F:
	y = 0
	goto i
u:
	if l1 == 4 {
		goto G
	}
	I = 2
H:
	Fn11865(m, I, H)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	e = h
	goto b
G:
	I = 1
	goto H
v:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	goto w
x:
	J = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if J != 0 {
		goto I
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if az&64 == 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	K = c
L:
	aB = Fn11305(m, 25638268, K)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto M
	}
	L = 8
	if l1 == 4 {
		goto N
	}
	N = L
O:
	aD = *(*int32)(unsafe.Add(a, _consts[65]))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f+L, N)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	k = aE
	goto e
I:
	K = J
	goto L
J:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
	goto K
M:
	k = -1
	goto e
N:
	N = 2
	goto O
y:
	O = 1
	goto z
n:
	T = 2
	if l1 == T {
		goto P
	}
	U = T
Q:
	Fn11865(m, U, S)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	e = 0
	goto b
P:
	U = 1
	goto Q
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 1
	goto p
q:
	aV = Fn11305(m, 25638268, W)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto c
r:
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 1
	goto s
}
func Fn10790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, Y, Z, aa, b, ab, ac, e, ad, w, ae, x, af, ag, ah, ai int32
	var y, aj, ak, o, al, z, am, A, an, ao, ap, B, C, aq, ar, as int32
	var at, c, au, av, aw, ax, p, ay, D, az, E, aA, aB, aC, aD, q int32
	var aE, aF, F, aG, aH, r, aI, G, aJ, H, aK, aL, aM, aN, I, J int32
	var j, aO, K, aP, s, t, L, N, O, k, P, l, Q, aQ, aR, aS int32
	var aT, R, S, aU, aV, g, f, n, aW, T, aX, aY, U, V, W, u int32
	var aZ, v, a0, a1, d, X, a2, h, a3 int32
	i = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < i {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn10051(m, 0, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ac
	if b == 0 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ai != 6 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if C != 0 {
		goto m
	}
	as = Fn11584(m, b, B, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = as
n:
	if c == 0 {
		goto o
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD != 2 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q&1 != 0 {
		goto p
	}
	F = q
q:
	if F != 0 {
		goto e
	}
	Fn10117(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + aH
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aI == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	H = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
f:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aM&16 == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = 1
	if uint32(R) < uint32(aT&15-R) {
		g = b
		f = i
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aU != 8 {
		g = S
		f = i
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(S)+16))
	g = aV
	f = i
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = n + aW + 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aX != 1 {
		goto s
	}
	W = T
t:
	u = W << 4
	aZ = *(*int32)(unsafe.Add(a, _consts[69]))
	v = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(aZ-v) < uint32(u) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = v + u
	d = v
	X = f
v:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a2
	h = l1 + 28
c:
	a3 = m.G0
	m.G0 = a3 + 32
	return h
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
k:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ad == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	x = ae - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ah
	goto c
l:
	y = 0
	Fn11878(m, y, 8758102, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = l0 + ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(o)+9)))
	if al == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	A = am - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn11804(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = ap
	goto c
m:
	aq = m.T0[C].(func(*base.Module, int32, int32) int32)(m, b, B)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = aq
	goto n
o:
	au = *(*int32)(unsafe.Add(a, _consts[52]))
	if au == 0 {
		goto w
	}
x:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if ay == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	E = az - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
i:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aC
	goto c
w:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn10091(m, b, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto x
p:
	aE = *(*int32)(unsafe.Add(a, _consts[71]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+q)))
	F = aF
	goto q
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aN != 8 {
		goto y
	}
	I = 776
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if b == j {
		goto z
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aO&1 != 0 {
		goto A
	}
	O = j
B:
	k = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = base.B2i32(k == b)
	if k == b {
		l = P
		goto d
	}
	if k != 0 {
		O = k
		goto B
	}
	l = P
d:
	Q = l
C:
	if Q != 0 {
		aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = aQ
		f = I
		goto b
	}
y:
	Fn10092(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = aS
	goto c
z:
	g = J
	f = I
	goto b
A:
	K = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if K == 0 {
		goto D
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+288))
	s = aP
	t = K - 1
E:
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	N = base.B2i32(L == b)
	if L == b {
		l = N
		goto d
	}
	if t != 0 {
		s = s + 4
		t = t - 1
		goto E
	}
	l = N
	goto d
D:
	Q = 0
	goto C
s:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(U) < uint32(n) {
		goto F
	}
	V = n
G:
	W = aY + T - V
	goto t
F:
	V = U
	goto G
u:
	a0 = Fn10060(m, u)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	d = a0
	X = f | 262144
	goto v
}
func Fn10911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, b, n, h, i, e, o, H, I, J, K, p, L, N, q int32
	var O, P, Q, r, R, s, S, T, t, u, v, U, V, W, X, w int32
	var Y, Z, x, aa, ab, ac, y, ad, ae, z, af, ag, ah, A, B, ai int32
	var g, C, D, aj, ak, al, j, am, an, f, ao, E, ap, aq, ar, as int32
	var at, c, F, au, av, aw, ax, k, ay, az, aA, aB, aC, l int32
	_, _, _ = J, Y, ab
	if l2 != -1 {
		goto g
	}
h:
	au = *(*int32)(unsafe.Add(a, _consts[72]))
	if au == -1 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, _consts[73]))
	if l0 != av {
		goto c
	}
	Fn11613(m, l0, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
c:
	Fn10121(m, l0, l3, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if ay&1 != 0 {
		goto i
	}
	if k != 0 {
		goto j
	}
k:
	aB = Fn10491(m, l0, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	l = aB
d:
	return l
g:
	G = *(*int32)(unsafe.Add(a, _consts[52]))
	d = l2<<4 | 8
	b = G
	n = l2 + 1
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+100))
	e = i + d
	o = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if uint32(o) <= uint32(l3) {
		goto e
	}
	if b == 0 {
		goto e
	}
	Fn10121(m, l0, l3, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+i-4)))
	J = 25493620
	K = *(*int32)(unsafe.Add(a, _consts[74]))
	p = K - 1
	*(*int32)(unsafe.Add(a, _consts[74])) = p
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(L)+68))
	if p == 0 {
		goto m
	}
n:
	q = I*28 + N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if O != 1 {
		l = q
		goto d
	}
	P = Fn10127(m, l0, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return P
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(l3) < uint32(r) {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(A) < uint32(l3) {
		c = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(B+A*28)+4))
	g = l0 + ai
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if C == -1 {
		goto f
	}
	D = B + C*28
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+26)))
	if aj&6 == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)+8))
	Fn11805(m, l0+ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		c = b
		goto b
	}
	if b != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = j
	c = j
b:
	F = n - 1
	if F != 0 {
		d = d - 16
		b = c
		n = F
		goto l
	}
	goto h
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, _consts[74])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
o:
	if b != 0 {
		goto q
	}
	t = e
	u = h
	v = r
r:
	U = *(*int32)(unsafe.Add(a, uint32(u)+68))
	V = *(*int32)(unsafe.Add(a, uint32(e+4)))
	W = *(*int32)(unsafe.Add(a, uint32(U+V*28)+4))
	Fn10121(m, l0, l3, v)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = l0 + W
	Y = 25638736
	Z = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	x = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = -1
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = 25493620
	ac = *(*int32)(unsafe.Add(a, _consts[74]))
	y = ac - 1
	*(*int32)(unsafe.Add(a, _consts[74])) = y
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	if y == x {
		goto s
	}
t:
	z = aa*28 + ae
	af = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	if af != 1 {
		l = z
		goto d
	}
	ag = Fn10127(m, l0, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	return ag
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if R == 25640040 {
		c = b
		goto b
	}
	s = d + i
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = s
	u = T
	v = S
	goto r
s:
	*(*int32)(unsafe.Add(a, _consts[74])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto t
p:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(am == 25640040) == 0 {
		goto u
	}
v:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	E = ao - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E == 0 {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aq&-1008 != 0 {
		c = b
		goto b
	}
	Fn11215(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = b
	goto b
x:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9979(m, b, as)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = b
	goto b
u:
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(an == 25640372) == 0 {
		goto x
	}
	goto v
w:
	Fn11600(m, f)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = b
	goto b
i:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[76])) = az
	Fn11228(m, k, 1)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	goto k
}
func Fn11487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, t, g, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, e, c, H, h, I, J, i, K, j, L, N, k, O int32
	var P, Q, d, R, S, T, U, V, l, W, X, Y, f, n, Z, aa int32
	var ab, o int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, p, al, am, an, ao, ap int64
	_, _, _, _, _, _, _ = u, v, w, y, z, B, O
	q = m.G0
	b = q - 160
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if s&64 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	g = 262
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	ac = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	u = 25642756
	af = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	ag = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ag
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	*(*int64)(unsafe.Add(a, _consts[83])) = 0
	*(*int32)(unsafe.Add(a, _consts[80])) = 4
	ah = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	v = 25642792
	ai = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int32)(unsafe.Add(a, _consts[86])) = 0
	*(*int64)(unsafe.Add(a, _consts[87])) = 0
	*(*int32)(unsafe.Add(a, _consts[85])) = 8
	w = 25642788
	x = *(*int32)(unsafe.Add(a, _consts[88]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	y = 25642780
	aj = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aj
	z = 25642772
	ak = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ak
	A = 0
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(A)
	p = 0
	*(*int64)(unsafe.Add(a, _consts[89])) = p
	*(*int64)(unsafe.Add(a, _consts[90])) = p
	B = 25637636
	al = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	C = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	am = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	F = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = base.I64_rotl(al, int64(32))
	G = *(*int32)(unsafe.Add(a, _consts[100]))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	e = Fn28022(m, l1)
	a = m.M
	c = Fn9490(m, e&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if e != 0 {
		goto f
	}
g:
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(I)
	Fn11486(m, b+8, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&64 != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	j = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto h
	}
	Fn9443(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	if uint32(l2) <= 2 {
		goto i
	}
j:
	k = 0
	*(*int32)(unsafe.Add(a, _consts[99])) = k
	O = 25637661
	P = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(Q)
	d = Fn9482(m, 32768)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, _consts[100])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 16
	S = Fn11471(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto k
	}
	l = k
l:
	W = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn9690(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[100]))
	f = Y
m:
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn9443(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if n != 0 {
		f = n
		goto m
	}
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(P)
	Fn11476(m, b+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn11805(m, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = l
n:
	m.G0 = b + 160
	return o
c:
	o = 0
	goto n
d:
	g = 6
	goto e
a:
	return 0
f:
	base.MemoryCopy(m, h, l1, e)
	goto g
h:
	Fn28045(m, c)
	a = m.M
	goto b
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+uint32(_consts[102]))))
	*(*int32)(unsafe.Add(a, _consts[93])) = N
	goto j
k:
	U = Fn11485(m, 4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = U
	goto l
}
func Fn11650(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, I, b, d, t, J, K, L, N, O, P, g, Q, u, v, k int32
	var o, w, x, R, p, S, T, l, y, q, z, A, U, r, h, f int32
	var V, B, W, C, D, E, X, Y, i, e, Z, F, aa, ab, ac, G int32
	var ad, ae, af, ag, H, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var j, as, at, c int32
	var s float64
	_ = X
	n = 0
	I = m.G0
	b = I - 1120
	m.G0 = b
	d = l0
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t != 10 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	d = ar + 8
	goto c
a:
	m.G0 = b + 1120
	return c
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if as&64 != 0 {
		c = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = at + 1
	c = j
	goto a
d:
	switch t - 3 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto e
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	J = *(*int32)(unsafe.Add(a, _consts[105]))
	c = J
	goto a
j:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+72))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, H, b+32, 6)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	if aj == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, _consts[52]))
	if am != 0 {
		c = n
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn11878(m, 0, 8756435, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = n
	goto a
i:
	Fn11872(m, 2, 8668768, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[52]))
	if ae != 0 {
		c = n
		goto a
	}
	af = *(*int32)(unsafe.Add(a, _consts[106]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+208))
	c = ag
	goto a
h:
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	C = 1
	D = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(D) <= uint32(C) {
		goto m
	}
	E = D
n:
	X = Fn11802(m, s, E, 46, 69, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	i = Fn28022(m, b+32)
	a = m.M
	e = Fn9490(m, i&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	F = e + 16
	if i != 0 {
		goto o
	}
p:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(i+F))) = uint8(aa)
	if base.F64_ne(s, s) != 0 {
		goto q
	}
	G = 534
r:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	c = e
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(g) <= 9 {
		goto s
	}
	u = b + 43
	if g < 0 {
		goto t
	}
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(T)
	l = g
	y = u
u:
	q = y - 1
	z = 10
	A = base.I32_div_u_s(l, z)
	U = l - A*z | 48
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(U)
	if 9 < uint32(l) {
		l = A
		y = q
		goto u
	}
	r = q
v:
	h = u - r
	f = Fn9490(m, h&-8+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	B = f + 16
	if h != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 534
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(W)
	c = f
	goto a
k:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = Fn11854(m, 0, 8954472, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = O
	goto a
f:
	K = *(*int32)(unsafe.Add(a, _consts[103]))
	c = K
	goto a
b:
	return 0
s:
	Q = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[104])))
	c = Q
	goto a
t:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(v)
	k = v - g
	o = b + 42
y:
	w = 10
	x = base.I32_div_u_s(k, w)
	R = k - x*w | 48
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	p = o - 1
	if 9 < uint32(k) {
		k = x
		o = p
		goto y
	}
	S = 45
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(S)
	r = p
	goto v
w:
	base.MemoryCopy(m, B, r, h)
	goto x
m:
	E = C
	goto n
o:
	base.MemoryCopy(m, F, b+32, i)
	goto p
q:
	Fn11645(m, 6)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = ac | 512
	goto r
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	c = al
	goto a
}
func Fn11655(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, d, s, I, J, K, L, N, O, g, P, t, u, k, n int32
	var v, w, Q, o, R, S, l, x, p, y, z, T, q, h, f, U int32
	var A, V, B, C, D, W, X, i, e, Y, E, Z, aa, ab, F, ac int32
	var ad, ae, G, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, j int32
	var ar, as, c int32
	var r float64
	_ = W
	H = m.G0
	b = H - 1120
	m.G0 = b
	d = l0
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s != 10 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	d = aq + 8
	goto d
a:
	m.G0 = b + 1120
	return c
f:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if ar&64 != 0 {
		c = j
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = as + 1
	c = j
	goto a
e:
	switch s - 3 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto f
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	c = I
	goto a
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+72))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, G, b+32, 6)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, _consts[52]))
	if ak == 0 {
		goto n
	}
c:
	ap = *(*int32)(unsafe.Add(a, _consts[105]))
	c = ap
	goto a
j:
	Fn11872(m, 2, 8668768, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[106]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+208))
	c = ae
	goto a
i:
	r = *(*float64)(unsafe.Add(a, uint32(d)))
	B = 1
	C = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(C) <= uint32(B) {
		goto o
	}
	D = C
p:
	W = Fn11802(m, r, D, 46, 69, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	i = Fn28022(m, b+32)
	a = m.M
	e = Fn9490(m, i&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	E = e + 16
	if i != 0 {
		goto q
	}
r:
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(Z)
	if base.F64_ne(r, r) != 0 {
		goto s
	}
	F = 534
t:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	c = e
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(g) <= 9 {
		goto u
	}
	t = b + 43
	if g < 0 {
		goto v
	}
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(S)
	l = g
	x = t
w:
	p = x - 1
	y = 10
	z = base.I32_div_u_s(l, y)
	T = l - z*y | 48
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(T)
	if 9 < uint32(l) {
		l = z
		x = p
		goto w
	}
	q = p
x:
	h = t - q
	f = Fn9490(m, h&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	A = f + 16
	if h != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 534
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h+A))) = uint8(V)
	c = f
	goto a
l:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = Fn11854(m, 0, 8954472, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	c = N
	goto a
g:
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	c = J
	goto a
b:
	return 0
u:
	P = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[104])))
	c = P
	goto a
v:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+43)) = uint8(u)
	k = u - g
	n = b + 42
A:
	v = 10
	w = base.I32_div_u_s(k, v)
	Q = k - w*v | 48
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(Q)
	o = n - 1
	if 9 < uint32(k) {
		k = w
		n = o
		goto A
	}
	R = 45
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(R)
	q = o
	goto x
y:
	base.MemoryCopy(m, A, q, h)
	goto z
o:
	D = B
	goto p
q:
	base.MemoryCopy(m, E, b+32, i)
	goto r
s:
	Fn11645(m, 6)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = ab | 512
	goto t
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b+32)))
	c = aj
	goto a
n:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	Fn11878(m, 0, 8756435, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var b, d, U, x, j, y, k, V, z, W, A, B, C, D, E, X int32
	var Y, c, Z, aa, e, ab, ac, ad, l, n, f, F, ae, o, g, af int32
	var ag, ah, ai, aj, G, H, p, ak, I, J, al, K, am, L, N, q int32
	var r, s, an, t, u, v, h, O, P, ao, Q, ap, i, w, aq, ar int32
	var R, S, T, as, at, au int32
	b = 0
	if l3 == 2 {
		goto k
	}
	if l0 == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < ac {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+396))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if ad != 3 {
		f = 0
		goto c
	}
	n = 1
	if uint32(l-n) < 2 {
		f = n
		goto c
	}
	if uint32(l-115) < 2 {
		f = n
		goto c
	}
	f = base.B2i32(uint32(l-1500) < 100)
c:
	if f != 0 {
		goto a
	}
	if l4 == 1 {
		goto m
	}
	if l4 != 3 {
		g = 0
		goto d
	}
	o = 1
	if uint32(l3-o) < 2 {
		g = o
		goto d
	}
	if uint32(l3-115) < 2 {
		g = o
		goto d
	}
	g = base.B2i32(uint32(l3-1500) < 100)
d:
	if g != 0 {
		goto e
	}
	if l3 == 89 {
		goto e
	}
	if l3 == 114 {
		goto e
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+476)))
	if 100 <= uint32(af) {
		goto n
	}
o:
	if l4 != 3 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	if ah != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l3
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+476)))
	aj = ai + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+476)) = uint16(aj)
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if G&32 != 0 {
		t = b
		u = b
		v = 0
		goto h
	}
	if l4 == 1 {
		goto q
	}
r:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if H != 0 {
		q = H
		r = b
		s = 500
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)+108))
	if ak == -554844497 {
		goto s
	}
t:
	switch l2 - 4 {
	case 0, 19:
		goto u
	default:
	}
	if l4 == 1 {
		goto v
	}
	K = 88
w:
	am = *(*int32)(unsafe.Add(a, uint32(p+K)))
	L = 0
	N = am
x:
	q = L
	r = N
	s = 4
i:
	an = *(*int32)(unsafe.Add(a, uint32(s+l0)))
	t = q
	u = r
	v = an
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto y
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if O != 0 {
		i = h
		w = O
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if P < 2 {
		i = h
		w = 0
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Q = *(*int32)(unsafe.Add(a, uint32(ao+P<<2-8)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = Q
	w = ap
j:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+28))
	R = w
	S = aq
	T = ar
z:
	as = Fn12272(m, t, u, v, l0, l1, l2, l3, l4, R, T, l5, l6, l7, l8, S, l9, l10)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if 0 <= as {
		goto a
	}
	Fn12391(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
a:
	return
k:
	if l0 == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = -1
	x = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = x
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+496))
	if y != 0 {
		goto B
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if V == -554844497 {
		goto C
	}
D:
	W = *(*int32)(unsafe.Add(a, uint32(k)+88))
	A = 0
	B = W
E:
	C = A
	D = B
	E = 4
F:
	X = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	Fn12269(m, C, D, X, 1, l0+384)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	return
A:
	d = 0
	Fn12269(m, d, d, d, 1, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
b:
	return
B:
	C = y
	D = j
	E = 500
	goto F
C:
	z = *(*int32)(unsafe.Add(a, uint32(k)+124))
	if z != 0 {
		A = z
		B = j
		goto E
	}
	goto D
l:
	c = 0
	Z = Fn12272(m, c, c, c, c, l1, l2, l3, l4, c, c, l5, l6, l7, l8, c, l9, l10)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if 0 <= Z {
		goto a
	}
	e = 0
	Fn12269(m, e, e, e, 1, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	return
m:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+478)))
	if 99 < uint32(F) {
		goto a
	}
	ae = F + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+478)) = uint16(ae)
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = 2
	if l4 != 3 {
		goto f
	}
	goto g
n:
	if uint32(l4) < 3 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ag == 0 {
		goto a
	}
	goto o
q:
	if G&64 != 0 {
		t = b
		u = b
		v = 0
		goto h
	}
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(p)+124))
	if I != 0 {
		L = I
		N = b
		goto x
	}
	goto t
u:
	if l4 == 1 {
		goto G
	}
	J = 112
H:
	al = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	q = 0
	r = al
	s = 108
	goto i
G:
	J = 116
	goto H
v:
	K = 84
	goto w
y:
	R = b
	S = b
	T = 0
	goto z
}
func Fn12924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, am, an, ao, x, y, z, A, B, j, C, D, E, F, G, c int32
	var ap, b, aq, H, k, l, I, ar, as, J, K, L, N, n, o, at int32
	var au, O, f, P, av, p, h, q, aw, r, Q, R, d, s, t, g int32
	var ax, S, u, ay, az, aA, v, T, U, V, W, aB, X, aC, Y, Z int32
	var aa, ab, ac, ad, i, ae, af, aD, aE, ag, aF, aG, w, ah, ai, aH int32
	var aI, aJ, aK, aL, aM, aj, ak, aN, al, aO, aP, aQ int32
	e = 0
	if l1 == e {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch am - 4 {
	case 0, 14:
		goto h
	default:
	}
c:
	return
i:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ak == aj {
		goto j
	}
	al = aj
k:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aO + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12269(m, ak, al, aP, 18, 0)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	return
h:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+50)))
	if an&32 != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ao != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto l
	}
	y = x
	z = e
m:
	A = z + 1
	B = *(*int32)(unsafe.Add(a, uint32(y)+32))
	if B != 0 {
		y = B
		z = A
		goto m
	}
	j = A
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if C != 0 {
		goto o
	}
	c = j
p:
	ap = *(*int32)(unsafe.Add(a, _consts[108]))
	b = m.T0[ap].(func(*base.Module, int32) int32)(m, c<<2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if H != 0 {
		goto q
	}
	L = e
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if N != 0 {
		goto s
	}
t:
	if c == 0 {
		goto d
	}
	f = e
u:
	P = b + f<<2
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av == 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	p = 0
v:
	h = *(*int32)(unsafe.Add(a, uint32(b+p<<2)))
	if h == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(P)))
	if q == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if aw == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto b
	}
	Q = h + 4
	if r != 0 {
		goto w
	}
	R = 0
x:
	d = q
	s = r
	t = R
	g = Q
f:
	if t == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = Fn12928(m, ay, s)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	T = g + 4
	if v == 0 {
		Y = d
		Z = v
		aa = T
		goto g
	}
	U = d
	V = v
	W = T
A:
	d = U
	s = V
	t = 1
	g = W
	goto f
l:
	j = e
	goto n
o:
	D = C
	E = j
B:
	F = E + 1
	G = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if G != 0 {
		D = G
		E = F
		goto B
	}
	c = F
	goto p
a:
	return
q:
	k = H
	l = b
	I = e
C:
	ar = Fn12927(m, l0, k, 1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	J = I + 1
	K = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if K != 0 {
		k = K
		l = l + 4
		I = J
		goto C
	}
	L = J
	goto r
s:
	n = N
	o = b + L<<2
D:
	at = Fn12927(m, l0, n, 1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	O = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if O != 0 {
		n = O
		o = o + 4
		goto D
	}
	goto t
d:
	aJ = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aJ].(func(*base.Module, int32))(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	aM = aL | 32
	*(*uint16)(unsafe.Add(a, uint32(l1)+50)) = uint16(aM)
	goto c
E:
	ad = 0
	if c != 1 {
		goto F
	}
	ah = ad
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b+ah<<2)))
	if ai == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aH].(func(*base.Module, int32))(m, ai)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
e:
	ac = f + 1
	if ac != c {
		f = ac
		goto u
	}
	goto E
b:
	ab = p + 1
	if ab != f {
		p = ab
		goto v
	}
	goto e
w:
	R = 1
	goto x
g:
	d = Y
	s = Z
	t = 0
	g = aa
	goto f
z:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = 0
	Fn12912(m, l0, aB, 1040, 9316317, X, X)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto b
y:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ax == 0 {
		goto b
	}
	S = d + 4
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u == 0 {
		Y = S
		Z = u
		aa = g
		goto g
	}
	U = S
	V = u
	W = Q
	goto A
F:
	i = b
	ae = ad
H:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af != 0 {
		goto I
	}
J:
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if ag != 0 {
		goto K
	}
L:
	w = ae + 2
	if c&-2 != w {
		i = i + 8
		ae = w
		goto H
	}
	if c&1 == 0 {
		goto d
	}
	ah = w
	goto G
I:
	aD = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aD].(func(*base.Module, int32))(m, af)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto J
K:
	aF = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aF].(func(*base.Module, int32))(m, ag)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto L
j:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = aN
	goto k
}
func Fn13210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, g, c, I, l, J, K, i, L, n, N, d, O, P, Q, h int32
	var R, S, e, T, U, o, V, W, f, X, Y, Z, aa, ab, ac, ad int32
	var ae, p, af, ag, q, ah, j, ai, aj, ak, r, s, al, am, t, an int32
	var ao, u, v, ap, aq, w, ar, as, x, at, y, au, av, aw, ax, ay int32
	var z, A, az, aA, B, aB, aC, aD, k, C, aE, D, E, aF, aG, F int32
	var aH, aI, G, aJ, b int32
	_, _, _, _ = O, T, X, ac
	H = m.G0
	g = H - 48
	m.G0 = g
	c = -1
	if l0 == 0 {
		b = c
		goto b
	}
	if l1 == 0 {
		b = c
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 0 {
		b = c
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	i = K
f:
	if i == 0 {
		goto c
	}
	if i == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = L
h:
	if n == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9350682
	d = 0
	O = Fn12280(m, d, d, d, N, d, 25, 1, 3, d, d, d, d, d, 8580673, g+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = c
b:
	m.G0 = g + 48
	return b
c:
	Q = *(*int32)(unsafe.Add(a, _consts[108]))
	h = m.T0[Q].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	o = Fn12689(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 7
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = Fn12593(m, ab, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12685(m, ae, 9296343)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if p < 0 {
		b = c
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = Fn12685(m, ag, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if q < 0 {
		b = c
		goto b
	}
	j = q + p
	if l2 != 0 {
		goto k
	}
	if l3 == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ay != 0 {
		goto m
	}
	z = 9300121
n:
	A = Fn12653(m, ax, 1, z)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if A < 0 {
		b = c
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn12685(m, aA, 9295664)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if B < 0 {
		b = c
		goto b
	}
	C = j + A + B
o:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = l0 + 28
	E = Fn12653(m, aE, 1, D)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if E < 0 {
		b = c
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn12685(m, aG, l3)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if F < 0 {
		b = c
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Fn12653(m, aI, 1, D)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if G < 0 {
		b = c
		goto b
	}
	b = C + E + F + G
	goto b
e:
	i = 0
	goto f
g:
	n = 0
	goto h
a:
	return 0
i:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = 9349789
	e = 0
	T = Fn12280(m, e, e, e, S, e, 25, 2, 3, e, e, e, e, e, 8580673, g)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = c
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9349789
	f = 0
	X = Fn12280(m, f, f, f, W, f, 25, 2, 3, f, f, f, f, f, 8580673, g+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[Z].(func(*base.Module, int32))(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	b = c
	goto b
d:
	if k < 0 {
		b = c
		goto b
	}
	C = j + s + t + v + w + x + k
	goto o
p:
	aC = Fn12653(m, y, 1, 9300121)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	k = aC
	goto d
k:
	if l3 == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ak != 0 {
		goto r
	}
	r = 9300121
s:
	s = Fn12653(m, aj, 1, r)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if s < 0 {
		b = c
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = Fn12685(m, am, 9296578)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if t < 0 {
		b = c
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = l0 + 28
	v = Fn12653(m, ao, 1, u)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if v < 0 {
		b = c
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = Fn12685(m, aq, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if w < 0 {
		b = c
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = Fn12653(m, as, 1, u)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if x < 0 {
		b = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto p
	}
	av = Fn12685(m, y, 9300046)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	k = av
	goto d
q:
	Fn13189(m, l0, 1, 9350894)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = c
	goto b
r:
	r = 9356698
	goto s
l:
	b = j
	goto b
m:
	z = 9356698
	goto n
}
func Fn13226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var dd, s, bI, de, aD, df, g, dg, f, J, P, hc, hd, bJ, bK, he int32
	var hf, dh, aE, hg, di, dj, bL, hh, bM, dk, hi, hj, dl, dm, aU, aV int32
	var aW, o, aX, ag, aY, aZ, hk, dn, aF, hl, do, dp, bN, hm, bO, dq int32
	var hn, aG, Q, at, bP, dr, ds, a0, ho, dt, du, bQ, dv, bR, B, hp int32
	var hq, bS, bT, hr, hs, t, u, ht, hu, a1, dw, a2, dx, dy, dz, C int32
	var dA, dB, a3, dC, dD, dE, dF, ah, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, bU, dP, dQ, hv, hw, hx, hy, hz, hA, hB, dR, dS, bV, au, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, bW, d2, d3, hC, hD, hE, hF, hG int32
	var hH, hI, d4, d5, bX, R, S, bY, bZ, hJ, hK, hL, hM, b0, b1, hN int32
	var hO, d6, b2, ai, b, a4, d7, a5, d8, k, h, K, T, hP, hQ, b3 int32
	var b4, hR, hS, d9, aH, hT, ea, eb, b5, hU, b6, ec, hV, hW, ed, ee int32
	var a6, a7, a8, p, a9, aj, ba, bb, hX, ef, aI, hY, eg, eh, b7, hZ int32
	var b8, ei, h0, aJ, U, av, b9, ej, ek, bc, h1, el, em, ca, en, cb int32
	var D, h2, h3, cc, cd, h4, h5, v, w, h6, h7, bd, eo, be, ep, eq int32
	var er, E, es, et, bf, eu, ev, ew, ex, ak, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, ce, eH, eI, h8, h9, ia, ib, ic, id, ie, eJ, eK, cf int32
	var aw, eL, eM, eN, eO, eP, eQ, eR, eS, eT, cg, eU, eV, ig, ih, ii int32
	var ij, ik, il, im, eW, eX, ch, V, W, ci, cj, in, io, ip, iq, ck int32
	var cl, ir, is, eY, cm, al, c, bg, cn, l, i, L, X, it, iu, co int32
	var cp, iv, iw, eZ, aK, ix, e0, e1, cq, iy, cr, e2, iz, iA, e3, e4 int32
	var bh, bi, bj, q, bk, am, bl, bm, iB, e5, aL, iC, e6, e7, cs, iD int32
	var ct, e8, iE, aM, Y, ax, cu, e9, fa, bn, iF, fb, fc, cv, fd, cw int32
	var F, iG, iH, cx, cy, iI, iJ, x, y, iK, iL, bo, fe, bp, ff, fg int32
	var fh, G, fi, fj, bq, fk, fl, fm, fn, an, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, cz, fx, fy, iM, iN, iO, iP, iQ, iR, iS, fz, fA, cA int32
	var ay, fB, fC, fD, fE, fF, fG, fH, fI, fJ, cB, fK, fL, iT, iU, iV int32
	var iW, iX, iY, iZ, fM, fN, cC, Z, aa, cD, cE, i0, i1, i2, i3, cF int32
	var cG, i4, i5, fO, cH, ao, d, fP, br, cI, n, j, N, ab, i6, i7 int32
	var cJ, cK, i8, i9, fQ, aN, ja, fR, fS, cL, jb, cM, fT, jc, jd, fU int32
	var fV, bs, bt, bu, r, bv, ap, bw, bx, je, fW, aO, jf, fX, fY, cN int32
	var jg, cO, fZ, jh, aP, ac, az, cP, f0, f1, by, ji, f2, f3, cQ, f4 int32
	var cR, H, jj, jk, cS, cT, jl, jm, z, A, jn, jo, bz, f5, bA, f6 int32
	var f7, f8, I, f9, ga, bB, gb, gc, gd, ge, aq, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, cU, gp, gq, jp, jq, jr, js, jt, ju, jv, gr, gs int32
	var cV, aA, gt, gu, gv, gw, gx, gy, gz, gA, gB, cW, gC, gD, jw, jx int32
	var jy, jz, jA, jB, jC, gE, gF, cX, ad, ae, cY, cZ, jD, jE, jF, jG int32
	var c0, c1, jH, jI, gG, c2, ar, e, gH, as, c3, bC, bD, c4, gI, jJ int32
	var jK, gJ, gK, gL, aQ, O, aR, aB, gM, bE, c5, c6, aS, gN, gO, aT int32
	var gP, gQ, jL, gR, gS, c7, af, c8, jM, gT, gU, gV, gW, c9, gX, gY int32
	var bF, aC, bG, bH, jN, da, gZ, g0, jO, db, g1, jP, g2, jQ, jR, jS int32
	var g3, g4, g5, jT, jU, g6, g7, jV, jW, jX, g8, dc, g9, ha, hb int32
	dd = 1
	s = *(*int32)(unsafe.Add(a, uint32(l6)))
	bI = l1 - s
	if bI == dd {
		O = dd
		goto u
	}
	de = l1 - 2
	if uint32(de) <= uint32(s) {
		goto ao
	}
	a4 = l1 - 1
	d7 = 2
	a5 = s + d7
	d8 = l0 + s<<(uint(d7)%32)
	k = *(*int32)(unsafe.Add(a, uint32(d8)))
	h = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	K = 0
	if k == K {
		goto ap
	}
	if h == 0 {
		goto aq
	}
	if k == h {
		goto ar
	}
	T = 1
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch hP - T {
	case 0:
		goto as
	case 1:
		goto at
	case 2, 3, 6, 7:
		goto au
	default:
		p = k
		a9 = K
		aj = K
		ba = T
	case 17:
		al = T
		goto e
	}
E:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 18 < uint32(bb) {
		aJ = K
		goto q
	}
	if int32(1)<<(uint(bb)%32)&408 == 0 {
		goto av
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if ef != 0 {
		goto aw
	}
	eh = h
ax:
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+20))
	if b7 == 0 {
		aJ = h
		goto q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if hZ != 1 {
		aJ = h
		goto q
	}
	b8 = b7
	ei = 2
ay:
	h0 = *(*int32)(unsafe.Add(a, uint32(b8)+40))
	if 0 <= h0 {
		aJ = h
		goto q
	}
	U = b8
	av = ei
	b9 = h
R:
	if U == p {
		goto az
	}
	if aj < 2 {
		goto F
	}
	if av != 3 {
		goto F
	}
	em = p
aA:
	ca = *(*int32)(unsafe.Add(a, uint32(em)+20))
	if ca == 0 {
		goto F
	}
	if ca != U {
		em = ca
		goto aA
	}
	c = 1
a:
	if c == -2 {
		goto S
	}
	if 0 <= c {
		goto S
	}
	if a5 == a4 {
		as = a5
		goto T
	}
	bg = s<<2 + l0 + 8
	cn = s
aB:
	l = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	i = *(*int32)(unsafe.Add(a, uint32(bg)))
	L = 0
	if l == L {
		goto aC
	}
	if i == 0 {
		goto aD
	}
	if l == i {
		goto aE
	}
	X = 1
	it = *(*int32)(unsafe.Add(a, uint32(l)+4))
	switch it - X {
	case 0:
		goto aF
	case 1:
		goto aG
	case 2, 3, 6, 7:
		goto aH
	default:
		q = l
		bk = L
		am = L
		bl = X
	case 17:
		ao = X
		goto f
	}
G:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if 18 < uint32(bm) {
		aM = L
		goto r
	}
	if int32(1)<<(uint(bm)%32)&408 == 0 {
		goto aI
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if e5 != 0 {
		goto aJ
	}
	e7 = i
aK:
	cs = *(*int32)(unsafe.Add(a, uint32(e7)+20))
	if cs == 0 {
		aM = i
		goto r
	}
	iD = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	if iD != 1 {
		aM = i
		goto r
	}
	ct = cs
	e8 = 2
aL:
	iE = *(*int32)(unsafe.Add(a, uint32(ct)+40))
	if 0 <= iE {
		aM = i
		goto r
	}
	Y = ct
	ax = e8
	cu = i
U:
	if Y == q {
		goto aM
	}
	if am < 2 {
		goto H
	}
	if ax != 3 {
		goto H
	}
	fc = q
aN:
	cv = *(*int32)(unsafe.Add(a, uint32(fc)+20))
	if cv == 0 {
		goto H
	}
	if cv != Y {
		fc = cv
		goto aN
	}
	d = 1
b:
	if d == -2 {
		goto V
	}
	if 0 <= d {
		goto V
	}
	fP = cn + 1
	if l1-3 != fP {
		bg = bg + 4
		cn = fP
		goto aB
	}
	as = a4
T:
	if uint32(as-1) <= uint32(s) {
		aQ = as
		goto v
	}
	c3 = 2
	bC = l0 + s<<(uint(c3)%32)
	bD = as<<(uint(c3)%32) + l0 - 4
	c4 = as - c3
	gI = s
aO:
	jJ = *(*int32)(unsafe.Add(a, uint32(bC)))
	jK = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = jK
	*(*int32)(unsafe.Add(a, uint32(bD))) = jJ
	gJ = 4
	gK = 1
	gL = gI + gK
	if uint32(gL) < uint32(c4) {
		bC = bC + gJ
		bD = bD - gJ
		c4 = c4 - gK
		gI = gL
		goto aO
	}
	aQ = as
v:
	O = aQ - s
u:
	if uint32(l3) < uint32(bI) {
		goto aP
	}
	aR = bI
aQ:
	if uint32(aR) <= uint32(O) {
		goto aR
	}
	aB = l0 + s<<2
	if uint32(O) < uint32(aR) {
		goto aS
	}
aT:
	jO = *(*int32)(unsafe.Add(a, uint32(l6)))
	db = aR
	g1 = jO
aU:
	jP = *(*int32)(unsafe.Add(a, uint32(l5)))
	g2 = 3
	*(*int32)(unsafe.Add(a, uint32(l4+jP<<(uint(g2)%32)))) = g1
	jQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4+jQ<<(uint(g2)%32))+4)) = db
	jR = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = jR + 1
	jS = *(*int32)(unsafe.Add(a, uint32(l6)))
	g3 = jS + db
	*(*int32)(unsafe.Add(a, uint32(l6))) = g3
	if l1 == g3 {
		goto aV
	}
	hb = 1
aW:
	return hb
ao:
	aD = 2
	df = l0 + de<<(uint(aD)%32)
	g = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = l0 + l1<<(uint(aD)%32) - 4
	f = *(*int32)(unsafe.Add(a, uint32(dg)))
	J = 0
	if g == J {
		goto aX
	}
	if f == 0 {
		goto aY
	}
	if g == f {
		goto aZ
	}
	P = 1
	hc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch hc - P {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2, 3, 6, 7:
		goto a2
	default:
		o = g
		aX = J
		ag = J
		aY = P
	case 17:
		ai = P
		goto g
	}
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 18 < uint32(aZ) {
		aG = J
		goto s
	}
	if int32(1)<<(uint(aZ)%32)&408 == 0 {
		goto a3
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if dn != 0 {
		goto a4
	}
	dp = f
a5:
	bN = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	if bN == 0 {
		aG = f
		goto s
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if hm != 1 {
		aG = f
		goto s
	}
	bO = bN
	dq = 2
a6:
	hn = *(*int32)(unsafe.Add(a, uint32(bO)+40))
	if 0 <= hn {
		aG = f
		goto s
	}
	Q = bO
	at = dq
	bP = f
W:
	if Q == o {
		goto a7
	}
	if ag < 2 {
		goto J
	}
	if at != 3 {
		goto J
	}
	du = o
a8:
	bQ = *(*int32)(unsafe.Add(a, uint32(du)+20))
	if bQ == 0 {
		goto J
	}
	if bQ != Q {
		du = bQ
		goto a8
	}
	b = 1
c:
	if b == -2 {
		O = aD
		goto u
	}
	if 0 <= b {
		O = aD
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g
	*(*int32)(unsafe.Add(a, uint32(df))) = f
	O = aD
	goto u
aX:
	b = -2
	goto c
aY:
	b = -2
	goto c
aZ:
	b = 0
	goto c
g:
	b = ai
	goto c
h:
	ht = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if ht == u {
		goto a9
	}
	hu = *(*int32)(unsafe.Add(a, uint32(t)+24))
	if hu == u {
		goto ba
	}
	a1 = 0
	dw = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if dw != 0 {
		goto bb
	}
	C = a1
	dA = t
bc:
	dB = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if dB != 0 {
		goto bd
	}
	dF = u
	ah = a1
be:
	if dF != dA {
		goto bf
	}
	if ah <= C {
		bV = u
		au = ah
		goto X
	}
	dG = (ah - C) & 7
	if dG == 0 {
		goto bg
	}
	dH = ah
	dI = u
	dJ = dG
bh:
	dK = 1
	dL = dH - dK
	dM = *(*int32)(unsafe.Add(a, uint32(dI)+20))
	dN = dJ - dK
	if dN != 0 {
		dH = dL
		dI = dM
		dJ = dN
		goto bh
	}
	dO = dL
	bU = dM
bi:
	if 4294967288 < uint32(C-ah) {
		bV = bU
		au = C
		goto X
	}
	dP = dO
	dQ = bU
bj:
	hv = *(*int32)(unsafe.Add(a, uint32(dQ)+20))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+20))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(hB)+20))
	dS = dP - 8
	if C < dS {
		dP = dS
		dQ = dR
		goto bj
	}
	bV = dR
	au = C
X:
	if C <= au {
		bX = t
		goto Y
	}
	dT = (C - au) & 7
	if dT == 0 {
		goto bk
	}
	dU = C
	dV = t
	dW = dT
bl:
	dX = 1
	dY = dU - dX
	dZ = *(*int32)(unsafe.Add(a, uint32(dV)+20))
	d0 = dW - dX
	if d0 != 0 {
		dU = dY
		dV = dZ
		dW = d0
		goto bl
	}
	d1 = dY
	bW = dZ
bm:
	if 4294967288 < uint32(au-C) {
		bX = bW
		goto Y
	}
	d2 = d1
	d3 = bW
bn:
	hC = *(*int32)(unsafe.Add(a, uint32(d3)+20))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+20))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+20))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(hI)+20))
	d5 = d2 - 8
	if au < d5 {
		d2 = d5
		d3 = d4
		goto bn
	}
	bX = d4
Y:
	R = bX
	S = bV
bo:
	bY = *(*int32)(unsafe.Add(a, uint32(S)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if bY == bZ {
		goto bp
	}
	if bY == 0 {
		goto bq
	}
	if bZ != 0 {
		R = bZ
		S = bY
		goto bo
	}
	b = -2
	goto c
K:
	t = f
	u = g
	goto h
w:
	o = aU
	aX = g
	ag = aV
	aY = aW
	goto I
Z:
	aU = dl
	aV = dm
	aW = 0
	goto w
a1:
	hj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dl = hj
	dm = 1
	goto Z
a2:
	dh = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if dh != 0 {
		goto br
	}
	dj = g
bs:
	bL = *(*int32)(unsafe.Add(a, uint32(dj)+20))
	if bL == 0 {
		goto bt
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if hh != 1 {
		goto bu
	}
	bM = bL
	dk = 2
bv:
	hi = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	if hi < 0 {
		dl = bM
		dm = dk
		goto Z
	}
	aU = g
	aV = 0
	aW = P
	goto w
a0:
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if hd != 1 {
		goto bw
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 <= bJ {
		goto K
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if 0 <= bK {
		goto K
	}
	he = *(*int32)(unsafe.Add(a, uint32(g)+32))
	hf = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if he != hf {
		goto K
	}
	if bK < bJ {
		goto bx
	}
	if bK <= bJ {
		goto by
	}
	b = -1
	goto c
bw:
	o = g
	aX = J
	ag = J
	aY = P
	goto I
bx:
	b = 1
	goto c
by:
	o = g
	aX = J
	ag = J
	aY = P
	goto I
br:
	aE = dh
bz:
	hg = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if hg == 1 {
		bM = aE
		dk = 3
		goto bv
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	if di != 0 {
		aE = di
		goto bz
	}
	dj = aE
	goto bs
bt:
	aU = g
	aV = J
	aW = P
	goto w
bu:
	aU = g
	aV = J
	aW = P
	goto w
x:
	hp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if hp != 1 {
		t = B
		u = o
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if hq != 1 {
		t = B
		u = o
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(o)+40))
	if 0 <= bS {
		t = B
		u = o
		goto h
	}
	bT = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if 0 <= bT {
		t = B
		u = o
		goto h
	}
	hr = *(*int32)(unsafe.Add(a, uint32(o)+32))
	hs = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if hr != hs {
		t = B
		u = o
		goto h
	}
	if bT < bS {
		goto bA
	}
	if bT <= bS {
		t = B
		u = o
		goto h
	}
	b = -1
	goto c
s:
	if aY != 0 {
		B = f
		goto x
	}
	Q = f
	at = 0
	bP = aG
	goto W
a3:
	if aZ == 2 {
		hk = *(*int32)(unsafe.Add(a, uint32(f)+20))
		Q = hk
		at = 1
		bP = f
		goto W
	}
	if aZ != 18 {
		aG = J
		goto s
	}
	b = 1
	goto c
a4:
	aF = dn
bB:
	hl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if hl == 1 {
		bO = aF
		dq = 3
		goto a6
	}
	do = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if do != 0 {
		aF = do
		goto bB
	}
	dp = aF
	goto a5
a7:
	if at == ag {
		goto bC
	}
	if ag < at {
		goto bD
	}
	dt = -1
bE:
	b = dt
	goto c
bC:
	dr = bP
bF:
	ds = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(dr)+28))
	if a0 == 0 {
		ai = ds
		goto g
	}
	if a0 == aX {
		goto bG
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if ho != 1 {
		dr = a0
		goto bF
	}
	ai = ds
	goto g
bG:
	b = 1
	goto c
bD:
	dt = 1
	goto bE
J:
	if ag != 3 {
		B = Q
		goto x
	}
	if at < 2 {
		B = Q
		goto x
	}
	dv = Q
bH:
	bR = *(*int32)(unsafe.Add(a, uint32(dv)+20))
	if bR == 0 {
		B = Q
		goto x
	}
	if bR != o {
		dv = bR
		goto bH
	}
	ai = -1
	goto g
bA:
	b = 1
	goto c
a9:
	b = 1
	goto c
ba:
	b = -1
	goto c
bb:
	a2 = dw
	dx = a1
bI:
	if a2 == u {
		ai = 1
		goto g
	}
	dy = dx + 1
	dz = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if dz != 0 {
		a2 = dz
		dx = dy
		goto bI
	}
	C = dy
	dA = a2
	goto bc
bd:
	a3 = dB
	dC = a1
bJ:
	if t == a3 {
		goto bK
	}
	dD = dC + 1
	dE = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if dE != 0 {
		a3 = dE
		dC = dD
		goto bJ
	}
	dF = a3
	ah = dD
	goto be
bK:
	b = -1
	goto c
bf:
	b = -2
	goto c
bg:
	dO = ah
	bU = u
	goto bi
bk:
	d1 = C
	bW = t
	goto bm
bp:
	hJ = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if S == hJ {
		ai = 1
		goto g
	}
	hK = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if hK == S {
		goto bL
	}
	hL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if hL != 1 {
		goto m
	}
	hM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if hM != 1 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if 0 <= b0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if 0 <= b1 {
		goto m
	}
	hN = *(*int32)(unsafe.Add(a, uint32(S)+32))
	hO = *(*int32)(unsafe.Add(a, uint32(R)+32))
	if hN != hO {
		goto m
	}
	if b1 < b0 {
		goto bM
	}
	if b1 <= b0 {
		goto m
	}
	b = -1
	goto c
bq:
	b = -2
	goto c
bL:
	b = -1
	goto c
m:
	d6 = S
bN:
	b2 = *(*int32)(unsafe.Add(a, uint32(d6)+24))
	if b2 == 0 {
		goto bO
	}
	if R != b2 {
		d6 = b2
		goto bN
	}
	ai = 1
	goto g
bM:
	b = 1
	goto c
bO:
	b = -1
	goto c
V:
	as = cn + 2
	goto T
S:
	if a5 == a4 {
		aQ = a5
		goto v
	}
	br = s<<2 + l0 + 8
	cI = s
bP:
	n = *(*int32)(unsafe.Add(a, uint32(br-4)))
	j = *(*int32)(unsafe.Add(a, uint32(br)))
	N = 0
	if n == N {
		goto bQ
	}
	if j == 0 {
		goto bR
	}
	if n == j {
		goto bS
	}
	ab = 1
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	switch i6 - ab {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2, 3, 6, 7:
		goto bV
	default:
		r = n
		bv = N
		ap = N
		bw = ab
	case 17:
		ar = ab
		goto i
	}
L:
	bx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if 18 < uint32(bx) {
		aP = N
		goto t
	}
	if int32(1)<<(uint(bx)%32)&408 == 0 {
		goto bW
	}
	fW = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if fW != 0 {
		goto bX
	}
	fY = j
bY:
	cN = *(*int32)(unsafe.Add(a, uint32(fY)+20))
	if cN == 0 {
		aP = j
		goto t
	}
	jg = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if jg != 1 {
		aP = j
		goto t
	}
	cO = cN
	fZ = 2
bZ:
	jh = *(*int32)(unsafe.Add(a, uint32(cO)+40))
	if 0 <= jh {
		aP = j
		goto t
	}
	ac = cO
	az = fZ
	cP = j
aa:
	if ac == r {
		goto b0
	}
	if ap < 2 {
		goto M
	}
	if az != 3 {
		goto M
	}
	f3 = r
b1:
	cQ = *(*int32)(unsafe.Add(a, uint32(f3)+20))
	if cQ == 0 {
		goto M
	}
	if cQ != ac {
		f3 = cQ
		goto b1
	}
	e = 1
d:
	if base.B2i32(e != -2)&base.B2i32(e < 0) != 0 {
		goto b2
	}
	gH = cI + 1
	if l1-3 != gH {
		br = br + 4
		cI = gH
		goto bP
	}
	aQ = a4
	goto v
ap:
	c = -2
	goto a
aq:
	c = -2
	goto a
ar:
	c = 0
	goto a
e:
	c = al
	goto a
j:
	h6 = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if h6 == w {
		goto b3
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if h7 == w {
		goto b4
	}
	bd = 0
	eo = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if eo != 0 {
		goto b5
	}
	E = bd
	es = v
b6:
	et = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if et != 0 {
		goto b7
	}
	ex = w
	ak = bd
b8:
	if ex != es {
		goto b9
	}
	if ak <= E {
		cf = w
		aw = ak
		goto ab
	}
	ey = (ak - E) & 7
	if ey == 0 {
		goto ca
	}
	ez = ak
	eA = w
	eB = ey
cb:
	eC = 1
	eD = ez - eC
	eE = *(*int32)(unsafe.Add(a, uint32(eA)+20))
	eF = eB - eC
	if eF != 0 {
		ez = eD
		eA = eE
		eB = eF
		goto cb
	}
	eG = eD
	ce = eE
cc:
	if 4294967288 < uint32(E-ak) {
		cf = ce
		aw = E
		goto ab
	}
	eH = eG
	eI = ce
cd:
	h8 = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+20))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+20))
	eJ = *(*int32)(unsafe.Add(a, uint32(ie)+20))
	eK = eH - 8
	if E < eK {
		eH = eK
		eI = eJ
		goto cd
	}
	cf = eJ
	aw = E
ab:
	if E <= aw {
		ch = v
		goto ac
	}
	eL = (E - aw) & 7
	if eL == 0 {
		goto ce
	}
	eM = E
	eN = v
	eO = eL
cf:
	eP = 1
	eQ = eM - eP
	eR = *(*int32)(unsafe.Add(a, uint32(eN)+20))
	eS = eO - eP
	if eS != 0 {
		eM = eQ
		eN = eR
		eO = eS
		goto cf
	}
	eT = eQ
	cg = eR
cg:
	if 4294967288 < uint32(aw-E) {
		ch = cg
		goto ac
	}
	eU = eT
	eV = cg
ch:
	ig = *(*int32)(unsafe.Add(a, uint32(eV)+20))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+20))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+20))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+20))
	il = *(*int32)(unsafe.Add(a, uint32(ik)+20))
	im = *(*int32)(unsafe.Add(a, uint32(il)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(im)+20))
	eX = eU - 8
	if aw < eX {
		eU = eX
		eV = eW
		goto ch
	}
	ch = eW
ac:
	V = ch
	W = cf
ci:
	ci = *(*int32)(unsafe.Add(a, uint32(W)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+20))
	if ci == cj {
		goto cj
	}
	if ci == 0 {
		goto ck
	}
	if cj != 0 {
		V = cj
		W = ci
		goto ci
	}
	c = -2
	goto a
N:
	v = h
	w = k
	goto j
y:
	p = a6
	a9 = k
	aj = a7
	ba = a8
	goto E
ad:
	a6 = ed
	a7 = ee
	a8 = 0
	goto y
at:
	hW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ed = hW
	ee = 1
	goto ad
au:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if d9 != 0 {
		goto cl
	}
	eb = k
cm:
	b5 = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if b5 == 0 {
		goto cn
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if hU != 1 {
		goto co
	}
	b6 = b5
	ec = 2
cp:
	hV = *(*int32)(unsafe.Add(a, uint32(b6)+40))
	if hV < 0 {
		ed = b6
		ee = ec
		goto ad
	}
	a6 = k
	a7 = 0
	a8 = T
	goto y
as:
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if hQ != 1 {
		goto cq
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	if 0 <= b3 {
		goto N
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if 0 <= b4 {
		goto N
	}
	hR = *(*int32)(unsafe.Add(a, uint32(k)+32))
	hS = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if hR != hS {
		goto N
	}
	if b4 < b3 {
		goto cr
	}
	if b4 <= b3 {
		goto cs
	}
	c = -1
	goto a
cq:
	p = k
	a9 = K
	aj = K
	ba = T
	goto E
cr:
	c = 1
	goto a
cs:
	p = k
	a9 = K
	aj = K
	ba = T
	goto E
cl:
	aH = d9
ct:
	hT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if hT == 1 {
		b6 = aH
		ec = 3
		goto cp
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	if ea != 0 {
		aH = ea
		goto ct
	}
	eb = aH
	goto cm
cn:
	a6 = k
	a7 = K
	a8 = T
	goto y
co:
	a6 = k
	a7 = K
	a8 = T
	goto y
z:
	h2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if h2 != 1 {
		v = D
		w = p
		goto j
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if h3 != 1 {
		v = D
		w = p
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if 0 <= cc {
		v = D
		w = p
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)+40))
	if 0 <= cd {
		v = D
		w = p
		goto j
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	h5 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if h4 != h5 {
		v = D
		w = p
		goto j
	}
	if cd < cc {
		goto cu
	}
	if cd <= cc {
		v = D
		w = p
		goto j
	}
	c = -1
	goto a
q:
	if ba != 0 {
		D = h
		goto z
	}
	U = h
	av = 0
	b9 = aJ
	goto R
av:
	if bb == 2 {
		hX = *(*int32)(unsafe.Add(a, uint32(h)+20))
		U = hX
		av = 1
		b9 = h
		goto R
	}
	if bb != 18 {
		aJ = K
		goto q
	}
	c = 1
	goto a
aw:
	aI = ef
cv:
	hY = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if hY == 1 {
		b8 = aI
		ei = 3
		goto ay
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	if eg != 0 {
		aI = eg
		goto cv
	}
	eh = aI
	goto ax
az:
	if av == aj {
		goto cw
	}
	if aj < av {
		goto cx
	}
	el = -1
cy:
	c = el
	goto a
cw:
	ej = b9
cz:
	ek = -1
	bc = *(*int32)(unsafe.Add(a, uint32(ej)+28))
	if bc == 0 {
		al = ek
		goto e
	}
	if bc == a9 {
		goto cA
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if h1 != 1 {
		ej = bc
		goto cz
	}
	al = ek
	goto e
cA:
	c = 1
	goto a
cx:
	el = 1
	goto cy
F:
	if aj != 3 {
		D = U
		goto z
	}
	if av < 2 {
		D = U
		goto z
	}
	en = U
cB:
	cb = *(*int32)(unsafe.Add(a, uint32(en)+20))
	if cb == 0 {
		D = U
		goto z
	}
	if cb != p {
		en = cb
		goto cB
	}
	al = -1
	goto e
cu:
	c = 1
	goto a
b3:
	c = 1
	goto a
b4:
	c = -1
	goto a
b5:
	be = eo
	ep = bd
cC:
	if be == w {
		al = 1
		goto e
	}
	eq = ep + 1
	er = *(*int32)(unsafe.Add(a, uint32(be)+20))
	if er != 0 {
		be = er
		ep = eq
		goto cC
	}
	E = eq
	es = be
	goto b6
b7:
	bf = et
	eu = bd
cD:
	if v == bf {
		goto cE
	}
	ev = eu + 1
	ew = *(*int32)(unsafe.Add(a, uint32(bf)+20))
	if ew != 0 {
		bf = ew
		eu = ev
		goto cD
	}
	ex = bf
	ak = ev
	goto b8
cE:
	c = -1
	goto a
b9:
	c = -2
	goto a
ca:
	eG = ak
	ce = w
	goto cc
ce:
	eT = E
	cg = v
	goto cg
cj:
	in = *(*int32)(unsafe.Add(a, uint32(V)+28))
	if W == in {
		al = 1
		goto e
	}
	io = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if io == W {
		goto cF
	}
	ip = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ip != 1 {
		goto n
	}
	iq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if iq != 1 {
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(W)+40))
	if 0 <= ck {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)+40))
	if 0 <= cl {
		goto n
	}
	ir = *(*int32)(unsafe.Add(a, uint32(W)+32))
	is = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if ir != is {
		goto n
	}
	if cl < ck {
		goto cG
	}
	if cl <= ck {
		goto n
	}
	c = -1
	goto a
ck:
	c = -2
	goto a
cF:
	c = -1
	goto a
n:
	eY = W
cH:
	cm = *(*int32)(unsafe.Add(a, uint32(eY)+24))
	if cm == 0 {
		goto cI
	}
	if V != cm {
		eY = cm
		goto cH
	}
	al = 1
	goto e
cG:
	c = 1
	goto a
cI:
	c = -1
	goto a
aC:
	d = -2
	goto b
aD:
	d = -2
	goto b
aE:
	d = 0
	goto b
f:
	d = ao
	goto b
k:
	iK = *(*int32)(unsafe.Add(a, uint32(x)+28))
	if iK == y {
		goto cJ
	}
	iL = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if iL == y {
		goto cK
	}
	bo = 0
	fe = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if fe != 0 {
		goto cL
	}
	G = bo
	fi = x
cM:
	fj = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if fj != 0 {
		goto cN
	}
	fn = y
	an = bo
cO:
	if fn != fi {
		goto cP
	}
	if an <= G {
		cA = y
		ay = an
		goto ae
	}
	fo = (an - G) & 7
	if fo == 0 {
		goto cQ
	}
	fp = an
	fq = y
	fr = fo
cR:
	fs = 1
	ft = fp - fs
	fu = *(*int32)(unsafe.Add(a, uint32(fq)+20))
	fv = fr - fs
	if fv != 0 {
		fp = ft
		fq = fu
		fr = fv
		goto cR
	}
	fw = ft
	cz = fu
cS:
	if 4294967288 < uint32(G-an) {
		cA = cz
		ay = G
		goto ae
	}
	fx = fw
	fy = cz
cT:
	iM = *(*int32)(unsafe.Add(a, uint32(fy)+20))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+20))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+20))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+20))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+20))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+20))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(iS)+20))
	fA = fx - 8
	if G < fA {
		fx = fA
		fy = fz
		goto cT
	}
	cA = fz
	ay = G
ae:
	if G <= ay {
		cC = x
		goto af
	}
	fB = (G - ay) & 7
	if fB == 0 {
		goto cU
	}
	fC = G
	fD = x
	fE = fB
cV:
	fF = 1
	fG = fC - fF
	fH = *(*int32)(unsafe.Add(a, uint32(fD)+20))
	fI = fE - fF
	if fI != 0 {
		fC = fG
		fD = fH
		fE = fI
		goto cV
	}
	fJ = fG
	cB = fH
cW:
	if 4294967288 < uint32(ay-G) {
		cC = cB
		goto af
	}
	fK = fJ
	fL = cB
cX:
	iT = *(*int32)(unsafe.Add(a, uint32(fL)+20))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+20))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+20))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+20))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(iZ)+20))
	fN = fK - 8
	if ay < fN {
		fK = fN
		fL = fM
		goto cX
	}
	cC = fM
af:
	Z = cC
	aa = cA
cY:
	cD = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	if cD == cE {
		goto cZ
	}
	if cD == 0 {
		goto c0
	}
	if cE != 0 {
		Z = cE
		aa = cD
		goto cY
	}
	d = -2
	goto b
O:
	x = i
	y = l
	goto k
A:
	q = bh
	bk = l
	am = bi
	bl = bj
	goto G
ag:
	bh = e3
	bi = e4
	bj = 0
	goto A
aG:
	iA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	e3 = iA
	e4 = 1
	goto ag
aH:
	eZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if eZ != 0 {
		goto c1
	}
	e1 = l
c2:
	cq = *(*int32)(unsafe.Add(a, uint32(e1)+20))
	if cq == 0 {
		goto c3
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if iy != 1 {
		goto c4
	}
	cr = cq
	e2 = 2
c5:
	iz = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	if iz < 0 {
		e3 = cr
		e4 = e2
		goto ag
	}
	bh = l
	bi = 0
	bj = X
	goto A
aF:
	iu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if iu != 1 {
		goto c6
	}
	co = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if 0 <= co {
		goto O
	}
	cp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if 0 <= cp {
		goto O
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l)+32))
	iw = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if iv != iw {
		goto O
	}
	if cp < co {
		goto c7
	}
	if cp <= co {
		goto c8
	}
	d = -1
	goto b
c6:
	q = l
	bk = L
	am = L
	bl = X
	goto G
c7:
	d = 1
	goto b
c8:
	q = l
	bk = L
	am = L
	bl = X
	goto G
c1:
	aK = eZ
c9:
	ix = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if ix == 1 {
		cr = aK
		e2 = 3
		goto c5
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	if e0 != 0 {
		aK = e0
		goto c9
	}
	e1 = aK
	goto c2
c3:
	bh = l
	bi = L
	bj = X
	goto A
c4:
	bh = l
	bi = L
	bj = X
	goto A
B:
	iG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if iG != 1 {
		x = F
		y = q
		goto k
	}
	iH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if iH != 1 {
		x = F
		y = q
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)+40))
	if 0 <= cx {
		x = F
		y = q
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(F)+40))
	if 0 <= cy {
		x = F
		y = q
		goto k
	}
	iI = *(*int32)(unsafe.Add(a, uint32(q)+32))
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if iI != iJ {
		x = F
		y = q
		goto k
	}
	if cy < cx {
		goto da
	}
	if cy <= cx {
		x = F
		y = q
		goto k
	}
	d = -1
	goto b
r:
	if bl != 0 {
		F = i
		goto B
	}
	Y = i
	ax = 0
	cu = aM
	goto U
aI:
	if bm == 2 {
		iB = *(*int32)(unsafe.Add(a, uint32(i)+20))
		Y = iB
		ax = 1
		cu = i
		goto U
	}
	if bm != 18 {
		aM = L
		goto r
	}
	d = 1
	goto b
aJ:
	aL = e5
db:
	iC = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if iC == 1 {
		ct = aL
		e8 = 3
		goto aL
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aL)+28))
	if e6 != 0 {
		aL = e6
		goto db
	}
	e7 = aL
	goto aK
aM:
	if ax == am {
		goto dc
	}
	if am < ax {
		goto dd
	}
	fb = -1
de:
	d = fb
	goto b
dc:
	e9 = cu
df:
	fa = -1
	bn = *(*int32)(unsafe.Add(a, uint32(e9)+28))
	if bn == 0 {
		ao = fa
		goto f
	}
	if bn == bk {
		goto dg
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if iF != 1 {
		e9 = bn
		goto df
	}
	ao = fa
	goto f
dg:
	d = 1
	goto b
dd:
	fb = 1
	goto de
H:
	if am != 3 {
		F = Y
		goto B
	}
	if ax < 2 {
		F = Y
		goto B
	}
	fd = Y
dh:
	cw = *(*int32)(unsafe.Add(a, uint32(fd)+20))
	if cw == 0 {
		F = Y
		goto B
	}
	if cw != q {
		fd = cw
		goto dh
	}
	ao = -1
	goto f
da:
	d = 1
	goto b
cJ:
	d = 1
	goto b
cK:
	d = -1
	goto b
cL:
	bp = fe
	ff = bo
di:
	if bp == y {
		ao = 1
		goto f
	}
	fg = ff + 1
	fh = *(*int32)(unsafe.Add(a, uint32(bp)+20))
	if fh != 0 {
		bp = fh
		ff = fg
		goto di
	}
	G = fg
	fi = bp
	goto cM
cN:
	bq = fj
	fk = bo
dj:
	if x == bq {
		goto dk
	}
	fl = fk + 1
	fm = *(*int32)(unsafe.Add(a, uint32(bq)+20))
	if fm != 0 {
		bq = fm
		fk = fl
		goto dj
	}
	fn = bq
	an = fl
	goto cO
dk:
	d = -1
	goto b
cP:
	d = -2
	goto b
cQ:
	fw = an
	cz = y
	goto cS
cU:
	fJ = G
	cB = x
	goto cW
cZ:
	i0 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	if aa == i0 {
		ao = 1
		goto f
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if i1 == aa {
		goto dl
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if i2 != 1 {
		goto o
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if i3 != 1 {
		goto o
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aa)+40))
	if 0 <= cF {
		goto o
	}
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	if 0 <= cG {
		goto o
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	i5 = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if i4 != i5 {
		goto o
	}
	if cG < cF {
		goto dm
	}
	if cG <= cF {
		goto o
	}
	d = -1
	goto b
c0:
	d = -2
	goto b
dl:
	d = -1
	goto b
o:
	fO = aa
dn:
	cH = *(*int32)(unsafe.Add(a, uint32(fO)+24))
	if cH == 0 {
		goto do
	}
	if Z != cH {
		fO = cH
		goto dn
	}
	ao = 1
	goto f
dm:
	d = 1
	goto b
do:
	d = -1
	goto b
b2:
	aQ = cI + 2
	goto v
bQ:
	e = -2
	goto d
bR:
	e = -2
	goto d
bS:
	e = 0
	goto d
i:
	e = ar
	goto d
l:
	jn = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if jn == A {
		goto dp
	}
	jo = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if jo == A {
		goto dq
	}
	bz = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if f5 != 0 {
		goto dr
	}
	I = bz
	f9 = z
ds:
	ga = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if ga != 0 {
		goto dt
	}
	ge = A
	aq = bz
du:
	if ge != f9 {
		goto dv
	}
	if aq <= I {
		cV = A
		aA = aq
		goto ah
	}
	gf = (aq - I) & 7
	if gf == 0 {
		goto dw
	}
	gg = aq
	gh = A
	gi = gf
dx:
	gj = 1
	gk = gg - gj
	gl = *(*int32)(unsafe.Add(a, uint32(gh)+20))
	gm = gi - gj
	if gm != 0 {
		gg = gk
		gh = gl
		gi = gm
		goto dx
	}
	gn = gk
	cU = gl
dy:
	if 4294967288 < uint32(I-aq) {
		cV = cU
		aA = I
		goto ah
	}
	gp = gn
	gq = cU
dz:
	jp = *(*int32)(unsafe.Add(a, uint32(gq)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+20))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+20))
	js = *(*int32)(unsafe.Add(a, uint32(jr)+20))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+20))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+20))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+20))
	gr = *(*int32)(unsafe.Add(a, uint32(jv)+20))
	gs = gp - 8
	if I < gs {
		gp = gs
		gq = gr
		goto dz
	}
	cV = gr
	aA = I
ah:
	if I <= aA {
		cX = z
		goto ai
	}
	gt = (I - aA) & 7
	if gt == 0 {
		goto dA
	}
	gu = I
	gv = z
	gw = gt
dB:
	gx = 1
	gy = gu - gx
	gz = *(*int32)(unsafe.Add(a, uint32(gv)+20))
	gA = gw - gx
	if gA != 0 {
		gu = gy
		gv = gz
		gw = gA
		goto dB
	}
	gB = gy
	cW = gz
dC:
	if 4294967288 < uint32(aA-I) {
		cX = cW
		goto ai
	}
	gC = gB
	gD = cW
dD:
	jw = *(*int32)(unsafe.Add(a, uint32(gD)+20))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+20))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+20))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+20))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+20))
	gE = *(*int32)(unsafe.Add(a, uint32(jC)+20))
	gF = gC - 8
	if aA < gF {
		gC = gF
		gD = gE
		goto dD
	}
	cX = gE
ai:
	ad = cX
	ae = cV
dE:
	cY = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if cY == cZ {
		goto dF
	}
	if cY == 0 {
		goto dG
	}
	if cZ != 0 {
		ad = cZ
		ae = cY
		goto dE
	}
	e = -2
	goto d
P:
	z = j
	A = n
	goto l
C:
	r = bs
	bv = n
	ap = bt
	bw = bu
	goto L
aj:
	bs = fU
	bt = fV
	bu = 0
	goto C
bU:
	jd = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fU = jd
	fV = 1
	goto aj
bV:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if fQ != 0 {
		goto dH
	}
	fS = n
dI:
	cL = *(*int32)(unsafe.Add(a, uint32(fS)+20))
	if cL == 0 {
		goto dJ
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	if jb != 1 {
		goto dK
	}
	cM = cL
	fT = 2
dL:
	jc = *(*int32)(unsafe.Add(a, uint32(cM)+40))
	if jc < 0 {
		fU = cM
		fV = fT
		goto aj
	}
	bs = n
	bt = 0
	bu = ab
	goto C
bT:
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if i7 != 1 {
		goto dM
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if 0 <= cJ {
		goto P
	}
	cK = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if 0 <= cK {
		goto P
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if i8 != i9 {
		goto P
	}
	if cK < cJ {
		goto dN
	}
	if cK <= cJ {
		goto dO
	}
	e = -1
	goto d
dM:
	r = n
	bv = N
	ap = N
	bw = ab
	goto L
dN:
	e = 1
	goto d
dO:
	r = n
	bv = N
	ap = N
	bw = ab
	goto L
dH:
	aN = fQ
dP:
	ja = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if ja == 1 {
		cM = aN
		fT = 3
		goto dL
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aN)+28))
	if fR != 0 {
		aN = fR
		goto dP
	}
	fS = aN
	goto dI
dJ:
	bs = n
	bt = N
	bu = ab
	goto C
dK:
	bs = n
	bt = N
	bu = ab
	goto C
D:
	jj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if jj != 1 {
		z = H
		A = r
		goto l
	}
	jk = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if jk != 1 {
		z = H
		A = r
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(r)+40))
	if 0 <= cS {
		z = H
		A = r
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(H)+40))
	if 0 <= cT {
		z = H
		A = r
		goto l
	}
	jl = *(*int32)(unsafe.Add(a, uint32(r)+32))
	jm = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if jl != jm {
		z = H
		A = r
		goto l
	}
	if cT < cS {
		goto dQ
	}
	if cT <= cS {
		z = H
		A = r
		goto l
	}
	e = -1
	goto d
t:
	if bw != 0 {
		H = j
		goto D
	}
	ac = j
	az = 0
	cP = aP
	goto aa
bW:
	if bx == 2 {
		je = *(*int32)(unsafe.Add(a, uint32(j)+20))
		ac = je
		az = 1
		cP = j
		goto aa
	}
	if bx != 18 {
		aP = N
		goto t
	}
	e = 1
	goto d
bX:
	aO = fW
dR:
	jf = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if jf == 1 {
		cO = aO
		fZ = 3
		goto bZ
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+28))
	if fX != 0 {
		aO = fX
		goto dR
	}
	fY = aO
	goto bY
b0:
	if az == ap {
		goto dS
	}
	if ap < az {
		goto dT
	}
	f2 = -1
dU:
	e = f2
	goto d
dS:
	f0 = cP
dV:
	f1 = -1
	by = *(*int32)(unsafe.Add(a, uint32(f0)+28))
	if by == 0 {
		ar = f1
		goto i
	}
	if by == bv {
		goto dW
	}
	ji = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ji != 1 {
		f0 = by
		goto dV
	}
	ar = f1
	goto i
dW:
	e = 1
	goto d
dT:
	f2 = 1
	goto dU
M:
	if ap != 3 {
		H = ac
		goto D
	}
	if az < 2 {
		H = ac
		goto D
	}
	f4 = ac
dX:
	cR = *(*int32)(unsafe.Add(a, uint32(f4)+20))
	if cR == 0 {
		H = ac
		goto D
	}
	if cR != r {
		f4 = cR
		goto dX
	}
	ar = -1
	goto i
dQ:
	e = 1
	goto d
dp:
	e = 1
	goto d
dq:
	e = -1
	goto d
dr:
	bA = f5
	f6 = bz
dY:
	if bA == A {
		ar = 1
		goto i
	}
	f7 = f6 + 1
	f8 = *(*int32)(unsafe.Add(a, uint32(bA)+20))
	if f8 != 0 {
		bA = f8
		f6 = f7
		goto dY
	}
	I = f7
	f9 = bA
	goto ds
dt:
	bB = ga
	gb = bz
dZ:
	if z == bB {
		goto d0
	}
	gc = gb + 1
	gd = *(*int32)(unsafe.Add(a, uint32(bB)+20))
	if gd != 0 {
		bB = gd
		gb = gc
		goto dZ
	}
	ge = bB
	aq = gc
	goto du
d0:
	e = -1
	goto d
dv:
	e = -2
	goto d
dw:
	gn = aq
	cU = A
	goto dy
dA:
	gB = I
	cW = z
	goto dC
dF:
	jD = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	if ae == jD {
		ar = 1
		goto i
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if jE == ae {
		goto d1
	}
	jF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if jF != 1 {
		goto p
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if jG != 1 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ae)+40))
	if 0 <= c0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ad)+40))
	if 0 <= c1 {
		goto p
	}
	jH = *(*int32)(unsafe.Add(a, uint32(ae)+32))
	jI = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	if jH != jI {
		goto p
	}
	if c1 < c0 {
		goto d2
	}
	if c1 <= c0 {
		goto p
	}
	e = -1
	goto d
dG:
	e = -2
	goto d
d1:
	e = -1
	goto d
p:
	gG = ae
d3:
	c2 = *(*int32)(unsafe.Add(a, uint32(gG)+24))
	if c2 == 0 {
		goto d4
	}
	if ad != c2 {
		gG = c2
		goto d3
	}
	ar = 1
	goto i
d2:
	e = 1
	goto d
d4:
	e = -1
	goto d
aP:
	aR = l3
	goto aQ
aR:
	db = O
	g1 = s
	goto aU
aS:
	gM = 2
	bE = O
	c5 = O - gM
	c6 = O<<(uint(gM)%32) + aB - 4
d5:
	aS = bE - 1
	gN = 2
	gO = *(*int32)(unsafe.Add(a, uint32(aB+aS<<(uint(gN)%32))))
	aT = *(*int32)(unsafe.Add(a, uint32(aB+bE<<(uint(gN)%32))))
	gP = Fn13224(m, gO, aT)
	a = m.M
	if gP == -2 {
		goto ak
	}
	if 0 <= gP {
		goto ak
	}
	gQ = 0
	jL = *(*int32)(unsafe.Add(a, uint32(aB)))
	gR = Fn13224(m, aT, jL)
	a = m.M
	if gR == -2 {
		aC = gQ
		goto Q
	}
	if 0 < gR {
		aC = gQ
		goto Q
	}
	gS = Fn13224(m, aT, gO)
	a = m.M
	if gS == -2 {
		goto al
	}
	if 0 <= gS {
		goto al
	}
	aC = aS
Q:
	bG = c6
	bH = c5
d6:
	jN = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bG+4))) = jN
	if bH == -1 {
		da = aC
		goto am
	}
	if uint32(aC) <= uint32(bH) {
		bG = bG - 4
		bH = bH - 1
		goto d6
	}
	da = aC
am:
	*(*int32)(unsafe.Add(a, uint32(aB+da<<2))) = aT
ak:
	gZ = 1
	g0 = bE + gZ
	if g0 != aR {
		bE = g0
		c5 = c5 + gZ
		c6 = c6 + 4
		goto d5
	}
	goto aT
al:
	c7 = 0
	af = int32(uint32(aS) >> 1)
	c8 = aS
d7:
	jM = *(*int32)(unsafe.Add(a, uint32(aB+af<<2)))
	gT = Fn13224(m, aT, jM)
	a = m.M
	gU = 0
	if base.B2i32(gT != -2)&base.B2i32(gT <= gU) == gU {
		goto d8
	}
	gW = c8 - af
	if uint32(gW) <= 1 {
		goto d9
	}
	c9 = af
	gX = c8
	gY = gW
ea:
	c7 = c9
	af = int32(uint32(gY)>>1) + c9
	c8 = gX
	goto d7
an:
	if uint32(aS) < uint32(bF) {
		da = bF
		goto am
	}
	aC = bF
	goto Q
d9:
	bF = af + 1
	goto an
d8:
	gV = af - c7
	if 2 <= uint32(gV) {
		c9 = c7
		gX = af
		gY = gV
		goto ea
	}
	bF = af
	goto an
aV:
	g4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 2 <= uint32(g4) {
		goto eb
	}
ec:
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if g9 == 0 {
		goto ed
	}
	Fn28045(m, g9)
	a = m.M
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ha
	hb = ha
	goto aW
eb:
	g5 = g4
ee:
	Fn13227(m, l0, l4, g5, l2)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto ef
	}
	jU = *(*int32)(unsafe.Add(a, uint32(l5)))
	g6 = l4 + jU<<3
	g7 = g6 - 12
	jV = *(*int32)(unsafe.Add(a, uint32(g7)))
	jW = *(*int32)(unsafe.Add(a, uint32(g6-4)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = jV + jW
	jX = *(*int32)(unsafe.Add(a, uint32(l5)))
	g8 = 1
	dc = jX - g8
	*(*int32)(unsafe.Add(a, uint32(l5))) = dc
	if uint32(g8) < uint32(dc) {
		g5 = dc
		goto ee
	}
	goto ec
ef:
	return 0
ed:
	return 0
}
func Fn13264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, H, I, g, J, h, x, K, p, L, N, i, q, y, r, s int32
	var O, z, t, P, j, Q, R, S, T, U, V, A, u, B, k, W int32
	var C, v, X, l, Y, Z, aa, ab, ac, D, E, ad, w, F, ae, f int32
	var af, ag, n, ah, ai, aj, c, ak, G, al int32
	var am, an, ao, d, ap, aq, ar, as, o, e float64
	b = 0
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch H - 1 {
	case 0, 8:
		goto h
	default:
		G = b
	}
i:
	Fn13232(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return G
h:
	I = *(*int32)(unsafe.Add(a, uint32(l4)))
	switch I - 1 {
	case 0, 8:
		goto j
	default:
		c = b
	}
b:
	Fn13232(m, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	G = c
	goto i
j:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if g == 0 {
		c = b
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if J <= 0 {
		c = b
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if h == 0 {
		c = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x <= 0 {
		c = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	p = m.T0[K].(func(*base.Module, int32) int32)(m, x<<3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if p != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+132))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Fn12269(m, ah, 0, ai, 12, n+136)
	a = m.M
	aj = m.ExcPending
	if aj == 0 {
		c = b
		goto b
	}
a:
	return 0
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N <= 0 {
		f = b
		goto d
	}
	i = 0
	q = base.B2i32(l2 != i)
	y = base.B2i32(l1 == i)
	r = i
	s = b
m:
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(O+s<<2)))
	if z == 0 {
		goto n
	}
	t = Fn12523(m, z)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t == 0 {
		goto o
	}
	ao = Fn13237(m, t)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[T].(func(*base.Module, int32))(m, t)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = ao
f:
	if base.F64_ne(d, d) != 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V <= 0 {
		w = 1
		goto e
	}
	A = 0
	u = A
	B = A
	k = p
q:
	if r != 0 {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = *(*int32)(unsafe.Add(a, uint32(W+u)))
	if C == 0 {
		goto s
	}
	v = Fn12523(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if v == 0 {
		goto t
	}
	as = Fn13237(m, v)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[ab].(func(*base.Module, int32))(m, v)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	o = as
g:
	*(*float64)(unsafe.Add(a, uint32(k))) = o
	e = o
u:
	if base.F64_ne(e, e) != 0 {
		goto c
	}
	if q&base.B2i32(l1 != i) != 0 {
		goto v
	}
	if y|q == 0 {
		goto w
	}
	if y&q == 0 {
		goto x
	}
	if base.F64_lt(e, d) == 0 {
		goto c
	}
	f = 1
d:
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[af].(func(*base.Module, int32))(m, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = f
	goto b
y:
	f = 0
	goto d
n:
	am = *(*float64)(unsafe.Add(a, _consts[109]))
	d = am
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j != 0 {
		goto z
	}
A:
	an = *(*float64)(unsafe.Add(a, _consts[109]))
	d = an
	goto f
z:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+132))
	R = *(*int32)(unsafe.Add(a, uint32(j)+128))
	Fn12269(m, Q, 0, R, 12, j+136)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto A
e:
	F = s + 1
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if F < ae {
		r = w
		s = F
		goto m
	}
	goto y
p:
	w = r
	goto e
B:
	w = D
	goto e
r:
	ap = *(*float64)(unsafe.Add(a, uint32(k)))
	e = ap
	goto u
s:
	aq = *(*float64)(unsafe.Add(a, _consts[109]))
	o = aq
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto C
	}
D:
	ar = *(*float64)(unsafe.Add(a, _consts[109]))
	o = ar
	goto g
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l)+132))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+128))
	Fn12269(m, Y, 0, Z, 12, l+136)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto D
c:
	D = 1
	E = B + D
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if E < ad {
		u = u + 4
		B = E
		k = k + 8
		goto q
	}
	goto B
v:
	if base.F64_gt(e, d) == 0 {
		goto c
	}
	f = 1
	goto d
w:
	if base.F64_ge(e, d) == 0 {
		goto c
	}
	f = 1
	goto d
x:
	if l1|l2 != 0 {
		goto c
	}
	if base.F64_le(e, d) == 0 {
		goto c
	}
	f = 1
	goto d
l:
	c = b
	goto b
}
func Fn13298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, ag, d, ah, u, ai, A, aj, B, ak, al, h, C, D, E, F int32
	var G, v, am, H, I, w, J, an, x, n, K, ao, ap, aq, e, L int32
	var N, O, ar, P, Q, as, y, at, o, i, R, z, S, T, U, au int32
	var c, V, j, W, av, X, f, Y, Z, aa, ab, ac, ad, p, aw, q int32
	var ax, ay, az, ae, k, l, aA, aB, af, aC, b, aD, aE, aF, r, aG int32
	var aH, aI, s, aJ, aK, aL, aM, aN int32
	var g int64
	t = 0
	ag = m.G0
	d = ag - 32
	m.G0 = d
	if l0 == t {
		goto d
	}
	if l1 != 2 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u <= 1 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		goto l
	}
m:
	B = u - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = u
	G = B
	v = ak
n:
	am = *(*int32)(unsafe.Add(a, uint32(v+F<<2-8)))
	H = am
	I = v
	w = G
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = H
	J = I + w<<2
	an = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	x = w
	n = an
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		e = x
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if ao == 4 {
		e = x
		goto h
	}
	Fn13289(m, l0, 1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = aq
h:
	if e <= 0 {
		goto q
	}
	L = 1
	N = e - L
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != L {
		goto r
	}
	P = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = O + N<<2
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	y = as
t:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if at != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(y)+24))
	i = *(*int32)(unsafe.Add(a, uint32(n)+24))
	R = 0
	if o == R {
		goto b
	}
	if i == 0 {
		goto b
	}
	z = Fn28022(m, i)
	a = m.M
	if z <= 0 {
		goto u
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S == 0 {
		goto b
	}
	T = 0
	if T < z {
		goto v
	}
	U = T
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = o
	V = S
x:
	if V&255 != au {
		goto i
	}
	if c == i {
		goto y
	}
	j = 0
z:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c+j))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i+j))))
	if W != av {
		goto i
	}
	if j == U-1 {
		goto A
	}
	if W != 0 {
		j = j + 1
		goto z
	}
	f = c
c:
	if f != 0 {
		goto B
	}
	ad = 9357320
C:
	p = Fn12689(m, ad)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if p == 0 {
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if ae == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(ae)+200))
	if k == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 4
	aA = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = p
	aB = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aB - 1
	s = l
g:
	Fn13234(m, l0, s)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
e:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aK, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, aM, n)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
d:
	m.G0 = d + 32
	return
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 8503873
	Fn13230(m, l0, 12, 9315432, d+16)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto d
	}
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8592135
	Fn13230(m, l0, 23, 9315432, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto d
E:
	Fn13289(m, l0, 1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto F
	}
	C = 1
	D = h - C
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == C {
		H = t
		I = E
		w = 0
		goto o
	}
	F = h
	G = D
	v = E
	goto n
l:
	aj = *(*int32)(unsafe.Add(a, uint32(A)))
	if aj != 4 {
		goto E
	}
	goto m
F:
	x = h
	n = t
	goto p
q:
	y = 0
	goto t
r:
	ar = *(*int32)(unsafe.Add(a, uint32(O+e<<2-8)))
	P = ar
	goto s
b:
	f = R
	goto c
u:
	f = o
	goto c
v:
	U = z
	goto w
i:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if X != 0 {
		c = c + 1
		V = X
		goto x
	}
	goto b
y:
	f = c
	goto c
A:
	f = c
	goto c
B:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if Y == 0 {
		goto G
	}
	Z = Fn28022(m, Y)
	a = m.M
	aa = 0
	if aa < Z {
		goto H
	}
	ab = aa
I:
	ac = ab
J:
	ad = ac + f
	goto C
G:
	ac = 0
	goto J
H:
	ab = Z
	goto I
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)+132))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+128))
	Fn12269(m, ax, 0, ay, 12, q+136)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto e
f:
	af = 0
	aC = *(*int32)(unsafe.Add(a, _consts[108]))
	b = m.T0[aC].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if b != 0 {
		goto K
	}
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[aE].(func(*base.Module, int32))(m, p)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		s = af
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(r)+132))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+128))
	Fn12269(m, aG, 0, aH, 12, r+136)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	s = af
	goto g
K:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	s = b
	goto g
}
func Fn13431(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, G, b, H, j, k, I, l, n, J, o, p, K, q, r, L int32
	var s, t, N, u, v, O, w, x, P, y, z, Q, A, B, R, C int32
	var D, S, T, h, i, U, V, E, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, c, F, ar int32
	var as, at, au, g int32
	var d, av, aw, e int64
	f = 0
	if l0 == f {
		g = f
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		g = f
		goto c
	}
	if l0 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2696)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2688)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2680)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2672)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2664)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2656)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2648)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2640)) = d
	av = *(*int64)(unsafe.Add(a, uint32(b)+516))
	*(*int64)(unsafe.Add(a, uint32(l0)+2640)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+524))
	*(*int64)(unsafe.Add(a, uint32(l0)+2648)) = aw
	H = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(l0)+2696)) = H
	j = *(*int32)(unsafe.Add(a, uint32(b)+536))
	if j != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+540))
	if l != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if o != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)+548))
	if q != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if s != 0 {
		goto o
	}
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+556))
	if u != 0 {
		goto q
	}
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+564))
	if w != 0 {
		goto s
	}
t:
	y = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if y != 0 {
		goto u
	}
v:
	A = *(*int32)(unsafe.Add(a, uint32(b)+532))
	if A == 0 {
		goto e
	}
	B = Fn15919(m, A, 8980164, 115)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2656)) = B
	if B != 0 {
		goto e
	}
	h = 786691
	i = 116
f:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8980164, i, 8643015)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 20, h, E, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	Fn15908(m, X, 8980164, 127)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2692))
	Fn15908(m, Z, 8980164, 128)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	Fn14406(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2664))
	Fn14406(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+2668))
	Fn14406(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+2672))
	Fn14406(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	Fn14406(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+2680))
	Fn14406(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+2684))
	Fn14406(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+2688))
	Fn14406(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	c = l0 + 2640
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
d:
	F = 0
w:
	if F == 0 {
		g = f
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	at = m.T0[as].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	g = base.B2i32(at != 0)
c:
	return g
b:
	h = 524291
	i = 112
	goto f
g:
	k = Fn14410(m, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2660)) = k
	if k == 0 {
		goto b
	}
	goto h
a:
	return 0
i:
	n = Fn14410(m, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2664)) = n
	if n == 0 {
		goto b
	}
	goto j
k:
	p = Fn14410(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2668)) = p
	if p == 0 {
		goto b
	}
	goto l
m:
	r = Fn14410(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2672)) = r
	if r == 0 {
		goto b
	}
	goto n
o:
	t = Fn14410(m, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2676)) = t
	if t == 0 {
		goto b
	}
	goto p
q:
	v = Fn14410(m, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2680)) = v
	if v == 0 {
		goto b
	}
	goto r
s:
	x = Fn14410(m, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2688)) = x
	if x == 0 {
		goto b
	}
	goto t
u:
	z = Fn14410(m, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2684)) = z
	if z == 0 {
		goto b
	}
	goto v
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if C == 0 {
		goto x
	}
	D = Fn15919(m, C, 8980164, 119)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2692)) = D
	if D == 0 {
		h = 786691
		i = 120
		goto f
	}
x:
	T = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(l0)+2700)) = T
	F = 1
	goto w
}
func Fn14126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, T, b, e, w, j, U, k, x, V, W, X, Y, f, y, z int32
	var l, Z, aa, n, ab, o, A, B, C, ac, ad, ae, af, D, E, F int32
	var ag, i, ah, g, ai, aj, ak, p, G, H, al, am, an, ao, I, ap int32
	var aq, J, K, L, q, r, h, ar, as, s, N, t, at, O, u, P int32
	var au, av, aw, ax, ay, az, aA, aB, c, Q, R, S, d int32
	_ = aj
	v = 0
	T = m.G0
	b = T - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(v)
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l1&64 != 0 {
		goto g
	}
	f = v
h:
	if l1&128 == 0 {
		goto i
	}
j:
	l = -1
	Z = Fn14125(m, l0, 9274034, 1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		c = l
		goto c
	}
	if l1&512 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l2
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	i = Fn14222(m, b+20, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if i <= 0 {
		c = l
		goto c
	}
	g = Fn15905(m, i, 8974951, 281)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if g == 0 {
		c = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	aj = Fn14222(m, b+20, b+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if l0 == 0 {
		goto l
	}
	p = 0
m:
	G = b + 30
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p+g))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(H)>>4))+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	an = Fn14125(m, l0, b+30, 2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto n
	}
	I = p + 1
	if I != i {
		p = I
		goto m
	}
l:
	Fn15908(m, g, 8974951, 286)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	J = i << 1
	if J < 0 {
		goto d
	}
	c = J | 1
c:
	Q = -1
	if uint32(f^2147483647) < uint32(c) {
		goto o
	}
	R = c + f
p:
	if c < 0 {
		goto q
	}
	S = R
r:
	d = S
b:
	m.G0 = b + 32
	return d
g:
	w = -1
	if e&-9 == 258 {
		goto s
	}
	j = e
t:
	if uint32(j) <= 30 {
		goto u
	}
	k = 9236288
v:
	x = Fn28022(m, k)
	a = m.M
	V = Fn14125(m, l0, k, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		d = w
		goto b
	}
	X = Fn14125(m, l0, 9159778, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		d = w
		goto b
	}
	f = x + 1
	goto h
s:
	j = e & 10
	goto t
u:
	U = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[111])))
	k = U
	goto v
a:
	return 0
d:
	c = -1
	goto c
e:
	h = -1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l1&16 != 0 {
		goto w
	}
	s = r
x:
	N = l1 & 1039
	t = Fn14127(m, ar, as, s, N, b+15, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if t < 0 {
		d = h
		goto b
	}
	if 2147483645-f < t {
		d = h
		goto b
	}
	O = t + f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if u != 0 {
		goto y
	}
	P = O
z:
	if l0 == 0 {
		goto f
	}
	if u != 0 {
		goto A
	}
B:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = Fn14127(m, aw, ax, s, N, 0, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay < 0 {
		d = h
		goto b
	}
	if u == 0 {
		goto f
	}
	aA = Fn14125(m, l0, 9287909, 1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		d = h
		goto b
	}
f:
	d = P
	goto b
C:
	K = int32(*(*int8)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))))
	if e == 12 {
		goto D
	}
	L = K | 8
E:
	q = L
	r = K
	goto e
i:
	y = 9
	z = 1
	if l1&32 != 0 {
		q = y
		r = z
		goto e
	}
	if uint32(e-1) <= 29 {
		goto F
	}
G:
	if l1&256 == 0 {
		q = y
		r = z
		goto e
	}
	goto j
F:
	if int32(1)<<(uint(e)%32)&706998271 == 0 {
		goto C
	}
	goto G
k:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l0 != 0 {
		goto H
	}
I:
	F = n << 1
	if F < 0 {
		goto d
	}
	c = F | 1
	goto c
H:
	if n != 0 {
		goto J
	}
	c = 1
	goto c
K:
	o = ab
	A = n
L:
	B = b + 20
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C&15)+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C)>>4))+uint32(_consts[110]))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ad)
	ae = Fn14125(m, l0, b+20, 2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto d
	}
	D = 1
	E = A - D
	if E != 0 {
		o = o + D
		A = E
		goto L
	}
	goto I
J:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	goto K
n:
	Fn15908(m, g, 8974951, 286)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto d
D:
	L = 1
	goto E
w:
	s = q
	goto x
y:
	P = O + 2
	goto z
A:
	au = Fn14125(m, l0, 9287909, 1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		d = h
		goto b
	}
	goto B
o:
	R = Q
	goto p
q:
	S = Q
	goto r
}
func Fn14601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var d, G, b, j, H, I, q, J, K, L, N, c, r, O, s, k int32
	var t, P, u, Q, R, S, T, v, U, V, W, X, w, Y, x, y int32
	var Z, z, l, aa, ab, n, ac, ad, e, f, ae, af, o, ag, ah, ai int32
	var aj, ak, al, am, A, an, ao, ap, aq, ar, B, C, D, g, as, at int32
	var au, av, aw, E, ax, ay, az, h, i, aA, aB, aC, aD, aE, aF, aG int32
	var p int32
	var aH, aI, F, aJ, aK int64
	_ = aD
	d = 0
	G = m.G0
	b = G - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l6)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if 65 <= uint32(j) {
		goto h
	}
	if l5 < 0 {
		p = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l6)+28))
	L = *(*int32)(unsafe.Add(a, uint32(l6)+24))
	N = m.G0
	c = N - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	r = Fn14188(m, c+4, b+92, 23350508)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = c + 16
	if r <= 0 {
		goto d
	}
	s = b + 172
	k = b + 168
	t = *(*int32)(unsafe.Add(a, uint32(l6)+16))
	if s != 0 {
		goto i
	}
j:
	if k == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if u == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+168))
	switch R + 1 {
	case 0, 6:
		goto l
	default:
	}
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8983432, 198, 8415989)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 46, 199, v, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	Fn15503(m, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15908(m, ax, 8983432, 245)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	Fn15498(m, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
g:
	h = 0
	i = d
b:
	Fn15908(m, i, 8983432, 303)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15911(m, b+16, 64)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	aD = Fn15123(m, aC)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l6)+36))
	Fn15712(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l6)+36)) = 0
	p = h
c:
	m.G0 = b + 176
	return p
h:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8983432, 270, 8607703)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 46, 118, q, q)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		p = d
		goto c
	}
a:
	return 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = -1
	goto e
m:
	n = Fn15497(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn15503(m, l)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	e = b + 96
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8410798
	f = b + 16
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8636847
	af = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	aH = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = aI
	o = b + 16
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 0
	F = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(o))) = F
	ag = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aK
	ah = Fn15499(m, n, b+16, j, b+96)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15908(m, aj, 8983432, 245)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15498(m, n)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ah <= 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	A = 0
	an = Fn15127(m, am, A, b+16, A, l7)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	aq = Fn15131(m, ap, 0, b+12, l4, l5)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto g
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l5) < uint32(C) {
		goto o
	}
	D = l5
p:
	g = Fn15905(m, D, 8983432, 292)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if g != 0 {
		goto q
	}
	E = B
r:
	h = E
	i = 0
	goto b
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	W = Fn16143(m, b+16, 50, V, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W < 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l6)+44))
	if w == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Y
t:
	y = *(*int32)(unsafe.Add(a, uint32(l6)+44))
	if y == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = Z
v:
	l = Fn15501(m, x, b+16, z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if l != 0 {
		goto m
	}
	goto f
s:
	x = 0
	goto t
u:
	z = 0
	goto v
n:
	h = 0
	i = d
	goto b
o:
	D = C
	goto p
q:
	at = *(*int32)(unsafe.Add(a, uint32(l6)+40))
	au = Fn15131(m, at, g, b+12, l4, l5)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		h = B
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	aw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = aw
	E = 1
	goto r
}
func Fn14655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, A, B, C, D, E, F, G, H, I, J, b, n, K, o int32
	var L, N, O, h, P, p, Q, R, S, T, U, V, W, i, X, Y int32
	var Z, aa, e, q, ab, ac, ad, g, ae, af, ag, ah, ai, aj, ak, j int32
	var al, am, an, ao, ap, aq, ar, f, k, as, at, au, r, av, aw, ax int32
	var ay, l, az, c, s, t, aA, aB, u, aC, aD, aE, v, aF, aG, aH int32
	var w, aI, x int32
	var y, aJ, aK int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = Fn15679(m, d, 9134417)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
e:
	D = Fn14657(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return base.B2i32(0 < D)
f:
	F = Fn15679(m, d, 9134332)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto g
	}
h:
	J = m.G0
	b = J - 224
	m.G0 = b
	switch l1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8989147, 287, 8677367)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 46, 125, l, l)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	c = l
b:
	m.G0 = b + 224
	return base.B2i32(0 < c)
a:
	return 0
d:
	B = Fn15679(m, d, 9129200)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto f
	}
	goto e
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto l
	}
m:
	aA = Fn14657(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	return base.B2i32(0 < aA)
g:
	H = Fn15679(m, d, 9040261)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto k
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 80
	q = b + 216
	if q != 0 {
		goto n
	}
o:
	if e == 0 {
		goto c
	}
	ac = Fn16463(m, e, b+220)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto p
	}
	g = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+220))
	switch ae - 1 {
	case 0:
		goto c
	default:
		c = g
		goto b
	case 5:
		goto q
	}
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	K = *(*int32)(unsafe.Add(a, uint32(n)+64))
	o = b + 32
	if o != 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	h = Fn16144(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if h == 912 {
		goto t
	}
	T = Fn15679(m, K, 9040261)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto u
	}
	if h == 6 {
		c = 1
		goto b
	}
	Y = Fn16153(m, h, 0, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = base.B2i32(Y != 0) & base.B2i32(aa == 6)
	goto b
r:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	goto s
t:
	p = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = Fn16384(m, p, n, Q, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = base.B2i32(0 < R)
	goto b
u:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn15027(m, 8989147, 264, 8404374)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 4, 144, i, i)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = i
	goto b
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	goto o
q:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ak == 0 {
		goto v
	}
	f = b + 32
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 128
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8894237
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(k))) = y
	as = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aK
	at = Fn15719(m, e, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		c = g
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if r == 0 {
		c = g
		goto b
	}
	av = Fn14237(m, b+216, b+76, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	c = base.B2i32(av != 0)
	goto b
c:
	af = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ag = Fn16134(m, 6)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn14240(m, af, ag, 5, 0)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
	goto b
p:
	c = 0
	goto b
v:
	j = Fn16383(m, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j == 0 {
		c = g
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+216))
	an = Fn16134(m, 912)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn14240(m, am, an, 16, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		c = 1
		goto b
	}
	Fn14151(m, j)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = 0
	goto b
w:
	u = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 5, l1, l0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if u == -2 {
		goto x
	}
	if u <= 0 {
		goto y
	}
	x = 1
z:
	return x
l:
	t = *(*int32)(unsafe.Add(a, uint32(s)+92))
	if t != 0 {
		goto w
	}
	goto m
x:
	Fn15026(m)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15027(m, 8987065, 284, 8703854)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 46, 125, v, v)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return 0
y:
	Fn15026(m)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn15027(m, 8987065, 288, 8703854)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 46, 111, w, w)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	x = 0
	goto z
}
func Fn15238(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, g9, ha, l, ac, ad, ae, hb, cU, hc, af, v, cV, cW, cX, ag int32
	var cY, cZ, ah, ai, c0, c1, aj, ak, c2, al, am, c3, an, ao, c4, c5 int32
	var c6, c7, c8, c9, da, db, hd, ap, dc, dd, aq, de, ar, as, df, at int32
	var au, dg, av, aw, dh, di, ax, he, hf, dj, hg, h, ay, az, aA, hh int32
	var dk, hi, aB, w, dl, dm, dn, aC, do, dp, aD, aE, dq, dr, aF, aG int32
	var ds, aH, aI, dt, aJ, aK, du, dv, dw, dx, dy, dz, dA, dB, hj, aL int32
	var dC, dD, aM, dE, aN, aO, dF, aP, aQ, dG, aR, aS, dH, dI, aT, hk int32
	var hl, dJ, hm, n, o, aU, aV, aW, hn, dK, ho, aX, x, dL, dM, dN int32
	var aY, dO, dP, aZ, a0, dQ, dR, a1, a2, dS, a3, a4, dT, a5, a6, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, hp, a7, d2, d3, a8, d4, a9, ba, d5 int32
	var bb, bc, d6, bd, be, d7, d8, bf, hq, hr, d9, hs, ht, i, hu, bg int32
	var ea, hv, b, eb, ec, hw, c, hx, ed, p, bh, bi, bj, hy, ee, hz int32
	var bk, y, ef, eg, eh, bl, ei, ej, bm, bn, ek, el, bo, bp, em, bq int32
	var br, en, bs, bt, eo, ep, eq, er, es, et, eu, ev, hA, bu, ew, ex int32
	var bv, ey, bw, bx, ez, by, bz, eA, bA, bB, eB, eC, e, bC, eD, eE int32
	var hB, eF, hC, eG, hD, eH, hE, eI, hF, eJ, hG, eK, hH, eL, hI, eM int32
	var hJ, eN, hK, eO, hL, eP, hM, eQ, hN, eR, hO, eS, hP, eT, hQ, eU int32
	var hR, eV, hS, hT, eW, eX, bD, eY, hU, z, j, hV, bE, bF, bG, hW int32
	var eZ, hX, bH, A, e0, e1, e2, bI, e3, e4, bJ, bK, e5, e6, bL, bM int32
	var e7, bN, bO, e8, bP, bQ, e9, fa, fb, fc, fd, fe, ff, fg, hY, bR int32
	var fh, fi, bS, fj, bT, bU, fk, bV, bW, fl, bX, bY, fm, fn, bZ, hZ int32
	var h0, h1, h2, q, b0, b1, b2, h3, fo, h4, b3, B, fp, fq, fr, b4 int32
	var fs, ft, b5, b6, fu, fv, b7, b8, fw, b9, ca, fx, cb, cc, fy, fz int32
	var fA, fB, fC, fD, fE, fF, h5, cd, fG, fH, ce, fI, cf, cg, fJ, ch int32
	var ci, fK, cj, ck, fL, fM, C, D, cl, fN, fO, fP, h6, h7, cm, fQ int32
	var fR, h8, h9, ia, fS, fT, ib, ic, id, fU, ie, cn, ig, fV, E, F int32
	var co, ih, fW, cp, fX, cq, ii, ij, ik, r, cr, cs, ct, il, fY, im int32
	var cu, G, fZ, f0, f1, cv, f2, f3, cw, cx, f4, f5, cy, cz, f6, cA int32
	var cB, f7, cC, cD, f8, f9, ga, gb, gc, gd, ge, gf, in, cE, gg, gh int32
	var cF, gi, cG, cH, gj, cI, cJ, gk, cK, cL, gl, gm, cM, io, ip, iq int32
	var ir, d, cN, H, is, it, gn, iu, iv, iw, gp, ix, cO, gq, iy, iz int32
	var iA, I, iB int32
	var gr, k, cP, gs, s, gt, t, gu, gv, J, gw, gx, K, gy, gz, L int64
	var gA, gB, N, gC, gD, O, gE, gF, P, gG, gH, Q, gI, gJ, R, gK int64
	var gL, S, gM, gN, T, gO, gP, U, gQ, gR, V, gS, gT, W, gU, gV int64
	var X, gW, gX, cQ, gY, f, cR, u, gZ, g0, g1, Y, cS, g2, g3, g4 int64
	var Z, g5, aa, g6, g7, ab, g8, cT, iC int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ
	_, _, _ = hR, hS, hT
	g = 0
	g9 = m.G0
	m.G0 = g9 - 32
	ha = m.G0
	if ha < g {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ae = ad - 1
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if hb&4 != 0 {
		goto s
	}
	if ad == 0 {
		goto t
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l)))
	ap = *(*int32)(unsafe.Add(a, uint32(hd+ae<<2)))
	dc = 0
	dd = 16
	aq = int32(uint32(ap) >> (uint(dd) % 32))
	if aq != 0 {
		goto u
	}
	de = dc
v:
	if aq != 0 {
		goto w
	}
	ar = ap
x:
	as = int32(uint32(ar) >> 8)
	if as != 0 {
		goto y
	}
	df = 0
z:
	if as != 0 {
		goto A
	}
	at = ar
B:
	au = int32(uint32(at) >> 4)
	if au != 0 {
		goto C
	}
	dg = 0
D:
	if au != 0 {
		goto E
	}
	av = at
F:
	aw = int32(uint32(av) >> 2)
	if aw != 0 {
		goto G
	}
	dh = 0
H:
	if aw != 0 {
		goto I
	}
	di = av
J:
	ax = ae<<5 | base.B2i32(ap != dc) | de | df | dg | dh + base.B2i32(1 < uint32(di))
f:
	if 10001 <= ax {
		goto K
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto g
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = az - 1
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if hh&4 != 0 {
		goto L
	}
	if az == 0 {
		goto M
	}
	hj = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(hj+aA<<2)))
	dC = 0
	dD = 16
	aM = int32(uint32(aL) >> (uint(dD) % 32))
	if aM != 0 {
		goto N
	}
	dE = dC
O:
	if aM != 0 {
		goto P
	}
	aN = aL
Q:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto R
	}
	dF = 0
S:
	if aO != 0 {
		goto T
	}
	aP = aN
U:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto V
	}
	dG = 0
W:
	if aQ != 0 {
		goto X
	}
	aR = aP
Y:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto Z
	}
	dH = 0
aa:
	if aS != 0 {
		goto ab
	}
	dI = aR
ac:
	aT = aA<<5 | base.B2i32(aL != dC) | dE | dF | dG | dH + base.B2i32(1 < uint32(dI))
h:
	if aT < 10001 {
		goto g
	}
	Fn15026(m)
	a = m.M
	hk = m.ExcPending
	if hk != 0 {
		goto a
	}
	Fn15027(m, 8974406, 283, 8407417)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	dJ = 0
	Fn15028(m, 5, 130, dJ, dJ)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	I = 0
d:
	iB = m.G0
	m.G0 = iB + 32
	return I
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < cU {
		goto ad
	}
	da = ac
ae:
	if ad != 0 {
		goto af
	}
	db = 0
ag:
	ax = db
	goto f
ad:
	hc = *(*int32)(unsafe.Add(a, uint32(l)))
	af = hc
	v = ae
	cV = ac
	cW = cU
	cX = ac
ah:
	if v != 0 {
		goto ai
	}
	ag = -1
aj:
	cY = 0
	cZ = 16
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	ai = int32(uint32(ah) >> (uint(cZ) % 32))
	if ai != 0 {
		goto ak
	}
	c0 = cY
al:
	c1 = 0
	if ai != 0 {
		goto am
	}
	aj = ah
an:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto ao
	}
	c2 = c1
ap:
	if ak != 0 {
		goto aq
	}
	al = aj
ar:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto as
	}
	c3 = 0
at:
	if am != 0 {
		goto au
	}
	an = al
av:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto aw
	}
	c4 = 0
ax:
	if ao != 0 {
		goto ay
	}
	c5 = an
az:
	if v != 0 {
		goto aA
	}
	c6 = c0 | base.B2i32(ah != c1) | c2 | c3 | c4 + base.B2i32(1 < uint32(c5))
aB:
	c7 = (ag^-1)&32 + cV + c6
	c8 = 1
	c9 = cW - c8
	if c9 != 0 {
		af = af + 4
		v = v - c8
		cV = c7
		cW = c9
		cX = ag
		goto ah
	}
	da = c7
	goto ae
ai:
	ag = cX
	goto aj
ak:
	c0 = cZ
	goto al
am:
	aj = ai
	goto an
ao:
	c2 = 8
	goto ap
aq:
	al = ak
	goto ar
as:
	c3 = 4
	goto at
au:
	an = am
	goto av
aw:
	c4 = 2
	goto ax
ay:
	c5 = ao
	goto az
aA:
	c6 = cY
	goto aB
af:
	db = da
	goto ag
t:
	ax = 0
	goto f
u:
	de = dd
	goto v
w:
	ar = aq
	goto x
y:
	df = 8
	goto z
A:
	at = as
	goto B
C:
	dg = 4
	goto D
E:
	av = au
	goto F
G:
	dh = 2
	goto H
I:
	di = aw
	goto J
K:
	Fn15026(m)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	Fn15027(m, 8974406, 277, 8407417)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	dj = 0
	Fn15028(m, 5, 103, dj, dj)
	a = m.M
	hg = m.ExcPending
	if hg == 0 {
		I = 0
		goto d
	}
a:
	return 0
g:
	n = l0 + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aW = aV - 1
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if hn&4 != 0 {
		goto aC
	}
	if aV == 0 {
		goto aD
	}
	hp = *(*int32)(unsafe.Add(a, uint32(o)))
	a7 = *(*int32)(unsafe.Add(a, uint32(hp+aW<<2)))
	d2 = 0
	d3 = 16
	a8 = int32(uint32(a7) >> (uint(d3) % 32))
	if a8 != 0 {
		goto aE
	}
	d4 = d2
aF:
	if a8 != 0 {
		goto aG
	}
	a9 = a7
aH:
	ba = int32(uint32(a9) >> 8)
	if ba != 0 {
		goto aI
	}
	d5 = 0
aJ:
	if ba != 0 {
		goto aK
	}
	bb = a9
aL:
	bc = int32(uint32(bb) >> 4)
	if bc != 0 {
		goto aM
	}
	d6 = 0
aN:
	if bc != 0 {
		goto aO
	}
	bd = bb
aP:
	be = int32(uint32(bd) >> 2)
	if be != 0 {
		goto aQ
	}
	d7 = 0
aR:
	if be != 0 {
		goto aS
	}
	d8 = bd
aT:
	bf = aW<<5 | base.B2i32(a7 != d2) | d4 | d5 | d6 | d7 + base.B2i32(1 < uint32(d8))
i:
	if bf <= 511 {
		goto aU
	}
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	i = Fn14379(m, ht)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	if i == 0 {
		cN = g
		H = g
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if bg == 0 {
		goto aV
	}
	b = bg
aW:
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if eb != 0 {
		c = eb
		goto k
	}
	ec = Fn14407(m)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	if ec != 0 {
		c = ec
		goto k
	}
	d = 0
b:
	cN = b
	H = d
j:
	Fn15026(m)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	Fn15027(m, 8974406, 380, 8407417)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	gn = 0
	Fn15028(m, 5, 524291, gn, gn)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if iv != H {
		goto aX
	}
aY:
	cO = cN
	gq = g
aZ:
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if iy != cO {
		goto a0
	}
l:
	Fn14383(m, i)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	I = gq
	goto d
L:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < dk {
		goto a1
	}
	dA = ay
a2:
	if az != 0 {
		goto a3
	}
	dB = 0
a4:
	aT = dB
	goto h
a1:
	hi = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = hi
	w = aA
	dl = ay
	dm = dk
	dn = ay
a5:
	if w != 0 {
		goto a6
	}
	aC = -1
a7:
	do = 0
	dp = 16
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	aE = int32(uint32(aD) >> (uint(dp) % 32))
	if aE != 0 {
		goto a8
	}
	dq = do
a9:
	dr = 0
	if aE != 0 {
		goto ba
	}
	aF = aD
bb:
	aG = int32(uint32(aF) >> 8)
	if aG != 0 {
		goto bc
	}
	ds = dr
bd:
	if aG != 0 {
		goto be
	}
	aH = aF
bf:
	aI = int32(uint32(aH) >> 4)
	if aI != 0 {
		goto bg
	}
	dt = 0
bh:
	if aI != 0 {
		goto bi
	}
	aJ = aH
bj:
	aK = int32(uint32(aJ) >> 2)
	if aK != 0 {
		goto bk
	}
	du = 0
bl:
	if aK != 0 {
		goto bm
	}
	dv = aJ
bn:
	if w != 0 {
		goto bo
	}
	dw = dq | base.B2i32(aD != dr) | ds | dt | du + base.B2i32(1 < uint32(dv))
bp:
	dx = (aC^-1)&32 + dl + dw
	dy = 1
	dz = dm - dy
	if dz != 0 {
		aB = aB + 4
		w = w - dy
		dl = dx
		dm = dz
		dn = aC
		goto a5
	}
	dA = dx
	goto a2
a6:
	aC = dn
	goto a7
a8:
	dq = dp
	goto a9
ba:
	aF = aE
	goto bb
bc:
	ds = 8
	goto bd
be:
	aH = aG
	goto bf
bg:
	dt = 4
	goto bh
bi:
	aJ = aI
	goto bj
bk:
	du = 2
	goto bl
bm:
	dv = aK
	goto bn
bo:
	dw = do
	goto bp
a3:
	dB = dA
	goto a4
M:
	aT = 0
	goto h
N:
	dE = dD
	goto O
P:
	aN = aM
	goto Q
R:
	dF = 8
	goto S
T:
	aP = aO
	goto U
V:
	dG = 4
	goto W
X:
	aR = aQ
	goto Y
Z:
	dH = 2
	goto aa
ab:
	dI = aS
	goto ac
aC:
	dK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 0 < dK {
		goto bq
	}
	d0 = aU
br:
	if aV != 0 {
		goto bs
	}
	d1 = 0
bt:
	bf = d1
	goto i
bq:
	ho = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = ho
	x = aW
	dL = aU
	dM = dK
	dN = aU
bu:
	if x != 0 {
		goto bv
	}
	aY = -1
bw:
	dO = 0
	dP = 16
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	a0 = int32(uint32(aZ) >> (uint(dP) % 32))
	if a0 != 0 {
		goto bx
	}
	dQ = dO
by:
	dR = 0
	if a0 != 0 {
		goto bz
	}
	a1 = aZ
bA:
	a2 = int32(uint32(a1) >> 8)
	if a2 != 0 {
		goto bB
	}
	dS = dR
bC:
	if a2 != 0 {
		goto bD
	}
	a3 = a1
bE:
	a4 = int32(uint32(a3) >> 4)
	if a4 != 0 {
		goto bF
	}
	dT = 0
bG:
	if a4 != 0 {
		goto bH
	}
	a5 = a3
bI:
	a6 = int32(uint32(a5) >> 2)
	if a6 != 0 {
		goto bJ
	}
	dU = 0
bK:
	if a6 != 0 {
		goto bL
	}
	dV = a5
bM:
	if x != 0 {
		goto bN
	}
	dW = dQ | base.B2i32(aZ != dR) | dS | dT | dU + base.B2i32(1 < uint32(dV))
bO:
	dX = (aY^-1)&32 + dL + dW
	dY = 1
	dZ = dM - dY
	if dZ != 0 {
		aX = aX + 4
		x = x - dY
		dL = dX
		dM = dZ
		dN = aY
		goto bu
	}
	d0 = dX
	goto br
bv:
	aY = dN
	goto bw
bx:
	dQ = dP
	goto by
bz:
	a1 = a0
	goto bA
bB:
	dS = 8
	goto bC
bD:
	a3 = a2
	goto bE
bF:
	dT = 4
	goto bG
bH:
	a5 = a4
	goto bI
bJ:
	dU = 2
	goto bK
bL:
	dV = a6
	goto bM
bN:
	dW = dO
	goto bO
bs:
	d1 = d0
	goto bt
aD:
	bf = 0
	goto i
aE:
	d4 = d3
	goto aF
aG:
	a9 = a8
	goto aH
aI:
	d5 = 8
	goto aJ
aK:
	bb = ba
	goto aL
aM:
	d6 = 4
	goto aN
aO:
	bd = bc
	goto aP
aQ:
	d7 = 2
	goto aR
aS:
	d8 = be
	goto aT
aU:
	Fn15026(m)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	Fn15027(m, 8974406, 288, 8407417)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	d9 = 0
	Fn15028(m, 5, 126, d9, d9)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	I = 0
	goto d
bP:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	gp = 1
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = ix + gp
	cO = b
	gq = gp
	goto aZ
aV:
	ea = Fn14408(m)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	if ea == 0 {
		cN = g
		H = g
		goto j
	}
	b = ea
	goto aW
k:
	if bg != 0 {
		goto c
	}
	if l0 == 0 {
		goto bQ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ed = hx
bR:
	if ed != 0 {
		goto bS
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h2 == 0 {
		goto bT
	}
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ij = Fn15777(m, ii, n, 1, 0)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	if ij == 0 {
		d = c
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cr = 0
	cs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ct = cs - 1
	il = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if il&4 != 0 {
		goto bU
	}
	if cs == 0 {
		goto bV
	}
	in = *(*int32)(unsafe.Add(a, uint32(r)))
	cE = *(*int32)(unsafe.Add(a, uint32(in+ct<<2)))
	gg = 0
	gh = 16
	cF = int32(uint32(cE) >> (uint(gh) % 32))
	if cF != 0 {
		goto bW
	}
	gi = gg
bX:
	if cF != 0 {
		goto bY
	}
	cG = cE
bZ:
	cH = int32(uint32(cG) >> 8)
	if cH != 0 {
		goto b0
	}
	gj = 0
b1:
	if cH != 0 {
		goto b2
	}
	cI = cG
b3:
	cJ = int32(uint32(cI) >> 4)
	if cJ != 0 {
		goto b4
	}
	gk = 0
b5:
	if cJ != 0 {
		goto b6
	}
	cK = cI
b7:
	cL = int32(uint32(cK) >> 2)
	if cL != 0 {
		goto b8
	}
	gl = 0
b9:
	if cL != 0 {
		goto ca
	}
	gm = cK
cb:
	cM = ct<<5 | base.B2i32(cE != gg) | gi | gj | gk | gl + base.B2i32(1 < uint32(gm))
m:
	io = Fn15752(m, i, n, cM, 80, b)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	if io == 0 {
		d = c
		goto b
	}
c:
	iq = Fn15235(m, i, l0, b, c)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	if iq != 0 {
		goto bP
	}
	d = c
	goto b
bQ:
	ed = 0
	goto bR
bS:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = 0
	bi = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bj = bi - 1
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if hy&4 != 0 {
		goto cc
	}
	if bi == 0 {
		goto cd
	}
	hA = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(hA+bj<<2)))
	ew = 0
	ex = 16
	bv = int32(uint32(bu) >> (uint(ex) % 32))
	if bv != 0 {
		goto ce
	}
	ey = ew
cf:
	if bv != 0 {
		goto cg
	}
	bw = bu
ch:
	bx = int32(uint32(bw) >> 8)
	if bx != 0 {
		goto ci
	}
	ez = 0
cj:
	if bx != 0 {
		goto ck
	}
	by = bw
cl:
	bz = int32(uint32(by) >> 4)
	if bz != 0 {
		goto cm
	}
	eA = 0
cn:
	if bz != 0 {
		goto co
	}
	bA = by
cp:
	bB = int32(uint32(bA) >> 2)
	if bB != 0 {
		goto cq
	}
	eB = 0
cr:
	if bB != 0 {
		goto cs
	}
	eC = bA
ct:
	e = bj<<5 | base.B2i32(bu != ew) | ey | ez | eA | eB + base.B2i32(1 < uint32(eC))
n:
	bC = base.I32_rotl(e-2048, int32(23))
	if base.B2i32(uint32(bC) <= 26)&(int32(base.Ui32(int32(67115285))>>(uint(bC)%32))&1) == 0 {
		goto cu
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(bC<<1)+uint32(_consts[113]))))
	z = hU
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j == 0 {
		d = c
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bG = bF - 1
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if hW&4 != 0 {
		goto cv
	}
	if bF == 0 {
		goto cw
	}
	hY = *(*int32)(unsafe.Add(a, uint32(j)))
	bR = *(*int32)(unsafe.Add(a, uint32(hY+bG<<2)))
	fh = 0
	fi = 16
	bS = int32(uint32(bR) >> (uint(fi) % 32))
	if bS != 0 {
		goto cx
	}
	fj = fh
cy:
	if bS != 0 {
		goto cz
	}
	bT = bR
cA:
	bU = int32(uint32(bT) >> 8)
	if bU != 0 {
		goto cB
	}
	fk = 0
cC:
	if bU != 0 {
		goto cD
	}
	bV = bT
cE:
	bW = int32(uint32(bV) >> 4)
	if bW != 0 {
		goto cF
	}
	fl = 0
cG:
	if bW != 0 {
		goto cH
	}
	bX = bV
cI:
	bY = int32(uint32(bX) >> 2)
	if bY != 0 {
		goto cJ
	}
	fm = 0
cK:
	if bY != 0 {
		goto cL
	}
	fn = bX
cM:
	bZ = bG<<5 | base.B2i32(bR != fh) | fj | fk | fl | fm + base.B2i32(1 < uint32(fn))
o:
	if bZ < hV {
		d = c
		goto b
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	h0 = Fn15752(m, i, n, hZ, z&65535, b)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	if h0 != 0 {
		goto c
	}
	d = c
	goto b
cc:
	ee = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 0 < ee {
		goto cN
	}
	eu = bh
cO:
	if bi != 0 {
		goto cP
	}
	ev = 0
cQ:
	e = ev
	goto n
cN:
	hz = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = hz
	y = bj
	ef = bh
	eg = ee
	eh = bh
cR:
	if y != 0 {
		goto cS
	}
	bl = -1
cT:
	ei = 0
	ej = 16
	bm = *(*int32)(unsafe.Add(a, uint32(bk)))
	bn = int32(uint32(bm) >> (uint(ej) % 32))
	if bn != 0 {
		goto cU
	}
	ek = ei
cV:
	el = 0
	if bn != 0 {
		goto cW
	}
	bo = bm
cX:
	bp = int32(uint32(bo) >> 8)
	if bp != 0 {
		goto cY
	}
	em = el
cZ:
	if bp != 0 {
		goto c0
	}
	bq = bo
c1:
	br = int32(uint32(bq) >> 4)
	if br != 0 {
		goto c2
	}
	en = 0
c3:
	if br != 0 {
		goto c4
	}
	bs = bq
c5:
	bt = int32(uint32(bs) >> 2)
	if bt != 0 {
		goto c6
	}
	eo = 0
c7:
	if bt != 0 {
		goto c8
	}
	ep = bs
c9:
	if y != 0 {
		goto da
	}
	eq = ek | base.B2i32(bm != el) | em | en | eo + base.B2i32(1 < uint32(ep))
db:
	er = (bl^-1)&32 + ef + eq
	es = 1
	et = eg - es
	if et != 0 {
		bk = bk + 4
		y = y - es
		ef = er
		eg = et
		eh = bl
		goto cR
	}
	eu = er
	goto cO
cS:
	bl = eh
	goto cT
cU:
	ek = ej
	goto cV
cW:
	bo = bn
	goto cX
cY:
	em = 8
	goto cZ
c0:
	bq = bp
	goto c1
c2:
	en = 4
	goto c3
c4:
	bs = br
	goto c5
c6:
	eo = 2
	goto c7
c8:
	ep = bt
	goto c9
da:
	eq = ei
	goto db
cP:
	ev = eu
	goto cQ
cd:
	e = 0
	goto n
ce:
	ey = ex
	goto cf
cg:
	bw = bv
	goto ch
ci:
	ez = 8
	goto cj
ck:
	by = bx
	goto cl
cm:
	eA = 4
	goto cn
co:
	bA = bz
	goto cp
cq:
	eB = 2
	goto cr
cs:
	eC = bB
	goto ct
cu:
	if 687736 < e {
		z = 1200
		goto e
	}
	if e < 8 {
		z = 0
		goto e
	}
	gr = base.I64_extend_i32_u(e) * 181704
	k = gr
	eD = 0
dc:
	eE = eD + 262144
	cP = int64(uint64(k) >> 1)
	if 1048575 < uint64(k) {
		k = cP
		eD = eE
		goto dc
	}
	hB = base.B2i32(741455 < uint64(k))
	if 741455 < uint64(k) {
		goto dd
	}
	eF = 0
de:
	if 741455 < uint64(k) {
		goto df
	}
	gs = 18
dg:
	s = int64(uint64(cP*cP) >> (uint(gs) % 64))
	hC = base.B2i32(370727 < uint64(s))
	if 370727 < uint64(s) {
		goto dh
	}
	eG = 0
di:
	if 370727 < uint64(s) {
		goto dj
	}
	gt = 18
dk:
	t = int64(uint64(s*s) >> (uint(gt) % 64))
	hD = base.B2i32(370727 < uint64(t))
	if 370727 < uint64(t) {
		goto dl
	}
	eH = 0
dm:
	if 370727 < uint64(t) {
		goto dn
	}
	gu = 18
do:
	gv = int64(uint64(t*t) >> (uint(gu) % 64))
	J = gv * gv
	hE = base.B2i32(137438953471 < uint64(J))
	if 137438953471 < uint64(J) {
		goto dp
	}
	eI = 0
dq:
	if 137438953471 < uint64(J) {
		goto dr
	}
	gw = 18
ds:
	gx = int64(uint64(J) >> (uint(gw) % 64))
	K = gx * gx
	hF = base.B2i32(137438953471 < uint64(K))
	if 137438953471 < uint64(K) {
		goto dt
	}
	eJ = 0
du:
	if 137438953471 < uint64(K) {
		goto dv
	}
	gy = 18
dw:
	gz = int64(uint64(K) >> (uint(gy) % 64))
	L = gz * gz
	hG = base.B2i32(137438953471 < uint64(L))
	if 137438953471 < uint64(L) {
		goto dx
	}
	eK = 0
dy:
	if 137438953471 < uint64(L) {
		goto dz
	}
	gA = 18
dA:
	gB = int64(uint64(L) >> (uint(gA) % 64))
	N = gB * gB
	hH = base.B2i32(137438953471 < uint64(N))
	if 137438953471 < uint64(N) {
		goto dB
	}
	eL = 0
dC:
	if 137438953471 < uint64(N) {
		goto dD
	}
	gC = 18
dE:
	gD = int64(uint64(N) >> (uint(gC) % 64))
	O = gD * gD
	hI = base.B2i32(137438953471 < uint64(O))
	if 137438953471 < uint64(O) {
		goto dF
	}
	eM = 0
dG:
	if 137438953471 < uint64(O) {
		goto dH
	}
	gE = 18
dI:
	gF = int64(uint64(O) >> (uint(gE) % 64))
	P = gF * gF
	hJ = base.B2i32(137438953471 < uint64(P))
	if 137438953471 < uint64(P) {
		goto dJ
	}
	eN = 0
dK:
	if 137438953471 < uint64(P) {
		goto dL
	}
	gG = 18
dM:
	gH = int64(uint64(P) >> (uint(gG) % 64))
	Q = gH * gH
	hK = base.B2i32(137438953471 < uint64(Q))
	if 137438953471 < uint64(Q) {
		goto dN
	}
	eO = 0
dO:
	if 137438953471 < uint64(Q) {
		goto dP
	}
	gI = 18
dQ:
	gJ = int64(uint64(Q) >> (uint(gI) % 64))
	R = gJ * gJ
	hL = base.B2i32(137438953471 < uint64(R))
	if 137438953471 < uint64(R) {
		goto dR
	}
	eP = 0
dS:
	if 137438953471 < uint64(R) {
		goto dT
	}
	gK = 18
dU:
	gL = int64(uint64(R) >> (uint(gK) % 64))
	S = gL * gL
	hM = base.B2i32(137438953471 < uint64(S))
	if 137438953471 < uint64(S) {
		goto dV
	}
	eQ = 0
dW:
	if 137438953471 < uint64(S) {
		goto dX
	}
	gM = 18
dY:
	gN = int64(uint64(S) >> (uint(gM) % 64))
	T = gN * gN
	hN = base.B2i32(137438953471 < uint64(T))
	if 137438953471 < uint64(T) {
		goto dZ
	}
	eR = 0
d0:
	if 137438953471 < uint64(T) {
		goto d1
	}
	gO = 18
d2:
	gP = int64(uint64(T) >> (uint(gO) % 64))
	U = gP * gP
	hO = base.B2i32(137438953471 < uint64(U))
	if 137438953471 < uint64(U) {
		goto d3
	}
	eS = 0
d4:
	if 137438953471 < uint64(U) {
		goto d5
	}
	gQ = 18
d6:
	gR = int64(uint64(U) >> (uint(gQ) % 64))
	V = gR * gR
	hP = base.B2i32(137438953471 < uint64(V))
	if 137438953471 < uint64(V) {
		goto d7
	}
	eT = 0
d8:
	if 137438953471 < uint64(V) {
		goto d9
	}
	gS = 18
ea:
	gT = int64(uint64(V) >> (uint(gS) % 64))
	W = gT * gT
	hQ = base.B2i32(137438953471 < uint64(W))
	if 137438953471 < uint64(W) {
		goto eb
	}
	eU = 0
ec:
	if 137438953471 < uint64(W) {
		goto ed
	}
	gU = 18
ee:
	gV = int64(uint64(W) >> (uint(gU) % 64))
	X = gV * gV
	hR = base.B2i32(137438953471 < uint64(X))
	if 137438953471 < uint64(X) {
		goto ef
	}
	eV = 0
eg:
	if 137438953471 < uint64(X) {
		goto eh
	}
	gW = 18
ei:
	gX = int64(uint64(X) >> (uint(gW) % 64))
	cQ = 18
	gY = base.I64_div_u_s(base.I64_extend_i32_u(eE|(eF|eG|eH|eI|eJ|eK)+eL+eM+eN+eO+eP+eQ+eR+eS+eT+eU+eV+base.B2i32(137438953471 < uint64(gX*gX)))<<(uint(cQ)%64), int64(378193))
	f = 63
	cR = 0
	u = int64(uint64(int64(uint64(gY*gr)>>(uint(cQ)%64))*gY) >> (uint(cQ) % 64))
ej:
	gZ = 1
	g0 = cR << (uint(gZ) % 64)
	g1 = g0 | gZ
	Y = cR * g1 * 6
	hS = base.B2i32(uint64(Y) < uint64(int64(uint64(u)>>(uint(f)%64))))
	if uint64(Y) < uint64(int64(uint64(u)>>(uint(f)%64))) {
		goto ek
	}
	cS = g0
el:
	g2 = 1
	g3 = cS << (uint(g2) % 64)
	g4 = g3 | g2
	Z = cS * g4 * 6
	g5 = -1
	aa = f - 3
	g6 = 0
	if uint64(Y) < uint64(int64(uint64(u)>>(uint(f)%64))) {
		goto em
	}
	g7 = g6
en:
	ab = g7 + u
	hT = base.B2i32(uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))))
	if uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))) {
		goto eo
	}
	g8 = g6
ep:
	if uint64(Z) < uint64(int64(uint64(ab)>>(uint(aa)%64))) {
		goto eq
	}
	cT = g3
er:
	if 5 < f {
		f = f - 6
		cR = cT
		u = g8 + ab
		goto ej
	}
	iC = base.I64_div_u_s(int64(uint64(cT*2064801792)>>18)-1229455, int64(181704))
	eW = (base.I32_wrap_i64(iC) + 4) & 65528
	if uint32(e) < 15361 {
		goto es
	}
	eX = 1200
et:
	if uint32(e) < 7681 {
		goto eu
	}
	bD = eX
ev:
	if uint32(eW) < uint32(bD) {
		goto ew
	}
	eY = bD
ex:
	z = eY
	goto e
dd:
	eF = 131072
	goto de
df:
	gs = 19
	goto dg
dh:
	eG = 65536
	goto di
dj:
	gt = 19
	goto dk
dl:
	eH = 32768
	goto dm
dn:
	gu = 19
	goto do
dp:
	eI = 16384
	goto dq
dr:
	gw = 19
	goto ds
dt:
	eJ = 8192
	goto du
dv:
	gy = 19
	goto dw
dx:
	eK = 4096
	goto dy
dz:
	gA = 19
	goto dA
dB:
	eL = 2048
	goto dC
dD:
	gC = 19
	goto dE
dF:
	eM = 1024
	goto dG
dH:
	gE = 19
	goto dI
dJ:
	eN = 512
	goto dK
dL:
	gG = 19
	goto dM
dN:
	eO = 256
	goto dO
dP:
	gI = 19
	goto dQ
dR:
	eP = 128
	goto dS
dT:
	gK = 19
	goto dU
dV:
	eQ = 64
	goto dW
dX:
	gM = 19
	goto dY
dZ:
	eR = 32
	goto d0
d1:
	gO = 19
	goto d2
d3:
	eS = 16
	goto d4
d5:
	gQ = 19
	goto d6
d7:
	eT = 8
	goto d8
d9:
	gS = 19
	goto ea
eb:
	eU = 4
	goto ec
ed:
	gU = 19
	goto ee
ef:
	eV = 2
	goto eg
eh:
	gW = 19
	goto ei
ek:
	cS = g1
	goto el
em:
	g7 = (Y ^ g5) << (uint(f) % 64)
	goto en
eo:
	g8 = (Z ^ g5) << (uint(aa) % 64)
	goto ep
eq:
	cT = g4
	goto er
es:
	eX = 256
	goto et
eu:
	bD = 192
	goto ev
ew:
	eY = eW
	goto ex
cv:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 0 < eZ {
		goto ey
	}
	ff = bE
ez:
	if bF != 0 {
		goto eA
	}
	fg = 0
eB:
	bZ = fg
	goto o
ey:
	hX = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = hX
	A = bG
	e0 = bE
	e1 = eZ
	e2 = bE
eC:
	if A != 0 {
		goto eD
	}
	bI = -1
eE:
	e3 = 0
	e4 = 16
	bJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	bK = int32(uint32(bJ) >> (uint(e4) % 32))
	if bK != 0 {
		goto eF
	}
	e5 = e3
eG:
	e6 = 0
	if bK != 0 {
		goto eH
	}
	bL = bJ
eI:
	bM = int32(uint32(bL) >> 8)
	if bM != 0 {
		goto eJ
	}
	e7 = e6
eK:
	if bM != 0 {
		goto eL
	}
	bN = bL
eM:
	bO = int32(uint32(bN) >> 4)
	if bO != 0 {
		goto eN
	}
	e8 = 0
eO:
	if bO != 0 {
		goto eP
	}
	bP = bN
eQ:
	bQ = int32(uint32(bP) >> 2)
	if bQ != 0 {
		goto eR
	}
	e9 = 0
eS:
	if bQ != 0 {
		goto eT
	}
	fa = bP
eU:
	if A != 0 {
		goto eV
	}
	fb = e5 | base.B2i32(bJ != e6) | e7 | e8 | e9 + base.B2i32(1 < uint32(fa))
eW:
	fc = (bI^-1)&32 + e0 + fb
	fd = 1
	fe = e1 - fd
	if fe != 0 {
		bH = bH + 4
		A = A - fd
		e0 = fc
		e1 = fe
		e2 = bI
		goto eC
	}
	ff = fc
	goto ez
eD:
	bI = e2
	goto eE
eF:
	e5 = e4
	goto eG
eH:
	bL = bK
	goto eI
eJ:
	e7 = 8
	goto eK
eL:
	bN = bM
	goto eM
eN:
	e8 = 4
	goto eO
eP:
	bP = bO
	goto eQ
eR:
	e9 = 2
	goto eS
eT:
	fa = bQ
	goto eU
eV:
	fb = e3
	goto eW
eA:
	fg = ff
	goto eB
cw:
	bZ = 0
	goto o
cx:
	fj = fi
	goto cy
cz:
	bT = bS
	goto cA
cB:
	fk = 8
	goto cC
cD:
	bV = bU
	goto cE
cF:
	fl = 4
	goto cG
cH:
	bX = bW
	goto cI
cJ:
	fm = 2
	goto cK
cL:
	fn = bY
	goto cM
bT:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = b1 - 1
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if h3&4 != 0 {
		goto eX
	}
	if b1 == 0 {
		goto eY
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(q)))
	cd = *(*int32)(unsafe.Add(a, uint32(h5+b2<<2)))
	fG = 0
	fH = 16
	ce = int32(uint32(cd) >> (uint(fH) % 32))
	if ce != 0 {
		goto eZ
	}
	fI = fG
e0:
	if ce != 0 {
		goto e1
	}
	cf = cd
e2:
	cg = int32(uint32(cf) >> 8)
	if cg != 0 {
		goto e3
	}
	fJ = 0
e4:
	if cg != 0 {
		goto e5
	}
	ch = cf
e6:
	ci = int32(uint32(ch) >> 4)
	if ci != 0 {
		goto e7
	}
	fK = 0
e8:
	if ci != 0 {
		goto e9
	}
	cj = ch
fa:
	ck = int32(uint32(cj) >> 2)
	if ck != 0 {
		goto fb
	}
	fL = 0
fc:
	if ck != 0 {
		goto fd
	}
	fM = cj
fe:
	C = b2<<5 | base.B2i32(cd != fG) | fI | fJ | fK | fL + base.B2i32(1 < uint32(fM))
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if C <= D {
		d = c
		goto b
	}
	cl = C - 2
	if D < cl {
		goto ff
	}
	fN = cl
fg:
	if D != 0 {
		goto fh
	}
	fO = cl
fi:
	fP = 0
	h6 = Fn14747(m, b, fO, fP, fP, i)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	if h6 == 0 {
		d = c
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fQ = 2
	fR = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if fR == 1 {
		goto fj
	}
fk:
	fS = base.B2i32(fQ|fR == 0)
fl:
	if fS == 0 {
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(n)))
	ib = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	if ib <= 0 {
		fU = 0
		goto fm
	}
	ic = *(*int32)(unsafe.Add(a, uint32(fT)))
	id = *(*int32)(unsafe.Add(a, uint32(ic+0)))
	fU = int32(uint32(id)>>2) & 1
fm:
	if fU != 0 {
		goto c
	}
	ie = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ie <= 0 {
		cq = g
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b)))
	ig = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ig & -2
	fV = 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < E {
		goto fn
	}
	fX = E
fo:
	if fX != 0 {
		cq = fV
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	cq = fV
q:
	if cq != 0 {
		goto c
	}
	d = c
	goto b
eX:
	fo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 0 < fo {
		goto fp
	}
	fE = b0
fq:
	if b1 != 0 {
		goto fr
	}
	fF = 0
fs:
	C = fF
	goto p
fp:
	h4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b3 = h4
	B = b2
	fp = b0
	fq = fo
	fr = b0
ft:
	if B != 0 {
		goto fu
	}
	b4 = -1
fv:
	fs = 0
	ft = 16
	b5 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b6 = int32(uint32(b5) >> (uint(ft) % 32))
	if b6 != 0 {
		goto fw
	}
	fu = fs
fx:
	fv = 0
	if b6 != 0 {
		goto fy
	}
	b7 = b5
fz:
	b8 = int32(uint32(b7) >> 8)
	if b8 != 0 {
		goto fA
	}
	fw = fv
fB:
	if b8 != 0 {
		goto fC
	}
	b9 = b7
fD:
	ca = int32(uint32(b9) >> 4)
	if ca != 0 {
		goto fE
	}
	fx = 0
fF:
	if ca != 0 {
		goto fG
	}
	cb = b9
fH:
	cc = int32(uint32(cb) >> 2)
	if cc != 0 {
		goto fI
	}
	fy = 0
fJ:
	if cc != 0 {
		goto fK
	}
	fz = cb
fL:
	if B != 0 {
		goto fM
	}
	fA = fu | base.B2i32(b5 != fv) | fw | fx | fy + base.B2i32(1 < uint32(fz))
fN:
	fB = (b4^-1)&32 + fp + fA
	fC = 1
	fD = fq - fC
	if fD != 0 {
		b3 = b3 + 4
		B = B - fC
		fp = fB
		fq = fD
		fr = b4
		goto ft
	}
	fE = fB
	goto fq
fu:
	b4 = fr
	goto fv
fw:
	fu = ft
	goto fx
fy:
	b7 = b6
	goto fz
fA:
	fw = 8
	goto fB
fC:
	b9 = b8
	goto fD
fE:
	fx = 4
	goto fF
fG:
	cb = ca
	goto fH
fI:
	fy = 2
	goto fJ
fK:
	fz = cc
	goto fL
fM:
	fA = fs
	goto fN
fr:
	fF = fE
	goto fs
eY:
	C = 0
	goto p
eZ:
	fI = fH
	goto e0
e1:
	cf = ce
	goto e2
e3:
	fJ = 8
	goto e4
e5:
	ch = cg
	goto e6
e7:
	fK = 4
	goto e8
e9:
	cj = ci
	goto fa
fb:
	fL = 2
	goto fc
fd:
	fM = ck
	goto fe
ff:
	fN = D
	goto fg
fh:
	fO = fN
	goto fi
fO:
	ia = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	fS = base.B2i32(ia == 0)
	goto fl
fj:
	h8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if h9 == fQ {
		goto fO
	}
	goto fk
fn:
	F = E
	co = E<<2 + cn - 4
fP:
	ih = *(*int32)(unsafe.Add(a, uint32(co)))
	if ih != 0 {
		cp = F
		goto fQ
	}
	fW = 1
	if fW < F {
		F = F - fW
		co = co - 4
		goto fP
	}
	cp = 0
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	fX = cp
	goto fo
bU:
	fY = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 0 < fY {
		goto fR
	}
	ge = cr
fS:
	if cs != 0 {
		goto fT
	}
	gf = 0
fU:
	cM = gf
	goto m
fR:
	im = *(*int32)(unsafe.Add(a, uint32(r)))
	cu = im
	G = ct
	fZ = cr
	f0 = fY
	f1 = cr
fV:
	if G != 0 {
		goto fW
	}
	cv = -1
fX:
	f2 = 0
	f3 = 16
	cw = *(*int32)(unsafe.Add(a, uint32(cu)))
	cx = int32(uint32(cw) >> (uint(f3) % 32))
	if cx != 0 {
		goto fY
	}
	f4 = f2
fZ:
	f5 = 0
	if cx != 0 {
		goto f0
	}
	cy = cw
f1:
	cz = int32(uint32(cy) >> 8)
	if cz != 0 {
		goto f2
	}
	f6 = f5
f3:
	if cz != 0 {
		goto f4
	}
	cA = cy
f5:
	cB = int32(uint32(cA) >> 4)
	if cB != 0 {
		goto f6
	}
	f7 = 0
f7:
	if cB != 0 {
		goto f8
	}
	cC = cA
f9:
	cD = int32(uint32(cC) >> 2)
	if cD != 0 {
		goto ga
	}
	f8 = 0
gb:
	if cD != 0 {
		goto gc
	}
	f9 = cC
gd:
	if G != 0 {
		goto ge
	}
	ga = f4 | base.B2i32(cw != f5) | f6 | f7 | f8 + base.B2i32(1 < uint32(f9))
gf:
	gb = (cv^-1)&32 + fZ + ga
	gc = 1
	gd = f0 - gc
	if gd != 0 {
		cu = cu + 4
		G = G - gc
		fZ = gb
		f0 = gd
		f1 = cv
		goto fV
	}
	ge = gb
	goto fS
fW:
	cv = f1
	goto fX
fY:
	f4 = f3
	goto fZ
f0:
	cy = cx
	goto f1
f2:
	f6 = 8
	goto f3
f4:
	cA = cz
	goto f5
f6:
	f7 = 4
	goto f7
f8:
	cC = cB
	goto f9
ga:
	f8 = 2
	goto gb
gc:
	f9 = cD
	goto gd
ge:
	ga = f2
	goto gf
fT:
	gf = ge
	goto fU
bV:
	cM = 0
	goto m
bW:
	gi = gh
	goto bX
bY:
	cG = cF
	goto bZ
b0:
	gj = 8
	goto b1
b2:
	cI = cH
	goto b3
b4:
	gk = 4
	goto b5
b6:
	cK = cJ
	goto b7
b8:
	gl = 2
	goto b9
ca:
	gm = cL
	goto cb
aX:
	Fn14406(m, H)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	goto aY
a0:
	Fn14406(m, cO)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn15408(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, H, d, I, e, J, f, K, g, L, h, N, i, O, j int32
	var P, k, Q, l, R, n, S, o, T, p, U, q, V, r, W, s int32
	var X, t, Y, u, Z, v, aa, w, ab, x, ac, y, ad, z, ae, A int32
	var af, B, ag, C, ah, D, ai, E, aj, F, ak, al, G int32
	b = 0 - l2
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = b&(c^H) ^ c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = (d^I)&b ^ d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = (e^J)&b ^ e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = (f^K)&b ^ f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = (g^L)&b ^ g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = (h^N)&b ^ h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = (i^O)&b ^ i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = (j^P)&b ^ j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = (k^Q)&b ^ k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = (l^R)&b ^ l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = (n^S)&b ^ n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = (o^T)&b ^ o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = (p^U)&b ^ p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = (q^V)&b ^ q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = (r^W)&b ^ r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = (s^X)&b ^ s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = (t^Y)&b ^ t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = (u^Z)&b ^ u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = (v^aa)&b ^ v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = (w^ab)&b ^ w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = (x^ac)&b ^ x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = (y^ad)&b ^ y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = (z^ae)&b ^ z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = (A^af)&b ^ A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = (B^ag)&b ^ B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = (C^ah)&b ^ C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = (D^ai)&b ^ D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = (E^aj)&b ^ E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = (F^ak)&b ^ F
	al = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = (al^G)&b ^ G
	return
}
func Fn15846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, Y, c, B, Z, aa, ab, C, b, ac, D, ad, E, o, ae, af int32
	var ag, p, F, d, G, q, f, g, e, ah, H, ai, aj, ak, h, al int32
	var I, am, J, K, L, r, an, s, t, u, N, O, P, v, Q, w int32
	var R, i, ao, S, x, ap, aq, ar, as, T, at, U, au, av, aw, y int32
	var ax, j int32
	var k, ay, l, n, az, aA, V, W, aB, X, z int64
	A = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == A {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aa == 1 {
		goto k
	}
	C = 24
l:
	b = Fn15905(m, C, 8986696, 695)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ad == D {
		goto e
	}
	E = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	if o == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, E, ae, o)
e:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = m.T0[af].(func(*base.Module, int32) int64)(m, l1)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	p = A
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ay = *(*int64)(unsafe.Add(a, uint32(d)+8))
	l = ay & k
	G = -1
	n = l
o:
	q = 0
	f = G
p:
	g = base.I32_wrap_i64(n)<<6 | 8 + q<<4
	e = q
q:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ah + g
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ai == 0 {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	h = ak
s:
	if h == 0 {
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	I = al + g - 8
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if am == 0 {
		goto u
	}
	V = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	W = V
v:
	if k != W {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if K == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if L == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(J)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r != an {
		goto b
	}
	s = 0
	if r == s {
		w = s
		goto g
	}
	t = K
	u = L
	N = r
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O == P {
		goto x
	}
	w = O - P
g:
	if w != 0 {
		goto f
	}
b:
	y = 0
h:
	Fn15908(m, b, 8986696, 715)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	j = y
c:
	m.G0 = c + 16
	return j
j:
	j = 0
	goto c
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ab + 24
	goto l
a:
	return 0
m:
	j = -1
	goto c
y:
	U = -1
	if p == 5 {
		y = U
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	av = Fn15848(m, l0, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		p = p + 1
		goto n
	}
	y = U
	goto h
d:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	S = base.I32_wrap_i64(z)
	x = ao + S<<6 + i<<4
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ap == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(x))) = k
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = as
i:
	T = 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = at + T
	j = T
	goto c
A:
	if f == -1 {
		goto y
	}
	i = f
	z = l
	goto d
B:
	if F != 0 {
		goto C
	}
D:
	goto A
f:
	R = e + 1
	if R != 4 {
		g = g + 16
		e = R
		goto q
	}
	goto B
E:
	if base.B2i32(e == 3) == 0 {
		q = e + 1
		f = e
		goto p
	}
	i = 3
	z = l
	goto d
r:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aj
	goto s
t:
	if F == 0 {
		goto E
	}
	i = e
	z = n
	goto d
u:
	az = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	W = aA
	goto v
x:
	v = 1
	Q = N - v
	if Q != 0 {
		t = t + v
		u = u + v
		N = Q
		goto w
	}
	w = s
	goto g
C:
	aB = *(*int64)(unsafe.Add(a, uint32(d)+8))
	X = aB & (n + 1)
	if X != l {
		G = f
		n = X
		goto o
	}
	goto D
z:
	*(*int64)(unsafe.Add(a, uint32(x))) = k
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(aq+S<<6+i<<4+8))) = ar
	goto i
	goto i
}
func Fn15937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ar, d, v, as, e, w, at, x, y, au, f, z, A, B, C int32
	var av, D, E, F, G, H, g, I, J, K, L, N, h, i, O, P int32
	var Q, aw, ax, ay, R, S, b, T, az, aA, aB, aC, j, U, V, W int32
	var X, k, Y, Z, aa, ab, ac, l, n, ad, ae, af, aD, aE, aF, ag int32
	var aG, ah, aH, ai, aI, aJ, c int32
	var aj, o, ak, p, q, al, am, an, r, ao, s, t, ap, aq int64
	u = 0
	ar = m.G0
	d = ar - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = v - as
	if e != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if w&1 != 0 {
		c = u
		goto b
	}
	if w&2 == 0 {
		goto d
	}
	if l2 == 0 {
		c = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = at - x
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y == au {
		goto g
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto i
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aw&1 == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ax == 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
k:
	R = 0
	S = e
l:
	b = R + 1
	T = int32(uint32(S) >> 8)
	if T != 0 {
		R = b
		S = T
		goto l
	}
	if 8 < uint32(b) {
		goto e
	}
	az = Fn15935(m, l0, b, d+8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto c
	}
	if az == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aB + b
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aC + b
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == 0 {
		goto f
	}
	an = base.I64_extend_i32_u(e)
	U = b & 3
	if U == 0 {
		goto m
	}
	V = b
	W = U
	r = an
n:
	X = 1
	k = V - X
	Y = k + j
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(r)
	ao = int64(uint64(r) >> 8)
	Z = W - X
	if Z != 0 {
		V = k
		W = Z
		r = ao
		goto n
	}
	aa = k
	s = ao
	ab = Y
o:
	if 4 <= uint32(b) {
		goto p
	}
	aq = s
q:
	if aq == 0 {
		goto f
	}
	c = 0
b:
	m.G0 = d + 16
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v - x
	goto h
e:
	c = 0
	goto b
a:
	ai = 1
	if l2 == 0 {
		c = ai
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aI
	Fn15908(m, l1, 8977998, 314)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
	c = ai
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		goto r
	}
	C = z
s:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = C + av
	aj = base.I64_extend_i32_u(e)
	E = f & 3
	if E == 0 {
		goto t
	}
	F = f
	G = E
	o = aj
u:
	H = 1
	g = F - H
	I = g + D
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(o)
	ak = int64(uint64(o) >> 8)
	J = G - H
	if J != 0 {
		F = g
		G = J
		o = ak
		goto u
	}
	K = g
	p = ak
	L = I
v:
	if 4 <= uint32(f) {
		goto w
	}
	am = p
x:
	if am == 0 {
		goto a
	}
	c = 0
	goto b
r:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto a
	}
	C = B
	goto s
t:
	K = f
	p = aj
	L = D + f
	goto v
w:
	N = K
	h = L - 4
	q = p
y:
	i = base.I32_wrap_i64(q)
	O = 8
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(uint32((i^base.I32_rotr(i, int32(16)))&-16711936)>>(uint(O)%32)) ^ base.I32_rotr(i, O)
	P = 4
	al = int64(uint64(q) >> 32)
	Q = N - P
	if Q != 0 {
		N = Q
		h = h - P
		q = al
		goto y
	}
	am = al
	goto x
j:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ay&2 != 0 {
		goto a
	}
	goto k
c:
	return 0
f:
	if uint32(e) < 128 {
		goto a
	}
	aD = Fn15935(m, l0, 1, d+12)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto c
	}
	if aD == 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF + ag
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG + ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah == 0 {
		goto a
	}
	aH = b | 128
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(aH)
	goto a
m:
	aa = b
	s = an
	ab = b + j
	goto o
p:
	ac = aa
	l = ab - 4
	t = s
A:
	n = base.I32_wrap_i64(t)
	ad = 8
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(uint32((n^base.I32_rotr(n, int32(16)))&-16711936)>>(uint(ad)%32)) ^ base.I32_rotr(n, ad)
	ae = 4
	ap = int64(uint64(t) >> 32)
	af = ac - ae
	if af != 0 {
		ac = af
		l = l - ae
		t = ap
		goto A
	}
	aq = ap
	goto q
z:
	c = 0
	goto b
}
func Fn16486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, C, D, n, E, o, F, c, G, H, I, p, J, b, K int32
	var L, N, q, O, P, Q, r, h, i, j, k, R, S, T, U, s int32
	var V, t, W, X, Y, Z, aa, u, ab, ac, ad, ae, af, v, ag, ah int32
	var ai, aj, ak, w, al, x, l, am, an, ao, ap, y, aq, ar, as, at int32
	var au, z, av, aw, ax, A, ay, d, e, az, aA, B int32
	f = m.G0
	g = f + -64
	m.G0 = g
	if l6 != l2<<3 {
		goto d
	}
	o = 8
	F = l6<<(uint(o)%32) | int32(uint32(l6)>>(uint(o)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+60)) = uint16(F)
	c = Fn15782(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	b = Fn15101(m, l0, 9169137, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8990324, 316, 8769185)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 4, 786691, q, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	d = 0
	e = -1
b:
	Fn15783(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn15079(m, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	B = e
h:
	m.G0 = g - -64
	return B
d:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8990324, 294, 8769185)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 4, 786691, n, n)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		B = -1
		goto h
	}
a:
	return 0
f:
	P = Fn15778(m, c, l5, 32, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if 0 < P {
		goto i
	}
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8990324, 321, 8769185)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	A = 0
	Fn15028(m, 4, 786691, A, A)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
e:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15027(m, 8990324, 303, 8769185)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 4, 786691, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto g
i:
	r = 0
	h = r
	i = r
	j = l2
j:
	k = 0
	R = Fn15778(m, c, k, k, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		goto k
	}
	t = 8
	W = h<<(uint(t)%32) | int32(uint32(h&65280)>>(uint(t)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+62)) = uint16(W)
	X = Fn15779(m, c, f+-2, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto l
	}
	ac = Fn15779(m, c, l3, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac <= 0 {
		goto m
	}
	ah = Fn15779(m, c, f+-4, 2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		goto n
	}
	x = 32
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	l = i + x
	if uint32(l2) < uint32(l) {
		goto o
	}
	ar = Fn15780(m, c, l1+i, f+-52)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if 0 < ar {
		goto c
	}
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8990324, 361, 8769185)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	z = 0
	Fn15028(m, 4, 786691, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
p:
	d = b
	e = 0
	goto b
k:
	Fn15026(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn15027(m, 8990324, 327, 8769185)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 4, 786691, s, s)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
l:
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8990324, 335, 8769185)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	u = 0
	Fn15028(m, 4, 786691, u, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
m:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8990324, 339, 8769185)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 4, 786691, v, v)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
n:
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8990324, 343, 8769185)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 4, 786691, w, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
c:
	if uint32(l) < uint32(l2) {
		h = h + 1
		i = l
		j = j - 32
		goto j
	}
	goto p
o:
	am = Fn15780(m, c, f+-48, f+-52)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am <= 0 {
		goto q
	}
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, l1+i, f+-48, j)
	goto c
q:
	Fn15026(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn15027(m, 8990324, 355, 8769185)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 4, 786691, y, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	d = b
	e = -1
	goto b
}
func Fn16933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, K, b, c, n, L, N, O, u, v, P, Q, R, S, T, w int32
	var x, U, y, V, W, o, X, Y, z, Z, aa, p, q, r, A, ab int32
	var s, ac, ad, ae, B, C, af, ag, ah, ai, aj, D, E, ak, F, al int32
	var am, G, an, t, ao, ap, j, e, d, aq, ar, H, h, k, as, at int32
	var au, i, av, aw, ax, ay, az, I, aA, J, g, f int32
	l = 0
	K = m.G0
	b = K - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == l {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+80))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if base.B2i32(O == 1) == 0 {
		f = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 8
	Z = Fn16523(m, z, b+232, b+4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = z
	q = Z
i:
	if q < 0 {
		goto d
	}
	if p != 0 {
		j = q
		e = p
		goto j
	}
d:
	r = 0
	A = Fn16928(m, l0, 1, l1, r)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if A <= 0 {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(ae == 1) == 0 {
		f = r
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 0 {
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = an
m:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 8
	ao = Fn16523(m, t, b+232, b+4)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = ao
	e = t
j:
	d = Fn16511(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
o:
	if j < 0 {
		g = d
		goto c
	}
	if d == 0 {
		g = d
		goto c
	}
	if e == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	H = ar
q:
	if H <= j {
		g = d
		goto c
	}
	h = j
r:
	k = 0
	if e == k {
		i = k
		goto e
	}
	if h < 0 {
		i = k
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= h {
		i = k
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at+h<<2)))
	i = au
e:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if av != 1 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = Fn16897(m, d, aw, 1)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax != 0 {
		goto f
	}
	Fn16595(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 240
	return f
g:
	n = Fn16511(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if n != 0 {
		goto s
	}
t:
	f = n
	goto b
a:
	return 0
s:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 10708
	goto t
c:
	f = g
	goto b
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v != 0 {
		goto u
	}
v:
	Q = Fn17053(m, l1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = S
	x = T
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = U
	y = Fn15850(m, w, b+8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = y
	if y == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+232)))
	o = *(*int32)(unsafe.Add(a, uint32(W)))
	if o == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b + 8
	X = Fn16523(m, o, b+232, b+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = o
	q = X
	goto i
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if P == 0 {
		w = u
		x = v
		goto w
	}
	goto v
k:
	if A < 0 {
		f = r
		goto b
	}
	s = Fn16511(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if s != 0 {
		goto x
	}
y:
	f = s
	goto b
x:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = 10708
	goto y
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C != 0 {
		goto z
	}
A:
	ag = Fn17053(m, l1, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag < 0 {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = ai
	E = aj
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34359738376
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 20
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	F = Fn15850(m, D, b+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = F
	if F != 0 {
		goto D
	}
B:
	g = 0
	goto c
D:
	am = *(*int32)(unsafe.Add(a, uint32(b+232)))
	G = *(*int32)(unsafe.Add(a, uint32(am)))
	if G != 0 {
		t = G
		goto m
	}
	g = 0
	goto c
z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af == 0 {
		D = B
		E = C
		goto C
	}
	goto A
n:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10708
	goto o
p:
	H = -1
	goto q
E:
	g = d
	goto c
f:
	I = h + 1
	if e == 0 {
		goto F
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aA
G:
	if I < J {
		h = I
		goto r
	}
	goto E
F:
	J = -1
	goto G
}
func Fn17572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aK, b, g, h, i, j, v, I, J, aL, K, aM, k, w, x, L int32
	var N, O, P, y, l, n, c, d, f, Q, aN, R, S, T, aO, U int32
	var V, W, aP, X, Y, Z, aQ, aa, ab, ac, ad, aR, ae, af, ag, ah int32
	var aS, ai, aj, ak, aT, al, am, an, ao, o, p, z, ap, aq, A, ar int32
	var B, q, aU, aV, as, at, au, C, av, r, D, E, F, G, e, aW int32
	var H, aX, s, aw, aY, ax, ay, aZ, az, aA, aB, aC, a0, aD, aE, a1 int32
	var aF, aG, a2, aH, aI, aJ, t, u int32
	aK = m.G0
	b = aK - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 != 0 {
		goto o
	}
	if 8 <= l2 {
		goto p
	}
	C = l0
	av = l1
	r = l2
	D = h
	E = g
q:
	if r == 0 {
		aI = D
		aJ = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	Fn17568(m, b+8, l3, 0)
	a = m.M
	e = av + r
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = aW ^ E
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = aX ^ D
	switch r - 1 {
	case 0:
		aH = e
		goto c
	case 1:
		aF = e
		goto d
	case 2:
		aD = e
		goto e
	case 3:
		aB = e
		goto f
	case 4:
		az = e
		goto g
	case 5:
		ax = e
		goto h
	case 6:
		goto r
	default:
		t = G
		u = F
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l4))) = u
	m.G0 = b + 16
	return
b:
	t = aJ
	u = aI
	goto a
o:
	if 8 <= l2 {
		goto s
	}
	P = l0
	y = l1
	l = l2
	n = h
	c = g
t:
	if l == 0 {
		aI = n
		aJ = c
		goto b
	}
	d = P + l
	f = 0
	switch l - 1 {
	case 0:
		ai = d
		aj = f
		ak = c
		goto i
	case 1:
		ae = d
		af = f
		ag = c
		goto j
	case 2:
		aa = d
		ab = f
		ac = c
		goto k
	case 3:
		X = d
		Y = c
		goto l
	case 4:
		U = d
		V = f
		goto m
	case 5:
		R = d
		S = f
		goto n
	case 6:
		goto u
	default:
		al = n
		am = c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	Fn17568(m, b+8, l3, 1)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = an
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ao
	t = ao
	u = an
	goto a
s:
	i = l0
	j = l1
	v = l2
	I = h
	J = g
w:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL ^ I
	K = 4
	aM = *(*int32)(unsafe.Add(a, uint32(i+K)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM ^ J
	k = 8
	Fn17568(m, b+k, l3, 1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(j+K))) = x
	L = i + k
	N = j + k
	O = v - k
	if 15 < uint32(v) {
		i = L
		j = N
		v = O
		I = w
		J = x
		goto w
	}
	P = L
	y = N
	l = O
	n = w
	c = x
	goto t
i:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ai-1))))
	al = aj | aT ^ n
	am = ak
	goto v
j:
	ah = ae - 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = ah
	aj = aS<<8 | af
	ak = ag
	goto i
k:
	ad = aa - 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	ae = ad
	af = aR<<16 | ab
	ag = ac
	goto j
l:
	Z = X - 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aa = Z
	ab = aQ << 24
	ac = Y
	goto k
m:
	W = U - 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	X = W
	Y = V | aP ^ c
	goto l
n:
	T = R - 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	U = T
	V = aO<<8 | S
	goto m
u:
	Q = d - 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = Q
	S = aN << 16
	goto n
p:
	o = l0
	p = l1
	z = l2
	ap = h
	aq = g
x:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	ar = 4
	B = *(*int32)(unsafe.Add(a, uint32(o+ar)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	q = 8
	Fn17568(m, b+q, l3, 0)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(p+ar))) = aq ^ aU
	aV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = ap ^ aV
	as = o + q
	at = p + q
	au = z - q
	if 15 < uint32(z) {
		o = as
		p = at
		z = au
		ap = A
		aq = B
		goto x
	}
	C = as
	av = at
	r = au
	D = A
	E = B
	goto q
c:
	*(*uint8)(unsafe.Add(a, uint32(aH-1))) = uint8(s)
	t = G
	u = F
	goto a
d:
	aG = aF - 1
	a2 = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(a2)
	aH = aG
	goto c
e:
	aE = aD - 1
	a1 = int32(uint32(s) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(a1)
	aF = aE
	goto d
f:
	aC = aB - 1
	a0 = int32(uint32(s) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(a0)
	aD = aC
	goto e
g:
	aA = az - 1
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(H)
	aB = aA
	goto f
h:
	ay = ax - 1
	aZ = int32(uint32(H) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(aZ)
	az = ay
	goto g
r:
	aw = e - 1
	aY = int32(uint32(H) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(aY)
	ax = aw
	goto h
}
func Fn17573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var do, b, v, w, x, y, S, ah, ai, dp, l, dq, n, c, aj, ak int32
	var al, am, an, ao, ap, z, aq, ar, A, as, at, au, av, aw, ax, ay int32
	var az, j, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, T, U, V, aS, aT, aU, aV, W, B, C, g, h int32
	var o, aW, dr, aX, aY, aZ, ds, a0, a1, a2, dt, a3, a4, a5, du, a6 int32
	var a7, a8, a9, dv, ba, bb, bc, bd, dw, be, bf, bg, dx, bh, bi, p int32
	var d, bj, bk, D, bl, bm, bn, bo, bp, E, bq, br, F, bs, bt, bu int32
	var bv, bw, bx, by, bz, k, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, G, H, X, bU, bV, Y int32
	var q, Z, r, e, bW, bX, bY, bZ, b0, b1, b2, b3, I, b4, b5, J int32
	var b6, b7, b8, b9, ca, cb, cc, cd, s, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, dy, dz, aa, cw, cx int32
	var cy, ab, cz, K, ac, ad, ae, af, t, f, cA, cB, cC, L, cD, cE int32
	var cF, cG, cH, N, cI, cJ, O, cK, cL, cM, cN, cO, cP, cQ, cR, u int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, i, dA, ag, dB, P, da, dC, db, dc, dD, dd, de, df, dg int32
	var dE, dh, di, dF, dj, dk, dG, dl, dm, dn, Q, R int32
	do = m.G0
	b = do - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l7 != 0 {
		goto o
	}
	if 8 <= l2 {
		goto p
	}
	ab = l0
	cz = l1
	K = l2
	ac = w
	ad = v
q:
	if K == 0 {
		dm = ac
		dn = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = af
	t = 8
	f = b + t
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L = 4
	cD = 252645135
	cE = (cB ^ int32(uint32(cC)>>(uint(L)%32))) & cD
	cF = cE<<(uint(L)%32) ^ cC
	cG = 65535
	cH = cB ^ cE
	N = 16
	cI = cF&cG ^ int32(uint32(cH)>>(uint(N)%32))
	cJ = cI ^ cF
	O = 2
	cK = cI<<(uint(N)%32) ^ cH
	cL = 858993459
	cM = (int32(uint32(cJ)>>(uint(O)%32)) ^ cK) & cL
	cN = cM ^ cK
	cO = cM<<(uint(O)%32) ^ cJ
	cP = 16711935
	cQ = (int32(uint32(cN)>>(uint(t)%32)) ^ cO) & cP
	cR = cQ ^ cO
	u = 1
	cS = cQ<<(uint(t)%32) ^ cN
	cT = 1431655765
	cU = (int32(uint32(cR)>>(uint(u)%32)) ^ cS) & cT
	*(*int32)(unsafe.Add(a, uint32(f))) = cU ^ cS
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cU<<(uint(u)%32) ^ cR
	Fn17569(m, f, l5, cA)
	a = m.M
	Fn17569(m, f, l4, u)
	a = m.M
	Fn17569(m, f, l3, cA)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cX = (cV ^ int32(uint32(cW)>>(uint(u)%32))) & cT
	cY = cX ^ cV
	cZ = cX<<(uint(u)%32) ^ cW
	c0 = (int32(uint32(cY)>>(uint(t)%32)) ^ cZ) & cP
	c1 = c0 ^ cZ
	c2 = c0<<(uint(t)%32) ^ cY
	c3 = (int32(uint32(c1)>>(uint(O)%32)) ^ c2) & cL
	c4 = c3<<(uint(O)%32) ^ c1
	c5 = c3 ^ c2
	c6 = c4&cG ^ int32(uint32(c5)>>(uint(N)%32))
	c7 = c6 ^ c4
	c8 = c6<<(uint(N)%32) ^ c5
	c9 = (int32(uint32(c7)>>(uint(L)%32)) ^ c8) & cD
	*(*int32)(unsafe.Add(a, uint32(f))) = c9 ^ c8
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c9<<(uint(L)%32) ^ c7
	i = cz + K
	dA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = dA ^ ad
	dB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = dB ^ ac
	switch K - 1 {
	case 0:
		dl = i
		goto c
	case 1:
		dj = i
		goto d
	case 2:
		dh = i
		goto e
	case 3:
		df = i
		goto f
	case 4:
		dd = i
		goto g
	case 5:
		db = i
		goto h
	case 6:
		goto r
	default:
		Q = af
		R = ae
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l6)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(l6))) = Q
	m.G0 = b + 16
	return
b:
	Q = dm
	R = dn
	goto a
o:
	if 8 <= l2 {
		goto s
	}
	aV = l0
	W = l1
	B = l2
	C = w
	g = v
t:
	if B == 0 {
		dm = C
		dn = g
		goto b
	}
	h = aV + B
	o = 0
	switch B - 1 {
	case 0:
		be = h
		bf = o
		bg = g
		goto i
	case 1:
		ba = h
		bb = o
		bc = g
		goto j
	case 2:
		a6 = h
		a7 = o
		a8 = g
		goto k
	case 3:
		a3 = h
		a4 = g
		goto l
	case 4:
		a0 = h
		a1 = o
		goto m
	case 5:
		aX = h
		aY = o
		goto n
	case 6:
		goto u
	default:
		bh = C
		bi = g
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bh
	p = 8
	d = b + p
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = 4
	bl = 252645135
	bm = (bj ^ int32(uint32(bk)>>(uint(D)%32))) & bl
	bn = bm<<(uint(D)%32) ^ bk
	bo = 65535
	bp = bj ^ bm
	E = 16
	bq = bn&bo ^ int32(uint32(bp)>>(uint(E)%32))
	br = bq ^ bn
	F = 2
	bs = bq<<(uint(E)%32) ^ bp
	bt = 858993459
	bu = (int32(uint32(br)>>(uint(F)%32)) ^ bs) & bt
	bv = bu ^ bs
	bw = bu<<(uint(F)%32) ^ br
	bx = 16711935
	by = (int32(uint32(bv)>>(uint(p)%32)) ^ bw) & bx
	bz = by ^ bw
	k = 1
	bA = by<<(uint(p)%32) ^ bv
	bB = 1431655765
	bC = (int32(uint32(bz)>>(uint(k)%32)) ^ bA) & bB
	*(*int32)(unsafe.Add(a, uint32(d))) = bC ^ bA
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bC<<(uint(k)%32) ^ bz
	Fn17569(m, d, l3, k)
	a = m.M
	Fn17569(m, d, l4, 0)
	a = m.M
	Fn17569(m, d, l5, k)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = (bD ^ int32(uint32(bE)>>(uint(k)%32))) & bB
	bG = bF ^ bD
	bH = bF<<(uint(k)%32) ^ bE
	bI = (int32(uint32(bG)>>(uint(p)%32)) ^ bH) & bx
	bJ = bI ^ bH
	bK = bI<<(uint(p)%32) ^ bG
	bL = (int32(uint32(bJ)>>(uint(F)%32)) ^ bK) & bt
	bM = bL<<(uint(F)%32) ^ bJ
	bN = bK ^ bL
	bO = bM&bo ^ int32(uint32(bN)>>(uint(E)%32))
	bP = bO ^ bM
	bQ = bO<<(uint(E)%32) ^ bN
	bR = (int32(uint32(bP)>>(uint(D)%32)) ^ bQ) & bl
	*(*int32)(unsafe.Add(a, uint32(d))) = bR ^ bQ
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bR<<(uint(D)%32) ^ bP
	bS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(W))) = bT
	Q = bT
	R = bS
	goto a
s:
	x = l0
	y = l1
	S = l2
	ah = w
	ai = v
w:
	dp = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp ^ ah
	l = 4
	dq = *(*int32)(unsafe.Add(a, uint32(x+l)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dq ^ ai
	n = 8
	c = b + n
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = 252645135
	am = (aj ^ int32(uint32(ak)>>(uint(l)%32))) & al
	an = am<<(uint(l)%32) ^ ak
	ao = 65535
	ap = aj ^ am
	z = 16
	aq = an&ao ^ int32(uint32(ap)>>(uint(z)%32))
	ar = aq ^ an
	A = 2
	as = aq<<(uint(z)%32) ^ ap
	at = 858993459
	au = (int32(uint32(ar)>>(uint(A)%32)) ^ as) & at
	av = au ^ as
	aw = au<<(uint(A)%32) ^ ar
	ax = 16711935
	ay = (int32(uint32(av)>>(uint(n)%32)) ^ aw) & ax
	az = ay ^ aw
	j = 1
	aA = ay<<(uint(n)%32) ^ av
	aB = 1431655765
	aC = (int32(uint32(az)>>(uint(j)%32)) ^ aA) & aB
	*(*int32)(unsafe.Add(a, uint32(c))) = aC ^ aA
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC<<(uint(j)%32) ^ az
	Fn17569(m, c, l3, j)
	a = m.M
	Fn17569(m, c, l4, 0)
	a = m.M
	Fn17569(m, c, l5, j)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = (aD ^ int32(uint32(aE)>>(uint(j)%32))) & aB
	aG = aF ^ aD
	aH = aF<<(uint(j)%32) ^ aE
	aI = (int32(uint32(aG)>>(uint(n)%32)) ^ aH) & ax
	aJ = aI ^ aH
	aK = aI<<(uint(n)%32) ^ aG
	aL = (int32(uint32(aJ)>>(uint(A)%32)) ^ aK) & at
	aM = aL<<(uint(A)%32) ^ aJ
	aN = aK ^ aL
	aO = aM&ao ^ int32(uint32(aN)>>(uint(z)%32))
	aP = aO ^ aM
	aQ = aO<<(uint(z)%32) ^ aN
	aR = (int32(uint32(aP)>>(uint(l)%32)) ^ aQ) & al
	*(*int32)(unsafe.Add(a, uint32(c))) = aR ^ aQ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aR<<(uint(l)%32) ^ aP
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(y+4))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = U
	V = 8
	aS = x + V
	aT = y + V
	aU = S - V
	if 15 < uint32(S) {
		x = aS
		y = aT
		S = aU
		ah = U
		ai = T
		goto w
	}
	aV = aS
	W = aT
	B = aU
	C = U
	g = T
	goto t
i:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(be-1))))
	bh = bf | dx ^ C
	bi = bg
	goto v
j:
	bd = ba - 1
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	be = bd
	bf = dw<<8 | bb
	bg = bc
	goto i
k:
	a9 = a6 - 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ba = a9
	bb = dv<<16 | a7
	bc = a8
	goto j
l:
	a5 = a3 - 1
	du = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = a5
	a7 = du << 24
	a8 = a4
	goto k
m:
	a2 = a0 - 1
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	a3 = a2
	a4 = a1 | dt ^ g
	goto l
n:
	aZ = aX - 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	a0 = aZ
	a1 = ds<<8 | aY
	goto m
u:
	aW = h - 1
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	aX = aW
	aY = dr << 16
	goto n
p:
	G = l0
	H = l1
	X = l2
	bU = w
	bV = v
x:
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = Y
	q = 4
	Z = *(*int32)(unsafe.Add(a, uint32(G+q)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	r = 8
	e = b + r
	bW = 0
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bZ = 252645135
	b0 = (bX ^ int32(uint32(bY)>>(uint(q)%32))) & bZ
	b1 = b0<<(uint(q)%32) ^ bY
	b2 = 65535
	b3 = bX ^ b0
	I = 16
	b4 = b1&b2 ^ int32(uint32(b3)>>(uint(I)%32))
	b5 = b4 ^ b1
	J = 2
	b6 = b4<<(uint(I)%32) ^ b3
	b7 = 858993459
	b8 = (int32(uint32(b5)>>(uint(J)%32)) ^ b6) & b7
	b9 = b8 ^ b6
	ca = b8<<(uint(J)%32) ^ b5
	cb = 16711935
	cc = (int32(uint32(b9)>>(uint(r)%32)) ^ ca) & cb
	cd = cc ^ ca
	s = 1
	ce = cc<<(uint(r)%32) ^ b9
	cf = 1431655765
	cg = (int32(uint32(cd)>>(uint(s)%32)) ^ ce) & cf
	*(*int32)(unsafe.Add(a, uint32(e))) = cg ^ ce
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cg<<(uint(s)%32) ^ cd
	Fn17569(m, e, l5, bW)
	a = m.M
	Fn17569(m, e, l4, s)
	a = m.M
	Fn17569(m, e, l3, bW)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = (ch ^ int32(uint32(ci)>>(uint(s)%32))) & cf
	ck = cj ^ ch
	cl = cj<<(uint(s)%32) ^ ci
	cm = (int32(uint32(ck)>>(uint(r)%32)) ^ cl) & cb
	cn = cm ^ cl
	co = cm<<(uint(r)%32) ^ ck
	cp = (int32(uint32(cn)>>(uint(J)%32)) ^ co) & b7
	cq = cp<<(uint(J)%32) ^ cn
	cr = cp ^ co
	cs = cq&b2 ^ int32(uint32(cr)>>(uint(I)%32))
	ct = cs ^ cq
	cu = cs<<(uint(I)%32) ^ cr
	cv = (int32(uint32(ct)>>(uint(q)%32)) ^ cu) & bZ
	*(*int32)(unsafe.Add(a, uint32(e))) = cv ^ cu
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cv<<(uint(q)%32) ^ ct
	dy = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(H+4))) = bV ^ dy
	dz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(H))) = bU ^ dz
	aa = 8
	cw = G + aa
	cx = H + aa
	cy = X - aa
	if 15 < uint32(X) {
		G = cw
		H = cx
		X = cy
		bU = Y
		bV = Z
		goto x
	}
	ab = cw
	cz = cx
	K = cy
	ac = Y
	ad = Z
	goto q
c:
	*(*uint8)(unsafe.Add(a, uint32(dl-1))) = uint8(P)
	Q = af
	R = ae
	goto a
d:
	dk = dj - 1
	dG = int32(uint32(P) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dk))) = uint8(dG)
	dl = dk
	goto c
e:
	di = dh - 1
	dF = int32(uint32(P) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dF)
	dj = di
	goto d
f:
	dg = df - 1
	dE = int32(uint32(P) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(dE)
	dh = dg
	goto e
g:
	de = dd - 1
	*(*uint8)(unsafe.Add(a, uint32(de))) = uint8(ag)
	df = de
	goto f
h:
	dc = db - 1
	dD = int32(uint32(ag) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(dc))) = uint8(dD)
	dd = dc
	goto g
r:
	da = i - 1
	dC = int32(uint32(ag) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(dC)
	db = da
	goto h
}
func Fn18792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, b, c, D, E, F, l, G, k, H, n, q, I, J, o, K int32
	var L, N, r, O, P, Q, R, p, S, T, U, i, V, W, X, h int32
	var Y, Z, aa, ab, ac, ad, ae, s, af, ag, ah, ai, aj, ak, al, d int32
	var am, t, e, an, ao, ap, aq, u, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, v, w, x, y, aC, aD, aE, aF, aG, aH, f, g, aI int32
	var aJ, aK, z, A, B, aL, aM, j int32
	C = m.G0
	b = C - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(D) <= 1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = H + 32
	if l1 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if l2 != 0 {
		goto f
	}
g:
	if I+J != l4 {
		goto h
	}
	p = c + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 32
	S = *(*int32)(unsafe.Add(a, uint32(k)+16))
	T = *(*int32)(unsafe.Add(a, uint32(k)+8))
	U = *(*int32)(unsafe.Add(a, uint32(q)+20))
	i = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = Fn15713(m, V, W, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if h == 0 {
		f = i
		g = i
		goto b
	}
	Z = Fn15511(m, h, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z <= 0 {
		goto i
	}
	ab = Fn15512(m, h, l1+S*o, b+28, l3+o*T, U)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab <= 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ad != 32 {
		goto k
	}
	Fn15712(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = Fn15713(m, aj, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	e = Fn15661(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = Fn15654(m, e, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap <= 0 {
		f = d
		g = e
		goto b
	}
	u = 1 - o
	ar = Fn15685(m, e, l3+ah*u, ai)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar <= 0 {
		f = d
		g = e
		goto b
	}
	at = Fn15494(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at <= 0 {
		f = d
		g = e
		goto b
	}
	av = Fn15495(m, d, e)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av <= 0 {
		f = d
		g = e
		goto b
	}
	ax = Fn15496(m, d, l1+u<<5, b+28)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		f = d
		g = e
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if az == aB {
		goto n
	}
	v = 359
	w = d
	x = e
	y = p
o:
	Fn15026(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15027(m, 8981504, v, 8790587)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	Fn15028(m, 57, 786691, 8429743, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	f = w
	g = x
b:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	Fn15911(m, l1, aJ+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	z = i
	A = f
	B = g
p:
	Fn15712(m, A)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Fn15665(m, B)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	j = z
c:
	m.G0 = b + 32
	return j
d:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8981504, 298, 8790587)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 57, 128, l, l)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = l
		goto c
	}
a:
	return 0
e:
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		j = 1
		goto c
	}
	j = 0
	goto c
f:
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(uint32(K) < uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(l2))) = n
		goto g
	}
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8981504, 313, 8790587)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 106, 8712104, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = r
	goto c
h:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8981504, 320, 8790587)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	Fn15028(m, 57, 251, 8429612, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = 0
	goto c
i:
	f = h
	g = i
	goto b
j:
	f = h
	g = i
	goto b
k:
	v = 337
	w = h
	x = i
	y = c + 8
	goto o
l:
	t = 0
	f = t
	g = t
	goto b
m:
	f = d
	g = 0
	goto b
n:
	z = 1
	A = d
	B = e
	goto p
}
func Fn19146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Y, y, K, d, f, e, g, o, p, h, i, q, r, Z, aa int32
	var L, ab, N, O, P, ac, C, ad, z, ae, af, ag, s, t, j, k int32
	var u, v, l, n, Q, R, w, x, A, D, B, S, ah, T, E, ai int32
	var aj, U, ak, V, al, am, F, an, G, ao, ap, aq, ar, as, at, W int32
	var au, av, aw, ax, H, ay, I, az, aA, J, aB, aC, aD, aE, X, aF int32
	var aG, aH, c int32
	b = 0
	Y = m.G0
	y = Y - 16
	m.G0 = y
	if l0 == b {
		goto i
	}
	if l1 == 0 {
		w = b
		x = b
		A = b
		D = b
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if K == 0 {
		w = b
		x = b
		A = b
		D = b
		goto f
	}
	d = l1
	f = b
	e = K
	g = b
	o = b
	p = b
	h = b
	i = b
	q = b
	r = b
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch Z - 99 {
	case 0:
		goto k
	default:
		s = f
		t = g
		j = o
		k = p
		u = h
		v = i
		l = q
		n = r
	case 6:
		goto l
	case 8:
		goto m
	case 13:
		goto n
	}
c:
	Q = d + 20
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R != 0 {
		d = Q
		f = s
		e = R
		g = t
		o = j
		p = k
		h = u
		i = v
		q = l
		r = n
		goto j
	}
	w = j
	x = k
	A = l
	D = n
f:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S == 0 {
		goto p
	}
	ah = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = ah
q:
	if A != 0 {
		goto r
	}
s:
	if x != 0 {
		goto t
	}
u:
	if w != 0 {
		goto v
	}
g:
	c = 1
b:
	m.G0 = y + 16
	return c
i:
	c = 0
	goto b
d:
	Fn15026(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15027(m, 8965336, z, 8612762)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	Fn15028(m, 57, 252, 8909657, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = 0
	goto b
w:
	if h == 0 {
		s = f
		t = g
		j = o
		k = p
		u = d
		v = i
		l = q
		n = d
		goto c
	}
	z = 172
	goto d
e:
	s = f
	t = g
	j = o
	k = p
	u = h
	v = i
	l = q
	n = r
	goto c
n:
	ad = Fn28015(m, 8549721, e+1)
	a = m.M
	if ad == 0 {
		goto w
	}
	goto e
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if O != 101 {
		goto x
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if P != 121 {
		goto y
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	C = ac
h:
	if C != 0 {
		goto e
	}
	if i == 0 {
		s = f
		t = g
		j = o
		k = d
		u = h
		v = d
		l = q
		n = r
		goto c
	}
	z = 161
	goto d
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if L != 118 {
		goto z
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	N = ab
A:
	if N != 0 {
		goto e
	}
	if g == 0 {
		s = f
		t = d
		j = d
		k = p
		u = h
		v = i
		l = q
		n = r
		goto c
	}
	z = 150
	goto d
k:
	aa = Fn28015(m, 8608071, e+1)
	a = m.M
	if aa != 0 {
		goto e
	}
	if f == 0 {
		s = d
		t = g
		j = o
		k = p
		u = h
		v = i
		l = d
		n = r
		goto c
	}
	z = 139
	goto d
z:
	N = 118 - L
	goto A
x:
	C = 101 - O
	goto h
y:
	C = 121 - P
	goto h
a:
	return 0
o:
	c = 0
	goto b
p:
	T = 0
	goto q
r:
	E = l0 + 8
	ai = Fn17137(m, E, A, D, T)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto B
	}
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if U == 0 {
		goto C
	}
	ak = *(*int32)(unsafe.Add(a, uint32(U)+16))
	V = ak & 983047
D:
	if V != 6 {
		goto E
	}
	G = 0
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	ap = Fn15137(m, B, ao, G, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		c = G
		goto b
	}
	goto s
B:
	c = 0
	goto b
C:
	V = 0
	goto D
E:
	Fn15026(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn15027(m, 8975633, 240, 8529977)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	F = 0
	Fn15028(m, 57, 125, F, F)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = F
	goto b
t:
	ar = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ar != 5 {
		goto F
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	at = *(*int32)(unsafe.Add(a, uint32(x)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = Fn15174(m, W)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if at != au {
		goto G
	}
	I = 0
	az = Fn15137(m, W, I, as, I)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		c = I
		goto b
	}
	goto u
F:
	c = 0
	goto b
G:
	Fn15026(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn15027(m, 8975633, 113, 8405538)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 57, 105, H, H)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = H
	goto b
v:
	J = 0
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aB != 5 {
		c = J
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aD = Fn15141(m, B, 9, aC, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD <= 0 {
		c = J
		goto b
	}
	X = 0
	aF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aG = Fn15137(m, B, X, X, aF)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG == 0 {
		c = J
		goto b
	}
	goto g
	goto g
}
func Fn19234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, s, e, t, U, i, v, j, k, w, V, l, W, X, x int32
	var Y, Z, aa, y, ab, ac, ad, z, ae, af, ag, A, B, ah, ai, aj int32
	var ak, n, f, C, D, E, c, F, al, o, p, q, G, am, r, an int32
	var ao, H, ap, aq, ar, I, as, at, au, J, av, aw, ax, K, L, ay int32
	var az, aA, aB, N, O, u, P, g, aC, aD, h int32
	var Q, R, aE, aF, S, T, aG, aH int64
	d = m.G0
	b = d + -64
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if s == 0 {
		n = l1
		f = l2
		goto c
	}
	e = 16 - s
	if uint32(l2) < uint32(e) {
		n = l1
		f = l2
		goto c
	}
	t = l0 + 76
	if e != 0 {
		goto e
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+76))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U != 16 {
		goto g
	}
	i = 32
h:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 16
	v = l0 + 96
	j = 0
i:
	k = l0 + j
	w = k + 96
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	l = b + j
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(X)
	x = k + 97
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(aa)
	y = k + 98
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ad)
	z = k + 99
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l+3))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ag)
	A = j + 4
	if i != A {
		j = A
		goto i
	}
	B = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = Fn15131(m, ah, v, d+-4, v, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto d
	}
	if ai == 0 {
		h = B
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak != i {
		h = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	n = l1 + e
	f = l2 - e
c:
	if 16 <= uint32(f) {
		goto j
	}
	P = n
	g = f
k:
	if g == 0 {
		goto b
	}
	if g != 0 {
		goto l
	}
m:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aD + g
b:
	h = 1
a:
	m.G0 = b - -64
	return h
e:
	base.MemoryCopy(m, s+t, l1, e)
	goto f
g:
	aE = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	i = 48
	goto h
d:
	return 0
j:
	C = l0 + 96
	D = d + -32
	E = d + -48
	c = n
	F = f
n:
	S = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(E))) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if al != 16 {
		goto o
	}
	o = 32
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 16
	p = 0
q:
	q = l0 + p
	G = q + 96
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	r = b + p
	an = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ao = am ^ an
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
	H = q + 97
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
	ar = ap ^ aq
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ar)
	I = q + 98
	as = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	au = as ^ at
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(au)
	J = q + 99
	av = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	ax = av ^ aw
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ax)
	K = p + 4
	if o != K {
		p = K
		goto q
	}
	L = 0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	az = Fn15131(m, ay, C, d+-4, C, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto d
	}
	if az == 0 {
		h = L
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB != o {
		h = L
		goto a
	}
	N = 16
	O = c + N
	u = F - N
	if 15 < uint32(u) {
		c = O
		F = u
		goto n
	}
	P = O
	g = u
	goto k
o:
	aG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(D))) = aH
	o = 48
	goto p
l:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	base.MemoryCopy(m, l0+aC+76, P, g)
	goto m
}
func Fn19607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, af, b, j, k, c, h, f, l, A, ag, g, B, n, ah, ai int32
	var C, o, p, i, q, D, r, E, F, G, aj, H, I, s, J, t int32
	var K, L, N, O, u, v, P, ak, Q, al, R, S, am, an, ao, ap int32
	var aq, T, w, U, x, V, y, z, ar, W, as, at, au, av, X, Y int32
	var aw, ax, ay, az, Z, aa, ab, aA, ac, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, e, aL, aM, aN, ad, ae int32
	d = 0
	af = m.G0
	b = af - 1344
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+144))
	c = *(*int32)(unsafe.Add(a, uint32(k)+12))
	h = *(*int32)(unsafe.Add(a, uint32(k)+32))
	f = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	l = *(*int32)(unsafe.Add(a, uint32(j)+152))
	A = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g = *(*int32)(unsafe.Add(a, uint32(j)+148))
	B = *(*int32)(unsafe.Add(a, uint32(g)+24))
	n = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ah = Fn15941(m, b+44, b+80, 1120)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto d
	}
	ae = d
e:
	m.G0 = b + 1344
	return ae
a:
	return 0
d:
	if h != 0 {
		goto f
	}
g:
	ab = b + 76
	if ab == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+44)+12))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA
	ac = 1
i:
	if ac == 0 {
		e = d
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+40))
	m.T0[aB].(func(*base.Module, int32, int32))(m, b, l4)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.T0[aD].(func(*base.Module, int32, int32))(m, b, 4)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.T0[aF].(func(*base.Module, int32, int32))(m, b, l4)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+28))
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, b, b+80, aH, l5, 32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	e = aJ
b:
	aL = Fn15947(m, b+44)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	Fn15911(m, b+80, c*h)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if aL != 0 {
		goto j
	}
	ad = 0
k:
	ae = ad
	goto e
f:
	C = -1
	o = l2
	p = d
	i = 0
	q = b + 1200
	D = d
l:
	if uint32(i) < uint32(f) {
		goto m
	}
	J = o
	t = p
	K = i
n:
	L = K - f
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(uint32(t)>>(uint(L)%32)) & int32(int64(C<<(uint(f)%32))^int64(C))
	N = D + 1
	if N != h {
		o = J
		p = t
		i = L
		q = q + 4
		D = N
		goto l
	}
	O = 0
	u = O
	v = O
o:
	P = *(*int32)(unsafe.Add(a, uint32(b+1200+v<<2)))
	m.T0[B].(func(*base.Module, int32, int32))(m, l4, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Q = P + u
	m.T0[n].(func(*base.Module, int32, int32))(m, l4, Q)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(R) < uint32(c) {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = R - c
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = S + c
	am = Fn15934(m, b+44, c, b+72)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		e = d
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ap = m.T0[ag].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, S, c, ao, c)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		e = d
		goto b
	}
	if f != 0 {
		goto p
	}
q:
	aa = v + 1
	if aa != h {
		u = int32(int64(u) + int64(int32(1)<<(uint(f)%32)))
		v = aa
		goto o
	}
	goto g
m:
	r = o
	E = p
	F = i
r:
	G = r + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	H = 8
	I = aj | E<<(uint(H)%32)
	s = F + H
	if uint32(s) < uint32(f) {
		r = G
		E = I
		F = s
		goto r
	}
	J = G
	t = I
	K = s
	goto n
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = Q
	U = 0
	x = P
s:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(V) < uint32(c) {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = V - c
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + c
	z = U + 1
	m.T0[B].(func(*base.Module, int32, int32))(m, l4, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if x&1 == 0 {
		goto t
	}
	X = 1
	Y = int32(uint32(w-X) >> (uint(X) % 32))
	m.T0[n].(func(*base.Module, int32, int32))(m, l4, Y)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ay = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, y, ax, T, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		Z = Y
		goto c
	}
	e = d
	goto b
c:
	if z != f {
		w = Z
		U = z
		x = int32(uint32(x) >> 1)
		goto s
	}
	goto q
t:
	W = int32(uint32(w) >> 1)
	m.T0[n].(func(*base.Module, int32, int32))(m, l4, W)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	au = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l4, at, y, T, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au != 0 {
		Z = W
		goto c
	}
	e = d
	goto b
h:
	ac = 0
	goto i
j:
	ad = e
	goto k
}
func Fn19788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, o, b, p, A, q, B, c, C, h, i, j, aq, D, ar int32
	var E, as, F, at, r, s, t, u, G, au, v, H, I, J, K, e int32
	var L, N, O, av, P, Q, R, aw, w, S, k, T, U, V, ax, ay int32
	var W, X, f, x, Y, az, y, Z, aA, aa, ab, ac, ad, l, ae, af int32
	var ag, ah, aB, ai, aj, aC, ak, al, n, z, am, aD, an, aE, ao, ap int32
	g = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	b = l0 + 128
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	p = 1024
	if uint32(p) <= uint32(o) {
		goto c
	}
	A = o
d:
	if o <= 0 {
		goto e
	}
	q = A
f:
	B = 128
	if B <= d {
		goto g
	}
	c = d
h:
	if 0 < d {
		goto i
	}
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+c-1))))
	if d != 127 {
		goto k
	}
	T = I
	U = g
	V = c
l:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+U))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32((ax+T)&255)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(V+b))) = uint8(ay)
a:
	W = 128
	X = 7
	f = int32(uint32(q+X) >> 3)
	x = W - f
	Y = b + x
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(az&int32(base.Ui32(int32(255))>>(uint((0-q)&X)%32)))+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(y)
	if f == W {
		goto b
	}
	if x&1 != 0 {
		goto m
	}
	ab = x
	ac = y
n:
	if f == 127 {
		goto b
	}
	ad = b - 2
	l = ab
	ae = ac
o:
	af = l + ad
	ag = 1
	ah = ad + f + l
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ah+ag))))
	ai = 255
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aB^ae&ai)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(af+ag))) = uint8(aj)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32((aj^aC)&ai)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ak)
	al = l - 2
	if al != 0 {
		l = al
		ae = ak
		goto o
	}
b:
	n = l0 + 380
	z = 131
p:
	am = b + z
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(am-5))))
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	an = 4
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(am-7))))
	*(*int32)(unsafe.Add(a, uint32(n-an))) = aE
	ao = z - an
	if 3 < ao {
		n = n - 8
		z = ao
		goto p
	}
	return 1
c:
	A = p
	goto d
e:
	q = p
	goto f
g:
	c = B
	goto h
i:
	C = c & 3
	if 4 <= d {
		goto q
	}
	s = g
r:
	t = l1 + s
	u = b + s
	G = C
s:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(au)
	v = 1
	H = G - v
	if H != 0 {
		t = t + v
		u = u + v
		G = H
		goto s
	}
t:
	if 127 < uint32(d) {
		goto a
	}
	goto j
q:
	h = g
u:
	i = b + h
	j = l1 + h
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(aq)
	D = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	*(*uint8)(unsafe.Add(a, uint32(i+D))) = uint8(ar)
	E = 2
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j+E))))
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(as)
	F = 3
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j+F))))
	*(*uint8)(unsafe.Add(a, uint32(i+F))) = uint8(at)
	r = h + 4
	if c&252 != r {
		h = r
		goto u
	}
	if C == 0 {
		goto t
	}
	s = r
	goto r
k:
	J = 128 - c
	K = 0
	e = b
	L = I
	N = K
v:
	O = e + c
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	P = 255
	Q = int32(*(*uint8)(unsafe.Add(a, uint32((av+L)&P)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(Q)
	R = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(e+R))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32((Q+aw)&P)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(O+R))) = uint8(w)
	S = 2
	k = N - S
	if K-J&-2 != k {
		e = e + S
		L = w
		N = k
		goto v
	}
	if J&1 == 0 {
		goto a
	}
	T = w
	U = 0 - k
	V = c - k
	goto l
m:
	Z = 127 - f
	ap = 255
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ap))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(aA^y&ap)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(b+Z))) = uint8(aa)
	ab = Z
	ac = aa
	goto n
}
func Fn19828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, v, w, x, y, ae, af, ag, o, z, A, B, p, c, d, b int32
	var e, C, D, q, N, ah, ai, aj, ak, r, O, P, al, am, an, E int32
	var ao, ap, F, aq, ar, G, as, at, s, Q, R, S, H, h, i, T int32
	var au, av, aw, U, ax, ay, V, az, aA, W, aB, aC, I, X, Y, J int32
	var t, u, f, g, aD, aE, aF, aG, Z, j, aa, l, ab, ac, aH, ad int32
	var aI, aJ, K, aK, aL, aM, L, n int32
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if k < 0 {
		goto f
	}
	if k == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	v = l0
	w = l1
	x = l2
	y = k
i:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l4+y))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ag)
	o = 1
	z = x - o
	A = w + o
	B = v + o
	p = (y + o) & 15
	if p == 0 {
		c = B
		d = A
		b = p
		e = z
		goto c
	}
	if x != 1 {
		v = B
		w = A
		x = z
		y = p
		goto i
	}
	c = B
	d = A
	b = p
	e = z
c:
	if (d|l4|c)&3 != 0 {
		goto j
	}
	if uint32(e) < 16 {
		t = c
		u = d
		f = b
		g = e
		goto e
	}
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto d
	}
	if 15 < uint32(b) {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4+b)))
	an = *(*int32)(unsafe.Add(a, uint32(c+b)))
	*(*int32)(unsafe.Add(a, uint32(d+b))) = am ^ an
	if 11 < uint32(b) {
		goto a
	}
	E = b + 4
	ao = *(*int32)(unsafe.Add(a, uint32(E+l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(d+E))) = ao ^ ap
	if 7 < uint32(b) {
		goto a
	}
	F = b | 8
	aq = *(*int32)(unsafe.Add(a, uint32(F+l4)))
	ar = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, uint32(d+F))) = aq ^ ar
	if 3 < uint32(b) {
		goto a
	}
	G = b + 12
	as = *(*int32)(unsafe.Add(a, uint32(l4+G)))
	at = *(*int32)(unsafe.Add(a, uint32(c+G)))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = as ^ at
a:
	s = 16
	Q = c + s
	R = d + s
	S = 0
	H = e - s
	if uint32(H) < uint32(s) {
		t = Q
		u = R
		f = S
		g = H
		goto e
	}
	h = Q
	i = R
	T = H
k:
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = av ^ aw
	U = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(h+U)))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = ax ^ ay
	V = 8
	az = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h+V)))
	*(*int32)(unsafe.Add(a, uint32(i+V))) = az ^ aA
	W = 12
	aB = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h+W)))
	*(*int32)(unsafe.Add(a, uint32(i+W))) = aB ^ aC
	I = 16
	X = h + I
	Y = i + I
	J = T - I
	if 15 < uint32(J) {
		h = X
		i = Y
		T = J
		goto k
	}
	t = X
	u = Y
	f = S
	g = J
e:
	if g == 0 {
		n = f
		goto b
	}
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto d
	}
	if g&1 != 0 {
		goto l
	}
	j = f
	aa = g
m:
	if g == 1 {
		n = j
		goto b
	}
	l = 0
n:
	ab = l + (u + j)
	ac = l + (l4 + j)
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	ad = l + (t + j)
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aJ = aH ^ aI
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aJ)
	K = 1
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(ac+K))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ad+K))))
	aM = aK ^ aL
	*(*uint8)(unsafe.Add(a, uint32(ab+K))) = uint8(aM)
	L = l + 2
	if aa != L {
		l = L
		goto n
	}
	n = L + j
b:
	*(*int32)(unsafe.Add(a, uint32(l5))) = n
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l5))) = -1
	return
g:
	c = l0
	d = l1
	b = k
	e = l2
	goto c
h:
	c = l0
	d = l1
	b = k
	e = l2
	goto c
j:
	if e == 0 {
		n = b
		goto b
	}
	C = c
	D = d
	q = b
	N = e
o:
	if q == 0 {
		goto p
	}
q:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l4+q))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ak = ai ^ aj
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ak)
	r = 1
	O = (q + r) & 15
	P = N - r
	if P != 0 {
		C = C + r
		D = D + r
		q = O
		N = P
		goto o
	}
	n = O
	goto b
p:
	m.T0[l6].(func(*base.Module, int32, int32, int32))(m, l4, l4, l3)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto q
	}
d:
	return
l:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l4+f))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(t+f))))
	aG = aE ^ aF
	*(*uint8)(unsafe.Add(a, uint32(u+f))) = uint8(aG)
	Z = 1
	j = f + Z
	aa = g - Z
	goto m
}
func Fn20063(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var u, v, w, x, y, z, d, b, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, k, l, f int32
	var n, W, o, X, p, Y, Z, aa, ab, ac, q, i, ad, ae, af, ag int32
	var ah, e, ai, aj, ak, al, am, an, ao, j, g, ap, h, r, aq int32
	var c, ar, s, t int64
	_, _ = L, O
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	if l2 < 0 {
		goto j
	}
	c = l2
	d = 2
k:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = int64(*(*int32)(unsafe.Add(a, uint32(b)+120)))
	if ar < c {
		goto l
	}
	if l3 == -1 {
		goto m
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if af&144 == 0 {
		goto n
	}
o:
	Fn20049(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	if l3 == 14054 {
		goto q
	}
	if l3 == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	g = d | 4096
c:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(ap)
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(g)
f:
	h = 0
d:
	r = h
s:
	aq = m.G0
	m.G0 = aq + 32
	return r
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if w&144 == 0 {
		y = 1
		*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(y)
		goto f
	}
	Fn19989(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto f
	}
a:
	return 0
j:
	z = Fn28022(m, l1)
	a = m.M
	c = base.I64_extend_i32_u(z)
	d = 514
	goto k
l:
	if 4294967293 < uint32(l3-1) {
		goto b
	}
	if l3 == 14054 {
		goto t
	}
	m.T0[l3].(func(*base.Module, int32))(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if T&144 != 0 {
		goto u
	}
	V = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(V)
v:
	k = 18
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		h = k
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+268))
	if f == 0 {
		h = k
		goto d
	}
	n = 18
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	W = *(*int32)(unsafe.Add(a, uint32(f)+40))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = W + 1
	r = n
	goto s
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(A) <= uint32(l1) {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(B) <= uint32(l1) {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if !(uint32(l1) < uint32(D)) {
		E = *(*int32)(unsafe.Add(a, uint32(b)+336))
		*(*int32)(unsafe.Add(a, uint32(l1))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = l1
		goto b
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if F != 0 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if H != 0 {
		goto z
	}
A:
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[Q].(func(*base.Module, int32))(m, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l1
	goto b
y:
	Fn19923(m, b, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
z:
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 25704416
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = N - J
	O = 25704452
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = P - 1
	goto A
u:
	Fn19989(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto v
m:
	s = 31
	if uint64(c) <= uint64(s) {
		goto B
	}
	t = c
C:
	o = base.I32_wrap_i64(t) + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o <= X {
		goto D
	}
	aa = Fn19985(m, l0, o, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		h = 7
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = ac
E:
	i = base.I32_wrap_i64(c)
	if i != 0 {
		goto F
	}
G:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+i))) = uint8(ae)
	g = d
	goto c
B:
	t = s
	goto C
D:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	Z = Y & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(Z)
	q = p
	goto E
F:
	base.MemoryCopy(m, q, l1, i)
	goto G
n:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == 0 {
		goto p
	}
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+360))
	if uint32(ai) <= uint32(l1) {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e)+348))
	if uint32(aj) <= uint32(l1) {
		j = 128
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+352))
	if uint32(l1) < uint32(ak) {
		goto e
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+310)))
	j = al
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	g = d
	goto c
e:
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	j = an
	goto g
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	g = d | 8192
	goto c
}
func Fn20233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, n, o, p, q, r, e, b, s, t, u, v, w, x int32
	var y, z, c, A, B, C, D, h, W, X, Y, Z, E, aa, i, ab int32
	var ac int32
	var F, G, H, I, J, K, L, N, ad, f, g, O, P, Q, R, S int64
	var T, U, V, ae, d, af int64
	j = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	F = base.I64_extend_i32_u(j) & 255
	if 0 <= j {
		b = l1
		g = F
	} else {
		k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		G = base.I64_extend_i32_u(k&127) | F<<7&16256
		if 0 <= k {
			f = G
			e = l1 + 1
		} else {
			l = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
			H = base.I64_extend_i32_u(l&127) | G<<7
			if 0 <= l {
				f = H
				e = l1 + 2
			} else {
				n = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
				I = base.I64_extend_i32_u(n&127) | H<<7
				if 0 <= n {
					f = I
					e = l1 + 3
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
					J = base.I64_extend_i32_u(o&127) | I<<7
					if 0 <= o {
						f = J
						e = l1 + 4
					} else {
						p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
						K = base.I64_extend_i32_u(p&127) | J<<7
						if 0 <= p {
							f = K
							e = l1 + 5
						} else {
							q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
							L = base.I64_extend_i32_u(q&127) | K<<7
							if 0 <= q {
								f = L
								e = l1 + 6
							} else {
								r = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
								N = base.I64_extend_i32_u(r&127) | L<<7
								if 0 <= r {
									f = N
									e = l1 + 7
								} else {
									ad = int64(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
									f = ad&127 | N<<7
									e = l1 + 8
								}
							}
						}
					}
				}
			}
		}
		b = e
		g = f & 4294967295
	}
	s = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	O = base.I64_extend_i32_u(s) & 255
	if 0 <= s {
		d = O
		c = b + 1
	} else {
		t = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
		P = base.I64_extend_i32_u(t)&255 ^ O<<7
		if t < 0 {
			u = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
			Q = base.I64_extend_i32_u(u)&255 ^ P<<7
			if u < 0 {
				v = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
				R = base.I64_extend_i32_u(v)&255 ^ Q<<7 ^ 270548992
				if 0 <= v {
					d = R
					c = b + 4
				} else {
					w = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
					S = base.I64_extend_i32_u(w)&255 ^ R<<7 ^ 16384
					if 0 <= w {
						d = S
						c = b + 5
					} else {
						x = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
						T = base.I64_extend_i32_u(x)&255 ^ S<<7 ^ 16384
						if 0 <= x {
							d = T
							c = b + 6
						} else {
							y = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
							U = base.I64_extend_i32_u(y)&255 ^ T<<7 ^ 16384
							if 0 <= y {
								d = U
								c = b + 7
							} else {
								z = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
								V = base.I64_extend_i32_u(z)&255 ^ U<<7 ^ 16384
								if 0 <= z {
									d = V
									c = b + 8
								} else {
									ae = int64(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
									d = ae | V<<8 ^ 32768
									c = b + 9
								}
							}
						}
					}
				}
			} else {
				d = Q ^ 2113536
				c = b + 3
			}
		} else {
			d = P & 16383
			c = b + 2
		}
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	A = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = A
	B = c + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B
	af = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint64(g) <= uint64(af) {
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(g)
		C = B - l1 + A
		if C&65532 != 0 {
			D = C
		} else {
			D = 4
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(D)
		return
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+40))
	Z = base.I32_rem_u_s(W-h, Y-4)
	E = h + Z
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if aa < E {
		i = h
	} else {
		i = E
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(i)
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = ab + i - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(ac)
	return
}
func Fn20527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, B, C, q, h, D, r, E, i, j, e, k, s, F, G int32
	var H, l, I, t, J, K, n, L, N, O, u, P, Q, v, R, w int32
	var x, f, o, y, S, T, g, p, z, U, V, W, X, Y, Z, aa int32
	var ab, b, A, ac int32
	c = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if d != 2 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if B&1 == 0 {
		goto h
	}
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(C)
d:
	b = 2
a:
	return b
i:
	ac = 171
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A | w
	return 1
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch q - 142 {
	case 0, 34, 37:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 29, 31, 32, 33, 35, 36:
		b = c
		goto a
	case 15:
		goto o
	case 26, 27, 28:
		goto e
	case 30:
		goto p
	default:
	}
	switch q - 60 {
	case 0:
		goto q
	default:
		b = c
		goto a
	case 12:
	}
b:
	ab = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(ab)
	goto d
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if Y&32 != 0 {
		goto r
	}
	if d != 3 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if Z == aa {
		b = c
		goto a
	}
	goto b
o:
	switch d - 4 {
	case 0:
		goto s
	case 1:
		goto t
	default:
		b = c
		goto a
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w&67110912 != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f+x))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))))
	if o == y {
		goto v
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[116]))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[116]))))
	if S == T {
		goto j
	}
	g = 0
w:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+x))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[117]))))
	if p == z {
		goto x
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[116]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[116]))))
	if U != V {
		goto e
	}
y:
	g = g + 1
	goto w
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if base.B2i32(h&1048576 == 0)&base.B2i32(uint32(d) <= 3) != 0 {
		goto k
	}
	if h&16777216 != 0 {
		goto k
	}
	if d != 5 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h | 1073741824
	return 0
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		R = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(R)
		goto d
	}
	r = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if E&1 != 0 {
		l = r
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i == 0 {
		l = r
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j <= 0 {
		goto c
	}
	e = j
	k = i + 8
z:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s != 0 {
		goto A
	}
	if e < 2 {
		goto c
	}
B:
	e = e - 1
	k = k + 16
	goto z
l:
	return v
m:
	v = 2
	goto l
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t)+84)))
	n = Fn20165(m, t, J, l, K, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto n
	}
	if n == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if N != 0 {
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n)+5)))
	if O&40 == 0 {
		goto g
	}
	u = 1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if P&u == 0 {
		v = u
		goto l
	}
g:
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(Q)
	goto m
c:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if H == 0 {
		goto m
	}
	l = j
	goto f
A:
	F = Fn20528(m, l0, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto n
	}
	if F != 0 {
		goto c
	}
	if 1 < e {
		goto B
	}
	goto c
n:
	return 0
j:
	f = f + 1
	goto u
v:
	if o != 0 {
		goto j
	}
	A = 268435456
	goto i
x:
	if p != 0 {
		goto y
	}
	A = 536870912
	goto i
s:
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(X)
	goto d
t:
	W = 122
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(W)
	return 0
r:
	if d == 2 {
		goto b
	}
	b = c
	goto a
}
func Fn20859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, g, w, x, N, O, P, Q, b, k, l, n, o, p, q, r int32
	var e, f, R, c, d, S, T, y, z, A, U, s, t, B, h, u int32
	var C, D, E, V, F, i, G, W, X, H, I, Y, Z, J, K, j int32
	var aa, ab, ac int32
	var L int64
	v = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g == v {
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g)+16)))
	x = 514
	if w&x != x {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+18)))
	if N != 1 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b = O
g:
	if b == 0 {
		goto c
	}
	if b != 0 {
		goto h
	}
i:
	K = 0
j:
	L = base.I64_extend_i32_u(K)
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(j)+17)))
	if aa&144 != 0 {
		goto k
	}
	ac = 4
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(j))) = L
c:
	return
d:
	if w&1 != 0 {
		goto c
	}
	P = Fn19937(m, g, 1)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		b = P
		goto g
	}
l:
	return
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k == 0 {
		goto m
	}
	if k&223 != 83 {
		goto n
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if l == 0 {
		goto o
	}
	if l&223 != 81 {
		goto p
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if n == 0 {
		goto q
	}
	if n&223 != 76 {
		goto r
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if o == 0 {
		goto s
	}
	if o&223 != 73 {
		goto t
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p == 0 {
		goto u
	}
	if p&223 != 84 {
		goto v
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if q == 0 {
		goto w
	}
	if q&223 != 69 {
		goto x
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if r == 0 {
		goto y
	}
	if r == 95 {
		z = 7
		goto z
	}
	e = r + 23764176
	f = 9006550
b:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	c = f
	d = R
a:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[116]))))
	if d == T {
		goto A
	}
	y = 0
B:
	z = y
z:
	A = z + b
	U = Fn28022(m, A)
	a = m.M
	s = U & 1073741823
	t = v
C:
	B = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[118])))
	if s == 0 {
		goto e
	}
	h = B
	u = A
	C = s + 1
D:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if D != 0 {
		goto E
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[116]))))
	H = 0
	I = X
F:
	if H != I {
		goto f
	}
e:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s+B))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[119]))))
	if Z&70 != 0 {
		goto f
	}
	K = 1
	goto j
m:
	c = 9006544
	d = 0
	goto a
n:
	e = k + 23764176
	f = 9006544
	goto b
o:
	c = 9006545
	d = 0
	goto a
p:
	e = l + 23764176
	f = 9006545
	goto b
q:
	c = 9006546
	d = 0
	goto a
r:
	e = n + 23764176
	f = 9006546
	goto b
s:
	c = 9006547
	d = 0
	goto a
t:
	e = o + 23764176
	f = 9006547
	goto b
u:
	c = 9006548
	d = 0
	goto a
v:
	e = p + 23764176
	f = 9006548
	goto b
w:
	c = 9006549
	d = 0
	goto a
x:
	e = q + 23764176
	f = 9006549
	goto b
y:
	c = 9006550
	d = 0
	goto a
A:
	y = 7
	goto B
f:
	J = t + 1
	if J != 43 {
		t = J
		goto C
	}
	goto i
E:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[116]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[116]))))
	if E != F {
		H = E
		I = F
		goto F
	}
	i = 1
	G = C - i
	if uint32(i) < uint32(G) {
		h = h + i
		u = u + i
		C = G
		goto D
	}
	goto e
k:
	Fn19987(m, j, L)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto l
	}
	return
}
func Fn20990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, o, B, C, D, E, F, d, p, G, q, H, I, J, K int32
	var L, g, N, O, P, Q, R, S, T, U, V, W, X, r, Y, Z int32
	var aa, e, s, t, ab, ac, ad, ae, af, c, j, h, ag, ah, u, ai int32
	var aj, ak, f, al, am, an, ao, ap, aq, v, ar, as, at, w, au, k int32
	var av, aw, ax int32
	var x, ay, y, i, az, l, aA, z, aB, n int64
	_, _, _, _ = C, I, R, T
	A = m.G0
	b = A - 128
	m.G0 = b
	if l1&1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	E = 123
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(E)
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(F)
	if l1 <= 0 {
		n = x
		goto e
	}
	d = l2
	p = 0
k:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	ay = int64(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	if int64(1)<<(uint(ay)%64)&1125899907104772 == 0 {
		goto l
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if i == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = X + base.I32_wrap_i64(i)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r-1))))
	if Y&223 == 91 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(az) <= uint64(i) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i + 1
	aa = 44
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aa)
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	t = 514
	if s&t != t {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if ab != 1 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = e
	j = ac
g:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h&2 == 0 {
		goto h
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if ag != 1 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = ah
b:
	Fn20473(m, b, j, f)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(aA) <= uint64(l) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l + 1
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ao = 58
	*(*uint8)(unsafe.Add(a, uint32(an+base.I32_wrap_i64(l)))) = uint8(ao)
i:
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Fn20984(m, b, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	v = p + 2
	if v < l1 {
		d = d + 8
		p = v
		goto k
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(z) < uint64(aB) {
		n = z
		goto e
	}
	Fn20471(m, b, 125)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
o:
	w = 0
	Fn20469(m, b, w, w)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	av = 74
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(av)
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(k)+16)))
	ax = aw | 2048
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(ax)
c:
	m.G0 = b + 128
	return
j:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = Fn19988(m, B, 8503822, -1, o, -1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto c
	}
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = 125
	*(*uint8)(unsafe.Add(a, uint32(as+base.I32_wrap_i64(n)))) = uint8(at)
	goto o
l:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = q
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = Fn19988(m, H, 9019606, -1, q, -1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = L - 8
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	if 2 <= uint64(y) {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	if N != 0 {
		goto q
	}
r:
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[V].(func(*base.Module, int32))(m, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(g))) = y - 1
	goto c
q:
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 25704416
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = S - P
	T = 25704452
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = U - 1
	goto r
m:
	Fn20471(m, b, 44)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto d
f:
	if s&1 != 0 {
		c = e
		j = 0
		goto g
	}
	ad = Fn19937(m, e, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	c = af
	j = ad
	goto g
h:
	if h&16 != 0 {
		goto s
	}
	if h&1 != 0 {
		f = 0
		goto b
	}
	aj = Fn20054(m, c, 1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	f = aj
	goto b
s:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h&1024 == 0 {
		f = u
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	f = ai + u
	goto b
n:
	Fn20471(m, b, 58)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn21073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, g, H, I, J, j, s, t, u, v, K, w, L, e, b int32
	var k, N, x, O, l, P, Q, R, S, T, n, y, U, V, W, X int32
	var Y, Z, h, aa, ab, ac, z, ad, ae, af, ag, A, ah, ai, c, o int32
	var aj, B, ak, p, al, am, an, q, ao, C, ap, aq, ar, as, at, au int32
	var av, aw, D, ax, ay, az, aA, aB, f int32
	var aC, E, aD, aE, aF, i, aG, F, aH, aI, aJ, r int64
	_ = S
	G = m.G0
	d = G - 32
	m.G0 = d
	g = l0 + 48
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if H == 0 {
		goto h
	}
i:
	w = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if L&2 == w {
		f = w
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aC {
		goto j
	}
k:
	x = Fn19982(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(P)
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Q = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	if x == l {
		goto l
	}
m:
	S = Fn19983(m, k, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if y != 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 5 <= U {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(X)+24))
	i = aF
d:
	Y = Fn20092(m, n, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(n)+100))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if aa&144 != 0 {
		goto p
	}
	ac = 4
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(ac)
	*(*int64)(unsafe.Add(a, uint32(h))) = i
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(z)+108))
	*(*int32)(unsafe.Add(a, uint32(z)+108)) = ad + 1
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = Fn19972(m, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(A)+108))
	*(*int32)(unsafe.Add(a, uint32(A)+108)) = ah - 1
	if af == 100 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if 0 < aG {
		goto r
	}
s:
	B = Fn19982(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(al)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = F
	am = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p
	if B == p {
		goto t
	}
u:
	q = Fn19983(m, o, B)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if q != 0 {
		goto v
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C != 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 5 <= ap {
		goto x
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	at = *(*int32)(unsafe.Add(a, uint32(as)+8))
	aJ = *(*int64)(unsafe.Add(a, uint32(at)+24))
	r = aJ
g:
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(au)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(d))) = r
	Fn21064(m, e, 8568449, d)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	f = 267
b:
	m.G0 = d + 32
	return f
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if I == 5 {
		goto y
	}
	j = 2
z:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if l1 != 0 {
		goto A
	}
	u = 0
B:
	v = Fn21065(m, t, j, g, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if v != 0 {
		f = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t+j<<2)+32)) = 0
	goto i
y:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = base.B2i32(J != 0)
	goto z
A:
	u = s + 8
	goto B
a:
	return 0
j:
	Fn19981(m, k, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if R == 0 {
		goto c
	}
	goto m
n:
	aD = *(*int64)(unsafe.Add(a, uint32(y)+8))
	i = aD
	goto d
o:
	aE = Fn19973(m, n, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = aE
	goto d
p:
	Fn19987(m, h, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
q:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ai & -3
	f = 0
	goto b
v:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(D)+160))
	if ax == 0 {
		f = q
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	az = Fn19995(m, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = az
	Fn21064(m, e, 8580673, d+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	f = q
	goto b
r:
	Fn19981(m, o, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto s
t:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if an == 0 {
		goto f
	}
	goto u
w:
	aH = *(*int64)(unsafe.Add(a, uint32(C)+8))
	r = aH
	goto g
x:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = Fn19973(m, aq, 0)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	r = aI
	goto g
}
func Fn21083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, as, b, L, N, at, i, e, j, h, k, au, p, d, y, q int32
	var r, av, O, P, s, aw, z, A, Q, B, C, R, ax, S, T, t int32
	var u, l, D, v, U, V, c, W, E, X, w, Y, Z, F, aa, ab int32
	var ac, n, G, ay, ad, x, az, aA, ae, aB, aC, aD, aE, H, af, ag int32
	var aF, f, g int32
	var ah, ai, aj, ak, aG, aH, aI, aJ, I, aK, aL, aM, aN, J, al, am int64
	var an, ao, aO, ap, aP, aq, K, ar, aQ int64
	_, _, _ = au, av, aw
	o = 0
	as = m.G0
	b = as - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	if l2 <= o {
		f = L
		g = o
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if at != 0 {
		f = N
		g = o
		goto a
	}
	i = l3
	e = N
	j = o
f:
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	au = base.B2i32(k <= h)
	if k <= h {
		B = h
		C = h
		goto b
	}
	p = e + 36
	d = h
	y = h
	q = 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(p-4)))
	if r != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = base.B2i32(d < s)
	if d < s {
		goto i
	}
	z = d
j:
	if d < s {
		goto k
	}
	A = y
l:
	Q = q + 1
	if k != Q {
		p = p + 12
		d = z
		y = A
		q = Q
		goto g
	}
	B = z
	C = A
b:
	if B < i {
		goto m
	}
	x = C
n:
	Fn21085(m, l0, b+8, x, b+12)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aA != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(ae+x*12)+32))
	if aB != 0 {
		goto d
	}
	Fn21198(m, l0, x+1, ae)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto c
	}
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aD <= 0 {
		goto o
	}
	H = 1
	if i == H {
		goto p
	}
	af = i
q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aF == 0 {
		i = af
		e = ag
		j = H
		goto f
	}
	f = ag
	g = H
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	m.G0 = b + 16
	return g
h:
	av = base.B2i32(d < r)
	if d < r {
		goto r
	}
	O = d
s:
	if d < r {
		goto t
	}
	P = y
u:
	B = O
	C = P
	goto b
r:
	O = i
	goto s
t:
	P = q
	goto u
i:
	z = s
	goto j
k:
	A = q
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(R)+40))
	if ax == 0 {
		f = e
		g = j
		goto a
	}
	if k <= h {
		f = e
		g = j
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(R)+152))
	if S <= 0 {
		f = e
		g = j
		goto a
	}
	T = 0
	t = -1
	u = T
	l = T
v:
	D = e + 32 + u*12
	v = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if v <= 0 {
		n = t
		G = l
		goto e
	}
	U = v & 3
	V = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(v) < 4 {
		goto w
	}
	ai = 0
	c = V
	W = 0
	aj = ai
	ak = ai
x:
	aG = *(*int64)(unsafe.Add(a, uint32(c+208)))
	aH = *(*int64)(unsafe.Add(a, uint32(c+152)))
	aI = *(*int64)(unsafe.Add(a, uint32(c+96)))
	aJ = *(*int64)(unsafe.Add(a, uint32(c+40)))
	I = aG + (aH + (aI + (aJ + ak)))
	aK = *(*int64)(unsafe.Add(a, uint32(c+216)))
	aL = *(*int64)(unsafe.Add(a, uint32(c+160)))
	aM = *(*int64)(unsafe.Add(a, uint32(c+104)))
	aN = *(*int64)(unsafe.Add(a, uint32(c+48)))
	J = aK + (aL + (aM + (aN + aj)))
	E = W + 4
	if v&2147483644 != E {
		c = c + 224
		W = E
		aj = J
		ak = I
		goto x
	}
	if U == 0 {
		K = J
		ar = I
		goto y
	}
	X = E
	al = J
	am = I
z:
	w = V + X*56 + 40
	Y = U
	an = al
	ao = am
A:
	aO = *(*int64)(unsafe.Add(a, uint32(w)))
	ap = aO + ao
	aP = *(*int64)(unsafe.Add(a, uint32(w+8)))
	aq = aP + an
	Z = Y - 1
	if Z != 0 {
		w = w + 56
		Y = Z
		an = aq
		ao = ap
		goto A
	}
	K = aq
	ar = ap
y:
	if K <= 0 {
		n = t
		G = l
		goto e
	}
	aQ = base.I64_div_s(ar*100, K)
	F = base.I32_wrap_i64(aQ)
	aa = base.B2i32(S <= F) & base.B2i32(l < F)
	if aa != 0 {
		goto B
	}
	ab = t
C:
	if aa != 0 {
		goto D
	}
	ac = l
E:
	n = ab
	G = ac
e:
	ay = *(*int32)(unsafe.Add(a, uint32(D)))
	if ay == 0 {
		goto F
	}
G:
	if n < 0 {
		f = e
		g = j
		goto a
	}
	x = n
	goto n
w:
	ah = 0
	X = 0
	al = ah
	am = ah
	goto z
B:
	ab = u
	goto C
D:
	ac = F
	goto E
F:
	ad = u + 1
	if ad != k {
		t = n
		u = ad
		l = G
		goto v
	}
	goto G
c:
	return 0
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = aE
	g = 1
	goto a
p:
	af = 2
	goto q
}
func Fn21259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, L, d, t, g, h, p, j, q, u, N, O, v, k, i, l int32
	var n, P, Q, R, S, w, T, U, V, o, W, X, Y, Z, aa, r int32
	var ab, ac, ad, s, ae, af, x, ag, b, ah, y, ai, z, aj, A, B int32
	var C, D, ak, E, al, F, G, am, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, e, f int32
	var H, I, J, K, ay, az int64
	_, _, _ = ac, as, au
	c = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	t = 9204265
	if l2 <= c {
		k = l1
		i = l2
		l = t
		goto c
	}
	g = l1
	h = l2
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto i
	}
	j = 0
j:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j+p))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))))
	if q == u {
		goto k
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[116]))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[116]))))
	if N == O {
		goto e
	}
	k = g
	i = h
	l = p
c:
	n = 7
	P = Fn19928(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		e = n
		f = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if R != 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, _consts[121]))
	x = m.T0[af].(func(*base.Module, int32) int32)(m, 148)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if x == 0 {
		e = n
		f = c
		goto b
	}
	b = x
f:
	base.MemoryFill(m, b, int32(0), int32(148))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l, d+12, d+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if y != 0 {
		F = y
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = 1
	if i <= A {
		goto m
	}
	B = i
n:
	C = B - 1
	if C != 0 {
		goto o
	}
	D = 0
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, aj, D, C, b+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if E != 0 {
		F = E
		goto g
	}
	e = 0
	f = b
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	m.G0 = d + 16
	return e
i:
	k = g
	i = h
	l = 0
	goto c
e:
	j = j + 1
	goto j
q:
	v = 1
	if v < h {
		g = g + 4
		h = h - v
		goto h
	}
	k = l1 + l2<<2
	i = 0
	l = t
	goto c
k:
	if q == 0 {
		goto q
	}
	goto e
a:
	return 0
l:
	S = *(*int32)(unsafe.Add(a, _consts[122]))
	w = m.T0[S].(func(*base.Module, int32) int32)(m, 148)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[123]))
	if uint32(U) <= 147 {
		goto r
	}
s:
	H = *(*int64)(unsafe.Add(a, _consts[124]))
	if H <= 0 {
		goto d
	}
	I = base.I64_extend_i32_s(w)
	J = int64(*(*uint32)(unsafe.Add(a, _consts[6])))
	if H-I <= J {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = 0
d:
	V = *(*int32)(unsafe.Add(a, _consts[121]))
	o = m.T0[V].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if o == 0 {
		e = n
		f = c
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	r = Y + aa
	*(*int32)(unsafe.Add(a, _consts[6])) = r
	ab = *(*int32)(unsafe.Add(a, _consts[126]))
	if uint32(ab) < uint32(r) {
		goto u
	}
v:
	ac = 25704452
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	s = ad + 1
	*(*int32)(unsafe.Add(a, _consts[7])) = s
	ae = *(*int32)(unsafe.Add(a, _consts[127]))
	if uint32(s) <= uint32(ae) {
		b = o
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = s
	b = o
	goto f
r:
	*(*int32)(unsafe.Add(a, _consts[123])) = 148
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[125])) = 1
	K = *(*int64)(unsafe.Add(a, _consts[128]))
	if K == 0 {
		goto d
	}
	if J < K-I {
		goto d
	}
	e = n
	f = c
	goto b
u:
	*(*int32)(unsafe.Add(a, _consts[126])) = r
	goto v
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G != 0 {
		goto w
	}
x:
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	if ao != 0 {
		goto y
	}
z:
	aw = *(*int32)(unsafe.Add(a, _consts[4]))
	m.T0[aw].(func(*base.Module, int32))(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = F
	f = c
	goto b
m:
	B = A
	goto n
o:
	D = k + 4
	goto p
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[am].(func(*base.Module, int32))(m, G)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = m.T0[ap].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = 25704416
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = at - aq
	au = 25704452
	av = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, _consts[7])) = av - 1
	goto z
}
func Fn21732(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, h, b, aE, S, T, aF, U, c, d, aG, n, aH, aI, aJ, o int32
	var aK, aL, aM, aN, V, aO, aP, aQ, aR, aS, aT, W, t, X, Y, aU int32
	var aV, Z, k, aW, aa, aX, aY, aZ, a0, a1, a2, a3, a4, ab, a5, a6 int32
	var a7, a8, a9, ba, ac, bb, bc, bd, ad, be, bf, bg, ae, bh, bi, bj int32
	var bk, bl, e int32
	var bm, bn, af, bo, bp, bq, ag, br, u, v, bs, bt, w, ah, ai, bu int64
	var x, aj, y, p, z, ak, al, A, B, am, bv, C, bw, an, bx, q int64
	var ao, by, i, ap, bz, bA, bB, aq, bC, D, E, bD, bE, F, ar, as int64
	var bF, G, at, H, r, I, au, av, J, K, aw, bG, L, bH, ax, bI int64
	var s, ay, bJ, j, N, bK, O, bL, bM, az, bN, aA, bO, f, P, bP int64
	var bQ, aB, bR, aC, bS, g, aD, Q, R int64
	l = m.G0
	h = l + -64
	m.G0 = h
	b = l0 + 1216
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bm <= 0 {
		goto p
	}
	S = 1
q:
	if S&1 == 0 {
		goto r
	}
s:
	c = l0 + 1112
	d = l0 + 1056
	Fn22200(m, d)
	a = m.M
	af = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if aG&1 != 0 {
		i = af
		goto e
	}
	bo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if bo == 0 {
		i = af
		goto e
	}
	n = l0 + 1168
	bp = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bq = *(*int64)(unsafe.Add(a, uint32(d)))
	if bp == bq {
		goto t
	}
u:
	ag = Fn22202(m, d, n)
	a = m.M
	if ag < 0 {
		goto i
	}
	br = *(*int64)(unsafe.Add(a, uint32(c)+48))
	u = br + ag
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	if u < v {
		goto i
	}
	bs = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(n))) = bt
	w = base.I64_div_s(u, v)
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = u - w*v
	ah = 9223372036854775807
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bu = base.I64_div_s(ah, w)
	if bu < ai {
		goto v
	}
	x = ai * w
w:
	aj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	y = x + aj
	if base.B2i32(aj < 0)^base.B2i32(y < x) != 0 {
		goto x
	}
	p = y
y:
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if p < z {
		goto z
	}
	ak = z
A:
	if z == 0 {
		goto B
	}
	al = ak
C:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = al
i:
	A = 0
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if A < B {
		i = A
		goto e
	}
	am = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bv = *(*int64)(unsafe.Add(a, uint32(c)+48))
	C = am - bv
	if 0 <= B {
		q = C
		goto n
	}
	bw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	an = base.I64_div_s(B*-100, bw)
	if an == 0 {
		q = C
		goto n
	}
	bx = base.I64_div_s(an*am, int64(100))
	q = bx + C
n:
	ao = Fn22202(m, d, n)
	a = m.M
	if q <= ao {
		i = A
		goto e
	}
	by = base.I64_div_u_s(q-ao+999, int64(1000))
	i = by
e:
	ap = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if aJ&1 != 0 {
		j = ap
		goto f
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bz == 0 {
		j = ap
		goto f
	}
	o = l0 + 1272
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int64)(unsafe.Add(a, uint32(d)))
	if bA == bB {
		goto D
	}
E:
	aq = Fn22202(m, d, o)
	a = m.M
	if aq < 0 {
		goto j
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	D = bC + aq
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if D < E {
		goto j
	}
	bD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bE
	F = base.I64_div_s(D, E)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D - F*E
	ar = 9223372036854775807
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bF = base.I64_div_s(ar, F)
	if bF < as {
		goto F
	}
	G = as * F
G:
	at = *(*int64)(unsafe.Add(a, uint32(b)+40))
	H = G + at
	if base.B2i32(at < 0)^base.B2i32(H < G) != 0 {
		goto H
	}
	r = H
I:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if r < I {
		goto J
	}
	au = I
K:
	if I == 0 {
		goto L
	}
	av = au
M:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
j:
	J = 0
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	if J < K {
		j = J
		goto f
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	L = aw - bG
	if 0 <= K {
		s = L
		goto o
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ax = base.I64_div_s(K*-100, bH)
	if ax == 0 {
		s = L
		goto o
	}
	bI = base.I64_div_s(ax*aw, int64(100))
	s = bI + L
o:
	ay = Fn22202(m, d, o)
	a = m.M
	if s <= ay {
		j = J
		goto f
	}
	bJ = base.I64_div_u_s(s-ay+999, int64(1000))
	j = bJ
f:
	if i|j != 0 {
		goto N
	}
	O = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if a1&1 != 0 {
		f = O
		goto k
	}
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if bL == 0 {
		f = O
		goto k
	}
	bM = Fn22202(m, d, l0+1168)
	a = m.M
	az = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bN = *(*int64)(unsafe.Add(a, uint32(c)+48))
	aA = bM + bN
	if az <= aA {
		f = O
		goto k
	}
	bO = base.I64_div_u_s(az-aA+999, int64(1000))
	f = bO
k:
	P = 0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if a2&1 != 0 {
		g = P
		goto l
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bP == 0 {
		g = P
		goto l
	}
	bQ = Fn22202(m, d, l0+1272)
	a = m.M
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aC = bQ + bR
	if aB <= aC {
		g = P
		goto l
	}
	bS = base.I64_div_u_s(aB-aC+999, int64(1000))
	g = bS
l:
	if f|g == 0 {
		goto c
	}
	if g < f {
		goto O
	}
	aD = g
P:
	if f < g {
		goto Q
	}
	Q = g
R:
	if Q == 0 {
		goto S
	}
	R = Q
T:
	Fn21722(m, l0, 7, R, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if a4&8 == 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ab != 0 {
		goto U
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[129]))
	if a7 <= 0 {
		goto c
	}
V:
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = R
	Fn21522(m, l0, 8529023, l+-16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
c:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if a9 == 11 {
		e = 0
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ba&8 == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ac != 0 {
		goto W
	}
	bd = *(*int32)(unsafe.Add(a, _consts[129]))
	if bd <= 0 {
		goto g
	}
X:
	ad = 0
	Fn21522(m, l0, 8781010, ad)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bf == 11 {
		e = ad
		goto b
	}
g:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bg&8 == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if ae != 0 {
		goto Y
	}
	bj = *(*int32)(unsafe.Add(a, _consts[129]))
	if bj <= 0 {
		goto d
	}
Z:
	bk = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bk
	Fn21522(m, l0, 9006941, l+-32)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 11
	e = 0
b:
	m.G0 = h - -64
	return e
p:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	S = aE
	goto q
r:
	T = l0 + 1112
	bn = *(*int64)(unsafe.Add(a, uint32(T)+16))
	if bn <= 0 {
		goto aa
	}
	U = 1
ab:
	if U&1 == 0 {
		goto c
	}
	goto s
aa:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(T)+72)))
	U = aF
	goto ab
t:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aH == aI {
		goto i
	}
	goto u
v:
	x = ah
	goto w
x:
	p = y>>63 ^ int64(-9223372036854775807-1)
	goto y
z:
	ak = p
	goto A
B:
	al = p
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK == aL {
		goto j
	}
	goto E
F:
	G = ar
	goto G
H:
	r = H>>63 ^ int64(-9223372036854775807-1)
	goto I
J:
	au = r
	goto K
L:
	av = r
	goto M
N:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM != 12 {
		goto ac
	}
ad:
	if j < i {
		goto ae
	}
	N = j
af:
	Fn21722(m, l0, 7, N, d)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if W == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == -1 {
		goto m
	}
	X = W + 48
	Y = int32(uint32(t) >> 6)
	aU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if uint32(Y) < uint32(aU) {
		goto ag
	}
m:
	k = 81
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aW&8 == 0 {
		e = k
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aa != 0 {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[129]))
	if aZ <= 0 {
		e = k
		goto b
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(h))) = N
	Fn21522(m, l0, 8529060, h)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	e = k
	goto b
ac:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aN&8 == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if V != 0 {
		goto aj
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[129]))
	if aQ <= 0 {
		goto h
	}
ak:
	aR = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aR
	Fn21522(m, l0, 9006941, l+-48)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 12
	goto ad
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aO <= 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, _consts[129]))
	if 0 < aP {
		goto ak
	}
	goto h
a:
	return 0
ae:
	N = i
	goto af
ag:
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = aV + Y<<3
	bK = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bK & base.I64_rotl(int64(-2), base.I64_extend_i32_u(t))
	goto m
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aX <= 0 {
		e = k
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, _consts[129]))
	if 0 < aY {
		goto ai
	}
	e = k
	goto b
O:
	aD = f
	goto P
Q:
	Q = f
	goto R
S:
	R = aD
	goto T
U:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if a5 <= 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[129]))
	if 0 < a6 {
		goto V
	}
	goto c
W:
	bb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if bb <= 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, _consts[129]))
	if 0 < bc {
		goto X
	}
	goto g
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if bh <= 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, _consts[129]))
	if 0 < bi {
		goto Z
	}
	goto d
	goto d
}
func Fn22108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b, r, f, P, x, j, l, h, Q, n, R, c, S, y, z int32
	var o, T, U, V, A, B, C, W, X, D, p, Y, Z, aa, E, F int32
	var G, ab, ac, H, ad, ae, af, s, d, I, ag, t, J, ah, ai, aj int32
	var ak, al, am, an, ao, u, ap, aq, ar, as, K, L, v, at, w, au int32
	var av, g, q, aw, ax, N, k, ay, az, aA, e, aB, aC, i int32
	_, _, _ = ai, ak, am
	O = m.G0
	b = O - 336
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(r)+32))
	Fn15013(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+120)) = 0
	x = 2147483647
	if uint32(x) <= uint32(l3) {
		goto l
	}
	j = l3
m:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if l == 0 {
		goto n
	}
	if l == j {
		goto o
	}
	if j < l {
		i = 43
		goto d
	}
	h = l
g:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = Fn13562(m, Q, l2, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < n {
		goto p
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c != 0 {
		goto q
	}
	d = base.B2i32(n <= 0)
b:
	switch d {
	case 0:
		e = 9109956
		goto c
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	case 9:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	default:
	}
	e = 8641305
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aB = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	Fn21514(m, l1, 8957245, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
h:
	i = 55
d:
	m.G0 = b + 336
	return i
a:
	return 0
l:
	j = x
	goto m
n:
	h = j
	goto g
o:
	h = j
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
	i = 0
	goto d
B:
	e = 9132244
	goto c
A:
	e = 9131531
	goto c
z:
	e = 9127860
	goto c
y:
	e = 9023514
	goto c
x:
	e = 9030279
	goto c
w:
	e = 9069853
	goto c
u:
	e = 9064927
	goto c
r:
	u = Fn15016(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(aq)
	ar = Fn15869(m, 6)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 9079843
	K = 256
	L = b + 80
	v = Fn21683(m, L, K, 8562068, b - -64)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if uint32(v) <= 253 {
		goto C
	}
	g = L
	q = K
D:
	Fn15022(m, u, g, q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ax == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	Fn21514(m, l1, 8572013, b+48)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto h
v:
	I = 81
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ag == I {
		goto G
	}
	t = *(*int32)(unsafe.Add(a, _consts[26]))
	J = Fn15016(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if J != 0 {
		goto H
	}
	if t != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 9083529
	am = Fn21683(m, b+80, 256, 8580673, b+32)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 80
	Fn21514(m, l1, 8957245, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	i = 81
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+120)) = 1
	i = 81
	goto d
q:
	if 0 < n {
		s = 0
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S != 0 {
		goto J
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+124))
	switch y - 1 {
	case 0:
		s = y
		goto e
	case 1:
		goto f
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if z == 3 {
		goto K
	}
	D = z
L:
	if D == 2 {
		goto M
	}
N:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	H = ac - 4
	if uint32(H) < 5 {
		goto O
	}
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if ad&2 == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if ae != 0 {
		goto f
	}
	d = 6
	goto b
e:
	d = s
	goto b
J:
	d = 1
	goto b
O:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[132]))))
	s = af
	goto e
f:
	d = 5
	goto b
K:
	o = *(*int32)(unsafe.Add(a, uint32(c)+40))
	T = Fn14302(m, o, 1)
	a = m.M
	if T != 0 {
		goto P
	}
	U = Fn14302(m, o, 2)
	a = m.M
	if U != 0 {
		goto Q
	}
	V = Fn14302(m, o, 4)
	a = m.M
	if V != 0 {
		goto R
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+52))
	D = X
	goto L
P:
	d = 2
	goto b
Q:
	d = 3
	goto b
R:
	A = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if A == 3 {
		goto S
	}
	B = 5
T:
	if A == 2 {
		goto U
	}
	C = B
V:
	d = C
	goto b
S:
	B = 8
	goto T
U:
	C = 7
	goto V
M:
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Y = Fn14302(m, p, 2)
	a = m.M
	if Y != 0 {
		goto W
	}
	Z = Fn14302(m, p, 1)
	a = m.M
	if Z != 0 {
		goto X
	}
	aa = Fn14302(m, p, 4)
	a = m.M
	if aa != 0 {
		goto Y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab != 0 {
		goto j
	}
	goto N
W:
	d = 3
	goto b
X:
	d = 2
	goto b
Y:
	E = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if E == 3 {
		goto Z
	}
	F = 5
aa:
	if E == 2 {
		goto ab
	}
	G = F
ac:
	d = G
	goto b
Z:
	F = 8
	goto aa
ab:
	G = 7
	goto ac
G:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	i = I
	goto d
H:
	ai = Fn22083(m, J, b+80, 256)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto i
I:
	ak = Fn22183(m, t, b+80, 256)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto i
C:
	w = b + 80 + v
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(au)
	av = 8250
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(av)
	g = w + 2
	q = 254 - v
	goto D
E:
	if u != 0 {
		goto ad
	}
	N = 8590050
ae:
	if u != 0 {
		goto af
	}
	k = 8
ag:
	if uint32(k) < uint32(q) {
		goto ah
	}
	if q != 0 {
		goto ai
	}
k:
	goto F
ad:
	N = 8590163
	goto ae
af:
	k = 13
	goto ag
ah:
	if k != 0 {
		goto aj
	}
ak:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(g+k))) = uint8(ay)
	goto k
aj:
	base.MemoryCopy(m, g, N, k)
	goto ak
ai:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(az)
	goto k
}
func Fn22407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, W, X, c, o, p, Y, g, q, r, Z, aa, h, ab, i, e int32
	var s, ac, t, u, ad, ae, v, w, x, y, z, A, B, C, D, E int32
	var F, G, j, d, af, H, I, ag, ah, J, K, ai, b, f, k, aj int32
	var l, ak, L, N, O, P, Q, R, S, al, am, T, an, U, ao, ap int32
	var aq, V, ar, as int32
	n = 0
	W = m.G0
	m.G0 = W - 32
	X = m.G0
	if X < n {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if o != 0 {
		goto e
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < ab {
		goto g
	}
h:
	as = m.G0
	m.G0 = as + 32
	return 1
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if p != 0 {
		h = p
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if Y <= 0 {
		h = o
		goto b
	}
	g = c + 28
	q = 0
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	r = q + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if r < Z {
		g = g + 4
		q = r
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	h = aa
b:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h - 1
	goto f
g:
	i = n
j:
	e = 2
	s = i << (uint(e) % 32)
	ac = *(*int32)(unsafe.Add(a, uint32(l0+276+s)))
	t = ac << (uint(e) % 32)
	u = *(*int32)(unsafe.Add(a, uint32(l0+248+t)))
	ad = *(*int32)(unsafe.Add(a, uint32(u)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(u)+20))
	v = l1 + s
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = int32(*(*int16)(unsafe.Add(a, uint32(w))))
	y = t + (c + 28)
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if x != z {
		goto k
	}
	j = 0
l:
	d = *(*int32)(unsafe.Add(a, uint32(c+100+ad<<(uint(e)%32))))
	af = *(*int32)(unsafe.Add(a, uint32(c+84+ae<<(uint(e)%32))))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if H+3 < j {
		goto m
	}
n:
	J = 2
	K = af + j<<(uint(J)%32)
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
	b = 0
	f = 62
	k = 23883684
o:
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(w+aj<<1))))
	if l != 0 {
		goto p
	}
	if f == 0 {
		goto q
	}
	U = b + 1
r:
	b = U
	f = f - 1
	k = k + 4
	goto o
k:
	A = x - z
	B = A >> 31
	C = 0
	D = A ^ B - B
s:
	E = 1
	F = C + E
	G = int32(uint32(D) >> (uint(E) % 32))
	if G != 0 {
		C = F
		D = G
		goto s
	}
	j = F
	goto l
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = 6
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	m.T0[ag].(func(*base.Module, int32))(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		goto n
	}
t:
	return 0
a:
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(ap))))
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	V = i + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if V < ar {
		i = V
		goto j
	}
	goto h
q:
	if b < 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	goto a
p:
	if 16 <= b {
		goto u
	}
	P = b
v:
	Q = base.I32_extend16_s(l) >> 15
	R = 33 - base.I32_clz(int32(uint32((l^Q-Q)&65534)>>1))
	if H+J < R {
		goto w
	}
c:
	T = d + P<<6 + R<<2
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
	if f == 0 {
		goto a
	}
	U = 0
	goto r
u:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+960))
	L = b - 31
	if uint32(L) <= uint32(b) {
		goto x
	}
	N = 0
y:
	O = N + 15
	*(*int32)(unsafe.Add(a, uint32(d)+960)) = ak + int32(uint32(O)>>4) + 1
	P = b - O&2147483632 - 16
	goto v
x:
	N = L
	goto y
w:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = 6
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	m.T0[al].(func(*base.Module, int32))(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto t
	}
	goto c
	goto c
}
func Fn22472(m *base.Module, l0 int32) {
	a := m.M
	var X, n, l, c, o, p, q, r, s, t, Y, u, Z, aa, ab, ac int32
	var v, ad, ae, h, w, af, ag, ah, x, ai, y, aj, f, d, b, g int32
	var i, e, ak, z, A, al, B, C, am, D, an, ao, E, F, G, H int32
	var I, J, K, L, j, k, N, O, P, Q, R, S, ap, T, U, aq int32
	var V, W int32
	X = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	n = *(*int32)(unsafe.Add(a, uint32(X)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if l == 1 {
		goto c
	}
	if uint32(l-5) <= 4294967291 {
		goto d
	}
e:
	v = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if n != 0 {
		goto f
	}
	h = 3
g:
	w = ae << (uint(h) % 32)
	af = base.I32_div_s(int32(int64(ad)+int64(w))-1, w)
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	x = ah << (uint(h) % 32)
	ai = base.I32_div_s(int32(int64(ag)+int64(x))-1, x)
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if aj <= y {
		goto a
	}
	f = l0 + 276
	d = v
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0+248+d<<2)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g << (uint(h) % 32)
	e = g * i
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = base.I32_rem_u_s(ak, g)
	if z != 0 {
		goto i
	}
	A = g
j:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	al = *(*int32)(unsafe.Add(a, uint32(b)+32))
	B = base.I32_rem_u_s(al, i)
	if B != 0 {
		goto k
	}
	C = i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	am = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 11 <= am+e {
		goto m
	}
n:
	if e <= 0 {
		goto b
	}
	E = e & 3
	if E != 0 {
		goto o
	}
	J = e
p:
	if uint32(e) < 4 {
		goto b
	}
	K = J + 4
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = L + j
	k = 2
	*(*int32)(unsafe.Add(a, uint32(f+L<<(uint(k)%32)))) = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = N + j
	*(*int32)(unsafe.Add(a, uint32(f+N<<(uint(k)%32)))) = d
	O = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = O + j
	*(*int32)(unsafe.Add(a, uint32(f+O<<(uint(k)%32)))) = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = P + j
	*(*int32)(unsafe.Add(a, uint32(f+P<<(uint(k)%32)))) = d
	Q = 4
	R = K - Q
	if Q < R {
		K = R
		goto q
	}
b:
	S = d + 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if S < ap {
		d = S
		goto h
	}
a:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if 0 < T {
		goto r
	}
s:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	if n != 0 {
		goto t
	}
	p = 8
u:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 4294967297
	q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	s = base.I32_rem_u_s(q, r)
	if s != 0 {
		goto v
	}
	t = r
w:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = 0
	goto a
t:
	p = o
	goto u
v:
	t = s
	goto w
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 26
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+28)) = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.T0[ab].(func(*base.Module, int32))(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto e
	}
x:
	return
f:
	h = v
	goto g
i:
	A = z
	goto j
k:
	C = B
	goto l
m:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 13
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	m.T0[an].(func(*base.Module, int32))(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto x
	}
	goto n
o:
	F = E
y:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = G + H
	*(*int32)(unsafe.Add(a, uint32(f+G<<2))) = d
	I = F - H
	if I != 0 {
		F = I
		goto y
	}
	J = e & -4
	goto p
r:
	U = 65535
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+264))
	V = aq * T
	if U <= V {
		goto z
	}
	W = V
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = W
	goto s
z:
	W = U
	goto A
}
func Fn22540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, d, e, f, g, h, al, am, an, ao, r, s, t, u, v, w int32
	var x, y, i, z, ap, A, L, aq, ar, N, as, at, O, au, av, aw int32
	var ax, ay, j, B, C, D, E, k, P, l, n, o, F, Q, G, az int32
	var c, R, aA, aB, S, aC, H, aD, p, T, aE, aF, U, V, aG, aH int32
	var q, I, aI, W, aJ, aK, aL, aM, X, aN, aO, aP, aQ, Y, Z, aa int32
	var ab, ac, ad, ae, af, ag, aR, ah, ai, aS, aT, aj, aU, J, aV, ak int32
	var aW, aX, aY, aZ, a0, K int32
	if 0 < l4 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
		e = *(*int32)(unsafe.Add(a, uint32(d)+32))
		f = *(*int32)(unsafe.Add(a, uint32(d)+28))
		g = *(*int32)(unsafe.Add(a, uint32(d)+24))
		h = *(*int32)(unsafe.Add(a, uint32(d)+20))
		al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		an = *(*int32)(unsafe.Add(a, uint32(l1)))
		ao = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		r = l2
		s = l3
		t = l4
		u = ao
		for {
			v = r << 2
			w = *(*int32)(unsafe.Add(a, uint32(al+v)))
			x = *(*int32)(unsafe.Add(a, uint32(v+am)))
			y = *(*int32)(unsafe.Add(a, uint32(v+an)))
			i = *(*int32)(unsafe.Add(a, uint32(s)))
			if i&3 != 0 {
				z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
				ap = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
				A = 2
				L = ap << (uint(A) % 32)
				aq = *(*int32)(unsafe.Add(a, uint32(f+L)))
				ar = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
				N = ar << (uint(A) % 32)
				as = *(*int32)(unsafe.Add(a, uint32(e+N)))
				at = int32(*(*uint8)(unsafe.Add(a, uint32(z+(b+(aq+as)>>16)))))
				O = 3
				au = *(*int32)(unsafe.Add(a, uint32(h+L)))
				av = int32(*(*uint8)(unsafe.Add(a, uint32(b+au+z))))
				aw = *(*int32)(unsafe.Add(a, uint32(N+g)))
				ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+aw+z))))
				ay = at<<(uint(O)%32)&2016 | av<<8&63488 | int32(uint32(ax)>>(uint(O)%32))
				*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ay)
				j = 1
				B = w + j
				C = x + j
				D = y + j
				E = i + A
				k = u - j
			} else {
				B = w
				C = x
				D = y
				E = i
				k = u
			}
			P = int32(uint32(k) >> 1)
			if P != 0 {
				l = B
				n = C
				o = D
				F = E
				Q = P
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
					az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					c = 2
					R = az << (uint(c) % 32)
					aA = *(*int32)(unsafe.Add(a, uint32(f+R)))
					aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
					S = aB << (uint(c) % 32)
					aC = *(*int32)(unsafe.Add(a, uint32(e+S)))
					H = 16
					aD = int32(*(*uint8)(unsafe.Add(a, uint32(G+(b+(aA+aC)>>(uint(H)%32))))))
					p = 3
					T = 2016
					aE = *(*int32)(unsafe.Add(a, uint32(R+h)))
					aF = int32(*(*uint8)(unsafe.Add(a, uint32(b+aE+G))))
					U = 8
					V = 63488
					aG = *(*int32)(unsafe.Add(a, uint32(g+S)))
					aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+aG+G))))
					q = 1
					I = int32(*(*uint8)(unsafe.Add(a, uint32(o+q))))
					aI = int32(*(*uint8)(unsafe.Add(a, uint32(l+q))))
					W = aI << (uint(c) % 32)
					aJ = *(*int32)(unsafe.Add(a, uint32(h+W)))
					aK = int32(*(*uint8)(unsafe.Add(a, uint32(I+(b+aJ)))))
					aL = *(*int32)(unsafe.Add(a, uint32(W+f)))
					aM = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
					X = aM << (uint(c) % 32)
					aN = *(*int32)(unsafe.Add(a, uint32(e+X)))
					aO = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aL+aN)>>(uint(H)%32)+I))))
					aP = *(*int32)(unsafe.Add(a, uint32(X+g)))
					aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aP+I))))
					*(*int32)(unsafe.Add(a, uint32(F))) = aD<<(uint(p)%32)&T | aF<<(uint(U)%32)&V | int32(uint32(aH)>>(uint(p)%32)) | (aK<<(uint(U)%32)&V|aO<<(uint(p)%32)&T|int32(uint32(aQ)>>(uint(p)%32)))<<(uint(H)%32)
					Y = l + c
					Z = n + c
					aa = o + c
					ab = F + 4
					ac = Q - q
					if ac != 0 {
						l = Y
						n = Z
						o = aa
						F = ab
						Q = ac
						continue
					}
					break
					break
				}
				ad = Y
				ae = Z
				af = aa
				ag = ab
			} else {
				ad = B
				ae = C
				af = D
				ag = E
			}
			if k&1 != 0 {
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
				ah = 2
				ai = aR << (uint(ah) % 32)
				aS = *(*int32)(unsafe.Add(a, uint32(f+ai)))
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
				aj = aT << (uint(ah) % 32)
				aU = *(*int32)(unsafe.Add(a, uint32(e+aj)))
				J = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
				aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aS+aU)>>16+J))))
				ak = 3
				aW = *(*int32)(unsafe.Add(a, uint32(ai+h)))
				aX = int32(*(*uint8)(unsafe.Add(a, uint32(b+aW+J))))
				aY = *(*int32)(unsafe.Add(a, uint32(aj+g)))
				aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+aY+J))))
				a0 = aV<<(uint(ak)%32)&2016 | aX<<8&63488 | int32(uint32(aZ)>>(uint(ak)%32))
				*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(a0)
			} else {
			}
			K = 1
			if uint32(K) < uint32(t) {
				r = r + K
				s = s + 4
				t = t - K
				u = k
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, aa, i, ab, ac, ad, j, ae, af, ag, w, ah, ai, aj, b, ak int32
	var al, am, x, y, c, l, z, n, an, ao, ap, aq, A, ar, B, f int32
	var o, d, C, p, q, r, s, D, t, E, u, F, G, H, I, k int32
	var J, K, L, N, as, O, v, at, au, av, P, aw, ax, ay, az, Q int32
	var aA, R, S, T, aB, U, aC, aD, aE, aF, V, aG, aH, aI, W, aJ int32
	var aK, e, X, aL, aM, aN, Y, aO, Z, g int32
	h = 0
	aa = m.G0
	i = aa - 16
	m.G0 = i
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < ab {
		g = h
		goto c
	}
	if 24 <= uint32(l1) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+72))
	j = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+56))
	w = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if j == w {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	b = m.T0[aj].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	am = al | 16
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(am)
	x = b + 100
	y = b + l1<<2 + 4
	l = j
	n = j
	c = l
	z = n
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if an&8 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if A == 127 {
		goto j
	}
	v = A
k:
	at = v + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(at)
	*(*uint8)(unsafe.Add(a, uint32(x+l1))) = uint8(v)
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	av = au & 244
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(av)
	P = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if P < aw {
		e = P
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+124))
	m.T0[ay].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Q = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q < aA {
		e = Q
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if R&20 == 4 {
		goto l
	}
	S = -12
m:
	T = S & R
	aB = T | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aB)
	U = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if U < aC {
		e = U
		goto b
	}
	if T&2 == 0 {
		goto n
	}
o:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	e = aK
b:
	if e == c {
		goto p
	}
	X = z
q:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	m.T0[aM].(func(*base.Module, int32))(m, b)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Y = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aO <= Y {
		goto r
	}
	Z = Y
s:
	g = Z
c:
	m.G0 = i + 16
	return g
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	g = h
	goto c
a:
	return 0
e:
	g = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	g = h
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+128))
	m.T0[ap].(func(*base.Module, int32, int32))(m, b, i+12)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
j:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(ar)
	B = 0
t:
	f = int32(*(*int8)(unsafe.Add(a, uint32(b)+124)))
	o = 127
	d = 0
	C = -1
u:
	p = b + d
	q = int32(*(*int8)(unsafe.Add(a, uint32(p+102))))
	r = int32(*(*int8)(unsafe.Add(a, uint32(p+101))))
	s = int32(*(*int8)(unsafe.Add(a, uint32(p+100))))
	D = base.B2i32(f < s) & base.B2i32(s < o)
	if D != 0 {
		goto v
	}
	t = o
w:
	E = base.B2i32(f < r) & base.B2i32(r < t)
	if E != 0 {
		goto x
	}
	u = t
y:
	F = base.B2i32(f < q) & base.B2i32(q < u)
	if F != 0 {
		goto z
	}
	G = u
A:
	if D != 0 {
		goto B
	}
	H = C
C:
	if E != 0 {
		goto D
	}
	I = H
E:
	if F != 0 {
		goto F
	}
	k = I
G:
	J = d + 3
	if J != 24 {
		o = G
		d = J
		C = k
		goto u
	}
	if k < 0 {
		O = f
		goto H
	}
	K = 1
	L = f + K
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(k+x))) = uint8(L)
	N = B + K
	if N != 24 {
		B = N
		goto t
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	O = as
H:
	v = O + 1
	goto k
v:
	t = s
	goto w
x:
	u = r
	goto y
z:
	G = q
	goto A
B:
	H = d
	goto C
D:
	I = d + 1
	goto E
F:
	k = d + 2
	goto G
l:
	S = -10
	goto m
n:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+128))
	m.T0[aE].(func(*base.Module, int32, int32))(m, b, l2)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	V = 0
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V < aG {
		e = V
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	aI = aH | 6
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(aI)
	W = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W < aJ {
		e = W
		goto b
	}
	goto o
p:
	if w < c {
		l = c - 1
		n = c
		c = l
		z = n
		goto g
	}
	X = c
	goto q
r:
	Z = X
	goto s
}
func Fn23128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, aC, aD, k, aE, C, D, E, F, aF, aG, aH, e, aI, aJ, aK int32
	var c, aL, aM, aN, aO, aP, h, l, G, aQ, n, H, aR, I, q, aS int32
	var r, J, K, aT, L, aU, aV, N, aW, O, g, f, P, aX, o, Q int32
	var aY, R, s, aZ, t, S, T, a0, U, a1, a2, V, a3, W, a4, p int32
	var X, a5, Y, u, a6, v, Z, aa, a7, ab, a8, a9, ac, ba, ad, ae int32
	var af, ag, ah, bb, bc, ai, aj, w, bd, be, ak, al, x, bf, am, an int32
	var ao, ap, bg, bh, aq, ar, y, bi, bj, as, at, z, bk, au, av, aw int32
	var ax, bl, bm, ay, az, A, bn, bo, aA, aB, B, bp, d, i, j, bq int32
	b = 0
	aC = m.G0
	m.G0 = aC - 32
	aD = m.G0
	if aD < b {
		goto k
	}
	k = Fn12170(m, l1, 23897672, 23894368, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto d
	}
	if k == 0 {
		j = b
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		j = b
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if D == 0 {
		j = b
		goto b
	}
	E = 8
	F = 0
	aF = Fn23644(m, C+E, D+E, F)
	a = m.M
	if aF == F {
		j = b
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+156))
	e = m.T0[aH].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+156))
	c = m.T0[aK].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto d
	}
	if c == e {
		i = 1
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2424)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2424)))
	if aM != aN {
		d = b
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2425)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2425)))
	if aO != aP {
		d = b
		goto a
	}
	h = 0
l:
	l = h + e
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l+8))))
	if G&1 != 0 {
		goto m
	}
	n = h + c
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n+8))))
	if H&1 != 0 {
		d = b
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l+12)))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto n
	}
	q = I >> 5
o:
	aS = *(*int32)(unsafe.Add(a, uint32(n+12)))
	r = base.I32_extend16_s(H)
	if r < 0 {
		goto p
	}
	J = r >> 5
q:
	if q != J {
		d = b
		goto a
	}
	K = l + 4
	aT = *(*int32)(unsafe.Add(a, uint32(n+20)))
	if r&2 != 0 {
		goto r
	}
	L = aT
s:
	aU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(K)+4)))
	if aV&2 != 0 {
		goto t
	}
	N = aU
u:
	aW = Fn28009(m, N, L, q<<1)
	a = m.M
	if base.B2i32(aW == 0) == 0 {
		d = b
		goto a
	}
v:
	O = h - -64
	if O != 1856 {
		h = O
		goto l
	}
	g = 0
w:
	f = g + e
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f+2044))))
	if P&1 != 0 {
		goto x
	}
	o = g + c
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(o+2044))))
	if Q&1 != 0 {
		d = b
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+2048)))
	R = base.I32_extend16_s(P)
	if R < 0 {
		goto y
	}
	s = R >> 5
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(o+2048)))
	t = base.I32_extend16_s(Q)
	if t < 0 {
		goto A
	}
	S = t >> 5
B:
	if s != S {
		d = b
		goto a
	}
	T = f + 2040
	a0 = *(*int32)(unsafe.Add(a, uint32(o+2056)))
	if t&2 != 0 {
		goto C
	}
	U = a0
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	if a2&2 != 0 {
		goto E
	}
	V = a1
F:
	a3 = Fn28009(m, V, U, s<<1)
	a = m.M
	if base.B2i32(a3 == 0) == 0 {
		d = b
		goto a
	}
G:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(f+2236))))
	if W&1 != 0 {
		goto H
	}
	p = g + c
	X = int32(*(*uint16)(unsafe.Add(a, uint32(p+2236))))
	if X&1 != 0 {
		d = b
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f+2240)))
	Y = base.I32_extend16_s(W)
	if Y < 0 {
		goto I
	}
	u = Y >> 5
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(p+2240)))
	v = base.I32_extend16_s(X)
	if v < 0 {
		goto K
	}
	Z = v >> 5
L:
	if u != Z {
		d = b
		goto a
	}
	aa = f + 2232
	a7 = *(*int32)(unsafe.Add(a, uint32(p+2248)))
	if v&2 != 0 {
		goto M
	}
	ab = a7
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+4)))
	if a9&2 != 0 {
		goto O
	}
	ac = a8
P:
	ba = Fn28009(m, ac, ab, u<<1)
	a = m.M
	if base.B2i32(ba == 0) == 0 {
		d = b
		goto a
	}
Q:
	ad = g - -64
	if ad != 192 {
		g = ad
		goto w
	}
	ae = 1928
	af = e + ae
	ag = c + ae
	ah = 9357320
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	switch bb {
	case 0:
		w = ah
		goto e
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	bq = m.G0
	m.G0 = bq + 32
	return j
b:
	goto U
d:
	return 0
c:
	j = i
	goto b
a:
	i = d
	goto c
m:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(h+c+8))))
	if aQ&1 != 0 {
		goto v
	}
	i = 0
	goto c
n:
	q = aR
	goto o
p:
	J = aS
	goto q
r:
	L = n + 10
	goto s
t:
	N = l + 10
	goto u
x:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(g+c+2044))))
	if aX&1 != 0 {
		goto G
	}
	i = 0
	goto c
y:
	s = aY
	goto z
A:
	S = aZ
	goto B
C:
	U = o + 2046
	goto D
E:
	V = f + 2046
	goto F
H:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(g+c+2236))))
	if a4&1 != 0 {
		goto Q
	}
	i = 0
	goto c
I:
	u = a5
	goto J
K:
	Z = a6
	goto L
M:
	ab = p + 2238
	goto N
O:
	ac = f + 2238
	goto P
V:
	if base.B2i32(bf == 0) == 0 {
		d = b
		goto a
	}
	am = 1964
	an = e + am
	ao = c + am
	ap = 9357320
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	switch bg {
	case 0:
		y = ap
		goto f
	case 1:
		goto W
	case 2:
		goto X
	default:
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bf = Fn28015(m, w, x)
	a = m.M
	goto V
Z:
	x = e + 1947
	goto g
e:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	switch bd {
	case 0:
		x = ah
		goto g
	case 1:
		goto Z
	case 2:
		goto aa
	default:
		goto T
	}
R:
	w = c + 1947
	goto e
S:
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if ai != 0 {
		goto ab
	}
	aj = 9357320
ac:
	w = aj
	goto e
ab:
	aj = ai
	goto ac
aa:
	be = *(*int32)(unsafe.Add(a, uint32(af)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if ak != 0 {
		goto ad
	}
	al = 9357320
ae:
	x = al
	goto g
ad:
	al = ak
	goto ae
af:
	if base.B2i32(bk == 0) == 0 {
		d = b
		goto a
	}
	au = 2000
	av = e + au
	aw = c + au
	ax = 9357320
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+4)))
	switch bl {
	case 0:
		A = ax
		goto h
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bk = Fn28015(m, y, z)
	a = m.M
	goto af
aj:
	z = e + 1983
	goto i
f:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(an)+4)))
	switch bi {
	case 0:
		z = ap
		goto i
	case 1:
		goto aj
	case 2:
		goto ak
	default:
		goto Y
	}
W:
	y = c + 1983
	goto f
X:
	bh = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if aq != 0 {
		goto al
	}
	ar = 9357320
am:
	y = ar
	goto f
al:
	ar = aq
	goto am
ak:
	bj = *(*int32)(unsafe.Add(a, uint32(an)+28))
	as = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if as != 0 {
		goto an
	}
	at = 9357320
ao:
	z = at
	goto i
an:
	at = as
	goto ao
ap:
	d = base.B2i32(bp == 0)
	goto a
j:
	bp = Fn28015(m, A, B)
	a = m.M
	goto ap
aq:
	B = e + 2019
	goto j
h:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(av)+4)))
	switch bn {
	case 0:
		B = ax
		goto j
	case 1:
		goto aq
	case 2:
		goto ar
	default:
		goto ai
	}
ag:
	A = c + 2019
	goto h
ah:
	bm = *(*int32)(unsafe.Add(a, uint32(aw)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if ay != 0 {
		goto as
	}
	az = 9357320
at:
	A = az
	goto h
as:
	az = ay
	goto at
ar:
	bo = *(*int32)(unsafe.Add(a, uint32(av)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if aA != 0 {
		goto au
	}
	aB = 9357320
av:
	B = aB
	goto j
au:
	aB = aA
	goto av
}
func Fn23579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, p, b, z, q, A, h, B, ai, C, r, s, c, D, i int32
	var E, aj, F, ak, j, al, am, G, H, I, an, J, K, f, t, u int32
	var k, L, N, g, l, O, P, Q, R, ao, ap, S, T, aq, ar, U int32
	var v, V, W, w, X, Y, Z, aa, ab, ac, as, at, ad, ae, x, n int32
	var au, af, y, o, av, ag, ah, aw int32
	d = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if e < d {
		goto e
	}
	J = e
	K = d
f:
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if f <= 0 {
		goto a
	}
	t = base.I32_extend16_s(K)
	u = base.I32_extend16_s(J)
	k = 0
	if f != 1 {
		goto g
	}
	X = k
	Y = k
h:
	Z = 2
	aa = Y << (uint(Z) % 32)
	ab = 4
	ac = aa + (l0 + (u-t)<<(uint(Z)%32) + ab)
	as = *(*int32)(unsafe.Add(a, uint32(ac)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+ab+aa)))
	ad = as - (X + at)
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad & 268435455
	ae = ad
i:
	if 0 <= ae {
		goto a
	}
	x = 2
	n = u<<(uint(x)%32) + f<<(uint(x)%32) - t<<(uint(x)%32) + l0 + 4
j:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	af = au - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = af & 268435455
	if af < 0 {
		n = n + 4
		goto j
	}
a:
	y = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < y {
		goto k
	}
	if y != 0 {
		goto b
	}
c:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(aw)
b:
	return
l:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = d - e
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	z = p + b
	if 128 < z {
		goto l
	}
	if b <= 0 {
		goto d
	}
	if b&3 == 0 {
		goto m
	}
	q = 2
	A = b & 3
	h = l0 + b<<(uint(q)%32)
	B = A
n:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+(d<<(uint(q)%32)-e<<(uint(q)%32))))) = ai
	C = B - 1
	if C != 0 {
		h = h - 4
		B = C
		goto n
	}
	r = b - A
o:
	if uint32(b) < 4 {
		goto d
	}
	s = 2
	c = r<<(uint(s)%32) + l0 - 12
	D = r + 4
p:
	i = c + (d<<(uint(s)%32) - e<<(uint(s)%32))
	E = 12
	aj = *(*int32)(unsafe.Add(a, uint32(c+E)))
	*(*int32)(unsafe.Add(a, uint32(i+E))) = aj
	F = 8
	ak = *(*int32)(unsafe.Add(a, uint32(c+F)))
	*(*int32)(unsafe.Add(a, uint32(i+F))) = ak
	j = 4
	al = *(*int32)(unsafe.Add(a, uint32(c+j)))
	*(*int32)(unsafe.Add(a, uint32(i+j))) = al
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(i))) = am
	G = D - j
	if j < G {
		c = c - 16
		D = G
		goto p
	}
d:
	H = p << 2
	if H != 0 {
		goto q
	}
r:
	I = d - p
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(z)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	J = an
	K = I
	goto f
m:
	r = b
	goto o
q:
	base.MemoryFill(m, l0+4, int32(0), H)
	goto r
g:
	L = 2
	N = 8
	g = u<<(uint(L)%32) - t<<(uint(L)%32) + l0 + N
	l = l1 + N
	O = k
	P = k
s:
	Q = 4
	R = g - Q
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	ap = *(*int32)(unsafe.Add(a, uint32(l-Q)))
	S = ao - (O + ap)
	T = 268435455
	*(*int32)(unsafe.Add(a, uint32(R))) = S & T
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	U = 31
	v = aq - (ar + int32(uint32(S)>>(uint(U)%32)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v & T
	V = int32(uint32(v) >> (uint(U) % 32))
	W = 8
	w = P + 2
	if f&32766 != w {
		g = g + W
		l = l + W
		O = V
		P = w
		goto s
	}
	if f&1 == 0 {
		ae = v
		goto i
	}
	X = V
	Y = w
	goto h
k:
	o = y
t:
	av = *(*int32)(unsafe.Add(a, uint32(l0+o&65535<<2)))
	if av != 0 {
		goto b
	}
	ag = 1
	ah = o - ag
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ah)
	if ag < base.I32_extend16_s(o) {
		o = ah
		goto t
	}
	goto c
	goto c
}
func Fn23695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, an, b, B, ao, ap, aq, ar, C, n, as, at, D, au, av, aw int32
	var ax, E, F, k, G, ay, g, H, o, az, aA, aB, aC, I, J, aD int32
	var aE, p, K, h, L, aF, d, q, r, aG, i, aH, N, O, aI, P int32
	var Q, aJ, aK, s, R, S, t, aL, l, T, c, aM, aN, u, U, aO int32
	var V, aP, v, w, W, x, X, Y, aQ, aR, aS, aT, aU, y, Z, aa int32
	var aV, ab, ac, aW, aX, aY, aZ, ad, a0, ae, a1, a2, af, ag, a3, e int32
	var a4 int32
	var ah, ai, aj, ak, al, am, z, A, a5, j, a6, a7, a8, a9, ba int64
	_, _ = aJ, aY
	f = 0
	an = m.G0
	b = an - 80
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	m.T0[ap].(func(*base.Module, int32, int32, int32, int32))(m, B, l1, l2, l3)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar <= 0 {
		goto g
	}
h:
	m.G0 = b + 80
	return
a:
	return
g:
	C = l2 + 96
	n = l0 + 124
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if as == 0 {
		goto i
	}
	D = Fn23899(m, C, l1, l0+124, l3)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if av == 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = aw + ax - 1
k:
	F = D
	k = E - D
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ay = m.G0
	g = ay + -64
	m.G0 = g
	if k < 0 {
		c = f
		goto d
	}
	H = int32(*(*int8)(unsafe.Add(a, uint32(n)+697)))
	if k < H {
		goto m
	}
	o = H
n:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+20))
	aB = m.T0[aA].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto e
	}
	ah = 0
	I = 17
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = aD + aE
	K = J + p - 1
	if I <= K {
		goto o
	}
	h = K
p:
	if 0 <= h {
		goto q
	}
	z = ah
r:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aH&1 != 0 {
		goto s
	}
	A = z
t:
	if 1 < uint64(A) {
		goto e
	}
	if base.I32_wrap_i64(A) == 1 {
		goto u
	}
	N = 28
v:
	O = *(*int32)(unsafe.Add(a, uint32(N+n+o<<5)))
	if O != 0 {
		c = O
		goto d
	}
e:
	if G != 0 {
		goto w
	}
	s = 5
x:
	R = 5
	S = n + o<<(uint(R)%32)
	t = *(*int32)(unsafe.Add(a, uint32(S+4+s<<2)))
	if s == R {
		l = t
		goto f
	}
	if t != 0 {
		l = t
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S+24)))
	l = aL
f:
	if l != 23911646 {
		goto y
	}
	T = 0
z:
	c = T
d:
	m.G0 = g - -64
	if c == 0 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1236)))
	if aM != 0 {
		goto A
	}
	aT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aU != 0 {
		goto B
	}
	ab = f
C:
	ac = l0 + 824
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b))) = a5
	Fn26754(m, b+8, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn23867(m, b+8, ac, l3)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = Fn26714(m, b+8)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	a0 = 44
	*(*uint8)(unsafe.Add(a, uint32(ad)+20)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	a1 = Fn23628(m, l1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+256)) = 8
	*(*int32)(unsafe.Add(a, uint32(ae)+252)) = a1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+1232))
	if af != 0 {
		goto D
	}
	ag = 0
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+184)) = ag
b:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = a3 + (0 - F)
	e = b + 8
	j = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(a4)
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+37))
	*(*int64)(unsafe.Add(a, uint32(l2)+125)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = ba
	goto h
i:
	Fn23900(m, C, l1, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	F = f
	k = 0
	goto l
j:
	E = 0
	goto k
m:
	o = k
	goto n
o:
	h = I
	goto p
q:
	L = 2
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	d = h - p
	aj = ah
	q = h<<(uint(L)%32) - p<<(uint(L)%32)
	ak = base.I64_extend_i32_u(h) + 1
F:
	if aF&1 != 0 {
		goto G
	}
	if 15 < uint32(d) {
		i = 0
		goto c
	}
	i = base.I32_wrap_i64(int64(uint64(ai)>>(uint(base.I64_extend_i32_u(q))%64))) & 15
c:
	al = base.I64_extend8_s(base.I64_extend_i32_u(i)) + aj*10
	am = ak - 1
	if 0 < am {
		d = d - 1
		aj = al
		q = q - 4
		ak = am
		goto F
	}
	z = al
	goto r
G:
	r = 0
	if d < r {
		i = r
		goto c
	}
	if J <= d {
		i = r
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(ai)))))
	i = aG
	goto c
s:
	A = 0 - z
	goto t
u:
	N = 32
	goto v
w:
	Fn24321(m, g, G, l1)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	P = Fn24731(m, g)
	a = m.M
	if P < 0 {
		goto H
	}
	Q = P
I:
	aJ = Fn26714(m, g)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	s = Q
	goto x
H:
	Q = 5
	goto I
y:
	T = l
	goto z
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if aN <= 0 {
		goto b
	}
	u = 0
	U = f
J:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = aO + u
	aP = *(*int32)(unsafe.Add(a, uint32(V+4)))
	v = c
	w = aP
K:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if x == 0 {
		goto L
	}
	X = 2
	if W == x {
		v = v + X
		w = w + X
		goto K
	}
L:
	if x-W != 0 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	Fn23843(m, aR, l2, l1, l3)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto b
M:
	Y = U + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if Y < aQ {
		u = u + 8
		U = Y
		goto J
	}
	goto b
B:
	y = c + 2
	Z = f
N:
	aa = Z + 1
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if aV != 0 {
		y = y + 2
		Z = aa
		goto N
	}
	ab = aa
	goto C
D:
	ag = af + 4
	goto E
}
func Fn24840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, T, b, U, V, W, X, Y, t, Z, u, v, aa, w, k, l int32
	var ab, x, f, n, y, ac, g, ad, o, h, p, z, A, B, i, ae int32
	var C, af, D, E, ag, ah, F, ai, aj, ak, al, G, am, H, an, I int32
	var q, ao, r, J, ap, K, aq, ar, L, as, N, at, au, av, aw, ax int32
	var ay, O, az, aA, aB, aC, aD, aE, aF, P, aG, aH, aI, aJ, aK, aL int32
	var Q, aM, aN, aO, c, aP, aQ, e, aR, aS, aT, aU, aV, aW, j, aX int32
	var aY, R, aZ, d, a0, a1, a2, a3, a4, a5, S int32
	var a6 int64
	_, _, _, _, _, _, _, _, _, _ = ak, av, ax, aB, aE, aI, aK, a0, a2, a4
	s = l3
	T = m.G0
	b = T - 208
	m.G0 = b
	U = Fn24781(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = U
	W = Fn25397(m, l2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+204)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = W
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	t = Fn26443(m, Y, b+196)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	S = t
f:
	m.G0 = b + 208
	return S
a:
	return 0
e:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(u)
	v = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	Fn25392(m, l1, b+68, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+72)))
	if 32 <= uint32(w) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+44))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, O, l1, b+132)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	if 31 < uint32(aD) {
		goto d
	}
	aE = Fn26708(m, b+132, l1, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	Fn26024(m, l0+120, b+132, l4, b, b - -64)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < aO {
		d = Q
		goto b
	}
	c = Fn24885(m, l0+192, b, b - -64)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < aQ {
		d = c
		goto b
	}
	e = Fn25472(m, 12)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	*(*int64)(unsafe.Add(a, uint32(e))) = a6
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+204)))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(aS)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn26445(m, aT, e, c, b - -64)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < aV {
		goto h
	}
	j = Fn25472(m, 8)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aY
	if s != 0 {
		goto i
	}
	R = 4
j:
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	Fn24884(m, l0+200, c, j, b - -64)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	d = c
b:
	a0 = Fn26714(m, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn26714(m, b+68)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	a4 = Fn26714(m, b+132)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	S = d
	goto f
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+44))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, P, l1, b+132)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = Fn26714(m, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto d
g:
	k = b + 68
	l = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	x = base.I32_extend16_s(w)
	if x < l {
		goto k
	}
	f = x >> 5
l:
	n = b - -64
	y = 4
	ac = m.G0
	g = ac - 16
	m.G0 = g
	if n == 0 {
		D = 0
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(k)+4)))
	if o < 0 {
		goto n
	}
	h = o >> 5
o:
	if l < h {
		goto p
	}
	p = h
q:
	z = h - p
	if f < z {
		goto r
	}
	A = z
s:
	B = 0
	if B <= f {
		goto t
	}
	i = B
u:
	if i <= y {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	af = Fn26974(m, n, y, i, g+12)
	a = m.M
	D = af
m:
	m.G0 = g + 16
	E = b - -64
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(D+E))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ah)
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, F, l2, E, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		goto x
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if H&1 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto y
	}
	q = I >> 5
z:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = base.I32_extend16_s(H)
	if r < 0 {
		goto A
	}
	J = r >> 5
B:
	if q != J {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r&2 != 0 {
		goto C
	}
	K = ap
D:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if ar&2 != 0 {
		goto E
	}
	L = aq
F:
	as = Fn28009(m, L, K, q<<1)
	a = m.M
	if base.B2i32(as == 0) == 0 {
		goto c
	}
G:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	at = *(*int32)(unsafe.Add(a, uint32(N)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+44))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, N, b - -64, b+132)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = Fn26714(m, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto d
k:
	f = ab
	goto l
n:
	h = ad
	goto o
p:
	p = l
	goto q
r:
	A = f
	goto s
t:
	i = A
	goto u
v:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if o&2 != 0 {
		goto H
	}
	C = ae
I:
	Fn26466(m, p<<1+C, n, i)
	a = m.M
	goto w
H:
	C = b + 74
	goto I
x:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if am&1 != 0 {
		goto G
	}
	goto c
y:
	q = an
	goto z
A:
	J = ao
	goto B
C:
	K = b + 6
	goto D
E:
	L = l1 + 6
	goto F
h:
	Fn25474(m, e)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	d = c
	goto b
i:
	R = 2
	goto j
}
func Fn26342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, ao, q, F, ap, r, G, h, H, I, b, c, aq, J, s, ar int32
	var K, as, L, at, N, au, av, aw, ax, j, k, O, t, d, e, P int32
	var Q, R, u, S, T, U, V, v, l, w, x, W, n, X, o, Y int32
	var i, y, z, Z, ay, aa, A, ab, ac, ad, B, C, ae, af, ag, ah int32
	var ai, aj, D, f, g, ak, al, am, an, E int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = ao - q
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = (ap - r) >> 1
	if G < F {
		goto d
	}
	h = F
e:
	if h < 8 {
		goto f
	}
	H = int32(uint32(h) >> 3)
	I = H + 1
	b = q
	c = r
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(aq)
	J = 2
	s = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
	*(*uint16)(unsafe.Add(a, uint32(c+J))) = uint16(ar)
	K = 4
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	*(*uint16)(unsafe.Add(a, uint32(c+K))) = uint16(as)
	L = 6
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	*(*uint16)(unsafe.Add(a, uint32(c+L))) = uint16(at)
	N = 8
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+K))))
	*(*uint16)(unsafe.Add(a, uint32(c+N))) = uint16(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b+L))))
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(aw)
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(ax)
	j = b + N
	k = c + 16
	O = I - s
	if uint32(s) < uint32(O) {
		I = O
		b = j
		c = k
		goto g
	}
	t = h & 7
	if p == 0 {
		goto h
	}
	d = 0
	e = p
	P = H + 1
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e+28))) = d + 7
	*(*int32)(unsafe.Add(a, uint32(e+24))) = d + 6
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d + 5
	Q = 4
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d + Q
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d + 3
	R = 8
	*(*int32)(unsafe.Add(a, uint32(e+R))) = d + 2
	u = 1
	*(*int32)(unsafe.Add(a, uint32(e+Q))) = d + u
	S = d + R
	T = e + 32
	U = P - u
	if uint32(u) < uint32(U) {
		d = S
		e = T
		P = U
		goto i
	}
	V = S
	v = j
	l = T
	w = k
	x = t
j:
	if 0 < x {
		n = V
		X = v
		o = l
		Y = w
		i = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	if l != 0 {
		E = l
		goto a
	}
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	h = G
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	goto c
b:
	y = X
	z = Y
	Z = i + 1
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ay)
	aa = z + 2
	A = 1
	ab = y + A
	ac = Z - A
	if uint32(A) < uint32(ac) {
		y = ab
		z = aa
		Z = ac
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab
	if o == 0 {
		goto c
	}
	ad = i & 7
	if ad == 0 {
		goto m
	}
	B = n
	C = o
	ae = ad
n:
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	af = C + 4
	ag = 1
	ah = B + ag
	ai = ae - ag
	if ai != 0 {
		B = ah
		C = af
		ae = ai
		goto n
	}
	aj = ah
	D = af
o:
	if uint32(i) < 8 {
		E = D
		goto a
	}
	f = aj
	g = D
p:
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g+28))) = f + 7
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f + 6
	*(*int32)(unsafe.Add(a, uint32(g+20))) = f + 5
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(g+16))) = f + ak
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f + 3
	al = 8
	*(*int32)(unsafe.Add(a, uint32(g+al))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(g+ak))) = f + 1
	am = g + 32
	an = f + al
	if an != n+i {
		f = an
		g = am
		goto p
	}
	E = am
	goto a
h:
	W = 0
	if t == W {
		goto k
	}
	n = W
	X = j
	o = 0
	Y = k
	i = t
	goto b
f:
	V = 0
	v = q
	l = p
	w = r
	x = h
	goto j
m:
	aj = n
	D = o
	goto o
}
func Fn26781(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, q, r, s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, b, aW, f, aX, aY, aZ, a0, a1, a2, g, a3 int32
	var a4, a5, a6, a7, a8, a9, h, ba, e, c, i, bb, j, k, bc, bd int32
	var be, l, d, n, bf int32
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto b
	}
	switch l0 - 17 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	a8 = Fn26782(m, l2)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	if a8 == 0 {
		goto b
	}
	h = l0 - 12
	if 3 <= uint32(h) {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[133])))
	e = *(*int32)(unsafe.Add(a, uint32(ba)))
	if e == 0 {
		goto f
	}
	c = 0
	i = Fn26387(m, e, c, c, c, c, c)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	if i < 0 {
		goto b
	}
	j = 0
	k = i
g:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bd].(func(*base.Module, int32, int32))(m, bc, j)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	l = k + 1
	d = 0
	n = Fn26387(m, e, l, d, d, d, d)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if 0 <= n {
		j = l
		k = n
		goto g
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	return
c:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[at].(func(*base.Module, int32, int32))(m, as, 178)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aw].(func(*base.Module, int32, int32))(m, av, 180)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[az].(func(*base.Module, int32, int32))(m, ay, 185)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aC].(func(*base.Module, int32, int32))(m, aB, 186)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aF].(func(*base.Module, int32, int32))(m, aE, 8304)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aI].(func(*base.Module, int32, int32))(m, aH, 8305)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aL].(func(*base.Module, int32, int32))(m, aK, 8308)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aO].(func(*base.Module, int32, int32))(m, aN, 8319)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aR].(func(*base.Module, int32, int32))(m, aQ, 8320)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aU].(func(*base.Module, int32, int32))(m, aT, 8335)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	b = -48
h:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aX].(func(*base.Module, int32, int32))(m, aW, f)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[a0].(func(*base.Module, int32, int32))(m, aZ, f+1)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[a3].(func(*base.Module, int32, int32))(m, a2, g)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[a6].(func(*base.Module, int32, int32))(m, a5, g+1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	b = b + 8
	goto h
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[q].(func(*base.Module, int32, int32))(m, p, 1620)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[t].(func(*base.Module, int32, int32))(m, s, 1622)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[w].(func(*base.Module, int32, int32))(m, v, 1624)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[z].(func(*base.Module, int32, int32))(m, y, 1625)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[C].(func(*base.Module, int32, int32))(m, B, 1756)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[F].(func(*base.Module, int32, int32))(m, E, 1757)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[I].(func(*base.Module, int32, int32))(m, H, 1763)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[L].(func(*base.Module, int32, int32))(m, K, 1764)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[P].(func(*base.Module, int32, int32))(m, O, 1767)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[S].(func(*base.Module, int32, int32))(m, R, 1769)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[V].(func(*base.Module, int32, int32))(m, U, 2250)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[Y].(func(*base.Module, int32, int32))(m, X, 2252)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ab].(func(*base.Module, int32, int32))(m, aa, 2253)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ae].(func(*base.Module, int32, int32))(m, ad, 2256)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ah].(func(*base.Module, int32, int32))(m, ag, 2259)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ak].(func(*base.Module, int32, int32))(m, aj, 2260)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[an].(func(*base.Module, int32, int32))(m, am, 2291)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[aq].(func(*base.Module, int32, int32))(m, ap, 2292)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		return
	}
a:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn26902(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, o, g, p, w, G, H, c, h, q, x, I, J int32
	var K, L, N, r, O, i, j, P, Q, R, S, T, U, V, e, y int32
	var s, z, W, A, X, Y, f, t, B, Z, aa, d, k, u, C, ab int32
	var ac, ad, ae, af, v, ag, l, n, ah, ai int32
	D = m.G0
	b = D - 32
	m.G0 = b
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < F {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g&-268435456 == 1610612736 {
		goto f
	}
	if 268435455 < uint32(g) {
		goto g
	}
	if g != 0 {
		goto h
	}
	r = 24327680
i:
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	i = O
	j = r + 4
b:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	Fn26706(m, l0, 1, b+28, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
a:
	m.G0 = b + 32
	return
g:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+40))
	m.T0[S].(func(*base.Module, int32, int32, int32))(m, b+12, l1, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < U {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V <= 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	f = Y
k:
	if f&-268435456 == 1610612736 {
		goto l
	}
	if 268435455 < uint32(f) {
		goto e
	}
	if f != 0 {
		goto m
	}
	v = 24327680
n:
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	l = ag
	n = v + 4
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	Fn26706(m, l0, 1, b+8, l)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	goto a
f:
	p = g & 268435455
	w = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if p < w {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c = H + (p-w)<<1
p:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if h&64512 != 56320 {
		goto q
	}
	if uint32(h) <= 57326 {
		goto r
	}
	if uint32(h) <= 57342 {
		goto s
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	i = K | L<<16
	j = c + 6
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(o)+24))
	c = G + p<<1
	goto p
q:
	q = 0
t:
	x = q + 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+q))))
	if I != 0 {
		q = x
		goto t
	}
	i = (x - 2) >> 1
	j = c
	goto b
r:
	i = h & 1023
	j = c + 2
	goto b
s:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	i = J | h<<16 + 537985024
	j = c + 4
	goto b
h:
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r = N + g<<2
	goto i
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 17
	goto a
j:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if z <= s {
		goto u
	}
	A = s
v:
	f = A | 1610612736
	goto k
u:
	W = *(*int32)(unsafe.Add(a, uint32(e)+28))
	A = W + (s - z)
	goto v
l:
	t = f & 268435455
	B = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if t < B {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d = aa + (t-B)<<1
x:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if k&64512 != 56320 {
		goto y
	}
	if uint32(k) <= 57326 {
		goto z
	}
	if uint32(k) <= 57342 {
		goto A
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	l = ad | ae<<16
	n = d + 6
	goto c
w:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = Z + t<<1
	goto x
y:
	u = 0
B:
	C = u + 2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d+u))))
	if ab != 0 {
		u = C
		goto B
	}
	l = (C - 2) >> 1
	n = d
	goto c
z:
	l = k & 1023
	n = d + 2
	goto c
A:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	l = ac | k<<16 + 537985024
	n = d + 4
	goto c
m:
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = af + f<<2
	goto n
}
func Fn27496(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, iV, O, c, p, s, t, u, v, w, iW, iX, x, P, b, iY int32
	var Q, R, o, iZ, S, i0, T, U, i1, V, i2, W, X, i3, Y, i4 int32
	var Z, aa, i5, ab, i6, ac, ad, i7, ae, d, af, i8, ag, ah, i9, ai int32
	var ja, aj, ak, jb, al, am, jc, an, ao, jd, ap, aq, je, ar, as, at int32
	var jf, au, av, jg, aw, ax, jh, ay, az, ji, aA, aB, jj, aC, aD, jk int32
	var aE, aF, jl, aG, aH, jm, aI, aJ, jn, aK, aL, jo, aM, aN, jp, aO int32
	var aP, jq, aQ, aR, jr, aS, aT, js, jt, aU, ju, aV, aW, jv, aX, aY int32
	var jw, aZ, a0, jx, a1, a2, jy, a3, a4, jz, a5, a6, jA, a7, a8, jB int32
	var a9, ba, jC, bb, bc, e, bd, jD, be, bf, jE, bg, bh, jF, bi, bj int32
	var jG, bk, bl, jH, bm, bn, jI, bo, bp, jJ, bq, br, bs, jK, bt, bu int32
	var jL, bv, bw, jM, bx, by, jN, bz, bA, jO, bB, bC, jP, bD, bE, jQ int32
	var bF, bG, jR, bH, bI, jS, bJ, bK, jT, bL, bM, jU, bN, bO, jV, bP int32
	var bQ, jW, bR, bS, jX, jY, jZ, bT, bU, j0, bV, bW, j1, bX, bY, j2 int32
	var bZ, b0, j3, b1, b2, j4, b3, b4, j5, b5, b6, j6, b7, b8, j7, b9 int32
	var ca, f, cb, j8, cc, cd, j9, ce, cf, ka, cg, ch, kb, ci, cj, kc int32
	var ck, cl, kd, cm, cn, ke, co, cp, cq, kf, cr, cs, kg, ct, cu, kh int32
	var cv, cw, ki, cx, cy, kj, cz, cA, kk, cB, cC, kl, cD, cE, km, cF int32
	var cG, kn, cH, cI, ko, cJ, cK, kp, cL, cM, kq, cN, cO, kr, cP, cQ int32
	var ks, kt, cR, ku, cS, cT, kv, cU, cV, kw, cW, cX, kx, cY, cZ, ky int32
	var c0, c1, kz, c2, c3, kA, c4, c5, kB, c6, c7, kC, c8, c9, g, da int32
	var kD, db, dc, kE, dd, de, kF, df, dg, kG, dh, di, kH, dj, dk, kI int32
	var dl, dm, kJ, dn, do, dp, kK, dq, dr, kL, ds, dt, kM, du, dv, kN int32
	var dw, dx, kO, dy, dz, kP, dA, dB, kQ, dC, dD, kR, dE, dF, kS, dG int32
	var dH, kT, dI, dJ, kU, dK, dL, kV, dM, dN, kW, dO, dP, kX, kY, kZ int32
	var dQ, dR, k0, dS, dT, k1, dU, dV, k2, dW, dX, k3, dY, dZ, k4, d0 int32
	var d1, k5, d2, d3, k6, d4, d5, k7, d6, d7, h, d8, k8, d9, ea, k9 int32
	var eb, ec, la, ed, ee, lb, ef, eg, lc, eh, ei, ld, ej, ek, le, el int32
	var em, en, lf, eo, ep, lg, eq, er, lh, es, et, li, eu, ev, lj, ew int32
	var ex, lk, ey, ez, ll, eA, eB, lm, eC, eD, ln, eE, eF, lo, eG, eH int32
	var lp, eI, eJ, lq, eK, eL, lr, eM, eN, ls, lt, lu, eO, eP, lv, eQ int32
	var eR, lw, eS, eT, lx, eU, eV, ly, eW, eX, lz, eY, eZ, lA, e0, e1 int32
	var lB, e2, e3, lC, e4, e5, i, e6, lD, e7, e8, lE, e9, fa, lF, fb int32
	var fc, lG, fd, fe, lH, ff, fg, lI, fh, fi, lJ, fj, fk, fl, lK, fm int32
	var fn, lL, fo, fp, lM, fq, fr, lN, fs, ft, lO, fu, fv, lP, fw, fx int32
	var lQ, fy, fz, lR, fA, fB, lS, fC, fD, lT, fE, fF, lU, fG, fH, lV int32
	var fI, fJ, lW, fK, fL, lX, lY, lZ, fM, fN, l3, fO, fP, l4, fQ, fR int32
	var l5, fS, fT, l6, fU, fV, l7, fW, fX, l8, fY, fZ, l9, f0, f1, ma int32
	var f2, f3, j, f4, mb, f5, f6, mc, f7, f8, md, f9, ga, me, gb, gc int32
	var mf, gd, ge, mg, gf, gg, mh, gh, gi, gj, mi, gk, gl, mj, gm, gn int32
	var mk, gp, gq, ml, gr, gs, mm, gt, gu, mn, gv, gw, mo, gx, gy, mp int32
	var gz, gA, mq, gB, gC, mr, gD, gE, ms, gF, gG, mt, gH, gI, mu, gJ int32
	var gK, mv, mw, gL, mx, gM, gN, my, gO, gP, mz, gQ, gR, mA, gS, gT int32
	var mB, gU, gV, mC, gW, gX, mD, gY, gZ, mE, g0, g1, mF, g2, g3, k int32
	var g4, mG, g5, g6, mH, g7, g8, mI, g9, ha, mJ, hb, hc, mK, hd, he int32
	var mL, hf, hg, mM, hh, hi, hj, mN, hk, hl, mO, hm, hn, mP, ho, hp int32
	var mQ, hq, hr, mR, hs, ht, mS, hu, hv, mT, hw, hx, mU, hy, hz, mV int32
	var hA, hB, mW, hC, hD, mX, hE, hF, mY, hG, hH, mZ, hI, hJ, m0, y int32
	var hK, z, hL, A, hM, B, hN, C, n, hO, D, m1, hP, E, m2, hQ int32
	var F, m3, hR, G, m4, hS, H, m5, hT, I, m6, hU, J, m7, hV, K int32
	var m8, hW, L, m9, hX, N, na, hY, hZ, nb, h0, h1, nc, h2, h3, nd int32
	var h4, h5, ne, h6, h7, nf, h8, h9, ng, ia, ib, nh, ic, id, ni, ie int32
	var ig, nj, ih, ii, l, ij, nk, ik, nl, il, im, nm, in, nn, io, ip int32
	var no, iq, np, ir, is, nq, it, nr, iu, iv, ns, iw, nt, ix, iy, nu int32
	var iz, nv, iA, nw, iB, nx, iC, ny, iD, nz, iE, nA, iF, nB, iG, nC int32
	var iH, nD, iI, nE, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU int32
	var q, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int64
	_ = iW
	r = 0
	iV = m.G0
	O = 128
	c = iV - O
	m.G0 = c
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	s = l0 + 4
	q = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = q
	t = l0 + 12
	*(*int64)(unsafe.Add(a, uint32(t))) = q
	u = l0 + 20
	*(*int64)(unsafe.Add(a, uint32(u))) = q
	v = l0 + 28
	*(*int64)(unsafe.Add(a, uint32(v))) = q
	w = l0 + 36
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967296
	iW = 25711476
	iX = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	x = l0 + 44
	P = 76
	base.MemoryFill(m, x, r, P)
	b = l1 * 960
	iY = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	Q = 2
	R = int32(uint32(iX)>>(uint(Q)%32)) ^ int32(uint32(l2&O)>>7)
	o = l2 - l2&(r-R)<<(uint(p)%32)
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	T = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	W = l0 + 16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	Z = l0 + 24
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[144])))
	ac = l0 + 32
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[145])))
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	d = r - (int32(uint32(iY)>>(uint(Q)%32)) ^ int32(uint32((o^p)&255-p)>>31))
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = d&(af^i8) ^ af
	*(*int32)(unsafe.Add(a, uint32(w))) = ae ^ (ae^i7)&d
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad ^ (ad^i6)&d
	*(*int32)(unsafe.Add(a, uint32(v))) = ab ^ (ab^i5)&d
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa ^ (aa^i4)&d
	*(*int32)(unsafe.Add(a, uint32(u))) = Y ^ (Y^i3)&d
	*(*int32)(unsafe.Add(a, uint32(W))) = X ^ (X^i2)&d
	*(*int32)(unsafe.Add(a, uint32(t))) = V ^ (V^i1)&d
	*(*int32)(unsafe.Add(a, uint32(T))) = U ^ (U^i0)&d
	*(*int32)(unsafe.Add(a, uint32(s))) = S ^ (S^iZ)&d
	ag = l0 + 40
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	ai = *(*int32)(unsafe.Add(a, uint32(x)))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	aj = l0 + 48
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	jb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	al = l0 + 52
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[150])))
	an = l0 + 56
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[151])))
	ap = l0 + 60
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	je = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[152])))
	ar = -64
	as = l0 - ar
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	jf = *(*int32)(unsafe.Add(a, uint32(b+24426288-ar)))
	au = l0 + 68
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	jg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	aw = l0 + 72
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	ay = l0 + P
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(ay))) = (az^ji)&d ^ az
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax ^ (ax^jh)&d
	*(*int32)(unsafe.Add(a, uint32(au))) = av ^ (av^jg)&d
	*(*int32)(unsafe.Add(a, uint32(as))) = at ^ (at^jf)&d
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq ^ (aq^je)&d
	*(*int32)(unsafe.Add(a, uint32(an))) = ao ^ (ao^jd)&d
	*(*int32)(unsafe.Add(a, uint32(al))) = am ^ (am^jc)&d
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak ^ (ak^jb)&d
	*(*int32)(unsafe.Add(a, uint32(x))) = ai ^ (ai^ja)&d
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah ^ (ah^i9)&d
	aA = l0 + 80
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[156])))
	aC = l0 + 84
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	aE = l0 + 88
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158])))
	aG = l0 + 92
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	jm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159])))
	aI = l0 + 96
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	jn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160])))
	aK = l0 + 100
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	jo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	aM = l0 + 104
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	aO = l0 + 108
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	aQ = l0 + 112
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	aS = l0 + 116
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	js = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(aS))) = (aT^js)&d ^ aT
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR ^ (aR^jr)&d
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP ^ (aP^jq)&d
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN ^ (aN^jp)&d
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL ^ (aL^jo)&d
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ ^ (aJ^jn)&d
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH ^ (aH^jm)&d
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF ^ (aF^jl)&d
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD ^ (aD^jk)&d
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB ^ (aB^jj)&d
	jt = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	aU = 2
	ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	aV = l0 + 4
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	aX = l0 + 8
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	aZ = l0 + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	a1 = l0 + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	jy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	a3 = l0 + 20
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	a5 = l0 + 24
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	a7 = l0 + 28
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	jB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[173])))
	a9 = l0 + 32
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[174])))
	bb = l0 + 36
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	e = 0 - (int32(uint32(jt)>>(uint(aU)%32)) ^ int32(uint32((o^aU)&255-1)>>31))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	jD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = e&(bd^jD) ^ bd
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc ^ (bc^jC)&e
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba ^ (ba^jB)&e
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8 ^ (a8^jA)&e
	*(*int32)(unsafe.Add(a, uint32(a5))) = a6 ^ (a6^jz)&e
	*(*int32)(unsafe.Add(a, uint32(a3))) = a4 ^ (a4^jy)&e
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2 ^ (a2^jx)&e
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0 ^ (a0^jw)&e
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY ^ (aY^jv)&e
	*(*int32)(unsafe.Add(a, uint32(aV))) = aW ^ (aW^ju)&e
	be = l0 + 40
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	jE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	bg = l0 + 44
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	bi = l0 + 48
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	bk = l0 + 52
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	bm = l0 + 56
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	jI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[180])))
	bo = l0 + 60
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	bq = -64
	br = l0 - bq
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	jK = *(*int32)(unsafe.Add(a, uint32(b+24426408-bq)))
	bt = l0 + 68
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	bv = l0 + 72
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	bx = l0 + 76
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(bx))) = (by^jN)&e ^ by
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw ^ (bw^jM)&e
	*(*int32)(unsafe.Add(a, uint32(bt))) = bu ^ (bu^jL)&e
	*(*int32)(unsafe.Add(a, uint32(br))) = bs ^ (bs^jK)&e
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp ^ (bp^jJ)&e
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn ^ (bn^jI)&e
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl ^ (bl^jH)&e
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj ^ (bj^jG)&e
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh ^ (bh^jF)&e
	*(*int32)(unsafe.Add(a, uint32(be))) = bf ^ (bf^jE)&e
	bz = l0 + 80
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	jO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[185])))
	bB = l0 + 84
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[186])))
	bD = l0 + 88
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	bF = l0 + 92
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	jR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	bH = l0 + 96
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	bJ = l0 + 100
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	jT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[190])))
	bL = l0 + 104
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	jU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	bN = l0 + 108
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	bP = l0 + 112
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	bR = l0 + 116
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(bR))) = (bS^jX)&e ^ bS
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ ^ (bQ^jW)&e
	*(*int32)(unsafe.Add(a, uint32(bN))) = bO ^ (bO^jV)&e
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM ^ (bM^jU)&e
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK ^ (bK^jT)&e
	*(*int32)(unsafe.Add(a, uint32(bH))) = bI ^ (bI^jS)&e
	*(*int32)(unsafe.Add(a, uint32(bF))) = bG ^ (bG^jR)&e
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE ^ (bE^jQ)&e
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC ^ (bC^jP)&e
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA ^ (bA^jO)&e
	jY = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[195])))
	bT = l0 + 4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[196])))
	bV = l0 + 8
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	bX = l0 + 12
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	bZ = l0 + 16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	b1 = l0 + 20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	b3 = l0 + 24
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	b5 = l0 + 28
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	b7 = l0 + 32
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	b9 = l0 + 36
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	f = 0 - (int32(uint32(jY)>>2) ^ int32(uint32((o^3)&255-1)>>31))
	cb = *(*int32)(unsafe.Add(a, uint32(l0)))
	j8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f&(cb^j8) ^ cb
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca ^ (ca^j7)&f
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8 ^ (b8^j6)&f
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6 ^ (b6^j5)&f
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4 ^ (b4^j4)&f
	*(*int32)(unsafe.Add(a, uint32(b1))) = b2 ^ (b2^j3)&f
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0 ^ (b0^j2)&f
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY ^ (bY^j1)&f
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW ^ (bW^j0)&f
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU ^ (bU^jZ)&f
	cc = l0 + 40
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	ce = l0 + 44
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	cg = l0 + 48
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	kb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	ci = l0 + 52
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	ck = l0 + 56
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	cm = l0 + 60
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ke = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	co = -64
	cp = l0 - co
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	kf = *(*int32)(unsafe.Add(a, uint32(b+24426528-co)))
	cr = l0 + 68
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[211])))
	ct = l0 + 72
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	kh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	cv = l0 + 76
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(cv))) = (cw^ki)&f ^ cw
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu ^ (cu^kh)&f
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs ^ (cs^kg)&f
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq ^ (cq^kf)&f
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn ^ (cn^ke)&f
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl ^ (cl^kd)&f
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj ^ (cj^kc)&f
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch ^ (ch^kb)&f
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf ^ (cf^ka)&f
	*(*int32)(unsafe.Add(a, uint32(cc))) = cd ^ (cd^j9)&f
	cx = l0 + 80
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	cz = l0 + 84
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[215])))
	cB = l0 + 88
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[216])))
	cD = l0 + 92
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	km = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	cF = l0 + 96
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	kn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	cH = l0 + 100
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ko = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	cJ = l0 + 104
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	kp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	cL = l0 + 108
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	kq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	cN = l0 + 112
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	cP = l0 + 116
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ks = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(cP))) = (cQ^ks)&f ^ cQ
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO ^ (cO^kr)&f
	*(*int32)(unsafe.Add(a, uint32(cL))) = cM ^ (cM^kq)&f
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK ^ (cK^kp)&f
	*(*int32)(unsafe.Add(a, uint32(cH))) = cI ^ (cI^ko)&f
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG ^ (cG^kn)&f
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE ^ (cE^km)&f
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC ^ (cC^kl)&f
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA ^ (cA^kk)&f
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy ^ (cy^kj)&f
	kt = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	cR = 4
	ku = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	cS = l0 + cR
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	kv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	cU = l0 + 8
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	kw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	cW = l0 + 12
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	cY = l0 + 16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	c0 = l0 + 20
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	c2 = l0 + 24
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	c4 = l0 + 28
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	kB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	c6 = l0 + 32
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	kC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	c8 = l0 + 36
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	g = 0 - (int32(uint32(kt)>>2) ^ int32(uint32((o^cR)&255-1)>>31))
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g&(da^kD) ^ da
	*(*int32)(unsafe.Add(a, uint32(c8))) = c9 ^ (c9^kC)&g
	*(*int32)(unsafe.Add(a, uint32(c6))) = c7 ^ (c7^kB)&g
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5 ^ (c5^kA)&g
	*(*int32)(unsafe.Add(a, uint32(c2))) = c3 ^ (c3^kz)&g
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1 ^ (c1^ky)&g
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ ^ (cZ^kx)&g
	*(*int32)(unsafe.Add(a, uint32(cW))) = cX ^ (cX^kw)&g
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV ^ (cV^kv)&g
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT ^ (cT^ku)&g
	db = l0 + 40
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	dd = l0 + 44
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	df = l0 + 48
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	dh = l0 + 52
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	dj = l0 + 56
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	kI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	dl = l0 + 60
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	dn = -64
	do = l0 - dn
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	kK = *(*int32)(unsafe.Add(a, uint32(b+24426648-dn)))
	dq = l0 + 68
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	kL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[240])))
	ds = l0 + 72
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	kM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	du = l0 + 76
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(du))) = (dv^kN)&g ^ dv
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt ^ (dt^kM)&g
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr ^ (dr^kL)&g
	*(*int32)(unsafe.Add(a, uint32(do))) = dp ^ (dp^kK)&g
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm ^ (dm^kJ)&g
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk ^ (dk^kI)&g
	*(*int32)(unsafe.Add(a, uint32(dh))) = di ^ (di^kH)&g
	*(*int32)(unsafe.Add(a, uint32(df))) = dg ^ (dg^kG)&g
	*(*int32)(unsafe.Add(a, uint32(dd))) = de ^ (de^kF)&g
	*(*int32)(unsafe.Add(a, uint32(db))) = dc ^ (dc^kE)&g
	dw = l0 + 80
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	dy = l0 + 84
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	dA = l0 + 88
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	dC = l0 + 92
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[246])))
	dE = l0 + 96
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[247])))
	dG = l0 + 100
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	dI = l0 + 104
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	dK = l0 + 108
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[250])))
	dM = l0 + 112
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	dO = l0 + 116
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(dO))) = (dP^kX)&g ^ dP
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN ^ (dN^kW)&g
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL ^ (dL^kV)&g
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ ^ (dJ^kU)&g
	*(*int32)(unsafe.Add(a, uint32(dG))) = dH ^ (dH^kT)&g
	*(*int32)(unsafe.Add(a, uint32(dE))) = dF ^ (dF^kS)&g
	*(*int32)(unsafe.Add(a, uint32(dC))) = dD ^ (dD^kR)&g
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB ^ (dB^kQ)&g
	*(*int32)(unsafe.Add(a, uint32(dy))) = dz ^ (dz^kP)&g
	*(*int32)(unsafe.Add(a, uint32(dw))) = dx ^ (dx^kO)&g
	kY = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	dQ = l0 + 4
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[254])))
	dS = l0 + 8
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[255])))
	dU = l0 + 12
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[256])))
	dW = l0 + 16
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	dY = l0 + 20
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[258])))
	d0 = l0 + 24
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	d2 = l0 + 28
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[260])))
	d4 = l0 + 32
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	d6 = l0 + 36
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	h = 0 - (int32(uint32(kY)>>2) ^ int32(uint32((o^5)&255-1)>>31))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h&(d8^k8) ^ d8
	*(*int32)(unsafe.Add(a, uint32(d6))) = d7 ^ (d7^k7)&h
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5 ^ (d5^k6)&h
	*(*int32)(unsafe.Add(a, uint32(d2))) = d3 ^ (d3^k5)&h
	*(*int32)(unsafe.Add(a, uint32(d0))) = d1 ^ (d1^k4)&h
	*(*int32)(unsafe.Add(a, uint32(dY))) = dZ ^ (dZ^k3)&h
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX ^ (dX^k2)&h
	*(*int32)(unsafe.Add(a, uint32(dU))) = dV ^ (dV^k1)&h
	*(*int32)(unsafe.Add(a, uint32(dS))) = dT ^ (dT^k0)&h
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR ^ (dR^kZ)&h
	d9 = l0 + 40
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	eb = l0 + 44
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	la = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[264])))
	ed = l0 + 48
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[265])))
	ef = l0 + 52
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	lc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[266])))
	eh = l0 + 56
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ld = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[267])))
	ej = l0 + 60
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	le = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[268])))
	el = -64
	em = l0 - el
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	lf = *(*int32)(unsafe.Add(a, uint32(b+24426768-el)))
	eo = l0 + 68
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	eq = l0 + 72
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	lh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[270])))
	es = l0 + 76
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	li = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(es))) = (et^li)&h ^ et
	*(*int32)(unsafe.Add(a, uint32(eq))) = er ^ (er^lh)&h
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep ^ (ep^lg)&h
	*(*int32)(unsafe.Add(a, uint32(em))) = en ^ (en^lf)&h
	*(*int32)(unsafe.Add(a, uint32(ej))) = ek ^ (ek^le)&h
	*(*int32)(unsafe.Add(a, uint32(eh))) = ei ^ (ei^ld)&h
	*(*int32)(unsafe.Add(a, uint32(ef))) = eg ^ (eg^lc)&h
	*(*int32)(unsafe.Add(a, uint32(ed))) = ee ^ (ee^lb)&h
	*(*int32)(unsafe.Add(a, uint32(eb))) = ec ^ (ec^la)&h
	*(*int32)(unsafe.Add(a, uint32(d9))) = ea ^ (ea^k9)&h
	eu = l0 + 80
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	lj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[272])))
	ew = l0 + 84
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	ey = l0 + 88
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ll = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	eA = l0 + 92
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	eC = l0 + 96
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[276])))
	eE = l0 + 100
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	eG = l0 + 104
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	lp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	eI = l0 + 108
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[279])))
	eK = l0 + 112
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	lr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[280])))
	eM = l0 + 116
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	ls = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(eM))) = (eN^ls)&h ^ eN
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL ^ (eL^lr)&h
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ ^ (eJ^lq)&h
	*(*int32)(unsafe.Add(a, uint32(eG))) = eH ^ (eH^lp)&h
	*(*int32)(unsafe.Add(a, uint32(eE))) = eF ^ (eF^lo)&h
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD ^ (eD^ln)&h
	*(*int32)(unsafe.Add(a, uint32(eA))) = eB ^ (eB^lm)&h
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez ^ (ez^ll)&h
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex ^ (ex^lk)&h
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev ^ (ev^lj)&h
	lt = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[282])))
	eO = l0 + 4
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	lv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[283])))
	eQ = l0 + 8
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[284])))
	eS = l0 + 12
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	eU = l0 + 16
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	eW = l0 + 20
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	eY = l0 + 24
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	lA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	e0 = l0 + 28
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	lB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	e2 = l0 + 32
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	e4 = l0 + 36
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	i = 0 - (int32(uint32(lt)>>2) ^ int32(uint32((o^6)&255-1)>>31))
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i&(e6^lD) ^ e6
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5 ^ (e5^lC)&i
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3 ^ (e3^lB)&i
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1 ^ (e1^lA)&i
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ ^ (eZ^lz)&i
	*(*int32)(unsafe.Add(a, uint32(eW))) = eX ^ (eX^ly)&i
	*(*int32)(unsafe.Add(a, uint32(eU))) = eV ^ (eV^lx)&i
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT ^ (eT^lw)&i
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eR ^ (eR^lv)&i
	*(*int32)(unsafe.Add(a, uint32(eO))) = eP ^ (eP^lu)&i
	e7 = l0 + 40
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	lE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[292])))
	e9 = l0 + 44
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	lF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[293])))
	fb = l0 + 48
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	fd = l0 + 52
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	lH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	ff = l0 + 56
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	lI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[296])))
	fh = l0 + 60
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	fj = -64
	fk = l0 - fj
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	lK = *(*int32)(unsafe.Add(a, uint32(b+24426888-fj)))
	fm = l0 + 68
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	fo = l0 + 72
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[299])))
	fq = l0 + 76
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	lN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(fq))) = (fr^lN)&i ^ fr
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp ^ (fp^lM)&i
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn ^ (fn^lL)&i
	*(*int32)(unsafe.Add(a, uint32(fk))) = fl ^ (fl^lK)&i
	*(*int32)(unsafe.Add(a, uint32(fh))) = fi ^ (fi^lJ)&i
	*(*int32)(unsafe.Add(a, uint32(ff))) = fg ^ (fg^lI)&i
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe ^ (fe^lH)&i
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc ^ (fc^lG)&i
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa ^ (fa^lF)&i
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8 ^ (e8^lE)&i
	fs = l0 + 80
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[301])))
	fu = l0 + 84
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[302])))
	fw = l0 + 88
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	fy = l0 + 92
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	fA = l0 + 96
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	lS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	fC = l0 + 100
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	lT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	fE = l0 + 104
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	fG = l0 + 108
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	fI = l0 + 112
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	lW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	fK = l0 + 116
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	lX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(fK))) = (fL^lX)&i ^ fL
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ ^ (fJ^lW)&i
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH ^ (fH^lV)&i
	*(*int32)(unsafe.Add(a, uint32(fE))) = fF ^ (fF^lU)&i
	*(*int32)(unsafe.Add(a, uint32(fC))) = fD ^ (fD^lT)&i
	*(*int32)(unsafe.Add(a, uint32(fA))) = fB ^ (fB^lS)&i
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz ^ (fz^lR)&i
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx ^ (fx^lQ)&i
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv ^ (fv^lP)&i
	*(*int32)(unsafe.Add(a, uint32(fs))) = ft ^ (ft^lO)&i
	lY = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	fM = l0 + 4
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	fO = l0 + 8
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	fQ = l0 + 12
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	fS = l0 + 16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	fU = l0 + 20
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	fW = l0 + 24
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	fY = l0 + 28
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	f0 = l0 + 32
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ma = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	f2 = l0 + 36
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	j = 0 - (int32(uint32(lY)>>2) ^ int32(uint32((o^7)&255-1)>>31))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j&(f4^mb) ^ f4
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3 ^ (f3^ma)&j
	*(*int32)(unsafe.Add(a, uint32(f0))) = f1 ^ (f1^l9)&j
	*(*int32)(unsafe.Add(a, uint32(fY))) = fZ ^ (fZ^l8)&j
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX ^ (fX^l7)&j
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV ^ (fV^l6)&j
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT ^ (fT^l5)&j
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR ^ (fR^l4)&j
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP ^ (fP^l3)&j
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN ^ (fN^lZ)&j
	f5 = l0 + 40
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	mc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	f7 = l0 + 44
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	md = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	f9 = l0 + 48
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	me = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	gb = l0 + 52
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	mf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	gd = l0 + 56
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	mg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	gf = l0 + 60
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	mh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	gh = -64
	gi = l0 - gh
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	mi = *(*int32)(unsafe.Add(a, uint32(b+24427008-gh)))
	gk = l0 + 68
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	gm = l0 + 72
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	mk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	gp = l0 + 76
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	ml = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(gp))) = (gq^ml)&j ^ gq
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn ^ (gn^mk)&j
	*(*int32)(unsafe.Add(a, uint32(gk))) = gl ^ (gl^mj)&j
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj ^ (gj^mi)&j
	*(*int32)(unsafe.Add(a, uint32(gf))) = gg ^ (gg^mh)&j
	*(*int32)(unsafe.Add(a, uint32(gd))) = ge ^ (ge^mg)&j
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc ^ (gc^mf)&j
	*(*int32)(unsafe.Add(a, uint32(f9))) = ga ^ (ga^me)&j
	*(*int32)(unsafe.Add(a, uint32(f7))) = f8 ^ (f8^md)&j
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6 ^ (f6^mc)&j
	gr = l0 + 80
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	mm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	gt = l0 + 84
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	mn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	gv = l0 + 88
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	gx = l0 + 92
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	mp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	gz = l0 + 96
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	mq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	gB = l0 + 100
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	mr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[335])))
	gD = l0 + 104
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	ms = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	gF = l0 + 108
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	mt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	gH = l0 + 112
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[338])))
	gJ = l0 + 116
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = (gK^mv)&j ^ gK
	*(*int32)(unsafe.Add(a, uint32(gH))) = gI ^ (gI^mu)&j
	*(*int32)(unsafe.Add(a, uint32(gF))) = gG ^ (gG^mt)&j
	*(*int32)(unsafe.Add(a, uint32(gD))) = gE ^ (gE^ms)&j
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC ^ (gC^mr)&j
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA ^ (gA^mq)&j
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy ^ (gy^mp)&j
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw ^ (gw^mo)&j
	*(*int32)(unsafe.Add(a, uint32(gt))) = gu ^ (gu^mn)&j
	*(*int32)(unsafe.Add(a, uint32(gr))) = gs ^ (gs^mm)&j
	mw = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	gL = 8
	mx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	gM = l0 + 4
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	my = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	gO = l0 + gL
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	mz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	gQ = l0 + 12
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[343])))
	gS = l0 + 16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[344])))
	gU = l0 + 20
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[345])))
	gW = l0 + 24
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	gY = l0 + 28
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	g0 = l0 + 32
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[348])))
	g2 = l0 + 36
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	k = 0 - (int32(uint32(mw)>>2) ^ int32(uint32((o^gL)&255-1)>>31))
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k&(g4^mG) ^ g4
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3 ^ (g3^mF)&k
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1 ^ (g1^mE)&k
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ ^ (gZ^mD)&k
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX ^ (gX^mC)&k
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV ^ (gV^mB)&k
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT ^ (gT^mA)&k
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gR ^ (gR^mz)&k
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP ^ (gP^my)&k
	*(*int32)(unsafe.Add(a, uint32(gM))) = gN ^ (gN^mx)&k
	g5 = l0 + 40
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	g7 = l0 + 44
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	mI = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	g9 = l0 + 48
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	hb = l0 + 52
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[353])))
	hd = l0 + 56
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[354])))
	hf = l0 + 60
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[355])))
	hh = -64
	hi = l0 - hh
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	mN = *(*int32)(unsafe.Add(a, uint32(b+24427128-hh)))
	hk = l0 + 68
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[356])))
	hm = l0 + 72
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[357])))
	ho = l0 + 76
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(ho))) = (hp^mQ)&k ^ hp
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn ^ (hn^mP)&k
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl ^ (hl^mO)&k
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj ^ (hj^mN)&k
	*(*int32)(unsafe.Add(a, uint32(hf))) = hg ^ (hg^mM)&k
	*(*int32)(unsafe.Add(a, uint32(hd))) = he ^ (he^mL)&k
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc ^ (hc^mK)&k
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha ^ (ha^mJ)&k
	*(*int32)(unsafe.Add(a, uint32(g7))) = g8 ^ (g8^mI)&k
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6 ^ (g6^mH)&k
	hq = l0 + 80
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[359])))
	hs = l0 + 84
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	mS = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[360])))
	hu = l0 + 88
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[361])))
	hw = l0 + 92
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[362])))
	hy = l0 + 96
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[363])))
	hA = l0 + 100
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[364])))
	hC = l0 + 104
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[365])))
	hE = l0 + 108
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	mY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[366])))
	hG = l0 + 112
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[367])))
	hI = l0 + 116
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(hI))) = (hJ^m0)&k ^ hJ
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH ^ (hH^mZ)&k
	*(*int32)(unsafe.Add(a, uint32(hE))) = hF ^ (hF^mY)&k
	*(*int32)(unsafe.Add(a, uint32(hC))) = hD ^ (hD^mX)&k
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB ^ (hB^mW)&k
	*(*int32)(unsafe.Add(a, uint32(hy))) = hz ^ (hz^mV)&k
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx ^ (hx^mU)&k
	*(*int32)(unsafe.Add(a, uint32(hu))) = hv ^ (hv^mT)&k
	*(*int32)(unsafe.Add(a, uint32(hs))) = ht ^ (ht^mS)&k
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr ^ (hr^mR)&k
	y = l0 + 72
	nF = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = nF
	hK = -64
	z = l0 - hK
	nG = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = nG
	hL = 56
	A = l0 + hL
	nH = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = nH
	hM = 48
	B = l0 + hM
	nI = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = nI
	hN = 40
	C = l0 + hN
	nJ = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = nO
	n = 0
	hO = 80
	D = l0 + hO
	m1 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = n - m1
	hP = 84
	E = l0 + hP
	m2 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = n - m2
	hQ = 88
	F = l0 + hQ
	m3 = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = n - m3
	hR = 92
	G = l0 + hR
	m4 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = n - m4
	hS = 96
	H = l0 + hS
	m5 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = n - m5
	hT = 100
	I = l0 + hT
	m6 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = n - m6
	hU = 104
	J = l0 + hU
	m7 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = n - m7
	hV = 108
	K = l0 + hV
	m8 = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = n - m8
	hW = 112
	L = l0 + hW
	m9 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = n - m9
	hX = 116
	N = l0 + hX
	na = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = n - na
	hY = 8
	hZ = c + hY
	iJ = 12
	nb = *(*int32)(unsafe.Add(a, uint32(c+iJ)))
	h0 = l0 + 4
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	iK = 16
	nc = *(*int32)(unsafe.Add(a, uint32(c+iK)))
	h2 = l0 + hY
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	iL = 20
	nd = *(*int32)(unsafe.Add(a, uint32(c+iL)))
	h4 = l0 + iJ
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	iM = 24
	ne = *(*int32)(unsafe.Add(a, uint32(c+iM)))
	h6 = l0 + iK
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	iN = 28
	nf = *(*int32)(unsafe.Add(a, uint32(c+iN)))
	h8 = l0 + iL
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	iO = 32
	ng = *(*int32)(unsafe.Add(a, uint32(c+iO)))
	ia = l0 + iM
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	iP = 36
	nh = *(*int32)(unsafe.Add(a, uint32(c+iP)))
	ic = l0 + iN
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ni = *(*int32)(unsafe.Add(a, uint32(c+hN)))
	ie = l0 + iO
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	iQ = 44
	nj = *(*int32)(unsafe.Add(a, uint32(c+iQ)))
	ih = l0 + iP
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	l = n - R
	ij = *(*int32)(unsafe.Add(a, uint32(l0)))
	nk = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l&(ij^nk) ^ ij
	*(*int32)(unsafe.Add(a, uint32(ih))) = ii ^ (ii^nj)&l
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig ^ (ig^ni)&l
	*(*int32)(unsafe.Add(a, uint32(ic))) = id ^ (id^nh)&l
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib ^ (ib^ng)&l
	*(*int32)(unsafe.Add(a, uint32(h8))) = h9 ^ (h9^nf)&l
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7 ^ (h7^ne)&l
	*(*int32)(unsafe.Add(a, uint32(h4))) = h5 ^ (h5^nd)&l
	*(*int32)(unsafe.Add(a, uint32(h2))) = h3 ^ (h3^nc)&l
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1 ^ (h1^nb)&l
	ik = *(*int32)(unsafe.Add(a, uint32(C)))
	nl = *(*int32)(unsafe.Add(a, uint32(c+hM)))
	il = l0 + iQ
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	iR = 52
	nm = *(*int32)(unsafe.Add(a, uint32(c+iR)))
	in = *(*int32)(unsafe.Add(a, uint32(B)))
	nn = *(*int32)(unsafe.Add(a, uint32(c+hL)))
	io = l0 + iR
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iS = 60
	no = *(*int32)(unsafe.Add(a, uint32(c+iS)))
	iq = *(*int32)(unsafe.Add(a, uint32(A)))
	np = *(*int32)(unsafe.Add(a, uint32(c+64)))
	ir = l0 + iS
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	iT = 68
	nq = *(*int32)(unsafe.Add(a, uint32(c+iT)))
	it = *(*int32)(unsafe.Add(a, uint32(z)))
	nr = *(*int32)(unsafe.Add(a, uint32(hZ-hK)))
	iu = l0 + iT
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iU = 76
	ns = *(*int32)(unsafe.Add(a, uint32(c+iU)))
	iw = *(*int32)(unsafe.Add(a, uint32(y)))
	nt = *(*int32)(unsafe.Add(a, uint32(c+hO)))
	ix = l0 + iU
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	nu = *(*int32)(unsafe.Add(a, uint32(c+hP)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = (iy^nu)&l ^ iy
	*(*int32)(unsafe.Add(a, uint32(y))) = iw ^ (iw^nt)&l
	*(*int32)(unsafe.Add(a, uint32(iu))) = iv ^ (iv^ns)&l
	*(*int32)(unsafe.Add(a, uint32(z))) = it ^ (it^nr)&l
	*(*int32)(unsafe.Add(a, uint32(ir))) = is ^ (is^nq)&l
	*(*int32)(unsafe.Add(a, uint32(A))) = iq ^ (iq^np)&l
	*(*int32)(unsafe.Add(a, uint32(io))) = ip ^ (ip^no)&l
	*(*int32)(unsafe.Add(a, uint32(B))) = in ^ (in^nn)&l
	*(*int32)(unsafe.Add(a, uint32(il))) = im ^ (im^nm)&l
	*(*int32)(unsafe.Add(a, uint32(C))) = ik ^ (ik^nl)&l
	iz = *(*int32)(unsafe.Add(a, uint32(D)))
	nv = *(*int32)(unsafe.Add(a, uint32(c+hQ)))
	iA = *(*int32)(unsafe.Add(a, uint32(E)))
	nw = *(*int32)(unsafe.Add(a, uint32(c+hR)))
	iB = *(*int32)(unsafe.Add(a, uint32(F)))
	nx = *(*int32)(unsafe.Add(a, uint32(c+hS)))
	iC = *(*int32)(unsafe.Add(a, uint32(G)))
	ny = *(*int32)(unsafe.Add(a, uint32(c+hT)))
	iD = *(*int32)(unsafe.Add(a, uint32(H)))
	nz = *(*int32)(unsafe.Add(a, uint32(c+hU)))
	iE = *(*int32)(unsafe.Add(a, uint32(I)))
	nA = *(*int32)(unsafe.Add(a, uint32(c+hV)))
	iF = *(*int32)(unsafe.Add(a, uint32(J)))
	nB = *(*int32)(unsafe.Add(a, uint32(c+hW)))
	iG = *(*int32)(unsafe.Add(a, uint32(K)))
	nC = *(*int32)(unsafe.Add(a, uint32(c+hX)))
	iH = *(*int32)(unsafe.Add(a, uint32(L)))
	nD = *(*int32)(unsafe.Add(a, uint32(c+120)))
	iI = *(*int32)(unsafe.Add(a, uint32(N)))
	nE = *(*int32)(unsafe.Add(a, uint32(c+124)))
	*(*int32)(unsafe.Add(a, uint32(N))) = (iI^nE)&l ^ iI
	*(*int32)(unsafe.Add(a, uint32(L))) = iH ^ (iH^nD)&l
	*(*int32)(unsafe.Add(a, uint32(K))) = iG ^ (iG^nC)&l
	*(*int32)(unsafe.Add(a, uint32(J))) = iF ^ (iF^nB)&l
	*(*int32)(unsafe.Add(a, uint32(I))) = iE ^ (iE^nA)&l
	*(*int32)(unsafe.Add(a, uint32(H))) = iD ^ (iD^nz)&l
	*(*int32)(unsafe.Add(a, uint32(G))) = iC ^ (iC^ny)&l
	*(*int32)(unsafe.Add(a, uint32(F))) = iB ^ (iB^nx)&l
	*(*int32)(unsafe.Add(a, uint32(E))) = iA ^ (iA^nw)&l
	*(*int32)(unsafe.Add(a, uint32(D))) = iz ^ (iz^nv)&l
	m.G0 = c + 128
	return
}
func Fn27545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var b, ap, Q, R, aq, f, g, d, o, C, c, w, p, h, q, S int32
	var T, U, x, V, W, ar, X, Y, Z, aa, y, D, as, E, F, G int32
	var i, r, j, s, t, e, ab, H, ac, ad, I, ae, af, z, ag, u int32
	var J, K, ah, at, ai, L, aj, k, ak, A, al, am, au, an, ao, B int32
	var N, O, l, n, v, P int32
	_ = ap
	b = 0
	if l7&-7 == 1 {
		goto j
	}
	Fn27549(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l6 != 0 {
		goto l
	}
	if l3 == l {
		P = n
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	P = -1
e:
	if l5 != 0 {
		goto m
	}
n:
	return P
f:
	I = -1
	if ab != 0 {
		l = e
		n = I
		v = b
		goto a
	}
	ae = -1
	if ad&int32(int64(ae<<(uint(H)%32))^int64(ae)) != 0 {
		l = e
		n = I
		v = b
		goto a
	}
	if l7&2 != 0 {
		k = e
		goto c
	}
	af = int32(uint32(H) >> 1)
	if af == 0 {
		k = e
		goto c
	}
	if uint32(l3) < uint32(e) {
		goto o
	}
	z = l3
p:
	ag = 68
	if uint32(l3) <= uint32(e) {
		goto q
	}
	u = e
	J = af
r:
	K = int32(*(*int8)(unsafe.Add(a, uint32(l2+u))))
	if K == 61 {
		goto s
	}
	if l4 != 0 {
		goto t
	}
u:
	N = u
	O = 28
g:
	*(*int32)(unsafe.Add(a, _consts[26])) = O
	l = N
	n = I
	v = b
	goto a
v:
	f = b
	g = b
	d = b
	o = b
	C = b
h:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2+f))))
	w = 1
	p = -1
	h = 8
	q = 255
	S = c - 65
	T = int32(uint32(Q^c+w^p)>>(uint(h)%32))&63 | int32(uint32(c^R+w^p)>>(uint(h)%32))&62 | (c+185)&int32(uint32((c-123)&(c+65439^p))>>(uint(h)%32))&q | (c+4)&int32(uint32((c-58)&(c+65488^p))>>(uint(h)%32))&q | int32(uint32((c-91)&(S^p))>>(uint(h)%32))&S&q
	U = int32(uint32((T-w)&(c^65470+w))>>(uint(h)%32))&q | T
	if U == q {
		goto w
	}
	y = U + o<<6
	if uint32(g) < 2 {
		goto x
	}
	D = g - 2
	if uint32(l1) <= uint32(d) {
		goto y
	}
	as = int32(uint32(y) >> (uint(D) % 32))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(as)
	E = D
	F = d + 1
z:
	G = f + 1
	if uint32(G) < uint32(l3) {
		goto A
	}
	i = f + 1
	r = 0
	j = E
	s = F
	t = y
b:
	if uint32(j) <= 4 {
		e = i
		ab = r
		H = j
		ac = s
		ad = t
		goto f
	}
	l = i
	n = -1
	v = b
	goto a
j:
	if l3 == 0 {
		goto B
	}
	ap = base.B2i32(uint32(l7) < 4)
	if uint32(l7) < 4 {
		goto C
	}
	Q = 16288
D:
	if uint32(l7) < 4 {
		goto E
	}
	R = 16338
F:
	goto v
B:
	e = b
	ab = b
	H = b
	ac = b
	ad = b
	goto f
C:
	Q = 16336
	goto D
E:
	R = 16340
	goto F
k:
	return 0
w:
	x = 0
	if l4 == x {
		goto G
	}
	V = base.I32_extend8_s(c)
	W = Fn28014(m, l4, V)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ar == V&255 {
		goto H
	}
	X = 0
I:
	if X == 0 {
		i = f
		r = x
		j = g
		s = d
		t = o
		goto b
	}
	Y = f + 1
	if uint32(Y) < uint32(l3) {
		f = Y
		goto h
	}
	Z = C + 1
	if uint32(Z) < uint32(l3) {
		goto J
	}
	aa = Z
K:
	i = aa
	r = x
	j = g
	s = d
	t = o
	goto b
G:
	i = C
	r = x
	j = g
	s = d
	t = o
	goto b
H:
	X = W
	goto I
J:
	aa = l3
	goto K
x:
	E = g + 6
	F = d
	goto z
y:
	*(*int32)(unsafe.Add(a, _consts[26])) = 68
	i = f
	r = 1
	j = D
	s = d
	t = y
	goto b
A:
	f = G
	g = E
	d = F
	o = y
	C = G
	goto h
c:
	ak = 0
	if l4 == ak {
		B = k
		goto d
	}
	if uint32(l3) <= uint32(k) {
		B = k
		goto d
	}
	A = k
L:
	al = int32(*(*int8)(unsafe.Add(a, uint32(l2+A))))
	am = Fn28014(m, l4, al)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if au == al&255 {
		goto M
	}
	an = 0
N:
	if an == 0 {
		B = A
		goto d
	}
	ao = A + 1
	if l3 != ao {
		A = ao
		goto L
	}
	B = l3
d:
	l = B
	n = ak
	v = ac
	goto a
o:
	z = e
	goto p
q:
	N = z
	O = ag
	goto g
O:
	k = u + 1
	goto c
P:
	N = z
	O = ag
	goto g
i:
	if L == 0 {
		goto O
	}
	aj = u + 1
	if z != aj {
		u = aj
		J = L
		goto r
	}
	goto P
s:
	L = J - 1
	goto i
t:
	ah = Fn28014(m, l4, K)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if at == K&255 {
		goto Q
	}
	ai = 0
R:
	if ai != 0 {
		L = J
		goto i
	}
	goto u
Q:
	ai = ah
	goto R
M:
	an = am
	goto N
l:
	*(*int32)(unsafe.Add(a, uint32(l6))) = l2 + l
	P = n
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(l5))) = v
	goto n
}
