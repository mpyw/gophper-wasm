//go:build !arm64 && !amd64

package p127

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p126"
	"unsafe"
)

func Fn779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, b, O, P, Q, l, r, s, R, S, t, T, n, u, U int32
	var v, V, W, X, Y, h, w, i, x, y, Z, g, z, o, aa, ab int32
	var A, B, ac, C, D, ad, ae, af, E, c, ag, ah, p, F, ai, aj int32
	var ak, al, am, an, e, G, f, ao, H, I, j, J, q, K, ap, aq int32
	var ar, L, as, at, au, av, aw, ax, ay, N, az, aA, aB int32
	_ = am
	k = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -20
	P = Fn9560(m, O, 9131331, d+-32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		h = 23159960
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if r == 8 {
		goto h
	}
	n = l
	u = r
i:
	if u&255 == 7 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(v)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+56))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = X
d:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(w)
	i = Fn11250(m, h, 8424622, 6)
	a = m.M
	if i == w {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if x == 12 {
		goto k
	}
	g = i
	z = x
l:
	if z&255 == 0 {
		goto e
	}
	o = Fn11630(m, g, d+-1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+63)))
	if ab == 1 {
		goto m
	}
	if 4294967287 < uint32(o-16) {
		p = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn11873(m, 9176122, d+-48)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = b - -64
	return
a:
	return
h:
	s = 0
	Fn8924(m, s, 8192, 8938125, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	if S != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	n = t
	u = T
	goto i
j:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	h = U
	goto d
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	switch F - 15 {
	case 0, 16:
		goto g
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto n
	default:
	}
	if F == -15 {
		goto g
	}
n:
	Fn9533(m, 1, 9104650, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto c
e:
	p = 15
	goto f
k:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	g = y
	z = Z
	goto l
m:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		goto o
	}
	C = g
	D = A
p:
	switch D&255 - 2 {
	case 0:
		goto q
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
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
		E = 8710061
	}
F:
	c = E
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8424622
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	Fn9532(m, 2, 8678595, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
D:
	E = 8704188
	goto F
r:
	c = 8779819
	goto b
q:
	c = 8799752
	goto b
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	c = 8493834
	goto b
C:
	c = 8894789
	goto b
B:
	c = 8890053
	goto b
v:
	c = 8414624
	goto b
A:
	c = 8837936
	goto b
z:
	c = 8838188
	goto b
x:
	c = 8868385
	goto b
u:
	c = 8757634
	goto b
t:
	c = 8493975
	goto b
s:
	c = 8459706
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c = af + 16
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	C = B + 8
	D = ac
	goto p
g:
	aj = Fn780(m, h, d+-12, d+-16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = Fn9569(m, l1, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(e-28))) = G
	*(*int32)(unsafe.Add(a, uint32(e-52))) = 435
	*(*int32)(unsafe.Add(a, uint32(e-56))) = 436
	f = e - 32
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	H = e - 24
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J = 15
	if j < G {
		goto G
	}
	q = j + p - J
H:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	K = e - 88
	ap = Fn13289(m, K, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto I
	}
	if j != -15 {
		goto c
	}
	if I == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(H)))
	av = Fn13294(m, K, at, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto J
	}
	N = 0
	Fn8924(m, N, 2, 9236167, N)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9438(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto c
G:
	q = j - p + J
	goto H
I:
	Fn11796(m, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	L = 0
	Fn8924(m, L, 2, 8434883, L)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
J:
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9438(m, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto c
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, l, g, n, A, B, af, q, r, C, ag, e, D, s, ah, E int32
	var ai, t, o, F, u, v, aj, G, ak, al, h, i, H, I, J, am int32
	var j, an, ao, f, ap, aq, K, L, N, ar, w, O, P, Q, as, R int32
	var S, at, au, av, T, b, aw, U, V, ax, k, p, ay, W, az, x int32
	var y, X, d, z, Y, aA, Z, aB, aa, aC, ab, ac, aD, aE, aF, ad int32
	var c int32
	ae = m.G0
	l = ae - 16
	m.G0 = l
	g = 1
	if l0 == 0 {
		c = g
		goto c
	}
	n = Fn11250(m, l0, 8399997, 10)
	a = m.M
	if n == 0 {
		c = g
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if A == 12 {
		goto i
	}
	q = n
	r = A
j:
	switch r & 255 {
	case 0:
		c = g
		goto c
	default:
		e = q
		D = r
	case 10:
		goto k
	}
l:
	switch D&255 - 6 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P == 10 {
		goto o
	}
	R = e
	S = P
p:
	switch S&255 - 2 {
	case 0:
		goto q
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
	case 8, 9, 13, 15:
		goto y
	case 10:
		goto z
	case 11:
		goto A
	case 12:
		goto B
	case 14:
		goto C
	case 16:
		goto D
	case 17:
		goto E
	default:
		T = 8710061
	}
F:
	b = T
a:
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	Fn9532(m, 2, 8677530, l)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	c = 0
c:
	m.G0 = l + 16
	return c
i:
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	q = B
	r = af
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	e = C + 8
	D = ag
	goto l
d:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = Fn9485(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	if k != 0 {
		goto G
	}
H:
	Fn9438(m, v)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	if p != 0 {
		c = 1
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9438(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	c = ad
	goto c
f:
	V = 0
	Fn9533(m, 2, U, V)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	k = L
	p = V
	goto d
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if F == 0 {
		c = g
		goto c
	}
	u = 0
	v = Fn9488(m, F, 4, u)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G == 0 {
		k = u
		p = 1
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	h = al
	i = u
	H = G
I:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if I != 6 {
		goto J
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if an&64 != 0 {
		f = j
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ao + 1
	f = j
g:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap + aq + K
	*(*int32)(unsafe.Add(a, uint32(v+i<<2))) = f
	L = i + K
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		goto K
	}
	ar = Fn27955(m, f+16)
	a = m.M
	if ar == N {
		w = L
		goto h
	}
	U = 8540732
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	E = Fn9485(m, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if t != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	c = g
	goto c
b:
	return 0
L:
	base.MemoryCopy(m, E, s+16, t)
	goto M
N:
	k = w
	p = 1
	goto d
h:
	O = H - 1
	if O != 0 {
		h = h + (ak<<1&8 ^ 24)
		i = w
		H = O
		goto I
	}
	goto N
J:
	if I == 0 {
		w = i
		goto h
	}
	J = Fn11641(m, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if J != 0 {
		f = J
		goto g
	}
	k = i
	p = 0
	goto d
K:
	U = 8535899
	goto f
D:
	T = 8704188
	goto F
r:
	b = 8779819
	goto a
q:
	b = 8799752
	goto a
y:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	b = 8493834
	goto a
C:
	b = 8894789
	goto a
B:
	b = 8890053
	goto a
v:
	b = 8414624
	goto a
A:
	b = 8837936
	goto a
z:
	b = 8838188
	goto a
x:
	b = 8868385
	goto a
u:
	b = 8757634
	goto a
t:
	b = 8493975
	goto a
s:
	b = 8459706
	goto a
w:
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+16))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	b = av + 16
	goto a
o:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	R = Q + 8
	S = as
	goto p
G:
	x = W
	y = v
	X = k
O:
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z != 0 {
		goto P
	}
Q:
	Y = x + z
	aA = 0
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aA)
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z&64 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = aB - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		goto e
	}
	if Z&128 != 0 {
		goto R
	}
	Fn9438(m, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
e:
	ab = 1
	ac = X - ab
	if ac != 0 {
		x = Y + ab
		y = y + 4
		X = ac
		goto O
	}
	goto H
P:
	base.MemoryCopy(m, x, d+16, z)
	goto Q
R:
	Fn27978(m, d)
	a = m.M
	goto e
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, W, w, X, Y, b, q, Z, aa, ab, f, ac, ad, x, y, z int32
	var ae, h, af, A, ag, B, C, k, ah, ai, g, r, aj, ak, D, E int32
	var F, al, i, am, an, G, H, I, J, ao, K, j, ap, L, N, aq int32
	var O, e, ar, as, P, c, at, au, av, l, Q, aw, R, ax, s, ay int64
	var az, n, o, S, p, aA, T, U, aB, t, V, d, u int64
	if l2 == 2 {
		goto j
	}
	O = base.I64_extend_i32_s(l1)
	e = -1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b == 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(q != 31153)&base.B2i32(q != 7247) != 0 {
		d = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch Z + 5 {
	case 0, 5:
		goto k
	default:
		d = e
	}
a:
	u = d
l:
	if u < 0 {
		goto m
	}
	*(*uint32)(unsafe.Add(a, uint32(l3))) = uint32(u)
	return 0
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if v != 0 {
		goto n
	}
	w = 0
o:
	Fn9215(m, 0, w, 8, 2, 1, 6, 8899915, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto p
	}
	return -1
n:
	W = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = W
	goto o
p:
	return 0
k:
	if 1 < uint32(l2) {
		d = e
		goto a
	}
	if l2 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		goto r
	}
	P = 0
s:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	c = O + P
t:
	if q == 7247 {
		goto u
	}
	if c < 0 {
		d = e
		goto a
	}
	U = c
v:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	t = U
	V = aB
w:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	d = t + V
	goto a
q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+8))
	c = O - ar
	goto t
r:
	as = *(*int64)(unsafe.Add(a, uint32(b)+96))
	P = as
	goto s
u:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ab != 1 {
		goto g
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if at+c < 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	au = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	ac = base.B2i32(f < 0)
	if f < 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	if ad <= f {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if x == 0 {
		goto x
	}
	y = x + f*20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 0 <= z {
		h = z
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if ae != 1 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8
	l = -1
e:
	if l == -1 {
		d = e
		goto a
	}
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A != 0 {
		goto y
	}
z:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	R = aw + c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	u = R
	goto l
g:
	if c < 0 {
		goto A
	}
	o = c
B:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	S = base.I64_extend_i32_u(L)
	if uint64(o) < uint64(S) {
		goto C
	}
	p = S
D:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	T = p + aA
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	N = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(b))) = L - N
	aq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq + N
	t = o - p
	V = T
	goto w
b:
	af = Fn12000(m, h)
	a = m.M
	if af != 0 {
		goto E
	}
	av = Fn27710(m, h, c-au, 1)
	a = m.M
	l = av
	goto e
h:
	if ac == 0 {
		h = f
		goto b
	}
	l = -1
	goto e
x:
	h = f
	goto b
E:
	*(*int32)(unsafe.Add(a, _consts[4])) = 70
	l = -1
	goto e
y:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != -4 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto z
F:
	Fn27978(m, A)
	a = m.M
	goto G
A:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+8))
	s = ax + c
	if s < 0 {
		d = e
		goto a
	}
	C = 0
	k = -1
	if b == C {
		j = k
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ah != 7247 {
		j = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch ai + 5 {
	case 0, 5:
		goto H
	default:
		j = k
	}
c:
	if j == -1 {
		d = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ap != 7247 {
		U = s
		goto v
	}
	o = s
	goto B
H:
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+64))
	r = 0
	aj = base.B2i32(g < r)
	if g < r {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak <= g {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if D == 0 {
		goto I
	}
	E = D + g*20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 0 <= F {
		i = F
		goto d
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if al != 1 {
		i = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8
	n = -1
f:
	if n == -1 {
		j = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if an == 7247 {
		goto J
	}
	G = C
	H = 88
K:
	*(*int32)(unsafe.Add(a, uint32(H+b))) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J != 0 {
		goto L
	}
M:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	j = I
	goto c
d:
	am = Fn12000(m, i)
	a = m.M
	if am != 0 {
		goto N
	}
	az = Fn27710(m, i, ay, r)
	a = m.M
	n = az
	goto f
i:
	if aj == 0 {
		i = g
		goto d
	}
	n = -1
	goto f
I:
	i = g
	goto d
N:
	*(*int32)(unsafe.Add(a, _consts[4])) = 70
	n = -1
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	G = -1
	H = 48
	goto K
L:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != -4 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto M
O:
	Fn27978(m, J)
	a = m.M
	goto P
C:
	p = o
	goto D
m:
	return -1
}
func Fn1030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Z, e, aa, z, ab, f, ac, g, d, ad, ae, h, af, A, ag, l int32
	var n, B, C, D, i, E, j, F, ah, o, ai, p, aj, G, ak, al int32
	var H, am, an, ao, ap, q, aq, b, ar, c, as, at, au, av, I, J int32
	var aw, ax, r, s, ay, K, L, N, O, t, u, az, P, Q, v, R int32
	var S, T, aA, w, aB, x, aC, U, V, aD, aE, aF, aG, aH, aI, W int32
	var aJ, aK, aL, X, Y, y, k, aM, aN, aO, aP int32
	Z = m.G0
	e = Z - 16
	m.G0 = e
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aa != 2 {
		goto n
	}
	g = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ad == 8 {
		goto o
	}
	o = d
p:
	if o != 0 {
		goto q
	}
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
n:
	z = 2
	Fn9524(m, z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	ac = m.ExcPending
	if ac == 0 {
		goto c
	}
a:
	return
i:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(aq-504)))
	ar = m.G0
	c = ar - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	as = Fn21332(m, c+8, b, 5, c+4)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	if as == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if au != 0 {
		goto r
	}
	X = 43
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = X
b:
	Y = c + 8
	y = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if y == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	if k == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM != -1059136595 {
		goto d
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(k)+24)))
	if uint32(aN) < uint32(y) {
		goto d
	}
	aO = y - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+24)) = uint16(aO)
d:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.G0 = c + 16
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = aP
	goto c
t:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = ap
	goto i
q:
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	Fn9525(m, 3, 1, an+16, 0, g)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
f:
	p = l0 - -64
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aj == 4 {
		goto u
	}
	ak = Fn9548(m, p, e+12, 2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto t
	}
	H = 0
	Fn9525(m, 9, 2, H, H, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
o:
	if d == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if h == d {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if af&1 != 0 {
		goto v
	}
	D = h
w:
	i = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = base.B2i32(i == d)
	if i == d {
		j = E
		goto g
	}
	if i != 0 {
		D = i
		goto w
	}
	j = E
g:
	F = j
x:
	if F != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	o = ah
	goto p
v:
	A = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if A == 0 {
		goto y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+288))
	l = ag
	n = A - 1
z:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	C = base.B2i32(B == d)
	if B == d {
		j = C
		goto g
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto z
	}
	j = C
	goto g
y:
	F = 0
	goto x
u:
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	q = G
	goto i
r:
	av = Fn21772(m, b+1216)
	a = m.M
	I = q & 4
	J = Fn21772(m, b+1112)
	a = m.M
	if int32(uint32(I)>>2) == J {
		goto A
	}
B:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = Fn21901(m, b, base.B2i32(I != 0))
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if r != 0 {
		goto C
	}
	K = 0
D:
	if K != 0 {
		goto j
	}
	if s == 81 {
		goto j
	}
	if s != 0 {
		L = s
		goto E
	}
j:
	L = r
E:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	N = 1
F:
	O = q & 1
	if O != av {
		goto G
	}
	v = N
H:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+199)))
	S = R & 1
	if R&2 == 0 {
		goto I
	}
	T = 1112
	if S == 0 {
		w = T
		goto h
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b+1216)+72)))
	if aA&1 != 0 {
		w = T
		goto h
	}
	x = 0
k:
	if x != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aC == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V == -1 {
		goto l
	}
	Fn21907(m, U+48, V)
	a = m.M
l:
	if v == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aE = Fn21633(m, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aG != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 42
e:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH|(v^1) != 0 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2077)))
	if aI&8 != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if W == 0 {
		goto b
	}
	aJ = Fn21666(m, W, b, 0)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aL != 0 {
		goto b
	}
	X = 42
	goto s
A:
	aw = Fn21838(m, b)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == J {
		N = 0
		goto F
	}
	goto B
C:
	K = base.B2i32(r != 81)
	goto D
G:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = Fn21902(m, b, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if t != 0 {
		goto J
	}
	P = 0
K:
	if P != 0 {
		goto m
	}
	if u == 81 {
		goto m
	}
	if u != 0 {
		Q = u
		goto L
	}
m:
	Q = t
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	v = 1
	goto H
J:
	P = base.B2i32(t != 81)
	goto K
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+b)+72)))
	x = aB & 1
	goto k
I:
	if S != 0 {
		w = 1216
		goto h
	}
	x = 0
	goto k
}
func Fn1593(m *base.Module, l0 int32) {
	a := m.M
	var x, aa, ab, ac, ad, ae, y, o, af, z, ag, A, B, C, D, E int32
	var f, b, F, ah, ai, aj, G, g, ak, al, am, H, h, I, J, i int32
	var p, an, ao, ap, K, j, L, aq, ar, c, as, N, e, q, O, P int32
	var at, au, r, Q, av, R, aw, S, T, s, d, k, ax, t, U, ay int32
	var V, az, l, aA, u, W, aB, X, aC, v, Y, w, aD, Z, aE, n int32
	var aF, aG, aH, aI, aJ, aK int32
	_ = aH
	x = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = Fn12483(m, ab, 8513853, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	y = ae + 1
	if y != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if o == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	z = af + 1
	if z == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
c:
	if ac == 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A != 0 {
		goto k
	}
l:
	L = Fn9457(m)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(ar)
	n = L
d:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = Fn1556(m, aG, 0, 8513853, n)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn9438(m, aJ)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
m:
	return
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = y
	goto h
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == 0 {
		goto m
	}
	goto j
b:
	Z = 0
	Fn11869(m, Z, 8843473, Z)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	n = x
	goto d
n:
	c = Fn9485(m, j)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N == 0 {
		w = c
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = 24
	O = N * q
	P = O - q
	at = base.I32_div_u_s(P, q)
	if at&1 == 0 {
		goto o
	}
	T = e
	s = c
p:
	if uint32(P) < 24 {
		w = s
		goto e
	}
	d = T
	k = s
q:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ax != 0 {
		goto r
	}
	l = k
s:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	if aA != 0 {
		goto t
	}
	v = l
u:
	Y = d + 48
	if Y != e+O {
		d = Y
		k = v
		goto q
	}
	w = v
e:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(w-1))) = uint8(aD)
	n = c
	goto d
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = 536870911
	D = A + C
	E = D & C
	if E == 0 {
		goto v
	}
	f = 0
	b = B
	F = (E + 1) & 1073741822
w:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if ah != 0 {
		goto x
	}
	g = f
y:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
	if ak != 0 {
		goto z
	}
	h = g
A:
	I = b + 48
	J = F - 2
	if J != 0 {
		f = h
		b = I
		F = J
		goto w
	}
	if D&1 != 0 {
		j = h
		goto f
	}
	i = h
	p = I
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if an == 0 {
		j = i
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	K = ap + 1
	if uint32(-25-i) < uint32(K) {
		goto b
	}
	j = i + K
f:
	if j != 0 {
		goto n
	}
	goto l
v:
	i = 0
	p = B
	goto B
x:
	ai = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = aj + 1
	if uint32(-25-f) < uint32(G) {
		goto b
	}
	g = f + G
	goto y
z:
	al = *(*int32)(unsafe.Add(a, uint32(b+44)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = am + 1
	if uint32(-25-g) < uint32(H) {
		goto b
	}
	h = g + H
	goto A
o:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if au != 0 {
		goto C
	}
	S = c
D:
	T = e + 24
	s = S
	goto p
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if Q != 0 {
		goto E
	}
F:
	av = *(*int32)(unsafe.Add(a, uint32(r)+12))
	R = c + av
	aw = 32
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aw)
	S = R + 1
	goto D
E:
	base.MemoryCopy(m, c, r+16, Q)
	goto F
r:
	t = *(*int32)(unsafe.Add(a, uint32(d+20)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if U != 0 {
		goto G
	}
H:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+12))
	V = k + ay
	az = 32
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(az)
	l = V + 1
	goto s
G:
	base.MemoryCopy(m, k, t+16, U)
	goto H
t:
	u = *(*int32)(unsafe.Add(a, uint32(d+44)))
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if W != 0 {
		goto I
	}
J:
	aB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	X = l + aB
	aC = 32
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(aC)
	v = X + 1
	goto u
I:
	base.MemoryCopy(m, l, u+16, W)
	goto J
}
func Fn2594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, g, F, h, G, H, I, J, K, L, r, N, i, j, O int32
	var s, P, Q, R, S, T, t, U, V, p, W, u, X, Y, Z, aa int32
	var ab, ac, ad, ae, c, v, af, ag, w, x, y, z, ah, ai, aj, ak int32
	var al, am, an, ao, A, e, q, k, l, ap, B, aq, ar, as, at, au int32
	var av, aw, n, ax, ay, az, o, d, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, C, f, aK, aL, D, aM, aN int32
	_, _, _, _, _, _, _ = G, I, Q, ab, ar, at, aM
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	g = Fn11253(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
	I = Fn11292(m, g, 8891910, 5, b - -64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+92))
	r = m.T0[L].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	i = Fn27955(m, r)
	a = m.M
	j = Fn9485(m, i&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	s = j + 16
	if i != 0 {
		goto g
	}
h:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	Q = Fn11292(m, g, 8814154, 4, b - -64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+136))
	Fn2557(m, S, b+8, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	U = *(*int32)(unsafe.Add(a, uint32(t)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+80))
	p = m.T0[V].(func(*base.Module, int32, int32) int32)(m, t, b+44)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = Fn11253(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	Fn11320(m, u, p, 1894)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn11312(m, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn9482(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn11292(m, g, 8817414, 8, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn11796(m, b+8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Fn22872(m, b+8, h, 1, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c <= 0 {
		goto i
	}
	if uint32(c) <= 31 {
		goto j
	}
	if uint32(c+128) <= 8 {
		goto k
	}
	if uint32(c-65536) <= 34 {
		goto l
	}
	if uint32(c-65792) <= 32 {
		goto m
	}
	if uint32(c-66048) <= 13 {
		goto n
	}
	if uint32(c-66304) <= 21 {
		goto o
	}
	if uint32(c-66560) <= 8 {
		goto p
	}
	if c&-2 == 66816 {
		goto q
	}
	A = 9005711
r:
	e = A
b:
	q = e
s:
	k = Fn27955(m, q)
	a = m.M
	l = Fn9485(m, k&-8+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l))) = 94489280513
	B = l + 16
	if k != 0 {
		goto t
	}
u:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ar = Fn11292(m, g, 8841197, 6, b - -64)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = Fn25523(m, b+8)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn11256(m, 24)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	n = -184
v:
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ay = Fn22823(m, h, ax, b+48)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d <= 0 {
		goto w
	}
	if uint32(d) <= 31 {
		goto x
	}
	if uint32(d+128) <= 8 {
		goto y
	}
	if uint32(d-65536) <= 34 {
		goto z
	}
	if uint32(d-65792) <= 32 {
		goto A
	}
	if uint32(d-66048) <= 13 {
		goto B
	}
	if uint32(d-66304) <= 21 {
		goto C
	}
	if uint32(d-66560) <= 8 {
		goto D
	}
	if d&-2 == 66816 {
		goto E
	}
	C = 9005711
F:
	f = C
c:
	aK = Fn27955(m, o)
	a = m.M
	Fn9577(m, b+8, o, aK, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
G:
	D = n + 8
	if D != 0 {
		n = D
		goto v
	}
	aM = Fn11292(m, g, 8553934, 6, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
H:
	m.G0 = b + 80
	return g
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	G = Fn11292(m, g, 8891910, 5, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto H
g:
	base.MemoryCopy(m, s, r, i)
	goto h
i:
	v = b + 8
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	switch af {
	case 0:
		y = 9355702
		goto d
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = z
	goto s
d:
	z = y
	goto e
I:
	y = b + 27
	goto d
J:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+28))
	w = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if w != 0 {
		goto K
	}
	x = 9355702
L:
	z = x
	goto e
K:
	x = w
	goto L
j:
	ah = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[8])))
	e = ah
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[9])))
	e = ai
	goto b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[10])))
	e = aj
	goto b
m:
	ak = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[11])))
	e = ak
	goto b
n:
	al = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[12])))
	e = al
	goto b
o:
	am = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[13])))
	e = am
	goto b
p:
	an = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
	e = an
	goto b
q:
	ao = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[15])))
	A = ao
	goto r
t:
	base.MemoryCopy(m, B, q, k)
	goto u
w:
	aA = Fn27955(m, o)
	a = m.M
	Fn9572(m, b+8, o, aA, ay)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto G
x:
	aC = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[8])))
	f = aC
	goto c
y:
	aD = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[9])))
	f = aD
	goto c
z:
	aE = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[10])))
	f = aE
	goto c
A:
	aF = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[11])))
	f = aF
	goto c
B:
	aG = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[12])))
	f = aG
	goto c
C:
	aH = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[13])))
	f = aH
	goto c
D:
	aI = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[14])))
	f = aI
	goto c
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[15])))
	C = aJ
	goto F
}
func Fn2769(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, D, b, E, F, j, k, G, g, H, I, l, n, J, h, K int32
	var i, L, o, p, N, O, q, r, s, t, u, v, w, P, Q, x int32
	var R, S, T, U, y, f, V, c, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, z, ag, ah, ai, aj, e, A, ak, al, am, an, B, ao, C int32
	var ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA int64
	_, _ = T, ak
	d = 0
	D = m.G0
	b = D - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	ay = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	Fn2371(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto h
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto i
	}
	l = 1
	n = Fn9542(m, g, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if n != 0 {
		h = n
		goto d
	}
	q = g
	r = l
	s = 4
j:
	t = 9
	u = q
	v = s
	w = r
k:
	Fn9525(m, t, w, 0, v, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 128
	return
a:
	return
e:
	S = *(*int32)(unsafe.Add(a, _consts[20]))
	T = Fn9569(m, l1, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = y - 16
	Fn2371(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = y - 12
	Fn2363(m, b+124, b+120, h+16, K, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[21])) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < Y {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ae = Fn25317(m, b+16, 13, ab, ac, ad, b+44, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if z != 0 {
		goto m
	}
n:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[21])) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < ai {
		goto o
	}
	Fn2764(m, l1, ae, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[21])) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if av <= 0 {
		goto b
	}
	Fn2379(m, f, 8924875)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
f:
	if uint32(x) < 2 {
		goto e
	}
	Fn9533(m, 2, 9105540, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	x = Q
	goto f
h:
	k = 1
	Fn9524(m, k, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = k
	u = d
	v = d
	w = d
	goto k
d:
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if j == 1 {
		goto e
	}
	i = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 4 {
		goto q
	}
	p = 2
	N = Fn9548(m, i, b+116, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto p
	}
	q = i
	r = p
	s = 0
	goto j
i:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	h = I
	goto d
q:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	x = o
	goto f
l:
	Fn2379(m, f, 8926499)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
m:
	Fn9438(m, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn2381(m, b+4, b+44)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto r
	}
	A = 9355702
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	ak = Fn11843(m, b+12, 0, 9232317, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if am&64 != 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	B = an - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto c
	}
	Fn9438(m, e)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 0 {
		goto t
	}
g:
	Fn11796(m, l1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
r:
	A = e + 16
	goto s
t:
	Fn2379(m, f, C)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn3392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, u, h, v, w, x, i, y, z, c, A, B, C int32
	var D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, g, Y, j, Z, aa, k, ab, l, n, ac, ad, o int32
	var ae, af, d, ag, ah, ai, aj, ak, p, al, b, am int32
	var e, f int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch s {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 34:
		goto f
	case 39:
		goto g
	case 62:
		goto h
	}
i:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, aj, l1, 27)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2533
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	al = *(*int32)(unsafe.Add(a, uint32(p)+44))
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = al | 4
	b = l1
b:
	am = m.G0
	m.G0 = am + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if U != 1 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3114(m, V, W, 14)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+44))
	j = Y | 4
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = j
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if Z&16 != 0 {
		goto j
	}
	Fn3365(m, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+44))
	l = k
	n = ab
k:
	if n&1 != 0 {
		goto l
	}
	o = l
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	if d == 0 {
		goto n
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = f
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	b = l2
	goto b
g:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, L, l1, 33)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if O&16 == 0 {
		goto o
	}
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = Fn3352(m, Q, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2539
	b = l1 + 1
	goto b
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, D, l1, 33)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if F&16 == 0 {
		goto r
	}
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	J = Fn3352(m, H, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2538
	b = l1 + 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if t&16 == 0 {
		goto u
	}
v:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+44)))
	if v&1 != 0 {
		goto w
	}
	i = h
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto y
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	b = l1 + 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2542
	b = l1 + 1
	goto b
u:
	Fn3365(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto v
	}
a:
	return 0
w:
	Fn3366(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = x
	goto x
y:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
r:
	Fn3365(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
o:
	Fn3365(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto b
j:
	l = g
	n = j
	goto k
l:
	Fn3366(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = ad
	goto m
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ah == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		b = l2
		goto b
	}
	b = l2
	goto b
}
func Fn4167(m *base.Module) int32 {
	var a, d, b, e, c, f int32
	a = Fn9473(m)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	b = 0
	base.MemoryFill(m, a, b, int32(320))
	Fn11252(m, a+160, b, 3166, b)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	c = 0
	Fn11252(m, a+204, c, 3167, c)
	f = m.ExcPending
	if f == 0 {
		return a
	}
a:
	return 0
}
func Fn4542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, i, l, z, A, n, B, C, D, E, F, p, G, H, I, q int32
	var J, K, L, N, e, O, f, P, r, Q, R, S, T, s, U, V int32
	var c, W, g, X, t, Y, Z, aa, ab, j, ac, u, ad, o, ae, af int32
	var ag, ah, d, ai, h, aj, v, ak, al, am, an, k, ao, w, x int32
	var y int64
	var ap float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		goto f
	}
	x = 0
g:
	return x
f:
	l = 0
	if i == l {
		n = l
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)+120))
	if z == 0 {
		n = l
		goto c
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(i)+144)))
	n = A
c:
	if n <= l1 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = Fn20023(m, D, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	switch E - 1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	case 4:
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Fn19927(m, ad, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if o == 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn20021(m, ah, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 2 <= uint32(d) {
		goto n
	}
	if d == 0 {
		goto o
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[22])))
	k = an
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	ao = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ao&64 != 0 {
		goto p
	}
	w = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = w
b:
	x = 1
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, B, l0, 8975606, 266)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return 0
	}
a:
	return 0
k:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = Fn20020(m, T, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = Fn20021(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if 2 <= uint32(c) {
		goto r
	}
	if c == 0 {
		goto s
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ab = *(*int32)(unsafe.Add(a, uint32(aa<<2)+uint32(_consts[22])))
	j = ab
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	ac = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ac&64 != 0 {
		goto t
	}
	u = 262
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = u
	goto b
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = Fn20022(m, R, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l2))) = ap
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = Fn19906(m, G, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if uint64(y-2147483648) <= 18446744069414584319 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l2))) = uint32(y)
	goto b
l:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p
	return p
v:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = Fn19927(m, I, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if q == 0 {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = Fn20021(m, N, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	f = Fn9485(m, e&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	r = f + 16
	if e != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(e+r))) = uint8(Q)
	goto b
w:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, K, l0, 8975606, 280)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return 0
x:
	base.MemoryCopy(m, r, q, e)
	goto y
r:
	g = Fn9488(m, c, 1, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	t = g + 16
	if c != 0 {
		goto z
	}
A:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(Y)
	j = g
	goto e
z:
	base.MemoryCopy(m, t, s, c)
	goto A
s:
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	j = Z
	goto e
t:
	u = 6
	goto u
m:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4512(m, af, l0, 8975606, 305)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
n:
	h = Fn9488(m, d, 1, 24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	v = h + 16
	if d != 0 {
		goto B
	}
C:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d+v))) = uint8(ak)
	k = h
	goto d
B:
	base.MemoryCopy(m, v, o, d)
	goto C
o:
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	k = al
	goto d
p:
	w = 6
	goto q
}
func Fn4689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var ae, b, c, af, ag, j, k, ah, ai, C, D, l, n, E, aj, F int32
	var ak, G, o, H, p, al, am, an, ao, ap, aq, ar, I, as, J, d int32
	var at, K, au, av, aw, ax, ay, f, q, g, az, L, r, s, t, N int32
	var O, P, u, Q, v, aA, aB, aC, aD, R, w, e, S, T, U, aE int32
	var aF, aG, aH, V, aI, h, W, aJ, X, aK, x, y, z, Y, Z, aa int32
	var A, ab, B, ac, ad, aL, aM, aN, aO, i int32
	ae = m.G0
	b = ae - 96
	m.G0 = b
	c = Fn4853(m, l0, l5, l1, l2, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto m
	}
	if j == 0 {
		goto c
	}
n:
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if an != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	Fn9217(m, l0, l5, l3, 19, 9234565, b+32)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	Fn7980(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
d:
	i = 0
e:
	m.G0 = b + 96
	return i
f:
	aM = Fn4690(m, w, e, R)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		i = aM
		goto e
	}
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn9217(m, l0, l5, l3, 61, 8640429, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto d
o:
	Fn4829(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = 0
	d = Fn4877(m, I+16, as, J, J, b+92)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, _consts[24]))
	if f != q {
		goto q
	}
r:
	Fn7980(m, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn4690(m, 9215187, 1, d+36)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	i = aB
	goto e
c:
	Fn7980(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn9217(m, l0, l5, l3, 61, 9212393, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto d
m:
	if j == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ah == 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ai == 4 {
		goto s
	}
t:
	Fn7980(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l1
	Fn9217(m, l0, l5, l3, 44, 9278518, b+80)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto d
s:
	C = k + 16
	D = 8620901
	if C == D {
		goto u
	}
	l = C
	n = D
	E = 4
v:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[25]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[25]))))
	if F == G {
		goto w
	}
	p = F - G
g:
	if p == 0 {
		goto o
	}
	goto t
u:
	p = 0
	goto g
x:
	p = 0
	goto g
w:
	o = 1
	H = E - o
	if H != 0 {
		l = l + o
		n = n + o
		E = H
		goto v
	}
	goto x
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K != 0 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	Fn9217(m, l0, l5, l3, 16, 8640454, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	Fn9217(m, l0, l5, l3, 16, 8580213, b - -64)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9438(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
h:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aD&8 != 0 {
		goto b
	}
	R = d + 36
	w = f + 17
	e = g - 1
	S = Fn11250(m, R, w, e)
	a = m.M
	if S != 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if V == 0 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+52))
	h = aI + 20
	W = V * 24
A:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h-12))))
	if aJ == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if uint32(aK) < uint32(e) {
		goto i
	}
	x = 0
	if e == x {
		B = x
		goto j
	}
	y = X + 16
	z = w
	Y = e
B:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Z == aa {
		goto C
	}
	B = Z - aa
j:
	if B == 0 {
		goto f
	}
i:
	ac = 24
	ad = W - ac
	if ad != 0 {
		h = h + ac
		W = ad
		goto A
	}
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g != az {
		goto h
	}
	L = 16
	r = 0
	if g == r {
		v = r
		goto k
	}
	s = f + L
	t = q + L
	N = g
D:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O == P {
		goto E
	}
	v = O - P
k:
	if v != 0 {
		goto h
	}
	goto r
E:
	u = 1
	Q = N - u
	if Q != 0 {
		s = s + u
		t = t + u
		N = Q
		goto D
	}
	v = r
	goto k
z:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T)+106)))
	if U&8 == 0 {
		goto b
	}
	if U&16 == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(T)+84))
	aF = Fn9262(m, aE, l3, l5)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn7980(m, c)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	i = aF
	goto e
C:
	A = 1
	ab = Y - A
	if ab != 0 {
		y = y + A
		z = z + A
		Y = ab
		goto B
	}
	B = x
	goto j
}
func Fn4772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, i, z, A, d, j, B, k, C, D, l, E int32
	var f, F, G, g, n, o, H, I, J, K, L, N, O, c, p, P int32
	var Q, R, S, T, U, V, W, X, Y, Z, q, r, h, aa, ab, s int32
	var ac, t, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, u, an int32
	var ao, ap, aq, ar int64
	_, _, _, _, _, _ = C, I, S, X, ad, aj
	v = m.G0
	b = v - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 88
	x = Fn9560(m, w, 9066092, b - -64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	d = i - A
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	E = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f = Fn4879(m, j, l+16, E, 1, b+92, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+106)))
	if K&32 != 0 {
		goto h
	}
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch p {
	case 0:
		goto c
	default:
	case 14:
		goto j
	case 15:
		goto k
	}
d:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	q = base.B2i32(Z == 47)
	r = p - q
	if uint32(r) < 5 {
		goto c
	}
	h = c + 16 + q
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if aa^1634234414|(ab^114) != 0 {
		goto c
	}
	if r == 5 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if s == 92 {
		goto e
	}
	if s != 47 {
		goto c
	}
e:
	ac = *(*int32)(unsafe.Add(a, _consts[26]))
	t = 0
	ad = Fn10001(m, ac, t, 8396752, t)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
f:
	B = *(*int32)(unsafe.Add(a, _consts[26]))
	k = 0
	C = Fn10001(m, B, k, 8490495, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto l
	}
	n = 9355702
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	if g != 0 {
		goto n
	}
	o = 9355702
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	I = Fn10001(m, H, 0, 8558319, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
l:
	n = 9298037
	goto m
n:
	o = g
	goto o
h:
	L = *(*int32)(unsafe.Add(a, uint32(f)+48))
	Fn9438(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
c:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ag
	e = Fn11845(m, 0, 9030753, b+16)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	ai = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aj = Fn9570(m, l1, ai, 1, b+72, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if al&64 != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	u = am - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto b
	}
	Fn9438(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
k:
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ar = *(*int64)(unsafe.Add(a, uint32(c+23)))
	if aq^7809575397144162350|(ar^8392585648458000748) != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	X = Fn10001(m, W, 0, 8556317, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
j:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+16))
	ap = *(*int64)(unsafe.Add(a, uint32(c+22)))
	if ao^8391102699028377646|(ap^8099847274348508275) != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, _consts[26]))
	S = Fn10001(m, R, 0, 8989584, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4795(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, b, Q, R, S, s, T, U, c, d, V, t, W, X, u, Y int32
	var Z, aa, ab, ac, v, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, aq, ar, w, as, e, x, at, au, k, l, av, y, n, z int32
	var h, i, aw, A, ax, ay, B, o, C, p, j, az, q, r, aA, aB int32
	var D, E, aC, F, aD, aE, G, aF, H, aG, I, aH, aI, f, J, aJ int32
	var K, aK, g, L, aL, N, aM, aN, aO, aP, aQ, O, aR, aS, aT, aU int32
	var aV int32
	_, _, _, _, _, _, _ = W, aa, ah, ap, at, aP, aS
	P = m.G0
	b = P - 80
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 72
	R = Fn9560(m, Q, 8719175, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(s)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	c = s - U
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto i
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	if u&32 != 0 {
		goto j
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ac != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(v)+228)))
	if ad&128 != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	ag = *(*int32)(unsafe.Add(a, _consts[28]))
	ah = Fn10001(m, ag, 0, 8904535, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
i:
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	t = 0
	W = Fn10001(m, V, t, 8490946, t)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
j:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = Fn10001(m, Z, 0, 8878488, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
f:
	if u&256 != 0 {
		goto k
	}
	r = d
l:
	aA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aA & -512
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	D = aB & 511
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	aC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aC | D
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(G)+228)))
	H = 2
	aG = aF | H
	*(*uint16)(unsafe.Add(a, uint32(G)+228)) = uint16(aG)
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(I)+106)))
	aI = aH | H
	*(*uint16)(unsafe.Add(a, uint32(I)+106)) = uint16(aI)
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	if f == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if J&64 != 0 {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	K = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto c
	}
	if J&128 != 0 {
		goto m
	}
	Fn9438(m, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, _consts[30]))
	if g == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L&64 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aL - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto d
	}
	if L&128 != 0 {
		goto n
	}
	Fn9438(m, g)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
d:
	*(*int64)(unsafe.Add(a, _consts[30])) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+88))
	aP = Fn4818(m, aO, b+76)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if O == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	aR = *(*int32)(unsafe.Add(a, _consts[28]))
	aS = Fn10001(m, aR, 0, 8580213, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn9438(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
k:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ak = Fn4880(m, b+76)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = ar + 36
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(as)+48))
	x = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if x == 0 {
		goto p
	}
	k = x
q:
	l = *(*int32)(unsafe.Add(a, uint32(w)+16))
	av = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l+(av|k)<<2)))
	if y == -1 {
		goto r
	}
	n = y + l
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if z == e {
		p = n
		goto g
	}
	h = n
	i = z
s:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aw != k {
		goto e
	}
	if i == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if A != ax {
		goto e
	}
	ay = Fn27942(m, i+16, e+16, A)
	a = m.M
	if ay == 0 {
		p = h
		goto g
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B == -1 {
		goto t
	}
	o = B + l
	C = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if C != e {
		h = o
		i = C
		goto s
	}
	p = o
g:
	j = p
h:
	if j != 0 {
		goto u
	}
	q = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	r = q
	goto l
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, _consts[28]))
	ap = Fn10001(m, ao, 0, 8787063, b+32)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
p:
	at = Fn11765(m, e)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	k = au
	goto q
r:
	j = 0
	goto h
t:
	j = 0
	goto h
u:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	q = az
	goto v
m:
	Fn27978(m, f)
	a = m.M
	goto c
n:
	Fn27978(m, g)
	a = m.M
	goto d
}
func Fn5002(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, W, b, X, w, Y, x, y, z, h, Z, aa, A, B, ab, e int32
	var i, ac, ad, C, ae, af, D, E, F, G, H, I, J, ag, K, ah int32
	var d, ai, c, aj, j, k, ak, al, am, an, ao, ap, L, N, O, l int32
	var n, aq, ar, as, at, P, Q, o, f, au, av, aw, ax, R, p, q int32
	var r, S, s, g, ay int32
	var t, T, U, az, u, V int64
	v = 0
	W = m.G0
	b = W - 32
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 2 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x-12)))
	z = *(*int32)(unsafe.Add(a, uint32(x-16)))
	h = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto h
	}
	A = 1
	B = Fn9542(m, h, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if B != 0 {
		e = B
		goto c
	}
	G = 9
	H = h
	I = A
	J = 4
i:
	Fn9525(m, G, I, 0, J, H)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if K == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d <= 0 {
		goto k
	}
	c = Fn9485(m, d&2147483640+24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	j = K - 1
	if 256 <= uint32(j) {
		goto l
	}
	t = base.I64_extend_i32_u(j)
	T = int64(uint64(t)>>1) | t
	U = int64(uint64(T)>>2) | T
	N = 16
	O = 0
	l = O
	n = O
m:
	aq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[aq].(func(*base.Module, int32, int32))(m, b+8, y)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if as != 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if P == 0 {
		s = l
		g = n
		goto e
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	Q = P
	o = l
	f = n
	u = az & ((int64(uint64(U)>>4) | U) * 72340172838076673)
o:
	V = u & 255
	if uint64(t) < uint64(V) {
		goto p
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e+N+base.I32_wrap_i64(V)))))
	*(*uint8)(unsafe.Add(a, uint32(f+(c+N)))) = uint8(ax)
	R = 0
	p = f + 1
	if uint32(d) <= uint32(p) {
		s = R
		g = p
		goto e
	}
	q = R
	r = p
q:
	S = Q - 1
	if S != 0 {
		Q = S
		o = q
		f = r
		u = int64(uint64(u) >> 8)
		goto o
	}
	s = q
	g = r
e:
	if uint32(g) < uint32(d) {
		l = s
		n = g
		goto m
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(c+d)+16)) = uint8(ay)
	goto b
f:
	G = F
	H = D
	I = E
	J = 0
	goto i
g:
	w = 2
	Fn9524(m, w, w)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		D = v
		E = v
		F = 1
		goto f
	}
a:
	return
c:
	i = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 4 {
		goto s
	}
	C = 2
	ae = Fn9548(m, i, b+28, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto d
	}
	D = i
	E = C
	F = 9
	goto f
h:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	e = aa
	goto c
s:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	goto d
j:
	Fn9538(m, 1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
k:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
l:
	k = 0
t:
	ak = *(*int32)(unsafe.Add(a, uint32(z)+8))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, y, 0, j)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	if an != 0 {
		goto u
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(al+(e+16)))))
	*(*uint8)(unsafe.Add(a, uint32(k+c+16))) = uint8(ap)
	L = k + 1
	if d != L {
		k = L
		goto t
	}
	goto r
u:
	Fn9438(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
n:
	Fn9438(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
p:
	if o < 50 {
		goto v
	}
	Fn9438(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 50
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	Fn11869(m, av, 8501776, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
v:
	q = o + 1
	r = f
	goto q
}
func Fn5029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, d, I, J, b, K, L, N, O, P, Q, R, c, S, T, U int32
	var V, W, X, Y, t, e, i, Z, u, aa, v, ab, ac, ad, n, w int32
	var ae, af, ag, ah, x, ai, aj, ak, j, al, y, z, o, f, p, h int32
	var A, q, B, C, k, l, D, E, am, an, ao, r, ap, aq, g, ar int32
	var as, F, at, s, au, G, av int32
	_, _ = L, aj
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if I == 8 {
		goto f
	}
g:
	K = *(*int32)(unsafe.Add(a, _consts[32]))
	L = Fn9980(m, K, 8413189, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = d + 16
	return
i:
	R = m.G0
	c = R - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	T = Fn9560(m, S, 8580241, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != -1 {
		goto j
	}
	t = -1
k:
	m.G0 = c + 32
	if t == -1 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if Z&2 != 0 {
		goto m
	}
	ae = Fn5446(m, b, i, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 <= ae {
		goto d
	}
	Fn9438(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	O = Fn5545(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if 0 <= O {
		goto i
	}
	Fn5012(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
f:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if b != 0 {
		goto n
	}
	goto g
a:
	return
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	X = Fn5471(m, b, 0, d, 9066847, 8580241, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = X
	t = 0
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9438(m, i)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if x == 0 {
		goto o
	}
	if x&2 != 0 {
		goto e
	}
	j = Fn5458(m, b, d+12)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if j != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u != 0 {
		goto r
	}
s:
	Fn11741(m, b+136, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+140))
	n = ad
	w = ac
t:
	if e != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e + n
	goto d
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+144))
	v = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(e) < uint32(aa-v) {
		n = v
		w = u
		goto t
	}
	goto s
u:
	base.MemoryCopy(m, n+w, i, e)
	goto v
o:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = Fn5490(m, l0, l1, b, 0, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
e:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = Fn5549(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(r))) = 3822
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(aq)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ar != 10 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	G = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if G&65280 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = av + 1
	goto b
p:
	y = 9121617
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if z == 0 {
		goto x
	}
	o = j + 1
	f = y
	p = 6
	h = z
y:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h != A {
		k = f
		l = h
		goto c
	}
	if A == 0 {
		k = f
		l = h
		goto c
	}
	if p == 0 {
		k = f
		l = h
		goto c
	}
	q = 1
	B = f + q
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if C != 0 {
		o = o + q
		f = B
		p = p - q
		h = C
		goto y
	}
	k = B
	l = 0
c:
	D = k
	E = l
z:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	Fn9438(m, j)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if E-am == 0 {
		goto e
	}
	goto q
x:
	D = y
	E = 0
	goto z
w:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if F&65280 == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
	goto b
}
func Fn5338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, S, b, o, v, T, p, U, V, w, x, W, y, z, A, B int32
	var C, X, q, r, Y, Z, D, aa, ab, j, k, l, n, ac, E, f int32
	var ad, ae, af, ag, ah, ai, aj, ak, F, al, am, g, G, h, H, I int32
	var an, ao, c, s, J, ap, K, L, t, aq, ar, N, as, O, at, au int32
	var d, av, aw, P, ax, i, Q, ay, az, u int32
	var aA, R int64
	_ = aj
	e = 0
	S = m.G0
	b = S - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-4) <= 4294967292 {
		goto j
	}
	p = l0 + 48
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if U == 6 {
		goto k
	}
	w = 1
	x = Fn9542(m, p, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if x != 0 {
		y = x
		goto g
	}
	j = p
	k = w
	l = 4
	n = 9
c:
	Fn9525(m, n, k, 0, l, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	u = -1
h:
	m.G0 = b + 16
	return u
i:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ae = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b, ad+2, l2, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn5479(m, b, y)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if l5 != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if F != 0 {
		goto n
	}
o:
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = az
	u = 0
	goto h
d:
	if q != 0 {
		goto p
	}
	E = 23159960
q:
	f = E
	goto i
j:
	v = 1
	Fn9524(m, v, 3)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		j = e
		k = e
		l = e
		n = v
		goto c
	}
a:
	return 0
g:
	if o == 1 {
		f = 23159960
		goto i
	}
	z = l0 - -64
	A = 7
	B = 9
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C != A {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	q = X
s:
	if o != 3 {
		goto d
	}
	r = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y == 4 {
		goto t
	}
	D = 3
	aa = Fn9548(m, r, b+12, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto d
	}
	j = r
	k = D
	l = 0
	n = B
	goto c
k:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	y = V
	goto g
r:
	if C == 1 {
		q = 0
		goto s
	}
	j = z
	k = 2
	l = A
	n = B
	goto c
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	goto d
p:
	E = q
	goto q
l:
	aj = 25709960
	aA = *(*int64)(unsafe.Add(a, _consts[33]))
	R = aA*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[33])) = R
	ak = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(R)>>33)), int32(16383))
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(ak)
	goto m
n:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = am
	G = F
	h = 65535
u:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if H != 6 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	s = ao
w:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J - 1
	if 0 < J {
		goto x
	}
	Fn5479(m, b, s)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	d = h
e:
	if c == 0 {
		i = d
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if av&64 != 0 {
		i = d
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	P = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		i = d
		goto b
	}
	Fn9438(m, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	i = d
b:
	Q = G - 1
	if Q != 0 {
		g = g + (al<<1&8 ^ 24)
		G = Q
		h = i
		goto u
	}
	goto o
v:
	if H == 0 {
		i = h
		goto b
	}
	I = Fn11646(m, g)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = I
	s = I
	goto w
x:
	Fn5481(m, b, s, l1, l5)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if l5 == 0 {
		d = h
		goto e
	}
	K = 65535
	L = h & K
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	if L == K {
		d = t
		goto e
	}
	if L == t&65535 {
		d = t
		goto e
	}
	if c == 0 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aq&64 != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	N = ar - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
f:
	O = 0
	Fn8924(m, O, 2, 8454458, O)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	u = -1
	goto h
}
func Fn5383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, aU, b, c, O, aV, P, d, aW, Q, aX, r, R, S, s, t int32
	var T, U, aY, V, W, X, Y, Z, aa, ab, e, f, ac, ad, aZ, ae int32
	var af, a0, ag, ah, a1, ai, aj, a2, ak, al, u, a3, w, am, a4, an int32
	var a5, a6, x, ao, ap, a7, a8, n, aq, k, h, ar, as, a9, at, o int32
	var au, ba, av, aw, y, z, ax, bb, ay, bc, az, A, aA, B, aB, bd int32
	var aC, aD, C, D, aE, be, aF, bf, aG, E, aH, F, bg, aI, bh, aJ int32
	var aK, G, H, aL, bi, aM, bj, aN, I, aO, J, i, j, aP, K, p int32
	var L, bk, bl, q, bm, bn, bo, bp, g, bq, br, aQ, bs, aR, bt, bu int32
	var bv, bw, N, aS, bx, aT, by, bz, bA, v int32
	var bB, bC, bD, bE, bF int64
	l = 0
	aU = m.G0
	b = aU - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 4 <= c {
		goto k
	}
l:
	Fn9517(m)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	v = -1
c:
	m.G0 = b + 16
	return v
m:
	P = -1
	d = Fn9493(m, c, 16)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	aX = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if uint32(aX) < uint32(c) {
		u = -1
		goto d
	}
	r = 0
	if c == r {
		u = r
		goto d
	}
	R = Q + 48
	S = c & 3
	if S == 0 {
		goto n
	}
	s = d
	t = R
	T = S
o:
	bB = *(*int64)(unsafe.Add(a, uint32(t)))
	U = 8
	aY = *(*int32)(unsafe.Add(a, uint32(t+U)))
	*(*int32)(unsafe.Add(a, uint32(s+U))) = aY
	*(*int64)(unsafe.Add(a, uint32(s))) = bB
	V = 16
	W = t + V
	X = s + V
	Y = T - 1
	if Y != 0 {
		s = X
		t = W
		T = Y
		goto o
	}
	Z = X
	aa = W
	ab = c & -4
p:
	if uint32(c) < 4 {
		u = r
		goto d
	}
	e = Z
	f = aa
	ac = ab
q:
	bC = *(*int64)(unsafe.Add(a, uint32(f)))
	ad = 8
	aZ = *(*int32)(unsafe.Add(a, uint32(f+ad)))
	*(*int32)(unsafe.Add(a, uint32(e+ad))) = aZ
	*(*int64)(unsafe.Add(a, uint32(e))) = bC
	ae = 16
	bD = *(*int64)(unsafe.Add(a, uint32(f+ae)))
	af = 24
	a0 = *(*int32)(unsafe.Add(a, uint32(f+af)))
	*(*int32)(unsafe.Add(a, uint32(e+af))) = a0
	*(*int64)(unsafe.Add(a, uint32(e+ae))) = bD
	ag = 32
	bE = *(*int64)(unsafe.Add(a, uint32(f+ag)))
	ah = 40
	a1 = *(*int32)(unsafe.Add(a, uint32(f+ah)))
	*(*int32)(unsafe.Add(a, uint32(e+ah))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+ag))) = bE
	ai = 48
	bF = *(*int64)(unsafe.Add(a, uint32(f+ai)))
	aj = 56
	a2 = *(*int32)(unsafe.Add(a, uint32(f+aj)))
	*(*int32)(unsafe.Add(a, uint32(e+aj))) = a2
	*(*int64)(unsafe.Add(a, uint32(e+ai))) = bF
	ak = -64
	al = ac - 4
	if al != 0 {
		e = e - ak
		f = f - ak
		ac = al
		goto q
	}
	u = r
d:
	if u == -1 {
		goto r
	}
	if O == 2 {
		goto s
	}
	ap = c
t:
	K = ap
	p = l
	L = l
u:
	Fn5440(m, b, K+L&1+base.B2i32(p != 0), 9124714, 6)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bl == 6 {
		goto v
	}
	bo = Fn11646(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	g = bo
f:
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn5480(m, b, g+16, bq, l1, l4)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aQ&64 != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = bs - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto e
	}
	if aQ&128 != 0 {
		goto w
	}
	Fn9438(m, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
e:
	if p != 0 {
		goto x
	}
y:
	if L&1 != 0 {
		goto z
	}
g:
	N = d + 16
	aS = K - 1
A:
	Fn5478(m, b, N, l1)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aT = aS - 1
	if aT != 0 {
		N = N + 16
		aS = aT
		goto A
	}
	Fn9438(m, d)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = bA
	v = 0
	goto c
k:
	O = base.I32_rem_u_s(c, int32(3))
	if O != 0 {
		goto m
	}
	goto l
a:
	return 0
n:
	Z = d
	aa = R
	ab = c
	goto p
r:
	Fn9438(m, d)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	v = P
	goto c
B:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	n = a8
	aq = ao
	k = l
	h = l
C:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	switch ar {
	case 0:
		i = k
		j = h
		goto b
	default:
		at = ar
		o = n
	case 10:
		goto D
	}
E:
	if at&255 != 6 {
		i = k
		j = h
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	ba = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if ba != 2 {
		i = k
		j = h
		goto b
	}
	av = au + 16
	aw = 9012780
	if av == aw {
		goto F
	}
	y = av
	z = aw
	ax = 2
G:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[25]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[25]))))
	if ay == az {
		goto H
	}
	B = ay - az
h:
	if B != 0 {
		goto I
	}
J:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	i = bg + 16
	j = h
b:
	aP = aq - 1
	if aP != 0 {
		n = n + (a7<<1&8 ^ 24)
		aq = aP
		k = i
		h = j
		goto C
	}
	K = w
	p = i
	L = j
	goto u
s:
	w = c - 1
	am = d + w<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+8)))
	if a4 != 7 {
		goto K
	}
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if ao != 0 {
		goto B
	}
	ap = w
	goto t
K:
	an = 0
	Fn8924(m, an, 2, 8781184, an)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	v = P
	goto c
D:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	at = a9
	o = as + 8
	goto E
L:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	bh = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if bh != 2 {
		i = k
		j = h
		goto b
	}
	aJ = aI + 16
	aK = 9093030
	if aJ == aK {
		goto M
	}
	G = aJ
	H = aK
	aL = 2
N:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[25]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[25]))))
	if aM == aN {
		goto O
	}
	J = aM - aN
i:
	i = k
	j = base.B2i32(J == 0) | h
	goto b
F:
	B = 0
	goto h
P:
	B = 0
	goto h
H:
	A = 1
	aA = ax - A
	if aA != 0 {
		y = y + A
		z = z + A
		ax = aA
		goto G
	}
	goto P
I:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	bd = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if bd != 2 {
		i = k
		j = h
		goto b
	}
	aC = aB + 16
	aD = 9012560
	if aC == aD {
		goto Q
	}
	C = aC
	D = aD
	aE = 2
R:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[25]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[25]))))
	if aF == aG {
		goto S
	}
	F = aF - aG
j:
	if F != 0 {
		goto L
	}
	goto J
Q:
	F = 0
	goto j
T:
	F = 0
	goto j
S:
	E = 1
	aH = aE - E
	if aH != 0 {
		C = C + E
		D = D + E
		aE = aH
		goto R
	}
	goto T
M:
	J = 0
	goto i
U:
	J = 0
	goto i
O:
	I = 1
	aO = aL - I
	if aO != 0 {
		G = G + I
		H = H + I
		aL = aO
		goto N
	}
	goto U
v:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if bm&64 != 0 {
		g = q
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bn + 1
	g = q
	goto f
w:
	Fn27978(m, g)
	a = m.M
	goto e
x:
	bu = Fn27955(m, p)
	a = m.M
	Fn5441(m, b, p, bu)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto y
z:
	Fn5441(m, b, 9093030, 2)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn5400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, F, b, G, o, H, I, J, g, p, h, j, q, K, L, N int32
	var k, l, O, r, s, t, u, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, v, ae, c, w, i, x, af, ag, ah, y int32
	var z, e, A, ai, aj, f, ak, B, al, am, C, D, an, ao, E, ap int32
	var aq, n int32
	d = 0
	F = m.G0
	b = F - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+54)) = uint8(d)
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 54
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b + 55
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 48
	o = -1
	H = Fn9560(m, G, 8993184, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		n = o
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = *(*int32)(unsafe.Add(a, uint32(J)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if p == 0 {
		n = o
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 <= h {
		goto d
	}
e:
	q = 0
	Fn8924(m, q, 2, 8767161, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = N
	l = L
c:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	r = 1
	if l&r != 0 {
		goto f
	}
	s = 2
g:
	t = 0
	if t < k {
		goto h
	}
	u = t
i:
	Fn5440(m, b - -64, O|p<<(uint(r)%32)+u+2, 9124699, 4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5480(m, b - -64, Q, R, l1, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+54)))
	if T == 1 {
		goto j
	}
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 < V {
		goto l
	}
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn5441(m, b - -64, ab, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if v != 0 {
		goto n
	}
o:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(l3))) = aq
	n = 0
b:
	m.G0 = b + 80
	return n
a:
	return 0
d:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if h != 0 {
		k = h
		l = j
		goto c
	}
	if j&1 == 0 {
		k = h
		l = j
		goto c
	}
	goto e
f:
	s = 3
	goto g
h:
	u = s
	goto i
j:
	Fn5441(m, b - -64, 9078017, 10)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	Fn5441(m, b - -64, 9073878, 6)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if X == 1 {
		goto p
	}
q:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5476(m, b - -64, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto m
p:
	Fn5441(m, b - -64, 8388719, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
n:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = ae
	w = v
	i = 0
	x = d
r:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if af&4 != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = ah
	z = i
	e = ag
	A = c + 24
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ai != 0 {
		goto u
	}
v:
	E = w - 1
	if E != 0 {
		c = A
		w = E
		i = z
		x = e
		goto r
	}
	goto o
s:
	y = i
	z = i + 1
	e = x
	A = c + 16
	goto t
u:
	aj = m.G0
	f = aj - 144
	m.G0 = f
	if e != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	B = f + 16
	al = Fn9111(m, B, 128, 8889303, f)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	C = B
	D = al
x:
	Fn5441(m, b - -64, C, D)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = f + 144
	Fn5478(m, b - -64, c, l1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto v
w:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = e + 16
	D = ak
	goto x
}
func Fn5616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, y, b, z, A, B, j, k, C, D, l, E, F, n, o, G int32
	var p, H, q, I, r, J, s, d, K, t, L, h, N, u, O, c int32
	var P, Q, R, S, T, U, V, W, v, X, w, Y, Z, f, e, aa int32
	var i, ab, x, ac, ad int32
	var ae, af int64
	_ = U
	g = 0
	y = m.G0
	b = y - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	j = 16
	*(*int32)(unsafe.Add(a, uint32(b+j))) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 112
	if A == 8 {
		goto d
	}
	k = g
e:
	C = Fn9561(m, z, k, 8719156, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if E == 8 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 128
	return
d:
	k = l0 + j
	goto e
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+124))
	G = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = Fn5626(m, n, o+16, G, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	J = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if J&64 != 0 {
		goto k
	}
	s = 262
l:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	d = Fn9460(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ae = *(*int64)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	c = Fn9459(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+21)) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	U = Fn10029(m, p, b+96, l1, T, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if W == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	X = *(*int32)(unsafe.Add(a, uint32(v)))
	w = X - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aa != 10 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if x&65280 != 0 {
		goto p
	}
q:
	Fn11796(m, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
g:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(F-8)))
	if n != 0 {
		goto i
	}
	goto h
j:
	q = 0
	Fn8924(m, q, 1, 9215578, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = 6
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if N&64 != 0 {
		goto r
	}
	u = 262
s:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	goto n
r:
	u = 6
	goto s
o:
	af = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	goto b
p:
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	goto q
}
func Fn6210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, am, an, L, i, N, ao, ap, O, aq, ar, P, as, Q, j, v int32
	var d, at, w, k, au, R, av, x, y, S, T, U, l, V, n, W int32
	var aw, ax, g, h, o, c, X, ay, p, az, aA, aB, aC, aD, q, aE int32
	var b, Y, aF, Z, aa, aG, aH, z, A, aI, ab, B, ac, r, s, aJ int32
	var ad, aK, aL, ae, C, af, D, t, aM, e, aN, aO, aP, f, ag, ah int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, E, a0, ai, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, aj, a9, ak, ba, bb, F, al, bc, G, H, I int32
	var J, K, bd, be int32
	_, _, _ = aG, aR, aV
	u = 0
	am = m.G0
	m.G0 = am - 32
	an = m.G0
	if an < u {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(L-16)))
	if i == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ar != 2 {
		goto o
	}
	j = l0 + 48
	v = L - 12
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if at == 8 {
		goto p
	}
	F = d
q:
	al = 1
	if F == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = 0
	H = al
	I = bc + 16
	J = j
	K = 3
h:
	Fn9525(m, K, H, I, G, J)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
c:
	be = m.G0
	m.G0 = be + 32
	return
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	if N != 0 {
		goto s
	}
t:
	O = 0
	Fn11869(m, O, 8491073, O)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
s:
	ao = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ap = *(*int32)(unsafe.Add(a, _consts[36]))
	if ao == ap {
		goto c
	}
	goto t
a:
	return
o:
	P = 2
	Fn9524(m, P, P)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Q = 0
	G = Q
	H = u
	I = Q
	J = u
	K = 1
	goto h
p:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if k == d {
		g = d
		h = w
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if au&1 != 0 {
		goto v
	}
	U = k
w:
	l = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = base.B2i32(l == d)
	if l == d {
		n = V
		goto d
	}
	if l != 0 {
		U = l
		goto w
	}
	n = V
d:
	W = n
x:
	if W == 0 {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	g = aw
	h = ax
i:
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = l0 - -64
	ay = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ay&-1073741824 == 1073741824 {
		goto z
	}
	b = h
A:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g == Y {
		e = o
		goto e
	}
	if o != 0 {
		goto B
	}
C:
	Z = Y + 88
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa == 0 {
		goto D
	}
	z = aa
E:
	A = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(A+(aI|z)<<2)))
	if ab == -1 {
		goto F
	}
	B = ab + A
	ac = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ac == c {
		D = B
		goto j
	}
	r = B
	s = ac
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aJ != z {
		goto f
	}
	if s == 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad != aK {
		goto f
	}
	aL = Fn27942(m, s+16, c+16, ad)
	a = m.M
	if aL == 0 {
		D = r
		goto j
	}
f:
	ae = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ae == -1 {
		goto H
	}
	C = ae + A
	af = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if af != c {
		r = C
		s = af
		goto G
	}
	D = C
j:
	t = D
k:
	if t == 0 {
		goto I
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	e = aM
e:
	aN = Fn6209(m, e, c, g, b, 8656550)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN == -1 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	f = b + aP
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag & -5
	ah = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if ah != 0 {
		goto J
	}
K:
	aR = 25636348
	aS = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, _consts[37])) = g
	aT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+24))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, c, X, i+8)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = aS
L:
	ai = ag & 4
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if a1 == 0 {
		goto l
	}
	if ai == 0 {
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if a2 != 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= a3 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a4 | 4
g:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if a5&4 != 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= a6 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = Fn11325(m, 25636660, a7)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+44))
	ak = a9 - 1
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = ak
	if base.B2i32(ak == 0) == 0 {
		goto b
	}
	Fn11494(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
b:
	goto c
y:
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	F = bb
	goto q
u:
	g = 0
	h = w
	goto i
v:
	R = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if R == 0 {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)+288))
	x = av
	y = R - 1
N:
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	T = base.B2i32(S == d)
	if S == d {
		n = T
		goto d
	}
	if y != 0 {
		x = x + 4
		y = y - 1
		goto N
	}
	n = T
	goto d
M:
	W = 0
	goto x
z:
	p = h
O:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(p)+15)))
	if az&64 != 0 {
		goto P
	}
	q = p
Q:
	aE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aE&-1073741824 == 1073741824 {
		p = q
		goto O
	}
	b = q
	goto A
P:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = Fn11325(m, 25636660, aA)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = aD
	goto Q
B:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aF&4 != 0 {
		e = o
		goto e
	}
	goto C
D:
	aG = Fn11765(m, c)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = aH
	goto E
F:
	t = 0
	goto k
H:
	t = 0
	goto k
I:
	e = 0
	goto e
R:
	aX = Fn11570(m, e, 1, c)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = 0
	Fn10032(m, aX, b, aZ, E, 1, X, E, E)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto L
J:
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aQ != 0 {
		goto R
	}
	goto K
l:
	if ai == 0 {
		goto b
	}
	goto g
r:
	G = 18
	H = al
	I = 0
	J = j
	K = 9
	goto h
}
func Fn6551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, O, P, Q, R, g, S, T, h, l, w, U, x, n int32
	var V, W, X, y, i, c, Y, d, Z, z, o, p, A, aa, ab, q int32
	var B, C, D, E, f, ac, e, r, F, ad, G, j, H, s, t, k int32
	var ae, af, u, I, ag, ah, ai, J, v, aj, ak, al, am, an, ao, ap int32
	var K int32
	_, _ = W, am
	L = m.G0
	b = L - 32
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	O = Fn9560(m, N, 8702431, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == -1 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g <= 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = g - 1
	if g&l == 0 {
		goto f
	}
	U = base.I32_rem_u_s(h, g)
	x = h ^ -1
	n = l - U
g:
	if uint32(x) <= uint32(n) {
		goto h
	}
	y = n + h
	i = y + 1
	c = Fn9485(m, i&-8+24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto i
	}
j:
	D = 16
	E = c + D
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ac = m.G0
	e = ac - D
	m.G0 = e
	if f == 0 {
		goto k
	}
	r = f - 1
	if f&r == 0 {
		goto l
	}
	ad = base.I32_rem_u_s(d, f)
	G = d ^ -1
	j = r - ad
m:
	if uint32(G) <= uint32(j) {
		goto n
	}
	H = j + d
	if uint32(i) <= uint32(H) {
		goto o
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(s)
	t = s
	k = H + E
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	u = 1
	I = int32(uint32(j^t-u) >> 24)
	ag = ae&af | I&128
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	ai = ah | I
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(ai)
	J = t + u
	if f != J {
		t = J
		k = k - u
		goto p
	}
	v = s
c:
	m.G0 = e + 16
	if v != 0 {
		goto q
	}
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(E+i))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ap&64 != 0 {
		goto r
	}
	K = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
b:
	m.G0 = b + 32
	return
a:
	return
d:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn6476(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn9536(m, S, 2, 9211844, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
f:
	w = h ^ -1
	x = w
	n = l & w
	goto g
h:
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	W = Fn9980(m, V, 8843511, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = 0
	o = z
	p = z
	A = d
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o+Z))))
	*(*uint8)(unsafe.Add(a, uint32(p+(c+16)))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = A - ab
	B = int32(uint32(0-(int32(uint32(q)>>16)|q&65535)) >> 31)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	C = p + 1
	if uint32(C) <= uint32(y) {
		o = B + o
		p = C
		A = q
		goto t
	}
	goto j
n:
	Fn27482(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	v = -1
	goto c
l:
	F = d ^ -1
	G = F
	j = r & F
	goto m
o:
	v = -1
	goto c
q:
	Fn9438(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[38]))
	am = Fn9980(m, al, 8590594, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
r:
	K = 6
	goto s
}
func Fn6861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, g, R, S, T, s, U, k, d, f, h, b, i, V, j, W int32
	var t, u, l, v, w, x, y, c, e, z, A, B, C, n, X, Y int32
	var Z, o, aa, D, E, F, G, p, H, I, J, q, ab, K, r, ac int32
	var L, N, ad, ae, af, O, P int32
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 12
	S = Fn9560(m, R, 8719175, g)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if s < 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = k - 12
	f = k - 8
	h = k - 16
	b = s
h:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == i {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= V {
		P = b
		goto d
	}
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	if b == 0 {
		goto j
	}
	if i < b {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	J = 4
	q = b << (uint(J) % 32)
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	K = i<<(uint(J)%32) - q
	r = ab + q
l:
	Fn11796(m, r)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	L = 16
	N = K - L
	if N != 0 {
		K = N
		r = r + L
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = Fn9486(m, ad, q)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
e:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	if O != b {
		b = O
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = g + 16
	return
a:
	return
g:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	P = -1
	goto d
i:
	if b == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	j = Fn9499(m, b, 16, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	t = b & 7
	if t != 0 {
		goto o
	}
	y = j
p:
	if uint32((b-1)&268435455) < 7 {
		goto c
	}
	c = y
q:
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c+120))) = e
	*(*int32)(unsafe.Add(a, uint32(c+104))) = e
	*(*int32)(unsafe.Add(a, uint32(c+88))) = e
	*(*int32)(unsafe.Add(a, uint32(c+72))) = e
	*(*int32)(unsafe.Add(a, uint32(c+56))) = e
	*(*int32)(unsafe.Add(a, uint32(c+40))) = e
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	z = c + 128
	if z != j+b<<4 {
		c = z
		goto q
	}
	goto c
o:
	u = t
	l = j
r:
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l+8))) = v
	w = l + 16
	x = u - v
	if x != 0 {
		u = x
		l = w
		goto r
	}
	y = w
	goto p
j:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	C = i << 4
s:
	n = C - 16
	Fn11796(m, n+B)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if n != 0 {
		C = n
		goto s
	}
	Fn9438(m, B)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto e
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = Fn9502(m, Z, b, 16, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if o == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if b != D {
		goto t
	}
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	goto e
t:
	E = 4
	F = D << (uint(E) % 32)
	G = b<<(uint(E)%32) - F
	p = o + F + 8
u:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	H = 16
	I = G - H
	if I != 0 {
		G = I
		p = p + H
		goto u
	}
	goto f
	goto f
}
func Fn7213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, G, ag, H, j, I, ah, J, K, L, N, O, P, ai, k, aj int32
	var ak, Q, al, l, R, am, b, q, S, r, an, T, ao, U, n, s int32
	var V, d, o, ap, W, X, Y, aq, e, t, ar, as, at, Z, aa, h int32
	var au, av, u, ab, aw, i, ac, v, ax, ay, az, p, ad, f, aA, w int32
	var aB, aC, aD, aE, aF, aG, c, aH, g, x, aI, y, aJ, ae, aK, z int32
	var A, af, B, C, D, E, aL int32
	var aM int64
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(F-3) <= 4294967293 {
		goto k
	}
	j = l0 + 48
	I = 9
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ah != 7 {
		goto l
	}
	J = 1
	if F == J {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 3 {
		k = J
		goto d
	}
	L = 2
	if K == L {
		goto c
	}
	N = 2
	O = l0 - -64
	P = Fn9545(m, O, N)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if P == 2 {
		B = O
		C = N
		D = I
		E = L
		goto b
	}
	k = base.B2i32(P != 0)
d:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	Q = Fn11256(m, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if k != 0 {
		goto e
	}
	if R&4 == 0 {
		goto e
	}
	Fn11262(m, Q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if r == 0 {
		h = q
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = 4
	ao = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = ao + r<<(uint(T)%32)
	n = an + q<<(uint(T)%32)
	s = q
	V = r
m:
	d = U - 16
	o = 1 - V
n:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	switch ap {
	case 0:
		goto o
	default:
	case 10:
		goto p
	}
	e = d
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if ar != 0 {
		goto q
	}
	Z = t
r:
	aM = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(n))) = Z
	aa = s + 1
	if o != 0 {
		U = d
		n = n + 16
		s = aa
		V = 0 - o
		goto m
	}
	h = aa
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	av = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av + (h - au)
	return
b:
	Fn9525(m, D, C, 0, E, B)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	return
k:
	G = 1
	Fn9524(m, G, 2)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		H = 0
		B = H
		C = H
		D = G
		E = 0
		goto b
	}
a:
	return
l:
	B = j
	C = 1
	D = I
	E = 6
	goto b
c:
	k = 0
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if u != 0 {
		goto s
	}
t:
	return
p:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aq != 1 {
		e = d
		goto g
	}
	e = Y + 8
	goto g
o:
	W = 1
	X = o + W
	if X != W {
		d = d - 16
		o = X
		goto n
	}
	h = s
	goto f
q:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = at
	goto r
s:
	ab = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	i = aw + u*(R<<(uint(ab)%32)&8^24)
	ac = 0
	v = u - ab
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if ax&4 != 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i-4)))
	az = *(*int32)(unsafe.Add(a, uint32(i-8)))
	p = ay
	ad = az
	f = i - 24
w:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if aA != 0 {
		goto x
	}
y:
	af = v - 1
	if af != -1 {
		i = f
		ac = p
		v = af
		goto u
	}
	goto t
v:
	p = ac
	ad = v
	f = i - 16
	goto w
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 0 {
		goto z
	}
	if k != 0 {
		goto A
	}
	aF = Fn11301(m, w, f)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	c = aF
h:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if aH == 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if aI != 10 {
		goto B
	}
	if x != 1 {
		goto C
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if ae&65280 == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	z = aK
	A = y
j:
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
i:
	goto y
z:
	aB = Fn11284(m, w, p, f)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = aB
	goto h
A:
	aD = Fn11299(m, w, ad, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	c = aD
	goto h
B:
	z = x
	A = g
	goto j
C:
	z = x
	A = g
	goto j
}
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, ap, b, r, aq, ar, as, at, D, E, s, t, F, au, u, g int32
	var av, G, H, aw, I, J, ax, ay, az, K, c, aA, L, aB, aC, aD int32
	var v, N, aE, O, P, d, j, aF, aG, aH, e, h, Q, R, aI, S int32
	var aJ, T, f, U, w, V, aK, W, x, X, aL, Y, y, Z, k, l int32
	var aM, aa, aN, aO, ab, z, ac, A, n, aP, aQ, ad, aR, aS, ae, aT int32
	var aU, aV, aW, B, af, aX, i, ag, aY, aZ, a0, ah, a1, ai, a2, aj int32
	var ak, o, a3, a4, al, C, p, a5, a6, am, a7, a8, an, a9, ba, bb int32
	var bc, ao int32
	_, _ = aV, bb
	q = 0
	ap = m.G0
	b = ap - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	if l2 == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 40
	as = Fn9560(m, r, 9225998, b+32)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if as == -1 {
		goto d
	}
	D = 0
	if l2 != 0 {
		goto l
	}
	E = 5646
m:
	s = base.B2i32(l2 != D)
	t = E
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if F != 0 {
		goto o
	}
p:
	aB = Fn11253(m)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = aB
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	N = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if N == 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)+16))
	O = q
	P = N
	d = aE
	j = q
q:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aF&4 != 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	e = aG
	h = aH
	Q = j
	R = d + 24
s:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch aI {
	case 0:
		goto c
	default:
		f = d
	case 10:
		goto t
	}
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e != 0 {
		goto v
	}
	if 2 <= uint32(U) {
		goto w
	}
x:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if a8 != 0 {
		goto y
	}
z:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = Fn11299(m, ba, h, f)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto b
	}
c:
	ao = P - 1
	if ao != 0 {
		O = e
		P = ao
		d = R
		j = Q
		goto q
	}
d:
	m.G0 = b + 48
	return
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25552272
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25552224
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	aq = Fn9560(m, r, 8772081, b+16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == -1 {
		goto d
	}
	s = q
	t = 5645
	goto n
b:
	return
l:
	E = D
	goto m
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = 0
	g = au
A:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if av != 7 {
		goto B
	}
	L = u + 1
	if F != L {
		u = L
		g = g + 16
		goto A
	}
	goto p
B:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if G == 10 {
		goto C
	}
	I = g
	J = G
D:
	switch J&255 - 2 {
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
		K = 8710061
	}
T:
	c = K
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9532(m, u+1, 8677769, b)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	goto d
R:
	K = 8704188
	goto T
F:
	c = 8779819
	goto a
E:
	c = 8799752
	goto a
M:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	c = 8493834
	goto a
Q:
	c = 8894789
	goto a
P:
	c = 8890053
	goto a
J:
	c = 8414624
	goto a
O:
	c = 8837936
	goto a
N:
	c = 8838188
	goto a
L:
	c = 8868385
	goto a
I:
	c = 8757634
	goto a
H:
	c = 8493975
	goto a
G:
	c = 8459706
	goto a
K:
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	c = az + 16
	goto a
C:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	J = aw
	goto D
r:
	e = O
	h = j
	Q = j + 1
	R = d + 16
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if aJ == 1 {
		goto U
	}
	T = d
V:
	f = T
	goto u
U:
	T = S + 8
	goto V
v:
	if 2 <= uint32(U) {
		goto W
	}
X:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if aS != 0 {
		goto Y
	}
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = Fn11284(m, aU, e, f)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	goto c
W:
	w = 16
	V = 1
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W = *(*int32)(unsafe.Add(a, uint32(aK+w)))
	x = *(*int32)(unsafe.Add(a, uint32(W)+16))
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(x+(X|aL)<<2)))
	if Y == -1 {
		goto ab
	}
	y = Y + x
	Z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if Z == e {
		A = y
		goto g
	}
	k = y
	l = Z
ac:
	aM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if aM != X {
		goto e
	}
	if l == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aa != aN {
		goto e
	}
	aO = Fn27942(m, l+16, e+16, aa)
	a = m.M
	if aO == 0 {
		A = k
		goto g
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ab == -1 {
		goto ad
	}
	z = ab + x
	ac = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if ac != e {
		k = z
		l = ac
		goto ac
	}
	A = z
g:
	n = A
h:
	if n != 0 {
		goto ae
	}
af:
	ad = V + 1
	aR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(ad) < uint32(aR) {
		w = w + 16
		V = ad
		goto aa
	}
	goto X
ab:
	n = 0
	goto h
ad:
	n = 0
	goto h
ae:
	if s != 0 {
		goto c
	}
	aP = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, n)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
	if aP == 0 {
		goto c
	}
	goto af
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT + 1
	goto Z
w:
	B = 16
	af = 1
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	i = *(*int32)(unsafe.Add(a, uint32(aX+B)))
	ag = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aY&4 != 0 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+(a2|h)<<2)))
	if aj == -1 {
		C = ag
		goto f
	}
	ak = aj
ai:
	o = ak + ai
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if a3 != h {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if a4 != 0 {
		goto i
	}
	p = o
j:
	if p != 0 {
		goto aj
	}
ak:
	am = af + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(am) < uint32(a7) {
		B = B + 16
		af = am
		goto ag
	}
	goto x
f:
	p = C
	goto j
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(h) < uint32(aZ) {
		goto al
	}
am:
	p = 0
	goto j
al:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ah = a0 + h<<4
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if a1 != 0 {
		C = ah
		goto f
	}
	goto am
an:
	C = ag
	goto f
i:
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if al != -1 {
		ak = al
		goto ai
	}
	goto an
aj:
	if s != 0 {
		goto c
	}
	a5 = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, p)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	if a5 == 0 {
		goto c
	}
	goto ak
y:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a9 + 1
	goto z
}
func Fn7862(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, X, aH, z, aI, aJ, Y, Z, aK, u, A, aL, aM, aa, ab, aN int32
	var l, ac, ad, ae, af, ag, aO, v, ah, n, o, c, b, aP, aQ, B int32
	var ai, aj, ak, aR, al, aS, C, p, aT, D, E, F, am, an, ao, G int32
	var ap, H, aq, I, aU, d, ar, e, J, f, as, at, au, h, K, w int32
	var aV, i, av, aW, aX, aw, aY, ax, L, N, O, P, ay, aZ, Q, az int32
	var R, g, q, a0, a1, aA, aB, a2, a3, aC, j, S, x, k, r, a4 int32
	var aD, a5, a6, s, t, a7, aE, a8, aF, aG, T, U, V, W, a9 int32
	y = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X&-2 != 2 {
		goto i
	}
	z = l0 + 48
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aI == 6 {
		goto j
	}
	Y = 1
	Z = Fn9542(m, z, Y)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if Z == 0 {
		aF = z
		aG = Y
		goto g
	}
	u = Z
k:
	A = l0 - -64
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if aL == 6 {
		goto l
	}
	aa = 2
	ab = Fn9542(m, A, aa)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	if ab == 0 {
		aF = A
		aG = aa
		goto g
	}
	l = ab
m:
	if X == 2 {
		v = 0
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ac == 3 {
		v = 1
		goto d
	}
	ad = 2
	if ac != ad {
		goto n
	}
	v = 0
d:
	ah = 16
	n = l + ah
	o = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c = u + ah
	b = *(*int32)(unsafe.Add(a, uint32(l)+12))
	switch b {
	case 0:
		x = c
		goto e
	case 1:
		goto o
	default:
	}
	if uint32(o) < uint32(b) {
		goto c
	}
	B = c + o
	if base.B2i32(1023 < uint32(o))&base.B2i32(9 <= uint32(b)) == 0 {
		goto p
	}
	I = 0
	aU = m.G0
	d = aU - 1024
	m.G0 = d
	ar = b - 1
	if uint32(B-c) <= uint32(ar) {
		goto q
	}
	e = b + 1
	J = -1024
r:
	f = d + J
	*(*int32)(unsafe.Add(a, uint32(f+1052))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1048))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1044))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1040))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1036))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1032))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1028))) = e
	*(*int32)(unsafe.Add(a, uint32(f+1024))) = e
	as = J + 32
	if as != 0 {
		J = as
		goto r
	}
	at = 3
	au = b & at
	if uint32(at) <= uint32(ar) {
		goto s
	}
	N = I
t:
	O = b - N
	P = n + N
	ay = au
u:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*int32)(unsafe.Add(a, uint32(d+aZ<<2))) = O
	Q = 1
	az = ay - Q
	if az != 0 {
		O = O - Q
		P = P + Q
		ay = az
		goto u
	}
v:
	R = B - b
	if uint32(R) < uint32(c) {
		goto w
	}
	g = c
x:
	q = 0
y:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+q))))
	if a0 != a1 {
		goto z
	}
	aA = q + 1
	if b != aA {
		q = aA
		goto y
	}
	j = g
b:
	m.G0 = d + 1024
	S = j
A:
	if S != 0 {
		x = S
		goto e
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	Fn9525(m, W, U, 0, V, T)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	return
i:
	Fn9524(m, 2, 3)
	a = m.M
	aH = m.ExcPending
	if aH == 0 {
		T = y
		U = y
		V = y
		W = 1
		goto f
	}
a:
	return
g:
	T = aF
	U = aG
	V = 4
	W = 9
	goto f
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	u = aJ
	goto k
l:
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	l = aM
	goto m
B:
	v = base.B2i32(ag != 0)
	goto d
n:
	ae = 3
	af = l0 + 80
	ag = Fn9545(m, af, ae)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ag != 2 {
		goto B
	}
	T = af
	U = ae
	V = ad
	W = 9
	goto f
e:
	k = x - c
	if v != 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	s = a6 - k
	t = Fn9485(m, s&-8+24)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 94489280513
	aE = t + 16
	if s != 0 {
		goto D
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aE+s))) = uint8(a8)
	return
o:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	aQ = Fn27941(m, c, aP, o)
	a = m.M
	S = aQ
	goto A
p:
	if o-b < 0 {
		goto c
	}
	ai = b - 2
	aj = B - b
	ak = 1
	aR = int32(*(*int8)(unsafe.Add(a, uint32(l)+16)))
	al = b - ak
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(n+al))))
	C = c
F:
	p = Fn27941(m, C, aR, aj+ak-C)
	a = m.M
	if p == 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(p+al))))
	if aT == aS {
		goto G
	}
H:
	aq = p + 1
	if uint32(aq) <= uint32(aj) {
		C = aq
		goto F
	}
	goto c
G:
	D = 0
	if ai == D {
		H = D
		goto h
	}
	E = l + 17
	F = p + 1
	am = ai
I:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if an == ao {
		goto J
	}
	H = an - ao
h:
	if H == 0 {
		x = p
		goto e
	}
	goto H
J:
	G = 1
	ap = am - G
	if ap != 0 {
		E = E + G
		F = F + G
		am = ap
		goto I
	}
	H = D
	goto h
q:
	j = I
	goto b
s:
	h = b
	K = I
K:
	w = n + K
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	i = 2
	*(*int32)(unsafe.Add(a, uint32(d+aV<<(uint(i)%32)))) = h
	av = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(w+av))))
	*(*int32)(unsafe.Add(a, uint32(d+aW<<(uint(i)%32)))) = h - av
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w+i))))
	*(*int32)(unsafe.Add(a, uint32(d+aX<<(uint(i)%32)))) = h - i
	aw = 3
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w+aw))))
	*(*int32)(unsafe.Add(a, uint32(d+aY<<(uint(i)%32)))) = h - aw
	ax = 4
	L = K + ax
	if b&-4 != L {
		h = h - ax
		K = L
		goto K
	}
	if au == 0 {
		goto v
	}
	N = L
	goto t
w:
	j = 0
	goto b
L:
	j = aB
	goto b
z:
	if b == q {
		goto M
	}
	aB = 0
	if g == R {
		j = aB
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+b))))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+a2<<2)))
	aC = g + a3
	if uint32(aC) <= uint32(R) {
		g = aC
		goto x
	}
	goto L
M:
	j = g
	goto b
C:
	r = Fn9485(m, k&-8+24)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	aD = r + 16
	if k != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(k+aD))) = uint8(a5)
	return
N:
	base.MemoryCopy(m, aD, c, k)
	goto O
D:
	base.MemoryCopy(m, aE, x, s)
	goto E
}
func Fn7881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, j, K, o, L, N, O, r, P, s, t, Q, R, k, d int32
	var S, T, U, V, W, u, v, w, X, Y, Z, aa, e, p, f, q int32
	var x, y, z, ab, g, h, A, B, C, D, E, c, ac, ad, F, i int32
	var ae, G, af, ag, ah, ai, l, aj, H, n, I, ak int32
	J = m.G0
	b = J - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if K == 6 {
		k = l1
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	if o&65280 != 0 {
		goto j
	}
	r = o
k:
	if r&255 == 6 {
		goto l
	}
	s = b + 16
	t = Fn9554(m, s, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if t != 0 {
		k = s
		d = t
		goto b
	}
	Fn9530(m, 1, 4, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	I = b + 16
m:
	Fn11796(m, I)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
n:
	m.G0 = b + 32
	return
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if S == 4 {
		goto o
	}
	U = Fn9549(m, l2, b+12, 2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto d
	}
	Fn9530(m, 2, 0, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	if k != b+16 {
		goto n
	}
	I = k
	goto m
j:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	r = O
	goto k
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = b + 16
	d = P
	goto b
a:
	return
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if u != 4 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	e = w
	p = 0
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(f) <= uint32(z) {
		g = f
		h = z
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	n = 6
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	goto e
o:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	goto d
r:
	X = Fn9549(m, l3, b+8, 3)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = aa
	p = 0
	goto f
p:
	if u != 1 {
		goto r
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	e = v
	p = 1
	goto f
s:
	Fn9530(m, 3, 1, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
g:
	if p == 0 {
		goto t
	}
	c = h - g
h:
	if c == h {
		goto u
	}
	F = g + d + 16
	if 2 <= uint32(c) {
		goto v
	}
	if c == 0 {
		goto w
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[22])))
	l = ai
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aj&64 != 0 {
		goto x
	}
	H = 262
y:
	n = H
	goto c
q:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = 0
	if uint32(x-f) <= uint32(q) {
		goto z
	}
	y = x
A:
	g = y
	h = q
	goto g
z:
	y = q + f
	goto A
t:
	if e < 0 {
		goto B
	}
	D = h - g
	if uint32(e) < uint32(D) {
		goto C
	}
	E = D
D:
	c = E
	goto h
B:
	A = h - g
	B = 0
	if uint32(B-e) <= uint32(A) {
		goto E
	}
	C = B
F:
	c = C
	goto h
E:
	C = A + e
	goto F
C:
	E = e
	goto D
u:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		n = 6
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
	n = 262
	goto c
v:
	i = Fn9488(m, c, 1, 24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	G = i + 16
	if c != 0 {
		goto G
	}
H:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(G+c))) = uint8(af)
	l = i
	goto i
G:
	base.MemoryCopy(m, G, F, c)
	goto H
w:
	ag = *(*int32)(unsafe.Add(a, _consts[23]))
	l = ag
	goto i
x:
	H = 6
	goto y
}
func Fn7935(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, W, b, X, w, Y, p, Z, aa, x, y, ab, q, r, ac, ad int32
	var z, A, ae, B, C, D, E, F, G, af, s, g, ag, H, k, e int32
	var f, ah, l, I, ai, J, K, L, t, N, aj, u, O, P, Q, c int32
	var ak, d, al, am, an, ao, ap, aq, ar, R, n, S, as, at, T, U int32
	var h, v, i, j, au, V, av int32
	o = 0
	W = m.G0
	b = W - 256
	m.G0 = b
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if X != 2 {
		goto e
	}
	p = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z == 6 {
		goto f
	}
	x = 1
	y = Fn9542(m, p, x)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if y == 0 {
		B = p
		C = x
		goto g
	}
	q = y
h:
	r = l0 - -64
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ac == 6 {
		goto i
	}
	z = 2
	A = Fn9542(m, r, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if A != 0 {
		s = A
		goto d
	}
	B = r
	C = z
g:
	D = B
	E = 4
	F = C
	G = 9
j:
	Fn9525(m, G, F, 0, E, D)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	m.G0 = b + 256
	return
d:
	g = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if g == 0 {
		goto k
	}
	H = 16
	k = s + H
	e = q + H
	f = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g == 1 {
		goto l
	}
	base.MemoryFill(m, b, int32(0), int32(256))
	L = g & 7
	if L != 0 {
		goto m
	}
	Q = k
n:
	if 8 <= uint32(g) {
		goto o
	}
p:
	if f == 0 {
		goto q
	}
	n = e
	S = f
r:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+as))))
	if at != 0 {
		h = n
		goto b
	}
	T = 1
	U = S - T
	if U != 0 {
		n = n + T
		S = U
		goto r
	}
s:
	h = e + f
b:
	v = h - e
	if uint32(v) < uint32(f) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
e:
	w = 2
	Fn9524(m, w, w)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		D = o
		E = o
		F = o
		G = 1
		goto j
	}
a:
	return
f:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	q = aa
	goto h
i:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ad
	goto d
k:
	Fn9533(m, 2, 8755015, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto c
l:
	if f == 0 {
		goto u
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = e
	I = f
v:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ai == ah {
		h = l
		goto b
	}
	J = 1
	K = I - J
	if K != 0 {
		l = l + J
		I = K
		goto v
	}
	goto s
u:
	h = e
	goto b
m:
	t = k
	N = L
w:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b+aj))) = uint8(u)
	O = t + u
	P = N - u
	if P != 0 {
		t = O
		N = P
		goto w
	}
	Q = O
	goto n
o:
	c = Q
x:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(b+ak))) = uint8(d)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c+d))))
	*(*uint8)(unsafe.Add(a, uint32(b+al))) = uint8(d)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	*(*uint8)(unsafe.Add(a, uint32(b+am))) = uint8(d)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint8)(unsafe.Add(a, uint32(b+an))) = uint8(d)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	*(*uint8)(unsafe.Add(a, uint32(b+ao))) = uint8(d)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint8)(unsafe.Add(a, uint32(b+ap))) = uint8(d)
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	*(*uint8)(unsafe.Add(a, uint32(b+aq))) = uint8(d)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint8)(unsafe.Add(a, uint32(b+ar))) = uint8(d)
	R = c + 8
	if R != g+k {
		c = R
		goto x
	}
	goto p
q:
	h = e
	goto b
t:
	i = f - v
	j = Fn9485(m, i&-8+24)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 94489280513
	V = j + 16
	if i != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(i+V))) = uint8(av)
	goto c
y:
	base.MemoryCopy(m, V, v+e, i)
	goto z
}
func Fn8011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, D, Y, E, Z, p, aa, ab, F, G, ac, H, I, J, K, ad int32
	var q, L, h, N, d, ae, r, s, i, j, t, u, af, v, k, w int32
	var O, b, g, P, ag, x, Q, y, ah, l, ai, R, aj, ak, al, am int32
	var an, ao, S, T, z, n, A, B, c, f, e, ap, aq, U, ar, as int32
	var V, at, au, av, aw, ax, ay, az, o, W, aA, aB, X int32
	C = 0
	D = 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Y != D {
		goto f
	}
	p = l0 + 48
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if aa == 6 {
		goto g
	}
	F = 1
	G = Fn9542(m, p, F)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if G != 0 {
		q = G
		goto d
	}
	H = p
	I = 9
	J = F
	K = 4
h:
	Fn9525(m, I, J, 0, K, H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
d:
	L = q + 16
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if h != 0 {
		goto i
	}
j:
	o = 0
k:
	if o == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if aB&64 != 0 {
		goto m
	}
	X = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
	return
f:
	E = 1
	Fn9524(m, E, E)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		H = C
		I = D
		J = C
		K = 0
		goto h
	}
a:
	return
g:
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	q = ab
	goto d
i:
	N = base.I32_trunc_sat_f64_u(base.F64_ceil(base.F64_mul(base.F64_convert_i32_u(h), float64(0.75))))
	d = Fn9485(m, N&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = L + h
	s = d + 16
	i = L
	j = s
	t = 0
o:
	u = i + 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = af & 63
	if v == 32 {
		goto p
	}
	k = v ^ 32
	if uint32(h) < uint32(k) {
		goto b
	}
	if v == 13 {
		goto q
	}
	w = base.I32_trunc_sat_f64_s(base.F64_floor(base.F64_mul(base.F64_convert_i32_u(k), float64(1.33))))
r:
	O = u + w
	if uint32(r) < uint32(O) {
		goto b
	}
	if 0 < w {
		goto s
	}
	z = u
	n = j
t:
	A = t + k
	if uint32(k) < 45 {
		goto u
	}
	B = z + 1
	if uint32(B) < uint32(r) {
		i = B
		j = n
		t = A
		goto o
	}
	c = B
	f = n
	e = A
e:
	if uint32(e) <= uint32(f-s) {
		goto c
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	U = 2
	ar = int32(uint32(ap)>>4)&3 | aq<<(uint(U)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ar)
	if uint32(e) < uint32(U) {
		goto c
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	V = 2
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	au = int32(uint32(as)>>(uint(V)%32))&15 | at<<4 ^ 8
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(au)
	if e == V {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ax = av&63 | aw<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(ax)
c:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(e+s))) = uint8(ay)
	o = d
	goto k
b:
	Fn9438(m, d)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	goto j
p:
	c = u
	f = j
	e = t
	goto e
q:
	w = 60
	goto r
s:
	b = i + 2
	g = j
v:
	P = b + 3
	if uint32(r) < uint32(P) {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = 4
	Q = 3
	y = 1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b-y))))
	l = 2
	ai = int32(uint32(ag)>>(uint(x)%32))&Q | ah<<(uint(l)%32) ^ 130
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ai)
	R = b + y
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	al = int32(uint32(aj)>>(uint(l)%32))&15 | ak<<(uint(x)%32) ^ 8
	*(*uint8)(unsafe.Add(a, uint32(g+y))) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+l))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ao = am&63 | an<<6 ^ 32
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(ao)
	S = b + x
	T = g + Q
	if uint32(P) < uint32(O) {
		b = S
		g = T
		goto v
	}
	z = S - 1
	n = T
	goto t
u:
	c = z
	f = n
	e = A
	goto e
l:
	W = 0
	Fn8924(m, W, 2, 8756503, W)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	X = 6
	goto n
}
func Fn8389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, R, e, l, w, S, x, g, T, o, y, z, A, U, B, p int32
	var V, C, W, d, n, q, X, Y, D, Z, aa, r, E, F, G, ab int32
	var H, s, ac, I, ad, J, K, h, i, j, k, ae, c, f, af, ag int32
	var ah, L, ai, N, aj, ak, al, am, t, an, ao, ap, aq, ar, as, at int32
	var O, au, av, u, aw, P, ax, Q, ay, az, v, aA, aB, aC, aD, aE int32
	_, _, _, _, _ = al, an, ap, ar, at
	b = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l-5) <= 4294967291 {
		goto g
	}
	x = l0 + 48
	g = 9
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T != g {
		goto h
	}
	if l == 1 {
		c = b
		f = b
		goto b
	}
	o = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y != 6 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B == 0 {
		d = b
		goto e
	}
	p = B
j:
	V = *(*int32)(unsafe.Add(a, uint32(p)+12))
	C = p + 16
	W = Fn27955(m, C)
	a = m.M
	if V == W {
		d = C
		goto e
	}
	K = 2
k:
	h = 17
	i = o
	j = K
	k = g
d:
	Fn9525(m, k, j, 0, h, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
c:
	m.G0 = e + 16
	return
b:
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	ah = *(*int32)(unsafe.Add(a, _consts[40]))
	L = Fn11501(m, af, 8701267, ag, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if L == 0 {
		goto c
	}
	if c != 0 {
		goto l
	}
m:
	al = 25695164
	am = *(*int32)(unsafe.Add(a, _consts[41]))
	t = 0
	*(*int32)(unsafe.Add(a, _consts[41])) = t
	an = 25695152
	ao = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = t
	ap = 25695168
	aq = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, _consts[43])) = t
	ar = 25695172
	as = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	at = 25695160
	O = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = 1
	au = *(*int32)(unsafe.Add(a, uint32(L)+88))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = Fn12773(m, 6574, 6575, au, f, c, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = am
	*(*int32)(unsafe.Add(a, _consts[42])) = ao
	*(*int32)(unsafe.Add(a, _consts[43])) = aq
	*(*int32)(unsafe.Add(a, _consts[44])) = as
	*(*int32)(unsafe.Add(a, _consts[45])) = O
	if O == 0 {
		goto n
	}
o:
	if u == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	aA = Fn9570(m, l1, az, v, v, v)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA == 0 {
		goto q
	}
	Fn12751(m, u)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto c
g:
	w = 1
	Fn9524(m, w, 4)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		h = b
		i = b
		j = b
		k = w
		goto d
	}
a:
	return
h:
	h = 14
	i = x
	j = 1
	k = g
	goto d
e:
	n = 0
	if uint32(l) < 3 {
		c = d
		f = n
		goto b
	}
	q = l0 + 80
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if X == 4 {
		goto r
	}
	D = 3
	Z = Fn9548(m, q, e+12, D)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto f
	}
	h = 0
	i = q
	j = D
	k = g
	goto d
i:
	if y == 1 {
		d = b
		goto e
	}
	z = 2
	A = Fn9542(m, o, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if A != 0 {
		p = A
		goto j
	}
	K = z
	goto k
f:
	if l != 4 {
		c = d
		f = n
		goto b
	}
	r = l0 + 96
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if E != 6 {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == 0 {
		c = d
		f = n
		goto b
	}
	s = H
t:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+12))
	I = s + 16
	ad = Fn27955(m, I)
	a = m.M
	if ac == ad {
		c = d
		f = I
		goto b
	}
	J = 4
u:
	h = 17
	i = r
	j = J
	k = g
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	goto f
s:
	if E == 1 {
		c = d
		f = n
		goto b
	}
	F = 4
	G = Fn9542(m, r, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if G != 0 {
		s = G
		goto t
	}
	J = F
	goto u
v:
	Fn9533(m, 2, 8762204, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
l:
	N = Fn12180(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if N == 0 {
		goto v
	}
	Fn12184(m, N)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[46])) = 1
	goto o
p:
	P = 0
	Fn11869(m, P, 8615546, P)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto c
q:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(aC-16))) = u
	goto c
}
func Fn8455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, F, G, p, H, I, J, q, l, r, K, d, L int32
	var s, t, N, O, n, f, P, Q, u, c, e, R, S, T, j, U int32
	var V, g, W, v, w, x, y, X, Y, o, z, Z, k, aa, A, h int32
	var i, ab, B, ac, ad int32
	C = m.G0
	b = C - 32
	m.G0 = b
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if F == 8 {
		goto i
	}
	p = 0
j:
	H = Fn9561(m, E, p, 8989365, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == -1 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	q = *(*int32)(unsafe.Add(a, uint32(J)))
	l = *(*int32)(unsafe.Add(a, uint32(q-8)))
	if l == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if l2 == 0 {
		goto c
	}
	if d != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
a:
	m.G0 = b + 32
	return
i:
	p = l0 + 16
	goto j
b:
	return
k:
	r = 0
	Fn11869(m, r, 8490453, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto a
c:
	if l == 0 {
		n = -1
		goto d
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t == s {
		n = s
		goto d
	}
	N = Fn12597(m, t)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	n = N
d:
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
		*(*int32)(unsafe.Add(a, uint32(l1))) = n
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if P == 1 {
		goto l
	}
	if f == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if h == 0 {
		goto e
	}
	i = Fn9499(m, h, 1, 24)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	B = i + 16
	if h != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(h+B))) = uint8(ac)
	goto a
l:
	if f != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, _consts[23]))
	k = Z
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if aa&64 != 0 {
		goto p
	}
	A = 262
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto a
o:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f+Q)+16)) = uint8(u)
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c != 0 {
		goto r
	}
	z = u
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	k = z
	goto f
r:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(R) <= uint32(e) {
		goto t
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if T != 1 {
		goto g
	}
	j = Fn9490(m, c, 1, e, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	V = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = V & -513
	o = j
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	z = o
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	k = c
	goto f
g:
	g = Fn9485(m, e&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(e) < uint32(v) {
		goto u
	}
	w = v
v:
	x = w + 1
	if x != 0 {
		goto w
	}
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 != 0 {
		o = g
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y - 1
	o = g
	goto h
u:
	w = e
	goto v
w:
	y = 16
	base.MemoryCopy(m, g+y, c+y, x)
	goto x
p:
	A = 6
	goto q
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	ad = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	goto a
m:
	base.MemoryCopy(m, B, f+16, h)
	goto n
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, C, D, E, F, c, G, d, H, I, J, K, L, e, N int32
	var f, O, g, P, Q, R, S, T, h, U, i, V, j, W, X, Y int32
	var Z, aa, k, ab, l, ac, n, ad, ae, af, ag, ah, o, ai, p, aj int32
	var q, ak, al, am, an, ao, r, ap, s, aq, t, ar, as, at, au, av int32
	var u, aw, ax, v, w, x, y, ay, az, z, b, aA int32
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto d
	}
	switch l1 - 203 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	switch l1 {
	case 0:
		goto l
	default:
		z = 1
	case 11:
		goto m
	case 21:
		goto n
	}
o:
	b = z
b:
	aA = m.G0
	m.G0 = aA + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = 0
	goto o
m:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	goto c
n:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 2
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w == v {
		goto p
	}
	x = 0
q:
	if w == 1 {
		goto r
	}
	y = x
s:
	*(*int32)(unsafe.Add(a, uint32(ax)+48)) = y
	b = 0
	goto b
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(aq)+44))
	if t != 0 {
		goto t
	}
u:
	if l2 != 0 {
		goto v
	}
	u = 0
w:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(aw)+44)) = u
	b = 0
	goto b
j:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(aj)+40))
	if q != 0 {
		goto x
	}
y:
	if l2 != 0 {
		goto z
	}
	r = 0
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ap)+40)) = r
	b = 0
	goto b
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(ac)+36))
	if n != 0 {
		goto B
	}
C:
	if l2 != 0 {
		goto D
	}
	o = 0
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+36)) = o
	b = 0
	goto b
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if j != 0 {
		goto F
	}
G:
	if l2 != 0 {
		goto H
	}
	k = 0
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ab)+32)) = k
	b = 0
	goto b
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(O)+28))
	if g != 0 {
		goto J
	}
K:
	if l2 != 0 {
		goto L
	}
	h = 0
M:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = h
	b = 0
	goto b
f:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if d != 0 {
		goto N
	}
O:
	if l2 != 0 {
		goto P
	}
	e = 0
Q:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = e
	b = 0
	goto b
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = F
	goto c
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = D
	goto c
N:
	H = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[H].(func(*base.Module, int32, int32))(m, d, c&1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto O
	}
a:
	return 0
P:
	J = *(*int32)(unsafe.Add(a, _consts[49]))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l2, c&1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
	goto Q
J:
	P = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[P].(func(*base.Module, int32, int32))(m, g, f&1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto K
L:
	R = *(*int32)(unsafe.Add(a, _consts[49]))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l2, f&1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
	goto M
F:
	W = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[W].(func(*base.Module, int32, int32))(m, j, i&1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto G
H:
	Y = *(*int32)(unsafe.Add(a, _consts[49]))
	Z = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, l2, i&1)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	k = Z
	goto I
B:
	ad = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ad].(func(*base.Module, int32, int32))(m, n, l&1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto C
D:
	af = *(*int32)(unsafe.Add(a, _consts[49]))
	ag = m.T0[af].(func(*base.Module, int32, int32) int32)(m, l2, l&1)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = ag
	goto E
x:
	ak = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ak].(func(*base.Module, int32, int32))(m, q, p&1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto y
z:
	am = *(*int32)(unsafe.Add(a, _consts[49]))
	an = m.T0[am].(func(*base.Module, int32, int32) int32)(m, l2, p&1)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	r = an
	goto A
t:
	ar = *(*int32)(unsafe.Add(a, _consts[48]))
	m.T0[ar].(func(*base.Module, int32, int32))(m, t, s&1)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto u
v:
	at = *(*int32)(unsafe.Add(a, _consts[49]))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, l2, s&1)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = au
	goto w
p:
	x = v
	goto q
r:
	y = 1
	goto s
}
func Fn9422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, X, u, v, h, Y, c, w, n, x, y, z, i, o, Z, aa int32
	var p, e, ab, A, ac, B, ad, C, D, q, ae, E, F, G, H, I int32
	var J, j, f, K, r, L, N, s, d, af, O, b, t, P, ag, ah int32
	var Q, ai, R, aj, ak, al, g, S, T, am, an, U, ao, ap, aq, ar int32
	var V, W, as, k int32
	l = 0
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = 2
	h = int32(uint32(l5) >> 5)
	Y = *(*int32)(unsafe.Add(a, uint32(X+u*l4<<(uint(v)%32)+h<<(uint(v)%32))))
	if int32(uint32(Y)>>(uint(l5)%32))&1 == l {
		k = l
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c+l3*56)))
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if n == x {
		k = l
		goto a
	}
	y = l5 & 31
	z = c + l4*56
	i = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if i == 1 {
		goto b
	}
	if i == 0 {
		goto b
	}
	if l4 == n {
		goto d
	}
	o = n
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+24))
	p = 0
f:
	e = *(*int32)(unsafe.Add(a, uint32(Z+aa<<2+p<<2)))
	if e == l3 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = 2
	ac = *(*int32)(unsafe.Add(a, uint32(ab+e*u<<(uint(A)%32)+h<<(uint(A)%32))))
	if int32(uint32(ac)>>(uint(y)%32))&1 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+o*56)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(c+e*56)+36))
	if B < ad {
		goto g
	}
	E = e
h:
	if E != o {
		goto c
	}
	return 0
a:
	return k
b:
	G = i << 2
	H = -8
	I = G + (G+4)&H
	J = I + 72
	j = (I + 76) & H
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(j) <= uint32(K-r) {
		goto i
	}
	L = j + 16
	N = K - f
	if uint32(N) < uint32(L) {
		goto j
	}
	s = N
k:
	d = Fn9485(m, s)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s + d
	O = d + 16
	*(*int32)(unsafe.Add(a, uint32(d))) = O + j
	b = O
m:
	if J != 0 {
		goto n
	}
o:
	t = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	P = l4 * 56
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P+ag)+20))
	Q = ah << 2
	if Q != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	R = ai + P
	aj = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = 2
	S = ak + al*l4<<(uint(g)%32) + h<<(uint(g)%32)
	T = int32(1) << (uint(y) % 32)
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = int32(int64(T) | int64(am))
	an = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	U = an + l4<<(uint(g)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t + (aj<<(uint(g)%32)+4)&-8
	ap = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if uint32(ap) < uint32(g) {
		k = b
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = 2
	W = aq + ar*l4<<(uint(V)%32) + h<<(uint(V)%32)
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = int32(int64(as) | int64(T))
	k = b
	goto a
d:
	o = x
	goto e
c:
	F = p + 1
	if F != i {
		p = F
		goto f
	}
	goto b
g:
	C = e
r:
	D = 56
	q = *(*int32)(unsafe.Add(a, uint32(c+C*D)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c+q*D)+36))
	if B < ae {
		C = q
		goto r
	}
	E = q
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = r + j
	b = r
	goto m
j:
	s = L
	goto k
l:
	return 0
n:
	base.MemoryFill(m, b, int32(0), J)
	goto o
p:
	base.MemoryFill(m, t, int32(255), Q)
	goto q
}
func Fn9452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, f, k, g, O, b, t, u, l, P, v, Q, d, h, R, w int32
	var n, x, S, T, U, y, V, z, i, W, A, B, e, X, Y, o int32
	var C, Z, p, aa, ab, ac, D, q, E, ad, ae, af, r, ag, s, F int32
	var G, H, I, J, j, ah, K, L, ai, aj, c, ak, al int32
	_ = X
	N = m.G0
	f = N - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if k != 0 {
		goto f
	}
g:
	Fn9435(m, 8903246)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn9444(m, l0, e)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9435(m, 8903246)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if uint32(l2) < 2093057 {
		goto c
	}
	d = (l2 + u) & (0 - t)
	if b == d {
		goto j
	}
	if uint32(d) < uint32(b) {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	e = d - b
	if base.B2i32(uint32(l) <= uint32(B))&base.B2i32(uint32(e) <= uint32(B-l)) != 0 {
		goto e
	}
	X = Fn9439(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if base.B2i32(C&1 == 0)&base.B2i32(uint32(Z-p) < uint32(e)) != 0 {
		goto h
	}
	if base.B2i32(uint32(e) <= uint32(o-p))&base.B2i32(uint32(p) <= uint32(o)) != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[50]))
	if aa == 0 {
		goto l
	}
	D = C
m:
	if D != 0 {
		c = 0
		goto b
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if E == 0 {
		goto c
	}
	ad = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, q, l1, b, d)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	r = af + e
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = ag + e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	F = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if uint32(r) < uint32(F) {
		goto n
	}
	G = r
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(s) < uint32(H) {
		goto p
	}
	I = s
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if J == 0 {
		c = l1
		goto b
	}
	j = J
r:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if l1 == ah {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if K != 0 {
		j = K
		goto r
	}
	c = l1
b:
	m.G0 = f + 16
	return c
f:
	g = k
t:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 == O {
		goto u
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if v != 0 {
		g = v
		goto t
	}
	goto g
u:
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	u = t - 1
	if u&b != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(b) <= uint32(l) {
		goto i
	}
	Fn9435(m, 8903246)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	if uint32(b) < uint32(l3) {
		goto v
	}
	L = l3
w:
	ai = Fn9453(m, l0, l1, l2, L)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
	goto b
j:
	h = k
x:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l1 == R {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if w != 0 {
		h = w
		goto x
	}
	c = l1
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	c = l1
	goto b
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if x == 0 {
		goto c
	}
	S = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, l1, b, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	y = b - d
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = U - y
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V - y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if z == 0 {
		c = l1
		goto b
	}
	i = z
z:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == W {
		goto A
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if A != 0 {
		i = A
		goto z
	}
	c = l1
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	c = l1
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	Fn9442(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+164)))
	D = ac
	goto m
n:
	G = F
	goto o
p:
	I = H
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	c = l1
	goto b
v:
	L = b
	goto w
}
func Fn9813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, b, W, C, X, i, Y, p, Z, D, j, d, aa, E, ab, q int32
	var r, F, G, H, k, I, l, J, ac, n, ad, K, ae, s, af, ag int32
	var c, t, ah, e, ai, aj, u, ak, v, w, al, L, x, y, z, N int32
	var O, P, A, Q, B, am, an, f, ao, ap, aq, ar, as, at, o, R int32
	var au, av, aw, g, ax, ay, az, h, S, aA, T, aB, U, aC, aD, aE int32
	var aF int32
	V = m.G0
	b = V - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 1 {
		goto i
	}
	p = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 8 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(D)+16))
	d = *(*int32)(unsafe.Add(a, _consts[52]))
	if j != d {
		goto j
	}
	n = D
k:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if K&65280 == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
a:
	m.G0 = b + 128
	return
i:
	C = 1
	Fn9524(m, C, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto a
	}
b:
	return
f:
	s = 0
	af = Fn9626(m, p, s, s, s, b+108, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&262144 == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e == 0 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
	if ai != aj {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	v = *(*int32)(unsafe.Add(a, uint32(ak)+100))
	if u != v {
		goto m
	}
n:
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	Fn11569(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aa&1 != 0 {
		goto o
	}
	H = j
p:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(k == d)
	if k == d {
		l = I
		goto e
	}
	if k != 0 {
		H = k
		goto p
	}
	l = I
e:
	J = l
q:
	if J == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	n = ac
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if E == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+288))
	q = ab
	r = E - 1
s:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(F == d)
	if F == d {
		l = G
		goto e
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto s
	}
	l = G
	goto e
r:
	J = 0
	goto q
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if U != 0 {
		goto t
	}
	Fn11871(m, 8838158, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	goto a
g:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9808(m, l1, o, R, au, av, 1, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ax | 8388608
	ay = *(*int32)(unsafe.Add(a, uint32(g)+204))
	if ay == 0 {
		goto u
	}
v:
	if o != b+16 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(o)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if S&64 != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	T = aA - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto a
	}
	if S&128 != 0 {
		goto w
	}
	Fn9438(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	goto a
l:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = c
	R = ah
	goto g
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto c
	}
	if t&16 != 0 {
		goto x
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+216))
	if ap == 0 {
		goto c
	}
y:
	base.MemoryFill(m, b+16, int32(0), int32(92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 7391
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t & 2064
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	Fn11569(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	o = b + 16
	R = f
	goto g
m:
	w = *(*int32)(unsafe.Add(a, uint32(u)+12))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w != al {
		goto d
	}
	L = 16
	x = 0
	if w == x {
		B = x
		goto h
	}
	y = u + L
	z = v + L
	N = w
z:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O == P {
		goto A
	}
	B = O - P
h:
	if B != 0 {
		goto d
	}
	goto n
A:
	A = 1
	Q = N - A
	if Q != 0 {
		y = y + A
		z = z + A
		N = Q
		goto z
	}
	B = x
	goto h
x:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if ao != 0 {
		goto y
	}
	goto c
u:
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az | 16
	goto v
w:
	Fn27978(m, h)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	Fn11871(m, 8574765, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10105(m *base.Module, l0 int32) {
	a := m.M
	var h, k, T, j, n, U, b, V, o, W, p, X, q, Y, r, s int32
	var Z, t, u, aa, e, v, ab, ac, c, ad, w, ae, x, af, y, ag int32
	var z, A, ah, f, B, ai, C, aj, D, E, i, F, ak, d, al, G int32
	var am, H, an, I, ao, J, K, ap, g, L, aq, N, ar, O, P, Q int32
	var as, R, S, at, l, au, av int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if T&16 != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aa != h {
		goto j
	}
	i = k
	F = h * 24
k:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if ak == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	G = al - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H == 26 {
		goto m
	}
	J = d
	K = H
n:
	if K&-1008 != 0 {
		goto c
	}
	Fn11207(m, J)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if g == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L&64 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	N = aq - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto d
	}
	if L&128 != 0 {
		goto o
	}
	Fn9438(m, g)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
d:
	O = 24
	P = F - O
	if P != 0 {
		i = i + O
		F = P
		goto k
	}
h:
	Q = 0
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = as << 2
	S = Q - R
	if S == Q {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, at+R, int32(255), S)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = int64(-9223372036854775807 - 1)
	l = *(*int32)(unsafe.Add(a, _consts[54]))
	au = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(au) <= uint32(l) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	*(*int32)(unsafe.Add(a, _consts[54])) = l + 4
	return
i:
	j = k
	n = h * 24
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if U == 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	o = V - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o == 0 {
		goto r
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 26 {
		goto s
	}
	r = b
	s = p
t:
	if s&-1008 != 0 {
		goto e
	}
	Fn11207(m, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	t = 24
	u = n - t
	if u != 0 {
		j = j + t
		n = u
		goto q
	}
	goto h
r:
	Fn11795(m, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto e
	}
a:
	return
s:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if X&2 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	s = Y
	goto t
j:
	e = k
	v = h * 24
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if ab == 0 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e+9))))
	if ac == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	w = ad - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w == 0 {
		goto v
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 26 {
		goto w
	}
	z = c
	A = x
x:
	if A&-1008 != 0 {
		goto f
	}
	Fn11207(m, z)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B&64 != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto b
	}
	if B&128 != 0 {
		goto y
	}
	Fn9438(m, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
b:
	D = 24
	E = v - D
	if E != 0 {
		e = e + D
		v = E
		goto u
	}
	goto h
v:
	Fn11795(m, c)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto f
w:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if af&2 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = y
	A = ag
	goto x
y:
	Fn27978(m, f)
	a = m.M
	goto b
l:
	Fn11795(m, d)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
m:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if an&2 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = I
	K = ao
	goto n
o:
	Fn27978(m, g)
	a = m.M
	goto d
p:
	Fn11314(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return
}
func Fn10111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, g, e, k, R, S, T, f, U, V, W, X, Y int32
	var Z, b, r, l, s, t, u, h, i, v, w, aa, x, y, z, A int32
	var B, C, D, c, d, E, F, ab, G, H, ac, I, J, ad, K, L int32
	var ae, N, O, P, j, af, ag int32
	var Q, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	_, _ = S, W
	n = *(*int32)(unsafe.Add(a, _consts[56]))
	o = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	p = o - l0 + l2<<4
	q = p & -16
	g = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(g-16) <= uint32(q) {
		goto f
	}
	e = g
g:
	if e == 16384 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, _consts[61]))
	if f == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if U-f != e {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, _consts[61])) = V
	W = 25637464
	X = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = X - 1
	b = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, _consts[56])) = b
	r = b + e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	l = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, _consts[60])) = r
	*(*int32)(unsafe.Add(a, _consts[57])) = q + l
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = base.I32_wrap_i64(Q) | 262144
	if l1 == 0 {
		goto c
	}
	s = b - -64
	t = l0 + 48
	u = l1 & 3
	if u == 0 {
		goto i
	}
	h = s
	i = t
	v = u
j:
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	w = 8
	aa = *(*int32)(unsafe.Add(a, uint32(i+w)))
	*(*int32)(unsafe.Add(a, uint32(h+w))) = aa
	*(*int64)(unsafe.Add(a, uint32(h))) = am
	x = 16
	y = h + x
	z = i + x
	A = v - 1
	if A != 0 {
		h = y
		i = z
		v = A
		goto j
	}
	B = y
	C = z
	D = l1 & -4
k:
	if uint32(l1) < 4 {
		goto c
	}
	c = B
	d = C
	E = D
l:
	an = *(*int64)(unsafe.Add(a, uint32(d)))
	F = 8
	ab = *(*int32)(unsafe.Add(a, uint32(d+F)))
	*(*int32)(unsafe.Add(a, uint32(c+F))) = ab
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	G = 16
	ao = *(*int64)(unsafe.Add(a, uint32(d+G)))
	H = 24
	ac = *(*int32)(unsafe.Add(a, uint32(d+H)))
	*(*int32)(unsafe.Add(a, uint32(c+H))) = ac
	*(*int64)(unsafe.Add(a, uint32(c+G))) = ao
	I = 32
	ap = *(*int64)(unsafe.Add(a, uint32(d+I)))
	J = 40
	ad = *(*int32)(unsafe.Add(a, uint32(d+J)))
	*(*int32)(unsafe.Add(a, uint32(c+J))) = ad
	*(*int64)(unsafe.Add(a, uint32(c+I))) = ap
	K = 48
	aq = *(*int64)(unsafe.Add(a, uint32(d+K)))
	L = 56
	ae = *(*int32)(unsafe.Add(a, uint32(d+L)))
	*(*int32)(unsafe.Add(a, uint32(c+L))) = ae
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aq
	N = -64
	O = E - 4
	if O != 0 {
		c = c - N
		d = d - N
		E = O
		goto l
	}
c:
	P = *(*int32)(unsafe.Add(a, _consts[56]))
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	if j+16 == l0 {
		goto m
	}
d:
	return l
f:
	e = (p | 15 + g) & (0 - g)
	goto g
a:
	Y = Fn9485(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	b = Y
	goto b
h:
	k = *(*int32)(unsafe.Add(a, _consts[59]))
	if k == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, _consts[59])) = R
	S = 25637472
	T = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = T - 1
	b = k
	goto b
e:
	return 0
i:
	B = s
	C = t
	D = l1
	goto k
m:
	af = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = af
	Fn9438(m, j)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
	goto d
	goto d
}
func Fn10294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, j, q, r, G, h, i, s, t, u, v, b, k, w, H, I int32
	var J, d, K, L, N, O, x, P, y, Q, R, S, T, U, e, V int32
	var W, X, Y, Z, z, aa, ab, c, f, ac, A, ad, ae, af, ag, l int32
	var ah, g, ai, aj, ak, B, al, am, n, an, ao, o, C, ap, aq, ar int32
	var as, p, at, D, au, E, av, aw, ax int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + F
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if q == 12 {
		goto h
	}
	h = j
	i = q
i:
	s = i & 255
	if s == 7 {
		goto j
	}
	if s == 10 {
		goto k
	}
	b = h
	k = i
l:
	w = k & 255
	if w != 8 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn10285(m, d, 0, L, l1, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	x = O - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto b
	}
	Fn11591(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if at == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11795(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	return ax + 56
h:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	h = r
	i = G
	goto i
d:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ar)+8)) = 1
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(ac) < 2 {
		goto n
	}
	A = Fn11278(m, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ae&64 != 0 {
		l = A
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af - 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	l = ag
g:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = Fn11300(m, l, ah)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if g == 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if ak != 0 {
		goto p
	}
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ao
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if C&65280 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
	goto b
j:
	c = h
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = t + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if v == 7 {
		c = u
		goto c
	}
	b = u
	k = v
	goto l
r:
	if uint32(k&255) <= 2 {
		goto s
	}
	Fn10286(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
m:
	if w != 6 {
		goto r
	}
	Fn10295(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if I&6 == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 0
	goto b
a:
	return 0
s:
	if i&255 != 10 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if Q == 0 {
		goto e
	}
	R = Fn10094(m, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
e:
	e = Fn11253(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	if W != 2 {
		c = b
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
	Fn11863(m, 8192, 8909013, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	z = Z - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		c = b
		goto c
	}
	Fn11314(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto d
n:
	l = f
	goto g
o:
	Fn10086(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto d
p:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
	goto q
}
func Fn10614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, c, J, k, u, v, K, g, w, L, N, O, b, h, x, y int32
	var P, z, i, Q, R, A, S, d, l, T, U, n, V, W, X, e int32
	var Y, Z, j, aa, ab, ac, ad, ae, o, B, p, af, ag, ah, ai, C int32
	var aj, ak, al, q, am, D, an, E, ao, ap, aq, F, ar, r, as, G int32
	var at, f, au, s, t, av, H, aw, ax, ay int32
	var az int64
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + J
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if u == 12 {
		goto i
	}
	g = k
	w = u
j:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + O
	h = l0 + N
	x = w & 255
	if x != 8 {
		goto k
	}
	z = g
l:
	i = *(*int32)(unsafe.Add(a, uint32(z)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if Q == 6 {
		goto m
	}
	A = Fn11646(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = A
	l = A
n:
	T = *(*int32)(unsafe.Add(a, uint32(i)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+36))
	n = m.T0[U].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 1, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if n == 0 {
		goto o
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ae != 15 {
		o = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ah&64 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = l0 + al
	am = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if am == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	E = an - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11795(m, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = l0 + aq
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	if ar == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	G = as - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	if G != 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + at
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if au != 12 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if H&65280 == 0 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aw + 1
g:
	Fn11795(m, r)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
f:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ay + 28
i:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	g = v
	w = K
	goto j
h:
	Fn10314(m, g, h, l1, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	B = L & 3
	if B == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if af&33554431 == 0 {
		goto b
	}
	Fn10096(m, b, o, p, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto b
k:
	if x != 10 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if P != 8 {
		goto h
	}
	z = y + 8
	goto l
m:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	d = 0
	l = R
	goto n
a:
	return 0
o:
	W = *(*int32)(unsafe.Add(a, uint32(i)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	e = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 1, c, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if b == e {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	if ad == 0 {
		o = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if Z != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa != 1 {
		goto b
	}
	az = *(*int64)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(e))) = az
	Fn9481(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var at, I, v, w, au, av, x, J, aw, K, i, ax, b, ay, az, L int32
	var y, N, O, f, aA, aB, aC, aD, aE, aF, j, aG, aH, P, aI, Q int32
	var R, aJ, S, aK, c, aL, k, aM, T, aN, z, A, U, V, W, l int32
	var X, n, Y, Z, o, aO, aP, aa, aQ, ab, ac, aR, ad, aS, d, aT int32
	var p, aU, ae, aV, B, C, af, ag, ah, q, ai, r, aj, D, g, aW int32
	var aX, aY, ak, h, E, aZ, a0, F, a1, a2, al, am, e, a3, s, a4 int32
	var an, a5, G, H, ao, ap, aq, t, ar, u, as, a6, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh int32
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(at)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + av
	J = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if J&65280 != 0 {
		goto l
	}
m:
	K = I - 12
	i = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if int32(uint32(i)>>(uint(ay)%32))&1 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if i&29360128 == 0 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if az != 8 {
		goto c
	}
	L = I - 16
	if i&4194304 != 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aO&32 != 0 {
		goto p
	}
	ad = Fn10044(m, o, 388)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	if ad == 0 {
		goto c
	}
	d = ad
j:
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if p == d {
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aU&1 != 0 {
		goto q
	}
	ah = p
r:
	q = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = base.B2i32(q == d)
	if q == d {
		r = ai
		goto d
	}
	if q != 0 {
		ah = q
		goto r
	}
	r = ai
d:
	aj = r
s:
	if aj != 0 {
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(K)))
	if D&4096 != 0 {
		goto t
	}
u:
	if D&32768 == 0 {
		goto e
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aY != 8 {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[34]))
	if ak == 0 {
		goto f
	}
	h = ak
v:
	E = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if aZ == 8 {
		goto w
	}
	if E != 0 {
		am = E
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != 0 {
		goto y
	}
z:
	al = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if al != 0 {
		h = al
		goto v
	}
f:
	am = 0
x:
	e = am
A:
	if e == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if s == e {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if a4&1 != 0 {
		goto B
	}
	aq = s
C:
	t = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ar = base.B2i32(t == e)
	if t == e {
		u = ar
		goto g
	}
	if t != 0 {
		aq = t
		goto C
	}
	u = ar
g:
	as = u
D:
	if as != 0 {
		goto a
	}
e:
	a6 = *(*int32)(unsafe.Add(a, _consts[34]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a9 = Fn10057(m, D, b, int32(uint32(a8)>>31), 0)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto b
	}
	if a9 != 0 {
		goto a
	}
E:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn10070(m, bf, b)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	return bh
l:
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aw + 1
	goto m
n:
	return l1 + 28
a:
	return l1 + 28
F:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+16))
	bd = Fn10069(m, y, bc)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto b
	}
	if bd == 0 {
		goto E
	}
	goto a
o:
	y = *(*int32)(unsafe.Add(a, uint32(L)))
	if i&524288 != 0 {
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if N == 0 {
		goto c
	}
	O = y + 4
	f = O
G:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	if aA&8 != 0 {
		goto H
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aG&32 != 0 {
		goto I
	}
	S = Fn10044(m, j, 388)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	if S == 0 {
		goto h
	}
	c = S
k:
	aL = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if k == c {
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aM&1 != 0 {
		goto J
	}
	W = k
K:
	l = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = base.B2i32(l == c)
	if l == c {
		n = X
		goto i
	}
	if l != 0 {
		W = l
		goto K
	}
	n = X
i:
	Y = n
L:
	if Y != 0 {
		goto a
	}
h:
	Z = f + 8
	if uint32(Z) < uint32(O+N<<3) {
		f = Z
		goto G
	}
	goto c
H:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = Fn10069(m, aB, aD)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto h
	}
	goto a
b:
	return 0
I:
	aH = *(*int32)(unsafe.Add(a, _consts[64]))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(int32(uint32(P-1)>>2)) < uint32(aH) {
		goto M
	}
N:
	R = Fn10036(m, j, 0, 128)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if R != 0 {
		c = R
		goto k
	}
	goto h
M:
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = *(*int32)(unsafe.Add(a, uint32(aI+P)))
	if Q != 0 {
		c = Q
		goto k
	}
	goto N
J:
	T = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if T == 0 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)+288))
	z = aN
	A = T - 1
P:
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	V = base.B2i32(U == c)
	if U == c {
		n = V
		goto i
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto P
	}
	n = V
	goto i
O:
	Y = 0
	goto L
p:
	aP = *(*int32)(unsafe.Add(a, _consts[64]))
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(int32(uint32(aa-1)>>2)) < uint32(aP) {
		goto Q
	}
R:
	ac = Fn10036(m, o, 0, 128)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if ac != 0 {
		d = ac
		goto j
	}
	goto c
Q:
	aQ = *(*int32)(unsafe.Add(a, _consts[65]))
	ab = *(*int32)(unsafe.Add(a, uint32(aQ+aa)))
	if ab != 0 {
		d = ab
		goto j
	}
	goto R
q:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+272))
	if ae == 0 {
		goto S
	}
	aV = *(*int32)(unsafe.Add(a, uint32(p)+288))
	B = aV
	C = ae - 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = base.B2i32(af == d)
	if af == d {
		r = ag
		goto d
	}
	if C != 0 {
		B = B + 4
		C = C - 1
		goto T
	}
	r = ag
	goto d
S:
	aj = 0
	goto s
t:
	g = 0
	aW = Fn9626(m, b, g, g, g, g, g)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW != 0 {
		goto a
	}
	goto u
w:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e = a0
	goto A
y:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a1 != 1 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if a2 != 0 {
		goto f
	}
	goto z
B:
	an = *(*int32)(unsafe.Add(a, uint32(s)+272))
	if an == 0 {
		goto U
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+288))
	G = a5
	H = an - 1
V:
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	ap = base.B2i32(ao == e)
	if ao == e {
		u = ap
		goto g
	}
	if H != 0 {
		G = G + 4
		H = H - 1
		goto V
	}
	u = ap
	goto g
U:
	as = 0
	goto D
}
func Fn10980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, g, j, k, E, F, G, l, H, n, o, I, p, f, q, r int32
	var J, K, b, s, L, N, O, t, u, h, P, Q, R, S, T, U int32
	var V, W, X, Y, c, d, Z, aa, v, ab, w, ac, ad, x, y, ae int32
	var af, ag, z, A, ah, B, ai, aj, e int32
	var i, ak, C float64
	_, _ = ac, af
	D = m.G0
	g = D - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = j & -2
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if E != 1 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	switch F {
	case 0:
		goto i
	case 1:
		goto g
	default:
	}
f:
	o = Fn10095(m, g+12, k, 3, l1, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if o == 0 {
		d = p
		goto d
	}
	f = o
	q = p
j:
	if q&1 == 0 {
		goto k
	}
	b = f
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if base.B2i32(s != 10) == 0 {
		goto m
	}
	switch s - 3 {
	case 0:
		goto e
	case 1:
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
	default:
	}
t:
	c = 0
a:
	d = c ^ 1
d:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if Z != 0 {
		goto u
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v != 18 {
		goto v
	}
	if d&1 != 0 {
		goto w
	}
	ac = 25491588
	ad = *(*int32)(unsafe.Add(a, _consts[66]))
	x = ad - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if x == 0 {
		goto x
	}
y:
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if ae == 1 {
		B = y
		goto h
	}
	e = y
b:
	m.G0 = g + 16
	return e
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(H+k+4)))
	if n != 0 {
		f = n
		q = j
		goto j
	}
	goto f
i:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = 1
	if uint32(l) < uint32(G&15-l) {
		goto f
	}
	goto g
c:
	return 0
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if uint32(r) < 2 {
		d = 0
		goto d
	}
	if r != 10 {
		d = 1
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	d = base.B2i32(K != 1)
	goto d
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	b = L + 8
	goto l
s:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c = base.B2i32(Y != 0)
	goto a
r:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	U = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if U == 3283 {
		goto z
	}
	V = Fn11660(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	c = V
	goto a
q:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	c = base.B2i32(R != 0)
	goto a
e:
	c = 1
	goto a
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if 1 < uint32(u) {
		goto e
	}
	h = 0
	if u == h {
		c = h
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if P == 48 {
		c = h
		goto a
	}
	goto e
o:
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(i, i) != 0 {
		goto A
	}
	C = i
B:
	if base.F64_ne(C, float64(0)) != 0 {
		goto e
	}
	goto t
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(N != 0)
	goto a
A:
	Fn11636(m, 18)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)))
	C = ak
	goto B
z:
	c = 1
	goto a
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = aa
	goto b
h:
	ai = Fn10119(m, l0, B)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	e = ai
	goto b
C:
	if d&1 == 0 {
		goto D
	}
	af = 25491588
	ag = *(*int32)(unsafe.Add(a, _consts[66]))
	z = ag - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z == 0 {
		goto E
	}
F:
	ah = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if ah != 1 {
		e = A
		goto b
	}
	B = A
	goto h
v:
	if v == 34 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d&1 != 0 {
		goto G
	}
	w = 2
H:
	*(*int32)(unsafe.Add(a, uint32(l0+ab)+8)) = w
	e = l1 + 28
	goto b
G:
	w = 3
	goto H
w:
	e = l1 + 56
	goto b
x:
	*(*int32)(unsafe.Add(a, _consts[66])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto y
D:
	e = l1 + 56
	goto b
E:
	*(*int32)(unsafe.Add(a, _consts[66])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto F
}
func Fn11343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, c, ay, O, az, l, P, aA, k, v, n, aB, w, x, g, Q int32
	var y, R, z, S, A, T, U, V, B, aC, W, C, X, Y, o, aD int32
	var d, Z, aa, aE, aF, aG, aH, p, b, aI, ab, aJ, D, ac, aK, e int32
	var ad, ae, af, aL, h, ag, ah, i, ai, E, aM, aj, aN, q, ak, aO int32
	var r, F, s, aP, G, H, j, al, I, am, J, an, K, ao, ap, aq int32
	var L, aQ, ar, N, as, at, t, aR, f, aS, au, aT, aU, aV, aW, av int32
	var aw, u int32
	_, _ = aT, aV
	ax = m.G0
	c = ax - 16
	m.G0 = c
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ay&4 != 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if O == 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = az + 20
	P = O * 24
l:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l-12))))
	if aA == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l)))
	if k == 0 {
		goto c
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(k)+16)))
	if 57 < v {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if v <= 47 {
		goto m
	}
n:
	w = k + 16
	x = c + 12
	g = 0
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	y = base.B2i32(Q == 45)
	R = w + y
	z = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if base.B2i32(z == 48)&base.B2i32(2 <= uint32(n)) != 0 {
		d = g
		goto a
	}
	S = n - y
	if 10 < S {
		d = g
		goto a
	}
	if base.B2i32(S == 10)&base.B2i32(51 <= z) != 0 {
		d = g
		goto a
	}
	A = z - 48
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	if Q == 45 {
		goto o
	}
	T = 1
p:
	if n != T {
		goto q
	}
	o = A
r:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aD == 45 {
		goto s
	}
	if o < 0 {
		d = g
		goto a
	}
t:
	d = 1
a:
	if d != 0 {
		goto u
	}
c:
	Z = 24
	aa = P - Z
	if aa != 0 {
		l = l + Z
		P = aa
		goto l
	}
g:
	if l1 != 0 {
		goto v
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aG&64 != 0 {
		u = l0
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aH + 1
	u = l0
f:
	m.G0 = c + 16
	return u
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = Fn9462(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23159960
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if uint32(p) < 9 {
		D = 8
		goto h
	}
	if 33554433 <= uint32(p) {
		goto w
	}
	D = int32(2) << (uint(base.I32_clz(p-1)^31) % 32)
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac != 0 {
		goto x
	}
y:
	u = b
	goto f
m:
	if v != 45 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+17)))
	if uint32((aB-58)&255) < 246 {
		goto c
	}
	goto n
o:
	T = 2
	goto p
q:
	U = y ^ -1 + n
	V = A
	B = R + 1
z:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	W = (aC - 48) & 255
	if 9 < uint32(W) {
		d = g
		goto a
	}
	C = V*10 + W
	*(*int32)(unsafe.Add(a, uint32(x))) = C
	X = 1
	Y = U - X
	if Y != 0 {
		U = Y
		V = C
		B = B + X
		goto z
	}
	o = C
	goto r
s:
	if o-1 < 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = 0 - o
	goto t
v:
	aE = Fn11278(m, l0)
	a = m.M
	aF = m.ExcPending
	if aF == 0 {
		u = aE
		goto f
	}
d:
	return 0
w:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	ab = 0
	Fn9433(m, ab, 9228268, c)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto d
	}
	D = ab
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = aK
	ad = ac * 24
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if ae == 12 {
		goto B
	}
	h = e
	ag = ae
C:
	if ag&255 == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	i = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ai&65280 == 0 {
		r = h
		goto j
	}
	if ai&255 != 10 {
		q = h
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if aM != 1 {
		q = h
		goto k
	}
	aj = E + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+17)))
	if aN == 0 {
		r = aj
		goto j
	}
	q = aj
k:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
	r = q
j:
	if i != 0 {
		goto D
	}
	au = ah
E:
	aT = Fn11302(m, b, au, r)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto d
	}
i:
	av = 24
	aw = ad - av
	if aw != 0 {
		e = e + av
		ad = aw
		goto A
	}
	goto y
B:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(af)+8)))
	h = af
	ag = aL
	goto C
e:
	aV = Fn11285(m, b, i, r)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto d
	}
	goto i
D:
	F = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < F {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F <= 47 {
		goto F
	}
G:
	G = i + 16
	H = c + 12
	j = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = base.B2i32(al == 45)
	am = G + I
	J = int32(*(*int8)(unsafe.Add(a, uint32(am))))
	if base.B2i32(J == 48)&base.B2i32(2 <= uint32(s)) != 0 {
		f = j
		goto b
	}
	an = s - I
	if 10 < an {
		f = j
		goto b
	}
	if base.B2i32(an == 10)&base.B2i32(51 <= J) != 0 {
		f = j
		goto b
	}
	K = J - 48
	*(*int32)(unsafe.Add(a, uint32(H))) = K
	if al == 45 {
		goto H
	}
	ao = 1
I:
	if s != ao {
		goto J
	}
	t = K
K:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aR == 45 {
		goto L
	}
	if t < 0 {
		f = j
		goto b
	}
M:
	f = 1
b:
	if f == 0 {
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = aS
	goto E
F:
	if F != 45 {
		goto e
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((aP-58)&255) < 246 {
		goto e
	}
	goto G
H:
	ao = 2
	goto I
J:
	ap = I ^ -1 + s
	aq = K
	L = am + 1
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ar = (aQ - 48) & 255
	if 9 < uint32(ar) {
		f = j
		goto b
	}
	N = aq*10 + ar
	*(*int32)(unsafe.Add(a, uint32(H))) = N
	as = 1
	at = ap - as
	if at != 0 {
		ap = at
		aq = N
		L = L + as
		goto N
	}
	t = N
	goto K
L:
	if t-1 < 0 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0 - t
	goto M
}
func Fn11387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ac, c, r, G, ad, ae, s, t, af, H, u, I, k, l, ag, J int32
	var ah, ai, K, v, L, w, n, f, aj, ak, al, x, am, an, ao, y int32
	var i, ap, N, O, aq, P, ar, as, at, au, Q, z, av, e, A, j int32
	var R, aw, S, T, B, g, ax, o, ay, U, V, C, h, az, p, aA int32
	var D, E, W, d, aB, F, aC, X, q, aD, aE, aF, aG, b, aH, aI int32
	var aJ, aK, Y, aL, Z, aM, aa, aN, ab, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm int64
	_ = ad
	ac = m.G0
	c = ac - 48
	m.G0 = c
	r = l0 + 44
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto i
	}
	s = G
j:
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	af = *(*int32)(unsafe.Add(a, uint32(r)+12))
	H = *(*int32)(unsafe.Add(a, uint32(t+(af|s)<<2)))
	if H == -1 {
		goto k
	}
	u = H + t
	I = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if I == l2 {
		w = u
		goto d
	}
	k = u
	l = I
l:
	ag = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ag != s {
		goto c
	}
	if l == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if J != ah {
		goto c
	}
	ai = Fn27942(m, l+16, l2+16, J)
	a = m.M
	if ai == 0 {
		w = k
		goto d
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K == -1 {
		goto m
	}
	v = K + t
	L = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if L != l2 {
		k = v
		l = L
		goto l
	}
	w = v
d:
	n = w
e:
	if n == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+68))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if aj != ak {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if (x^am)&7 != 0 {
		y = x
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if ao&2 != 0 {
		goto a
	}
	y = x
g:
	i = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y&64 != 0 {
		goto o
	}
	if l0 == i {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if as&2 == 0 {
		goto f
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if at&64 == 0 {
		goto p
	}
f:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if au == 1 {
		goto q
	}
	e = *(*int32)(unsafe.Add(a, _consts[68]))
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	R = A - j
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if aw == 1 {
		goto r
	}
	if 160 <= uint32(R) {
		goto s
	}
	U = 176
	V = A - e
	if uint32(V) <= uint32(U) {
		goto t
	}
	C = V
u:
	h = Fn9485(m, C)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[68])) = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + C
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 176
	p = h + 16
v:
	base.MemoryCopy(m, p, l3, int32(156))
	aA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	D = p
	E = aA & -129
w:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = E
	W = E
	d = D
x:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W | 1048576
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aB == 2 {
		goto y
	}
z:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if q == 0 {
		goto h
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if aD&64 != 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aE + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aF = Fn11285(m, r, l2, c+32)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if aH != 95 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	if aI != 95 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	switch aJ - 5 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	}
a:
	m.G0 = c + 48
	return
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	Fn11865(m, 64, 9030589, c)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ad = Fn11765(m, l2)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = ae
	goto j
k:
	n = 0
	goto e
m:
	n = 0
	goto e
n:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = al
	goto g
o:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ap&2 != 0 {
		goto H
	}
	N = i
I:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aq&2 != 0 {
		goto J
	}
	P = O
K:
	Fn11365(m, f, N, l3, P, l0, 0, 68)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
H:
	N = l0
	goto I
J:
	P = l0
	goto K
b:
	return
q:
	Q = 92
	z = Fn27977(m, Q)
	a = m.M
	base.MemoryCopy(m, z, l3, Q)
	av = *(*int32)(unsafe.Add(a, uint32(z)+4))
	W = av
	d = z
	goto x
r:
	if 96 <= uint32(R) {
		goto L
	}
	S = 112
	T = A - e
	if uint32(T) <= uint32(S) {
		goto M
	}
	B = T
N:
	g = Fn9485(m, B)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[68])) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + B
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 112
	o = g + 16
O:
	base.MemoryCopy(m, o, l3, int32(92))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = o
	E = ay | 33554432
	goto w
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 96
	o = j
	goto O
M:
	B = S
	goto N
s:
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 160
	p = j
	goto v
t:
	C = U
	goto u
y:
	F = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if F != 0 {
		goto P
	}
Q:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = X
	goto z
P:
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aC + 1
	goto Q
G:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bm = *(*int64)(unsafe.Add(a, uint32(l2+21)))
	if bl^7598247067776278367|(bm^7312272859201106533) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = b
	goto a
R:
	bh = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bi = *(*int64)(unsafe.Add(a, uint32(Z)))
	if bh^7595168362051952479|(bi^8027224784820855397) == 0 {
		goto S
	}
	bj = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bk = *(*int64)(unsafe.Add(a, uint32(l2+19)))
	if bj^7809639168886398815|(bk^7312272859201106533) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = b
	goto a
T:
	bf = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	bg = int64(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bf^7598263560467406687|(bg^26478) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = b
	goto a
F:
	bd = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	be = int64(*(*uint32)(unsafe.Add(a, uint32(l2+24))))
	if bd^8391169743467536223|(be^1667855457) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = b
	goto a
U:
	aV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aV^1853185887|(aW^1952805742) == 0 {
		goto V
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(l2+19)))
	if aY^1936285535|(aZ^1952805747) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = b
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a0 | 1073741824
	goto a
B:
	aT = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l2+20))))
	if aT^1633902431|(aU^27756) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = b
	goto a
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ab = l2 + 20
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aN^1701273439|(aO^116) == 0 {
		goto W
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if aQ^1702059871|(aR^116) != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+204)) = b
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aS | 1073741824
	goto a
D:
	bb = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	aa = l2 + 24
	bc = int64(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bb^8462954688753721183|(bc^29795) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = b
	goto a
E:
	a9 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	Z = l2 + 19
	ba = *(*int64)(unsafe.Add(a, uint32(Z)))
	if a9^8247343735774601055|(ba^8386676065534439023) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = b
	aM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM | 2097152
	goto a
C:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Y = l2 + 19
	aL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aK^1818451807|(aL^1701736300) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = b
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = b
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aP | 1073741824
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aX | 1073741824
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = b
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a1 | 1073741824
	goto a
}
func Fn11633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, d, l, u, v, w, x, y, f, z, i, A, B, n, j int32
	var C, o, g, D, E, F, G, p, H, I, J, K, L, N, O, P int32
	var Q, R, S, q, T, U, c int32
	var e, r, k, s, h float64
	t = m.G0
	b = t - 96
	m.G0 = b
	d = l0
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l != 10 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	d = T + 8
	goto e
a:
	m.G0 = b + 96
	return c
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = U
	goto a
h:
	c = 1
	goto a
i:
	c = 0
	goto a
f:
	switch l - 3 {
	case 0:
		goto h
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
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+72))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, p, b+72, 4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == -1 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if S != 4 {
		goto r
	}
	q = R
s:
	c = q
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c = base.B2i32(G != 0)
	goto a
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < A {
		c = 0
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = 0
	j = Fn11629(m, i+16, B, b+92, b+72, 1, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if j == 4 {
		goto g
	}
	if j == 0 {
		c = j
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+72))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		g = 0
		goto c
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto t
	}
	o = -2147483648
u:
	if base.F64_lt(h, float64(-2.147483648e+09))|base.F64_gt(h, float64(2.147483647e+09)) != 0 {
		g = o
		goto c
	}
	g = base.I32_trunc_sat_f64_s(h)
c:
	if l1 == 0 {
		c = g
		goto a
	}
	if base.F64_eq(h, base.F64_convert_i32_s(g)) != 0 {
		c = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	Fn11863(m, 8192, 8672471, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = g
	goto a
k:
	e = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(e)<<1) {
		goto v
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto w
	}
	f = base.I32_trunc_sat_f64_s(e)
d:
	if l1 == 0 {
		c = f
		goto a
	}
	if base.F64_eq(e, base.F64_convert_i32_s(f)) != 0 {
		c = f
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	Fn11863(m, 8192, 8672412, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = f
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	c = w
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c = v
	goto a
v:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	Fn11863(m, 2, 8915941, b+16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = 0
		goto d
	}
b:
	return 0
w:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn11863(m, 2, 8915941, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	r = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), r)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto x
	}
	s = k
y:
	f = base.I32_trunc_sat_f64_u(s)
	goto d
x:
	s = base.F64_add(base.F64_ceil(k), r)
	goto y
t:
	o = 2147483647
	goto u
p:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	Fn11863(m, 2, 8565717, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto q
r:
	q = 1
	goto s
}
func Fn11769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, g, F, b, G, H, I, ap, aq, ar, as, at, au, av, aw, f int32
	var J, K, L, i, c, d, N, ax, j, O, ay, k, P, az, l, Q int32
	var aA, n, R, aB, o, S, aC, T, U, aD, p, h, V, aE, W, X int32
	var q, aF, r, aG, s, t, u, Y, Z, aa, v, ab, w, ac, ad, aH int32
	var ae, af, x, aI, y, aJ, z, A, B, ag, ah, ai, C, aj, D, ak int32
	var al, aK, aL, aM, aN, am, e, an, aO, aP, aQ, E int32
	_ = aP
	ao = m.G0
	g = ao - 16
	m.G0 = g
	F = 5381
	if 8 <= uint32(l1) {
		goto m
	}
	c = l0
	d = F
	N = l1
n:
	switch N - 1 {
	case 0:
		T = c
		U = d
		goto a
	case 1:
		o = c
		S = d
		goto b
	case 2:
		n = c
		R = d
		goto c
	case 3:
		l = c
		Q = d
		goto d
	case 4:
		k = c
		P = d
		goto e
	case 5:
		j = c
		O = d
		goto f
	case 6:
		goto o
	default:
		p = d
	}
p:
	h = p | -2147483648
	V = *(*int32)(unsafe.Add(a, _consts[70]))
	aE = *(*int32)(unsafe.Add(a, _consts[71]))
	W = *(*int32)(unsafe.Add(a, uint32(V+(p|aE)<<2)))
	if W != -1 {
		goto q
	}
r:
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	aH = *(*int32)(unsafe.Add(a, _consts[73]))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+(aH|h)<<2)))
	if ae != -1 {
		goto s
	}
t:
	al = l1&-8 + 24
	if l2 != 0 {
		goto u
	}
	aM = Fn9485(m, al)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto g
	}
	am = 86
	e = aM
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	an = e + 16
	if l1 != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+an))) = uint8(aO)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	aP = Fn11284(m, 25635812, e, g)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto g
	}
	E = e
h:
	m.G0 = g + 16
	return E
m:
	b = l0
	G = F
	H = l1
y:
	I = 7
	ap = int32(*(*int8)(unsafe.Add(a, uint32(b+I))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	ar = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	as = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	at = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	au = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	av = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	aw = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = 33
	J = ap + (aq+(ar+(as+(at+(au+(av+(aw+G*f)*f)*f)*f)*f)*f)*f)*f
	K = 8
	L = b + K
	i = H - K
	if uint32(I) < uint32(i) {
		b = L
		G = J
		H = i
		goto y
	}
	c = L
	d = J
	N = i
	goto n
a:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	p = aD + U*33
	goto p
b:
	aC = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	T = o + 1
	U = aC + S*33
	goto a
c:
	aB = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	S = aB + R*33
	goto b
d:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	R = aA + Q*33
	goto c
e:
	az = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	Q = az + P*33
	goto d
f:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	P = ay + O*33
	goto e
o:
	ax = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	j = c + 1
	O = ax + d*33
	goto f
q:
	X = W
z:
	q = X + V
	aF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if aF != h {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aG != l1 {
		goto i
	}
	s = 0
	if l1 == s {
		w = s
		goto j
	}
	t = r + 16
	u = l0
	Y = l1
A:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Z == aa {
		goto B
	}
	w = Z - aa
j:
	if w == 0 {
		E = r
		goto h
	}
i:
	ac = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ac != -1 {
		X = ac
		goto z
	}
	goto r
B:
	v = 1
	ab = Y - v
	if ab != 0 {
		t = t + v
		u = u + v
		Y = ab
		goto A
	}
	w = s
	goto j
s:
	af = ae
C:
	x = af + ad
	aI = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aI != h {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aJ != l1 {
		goto k
	}
	z = 0
	if l1 == z {
		D = z
		goto l
	}
	A = y + 16
	B = l0
	ag = l1
D:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ah == ai {
		goto E
	}
	D = ah - ai
l:
	if D == 0 {
		E = y
		goto h
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ak != -1 {
		af = ak
		goto C
	}
	goto t
E:
	C = 1
	aj = ag - C
	if aj != 0 {
		A = A + C
		B = B + C
		ag = aj
		goto D
	}
	D = z
	goto l
u:
	aK = Fn9436(m, al)
	a = m.M
	aL = m.ExcPending
	if aL == 0 {
		am = 214
		e = aK
		goto v
	}
g:
	return 0
w:
	base.MemoryCopy(m, an, l0, l1)
	goto x
}
func Fn12033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, c, N, v, O, l, w, x, P, Q, f, n, y, d, R, h int32
	var g, o, i, z, A, p, b, B, k, C, D, E, F, j, S, T int32
	var U, q, r, G, s, H, V, W, I, t, X, Y, J, u, Z, aa int32
	var K, e int64
	_ = Z
	L = m.G0
	c = L - 4128
	m.G0 = c
	if l1&4096 != 0 {
		goto f
	}
	v = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	O = m.G0
	l = O - 16
	m.G0 = l
	w = Fn27732(m, l0, l+12, 25709156, 25709160, 1)
	a = m.M
	x = -1
	if w == x {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[74]))
	Q = Fn27725(m, w, P, l1)
	a = m.M
	f = Q
i:
	m.G0 = l + 16
	if f < 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n <= f {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if E == 0 {
		goto a
	}
	F = E
k:
	j = F + f*20
	S = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn27978(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if T == 47 {
		goto l
	}
	G = c + 32
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	if G == 0 {
		goto m
	}
	V = Fn27955(m, s)
	a = m.M
	if 4096 < uint32(V+1) {
		goto n
	}
	W = Fn27949(m, G, s)
	a = m.M
	I = W
o:
	t = I
c:
	if t == 0 {
		goto b
	}
	X = Fn27955(m, c+32)
	a = m.M
	Y = Fn27955(m, l0)
	a = m.M
	J = X + Y + 2
	u = Fn27977(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 32
	Z = Fn27917(m, u, J, 8561871, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto p
	}
b:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l1
a:
	m.G0 = c + 4128
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2 + 4
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = N
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[4])) = 44
	f = x
	goto i
j:
	if n != 0 {
		goto q
	}
	y = 64
r:
	d = y
s:
	if d <= f {
		d = d << 1
		goto s
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	h = Fn27980(m, R, d*20)
	a = m.M
	if h == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if d <= g {
		goto d
	}
	o = (d - g) & 3
	if o != 0 {
		goto t
	}
	p = g
u:
	if 4294967292 < uint32(g-d) {
		goto d
	}
	b = h + p*20
	B = d - p
v:
	k = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	C = 4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b+C))) = e
	*(*int64)(unsafe.Add(a, uint32(b+12))) = e
	*(*int64)(unsafe.Add(a, uint32(b+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+20))) = k
	*(*int64)(unsafe.Add(a, uint32(b+32))) = e
	*(*int64)(unsafe.Add(a, uint32(b+44))) = e
	*(*int32)(unsafe.Add(a, uint32(b+40))) = k
	*(*int64)(unsafe.Add(a, uint32(b+52))) = e
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = e
	*(*int32)(unsafe.Add(a, uint32(b+60))) = k
	*(*int64)(unsafe.Add(a, uint32(b+72))) = e
	D = B - C
	if D != 0 {
		b = b + 80
		B = D
		goto v
	}
d:
	*(*int32)(unsafe.Add(a, _consts[2])) = d
	*(*int32)(unsafe.Add(a, _consts[3])) = h
	F = h
	goto k
q:
	y = n
	goto r
t:
	i = h + g*20
	z = o
w:
	*(*int32)(unsafe.Add(a, uint32(i))) = -1
	K = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = K
	*(*int64)(unsafe.Add(a, uint32(i+12))) = K
	A = z - 1
	if A != 0 {
		i = i + 20
		z = A
		goto w
	}
	p = g + o
	goto u
l:
	U = Fn27955(m, l0)
	a = m.M
	q = U + 1
	r = Fn27977(m, q)
	a = m.M
	if r == 0 {
		goto e
	}
	if q == 0 {
		goto e
	}
	base.MemoryCopy(m, r, l0, q)
e:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	goto b
m:
	H = Fn27951(m, s)
	a = m.M
	if H != 0 {
		I = H
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 48
	t = 0
	goto c
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 68
	t = 0
	goto c
p:
	return 0
}
func Fn12377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, E, c, q, h, F, G, i, H, r, d, j, o, I, k, s int32
	var t, J, u, p, K, v, L, b, N, w, O, x, P, y, Q, z int32
	var R, S, l, T, U, V, f, W, X, Y, A, Z, aa, ab, n, ac int32
	var B, ad, ae, C, af, ag, D, ah, ai, aj, ak, g, al, am, an, ao int32
	var ap int32
	_ = T
	e = 0
	E = m.G0
	c = E - 32
	m.G0 = c
	if l0 == e {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
		goto b
	}
	if l2|l3 == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch G - 1 {
	case 0:
		r = 44
		goto f
	case 1:
		goto j
	default:
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	Fn12326(m, l0, 1, 105, 3, l1, i, i, i, 9304592, c+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
i:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn12326(m, l0, 1, 105, 3, l1, h, h, h, 9317538, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
f:
	d = l0 + 108
	j = *(*int32)(unsafe.Add(a, uint32(r+q)))
	o = 0
	I = m.G0
	k = I - 16
	m.G0 = k
	if j == o {
		g = e
		goto c
	}
	if l1 == 0 {
		g = e
		goto c
	}
	if l3|l2 == 0 {
		g = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if s == 0 {
		goto k
	}
	v = s
l:
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	b = m.T0[L].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		f = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	w = Fn12622(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w == 0 {
		goto d
	}
	if l3 != 0 {
		goto m
	}
n:
	if l2 != 0 {
		goto o
	}
p:
	z = Fn12222(m, v, l1, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 < z {
		goto q
	}
	if z < 0 {
		goto d
	}
	if d == 0 {
		goto g
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if S&4 == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	l = 0
	T = Fn12533(m, d, l, 526, 2, l1, l, l, l, 9323776, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	Fn12546(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	g = e
c:
	m.G0 = k + 16
	if g == 0 {
		goto r
	}
s:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if al == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if am == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+44))
	if ao == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = ap & 1
	goto b
j:
	r = 48
	goto f
e:
	if d != 0 {
		goto t
	}
	n = 0
	Fn12202(m, n, n, n, 23, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
h:
	if f == 0 {
		g = e
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B != 0 {
		goto u
	}
v:
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C != 0 {
		goto w
	}
x:
	D = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if D != 0 {
		goto y
	}
z:
	aj = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[aj].(func(*base.Module, int32))(m, f)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	g = e
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if t != 0 {
		goto A
	}
	u = 0
B:
	p = Fn12219(m, 0, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = p
	if p == 0 {
		f = o
		goto e
	}
	v = p
	goto l
A:
	J = *(*int32)(unsafe.Add(a, uint32(t)+80))
	u = J
	goto B
d:
	f = b
	goto e
m:
	x = Fn12622(m, l3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	if x == 0 {
		goto d
	}
	goto n
o:
	y = Fn12622(m, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	if y == 0 {
		goto d
	}
	goto p
q:
	g = b
	goto c
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if W&2 != 0 {
		goto C
	}
	A = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12202(m, A, Z, aa, 23, A)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
C:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn12324(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
u:
	ad = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[ad].(func(*base.Module, int32))(m, B)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto v
w:
	af = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[af].(func(*base.Module, int32))(m, C)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto x
y:
	ah = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[ah].(func(*base.Module, int32))(m, D)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto z
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	goto s
}
func Fn12676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, e, B, u, Y, C, Z, f, b, k, n, o, aa, ab, ac, g int32
	var v, ad, ae, p, af, w, D, E, F, G, ag, ah, ai, H, aj, I int32
	var J, c, h, x, y, d, K, ak, al, L, am, N, an, i, O, q int32
	var ao, ap, aq, j, z, ar, as, r, at, A, P, Q, R, S, au, av int32
	var aw, ax, T, ay, az, U, V, s, l, t int32
	var W int64
	_ = ah
	X = m.G0
	e = X - 128
	m.G0 = e
	if l2 != 0 {
		goto k
	}
	B = 32
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+20))
	C = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(u)+52))
	f = C
	b = 0
	k = Y - C
	n = Z & 64
m:
	if n != 0 {
		goto n
	}
	if 31 < uint32(k) {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o)+52)))
	if aa&64 != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if f-ab < 501 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if 499 < ac-f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = ad - ae
	if uint32(p) < 81 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = Fn12136(m, af, p-80)
	a = m.M
	if w != 0 {
		goto p
	}
	G = p
q:
	ag = *(*int32)(unsafe.Add(a, uint32(v)+16))
	Fn12148(m, ag, g, G)
	a = m.M
a:
	ah = Fn12331(m, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	aj = *(*int32)(unsafe.Add(a, uint32(H)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = aj - I
	c = I
	h = J
	x = base.B2i32(k == J)
g:
	if h == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = base.I32_extend8_s(y)
	if b != 0 {
		goto r
	}
	if d != 0 {
		goto s
	}
t:
	K = e + 16 + b
	ak = 49135
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(ak)
	al = 189
	*(*uint8)(unsafe.Add(a, uint32(K+2))) = uint8(al)
u:
	s = b + 3
e:
	l = 1
	t = s
f:
	f = c + l
	b = t
	k = h - l
	n = x
	goto m
k:
	B = 61
	goto l
n:
	c = f
	h = k
	x = n
	goto g
o:
	c = f
	h = k
	x = n
	goto g
p:
	D = *(*int32)(unsafe.Add(a, uint32(g)+36))
	E = D + w
	if uint32(E) < uint32(D) {
		goto v
	}
	F = E
w:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = F
	G = p - w
	goto q
v:
	F = -1
	goto w
b:
	return
h:
	if uint32((d-65)&255) < 26 {
		goto x
	}
	U = d
y:
	*(*uint8)(unsafe.Add(a, uint32(e+16+b))) = uint8(U)
	V = 1
	l = V
	t = b + V
	goto f
z:
	if 99 < b {
		s = b
		goto e
	}
	goto h
i:
	T = e + 16 + b
	ay = 49135
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(ay)
	az = 189
	*(*uint8)(unsafe.Add(a, uint32(T+2))) = uint8(az)
	goto u
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = c
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(q)+52)))
	if ao&64 != 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if c-ap < 501 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if 499 < aq-c {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j)+16))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = ar - as
	if uint32(r) < 81 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)+16))
	A = Fn12136(m, at, r-80)
	a = m.M
	if A != 0 {
		goto A
	}
	S = r
B:
	au = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Fn12148(m, au, j, S)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	Fn12160(m, e+8, av, e+16, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	if uint64(W) <= 4294967295 {
		goto C
	}
D:
	m.G0 = e + 128
	return
j:
	O = i + b
	if 100 < O {
		l = i
		t = b
		goto f
	}
	if i != 0 {
		goto E
	}
F:
	l = i
	t = O
	goto f
G:
	N = Fn12689(m, l1, c, h)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if N <= 0 {
		goto i
	}
	i = N
	goto j
H:
	if 0 <= d {
		goto z
	}
	L = Fn12689(m, l1, c, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if 0 < L {
		i = L
		goto j
	}
	if 97 < b {
		s = b
		goto e
	}
	goto i
s:
	if d < 0 {
		goto G
	}
	goto h
r:
	switch y - 47 {
	case 0, 15:
		goto c
	default:
	}
	if d == 32 {
		goto c
	}
	if y == B {
		goto c
	}
	if d != 11 {
		goto I
	}
J:
	if d != 0 {
		goto H
	}
	if b <= 97 {
		goto t
	}
	s = b
	goto e
I:
	if uint32((d-9)&255) < 5 {
		goto c
	}
	goto J
E:
	base.MemoryCopy(m, e+16+b, c, i)
	goto F
A:
	P = *(*int32)(unsafe.Add(a, uint32(j)+36))
	Q = P + A
	if uint32(Q) < uint32(P) {
		goto K
	}
	R = Q
L:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = R
	S = r - A
	goto B
K:
	R = -1
	goto L
C:
	Fn12324(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	goto D
x:
	U = d | 32
	goto y
}
func Fn12772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, k, V, r, W, s, X, l, Y, b, t, u, c, Z, aa, ab int32
	var v, w, x, ac, ad, h, i, j, ae, y, af, z, ag, A, B, C int32
	var g, D, ah, E, F, e, G, H, I, n, o, J, ai, K, L, p int32
	var N, d, aj, f, O, ak, P, Q, al, am, an, R, ao, S, ap, aq int32
	var ar, T, U int32
	var as int64
	q = 0
	if l0 != 0 {
		goto g
	}
	U = -1
h:
	return U
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	k = l3 | 65536
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = k
	V = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if V != 0 {
		goto i
	}
	r = Fn12132(m, 50)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = r
	if r == 0 {
		return -1
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s != 0 {
		b = s
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[76]))
	l = m.T0[X].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 0 {
		b = l
		goto d
	}
	return -1
a:
	return 0
d:
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8813
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8814
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8796
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8795
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8803
	*(*int32)(unsafe.Add(a, uint32(b))) = 8781
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8801
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8786
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8785
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8784
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8782
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8790
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8789
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8787
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8802
	t = 8798
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8797
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8794
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8793
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8792
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8788
	u = 8779
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8778
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8800
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 8799
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	as = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 8857
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 8858
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = as
	Z = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if Z == -554844497 {
		goto k
	}
	v = q
	w = q
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = w
	x = 8861
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 8862
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ad
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+296))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if j != 0 {
		goto m
	}
	if i == 0 {
		goto n
	}
	B = h
	C = i
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = C
	g = B
c:
	*(*int32)(unsafe.Add(a, uint32(g)+436)) = 5
	*(*int32)(unsafe.Add(a, uint32(g)+364)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = l0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if D != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	E = 1024
	F = l3 & E
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = int32(uint32(F) >> 10)
	if F != 0 {
		goto r
	}
	e = k
s:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if G == 0 {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if H <= 0 {
		goto e
	}
	I = H
	n = G
u:
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = o
	J = *(*int32)(unsafe.Add(a, uint32(n+o<<2)))
	if J != 0 {
		goto v
	}
	p = o
	N = n
w:
	if 0 < p {
		I = p
		n = N
		goto u
	}
e:
	if e&16 != 0 {
		goto x
	}
y:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aj != 0 {
		goto z
	}
	f = 1
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = e & f
	O = int32(uint32(e) >> (uint(f) % 32))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O & f
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = int32(uint32(e)>>7) & f
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = int32(uint32(e)>>4) & f
	ak = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = ak&8087648 | e&133921791
	P = 8
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = O&6 | int32(uint32(e)>>24)&P
	Q = e ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = int32(uint32(Q)>>12) & f
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = int32(uint32(Q)>>(uint(P)%32)) & f
f:
	if l2 != 0 {
		goto A
	}
B:
	if l1 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	R = *(*int32)(unsafe.Add(a, uint32(an)+36))
	if R == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		goto b
	}
	S = Fn12622(m, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+36))
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = S
	if S != 0 {
		goto b
	}
	return -1
k:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 8859
	ab = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 8860
	v = ab
	w = aa
	goto l
m:
	if i == 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+296)) = j
		g = h
		goto c
	}
	if i == j {
		g = h
		goto c
	}
	Fn12153(m, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	af = *(*int32)(unsafe.Add(a, uint32(y)+296))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = af
	g = y
	goto c
n:
	z = Fn12151(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+296)) = z
	B = A
	C = z
	goto o
p:
	Fn13147(m, D)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = 0
	goto q
r:
	e = k - E
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = 0
	goto e
v:
	Fn12721(m, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	*(*int32)(unsafe.Add(a, uint32(K+L<<2))) = 0
	p = L
	N = K
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	goto y
z:
	Fn12688(m, d, e)
	a = m.M
	goto f
A:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn12340(m, al, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto B
b:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	U = T
	goto h
}
func Fn13038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, aR, b, Y, f, aS, u, Z, v, w, aa, aT, ab, i, ac, ad int32
	var aU, aV, ae, af, aW, ag, aX, aY, aZ, a0, ah, a1, a2, x, a3, y int32
	var a4, ai, d, aj, z, ak, A, B, al, a5, am, j, C, an, D, E int32
	var ao, a6, ap, k, F, aq, G, H, ar, a7, as, l, I, at, J, K int32
	var au, a8, av, n, L, aw, N, O, ax, a9, ay, o, ba, az, aA, h int32
	var bb, P, aB, Q, R, aC, bc, aD, p, aE, bd, be, q, bf, bg, bh int32
	var bi, bj, c, bk, S, aF, T, U, aG, bl, aH, r, bm, V, aI, W int32
	var X, aJ, bn, aK, s, bo, bp, aL, t, aM, bq, br, aN, aO, bs, aP int32
	var bt, bu, aQ, g int32
	_, _, _, _ = aU, a1, bd, bq
	e = 0
	aR = m.G0
	b = aR - 48
	m.G0 = b
	if l2 == e {
		g = e
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if Y != 0 {
		goto p
	}
q:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad
	aU = Fn12938(m, b+44, ad, l2)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	ae = 8770851
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	Fn12946(m, l0, l2, 3036, 2, af, ae, 0, 9340861, b)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag == 0 {
		g = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[aX].(func(*base.Module, int32))(m, ag)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	g = e
b:
	m.G0 = b + 48
	return g
r:
	aZ = Fn12962(m, l0, l1, f, b+36, b+40)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ != 0 {
		g = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a1 = Fn13046(m, l0, l2, f, ah)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	x = Fn13042(m, l0, l2, -1, 8608546)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	y = Fn13043(m, l0, l2, 0, 1073741824, 9239809)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if ai == 0 {
		goto d
	}
	d = ai
s:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if aj == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aw = 9001877
	if L == aw {
		goto u
	}
	if L == 0 {
		goto v
	}
	N = L
	O = aw
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ax != a9 {
		goto x
	}
	ay = 1
	if ax != 0 {
		N = N + ay
		O = O + ay
		goto w
	}
	o = 1
e:
	if o == 0 {
		goto c
	}
y:
	Fn12953(m, l0, d)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
c:
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if az != 0 {
		d = az
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	if aA == 0 {
		goto d
	}
	h = aA
z:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if bb == 0 {
		goto A
	}
B:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aE != 0 {
		h = aE
		goto z
	}
d:
	q = Fn13045(m, l0, l2, x, y)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	if q == 0 {
		g = e
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bh = Fn13047(m, l0, 17, bg, ah)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bh
	Fn13044(m, l0, l2, x, y)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if c == 0 {
		goto f
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bk == 0 {
		t = c
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = 8656946
	if S == aF {
		goto C
	}
	if S == 0 {
		goto D
	}
	T = S
	U = aF
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aG != bl {
		goto F
	}
	aH = 1
	if aG != 0 {
		T = T + aH
		U = U + aH
		goto E
	}
	r = 1
h:
	if r == 0 {
		t = c
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	V = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	aI = 9001877
	if V == aI {
		goto G
	}
	if V == 0 {
		goto H
	}
	W = V
	X = aI
I:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if aJ != bn {
		goto J
	}
	aK = 1
	if aJ != 0 {
		W = W + aK
		X = X + aK
		goto I
	}
	s = 1
i:
	if s == 0 {
		t = c
		goto g
	}
	bo = Fn12952(m, l0, c, 1)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bo
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aL == 0 {
		goto f
	}
	t = aL
g:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aM
	bq = Fn12938(m, b+44, aM, l2)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aN = 9246627
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO
	Fn12946(m, l0, t, 3033, 2, aO, aN, 0, 9339512, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aP == 0 {
		goto f
	}
	bt = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[bt].(func(*base.Module, int32))(m, aP)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
f:
	if x|y != 0 {
		goto K
	}
	aQ = 0
L:
	g = aQ
	goto b
p:
	f = Y
M:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if aS == 0 {
		goto N
	}
O:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if ac != 0 {
		f = ac
		goto M
	}
	goto q
N:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = 8770851
	if u == Z {
		goto P
	}
	if u == 0 {
		goto Q
	}
	v = u
	w = Z
R:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aa != aT {
		goto S
	}
	ab = 1
	if aa != 0 {
		v = v + ab
		w = w + ab
		goto R
	}
	i = 1
j:
	if i != 0 {
		goto r
	}
	goto O
P:
	i = 1
	goto j
Q:
	i = 0
	goto j
S:
	i = 0
	goto j
a:
	return 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = 8770851
	if z == ak {
		goto T
	}
	if z == 0 {
		goto U
	}
	A = z
	B = ak
V:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if al != a5 {
		goto W
	}
	am = 1
	if al != 0 {
		A = A + am
		B = B + am
		goto V
	}
	j = 1
k:
	if j != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = 8893217
	if C == an {
		goto X
	}
	if C == 0 {
		goto Y
	}
	D = C
	E = an
Z:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao != a6 {
		goto aa
	}
	ap = 1
	if ao != 0 {
		D = D + ap
		E = E + ap
		goto Z
	}
	k = 1
l:
	if k != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = 8514425
	if F == aq {
		goto ab
	}
	if F == 0 {
		goto ac
	}
	G = F
	H = aq
ad:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ar != a7 {
		goto ae
	}
	as = 1
	if ar != 0 {
		G = G + as
		H = H + as
		goto ad
	}
	l = 1
m:
	if l != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = 8514415
	if I == at {
		goto af
	}
	if I == 0 {
		goto ag
	}
	J = I
	K = at
ah:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if au != a8 {
		goto ai
	}
	av = 1
	if au != 0 {
		J = J + av
		K = K + av
		goto ah
	}
	n = 1
n:
	if n == 0 {
		goto y
	}
	goto c
T:
	j = 1
	goto k
U:
	j = 0
	goto k
W:
	j = 0
	goto k
X:
	k = 1
	goto l
Y:
	k = 0
	goto l
aa:
	k = 0
	goto l
ab:
	l = 1
	goto m
ac:
	l = 0
	goto m
ae:
	l = 0
	goto m
af:
	n = 1
	goto n
ag:
	n = 0
	goto n
ai:
	n = 0
	goto n
u:
	o = 1
	goto e
v:
	o = 0
	goto e
x:
	o = 0
	goto e
aj:
	bd = Fn12948(m, l0, h)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto d
A:
	P = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = 8893217
	if P == aB {
		goto ak
	}
	if P == 0 {
		goto al
	}
	Q = P
	R = aB
am:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aC != bc {
		goto an
	}
	aD = 1
	if aC != 0 {
		Q = Q + aD
		R = R + aD
		goto am
	}
	p = 1
o:
	if p != 0 {
		goto aj
	}
	goto B
ak:
	p = 1
	goto o
al:
	p = 0
	goto o
an:
	p = 0
	goto o
C:
	r = 1
	goto h
D:
	r = 0
	goto h
F:
	r = 0
	goto h
G:
	s = 1
	goto i
H:
	s = 0
	goto i
J:
	s = 0
	goto i
K:
	aQ = q
	goto L
}
func Fn13158(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, ao, b, G, H, k, r, s, g, I, J, h, K, L, ap, N int32
	var O, t, c, u, aq, P, Q, R, S, v, T, U, l, d, n, o int32
	var ar, w, V, W, p, as, at, au, av, aw, ax, x, e, X, y, Y int32
	var Z, ay, az, aA, q, z, f, aa, A, ab, i, ac, ad, B, C, aB int32
	var ae, af, aC, aD, ag, ah, ai, aj, ak, aE, D, al, j, aF, aG int32
	var am, E, an, aH int64
	F = 0
	ao = m.G0
	b = ao - 1056
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if uint32(l1) < 2 {
		goto b
	}
	if uint32(l1) <= 63 {
		goto m
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = am
	E = base.I64_extend_i32_u(l1)
	an = base.I64_clz(E)
	p = base.B2i32(E<<(uint(an)%64)&288230376151711743 != am) + base.I32_wrap_i64(int64(uint64(E)>>(uint(58-an)%64)))
	as = Fn13159(m, l0, l1, b+1048, p, b+16, b+12, b+8)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		goto b
	}
	au = Fn13159(m, l0, l1, b+1048, p, b+16, b+12, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	aw = Fn13159(m, l0, l1, b+1048, p, b+16, b+12, b+8)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw == 0 {
		goto b
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x < 2 {
		goto o
	}
	e = x
p:
	if e != 2 {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(aA) < uint32(az) {
		j = e
		goto c
	}
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ak = ai + aj
	if uint32(ai) < uint32(aj) {
		goto s
	}
e:
	Fn13160(m, l0, b+16, 2, b+1048)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	j = 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	aF = Fn13159(m, l0, l1, b+1048, p, b+16, b+12, b+8)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if aF != 0 {
		goto n
	}
b:
	m.G0 = b + 1056
	return
m:
	G = 1
	if uint32(G) < uint32(l1) {
		goto t
	}
u:
	goto b
t:
	H = 4
	k = G
	r = -1
	s = H + l0 - H
v:
	g = k - 1
	I = 2
	J = *(*int32)(unsafe.Add(a, uint32(l0+g<<(uint(I)%32))))
	h = *(*int32)(unsafe.Add(a, uint32(l0+k<<(uint(I)%32))))
	K = Fn13157(m, J, h)
	a = m.M
	if K == -2 {
		goto f
	}
	if 0 <= K {
		goto f
	}
	L = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = Fn13157(m, h, ap)
	a = m.M
	if N == -2 {
		d = L
		goto d
	}
	if 0 < N {
		d = L
		goto d
	}
	O = Fn13157(m, h, J)
	a = m.M
	if O == -2 {
		goto g
	}
	if 0 <= O {
		goto g
	}
	d = g
d:
	n = s
	o = r
w:
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = ar
	if o == -1 {
		w = d
		goto h
	}
	if uint32(d) <= uint32(o) {
		n = n - 4
		o = o - 1
		goto w
	}
	w = d
h:
	*(*int32)(unsafe.Add(a, uint32(l0+w<<2))) = h
f:
	V = 1
	W = k + V
	if W != l1 {
		k = W
		r = r + V
		s = s + 4
		goto v
	}
	goto u
g:
	t = 0
	c = int32(uint32(g) >> 1)
	u = g
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+c<<2)))
	P = Fn13157(m, h, aq)
	a = m.M
	Q = 0
	if base.B2i32(P != -2)&base.B2i32(P <= Q) == Q {
		goto y
	}
	S = u - c
	if uint32(S) <= 1 {
		goto z
	}
	v = c
	T = u
	U = S
A:
	t = v
	c = int32(uint32(U)>>1) + v
	u = T
	goto x
i:
	if uint32(g) < uint32(l) {
		w = l
		goto h
	}
	d = l
	goto d
z:
	l = c + 1
	goto i
y:
	R = c - t
	if 2 <= uint32(R) {
		v = t
		T = c
		U = R
		goto A
	}
	l = c
	goto i
a:
	return
o:
	j = x
	goto c
B:
	j = al
	goto c
j:
	al = 1
	if al < D {
		e = D
		goto p
	}
	goto B
k:
	q = e - 1
	z = X
C:
	f = b + 16 + z
	aa = 4
	A = *(*int32)(unsafe.Add(a, uint32(f-aa)))
	ab = f - 12
	i = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = A + i
	ad = f - 20
	B = *(*int32)(unsafe.Add(a, uint32(ad)))
	C = q + 1
	if uint32(aa) <= uint32(C) {
		goto D
	}
	ae = 0
E:
	af = base.B2i32(uint32(B) <= uint32(ac)) | ae
	if base.B2i32(af == 0)&base.B2i32(uint32(A) < uint32(i)) != 0 {
		D = C
		goto j
	}
	if af == 0 {
		goto l
	}
	if uint32(i) <= uint32(A) {
		goto l
	}
	Fn13160(m, l0, b+16, q, b+1048)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = i + B
	aH = *(*int64)(unsafe.Add(a, uint32(f-8)))
	*(*int64)(unsafe.Add(a, uint32(f-16))) = aH
F:
	ag = 1
	ah = q - ag
	if ah != ag {
		q = ah
		z = z - 8
		goto C
	}
	goto r
q:
	X = e << 3
	y = X + (b + 16)
	Y = *(*int32)(unsafe.Add(a, uint32(y-12)))
	Z = *(*int32)(unsafe.Add(a, uint32(y-4)))
	if uint32(Y) <= uint32(Z) {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y-20)))
	if uint32(ay) <= uint32(Y+Z) {
		goto k
	}
	j = e
	goto c
D:
	aB = *(*int32)(unsafe.Add(a, uint32(f-28)))
	ae = base.B2i32(uint32(aB) <= uint32(i+B))
	goto E
l:
	Fn13160(m, l0, b+16, C, b+1048)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	goto F
s:
	if l1 != ak {
		D = 2
		goto j
	}
	goto e
	goto e
}
func Fn13199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, c, B, C, q, D, E, u, j, f, v, F, G, w, H int32
	var l, I, J, K, L, N, O, x, g, P, y, Q, R, b, S, n int32
	var T, U, V, h, W, X, Y, d, Z, o, aa, ab, ac, z, ad, r int32
	var p, ae, af, ag, e int32
	var i, k int64
	var A float64
	s = 0
	if l1 == s {
		e = s
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(t)+200))
	if c == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch B - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
d:
	z = Fn13182(m, l1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if z != 0 {
		e = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	r = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p == r {
		e = r
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)+132))
	af = *(*int32)(unsafe.Add(a, uint32(p)+128))
	Fn12202(m, ae, 0, af, 12, p+136)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	e = r
b:
	return e
g:
	A = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h != 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[76]))
	d = m.T0[Y].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		e = 0
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)+132))
	ab = *(*int32)(unsafe.Add(a, uint32(o)+128))
	Fn12202(m, aa, 0, ab, 12, o+136)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, _consts[76]))
	b = m.T0[R].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		e = 0
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+132))
	U = *(*int32)(unsafe.Add(a, uint32(n)+128))
	Fn12202(m, T, 0, U, 12, n+136)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return 0
h:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = Fn13194(m, l0, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return N
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn13176(m, 0, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if q == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(u)+200))
	if j == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	v = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	F = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G - v
	return f
a:
	return 0
m:
	Fn13161(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
c:
	w = Fn13178(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w != 0 {
		e = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+132))
	J = *(*int32)(unsafe.Add(a, uint32(l)+128))
	Fn12202(m, I, 0, J, 12, l+136)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
n:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	P = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = base.B2i32(x != y)
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q - 1
	return g
l:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(x != 0)
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	return b
i:
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	W = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X - 1
	return h
j:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	return d
}
func Fn13444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, W, d, X, Y, Z, aa, z, ab, ac, ad, f, ae, af, ag, ah int32
	var A, ai, aj, ak, B, al, am, an, C, p, D, g, q, r, s, h int32
	var ao, ap, aq, e, ar, as, at, au, av, aw, ax, ay, az, E, i, F int32
	var j, k, aA, aB, aC, G, H, I, J, K, L, l, aD, aE, aF, N int32
	var O, P, Q, R, S, t, aG, n, o, aH, T, u, v, aI, aJ, U int32
	var aK, aL, aM, aN, aO, aP, aQ, w, aR, V, aS, aT, aU, aV, aW, aX int32
	var aY, x, aZ, a0, a1, y, a2, b int32
	c = 0
	W = m.G0
	d = W - 16
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if X != 0 {
		f = c
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+116))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+40)))
	if aa&8 != 0 {
		f = c
		goto c
	}
	z = 0
	ab = Fn13422(m, l0, 9, z, 769, z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = c
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+2020))
	f = base.B2i32(ad < 770)
c:
	ae = Fn13647(m, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae == 0 {
		goto h
	}
	if l1 == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2016))
	if l1 == 0 {
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = an
k:
	if C <= 0 {
		goto l
	}
	if f != 0 {
		goto m
	}
	p = 65534
n:
	if am&128 != 0 {
		goto o
	}
	D = p
p:
	g = 1
	q = c
	r = c
q:
	s = g - 1
	h = 0
	if l1 == h {
		e = h
		goto d
	}
	if s < 0 {
		e = h
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao <= s {
		e = h
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+s<<2)))
	e = aq
d:
	ar = Fn13649(m, l0, e, 65537, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(at)+96))
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, e, l2, d+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto s
	}
	if q != 0 {
		t = 1
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+116))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+40))
	E = e + az&8
	i = *(*int32)(unsafe.Add(a, uint32(E)+32))
	F = 0
	j = *(*int32)(unsafe.Add(a, uint32(E)+36))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if j != k {
		goto t
	}
	K = F
u:
	L = K
v:
	if L < 0 {
		t = F
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if i != l {
		goto w
	}
	R = 0
x:
	S = R
y:
	t = base.B2i32(S <= 0)
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	n = t
	o = aG + r
z:
	if l1 == 0 {
		goto A
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = aH
B:
	if g < T {
		goto C
	}
D:
	if n != 0 {
		goto E
	}
	u = 8669855
F:
	if o == 0 {
		v = u
		goto f
	}
	if n != 0 {
		goto G
	}
	v = u
f:
	Fn14959(m)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	Fn14960(m, 8982751, 2299, 8539492)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	U = 0
	Fn13931(m, l0, 80, 181, v, U)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	b = U
b:
	m.G0 = d + 16
	return b
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8982751, 2238, 8539492)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	A = 0
	Fn13931(m, l0, 80, 191, A, A)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	b = c
	goto b
i:
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8982751, 2243, 8539492)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	Fn13931(m, l0, 80, 786691, B, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	b = c
	goto b
s:
	Fn14959(m)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	Fn14960(m, 8982751, 2277, 8539492)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	y = 0
	Fn13931(m, l0, 80, 786691, y, y)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	b = y
	goto b
G:
	if f == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+96))
	aN = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, 23313148, l2, d+12)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if aN != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	Fn14960(m, 8982751, 2310, 8539492)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	w = 0
	Fn13931(m, l0, 80, 786691, w, w)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	b = w
	goto b
j:
	C = -1
	goto k
l:
	v = 8669855
	goto f
m:
	p = 65532
	goto n
o:
	D = p - 2
	goto p
r:
	n = q
	o = r
	goto z
t:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+116))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+40)))
	if aC&8 == 0 {
		goto H
	}
	if j == 256 {
		goto I
	}
	H = j
J:
	if k == 256 {
		goto K
	}
	I = k
L:
	if I < H {
		goto M
	}
	J = 1
N:
	K = J
	goto u
H:
	if j < k {
		goto O
	}
	G = 1
P:
	L = G
	goto v
O:
	G = -1
	goto P
I:
	H = 65280
	goto J
K:
	I = 65280
	goto L
M:
	J = -1
	goto N
w:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+116))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+40)))
	if aF&8 == 0 {
		goto Q
	}
	if i == 256 {
		goto R
	}
	O = i
S:
	if l == 256 {
		goto T
	}
	P = l
U:
	if P < O {
		goto V
	}
	Q = 1
W:
	R = Q
	goto x
Q:
	if i < l {
		goto X
	}
	N = 1
Y:
	S = N
	goto y
X:
	N = -1
	goto Y
R:
	O = 65280
	goto S
T:
	P = 65280
	goto U
V:
	Q = -1
	goto W
A:
	T = -1
	goto B
C:
	if uint32(o) < uint32(D) {
		g = g + 1
		q = n
		r = o
		goto q
	}
	goto D
E:
	u = 0
	goto F
g:
	V = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2016)))
	if aS&128 == 0 {
		b = V
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+96))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, 23313212, l2, d+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV != 0 {
		b = V
		goto b
	}
	Fn14959(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	Fn14960(m, 8982751, 2319, 8539492)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	x = 0
	Fn13931(m, l0, 80, 786691, x, x)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	b = x
	goto b
}
func Fn14789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, l, H, I, J, n, K, L, N, O, o, P, Q, R, S int32
	var T, U, p, q, d, V, r, f, s, g, W, X, t, u, Y, Z int32
	var aa, c, v, h, ab, ac, w, x, ad, ae, y, z, A, B, af, ag int32
	var ah, ai, C, aj, ak, al, am, an, ao, ap, aq, ar, D, as, at, au int32
	var i, av, e, aw, ax, E, j, ay, az, aA, aB, k, b, aC int32
	var aD int64
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if H == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != l {
		goto h
	}
	if l0 == l1 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if S == 6 {
		goto j
	}
k:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = q
	switch q {
	case 0:
		r = p
		goto c
	default:
	case 6:
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if s != 0 {
		goto n
	}
	Fn14405(m, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v != 0 {
		goto p
	}
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ai&2 == 0 {
		goto t
	}
u:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = aD
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ar
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if as != 0 {
		goto v
	}
	Fn15841(m, D, 8987316, 263)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E
	j = E
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	k = aA
e:
	b = k
b:
	aC = m.G0
	m.G0 = aC + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8987316, 165, 8400675)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 16, 786689, n, n)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = 0
		goto b
	}
a:
	return 0
h:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8987316, 169, 8400675)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 16, 101, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	b = 0
	goto b
i:
	b = 1
	goto b
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn14820(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = r
	goto m
l:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	if d != 0 {
		goto w
	}
x:
	r = d
	goto c
w:
	V = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V + 1
	goto x
n:
	if f == 0 {
		goto y
	}
	t = f
	u = s
z:
	Y = Fn14407(m, t, u)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto o
	}
	b = 0
	goto b
y:
	g = Fn14404(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g
	if g != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(l1)+92))
		t = g
		u = X
		goto z
	}
	b = 0
	goto b
p:
	if c == 0 {
		goto A
	}
	w = c
	x = v
B:
	ad = Fn14791(m, w, x)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto s
	}
	b = 0
	goto b
A:
	h = Fn14790(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	if h != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		w = h
		x = ac
		goto B
	}
	b = 0
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if z == 0 {
		goto C
	}
	B = z
D:
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
E:
	Fn15843(m, c, 24, 8987316, 793)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto r
C:
	A = *(*int32)(unsafe.Add(a, uint32(y)+48))
	if A == 0 {
		goto E
	}
	B = A
	goto D
t:
	C = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = Fn14344(m, aj, ak)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		k = C
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = Fn14344(m, an, ao)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap == 0 {
		k = C
		goto e
	}
	goto u
v:
	Fn15841(m, D, 8987316, 256)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	i = Fn15838(m, au, 8987316, 257)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = i
	if i == 0 {
		goto F
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if e == 0 {
		j = e
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	base.MemoryCopy(m, i, aw, e)
	j = e
	goto d
F:
	b = 0
	goto b
}
func Fn14828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bd, c, be, bf, b, bg, bh, bi, ah, bj, v, bk, bl, ai, bm int32
	var i, bn, w, aj, bo, bp, bq, br, x, bs, bt, ak, bu, bv, bw, bx int32
	var by, al, bz, am, d, bA, bB, bC, an, bD, bE, bF, bG, bH, ao, bI int32
	var bJ, bK, bL, bM, ap, bN, bO, bP, j, y, z, A, bQ, aq, bR, B int32
	var p, ar, as, at, C, au, av, D, E, aw, ax, F, G, ay, H, I int32
	var az, J, K, aA, aB, aC, aD, aE, aF, aG, aH, bS, L, aI, aJ, N int32
	var aK, O, P, aL, Q, R, aM, S, T, aN, aO, U, q, bT, bU, V int32
	var bV, k, bW, aP, aQ, aR, aS, W, l, aT, aU, aV, bX, aW, X, n int32
	var Y, aX, aY, bY, bZ, aZ, a0, a1, a2, a3, r, b0, b1, Z, b2, o int32
	var a4, e, f, g, h, b3, b4, a5, b5, a6, aa, b6, s, a7, t, ab int32
	var ac, a8, a9, b7, b8, ad, ae, af, ba, b9, ca, ag, cb, cc, bb, bc int32
	var cd, ce int32
	u = 0
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	c = Fn14312(m, bd)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	if c == 0 {
		goto e
	}
	Fn14317(m, c)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	b = Fn14319(m, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	if b == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if v == 0 {
		goto m
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if bn&4096 == 0 {
		am = v
		goto f
	}
	w = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aj == w {
		x = w
		goto g
	}
	bo = Fn14344(m, b, aj)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if bo == 0 {
		x = w
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	x = base.B2i32(base.B2i32(br == 0) == 0)
g:
	if x == 0 {
		goto n
	}
	bv = Fn14413(m, b, b, v, c)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	if bv != 0 {
		am = b
		goto f
	}
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8980797, 88, 8407175)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	al = 0
	Fn14961(m, 16, 524291, al, al)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	o = b
c:
	a4 = 0
	e = a4
	f = a4
	g = o
	h = u
b:
	Fn14346(m, g)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	Fn14788(m, f)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
h:
	Fn14316(m, c)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	Fn15841(m, e, 8980797, 145)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	return h
e:
	o = 0
	goto c
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	Fn14960(m, 8980797, 66, 8407175)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	ah = 0
	Fn14961(m, 16, 524291, ah, ah)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	goto e
m:
	Fn14959(m)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	Fn14960(m, 8980797, 72, 8407175)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	ai = 0
	Fn14961(m, 16, 125, ai, ai)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	o = b
	goto c
f:
	d = Fn14790(m, i)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	bE = Fn14812(m, i, d, 0, l2, am, c)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	if bE == 0 {
		goto q
	}
	bJ = Fn14807(m, i, d, b, 0, c)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if bJ == 0 {
		goto r
	}
	bO = Fn14801(m, i)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	j = base.I32_div_s(bO+7, int32(8))
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = z - 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bQ&4 != 0 {
		goto s
	}
	if z == 0 {
		goto t
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(bS+A<<2)))
	aI = 0
	aJ = 16
	N = int32(uint32(L) >> (uint(aJ) % 32))
	if N != 0 {
		goto u
	}
	aK = aI
v:
	if N != 0 {
		goto w
	}
	O = L
x:
	P = int32(uint32(O) >> 8)
	if P != 0 {
		goto y
	}
	aL = 0
z:
	if P != 0 {
		goto A
	}
	Q = O
B:
	R = int32(uint32(Q) >> 4)
	if R != 0 {
		goto C
	}
	aM = 0
D:
	if R != 0 {
		goto E
	}
	S = Q
F:
	T = int32(uint32(S) >> 2)
	if T != 0 {
		goto G
	}
	aN = 0
H:
	if T != 0 {
		goto I
	}
	aO = S
J:
	U = A<<5 | base.B2i32(L != aI) | aK | aL | aM | aN + base.B2i32(1 < uint32(aO))
i:
	q = base.I32_div_s(U+7, int32(8))
	if uint32(j) < uint32(q) {
		goto K
	}
	k = Fn15838(m, j, 8980797, 124)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	if k == 0 {
		goto L
	}
	aQ = j - q
	if aQ != 0 {
		goto M
	}
N:
	aR = k + j - q
	aS = 0
	W = Fn14336(m, b)
	a = m.M
	l = base.I32_div_s(W+7, int32(8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == aS {
		goto O
	}
	if uint32(W+14) < 15 {
		goto P
	}
	aU = 1
	aV = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = 2
	X = aV - bX<<(uint(aW)%32)
	n = aV
	Y = l
	aX = aS
Q:
	aY = 31
	bY = *(*int32)(unsafe.Add(a, uint32(b)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+n&-4)))
	aZ = 255
	a0 = X >> (uint(aY) % 32) & int32(uint32(bZ)>>(uint(n<<3)%32)) & aZ
	a1 = a0 + aX
	*(*uint8)(unsafe.Add(a, uint32(Y+(aR-aU)))) = uint8(a1)
	a2 = 1
	a3 = Y - a2
	if a3 != 0 {
		X = X + a2
		n = int32(uint32(n+(aU-aT<<(uint(aW)%32)))>>(uint(aY)%32)) + n
		Y = a3
		aX = base.B2i32(uint32(a1&aZ) < uint32(a0))
		goto Q
	}
R:
	r = l
d:
	if r != q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	e = 0
	f = d
	g = b
	h = 1
	goto b
n:
	Fn14959(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn14960(m, 8980797, 84, 8407175)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ak = 0
	Fn14961(m, 16, 524304, ak, ak)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	o = b
	goto c
p:
	Fn14959(m)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	Fn14960(m, 8980797, 95, 8407175)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	an = 0
	Fn14961(m, 16, 524304, an, an)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	o = b
	goto c
q:
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8980797, 100, 8407175)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	ao = 0
	Fn14961(m, 16, 155, ao, ao)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	e = 0
	f = d
	g = b
	h = u
	goto b
r:
	Fn14959(m)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	Fn14960(m, 8980797, 110, 8407175)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	ap = 0
	Fn14961(m, 16, 155, ap, ap)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	e = 0
	f = d
	g = b
	h = u
	goto b
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < aq {
		goto T
	}
	aG = y
U:
	if z != 0 {
		goto V
	}
	aH = 0
W:
	U = aH
	goto i
T:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	B = bR
	p = A
	ar = y
	as = aq
	at = y
X:
	if p != 0 {
		goto Y
	}
	C = -1
Z:
	au = 0
	av = 16
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	E = int32(uint32(D) >> (uint(av) % 32))
	if E != 0 {
		goto aa
	}
	aw = au
ab:
	ax = 0
	if E != 0 {
		goto ac
	}
	F = D
ad:
	G = int32(uint32(F) >> 8)
	if G != 0 {
		goto ae
	}
	ay = ax
af:
	if G != 0 {
		goto ag
	}
	H = F
ah:
	I = int32(uint32(H) >> 4)
	if I != 0 {
		goto ai
	}
	az = 0
aj:
	if I != 0 {
		goto ak
	}
	J = H
al:
	K = int32(uint32(J) >> 2)
	if K != 0 {
		goto am
	}
	aA = 0
an:
	if K != 0 {
		goto ao
	}
	aB = J
ap:
	if p != 0 {
		goto aq
	}
	aC = aw | base.B2i32(D != ax) | ay | az | aA + base.B2i32(1 < uint32(aB))
ar:
	aD = (C^-1)&32 + ar + aC
	aE = 1
	aF = as - aE
	if aF != 0 {
		B = B + 4
		p = p - aE
		ar = aD
		as = aF
		at = C
		goto X
	}
	aG = aD
	goto U
Y:
	C = at
	goto Z
aa:
	aw = av
	goto ab
ac:
	F = E
	goto ad
ae:
	ay = 8
	goto af
ag:
	H = G
	goto ah
ai:
	az = 4
	goto aj
ak:
	J = I
	goto al
am:
	aA = 2
	goto an
ao:
	aB = K
	goto ap
aq:
	aC = au
	goto ar
V:
	aH = aG
	goto W
t:
	U = 0
	goto i
u:
	aK = aJ
	goto v
w:
	O = N
	goto x
y:
	aL = 8
	goto z
A:
	Q = P
	goto B
C:
	aM = 4
	goto D
E:
	S = R
	goto F
G:
	aN = 2
	goto H
I:
	aO = T
	goto J
K:
	Fn14959(m)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	Fn14960(m, 8980797, 121, 8407175)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	V = 0
	Fn14961(m, 16, 786691, V, V)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = 0
	f = d
	g = b
	h = V
	goto b
L:
	aP = 0
	e = aP
	f = d
	g = b
	h = aP
	goto b
M:
	base.MemoryFill(m, k, int32(0), aQ)
	goto N
O:
	if uint32(W+14) < 15 {
		goto as
	}
	if l == 0 {
		goto R
	}
	base.MemoryFill(m, aR, int32(0), l)
	r = l
	goto d
as:
	r = 0
	goto d
P:
	r = 0
	goto d
S:
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8980797, 129, 8407175)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	Z = 0
	Fn14961(m, 16, 524291, Z, Z)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	e = k
	f = d
	g = b
	h = Z
	goto b
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a5 != 0 {
		goto at
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = a6
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b6+a6<<2)))
	if uint32(aa) <= uint32(s) {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = aa - s
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7 - t
	ab = 1
	ac = (a7 - ab) & 15
	if t&ab == 0 {
		ad = t
		ae = ac
		goto k
	}
	a8 = 1
	a9 = t - a8
	if ac != 0 {
		ad = a9
		ae = ac - a8
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b8
	ad = a9
	ae = 15
k:
	if aa == s+ab {
		goto j
	}
	af = ae
	ba = ad
au:
	if af == 0 {
		goto av
	}
	ag = af - 1
aw:
	if ag != 0 {
		goto ax
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cc
	bb = 15
ay:
	bc = ba - 2
	if bc != 0 {
		af = bb
		ba = bc
		goto au
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = s
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = a5 - 1
	goto h
av:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ca
	ag = 15
	goto aw
ax:
	bb = ag - 1
	goto ay
}
func Fn14914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, s, g, b, t, h, u, i, j, v, w, x, y, z, A int32
	var B, k, C, l, n, D, E, F, G, H, I, J, c, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, f, af, ag, o, p, ah, ai, aj, ak, al, am, an, ao, ap, q int32
	var aq, ar, as, at, e int32
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == d {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	g = s
f:
	b = Fn15839(m, 60, 8982417, 42)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		e = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	h = Fn15767(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if h == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn16247(m, g, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	if k == 0 {
		goto h
	}
	c = r
i:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	switch K {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	case 5:
		goto o
	case 6:
		goto p
	default:
	case 10:
		goto q
	case 11:
		goto r
	case 20:
		goto s
	}
b:
	c = c + 8
	goto i
e:
	g = 0
	goto f
c:
	return e
a:
	return 0
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i - j
	if j < i {
		e = d
		goto c
	}
	Fn15841(m, 0, 8982417, 70)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16256(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15975(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15841(m, b, 8982417, 74)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l - n
	if n < l {
		e = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, D, 8982417, 70)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16256(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15975(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15841(m, b, 8982417, 74)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return 0
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(ae == f)^base.B2i32(af == f) == f {
		goto t
	}
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o - p
	if o <= p {
		goto v
	}
w:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8982417, 280, 8695538)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 60, 786696, q, q)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	return 0
s:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	goto b
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	goto b
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	goto b
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	goto b
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = N
	goto b
x:
	if l2 == 0 {
		goto d
	}
	ar = Fn15978(m, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		goto d
	}
	Fn14913(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	return 0
t:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ag != 0 {
		goto x
	}
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, ah, 8982417, 70)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn16256(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15975(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15841(m, b, 8982417, 74)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto w
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	e = b
	goto c
}
func Fn15803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var k, cU, b, am, an, ao, cV, a8, cW, ap, E, a9, ba, bb, aq, bc int32
	var bd, ar, as, be, bf, at, au, bg, av, aw, bh, ax, ay, bi, bj, bk int32
	var bl, bm, bn, bo, bp, cX, az, bq, br, aA, bs, aB, aC, bt, aD, aE int32
	var bu, aF, aG, bv, bw, n, e, bx, q, cY, aH, aI, by, cZ, bz, d int32
	var c0, c1, c2, bA, c3, c4, bB, bC, aJ, F, c5, r, bD, bE, bF, c6 int32
	var c7, aK, aL, bG, bH, bI, bJ, bK, G, H, c8, c9, da, db, bL, dc int32
	var bM, dd, g, de, df, s, bN, dg, bO, I, t, bP, dh, bQ, di, h int32
	var u, dj, v, dk, aM, dl, dm, dn, do, J, dp, dq, bR, K, bS, dr int32
	var ds, dt, L, du, bT, dv, bU, dw, bV, dx, dy, aN, dz, i, dA, N int32
	var aO, dB, O, bW, aP, bX, bY, P, aQ, bZ, dC, Q, b0, dD, R, aR int32
	var b1, b2, b3, dE, S, w, b4, dF, j, dG, T, aS, dH, U, b5, aT int32
	var b6, b7, V, aU, b8, dI, W, b9, dJ, X, aV, ca, cb, cc, dK, Y int32
	var x, aW, dL, c, cd, ce, Z, aa, dM, dN, o, p, f, aX, cf, aY int32
	var cg, y, z, ch, ci, aZ, cj, ck, a0, cl, cm, cn, co, cp, ab, dO int32
	var cq, a1, cr, a2, cs, a3, ct, cu, cv, cw, cx, ac, cy, dP, ad, cz int32
	var cA, a4, a5, ae, cB, cC, dQ, af, cD, cE, dR, ag, cF, cG, cH, cI int32
	var A, cJ, dS, ah, cK, a6, a7, ai, cL, cM, dT, aj, cN, cO, dU, ak int32
	var cP, cQ, cR, l, cS, dV, dW, B, C, D, dX, dY, al int32
	var dZ, d0, d1, d2, d3, d4, cT, d5, d6 int64
	k = 0
	cU = m.G0
	b = cU - 144
	m.G0 = b
	if l0 == k {
		al = k
		goto h
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = an - 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if cV&4 != 0 {
		goto q
	}
	if an == 0 {
		goto r
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(cX+ao<<2)))
	bq = 0
	br = 16
	aA = int32(uint32(az) >> (uint(br) % 32))
	if aA != 0 {
		goto s
	}
	bs = bq
t:
	if aA != 0 {
		goto u
	}
	aB = az
v:
	aC = int32(uint32(aB) >> 8)
	if aC != 0 {
		goto w
	}
	bt = 0
x:
	if aC != 0 {
		goto y
	}
	aD = aB
z:
	aE = int32(uint32(aD) >> 4)
	if aE != 0 {
		goto A
	}
	bu = 0
B:
	if aE != 0 {
		goto C
	}
	aF = aD
D:
	aG = int32(uint32(aF) >> 2)
	if aG != 0 {
		goto E
	}
	bv = 0
F:
	if aG != 0 {
		goto G
	}
	bw = aF
H:
	n = ao<<5 | base.B2i32(az != bq) | bs | bt | bu | bv + base.B2i32(1 < uint32(bw))
m:
	if n == 0 {
		al = k
		goto h
	}
	e = base.I32_div_s(n+7, int32(8))
	bx = e*3 + 4
	q = Fn15839(m, bx, 8985358, 206)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if q == 0 {
		al = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = -1
	aH = q + 4
	aI = aH + e
	by = aI + e
	if e < 0 {
		goto I
	}
	cZ = Fn14352(m, l2, by, e, 0, 1)
	a = m.M
	bz = cZ
J:
	if bz < 0 {
		B = k
		goto c
	}
	d = Fn14340(m)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	c1 = Fn14349(m, l3, l4, d)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if c1 == 0 {
		goto i
	}
	bA = l4<<3 - n
	if 0 < bA {
		goto K
	}
L:
	if l1 != 0 {
		goto M
	}
	bB = 0
N:
	if bB == 0 {
		goto O
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aJ != 0 {
		goto P
	}
	F = 1
Q:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aJ != c5 {
		G = F
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bD < r {
		G = F
		goto d
	}
	if aJ != 0 {
		goto R
	}
	bE = -1
S:
	if r < bD {
		goto n
	}
	if r <= 0 {
		goto T
	}
	bF = r<<2 - 4
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = bF + c6
	aL = c7 + bF
	bG = r + 1
U:
	bH = *(*int32)(unsafe.Add(a, uint32(aK)))
	bI = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(bI) < uint32(bH) {
		G = F
		goto d
	}
	if uint32(bH) < uint32(bI) {
		goto n
	}
	bJ = 4
	bK = bG - 1
	if 2 <= bK {
		aK = aK - bJ
		aL = aL - bJ
		bG = bK
		goto U
	}
	H = 0
j:
	if H < 0 {
		goto o
	}
	c8 = Fn14381(m, d, d, l1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	if c8 != 0 {
		goto o
	}
i:
	Fn14339(m, d)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	B = k
c:
	C = 0
	D = B
e:
	Fn15431(m, D)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	Fn15843(m, q, bx, 8985358, 238)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	al = C
h:
	m.G0 = b + 144
	return al
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < a8 {
		goto V
	}
	bo = am
W:
	if an != 0 {
		goto X
	}
	bp = 0
Y:
	n = bp
	goto m
V:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = cW
	E = ao
	a9 = am
	ba = a8
	bb = am
Z:
	if E != 0 {
		goto aa
	}
	aq = -1
ab:
	bc = 0
	bd = 16
	ar = *(*int32)(unsafe.Add(a, uint32(ap)))
	as = int32(uint32(ar) >> (uint(bd) % 32))
	if as != 0 {
		goto ac
	}
	be = bc
ad:
	bf = 0
	if as != 0 {
		goto ae
	}
	at = ar
af:
	au = int32(uint32(at) >> 8)
	if au != 0 {
		goto ag
	}
	bg = bf
ah:
	if au != 0 {
		goto ai
	}
	av = at
aj:
	aw = int32(uint32(av) >> 4)
	if aw != 0 {
		goto ak
	}
	bh = 0
al:
	if aw != 0 {
		goto am
	}
	ax = av
an:
	ay = int32(uint32(ax) >> 2)
	if ay != 0 {
		goto ao
	}
	bi = 0
ap:
	if ay != 0 {
		goto aq
	}
	bj = ax
ar:
	if E != 0 {
		goto as
	}
	bk = be | base.B2i32(ar != bf) | bg | bh | bi + base.B2i32(1 < uint32(bj))
at:
	bl = (aq^-1)&32 + a9 + bk
	bm = 1
	bn = ba - bm
	if bn != 0 {
		ap = ap + 4
		E = E - bm
		a9 = bl
		ba = bn
		bb = aq
		goto Z
	}
	bo = bl
	goto W
aa:
	aq = bb
	goto ab
ac:
	be = bd
	goto ad
ae:
	at = as
	goto af
ag:
	bg = 8
	goto ah
ai:
	av = au
	goto aj
ak:
	bh = 4
	goto al
am:
	ax = aw
	goto an
ao:
	bi = 2
	goto ap
aq:
	bj = ay
	goto ar
as:
	bk = bc
	goto at
X:
	bp = bo
	goto Y
r:
	n = 0
	goto m
s:
	bs = br
	goto t
u:
	aB = aA
	goto v
w:
	bt = 8
	goto x
y:
	aD = aC
	goto z
A:
	bu = 4
	goto B
C:
	aF = aE
	goto D
E:
	bv = 2
	goto F
G:
	bw = aG
	goto H
a:
	return 0
I:
	bz = -1
	goto J
o:
	if e < 0 {
		goto au
	}
	db = Fn14352(m, d, aI, e, 0, 1)
	a = m.M
	bL = db
av:
	Fn14339(m, d)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	if bL < 0 {
		B = k
		goto c
	}
	bM = Fn15434(m, l6, 9100243, l7)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	g = Fn15430(m, bM)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	Fn15436(m, bM)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	if g != 0 {
		goto aw
	}
ax:
	Fn15431(m, g)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	B = 0
	goto c
K:
	c3 = Fn14421(m, d, d, bA)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	if c3 == 0 {
		goto i
	}
	goto L
M:
	bB = d
	goto N
O:
	if d != 0 {
		goto ay
	}
	bC = base.B2i32(l1 != 0)
az:
	H = bC
	goto j
ay:
	bC = -1
	goto az
P:
	F = -1
	goto Q
d:
	H = G
	goto j
R:
	bE = 1
	goto S
n:
	G = bE
	goto d
T:
	H = 0
	goto j
au:
	bL = -1
	goto av
aA:
	J = 0
	dp = Fn15432(m, g, aH, e, J)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 0 {
		C = J
		D = g
		goto e
	}
	bR = e + 4
	K = bR<<3 - 32
	bS = K - n
aB:
	dr = Fn14349(m, q, bR, l0)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if dr == 0 {
		C = J
		D = g
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = dt | 4
	if K < 0 {
		goto k
	}
	L = int32(uint32(K) >> 5)
	du = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if du <= L {
		goto k
	}
	bT = K & 31
	if bT == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L + 1
	dv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bU = dv + L<<2
	dw = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = dw & int32(int64(bV<<(uint(bT)%32))^int64(bV))
k:
	if base.B2i32(bS <= 0) == 0 {
		goto aD
	}
aE:
	aN = 0
	dz = m.G0
	i = dz - 16
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dA != 0 {
		w = aN
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if N == 0 {
		w = aN
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	dB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dB == aN {
		goto aF
	}
	O = 0
aG:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O ^ -1
	bW = 1
	aP = O & bW
	if N < 2 {
		w = aP
		goto f
	}
	if N != 2 {
		goto aH
	}
	b2 = aP
	b3 = bW
aI:
	dE = *(*int32)(unsafe.Add(a, uint32(aO+b3<<2)))
	if dE != 0 {
		goto aJ
	}
	S = -1
aK:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = S ^ -1
	w = S & b2
f:
	if w != 0 {
		goto l
	}
	b4 = 0
	dF = m.G0
	j = dF - 16
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if dG != 0 {
		x = b4
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if T == 0 {
		x = b4
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	dH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if dH == 1 {
		goto aL
	}
	U = 0
aM:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U ^ -1
	b5 = 1
	aT = U & b5
	if T < 2 {
		x = aT
		goto g
	}
	if T != 2 {
		goto aN
	}
	cb = aT
	cc = b5
aO:
	dK = *(*int32)(unsafe.Add(a, uint32(aS+cc<<2)))
	if dK != 0 {
		goto aP
	}
	Y = -1
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y ^ -1
	x = Y & cb
g:
	if x != 0 {
		goto l
	}
	aW = 0
	dL = m.G0
	c = dL - 16
	if l1 != 0 {
		goto aR
	}
	cd = aW
aS:
	if cd == 0 {
		goto aT
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if dM&4 == 0 {
		goto aU
	}
aV:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o < p {
		goto aW
	}
	f = p
aX:
	if f <= 0 {
		ac = aW
		goto aY
	}
	aX = aa
	cf = aW
	aY = Z
	cg = f
aZ:
	y = *(*int32)(unsafe.Add(a, uint32(aX)))
	z = *(*int32)(unsafe.Add(a, uint32(aY)))
	ch = y ^ z
	ci = 31
	aZ = (y - z ^ z | ch ^ y) >> (uint(ci) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aZ
	cj = -1
	ck = aZ ^ cj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ck
	a0 = (z ^ (y ^ (z - y) | ch)) >> (uint(ci) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	cl = a0 ^ cj
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cl
	cm = 1
	cn = cl&(aZ|cf&ck) | a0&cm
	co = 4
	cp = cg - cm
	if cp != 0 {
		aX = aX + co
		cf = cn
		aY = aY + co
		cg = cp
		goto aZ
	}
	ac = cn
aY:
	if o <= p {
		A = ac
		goto p
	}
	cy = o - f
	if cy&1 != 0 {
		goto a0
	}
	a4 = ac
	a5 = f
a1:
	if cy == 1 {
		A = a4
		goto p
	}
	ae = aa + a5<<2
	cB = o - a5
	cC = a4
a2:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dQ != 0 {
		goto a3
	}
	af = -1
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = af
	cD = -1
	cE = af ^ cD
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cE
	dR = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if dR != 0 {
		goto a5
	}
	ag = cD
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	cF = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cF
	cG = 1
	cH = cF&cG | ag&(cE&cG|cC&af)
	cI = cB - 2
	if cI != 0 {
		ae = ae + 8
		cB = cI
		cC = cH
		goto a2
	}
	A = cH
p:
	if p <= o {
		l = A
		goto b
	}
	cJ = p - f
	if cJ&1 != 0 {
		goto a7
	}
	a6 = A
	a7 = f
a8:
	if cJ == 1 {
		l = a6
		goto b
	}
	ai = Z + a7<<2
	cL = p - a7
	cM = a6
a9:
	dT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dT != 0 {
		goto ba
	}
	aj = -1
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cN = -1
	cO = aj ^ cN
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cO
	dU = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if dU != 0 {
		goto bc
	}
	ak = cN
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	cP = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cP
	cQ = cP | ak&(cO|cM&aj)
	cR = cL - 2
	if cR != 0 {
		ai = ai + 8
		cL = cR
		cM = cQ
		goto a9
	}
	l = cQ
b:
	cS = l
be:
	if 0 <= cS {
		goto l
	}
	C = 1
	D = g
	goto e
aw:
	s = b + 32
	bN = 0
	if l5 == bN {
		bO = bN
		goto bf
	}
	dg = Fn27955(m, l5)
	a = m.M
	bO = dg
bf:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(s))) = 8445505
	I = b + 52
	if l7 != 0 {
		goto bg
	}
	h = I
bh:
	u = b + 12
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(u))) = 8400517
	dj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = dj
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h))) = d2
	v = b + 12
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(v))) = 8868879
	dk = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = dk
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = d4
	aM = b + 12
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = 0
	cT = 0
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = cT
	*(*int64)(unsafe.Add(a, uint32(aM))) = cT
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = dl
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = d6
	dm = Fn15433(m, g, b+32)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if 0 < dm {
		goto aA
	}
	goto ax
bg:
	t = b + 12
	bP = 0
	if l7 == bP {
		bQ = bP
		goto bi
	}
	dh = Fn27955(m, l7)
	a = m.M
	bQ = dh
bi:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(t))) = 8549431
	di = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = di
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(I))) = d0
	h = b + 72
	goto bh
bj:
	B = g
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	goto k
aD:
	dx = Fn14422(m, l0, l0, bS)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if dx == 0 {
		C = J
		D = g
		goto e
	}
	goto aE
l:
	dV = Fn15432(m, g, aH, e, 0)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != 0 {
		goto aB
	}
	goto bj
aF:
	O = -1
	goto aG
aH:
	bX = 1
	bY = N - bX
	P = aO + 8
	aQ = 0
	bZ = aP
bk:
	dC = *(*int32)(unsafe.Add(a, uint32(P-4)))
	if dC != 0 {
		goto bl
	}
	Q = -1
bm:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	b0 = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q ^ b0
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	if dD != 0 {
		goto bn
	}
	R = b0
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R ^ -1
	aR = R & (bZ & Q)
	b1 = aQ + 2
	if bY&-2 != b1 {
		P = P + 8
		aQ = b1
		bZ = aR
		goto bk
	}
	if bY&bX == 0 {
		w = aR
		goto f
	}
	b2 = aR
	b3 = aQ + 3
	goto aI
bl:
	Q = 0
	goto bm
bn:
	R = 0
	goto bo
aJ:
	S = 0
	goto aK
aL:
	U = -1
	goto aM
aN:
	b6 = 1
	b7 = T - b6
	V = aS + 8
	aU = 0
	b8 = aT
bp:
	dI = *(*int32)(unsafe.Add(a, uint32(V-4)))
	if dI != 0 {
		goto bq
	}
	W = -1
br:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	b9 = -1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W ^ b9
	dJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if dJ != 0 {
		goto bs
	}
	X = b9
bt:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X ^ -1
	aV = X & (b8 & W)
	ca = aU + 2
	if b7&-2 != ca {
		V = V + 8
		aU = ca
		b8 = aV
		goto bp
	}
	if b7&b6 == 0 {
		x = aV
		goto g
	}
	cb = aV
	cc = aU + 3
	goto aO
bq:
	W = 0
	goto br
bs:
	X = 0
	goto bt
aP:
	Y = 0
	goto aQ
aR:
	cd = l0
	goto aS
aT:
	ce = 0
	cS = base.B2i32(l1 == ce) - base.B2i32(l0 == ce)
	goto be
bu:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = ab - dO
	if cq != 0 {
		l = cq
		goto b
	}
	a1 = 0
	if ab <= a1 {
		l = a1
		goto b
	}
	cr = ab<<2 - 4
	a2 = cr + Z
	cs = ab + 1
	a3 = aa + cr
bv:
	ct = *(*int32)(unsafe.Add(a, uint32(a3)))
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if ct == cu {
		goto bw
	}
	if uint32(cu) < uint32(ct) {
		goto bx
	}
	cx = -1
by:
	l = cx
	goto b
aU:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if dN&4 == 0 {
		goto bu
	}
	goto aV
aW:
	f = o
	goto aX
bw:
	cv = 4
	cw = cs - 1
	if 2 <= cw {
		a2 = a2 - cv
		cs = cw
		a3 = a3 - cv
		goto bv
	}
	l = a1
	goto b
bx:
	cx = 1
	goto by
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(aa+f<<2)))
	if dP != 0 {
		goto bz
	}
	ad = -1
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	cz = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cz
	cA = 1
	a4 = cz&cA | ad&ac
	a5 = f + cA
	goto a1
bz:
	ad = 0
	goto bA
a3:
	af = 0
	goto a4
a5:
	ag = 0
	goto a6
a7:
	dS = *(*int32)(unsafe.Add(a, uint32(Z+f<<2)))
	if dS != 0 {
		goto bB
	}
	ah = -1
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cK = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cK
	a6 = cK | ah&A
	a7 = f + 1
	goto a8
bB:
	ah = 0
	goto bC
ba:
	aj = 0
	goto bb
bc:
	ak = 0
	goto bd
}
func Fn16168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var f, F, c, b, G, r, H, I, s, J, K, L, N, O, j, t int32
	var P, g, Q, R, u, S, k, T, l, U, v, V, W, X, Y, w int32
	var Z, h, aa, ab, ac, x, ad, y, ae, af, ag, ah, z, ai, n, o int32
	var e, aj, ak, al, am, an, ao, A, ap, B, aq, ar, as, at, au, C int32
	var av, aw, i, ax, p, ay, D, az, aA, aB, aC, aD, aE, aF, E, aG int32
	var aH, q, d, aI int32
	f = 0
	F = m.G0
	c = F - 16
	m.G0 = c
	b = Fn15058(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	if b == r {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = Fn15122(m, K, l1, l2, L, b, l7, l8, l9)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		d = f
		goto b
	}
	j = 0
	if b == j {
		g = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		g = j
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = P
d:
	if g == 0 {
		goto g
	}
	k = g + l4
	if b == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
i:
	if l == 0 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+16))
	v = U
k:
	if v&33554432 == 0 {
		n = k
		o = l4
		goto c
	}
	V = Fn15074(m, b, 22, 0, c+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V <= 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 0 {
		goto m
	}
	if l4 < h {
		goto n
	}
	y = l4 - h
	ae = Fn15074(m, b, 17, h, l3+y)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if 0 < ae {
		n = k
		o = y
		goto c
	}
	Fn14959(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn14960(m, 8978350, 77, 8419349)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	z = 0
	Fn14961(m, 35, 786691, z, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = f
b:
	Fn15059(m, b)
	a = m.M
	aI = m.ExcPending
	if aI == 0 {
		m.G0 = c + 16
		return d
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8978350, 34, 8419349)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 35, 524294, s, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = f
	goto b
g:
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8978350, 52, 8419349)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 35, 786690, u, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = f
	goto b
c:
	e = Fn15839(m, n, 8978350, 83)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if e == 0 {
		d = f
		goto b
	}
	ak = Fn15064(m, b, e, c+12, l3, o)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = Fn15067(m, b, e+B, c+12)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = aw + B
	if b == 0 {
		goto q
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	p = ax
r:
	if p == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	D = ay
t:
	if D&33554432 == 0 {
		q = i
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if az == 0 {
		q = i
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = Fn15074(m, b, 16, aA, e+i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB <= 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aH + i
e:
	if l6 != 0 {
		goto v
	}
w:
	if l5 != 0 {
		goto x
	}
y:
	d = e
	goto b
h:
	l = 0
	goto i
j:
	v = 0
	goto k
l:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8978350, 62, 8419349)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 35, 786691, w, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	d = f
	goto b
m:
	n = k + h
	o = l4
	goto c
n:
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8978350, 70, 8419349)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 35, 119, x, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = f
	goto b
o:
	Fn15841(m, e, 8978350, 87)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn14960(m, 8978350, 89, 8419349)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 35, 524294, A, A)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	d = f
	goto b
p:
	Fn15841(m, e, 8978350, 95)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8978350, 97, 8419349)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if l2 != 0 {
		goto z
	}
	C = 8876846
A:
	Fn14961(m, 35, 116, C, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	d = 0
	goto b
z:
	C = 8876934
	goto A
q:
	p = 0
	goto r
s:
	D = 0
	goto t
u:
	Fn15841(m, e, 8978350, 110)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14960(m, 8978350, 112, 8419349)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 35, 786691, E, E)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	d = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l6))) = q
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	goto y
}
func Fn16751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, d, q, r, s, f, t, u, e, h, i, v, w, x, y int32
	var z, A, j, B, C, D, E, k, F, G, H, I, l, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, n, ao, ap, g, aq int32
	var ar, as, at, au, av, aw, ax, ay, o, az, aA, aB, aC, c int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x, z, D, H, L, O, Q, S, U, X, Z, ac, ae, ah, aj, am
	_, _, _, _ = ar, au, ax, aB
	p = m.G0
	b = p - 96
	m.G0 = b
	d = 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch q {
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
	default:
		c = d
	}
b:
	m.G0 = b + 96
	return c
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	aA = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az
	aB = Fn14268(m, l0, 8557702, b - -64)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	c = d
	goto b
k:
	au = Fn14268(m, l0, 9158043, 0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = Fn14043(m, l0, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	c = d
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	g = Fn16807(m, ao, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	ar = Fn14268(m, l0, 8560832, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15841(m, g, 8979824, 290)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = d
	goto b
g:
	aj = Fn14268(m, l0, 9157766, 0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = Fn14057(m, l0, al, 0, 8520479)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	c = d
	goto b
i:
	ae = Fn14268(m, l0, 9158025, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = Fn16526(m, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	c = d
	goto b
e:
	Z = Fn14268(m, l0, 9157956, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = Fn16526(m, l0, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = d
	goto b
d:
	U = Fn14268(m, l0, 9157363, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = Fn16526(m, l0, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = d
	goto b
h:
	S = Fn14268(m, l0, 9139783, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = d
	goto b
f:
	Q = Fn14268(m, l0, 9139810, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = d
	goto b
c:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	f = Fn16077(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 1210 {
		goto n
	}
	if h == 12 {
		goto o
	}
p:
	z = Fn14268(m, l0, 9139759, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = d
		goto b
	}
a:
	return 0
o:
	switch f - 1208 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	}
	if f == 649 {
		goto l
	}
s:
	O = Fn14268(m, l0, 9139759, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = d
	goto b
n:
	if h != 22 {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	x = Fn14268(m, l0, 8557679, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = d
	goto b
t:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	L = Fn14268(m, l0, 8557655, b+48)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = d
	goto b
r:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	H = Fn14268(m, l0, 8557631, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = d
	goto b
q:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	D = Fn14268(m, l0, 8557600, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = d
	goto b
m:
	c = 0
	goto b
}
func Fn17560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, C, D, f, E, l, F, G, n, H, e, I, J, K, L, N int32
	var O, P, Q, R, S, T, o, i, j, p, q, U, V, W, X, Y int32
	var Z, r, aa, s, g, t, h, ab, ac, ad, ae, af, ag, u, ah, v int32
	var ai, w, aj, ak, al, am, an, x, k, y, ao, ap, aq, ar, as, at int32
	var au, z, av, aw, ax, ay, az, aA, aB, A, b, c, B, aC int32
	var aD, aE int64
	d = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < d {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f&2 != 0 {
		goto e
	}
	B = d
f:
	aC = m.G0
	m.G0 = aC + 32
	return B
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E != -1 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if l3 != 0 {
		goto h
	}
	t = l1
i:
	if t != 0 {
		b = 1
		c = d
		goto a
	}
	h = 0
	if f&4 == h {
		b = h
		c = d
		goto a
	}
	if l1 == 0 {
		goto j
	}
	if f&16 == 0 {
		goto k
	}
	k = f
l:
	if k&1 != 0 {
		goto m
	}
	if k&8 == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l1, l4, l0+40, aw)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto b
	}
	if ay == 0 {
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aB = aA & 227
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
o:
	b = 1
	c = l4
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	B = b
	goto f
c:
	A = 0
	b = A
	c = A
	goto a
g:
	if l1 != l3 {
		b = d
		c = d
		goto a
	}
	if l3 == 0 {
		b = d
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l4) < uint32(l+8) {
		b = d
		c = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if F&1 != 0 {
		goto p
	}
	n = l
q:
	aE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = aE
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l4 - n - 8
	I = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = m.T0[J].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l0+24, 15-H, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if K == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = N | 16
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, l0, l0+40, P)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		goto c
	}
	o = 8
	i = l1 + o
	j = l3 + o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if U&1 != 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, i, e, j+e, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	if r != 0 {
		goto s
	}
	s = 0
t:
	b = base.B2i32(r != 0)
	c = s
	goto a
p:
	aD = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aD
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = G
	goto q
b:
	return 0
r:
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, i, e, i+e, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = 1
	c = e + Y + 8
	goto a
s:
	s = e
	goto t
h:
	t = 0
	goto i
j:
	if l3 == 0 {
		goto u
	}
	if f&16 != 0 {
		goto v
	}
	u = l4
w:
	if u != 0 {
		b = h
		c = d
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, l3, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if v != 0 {
		goto x
	}
	w = 0
y:
	b = base.B2i32(v != 0)
	c = w
	goto a
u:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l0+24, 15-ab, l4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if ad == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ag = af | 16
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	b = 1
	c = l4
	goto a
v:
	u = 0
	goto w
x:
	w = l4
	goto y
k:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = m.T0[ak].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l0+24, 15-aj, l4)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == 0 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = an | 16
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	k = x
	goto l
m:
	y = 0
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l3, l1, l4, y, y)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		b = h
		c = d
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	as = ar | 8
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(as)
	goto o
n:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	Fn14960(m, 8980499, 434, 8716484)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	z = 0
	Fn14961(m, 57, 119, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	b = h
	c = d
	goto a
}
func Fn18034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, x, b, h, y, i, z, A, B, c, C, D, E, j, F, G int32
	var H, I, J, k, K, l, L, N, O, P, Q, R, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, ae, n, af, ag, o, f, ah, p int32
	var ai, aj, ak, q, r, al, am, an, ao, ap, aq, s, ar, d, as, at int32
	var t, u, au, av, aw, ax, ay, v, az, aA, aB, aC, aD, aE, aF, aG int32
	var w, aH, aI, aJ, aK, aL, aM, aN, g int32
	e = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == e {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	c = Fn17899(m, i, l2+4, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		g = e
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+144))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	j = E<<1 + 18
	if j != l1 {
		goto h
	}
	k = Fn15839(m, 8, 8973054, 718)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k == 0 {
		goto d
	}
	l = 0
	L = Fn14111(m, b+92, b+88, l1, 23655180, l, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+12)))
	if V&7 == 0 {
		goto j
	}
k:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8973054, 733, 9009983)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn14961(m, 57, 141, 8762686, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if v == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn14046(m, az)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	Fn14084(m, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15841(m, aE, 8973054, 756)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	Fn17900(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = e
c:
	m.G0 = b + 96
	return g
f:
	i = 0
	goto g
a:
	return 0
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w != 0 {
		goto m
	}
e:
	g = c
	goto c
h:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8973054, 711, 9009983)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	Fn14961(m, 57, 141, 8889263, b - -64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8973054, 725, 9009983)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	Fn14961(m, 57, 141, 8762686, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	n = Fn16067(m, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	p = f - ah
	if p != 0 {
		goto o
	}
	if f == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ak = Fn27942(m, ai, aj, f)
	a = m.M
	q = ak
q:
	r = q
r:
	if r != 0 {
		goto s
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+92))
	s = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+144))
	at = *(*int32)(unsafe.Add(a, uint32(as)+12))
	if d == at<<1 {
		goto t
	}
	u = 0
u:
	if u != 0 {
		goto l
	}
	Fn14959(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	Fn14960(m, 8973054, 746, 9009983)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn14961(m, 57, 141, 8996371, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)+88))
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	if W == X+l1 {
		goto n
	}
	goto k
o:
	q = p
	goto q
p:
	r = 0
	goto r
s:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8973054, 739, 9009983)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+144))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn14961(m, 57, 141, 8409648, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
t:
	t = d + c
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = t
	if d != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	u = 1
	goto u
v:
	base.MemoryCopy(m, t, ar, d)
	goto w
m:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn14046(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	Fn14084(m, aK)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn15841(m, aM, 8973054, 756)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn18564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, P, b, C, d, j, k, p, l, n, o, q, r, s, Q, R int32
	var S, T, U, x, V, W, X, t, e, u, v, w, g, h, i, D int32
	var E, F, Y, A, G, Z, aa, ab, ac, H, ad, ae, I, af, ag, ah int32
	var ai, aj, ak, y, J, al, am, z, an, K, L, ao, ap, N, aq, O int32
	var ar, B, as, at, au, f int32
	c = 0
	P = m.G0
	b = P - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 == c {
		f = c
		goto b
	}
	if l1 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		goto f
	}
	d = l1
	j = C
	k = c
	p = c
	l = c
	n = c
	o = c
	q = c
	r = c
	s = c
h:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	switch Q - 100 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		t = k
		e = p
		u = l
		v = n
		w = o
		g = q
		h = r
		i = s
	case 10:
		goto k
	case 12:
		goto l
	}
c:
	D = d + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		d = D
		j = E
		k = t
		p = e
		l = u
		n = v
		o = w
		q = g
		r = h
		s = i
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if F == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(F)+4))
	A = Y
n:
	if g != 0 {
		goto o
	}
p:
	if h != 0 {
		goto q
	}
r:
	if e == 0 {
		goto g
	}
	y = 0
	J = l0 + 4
	al = Fn17074(m, J, e, i, A)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == 0 {
		f = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(J)))
	if z != 0 {
		goto s
	}
t:
	B = 0
	as = Fn17077(m, l0, B, B, e, i, 9128487, B, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		f = y
		goto b
	}
g:
	f = 1
b:
	m.G0 = b + 16
	return f
f:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if au != 0 {
	}
u:
	goto g
d:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8966670, x, 8611890)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = 0
	goto b
v:
	if l == 0 {
		t = k
		e = p
		u = d
		v = n
		w = o
		g = q
		h = r
		i = d
		goto c
	}
	x = 136
	goto d
e:
	t = k
	e = p
	u = l
	v = n
	w = o
	g = q
	h = r
	i = s
	goto c
l:
	U = Fn27948(m, 8549525, j+1)
	a = m.M
	if U == 0 {
		goto v
	}
	goto e
k:
	T = Fn27948(m, 8869169, j+1)
	a = m.M
	if T != 0 {
		goto e
	}
	if n == 0 {
		t = k
		e = p
		u = l
		v = d
		w = o
		g = q
		h = d
		i = s
		goto c
	}
	x = 125
	goto d
j:
	S = Fn27948(m, 8400518, j+1)
	a = m.M
	if S != 0 {
		goto e
	}
	if o == 0 {
		t = k
		e = p
		u = l
		v = n
		w = d
		g = d
		h = r
		i = s
		goto c
	}
	x = 114
	goto d
i:
	R = Fn27948(m, 8445567, j+1)
	a = m.M
	if R != 0 {
		goto e
	}
	if k == 0 {
		t = d
		e = d
		u = l
		v = n
		w = o
		g = q
		h = r
		i = s
		goto c
	}
	x = 103
	goto d
a:
	return 0
m:
	A = 0
	goto n
o:
	G = 0
	Z = Fn15926(m, g, b+12, G, b+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == 0 {
		f = G
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	Fn15841(m, ab, 8984244, 204)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	H = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = H
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	goto p
q:
	I = 0
	af = Fn15926(m, h, b+12, I, b+8)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == 0 {
		f = I
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn15841(m, ah, 8984244, 214)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ak
	goto r
s:
	if z == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)+12))
	K = 1
	L = int32(uint32(an)>>(uint(K)%32)) & K
x:
	if L != 0 {
		goto y
	}
	O = Fn15111(m, z)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if O <= 0 {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = O
	goto t
w:
	L = 0
	goto x
y:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8984244, 228, 8529667)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 57, 183, N, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = y
	goto b
	goto u
}
func Fn18619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, N, w, B, c, b, h, i, j, k, o, p, q, r, O, P int32
	var C, D, Q, y, R, E, F, S, z, T, x, U, V, W, s, t int32
	var u, v, e, f, g, l, G, H, I, X, J, Y, Z, aa, ab, ac int32
	var A, K, ad, ae, af, ag, ah, ai, L, aj, ak, al, n int32
	d = 0
	N = m.G0
	w = N - 16
	m.G0 = w
	if l1 == d {
		n = 1
		goto b
	}
	if l0 == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B != 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al != 0 {
	}
f:
	n = 1
b:
	m.G0 = w + 16
	return n
j:
	n = 0
	goto b
k:
	c = l1
	b = B
	h = d
	i = d
	j = d
	k = d
	o = d
	p = d
	q = d
	r = d
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch O - 100 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		s = h
		t = i
		u = j
		v = k
		e = o
		f = p
		g = q
		l = r
	case 12:
		goto o
	}
c:
	G = c + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		c = G
		b = H
		h = s
		i = t
		j = u
		k = v
		o = e
		p = f
		q = g
		r = l
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = X
q:
	if e == 0 {
		goto g
	}
	Y = Fn17074(m, l0+4, e, l, J)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto g
	}
	n = 0
	goto b
d:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8966462, x, 8611081)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	Fn14961(m, 57, 252, 8908320, w)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 0
	goto b
r:
	if k == 0 {
		s = h
		t = i
		u = j
		v = c
		e = o
		f = p
		g = q
		l = c
		goto c
	}
	x = 85
	goto d
e:
	s = h
	t = i
	u = j
	v = k
	e = o
	f = p
	g = q
	l = r
	goto c
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch R - 97 {
	case 0:
		goto s
	default:
		s = h
		t = i
		u = j
		v = k
		e = o
		f = p
		g = q
		l = r
		goto c
	case 17:
		goto t
	}
n:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if C != 105 {
		goto u
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if D != 100 {
		goto v
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	y = Q
h:
	if y != 0 {
		goto e
	}
	if i == 0 {
		s = h
		t = c
		u = j
		v = k
		e = o
		f = c
		g = q
		l = r
		goto c
	}
	x = 59
	goto d
m:
	P = Fn27948(m, 8445567, b+1)
	a = m.M
	if P != 0 {
		goto e
	}
	if h == 0 {
		s = c
		t = i
		u = j
		v = k
		e = c
		f = p
		g = q
		l = r
		goto c
	}
	x = 48
	goto d
u:
	y = 105 - C
	goto h
v:
	y = 100 - D
	goto h
t:
	T = Fn27948(m, 8549526, b+2)
	a = m.M
	if T == 0 {
		goto r
	}
	goto e
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if E != 115 {
		goto w
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if F != 115 {
		goto x
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	z = S
i:
	if z != 0 {
		goto e
	}
	if j == 0 {
		s = h
		t = i
		u = c
		v = k
		e = o
		f = p
		g = c
		l = r
		goto c
	}
	x = 74
	goto d
w:
	z = 115 - E
	goto i
x:
	z = 115 - F
	goto i
a:
	return 0
p:
	J = 0
	goto q
g:
	if g != 0 {
		goto y
	}
z:
	if f == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, ag, ah, 8984046, 122)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	L = 0
	aj = Fn15926(m, f, l0+12, L, l0+16)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		n = L
		goto b
	}
	goto f
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, aa, ab, 8984046, 122)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	A = 0
	K = l0 + 24
	ad = Fn15926(m, g, l0+20, A, K)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		n = A
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(af-1048577) < 4293918727 {
		n = A
		goto b
	}
	goto z
	goto f
}
func Fn19125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, ai, k, O, P, d, l, g, q, n, o, p, r, s, t, aj int32
	var ak, al, Q, R, am, D, an, A, ao, ap, aq, u, e, v, w, x int32
	var h, i, j, S, T, E, ar, as, y, U, B, V, F, W, G, z int32
	var X, C, Y, H, Z, I, at, au, av, aw, aa, ax, ay, b, ab, ac int32
	var J, ad, K, ae, af, ag, L, c int32
	var az, aA, ah, N, aB, aC, aD, aE, aF, aG, aH, aI int64
	f = 0
	ai = m.G0
	k = ai - 16
	m.G0 = k
	if l0 == f {
		c = f
		goto a
	}
	O = 1
	if l1 == 0 {
		c = O
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		c = O
		goto a
	}
	d = l1
	l = 0
	g = P
	q = f
	n = f
	o = f
	p = f
	r = f
	s = f
	t = f
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch aj - 99 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		u = l
		e = q
		v = n
		w = o
		x = p
		h = r
		i = s
		j = t
	case 8:
		goto m
	case 16:
		goto n
	}
c:
	S = d + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T != 0 {
		d = S
		l = u
		g = T
		q = e
		n = v
		o = w
		p = x
		r = h
		s = i
		t = j
		goto j
	}
	if j != 0 {
		goto o
	}
p:
	if h == 0 {
		goto f
	}
	at = Fn15912(m, h, l0+136)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at != 0 {
		goto f
	}
	c = 0
a:
	m.G0 = k + 16
	return c
d:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	Fn14960(m, 8963622, A, 8614400)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	Fn14961(m, 57, 252, 8908320, k)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	c = 0
	goto a
q:
	if n == 0 {
		u = l
		e = q
		v = d
		w = o
		x = p
		h = r
		i = s
		j = d
		goto c
	}
	A = 149
	goto d
e:
	u = l
	e = q
	v = n
	w = o
	x = p
	h = r
	i = s
	j = t
	goto c
n:
	an = Fn27948(m, 8774342, g+1)
	a = m.M
	if an == 0 {
		goto q
	}
	goto e
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if Q != 101 {
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if R != 121 {
		goto s
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	D = am
g:
	if D != 0 {
		goto e
	}
	if p == 0 {
		u = l
		e = d
		v = n
		w = o
		x = d
		h = r
		i = s
		j = t
		goto c
	}
	A = 138
	goto d
l:
	al = Fn27948(m, 8553447, g+1)
	a = m.M
	if al != 0 {
		goto e
	}
	if o == 0 {
		u = l
		e = q
		v = n
		w = d
		x = p
		h = r
		i = d
		j = t
		goto c
	}
	A = 127
	goto d
k:
	ak = Fn27948(m, 8553447, g+1)
	a = m.M
	if ak != 0 {
		goto e
	}
	if l == 0 {
		u = d
		e = q
		v = n
		w = o
		x = p
		h = d
		i = s
		j = t
		goto c
	}
	A = 116
	goto d
r:
	D = 101 - Q
	goto g
s:
	D = 121 - R
	goto g
b:
	return 0
o:
	E = 0
	ar = Fn15912(m, j, k+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	if ar == 0 {
		c = E
		goto a
	}
	y = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if U != 0 {
		goto t
	}
	B = 16
u:
	switch B - 8 {
	case 0, 8:
		goto v
	default:
		G = 0
	}
h:
	if G == 0 {
		c = E
		goto a
	}
	z = l0 + 72
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if X != 0 {
		goto w
	}
	C = 16
x:
	switch C - 8 {
	case 0, 8:
		goto y
	default:
		I = 0
	}
i:
	if I == 0 {
		c = E
		goto a
	}
	goto p
v:
	V = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if V != 0 {
		goto z
	}
	F = 16
A:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = F
	W = 1
	if B == F {
		G = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = B
	az = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = az ^ 238
	G = W
	goto h
t:
	B = U
	goto u
z:
	F = V
	goto A
y:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+44))
	if Y != 0 {
		goto B
	}
	H = 16
C:
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = H
	Z = 1
	if C == H {
		I = Z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = C
	aA = *(*int64)(unsafe.Add(a, uint32(z)+16))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aA ^ 238
	I = Z
	goto i
w:
	C = X
	goto x
B:
	H = Y
	goto C
f:
	if i == 0 {
		goto D
	}
	av = Fn15912(m, i, l0+140)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if av == 0 {
		c = 0
		goto a
	}
D:
	if e == 0 {
		c = 1
		goto a
	}
	aa = 0
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ax != 5 {
		c = aa
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ay != 16 {
		c = aa
		goto a
	}
	b = l0 + 8
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if ac != 0 {
		goto E
	}
	J = 2
F:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ad != 0 {
		goto G
	}
	K = 4
H:
	ah = *(*int64)(unsafe.Add(a, uint32(ab)))
	N = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if K != 0 {
		goto I
	}
	ae = 4
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if J != 0 {
		goto K
	}
	af = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ag != 0 {
		goto M
	}
	L = 16
N:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah ^ 8317987319222330741
	if L == 16 {
		goto O
	}
P:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = aI
	c = 1
	goto a
E:
	J = ac
	goto F
G:
	K = ad
	goto H
I:
	ae = K
	goto J
K:
	af = J
	goto L
M:
	L = ag
	goto N
O:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N ^ 7237128888997146499
	goto P
}
func Fn19142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var n, D, d, b, E, c, o, e, p, F, q, f, r, G, s, g int32
	var t, H, u, h, v, I, w, i, x, J, y, j, z, K, A, k int32
	var B, L, N, O, P, Q, R, S, T, U, C, V, W, l int32
	n = 0
	D = m.G0
	d = D - 16
	m.G0 = d
	b = Fn15839(m, 168, 8983602, 805)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		l = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 42
	if l2 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == 0 {
		goto c
	}
	o = c
	e = l2 + 4
e:
	if o != 8 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
g:
	q = c
	f = l2 + 4
h:
	if q != 9 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
j:
	s = c
	g = l2 + 4
k:
	if s != 10 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
m:
	u = c
	h = l2 + 4
n:
	if u != 15 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
p:
	w = c
	i = l2 + 4
q:
	if w != 7 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
s:
	y = c
	j = l2 + 4
t:
	if y != 18 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
v:
	A = c
	k = l2 + 4
w:
	if A != 19 {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
c:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 6442450943
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 9223372034707292159
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 2147483647
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 3600
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 256
	N = m.T0[l3].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto d
	}
	if l1 == 0 {
		goto y
	}
	P = Fn19139(m, b, d+12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(R) <= uint32(S) {
		goto z
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8983602, 854, 8424957)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	C = 0
	Fn14961(m, 57, 194, C, C)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
d:
	m.T0[l4].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	l = n
b:
	m.G0 = d + 16
	return l
a:
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if p != 0 {
		o = p
		e = e + 8
		goto e
	}
	goto g
i:
	r = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if r != 0 {
		q = r
		f = f + 8
		goto h
	}
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if t != 0 {
		s = t
		g = g + 8
		goto k
	}
	goto m
o:
	v = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if v != 0 {
		u = v
		h = h + 8
		goto n
	}
	goto p
r:
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if x != 0 {
		w = x
		i = i + 8
		goto q
	}
	goto s
u:
	z = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if z != 0 {
		y = z
		j = j + 8
		goto t
	}
	goto v
x:
	B = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if B != 0 {
		A = B
		k = k + 8
		goto w
	}
	goto c
y:
	l = b
	goto b
z:
	l = b
	goto b
}
func Fn19699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hT, f, b7, b, b8, b9, d, j, P, k, Q, ca, R, e, S, hU int32
	var cb, hV, c, cc, cd, l, n, T, U, ce, V, o, cf, g, W, p int32
	var cg, ch, ci, cj, X, ck, cl, Y, hW, cm, hX, cn, co, Z, cp, cq int32
	var aa, cr, cs, ct, ab, cu, cv, ac, cw, cx, ad, cy, cz, q, cA, cB int32
	var cC, ae, cD, cE, af, hY, cF, hZ, cG, cH, ag, cI, cJ, ah, cK, cL int32
	var cM, ai, cN, cO, aj, cP, cQ, ak, cR, cS, r, cT, cU, cV, al, cW int32
	var cX, am, h0, cY, h1, cZ, c0, an, c1, c2, ao, c3, c4, c5, ap, c6 int32
	var c7, aq, c8, c9, ar, da, db, s, dc, dd, de, as, df, dg, at, h2 int32
	var dh, h3, di, dj, au, dk, dl, av, dm, dn, do, aw, dp, dq, ax, dr int32
	var ds, ay, dt, du, t, dv, dw, dx, az, dy, dz, aA, h4, dA, h5, dB int32
	var dC, aB, dD, dE, aC, dF, dG, dH, aD, dI, dJ, aE, dK, dL, aF, dM int32
	var dN, u, dO, dP, dQ, aG, dR, dS, aH, h6, dT, h7, dU, dV, aI, dW int32
	var dX, aJ, dY, dZ, d0, aK, d1, d2, aL, d3, d4, aM, d5, d6, v, d7 int32
	var d8, d9, aN, ea, eb, aO, h8, ec, h9, ed, ee, aP, ef, eg, aQ, eh int32
	var ei, ej, aR, ek, el, aS, em, en, aT, eo, ep, w, eq, er, es, aU int32
	var et, eu, aV, ia, ev, ib, ew, ex, aW, ey, ez, aX, eA, eB, eC, aY int32
	var eD, eE, aZ, eF, eG, a0, eH, eI, x, eJ, eK, eL, a1, eM, eN, eO int32
	var ic, id, eP, eQ, a2, eR, eS, eT, eU, eV, a3, eW, eX, y, a4, eY int32
	var ie, ig, eZ, z, e0, e1, A, a5, a6, e2, a7, B, e3, h, a8, C int32
	var e4, e5, e6, e7, a9, e8, e9, ba, ih, fa, ii, fb, fc, bb, fd, fe int32
	var bc, ff, fg, fh, bd, fi, fj, be, fk, fl, bf, fm, fn, D, fo, fp int32
	var fq, bg, fr, fs, bh, ij, ft, ik, fu, fv, bi, fw, fx, bj, fy, fz int32
	var fA, bk, fB, fC, bl, fD, fE, bm, fF, fG, E, fH, fI, fJ, bn, fK int32
	var fL, bo, il, fM, im, fN, fO, bp, fP, fQ, bq, fR, fS, fT, br, fU int32
	var fV, bs, fW, fX, bt, fY, fZ, F, f0, f1, f2, bu, f3, f4, bv, in int32
	var f5, io, f6, f7, bw, f8, f9, bx, ga, gb, gc, by, gd, ge, bz, gf int32
	var gg, bA, gh, gi, G, gj, gk, gl, bB, gm, gn, bC, ip, gp, iq, gq int32
	var gr, bD, gs, gt, bE, gu, gv, gw, bF, gx, gy, bG, gz, gA, bH, gB int32
	var gC, H, gD, gE, gF, bI, gG, gH, bJ, ir, gI, is, gJ, gK, bK, gL int32
	var gM, bL, gN, gO, gP, bM, gQ, gR, bN, gS, gT, bO, gU, gV, I, gW int32
	var gX, gY, bP, gZ, g0, bQ, it, g1, iu, g2, g3, bR, g4, g5, bS, g6 int32
	var g7, g8, bT, g9, ha, bU, hb, hc, bV, hd, he, J, hf, hg, hh, bW int32
	var hi, hj, bX, iv, hk, iw, hl, hm, bY, hn, ho, bZ, hp, hq, hr, b0 int32
	var hs, ht, b1, hu, hv, b2, hw, hx, K, hy, hz, hA, b3, hB, hC, hD int32
	var ix, iy, hE, hF, b4, hG, hH, hI, hJ, hK, b5, hL, hM, L, b6, hN int32
	var iz, hO, iA, N, hP, hQ, i, O, hR, iB, hS int32
	hT = m.G0
	f = hT - 16
	m.G0 = f
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b7
	if l3 != 0 {
		b = l0 + 128
		b8 = 1073741824
		if uint32(b8) <= uint32(l3) {
			b9 = b8
		} else {
			b9 = l3
		}
		d = l0 + 32
		P = l1
		Q = l2
		R = l3
		S = b9
		j = P
		k = Q
		ca = R
		e = S
		for {
			hU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
			cb = 1
			hV = m.G0
			c = hV - 16
			m.G0 = c
			cc = f + 12
			cd = *(*int32)(unsafe.Add(a, uint32(cc)))
			if cd < 0 {
				i = -1
			} else {
				l = cd & 7
				if int32(uint32(hU)>>(uint(cb)%32))&cb != 0 {
					if e == 0 {
						i = l
					} else {
						n = l
						T = k
						U = j
						ce = e
						for {
							if n == 0 {
								V = *(*int32)(unsafe.Add(a, uint32(d)))
								o = 16
								cf = -16711936
								g = 8
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((V^base.I32_rotr(V, o))&cf)>>(uint(g)%32)) ^ base.I32_rotr(V, g)
								W = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((W^base.I32_rotr(W, o))&cf)>>(uint(g)%32)) ^ base.I32_rotr(W, g)
								p = c + g
								cg = *(*int32)(unsafe.Add(a, uint32(p)+4))
								ch = *(*int32)(unsafe.Add(a, uint32(b)))
								ci = *(*int32)(unsafe.Add(a, uint32(p)))
								cj = int32(uint32(ci) >> (uint(o) % 32))
								X = ch * cj
								if X != 0 {
									ck = 16
									cl = X&65535 - int32(uint32(X)>>(uint(ck)%32))
									Y = cl - int32(uint32(cl)>>(uint(ck)%32))
								} else {
									Y = 1 - (cj + ch)
								}
								hW = *(*int32)(unsafe.Add(a, uint32(b)+8))
								cm = hW + int32(uint32(cg)>>(uint(o)%32))
								hX = *(*int32)(unsafe.Add(a, uint32(b)+4))
								cn = *(*int32)(unsafe.Add(a, uint32(b)+12))
								co = cg & 65535
								Z = cn * co
								if Z != 0 {
									cp = 16
									cq = Z&65535 - int32(uint32(Z)>>(uint(cp)%32))
									aa = cq - int32(uint32(cq)>>(uint(cp)%32))
								} else {
									aa = 1 - (cn + co)
								}
								cr = hX + ci
								cs = *(*int32)(unsafe.Add(a, uint32(b)+16))
								ct = (Y ^ cm) & 65535
								ab = cs * ct
								if ab != 0 {
									cu = 16
									cv = ab&65535 - int32(uint32(ab)>>(uint(cu)%32))
									ac = cv - int32(uint32(cv)>>(uint(cu)%32))
								} else {
									ac = 1 - (cs + ct)
								}
								cw = (aa ^ cr + ac) & 65535
								cx = *(*int32)(unsafe.Add(a, uint32(b)+20))
								ad = cw * cx
								if ad != 0 {
									cy = 16
									cz = ad&65535 - int32(uint32(ad)>>(uint(cy)%32))
									q = cz - int32(uint32(cz)>>(uint(cy)%32))
								} else {
									q = 1 - (cw + cx)
								}
								cA = q + ac
								cB = (q ^ Y) & 65535
								cC = *(*int32)(unsafe.Add(a, uint32(b)+24))
								ae = cB * cC
								if ae != 0 {
									cD = 16
									cE = ae&65535 - int32(uint32(ae)>>(uint(cD)%32))
									af = cE - int32(uint32(cE)>>(uint(cD)%32))
								} else {
									af = 1 - (cB + cC)
								}
								hY = *(*int32)(unsafe.Add(a, uint32(b)+32))
								cF = hY + (cA ^ cr)
								hZ = *(*int32)(unsafe.Add(a, uint32(b)+28))
								cG = *(*int32)(unsafe.Add(a, uint32(b)+36))
								cH = (cA ^ aa) & 65535
								ag = cG * cH
								if ag != 0 {
									cI = 16
									cJ = ag&65535 - int32(uint32(ag)>>(uint(cI)%32))
									ah = cJ - int32(uint32(cJ)>>(uint(cI)%32))
								} else {
									ah = 1 - (cG + cH)
								}
								cK = q ^ cm + hZ
								cL = *(*int32)(unsafe.Add(a, uint32(b)+40))
								cM = (af ^ cF) & 65535
								ai = cL * cM
								if ai != 0 {
									cN = 16
									cO = ai&65535 - int32(uint32(ai)>>(uint(cN)%32))
									aj = cO - int32(uint32(cO)>>(uint(cN)%32))
								} else {
									aj = 1 - (cL + cM)
								}
								cP = (ah ^ cK + aj) & 65535
								cQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
								ak = cP * cQ
								if ak != 0 {
									cR = 16
									cS = ak&65535 - int32(uint32(ak)>>(uint(cR)%32))
									r = cS - int32(uint32(cS)>>(uint(cR)%32))
								} else {
									r = 1 - (cP + cQ)
								}
								cT = r + aj
								cU = (r ^ af) & 65535
								cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
								al = cU * cV
								if al != 0 {
									cW = 16
									cX = al&65535 - int32(uint32(al)>>(uint(cW)%32))
									am = cX - int32(uint32(cX)>>(uint(cW)%32))
								} else {
									am = 1 - (cU + cV)
								}
								h0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
								cY = h0 + (cT ^ cK)
								h1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
								cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
								c0 = (cT ^ ah) & 65535
								an = cZ * c0
								if an != 0 {
									c1 = 16
									c2 = an&65535 - int32(uint32(an)>>(uint(c1)%32))
									ao = c2 - int32(uint32(c2)>>(uint(c1)%32))
								} else {
									ao = 1 - (cZ + c0)
								}
								c3 = r ^ cF + h1
								c4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
								c5 = (am ^ cY) & 65535
								ap = c4 * c5
								if ap != 0 {
									c6 = 16
									c7 = ap&65535 - int32(uint32(ap)>>(uint(c6)%32))
									aq = c7 - int32(uint32(c7)>>(uint(c6)%32))
								} else {
									aq = 1 - (c4 + c5)
								}
								c8 = (ao ^ c3 + aq) & 65535
								c9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
								ar = c8 * c9
								if ar != 0 {
									da = 16
									db = ar&65535 - int32(uint32(ar)>>(uint(da)%32))
									s = db - int32(uint32(db)>>(uint(da)%32))
								} else {
									s = 1 - (c8 + c9)
								}
								dc = s + aq
								dd = (s ^ am) & 65535
								de = *(*int32)(unsafe.Add(a, uint32(b)+72))
								as = dd * de
								if as != 0 {
									df = 16
									dg = as&65535 - int32(uint32(as)>>(uint(df)%32))
									at = dg - int32(uint32(dg)>>(uint(df)%32))
								} else {
									at = 1 - (dd + de)
								}
								h2 = *(*int32)(unsafe.Add(a, uint32(b)+80))
								dh = h2 + (dc ^ c3)
								h3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
								di = *(*int32)(unsafe.Add(a, uint32(b)+84))
								dj = (dc ^ ao) & 65535
								au = di * dj
								if au != 0 {
									dk = 16
									dl = au&65535 - int32(uint32(au)>>(uint(dk)%32))
									av = dl - int32(uint32(dl)>>(uint(dk)%32))
								} else {
									av = 1 - (di + dj)
								}
								dm = s ^ cY + h3
								dn = *(*int32)(unsafe.Add(a, uint32(b)+88))
								do = (at ^ dh) & 65535
								aw = dn * do
								if aw != 0 {
									dp = 16
									dq = aw&65535 - int32(uint32(aw)>>(uint(dp)%32))
									ax = dq - int32(uint32(dq)>>(uint(dp)%32))
								} else {
									ax = 1 - (dn + do)
								}
								dr = (av ^ dm + ax) & 65535
								ds = *(*int32)(unsafe.Add(a, uint32(b)+92))
								ay = dr * ds
								if ay != 0 {
									dt = 16
									du = ay&65535 - int32(uint32(ay)>>(uint(dt)%32))
									t = du - int32(uint32(du)>>(uint(dt)%32))
								} else {
									t = 1 - (dr + ds)
								}
								dv = t + ax
								dw = (t ^ at) & 65535
								dx = *(*int32)(unsafe.Add(a, uint32(b)+96))
								az = dw * dx
								if az != 0 {
									dy = 16
									dz = az&65535 - int32(uint32(az)>>(uint(dy)%32))
									aA = dz - int32(uint32(dz)>>(uint(dy)%32))
								} else {
									aA = 1 - (dw + dx)
								}
								h4 = *(*int32)(unsafe.Add(a, uint32(b)+104))
								dA = h4 + (dv ^ dm)
								h5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
								dB = *(*int32)(unsafe.Add(a, uint32(b)+108))
								dC = (dv ^ av) & 65535
								aB = dB * dC
								if aB != 0 {
									dD = 16
									dE = aB&65535 - int32(uint32(aB)>>(uint(dD)%32))
									aC = dE - int32(uint32(dE)>>(uint(dD)%32))
								} else {
									aC = 1 - (dB + dC)
								}
								dF = t ^ dh + h5
								dG = *(*int32)(unsafe.Add(a, uint32(b)+112))
								dH = (aA ^ dA) & 65535
								aD = dG * dH
								if aD != 0 {
									dI = 16
									dJ = aD&65535 - int32(uint32(aD)>>(uint(dI)%32))
									aE = dJ - int32(uint32(dJ)>>(uint(dI)%32))
								} else {
									aE = 1 - (dG + dH)
								}
								dK = (aC ^ dF + aE) & 65535
								dL = *(*int32)(unsafe.Add(a, uint32(b)+116))
								aF = dK * dL
								if aF != 0 {
									dM = 16
									dN = aF&65535 - int32(uint32(aF)>>(uint(dM)%32))
									u = dN - int32(uint32(dN)>>(uint(dM)%32))
								} else {
									u = 1 - (dK + dL)
								}
								dO = u + aE
								dP = (u ^ aA) & 65535
								dQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
								aG = dP * dQ
								if aG != 0 {
									dR = 16
									dS = aG&65535 - int32(uint32(aG)>>(uint(dR)%32))
									aH = dS - int32(uint32(dS)>>(uint(dR)%32))
								} else {
									aH = 1 - (dP + dQ)
								}
								h6 = *(*int32)(unsafe.Add(a, uint32(b)+128))
								dT = h6 + (dO ^ dF)
								h7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
								dU = *(*int32)(unsafe.Add(a, uint32(b)+132))
								dV = (dO ^ aC) & 65535
								aI = dU * dV
								if aI != 0 {
									dW = 16
									dX = aI&65535 - int32(uint32(aI)>>(uint(dW)%32))
									aJ = dX - int32(uint32(dX)>>(uint(dW)%32))
								} else {
									aJ = 1 - (dU + dV)
								}
								dY = u ^ dA + h7
								dZ = *(*int32)(unsafe.Add(a, uint32(b)+136))
								d0 = (aH ^ dT) & 65535
								aK = dZ * d0
								if aK != 0 {
									d1 = 16
									d2 = aK&65535 - int32(uint32(aK)>>(uint(d1)%32))
									aL = d2 - int32(uint32(d2)>>(uint(d1)%32))
								} else {
									aL = 1 - (dZ + d0)
								}
								d3 = (aJ ^ dY + aL) & 65535
								d4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
								aM = d3 * d4
								if aM != 0 {
									d5 = 16
									d6 = aM&65535 - int32(uint32(aM)>>(uint(d5)%32))
									v = d6 - int32(uint32(d6)>>(uint(d5)%32))
								} else {
									v = 1 - (d3 + d4)
								}
								d7 = v + aL
								d8 = (v ^ aH) & 65535
								d9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
								aN = d8 * d9
								if aN != 0 {
									ea = 16
									eb = aN&65535 - int32(uint32(aN)>>(uint(ea)%32))
									aO = eb - int32(uint32(eb)>>(uint(ea)%32))
								} else {
									aO = 1 - (d8 + d9)
								}
								h8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
								ec = h8 + (d7 ^ dY)
								h9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
								ed = *(*int32)(unsafe.Add(a, uint32(b)+156))
								ee = (d7 ^ aJ) & 65535
								aP = ed * ee
								if aP != 0 {
									ef = 16
									eg = aP&65535 - int32(uint32(aP)>>(uint(ef)%32))
									aQ = eg - int32(uint32(eg)>>(uint(ef)%32))
								} else {
									aQ = 1 - (ed + ee)
								}
								eh = v ^ dT + h9
								ei = *(*int32)(unsafe.Add(a, uint32(b)+160))
								ej = (aO ^ ec) & 65535
								aR = ei * ej
								if aR != 0 {
									ek = 16
									el = aR&65535 - int32(uint32(aR)>>(uint(ek)%32))
									aS = el - int32(uint32(el)>>(uint(ek)%32))
								} else {
									aS = 1 - (ei + ej)
								}
								em = (aQ ^ eh + aS) & 65535
								en = *(*int32)(unsafe.Add(a, uint32(b)+164))
								aT = em * en
								if aT != 0 {
									eo = 16
									ep = aT&65535 - int32(uint32(aT)>>(uint(eo)%32))
									w = ep - int32(uint32(ep)>>(uint(eo)%32))
								} else {
									w = 1 - (em + en)
								}
								eq = w + aS
								er = (w ^ aO) & 65535
								es = *(*int32)(unsafe.Add(a, uint32(b)+168))
								aU = er * es
								if aU != 0 {
									et = 16
									eu = aU&65535 - int32(uint32(aU)>>(uint(et)%32))
									aV = eu - int32(uint32(eu)>>(uint(et)%32))
								} else {
									aV = 1 - (er + es)
								}
								ia = *(*int32)(unsafe.Add(a, uint32(b)+176))
								ev = ia + (eq ^ eh)
								ib = *(*int32)(unsafe.Add(a, uint32(b)+172))
								ew = *(*int32)(unsafe.Add(a, uint32(b)+180))
								ex = (eq ^ aQ) & 65535
								aW = ew * ex
								if aW != 0 {
									ey = 16
									ez = aW&65535 - int32(uint32(aW)>>(uint(ey)%32))
									aX = ez - int32(uint32(ez)>>(uint(ey)%32))
								} else {
									aX = 1 - (ew + ex)
								}
								eA = w ^ ec + ib
								eB = *(*int32)(unsafe.Add(a, uint32(b)+184))
								eC = (aV ^ ev) & 65535
								aY = eB * eC
								if aY != 0 {
									eD = 16
									eE = aY&65535 - int32(uint32(aY)>>(uint(eD)%32))
									aZ = eE - int32(uint32(eE)>>(uint(eD)%32))
								} else {
									aZ = 1 - (eB + eC)
								}
								eF = (aX ^ eA + aZ) & 65535
								eG = *(*int32)(unsafe.Add(a, uint32(b)+188))
								a0 = eF * eG
								if a0 != 0 {
									eH = 16
									eI = a0&65535 - int32(uint32(a0)>>(uint(eH)%32))
									x = eI - int32(uint32(eI)>>(uint(eH)%32))
								} else {
									x = 1 - (eF + eG)
								}
								eJ = x + aZ
								eK = (x ^ aV) & 65535
								eL = *(*int32)(unsafe.Add(a, uint32(b)+192))
								a1 = eK * eL
								if a1 != 0 {
									eM = 16
									eN = a1&65535 - int32(uint32(a1)>>(uint(eM)%32))
									eO = eN - int32(uint32(eN)>>(uint(eM)%32))
								} else {
									eO = 1 - (eK + eL)
								}
								ic = *(*int32)(unsafe.Add(a, uint32(b)+200))
								id = *(*int32)(unsafe.Add(a, uint32(b)+196))
								eP = *(*int32)(unsafe.Add(a, uint32(b)+204))
								eQ = (eJ ^ aX) & 65535
								a2 = eP * eQ
								if a2 != 0 {
									eR = 16
									eS = a2&65535 - int32(uint32(a2)>>(uint(eR)%32))
									eT = eS - int32(uint32(eS)>>(uint(eR)%32))
								} else {
									eT = 1 - (eQ + eP)
								}
								eU = 65535
								eV = 16
								*(*int32)(unsafe.Add(a, uint32(p)+4)) = eT&eU | (ic+(x^ev))<<(uint(eV)%32)
								*(*int32)(unsafe.Add(a, uint32(p))) = (id+(eJ^eA))&eU | eO<<(uint(eV)%32)
								a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
								eW = 16
								eX = -16711936
								y = 8
								*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32((a3^base.I32_rotr(a3, eW))&eX)>>(uint(y)%32)) ^ base.I32_rotr(a3, y)
								a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32((a4^base.I32_rotr(a4, eW))&eX)>>(uint(y)%32)) ^ base.I32_rotr(a4, y)
							} else {
							}
							eY = n + d
							ie = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
							ig = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
							eZ = ie ^ ig
							*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(eZ)
							*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(eZ)
							z = 1
							e0 = (n + z) & 7
							e1 = ce - z
							if e1 != 0 {
								n = e0
								T = T + z
								U = U + z
								ce = e1
								continue
							}
							break
							break
						}
						i = e0
					}
				} else {
					if e == 0 {
						i = l
					} else {
						A = l
						a5 = k
						a6 = j
						e2 = e
						for {
							if A == 0 {
								a7 = *(*int32)(unsafe.Add(a, uint32(d)))
								B = 16
								e3 = -16711936
								h = 8
								*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((a7^base.I32_rotr(a7, B))&e3)>>(uint(h)%32)) ^ base.I32_rotr(a7, h)
								a8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
								*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((a8^base.I32_rotr(a8, B))&e3)>>(uint(h)%32)) ^ base.I32_rotr(a8, h)
								C = c + h
								e4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
								e5 = *(*int32)(unsafe.Add(a, uint32(b)))
								e6 = *(*int32)(unsafe.Add(a, uint32(C)))
								e7 = int32(uint32(e6) >> (uint(B) % 32))
								a9 = e5 * e7
								if a9 != 0 {
									e8 = 16
									e9 = a9&65535 - int32(uint32(a9)>>(uint(e8)%32))
									ba = e9 - int32(uint32(e9)>>(uint(e8)%32))
								} else {
									ba = 1 - (e7 + e5)
								}
								ih = *(*int32)(unsafe.Add(a, uint32(b)+8))
								fa = ih + int32(uint32(e4)>>(uint(B)%32))
								ii = *(*int32)(unsafe.Add(a, uint32(b)+4))
								fb = *(*int32)(unsafe.Add(a, uint32(b)+12))
								fc = e4 & 65535
								bb = fb * fc
								if bb != 0 {
									fd = 16
									fe = bb&65535 - int32(uint32(bb)>>(uint(fd)%32))
									bc = fe - int32(uint32(fe)>>(uint(fd)%32))
								} else {
									bc = 1 - (fb + fc)
								}
								ff = ii + e6
								fg = *(*int32)(unsafe.Add(a, uint32(b)+16))
								fh = (ba ^ fa) & 65535
								bd = fg * fh
								if bd != 0 {
									fi = 16
									fj = bd&65535 - int32(uint32(bd)>>(uint(fi)%32))
									be = fj - int32(uint32(fj)>>(uint(fi)%32))
								} else {
									be = 1 - (fg + fh)
								}
								fk = (bc ^ ff + be) & 65535
								fl = *(*int32)(unsafe.Add(a, uint32(b)+20))
								bf = fk * fl
								if bf != 0 {
									fm = 16
									fn = bf&65535 - int32(uint32(bf)>>(uint(fm)%32))
									D = fn - int32(uint32(fn)>>(uint(fm)%32))
								} else {
									D = 1 - (fk + fl)
								}
								fo = D + be
								fp = (D ^ ba) & 65535
								fq = *(*int32)(unsafe.Add(a, uint32(b)+24))
								bg = fp * fq
								if bg != 0 {
									fr = 16
									fs = bg&65535 - int32(uint32(bg)>>(uint(fr)%32))
									bh = fs - int32(uint32(fs)>>(uint(fr)%32))
								} else {
									bh = 1 - (fp + fq)
								}
								ij = *(*int32)(unsafe.Add(a, uint32(b)+32))
								ft = ij + (fo ^ ff)
								ik = *(*int32)(unsafe.Add(a, uint32(b)+28))
								fu = *(*int32)(unsafe.Add(a, uint32(b)+36))
								fv = (fo ^ bc) & 65535
								bi = fu * fv
								if bi != 0 {
									fw = 16
									fx = bi&65535 - int32(uint32(bi)>>(uint(fw)%32))
									bj = fx - int32(uint32(fx)>>(uint(fw)%32))
								} else {
									bj = 1 - (fu + fv)
								}
								fy = D ^ fa + ik
								fz = *(*int32)(unsafe.Add(a, uint32(b)+40))
								fA = (bh ^ ft) & 65535
								bk = fz * fA
								if bk != 0 {
									fB = 16
									fC = bk&65535 - int32(uint32(bk)>>(uint(fB)%32))
									bl = fC - int32(uint32(fC)>>(uint(fB)%32))
								} else {
									bl = 1 - (fz + fA)
								}
								fD = (bj ^ fy + bl) & 65535
								fE = *(*int32)(unsafe.Add(a, uint32(b)+44))
								bm = fD * fE
								if bm != 0 {
									fF = 16
									fG = bm&65535 - int32(uint32(bm)>>(uint(fF)%32))
									E = fG - int32(uint32(fG)>>(uint(fF)%32))
								} else {
									E = 1 - (fD + fE)
								}
								fH = E + bl
								fI = (E ^ bh) & 65535
								fJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
								bn = fI * fJ
								if bn != 0 {
									fK = 16
									fL = bn&65535 - int32(uint32(bn)>>(uint(fK)%32))
									bo = fL - int32(uint32(fL)>>(uint(fK)%32))
								} else {
									bo = 1 - (fI + fJ)
								}
								il = *(*int32)(unsafe.Add(a, uint32(b)+56))
								fM = il + (fH ^ fy)
								im = *(*int32)(unsafe.Add(a, uint32(b)+52))
								fN = *(*int32)(unsafe.Add(a, uint32(b)+60))
								fO = (fH ^ bj) & 65535
								bp = fN * fO
								if bp != 0 {
									fP = 16
									fQ = bp&65535 - int32(uint32(bp)>>(uint(fP)%32))
									bq = fQ - int32(uint32(fQ)>>(uint(fP)%32))
								} else {
									bq = 1 - (fN + fO)
								}
								fR = E ^ ft + im
								fS = *(*int32)(unsafe.Add(a, uint32(b)+64))
								fT = (bo ^ fM) & 65535
								br = fS * fT
								if br != 0 {
									fU = 16
									fV = br&65535 - int32(uint32(br)>>(uint(fU)%32))
									bs = fV - int32(uint32(fV)>>(uint(fU)%32))
								} else {
									bs = 1 - (fS + fT)
								}
								fW = (bq ^ fR + bs) & 65535
								fX = *(*int32)(unsafe.Add(a, uint32(b)+68))
								bt = fW * fX
								if bt != 0 {
									fY = 16
									fZ = bt&65535 - int32(uint32(bt)>>(uint(fY)%32))
									F = fZ - int32(uint32(fZ)>>(uint(fY)%32))
								} else {
									F = 1 - (fW + fX)
								}
								f0 = F + bs
								f1 = (F ^ bo) & 65535
								f2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
								bu = f1 * f2
								if bu != 0 {
									f3 = 16
									f4 = bu&65535 - int32(uint32(bu)>>(uint(f3)%32))
									bv = f4 - int32(uint32(f4)>>(uint(f3)%32))
								} else {
									bv = 1 - (f1 + f2)
								}
								in = *(*int32)(unsafe.Add(a, uint32(b)+80))
								f5 = in + (f0 ^ fR)
								io = *(*int32)(unsafe.Add(a, uint32(b)+76))
								f6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
								f7 = (f0 ^ bq) & 65535
								bw = f6 * f7
								if bw != 0 {
									f8 = 16
									f9 = bw&65535 - int32(uint32(bw)>>(uint(f8)%32))
									bx = f9 - int32(uint32(f9)>>(uint(f8)%32))
								} else {
									bx = 1 - (f6 + f7)
								}
								ga = F ^ fM + io
								gb = *(*int32)(unsafe.Add(a, uint32(b)+88))
								gc = (bv ^ f5) & 65535
								by = gb * gc
								if by != 0 {
									gd = 16
									ge = by&65535 - int32(uint32(by)>>(uint(gd)%32))
									bz = ge - int32(uint32(ge)>>(uint(gd)%32))
								} else {
									bz = 1 - (gb + gc)
								}
								gf = (bx ^ ga + bz) & 65535
								gg = *(*int32)(unsafe.Add(a, uint32(b)+92))
								bA = gf * gg
								if bA != 0 {
									gh = 16
									gi = bA&65535 - int32(uint32(bA)>>(uint(gh)%32))
									G = gi - int32(uint32(gi)>>(uint(gh)%32))
								} else {
									G = 1 - (gf + gg)
								}
								gj = G + bz
								gk = (G ^ bv) & 65535
								gl = *(*int32)(unsafe.Add(a, uint32(b)+96))
								bB = gk * gl
								if bB != 0 {
									gm = 16
									gn = bB&65535 - int32(uint32(bB)>>(uint(gm)%32))
									bC = gn - int32(uint32(gn)>>(uint(gm)%32))
								} else {
									bC = 1 - (gk + gl)
								}
								ip = *(*int32)(unsafe.Add(a, uint32(b)+104))
								gp = ip + (gj ^ ga)
								iq = *(*int32)(unsafe.Add(a, uint32(b)+100))
								gq = *(*int32)(unsafe.Add(a, uint32(b)+108))
								gr = (gj ^ bx) & 65535
								bD = gq * gr
								if bD != 0 {
									gs = 16
									gt = bD&65535 - int32(uint32(bD)>>(uint(gs)%32))
									bE = gt - int32(uint32(gt)>>(uint(gs)%32))
								} else {
									bE = 1 - (gq + gr)
								}
								gu = G ^ f5 + iq
								gv = *(*int32)(unsafe.Add(a, uint32(b)+112))
								gw = (bC ^ gp) & 65535
								bF = gv * gw
								if bF != 0 {
									gx = 16
									gy = bF&65535 - int32(uint32(bF)>>(uint(gx)%32))
									bG = gy - int32(uint32(gy)>>(uint(gx)%32))
								} else {
									bG = 1 - (gv + gw)
								}
								gz = (bE ^ gu + bG) & 65535
								gA = *(*int32)(unsafe.Add(a, uint32(b)+116))
								bH = gz * gA
								if bH != 0 {
									gB = 16
									gC = bH&65535 - int32(uint32(bH)>>(uint(gB)%32))
									H = gC - int32(uint32(gC)>>(uint(gB)%32))
								} else {
									H = 1 - (gz + gA)
								}
								gD = H + bG
								gE = (H ^ bC) & 65535
								gF = *(*int32)(unsafe.Add(a, uint32(b)+120))
								bI = gE * gF
								if bI != 0 {
									gG = 16
									gH = bI&65535 - int32(uint32(bI)>>(uint(gG)%32))
									bJ = gH - int32(uint32(gH)>>(uint(gG)%32))
								} else {
									bJ = 1 - (gE + gF)
								}
								ir = *(*int32)(unsafe.Add(a, uint32(b)+128))
								gI = ir + (gD ^ gu)
								is = *(*int32)(unsafe.Add(a, uint32(b)+124))
								gJ = *(*int32)(unsafe.Add(a, uint32(b)+132))
								gK = (gD ^ bE) & 65535
								bK = gJ * gK
								if bK != 0 {
									gL = 16
									gM = bK&65535 - int32(uint32(bK)>>(uint(gL)%32))
									bL = gM - int32(uint32(gM)>>(uint(gL)%32))
								} else {
									bL = 1 - (gJ + gK)
								}
								gN = H ^ gp + is
								gO = *(*int32)(unsafe.Add(a, uint32(b)+136))
								gP = (bJ ^ gI) & 65535
								bM = gO * gP
								if bM != 0 {
									gQ = 16
									gR = bM&65535 - int32(uint32(bM)>>(uint(gQ)%32))
									bN = gR - int32(uint32(gR)>>(uint(gQ)%32))
								} else {
									bN = 1 - (gO + gP)
								}
								gS = (bL ^ gN + bN) & 65535
								gT = *(*int32)(unsafe.Add(a, uint32(b)+140))
								bO = gS * gT
								if bO != 0 {
									gU = 16
									gV = bO&65535 - int32(uint32(bO)>>(uint(gU)%32))
									I = gV - int32(uint32(gV)>>(uint(gU)%32))
								} else {
									I = 1 - (gS + gT)
								}
								gW = I + bN
								gX = (I ^ bJ) & 65535
								gY = *(*int32)(unsafe.Add(a, uint32(b)+144))
								bP = gX * gY
								if bP != 0 {
									gZ = 16
									g0 = bP&65535 - int32(uint32(bP)>>(uint(gZ)%32))
									bQ = g0 - int32(uint32(g0)>>(uint(gZ)%32))
								} else {
									bQ = 1 - (gX + gY)
								}
								it = *(*int32)(unsafe.Add(a, uint32(b)+152))
								g1 = it + (gW ^ gN)
								iu = *(*int32)(unsafe.Add(a, uint32(b)+148))
								g2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
								g3 = (gW ^ bL) & 65535
								bR = g2 * g3
								if bR != 0 {
									g4 = 16
									g5 = bR&65535 - int32(uint32(bR)>>(uint(g4)%32))
									bS = g5 - int32(uint32(g5)>>(uint(g4)%32))
								} else {
									bS = 1 - (g2 + g3)
								}
								g6 = I ^ gI + iu
								g7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
								g8 = (bQ ^ g1) & 65535
								bT = g7 * g8
								if bT != 0 {
									g9 = 16
									ha = bT&65535 - int32(uint32(bT)>>(uint(g9)%32))
									bU = ha - int32(uint32(ha)>>(uint(g9)%32))
								} else {
									bU = 1 - (g7 + g8)
								}
								hb = (bS ^ g6 + bU) & 65535
								hc = *(*int32)(unsafe.Add(a, uint32(b)+164))
								bV = hb * hc
								if bV != 0 {
									hd = 16
									he = bV&65535 - int32(uint32(bV)>>(uint(hd)%32))
									J = he - int32(uint32(he)>>(uint(hd)%32))
								} else {
									J = 1 - (hb + hc)
								}
								hf = J + bU
								hg = (J ^ bQ) & 65535
								hh = *(*int32)(unsafe.Add(a, uint32(b)+168))
								bW = hg * hh
								if bW != 0 {
									hi = 16
									hj = bW&65535 - int32(uint32(bW)>>(uint(hi)%32))
									bX = hj - int32(uint32(hj)>>(uint(hi)%32))
								} else {
									bX = 1 - (hg + hh)
								}
								iv = *(*int32)(unsafe.Add(a, uint32(b)+176))
								hk = iv + (hf ^ g6)
								iw = *(*int32)(unsafe.Add(a, uint32(b)+172))
								hl = *(*int32)(unsafe.Add(a, uint32(b)+180))
								hm = (hf ^ bS) & 65535
								bY = hl * hm
								if bY != 0 {
									hn = 16
									ho = bY&65535 - int32(uint32(bY)>>(uint(hn)%32))
									bZ = ho - int32(uint32(ho)>>(uint(hn)%32))
								} else {
									bZ = 1 - (hl + hm)
								}
								hp = J ^ g1 + iw
								hq = *(*int32)(unsafe.Add(a, uint32(b)+184))
								hr = (bX ^ hk) & 65535
								b0 = hq * hr
								if b0 != 0 {
									hs = 16
									ht = b0&65535 - int32(uint32(b0)>>(uint(hs)%32))
									b1 = ht - int32(uint32(ht)>>(uint(hs)%32))
								} else {
									b1 = 1 - (hq + hr)
								}
								hu = (bZ ^ hp + b1) & 65535
								hv = *(*int32)(unsafe.Add(a, uint32(b)+188))
								b2 = hu * hv
								if b2 != 0 {
									hw = 16
									hx = b2&65535 - int32(uint32(b2)>>(uint(hw)%32))
									K = hx - int32(uint32(hx)>>(uint(hw)%32))
								} else {
									K = 1 - (hu + hv)
								}
								hy = K + b1
								hz = (K ^ bX) & 65535
								hA = *(*int32)(unsafe.Add(a, uint32(b)+192))
								b3 = hz * hA
								if b3 != 0 {
									hB = 16
									hC = b3&65535 - int32(uint32(b3)>>(uint(hB)%32))
									hD = hC - int32(uint32(hC)>>(uint(hB)%32))
								} else {
									hD = 1 - (hz + hA)
								}
								ix = *(*int32)(unsafe.Add(a, uint32(b)+200))
								iy = *(*int32)(unsafe.Add(a, uint32(b)+196))
								hE = *(*int32)(unsafe.Add(a, uint32(b)+204))
								hF = (hy ^ bZ) & 65535
								b4 = hE * hF
								if b4 != 0 {
									hG = 16
									hH = b4&65535 - int32(uint32(b4)>>(uint(hG)%32))
									hI = hH - int32(uint32(hH)>>(uint(hG)%32))
								} else {
									hI = 1 - (hF + hE)
								}
								hJ = 65535
								hK = 16
								*(*int32)(unsafe.Add(a, uint32(C)+4)) = hI&hJ | (ix+(K^hk))<<(uint(hK)%32)
								*(*int32)(unsafe.Add(a, uint32(C))) = (iy+(hy^hp))&hJ | hD<<(uint(hK)%32)
								b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
								hL = 16
								hM = -16711936
								L = 8
								*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32((b5^base.I32_rotr(b5, hL))&hM)>>(uint(L)%32)) ^ base.I32_rotr(b5, L)
								b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
								*(*int32)(unsafe.Add(a, uint32(d)+4)) = int32(uint32((b6^base.I32_rotr(b6, hL))&hM)>>(uint(L)%32)) ^ base.I32_rotr(b6, L)
							} else {
							}
							hN = A + d
							iz = int32(*(*uint8)(unsafe.Add(a, uint32(hN))))
							hO = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
							*(*uint8)(unsafe.Add(a, uint32(hN))) = uint8(hO)
							iA = hO ^ iz
							*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(iA)
							N = 1
							hP = (A + N) & 7
							hQ = e2 - N
							if hQ != 0 {
								A = hP
								a5 = a5 + N
								a6 = a6 + N
								e2 = hQ
								continue
							}
							break
							break
						}
						i = hP
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(cc))) = i
			m.G0 = c + 16
			O = ca - e
			if uint32(O) < uint32(e) {
				hR = O
			} else {
				hR = e
			}
			if O != 0 {
				P = j + e
				Q = k + e
				R = O
				S = hR
				j = P
				k = Q
				ca = R
				e = S
				continue
			}
			break
			break
		}
		iB = *(*int32)(unsafe.Add(a, uint32(f)+12))
		hS = iB
	} else {
		hS = b7
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = hS
	m.G0 = f + 16
	return 1
}
func Fn19707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, R, e, S, T, w, k, x, U, y, z, l, V, W, X, Y int32
	var Z, n, aa, o, A, p, B, ab, C, D, c, E, q, F, ac, G int32
	var H, d, ad, r, ae, h, af, ag, ah, ai, I, aj, f, ak, al, am int32
	var J, an, s, ao, ap, t, aq, i, ar, as, K, b, L, at, au, av int32
	var aw, ax, N, ay, O, u, az, aA, P, aB, aC, j, aD, aE, aF, aG int32
	var Q, aH, g int32
	v = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	S = Fn17549(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto e
	}
	k = l1
	x = w
l:
	U = Fn27948(m, 8507517, x)
	a = m.M
	if U == 0 {
		goto m
	}
	y = k + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		k = y
		x = z
		goto l
	}
e:
	l = 0
n:
	if l == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	W = Fn15914(m, l, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto f
	}
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8988578, 115, 8530555)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 104, n, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = n
c:
	m.G0 = e + 16
	return g
b:
	g = 0
	goto c
a:
	return 0
f:
	o = 1
	if l1 == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto g
	}
	p = l1
	B = A
o:
	ab = Fn27948(m, 8531404, B)
	a = m.M
	if ab == 0 {
		goto p
	}
	C = p + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		p = C
		B = D
		goto o
	}
g:
	c = 0
q:
	if l1 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		goto h
	}
	q = l1
	F = E
r:
	ac = Fn27948(m, 8699659, F)
	a = m.M
	if ac == 0 {
		goto s
	}
	G = q + 20
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		q = G
		F = H
		goto r
	}
h:
	d = 0
t:
	if c|d == 0 {
		g = o
		goto c
	}
	if c != 0 {
		goto u
	}
	r = v
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	if d != 0 {
		goto w
	}
	h = v
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	if c != 0 {
		goto y
	}
z:
	if d == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ag == 5 {
		goto i
	}
A:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8988578, 131, 8530555)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	I = 0
	Fn14961(m, 57, 104, I, I)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
m:
	l = k
	goto n
p:
	c = p
	goto q
s:
	d = q
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = ad
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = ae
	goto x
i:
	f = Fn14131(m, 23328344)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if f == 0 {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if s != 40 {
		goto C
	}
	i = 160
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	as = m.G0
	K = 32
	b = as - K
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + K
	L = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + L
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	at = Fn14071(m, 23375628, b+20, b+28)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	m.G0 = b + 32
	if at == 0 {
		goto D
	}
	if r != 0 {
		goto E
	}
	O = 0
F:
	u = Fn14155(m, f, O)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	if u < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
j:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if h != aA {
		goto G
	}
	j = u
H:
	if d == 0 {
		goto k
	}
	if j < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	Fn14156(m, f)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	g = o
	goto c
y:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 5 {
		goto A
	}
	goto z
B:
	Fn14959(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn14960(m, 8988578, 135, 8530555)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	J = 0
	Fn14961(m, 57, 524301, J, J)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
I:
	Fn14959(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	Fn14960(m, 8988578, 70, 8969012)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 57, 153, t, t)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	i = t
	goto d
C:
	if s == 128 {
		goto J
	}
	if s != 64 {
		goto I
	}
	i = 120
	goto d
J:
	i = 58
	goto d
D:
	Fn14156(m, f)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	Fn14960(m, 8988578, 144, 8530555)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 57, 524301, N, N)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
E:
	O = e + 12
	goto F
G:
	if h != 0 {
		goto K
	}
	P = 0
L:
	aB = Fn14155(m, f, P)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	j = aB
	goto H
K:
	P = e + 8
	goto L
k:
	Fn14156(m, f)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if 0 <= j {
		g = o
		goto c
	}
	Fn14959(m)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Fn14960(m, 8988578, 167, 8530555)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Q = 0
	Fn14961(m, 57, 104, Q, Q)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn19814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Q, y, E, c, d, e, o, p, f, g, h, q, r, R, S int32
	var T, F, G, U, B, V, W, z, X, Y, Z, s, i, j, t, u int32
	var v, k, l, H, I, w, x, C, D, J, aa, K, ab, ac, ad, ae int32
	var af, L, ag, N, ah, ai, aj, ak, A, al, am, an, O, ao, P, ap int32
	var aq, ar, as, n int32
	b = 0
	Q = m.G0
	y = Q - 16
	m.G0 = y
	if l0 == b {
		goto f
	}
	if l1 == 0 {
		w = b
		x = b
		C = b
		D = b
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		w = b
		x = b
		C = b
		D = b
		goto h
	}
	c = l1
	d = E
	e = b
	o = b
	p = b
	f = b
	g = b
	h = b
	q = b
	r = b
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch R - 100 {
	case 0:
		goto k
	default:
		s = e
		i = o
		j = p
		t = f
		u = g
		v = h
		k = q
		l = r
	case 12:
		goto l
	case 15:
		goto m
	}
c:
	H = c + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		c = H
		d = I
		e = s
		o = i
		p = j
		f = t
		g = u
		h = v
		q = k
		r = l
		goto j
	}
	w = i
	x = j
	C = k
	D = l
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if J == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = aa
o:
	ab = Fn17074(m, l0+20, C, D, K)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		n = b
		goto b
	}
	if w == 0 {
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15843(m, ad, ae, 8984087, 122)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	L = l0 + 4
	ag = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ag == 0 {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ai == 0 {
		goto g
	}
	aj = Fn15926(m, w, L, 0, l0+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		n = b
		goto b
	}
g:
	A = 1
	if x == 0 {
		n = A
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, al, am, 8984087, 122)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	O = l0 + 12
	ao = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if ao == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aq == 0 {
		n = A
		goto b
	}
	ar = Fn15926(m, x, O, 0, l0+16)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar != 0 {
		n = A
		goto b
	}
f:
	n = 0
b:
	m.G0 = y + 16
	return n
d:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8966505, z, 8611411)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	Fn14961(m, 57, 252, 8908320, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto f
r:
	if h == 0 {
		s = e
		i = o
		j = c
		t = f
		u = g
		v = c
		k = q
		l = r
		goto c
	}
	z = 86
	goto d
e:
	s = e
	i = o
	j = p
	t = f
	u = g
	v = h
	k = q
	l = r
	goto c
m:
	W = Fn27948(m, 8473149, d+1)
	a = m.M
	if W == 0 {
		goto r
	}
	goto e
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch T - 97 {
	case 0:
		goto s
	default:
		s = e
		i = o
		j = p
		t = f
		u = g
		v = h
		k = q
		l = r
		goto c
	case 17:
		goto t
	}
k:
	S = Fn27948(m, 8445567, d+1)
	a = m.M
	if S != 0 {
		goto e
	}
	if e == 0 {
		s = c
		i = o
		j = p
		t = f
		u = g
		v = h
		k = c
		l = r
		goto c
	}
	z = 48
	goto d
t:
	V = Fn27948(m, 8549526, d+2)
	a = m.M
	if V != 0 {
		goto e
	}
	if g == 0 {
		s = e
		i = o
		j = p
		t = f
		u = c
		v = h
		k = q
		l = c
		goto c
	}
	z = 74
	goto d
s:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if F != 115 {
		goto u
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if G != 115 {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = U
i:
	if B != 0 {
		goto e
	}
	if f == 0 {
		s = e
		i = c
		j = p
		t = c
		u = g
		v = h
		k = q
		l = r
		goto c
	}
	z = 63
	goto d
u:
	B = 115 - F
	goto i
v:
	B = 115 - G
	goto i
a:
	return 0
n:
	K = 0
	goto o
p:
	N = Fn15838(m, 1, 8984087, 127)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if N != 0 {
		goto g
	}
	n = b
	goto b
q:
	P = Fn15838(m, 1, 8984087, 127)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if P == 0 {
		goto f
	}
	n = A
	goto b
}
func Fn20195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var W, b, s, e, X, Y, t, j, Z, u, k, l, g, n, o, h int32
	var v, w, x, aa, p, y, d, ab, ac, z, A, ad, ae, B, af, C int32
	var D, q, E, F, f, r, c, ag, ah, ai, aj, ak, al, am, an, G int32
	var H, I, J, K, ao, L, N, O, P, Q, ap, R, S, T, aq, U int32
	var V, i int32
	W = m.G0
	b = W - 48
	m.G0 = b
	s = l1 + 33
	e = int32(uint32(s) >> 12)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e < X {
		goto g
	}
h:
	j = Fn20188(m, l0, e, b+28)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u == 0 {
		goto i
	}
	k = j
	l = u
j:
	if e != 0 {
		goto k
	}
	g = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	if k != 0 {
		i = k
		goto c
	}
	if e != 0 {
		goto m
	}
	n = 136
n:
	o = l + n
	h = l1 - g
	if h != 1 {
		goto d
	}
	v = 32768 - n
	if v == 0 {
		goto d
	}
	base.MemoryFill(m, o, int32(0), v)
d:
	w = l + 16384
	x = h - 1
	aa = *(*int32)(unsafe.Add(a, uint32(o+x<<2)))
	if aa == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if p == 0 {
		goto a
	}
	y = p + 33
	d = int32(uint32(y) >> 12)
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab <= d {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, uint32(ac+d<<2)))
	if z == 0 {
		goto e
	}
	if d != 0 {
		goto o
	}
	A = 136
p:
	D = p
	q = z
	E = A
q:
	if d != 0 {
		goto r
	}
	F = 0
s:
	f = D - F
	r = 0
t:
	c = r + q
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))))
	if f < ag {
		goto u
	}
v:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	if f < ai {
		goto w
	}
x:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))))
	if f < ak {
		goto y
	}
z:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))))
	if f < am {
		goto A
	}
B:
	G = r + 8
	if G != 16384 {
		r = G
		goto t
	}
	H = f<<2 + E
	I = 16384 - H
	if I == 0 {
		goto a
	}
	base.MemoryFill(m, H+q, int32(0), I)
a:
	J = l2 * 383 & 8191
	K = w + J<<1
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if ao == 0 {
		S = K
		goto f
	}
	if h == 0 {
		goto C
	}
	L = g - l1
	N = J
D:
	O = 1
	P = (N + O) & 8191
	Q = w + P<<(uint(O)%32)
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if ap == 0 {
		S = Q
		goto f
	}
	R = L + 1
	if R != 0 {
		L = R
		N = P
		goto D
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 68859
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	T = 11
	Fn19851(m, T, 9005116, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	i = T
c:
	m.G0 = b + 48
	return i
i:
	U = 1
	if uint32(j) <= uint32(U) {
		goto E
	}
	V = j
F:
	i = V
	goto c
g:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = *(*int32)(unsafe.Add(a, uint32(Y+e<<2)))
	if t != 0 {
		k = 0
		l = t
		goto j
	}
	goto h
b:
	return 0
k:
	g = s&-4096 - 34
	goto l
m:
	n = 0
	goto n
e:
	ad = Fn20188(m, l0, d, b+40)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if B == 0 {
		goto a
	}
	if ad != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if d != 0 {
		goto G
	}
	C = 136
H:
	D = af
	q = B
	E = C
	goto q
o:
	A = 0
	goto p
G:
	C = 0
	goto H
r:
	F = y&-4096 - 34
	goto s
u:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = uint16(ah)
	goto v
w:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = uint16(aj)
	goto x
y:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = uint16(al)
	goto z
A:
	an = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = uint16(an)
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(o+x&4095<<2))) = l2
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(h)
	i = 0
	goto c
E:
	V = U
	goto F
}
func Fn20270(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, c, g, i, s, G, H, t, j, I, d, u, J, K, L, N int32
	var v, O, k, P, l, Q, R, w, x, S, T, y, U, V, e, W int32
	var h, X, Y, Z, aa, n, z, ab, o, A, ac, ad, ae, af, ag, ah int32
	var ai, aj, B, ak, p, al, q, C, am, f, an, ao, ap, r, aq, D int32
	var E, ar, as, at, b int32
	F = m.G0
	c = F - 16
	m.G0 = c
	g = l0 + 70
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if i == 0 {
		goto c
	}
	if 3 <= uint32(i) {
		goto g
	}
	t = i
h:
	switch t&255 - 1 {
	case 0:
		b = 101
		goto a
	case 1:
		goto i
	default:
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	u = *(*int32)(unsafe.Add(a, _consts[82]))
	if u == 0 {
		goto d
	}
	J = m.T0[u].(func(*base.Module, int32) int32)(m, 412)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J == 0 {
		goto d
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(L)
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 79673
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	v = 11
	Fn19851(m, v, 9005116, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = v
a:
	m.G0 = c + 16
	return b
k:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+64))
	B = aj + k<<1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	p = 8
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	q = *(*int32)(unsafe.Add(a, uint32(ah+ai&(ak<<(uint(p)%32)|al))))
	C = Fn20288(m, l0, int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(p)%32))^base.I32_rotr(q, p))
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if C != 0 {
		b = C
		goto a
	}
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if an == 0 {
		goto m
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	at = as - 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(at)
	b = 0
	goto a
g:
	s = Fn20073(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if s != 0 {
		b = s
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = H
	goto h
b:
	return 0
i:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if I < j {
		b = j
		goto a
	}
	goto c
n:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if P != 0 {
		goto o
	}
	goto k
d:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if N != 0 {
		goto n
	}
	goto j
o:
	if k == 0 {
		goto e
	}
	z = k
p:
	ab = z - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(ab)
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if ac == o {
		b = o
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if ad != 0 {
		b = o
		goto a
	}
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	ag = af & 241
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(ag)
	goto f
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if l == 0 {
		goto q
	}
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+50)) = uint16(R)
	w = 1
	x = l - w
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(x)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	T = S & 249
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(T)
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_extend8_s(l)<<(uint(w)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(y)
	U = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	V = *(*int32)(unsafe.Add(a, uint32(l0+120+base.I32_extend8_s(x)<<2)))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V
	e = *(*int32)(unsafe.Add(a, uint32(U)+72))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if W&32 != 0 {
		goto r
	}
	Fn19910(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	n = aa
s:
	if n&65535 == 0 {
		goto e
	}
	z = n
	goto p
q:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	b = 101
	goto a
r:
	h = *(*int32)(unsafe.Add(a, uint32(e)+20))
	X = *(*int32)(unsafe.Add(a, uint32(h)+144))
	*(*int32)(unsafe.Add(a, uint32(h)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(h)+128))
	*(*int32)(unsafe.Add(a, uint32(h)+128)) = Y - 1
	n = y
	goto s
m:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	r = *(*int32)(unsafe.Add(a, uint32(ao+ap)+8))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+70)) = uint16(aq)
	D = 8
	E = Fn20288(m, l0, int32(uint32((r^base.I32_rotr(r, int32(16)))&-16711936)>>(uint(D)%32))^base.I32_rotr(r, D))
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if E == 0 {
		goto l
	}
	b = E
	goto a
}
func Fn20327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, T, b, e, U, c, V, W, y, z, o, g, A, X, B, Y int32
	var C, D, p, E, F, Z, q, h, r, G, H, I, J, K, L, N int32
	var s, t, u, aa, d, ab, i, O, P, ac, Q, ad, v, f, j, R int32
	var ae, w, S, af, k, ag, l, ah, ai, aj, n int32
	x = l2
	T = m.G0
	b = T - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+9)))
	c = e + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	y = V<<8 | W
	z = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	o = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if uint32(y) <= uint32(o) {
		goto e
	}
	g = 0
f:
	A = e + g
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(X)+224))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	C = o - g
	if C != 0 {
		goto g
	}
h:
	D = l0 + 40
	p = D
	E = -1
i:
	F = E + 1
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if Z <= l1 {
		p = p + 4
		E = F
		goto i
	}
	q = o + e
	h = l1
	r = F
	G = q
	H = Y
j:
	I = 2
	J = r << (uint(I) % 32)
	K = *(*int32)(unsafe.Add(a, uint32(J+(l0+16))))
	L = h
	N = G
	s = H
	t = h << (uint(I) % 32)
	u = h << 1
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(aa+t)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(ab+u))))
	O = d + i
	if uint32(d) < uint32(A) {
		goto c
	}
	if uint32(q) <= uint32(d) {
		goto c
	}
	if uint32(O) <= uint32(q) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 80904
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	P = 11
	Fn19851(m, P, 9005116, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto d
	}
	n = P
a:
	m.G0 = b + 48
	return n
e:
	g = y
	goto f
g:
	base.MemoryCopy(m, g+B, A, C)
	goto h
m:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+12)) = uint8(l)
	*(*uint16)(unsafe.Add(a, uint32(l3)+24)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(l)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+25)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ah)
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(j)
	aj = int32(uint32(j) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+5)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(ai)
	n = l
	goto a
n:
	h = k
	r = r + 1
	G = f
	H = w
	goto j
b:
	f = N - i
	j = f - e
	R = 8
	ae = j<<(uint(R)%32) | int32(uint32(j&65280)>>(uint(R)%32))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ae)
	w = s + 2
	if uint32(f) < uint32(w) {
		goto o
	}
	if i != 0 {
		goto p
	}
q:
	k = L + 1
	if l1+x <= k {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D+J)))
	if k < ag {
		L = k
		N = f
		s = w
		t = t + 4
		u = u + 2
		goto k
	}
	goto n
l:
	v = B + (d - e)
	goto b
c:
	if uint32(K) <= uint32(d) {
		v = d
		goto b
	}
	if uint32(O) <= uint32(K) {
		v = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 80909
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8645452
	Q = 11
	Fn19851(m, Q, 9005116, b+32)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		n = Q
		goto a
	}
d:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 80915
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8645452
	S = 11
	Fn19851(m, S, 9005116, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto d
	}
	n = S
	goto a
p:
	base.MemoryCopy(m, f, v, i)
	goto q
}
func Fn20388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, w, x int64
	var l, h, n, T, y, z, A, f, b, i, U, V, j, B, o, p int32
	var C, D, E, F, G, H, I, k, q, J, K, c, L, r, N, O int32
	var s, g, d, W, X, Y, Z, aa, ab, ac, ad, t, ae, u, af, ag int32
	var ah, v, P, Q, R, S, ai, aj, ak int32
	e = base.I64_extend_i32_u(l4) - base.I64_extend_i32_u(l2)
	if l3 == 0 {
		goto a
	}
	if uint64(e) < 18446744073709551608 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if uint32(l&15) < 3 {
		goto a
	}
	h = base.I32_wrap_i64(e)
	n = 0 - h
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch int32(uint32(l)>>4) - 12 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto a
	default:
	}
	y = 1
	if y<<(uint(n)%32)&278 == 0 {
		goto a
	}
	f = y
	b = 1 - h
c:
	i = l1 + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))))
	V = U | l&15
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(V)
	j = l4 - f
	if j != 0 {
		goto i
	}
j:
	B = (b - 1) & 3
	if B != 0 {
		goto k
	}
	H = j
	I = b
l:
	if uint32(b-2) < 3 {
		goto b
	}
	k = H
	q = I
m:
	J = 8
	*(*int32)(unsafe.Add(a, uint32(q+(i-4)))) = int32(uint32((k^base.I32_rotr(k, int32(16)))&-16711936)>>(uint(J)%32)) ^ base.I32_rotr(k, J)
	K = q - 4
	if K != 1 {
		k = 0
		q = K
		goto m
	}
b:
	return
a:
	if l2 != l4 {
		goto n
	}
o:
	if l3 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	if l4 == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, ak+l1, l3, l4)
	goto b
h:
	if e != -4 {
		goto a
	}
	f = 5
	b = 9
	goto c
g:
	if n&11 != 2 {
		goto a
	}
	A = 3
	f = A
	b = A - h
	goto c
f:
	if int32(1)<<(uint(n)%32)&138 == 0 {
		goto a
	}
	z = 2
	f = z
	b = z - h
	goto c
i:
	base.MemoryCopy(m, i+b, l3+f, j)
	goto j
k:
	o = j
	p = b
	C = B
p:
	*(*uint8)(unsafe.Add(a, uint32(p+(i-1)))) = uint8(o)
	D = int32(uint32(o) >> 8)
	E = 1
	F = p - E
	G = C - E
	if G != 0 {
		o = D
		p = F
		C = G
		goto p
	}
	H = D
	I = F
	goto l
n:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = e + base.I64_extend_i32_u(L)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.I64_extend_i32_u(r) < w {
		goto q
	}
	v = c
	P = L
r:
	Q = l1 + l2
	R = P - Q
	if R != 0 {
		goto s
	}
t:
	S = base.I32_wrap_i64(e)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S + ai
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aj + S
	goto o
q:
	N = base.I32_wrap_i64(w)
	O = 100
	if r != 0 {
		goto u
	}
	s = O
v:
	if uint32(s) < uint32(N) {
		goto w
	}
	g = s
x:
	x = base.I64_extend_i32_u(g)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(Y) <= uint32(c) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(Z) <= uint32(c) {
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(aa) {
		goto d
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+310)))
	if uint32(g) <= uint32(ab) {
		u = c
		goto e
	}
d:
	ac = Fn19877(m, d, c, x)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto A
	}
	t = ac
B:
	if t != 0 {
		u = t
		goto e
	}
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+35)) = uint8(ae)
	goto b
u:
	s = r << 1
	goto v
w:
	g = N + O
	goto x
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if af != 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = ah
	P = ag
	goto r
y:
	W = Fn19876(m, d, x)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		t = W
		goto B
	}
A:
	return
z:
	if 129 <= uint32(g) {
		goto d
	}
	u = c
	goto e
s:
	base.MemoryCopy(m, l1+v+l4, Q+v, R)
	goto t
}
func Fn20633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ao, i, r, s, D, c, j, b, ap, E, t, aq, k, l, n, F int32
	var G, ar, H, I, J, as, o, K, L, N, u, at, O, P, p, au int32
	var Q, R, S, T, av, aw, v, w, x, U, ax, ay, V, W, X, Y int32
	var q, Z, az, aA, y, z, A, aa, aB, aC, ab, ac, e, ad, ae, B int32
	var af, ag, aD, ah, h, C, ai, aE, aF, aG, aH, aI, aJ, aK, aL, aj int32
	var aM, ak, al, aN, aO, am, d, aP, aQ, aR, aS, aT, aU, aV, an, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, f, g int32
	_, _ = a0, a2
	ao = m.G0
	i = ao - 16
	m.G0 = i
	r = 7
	s = -1
	if l2 == 0 {
		f = r
		g = s
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if D == 0 {
		f = r
		g = s
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = Fn19876(m, c, base.I64_extend_i32_u(j)+1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if b == 0 {
		f = r
		g = s
		goto a
	}
	if j != 0 {
		goto j
	}
k:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(j+b))) = uint8(E)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aq = int32(*(*int8)(unsafe.Add(a, uint32(t)+uint32(_consts[84]))))
	if aq < E {
		goto l
	}
m:
	o = 0
	if b == o {
		p = o
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if K == 0 {
		p = o
		goto e
	}
	L = K
	N = o
	u = b + 1
n:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L&255)+uint32(_consts[85]))))
	O = at + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P != 0 {
		L = P
		N = O
		u = u + 1
		goto n
	}
	p = O
e:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+34)))
	Q = p & 255
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+p&15)+64)))
	T = R + S*12
	av = int32(*(*uint8)(unsafe.Add(a, uint32(T)+7)))
	if Q != av {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	v = aw
	w = b
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if x == U {
		goto p
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[85]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[85]))))
	if ax != ay {
		goto f
	}
q:
	V = 1
	v = v + V
	w = w + V
	goto o
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	m.G0 = i + 16
	return f
b:
	return 0
j:
	base.MemoryCopy(m, b, D, j)
	goto k
l:
	if t == 91 {
		goto r
	}
	k = t
s:
	l = 1
	n = b
t:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+b))))
	if k == F {
		goto u
	}
	H = l
	I = F
v:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(I)
	J = 1
	l = H + J
	n = n + J
	goto t
r:
	k = 93
	goto s
w:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(as)
	goto m
u:
	G = l + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	if ar != k {
		goto w
	}
	H = G
	I = k
	goto v
g:
	aW = *(*int32)(unsafe.Add(a, _consts[86]))
	if aW != 0 {
		goto x
	}
y:
	a4 = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[a4].(func(*base.Module, int32))(m, b)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	f = an
	g = e
	goto a
c:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(aP) <= uint32(b) {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(aQ) <= uint32(b) {
		goto z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(aS) {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
	f = d
	g = e
	goto a
A:
	if 0 <= e {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	Fn19917(m, l0, 8572698, i)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	am = 1
	if c == 0 {
		an = am
		goto g
	}
	d = am
	goto c
d:
	goto A
f:
	W = 1
	X = base.I32_extend16_s(au)
	if X <= W {
		goto C
	}
	Y = X
D:
	q = 0
E:
	Z = R + q*12
	az = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+7)))
	if az != Q {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = aA
	z = b
F:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if A == aa {
		goto G
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[85]))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[85]))))
	if aB != aC {
		goto i
	}
H:
	ab = 1
	y = y + ab
	z = z + ab
	goto F
p:
	if x != 0 {
		goto q
	}
	e = S
	goto d
C:
	Y = W
	goto D
I:
	e = -1
	goto d
i:
	ac = q + 1
	if ac != Y {
		q = ac
		goto E
	}
	goto I
G:
	if A != 0 {
		goto H
	}
	e = q
	goto d
B:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ae == 0 {
		goto J
	}
	B = ad + 12
	af = -1
K:
	ag = af + 1
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	if aD != ae {
		B = B + 16
		af = ag
		goto K
	}
	ah = ag
L:
	h = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)+364))
	if ai == h {
		d = h
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+181)))
	if aE != 0 {
		d = h
		goto c
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if aF != 0 {
		d = h
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+368))
	aH = *(*int32)(unsafe.Add(a, uint32(ad+ah<<4)))
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+e*12)))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	aj = m.T0[ai].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, aG, 26, aH, aI, aK, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if aj == 1 {
		goto M
	}
	if aj&-3 == 0 {
		d = h
		goto c
	}
	ak = 1
	al = 8651362
N:
	Fn19917(m, l0, al, 0)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ak
	d = h
	goto c
J:
	ah = -32768
	goto L
M:
	ak = 23
	al = 8893576
	goto N
h:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if aU == 0 {
		an = d
		goto g
	}
	Fn19856(m, c, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	f = d
	g = e
	goto a
z:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	f = d
	g = e
	goto a
x:
	aX = *(*int32)(unsafe.Add(a, _consts[88]))
	aY = m.T0[aX].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	a0 = 25702016
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = a1 - aY
	a2 = 25702052
	a3 = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = a3 - 1
	goto y
}
func Fn21015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, i, g, u, j, F, v, G, H, I, b, J, K, L, N int32
	var w, x, y, p, k, O, l, P, Q, q, R, S, T, U, V, W int32
	var X, Y, Z, aa, ab, z, r, n, A, s, ac, B, o, C, ad, d int32
	var ae, e, t, af, D, h int32
	var E, ag, ah, ai, aj, ak, al, am, an, ao int64
	_, _ = W, Y
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if c == f {
		h = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if 0 < i {
		goto f
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G != 0 {
		h = f
		goto b
	}
	H = Fn19861(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
i:
	if i < -4 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	return 0
b:
	return h
j:
	w = base.I32_wrap_i64(E)
	if w != 0 {
		goto k
	}
l:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	y = 63
	if y <= x {
		goto m
	}
	p = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 1
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	k = p*12 + b + 32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if O != 0 {
		goto d
	}
	l = c * 56
	P = Fn19861(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto o
	}
p:
	if l == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
d:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	S = *(*int32)(unsafe.Add(a, _consts[86]))
	if S != 0 {
		goto q
	}
r:
	aa = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aa].(func(*base.Module, int32))(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return 0
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + 1
	return l1
s:
	if c != 1 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if L == 0 {
		h = f
		goto b
	}
	goto c
f:
	g = l1 + 40
	u = i
t:
	j = *(*int32)(unsafe.Add(a, uint32(g-4)))
	if j <= 0 {
		goto e
	}
	if j == c {
		goto s
	}
	if j != c-1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if F == j {
		goto c
	}
e:
	v = u - 1
	if v != 0 {
		g = g + 12
		u = v
		goto t
	}
	goto g
a:
	return 0
h:
	E = base.I64_extend_i32_s(i)*12 + 56
	b = Fn19863(m, E)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
	goto i
k:
	base.MemoryFill(m, b, int32(0), w)
	goto l
m:
	p = y
	goto n
u:
	if l != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	z = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if 0 < z {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = b
	goto b
o:
	q = Fn19863(m, base.I64_extend_i32_u(l))
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if q != 0 {
		goto u
	}
	goto p
q:
	T = *(*int32)(unsafe.Add(a, _consts[88]))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = 25702016
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = X - U
	Y = 25702052
	Z = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = Z - 1
	goto r
v:
	base.MemoryFill(m, q, int32(0), l)
	goto w
x:
	r = z
	n = f
z:
	A = r - 1
	s = l1 + 32 + A*12
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 0 < ac {
		goto A
	}
	D = n
B:
	if 2 <= uint32(r) {
		r = A
		n = D
		goto z
	}
	goto y
A:
	B = 0
	o = B
	C = B
C:
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	d = ad + n*56 + o
	ae = *(*int32)(unsafe.Add(a, uint32(s)+8))
	e = ae + o
	ai = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ao
	t = C + 1
	af = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t < af {
		o = o + 56
		C = t
		goto C
	}
	D = t + n
	goto B
}
func Fn21058(m *base.Module, l0 int32) {
	a := m.M
	var t, e, f, g, u, v, w, x, y, z, A, B, C, D, c, h int32
	var E, F, G, l, H, I, n, b, o, d, i, J, K, L, p, N int32
	var O, j, P, Q, R, S, T, U, V, W, X, Y, q, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, r, aj, ak, s, k, al, am, an, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	_, _, _, _, _, _, _, _, _, _, _, _ = y, A, H, N, T, V, ad, af, ap, ar, az, aB
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if 0 < t {
		goto d
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < ak {
		goto f
	}
g:
	av = *(*int32)(unsafe.Add(a, _consts[86]))
	if av != 0 {
		goto h
	}
i:
	aD = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aD].(func(*base.Module, int32))(m, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto c
d:
	e = 0
j:
	f = l0 + 20 + e*24
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g != 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if n != 0 {
		goto o
	}
p:
	r = e + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r < aj {
		e = r
		goto j
	}
	goto e
k:
	u = *(*int32)(unsafe.Add(a, _consts[86]))
	if u != 0 {
		goto q
	}
r:
	C = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[C].(func(*base.Module, int32))(m, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
q:
	v = *(*int32)(unsafe.Add(a, _consts[88]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = 25702016
		z = *(*int32)(unsafe.Add(a, _consts[89]))
		*(*int32)(unsafe.Add(a, _consts[89])) = z - w
		A = 25702052
		B = *(*int32)(unsafe.Add(a, _consts[90]))
		*(*int32)(unsafe.Add(a, _consts[90])) = B - 1
		goto r
	}
a:
	return
m:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn21059(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn21060(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+52))
	if l != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	goto n
s:
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = 0
	H = Fn20067(m, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto t
o:
	b = n
u:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d != 0 {
		goto v
	}
w:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j != 0 {
		goto x
	}
y:
	q = b + 24
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	Z = *(*int32)(unsafe.Add(a, _consts[86]))
	if Z != 0 {
		goto z
	}
A:
	ah = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[ah].(func(*base.Module, int32))(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if o != 0 {
		b = o
		goto u
	}
	goto p
v:
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	J = *(*int32)(unsafe.Add(a, uint32(d)+24))
	Fn21059(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn21060(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if p != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	goto w
B:
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = 0
	N = Fn20067(m, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto C
x:
	P = *(*int32)(unsafe.Add(a, _consts[86]))
	if P != 0 {
		goto D
	}
E:
	X = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[X].(func(*base.Module, int32))(m, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto y
D:
	Q = *(*int32)(unsafe.Add(a, _consts[88]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25702016
	U = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = U - R
	V = 25702052
	W = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = W - 1
	goto E
z:
	aa = *(*int32)(unsafe.Add(a, _consts[88]))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 25702016
	ae = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = ae - ab
	af = 25702052
	ag = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = ag - 1
	goto A
f:
	s = l0 + 4
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 0
	goto g
F:
	al = *(*int32)(unsafe.Add(a, _consts[86]))
	if al != 0 {
		goto H
	}
I:
	at = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[at].(func(*base.Module, int32))(m, k)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto G
H:
	am = *(*int32)(unsafe.Add(a, _consts[88]))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = 25702016
	aq = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aq - an
	ar = 25702052
	as = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = as - 1
	goto I
h:
	aw = *(*int32)(unsafe.Add(a, _consts[88]))
	ax = m.T0[aw].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = 25702016
	aA = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aA - ax
	aB = 25702052
	aC = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aC - 1
	goto i
}
func Fn21088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aa, c, k, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, s, am int32
	var t, an, b, ao, u, ap, v, aq, ar, w, g, x, as, at, au, y int32
	var av, z, aw, A, B, C, D, ax, ay, E, az, aA, F, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, l, aM, d, e, n, G, H, I int32
	var o, J, h, K, i, L, p, N, O, q, j, P, Q, R, S, T int32
	var U, aN, V, f, W, aO, aP int32
	var aQ, X, Y, aR, Z, r, aS int64
	_, _, _, _ = af, ah, aF, aH
	aa = m.G0
	c = aa - 32
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if al != 0 {
		goto d
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if s <= am {
		goto e
	}
	t = s - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	X = base.I64_extend_i32_s(t) + aQ<<37
	b = Fn21093(m, l0, X)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if b != 0 {
		goto k
	}
l:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aL == 0 {
		goto j
	}
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if W == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = aO + 1
	Fn21094(m, l0, l1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto b
	}
d:
	m.G0 = c + 32
	return
h:
	ab = *(*int32)(unsafe.Add(a, _consts[86]))
	if ab != 0 {
		goto m
	}
n:
	aj = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aj].(func(*base.Module, int32))(m, k)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto i
m:
	ac = *(*int32)(unsafe.Add(a, _consts[88]))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	ae = m.ExcPending
	if ae == 0 {
		af = 25702016
		ag = *(*int32)(unsafe.Add(a, _consts[89]))
		*(*int32)(unsafe.Add(a, _consts[89])) = ag - ad
		ah = 25702052
		ai = *(*int32)(unsafe.Add(a, _consts[90]))
		*(*int32)(unsafe.Add(a, _consts[90])) = ai - 1
		goto n
	}
b:
	return
c:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	d = aM + base.I32_wrap_i64(r)
	e = l1 + 88
	n = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= n {
		goto o
	}
	G = 255
	H = n & G
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	o = I & G
	if 0 <= I {
		goto p
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	h = (J&127 | H<<14) & 2080895
	if 0 <= J {
		goto q
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	i = (o<<14 | K&127) & 2080895
	if 0 <= K {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	p = L | h<<14
	N = base.I32_extend8_s(L)
	if 0 <= N {
		goto s
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	q = O&255 | i<<14
	j = i | h<<7
	if 0 <= O {
		goto t
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	Q = P&255 | p<<14
	if 0 <= P {
		goto u
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	T = S&255 | q<<14
	U = Q & 2080895
	if 0 <= S {
		goto v
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	V = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(T<<8&532709120|(aN|U<<(uint(V)%32))) | base.I64_extend_i32_u(int32(uint32(N)>>3)&V|j<<4)<<32
	f = 9
a:
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = aS + base.I64_extend_i32_u(f)
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	Z = base.I64_extend_i32_u(C) & 65535
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Z
	l = b
	r = Z
	goto c
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u <= 3 {
		goto x
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v)+3)))
	w = aq<<8 | ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = w
y:
	if base.B2i32(g <= u)&base.B2i32(4 <= g) == 0 {
		goto z
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if y == av {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	B = 8
	C = A<<(uint(B)%32) | int32(uint32(A)>>(uint(B)%32))
	D = C & 65535
	if D == 0 {
		goto f
	}
	if uint32(D) < uint32(g) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn21031(m, E, 9280791, c+16)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if F != 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, _consts[86]))
	if aB == 0 {
		goto g
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[88]))
	aD = m.T0[aC].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	aF = 25702016
	aG = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[89])) = aG - aD
	aH = 25702052
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = aI - 1
g:
	aJ = *(*int32)(unsafe.Add(a, _consts[87]))
	m.T0[aJ].(func(*base.Module, int32))(m, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	goto l
x:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = ap
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 267
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	as = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	Fn21031(m, x, 9280605, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, _consts[86]))
	if au != 0 {
		goto C
	}
	goto g
A:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if g <= z {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b
	Y = base.I64_extend_i32_s(z)
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = Y
	l = b
	r = Y
	goto c
B:
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	l = F
	r = aR
	goto c
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(n) & 255
	f = 1
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(H<<7&16256 | o)
	f = 2
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(h | o<<7&16256)
	f = 3
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(i | h<<7)
	f = 4
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(p|i<<7) | base.I64_extend_i32_u(int32(uint32(h)>>18))<<32
	f = 5
	goto a
t:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(q|p<<7&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	f = 6
	goto a
u:
	R = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(Q&-266354561|q<<(uint(R)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(j)>>11))<<32
	f = R
	goto a
v:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(T&-266354561|U<<7) | base.I64_extend_i32_u(int32(uint32(j)>>4))<<32
	f = 8
	goto a
}
func Fn21374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, ae, c, af, f, ag, w, ah, g, x, y, r, z, ai, aj, ak int32
	var al, A, am, an, ao, ap, B, d, j, C, k, D, E, aq, F, G int32
	var ar, H, l, s, I, J, as, K, n, L, o, N, O, h, P, Q int32
	var R, S, T, U, V, p, t, W, X, Y, u, Z, aa, v, ab, ac int32
	var b, q, at, ad, au, av, aw, ax, e int32
	i = 0
	ae = m.G0
	c = ae - 16
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if af&1 == i {
		goto f
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(ah)
	e = i
a:
	m.G0 = c + 16
	return e
b:
	if l1 == 0 {
		e = b
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if at&8 == 0 {
		e = b
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if ad != 0 {
		goto g
	}
	if l0 == 0 {
		e = b
		goto a
	}
h:
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw <= 0 {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q & 255
	Fn21452(m, l1, l0, 8950858, c)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	e = b
	goto a
i:
	g = f + 56
	x = i
j:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(y)
	r = *(*int32)(unsafe.Add(a, uint32(g-20)))
	if r == y {
		goto c
	}
	z = g - 16
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if ai != 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aj&1 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	A = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, r, l1, c+15)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A == 0 {
		goto k
	}
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ap = ao | 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ap)
c:
	B = x + 1
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if uint32(B) < uint32(d) {
		g = g + 28
		x = B
		goto j
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
	if d == 0 {
		goto m
	}
	C = 0
	if d != 1 {
		goto n
	}
	I = C
	J = j
o:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f+I*28)+56)))
	if as&1 != 0 {
		n = J
		goto e
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(K)
	n = K
e:
	if n&1 == 0 {
		goto p
	}
	L = d & 3
	o = 0
	if 4 <= uint32(d) {
		goto q
	}
	W = o
	X = o
r:
	Y = X
	u = W*28 + f + 40
	Z = L
s:
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	if aa != 0 {
		goto t
	}
	v = Y
u:
	ab = Z - 1
	if ab != 0 {
		Y = v
		u = u + 28
		Z = ab
		goto s
	}
	ac = v
v:
	b = ac
	q = 1
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if ag != 0 {
		goto i
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(w)
	b = i
	q = w
	goto b
d:
	return 0
k:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if an&1 == 0 {
		goto c
	}
	goto l
m:
	b = 0
	q = j
	goto b
n:
	k = f + 84
	D = C
	E = j
w:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k-28))))
	if aq&1 == 0 {
		goto x
	}
	G = E
y:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar&1 == 0 {
		goto z
	}
	l = G
A:
	s = D + 2
	if d&-2 != s {
		k = k + 56
		D = s
		E = l
		goto w
	}
	if d&1 == 0 {
		n = l
		goto e
	}
	I = s
	J = l
	goto o
x:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(F)
	G = F
	goto y
z:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(H)
	l = H
	goto A
p:
	b = 0
	q = n
	goto b
q:
	N = o
	O = o
	h = f + 124
B:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h-28)))
	R = *(*int32)(unsafe.Add(a, uint32(h-56)))
	S = *(*int32)(unsafe.Add(a, uint32(h-84)))
	if S != 0 {
		goto C
	}
	T = O
D:
	if R != 0 {
		goto E
	}
	U = T
F:
	if Q != 0 {
		goto G
	}
	V = U
H:
	if P != 0 {
		goto I
	}
	p = V
J:
	t = N + 4
	if d&-4 != t {
		N = t
		O = p
		h = h + 112
		goto B
	}
	if L == 0 {
		ac = p
		goto v
	}
	W = t
	X = p
	goto r
C:
	T = S
	goto D
E:
	U = R
	goto F
G:
	V = Q
	goto H
I:
	p = P
	goto J
t:
	v = aa
	goto u
g:
	if l0 == 0 {
		e = b
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if 0 < au {
		goto h
	}
	e = b
	goto a
}
func Fn21849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var O, b, c, P, Q, f, l, R, S, t, u, T, U, n, o, V int32
	var W, v, X, Y, Z, p, g, aa, h, j, w, x, y, z, A, ab int32
	var B, ac, C, ad, ae, i, q, k, D, af, ag, E, ah, ai, F, r int32
	var aj, ak, G, al, am, an, H, I, s, ao, ap, J, K, e, aq, L int32
	var ar, as, at, au, av, aw, N, d int32
	O = m.G0
	b = O - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if P&2 != 0 {
		goto g
	}
	f = c + 16
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	t = base.B2i32(uint32(S) <= uint32(R))
i:
	if t == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if u&1 != 0 {
		goto j
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if o == n {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	v = m.T0[W].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, o, l2, l3, b+28, b+23)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if v != 0 {
		d = v
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	p = Y | Z&-2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if g == 0 {
		s = p
		goto d
	}
	aa = Fn27941(m, l2, 10, g)
	a = m.M
	if aa == 0 {
		goto l
	}
	h = 0
	j = 0
	w = g
m:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	if base.B2i32(x&4 == y)&base.B2i32(z == 10) == y {
		goto n
	}
	B = Fn21277(m, f, l2+j, h-j, b+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if B != 0 {
		d = B
		goto a
	}
	C = Fn21277(m, f, 9350794, 2, b+24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if C != 0 {
		d = C
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = h + 1
	q = ae
o:
	k = h + 1
	if uint32(k) < uint32(q) {
		h = k
		j = i
		w = q
		goto m
	}
	if uint32(k) <= uint32(i) {
		goto c
	}
	D = Fn21277(m, f, l2+i, k-i, b+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if D != 0 {
		d = D
		goto a
	}
c:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(ag)
	E = Fn21279(m, f, l2, l3, l4)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	if E != 0 {
		e = E
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ai&1 == 0 {
		goto p
	}
	F = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == F {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	G = base.B2i32(uint32(ak) <= uint32(aj))
r:
	if G == 0 {
		e = F
		goto e
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	am = al | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(am)
	K = 1
s:
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(K)
p:
	e = 0
e:
	if l0 == 0 {
		d = e
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if aq&8 == 0 {
		d = e
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if L != 0 {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, _consts[91]))
	if at <= 0 {
		d = e
		goto a
	}
u:
	au = *(*int32)(unsafe.Add(a, uint32(l4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21456(m, l0, 8950213, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	d = e
a:
	m.G0 = b + 32
	return d
f:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = N
	d = N
	goto a
g:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(Q)
	goto f
d:
	if s&1 != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	J = 1
	K = int32(uint32(ap)>>(uint(J)%32)) & J
	goto s
l:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l2+g-1))))
	if an == 13 {
		goto x
	}
	H = 0
y:
	I = p&-5 | H
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(I)
	s = I
	goto d
h:
	t = 1
	goto i
j:
	T = u | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(T)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(U)
	goto f
k:
	d = 26
	goto a
b:
	return 0
n:
	if z == 13 {
		goto z
	}
	A = 0
A:
	ab = x&251 | A
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ab)
	i = j
	q = w
	goto o
z:
	A = 4
	goto A
q:
	G = 1
	goto r
x:
	H = 4
	goto y
v:
	ao = s | 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ao)
	goto w
t:
	ar = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ar <= 0 {
		d = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[91]))
	if 0 < as {
		goto u
	}
	d = e
	goto a
}
func Fn22170(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, E, F, G, t, e, n, u, i, H, I, v, J, K, f int32
	var o, w, j, L, N, x, O, P, g, y, k, Q, R, z, S, A int32
	var T, d, p, U, V, c, q, B, r, C, D, s, l, W int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	h = int32(uint32(b) >> 24)
	if base.B2i32(4294967238 <= uint32(h-123))&base.B2i32(5 < uint32(h-91)) == 0 {
		goto e
	}
	t = h
	e = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(t)
	n = int32(uint32(b) >> 16)
	u = n & 255
	if uint32(u-123) < 4294967238 {
		goto b
	}
	if uint32(u-91) < 6 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+e))) = uint8(n)
	f = e + 1
g:
	o = int32(uint32(b) >> 8)
	w = o & 255
	if uint32(w-123) < 4294967238 {
		goto c
	}
	if uint32(w-91) < 6 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(o)
	g = f + 1
h:
	y = b & 255
	if uint32(y-123) < 4294967238 {
		goto d
	}
	if uint32(y-91) < 6 {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(b)
	d = g + 1
i:
	p = d + l1
	if l2 == 0 {
		goto j
	}
	V = 8250
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(V)
	c = -195
k:
	q = c + l2
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q+195))))
	if B == 0 {
		goto l
	}
	r = c + p
	*(*uint8)(unsafe.Add(a, uint32(r+197))) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q+196))))
	if C == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(r+198))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q+197))))
	if D == 0 {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(r+199))) = uint8(D)
	s = c + 3
	if s != 0 {
		c = s
		goto k
	}
	l = s + d + 197
a:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l+l1))) = uint8(W)
	return
e:
	E = 93
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>28))+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(G)
	t = 91
	e = 4
	goto f
b:
	i = l1 + e
	H = 91
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(H)
	I = 93
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(I)
	v = 15
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n&v)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>20)&v)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(K)
	f = e + 4
	goto g
c:
	j = l1 + f
	L = 91
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(L)
	N = 93
	*(*uint8)(unsafe.Add(a, uint32(j+3))) = uint8(N)
	x = 15
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o&x)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(j+2))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>12)&x)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(j+1))) = uint8(P)
	g = f + 4
	goto h
d:
	k = l1 + g
	Q = 91
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	R = 93
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(R)
	z = 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b&z)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(k+2))) = uint8(S)
	A = 4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b)>>(uint(A)%32))&z)+uint32(_consts[92]))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(T)
	d = g + A
	goto i
j:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(U)
	return
l:
	l = c + d + 197
	goto a
n:
	l = c + d + 199
	goto a
m:
	l = c + d + 198
	goto a
}
func Fn22222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, D, t, u, E, v, F, G, w, H, I, J, c, K, d int32
	var i, L, N, j, O, P, k, Q, R, l, S, T, n, U, V, o int32
	var W, X, p, Y, Z, q, r, x, y, h, z, s, A, e, aa, ab int32
	var ac, ad, ae, af, ag, ah, f, g, ai, aj, ak, B int32
	C = m.G0
	b = C - 32
	m.G0 = b
	if l0 != 0 {
		goto d
	}
e:
	w = 0
	H = Fn22194(m, l0, w, w)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto f
	}
	B = 0
g:
	m.G0 = b + 32
	return B
d:
	Fn22187(m, l0, b, 24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	u = 768
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if E&32 != 0 {
		goto h
	}
	v = base.B2i32(t&2048 == 0)
i:
	if v == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	G = Fn13275(m, F, b, 24)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = G
j:
	goto e
b:
	return 0
h:
	v = base.B2i32(t&u != u)
	goto i
f:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	c = 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	d = 9
	i = J<<(uint(c)%32) | K<<(uint(d)%32)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	j = L<<(uint(c)%32) | N<<(uint(d)%32)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = O<<(uint(c)%32) | P<<(uint(d)%32)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = Q<<(uint(c)%32) | R<<(uint(d)%32)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	n = S<<(uint(c)%32) | T<<(uint(d)%32)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	o = U<<(uint(c)%32) | V<<(uint(d)%32)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	p = W<<(uint(c)%32) | X<<(uint(d)%32)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	q = Y<<(uint(c)%32) | Z<<(uint(d)%32)
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = 16
	y = -16711936
	h = 8
	z = int32(uint32((r^base.I32_rotr(r, x))&y)>>(uint(h)%32)) ^ base.I32_rotr(r, h)
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = int32(uint32((s^base.I32_rotr(s, x))&y)>>(uint(h)%32)) ^ base.I32_rotr(s, h)
	if l0 == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = 1
	aa = int32(uint32(q) >> (uint(e) % 32))
	ab = int32(uint32(p) >> (uint(e) % 32))
	ac = int32(uint32(o) >> (uint(e) % 32))
	ad = int32(uint32(n) >> (uint(e) % 32))
	ae = int32(uint32(l) >> (uint(e) % 32))
	af = int32(uint32(k) >> (uint(e) % 32))
	if uint32(i-131072) < 4294836223 {
		goto c
	}
	ag = base.I32_div_s(i, int32(2))
	if uint32(j-131072) < 4294836223 {
		goto c
	}
	ah = base.I32_div_s(j, int32(2))
	f = 131072
	g = -131073
	if base.B2i32(uint32(k-f) < uint32(g))|base.B2i32(uint32(l-f) < uint32(g))|base.B2i32(uint32(n-f) < uint32(g))|base.B2i32(uint32(o-f) < uint32(g))|base.B2i32(uint32(p-f) < uint32(g))|base.B2i32(uint32(q-f) < uint32(g)) == 0 {
		goto k
	}
c:
	Fn22176(m, l0, 8845595)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = k
	B = 3
	goto g
k:
	if !(A|z < 0) {
		*(*int32)(unsafe.Add(a, uint32(l1)+84)) = A
		*(*int32)(unsafe.Add(a, uint32(l1)+80)) = z
		*(*uint16)(unsafe.Add(a, uint32(l1)+78)) = uint16(ah)
		*(*uint16)(unsafe.Add(a, uint32(l1)+76)) = uint16(ag)
		*(*uint16)(unsafe.Add(a, uint32(l1)+74)) = uint16(aa)
		*(*uint16)(unsafe.Add(a, uint32(l1)+72)) = uint16(ab)
		*(*uint16)(unsafe.Add(a, uint32(l1)+70)) = uint16(ac)
		*(*uint16)(unsafe.Add(a, uint32(l1)+68)) = uint16(ad)
		*(*uint16)(unsafe.Add(a, uint32(l1)+66)) = uint16(ae)
		*(*uint16)(unsafe.Add(a, uint32(l1)+64)) = uint16(af)
		ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ak | 524288
		goto a
	}
	Fn22176(m, l0, 8475758)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn22614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, am, A, an, B, ao, C, D, E, F, G, f, h, H, I, J int32
	var K, L, N, b, c, i, j, r, s, O, ap, aq, d, P, ar, e int32
	var k, as, t, at, au, Q, av, l, aw, n, ax, o, ay, R, az, u int32
	var aA, S, aB, T, aC, aD, v, aE, aF, aG, aH, w, aI, aJ, aK, U int32
	var V, W, X, Y, Z, aa, ab, p, q, ac, ad, ae, af, aL, aM, ag int32
	var ah, aN, g, ai, aO, x, aP, aQ, aj, aR, ak, aS, aT, al, aU, aV int32
	var y, aW, aX, aY int32
	z = l2 << 2
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z+am)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(an+z)))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = ao + l2<<3
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(C)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	H = *(*int32)(unsafe.Add(a, uint32(h)+52))
	I = *(*int32)(unsafe.Add(a, uint32(h)+48))
	J = *(*int32)(unsafe.Add(a, uint32(h)+44))
	K = *(*int32)(unsafe.Add(a, uint32(h)+40))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	N = int32(uint32(L) >> 1)
	if N != 0 {
		b = F
		c = G
		i = E
		j = D
		r = A
		s = B
		O = N
		for {
			ap = int32(*(*int16)(unsafe.Add(a, uint32(s))))
			aq = int32(*(*int16)(unsafe.Add(a, uint32(r))))
			d = 2
			P = aq << (uint(d) % 32)
			ar = *(*int32)(unsafe.Add(a, uint32(K+P)))
			e = 1
			k = f + ar<<(uint(e)%32)
			as = int32(*(*int16)(unsafe.Add(a, uint32(i))))
			t = as << (uint(e) % 32)
			at = int32(*(*uint16)(unsafe.Add(a, uint32(k+t))))
			*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(at)
			au = *(*int32)(unsafe.Add(a, uint32(P+I)))
			Q = ap << (uint(d) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(H+Q)))
			l = f + (au+av)>>16<<(uint(e)%32)
			aw = int32(*(*uint16)(unsafe.Add(a, uint32(l+t))))
			*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(aw)
			n = 4
			ax = *(*int32)(unsafe.Add(a, uint32(Q+J)))
			o = f + ax<<(uint(e)%32)
			ay = int32(*(*uint16)(unsafe.Add(a, uint32(o+t))))
			*(*uint16)(unsafe.Add(a, uint32(c+n))) = uint16(ay)
			R = 6
			az = int32(*(*int16)(unsafe.Add(a, uint32(i+d))))
			u = az << (uint(e) % 32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(k+u))))
			*(*uint16)(unsafe.Add(a, uint32(c+R))) = uint16(aA)
			S = 8
			aB = int32(*(*uint16)(unsafe.Add(a, uint32(l+u))))
			*(*uint16)(unsafe.Add(a, uint32(c+S))) = uint16(aB)
			T = 10
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(u+o))))
			*(*uint16)(unsafe.Add(a, uint32(c+T))) = uint16(aC)
			aD = int32(*(*int16)(unsafe.Add(a, uint32(j))))
			v = aD << (uint(e) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(k+v))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aE)
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(l+v))))
			*(*uint16)(unsafe.Add(a, uint32(b+d))) = uint16(aF)
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(v+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+n))) = uint16(aG)
			aH = int32(*(*int16)(unsafe.Add(a, uint32(j+d))))
			w = aH << (uint(e) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(k+w))))
			*(*uint16)(unsafe.Add(a, uint32(b+R))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l+w))))
			*(*uint16)(unsafe.Add(a, uint32(b+S))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(w+o))))
			*(*uint16)(unsafe.Add(a, uint32(b+T))) = uint16(aK)
			U = j + n
			V = 12
			W = c + V
			X = i + n
			Y = b + V
			Z = r + d
			aa = s + d
			ab = O - e
			if ab != 0 {
				b = Y
				c = W
				i = X
				j = U
				r = Z
				s = aa
				O = ab
				continue
			}
			break
			break
		}
		p = Y
		q = W
		ac = X
		ad = U
		ae = Z
		af = aa
	} else {
		p = F
		q = G
		ac = E
		ad = D
		ae = A
		af = B
	}
	if L&1 != 0 {
		aL = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		aM = int32(*(*int16)(unsafe.Add(a, uint32(ae))))
		ag = 2
		ah = aM << (uint(ag) % 32)
		aN = *(*int32)(unsafe.Add(a, uint32(K+ah)))
		g = 1
		ai = f + aN<<(uint(g)%32)
		aO = int32(*(*int16)(unsafe.Add(a, uint32(ac))))
		x = aO << (uint(g) % 32)
		aP = int32(*(*uint16)(unsafe.Add(a, uint32(ai+x))))
		*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aP)
		aQ = *(*int32)(unsafe.Add(a, uint32(ah+I)))
		aj = aL << (uint(ag) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(H+aj)))
		ak = f + (aQ+aR)>>16<<(uint(g)%32)
		aS = int32(*(*uint16)(unsafe.Add(a, uint32(ak+x))))
		*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(aS)
		aT = *(*int32)(unsafe.Add(a, uint32(aj+J)))
		al = f + aT<<(uint(g)%32)
		aU = int32(*(*uint16)(unsafe.Add(a, uint32(al+x))))
		*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(aU)
		aV = int32(*(*int16)(unsafe.Add(a, uint32(ad))))
		y = aV << (uint(g) % 32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(ai+y))))
		*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aW)
		aX = int32(*(*uint16)(unsafe.Add(a, uint32(y+ak))))
		*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(aX)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(al+y))))
		*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(aY)
	} else {
	}
	return
}
func Fn22672(m *base.Module, l0 int32) {
	a := m.M
	var f, b, l, n, o, p, q, r, s, t, u, v, w, x, d, y int32
	var z, A, B, C, D, E, F, G, g, H, I, J, K, L, h, N int32
	var O, P, Q, R, S, T, U, i, c, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, j int32
	var ar, e, as, at, au, av, k, aw, ax, ay, az, aA, aB, aC, aD int32
	f = 0
	for {
		b = l0 + f
		l = b + 16
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		o = b + 12
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = n + p
		r = b + 28
		s = *(*int32)(unsafe.Add(a, uint32(r)))
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		u = s + t
		v = q + u
		w = b + 20
		x = *(*int32)(unsafe.Add(a, uint32(w)))
		d = 8
		y = b + d
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		A = x + z
		B = b + 24
		C = *(*int32)(unsafe.Add(a, uint32(B)))
		D = b + 4
		E = *(*int32)(unsafe.Add(a, uint32(D)))
		F = C + E
		G = A + F
		*(*int32)(unsafe.Add(a, uint32(l))) = v - G
		*(*int32)(unsafe.Add(a, uint32(b))) = v + G
		g = u - q
		H = 181
		I = (g + (F - A)) * H >> (uint(d) % 32)
		*(*int32)(unsafe.Add(a, uint32(B))) = g - I
		*(*int32)(unsafe.Add(a, uint32(y))) = g + I
		J = z - x
		K = p - n + J
		L = E - C
		h = t - s
		N = L + h
		O = (K - N) * 98 >> (uint(d) % 32)
		P = O + K*139>>(uint(d)%32)
		Q = (J + L) * H >> (uint(d) % 32)
		R = h - Q
		*(*int32)(unsafe.Add(a, uint32(w))) = P + R
		*(*int32)(unsafe.Add(a, uint32(o))) = R - P
		S = h + Q
		T = O + N*334>>(uint(d)%32)
		*(*int32)(unsafe.Add(a, uint32(r))) = S - T
		*(*int32)(unsafe.Add(a, uint32(D))) = S + T
		U = f + 32
		if U != 256 {
			f = U
			continue
		}
		break
		break
	}
	i = 0
	for {
		c = l0 + i
		V = c + 128
		W = *(*int32)(unsafe.Add(a, uint32(V)))
		X = c + 96
		Y = *(*int32)(unsafe.Add(a, uint32(X)))
		Z = W + Y
		aa = c + 224
		ab = *(*int32)(unsafe.Add(a, uint32(aa)))
		ac = *(*int32)(unsafe.Add(a, uint32(c)))
		ad = ab + ac
		ae = Z + ad
		af = c + 160
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		ah = c - -64
		ai = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = ag + ai
		ak = c + 192
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = 32
		an = c + am
		ao = *(*int32)(unsafe.Add(a, uint32(an)))
		ap = al + ao
		aq = aj + ap
		*(*int32)(unsafe.Add(a, uint32(V))) = ae - aq
		*(*int32)(unsafe.Add(a, uint32(c))) = ae + aq
		j = ad - Z
		ar = 181
		e = 8
		as = (j + (ap - aj)) * ar >> (uint(e) % 32)
		*(*int32)(unsafe.Add(a, uint32(ak))) = j - as
		*(*int32)(unsafe.Add(a, uint32(ah))) = j + as
		at = ai - ag
		au = Y - W + at
		av = ao - al
		k = ac - ab
		aw = av + k
		ax = (au - aw) * 98 >> (uint(e) % 32)
		ay = ax + au*139>>(uint(e)%32)
		az = (at + av) * ar >> (uint(e) % 32)
		aA = k - az
		*(*int32)(unsafe.Add(a, uint32(af))) = ay + aA
		*(*int32)(unsafe.Add(a, uint32(X))) = aA - ay
		aB = k + az
		aC = ax + aw*334>>(uint(e)%32)
		*(*int32)(unsafe.Add(a, uint32(aa))) = aB - aC
		*(*int32)(unsafe.Add(a, uint32(an))) = aB + aC
		aD = i + 4
		if aD != am {
			i = aD
			continue
		}
		break
		break
	}
	return
}
func Fn22681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, k, ae, af, b, l, d, w, e, ag, x, ah, y, ai, aj, o int32
	var z, j, A, B, ak, al, p, am, C, an, q, ao, ap, r, D, E int32
	var F, aq, ar, G, H, I, J, K, L, N, O, f, c, s, as, g int32
	var t, P, u, Q, v, n, R, at, S, T, U, au, V, W, h, i int32
	var av, aw, X, Y, ax, ay, Z, aa, az, aA, ab, ac int32
	ad = m.G0
	k = ad - 144
	m.G0 = k
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	l = 0
	for {
		d = l + k
		w = 96
		e = l + af
		ag = *(*int32)(unsafe.Add(a, uint32(e+128)))
		x = -64
		ah = int32(*(*int16)(unsafe.Add(a, uint32(b-x))))
		y = ag * ah
		ai = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		aj = *(*int32)(unsafe.Add(a, uint32(e)))
		o = 13
		z = ai*aj<<(uint(o)%32) | 1024
		j = 11
		A = (y*-11586 + z) >> (uint(j) % 32)
		B = 32
		ak = *(*int32)(unsafe.Add(a, uint32(e+B)))
		al = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		p = ak * al
		am = *(*int32)(unsafe.Add(a, uint32(e+w)))
		C = 48
		an = int32(*(*int16)(unsafe.Add(a, uint32(b+C))))
		q = am * an
		ao = *(*int32)(unsafe.Add(a, uint32(e+160)))
		ap = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		r = ao * ap
		D = 2
		E = (p - (q + r)) << (uint(D) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+w))) = A - E
		F = 24
		*(*int32)(unsafe.Add(a, uint32(d+F))) = A + E
		aq = int32(*(*int16)(unsafe.Add(a, uint32(b+B))))
		ar = *(*int32)(unsafe.Add(a, uint32(e-x)))
		G = aq * ar * 10033
		H = y*5793 + z
		I = G + H
		J = (p + r) * 2998
		K = J + (p+q)<<(uint(o)%32)
		*(*int32)(unsafe.Add(a, uint32(d+120))) = (I - K) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(d))) = (K + I) >> (uint(j) % 32)
		L = H - G
		N = J + (r-q)<<(uint(o)%32)
		*(*int32)(unsafe.Add(a, uint32(d+72))) = (L - N) >> (uint(j) % 32)
		*(*int32)(unsafe.Add(a, uint32(d+C))) = (L + N) >> (uint(j) % 32)
		O = l + 4
		if O != F {
			b = b + D
			l = O
			continue
		}
		break
		break
	}
	f = ae + 128
	c = k
	s = 0
	for {
		as = *(*int32)(unsafe.Add(a, uint32(l3+s)))
		g = as + l4
		t = *(*int32)(unsafe.Add(a, uint32(c+20)))
		P = 4
		u = *(*int32)(unsafe.Add(a, uint32(c+P)))
		Q = (t + u) * 2998
		v = *(*int32)(unsafe.Add(a, uint32(c+12)))
		n = 13
		R = Q + (v+u)<<(uint(n)%32)
		at = *(*int32)(unsafe.Add(a, uint32(c)))
		S = at<<(uint(n)%32) + 131072
		T = *(*int32)(unsafe.Add(a, uint32(c+16)))
		U = S + T*5793
		au = *(*int32)(unsafe.Add(a, uint32(c+8)))
		V = au * 10033
		W = U + V
		h = 18
		i = 1023
		av = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(R+W)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(av)
		aw = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(W-R)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+5)) = uint8(aw)
		X = (u - (t + v)) << (uint(n) % 32)
		Y = T*-11586 + S
		ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(X+Y)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(ax)
		ay = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(Y-X)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(ay)
		Z = Q + (t-v)<<(uint(n)%32)
		aa = U - V
		az = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(Z+aa)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(az)
		aA = int32(*(*uint8)(unsafe.Add(a, uint32(f+int32(uint32(aa-Z)>>(uint(h)%32))&i))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(aA)
		ab = 24
		ac = s + P
		if ac != ab {
			c = c + ab
			s = ac
			continue
		}
		break
		break
	}
	m.G0 = k + 144
	return
}
func Fn22696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, X, Y, Z, v, f, i, l, aa, n, b, c, ab, j, o, ac int32
	var w, ad, p, ae, q, x, af, ag, y, g, z, r, s, A, ah, ai int32
	var B, aj, ak, C, al, am, D, E, h, F, G, an, ao, H, ap, aq int32
	var I, ar, as, J, K, L, d, e, at, au, k, av, aw, t, N, O int32
	var P, Q, R, ax, ay, az, aA, u, S, T, U, V, aB, aC, aD int32
	W = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+124))
	if Y == 8 {
		Z = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if Z == 12 {
			v = 16
		} else {
			v = 1
		}
		f = v
	} else {
		f = 1
	}
	i = 1
	l = l4 << (uint(i) % 32)
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = l + aa
	b = W + 4096
	c = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = 10033
	o = f * j
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l2)+16)))
	w = ab * (o * ac)
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	p = f << 13
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	q = 2048
	x = ad*(p*ae) | q
	af = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ag = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	y = af * (f * ag)
	g = 5793
	z = x + y*g
	r = -8192
	s = 65536
	A = (w+z)<<(uint(i)%32)&r + s
	ah = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(l2)+20)))
	B = ah * (o * ai)
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	C = aj*(p*ak) | q
	al = *(*int32)(unsafe.Add(a, uint32(c)+72))
	am = int32(*(*int16)(unsafe.Add(a, uint32(l2)+36)))
	D = al * (f * am)
	E = C + D*g
	h = 12
	F = (B + E) >> (uint(h) % 32)
	G = A + F*g
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ao = int32(*(*int16)(unsafe.Add(a, uint32(l2)+18)))
	H = an * (o * ao)
	ap = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aq = int32(*(*int16)(unsafe.Add(a, uint32(l2)+34)))
	I = ap * (f * aq)
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
	J = ar*(p*as) | q
	K = I*g + J
	L = (H + K) >> (uint(h) % 32) * j
	d = 16
	e = 32766
	at = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(G+L)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(at)
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(G-L)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(au)
	k = 2147472062
	av = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(F*k+A)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	t = aw + l
	N = (y*k+x)<<(uint(i)%32)&r + s
	O = -11586
	P = (D*O + C) >> (uint(h) % 32)
	Q = N + P*g
	R = (I*O + J) >> (uint(h) % 32) * j
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(Q+R)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ax)
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(Q-R)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(ay)
	az = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(P*k+N)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = aA + l
	S = (z-w)<<(uint(i)%32)&r + s
	T = (E - B) >> (uint(h) % 32)
	U = S + T*g
	V = (K - H) >> (uint(h) % 32) * j
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(U+V)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(aB)
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(U-V)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(aC)
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(b+int32(uint32(T*k+S)>>(uint(d)%32))&e))))
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(aD)
	return
}
func Fn23359(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, I, b, J, K, L, N, O, P, Q, R, S, T, U, c, V int32
	var l, f, g, W, X, Y, Z, aa, n, ab, ac, h, o, ad, ae, p int32
	var af, q, r, s, ag, t, j, ah, ai, u, aj, d, e, ak, al, am int32
	var v, an, ao, ap, w, aq, x, y, z, A, B, C, D, E, k, F int32
	var ar, as int32
	var at, au, av, aw, ax, G, H int64
	i = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < J {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+236))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if P == 0 {
		goto e
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < U {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, _consts[94]))
	c = l1 - N
	if base.I64_extend_i32_s(c) < au {
		goto g
	}
	l = 1
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_div(base.F64_add(base.F64_convert_i32_s(c), float64(-460322.55)), float64(354.3672)), float64(1300)), float64(-1))))
h:
	if l <= 0 {
		d = f
		e = i
		goto d
	}
	g = f + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+228))
	av = m.T0[X].(func(*base.Module, int32, int32, int32) int64)(m, l0, g, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+240))
	n = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		goto b
	}
	h = c - base.I32_wrap_i64(av) + 1
	if h == n {
		goto i
	}
	if n <= h {
		l = h
		f = g
		goto h
	}
	o = f + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+164))
	p = m.T0[ae].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, 0, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if h <= p {
		d = o
		e = i
		goto d
	}
	q = h
	r = i
	s = p
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ag {
		goto b
	}
	t = q - s
	j = r + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+164))
	u = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, j, l2)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if u < t {
		q = t
		r = j
		s = u
		goto j
	}
	d = o
	e = j
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+232))
	aw = m.T0[al].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, d, e, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	v = base.I32_wrap_i64(aw)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+232))
	ax = m.T0[ao].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, d, 0, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = base.I32_wrap_i64(ax)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aq {
		goto b
	}
	G = base.I64_extend_i32_s(int32(-1)) * base.I64_extend_i32_s(v)
	*(*uint32)(unsafe.Add(a, uint32(b+12))) = uint32(G)
	if uint64(G-2147483648) < 18446744069414584320 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = x + c
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	if base.B2i32(c < 0)^base.B2i32(y < x) != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = z + 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = A
	if 0^base.B2i32(A < z) != 0 {
		goto c
	}
	H = base.I64_extend_i32_s(int32(-1)) * base.I64_extend_i32_s(w)
	*(*uint32)(unsafe.Add(a, uint32(b+8))) = uint32(H)
	if uint64(H-2147483648) < 18446744069414584320 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = B + c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = C
	if base.B2i32(c < 0)^base.B2i32(C < B) != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = E
	if 0^base.B2i32(E < D) == 0 {
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+228))
	at = m.T0[R].(func(*base.Module, int32, int32, int32) int64)(m, l0, 1300, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 1
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(T)
	*(*int64)(unsafe.Add(a, _consts[94])) = at
	goto f
g:
	Fn23348(m, l0, l1, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
i:
	d = f + 1
	e = 11
	goto d
k:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = d
	F = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = e
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ar
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(F)
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = as
	goto b
}
func Fn24217(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, bb, b, bc, Y, e, c, bd, Z, be, bf, t, i, u, j, bg int32
	var bh, v, bi, k, aa, ab, w, ac, ad, ae, af, ag, ah, d, x, ai int32
	var bj, aj, y, ak, al, h, am, z, an, l, bk, bl, A, bm, n, ao int32
	var ap, B, aq, ar, as, at, au, av, o, aw, bn, bo, ax, ay, C, az int32
	var bp, f, bq, aA, D, p, aB, aC, E, aD, F, aE, G, H, br, bs int32
	var I, bt, aF, aG, bu, bv, bw, bx, aH, aI, aJ, aK, J, aL, aM, by int32
	var bz, K, bA, aN, aO, bB, bC, bD, bE, L, bF, g, bG, aP, N, q int32
	var O, aQ, aR, aS, P, aT, Q, R, bH, bI, S, bJ, aU, aV, bK, bL int32
	var bM, bN, bO, aW, aX, bP, aY, aZ, T, U, r, bQ, a0, bR, bS, bT int32
	var s, bU, a1, bV, bW, bX int32
	var a2, V, W, a3, a4, a5, a6, a7, a8 int64
	var a9, ba float64
	_, _, _, _, _, _, _, _, _ = be, br, bu, bw, bB, bD, bH, bK, bM
	X = 0
	bb = m.G0
	b = bb + -64
	m.G0 = b
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if Y < X {
		goto g
	}
	e = Y >> 5
h:
	c = l0 + 16
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bd == 0 {
		goto i
	}
	t = -1
	i = e & (e >> 31)
	u = e - i
	j = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if j&1 != 0 {
		d = t
		goto b
	}
	bg = int32(*(*uint16)(unsafe.Add(a, _consts[95])))
	if bg == 0 {
		d = t
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j&2 != 0 {
		goto j
	}
	v = bh
k:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j < 0 {
		goto l
	}
	k = j >> 5
m:
	if i < k {
		goto n
	}
	aa = k
o:
	ab = 0
	if ab <= i {
		goto p
	}
	w = ab
q:
	ac = k - w
	if u < ac {
		goto r
	}
	ad = ac
s:
	ae = 0
	if ae <= u {
		goto t
	}
	af = ae
u:
	ag = Fn26890(m, v+w<<1, af, 23927194, t)
	a = m.M
	if ag != 0 {
		goto v
	}
	ah = -1
w:
	d = ah
b:
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	ai = x >> 5
	if d < 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x < 0 {
		goto y
	}
	y = ai
z:
	if d < y {
		goto A
	}
	ak = y
B:
	al = aj
	h = ak
C:
	if x < 0 {
		goto D
	}
	am = ai
E:
	z = am - h
	an = -1
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if l&1 != 0 {
		o = an
		goto c
	}
	bk = int32(*(*uint16)(unsafe.Add(a, _consts[96])))
	if bk == 0 {
		o = an
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto F
	}
	A = bl
G:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < 0 {
		goto H
	}
	n = l >> 5
I:
	if h < n {
		goto J
	}
	ao = n
K:
	ap = 0
	if ap <= h {
		goto L
	}
	B = ap
M:
	aq = n - B
	if z < aq {
		goto N
	}
	ar = aq
O:
	as = 0
	if as <= z {
		goto P
	}
	at = as
Q:
	au = Fn26890(m, A+B<<1, at, 23927200, -1)
	a = m.M
	if au != 0 {
		goto R
	}
	av = -1
S:
	o = av
c:
	aw = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	bn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ax = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if ax < 0 {
		goto T
	}
	ay = ax >> 5
U:
	if o < ay-1 {
		goto V
	}
W:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if aI == aH {
		goto X
	}
	a2 = base.I64_extend_i32_u(aI)
	if aJ&1 != 0 {
		goto Y
	}
	V = 1
Z:
	aK = int32(uint32(aJ) >> 1)
	if aK != 0 {
		goto aa
	}
	a7 = V
ab:
	a8 = a7
ac:
	a9 = base.F64_convert_i64_u(a8)
	if base.F64_ge(l1, float64(0)) == 0 {
		goto d
	}
	if base.F64_lt(l1, float64(1)) == 0 {
		goto d
	}
	ba = base.F64_floor(base.F64_add(base.F64_mul(l1, a9), float64(0.5)))
ad:
	if aw < aH {
		goto ae
	}
	aM = aw >> 5
af:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn24230(m, b, by, base.I32_trunc_sat_f64_s(ba), l5)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	K = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aN = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aN < K {
		goto ag
	}
	aO = aN >> 5
ah:
	bB = Fn26684(m, l2, l3, K, b, K, aO)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	bD = Fn26647(m, b)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if 0 < d {
		goto ai
	}
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aW = int32(*(*int16)(unsafe.Add(a, uint32(l0)+20)))
	if aW < 0 {
		goto ak
	}
	aX = aW >> 5
al:
	bP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aY = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if aY < 0 {
		goto am
	}
	aZ = aY >> 5
an:
	T = aX + aM - aZ
	U = d
ao:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if r != 0 {
		goto ap
	}
aq:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if s != 0 {
		goto ar
	}
as:
	m.G0 = b - -64
	return
g:
	e = bc
	goto h
i:
	Z = 0
	be = Fn26684(m, l2, l3, Z, c, Z, e)
	a = m.M
	bf = m.ExcPending
	if bf == 0 {
		T = X
		U = e
		goto ao
	}
a:
	return
j:
	v = l0 + 22
	goto k
l:
	k = bi
	goto m
n:
	aa = i
	goto o
p:
	w = aa
	goto q
r:
	ad = u
	goto s
t:
	af = ad
	goto u
v:
	ah = (ag - v) >> 1
	goto w
x:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	al = bj
	h = 0
	goto C
y:
	y = aj
	goto z
A:
	ak = d
	goto B
D:
	am = al
	goto E
F:
	A = l0 + 22
	goto G
H:
	n = bm
	goto I
J:
	ao = h
	goto K
L:
	B = ao
	goto M
N:
	ar = z
	goto O
P:
	at = ar
	goto Q
R:
	av = (au - A) >> 1
	goto S
T:
	ay = bo
	goto U
V:
	C = o + 2
	az = 2147483647
	bp = m.G0
	f = bp - 16
	m.G0 = f
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	D = base.I32_extend16_s(aA)
	if D < 0 {
		goto at
	}
	p = D >> 5
au:
	if C < p {
		goto av
	}
	aB = p
aw:
	aC = 0
	if aC <= C {
		goto ax
	}
	E = aC
ay:
	if aA&17 == 0 {
		goto az
	}
aA:
	G = -2
	H = l0 + 22
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H + E<<1
	br = Fn26636(m, b, 0, f+12, G)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bs
	m.G0 = f + 16
	I = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aF < I {
		goto aB
	}
	aG = aF >> 5
aC:
	bu = Fn26684(m, l2, l3, I, b, I, aG)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	bw = Fn26647(m, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto W
at:
	p = bq
	goto au
av:
	aB = C
	goto aw
ax:
	E = aB
	goto ay
az:
	aD = p - E
	if az < aD {
		goto aD
	}
	F = aD
aE:
	if D&2 != 0 {
		goto aF
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aE != 0 {
		G = F
		H = aE
		goto e
	}
	goto aA
aD:
	F = az
	goto aE
aF:
	G = F
	H = l0 + 22
	goto e
aB:
	aG = bt
	goto aC
X:
	a8 = 0
	goto ac
Y:
	V = a2
	goto Z
aa:
	J = aK
	W = a2
	a3 = V
aG:
	a4 = W * W
	if J&1 != 0 {
		goto aH
	}
	a5 = 1
aI:
	a6 = a5 * a3
	aL = int32(uint32(J)>>1) & 32767
	if aL != 0 {
		J = aL
		W = a4
		a3 = a6
		goto aG
	}
	a7 = a6
	goto ab
aH:
	a5 = a4
	goto aI
d:
	ba = base.F64_div(l1, a9)
	goto ad
ae:
	aM = bn
	goto af
ag:
	aO = bA
	goto ah
ai:
	L = 0
	bF = m.G0
	g = bF - 16
	m.G0 = g
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	N = base.I32_extend16_s(aP)
	if N < L {
		goto aJ
	}
	q = N >> 5
aK:
	if L < q {
		goto aL
	}
	O = q
aM:
	if aP&17 == 0 {
		goto aN
	}
aO:
	Q = -2
	R = l0 + 22
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = R + O<<1
	bH = Fn26636(m, b, 0, g+12, Q)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bI
	m.G0 = g + 16
	S = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if aU < S {
		goto aP
	}
	aV = aU >> 5
aQ:
	bK = Fn26684(m, l2, l3, S, b, S, aV)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	bM = Fn26647(m, b)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	goto aj
aJ:
	q = bG
	goto aK
aL:
	O = L
	goto aM
aN:
	aQ = q - O
	if d < aQ {
		goto aR
	}
	aR = aQ
aS:
	aS = 0
	if aS <= d {
		goto aT
	}
	P = aS
aU:
	if N&2 != 0 {
		goto aV
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aT != 0 {
		Q = P
		R = aT
		goto f
	}
	goto aO
aR:
	aR = d
	goto aS
aT:
	P = aR
	goto aU
aV:
	Q = P
	R = l0 + 22
	goto f
aP:
	aV = bJ
	goto aQ
ak:
	aX = bO
	goto al
am:
	aZ = bP
	goto an
ap:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if U < bQ {
		goto aW
	}
	a0 = 0
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	m.T0[bS].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, r, l1, l2, l3-a0, l4, l5)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto aq
aW:
	a0 = T
	goto aX
ar:
	bU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if U < bU {
		goto aY
	}
	a1 = 0
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(s)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	m.T0[bW].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, s, l1, l2, l3-a1, l4, l5)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	goto as
aY:
	a1 = T
	goto aZ
}
func Fn24833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, ab, b, ac, ad, D, E, F, G, ae, i, e, af, f, ag, r int32
	var ah, j, ai, H, I, aj, J, ak, al, K, am, g, an, ao, d, c int32
	var ap, L, s, t, u, v, N, w, aq, O, ar, as, at, au, x, y int32
	var P, Q, k, l, R, S, av, n, aw, z, o, A, T, U, V, p int32
	var ax, W, ay, X, az, Y, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, Z, aM, aa, q int32
	var B, C int64
	_, _ = ay, aA
	h = 0
	ab = m.G0
	b = ab - 320
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h < ac {
		q = h
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if D < 0 {
		goto f
	}
	E = D >> 5
g:
	if 129 <= E {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 48
	F = b + 44
	G = 128
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if i < 0 {
		goto i
	}
	e = i >> 5
j:
	af = *(*int32)(unsafe.Add(a, uint32(l2)))
	if af <= 0 {
		goto k
	}
	H = e
l:
	I = H
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	J = b + 48
	ak = 0
	*(*uint16)(unsafe.Add(a, uint32(J+I<<1))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	K = Fn26376(m, al, J)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if K != 0 {
		q = K
		goto b
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23940288
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	g = b + 12
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ao = m.G0
	d = ao - 208
	m.G0 = d
	c = Fn26640(m, d+140, l1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if s < 0 {
		goto n
	}
	t = s >> 5
o:
	if t <= 0 {
		l = t
		goto d
	}
	u = 0
	v = s
	N = L
	w = h
p:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v&2 != 0 {
		goto q
	}
	O = aq
r:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(O+u))))
	if ar == 47 {
		goto s
	}
	x = v
	y = N
t:
	P = w + 1
	Q = base.I32_extend16_s(x)
	if Q < 0 {
		goto u
	}
	k = Q >> 5
v:
	if P < k {
		u = u + 2
		v = x
		N = y
		w = P
		goto p
	}
	if k <= 128 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
e:
	aA = Fn26647(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	m.G0 = d + 208
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aC == 23940666 {
		goto w
	}
x:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aD == 23940666 {
		goto y
	}
z:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aE == 23940666 {
		goto A
	}
B:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aF == 23940666 {
		goto C
	}
D:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aG == 23940666 {
		goto E
	}
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if aH == 23940666 {
		goto G
	}
H:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aJ == 23940666 {
		goto I
	}
J:
	aK = Fn24835(m, aI, b+16, l1, l2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	Z = 0
	aM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aM <= Z {
		goto K
	}
	aa = Z
L:
	q = aa
b:
	m.G0 = b + 320
	return q
f:
	E = ad
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	q = h
	goto b
i:
	e = ae
	goto j
k:
	if i&1 != 0 {
		goto M
	}
	f = *(*int32)(unsafe.Add(a, uint32(F)))
	if f != 0 {
		goto N
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	I = e
	goto m
N:
	if e <= 0 {
		j = f
		goto c
	}
	if G < e {
		j = f
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if i&2 != 0 {
		goto O
	}
	r = ag
P:
	if r == f {
		j = f
		goto c
	}
	Fn26902(m, f, r, e)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	j = ah
c:
	ai = Fn26906(m, j, G, e, l2)
	a = m.M
	H = ai
	goto l
O:
	r = l1 + 6
	goto P
a:
	return 0
d:
	R = 0
	S = 129
	av = m.G0
	n = av - 16
	m.G0 = n
	if d == 0 {
		goto Q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if z < 0 {
		goto R
	}
	o = z >> 5
S:
	if R < o {
		goto T
	}
	A = o
U:
	T = o - A
	if l < T {
		goto V
	}
	U = T
W:
	V = 0
	if V <= l {
		goto X
	}
	p = V
Y:
	if p <= S {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	ay = Fn26907(m, d, S, p, n+12)
	a = m.M
Q:
	m.G0 = n + 16
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = C
	X = 0
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = X
	Fn26790(m, an, d, g, d+204)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+204))
	if 0 < Y {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	goto e
n:
	t = L
	goto o
q:
	O = c + 6
	goto r
s:
	Fn26682(m, c, w, 58)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = au
	y = at
	goto t
u:
	k = y
	goto v
R:
	o = aw
	goto S
T:
	A = R
	goto U
V:
	U = l
	goto W
X:
	p = U
	goto Y
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z&2 != 0 {
		goto ab
	}
	W = ax
ac:
	Fn26399(m, A<<1+W, d, p)
	a = m.M
	goto aa
ab:
	W = c + 6
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto J
K:
	aa = aK
	goto L
}
func Fn24935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, af, b, ag, ah, ai, aj, ak, al, am, y, an, z, ao, f, ap int32
	var aq, ar, A, B, C, k, as, at, au, c, av, l, aw, ax, ay, az int32
	var d, aA, g, aB, aC, aD, D, E, F, G, n, aE, H, o, p, aF int32
	var aG, I, J, K, L, aH, q, N, aI, aJ, aK, aL, aM, aN, e, O int32
	var aO, aP, P, Q, R, r, s, h, i, S, T, U, V, W, X, Y int32
	var Z, aa, ab, t, aQ, j, u, v, aR, ac, ad, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, w, ae int32
	_, _, _, _, _, _ = ay, aJ, aL, aX, a5, a7
	x = 0
	af = m.G0
	b = af - 192
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x < ag {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[97]))
	if ah == 2 {
		goto f
	}
	ai = Fn26496(m, 25704188)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai == 0 {
		goto f
	}
	Fn24306(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[98])) = al
	Fn26497(m, 25704188)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = *(*int32)(unsafe.Add(a, _consts[99]))
	z = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao <= z {
		goto m
	}
	f = z
n:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ap {
		w = x
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch aq {
	case 0:
		C = 9355702
		goto g
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	y = *(*int32)(unsafe.Add(a, _consts[98]))
	if y <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto c
a:
	return 0
m:
	f = an
	goto n
d:
	m.G0 = b + 192
	return w
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = b + 8
	av = m.G0
	l = av - 48
	m.G0 = l
	aw = Fn26516(m, l1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	ae = 16
	ay = Fn25528(m, b+ae, f+ae)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	d = Fn25528(m, b+52, l0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < aB {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aC == 0 {
		goto r
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch aD {
	case 0:
		o = 9355702
		goto e
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if as != 0 {
		goto u
	}
v:
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au + 1
	w = f
	goto d
g:
	k = C
	goto h
o:
	C = l0 + 19
	goto g
p:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	A = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if A != 0 {
		goto w
	}
	B = 9355702
x:
	k = B
	goto h
w:
	B = A
	goto x
u:
	at = Fn27948(m, k, 8454269)
	a = m.M
	if at != 0 {
		goto q
	}
	goto v
b:
	m.G0 = l + 48
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(ac)
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 23941404
	ad = b + 52
	aS = Fn25528(m, b+156, ad)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn22808(m, aU, b+144, c, b+140, l1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 23941404
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aX = Fn25523(m, aS)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Fn26767(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	Fn26767(m, a1)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	Fn26767(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	a5 = Fn25523(m, ad)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = Fn25523(m, b+16)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	w = aW
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
i:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	switch aF {
	case 0:
		K = 9355702
		goto j
	case 1:
		goto y
	case 2:
		goto z
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = o
	goto i
s:
	o = d + 19
	goto e
t:
	D = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		o = E
		goto e
	}
	F = 9355702
	G = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if G != 0 {
		goto A
	}
	n = F
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aE == 64 {
		goto C
	}
	H = n
D:
	p = H
	goto i
A:
	n = G
	goto B
C:
	H = F
	goto D
k:
	aH = Fn27948(m, L, p)
	a = m.M
	if aH == 0 {
		goto b
	}
	q = 0
	N = Fn25527(m, l+12, p, q, q, q)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = Fn25531(m, d, N)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = Fn25523(m, N)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if aN == 0 {
		goto E
	}
	e = b + 88
	O = Fn25546(m, l0, 8661969, e, 15, l1)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aP {
		goto F
	}
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(O+e))) = uint8(P)
	if O == P {
		goto b
	}
	if e == 0 {
		goto G
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if R != 0 {
		goto H
	}
	Z = Q
I:
	if Z&255 != 0 {
		goto J
	}
	aa = 0
K:
	ab = aa
L:
	t = ab
l:
	if t == 0 {
		goto M
	}
	if e != 0 {
		goto N
	}
O:
	Fn24936(m, d, 8661969, e, l1)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto b
j:
	L = K
	goto k
y:
	K = d + 19
	goto j
z:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	I = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if I != 0 {
		goto P
	}
	J = 9355702
Q:
	L = J
	goto k
P:
	J = I
	goto Q
E:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto b
G:
	t = -1
	goto l
H:
	r = b + 89
	s = 8472683
	h = Q
	i = R
R:
	if h&255 == 0 {
		goto S
	}
	if uint32((i-65)&255) < 26 {
		goto T
	}
	S = i
U:
	T = 255
	if uint32((h-65)&T) < 26 {
		goto V
	}
	U = h
W:
	V = S&T - U&255
	if V != 0 {
		ab = V
		goto L
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	Y = 1
	if X != 0 {
		r = r + Y
		s = s + Y
		h = W
		i = X
		goto R
	}
	Z = W
	goto I
S:
	t = 1
	goto l
T:
	S = i | 32
	goto U
V:
	U = h | 32
	goto W
J:
	aa = -1
	goto K
M:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aQ)
	goto b
N:
	j = e
X:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32((u-65)&255) < 26 {
		goto Y
	}
	v = u
Z:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(v)
	if v&255 != 0 {
		j = j + 1
		goto X
	}
	goto O
Y:
	v = u | 32
	goto Z
}
func Fn25686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, N, x, y, O, i, at, au, av, P, Q, R, S, z, T, U int32
	var V, j, A, B, C, D, E, k, W, f, X, d, l, Y, Z, aw int32
	var ax, g, aa, F, r, ab, e, ay, az, s, aA, ac, aB, ad, ae, G int32
	var af, ag, aC, H, ah, ai, aD, aj, aE, ak, aF, al, am, an, p, h int32
	var q, n, b, o, c, aG, aH, ao, ap, aq, I, aI, aJ, ar, t, as int32
	var u, aK, aL, v, J, K, w int32
	_ = at
	L = 0
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if l2 != 0 {
		goto i
	}
	x = L
j:
	y = x + 2
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l1+x))))
	if O == 0 {
		goto k
	}
	if uint32(O) < uint32(N) {
		x = y
		goto j
	}
k:
	i = l1 + y - 2
	if l3 == 0 {
		goto d
	}
	if y == 2 {
		goto d
	}
	at = Fn25676(m, l3, l1, i, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
d:
	av = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < av {
		goto l
	}
	P = 0
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if Q == P {
		U = i
		goto m
	}
	R = i
	S = Q
n:
	if S == 0 {
		goto o
	}
	z = R + 2
	T = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if T != P {
		R = z
		S = T
		goto n
	}
	U = z
m:
	V = U
p:
	j = V
	A = i
q:
	B = A
	C = 0
	D = A
	E = L
e:
	k = B
	W = C
r:
	if j == k {
		w = k
		goto c
	}
	f = k
	X = W
s:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(d) < uint32(N) {
		F = X
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Z = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>5)&2046))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(Y+d&63<<(uint(Z)%32)+ax<<(uint(Z)%32)))))
	if g&65023 == 64512 {
		F = g
		goto f
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(aa) <= uint32(g) {
		goto t
	}
	F = g
f:
	h = f + 2
	q = d
	n = F
a:
	if h != j {
		f = h
		X = n
		goto s
	}
	b = h
	o = q
	c = n
g:
	if b != k {
		goto u
	}
	if uint32(o) < 65536 {
		goto v
	}
	ao = 4
w:
	ap = b + ao
	if l3 != 0 {
		I = ap
		goto h
	}
	t = ap
	as = E
	u = D
x:
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(aK) <= uint32(c) {
		goto y
	}
z:
	if 64511 < uint32(c) {
		goto A
	}
	v = 0
B:
	J = v & 255
	if uint32(J) < 2 {
		goto C
	}
	K = u
D:
	if J == 0 {
		B = t
		C = c
		D = K
		E = v
		goto e
	}
	if uint32(as&255) <= uint32(J) {
		B = t
		C = c
		D = K
		E = v
		goto e
	}
	w = u
c:
	return w
i:
	j = l2
	A = l1
	goto q
b:
	return 0
l:
	return i
o:
	V = 0
	goto p
E:
	if uint32(o) < 65536 {
		goto F
	}
	ar = 4
G:
	t = b + ar
	as = 0
	u = b
	goto x
t:
	if d&64512 != 55296 {
		b = f
		o = d
		c = g
		goto g
	}
	r = f + 2
	if r == j {
		h = r
		q = d
		n = g
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if ab&64512 != 56320 {
		h = r
		q = d
		n = g
		goto a
	}
	e = d<<10 + ab - 56613888
	ay = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ay <= e {
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+22)))
	if aA != 0 {
		goto I
	}
	ac = 2040
J:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(s+e>>14<<1+ac))))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(s+int32(uint32(e)>>8)&62+aB<<1))))
	ae = ad & 65535
	G = int32(uint32(e) >> 4)
	af = G & 31
	if 0 <= ad {
		goto K
	}
	H = 1
	ah = 2
	ai = s + ae&32767<<(uint(H)%32) + G&24<<(uint(H)%32) + int32(uint32(af)>>(uint(ah)%32))&6
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	aj = G & 7 << (uint(H) % 32)
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(ai+aj)+2)))
	ak = aD<<(uint(aj+ah)%32)&196608 | aE
L:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	al = ak + e&15
	am = aF
M:
	an = f + 4
	p = int32(*(*uint16)(unsafe.Add(a, uint32(Y+al<<1))))
	if p&65023 == 64512 {
		h = an
		q = e
		n = p
		goto a
	}
	if uint32(am) <= uint32(p) {
		b = f
		o = e
		c = p
		goto g
	}
	h = an
	q = e
	n = p
	goto a
H:
	az = *(*int32)(unsafe.Add(a, uint32(l)+12))
	al = az - 2
	am = aa
	goto M
I:
	ac = 128
	goto J
K:
	ag = 1
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(s+af<<(uint(ag)%32)+ae<<(uint(ag)%32)))))
	ak = aC
	goto L
h:
	aI = Fn25688(m, l0, o, c, l3, l4)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		k = I
		W = c
		goto r
	}
	w = I
	goto c
N:
	if uint32(o) < 65536 {
		goto O
	}
	aq = 4
P:
	I = b + aq
	goto h
u:
	if l3 != 0 {
		goto Q
	}
	if j != b {
		goto E
	}
	return b
Q:
	aG = Fn25676(m, l3, k, b, l4)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if j == b {
		goto R
	}
	if aG != 0 {
		goto N
	}
	return b
R:
	return b
v:
	ao = 2
	goto w
O:
	aq = 2
	goto P
F:
	ar = 2
	goto G
y:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(c) < uint32(aL) {
		w = u
		goto c
	}
	goto z
A:
	v = int32(uint32(c) >> 1)
	goto B
C:
	K = t
	goto D
}
func Fn25750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, c, v, d, w, x, y, z, A, B, C, p, D, b, E, F int32
	var G, H, I, J, K, L, N, O, P, Q, R, S, j, T, e, k int32
	var l, n, U, V, h, W, X, Y, Z, q, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, r, i, aj, ak, al, am, s, an, ao, ap, aq, ar, o int32
	var as, f, at, au, av, aw, ax, g, ay, az, aA, aB, aC, aD, aE, t int32
	var aF, aG, aH, aI int32
	_, _ = F, P
	u = m.G0
	c = u - 48
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < v {
		goto c
	}
	d = l3 - l2
	if 0 <= d {
		goto e
	}
f:
	x = Fn27028(m, l4, d, l6)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
g:
	if 0 <= d {
		goto h
	}
i:
	A = Fn27028(m, l5, d, l6)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < C {
		goto c
	}
	p = Fn25525(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = Fn25338(m, p, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25523(m, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l6)))
	if H <= 0 {
		goto k
	}
	if b == 0 {
		goto c
	}
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	m.T0[aH].(func(*base.Module, int32))(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
c:
	m.G0 = c + 48
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if d <= w {
		goto g
	}
	goto f
a:
	return
h:
	z = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if d <= z {
		goto j
	}
	goto i
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	m.T0[J].(func(*base.Module, int32, int32, int32))(m, b, l1, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < L {
		goto b
	}
	if l2 != 0 {
		goto l
	}
m:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+52))
	j = m.T0[S].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if j == -1 {
		goto n
	}
	if l3 <= j {
		goto o
	}
	k = j
	n = l2
	e = k
	l = n
p:
	if l2 < e {
		goto q
	}
r:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	o = m.T0[ar].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if o == -1 {
		f = e
		goto d
	}
	if o < l3 {
		k = o
		n = e
		e = k
		l = n
		goto p
	}
	f = e
d:
	if l3 <= f {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < at {
		goto b
	}
	Fn26923(m, l1, base.I64_extend_i32_s(f), base.I64_extend_i32_s(l3), c, l6)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < av {
		goto b
	}
	Fn24181(m, l4, f, l6)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = m.G0
	g = ax - 16
	m.G0 = g
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(ay)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = Fn26377(m, az, c, g+15)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	if aC == 0 {
		goto s
	}
	t = aA
t:
	m.G0 = g + 16
	Fn24181(m, l5, t, l6)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+64))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
n:
	f = l2
	goto d
o:
	f = l2
	goto d
q:
	Fn26923(m, l1, base.I64_extend_i32_s(l), base.I64_extend_i32_s(e), c, l6)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < V {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if -1 <= h {
		goto u
	}
v:
	X = Fn27028(m, l4, h+1, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == 0 {
		goto w
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	q = Z
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	*(*int32)(unsafe.Add(a, uint32(aa+q<<2))) = l
	ab = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ab + 1
w:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = Fn26377(m, ad, c, c+47)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if ag == 0 {
		goto y
	}
	r = ae
z:
	i = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	if -1 <= i {
		goto A
	}
B:
	ak = Fn27028(m, l5, i+1, l6)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == 0 {
		goto C
	}
	am = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	s = am
D:
	an = *(*int32)(unsafe.Add(a, uint32(l5)+16))
	*(*int32)(unsafe.Add(a, uint32(an+s<<2))) = r
	ao = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = ao + 1
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ap {
		goto b
	}
	goto r
u:
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if h < W {
		q = h
		goto x
	}
	goto v
y:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	r = ai
	goto z
A:
	aj = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if i < aj {
		s = i
		goto D
	}
	goto B
s:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+24))
	t = aE
	goto t
}
func Fn26072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ap, b, aq, ar, G, H, I, J, as, at, K, c, au, av, aw, k int32
	var ax, l, L, ay, N, az, f, n, aA, d, aB, O, o, g, P, Q int32
	var p, R, S, T, q, U, r, s, aC, aD, aE, t, V, aF, u, aG int32
	var v, W, aH, X, aI, h, w, aJ, e, aK, Y, x, i, Z, aa, y int32
	var ab, ac, ad, z, ae, A, B, aL, aM, af, aN, ag, aO, ah, C, aP int32
	var D, ai, E, aQ, aj, aR, aS, ak, aT, aU, aV, aW, aX, al, aY, aZ int32
	var a0, F, am, an, a1, j, a2, a3, a4, ao, a5, a6, a7, a8, a9, ba int32
	var bb, bc int32
	_, _, _, _, _, _, _ = aC, aL, aU, aW, aZ, a9, bb
	ap = m.G0
	b = ap - 128
	m.G0 = b
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aq {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if G < H {
		goto g
	}
	I = G
h:
	if I != 0 {
		goto b
	}
	if H == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	F = 1024
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am <= F {
		goto k
	}
	an = am
l:
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if 0 <= a1 {
		goto m
	}
	j = an
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if a2 < j {
		goto o
	}
p:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn25974(m, l0, l1, a6, l2)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if a8 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
b:
	m.G0 = b + 128
	return
g:
	I = ar
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	a9 = Fn26647(m, b)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = Fn26647(m, b - -64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if J == 0 {
		goto q
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if as&1 != 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	K = 8
	c = l0 + K
	Fn25994(m, at, J, K, 17813, c, 0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < av {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	k = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if l < 0 {
		goto s
	}
	L = l >> 5
t:
	if uint32(k) < uint32(L) {
		goto u
	}
	f = 65535
v:
	n = k + 1
	aA = m.G0
	d = aA - 16
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = base.I32_extend16_s(O)
	if o < 0 {
		goto w
	}
	g = o >> 5
x:
	if n < g {
		goto y
	}
	P = g
z:
	Q = 0
	if Q <= n {
		goto A
	}
	p = Q
B:
	if O&17 == 0 {
		goto C
	}
D:
	r = -2
	s = l0 + 14
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + p<<1
	aC = Fn26636(m, b - -64, 0, d+12, r)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aD
	m.G0 = d + 16
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if 2 <= aE {
		goto E
	}
F:
	aZ = Fn26647(m, b - -64)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
a:
	return
s:
	L = ax
	goto t
u:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l&2 != 0 {
		goto G
	}
	N = ay
H:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+N))))
	f = az
	goto v
G:
	N = l0 + 14
	goto H
w:
	g = aB
	goto x
y:
	P = n
	goto z
A:
	p = P
	goto B
C:
	R = g - p
	if f < R {
		goto I
	}
	S = R
J:
	T = 0
	if T <= f {
		goto K
	}
	q = T
L:
	if o&2 != 0 {
		goto M
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if U != 0 {
		r = q
		s = U
		goto e
	}
	goto D
I:
	S = f
	goto J
K:
	q = S
	goto L
M:
	r = q
	s = l0 + 14
	goto e
E:
	t = 8
	V = 1
N:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = *(*int32)(unsafe.Add(a, uint32(aF+t)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l0)+12)))
	if v < 0 {
		goto O
	}
	W = v >> 5
P:
	if uint32(u) < uint32(W) {
		goto Q
	}
	h = 65535
R:
	w = u + 1
	aJ = m.G0
	e = aJ - 16
	m.G0 = e
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	x = base.I32_extend16_s(Y)
	if x < 0 {
		goto S
	}
	i = x >> 5
T:
	if w < i {
		goto U
	}
	Z = i
V:
	aa = 0
	if aa <= w {
		goto W
	}
	y = aa
X:
	if Y&17 == 0 {
		goto Y
	}
Z:
	A = -2
	B = l0 + 14
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + y<<1
	aL = Fn26636(m, b, 0, e+12, A)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aM
	m.G0 = e + 16
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+68)))
	if af&1 != 0 {
		goto aa
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if ag&1 != 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah = base.I32_extend16_s(af)
	if ah < 0 {
		goto ab
	}
	C = ah >> 5
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = base.I32_extend16_s(ag)
	if D < 0 {
		goto ad
	}
	ai = D >> 5
ae:
	if C != ai {
		goto c
	}
	E = b - -64
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if D&2 != 0 {
		goto af
	}
	aj = aQ
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(E)+16))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if aS&2 != 0 {
		goto ah
	}
	ak = aR
ai:
	aT = Fn27942(m, ak, aj, C<<1)
	a = m.M
	if aT == 0 {
		goto d
	}
c:
	aU = Fn26654(m, b - -64, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	aW = Fn26647(m, b)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	al = V + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if al < aY {
		t = t + 8
		V = al
		goto N
	}
	goto F
O:
	W = aG
	goto P
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if v&2 != 0 {
		goto aj
	}
	X = aH
ak:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1+X))))
	h = aI
	goto R
aj:
	X = l0 + 14
	goto ak
S:
	i = aK
	goto T
U:
	Z = w
	goto V
W:
	y = Z
	goto X
Y:
	ab = i - y
	if h < ab {
		goto al
	}
	ac = ab
am:
	ad = 0
	if ad <= h {
		goto an
	}
	z = ad
ao:
	if x&2 != 0 {
		goto ap
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae != 0 {
		A = z
		B = ae
		goto f
	}
	goto Z
al:
	ac = h
	goto am
an:
	z = ac
	goto ao
ap:
	A = z
	B = l0 + 14
	goto f
aa:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if aN&1 == 0 {
		goto c
	}
	goto d
ab:
	C = aO
	goto ac
ad:
	ai = aP
	goto ae
af:
	aj = b + 6
	goto ag
ah:
	ak = E + 6
	goto ai
k:
	an = F
	goto l
m:
	j = F
	goto n
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25407(m, a3)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	ao = Fn25405(m, j<<1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ao
	if ao != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
}
func Fn26122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, o, p, b, t, T, u, v, c, U, w, j, x, y, V, q int32
	var r, d, z, W, A, B, e, X, C, k, D, E, F, G, Y, h int32
	var H, f, Z, aa, I, l, J, K, L, N, O, i, P, g, ab, ac int32
	var Q, n, R, S, ad int32
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return ad
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	if 0 <= l1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = L
	P = 1 - l1
i:
	if i <= O {
		goto a
	}
	g = i - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	if g <= O {
		n = g
		goto b
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(N+g<<1))))
	if ab&-1024 != 56320 {
		n = g
		goto b
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(N+i<<1-4))))
	if ac&64512 != 55296 {
		n = g
		goto b
	}
	Q = i - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	n = Q
b:
	R = 1
	S = P - R
	if R < S {
		i = n
		P = S
		goto i
	}
	goto a
g:
	if 0 < l1 {
		goto j
	}
	if 0 <= l1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = Y
	H = 1 - l1
k:
	if h <= G {
		goto a
	}
	f = h - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	if f <= G {
		l = f
		goto c
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(F+f<<1))))
	if Z&-1024 != 56320 {
		l = f
		goto c
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(F+h<<1-4))))
	if aa&64512 != 55296 {
		l = f
		goto c
	}
	I = h - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	l = I
c:
	J = 1
	K = H - J
	if J < K {
		h = l
		H = K
		goto k
	}
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	if l1 <= 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = s
	t = l1 + 1
l:
	if b < p {
		goto m
	}
	if 0 <= p {
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(o+b<<1))))
	if u == 0 {
		goto a
	}
	v = u
n:
	c = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if v&64512 != 55296 {
		j = c
		goto d
	}
	if c == p {
		j = c
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(o+c<<1))))
	if U&64512 != 56320 {
		j = c
		goto d
	}
	w = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	j = w
d:
	x = 1
	y = t - x
	if x < y {
		b = j
		t = y
		goto l
	}
	goto a
m:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(o+b<<1))))
	v = T
	goto n
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = V
	z = l1 + 1
o:
	if d < r {
		goto p
	}
	if 0 <= r {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(q+d<<1))))
	if A == 0 {
		goto a
	}
	B = A
q:
	e = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if B&64512 != 55296 {
		k = e
		goto e
	}
	if e == r {
		k = e
		goto e
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(q+e<<1))))
	if X&64512 != 56320 {
		k = e
		goto e
	}
	C = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	k = C
e:
	D = 1
	E = z - D
	if D < E {
		d = k
		z = E
		goto o
	}
	goto a
p:
	W = int32(*(*uint16)(unsafe.Add(a, uint32(q+d<<1))))
	B = W
	goto q
}
func Fn26228(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, k, n, o, g, D, X, E, F, Y, G, H, s, l, b, e int32
	var c, I, J, K, t, u, v, L, N, w, x, y, O, P, z, A int32
	var B, p, q, r, Q, R, S, d, f, h, Z, T, U, V, aa, ab int32
	var i, j, ac, W int32
	C = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = k + 37
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = int32(*(*int8)(unsafe.Add(a, uint32(k)+36)))
	if E <= C {
		goto e
	}
	if uint32(o) <= uint32(D) {
		goto e
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(F)
	Y = *(*int32)(unsafe.Add(a, uint32(k)+44))
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = F
	G = Y - 1
	H = 1
i:
	s = H
	l = G
	b = X
	e = E
	c = D
f:
	if s == 0 {
		goto j
	}
	if 3 < uint32(e) {
		d = l
		f = b
		h = e
		goto a
	}
	if uint32(g) <= uint32(b) {
		p = l
		q = b
		r = e
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(J)
	K = 1
	t = b + K
	u = J | l<<8
	v = e + K
	if v == 4 {
		goto k
	}
	if uint32(g) <= uint32(t) {
		goto l
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(L)
	N = 2
	w = b + N
	x = L | u<<8
	y = e + N
	if y == 4 {
		goto m
	}
	if uint32(g) <= uint32(w) {
		goto n
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(y+n))) = uint8(O)
	P = 3
	z = b + P
	A = O | x<<8
	B = e + P
	if B == 4 {
		goto o
	}
	if uint32(z) < uint32(g) {
		goto p
	}
	p = A
	q = z
	r = B
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+44)) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+36)) = uint8(r)
	i = q
	j = c
b:
	if uint32(g) <= uint32(i) {
		goto d
	}
	if uint32(j) < uint32(o) {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ac {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	return
e:
	G = C
	H = 0
	goto i
g:
	s = 0
	l = d
	b = f
	e = h
	c = W
	goto f
j:
	if uint32(g) <= uint32(b) {
		i = b
		j = c
		goto b
	}
	I = 0
	if uint32(o) <= uint32(c) {
		i = b
		j = c
		goto b
	}
	s = 1
	l = I
	e = I
	goto f
a:
	if 1114111 < uint32(d) {
		goto h
	}
	if d&2095104 == 55296 {
		goto h
	}
	if uint32(d) <= 65535 {
		goto q
	}
	Z = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	T = d&1023 | -9216
	U = c + 2
	if uint32(U) < uint32(o) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(V)+116)) = uint16(T)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(V)+65)) = uint8(aa)
	i = f
	j = U
	goto b
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(B+n))) = uint8(R)
	S = 4
	d = R | A<<8
	f = b + S
	h = S
	goto a
k:
	d = u
	f = t
	h = 4
	goto a
l:
	p = u
	q = t
	r = v
	goto c
m:
	d = x
	f = w
	h = 4
	goto a
n:
	p = x
	q = w
	r = y
	goto c
o:
	d = A
	f = z
	h = 4
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ab)+36)) = uint8(h)
	i = f
	j = c
	goto b
q:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(d)
	W = c + 2
	goto g
r:
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(T)
	W = c + 4
	goto g
}
func Fn26230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, t, b, k, aQ, u, v, ag, C, h, D, E, F, G, aR, H int32
	var I, w, J, K, L, N, O, aS, P, Q, R, x, S, T, U, V int32
	var W, l, y, e, ah, ai, X, aj, Y, aT, Z, ak, al, am, an, ao int32
	var ap, c, aq, d, aU, ar, aV, as, aW, at, aX, au, aY, av, aZ, aw int32
	var a0, ax, a1, z, ay, az, aa, a2, aA, aB, aC, g, ab, f, n, i int32
	var A, o, aD, aE, j, aF, aG, aH, a3, ac, aI, a4, a5, p, ad, aJ int32
	var a6, q, ae, aK, a7, r, af, aL, a8, aM, aN, a9, ba, bb, aO, aP int32
	var s, bc int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(t) {
		goto j
	}
k:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aQ == 1 {
		goto l
	}
	aa = k
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if aA == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = 0
	aB = 0
	aC = 1
o:
	g = a2
	ab = aC
	f = B
	n = aA
	i = aB
d:
	if ab == 0 {
		goto p
	}
	if uint32(t) <= uint32(f) {
		goto q
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aD&64512 != 56320 {
		aM = f
		aN = n
		goto e
	}
	aE = f
	j = n<<10 + aD - 56613888
	aF = f + 2
r:
	aG = int32(uint32(j) >> 8)
	aH = int32(uint32(j)>>16) & 31
	if uint32(g) < uint32(b) {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ac)+63)))
	a4 = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+63)) = uint8(a4)
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+aI+76))) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	p = g
t:
	if uint32(b) <= uint32(p) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aH)
	q = p + 1
v:
	if uint32(b) <= uint32(q) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aG)
	r = q + 1
x:
	if uint32(b) <= uint32(r) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(j)
	aO = r + 1
z:
	g = aO
	ab = 0
	f = aE
	n = j
	i = aF
	goto d
l:
	u = 24290708
	v = 4
	ag = l0 + 16
	C = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto f
	}
	if uint32(h) < uint32(b) {
		goto A
	}
	T = u
	U = h
	V = v
	W = D
g:
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	l = T
	y = U
	e = V
b:
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	if 0 < e {
		goto B
	}
C:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+52)) = 0
	aa = az
	goto m
A:
	K = u
	L = v
	N = h
	O = D
D:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(O))) = -1
	P = 1
	Q = L - P
	R = O + 4
	x = N + P
	S = K + P
	if uint32(L) < 2 {
		T = S
		U = x
		V = Q
		W = R
		goto g
	}
	if uint32(x) < uint32(b) {
		K = S
		L = Q
		N = x
		O = R
		goto D
	}
	T = S
	U = x
	V = Q
	W = R
	goto g
f:
	if uint32(b) <= uint32(h) {
		goto E
	}
	E = u
	F = v
	G = h
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	H = 1
	I = F - H
	w = G + H
	J = E + H
	if uint32(F) < 2 {
		l = J
		y = w
		e = I
		goto b
	}
	if uint32(w) < uint32(b) {
		E = J
		F = I
		G = w
		goto F
	}
	l = J
	y = w
	e = I
	goto b
E:
	l = u
	y = h
	e = v
	goto b
B:
	if k == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+63)) = uint8(e)
	ah = k + 76
	ai = e & 7
	if ai == 0 {
		goto G
	}
	X = l
	aj = ai
	Y = ah
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aT)
	Z = 1
	ak = Y + Z
	al = X + Z
	am = aj - Z
	if am != 0 {
		X = al
		aj = am
		Y = ak
		goto H
	}
	an = al
	ao = ak
	ap = e & -8
I:
	if uint32(e) < 8 {
		goto h
	}
	c = an
	aq = ap + 8
	d = ao
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aU)
	ar = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	*(*uint8)(unsafe.Add(a, uint32(d+ar))) = uint8(aV)
	as = 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	*(*uint8)(unsafe.Add(a, uint32(d+as))) = uint8(aW)
	at = 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+at))))
	*(*uint8)(unsafe.Add(a, uint32(d+at))) = uint8(aX)
	au = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+au))))
	*(*uint8)(unsafe.Add(a, uint32(d+au))) = uint8(aY)
	av = 5
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+av))))
	*(*uint8)(unsafe.Add(a, uint32(d+av))) = uint8(aZ)
	aw = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aw))))
	*(*uint8)(unsafe.Add(a, uint32(d+aw))) = uint8(a0)
	ax = 7
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	*(*uint8)(unsafe.Add(a, uint32(d+ax))) = uint8(a1)
	z = 8
	ay = aq - z
	if z < ay {
		c = c + z
		aq = ay
		d = d + z
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	an = l
	ao = ah
	ap = e
	goto I
n:
	aB = B
	aC = 0
	goto o
a:
	if uint32(t) <= uint32(s) {
		goto c
	}
	if uint32(g) < uint32(b) {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bc {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	s = aP
	goto a
i:
	goto K
q:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = n
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bb != 0 {
		aP = f
		goto i
	}
	s = f
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+56)) = aN
	aP = aM
	goto i
p:
	if uint32(t) <= uint32(i) {
		goto L
	}
	if uint32(b) <= uint32(g) {
		goto M
	}
	A = i + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if o&63488 != 55296 {
		aE = A
		j = o
		aF = A
		goto r
	}
	if o&56320 != 55296 {
		aM = A
		aN = o
		goto e
	}
	ab = 1
	f = A
	n = o
	goto d
L:
	s = i
	goto a
M:
	s = i
	goto a
s:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a3)
	p = g + 1
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	a6 = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(ad+aJ+76))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	q = p
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ae)+63)))
	a7 = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(ae+aK+76))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = q
	goto x
y:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	a8 = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(a8)
	*(*uint8)(unsafe.Add(a, uint32(af+aL+76))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aO = r
	goto z
}
func Fn26235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, t, b, k, aQ, u, v, ag, C, h, D, E, F, G, aR, H int32
	var I, w, J, K, L, N, O, aS, P, Q, R, x, S, T, U, V int32
	var W, l, y, e, ah, ai, X, aj, Y, aT, Z, ak, al, am, an, ao int32
	var ap, c, aq, d, aU, ar, aV, as, aW, at, aX, au, aY, av, aZ, aw int32
	var a0, ax, a1, z, ay, az, aa, a2, aA, aB, aC, ab, g, f, n, i int32
	var A, o, aD, aE, j, aF, aG, aH, ac, aI, a3, p, ad, aJ, a4, q int32
	var ae, aK, a5, r, af, aL, a6, a7, a8, aM, aN, a9, ba, bb, aO, aP int32
	var s, bc int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(B) < uint32(t) {
		goto j
	}
k:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if aQ == 1 {
		goto l
	}
	aa = k
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	if aA == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = 0
	aB = 0
	aC = 1
o:
	ab = aC
	g = a2
	f = B
	n = aA
	i = aB
d:
	if ab == 0 {
		goto p
	}
	if uint32(t) <= uint32(f) {
		goto q
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aD&64512 != 56320 {
		aM = f
		aN = n
		goto e
	}
	aE = f
	j = n<<10 + aD - 56613888
	aF = f + 2
r:
	aG = int32(uint32(j) >> 8)
	aH = int32(uint32(j)>>16) & 31
	if uint32(g) < uint32(b) {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aI = int32(*(*int8)(unsafe.Add(a, uint32(ac)+63)))
	a3 = aI + 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+63)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(ac+aI+76))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	p = g
t:
	if uint32(b) <= uint32(p) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aG)
	q = p + 1
v:
	if uint32(b) <= uint32(q) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aH)
	r = q + 1
x:
	if uint32(b) <= uint32(r) {
		goto y
	}
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(a8)
	aO = r + 1
z:
	ab = 0
	g = aO
	f = aE
	n = j
	i = aF
	goto d
l:
	u = 24290716
	v = 4
	ag = l0 + 16
	C = l0 + 24
	h = *(*int32)(unsafe.Add(a, uint32(ag)))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto f
	}
	if uint32(h) < uint32(b) {
		goto A
	}
	T = u
	U = h
	V = v
	W = D
g:
	*(*int32)(unsafe.Add(a, uint32(C))) = W
	l = T
	y = U
	e = V
b:
	*(*int32)(unsafe.Add(a, uint32(ag))) = y
	if 0 < e {
		goto B
	}
C:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(az)+52)) = 0
	aa = az
	goto m
A:
	K = u
	L = v
	N = h
	O = D
D:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aS)
	*(*int32)(unsafe.Add(a, uint32(O))) = -1
	P = 1
	Q = L - P
	R = O + 4
	x = N + P
	S = K + P
	if uint32(L) < 2 {
		T = S
		U = x
		V = Q
		W = R
		goto g
	}
	if uint32(x) < uint32(b) {
		K = S
		L = Q
		N = x
		O = R
		goto D
	}
	T = S
	U = x
	V = Q
	W = R
	goto g
f:
	if uint32(b) <= uint32(h) {
		goto E
	}
	E = u
	F = v
	G = h
F:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aR)
	H = 1
	I = F - H
	w = G + H
	J = E + H
	if uint32(F) < 2 {
		l = J
		y = w
		e = I
		goto b
	}
	if uint32(w) < uint32(b) {
		E = J
		F = I
		G = w
		goto F
	}
	l = J
	y = w
	e = I
	goto b
E:
	l = u
	y = h
	e = v
	goto b
B:
	if k == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(k)+63)) = uint8(e)
	ah = k + 76
	ai = e & 7
	if ai == 0 {
		goto G
	}
	X = l
	aj = ai
	Y = ah
H:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aT)
	Z = 1
	ak = Y + Z
	al = X + Z
	am = aj - Z
	if am != 0 {
		X = al
		aj = am
		Y = ak
		goto H
	}
	an = al
	ao = ak
	ap = e & -8
I:
	if uint32(e) < 8 {
		goto h
	}
	c = an
	aq = ap + 8
	d = ao
J:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aU)
	ar = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	*(*uint8)(unsafe.Add(a, uint32(d+ar))) = uint8(aV)
	as = 2
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+as))))
	*(*uint8)(unsafe.Add(a, uint32(d+as))) = uint8(aW)
	at = 3
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+at))))
	*(*uint8)(unsafe.Add(a, uint32(d+at))) = uint8(aX)
	au = 4
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c+au))))
	*(*uint8)(unsafe.Add(a, uint32(d+au))) = uint8(aY)
	av = 5
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+av))))
	*(*uint8)(unsafe.Add(a, uint32(d+av))) = uint8(aZ)
	aw = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aw))))
	*(*uint8)(unsafe.Add(a, uint32(d+aw))) = uint8(a0)
	ax = 7
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	*(*uint8)(unsafe.Add(a, uint32(d+ax))) = uint8(a1)
	z = 8
	ay = aq - z
	if z < ay {
		c = c + z
		aq = ay
		d = d + z
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	an = l
	ao = ah
	ap = e
	goto I
n:
	aB = B
	aC = 0
	goto o
a:
	if uint32(t) <= uint32(s) {
		goto c
	}
	if uint32(g) < uint32(b) {
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bc {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	s = aP
	goto a
i:
	goto K
q:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = n
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bb != 0 {
		aP = f
		goto i
	}
	s = f
	goto a
e:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(a9)+56)) = aN
	aP = aM
	goto i
p:
	if uint32(t) <= uint32(i) {
		goto L
	}
	if uint32(b) <= uint32(g) {
		goto M
	}
	A = i + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if o&63488 != 55296 {
		aE = A
		j = o
		aF = A
		goto r
	}
	if o&56320 != 55296 {
		aM = A
		aN = o
		goto e
	}
	ab = 1
	f = A
	n = o
	goto d
L:
	s = i
	goto a
M:
	s = i
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	p = g + 1
	goto t
u:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(ad)+63)))
	a4 = aJ + 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+63)) = uint8(a4)
	*(*uint8)(unsafe.Add(a, uint32(ad+aJ+76))) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	q = p
	goto v
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aK = int32(*(*int8)(unsafe.Add(a, uint32(ae)+63)))
	a5 = aK + 1
	*(*uint8)(unsafe.Add(a, uint32(ae)+63)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(ae+aK+76))) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = q
	goto x
y:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aL = int32(*(*int8)(unsafe.Add(a, uint32(af)+63)))
	a6 = aL + 1
	*(*uint8)(unsafe.Add(a, uint32(af)+63)) = uint8(a6)
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(af+aL+76))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aO = r
	goto z
}
func Fn27133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var P, j, l, k, d, n, z, o, A, B, C, D, g, E, F, p int32
	var q, G, r, s, h, Q, t, R, u, H, v, I, b, c, S, T int32
	var U, e, V, J, w, W, X, Y, Z, aa, x, ab, f, K, L, N int32
	var ac, y, ad, O, ae, i int32
	P = m.G0
	j = P - 16
	m.G0 = j
	l = 1
	if l4 != 0 {
		goto g
	}
	k = 2
h:
	if l5 == 0 {
		goto i
	}
	G = k + 2
	r = G + l2
	if uint32(r) < uint32(G) {
		goto a
	}
	s = l2 + r
	if uint32(s) < uint32(r) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	h = Fn27977(m, s)
	a = m.M
	if h == 0 {
		goto e
	}
	if l4 == 0 {
		goto j
	}
	t = h
k:
	R = 30812
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(R)
	u = t + 2
	H = h
l:
	if l2 != 0 {
		goto m
	}
	N = u
n:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ac)
	i = H
b:
	m.G0 = j + 16
	return i
g:
	k = l
	goto h
e:
	if l0 == 0 {
		goto o
	}
	O = 0
	Fn27161(m, l0, 8397341, O)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto f
	}
	i = O
	goto b
a:
	y = 0
	if l0 == y {
		i = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	Fn27161(m, l0, 9228041, j)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto f
	}
	i = y
	goto b
i:
	if l2 != 0 {
		goto p
	}
	p = l
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	q = Fn27977(m, p)
	a = m.M
	if q != 0 {
		u = q
		H = q
		goto l
	}
	goto e
p:
	d = l
	n = l1
	z = l2
r:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32((o-127)&255) <= 160 {
		goto s
	}
	if o != 92 {
		goto t
	}
	D = d + k<<1
	if uint32(D) < uint32(d) {
		goto a
	}
	g = D
d:
	E = 1
	F = z - E
	if F != 0 {
		d = g
		n = n + E
		z = F
		goto r
	}
	p = g
	goto q
s:
	A = d + (k + 3)
	if base.B2i32(uint32(A) < uint32(d)) == 0 {
		g = A
		goto d
	}
	goto a
t:
	if o == 39 {
		goto u
	}
	C = d + 1
	if C == 0 {
		goto a
	}
	g = C
	goto d
u:
	B = d + 2
	if base.B2i32(uint32(B) < uint32(d)) == 0 {
		g = B
		goto d
	}
	goto a
j:
	Q = 92
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(Q)
	t = h + 1
	goto k
m:
	v = l1
	I = l2
	b = u
v:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if l5 != 0 {
		goto w
	}
	if uint32((c-127)&255) <= 160 {
		goto x
	}
	if c != 92 {
		goto y
	}
	if l4 == 0 {
		goto z
	}
	x = b
A:
	ab = 23644
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(ab)
	f = x + 2
c:
	K = 1
	L = I - K
	if L != 0 {
		v = v + K
		I = L
		b = f
		goto v
	}
	N = f
	goto n
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c&15)+uint32(_consts[101]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c)>>4))+uint32(_consts[101]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	f = b + 2
	goto c
x:
	if l4 == 0 {
		goto B
	}
	e = b
C:
	V = 92
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	J = 7
	w = 48
	W = c&J | w
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(W)
	X = int32(uint32(c)>>6) | w
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(X)
	Y = int32(uint32(c)>>3)&J | w
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(Y)
	f = e + 4
	goto c
B:
	U = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
	e = b + 1
	goto C
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	f = b + 1
	goto c
y:
	if c != 39 {
		goto D
	}
	Z = 10023
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Z)
	f = b + 2
	goto c
z:
	aa = 23644
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aa)
	x = b + 2
	goto A
f:
	return 0
o:
	i = 0
	goto b
}
func Fn27690(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var I, e, v, w, c, x, o, j, y, p, J, z, K, L, A, N int32
	var B, q, r, k, O, P, Q, R, s, C, l, t, S, b, d, D int32
	var f, T, n, U, V, g, E, W, u, X, Y, Z, aa, ab, h, ac int32
	var ad, i int32
	var F, G, H, ae, af int64
	I = m.G0
	e = I - 80
	m.G0 = e
	v = l3 - 257
	if 2 < uint32(v&65535) {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if l0 == 0 {
		goto d
	}
	if l2 != 0 {
		goto h
	}
d:
	w = 0
	if l5 != 0 {
		goto i
	}
j:
	i = w
b:
	m.G0 = e + 80
	return i
h:
	c = Fn27977(m, 44)
	a = m.M
	if c == 0 {
		goto k
	}
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16
	o = v<<6 + 128
	j = int32(uint32(o&65528) >> 3)
	y = 0
	p = Fn15034(m, y, 9201853, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p != 0 {
		goto l
	}
	A = 0
m:
	Fn15012(m, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if A == 0 {
		goto c
	}
	B = 20
	q = o & 65535
	if q != 256 {
		goto n
	}
	r = 23460520
f:
	k = Fn15058(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if k == 0 {
		goto o
	}
	P = Fn15070(m, k, r, e, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 1 {
		l = k
		goto p
	}
	Fn15059(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	s = B
g:
	C = 0
	if l5 != 0 {
		goto q
	}
r:
	l = C
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		goto c
	}
	t = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	G = base.I64_extend_i32_u(j)
	if 2147483648 <= uint64(G) {
		goto s
	}
	d = Fn27977(m, 8)
	a = m.M
	if d != 0 {
		goto t
	}
u:
	if l5 != 0 {
		goto v
	}
w:
	h = t
e:
	m.G0 = b + 80
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	if h == 0 {
		goto x
	}
	if l4 == 0 {
		i = c
		goto b
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(e+int32(uint32(o&65532)>>2)))))
	*(*uint16)(unsafe.Add(a, uint32(l4))) = uint16(ad)
	i = c
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto j
k:
	x = 0
	if l5 != 0 {
		goto y
	}
z:
	i = x
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto z
a:
	return 0
l:
	z = 0
	K = Fn15512(m, l0, base.I32_wrap_i64(l1), l2, int32(uint32(j)>>1), 1000, p, j<<1|2, e, z, z)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	A = K
	goto m
c:
	Fn27978(m, c)
	a = m.M
	i = 0
	goto b
n:
	if q == 192 {
		r = 23459652
		goto f
	}
	if q != 128 {
		s = B
		goto g
	}
	r = 23458784
	goto f
o:
	s = 14
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l5))) = s
	goto r
s:
	if l5 != 0 {
		goto A
	}
B:
	h = t
	goto e
A:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 18
	goto B
C:
	g = b + 32
	E = 9201853
	W = Fn27955(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8445505
	u = b + 12
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	H = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(u))) = H
	X = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	ae = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	Y = Fn15490(m, n, j+e, base.I32_wrap_i64(G), b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto D
	}
	if l5 != 0 {
		goto E
	}
F:
	Fn15487(m, n)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15498(m, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn27978(m, d)
	a = m.M
	h = t
	goto e
t:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	f = Fn15496(m, D, 9128487, 8472249)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto G
	}
H:
	Fn27978(m, d)
	a = m.M
	goto u
G:
	n = Fn15486(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	if n != 0 {
		goto C
	}
	Fn15498(m, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto H
v:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 14
	goto w
D:
	h = d
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = 20
	goto F
x:
	Fn27687(m, l)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn27816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, E, b, ag, e, d, h, F, i, G, j, H, k, I, J int32
	var K, l, L, ah, n, o, N, w, ai, O, P, x, Q, R, y, S int32
	var T, U, aj, p, V, W, q, X, ak, r, s, Y, z, Z, al, aa int32
	var am, A, B, ab, C, ac, t, ad, u, v, ae, D, f, af int32
	_, _, _, _, _ = ag, ah, ai, ak, am
	if l1 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = 8
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto d
	}
	e = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(E)%32)) ^ base.I32_rotr(g, E)
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(int32(uint32(d)>>2)) <= uint32(e) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = 8
	if b == -1794895138 {
		goto f
	}
	i = int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(F)%32)) ^ base.I32_rotr(h, F)
g:
	G = d - e<<2
	if uint32(G) <= uint32(i) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H = 8
	if b == -1794895138 {
		goto h
	}
	k = int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(H)%32)) ^ base.I32_rotr(j, H)
i:
	if uint32(G) <= uint32(k) {
		goto a
	}
	if (i|k)&3 != 0 {
		goto a
	}
	I = c + i&-4
	J = e & -2
	K = I + J<<2
	l = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = 8
	ah = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto j
	}
	n = int32(uint32((l^base.I32_rotr(l, int32(16)))&-16711936)>>(uint(L)%32)) ^ base.I32_rotr(l, L)
k:
	if uint32(d) <= uint32(n) {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(K)))
	N = 8
	if b == -1794895138 {
		goto l
	}
	w = int32(uint32((o^base.I32_rotr(o, int32(16)))&-16711936)>>(uint(N)%32)) ^ base.I32_rotr(o, N)
m:
	if uint32(d-n) <= uint32(w) {
		goto a
	}
	ai = base.B2i32(b == -1794895138)
	O = int32(uint32(e) >> 1)
	P = w
	x = e
	Q = n
	R = O
	y = O
	S = 0
	T = J
n:
	U = c + Q
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(P+U))))
	if aj != 0 {
		f = 0
		goto b
	}
	p = Fn27948(m, l0, U)
	a = m.M
	if p == 0 {
		goto o
	}
	if x == 1 {
		f = 0
		goto b
	}
	am = base.B2i32(p < 0)
	if p < 0 {
		goto p
	}
	A = R
q:
	if p < 0 {
		goto r
	}
	B = x - y
s:
	ab = int32(uint32(B) >> 1)
	C = A + ab
	ac = I + C<<3
	t = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ad = 8
	if b == -1794895138 {
		goto t
	}
	u = int32(uint32((t^base.I32_rotr(t, int32(16)))&-16711936)>>(uint(ad)%32)) ^ base.I32_rotr(t, ad)
u:
	if uint32(d) <= uint32(u) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = 8
	if b == -1794895138 {
		goto v
	}
	D = int32(uint32((v^base.I32_rotr(v, int32(16)))&-16711936)>>(uint(ae)%32)) ^ base.I32_rotr(v, ae)
w:
	if uint32(D) < uint32(d-u) {
		P = D
		x = B
		Q = u
		R = C
		y = ab
		S = A
		T = C << 1
		goto n
	}
a:
	f = 0
b:
	if f != 0 {
		goto x
	}
	af = l0
y:
	return af
c:
	return l0
d:
	e = g
	goto e
f:
	i = h
	goto g
h:
	k = j
	goto i
j:
	n = l
	goto k
l:
	w = o
	goto m
o:
	V = 2
	W = c + int32(uint32(k)>>2)<<(uint(V)%32) + T<<(uint(V)%32)
	q = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = 8
	ak = base.B2i32(b == -1794895138)
	if b == -1794895138 {
		goto z
	}
	r = int32(uint32((q^base.I32_rotr(q, int32(16)))&-16711936)>>(uint(X)%32)) ^ base.I32_rotr(q, X)
A:
	if uint32(d) <= uint32(r) {
		f = 0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = 8
	if b == -1794895138 {
		goto B
	}
	z = int32(uint32((s^base.I32_rotr(s, int32(16)))&-16711936)>>(uint(Y)%32)) ^ base.I32_rotr(s, Y)
C:
	if uint32(d-r) <= uint32(z) {
		goto a
	}
	Z = r + c
	al = int32(*(*uint8)(unsafe.Add(a, uint32(z+Z))))
	if al != 0 {
		goto D
	}
	aa = Z
E:
	f = aa
	goto b
z:
	r = q
	goto A
B:
	z = s
	goto C
D:
	aa = 0
	goto E
p:
	A = S
	goto q
r:
	B = y
	goto s
t:
	u = t
	goto u
v:
	D = v
	goto w
x:
	af = f
	goto y
}
