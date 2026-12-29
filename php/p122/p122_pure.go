//go:build !arm64 && !amd64

package p122

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p121"
	"unsafe"
)

func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, U, V, W, c, X, e, r, Y, Z, d, s, t, aa, ab, u int32
	var ac, ad, ae, i, af, ag, v, j, w, ah, f, x, ai, y, z, A int32
	var aj, ak, al, k, am, B, C, an, ao, ap, l, aq, D, E, n, F int32
	var G, g, ar, H, I, as, h, J, at, K, L, N, au, av, aw, o int32
	var ax, O, P, ay, az, aA, p, aB, Q, R, S, T, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, q int32
	var aK int64
	b = l0 - 40
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if W == 0 {
		goto l
	}
b:
	c = 25639280
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[1])) = X
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Z
	s = r
m:
	t = d + 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa == 0 {
		goto d
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	if ab == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == ac {
		goto n
	}
	i = u
o:
	aK = *(*int64)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(i))) = aK
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ag + 16
d:
	v = s - 1
	if v != 0 {
		d = d + (Y<<1&8 ^ 24)
		s = v
		goto m
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = ah
	x = w * 24
p:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if ai == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != 0 {
		goto q
	}
r:
	B = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if B == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	if C == an {
		goto s
	}
	l = C
t:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aq + 16
f:
	D = 24
	E = x - D
	if E != 0 {
		f = f + D
		x = E
		goto p
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if F == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+16))
	g = G
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ar == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if I == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(H)+16))
	h = as
	J = I * 24
v:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if at == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if L != 0 {
		goto w
	}
x:
	O = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if O == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	if P == ay {
		goto y
	}
	p = P
z:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = aB + 16
i:
	Q = 24
	R = J - Q
	if R != 0 {
		h = h + Q
		J = R
		goto v
	}
h:
	S = g + 24
	if S != G+F*24 {
		g = S
		goto u
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aC - T) >> 4
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aD != 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if aF != 0 {
		goto j
	}
	q = 0
k:
	return q
l:
	aI = Fn11546(m, l0, l1, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	q = aI
	goto k
n:
	Fn11225(m, c)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[1]))
		i = ae
		goto o
	}
a:
	return 0
q:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	if A == aj {
		goto A
	}
	k = A
B:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = am + 16
	goto r
A:
	Fn11225(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	k = al
	goto B
s:
	Fn11225(m, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	l = ap
	goto t
w:
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	if N == au {
		goto C
	}
	o = N
D:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = ax + 16
	goto x
C:
	Fn11225(m, c)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	o = aw
	goto D
y:
	Fn11225(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	p = aA
	goto z
j:
	aG = Fn11544(m, l0)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	q = aG
	goto k
}
func Fn1787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var n, g, t, h, o, u, p, v, q, w, r, i, x, y, z, j int32
	var k, A, B, C, b, U, V, D, c, W, s, E, F, G, H, I int32
	var d, l, J, K, X, L, Y, Z, N, O, P, Q, R, f, S, e int32
	var T int32
	n = 128
	if l3 != 0 {
		f = n
		goto b
	}
	switch l2 - 5 {
	case 0, 8:
		goto f
	default:
		f = n
	case 12:
		goto g
	case 13, 14:
		goto h
	case 15, 43:
		goto i
	}
b:
	if l2 == 52 {
		goto j
	}
	if uint32(l6) <= uint32(l5) {
		goto k
	}
	S = l6 - l5
	if uint32(S) < uint32(f) {
		goto l
	}
	e = f
m:
	if e != 0 {
		goto n
	}
o:
	if 127 < uint32(e) {
		goto d
	}
	T = 128 - e
	if T == 0 {
		goto d
	}
	base.MemoryFill(m, l1+e, int32(0), T)
d:
	return
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	if 127 <= uint32(Q-1) {
		goto p
	}
	R = Q
q:
	f = R
	goto b
h:
	if uint32(l6) <= uint32(l5) {
		f = n
		goto b
	}
	H = l5 + base.B2i32(l2 == 18)
	if uint32(H) < uint32(l6) {
		goto r
	}
	O = l1
s:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+127)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(P)
	return
g:
	if uint32(l5) <= uint32(l6) {
		goto t
	}
	t = 0
u:
	if t == 0 {
		goto v
	}
	h = l4 + l5
	o = *(*int32)(unsafe.Add(a, uint32(l7)+24))
	u = *(*int32)(unsafe.Add(a, uint32(l7)+28))
	if u&2048 != 0 {
		goto w
	}
	p = o
x:
	v = l6 - l5
	if uint32(p-1) < uint32(v) {
		goto y
	}
	q = v
z:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+218)))
	if uint32(q) < uint32(w) {
		goto A
	}
	r = w
B:
	i = h + r
	x = u << 20 >> 31 & o
	if x == 0 {
		goto c
	}
	if r == 0 {
		goto c
	}
	y = 1
	z = i - y
	j = h
	k = x - y
C:
	A = i - j
	B = Fn28008(m, j, 10, A)
	a = m.M
	if B == 0 {
		goto D
	}
	b = B
E:
	if uint32(z) <= uint32(b) {
		c = b
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if U != 13 {
		c = b
		goto e
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if V == 10 {
		goto F
	}
	D = b
G:
	c = D
e:
	if uint32(c) < uint32(z) {
		goto H
	}
	s = c
I:
	if k != 0 {
		goto J
	}
K:
	if k == 0 {
		G = s
		goto L
	}
c:
	G = i
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = G - h
	return
i:
	if uint32(l5) < uint32(l6) {
		goto M
	}
	g = l6
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l6 - g
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l4 + g
	return
M:
	g = l5
	goto N
t:
	t = l4
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	return
w:
	p = o * 80
	goto x
y:
	q = p
	goto z
A:
	r = q
	goto B
D:
	C = Fn28008(m, j, 13, A)
	a = m.M
	if C == 0 {
		goto c
	}
	b = C
	goto E
F:
	D = b + 1
	goto G
H:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = c + base.B2i32(W == 10)
	goto I
J:
	E = 1
	F = s + E
	if uint32(F) < uint32(i) {
		j = F
		k = k - E
		goto C
	}
	goto K
r:
	I = l4 + l6
	d = l4 + H + 2
	l = 0
O:
	J = l1 + l
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		goto a
	}
	if base.B2i32(l2 != 18) == 0 {
		goto P
	}
	L = d - 1
	if uint32(I) <= uint32(L) {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if Y == 0 {
		goto a
	}
Q:
	Z = 32
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(Z)
a:
	N = l + 1
	if uint32(d) < uint32(I) {
		goto R
	}
S:
	O = l1 + N
	goto s
P:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d-3))))
	if X != 0 {
		goto Q
	}
	goto a
R:
	if uint32(l) < 126 {
		d = d + 2
		l = N
		goto O
	}
	goto S
p:
	R = 128
	goto q
j:
	base.MemoryFill(m, l1+8, int32(0), int32(120))
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(l5)
	return
k:
	base.MemoryFill(m, l1, int32(0), int32(128))
	return
l:
	e = S
	goto m
n:
	base.MemoryCopy(m, l1, l4+l5, e)
	goto o
}
func Fn1872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var L, b, N, y, O, e, P, f, c, Q, R, g, S, z, T, j int32
	var k, A, B, C, h, D, i, E, U, l, V, W, X, n, Y, Z int32
	var aa, ab, F, ac, o, ad, ae, af, ag, G, ah, p, ai, aj, ak, al int32
	var H, am, q, an, ao, ap, aq, I, ar, r, as, s, at, t, au, u int32
	var av, aw, v, ax, J, d, w, ay, az, aA, aB, aC, K, x int32
	L = m.G0
	b = L - 80
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if N != 5 {
		goto l
	}
	f = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 8 {
		goto m
	}
	l = c
n:
	if l == 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, W+16, 0, f)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
l:
	y = 5
	Fn9529(m, y, y)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		goto b
	}
a:
	return
d:
	n = l0 - -64
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Y == 4 {
		goto p
	}
	aa = Fn9553(m, n, b+76, 2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto f
	}
	F = 0
	Fn9530(m, 9, 2, F, F, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
m:
	if c == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if g == c {
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if S&1 != 0 {
		goto q
	}
	C = g
r:
	h = *(*int32)(unsafe.Add(a, uint32(C)+8))
	D = base.B2i32(h == c)
	if h == c {
		i = D
		goto e
	}
	if h != 0 {
		C = h
		goto r
	}
	i = D
e:
	E = i
s:
	if E != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	l = U
	goto n
q:
	z = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if z == 0 {
		goto t
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+288))
	j = T
	k = z - 1
u:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	B = base.B2i32(A == c)
	if A == c {
		i = B
		goto e
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto u
	}
	i = B
	goto e
t:
	E = 0
	goto s
o:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
f:
	o = l0 + 80
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ad == 4 {
		goto v
	}
	af = Fn9553(m, o, b+72, 3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto g
	}
	G = 0
	Fn9530(m, 9, 3, G, G, o)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
p:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto f
g:
	p = l0 + 96
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ai == 4 {
		goto w
	}
	ak = Fn9553(m, p, b+68, 4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto h
	}
	H = 0
	Fn9530(m, 9, 4, H, H, p)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	goto g
h:
	q = l0 + 112
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if an == 4 {
		goto x
	}
	ap = Fn9553(m, q, b - -64, 5)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto i
	}
	I = 0
	Fn9530(m, 9, 5, I, I, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 256 <= uint32(r) {
		goto y
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 256 <= uint32(s) {
		goto z
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 256 <= uint32(t) {
		goto A
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 128 <= uint32(u) {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(aw-8)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if ax == 0 {
		goto C
	}
	x = s<<8 + r<<16 + t + u<<24
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	goto b
x:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9538(m, 2, 9238263, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9538(m, 3, 9238263, b+16)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9538(m, 4, 9238263, b+32)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 127
	Fn9538(m, 5, 9238263, b+48)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
C:
	J = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if 0 < J {
		goto D
	}
k:
	x = -1
	goto j
D:
	d = v + 6200
	w = 0
E:
	ay = *(*int32)(unsafe.Add(a, uint32(d-3112)))
	if ay != 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(d-6184)))
	if az != r {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d-5160)))
	if aA != s {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d-4136)))
	if aB != t {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if aC == u {
		x = w
		goto j
	}
c:
	K = w + 1
	if J != K {
		d = d + 4
		w = K
		goto E
	}
	goto k
	goto k
}
func Fn1905(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, F, b, l, n, G, H, I, J, K, L, f, N, o, O, P int32
	var p, Q, R, e, S, T, U, V, q, r, s, W, X, Y, Z, aa int32
	var ab, h, i, ac, ad, j, ae, t, af, ag, c, ah, u, v, w, ai int32
	var aj, x, ak, al, y, am, z, an, ao, A, ap, aq, ar, as, B, at int32
	var k, C, au, av, g, aw, ax, D, ay, E, az int32
	_, _, _, _, _, _, _ = Y, aa, ag, ak, an, aq, av
	d = 0
	F = m.G0
	b = F - 4192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = 128
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l2 == 8 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(b+52))) = b + 4176
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b + 4180
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 4172
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 4184
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 4188
	I = Fn9565(m, n, 8713326, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto b
	}
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	f = *(*int32)(unsafe.Add(a, uint32(L-8)))
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if N != 0 {
		goto g
	}
	h = b + 60
	if h != 0 {
		goto h
	}
i:
	i = Fn9050(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if i == 0 {
		c = d
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ad == 0 {
		c = d
		goto c
	}
	j = Fn9052(m, i, 9219063, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if j == -1 {
		c = d
		goto c
	}
	t = Fn27944(m, j, 8994880)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto c
	}
	ag = Fn12030(m, j)
	a = m.M
	c = 0
c:
	if c == 0 {
		goto j
	}
	if l2 == 8 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if u == -1 {
		goto l
	}
	w = u
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	Fn1995(m, f, c, w, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
n:
	x = 0
	ak = Fn27975(m, c, x, x)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	y = Fn27972(m, b - -64, 1, 4096, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if y != 0 {
		goto o
	}
p:
	aq = Fn27952(m, c)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = 16
	at = m.G0
	k = at - B
	m.G0 = k
	C = Fn27799(m, as+B, k+12, 25711556, 25711560, 1)
	a = m.M
	if C == -1 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	av = Fn27795(m, C, au)
	a = m.M
r:
	m.G0 = k + 16
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aw&64 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	D = ax - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto d
	}
	Fn9443(m, g)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 4192
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 4172
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 4184
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 4188
	G = Fn9565(m, n, 9289048, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != -1 {
		goto f
	}
	goto b
a:
	return
j:
	E = 0
	Fn8929(m, E, 2, 8832249, E)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if o != 0 {
		goto s
	}
t:
	p = 0
	Fn8929(m, p, 2, 8824371, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	e = Fn27962(m, R, 8990974)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if e == 0 {
		goto v
	}
	if l2 == 8 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if q == -1 {
		goto x
	}
	s = q
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	Fn1995(m, f, e, s, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
z:
	Y = Fn27955(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn27952(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
s:
	O = Fn8912(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto u
	}
	goto t
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	Fn8929(m, 0, 2, 8753095, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	Fn1990(m, f, e)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto z
x:
	r = 128
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = r
	s = r
	goto y
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto i
k:
	Fn1990(m, f, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto n
l:
	v = 128
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = v
	w = v
	goto m
o:
	z = y
A:
	an = Fn8990(m, b - -64, z)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	A = Fn27972(m, b - -64, 1, 4096, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if A != 0 {
		z = A
		goto A
	}
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[11])) = 44
	goto r
}
func Fn1917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, t, I, d, J, e, c, K, L, f, N, u, O, j, k int32
	var v, w, x, g, y, h, z, P, l, Q, R, S, n, T, U, V int32
	var W, A, X, o, Y, Z, aa, ab, B, ac, p, ad, ae, af, ag, C int32
	var ah, q, ai, aj, ak, al, D, am, r, an, ao, ap, aq, E, ar, F int32
	var as, at, au, av, aw, ax, ay, s, az, G, aA, i, aB, aC, aD int32
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-7) <= 4294967293 {
		goto k
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 8 {
		goto l
	}
	l = c
m:
	if l == 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, R+16, 0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
k:
	Fn9529(m, 5, 6)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		goto b
	}
a:
	return
c:
	n = l0 - -64
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if T == 4 {
		goto o
	}
	V = Fn9553(m, n, b+76, 2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto f
	}
	A = 0
	Fn9530(m, 9, 2, A, A, n)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
l:
	if c == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if f == c {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if N&1 != 0 {
		goto p
	}
	x = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(g == c)
	if g == c {
		h = y
		goto d
	}
	if g != 0 {
		x = g
		goto q
	}
	h = y
d:
	z = h
r:
	if z != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	l = P
	goto m
p:
	u = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if u == 0 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = O
	k = u - 1
t:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(v == c)
	if v == c {
		h = w
		goto d
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto t
	}
	h = w
	goto d
s:
	z = 0
	goto r
n:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
f:
	o = l0 + 80
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if Y == 4 {
		goto u
	}
	aa = Fn9553(m, o, b+72, 3)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa != 0 {
		goto g
	}
	B = 0
	Fn9530(m, 9, 3, B, B, o)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
o:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	goto f
g:
	p = l0 + 96
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if ad == 4 {
		goto v
	}
	af = Fn9553(m, p, b+68, 4)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto h
	}
	C = 0
	Fn9530(m, 9, 4, C, C, p)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto b
u:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto g
h:
	q = l0 + 112
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if ai == 4 {
		goto w
	}
	ak = Fn9553(m, q, b - -64, 5)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak != 0 {
		goto i
	}
	D = 0
	Fn9530(m, 9, 5, D, D, q)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto h
i:
	if t == 5 {
		goto e
	}
	r = l0 + 128
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+136)))
	if an == 4 {
		goto x
	}
	ap = Fn9553(m, r, b+60, 6)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != 0 {
		goto e
	}
	E = 0
	Fn9530(m, 9, 6, E, E, r)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	goto b
w:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	goto i
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if 256 <= uint32(F) {
		goto y
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if 256 <= uint32(at) {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 256 <= uint32(av) {
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 128 <= uint32(ax) {
		goto B
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s < 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(az-8)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if aA <= s {
		goto j
	}
	i = G + s<<2
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = F
	aB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+1040)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(i)+2064)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = aD
	goto b
x:
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 255
	Fn9538(m, 3, 9238263, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 255
	Fn9538(m, 4, 9238263, b+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 255
	Fn9538(m, 5, 9238263, b+32)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 127
	Fn9538(m, 6, 9238263, b+48)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2004(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, X, b, Y, Z, H, j, k, l, f, x, g, y, c int32
	var e, aa, ab, ac, ad, ae, af int64
	var I, J, ag, K, ah, L, ai, aj, ak, al, am, N, an, O, ao, ap float64
	var aq, ar, as, P, at, Q, au, av, aw, ax, ay, R, az, S, aA, aB float64
	var aC, aD, n, o, p, q, z, A, T, h, r, s, t, u, B, C float64
	var U, i, D, E, V, v, F, G, W, w float64
	d = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = base.F64_convert_i32_s(Y)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = I
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = base.F64_convert_i32_s(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = J
	H = b + 16
	ag = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	K = *(*float64)(unsafe.Add(a, uint32(b)))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(ag, base.F64_add(base.F64_mul(K, ah), base.F64_mul(L, ai)))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	ak = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(H)+8)) = base.F64_add(aj, base.F64_add(base.F64_mul(K, ak), base.F64_mul(L, al)))
	j = b + 32
	aa = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	am = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	O = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(am, base.F64_add(base.F64_mul(N, an), base.F64_mul(O, ao)))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	aq = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = base.F64_add(ap, base.F64_add(base.F64_mul(N, aq), base.F64_mul(O, ar)))
	k = b + 48
	ac = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	as = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+8))
	au = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(as, base.F64_add(base.F64_mul(P, at), base.F64_mul(Q, au)))
	av = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	aw = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_add(av, base.F64_add(base.F64_mul(P, aw), base.F64_mul(Q, ax)))
	l = b - -64
	ae = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ay = *(*float64)(unsafe.Add(a, uint32(l1)+32))
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	az = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*float64)(unsafe.Add(a, uint32(b)+8))
	aA = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(ay, base.F64_add(base.F64_mul(R, az), base.F64_mul(S, aA)))
	aB = *(*float64)(unsafe.Add(a, uint32(l1)+40))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*float64)(unsafe.Add(a, uint32(l1)+24))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = base.F64_add(aB, base.F64_add(base.F64_mul(R, aC), base.F64_mul(S, aD)))
	n = *(*float64)(unsafe.Add(a, uint32(b)+64))
	o = *(*float64)(unsafe.Add(a, uint32(b)+48))
	p = *(*float64)(unsafe.Add(a, uint32(b)+32))
	q = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if base.F64_lt(p, q) != 0 {
		z = p
	} else {
		z = q
	}
	if base.F64_lt(o, z) != 0 {
		A = o
	} else {
		A = z
	}
	if base.F64_lt(n, A) != 0 {
		T = n
	} else {
		T = A
	}
	h = base.F64_floor(T)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		c = d
	} else {
		r = *(*float64)(unsafe.Add(a, uint32(b)+72))
		s = *(*float64)(unsafe.Add(a, uint32(b)+56))
		t = *(*float64)(unsafe.Add(a, uint32(b)+40))
		u = *(*float64)(unsafe.Add(a, uint32(b)+24))
		if base.F64_lt(t, u) != 0 {
			B = t
		} else {
			B = u
		}
		if base.F64_gt(B, s) != 0 {
			C = s
		} else {
			C = B
		}
		if base.F64_gt(C, r) != 0 {
			U = r
		} else {
			U = C
		}
		i = base.F64_floor(U)
		if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
			c = d
		} else {
			if base.F64_gt(p, q) != 0 {
				D = p
			} else {
				D = q
			}
			if base.F64_gt(o, D) != 0 {
				E = o
			} else {
				E = D
			}
			if base.F64_lt(E, n) != 0 {
				V = n
			} else {
				V = E
			}
			v = base.F64_sub(base.F64_ceil(V), h)
			if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
				c = d
			} else {
				if base.F64_gt(t, u) != 0 {
					F = t
				} else {
					F = u
				}
				if base.F64_lt(F, s) != 0 {
					G = s
				} else {
					G = F
				}
				if base.F64_lt(G, r) != 0 {
					W = r
				} else {
					W = G
				}
				w = base.F64_sub(base.F64_ceil(W), i)
				if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
					c = d
				} else {
					if base.F64_lt(h, float64(-2.147483648e+09)) != 0 {
						c = d
					} else {
						if base.F64_gt(h, float64(2.147483647e+09)) != 0 {
							c = d
						} else {
							if base.F64_lt(i, float64(-2.147483648e+09)) != 0 {
								c = d
							} else {
								if base.F64_gt(i, float64(2.147483647e+09)) != 0 {
									c = d
								} else {
									if base.F64_lt(v, float64(0)) != 0 {
										c = d
									} else {
										if base.F64_gt(v, float64(2.147483647e+09)) != 0 {
											c = d
										} else {
											if base.F64_lt(w, float64(0)) != 0 {
												c = d
											} else {
												if base.F64_gt(w, float64(2.147483647e+09)) != 0 {
													c = d
												} else {
													f = base.I32_trunc_sat_f64_s(h)
													x = base.I32_trunc_sat_f64_s(v)
													if base.B2i32(f < 0)&base.B2i32(f+2147483647 < x) != 0 {
														c = d
													} else {
														if base.B2i32(f^2147483647 < x)&base.B2i32(0 < f) != 0 {
															c = d
														} else {
															g = base.I32_trunc_sat_f64_s(i)
															y = base.I32_trunc_sat_f64_s(w)
															if base.B2i32(g < 0)&base.B2i32(g+2147483647 < y) != 0 {
																c = d
															} else {
																if base.B2i32(g^2147483647 < y)&base.B2i32(0 < g) != 0 {
																	c = d
																} else {
																	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = y
																	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
																	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g
																	*(*int32)(unsafe.Add(a, uint32(l2))) = f
																	c = 1
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	m.G0 = b + 80
	return c
}
func Fn2356(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, R, b, S, T, U, V, j, W, k, X, l, Y, n, y, Z int32
	var aa, ab, ac, z, A, ad, o, p, ae, af, B, ag, c, ah, ai, C int32
	var aj, ak, al, am, an, q, D, h, d, r, s, ao, ap, E, t, u int32
	var v, i, F, G, H, I, e, J, aq, f, ar, as, at, K, au, av int32
	var aw, ax, ay, az, aA, L, aB, aC, w, N, O, P, g, aD, aE, Q int32
	var aF, aG int32
	_ = aw
	x = 0
	R = m.G0
	b = R - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 68
	T = Fn9565(m, S, 9288688, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if uint32(Z) < 64 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	Fn8929(m, 0, 2, 8518263, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 80
	return
a:
	return
f:
	ab = Fn11261(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = ab
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	if ad != 0 {
		goto b
	}
	o = A
	p = z + 16
j:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	B = Fn2355(m, b+56, p, o, ae, b+52, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B != 0 {
		goto k
	}
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		goto c
	}
	D = c + 16
	h = D + q
	d = D
	r = c
	s = q - 1
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ao == 58 {
		goto m
	}
	w = 1
	N = d + w
	if uint32(N) < uint32(h) {
		d = N
		r = r + w
		s = s - w
		goto l
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P = o + p - O
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if g == 0 {
		goto d
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aD&64 != 0 {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = aE - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto d
	}
	Fn9443(m, g)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
d:
	if P == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[13]))
	if aG == 0 {
		o = P
		p = O
		goto j
	}
	goto b
i:
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	if j != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, _consts[15]))
	if k != 0 {
		goto p
	}
q:
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	if l != 0 {
		goto r
	}
s:
	n = 9165880
g:
	y = n
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	goto f
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if W != 0 {
		y = j
		goto t
	}
	goto o
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if X != 0 {
		n = k
		goto g
	}
	goto q
r:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if Y != 0 {
		n = l
		goto g
	}
	goto s
k:
	if c == 0 {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ah&64 != 0 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	C = ai - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2345(m, B, ak, 9139163)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11322(m, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ap)
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	t = r - E
	u = E + 16
	v = d + 1
	if uint32(h) <= uint32(v) {
		e = v
		goto h
	}
	i = v
	F = s
u:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(G != 32)&base.B2i32(G != 9) != 0 {
		e = i
		goto h
	}
	H = 1
	I = F - H
	if I != 0 {
		i = i + H
		F = I
		goto u
	}
	e = h
h:
	J = h - e
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = Fn11258(m, aq, u, t)
	a = m.M
	if f != 0 {
		goto v
	}
	Fn9583(m, l1, u, t, e, J)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto c
v:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if ar != 7 {
		goto w
	}
	L = f
x:
	Fn9598(m, L, e, J)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto c
w:
	as = Fn11261(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = au + 1
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = Fn11308(m, av, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = Fn11300(m, ay, u, t, b+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	L = az
	goto x
}
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, k, u, l, O, v, P, Q, R, g, d, h, e, n, o int32
	var S, T, w, x, y, z, p, q, U, V, A, B, C, D, E, F int32
	var b, c, r, i, G, W, H, I, s, J, K, f, L, N int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	e = h & 255
	if 0 <= h {
		L = e
		goto f
	}
	if uint32(h) <= 4294967263 {
		goto g
	}
	if uint32(h) <= 4294967279 {
		goto h
	}
	if 4294967284 < uint32(h) {
		goto d
	}
	p = e & 7
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	if l2 == d {
		goto i
	}
	switch e - 240 {
	case 0:
		goto j
	default:
		b = d
		c = 3
	case 4:
		goto k
	}
a:
	if uint32(b) < uint32(l2) {
		goto l
	}
	J = b
	K = c
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	f = K
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	L = 3145727
f:
	return L
d:
	return 2097151
b:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = N
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(N)
	goto d
e:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = t
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if u == t {
		b = k
		c = j
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if uint32(l) < uint32(u) {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if uint32(O) < uint32(l) {
		goto b
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + v
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l&63 | Q<<6
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = R
	c = j - v
	goto a
g:
	if uint32(h) < 4294967234 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e & 31
	b = d
	c = 1
	goto a
h:
	n = e & 15
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	if l2 == d {
		goto n
	}
	switch e - 224 {
	case 0:
		goto o
	default:
		b = d
		c = 2
		goto a
	case 13:
		goto p
	}
n:
	o = 2
	switch e - 224 {
	case 0:
		goto q
	default:
		f = o
		goto c
	case 13:
	}
	T = 40832
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(T)
	f = o
	goto c
q:
	S = 49056
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(S)
	f = o
	goto c
p:
	y = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -97 < y {
		goto b
	}
	z = g + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y&31 | n<<6
	b = z
	c = 1
	goto a
o:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((w - -64)&255) < 224 {
		goto b
	}
	x = g + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w&63 | n<<6
	b = x
	c = 1
	goto a
i:
	q = 3
	switch e - 240 {
	case 0:
		goto r
	default:
		f = q
		goto c
	case 4:
	}
	V = 36736
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(V)
	f = q
	goto c
r:
	U = 49040
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(U)
	f = q
	goto c
k:
	D = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -113 < D {
		goto b
	}
	E = 2
	F = g + E
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D&15 | p<<6
	b = F
	c = E
	goto a
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32((A - -64)&255) < 208 {
		goto b
	}
	B = 2
	C = g + B
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A&63 | p<<6
	b = C
	c = B
	goto a
l:
	r = c - 1
	i = b
s:
	G = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if -64 <= G {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = G&63 | W<<6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H
	if r == 0 {
		goto u
	}
	I = 1
	s = i + I
	if s != l2 {
		r = r - I
		i = s
		goto s
	}
	J = s
	K = b + c - l2
	goto m
t:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return H
}
func Fn3205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, t, u, h, i, b, d, e, j, v, w, x, k, l, n int32
	var y, z, A, B, C, o, D, E, p, F, G, H, I, q, r, J int32
	var K, c, L, N, O, s int32
	f = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if g == f {
		goto g
	}
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(u)
	h = f
	i = 1
h:
	b = g
	d = i
	e = h
c:
	if d == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch w {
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
	}
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(s) {
		goto d
	}
	d = 0
	e = s
	goto c
g:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = t
	i = 0
	goto h
d:
	return 3145727
i:
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + j
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	b = v
	d = j
	goto c
p:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	switch q - 36 {
	case 0:
		goto q
	default:
	case 4:
		goto r
	}
e:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(l0)+41)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(r)
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = K - 1
	return 2097151
o:
	switch b - 36 {
	case 0, 4:
		goto s
	default:
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G - 1
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = I
	return 2097151
n:
	if b == 27 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	if 93 < uint32((b-33)&255) {
		goto u
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	p = b + E*94 - 3135
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	F = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[17])))
	return F
m:
	if b == 27 {
		goto v
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(D)
	if 93 < uint32((b-33)&255) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	goto a
l:
	if b == 27 {
		goto x
	}
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(C)
	if 63 <= uint32((b-33)&255) {
		goto y
	}
	o = b + 65344
z:
	return o
k:
	if b != 27 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
j:
	if b == 27 {
		goto B
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(x)
	k = 2097151
	if 254 <= uint32((b-16)&255) {
		goto C
	}
	l = b
D:
	if base.I32_extend8_s(b) < 0 {
		goto E
	}
	n = l
F:
	return n
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
C:
	l = k
	goto D
E:
	n = k
	goto F
f:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(B)
	return 2097151
G:
	if base.I32_extend8_s(b) < 0 {
		goto f
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(A)
	return b
H:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(z)
	return 165
A:
	if uint32(b-14) < 2 {
		goto f
	}
	if b == 92 {
		goto H
	}
	if b != 126 {
		goto G
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(y)
	return 8254
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
y:
	o = 2097151
	goto z
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	goto a
w:
	return 2097151
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 5
	return 2097151
u:
	return 2097151
s:
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 6
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+40)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if N != 0 {
		goto I
	}
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(O)
	goto a
J:
	c = 1
	goto b
q:
	if b&253 == 64 {
		c = 3
		goto b
	}
	goto e
r:
	switch b - 66 {
	case 0:
		c = 0
		goto b
	default:
		goto e
	case 7:
	case 8:
		goto J
	}
	c = 2
	goto b
I:
	return 2097151
	goto d
}
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, u, v, j, k, w, f, O, x, P, y, l, z, A, n int32
	var o, B, g, Q, C, R, D, p, E, S, T, U, V, W, d, F int32
	var G, X, Y, Z, aa, q, ab, ac, ad, H, ae, af, r, ag, ah, c int32
	var ai, I, s, t, J, h, aj, i, ak, al, am, an, K, b, ao int32
	var e int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch u - 45 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	case 15:
		goto g
	default:
	}
	if u == 0 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	K = l1
i:
	b = K
a:
	ao = m.G0
	m.G0 = ao + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if T == 1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(I) < uint32(s+3) {
		goto l
	}
	i = s
m:
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(ak)
	al = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + 3
	am = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, am, l1, 45)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	b = l1 + 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(A) < uint32(n+1) {
		goto p
	}
	D = 60
	p = n
q:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(D)
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + E
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2561
	S = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l1
	b = l1 + E
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(v) < uint32(j+1) {
		goto r
	}
	y = 45
	l = j
s:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2560
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + z
	b = l1 + z
	goto a
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = v - k + 4097
	f = Fn3535(m, k, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + w
	x = f + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = P
	l = x
	goto s
b:
	return 0
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = A - o + 4097
	g = Fn3535(m, o, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + B
	C = g + (n - o)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	D = R
	p = C
	goto q
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, U, V, 15)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	X = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	if G == F {
		c = d
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if Y&16 == 0 {
		goto t
	}
	q = d
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if ab&1 != 0 {
		goto v
	}
	H = q
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, l0, H, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	if r != 0 {
		c = r
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ah != 0 {
		K = l2
		goto i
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
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ai
	b = l2
	goto a
t:
	Fn3370(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = aa
	goto u
v:
	Fn3371(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = ad
	goto w
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = I - t + 4099
	h = Fn3535(m, t, J)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + J
	i = h + (s - t)
	goto m
}
func Fn3425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, u, v, j, k, w, f, O, x, P, y, l, z, A, n int32
	var o, B, g, Q, C, R, D, p, E, S, T, U, V, d, F, G int32
	var W, X, Y, Z, q, aa, ab, ac, H, ad, ae, r, af, ag, c, ah int32
	var I, s, t, J, h, ai, i, aj, ak, al, am, K, b, an int32
	var e int64
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch u - 45 {
	case 0:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto f
	case 15:
		goto g
	default:
	}
	if u == 0 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	K = l1
i:
	b = K
a:
	an = m.G0
	m.G0 = an + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
h:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if S == 1 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(I) < uint32(s+3) {
		goto l
	}
	i = s
m:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(aj)
	ak = int32(*(*uint16)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ak)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + 3
	al = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, al, l1, 45)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2567
	b = l1 + 1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	b = l2
	goto a
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(A) < uint32(n+1) {
		goto p
	}
	D = 60
	p = n
q:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2569
	E = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p + E
	b = l1 + E
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(v) < uint32(j+1) {
		goto r
	}
	y = 45
	l = j
s:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2570
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l + z
	b = l1 + z
	goto a
r:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	w = v - k + 4097
	f = Fn3535(m, k, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = f
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f + w
	x = f + (j - k)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	y = P
	l = x
	goto s
b:
	return 0
p:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	B = A - o + 4097
	g = Fn3535(m, o, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = g
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g + B
	C = g + (n - o)
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = C
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	D = R
	p = C
	goto q
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, T, U, 15)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	W = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	if G == F {
		c = d
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if X&16 == 0 {
		goto t
	}
	q = d
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+44)))
	if aa&1 != 0 {
		goto v
	}
	H = q
w:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, l0, H, ad)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r
	if r != 0 {
		c = r
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ag != 0 {
		K = l2
		goto i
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
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ah
	b = l2
	goto a
t:
	Fn3370(m, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = Z
	goto u
v:
	Fn3371(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	H = ac
	goto w
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	J = I - t + 4099
	h = Fn3535(m, t, J)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h + J
	i = h + (s - t)
	goto m
}
func Fn3567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, g, b, l, i, z, Q, R, S, A, B, C, q, c, n, r int32
	var j, D, o, E, T, U, V, W, X, F, Y, Z, G, aa, ab, H int32
	var ac, ad, s, ae, k, af, I, ag, ah, ai, t, J, u, h, v, d int32
	var aj, ak, w, x, K, L, al, N, am, O, P, y, an, p, e int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l4)))
	if uint32(g) < uint32(l5) {
		goto o
	}
p:
	e = 0
a:
	return e
o:
	b = g
	l = f
q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i != 92 {
		goto r
	}
	z = 1
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != z {
		c = b
		n = l
		r = z
		goto d
	}
s:
	if l6 != 0 {
		goto t
	}
u:
	switch i - 37 {
	case 0:
		goto v
	default:
		e = f
		goto a
	case 9:
		A = b
		goto f
	}
d:
	if uint32(n-3) < 4294967294 {
		e = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(j) < uint32(g) {
		goto w
	}
x:
	if n != 2 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae != 7 {
		goto g
	}
	if s != 1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if uint32(af) < 3 {
		t = k
		J = 0
		goto h
	}
	I = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if 25 < uint32((ag&223-65)&255) {
		u = I
		h = k
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ah != 58 {
		u = I
		h = k
		goto e
	}
b:
	if r == 0 {
		goto y
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x != 35 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - 1
	p = c
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	goto p
j:
	c = b
	n = l
	r = 1
	goto d
B:
	c = q
	n = C
	r = 0
	goto d
r:
	if i != 47 {
		goto s
	}
	goto j
t:
	if base.B2i32(i == 63)|base.B2i32(i == 35) != 0 {
		goto j
	}
	goto u
f:
	B = 1
	C = l + B
	q = A + B
	if uint32(q) < uint32(l5) {
		b = q
		l = C
		goto q
	}
	goto B
v:
	if uint32(l5) < uint32(b+3) {
		e = f
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if R != 50 {
		e = f
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if S|32 != 101 {
		e = f
		goto a
	}
	A = b + 2
	goto f
w:
	D = l1 + 52
	o = j ^ -1 + g
	E = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if T == 0 {
		goto C
	}
	W = Fn2999(m, D, E, o+2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	F = W
D:
	if F == 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	G = Y + Z
	aa = 47
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aa)
	if o == 0 {
		goto k
	}
	if o == 0 {
		goto k
	}
	base.MemoryCopy(m, G+1, j, o)
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	H = ab + (g - j)
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = H
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+H))) = uint8(ad)
	goto x
C:
	U = Fn2995(m, D, E, g-j)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		F = U
		goto D
	}
c:
	return 0
E:
	return 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if v == 0 {
		goto F
	}
	d = v + h - 1
G:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aj != 47 {
		goto H
	}
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ak)
	w = d
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = w - h
	goto b
h:
	if t == 0 {
		goto b
	}
	u = J
	h = t
	goto e
g:
	if s == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = ai
	J = s - 1
	goto h
F:
	w = v + h
	goto l
H:
	if uint32(h) < uint32(d) {
		d = d - 1
		goto G
	}
	w = d
	goto l
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = l5 - 1
	p = l5
	goto i
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = c
	p = c + 1
	goto i
I:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 0 {
		P = K
		goto n
	}
	L = Fn3536(m, 1, 16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = L
	N = Fn2990(m, L)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto c
	}
	if N != 0 {
		e = N
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		P = O
		goto n
	}
	return 2
z:
	if x == 92 {
		goto I
	}
	if x != 63 {
		goto m
	}
	goto A
n:
	y = Fn2951(m, P)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
	if y != 0 {
		*(*int64)(unsafe.Add(a, uint32(y)+4)) = 94489280512
		*(*int32)(unsafe.Add(a, uint32(y))) = c
		goto m
	}
	return 2
}
func Fn3592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, w, x, y, z, A, B, C, D, f, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, b, U, g, V, d, W int32
	var h, X, Y, i, Z, aa, j, ab, ac, k, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, l, am, n, an, o, e, ao, p, ap, aq, ar, q, r int32
	var s, c, t, as int32
	var at, au, av, aw, ax, ay, az, aA int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = C, E, G, I, K, N, P, R, ae, ag, ah, ai, aj
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto d
	}
	Fn11412(m, 21955248, l1, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 2644
	Fn3593(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if y == 1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[22])) = 2645
g:
	A = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if A == 1 {
		goto h
	}
i:
	C = Fn9955(m, 9060678, 13, 0, 1, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = 1
	E = Fn9955(m, 9059103, 13, f, f, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn9955(m, 9113064, 13, 2, 1, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn9955(m, 9121252, 12, 3, 1, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn9955(m, 9113127, 20, 4, 1, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn9955(m, 9113106, 20, 5, 1, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9955(m, 9113148, 20, 6, 1, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9955(m, 9113169, 19, 7, 1, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = m.G0
	b = T - 16
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, _consts[24]))
	g = m.T0[U].(func(*base.Module, int32) int32)(m, 9119071)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = g
	d = -1
	if g == 0 {
		c = d
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[24]))
	h = m.T0[W].(func(*base.Module, int32) int32)(m, 9114910)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = h
	if h == 0 {
		c = d
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[24]))
	i = m.T0[Y].(func(*base.Module, int32) int32)(m, 9119054)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = i
	if i == 0 {
		c = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[24]))
	j = m.T0[aa].(func(*base.Module, int32) int32)(m, 9114893)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = j
	if j == 0 {
		c = d
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, _consts[24]))
	k = m.T0[ac].(func(*base.Module, int32) int32)(m, 9165880)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = k
	if k == 0 {
		c = d
		goto b
	}
	ae = 25494032
	af = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, _consts[31])) = af
	ag = 25494024
	at = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, _consts[33])) = at
	ah = 25494016
	au = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[35])) = au
	ai = 25494008
	av = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, _consts[37])) = av
	aj = 25494000
	aw = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, _consts[39])) = aw
	ax = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, _consts[38])) = ax
	ay = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, _consts[36])) = ay
	az = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, _consts[34])) = az
	aA = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, _consts[32])) = aA
	ak = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, _consts[30])) = ak
	al = *(*int32)(unsafe.Add(a, _consts[45]))
	l = Fn11258(m, al, 8762481, 20)
	a = m.M
	if l == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(am+20)))
	an = *(*int32)(unsafe.Add(a, _consts[46]))
	if n != 0 {
		goto k
	}
	o = an
l:
	e = o
m:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	ap = *(*int32)(unsafe.Add(a, _consts[32]))
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, e+16, ao, b+12, b+8, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == -1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, _consts[47]))
	if s != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, _consts[48])) = r
	*(*int32)(unsafe.Add(a, _consts[47])) = q
c:
	c = 0
b:
	m.G0 = b + 16
	if c != -1 {
		goto q
	}
	t = -1
r:
	as = m.G0
	m.G0 = as + 32
	return t
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	if z != 0 {
		goto g
	}
	goto f
h:
	Fn9103(m, 21953216)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
j:
	e = 0
	goto m
k:
	o = n
	goto l
n:
	Fn28045(m, q)
	a = m.M
	goto c
o:
	Fn28045(m, s)
	a = m.M
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[50])) = 2647
	*(*int32)(unsafe.Add(a, _consts[51])) = 2646
	*(*int32)(unsafe.Add(a, _consts[52])) = 2649
	*(*int32)(unsafe.Add(a, _consts[53])) = 2650
	*(*int32)(unsafe.Add(a, _consts[54])) = 2651
	t = 0
	goto r
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var p, u, h, g, d, a, e, i, v, j, w, q, r, B, x, k int32
	var y, z, f, A, l, C, s, c, n, t, o int32
	p = *(*int32)(unsafe.Add(b, uint32(l0)))
	u = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = p + u
	if u == 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	g = l2
	d = p
h:
	a = d + 1
	e = int32(*(*int8)(unsafe.Add(b, uint32(d))))
	i = e & 255
	if 0 <= e {
		goto i
	}
	if uint32(e) <= 4294967233 {
		f = a
		goto b
	}
	if uint32(e) <= 4294967263 {
		goto j
	}
	if uint32(e) <= 4294967279 {
		goto k
	}
	if 4294967284 < uint32(e) {
		f = a
		goto b
	}
	if h-a < 3 {
		goto l
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if k&192 != 128 {
		f = a
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(d)+3)))
	z = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if base.B2i32(e == -16)&base.B2i32(uint32(k) < 144) != 0 {
		f = a
		goto b
	}
	if base.B2i32(e == -12)&base.B2i32(144 <= uint32(k)) != 0 {
		f = a
		goto b
	}
	if z&192 != 128 {
		goto d
	}
	if y&192 == 128 {
		goto m
	}
	f = d + 3
b:
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	c = f
a:
	n = g + 4
	if uint32(h) <= uint32(c) {
		t = n
		o = c
		goto e
	}
	if uint32(n) < uint32(l2+l3<<2) {
		g = n
		d = c
		goto h
	}
	t = n
	o = c
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = o
	*(*int32)(unsafe.Add(b, uint32(l1))) = h - o
	return (t - l2) >> 2
c:
	t = l2
	o = p
	goto e
i:
	*(*int32)(unsafe.Add(b, uint32(g))) = i
	c = a
	goto a
d:
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	c = d + 2
	goto a
l:
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	if uint32(h) <= uint32(a) {
		c = a
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if base.B2i32(e == -16)&base.B2i32(143 < uint32(A)) != 0 {
		goto f
	}
	if e&-5 != -16 {
		goto f
	}
	if base.B2i32(e == -12)&base.B2i32(uint32(A&255) < 144) == 0 {
		c = a
		goto a
	}
f:
	l = a
n:
	C = int32(*(*int8)(unsafe.Add(b, uint32(l))))
	if -65 < C {
		c = l
		goto a
	}
	s = l + 1
	if uint32(s) < uint32(h) {
		l = s
		goto n
	}
	c = s
	goto a
m:
	*(*int32)(unsafe.Add(b, uint32(g))) = z<<6&4032 | y&63 | (k<<12&258048 | i<<18&1835008)
	c = d + 4
	goto a
j:
	if uint32(h) <= uint32(a) {
		f = a
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if v&192 != 128 {
		f = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = v&63 | i<<6&1984
	c = d + 2
	goto a
k:
	if 2 <= h-a {
		goto o
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = -1
	if uint32(h) <= uint32(a) {
		c = a
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	switch i - 224 {
	case 0:
		goto p
	default:
	case 13:
		goto q
	}
	if -65 < q {
		c = a
		goto a
	}
g:
	r = d + 2
	if uint32(h) <= uint32(r) {
		c = r
		goto a
	}
	B = int32(*(*int8)(unsafe.Add(b, uint32(d)+2)))
	if B < -64 {
		goto r
	}
	x = r
s:
	c = x
	goto a
o:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(d)+1)))
	if j&192 != 128 {
		f = a
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(d)+2)))
	if base.B2i32(e == -32)&base.B2i32(uint32(j) < 160) != 0 {
		f = a
		goto b
	}
	if base.B2i32(e == -19)&base.B2i32(160 <= uint32(j)) != 0 {
		f = a
		goto b
	}
	if w&192 != 128 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(g))) = w&63 | (j<<6&4032 | i<<12&61440)
	c = d + 3
	goto a
q:
	if q < -96 {
		goto g
	}
	c = a
	goto a
p:
	if q&-32 == -96 {
		goto g
	}
	c = a
	goto a
r:
	x = d + 3
	goto s
}
func Fn4807(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, b, T, U, r, V, W, c, e, X, s, Y, Z, i, aa, t int32
	var ab, ac, f, ad, ae, af, ag, u, ah, ai, aj, v, ak, al, am, an int32
	var w, ao, ap, aq, ar, x, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, y, aD, d, z, aE, aF, j, k, aG, A, l, B, g, h, aH int32
	var C, aI, aJ, D, n, E, o, p, q, aK, F, G, H, I, aL, aM int32
	var J, aN, aO, aP, aQ, aR, aS, aT, aU, aV, K, aW, L, aX, aY, N int32
	var aZ, O, a0, P, a1, a2, a3, a4, a5, a6, Q, a7, a8, a9, ba, bb int32
	var bc, R, bd, be int32
	_, _, _, _, _, _, _, _, _, _, _, _ = Y, ab, ah, ak, ao, as, aA, aE, aS, a5, a8, bd
	S = m.G0
	b = S - 48
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	V = *(*int32)(unsafe.Add(a, uint32(r)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	c = r - W
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto j
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	if i&8 != 0 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f&61440 == 0 {
		goto l
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if ad != 1 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+88))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+228)))
	if af&128 != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, _consts[56]))
	u = 0
	ah = Fn10008(m, ag, u, 8509933, u)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
i:
	Fn9528(m)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto b
	}
a:
	return
j:
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	s = 0
	Y = Fn10008(m, X, s, 8491104, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
k:
	aa = *(*int32)(unsafe.Add(a, _consts[56]))
	t = 0
	ab = Fn10008(m, aa, t, 8667724, t)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	if i&4 != 0 {
		goto m
	}
	if f&4096 == 0 {
		goto e
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if am&1 != 0 {
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[56]))
	w = 0
	ao = Fn10008(m, an, w, 8929877, w)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
m:
	aj = *(*int32)(unsafe.Add(a, _consts[56]))
	v = 0
	ak = Fn10008(m, aj, v, 8834087, v)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	if f&8192 == 0 {
		goto f
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if aq&1 != 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, _consts[56]))
	x = 0
	as = Fn10008(m, ar, x, 8930016, x)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto b
f:
	if i&256 != 0 {
		goto n
	}
	F = e
	G = f
o:
	H = G & 61440
	if H != 4096 {
		goto p
	}
	I = 8628604
q:
	aL = Fn4887(m, F, b+44, 1)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if aL != 0 {
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aW
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aX & -61441
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(N)+228)))
	O = 2
	a0 = aZ | O
	*(*uint16)(unsafe.Add(a, uint32(N)+228)) = uint16(a0)
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+106)))
	a2 = a1 | O
	*(*uint16)(unsafe.Add(a, uint32(P)+106)) = uint16(a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+88))
	a5 = Fn4823(m, a4, b+44)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
n:
	au = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = au
	av = Fn4885(m, b+44)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == -1 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = aC + 36
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(aD)+48))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if z == 0 {
		goto u
	}
	j = z
v:
	k = *(*int32)(unsafe.Add(a, uint32(y)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(k+(aG|j)<<2)))
	if A == -1 {
		goto w
	}
	l = A + k
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if B == d {
		o = l
		goto g
	}
	g = l
	h = B
x:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aH != j {
		goto c
	}
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C != aI {
		goto c
	}
	aJ = Fn28009(m, h+16, d+16, C)
	a = m.M
	if aJ == 0 {
		o = g
		goto g
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == -1 {
		goto y
	}
	n = D + k
	E = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if E != d {
		g = n
		h = E
		goto x
	}
	o = n
g:
	p = o
h:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	F = q
	G = aK
	goto o
t:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	az = *(*int32)(unsafe.Add(a, _consts[59]))
	aA = Fn10008(m, az, 0, 8787984, b+32)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
u:
	aE = Fn11774(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = aF
	goto v
w:
	p = 0
	goto h
y:
	p = 0
	goto h
z:
	bc = *(*int32)(unsafe.Add(a, _consts[56]))
	R = 0
	bd = Fn10008(m, bc, R, 8812276, R)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto b
p:
	if H != 8192 {
		goto z
	}
	I = 9189791
	goto q
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(J)+88))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(J)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aO
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	aR = *(*int32)(unsafe.Add(a, _consts[56]))
	aS = Fn10008(m, aR, 0, 8578950, b+16)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, aU)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	a7 = *(*int32)(unsafe.Add(a, _consts[59]))
	a8 = Fn10008(m, a7, 0, 8580673, b)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, ba)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aK, f, c, h, aL, v, aM, aN, aO, T, U, w, x, V, aP, W int32
	var aQ, X, y, Y, z, aR, aS, Z, aT, A, d, aU, g, aV, B, aW int32
	var aX, o, l, aa, C, i, aY, aZ, ab, a0, ac, ad, ae, a1, a2, D int32
	var a3, a4, a5, af, a6, p, ag, a7, e, E, ah, F, k, G, n, ai int32
	var H, aj, ak, q, r, al, am, a8, an, ao, a9, ba, I, J, bb, ap int32
	var K, aq, s, t, bc, ar, bd, be, as, L, at, N, u, au, av, bf int32
	var bg, bh, bi, bj, aw, bk, bl, ax, bm, bn, bo, bp, ay, O, j, bq int32
	var br, az, bs, aA, aB, aC, bt, bu, aD, aE, b, bv, aF int32
	var P, aG, bw, Q, aH, bx, R, aI, by, S, aJ, bz int64
	_ = a9
	aK = m.G0
	f = aK - 160
	m.G0 = f
	c = -1
	h = Fn4858(m, l0, l4, l1, 8623239, l2|2)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	if h != 0 {
		goto i
	}
	aF = c
j:
	m.G0 = f + 160
	return aF
b:
	return 0
i:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		b = c
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aM == 0 {
		b = c
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if aN == 0 {
		b = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if aO != 4 {
		b = c
		goto a
	}
	T = v + 16
	U = 8621488
	if T == U {
		goto k
	}
	w = T
	x = U
	V = 4
l:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[60]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[60]))))
	if W == X {
		goto m
	}
	z = W - X
f:
	if z != 0 {
		b = c
		goto a
	}
	Fn4834(m)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = 0
	d = Fn4882(m, Z+16, aT, A, A, A)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	if d == 0 {
		b = c
		goto a
	}
	g = aS + 17
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aV == 0 {
		goto n
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	if aX&8 != 0 {
		b = c
		goto a
	}
	o = d + 36
	l = Fn28022(m, g)
	a = m.M
	aa = Fn11258(m, o, g, l)
	a = m.M
	if aa != 0 {
		goto o
	}
	a2 = Fn11258(m, d+80, g, l)
	a = m.M
	if a2 != 0 {
		goto p
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if a4&8 != 0 {
		b = c
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+148))
	if a5 == 0 {
		b = c
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if af == 0 {
		b = c
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+140))
	p = a6 + 20
	ag = af * 24
q:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(p-12))))
	if a7 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(l) <= uint32(E) {
		goto c
	}
	if E == 0 {
		goto r
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if ah == 0 {
		goto s
	}
	F = e + 17
	k = g
	G = E - 1
	n = ah
t:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if n != ai {
		q = k
		r = n
		goto d
	}
	if ai == 0 {
		q = k
		r = n
		goto d
	}
	if G == 0 {
		q = k
		r = n
		goto d
	}
	H = 1
	aj = k + H
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ak != 0 {
		F = F + H
		k = aj
		G = G - H
		n = ak
		goto t
	}
	q = aj
	r = 0
d:
	al = q
	am = r
u:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	an = am - a8
v:
	if an != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ao == 0 {
		goto w
	}
	I = ao
x:
	J = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(J+(bb|I)<<2)))
	if ap == -1 {
		goto y
	}
	K = ap + J
	aq = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aq == e {
		N = K
		goto g
	}
	s = K
	t = aq
z:
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bc != I {
		goto e
	}
	if t == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != bd {
		goto e
	}
	be = Fn28009(m, t+16, e+16, ar)
	a = m.M
	if be == 0 {
		N = s
		goto g
	}
e:
	as = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if as == -1 {
		goto A
	}
	L = as + J
	at = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if at != e {
		s = L
		t = at
		goto z
	}
	N = L
g:
	u = N
h:
	if u == 0 {
		b = c
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if av == 0 {
		b = c
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(au)+106)))
	if bf&16 == 0 {
		b = c
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g + bg
	bh = Fn11852(m, f+156, 4096, 8559703, f)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)+156))
	aw = 0
	bk = Fn9266(m, bj, aw, f+8, aw)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if bk == 0 {
		goto B
	}
	Fn9443(m, ax)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto b
	}
c:
	aD = 24
	aE = ag - aD
	if aE != 0 {
		p = p + aD
		ag = aE
		goto q
	}
	b = c
a:
	Fn7985(m, h)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto b
	}
	aF = b
	goto j
k:
	z = 0
	goto f
C:
	z = 0
	goto f
m:
	y = 1
	Y = V - y
	if Y != 0 {
		w = w + y
		x = x + y
		V = Y
		goto l
	}
	goto C
n:
	B = 0
	base.MemoryFill(m, l3, B, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16895
	P = int64(*(*uint32)(unsafe.Add(a, uint32(d)+172)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = P
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = P
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if aW&4 == B {
		goto D
	}
E:
	aG = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = aG
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	b = B
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16749
	goto E
o:
	C = 0
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	base.MemoryFill(m, l3, C, int32(144))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(i)+106)))
	if aY&8 == C {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = a0&511 | 16384
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ac
	ad = ac
	ae = i + 4
G:
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = Q
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = Q
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if a1&4 == 0 {
		goto H
	}
I:
	aH = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aH
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	bx = int64(*(*uint16)(unsafe.Add(a, uint32(i)+104)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	b = C
	goto a
F:
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = bw
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ab = aZ&511 | 32768
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ab
	ad = ab
	ae = i + 4
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ad & 65389
	goto I
p:
	D = 0
	base.MemoryFill(m, l3, D, int32(144))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16895
	R = int64(*(*uint32)(unsafe.Add(a, uint32(d)+172)))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = R
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = R
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if a3&4 == D {
		goto J
	}
K:
	aI = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aI
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	b = D
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = 16749
	goto K
r:
	an = 0
	goto v
s:
	al = g
	am = 0
	goto u
w:
	a9 = Fn11774(m, e)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = ba
	goto x
y:
	u = 0
	goto h
A:
	u = 0
	goto h
B:
	bm = Fn4880(m, d, ax, bh, g, l)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+156))
	Fn9443(m, bo)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto b
	}
	if bm != 0 {
		b = c
		goto a
	}
	ay = Fn11258(m, o, g, l)
	a = m.M
	if ay == 0 {
		b = c
		goto a
	}
	O = 0
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	base.MemoryFill(m, l3, O, int32(144))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+106)))
	if bq&8 == O {
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aA = bs&511 | 16384
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aA
	aB = aA
	aC = j + 4
M:
	S = int64(*(*uint32)(unsafe.Add(a, uint32(aC))))
	*(*int64)(unsafe.Add(a, uint32(l3)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(l3)+72)) = S
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+228)))
	if bt&4 == 0 {
		goto N
	}
O:
	aJ = -1
	*(*int64)(unsafe.Add(a, uint32(l3)+40)) = aJ
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 12
	bz = int64(*(*uint16)(unsafe.Add(a, uint32(j)+104)))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(l3)+64)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l3)+56)) = -1
	b = O
	goto a
L:
	by = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	*(*int64)(unsafe.Add(a, uint32(l3)+48)) = by
	br = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = br&511 | 32768
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = az
	aB = az
	aC = j + 4
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = aB & 65389
	goto O
}
func Fn5403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, a2, c, r, V, s, a3, a4, W, X, a5, b, Y, h, a6, Z int32
	var aa, ab, ac, a7, f, ad, ae, af, ag, ah, ai, aj, t, u, ak, a8 int32
	var al, a9, am, v, an, w, ao, ba, x, ap, aq, y, z, ar, bb, as int32
	var bc, at, A, au, B, av, aw, ax, C, D, ay, bd, az, be, aA, E int32
	var aB, F, bf, o, aC, aD, G, H, aE, bg, aF, bh, aG, I, aH, J int32
	var bi, K, aI, aJ, L, N, aK, bj, aL, bk, aM, O, aN, P, bl, aO int32
	var aP, aQ, Q, R, aR, bm, aS, bn, aT, S, aU, T, bo, aV, i, g int32
	var j, k, e, bp, bq, l, aW, br, n, bs, bt, bu, bv, d, aX, bw int32
	var bx, aY, by, aZ, bz, a0, bA, bB, U, bC, bD, p int32
	var bE, a1 int64
	_ = bC
	q = 0
	a2 = m.G0
	c = a2 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r == q {
		goto r
	}
	s = l0 + 48
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if a3 == 6 {
		goto s
	}
	W = 1
	X = Fn9547(m, s, W)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	if X != 0 {
		b = X
		goto e
	}
	aa = W
	ab = 4
	ac = 9
t:
	Fn9530(m, ac, aa, 0, ab, s)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	p = -1
c:
	m.G0 = c + 32
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	Fn5445(m, c+16, e+base.B2i32(g != 0), 9121174, 7)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if j == 0 {
		goto u
	}
v:
	if 0 < e {
		goto w
	}
x:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bB
	U = 0
	if l3 == U {
		p = U
		goto c
	}
	bC = 25712360
	bE = *(*int64)(unsafe.Add(a, _consts[61]))
	a1 = bE*6364136223846793005 + 1
	*(*int64)(unsafe.Add(a, _consts[61])) = a1
	bD = base.I32_rem_s(base.I32_wrap_i64(int64(uint64(a1)>>33)), int32(16383))
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(bD)
	p = U
	goto c
y:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah == 5 {
		goto z
	}
	x = ah
A:
	if x != 4 {
		o = x
		goto f
	}
	ap = b + 16
	aq = 9052477
	if ap == aq {
		goto B
	}
	y = ap
	z = aq
	ar = 4
C:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[60]))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[60]))))
	if as == at {
		goto D
	}
	B = as - at
g:
	if B == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if av != 4 {
		o = av
		goto f
	}
	aw = b + 16
	ax = 9068985
	if aw == ax {
		goto E
	}
	C = aw
	D = ax
	ay = 4
F:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+uint32(_consts[60]))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[60]))))
	if az == aA {
		goto G
	}
	F = az - aA
i:
	if F == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = bf
f:
	if o == 7 {
		goto H
	}
	K = o
I:
	if K == 4 {
		goto J
	}
	aO = K
K:
	if aO != 15 {
		goto j
	}
	aP = b + 16
	aQ = 9046753
	if aP == aQ {
		goto L
	}
	Q = aP
	R = aQ
	aR = 15
M:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[60]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[60]))))
	if aS == aT {
		goto N
	}
	T = aS - aT
k:
	if T != 0 {
		goto j
	}
	i = f
	g = b
	j = 0
	k = -559038240
	e = h
	goto b
l:
	ag = 0
	i = ad
	g = ag
	j = ae
	k = af
	e = ag
	goto b
r:
	V = 0
	ad = V
	ae = 1
	af = V
	goto l
O:
	if h != 0 {
		goto P
	}
	f = 0
Q:
	if b != 0 {
		goto y
	}
	ad = f
	ae = Y
	af = 0
	goto l
e:
	Y = 1
	h = r - Y
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if a6&8 == 0 {
		goto O
	}
	if h != 0 {
		goto R
	}
	Z = 1
S:
	aa = Z
	ab = q
	ac = 10
	goto t
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	b = a4
	goto e
a:
	return 0
R:
	Z = r
	goto S
P:
	f = l0 - -64
	goto Q
z:
	ai = b + 16
	aj = 9024139
	if ai == aj {
		goto T
	}
	t = ai
	u = aj
	ak = 5
U:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[60]))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[60]))))
	if al == am {
		goto V
	}
	w = al - am
m:
	if w == 0 {
		goto W
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = ba
	goto A
T:
	w = 0
	goto m
X:
	w = 0
	goto m
V:
	v = 1
	an = ak - v
	if an != 0 {
		t = t + v
		u = u + v
		ak = an
		goto U
	}
	goto X
W:
	ao = 0
	i = f
	g = b
	j = ao
	k = -559038242
	e = ao
	goto b
h:
	aV = 0
	i = f
	g = b
	j = aV
	k = aV
	e = h
	goto b
B:
	B = 0
	goto g
Y:
	B = 0
	goto g
D:
	A = 1
	au = ar - A
	if au != 0 {
		y = y + A
		z = z + A
		ar = au
		goto C
	}
	goto Y
E:
	F = 0
	goto i
Z:
	F = 0
	goto i
G:
	E = 1
	aB = ay - E
	if aB != 0 {
		C = C + E
		D = D + E
		ay = aB
		goto F
	}
	goto Z
n:
	i = f
	g = b
	j = 0
	k = -559038241
	e = h
	goto b
H:
	aC = b + 16
	aD = 9038225
	if aC == aD {
		goto aa
	}
	G = aC
	H = aD
	aE = 7
ab:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[60]))))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[60]))))
	if aF == aG {
		goto ac
	}
	J = aF - aG
o:
	if J == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = bi
	goto I
aa:
	J = 0
	goto o
ad:
	J = 0
	goto o
ac:
	I = 1
	aH = aE - I
	if aH != 0 {
		G = G + I
		H = H + I
		aE = aH
		goto ab
	}
	goto ad
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 16
	Fn8929(m, 0, 2, 9264590, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	p = -1
	goto c
J:
	aI = b + 16
	aJ = 9021096
	if aI == aJ {
		goto ae
	}
	L = aI
	N = aJ
	aK = 4
af:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[60]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+uint32(_consts[60]))))
	if aL == aM {
		goto ag
	}
	P = aL - aM
p:
	if P == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aO = bl
	goto K
ae:
	P = 0
	goto p
ah:
	P = 0
	goto p
ag:
	O = 1
	aN = aK - O
	if aN != 0 {
		L = L + O
		N = N + O
		aK = aN
		goto af
	}
	goto ah
L:
	T = 0
	goto k
ai:
	T = 0
	goto k
N:
	S = 1
	aU = aR - S
	if aU != 0 {
		Q = Q + S
		R = R + S
		aR = aU
		goto M
	}
	goto ai
u:
	Fn5484(m, c+16, g)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	goto v
w:
	l = i
	aW = e
aj:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	if br == 6 {
		goto ak
	}
	bu = Fn11655(m, l)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	d = bu
q:
	aX = 16
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5446(m, c+aX, d+aX, bw)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aY&64 != 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = by - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto d
	}
	if aY&128 != 0 {
		goto al
	}
	Fn9443(m, d)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
d:
	a0 = aW - 1
	if a0 != 0 {
		l = l + 16
		aW = a0
		goto aj
	}
	goto x
ak:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if bs&64 != 0 {
		d = n
		goto q
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bt + 1
	d = n
	goto q
al:
	Fn28045(m, d)
	a = m.M
	goto d
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, b, n, K, L, N, O, P, Q, R, S, T, c, i, U, V int32
	var z, A, j, B, o, W, e, X, C, Y, p, Z, aa, f, q, ab int32
	var D, ac, ad, ae, E, k, r, af, g, ag, F, ah, s, ai, aj, h int32
	var G, ak, t, u, al, am, an, ao, ap, H, v, aq, ar, as, l, at int32
	var I, au, av, aw, w, ax, ay, az, aA, x, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, aK, aL, y, aM, aN, aO, aP, aQ, aR, aS, aT, d int32
	var aU, aV, aW, aX int64
	_, _, _, _, _, _ = R, ad, ao, aE, aM, aS
	J = m.G0
	b = J - 32
	m.G0 = b
	switch l4 + 559038242 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
	}
	if l4 != 0 {
		goto k
	}
	n = Fn5463(m, l2, b+28)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	Fn5498(m, n, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn9443(m, n)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if O == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = Fn11309(m, Q, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 32
	return d
k:
	aG = Fn5461(m, l2, b+28)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG < 0 {
		goto n
	}
	aK = Fn11261(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	y = 0
	aW = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	aM = Fn5514(m, l2, aW, y, b+8)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn5511(m, b+8, 0)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if aP == 0 {
		goto o
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	aS = Fn11309(m, aR, b+8)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	d = y
	goto b
j:
	w = Fn5463(m, l2, b+28)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if w == 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5464(m, l2, w, ay, b+8)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	Fn9443(m, w)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	x = 0
q:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if aB == 0 {
		goto r
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)))
	aE = Fn11309(m, aD, b+8)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	d = x
	goto b
i:
	av = Fn5468(m, b, l1, l2, l3, b)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	d = av
	goto b
h:
	v = Fn5463(m, l2, b+8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if v != 0 {
		goto s
	}
	l = 0
t:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if at == 0 {
		goto u
	}
	Fn9593(m, l3, l)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
v:
	d = l - 1
	goto b
g:
	T = m.G0
	c = T - 48
	m.G0 = c
	i = Fn5463(m, l2, c+20)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i == 0 {
		goto w
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < V {
		goto x
	}
	G = Fn11261(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	t = G
	u = 775
e:
	Fn9443(m, i)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if am == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = Fn11309(m, an, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
z:
	H = 0
A:
	m.G0 = c + 48
	d = H
	goto b
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = P
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aU
	d = 0
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	H = -1
	goto A
x:
	z = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	A = 9352412
	j = c + 44
	if i != 0 {
		o = i
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if B != 0 {
		o = B
		goto f
	}
	f = 0
c:
	if f == 0 {
		t = 0
		u = z
		goto e
	}
	q = Fn11261(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	D = f
B:
	Fn5498(m, D, c+24)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = Fn11308(m, q, c+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	E = 9352412
	k = c + 44
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != 0 {
		goto C
	}
	h = 0
d:
	if h != 0 {
		D = h
		goto B
	}
	t = q
	u = 775
	goto e
f:
	W = Fn28029(m, o, A)
	a = m.M
	e = W + o
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if X == 0 {
		goto D
	}
	Y = Fn28017(m, e, A)
	a = m.M
	p = Y + e
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if Z != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	f = e
	goto c
D:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	f = C
	goto c
E:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
	f = e
	goto c
C:
	af = Fn28029(m, r, E)
	a = m.M
	g = af + r
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ag == 0 {
		goto F
	}
	ah = Fn28017(m, g, E)
	a = m.M
	s = ah + g
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ai != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	h = g
	goto d
F:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	h = F
	goto d
G:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(k))) = s + 1
	h = g
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto z
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	Fn9443(m, v)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	l = base.B2i32(ar == 43)
	goto t
u:
	if l != 0 {
		goto H
	}
	I = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I
	goto v
H:
	I = 3
	goto I
p:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	x = -1
	goto q
r:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aC
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aV
	d = x
	goto b
n:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if aI == 0 {
		goto J
	}
	Fn9593(m, l3, 0)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	d = -1
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aQ
	aX = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aX
	d = y
	goto b
}
func Fn5520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, A, B, C, D, E, F, G, H, I, r, J, s, K, L int32
	var N, c, t, O, u, P, Q, R, d, S, T, U, V, i, W, f int32
	var X, Y, Z, aa, ab, g, e, v, ac, w, ad, ae, j, af, h, ag int32
	var ah, ai, aj, ak, k, al, x, am, y, an, ao, n, ap, o, aq, p int32
	var ar, l, as, at, au, av, aw, q int32
	var ax, ay, az int64
	_ = au
	z = m.G0
	b = z - 32
	m.G0 = b
	A = Fn5461(m, l1, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A < 0 {
		goto e
	}
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	ax = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	E = Fn5514(m, l1, ax, 0, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto k
	}
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if I == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	s = J - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if N != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
n:
	q = -1
g:
	m.G0 = b + 32
	return q
m:
	Fn9593(m, l2, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto n
o:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	u = O - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	if t&128 != 0 {
		goto p
	}
	Fn9443(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = Fn11258(m, Q, 8669006, 17)
	a = m.M
	if R != 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = Fn11258(m, V, 8596929, 6)
	a = m.M
	if i != 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, _consts[46]))
	g = ab
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if e == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v&64 != 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	w = ac - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto d
	}
	if v&128 != 0 {
		goto s
	}
	Fn9443(m, e)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
d:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = Fn11258(m, ae, 8670880, 7)
	a = m.M
	if j != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[46]))
	k = ak
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = k
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if al == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	y = am - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, an)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
h:
	if l3 == -559038242 {
		goto u
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aq&64 == 0 {
		p = o
		goto i
	}
	l = 6
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+120)))
	if as == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = Fn11308(m, at, b+16)
	a = m.M
	av = m.ExcPending
	if av == 0 {
		q = 0
		goto g
	}
a:
	return 0
k:
	G = Fn5521(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		goto o
	}
	goto l
p:
	Fn28045(m, c)
	a = m.M
	goto b
q:
	d = Fn9465(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(T)
	ay = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ay
	U = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(U)
	g = d
	goto c
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if W == 6 {
		goto w
	}
	Z = Fn11655(m, i)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = Z
	goto c
w:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if X&64 != 0 {
		g = f
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + 1
	g = f
	goto c
s:
	Fn28045(m, e)
	a = m.M
	goto d
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if af == 6 {
		goto x
	}
	ai = Fn11655(m, j)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	k = ai
	goto f
x:
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ag&64 != 0 {
		k = h
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	k = h
	goto f
i:
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ar + 1
	l = 262
	goto j
u:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if ap&64 == 0 {
		p = n
		goto i
	}
	l = 6
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	az = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = az
	q = 0
	goto g
}
func Fn5993(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, ae, af, e, f, ag, x, ah, y, ai, z, aj, A, ak, al, k int32
	var B, am, b, an, C, c, D, l, ao, g, h, ap, E, aq, ar, F int32
	var G, as, H, I, J, at, p, q, r, K, au, L, N, s, O, t int32
	var P, av, Q, aw, u, R, ax, ay, n, S, v, az, T, U, o, aA int32
	var i, j, aB, V, aC, aD, aE, W, X, w, Y, Z, aF, aa, ab, ac int32
	var ad, aG, aH, aI, aJ int32
	_ = aI
	d = Fn9519(m, 1, 12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if af&64 != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = Fn9441(m, e&-8+24)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 644245094401
	x = f + 16
	if e != 0 {
		goto e
	}
f:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(ah)
	y = f
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = Fn9519(m, ai, 24)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if A != 0 {
		goto h
	}
i:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aH = *(*int32)(unsafe.Add(a, _consts[64]))
	aI = Fn11520(m, ad+16, aG, d, aH)
	a = m.M
	aJ = m.ExcPending
	if aJ == 0 {
		return
	}
a:
	return
d:
	y = l0
	goto g
e:
	base.MemoryCopy(m, x, l0+16, e)
	goto f
h:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = al
	B = A
j:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if am == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(b)+36)))
	if an != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = z + C*24
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ao&64 != 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l)+12))
	h = Fn9441(m, g&-8+24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 644245094401
	E = h + 16
	if g != 0 {
		goto l
	}
m:
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	F = h
	G = ar
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	as = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(as)
	H = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	J = Fn9441(m, I<<2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = p
	if p != 0 {
		goto o
	}
	q = 0
p:
	if q != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if P == 0 {
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)+24))
	Q = Fn9519(m, av, 8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	R = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if R == 0 {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)+16))
	n = ay
	S = R
	v = Q
s:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if az != 0 {
		goto t
	}
	aa = v
u:
	ab = S - 1
	if ab != 0 {
		n = n + (ax<<1&8 ^ 24)
		S = ab
		v = aa
		goto s
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = C + 1
b:
	ac = B - 1
	if ac != 0 {
		k = k + (ak<<1&8 ^ 24)
		B = ac
		goto j
	}
	goto i
k:
	F = l
	G = D
	goto n
l:
	base.MemoryCopy(m, E, l+16, g)
	goto m
o:
	q = p + 8
	goto p
q:
	r = J
	K = q
v:
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	L = b + 32
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N == 0 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	if s != 0 {
		goto x
	}
	O = 0
y:
	t = O
z:
	if t != 0 {
		r = r + 4
		K = t
		goto v
	}
	goto r
w:
	t = 0
	goto z
x:
	O = s + 8
	goto y
t:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	o = *(*int32)(unsafe.Add(a, uint32(U)+8))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aA&64 != 0 {
		goto A
	}
	i = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j = Fn9441(m, i&-8+24)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(j))) = 644245094401
	V = j + 16
	if i != 0 {
		goto B
	}
C:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(i+V))) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	W = j
	X = aE
	w = aD
D:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y + 1
	Z = w + Y<<3
	*(*int32)(unsafe.Add(a, uint32(Z))) = W
	aF = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*uint16)(unsafe.Add(a, uint32(Z)+4)) = uint16(aF)
	aa = w
	goto u
A:
	W = o
	X = U
	w = v
	goto D
B:
	base.MemoryCopy(m, V, o+16, i)
	goto C
}
func Fn6531(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, D, E, F, G, H, I, J, q, K, L int32
	var N, n, d, O, j, P, Q, r, s, t, R, c, S, T, u, U int32
	var h, f, V, k, W, X, Y, v, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, i, g, ai, l, aj, ak, al, w, am, an, ao, ap, aq, x, ar int32
	var o, e, p int64
	_, _ = L, ap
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
	if E != 12 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if H != 32 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(q+41) <= 16 {
		goto f
	}
	n = q + 16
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
	o = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = int64(*(*uint32)(unsafe.Add(a, uint32(b)+48)))
	if uint64(e) < 4294967280 {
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
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	Fn6481(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn9541(m, F, 3, 8750259, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	I = *(*int32)(unsafe.Add(a, _consts[66]))
	Fn9541(m, I, 4, 8747823, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
f:
	K = *(*int32)(unsafe.Add(a, _consts[66]))
	L = Fn9987(m, K, 8424513, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if base.B2i32(uint64(p) <= uint64(base.I64_extend_i32_u(n)))&base.B2i32(18446744069414584345 < uint64(p-4294967271)) == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = base.I32_wrap_i64(p)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(x+j))) = uint8(ar)
	goto b
g:
	t = b + 56
	R = m.G0
	c = R - 336
	m.G0 = c
	Fn27517(m, c+16, r, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn27454(m, c+80, c+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	u = 16
	U = m.G0
	h = U - u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c + u
	f = 0
j:
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(V+f))) = uint8(k)
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(W+f+1))) = uint8(k)
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(X+f+2))) = uint8(k)
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*uint8)(unsafe.Add(a, uint32(Y+f+3))) = uint8(k)
	v = f + 4
	if 64 != v {
		f = v
		goto j
	}
	Fn27455(m, c+80, Q, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn27455(m, c+80, 24419104, (0-o)&15)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn27519(m, j, P, e, r, 1, s)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn27455(m, c+80, j, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn27455(m, c+80, 24419104, (0-e)&15)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = o
	Fn27455(m, c+80, c+8, 8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	Fn27455(m, c+80, c+8, 8)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn27456(m, c+80, j+base.I32_wrap_i64(e))
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = m.G0
	i = ah - 16
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c + 80
	g = 0
k:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(ai+g))) = uint8(l)
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(aj+g+1))) = uint8(l)
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+g+2))) = uint8(l)
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+g+3))) = uint8(l)
	w = g + 4
	if 256 != w {
		g = w
		goto k
	}
	m.G0 = c + 336
	if t != 0 {
		goto l
	}
m:
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(t))) = e + 16
	goto m
i:
	Fn9443(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[66]))
	ap = Fn9987(m, ao, 8424513, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, B, T, C, U, n, V, D, E, W, F, o, G, X, Y, t int32
	var u, v, w, Z, x, aa, f, c, H, ab, ac, b, ad, ae, I, j int32
	var J, g, d, y, h, K, L, af, ag, z, A, p, N, q, ah, O int32
	var e, P, ai, aj, ak, Q, al, am, an, ao, k, ap, aq, i, ar, R int32
	var as, at, l, r, au, S int32
	s = 0
	B = 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if T != B {
		goto i
	}
	n = l0 + 48
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V != 6 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if F != 0 {
		o = F
		goto d
	}
	x = 0
k:
	aa = m.G0
	f = aa - 32
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, uint32(x)+12))
	H = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(H-3) < uint32(c) {
		goto l
	}
	b = Fn9493(m, 4, c, 24)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = 39
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	I = 2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c<<(uint(I)%32) | I
	j = b + 16
	J = 1
	if c != 0 {
		goto m
	}
	q = J
n:
	ah = 39
	*(*uint16)(unsafe.Add(a, uint32(q+j))) = uint16(ah)
	O = 1
	e = q + O
	P = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(P+O) < uint32(e) {
		goto o
	}
	if uint64(base.I64_extend_i32_u(c)<<2|3-base.I64_extend_i32_u(e)) < 4097 {
		goto p
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if an&64 != 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	if ao != 1 {
		goto e
	}
	k = Fn9495(m, b, 1, e, 24)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aq & -513
	l = k
b:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	r = l
f:
	m.G0 = f + 32
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if au&64 != 0 {
		goto q
	}
	S = 262
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	return
c:
	Fn9530(m, u, v, 0, w, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
i:
	C = 1
	Fn9529(m, C, C)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		t = s
		u = B
		v = s
		w = s
		goto c
	}
a:
	return
d:
	G = 16
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Y = Fn28022(m, o+G)
	a = m.M
	if X == Y {
		x = o
		goto k
	}
	t = n
	u = 9
	v = 1
	w = G
	goto c
j:
	D = 1
	E = Fn9547(m, n, D)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if E != 0 {
		o = E
		goto d
	}
	t = n
	u = 9
	v = D
	w = 16
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	Fn11882(m, 8539957, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[46]))
	r = ac
	goto f
m:
	g = 0
	d = J
s:
	y = g + (x + 16)
	h = Fn27928(m, 0, y, c-g)
	a = m.M
	if h < 0 {
		A = g
		p = d
		goto g
	}
	if 2 <= uint32(h) {
		goto t
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K == 39 {
		goto u
	}
	z = d
v:
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(K)
	A = g
	p = z + 1
g:
	N = A + 1
	if uint32(N) < uint32(c) {
		g = N
		d = p
		goto s
	}
	q = p
	goto n
t:
	if h != 0 {
		goto w
	}
x:
	A = g + h - 1
	p = h + d
	goto g
w:
	base.MemoryCopy(m, d+j, y, h)
	goto x
u:
	L = d + j
	af = 23591
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(af)
	ag = 39
	*(*uint8)(unsafe.Add(a, uint32(L+2))) = uint8(ag)
	z = d + 3
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	Fn11882(m, 8539900, f+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj&64 != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ak - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
h:
	am = *(*int32)(unsafe.Add(a, _consts[46]))
	r = am
	goto f
p:
	l = b
	goto b
e:
	i = Fn9490(m, e&-8+24)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	R = q + 2
	if R != 0 {
		goto y
	}
z:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as&64 != 0 {
		l = i
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = at - 1
	l = i
	goto b
y:
	base.MemoryCopy(m, i+16, j, R)
	goto z
q:
	S = 6
	goto r
}
func Fn7419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, I, b, u, v, J, w, K, L, n, N, O, P, Q, x, y int32
	var z, A, i, R, o, B, C, S, D, j, T, U, E, V, W, p int32
	var q, r, s, X, g, e, Y, Z, F, aa, ab, ac, ad, t, ae, c int32
	var af, G, ag, ah, ai, aj, ak, d, al, am, an, h, ao, ap, f, aq int32
	var H, ar, as, k int32
	l = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(u-3) <= 4294967293 {
		goto h
	}
	w = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 9 {
		goto i
	}
j:
	x = 1
	y = *(*int32)(unsafe.Add(a, _consts[65]))
	if y != 0 {
		goto k
	}
	z = 9
l:
	if y != 0 {
		goto m
	}
	A = 14
n:
	p = z
	q = w
	r = x
	s = A
d:
	Fn9530(m, p, r, 0, s, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9213(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t <= 0 {
		goto o
	}
	c = Fn9490(m, t&2147483640+24)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	G = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ah = Fn9249(m, i, G, ag, b+8)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn9216(m, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ah == 0 {
		goto p
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(int32(uint32(al)>>1)) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	k = c
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	goto e
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn9504(m, g, 1, 24)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if e == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	F = e + 16
	if g != 0 {
		goto u
	}
v:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(g+F))) = uint8(aa)
	Fn9443(m, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
h:
	v = 1
	Fn9529(m, v, 2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		p = v
		q = l
		r = 0
		s = l
		goto d
	}
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if u == 1 {
		goto w
	}
	o = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto r
	}
	C = 1
	if B != C {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn9213(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
y:
	D = 0
	j = Fn9249(m, i, D, D, b+8)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn9216(m, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if j != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	L = *(*int32)(unsafe.Add(a, _consts[68]))
	n = *(*int32)(unsafe.Add(a, uint32(w)))
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if L == N {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, _consts[69]))
	P = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if O == P {
		goto f
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto j
k:
	z = x
	goto l
m:
	A = 0
	goto n
x:
	E = 2
	V = Fn9553(m, o, b+12, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto e
	}
	p = 9
	q = o
	r = E
	s = C
	goto d
w:
	Fn9213(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto y
t:
	Fn9443(m, j)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	base.MemoryCopy(m, F, j, g)
	goto v
o:
	Fn9538(m, 2, 9213396, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
p:
	Fn9443(m, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if am&64 != 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an != 1 {
		goto g
	}
	h = Fn9495(m, c, 1, d, 24)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	ap = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap & -513
	k = h
	goto c
g:
	f = Fn9490(m, d&-8+24)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	H = d + 1
	if H != 0 {
		goto z
	}
A:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar&64 != 0 {
		k = f
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = as - 1
	k = f
	goto c
z:
	base.MemoryCopy(m, f+16, G, H)
	goto A
}
func Fn7999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, w, Y, l, Z, x, y, aa, z, n, A, ab, ac, B, C int32
	var D, E, F, G, ad, e, H, I, J, f, g, h, i, ae, af, ag int32
	var ah, o, K, L, ai, r, s, j, aj, ak, al, am, an, ao, t, N int32
	var ap, aq, c, O, ar, k, P, Q, as, b, at, R, d, S, T, au int32
	var av, U, u, v, V, aw, ax, ay, W, az, aA, aB, aC, aD, X, aE int32
	var aF int32
	_, _ = al, aE
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-4) <= 4294967292 {
		goto i
	}
	l = l0 + 48
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Z != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z != 0 {
		n = z
		goto e
	}
	B = 0
k:
	C = 1
	if q == C {
		goto l
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 3 {
		e = C
		goto f
	}
	E = 2
	if D != E {
		goto m
	}
	e = 0
f:
	if q != 3 {
		o = e
		goto c
	}
	H = l0 + 80
	I = 9
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if J == I {
		goto n
	}
	if J == 1 {
		o = e
		goto c
	}
	f = H
	g = I
	h = 3
	i = 15
b:
	Fn9530(m, g, h, 0, i, f)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	return
d:
	j = Fn9269(m, B+16, 8623239, 776, 0, r)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if j == 0 {
		goto o
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j)+56)))
	if ak != 7 {
		goto p
	}
	an = Fn11261(m)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = an
	t = *(*int32)(unsafe.Add(a, uint32(j)+48))
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N != 0 {
		goto q
	}
r:
	aE = Fn9235(m, j, 3)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	return
c:
	K = *(*int32)(unsafe.Add(a, _consts[70]))
	if K != 0 {
		r = K
		s = o
		goto d
	}
	L = Fn9271(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[70])) = L
	r = L
	s = o
	goto d
n:
	af = *(*int32)(unsafe.Add(a, _consts[71]))
	ag = Fn11511(m, H, 8435396, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	r = ag
	s = e
	goto d
i:
	w = 1
	Fn9529(m, w, 3)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		f = p
		g = w
		h = p
		i = p
		goto b
	}
a:
	return
e:
	A = 16
	ab = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ac = Fn28022(m, n+A)
	a = m.M
	if ab == ac {
		B = n
		goto k
	}
	f = l
	g = 9
	h = 1
	i = A
	goto b
j:
	x = 1
	y = Fn9547(m, l, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if y != 0 {
		n = y
		goto e
	}
	f = l
	g = 9
	h = x
	i = 16
	goto b
l:
	o = 0
	goto c
m:
	F = l0 - -64
	G = Fn9550(m, F, 2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if G != 2 {
		e = base.B2i32(G != 0)
		goto f
	}
	f = F
	g = 9
	h = 2
	i = E
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
p:
	al = Fn9235(m, j, 3)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
q:
	ap = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c = aq
	O = N
s:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar != 6 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto h
	}
	P = 58
	Q = Fn28014(m, k+16, P)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if as == P {
		goto t
	}
	b = 0
u:
	if b == 0 {
		goto h
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	d = R
v:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b+1)))))
	if base.B2i32(5 <= uint32(S-9))&base.B2i32(S != 32) == 0 {
		goto w
	}
	T = d + b + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	U = av + 16
	u = Fn11258(m, au, U, b-U)
	a = m.M
	if u == 0 {
		goto x
	}
	Fn11651(m, u)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(W)+12))
	Fn9598(m, u, T, az+W-b-d+15)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
y:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
g:
	X = O - 1
	if X != 0 {
		c = c + (ap<<1&8 ^ 24)
		O = X
		goto s
	}
	goto r
h:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aB&64 == 0 {
		goto z
	}
A:
	Fn9596(m, l1, k)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto g
t:
	b = Q
	goto u
w:
	d = d + 1
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	V = v + 16
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Fn9583(m, l1, V, b-V, T, aw+v-b-d+15)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto y
z:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
	goto A
}
func Fn10317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, k, r, s, t, c, l, H, I, J, e, K, u, n, L int32
	var N, O, o, P, Q, v, R, w, S, T, U, V, W, f, X, Y int32
	var Z, aa, ab, x, ac, ad, b, i, ae, af, ag, ah, ai, y, z, aj int32
	var d, ak, al, am, A, an, B, ao, ap, C, aq, j, ar, as, at, D int32
	var g, au, av, aw, E, ax, ay, p, az, aA, q, F, aB, aC, aD, aE int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + G
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if k == 7 {
		goto i
	}
	if k == 10 {
		goto j
	}
	c = h
	l = k
k:
	if l != 8 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	n = l0 + u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	switch L {
	case 0:
		goto m
	default:
		o = n
	case 10:
		goto n
	}
g:
	Fn10293(m, e, 0, o, l1, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	v = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	Fn11600(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	return aE + 56
c:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(ae) < 2 {
		goto h
	}
	af = Fn11286(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ah&64 != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ai - 1
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = l0 + y
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if aj != 0 {
		j = z
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ak&64 != 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = am
p:
	Fn10105(m, A, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	B = 25638056
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ao&64 != 0 {
		j = B
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		j = B
		goto e
	}
	Fn11322(m, d)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
i:
	b = h
	goto d
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	s = r + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if t == 7 {
		b = s
		goto d
	}
	c = s
	l = t
	goto k
q:
	if uint32(l) <= 2 {
		goto r
	}
	Fn10294(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto c
l:
	if l != 6 {
		goto q
	}
	Fn10303(m)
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
n:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	o = O + 8
	goto g
m:
	Fn10105(m, u, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 25638056
	goto g
r:
	if k != 10 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if S == 0 {
		goto f
	}
	T = Fn10102(m, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+W)+8)) = 0
	goto b
f:
	f = Fn11261(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if Y != 2 {
		b = c
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	x = ab - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = c
		goto d
	}
	Fn11322(m, f)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if as == 10 {
		goto s
	}
	D = j
t:
	g = Fn11308(m, ar, D)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if g == 0 {
		goto u
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if aw != 0 {
		goto v
	}
w:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + aA
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if F&65280 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aB + 1
	goto b
o:
	A = y
	goto p
s:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	D = at + 8
	goto t
u:
	Fn10094(m)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
v:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ax + 1
	goto w
}
func Fn10366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, k, s, t, P, l, i, u, v, w, x, f, c, Q int32
	var y, R, S, T, U, z, d, A, V, W, b, X, Y, Z, aa, ab int32
	var B, ac, ad, g, e, ae, af, j, C, D, ag, ah, h, ai, aj, ak int32
	var al, am, n, an, ao, o, E, ap, aq, ar, p, as, F, at, G, au int32
	var av, aw, ax, q, ay, H, az, I, aA, aB, aC, aD, aE, r, aF, J int32
	var aG, K, aH, aI, aJ, aK int32
	_ = ak
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + O
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if s == 12 {
		goto k
	}
	l = s
	i = k
l:
	u = l & 255
	if u != 7 {
		goto m
	}
	f = i
n:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(Q) < 2 {
		goto o
	}
	y = Fn11286(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if S&64 != 0 {
		g = y
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = T - 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	g = U
c:
	e = Fn11308(m, g, 25638056)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e == 0 {
		goto p
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if C&6 != 0 {
		goto q
	}
	switch C - 1 {
	case 0:
		goto r
	default:
		h = 0
	case 7:
		goto s
	}
d:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai<<2)+uint32(_consts[72])))
	ak = m.T0[aj].(func(*base.Module, int32, int32, int32) int32)(m, e, e, h)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if am == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + ao
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if E&65280 == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ap + 1
g:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aq&6 == 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+9)))
	if as == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	at = *(*int32)(unsafe.Add(a, uint32(F)))
	G = at - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn11804(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
b:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = l0 + aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+9)))
	if aF == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aG - 1
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if K != 0 {
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn11804(m, aH)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = m.G0
	m.G0 = aK + 32
	return aJ + 56
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	l = P
	i = t
	goto l
e:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aw&6 == 0 {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q)+9)))
	if ay == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	I = az - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
f:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aC == 0 {
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aD)+8)) = 1
	goto b
i:
	A = z & 255
	if A == 8 {
		goto t
	}
	if uint32(A) <= 2 {
		goto u
	}
	Fn10362(m, d, 0, l1, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto e
m:
	if u != 10 {
		z = l
		d = i
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = v + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if x != 7 {
		z = x
		d = w
		goto i
	}
	f = w
	goto n
o:
	g = c
	goto c
a:
	return 0
t:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn10361(m, V, 0, l1, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
u:
	b = Fn11261(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 775
	if Y != 2 {
		g = b
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	B = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		g = b
		goto c
	}
	Fn11322(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
p:
	Fn10094(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto e
q:
	h = l0 + j
	goto d
s:
	D = l0 + j
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ag != 0 {
		h = D
		goto d
	}
	Fn10105(m, j, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = 25638056
	goto d
r:
	h = j
	goto d
}
func Fn10368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, L, h, n, u, v, w, f, d, N, x, O, P, Q, R int32
	var c, o, S, y, T, z, U, V, W, b, X, Y, Z, aa, ab, A int32
	var ac, ad, ae, g, af, i, ag, j, B, C, ah, ai, e, aj, p, D int32
	var ak, al, k, am, an, ao, ap, l, aq, q, ar, as, r, E, at, au int32
	var av, s, aw, F, ax, G, ay, az, aA, aB, t, aC, H, aD, I, aE int32
	var aF, aG, aH, aI, aJ int32
	_ = ao
	J = m.G0
	m.G0 = J - 32
	K = m.G0
	if K < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if n != 7 {
		goto k
	}
	f = h
l:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(N) < 2 {
		goto m
	}
	x = Fn11286(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if P&64 != 0 {
		g = x
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Q - 1
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	g = R
c:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = Fn10363(m, g, af, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if B&6 != 0 {
		goto n
	}
	switch B - 1 {
	case 0:
		goto o
	default:
		e = 0
	case 7:
		goto p
	}
d:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if aj != 10 {
		k = i
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	D = p + 8
	ak = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if ak == 0 {
		k = D
		goto g
	}
	Fn10354(m, p, e, l1, l0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	l = D
q:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aq == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + as
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if E&65280 == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = at + 1
h:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if au&6 == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	s = l0 + av
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aw == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ax - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
b:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	aJ = m.G0
	m.G0 = aJ + 32
	return aI + 56
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if aA&6 == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	t = l0 + aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if aC == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aD - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aE)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
f:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aG == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aH)+8)) = 1
	goto b
i:
	if o == 8 {
		goto r
	}
	if uint32(o) <= 2 {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10362(m, c, ad, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto e
k:
	if n != 10 {
		c = h
		o = n
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	v = u + 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if w != 7 {
		c = v
		o = w
		goto i
	}
	f = v
	goto l
m:
	g = d
	goto c
a:
	return 0
r:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if T == 1 {
		goto t
	}
	z = 0
u:
	Fn10361(m, S, y+z, l1, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
t:
	z = 16
	goto u
s:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V == 0 {
		goto v
	}
w:
	b = Fn11261(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	if Y != 2 {
		g = b
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 1
	Fn11872(m, 8192, 8910350, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		g = b
		goto c
	}
	Fn11322(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto e
v:
	Fn10099(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto w
n:
	e = l0 + j
	goto d
p:
	C = l0 + j
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ah != 0 {
		e = C
		goto d
	}
	Fn10105(m, j, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	e = 25638056
	goto d
o:
	e = j
	goto d
g:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[72])))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, k, k, e)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	l = k
	goto q
}
func Fn10381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, H, c, I, J, g, h, v, w, K, L, b, i, x, y, N int32
	var z, k, O, P, Q, R, l, S, T, U, n, d, V, W, j, X int32
	var Y, Z, aa, o, A, ab, ac, e, p, ad, ae, af, ag, ah, ai, f int32
	var aj, q, ak, al, r, B, am, an, ao, ap, C, aq, ar, as, s, at int32
	var D, au, E, av, aw, ax, t, ay, F, az, G, aA, aB, aC int32
	_ = ah
	u = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + J
	h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if v&6 != 0 {
		goto j
	}
	switch v - 1 {
	case 0:
		goto k
	default:
		b = u
	case 7:
		goto l
	}
d:
	i = l0 + I
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if x != 8 {
		goto m
	}
	z = g
n:
	k = *(*int32)(unsafe.Add(a, uint32(z)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if O != 6 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	n = P
	d = 0
p:
	V = *(*int32)(unsafe.Add(a, uint32(k)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V)+36))
	j = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, k, n, 2, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if j != 0 {
		goto q
	}
	Fn10374(m, k, n, c, b, l1, l0)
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
	C = ap - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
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
	s = l0 + as
	at = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if at == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(D)))
	E = au - 1
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	if E != 0 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11804(m, av)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = l0 + ax
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if ay == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	G = az - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	Fn11804(m, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
g:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return aC + 56
j:
	b = l0 + h
	goto d
l:
	w = l0 + h
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if K != 0 {
		b = w
		goto d
	}
	Fn10105(m, h, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = 25638056
	goto d
k:
	b = h
	goto d
a:
	return 0
o:
	l = Fn11650(m, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if l != 0 {
		n = l
		d = l
		goto p
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if T&6 == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 0
	goto b
f:
	Fn10322(m, g, i, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
r:
	Fn10099(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto f
m:
	switch x {
	case 0:
		goto r
	default:
		goto f
	case 10:
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if N != 8 {
		goto f
	}
	z = y + 8
	goto n
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	switch Y - 10 {
	case 0:
		goto s
	default:
		e = j
	case 5:
		goto t
	}
u:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if ad&33554431 == 0 {
		goto h
	}
	Fn10373(m, p, e, b, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = e
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if aj == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = l0 + al
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if B&65280 == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	goto c
s:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	A = o + 8
	ab = *(*int32)(unsafe.Add(a, uint32(o)+24))
	if ab == 0 {
		e = A
		goto u
	}
	Fn10354(m, o, b, l1, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = A
	goto i
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+aa)+8)) = 1
	goto c
h:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(af<<2)+uint32(_consts[72])))
	ah = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, e, e, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	f = e
	goto i
}
func Fn10405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, G, b, i, H, I, s, J, f, l, K, L, n, N, O, P int32
	var g, Q, R, j, S, T, U, V, W, t, o, X, Y, u, Z, v int32
	var w, x, aa, ab, c, ac, ad, ae, af, ag, ah, ai, aj, h, ak, al int32
	var y, am, p, z, an, ao, d, ap, q, aq, ar, r, A, as, e, at int32
	var B, au, C, av, D, aw, E, F, ax int32
	var ay, az int64
	k = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if H == 6 {
		goto j
	}
	s = Fn11655(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = s
	l = s
k:
	K = *(*int32)(unsafe.Add(a, uint32(i)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+36))
	n = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l, 1, b+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if W != 15 {
		t = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if f == 0 {
		goto e
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if X&64 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	u = Y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto e
	}
	Fn9443(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if v != 12 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if ac&1 == 0 {
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if ad == 10 {
		goto g
	}
	ae = Fn10385(m, c, l2, b+12, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = ae
c:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+27)))
	if ap == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	r = l4 + ar
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if A&65280 == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto d
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	B = at - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C == 26 {
		goto o
	}
	E = e
	F = C
p:
	if F&-1008 != 0 {
		goto d
	}
	Fn11215(m, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
d:
	m.G0 = b + 48
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	goto b
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
	l = I
	goto k
a:
	return
l:
	O = *(*int32)(unsafe.Add(a, uint32(i)+20))
	P = *(*int32)(unsafe.Add(a, uint32(O)+20))
	g = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l, 1, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if g == b+16 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, _consts[65]))
	if V == 0 {
		t = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15
	goto b
q:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if R != 10 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if S != 1 {
		goto b
	}
	ay = *(*int64)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(g))) = ay
	Fn9486(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
m:
	w = 25638056
	if v == 15 {
		d = w
		goto c
	}
	x = 0
	Fn11878(m, x, 8492228, x)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = w
	goto c
g:
	if o == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if ag&33554431 == 0 {
		goto i
	}
	ah = Fn10416(m, o, c, l2, b+12, l4)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	d = ah
	goto c
i:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if aj != 10 {
		goto r
	}
	if c == l2 {
		d = c
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	p = y
	z = am + 1
s:
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if an != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	d = c
	goto c
r:
	h = Fn9465(m)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 778
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = az
	p = h
	z = 2
	goto s
t:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	goto u
n:
	Fn11804(m, e)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto d
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if av&2 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	F = aw
	goto p
}
func Fn10541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, h, q, d, l, E, r, F, i, G, H, I, J, n, s, K int32
	var j, L, t, N, b, f, u, O, P, k, o, Q, R, S, T, U int32
	var v, V, W, X, Y, Z, g, aa, ab, w, ac, ad, ae, af, ag, x int32
	var ah, y, ai, aj, z, ak, al, am, an, ao, e, ap, aq, ar, as, at int32
	var A int32
	var au int64
	var c, B, p, C float64
	_, _ = an, ar
	D = m.G0
	h = D - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + q
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E&1 != 0 {
		goto h
	}
	if l == 0 {
		goto i
	}
	n = d
	s = l
j:
	if s&255 == 10 {
		goto k
	}
	j = n
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if L == 0 {
		b = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = N + 1
	b = j
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if u == 6 {
		z = f
		goto e
	}
	switch u - 1 {
	case 0:
		goto m
	case 1:
		e = 0
		goto b
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	default:
	case 8:
		goto q
	}
	Fn10548(m, f)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ag == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ah - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
c:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = at + 28
r:
	m.G0 = h + 16
	return A
h:
	switch l {
	case 0:
		goto s
	default:
	case 10:
		goto t
	}
u:
	i = Fn9465(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	au = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = au
	b = d
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	goto u
t:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	b = d
	goto d
a:
	return 0
i:
	Fn10105(m, q, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	n = 25638056
	s = J
	goto j
k:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	j = K + 8
	goto l
b:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+ap)))
	ar = Fn11310(m, aq, e, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto c
e:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(l0+ak)))
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	an = Fn11293(m, al, am, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto c
q:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	Fn11872(m, 2, 9243495, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	e = ae
	goto b
p:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(c)<<1) {
		goto v
	}
	if base.F64_lt(c, float64(-2.147483648e+09))|base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto w
	}
	g = base.I32_trunc_sat_f64_s(c)
f:
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		e = g
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		e = g
		goto b
	}
	if base.F64_eq(c, base.F64_convert_i32_s(g)) != 0 {
		e = g
		goto b
	}
	Fn11652(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = g
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o&65280 != 0 {
		goto x
	}
y:
	Fn11872(m, 8192, 8941596, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	T = *(*int32)(unsafe.Add(a, _consts[65]))
	if T == 0 {
		z = 25643204
		goto e
	}
	if o&65280 == 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	v = U - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
g:
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = X
	goto r
n:
	e = 1
	goto b
o:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	e = O
	goto b
x:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	goto y
v:
	Fn11653(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	g = 0
	goto f
w:
	Fn11653(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), B)), c)
	if base.F64_lt(p, float64(0)) != 0 {
		goto z
	}
	C = p
A:
	g = base.I32_trunc_sat_f64_u(C)
	goto f
z:
	C = base.F64_add(base.F64_ceil(p), B)
	goto A
}
func Fn10943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, G, H, I, J, K, L, e, p, N, O, P, c, q, Q, R int32
	var h, S, r, T, s, U, V, d, W, X, t, Y, i, Z, u, aa int32
	var v, ab, ac, f, j, ad, w, ae, af, k, ag, x, ah, y, ai, aj int32
	var z, A, B, ak, al, l, C, am, g, n, an, o, ao, ap, D, E int32
	var aq, ar, as, F int32
	var at, au int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if G&2 != 0 {
		goto e
	}
	Fn11805(m, b+56)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + L
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+5)))
	if O&16 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if p&255 == 10 {
		goto g
	}
	au = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = l0 + z
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if B == 0 {
		goto h
	}
	l = A
	C = B
i:
	if C&255 == 10 {
		goto j
	}
	g = l
k:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	if o&65280 != 0 {
		goto l
	}
	D = o
m:
	if D&255 != 4 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E <= aq {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ar != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
e:
	H = Fn10932(m, l0, l1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return H
	}
a:
	return 0
f:
	if p&255 == 12 {
		goto p
	}
	c = e
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if Q == 1 {
		goto r
	}
	if q&255 != 10 {
		goto s
	}
t:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = V
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 778
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
d:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Z == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	c = P
	goto q
s:
	d = Fn9465(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	t = d
	goto u
r:
	if q&255 == 10 {
		goto t
	}
	Fn11872(m, 8, 8871852, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if r&65280 == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = T + 1
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	if w&65280 != 0 {
		goto v
	}
w:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = l0 + af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if ag == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ah - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
v:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ae + 1
	goto w
h:
	Fn10105(m, z, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	l = 25638056
	C = al
	goto i
j:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	g = am + 8
	goto k
l:
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	D = ap
	goto m
n:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = l0 + as
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1
	goto o
}
func Fn11054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ac, d, ad, ae, k, C, af, ag, ah, ai, D, E, aj, b, F, ak int32
	var al, s, t, am, G, u, H, l, n, an, I, ao, ap, J, v, K int32
	var w, o, aq, ar, as, at, au, x, av, aw, ax, ay, az, aA, L, c int32
	var p, aB, N, aC, aD, aE, O, P, Q, y, aF, z, aG, aH, e, R int32
	var aI, q, S, aJ, aK, T, aL, U, A, V, aM, aN, W, g, aO, h int32
	var aP, X, Y, aQ, aR, Z, aa, ab, B, aS, f, i, aT, j, aU, r int32
	_ = ak
	ac = m.G0
	d = ac - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	k = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if k == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = k + 88
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = *(*int32)(unsafe.Add(a, uint32(aj)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F == 0 {
		goto i
	}
	s = F
j:
	t = *(*int32)(unsafe.Add(a, uint32(E)+16))
	am = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = *(*int32)(unsafe.Add(a, uint32(t+(am|s)<<2)))
	if G == -1 {
		goto k
	}
	u = G + t
	H = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if H == b {
		w = u
		goto e
	}
	l = u
	n = H
l:
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != s {
		goto b
	}
	if n == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I != ao {
		goto b
	}
	ap = Fn28009(m, n+16, b+16, I)
	a = m.M
	if ap == 0 {
		w = l
		goto e
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if J == -1 {
		goto m
	}
	v = J + t
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if K != b {
		l = v
		n = K
		goto l
	}
	w = v
e:
	o = w
f:
	if o == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if av&4 != 0 {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(x)+36))
	if L == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(L+D<<2)))
	if c == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	N = p + aB + 3
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD != 1 {
		goto p
	}
	Q = N
q:
	y = Q << 4
	aF = *(*int32)(unsafe.Add(a, _consts[74]))
	z = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(aF-z) < uint32(y) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = z + y
	e = z
	R = 776
s:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aI != 2 {
		j = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	S = q & 1
	if S != 0 {
		goto t
	}
	T = q
u:
	if T != 0 {
		goto v
	}
	Fn10117(m, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	A = U
	V = U & 1
w:
	if V != 0 {
		goto x
	}
	W = A
y:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = W
	j = e
c:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	r = l1 + 28
d:
	m.G0 = d + 32
	return r
h:
	C = 0
	Fn11878(m, C, 8462955, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ag&6 != 0 {
		goto z
	}
A:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = ai
	goto d
a:
	return 0
z:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+ah)+8)) = 0
	goto A
i:
	ak = Fn11774(m, b)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = al
	goto j
k:
	o = 0
	goto f
m:
	o = 0
	goto f
n:
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	Fn11878(m, 0, 9033221, d)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if as&6 != 0 {
		goto B
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = au
	goto d
B:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
	goto C
o:
	aw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	Fn11878(m, 0, 9033180, d+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ay&6 != 0 {
		goto D
	}
E:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = aA
	goto d
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+az)+8)) = 0
	goto E
g:
	g = Fn11578(m, x, D, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+44))
	X = h + aP + 3
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aQ != 1 {
		goto F
	}
	ab = X
G:
	B = ab << 4
	aS = *(*int32)(unsafe.Add(a, _consts[74]))
	f = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(aS-f) < uint32(B) {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = f + B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Y
	j = f
	goto c
p:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+60))
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(O) < uint32(p) {
		goto I
	}
	P = p
J:
	Q = aE + N - P
	goto q
I:
	P = O
	goto J
r:
	aG = Fn10060(m, y)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	e = aG
	R = 262920
	goto s
t:
	aJ = *(*int32)(unsafe.Add(a, _consts[76]))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+q)))
	T = aK
	goto u
v:
	A = q
	V = S
	goto w
x:
	aM = *(*int32)(unsafe.Add(a, _consts[76]))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+A)))
	W = aN
	goto y
F:
	aR = *(*int32)(unsafe.Add(a, uint32(g)+60))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(Z) < uint32(h) {
		goto K
	}
	aa = h
L:
	ab = aR + X - aa
	goto G
K:
	aa = Z
	goto L
H:
	i = Fn10060(m, B)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 262920
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	j = i
	goto c
}
func Fn11177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, j, d, k, l, L, N, n, o, O, z, P, Q, A, R, B int32
	var S, T, U, V, C, W, c, u, X, D, Y, Z, E, aa, F, ab int32
	var ac, ad, ae, f, g, af, ag, ah, b, p, q, ai, e, aj, ak, v int32
	var al, am, an, ao, G, ap, h, i, aq, ar, r, w, as, H, at, au int32
	var I, av, aw, ax, s, ay, az, t, x, aA, J, aB, aC, y int32
	_, _ = P, Y
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = l0 + K
	d = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if L&4 != 0 {
		goto f
	}
	if uint32(d) < uint32(l) {
		goto g
	}
h:
	Y = 25493620
	Z = *(*int32)(unsafe.Add(a, _consts[77]))
	E = Z - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = E
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if E == 0 {
		goto i
	}
j:
	F = l1 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ab != 1 {
		y = F
		goto d
	}
	ac = Fn10127(m, l0, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return ac
d:
	return y
c:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if aj == 0 {
		s = e
		goto e
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if ak == 10 {
		goto k
	}
	h = e
l:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aq == 10 {
		goto m
	}
	r = b
n:
	w = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if H&65280 != 0 {
		goto o
	}
p:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	I = au - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I == 0 {
		goto q
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aw&-1008 != 0 {
		goto b
	}
	Fn11215(m, i)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
b:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = aC + 28
	goto d
f:
	if uint32(d) < uint32(l) {
		goto r
	}
s:
	P = 25493620
	Q = *(*int32)(unsafe.Add(a, _consts[77]))
	A = Q - 1
	*(*int32)(unsafe.Add(a, _consts[77])) = A
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if A == 0 {
		goto t
	}
u:
	B = l1 + R
	S = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if S != 1 {
		y = B
		goto d
	}
	T = Fn10127(m, l0, B)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return T
v:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = l0 + V
	*(*int32)(unsafe.Add(a, uint32(C))) = o
	b = n
	p = C
	q = 4
	goto c
r:
	N = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = N + d<<4
	o = d
w:
	O = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if O != 0 {
		goto v
	}
	z = o + 1
	if l != z {
		n = n + 16
		o = z
		goto w
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto u
a:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = u + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + ae
	g = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if g == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if ag&64 != 0 {
		b = c
		p = f
		q = 6
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	b = c
	p = f
	q = 262
	goto c
g:
	W = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = W + d*24
	u = d
z:
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if X != 0 {
		goto x
	}
	D = u + 1
	if l != D {
		c = c + 24
		u = D
		goto z
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[77])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
y:
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	b = c
	p = f
	q = 4
	goto c
e:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ay == 10 {
		goto A
	}
	t = b
B:
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	J = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	if J&65280 == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	al = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if al != 0 {
		goto C
	}
	G = v + 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if ap == 0 {
		s = G
		goto e
	}
	h = G
	goto l
C:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn10108(m, e, b, 8, int32(uint32(an)>>31))
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	r = ar + 8
	goto n
o:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	goto p
q:
	Fn11804(m, i)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	t = az + 8
	goto B
}
func Fn11307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, K, L, e, N, O, P, Q, R, b, S, T, U, V, W int32
	var X, Y, h, Z, aa, n, ab, ac, ad, c, ae, af, ag, ah, o, p int32
	var q, i, r, ai, aj, ak, al, s, t, u, f, am, v, an, ao, ap int32
	var w, x, aq, ar, as, at, y, z, A, B, C, j, D, E, F, G int32
	var H, au, av, aw, ax, I, J, g int32
	var d int64
	_, _, _, _ = K, O, Q, ak
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k&4 != 0 {
		goto g
	}
	if k&8 != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(ai) < uint32(aj) {
		goto b
	}
	ak = Fn11295(m, l0, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = s * 24
	f = t + u
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = (am | l1) << 2
	an = *(*int32)(unsafe.Add(a, uint32(t+v)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(ao+v))) = u
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if ap <= l1 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aq + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	I = as
	J = ar
	g = f
k:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	return g
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = l1 << 4
	A = y + z
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(B) < uint32(l1) {
		goto l
	}
d:
	G = 1
	H = l1 + G
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = au + G
	av = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ax
	I = aw
	J = av
	g = A
	goto k
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) < uint32(l) {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(e) {
		goto c
	}
	if uint32(e) <= uint32(int32(uint32(l1)>>1)) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(N) <= uint32(int32(uint32(e)>>1)) {
		goto e
	}
	O = Fn11267(m, l0, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
m:
	K = Fn11274(m, l0, 0)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto b
	}
a:
	return 0
e:
	if uint32(e) <= uint32(l) {
		goto n
	}
o:
	Q = Fn11274(m, l0, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e << 1
	goto o
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(l1) < uint32(b) {
		goto p
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ab&128 != 0 {
		goto q
	}
	if b == 8 {
		goto r
	}
	ag = Fn9490(m, b<<5)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	o = ag
s:
	p = 0
	q = p - b<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	i = b << 3
	r = o + i
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	if i == p {
		goto b
	}
	base.MemoryFill(m, r+q<<2, int32(255), i)
	goto b
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if S&128 != 0 {
		goto t
	}
	if b == 8 {
		goto u
	}
	X = Fn9490(m, b<<4|8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	h = X
f:
	Z = 20
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = h - aa<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(n-8))) = -1
	goto c
t:
	T = Fn9441(m, b<<4|8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	h = T
	goto f
u:
	V = Fn9474(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
	goto f
q:
	ac = Fn9441(m, b<<5)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	o = ac
	goto s
r:
	c = Fn9477(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -16
	af = 16
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(af)
	d = -1
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c - -64
	goto b
i:
	w = l1 + 1
	if w < l1 {
		goto v
	}
	x = w
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	goto j
v:
	x = 2147483647
	goto w
l:
	C = B << 4
	j = y + C + 8
	D = z - C
x:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	E = 16
	F = D - E
	if F != 0 {
		j = j + E
		D = F
		goto x
	}
	goto d
	goto d
}
func Fn11322(m *base.Module, l0 int32) {
	a := m.M
	var at, t, q, au, av, aw, ax, ay, u, az, v, g, aA, aB, l, w int32
	var n, x, aC, b, aD, y, aE, z, aF, A, aG, B, C, aH, D, E int32
	var o, F, aI, c, aJ, G, aK, H, aL, I, aM, J, K, aN, L, N int32
	var aO, h, O, aP, aQ, d, aR, P, aS, Q, aT, R, aU, S, T, aV int32
	var i, aW, aX, U, aY, V, W, aZ, j, X, a0, e, a1, Y, a2, Z int32
	var a3, aa, a4, ab, ac, a5, k, a6, a7, ad, a8, ae, af, a9, ba, bb int32
	var bc, ag, r, s, ah, ai, bd, aj, ak, p, be, al, am, an, ao, f int32
	var bf, ap, bg, aq, bh, ar, bi, as, bj int32
	_, _ = av, ax
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1024 <= uint32(at) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 17
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto m
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aZ&8 != 0 {
		goto i
	}
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn9443(m, a9+ba<<2)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
i:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bc != 0 {
		goto n
	}
o:
	Fn9487(m, l0)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	return
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t & 1023
	q = int32(uint32(t)>>10) & 1048575
	au = *(*int32)(unsafe.Add(a, _consts[79]))
	if 524288 <= uint32(au) {
		goto p
	}
	av = 25641976
	aw = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = q
	ax = 25641992
	ay = *(*int32)(unsafe.Add(a, _consts[81]))
	u = 1
	*(*int32)(unsafe.Add(a, _consts[81])) = ay - u
	az = *(*int32)(unsafe.Add(a, _consts[82]))
	v = 2
	*(*int32)(unsafe.Add(a, uint32(az+q<<(uint(v)%32)))) = aw<<(uint(v)%32) | u
q:
	goto l
p:
	Fn11218(m, l0, q)
	a = m.M
	goto q
r:
	j = l
	X = g * 24
s:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if a0 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = a1 - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = Y
	if Y == 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Z == 26 {
		goto u
	}
	ab = e
	ac = Z
v:
	if ac&-1008 != 0 {
		goto c
	}
	Fn11215(m, ab)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(j+20)))
	if k == 0 {
		goto h
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if a6&64 != 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = a7 - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = ad
	if ad != 0 {
		goto h
	}
	Fn9443(m, k)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
h:
	ae = 24
	af = X - ae
	if af != 0 {
		j = j + ae
		X = af
		goto s
	}
	goto b
m:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if aA != 1104 {
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w&4 != 0 {
		goto x
	}
	if w&16 != 0 {
		goto y
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == aO {
		goto r
	}
	h = l
	O = g * 24
z:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if aP == 0 {
		goto d
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if aQ == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aR - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P == 0 {
		goto A
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q == 26 {
		goto B
	}
	S = d
	T = Q
C:
	if T&-1008 != 0 {
		goto e
	}
	Fn11215(m, S)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(h+20)))
	if i == 0 {
		goto d
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if aW&64 != 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	U = aX - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	if U != 0 {
		goto d
	}
	Fn9443(m, i)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
d:
	V = 24
	W = O - V
	if W != 0 {
		h = h + V
		O = W
		goto z
	}
	goto b
w:
	Fn11320(m, l0)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		goto i
	}
a:
	return
x:
	n = l
	x = g << 4
D:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	if aC == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	y = aD - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y == 0 {
		goto E
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 26 {
		goto F
	}
	B = b
	C = z
G:
	if C&-1008 != 0 {
		goto f
	}
	Fn11215(m, B)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
f:
	D = 16
	E = x - D
	if E != 0 {
		n = n + D
		x = E
		goto D
	}
	goto b
E:
	Fn11804(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	goto f
F:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aF&2 == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = A
	C = aG
	goto G
y:
	o = l
	F = g * 24
H:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(o+9))))
	if aI == 0 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	G = aJ - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G == 0 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if H == 26 {
		goto J
	}
	J = c
	K = H
K:
	if K&-1008 != 0 {
		goto g
	}
	Fn11215(m, J)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
g:
	L = 24
	N = F - L
	if N != 0 {
		o = o + L
		F = N
		goto H
	}
	goto b
I:
	Fn11804(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto g
J:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if aL&2 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = I
	K = aM
	goto K
A:
	Fn11804(m, d)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	goto e
B:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if aT&2 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = R
	T = aU
	goto C
t:
	Fn11804(m, e)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	goto c
u:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if a3&2 == 0 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = aa
	ac = a4
	goto v
n:
	ag = *(*int32)(unsafe.Add(a, _consts[83]))
	if ag == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, _consts[84]))
	s = 12
	ah = ag * s
	ai = ah - s
	bd = base.I32_div_u_s(ai, s)
	aj = (bd + 1) & 3
	if aj != 0 {
		goto L
	}
	ao = r
M:
	if uint32(ai) < 36 {
		goto j
	}
	f = ao
N:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if l0 == bf {
		goto O
	}
P:
	ap = f + 12
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	if l0 == bg {
		goto Q
	}
R:
	aq = f + 24
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if l0 == bh {
		goto S
	}
T:
	ar = f + 36
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	if l0 == bi {
		goto U
	}
V:
	as = f + 48
	if as != r+ah {
		f = as
		goto N
	}
j:
	goto o
L:
	ak = aj * 12
	p = r
W:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == be {
		goto X
	}
Y:
	al = 12
	am = p + al
	an = ak - al
	if an != 0 {
		ak = an
		p = am
		goto W
	}
	ao = am
	goto M
X:
	*(*int32)(unsafe.Add(a, uint32(p))) = -1
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(ap))) = -1
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(aq))) = -1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(ar))) = -1
	goto V
}
func Fn11372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, d, q, g, i, r, s, G, H, t, u, v, I, J, w, K int32
	var x, L, N, O, P, j, k, l, n, f, Q, R, y, z, S, T int32
	var U, V, A, W, B, X, b, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, ak, o, h, al, am, an, ao, c, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, C, D, aA, p int32
	var aB, aC, aD, aE, E, aF, F, aG int64
	_, _ = ah, av
	e = m.G0
	d = e + -64
	m.G0 = d
	q = 24
	g = l1 + q
	i = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if (r^s)&262143 != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != H {
		goto f
	}
	f = 2
g:
	if l3&base.B2i32(f == 0) != 0 {
		goto c
	}
	if l4&base.B2i32(f == -1) != 0 {
		goto c
	}
	if f != 2 {
		p = f
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q&64 == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if z != 0 {
		goto h
	}
i:
	T = *(*int32)(unsafe.Add(a, uint32(y)+28))
	E = *(*int64)(unsafe.Add(a, uint32(T)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = E
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
	aF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aF
	A = Fn11360(m, U, e+-48, V, e+-56)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	B = 0
	if l3&base.B2i32(A == B)|l4&base.B2i32(A == -1) == B {
		goto b
	}
	X = m.G0
	b = X - 48
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	F = *(*int64)(unsafe.Add(a, uint32(aa)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	ac = Fn9853(m, b+24, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = Fn9858(m, ag, b+44, b+40, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if o&2 != 0 {
		goto j
	}
	if o&1 != 0 {
		goto k
	}
	if o&268435456 != 0 {
		goto l
	}
	h = 8514011
e:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	Fn11874(m, 64, 9245712, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d - -64
	return p
b:
	p = 2
	goto d
c:
	ao = m.G0
	c = ao - 48
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aG
	aq = Fn9853(m, c+32, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = Fn9858(m, au, c+44, c+40, 0)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = az
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	if l2 == 1 {
		goto m
	}
	C = 9294150
n:
	if l2 != 0 {
		goto o
	}
	D = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	Fn11874(m, 64, 9245663, c)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if l3 == 0 {
		p = 0
		goto d
	}
	goto c
f:
	t = 33554431
	u = 0
	if base.B2i32(r&t == u) == base.B2i32(s&t != u) {
		goto q
	}
	v = 2
	if l2 != v {
		goto r
	}
	x = v
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aE
	O = Fn11360(m, N, e+-32, L, e+-40)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = x
	k = O
t:
	l = 2
	if base.B2i32(j == l)&base.B2i32(k == l) != 0 {
		f = l
		goto g
	}
	n = 0
	f = n - base.B2i32(j != n)&base.B2i32(k != n)
	goto g
r:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aC
	w = Fn11360(m, J, e+-16, I, e+-24)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l2 == 1 {
		j = w
		k = 2
		goto t
	}
	x = w
	goto s
a:
	return 0
h:
	S = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if S != 0 {
		goto b
	}
	goto i
j:
	h = 8477100
	goto e
k:
	h = 8876096
	goto e
l:
	h = 8691348
	goto e
m:
	C = 9294164
	goto n
o:
	D = C
	goto p
}
func Fn11950(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, B, d, b, P, Q, C, R, l, S, c, T, g, n, D, U int32
	var V, u, f, E, W, X, o, v, Y, j, e, Z, F, w, aa, ab int32
	var ac, ad, h, k, x, ae, af, ag, i, ah, ai, aj, ak, al, am, an int32
	var ao, G, H, ap, aq, p, q, y, r, ar, I, J, as, s, z, K int32
	var A, t, L, at, N, au int32
	var av, aw int64
	O = m.G0
	B = 144
	d = O - B
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P + Q*100
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[85])))
	l = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[86])))
	base.MemoryFill(m, d, int32(0), B)
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = Fn9494(m, 1, S, l+13)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 0 {
		goto g
	}
h:
	g = l + c
	n = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if n != 0 {
		goto i
	}
	f = g
j:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(E)
	if uint32(f) <= uint32(c) {
		r = f
		goto d
	}
	W = Fn12073(m, c, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		goto k
	}
	o = f
	v = 0
l:
	if v != 0 {
		goto m
	}
n:
	j = f + 1 - o
	e = o - 1
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Z == 47 {
		goto p
	}
	F = 1
	if uint32(c) < uint32(e) {
		j = j + F
		e = e - F
		goto o
	}
p:
	w = Fn9501(m, e, j)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	if uint32(e) <= uint32(c) {
		p = e
		q = w
		y = j
		goto e
	}
	ac = Fn12073(m, c, d)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		o = e
		v = w
		goto l
	}
	h = e
	k = w
	x = j
q:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ae&64 == 0 {
		p = h
		q = k
		y = x
		goto e
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	if af != 47 {
		goto r
	}
	i = h
s:
	ah = int32(*(*uint16)(unsafe.Add(a, _consts[87])))
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(ah)
	av = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(i))) = av
	ai = Fn12073(m, c, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ak&128 == 0 {
		goto f
	}
	G = 9
	H = 23240396
t:
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if ap == 0 {
		goto c
	}
	p = i + G
	q = k
	y = x
e:
	if q == 0 {
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	r = p
d:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn28045(m, ar)
	a = m.M
	I = r - g
	J = Fn9501(m, g, I)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r - c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	base.MemoryCopy(m, b+216, d, int32(144))
	s = J
u:
	if s == 0 {
		goto b
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = z
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	A = s + K
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	if K == z {
		goto b
	}
	t = z
v:
	L = t + A
	at = int32(*(*uint8)(unsafe.Add(a, uint32(L-1))))
	if at != 46 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0 - t
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = L
b:
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(au)
	m.G0 = d + 144
	return 0
a:
	return 0
g:
	base.MemoryCopy(m, c, R, l)
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if U != 47 {
		goto x
	}
	u = g
y:
	if n != 0 {
		goto z
	}
A:
	f = u + n
	goto j
x:
	V = 47
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(V)
	u = g + 1
	goto y
z:
	base.MemoryCopy(m, u, D, n)
	goto A
k:
	h = f
	k = 0
	x = E
	goto q
m:
	Fn28045(m, v)
	a = m.M
	Y = 47
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Y)
	goto n
r:
	ag = 47
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ag)
	i = h + 1
	goto s
c:
	if k != 0 {
		goto B
	}
C:
	Fn28045(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	s = aq
	goto u
f:
	al = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(i)+7)) = al
	aw = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(i))) = aw
	am = Fn12073(m, c, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am != 0 {
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+25)))
	if ao&128 == 0 {
		goto c
	}
	G = 10
	H = 23240400
	goto t
B:
	Fn28045(m, k)
	a = m.M
	goto C
w:
	N = t - 1
	if uint32(s) < uint32(A+N) {
		t = N
		goto v
	}
	goto b
	goto b
}
func Fn11977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, K, z, c, j, L, Z, d, N, O, A, k, o, p, P int32
	var e, Q, aa, q, B, r, R, C, D, ab, ac, ad, ae, af, E, l int32
	var f, S, ag, s, F, t, g, T, ah, u, G, v, b, U, H, w int32
	var h, V, ai, x, I, y, J, aj, W, n, i int32
	X = *(*int32)(unsafe.Add(a, _consts[91]))
	Y = *(*int32)(unsafe.Add(a, _consts[92]))
	K = X - Y
	if uint32(K) < uint32(l1) {
		goto j
	}
	z = l1
k:
	c = *(*int32)(unsafe.Add(a, _consts[93]))
	j = 0
l:
	if uint32(j) < uint32(z) {
		goto m
	}
n:
	return j
j:
	z = K
	goto k
m:
	L = 0
	Z = m.G0
	d = Z - 272
	m.G0 = d
	N = 2147483647
	O = z - j
	if uint32(N) <= uint32(O) {
		goto o
	}
	A = O
p:
	if A <= 0 {
		i = L
		goto a
	}
	k = A
	o = L
	p = l0 + j
q:
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if P == 0 {
		goto r
	}
	l = P
s:
	if k <= l {
		goto t
	}
	g = 0
u:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = T
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = Fn12026(m, ah, g+p, l-g)
	a = m.M
	if T < u {
		goto v
	}
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	if u|G == 0 {
		goto w
	}
	if G == 27 {
		v = g
		goto d
	}
	if G != 0 {
		b = u
		goto b
	}
	v = g
d:
	if v != l {
		g = v
		goto u
	}
	b = l
b:
	if b < 0 {
		n = b
		goto c
	}
	if b == 0 {
		i = o
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = U - b
	H = b + o
	if U != b {
		i = H
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if w != 0 {
		goto x
	}
y:
	W = k - b
	if 0 < W {
		k = W
		o = H
		p = b + p
		goto q
	}
	i = H
a:
	m.G0 = d + 272
	if 0 < i {
		j = j + i
		goto l
	}
	goto n
o:
	A = N
	goto p
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	i = n
	goto a
c:
	goto z
r:
	e = 0
A:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = Q
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn12026(m, aa, d+264+e, 8-e)
	a = m.M
	if Q < q {
		goto B
	}
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	if q|B == 0 {
		goto C
	}
	if B == 27 {
		r = e
		goto e
	}
	if B != 0 {
		C = q
		goto f
	}
	r = e
e:
	R = 8
	if r != R {
		e = r
		goto A
	}
	C = R
f:
	D = 0
	if C != 8 {
		n = D
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d)+264)))
	if ab == 0 {
		n = D
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+265)))
	if ac != 5 {
		n = D
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+270)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+269)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+268)))
	E = ae | af<<8
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	if E == 0 {
		i = o
		goto a
	}
	l = E
	goto s
B:
	r = e + q
	goto e
C:
	C = e
	goto f
t:
	f = 0
D:
	S = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = S
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = Fn12026(m, ag, f+p, k-f)
	a = m.M
	if S < s {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	if s|F == 0 {
		goto F
	}
	if F == 27 {
		t = f
		goto g
	}
	if F != 0 {
		b = s
		goto b
	}
	t = f
g:
	if t != k {
		f = t
		goto D
	}
	b = k
	goto b
E:
	t = f + s
	goto g
F:
	b = f
	goto b
v:
	v = g + u
	goto d
w:
	b = g
	goto b
x:
	h = 0
G:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = V
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = Fn12026(m, ai, h+d, w-h)
	a = m.M
	if V < x {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	if x|I == 0 {
		goto I
	}
	if I == 27 {
		y = h
		goto h
	}
	if I != 0 {
		J = x
		goto i
	}
	y = h
h:
	if y != w {
		h = y
		goto G
	}
	J = w
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if J != aj {
		n = b
		goto c
	}
	goto y
H:
	y = h + x
	goto h
I:
	J = h
	goto i
}
func Fn12319(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, e, R, k, S, T, U, V, W, X, q, r, s, y, h, z int32
	var i, A, B, Y, Z, C, aa, t, ab, D, b, ac, u, d, l, n int32
	var ad, c, E, v, f, F, ae, G, af, ag, H, ah, ai, aj, w, x int32
	var I, g, J, ak, K, al, am, L, an, ao, ap, j, aq, N, o, ar int32
	var as, at, au, av, O, P, aw, ax, p int32
	_ = V
	Q = m.G0
	e = Q - 16
	m.G0 = e
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+362)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+52)))
	if S&64 != 0 {
		q = k
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+20))
	U = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if 249 < T-U {
		q = k
		goto g
	}
	V = Fn12398(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = X
g:
	r = *(*int32)(unsafe.Add(a, uint32(q)+16))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if uint32((s&223-65)&255) < 26 {
		goto h
	}
	if s == 95 {
		goto h
	}
	if s != 58 {
		goto i
	}
h:
	if R&8 != 0 {
		goto k
	}
	y = 50000
l:
	h = 1
m:
	z = h + r
	i = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if uint32((i-48)&255) < 10 {
		goto d
	}
	if uint32((i&223-65)&255) < 26 {
		goto d
	}
	A = i - 45
	if int32(1)<<(uint(A)%32)&8195 != 0 {
		goto n
	}
	B = 0
o:
	if B != 0 {
		goto d
	}
	if i == 95 {
		goto d
	}
	if i == 0 {
		goto i
	}
	if 0 <= base.I32_extend8_s(i) {
		goto p
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	b = Fn12402(m, l0, e+12)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	u = int32(uint32(D)>>17) & 1
	if u == 0 {
		goto q
	}
	switch b - 47 {
	case 0, 15:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto r
	default:
	}
	if b == 32 {
		goto c
	}
r:
	if b <= 255 {
		goto s
	}
	n = 1
	ad = Fn12308(m, b, 23248868)
	a = m.M
	if ad != 0 {
		c = n
		goto a
	}
	if b == 12295 {
		c = n
		goto a
	}
	if uint32(b-19968) < 20902 {
		c = n
		goto a
	}
	if uint32(b-12321) < 9 {
		c = n
		goto a
	}
c:
	c = 0
a:
	E = c
t:
	if E == 0 {
		p = 0
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ae == 10 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ag + 1
v:
	if D&524288 != 0 {
		goto w
	}
	H = 50000
x:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v + F
	ah = Fn12402(m, l0, e+12)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = Fn12325(m, ah, u)
	a = m.M
	if aj != 0 {
		goto y
	}
	j = v
z:
	if H < j {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if o-ar < j {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if au != 10 {
		goto j
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(o-1))))
	if av != 13 {
		goto j
	}
	O = j ^ -1
C:
	P = Fn12225(m, at, O+o, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	if P != 0 {
		p = P
		goto e
	}
D:
	Fn12391(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
f:
	p = 0
e:
	m.G0 = e + 16
	return p
b:
	return 0
k:
	y = 10000000
	goto l
p:
	if uint32(y) < uint32(h) {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	C = Fn12225(m, Z, r, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = z
	ab = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = ab + h
	if C == 0 {
		goto D
	}
	p = C
	goto e
d:
	h = h + 1
	goto m
n:
	B = base.B2i32(uint32(A) <= 13)
	goto o
E:
	Fn12396(m, l0, 110, 8829492)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto f
q:
	switch b - 47 {
	case 0, 15:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto F
	default:
	}
	if b == 32 {
		goto c
	}
F:
	d = 1
	if uint32(b&-33-65) < 26 {
		c = d
		goto a
	}
	if b == 58 {
		c = d
		goto a
	}
	if b == 95 {
		c = d
		goto a
	}
	if uint32(b-65536) < 917504 {
		c = d
		goto a
	}
	if uint32(b-65008) < 526 {
		c = d
		goto a
	}
	if uint32(b-63744) < 1232 {
		c = d
		goto a
	}
	if uint32(b-12289) < 43007 {
		c = d
		goto a
	}
	if uint32(b-11264) < 1008 {
		c = d
		goto a
	}
	if uint32(b-8304) < 288 {
		c = d
		goto a
	}
	if b&-2 == 8204 {
		c = d
		goto a
	}
	if uint32(b-895) < 7297 {
		c = d
		goto a
	}
	if uint32(b-880) < 14 {
		c = d
		goto a
	}
	if uint32(b-248) < 520 {
		c = d
		goto a
	}
	if uint32(b-192) < 23 {
		c = d
		goto a
	}
	if 31 <= uint32(b-216) {
		goto c
	}
	c = d
	goto a
s:
	l = 1
	if uint32(b-192) < 23 {
		c = l
		goto a
	}
	if uint32(b&-33-65) < 26 {
		c = l
		goto a
	}
	if 247 < b {
		c = l
		goto a
	}
	if uint32(b-216) < 31 {
		c = l
		goto a
	}
	E = base.B2i32(b == 95) | base.B2i32(b == 58)
	goto t
u:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = G
	af = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = af + G
	goto v
w:
	H = 10000000
	goto x
y:
	w = v
G:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w <= x^2147483647 {
		goto H
	}
	I = 0
I:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ak == 10 {
		goto J
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = am + 1
K:
	L = w + I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x + J
	an = Fn12402(m, l0, e+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = Fn12325(m, an, u)
	a = m.M
	if ap != 0 {
		w = L
		goto G
	}
	j = L
	goto z
H:
	I = x
	goto I
J:
	K = 1
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	al = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = al + K
	goto K
A:
	Fn12396(m, l0, 110, 8829492)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto f
B:
	Fn12396(m, l0, 1, 8609806)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto f
j:
	O = 0 - j
	goto C
}
func Fn12538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, a2, c, w, Y, a3, Z, k, a4, q, aa, h, r, a5, ab, ac int32
	var x, y, a6, a7, ad, a8, ae, af, ag, ah, z, ai, A, B, a9, ba int32
	var aj, bb, ak, al, am, an, C, ao, D, E, bc, bd, ap, be, aq, ar int32
	var as, at, bf, bg, au, s, av, aw, ax, i, f, bh, bi, bj, bk, bl int32
	var ay, bm, az, g, bn, F, aA, G, H, aB, bo, aC, t, bp, u, aD int32
	var I, J, aE, bq, aF, v, aG, br, bs, bt, bu, bv, bw, l, bx, by int32
	var aH, bz, bA, bB, bC, bD, bE, bF, n, aI, K, L, N, bG, aJ, aK int32
	var O, aL, aM, d, aN, P, Q, R, bH, aO, aP, S, aQ, aR, aS, T int32
	var U, V, bI, aT, aU, W, aV, aW, o, aX, j, X, aY, aZ, bJ, bK int32
	var bL, bM, a0, a1, bN, e, b int32
	p = 0
	a2 = m.G0
	c = a2 - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	w = 1
	if l2 == p {
		b = w
		goto a
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = Y
	if l0|l1 == Y {
		b = w
		goto a
	}
	if l1 != 0 {
		goto o
	}
p:
	if l0 != 0 {
		k = l0
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Z != 0 {
		k = Z
		goto h
	}
	aw = 0
	ax = 1
q:
	i = l1
	f = p
r:
	bh = *(*int32)(unsafe.Add(a, uint32(i)+4))
	switch bh - 1 {
	case 0:
		goto s
	default:
		o = f
	case 16:
		goto t
	}
e:
	aX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if aX != 0 {
		i = aX
		f = o
		goto r
	}
	j = o
u:
	if ax != 0 {
		e = j
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(aw)+72))
	if X == 0 {
		e = j
		goto c
	}
	if j != 0 {
		goto v
	}
	a0 = X
w:
	a1 = Fn12689(m, a0)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto b
	}
	if a1 != 0 {
		e = a1
		goto c
	}
	b = -1
a:
	m.G0 = c + 16
	return b
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if a3 == 18 {
		b = w
		goto a
	}
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	b = 0
	goto a
v:
	aZ = Fn12580(m, j, X, c+8)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[bK].(func(*base.Module, int32))(m, j)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto b
	}
	if aZ != 0 {
		b = aZ
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = bM
	goto c
x:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if aY != 0 {
		a0 = aY
		goto w
	}
	e = p
	goto c
h:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if a4 == 13 {
		goto y
	}
	if l1 == 0 {
		goto x
	}
	aw = k
	ax = 0
	goto q
y:
	q = 0
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aa == q {
		b = q
		goto a
	}
	h = aa
z:
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if r == 0 {
		b = q
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a5 != 1 {
		s = 24
		goto d
	}
	ab = 12
	ac = 8709582
	if r != ac {
		goto A
	}
B:
	ag = 0
C:
	ah = ag
D:
	if ah == 0 {
		s = ab
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ai = 8949749
	if z != ai {
		goto E
	}
F:
	am = 0
G:
	an = am
H:
	if an == 0 {
		s = ab
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ao = 8802520
	if C != ao {
		goto I
	}
J:
	as = 0
K:
	at = as
L:
	if at != 0 {
		s = 24
		goto d
	}
	bf = Fn12536(m, h, 8771711, 0, c+12)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	if bf < 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au != 0 {
		e = au
		goto c
	}
	b = 1
	goto a
N:
	b = q
	goto a
d:
	av = *(*int32)(unsafe.Add(a, uint32(s+h)))
	if av != 0 {
		h = av
		goto z
	}
	goto N
A:
	if r == 0 {
		goto O
	}
	x = r
	y = ac
P:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[95]))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[95]))))
	ae = a7 - a8
	if ae != 0 {
		ag = ae
		goto C
	}
	af = 1
	if ad != 0 {
		x = x + af
		y = y + af
		goto P
	}
	goto B
O:
	ah = -1
	goto D
E:
	if z == 0 {
		goto Q
	}
	A = z
	B = ai
R:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+uint32(_consts[95]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[95]))))
	ak = ba - bb
	if ak != 0 {
		am = ak
		goto G
	}
	al = 1
	if aj != 0 {
		A = A + al
		B = B + al
		goto R
	}
	goto F
Q:
	an = -1
	goto H
I:
	if C == 0 {
		goto S
	}
	D = C
	E = ao
T:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[95]))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[95]))))
	aq = bd - be
	if aq != 0 {
		as = aq
		goto K
	}
	ar = 1
	if ap != 0 {
		D = D + ar
		E = E + ar
		goto T
	}
	goto J
S:
	at = -1
	goto L
b:
	return 0
M:
	b = -1
	goto a
s:
	az = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if az == 0 {
		o = f
		goto e
	}
	g = az
U:
	bn = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if bn == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = 8802520
	if F == aA {
		goto V
	}
	if F == 0 {
		goto W
	}
	G = F
	H = aA
X:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aB != bo {
		goto Y
	}
	aC = 1
	if aB != 0 {
		G = G + aC
		H = H + aC
		goto X
	}
	t = 1
f:
	if t == 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g)+36))
	u = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if u == 8874834 {
		goto j
	}
	aD = 8874834
	if u == aD {
		goto Z
	}
	if u == 0 {
		goto aa
	}
	I = u
	J = aD
ab:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aE != bq {
		goto ac
	}
	aF = 1
	if aE != 0 {
		I = I + aF
		J = J + aF
		goto ab
	}
	v = 1
g:
	if v != 0 {
		goto j
	}
i:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if aG != 0 {
		g = aG
		goto U
	}
	o = f
	goto e
t:
	bi = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if bi == 0 {
		j = f
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[bj].(func(*base.Module, int32))(m, f)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i)+64))
	ay = Fn12689(m, bl)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	if ay != 0 {
		e = ay
		goto c
	}
	b = -1
	goto a
ad:
	br = *(*int32)(unsafe.Add(a, uint32(g)+4))
	switch br - 2 {
	case 0:
		goto ae
	default:
	case 14:
		goto af
	}
ag:
	bx = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[bx].(func(*base.Module, int32))(m, f)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto b
	}
	b = -1
	goto a
j:
	goto ad
V:
	t = 1
	goto f
W:
	t = 0
	goto f
Y:
	t = 0
	goto f
Z:
	v = 1
	goto g
aa:
	v = 0
	goto g
ac:
	v = 0
	goto g
ah:
	if f != 0 {
		goto ai
	}
	n = l
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	aI = 9215595
	if n == aI {
		goto k
	}
	if n == 0 {
		goto ak
	}
	K = n
	L = aI
	N = 6
al:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aK = bG - aJ
	if aK != 0 {
		aL = aK
		goto am
	}
	if N == 0 {
		goto k
	}
	O = 1
	if aJ != 0 {
		K = K + O
		L = L + O
		N = N - O
		goto al
	}
k:
	aL = 0
am:
	aM = aL
an:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aM == 0 {
		e = d
		goto c
	}
	aN = 9215603
	if d == aN {
		goto l
	}
	if d == 0 {
		goto ao
	}
	P = d
	Q = aN
	R = 5
ap:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aP = bH - aO
	if aP != 0 {
		aQ = aP
		goto aq
	}
	if R == 0 {
		goto l
	}
	S = 1
	if aO != 0 {
		P = P + S
		Q = Q + S
		R = R - S
		goto ap
	}
l:
	aQ = 0
aq:
	aR = aQ
ar:
	if aR == 0 {
		e = d
		goto c
	}
	aS = 9158790
	if d == aS {
		goto m
	}
	if d == 0 {
		goto as
	}
	T = d
	U = aS
	V = 3
at:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	aU = bI - aT
	if aU != 0 {
		aV = aU
		goto au
	}
	if V == 0 {
		goto m
	}
	W = 1
	if aT != 0 {
		T = T + W
		U = U + W
		V = V - W
		goto at
	}
m:
	aV = 0
au:
	aW = aV
av:
	if aW == 0 {
		e = d
		goto c
	}
	o = d
	goto e
n:
	if l != 0 {
		goto ah
	}
	goto ag
af:
	bu = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bv = Fn12689(m, bu)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto b
	}
	l = bv
	goto n
ae:
	bs = Fn12523(m, g)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto b
	}
	l = bs
	goto n
ai:
	aH = Fn12580(m, f, l, c+8)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[bB].(func(*base.Module, int32))(m, bA)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, _consts[94]))
	m.T0[bD].(func(*base.Module, int32))(m, l)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto b
	}
	if aH != 0 {
		b = aH
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = bF
	goto aj
ak:
	aM = -1
	goto an
ao:
	aR = -1
	goto ar
as:
	aW = -1
	goto av
}
func Fn12599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, H, d, e, f, I, J, K, L, N, O, n, o, p, q, g int32
	var h, r, s, t, u, v, w, P, Q, R, S, x, T, U, V, y int32
	var W, X, z, Y, i, A, j, Z, aa, ab, b, B, ac, C, ad, k int32
	var D, l, ae, af, ag, c, E, ah, F, ai, aj, ak, al, am, an, ao int32
	var ap, aq int32
	_, _ = Q, U
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto e
	}
	if l2 == 0 {
		goto a
	}
	d = Fn28022(m, l0)
	a = m.M
	e = l1 - d
	if e <= 49 {
		goto f
	}
	if l3 != 0 {
		goto g
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch N - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	case 3:
		goto l
	default:
	}
b:
	F = Fn28022(m, l0)
	a = m.M
	if uint32(l1-F) < 3 {
		goto a
	}
	if l3 != 0 {
		goto m
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch aj - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
a:
	aq = m.G0
	m.G0 = aq + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e < 5 {
		goto a
	}
	f = l0 + d
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f-1))))
	if I == 46 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	goto a
g:
	L = 40
	*(*uint16)(unsafe.Add(a, uint32(l0+d))) = uint16(L)
	goto h
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	Fn12599(m, l0, l1, C, base.B2i32(uint32(ad-3) < 2))
	a = m.M
	k = Fn28022(m, l0)
	a = m.M
	D = l1 - k
	if D <= 49 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+k))) = 2128928
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E != 3 {
		goto s
	}
t:
	Fn12599(m, l0, l1, c, 1)
	a = m.M
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Fn12599(m, l0, l1, z, base.B2i32(uint32(Y-3) < 2))
	a = m.M
	i = Fn28022(m, l0)
	a = m.M
	A = l1 - i
	if A <= 49 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+i))) = 2108448
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 4 {
		goto v
	}
w:
	Fn12599(m, l0, l1, b, 1)
	a = m.M
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto x
	}
	o = Fn28022(m, n)
	a = m.M
	p = 0
	if p < o {
		goto y
	}
	q = p
z:
	g = q
A:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h != 0 {
		goto B
	}
	v = g
C:
	if v+10 <= e {
		goto D
	}
	V = Fn28022(m, l0)
	a = m.M
	y = V + l0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(y)+4)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	goto a
i:
	O = Fn28022(m, l0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(O+l0))) = 18388512781062179
	goto b
x:
	g = 0
	goto A
y:
	q = o
	goto z
B:
	if h == 0 {
		goto E
	}
	r = Fn28022(m, h)
	a = m.M
	s = 0
	if s < r {
		goto F
	}
	t = s
G:
	u = t
H:
	v = u + g + 1
	goto C
E:
	u = 0
	goto H
F:
	t = r
	goto G
D:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if w != 0 {
		goto I
	}
J:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto b
	}
	T = Fn28022(m, l0)
	a = m.M
	U = Fn28016(m, T+l0, x)
	a = m.M
	goto b
I:
	P = Fn28022(m, l0)
	a = m.M
	Q = Fn28016(m, P+l0, w)
	a = m.M
	R = Fn28022(m, l0)
	a = m.M
	S = 58
	*(*uint16)(unsafe.Add(a, uint32(R+l0))) = uint16(S)
	goto J
u:
	if A < 5 {
		goto a
	}
	j = l0 + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if Z == 46 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	goto a
c:
	Fn12599(m, l0, l1, b, 0)
	a = m.M
	goto b
v:
	if B == 2 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ac == 1 {
		goto c
	}
	goto w
r:
	if D < 5 {
		goto a
	}
	l = l0 + k
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l-1))))
	if ae == 46 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	goto a
d:
	Fn12599(m, l0, l1, c, 0)
	a = m.M
	goto b
s:
	if E == 2 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah == 1 {
		goto d
	}
	goto t
m:
	ai = 41
	*(*uint16)(unsafe.Add(a, uint32(l0+F))) = uint16(ai)
	goto n
q:
	ao = Fn28022(m, l0)
	a = m.M
	ap = 43
	*(*uint16)(unsafe.Add(a, uint32(ao+l0))) = uint16(ap)
	goto a
p:
	am = Fn28022(m, l0)
	a = m.M
	an = 42
	*(*uint16)(unsafe.Add(a, uint32(am+l0))) = uint16(an)
	goto a
o:
	ak = Fn28022(m, l0)
	a = m.M
	al = 63
	*(*uint16)(unsafe.Add(a, uint32(ak+l0))) = uint16(al)
	goto a
}
func Fn12855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, d, v, N, w, x, b, O, P, j, Q, y, R, z, A, c int32
	var S, T, k, U, f, V, B, e, C, W, X, Y, Z, aa, D, E int32
	var g, ab, F, q, ac, ad, r, ae, l, af, ag, G, s, h, ah, ai int32
	var H, i, aj, I, t, ak, al, u, am, n, an, ao, J, K, ap, o int32
	var aq, p, ar int32
	L = m.G0
	d = L - 32
	m.G0 = d
	if l1 == 0 {
		goto d
	}
	if l3 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if 0 < f {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f < g {
		goto h
	}
	if g <= 0 {
		goto i
	}
	if 107374182 < uint32(g) {
		goto j
	}
	F = 1
	q = int32(uint32(g+F)>>(uint(F)%32)) + g
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ad = *(*int32)(unsafe.Add(a, _consts[98]))
	r = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, ac, q*20)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = r
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	G = r
	s = ag
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = s + 1
	h = G + s*20
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l4
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if H < i {
		goto n
	}
	if i <= 0 {
		goto o
	}
	if 536870911 < uint32(i) {
		goto p
	}
	I = 1
	t = int32(uint32(i+I)>>(uint(I)%32)) + i
q:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	al = *(*int32)(unsafe.Add(a, _consts[98]))
	u = m.T0[al].(func(*base.Module, int32, int32) int32)(m, ak, t<<2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if u == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = u
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	J = u
	K = ao
s:
	*(*int32)(unsafe.Add(a, uint32(J+K<<2))) = ai
	ap = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = ap + 1
a:
	m.G0 = d + 32
	return
d:
	v = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 9082278
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	b = 0
	O = Fn12280(m, b, b, b, b, b, 14, v, 3, b, x, w, b, N-w, 9314194, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if 0 <= O {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	j = 0
	Fn12269(m, j, j, j, 14, j)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		goto a
	}
b:
	return
e:
	y = 1450
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 9082228
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	c = 0
	S = Fn12280(m, c, c, c, c, c, 14, y, 3, c, A, z, c, R-z, 9314194, d+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if 0 <= S {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	k = 0
	Fn12269(m, k, k, k, 14, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
f:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	B = 20
	e = V + f*B - B
	C = f + 1
t:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if W != l2 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if X != Y {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if Z != l4 {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aa == l5 {
		goto a
	}
c:
	D = 1
	E = C - D
	if uint32(D) < uint32(E) {
		e = e - 20
		C = E
		goto t
	}
	goto g
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	p = 0
	Fn12269(m, p, p, p, 14, p)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	o = 0
	Fn12269(m, o, o, o, 14, o)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	goto a
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	G = ab
	s = f
	goto m
i:
	q = 8
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	l = 0
	Fn12269(m, l, l, l, 14, l)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	J = aj
	K = H
	goto s
o:
	t = 8
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	n = 0
	Fn12269(m, n, n, n, 14, n)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn13065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, n, o, p, q, r, s, b, t, g, f, h, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, i, Q, j, R, k, l, S, T, U, e int32
	_ = T
	d = 0
	if l0 == d {
		e = d
		goto a
	}
	if l1 == 0 {
		e = d
		goto a
	}
	if l2 == 0 {
		e = d
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if n != -554844497 {
		e = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if p != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if q != 0 {
		e = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r != 0 {
		e = d
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, _consts[99]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 152)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if b == 0 {
		e = d
		goto a
	}
	g = 0
	base.MemoryFill(m, b+12, g, int32(136))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(b))) = -599541215
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	f = b + 20
	if c == g {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 0 {
		goto f
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if z != 0 {
		goto p
	}
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		goto r
	}
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if B != 0 {
		goto t
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if C != 0 {
		goto v
	}
w:
	D = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if D != 0 {
		goto x
	}
y:
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E != 0 {
		goto z
	}
A:
	F = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if F != 0 {
		goto B
	}
C:
	G = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if G != 0 {
		goto D
	}
E:
	H = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if H != 0 {
		goto F
	}
G:
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if I != 0 {
		goto H
	}
I:
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if J != 0 {
		goto J
	}
K:
	K = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if K != 0 {
		goto L
	}
M:
	L = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if L != 0 {
		goto N
	}
O:
	N = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if N != 0 {
		goto P
	}
Q:
	O = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if O != 0 {
		goto R
	}
S:
	P = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if P != 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8933
	i = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if i != 0 {
		goto V
	}
d:
	j = 8933
W:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8935
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8936
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 8937
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8938
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = R
	l = b
X:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	S = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = S | 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	T = Fn13058(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	e = b
a:
	return e
c:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 8907
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 8908
	h = 8909
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 8910
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 8911
	k = l0
	l = l0
	goto X
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = 8912
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8913
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 8914
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8915
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8916
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8917
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8918
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8919
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8920
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8921
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 8922
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8923
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8924
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8925
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8926
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 8927
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 8928
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 8929
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 8930
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 8931
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 8932
	goto U
V:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if i != Q {
		j = 8934
		goto W
	}
	goto d
	goto d
}
func Fn13475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, R, v, e, S, w, T, j, U, V, b, W, X, Y, x, Z int32
	var f, aa, ab, ac, k, ad, ae, af, ag, y, ah, z, A, ai, aj, ak int32
	var B, al, c, l, am, an, ao, n, ap, aq, ar, C, as, at, au, av int32
	var o, aw, ax, ay, D, az, E, p, aA, aB, aC, aD, q, r, aE, aF int32
	var s, F, aG, aH, aI, aJ, G, aK, aL, aM, aN, aO, H, aP, I, aQ int32
	var aR, J, K, aS, aT, aU, L, aV, N, O, g, aW, aX, aY, P, aZ int32
	var Q, a0, a1, a2, t, a3, h, a4, a5, i, a6, u int32
	_, _ = aK, aQ
	d = 0
	if l1 != 0 {
		goto m
	}
	if l2 != 0 {
		goto f
	}
	return 0
b:
	return u
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	w = *(*int32)(unsafe.Add(a, uint32(S)+64))
	if w == 0 {
		goto n
	}
	j = w
o:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+672))
	b = Fn16990(m, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto p
	}
	if l1 != 0 {
		goto q
	}
	z = 0
	A = Fn16993(m, b, j, z, z)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if A != 0 {
		goto r
	}
s:
	if A != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8976676, 467, 8717104)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	B = 0
	Fn15028(m, 20, 524299, B, B)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	i = d
c:
	Fn16992(m, b)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	u = i
	goto b
m:
	if l1 == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = R
u:
	if l2 != 0 {
		u = d
		goto b
	}
	if v == 0 {
		u = d
		goto b
	}
	goto f
t:
	v = -1
	goto u
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	j = T
	goto o
a:
	return 0
p:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8976676, 455, 8717104)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 20, 524299, x, x)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = 0
	if l0 == l {
		n = l
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	if am != 0 {
		n = l
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+80))
	n = ao
h:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+1784))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn17013(m, ar, aq&196608)
	a = m.M
	C = -1
	as = Fn16111(m, 25698384, 9058)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as == 0 {
		o = C
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[100]))
	if au == 0 {
		o = C
		goto i
	}
	av = *(*int32)(unsafe.Add(a, _consts[101]))
	o = av
i:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = Fn15878(m, b+128, o, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax == 0 {
		i = d
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+964))
	if D == 0 {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	E = az
w:
	if 0 < E {
		goto x
	}
y:
	p = 0
	if l0 == p {
		q = p
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA != 0 {
		q = p
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+116))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	q = int32(uint32(aD)>>3) & 1
j:
	if q != 0 {
		goto d
	}
	r = 0
	if l0 == r {
		s = r
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		s = r
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	s = aF
k:
	if s < 772 {
		goto d
	}
	F = 0
	aG = Fn13537(m, l0, 127, F, F)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if aG != 1 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+2128))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if aJ != 0 {
		goto z
	}
	G = 8596512
A:
	aK = Fn17002(m, b, G)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	if c == 0 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I | 1
	aQ = Fn17010(m, c, aM)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
C:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+1956))
	if J != 0 {
		goto D
	}
E:
	K = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if K != 0 {
		goto F
	}
	L = Fn16978(m, b)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	N = 0
	if N < L {
		goto G
	}
	O = N
H:
	g = O
I:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+1992)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+1988))
	Fn16595(m, aX)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1988)) = P
	if l1 == P {
		h = g
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aZ == 0 {
		h = g
		goto e
	}
	Q = Fn16987(m, b)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1988)) = Q
	if Q != 0 {
		h = g
		goto e
	}
	Fn15026(m)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	Fn15027(m, 8976676, 542, 8717104)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	t = 0
	Fn15028(m, 20, 524299, t, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	h = t
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	Fn17015(m, a4, c)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	i = h
	goto c
q:
	f = 0
	if l1 == f {
		k = f
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aa <= f {
		k = f
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+0)))
	k = ac
l:
	ad = Fn16993(m, b, j, k, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		goto g
	}
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8976676, 462, 8717104)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	y = 0
	Fn15028(m, 20, 524299, y, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	i = d
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l2
	goto s
v:
	E = -1
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l0 + 960
	goto y
z:
	G = 8469605
	goto A
B:
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8981416, 500, 9197586)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 11, 786690, H, H)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	goto E
F:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+120))
	aT = m.T0[K].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	g = aT
	goto I
G:
	O = L
	goto H
}
func Fn13662(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, ai, aj, ak, al, b, am, d, e, o, x, P, an, ao, ap, aq int32
	var ar, Q, y, as, at, z, au, av, R, aw, ax, S, ay, az, p, q int32
	var D, r, aA, aB, T, aC, aD, c, aE, f, g, U, aF, V, aG, W int32
	var aH, aI, X, aJ, aK, aL, A, h, i, s, B, Y, aM, E, t, F int32
	var G, Z, j, aa, u, ab, ac, aN, aO, k, l, v, C, ad, aP, H int32
	var w, I, J, ae, n, af int32
	var K, aQ, ag, ah, L, aR, aS, aT, N, aU, aV, aW int64
	O = *(*int32)(unsafe.Add(a, uint32(l1)+800))
	*(*int32)(unsafe.Add(a, uint32(l1)+800)) = O + 1
	if O <= 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj == 1) == 0 {
		goto q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = Fn15803(m, al, l1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if b == 0 {
		goto k
	}
	if l1 == b {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+796))
	if d == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if e == 0 {
		goto l
	}
	o = l0 + 32
	x = l0 + 36
	if x == d {
		goto r
	}
	if o == e {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = e
	an = *(*int32)(unsafe.Add(a, uint32(b)+792))
	*(*int32)(unsafe.Add(a, uint32(an)+796)) = d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+788)) = 0
l:
	Fn13655(m, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	y = 0
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if as&4 != 0 {
		goto t
	}
u:
	if y == 0 {
		goto v
	}
	Fn13655(m, y)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
w:
	return
x:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+796))
	if k == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	if l == 0 {
		goto n
	}
	v = l0 + 32
	C = l0 + 36
	if C == k {
		goto y
	}
	if l == v {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = l
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	*(*int32)(unsafe.Add(a, uint32(aP)+796)) = k
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+788)) = 0
n:
	H = l0 + 32
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		goto A
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+704))
	aU = *(*int64)(unsafe.Add(a, uint32(w)+704))
	if uint64(aU) <= uint64(N) {
		goto B
	}
	I = l0 + 36
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = *(*int64)(unsafe.Add(a, uint32(J)+704))
	if uint64(N) < uint64(aV) {
		goto C
	}
	ae = w
D:
	n = *(*int32)(unsafe.Add(a, uint32(ae)+796))
	if n == I {
		goto E
	}
	aW = *(*int64)(unsafe.Add(a, uint32(n)+704))
	if uint64(N) < uint64(aW) {
		ae = n
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = n
	af = *(*int32)(unsafe.Add(a, uint32(n)+792))
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = af
	*(*int32)(unsafe.Add(a, uint32(af)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(n)+792)) = l1
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
e:
	goto w
b:
	return
q:
	Fn13655(m, l1)
	a = m.M
	ak = m.ExcPending
	if ak == 0 {
		return
	}
a:
	return
k:
	if b != 0 {
		y = b
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = Fn15805(m, ap, l1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto F
	}
	Q = l1
G:
	y = Q
	goto m
r:
	if o != e {
		*(*int32)(unsafe.Add(a, uint32(e)+796)) = x
		*(*int32)(unsafe.Add(a, uint32(x))) = e
		goto c
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = P
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(d)+792)) = o
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	goto c
F:
	Q = 0
	goto G
t:
	K = Fn16118(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+696)) = K
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)+688))
	ag = K + aQ
	if uint64(ag) < uint64(K) {
		goto H
	}
	ah = ag
I:
	*(*int64)(unsafe.Add(a, uint32(l1)+704)) = ah
	goto u
H:
	ah = -1
	goto I
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+796))
	if h == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	if i == 0 {
		goto o
	}
	s = l0 + 32
	B = l0 + 36
	if B == h {
		goto J
	}
	if i == s {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = i
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+792))
	*(*int32)(unsafe.Add(a, uint32(aM)+796)) = h
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+788)) = 0
o:
	E = l0 + 32
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if t == 0 {
		goto L
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+704))
	aR = *(*int64)(unsafe.Add(a, uint32(t)+704))
	if uint64(aR) <= uint64(L) {
		goto M
	}
	F = l0 + 36
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = *(*int64)(unsafe.Add(a, uint32(G)+704))
	if uint64(L) < uint64(aS) {
		goto N
	}
	Z = t
O:
	j = *(*int32)(unsafe.Add(a, uint32(Z)+796))
	if j == F {
		goto P
	}
	aT = *(*int64)(unsafe.Add(a, uint32(j)+704))
	if uint64(L) < uint64(aT) {
		Z = j
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = j
	aa = *(*int32)(unsafe.Add(a, uint32(j)+792))
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(j)+792)) = l1
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
h:
	if A == 0 {
		goto b
	}
	u = A
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+796))
	*(*int32)(unsafe.Add(a, uint32(u)+796)) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if ac != 0 {
		goto R
	}
S:
	Fn13655(m, u)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	if ab != 0 {
		u = ab
		goto Q
	}
	goto b
i:
	A = D
	goto f
T:
	*(*int32)(unsafe.Add(a, uint32(r)+664)) = 1
	goto i
v:
	z = 0
	au = Fn13565(m, l0, 43, z, z)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au <= 0 {
		goto x
	}
	R = 0
	aw = Fn13565(m, l0, 20, R, R)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	S = 0
	ay = Fn13565(m, l0, 43, S, S)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if aw < ay {
		A = z
		goto f
	}
	p = l0 + 32
	q = l0 + 36
	D = z
U:
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+584))
	if aA == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = Fn15805(m, aB, r)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if T == 0 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = Fn15804(m, aD, T)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+796))
	if f == 0 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+792))
	if g == 0 {
		goto p
	}
	if f == q {
		goto V
	}
	if p == g {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f)+792)) = g
	aF = *(*int32)(unsafe.Add(a, uint32(c)+792))
	*(*int32)(unsafe.Add(a, uint32(aF)+796)) = f
j:
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+788)) = 0
p:
	V = 1
	*(*int32)(unsafe.Add(a, uint32(r)+664)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = aG + V
	*(*int32)(unsafe.Add(a, uint32(c)+796)) = D
	W = 0
	aH = Fn13565(m, l0, 20, W, W)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	X = 0
	aJ = Fn13565(m, l0, 43, X, X)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	if aJ <= aH {
		D = c
		goto U
	}
	A = c
	goto f
V:
	if p != g {
		*(*int32)(unsafe.Add(a, uint32(g)+796)) = q
		*(*int32)(unsafe.Add(a, uint32(q))) = g
		goto j
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = U
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	goto j
W:
	*(*int32)(unsafe.Add(a, uint32(f)+792)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	goto j
J:
	if i != s {
		*(*int32)(unsafe.Add(a, uint32(i)+796)) = B
		*(*int32)(unsafe.Add(a, uint32(B))) = i
		goto g
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(h)+792)) = s
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	goto g
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto h
M:
	*(*int32)(unsafe.Add(a, uint32(t)+792)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = t
	*(*int32)(unsafe.Add(a, uint32(E))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(G)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = G
	*(*int32)(unsafe.Add(a, uint32(F))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto h
R:
	m.T0[ac].(func(*base.Module, int32, int32))(m, l0, u)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	goto S
y:
	if l != v {
		*(*int32)(unsafe.Add(a, uint32(l)+796)) = C
		*(*int32)(unsafe.Add(a, uint32(C))) = l
		goto d
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	*(*int32)(unsafe.Add(a, uint32(v))) = ad
	goto d
z:
	*(*int32)(unsafe.Add(a, uint32(k)+792)) = v
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = w
	*(*int32)(unsafe.Add(a, uint32(H))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(J)+796)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+792)) = J
	*(*int32)(unsafe.Add(a, uint32(I))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+796)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+788)) = l0
	goto e
}
func Fn13801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, p, i, c, O, P, u, v, j, Q, R, S, k, l, w, x int32
	var y, z, A, b, T, U, V, W, q, X, Y, Z, r, B, aa, C int32
	var h, d, D, E, F, n, G, ab, ac, H, I, ad, ae, af, ag, J int32
	var ah, ai, aj, f, ak, al, am, an, ao, ap, aq, ar, s, K, as, L int32
	var e, o, at, au, N, g int32
	_ = ad
	t = -1
	if l1 == 0 {
		g = t
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	i = p&7 ^ 3
	c = *(*int32)(unsafe.Add(a, uint32(l0)+1008))
	if l3 != 0 {
		goto g
	}
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = i
	u = i
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = 0
	v = u + p
	*(*int32)(unsafe.Add(a, uint32(l0)+2444)) = v
	j = v
j:
	if j == 0 {
		goto k
	}
	k = p + i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	if l4 != 1 {
		goto c
	}
	if j == k {
		goto c
	}
	w = c + l
	if w != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = i + l
	*(*int32)(unsafe.Add(a, uint32(l0)+2444)) = k
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x != 0 {
		goto n
	}
	b = l1
o:
	if uint32(b) <= uint32(c) {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	q = V - W
	if uint32(q) < uint32(b) {
		goto q
	}
	if uint32(b) < uint32(l2) {
		goto r
	}
	r = b
s:
	if uint32(r) < uint32(q) {
		goto t
	}
	B = q
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+2464))
	if aa|x != 0 {
		goto v
	}
	C = b
w:
	h = b
	d = c
x:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if D != 0 {
		goto y
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[11])) = E
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F == E {
		goto z
	}
	n = F
A:
	G = Fn14306(m, n, d+(k+l), C-d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 < G {
		goto B
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if ac&8 != 0 {
		goto C
	}
	af = Fn14315(m, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		goto D
	}
	J = -2
E:
	f = J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = d
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ak&16 == 0 {
		g = f
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if al != 0 {
		g = f
		goto b
	}
	if l != 0-d {
		g = f
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if am&2 != 0 {
		goto F
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	Fn15908(m, aq, 8980751, 284)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2444)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+992)) = 0
	return f
b:
	return g
g:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+2444))
	j = O
	goto j
h:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	u = P
	goto i
k:
	Fn15026(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn15027(m, 8980751, 332, 8689945)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return -2
	}
a:
	return 0
l:
	base.MemoryCopy(m, k, j, w)
	goto m
n:
	if c != 0 {
		goto H
	}
	y = l3
I:
	if y != 0 {
		g = t
		goto b
	}
	if uint32(l1) < uint32(c) {
		goto J
	}
	z = c
K:
	if c != 0 {
		goto L
	}
	A = l1
M:
	b = A
	goto o
H:
	y = 0
	goto I
J:
	z = l1
	goto K
L:
	A = z
	goto M
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = N
	g = 1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = c - b
	T = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = T + b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = U + b
	N = b
	goto e
q:
	Fn15026(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15027(m, 8980751, 378, 8689945)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return -2
r:
	r = l2
	goto s
t:
	B = r
	goto u
v:
	C = B
	goto w
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+1008)) = o - e
	at = *(*int32)(unsafe.Add(a, uint32(l0)+1004))
	*(*int32)(unsafe.Add(a, uint32(l0)+1004)) = at + e
	au = *(*int32)(unsafe.Add(a, uint32(l0)+2448))
	*(*int32)(unsafe.Add(a, uint32(l0)+2448)) = au + e
	N = e
	goto e
f:
	if uint32(o) < uint32(e) {
		h = e
		d = o
		goto x
	}
	goto N
B:
	s = G + d
	if uint32(h) < uint32(s) {
		goto O
	}
	K = s
P:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if as != 0 {
		goto Q
	}
	L = h
R:
	e = L
	o = s
	goto f
z:
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8980751, 427, 8689945)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 211)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	f = -2
	goto d
y:
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	n = D
	goto A
C:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if I == H {
		f = H
		goto d
	}
	ad = Fn14297(m, I)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	e = h
	o = d
	goto f
D:
	J = -3
	goto E
F:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+992))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+1000))
	Fn15911(m, an, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto G
O:
	K = h
	goto P
Q:
	L = K
	goto R
}
func Fn14071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, n, f, g, o, p, q, r, s, h, t, u, v, w, x int32
	var b, y, i, j, z, A, B, C, d, D, E, c, F, G, H, I int32
	var k, J int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+116))
	n = *(*int32)(unsafe.Add(a, uint32(l)+40))
	f = n & 8
	if f != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g < 772 {
		goto d
	}
	if g == 65536 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch o - 1 {
	case 0:
		goto j
	default:
	case 29, 30:
		goto k
	case 32:
		goto l
	case 39, 52:
		goto e
	case 49:
		goto m
	}
a:
	Fn15026(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto f
	}
	Fn15027(m, 8979249, 326, 8649687)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto f
	}
	k = 0
	Fn13998(m, l0, 10, 244, k, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto f
	}
	return 0
d:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch y {
	case 0, 1, 23:
		goto n
	default:
	case 29:
		goto o
	case 30:
		goto p
	case 32:
		goto q
	case 33:
		goto r
	case 34:
		goto s
	case 35:
		goto t
	case 40:
		goto u
	}
c:
	if l1 != 257 {
		goto a
	}
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 3
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	if l0 == d {
		c = d
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != 0 {
		c = d
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = E
g:
	F = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = F & -16
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G | 9
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = b
	return 1
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if v == 11 {
		goto a
	}
	if l1 != 11 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2616))
	if w != 4 {
		goto h
	}
	b = 30
	goto b
l:
	if l1 != 20 {
		goto a
	}
	b = 36
	goto b
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	t = *(*int32)(unsafe.Add(a, uint32(h)+668))
	if t != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+672))
	if u != 0 {
		goto i
	}
	if l1 != 20 {
		goto a
	}
	b = 36
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	if s != 0 {
		goto v
	}
	if l1 != 20 {
		goto a
	}
	b = 36
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+1856))
	if p == 1 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2232))
	if q != 2 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if r&32 != 0 {
		goto e
	}
	if l1 != 5 {
		goto a
	}
	b = 53
	goto b
w:
	if l1 != 1 {
		goto a
	}
	b = 22
	goto b
v:
	if l1 != 11 {
		goto a
	}
	b = 30
	goto b
i:
	if l1 != 15 {
		goto a
	}
	b = 33
	goto b
h:
	if l1 != 24 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+225)))
	if x&32 != 0 {
		goto a
	}
	b = 48
	goto b
u:
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 35
	return 1
s:
	if l1 != 20 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 36
	return 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+904))
	if C != 0 {
		goto x
	}
	if l1 != 20 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 36
	return 1
r:
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 35
	return 1
q:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	z = *(*int32)(unsafe.Add(a, uint32(j)+668))
	if z == 0 {
		goto y
	}
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if B == 0 {
		goto A
	}
B:
	if l1 != 257 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 35
	return 1
p:
	if l1 != 16 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 32
	return 1
o:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	if l1 == 16 {
		goto C
	}
	if l1 != 11 {
		goto c
	}
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 30
	return 1
n:
	if l1 != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 22
	return 1
C:
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 32
	return 1
A:
	if l1 != 15 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 33
	return 1
y:
	A = *(*int32)(unsafe.Add(a, uint32(j)+672))
	if A == 0 {
		goto B
	}
	goto z
x:
	if l1 != 67 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 34
	return 1
f:
	return 0
}
func Fn14738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, e, h, z, dV, dW, bu, dX, c, N, O, dY, dZ, s, t, f int32
	var ax, bv, ay, bw, A, B, bx, by, az, bz, bA, aA, bB, bC, bD, bE int32
	var bF, P, d0, bG, aB, bH, aC, bI, aD, bJ, bK, bL, bM, bN, Q, bO int32
	var d1, R, bP, bQ, aE, aF, S, bR, bS, d2, T, bT, bU, d3, U, bV int32
	var bW, bX, bY, C, bZ, d4, V, b0, aG, aH, W, b1, b2, d5, X, b3 int32
	var b4, d6, Y, b5, b6, b7, k, b8, d7, d8, d9, aI, ea, d, b9, Z int32
	var aa, eb, ec, u, v, g, aJ, ca, aK, cb, D, E, cc, cd, aL, ce int32
	var cf, aM, cg, ch, ci, cj, ck, ab, ed, cl, aN, cm, aO, cn, aP, co int32
	var cp, cq, cr, cs, ac, ct, ee, ad, cu, cv, aQ, aR, ae, cw, cx, ef int32
	var af, cy, cz, eg, ag, cA, cB, cC, cD, F, cE, eh, ah, cF, aS, aT int32
	var ai, cG, cH, ei, aj, cI, cJ, ej, ak, cK, cL, cM, l, aU, cN, ek int32
	var el, em, en, i, eo, ep, eq, er, es, et, eu, b, cO, cP, cQ, cR int32
	var cS, aV, n, o, p, cT, aW, cU, cV, cW, cX, al, cY, aX, cZ, aY int32
	var c0, aZ, c1, a0, c2, a1, c3, G, a2, a3, a4, a5, q, c4, c5, c6 int32
	var c7, c8, c9, a6, da, am, an, ao, a7, db, dc, dd, de, a8, df, dg int32
	var dh, di, dj, a9, dk, ba, w, x, y, dl, H, bb, bc, bd, be, bf int32
	var bg, I, J, dm, ap, bh, dn, do, K, aq, ar, as, at, bi, bj, dp int32
	var dq, dr, bk, bl, ds, ev, ew, j, ex, ey, ez, eA, eB, eC, eD, dt int32
	var eE, au, bm, eF, du, bn, L, bo int32
	var eG, dv, eH, dw, dx, eI, r, dy, eJ, dz, dA, eK, dB, eL, dC, dD int64
	var eM, dE, dF, eN, dG, eO, dH, eP, bp, dI, eQ, eR, dJ, eS, eT, av int64
	var dK, eU, eV, dL, eW, eX, dM, bq, dN, eY, eZ, dO, br, dP, e0, e1 int64
	var dQ, e2, e3, aw, dR, e4, e5, dS, e6, e7, dT, dU, bs int64
	_ = dW
	bt = m.G0
	e = bt + -64
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.B2i32(dV != 0) == 0 {
		goto l
	}
m:
	d7 = Fn14451(m, l0, l1, 23369668, l3)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto c
	}
	L = d7
d:
	m.G0 = e - -64
	return L
n:
	d9 = 23369668
	aI = 0
	ea = m.G0
	d = ea - 16
	if l1 != 0 {
		goto o
	}
	b9 = aI
p:
	if b9 == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, _consts[102]))
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if eb&4 == 0 {
		goto r
	}
s:
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u < v {
		goto t
	}
	g = v
u:
	if g <= 0 {
		ac = aI
		goto v
	}
	aJ = aa
	ca = aI
	aK = Z
	cb = g
w:
	D = *(*int32)(unsafe.Add(a, uint32(aJ)))
	E = *(*int32)(unsafe.Add(a, uint32(aK)))
	cc = D ^ E
	cd = 31
	aL = (D - E ^ E | cc ^ D) >> (uint(cd) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aL
	ce = -1
	cf = aL ^ ce
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cf
	aM = (E ^ (D ^ (E - D) | cc)) >> (uint(cd) % 32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	cg = aM ^ ce
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cg
	ch = 1
	ci = cg&(aL|ca&cf) | aM&ch
	cj = 4
	ck = cb - ch
	if ck != 0 {
		aJ = aJ + cj
		ca = ci
		aK = aK + cj
		cb = ck
		goto w
	}
	ac = ci
v:
	if u <= v {
		F = ac
		goto e
	}
	ct = u - g
	if ct&1 != 0 {
		goto x
	}
	aQ = ac
	aR = g
y:
	if ct == 1 {
		F = aQ
		goto e
	}
	ae = aa + aR<<2
	cw = u - aR
	cx = aQ
z:
	ef = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ef != 0 {
		goto A
	}
	af = -1
B:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	cy = -1
	cz = af ^ cy
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cz
	eg = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if eg != 0 {
		goto C
	}
	ag = cy
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ag
	cA = ag ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cA
	cB = 1
	cC = cA&cB | ag&(cz&cB|cx&af)
	cD = cw - 2
	if cD != 0 {
		ae = ae + 8
		cw = cD
		cx = cC
		goto z
	}
	F = cC
e:
	if v <= u {
		l = F
		goto a
	}
	cE = v - g
	if cE&1 != 0 {
		goto E
	}
	aS = F
	aT = g
F:
	if cE == 1 {
		l = aS
		goto a
	}
	ai = Z + aT<<2
	cG = v - aT
	cH = aS
G:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ei != 0 {
		goto H
	}
	aj = -1
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aj
	cI = -1
	cJ = aj ^ cI
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cJ
	ej = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if ej != 0 {
		goto J
	}
	ak = cI
K:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	cK = ak ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cK
	cL = cK | ak&(cJ|cH&aj)
	cM = cG - 2
	if cM != 0 {
		ai = ai + 8
		cG = cM
		cH = cL
		goto G
	}
	l = cL
a:
	aU = l
L:
	if aU == 0 {
		goto M
	}
	if 0 < aU {
		goto N
	}
	if l0 != l1 {
		goto O
	}
	b = h
P:
	if 8 <= z {
		goto Q
	}
R:
	cP = 7
	if z <= cP {
		goto S
	}
	cQ = z
T:
	cR = cQ << 2
	cS = 56 - cR
	if cS == 0 {
		goto f
	}
	base.MemoryFill(m, cR+e+8, int32(0), cS)
f:
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(e)+52)))
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+36)))
	dw = dv + eH
	dx = eG - dw
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(dx)
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	r = 32
	dy = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+40)))
	dz = dy + eJ
	dA = eI + dx>>(uint(r)%64) - dz
	*(*uint32)(unsafe.Add(a, uint32(b)+4)) = uint32(dA)
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	dB = int64(*(*uint32)(unsafe.Add(a, uint32(e)+60)))
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(e)+44)))
	dC = dB + eL
	dD = eK + dA>>(uint(r)%64) - dC
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(dD)
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(e)+48)))
	dF = dw + eM + dD>>(uint(r)%64) - dE
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(dF)
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dG = eN + (dz - dv) + dF>>(uint(r)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(dG)
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dH = eO + (dC - dy) + dG>>(uint(r)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+20)) = uint32(dH)
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	bp = eP + (dE - dB) + dH>>(uint(r)%64)
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(bp)
	aV = base.I32_wrap_i64(int64(uint64(bp) >> (uint(r) % 64)))
	if 0 < aV {
		goto U
	}
	if 0 <= bp {
		bk = 1
		bl = 9623
		goto g
	}
	w = b
	x = b
	y = (aV^-1)*28 + 23369984
	dl = 7
	dI = 0
V:
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	dJ = eQ + (dI + eR)
	*(*uint32)(unsafe.Add(a, uint32(w))) = uint32(dJ)
	H = 4
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(y+H))))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(x+H))))
	av = 32
	dK = eS + eT + int64(uint64(dJ)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+H))) = uint32(dK)
	bb = 8
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(y+bb))))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(x+bb))))
	dL = eU + eV + int64(uint64(dK)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+bb))) = uint32(dL)
	bc = 12
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(y+bc))))
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(x+bc))))
	dM = eW + eX + int64(uint64(dL)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(w+bc))) = uint32(dM)
	bq = int64(uint64(dM) >> (uint(av) % 64))
	bd = 16
	be = w + bd
	bf = y + bd
	bg = x + bd
	I = dl - H
	if uint32(H) <= uint32(I) {
		w = be
		x = bg
		y = bf
		dl = I
		dI = bq
		goto V
	}
	if I == 0 {
		bs = bq
		goto h
	}
	dN = bq
	J = 0
	dm = I
W:
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(bf+J))))
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(bg+J))))
	dO = eY + (dN + eZ)
	*(*uint32)(unsafe.Add(a, uint32(be+J))) = uint32(dO)
	br = int64(uint64(dO) >> 32)
	ap = J + 4
	bh = dm - 1
	if bh != 0 {
		dN = br
		J = ap
		dm = bh
		goto W
	}
	if uint32(I) < 4 {
		bs = br
		goto h
	}
	dn = 0
	do = dn
	dP = br
	K = dn
X:
	aq = K + (be + ap)
	ar = K + (bf + ap)
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	as = K + (bg + ap)
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(as))))
	dQ = e0 + (dP + e1)
	*(*uint32)(unsafe.Add(a, uint32(aq))) = uint32(dQ)
	at = 4
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(ar+at))))
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(as+at))))
	aw = 32
	dR = e2 + (e3 + int64(uint64(dQ)>>(uint(aw)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aq+at))) = uint32(dR)
	bi = 8
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(ar+bi))))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(as+bi))))
	dS = e4 + (e5 + int64(uint64(dR)>>(uint(aw)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aq+bi))) = uint32(dS)
	bj = 12
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(ar+bj))))
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(as+bj))))
	dT = e6 + (e7 + int64(uint64(dS)>>(uint(aw)%64)))
	*(*uint32)(unsafe.Add(a, uint32(aq+bj))) = uint32(dT)
	dU = int64(uint64(dT) >> (uint(aw) % 64))
	dp = do + at
	if bh != dp {
		do = dp
		dP = dU
		K = K + 16
		goto X
	}
	bs = dU
h:
	dq = base.I32_wrap_i64(bs)
	if dq != 0 {
		goto Y
	}
	dr = 9624
Z:
	bk = dq
	bl = dr
g:
	if bk != 0 {
		goto aa
	}
	ds = e
ab:
	ev = m.T0[bl].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, b, 23369984, 7)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto c
	}
	if ev != 0 {
		goto ac
	}
	j = e
ad:
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eD
	dt = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dt
	eE = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = dt
	bm = eE + 28 - 4
ae:
	eF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if eF != 0 {
		bn = au
		goto af
	}
	du = 1
	if du < au {
		au = au - du
		bm = bm - 4
		goto ae
	}
	bn = 0
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn
	if bn == 0 {
		goto ag
	}
i:
	L = 1
	goto d
l:
	dW = 23369896
	bu = 0
	dX = m.G0
	c = dX - 16
	if l1 == 0 {
		goto ah
	}
	N = *(*int32)(unsafe.Add(a, _consts[105]))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if dY&4 == 0 {
		goto ai
	}
aj:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, _consts[106]))
	if s < t {
		goto ak
	}
	f = t
al:
	if f <= 0 {
		Q = bu
		goto am
	}
	ax = O
	bv = bu
	ay = N
	bw = f
an:
	A = *(*int32)(unsafe.Add(a, uint32(ax)))
	B = *(*int32)(unsafe.Add(a, uint32(ay)))
	bx = A ^ B
	by = 31
	az = (A - B ^ B | bx ^ A) >> (uint(by) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = az
	bz = -1
	bA = az ^ bz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	aA = (B ^ (A ^ (B - A) | bx)) >> (uint(by) % 32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aA
	bB = aA ^ bz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bB
	bC = 1
	bD = bB&(az|bv&bA) | aA&bC
	bE = 4
	bF = bw - bC
	if bF != 0 {
		ax = ax + bE
		bv = bD
		ay = ay + bE
		bw = bF
		goto an
	}
	Q = bD
am:
	if s <= t {
		C = Q
		goto j
	}
	bO = s - f
	if bO&1 != 0 {
		goto ao
	}
	aE = Q
	aF = f
ap:
	if bO == 1 {
		C = aE
		goto j
	}
	S = O + aF<<2
	bR = s - aF
	bS = aE
aq:
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d2 != 0 {
		goto ar
	}
	T = -1
as:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	bT = -1
	bU = T ^ bT
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
	d3 = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if d3 != 0 {
		goto at
	}
	U = bT
au:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	bV = U ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	bW = 1
	bX = bV&bW | U&(bU&bW|bS&T)
	bY = bR - 2
	if bY != 0 {
		S = S + 8
		bR = bY
		bS = bX
		goto aq
	}
	C = bX
j:
	if t <= s {
		k = C
		goto b
	}
	bZ = t - f
	if bZ&1 != 0 {
		goto av
	}
	aG = C
	aH = f
aw:
	if bZ == 1 {
		k = aG
		goto b
	}
	W = N + aH<<2
	b1 = t - aH
	b2 = aG
ax:
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d5 != 0 {
		goto ay
	}
	X = -1
az:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	b3 = -1
	b4 = X ^ b3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b4
	d6 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if d6 != 0 {
		goto aA
	}
	Y = b3
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	b5 = Y ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	b6 = b5 | Y&(b4|b2&X)
	b7 = b1 - 2
	if b7 != 0 {
		W = W + 8
		b1 = b7
		b2 = b6
		goto ax
	}
	k = b6
b:
	b8 = k
aC:
	if b8 < 0 {
		goto n
	}
	goto m
ah:
	b8 = 0 - base.B2i32(l1 == 0)
	goto aC
aD:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, _consts[106]))
	bG = P - d0
	if bG != 0 {
		k = bG
		goto b
	}
	aB = 0
	if P <= aB {
		k = aB
		goto b
	}
	bH = P<<2 - 4
	aC = bH + N
	bI = P + 1
	aD = O + bH
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(aD)))
	bK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bJ == bK {
		goto aF
	}
	if uint32(bK) < uint32(bJ) {
		goto aG
	}
	bN = -1
aH:
	k = bN
	goto b
ai:
	dZ = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if dZ&4 == 0 {
		goto aD
	}
	goto aj
ak:
	f = s
	goto al
aF:
	bL = 4
	bM = bI - 1
	if 2 <= bM {
		aC = aC - bL
		bI = bM
		aD = aD - bL
		goto aE
	}
	k = aB
	goto b
aG:
	bN = 1
	goto aH
ao:
	d1 = *(*int32)(unsafe.Add(a, uint32(O+f<<2)))
	if d1 != 0 {
		goto aI
	}
	R = -1
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = R
	bP = R ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	bQ = 1
	aE = bP&bQ | R&Q
	aF = f + bQ
	goto ap
aI:
	R = 0
	goto aJ
ar:
	T = 0
	goto as
at:
	U = 0
	goto au
av:
	d4 = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	if d4 != 0 {
		goto aK
	}
	V = -1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	b0 = V ^ -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b0
	aG = b0 | V&C
	aH = f + 1
	goto aw
aK:
	V = 0
	goto aL
ay:
	X = 0
	goto az
aA:
	Y = 0
	goto aB
c:
	return 0
o:
	b9 = d9
	goto p
q:
	aU = base.B2i32(l1 == 0) - 0
	goto L
aM:
	ab = *(*int32)(unsafe.Add(a, _consts[104]))
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cl = ab - ed
	if cl != 0 {
		l = cl
		goto a
	}
	aN = 0
	if ab <= aN {
		l = aN
		goto a
	}
	cm = ab<<2 - 4
	aO = cm + Z
	cn = ab + 1
	aP = aa + cm
aN:
	co = *(*int32)(unsafe.Add(a, uint32(aP)))
	cp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if co == cp {
		goto aO
	}
	if uint32(cp) < uint32(co) {
		goto aP
	}
	cs = -1
aQ:
	l = cs
	goto a
r:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ec&4 == 0 {
		goto aM
	}
	goto s
t:
	g = u
	goto u
aO:
	cq = 4
	cr = cn - 1
	if 2 <= cr {
		aO = aO - cq
		cn = cr
		aP = aP - cq
		goto aN
	}
	l = aN
	goto a
aP:
	cs = 1
	goto aQ
x:
	ee = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	if ee != 0 {
		goto aR
	}
	ad = -1
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ad
	cu = ad ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu
	cv = 1
	aQ = cu&cv | ad&ac
	aR = g + cv
	goto y
aR:
	ad = 0
	goto aS
A:
	af = 0
	goto B
C:
	ag = 0
	goto D
E:
	eh = *(*int32)(unsafe.Add(a, uint32(Z+g<<2)))
	if eh != 0 {
		goto aT
	}
	ah = -1
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	cF = ah ^ -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cF
	aS = cF | ah&F
	aT = g + 1
	goto F
aT:
	ah = 0
	goto aU
H:
	aj = 0
	goto I
J:
	ak = 0
	goto K
M:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cN
	goto i
N:
	if l0 == l1 {
		L = 1
		goto d
	}
	ek = Fn14411(m, l0, l1)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto c
	}
	L = base.B2i32(ek != 0)
	goto d
O:
	em = Fn14412(m, l0, 7)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto c
	}
	if em != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		eo = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(i))) = eo
		ep = *(*int32)(unsafe.Add(a, uint32(h)+4))
		*(*int32)(unsafe.Add(a, uint32(i)+4)) = ep
		eq = *(*int32)(unsafe.Add(a, uint32(h)+8))
		*(*int32)(unsafe.Add(a, uint32(i)+8)) = eq
		er = *(*int32)(unsafe.Add(a, uint32(h)+12))
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = er
		es = *(*int32)(unsafe.Add(a, uint32(h)+16))
		*(*int32)(unsafe.Add(a, uint32(i)+16)) = es
		et = *(*int32)(unsafe.Add(a, uint32(h)+20))
		*(*int32)(unsafe.Add(a, uint32(i)+20)) = et
		eu = *(*int32)(unsafe.Add(a, uint32(h)+24))
		*(*int32)(unsafe.Add(a, uint32(i)+24)) = eu
		b = i
		goto P
	}
	L = 0
	goto d
Q:
	cO = z<<2 - 28
	if cO != 0 {
		goto aV
	}
aW:
	if 13 < uint32(z) {
		goto f
	}
	goto R
aV:
	base.MemoryCopy(m, bt+-28, h+28, cO)
	goto aW
S:
	cQ = cP
	goto T
U:
	n = b
	o = b
	p = aV*28 + 23369956
	cT = 7
	aW = 0
aX:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	cV = cU - aW
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cV - cW
	if uint32(cU) < uint32(aW) {
		goto aY
	}
	cX = 0
aZ:
	al = 4
	cY = *(*int32)(unsafe.Add(a, uint32(o+al)))
	aX = cX - base.B2i32(uint32(cV) < uint32(cW)) + cY
	cZ = *(*int32)(unsafe.Add(a, uint32(p+al)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = aX - cZ
	aY = 8
	c0 = *(*int32)(unsafe.Add(a, uint32(o+aY)))
	aZ = c0 - base.B2i32(uint32(aX) < uint32(cZ)) - base.B2i32(uint32(cY) < uint32(aX))
	c1 = *(*int32)(unsafe.Add(a, uint32(p+aY)))
	*(*int32)(unsafe.Add(a, uint32(n+aY))) = aZ - c1
	a0 = 12
	c2 = *(*int32)(unsafe.Add(a, uint32(o+a0)))
	a1 = c2 - base.B2i32(uint32(aZ) < uint32(c1)) - base.B2i32(uint32(c0) < uint32(aZ))
	c3 = *(*int32)(unsafe.Add(a, uint32(p+a0)))
	*(*int32)(unsafe.Add(a, uint32(n+a0))) = a1 - c3
	G = base.B2i32(uint32(a1) < uint32(c3)) + base.B2i32(uint32(c2) < uint32(a1))
	a2 = 16
	a3 = n + a2
	a4 = p + a2
	a5 = o + a2
	q = cT - al
	if uint32(al) <= uint32(q) {
		n = a3
		o = a5
		p = a4
		cT = q
		aW = G
		goto aX
	}
	if q == 0 {
		ba = G
		goto k
	}
	if q&1 != 0 {
		goto a0
	}
	c7 = a3
	c8 = a5
	c9 = a4
	a6 = G
	da = q
a1:
	if q == 1 {
		ba = a6
		goto k
	}
	am = c7
	an = c8
	ao = c9
	a7 = a6
	db = da
a2:
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	dd = dc - a7
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(am))) = dd - de
	a8 = 4
	df = *(*int32)(unsafe.Add(a, uint32(an+a8)))
	dg = base.B2i32(uint32(dd) < uint32(de)) + base.B2i32(uint32(dc) < uint32(a7))
	dh = df - dg
	di = *(*int32)(unsafe.Add(a, uint32(ao+a8)))
	*(*int32)(unsafe.Add(a, uint32(am+a8))) = dh - di
	dj = base.B2i32(uint32(dh) < uint32(di)) + base.B2i32(uint32(df) < uint32(dg))
	a9 = 8
	dk = db - 2
	if dk != 0 {
		am = am + a9
		an = an + a9
		ao = ao + a9
		a7 = dj
		db = dk
		goto a2
	}
	ba = dj
k:
	bk = ba
	bl = 9623
	goto g
aY:
	cX = -1
	goto aZ
a0:
	c4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c5 = c4 - G
	c6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = c5 - c6
	bo = 20
	c7 = n + bo
	c8 = o + bo
	c9 = p + bo
	a6 = base.B2i32(uint32(c5) < uint32(c6)) + base.B2i32(uint32(c4) < uint32(G))
	da = q - 1
	goto a1
Y:
	dr = 9623
	goto Z
aa:
	ds = b
	goto ab
ac:
	j = ds
	goto ad
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto i
}
func Fn15577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var E, b, l, F, G, H, I, J, n, K, i, L, N, O, o, P int32
	var Q, e, R, S, p, T, q, U, V, r, W, w, X, Y, x, y int32
	var Z, aa, s, ab, t, z, ac, A, ad, f, ae, af, B, g, ag, j int32
	var ah, k, h, ai, C, aj, u, ak, al, am, an, ao, ap, aq, ar, c int32
	var d, as, at, v int32
	var au, av, aw, ax, ay, az, D, aA, aB int64
	E = m.G0
	b = E - 256
	m.G0 = b
	l = Fn15176(m, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if G != 16 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if H != 0 {
		goto f
	}
c:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8976848, 48, 8419927)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 6, 114, n, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = n
d:
	m.G0 = b + 256
	return v
a:
	return 0
f:
	i = Fn14139(m, 23441788, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	if l4 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	e = Q
i:
	if 17 <= uint32(e) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if 65 <= uint32(q) {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if w != 0 {
		goto l
	}
	x = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	aa = *(*int32)(unsafe.Add(a, uint32(y)+8))
	s = 0
	if l1 == s {
		t = s
		goto e
	}
	if l2 != -1 {
		t = l2
		goto e
	}
	ab = Fn28022(m, l1)
	a = m.M
	t = ab
e:
	z = Fn15178(m, l5)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if z <= 0 {
		goto n
	}
	A = Fn15501(m, l7, 9202922, l8)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = Fn15497(m, A)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn15503(m, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if f == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 8512598
	g = b + 192
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8473252
	ag = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	au = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = av
	j = b + 192
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 8600437
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	aw = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	k = 0
	h = b + 192
	if l == k {
		C = k
		goto p
	}
	ai = Fn28022(m, l)
	a = m.M
	C = ai
p:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8445663
	aj = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	ay = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = az
	u = b + 192
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(u))) = D
	ak = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	aA = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	al = Fn15499(m, f, b+192, z, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 1 {
		c = k
		d = f
		goto b
	}
	if q != 0 {
		goto q
	}
r:
	if e != 0 {
		goto s
	}
t:
	an = Fn15127(m, l0, l4, b+128, b+112, l6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		c = k
		d = f
		goto b
	}
	Fn15911(m, b+192, 64)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15911(m, b+128, 64)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	Fn15911(m, b+112, 16)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	c = 1
	d = f
b:
	Fn15498(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	Fn15575(m, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	v = c
	goto d
g:
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8976848, 54, 8419927)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 6, 114, o, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = o
	goto d
h:
	e = 0
	goto i
j:
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8976848, 60, 8419927)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 6, 194, p, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = p
	d = 0
	goto b
k:
	Fn15026(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn15027(m, 8976848, 65, 8419927)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 6, 130, r, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = r
	d = 0
	goto b
l:
	X = Fn14100(m, w)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	x = X
	goto m
n:
	c = s
	d = 0
	goto b
o:
	B = 0
	c = B
	d = B
	goto b
q:
	base.MemoryCopy(m, b+128, b+192, q)
	goto r
s:
	base.MemoryCopy(m, b+112, b-e+208, e)
	goto t
}
func Fn15966(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, X, g, Y, Z, C, aa, D, ab, E, F, ac, ad, q, G, ae int32
	var af, ag, H, ah, n, I, h, ai, aj, J, ak, o, e, r, s, k int32
	var t, p, al, am, an, c, ao, u, b, v, d, K, L, N, w, O int32
	var ap, aq, ar, P, as, at, au, Q, R, x, f, av, S, aw, y, T int32
	var i, z, A, U, ax, ay, az, B, aA, V, l int32
	var W, aB, aC int64
	_, _ = ap, aq
	j = 0
	X = m.G0
	g = X - 32
	m.G0 = g
	if l0 == j {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	E = ab
j:
	F = int32(uint32(E*20+27) >> 3)
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = ad << 3
	if q == 0 {
		n = j
		goto f
	}
	G = Fn15905(m, q, 8987332, 469)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if G != 0 {
		n = G
		goto f
	}
	Fn15026(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15027(m, 8987332, 471, 8700428)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	H = 0
	Fn15028(m, 15, 111, H, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = j
c:
	m.G0 = g + 32
	return l
h:
	Fn15026(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn15027(m, 8987332, 459, 8700428)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	C = 0
	Fn15028(m, 15, 786690, C, C)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		l = j
		goto c
	}
a:
	return 0
i:
	E = -1
	goto j
f:
	I = (F + ac) << 3
	h = Fn15905(m, I, 8987332, 475)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if h == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if J == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	o = ak
m:
	if o <= 0 {
		goto n
	}
	e = h
	r = h + F<<3
	s = n
	k = j
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = 0
	if t == p {
		c = p
		goto d
	}
	if k < 0 {
		c = p
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if al <= k {
		c = p
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am+k<<2)))
	c = an
d:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = -1
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = u
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = b
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if v != 0 {
		goto p
	}
	d = r
q:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v != 0 {
		goto r
	}
	L = K
s:
	if v != 0 {
		goto t
	}
	N = 0
u:
	w = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if w != 0 {
		goto v
	}
	switch u - 4 {
	case 0, 1:
		goto w
	case 2, 3:
		goto x
	default:
	}
	if 9 <= uint32(b) {
		goto y
	}
	if b == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, d, c+32, b)
b:
	Q = k + 1
	if o != Q {
		e = e + 20
		r = r + L<<3
		s = N<<3 + s
		k = Q
		goto o
	}
	R = o
z:
	x = g + 12
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 0
	W = 0
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(x))) = W
	f = h + R*20
	av = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = av
	aB = *(*int64)(unsafe.Add(a, uint32(g)+20))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)+12))
	*(*int64)(unsafe.Add(a, uint32(f))) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(f))) = 545460846592
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 0 {
		goto A
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	y = aw
B:
	if y <= 0 {
		l = h
		goto c
	}
	T = y
C:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = 0
	if i == z {
		B = z
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == 0 {
		B = z
		goto g
	}
	U = A - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = U
	ax = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = base.B2i32(ax != 0) | base.B2i32(A < 3)
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay+U<<2)))
	B = az
g:
	Fn15908(m, B, 8987332, 110)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	V = T - 1
	if V != 0 {
		T = V
		goto C
	}
	l = h
	goto c
k:
	Fn15908(m, n, 8987332, 477)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	l = 0
	goto c
l:
	o = -1
	goto m
n:
	R = 0
	goto z
p:
	d = s
	goto q
r:
	L = 0
	goto s
t:
	N = K
	goto u
v:
	if u == 2 {
		goto D
	}
	if b < 0 {
		goto E
	}
	aq = Fn14419(m, w, d, b, 1, 0)
	a = m.M
E:
	goto b
D:
	if b < 0 {
		goto F
	}
	O = 1
	ap = Fn14419(m, w, d, b, O, O)
	a = m.M
F:
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if P != 0 {
		goto G
	}
	if b == 0 {
		goto e
	}
	base.MemoryFill(m, d, int32(0), b)
e:
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if as != 4 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(d+at))) = uint8(au)
	goto b
x:
	ar = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	goto b
G:
	if b == 0 {
		goto e
	}
	base.MemoryCopy(m, d, P, b)
	goto e
y:
	if b == 0 {
		goto b
	}
	base.MemoryFill(m, d, int32(0), b)
	goto b
A:
	y = -1
	goto B
}
func Fn16682(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, l, v, dc, bz, dd, bA, D, W, de, df, dg, w, bB, X int32
	var bC, aP, dh, di, dj, bD, bE, bF, b, aQ, f, dk, dl, e, dm, bG int32
	var dn, bH, E, Y, do, dp, dq, h, F, Z, dr, ds, dt, i, x, aa int32
	var p, du, G, ab, bI, dv, bJ, dw, bK, bL, dx, dy, dz, ac, bM, ad int32
	var ae, bN, dA, dB, dC, H, af, bO, dD, bP, dE, bQ, bR, dF, dG, dH int32
	var ag, bS, dI, ah, ai, bT, dJ, dK, aR, aS, bU, bV, dL, dM, dN, I int32
	var bW, q, y, r, dO, J, aj, bX, dP, bY, dQ, bZ, b0, dR, dS, dT int32
	var ak, b1, al, am, b2, dU, dV, dW, K, an, b3, dX, b4, dY, b5, b6 int32
	var dZ, d0, d1, ao, b7, d2, ap, aq, b8, d3, d4, aT, aU, b9, ca, d5 int32
	var d6, d7, L, cb, s, aV, aW, aX, cc, cd, ce, aY, cf, aZ, a0, a1 int32
	var a2, cg, ch, ci, a3, cj, a4, a5, a6, a7, ck, cl, cm, a8, cn, a9 int32
	var ba, co, cp, d8, cq, bb, bc, bd, cr, cs, ct, be, cu, bf, d9, bg int32
	var bh, N, O, ea, eb, cv, n, P, j, ec, ed, cw, ar, as, cx, cy int32
	var at, bi, cz, ee, z, cA, ef, cB, eg, cC, bj, au, eh, ei, ej, g int32
	var ek, A, av, t, el, Q, aw, cD, em, cE, en, cF, cG, eo, ep, eq int32
	var ax, cH, ay, az, cI, er, es, et, R, aA, cJ, eu, cK, ev, cL, cM int32
	var ew, ex, ey, aB, cN, ez, aC, aD, cO, eA, eB, bk, bl, cP, cQ, eC int32
	var eD, eE, S, cR, u, bm, bn, bo, cS, cT, cU, bp, cV, bq, br, bs int32
	var T, U, eF, eG, cW, o, V, k, eH, eI, cX, aE, aF, cY, cZ, aG int32
	var bt, c0, eJ, B, c1, c2, c3, eK, c4, aH, eL, eM, eN, aI, aJ, aK int32
	var eO, eP, eQ, aL, c5, aM, c6, aN, eR, eS, bu, bv, bw, bx, c7, c8 int32
	var c9, by, da, aO, db, c int32
	C = 0
	d = m.G0
	l = d + -64
	m.G0 = l
	if l0 == C {
		goto L
	}
	v = C
M:
	if l0 == 0 {
		goto N
	}
	dc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bz = dc
O:
	if bz-1 <= v {
		goto P
	}
	aH = 0
	if l0 == aH {
		aI = aH
		goto k
	}
	if v < 0 {
		aI = aH
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eL <= v {
		aI = aH
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+v<<2)))
	aI = eN
k:
	aJ = v + 1
	aK = 0
	if l0 == aK {
		aL = aK
		goto l
	}
	if aJ < 0 {
		aL = aK
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eO <= aJ {
		aL = aK
		goto l
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+aJ<<2)))
	aL = eQ
l:
	c5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aM = *(*int32)(unsafe.Add(a, uint32(c5)))
	if aM&-2 != 2 {
		c = C
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(c6)))
	if aN&-2 != 2 {
		c = C
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	if uint32(aM) < uint32(aN) {
		goto Q
	}
	bu = aN
R:
	bv = 0
	if bu == bv {
		aO = bv
		goto t
	}
	bw = eR
	bx = eS
	c7 = bu
S:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if c8 == c9 {
		goto T
	}
	aO = c8 - c9
t:
	if aO != 0 {
		goto U
	}
	db = aM - aN
V:
	if db < 0 {
		v = aJ
		goto M
	}
	c = C
a:
	m.G0 = l - -64
	return c
L:
	c = 1
	goto a
N:
	bz = -1
	goto O
P:
	if l0 == 0 {
		goto W
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	bA = dd
X:
	if bA <= 0 {
		c = 1
		goto a
	}
	D = 0
Y:
	W = 0
	if l0 == W {
		w = W
		goto m
	}
	if D < 0 {
		w = W
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)))
	if de <= D {
		w = W
		goto m
	}
	df = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df+D<<2)))
	w = dg
m:
	if w == 0 {
		goto Z
	}
	bB = 0
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if X == bB {
		b = bB
		goto n
	}
	bC = 0
	aP = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if aP == bC {
		b = bC
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(X)))
	if dh < 2 {
		b = 0
		goto n
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+1)))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	bD = di | dj<<8
	if bD == 2 {
		goto aa
	}
	bE = 0
ab:
	if bD == 1 {
		goto ac
	}
	bF = bE
ad:
	b = bF
n:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aQ == 0 {
		goto ae
	}
	f = 0
	dk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	switch dk {
	case 0:
		goto g
	case 1:
		goto af
	default:
		c = f
		goto a
	}
W:
	bA = -1
	goto X
ag:
	c = c2
	goto a
Z:
	c = 0
	goto a
aa:
	bE = 16
	goto ab
ac:
	bF = 4
	goto ad
ae:
	c = 0
	goto a
g:
	c2 = 1
	c3 = D + c2
	if l0 == 0 {
		goto ah
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)))
	c4 = eK
ai:
	if c3 < c4 {
		D = c3
		goto Y
	}
	goto ag
af:
	dl = *(*int32)(unsafe.Add(a, uint32(X)))
	if dl&-2 != 2 {
		goto aj
	}
	e = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if e == 0 {
		goto ak
	}
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = dm
al:
	if bG == 0 {
		goto am
	}
	if e == 0 {
		goto an
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = dn
ao:
	if 2 <= bH {
		goto ap
	}
aq:
	if e == 0 {
		goto ar
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = eg
as:
	bj = cC - 1
	au = 0
	if e == au {
		g = au
		goto o
	}
	if bj < 0 {
		g = au
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	if eh <= bj {
		g = au
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+bj<<2)))
	g = ej
o:
	if g == 0 {
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if ek != 1 {
		goto g
	}
	A = d + -16
	av = d + -32
	t = 0
	if g == t {
		u = t
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	switch el {
	case 0:
		goto at
	case 1:
		goto au
	default:
		u = t
	}
b:
	if u == 0 {
		c = f
		goto a
	}
	bm = 0
	if b == bm {
		bq = bm
		goto u
	}
	bn = d + -16
	bo = d + -32
	cS = b
av:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cT == cU {
		goto aw
	}
	bq = cT - cU
u:
	if 0 < bq {
		c = f
		goto a
	}
	br = d + -16
	bs = d + -32
	T = 0
	if b == T {
		o = T
		goto v
	}
	U = T
ax:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(br+U))))
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bs+U))))
	if eF != eG {
		o = U
		goto v
	}
	cW = U + 1
	if b != cW {
		U = cW
		goto ax
	}
	o = b
v:
	V = -1
	if b == 0 {
		goto ay
	}
	k = b - 1
az:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(br+k))))
	if eH != 0 {
		goto aA
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bs+k))))
	if eI != 255 {
		goto aB
	}
	cX = 1
	if 2 <= k+cX {
		k = k - cX
		goto az
	}
	aE = -1
	aF = T
p:
	if o < aE {
		B = V
		goto e
	}
	if aF <= o {
		goto aC
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bs+o))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(br+o))))
	aG = cY ^ cZ
	bt = base.I32_rotl(aG-1, int32(31))
	if 63 < uint32(bt) {
		B = V
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(bt))%64)))&1 == 0 {
		B = V
		goto e
	}
	if cZ&aG&255 != 0 {
		B = V
		goto e
	}
	c0 = 255
	if aG&cY&c0 != aG&c0 {
		B = V
		goto e
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+uint32(_consts[108]))))
	B = eJ | o<<3
e:
	c1 = B
aD:
	if 0 <= c1 {
		c = f
		goto a
	}
	goto g
aj:
	c = f
	goto a
ak:
	bG = -1
	goto al
am:
	c = f
	goto a
an:
	bH = -1
	goto ao
ap:
	E = 0
aE:
	Y = 0
	if e == Y {
		h = Y
		goto q
	}
	if E < 0 {
		h = Y
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(e)))
	if do <= E {
		h = Y
		goto q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+E<<2)))
	h = dq
q:
	F = E + 1
	Z = 0
	if e == Z {
		i = Z
		goto r
	}
	if F < 0 {
		i = Z
		goto r
	}
	dr = *(*int32)(unsafe.Add(a, uint32(e)))
	if dr <= F {
		i = Z
		goto r
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+F<<2)))
	i = dt
r:
	x = d + -16
	aa = d + -32
	p = 0
	if h == p {
		q = p
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	switch du {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
		q = p
	}
c:
	if q == 0 {
		goto aH
	}
	y = d + -48
	r = 0
	if i == r {
		s = r
		goto d
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	switch dO {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
		s = r
	}
d:
	if s == 0 {
		goto aK
	}
	aV = 0
	if b == aV {
		aZ = aV
		goto w
	}
	aW = d + -16
	aX = d + -48
	cc = b
aL:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cd == ce {
		goto aM
	}
	aZ = cd - ce
w:
	if 0 <= aZ {
		goto aN
	}
	a0 = 0
	if b == a0 {
		a4 = a0
		goto x
	}
	a1 = d + -16
	a2 = d + -32
	cg = b
aO:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ch == ci {
		goto aP
	}
	a4 = ch - ci
x:
	if 0 < a4 {
		c = f
		goto a
	}
	a5 = 0
	if b == a5 {
		a9 = a5
		goto y
	}
	a6 = d + -48
	a7 = l
	ck = b
aQ:
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cl == cm {
		goto aR
	}
	a9 = cl - cm
y:
	if 0 < a9 {
		c = f
		goto a
	}
	if b <= 0 {
		goto z
	}
	ba = b + 1
aS:
	co = ba + l + 14
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	d8 = cp - 1
	*(*uint8)(unsafe.Add(a, uint32(co))) = uint8(d8)
	if cp != 0 {
		goto z
	}
	cq = ba - 1
	if 2 <= cq {
		ba = cq
		goto aS
	}
z:
	bb = 0
	if b == bb {
		bf = bb
		goto A
	}
	bc = d + -32
	bd = d + -48
	cr = b
aT:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if cs == ct {
		goto aU
	}
	bf = cs - ct
A:
	if 0 <= bf {
		c = f
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if d9 == 1 {
		goto aV
	}
aW:
	if e == 0 {
		goto aX
	}
	ef = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = ef
aY:
	if F < cB-1 {
		E = F
		goto aE
	}
	goto aq
h:
	bW = b - I
	if bW != 0 {
		goto aZ
	}
a0:
	q = 1
	goto c
B:
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS == 0 {
		I = bU
		goto h
	}
	bV = aa + bU - 1
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	dM = dL | int32(base.Ui32(int32(255))>>(uint(8-aS)%32))
	*(*uint8)(unsafe.Add(a, uint32(bV))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, uint32(aR)))
	I = dN
	goto h
aG:
	dC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	H = *(*int32)(unsafe.Add(a, uint32(dC)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if uint32(b) < uint32(af) {
		q = p
		goto c
	}
	bO = 0
	if af == bO {
		ag = bO
		goto C
	}
	if af != 0 {
		goto a1
	}
a2:
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	dE = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bQ = dE & 7
	if bQ == 0 {
		ag = bP
		goto C
	}
	bR = x + bP - 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	dG = dF & (int32(-1) << (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	ag = dH
C:
	bS = b - ag
	if bS != 0 {
		goto a3
	}
a4:
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(b) < uint32(ai) {
		q = p
		goto c
	}
	bT = 0
	if ai == bT {
		I = bT
		goto h
	}
	if ai != 0 {
		goto a5
	}
a6:
	dK = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aR = ah
	aS = dK & 7
	goto B
aF:
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(b) < uint32(ab) {
		q = p
		goto c
	}
	bI = 0
	if ab == bI {
		ac = bI
		goto D
	}
	if ab != 0 {
		goto a7
	}
a8:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)))
	dw = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bK = dw & 7
	if bK == 0 {
		ac = bJ
		goto D
	}
	bL = x + bJ - 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dy = dx & (int32(-1) << (uint(bK) % 32))
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dy)
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	ac = dz
D:
	bM = b - ac
	if bM != 0 {
		goto a9
	}
ba:
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(b) < uint32(ae) {
		q = p
		goto c
	}
	bN = 0
	if ae == bN {
		I = bN
		goto h
	}
	if ae != 0 {
		goto bb
	}
bc:
	dB = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	aR = ad
	aS = dB & 7
	goto B
a7:
	dv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	base.MemoryCopy(m, x, dv, ab)
	goto a8
a9:
	base.MemoryFill(m, x+ac, int32(0), bM)
	goto ba
bb:
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	base.MemoryCopy(m, aa, dA, ae)
	goto bc
a1:
	dD = *(*int32)(unsafe.Add(a, uint32(H)+8))
	base.MemoryCopy(m, x, dD, af)
	goto a2
a3:
	base.MemoryFill(m, x+ag, int32(0), bS)
	goto a4
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	base.MemoryCopy(m, aa, dJ, ai)
	goto a6
aZ:
	base.MemoryFill(m, aa+I, int32(255), bW)
	goto a0
aH:
	c = f
	goto a
i:
	cb = b - L
	if cb != 0 {
		goto bd
	}
be:
	s = 1
	goto d
E:
	b9 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if aU == 0 {
		L = b9
		goto i
	}
	ca = l + b9 - 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	d6 = d5 | int32(base.Ui32(int32(255))>>(uint(8-aU)%32))
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	L = d7
	goto i
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = *(*int32)(unsafe.Add(a, uint32(dW)))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(b) < uint32(an) {
		s = r
		goto d
	}
	b3 = 0
	if an == b3 {
		ao = b3
		goto F
	}
	if an != 0 {
		goto bf
	}
bg:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)))
	dY = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b5 = dY & 7
	if b5 == 0 {
		ao = b4
		goto F
	}
	b6 = y + b4 - 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	d0 = dZ & (int32(-1) << (uint(b5) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(d0)
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	ao = d1
F:
	b7 = b - ao
	if b7 != 0 {
		goto bh
	}
bi:
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if uint32(b) < uint32(aq) {
		s = r
		goto d
	}
	b8 = 0
	if aq == b8 {
		L = b8
		goto i
	}
	if aq != 0 {
		goto bj
	}
bk:
	d4 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aT = ap
	aU = d4 & 7
	goto E
aI:
	J = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(b) < uint32(aj) {
		s = r
		goto d
	}
	bX = 0
	if aj == bX {
		ak = bX
		goto G
	}
	if aj != 0 {
		goto bl
	}
bm:
	bY = *(*int32)(unsafe.Add(a, uint32(J)))
	dQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bZ = dQ & 7
	if bZ == 0 {
		ak = bY
		goto G
	}
	b0 = y + bY - 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	dS = dR & (int32(-1) << (uint(bZ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b0))) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = dT
G:
	b1 = b - ak
	if b1 != 0 {
		goto bn
	}
bo:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(b) < uint32(am) {
		s = r
		goto d
	}
	b2 = 0
	if am == b2 {
		L = b2
		goto i
	}
	if am != 0 {
		goto bp
	}
bq:
	dV = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aT = al
	aU = dV & 7
	goto E
bl:
	dP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	base.MemoryCopy(m, y, dP, aj)
	goto bm
bn:
	base.MemoryFill(m, y+ak, int32(0), b1)
	goto bo
bp:
	dU = *(*int32)(unsafe.Add(a, uint32(al)+8))
	base.MemoryCopy(m, l, dU, am)
	goto bq
bf:
	dX = *(*int32)(unsafe.Add(a, uint32(K)+8))
	base.MemoryCopy(m, y, dX, an)
	goto bg
bh:
	base.MemoryFill(m, y+ao, int32(0), b7)
	goto bi
bj:
	d3 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	base.MemoryCopy(m, l, d3, aq)
	goto bk
bd:
	base.MemoryFill(m, l+L, int32(255), cb)
	goto be
aK:
	c = f
	goto a
aM:
	aY = 1
	cf = cc - aY
	if cf != 0 {
		aW = aW + aY
		aX = aX + aY
		cc = cf
		goto aL
	}
	aZ = aV
	goto w
aN:
	c = f
	goto a
aP:
	a3 = 1
	cj = cg - a3
	if cj != 0 {
		a1 = a1 + a3
		a2 = a2 + a3
		cg = cj
		goto aO
	}
	a4 = a0
	goto x
aR:
	a8 = 1
	cn = ck - a8
	if cn != 0 {
		a6 = a6 + a8
		a7 = a7 + a8
		ck = cn
		goto aQ
	}
	a9 = a5
	goto y
aU:
	be = 1
	cu = cr - be
	if cu != 0 {
		bc = bc + be
		bd = bd + be
		cr = cu
		goto aT
	}
	bf = bb
	goto A
aV:
	bg = d + -16
	bh = d + -32
	N = 0
	if b == N {
		n = N
		goto H
	}
	O = N
br:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(bg+O))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bh+O))))
	if ea != eb {
		n = O
		goto H
	}
	cv = O + 1
	if b != cv {
		O = cv
		goto br
	}
	n = b
H:
	P = -1
	if b == 0 {
		goto bs
	}
	j = b - 1
bt:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bg+j))))
	if ec != 0 {
		goto bu
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bh+j))))
	if ed != 255 {
		goto bv
	}
	cw = 1
	if 2 <= j+cw {
		j = j - cw
		goto bt
	}
	ar = -1
	as = N
s:
	if n < ar {
		z = P
		goto f
	}
	if as <= n {
		goto bw
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bh+n))))
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(bg+n))))
	at = cx ^ cy
	bi = base.I32_rotl(at-1, int32(31))
	if 63 < uint32(bi) {
		z = P
		goto f
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(bi))%64)))&1 == 0 {
		z = P
		goto f
	}
	if cy&at&255 != 0 {
		z = P
		goto f
	}
	cz = 255
	if at&cx&cz != at&cz {
		z = P
		goto f
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+uint32(_consts[108]))))
	z = ee | n<<3
f:
	cA = z
bx:
	if 0 <= cA {
		c = f
		goto a
	}
	goto aW
bs:
	ar = -1
	as = N
	goto s
bu:
	ar = j
	as = j + 1
	goto s
bv:
	ar = j
	as = j + 1
	goto s
bw:
	cA = n << 3
	goto bx
aX:
	cB = -1
	goto aY
ar:
	cC = -1
	goto as
j:
	cR = b - S
	if cR != 0 {
		goto by
	}
bz:
	u = 1
	goto b
I:
	cP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 0 {
		S = cP
		goto j
	}
	cQ = av + cP - 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	eD = eC | int32(base.Ui32(int32(255))>>(uint(8-bl)%32))
	*(*uint8)(unsafe.Add(a, uint32(cQ))) = uint8(eD)
	eE = *(*int32)(unsafe.Add(a, uint32(bk)))
	S = eE
	goto j
au:
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	R = *(*int32)(unsafe.Add(a, uint32(et)))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(b) < uint32(aA) {
		u = t
		goto b
	}
	cJ = 0
	if aA == cJ {
		aB = cJ
		goto J
	}
	if aA != 0 {
		goto bA
	}
bB:
	cK = *(*int32)(unsafe.Add(a, uint32(R)))
	ev = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cL = ev & 7
	if cL == 0 {
		aB = cK
		goto J
	}
	cM = A + cK - 1
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	ex = ew & (int32(-1) << (uint(cL) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	aB = ey
J:
	cN = b - aB
	if cN != 0 {
		goto bC
	}
bD:
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(b) < uint32(aD) {
		u = t
		goto b
	}
	cO = 0
	if aD == cO {
		S = cO
		goto j
	}
	if aD != 0 {
		goto bE
	}
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	bk = aC
	bl = eB & 7
	goto I
at:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(b) < uint32(aw) {
		u = t
		goto b
	}
	cD = 0
	if aw == cD {
		ax = cD
		goto K
	}
	if aw != 0 {
		goto bG
	}
bH:
	cE = *(*int32)(unsafe.Add(a, uint32(Q)))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	cF = en & 7
	if cF == 0 {
		ax = cE
		goto K
	}
	cG = A + cE - 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	ep = eo & (int32(-1) << (uint(cF) % 32))
	*(*uint8)(unsafe.Add(a, uint32(cG))) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(Q)))
	ax = eq
K:
	cH = b - ax
	if cH != 0 {
		goto bI
	}
bJ:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(b) < uint32(az) {
		u = t
		goto b
	}
	cI = 0
	if az == cI {
		S = cI
		goto j
	}
	if az != 0 {
		goto bK
	}
bL:
	es = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bk = ay
	bl = es & 7
	goto I
bG:
	em = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	base.MemoryCopy(m, A, em, aw)
	goto bH
bI:
	base.MemoryFill(m, A+ax, int32(0), cH)
	goto bJ
bK:
	er = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	base.MemoryCopy(m, av, er, az)
	goto bL
bA:
	eu = *(*int32)(unsafe.Add(a, uint32(R)+8))
	base.MemoryCopy(m, A, eu, aA)
	goto bB
bC:
	base.MemoryFill(m, A+aB, int32(0), cN)
	goto bD
bE:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	base.MemoryCopy(m, av, eA, aD)
	goto bF
by:
	base.MemoryFill(m, av+S, int32(255), cR)
	goto bz
aw:
	bp = 1
	cV = cS - bp
	if cV != 0 {
		bn = bn + bp
		bo = bo + bp
		cS = cV
		goto av
	}
	bq = bm
	goto u
ay:
	aE = -1
	aF = T
	goto p
aA:
	aE = k
	aF = k + 1
	goto p
aB:
	aE = k
	aF = k + 1
	goto p
aC:
	c1 = o << 3
	goto aD
ah:
	c4 = -1
	goto ai
Q:
	bu = aM
	goto R
T:
	by = 1
	da = c7 - by
	if da != 0 {
		bw = bw + by
		bx = bx + by
		c7 = da
		goto S
	}
	aO = bv
	goto t
U:
	db = aO
	goto V
}
func Fn16696(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, T, a0, U, a1, V, a2, a3, W, a4, a5, a6, X, a7, Y, d int32
	var e, p, b, A, v, a8, a9, ba, c, B, j, w, bb, bc, bd, f int32
	var be, Z, aa, bf, bg, q, r, bh, ab, ac, bi, bj, l, u, bk, ad int32
	var C, bl, ae, af, ag, ah, bm, ai, D, bn, aj, ak, al, am, bo, an int32
	var E, bp, ao, ap, aq, ar, bq, as, F, br, at, au, av, aw, bs, bt int32
	var ax, bu, ay, bv, k, bw, bx, by, bz, G, bA, bB, az, bC, s, bD int32
	var bE, bF, aA, bG, bH, aB, H, bI, aC, aD, aE, aF, bJ, x, bK, bL int32
	var bM, bN, bO, aG, aH, bP, bQ, aI, bR, n, y, bS, aJ, aK, aL, aM int32
	var aN, bT, I, aO, bU, aP, J, K, aQ, bV, aR, L, N, z, bW, bX int32
	var bY, t, bZ, aS, aT, aU, b0, aV, O, b1, aW, aX, aY, aZ, b2, b3 int32
	var P, Q, R, g, h, i, b4, b5, S int32
	o = 0
	T = 1
	if l0 == o {
		S = T
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch a0 {
	case 0:
		S = T
		goto c
	case 1:
		goto p
	default:
	}
q:
	Fn15026(m)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	Fn15027(m, 8987377, 368, 8774775)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	W = 0
	Fn15028(m, 34, 116, W, W)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	return 0
c:
	return S
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn16531(m, a5)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = a7
t:
	if 2 <= Y {
		goto u
	}
	J = o
	K = o
v:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aQ == 0 {
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = bV
x:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = aR - 1
	z = 0
	if L == z {
		t = z
		goto d
	}
	if N < 0 {
		t = z
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	if bW <= N {
		t = z
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+N<<2)))
	t = bY
d:
	if t == 0 {
		goto h
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if bZ != 1 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	aV = 256
	O = b0 & aV
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if O != b1&aV {
		goto y
	}
	aX = Fn14155(m, aT, aU)
	a = m.M
	if O != 0 {
		goto z
	}
	aY = aX
A:
	aZ = aY
B:
	if 0 < aZ {
		P = J
		Q = 0
		R = K
		goto i
	}
h:
	b2 = Fn16695(m, l0)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	P = J
	Q = b2
	R = K
i:
	g = Q
	h = R
	i = P
b:
	Fn14151(m, i)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14406(m, h)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	S = g
	goto c
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if U == 0 {
		goto C
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	V = a1
D:
	if V != 0 {
		goto r
	}
	goto q
C:
	V = -1
	goto D
a:
	return 0
s:
	Y = -1
	goto t
u:
	d = 0
	e = o
	p = o
	b = o
E:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = 0
	if A == v {
		c = v
		goto e
	}
	if p < 0 {
		c = v
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if a8 <= p {
		c = v
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+p<<2)))
	c = ba
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = p + 1
	w = 0
	if B == w {
		f = w
		goto f
	}
	if j < 0 {
		f = w
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if bb <= j {
		f = w
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+j<<2)))
	f = bd
f:
	if c == 0 {
		g = d
		h = e
		i = b
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	switch be {
	case 0:
		goto F
	case 1:
		goto G
	default:
		g = d
		h = e
		i = b
		goto b
	}
H:
	J = s
	K = k
	goto v
j:
	if f == 0 {
		g = d
		h = e
		i = b
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bh {
	case 0:
		goto I
	case 1:
		goto J
	default:
		g = d
		h = e
		i = b
		goto b
	}
G:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	q = bf
	r = bg
	goto j
F:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = Z
	r = Z
	goto j
k:
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ad = 256
	C = bk & ad
	bl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if C != bl&ad {
		goto K
	}
	af = Fn14155(m, r, l)
	a = m.M
	if C != 0 {
		goto L
	}
	ag = af
M:
	ah = ag
N:
	if 0 < ah {
		g = d
		h = e
		i = b
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = 256
	D = bm & ai
	bn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if D != bn&ai {
		goto O
	}
	ak = Fn14155(m, r, q)
	a = m.M
	if D != 0 {
		goto P
	}
	al = ak
Q:
	am = al
R:
	if 0 < am {
		g = d
		h = e
		i = b
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = 256
	E = bo & an
	bp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if E != bp&an {
		goto S
	}
	ap = Fn14155(m, l, u)
	a = m.M
	if E != 0 {
		goto T
	}
	aq = ap
U:
	ar = aq
V:
	if 0 < ar {
		g = d
		h = e
		i = b
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	as = 256
	F = bq & as
	br = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if F != br&as {
		goto W
	}
	au = Fn14155(m, q, l)
	a = m.M
	if F != 0 {
		goto X
	}
	av = au
Y:
	aw = av
Z:
	if 0 <= aw {
		goto aa
	}
	if e != 0 {
		k = e
		goto l
	}
	ay = Fn14407(m)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if ay != 0 {
		k = ay
		goto l
	}
	G = 0
m:
	Fn15026(m)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	Fn15027(m, 8987377, 414, 8774775)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	az = 0
	Fn15028(m, 34, 524291, az, az)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	g = d
	h = G
	i = b
	goto b
J:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = bj
	u = bi
	goto k
I:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = ab
	u = ab
	goto k
K:
	if C != 0 {
		goto ab
	}
	ae = 1
ac:
	ah = ae
	goto N
ab:
	ae = -1
	goto ac
L:
	ag = 0 - af
	goto M
O:
	if D != 0 {
		goto ad
	}
	aj = 1
ae:
	am = aj
	goto R
ad:
	aj = -1
	goto ae
P:
	al = 0 - ak
	goto Q
S:
	if E != 0 {
		goto af
	}
	ao = 1
ag:
	ar = ao
	goto V
af:
	ao = -1
	goto ag
T:
	aq = 0 - ap
	goto U
W:
	if F != 0 {
		goto ah
	}
	at = 1
ai:
	aw = at
	goto Z
ah:
	at = -1
	goto ai
X:
	av = 0 - au
	goto Y
aa:
	Fn15026(m)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	Fn15027(m, 8987377, 406, 8774775)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ax = 0
	Fn15028(m, 34, 116, ax, ax)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	g = d
	h = e
	i = b
	goto b
aj:
	s = Fn14101(m, k, b)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	if s == 0 {
		goto ak
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aB = 256
	H = bH & aB
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if H != bI&aB {
		goto al
	}
	aD = Fn14155(m, s, l)
	a = m.M
	if H != 0 {
		goto am
	}
	aE = aD
an:
	aF = aE
ao:
	if aF != 0 {
		goto ap
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bJ {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
as:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	switch bP {
	case 0:
		aI = f
		goto n
	case 1:
		goto at
	default:
	}
au:
	Fn14193(m, f, 23556520)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto g
	}
	if j < 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y <= j {
		goto g
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = bS + j<<2
	if y-1 != j {
		goto av
	}
	aM = y
	aN = j
aw:
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = base.B2i32(bT != 0) | base.B2i32(aM < 3)
g:
	I = p
ax:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aO == 0 {
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = bU
az:
	if I < aP-1 {
		e = k
		p = I
		b = s
		goto E
	}
	goto H
l:
	bw = Fn14102(m, q, k)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	if bw == 0 {
		G = k
		goto m
	}
	by = Fn14496(m, k, 1)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	if by != 0 {
		goto aj
	}
	G = k
	goto m
ak:
	Fn15026(m)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	Fn15027(m, 8987377, 420, 8774775)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aA = 0
	Fn15028(m, 34, 524301, aA, aA)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	g = d
	h = k
	i = b
	goto b
al:
	if H != 0 {
		goto aA
	}
	aC = 1
aB:
	aF = aC
	goto ao
aA:
	aC = -1
	goto aB
am:
	aE = 0 - aD
	goto an
ap:
	I = j
	goto ax
o:
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aH
	goto as
ar:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	Fn14151(m, bM)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = bO
	aH = u
	goto o
aq:
	x = Fn15905(m, 8, 8987377, 431)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	if x == 0 {
		P = s
		Q = d
		R = k
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	aG = c
	aH = x
	goto o
n:
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = 0
	goto au
at:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = bQ
	goto n
av:
	aK = (y + (j ^ -1)) << 2
	if aK != 0 {
		goto aC
	}
aD:
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = aL
	aN = aL - 1
	goto aw
aC:
	base.MemoryCopy(m, aJ, aJ+4, aK)
	goto aD
ay:
	aP = -1
	goto az
w:
	aR = -1
	goto x
y:
	if O != 0 {
		goto aE
	}
	aW = 1
aF:
	aZ = aW
	goto B
aE:
	aW = -1
	goto aF
z:
	aY = 0 - aX
	goto A
}
func Fn20340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, t, af, i, u, ag, ah, ai, aj, c, ak, al, am, v, an int32
	var ao, w, x, y, z, A, f, n, ap, aq, j, B, C, D, E, o int32
	var F, G, H, g, d, p, ar, as, at, au, av, I, J, K, L, N int32
	var O, P, Q, R, S, T, k, q, r, U, V, W, h, e, s, aw int32
	var ax, ay, az, aA, X, Y, Z, aa, aB, l, ab, aC, aD, ac int32
	var aE, ad int64
	ae = m.G0
	b = ae - 272
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto e
	}
	w = t
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+68)))
	if x == 2 {
		goto g
	}
	y = 14105
h:
	if x == 1 {
		goto i
	}
	z = y
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryFill(m, b, int32(0), int32(256))
	if A != 0 {
		goto k
	}
l:
	T = 0
	k = T
	q = T
m:
	r = *(*int32)(unsafe.Add(a, uint32(b+q<<2)))
	if r == 0 {
		l = k
		goto b
	}
	if k == 0 {
		goto n
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = U
	V = k
	W = b + 268
	h = r
o:
	e = V
	s = W
p:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, b+264, e+8, aw, h+8, ax)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if 0 < az {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	X = e + 4
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Y != 0 {
		e = Y
		s = X
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = h
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+268))
	l = aB
b:
	ab = q + 1
	if ab != 64 {
		k = l
		q = ab
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+23)))
	ac = aD
s:
	m.G0 = b + 272
	return ac
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ac = 7
	goto s
e:
	i = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aE = int64(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	ad = aE*40 + 72
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if u != 0 {
		goto u
	}
	ai = Fn19930(m, ad)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	c = ai
v:
	if c == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	al = ak + 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(am)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = *(*int32)(unsafe.Add(a, uint32(v)+28))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(an)+6)))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(ao)
	w = v
	goto f
u:
	ag = Fn19943(m, u, ad)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		c = ag
		goto v
	}
a:
	return 0
g:
	y = 14104
	goto h
i:
	z = 14103
	goto j
k:
	f = A
w:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n != 0 {
		goto x
	}
	aq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aq
c:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == B {
		goto y
	}
	D = f
	E = C
	o = 0
z:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = F
	G = D
	H = b + 268
	g = E
A:
	d = G
	p = H
B:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	au = m.T0[at].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, b+264, d+8, ar, g+8, as)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if 0 < au {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	I = d + 4
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J != 0 {
		d = J
		p = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = g
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b+o<<2))) = 0
	O = o + 1
	P = b + O<<2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if Q != 0 {
		D = N
		E = Q
		o = O
		goto z
	}
	R = N
	S = P
E:
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	if j != 0 {
		f = j
		goto w
	}
	goto l
x:
	if f == n {
		j = 0
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = n + ap
	goto c
y:
	R = f
	S = b
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	goto D
C:
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	K = g + 4
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L != 0 {
		G = d
		H = K
		g = L
		goto A
	}
	goto F
n:
	l = r
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	goto r
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 0
	Z = h + 4
	aa = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if aa != 0 {
		V = e
		W = Z
		h = aa
		goto o
	}
	goto d
	goto d
}
func Fn20486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, f, b, d, g, D, E, p, F, G, q, H, r, s, t, I int32
	var J, K, L, N, O, P, Q, u, v, w, i, j, k, R, S, x int32
	var l, y, n, h, T, U, c, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, z, ar, as int32
	var at, au int32
	var e, A, B, C int64
	_, _, _, _ = I, ak, am, as
	o = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if g == o {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+181)))
	if D != 0 {
		goto g
	}
	p = o
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	G = int32(*(*int16)(unsafe.Add(a, uint32(g)+34)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14067
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14068
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	H = p | 4
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(H)
	r = 12
	s = F + G*r
	t = s - r
	if l1 == q {
		goto d
	}
	I = Fn20528(m, f+-56, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn19984(m, l0, 8470070, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(z) {
		goto i
	}
j:
	if l1 != 0 {
		goto k
	}
e:
	m.G0 = b - -64
	return
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+180)))
	p = base.B2i32(E != 1)
	goto h
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s-2))))
	if O&96 != 0 {
		goto l
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	Q = 181
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
	u = 1
	v = l3 - l2 + u
	w = l2 - u
m:
	i = 1
	j = v - i
	k = w + i
	R = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[109]))))
	if S&i != 0 {
		v = j
		w = k
		goto m
	}
	x = 1
	l = l3 - x
	y = j + x
	A = base.I64_extend_i32_s(j) + 2
n:
	B = A - 1
	n = 1
	h = y - n
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[109]))))
	if U&n != 0 {
		l = l - n
		y = h
		A = B
		goto n
	}
	c = Fn19943(m, d, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8192
	X = Fn20565(m, d, f+-56, 1, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+356))
	if uint32(Z) <= uint32(c) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+348))
	if uint32(aa) <= uint32(c) {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+352))
	if uint32(c) < uint32(ac) {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = c
b:
	Fn20557(m, l0, g, t, X)
	a = m.M
	aq = m.ExcPending
	if aq == 0 {
		goto c
	}
a:
	return
l:
	Fn19984(m, l0, 8674138, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
o:
	if h != 0 {
		goto r
	}
s:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(W)
	goto p
r:
	base.MemoryCopy(m, c, k, h)
	goto s
f:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+528))
	if ae != 0 {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, _consts[110]))
	if ag != 0 {
		goto u
	}
v:
	ao = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ao].(func(*base.Module, int32))(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto b
q:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = c
	goto b
t:
	Fn19923(m, d, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto b
u:
	ah = *(*int32)(unsafe.Add(a, _consts[112]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25704416
	al = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = al - ai
	am = 25704452
	an = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = an - 1
	goto v
i:
	ar = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(ar)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14107
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14108
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 != 0 {
		goto w
	}
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+220)) = uint8(z)
	goto j
w:
	as = Fn20528(m, f+-56, l1)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto x
k:
	Fn19924(m, d, l1)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var L, v, az, d, b, N, aA, aB, j, aC, aD, w, k, O, aE, aF int32
	var x, l, y, z, P, e, Q, aG, R, S, aH, T, aI, aJ, U, i int32
	var n, V, W, X, A, aK, Y, Z, o, aL, aa, ab, ac, ad, aM, aN int32
	var B, C, D, ae, aO, aP, af, ag, ah, ai, p, aj, aQ, aR, E, F int32
	var G, ak, aS, aT, al, am, c, aU, q, an, aV, aW, f, g, ao, H int32
	var r, I, aX, aY, J, ap, s, aZ, aq, K, ar, t, a0, as, a1, a2 int32
	var at, u, au, a3, av, aw, ax, ay, a4, a5, a6, a7, h, a8 int32
	L = l2
	v = 0
	az = m.G0
	d = az - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if b == v {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if N&4 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N | 4
	if l1 == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= 0 {
		goto b
	}
	l = v
	y = v
	z = -1
q:
	P = l1 + 8 + y<<4
r:
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = e + 12
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if aG&32 != 0 {
		P = Q
		goto r
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch R - 114 {
	case 0:
		goto s
	default:
		U = R
	case 4:
		T = e
		goto j
	}
t:
	if U != 60 {
		f = l
		g = z
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = 0
	if i == n {
		o = n
		goto k
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if V == 0 {
		o = n
		goto k
	}
	W = V
	X = n
	A = i + 1
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(W&255)+uint32(_consts[115]))))
	Y = aK + X
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if Z != 0 {
		W = Z
		X = Y
		A = A + 1
		goto u
	}
	o = Y
k:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(b)+34)))
	aa = o & 255
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+o&15)+64)))
	ad = ab + ac*12
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+7)))
	if aa != aM {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = aN
	C = i
v:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if D == ae {
		goto w
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[115]))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[115]))))
	if aO != aP {
		goto l
	}
x:
	af = 1
	B = B + af
	C = C + af
	goto v
d:
	m.G0 = d + 32
	return
y:
	h = 0
	Fn20491(m, l0, h, h, h, l1, L, h, h, l4, h, 2)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto d
e:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn20133(m, a6, l1)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto d
g:
	if l1 == 0 {
		goto d
	}
	goto e
o:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	Fn19984(m, l0, 8407740, d+16)
	a = m.M
	aB = m.ExcPending
	if aB == 0 {
		goto g
	}
a:
	return
b:
	if l3 == 0 {
		goto y
	}
	Fn19984(m, l0, 9011630, 0)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	goto g
h:
	if H == 0 {
		goto b
	}
	if r == 0 {
		goto b
	}
	if l4 == 1 {
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if aX&-16 != 64 {
		goto b
	}
	if l1 == 0 {
		goto f
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(aY) < 2 {
		goto f
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ap == J {
		K = J
		goto m
	}
	s = ap
z:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+5)))
	if aZ&32 == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if aq != 0 {
		s = aq
		goto z
	}
	K = J
m:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	if ar == 0 {
		goto f
	}
	t = ar
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if K == a0 {
		goto C
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if as != 0 {
		t = as
		goto B
	}
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+42)) = uint8(L)
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(I)
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 | l3<<3
	if l1 == 0 {
		goto d
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+218)) = uint8(a2)
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	if at <= 0 {
		goto e
	}
	u = l1 + 16
	au = at
D:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if a3&32 == 0 {
		goto E
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aw == 3 {
		goto F
	}
	ax = 9021567
G:
	if aw != 0 {
		goto H
	}
	ay = 9020437
I:
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	Fn19984(m, l0, 8569352, d)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto e
p:
	j = 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(b)+34)))
	w = aD - j
	k = aC + w*12
	O = int32(*(*uint16)(unsafe.Add(a, uint32(k)+10)))
	aE = O | j
	*(*uint16)(unsafe.Add(a, uint32(k)+10)) = uint16(aE)
	if O&96 == 0 {
		H = j
		r = k
		I = w
		goto h
	}
	Fn19984(m, l0, 9011578, 0)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	H = j
	r = k
	I = w
	goto h
J:
	H = base.B2i32(x == 1)
	r = f
	I = g
	goto h
c:
	ao = y + 1
	if ao != x {
		l = f
		y = ao
		z = g
		goto q
	}
	goto J
j:
	aI = 60
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	U = aJ
	goto t
s:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aH != 118 {
		f = l
		g = z
		goto c
	}
	T = S
	goto j
K:
	if c < 0 {
		f = l
		g = c
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = aU + c*12
	an = int32(*(*uint16)(unsafe.Add(a, uint32(q)+10)))
	aV = an | 1
	*(*uint16)(unsafe.Add(a, uint32(q)+10)) = uint16(aV)
	if an&96 == 0 {
		f = q
		g = c
		goto c
	}
	Fn19984(m, l0, 9011578, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	f = q
	g = c
	goto c
i:
	goto K
l:
	ag = 1
	ah = base.I32_extend16_s(aL)
	if ah <= ag {
		goto L
	}
	ai = ah
M:
	p = 0
N:
	aj = ab + p*12
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+7)))
	if aQ != aa {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj)))
	E = aR
	F = i
O:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G == ak {
		goto P
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[115]))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[115]))))
	if aS != aT {
		goto n
	}
Q:
	al = 1
	E = E + al
	F = F + al
	goto O
w:
	if D != 0 {
		goto x
	}
	c = ac
	goto i
L:
	ai = ag
	goto M
R:
	c = -1
	goto i
n:
	am = p + 1
	if am != ai {
		p = am
		goto N
	}
	goto R
P:
	if G != 0 {
		goto Q
	}
	c = p
	goto i
A:
	K = s
	goto m
C:
	*(*int32)(unsafe.Add(a, uint32(t))) = b + 32
	goto f
E:
	av = au - 1
	if av != 0 {
		u = u + 16
		au = av
		goto D
	}
	goto e
F:
	ax = 9020437
	goto G
H:
	ay = ax
	goto I
}
func Fn20716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, F, b, i, r, s, G, H, d, I, J, K, L, t, N, O int32
	var j, P, u, v, Q, w, R, g, S, T, U, V, x, k, l, n int32
	var y, W, X, Y, z, A, h, e, o, Z, B, C, D, aa, p, ab int32
	var ac, ad, ae, af, E, q, ag, ah int32
	var c int64
	_ = ae
	f = 0
	F = m.G0
	b = F - 176
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto f
	}
	d = f
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if I != 0 {
		goto b
	}
	J = 44
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(J)
	K = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(K)
	L = 56
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	t = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(t)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b - -64
	if j == 176 {
		goto h
	}
	u = j
i:
	v = u & 255
	if v != 177 {
		goto j
	}
	w = d
k:
	R = *(*int32)(unsafe.Add(a, uint32(w)+20))
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	if g != 1 {
		goto l
	}
m:
	S = Fn20710(m, l0, d, b+4)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = S
c:
	e = d
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&532480 != 0 {
		goto o
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = aa
p:
	if p&255 == 176 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = h
	ab = 176
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o & -8193
d:
	if l3 != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad | 1
	ae = Fn20667(m, l0, b+120, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(q) {
		goto b
	}
	ag = q + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(l0+q<<2)+136)) = E
b:
	if d != 0 {
		goto s
	}
e:
	m.G0 = b + 176
	return
f:
	s = 0
	G = Fn20565(m, i, r, s, s)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		d = G
		goto g
	}
a:
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if j == 139 {
		goto t
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = x + g
	k = x + 1
	if g <= 0 {
		h = k
		goto c
	}
	l = 8
	n = k
	y = g
u:
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(W+l)))
	Fn20666(m, l0, X, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	z = 1
	A = y - z
	if A != 0 {
		l = l + 16
		n = n + z
		y = A
		goto u
	}
	h = k
	goto c
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	u = P
	goto i
j:
	if v != 139 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = Q
	goto k
t:
	U = Fn20709(m, l0, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	h = U
	goto c
o:
	if o&524288 != 0 {
		goto v
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B != 114 {
		p = B
		goto p
	}
	C = e + 12
w:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		e = D
		goto n
	}
	goto d
v:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+20))
	C = Z + 8
	goto w
q:
	m.T0[l3].(func(*base.Module, int32, int32, int32, int32))(m, l0, b+120, l2, l4)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto r
s:
	Fn19924(m, i, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, S, b, j, T, U, V, d, k, e, c, u, W, X, v, w int32
	var Y, Z, x, y, l, h, z, aa, A, n, o, p, B, ab, ac, C int32
	var D, E, ad, ae, F, af, ag, i, G, H, I, J, K, ah, ai, aj int32
	var L, ak, q, r, N, al, am, an, ao, ap, aq, ar, O, P, as, Q int32
	var at, R, au, av, f, g int32
	var s int64
	_ = ap
	t = 0
	S = m.G0
	b = S - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t < T {
		goto j
	}
	R = b
k:
	au = Fn20762(m, j, l1, l2, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	f = au
	g = R
b:
	m.G0 = g + 48
	return f
j:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	d = l2 + 8
	k = t
l:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto c
	}
	c = e
m:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&532480 == 0 {
		goto f
	}
	if u&524288 != 0 {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X != 114 {
		goto f
	}
	v = c + 12
o:
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		c = w
		goto m
	}
c:
	Q = k + 1
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Q < at {
		d = d + 16
		k = Q
		goto l
	}
	R = b
	goto k
p:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if Y != 71 {
		goto q
	}
r:
	ad = Fn20636(m, c, b+12, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		goto s
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 4294901760 < uint32(F-65536) {
		J = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	Fn19984(m, j, 8959430, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	i = c
t:
	G = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if G&3 == 0 {
		goto u
	}
v:
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if I != 0 {
		i = I
		goto t
	}
	f = 1
	g = b
	goto b
f:
	goto p
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)+20))
	v = W + 8
	goto o
s:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(ah)
	ai = Fn20556(m, l0, e)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto w
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if ak <= 0 {
		goto c
	}
	q = 8
	r = 0
	N = L
x:
	al = *(*int32)(unsafe.Add(a, uint32(q+N)))
	am = Fn20718(m, 0, e, al, -1)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto y
	}
z:
	O = r + 1
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if O < as {
		q = q + 16
		r = O
		N = P
		goto x
	}
	goto c
A:
	K = 1
	if G&1073741824 != 0 {
		f = K
		g = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+68)) = H
	f = K
	g = b
	goto b
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(J)
	goto c
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if Z != 60 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y <= 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = 0
B:
	z = x + 8 + h<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z)+9)))
	if aa&3 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto C
	}
	if l == 0 {
		goto d
	}
	n = A
	o = l
D:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == B {
		goto E
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[115]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[115]))))
	if ab != ac {
		goto d
	}
F:
	C = 1
	n = n + C
	o = o + C
	goto D
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto r
d:
	E = h + 1
	if E != y {
		h = E
		goto B
	}
	goto e
h:
	D = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	J = D
	goto g
C:
	if l == 0 {
		goto h
	}
	goto d
E:
	if p != 0 {
		goto F
	}
	goto h
a:
	return 0
u:
	H = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if 0 < H {
		goto A
	}
	goto v
w:
	f = 1
	g = b
	goto b
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if ao != 0 {
		goto G
	}
i:
	ar = r + 1
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(ar)
	goto z
G:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 14158
	ap = Fn20528(m, b+16, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn21077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, H, b, h, I, J, K, t, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, l, c, Y, Z, u, v, n, aa, w, ab, x, y int32
	var ac, d, z, ad, A, B, C, ae, af, ag, D, i, o, E, p, ah int32
	var ai, aj, ak, F, f, al, am, an, ao, ap, aq, e, ar, as, j, q int32
	var at, au, k int32
	var av, aw, G, ax, r int64
	var s float64
	_, _, _, _ = S, U, ao, ap
	g = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 17179873234
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1048576
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 17179869200
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	av = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = av
	h = Fn21060(m, b+40, 9267575, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if h == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	L = Fn19971(m, K, h, -1, 128, t, b+44, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[110]))
	if O != 0 {
		goto j
	}
k:
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[W].(func(*base.Module, int32))(m, h)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	l = L
l:
	if l != 0 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Y = Fn19972(m, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 100 {
		goto n
	}
	j = g
o:
	q = Fn19978(m, c)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	if 4294967293 < uint32(j-6) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 21474836484
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn21098(m, l0, 9268256, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	k = 1
c:
	m.G0 = b + 48
	return k
a:
	return 0
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = J
	goto l
j:
	P = *(*int32)(unsafe.Add(a, _consts[112]))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = 25704416
	T = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = T - Q
	U = 25704452
	V = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = V - 1
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	k = l
	goto c
n:
	u = g
p:
	v = 23768744
	n = Fn19994(m, c, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if c == 0 {
		d = v
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if w == 0 {
		goto f
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(c)+144)))
	if uint32(ab) < 2 {
		goto f
	}
	d = w + 40
e:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if z&8192 != 0 {
		goto q
	}
r:
	if c != 0 {
		goto s
	}
t:
	if n == 0 {
		goto g
	}
	i = 0
u:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i+n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[116]))))
	if o == E {
		goto v
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[115]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[115]))))
	if ah != ai {
		goto g
	}
w:
	i = i + 1
	goto u
x:
	j = e
	goto o
f:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 25
	*(*int32)(unsafe.Add(a, uint32(x)+64)) = y
	Fn19992(m, x, y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	d = v
	goto e
q:
	ad = z&40959 | 16384
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(ad)
	goto r
s:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if B == 0 {
		goto y
	}
z:
	af = Fn19983(m, A, B)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	D = af
A:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D
	goto t
y:
	C = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if ae == C {
		D = C
		goto A
	}
	goto z
b:
	ar = Fn19972(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 100 {
		u = e
		goto p
	}
	goto x
g:
	ap = Fn21099(m, l0, n, d, b+36)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	e = u
	goto b
B:
	if p&8 != 0 {
		goto C
	}
	G = 0
	if p&18 == 0 {
		r = G
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj == 0 {
		r = G
		goto h
	}
	ak = m.G0
	F = 16
	f = ak - F
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	ao = Fn20109(m, al, f+8, am, an)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + F
	r = ax
h:
	e = base.I32_wrap_i64(r)
	goto b
v:
	if o != 0 {
		goto w
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	if p&36 == 0 {
		goto B
	}
	aw = *(*int64)(unsafe.Add(a, uint32(d)))
	e = base.I32_wrap_i64(aw)
	goto b
C:
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_lt(s, float64(-9.223372036854775e+18)) != 0 {
		goto D
	}
	if base.F64_gt(s, float64(9.223372036854775e+18)) != 0 {
		goto E
	}
	e = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
	goto b
D:
	e = 0
	goto b
E:
	e = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = j
	if q != 0 {
		k = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1
	k = 0
	goto c
}
func Fn21091(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var s, I, d, J, K, t, u, L, b, N, O, e, P, Q, R, S int32
	var T, j, c, U, v, w, x, k, y, z, l, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, n, A, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, B, aq, ar, f, as, at, au, C, av, aw, D, E, g, ax int32
	var o, ay, az, aA, aB, aC, aD, aE, aF, aG, p, aH, F, aI, q, aJ int32
	var aK, aL, aM, aN, r, aO, aP, h int32
	var G, i, aQ, aR, H int64
	_, _, _, _, _, _, _, _ = Z, ab, ak, am, aB, aD, aF, aO
	s = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+56))
	if K == s {
		goto i
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	u = Fn21065(m, l0, 7, d+12, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if u != 0 {
		h = u
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	N = Fn20092(m, b, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if P&144 != 0 {
		goto j
	}
	R = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(R)
	*(*int64)(unsafe.Add(a, uint32(e))) = l1
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+40))
	if T != 0 {
		goto k
	}
l:
	aQ = int64(*(*int32)(unsafe.Add(a, uint32(l2)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	av = Fn20092(m, b, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av != 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	E = 0
	g = Fn19988(m, D+40, C, aQ, E, E)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(o)+84)))
	*(*uint8)(unsafe.Add(a, uint32(D)+58)) = uint8(ay)
	if g != 0 {
		goto m
	}
n:
	aD = Fn19972(m, b)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	aR = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < aR {
		goto p
	}
q:
	F = Fn19982(m, b)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(aJ)
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	aK = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(aK)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
	if F == q {
		goto r
	}
e:
	aM = Fn19983(m, p, F)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	r = aM
f:
	aO = Fn20092(m, b, 1)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	h = r
b:
	m.G0 = d + 16
	return h
i:
	h = s
	goto b
a:
	return 0
j:
	Fn19987(m, e, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn21081(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v - w
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if w < v {
		i = G
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < x {
		goto t
	}
u:
	ag = *(*int32)(unsafe.Add(a, _consts[110]))
	if ag != 0 {
		goto v
	}
w:
	ao = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ao].(func(*base.Module, int32))(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	i = G
g:
	B = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	aq = Fn20092(m, b, 2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(f)+97)))
	if as&144 != 0 {
		goto x
	}
	au = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+96)) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = i
h:
	if B != 0 {
		h = B
		goto b
	}
	goto l
s:
	i = 0
	goto g
t:
	k = c + 40
	y = 0
	z = x
y:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		goto z
	}
	n = z
A:
	A = y + 1
	if A < n {
		k = k + 12
		y = A
		z = n
		goto y
	}
	goto u
z:
	V = *(*int32)(unsafe.Add(a, _consts[110]))
	if V != 0 {
		goto B
	}
C:
	ad = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ad].(func(*base.Module, int32))(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = af
	goto A
B:
	W = *(*int32)(unsafe.Add(a, _consts[112]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 25704416
	aa = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = aa - X
	ab = 25704452
	ac = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ac - 1
	goto C
v:
	ah = *(*int32)(unsafe.Add(a, _consts[112]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25704416
	al = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = al - ai
	am = 25704452
	an = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = an - 1
	goto w
x:
	Fn19987(m, f+80, i)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto h
d:
	aF = Fn19972(m, b)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
	r = 0
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = g
	Fn19992(m, o, g)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = Fn19983(m, aA, g)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto n
p:
	Fn19981(m, p, b)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto q
r:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if aL == 0 {
		r = 0
		goto f
	}
	goto e
	goto e
}
func Fn21218(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, ac, e, ad, ae, C, af, d, ag, D, r, ah, ai, s, aj, E int32
	var F, b, c, v, G, ak, H, I, J, K, al, am, L, f, N, O int32
	var g, t, k, an, P, h, ao, l, w, x, n, Q, ap, i, R, S int32
	var o, y, T, aq, ar, z, A, as, U, V, B, j, W, X, at, au int32
	var av, aw, Y, p, q, ax, Z int32
	var aa, ay, az, aA, aB, aC, aD, ab int64
	u = 0
	ac = m.G0
	e = ac - 16
	m.G0 = e
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if C != 0 {
		goto i
	}
	d = 0
j:
	ag = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if D == 0 {
		goto k
	}
	b = D
l:
	if d <= 0 {
		goto m
	}
	c = b + 8
	v = 0
n:
	G = Fn21229(m, l0, v, e+12, e+8)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if G != 0 {
		Y = G
		goto d
	}
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = aa
	H = 8
	I = c + H
	*(*int64)(unsafe.Add(a, uint32(I))) = aa
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c-4))) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c-H))) = K
	al = Fn21158(m, K, J, c, I)
	a = m.M
	if al != 0 {
		goto o
	}
p:
	L = v + 1
	if L < d {
		c = c + 24
		v = L
		goto n
	}
	f = u
e:
	N = -1
	O = 0
	if d != 1 {
		goto q
	}
	x = O
	n = N
r:
	Q = b + x*24
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+13)))
	if ap != 0 {
		i = n
		goto c
	}
	if 0 <= n {
		goto s
	}
t:
	i = x
c:
	R = 0
	if i < R {
		p = R
		q = f
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	o = f + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if y <= o {
		goto u
	}
	U = S
v:
	V = 12
	B = U + o*V
	*(*int32)(unsafe.Add(a, uint32(B-V))) = i
	j = b + i*24
	ab = *(*int64)(unsafe.Add(a, uint32(j)+16))
	W = 2147483647
	*(*int32)(unsafe.Add(a, uint32(B-4))) = base.I32_wrap_i64(ab) & W
	X = base.I32_wrap_i64(int64(uint64(ab)>>32)) & W
	*(*int32)(unsafe.Add(a, uint32(B-8))) = X
	if ag <= X {
		goto w
	}
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	av = Fn21158(m, at, au, j+8, j+16)
	a = m.M
	if av == 0 {
		f = o
		goto e
	}
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+13)) = uint8(aw)
	f = o
	goto e
i:
	af = *(*int32)(unsafe.Add(a, uint32(C)+16))
	d = af
	goto j
f:
	m.G0 = e + 16
	return Z
k:
	r = d * 24
	ah = Fn19928(m)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == 0 {
		goto x
	}
y:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = E
	if r != 0 {
		goto z
	}
	F = E
A:
	Z = F
	goto f
B:
	if r != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
	b = s
	goto l
a:
	return 0
x:
	s = Fn19930(m, base.I64_extend_i32_u(r))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if s != 0 {
		goto B
	}
	goto y
z:
	F = 7
	goto A
C:
	base.MemoryFill(m, s, int32(0), r)
	goto D
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = q
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ax & -9
	Z = p
	goto f
d:
	p = Y
	q = u
	goto b
m:
	Y = u
	goto d
o:
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c+5))) = uint8(am)
	goto p
q:
	g = b + 40
	t = O
	k = N
E:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g-27))))
	if an != 0 {
		h = k
		goto g
	}
	if 0 <= k {
		goto F
	}
G:
	h = t
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	if ao != 0 {
		l = h
		goto h
	}
	if 0 <= h {
		goto H
	}
I:
	l = t + 1
h:
	w = t + 2
	if d&2147483646 != w {
		g = g + 48
		t = w
		k = l
		goto E
	}
	if d&1 == 0 {
		i = l
		goto c
	}
	x = w
	n = l
	goto r
F:
	P = 24
	ay = *(*int64)(unsafe.Add(a, uint32(g-P)))
	az = *(*int64)(unsafe.Add(a, uint32(b+k*P)+16))
	if az <= ay {
		h = k
		goto g
	}
	goto G
H:
	aA = *(*int64)(unsafe.Add(a, uint32(g)))
	aB = *(*int64)(unsafe.Add(a, uint32(b+h*24)+16))
	if aB <= aA {
		l = h
		goto h
	}
	goto I
s:
	aC = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	aD = *(*int64)(unsafe.Add(a, uint32(b+n*24)+16))
	if aD <= aC {
		i = n
		goto c
	}
	goto t
u:
	T = 7
	aq = Fn19928(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq != 0 {
		p = T
		q = f
		goto b
	}
	if y != 0 {
		goto J
	}
	z = 32
K:
	A = Fn19932(m, S, base.I64_extend_i32_u(z*12))
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if A == 0 {
		p = T
		q = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = A
	U = A
	goto v
J:
	z = y << 1
	goto K
w:
	p = 267
	q = o
	goto b
}
func Fn21296(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var I, J, q, K, r, c, s, d, e, i, L, N, O, t, P, Q int32
	var R, S, u, T, j, v, U, V, w, k, l, x, W, X, n, y int32
	var Y, Z, b, aa, z, A, ab, ac, ad, o, ae, B, af, ag, C, ah int32
	var ai, aj, D, ak, al, E, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, F, aD, G, f, aE, H, aF, aG, g int32
	var h, p, aH int32
	var aI int64
	_, _, _, _, _ = N, an, au, aw, aF
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	q = l0 + 112
	K = base.I32_rem_u_s(base.I32_wrap_i64(l1), int32(97))
	r = *(*int32)(unsafe.Add(a, uint32(q+K<<2)))
	if r != 0 {
		goto k
	}
l:
	d = l0 + 72
	e = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if e != 0 {
		goto m
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = Fn20111(m, Q, R, S, 8999763, l1, 0, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if u == 0 {
		goto d
	}
	j = u
o:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	if j == 1 {
		goto p
	}
	v = j
q:
	f = v
b:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	H = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	aF = Fn20134(m, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	g = H
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	p = h
e:
	aH = m.G0
	m.G0 = aH + 32
	return p
j:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = G
	h = 0
	goto c
d:
	if l1 <= 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if l == k {
		n = k
		goto g
	}
	x = 0
	W = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if W == x {
		n = x
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	n = X
g:
	if w != n {
		g = k
		h = 267
		goto c
	}
	y = 7
	Y = Fn19928(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		f = y
		goto b
	}
	b = Fn19930(m, base.I64_extend_i32_u(w+32))
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if b == 0 {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1
	A = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ab + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn20136(m, ac, A, ad, z, 14065)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if l1 != 1 {
		goto h
	}
	if o != 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	C = af<<8 | ag
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	if uint32(C) <= 39 {
		goto i
	}
s:
	E = 267
t:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	an = Fn20134(m, am)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ap - 1
	aq = *(*int32)(unsafe.Add(a, _consts[110]))
	if aq != 0 {
		goto u
	}
v:
	ay = *(*int32)(unsafe.Add(a, _consts[111]))
	m.T0[ay].(func(*base.Module, int32))(m, b)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	g = 0
	h = E
	goto c
w:
	if l2 != 0 {
		goto x
	}
y:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V + 1
	G = c
	goto f
k:
	c = r
z:
	aI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aI == l1 {
		goto w
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if s != 0 {
		c = s
		goto z
	}
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	i = Fn20142(m, e, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	N = Fn20134(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 7
	if i == t {
		p = t
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P != 0 {
		j = i
		goto o
	}
	goto n
a:
	return 0
p:
	v = 267
	goto q
x:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if l2 != U {
		p = 267
		goto e
	}
	goto y
r:
	f = 267
	goto b
A:
	if l2 != 0 {
		goto B
	}
C:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = base.I32_rem_u_s(aB, int32(97))
	F = q + aC<<2
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(F))) = b
	G = b
	goto f
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	aj = base.I32_div_s(ah-4, ai)
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	if ak<<8|al <= aj {
		goto A
	}
	goto s
h:
	if o != 0 {
		E = o
		goto t
	}
	goto i
u:
	ar = *(*int32)(unsafe.Add(a, _consts[112]))
	as = m.T0[ar].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = 25704416
	av = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = av - as
	aw = 25704452
	ax = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, _consts[114])) = ax - 1
	goto v
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = aA + 1
	goto C
}
func Fn21513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var N, b, O, P, x, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var d, ab, ac, y, o, p, q, z, e, g, r, ad, A, B, C, D int32
	var ae, af, ag, ah, E, ai, aj, ak, i, al, c, am, an, ao, ap, aq int32
	var ar, as, at, j, au, av, aw, ax, ay, az, aA, aB, aC, s, F, G int32
	var f, h, t, aD, H, I, J, K, aE, aF, aG, aH, L, u, k, aI int32
	var aJ, aK int32
	var l, v, n, w int64
	_, _, _, _, _ = ag, av, ay, aB, aG
	N = m.G0
	b = N - 2112
	m.G0 = b
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if O&8 == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if P != 0 {
		goto k
	}
	if 2 < uint32(l1) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if E != 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, _consts[117]))
	if ak <= 0 {
		goto g
	}
m:
	i = b - -64
	al = m.G0
	c = al - 48
	m.G0 = c
	n = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	w = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= w {
		goto n
	}
	if 0 <= n {
		goto o
	}
	as = Fn21683(m, i, 2048, 9294967, 0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	j = as
h:
	m.G0 = c + 48
	au = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	av = Fn27978(m, b - -64, j, 1, au)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
g:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	ay = Fn27978(m, l1*3+23798880, 2, 1, ax)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	aB = Fn27978(m, l2, l3, 1, aA)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	m.G0 = b + 2112
	return
j:
	L = b + 56
	u = int32(*(*uint16)(unsafe.Add(a, uint32(L)+4)))
	if u == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(L)))
	if k == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI != 764702 {
		goto c
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(k)+84)))
	if uint32(aJ) < uint32(u) {
		goto c
	}
	aK = u - 1
	*(*uint16)(unsafe.Add(a, uint32(k)+84)) = uint16(aK)
c:
	goto f
b:
	s = b + 56
	F = 0
	G = 16390
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(F)
	if l0 == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(f)+84)))
	if h == 0 {
		goto p
	}
	t = h << 1
q:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(t+(f+84)))))
	if G == aD {
		goto d
	}
	H = t - 2
	if H != 0 {
		t = H
		goto q
	}
	if 14 < uint32(h) {
		goto d
	}
	I = h
r:
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(f+I<<(uint(J)%32))+86)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	K = h + J
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(K)
d:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3, aE)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto j
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto s
	}
	if 2047 < uint32(l3) {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	if S <= 0 {
		goto b
	}
t:
	l = *(*int64)(unsafe.Add(a, uint32(l0)+1528))
	v = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if 0 <= v {
		goto u
	}
	if 0 <= l {
		goto v
	}
	Z = Fn21683(m, b - -64, 2048, 9294967, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = Z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	ab = Fn21683(m, b - -64 + d, 2048-d, 8558284, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	y = ab + d
	if 2047 <= uint32(y) {
		goto w
	}
	o = y
x:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(b - -64 + o))) = uint8(p)
	q = b + 56
	z = 16390
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(p)
	if l0 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if g == 0 {
		goto y
	}
	r = g << 1
z:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(r+(e+84)))))
	if z == ad {
		goto e
	}
	A = r - 2
	if A != 0 {
		r = A
		goto z
	}
	if 14 < uint32(g) {
		goto e
	}
	B = g
A:
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(e+B<<(uint(C)%32))+86)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	D = g + C
	*(*uint16)(unsafe.Add(a, uint32(e)+84)) = uint16(D)
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(D)
e:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	ag = m.T0[af].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b - -64, o, ae)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto j
s:
	if 2047 < uint32(l3) {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if Q <= 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[117]))
	if 0 < R {
		goto t
	}
	goto b
u:
	if 0 <= l {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	V = Fn21683(m, b - -64, 2048, 9294974, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	d = V
	goto i
B:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	T = Fn21683(m, b - -64, 2048, 9295017, b+16)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		d = T
		goto i
	}
a:
	return
v:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	X = Fn21683(m, b - -64, 2048, 9295007, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = X
	goto i
w:
	*(*int32)(unsafe.Add(a, uint32(b)+2107)) = 170798638
	o = 2047
	goto x
y:
	B = p
	goto A
l:
	ai = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if ai <= 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, _consts[117]))
	if 0 < aj {
		goto m
	}
	goto g
n:
	if 0 <= n {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w
	ao = Fn21683(m, i, 2048, 9294974, c+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	j = ao
	goto h
C:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	am = Fn21683(m, i, 2048, 9295017, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	j = am
	goto h
o:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	aq = Fn21683(m, i, 2048, 9295007, c+32)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	j = aq
	goto h
p:
	I = F
	goto r
}
func Fn21746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aM, bx, e, by, bz, bA, j, bB, bC, bD, z, bE, aN, bF, A, aO int32
	var aP, bG, i, aQ, aR, bH, aS, b, B, aT, h, aU, bI, f, aV, bJ int32
	var aW, aX, g, C, aY, D, E, F, G, aZ, bK, bL, bM, a0, H, I int32
	var l, a1, J, K, L, bN, bO, bP, n, N, a2, O, P, Q, R, a3 int32
	var bQ, bR, bS, a4, S, T, o, a5, U, V, W, bT, bU, bV, p, X int32
	var a6, Y, Z, aa, ab, a7, bW, bX, bY, a8, ac, ad, q, a9, ae, af int32
	var ag, bZ, b0, b1, r, ah, ba, ai, aj, ak, al, bb, b2, b3, b4, bc int32
	var am, an, s, bd, ao, ap, aq, b5, b6, b7, t, ar, be, as, at, au int32
	var av, bf, b8, b9, ca, bg, aw, ax, u, bh, ay, az, aA, cb, cc, cd int32
	var v, aB, bi, aC, aD, aE, aF, bj, ce, cf, cg, bk, aG, aH, w, bl int32
	var aI, aJ, aK, ch, ci, cj, x, bm, bn, k, y, bo, aL, bp, ck, bq int32
	var br, bs, bt, bu, bv, bw, c, d int32
	aM = 0
	bx = m.G0
	e = bx - 16
	m.G0 = e
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if by == 1 {
		goto t
	}
	j = l0 + 12
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bB != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bE == 0 {
		b = z
		goto c
	}
w:
	aN = e + 8
	bF = *(*int32)(unsafe.Add(a, uint32(aN)))
	A = bF
x:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(aO != 32)&base.B2i32(aO != 9) == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	i = bG
z:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aQ != 13 {
		goto A
	}
	aS = i + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aS
	i = aS
	goto z
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	m.G0 = e + 16
	return d
t:
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+32)) = uint8(bz)
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = bA
	d = aM
	goto a
u:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(bD)
	goto v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if B != 0 {
		goto B
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bw
	c = b
	d = bw
	goto a
C:
	b = i + 1
	goto c
y:
	aP = A + 1
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP
	A = aP
	goto x
A:
	if aQ != 10 {
		b = i
		goto c
	}
	aR = i + 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aR
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if bH != 0 {
		goto w
	}
	goto C
B:
	if B != 34 {
		goto D
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bm != 0 {
		goto E
	}
	bt = b + 1
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	c = bt
	d = 2
	goto a
D:
	aT = B
	h = aM
G:
	switch aT & 255 {
	case 0, 9, 10, 13, 32:
		goto H
	default:
	}
	aU = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b+h+aU))))
	aT = bI
	h = h + aU
	goto G
H:
	f = b + h
	if l1 != 0 {
		goto I
	}
	if h != 0 {
		goto J
	}
	g = 2
K:
	switch h - 5 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 8
	c = f
	d = g
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	aV = Fn22169(m, j, b, h)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto l
	}
	if aV == 27 {
		goto P
	}
	aW = 2
Q:
	if aV != 0 {
		goto R
	}
	aX = 0
S:
	c = f
	d = aX
	goto a
l:
	return 0
P:
	aW = 4
	goto Q
R:
	aX = aW
	goto S
J:
	g = 0
	goto K
M:
	aB = 8771826
	bi = 6
	if b == 0 {
		goto T
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aC == 0 {
		goto U
	}
	aD = b + 1
	aE = aB
	aF = bi
	bj = aC
V:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[118]))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[118]))))
	if ce != cg {
		goto W
	}
	bk = 1
	aG = aE + bk
	aH = aF - bk
	w = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if w == 0 {
		aI = aG
		aJ = w
		aK = aH
		goto m
	}
	bl = 1
	if aF != bl {
		aD = aD + bl
		aE = aG
		aF = aH
		bj = w
		goto V
	}
	aI = aG
	aJ = w
	aK = aH
m:
	if aK == 0 {
		goto X
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[118]))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[118]))))
	x = base.B2i32(ch == cj)
d:
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 7
	c = f
	d = g
	goto a
O:
	ar = 8878296
	be = 8
	if b == 0 {
		goto Y
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as == 0 {
		goto Z
	}
	at = b + 1
	au = ar
	av = be
	bf = as
aa:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[118]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[118]))))
	if b8 != ca {
		goto ab
	}
	bg = 1
	aw = au + bg
	ax = av - bg
	u = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if u == 0 {
		ay = aw
		az = u
		aA = ax
		goto n
	}
	bh = 1
	if av != bh {
		at = at + bh
		au = aw
		av = ax
		bf = u
		goto aa
	}
	ay = aw
	az = u
	aA = ax
n:
	if aA == 0 {
		goto ac
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[118]))))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+uint32(_consts[118]))))
	v = base.B2i32(cb == cd)
e:
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 6
	c = f
	d = g
	goto a
L:
	ah = 8674815
	ba = 5
	if b == 0 {
		goto ad
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ai == 0 {
		goto ae
	}
	aj = b + 1
	ak = ah
	al = ba
	bb = ai
af:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[118]))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[118]))))
	if b2 != b4 {
		goto ag
	}
	bc = 1
	am = ak + bc
	an = al - bc
	s = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if s == 0 {
		ao = am
		ap = s
		aq = an
		goto o
	}
	bd = 1
	if al != bd {
		aj = aj + bd
		ak = am
		al = an
		bb = s
		goto af
	}
	ao = am
	ap = s
	aq = an
o:
	if aq == 0 {
		goto ah
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[118]))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[118]))))
	t = base.B2i32(b5 == b7)
f:
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 5
	c = f
	d = g
	goto a
N:
	C = 8819323
	aY = 7
	if b == 0 {
		goto ai
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D == 0 {
		goto aj
	}
	E = b + 1
	F = C
	G = aY
	aZ = D
ak:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[118]))))
	if bK != bM {
		goto al
	}
	a0 = 1
	H = F + a0
	I = G - a0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if l == 0 {
		J = H
		K = l
		L = I
		goto p
	}
	a1 = 1
	if G != a1 {
		E = E + a1
		F = H
		G = I
		aZ = l
		goto ak
	}
	J = H
	K = l
	L = I
p:
	if L == 0 {
		goto am
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[118]))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+uint32(_consts[118]))))
	n = base.B2i32(bN == bP)
g:
	if n != 0 {
		goto an
	}
	N = 8472840
	a2 = 7
	if b == 0 {
		goto ao
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O == 0 {
		goto ap
	}
	P = b + 1
	Q = N
	R = a2
	a3 = O
aq:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[118]))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+uint32(_consts[118]))))
	if bQ != bS {
		goto ar
	}
	a4 = 1
	S = Q + a4
	T = R - a4
	o = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if o == 0 {
		U = S
		V = o
		W = T
		goto q
	}
	a5 = 1
	if R != a5 {
		P = P + a5
		Q = S
		R = T
		a3 = o
		goto aq
	}
	U = S
	V = o
	W = T
q:
	if W == 0 {
		goto as
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[118]))))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[118]))))
	p = base.B2i32(bT == bV)
h:
	if p != 0 {
		goto at
	}
	X = 8455831
	a6 = 7
	if b == 0 {
		goto au
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y == 0 {
		goto av
	}
	Z = b + 1
	aa = X
	ab = a6
	a7 = Y
aw:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+uint32(_consts[118]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[118]))))
	if bW != bY {
		goto ax
	}
	a8 = 1
	ac = aa + a8
	ad = ab - a8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if q == 0 {
		ae = ac
		af = q
		ag = ad
		goto r
	}
	a9 = 1
	if ab != a9 {
		Z = Z + a9
		aa = ac
		ab = ad
		a7 = q
		goto aw
	}
	ae = ac
	af = q
	ag = ad
r:
	if ag == 0 {
		goto ay
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[118]))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+uint32(_consts[118]))))
	r = base.B2i32(bZ == b1)
i:
	if r == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 4
	c = f
	d = g
	goto a
ai:
	n = base.B2i32(b|C == 0) & 1
	goto g
aj:
	J = C
	K = D
	L = aY
	goto p
al:
	n = 0
	goto g
am:
	n = 1
	goto g
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 2
	c = f
	d = g
	goto a
ao:
	p = base.B2i32(b|N == 0) & 1
	goto h
ap:
	U = N
	V = O
	W = a2
	goto q
ar:
	p = 0
	goto h
as:
	p = 1
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 3
	c = f
	d = g
	goto a
au:
	r = base.B2i32(b|X == 0) & 1
	goto i
av:
	ae = X
	af = Y
	ag = a6
	goto r
ax:
	r = 0
	goto i
ay:
	r = 1
	goto i
ad:
	t = base.B2i32(b|ah == 0) & 1
	goto f
ae:
	ao = ah
	ap = ai
	aq = ba
	goto o
ag:
	t = 0
	goto f
ah:
	t = 1
	goto f
Y:
	v = base.B2i32(b|ar == 0) & 1
	goto e
Z:
	ay = ar
	az = as
	aA = be
	goto n
ab:
	v = 0
	goto e
ac:
	v = 1
	goto e
T:
	x = base.B2i32(b|aB == 0) & 1
	goto d
U:
	aI = aB
	aJ = aC
	aK = bi
	goto m
W:
	x = 0
	goto d
X:
	x = 1
	goto d
az:
	if bp == 27 {
		goto aA
	}
	bu = 2
aB:
	bv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = bv
	c = k - bv
	d = bu
	goto a
E:
	bn = 0
	k = b + 2
	y = bm
aC:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(y)
	if bn&1 != 0 {
		goto aD
	}
	bo = y & 255
	if bo == 92 {
		bq = 1
		goto s
	}
	if bo != 34 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	c = k
	d = 0
	goto a
aE:
	bt = bs - 1
	goto F
s:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bs = k + 1
	if br != 0 {
		bn = bq
		k = bs
		y = br
		goto aC
	}
	goto aE
j:
	bp = Fn22169(m, j, e+15, 1)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto l
	}
	if bp != 0 {
		goto az
	}
	bq = 0
	goto s
k:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(aL)
	goto j
aF:
	aL = 13
	goto k
aD:
	switch y&255 - 110 {
	case 0:
		aL = 10
		goto k
	default:
		goto j
	case 4:
		goto aF
	case 6:
	}
	aL = 9
	goto k
aA:
	bu = 4
	goto aB
}
func Fn22262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, K, L, N, s, O, P, Q, R, S, g, T, U, V, W, X int32
	var i, j, Y, k, Z, l, n, t, aa, u, v, w, o, ab, ac, ad int32
	var b, c, p, ae, x, af, y, ag, ah, ai, z, A, d, B, C, D int32
	var q, aj, ak, h, al, r, am, E, F, an, ao, G, H, e, f, I int32
	var ap, aq, ar int32
	_ = W
	J = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if J != 0 {
		goto m
	}
	if l3 == 0 {
		goto n
	}
	g = l3
o:
	switch g - 2 {
	case 0:
		goto p
	case 1:
		goto e
	default:
	}
q:
	W = Fn22261(m, l0, l2, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = g
f:
	j = 1
	switch i - 2 {
	case 0:
		goto d
	case 1:
		l = j
		goto g
	default:
		e = j
		f = j
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+804))
	if I != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+804)) = 0
	if f != 0 {
		goto t
	}
h:
	return e
i:
	H = 1
	e = H
	f = H
	goto b
j:
	e = G
	f = 0
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+788))
	switch n {
	case 0:
		goto u
	case 1:
		e = n
		f = l
		goto b
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = n - 1
u:
	u = l0 + 796
	if u == 0 {
		goto c
	}
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+204))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	o = Fn22251(m, l0, v, w, 1, 20)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if o == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+204)) = o
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	*(*int32)(unsafe.Add(a, uint32(l1)+200)) = ad | 512
	b = o + w*20
	c = u
	p = 1
x:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	y = af & 11
	if y == x {
		goto y
	}
	A = y
z:
	d = A
A:
	B = d & (0 - d)
	if d != B {
		d = B ^ d
		goto A
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == 0 {
		goto B
	}
	q = Fn22250(m, l0, C)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	if q == 0 {
		goto C
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		r = h
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, q, al, h)
	r = h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	am = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l1)+208)) = am + 1
	E = b + 20
D:
	F = 1
	if F < p {
		b = E
		c = c + 20
		p = p - F
		goto x
	}
	Fn22247(m, l0, v)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
c:
	G = 2
	goto j
d:
	k = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if Z&32 == 0 {
		e = k
		f = k
		goto b
	}
	l = k
	goto g
E:
	Fn22238(m, l0, 8721721)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	K = Fn22263(m, l0, l2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	s = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, l0+796)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s < 0 {
		goto E
	}
	if s != 0 {
		G = 3
		goto j
	}
	if 1 < l3 {
		i = l3
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if 1 < P {
		goto d
	}
	Fn22239(m, l0, 9158980)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn22240(m, l0, 8533578)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto d
	}
a:
	return 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	g = S
	goto o
e:
	U = Fn22263(m, l0, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U == 0 {
		goto i
	}
	i = g
	goto f
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if T&32 == 0 {
		goto q
	}
	goto e
v:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+788)) = t
	Fn22242(m, l0, 8844093)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = t
	f = l
	goto b
w:
	Fn22243(m, l0, 8533717)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
l:
	Fn22232(m, l0, 8533535)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+217)))
	if ag&128 != 0 {
		goto l
	}
	Fn22240(m, l0, 8663926)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	z = ai & 11
	if z == 0 {
		goto l
	}
	A = z
	goto z
B:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	r = D
	goto k
C:
	Fn22243(m, l0, 8397336)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	E = b
	goto D
r:
	Fn22247(m, l0, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
F:
	Fn22238(m, l0, 8721775)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if aq&32 == 0 {
		goto F
	}
	goto h
	goto h
}
func Fn22279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, X, b, Y, o, p, Z, q, aa, ab, r, ac, ad, ae, s, t int32
	var af, ag, ah, d, ai, u, v, aj, ak, al, w, x, am, y, z, an int32
	var ao, ap, A, B, aq, C, D, ar, as, at, E, F, au, G, H, av int32
	var aw, ax, I, J, ay, K, L, az, aA, aB, N, O, aC, P, Q, aD int32
	var aE, aF, R, S, aG, T, e, aH, aI, aJ, U, V, aK, f, g, h int32
	var i, j, k, l, aL, W, aM, c int32
	n = 0
	X = m.G0
	b = X - 32
	m.G0 = b
	if l0 != 0 {
		goto e
	}
f:
	r = 0
	ac = Fn22261(m, l0, r, r)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		c = n
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	s = ae << 24
	t = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	d = af | ag<<16 | ah<<8 | s
	if base.B2i32(s < t)&base.B2i32(t <= d-1) != 0 {
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	u = ai << 24
	v = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+27)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	w = aj | ak<<16 | al<<8 | u
	x = base.B2i32(u < v) & base.B2i32(v <= w-1)
	if x != 0 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	y = am << 24
	z = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
	A = an | ao<<16 | ap<<8 | y
	B = base.B2i32(y < z) & base.B2i32(z <= A-1)
	if B != 0 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	C = aq << 24
	D = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	E = ar | as<<16 | at<<8 | C
	F = base.B2i32(C < D) & base.B2i32(D <= E-1)
	if F != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	G = au << 24
	H = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	I = av | aw<<16 | ax<<8 | G
	J = base.B2i32(G < H) & base.B2i32(H <= I-1)
	if J != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	K = ay << 24
	L = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	N = az | aA<<16 | aB<<8 | K
	O = base.B2i32(K < L) & base.B2i32(L <= N-1)
	if O != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	P = aC << 24
	Q = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	R = aD | aE<<16 | aF<<8 | P
	S = base.B2i32(P < Q) & base.B2i32(Q <= R-1)
	if S != 0 {
		goto a
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	T = aG << 24
	e = 0
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	U = aH | aI<<16 | aJ<<8 | T
	V = base.B2i32(T < e) & base.B2i32(e <= U-1)
	if V == e {
		goto g
	}
a:
	Fn22242(m, l0, 8892582)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	c = n
c:
	m.G0 = b + 32
	return c
e:
	Fn22254(m, l0, b, 32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	p = 768
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if Z&32 != 0 {
		goto h
	}
	q = base.B2i32(o&2048 == 0)
i:
	if q == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	ab = Fn13342(m, aa, b, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = ab
j:
	goto f
b:
	return 0
h:
	q = base.B2i32(o&p != p)
	goto i
g:
	if V != 0 {
		goto k
	}
	f = U
l:
	if S != 0 {
		goto m
	}
	g = R
n:
	if O != 0 {
		goto o
	}
	h = N
p:
	if J != 0 {
		goto q
	}
	i = I
r:
	if F != 0 {
		goto s
	}
	j = E
t:
	if B != 0 {
		goto u
	}
	k = A
v:
	if x != 0 {
		goto w
	}
	l = w
x:
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+264)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+260)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+252)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+236)) = h
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aL | 4
d:
	W = 3
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+358)))
	if aM&1 != 0 {
		c = W
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+520)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+516)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+500)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+496)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+492)) = h
	c = W
	goto c
k:
	f = 0
	goto l
m:
	g = 0
	goto n
o:
	h = 0
	goto p
q:
	i = 0
	goto r
s:
	j = 0
	goto t
u:
	k = 0
	goto v
w:
	l = 0
	goto x
}
func Fn22670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, ap, z, aq, A, ar, B, C, D, E, F, e, i, G, H, I int32
	var J, K, L, b, c, j, k, q, r, N, as, f, O, at, au, P int32
	var av, aw, ax, l, s, ay, d, n, az, o, aA, Q, p, R, t, aB int32
	var S, aC, aD, T, U, u, aE, aF, aG, v, aH, aI, aJ, V, W, X int32
	var Y, Z, aa, ab, ac, aK, g, h, ad, ae, af, ag, ah, aL, ai, aj int32
	var aM, aN, ak, aO, aP, aQ, al, w, aR, am, aS, an, aT, ao, x, aU int32
	var aV, aW int32
	y = l2 << 2
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y+ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(aq+y)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = ar + l2<<3
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	G = *(*int32)(unsafe.Add(a, uint32(i)+52))
	H = *(*int32)(unsafe.Add(a, uint32(i)+48))
	I = *(*int32)(unsafe.Add(a, uint32(i)+44))
	J = *(*int32)(unsafe.Add(a, uint32(i)+40))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = int32(uint32(K) >> 1)
	if L != 0 {
		b = E
		c = F
		j = D
		k = C
		q = z
		r = A
		N = L
		for {
			as = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
			f = 2
			O = as << (uint(f) % 32)
			at = *(*int32)(unsafe.Add(a, uint32(I+O)))
			au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
			P = au << (uint(f) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(H+P)))
			aw = *(*int32)(unsafe.Add(a, uint32(O+G)))
			ax = *(*int32)(unsafe.Add(a, uint32(P+J)))
			l = e + ax
			s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(l+s))))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ay)
			d = 1
			n = e + (av+aw)>>16
			az = int32(*(*uint8)(unsafe.Add(a, uint32(s+n))))
			*(*uint8)(unsafe.Add(a, uint32(c+d))) = uint8(az)
			o = at + e
			aA = int32(*(*uint8)(unsafe.Add(a, uint32(s+o))))
			Q = 3
			p = 255
			*(*uint8)(unsafe.Add(a, uint32(c+Q))) = uint8(p)
			*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(aA)
			R = 4
			t = int32(*(*uint8)(unsafe.Add(a, uint32(j+d))))
			aB = int32(*(*uint8)(unsafe.Add(a, uint32(l+t))))
			*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(aB)
			S = 5
			aC = int32(*(*uint8)(unsafe.Add(a, uint32(t+n))))
			*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(aC)
			aD = int32(*(*uint8)(unsafe.Add(a, uint32(t+o))))
			T = 7
			*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(p)
			U = 6
			*(*uint8)(unsafe.Add(a, uint32(c+U))) = uint8(aD)
			u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			aE = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aE)
			aF = int32(*(*uint8)(unsafe.Add(a, uint32(u+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(aF)
			aG = int32(*(*uint8)(unsafe.Add(a, uint32(u+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+Q))) = uint8(p)
			*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(aG)
			v = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
			aH = int32(*(*uint8)(unsafe.Add(a, uint32(l+v))))
			*(*uint8)(unsafe.Add(a, uint32(b+R))) = uint8(aH)
			aI = int32(*(*uint8)(unsafe.Add(a, uint32(v+n))))
			*(*uint8)(unsafe.Add(a, uint32(b+S))) = uint8(aI)
			aJ = int32(*(*uint8)(unsafe.Add(a, uint32(v+o))))
			*(*uint8)(unsafe.Add(a, uint32(b+T))) = uint8(p)
			*(*uint8)(unsafe.Add(a, uint32(b+U))) = uint8(aJ)
			V = k + f
			W = 8
			X = c + W
			Y = j + f
			Z = b + W
			aa = q + d
			ab = r + d
			ac = N - d
			if ac != 0 {
				b = Z
				c = X
				j = Y
				k = V
				q = aa
				r = ab
				N = ac
				continue
			}
			break
			break
		}
		aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		g = Z
		h = X
		ad = Y
		ae = V
		af = aa
		ag = ab
		ah = aK
	} else {
		g = E
		h = F
		ad = D
		ae = C
		af = z
		ag = A
		ah = K
	}
	if ah&1 != 0 {
		aL = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
		ai = 2
		aj = aL << (uint(ai) % 32)
		aM = *(*int32)(unsafe.Add(a, uint32(I+aj)))
		aN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
		ak = aN << (uint(ai) % 32)
		aO = *(*int32)(unsafe.Add(a, uint32(H+ak)))
		aP = *(*int32)(unsafe.Add(a, uint32(aj+G)))
		aQ = *(*int32)(unsafe.Add(a, uint32(ak+J)))
		al = e + aQ
		w = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
		aR = int32(*(*uint8)(unsafe.Add(a, uint32(al+w))))
		*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(aR)
		am = e + (aP+aO)>>16
		aS = int32(*(*uint8)(unsafe.Add(a, uint32(w+am))))
		*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(aS)
		an = aM + e
		aT = int32(*(*uint8)(unsafe.Add(a, uint32(w+an))))
		ao = 255
		*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(ao)
		*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(aT)
		x = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
		aU = int32(*(*uint8)(unsafe.Add(a, uint32(al+x))))
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aU)
		aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+am))))
		*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(aV)
		aW = int32(*(*uint8)(unsafe.Add(a, uint32(x+an))))
		*(*uint8)(unsafe.Add(a, uint32(g)+3)) = uint8(ao)
		*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aW)
	} else {
	}
	return
}
func Fn22683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, at, D, au, E, av, F, G, H, I, J, e, i, K, L, N int32
	var O, P, Q, j, k, l, n, u, v, R, aw, b, S, ax, c, o int32
	var ay, w, az, aA, T, aB, aC, g, p, aD, aE, q, aF, aG, x, aH int32
	var d, r, aI, f, s, aJ, U, aK, aL, aM, y, aN, aO, aP, aQ, z int32
	var aR, aS, aT, V, aU, aV, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, aW, ak, al, aX, aY, am, aZ, h, an, a0, A, a1 int32
	var t, ao, a2, ap, a3, aq, ar, a4, as, a5, a6, a7, B, a8, a9, ba int32
	var bb int32
	C = l2 << 2
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C+at)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(au+C)))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = av + l2<<3
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	K = *(*int32)(unsafe.Add(a, uint32(i)+52))
	L = *(*int32)(unsafe.Add(a, uint32(i)+48))
	N = *(*int32)(unsafe.Add(a, uint32(i)+44))
	O = *(*int32)(unsafe.Add(a, uint32(i)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = int32(uint32(P) >> 1)
	if Q != 0 {
		j = G
		k = H
		l = J
		n = I
		u = D
		v = E
		R = Q
		for {
			aw = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			b = 2
			S = aw << (uint(b) % 32)
			ax = *(*int32)(unsafe.Add(a, uint32(N+S)))
			c = 1
			o = e + ax<<(uint(c)%32)
			ay = int32(*(*int16)(unsafe.Add(a, uint32(k+b))))
			w = ay << (uint(c) % 32)
			az = int32(*(*int16)(unsafe.Add(a, uint32(o+w))))
			aA = int32(*(*int16)(unsafe.Add(a, uint32(u))))
			T = aA << (uint(b) % 32)
			aB = *(*int32)(unsafe.Add(a, uint32(L+T)))
			aC = *(*int32)(unsafe.Add(a, uint32(S+K)))
			g = 16
			p = e + (aB+aC)>>(uint(g)%32)<<(uint(c)%32)
			aD = int32(*(*uint16)(unsafe.Add(a, uint32(p+w))))
			aE = *(*int32)(unsafe.Add(a, uint32(T+O)))
			q = e + aE<<(uint(c)%32)
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(q+w))))
			aG = int32(*(*int16)(unsafe.Add(a, uint32(k))))
			x = aG << (uint(c) % 32)
			aH = int32(*(*uint16)(unsafe.Add(a, uint32(p+x))))
			d = 3
			r = 2016
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(x+q))))
			f = 8
			s = 63488
			aJ = int32(*(*int16)(unsafe.Add(a, uint32(o+x))))
			U = int32(uint32(aJ) >> (uint(d) % 32))
			aK = aH<<(uint(d)%32)&r | aI<<(uint(f)%32)&s | U
			*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aK)
			aL = int32(uint32((aD<<(uint(d)%32)&r|aF<<(uint(f)%32)&s|int32(uint32(az)>>(uint(d)%32)))<<(uint(g)%32)|U) >> (uint(g) % 32))
			*(*uint16)(unsafe.Add(a, uint32(l+b))) = uint16(aL)
			aM = int32(*(*int16)(unsafe.Add(a, uint32(j+b))))
			y = aM << (uint(c) % 32)
			aN = int32(*(*int16)(unsafe.Add(a, uint32(o+y))))
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(p+y))))
			aP = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			aQ = int32(*(*int16)(unsafe.Add(a, uint32(j))))
			z = aQ << (uint(c) % 32)
			aR = int32(*(*uint16)(unsafe.Add(a, uint32(p+z))))
			aS = int32(*(*uint16)(unsafe.Add(a, uint32(z+q))))
			aT = int32(*(*int16)(unsafe.Add(a, uint32(o+z))))
			V = int32(uint32(aT) >> (uint(d) % 32))
			aU = aR<<(uint(d)%32)&r | aS<<(uint(f)%32)&s | V
			*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aU)
			aV = int32(uint32((aO<<(uint(d)%32)&r|aP<<(uint(f)%32)&s|int32(uint32(aN)>>(uint(d)%32)))<<(uint(g)%32)|V) >> (uint(g) % 32))
			*(*uint16)(unsafe.Add(a, uint32(n+b))) = uint16(aV)
			W = 4
			X = j + W
			Y = l + f
			Z = k + W
			aa = n + f
			ab = u + b
			ac = v + b
			ad = R - c
			if ad != 0 {
				j = X
				k = Z
				l = Y
				n = aa
				u = ab
				v = ac
				R = ad
				continue
			}
			break
			break
		}
		ae = X
		af = Z
		ag = Y
		ah = aa
		ai = ab
		aj = ac
	} else {
		ae = G
		af = H
		ag = J
		ah = I
		ai = D
		aj = E
	}
	if P&1 != 0 {
		aW = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		ak = 2
		al = aW << (uint(ak) % 32)
		aX = *(*int32)(unsafe.Add(a, uint32(L+al)))
		aY = int32(*(*int16)(unsafe.Add(a, uint32(aj))))
		am = aY << (uint(ak) % 32)
		aZ = *(*int32)(unsafe.Add(a, uint32(K+am)))
		h = 1
		an = e + (aX+aZ)>>16<<(uint(h)%32)
		a0 = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		A = a0 << (uint(h) % 32)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(an+A))))
		t = 3
		ao = 2016
		a2 = *(*int32)(unsafe.Add(a, uint32(al+O)))
		ap = e + a2<<(uint(h)%32)
		a3 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+A))))
		aq = 8
		ar = 63488
		a4 = *(*int32)(unsafe.Add(a, uint32(am+N)))
		as = e + a4<<(uint(h)%32)
		a5 = int32(*(*int16)(unsafe.Add(a, uint32(as+A))))
		a6 = a1<<(uint(t)%32)&ao | a3<<(uint(aq)%32)&ar | int32(uint32(a5)>>(uint(t)%32))
		*(*uint16)(unsafe.Add(a, uint32(ag))) = uint16(a6)
		a7 = int32(*(*int16)(unsafe.Add(a, uint32(ae))))
		B = a7 << (uint(h) % 32)
		a8 = int32(*(*uint16)(unsafe.Add(a, uint32(an+B))))
		a9 = int32(*(*uint16)(unsafe.Add(a, uint32(ap+B))))
		ba = int32(*(*int16)(unsafe.Add(a, uint32(B+as))))
		bb = a8<<(uint(t)%32)&ao | a9<<(uint(aq)%32)&ar | int32(uint32(ba)>>(uint(t)%32))
		*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(bb)
	} else {
	}
	return
}
func Fn22689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, aq, F, ar, G, as, H, I, J, t, u, f, j, K, L, N int32
	var O, P, Q, k, l, n, v, w, R, at, b, o, au, c, S, av int32
	var d, p, aw, x, ax, ay, T, az, U, q, aA, aB, r, aC, V, s int32
	var W, aD, y, aE, X, aF, Y, aG, Z, e, aH, z, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aa, ab, B, ac, ad, ae, af, ag, g, h, ah, ai int32
	var aP, aQ, aj, ak, aR, i, al, aS, C, aT, aU, am, aV, an, aW, aX int32
	var ao, aY, ap, aZ, D, a0, a1, a2 int32
	E = l2 << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ar+E)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = as + l2<<3
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	K = *(*int32)(unsafe.Add(a, uint32(j)+52))
	L = *(*int32)(unsafe.Add(a, uint32(j)+48))
	N = *(*int32)(unsafe.Add(a, uint32(j)+44))
	O = *(*int32)(unsafe.Add(a, uint32(j)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = int32(uint32(P) >> 1)
	if Q != 0 {
		k = 0
		l = I
		n = J
		v = F
		w = G
		R = Q
		for {
			at = int32(*(*int16)(unsafe.Add(a, uint32(w))))
			b = k + u
			o = 4
			au = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			c = 2
			S = au << (uint(c) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(O+S)))
			d = 1
			p = f + av<<(uint(d)%32)
			aw = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			x = aw << (uint(d) % 32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(p+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+o))) = uint16(ax)
			ay = *(*int32)(unsafe.Add(a, uint32(S+L)))
			T = at << (uint(c) % 32)
			az = *(*int32)(unsafe.Add(a, uint32(K+T)))
			U = 16
			q = f + (ay+az)>>(uint(U)%32)<<(uint(d)%32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(q+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(aA)
			aB = *(*int32)(unsafe.Add(a, uint32(T+N)))
			r = f + aB<<(uint(d)%32)
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(r+x))))
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(aC)
			V = 6
			s = 4095
			*(*uint16)(unsafe.Add(a, uint32(b+V))) = uint16(s)
			W = 12
			aD = int32(*(*int16)(unsafe.Add(a, uint32(n+c))))
			y = aD << (uint(d) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(p+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+W))) = uint16(aE)
			X = 10
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+X))) = uint16(aF)
			Y = 8
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(y+r))))
			*(*uint16)(unsafe.Add(a, uint32(b+Y))) = uint16(aG)
			Z = 14
			*(*uint16)(unsafe.Add(a, uint32(b+Z))) = uint16(s)
			e = k + t
			aH = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			z = aH << (uint(d) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(p+z))))
			*(*uint16)(unsafe.Add(a, uint32(e+o))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(z+r))))
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aK)
			*(*uint16)(unsafe.Add(a, uint32(e+V))) = uint16(s)
			aL = int32(*(*int16)(unsafe.Add(a, uint32(l+c))))
			A = aL << (uint(d) % 32)
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(p+A))))
			*(*uint16)(unsafe.Add(a, uint32(e+W))) = uint16(aM)
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(A+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+X))) = uint16(aN)
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(A+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+Y))) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(e+Z))) = uint16(s)
			aa = l + o
			ab = n + o
			B = k + U
			ac = v + c
			ad = w + c
			ae = R - d
			if ae != 0 {
				k = B
				l = aa
				n = ab
				v = ac
				w = ad
				R = ae
				continue
			}
			break
			break
		}
		af = aa
		ag = ab
		g = B + t
		h = B + u
		ah = ac
		ai = ad
	} else {
		af = I
		ag = J
		g = t
		h = u
		ah = F
		ai = G
	}
	if P&1 != 0 {
		aP = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
		aj = 2
		ak = aQ << (uint(aj) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(O+ak)))
		i = 1
		al = f + aR<<(uint(i)%32)
		aS = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		C = aS << (uint(i) % 32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(al+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aT)
		aU = *(*int32)(unsafe.Add(a, uint32(ak+L)))
		am = aP << (uint(aj) % 32)
		aV = *(*int32)(unsafe.Add(a, uint32(K+am)))
		an = f + (aU+aV)>>16<<(uint(i)%32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(an+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(am+N)))
		ao = f + aX<<(uint(i)%32)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(ao+C))))
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aY)
		ap = 4095
		*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ap)
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		D = aZ << (uint(i) % 32)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+D))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a0)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(D+an))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D+ao))))
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(a2)
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ap)
	} else {
	}
	return
}
func Fn22690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, aq, F, ar, G, as, H, I, J, t, u, f, j, K, L, N int32
	var O, P, Q, k, l, n, v, w, R, at, b, S, au, c, T, av int32
	var d, o, aw, x, ax, p, ay, U, az, V, q, aA, aB, r, aC, s int32
	var W, aD, y, aE, X, aF, Y, aG, Z, e, aH, z, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aa, ab, B, ac, ad, ae, af, ag, g, h, ah, ai int32
	var aP, aQ, aj, ak, aR, i, al, aS, C, aT, aU, am, aV, an, aW, aX int32
	var ao, aY, ap, aZ, D, a0, a1, a2 int32
	E = l2 << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ar+E)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = as + l2<<3
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	K = *(*int32)(unsafe.Add(a, uint32(j)+52))
	L = *(*int32)(unsafe.Add(a, uint32(j)+48))
	N = *(*int32)(unsafe.Add(a, uint32(j)+44))
	O = *(*int32)(unsafe.Add(a, uint32(j)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = int32(uint32(P) >> 1)
	if Q != 0 {
		k = 0
		l = I
		n = J
		v = F
		w = G
		R = Q
		for {
			at = int32(*(*int16)(unsafe.Add(a, uint32(w))))
			b = k + u
			S = 6
			au = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			c = 2
			T = au << (uint(c) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(O+T)))
			d = 1
			o = f + av<<(uint(d)%32)
			aw = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			x = aw << (uint(d) % 32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(o+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+S))) = uint16(ax)
			p = 4
			ay = *(*int32)(unsafe.Add(a, uint32(T+L)))
			U = at << (uint(c) % 32)
			az = *(*int32)(unsafe.Add(a, uint32(K+U)))
			V = 16
			q = f + (ay+az)>>(uint(V)%32)<<(uint(d)%32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(q+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+p))) = uint16(aA)
			aB = *(*int32)(unsafe.Add(a, uint32(U+N)))
			r = f + aB<<(uint(d)%32)
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(r+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(aC)
			s = 4095
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(s)
			W = 14
			aD = int32(*(*int16)(unsafe.Add(a, uint32(n+c))))
			y = aD << (uint(d) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(o+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+W))) = uint16(aE)
			X = 12
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+X))) = uint16(aF)
			Y = 10
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(y+r))))
			*(*uint16)(unsafe.Add(a, uint32(b+Y))) = uint16(aG)
			Z = 8
			*(*uint16)(unsafe.Add(a, uint32(b+Z))) = uint16(s)
			e = k + t
			aH = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			z = aH << (uint(d) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(o+z))))
			*(*uint16)(unsafe.Add(a, uint32(e+S))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+p))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(z+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(aK)
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
			aL = int32(*(*int16)(unsafe.Add(a, uint32(l+c))))
			A = aL << (uint(d) % 32)
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(o+A))))
			*(*uint16)(unsafe.Add(a, uint32(e+W))) = uint16(aM)
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(A+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+X))) = uint16(aN)
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(A+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+Y))) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(e+Z))) = uint16(s)
			aa = l + p
			ab = n + p
			B = k + V
			ac = v + c
			ad = w + c
			ae = R - d
			if ae != 0 {
				k = B
				l = aa
				n = ab
				v = ac
				w = ad
				R = ae
				continue
			}
			break
			break
		}
		af = aa
		ag = ab
		g = B + t
		h = B + u
		ah = ac
		ai = ad
	} else {
		af = I
		ag = J
		g = t
		h = u
		ah = F
		ai = G
	}
	if P&1 != 0 {
		aP = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
		aj = 2
		ak = aQ << (uint(aj) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(O+ak)))
		i = 1
		al = f + aR<<(uint(i)%32)
		aS = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		C = aS << (uint(i) % 32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(al+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aT)
		aU = *(*int32)(unsafe.Add(a, uint32(ak+L)))
		am = aP << (uint(aj) % 32)
		aV = *(*int32)(unsafe.Add(a, uint32(K+am)))
		an = f + (aU+aV)>>16<<(uint(i)%32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(an+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(am+N)))
		ao = f + aX<<(uint(i)%32)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(ao+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aY)
		ap = 4095
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ap)
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		D = aZ << (uint(i) % 32)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+D))))
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a0)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(D+an))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D+ao))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(a2)
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ap)
	} else {
	}
	return
}
func Fn22691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, aq, F, ar, G, as, H, I, J, t, u, f, j, K, L, N int32
	var O, P, Q, k, l, n, v, w, R, at, b, c, au, S, av, d int32
	var o, aw, x, ax, p, ay, T, az, U, q, aA, V, aB, r, aC, s int32
	var W, aD, y, aE, X, aF, Y, aG, Z, e, aH, z, aI, aJ, aK, aL int32
	var A, aM, aN, aO, aa, ab, B, ac, ad, ae, af, ag, g, h, ah, ai int32
	var aP, aQ, aj, ak, aR, i, al, aS, C, aT, aU, am, aV, an, aW, aX int32
	var ao, aY, ap, aZ, D, a0, a1, a2 int32
	E = l2 << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E+aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(ar+E)))
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = as + l2<<3
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	K = *(*int32)(unsafe.Add(a, uint32(j)+52))
	L = *(*int32)(unsafe.Add(a, uint32(j)+48))
	N = *(*int32)(unsafe.Add(a, uint32(j)+44))
	O = *(*int32)(unsafe.Add(a, uint32(j)+40))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Q = int32(uint32(P) >> 1)
	if Q != 0 {
		k = 0
		l = I
		n = J
		v = F
		w = G
		R = Q
		for {
			at = int32(*(*int16)(unsafe.Add(a, uint32(w))))
			b = k + u
			c = 2
			au = int32(*(*int16)(unsafe.Add(a, uint32(v))))
			S = au << (uint(c) % 32)
			av = *(*int32)(unsafe.Add(a, uint32(O+S)))
			d = 1
			o = f + av<<(uint(d)%32)
			aw = int32(*(*int16)(unsafe.Add(a, uint32(n))))
			x = aw << (uint(d) % 32)
			ax = int32(*(*uint16)(unsafe.Add(a, uint32(o+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(ax)
			p = 4
			ay = *(*int32)(unsafe.Add(a, uint32(S+L)))
			T = at << (uint(c) % 32)
			az = *(*int32)(unsafe.Add(a, uint32(K+T)))
			U = 16
			q = f + (ay+az)>>(uint(U)%32)<<(uint(d)%32)
			aA = int32(*(*uint16)(unsafe.Add(a, uint32(q+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+p))) = uint16(aA)
			V = 6
			aB = *(*int32)(unsafe.Add(a, uint32(T+N)))
			r = f + aB<<(uint(d)%32)
			aC = int32(*(*uint16)(unsafe.Add(a, uint32(r+x))))
			*(*uint16)(unsafe.Add(a, uint32(b+V))) = uint16(aC)
			s = 4095
			*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(s)
			W = 10
			aD = int32(*(*int16)(unsafe.Add(a, uint32(n+c))))
			y = aD << (uint(d) % 32)
			aE = int32(*(*uint16)(unsafe.Add(a, uint32(o+y))))
			*(*uint16)(unsafe.Add(a, uint32(b+W))) = uint16(aE)
			X = 12
			aF = int32(*(*uint16)(unsafe.Add(a, uint32(y+q))))
			*(*uint16)(unsafe.Add(a, uint32(b+X))) = uint16(aF)
			Y = 14
			aG = int32(*(*uint16)(unsafe.Add(a, uint32(y+r))))
			*(*uint16)(unsafe.Add(a, uint32(b+Y))) = uint16(aG)
			Z = 8
			*(*uint16)(unsafe.Add(a, uint32(b+Z))) = uint16(s)
			e = k + t
			aH = int32(*(*int16)(unsafe.Add(a, uint32(l))))
			z = aH << (uint(d) % 32)
			aI = int32(*(*uint16)(unsafe.Add(a, uint32(o+z))))
			*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(aI)
			aJ = int32(*(*uint16)(unsafe.Add(a, uint32(z+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+p))) = uint16(aJ)
			aK = int32(*(*uint16)(unsafe.Add(a, uint32(z+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+V))) = uint16(aK)
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
			aL = int32(*(*int16)(unsafe.Add(a, uint32(l+c))))
			A = aL << (uint(d) % 32)
			aM = int32(*(*uint16)(unsafe.Add(a, uint32(o+A))))
			*(*uint16)(unsafe.Add(a, uint32(e+W))) = uint16(aM)
			aN = int32(*(*uint16)(unsafe.Add(a, uint32(A+q))))
			*(*uint16)(unsafe.Add(a, uint32(e+X))) = uint16(aN)
			aO = int32(*(*uint16)(unsafe.Add(a, uint32(A+r))))
			*(*uint16)(unsafe.Add(a, uint32(e+Y))) = uint16(aO)
			*(*uint16)(unsafe.Add(a, uint32(e+Z))) = uint16(s)
			aa = l + p
			ab = n + p
			B = k + U
			ac = v + c
			ad = w + c
			ae = R - d
			if ae != 0 {
				k = B
				l = aa
				n = ab
				v = ac
				w = ad
				R = ae
				continue
			}
			break
			break
		}
		af = aa
		ag = ab
		g = B + t
		h = B + u
		ah = ac
		ai = ad
	} else {
		af = I
		ag = J
		g = t
		h = u
		ah = F
		ai = G
	}
	if P&1 != 0 {
		aP = int32(*(*int16)(unsafe.Add(a, uint32(ai))))
		aQ = int32(*(*int16)(unsafe.Add(a, uint32(ah))))
		aj = 2
		ak = aQ << (uint(aj) % 32)
		aR = *(*int32)(unsafe.Add(a, uint32(O+ak)))
		i = 1
		al = f + aR<<(uint(i)%32)
		aS = int32(*(*int16)(unsafe.Add(a, uint32(ag))))
		C = aS << (uint(i) % 32)
		aT = int32(*(*uint16)(unsafe.Add(a, uint32(al+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(aT)
		aU = *(*int32)(unsafe.Add(a, uint32(ak+L)))
		am = aP << (uint(aj) % 32)
		aV = *(*int32)(unsafe.Add(a, uint32(K+am)))
		an = f + (aU+aV)>>16<<(uint(i)%32)
		aW = int32(*(*uint16)(unsafe.Add(a, uint32(an+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+4)) = uint16(aW)
		aX = *(*int32)(unsafe.Add(a, uint32(am+N)))
		ao = f + aX<<(uint(i)%32)
		aY = int32(*(*uint16)(unsafe.Add(a, uint32(ao+C))))
		*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aY)
		ap = 4095
		*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ap)
		aZ = int32(*(*int16)(unsafe.Add(a, uint32(af))))
		D = aZ << (uint(i) % 32)
		a0 = int32(*(*uint16)(unsafe.Add(a, uint32(al+D))))
		*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(a0)
		a1 = int32(*(*uint16)(unsafe.Add(a, uint32(D+an))))
		*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(a1)
		a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D+ao))))
		*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(a2)
		*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ap)
	} else {
	}
	return
}
func Fn22727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, n, aN, aO, J, h, b, e, K, l, r, s, L, N, aP int32
	var t, u, f, v, O, P, Q, w, R, c, S, x, T, U, y, i int32
	var V, W, X, Y, Z, z, A, aQ, aR, aa, ab, ac, ad, ae, af, ag int32
	var j, ah, k, ai, o, aS, aT, aj, aU, aV, ak, aW, aX, al, aY, aZ int32
	var am, an, ao, ap, a0, aq, ar, B, C, as, at, a1, D, E, g, F int32
	var au, av, aw, G, ax, d, ay, H, az, aA, I, aB, aC, a2, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, a3, a4, aL, aM int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if q <= p {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = aN + aO
	h = int32(*(*uint8)(unsafe.Add(a, uint32(J+174))))
	b = h - 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(J+164))))
	if e != 0 {
		goto e
	}
	if 2 <= uint32(h) {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aL = 0
g:
	if a4 != 0 {
		goto b
	}
	aM = aL + h
	if aM < q {
		aL = aM
		goto g
	}
a:
	return
b:
	goto b
e:
	if 2 <= uint32(h) {
		goto h
	}
	aq = e & 7
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = 0
	C = p
i:
	if ar != 0 {
		goto j
	}
k:
	aB = C + h
	if aB < q {
		B = B + 1
		C = aB
		goto i
	}
	goto a
h:
	K = e & 7
	l = p
	r = 0
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if s != 0 {
		goto m
	}
n:
	if b <= 0 {
		goto c
	}
	i = s << 1
	V = 2
	W = n + l<<(uint(V)%32)
	X = n + (l+1)<<(uint(V)%32)
	Y = b & 3
	if Y == 0 {
		goto o
	}
	Z = Y
	z = X
	A = W
p:
	if i != 0 {
		goto q
	}
r:
	aa = 4
	ab = z + aa
	ac = A + aa
	ad = Z - 1
	if ad != 0 {
		Z = ad
		z = ab
		A = ac
		goto p
	}
	ae = b & -4
	af = ab
	ag = ac
s:
	if uint32(b) < 4 {
		goto c
	}
	j = af
	ah = ae + 4
	k = ag
t:
	ai = 0
	o = base.B2i32(i == ai)
	if o == ai {
		goto u
	}
v:
	if o == 0 {
		goto w
	}
x:
	if o == 0 {
		goto y
	}
z:
	if o == 0 {
		goto A
	}
B:
	am = 16
	an = 4
	ao = ah - an
	if an < ao {
		j = j + am
		ah = ao
		k = k + am
		goto t
	}
c:
	ap = l + h
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if ap < a0 {
		l = ap
		r = r + 1
		goto l
	}
	goto a
m:
	L = 2
	N = *(*int32)(unsafe.Add(a, uint32(n+l<<(uint(L)%32))))
	aP = *(*int32)(unsafe.Add(a, uint32(l2+r<<(uint(L)%32))))
	t = N
	u = aP
C:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if K != 0 {
		goto D
	}
	w = t
	R = e
E:
	if base.B2i32(uint32(e) < 8) == 0 {
		goto F
	}
	y = w
G:
	if uint32(y) < uint32(N+s<<1) {
		t = y
		u = u + 2
		goto C
	}
	goto n
D:
	v = t
	O = K
H:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(f)
	P = v + 2
	Q = O - 1
	if Q != 0 {
		v = P
		O = Q
		goto H
	}
	w = P
	R = e & 248
	goto E
F:
	c = w
	S = R + 8
I:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+14))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+12))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+10))) = uint16(f)
	x = 8
	*(*uint16)(unsafe.Add(a, uint32(c+x))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+6))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(c+2))) = uint16(f)
	T = c + 16
	U = S - x
	if x < U {
		c = T
		S = U
		goto I
	}
	y = T
	goto G
o:
	ae = b
	af = X
	ag = W
	goto s
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	base.MemoryCopy(m, aQ, aR, i)
	goto r
u:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	base.MemoryCopy(m, aS, aT, i)
	goto v
w:
	aj = 4
	aU = *(*int32)(unsafe.Add(a, uint32(j+aj)))
	aV = *(*int32)(unsafe.Add(a, uint32(k+aj)))
	base.MemoryCopy(m, aU, aV, i)
	goto x
y:
	ak = 8
	aW = *(*int32)(unsafe.Add(a, uint32(j+ak)))
	aX = *(*int32)(unsafe.Add(a, uint32(k+ak)))
	base.MemoryCopy(m, aW, aX, i)
	goto z
A:
	al = 12
	aY = *(*int32)(unsafe.Add(a, uint32(j+al)))
	aZ = *(*int32)(unsafe.Add(a, uint32(k+al)))
	base.MemoryCopy(m, aY, aZ, i)
	goto B
j:
	as = 2
	at = *(*int32)(unsafe.Add(a, uint32(n+C<<(uint(as)%32))))
	a1 = *(*int32)(unsafe.Add(a, uint32(l2+B<<(uint(as)%32))))
	D = at
	E = a1
J:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if aq != 0 {
		goto K
	}
	G = D
	ax = e
L:
	if base.B2i32(uint32(e) < 8) == 0 {
		goto M
	}
	I = G
N:
	if uint32(I) < uint32(at+ar<<1) {
		D = I
		E = E + 2
		goto J
	}
	goto k
K:
	F = D
	au = aq
O:
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(g)
	av = F + 2
	aw = au - 1
	if aw != 0 {
		F = av
		au = aw
		goto O
	}
	G = av
	ax = e & 248
	goto L
M:
	d = G
	ay = ax + 8
P:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(g)
	H = 8
	*(*uint16)(unsafe.Add(a, uint32(d+H))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+6))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+4))) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(d+2))) = uint16(g)
	az = d + 16
	aA = ay - H
	if H < aA {
		d = az
		ay = aA
		goto P
	}
	I = az
	goto N
f:
	aC = 0
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if a2 != 0 {
		goto b
	}
	if b <= 0 {
		goto d
	}
	aD = b & 3
	if aD == 0 {
		goto R
	}
	aE = aD
S:
	aF = aE - 1
	if aF != 0 {
		aE = aF
		goto S
	}
	aG = b & -4
T:
	if uint32(b) < 4 {
		goto d
	}
	aH = aG + 4
U:
	aI = 4
	aJ = aH - aI
	if aI < aJ {
		aH = aJ
		goto U
	}
d:
	aK = aC + h
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if aK < a3 {
		aC = aK
		goto Q
	}
	goto a
R:
	aG = b
	goto T
}
func Fn22761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ae, l, af, ag, ah, ai, w, d, f, aj, b, n, g, x, h, ak int32
	var y, al, z, am, an, A, k, B, C, ao, ap, p, aq, D, ar, q int32
	var as, at, r, E, F, au, av, G, H, I, J, K, L, N, O, P int32
	var c, s, aw, i, t, Q, u, R, v, o, S, ax, T, e, U, V int32
	var ay, W, X, j, az, aA, Y, Z, aB, aC, aa, ab, aD, aE, ac, ad int32
	ae = m.G0
	l = ae - 144
	m.G0 = l
	af = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+124))
	if ah == 8 {
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if ai == 12 {
			w = 16
		} else {
			w = 1
		}
		d = w
	} else {
		d = 1
	}
	f = af + 4096
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	b = l2
	n = 0
	for {
		g = n + l
		x = 96
		h = n + aj
		ak = *(*int32)(unsafe.Add(a, uint32(h+128)))
		y = -64
		al = int32(*(*int16)(unsafe.Add(a, uint32(b-y))))
		z = ak * (d * al)
		am = *(*int32)(unsafe.Add(a, uint32(h)))
		an = int32(*(*int16)(unsafe.Add(a, uint32(b))))
		A = am*(d<<13*an) | 2048
		k = 12
		B = (z*-11586 + A) >> (uint(k) % 32)
		C = 32
		ao = *(*int32)(unsafe.Add(a, uint32(h+C)))
		ap = int32(*(*int16)(unsafe.Add(a, uint32(b+16))))
		p = ao * (d * ap)
		aq = *(*int32)(unsafe.Add(a, uint32(h+x)))
		D = 48
		ar = int32(*(*int16)(unsafe.Add(a, uint32(b+D))))
		q = aq * (d * ar)
		as = *(*int32)(unsafe.Add(a, uint32(h+160)))
		at = int32(*(*int16)(unsafe.Add(a, uint32(b+80))))
		r = as * (d * at)
		E = (p - (q + r)) << 1
		*(*int32)(unsafe.Add(a, uint32(g+x))) = B - E
		F = 24
		*(*int32)(unsafe.Add(a, uint32(g+F))) = B + E
		au = *(*int32)(unsafe.Add(a, uint32(h-y)))
		av = int32(*(*int16)(unsafe.Add(a, uint32(b+C))))
		G = au * (d * 10033 * av)
		H = z*5793 + A
		I = G + H
		J = (p + r) * 2998
		K = 13
		L = J + (p+q)<<(uint(K)%32)
		*(*int32)(unsafe.Add(a, uint32(g+120))) = (I - L) >> (uint(k) % 32)
		*(*int32)(unsafe.Add(a, uint32(g))) = (L + I) >> (uint(k) % 32)
		N = H - G
		O = J + (r-q)<<(uint(K)%32)
		*(*int32)(unsafe.Add(a, uint32(g+72))) = (N - O) >> (uint(k) % 32)
		*(*int32)(unsafe.Add(a, uint32(g+D))) = (N + O) >> (uint(k) % 32)
		P = n + 4
		if P != F {
			b = b + 2
			n = P
			continue
		}
		break
		break
	}
	c = l
	s = 0
	for {
		aw = *(*int32)(unsafe.Add(a, uint32(l3+s)))
		i = aw + l4<<1
		t = *(*int32)(unsafe.Add(a, uint32(c+20)))
		Q = 4
		u = *(*int32)(unsafe.Add(a, uint32(c+Q)))
		R = (t + u) * 2998
		v = *(*int32)(unsafe.Add(a, uint32(c+12)))
		o = 13
		S = R + (v+u)<<(uint(o)%32)
		ax = *(*int32)(unsafe.Add(a, uint32(c)))
		T = ax<<(uint(o)%32) + 65536
		e = 16
		U = *(*int32)(unsafe.Add(a, uint32(c+e)))
		V = T + U*5793
		ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
		W = ay * 10033
		X = V + W
		j = 32766
		az = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(S+X)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(az)
		aA = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(X-S)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+10)) = uint16(aA)
		Y = (u - (t + v)) << (uint(o) % 32)
		Z = U*-11586 + T
		aB = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(Y+Z)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aB)
		aC = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(Z-Y)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(aC)
		aa = R + (t-v)<<(uint(o)%32)
		ab = V - W
		aD = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(aa+ab)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(aD)
		aE = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(ab-aa)>>(uint(e)%32))&j))))
		*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aE)
		ac = 24
		ad = s + Q
		if ad != ac {
			c = c + ac
			s = ad
			continue
		}
		break
		break
	}
	m.G0 = l + 144
	return
}
func Fn23093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, P, e, Q, R, p, q, r, s, d, S, f, T, U, V int32
	var W, X, Y, t, Z, u, v, aa, ab, ac, l, ad, ae, w, af, x int32
	var y, ag, ah, ai, aj, g, ak, z, h, i, A, j, al, B, k, am int32
	var C, n, D, an, ao, E, F, G, H, o, ap, c, aq, ar, as, at int32
	var au, I, av, aw, J, ax, ay, az, K, aA, aB, aC, aD, aE, aF, L int32
	var N, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY int32
	_, _, _, _, _, _, _, _, _, _ = aa, ag, ai, ar, av, aN, aP, aR, aT, aX
	O = m.G0
	b = O - 240
	m.G0 = b
	if l1 != 0 {
		goto h
	}
i:
	m.G0 = b + 240
	return
h:
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+172)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 24309316
	e = l0 + 1928
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch Q {
	case 0:
		r = 9357320
		goto b
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = b + 168
	S = m.G0
	f = S - 16
	m.G0 = f
	T = Fn26392(m, l1, s, 0, f+12, l2)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	if V <= 0 {
		goto l
	}
m:
	m.G0 = f + 16
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac <= 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if uint32(g) <= 127 {
		goto p
	}
q:
	z = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(b+164))) = uint8(z)
	h = l1 + 2
	i = b + 165
	A = 4
s:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto t
	}
u:
	B = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(B)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto w
	}
x:
	C = 0
y:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(C)
	n = 2
	D = A - n
	if n < D {
		h = h + 4
		i = i + n
		A = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	switch an {
	case 0:
		G = 9357320
		goto d
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = r
	goto c
j:
	r = l0 + 1947
	goto b
k:
	R = *(*int32)(unsafe.Add(a, uint32(e)+28))
	p = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if p != 0 {
		goto B
	}
	q = 9357320
C:
	s = q
	goto c
B:
	q = p
	goto C
a:
	return
l:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if X&1 != 0 {
		goto D
	}
E:
	t = 0
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if u < t {
		goto F
	}
	v = u >> 5
G:
	aa = Fn26711(m, d, t, v, T, 0, W)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto m
D:
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Y)
	goto E
F:
	v = Z
	goto G
n:
	l = l0 + 580
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if ad&1 != 0 {
		goto H
	}
I:
	w = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	x = int32(*(*int16)(unsafe.Add(a, uint32(l0)+584)))
	if x < w {
		goto J
	}
	y = x >> 5
K:
	ag = Fn26711(m, l, w, y, l1, 0, 3)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = Fn26720(m, l0+516, b+168)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto o
H:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(ae)
	goto I
J:
	y = af
	goto K
p:
	ak = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[119])))
	if int32(uint32(ak)>>(uint(g)%32))&1 != 0 {
		z = g
		goto r
	}
	goto q
t:
	al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[119])))
	if int32(uint32(al)>>(uint(j)%32))&1 != 0 {
		B = j
		goto v
	}
	goto u
w:
	am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[119])))
	if int32(uint32(am)>>(uint(k)%32))&1 != 0 {
		C = k
		goto y
	}
	goto x
e:
	o = Fn26851(m, 8582081, H, b+160)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	c = Fn26853(m, o, 8550783, 0, b+160)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = Fn26853(m, c, b+164, c, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if 0 < at {
		goto f
	}
	if c == 0 {
		goto L
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I = au
M:
	if I < 3 {
		goto f
	}
	av = Fn26846(m, c, 2, c, b+160)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	ax = Fn26849(m, c, J, b+156, b+160)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = ax
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(az)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = Fn26849(m, c, 1, b+28, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB <= 0 {
		goto N
	}
	Fn26696(m, b+92)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
O:
	L = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	N = Fn26849(m, c, L, b+236, b+160)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	aH = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aH <= 0 {
		goto P
	}
	Fn26696(m, b+28)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aM <= 0 {
		goto R
	}
S:
	aR = Fn26714(m, b+28)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn26714(m, b+92)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	if c != 0 {
		goto T
	}
U:
	if o != 0 {
		goto V
	}
g:
	aX = Fn26714(m, b+168)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto i
d:
	H = G
	goto e
z:
	G = l0 + 1947
	goto d
A:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+28))
	E = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if E != 0 {
		goto W
	}
	F = 9357320
X:
	H = F
	goto e
W:
	F = E
	goto X
L:
	I = 0
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = K
	aC = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn26706(m, b+92, 1, b+236, aC)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = N
	aI = *(*int32)(unsafe.Add(a, uint32(b)+236))
	Fn26706(m, b+28, 1, b+232, aI)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	goto Q
R:
	aN = Fn26720(m, l0+1092, b+28)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = Fn26720(m, l0+644, b+92)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto S
T:
	Fn26834(m, c)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto U
V:
	Fn26834(m, o)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn23578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, f, p, q, r, B, g, C, ai, D, s, t, d, E, h int32
	var F, aj, G, ak, i, al, am, H, I, J, an, K, L, N, j, c int32
	var O, u, v, P, Q, k, R, S, T, l, w, x, U, V, ao, ap int32
	var W, X, Y, Z, aa, y, z, ab, n, A, ac, aq, ad, ae, af, ag int32
	var o, ah int32
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if e <= f {
		goto e
	}
	p = e - f
	q = p + b
	if 128 < q {
		goto a
	}
	if b <= 0 {
		goto b
	}
	if b&3 == 0 {
		goto f
	}
	r = 2
	B = b & 3
	g = l0 + b<<(uint(r)%32)
	C = B
g:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g+(e<<(uint(r)%32)-f<<(uint(r)%32))))) = ai
	D = C - 1
	if D != 0 {
		g = g - 4
		C = D
		goto g
	}
	s = b - B
h:
	if uint32(b) < 4 {
		goto b
	}
	t = 2
	d = s<<(uint(t)%32) + l0 - 12
	E = s + 4
i:
	h = d + (e<<(uint(t)%32) - f<<(uint(t)%32))
	F = 12
	aj = *(*int32)(unsafe.Add(a, uint32(d+F)))
	*(*int32)(unsafe.Add(a, uint32(h+F))) = aj
	G = 8
	ak = *(*int32)(unsafe.Add(a, uint32(d+G)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = ak
	i = 4
	al = *(*int32)(unsafe.Add(a, uint32(d+i)))
	*(*int32)(unsafe.Add(a, uint32(h+i))) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	H = E - i
	if i < H {
		d = d - 16
		E = H
		goto i
	}
b:
	I = p << 2
	if I != 0 {
		goto j
	}
k:
	J = e - p
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	K = q
	L = J
	N = an
l:
	j = base.I32_extend16_s(L)
	c = base.I32_extend16_s(K)
	O = j + c
	u = base.I32_extend16_s(N)
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	P = u + v
	if P < O {
		goto m
	}
	Q = P
n:
	if 128 <= Q-j {
		goto a
	}
	k = u - j
	if k <= c {
		goto c
	}
	R = (k - c) << 2
	if R == 0 {
		goto c
	}
	base.MemoryFill(m, l0+c<<2+4, int32(0), R)
c:
	if v <= 0 {
		o = k
		goto d
	}
	S = 2
	T = 4
	l = u<<(uint(S)%32) - j<<(uint(S)%32) + l0 + T
	w = l1 + T
	x = k
	U = 0
	V = v
o:
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < c {
		goto p
	}
	W = 0
q:
	X = ao + (W + U)
	*(*int32)(unsafe.Add(a, uint32(l))) = X & 268435455
	Y = 4
	Z = l + Y
	aa = 1
	y = x + aa
	z = int32(uint32(X) >> 28)
	ab = V - aa
	if ab != 0 {
		l = Z
		w = w + Y
		x = y
		U = z
		V = ab
		goto o
	}
	if z == 0 {
		o = y
		goto d
	}
	n = Z
	A = y
	ac = z
r:
	if A < c {
		goto s
	}
	ad = 0
t:
	ae = ad + ac
	*(*int32)(unsafe.Add(a, uint32(n))) = ae & 268435455
	af = A + 1
	ag = int32(uint32(ae) >> 28)
	if ag != 0 {
		n = n + 4
		A = af
		ac = ag
		goto r
	}
	o = af
d:
	if c < o {
		goto u
	}
	ah = c
v:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ah)
	return
a:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = b
	L = e
	N = f
	goto l
f:
	s = b
	goto h
j:
	base.MemoryFill(m, l0+4, int32(0), I)
	goto k
m:
	Q = O
	goto n
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	W = ap
	goto q
s:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = aq
	goto t
u:
	ah = o
	goto v
}
func Fn24287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 float64) float64 {
	a := m.M
	var c, L, b, k, N, d, O, l, n, o, P, Q, R, S, T, p int32
	var U, g, V, q, W, r, X, s, Y, Z, aa, e, ab, i, ac, t int32
	var ad, f, ae, u, af, ag, v, ah, w, x, ai, aj, ak, y, z, A int32
	var al, am, an, ao, ap, aq, ar, as, B, C, D, E, at, F, au, av int32
	var aw, j, ax, G, ay, az, aA, aB, aC, aD, aE, aF, H, aG, aH, aI int32
	var aJ, aK, aL, aM, aN int32
	var I, aO, J, aP, K, h float64
	_, _, _, _, _ = ai, av, aH, aK, aM
	c = 0
	I = float64(0)
	L = m.G0
	b = L - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	k = b + 188
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l4)+4)))
	if l < c {
		goto g
	}
	n = l >> 5
h:
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+100))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		e = c
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	p = Fn24505(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if p == 0 {
		goto j
	}
	g = Fn24611(m, p, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = Fn24265(m, g, d+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if uint32(q) <= 65535 {
		goto d
	}
	s = q
l:
	Y = Fn24262(m, g)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn24939(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = base.B2i32(s == -1)
b:
	m.G0 = d + 16
	if e == 0 {
		goto m
	}
	if l6 == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23990908
	j = Fn23241(m, b+80)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+100))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l6)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+40))
	aE = m.T0[aD].(func(*base.Module, int32, int32, int32, float64, float64, int32, int32, int32, int32) int32)(m, l6, l1, b+12, l3, l9, aA, l7, l8, j)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = H
	aO = *(*float64)(unsafe.Add(a, uint32(j)+8))
	J = aO
o:
	aH = Fn23248(m, j)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	h = J
c:
	m.G0 = b + 192
	return h
g:
	n = O
	goto h
i:
	e = 1
	goto b
a:
	return float64(0)
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	e = c
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = 7
	e = c
	goto b
d:
	r = Fn24265(m, g, d+12)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if uint32(r) < 65536 {
		goto d
	}
	s = r
	goto l
f:
	aM = Fn23248(m, i)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	h = K
	goto c
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = aJ + f
	aP = *(*float64)(unsafe.Add(a, uint32(i)+8))
	aK = Fn26714(m, b+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	K = aP
	goto f
m:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < ab {
		h = I
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 23990908
	i = Fn23241(m, b+80)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	t = Fn24288(m, l0, l1, l4, l2, b+76)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if 0 <= t {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = 0
	K = I
	goto f
q:
	f = t
s:
	ae = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 24309316
	u = b + 12
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if af&1 != 0 {
		goto t
	}
u:
	v = 0
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if w < v {
		goto v
	}
	x = w >> 5
w:
	ai = Fn26751(m, b+12, v, x, l1, 0, f)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if y < 0 {
		goto x
	}
	z = y >> 5
y:
	if 0 < z {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	F = Fn24288(m, l0, l1, l4, at+f, b+76)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = Fn26714(m, b+12)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if 0 <= F {
		f = F
		goto s
	}
	goto r
t:
	ag = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+4)) = uint16(ag)
	goto u
v:
	x = ah
	goto w
x:
	z = ak
	goto y
z:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	al = *(*int32)(unsafe.Add(a, uint32(A)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+100))
	an = m.T0[am].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l6)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+40))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, float64, float64, int32, int32, int32, int32) int32)(m, l6, b+12, b+176, l3, l9, an, l7, l8, i)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if B == f {
		goto B
	}
	C = 0
C:
	if C != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if 0 < D {
		goto D
	}
	E = B
E:
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = E
	goto A
B:
	C = ar
	goto C
D:
	E = D
	goto E
n:
	h = l3
	goto c
e:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = aG
	J = float64(0)
	goto o
}
func Fn24573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, ap, f, aq, H, ar, as, at, au, av, l, I, n, aw, ax, ay int32
	var t, az, aA, aB, u, v, w, J, K, L, N, g, O, P, Q, R int32
	var S, aC, aD, x, aE, T, aF, U, y, o, V, W, aG, X, aH, Y int32
	var z, aI, A, Z, aJ, aa, aK, p, h, i, aL, j, aM, aN, B, aO int32
	var aP, aQ, C, D, ab, aR, aS, ac, ad, b, aT, E, q, aU, aV, ae int32
	var aW, c, af, aX, ag, aY, r, ah, aZ, ai, a0, aj, a1, ak, a2, al int32
	var am, an, a3, k, s, F, ao, a4, a5, a6, G, a7, a8, a9, d int32
	e = 0
	ap = m.G0
	f = ap - 16
	m.G0 = f
	if l0 == l1 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 4
	ar = *(*int32)(unsafe.Add(a, uint32(aq-H)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(at-H)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if base.B2i32(as == av) == 0 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = *(*int32)(unsafe.Add(a, uint32(l)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if I != aw {
		g = e
		goto c
	}
	if I&12 != 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l)+44))
	az = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if t != az {
		g = e
		goto c
	}
	if t <= 0 {
		g = 1
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+40))
	u = t - 1
	v = aB
	w = aA
n:
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = base.B2i32(J == K)
	if J != K {
		g = L
		goto c
	}
	N = 4
	if u != 0 {
		u = u - 1
		v = v + N
		w = w + N
		goto n
	}
	g = L
c:
	if g == 0 {
		d = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if O == P {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(O)+16))
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if base.B2i32(Q == R)^base.B2i32(S == R) != 0 {
		d = e
		goto a
	}
	if Q != 0 {
		goto p
	}
q:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S != 0 {
		goto r
	}
s:
	T = 1
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 24
	y = aF + U
	o = x + U
	V = 0
	W = int32(*(*uint16)(unsafe.Add(a, uint32(y)+4)))
	if W&T != 0 {
		goto t
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if X&1 != 0 {
		p = V
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)+8))
	Y = base.I32_extend16_s(W)
	if Y < 0 {
		goto u
	}
	z = Y >> 5
v:
	aI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	A = base.I32_extend16_s(X)
	if A < 0 {
		goto w
	}
	Z = A >> 5
x:
	if z != Z {
		p = V
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if A&2 != 0 {
		goto y
	}
	aa = aJ
z:
	aK = Fn26726(m, y, aa, z)
	a = m.M
	p = base.B2i32(aK != 0)
f:
	if p&1 != 0 {
		d = T
		goto a
	}
h:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	i = Fn24574(m, l0, f+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	j = Fn24574(m, l1, f+12)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN <= 0 {
		goto A
	}
	if j == 0 {
		G = h
		goto B
	}
	ao = h
C:
	a4 = Fn26607(m, j)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto b
	}
	Fn24939(m, a4)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto b
	}
	G = ao
B:
	if i == 0 {
		d = G
		goto a
	}
	a7 = Fn26607(m, i)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto b
	}
	Fn24939(m, a7)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto b
	}
	d = G
a:
	m.G0 = f + 16
	return d
k:
	d = 1
	goto a
l:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if ax != ay {
		g = e
		goto c
	}
	goto m
o:
	d = 1
	goto a
p:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC)+28)))
	if uint32(aD) < 32 {
		goto h
	}
	goto q
r:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(x)+28)))
	if uint32(aE) < 32 {
		goto h
	}
	goto s
t:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	p = aG
	goto f
u:
	z = aH
	goto v
w:
	Z = aI
	goto x
y:
	aa = x + 30
	goto z
b:
	return 0
A:
	B = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if B != aO {
		s = h
		goto d
	}
	if 0 < B {
		goto D
	}
E:
	b = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if b != 0 {
		goto F
	}
	E = 0
G:
	q = *(*int32)(unsafe.Add(a, uint32(j)+44))
	if q != 0 {
		goto H
	}
	if E == 0 {
		goto i
	}
	F = 0
j:
	ao = F
	goto C
d:
	F = s
	goto j
D:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = aP
	D = aQ
	ab = B
I:
	aR = *(*int32)(unsafe.Add(a, uint32(D)))
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR != aS {
		s = h
		goto d
	}
	ac = 4
	ad = ab - 1
	if ad != 0 {
		C = C + ac
		D = D + ac
		ab = ad
		goto I
	}
	goto E
F:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = base.B2i32(aT != 0)
	goto G
i:
	if b == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aV == 0 {
		goto g
	}
	ae = 0
	aW = m.G0
	c = aW - 16
	m.G0 = c
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if af != aX {
		k = ae
		goto e
	}
	ag = 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aY == 0 {
		k = ag
		goto e
	}
	if af <= 0 {
		k = ag
		goto e
	}
	r = 0
	ah = ae
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(aZ+r)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(a0+r)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	al = 0
	am = base.B2i32(ak != al)
	if ak == al {
		k = am
		goto e
	}
	an = ah + 1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if an < a3 {
		r = r + 4
		ah = an
		goto J
	}
	k = am
e:
	m.G0 = c + 16
	if k != 0 {
		goto g
	}
	F = 0
	goto j
H:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if E^base.B2i32(aU != 0) != 0 {
		s = h
		goto d
	}
	goto i
g:
	s = 1
	goto d
}
func Fn25286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var aB, d, aC, r, aD, aE, aF, aG, aH, b, aI, N, aJ, s, aK, O int32
	var i, j, P, aL, t, k, u, Q, R, S, e, aM, T, aN, v, w int32
	var U, V, x, W, y, X, Y, Z, aa, ab, f, z, aO, ac, l, n int32
	var ad, aP, A, o, B, ae, af, ag, g, aQ, ah, aR, C, D, ai, aj int32
	var E, ak, F, al, am, an, ao, ap, h, aq, ar, c, aS, G, aT, aU int32
	var aV, aW, H, aX, aY, aZ, a0, I, as, at, a1, a2, au, a3, a4, a5 int32
	var a6, a7, av, aw, a8, a9, ba, bb, J, bc, bd, be, bf, bg, bh, bi int32
	var bj, K, bk, bl, bm, bn, bo, p, bp, q, bq, br, ax, bs, ay, bt int32
	var az, aA, L, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	_, _, _, _, _ = aE, aY, bd, bl, bv
	aB = m.G0
	d = aB - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn25472(m, 64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if r != 0 {
		goto h
	}
i:
	Fn26445(m, aC, r, l5, d+12)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	if l6 != 0 {
		goto j
	}
	bo = m.G0
	p = bo - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	q = Fn26443(m, bp, l2)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if q == 0 {
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = Fn26443(m, br, l3)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	if ax == 0 {
		goto c
	}
	ay = Fn27080(m, l0+116, l4)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if ay < 0 {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = ax & base.I32_rotl(int32(-2), ay)
	if aA != 0 {
		goto k
	}
	Fn26452(m, az, l3)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+24))
	if bA != 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn26452(m, bB, l2)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
c:
	m.G0 = p + 16
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn26452(m, bD, l1)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
f:
	m.G0 = d + 16
	return
a:
	return
h:
	aE = Fn26707(m, r, l1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	goto i
j:
	aH = m.G0
	b = aH - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	N = Fn26443(m, aI, l2)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	I = N
m:
	as = l0 + 116
	at = Fn27080(m, as, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	if at < 0 {
		goto n
	}
	aw = at
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	a9 = Fn26443(m, a8, l3)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	J = Fn25472(m, 64)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if J != 0 {
		goto p
	}
q:
	Fn26449(m, bb, J, int32(int64(a9)|int64(int32(1)<<(uint(aw)%32))), b+12)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	bh = Fn26455(m, bg, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh != 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	K = Fn25472(m, 64)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	if K != 0 {
		goto r
	}
s:
	Fn26449(m, bj, K, 1, d+12)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	goto f
l:
	s = 0
	aK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	O = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if O < s {
		goto t
	}
	i = O >> 5
u:
	j = 3
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if P&1 != 0 {
		f = 255
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	t = base.I32_extend16_s(P)
	if t < 0 {
		goto v
	}
	k = t >> 5
w:
	if s < k {
		goto x
	}
	u = k
y:
	Q = k - u
	if i < Q {
		goto z
	}
	R = Q
A:
	S = 0
	if S <= i {
		goto B
	}
	e = S
C:
	aM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	T = 23946836
	aN = base.B2i32(e < j)
	v = base.B2i32(j < e) - aN
	if e < j {
		goto D
	}
	w = j
E:
	if w <= 0 {
		f = v
		goto d
	}
	if t&2 != 0 {
		goto F
	}
	U = aM
G:
	V = u<<1 + U
	if V == T {
		f = v
		goto d
	}
	x = V
	W = w + 1
	y = T
H:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if X == Y {
		goto I
	}
	f = int32(uint32(X-Y)>>15) | 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23946836
	if base.I32_extend8_s(f) != 0 {
		goto J
	}
	ar = 125
K:
	c = Fn25472(m, 56)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	G = c + 4
	Fn26437(m, G, ar, b+12)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aU {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 15819
	aV = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < aV {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	H = Fn25472(m, 64)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	if H != 0 {
		goto L
	}
M:
	Fn26445(m, aW, H, c, b+12)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	I = c
	goto m
t:
	i = aK
	goto u
v:
	k = aL
	goto w
x:
	u = s
	goto y
z:
	R = i
	goto A
B:
	e = R
	goto C
D:
	w = e
	goto E
F:
	U = l2 + 6
	goto G
I:
	Z = 2
	aa = 1
	ab = W - aa
	if aa < ab {
		x = x + Z
		W = ab
		y = y + Z
		goto H
	}
	f = v
	goto d
J:
	z = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ac = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if ac < z {
		goto N
	}
	l = ac >> 5
O:
	n = 3
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if ad&1 != 0 {
		h = 255
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = base.I32_extend16_s(ad)
	if A < 0 {
		goto P
	}
	o = A >> 5
Q:
	if z < o {
		goto R
	}
	B = o
S:
	ae = o - B
	if l < ae {
		goto T
	}
	af = ae
U:
	ag = 0
	if ag <= l {
		goto V
	}
	g = ag
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ah = 23946844
	aR = base.B2i32(g < n)
	C = base.B2i32(n < g) - aR
	if g < n {
		goto X
	}
	D = n
Y:
	if D <= 0 {
		h = C
		goto e
	}
	if A&2 != 0 {
		goto Z
	}
	ai = aQ
aa:
	aj = B<<1 + ai
	if aj == ah {
		h = C
		goto e
	}
	E = aj
	ak = D + 1
	F = ah
ab:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if al == am {
		goto ac
	}
	h = int32(uint32(al-am)>>15) | 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23946844
	if base.I32_extend8_s(h) != 0 {
		goto ad
	}
	aq = 23
ae:
	ar = aq
	goto K
N:
	l = aO
	goto O
P:
	o = aP
	goto Q
R:
	B = z
	goto S
T:
	af = l
	goto U
V:
	g = af
	goto W
X:
	D = g
	goto Y
Z:
	ai = l2 + 6
	goto aa
ac:
	an = 2
	ao = 1
	ap = ak - ao
	if ao < ap {
		E = E + an
		ak = ap
		F = F + an
		goto ab
	}
	h = C
	goto e
ad:
	aq = 3
	goto ae
L:
	aY = Fn26707(m, H, l2)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 30 < a2 {
		goto b
	}
	au = Fn25472(m, 64)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if au == 0 {
		goto b
	}
	a4 = Fn26707(m, au, l4)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	Fn27072(m, as, a4, b+12)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < a7 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if av <= 0 {
		goto b
	}
	aw = av - 1
	goto o
p:
	bd = Fn26707(m, J, l3)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	goto q
r:
	bl = Fn26707(m, K, l1)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	goto s
k:
	L = Fn25472(m, 64)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	if L != 0 {
		goto af
	}
g:
	Fn26449(m, az, L, aA, p+12)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	goto c
af:
	bv = Fn26707(m, L, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn25396(m *base.Module) {
	a := m.M
	var W, b, X, u, p, Y, Z, v, w, x, aa, j, ab, ac, ad, ae int32
	var af, ag, ah, y, ai, h, aj, i, ak, al, am, z, an, ao, ap, aq int32
	var k, g, A, c, ar, as, B, q, r, C, at, D, E, F, G, H int32
	var I, J, d, e, K, au, L, av, N, aw, O, ax, l, ay, az, aA int32
	var aB, P, aC, f, aD, aE, aF, s, Q, R, aG, S, aH, T, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, U, aQ, aR, aS, aT, n, o, aU, aV, aW int32
	var aX, aY, aZ, a0, t, a1, a2, a3, V, a4 int32
	var a5 int64
	_ = an
	W = m.G0
	b = W - 144
	m.G0 = b
	Fn24990(m, 19, 17420)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	p = Fn26433(m, 15835, 15836, u, b+132)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = p
	Z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	v = 0
	if p != 0 {
		goto h
	}
	w = v
i:
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 15819
	x = Fn25472(m, 24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if x != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[121])) = 0
	ag = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn26438(m, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
d:
	m.G0 = b + 144
	return
a:
	return
h:
	w = base.B2i32(Z <= v)
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[120])) = 0
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 16973
	y = Fn26872(m, 0, 23950024, b+132)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = Fn26859(m, y, 23950146, 0, b+132)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	i = b + 20
	base.MemoryFill(m, i, int32(0), int32(112))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < ak {
		goto b
	}
n:
	if h == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+104))
	am = *(*int32)(unsafe.Add(a, uint32(h)+108))
	z = base.B2i32(al < am-1)
p:
	if z == 0 {
		goto b
	}
	an = Fn26847(m, h, i, b+132)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < ap {
		goto b
	}
	if i == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	k = aq
r:
	g = Fn28022(m, k)
	a = m.M
	A = g << 1
	c = Fn25472(m, A+2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if c == 0 {
		goto s
	}
	if g <= 0 {
		goto e
	}
	B = g & 7
	if B == 0 {
		goto t
	}
	q = k
	r = c
	C = B
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(at)
	D = r + 2
	E = 1
	F = q + E
	G = C - E
	if G != 0 {
		q = F
		r = D
		C = G
		goto u
	}
	H = F
	I = D
	J = g & -8
v:
	if uint32(g) < 8 {
		goto e
	}
	d = H
	e = I
	K = J + 8
w:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(au)
	L = 2
	av = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	*(*uint16)(unsafe.Add(a, uint32(e+L))) = uint16(av)
	N = 4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d+L))))
	*(*uint16)(unsafe.Add(a, uint32(e+N))) = uint16(aw)
	O = 6
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	*(*uint16)(unsafe.Add(a, uint32(e+O))) = uint16(ax)
	l = 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d+N))))
	*(*uint16)(unsafe.Add(a, uint32(e+l))) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	*(*uint16)(unsafe.Add(a, uint32(e+10))) = uint16(az)
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	*(*uint16)(unsafe.Add(a, uint32(e+12))) = uint16(aA)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	*(*uint16)(unsafe.Add(a, uint32(e+14))) = uint16(aB)
	P = K - l
	if l < P {
		d = d + l
		e = e + 16
		K = P
		goto w
	}
e:
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(c+A))) = uint16(aC)
	f = Fn25472(m, 64)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if f != 0 {
		goto x
	}
	U = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < aQ {
		n = U
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 7
	n = U
	o = c
c:
	Fn25474(m, o)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if n != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV <= 0 {
		goto n
	}
b:
	Fn26834(m, h)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	Fn26834(m, y)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if 0 < aY {
		goto y
	}
z:
	Fn26834(m, i)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto d
k:
	j = Fn27066(m, x, 0, 16976, b+132)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = j
	ac = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ac <= 0 {
		goto m
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	m.T0[ae].(func(*base.Module, int32))(m, j)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto l
o:
	z = 0
	goto p
q:
	k = 0
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 7
	Fn25474(m, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
t:
	H = k
	I = c
	J = g
	goto v
f:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	m.T0[aS].(func(*base.Module, int32))(m, f)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	n = aI
	o = c
	goto c
x:
	aE = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aE)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aF == 0 {
		goto A
	}
	s = c + 2
	Q = 0
B:
	R = Q + 1
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aG != 0 {
		s = s + 2
		Q = R
		goto B
	}
	S = R
C:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	Fn26754(m, f, b+8)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	aI = base.B2i32(0 < T)
	if 0 < T {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[120]))
	aK = Fn26443(m, aJ, f)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if aK != 0 {
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn26445(m, aM, f, c, b+132)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn27072(m, aO, c, b+132)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	n = 0
	o = 0
	goto c
A:
	S = 0
	goto C
y:
	aZ = *(*int32)(unsafe.Add(a, _consts[120]))
	Fn26438(m, aZ)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[121]))
	if t != 0 {
		goto D
	}
g:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = V
	*(*int32)(unsafe.Add(a, _consts[120])) = V
	goto z
D:
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.T0[a2].(func(*base.Module, int32))(m, t)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn25701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, aa, b, c, h, d, ab, f, ac, ad, ae, af, ag, i, ah, y int32
	var ai, z, A, q, B, C, aj, r, D, E, ak, F, al, G, am, j int32
	var an, g, H, I, ao, J, ap, s, K, L, t, aq, ar, N, O, P int32
	var as, u, Q, v, at, k, au, av, aw, R, l, w, x, S, T, n int32
	var U, V, o, e, ax, ay, az, W, aA, X, Y, aB, aC, aD, aE, aF int32
	var Z int32
	_ = aB
	p = 0
	aa = m.G0
	b = aa - 80
	m.G0 = b
	c = b + 16
	h = b + 12
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l1 < ab {
		o = p
		goto b
	}
	if l1&-1024 != 55296 {
		goto g
	}
	g = 1
h:
	H = g & 65535
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+10)))
	if uint32(H) < uint32(I) {
		o = p
		goto b
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(d)+30)))
	if uint32(ao) <= uint32(H) {
		o = p
		goto b
	}
	J = g & 65535
	if I != J {
		goto i
	}
j:
	s = l1 - 44032
	K = 28
	L = base.I32_div_s(s, K)
	t = s - L*K
	if t == 0 {
		goto k
	}
	N = l1 - t
	O = t
	P = 4519
l:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	as = P + O
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(as)
	e = c
a:
	if e != 0 {
		goto m
	}
	Z = 0
n:
	m.G0 = b + 80
	return Z
b:
	e = o
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(l1) <= 65535 {
		goto o
	}
	if uint32(l1) <= 1114111 {
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = am - 1
c:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(ac+j<<1))))
	g = an
	goto h
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>5)&134217726))))
	j = ae + l1&63
	goto c
p:
	af = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if af <= l1 {
		goto q
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f)+22)))
	if ah != 0 {
		goto r
	}
	y = 2040
s:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(i+l1>>14<<1+y))))
	z = int32(*(*int16)(unsafe.Add(a, uint32(i+int32(uint32(l1)>>8)&62+ai<<1))))
	A = z & 65535
	q = int32(uint32(l1) >> 4)
	B = q & 31
	if 0 <= z {
		goto t
	}
	r = 1
	D = 2
	E = i + A&32767<<(uint(r)%32) + q&24<<(uint(r)%32) + int32(uint32(B)>>(uint(D)%32))&6
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	F = q & 7 << (uint(r) % 32)
	al = int32(*(*uint16)(unsafe.Add(a, uint32(E+F)+2)))
	G = ak<<(uint(F+D)%32)&196608 | al
u:
	j = G + l1&15
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = ag - 2
	goto c
r:
	y = 128
	goto s
t:
	C = 1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(i+B<<(uint(C)%32)+A<<(uint(C)%32)))))
	G = aj
	goto u
v:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+26)))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	v = g & 65535
	if uint32(v) < uint32(Q) {
		goto d
	}
	if uint32(u&65535) <= uint32(v) {
		goto d
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(d)+24)))
	k = l1 + int32(uint32(g&65528)>>3) - at
	if uint32(k) <= 65535 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	au = int32(uint32(k)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(au)
	av = k&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(av)
	e = c
	goto a
i:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if J != ap|1 {
		goto v
	}
	goto j
k:
	aq = base.I32_rem_s(L, int32(21))
	ar = base.I32_div_s(s, int32(588))
	N = ar + 4352
	O = aq
	P = 4449
	goto l
d:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(u&65535) <= uint32(v) {
		goto x
	}
	R = g
y:
	l = aw + R&65534
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	x = w & 31
	if w&64 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	o = l + 2
	goto b
w:
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = c
	goto a
x:
	R = g + Q - u
	goto y
z:
	S = 31
	T = l + w<<24>>(uint(S)%32)<<1 - 2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if uint32(n) <= uint32(S) {
		goto A
	}
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(n)
	U = x - 2
	if U <= 0 {
		goto e
	}
	V = U << 1
	if V == 0 {
		goto e
	}
	base.MemoryCopy(m, b+18, l+6, V)
e:
	*(*int32)(unsafe.Add(a, uint32(h))) = x - 1
	e = c
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	e = T - n<<1
	goto a
m:
	if b+16 == e {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	aD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26706(m, l2, 0, b+8, aD)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
C:
	Z = 1
	goto n
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if ay&1 != 0 {
		goto D
	}
E:
	W = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if X < W {
		goto F
	}
	Y = X >> 5
G:
	aB = Fn26711(m, l2, W, Y, b+16, 0, ax)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto f
	}
	goto C
D:
	az = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(az)
	goto E
F:
	Y = aA
	goto G
f:
	return 0
}
func Fn26298(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, G, v, b, l, aX, w, x, am, H, i, I, J, K, L, aY int32
	var N, O, y, P, Q, R, S, T, aZ, U, V, W, z, X, Y, Z int32
	var aa, ab, n, A, e, an, ao, ac, ap, ad, a0, ae, aq, ar, as, at int32
	var au, av, c, aw, d, a1, ax, a2, ay, a3, az, a4, aA, a5, aB, a6 int32
	var aC, a7, aD, a8, B, aE, aF, af, a9, ba, aG, aH, aI, g, ag, o int32
	var p, f, j, k, C, q, aJ, h, aK, aL, aM, aN, bb, ah, aO, bc int32
	var bd, r, D, ai, aP, be, s, E, aj, aQ, bf, t, F, ak, aR, bg int32
	var aS, aT, aU, aV, bh, bi, bj, aW, u, bk int32
	al = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(v) {
		goto j
	}
k:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aX == 1 {
		goto l
	}
	af = l
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if aG != 0 {
		goto n
	}
	aH = al
	aI = 0
o:
	g = ba
	ag = aI
	o = a9
	p = aG
	f = aH
	j = G
	k = al
d:
	if ag == 0 {
		goto p
	}
	if uint32(v) <= uint32(f) {
		goto q
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aJ&64512 != 56320 {
		aU = p
		aV = f
		goto e
	}
	h = p<<10 + aJ - 56613888
	aK = f
	aL = f + 2
r:
	aM = int32(uint32(h) >> 8)
	aN = int32(uint32(h)>>16) & 31
	if uint32(g) < uint32(b) {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(ah)+63)))
	bc = aO + 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+63)) = uint8(bc)
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(ah+aO+76))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = g
	D = o
t:
	if uint32(b) <= uint32(r) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	s = r + 1
	E = D + 4
v:
	if uint32(b) <= uint32(s) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	t = s + 1
	F = E + 4
x:
	if uint32(b) <= uint32(t) {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	aS = t + 1
	aT = F + 4
z:
	g = aS
	ag = 0
	o = aT
	p = h
	f = aK
	j = aL
	k = k + base.B2i32(h&2031616 != 0) + 1
	goto d
l:
	w = 24292744
	x = 4
	am = l0 + 16
	H = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	if H == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto f
	}
	if uint32(i) < uint32(b) {
		goto A
	}
	Y = w
	Z = i
	aa = x
	ab = I
g:
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	n = Y
	A = Z
	e = aa
b:
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	if 0 < e {
		goto B
	}
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+52)) = 0
	af = aF
	goto m
A:
	Q = w
	R = x
	S = i
	T = I
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	U = 1
	V = R - U
	W = T + 4
	z = S + U
	X = Q + U
	if uint32(R) < 2 {
		Y = X
		Z = z
		aa = V
		ab = W
		goto g
	}
	if uint32(z) < uint32(b) {
		Q = X
		R = V
		S = z
		T = W
		goto D
	}
	Y = X
	Z = z
	aa = V
	ab = W
	goto g
f:
	if uint32(b) <= uint32(i) {
		goto E
	}
	J = w
	K = x
	L = i
F:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aY)
	N = 1
	O = K - N
	y = L + N
	P = J + N
	if uint32(K) < 2 {
		n = P
		A = y
		e = O
		goto b
	}
	if uint32(y) < uint32(b) {
		J = P
		K = O
		L = y
		goto F
	}
	n = P
	A = y
	e = O
	goto b
E:
	n = w
	A = i
	e = x
	goto b
B:
	if l == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(e)
	an = l + 76
	ao = e & 7
	if ao == 0 {
		goto G
	}
	ac = n
	ap = ao
	ad = an
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a0)
	ae = 1
	aq = ad + ae
	ar = ac + ae
	as = ap - ae
	if as != 0 {
		ac = ar
		ap = as
		ad = aq
		goto H
	}
	at = ar
	au = aq
	av = e & -8
I:
	if uint32(e) < 8 {
		goto h
	}
	c = at
	aw = av + 8
	d = au
J:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a1)
	ax = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	*(*uint8)(unsafe.Add(a, uint32(d+ax))) = uint8(a2)
	ay = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ay))))
	*(*uint8)(unsafe.Add(a, uint32(d+ay))) = uint8(a3)
	az = 3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	*(*uint8)(unsafe.Add(a, uint32(d+az))) = uint8(a4)
	aA = 4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aA))))
	*(*uint8)(unsafe.Add(a, uint32(d+aA))) = uint8(a5)
	aB = 5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aB))))
	*(*uint8)(unsafe.Add(a, uint32(d+aB))) = uint8(a6)
	aC = 6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aC))))
	*(*uint8)(unsafe.Add(a, uint32(d+aC))) = uint8(a7)
	aD = 7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aD))))
	*(*uint8)(unsafe.Add(a, uint32(d+aD))) = uint8(a8)
	B = 8
	aE = aw - B
	if B < aE {
		c = c + B
		aw = aE
		d = d + B
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	at = n
	au = an
	av = e
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = 0
	aH = G
	aI = 1
	goto o
a:
	if uint32(v) <= uint32(u) {
		goto c
	}
	if uint32(g) < uint32(b) {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bk {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	u = aW
	goto a
i:
	goto K
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+56)) = p
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bj != 0 {
		aW = f
		goto i
	}
	u = f
	goto a
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+56)) = aU
	aW = aV
	goto i
p:
	if uint32(v) <= uint32(j) {
		goto L
	}
	if uint32(b) <= uint32(g) {
		goto M
	}
	C = j + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if q&63488 != 55296 {
		h = q
		aK = C
		aL = C
		goto r
	}
	if q&56320 != 55296 {
		aU = q
		aV = C
		goto e
	}
	ag = 1
	p = q
	f = C
	goto d
L:
	u = j
	goto a
M:
	u = j
	goto a
s:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bb)
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	r = g + 1
	D = o + 4
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(ai)+63)))
	be = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+63)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(ai+aP+76))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
	E = D
	goto v
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(aj)+63)))
	bf = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+63)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(aj+aQ+76))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	t = s
	F = E
	goto x
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(ak)+63)))
	bg = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+63)) = uint8(bg)
	*(*uint8)(unsafe.Add(a, uint32(ak+aR+76))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aS = t
	aT = F
	goto z
}
func Fn26301(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, o, s, t, i, af, J, ag, K, L, ah, N, O, A, p, b int32
	var c, d, e, j, P, Q, R, B, C, S, u, T, U, D, E, V int32
	var v, W, F, G, H, I, k, w, x, y, X, Y, g, f, h, q int32
	var ai, Z, aa, ab, aj, ak, l, n, r, al, ac, ad, ae int32
	z = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = o + 37
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = int32(*(*int8)(unsafe.Add(a, uint32(o)+36)))
	if K <= z {
		goto e
	}
	if uint32(t) <= uint32(J) {
		goto e
	}
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+36)) = uint8(L)
	ah = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = L
	N = ah - 1
	O = 1
i:
	A = O
	p = N
	b = ag
	c = K
	d = J
	e = af
	j = z
f:
	if A == 0 {
		goto j
	}
	if 3 < uint32(c) {
		goto k
	}
	if uint32(i) <= uint32(b) {
		w = p
		x = b
		y = c
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(Q)
	R = 1
	B = b + R
	C = int32(int64(Q<<(uint(c<<3)%32)) | int64(p))
	S = 4
	u = c + R
	if u == S {
		goto l
	}
	if uint32(i) <= uint32(B) {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(u+s))) = uint8(T)
	U = 2
	D = b + U
	E = int32(int64(T<<(uint(u<<3)%32)) | int64(C))
	V = 4
	v = c + U
	if v == V {
		goto n
	}
	if uint32(i) <= uint32(D) {
		goto o
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(v+s))) = uint8(W)
	F = 3
	G = b + F
	H = int32(int64(W<<(uint(v<<(uint(F)%32))%32)) | int64(E))
	I = 4
	k = c + F
	if k == I {
		goto p
	}
	if uint32(G) < uint32(i) {
		goto q
	}
	w = H
	x = G
	y = k
c:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(X)+44)) = w + 1
	*(*uint8)(unsafe.Add(a, uint32(X)+36)) = uint8(y)
	l = x
	n = d
	r = e
b:
	if uint32(i) <= uint32(l) {
		goto d
	}
	if uint32(n) < uint32(t) {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < al {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	return
e:
	N = z
	O = 0
	goto i
g:
	A = 0
	p = f
	b = h
	c = q
	d = ac
	e = ad
	j = ae
	goto f
j:
	if uint32(i) <= uint32(b) {
		l = b
		n = d
		r = e
		goto b
	}
	P = 0
	if uint32(t) <= uint32(d) {
		l = b
		n = d
		r = e
		goto b
	}
	A = 1
	p = P
	c = P
	goto f
a:
	if 1114111 < uint32(f) {
		goto h
	}
	if f&2095104 == 55296 {
		goto h
	}
	if uint32(f) <= 65535 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	ai = int32(uint32(f)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ai)
	Z = f&1023 | -9216
	aa = d + 2
	if uint32(aa) < uint32(t) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(ab)+116)) = uint16(Z)
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(ab)+65)) = uint8(aj)
	l = h
	n = aa
	r = e + 4
	goto b
k:
	g = c
	f = p
	h = b
	q = c
	goto a
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(k+s))) = uint8(Y)
	g = I
	f = int32(int64(Y<<(uint(k<<3)%32)) | int64(H))
	h = b + 4
	q = k
	goto a
l:
	g = S
	f = C
	h = B
	q = c
	goto a
m:
	w = C
	x = B
	y = u
	goto c
n:
	g = V
	f = E
	h = D
	q = c
	goto a
o:
	w = E
	x = D
	y = v
	goto c
p:
	g = I
	f = H
	h = G
	q = k
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(ak)+36)) = uint8(g)
	l = h
	n = d
	r = e
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	ac = d + 2
	ad = e + 4
	ae = g + j
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(Z)
	ac = d + 4
	ad = e + 8
	ae = g + j
	goto g
}
func Fn26303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, G, v, b, l, aX, w, x, am, H, i, I, J, K, L, aY int32
	var N, O, y, P, Q, R, S, T, aZ, U, V, W, z, X, Y, Z int32
	var aa, ab, n, A, e, an, ao, ac, ap, ad, a0, ae, aq, ar, as, at int32
	var au, av, c, aw, d, a1, ax, a2, ay, a3, az, a4, aA, a5, aB, a6 int32
	var aC, a7, aD, a8, B, aE, aF, af, a9, ba, aG, aH, aI, ag, g, o int32
	var p, f, j, k, C, q, aJ, h, aK, aL, aM, aN, ah, aO, bb, r int32
	var D, ai, aP, bc, s, E, aj, aQ, bd, t, F, ak, aR, be, bf, bg int32
	var aS, aT, aU, aV, bh, bi, bj, aW, u, bk int32
	al = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(G) < uint32(v) {
		goto j
	}
k:
	return
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if aX == 1 {
		goto l
	}
	af = l
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(af)+56))
	if aG != 0 {
		goto n
	}
	aH = al
	aI = 0
o:
	ag = aI
	g = ba
	o = a9
	p = aG
	f = aH
	j = G
	k = al
d:
	if ag == 0 {
		goto p
	}
	if uint32(v) <= uint32(f) {
		goto q
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if aJ&64512 != 56320 {
		aU = p
		aV = f
		goto e
	}
	h = p<<10 + aJ - 56613888
	aK = f
	aL = f + 2
r:
	aM = int32(uint32(h) >> 8)
	aN = int32(uint32(h)>>16) & 31
	if uint32(g) < uint32(b) {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aO = int32(*(*int8)(unsafe.Add(a, uint32(ah)+63)))
	bb = aO + 1
	*(*uint8)(unsafe.Add(a, uint32(ah)+63)) = uint8(bb)
	*(*uint8)(unsafe.Add(a, uint32(ah+aO+76))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	r = g
	D = o
t:
	if uint32(b) <= uint32(r) {
		goto u
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	s = r + 1
	E = D + 4
v:
	if uint32(b) <= uint32(s) {
		goto w
	}
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	t = s + 1
	F = E + 4
x:
	if uint32(b) <= uint32(t) {
		goto y
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(bg)
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	aS = t + 1
	aT = F + 4
z:
	ag = 0
	g = aS
	o = aT
	p = h
	f = aK
	j = aL
	k = k + base.B2i32(h&2031616 != 0) + 1
	goto d
l:
	w = 24292752
	x = 4
	am = l0 + 16
	H = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(am)))
	if H == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		goto f
	}
	if uint32(i) < uint32(b) {
		goto A
	}
	Y = w
	Z = i
	aa = x
	ab = I
g:
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	n = Y
	A = Z
	e = aa
b:
	*(*int32)(unsafe.Add(a, uint32(am))) = A
	if 0 < e {
		goto B
	}
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(aF)+52)) = 0
	af = aF
	goto m
A:
	Q = w
	R = x
	S = i
	T = I
D:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(T))) = -1
	U = 1
	V = R - U
	W = T + 4
	z = S + U
	X = Q + U
	if uint32(R) < 2 {
		Y = X
		Z = z
		aa = V
		ab = W
		goto g
	}
	if uint32(z) < uint32(b) {
		Q = X
		R = V
		S = z
		T = W
		goto D
	}
	Y = X
	Z = z
	aa = V
	ab = W
	goto g
f:
	if uint32(b) <= uint32(i) {
		goto E
	}
	J = w
	K = x
	L = i
F:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(aY)
	N = 1
	O = K - N
	y = L + N
	P = J + N
	if uint32(K) < 2 {
		n = P
		A = y
		e = O
		goto b
	}
	if uint32(y) < uint32(b) {
		J = P
		K = O
		L = y
		goto F
	}
	n = P
	A = y
	e = O
	goto b
E:
	n = w
	A = i
	e = x
	goto b
B:
	if l == 0 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+63)) = uint8(e)
	an = l + 76
	ao = e & 7
	if ao == 0 {
		goto G
	}
	ac = n
	ap = ao
	ad = an
H:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(a0)
	ae = 1
	aq = ad + ae
	ar = ac + ae
	as = ap - ae
	if as != 0 {
		ac = ar
		ap = as
		ad = aq
		goto H
	}
	at = ar
	au = aq
	av = e & -8
I:
	if uint32(e) < 8 {
		goto h
	}
	c = at
	aw = av + 8
	d = au
J:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a1)
	ax = 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	*(*uint8)(unsafe.Add(a, uint32(d+ax))) = uint8(a2)
	ay = 2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+ay))))
	*(*uint8)(unsafe.Add(a, uint32(d+ay))) = uint8(a3)
	az = 3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	*(*uint8)(unsafe.Add(a, uint32(d+az))) = uint8(a4)
	aA = 4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aA))))
	*(*uint8)(unsafe.Add(a, uint32(d+aA))) = uint8(a5)
	aB = 5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aB))))
	*(*uint8)(unsafe.Add(a, uint32(d+aB))) = uint8(a6)
	aC = 6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aC))))
	*(*uint8)(unsafe.Add(a, uint32(d+aC))) = uint8(a7)
	aD = 7
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aD))))
	*(*uint8)(unsafe.Add(a, uint32(d+aD))) = uint8(a8)
	B = 8
	aE = aw - B
	if B < aE {
		c = c + B
		aw = aE
		d = d + B
		goto J
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	goto C
G:
	at = n
	au = an
	av = e
	goto I
n:
	*(*int32)(unsafe.Add(a, uint32(af)+56)) = 0
	aH = G
	aI = 1
	goto o
a:
	if uint32(v) <= uint32(u) {
		goto c
	}
	if uint32(g) < uint32(b) {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < bk {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	goto k
K:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	u = aW
	goto a
i:
	goto K
q:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bi)+56)) = p
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bj != 0 {
		aW = f
		goto i
	}
	u = f
	goto a
e:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(bh)+56)) = aU
	aW = aV
	goto i
p:
	if uint32(v) <= uint32(j) {
		goto L
	}
	if uint32(b) <= uint32(g) {
		goto M
	}
	C = j + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if q&63488 != 55296 {
		h = q
		aK = C
		aL = C
		goto r
	}
	if q&56320 != 55296 {
		aU = q
		aV = C
		goto e
	}
	ag = 1
	p = q
	f = C
	goto d
L:
	u = j
	goto a
M:
	u = j
	goto a
s:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	r = g + 1
	D = o + 4
	goto t
u:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aP = int32(*(*int8)(unsafe.Add(a, uint32(ai)+63)))
	bc = aP + 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+63)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(ai+aP+76))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	s = r
	E = D
	goto v
w:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(aj)+63)))
	bd = aQ + 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+63)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(aj+aQ+76))) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	t = s
	F = E
	goto x
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = int32(*(*int8)(unsafe.Add(a, uint32(ak)+63)))
	be = aR + 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+63)) = uint8(be)
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+aR+76))) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	aS = t
	aT = F
	goto z
}
func Fn26306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aJ, b1, dx, b2, N, gn, aK, O, R, dy, bb, bc, gp, ad, bd, gq int32
	var gr, dz, aL, gs, dA, b3, dB, gt, b4, b5, S, aM, be, bf, dC, dD int32
	var dE, gu, dF, dG, b6, aN, b, G, n, dH, dI, dJ, b7, b8, b9, dK int32
	var dL, ca, cb, cc, dM, dN, cd, ce, cf, bg, bh, bi, dO, dP, dQ, w int32
	var T, ae, gv, dR, dS, dT, gw, gx, af, ag, gy, dU, cg, bj, ch, ci int32
	var dV, dW, cj, ck, aO, dX, gz, dY, aP, bk, bl, ah, dZ, gA, d0, d1 int32
	var gB, d2, d3, cl, aQ, c, j, o, d4, d5, d6, cm, cn, d7, bm, d8 int32
	var d9, co, cp, ea, bn, eb, cq, cr, cs, ct, ai, bo, bp, bq, ec, ed int32
	var aR, x, U, aS, gC, ee, ef, eg, gD, gE, aj, ak, gF, eh, gG, cu int32
	var aT, br, bs, al, gH, ei, gI, ej, ek, gJ, el, em, cv, aU, d, k int32
	var p, y, am, en, eo, ep, cw, cx, eq, bt, er, es, cy, cz, et, bu int32
	var eu, cA, cB, cC, cD, an, bv, bw, bx, ev, ew, V, z, W, aV, gK int32
	var ex, ey, ez, gL, gM, ao, ap, aW, gN, eA, eB, eC, gO, eD, gP, cE int32
	var cF, eE, cG, eF, cH, aX, eG, gQ, eH, aY, by, bz, aq, eI, gR, eJ int32
	var eK, gS, eL, eM, cI, aZ, e, H, q, eN, eO, eP, cJ, cK, cL, eQ int32
	var eR, cM, cN, cO, eS, eT, cP, cQ, cR, bA, bB, bC, eU, eV, eW, A int32
	var X, ar, gT, eX, eY, eZ, gU, gV, as, at, gW, e0, gX, cS, a0, bD int32
	var bE, au, gY, e1, gZ, e2, e3, g0, e4, e5, cT, a1, f, I, r, B int32
	var av, e6, e7, e8, cU, cV, cW, e9, fa, cX, cY, cZ, fb, fc, c0, c1 int32
	var c2, bF, bG, bH, fd, fe, ff, C, Y, P, g1, fg, fh, fi, g2, g3 int32
	var aw, ax, a2, g4, fj, fk, fl, g5, fm, s, J, Q, fn, bI, g6, fo int32
	var g7, fp, a3, bJ, bK, ay, fq, g8, fr, fs, g9, ft, fu, c3, a4, g int32
	var K, t, fv, fw, fx, c4, c5, c6, fy, fz, c7, c8, c9, fA, fB, da int32
	var db, dc, bL, bM, bN, fC, fD, fE, D, Z, az, ha, fF, fG, fH, hb int32
	var hc, aA, aB, hd, fI, fJ, a5, bO, bP, aC, fK, he, fL, fM, hf, fN int32
	var fO, dd, a6, h, l, u, fP, fQ, fR, de, df, fS, bQ, fT, fU, dg int32
	var dh, fV, bR, fW, di, dj, dk, dl, aD, bS, bT, bU, fX, fY, a7, E int32
	var aa, a8, hg, fZ, f0, f1, hh, hi, aE, aF, hj, f2, dm, ab, f3, a9 int32
	var bV, bW, f4, f5, f6, hk, f7, f8, dn, ba, i, L, v, f9, ga, gb int32
	var do, dp, dq, gc, gd, dr, ds, dt, ge, gf, du, dv, dw, bX, bY, bZ int32
	var gg, gh, gi, F, ac, aG, hl, gj, gk, gl, hm, hn, aH, aI, ho, gm int32
	var b0 int32
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(b1)+48))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(N) <= uint32(b2) {
		ch = dx
		ci = b2
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = dx
	O = b2
ay:
	R = 0
	if R < gn {
		s = aK
		J = O
		Q = R
		goto a
	}
	switch aK {
	case 0:
		goto az
	case 1, 2, 3, 5, 6, 7:
		ad = aK
		bd = O
		goto L
	default:
		cg = aK
		bj = O
	case 8:
		goto M
	case 9:
		goto aA
	}
aB:
	if uint32(bj) < uint32(N) {
		aK = cg
		O = bj
		goto ay
	}
	ch = cg
	ci = bj
K:
	s = ch
	J = ci
	Q = 0
a:
	if aJ == 0 {
		goto r
	}
	if Q == 0 {
		goto r
	}
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(fn) <= uint32(aJ) {
		goto r
	}
	bI = aJ
aC:
	g6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = g6 + Q
	fo = bI + 4
	if uint32(fo) < uint32(fn) {
		bI = fo
		goto aC
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	if J != N {
		b0 = s
		goto s
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g7 == 0 {
		b0 = s
		goto s
	}
	switch s {
	case 0:
		b0 = s
		goto s
	default:
	case 8:
		goto aD
	case 9:
		goto aE
	}
	dm = s&4 + 24292756
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dm
	ab = dm + s&3
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ab
	f3 = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bV = a9 + 37
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f5 = int32(*(*int8)(unsafe.Add(a, uint32(a9)+36)))
	if f5 <= f3 {
		goto N
	}
	if uint32(bW) <= uint32(f4) {
		goto N
	}
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(a9)+36)) = uint8(f6)
	hk = *(*int32)(unsafe.Add(a, uint32(a9)+44))
	*(*int32)(unsafe.Add(a, uint32(a9)+44)) = f6
	f7 = hk - 1
	f8 = 1
aF:
	dn = f8
	ba = f7
	i = dm
	L = f5
	v = f4
O:
	if dn == 0 {
		goto aG
	}
	if 3 < uint32(L) {
		F = ba
		ac = i
		aG = L
		goto b
	}
	if uint32(ab) <= uint32(i) {
		bX = ba
		bY = i
		bZ = L
		goto t
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(L+bV))) = uint8(ga)
	gb = 1
	do = i + gb
	dp = ga | ba<<8
	dq = L + gb
	if dq == 4 {
		goto aH
	}
	if uint32(ab) <= uint32(do) {
		goto aI
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	*(*uint8)(unsafe.Add(a, uint32(dq+bV))) = uint8(gc)
	gd = 2
	dr = i + gd
	ds = gc | dp<<8
	dt = L + gd
	if dt == 4 {
		goto aJ
	}
	if uint32(ab) <= uint32(dr) {
		goto aK
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*uint8)(unsafe.Add(a, uint32(dt+bV))) = uint8(ge)
	gf = 3
	du = i + gf
	dv = ge | ds<<8
	dw = L + gf
	if dw == 4 {
		goto aL
	}
	if uint32(du) < uint32(ab) {
		goto aM
	}
	bX = dv
	bY = du
	bZ = dw
t:
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(gg)+44)) = bX + 1
	*(*uint8)(unsafe.Add(a, uint32(gg)+36)) = uint8(bZ)
	aH = bY
	aI = v
j:
	if uint32(ab) <= uint32(aH) {
		goto u
	}
	if uint32(aI) < uint32(bW) {
		goto u
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ho {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
aN:
	b0 = 8
s:
	*(*int32)(unsafe.Add(a, uint32(b1)+48)) = b0
	return
P:
	cH = eF
	aX = eE
Q:
	if cH == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aX
	if aJ == 0 {
		goto aP
	}
	cS = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = a0 + 37
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e2 = int32(*(*int8)(unsafe.Add(a, uint32(a0)+36)))
	if e2 <= cS {
		goto R
	}
	if uint32(bE) <= uint32(e1) {
		goto R
	}
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+36)) = uint8(e3)
	g0 = *(*int32)(unsafe.Add(a, uint32(a0)+44))
	*(*int32)(unsafe.Add(a, uint32(a0)+44)) = e3
	e4 = g0 - 1
	e5 = 1
aQ:
	cT = e5
	a1 = e4
	f = gZ
	I = e2
	r = e1
	B = gY
	av = cS
S:
	if cT == 0 {
		goto aR
	}
	if 3 < uint32(I) {
		C = a1
		Y = f
		P = I
		goto c
	}
	if uint32(au) <= uint32(f) {
		bF = a1
		bG = f
		bH = I
		goto v
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(I+bD))) = uint8(e7)
	e8 = 1
	cU = f + e8
	cV = e7 | a1<<8
	cW = I + e8
	if cW == 4 {
		goto aS
	}
	if uint32(au) <= uint32(cU) {
		goto aT
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cW+bD))) = uint8(e9)
	fa = 2
	cX = f + fa
	cY = e9 | cV<<8
	cZ = I + fa
	if cZ == 4 {
		goto aU
	}
	if uint32(au) <= uint32(cX) {
		goto aV
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cZ+bD))) = uint8(fb)
	fc = 3
	c0 = f + fc
	c1 = fb | cY<<8
	c2 = I + fc
	if c2 == 4 {
		goto aW
	}
	if uint32(c0) < uint32(au) {
		goto aX
	}
	bF = c1
	bG = c0
	bH = c2
v:
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(fd)+44)) = bF + 1
	*(*uint8)(unsafe.Add(a, uint32(fd)+36)) = uint8(bH)
	aw = bG
	ax = r
	a2 = B
k:
	if uint32(au) <= uint32(aw) {
		goto w
	}
	if uint32(ax) < uint32(bE) {
		goto w
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < g4 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fm = g5
aY:
	cH = 0
	aX = fm
	goto Q
x:
	eE = cE
	cG = cF
	eF = 0
	goto P
aZ:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cE = aL
	cF = aL - gP
	goto x
T:
	ck = dV
	aO = dW
U:
	if ck == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aO
	if aJ == 0 {
		goto a1
	}
	cu = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	br = aT + 37
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(aT)+36)))
	if ej <= cu {
		goto V
	}
	if uint32(bs) <= uint32(ei) {
		goto V
	}
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(aT)+36)) = uint8(ek)
	gJ = *(*int32)(unsafe.Add(a, uint32(aT)+44))
	*(*int32)(unsafe.Add(a, uint32(aT)+44)) = ek
	el = gJ - 1
	em = 1
a2:
	cv = em
	aU = el
	d = gI
	k = ej
	p = ei
	y = gH
	am = cu
W:
	if cv == 0 {
		goto a3
	}
	if 3 < uint32(k) {
		goto a4
	}
	if uint32(al) <= uint32(d) {
		bv = aU
		bw = d
		bx = k
		goto y
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(k+br))) = uint8(eo)
	ep = 1
	cw = d + ep
	cx = int32(int64(eo<<(uint(k<<3)%32)) | int64(aU))
	eq = 4
	bt = k + ep
	if bt == eq {
		goto a5
	}
	if uint32(al) <= uint32(cw) {
		goto a6
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bt+br))) = uint8(er)
	es = 2
	cy = d + es
	cz = int32(int64(er<<(uint(bt<<3)%32)) | int64(cx))
	et = 4
	bu = k + es
	if bu == et {
		goto a7
	}
	if uint32(al) <= uint32(cy) {
		goto a8
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bu+br))) = uint8(eu)
	cA = 3
	cB = d + cA
	cC = int32(int64(eu<<(uint(bu<<(uint(cA)%32))%32)) | int64(cz))
	cD = 4
	an = k + cA
	if an == cD {
		goto a9
	}
	if uint32(cB) < uint32(al) {
		goto ba
	}
	bv = cC
	bw = cB
	bx = an
y:
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ev)+44)) = bv + 1
	*(*uint8)(unsafe.Add(a, uint32(ev)+36)) = uint8(bx)
	ao = bw
	ap = p
	aW = y
l:
	if uint32(al) <= uint32(ao) {
		goto z
	}
	if uint32(ap) < uint32(bs) {
		goto z
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gN {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ap
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eD = gO
bb:
	ck = 0
	aO = eD
	goto U
L:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[122]))))
	if gq == gr {
		goto bc
	}
	dA = ad & 3
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dB = bd - b3
	if dA == dB {
		goto bd
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	b4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(b4)
	b5 = ad&4 + 24292756
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b5
	S = b5 + (dA - dB)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = aM + 37
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dD = int32(*(*int8)(unsafe.Add(a, uint32(aM)+36)))
	if dD <= b4 {
		goto X
	}
	if uint32(bf) <= uint32(dC) {
		goto X
	}
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(aM)+36)) = uint8(dE)
	gu = *(*int32)(unsafe.Add(a, uint32(aM)+44))
	*(*int32)(unsafe.Add(a, uint32(aM)+44)) = dE
	dF = gu - 1
	dG = 1
be:
	b6 = dG
	aN = dF
	b = b5
	G = dD
	n = dC
Y:
	if b6 == 0 {
		goto bf
	}
	if 3 < uint32(G) {
		w = aN
		T = b
		ae = G
		goto d
	}
	if uint32(S) <= uint32(b) {
		bg = aN
		bh = b
		bi = G
		goto A
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(G+be))) = uint8(dI)
	dJ = 1
	b7 = b + dJ
	b8 = dI | aN<<8
	b9 = G + dJ
	if b9 == 4 {
		goto bg
	}
	if uint32(S) <= uint32(b7) {
		goto bh
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b9+be))) = uint8(dK)
	dL = 2
	ca = b + dL
	cb = dK | b8<<8
	cc = G + dL
	if cc == 4 {
		goto bi
	}
	if uint32(S) <= uint32(ca) {
		goto bj
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cc+be))) = uint8(dM)
	dN = 3
	cd = b + dN
	ce = dM | cb<<8
	cf = G + dN
	if cf == 4 {
		goto bk
	}
	if uint32(cd) < uint32(S) {
		goto bl
	}
	bg = ce
	bh = cd
	bi = cf
A:
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(dO)+44)) = bg + 1
	*(*uint8)(unsafe.Add(a, uint32(dO)+36)) = uint8(bi)
	af = bh
	ag = n
m:
	if uint32(S) <= uint32(af) {
		goto B
	}
	if uint32(ag) < uint32(bf) {
		goto B
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gy {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ag
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(gt)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	cE = b3
	cF = R
	goto x
Z:
	bc = O + 1
	if uint32(N) <= uint32(bc) {
		ch = bb
		ci = bc
		goto K
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gp {
		s = bb
		J = bc
		Q = R
		goto a
	}
	ad = bb
	bd = bc
	goto L
M:
	eE = O
	cG = R
	eF = 1
	goto P
aA:
	dV = 1
	dW = O
	cj = R
	goto T
az:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dy == 0 {
		bb = 1
		goto Z
	}
	if dy != 255 {
		goto M
	}
	bb = 5
	goto Z
bc:
	dz = 1
	aL = bd + dz
	switch ad - 3 {
	case 0:
		goto aZ
	default:
		cg = ad + dz
		bj = aL
		goto aB
	case 4:
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dV = 0
	dW = aL
	cj = aL - gs
	goto T
bd:
	cE = b3
	cF = R
	goto x
X:
	dF = b4
	dG = 0
	goto be
aa:
	b6 = 0
	aN = w
	b = T
	G = ae
	n = dU
	goto Y
bf:
	if uint32(S) <= uint32(b) {
		af = b
		ag = n
		goto m
	}
	dH = 0
	if uint32(bf) <= uint32(n) {
		af = b
		ag = n
		goto m
	}
	b6 = 1
	aN = dH
	G = dH
	goto Y
d:
	if 1114111 < uint32(w) {
		goto ab
	}
	if w&2095104 == 55296 {
		goto ab
	}
	if uint32(w) <= 65535 {
		goto bm
	}
	gv = int32(uint32(w)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(gv)
	dR = w&1023 | -9216
	dS = n + 2
	if uint32(dS) < uint32(bf) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(dT)+116)) = uint16(dR)
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(dT)+65)) = uint8(gw)
	af = T
	ag = dS
	goto m
bl:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*uint8)(unsafe.Add(a, uint32(cf+be))) = uint8(dP)
	dQ = 4
	w = dP | ce<<8
	T = b + dQ
	ae = dQ
	goto d
bg:
	w = b8
	T = b7
	ae = 4
	goto d
bh:
	bg = b8
	bh = b7
	bi = b9
	goto A
bi:
	w = cb
	T = ca
	ae = 4
	goto d
bj:
	bg = cb
	bh = ca
	bi = cc
	goto A
bk:
	w = ce
	T = cd
	ae = 4
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(gx)+36)) = uint8(ae)
	af = T
	ag = n
	goto m
bm:
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(w)
	dU = n + 2
	goto aa
bn:
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(dR)
	dU = n + 4
	goto aa
bo:
	ck = 1
	goto U
a0:
	dX = 9
	if uint32(N) <= uint32(aO) {
		s = dX
		J = aO
		Q = cj
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if gz <= 0 {
		goto bo
	}
	s = dX
	J = aO
	Q = cj
	goto a
a1:
	dY = 0
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bk = aP + 37
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(aP)+36)))
	if d0 <= dY {
		goto ac
	}
	if uint32(bl) <= uint32(dZ) {
		goto ac
	}
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+36)) = uint8(d1)
	gB = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	*(*int32)(unsafe.Add(a, uint32(aP)+44)) = d1
	d2 = gB - 1
	d3 = 1
bp:
	cl = d3
	aQ = d2
	c = gA
	j = d0
	o = dZ
ad:
	if cl == 0 {
		goto bq
	}
	if 3 < uint32(j) {
		goto br
	}
	if uint32(ah) <= uint32(c) {
		bo = aQ
		bp = c
		bq = j
		goto C
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(j+bk))) = uint8(d5)
	d6 = 1
	cm = c + d6
	cn = int32(int64(d5<<(uint(j<<3)%32)) | int64(aQ))
	d7 = 4
	bm = j + d6
	if bm == d7 {
		goto bs
	}
	if uint32(ah) <= uint32(cm) {
		goto bt
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bm+bk))) = uint8(d8)
	d9 = 2
	co = c + d9
	cp = int32(int64(d8<<(uint(bm<<3)%32)) | int64(cn))
	ea = 4
	bn = j + d9
	if bn == ea {
		goto bu
	}
	if uint32(ah) <= uint32(co) {
		goto bv
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bn+bk))) = uint8(eb)
	cq = 3
	cr = c + cq
	cs = int32(int64(eb<<(uint(bn<<(uint(cq)%32))%32)) | int64(cp))
	ct = 4
	ai = j + cq
	if ai == ct {
		goto bw
	}
	if uint32(cr) < uint32(ah) {
		goto bx
	}
	bo = cs
	bp = cr
	bq = ai
C:
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(ec)+44)) = bo + 1
	*(*uint8)(unsafe.Add(a, uint32(ec)+36)) = uint8(bq)
	aj = bp
	ak = o
n:
	if uint32(ah) <= uint32(aj) {
		goto D
	}
	if uint32(ak) < uint32(bl) {
		goto D
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gF {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ak
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eD = gG
	goto bb
ac:
	d2 = dY
	d3 = 0
	goto bp
ae:
	cl = 0
	aQ = x
	c = U
	j = aS
	o = eh
	goto ad
bq:
	if uint32(ah) <= uint32(c) {
		aj = c
		ak = o
		goto n
	}
	d4 = 0
	if uint32(bl) <= uint32(o) {
		aj = c
		ak = o
		goto n
	}
	cl = 1
	aQ = d4
	j = d4
	goto ad
e:
	if 1114111 < uint32(x) {
		goto af
	}
	if x&2095104 == 55296 {
		goto af
	}
	if uint32(x) <= 65535 {
		goto by
	}
	gC = int32(uint32(x)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(gC)
	ee = x&1023 | -9216
	ef = o + 2
	if uint32(ef) < uint32(bl) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(eg)+116)) = uint16(ee)
	gD = 1
	*(*uint8)(unsafe.Add(a, uint32(eg)+65)) = uint8(gD)
	aj = U
	ak = ef
	goto n
br:
	aR = j
	x = aQ
	U = c
	aS = j
	goto e
bx:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	*(*uint8)(unsafe.Add(a, uint32(ai+bk))) = uint8(ed)
	aR = ct
	x = int32(int64(ed<<(uint(ai<<3)%32)) | int64(cs))
	U = c + 4
	aS = ai
	goto e
bs:
	aR = d7
	x = cn
	U = cm
	aS = j
	goto e
bt:
	bo = cn
	bp = cm
	bq = bm
	goto C
bu:
	aR = ea
	x = cp
	U = co
	aS = j
	goto e
bv:
	bo = cp
	bp = co
	bq = bn
	goto C
bw:
	aR = ct
	x = cs
	U = cr
	aS = ai
	goto e
af:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(gE)+36)) = uint8(aR)
	aj = U
	ak = o
	goto n
by:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(x)
	eh = o + 2
	goto ae
bz:
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(ee)
	eh = o + 4
	goto ae
V:
	el = cu
	em = 0
	goto a2
ag:
	cv = 0
	aU = z
	d = W
	k = aV
	p = eA
	y = eB
	am = eC
	goto W
a3:
	if uint32(al) <= uint32(d) {
		ao = d
		ap = p
		aW = y
		goto l
	}
	en = 0
	if uint32(bs) <= uint32(p) {
		ao = d
		ap = p
		aW = y
		goto l
	}
	cv = 1
	aU = en
	k = en
	goto W
f:
	if 1114111 < uint32(z) {
		goto ah
	}
	if z&2095104 == 55296 {
		goto ah
	}
	if uint32(z) <= 65535 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	gK = int32(uint32(z)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(gK)
	ex = z&1023 | -9216
	ey = p + 2
	if uint32(ey) < uint32(bs) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(ez)+116)) = uint16(ex)
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(ez)+65)) = uint8(gL)
	ao = W
	ap = ey
	aW = y + 4
	goto l
a4:
	V = k
	z = aU
	W = d
	aV = k
	goto f
ba:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	*(*uint8)(unsafe.Add(a, uint32(an+br))) = uint8(ew)
	V = cD
	z = int32(int64(ew<<(uint(an<<3)%32)) | int64(cC))
	W = d + 4
	aV = an
	goto f
a5:
	V = eq
	z = cx
	W = cw
	aV = k
	goto f
a6:
	bv = cx
	bw = cw
	bx = bt
	goto y
a7:
	V = et
	z = cz
	W = cy
	aV = k
	goto f
a8:
	bv = cz
	bw = cy
	bx = bu
	goto y
a9:
	V = cD
	z = cC
	W = cB
	aV = an
	goto f
ah:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(gM)+36)) = uint8(V)
	ao = W
	ap = p
	aW = y
	goto l
bA:
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(z)
	eA = p + 2
	eB = y + 4
	eC = V + am
	goto ag
bB:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	*(*uint16)(unsafe.Add(a, uint32(p)+2)) = uint16(ex)
	eA = p + 4
	eB = y + 8
	eC = V + am
	goto ag
aO:
	eG = 8
	if uint32(N) <= uint32(aX) {
		s = eG
		J = aX
		Q = cG
		goto a
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gQ {
		s = eG
		J = aX
		Q = cG
		goto a
	}
	cH = 1
	goto Q
aP:
	eH = 0
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	by = aY + 37
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(aY)+36)))
	if eJ <= eH {
		goto ai
	}
	if uint32(bz) <= uint32(eI) {
		goto ai
	}
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(aY)+36)) = uint8(eK)
	gS = *(*int32)(unsafe.Add(a, uint32(aY)+44))
	*(*int32)(unsafe.Add(a, uint32(aY)+44)) = eK
	eL = gS - 1
	eM = 1
bC:
	cI = eM
	aZ = eL
	e = gR
	H = eJ
	q = eI
aj:
	if cI == 0 {
		goto bD
	}
	if 3 < uint32(H) {
		A = aZ
		X = e
		ar = H
		goto g
	}
	if uint32(aq) <= uint32(e) {
		bA = aZ
		bB = e
		bC = H
		goto E
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(H+by))) = uint8(eO)
	eP = 1
	cJ = e + eP
	cK = eO | aZ<<8
	cL = H + eP
	if cL == 4 {
		goto bE
	}
	if uint32(aq) <= uint32(cJ) {
		goto bF
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	*(*uint8)(unsafe.Add(a, uint32(cL+by))) = uint8(eQ)
	eR = 2
	cM = e + eR
	cN = eQ | cK<<8
	cO = H + eR
	if cO == 4 {
		goto bG
	}
	if uint32(aq) <= uint32(cM) {
		goto bH
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	*(*uint8)(unsafe.Add(a, uint32(cO+by))) = uint8(eS)
	eT = 3
	cP = e + eT
	cQ = eS | cN<<8
	cR = H + eT
	if cR == 4 {
		goto bI
	}
	if uint32(cP) < uint32(aq) {
		goto bJ
	}
	bA = cQ
	bB = cP
	bC = cR
E:
	eU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(eU)+44)) = bA + 1
	*(*uint8)(unsafe.Add(a, uint32(eU)+36)) = uint8(bC)
	as = bB
	at = q
o:
	if uint32(aq) <= uint32(as) {
		goto F
	}
	if uint32(at) < uint32(bz) {
		goto F
	}
	gW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < gW {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = at
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fm = gX
	goto aY
ai:
	eL = eH
	eM = 0
	goto bC
ak:
	cI = 0
	aZ = A
	e = X
	H = ar
	q = e0
	goto aj
bD:
	if uint32(aq) <= uint32(e) {
		as = e
		at = q
		goto o
	}
	eN = 0
	if uint32(bz) <= uint32(q) {
		as = e
		at = q
		goto o
	}
	cI = 1
	aZ = eN
	H = eN
	goto aj
g:
	if 1114111 < uint32(A) {
		goto al
	}
	if A&2095104 == 55296 {
		goto al
	}
	if uint32(A) <= 65535 {
		goto bK
	}
	gT = int32(uint32(A)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(gT)
	eX = A&1023 | -9216
	eY = q + 2
	if uint32(eY) < uint32(bz) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(eZ)+116)) = uint16(eX)
	gU = 1
	*(*uint8)(unsafe.Add(a, uint32(eZ)+65)) = uint8(gU)
	as = X
	at = eY
	goto o
bJ:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	*(*uint8)(unsafe.Add(a, uint32(cR+by))) = uint8(eV)
	eW = 4
	A = eV | cQ<<8
	X = e + eW
	ar = eW
	goto g
bE:
	A = cK
	X = cJ
	ar = 4
	goto g
bF:
	bA = cK
	bB = cJ
	bC = cL
	goto E
bG:
	A = cN
	X = cM
	ar = 4
	goto g
bH:
	bA = cN
	bB = cM
	bC = cO
	goto E
bI:
	A = cQ
	X = cP
	ar = 4
	goto g
al:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(gV)+36)) = uint8(ar)
	as = X
	at = q
	goto o
bK:
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(A)
	e0 = q + 2
	goto ak
bL:
	*(*uint16)(unsafe.Add(a, uint32(q)+2)) = uint16(eX)
	e0 = q + 4
	goto ak
R:
	e4 = cS
	e5 = 0
	goto aQ
am:
	cT = 0
	a1 = C
	f = Y
	I = P
	r = fj
	B = fk
	av = fl
	goto S
aR:
	if uint32(au) <= uint32(f) {
		aw = f
		ax = r
		a2 = B
		goto k
	}
	e6 = 0
	if uint32(bE) <= uint32(r) {
		aw = f
		ax = r
		a2 = B
		goto k
	}
	cT = 1
	a1 = e6
	I = e6
	goto S
c:
	if 1114111 < uint32(C) {
		goto an
	}
	if C&2095104 == 55296 {
		goto an
	}
	if uint32(C) <= 65535 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	g1 = int32(uint32(C)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(g1)
	fg = C&1023 | -9216
	fh = r + 2
	if uint32(fh) < uint32(bE) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(fi)+116)) = uint16(fg)
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(fi)+65)) = uint8(g2)
	aw = Y
	ax = fh
	a2 = B + 4
	goto k
aX:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	*(*uint8)(unsafe.Add(a, uint32(c2+bD))) = uint8(fe)
	ff = 4
	C = fe | c1<<8
	Y = f + ff
	P = ff
	goto c
aS:
	C = cV
	Y = cU
	P = 4
	goto c
aT:
	bF = cV
	bG = cU
	bH = cW
	goto v
aU:
	C = cY
	Y = cX
	P = 4
	goto c
aV:
	bF = cY
	bG = cX
	bH = cZ
	goto v
aW:
	C = c1
	Y = c0
	P = 4
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(g3)+36)) = uint8(P)
	aw = Y
	ax = r
	a2 = B
	goto k
bM:
	*(*int32)(unsafe.Add(a, uint32(B))) = av
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(C)
	fj = r + 2
	fk = B + 4
	fl = P + av
	goto am
bN:
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = av
	*(*uint16)(unsafe.Add(a, uint32(r)+2)) = uint16(fg)
	fj = r + 4
	fk = B + 8
	fl = P + av
	goto am
aE:
	fJ = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bO = a5 + 37
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	he = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fL = int32(*(*int8)(unsafe.Add(a, uint32(a5)+36)))
	if fL <= fJ {
		goto ao
	}
	if uint32(bP) <= uint32(fK) {
		goto ao
	}
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(a5)+36)) = uint8(fM)
	hf = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	*(*int32)(unsafe.Add(a, uint32(a5)+44)) = fM
	fN = hf - 1
	fO = 1
bO:
	dd = fO
	a6 = fN
	h = he
	l = fL
	u = fK
ap:
	if dd == 0 {
		goto bP
	}
	if 3 < uint32(l) {
		goto bQ
	}
	if uint32(aC) <= uint32(h) {
		bS = a6
		bT = h
		bU = l
		goto G
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(l+bO))) = uint8(fQ)
	fR = 1
	de = h + fR
	df = int32(int64(fQ<<(uint(l<<3)%32)) | int64(a6))
	fS = 4
	bQ = l + fR
	if bQ == fS {
		goto bR
	}
	if uint32(aC) <= uint32(de) {
		goto bS
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	*(*uint8)(unsafe.Add(a, uint32(bQ+bO))) = uint8(fT)
	fU = 2
	dg = h + fU
	dh = int32(int64(fT<<(uint(bQ<<3)%32)) | int64(df))
	fV = 4
	bR = l + fU
	if bR == fV {
		goto bT
	}
	if uint32(aC) <= uint32(dg) {
		goto bU
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bR+bO))) = uint8(fW)
	di = 3
	dj = h + di
	dk = int32(int64(fW<<(uint(bR<<(uint(di)%32))%32)) | int64(dh))
	dl = 4
	aD = l + di
	if aD == dl {
		goto bV
	}
	if uint32(dj) < uint32(aC) {
		goto bW
	}
	bS = dk
	bT = dj
	bU = aD
G:
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(fX)+44)) = bS + 1
	*(*uint8)(unsafe.Add(a, uint32(fX)+36)) = uint8(bU)
	aE = bT
	aF = u
p:
	if uint32(aC) <= uint32(aE) {
		goto H
	}
	if uint32(aF) < uint32(bP) {
		goto H
	}
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(b1)+48)) = 9
	return
aD:
	fp = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bJ = a3 + 37
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fr = int32(*(*int8)(unsafe.Add(a, uint32(a3)+36)))
	if fr <= fp {
		goto aq
	}
	if uint32(bK) <= uint32(fq) {
		goto aq
	}
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(a3)+36)) = uint8(fs)
	g9 = *(*int32)(unsafe.Add(a, uint32(a3)+44))
	*(*int32)(unsafe.Add(a, uint32(a3)+44)) = fs
	ft = g9 - 1
	fu = 1
bX:
	c3 = fu
	a4 = ft
	g = g8
	K = fr
	t = fq
ar:
	if c3 == 0 {
		goto bY
	}
	if 3 < uint32(K) {
		D = a4
		Z = g
		az = K
		goto h
	}
	if uint32(ay) <= uint32(g) {
		bL = a4
		bM = g
		bN = K
		goto I
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(K+bJ))) = uint8(fw)
	fx = 1
	c4 = g + fx
	c5 = fw | a4<<8
	c6 = K + fx
	if c6 == 4 {
		goto bZ
	}
	if uint32(ay) <= uint32(c4) {
		goto b0
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c6+bJ))) = uint8(fy)
	fz = 2
	c7 = g + fz
	c8 = fy | c5<<8
	c9 = K + fz
	if c9 == 4 {
		goto b1
	}
	if uint32(ay) <= uint32(c7) {
		goto b2
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c9+bJ))) = uint8(fA)
	fB = 3
	da = g + fB
	db = fA | c8<<8
	dc = K + fB
	if dc == 4 {
		goto b3
	}
	if uint32(da) < uint32(ay) {
		goto b4
	}
	bL = db
	bM = da
	bN = dc
I:
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(fC)+44)) = bL + 1
	*(*uint8)(unsafe.Add(a, uint32(fC)+36)) = uint8(bN)
	aA = bM
	aB = t
q:
	if uint32(ay) <= uint32(aA) {
		goto J
	}
	if uint32(aB) < uint32(bK) {
		goto J
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < hd {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aB
	goto aN
aq:
	ft = fp
	fu = 0
	goto bX
as:
	c3 = 0
	a4 = D
	g = Z
	K = az
	t = fI
	goto ar
bY:
	if uint32(ay) <= uint32(g) {
		aA = g
		aB = t
		goto q
	}
	fv = 0
	if uint32(bK) <= uint32(t) {
		aA = g
		aB = t
		goto q
	}
	c3 = 1
	a4 = fv
	K = fv
	goto ar
h:
	if 1114111 < uint32(D) {
		goto at
	}
	if D&2095104 == 55296 {
		goto at
	}
	if uint32(D) <= 65535 {
		goto b5
	}
	ha = int32(uint32(D)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(ha)
	fF = D&1023 | -9216
	fG = t + 2
	if uint32(fG) < uint32(bK) {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(fH)+116)) = uint16(fF)
	hb = 1
	*(*uint8)(unsafe.Add(a, uint32(fH)+65)) = uint8(hb)
	aA = Z
	aB = fG
	goto q
b4:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	*(*uint8)(unsafe.Add(a, uint32(dc+bJ))) = uint8(fD)
	fE = 4
	D = fD | db<<8
	Z = g + fE
	az = fE
	goto h
bZ:
	D = c5
	Z = c4
	az = 4
	goto h
b0:
	bL = c5
	bM = c4
	bN = c6
	goto I
b1:
	D = c8
	Z = c7
	az = 4
	goto h
b2:
	bL = c8
	bM = c7
	bN = c9
	goto I
b3:
	D = db
	Z = da
	az = 4
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(hc)+36)) = uint8(az)
	aA = Z
	aB = t
	goto q
b5:
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(D)
	fI = t + 2
	goto as
b6:
	*(*uint16)(unsafe.Add(a, uint32(t)+2)) = uint16(fF)
	fI = t + 4
	goto as
ao:
	fN = fJ
	fO = 0
	goto bO
au:
	dd = 0
	a6 = E
	h = aa
	l = a8
	u = f2
	goto ap
bP:
	if uint32(aC) <= uint32(h) {
		aE = h
		aF = u
		goto p
	}
	fP = 0
	if uint32(bP) <= uint32(u) {
		aE = h
		aF = u
		goto p
	}
	dd = 1
	a6 = fP
	l = fP
	goto ap
i:
	if 1114111 < uint32(E) {
		goto av
	}
	if E&2095104 == 55296 {
		goto av
	}
	if uint32(E) <= 65535 {
		goto b7
	}
	hg = int32(uint32(E)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(hg)
	fZ = E&1023 | -9216
	f0 = u + 2
	if uint32(f0) < uint32(bP) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(f1)+116)) = uint16(fZ)
	hh = 1
	*(*uint8)(unsafe.Add(a, uint32(f1)+65)) = uint8(hh)
	aE = aa
	aF = f0
	goto p
bQ:
	a7 = l
	E = a6
	aa = h
	a8 = l
	goto i
bW:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	*(*uint8)(unsafe.Add(a, uint32(aD+bO))) = uint8(fY)
	a7 = dl
	E = int32(int64(fY<<(uint(aD<<3)%32)) | int64(dk))
	aa = h + 4
	a8 = aD
	goto i
bR:
	a7 = fS
	E = df
	aa = de
	a8 = l
	goto i
bS:
	bS = df
	bT = de
	bU = bQ
	goto G
bT:
	a7 = fV
	E = dh
	aa = dg
	a8 = l
	goto i
bU:
	bS = dh
	bT = dg
	bU = bR
	goto G
bV:
	a7 = dl
	E = dk
	aa = dj
	a8 = aD
	goto i
av:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(hi)+36)) = uint8(a7)
	aE = aa
	aF = u
	goto p
b7:
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(E)
	f2 = u + 2
	goto au
b8:
	*(*uint16)(unsafe.Add(a, uint32(u)+2)) = uint16(fZ)
	f2 = u + 4
	goto au
N:
	f7 = f3
	f8 = 0
	goto aF
aw:
	dn = 0
	ba = F
	i = ac
	L = aG
	v = gm
	goto O
aG:
	if uint32(ab) <= uint32(i) {
		aH = i
		aI = v
		goto j
	}
	f9 = 0
	if uint32(bW) <= uint32(v) {
		aH = i
		aI = v
		goto j
	}
	dn = 1
	ba = f9
	L = f9
	goto O
b:
	if 1114111 < uint32(F) {
		goto ax
	}
	if F&2095104 == 55296 {
		goto ax
	}
	if uint32(F) <= 65535 {
		goto b9
	}
	hl = int32(uint32(F)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(hl)
	gj = F&1023 | -9216
	gk = v + 2
	if uint32(gk) < uint32(bW) {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 15
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint16)(unsafe.Add(a, uint32(gl)+116)) = uint16(gj)
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(gl)+65)) = uint8(hm)
	aH = ac
	aI = gk
	goto j
aM:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	*(*uint8)(unsafe.Add(a, uint32(dw+bV))) = uint8(gh)
	gi = 4
	F = gh | dv<<8
	ac = i + gi
	aG = gi
	goto b
aH:
	F = dp
	ac = do
	aG = 4
	goto b
aI:
	bX = dp
	bY = do
	bZ = dq
	goto t
aJ:
	F = ds
	ac = dr
	aG = 4
	goto b
aK:
	bX = ds
	bY = dr
	bZ = dt
	goto t
aL:
	F = dv
	ac = du
	aG = 4
	goto b
ax:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(hn)+36)) = uint8(aG)
	aH = ac
	aI = v
	goto j
b9:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(F)
	gm = v + 2
	goto aw
ca:
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(gj)
	gm = v + 4
	goto aw
}
func Fn27417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, u, K, d, c, L, f, N, O, P int32
	var v, g, h, w, i, e, x, Q, y, z, j, A, B, C, D, k int32
	var R, S, T, U, l int32
	var E, F, G, H, V, n, I, J int64
	_ = S
	o = -1
	if uint32(l1-65) < 4294967232 {
		l = o
		goto b
	}
	if 64 < uint32(l5) {
		l = o
		goto b
	}
	p = m.G0
	b = (p - 512) & -64
	m.G0 = b
	if base.B2i32(l2 == 0)&base.B2i32(l3 != 0) != 0 {
		goto a
	}
	if l0 == 0 {
		goto a
	}
	if uint32((l1-65)&255) <= 191 {
		goto a
	}
	if l5 != 0 {
		goto d
	}
	q = 1
e:
	if q == 0 {
		goto a
	}
	if 65 <= uint32(l5) {
		goto a
	}
	if l5 != 0 {
		goto f
	}
	base.MemoryFill(m, b - -64, int32(0), int32(293))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l1) ^ 7640891576939301128
	g = 0
g:
	if l3 != 0 {
		goto h
	}
i:
	S = Fn27416(m, b, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	m.G0 = p
	l = 0
b:
	return l
a:
	Fn27549(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = l4
	goto e
f:
	if l4 == 0 {
		goto a
	}
	base.MemoryFill(m, b - -64, int32(0), int32(293))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(l5)<<8 ^ 7640891576939301128
	r = 128
	s = r - l5
	if s != 0 {
		goto j
	}
k:
	if l5 != 0 {
		goto l
	}
m:
	t = b + 384
	u = 128
	base.MemoryCopy(m, b+96, t, u)
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = u
	K = m.G0
	d = K - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	c = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(L+c))) = uint8(f)
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(N+c+1))) = uint8(f)
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(O+c+2))) = uint8(f)
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(P+c+3))) = uint8(f)
	v = c + 4
	if 128 != v {
		c = v
		goto n
	}
	g = r
	goto g
j:
	base.MemoryFill(m, b+384+l5, int32(0), s)
	goto k
l:
	base.MemoryCopy(m, b+384, l4, l5)
	goto m
h:
	h = b + 96
	w = 256 - g
	E = base.I64_extend_i32_u(w)
	if uint64(E) < uint64(l3) {
		goto o
	}
	C = l2
	J = l3
	D = g
p:
	k = base.I32_wrap_i64(J)
	if k != 0 {
		goto q
	}
r:
	R = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = R + k
	goto i
o:
	i = l2
	F = l3
	e = w
	x = g
	G = E
s:
	if e != 0 {
		goto t
	}
u:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+352))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = Q + e
	H = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H + 128
	V = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(H)))
	Fn27415(m, b, h)
	a = m.M
	y = 128
	base.MemoryCopy(m, h, b+224, y)
	z = *(*int32)(unsafe.Add(a, uint32(b)+352))
	j = z - y
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = j
	A = i + e
	B = 384 - z
	n = F - G
	I = base.I64_extend_i32_u(B)
	if uint64(I) < uint64(n) {
		i = A
		F = n
		e = B
		x = j
		G = I
		goto s
	}
	C = A
	J = n
	D = j
	goto p
t:
	base.MemoryCopy(m, h+x, i, e)
	goto u
q:
	base.MemoryCopy(m, h+D, C, k)
	goto r
c:
	return 0
}
func Fn27544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	i := m.M
	var a, B, t, C, f, D, E, F, u, aj, G, v, H, w, g, b int32
	var j, I, o, J, K, ak, p, L, al, N, O, P, x, am, Q, y int32
	var R, z, h, c, k, S, q, T, U, V, an, r, W, X, A, Y int32
	var Z, aa, ab, d, l, ac, s, ad, ae, ao, e, af, n, ag, ah, ai int32
	a = 0
	if l4&-7 != 1 {
		goto b
	}
	if 3221225469 <= uint32(l3) {
		goto b
	}
	B = base.I32_div_u_s(l3, int32(3))
	t = B << 2
	C = B*-3 + l3
	if C == 0 {
		f = t
		goto c
	}
	if l4&2 == 0 {
		goto e
	}
	f = int32(uint32(C)>>1) + t + 2
c:
	if uint32(l1) <= uint32(f) {
		goto b
	}
	if 4 <= uint32(l4) {
		goto f
	}
	if l3 == 0 {
		goto g
	}
	N = 0
	O = a
	P = a
	x = a
h:
	am = int32(*(*uint8)(unsafe.Add(i, uint32(l2+x))))
	Q = 8
	y = am | P<<(uint(Q)%32)
	R = N | Q
	z = O
i:
	h = R - 6
	c = int32(uint32(y)>>(uint(h)%32)) & 63
	k = 8
	S = int32(uint32(c+65510) >> (uint(k) % 32))
	q = -1
	T = int32(uint32(c+65484) >> (uint(k) % 32))
	U = 16321
	V = 1
	an = (c+71)&(S^q)&T | S&(c+65) | int32(uint32(c+U^q)>>(uint(k)%32))&47 | (c+252)&int32(uint32(c+65474)>>(uint(k)%32))&(T^q) | int32(uint32(c^U+V^q)>>(uint(k)%32))&43
	*(*uint8)(unsafe.Add(i, uint32(l0+z))) = uint8(an)
	r = z + V
	if 5 < uint32(h) {
		R = h
		z = r
		goto i
	}
	W = x + 1
	if W != l3 {
		N = h
		O = r
		P = y
		x = W
		goto h
	}
	if h == 0 {
		e = r
		goto a
	}
	X = h
	A = r
	Y = y
	Z = 47
	aa = 16321
	ab = 43
j:
	d = Y << (uint(6-X) % 32) & 63
	l = 8
	ac = int32(uint32(d+65510) >> (uint(l) % 32))
	s = -1
	ad = int32(uint32(d+65484) >> (uint(l) % 32))
	ae = 1
	ao = (d+71)&(ac^s)&ad | ac&(d+65) | Z&int32(uint32(d+aa^s)>>(uint(l)%32)) | (d+252)&int32(uint32(d+65474)>>(uint(l)%32))&(ad^s) | ab&int32(uint32(d^16321+ae^s)>>(uint(l)%32))
	*(*uint8)(unsafe.Add(i, uint32(l0+A))) = uint8(ao)
	e = A + ae
a:
	if uint32(f) <= uint32(e) {
		goto k
	}
	af = f - e
	if af == 0 {
		n = f
		goto d
	}
	base.MemoryFill(m, l0+e, int32(61), af)
	n = f
d:
	ag = n + 1
	if uint32(ag) < uint32(l1) {
		goto l
	}
	ah = ag
m:
	ai = ah - n
	if ai != 0 {
		goto n
	}
o:
	return l0
b:
	Fn27549(m)
	i = m.M
	al = m.ExcPending
	if al != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = t + 4
	goto c
q:
	D = 0
	E = a
	F = a
	u = a
r:
	aj = int32(*(*uint8)(unsafe.Add(i, uint32(l2+u))))
	G = 8
	v = aj | F<<(uint(G)%32)
	H = D | G
	w = E
s:
	g = H - 6
	b = int32(uint32(v)>>(uint(g)%32)) & 63
	j = 8
	I = int32(uint32(b+65510) >> (uint(j) % 32))
	o = -1
	J = int32(uint32(b+65484) >> (uint(j) % 32))
	K = 1
	ak = (b+71)&(I^o)&J | I&(b+65) | int32(uint32(b+32705^o)>>(uint(j)%32))&95 | (b+252)&int32(uint32(b+65474)>>(uint(j)%32))&(J^o) | int32(uint32(b^16321+K^o)>>(uint(j)%32))&45
	*(*uint8)(unsafe.Add(i, uint32(l0+w))) = uint8(ak)
	p = w + K
	if 5 < uint32(g) {
		H = g
		w = p
		goto s
	}
	L = u + 1
	if L != l3 {
		D = g
		E = p
		F = v
		u = L
		goto r
	}
	if g == 0 {
		e = p
		goto a
	}
	X = g
	A = p
	Y = v
	Z = 95
	aa = 32705
	ab = 45
	goto j
f:
	if l3 != 0 {
		goto q
	}
	e = a
	goto a
g:
	e = a
	goto a
p:
	return 0
k:
	n = e
	goto d
l:
	ah = l1
	goto m
n:
	base.MemoryFill(m, l0+n, int32(0), ai)
	goto o
}
func Fn27799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bV, r, ay, az, bW, aA, aB, b, aC, L, w, bX, aD, aE, aF, N int32
	var bY, O, bZ, c, d, b0, aG, aH, aI, P, aJ, aK, aL, Q, aM, R int32
	var aN, S, aO, aP, h, l, x, aQ, aR, aS, T, aT, aU, U, y, aV int32
	var V, z, A, W, aW, aX, aY, aZ, b1, g, b2, a0, a1, a2, X, a3 int32
	var a4, a5, Y, a6, Z, a7, aa, a8, a9, i, n, B, ba, bb, bc, ab int32
	var bd, be, ac, C, bf, ad, D, E, ae, bg, bh, bi, bj, af, bk, o int32
	var b3, bl, b4, s, ag, t, bm, F, j, bn, ah, ai, aj, bo, bp, bq int32
	var ak, br, al, G, b5, bs, bt, b6, bu, bv, b7, u, p, bw, bx, am int32
	var by, bz, an, b8, bA, b9, ao, ca, cb, ap, cc, e, f, cd, bB, bC int32
	var bD, aq, bE, bF, bG, ar, bH, as, bI, at, bJ, bK, k, q, H, bL int32
	var bM, bN, au, bO, bP, av, I, bQ, aw, J, K, ax, bR, bS, bT, bU int32
	var v int32
	bV = m.G0
	r = bV - 16
	m.G0 = r
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch ay - 46 {
	case 0:
		goto q
	case 1:
		af = l0
		goto h
	default:
	}
	if ay != 0 {
		b = l0
		goto j
	}
k:
	aB = *(*int32)(unsafe.Add(a, _consts[123]))
	if aB != 0 {
		af = aB
		goto h
	}
r:
	*(*int32)(unsafe.Add(a, _consts[11])) = 48
	v = -1
d:
	m.G0 = r + 16
	return v
s:
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b9 = Fn28022(m, bA)
	a = m.M
	ao = b9 + 1
	if uint32(ao) <= uint32(b8) {
		goto t
	}
	if l4 == 0 {
		goto u
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = Fn28047(m, cb, ao)
	a = m.M
	if ap == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ao
	*(*int32)(unsafe.Add(a, uint32(l2))) = ap
	cc = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = cc
	f = ap
w:
	if (e^f)&3 != 0 {
		goto x
	}
	if e&3 == 0 {
		k = e
		q = f
		goto e
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bB)
	if bB == 0 {
		goto a
	}
	bC = 1
	bD = f + bC
	aq = e + bC
	if aq&3 == 0 {
		goto y
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	*(*uint8)(unsafe.Add(a, uint32(bD))) = uint8(bE)
	if bE == 0 {
		goto a
	}
	bF = 2
	bG = f + bF
	ar = e + bF
	if ar&3 == 0 {
		goto z
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(bH)
	if bH == 0 {
		goto a
	}
	as = 3
	bI = f + as
	at = e + as
	if at&as == 0 {
		goto A
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	*(*uint8)(unsafe.Add(a, uint32(bI))) = uint8(bJ)
	if bJ == 0 {
		goto a
	}
	bK = 4
	k = e + bK
	q = f + bK
e:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	bL = -2139062144
	if (16843008-H|H)&bL != bL {
		aw = k
		J = H
		K = q
		goto l
	}
	bM = k
	bN = H
	au = q
B:
	*(*int32)(unsafe.Add(a, uint32(au))) = bN
	bO = 4
	bP = au + bO
	av = bM + bO
	I = *(*int32)(unsafe.Add(a, uint32(av)))
	bQ = -2139062144
	if (16843008-I|I)&bQ == bQ {
		bM = av
		bN = I
		au = bP
		goto B
	}
	aw = av
	J = I
	K = bP
l:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(J)
	if J&255 == 0 {
		goto a
	}
	ax = aw + 1
	bR = K
C:
	bS = 1
	bT = bR + bS
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	*(*uint8)(unsafe.Add(a, uint32(bT))) = uint8(bU)
	if bU != 0 {
		ax = ax + bS
		bR = bT
		goto C
	}
a:
	v = an
	goto d
h:
	Fn27817(m)
	a = m.M
	bk = af - 1
D:
	o = bk + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if b3 == 47 {
		bk = o
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, _consts[124]))
	if bl != 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[11])) = 44
	an = -1
G:
	if an != -1 {
		goto s
	}
	v = -1
	goto d
j:
	aC = *(*int32)(unsafe.Add(a, _consts[125]))
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	w = Fn28022(m, L)
	a = m.M
	bX = Fn28022(m, b)
	a = m.M
	aD = 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(w+L-aD))))
	aF = base.B2i32(aE != 47)
	N = w + bX + aF + aD
	bY = *(*int32)(unsafe.Add(a, _consts[126]))
	if uint32(bY) < uint32(N) {
		goto H
	}
	c = aC
	d = L
I:
	if (d^c)&3 != 0 {
		goto J
	}
	if d&3 == 0 {
		h = d
		l = c
		goto f
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aG)
	if aG == 0 {
		goto b
	}
	aH = 1
	aI = c + aH
	P = d + aH
	if P&3 == 0 {
		goto K
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	*(*uint8)(unsafe.Add(a, uint32(aI))) = uint8(aJ)
	if aJ == 0 {
		goto b
	}
	aK = 2
	aL = c + aK
	Q = d + aK
	if Q&3 == 0 {
		goto L
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(aM)
	if aM == 0 {
		goto b
	}
	R = 3
	aN = c + R
	S = d + R
	if S&R == 0 {
		goto M
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(aO)
	if aO == 0 {
		goto b
	}
	aP = 4
	h = d + aP
	l = c + aP
f:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = -2139062144
	if (16843008-x|x)&aQ != aQ {
		V = h
		z = x
		A = l
		goto m
	}
	aR = h
	aS = x
	T = l
N:
	*(*int32)(unsafe.Add(a, uint32(T))) = aS
	aT = 4
	aU = T + aT
	U = aR + aT
	y = *(*int32)(unsafe.Add(a, uint32(U)))
	aV = -2139062144
	if (16843008-y|y)&aV == aV {
		aR = U
		aS = y
		T = aU
		goto N
	}
	V = U
	z = y
	A = aU
m:
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(z)
	if z&255 == 0 {
		goto b
	}
	W = V + 1
	aW = A
O:
	aX = 1
	aY = aW + aX
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(aZ)
	if aZ != 0 {
		W = W + aX
		aW = aY
		goto O
	}
b:
	if aE != 47 {
		goto P
	}
Q:
	g = c + w + aF
	if (b^g)&3 != 0 {
		goto R
	}
	if b&3 == 0 {
		i = b
		n = g
		goto g
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(a0)
	if a0 == 0 {
		goto c
	}
	a1 = 1
	a2 = g + a1
	X = b + a1
	if X&3 == 0 {
		goto S
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(a3)
	if a3 == 0 {
		goto c
	}
	a4 = 2
	a5 = g + a4
	Y = b + a4
	if Y&3 == 0 {
		goto T
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*uint8)(unsafe.Add(a, uint32(a5))) = uint8(a6)
	if a6 == 0 {
		goto c
	}
	Z = 3
	a7 = g + Z
	aa = b + Z
	if aa&Z == 0 {
		goto U
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	*(*uint8)(unsafe.Add(a, uint32(a7))) = uint8(a8)
	if a8 == 0 {
		goto c
	}
	a9 = 4
	i = b + a9
	n = g + a9
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	ba = -2139062144
	if (16843008-B|B)&ba != ba {
		ad = i
		D = B
		E = n
		goto n
	}
	bb = i
	bc = B
	ab = n
V:
	*(*int32)(unsafe.Add(a, uint32(ab))) = bc
	bd = 4
	be = ab + bd
	ac = bb + bd
	C = *(*int32)(unsafe.Add(a, uint32(ac)))
	bf = -2139062144
	if (16843008-C|C)&bf == bf {
		bb = ac
		bc = C
		ab = be
		goto V
	}
	ad = ac
	D = C
	E = be
n:
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(D)
	if D&255 == 0 {
		goto c
	}
	ae = ad + 1
	bg = E
W:
	bh = 1
	bi = bg + bh
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(bj)
	if bj != 0 {
		ae = ae + bh
		bg = bi
		goto W
	}
c:
	af = c
	goto h
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if az == 0 {
		goto k
	}
	if az != 47 {
		goto X
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bW == 0 {
		goto k
	}
	aA = 2
Y:
	b = aA + l0
	goto j
X:
	aA = 0
	goto Y
H:
	O = Fn28047(m, aC, N)
	a = m.M
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[126])) = N
	*(*int32)(unsafe.Add(a, _consts[125])) = O
	bZ = *(*int32)(unsafe.Add(a, _consts[123]))
	c = O
	d = bZ
	goto I
J:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = d
	z = b0
	A = c
	goto m
K:
	h = P
	l = aI
	goto f
L:
	h = Q
	l = aL
	goto f
M:
	h = S
	l = aN
	goto f
P:
	b1 = 47
	*(*uint16)(unsafe.Add(a, uint32(c+w))) = uint16(b1)
	goto Q
R:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ad = b
	D = b2
	E = g
	goto n
S:
	i = X
	n = a2
	goto g
T:
	i = Y
	n = a5
	goto g
U:
	i = aa
	n = a7
	goto g
Z:
	bx = u + o - 1
aa:
	am = bx + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if by == 47 {
		bx = am
		goto aa
	}
	if by != 0 {
		goto ab
	}
	bz = 9226930
ac:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bz
	an = p
	goto G
E:
	b4 = *(*int32)(unsafe.Add(a, _consts[127]))
	s = 0
	ag = bl
	t = -1
ad:
	bm = b4 + ag<<3
	F = *(*int32)(unsafe.Add(a, uint32(bm-8)))
	j = Fn28022(m, F)
	a = m.M
	if base.B2i32(t != -1)&base.B2i32(uint32(j) <= uint32(s)) != 0 {
		u = s
		p = t
		goto i
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if base.B2i32(j == 0)&base.B2i32(bn != 47) != 0 {
		goto o
	}
	ah = 0
	if j == ah {
		al = ah
		goto p
	}
	ai = o
	aj = F
	bo = j
ae:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if bp == bq {
		goto af
	}
	al = bp - bq
p:
	if al != 0 {
		u = s
		p = t
		goto i
	}
	if j != 0 {
		goto ag
	}
	bu = bn
ah:
	bv = bu & 255
	if bv == 47 {
		goto o
	}
	if bv != 0 {
		u = s
		p = t
		goto i
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	b7 = *(*int32)(unsafe.Add(a, uint32(bm-4)))
	u = j
	p = b7
i:
	bw = ag - 1
	if bw != 0 {
		s = u
		ag = bw
		t = p
		goto ad
	}
	if p != -1 {
		goto Z
	}
	goto F
af:
	ak = 1
	br = bo - ak
	if br != 0 {
		ai = ai + ak
		aj = aj + ak
		bo = br
		goto ae
	}
	al = ah
	goto p
ag:
	G = j
ai:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(G+(F-1)))))
	if b5 != 47 {
		bt = G
		goto aj
	}
	bs = G - 1
	if bs != 0 {
		G = bs
		goto ai
	}
	bt = 0
aj:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(o+bt))))
	bu = b6
	goto ah
ab:
	bz = am
	goto ac
t:
	ca = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = bA
	f = ca
	goto w
u:
	*(*int32)(unsafe.Add(a, _consts[11])) = 68
	v = -1
	goto d
v:
	*(*int32)(unsafe.Add(a, _consts[11])) = 48
	v = -1
	goto d
x:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aw = e
	J = cd
	K = f
	goto l
y:
	k = aq
	q = bD
	goto e
z:
	k = ar
	q = bG
	goto e
A:
	k = at
	q = bI
	goto e
}
