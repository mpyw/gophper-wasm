//go:build !arm64 && !amd64

package p162

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p161"
	"math"
	"unsafe"
)

func Fn1092(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, i, p, N, O, P, j, q, c, r, s, d int32
	var e, t, u, k, Q, v, w, R, x, S, f, o, y, z, A, g int32
	var l, h, n, T, B, C, U, V, D, E, F, W, X, G, Y, H int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah int32
	I = m.G0
	b = I - 48
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	K = Fn9560(m, J, 8533136, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if p == 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(j)+40))
	if q != 0 {
		goto i
	}
	c = 9355702
j:
	r = 0
	if c == r {
		goto k
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s == 0 {
		goto l
	}
	d = c
	e = s
	t = r
m:
	u = d + 1
	if 0 <= base.I32_extend8_s(e) {
		f = u
		goto d
	}
	k = -1
	Q = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if -65 < Q {
		g = k
		goto c
	}
	v = d + 2
	w = 224
	if e&w != w {
		f = v
		goto d
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if -65 < R {
		g = k
		goto c
	}
	x = 240
	if e&x == x {
		goto n
	}
	f = d + 3
d:
	o = t + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		d = f
		e = y
		t = o
		goto m
	}
	z = 0
	if z < o {
		goto o
	}
	A = z
p:
	g = A
c:
	l = g
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if 0 <= h {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if n != 0 {
		goto q
	}
r:
	if n != 0 {
		goto s
	}
t:
	C = 9908232
u:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	Fn1201(m, 1, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
a:
	return
h:
	N = *(*int32)(unsafe.Add(a, uint32(i)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	Fn11869(m, 0, 9034556, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
i:
	c = q
	goto j
k:
	l = -1
	goto e
l:
	l = 0
	goto e
n:
	if e&248 != 240 {
		g = k
		goto c
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < S {
		g = k
		goto c
	}
	f = d + 4
	goto d
o:
	A = o
	goto p
f:
	if uint32(l) < uint32(h) {
		goto v
	}
	G = Fn12640(m, c, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	H = Fn12641(m, c, h, l-h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn12473(m, j, G)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12476(m, j, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn12476(m, j, H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[ae].(func(*base.Module, int32))(m, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[ag].(func(*base.Module, int32))(m, H)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n)+24)))
	if T == 2 {
		goto f
	}
	goto r
s:
	B = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if B != 0 {
		C = B
		goto u
	}
	goto t
v:
	D = *(*int32)(unsafe.Add(a, uint32(i-12)))
	if D != 0 {
		goto w
	}
g:
	F = 9908232
x:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	Fn1201(m, 1, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E != 0 {
		F = E
		goto x
	}
	goto g
	goto g
}
func Fn1133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, d, g, h, t, u, v, i, j, w, x, y int32
	var e, k, l, f, c, z, A, n, B, C, o, D, E, F, G int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	r = Fn9560(m, q, 8580241, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = d - 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if j == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if w != 2 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if x == 13 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(e) < 3 {
		goto c
	}
	if e < 3 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = k + e - 3
	f = k
f:
	c = Fn27941(m, f, 93, l+1-f)
	a = m.M
	if c == 0 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if z == 62 {
		goto g
	}
h:
	n = c + 1
	if uint32(n) <= uint32(l) {
		f = n
		goto f
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = Fn12436(m, i, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	Fn1506(m, o, l1, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 9034556, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
j:
	Fn1200(m, 5, 8653489, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	Fn1200(m, 9, 8504125, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if A == 93 {
		goto j
	}
	goto h
i:
	Fn1201(m, 11, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, U, c, g, V, W, X, Y, Z, x, aa, ab, ac, ad, ae, y int32
	var af, ag, ah, k, p, z, A, e, q, r, s, f, i, B, ai, C int32
	var D, l, t, E, F, G, j, u, H, I, aj, J, h, K, L, N int32
	var O, P, v, Q, w, n, R, d, S, ak, al, T, b int32
	o = 0
	U = m.G0
	c = U - 1072
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g&2048 == o {
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+304)))
	if V == 0 {
		goto d
	}
	if g&32|l2 == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1 + 304
	Y = Fn1745(m, l0, 8557197, c+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y == -1 {
		goto i
	}
	x = 1
j:
	b = x
a:
	m.G0 = c + 1072
	return b
d:
	if g&16777216 == 0 {
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+312)))
	if aa == 0 {
		goto e
	}
	if g&32|l2 == 0 {
		goto k
	}
	if l2 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 312
	ad = Fn1745(m, l0, 8580213, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad == -1 {
		goto n
	}
	y = 1
o:
	b = y
	goto a
f:
	b = 1
	goto a
g:
	W = Fn1748(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W == -1 {
		b = -1
		goto a
	}
	goto h
c:
	return 0
i:
	x = -1
	goto j
e:
	if g&16 == 0 {
		b = o
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+224)))
	if af == 0 {
		b = o
		goto a
	}
	if l2 == 0 {
		goto p
	}
q:
	k = l1 + 224
	p = c + 48
	z = 1024
	A = Fn27963(m, k, 8389083)
	a = m.M
	if A != 0 {
		goto r
	}
	v = p
	Q = z
	w = k
s:
	n = Fn27955(m, w)
	a = m.M
	if uint32(Q) <= uint32(n) {
		d = -1
		goto b
	}
	if n != 0 {
		goto t
	}
u:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(v+n))) = uint8(R)
	d = R
b:
	if d == -1 {
		goto v
	}
	S = p
w:
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	ak = Fn1745(m, l0, 8580213, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	if ak == -1 {
		goto x
	}
	T = 1
y:
	b = T
	goto a
k:
	b = 1
	goto a
l:
	ab = Fn1748(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	if ab == -1 {
		b = -1
		goto a
	}
	goto m
n:
	y = -1
	goto o
p:
	if g&32 == 0 {
		b = 1
		goto a
	}
	ag = Fn1748(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	if ag == -1 {
		b = -1
		goto a
	}
	goto q
r:
	e = -1
	q = p
	r = z
	s = k
	f = A
z:
	i = f - s
	if uint32(r) <= uint32(i) {
		d = e
		goto b
	}
	if i != 0 {
		goto A
	}
B:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if B == 0 {
		d = e
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	if ai != 63 {
		d = e
		goto b
	}
	C = r - i
	D = q + i
	l = 5
	t = f
C:
	E = l + f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if F == 0 {
		d = e
		goto b
	}
	if F != 58 {
		goto D
	}
	j = t
	u = 0
E:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	if H == 0 {
		d = e
		goto b
	}
	if H != 125 {
		goto F
	}
	if B != 120 {
		d = e
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = aj & 73
	if J != 0 {
		goto G
	}
	h = u
H:
	if uint32(C) <= uint32(h) {
		d = e
		goto b
	}
	if h != 0 {
		goto I
	}
J:
	L = C - h
	N = h + D
	O = j + 6
	P = Fn27963(m, O, 8389083)
	a = m.M
	if P != 0 {
		q = N
		r = L
		s = O
		f = P
		goto z
	}
	v = N
	Q = L
	w = j + 6
	goto s
A:
	base.MemoryCopy(m, q, s, i)
	goto B
D:
	G = 1
	l = l + G
	t = t + G
	goto C
F:
	I = 1
	j = j + I
	u = u + I
	goto E
G:
	h = l - 5
	goto H
I:
	if J != 0 {
		goto K
	}
	K = E
L:
	base.MemoryCopy(m, D, K, h)
	goto J
K:
	K = f + 4
	goto L
t:
	base.MemoryCopy(m, v, w, n)
	goto u
v:
	S = k
	goto w
x:
	T = -1
	goto y
}
func Fn1925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, q, A, g, B, e, b, C, D, h, E, r, F, k, l int32
	var s, t, u, i, v, j, w, G, n, H, I, J, K, L, o, x int32
	var N, O, P, Q, R, S, T, c, f, U, y, p, V int32
	z = m.G0
	d = z - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto g
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto h
	}
	n = b
i:
	if n == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, I+16, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
g:
	Fn9524(m, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
d:
	if q == 1 {
		goto k
	}
	o = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 4 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
m:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(T-8)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == -1 {
		goto n
	}
	if f < -1 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if U != 0 {
		goto o
	}
	if 255 < uint32(f) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	if y != -1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = f
	*(*int32)(unsafe.Add(a, uint32(c+f<<2)+uint32(_consts[4]))) = 127
c:
	p = c
f:
	V = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = V
	goto b
h:
	if b == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if h == b {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto r
	}
	u = h
s:
	i = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(i == b)
	if i == b {
		j = v
		goto e
	}
	if i != 0 {
		u = i
		goto s
	}
	j = v
e:
	w = j
t:
	if w != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	n = G
	goto i
r:
	r = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if r == 0 {
		goto u
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+288))
	k = F
	l = r - 1
v:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = base.B2i32(s == b)
	if s == b {
		j = t
		goto e
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto v
	}
	j = t
	goto e
u:
	w = 0
	goto t
j:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
k:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int32)(unsafe.Add(a, uint32(K-8)))
	p = L
	goto f
l:
	if x == 1 {
		goto w
	}
	P = Fn9548(m, o, d+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto m
	}
	Fn9525(m, 9, 2, 0, 1, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
w:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(N-8)))
	p = O
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = -1
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = f
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c+y<<2)+uint32(_consts[4]))) = 0
	goto q
}
func Fn1971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, s, t, G, g, H, d, b, I, J, h, K, u, L, k int32
	var l, v, w, x, i, y, j, z, N, n, O, P, Q, o, R, A int32
	var S, T, B, U, V, W, X, p, Y, C, D, e, f, q, Z, aa int32
	var r, E int32
	F = m.G0
	c = F - 16
	m.G0 = c
	s = 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t-s) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto i
	}
	n = b
j:
	if n != 0 {
		goto k
	}
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	Fn9524(m, 1, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
c:
	q = 0
	if f == q {
		r = q
		goto f
	}
	if 30 < uint32(e) {
		r = q
		goto f
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = aa
	r = 1
f:
	if r != 0 {
		goto l
	}
	E = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
g:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(Y-8)))
	if p != -1 {
		e = p
		f = C
		goto c
	}
	D = 3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	e = D
	f = C
	goto c
n:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = X
	goto g
k:
	V = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, V+16, 0, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
d:
	if t == 1 {
		goto o
	}
	o = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto p
	}
	S = Fn9548(m, o, c+12, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		goto n
	}
	B = 0
	Fn9525(m, 9, 2, B, B, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
i:
	if b == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if h == b {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto q
	}
	x = h
r:
	i = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(i == b)
	if i == b {
		j = y
		goto e
	}
	if i != 0 {
		x = i
		goto r
	}
	j = y
e:
	z = j
s:
	if z != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	n = N
	goto j
q:
	u = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if u == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+288))
	k = L
	l = u - 1
u:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = base.B2i32(v == b)
	if v == b {
		j = w
		goto e
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto u
	}
	j = w
	goto e
t:
	z = 0
	goto s
o:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-8)))
	e = 3
	f = Q
	goto c
p:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	p = A
	goto g
l:
	E = 3
	goto m
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, f, g, q, h, r, c, i, s, j, t, k, u, l, v, n int32
	var d, e int32
	var o, p float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < l4 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l5 < b {
		goto d
	}
	if l5 < c {
		goto e
	}
	if l4 <= c {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = l - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(l-v), base.F64_convert_i32_s(c-b)), base.F64_convert_i32_s(c-l4)))
f:
	d = l4
	e = n
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
a:
	return 1
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < l4 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = base.F64_div(base.F64_convert_i32_s(q-g), base.F64_convert_i32_s(f-b))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g - base.I32_trunc_sat_f64_s(base.F64_mul(o, base.F64_convert_i32_s(b-l4)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l4
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= l5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = l5
	e = r + base.I32_trunc_sat_f64_s(base.F64_mul(o, base.F64_convert_i32_s(l5-h)))
	goto b
g:
	return 0
d:
	if l5 < c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	p = base.F64_div(base.F64_convert_i32_s(s-i), base.F64_convert_i32_s(c-b))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + base.I32_trunc_sat_f64_s(base.F64_mul(p, base.F64_convert_i32_s(l5-b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l4 <= j {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = t - base.I32_trunc_sat_f64_s(base.F64_mul(p, base.F64_convert_i32_s(j-l4)))
	goto f
h:
	return 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l5
	e = k + base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_div(base.F64_convert_i32_s(k-u), base.F64_convert_i32_s(c-b)), base.F64_convert_i32_s(l5-c)))
	goto b
}
func Fn2313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, t, u, g, h, v, w, i, x, y, z, j int32
	var k, A, d, B, c, C, e, D, l, E, F, G, H, f, I, n int32
	var J, K, o int32
	_ = J
	p = m.G0
	b = p - 1056
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 1052
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 1044
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 1048
	s = Fn9560(m, q, 9287390, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	h = g - 12
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if i != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	if j != 0 {
		d = j
		goto c
	}
	k = Fn9266(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = k
	d = k
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+1044))
	c = Fn9264(m, B+16, 8990680, 8, 0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 1056
	return
a:
	return
d:
	Fn9532(m, 1, 8435162, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = Fn11503(m, i, 8435288, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
f:
	e = Fn9235(m, c, b+16, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < e {
		goto g
	}
	n = e
h:
	J = Fn9230(m, c, 3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n != 0 {
		goto i
	}
	o = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	goto b
g:
	l = e
k:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(g-16)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m.T0[G].(func(*base.Module, int32, int32, int32))(m, E, b+16, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = Fn9235(m, c, b+16, 1024)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < f {
		l = f
		goto k
	}
	n = f
	goto h
i:
	o = 2
	goto j
}
func Fn2410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, v, b, w, x, y, z, o, A, B, C, g, j, D, c, E int32
	var F, p, G, H, d, k, I, J, K, L, N, h, O, q, P, r int32
	var l, s, t, n, Q, R, S, e, f, T, u, U int32
	i = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	Fn2371(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if y == 8 {
		goto e
	}
	o = 0
f:
	A = Fn9561(m, x, o, 8719011, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	j = g - 16
	Fn2371(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if c == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = g - 12
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if I <= k {
		goto h
	}
	t = 0
i:
	n = t
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[13])) = Q
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < R {
		goto k
	}
	e = Fn27955(m, n)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	u = f + 16
	if e != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(U)
b:
	m.G0 = b + 32
	return
a:
	return
e:
	o = l0 + 16
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(g-12)))
	*(*int32)(unsafe.Add(a, _consts[13])) = E
	Fn2379(m, j, 8894106)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 0
	Fn11869(m, p, 8894106, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J != 23934216 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < K {
		l = k
		goto c
	}
	switch H {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	s = 0
q:
	t = s
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16
	n = 0
	goto j
c:
	s = l
	goto q
d:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if O == 0 {
		l = k
		goto c
	}
	q = Fn25517(m, h)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if P != 0 {
		goto r
	}
	r = 8454269
s:
	l = r
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = N + 88
	goto d
p:
	h = c + 20
	goto d
o:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if L == 0 {
		goto t
	}
	h = c + 20
	goto d
r:
	r = q
	goto s
k:
	Fn2379(m, j, 8809163)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	base.MemoryCopy(m, u, n, e)
	goto m
}
func Fn2462(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, D, f, E, k, g, l, n, o, F, p, q, b, h, r int32
	var s, t, u, G, v, w, d, e, H, I, J, K, L, i, N, O int32
	var P, Q, x, y, z, A, B, C, R int32
	_, _, _ = H, K, P
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(f) {
		goto g
	}
	k = 9163696
	if f == 0 {
		goto h
	}
	g = l0 + 48
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if l != 6 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		b = c
		goto c
	}
	q = p
j:
	b = q + 16
c:
	if f != 2 {
		d = k
		e = b
		goto b
	}
	h = l0 - -64
	r = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s != 6 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v == 0 {
		d = r
		e = b
		goto b
	}
	w = v
l:
	d = w + 16
	e = b
b:
	H = 25536368
	I = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(J)
	K = 25536364
	L = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	i = j - 56
	N = Fn2455(m, i, i, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, _consts[15])) = L
	*(*uint8)(unsafe.Add(a, _consts[14])) = uint8(I)
	return
a:
	return
e:
	Fn9525(m, C, B, 0, A, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
g:
	Fn9524(m, 0, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	z = 0
	A = c
	B = c
	C = 1
	goto e
f:
	z = x
	A = 5
	B = y
	C = 9
	goto e
h:
	d = k
	e = 9163696
	goto b
i:
	n = 1
	if l == n {
		b = c
		goto c
	}
	o = Fn9542(m, g, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o != 0 {
		q = o
		goto j
	}
	x = g
	y = n
	goto f
k:
	if s == 1 {
		d = r
		e = b
		goto b
	}
	t = 2
	u = Fn9542(m, h, t)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if u == 0 {
		x = h
		y = t
		goto f
	}
	w = u
	goto l
m:
	P = Fn2455(m, i, j-52, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var n, o, f, p, q, x, a, g, d, e, r, s, y, h, z, t int32
	var u, A, i, B, j, C, v, b, w, k, l int32
	n = 0
	o = l1
	f = n
	p = n
b:
	q = Fn26023(m, l0)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if q == -1 {
		goto d
	}
	a = f
	g = p
e:
	if q <= a {
		k = o
		l = g
		goto f
	}
	d = a + 1
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l2+a))))
	if uint32((e+11)&255) < 205 {
		b = d
		goto a
	}
	if l3 == d {
		b = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l2+d))))
	s = base.I32_extend8_s(r)
	if e&240 == 224 {
		goto g
	}
	if uint32(e) <= 223 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(r)>>4))+uint32(_consts[16]))))
	if int32(uint32(A)>>(uint(e&7)%32))&1 == 0 {
		b = d
		goto a
	}
	i = a + 2
	if i == l3 {
		b = l3
		goto a
	}
	B = int32(*(*int8)(unsafe.Add(c, uint32(l2+i))))
	if -65 < B {
		b = i
		goto a
	}
	j = a + 3
	if j == l3 {
		b = l3
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(c, uint32(l2+j))))
	if C < -64 {
		goto i
	}
	v = j
j:
	b = v
a:
	w = g + 1
	if b != a {
		a = b
		g = w
		goto e
	}
	k = 0
	l = w
f:
	if l <= k {
		o = k
		f = a
		p = l
		goto b
	}
d:
	return f
c:
	return 0
g:
	y = int32(*(*uint8)(unsafe.Add(c, uint32(e&15)+uint32(_consts[17]))))
	if int32(uint32(y)>>(uint(int32(uint32(s&224)>>5))%32))&1 == 0 {
		b = d
		goto a
	}
	h = a + 2
	if h == l3 {
		b = l3
		goto a
	}
	z = int32(*(*int8)(unsafe.Add(c, uint32(l2+h))))
	if z < -64 {
		goto k
	}
	t = h
l:
	b = t
	goto a
k:
	t = a + 3
	goto l
h:
	if s < -64 {
		goto m
	}
	u = d
n:
	b = u
	goto a
m:
	u = a + 2
	goto n
i:
	v = a + 4
	goto j
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, n, b, o, p, q, r, s, e, t, c, u, f, v, w, x int32
	var y, z, g, A, h, B, C, i, D, E, F, G, H, j, k, I int32
	var J, l int32
	_, _ = r, B
	d = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	Fn2371(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 2 <= uint32(l2) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[18]))
	r = Fn9569(m, l3, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn2371(m, e-16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = e - 12
	Fn2363(m, b+92, b+88, l0, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < f {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	y = Fn25317(m, w, x, l2, 0, -1, b+16, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < h {
		goto g
	}
	Fn2764(m, l3, y, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k <= j {
		l = j
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = k
	Fn2372(m, 0, 8924875)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn11796(m, l3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
i:
	l = -1
h:
	m.G0 = b + 96
	return l
a:
	return 0
c:
	Fn9533(m, 2, 9105540, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, _consts[13])) = f
	Fn2372(m, 0, 8926660)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	Fn9438(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	B = Fn11843(m, b+12, 0, 9281025, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto j
	}
	Fn2372(m, 0, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	Fn2372(m, 0, 8584884)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, q, r, K, d, s, L, N, e, t, f, O, g, P, Q int32
	var u, R, v, h, w, S, x, y, T, z, A, i, j, U, c, k int32
	var B, l, n, V, o, C, D, W, X, E, Y, F, p, G, H, I int32
	var Z int32
	_, _ = P, W
	J = Fn27955(m, l2)
	a = m.M
	b = Fn11250(m, l1, l2, J)
	a = m.M
	if b == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 10 {
		goto d
	}
	d = b
	s = q
e:
	if s&255 != 6 {
		goto f
	}
	L = Fn27948(m, l2, 8846710)
	a = m.M
	if L == 0 {
		goto a
	}
	N = Fn27948(m, l2, 8918268)
	a = m.M
	if N == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = t + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(O) {
		v = e
		h = f
		w = t
		goto h
	}
	g = f
i:
	P = Fn11736(m, l0, g, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = u
	h = g
	w = R
h:
	S = 95
	*(*uint8)(unsafe.Add(a, uint32(v+w)+16)) = uint8(S)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c = T
	k = h
	B = x
	l = y + 16
j:
	n = c + k
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(n) < uint32(V) {
		F = n
		p = c
		G = k
		H = B
		I = l
		goto k
	}
	o = n
	C = c
	D = l
l:
	W = Fn11736(m, l0, o, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = o
	p = C
	G = Y
	H = E
	I = D
k:
	if p != 0 {
		goto m
	}
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = F
	return 0
c:
	return 1
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	d = r + 8
	s = K
	goto e
f:
	return -1
a:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z + 16
	i = *(*int32)(unsafe.Add(a, uint32(z)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c = i
	k = U
	B = j
	l = A
	goto j
g:
	g = 1
	goto i
b:
	return 0
o:
	o = i
	C = i
	D = A
	goto l
m:
	base.MemoryCopy(m, G+H+16, I, p)
	goto n
}
func Fn3469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, d, v, w, x, Q, R, b, S, T, U, y, l, z, n, V int32
	var o, p, h, W, X, A, B, i, C, D, E, q, r, F, s, Y int32
	var t, u, j, Z, aa, G, H, k, I, J, K, f, ab, ac, ad, L int32
	var ae, af, ag, ah, ai, N, O, aj, ak, al, e, c, am, an, ao, g int32
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1 != 0 {
		b = l1
		goto d
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == v {
		b = v
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+x<<2-4)))
	b = R
d:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if S != 1 {
		e = b
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != 2 {
		c = b
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = U - 178
	if 11 < uint32(y) {
		c = b
		goto b
	}
	if int32(1)<<(uint(y)%32)&2371 == 0 {
		c = b
		goto b
	}
	l = d + 12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if n != 0 {
		goto h
	}
i:
	i = 0
	if l == i {
		q = i
		goto j
	}
	C = i
	D = i
k:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	E = D
l:
	q = E
j:
	r = d + 8
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if s != 0 {
		goto m
	}
n:
	k = 0
	if r == k {
		f = k
		goto o
	}
	I = k
	J = k
p:
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	K = J
q:
	f = K
o:
	if q != 0 {
		goto r
	}
	if f != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ae == 0 {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	e = ag
a:
	if e != 0 {
		c = e
		goto b
	}
	g = 0
c:
	m.G0 = d + 16
	return g
b:
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am != 181 {
		g = c
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an != 2 {
		g = c
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+92))
	g = ao
	goto c
h:
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	o = V + n<<2 - 4
	p = 1 - n
t:
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if W != 181 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X != 2 {
		goto f
	}
	if l == 0 {
		E = h
		goto l
	}
	C = 0 - p
	D = h
	goto k
f:
	A = 1
	B = p + A
	if B != A {
		o = o - 4
		p = B
		goto t
	}
	goto i
m:
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	t = Y + s<<2 - 4
	u = 1 - s
u:
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if Z != 178 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if aa != 2 {
		goto g
	}
	if r == 0 {
		K = j
		goto q
	}
	I = 0 - u
	J = j
	goto p
g:
	G = 1
	H = u + G
	if H != G {
		t = t - 4
		u = H
		goto u
	}
	goto n
e:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ah != 0 {
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = ai - 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(aj) <= uint32(N) {
		goto w
	}
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	al = *(*int32)(unsafe.Add(a, uint32(ak+N<<2)))
	e = al
	goto a
r:
	if f != 0 {
		goto x
	}
y:
	ad = *(*int32)(unsafe.Add(a, uint32(q)+92))
	g = ad
	goto c
x:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ab) <= uint32(ac) {
		goto e
	}
	goto y
s:
	e = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	e = f
	goto a
w:
	e = 0
	goto a
}
func Fn3613(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, v, b, w, i, x, f, y, z, j, k, A, g, l, B, n int32
	var C, D, d, E, c, F, G, H, o, h, I, J, K, L, p, N int32
	var q, O, r, s, t, u, P int32
	var Q int64
	e = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto d
	}
	f = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 6 {
		goto e
	}
	j = 1
	k = Fn9542(m, f, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		g = k
		goto c
	}
	r = 9
	s = f
	t = 4
	u = j
f:
	Fn9525(m, r, u, 0, t, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	i = 2
	Fn9524(m, i, i)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		r = 1
		s = e
		t = e
		u = e
		goto f
	}
a:
	return
c:
	l = l0 - -64
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = Fn11253(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 10 {
		goto g
	}
	c = l
h:
	Fn11797(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = c
i:
	h = Fn9495(m, g+16, B)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	Q = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	L = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	p = Fn3694(m, b+8, o, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = p
	if p != 0 {
		goto j
	}
	q = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	if h == 0 {
		goto b
	}
	Fn9438(m, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = z
	goto c
l:
	G = Fn9640(m, d, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	o = d + 8
	goto i
g:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E != 0 {
		goto l
	}
	c = d + 8
	goto h
j:
	q = 3
	goto k
}
func Fn3703(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, d, f, e, g, h, n, o, p, q, r, s, t, u, c int32
	var v, w, x, y, z, A, B, C, D, E, i, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, j, V, W, X, b, Y int32
	_ = W
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e & -65536
	g = e & 255
	if g == f {
		goto c
	}
	if 18433 <= uint32(e&65280) {
		goto f
	}
g:
	c = -1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>18)&63)+uint32(_consts[23]))))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, v, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		b = c
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&63)+uint32(_consts[23]))))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, A, B)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D < 0 {
		b = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 1 {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&63)+uint32(_consts[23]))))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = m.T0[i].(func(*base.Module, int32, int32) int32)(m, N, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P < 0 {
		b = c
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = m.T0[S].(func(*base.Module, int32, int32) int32)(m, 61, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T < 0 {
		b = c
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto i
	}
d:
	b = 0
b:
	Y = m.G0
	m.G0 = Y + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 13, n)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		b = h
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 10, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		b = h
		goto b
	}
	goto g
a:
	return 0
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = m.T0[i].(func(*base.Module, int32, int32) int32)(m, 61, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G < 0 {
		b = c
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = m.T0[J].(func(*base.Module, int32, int32) int32)(m, 61, I)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if 0 <= K {
		goto c
	}
	b = c
	goto b
i:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = m.T0[j].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var j, o, g, k, f, d, a, p, l, q, r, y, s, t, u, v int32
	var w, x, b, e, h, n, i int32
	_ = y
	j = *(*int32)(unsafe.Add(c, uint32(l0)))
	o = *(*int32)(unsafe.Add(c, uint32(l1)))
	g = j + o
	if o == 0 {
		goto b
	}
	if l3 == 0 {
		goto b
	}
	k = l2
	f = j
e:
	d = f + 1
	a = int32(*(*int8)(unsafe.Add(c, uint32(f))))
	p = a & 255
	if 0 <= a {
		goto f
	}
	if 12 <= uint32((a+95)&255) {
		goto g
	}
	if uint32(d) < uint32(g) {
		goto c
	}
	b = d
	e = -1
a:
	*(*int32)(unsafe.Add(c, uint32(k))) = e
	h = k + 4
	if uint32(g) <= uint32(b) {
		n = h
		i = b
		goto d
	}
	if uint32(h) < uint32(l2+l3<<2) {
		k = h
		f = b
		goto e
	}
	n = h
	i = b
d:
	*(*int32)(unsafe.Add(c, uint32(l0))) = i
	*(*int32)(unsafe.Add(c, uint32(l1))) = g - i
	return (n - l2) >> 2
b:
	n = l2
	i = j
	goto d
f:
	b = d
	e = p
	goto a
c:
	q = f + 2
	r = int32(*(*uint8)(unsafe.Add(c, uint32(f)+1)))
	if 93 < uint32((r+95)&255) {
		goto h
	}
	y = base.B2i32(uint32(a) < 4294967239)
	if uint32(a) < 4294967239 {
		goto i
	}
	s = 22314288
j:
	if uint32(a) < 4294967239 {
		goto k
	}
	t = 94
l:
	if uint32(a) < 4294967239 {
		goto m
	}
	u = -18706
n:
	if uint32(a) < 4294967239 {
		goto o
	}
	v = -322
p:
	w = int32(*(*uint16)(unsafe.Add(c, uint32(s+(t*p+u+r)<<1+v))))
	if w != 0 {
		goto q
	}
	x = -1
r:
	b = q
	e = x
	goto a
g:
	l = -1
	if a == -55 {
		b = d
		e = l
		goto a
	}
	if 77 < uint32((a+80)&255) {
		b = d
		e = l
		goto a
	}
	if uint32(g) <= uint32(d) {
		b = d
		e = l
		goto a
	}
	goto c
h:
	b = q
	e = -1
	goto a
i:
	s = 22287680
	goto j
k:
	t = 190
	goto l
m:
	u = -24510
	goto n
o:
	v = -130
	goto p
q:
	x = w
	goto r
}
func Fn3867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, u, v, w, x, y, z, n, N, O, A, B, o, p int32
	var q, C, r, f, b, s, P, g, h, D, E, F, G, H, I, t int32
	var Q, R, J, K, i, j, L, k, l int32
	c = l1 << 1
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d-e) < uint32(c) {
		goto d
	}
	o = d
	p = e
e:
	if l1 == 0 {
		k = o
		l = p
		goto a
	}
	q = l0
	C = l1
	r = o
	f = p
	b = c - 2
f:
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(s) <= 65535 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, s, 2896, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(g-h) {
		i = g
		j = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = g - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(b) < uint32(G) {
		goto h
	}
	H = b
i:
	I = H + F
	t = Fn9502(m, D, E, I, 17)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if t == 0 {
		k = g
		l = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	J = 16
	K = t + J
	i = K + I
	j = K + (h - R) - J
c:
	L = C - 1
	if L != 0 {
		q = q + 4
		C = L
		r = i
		f = j
		b = b - 2
		goto f
	}
	k = i
	l = j
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = d - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(c) < uint32(x) {
		goto j
	}
	y = c
k:
	z = y + w
	n = Fn9502(m, u, v, z, 17)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if n == 0 {
		k = d
		l = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	A = 16
	B = n + A
	o = B + z
	p = B + (e - O) - A
	goto e
j:
	y = x
	goto k
b:
	return
g:
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
	i = r
	j = f + 2
	goto c
h:
	H = G
	goto i
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, t, u, v, w, x, y, n, O, P, z, A, o, p int32
	var q, B, r, f, b, C, Q, g, h, D, E, F, G, H, I, s int32
	var R, S, J, K, i, j, L, N, k, l int32
	c = l1 << 2
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d-e) < uint32(c) {
		goto d
	}
	o = d
	p = e
e:
	if l1 == 0 {
		k = o
		l = p
		goto a
	}
	q = l0
	B = l1
	r = o
	f = p
	b = c - 4
f:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if C != -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, -1, 2901, l2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(g-h) {
		i = g
		j = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = 1
	F = g - D - 16
	G = int32(uint32(F) >> (uint(E) % 32))
	if uint32(b) < uint32(G) {
		goto h
	}
	H = b
i:
	I = H + F
	s = Fn9502(m, D, E, I, 17)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if s == 0 {
		k = g
		l = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = s
	J = 16
	K = s + J
	i = K + I
	j = K + (h - S) - J
c:
	L = 4
	N = B - 1
	if N != 0 {
		q = q + L
		B = N
		r = i
		f = j
		b = b - L
		goto f
	}
	k = i
	l = j
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	return
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	u = 1
	v = d - t - 16
	w = int32(uint32(v) >> (uint(u) % 32))
	if uint32(c) < uint32(w) {
		goto j
	}
	x = c
k:
	y = x + v
	n = Fn9502(m, t, u, y, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if n == 0 {
		k = d
		l = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = n
	z = 16
	A = n + z
	o = A + y
	p = A + (e - P) - z
	goto e
j:
	x = w
	goto k
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	i = r
	j = f + 4
	goto c
h:
	H = G
	goto i
}
func Fn3947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, f, g, t, u, v, w, x int32
	var y, z, A, i, B, C, D, j, E, F, k, G, d, e, H, l int32
	var I int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9561(m, n, h, 9067766, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(w) <= 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+856))
	F = *(*int32)(unsafe.Add(a, uint32(E)+112))
	k = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn27955(m, k)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
b:
	m.G0 = b - -64
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, k, d)
	goto i
}
func Fn3951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, l, n, o, g, p, q, h, r, i, s, t, e, f, u int32
	var v, w, x, y, z, A, d, B, C, j, D, k, E, F, G, H int32
	var I, J int32
	var K, L int64
	_ = I
	c = m.G0
	b = c + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9561(m, l, g, 8719011, c+-32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h < 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(x) <= 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+56))
	K = m.T0[F].(func(*base.Module, int32) int64)(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if uint64(K) <= uint64(base.I64_extend_i32_u(h)) {
		goto i
	}
	L = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	H = *(*int32)(unsafe.Add(a, uint32(d)+68))
	I = m.T0[H].(func(*base.Module, int32, int64) int32)(m, d, L)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if r == 8 {
		goto j
	}
	i = 2
k:
	Fn9533(m, i, 9211118, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
j:
	i = 1
	goto k
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 8914978, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
g:
	y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if C == 8 {
		goto l
	}
	k = 0
	Fn11869(m, k, 8853811, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	j = 0
	Fn11869(m, j, 8853871, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3955(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, f, g, t, u, v, w, x int32
	var y, z, A, i, B, C, D, j, E, F, k, G, d, e, H, l int32
	var I int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9561(m, n, h, 9067766, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(w) <= 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+856))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	k = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn27955(m, k)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
b:
	m.G0 = b - -64
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, k, d)
	goto i
}
func Fn4006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, h, q, r, s, f, g, t, u, v, w, x int32
	var y, z, A, i, B, C, D, j, E, F, k, G, d, e, H, l int32
	var I int32
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9561(m, n, h, 9067766, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(w) <= 1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	i = *(*int32)(unsafe.Add(a, uint32(A)))
	if i == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+856))
	F = *(*int32)(unsafe.Add(a, uint32(E)+76))
	k = m.T0[F].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = Fn27955(m, k)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	l = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(I)
b:
	m.G0 = b - -64
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11869(m, 0, 8914978, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, l, k, d)
	goto i
}
func Fn4049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, L, c, N, O, P, Q, l, s, R, S, d, f, n, t, u int32
	var v, w, g, e, T, x, U, o, p, y, z, A, h, B, i, C int32
	var V, j, q, W, X, Y, Z, aa, ab, ac, ad, ae, af, D, E, F int32
	var G, H, ag, I, J, ah, ai, aj, K, b, ak, k int32
	r = 0
	L = m.G0
	c = L - 48
	m.G0 = c
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	P = Fn9493(m, O+1, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if s != 0 {
		goto f
	}
g:
	k = 0
c:
	m.G0 = c + 48
	return k
b:
	return 0
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G == 10 {
		goto h
	}
	I = d
	J = G
i:
	switch J&255 - 2 {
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
	case 7:
		goto q
	case 8, 9, 13, 15:
		goto r
	case 10:
		goto s
	case 11:
		goto t
	case 12:
		goto u
	case 14:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	default:
		K = 8710061
	}
y:
	b = K
a:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	Fn9532(m, v, 8680382, c+32)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	k = -1
	goto c
f:
	R = *(*int32)(unsafe.Add(a, uint32(l)+8))
	S = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d = S
	f = r
	n = r
	t = s
z:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if u != 0 {
		goto A
	}
	D = f
	E = n
B:
	F = t - 1
	if F != 0 {
		d = d + (R<<1&8 ^ 24)
		f = D
		n = E
		t = F
		goto z
	}
	goto g
A:
	v = n + 1
	if u != 8 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	if g != e {
		goto C
	}
	j = w
D:
	q = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if q == 0 {
		goto E
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(Z) <= 1 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad+f<<2))) = af
	D = f + 1
	E = v
	goto B
C:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if T&1 != 0 {
		goto G
	}
	A = g
H:
	h = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = base.B2i32(h == e)
	if h == e {
		i = B
		goto d
	}
	if h != 0 {
		A = h
		goto H
	}
	i = B
d:
	C = i
I:
	if C == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	j = V
	goto D
G:
	x = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if x == 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+288))
	o = U
	p = x - 1
K:
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = base.B2i32(y == e)
	if y == e {
		i = z
		goto d
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto K
	}
	i = z
	goto d
J:
	C = 0
	goto I
E:
	W = *(*int32)(unsafe.Add(a, uint32(j)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	Fn11869(m, 0, 8914978, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	k = -1
	goto c
F:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ab
	Fn11869(m, 0, 8893983, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	k = -1
	goto c
w:
	K = 8704188
	goto y
k:
	b = 8779819
	goto a
j:
	b = 8799752
	goto a
r:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b = 8493834
	goto a
v:
	b = 8894789
	goto a
u:
	b = 8890053
	goto a
o:
	b = 8414624
	goto a
t:
	b = 8837936
	goto a
s:
	b = 8838188
	goto a
q:
	b = 8868385
	goto a
n:
	b = 8757634
	goto a
m:
	b = 8493975
	goto a
l:
	b = 8459706
	goto a
p:
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	b = aj + 16
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	I = H + 8
	J = ag
	goto i
}
func Fn4178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, u, i, b, v, e, j, k, g, f, w, x, l, n, o, h int32
	var c, y, p, d, q, z, A, B, C, D, r, E, s, F int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i&8 != 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	if uint32(b) <= uint32(v) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	if i&4 != 0 {
		goto f
	}
	n = b - e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
		goto a
	}
	if b != e {
		goto g
	}
	h = 0
h:
	c = h
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if y != 0 {
		goto j
	}
k:
	s = c + 24
	if uint32(s) < uint32(h+o*24) {
		c = s
		goto i
	}
a:
	F = m.G0
	m.G0 = F + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	goto a
f:
	j = b - e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		goto a
	}
	if b != e {
		goto l
	}
	g = 0
m:
	f = g
n:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if w != 0 {
		goto o
	}
p:
	l = f + 16
	if uint32(l) < uint32(g+k<<4) {
		f = l
		goto n
	}
	goto a
l:
	g = l3 + j
	goto m
o:
	m.T0[l4].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto p
	}
b:
	return
g:
	h = l3 + n
	goto h
j:
	p = c + 20
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d != 0 {
		goto q
	}
r:
	m.T0[l4].(func(*base.Module, int32, int32, int32, int32))(m, c, l1, l2, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto k
q:
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if uint32(d) < uint32(z) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if uint32(A) <= uint32(d) {
		goto c
	}
	B = Fn4176(m, d, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	r = B
s:
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	goto r
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+284))
	r = d - D
	goto s
}
func Fn4249(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, x, y, z, f, e, o, g, p, q, h, c, A, r, s int32
	var B, d, C, D, i, j, t, E, F, k, u, G, l, n, v, H int32
	var I int32
	w = m.G0
	b = w - 16
	m.G0 = b
	Fn4230(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn4206(m, l0, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = (y + 7) & -8
	e = *(*int32)(unsafe.Add(a, _consts[27]))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(f) <= uint32(o-g) {
		goto c
	}
	p = f + 16
	q = o - e
	if uint32(q) < uint32(p) {
		goto d
	}
	h = q
e:
	c = Fn9485(m, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[27])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + h
	r = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = r + f
	s = r
f:
	*(*int32)(unsafe.Add(a, _consts[28])) = s
	Fn11315(m, 25543944)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = Fn4221(m, l0, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11312(m, 25543944)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == i {
		k = i
		goto b
	}
	t = j + 16
	E = Fn27963(m, t, 8620502)
	a = m.M
	if E == 0 {
		k = i
		goto b
	}
	F = Fn27963(m, t, 9214126)
	a = m.M
	k = base.B2i32(F == 0)
b:
	*(*uint8)(unsafe.Add(a, uint32(d)+265)) = uint8(k)
	u = *(*int32)(unsafe.Add(a, uint32(d)+284))
	G = *(*int32)(unsafe.Add(a, uint32(d)+288))
	l = u + G
	n = *(*int32)(unsafe.Add(a, _consts[28]))
	if l != n {
		goto g
	}
h:
	Fn4174(m, d, 0)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 16
		return d
	}
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = g + f
	s = g
	goto f
d:
	h = p
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if uint32(l) < uint32(n) {
		goto i
	}
	v = 2
j:
	Fn4139(m, v, 9302020, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto h
i:
	v = 1
	goto j
}
func Fn4357(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, I, J, K, d, e, L, N, s, O, t, u, v, P, i int32
	var Q, b, R, S, T, w, U, x, V, W, X, y, Y, z, Z, j int32
	var aa, c, A, ab, ac, k, l, ad, B, n, C, f, g, ae, D, af int32
	var ag, E, o, F, p, h, ah, G, ai, q int32
	_ = ab
	r = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = Fn9493(m, H, 12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = I
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if K <= 0 {
		q = 1
		goto d
	}
	d = r
	e = r
i:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.T0[N].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	t = 0
	u = base.B2i32(s != t)
	if s == t {
		q = u
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+20)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(v)+21)))
	if P == i {
		goto a
	}
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = *(*int32)(unsafe.Add(a, uint32(Q+d)))
	if i == 2 {
		goto j
	}
	V = Fn11704(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(X+d))) = V
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y&64 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto a
	}
	if y&128 == 0 {
		goto e
	}
	Fn27978(m, b)
	a = m.M
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(aa+d)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto k
	}
	k = A
l:
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	B = *(*int32)(unsafe.Add(a, uint32(l+(ad|k)<<2)))
	if B == -1 {
		goto m
	}
	n = B + l
	C = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if C == c {
		p = n
		goto g
	}
	f = n
	g = C
n:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ae != k {
		goto c
	}
	if g == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D != af {
		goto c
	}
	ag = Fn27942(m, g+16, c+16, D)
	a = m.M
	if ag == 0 {
		p = f
		goto g
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if E == -1 {
		goto o
	}
	o = E + l
	F = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if F != c {
		f = o
		g = F
		goto n
	}
	p = o
g:
	h = p
h:
	if h == 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ah)+32)) = e
f:
	G = e + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if G < ai {
		d = d + 12
		e = G
		goto i
	}
	q = u
d:
	return q
b:
	return 0
e:
	Fn9438(m, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	goto a
j:
	R = Fn11703(m, b, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(T+d))) = R
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w&64 != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	if w&128 == 0 {
		goto e
	}
	Fn27978(m, b)
	a = m.M
	goto a
k:
	ab = Fn11765(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = ac
	goto l
m:
	h = 0
	goto h
o:
	h = 0
	goto h
}
func Fn4380(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, s, b, t, h, u, e, v, w, i, x, y, c, j, k, z int32
	var A, B, d, l, C, D, E, f, F, G, H, n, I, J, K, L int32
	var N, O, o, p, q, r, P int32
	g = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto f
	}
	i = 1
	x = Fn9548(m, e, b+12, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		o = e
		p = i
		q = 9
		goto c
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = c - 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		goto h
	}
	d = c - 88
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if C == 0 {
		goto i
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	f = c - 80
	F = int32(*(*uint16)(unsafe.Add(a, _consts[29])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 1 {
		goto j
	}
	n = 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(l)+24))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, d, H, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	L = Fn27948(m, f, 9209722)
	a = m.M
	if L != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
c:
	r = 0
	Fn9525(m, q, p, r, r, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	h = 2
	Fn9524(m, h, h)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		o = g
		p = g
		q = 1
		goto c
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 16
	Fn11869(m, 0, 8893807, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
i:
	Fn4326(m, k, d, 9204058, 8542290)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	n = l0 - -64
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn4327(m, N, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, E, d, F, e, o, i, b, f, G, p, H, j, k, q, r int32
	var s, g, t, h, u, I, l, v, w, J, K, x, y, L, N, O int32
	var z, A, P, Q, c, R, S, T, U, B, V, W, C, D, X int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(n) {
		goto f
	}
	if n == 0 {
		goto c
	}
	e = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 8 {
		goto g
	}
	x = o
h:
	if x&255 == 1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[31]))
	if y == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9525(m, 4, 1, N+16, 0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
f:
	Fn9524(m, 0, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
j:
	D = 0
	Fn11869(m, D, 8479551, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
d:
	R = Fn27097(m, c, 9155589)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn27076(m, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+256))
	B = U
l:
	if B == 0 {
		goto m
	}
	Fn27062(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+256))
	C = W
o:
	if C == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
c:
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	A = 0
	Fn8924(m, A, 8192, 8910371, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(z-16)))
	c = Q
	goto d
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, _consts[31]))
	if b == 0 {
		l = i
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == b {
		l = i
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G&1 != 0 {
		goto q
	}
	s = f
r:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == b)
	if g == b {
		h = t
		goto b
	}
	if g != 0 {
		s = g
		goto r
	}
	h = t
b:
	u = h
s:
	if u == 0 {
		goto t
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
e:
	v = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if v != 0 {
		c = v
		goto d
	}
	w = 0
	Fn11869(m, w, 8915501, w)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
t:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	x = K
	goto h
q:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = H
	k = p - 1
v:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto v
	}
	h = r
	goto b
u:
	u = 0
	goto s
i:
	Fn9525(m, 9, 1, 0, 19, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
k:
	B = 1
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
n:
	C = 1
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn4631(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, B, p, C, d, D, e, b, E, F, f, G, q, H, j int32
	var k, r, s, t, g, u, h, v, I, l, J, K, L, n, N, O int32
	var P, Q, w, R, S, i, x, T, o, y, U, z, V int32
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[31]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto g
	}
	l = b
h:
	if l == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, K+16, 0, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	p = 2
	Fn9524(m, p, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto b
	}
a:
	return
c:
	n = l0 - -64
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if N == 4 {
		goto j
	}
	P = Fn9548(m, n, c+12, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto e
	}
	w = 0
	Fn9525(m, 9, 2, w, w, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
g:
	if b == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if f == b {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G&1 != 0 {
		goto k
	}
	t = f
l:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto d
	}
	if g != 0 {
		t = g
		goto l
	}
	h = u
d:
	v = h
m:
	if v != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	l = I
	goto h
k:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = H
	k = q - 1
o:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto d
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto o
	}
	h = s
	goto d
n:
	v = 0
	goto m
i:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
e:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if i == 0 {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o&3 != 0 {
		goto q
	}
	y = o
r:
	if y == 0 {
		goto s
	}
	Fn9533(m, 2, 9036687, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	goto e
p:
	x = 0
	Fn11869(m, x, 8915501, x)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
q:
	y = 0
	goto r
s:
	if i != 0 {
		goto t
	}
	z = 1
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	goto b
t:
	U = *(*int32)(unsafe.Add(a, uint32(i)+604))
	*(*int32)(unsafe.Add(a, uint32(i)+604)) = o
	z = U
	goto u
}
func Fn4664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, r, D, d, E, e, b, F, i, f, G, s, H, j, k, t int32
	var u, v, g, w, h, x, I, l, c, y, J, K, n, L, N, O int32
	var o, P, Q, p, R, S, z, T, U, V, A, W, X, Y, B, Z int32
	var q int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != 1 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[31]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 8 {
		goto g
	}
	n = b
h:
	if n == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, N+16, 0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
f:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
j:
	o = 0
	if c == o {
		p = o
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if P == 1 {
		p = o
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+275)))
	p = Q
c:
	if p == 0 {
		goto k
	}
	U = Fn27126(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = U
d:
	switch q {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		l = i
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if f == b {
		l = i
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G&1 != 0 {
		goto n
	}
	v = f
o:
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(g == b)
	if g == b {
		h = w
		goto b
	}
	if g != 0 {
		v = g
		goto o
	}
	h = w
b:
	x = h
p:
	if x == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = I
e:
	c = *(*int32)(unsafe.Add(a, uint32(l-16)))
	if c != 0 {
		goto j
	}
	y = 0
	Fn11869(m, y, 8915501, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
q:
	K = *(*int32)(unsafe.Add(a, _consts[31]))
	n = K
	goto h
n:
	s = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if s == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = H
	k = s - 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = base.B2i32(t == b)
	if t == b {
		h = u
		goto b
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto s
	}
	h = u
	goto b
r:
	x = 0
	goto p
i:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
t:
	A = Fn27126(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn27124(m, c, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != -1 {
		q = A
		goto d
	}
	B = 0
	Fn8924(m, B, 8, 8853264, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = A
	goto d
k:
	R = Fn27124(m, c, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != -1 {
		goto t
	}
	z = 0
	Fn8924(m, z, 8, 8853183, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn4771(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, b, ak, al, am, G, an, ao, q, H, ap, I, aq, ar, J, c int32
	var K, as, at, r, s, au, L, t, N, g, h, av, O, aw, ax, P int32
	var u, Q, v, i, ay, az, j, w, R, aA, S, T, x, aB, aC, U int32
	var f, k, e, aD, V, aE, y, z, W, X, Y, l, Z, n, aa, aF int32
	var ab, d, ac, aG, aH, A, B, aI, ad, C, ae, o, p, aJ, af, aK int32
	var aL, ag, D, ah, E, F, ai int32
	_, _, _ = aq, as, aG
	aj = m.G0
	b = aj - 16
	m.G0 = b
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	al = Fn9560(m, ak, 9066092, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto f
	}
	if al == -1 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	q = G - ao
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H == 0 {
		goto l
	}
	J = H + 36
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == 0 {
		goto m
	}
	r = K
n:
	s = *(*int32)(unsafe.Add(a, uint32(J)+16))
	au = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(s+(au|r)<<2)))
	if L == -1 {
		goto o
	}
	t = L + s
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N == c {
		v = t
		goto g
	}
	g = t
	h = N
p:
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if av != r {
		goto c
	}
	if h == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if O != aw {
		goto c
	}
	ax = Fn27942(m, h+16, c+16, O)
	a = m.M
	if ax == 0 {
		v = g
		goto g
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if P == -1 {
		goto q
	}
	u = P + s
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q != c {
		g = u
		h = Q
		goto p
	}
	v = u
g:
	i = v
h:
	if i != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+32))
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	if k == e {
		goto i
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aD&1 != 0 {
		goto s
	}
	Y = k
t:
	l = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(l == e)
	if l == e {
		n = Z
		goto d
	}
	if l != 0 {
		Y = l
		goto t
	}
	n = Z
d:
	aa = n
u:
	if aa != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 16
	return
f:
	return
l:
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	I = 0
	aq = Fn10001(m, ap, I, 8490495, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto f
	}
	goto a
m:
	as = Fn11765(m, c)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = at
	goto n
o:
	i = 0
	goto h
q:
	i = 0
	goto h
r:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+106)))
	if az&4 != 0 {
		goto v
	}
	j = 3
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if R == 0 {
		f = j
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	S = base.B2i32(aA == 47)
	T = R - S
	if uint32(T) < 5 {
		f = j
		goto b
	}
	x = w + 16 + S
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x+4))))
	if aB^1634234414|(aC^114) != 0 {
		f = j
		goto b
	}
	if T != 5 {
		goto w
	}
x:
	f = 2
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
w:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x)+5)))
	if base.B2i32(U == 47)|base.B2i32(U == 92) == 0 {
		f = j
		goto b
	}
	goto x
i:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	ab = aF + 80
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == 0 {
		goto y
	}
	A = ac
z:
	B = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B+(aI|A)<<2)))
	if ad == -1 {
		goto A
	}
	C = ad + B
	ae = *(*int32)(unsafe.Add(a, uint32(C)+20))
	if ae == d {
		E = C
		goto j
	}
	o = C
	p = ae
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aJ != A {
		goto e
	}
	if p == 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if af != aK {
		goto e
	}
	aL = Fn27942(m, p+16, d+16, af)
	a = m.M
	if aL == 0 {
		E = o
		goto j
	}
e:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ag == -1 {
		goto C
	}
	D = ag + B
	ah = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if ah != d {
		o = D
		p = ah
		goto B
	}
	E = D
j:
	F = E
k:
	if F != 0 {
		goto D
	}
	ai = 2
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	goto a
s:
	V = *(*int32)(unsafe.Add(a, uint32(k)+272))
	if V == 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+288))
	y = aE
	z = V - 1
G:
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = base.B2i32(W == e)
	if W == e {
		n = X
		goto d
	}
	if z != 0 {
		y = y + 4
		z = z - 1
		goto G
	}
	n = X
	goto d
F:
	aa = 0
	goto u
y:
	aG = Fn11765(m, d)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = aH
	goto z
A:
	F = 0
	goto k
C:
	F = 0
	goto k
D:
	ai = 3
	goto E
}
func Fn5373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, x, b, y, g, z, d, A, B, h, i, C, j, e, D, E int32
	var k, l, F, n, G, H, o, p, I, J, K, L, q, N, O, P int32
	var Q, R, r, s, t, u, v, w, S, f int32
	c = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 3 {
		goto f
	}
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto g
	}
	h = 1
	i = Fn9542(m, d, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i == 0 {
		r = d
		s = h
		goto b
	}
	j = i
h:
	e = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 6 {
		goto i
	}
	k = 2
	l = Fn9542(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l == 0 {
		r = e
		s = k
		goto b
	}
	n = l
j:
	Fn5440(m, b+16, 3, 9101420, 5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn5481(m, b+16, j, l1, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	if l4 != 0 {
		goto k
	}
	p = o
l:
	Fn5481(m, b+16, n, l1, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn5478(m, b+16, l0+80, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l4 == 0 {
		goto c
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if K == L {
		goto c
	}
	q = 0
	Fn8924(m, q, 2, 9286647, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = -1
d:
	m.G0 = b + 32
	return f
e:
	Fn9525(m, w, v, 0, t, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = -1
	goto d
f:
	g = 3
	Fn9524(m, g, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		t = 0
		u = c
		v = c
		w = 1
		goto e
	}
a:
	return 0
b:
	t = 4
	u = r
	v = s
	w = 9
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	j = B
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E
	goto j
k:
	p = b + 14
	goto l
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l2))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l3))) = R
	f = o
	goto d
}
func Fn5469(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, f, d, g, h, i, j, k int32
	var l, n, o, p, q, r, s, t, u int64
	_ = j
	if l0 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < 3 {
		goto b
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+18))))
	if e^21061|(f^82) == 0 {
		goto d
	}
	if uint32(c) < 8 {
		goto e
	}
f:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if n == 6075436514988478286 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if o == 5572450614628142926 {
		goto a
	}
	if 11 <= uint32(c) {
		goto g
	}
	if uint32(c) < 9 {
		goto c
	}
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d = b + 24
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	if r^5789751461194715735|(s^69) == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t^6147222482778805570|(u^80) != 0 {
		goto c
	}
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, _consts[35]))
	j = Fn9980(m, i, b+16, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto i
	}
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = *(*int32)(unsafe.Add(a, uint32(b+19)))
	if g^1380405070|(h^1347768146) == 0 {
		goto a
	}
	goto b
e:
	if c != 7 {
		goto b
	}
	goto c
d:
	if uint32(c) < 8 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if l == 5211884406978007621 {
		goto f
	}
	goto a
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = *(*int64)(unsafe.Add(a, uint32(b+19)))
	if p^5499814677372686158|(q^4996252632684449615) != 0 {
		goto h
	}
	goto a
i:
	return
}
func Fn5511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, b, o, p, c, d, i, q, j, r, e, s, k, t, u, f int32
	var g, v, l, w, h int32
	n = m.G0
	b = n - 4112
	m.G0 = b
	o = Fn5444(m, l0, b+16, 4096, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if 0 <= o {
		goto d
	}
e:
	m.G0 = b + 4112
	return
a:
	return
d:
	if l1 == 45 {
		goto f
	}
	if l2 == 0 {
		h = 3
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn9485(m, f&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	l = g + 16
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(w)
	h = 262
c:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = h
	goto e
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if d != 0 {
		goto i
	}
j:
	if 0 < c {
		goto k
	}
l:
	Fn5469(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 2
	goto c
i:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	j = q - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto m
	}
	Fn9438(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto j
m:
	Fn27978(m, d)
	a = m.M
	goto b
k:
	e = Fn9485(m, c&2147483640+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if c != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = e
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(t)
	goto l
n:
	base.MemoryCopy(m, k, b+16, c)
	goto o
g:
	base.MemoryCopy(m, l, b+16, f)
	goto h
}
func Fn5533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, f, o, p, q, b, r, s, i, t, d, u, j, e, v int32
	var k, g, w, l, x, y, z, A, B, C, h int32
	var D int64
	_ = B
	n = m.G0
	c = n - 32
	m.G0 = c
	f = Fn5458(m, l2, c+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if f == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto e
	}
	l = 2
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
g:
	Fn9438(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if y == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	B = Fn11301(m, A, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	h = 0
c:
	m.G0 = c + 32
	return h
a:
	return 0
d:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if p == 0 {
		goto j
	}
	Fn9588(m, l3, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = -1
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	h = -1
	goto c
e:
	if l4 == -559038242 {
		goto k
	}
	e = Fn9485(m, b&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	if b == k {
		g = e
		goto b
	}
	base.MemoryCopy(m, e+16, f, b)
	g = e
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b+g)+16)) = uint8(w)
	l = 262
	goto f
k:
	r = Fn2930(m, c+16, f, b, 1, 512)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != -1 {
		goto g
	}
	i = 0
	Fn8924(m, i, 2, 8542427, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn9485(m, b&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	if b == j {
		g = d
		goto b
	}
	base.MemoryCopy(m, d+16, f, b)
	g = d
	goto b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	D = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	goto i
}
func Fn6005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, e, q, r, c, s, t, d, u, v int32
	var f, w, x, y, z, g, A, B, h, C, D, E, F, i, G int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9560(m, k, 8719175, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto c
	}
	o = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&64 != 0 {
		goto e
	}
	c = e
f:
	if c&32 != 0 {
		goto g
	}
	d = c
h:
	if d&512 != 0 {
		goto i
	}
	f = d
j:
	switch f&7 - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = z & 7168
	if g != 4096 {
		goto n
	}
	Fn9593(m, l1, 9229839, 12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h&16 != 0 {
		goto o
	}
	i = h
p:
	if i&65664 == 0 {
		goto c
	}
	Fn9593(m, l1, 8401870, 8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn9593(m, l1, 8493513, 8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = r
	goto f
g:
	Fn9593(m, l1, 8717623, 5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = t
	goto h
l:
	Fn9593(m, l1, 8905830, 9)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
m:
	Fn9593(m, l1, 8788201, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	Fn9593(m, l1, 8968932, 6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
i:
	Fn9593(m, l1, 8715318, 7)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = v
	goto j
n:
	if g != 2048 {
		goto d
	}
	Fn9593(m, l1, 9229852, 14)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
o:
	C = *(*int32)(unsafe.Add(a, _consts[36]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	Fn9591(m, l1, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = F
	goto p
}
func Fn6037(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, A, b, B, C, D, E, F, G, H, I, J, g, K, i int32
	var L, d, j, k, l, h, N, O, P, e, f, n, o, p, q, r int32
	var s, t, Q, u, v, w, x, y, R, S, T, U int32
	_ = H
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(A-32)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	D = *(*int32)(unsafe.Add(a, _consts[37]))
	E = Fn9560(m, C, 8701689, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == -1 {
		goto b
	}
	if B == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if J == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if i == 0 {
		goto e
	}
	h = i
f:
	N = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if N == 0 {
		goto g
	}
	e = h
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if b != e {
		goto i
	}
	p = f
	q = e
	r = n + 32
	s = o
j:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = p
	v = q
	w = t
	x = s
k:
	*(*int32)(unsafe.Add(a, _consts[37])) = u
	y = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9800(m, l1, y, R, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)+48))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = w
	*(*int32)(unsafe.Add(a, _consts[37])) = D
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = x
b:
	m.G0 = c + 16
	return
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, _consts[38]))
	H = Fn9980(m, G, 8587271, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = b + 144
	u = f
	v = e
	w = Q
	x = o
	goto k
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	K = *(*int32)(unsafe.Add(a, uint32(g)+32))
	p = g
	q = b
	r = g + 32
	s = K
	goto j
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+128))
	d = L
l:
	j = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if j != 0 {
		d = j
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if k != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	h = d
	goto f
m:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = l
	goto n
g:
	O = Fn11226(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
	goto h
}
func Fn6103(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, h, f, i, t, u, j, v, c, w, x, y, z int32
	var A, B, C, D, E, F, g, k, d, l, G, H, n, o, I, e int32
	var J, K, p int32
	_, _ = A, E
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if f == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, _consts[40]))
	E = Fn9569(m, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(g-8))) = 1
	*(*int32)(unsafe.Add(a, uint32(g-16))) = c
	*(*int32)(unsafe.Add(a, uint32(g-12))) = C
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = d
	l = 6
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = e
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if J&64 != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
	p = 262
i:
	*(*int32)(unsafe.Add(a, uint32(o)+56)) = p
a:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[39]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	Fn11869(m, j, 8491073, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	if t == u {
		goto a
	}
	goto k
e:
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = *(*int32)(unsafe.Add(a, uint32(h-12)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	A = Fn10001(m, z, 0, 8807244, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
f:
	n = l
	goto g
h:
	p = l
	goto i
}
func Fn6391(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, i, j, r, s, t, d, k, e, u, c, v, w, f, x int32
	var y, z, A, B, C, D, E, F, G, l, H, g, n, o, I, h int32
	var J, p int32
	var K int64
	_ = s
	q = m.G0
	b = q - 208
	m.G0 = b
	i = -1
	j = 0
d:
	if i != 1 {
		goto e
	}
	e = j
f:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if u == 1 {
		goto g
	}
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(w)
	f = 0
	x = Fn10029(m, f, 25549704, b+192, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto h
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+200)))
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
b:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(B)
i:
	*(*int32)(unsafe.Add(a, _consts[42])) = e
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(C)
	D = Fn6390(m, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11796(m, b+192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = D
j:
	m.G0 = b + 208
	return p
e:
	r = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if r != 1 {
		goto k
	}
	s = 25636280
	t = *(*int32)(unsafe.Add(a, _consts[42]))
	d = b + 16
	*(*int32)(unsafe.Add(a, _consts[42])) = d
	k = b + 12
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	e = t
	goto f
k:
	p = 0
	goto j
l:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	G = int32(m.ExcTag)
	K = int64(m.ExcVals[0])
	m.ExcPending = 0
	if G == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return 0
g:
	c = 0
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	Fn8924(m, c, 2, 8602861, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto i
h:
	Fn11796(m, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto b
m:
	l = int32(K)
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	n = b + 12
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if I == n {
		goto o
	}
	h = 0
p:
	if h == 0 {
		goto q
	}
	i = h
	j = e
	goto d
c:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	h = o
	goto p
q:
	Fn12098(m, g, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, d, x, h, y, z, A int32
	var c, B, C, j, f, k, D, g, e, E, i, F, G, H, l, I int32
	var J, n int32
	var K, L, N, O, P int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	q = Fn9560(m, p, 8514385, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u != 32 {
		goto d
	}
	d = Fn9463(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	h = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = m.G0
	c = A - 480
	m.G0 = c
	Fn27333(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn27355(m, c, y, K)
	a = m.M
	C = m.G0
	j = -64
	f = C + j
	m.G0 = f
	Fn27357(m, c, f)
	a = m.M
	k = c + 208
	Fn27355(m, k, f, 64)
	a = m.M
	Fn27357(m, k, c+416)
	a = m.M
	Fn27483(m, f, 64)
	a = m.M
	m.G0 = f - j
	L = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(h))) = P
	D = m.G0
	g = D - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c + 416
	e = 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(E+e))) = uint8(i)
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(F+e+1))) = uint8(i)
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(G+e+2))) = uint8(i)
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(H+e+3))) = uint8(i)
	l = e + 4
	if 64 != l {
		e = l
		goto e
	}
	m.G0 = c + 480
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if J&64 != 0 {
		goto f
	}
	n = 262
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
b:
	m.G0 = b + 32
	return
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn6476(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn9536(m, v, 2, 8746803, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	n = 6
	goto g
}
func Fn6568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bQ, q, bR, bS, bT, bU, bV, bW, bX, bY, L, bZ, V, r, c, g int32
	var b0, ap, aq, ae, s, ar, af, as, t, at, ag, au, ah, av, aw, ax int32
	var ay, az, ai, aA, aB, aC, aD, aE, aF, aG, aH, aj, ak, aI, aJ, b1 int32
	var N, u, b2, W, b3, b4, b5, aK, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, v, h, cf, cg, o, al, aL, d int64
	var aM, b, w, ch, x, e, y, i, ci, p, cj, z, A, j, ck, cl int64
	var B, k, cm, X, C, l, cn, co, O, D, n, aN, aO, f, cp, cq int64
	var aP, aQ, aR, aS, aT, aU, cr, cs, P, aV, aW, aX, aY, E, ct, cu int64
	var aZ, a0, a1, a2, F, a3, a4, a5, a6, cv, cw, a7, a8, a9, ba, G int64
	var H, bb, bc, bd, be, cx, cy, cz, bf, bg, I, bh, bi, bj, bk, bl int64
	var bm, J, cA, cB, cC, bn, bo, bp, bq, cD, cE, br, bs, bt, bu, bv int64
	var bw, bx, by, bz, bA, bB, bC, bD, bE, bF, am, K, Y, cF, Q, bG int64
	var cG, cH, bH, an, cI, Z, cJ, bI, bJ, cK, R, bK, cL, cM, bL, bM int64
	var cN, S, cO, bN, cP, bO, cQ, aa, cR, cS, T, cT, cU, cV, ab, cW int64
	var cX, ac, cY, cZ, U, c0, c1, c2, ad, c3, c4, bP, ao, c5, c6, c7 int64
	var c8, c9, da, db, dc int64
	bQ = m.G0
	q = bQ - 16
	m.G0 = q
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = q + 12
	bS = Fn9560(m, bR, 8580241, q)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	if bS == -1 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bW != 64 {
		goto d
	}
	L = Fn9463(m)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(L))) = 94489280513
	V = L + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c = m.G0
	g = c + -64
	m.G0 = g
	b7 = *(*int64)(unsafe.Add(a, uint32(r)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(r)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ce
	b0 = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	v = base.I64_extend_i32_u(int32(uint32(b0) >> 3))
	h = -683901
	cf = int64(*(*uint16)(unsafe.Add(a, uint32(c+-22))))
	ap = c + -20
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(ap))))
	o = 16
	al = 2031616
	aL = v*h + (cf | cg<<(uint(o)%64)&al)
	d = -1048576
	aM = aL - d
	b = 21
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ae = 5
	s = 2097151
	w = aM>>(uint(b)%64) + base.I64_extend_i32_u(int32(uint32(aq)>>(uint(ae)%32))&s)
	ar = c + -15
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	x = 7
	e = 2097151
	y = int64(uint64(ch)>>(uint(x)%64)) & e
	i = -997805
	af = c + -41
	as = *(*int32)(unsafe.Add(a, uint32(af)))
	t = 24
	at = c + -37
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(at))))
	p = 8
	ag = c + -36
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(ag))))
	z = 2
	au = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	ah = 4
	A = base.I64_extend_i32_u(int32(uint32(au)>>(uint(ah)%32)) & s)
	j = 654183
	ck = int64(*(*uint8)(unsafe.Add(a, uint32(c+-16))))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(ar))))
	B = int64(uint64(base.I64_extend_i32_u(int32(uint32(aq)>>(uint(t)%32)))|ck<<(uint(p)%64)|cl<<(uint(o)%64))>>(uint(z)%64)) & e
	k = 136657
	av = c + -7
	cm = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	X = 6
	C = int64(uint64(cm)>>(uint(X)%64)) & e
	l = 666643
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(c+-8))))
	co = int64(*(*uint8)(unsafe.Add(a, uint32(av))))
	O = 1
	D = int64(uint64(base.I64_extend_i32_u(int32(uint32(au)>>(uint(t)%32)))|cn<<(uint(p)%64)|co<<(uint(o)%64))>>(uint(O)%64)) & e
	n = 470296
	aN = y*i + int64(uint64(base.I64_extend_i32_u(int32(uint32(as)>>(uint(t)%32)))|ci<<(uint(p)%64)|cj<<(uint(o)%64))>>(uint(z)%64))&e + A*j + B*k + C*l + D*n
	aO = aN - d
	f = -2097152
	aw = c + -43
	cp = int64(*(*uint16)(unsafe.Add(a, uint32(aw))))
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(af))))
	aP = y*n + (cp | cq<<(uint(o)%64)&al) + A*l + B*j
	aQ = aP - d
	aR = base.I64_extend_i32_u(int32(uint32(as)>>(uint(ae)%32))&s) + y*j + A*n + B*i + D*l + int64(uint64(aQ)>>(uint(b)%64))
	aS = aR - d
	aT = w*h + aN - aO&f + aS>>(uint(b)%64)
	aU = aT - d
	ax = c + -28
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(c+-24))))
	cs = int64(*(*uint8)(unsafe.Add(a, uint32(c+-23))))
	P = 3
	az = 6
	aV = base.I64_extend_i32_u(int32(uint32(ay)>>(uint(az)%32))&s) + v*i + C*k + D*h
	aW = aV - d
	aX = v*k + int64(uint64(base.I64_extend_i32_u(int32(uint32(ay)>>(uint(t)%32)))|cr<<(uint(p)%64)|cs<<(uint(o)%64))>>(uint(P)%64)) + C*h + aW>>(uint(b)%64)
	aY = aX - d
	E = aL - aM&f + aY>>(uint(b)%64)
	ai = c + -49
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aB = c + -45
	ct = int64(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = c + -44
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aZ = base.I64_extend_i32_u(int32(uint32(aA)>>(uint(az)%32))&s) + B*l
	a0 = aZ - d
	a1 = y*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aA)>>(uint(t)%32)))|ct<<(uint(p)%64)|cu<<(uint(o)%64))>>(uint(P)%64)) + B*n + int64(uint64(a0)>>(uint(b)%64))
	a2 = a1 - d
	F = aX - aY&f
	a3 = aP - aQ&17592183947264 + int64(uint64(a2)>>(uint(b)%64)) + w*i + E*k + F*h
	a4 = a3 - d
	a5 = aR + w*k - aS&f + E*h + a4>>(uint(b)%64)
	a6 = a5 - d
	aD = c + -33
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(c+-29))))
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(ax))))
	a7 = base.I64_extend_i32_u(int32(uint32(aE)>>(uint(ah)%32))&s) + y*h + A*k + v*n + C*j + D*i
	a8 = a7 - d
	a9 = A*h + int64(uint64(base.I64_extend_i32_u(int32(uint32(aE)>>(uint(t)%32)))|cv<<(uint(p)%64)|cw<<(uint(o)%64))>>(uint(O)%64))&e + v*j + C*i + D*k + a8>>(uint(b)%64)
	ba = a9 - d
	G = aV - aW&f + ba>>(uint(b)%64)
	H = a9 - ba&f
	bb = aZ - a0&8796090925056 + w*n + E*j + F*i + G*k + H*h
	bc = bb - d
	bd = a1 - a2&9223372036852678656 + w*j + E*i + F*k + G*h + bc>>(uint(b)%64)
	be = bd - d
	aF = c + -54
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = c + -50
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(aH))))
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(ai))))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	bf = y*k + int64(uint64(cz)>>(uint(x)%64))&e + A*i + B*h + v*l + C*n + D*j + aO>>(uint(b)%64)
	bg = bf - d
	I = a7 - a8&f + bg>>(uint(b)%64)
	bh = base.I64_extend_i32_u(int32(uint32(aG)>>(uint(ah)%32))&s) + E*l + F*n + G*j + H*i + I*k
	bi = bh - d
	bj = w*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aG)>>(uint(t)%32)))|cx<<(uint(p)%64)|cy<<(uint(o)%64))>>(uint(O)%64))&e + E*n + F*j + G*i + H*k + I*h + bi>>(uint(b)%64)
	bk = bj - d
	bl = bf - bg&f + aU>>(uint(b)%64)
	bm = bl - d
	J = bm >> (uint(b) % 64)
	aj = c + -57
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	ak = c + -62
	aI = *(*int32)(unsafe.Add(a, uint32(ak)))
	aJ = c + -58
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(aj))))
	bn = G*l + int64(uint64(base.I64_extend_i32_u(int32(uint32(aI)>>(uint(t)%32)))|cB<<(uint(p)%64)|cC<<(uint(o)%64))>>(uint(z)%64))&e + H*n + I*j
	bo = bn - d
	bp = F*l + int64(uint64(cA)>>(uint(x)%64))&e + G*n + H*j + I*i + bo>>(uint(b)%64)
	bq = bp - d
	cD = int64(*(*uint16)(unsafe.Add(a, uint32(g))))
	cE = int64(*(*uint8)(unsafe.Add(a, uint32(ak))))
	br = I*l + (cD | cE<<(uint(o)%64)&al)
	bs = br - d
	bt = base.I64_extend_i32_u(int32(uint32(aI)>>(uint(ae)%32))&s) + H*l + I*n + bs>>(uint(b)%64)
	bu = bt - d
	bv = br - bs&f + J*l
	bw = J*n + bt - bu&f + bv>>(uint(b)%64)
	bx = J*j + bn - bo&f + bu>>(uint(b)%64) + bw>>(uint(b)%64)
	by = bp + J*i - bq&f + bx>>(uint(b)%64)
	bz = J*k + bh - bi&f + bq>>(uint(b)%64) + by>>(uint(b)%64)
	bA = bj + J*h - bk&f + bz>>(uint(b)%64)
	bB = bb - bc&f + bk>>(uint(b)%64) + bA>>(uint(b)%64)
	bC = bd - be&f + bB>>(uint(b)%64)
	bD = a3 - a4&f + be>>(uint(b)%64) + bC>>(uint(b)%64)
	bE = a5 - a6&f + bD>>(uint(b)%64)
	bF = aT - aU&f + a6>>(uint(b)%64) + bE>>(uint(b)%64)
	am = bF>>(uint(b)%64) + (bl - bm&f)
	K = am >> (uint(b) % 64)
	Y = K*l + bv&e
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	cF = int64(uint64(Y) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-63))) = uint8(cF)
	Q = K*n + bw&e + Y>>(uint(b)%64)
	bG = 11
	cG = int64(uint64(Q) >> (uint(bG) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-60))) = uint8(cG)
	cH = int64(uint64(Q) >> (uint(P) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-61))) = uint8(cH)
	bH = 31
	an = 5
	cI = int64(uint64(Y)>>(uint(o)%64))&bH | Q<<(uint(an)%64)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(cI)
	Z = K*j + bx&e + Q>>(uint(b)%64)
	cJ = int64(uint64(Z) >> (uint(X) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(cJ)
	bI = 1572864
	bJ = 19
	cK = Z<<(uint(z)%64) | int64(uint64(Q&bI)>>(uint(bJ)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+-59))) = uint8(cK)
	R = K*i + by&e + Z>>(uint(b)%64)
	bK = 9
	cL = int64(uint64(R) >> (uint(bK) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-55))) = uint8(cL)
	cM = int64(uint64(R) >> (uint(O) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-56))) = uint8(cM)
	bL = 2080768
	bM = 14
	cN = R<<(uint(x)%64) | int64(uint64(Z&bL)>>(uint(bM)%64))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(cN)
	S = K*k + bz&e + R>>(uint(b)%64)
	cO = int64(uint64(S) >> 12)
	*(*uint8)(unsafe.Add(a, uint32(c+-52))) = uint8(cO)
	bN = 4
	cP = int64(uint64(S) >> (uint(bN) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-53))) = uint8(cP)
	bO = 17
	cQ = S<<(uint(bN)%64) | int64(uint64(R&1966080)>>(uint(bO)%64))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cQ)
	aa = K*h + bA&e + S>>(uint(b)%64)
	cR = int64(uint64(aa) >> (uint(x) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cR)
	cS = aa<<(uint(O)%64) | int64(uint64(S&1048576)>>20)
	*(*uint8)(unsafe.Add(a, uint32(c+-51))) = uint8(cS)
	T = bB&e + aa>>(uint(b)%64)
	cT = int64(uint64(T) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c+-47))) = uint8(cT)
	cU = int64(uint64(T) >> (uint(z) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-48))) = uint8(cU)
	cV = T<<(uint(X)%64) | int64(uint64(aa&2064384)>>15)
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cV)
	ab = bC&e + T>>(uint(b)%64)
	cW = int64(uint64(ab) >> 13)
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(cW)
	cX = int64(uint64(ab) >> (uint(an) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cX)
	ac = bD&e + ab>>(uint(b)%64)
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ac)
	cY = ab<<(uint(P)%64) | int64(uint64(T&1835008)>>18)
	*(*uint8)(unsafe.Add(a, uint32(c+-46))) = uint8(cY)
	cZ = int64(uint64(ac) >> (uint(p) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-42))) = uint8(cZ)
	U = bE&e + ac>>(uint(b)%64)
	c0 = int64(uint64(U) >> (uint(bG) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-39))) = uint8(c0)
	c1 = int64(uint64(U) >> (uint(P) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-40))) = uint8(c1)
	c2 = int64(uint64(ac)>>(uint(o)%64))&bH | U<<(uint(an)%64)
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(c2)
	ad = bF&e + U>>(uint(b)%64)
	c3 = int64(uint64(ad) >> (uint(X) % 64))
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(c3)
	c4 = ad<<(uint(z)%64) | int64(uint64(U&bI)>>(uint(bJ)%64))
	*(*uint8)(unsafe.Add(a, uint32(c+-38))) = uint8(c4)
	bP = ad >> (uint(b) % 64)
	ao = bP + am&e
	c5 = int64(uint64(ao) >> (uint(bO) % 64))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(c5)
	c6 = int64(uint64(ao) >> (uint(bK) % 64))
	*(*uint8)(unsafe.Add(a, uint32(c+-34))) = uint8(c6)
	c7 = ao<<(uint(x)%64) | int64(uint64(ad&bL)>>(uint(bM)%64))
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(c7)
	c8 = base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(bP)+base.I32_wrap_i64(am)) >> 1))
	*(*uint8)(unsafe.Add(a, uint32(c+-35))) = uint8(c8)
	c9 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(V)+16)) = da
	db = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(V))) = dc
	b1 = m.G0
	N = b1 - 16
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = g
	u = 0
e:
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b2+u))) = uint8(W)
	b3 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*uint8)(unsafe.Add(a, uint32(b3+u+1))) = uint8(W)
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*uint8)(unsafe.Add(a, uint32(b4+u+2))) = uint8(W)
	b5 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*uint8)(unsafe.Add(a, uint32(b5+u+3))) = uint8(W)
	aK = u + 4
	if 64 != aK {
		u = aK
		goto e
	}
	m.G0 = g - -64
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(L)+48)) = uint8(b6)
b:
	m.G0 = q + 16
	return
a:
	return
c:
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	Fn6476(m, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
d:
	bX = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn9536(m, bX, 1, 8748688, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, r, H, g, I, s, J, K, i, t, u, L, N, h int32
	var O, P, v, Q, R, w, S, c, j, k, x, T, e, y, U, d int32
	var z, V, W, X, Y, Z, aa, ab, ac, l, n, ad, ae, af, ag, ah int32
	var ai, o, p, A, aj, B, ak, al, am, an, ao, ap, C, D, f, aq int32
	var ar, q, E, as int32
	var at, au, av int64
	F = m.G0
	b = F - 80
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if G != 1 {
		goto h
	}
	s = l0 + 48
	J = Fn9627(m, s, b+32, b+12, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if J != 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O != 17 {
		goto e
	}
	at = *(*int64)(unsafe.Add(a, uint32(h)+16))
	au = *(*int64)(unsafe.Add(a, uint32(h+24)))
	av = int64(*(*uint8)(unsafe.Add(a, uint32(h+32))))
	if at^8031173096581656691|(au^7809632490194300780)|(av^108) != 0 {
		goto e
	}
	Fn9622(m, b+12)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	v = 0
	Fn8924(m, v, 8192, 9251915, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[39]))
	if R != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[45]))
	if w != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
d:
	m.G0 = b + 80
	return
h:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto d
	}
b:
	return
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto l
	}
	t = 9
m:
	if i != 0 {
		goto n
	}
	u = 12
o:
	Fn9525(m, t, 1, i, u, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto d
l:
	t = 2
	goto m
n:
	u = 0
	goto o
e:
	c = b + 12
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[45]))
	if k == j {
		q = j
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if x != 0 {
		goto p
	}
q:
	f = 0
c:
	if f == 0 {
		q = j
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn11307(m, aq, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	q = 1
f:
	if q != 0 {
		goto r
	}
	E = 2
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	Fn9622(m, b+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto d
j:
	Fn11315(m, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto k
p:
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	e = T
	y = x * 24
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if U == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z == 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != X {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Y != Z {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aa != ab {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z != ac {
		goto w
	}
	f = e
	goto c
a:
	C = 24
	D = y - C
	if D != 0 {
		e = e + C
		y = D
		goto t
	}
	goto q
w:
	ap = Fn9624(m, d, c)
	a = m.M
	if ap == 0 {
		goto a
	}
	f = e
	goto c
x:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+6)))
	if ad&4 == 0 {
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	if ae&4 == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != ag {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ah != ai {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if o == p {
		goto y
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if A != aj {
		goto a
	}
	B = 16
	ak = Fn27942(m, o+B, p+B, A)
	a = m.M
	if ak != 0 {
		goto a
	}
	f = e
	goto c
u:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if V == 0 {
		goto x
	}
	goto v
g:
	if l != n {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al != am {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if an != ao {
		goto a
	}
	f = e
	goto c
y:
	f = e
	goto c
r:
	E = 3
	goto s
}
func Fn6711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, s, t, u, h, v, f, i, j, k, w, d, x int32
	var y, z, A, l, n, o, B, g, C, D, E, F, G, H, I, J int32
	var K, p, L, e, N, O, P, Q int32
	_, _, _, _ = x, C, J, N
	q = m.G0
	b = q - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	s = Fn9560(m, r, 8719175, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if u == 0 {
		goto c
	}
	f = c - 4120
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j < i {
		goto d
	}
	l = j
	n = i
e:
	if l <= n {
		goto b
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(o)+16))
	g = 0
	C = Fn11432(m, o, B, c-4108, 8891910, 5, b+32, g, g, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn11659(m, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if E == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = *(*int32)(unsafe.Add(a, uint32(p)+16))
	e = 0
	N = Fn11432(m, p, L, c-4112, 8436145, 4, e, e, e, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P < Q {
		goto f
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	h = 0
	Fn11869(m, h, 8894106, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(k)+16))
	d = 0
	x = Fn11432(m, k, w, c-4116, 8883094, 6, d, d, d, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	l = z
	n = A
	goto e
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, _consts[46]))
	J = Fn10001(m, I, 0, 8844877, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6827(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, d, k, l, x, y, z, A, n, e, h, o int32
	var f, c, B, C, i, p, q, r, D, j, s, E, g, F int32
	var G int64
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	v = Fn9560(m, u, 8719175, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= d {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, y, 1, 8844894, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(k-12)))
	n = A << 1 & 4
	e = *(*int32)(unsafe.Add(a, uint32(l+n)))
	if d == 0 {
		c = e
		goto c
	}
	if e == 0 {
		c = e
		goto c
	}
	h = 1
	o = e
h:
	f = *(*int32)(unsafe.Add(a, uint32(o+(n^4))))
	if f == 0 {
		c = f
		goto c
	}
	if h < d {
		h = h + 1
		o = f
		goto h
	}
	c = f
c:
	if c == 0 {
		goto i
	}
	i = c + 8
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p&65280 == 0 {
		g = i
		goto d
	}
	if p&255 == 10 {
		goto j
	}
	j = i
k:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
	g = j
d:
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(k-24)))
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if d < x {
		goto g
	}
	goto f
i:
	B = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, B, 1, 8480633, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = q + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if D == 0 {
		g = r
		goto d
	}
	j = r
	goto k
}
func Fn7113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, Y, b, Z, i, aa, r, j, o, ab, s, ac, ad, t, k, u int32
	var ae, f, g, v, af, p, w, x, ag, y, ah, z, A, B, l, C int32
	var n, D, E, F, G, H, I, c, d, J, K, L, N, O, P, Q int32
	var R, S, ai, T, q, aj, U, ak, al, am, h, an, ao, ap, aq, ar int32
	var as, at, V, au, W, av, aw int32
	var e, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int64
	_ = av
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = Fn9485(m, (X-int32(uint32(Y^-1)>>30)&1)<<4+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	i = b - -64
	Fn11593(m, i, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == r {
		goto c
	}
	o = i + 32
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ab&2 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if s == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[48]))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+s)))
	t = ad
h:
	k = *(*int32)(unsafe.Add(a, uint32(t)))
	u = k + j<<4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ae != 1 {
		goto i
	}
	B = j & 3
	if B != 0 {
		goto j
	}
	H = o
	I = k
k:
	if uint32((j-1)&268435455) < 3 {
		goto c
	}
	c = H
	d = I
l:
	az = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aA
	J = 24
	aB = *(*int64)(unsafe.Add(a, uint32(d+J)))
	*(*int64)(unsafe.Add(a, uint32(c+J))) = aB
	K = 16
	aC = *(*int64)(unsafe.Add(a, uint32(d+K)))
	*(*int64)(unsafe.Add(a, uint32(c+K))) = aC
	L = 40
	aD = *(*int64)(unsafe.Add(a, uint32(d+L)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aD
	N = 32
	aE = *(*int64)(unsafe.Add(a, uint32(d+N)))
	*(*int64)(unsafe.Add(a, uint32(c+N))) = aE
	O = 48
	aF = *(*int64)(unsafe.Add(a, uint32(d+O)))
	*(*int64)(unsafe.Add(a, uint32(c+O))) = aF
	P = 56
	aG = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = aG
	Q = -64
	R = d - Q
	if R != u {
		c = c - Q
		d = R
		goto l
	}
c:
	S = 0
	Fn11252(m, b, S, 5572, S)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	q = l0
m:
	if q == T {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if V != 0 {
		q = V
		goto m
	}
b:
	if l1 != 0 {
		goto o
	}
e:
	return i
a:
	return 0
d:
	t = l0 + 32
	goto h
i:
	f = o
	g = k
p:
	v = 4
	af = *(*int32)(unsafe.Add(a, uint32(g+v)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(g+w)))
	*(*int32)(unsafe.Add(a, uint32(f+w))) = x
	*(*int32)(unsafe.Add(a, uint32(f+v))) = af
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if x&65280 != 0 {
		goto q
	}
r:
	y = 12
	ah = *(*int32)(unsafe.Add(a, uint32(g+y)))
	*(*int32)(unsafe.Add(a, uint32(f+y))) = ah
	z = 16
	A = g + z
	if A != u {
		f = f + z
		g = A
		goto p
	}
	goto c
q:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	goto r
j:
	l = o
	C = B
	n = k
s:
	ax = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = ay
	D = 16
	E = l + D
	F = n + D
	G = C - 1
	if G != 0 {
		l = E
		C = G
		n = F
		goto s
	}
	H = E
	I = F
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W | 4
	goto b
t:
	au = *(*int32)(unsafe.Add(a, uint32(b)+52))
	W = au | 3
	goto f
g:
	goto t
n:
	if l0 == T {
		goto b
	}
	aj = Fn11250(m, l0+44, 8739630, 7)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(U)+12))
	al = *(*int32)(unsafe.Add(a, _consts[49]))
	if ak != al {
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if h == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if an == 0 {
		goto v
	}
w:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap | 1
x:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aq != 0 {
		goto y
	}
z:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if as == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+52))
	W = at
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	goto g
v:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ao == 0 {
		goto x
	}
	goto w
y:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar | 2
	goto z
o:
	av = Fn7073(m, b, l1+-64)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7116(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, c, A, B, d, i, C, D, j, k, l, n, o, E, F int32
	var b, e, p, q, r, G, s, t, H, u, I, f, v, w, J, g int32
	var x, h, K int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto d
	}
	c = m.G0
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(c) <= uint32(A) {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d&64 == 0 {
		goto f
	}
	l = d
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o != 0 {
		goto h
	}
	g = l
	x = n
i:
	if g&64 == 0 {
		goto j
	}
k:
	m.G0 = c
	h = x
a:
	K = m.G0
	m.G0 = K + 32
	return h
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10088(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		m.G0 = c
		h = -1
		goto a
	}
b:
	return 0
f:
	if d&32 == 0 {
		k = d | 32
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		l = k
		goto g
	}
	i = 0
	Fn8924(m, i, 2, 8905902, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[39]))
	m.G0 = c
	if D != 0 {
		goto l
	}
	j = 0
m:
	h = j
	goto a
l:
	j = -1
	goto m
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = F
	e = n
	p = o
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	switch q {
	case 0:
		f = e
		goto c
	default:
		s = q
		t = b
	case 10:
		goto o
	}
p:
	if s&255 != 7 {
		f = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Fn7116(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if u < 0 {
		goto q
	}
	f = u + e
c:
	v = p - 1
	if v != 0 {
		b = b + (E<<1&8 ^ 24)
		e = f
		p = v
		goto n
	}
	w = f
r:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = J
	x = w
	goto i
q:
	w = -1
	goto r
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = G
	t = r + 8
	goto p
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g & -97
	goto k
}
func Fn7292(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var W, cx, c, aA, cy, aB, cz, z, cA, aC, aD, cB, cC, A, aE, cD int32
	var i, cE, X, Y, Z, aa, cF, aF, aG, aH, cG, ab, aI, aJ, cH, aK int32
	var aL, e, cI, h, aM, ac, aN, cJ, aO, B, p, aP, cK, ad, aQ, aR int32
	var aS, C, cL, aT, aU, ae, aV, cM, aW, D, q, aX, cN, af, aY, aZ int32
	var a0, E, cO, a1, a2, ag, a3, cP, a4, F, r, a5, cQ, ah, a6, a7 int32
	var a8, G, cR, a9, ba, ai, bb, cS, bc, H, s, bd, cT, aj, be, bf int32
	var bg, cU, bh, cV, bi, g, j, ak, k, bj, bk, bl, bm, al, bn, bo int32
	var bp, am, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, I, J, an, K, ao, bF, bG, cW, ap, bH, bI, t, L, N, aq int32
	var bJ, ar, bK, bL, bM, bN, bO, l, O, bP, d, cX, bQ, cY, bR, cZ int32
	var bS, c0, bT, c1, bU, c2, bV, c3, bW, c4, c5, bX, bY, bZ, f, b0 int32
	var as, b1, c6, b2, P, u, b3, c7, at, b4, b5, b6, Q, c8, b7, b8 int32
	var au, b9, c9, ca, R, v, cb, da, av, cc, cd, ce, S, db, cf, cg int32
	var aw, ch, dc, ci, T, w, cj, dd, ax, ck, cl, cm, U, de, cn, co int32
	var ay, cp, df, cq, V, x, cr, dg, az, cs, ct, cu, dh, b, n, o int32
	var y, di, cv, dj int32
	var cw int64
	_, _, _, _, _, _, _, _ = cK, cN, cQ, cT, c7, da, dd, dg
	W = 0
	cx = m.G0
	c = cx - 32
	m.G0 = c
	aA = 1
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if cy != aA {
		goto l
	}
	z = l0 + 48
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cA != 6 {
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(z)))
	A = cC
n:
	aE = 16
	cD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = A + aE
	cE = Fn27955(m, i)
	a = m.M
	if cD == cE {
		goto o
	}
	X = z
	Y = 9
	Z = aE
	aa = 1
g:
	Fn9525(m, Y, aa, 0, Z, X)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto e
	}
f:
	m.G0 = c + 32
	return
o:
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aF)
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(c))) = cw
	aG = 58
	aH = Fn27947(m, i, aG)
	a = m.M
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cG == aG {
		goto p
	}
	ab = aF
q:
	if ab != 0 {
		goto r
	}
	aI = 46
	aJ = Fn27947(m, i, aI)
	a = m.M
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cH == aI {
		goto s
	}
	aK = 0
t:
	if aK == 0 {
		goto u
	}
	aL = 1
v:
	e = 0
	cI = m.G0
	h = cI - 16
	switch aL - 1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = 5
	n = -1
b:
	if n <= 0 {
		goto y
	}
	if ab != 0 {
		goto z
	}
	o = 4
A:
	y = Fn9485(m, o&16+24)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 94489280513
	cv = y + 16
	if o != 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	dj = 0
	*(*uint8)(unsafe.Add(a, uint32(o+cv))) = uint8(dj)
	goto f
l:
	aB = 1
	Fn9524(m, aB, aB)
	a = m.M
	cz = m.ExcPending
	if cz == 0 {
		X = W
		Y = aA
		Z = W
		aa = W
		goto g
	}
e:
	return
m:
	aC = 1
	aD = Fn9542(m, z, aC)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto e
	}
	if aD != 0 {
		A = aD
		goto n
	}
	X = z
	Y = 9
	Z = 16
	aa = aC
	goto g
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
p:
	ab = aH
	goto q
r:
	aL = 2
	goto v
s:
	aK = aJ
	goto t
a:
	n = b
	goto b
x:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bh == 58 {
		goto D
	}
	bi = i
E:
	g = 0
	j = bi
	ak = bh
	k = -1
F:
	bj = 0
	if base.B2i32(ak&255 == 58)&base.B2i32(k < bj) == bj {
		goto G
	}
	am = 1
	bq = 0
	*(*uint16)(unsafe.Add(a, uint32(h|g&7<<(uint(am)%32)))) = uint16(bq)
	br = j + am
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bs == bq {
		goto H
	}
	if g != 7 {
		bX = bs
		bY = br
		bZ = g
		goto h
	}
I:
	n = 0
	goto b
w:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	ac = aM - 48
	if 9 < uint32(ac) {
		b = e
		goto a
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	if 9 < uint32(aN-48) {
		goto J
	}
	if aM == 48 {
		b = e
		goto a
	}
	cJ = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	aO = 48
	B = cJ - aO
	p = 10
	aP = ac*p + aN - aO
	cK = base.B2i32(uint32(B) < uint32(p))
	if uint32(B) < uint32(p) {
		goto K
	}
	ad = aP
L:
	if 255 < uint32(ad) {
		b = e
		goto a
	}
	if uint32(B) < uint32(p) {
		goto M
	}
	aQ = 2
N:
	aR = ad
	aS = aQ
O:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aR)
	C = i + aS
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cL != 46 {
		b = e
		goto a
	}
	aT = C + 1
	aU = int32(*(*int8)(unsafe.Add(a, uint32(aT))))
	ae = aU - 48
	if 9 < uint32(ae) {
		b = e
		goto a
	}
	aV = int32(*(*int8)(unsafe.Add(a, uint32(C)+2)))
	if 9 < uint32(aV-48) {
		goto P
	}
	if aU == 48 {
		b = e
		goto a
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(C)+3)))
	aW = 48
	D = cM - aW
	q = 10
	aX = ae*q + aV - aW
	cN = base.B2i32(uint32(D) < uint32(q))
	if uint32(D) < uint32(q) {
		goto Q
	}
	af = aX
R:
	if 255 < uint32(af) {
		b = e
		goto a
	}
	if uint32(D) < uint32(q) {
		goto S
	}
	aY = 2
T:
	aZ = af
	a0 = aY
U:
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(aZ)
	E = a0 + aT
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cO != 46 {
		b = e
		goto a
	}
	a1 = E + 1
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(a1))))
	ag = a2 - 48
	if 9 < uint32(ag) {
		b = e
		goto a
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if 9 < uint32(a3-48) {
		goto V
	}
	if a2 == 48 {
		b = e
		goto a
	}
	cP = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	a4 = 48
	F = cP - a4
	r = 10
	a5 = ag*r + a3 - a4
	cQ = base.B2i32(uint32(F) < uint32(r))
	if uint32(F) < uint32(r) {
		goto W
	}
	ah = a5
X:
	if 255 < uint32(ah) {
		b = e
		goto a
	}
	if uint32(F) < uint32(r) {
		goto Y
	}
	a6 = 2
Z:
	a7 = ah
	a8 = a6
aa:
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(a7)
	G = a8 + a1
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cR != 46 {
		b = e
		goto a
	}
	a9 = G + 1
	ba = int32(*(*int8)(unsafe.Add(a, uint32(a9))))
	ai = ba - 48
	if 9 < uint32(ai) {
		b = e
		goto a
	}
	bb = int32(*(*int8)(unsafe.Add(a, uint32(G)+2)))
	if uint32(bb-48) <= 9 {
		goto ab
	}
	bf = ai
	bg = 1
ac:
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bf)
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(a9+bg))))
	n = base.B2i32(cU == 0)
	goto b
J:
	aR = ac
	aS = 1
	goto O
K:
	ad = B + aP*p
	goto L
M:
	aQ = 3
	goto N
P:
	aZ = ae
	a0 = 1
	goto U
Q:
	af = D + aX*q
	goto R
S:
	aY = 3
	goto T
V:
	a7 = ag
	a8 = 1
	goto aa
W:
	ah = F + a5*r
	goto X
Y:
	a6 = 3
	goto Z
ab:
	if ba == 48 {
		b = e
		goto a
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(G)+3)))
	bc = 48
	H = cS - bc
	s = 10
	bd = ai*s + bb - bc
	cT = base.B2i32(uint32(H) < uint32(s))
	if uint32(H) < uint32(s) {
		goto ad
	}
	aj = bd
ae:
	if 255 < uint32(aj) {
		b = e
		goto a
	}
	if uint32(H) < uint32(s) {
		goto af
	}
	be = 2
ag:
	bf = aj
	bg = be
	goto ac
ad:
	aj = H + bd*s
	goto ae
af:
	be = 3
	goto ag
D:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cV == 58 {
		bi = A + 17
		goto E
	}
	n = 0
	goto b
ah:
	f = 0
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	as = b0 - 48
	if 9 < uint32(as) {
		b = f
		goto a
	}
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(l)+1)))
	if 9 < uint32(b1-48) {
		goto ai
	}
	if b0 == 48 {
		b = f
		goto a
	}
	c6 = int32(*(*int8)(unsafe.Add(a, uint32(l)+2)))
	b2 = 48
	P = c6 - b2
	u = 10
	b3 = as*u + b1 - b2
	c7 = base.B2i32(uint32(P) < uint32(u))
	if uint32(P) < uint32(u) {
		goto aj
	}
	at = b3
ak:
	if 255 < uint32(at) {
		b = f
		goto a
	}
	if uint32(P) < uint32(u) {
		goto al
	}
	b4 = 2
am:
	b5 = at
	b6 = b4
an:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b5)
	Q = l + b6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if c8 != 46 {
		b = f
		goto a
	}
	b7 = Q + 1
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(b7))))
	au = b8 - 48
	if 9 < uint32(au) {
		b = f
		goto a
	}
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+2)))
	if 9 < uint32(b9-48) {
		goto ao
	}
	if b8 == 48 {
		b = f
		goto a
	}
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+3)))
	ca = 48
	R = c9 - ca
	v = 10
	cb = au*v + b9 - ca
	da = base.B2i32(uint32(R) < uint32(v))
	if uint32(R) < uint32(v) {
		goto ap
	}
	av = cb
aq:
	if 255 < uint32(av) {
		b = f
		goto a
	}
	if uint32(R) < uint32(v) {
		goto ar
	}
	cc = 2
as:
	cd = av
	ce = cc
at:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(cd)
	S = ce + b7
	db = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if db != 46 {
		b = f
		goto a
	}
	cf = S + 1
	cg = int32(*(*int8)(unsafe.Add(a, uint32(cf))))
	aw = cg - 48
	if 9 < uint32(aw) {
		b = f
		goto a
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(S)+2)))
	if 9 < uint32(ch-48) {
		goto au
	}
	if cg == 48 {
		b = f
		goto a
	}
	dc = int32(*(*int8)(unsafe.Add(a, uint32(S)+3)))
	ci = 48
	T = dc - ci
	w = 10
	cj = aw*w + ch - ci
	dd = base.B2i32(uint32(T) < uint32(w))
	if uint32(T) < uint32(w) {
		goto av
	}
	ax = cj
aw:
	if 255 < uint32(ax) {
		b = f
		goto a
	}
	if uint32(T) < uint32(w) {
		goto ax
	}
	ck = 2
ay:
	cl = ax
	cm = ck
az:
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(cl)
	U = cm + cf
	de = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if de != 46 {
		b = f
		goto a
	}
	cn = U + 1
	co = int32(*(*int8)(unsafe.Add(a, uint32(cn))))
	ay = co - 48
	if 9 < uint32(ay) {
		b = f
		goto a
	}
	cp = int32(*(*int8)(unsafe.Add(a, uint32(U)+2)))
	if uint32(cp-48) <= 9 {
		goto aA
	}
	ct = ay
	cu = 1
aB:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(ct)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(cn+cu))))
	b = base.B2i32(dh == 0)
	goto a
h:
	g = g + 1
	j = bY
	ak = bX
	k = bZ
	goto F
aC:
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	bX = c5
	bY = an + 1
	bZ = k
	goto h
c:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	d = 8
	cX = bP<<(uint(d)%32) | int32(uint32(bP)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cX)
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(h)+2)))
	cY = bQ<<(uint(d)%32) | int32(uint32(bQ)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cY)
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	cZ = bR<<(uint(d)%32) | int32(uint32(bR)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cZ)
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	c0 = bS<<(uint(d)%32) | int32(uint32(bS)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(c0)
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	c1 = bT<<(uint(d)%32) | int32(uint32(bT)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(c1)
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	c2 = bU<<(uint(d)%32) | int32(uint32(bU)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(c2)
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(h)+12)))
	c3 = bV<<(uint(d)%32) | int32(uint32(bV)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(c3)
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(h)+14)))
	c4 = bW<<(uint(d)%32) | int32(uint32(bW)>>(uint(d)%32))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(c4)
	if O == 0 {
		goto ah
	}
	n = 1
	goto b
i:
	bJ = 1
	ar = h + aq<<(uint(bJ)%32)
	bK = (t-aq)<<(uint(bJ)%32) + 2
	if bK != 0 {
		goto aD
	}
aE:
	if 6 < t {
		l = L
		O = N
		goto c
	}
	bL = 1
	bM = 7 - t
	if bM <= bL {
		goto aF
	}
	bN = bM
aG:
	bO = bN << 1
	if bO == 0 {
		l = L
		O = N
		goto c
	}
	base.MemoryFill(m, ar, int32(0), bO)
	l = L
	O = N
	goto c
d:
	*(*uint16)(unsafe.Add(a, uint32(h|g&7<<1))) = uint16(I)
	an = j + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if K == 0 {
		goto aH
	}
	ao = 0
	if g == 7 {
		b = ao
		goto a
	}
	if K == 58 {
		goto aC
	}
	if K != 46 {
		b = ao
		goto a
	}
	if base.B2i32(k < 0)&base.B2i32(uint32(g) <= 5) != 0 {
		b = ao
		goto a
	}
	bF = 1
	bG = g + bF
	cW = 0
	*(*uint16)(unsafe.Add(a, uint32(h|bG&7<<(uint(bF)%32)))) = uint16(cW)
	ap = bG
j:
	bH = 0
	bI = base.B2i32(K == bH)
	if k < bH {
		l = j
		O = bI
		goto c
	}
	t = ap
	L = j
	N = bI
	aq = k
	goto i
k:
	bu = 4
	bv = bt + al<<(uint(bu)%32)
	bw = int32(*(*int8)(unsafe.Add(a, uint32(j)+2)))
	bx = bw - 48
	if 10 <= uint32(bx) {
		goto aI
	}
	bz = bx
aJ:
	bA = bv<<(uint(bu)%32) + bz
	bB = int32(*(*int8)(unsafe.Add(a, uint32(j)+3)))
	bC = bB - 48
	if 10 <= uint32(bC) {
		goto aK
	}
	bE = bC
aL:
	I = bA<<4 + bE
	J = 4
	goto d
aM:
	bt = bp - 87
	goto k
G:
	bk = base.I32_extend8_s(ak)
	bl = bk - 48
	if 10 <= uint32(bl) {
		goto aN
	}
	al = bl
aO:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(j)+1)))
	bo = bn - 48
	if uint32(bo) < 10 {
		bt = bo
		goto k
	}
	bp = bn | 32
	if uint32(bp-97) <= 5 {
		goto aM
	}
	I = al
	J = 1
	goto d
aN:
	bm = bk | 32
	if 5 < uint32(bm-97) {
		goto I
	}
	al = bm - 87
	goto aO
H:
	t = g
	L = br
	N = am
	aq = g
	goto i
aP:
	I = bA
	J = 3
	goto d
aQ:
	I = bv
	J = 2
	goto d
aI:
	by = bw | 32
	if 5 < uint32(by-97) {
		goto aQ
	}
	bz = by - 87
	goto aJ
aK:
	bD = bB | 32
	if 5 < uint32(bD-97) {
		goto aP
	}
	bE = bD - 87
	goto aL
aH:
	if 0 <= k {
		ap = g
		goto j
	}
	if g == 7 {
		ap = g
		goto j
	}
	n = 0
	goto b
aD:
	base.MemoryCopy(m, ar-t<<1+14, ar, bK)
	goto aE
aF:
	bN = bL
	goto aG
ai:
	b5 = as
	b6 = 1
	goto an
aj:
	at = P + b3*u
	goto ak
al:
	b4 = 3
	goto am
ao:
	cd = au
	ce = 1
	goto at
ap:
	av = R + cb*v
	goto aq
ar:
	cc = 3
	goto as
au:
	cl = aw
	cm = 1
	goto az
av:
	ax = T + cj*w
	goto aw
ax:
	ck = 3
	goto ay
aA:
	if co == 48 {
		b = f
		goto a
	}
	df = int32(*(*int8)(unsafe.Add(a, uint32(U)+3)))
	cq = 48
	V = df - cq
	x = 10
	cr = ay*x + cp - cq
	dg = base.B2i32(uint32(V) < uint32(x))
	if uint32(V) < uint32(x) {
		goto aR
	}
	az = cr
aS:
	if 255 < uint32(az) {
		b = f
		goto a
	}
	if uint32(V) < uint32(x) {
		goto aT
	}
	cs = 2
aU:
	ct = az
	cu = cs
	goto aB
aR:
	az = V + cr*x
	goto aS
aT:
	cs = 3
	goto aU
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
z:
	o = 16
	goto A
B:
	base.MemoryCopy(m, cv, c, o)
	goto C
}
func Fn7338(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, h, u, i, v, g, w, j, k, x, y, l, n, o, p int32
	var z, A, c, q, B, C, D, f, r, d, e, E, s, F int32
	t = m.G0
	b = t - 16
	m.G0 = b
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto e
	}
	g = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	k = 1
	x = Fn9548(m, g, b+12, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto g
	}
	l = k
	n = g
	o = 9
h:
	p = 0
	Fn9525(m, o, l, p, p, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	q = 0
	if 58 < uint32(c) {
		f = q
		goto d
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(288232575175098435))>>(uint(base.I64_extend_i32_u(c))%64)))&1 == 0 {
		f = q
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = c
	*(*int32)(unsafe.Add(a, _consts[53])) = 25665088
	B = 25665076
	C = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[54])))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, _consts[55])) = D
	f = B
d:
	if f == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	d = Fn27955(m, r)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(F)
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = A
	goto c
e:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = 0
		n = 0
		o = h
		goto h
	}
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	c = j
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, s, r, d)
	goto k
}
func Fn7436(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, j, y, k, l, z, A, c, B, C, D, E, n, o int32
	var p, q, d, r, F, s, t, G, H, e, f, g, h, I, J, u int32
	var K, L, N, i, O, P, Q, v int32
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto f
	}
	l = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto g
	}
h:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[39]))
	if o != 0 {
		goto i
	}
	p = 9
j:
	if o != 0 {
		goto k
	}
	q = 14
l:
	e = n
	f = p
	g = l
	h = q
c:
	Fn9525(m, f, e, 0, h, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	if u <= 0 {
		goto m
	}
	Fn9208(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn9236(m, r, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9211(m, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if i == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if Q&64 != 0 {
		goto o
	}
	v = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	goto b
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = J
	goto d
f:
	j = 2
	Fn9524(m, j, j)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = 0
		e = k
		f = 1
		g = 0
		h = k
		goto c
	}
a:
	return
e:
	d = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 4 {
		goto r
	}
	t = 2
	G = Fn9548(m, d, b+12, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto q
	}
	e = t
	f = 9
	g = d
	h = 0
	goto c
g:
	A = *(*int32)(unsafe.Add(a, _consts[56]))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == B {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[57]))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == D {
		goto e
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
i:
	p = n
	goto j
k:
	q = 0
	goto l
r:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	u = s
	goto d
m:
	Fn9533(m, 2, 9211844, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	v = 6
	goto p
}
func Fn7532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, B, b, e, o, C, p, f, D, E, q, r, F, g, G, s int32
	var t, u, v, w, H, c, h, I, J, x, K, L, y, z, A, i int32
	var j, k, l, N, d, O, P int32
	_ = O
	n = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e-4) <= 4294967292 {
		goto f
	}
	f = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	q = 1
	r = Fn9542(m, f, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r != 0 {
		g = r
		goto c
	}
	y = f
	z = q
	A = 4
h:
	i = 9
	j = y
	k = A
	l = z
d:
	Fn9525(m, i, l, 0, k, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 16
	O = Fn9096(m, d^1, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
f:
	o = 1
	Fn9524(m, o, 3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		p = 0
		i = o
		j = p
		k = p
		l = n
		goto d
	}
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = 1
	if e == s {
		d = s
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t == 3 {
		c = 1
		goto e
	}
	u = 2
	if t != u {
		goto j
	}
	c = 0
e:
	if e != 3 {
		d = c
		goto b
	}
	h = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		goto k
	}
	x = 3
	K = Fn9548(m, h, b+8, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		d = c
		goto b
	}
	y = h
	z = x
	A = 0
	goto h
g:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	g = E
	goto c
j:
	v = l0 - -64
	w = Fn9545(m, v, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if w != 2 {
		c = base.B2i32(w != 0)
		goto e
	}
	i = 9
	j = v
	k = 2
	l = u
	goto d
k:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	d = c
	goto b
}
func Fn7541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, i, j, B, C, D, d, k, l, E int64
	var F, b, e, G, c, H, n, o, p, q, I, r, s, t, f, J int32
	var u, v, w, x, K, L, N, y, z, O, A, P, Q int32
	var R float64
	g = 0
	F = m.G0
	b = F - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	e = b + 32
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[58]))
	n = Fn27713(m, H, 1, c+8)
	a = m.M
	if n != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	h = *(*int64)(unsafe.Add(a, uint32(c)+8))
	i = 1000000000
	j = base.I64_div_u_s(h, i)
	*(*int64)(unsafe.Add(a, uint32(e))) = j
	B = h - j*i
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(B)
f:
	m.G0 = c + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(o) {
		goto g
	}
	C = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	d = C + D*1000000000
	if o == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 3 {
		goto c
	}
	if r == 2 {
		goto b
	}
	s = 1
	t = l0 + 48
	f = Fn9545(m, t, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	if f != 2 {
		goto c
	}
	u = f
	v = s
	w = 9
	x = t
h:
	Fn9525(m, w, v, 0, u, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	m.G0 = b + 112
	return
e:
	*(*int32)(unsafe.Add(a, _consts[51])) = n
	goto f
b:
	A = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	k = 1000000000
	l = base.I64_div_u_s(d, k)
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(l)
	E = d - l*k
	*(*uint32)(unsafe.Add(a, uint32(b)+16)) = uint32(E)
	P = Fn11258(m, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	goto d
c:
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	L = Fn9111(m, b+32, 65, 8429339, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = b + 32
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(L+y))) = uint8(z)
	R = Fn11780(m, y, z)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l1))) = R
	goto d
g:
	p = 1
	q = 0
	Fn9524(m, q, p)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		u = 0
		v = q
		w = p
		x = 0
		goto h
	}
a:
	return
}
func Fn7664(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, y, b, n, z, o, A, e, B, p, q, C, D, g, r, E int32
	var h, F, i, j, k, l, G, H, I, c, s, t, u, v, w, J int32
	var K, L, N, O, d, P, x, Q int32
	f = 0
	y = m.G0
	b = y - 4112
	m.G0 = b
	n = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != n {
		goto d
	}
	e = l0 + 48
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B != 6 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	g = D
f:
	r = 16
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = g + r
	F = Fn27955(m, h)
	a = m.M
	if E == F {
		goto g
	}
	i = e
	j = 9
	k = r
	l = 1
c:
	Fn9525(m, j, l, 0, k, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 4112
	return
g:
	H = Fn8907(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto h
	}
	c = Fn27741(m, h, b+16, 4095)
	a = m.M
	if c == -1 {
		goto i
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(b+16+c))) = uint8(O)
	d = Fn9485(m, c&-8+24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	x = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(Q)
	goto b
d:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		i = f
		j = n
		k = f
		l = f
		goto c
	}
a:
	return
e:
	p = 1
	q = Fn9542(m, e, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if q != 0 {
		g = q
		goto f
	}
	i = e
	j = 9
	k = 16
	l = p
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	if t == 0 {
		goto l
	}
	v = t
m:
	if uint32(s) <= 76 {
		goto n
	}
	w = 0
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[60]))))
	K = *(*int32)(unsafe.Add(a, uint32(v)+20))
	L = Fn27816(m, J+24457136, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	u = 25709480
	*(*int32)(unsafe.Add(a, _consts[59])) = u
	v = u
	goto m
n:
	w = s
	goto o
j:
	base.MemoryCopy(m, x, b+16, c)
	goto k
}
func Fn7665(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, K, c, q, L, r, N, e, O, s, t, P, u, Q, f, v int32
	var w, R, j, k, l, n, S, d, x, T, y, b, U, z, g, o int32
	var A, B, V, p, C, W, D, X, h, Y, E, Z, aa, ab, ac, ad int32
	var ae, af, ag, F, G, H, I, J, ah, ai, aj, ak, al, am int32
	var an int64
	i = 0
	K = m.G0
	c = K - 160
	m.G0 = c
	base.MemoryFill(m, c+16, i, int32(144))
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if L != q {
		goto f
	}
	e = l0 + 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 6 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != 0 {
		f = u
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, 12))
	d = Q
	x = 0
h:
	if d == 0 {
		goto i
	}
	y = x + 16
	b = Fn9495(m, y, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = 0
	if d == z {
		goto b
	}
	g = b + d
	o = z
j:
	A = o + (g - 1)
	if uint32(A) < uint32(b) {
		goto k
	}
	B = o - 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if V == 47 {
		o = B
		goto j
	}
	p = B
l:
	C = p + (g - 1)
	if uint32(C) < uint32(b) {
		goto m
	}
	D = p - 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if X != 47 {
		p = D
		goto l
	}
	h = D
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+g))))
	if Y != 47 {
		goto o
	}
	E = h - 1
	if uint32(b) <= uint32(g+E) {
		h = E
		goto n
	}
	Z = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(Z)
b:
	ac = Fn8907(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto p
	}
	af = Fn12065(m, y, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto q
	}
	Fn9438(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(an)
c:
	m.G0 = c + 160
	return
d:
	Fn9525(m, k, j, 0, n, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
f:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		j = 0
		k = q
		l = i
		n = i
		goto d
	}
a:
	return
e:
	v = 16
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = Fn27955(m, f+v)
	a = m.M
	if w == R {
		d = w
		x = f
		goto h
	}
	j = 1
	k = 9
	l = e
	n = v
	goto d
g:
	s = 1
	t = Fn9542(m, e, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		f = t
		goto e
	}
	j = s
	k = 9
	l = e
	n = 16
	goto d
i:
	Fn9538(m, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto c
k:
	ab = 47
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ab)
	goto b
m:
	W = 46
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(W)
	goto b
o:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d+h+b+1))) = uint8(aa)
	goto b
p:
	Fn9438(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	G = *(*int32)(unsafe.Add(a, _consts[59]))
	if G == 0 {
		goto r
	}
	I = G
s:
	if uint32(F) <= 76 {
		goto t
	}
	J = 0
u:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[60]))))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aj = Fn27816(m, ah+24457136, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	Fn8924(m, 0, 2, 8580213, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto c
r:
	H = 25709480
	*(*int32)(unsafe.Add(a, _consts[59])) = H
	I = H
	goto s
t:
	J = F
	goto u
}
func Fn7799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, k, d, l, r, s, f, b, t, u, v, w, n, x, o int32
	var g, y, h, z, e, A, p, i, B, C, D, E, F, G, H, I int32
	var J, K, j int32
	q = m.G0
	c = q - 16
	m.G0 = c
	k = Fn11250(m, l1, 8664091, 12)
	a = m.M
	if k != 0 {
		goto c
	}
d:
	p = 0
	i = Fn11250(m, l1, 8524245, 7)
	a = m.M
	if i == p {
		j = p
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if B == 7 {
		goto e
	}
	Fn11871(m, 8600397, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	j = -1
b:
	m.G0 = c + 16
	return j
g:
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	Fn9532(m, 1, 8578875, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9438(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto f
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto h
	}
i:
	f = 0
	b = Fn9459(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn9626(m, k, f, f, f, b, c+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 25637016 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != 0 {
		goto n
	}
o:
	e = Fn327(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = 6337
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 6338
	goto d
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		goto p
	}
q:
	Fn9438(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto i
p:
	m.T0[l].(func(*base.Module, int32))(m, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto q
	}
a:
	return 0
j:
	n = Fn9469(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, n, o, int32(156))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	goto o
e:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = Fn7796(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
	goto b
}
func Fn7800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var r, b, k, c, d, s, l, t, n, e, u, f, o, v, g, w int32
	var x, h, y, z, i, A, B, j, C, D, p, E, q, F, G int32
	r = m.G0
	b = r - 96
	m.G0 = b
	k = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	if l3 != 0 {
		goto d
	}
	n = 1
e:
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if v&e == 0 {
		i = o
		goto b
	}
	g = Fn9469(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, g, x, int32(156))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if y&64 != 0 {
		i = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z + 1
	i = g
b:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	B = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = 0
	Fn10032(m, i, A, B, j, 6, b, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if D == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = E - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
d:
	c = Fn27955(m, l3)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if c != 0 {
		goto f
	}
g:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	n = 262
	goto e
a:
	return
f:
	base.MemoryCopy(m, l, l3, c)
	goto g
}
func Fn7998(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, d, v, e, w, f, g, h, x, i, j, k, l, y, z int32
	var A, n, B, o, c, C, D, E, F, G, H, I, p, J, K, q int32
	var L, r, N, O, P, Q, s, R, S, T, t, U, V, W int32
	_ = H
	u = m.G0
	b = u - 16
	m.G0 = b
	d = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != d {
		goto d
	}
	g = l0 + 48
	h = 9
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == h {
		goto e
	}
	i = 14
	j = h
	k = g
	l = 1
f:
	Fn9525(m, j, l, 0, i, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	n = Fn11502(m, z, 8867840, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto c
	}
	c = Fn9145(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[62]))
	E = Fn11500(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	G = *(*int32)(unsafe.Add(a, _consts[63]))
	H = Fn9569(m, l1, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9645(m, J, p, 8483852, 6, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L - 1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(r)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9652(m, N, r, 8998211, 4, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9649(m, R, s, 8685989, 7, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9649(m, U, t, 8737296, 10, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
d:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		f = 0
		i = f
		j = d
		k = 0
		l = f
		goto f
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn8113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, T, d, U, e, b, V, n, f, W, y, X, o, p, z, A int32
	var B, g, C, h, D, Y, q, Z, r, E, aa, i, c, ab, s, j int32
	var ac, F, ad, t, u, G, H, I, k, J, l, K, ae, v, af, L int32
	var ag, ah, w, N, ai, O, P, Q, aj, R, S, ak int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto i
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[64]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto j
	}
	r = b
k:
	E = 1
	if r == 0 {
		R = E
		S = e
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	O = E
	P = e
	Q = aa + 16
l:
	Fn9525(m, 3, O, Q, 0, P)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
i:
	Fn9524(m, 1, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
d:
	Fn9525(m, 9, R, 0, 18, S)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
e:
	N = 2
	if w == 0 {
		R = N
		S = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)+4))
	O = N
	P = i
	Q = ai + 16
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	w = ah
	goto e
f:
	Fn8114(m, l0, l1, q-8, L)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
n:
	i = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[65]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab != 8 {
		w = c
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		v = s
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j == c {
		v = s
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac&1 != 0 {
		goto o
	}
	I = j
p:
	k = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(k == c)
	if k == c {
		l = J
		goto b
	}
	if k != 0 {
		I = k
		goto p
	}
	l = J
b:
	K = l
q:
	if K == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ae
g:
	af = *(*int32)(unsafe.Add(a, uint32(v-8)))
	L = af
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		q = n
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if f == b {
		q = n
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto r
	}
	B = f
s:
	g = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(g == b)
	if g == b {
		h = C
		goto c
	}
	if g != 0 {
		B = g
		goto s
	}
	h = C
c:
	D = h
t:
	if D == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	q = Y
h:
	if x != 1 {
		goto n
	}
	L = 2
	goto f
u:
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	r = Z
	goto k
r:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+288))
	o = X
	p = y - 1
w:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = base.B2i32(z == b)
	if z == b {
		h = A
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto w
	}
	h = A
	goto c
v:
	D = 0
	goto t
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if F == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+288))
	t = ad
	u = F - 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = base.B2i32(G == c)
	if G == c {
		l = H
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto y
	}
	l = H
	goto b
x:
	K = 0
	goto q
}
func Fn8127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, T, d, U, e, b, V, n, f, W, y, X, o, p, z, A int32
	var B, g, C, h, D, Y, q, Z, r, E, aa, i, c, ab, s, j int32
	var ac, F, ad, t, u, G, H, I, k, J, l, K, ae, v, af, L int32
	var ag, ah, w, N, ai, O, P, Q, aj, R, S, ak int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(x-3) <= 4294967293 {
		goto i
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto j
	}
	r = b
k:
	E = 1
	if r == 0 {
		R = E
		S = e
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(r)+4))
	O = E
	P = e
	Q = aa + 16
l:
	Fn9525(m, 3, O, Q, 0, P)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
i:
	Fn9524(m, 1, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
d:
	Fn9525(m, 9, R, 0, 18, S)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	return
e:
	N = 2
	if w == 0 {
		R = N
		S = i
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)+4))
	O = N
	P = i
	Q = ai + 16
	goto l
m:
	ah = *(*int32)(unsafe.Add(a, _consts[65]))
	w = ah
	goto e
f:
	Fn8114(m, l0, l1, q-8, L)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
n:
	i = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[65]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab != 8 {
		w = c
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		v = s
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if j == c {
		v = s
		goto g
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ac&1 != 0 {
		goto o
	}
	I = j
p:
	k = *(*int32)(unsafe.Add(a, uint32(I)+8))
	J = base.B2i32(k == c)
	if k == c {
		l = J
		goto b
	}
	if k != 0 {
		I = k
		goto p
	}
	l = J
b:
	K = l
q:
	if K == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	v = ae
g:
	af = *(*int32)(unsafe.Add(a, uint32(v-8)))
	L = af
	goto f
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		q = n
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if f == b {
		q = n
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto r
	}
	B = f
s:
	g = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(g == b)
	if g == b {
		h = C
		goto c
	}
	if g != 0 {
		B = g
		goto s
	}
	h = C
c:
	D = h
t:
	if D == 0 {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	q = Y
h:
	if x != 1 {
		goto n
	}
	L = 2
	goto f
u:
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	r = Z
	goto k
r:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+288))
	o = X
	p = y - 1
w:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	A = base.B2i32(z == b)
	if z == b {
		h = A
		goto c
	}
	if p != 0 {
		o = o + 4
		p = p - 1
		goto w
	}
	h = A
	goto c
v:
	D = 0
	goto t
o:
	F = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if F == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+288))
	t = ad
	u = F - 1
y:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	H = base.B2i32(G == c)
	if G == c {
		l = H
		goto b
	}
	if u != 0 {
		t = t + 4
		u = u - 1
		goto y
	}
	l = H
	goto b
x:
	K = 0
	goto q
}
func Fn8180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, d, x, n, y, z, o, e, A, B, C, D, E, F, G, H int32
	var p, i, b, q, f, g, h, I, j, r, c, k, s, t, u, J int32
	var v, l int32
	w = m.G0
	d = w - 16
	m.G0 = d
	if l1 != 0 {
		goto f
	}
	i = l0
g:
	b = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if b == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if q == 0 {
		goto b
	}
	f = q - b
	switch f {
	case 0:
		goto b
	case 1:
		c = f
		k = b
		goto c
	default:
	}
	g = f
	h = b
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I != 48 {
		goto i
	}
	j = 1
	r = g - j
	if uint32(j) < uint32(r) {
		g = r
		h = h + j
		goto h
	}
	c = 1
	k = f + b - 1
c:
	if c != 0 {
		goto j
	}
k:
	s = d + 4
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(s+c))) = uint8(t)
	u = Fn27939(m, s, t, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	v = u | u>>31
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
m:
	l = 0
d:
	m.G0 = d + 16
	return l
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+172)))
	if x == 0 {
		goto n
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if H != 0 {
		goto p
	}
	p = 0
q:
	i = l0 + p
	goto g
n:
	n = l0 + 168
	Fn8253(m, l0, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if z == 0 {
		goto e
	}
	o = -1
	e = l0 + 84
	A = Fn8239(m, e, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		l = o
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	D = Fn8257(m, e, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	Fn8267(m, e, 23095016)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		base.MemoryFill(m, e, int32(0), int32(84))
		l = o
		goto d
	}
a:
	return 0
e:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+172)) = uint8(G)
	goto o
p:
	p = 84
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	goto m
i:
	if 11 < uint32(g) {
		v = -1
		goto l
	}
	c = g
	k = h
	goto c
j:
	base.MemoryCopy(m, d+4, k, c)
	goto k
}
func Fn8251(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, d, p, q, r, e, s, t, c, u, v, w, f, b int32
	var g, h, x, y, z, A, B, i, C, D, E, j, F, G, H int32
	var k int64
	if l1&1 != 0 {
		goto d
	}
e:
	if l1&2 != 0 {
		goto f
	}
g:
	if l1&4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e != 0 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if u != c {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
b:
	if l1&8 != 0 {
		goto k
	}
l:
	if l1&16 != 0 {
		goto m
	}
n:
	if l1&32 != 0 {
		goto o
	}
p:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[n].(func(*base.Module, int32, int32))(m, l2, l)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto e
	}
a:
	return
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != p {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto g
q:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[q].(func(*base.Module, int32, int32))(m, l2, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto r
h:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[s].(func(*base.Module, int32, int32))(m, l2, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[v].(func(*base.Module, int32, int32))(m, l2, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto j
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f != 0 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto l
s:
	b = f
u:
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(h) < uint32(x) {
		goto v
	}
w:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[A].(func(*base.Module, int32, int32))(m, l2, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g != 0 {
		b = g
		goto u
	}
	goto t
v:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[y].(func(*base.Module, int32, int32))(m, l2, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto w
m:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i != C {
		goto x
	}
y:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	goto n
x:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[D].(func(*base.Module, int32, int32))(m, l2, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto y
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if j != F {
		goto z
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = 0
	goto p
z:
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.T0[G].(func(*base.Module, int32, int32))(m, l2, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8311(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, g, v, w, h, x, y, i, j, z, A, k, B, C int32
	var l, n, o, D, c, E, F, d, G, H, e, I, J, f, K, L int32
	var p, N, q, O, P, Q, r, R, s, S, T int32
	t = m.G0
	b = t - 48
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	g = 2
	if l1 != 0 {
		goto e
	}
	j = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l2 != 0 {
		goto g
	}
	n = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if D&4 == 0 {
		e = o
		goto c
	}
	c = Fn9469(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	base.MemoryCopy(m, c, F, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		e = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	e = c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	f = 0
	Fn10032(m, e, I, J, f, 3, b, f, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if L == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if Q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	v = Fn27955(m, l1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn8306(m, l1, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if y&64 != 0 {
		goto i
	}
	i = 262
j:
	j = i
	goto f
a:
	return
i:
	i = 6
	goto j
g:
	z = Fn27955(m, l2)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn8306(m, l2, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if C&64 != 0 {
		goto k
	}
	l = 262
l:
	n = l
	goto h
k:
	l = 6
	goto l
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, g, v, w, h, x, y, i, j, z, A, k, B, C int32
	var l, n, o, D, c, E, F, d, G, H, e, I, J, f, K, L int32
	var p, N, q, O, P, Q, r, R, s, S, T int32
	t = m.G0
	b = t - 48
	m.G0 = b
	if l0 == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 280
	g = 2
	if l1 != 0 {
		goto e
	}
	j = g
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l2 != 0 {
		goto g
	}
	n = g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if D&4 == 0 {
		e = o
		goto c
	}
	c = Fn9469(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	base.MemoryCopy(m, c, F, int32(156))
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		e = c
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	e = c
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	f = 0
	Fn10032(m, e, I, J, f, 3, b, f, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if L == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	q = N - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if Q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	v = Fn27955(m, l1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn8306(m, l1, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if y&64 != 0 {
		goto i
	}
	i = 262
j:
	j = i
	goto f
a:
	return
i:
	i = 6
	goto j
g:
	z = Fn27955(m, l2)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn8306(m, l2, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if C&64 != 0 {
		goto k
	}
	l = 262
l:
	n = l
	goto h
k:
	l = 6
	goto l
}
func Fn9166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, e, f, l, n, o, p, q, g, h, r, s, t, c, i int32
	var u, v, j, k, w, x, y int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l2 {
	case 0:
		if l1 < 0 {
			h = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			return h
		}
		*(*int32)(unsafe.Add(a, uint32(l3))) = l1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		s = r & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(s)
		return 0
	case 1:
		if l1 < 0 {
			d = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if uint32(d) < uint32(0-l1) {
				e = -1
				*(*int32)(unsafe.Add(a, uint32(l3))) = e
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
				return e
			}
			f = l1 + d
			*(*int32)(unsafe.Add(a, uint32(l3))) = f
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
			l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
			n = l & 65015
			*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(n)
			return 0
		}
		o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		p = o & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(p)
		q = *(*int32)(unsafe.Add(a, uint32(b)+4))
		g = q + l1
		*(*int32)(unsafe.Add(a, uint32(l3))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
		return 0
	case 2:
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		c = *(*int32)(unsafe.Add(a, uint32(t)+12))
		if 0 < l1 {
			i = l1 + c
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
			u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
			v = u & 65015
			*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(v)
			return 0
		}
		if uint32(c) < uint32(0-l1) {
			j = -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = j
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			return j
		}
		k = l1 + c
		*(*int32)(unsafe.Add(a, uint32(l3))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
		x = w & 65015
		*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(x)
		return 0
	default:
		y = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l3))) = y
		return -1
	}
}
func Fn9227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, f, s, p, h, c, i, q, j, t, u, b, k, v, w, g int32
	var l, d, r, n, x, y, e, z int32
	o = 0
	f = Fn9488(m, l1, 2, 24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	h = f + 16
	if l1 == p {
		e = h
		goto a
	}
	if l1 != 1 {
		goto e
	}
	d = h
	r = o
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r))))
	if n != 0 {
		goto g
	}
	y = 12380
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(y)
	e = d + 2
a:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e - h
	return f
d:
	return 0
e:
	c = h
	i = o
h:
	q = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j != 92 {
		goto i
	}
	u = 23644
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(u)
	b = c + 2
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	if k != 0 {
		goto j
	}
	w = 12380
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(w)
	g = b + 2
c:
	l = i + 2
	if l1&-2 != l {
		c = g
		i = l
		goto h
	}
	if l1&1 == 0 {
		e = g
		goto a
	}
	d = g
	r = l
	goto f
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(j)
	b = c + 1
	goto b
i:
	if j != 0 {
		goto k
	}
	t = 12380
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(t)
	b = c + 2
	goto b
l:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	g = b + 1
	goto c
j:
	if k != 92 {
		goto l
	}
	v = 23644
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(v)
	g = b + 2
	goto c
m:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	e = d + 1
	goto a
g:
	if n != 92 {
		goto m
	}
	x = 23644
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(x)
	e = d + 2
	goto a
}
func Fn9817(m *base.Module, l0 int32) int32 {
	return l0 + 48
}
func Fn10196(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, d, o, p, q, b, h, r, s, i, j, k, t, u, v int32
	var w, x, y, z, A, B, C, D, c, E, F, e int32
	var f, G, l float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d == 3 {
		goto g
	}
	if uint32(d) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = g
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	b = B + 8
	goto i
d:
	return e + 28
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 2
	e = l1
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = F
	goto d
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 3
	if d != 0 {
		e = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
f:
	return 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = c
	goto e
b:
	c = 3
	goto c
a:
	c = 2
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
j:
	switch h - 3 {
	case 0:
		goto a
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
	case 5:
		goto o
	case 6:
		goto p
	default:
		goto b
	}
	goto k
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 3283 {
		goto a
	}
	x = Fn11660(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	if x == 0 {
		goto b
	}
	goto a
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 3
	if j == 0 {
		c = k
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if t != 48 {
		goto a
	}
	c = k
	goto c
m:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto q
	}
	l = f
r:
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		goto a
	}
	goto b
q:
	Fn11636(m, 18)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	l = G
	goto r
}
func Fn10280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, u, b, v, w, f, c, x, y, h, z, A, B, i, C, D int32
	var E, F, o, G, j, H, e, p, q, r, g, k, s, I, l, J int32
	var d, K, t, L, N, O, P int32
	n = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = l0 + w
	c = l0 + v
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if x == n {
		e = c
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y == 10 {
		goto d
	}
	j = c
e:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H
	e = j
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	g = p
	k = r
	s = q
f:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	if k&65280 != 0 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	t = K - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if N&-1008 != 0 {
		goto a
	}
	Fn11207(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return P + 28
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if z != 0 {
		goto j
	}
	o = h + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if G == 0 {
		e = o
		goto b
	}
	j = o
	goto e
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = Fn10099(m, c, f, 2, int32(uint32(B)>>31), b+12)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = *(*int32)(unsafe.Add(a, uint32(i)+4))
		E = *(*int32)(unsafe.Add(a, uint32(i)+8))
		F = *(*int32)(unsafe.Add(a, uint32(i)))
		g = F
		k = E
		s = D
		goto f
	}
c:
	return 0
g:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
	goto h
i:
	Fn11795(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn10366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, f, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, d, g, F, e, G, H, I int32
	var J, h, K, L, N int32
	_ = B
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, 0, l2, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[39]))
	if o != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[67])))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, c, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto f
	}
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if D == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	d = l5 + E
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if g&65280 == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
c:
	if b+16 == c {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = J - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L&-1008 != 0 {
		goto b
	}
	Fn11207(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f == 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r&-1008 != 0 {
		goto d
	}
	Fn11207(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+27)))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(l5+u)+8)) = 0
	goto b
k:
	Fn11591(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto d
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
h:
	Fn11796(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	Fn11591(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, q, e, r, s, b, c, t, u, v, f, w, g, x, y, z int32
	var A, h, B, i, C, D, j, k, E, F, G, l, n, H, o, I int32
	var J, d int32
	_, _ = C, F
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
	Fn10091(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 25636024
f:
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto g
	}
	b = l3
h:
	c = Fn11676(m, e, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
	if u&6 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if v == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	if z != 0 {
		goto i
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h != 18 {
		goto j
	}
	if c == 0 {
		goto k
	}
	C = 25491588
	D = *(*int32)(unsafe.Add(a, _consts[68]))
	j = D - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto l
	}
m:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if E == 1 {
		o = k
		goto c
	}
	d = k
d:
	return d
e:
	e = l2
	goto f
a:
	return 0
g:
	Fn10093(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 25636024
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A
c:
	I = Fn10119(m, l0, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	goto d
n:
	if c != 0 {
		goto o
	}
	F = 25491588
	G = *(*int32)(unsafe.Add(a, _consts[68]))
	l = G - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto p
	}
q:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if H != 1 {
		d = n
		goto d
	}
	o = n
	goto c
j:
	if h == 34 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto r
	}
	i = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = i
	return l1 + 28
r:
	i = 2
	goto s
k:
	return l1 + 56
l:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
o:
	return l1 + 56
p:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto q
}
func Fn10455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, d, o, p, q, b, h, r, s, i, j, k, t, u, v int32
	var w, x, y, z, A, B, C, D, c, E, F, e int32
	var f, G, l float64
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + n
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d == 3 {
		goto g
	}
	if uint32(d) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = g
i:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	b = B + 8
	goto i
d:
	return e + 28
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+o)+8)) = 3
	e = l1
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = F
	goto d
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+p)+8)) = 2
	if d != 0 {
		e = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto e
	}
f:
	return 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = c
	goto e
b:
	c = 2
	goto c
a:
	c = 3
	goto c
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if D == 0 {
		goto b
	}
	goto a
j:
	switch h - 3 {
	case 0:
		goto a
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
	case 5:
		goto o
	case 6:
		goto p
	default:
		goto b
	}
	goto k
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		goto b
	}
	goto a
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+72))
	if w == 3283 {
		goto a
	}
	x = Fn11660(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto f
	}
	if x == 0 {
		goto b
	}
	goto a
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if 1 < uint32(j) {
		goto a
	}
	k = 2
	if j == 0 {
		c = k
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if t != 48 {
		goto a
	}
	c = k
	goto c
m:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto q
	}
	l = f
r:
	if base.F64_eq(l, float64(0)) != 0 {
		goto b
	}
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != 0 {
		goto a
	}
	goto b
q:
	Fn11636(m, 18)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)))
	l = G
	goto r
}
func Fn10499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, i, q, d, r, s, t, u, j, v, w, c, x, y, k int32
	var f, z, A, l, n, B, g, o, C, e, D, h int32
	var E, F int64
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = i + q
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if int32(uint32(s)>>(uint(t<<1+6)%32))&3 != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f == 0 {
		goto e
	}
	if f&65280 == 0 {
		e = b
		goto a
	}
	if f&255 == 10 {
		goto f
	}
	g = b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
	e = g
a:
	F = *(*int64)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	h = l1
b:
	return h + 28
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch u {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
j:
	c = Fn9460(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	k = c
k:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	h = l1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto j
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	k = w
	goto k
c:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10091(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = A
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if B == 0 {
		e = n
		goto a
	}
	g = n
	goto g
}
func Fn10507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, Y, Z, A, B, C, d, o, D, aa, E, p, F, g, h, ab int32
	var G, ac, ad, H, q, I, r, i, J, e, s, K, ae, L, t, N int32
	var j, k, af, O, ag, ah, P, u, Q, v, l, ai, aj, R, f, ak int32
	var w, al, am, S, an, ao, ap, c, n, aq, T, ar, as, U, V, W int32
	var x, at, y, au, av, b, X, aw int32
	z = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = *(*int32)(unsafe.Add(a, uint32(Y+Z)))
	if A == z {
		goto j
	}
	c = A
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	T = n + aq + 3
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ar != 1 {
		goto l
	}
	W = T
m:
	x = W << 4
	at = *(*int32)(unsafe.Add(a, _consts[70]))
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(at-y) < uint32(x) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = y + x
	b = y
	X = z
o:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	return l1 + 28
j:
	B = *(*int32)(unsafe.Add(a, _consts[72]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(C)+16))
	o = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(B)+12))
	E = *(*int32)(unsafe.Add(a, uint32(o+(D|aa)<<2)))
	if E == -1 {
		goto p
	}
	p = E + o
	F = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if F == d {
		r = p
		goto d
	}
	g = p
	h = F
q:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ab != D {
		goto a
	}
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if G != ac {
		goto a
	}
	ad = Fn27942(m, h+16, d+16, G)
	a = m.M
	if ad == 0 {
		r = g
		goto d
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto r
	}
	q = H + o
	I = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if I != d {
		g = q
		h = I
		goto q
	}
	r = q
d:
	i = r
e:
	if i != 0 {
		R = i
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[72]))
	e = *(*int32)(unsafe.Add(a, uint32(C)+32))
	s = *(*int32)(unsafe.Add(a, uint32(J)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = *(*int32)(unsafe.Add(a, uint32(s+(K|ae)<<2)))
	if L == -1 {
		goto s
	}
	t = L + s
	N = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if N == e {
		v = t
		goto g
	}
	j = t
	k = N
t:
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if af != K {
		goto b
	}
	if k == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if O != ag {
		goto b
	}
	ah = Fn27942(m, k+16, e+16, O)
	a = m.M
	if ah == 0 {
		v = j
		goto g
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if P == -1 {
		goto u
	}
	u = P + s
	Q = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Q != e {
		j = u
		k = Q
		goto t
	}
	v = u
g:
	l = v
h:
	if l != 0 {
		R = l
		goto f
	}
	ai = Fn10477(m, l0, l1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	return ai
f:
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ak != 2 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if w&1 != 0 {
		goto v
	}
	S = w
w:
	if S != 0 {
		goto i
	}
	Fn10109(m, f)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto c
	}
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(ao+ap))) = f
	c = f
	goto k
p:
	i = 0
	goto e
r:
	i = 0
	goto e
s:
	l = 0
	goto h
u:
	l = 0
	goto h
c:
	return 0
v:
	al = *(*int32)(unsafe.Add(a, _consts[48]))
	am = *(*int32)(unsafe.Add(a, uint32(al+w)))
	S = am
	goto w
l:
	as = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(U) < uint32(n) {
		goto x
	}
	V = n
y:
	W = as + T - V
	goto m
x:
	V = U
	goto y
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	au = Fn10053(m, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	b = au
	X = 262144
	goto o
}
func Fn10559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, z, c, i, j, A, d, k, l, n, B, o, e, C int32
	var D, f, E, b, p, q, F, G, H, I, J, r, K, L, g, N int32
	var s, O, t, P, Q, R, h, S, u, T, v, U, V, W, X int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if i == 12 {
		goto f
	}
	d = c
	k = i
g:
	l = k & 255
	if l != 8 {
		goto h
	}
	o = d
i:
	e = l0 + y
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if C == 6 {
		goto j
	}
	f = Fn11641(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if f == 0 {
		goto a
	}
	b = f
	p = f
k:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+44))
	m.T0[G].(func(*base.Module, int32, int32, int32))(m, q, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	r = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if N == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if S == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	v = T - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = m.G0
	m.G0 = X + 32
	return W + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	d = j
	k = A
	goto g
h:
	if l != 10 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if B != 8 {
		goto a
	}
	o = n + 8
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	p = D
	goto k
b:
	return 0
}
func Fn10817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, q, r, s, b, i, t, c, j, k, e, l, u, n, v int32
	var w, x, y, o, z, d, A, B, g, C, p, D, E int32
	var F int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + h
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch q {
	case 0:
		goto e
	default:
		b = f
	case 10:
		goto f
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = i + t
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = j - 1
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) <= uint32(k) {
		goto g
	}
	n = k
h:
	v = *(*int32)(unsafe.Add(a, uint32(e)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+n*20)+11)))
	if w&2 == 0 {
		goto b
	}
	Fn10085(m, e, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if y != 0 {
		goto i
	}
j:
	d = Fn9460(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 28
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	b = s + 8
	goto a
e:
	Fn10097(m, h, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		b = 25636024
		goto a
	}
c:
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if p&65280 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D + 1
	goto d
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if u&64 == 0 {
		goto b
	}
	n = l
	goto h
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	goto j
}
func Fn10861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, i, w, d, j, k, x, b, l, n, o, y, p, e, q int32
	var z, A, f, B, C, c, D, E, F, g, G, H, r, I, J, K int32
	var L, h, N, s, O, t, P, Q, R, S int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + w
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if j == 12 {
		goto f
	}
	b = d
	l = j
g:
	n = l & 255
	if n != 8 {
		goto h
	}
	p = b
i:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = z + A
	B = *(*int32)(unsafe.Add(a, uint32(e)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	c = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, q, 2, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn10862(m, e, q, f, l1, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + L
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if N == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	t = O - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = m.G0
	m.G0 = S + 32
	return R + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10314(m, b, i, l1, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	b = k
	l = x
	goto g
h:
	if n != 10 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if y != 8 {
		goto d
	}
	p = o + 8
	goto i
a:
	return 0
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if E == 15 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if H&33554431 != 0 {
		goto m
	}
	r = 0
n:
	Fn10428(m, c, r, l1, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 1
	goto b
l:
	Fn10428(m, c, 0, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
m:
	r = g
	goto n
}
func Fn10866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, q, b, e, r, f, s, t, g, u, v, c, h, w, x, d int32
	var y, z, A, i, B, C, l, D, E, F, G, n, H, I, j, J int32
	var o, K, p, L, N, O int32
	k = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if s == 6 {
		goto f
	}
	g = Fn11641(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g != 0 {
		c = g
		h = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+v)+8)) = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if J == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	p = K - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return O + 28
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	d = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	Fn10862(m, e, h, b, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if F&64 != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	n = G - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	c = k
	h = t
	goto d
a:
	return 0
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 15 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if C&33554431 != 0 {
		goto j
	}
	l = 0
k:
	Fn10428(m, d, l, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = 1
	goto c
i:
	Fn10428(m, d, 0, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
j:
	l = i
	goto k
}
func Fn10884(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, t, k, b, c, h, l, u, n, i, v, o, w, d, x, y int32
	var p, j, z, A, q, B, C, D, e, E, F, G, H, r, s, I int32
	var J, f, K, L, N int32
	_ = L
	g = 0
	t = m.G0
	k = 16
	b = t - k
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if l == 8 {
		goto d
	}
	n = h
e:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == -1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = v + c
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	if w != i {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	p = l0 + x
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(p))) = d
b:
	m.G0 = b + 16
	return l1 + 28
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	n = u + 16
	goto e
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(j)+128))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(z+A<<2)))
	if l != 8 {
		e = g
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	if B&16 != 0 {
		e = g
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if C&16 != 0 {
		e = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	e = D
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn9827(m, l0+E, q, F, i, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
	if c == -1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = H + c
	s = r + 4
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0+J)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
	L = Fn11746(m, 25637444, b+12)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto b
	}
f:
	return 0
}
func Fn10905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, d, l, n, c, o, e, p, g, h, q, r, s, t, i int32
	var f, u, v, b int32
	if l0&65536 != 0 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[73])))
		d = k
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[73])))
		c = n + d*5
	} else {
		c = d
	}
	if uint32(l0) < 262144 {
		b = c
	} else {
		if l0&524288 != 0 {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
			e = c<<1 | base.B2i32(o != 0)
			p = *(*int32)(unsafe.Add(a, _consts[74]))
			if p != -1 {
				g = e + 2
			} else {
				g = e
			}
			if int32(uint32(l0&33554432)>>25) != 0 {
				h = g
			} else {
				h = e
			}
			b = h
		} else {
			if l0&1048576 != 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				b = c<<1 | base.B2i32(uint32(q) < 13)
			} else {
				if l0&262144 != 0 {
					r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
					s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[73])))
					b = s + c*5
				} else {
					if l0&16777216 != 0 {
						t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
						i = 1
						b = t&i | c<<(uint(i)%32)
					} else {
						if l0&2097152 != 0 {
							f = c * 3
							u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
							switch u - 18 {
							case 0:
								b = f + 1
							default:
								b = f
							case 16:
								b = f + 2
							}
						} else {
							if l0&33554432 == 0 {
								b = c
							} else {
								v = *(*int32)(unsafe.Add(a, _consts[74]))
								b = c<<1 | base.B2i32(v != -1)
							}
						}
					}
				}
			}
		}
	}
	return b + l0&65535
}
func Fn10931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, q, r, s, t, u, v, w, x, g, y, h, i, j, z int32
	var A, d, k, B, c, e, C, f, D, E, l, n, F, G, H, o int32
	var I int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if p&2 != 0 {
		goto c
	}
	Fn11796(m, b+56)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if v&16 != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + h
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if j == 0 {
		goto f
	}
	d = i
	k = j
g:
	if k&255 == 10 {
		goto h
	}
	c = d
i:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto j
	}
	l = f
k:
	if l&255 != 4 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n <= F {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	q = Fn10924(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
d:
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	Fn10097(m, h, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	d = 25636024
	k = A
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	c = B + 8
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	l = E
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1
	goto m
}
func Fn11021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, t, b, f, g, h, u, i, v, j, w, x, y, c, z int32
	var A, k, B, l, C, D, n, o, E, F, G, p, q, H, r, I int32
	var J, d int32
	_, _ = C, F
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + t
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if f == 7 {
		j = b
		goto b
	}
	if f == 10 {
		goto e
	}
	i = b
f:
	Fn11013(m, i, e, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
g:
	z = *(*int32)(unsafe.Add(a, _consts[39]))
	if z != 0 {
		goto h
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	C = 25491588
	D = *(*int32)(unsafe.Add(a, _consts[68]))
	n = D - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto k
	}
l:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if E == 1 {
		r = o
		goto c
	}
	d = o
d:
	return d
b:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = Fn11012(m, w, e, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = x
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = g + 8
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if u == 7 {
		j = h
		goto b
	}
	i = h
	goto f
a:
	return 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	return A
c:
	I = Fn10119(m, l0, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	goto d
m:
	if c == 0 {
		goto n
	}
	F = 25491588
	G = *(*int32)(unsafe.Add(a, _consts[68]))
	p = G - 1
	*(*int32)(unsafe.Add(a, _consts[68])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto o
	}
p:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if H != 1 {
		d = q
		goto d
	}
	r = q
	goto c
i:
	if k == 34 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto q
	}
	l = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = l
	return l1 + 28
q:
	l = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[68])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, e, C, f, l, n, o, D, i, E, b, c, F, G, H, p int32
	var I, q, J, r, s, g, K, L, t, j, d, u, v, w, N, k int32
	var x, O, h, P, y, Q, z, R, S, T, U, V, A int32
	var W int64
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 7 {
		goto f
	}
	i = f
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if E != 4 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(J|b)<<2)))
	if r != -1 {
		goto j
	}
k:
	j = 0
l:
	if j == 0 {
		goto a
	}
	d = j
m:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u&65280 == 0 {
		h = d
		goto d
	}
	if u&255 == 10 {
		goto n
	}
	k = d
o:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	h = k
d:
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(y))) = W
	A = l1
p:
	return A + 28
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = V
	goto p
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+T)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10080(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10579(m, i, e, 14, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10583(m, z, e, l1, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto b
f:
	if l != 10 {
		z = f
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	o = n + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if D != 7 {
		z = o
		goto e
	}
	i = o
	goto g
i:
	G = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(G) <= uint32(b) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p = H + b<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if I != 0 {
		d = p
		goto m
	}
	goto a
j:
	s = r
q:
	g = s + q
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K != b {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if L == 0 {
		j = g
		goto l
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t != -1 {
		s = t
		goto q
	}
	goto k
n:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = v + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if N == 0 {
		h = w
		goto d
	}
	k = w
	goto o
c:
	return 0
}
func Fn11173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, b, h, p, i, f, q, r, j, s, t, u, v, w, x int32
	var y, k, z, A, B, C, D, E, F, d int32
	var e, l, g, n float64
	o = m.G0
	c = o - 16
	m.G0 = c
	b = l0
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	b = E + 8
	goto f
a:
	m.G0 = c + 16
	return d
h:
	Fn10092(m, b, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = 0
	goto a
g:
	switch h {
	case 0:
		goto i
	case 1, 2, 3:
		goto c
	case 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	default:
	}
	goto h
c:
	Fn11863(m, 2, 8915913, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = Fn11633(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = C
	goto a
i:
	Fn10093(m, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto c
k:
	k = 0
	Fn11863(m, 2, 8915913, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		d = k
		goto a
	}
	if base.F64_lt(e, float64(-2.147483648e+09))|base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto m
	}
	d = base.I32_trunc_sat_f64_s(e)
	goto a
l:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+11)) = uint8(i)
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < q {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = 0
	s = Fn11629(m, f+16, r, c+12, j, 1, j, c+11)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != 4 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	if u != 1 {
		goto e
	}
	if l1 == 5 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn11863(m, 2, 9283110, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = x
	goto a
j:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = p
	goto a
d:
	Fn10092(m, b, l1)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = i
		goto a
	}
b:
	return 0
m:
	l = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), l)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto n
	}
	n = g
o:
	d = base.I32_trunc_sat_f64_u(n)
	goto a
n:
	n = base.F64_add(base.F64_ceil(g), l)
	goto o
}
func Fn11329(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, y, r, g, z, h, i, A, s, j, B, k, l, C, t int32
	var c, u, v, D, E, n, o, F, w, p, q, G, x, e, f int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(b, uint32(l1)))
	y = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = y & 4
	if r != 0 {
		goto d
	}
	j = -1
	if uint32(a) <= uint32(d) {
		f = j
		goto a
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = d
	l = B + d*24 + 8
e:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if C != 0 {
		c = k
		u = j
		goto c
	}
	t = k + 1
	if a != t {
		k = t
		l = l + 24
		goto e
	}
	f = j
a:
	return f
c:
	if uint32(a) <= uint32(c) {
		f = u
		goto a
	}
	v = a - 1
	if r != 0 {
		goto f
	}
	if c == v {
		e = a
		goto b
	}
	E = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	p = E + c*24 + 32
	q = c + 1
g:
	G = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if G == 0 {
		goto h
	}
	e = q
b:
	*(*int32)(unsafe.Add(b, uint32(l1))) = e
	f = 0
	goto a
d:
	g = -1
	if uint32(a) <= uint32(d) {
		f = g
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	h = d
	i = z + d<<4 + 8
i:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if A != 0 {
		c = h
		u = g
		goto c
	}
	s = h + 1
	if a != s {
		h = s
		i = i + 16
		goto i
	}
	f = g
	goto a
j:
	n = D + c<<4 + 24
	o = c + 1
k:
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F == 0 {
		goto l
	}
	e = o
	goto b
f:
	if c == v {
		e = a
		goto b
	}
	D = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	goto j
l:
	w = o + 1
	if w != a {
		n = n + 16
		o = w
		goto k
	}
	e = a
	goto b
h:
	x = q + 1
	if x != a {
		p = p + 24
		q = x
		goto g
	}
	e = a
	goto b
}
func Fn11696(m *base.Module) {
	a := m.M
	var d, e, f, j, g, h, i, b, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w int32
	d = *(*int32)(unsafe.Add(a, _consts[59]))
	if d != 0 {
		goto f
	}
	e = 25709480
	*(*int32)(unsafe.Add(a, _consts[59])) = e
	f = e
g:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j != 0 {
		goto h
	}
	v = 0
	*(*uint8)(unsafe.Add(a, _consts[76])) = uint8(v)
b:
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[77])) = uint8(w)
a:
	return
f:
	f = d
	goto g
h:
	g = *(*int32)(unsafe.Add(a, _consts[59]))
	if g != 0 {
		goto i
	}
	h = 25709480
	*(*int32)(unsafe.Add(a, _consts[59])) = h
	i = h
j:
	b = Fn27814(m, 14, i)
	a = m.M
	k = 1
	*(*uint16)(unsafe.Add(a, _consts[76])) = uint16(k)
	if b == 0 {
		goto a
	}
	c = Fn27955(m, b)
	a = m.M
	if b == 9163696 {
		goto b
	}
	if c == 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l&223 != 85 {
		goto d
	}
	if c == 1 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if n&223 != 84 {
		goto d
	}
	if c == 2 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if o&223 != 70 {
		goto d
	}
	if c == 3 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if p != 45 {
		goto d
	}
	if c == 4 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q != 56 {
		goto d
	}
c:
	if c == 5 {
		goto b
	}
	if b != 9160702 {
		goto e
	}
	goto b
i:
	i = g
	goto j
e:
	if c == 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r&223 != 85 {
		goto a
	}
	if c == 1 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s&223 != 84 {
		goto a
	}
	if c == 2 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if t&223 != 70 {
		goto a
	}
	if c == 3 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if u != 56 {
		goto a
	}
	if c == 4 {
		goto b
	}
	goto a
d:
	if b == 9160702 {
		goto b
	}
	goto e
	goto e
}
func Fn11702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, j, f, n, A, g, B, k, o, h, C, D, p, l int32
	var q, r, s, c, d, E, F, t, G, H, u, I, J, v, K, L int32
	var w, x, N, y, z int32
	if l1 != 0 {
		goto c
	}
d:
	return 0
c:
	i = l0 + l1
	b = 0
	e = l1
	j = l1
e:
	f = l0 + b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))))
	if n != A {
		goto f
	}
	y = 1
	z = b + y
	if uint32(l0+z) < uint32(i) {
		b = z
		e = e - y
		j = j + 3
		goto e
	}
	goto d
f:
	g = Fn9485(m, l1+1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto g
	}
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto a
	}
	base.MemoryCopy(m, g, l0, b)
a:
	if uint32(i) <= uint32(f) {
		goto b
	}
	k = g - l0
	if e&3 != 0 {
		goto h
	}
	r = f
	s = l0 + k + b
i:
	if 4294967292 < uint32(0-e) {
		goto b
	}
	c = s
	d = r
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	t = 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+t))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(H)
	u = 2
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d+u))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(J)
	v = 3
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+v))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(c+v))) = uint8(L)
	w = 4
	x = d + w
	if x != i {
		c = c + w
		d = x
		goto j
	}
b:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(N)
	return g
g:
	return 0
h:
	o = j & 3
	h = f
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[78]))))
	*(*uint8)(unsafe.Add(a, uint32(h+k))) = uint8(D)
	p = 1
	l = h + p
	q = o - p
	if q != 0 {
		o = q
		h = l
		goto k
	}
	r = l
	s = l + k
	goto i
}
func Fn11938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, e, p, i, q, b, j, f, r, s, g, t, u, c, v int32
	var w, k, l, x, y, h, n, z int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch o - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 2
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(d)+52))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = j + l2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if r&64 != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto c
	}
	g = Fn9491(m, b, 1, f, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u & -513
	h = g
d:
	n = h + 16
	if l2 != 0 {
		goto g
	}
h:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(n+f))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h
	goto b
e:
	e = Fn9436(m, l2&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	i = e + 16
	if l2 != 0 {
		goto i
	}
j:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = e
	goto b
a:
	return 0
i:
	base.MemoryCopy(m, i, l1, l2)
	goto j
c:
	c = Fn9436(m, f&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = w + 1
	if k != 0 {
		goto k
	}
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if x&64 != 0 {
		h = c
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = y - 1
	h = c
	goto d
k:
	l = 16
	base.MemoryCopy(m, c+l, b+l, k)
	goto l
g:
	base.MemoryCopy(m, n+j, l1, l2)
	goto h
}
func Fn12120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, i, j, k, h, l, n, o, p, q, f, r, s, t int32
	var u, v, w, x, y, z, A, g, B, C, D, E, F, c int32
	_ = p
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != l0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch i - 1 {
	case 0:
		c = -1
		goto a
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
	c = 0
a:
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if x != y {
		goto i
	}
	z = Fn12121(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		c = -1
		goto a
	}
	g = 3
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		c = g
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(C) <= 255 {
		goto j
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < F {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	return 4
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	goto c
h:
	if l1 == 2 {
		goto c
	}
	return -1
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n != o {
		c = -1
		goto a
	}
	p = Fn12121(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	f = 2
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(s) <= 255 {
		goto l
	}
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u < v {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	return 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	goto e
g:
	if l1 == 1 {
		goto e
	}
	return -1
f:
	switch l1 {
	case 0:
	case 1:
		goto n
	case 2:
		goto k
	default:
		c = -2
		goto a
	}
	j = Fn12121(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j != 0 {
		goto o
	}
	h = -2
p:
	return h
b:
	return 0
o:
	h = 1
	goto p
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 < t {
		c = f
		goto a
	}
	goto m
i:
	return -1
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if 0 < D {
		c = g
		goto a
	}
	goto d
	goto d
}
func Fn12451(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, e, g, v, j, k, w, b, x, l, y, n, z, o, A int32
	var B, p, C, D, E, F, d, q, r, G, H, s, I, J, K, L int32
	var h, t, u int32
	var i int64
	f = 0
	if l0 == f {
		goto e
	}
	c = l0
	e = f
	g = f
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 18 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	b = m.T0[w].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	if k != 0 {
		goto g
	}
h:
	if j == 0 {
		goto c
	}
	n = Fn12622(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[A].(func(*base.Module, int32))(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[E].(func(*base.Module, int32))(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	if e == 0 {
		goto k
	}
	d = e
l:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if r != 0 {
		goto m
	}
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if s != 0 {
		goto o
	}
p:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[K].(func(*base.Module, int32))(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto l
	}
	u = 0
q:
	return u
e:
	return 0
c:
	if g != 0 {
		goto r
	}
	h = b
s:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 0 {
		c = t
		e = h
		g = b
		goto f
	}
	u = h
	goto q
a:
	return 0
g:
	l = Fn12622(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l == 0 {
		goto d
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[C].(func(*base.Module, int32))(m, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto j
k:
	return 0
m:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[G].(func(*base.Module, int32))(m, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto n
o:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[I].(func(*base.Module, int32))(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	h = e
	goto s
}
func Fn12639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, k, l, n, g, o, e, p, h, q, r, i, s, j int32
	var t, f int32
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	b = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	c = b & 255
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 <= b {
		goto e
	}
	if d < 2 {
		goto a
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if -65 < k {
		goto a
	}
	if uint32(b) <= 4294967263 {
		goto f
	}
	if d == 2 {
		goto a
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if -65 < n {
		goto a
	}
	if uint32(b) <= 4294967279 {
		goto g
	}
	if uint32(d) < 4 {
		goto a
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if -65 < q {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	i = c<<18&1835008 | r&63<<12
	if uint32(i-1114112) < 4293918720 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	j = 63
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	return s&j | t&j<<6 | i
b:
	return f
d:
	f = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto d
c:
	if l1 == 0 {
		goto d
	}
	goto a
e:
	if d <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	return c
f:
	if uint32(b) < 4294967234 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	return c<<6&1984 | l&63
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	g = c << 12 & 61440
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	e = g | o&63<<6
	if uint32(e) < 2048 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	h = e | p&63
	if uint32(e) < 55296 {
		f = h
		goto b
	}
	if uint32(g) < 57344 {
		goto a
	}
	f = h
	goto b
}
func Fn12679(m *base.Module, l0 int32) {
	a := m.M
	var b, x, y, r, F, G, d, l, h, e, s, f, H, I, J, K int32
	var L, g, N, t, z, i, j, A, n, B, u, v, C, w, D, E int32
	var O, c, k, o, p, q, P, Q, R, S int32
	_, _ = J, R
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 2 <= F {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = b
	l = r
	h = x
	e = y
	s = G - r
	f = 0
f:
	if s == 0 {
		goto g
	}
	i = d
	j = l
	A = s
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n != 32 {
		goto i
	}
j:
	u = e
	v = h + 1
k:
	C = f + 1
	if C < f {
		goto l
	}
	w = C
m:
	D = 1
	E = j + D
	O = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if O < 2 {
		d = i
		l = E
		h = v
		e = u
		s = A - D
		f = w
		goto f
	}
	c = i
	k = E
	o = v
	p = u
	q = w
a:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	if q < 9 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if P&64 != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 249 < Q-k {
		goto b
	}
	R = Fn12331(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	return
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+52)))
	if H&64 != 0 {
		g = d
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 249 < I-l {
		g = d
		goto d
	}
	J = Fn12331(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = L
d:
	N = *(*int32)(unsafe.Add(a, uint32(g)+20))
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	z = N - t
	if z == 0 {
		c = g
		k = t
		o = h
		p = e
		q = f
		goto a
	}
	i = g
	j = t
	A = z
	goto h
c:
	return
i:
	if n == 10 {
		goto n
	}
	if n == 11 {
		c = i
		k = j
		o = h
		p = e
		q = f
		goto a
	}
	if uint32((n-14)&255) < 251 {
		c = i
		k = j
		o = h
		p = e
		q = f
		goto a
	}
	goto j
n:
	B = 1
	u = e + B
	v = B
	goto k
l:
	w = 2147483647
	goto m
}
func Fn12794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, f, s, g, h, o, t, c, u, v, w, x, y, i int32
	var p, d, q, z, j, A, r, B, k, b, C int32
	l = 0
	if l1 <= 255 {
		goto f
	}
	if uint32(l1) < 55296 {
		goto b
	}
	if uint32(l1-57344) < 8190 {
		goto b
	}
	if uint32(l1-65536) <= 1048575 {
		goto b
	}
	return -1
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return base.B2i32(l1 == C)
a:
	return b
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e-100) < 37 {
		goto d
	}
	switch e - 1 {
	case 0, 3, 4:
		b = -1
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15:
		goto d
	default:
		k = l
	}
e:
	b = k
	goto a
f:
	if 31 < l1 {
		goto b
	}
	n = -1
	if 13 < uint32(l1) {
		b = n
		goto a
	}
	if int32(1)<<(uint(l1)%32)&9728 == 0 {
		b = n
		goto a
	}
	goto b
d:
	j = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = Fn12825(m, e, l1, j, j, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B == j {
		k = r
		goto e
	}
	k = base.B2i32(r == 0)
	goto e
h:
	f = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s <= f {
		b = f
		goto a
	}
	g = f
	h = 0
	o = l
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = *(*int32)(unsafe.Add(a, uint32(t+h)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = Fn12825(m, v, l1, w, x, y)
	a = m.M
	switch u {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
	if i == 0 {
		d = 1
		goto c
	}
	return 0
l:
	b = d
	goto a
c:
	q = o + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if q < z {
		g = d
		h = h + 4
		o = q
		goto i
	}
	goto l
j:
	if i != 0 {
		goto m
	}
	p = g
n:
	d = p
	goto c
k:
	if i == 0 {
		d = g
		goto c
	}
	return 0
m:
	p = 1
	goto n
}
func Fn12961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	b = m.T0[d].(func(*base.Module, int32) int32)(m, 76)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	base.MemoryFill(m, b+4, int32(0), int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = 15
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if l4 != 0 {
		goto e
	}
	v = Fn12968(m, c+48, 10, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if 0 <= v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, y, z, A, 16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return 0
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, g, h, i, 16, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	F = Fn12968(m, E+20, 10, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		goto f
	}
c:
	return b
e:
	l = Fn12968(m, c+44, 5, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, p, q, r, 16, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, I, J, K, 16, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, L, b, l, n, o, w, N, x, d, y, p, q, z, O, A int32
	var h, P, Q, B, i, R, r, s, t, C, S, D, e, E, f, T int32
	var U, F, V, G, W, u, g, X, H, Y, Z, aa, ab, I, ac, J int32
	var ad, v, j, ae, K, af, ag, c int32
	k = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l == l3 {
		goto f
	}
	if l == 0 {
		goto g
	}
	if l3 == 0 {
		goto h
	}
	n = l
	o = l3
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if w != N {
		goto j
	}
	x = 1
	if w != 0 {
		n = n + x
		o = o + x
		goto i
	}
	d = 1
c:
	if d != 0 {
		c = k
		goto b
	}
	y = 9001877
	if y == l3 {
		goto k
	}
	if l3 == 0 {
		goto l
	}
	p = y
	q = l3
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if z != O {
		goto n
	}
	A = 1
	if z != 0 {
		p = p + A
		q = q + A
		goto m
	}
	h = 1
e:
	if h != 0 {
		c = k
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if B != 0 {
		goto o
	}
p:
	if l2 != 0 {
		goto q
	}
	f = l1
r:
	if l3 == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	Fn12939(m, b+12, l0, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn12636(m, ab, 8467093)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = Fn12636(m, I, 9343065)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	v = 3004
	j = 0
	Fn12930(m, l0, 2, v, f, j, J, l3, j, j, j)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if K == 0 {
		c = v
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[af].(func(*base.Module, int32))(m, K)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	c = v
b:
	m.G0 = b + 16
	return c
f:
	d = 1
	goto c
g:
	d = 0
	goto c
h:
	d = 0
	goto c
j:
	d = 0
	goto c
k:
	h = 1
	goto e
l:
	h = 0
	goto e
n:
	h = 0
	goto e
o:
	i = B
t:
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(R) <= 1 {
		goto u
	}
v:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if E != 0 {
		i = E
		goto t
	}
	goto p
u:
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if l3 == r {
		goto w
	}
	if l3 == 0 {
		goto x
	}
	if r == 0 {
		goto y
	}
	s = l3
	t = r
z:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if C != S {
		goto A
	}
	D = 1
	if C != 0 {
		s = s + D
		t = t + D
		goto z
	}
	e = 1
d:
	if e != 0 {
		c = k
		goto b
	}
	goto v
w:
	e = 1
	goto d
x:
	e = 0
	goto d
y:
	e = 0
	goto d
A:
	e = 0
	goto d
q:
	f = l2
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn12939(m, b+8, l0, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = Fn12636(m, U, 8466975)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = Fn12636(m, F, 9343065)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	u = 3004
	g = 0
	Fn12930(m, l0, 2, u, f, g, G, g, g, g, g)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 0 {
		c = u
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	m.T0[Y].(func(*base.Module, int32))(m, H)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		c = u
		goto b
	}
a:
	return 0
}
func Fn13206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, d, f, o, B, g, C, D, h, E, v, p, q, w, F int32
	var x, i, G, H, I, J, r, K, j, s, L, k, N, l, O, y int32
	var t, u, z, P, A, n, Q, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		b = c
		goto a
	}
	if l1 == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if K == l1 {
		goto g
	}
	if r == l1 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 20 < uint32(j) {
		b = c
		goto a
	}
	if int32(1)<<(uint(j)%32)&1823226 != 0 {
		goto h
	}
	if j == 2 {
		goto e
	}
	if j != 18 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if L != 18 {
		b = s
		goto a
	}
b:
	return 0
a:
	return b
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = Q
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if k == 0 {
		b = c
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if N != 1 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if O == 32 {
		b = c
		goto a
	}
	y = 8472867
	if l == y {
		goto j
	}
	if l == 0 {
		goto k
	}
	t = l
	u = y
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if z != P {
		goto m
	}
	A = 1
	if z != 0 {
		t = t + A
		u = u + A
		goto l
	}
	n = 1
c:
	if n != 0 {
		b = c
		goto a
	}
	goto e
f:
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 20 < uint32(f) {
		b = c
		goto a
	}
	if int32(1)<<(uint(f)%32)&1823226 == 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if g == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D != 1 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 32 {
		b = c
		goto a
	}
	v = 8472867
	if h == v {
		goto q
	}
	if h == 0 {
		goto r
	}
	p = h
	q = v
s:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if w != F {
		goto t
	}
	x = 1
	if w != 0 {
		p = p + x
		q = q + x
		goto s
	}
	i = 1
d:
	if i != 0 {
		b = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	return I
u:
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	return J
n:
	if f == 2 {
		goto u
	}
	if f != 18 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if B == 18 {
		goto b
	}
	b = o
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	return C
p:
	return g
q:
	i = 1
	goto d
r:
	i = 0
	goto d
t:
	i = 0
	goto d
g:
	return r
i:
	return k
j:
	n = 1
	goto c
k:
	n = 0
	goto c
m:
	n = 0
	goto c
}
func Fn13386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, s, c, f, k, t, g, l, u, n, e, i, v, w, o, x int32
	var y, z, A, b, B, C, D, j, E, F, G, H, I, p, J, K int32
	var L, N, O, P, q, Q, R, S, T, U, r, V, W, X, d, Y int32
	var Z int32
	h = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+980))
	if k == h {
		e = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+976))
	g = t
	l = k
d:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	if l1 != u {
		goto e
	}
	e = g
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if e == i {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = *(*int32)(unsafe.Add(a, uint32(f)+672))
	b = Fn15643(m, y, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	F = Fn15634(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	L = Fn15118(m, b, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L <= 0 {
		goto i
	}
	R = Fn15638(m, b, c+12)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 < R {
		d = b
		goto b
	}
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5418, 8624060)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 80, 524294, r, r)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15598(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = b
b:
	Fn15645(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	return Z
e:
	n = l - 1
	if n != 0 {
		g = g + 40
		l = n
		goto d
	}
	e = h
	goto c
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5398, 8624060)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 80, 786691, o, o)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = i
		goto b
	}
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5406, 8624060)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 524294, j, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = j
	goto b
h:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5410, 8624060)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 524294, p, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = b
	goto b
i:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5414, 8624060)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = 0
	Fn13931(m, l0, 80, 524294, q, q)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = b
	goto b
}
func Fn13648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, e, B, C, p, q, r, D, i, j, s, t, k, l, n, b int32
	var u, f, v, E, F, d, w, G, x, H, g, I, J, y, h, K int32
	var L, N, O, c, z, A, P int32
	o = 23321668
	e = *(*int32)(unsafe.Add(a, uint32(l1)+1784))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+18)))
	switch B&3 - 1 {
	case 0:
		t = o
		goto c
	case 1:
		goto f
	case 2:
		k = o
		l = 2
		goto b
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if C != 1 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if p == 0 {
		goto d
	}
	i = e + 48
	j = p
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		k = j
		l = s
		goto b
	}
	A = 11
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = P | A
	return
b:
	n = k
	b = 11
	u = 0
h:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(f)+960))
	if v == 0 {
		c = b
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+968))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	d = E
	w = v
i:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d+8))))
	if F != G {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if H == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+24)))
	I = *(*int32)(unsafe.Add(a, uint32(f)+992))
	if uint32(g) < uint32(I+9) {
		goto k
	}
	y = 0
l:
	h = y
m:
	if h == 0 {
		c = b
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if K&b == 0 {
		c = b
		goto a
	}
	L = Fn13641(m, l1, 327694, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto n
	}
	if L == 0 {
		c = b
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = b & (O ^ -1)
a:
	z = u + 1
	if z != l {
		n = n + 2
		b = c
		u = z
		goto h
	}
	A = c
	goto g
c:
	k = t
	l = 1
	goto b
f:
	t = 23321670
	goto c
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if q == 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		D = *(*int32)(unsafe.Add(a, uint32(r)+972))
		i = r + 964
		j = D
		goto e
	}
	i = e + 40
	j = q
	goto e
j:
	x = w - 1
	if x != 0 {
		d = d + 60
		w = x
		goto i
	}
	c = b
	goto a
k:
	if !(9 <= uint32(g)) {
		y = g<<3 + 23312672
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+220))
	h = J + g<<3 - 72
	goto m
n:
	return
}
func Fn13658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, d, h, i, j, v, w, c, k, x, l, y, z, A, B int32
	var C, f, n, D, E, o, F, p, b, q, r, s, t, G, H, u int32
	var I int32
	var J int64
	g = 0
	if l3 == g {
		goto c
	}
	e = l2
	d = g
	h = g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+960))
	if j == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)+968))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	c = v
	k = j
g:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+8))))
	if x == w {
		goto h
	}
	l = k - 1
	if l != 0 {
		c = c + 60
		k = l
		goto g
	}
	b = d
a:
	q = h + 1
	if l3 != q {
		goto i
	}
	if b != 0 {
		return 1
	}
c:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn14960(m, 8987455, 3594, 8536586)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	u = 0
	Fn14961(m, 20, 118, u, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return 0
d:
	e = e + 2
	d = s
	h = t
	goto e
j:
	r = h + 1
	if r == l3 {
		goto c
	}
	s = 0
	t = r
	goto d
f:
	b = d
	goto a
h:
	y = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if y == 0 {
		goto k
	}
	z = Fn13644(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto l
	}
	J = int64(*(*uint16)(unsafe.Add(a, uint32(e))))
	B = Fn15882(m, l1, J, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto m
	}
	f = 1
	if d != 0 {
		b = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(n)+116))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+40)))
	if E&8 != 0 {
		b = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o < 772 {
		b = f
		goto a
	}
	if o == 65536 {
		b = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if F == 6 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b = base.B2i32(p != 64) & base.B2i32(p != 675)
	goto a
k:
	b = d
	goto a
b:
	return 0
l:
	b = d
	goto a
m:
	return 0
i:
	s = b
	t = q
	goto d
}
func Fn13870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, p, q, f, r, g, h, e, i, j, b, s, t, k, u, l int32
	var v, w, n, c, x, y, z, o, A int32
	var B int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 2048 {
		goto b
	}
	if 2 <= uint32(d) {
		goto c
	}
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2801, 8744383)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 50, 159, k, k)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
b:
	if d == 8 {
		g = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+2500)) = g
		B = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0)+2504)) = B
		return 1
	}
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2791, 8744383)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 159, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
e:
	l = e + 2
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + b
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h - b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+2452))
	Fn15841(m, v, 8975409, 2806)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2452)) = 0
	n = b + 2
	c = Fn15838(m, n, 8975409, 2808)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(i)
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+2456)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+2452)) = c
	return 1
c:
	h = d - 2
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	b = i<<8 | j
	if uint32(b) <= uint32(h) {
		goto e
	}
	goto d
f:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8975409, 2810, 8744383)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = 0
	Fn13931(m, l0, 80, 786691, o, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
g:
	base.MemoryCopy(m, c+2, l, b)
	goto h
}
func Fn13945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, b, h, i, j, k, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	switch e - 13 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	case 3:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 34:
		goto i
	case 38:
		goto j
	case 39:
		goto k
	}
	Fn14959(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn14960(m, 8975438, 953, 8847194)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 236, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9355
	return 1
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9354
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 67
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9353
	return 1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9352
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9351
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9350
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 1
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9349
	return 1
b:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9348
	return d
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+116))
	k = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 257
	if k&8 != 0 {
		goto l
	}
	c = 9347
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 1
a:
	return 0
l:
	c = 9346
	goto m
}
func Fn13995(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, E, F, p, q, G, i, r, s, d, f, j, e, k, t, u int32
	var H, v, I, w, x, J, y, z, b, g, h, A, K, c, B, L int32
	var N, O, P, C, D, l, n int32
	o = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if E != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 65536 {
		goto j
	}
	if q != 131071 {
		goto k
	}
	i = 23326528
l:
	r = 191
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		n = r
		goto c
	}
	d = o
	f = i + 12
	j = 1
	e = o
	k = s
m:
	t = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if t == 0 {
		goto n
	}
	u = m.T0[t].(func(*base.Module) int32)(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	v = Fn13971(m, l0, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = 0
	if base.B2i32(e == w)&j == w {
		goto o
	}
	if v == 0 {
		x = k
		goto d
	}
	b = d
	g = 1
	h = k
b:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A != 0 {
		d = b
		f = f + 12
		j = g
		e = h
		k = A
		goto m
	}
	if b == 0 {
		n = r
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = b
	B = K
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c
	L = *(*int32)(unsafe.Add(a, uint32(B)+116))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+40)))
	if N&8 != 0 {
		goto q
	}
	C = 771
	if C <= c {
		goto r
	}
	D = c
s:
	l = D
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = l
f:
	n = 0
c:
	return n
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if F != 0 {
		goto f
	}
	goto i
j:
	i = 23326464
	goto l
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = G
	B = p
	goto p
n:
	b = d
	g = 1
	h = 0
	goto b
a:
	return 0
g:
	b = y
	g = 0
	h = z
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	y = J
	z = x
	goto g
t:
	if j == 0 {
		y = d
		z = e
		goto g
	}
	x = e
	goto d
o:
	if v == 0 {
		goto t
	}
	b = d
	g = 1
	h = e
	goto b
q:
	if c != 256 {
		l = c
		goto e
	}
	O = Fn13708(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		l = 256
		goto e
	}
	goto f
r:
	D = C
	goto s
}
func Fn14129(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, d, h, u, i, v, f, j, w, x, k, l, n, b, g int32
	var o, y, p, z, q, A, B, C, r, c, D, E, F, G, e, H int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if j == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	b = f + 4
	g = j
	o = w
j:
	switch o + 4 {
	case 0:
		goto k
	default:
		r = b
		c = g
	case 5:
		goto l
	case 9:
		e = b
		goto d
	case 10:
		goto m
	}
n:
	if c == 0 {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if D&16 == 0 {
		goto o
	}
f:
	if l2 != 0 {
		goto e
	}
	Fn15841(m, c, 8987468, 369)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
e:
	e = r
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
a:
	H = m.G0
	m.G0 = H + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	q = 0
	Fn14129(m, b, q, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, B, 8984839, 204)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	e = b
	goto d
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	goto a
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 5 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 1 {
		p = l0
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto a
	}
	b = l0
	g = n
	o = l
	goto j
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l2 != 0 {
		goto q
	}
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if i == 0 {
		goto c
	}
	m.T0[i].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
q:
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if h == 0 {
		goto c
	}
	m.T0[h].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	return
p:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto a
	}
	r = l0
	c = k
	goto n
l:
	if l1 != 0 {
		p = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	goto a
m:
	Fn14046(m, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = b
	goto d
o:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15841(m, E, 8987468, 367)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn14194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, n, e, f int64
	var t, b, d, o, g, u, p, v, w, q, x, h, y, z, i, A int32
	var B, C, j, D, k, r, E, F, s, G, c int32
	l = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == d {
		goto f
	}
	p = o
g:
	if l2 == 0 {
		f = l
		goto c
	}
	v = Fn14039(m, b+16, b+12, b+28, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l5)+20))
	h = x & 2
	if h != 0 {
		goto d
	}
	if q == 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8988231, 196, 8733241)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 13, 226, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = i
b:
	m.G0 = b + 32
	return c
f:
	g = Fn15839(m, 8, 8988231, 31)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	if g == 0 {
		c = d
		goto b
	}
	p = g
	goto g
a:
	return 0
c:
	*(*uint32)(unsafe.Add(a, uint32(p))) = uint32(f)
	c = 1
	goto b
h:
	c = d
	goto b
d:
	if q != 0 {
		goto i
	}
	k = 0
	e = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(h != k)&base.B2i32(2147483647 < uint64(e)) == k {
		goto j
	}
e:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8988231, 208, 8733241)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 13, 223, s, s)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = k
	goto b
k:
	f = 0 - n
	goto c
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(n) < 2147483649 {
		goto k
	}
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8988231, 201, 8733241)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 13, 224, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = j
	goto b
j:
	r = 0
	if base.B2i32(h == r)&base.B2i32(4294967295 < uint64(e)) == r {
		f = e
		goto c
	}
	goto e
	goto e
}
func Fn14308(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, B, C, D, E, e, F, G, H, j, k, b, c, p, q, I int32
	var g, l, J, K, L, N, h, r, s, O, P, Q, R, d, f, t int32
	var u, S, T, U, V, i, v, w, W, X, n, x, y, z, A, Y int32
	o = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == o {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = Fn15838(m, E<<3|2, 8974637, 23)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if e == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		goto e
	}
	j = e
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < k {
		goto g
	}
	A = j
h:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Y)
	return e
b:
	C = Fn15852(m, 9212211, 8974637, 22)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return C
	}
c:
	return 0
d:
	return 0
e:
	H = 45
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(H)
	j = e + 1
	goto f
g:
	b = j
	c = k<<2 - 4
	p = k + 1
	q = o
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(I+c)))
	l = int32(uint32(g) >> 24)
	if q|l != 0 {
		goto j
	}
	if uint32(g) < 65536 {
		d = b
		f = g
		t = 0
		goto k
	}
	h = b
	r = g
l:
	s = int32(uint32(r)>>16) & 255
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(s)>>4))+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+c)))
	d = 2 + h
	f = R
	t = 1
k:
	if t|f&65280 != 0 {
		goto m
	}
	if f&255 != 0 {
		i = d
		v = f
		goto a
	}
	n = d
	x = 0
n:
	y = 1
	z = p - y
	if uint32(y) < uint32(z) {
		b = n
		c = c - 4
		p = z
		q = x
		goto i
	}
	A = n
	goto h
a:
	w = v & 255
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w&15)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w)>>4))+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(X)
	n = 2 + i
	x = 1
	goto n
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l&15)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l)>>4))+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L+c)))
	h = 2 + b
	r = N
	goto l
m:
	u = int32(uint32(f)>>8) & 255
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u&15)+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(u)>>4))+uint32(_consts[80]))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U+c)))
	i = 2 + d
	v = V
	goto a
}
func Fn14424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, dG, r, i, aM, dH, dI, dJ, h, o, dK, s, dL, dM, k, e int32
	var aN, aO, aP, t, u, aQ, aR, v, w, x, aS, aT, y, z, aU, aV int32
	var A, aW, f, b, aX, aY, aZ, B, C, a0, a1, D, E, F, a2, a3 int32
	var G, H, I, J, a4, a5, K, L, N, O, P, a6, a7, Q, R, S int32
	var T, U, V, a8, a9, W, X, Y, Z, aa, ab, ac, ba, bb, ad, ae int32
	var af, ag, ah, ai, bc, bd, aj, ak, al, am, an, be, bf, ao, ap, aq int32
	var ar, bg, bh, as, at, au, bi, bj, av, aw, bk, bl, ax, bm, dN, dO int32
	var bn, bo, ay, bp, az, aA, bq, aB, aC, br, aD, aE, bs, bt, bu, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, n, bv, d1, bw, aF int32
	var d2, p, bx, q, aG, aH, by, bz, d3, d4, aI, aJ, aK, bA, d5, d6 int32
	var aL, d7, d8, bB, bC, bD int32
	var bE, bF, d9, ea, bG, g, bH, j, bI, bJ, bK, eb, ec, bL, bM, bN int64
	var ed, ee, bO, bP, bQ, ef, eg, bR, bS, bT, bU, bV, eh, ei, bW, bX int64
	var bY, ej, ek, bZ, b0, b1, b2, b3, b4, b5, el, em, b6, c, b7, d int64
	var b8, b9, ca, en, eo, cb, cc, cd, ep, eq, ce, cf, cg, er, es, ch int64
	var ci, cj, ck, cl, et, eu, cm, cn, co, ev, ew, cp, cq, cr, ex, ey int64
	var cs, ct, cu, ez, eA, cv, cw, cx, eB, eC, cy, cz, cA, cB, cC, eD int64
	var eE, cD, cE, cF, eF, eG, cG, cH, cI, eH, eI, cJ, cK, cL, eJ, eK int64
	var cM, cN, cO, eL, eM, cP, cQ, cR, eN, eO, cS, cT, cU, eP, eQ, cV int64
	var cW, cX, cY, cZ, eR, eS, c0, c1, c2, eT, eU, c3, c4, c5, eV, eW int64
	var c6, c7, c8, eX, eY, c9, da, db, eZ, e0, dc, dd, de, e1, e2, df int64
	var dg, dh, di, dj, e3, e4, dk, dl, dm, e5, e6, dn, do, dp, e7, e8 int64
	var dq, dr, ds, e9, fa, dt, du, dv, dw, dx, fb, fc, dy, dz, dA, fd int64
	var fe, dB, dC, dD, dE, dF int64
	l = 0
	dG = m.G0
	r = dG - 128
	m.G0 = r
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i <= l {
		goto g
	}
	Fn14317(m, l2)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	if l1 == l0 {
		goto h
	}
	h = l0
i:
	o = Fn14319(m, l2)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if h == 0 {
		n = l
		goto b
	}
	if o == 0 {
		n = l
		goto b
	}
	s = i << 1
	dL = Fn14345(m, h, s)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	if dL == 0 {
		n = l
		goto b
	}
	switch i - 4 {
	case 0:
		goto j
	default:
	case 4:
		goto k
	}
	if uint32(i) <= 15 {
		goto l
	}
	bn = 0
	bo = 16
	ay = int32(uint32(i) >> (uint(bo) % 32))
	if ay != 0 {
		goto m
	}
	bp = bn
n:
	if ay != 0 {
		goto o
	}
	az = i
p:
	aA = int32(uint32(az) >> 8)
	if aA != 0 {
		goto q
	}
	bq = 0
r:
	if aA != 0 {
		goto s
	}
	aB = az
t:
	aC = int32(uint32(aB) >> 4)
	if aC != 0 {
		goto u
	}
	br = 0
v:
	if aC != 0 {
		goto w
	}
	aD = aB
x:
	aE = int32(uint32(aD) >> 2)
	if aE != 0 {
		goto y
	}
	bs = 0
z:
	if aE != 0 {
		goto A
	}
	bt = aD
B:
	bu = base.B2i32(i != bn) | bp | bq | br | bs + base.B2i32(1 < uint32(bt)) - 1
	if int32(1)<<(uint(bu)%32) == i {
		goto C
	}
	dU = Fn14345(m, o, s)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if dU == 0 {
		n = l
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	dX = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn14425(m, dW, dX, i, dY)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	if l0 != h {
		goto D
	}
E:
	n = 1
b:
	if l2 != 0 {
		goto F
	}
d:
	bD = n
G:
	m.G0 = r + 128
	return bD
g:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aM
	bD = 1
	goto G
a:
	return 0
h:
	dI = Fn14319(m, l2)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	h = dI
	goto i
k:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	b5 = b4 * b4
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(b5)
	el = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	em = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	b6 = el * em
	c = 32
	b7 = b6 + int64(uint64(b5)>>(uint(c)%64))
	d = 4294967295
	b8 = b7&d + b6
	*(*uint32)(unsafe.Add(a, uint32(f)+4)) = uint32(b8)
	aX = base.I32_wrap_i64(int64(uint64(b8) >> (uint(c) % 64)))
	aY = aX + base.I32_wrap_i64(int64(uint64(b7)>>(uint(c)%64)))
	b9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ca = base.I64_extend_i32_u(aY) + b9*b9
	en = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	eo = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cb = en * eo
	cc = ca&d + cb
	cd = cc&d + cb
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(cd)
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	ce = ep * eq
	aZ = base.I32_wrap_i64(int64(uint64(ca) >> (uint(c) % 64)))
	B = aZ + base.B2i32(uint32(aY) < uint32(aX))
	C = B + base.I32_wrap_i64(int64(uint64(cc)>>(uint(c)%64)))
	a0 = C + base.I32_wrap_i64(int64(uint64(cd)>>(uint(c)%64)))
	cf = ce + base.I64_extend_i32_u(a0)
	cg = cf&d + ce
	er = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	es = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	ch = er * es
	ci = cg&d + ch
	cj = ci&d + ch
	*(*uint32)(unsafe.Add(a, uint32(f)+12)) = uint32(cj)
	a1 = base.B2i32(uint32(B) < uint32(aZ)) + base.B2i32(uint32(C) < uint32(B)) + base.B2i32(uint32(a0) < uint32(C))
	D = a1 + base.I32_wrap_i64(int64(uint64(cf)>>(uint(c)%64)))
	E = D + base.I32_wrap_i64(int64(uint64(cg)>>(uint(c)%64)))
	F = E + base.I32_wrap_i64(int64(uint64(ci)>>(uint(c)%64)))
	a2 = F + base.I32_wrap_i64(int64(uint64(cj)>>(uint(c)%64)))
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cl = base.I64_extend_i32_u(a2) + ck*ck
	et = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cm = et * eu
	cn = cl&d + cm
	co = cn&d + cm
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cp = ev * ew
	cq = co&d + cp
	cr = cq&d + cp
	*(*uint32)(unsafe.Add(a, uint32(f)+16)) = uint32(cr)
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	cs = ex * ey
	a3 = base.B2i32(uint32(D) < uint32(a1)) + base.B2i32(uint32(E) < uint32(D)) + base.B2i32(uint32(F) < uint32(E)) + base.B2i32(uint32(a2) < uint32(F))
	G = a3 + base.I32_wrap_i64(int64(uint64(cl)>>(uint(c)%64)))
	H = G + base.I32_wrap_i64(int64(uint64(cn)>>(uint(c)%64)))
	I = H + base.I32_wrap_i64(int64(uint64(co)>>(uint(c)%64)))
	J = I + base.I32_wrap_i64(int64(uint64(cq)>>(uint(c)%64)))
	a4 = J + base.I32_wrap_i64(int64(uint64(cr)>>(uint(c)%64)))
	ct = cs + base.I64_extend_i32_u(a4)
	cu = ct&d + cs
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cv = ez * eA
	cw = cu&d + cv
	cx = cw&d + cv
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cy = eB * eC
	cz = cx&d + cy
	cA = cz&d + cy
	*(*uint32)(unsafe.Add(a, uint32(f)+20)) = uint32(cA)
	a5 = base.B2i32(uint32(G) < uint32(a3)) + base.B2i32(uint32(H) < uint32(G)) + base.B2i32(uint32(I) < uint32(H)) + base.B2i32(uint32(J) < uint32(I)) + base.B2i32(uint32(a4) < uint32(J))
	K = a5 + base.I32_wrap_i64(int64(uint64(ct)>>(uint(c)%64)))
	L = K + base.I32_wrap_i64(int64(uint64(cu)>>(uint(c)%64)))
	N = L + base.I32_wrap_i64(int64(uint64(cw)>>(uint(c)%64)))
	O = N + base.I32_wrap_i64(int64(uint64(cx)>>(uint(c)%64)))
	P = O + base.I32_wrap_i64(int64(uint64(cz)>>(uint(c)%64)))
	a6 = P + base.I32_wrap_i64(int64(uint64(cA)>>(uint(c)%64)))
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	cC = base.I64_extend_i32_u(a6) + cB*cB
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	eE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cD = eD * eE
	cE = cC&d + cD
	cF = cE&d + cD
	eF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	cG = eF * eG
	cH = cF&d + cG
	cI = cH&d + cG
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	cJ = eH * eI
	cK = cI&d + cJ
	cL = cK&d + cJ
	*(*uint32)(unsafe.Add(a, uint32(f)+24)) = uint32(cL)
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	cM = eJ * eK
	a7 = base.B2i32(uint32(K) < uint32(a5)) + base.B2i32(uint32(L) < uint32(K)) + base.B2i32(uint32(N) < uint32(L)) + base.B2i32(uint32(O) < uint32(N)) + base.B2i32(uint32(P) < uint32(O)) + base.B2i32(uint32(a6) < uint32(P))
	Q = a7 + base.I32_wrap_i64(int64(uint64(cC)>>(uint(c)%64)))
	R = Q + base.I32_wrap_i64(int64(uint64(cE)>>(uint(c)%64)))
	S = R + base.I32_wrap_i64(int64(uint64(cF)>>(uint(c)%64)))
	T = S + base.I32_wrap_i64(int64(uint64(cH)>>(uint(c)%64)))
	U = T + base.I32_wrap_i64(int64(uint64(cI)>>(uint(c)%64)))
	V = U + base.I32_wrap_i64(int64(uint64(cK)>>(uint(c)%64)))
	a8 = V + base.I32_wrap_i64(int64(uint64(cL)>>(uint(c)%64)))
	cN = cM + base.I64_extend_i32_u(a8)
	cO = cN&d + cM
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	cP = eL * eM
	cQ = cO&d + cP
	cR = cQ&d + cP
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	cS = eN * eO
	cT = cR&d + cS
	cU = cT&d + cS
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cV = eP * eQ
	cW = cU&d + cV
	cX = cW&d + cV
	*(*uint32)(unsafe.Add(a, uint32(f)+28)) = uint32(cX)
	a9 = base.B2i32(uint32(Q) < uint32(a7)) + base.B2i32(uint32(R) < uint32(Q)) + base.B2i32(uint32(S) < uint32(R)) + base.B2i32(uint32(T) < uint32(S)) + base.B2i32(uint32(U) < uint32(T)) + base.B2i32(uint32(V) < uint32(U)) + base.B2i32(uint32(a8) < uint32(V))
	W = a9 + base.I32_wrap_i64(int64(uint64(cN)>>(uint(c)%64)))
	X = W + base.I32_wrap_i64(int64(uint64(cO)>>(uint(c)%64)))
	Y = X + base.I32_wrap_i64(int64(uint64(cQ)>>(uint(c)%64)))
	Z = Y + base.I32_wrap_i64(int64(uint64(cR)>>(uint(c)%64)))
	aa = Z + base.I32_wrap_i64(int64(uint64(cT)>>(uint(c)%64)))
	ab = aa + base.I32_wrap_i64(int64(uint64(cU)>>(uint(c)%64)))
	ac = ab + base.I32_wrap_i64(int64(uint64(cW)>>(uint(c)%64)))
	ba = ac + base.I32_wrap_i64(int64(uint64(cX)>>(uint(c)%64)))
	cY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cZ = base.I64_extend_i32_u(ba) + cY*cY
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	c0 = eR * eS
	c1 = cZ&d + c0
	c2 = c1&d + c0
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	c3 = eT * eU
	c4 = c2&d + c3
	c5 = c4&d + c3
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	c6 = eV * eW
	c7 = c5&d + c6
	c8 = c7&d + c6
	*(*uint32)(unsafe.Add(a, uint32(f)+32)) = uint32(c8)
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	c9 = eX * eY
	bb = base.B2i32(uint32(W) < uint32(a9)) + base.B2i32(uint32(X) < uint32(W)) + base.B2i32(uint32(Y) < uint32(X)) + base.B2i32(uint32(Z) < uint32(Y)) + base.B2i32(uint32(aa) < uint32(Z)) + base.B2i32(uint32(ab) < uint32(aa)) + base.B2i32(uint32(ac) < uint32(ab)) + base.B2i32(uint32(ba) < uint32(ac))
	ad = bb + base.I32_wrap_i64(int64(uint64(cZ)>>(uint(c)%64)))
	ae = ad + base.I32_wrap_i64(int64(uint64(c1)>>(uint(c)%64)))
	af = ae + base.I32_wrap_i64(int64(uint64(c2)>>(uint(c)%64)))
	ag = af + base.I32_wrap_i64(int64(uint64(c4)>>(uint(c)%64)))
	ah = ag + base.I32_wrap_i64(int64(uint64(c5)>>(uint(c)%64)))
	ai = ah + base.I32_wrap_i64(int64(uint64(c7)>>(uint(c)%64)))
	bc = ai + base.I32_wrap_i64(int64(uint64(c8)>>(uint(c)%64)))
	da = c9 + base.I64_extend_i32_u(bc)
	db = da&d + c9
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dc = eZ * e0
	dd = db&d + dc
	de = dd&d + dc
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	df = e1 * e2
	dg = de&d + df
	dh = dg&d + df
	*(*uint32)(unsafe.Add(a, uint32(f)+36)) = uint32(dh)
	bd = base.B2i32(uint32(ad) < uint32(bb)) + base.B2i32(uint32(ae) < uint32(ad)) + base.B2i32(uint32(af) < uint32(ae)) + base.B2i32(uint32(ag) < uint32(af)) + base.B2i32(uint32(ah) < uint32(ag)) + base.B2i32(uint32(ai) < uint32(ah)) + base.B2i32(uint32(bc) < uint32(ai))
	aj = bd + base.I32_wrap_i64(int64(uint64(da)>>(uint(c)%64)))
	ak = aj + base.I32_wrap_i64(int64(uint64(db)>>(uint(c)%64)))
	al = ak + base.I32_wrap_i64(int64(uint64(dd)>>(uint(c)%64)))
	am = al + base.I32_wrap_i64(int64(uint64(de)>>(uint(c)%64)))
	an = am + base.I32_wrap_i64(int64(uint64(dg)>>(uint(c)%64)))
	be = an + base.I32_wrap_i64(int64(uint64(dh)>>(uint(c)%64)))
	di = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	dj = base.I64_extend_i32_u(be) + di*di
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dk = e3 * e4
	dl = dj&d + dk
	dm = dl&d + dk
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dn = e5 * e6
	do = dm&d + dn
	dp = do&d + dn
	*(*uint32)(unsafe.Add(a, uint32(f)+40)) = uint32(dp)
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dq = e7 * e8
	bf = base.B2i32(uint32(aj) < uint32(bd)) + base.B2i32(uint32(ak) < uint32(aj)) + base.B2i32(uint32(al) < uint32(ak)) + base.B2i32(uint32(am) < uint32(al)) + base.B2i32(uint32(an) < uint32(am)) + base.B2i32(uint32(be) < uint32(an))
	ao = bf + base.I32_wrap_i64(int64(uint64(dj)>>(uint(c)%64)))
	ap = ao + base.I32_wrap_i64(int64(uint64(dl)>>(uint(c)%64)))
	aq = ap + base.I32_wrap_i64(int64(uint64(dm)>>(uint(c)%64)))
	ar = aq + base.I32_wrap_i64(int64(uint64(do)>>(uint(c)%64)))
	bg = ar + base.I32_wrap_i64(int64(uint64(dp)>>(uint(c)%64)))
	dr = dq + base.I64_extend_i32_u(bg)
	ds = dr&d + dq
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dt = e9 * fa
	du = ds&d + dt
	dv = du&d + dt
	*(*uint32)(unsafe.Add(a, uint32(f)+44)) = uint32(dv)
	bh = base.B2i32(uint32(ao) < uint32(bf)) + base.B2i32(uint32(ap) < uint32(ao)) + base.B2i32(uint32(aq) < uint32(ap)) + base.B2i32(uint32(ar) < uint32(aq)) + base.B2i32(uint32(bg) < uint32(ar))
	as = bh + base.I32_wrap_i64(int64(uint64(dr)>>(uint(c)%64)))
	at = as + base.I32_wrap_i64(int64(uint64(ds)>>(uint(c)%64)))
	au = at + base.I32_wrap_i64(int64(uint64(du)>>(uint(c)%64)))
	bi = au + base.I32_wrap_i64(int64(uint64(dv)>>(uint(c)%64)))
	dw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dx = base.I64_extend_i32_u(bi) + dw*dw
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dy = fb * fc
	dz = dx&d + dy
	dA = dz&d + dy
	*(*uint32)(unsafe.Add(a, uint32(f)+48)) = uint32(dA)
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dB = fd * fe
	bj = base.B2i32(uint32(as) < uint32(bh)) + base.B2i32(uint32(at) < uint32(as)) + base.B2i32(uint32(au) < uint32(at)) + base.B2i32(uint32(bi) < uint32(au))
	av = bj + base.I32_wrap_i64(int64(uint64(dx)>>(uint(c)%64)))
	aw = av + base.I32_wrap_i64(int64(uint64(dz)>>(uint(c)%64)))
	bk = aw + base.I32_wrap_i64(int64(uint64(dA)>>(uint(c)%64)))
	dC = dB + base.I64_extend_i32_u(bk)
	dD = dC&d + dB
	*(*uint32)(unsafe.Add(a, uint32(f)+52)) = uint32(dD)
	dE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	bl = base.B2i32(uint32(av) < uint32(bj)) + base.B2i32(uint32(aw) < uint32(av)) + base.B2i32(uint32(bk) < uint32(aw))
	ax = bl + base.I32_wrap_i64(int64(uint64(dC)>>(uint(c)%64)))
	bm = ax + base.I32_wrap_i64(int64(uint64(dD)>>(uint(c)%64)))
	dF = dE*dE + base.I64_extend_i32_u(bm)
	*(*uint32)(unsafe.Add(a, uint32(f)+56)) = uint32(dF)
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = base.I32_wrap_i64(int64(uint64(dF)>>(uint(c)%64))) + (base.B2i32(uint32(ax) < uint32(bl)) + base.B2i32(uint32(bm) < uint32(ax)))
	goto c
j:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	bF = bE * bE
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(bF)
	d9 = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ea = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	bG = d9 * ea
	g = 32
	bH = bG + int64(uint64(bF)>>(uint(g)%64))
	j = 4294967295
	bI = bH&j + bG
	*(*uint32)(unsafe.Add(a, uint32(k)+4)) = uint32(bI)
	aN = base.I32_wrap_i64(int64(uint64(bI) >> (uint(g) % 64)))
	aO = aN + base.I32_wrap_i64(int64(uint64(bH)>>(uint(g)%64)))
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	bK = base.I64_extend_i32_u(aO) + bJ*bJ
	eb = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ec = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	bL = eb * ec
	bM = bK&j + bL
	bN = bM&j + bL
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(bN)
	ed = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	ee = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bO = ed * ee
	aP = base.I32_wrap_i64(int64(uint64(bK) >> (uint(g) % 64)))
	t = aP + base.B2i32(uint32(aO) < uint32(aN))
	u = t + base.I32_wrap_i64(int64(uint64(bM)>>(uint(g)%64)))
	aQ = u + base.I32_wrap_i64(int64(uint64(bN)>>(uint(g)%64)))
	bP = bO + base.I64_extend_i32_u(aQ)
	bQ = bP&j + bO
	ef = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	eg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	bR = ef * eg
	bS = bQ&j + bR
	bT = bS&j + bR
	*(*uint32)(unsafe.Add(a, uint32(k)+12)) = uint32(bT)
	aR = base.B2i32(uint32(t) < uint32(aP)) + base.B2i32(uint32(u) < uint32(t)) + base.B2i32(uint32(aQ) < uint32(u))
	v = aR + base.I32_wrap_i64(int64(uint64(bP)>>(uint(g)%64)))
	w = v + base.I32_wrap_i64(int64(uint64(bQ)>>(uint(g)%64)))
	x = w + base.I32_wrap_i64(int64(uint64(bS)>>(uint(g)%64)))
	aS = x + base.I32_wrap_i64(int64(uint64(bT)>>(uint(g)%64)))
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	bV = base.I64_extend_i32_u(aS) + bU*bU
	eh = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	ei = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bW = eh * ei
	bX = bV&j + bW
	bY = bX&j + bW
	*(*uint32)(unsafe.Add(a, uint32(k)+16)) = uint32(bY)
	ej = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	ek = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	bZ = ej * ek
	aT = base.B2i32(uint32(v) < uint32(aR)) + base.B2i32(uint32(w) < uint32(v)) + base.B2i32(uint32(x) < uint32(w)) + base.B2i32(uint32(aS) < uint32(x))
	y = aT + base.I32_wrap_i64(int64(uint64(bV)>>(uint(g)%64)))
	z = y + base.I32_wrap_i64(int64(uint64(bX)>>(uint(g)%64)))
	aU = z + base.I32_wrap_i64(int64(uint64(bY)>>(uint(g)%64)))
	b0 = bZ + base.I64_extend_i32_u(aU)
	b1 = b0&j + bZ
	*(*uint32)(unsafe.Add(a, uint32(k)+20)) = uint32(b1)
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	aV = base.B2i32(uint32(y) < uint32(aT)) + base.B2i32(uint32(z) < uint32(y)) + base.B2i32(uint32(aU) < uint32(z))
	A = aV + base.I32_wrap_i64(int64(uint64(b0)>>(uint(g)%64)))
	aW = A + base.I32_wrap_i64(int64(uint64(b1)>>(uint(g)%64)))
	b3 = b2*b2 + base.I64_extend_i32_u(aW)
	*(*uint32)(unsafe.Add(a, uint32(k)+24)) = uint32(b3)
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = base.I32_wrap_i64(int64(uint64(b3)>>(uint(g)%64))) + (base.B2i32(uint32(A) < uint32(aV)) + base.B2i32(uint32(aW) < uint32(A)))
	goto c
l:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn14425(m, dN, dO, i, r)
	a = m.M
	goto c
m:
	bp = bo
	goto n
o:
	az = ay
	goto p
q:
	bq = 8
	goto r
s:
	aB = aA
	goto t
u:
	br = 4
	goto v
w:
	aD = aC
	goto x
y:
	bs = 2
	goto z
A:
	bt = aE
	goto B
C:
	dP = Fn14345(m, o, int32(4)<<(uint(bu)%32))
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == 0 {
		n = l
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(h)))
	dS = *(*int32)(unsafe.Add(a, uint32(l1)))
	dT = *(*int32)(unsafe.Add(a, uint32(o)))
	Fn14426(m, dR, dS, i, dT)
	a = m.M
	goto c
D:
	dZ = Fn14344(m, l0, h)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		n = l
		goto b
	}
	goto E
F:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if bv != 0 {
		goto H
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	bw = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = bw
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	p = *(*int32)(unsafe.Add(a, uint32(d2+bw<<2)))
	if uint32(aF) <= uint32(p) {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	q = aF - p
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = bx - q
	aG = 1
	aH = (bx - aG) & 15
	if q&aG == 0 {
		aI = q
		aJ = aH
		goto f
	}
	by = 1
	bz = q - by
	if aH != 0 {
		aI = bz
		aJ = aH - by
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d4
	aI = bz
	aJ = 15
f:
	if aF == p+aG {
		goto e
	}
	aK = aJ
	bA = aI
I:
	if aK == 0 {
		goto J
	}
	aL = aK - 1
K:
	if aL != 0 {
		goto L
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d8
	bB = 15
M:
	bC = bA - 2
	if bC != 0 {
		aK = bB
		bA = bC
		goto I
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = p
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = bv - 1
	goto d
J:
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = d6
	aL = 15
	goto K
L:
	bB = aL - 1
	goto M
}
func Fn14435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, k, l, r, s, t, n, u, o, v, e, w, b, x int32
	var f, g, y, z, A, B, d, h, p, q int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l1) <= uint32(c) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(k) {
		goto f
	}
	if 1610612733 <= uint32(l1) {
		goto g
	}
	o = 3
	v = base.I32_div_u_s(l1+o, o)
	e = v << 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if w&1 != 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = Fn15842(m, z, k, e, 8978226, 132)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = A
c:
	if d != 0 {
		h = d
		goto d
	}
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return l1
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto b
	}
	j = c - l1
	if j == 0 {
		goto b
	}
	base.MemoryFill(m, l1+i, int32(0), j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return l1
f:
	l = l1 - c
	if l == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryFill(m, r+c, int32(0), l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return l1
g:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8978226, 125, 8688852)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 7, 524550, n, n)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = l1 - p
	if q == 0 {
		goto b
	}
	base.MemoryFill(m, h+p, int32(0), q)
	goto b
h:
	b = Fn15838(m, e, 8978226, 60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		d = b
		goto c
	}
	if b == 0 {
		d = b
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto i
	}
j:
	Fn15848(m, f, g, 8978226, 64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = b
	goto d
i:
	base.MemoryCopy(m, b, f, g)
	goto j
}
func Fn14525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aG, b, A, B, aH, l, aI, C, aJ, D, aK, E, aL, n, aM, F int32
	var aN, G, aO, g, c, aP, h, H, i, I, J, u, K, L, N, O int32
	var aQ, aR, P, Q, aS, aT, R, aU, aV, d, f, S, T, v, U, V int32
	var W, X, aW, aX, Y, Z, aY, aZ, aa, a0, a1, e, ab, p, o int32
	var ac, a2, a3, j, a4, ad, a5, a6, k, a7, w, q, ae, af, ag, ah int64
	var ai, x, aj, ak, al, am, an, r, ao, ap, aq, y, s, ar, as, at int64
	var au, av, z, aw, ax, ay, az, aA, t, aB, aC, aD, a8, a9, aE, aF int64
	var ba int64
	_, _ = aI, aM
	aG = m.G0
	b = aG - 112
	m.G0 = b
	if l2 == 0 {
		goto i
	}
	aK = Fn14522(m, b+56, l2)
	a = m.M
	if aK != 0 {
		goto e
	}
	o = 0
c:
	m.G0 = b + 112
	return o
e:
	if l3 == 0 {
		goto j
	}
	aO = Fn14522(m, b+8, l3)
	a = m.M
	if aO != 0 {
		goto f
	}
	o = 0
	goto c
i:
	A = 8
	B = b + A
	aH = m.G0
	l = aH - 16
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	ac = 1000000000
	aI = Fn27713(m, 0, ac, l+A)
	a = m.M
	a2 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	a3 = base.I64_div_u_s(a2, ac)
	if B != 0 {
		goto k
	}
l:
	m.G0 = l + 16
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	C = b + 56
	a4 = *(*int64)(unsafe.Add(a, uint32(b+8)))
	aJ = Fn14514(m, a4, C)
	a = m.M
	if aJ != 0 {
		goto m
	}
	D = 0
n:
	if D != 0 {
		goto e
	}
	o = 0
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(B))) = a3
	goto l
m:
	D = C
	goto n
f:
	g = b + 56
	c = 0
	aP = m.G0
	h = aP - 16
	m.G0 = h
	H = 8
	i = b + H
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	w = base.I64_extend_i32_s(I) + 1900
	if 9999 < uint64(w) {
		d = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if J <= 0 {
		d = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+16))
	q = base.I64_extend_i32_s(u) + 1
	if 12 < uint64(q) {
		d = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = int64(1) << (uint(q) % 64)
	if ae&5546 != 0 {
		x = 31
		goto g
	}
	if ae&2640 == 0 {
		goto o
	}
	x = 30
g:
	aj = base.I64_extend_i32_s(J)
	if uint64(x) < uint64(aj) {
		d = c
		goto a
	}
	if 59 < K {
		d = c
		goto a
	}
	if 59 < L {
		d = c
		goto a
	}
	if 23 < N {
		d = c
		goto a
	}
	ak = base.I64_extend_i32_s(K)
	al = base.I64_extend_i32_s(L)
	am = base.I64_extend_i32_s(N)
	if ak|(al|am) < 0 {
		d = c
		goto a
	}
	P = 1
	if P < u {
		goto p
	}
	an = 9
q:
	Q = 2
	aS = base.I32_div_u_s((base.I32_wrap_i64(an+q)*153+Q)&65535, int32(5))
	r = w - base.I64_extend_i32_u(base.B2i32(u < Q))
	if r < 0 {
		goto r
	}
	ao = r
s:
	aT = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(ao)), int32(400))
	ap = base.I64_extend16_s(base.I64_extend_i32_u(aT))
	aq = ap*-400 + r
	R = base.I32_extend16_s(base.I32_wrap_i64(aq))
	aU = base.I32_div_s(R, int32(4))
	aV = base.I32_div_s(R, int32(-100))
	*(*int64)(unsafe.Add(a, uint32(h+H))) = am*3600 + al*60 + ak + (aj+base.I64_extend_i32_u(aS)+ap*146097+aq*365+base.I64_extend16_s(base.I64_extend_i32_u(aU))+base.I64_extend16_s(base.I64_extend_i32_u(aV)))*86400 - 62162121600
	d = P
a:
	if d == 0 {
		p = c
		goto d
	}
	f = 0
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = base.I64_extend_i32_s(S) + 1900
	if 9999 < uint64(y) {
		e = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if T <= 0 {
		e = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	s = base.I64_extend_i32_s(v) + 1
	if 12 < uint64(s) {
		e = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = int64(1) << (uint(s) % 64)
	if ar&5546 != 0 {
		z = 31
		goto h
	}
	if ar&2640 == 0 {
		goto t
	}
	z = 30
h:
	aw = base.I64_extend_i32_s(T)
	if uint64(z) < uint64(aw) {
		e = f
		goto b
	}
	if 59 < U {
		e = f
		goto b
	}
	if 59 < V {
		e = f
		goto b
	}
	if 23 < W {
		e = f
		goto b
	}
	ax = base.I64_extend_i32_s(U)
	ay = base.I64_extend_i32_s(V)
	az = base.I64_extend_i32_s(W)
	if ax|(ay|az) < 0 {
		e = f
		goto b
	}
	Y = 1
	if Y < v {
		goto u
	}
	aA = 9
v:
	Z = 2
	aY = base.I32_div_u_s((base.I32_wrap_i64(aA+s)*153+Z)&65535, int32(5))
	t = y - base.I64_extend_i32_u(base.B2i32(v < Z))
	if t < 0 {
		goto w
	}
	aB = t
x:
	aZ = base.I32_div_s(base.I32_extend16_s(base.I32_wrap_i64(aB)), int32(400))
	aC = base.I64_extend16_s(base.I64_extend_i32_u(aZ))
	aD = aC*-400 + t
	aa = base.I32_extend16_s(base.I32_wrap_i64(aD))
	a0 = base.I32_div_s(aa, int32(4))
	a1 = base.I32_div_s(aa, int32(-100))
	*(*int64)(unsafe.Add(a, uint32(h))) = az*3600 + ay*60 + ax + (aw+base.I64_extend_i32_u(aY)+aC*146097+aD*365+base.I64_extend16_s(base.I64_extend_i32_u(a0))+base.I64_extend16_s(base.I64_extend_i32_u(a1)))*86400 - 62162121600
	e = Y
b:
	if e == 0 {
		p = c
		goto d
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(h)))
	aE = a8 - a9
	aF = base.I64_div_s(aE, int64(86400))
	if l1 != 0 {
		goto y
	}
z:
	ab = 1
	if l0 == 0 {
		p = ab
		goto d
	}
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(aF)
	p = ab
d:
	m.G0 = h + 16
	o = p
	goto c
j:
	E = b + 104
	aL = m.G0
	n = aL - 16
	m.G0 = n
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	ad = 1000000000
	aM = Fn27713(m, 0, ad, n+8)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	a6 = base.I64_div_u_s(a5, ad)
	if E != 0 {
		goto A
	}
B:
	m.G0 = n + 16
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	F = b + 8
	a7 = *(*int64)(unsafe.Add(a, uint32(b+104)))
	aN = Fn14514(m, a7, F)
	a = m.M
	if aN != 0 {
		goto C
	}
	G = 0
D:
	if G != 0 {
		goto f
	}
	o = 0
	goto c
A:
	*(*int64)(unsafe.Add(a, uint32(E))) = a6
	goto B
C:
	G = F
	goto D
o:
	if q != 2 {
		d = c
		goto a
	}
	af = 28
	O = base.I32_wrap_i64(w) & 65535
	aQ = base.I32_rem_u_s(O, int32(100))
	if aQ != 0 {
		goto E
	}
	ag = af
F:
	if I&3 != 0 {
		goto G
	}
	ah = ag
H:
	aR = base.I32_rem_u_s(O, int32(400))
	if aR != 0 {
		goto I
	}
	ai = 29
J:
	x = ai
	goto g
E:
	ag = 29
	goto F
G:
	ah = af
	goto H
I:
	ai = ah
	goto J
p:
	an = 65533
	goto q
r:
	ao = r + 65137
	goto s
t:
	if s != 2 {
		e = f
		goto b
	}
	as = 28
	X = base.I32_wrap_i64(y) & 65535
	aW = base.I32_rem_u_s(X, int32(100))
	if aW != 0 {
		goto K
	}
	at = as
L:
	if S&3 != 0 {
		goto M
	}
	au = at
N:
	aX = base.I32_rem_u_s(X, int32(400))
	if aX != 0 {
		goto O
	}
	av = 29
P:
	z = av
	goto h
K:
	at = 29
	goto L
M:
	au = as
	goto N
O:
	av = au
	goto P
u:
	aA = 65533
	goto v
w:
	aB = t + 65137
	goto x
y:
	ba = aE - aF*86400
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(ba)
	goto z
}
func Fn14550(m *base.Module, l0 int32) {
	a := m.M
	var H, b, q, I, r, d, n, h, J, K, L, i, s, N, t, u int32
	var O, v, w, P, x, e, o, j, Q, R, S, k, T, y, z, U int32
	var A, V, B, W, C, f, p, l, X, Y, Z, g, aa, ab, ac, D int32
	var E, ad, F, G, ae, af, ag, c int32
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 3 < H {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	r = I
i:
	if 0 < r {
		goto j
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	x = P
m:
	if x <= 0 {
		goto c
	}
	e = 0
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = 0
	if o == j {
		k = j
		goto d
	}
	if e < 0 {
		k = j
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q <= e {
		k = j
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R+e<<2)))
	k = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if T != 1 {
		goto o
	}
	c = 4
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
b:
	return
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < V {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	C = W
q:
	if 0 < C {
		goto r
	}
s:
	G = 2
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ae != 0 {
		c = G
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af != 0 {
		c = G
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 2 {
		goto b
	}
	c = 0
	goto a
h:
	r = -1
	goto i
j:
	d = 0
t:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 0
	if n == h {
		i = h
		goto e
	}
	if d < 0 {
		i = h
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if J <= d {
		i = h
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K+d<<2)))
	i = L
e:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	switch s - 3 {
	case 0:
		goto u
	case 1:
		c = s
		goto a
	default:
	}
g:
	t = d + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	v = O
w:
	if t < v {
		d = t
		goto t
	}
	goto k
u:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 < N {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	goto g
v:
	v = -1
	goto w
l:
	x = -1
	goto m
o:
	y = e + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	A = U
y:
	if y < A {
		e = y
		goto n
	}
	goto c
x:
	A = -1
	goto y
z:
	c = 3
	goto a
p:
	C = -1
	goto q
r:
	f = 0
A:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = 0
	if p == l {
		g = l
		goto f
	}
	if f < 0 {
		g = l
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if X <= f {
		g = l
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+f<<2)))
	g = Z
f:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	switch aa {
	case 0:
		goto B
	default:
	case 3, 4, 5:
		goto z
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
D:
	D = f + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ad
F:
	if D < F {
		f = D
		goto A
	}
	goto s
B:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == 0 {
		goto D
	}
	goto C
E:
	F = -1
	goto F
}
func Fn14754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, b, f, o, g, s, t, c, u, v, w, p, x, y, q int32
	var z, A, B, C, D, E, F, h, G, H, I, J, K, d, L, N int32
	var O, P, Q, R, i, S, j, k, l, T, U, n int32
	e = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = b + 12
	o = b + 8
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if o == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
b:
	c = Fn14783(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch y - 6 {
	case 0:
		goto h
	default:
	case 10:
		goto i
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8985643, 805, 8593657)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 16, 142, i, i)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = i
c:
	k = j
	l = c
d:
	Fn14757(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14786(m, k)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	n = 0
e:
	m.G0 = b + 16
	return n
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = -1
	goto b
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8985643, 777, 8593657)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 16, 524304, p, p)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	l = e
	goto d
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = Fn16077(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = Fn14666(m, l1, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	N = Fn14773(m, c, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		j = d
		goto c
	}
	Fn14786(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = c
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	B = Fn14734(m, b+4, b, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8985643, 787, 8593657)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, 142, h, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = h
	l = H
	goto d
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = D
	goto e
j:
	j = 0
	goto c
}
func Fn14812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, b, e, u, c, j, v, k, w, x, f, y, z, A, l, g int32
	var B, C, h, n, o, p, q, r, D, E, F, G, s, H, I, J int32
	var i, K, d int32
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != u {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto e
	}
	if c != j {
		goto c
	}
e:
	if l3 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e != v {
		goto c
	}
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if k == 0 {
		goto b
	}
	if c == k {
		goto b
	}
c:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1154, 8701962)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 16, 101, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = f
d:
	m.G0 = b + 16
	return d
b:
	if l2|l4 == 0 {
		goto f
	}
	l = 0
	if l5 == l {
		goto g
	}
	h = l5
	n = l
	o = e
h:
	p = 0
	q = base.B2i32(l3 != p) & base.B2i32(l4 != p)
	r = *(*int32)(unsafe.Add(a, uint32(o)+116))
	if r != 0 {
		goto i
	}
	F = Fn14822(m, l0, l1, l2, q, b+12, b+8, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = F
j:
	Fn14316(m, n)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		d = s
		goto d
	}
a:
	return 0
f:
	z = Fn14804(m, l0, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
	goto d
k:
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8987316, 1166, 8701962)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 16, 786691, i, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = i
	goto d
g:
	g = Fn14315(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = g
	n = g
	o = C
	goto h
i:
	D = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, q, b+12, b+8, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	s = D
	goto j
}
func Fn14874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Y, Z, b, aa, e, ab, ac, ad, ae, c, af, ag, ah, ai, y int32
	var z, aj, ak, al, A, B, am, an, ao, ap, aq, ar, as, C, at, au int32
	var av, aw, ax, ay, az, aA, D, aB, aC, aD, aE, d, E, aF, F, j int32
	var aG, f, G, g, k, l, H, I, aH, aI, n, o, p, J, aJ, aK int32
	var q, aL, aM, K, L, aN, aO, N, aP, O, aQ, P, r, aR, h, Q int32
	var i, s, t, R, S, aS, aT, u, v, w, T, aU, aV, x, aW, aX int32
	var U, V, W, aY int32
	_, _ = ac, ag
	X = m.G0
	m.G0 = X - 32
	Y = m.G0
	if Y < 0 {
		goto j
	}
	Fn14317(m, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = Fn14319(m, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Fn14319(m, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn14960(m, 8981101, 1438, 8543041)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	N = 0
	Fn14961(m, 16, 524291, N, N)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	if l2 != 0 {
		goto k
	}
d:
	W = 0
l:
	aY = m.G0
	m.G0 = aY + 32
	return W
j:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
c:
	ac = Fn14963(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn14681(m, b, ae, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn14964(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c == 0 {
		goto m
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ai == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+144))
	if z != 0 {
		goto n
	}
	A = y
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(A)+128))
	an = m.T0[am].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, B, B, b, l2)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an == 0 {
		d = c
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+132))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, b, l2)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar == 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+128))
	av = m.T0[au].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, C, C, e, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		d = c
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+128))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, e, b, l2)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az == 0 {
		d = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	aD = m.T0[aC].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, D, D, e, l2)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 0
m:
	d = 1
b:
	if l2 != 0 {
		goto p
	}
e:
	W = d
	goto l
n:
	aj = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b, b, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == 0 {
		d = c
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = al
	goto o
p:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if E != 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = aF - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = F
	j = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = *(*int32)(unsafe.Add(a, uint32(aG+F<<2)))
	if uint32(j) <= uint32(f) {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = j - f
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = G - g
	k = 1
	l = (G - k) & 15
	if g&k == 0 {
		n = g
		o = l
		goto g
	}
	H = 1
	I = g - H
	if l != 0 {
		n = I
		o = l - H
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aI
	n = I
	o = 15
g:
	if j == f+k {
		goto f
	}
	p = o
	J = n
r:
	if p == 0 {
		goto s
	}
	q = p - 1
t:
	if q != 0 {
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aM
	K = 15
v:
	L = J - 2
	if L != 0 {
		p = K
		J = L
		goto r
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = f
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = E - 1
	goto e
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aK
	q = 15
	goto t
u:
	K = q - 1
	goto v
k:
	O = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if O != 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	P = aQ - 1
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = P
	r = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	h = *(*int32)(unsafe.Add(a, uint32(aR+P<<2)))
	if uint32(r) <= uint32(h) {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	i = r - h
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = Q - i
	s = 1
	t = (Q - s) & 15
	if i&s == 0 {
		u = i
		v = t
		goto i
	}
	R = 1
	S = i - R
	if t != 0 {
		u = S
		v = t - R
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aT
	u = S
	v = 15
i:
	if r == h+s {
		goto h
	}
	w = v
	T = u
x:
	if w == 0 {
		goto y
	}
	x = w - 1
z:
	if x != 0 {
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aX
	U = 15
B:
	V = T - 2
	if V != 0 {
		w = U
		T = V
		goto x
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = h
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = O - 1
	goto d
y:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+320))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = aV
	x = 15
	goto z
A:
	U = x - 1
	goto B
}
func Fn15164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, bC, d, g, h, E, F, G, bD, ap, bE, H, q, aq, ar, as int32
	var I, at, au, J, K, av, aw, L, N, ax, O, P, ay, Q, R, az int32
	var aA, aB, aC, aD, aE, aF, aG, bF, S, aH, aI, T, aJ, U, V, aK int32
	var W, X, aL, Y, Z, aM, aN, aa, bG, bH, aO, bI, aP, e, i, ab int32
	var bJ, b, aQ, aR, r, s, bK, bL, j, k, c, ac, aS, ad, aT, l int32
	var n, aU, aV, ae, aW, aX, af, aY, aZ, a0, a1, a2, t, bM, a3, ag int32
	var a4, ah, a5, ai, a6, a7, a8, a9, ba, u, bb, bN, v, bc, bd, aj int32
	var ak, w, be, bf, bO, x, bg, bh, bP, y, bi, bj, bk, bl, o, bm int32
	var bQ, z, bn, al, am, A, bo, bp, bR, B, bq, br, bS, C, bs, bt int32
	var bu, f, bv, bT, bU, bV, D, bw, bW, bX, bx, bY, bZ, an, b0, b1 int32
	var by, b2, b3, ao, b4, b5, bz, b6, b7, bA, bB int32
	p = 0
	bC = m.G0
	d = bC - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	g = d + 12
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == p {
		goto g
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = F - 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bD&4 != 0 {
		goto h
	}
	if F == 0 {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(bF+G<<2)))
	aH = 0
	aI = 16
	T = int32(uint32(S) >> (uint(aI) % 32))
	if T != 0 {
		goto j
	}
	aJ = aH
k:
	if T != 0 {
		goto l
	}
	U = S
m:
	V = int32(uint32(U) >> 8)
	if V != 0 {
		goto n
	}
	aK = 0
o:
	if V != 0 {
		goto p
	}
	W = U
q:
	X = int32(uint32(W) >> 4)
	if X != 0 {
		goto r
	}
	aL = 0
s:
	if X != 0 {
		goto t
	}
	Y = W
u:
	Z = int32(uint32(Y) >> 2)
	if Z != 0 {
		goto v
	}
	aM = 0
w:
	if Z != 0 {
		goto x
	}
	aN = Y
y:
	aa = G<<5 | base.B2i32(S != aH) | aJ | aK | aL | aM + base.B2i32(1 < uint32(aN))
d:
	if 32769 <= aa {
		goto z
	}
	aP = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(aP)))
	ab = 0
	bJ = m.G0
	b = bJ - 16
	if e != 0 {
		goto A
	}
	aQ = ab
B:
	if aQ == 0 {
		goto C
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if bK&4 == 0 {
		goto D
	}
E:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j < k {
		goto F
	}
	c = k
G:
	if c <= 0 {
		u = ab
		goto H
	}
	ac = s
	aS = ab
	ad = r
	aT = c
I:
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	aU = l ^ n
	aV = 31
	ae = (l - n ^ n | aU ^ l) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae
	aW = -1
	aX = ae ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aX
	af = (n ^ (l ^ (n - l) | aU)) >> (uint(aV) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	aY = af ^ aW
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY
	aZ = 1
	a0 = aY&(ae|aS&aX) | af&aZ
	a1 = 4
	a2 = aT - aZ
	if a2 != 0 {
		ac = ac + a1
		aS = a0
		ad = ad + a1
		aT = a2
		goto I
	}
	u = a0
H:
	if j <= k {
		o = u
		goto f
	}
	bb = j - c
	if bb&1 != 0 {
		goto J
	}
	aj = u
	ak = c
K:
	if bb == 1 {
		o = aj
		goto f
	}
	w = s + ak<<2
	be = j - ak
	bf = aj
L:
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if bO != 0 {
		goto M
	}
	x = -1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	bg = -1
	bh = x ^ bg
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	bP = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if bP != 0 {
		goto O
	}
	y = bg
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	bi = y ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	bj = 1
	bk = bi&bj | y&(bh&bj|bf&x)
	bl = be - 2
	if bl != 0 {
		w = w + 8
		be = bl
		bf = bk
		goto L
	}
	o = bk
f:
	if k <= j {
		f = o
		goto b
	}
	bm = k - c
	if bm&1 != 0 {
		goto Q
	}
	al = o
	am = c
R:
	if bm == 1 {
		f = al
		goto b
	}
	A = r + am<<2
	bo = k - am
	bp = al
S:
	bR = *(*int32)(unsafe.Add(a, uint32(A)))
	if bR != 0 {
		goto T
	}
	B = -1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	bq = -1
	br = B ^ bq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	bS = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if bS != 0 {
		goto V
	}
	C = bq
W:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	bs = C ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	bt = bs | C&(br|bp&B)
	bu = bo - 2
	if bu != 0 {
		A = A + 8
		bo = bu
		bp = bt
		goto S
	}
	f = bt
b:
	bv = f
X:
	if 0 <= bv {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bT | 36
	D = 1
c:
	if D != 0 {
		goto Y
	}
	bB = p
Z:
	m.G0 = d + 16
	return bB
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	D = 1
	goto c
h:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < ap {
		goto aa
	}
	aF = E
ab:
	if F != 0 {
		goto ac
	}
	aG = 0
ad:
	aa = aG
	goto d
aa:
	bE = *(*int32)(unsafe.Add(a, uint32(h)))
	H = bE
	q = G
	aq = E
	ar = ap
	as = E
ae:
	if q != 0 {
		goto af
	}
	I = -1
ag:
	at = 0
	au = 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	K = int32(uint32(J) >> (uint(au) % 32))
	if K != 0 {
		goto ah
	}
	av = at
ai:
	aw = 0
	if K != 0 {
		goto aj
	}
	L = J
ak:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto al
	}
	ax = aw
am:
	if N != 0 {
		goto an
	}
	O = L
ao:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto ap
	}
	ay = 0
aq:
	if P != 0 {
		goto ar
	}
	Q = O
as:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto at
	}
	az = 0
au:
	if R != 0 {
		goto av
	}
	aA = Q
aw:
	if q != 0 {
		goto ax
	}
	aB = av | base.B2i32(J != aw) | ax | ay | az + base.B2i32(1 < uint32(aA))
ay:
	aC = (I^-1)&32 + aq + aB
	aD = 1
	aE = ar - aD
	if aE != 0 {
		H = H + 4
		q = q - aD
		aq = aC
		ar = aE
		as = I
		goto ae
	}
	aF = aC
	goto ab
af:
	I = as
	goto ag
ah:
	av = au
	goto ai
aj:
	L = K
	goto ak
al:
	ax = 8
	goto am
an:
	O = N
	goto ao
ap:
	ay = 4
	goto aq
ar:
	Q = P
	goto as
at:
	az = 2
	goto au
av:
	aA = R
	goto aw
ax:
	aB = at
	goto ay
ac:
	aG = aF
	goto ad
i:
	aa = 0
	goto d
j:
	aJ = aI
	goto k
l:
	U = T
	goto m
n:
	aK = 8
	goto o
p:
	W = V
	goto q
r:
	aL = 4
	goto s
t:
	Y = X
	goto u
v:
	aM = 2
	goto w
x:
	aN = Z
	goto y
z:
	Fn14959(m)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	Fn14960(m, 8981636, 277, 8407638)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aO = 0
	Fn14961(m, 5, 103, aO, aO)
	a = m.M
	bI = m.ExcPending
	if bI == 0 {
		*(*int32)(unsafe.Add(a, uint32(g))) = 260
		D = 0
		goto c
	}
a:
	return 0
e:
	bU = Fn15687(m, aP, l1, g)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	D = bU
	goto c
A:
	aQ = i
	goto B
C:
	aR = 0
	bv = base.B2i32(e == aR) - base.B2i32(i == aR)
	goto X
az:
	t = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a3 = t - bM
	if a3 != 0 {
		f = a3
		goto b
	}
	ag = 0
	if t <= ag {
		f = ag
		goto b
	}
	a4 = t<<2 - 4
	ah = a4 + r
	a5 = t + 1
	ai = s + a4
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a6 == a7 {
		goto aB
	}
	if uint32(a7) < uint32(a6) {
		goto aC
	}
	ba = -1
aD:
	f = ba
	goto b
D:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bL&4 == 0 {
		goto az
	}
	goto E
F:
	c = j
	goto G
aB:
	a8 = 4
	a9 = a5 - 1
	if 2 <= a9 {
		ah = ah - a8
		a5 = a9
		ai = ai - a8
		goto aA
	}
	f = ag
	goto b
aC:
	ba = 1
	goto aD
J:
	bN = *(*int32)(unsafe.Add(a, uint32(s+c<<2)))
	if bN != 0 {
		goto aE
	}
	v = -1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	bc = v ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	bd = 1
	aj = bc&bd | v&u
	ak = c + bd
	goto K
aE:
	v = 0
	goto aF
M:
	x = 0
	goto N
O:
	y = 0
	goto P
Q:
	bQ = *(*int32)(unsafe.Add(a, uint32(r+c<<2)))
	if bQ != 0 {
		goto aG
	}
	z = -1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	bn = z ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bn
	al = bn | z&o
	am = c + 1
	goto R
aG:
	z = 0
	goto aH
T:
	B = 0
	goto U
V:
	C = 0
	goto W
Y:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bw&1 != 0 {
		goto aI
	}
	an = bw
aJ:
	if an&2 != 0 {
		goto aK
	}
	ao = an
aL:
	if ao&4 != 0 {
		goto aM
	}
	bA = ao
aN:
	bB = base.B2i32(bA == 0)
	goto Z
aI:
	Fn14959(m)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn14960(m, 8981636, 252, 8419018)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bx = 0
	Fn14961(m, 5, 124, bx, bx)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = bZ
	goto aJ
aK:
	Fn14959(m)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	Fn14960(m, 8981636, 254, 8419018)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	by = 0
	Fn14961(m, 5, 123, by, by)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = b3
	goto aL
aM:
	Fn14959(m)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Fn14960(m, 8981636, 256, 8419018)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	bz = 0
	Fn14961(m, 5, 122, bz, bz)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bA = b7
	goto aN
}
func Fn15170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, bc, b, af, ag, bd, e, be, l, n, o, bf, ah, bg, p, h int32
	var ai, aj, ak, q, al, am, r, s, an, ao, t, u, ap, v, w, aq int32
	var x, y, ar, as, at, au, av, aw, ax, ay, bh, z, az, aA, A, aB int32
	var B, C, aC, D, E, aD, F, G, aE, aF, i, c, f, H, I, J int32
	var bi, aG, bj, K, j, aH, aI, aJ, L, aK, aL, N, O, aM, aN, P int32
	var Q, aO, R, S, aP, T, U, aQ, aR, aS, aT, aU, aV, aW, aX, bk int32
	var V, aY, aZ, W, a0, X, Y, a1, Z, aa, a2, ab, ac, a3, a4, ad int32
	var a5, bl, bm, a6, bn, ae, bo, bp, a7, bq, k, br, bs, bt, a8, bu int32
	var bv, bw, a9, ba, bx, by, bb, bz, g int32
	d = 0
	bc = m.G0
	b = bc - 16
	m.G0 = b
	af = 8
	Fn15692(m, l0+af, b+af, d, d)
	a = m.M
	ag = b + 12
	if ag != 0 {
		goto h
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if be == 0 {
		goto c
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = n - 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if bf&4 != 0 {
		goto j
	}
	if n == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(bh+o<<2)))
	az = 0
	aA = 16
	A = int32(uint32(z) >> (uint(aA) % 32))
	if A != 0 {
		goto l
	}
	aB = az
m:
	if A != 0 {
		goto n
	}
	B = z
o:
	C = int32(uint32(B) >> 8)
	if C != 0 {
		goto p
	}
	aC = 0
q:
	if C != 0 {
		goto r
	}
	D = B
s:
	E = int32(uint32(D) >> 4)
	if E != 0 {
		goto t
	}
	aD = 0
u:
	if E != 0 {
		goto v
	}
	F = D
w:
	G = int32(uint32(F) >> 2)
	if G != 0 {
		goto x
	}
	aE = 0
y:
	if G != 0 {
		goto z
	}
	aF = F
A:
	i = o<<5 | base.B2i32(z != az) | aB | aC | aD | aE + base.B2i32(1 < uint32(aF))
e:
	c = base.I32_div_s(i+7, int32(8))
	if uint32(i+14) < 15 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = I - 1
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if bi&4 != 0 {
		goto B
	}
	if I == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(bk+J<<2)))
	aY = 0
	aZ = 16
	W = int32(uint32(V) >> (uint(aZ) % 32))
	if W != 0 {
		goto D
	}
	a0 = aY
E:
	if W != 0 {
		goto F
	}
	X = V
G:
	Y = int32(uint32(X) >> 8)
	if Y != 0 {
		goto H
	}
	a1 = 0
I:
	if Y != 0 {
		goto J
	}
	Z = X
K:
	aa = int32(uint32(Z) >> 4)
	if aa != 0 {
		goto L
	}
	a2 = 0
M:
	if aa != 0 {
		goto N
	}
	ab = Z
O:
	ac = int32(uint32(ab) >> 2)
	if ac != 0 {
		goto P
	}
	a3 = 0
Q:
	if ac != 0 {
		goto R
	}
	a4 = ab
S:
	ad = J<<5 | base.B2i32(V != aY) | a0 | a1 | a2 | a3 + base.B2i32(1 < uint32(a4))
f:
	a5 = 14
	if uint32(a5) < uint32(ad+a5) {
		goto T
	}
c:
	Fn14959(m)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	Fn14960(m, 8972880, 431, 8767828)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	a6 = 0
	Fn14961(m, 5, 102, a6, a6)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	g = d
b:
	m.G0 = b + 16
	return g
h:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bd
	goto i
T:
	if l1 == 0 {
		goto d
	}
	if l3 == 0 {
		goto U
	}
	k = Fn15838(m, c, 8972880, 441)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	if k == 0 {
		goto V
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto W
	}
	bt = Fn14352(m, bs, k, c, 0, 1)
	a = m.M
	a8 = bt
X:
	if 0 <= a8 {
		ba = k
		goto g
	}
	Fn15841(m, k, 8972880, 453)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
Y:
	Fn14959(m)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	Fn14960(m, 8972880, 454, 8767828)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bb = 0
	Fn14961(m, 5, 106, bb, bb)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	g = d
	goto b
j:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < ah {
		goto Z
	}
	ax = l
aa:
	if n != 0 {
		goto ab
	}
	ay = 0
ac:
	i = ay
	goto e
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	p = bg
	h = o
	ai = l
	aj = ah
	ak = l
ad:
	if h != 0 {
		goto ae
	}
	q = -1
af:
	al = 0
	am = 16
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	s = int32(uint32(r) >> (uint(am) % 32))
	if s != 0 {
		goto ag
	}
	an = al
ah:
	ao = 0
	if s != 0 {
		goto ai
	}
	t = r
aj:
	u = int32(uint32(t) >> 8)
	if u != 0 {
		goto ak
	}
	ap = ao
al:
	if u != 0 {
		goto am
	}
	v = t
an:
	w = int32(uint32(v) >> 4)
	if w != 0 {
		goto ao
	}
	aq = 0
ap:
	if w != 0 {
		goto aq
	}
	x = v
ar:
	y = int32(uint32(x) >> 2)
	if y != 0 {
		goto as
	}
	ar = 0
at:
	if y != 0 {
		goto au
	}
	as = x
av:
	if h != 0 {
		goto aw
	}
	at = an | base.B2i32(r != ao) | ap | aq | ar + base.B2i32(1 < uint32(as))
ax:
	au = (q^-1)&32 + ai + at
	av = 1
	aw = aj - av
	if aw != 0 {
		p = p + 4
		h = h - av
		ai = au
		aj = aw
		ak = q
		goto ad
	}
	ax = au
	goto aa
ae:
	q = ak
	goto af
ag:
	an = am
	goto ah
ai:
	t = s
	goto aj
ak:
	ap = 8
	goto al
am:
	v = u
	goto an
ao:
	aq = 4
	goto ap
aq:
	x = w
	goto ar
as:
	ar = 2
	goto at
au:
	as = y
	goto av
aw:
	at = al
	goto ax
ab:
	ay = ax
	goto ac
k:
	i = 0
	goto e
l:
	aB = aA
	goto m
n:
	B = A
	goto o
p:
	aC = 8
	goto q
r:
	D = C
	goto s
t:
	aD = 4
	goto u
v:
	F = E
	goto w
x:
	aE = 2
	goto y
z:
	aF = G
	goto A
B:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < aG {
		goto ay
	}
	aW = H
az:
	if I != 0 {
		goto aA
	}
	aX = 0
aB:
	ad = aX
	goto f
ay:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	K = bj
	j = J
	aH = H
	aI = aG
	aJ = H
aC:
	if j != 0 {
		goto aD
	}
	L = -1
aE:
	aK = 0
	aL = 16
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = int32(uint32(N) >> (uint(aL) % 32))
	if O != 0 {
		goto aF
	}
	aM = aK
aG:
	aN = 0
	if O != 0 {
		goto aH
	}
	P = N
aI:
	Q = int32(uint32(P) >> 8)
	if Q != 0 {
		goto aJ
	}
	aO = aN
aK:
	if Q != 0 {
		goto aL
	}
	R = P
aM:
	S = int32(uint32(R) >> 4)
	if S != 0 {
		goto aN
	}
	aP = 0
aO:
	if S != 0 {
		goto aP
	}
	T = R
aQ:
	U = int32(uint32(T) >> 2)
	if U != 0 {
		goto aR
	}
	aQ = 0
aS:
	if U != 0 {
		goto aT
	}
	aR = T
aU:
	if j != 0 {
		goto aV
	}
	aS = aM | base.B2i32(N != aN) | aO | aP | aQ + base.B2i32(1 < uint32(aR))
aW:
	aT = (L^-1)&32 + aH + aS
	aU = 1
	aV = aI - aU
	if aV != 0 {
		K = K + 4
		j = j - aU
		aH = aT
		aI = aV
		aJ = L
		goto aC
	}
	aW = aT
	goto az
aD:
	L = aJ
	goto aE
aF:
	aM = aL
	goto aG
aH:
	P = O
	goto aI
aJ:
	aO = 8
	goto aK
aL:
	R = Q
	goto aM
aN:
	aP = 4
	goto aO
aP:
	T = S
	goto aQ
aR:
	aQ = 2
	goto aS
aT:
	aR = U
	goto aU
aV:
	aS = aK
	goto aW
aA:
	aX = aW
	goto aB
C:
	ad = 0
	goto f
D:
	a0 = aZ
	goto E
F:
	X = W
	goto G
H:
	a1 = 8
	goto I
J:
	Z = Y
	goto K
L:
	a2 = 4
	goto M
N:
	ab = aa
	goto O
P:
	a3 = 2
	goto Q
R:
	a4 = ac
	goto S
a:
	return 0
d:
	g = c
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ba
	goto d
aX:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c < 0 {
		goto aY
	}
	bw = Fn14352(m, bv, ae, c, 0, 1)
	a = m.M
	a9 = bw
aZ:
	if a9 < 0 {
		goto Y
	}
	ba = ae
	goto g
U:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto d
	}
	if uint32(c) <= uint32(l2) {
		goto aX
	}
	Fn14959(m)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	Fn14960(m, 8972880, 439, 8767828)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	a7 = 0
	Fn14961(m, 5, 129, a7, a7)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	g = d
	goto b
V:
	g = d
	goto b
W:
	a8 = -1
	goto X
aY:
	a9 = -1
	goto aZ
}
func Fn15882(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var b, g, h, i, j, k, l, n, c int64
	var o, x, e, y, z, A, B, p, d, q, r, s, t, u, v, w int32
	var f int32
	b = l1
	o = 0
	x = m.G0
	e = x - 16
	m.G0 = e
	if 8 < uint32(l2) {
		f = o
		goto b
	}
	y = Fn15868(m, l0, l2, e+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	if y == 0 {
		f = o
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = A + l2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B + l2
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if p == 0 {
		goto d
	}
	if l2 == 0 {
		c = b
		goto a
	}
	d = p + l2
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(d-q))) = uint8(b)
	g = int64(uint64(b) >> 8)
	if l2 == q {
		goto e
	}
	r = 2
	*(*uint8)(unsafe.Add(a, uint32(d-r))) = uint8(g)
	h = int64(uint64(b) >> 16)
	if l2 == r {
		goto f
	}
	s = 3
	*(*uint8)(unsafe.Add(a, uint32(d-s))) = uint8(h)
	i = int64(uint64(b) >> 24)
	if l2 == s {
		goto g
	}
	t = 4
	*(*uint8)(unsafe.Add(a, uint32(d-t))) = uint8(i)
	j = int64(uint64(b) >> 32)
	if l2 == t {
		goto h
	}
	u = 5
	*(*uint8)(unsafe.Add(a, uint32(d-u))) = uint8(j)
	k = int64(uint64(b) >> 40)
	if l2 == u {
		goto i
	}
	v = 6
	*(*uint8)(unsafe.Add(a, uint32(d-v))) = uint8(k)
	l = int64(uint64(b) >> 48)
	if l2 == v {
		goto j
	}
	w = 7
	*(*uint8)(unsafe.Add(a, uint32(d-w))) = uint8(l)
	n = int64(uint64(b) >> 56)
	if l2 == w {
		c = n
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d-8))) = uint8(n)
	c = 0
a:
	f = base.B2i32(c == 0)
b:
	m.G0 = e + 16
	return f
c:
	return 0
d:
	f = 1
	goto b
e:
	c = g
	goto a
f:
	c = h
	goto a
g:
	c = i
	goto a
h:
	c = j
	goto a
i:
	c = k
	goto a
j:
	c = l
	goto a
}
func Fn15910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, p, q, d, b, g, h, e, i, r, j, k, s, t, u, l int32
	var v, w, x, n, y, z, A, B, o, f, C int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto d
	}
	o = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	return o
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = C
	return 1
c:
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, c, l1, f)
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch p - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977195, 227, 8458778)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 15, 124, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Fn15917(m, c, z, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto b
	}
	o = 0
	goto e
f:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l1+l2-1))))
	d = q >> 7
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2) < uint32(b) {
		goto h
	}
	h = l1 + b
	if l2 != b {
		goto i
	}
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h-1))))
	if 0 <= base.I32_extend8_s(s^d) {
		f = b
		goto c
	}
k:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8977195, 156, 8607935)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 15, 126, l, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	return 0
h:
	g = b - l2
	if g != 0 {
		goto l
	}
m:
	f = l2
	goto c
l:
	base.MemoryFill(m, l2+c, d, g)
	goto m
i:
	e = h
	i = l2 - b
n:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != d&255 {
		goto k
	}
	j = 1
	k = i - j
	if k != 0 {
		e = e + j
		i = k
		goto n
	}
	goto j
a:
	return 0
}
func Fn16117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, p, i, e, q, r, f, s, b, c, t, u, v, j, w int32
	var x, k, y, l, z, g, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, n, S, T, h int32
	if l0 != 0 {
		goto d
	}
	d = 23438188
e:
	if l1 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	i = p
	e = 0
g:
	if l2 == 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = r
i:
	s = m.G0
	b = s - 80
	m.G0 = b
	c = Fn14131(m, 23538320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn14046(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto j
	}
	l = Fn16067(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		goto b
	}
	g = Fn14131(m, 23328344)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
	B = Fn16962(m, i, d, b, b+76)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14960(m, 8986932, 86, 8425064)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 39, 102, n, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	Fn16095(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	h = 0
c:
	m.G0 = b + 80
	return h
d:
	d = l0
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	i = o
	e = l1 + 4
	goto g
h:
	f = 0
	goto i
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8986932, 59, 8425064)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 39, 120, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	E = Fn14081(m, c+8, b, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = Fn15032(m, G, H, b, b+76, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = Fn14081(m, c+24, b, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto b
	}
	if e == 0 {
		h = c
		goto c
	}
	O = Fn14080(m, c+40, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto b
	}
	h = c
	goto c
}
func Fn16207(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, p, b, e, q, r, s, t, u, v, h, w, c, x, y, z int32
	var i, A, B, C, D, j, E, k, F, G, H, I, l, J, n, K int32
	var L, N, O, o, P, Q, R, f, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, g int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn16077(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn16069(m, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = Fn15505(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		g = d
		goto c
	}
	c = Fn15015(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	B = Fn15109(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	j = D
f:
	if e == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = E
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	G = Fn15475(m, c, b+12, B, j, k, F, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = Fn14121(m, I, b+8, 23542512)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto b
	}
	K = Fn15480(m, c, n, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, N, 8976244, 953)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	P = Fn15482(m, c, o, b+4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P <= 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = Fn15838(m, R, 8976244, 957)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f == 0 {
		goto b
	}
	T = Fn15482(m, c, f, b+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= 0 {
		goto b
	}
	Fn15016(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn14085(m, W, X, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = 1
c:
	m.G0 = b + 16
	return g
a:
	return 0
b:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15841(m, aa, 8976244, 970)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15016(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = d
	goto c
d:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8976244, 936, 8676632)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 33, 524294, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	j = 0
	goto f
g:
	k = 0
	goto h
}
func Fn16564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, g, b, u, v, k, w, x, i, y, d, h, z, A, B, e int32
	var l, n, o, c, p, C, D, E, F, G, H, I, J, j, K, L int32
	var q, N, r, O, s, P, Q, R, S, T, f int32
	t = m.G0
	g = t - 16
	m.G0 = g
	b = Fn14086(m, 3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8975022, 76, 9094545)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 34, 524301, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = i
b:
	m.G0 = g + 16
	return f
f:
	d = 0
g:
	h = 0
	if l2 == h {
		e = h
		goto c
	}
	if d < 0 {
		e = h
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if z <= d {
		e = h
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A+d<<2)))
	e = B
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = l
	p = n
h:
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = Fn27948(m, C, o)
	a = m.M
	if D != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = Fn14107(m, b, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto k
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8975022, 85, 9094545)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 34, 524301, j, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14084(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		f = j
		goto b
	}
a:
	return 0
e:
	if l2 == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = v
m:
	if 0 < k {
		goto f
	}
	f = b
	goto b
l:
	k = -1
	goto m
d:
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8975022, 93, 9094545)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	Fn14961(m, 34, 111, 8580213, g)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14084(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = 0
	goto b
n:
	f = b
	goto b
k:
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if N == 0 {
		goto d
	}
	r = d + 1
	if l2 == 0 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = O
p:
	if r < s {
		d = r
		goto g
	}
	goto n
q:
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if q != 0 {
		c = c + 12
		p = q
		goto h
	}
	goto d
i:
	E = Fn27948(m, p, o)
	a = m.M
	if E != 0 {
		goto q
	}
	goto j
o:
	s = -1
	goto p
}
func Fn16916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, i, l, I, j, J, s, K, k, L, N, t, c, d, O, n int32
	var P, Q, R, p, S, T, U, u, v, V, w, W, X, Y, Z, e int32
	var x, aa, ab, ac, y, ad, ae, af, ag, f, g, ah, o, ai, aj, ak int32
	var q, al, am, an, z, A, ao, B, ap, aq, ar, as, h, C, at, au int32
	var av, aw, D, ax, ay, az, b int32
	var E, aA, aB, aC, F, aD, aE, G, r, aF, aG int64
	_, _ = J, L
	H = m.G0
	i = H - 16
	m.G0 = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if s&2 != 0 {
		goto j
	}
	K = m.G0
	k = K - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	F = 1000000000
	L = Fn27713(m, 0, F, k+8)
	a = m.M
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	aE = base.I64_div_u_s(aD, F)
	m.G0 = k + 16
	N = *(*int32)(unsafe.Add(a, uint32(l)+20))
	G = aE
	t = N
k:
	if t&2097152 != 0 {
		goto d
	}
	r = G
l:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = 0
	O = m.G0
	n = O - 48
	m.G0 = n
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch P - 23 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		e = d
	}
b:
	m.G0 = n + 48
	if e == 0 {
		goto o
	}
	aF = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if aF <= r {
		goto f
	}
	if l2 == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 11
	y = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ae = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, y, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto e
	}
	if ae == 0 {
		b = y
		goto a
	}
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if ag == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = 0
	ah = m.G0
	o = ah - 48
	m.G0 = o
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch ai - 23 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		h = g
	}
c:
	m.G0 = o + 48
	if h == 0 {
		goto s
	}
	aG = *(*int64)(unsafe.Add(a, uint32(i)))
	if r <= aG {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+116)))
	if aw&2 != 0 {
		goto d
	}
	if l2 == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 12
	D = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ay = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, D, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	if ay == 0 {
		b = D
		goto a
	}
d:
	b = 1
a:
	m.G0 = i + 16
	return b
i:
	I = m.G0
	j = I - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	E = 1000000000
	J = Fn27713(m, 0, E, j+8)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(j)+8))
	aB = base.I64_div_u_s(aA, E)
	m.G0 = j + 16
	r = aB
	goto l
j:
	aC = *(*int64)(unsafe.Add(a, uint32(l)+8))
	G = aC
	t = s
	goto k
g:
	p = d
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+p))))
	U = Fn15799(m, T)
	a = m.M
	if U == 0 {
		e = d
		goto b
	}
	u = 1
	v = p + u
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	w = V - u
	if v < w {
		p = v
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+w))))
	if X != 90 {
		e = d
		goto b
	}
	Y = Fn14524(m, c, n)
	a = m.M
	if Y == 0 {
		e = d
		goto b
	}
	Z = Fn14513(m, n, i+8)
	a = m.M
	e = base.B2i32(Z != 0)
	goto b
n:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 15 {
		e = d
		goto b
	}
	goto g
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == 13 {
		goto g
	}
	e = d
	goto b
o:
	if l2 == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 15
	x = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ab = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, x, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	if ab != 0 {
		goto f
	}
	b = x
	goto a
v:
	b = 0
	goto a
e:
	return 0
p:
	b = 0
	goto a
h:
	q = g
w:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+q))))
	an = Fn15799(m, am)
	a = m.M
	if an == 0 {
		h = g
		goto c
	}
	z = 1
	A = q + z
	ao = *(*int32)(unsafe.Add(a, uint32(f)))
	B = ao - z
	if A < B {
		q = A
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+B))))
	if aq != 90 {
		h = g
		goto c
	}
	ar = Fn14524(m, f, o)
	a = m.M
	if ar == 0 {
		h = g
		goto c
	}
	as = Fn14513(m, o, i)
	a = m.M
	h = base.B2i32(as != 0)
	goto c
r:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if ak != 15 {
		h = g
		goto c
	}
	goto h
q:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj == 13 {
		goto h
	}
	h = g
	goto c
s:
	if l2 == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 16
	C = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	au = m.T0[at].(func(*base.Module, int32, int32) int32)(m, C, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto e
	}
	if au != 0 {
		goto d
	}
	b = C
	goto a
x:
	b = 0
	goto a
t:
	b = 0
	goto a
}
func Fn16977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, H, e, k, I, s, J, K, L, N, O, l, P, t, Q, n int32
	var f, o, i, R, S, T, b, U, u, p, V, v, w, x, y, z int32
	var W, X, Y, Z, aa, A, q, ab, B, g, r, j, ac, ad, ae, h int32
	var af, ag, ah, ai, C, D, aj, E, F, ak, G, d int32
	var al, am int64
	c = 0
	H = m.G0
	e = H - 48
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == c {
		d = c
		goto a
	}
	if k == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	s = I
h:
	if s == 0 {
		goto i
	}
j:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = am
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = Fn16455(m, O, e+8)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if l < 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	n = Q
l:
	if n <= l {
		d = c
		goto a
	}
	f = l
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = 0
	if o == i {
		b = i
		goto c
	}
	if f < 0 {
		b = i
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R <= f {
		b = i
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S+f<<2)))
	b = T
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 256
	p = U & u
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if p != V&u {
		goto n
	}
	w = Fn14088(m, b, l2)
	a = m.M
	if p != 0 {
		goto o
	}
	x = w
p:
	y = x
q:
	if y != 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z == 0 {
		goto r
	}
	if l3 != 0 {
		goto s
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = Z
	q = aa
t:
	if q == 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	B = ab
v:
	if B <= 0 {
		goto f
	}
	g = 0
w:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = 0
	if r == j {
		h = j
		goto d
	}
	if g < 0 {
		h = j
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if ac <= g {
		h = j
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+g<<2)))
	h = ae
d:
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af == 4 {
		goto x
	}
y:
	C = g + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if D == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aj
A:
	if C < E {
		g = C
		goto w
	}
f:
	F = f + 1
	if F != n {
		f = F
		goto m
	}
	d = c
a:
	m.G0 = e + 48
	return d
g:
	s = 1
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if base.B2i32(K == 1) == 0 {
		d = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn16464(m, L)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		goto j
	}
b:
	return 0
k:
	n = -1
	goto l
B:
	if l1 != 0 {
		goto C
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ak == 8 {
		goto E
	}
	G = 1
F:
	d = G
	goto a
n:
	if p != 0 {
		goto G
	}
	v = 1
H:
	y = v
	goto q
G:
	v = -1
	goto H
o:
	x = 0 - w
	goto p
e:
	goto B
r:
	if l3 == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = Fn16823(m, l3, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X != 0 {
		goto f
	}
	goto e
s:
	A = l3
	q = z
	goto t
u:
	B = -1
	goto v
x:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ah = Fn16823(m, A, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	if ah == 0 {
		goto e
	}
	goto y
z:
	E = -1
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	goto D
E:
	G = 2
	goto F
}
func Fn17009(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, v, e, w, c, x, p, y, q, z, A, B, C, l, D, E int32
	var g, F, h, G, i, j, r, H, n, I, J, K, L, k, d, s int32
	var t, u, N, b, O, P, Q, f int32
	_ = O
	o = 0
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 == o {
		f = o
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if E == 0 {
		goto g
	}
	g = Fn15147(m, l0, 134, 9060949, 8638432)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = Fn14229(m, 23329356)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	j = -1
	if g == i {
		n = i
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if r == 0 {
		n = i
		goto d
	}
	H = Fn16461(m, r)
	a = m.M
	n = H
d:
	if n == 0 {
		b = j
		goto b
	}
	if h == 0 {
		b = j
		goto b
	}
	I = Fn15127(m, g, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = j
		goto b
	}
	K = Fn14237(m, h, 115, 0, e+12)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		b = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if l1 == 0 {
		b = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto h
	}
	if d != 0 {
		goto i
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = N + d
	b = d
b:
	O = Fn14230(m, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15139(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = b
c:
	m.G0 = e + 16
	return f
f:
	c = Fn14131(m, 23565016)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	p = -1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if q == 0 {
		l = p
		goto e
	}
	z = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		l = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	B = Fn14121(m, c, l1, 23565016)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	l = B
e:
	Fn14126(m, c, 23565016)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		f = l
		goto c
	}
a:
	return 0
k:
	f = -1
	goto c
g:
	f = -1
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	u = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	b = d
	goto b
i:
	base.MemoryCopy(m, t, s, d)
	goto j
}
func Fn17023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, n, o, p, q, r, s, g, t, u, v, d, h, w, i int32
	var j, x, e, y, z, A, k, B, C, D, E, F, G, l, H, I int32
	var J, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 1
	switch l0 - f {
	case 0:
		goto d
	default:
		c = f
	case 2:
		goto f
	case 3:
		goto g
	case 14:
		goto h
	case 15:
		goto i
	case 16:
		goto j
	}
c:
	return c
b:
	c = 1
	goto c
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l3))) = J
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l3))) = I
	goto b
h:
	if b == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+56))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15841(m, u, 8978399, 146)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	if g == d {
		goto e
	}
	h = Fn15852(m, g, 8978399, 149)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	if h == 0 {
		c = d
		goto c
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if i == 0 {
		goto b
	}
	j = Fn17005(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	e = Fn15622(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	C = Fn17004(m, b+20, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15598(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if C != 0 {
		c = 1
		goto c
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8978399, 81, 8992984)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 11, 786691, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn14084(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15841(m, r, 8978399, 63)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto b
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn14084(m, n)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto d
	}
a:
	return 0
k:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8978399, 76, 8992984)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 11, 524294, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
}
func Fn17203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, j, c, w, x, y, k, d, z, A, l, e, n, o, B, p int32
	var C, q, D, E, r, s, F, G, H, t, I, J, h, i, K, L int32
	var N, f, u, v, O, P, Q, R, S, T, b int32
	if l2 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	if P&1 != 0 {
		goto e
	}
	S = Fn17205(m, l0, l2, l1, l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	b = S
b:
	return b
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	j = g & 4
	if g&1 != 0 {
		goto f
	}
	if j == 0 {
		goto g
	}
h:
	l = 0
	e = l
	n = l
i:
	o = l0 + 108 + e
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = l0 + 124 + e
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	q = 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o+q))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p+q))))
	r = n | (B ^ C) | (D ^ E)
	s = e + 2
	if 16 != s {
		e = s
		n = r
		goto i
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	return base.B2i32(r == 0) & int32(uint32(F)>>1)
f:
	if j != 0 {
		goto j
	}
	c = 0
	w = Fn17204(m, l0, c, c, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		b = c
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	k = y
k:
	return int32(uint32(k)>>2) & 1
j:
	k = g
	goto k
a:
	return 0
g:
	d = 0
	z = Fn17205(m, l0, d, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = d
		goto b
	}
	goto h
d:
	if l3 == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = (l3 + J + 15) & -16
	i = Fn15840(m, I, h, 8973447, 129)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	if l3 != 0 {
		goto n
	}
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = N + l3
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	u = 1
	if uint32(h) <= uint32(f) {
		b = u
		goto b
	}
	v = h - f
	if v == 0 {
		b = u
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryFill(m, O+f, int32(0), v)
	return 1
l:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15841(m, G, 8973447, 119)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	return 1
m:
	return 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, i+L, l2, l3)
	goto o
e:
	Q = Fn17204(m, l0, l2, l1, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return Q
}
func Fn17214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, s, d, b, t, e, u, f, v, g, w, h, x, i, y, j int32
	var z, k, A, l, B, n, C, o, D, p, E, q, F, r, G, H int32
	var I int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	s = c << (uint(l1) % 32)
	*(*uint8)(unsafe.Add(a, uint32(l2)+15)) = uint8(s)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	b = 8 - l1
	t = int32(int64(d<<(uint(l1)%32)) | int64(int32(uint32(c)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+14)) = uint8(t)
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	u = int32(int64(e<<(uint(l1)%32)) | int64(int32(uint32(d)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+13)) = uint8(u)
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	v = int32(int64(f<<(uint(l1)%32)) | int64(int32(uint32(e)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+12)) = uint8(v)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	w = int32(int64(g<<(uint(l1)%32)) | int64(int32(uint32(f)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+11)) = uint8(w)
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	x = int32(int64(h<<(uint(l1)%32)) | int64(int32(uint32(g)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+10)) = uint8(x)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	y = int32(int64(i<<(uint(l1)%32)) | int64(int32(uint32(h)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+9)) = uint8(y)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	z = int32(int64(j<<(uint(l1)%32)) | int64(int32(uint32(i)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+8)) = uint8(z)
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	A = int32(int64(k<<(uint(l1)%32)) | int64(int32(uint32(j)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+7)) = uint8(A)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	B = int32(int64(l<<(uint(l1)%32)) | int64(int32(uint32(k)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+6)) = uint8(B)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	C = int32(int64(n<<(uint(l1)%32)) | int64(int32(uint32(l)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+5)) = uint8(C)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	D = int32(int64(o<<(uint(l1)%32)) | int64(int32(uint32(n)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(D)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	E = int32(int64(p<<(uint(l1)%32)) | int64(int32(uint32(o)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+3)) = uint8(E)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	F = int32(int64(q<<(uint(l1)%32)) | int64(int32(uint32(p)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+2)) = uint8(F)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	G = int32(int64(r<<(uint(l1)%32)) | int64(int32(uint32(q)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2)+1)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = int32(int64(H<<(uint(l1)%32)) | int64(int32(uint32(r)>>(uint(b)%32))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(I)
	return
}
func Fn17546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var o, p, q, r, s, g, t, u, v, h, w, x, y, z, A, B int32
	var C, i, D, E, F, G, j, k, e, l, n, c, d, f, b, H int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if q&8 == 0 {
		goto f
	}
	if l5 == 0 {
		goto g
	}
	if uint32(l3) < uint32(l5) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if E&2 != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if F == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if G != 0 {
		goto j
	}
	e = l5
k:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(e) < uint32(n) {
		f = l
		goto d
	}
	c = e - n
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if d == 0 {
		goto b
	}
	if uint32(c) < uint32(d) {
		f = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c - d
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l1 + c - d
b:
	f = 1
d:
	b = f
c:
	H = m.G0
	m.G0 = H + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8979176, 458, 8791928)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 114, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = 0
		goto c
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto b
h:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8979176, 468, 8791928)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 106, h, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	goto c
i:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8979176, 473, 8791928)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 102, i, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = 0
	goto c
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l5-1))))
	if !(uint32(l5) <= uint32(j)) {
		k = l5 + (j ^ -1)
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		e = k
		goto k
	}
	b = 0
	goto c
}
func Fn17693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, u, k, q, h, l, d, e, v, w, x, r, y, z, A, f int32
	var g, s, t, i, j, n, B, C, D, E, o, F, G, H, I, J int32
	var p, K, c int32
	b = 0
	u = m.G0
	k = u - 16
	m.G0 = k
	if l0 == b {
		goto g
	}
	if l1 == 0 {
		i = b
		j = b
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		i = b
		j = b
		goto d
	}
	h = q
	l = l1
	d = b
	e = b
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch v - 115 {
	case 0:
		goto i
	default:
		f = d
		g = e
	case 5:
		goto j
	}
c:
	s = l + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		h = t
		l = s
		d = f
		e = g
		goto h
	}
	i = f
	j = g
d:
	n = 1
	if i|j == 0 {
		c = n
		goto b
	}
	if i == 0 {
		goto e
	}
	B = Fn15914(m, i, 64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8973738, 258, 8530170)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 103, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = o
b:
	m.G0 = k + 16
	return c
g:
	c = 0
	goto b
f:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8963569, r, 8612795)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	Fn14961(m, 57, 252, 8908320, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto b
j:
	x = Fn27948(m, 8685916, h+1)
	a = m.M
	if x != 0 {
		f = d
		g = e
		goto c
	}
	if e == 0 {
		f = d
		g = l
		goto c
	}
	r = 67
	goto f
i:
	w = Fn27948(m, 8774342, h+1)
	a = m.M
	if w != 0 {
		f = d
		g = e
		goto c
	}
	if d == 0 {
		f = l
		g = e
		goto c
	}
	r = 56
	goto f
a:
	return 0
e:
	if j == 0 {
		c = n
		goto b
	}
	G = Fn15914(m, j, 64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		c = n
		goto b
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8973738, 262, 8530170)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 103, p, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = p
	goto b
}
func Fn17740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, c int32
	var H int64
	b = 0
	if l0 == b {
		c = b
	} else {
		if l1 == 0 {
			c = b
		} else {
			if l2 != 120 {
				c = b
			} else {
				H = *(*int64)(unsafe.Add(a, uint32(l1)))
				if H != 3564095757214632019 {
					c = b
				} else {
					e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
					f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
					if e != f {
						c = b
					} else {
						d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
						if 63 < uint32(d) {
							c = b
						} else {
							*(*int32)(unsafe.Add(a, uint32(l0)+104)) = d
							g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
							*(*int32)(unsafe.Add(a, uint32(l0))) = g
							h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
							*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
							i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
							*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
							j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
							*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
							k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
							*(*int32)(unsafe.Add(a, uint32(l0)+16)) = k
							l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
							*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
							n = *(*int32)(unsafe.Add(a, uint32(l1)+40))
							*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
							o = *(*int32)(unsafe.Add(a, uint32(l1)+44))
							*(*int32)(unsafe.Add(a, uint32(l0)+28)) = o
							p = *(*int32)(unsafe.Add(a, uint32(l1)+48))
							*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
							q = *(*int32)(unsafe.Add(a, uint32(l1)+52))
							*(*int32)(unsafe.Add(a, uint32(l0)+36)) = q
							r = *(*int32)(unsafe.Add(a, uint32(l1)+56))
							*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
							s = *(*int32)(unsafe.Add(a, uint32(l1)+60))
							*(*int32)(unsafe.Add(a, uint32(l0)+44)) = s
							t = *(*int32)(unsafe.Add(a, uint32(l1)+64))
							*(*int32)(unsafe.Add(a, uint32(l0)+48)) = t
							u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
							*(*int32)(unsafe.Add(a, uint32(l0)+52)) = u
							v = *(*int32)(unsafe.Add(a, uint32(l1)+72))
							*(*int32)(unsafe.Add(a, uint32(l0)+56)) = v
							w = *(*int32)(unsafe.Add(a, uint32(l1)+76))
							*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
							x = *(*int32)(unsafe.Add(a, uint32(l1)+80))
							*(*int32)(unsafe.Add(a, uint32(l0)+64)) = x
							y = *(*int32)(unsafe.Add(a, uint32(l1)+84))
							*(*int32)(unsafe.Add(a, uint32(l0)+68)) = y
							z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
							*(*int32)(unsafe.Add(a, uint32(l0)+72)) = z
							A = *(*int32)(unsafe.Add(a, uint32(l1)+92))
							*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A
							B = *(*int32)(unsafe.Add(a, uint32(l1)+96))
							*(*int32)(unsafe.Add(a, uint32(l0)+80)) = B
							C = *(*int32)(unsafe.Add(a, uint32(l1)+100))
							*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
							D = *(*int32)(unsafe.Add(a, uint32(l1)+104))
							*(*int32)(unsafe.Add(a, uint32(l0)+88)) = D
							E = *(*int32)(unsafe.Add(a, uint32(l1)+108))
							*(*int32)(unsafe.Add(a, uint32(l0)+92)) = E
							F = *(*int32)(unsafe.Add(a, uint32(l1)+112))
							*(*int32)(unsafe.Add(a, uint32(l0)+96)) = F
							G = *(*int32)(unsafe.Add(a, uint32(l1)+116))
							*(*int32)(unsafe.Add(a, uint32(l0)+100)) = G
							c = 1
						}
					}
				}
			}
		}
	}
	return c
}
func Fn17836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, v, l, p, q, g, e, h, f, i, w, x, y, r, z, A int32
	var B, j, c, d, s, t, C, D, E, F, G, n, H, u, I, J int32
	var K, L, N, o, O, b int32
	k = 0
	v = m.G0
	l = v - 16
	m.G0 = l
	if l0 == k {
		b = k
		goto b
	}
	p = 1
	if l1 == 0 {
		b = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		b = p
		goto b
	}
	g = l1
	e = 0
	h = q
	f = k
	i = k
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch w - 115 {
	case 0:
		goto g
	default:
		j = e
		c = f
		d = i
	case 5:
		goto h
	}
c:
	s = g + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		g = s
		e = j
		h = t
		f = c
		i = d
		goto f
	}
	if d == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	D = Fn15914(m, d, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8974375, 682, 8530403)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 103, n, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	b = n
b:
	m.G0 = l + 16
	return b
e:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8963949, r, 8613481)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	Fn14961(m, 57, 252, 8908320, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = 0
	goto b
h:
	y = Fn27948(m, 8685916, h+1)
	a = m.M
	if y != 0 {
		j = e
		c = f
		d = i
		goto c
	}
	if e == 0 {
		j = g
		c = f
		d = g
		goto c
	}
	r = 67
	goto e
g:
	x = Fn27948(m, 8774342, h+1)
	a = m.M
	if x != 0 {
		j = e
		c = f
		d = i
		goto c
	}
	if f == 0 {
		j = e
		c = g
		d = i
		goto c
	}
	r = 56
	goto e
a:
	return 0
d:
	u = 1
	if c == 0 {
		b = u
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	J = Fn15914(m, c, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		b = u
		goto b
	}
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8974375, 687, 8530403)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 103, o, o)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = o
	goto b
}
func Fn17890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, d, j, o, c, b, k, f, p, l, q, r, s, t, u, v int32
	var g, h, w, x, y, z, A, B, i, C, D, E, F, G, n, H int32
	_, _, _, _, _, _ = x, y, z, D, E, F
	e = m.G0
	d = e + -64
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(j)+144))
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(j)+148))
	p = *(*int32)(unsafe.Add(a, uint32(f)+28))
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = *(*int32)(unsafe.Add(a, uint32(f)+40))
	m.T0[q].(func(*base.Module, int32, int32))(m, d, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.T0[s].(func(*base.Module, int32, int32))(m, d, 5)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	m.T0[u].(func(*base.Module, int32, int32))(m, d, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	h = l4
b:
	m.T0[l].(func(*base.Module, int32, int32))(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.MemoryCopy(m, b, k, int32(112))
	x = Fn17712(m, b, d, 22)
	a = m.M
	y = Fn17712(m, b, l1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	z = Fn17714(m, e+-32, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	m.T0[l].(func(*base.Module, int32, int32))(m, l3, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = 0
c:
	m.T0[p].(func(*base.Module, int32, int32))(m, l3, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.MemoryCopy(m, b, k, int32(112))
	D = Fn17712(m, b, l3, 22)
	a = m.M
	E = Fn17712(m, b, e+-32, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	F = Fn17714(m, e+-32, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = i + 1
	if n != 15 {
		i = n
		goto c
	}
	if c != 0 {
		goto d
	}
e:
	if g != c<<1+2 {
		g = g + 1
		h = h + c
		goto b
	}
	Fn15844(m, e+-32, 32)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		m.G0 = d - -64
		return 1
	}
a:
	return 0
d:
	base.MemoryCopy(m, h, e+-32, c)
	goto e
}
func Fn17932(m *base.Module, l0 int32) {
	a := m.M
	var k, l, b, e, f, n, G, c, o, p, q, r, s, t, u, g int32
	var v, w, H, x, h, y, z, I, i, A, d, B, J, C, D, j int32
	var E, F, K int32
	k = 23648048
	l = 2
	for {
		b = l << 1
		e = k
		f = 0
		for {
			n = e + 2
			G = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
			c = f
			for {
				o = c + (l0 + b)
				p = l0 + c
				q = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
				r = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
				s = 3329
				t = (q - r + s) * G
				u = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(t)*5039)>>24))*62207 + t
				g = base.I32_extend16_s(u - s)
				v = 0
				if v < g {
					w = g
				} else {
					w = v
				}
				H = int32(uint32(g)>>15)&u | w
				*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(H)
				x = q + r
				h = base.I32_extend16_s(x - 3329)
				y = 0
				if y < h {
					z = h
				} else {
					z = y
				}
				I = int32(uint32(h)>>15)&x | z
				*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(I)
				i = c + 2
				if uint32(l0+i) < uint32(l0+(f+b)) {
					c = i
					continue
				}
				break
				break
			}
			A = i + b
			if A-2 < 510 {
				e = n
				f = A
				continue
			}
			break
			break
		}
		if b < 256 {
			k = n
			l = b
			continue
		}
		break
		break
	}
	d = 0
	for {
		B = l0 + d
		J = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
		C = J * 3303
		D = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(C)*5039)>>24))*62207 + C
		j = base.I32_extend16_s(D - 3329)
		E = 0
		if E < j {
			F = j
		} else {
			F = E
		}
		K = int32(uint32(j)>>15)&D | F
		*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(K)
		if uint32(d) < 510 {
			d = d + 2
			continue
		}
		break
		break
	}
	return
}
func Fn18055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, o, b, p, q, r, s, f, t, u, g, v, w, h, i int32
	var x, y, j, z, A, B, k, C, D, E, l, F, d, G, H, n int32
	var I int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == -1330253538 {
		goto e
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8976176, 779, 8616081)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 9, 116, n, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
e:
	b = c + 4
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch p - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8976176, 802, 8616081)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 9, 133, l, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
b:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 24
	d = 1
	goto b
h:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8976176, 796, 8616081)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 9, 131, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	if 102400 < uint32(h) {
		d = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 10240 < uint32(i) {
		d = e
		goto b
	}
	if v == 0 {
		goto c
	}
	if i != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8976176, 813, 8616081)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 9, 121, j, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u == 0 {
		goto h
	}
	g = 1
	goto d
f:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q != 1 {
		g = 0
		goto d
	}
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8976176, 789, 8616081)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 9, 132, f, f)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return 0
	}
a:
	return 0
}
func Fn18841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, A, i, s, d, c, e, f, j, k, B, C, t, u, D, p int32
	var v, E, w, x, F, G, H, l, n, g, h, y, z, q, r, I int32
	var J, o int32
	b = 0
	A = m.G0
	i = A - 16
	m.G0 = i
	if l0 == b {
		o = b
		goto b
	}
	if l2 == 0 {
		q = b
		r = b
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s == 0 {
		q = b
		r = b
		goto e
	}
	d = l2
	c = s
	e = b
	f = b
	j = b
	k = b
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B != 112 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch C - 114 {
	case 0:
		goto i
	default:
		l = e
		n = f
		g = j
		h = k
	case 3:
		goto j
	}
d:
	y = d + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		d = y
		c = z
		e = l
		f = n
		j = g
		k = h
		goto h
	}
	q = g
	r = h
e:
	if l1&3 == 0 {
		o = b
		goto b
	}
	I = Fn15376(m, l0, r, q, l1&1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = base.B2i32(I != 0)
b:
	m.G0 = i + 16
	return o
c:
	l = e
	n = f
	g = j
	h = k
	goto d
f:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8964398, x, 8614852)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	Fn14961(m, 57, 252, 8908320, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = b
	goto b
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if v != 98 {
		goto k
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	w = E
l:
	if w != 0 {
		goto c
	}
	if f == 0 {
		l = e
		n = d
		g = j
		h = d
		goto d
	}
	x = 59
	goto f
i:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if t != 105 {
		goto m
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if u != 118 {
		goto n
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	p = D
g:
	if p != 0 {
		goto c
	}
	if e == 0 {
		l = d
		n = f
		g = d
		h = k
		goto d
	}
	x = 48
	goto f
m:
	p = 105 - t
	goto g
n:
	p = 118 - u
	goto g
k:
	w = 98 - v
	goto l
a:
	return 0
}
func Fn18888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, i, r, c, d, j, e, f, k, A, B, C, s, D, E int32
	var F, g, l, n, h, t, u, p, q, v, w, G, H, I, x, y int32
	var J, K, L, N, o int32
	b = 0
	z = m.G0
	i = z - 16
	m.G0 = i
	if l0 == b {
		goto d
	}
	if l1 == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r == 0 {
		p = b
		q = b
		goto e
	}
	c = l1
	d = r
	j = b
	e = b
	f = b
	k = b
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch A - 99 {
	case 0:
		goto k
	default:
		g = j
		l = e
		n = f
		h = k
	case 13:
		goto l
	}
b:
	t = c + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		c = t
		d = u
		j = g
		e = l
		f = n
		k = h
		goto j
	}
	p = g
	q = h
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x != 0 {
		goto o
	}
f:
	o = 1
c:
	m.G0 = i + 16
	return o
d:
	o = 0
	goto c
i:
	p = b
	q = b
	goto e
g:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8964295, s, 8614685)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	Fn14961(m, 57, 252, 8908320, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
p:
	if f == 0 {
		g = c
		l = e
		n = c
		h = k
		goto b
	}
	s = 235
	goto g
h:
	g = j
	l = e
	n = f
	h = k
	goto b
l:
	C = Fn27948(m, 8426734, d+1)
	a = m.M
	if C == 0 {
		goto p
	}
	goto h
k:
	B = Fn27948(m, 8607484, d+1)
	a = m.M
	if B != 0 {
		goto h
	}
	if e == 0 {
		g = j
		l = c
		n = f
		h = c
		goto b
	}
	s = 224
	goto g
a:
	return 0
m:
	w = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	H = Fn15902(m, w, p, 8426733, v, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		o = w
		goto c
	}
	goto n
o:
	y = 0
	J = Fn15108(m, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn15901(m, y, q, 8607473, J)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		o = y
		goto c
	}
	goto f
	goto f
}
func Fn18908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, w, b, q, c, g, h, i, k, l, x, y, z, r, A, B int32
	var C, n, o, d, e, s, t, u, D, E, v, F, G, p, H, I int32
	var j int32
	f = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	if l0 == f {
		goto h
	}
	if l1 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto b
	}
	c = l1
	g = q
	h = f
	i = f
	k = f
	l = f
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch x - 112 {
	case 0:
		goto j
	default:
		n = h
		o = i
		d = k
		e = l
	case 3:
		goto k
	}
d:
	s = c + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		c = s
		g = t
		h = n
		i = o
		k = d
		l = e
		goto i
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 8
	u = l0 + 40
	D = Fn15926(m, d, b+12, 32, u)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto e
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	j = v
c:
	m.G0 = b + 16
	return j
h:
	j = 0
	goto c
b:
	j = 1
	goto c
f:
	n = h
	o = i
	d = k
	e = l
	goto d
g:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8964544, r, 8614313)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	goto c
k:
	z = Fn27948(m, 8933189, g+1)
	a = m.M
	if z != 0 {
		goto f
	}
	if i == 0 {
		n = h
		o = c
		d = c
		e = l
		goto d
	}
	r = 321
	goto g
j:
	y = Fn27948(m, 8549525, g+1)
	a = m.M
	if y != 0 {
		goto f
	}
	if h == 0 {
		n = c
		o = i
		d = k
		e = c
		goto d
	}
	r = 310
	goto g
a:
	return 0
e:
	if e == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, F, 8976031, 526)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	H = Fn15924(m, e, l0+4, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		j = p
		goto c
	}
	goto b
	goto b
}
func Fn19086(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, r, c, s, t, d, u, v, w, f, i, x, y, j int32
	var z, k, A, B, C, D, E, F, G, H, l, n, o, g, I, J int32
	var K, L, N, O, P, Q, h, R, e, S int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	b = Fn15839(m, 116, 8974064, 85)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	Fn15841(m, b, 8974064, 87)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
b:
	S = m.G0
	m.G0 = S + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.MemoryCopy(m, b, l0, int32(116))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	d = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = Fn15717(m, c, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15716(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn17071(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, D, E, 8974064, 103)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15841(m, b, 8974064, 104)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		e = 0
		goto b
	}
a:
	return 0
e:
	c = Fn15715(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if c != 0 {
		goto g
	}
	goto f
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto c
	}
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(n) <= uint32(l) {
		goto k
	}
	o = n
l:
	g = Fn15838(m, o, 8974064, 132)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	if g == 0 {
		goto m
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, g, R, h)
c:
	e = b
	goto b
h:
	f = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if i != 0 {
		goto n
	}
	j = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	k = 1
p:
	if k != 0 {
		goto j
	}
	goto i
n:
	x = Fn15020(m, i)
	a = m.M
	if x != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(f)+4))
		j = y
		goto o
	}
	k = 0
	goto p
k:
	o = l
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15716(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn17071(m, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, N, O, 8974064, 103)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15841(m, b, 8974064, 104)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn19096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, i, b, w, n, j, h, d, e, x, y, z, o, A, B int32
	var C, f, g, p, q, k, l, r, D, s, E, F, G, t, H, I int32
	var J, K, L, N, O, P, Q, u int32
	c = 0
	v = m.G0
	i = v - 16
	m.G0 = i
	b = Fn19098(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	u = 0
h:
	m.G0 = i + 16
	return u
a:
	return 0
f:
	if l1 == 0 {
		k = c
		l = c
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == 0 {
		k = c
		l = c
		goto c
	}
	j = l1
	h = n
	d = c
	e = c
i:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch x - 100 {
	case 0:
		goto j
	default:
		f = d
		g = e
	case 12:
		goto k
	}
b:
	p = j + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		j = p
		h = q
		d = f
		e = g
		goto i
	}
	k = f
	l = g
c:
	r = b + 8
	if l0 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = D
m:
	E = Fn17074(m, r, l, k, s)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	t = Fn15111(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if !(t <= 0) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
		u = b
		goto h
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15016(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn17071(m, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15844(m, b+32, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15844(m, b+704, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15841(m, b, 8974021, 155)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
e:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8963720, o, 8610474)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	Fn14961(m, 57, 252, 8908320, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
k:
	z = Fn27948(m, 8549525, h+1)
	a = m.M
	if z != 0 {
		f = d
		g = e
		goto b
	}
	if d == 0 {
		f = j
		g = e
		goto b
	}
	o = 55
	goto e
j:
	y = Fn27948(m, 8445567, h+1)
	a = m.M
	if y != 0 {
		f = d
		g = e
		goto b
	}
	if e == 0 {
		f = d
		g = j
		goto b
	}
	o = 44
	goto e
l:
	s = 0
	goto m
}
func Fn19720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ao, r, b, ap, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q, s, t, R, i, u, S, T, U, V, W, c, g, v, j, d int32
	var X, w, aq, ar, k, l, Y, Z, e, as, at, aa, f, ab, h, ac int32
	var n, ad, ae, x, af, o, p, au, ag, av, ah, aw, ai, ax, aj, ak int32
	var al, am, y, z, A, ay, az, aA, q, B, an, C int32
	ao = m.G0
	r = 16
	b = ao - r
	m.G0 = b
	ap = *(*int32)(unsafe.Add(a, uint32(l5)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+7)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+6)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+3)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+2)))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(K)
	L = 8
	N = 24
	O = G | F<<(uint(L)%32) | E<<(uint(r)%32) | D<<(uint(N)%32)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = K | J<<(uint(L)%32) | I<<(uint(r)%32) | H<<(uint(N)%32)
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = ap & 7
	if l2 == 0 {
		C = Q
	} else {
		s = l0
		t = l1
		R = l2
		i = Q
		u = 0
		S = O
		T = P
		for {
			if i == 0 {
				U = *(*int32)(unsafe.Add(a, uint32(b)+4))
				V = 16
				W = *(*int32)(unsafe.Add(a, uint32(b)))
				c = int32(uint32(U) >> (uint(V) % 32))
				g = U
				v = W
				j = int32(uint32(W) >> (uint(V) % 32))
				d = l3
				X = 3
				w = 5
				for {
					aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
					ar = *(*int32)(unsafe.Add(a, uint32(d)))
					k = -1
					l = 65535
					Y = (ar + (j&(c^k) + v + c&g)) & l
					Z = 1
					e = Y<<(uint(Z)%32) | int32(uint32(Y)>>15)
					as = *(*int32)(unsafe.Add(a, uint32(d+8)))
					at = *(*int32)(unsafe.Add(a, uint32(d+4)))
					aa = (at + j + g&(e^k) + c&e) & l
					f = aa<<2 | int32(uint32(aa)>>14)
					ab = (as + g + c&(f^k) + e&f) & l
					h = ab<<3 | int32(uint32(ab)>>13)
					ac = (aq + c + e&(h^k) + h&f) & l
					n = ac<<5 | int32(uint32(ac)>>11)
					ad = d + 16
					ae = w - Z
					if ae != 0 {
						c = n
						g = h
						v = e
						j = f
						d = ad
						w = ae
						continue
					}
					x = X - 1
					if x != 0 {
						if x == 2 {
							af = 6
						} else {
							af = 5
						}
						o = 63
						p = 2
						au = *(*int32)(unsafe.Add(a, uint32(l3+n&o<<(uint(p)%32))))
						ag = au + e
						av = *(*int32)(unsafe.Add(a, uint32(l3+ag&o<<(uint(p)%32))))
						ah = av + f
						aw = *(*int32)(unsafe.Add(a, uint32(l3+ah&o<<(uint(p)%32))))
						ai = aw + h
						ax = *(*int32)(unsafe.Add(a, uint32(l3+ai&o<<(uint(p)%32))))
						c = ax + n
						g = ai
						v = ag
						j = ah
						d = ad
						X = x
						w = af
						continue
					}
					break
					break
				}
				aj = 65535
				ak = 16
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = h&aj | n<<(uint(ak)%32)
				*(*int32)(unsafe.Add(a, uint32(b))) = e&aj | f<<(uint(ak)%32)
				al = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
				am = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
				y = u + 1
				z = am
				A = al
			} else {
				y = u
				z = S
				A = T
			}
			ay = int32(*(*uint8)(unsafe.Add(a, uint32(b+8+i))))
			az = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
			aA = ay ^ az
			*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aA)
			q = 1
			B = (i + q) & 7
			an = R - q
			if an != 0 {
				s = s + q
				t = t + q
				R = an
				i = B
				u = y
				S = z
				T = A
				continue
			}
			break
			break
		}
		if y == 0 {
			C = B
		} else {
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = z
			*(*int32)(unsafe.Add(a, uint32(l4))) = A
			C = B
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
	m.G0 = b + 16
	return
}
func Fn19747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cs, gL, ct, t, j, l, gM, i, k, cu, cv, cw, cx, ad, aw, cy int32
	var ae, af, T, cz, gN, cA, U, N, gO, gP, O, cB, cC, cD, cE, ag int32
	var ax, cF, ah, ai, V, cG, gQ, cH, W, gR, gS, b, cI, cJ, cK, n int32
	var o, cL, cM, u, aj, f, cN, ay, cO, cP, cQ, gT, gU, gV, az, cR int32
	var aA, cS, cT, cU, gW, gX, gY, aB, cV, aC, cW, cX, cY, gZ, g0, g1 int32
	var aD, cZ, aE, c0, c1, c2, g2, g3, g4, aF, c3, aG, c4, c5, c6, g5 int32
	var g6, g7, aH, c7, aI, c8, c9, da, g8, g9, ha, aJ, db, aK, dc, dd int32
	var de, hb, hc, hd, aL, aM, df, aN, aO, dg, dh, he, hf, hg, di, dj int32
	var dk, A, B, aP, v, P, dl, dm, aQ, dn, aR, aS, do, dp, hh, hi int32
	var hj, dq, dr, aT, ds, aU, aV, dt, du, hk, hl, hm, dv, dw, aW, dx int32
	var aX, aY, dy, dz, hn, ho, hp, dA, dB, aZ, dC, a0, a1, dD, dE, hq int32
	var hr, hs, dF, dG, a2, dH, a3, a4, dI, dJ, ht, hu, hv, dK, dL, a5 int32
	var dM, a6, a7, dN, dO, hw, hx, hy, dP, a8, dQ, a9, dR, dS, dT, hz int32
	var hA, hB, C, D, c, dU, dV, dW, p, q, dX, dY, w, ak, g, dZ int32
	var ba, d0, d1, d2, hC, hD, hE, bb, d3, bc, d4, d5, d6, hF, hG, hH int32
	var bd, d7, be, d8, d9, ea, hI, hJ, hK, bf, eb, bg, ec, ed, ee, hL int32
	var hM, hN, bh, ef, bi, eg, eh, ei, hO, hP, hQ, bj, ej, bk, ek, el int32
	var em, hR, hS, hT, bl, en, bm, eo, ep, eq, hU, hV, hW, bn, bo, er int32
	var bp, bq, es, et, hX, hY, hZ, eu, ev, ew, E, F, br, x, Q, ex int32
	var ey, bs, ez, bt, bu, eA, eB, h0, h1, h2, eC, eD, bv, eE, bw, bx int32
	var eF, eG, h3, h4, h5, eH, eI, by, eJ, bz, bA, eK, eL, h6, h7, h8 int32
	var eM, eN, bB, eO, bC, bD, eP, eQ, h9, ia, ib, eR, eS, bE, eT, bF int32
	var bG, eU, eV, ic, id, ie, eW, eX, bH, eY, bI, bJ, eZ, e0, ig, ih int32
	var ii, e1, bK, e2, bL, e3, e4, e5, ij, ik, il, G, H, e, e6, e7 int32
	var e8, e9, al, bM, fa, am, an, X, fb, im, fc, Y, in, io, R, fd int32
	var fe, ff, fg, ao, bN, fh, ap, aq, Z, fi, ip, fj, aa, iq, ir, fk int32
	var ar, fl, fm, is, fn, it, fo, iu, iv, fp, fq, fr, fs, ft, fu, as int32
	var bO, fv, at, au, ab, fw, iw, fx, ac, d, fy, fz, fA, r, s, fB int32
	var fC, y, av, h, fD, bP, fE, fF, fG, ix, iy, iz, bQ, fH, bR, fI int32
	var fJ, fK, iA, iB, iC, bS, fL, bT, fM, fN, fO, iD, iE, iF, bU, fP int32
	var bV, fQ, fR, fS, iG, iH, iI, bW, fT, bX, fU, fV, fW, iJ, iK, iL int32
	var bY, fX, bZ, fY, fZ, f0, iM, iN, iO, b0, f1, b1, f2, f3, f4, iP int32
	var iQ, iR, b2, b3, f5, b4, b5, f6, f7, iS, iT, iU, f8, f9, ga, I int32
	var J, b6, z, S, gb, gc, b7, gd, b8, b9, ge, gf, iV, iW, iX, gg int32
	var gh, ca, gi, cb, cc, gj, gk, iY, iZ, i0, gl, gm, cd, gn, ce, cf int32
	var gp, gq, i1, i2, i3, gr, gs, cg, gt, ch, ci, gu, gv, i4, i5, i6 int32
	var gw, gx, cj, gy, ck, cl, gz, gA, i7, i8, i9, gB, gC, cm, gD, cn int32
	var co, gE, gF, ja, jb, jc, gG, cp, gH, cq, gI, gJ, gK, jd, je, jf int32
	var K, L, cr int32
	_, _, _, _ = gO, gR, in, iq
	cs = 0
	gL = m.G0
	ct = 16
	t = gL - ct
	m.G0 = t
	j = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	if base.B2i32(j != -1)&base.B2i32(l3 != j+ct) != 0 {
		cr = cs
		goto j
	}
	l = l0 + 128
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if gM&2 != 0 {
		goto l
	}
	c = l0 + 130
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	dW = int32(uint32(l3) >> 3)
	if dW != 0 {
		goto m
	}
	E = l2
	F = l1
	br = dU
	x = dV
n:
	Q = l3 & 7
	if Q == 0 {
		G = br
		H = x
		goto a
	}
	ex = 1
	ey = x + ex
	bs = 255
	ez = c + ey&bs
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	bu = bt + br
	eA = c + bu&bs
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	*(*uint8)(unsafe.Add(a, uint32(ez))) = uint8(eB)
	*(*uint8)(unsafe.Add(a, uint32(eA))) = uint8(bt)
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bt+eB)&bs))))
	h2 = h0 ^ h1
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(h2)
	if Q == ex {
		goto o
	}
	eC = 2
	eD = x + eC
	bv = 255
	eE = c + eD&bv
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(eE))))
	bx = bw + bu
	eF = c + bx&bv
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(eG)
	*(*uint8)(unsafe.Add(a, uint32(eF))) = uint8(bw)
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bw+eG)&bv))))
	h5 = h3 ^ h4
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(h5)
	if Q == eC {
		goto p
	}
	eH = 3
	eI = x + eH
	by = 255
	eJ = c + eI&by
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	bA = bz + bx
	eK = c + bA&by
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK))))
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(eL)
	*(*uint8)(unsafe.Add(a, uint32(eK))) = uint8(bz)
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bz+eL)&by))))
	h8 = h6 ^ h7
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(h8)
	if Q == eH {
		goto q
	}
	eM = 4
	eN = x + eM
	bB = 255
	eO = c + eN&bB
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(eO))))
	bD = bC + bA
	eP = c + bD&bB
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	*(*uint8)(unsafe.Add(a, uint32(eO))) = uint8(eQ)
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(bC)
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(E)+3)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bC+eQ)&bB))))
	ib = h9 ^ ia
	*(*uint8)(unsafe.Add(a, uint32(F)+3)) = uint8(ib)
	if Q == eM {
		goto r
	}
	eR = 5
	eS = x + eR
	bE = 255
	eT = c + eS&bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	bG = bF + bD
	eU = c + bG&bE
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	*(*uint8)(unsafe.Add(a, uint32(eT))) = uint8(eV)
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(bF)
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bF+eV)&bE))))
	ie = ic ^ id
	*(*uint8)(unsafe.Add(a, uint32(F)+4)) = uint8(ie)
	eW = Q - eR
	if eW == 0 {
		goto s
	}
	eX = x + 6
	bH = 255
	eY = c + eX&bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(eY))))
	bJ = bI + bG
	eZ = c + bJ&bH
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	*(*uint8)(unsafe.Add(a, uint32(eY))) = uint8(e0)
	*(*uint8)(unsafe.Add(a, uint32(eZ))) = uint8(bI)
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(E)+5)))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bI+e0)&bH))))
	ii = ig ^ ih
	*(*uint8)(unsafe.Add(a, uint32(F)+5)) = uint8(ii)
	if eW == 1 {
		goto t
	}
	e1 = x + 7
	bK = 255
	e2 = c + e1&bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	e3 = bL + bJ
	e4 = c + e3&bK
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint32(e4))) = uint8(bL)
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(E)+6)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bL+e5)&bK))))
	il = ij ^ ik
	*(*uint8)(unsafe.Add(a, uint32(F)+6)) = uint8(il)
	G = e3
	H = e1
a:
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
	e = l0 + 576
	if j != -1 {
		goto u
	}
	if l3 == 0 {
		goto b
	}
	fr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ft = fs + l3<<3
	if uint32(ft) < uint32(fs) {
		goto v
	}
	fu = fr
w:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fu + int32(uint32(l3)>>29)
	as = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if as != 0 {
		goto x
	}
	au = l1
	ab = l3
y:
	fw = int32(uint32(ab) >> 6)
	if fw != 0 {
		goto z
	}
	fx = au
	ac = ab
A:
	if ac == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = ac
	if ac == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+600, fx, ac)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = -1
	cr = 1
j:
	m.G0 = t + 16
	return cr
B:
	d = l0 + 130
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	fA = int32(uint32(l3) >> 3)
	if fA != 0 {
		goto C
	}
	I = l2
	J = l1
	b6 = fy
	z = fz
D:
	S = l3 & 7
	if S == 0 {
		K = b6
		L = z
		goto c
	}
	gb = 1
	gc = z + gb
	b7 = 255
	gd = d + gc&b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(gd))))
	b9 = b8 + b6
	ge = d + b9&b7
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge))))
	*(*uint8)(unsafe.Add(a, uint32(gd))) = uint8(gf)
	*(*uint8)(unsafe.Add(a, uint32(ge))) = uint8(b8)
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b8+gf)&b7))))
	iX = iV ^ iW
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(iX)
	if S == gb {
		goto E
	}
	gg = 2
	gh = z + gg
	ca = 255
	gi = d + gh&ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(gi))))
	cc = cb + b9
	gj = d + cc&ca
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj))))
	*(*uint8)(unsafe.Add(a, uint32(gi))) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint32(gj))) = uint8(cb)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+(cb+gk)&ca))))
	i0 = iY ^ iZ
	*(*uint8)(unsafe.Add(a, uint32(J)+1)) = uint8(i0)
	if S == gg {
		goto F
	}
	gl = 3
	gm = z + gl
	cd = 255
	gn = d + gm&cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(gn))))
	cf = ce + cc
	gp = d + cf&cd
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp))))
	*(*uint8)(unsafe.Add(a, uint32(gn))) = uint8(gq)
	*(*uint8)(unsafe.Add(a, uint32(gp))) = uint8(ce)
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ce+gq)&cd))))
	i3 = i1 ^ i2
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(i3)
	if S == gl {
		goto G
	}
	gr = 4
	gs = z + gr
	cg = 255
	gt = d + gs&cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	ci = ch + cf
	gu = d + ci&cg
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(gv)
	*(*uint8)(unsafe.Add(a, uint32(gu))) = uint8(ch)
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+3)))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ch+gv)&cg))))
	i6 = i4 ^ i5
	*(*uint8)(unsafe.Add(a, uint32(J)+3)) = uint8(i6)
	if S == gr {
		goto H
	}
	gw = 5
	gx = z + gw
	cj = 255
	gy = d + gx&cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	cl = ck + ci
	gz = d + cl&cj
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	*(*uint8)(unsafe.Add(a, uint32(gy))) = uint8(gA)
	*(*uint8)(unsafe.Add(a, uint32(gz))) = uint8(ck)
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(d+(ck+gA)&cj))))
	i9 = i7 ^ i8
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(i9)
	gB = S - gw
	if gB == 0 {
		goto I
	}
	gC = z + 6
	cm = 255
	gD = d + gC&cm
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(gD))))
	co = cn + cl
	gE = d + co&cm
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE))))
	*(*uint8)(unsafe.Add(a, uint32(gD))) = uint8(gF)
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(cn)
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(d+(cn+gF)&cm))))
	jc = ja ^ jb
	*(*uint8)(unsafe.Add(a, uint32(J)+5)) = uint8(jc)
	if gB == 1 {
		goto J
	}
	gG = z + 7
	cp = 255
	gH = d + gG&cp
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	gI = cq + co
	gJ = d + gI&cp
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(gJ))))
	*(*uint8)(unsafe.Add(a, uint32(gH))) = uint8(gK)
	*(*uint8)(unsafe.Add(a, uint32(gJ))) = uint8(cq)
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(I)+6)))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(d+(cq+gK)&cp))))
	jf = jd ^ je
	*(*uint8)(unsafe.Add(a, uint32(J)+6)) = uint8(jf)
	K = gI
	L = gG
c:
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(L)
	goto b
l:
	i = l0 + 576
	if j == -1 {
		goto K
	}
	k = j
L:
	if k == 0 {
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cw = cv + k<<3
	if uint32(cw) < uint32(cv) {
		goto M
	}
	cx = cu
N:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cw
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cx + int32(uint32(k)>>29)
	ad = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if ad != 0 {
		goto O
	}
	af = l2
	T = k
P:
	cz = int32(uint32(T) >> 6)
	if cz != 0 {
		goto Q
	}
	cA = af
	U = T
R:
	if U == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = U
	if U == 0 {
		goto e
	}
	base.MemoryCopy(m, l0+600, cA, U)
e:
	if l3 == k {
		goto B
	}
	if l1 == l2 {
		goto k
	}
	if k == 0 {
		goto k
	}
	base.MemoryCopy(m, l1, l2, k)
k:
	N = l1 + k
	gO = Fn17628(m, N, i)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto f
	}
	base.MemoryCopy(m, i, l0+484, int32(92))
	O = 16
	cB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cD = cC + 128
	if uint32(cD) < uint32(cC) {
		goto S
	}
	cE = cB
T:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cE + 0
	ag = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if ag != 0 {
		goto U
	}
	ai = N
	V = O
V:
	cG = int32(uint32(V) >> 6)
	if cG != 0 {
		goto W
	}
	cH = ai
	W = V
X:
	if W == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = W
	if W == 0 {
		goto h
	}
	base.MemoryCopy(m, l0+600, cH, W)
h:
	gR = Fn17628(m, N, i)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto f
	}
	b = l0 + 130
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cK = int32(uint32(l3) >> 3)
	if cK != 0 {
		goto Y
	}
	A = l1
	B = l1
	aP = cI
	v = cJ
Z:
	P = l3 & 7
	if P == 0 {
		C = aP
		D = v
		goto d
	}
	dl = 1
	dm = v + dl
	aQ = 255
	dn = b + dm&aQ
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	aS = aR + aP
	do = b + aS&aQ
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(do))) = uint8(aR)
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aR+dp)&aQ))))
	hj = hh ^ hi
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(hj)
	if P == dl {
		goto aa
	}
	dq = 2
	dr = v + dq
	aT = 255
	ds = b + dr&aT
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	aV = aU + aS
	dt = b + aV&aT
	du = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	*(*uint8)(unsafe.Add(a, uint32(ds))) = uint8(du)
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(aU)
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aU+du)&aT))))
	hm = hk ^ hl
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(hm)
	if P == dq {
		goto ab
	}
	dv = 3
	dw = v + dv
	aW = 255
	dx = b + dw&aW
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	aY = aX + aV
	dy = b + aY&aW
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	*(*uint8)(unsafe.Add(a, uint32(dx))) = uint8(dz)
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(aX)
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aX+dz)&aW))))
	hp = hn ^ ho
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(hp)
	if P == dv {
		goto ac
	}
	dA = 4
	dB = v + dA
	aZ = 255
	dC = b + dB&aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	a1 = a0 + aY
	dD = b + a1&aZ
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	*(*uint8)(unsafe.Add(a, uint32(dC))) = uint8(dE)
	*(*uint8)(unsafe.Add(a, uint32(dD))) = uint8(a0)
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b+(a0+dE)&aZ))))
	hs = hq ^ hr
	*(*uint8)(unsafe.Add(a, uint32(B)+3)) = uint8(hs)
	if P == dA {
		goto ad
	}
	dF = 5
	dG = v + dF
	a2 = 255
	dH = b + dG&a2
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	a4 = a3 + a1
	dI = b + a4&a2
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(dI))) = uint8(a3)
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(b+(a3+dJ)&a2))))
	hv = ht ^ hu
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(hv)
	dK = P - dF
	if dK == 0 {
		goto ae
	}
	dL = v + 6
	a5 = 255
	dM = b + dL&a5
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	a7 = a6 + a4
	dN = b + a7&a5
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	*(*uint8)(unsafe.Add(a, uint32(dM))) = uint8(dO)
	*(*uint8)(unsafe.Add(a, uint32(dN))) = uint8(a6)
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(b+(a6+dO)&a5))))
	hy = hw ^ hx
	*(*uint8)(unsafe.Add(a, uint32(B)+5)) = uint8(hy)
	if dK == 1 {
		goto af
	}
	dP = v + 7
	a8 = 255
	dQ = b + dP&a8
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	dR = a9 + a7
	dS = b + dR&a8
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	*(*uint8)(unsafe.Add(a, uint32(dQ))) = uint8(dT)
	*(*uint8)(unsafe.Add(a, uint32(dS))) = uint8(a9)
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+6)))
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(b+(a9+dT)&a8))))
	hB = hz ^ hA
	*(*uint8)(unsafe.Add(a, uint32(B)+6)) = uint8(hB)
	C = dR
	D = dP
d:
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(D)
	goto b
K:
	k = l3
	goto L
M:
	cx = cu + 1
	goto N
Q:
	Fn17626(m, i, af, cz)
	a = m.M
	cA = af + T&-64
	U = T & 63
	goto R
ag:
	if k != 0 {
		goto ah
	}
ai:
	gN = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = gN + k
	goto e
O:
	aw = l0 + 600
	cy = aw + ad
	if uint32(k+ad|k) < 64 {
		goto ag
	}
	ae = 64 - ad
	if ae != 0 {
		goto aj
	}
ak:
	Fn17626(m, i, aw, 1)
	a = m.M
	base.MemoryFill(m, aw, int32(0), int32(68))
	af = l2 + ae
	T = k - ae
	goto P
aj:
	base.MemoryCopy(m, cy, l2, ae)
	goto ak
ah:
	base.MemoryCopy(m, cy, l2, k)
	goto ai
f:
	return 0
S:
	cE = cB + 1
	goto T
W:
	Fn17626(m, i, ai, cG)
	a = m.M
	cH = ai + V&-64
	W = V & 63
	goto X
al:
	base.MemoryCopy(m, cF, N, O)
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = gQ + O
	goto h
U:
	ax = l0 + 600
	cF = ax + ag
	if uint32(O+ag|O) < 64 {
		goto al
	}
	ah = 64 - ag
	if ah != 0 {
		goto am
	}
an:
	Fn17626(m, i, ax, 1)
	a = m.M
	base.MemoryFill(m, ax, int32(0), int32(68))
	ai = N + ah
	V = O - ah
	goto V
am:
	base.MemoryCopy(m, cF, N, ah)
	goto an
Y:
	n = l1
	o = l1
	cL = cI
	cM = cK
	u = cJ
ao:
	aj = 1
	f = 255
	cN = b + (u+aj)&f
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	cO = ay + cL
	cP = b + cO&f
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(cQ)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(ay)
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(b+(ay+cQ)&f))))
	gV = gT ^ gU
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(gV)
	az = 2
	cR = b + (u+az)&f
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	cS = aA + cO
	cT = b + cS&f
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(cU)
	*(*uint8)(unsafe.Add(a, uint32(cT))) = uint8(aA)
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(n+aj))))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aA+cU)&f))))
	gY = gW ^ gX
	*(*uint8)(unsafe.Add(a, uint32(o+aj))) = uint8(gY)
	aB = 3
	cV = b + (u+aB)&f
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	cW = aC + cS
	cX = b + cW&f
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(cY)
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(aC)
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(n+az))))
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aC+cY)&f))))
	g1 = gZ ^ g0
	*(*uint8)(unsafe.Add(a, uint32(o+az))) = uint8(g1)
	aD = 4
	cZ = b + (u+aD)&f
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	c0 = aE + cW
	c1 = b + c0&f
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	*(*uint8)(unsafe.Add(a, uint32(cZ))) = uint8(c2)
	*(*uint8)(unsafe.Add(a, uint32(c1))) = uint8(aE)
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(n+aB))))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aE+c2)&f))))
	g4 = g2 ^ g3
	*(*uint8)(unsafe.Add(a, uint32(o+aB))) = uint8(g4)
	aF = 5
	c3 = b + (u+aF)&f
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	c4 = aG + c0
	c5 = b + c4&f
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	*(*uint8)(unsafe.Add(a, uint32(c3))) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(aG)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+aD))))
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aG+c6)&f))))
	g7 = g5 ^ g6
	*(*uint8)(unsafe.Add(a, uint32(o+aD))) = uint8(g7)
	aH = 6
	c7 = b + (u+aH)&f
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	c8 = aI + c4
	c9 = b + c8&f
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(da)
	*(*uint8)(unsafe.Add(a, uint32(c9))) = uint8(aI)
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(n+aF))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aI+da)&f))))
	ha = g8 ^ g9
	*(*uint8)(unsafe.Add(a, uint32(o+aF))) = uint8(ha)
	aJ = 7
	db = b + (u+aJ)&f
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	dc = aK + c8
	dd = b + dc&f
	de = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	*(*uint8)(unsafe.Add(a, uint32(db))) = uint8(de)
	*(*uint8)(unsafe.Add(a, uint32(dd))) = uint8(aK)
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(n+aH))))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aK+de)&f))))
	hd = hb ^ hc
	*(*uint8)(unsafe.Add(a, uint32(o+aH))) = uint8(hd)
	aL = 8
	aM = u + aL
	df = b + aM&f
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	aO = aN + dc
	dg = b + aO&f
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	*(*uint8)(unsafe.Add(a, uint32(df))) = uint8(dh)
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(aN)
	he = int32(*(*uint8)(unsafe.Add(a, uint32(n+aJ))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(b+(aN+dh)&f))))
	hg = he ^ hf
	*(*uint8)(unsafe.Add(a, uint32(o+aJ))) = uint8(hg)
	di = o + aL
	dj = n + aL
	dk = cM - aj
	if dk != 0 {
		n = dj
		o = di
		cL = aO
		cM = dk
		u = aM
		goto ao
	}
	A = dj
	B = di
	aP = aO
	v = aM
	goto Z
aa:
	C = aS
	D = dm
	goto d
ab:
	C = aV
	D = dr
	goto d
ac:
	C = aY
	D = dw
	goto d
ad:
	C = a1
	D = dB
	goto d
ae:
	C = a4
	D = dG
	goto d
af:
	C = a7
	D = dL
	goto d
m:
	p = l2
	q = l1
	dX = dU
	dY = dW
	w = dV
ap:
	ak = 1
	g = 255
	dZ = c + (w+ak)&g
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dZ))))
	d0 = ba + dX
	d1 = c + d0&g
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1))))
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(d2)
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(ba)
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(c+(ba+d2)&g))))
	hE = hC ^ hD
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(hE)
	bb = 2
	d3 = c + (w+bb)&g
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d3))))
	d4 = bc + d0
	d5 = c + d4&g
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	*(*uint8)(unsafe.Add(a, uint32(d3))) = uint8(d6)
	*(*uint8)(unsafe.Add(a, uint32(d5))) = uint8(bc)
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(p+ak))))
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bc+d6)&g))))
	hH = hF ^ hG
	*(*uint8)(unsafe.Add(a, uint32(q+ak))) = uint8(hH)
	bd = 3
	d7 = c + (w+bd)&g
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	d8 = be + d4
	d9 = c + d8&g
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	*(*uint8)(unsafe.Add(a, uint32(d7))) = uint8(ea)
	*(*uint8)(unsafe.Add(a, uint32(d9))) = uint8(be)
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(p+bb))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+(be+ea)&g))))
	hK = hI ^ hJ
	*(*uint8)(unsafe.Add(a, uint32(q+bb))) = uint8(hK)
	bf = 4
	eb = c + (w+bf)&g
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = bg + d8
	ed = c + ec&g
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(ed))))
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(ee)
	*(*uint8)(unsafe.Add(a, uint32(ed))) = uint8(bg)
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(p+bd))))
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bg+ee)&g))))
	hN = hL ^ hM
	*(*uint8)(unsafe.Add(a, uint32(q+bd))) = uint8(hN)
	bh = 5
	ef = c + (w+bh)&g
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ef))))
	eg = bi + ec
	eh = c + eg&g
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	*(*uint8)(unsafe.Add(a, uint32(ef))) = uint8(ei)
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(bi)
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(p+bf))))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bi+ei)&g))))
	hQ = hO ^ hP
	*(*uint8)(unsafe.Add(a, uint32(q+bf))) = uint8(hQ)
	bj = 6
	ej = c + (w+bj)&g
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	ek = bk + eg
	el = c + ek&g
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el))))
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(em)
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(bk)
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(p+bh))))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bk+em)&g))))
	hT = hR ^ hS
	*(*uint8)(unsafe.Add(a, uint32(q+bh))) = uint8(hT)
	bl = 7
	en = c + (w+bl)&g
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	eo = bm + ek
	ep = c + eo&g
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	*(*uint8)(unsafe.Add(a, uint32(en))) = uint8(eq)
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(bm)
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(p+bj))))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bm+eq)&g))))
	hW = hU ^ hV
	*(*uint8)(unsafe.Add(a, uint32(q+bj))) = uint8(hW)
	bn = 8
	bo = w + bn
	er = c + bo&g
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	bq = bp + eo
	es = c + bq&g
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es))))
	*(*uint8)(unsafe.Add(a, uint32(er))) = uint8(et)
	*(*uint8)(unsafe.Add(a, uint32(es))) = uint8(bp)
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(p+bl))))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(c+(bp+et)&g))))
	hZ = hX ^ hY
	*(*uint8)(unsafe.Add(a, uint32(q+bl))) = uint8(hZ)
	eu = q + bn
	ev = p + bn
	ew = dY - ak
	if ew != 0 {
		p = ev
		q = eu
		dX = bq
		dY = ew
		w = bo
		goto ap
	}
	E = ev
	F = eu
	br = bq
	x = bo
	goto n
o:
	G = bu
	H = ey
	goto a
p:
	G = bx
	H = eD
	goto a
q:
	G = bA
	H = eI
	goto a
r:
	G = bD
	H = eN
	goto a
s:
	G = bG
	H = eS
	goto a
t:
	G = bJ
	H = eX
	goto a
u:
	if j == 0 {
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e8 = e7 + j<<3
	if uint32(e8) < uint32(e7) {
		goto aq
	}
	e9 = e6
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e8
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e9 + int32(uint32(j)>>29)
	al = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if al != 0 {
		goto as
	}
	an = l1
	X = j
at:
	fb = int32(uint32(X) >> 6)
	if fb != 0 {
		goto au
	}
	fc = an
	Y = X
av:
	if Y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = Y
	if Y == 0 {
		goto g
	}
	base.MemoryCopy(m, l0+600, fc, Y)
g:
	in = Fn17628(m, t, e)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto f
	}
	base.MemoryCopy(m, e, l0+484, int32(92))
	R = 16
	fd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ff = fe + 128
	if uint32(ff) < uint32(fe) {
		goto aw
	}
	fg = fd
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ff
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = fg + 0
	ao = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if ao != 0 {
		goto ay
	}
	aq = t
	Z = R
az:
	fi = int32(uint32(Z) >> 6)
	if fi != 0 {
		goto aA
	}
	fj = aq
	aa = Z
aB:
	if aa == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aa
	if aa == 0 {
		goto i
	}
	base.MemoryCopy(m, l0+600, fj, aa)
i:
	iq = Fn17628(m, t, e)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto f
	}
	fk = 0
	ar = fk
	fl = fk
aC:
	fm = l1 + j + ar
	is = int32(*(*uint8)(unsafe.Add(a, uint32(fm))))
	fn = t + ar
	it = int32(*(*uint8)(unsafe.Add(a, uint32(fn))))
	fo = 1
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(fm+fo))))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(fn+fo))))
	fp = fl | (is ^ it) | (iu ^ iv)
	fq = ar + 2
	if 16 != fq {
		ar = fq
		fl = fp
		goto aC
	}
	if fp == 0 {
		goto b
	}
	cr = cs
	goto j
aq:
	e9 = e6 + 1
	goto ar
au:
	Fn17626(m, e, an, fb)
	a = m.M
	fc = an + X&-64
	Y = X & 63
	goto av
aD:
	if j != 0 {
		goto aE
	}
aF:
	im = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = im + j
	goto g
as:
	bM = l0 + 600
	fa = bM + al
	if uint32(j+al|j) < 64 {
		goto aD
	}
	am = 64 - al
	if am != 0 {
		goto aG
	}
aH:
	Fn17626(m, e, bM, 1)
	a = m.M
	base.MemoryFill(m, bM, int32(0), int32(68))
	an = l1 + am
	X = j - am
	goto at
aG:
	base.MemoryCopy(m, fa, l1, am)
	goto aH
aE:
	base.MemoryCopy(m, fa, l1, j)
	goto aF
aw:
	fg = fd + 1
	goto ax
aA:
	Fn17626(m, e, aq, fi)
	a = m.M
	fj = aq + Z&-64
	aa = Z & 63
	goto aB
aI:
	base.MemoryCopy(m, fh, t, R)
	ip = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = ip + R
	goto i
ay:
	bN = l0 + 600
	fh = bN + ao
	if uint32(R+ao|R) < 64 {
		goto aI
	}
	ap = 64 - ao
	if ap != 0 {
		goto aJ
	}
aK:
	Fn17626(m, e, bN, 1)
	a = m.M
	base.MemoryFill(m, bN, int32(0), int32(68))
	aq = t + ap
	Z = R - ap
	goto az
aJ:
	base.MemoryCopy(m, fh, t, ap)
	goto aK
v:
	fu = fr + 1
	goto w
z:
	Fn17626(m, e, au, fw)
	a = m.M
	fx = au + ab&-64
	ac = ab & 63
	goto A
aL:
	if l3 != 0 {
		goto aM
	}
aN:
	iw = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = iw + l3
	goto b
x:
	bO = l0 + 600
	fv = bO + as
	if uint32(l3+as|l3) < 64 {
		goto aL
	}
	at = 64 - as
	if at != 0 {
		goto aO
	}
aP:
	Fn17626(m, e, bO, 1)
	a = m.M
	base.MemoryFill(m, bO, int32(0), int32(68))
	au = l1 + at
	ab = l3 - at
	goto y
aO:
	base.MemoryCopy(m, fv, l1, at)
	goto aP
aM:
	base.MemoryCopy(m, fv, l1, l3)
	goto aN
C:
	r = l2
	s = l1
	fB = fy
	fC = fA
	y = fz
aQ:
	av = 1
	h = 255
	fD = d + (y+av)&h
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	fE = bP + fB
	fF = d + fE&h
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(fF))))
	*(*uint8)(unsafe.Add(a, uint32(fD))) = uint8(fG)
	*(*uint8)(unsafe.Add(a, uint32(fF))) = uint8(bP)
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bP+fG)&h))))
	iz = ix ^ iy
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(iz)
	bQ = 2
	fH = d + (y+bQ)&h
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	fI = bR + fE
	fJ = d + fI&h
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(fJ))))
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(fK)
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(bR)
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(r+av))))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bR+fK)&h))))
	iC = iA ^ iB
	*(*uint8)(unsafe.Add(a, uint32(s+av))) = uint8(iC)
	bS = 3
	fL = d + (y+bS)&h
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(fL))))
	fM = bT + fI
	fN = d + fM&h
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	*(*uint8)(unsafe.Add(a, uint32(fL))) = uint8(fO)
	*(*uint8)(unsafe.Add(a, uint32(fN))) = uint8(bT)
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(r+bQ))))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bT+fO)&h))))
	iF = iD ^ iE
	*(*uint8)(unsafe.Add(a, uint32(s+bQ))) = uint8(iF)
	bU = 4
	fP = d + (y+bU)&h
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(fP))))
	fQ = bV + fM
	fR = d + fQ&h
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	*(*uint8)(unsafe.Add(a, uint32(fP))) = uint8(fS)
	*(*uint8)(unsafe.Add(a, uint32(fR))) = uint8(bV)
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(r+bS))))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bV+fS)&h))))
	iI = iG ^ iH
	*(*uint8)(unsafe.Add(a, uint32(s+bS))) = uint8(iI)
	bW = 5
	fT = d + (y+bW)&h
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	fU = bX + fQ
	fV = d + fU&h
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(fW)
	*(*uint8)(unsafe.Add(a, uint32(fV))) = uint8(bX)
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+bU))))
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bX+fW)&h))))
	iL = iJ ^ iK
	*(*uint8)(unsafe.Add(a, uint32(s+bU))) = uint8(iL)
	bY = 6
	fX = d + (y+bY)&h
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(fX))))
	fY = bZ + fU
	fZ = d + fY&h
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	*(*uint8)(unsafe.Add(a, uint32(fX))) = uint8(f0)
	*(*uint8)(unsafe.Add(a, uint32(fZ))) = uint8(bZ)
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(r+bW))))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d+(bZ+f0)&h))))
	iO = iM ^ iN
	*(*uint8)(unsafe.Add(a, uint32(s+bW))) = uint8(iO)
	b0 = 7
	f1 = d + (y+b0)&h
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
	f2 = b1 + fY
	f3 = d + f2&h
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	*(*uint8)(unsafe.Add(a, uint32(f1))) = uint8(f4)
	*(*uint8)(unsafe.Add(a, uint32(f3))) = uint8(b1)
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(r+bY))))
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b1+f4)&h))))
	iR = iP ^ iQ
	*(*uint8)(unsafe.Add(a, uint32(s+bY))) = uint8(iR)
	b2 = 8
	b3 = y + b2
	f5 = d + b3&h
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	b5 = b4 + f2
	f6 = d + b5&h
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	*(*uint8)(unsafe.Add(a, uint32(f5))) = uint8(f7)
	*(*uint8)(unsafe.Add(a, uint32(f6))) = uint8(b4)
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(r+b0))))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(d+(b4+f7)&h))))
	iU = iS ^ iT
	*(*uint8)(unsafe.Add(a, uint32(s+b0))) = uint8(iU)
	f8 = s + b2
	f9 = r + b2
	ga = fC - av
	if ga != 0 {
		r = f9
		s = f8
		fB = b5
		fC = ga
		y = b3
		goto aQ
	}
	I = f9
	J = f8
	b6 = b5
	z = b3
	goto D
E:
	K = b9
	L = gc
	goto c
F:
	K = cc
	L = gh
	goto c
G:
	K = cf
	L = gm
	goto c
H:
	K = ci
	L = gs
	goto c
I:
	K = cl
	L = gx
	goto c
J:
	K = co
	L = gC
	goto c
}
func Fn19846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, y, h, b, c, i, k, z, A, l, B, n, o, C, D, E int32
	var e, p, q, r, f, g, d, s, F, G, t, H, u, v, w, I int32
	var J, K, j, L int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto d
	}
	if 1073741824 <= uint32(l3) {
		goto e
	}
	f = l1
	g = l2
	d = l3
f:
	if d != 0 {
		goto g
	}
h:
	j = 1
b:
	L = m.G0
	m.G0 = L + 32
	return j
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = l0 + 32
	b = l1
	c = l2
	i = l3
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if C&2 != 0 {
		goto k
	}
	Fn17211(m, c, b, 1073741824, o, h, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	e = 1073741824
	p = b + e
	q = c + e
	r = i - e
	if i < e {
		b = p
		c = q
		i = r
		goto i
	}
	f = p
	g = q
	d = r
	goto f
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	l = 1
	m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c, b, 1073741824, z, h, int32(uint32(A)>>(uint(l)%32))&l)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto c
	}
a:
	return 0
k:
	Fn17210(m, c, b, 1073741824, o, h, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s != 0 {
		goto l
	}
	u = l0 + 32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if I&2 != 0 {
		goto m
	}
	Fn17211(m, g, f, d, w, u, v)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
l:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	t = 1
	m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, g, f, d, F, l0+32, int32(uint32(G)>>(uint(t)%32))&t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = 1
	goto b
m:
	Fn17210(m, g, f, d, w, u, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = 1
	goto b
}
func Fn19894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, e, s, c, f, g, h, i, t, u, v int32
	var w, x, y, j, z, A, k, B, C, l, d int32
	n = m.G0
	b = n - 4192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = l3
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o != 47 {
		goto c
	}
d:
	Fn19895(m, b+4172, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+j))) = uint8(z)
	if 2 <= j {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 47227
	*(*int32)(unsafe.Add(a, uint32(b))) = 8831612
	k = 14
	Fn19851(m, k, 9005116, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = k
b:
	m.G0 = b + 4192
	return d
c:
	p = *(*int32)(unsafe.Add(a, _consts[85]))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, b - -64, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	Fn19895(m, b+4172, b - -64)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto d
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 47221
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8831612
	e = 14
	Fn19851(m, e, 9005116, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[51]))
	f = *(*int32)(unsafe.Add(a, _consts[59]))
	if f == 0 {
		goto h
	}
	h = f
i:
	if uint32(c) <= 76 {
		goto j
	}
	i = 0
k:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[60]))))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	v = Fn27816(m, t+24457136, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8875725
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47221
	Fn19851(m, 14, 8578844, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
	goto b
h:
	g = 25709480
	*(*int32)(unsafe.Add(a, _consts[59])) = g
	h = g
	goto i
j:
	i = c
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if C != 0 {
		goto m
	}
	l = 0
n:
	d = l
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	if A == 0 {
		goto l
	}
	goto f
m:
	l = 512
	goto n
}
func Fn20043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, n, T, av, o, U, v, V, w, x, W, p, X, Y, y, z int32
	var A, Z, aa, b, B, q, e, g, ab, aw, C, D, h, f, r, ax int32
	var E, d, s, ay, ac, F, G, H, ad, ae, af, k, I, ag, az, aA int32
	var ah, i, ai, t, J, K, L, aB, aC, N, aj, ak, O, al, aD, P int32
	var u, j, aE int32
	var c float64
	var l, am, Q, an, R, ao, S, ap, aq, ar, as, at int64
	au = m.G0
	n = au - 16
	m.G0 = n
	T = Fn20041(m, l0, n+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto m
	}
	if 0 < T {
		goto n
	}
o:
	m.G0 = n + 16
	return
m:
	return
n:
	c = *(*float64)(unsafe.Add(a, uint32(n)+8))
	if T&2 != 0 {
		goto c
	}
	if base.F64_lt(c, float64(-9.223372036854775e+18)) != 0 {
		l = int64(-9223372036854775807 - 1)
		goto d
	}
	if base.F64_gt(c, float64(9.223372036854775e+18)) != 0 {
		l = 9223372036854775807
		goto d
	}
	l = base.I64_trunc_sat_f64_s(c)
d:
	if base.F64_ne(c, float64(0)) != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
r:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	j = aD | 4
a:
	aE = j & 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(aE)
	goto o
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	u = P | 8
	if l1 == 0 {
		j = u
		goto a
	}
	if P&32 == 0 {
		goto s
	}
t:
	j = P&-3520 | 4
	goto a
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	V = 0
	am = 0
	w = 1
	if v == w {
		goto u
	}
	x = 3 - v
	W = U & -2
	if W <= x {
		z = x
		A = V
		goto f
	}
	p = x
v:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o+p))))
	Y = base.B2i32(X != 0)
	if X != 0 {
		z = p
		A = Y
		goto f
	}
	y = p + 2
	if y < W {
		p = y
		goto v
	}
	z = y
	A = Y
f:
	Z = 1
	aa = z ^ Z
	b = 2
	B = A
	q = o + v&Z
w:
	e = o + aa
	if uint32(e) <= uint32(q) {
		h = q
		f = w
		goto g
	}
	g = q
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[87]))))
	if aw&1 != 0 {
		goto y
	}
	switch ab - 43 {
	case 0:
		goto z
	default:
		D = g
	case 2:
		goto A
	}
h:
	h = D
	f = w
g:
	if uint32(e) <= uint32(h) {
		d = h
		goto i
	}
	r = h
B:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ax != 48 {
		d = r
		goto i
	}
	E = r + b
	if uint32(E) < uint32(e) {
		r = E
		goto B
	}
	d = E
i:
	if uint32(e) <= uint32(d) {
		goto C
	}
	s = 0
	Q = am
D:
	ay = int32(*(*int8)(unsafe.Add(a, uint32(s+d))))
	ac = ay - 48
	if 9 < uint32(ac) {
		G = s
		R = Q
		H = B
		goto E
	}
	an = base.I64_extend_i32_u(ac) + Q*10
	F = s + b
	if uint32(d+F) < uint32(e) {
		s = F
		Q = an
		goto D
	}
	G = F
	R = an
	H = 1
E:
	if 0 <= R {
		ad = H
		ae = G
		S = R
		goto j
	}
	if f != 0 {
		goto F
	}
	ao = int64(-9223372036854775807 - 1)
G:
	af = H
	k = G
	aq = ao
H:
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	if k != 0 {
		goto k
	}
	if h != d {
		goto k
	}
	i = -1
b:
	ai = b * 19
	if uint32(k) < uint32(ai) {
		O = i
		goto l
	}
	if uint32(ai) < uint32(k) {
		goto I
	}
	t = 0
	J = d
J:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[88]))))
	aB = base.B2i32(K != L)
	if aB == 0 {
		goto K
	}
L:
	if K != L {
		goto M
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(d+b*18))))
	N = aC - 56
N:
	if N < 0 {
		O = i
		goto l
	}
	if f != 0 {
		goto O
	}
	ar = int64(-9223372036854775807 - 1)
P:
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	if f != 0 {
		goto Q
	}
	aj = i
R:
	if N != 0 {
		goto S
	}
	ak = aj
T:
	O = ak
l:
	al = O
U:
	if al != 0 {
		goto c
	}
	goto r
p:
	if uint64(l-2251799813685248) < 18442240474082181120 {
		goto e
	}
	if base.I64_reinterpret_f64(c) != base.I64_reinterpret_f64(base.F64_convert_i64_s(l)) {
		goto e
	}
	goto q
u:
	aa = U
	b = 1
	B = V
	q = o
	goto w
y:
	C = g + b
	if uint32(C) < uint32(e) {
		g = C
		goto x
	}
	D = C
	goto h
z:
	D = g + b
	goto h
A:
	h = g + b
	f = 0
	goto g
j:
	if f != 0 {
		goto V
	}
	ap = 0 - S
W:
	af = ad
	k = ae
	aq = ap
	goto H
C:
	ad = 1
	ae = 0
	S = am
	goto j
F:
	ao = 9223372036854775807
	goto G
V:
	ap = S
	goto W
k:
	if af != 0 {
		i = B
		goto b
	}
	I = k + d
X:
	ag = 1
	az = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[87]))))
	if aA&ag == 0 {
		i = ag
		goto b
	}
	ah = I + b
	if uint32(ah) < uint32(e) {
		I = ah
		goto X
	}
	i = 0
	goto b
I:
	if f != 0 {
		goto Y
	}
	as = int64(-9223372036854775807 - 1)
Z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	al = 2
	goto U
K:
	if uint32(t) < 17 {
		t = t + 1
		J = J + b
		goto J
	}
	goto L
M:
	N = (base.I32_extend8_s(K) - base.I32_extend8_s(L)) * 10
	goto N
O:
	ar = 9223372036854775807
	goto P
Q:
	aj = 3
	goto R
S:
	ak = 2
	goto T
Y:
	as = 9223372036854775807
	goto Z
s:
	if base.F64_gt(base.F64_abs(c), float64(9.223372036854775e+18)) != 0 {
		j = u
		goto a
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		j = u
		goto a
	}
	at = base.I64_trunc_sat_f64_s(c)
	if 18446744073709551613 < uint64(at+9223372036854775807) {
		j = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto t
}
func Fn20301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, c, u, v, e, w, f, g, h, x, y int32
	var i, j, d, k, z, A, l, B, C, D, E, F, G, H, n, o int32
	var I, J, K int32
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = *(*int32)(unsafe.Add(a, uint32(r)+40))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = t + l1<<1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	e = u<<8 | v
	if uint32(s) < uint32(e+l2) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = Fn20325(m, l0, e, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if h != 0 {
		goto d
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	i = y - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(i)
	j = i & 65535
	if j == 0 {
		goto e
	}
	n = (j - l1) << 1
	if n != 0 {
		goto f
	}
g:
	o = f + g
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	*(*uint8)(unsafe.Add(a, uint32(o)+3)) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K + 2
a:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 80514
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	Fn19851(m, 11, 9005116, b)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 11
		goto a
	}
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	goto a
e:
	d = f + g
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(d)+1)) = k
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	l = 8
	B = int32(uint32(A) >> (uint(l) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	D = *(*int32)(unsafe.Add(a, uint32(C)+40))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(D)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(E)+40))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = F - (G + H) - l
	goto a
f:
	base.MemoryCopy(m, c, c+2, n)
	goto g
}
func Fn20634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, bv, f, e, bw, w, h, c, b, p, bx, ay, I, by, az, bz int32
	var bA, J, bB, bC, bD, aA, x, aB, bE, aC, bF, bG, bH, bI, bJ, aD int32
	var bK, aE, bL, aF, aG, bM, bN, bO, K, L, bP, N, aH, O, bQ, aI int32
	var aJ, P, bR, Q, y, aK, bS, bT, aL, bU, bV, R, aM, bW, bX, bY int32
	var aN, aO, aP, z, S, bZ, b0, b1, T, U, b2, b3, aQ, aR, b4, b5 int32
	var aS, V, aT, b6, W, X, b7, b8, Y, b9, ca, A, B, q, aU, aV int32
	var aW, cb, aX, Z, r, aa, ab, aY, ac, ad, aZ, ae, a0, s, a1, a2 int32
	var a3, cc, af, ag, t, cd, ah, ce, cf, a4, cg, ch, ai, ci, cj, ck int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, u int32
	var C, v, a5, a6, aj, a7, D, a8, a9, ak, E, ba, al, bb, am, an int64
	var bc, bd, be, i, l, ao, bf, bg, bh, ap, aq, F, ar, bi, bj, g int64
	var cz, cA, cB, cC, bk, bl, bm, G, bn, as, bo, bp, j, bq, br, H int64
	var at, au, bs, av, n, aw, k, bt, bu, o, d int64
	_, _ = ct, cv
	ax = 0
	bv = m.G0
	f = bv - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	e = Fn20047(m, l0, 8558088, f)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto g
	}
	if e == 0 {
		goto B
	}
	w = 0
	h = ax
C:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	c = w + e
	b = f + 12
	C = 0
	v = 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[89]))))
	switch bx {
	case 0:
		goto D
	case 1:
		goto E
	case 2, 27:
		j = v
		goto c
	case 3:
		goto k
	case 4, 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	case 8:
		goto I
	case 9:
		goto J
	case 10:
		goto K
	case 11:
		goto L
	case 12:
		goto M
	case 13:
		goto N
	case 14:
		goto O
	case 15:
		goto P
	case 16:
		goto Q
	case 17:
		goto R
	case 18:
		goto S
	case 19:
		goto T
	case 20:
		goto U
	case 21:
		goto V
	case 22:
		goto W
	case 23:
		goto X
	case 24:
		goto Y
	case 25:
		goto Z
	case 26:
		goto aa
	default:
	case 29:
		goto ab
	case 30:
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
b:
	o = 1
d:
	d = o
a:
	a4 = base.I32_wrap_i64(d)
	cg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch cg - 184 {
	case 0:
		ai = h
		goto l
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
af:
	ai = w + a4
l:
	w = w + a4
	h = ai
	goto C
e:
	m.G0 = f + 16
	return u
g:
	return 0
B:
	u = ax
	goto e
ae:
	if l0 == 0 {
		goto m
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(ci) <= uint32(e) {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(cj) <= uint32(e) {
		goto ag
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(e) < uint32(cl) {
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = e
	u = h
	goto e
f:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(t&255)+uint32(_consts[87]))))
	if cd&70 == 0 {
		o = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	ah = base.I32_wrap_i64(k) + c + 1
	bt = k
ah:
	bu = bt + 1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[87]))))
	if cf&70 != 0 {
		ah = ah + 1
		bt = bu
		goto ah
	}
	o = bu
	goto d
i:
	A = 0
	H = C
	B = aG
	q = aF
ai:
	if uint32((B-58)&255) <= 245 {
		goto aj
	}
	aW = q
ak:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(A+(c+1)))))
	A = A + 1
	H = H + 1
	B = cb
	q = aW
	goto ai
c:
	Y = c + base.I32_wrap_i64(j)
	bq = j - 1
al:
	br = bq + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[87]))))
	if ca&70 != 0 {
		Y = Y + 1
		bq = br
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	d = br
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	d = 0
	goto a
ac:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b7 != 187 {
		j = v
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if b8 != 191 {
		j = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	d = 3
	goto a
D:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b5 != 39 {
		j = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	aS = c + 1
	bm = 1
am:
	G = bm + 1
	V = aS + 1
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[87]))))
	if b6&8 != 0 {
		aS = V
		bm = G
		goto am
	}
	if aT == 39 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	W = V
	as = G
ap:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if X == 0 {
		goto p
	}
	if X == 39 {
		goto p
	}
	W = W + 1
	as = as + 1
	goto ap
E:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[89]))))
	if 2 < uint32(bV) {
		j = v
		goto c
	}
	R = c + 2
	bj = 1
aq:
	g = bj + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[89]))))
	if uint32(bW) < 3 {
		R = R + 1
		bj = g
		goto aq
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[87]))))
	if bX&70 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(g)-1))))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[90]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[90]))))
	cB = base.I64_rem_s(g^(cz*3^cA<<2), int64(127))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cB))+uint32(_consts[91]))))
	if aO != 0 {
		goto as
	}
q:
	d = g
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aI == 0 {
		goto at
	}
	aJ = aI
	i = 1
	l = C
au:
	P = aJ & 255
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[87]))))
	if bR&70 != 0 {
		goto av
	}
	if P != 40 {
		goto r
	}
	if l <= 0 {
		goto r
	}
	Q = c + base.I32_wrap_i64(i) + 1
	ao = i + 1
aw:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if y == 0 {
		goto ax
	}
	bf = ao + 1
	if y != 41 {
		goto ay
	}
az:
	if y == 41 {
		o = bf
		goto d
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	d = ao
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	O = c + 1
	bd = C
aA:
	be = bd + 1
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if 246 <= uint32((bQ-58)&255) {
		O = O + 1
		bd = be
		goto aA
	}
	o = be
	goto d
aB:
	N = c + 1
	an = 1
aC:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aH == 0 {
		goto aD
	}
	bc = an + 1
	if aH != 93 {
		N = N + 1
		an = bc
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	d = bc
	goto a
k:
	aF = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aG != 48 {
		goto i
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bM|32 != 120 {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[87]))))
	if bO&8 == 0 {
		goto i
	}
	K = c + 3
	am = 3
aE:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[87]))))
	if bP&8 == 0 {
		goto aF
	}
aG:
	K = K + 1
	am = am + 1
	goto aE
aa:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 245 < uint32((bL-58)&255) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto b
aH:
	if p == 39 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	d = E
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	d = bb
	goto a
aJ:
	ak = 1
	aD = ay
aK:
	if p == aD&255 {
		goto aL
	}
	ba = ak
aM:
	al = ba + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(al)))))
	if aE != 0 {
		ak = al
		aD = aE
		goto aK
	}
	bb = al
	goto s
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto b
X:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto b
K:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bJ != 124 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	d = 2
	goto a
P:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bI != 61 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	d = 2
	goto a
N:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch bH - 61 {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto b
M:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch bG - 60 {
	case 0:
		goto aR
	case 1:
		goto aS
	case 2:
		goto aT
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bF == 61 {
		goto aU
	}
	a9 = 1
aV:
	d = a9
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto b
Q:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bD != 42 {
		goto o
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aA == 0 {
		goto o
	}
	x = c + 3
	D = 3
	aB = aA
aW:
	if aB&255 == 42 {
		goto aX
	}
aY:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aC == 0 {
		a8 = D
		goto t
	}
	x = x + 1
	D = D + 1
	aB = aC
	goto aW
V:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto b
T:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto b
R:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto b
L:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch bA - 45 {
	case 0:
		goto aZ
	default:
	case 17:
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto b
H:
	I = c + 1
	a5 = C
a1:
	a6 = a5 + 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	az = 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[87]))))
	if bz&az != 0 {
		I = I + az
		a5 = a6
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	d = a6
	goto a
I:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ay != 0 {
		goto aJ
	}
	bb = 1
	goto s
J:
	if p != 93 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	d = 1
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bC == 62 {
		goto a2
	}
	a7 = 2
a3:
	d = a7
	goto a
aZ:
	J = c + 2
	aj = 2
a4:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	switch bB {
	case 0, 10:
		goto a5
	default:
	}
	J = J + 1
	aj = aj + 1
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	d = aj
	goto a
a2:
	a7 = 3
	goto a3
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	d = a8
	goto a
a6:
	a8 = D + 1
	goto t
aX:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bE == 47 {
		goto a6
	}
	goto aY
aU:
	a9 = 2
	goto aV
aR:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	d = 2
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	d = 2
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	d = 2
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	d = 2
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	d = 2
	goto a
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto b
aN:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto b
aL:
	E = ak + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(E)))))
	if bK != p {
		goto aH
	}
	ba = E
	goto aM
aI:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	d = E
	goto a
aF:
	if L != 95 {
		k = am
		t = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto aG
aD:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	d = an
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	d = bi
	goto a
at:
	bi = 1
	goto u
a7:
	if ar != 0 {
		o = F
		goto d
	}
	bi = F
	goto u
j:
	goto a7
v:
	aq = bh + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(aq)))))
	if aL != 0 {
		aJ = aL
		i = aq
		l = ap
		goto au
	}
	F = aq
	ar = ap
	goto j
av:
	bh = i
	ap = l + 1
	goto v
r:
	if P != 58 {
		F = i
		ar = l
		goto j
	}
	bg = i + 1
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(bg)))))
	if bT != 58 {
		F = i
		ar = l
		goto j
	}
	bh = bg
	ap = l
	goto v
ay:
	aK = 1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[87]))))
	if bS&aK == 0 {
		Q = Q + aK
		ao = bf
		goto aw
	}
	goto az
ar:
	j = g + 1
	goto c
w:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[92]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	goto q
as:
	aP = aO
a8:
	z = aP & 255
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[93]))))
	if g != cC {
		goto h
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[94]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[95]))))
	if aN&223 != bZ {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[96]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b0 != b1&223 {
		goto h
	}
	if g < 3 {
		goto w
	}
	bk = g - 2
	T = c + 2
	U = S + 23762786
a9:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if b2 != b3&223 {
		goto h
	}
	aQ = 1
	bl = bk - 1
	if bl != 0 {
		bk = bl
		T = T + aQ
		U = U + aQ
		goto a9
	}
	goto w
h:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[97]))))
	if aR != 0 {
		aP = aR
		goto a8
	}
	goto q
x:
	d = bp + bo
	goto a
an:
	bn = 1
	if G&bn == 0 {
		bo = G
		bp = bn
		goto x
	}
	goto ao
ba:
	bo = as
	bp = base.I64_extend_i32_u(base.B2i32(X != 0))
	goto x
p:
	goto ba
y:
	if (s|32)&255 != 101 {
		k = n
		t = s
		goto f
	}
	a2 = c + a0
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2+1))))
	if uint32((a3-58)&255) <= 245 {
		goto bb
	}
bc:
	if a1 == 156 {
		goto bd
	}
be:
	af = base.I32_wrap_i64(n) + c + 2
	aw = n + 2
bf:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((ag-58)&255) <= 245 {
		goto bg
	}
bh:
	af = af + 1
	aw = aw + 1
	goto bf
z:
	r = aX
	au = H
	ab = 154
	ac = q
	Z = r
	at = au
	aa = ab
	aY = ac
A:
	if Z == 0 {
		goto bi
	}
	ad = base.I32_wrap_i64(at)
	bs = at
bj:
	aZ = ad + 1
	av = bs + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(c+1)))))
	if 245 < uint32((ae-58)&255) {
		ad = aZ
		bs = av
		goto bj
	}
	if ae&255 != 95 {
		a0 = aZ
		n = av
		s = ae
		a1 = aY
		goto y
	}
	r = 0
	au = av
	ab = 183
	Z = r
	at = au
	aa = ab
	goto A
bk:
	aX = 1
	goto z
aj:
	aU = B & 255
	if aU == 95 {
		aV = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = aV
		aW = aV
		goto ak
	}
	if aU != 46 {
		a0 = A
		n = H
		s = B
		a1 = q
		goto y
	}
	if q != 156 {
		goto bk
	}
	aX = 0
	goto z
bi:
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	r = 1
	ac = aa
	Z = r
	aY = ac
	goto A
bb:
	switch a3 - 43 {
	case 0, 2:
	default:
		k = n
		t = s
		goto f
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(a2+2))))
	if uint32((cc-58)&255) < 246 {
		k = n
		t = s
		goto f
	}
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto be
bg:
	if ag&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto bh
	}
	k = aw
	t = ag
	goto f
ad:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ch == 45 {
		ai = h
		goto l
	}
	goto af
m:
	cp = *(*int32)(unsafe.Add(a, _consts[98]))
	if cp != 0 {
		goto bl
	}
bm:
	cx = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[cx].(func(*base.Module, int32))(m, e)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto g
	}
	u = h
	goto e
n:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if cn == 0 {
		goto m
	}
	Fn19856(m, l0, e)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto g
	}
	u = h
	goto e
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = e
	u = h
	goto e
bl:
	cq = *(*int32)(unsafe.Add(a, _consts[100]))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto g
	}
	ct = 25702016
	cu = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = cu - cr
	cv = 25702052
	cw = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = cw - 1
	goto bm
}
func Fn20666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, p, i, q, r, s, c, j, d, t, k, u, v, w, e, l int32
	var g, x, y, z, A, b, n, h, B, C, D, E, F, o int32
	_, _ = q, y
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if p <= f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = s + f*20
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(c))) = 73
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if t <= d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = d + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	e = w + d*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = 36
	l = d
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if x <= g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = g + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = A + g*20
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 96
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if 0 < h {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if E != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	o = F + l*20
k:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = h
	return
b:
	i = 0
	q = Fn20060(m, l0, 73, i, l2, i)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
d:
	k = 0
	u = Fn20060(m, l0, 36, l1, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = u
	goto e
f:
	y = Fn20060(m, l0, 96, l1, 0, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	C = 128
	*(*uint16)(unsafe.Add(a, uint32(B+h*20-18))) = uint16(C)
	goto i
j:
	o = 25702520
	goto k
}
func Fn20782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, t, u, v, w, x, b, j, y, k, z, A, l, n, B int32
	var C, D, E, F, G, H, I, J, K, o, L, e, N, p, f, g int32
	var h, q, O, P, r, s, Q, R, S, T, U, c int32
	d = 0
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+50)))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	if i != t {
		c = d
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if u != v {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+54)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	if w != x {
		c = d
		goto a
	}
	if i != 0 {
		goto e
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	T = Fn20651(m, 0, R, S, -1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	c = base.B2i32(T == 0)
a:
	return c
e:
	b = d
g:
	j = b << 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j+y))))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z+j))))
	if k != A {
		goto h
	}
	if k == 65534 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+b))))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+b))))
	if I != K {
		goto k
	}
	o = b << 2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(o+L)))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	p = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if p == 0 {
		goto l
	}
	if e == 0 {
		goto m
	}
	f = e
	g = p
n:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if h == q {
		goto o
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[90]))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[90]))))
	if O == P {
		goto b
	}
	return 0
h:
	return 0
i:
	l = 0
	n = b << 4
	B = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	C = *(*int32)(unsafe.Add(a, uint32(n+B)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(D+n)+8))
	F = Fn20651(m, l, C, E, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	if F != 0 {
		c = l
		goto a
	}
	goto j
c:
	return 0
k:
	return 0
d:
	s = b + 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+50)))
	if uint32(s) < uint32(Q) {
		b = s
		goto g
	}
	goto f
l:
	if e == 0 {
		goto d
	}
	return 0
m:
	return 0
b:
	r = 1
	f = f + r
	g = g + r
	goto n
o:
	if h == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn20845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, K, L, v, h, l, N, O, P, Q, w, i, n, R, S, T int32
	var x, o, p, y, g, U, V, W, X int32
	var Y, Z, b, z, aa, ab, j, ac, A, B, d, q, r, C, D, E float64
	var s, t, e, F, G, k, ad, ae, f float64
	var af, ag, c, H, I, u int64
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = Fn20040(m, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	v = 1
	if uint32(v) < uint32(K-v) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if l&8 != 0 {
		goto j
	}
	if l&36 != 0 {
		goto k
	}
	if l&18 == 0 {
		goto a
	}
	Z = Fn19869(m, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = Z
f:
	if base.F64_le(b, float64(0)) != 0 {
		goto a
	}
	if l1 == 2 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+8))
	switch T - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	ae = Fn27843(m, b)
	a = m.M
	f = ae
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if U&144 != 0 {
		goto o
	}
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(W)
g:
	if base.F64_ne(f, f) != 0 {
		goto a
	}
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(X)
	*(*float64)(unsafe.Add(a, uint32(g))) = f
a:
	return
b:
	return
j:
	Y = *(*float64)(unsafe.Add(a, uint32(h)))
	b = Y
	goto f
k:
	af = *(*int64)(unsafe.Add(a, uint32(h)))
	b = base.F64_convert_i64_s(af)
	goto f
l:
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = Fn20040(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	w = 1
	if uint32(w) < uint32(P-w) {
		goto a
	}
	z = Fn27843(m, b)
	a = m.M
	if base.F64_le(z, float64(0)) != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	if n&8 != 0 {
		goto p
	}
	if n&36 != 0 {
		goto q
	}
	if n&18 == 0 {
		goto a
	}
	ab = Fn19869(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	j = ab
h:
	if base.F64_le(j, float64(0)) != 0 {
		goto a
	}
	ac = Fn27843(m, j)
	a = m.M
	f = base.F64_div(ac, z)
	goto c
p:
	aa = *(*float64)(unsafe.Add(a, uint32(i)))
	j = aa
	goto h
q:
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	j = base.F64_convert_i64_s(ag)
	goto h
n:
	ad = Fn27846(m, b)
	a = m.M
	f = ad
	goto c
m:
	c = base.I64_reinterpret_f64(b)
	if c <= 4503599627370495 {
		goto r
	}
	if 9218868437227405311 < uint64(c) {
		G = b
		goto i
	}
	x = -1023
	H = int64(uint64(c) >> 32)
	if H != 1072693248 {
		goto s
	}
	if base.I32_wrap_i64(c) != 0 {
		u = c
		o = x
		p = 1072693248
		goto d
	}
	k = float64(0)
e:
	f = k
	goto c
i:
	k = G
	goto e
d:
	y = p + 614242
	A = base.F64_convert_i32_s(int32(uint32(y)>>20) + o)
	B = base.F64_mul(A, float64(0.30102999566361177))
	d = base.F64_add(base.F64_reinterpret_i64(u&4294967295|base.I64_extend_i32_u(y&1048575+1072079006)<<32), float64(-1))
	q = base.F64_mul(d, base.F64_mul(d, float64(0.5)))
	r = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(d, q)) & -4294967296)
	C = float64(0.4342944818781689)
	D = base.F64_mul(r, C)
	E = base.F64_add(B, D)
	s = base.F64_div(d, base.F64_add(d, float64(2)))
	t = base.F64_mul(s, s)
	e = base.F64_mul(t, t)
	F = base.F64_add(base.F64_mul(s, base.F64_add(q, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(t, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(d, r), q))
	G = base.F64_add(E, base.F64_add(base.F64_add(D, base.F64_sub(B, E)), base.F64_add(base.F64_mul(F, C), base.F64_add(base.F64_mul(A, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(F, r), float64(2.5082946711645275e-11))))))
	goto i
t:
	I = base.I64_reinterpret_f64(base.F64_mul(b, float64(1.8014398509481984e+16)))
	u = I
	o = -1077
	p = base.I32_wrap_i64(int64(uint64(I) >> 32))
	goto d
r:
	if base.F64_eq(b, float64(0)) != 0 {
		goto u
	}
	if 0 <= c {
		goto t
	}
	k = base.F64_div(base.F64_sub(b, b), float64(0))
	goto e
u:
	k = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
s:
	u = c
	o = x
	p = base.I32_wrap_i64(H)
	goto d
o:
	Fn19922(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn20948(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, d, j, t, u int64
	var k, v, b, w, l, x, n, y, e, o, f, p, c, q, r, z int32
	var s, A, B, C, D, E, F, G, H, I, J int32
	_, _ = E, G
	g = 256
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+52)))
	i = h << 1
	if uint64(i) <= uint64(g) {
		goto e
	}
	d = i
f:
	if h == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if k == 0 {
		goto b
	}
	m.T0[k].(func(*base.Module))(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	j = d << 2
	b = Fn19863(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	l = base.I32_wrap_i64(j)
	if l == 0 {
		goto c
	}
	base.MemoryFill(m, b, int32(0), l)
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if x == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[104]))
	if n == 0 {
		goto d
	}
	m.T0[n].(func(*base.Module))(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	if b != 0 {
		goto g
	}
h:
	return
e:
	d = g
	goto f
a:
	return
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o != 0 {
		goto i
	}
	if e == 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[98]))
	if A != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[I].(func(*base.Module, int32))(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b
	goto h
i:
	f = 0
n:
	p = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	if p != 0 {
		goto o
	}
p:
	s = f + 1
	if s != o {
		f = s
		goto n
	}
	goto k
o:
	c = p
q:
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	u = base.I64_rem_u_s(t, d)
	r = b + base.I32_wrap_i64(u)<<2
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	if q != 0 {
		c = q
		goto q
	}
	goto p
l:
	B = *(*int32)(unsafe.Add(a, _consts[100]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25702016
	F = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = F - C
	G = 25702052
	H = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = H - 1
	goto m
}
func Fn21174(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, r, s, t, u, j, v, w, x, b, y, z, A, B, C int32
	var h, D, E, F, i, G, H, k, I, c, l, d, e int32
	var n, o, p, q int64
	_ = E
	f = 0
	g = 7
	r = Fn19861(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		d = f
		e = g
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[98]))
	if t != 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[106]))
	k = m.T0[H].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		d = f
		e = g
		goto b
	}
	c = k
d:
	l = 0
	base.MemoryFill(m, c, l, int32(2048))
	d = c
	e = l
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return e
a:
	return 0
e:
	u = *(*int32)(unsafe.Add(a, _consts[105]))
	j = m.T0[u].(func(*base.Module, int32) int32)(m, 2048)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[107]))
	if uint32(w) <= 2047 {
		goto f
	}
g:
	n = *(*int64)(unsafe.Add(a, _consts[108]))
	if n <= 0 {
		goto c
	}
	o = base.I64_extend_i32_s(j)
	p = int64(*(*uint32)(unsafe.Add(a, _consts[101])))
	if n-o <= p {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = 0
c:
	x = *(*int32)(unsafe.Add(a, _consts[106]))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b == 0 {
		d = f
		e = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[100]))
	A = m.T0[z].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[101]))
	h = A + C
	*(*int32)(unsafe.Add(a, _consts[101])) = h
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	if uint32(D) < uint32(h) {
		goto i
	}
j:
	E = 25702052
	F = *(*int32)(unsafe.Add(a, _consts[102]))
	i = F + 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	G = *(*int32)(unsafe.Add(a, _consts[111]))
	if uint32(i) <= uint32(G) {
		c = b
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = i
	c = b
	goto d
f:
	*(*int32)(unsafe.Add(a, _consts[107])) = 2048
	goto g
h:
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
	q = *(*int64)(unsafe.Add(a, _consts[112]))
	if q == 0 {
		goto c
	}
	if p < q-o {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return 7
i:
	*(*int32)(unsafe.Add(a, _consts[110])) = h
	goto j
}
func Fn21211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, b, l, n, f, o, g, p, h, q, r, s, t, u, c int32
	var v, w, i, x, j, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, e int32
	_, _ = E, G
	d = 0
	k = m.G0
	b = k - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	l = Fn19861(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w != 0 {
		e = d
		goto b
	}
	i = l0 + 40
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = 7
	e = d
b:
	m.G0 = b + 112
	return e
d:
	A = *(*int32)(unsafe.Add(a, _consts[98]))
	if A != 0 {
		goto g
	}
h:
	I = *(*int32)(unsafe.Add(a, _consts[99]))
	m.T0[I].(func(*base.Module, int32))(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	e = K
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 0
	y = Fn19904(m, x, c, -1, 128, j, b, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = y
	goto d
j:
	if c != 0 {
		goto d
	}
	e = d
	goto b
a:
	return 0
e:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19866(m, b+8, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(g+p))) = uint8(h)
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q == h {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if r&4 != 0 {
		goto c
	}
	s = Fn19879(m, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
k:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if v != 0 {
		goto j
	}
	if c != 0 {
		goto i
	}
	i = l0 + 40
	goto f
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
	goto k
g:
	B = *(*int32)(unsafe.Add(a, _consts[100]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25702016
	F = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, _consts[101])) = F - C
	G = 25702052
	H = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = H - 1
	goto h
}
func Fn21602(m *base.Module, l0 int32) int64 {
	a := m.M
	var h, Y, Z, aa, A, B, i, ab, C, D, ac, ad, ae, E, j, F int32
	var af, ag, G, H, I, c, k, d, l, J, n, o, p, q, K, ah int32
	var ai, aj, L, r, s, e, N, t, u, v, ak, al, am, f, O, an int32
	var ao, w, P, ap int32
	var Q, aq, R, x, S, y, T, U, g, V, ar, b, W, X, z int64
	h = 0
	Q = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < h {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aa != 4 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if A == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if B == 0 {
		goto j
	}
	i = B
	R = 52
k:
	x = Fn21602(m, i)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	S = 0
	if x < S {
		goto l
	}
	y = R
m:
	if 0 <= y {
		goto n
	}
	T = S
o:
	U = T + y
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if C != 0 {
		i = C
		R = U
		goto k
	}
	g = U
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = g
	V = g
p:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if D != 0 {
		goto q
	}
	b = V
r:
	if b < 0 {
		z = b
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ae&2 != 0 {
		z = b
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if E != 0 {
		goto s
	}
	W = Q
t:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if I != 0 {
		goto u
	}
	X = 0
v:
	z = X + (b + W) + 2
d:
	ap = m.G0
	m.G0 = ap + 32
	return z
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aq = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	V = aq
	goto p
i:
	g = Q
	goto c
j:
	g = 52
	goto c
b:
	return 0
l:
	y = x
	goto m
n:
	T = x + 52
	goto o
q:
	ac = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ar = m.T0[ac].(func(*base.Module, int32) int64)(m, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	b = ar
	goto r
s:
	j = E
	F = h
w:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = Fn27955(m, af)
	a = m.M
	G = ag + F + 2
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if H != 0 {
		j = H
		F = G
		goto w
	}
	W = base.I64_extend_i32_u(G)
	goto t
u:
	c = I
	k = h
x:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 8815322
	J = 12
	if d == 0 {
		goto y
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 0 {
		goto z
	}
	o = d + 1
	p = l
	q = J
	K = n
A:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[113]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[113]))))
	if ah != aj {
		goto B
	}
	L = 1
	r = p + L
	s = q - L
	e = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if e == 0 {
		t = r
		u = e
		v = s
		goto e
	}
	N = 1
	if q != N {
		o = o + N
		p = r
		q = s
		K = e
		goto A
	}
	t = r
	u = e
	v = s
e:
	if v == 0 {
		goto C
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[113]))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[113]))))
	f = base.B2i32(ak == am)
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if f != 0 {
		goto D
	}
f:
	ao = Fn27955(m, O)
	a = m.M
	w = ao + k + 2
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 0 {
		c = P
		k = w
		goto x
	}
	X = base.I64_extend_i32_u(w)
	goto v
y:
	f = base.B2i32(d|l == 0) & 1
	goto a
z:
	t = l
	u = n
	v = J
	goto e
B:
	f = 0
	goto a
C:
	f = 1
	goto a
D:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O)+12)))
	if an == 58 {
		w = k
		goto E
	}
	goto f
	goto f
}
func Fn21982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, n, o, g, c, p, b, q, h, r, s, i, t, u, j, v int32
	var w, x, y, k, z, A, B, C, e, D, E, l, F, G, H, I int32
	var f int32
	d = l3
	n = l4
	o = m.G0
	g = 32
	c = o - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	p = *(*int32)(unsafe.Add(a, _consts[114]))
	b = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 1, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	h = b + 4
	Fn21688(m, h, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 25
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+30)))
	if l5 != 0 {
		goto e
	}
	i = 0
f:
	t = s&251 | i
	*(*uint8)(unsafe.Add(a, uint32(b)+30)) = uint8(t)
	if l1 == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if u&8 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	if x <= 0 {
		goto b
	}
h:
	if uint32(d) <= 7 {
		goto i
	}
	k = 9137611
j:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn21458(m, l1, 8422119, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	e = Fn21302(m, c+28, 25519080, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e != 0 {
		goto k
	}
	l = E
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if e == 0 {
		f = 0
		goto c
	}
	Fn21687(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn21991(m, l1, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[116]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = e
c:
	m.G0 = c + 32
	return f
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = 27
	goto c
e:
	i = 4
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v <= 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[115]))
	if 0 < w {
		goto h
	}
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[117])))
	k = y
	goto j
k:
	l = 0
	goto l
}
func Fn22219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, z, h, i, c, A, d, b, B, j, k, C, l, D, E, e int32
	var n, o, p, q, F, G, r, H, I, J, s, t, K, L, N, O int32
	var u, f, g, v, P, Q, w, R, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if y != z {
		*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8922260
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = l3
	if l5 != 0 {
		goto e
	}
	h = 2
f:
	i = l0 + 232
	c = 1024
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if A != 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(c) < uint32(d) {
		goto h
	}
	b = d
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d - b
	if b != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = l1
	e = b
	n = base.B2i32(b == 0)
l:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if o == 0 {
		goto m
	}
	q = o
n:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+448)))
	r = 0
	if base.B2i32(G == r)|n == r {
		goto o
	}
p:
	if F != 0 {
		goto q
	}
	s = h
r:
	t = Fn13291(m, i, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if t != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4)))
	if N != 0 {
		c = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if O != 0 {
		c = e
		goto a
	}
	u = 0
	f = u
	g = u
c:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = v
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = P + g
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if Q == v {
		goto t
	}
u:
	return
e:
	h = 4
	goto f
g:
	e = c
	n = 0
	goto l
h:
	b = c
	goto i
j:
	Fn22187(m, l0, l1, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if b == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	k = 768
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if C&32 != 0 {
		goto v
	}
	l = base.B2i32(j&2048 == 0)
w:
	if l == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	E = Fn13275(m, D, l1, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = E
d:
	goto k
b:
	return
v:
	l = base.B2i32(j&k != k)
	goto w
m:
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = p
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	q = p
	goto n
o:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if !(I < 0) {
		J = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+448)) = uint8(J)
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 9236320
	f = -3
	g = q
	goto c
q:
	s = 0
	goto r
s:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	f = t
	g = L
	goto c
t:
	w = f + 7
	if uint32(w) <= 9 {
		goto x
	}
	x = 8865744
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = x
	goto u
x:
	R = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[118])))
	x = R
	goto y
}
func Fn22307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, h, z, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				h = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(w+h)))
				A = *(*int32)(unsafe.Add(a, uint32(h+x)))
				B = *(*int32)(unsafe.Add(a, uint32(h+y)))
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				i = A
				j = z
				c = C
				k = B
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 6
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, h, z, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				h = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(w+h)))
				A = *(*int32)(unsafe.Add(a, uint32(h+x)))
				B = *(*int32)(unsafe.Add(a, uint32(h+y)))
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				i = A
				j = z
				c = C
				k = B
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, h, z, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				h = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(w+h)))
				A = *(*int32)(unsafe.Add(a, uint32(h+x)))
				B = *(*int32)(unsafe.Add(a, uint32(h+y)))
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				i = A
				j = z
				c = C
				k = B
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 6
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, h, z, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				h = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(w+h)))
				A = *(*int32)(unsafe.Add(a, uint32(h+x)))
				B = *(*int32)(unsafe.Add(a, uint32(h+y)))
				C = *(*int32)(unsafe.Add(a, uint32(e)))
				i = A
				j = z
				c = C
				k = B
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c+b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, z, h, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				z = *(*int32)(unsafe.Add(a, uint32(e)))
				h = f << 2
				A = *(*int32)(unsafe.Add(a, uint32(w+h)))
				B = *(*int32)(unsafe.Add(a, uint32(h+x)))
				C = *(*int32)(unsafe.Add(a, uint32(h+y)))
				i = B
				j = A
				c = z + 6
				k = C
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c-4))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c-b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, v, d, w, x, y, e, f, g, z, h, A, B, C, i, j int32
	var c, k, s, D, l, b, n, E, F, o, G, H, p, I, q, J int32
	var K, L, N, O, P, Q, R, S, t, u int32
	if l4 <= 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if r == 0 {
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(v)+20))
			w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
			x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
			y = *(*int32)(unsafe.Add(a, uint32(l2)))
			e = l1
			f = l3
			g = l4
			for {
				z = *(*int32)(unsafe.Add(a, uint32(e)))
				h = f << 2
				A = *(*int32)(unsafe.Add(a, uint32(w+h)))
				B = *(*int32)(unsafe.Add(a, uint32(h+x)))
				C = *(*int32)(unsafe.Add(a, uint32(h+y)))
				i = B
				j = A
				c = z + 6
				k = C
				s = r
				for {
					D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
					l = 4095
					b = 2
					n = d + D&l<<(uint(b)%32)
					E = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119])))
					F = int32(*(*uint16)(unsafe.Add(a, uint32(c-b))))
					o = d + F&l<<(uint(b)%32)
					G = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(c-4))))
					p = d + H&l<<(uint(b)%32)
					I = *(*int32)(unsafe.Add(a, uint32(p)))
					q = 16
					J = int32(uint32(E+(G+I)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
					K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
					L = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
					N = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
					O = int32(uint32(K+(L+N)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[124])))
					Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
					R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
					S = int32(uint32(P+(Q+R)) >> (uint(q) % 32))
					*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(S)
					t = s - 1
					if t != 0 {
						i = i + b
						j = j + b
						c = c + 8
						k = k + b
						s = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= g {
					e = e + 4
					f = f + u
					g = g - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22349(m *base.Module, l0 int32) {
	a := m.M
	var H, I, p, q, r, s, f, g, b, t, u, J, v, w, x, h int32
	var K, L, N, O, P, c, i, y, Q, z, A, B, j, R, S, T int32
	var U, V, d, e, C, D, E, F, W, X, k, l, G, Y int32
	var n, o int64
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	n = *(*int64)(unsafe.Add(a, uint32(s)+20))
	f = base.I32_wrap_i64(int64(uint64(n) >> 32))
	if f <= 0 {
		goto f
	}
	g = r
	b = int32(int64(base.I32_wrap_i64(n)) | int64(int32(127)<<(uint(17-f)%32)))
	t = q
	u = f + 15
g:
	J = int32(uint32(b) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(J)
	v = 1
	w = g + v
	x = t - v
	if x == 0 {
		goto h
	}
	c = w
	i = x
i:
	y = 16711680
	if b&y != y {
		d = i
		e = c
		goto b
	}
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(Q)
	z = 1
	A = c + z
	B = i - z
	if B != 0 {
		d = B
		e = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	S = m.T0[R].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		E = A
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	d = U
	e = V
b:
	C = 8
	D = u - C
	if 15 < D {
		g = e
		b = b << (uint(C) % 32)
		t = d
		u = D
		goto g
	}
	k = e
	l = d
	o = 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(G))) = k
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = o
	Y = m.G0
	m.G0 = Y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = r
	l = q
	o = 0
	goto d
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 24
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = E
	l = 0
	o = n
	goto d
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = m.T0[K].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		E = w
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	c = P
	i = O
	goto i
a:
	return
}
func Fn22422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, w, f, g, x, y, h, z, i, b, A, B, C, j, k int32
	var D, E, F, G, c, l, H, I, n, o, p, J, K, L, q, r int32
	var N, O, d, P, Q, e, s, t, R int32
	var S int64
	Fn22424(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto c
	}
	Fn22423(m, l0, 127, 7)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f + g
	x = 255
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = y - g
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = *(*int32)(unsafe.Add(a, uint32(i)+24))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto e
	}
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	c = G
g:
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c + l
	H = l1 - 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(H)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	n = I - l
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto h
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	P = *(*int32)(unsafe.Add(a, uint32(d)+316))
	if P == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 0
b:
	return
a:
	return
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = z
	goto g
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 24
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[D].(func(*base.Module, int32))(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 24
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[N].(func(*base.Module, int32))(m, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if Q <= 0 {
		goto b
	}
	e = l0 + 52
	s = 0
k:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	t = s + 1
	R = *(*int32)(unsafe.Add(a, uint32(d)+244))
	if t < R {
		e = e + 4
		s = t
		goto k
	}
	goto b
	goto b
}
func Fn22450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, d, r, s, e, t, u, v, f, g, w, x, y, h, i int32
	var j, z, A, c, B, C, D, k, l, E, F, G, H, I, J, n int32
	var K, o, L, p int32
	q = m.G0
	b = q - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if s != 0 {
		goto c
	}
	if d == 8 {
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 15
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f != 205 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(i) <= uint32(h) {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	k = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if k != 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 15
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = J
k:
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, b+12, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = o + L
	p = o
l:
	m.G0 = b + 16
	return p
c:
	if uint32(d-9) < 4294967289 {
		goto d
	}
	goto b
a:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 20
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 123
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, -1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
j:
	n = k
	goto k
}
func Fn22489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, H, o, r, I, J, c, K int32
	var s, L, N, O, P, Q, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					o = 2
					r = H << (uint(o) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
					c = 1
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(o) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+O)))))
					Q = 255
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(Q)
					*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, o, H, r, I, J, c, K int32
	var s, L, N, O, P, Q, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					n = 2
					o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					r = H << (uint(n) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b+n))) = uint8(J)
					c = 1
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(n) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(o+(e+O)))))
					Q = 255
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(Q)
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, H, o, r, I, J, K, s int32
	var L, N, O, P, Q, c, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					o = 2
					r = H << (uint(o) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(o) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+O)))))
					Q = 255
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
					c = 1
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, c, n, H, o, r, I, J, K int32
	var s, L, N, O, P, Q, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			d = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(d)+32))
			w = *(*int32)(unsafe.Add(a, uint32(d)+28))
			x = *(*int32)(unsafe.Add(a, uint32(d)+24))
			y = *(*int32)(unsafe.Add(a, uint32(d)+20))
			f = l2
			g = l3
			h = l4
			for {
				i = f << 2
				z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
				A = *(*int32)(unsafe.Add(a, uint32(i+z)))
				B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B+i)))
				D = *(*int32)(unsafe.Add(a, uint32(l1)))
				E = *(*int32)(unsafe.Add(a, uint32(D+i)))
				F = *(*int32)(unsafe.Add(a, uint32(g)))
				j = A
				b = F
				k = C
				l = E
				q = p
				for {
					G = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
					c = 1
					n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
					H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
					o = 2
					r = H << (uint(o) % 32)
					I = *(*int32)(unsafe.Add(a, uint32(y+r)))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+I)))))
					*(*uint8)(unsafe.Add(a, uint32(b+c))) = uint8(J)
					K = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(o) % 32)
					L = *(*int32)(unsafe.Add(a, uint32(v+s)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+(K+L)>>16)))))
					*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(N)
					O = *(*int32)(unsafe.Add(a, uint32(s+x)))
					P = int32(*(*uint8)(unsafe.Add(a, uint32(n+(e+O)))))
					Q = 255
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Q)
					*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= h {
					f = f + u
					g = g + 4
					h = h - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, c, p, j, d, q, r, G, e, k, s, t, u, v int32
	var w, H, f, l, x, y, z, n, A, B, C, I, g, o, D, E int32
	var F int32
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if b <= h {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	p = 1
	j = c << (uint(p) % 32)
	if b != p {
		goto c
	}
	A = h
d:
	if c == 0 {
		goto a
	}
	B = A << 2
	C = *(*int32)(unsafe.Add(a, uint32(i+B)))
	I = *(*int32)(unsafe.Add(a, uint32(B+l2)))
	g = C
	o = I
e:
	D = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	*(*uint16)(unsafe.Add(a, uint32(g+D))) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(E)
	F = g + 4
	if uint32(F) < uint32(C+j) {
		g = F
		o = o + D
		goto e
	}
a:
	return
c:
	d = h
f:
	if c == 0 {
		goto b
	}
	q = d << 2
	r = *(*int32)(unsafe.Add(a, uint32(i+q)))
	G = *(*int32)(unsafe.Add(a, uint32(q+l2)))
	e = r
	k = G
g:
	s = 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	*(*uint16)(unsafe.Add(a, uint32(e+s))) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(t)
	u = e + 4
	if uint32(u) < uint32(r+j) {
		e = u
		k = k + s
		goto g
	}
	if c == 0 {
		goto b
	}
	v = (d | 1) << 2
	w = *(*int32)(unsafe.Add(a, uint32(i+v)))
	H = *(*int32)(unsafe.Add(a, uint32(v+l2)))
	f = w
	l = H
h:
	x = 2
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(f+x))) = uint16(y)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(y)
	z = f + 4
	if uint32(z) < uint32(w+j) {
		f = z
		l = l + x
		goto h
	}
b:
	n = d + 2
	if n != b&2147483646 {
		d = n
		goto f
	}
	if b&1 == 0 {
		goto a
	}
	A = n
	goto d
}
func Fn22907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var d, I, c int64
	var J, b, K, o, u, L, v, N, g, w, O, P, Q, R, S, T int32
	var U, V, W, e, X, Y, Z, x, p, q, aa, f, ab, ac, h, ad int32
	var y, ae, r, i, af, z, ag, j, k, ah, A, ai, s, l, aj, B int32
	var ak, n, C, D, E, t, al, am, an, ao, ap, aq, ar, as, at, F int32
	var G, H int32
	d = 0
	J = m.G0
	b = J - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < K {
		c = d
		goto a
	}
	if uint32(l2) < 12 {
		goto c
	}
	o = 12
	u = b + 40
	if 0 <= l2 {
		goto e
	}
	v = 1
	N = base.I32_div_s(l2+v, o)
	g = N - v
f:
	if u != 0 {
		goto g
	}
h:
	w = l1 + g
	*(*int32)(unsafe.Add(a, uint32(b+44))) = w
	if base.B2i32(g < 0)^base.B2i32(w < l1) == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
a:
	m.G0 = b + 48
	return c
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+232))
	m.T0[P].(func(*base.Module, int32, int32, int32))(m, b+28, l0, l4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < R {
		c = d
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	T = Fn22909(m, b+28, S, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = Fn22908(m, V, base.F64_convert_i32_s(T+W*29), 1, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < Y {
		c = d
		goto a
	}
	Z = m.G0
	x = 16
	p = Z - x
	m.G0 = p
	q = 0
	aa = m.G0
	f = aa - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	ab = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q < ab {
		t = q
		goto d
	}
	ac = Fn25721(m, e, 719162, f+12)
	a = m.M
	if ac != 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 <= h {
		goto j
	}
	y = -1
	ae = base.I32_div_u_s(h^y, int32(146097))
	r = ae ^ y
k:
	i = r*-146097 + h
	if 0 <= i {
		goto l
	}
	z = -1
	ag = base.I32_div_u_s(i^z, int32(36524))
	j = ag ^ z
m:
	k = j*-36524 + i
	if 0 <= k {
		goto n
	}
	A = -1
	ai = base.I32_div_u_s(k^A, int32(1461))
	s = ai ^ A
o:
	l = s*-1461 + k
	if 0 <= l {
		goto p
	}
	B = -1
	ak = base.I32_div_u_s(l^B, int32(365))
	n = ak ^ B
q:
	C = 4
	D = base.B2i32(j != C) & base.B2i32(n != C)
	if D != 0 {
		goto r
	}
	E = 366
s:
	*(*uint16)(unsafe.Add(a, uint32(p+14))) = uint16(E)
	t = j*100 + r*400 + s<<2 + n + D
d:
	m.G0 = f + 16
	m.G0 = p + 16
	Fn22910(m, b+12, b+28, t, e, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < am {
		c = d
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if an == ao-1 {
		goto t
	}
u:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ar = Fn22908(m, aq, base.F64_convert_i32_s(e+25), 1, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < at {
		c = d
		goto a
	}
	F = ar
v:
	G = F - 1
	H = G + 2440588
	*(*int32)(unsafe.Add(a, uint32(b+8))) = H
	if 0^base.B2i32(H < G) != 0 {
		goto w
	}
	I = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	c = I
	goto a
e:
	L = base.I32_div_s(l2, o)
	g = L
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = l2 - o*g
	goto h
b:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	t = q
	goto d
j:
	ad = base.I32_div_u_s(h, int32(146097))
	r = ad
	goto k
l:
	af = base.I32_div_u_s(i, int32(36524))
	j = af
	goto m
n:
	ah = base.I32_div_u_s(k, int32(1461))
	s = ah
	goto o
p:
	aj = base.I32_div_u_s(l, int32(365))
	n = aj
	goto q
r:
	E = n*65171 + l + 1
	goto s
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if ap == l3 {
		F = e
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
	goto a
}
func Fn22908(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) int32 {
	a := m.M
	var g, o, b, p, c, q, r, s, t, u, v, k, w, d, x, y int32
	var z, A, B, C, D, E, h int32
	var i, l, e, F, j, f float64
	var n int64
	g = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g < p {
		h = g
		goto c
	}
	i = base.F64_mul(l1, float64(8.64e+07))
	c = b + 8
	if l0 != 0 {
		goto d
	}
	l = base.F64_add(i, float64(-2.88e+07))
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*float64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(k)
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(b))) = float64(0)
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 23887004
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	j = Fn22890(m, c, d+12, F, float64(29.530588853), l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	m.G0 = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < y {
		f = float64(0)
		goto b
	}
	if l0 != 0 {
		goto f
	}
	f = base.F64_floor(base.F64_div(base.F64_add(j, float64(2.88e+07)), float64(8.64e+07)))
b:
	h = base.I32_trunc_sat_f64_s(f)
c:
	m.G0 = b + 80
	return h
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	m.T0[r].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, i, 0, b+8, b, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < t {
		h = g
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = base.F64_sub(i, base.F64_convert_i32_s(u+v))
	goto e
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	m.T0[A].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, j, 0, b+76, b+72, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		f = float64(0)
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = base.F64_floor(base.F64_div(base.F64_add(j, base.F64_convert_i32_s(D+E)), float64(8.64e+07)))
	goto b
}
func Fn23069(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, l, t, u, v, w, i, n, c, x, d, k, j, y, o int32
	var z, A, B, C, p, D, E, F, e, f, q, g, G, r, H, I int32
	var J, K, L int32
	var h int64
	_, _, _ = x, I, K
	s = m.G0
	b = s - 400
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if u != -1 {
		goto c
	}
	if 4294967294 < uint64(l1+2147483647) {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[126]))))
	if v&1 == 0 {
		goto c
	}
	Fn23063(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	m.G0 = b + 400
	return l2
e:
	Fn26629(m, l2)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto d
	}
a:
	return 0
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = i
	n = 8
	c = b + n
	*(*int32)(unsafe.Add(a, uint32(c))) = 23895680
	x = Fn23205(m, b+12)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b + 160
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23911364
	d = b + 296
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h
	*(*uint16)(unsafe.Add(a, uint32(d)+56)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23908372
	j = b + 360
	y = 17
	*(*uint8)(unsafe.Add(a, uint32(j)+10)) = uint8(y)
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+8)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9355702
	Fn23546(m, d, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23587(m, A+752, c, b+380)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if 0 < C {
		goto b
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	E = Fn23231(m, c, l3, b+380)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p < 0 {
		goto f
	}
	e = p >> 5
g:
	if e == 0 {
		goto b
	}
	if E == 0 {
		goto b
	}
	f = b + 384
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f))) = 23895828
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	if e == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if G == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if r == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e + r
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = H + e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = 24307336
	I = Fn23228(m, c, b+384, b+380)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn23760(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
f:
	e = D
	goto g
}
func Fn23120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, c, G, H, I, j, J, d, K, L, k, N, O int32
	var P, Q, R, l, n, o, p, q, r, S, f, T, s, t, u, v int32
	var w, x, y, U, g, V, z, W, h, X, Y, Z, A, aa, ab, B int32
	var ac, ad, e, ae, af, ag, ah, ai, aj, ak, al, am, an, C, i, ao int32
	var ap, aq, ar, as, at, au, av, aw int32
	_, _, _ = X, aj, av
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < E {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if F == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	c = Fn22965(m, b+28, b+24, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < I {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if J == 0 {
		goto k
	}
l:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if Z <= 0 {
		goto m
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn22969(m, B+20, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(ad)
	e = Fn25405(m, 2436)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if e != 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < al {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
e:
	Fn23026(m, e, c+12, l2)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an <= 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	m.T0[as].(func(*base.Module, int32))(m, e)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
p:
	Fn23046(m, l0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	av = Fn23435(m, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
a:
	return
k:
	d = Fn22966(m, b+4, j+20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == c {
		goto q
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	k = 4
	N = *(*int32)(unsafe.Add(a, uint32(L-k)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P-k)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if O != R {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != 0 {
		goto s
	}
	p = -1
	q = int32(*(*int8)(unsafe.Add(a, uint32(d)+10)))
	if q < 0 {
		f = p
		goto f
	}
	r = int32(*(*int16)(unsafe.Add(a, uint32(d)+8)))
	if r < 0 {
		f = p
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[127])))
	f = S + r
f:
	T = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[128])))
	s = T
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 0 {
		goto u
	}
	w = -1
	x = int32(*(*int8)(unsafe.Add(a, uint32(c)+10)))
	if x < 0 {
		g = w
		goto g
	}
	y = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if y < 0 {
		g = w
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[127])))
	g = U + y
g:
	V = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[128])))
	z = V
v:
	W = Fn27948(m, s, z)
	a = m.M
	h = base.B2i32(W == 0)
h:
	X = Fn23435(m, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if h != 0 {
		goto c
	}
	goto l
q:
	h = 1
	goto h
r:
	h = 0
	goto h
s:
	n = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if n != 0 {
		goto w
	}
	o = 9355702
x:
	s = o
	goto t
w:
	o = n
	goto x
u:
	u = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if u != 0 {
		goto y
	}
	v = 9355702
z:
	z = v
	goto v
y:
	v = u
	goto z
m:
	A = l0 + 98
	if l1 == 0 {
		ab = 0
		*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(ab)
		goto d
	}
	Fn26900(m, A, l1, 3)
	a = m.M
	aa = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+104)) = uint16(aa)
	goto d
n:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+156))
	ah = m.T0[ag].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = Fn23030(m, e, ah)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto e
o:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i = *(*int32)(unsafe.Add(a, uint32(C)+744))
	if i != 0 {
		goto A
	}
i:
	*(*int32)(unsafe.Add(a, uint32(C)+744)) = e
	goto p
A:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	m.T0[ap].(func(*base.Module, int32))(m, i)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn23208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, r, s, t, u, v, w, x, y, b, d, e, z, f, A int32
	var g, B, C, h, D, E, F, i, G, H, j, I, J, K, k, l int32
	var n, L, N, o, O, P, p int32
	var Q int64
	q = m.G0
	c = q - 144
	m.G0 = c
	if l0 == l1 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 1 {
		goto e
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 0 {
		goto g
	}
	b = 40
h:
	d = b << 1
	if 41 <= b {
		goto i
	}
	if d == 0 {
		goto c
	}
	i = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if H != 0 {
		goto j
	}
	j = l1 + i
k:
	l = l0 + i
	n = j
l:
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, l, n, d)
c:
	if b == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if N != 0 {
		goto m
	}
	o = l0 + 84
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if P != 0 {
		goto o
	}
	p = l1 + 84
p:
	base.MemoryCopy(m, o, p, b)
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+124))
	*(*int64)(unsafe.Add(a, uint32(l0)+124)) = Q
b:
	m.G0 = c + 144
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25407(m, u)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		w = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
		goto f
	}
a:
	return
g:
	b = x
	goto h
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = f
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 0 {
		goto r
	}
	k = l1 + 4
s:
	l = e
	n = k
	goto l
i:
	e = Fn25405(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = Fn25405(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f != 0 {
		goto t
	}
	g = 0
u:
	if g != 0 {
		goto q
	}
	Fn25407(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn25407(m, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = c + 12
	*(*int64)(unsafe.Add(a, uint32(h)+124)) = 20
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	Fn23208(m, l0, c+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn23206(m, c+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
t:
	g = e
	goto u
j:
	j = G
	goto k
r:
	k = J
	goto s
m:
	o = L
	goto n
o:
	p = O
	goto p
}
func Fn23231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, A, b, c, B, g, C, D, E, F, G, H, I, d, p, h int32
	var q, r, J, K, s, t, f, i, u, v, j, w, k, x, y, z int32
	var l, n int32
	var o int64
	e = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == -1 {
		n = e
		goto a
	}
	if 14 <= uint32(c) {
		goto e
	}
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(B)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	g = 2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	E = Fn23230(m, l0, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto f
	}
	if E != 0 {
		goto g
	}
	if c != 1 {
		l = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if I != 0 {
		l = e
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if p <= 0 {
		k = d
		goto c
	}
	h = p + d
	q = d + 1
	if q < h {
		goto h
	}
	r = q
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if K != 0 {
		goto j
	}
	s = l0 + 88
k:
	t = 0
	f = d
l:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f+s))))
	switch i - 32 {
	case 0, 6:
		j = 1
		goto d
	default:
	}
	u = base.B2i32(i == 34)
	if i == 34 {
		j = u
		goto d
	}
	v = 1
	if (t^v)&v == 0 {
		k = f
		goto c
	}
	j = u
d:
	w = f + 1
	if w < h {
		t = j
		f = w
		goto l
	}
	k = r
c:
	x = k - d
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	y = x
	z = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y
	l = z
b:
	n = l
a:
	m.G0 = b + 32
	return n
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	n = e
	goto a
f:
	return 0
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y = H
	z = 1
	goto m
h:
	r = h
	goto i
j:
	s = J
	goto k
}
func Fn23492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, y, b, z, A, n, o, f, g, B, j, k, C, l, p, c int32
	var q, r, s, e, d, D, E, F, G, H, I, J, K, t, L, N int32
	var O, P, Q, R, S, T, h, u, v, U, w, x, V, W, X int32
	_, _, _, _, _, _, _, _ = E, G, I, L, O, Q, S, W
	i = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < i {
		goto g
	}
	o = n >> 5
h:
	if o <= 0 {
		goto d
	}
	f = i
	g = i
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if j < 0 {
		goto j
	}
	k = j >> 5
k:
	if uint32(k) <= uint32(g) {
		e = 65535
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j&2 != 0 {
		goto l
	}
	l = C
m:
	p = l + g<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if c&63488 != 55296 {
		e = c
		goto b
	}
	if c&1024 == 0 {
		goto n
	}
	if g <= 0 {
		e = c
		goto b
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(p-2))))
	if s&64512 != 55296 {
		e = c
		goto b
	}
	e = c + s<<10 - 56613888
b:
	d = e
o:
	switch d - 37 {
	case 0, 6, 8:
		goto e
	case 1, 3, 4, 5, 7:
		goto f
	case 2:
		goto p
	default:
	}
	if d == 164 {
		goto e
	}
	if d != 8240 {
		goto f
	}
e:
	if f == 0 {
		goto q
	}
	I = Fn26658(m, l0, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = f
c:
	if uint32(d) < 65536 {
		goto r
	}
	u = 2
s:
	v = u + g
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if w < 0 {
		goto t
	}
	x = w >> 5
u:
	if v < x {
		f = h
		g = v
		goto i
	}
	if h == 0 {
		goto d
	}
	V = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(V)
	W = Fn26628(m, l0, b+14, 0, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
g:
	o = A
	goto h
p:
	S = Fn26628(m, l0, 23906430, 0, -1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23906430
	h = f
	goto c
f:
	if f == 2 {
		goto v
	}
	Q = Fn26658(m, l0, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = f
	goto c
j:
	k = B
	goto k
l:
	l = l1 + 6
	goto m
n:
	q = g + 1
	if q == k {
		e = c
		goto b
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l+q<<1))))
	if r&64512 != 56320 {
		e = c
		goto b
	}
	d = c<<10 + r - 56613888
	goto o
q:
	D = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(D)
	E = Fn26628(m, l0, b+10, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26658(m, l0, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		h = 2
		goto c
	}
a:
	return
v:
	K = 39
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(K)
	t = 0
	L = Fn26628(m, l0, b+12, t, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn26658(m, l0, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	h = t
	goto c
r:
	u = 1
	goto s
t:
	x = U
	goto u
}
func Fn23599(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var b, A, h, B, C, c, n, o, p, i, d, D, e, E, F, G int32
	var j, k, q, r, l, s, t, H, u, v, w, f, x, I, y, g int32
	var z, J, K, L, N, O, P int32
	_ = N
	b = 0
	A = m.G0
	h = A - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	Fn25401(m, l0, l1, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if uint64(l1) < 1001 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < C {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c <= 0 {
		goto d
	}
	n = c & 3
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4 <= uint32(c) {
		goto e
	}
	q = b
	r = b
f:
	l = r + o
	s = q
	t = n
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = s + base.B2i32(H == 48)
	v = 1
	w = t - v
	if w != 0 {
		l = l + v
		s = u
		t = w
		goto g
	}
	f = u
c:
	if f != c-1 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if I != 49 {
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = y
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	g = h + 8
	z = 8875533
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	J = Fn27955(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = Fn25397(m, l0, K, L, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	Fn25401(m, l0, base.I64_extend_i32_s(f), l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
a:
	m.G0 = h + 16
	return
b:
	return
d:
	f = b
	goto c
e:
	p = b
	i = b
h:
	d = i + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	j = p + base.B2i32(D == e) + base.B2i32(E == e) + base.B2i32(F == e) + base.B2i32(G == e)
	k = i + 4
	if c&2147483644 != k {
		p = j
		i = k
		goto h
	}
	if n == 0 {
		f = j
		goto c
	}
	q = j
	r = k
	goto f
}
func Fn24090(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, g, k, A, l, B, b, n, o, p, q, r int64
	var e, s, t, u, C, D, v, E, F, G, H, I, c, J, K, L int32
	var N, O, h, w, P, Q, x, i, f, d, y, z, R int32
	j = base.I64_extend_i32_s(l1)
	g = j*33 - 64294557
	k = 12053
	if 0 <= g {
		goto c
	}
	l = 1
	B = base.I64_div_s(g+l, k)
	b = B - l
d:
	if uint64(b-2147483647) <= 18446744069414584319 {
		goto e
	}
	n = b + 1
	e = base.I32_wrap_i64(n)
	s = e << 3
	t = s + 21
	u = 33
	if 0 <= t {
		goto f
	}
	D = base.I32_div_s(s+22, u)
	v = D - 1
g:
	o = base.I64_extend_i32_u(v) + b*365
	E = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if E != 0 {
		goto h
	}
	p = 0
i:
	if p <= b {
		goto j
	}
	q = o
k:
	c = base.I32_wrap_i64(j - 1948320 - q)
	if c == 365 {
		goto l
	}
	if 215 < c {
		goto a
	}
	h = c
	w = e
m:
	P = base.I32_div_s(h, int32(31))
	x = h
	i = w
	f = P
n:
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = i
	y = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(y)
	z = x + d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = z
	R = int32(*(*int16)(unsafe.Add(a, uint32(f<<(uint(d)%32))+uint32(_consts[130]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z - R
	return
c:
	A = base.I64_div_s(g, k)
	b = A
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
f:
	C = base.I32_div_s(t, u)
	v = C
	goto g
a:
	Q = base.I32_div_u_s(c-6, int32(30))
	x = c
	i = e
	f = Q
	goto n
h:
	p = 1502
	goto i
j:
	F = Fn24085(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = Fn26551(m, F, base.I32_wrap_i64(b))
	a = m.M
	I = m.ExcPending
	if I == 0 {
		q = o - base.I64_extend_i32_u(base.B2i32(H != 0))
		goto k
	}
b:
	return
l:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	if J != 0 {
		goto o
	}
	r = 0
p:
	if n < r {
		goto a
	}
	K = Fn24085(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn26551(m, K, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		goto a
	}
	h = 0
	w = base.I32_wrap_i64(b) + 2
	goto m
o:
	r = 1502
	goto p
}
func Fn24388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.M
	var D, g, b, c, h, a, i, j, k, l, n, o, p, q, r, s int32
	var t, u, d, v, w, x, y, z, A, B, C, e int32
	D = *(*int32)(unsafe.Add(f, uint32(l0)))
	g = D + l2<<2
	b = *(*int32)(unsafe.Add(f, uint32(g+4)))
	if b&128 != 0 {
		goto b
	}
	a = b & 127
	if a == 0 {
		e = b
		goto a
	}
	if l1&65535 == 0 {
		goto c
	}
	s = 255
	t = int32(uint32(l1)>>16) & s
	u = int32(uint32(l1)>>8)&s + a - 2
	d = base.I32_div_s(u, int32(254))
	if l3 != 0 {
		goto d
	}
	y = t + d - 2
	z = 254
	A = base.I32_div_s(y, z)
	B = A
	C = (y-A*z)<<16 + 131072
e:
	e = l1&-16777216 + B<<24 | (C | ((u-d*254)<<8 + 512))
a:
	return e
b:
	c = g + 8
f:
	h = *(*int32)(unsafe.Add(f, uint32(c)))
	if h&128 != 0 {
		c = c + 4
		goto f
	}
	e = h
	goto a
c:
	i = int32(uint32(l1)>>16) & 255
	if l3 != 0 {
		goto g
	}
	n = i + a - 2
	o = 254
	p = base.I32_div_s(n, o)
	q = p
	r = (n-p*o)<<16 + 131072
h:
	return r | (l1&-16777216 + q<<24)
g:
	j = i + a - 4
	k = 251
	l = base.I32_div_s(j, k)
	q = l
	r = (j-l*k)<<16 + 262144
	goto h
d:
	v = t + d - 4
	w = 251
	x = base.I32_div_s(v, w)
	B = x
	C = (v-x*w)<<16 + 262144
	goto e
}
func Fn24538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, o, p, c, q, r, h, d, s, t, u, v, w, x, i int32
	var y, z, A, B, C, j, D, k, E, F, G, H, l, e, I, f int32
	var J, n, K, L, N, O int32
	_, _ = K, N
	g = m.G0
	b = g + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+24))
	c = Fn25686(m, p, l1, l2, 0, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < r {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if 0 < h {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s <= d {
		goto e
	}
	i = d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(z)
g:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = A + 1
h:
	if l1 == c {
		goto i
	}
	B = Fn24498(m, 0, l1, (c-l1)>>1, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = B
j:
	if l2 != 0 {
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if D == 0 {
		goto b
	}
	k = -1
l:
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	Fn25687(m, G, c, l2, b, k, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = base.I32_extend16_s(l)
	if l&17 != 0 {
		f = 0
		goto c
	}
	if e&2 != 0 {
		f = g + -58
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = I
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e < 0 {
		goto m
	}
	n = e >> 5
n:
	K = Fn24498(m, j, f, n, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = Fn26647(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = h - 1
	goto h
e:
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+24))
	v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l3, 1, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	i = x
	goto f
i:
	j = 0
	goto j
k:
	if l2 == c {
		goto b
	}
	k = (l2 - c) >> 1
	goto l
m:
	n = J
	goto n
}
func Fn24713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, X, b, Y, Z, l, C, aa, D, n, o, c, ab, ac, ad, ae int32
	var af, ag, p, E, q, ah, j, ai, r, s, aj, e, F, t, G, ak int32
	var u, k, v, H, I, J, d, al, K, w, am, f, an, x, y, L int32
	var N, z, O, A, P, Q, R, S, T, g, U, h, ao, V, W, i int32
	var ap, aq int32
	_, _ = ao, ap
	B = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	if l0 == B {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	l = Z
e:
	C = -1
	aa = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < aa {
		i = C
		goto a
	}
	if l <= 0 {
		i = C
		goto a
	}
	D = 2147483647
	n = l
	o = B
f:
	c = int32(uint32(n+o) >> 1)
	if c == D {
		goto g
	}
	ab = Fn26782(m, l0, c, b+12, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26639(m, b+16, 1, b+8, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	if E&1 != 0 {
		goto i
	}
	q = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p < q {
		goto j
	}
	j = p >> 5
k:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = base.I32_extend16_s(E)
	if r&2 != 0 {
		goto l
	}
	s = ai
m:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r < 0 {
		goto n
	}
	e = r >> 5
o:
	F = 0
	if F < e {
		goto p
	}
	t = F
q:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		g = 255
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_extend16_s(G)
	if u < 0 {
		goto r
	}
	k = u >> 5
s:
	if q < k {
		goto t
	}
	v = k
u:
	H = k - v
	if j < H {
		goto v
	}
	I = H
w:
	J = 0
	if J <= j {
		goto x
	}
	d = J
y:
	if s == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = e & (e >> 31) << 1
	w = s + K
	if t < 0 {
		goto A
	}
	f = t
B:
	an = base.B2i32(d < f)
	x = base.B2i32(f < d) - an
	if d < f {
		goto C
	}
	y = f
D:
	if y <= 0 {
		g = x
		goto b
	}
	if u&2 != 0 {
		goto E
	}
	L = al
F:
	N = v<<1 + L
	if N == w {
		g = x
		goto b
	}
	z = N
	O = y + 1
	A = w
G:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if P == Q {
		goto H
	}
	g = int32(uint32(P-Q)>>15) | 1
b:
	U = base.I32_extend8_s(g)
I:
	h = U
J:
	ao = base.B2i32(h < 0)
	if h < 0 {
		goto K
	}
	V = c
L:
	if h < 0 {
		goto M
	}
	W = n
N:
	if h != 0 {
		D = c
		n = W
		o = V
		goto f
	}
	i = c
a:
	ap = Fn26647(m, b+16)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	m.G0 = b + 80
	return i
d:
	l = 0
	goto e
g:
	i = -1
	goto a
c:
	return 0
h:
	i = -1
	goto a
i:
	h = (p ^ -1) & 1
	goto J
j:
	j = ah
	goto k
l:
	s = b + 22
	goto m
n:
	e = aj
	goto o
p:
	t = e
	goto q
r:
	k = ak
	goto s
t:
	v = q
	goto u
v:
	I = j
	goto w
x:
	d = I
	goto y
z:
	U = base.I32_extend8_s(base.B2i32(d != 0))
	goto I
A:
	am = Fn26892(m, w+K)
	a = m.M
	f = am
	goto B
C:
	y = d
	goto D
E:
	L = l1 + 6
	goto F
H:
	R = 2
	S = 1
	T = O - S
	if S < T {
		z = z + R
		O = T
		A = A + R
		goto G
	}
	g = x
	goto b
K:
	V = o
	goto L
M:
	W = c
	goto N
}
func Fn25364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, t, b, u, v, c, j, d, w, k, l, x, n, y, z, A int32
	var g, o, p, e, q, f, r, B, C, s, D, E, F, G int32
	var h int64
	_, _, _ = B, D, F
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if 0 < t {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != u {
		goto e
	}
	if b != 0 {
		goto f
	}
	c = 1024
g:
	if 536870911 < uint32(c) {
		goto h
	}
	j = c << 3
i:
	d = Fn25405(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		goto c
	}
	l = k << 3
	if l == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, d, x, l)
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = A
	o = z
	p = d
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	if 0 < o {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_wrap_i64(int64(uint64(h) >> 32))
	if 65536 <= e {
		goto n
	}
	q = p + g<<3
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if 256 <= e {
		goto o
	}
	s = r
p:
	D = Fn25400(m, f, base.I32_extend8_s(e), l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	F = Fn25397(m, f, base.I32_wrap_i64(h), e, l3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 30
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = b
	o = i
	p = v
	goto m
f:
	c = b << 2
	goto g
h:
	j = -1
	goto i
a:
	return
k:
	Fn24872(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 8
	return
o:
	B = Fn25400(m, f, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(h)>>40))), l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = r ^ -1
	goto p
}
func Fn25502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, s, c, t, u, v, f, w, g, h, i, j, d, x, k int32
	var e, l, y, z, A, B, C, D, E, F, G, H, n, I, o, p int32
	var J, K, L, N, O, P, Q, R, S, T, U, q, V, W, X, Y int32
	var Z int32
	_, _, _, _, _, _, _ = B, D, J, L, O, T, Y
	r = m.G0
	b = r - 80
	m.G0 = b
	s = Fn27948(m, l1, 8412147)
	a = m.M
	if s == 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if Q != 513 {
		goto d
	}
	Fn25495(m, l0+44, 8448302, l1, l2, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if S&1 != 0 {
		goto d
	}
	if l4 != 0 {
		goto b
	}
	T = Fn25499(m, l0, 5, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return l3
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c = Fn26638(m, b+12, l2, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn26680(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = l0 + 4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	switch w {
	case 0:
		e = 9355702
		goto c
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	y = Fn26325(m, u, l, 1, b+8, b+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < A {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if G&1 != 0 {
		goto k
	}
l:
	n = 0
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if o < n {
		goto m
	}
	p = o >> 5
n:
	J = Fn26644(m, l3, n, p, y, 0, F)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if l4 == 0 {
		goto o
	}
p:
	O = Fn26647(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
c:
	l = e
	goto e
h:
	e = l0 + 23
	goto c
i:
	g = *(*int32)(unsafe.Add(a, uint32(f)+28))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h != 0 {
		e = h
		goto c
	}
	i = 9355702
	j = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if j != 0 {
		goto q
	}
	d = i
r:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if x == 64 {
		goto s
	}
	k = d
t:
	l = k
	goto e
q:
	d = j
	goto r
s:
	k = i
	goto t
j:
	B = Fn26653(m, l3, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn26647(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(H)
	goto l
m:
	p = I
	goto n
o:
	L = Fn25499(m, l0, 5, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto p
d:
	q = l0 + 44
	V = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if V == 768 {
		goto u
	}
	Fn25495(m, q, 8545075, l1, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
f:
	if l4 != 0 {
		goto b
	}
	Y = Fn25499(m, l0, 5, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	Fn25494(m, q, 8545075, l1, l2, l3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn25857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, q, D, E, F, r, s, t, u, G, H, I, J, K, L, g int32
	var v, w, x, h, i, j, d, b, y, k, N, O, P, l, n, z int32
	var e, Q, R, c, f, S, T, o, A, B, p int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+112))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	r = F + 3
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = r - 1
	if s < t {
		goto f
	}
g:
	return 0
f:
	u = s
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+112))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	if u < I {
		goto i
	}
	g = r
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = v
	x = v
k:
	h = x + 1
	if g <= h {
		B = h
		goto a
	}
	i = h
l:
	if q <= 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	d = 1
n:
	b = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = d - 1
	if k < b {
		l = b
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if N <= k {
		l = b
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(y)+12))
	P = *(*int32)(unsafe.Add(a, uint32(O+k<<2)))
	l = P
b:
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	z = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < 0 {
		c = b
		goto c
	}
	if z <= e {
		c = b
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q+e<<2)))
	c = R
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f < 0 {
		o = c
		goto d
	}
	if z <= f {
		o = c
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S+f<<2)))
	o = T ^ c
d:
	A = o & 65535
	if A == 0 {
		goto o
	}
e:
	if A != 0 {
		w = e
		x = f
		goto k
	}
	return 1
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+112))
	L = *(*int32)(unsafe.Add(a, uint32(K)+28))
	g = L
	goto j
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	p = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	if p < t {
		u = p
		goto h
	}
	goto g
m:
	j = i + 1
	if j < g {
		i = j
		goto l
	}
	B = j
	goto a
o:
	if d < q {
		d = d + 1
		goto n
	}
	goto e
	goto e
}
func Fn25995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a, k, e, l, n, x, f, c, E, g, F, d, y, b, o, p int32
	var z, q, r, s, A, G, t, B, h, u, i, j, v, H, w, C int32
	var D int32
	_ = F
	if 2 <= l1 {
		goto d
	}
e:
	return
d:
	a = 1
f:
	k = l0 + l2*a
	e = 0
	if 9 <= uint32(a) {
		goto g
	}
	o = e
	p = a
	z = e
h:
	q = o
	r = l0 + l2*o
	s = z
i:
	A = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l4, k, r)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if A == 0 {
		goto j
	}
	if A < 0 {
		h = q
		u = s
		goto b
	}
	t = s
k:
	B = q + 1
	if p != B {
		q = B
		r = l2 + r
		s = t
		goto i
	}
	h = p
	u = t
b:
	if u&255 != 0 {
		goto l
	}
	i = h ^ -1
m:
	if i < 0 {
		goto n
	}
	j = i + 1
o:
	if a <= j {
		goto c
	}
	v = 0
	H = base.B2i32(l2 == v)
	if H == v {
		goto p
	}
q:
	w = l0 + l2*j
	C = (a - j) * l2
	if C != 0 {
		goto r
	}
s:
	if l2 == v {
		goto c
	}
	base.MemoryCopy(m, w, l5, l2)
c:
	D = a + 1
	if D != l1 {
		a = D
		goto f
	}
	goto e
g:
	l = e
	n = a
	x = e
t:
	f = base.I32_div_s(l+n, int32(2))
	c = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l4, k, l0+f*l2)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c != 0 {
		goto u
	}
	g = 1
v:
	F = base.B2i32(0 <= c)
	if 0 <= c {
		goto w
	}
	d = f
x:
	if 0 <= c {
		goto y
	}
	y = l
z:
	if c != 0 {
		goto A
	}
	b = f + 1
B:
	if 8 < d-b {
		l = b
		n = d
		x = g
		goto t
	}
	if d <= b {
		h = b
		u = g
		goto b
	}
	o = b
	p = d
	z = g
	goto h
a:
	return
u:
	g = x
	goto v
w:
	d = n
	goto x
y:
	y = f
	goto z
A:
	b = y
	goto B
j:
	t = 1
	goto k
l:
	i = h - 1
	goto m
n:
	j = i ^ -1
	goto o
p:
	base.MemoryCopy(m, l5, k, l2)
	goto q
r:
	base.MemoryCopy(m, l2+w, w, C)
	goto s
}
func Fn26377(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, r, h, s, i, f, c, j, k, l, g, A int32
	var t, B, C, D, n, d, e, u, E, o, v, p, q, F, G int32
	w = m.G0
	b = w - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	y = m.T0[x].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = y & 2147483647
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.I32_rem_s(h^67108864, s)
	f = i
	c = -1
	j = s
	k = 0
d:
	l = r + f*12
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	if h == g {
		goto e
	}
	if 0 <= g {
		d = c
		e = j
		goto b
	}
	if c < 0 {
		goto f
	}
	n = c
g:
	if g == -2147483647 {
		p = n
		goto c
	}
	d = n
	e = j
b:
	if k == 0 {
		goto h
	}
	o = k
i:
	v = base.I32_rem_s(f+o, e)
	if v != i {
		f = v
		c = d
		j = e
		k = o
		goto d
	}
	if 0 <= d {
		p = d
		goto c
	}
	if g != -2147483647 {
		goto j
	}
	p = i
c:
	q = r + p*12
k:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(0 <= F))
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.G0 = b + 32
	return G
a:
	return 0
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b+12, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		q = l
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = c
	e = D
	goto b
f:
	n = f
	goto g
h:
	u = 1
	E = base.I32_rem_s(h, e-u)
	o = E + u
	goto i
}
func Fn26473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, f, g, h, l, e, n, q, i, j, r, s, o, t int32
	var u, v, w, d, p int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = k
	h = 0
	b = f
	g = h
e:
	if l2 != 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = Fn27948(m, c, v)
	a = m.M
	d = w
a:
	if 0 <= d {
		goto g
	}
c:
	if g == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	return 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	return 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		f = p
		h = b
		b = f
		g = h
		goto e
	}
	goto i
g:
	if d != 0 {
		goto b
	}
	return 0
f:
	l = Fn27955(m, c)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = Fn27955(m, e)
	a = m.M
	q = base.B2i32(l != 1)
	if l != 1 {
		goto d
	}
	if n != 1 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i == j {
		goto j
	}
	if i == 120 {
		goto b
	}
	if j == 120 {
		goto c
	}
	d = base.I32_extend8_s(i) - base.I32_extend8_s(j)
	goto a
d:
	if q == 0 {
		goto k
	}
	if n == 1 {
		goto l
	}
	o = Fn27948(m, c, e)
	a = m.M
	if o == 0 {
		goto m
	}
	t = Fn27948(m, e, 24306074)
	a = m.M
	if t == 0 {
		goto b
	}
	u = Fn27948(m, c, 24306074)
	a = m.M
	if u != 0 {
		d = o
		goto a
	}
	goto c
j:
	return 0
k:
	r = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	d = r - 117
	goto a
l:
	s = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	d = 117 - s
	goto a
m:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b
	return 1
}
func Fn26639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, r, f, g, h, s, t, u, v, w, i, j, k, x, y int32
	var z, A, l, n, o, B, C, e, p, D, b, q int32
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c&16 == 0 {
		goto g
	}
h:
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d == 0 {
		goto i
	}
	if l3 < -1 {
		goto c
	}
	if base.B2i32(l1 == 0)&base.B2i32(l3 == -1) != 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	if l3 == -1 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+l3<<1))))
	if v == 0 {
		goto a
	}
c:
	if c&4 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = w - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j - k
	if j != k {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, x-4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
d:
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
i:
	if c&4 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = r - 4
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g - h
	if g != h {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, s-4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
e:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	return
b:
	return
a:
	if c&4 == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = A - 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n - o
	if n != o {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn25407(m, B-4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
f:
	if l3 == -1 {
		goto j
	}
	b = l3
k:
	if b <= 1023 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	q = 65512
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + base.B2i32(l1 != 0)
	goto h
j:
	e = 0
n:
	p = e + 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+e))))
	if D != 0 {
		e = p
		goto n
	}
	b = (p - 2) >> 1
	goto k
l:
	q = b<<5 | 8
	goto m
}
func Fn26897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, g, t, u, v, w, x, y, z, h, A, B, i, C, I, c int32
	var j, D, J, d, K, k, l, n, E, o, F, G, p, H, q, r int32
	var f, s, e int32
	b = 0
	if l0 == b {
		e = b
		goto a
	}
	if l1 < -1 {
		e = b
		goto a
	}
	if l2 == 0 {
		e = b
		goto a
	}
	if l3 < -1 {
		e = b
		goto a
	}
	if l3&l1 < 0 {
		goto e
	}
	if l1 < 0 {
		goto f
	}
	c = l1
g:
	if l3 < 0 {
		goto h
	}
	d = l3
i:
	K = base.B2i32(c < d)
	k = base.B2i32(d < c) - K
	if l0 == l2 {
		f = k
		goto b
	}
	if c < d {
		goto j
	}
	l = d
k:
	if l == 0 {
		f = k
		goto b
	}
	n = l2
	E = l << 1
	o = l0
l:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if F == G {
		goto m
	}
	q = G
	r = F
c:
	f = r&65535 - q
b:
	s = f
d:
	e = s
a:
	return e
e:
	if l0 == l2 {
		s = 0
		goto d
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if g != t {
		q = t
		r = g
		goto c
	}
	u = l2
	v = l0
	w = g
n:
	x = 0
	if w&65535 == x {
		s = x
		goto d
	}
	y = 2
	z = v + y
	h = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	A = u + y
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if h == B {
		u = A
		v = z
		w = h
		goto n
	}
	q = B
	r = h
	goto c
f:
	i = b
o:
	C = i + 2
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0+i))))
	if I != 0 {
		i = C
		goto o
	}
	c = (C - 2) >> 1
	goto g
h:
	j = 0
p:
	D = j + 2
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l2+j))))
	if J != 0 {
		j = D
		goto p
	}
	d = (D - 2) >> 1
	goto i
j:
	l = c
	goto k
m:
	p = 2
	H = E - p
	if H != 0 {
		n = n + p
		E = H
		o = o + p
		goto l
	}
	f = k
	goto b
}
func Fn26958(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, e, b, i, j, p, h, d, k, l, q, n, o, r, f, a int32
	if l1 <= 0 {
		a = l1
		goto a
	}
	g = int32(*(*int8)(unsafe.Add(c, uint32(l0+l1))))
	if -65 < g {
		a = l1
		goto a
	}
	e = l1 - 1
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0+e))))
	if uint32((b+62)&255) <= 50 {
		goto d
	}
	if e <= 0 {
		a = l1
		goto a
	}
	if -65 < base.I32_extend8_s(b) {
		a = l1
		goto a
	}
	h = l1 - 2
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0+h))))
	if uint32((d+32)&255) <= 20 {
		goto e
	}
	if h <= 0 {
		a = l1
		goto a
	}
	if -65 < base.I32_extend8_s(d) {
		a = l1
		goto a
	}
	k = l1 - 3
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0+k))))
	if 4 < uint32((l+16)&255) {
		a = l1
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(d)>>4))+uint32(_consts[131]))))
	if int32(uint32(q)>>(uint(l&7)%32))&1 != 0 {
		f = k
		goto b
	}
	a = l1
a:
	return a
b:
	a = f
	goto a
d:
	if uint32(b) < 224 {
		f = e
		goto b
	}
	if uint32(b) <= 239 {
		goto f
	}
	i = int32(uint32(g&240)>>4) + 24328617
	j = b & 7
g:
	p = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if int32(uint32(p)>>(uint(j)%32))&1 != 0 {
		f = e
		goto b
	}
	a = l1
	goto a
f:
	i = b&15 + 9209741
	j = int32(uint32(g&224) >> 5)
	goto g
c:
	r = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if int32(uint32(r)>>(uint(o)%32))&1 == 0 {
		a = l1
		goto a
	}
	f = h
	goto b
h:
	n = int32(uint32(b)>>4) + 24328617
	o = d & 7
	goto c
e:
	if 239 < uint32(d) {
		goto h
	}
	n = d&15 + 9209741
	o = int32(uint32(b) >> 5)
	goto c
}
func Fn27012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, b, e, D, E, h, i, F, o, j, k, G, p, H, I int32
	var J, K, q, L, N, l, c, f, r, O, s, t, n, u, P, v int32
	var w, Q, x, y, R, z, A, B, S, d int32
	g = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if D != 0 {
		goto e
	}
	if e <= 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = E
	i = g
f:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if l1 == F {
		l = e
		c = i
		goto c
	}
	o = i + 1
	if e != o {
		h = h + 4
		i = o
		goto f
	}
b:
	d = 0
a:
	m.G0 = b + 16
	return d
c:
	f = 1
	if l <= c {
		d = f
		goto a
	}
	r = c << 2
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r+O)))
	t = l - 1
	if uint32(c) < uint32(t) {
		goto g
	}
	A = t
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	if s == 0 {
		d = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		d = f
		goto a
	}
	m.T0[B].(func(*base.Module, int32))(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	d = f
	goto a
i:
	j = g
	k = g
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = *(*int32)(unsafe.Add(a, uint32(G+j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	J = m.T0[H].(func(*base.Module, int32, int32) int32)(m, b+4, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J != 0 {
		goto k
	}
	q = k + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q < L {
		j = j + 4
		k = q
		goto j
	}
	goto b
e:
	if e <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = N
	c = k
	goto c
d:
	return 0
g:
	n = r
	u = c
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = P + n
	w = 4
	Q = *(*int32)(unsafe.Add(a, uint32(v+w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	x = 1
	y = u + x
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = R - x
	if y < z {
		n = n + w
		u = y
		goto l
	}
	A = z
	goto h
}
func Fn27074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, j, r, k, l, s, n, b, t, o, f, u, p, e int32
	var v, w, q, g, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	if l1 == 0 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	i = base.I32_rem_s(h, int32(8))
	if i == 0 {
		goto b
	}
	j = 8 - i
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = j + h
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = r - j
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if uint32(l1) <= uint32(k) {
		goto d
	}
	if 1024 <= uint32(l1) {
		goto e
	}
	e = Fn27977(m, 2048)
	a = m.M
	if e == 0 {
		d = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = w + 2048
	if l2 != 0 {
		goto f
	}
	q = 2044
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = q - l1
	if l2 != 0 {
		goto h
	}
	g = 4
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = g + l1
	d = g + e
a:
	return d
c:
	return l0 + 140
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = k - l1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = l + l1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	return l + s
e:
	if 4294967287 < uint32(l1) {
		d = c
		goto a
	}
	n = l1 + 8
	b = Fn27977(m, n)
	a = m.M
	if b == 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = t + n
	o = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if f == 0 {
		p = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+152)) = p
		*(*int32)(unsafe.Add(a, uint32(l0)+144)) = b
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		return o
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	return o
f:
	q = 2040
	goto g
h:
	g = 8
	goto i
}
func Fn27154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, h, e, f, k, l, n, v, o, w, p, b, x, q, y, r int32
	var c, z, s, d, t, g, A, B, C, D, u, E, F, i int32
	j = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+636))
	if uint32(l0) <= uint32(h) {
		i = j
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	f = l0 - e
	k = *(*int32)(unsafe.Add(a, uint32(l1)+648))
	if e < k {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+644)) = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+640)) = 0
f:
	if uint32(f) <= uint32(h) {
		i = j
		goto a
	}
	p = h
g:
	b = p << 1
	if 0 < b {
		goto h
	}
i:
	if uint32(b) < uint32(f) {
		goto b
	}
	if b <= 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	q = Fn27980(m, x, b)
	a = m.M
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+636)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+632)) = q
	return 0
a:
	return i
d:
	if e <= 0 {
		goto f
	}
	l = k - e
	if l != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+648))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	*(*int32)(unsafe.Add(a, uint32(l1)+648)) = v - o
	w = *(*int32)(unsafe.Add(a, uint32(l1)+644))
	*(*int32)(unsafe.Add(a, uint32(l1)+644)) = w - o
	goto e
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	base.MemoryCopy(m, n, e+n, l)
	goto k
h:
	if uint32(b) < uint32(f) {
		p = b
		goto g
	}
	goto i
b:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+636))
	r = y
l:
	c = r - -8192
	if 0 < c {
		goto m
	}
n:
	if uint32(c) < uint32(f) {
		goto c
	}
	if c <= 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+632))
	s = Fn27980(m, z, c)
	a = m.M
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+636)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+632)) = s
	return 0
m:
	if uint32(c) < uint32(f) {
		r = c
		goto l
	}
	goto n
c:
	d = l1 + 724
	t = 9314277
	g = Fn27955(m, t)
	a = m.M
	A = Fn27190(m, d, g)
	a = m.M
	if A != 0 {
		goto o
	}
p:
	i = -1
	goto a
o:
	if g != 0 {
		goto q
	}
r:
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = D + g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(E+u))) = uint8(F)
	goto p
q:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, B+C, t, g)
	goto r
}
func Fn27183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, t, u, v, e, f, w, x, g, h, i, j, k, l, y int32
	var z, n, A, B, C, D, d, o, p, E, F, q, r, s int32
	_, _, _, _ = t, w, y, E
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	t = Fn27316(m, l0, 9355165, c+-16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2+v))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	if uint32((e-32)&255) < 95 {
		goto c
	}
	f = 8421526
d:
	w = Fn27316(m, l0, 0+f, c+-32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = g + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g+l2))))
	if i != 0 {
		goto e
	}
f:
	m.G0 = b - -64
	return
a:
	return
c:
	f = 8989328
	goto d
e:
	j = i
	k = h
g:
	if l4 == 0 {
		goto b
	}
	l = j&255 - 70
	if 12 < uint32(l) {
		goto b
	}
	if int32(1)<<(uint(l)%32)&4161 == 0 {
		goto b
	}
	y = Fn27316(m, l0, 9283724, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = Fn27955(m, l2+n)
	a = m.M
	d = A + n + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+l2))))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if uint32((o-32)&255) < 95 {
		goto i
	}
	p = 8421526
j:
	E = Fn27316(m, l0, p, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	r = q + 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(q+l2))))
	if s != 0 {
		j = s
		k = r
		goto g
	}
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2 + k
	B = Fn27316(m, l0, 9281913, c+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = B + D - 2
	goto h
i:
	p = 8989328
	goto j
}
func Fn27346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, c, b, k, g, l, h, d, n, i, e, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = 8
	b = 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(c)%32))&b)+uint32(_consts[132]))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g&b)+uint32(_consts[132]))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(d)%32))&b)+uint32(_consts[132]))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(e)%32)))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j ^ (k<<(uint(c)%32) | l | n<<(uint(d)%32) | o<<(uint(e)%32))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f&b)+uint32(_consts[132]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(c)%32))&b)+uint32(_consts[132]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[132]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(e)%32)))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p ^ (q | r<<(uint(c)%32) | s<<(uint(d)%32) | t<<(uint(e)%32))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h&b)+uint32(_consts[132]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(c)%32))&b)+uint32(_consts[132]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[132]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(e)%32)))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u ^ (v | w<<(uint(c)%32) | x<<(uint(d)%32) | y<<(uint(e)%32))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i&b)+uint32(_consts[132]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(c)%32))&b)+uint32(_consts[132]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(d)%32))&b)+uint32(_consts[132]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(e)%32)))+uint32(_consts[132]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z ^ (A | B<<(uint(c)%32) | C<<(uint(d)%32) | D<<(uint(e)%32))
	return
}
func Fn27347(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, c, b, k, g, l, h, d, n, i, e, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = 8
	b = 255
	k = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(c)%32))&b)+uint32(_consts[133]))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g&b)+uint32(_consts[133]))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(d)%32))&b)+uint32(_consts[133]))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = 24
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(e)%32)))+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j ^ (k<<(uint(c)%32) | l | n<<(uint(d)%32) | o<<(uint(e)%32))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i&b)+uint32(_consts[133]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(c)%32))&b)+uint32(_consts[133]))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(d)%32))&b)+uint32(_consts[133]))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(e)%32)))+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p ^ (q | r<<(uint(c)%32) | s<<(uint(d)%32) | t<<(uint(e)%32))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h&b)+uint32(_consts[133]))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(c)%32))&b)+uint32(_consts[133]))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[133]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f)>>(uint(e)%32)))+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u ^ (v | w<<(uint(c)%32) | x<<(uint(d)%32) | y<<(uint(e)%32))
	z = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f&b)+uint32(_consts[133]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(c)%32))&b)+uint32(_consts[133]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[133]))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(e)%32)))+uint32(_consts[133]))))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z ^ (A | B<<(uint(c)%32) | C<<(uint(d)%32) | D<<(uint(e)%32))
	return
}
func Fn27540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, l, I, J, h, j, ar, as, r, K, L, N, at, e, O, au int32
	var s, t, P, Q, f, R, av, n, b, aw, ax, ay, az, S, T, aA int32
	var u, v, U, aB, aC, aD, V, aE, aF, W, X, w, i, x, Y, Z int32
	var aa, ab, ac, d, ad, o, ae, aG, aH, aI, c, af, ag, ah, aJ, aK int32
	var aL, aM, ai, aj, y, aN, ak, aO, z, A, al, am, an, ao, p, q int32
	var g, aP, aQ, B, aR, aS, k int32
	var C, aT, D, aU, E, ap, aV, aW, aX, F, G, H, aY int64
	aq = m.G0
	l = aq - 16
	m.G0 = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	J = l + 14
	if I != 0 {
		goto p
	}
q:
	L = 0
	Fn27552(m, 0, 9, L)
	a = m.M
	e = L
f:
	if e == 0 {
		goto r
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l)+14)))
	if uint32(O) < 5 {
		goto s
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if au != 1 {
		goto t
	}
	C = base.I64_extend_i32_u(O) & 65535
	s = 0
	if 4294967295 < uint64(C) {
		n = s
		goto c
	}
	if e == 0 {
		goto u
	}
	Q = Fn27977(m, 24)
	a = m.M
	if Q == 0 {
		n = s
		goto c
	}
	f = Q
	R = e
v:
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(base.B2i32(e == 0))
	n = f
c:
	b = n
w:
	if b == 0 {
		goto x
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw != 1 {
		goto g
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+16))
	D = aT + 1
	if D == 0 {
		goto g
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(D) <= uint64(aU) {
		goto y
	}
g:
	ax = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ax)
h:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if az != 1 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(E) {
		goto i
	}
	ap = E + 4
	aV = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(ap) <= uint64(aV) {
		goto z
	}
i:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	u = S
j:
	v = 0
	U = Fn13275(m, v, v, v)
	a = m.M
	if l2 != 0 {
		goto A
	}
	V = U
B:
	if u != V {
		goto C
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aE == 1 {
		goto D
	}
	F = 0
E:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aF != 1 {
		goto k
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	H = G + F&65535
	if uint64(H) < uint64(G) {
		goto k
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(H) <= uint64(aY) {
		goto F
	}
k:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(W)
	w = W
l:
	i = base.I32_wrap_i64(F) & 65535
	x = 0
	if i != 0 {
		goto G
	}
H:
	c = 0
a:
	if c == 0 {
		goto I
	}
	if l3 == 0 {
		q = c
		g = l2
		goto d
	}
	af = 0
	if c != 0 {
		goto J
	}
	ag = af
K:
	if ag == 0 {
		goto L
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ah == aJ {
		goto M
	}
	ai = af
N:
	aj = ai
O:
	if aj != 0 {
		q = c
		g = l2
		goto d
	}
	y = 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN == y {
		p = y
		goto e
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ak == 0 {
		p = y
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aO
	A = ak - 1
P:
	al = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	am = 0
	an = base.B2i32(am <= al)
	if al < am {
		p = an
		goto e
	}
	ao = 1
	if A != 0 {
		z = z + ao
		A = A - ao
		goto P
	}
	p = an
e:
	if p == 0 {
		q = c
		g = l2
		goto d
	}
	q = 0
	g = c
d:
	if g != 0 {
		goto Q
	}
R:
	B = q
m:
	if b != 0 {
		goto S
	}
T:
	k = B
b:
	m.G0 = l + 16
	return k
U:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if J != 0 {
		goto V
	}
W:
	if N&65535 == 0 {
		goto X
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	e = at
	goto f
p:
	h = I
	j = 0
Y:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(h)+8)))
	if ar != l1 {
		r = j
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if 768&as == 0 {
		r = j
		goto n
	}
	if 0 <= j {
		goto U
	}
	r = j + 1
n:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K != 0 {
		h = K
		j = r
		goto Y
	}
	goto q
V:
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(N)
	goto W
X:
	e = 24456048
	goto f
r:
	k = l2
	goto b
s:
	k = l2
	goto b
t:
	k = l2
	goto b
u:
	t = Fn27977(m, base.I32_wrap_i64(C))
	a = m.M
	if t == 0 {
		n = s
		goto c
	}
	P = Fn27977(m, 24)
	a = m.M
	if P != 0 {
		f = P
		R = t
		goto v
	}
	Fn27978(m, t)
	a = m.M
	b = 0
	goto w
x:
	k = l2
	goto b
y:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	goto h
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if T != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
		aA = *(*int32)(unsafe.Add(a, uint32(T+base.I32_wrap_i64(E))))
		u = aA
		goto j
	}
	u = 0
	goto j
A:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	aD = Fn13275(m, U, aB, aC)
	a = m.M
	V = aD
	goto B
C:
	B = l2
	goto m
D:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	F = aW - aX
	goto E
F:
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if X != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
		w = X + base.I32_wrap_i64(G)
		goto l
	}
	w = 0
	goto l
G:
	Y = 1
	switch int32(0) {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	default:
		ab = Y
		ac = Y
	}
ac:
	d = Fn27977(m, 20)
	a = m.M
	if d == 0 {
		goto ad
	}
	o = Fn27977(m, i+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o == 0 {
		goto ae
	}
	if i != 0 {
		goto af
	}
ag:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(i)
	*(*uint8)(unsafe.Add(a, uint32(i+o))) = uint8(ae)
	if ab != 0 {
		goto ah
	}
	aG = Fn27679(m, d, ac)
	a = m.M
	if aG != 5 {
		goto ai
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn27978(m, aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn27978(m, aI)
	a = m.M
	Fn27978(m, d)
	a = m.M
	Fn27552(m, x, 18, 0)
	a = m.M
	goto H
o:
	ab = 0
	ac = aa
	goto ac
Z:
	aa = 2
	goto o
ab:
	Z = 0
	Fn27552(m, x, 18, Z)
	a = m.M
	c = Z
	goto a
aa:
	aa = 4
	goto o
ad:
	ad = 0
	Fn27552(m, x, 14, ad)
	a = m.M
	c = ad
	goto a
ae:
	Fn27978(m, d)
	a = m.M
	c = 0
	goto a
af:
	base.MemoryCopy(m, o, w, i)
	goto ag
ah:
	c = d
	goto a
ai:
	c = d
	goto a
I:
	B = l2
	goto m
J:
	ag = l2
	goto K
L:
	aj = base.B2i32(l2 == c)
	goto O
M:
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = Fn27942(m, aK, aL, ah)
	a = m.M
	ai = base.B2i32(aM == 0)
	goto N
Q:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn27978(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn27978(m, aQ)
	a = m.M
	Fn27978(m, g)
	a = m.M
	goto R
S:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aR == 1 {
		goto aj
	}
ak:
	Fn27978(m, b)
	a = m.M
	goto T
aj:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, aS)
	a = m.M
	goto ak
}
func Fn27676(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var aO, Q, aP, aQ, aR, R, aS, aT, aU, aV, S, aW int64
	var p, aX, T, q, U, aY, aZ, V, W, a0, r, h, X, a1, a2, i int32
	var Y, a3, f, s, Z, aa, a4, a5, t, g, a6, a7, b, u, ab, ac int32
	var ad, ae, v, af, ag, ah, w, a8, a9, ba, ai, aj, d, x, y, z int32
	var bb, bc, bd, ak, A, l, B, C, al, am, D, an, j, ao, be, bf int32
	var ap, bg, aq, ar, as, E, c, n, at, au, av, F, aw, ax, ay, G int32
	var bh, bi, bj, az, aA, e, H, I, J, bk, bl, bm, aB, K, o, L int32
	var N, aC, aD, O, aE, k, aF, bn, bo, aG, bp, aH, aI, aJ, aK, bq int32
	var P, aL, br, aM, bs, aN int32
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint64(aO) <= uint64(l1) {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	T = base.I32_wrap_i64(l1)
	q = aX + T<<4
	U = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if U != 0 {
		goto s
	}
	if l2 != 0 {
		goto a
	}
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	if aZ != 1 {
		goto a
	}
	V = 0
u:
	W = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a0 == W {
		f = W
		goto c
	}
	r = 8
	h = l0 + r
	X = Fn27541(m, l0, l1, r, h)
	a = m.M
	if X == 0 {
		goto v
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(X)+48))
	a2 = Fn27671(m, a1, 0, r, h)
	a = m.M
	i = a2
w:
	if i == 0 {
		aN = -1
		goto g
	}
	Y = 0
	Q = Fn27594(m, l0, i, Y, Y)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto h
	}
	if Q < 0 {
		f = i
		goto c
	}
	if l1 == Q {
		f = i
		goto c
	}
	if h != 0 {
		goto x
	}
y:
	return -1
r:
	p = l0 + 8
	if p != 0 {
		goto z
	}
A:
	return -1
z:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 18
	goto A
g:
	return aN
a:
	aK = T << 4
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	P = *(*int32)(unsafe.Add(a, uint32(aK+bq)+4))
	if P != 0 {
		goto B
	}
C:
	aL = 0
	br = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	aM = br + aK
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aL
	Fn27678(m, aM)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto h
	}
	aN = aL
	goto g
s:
	if l2 != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if aY&2 == 0 {
		goto t
	}
	V = 1
	goto u
c:
	if V == 0 {
		g = 0
		goto i
	}
	s = 0
	Z = l0 + 8
	aa = Fn27541(m, l0, l1, s, Z)
	a = m.M
	if aa == s {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+48))
	a5 = Fn27671(m, a4, 0, s, Z)
	a = m.M
	t = a5
E:
	if t != 0 {
		g = t
		goto i
	}
	return -1
v:
	i = 0
	goto w
h:
	return 0
x:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 10
	goto y
i:
	if f == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	a7 = Fn27586(m, a6, f, l1, 0, l0+8)
	a = m.M
	if a7 != 0 {
		goto j
	}
	return -1
D:
	t = 0
	goto E
j:
	if g == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	u = l0 + 8
	if g != 0 {
		goto F
	}
	ab = 0
G:
	if ab == 0 {
		goto H
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aP == 0 {
		goto d
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ad == 0 {
		goto I
	}
	ae = ad
	v = g + 1
	af = 5381
J:
	ag = af*33 + ae&255
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ah != 0 {
		ae = ah
		v = v + 1
		af = ag
		goto J
	}
	w = ag
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = base.I32_rem_u_s(w, a9)
	ai = a8 + ba<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj == 0 {
		goto d
	}
	x = aj
	z = 0
	d = x
	y = z
L:
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if bb != w {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = Fn27948(m, g, bc)
	a = m.M
	if bd != 0 {
		goto k
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if aQ == -1 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -1
e:
	E = 1
l:
	if E != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	n = 0
	if f != 0 {
		goto N
	}
	at = n
O:
	if at == 0 {
		goto P
	}
	aT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aT == 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if au == 0 {
		goto Q
	}
	av = au
	F = f + 1
	aw = 5381
R:
	ax = aw*33 + av&255
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ay != 0 {
		av = ay
		F = F + 1
		aw = ax
		goto R
	}
	G = ax
S:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = base.I32_rem_u_s(G, bi)
	az = bh + bj<<2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA == 0 {
		goto f
	}
	H = aA
	J = 0
	e = H
	I = J
T:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if bk != G {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	bm = Fn27948(m, f, bl)
	a = m.M
	if bm != 0 {
		goto m
	}
	aU = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if aU == -1 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -1
b:
	return -1
F:
	ab = b
	goto G
H:
	ac = 0
	Fn27552(m, u, 18, ac)
	a = m.M
	E = ac
	goto l
n:
	E = 0
	goto l
d:
	Fn27552(m, u, 9, 0)
	a = m.M
	goto n
I:
	w = 5381
	goto K
k:
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if as != 0 {
		x = as
		z = d
		d = x
		y = z
		goto L
	}
	goto d
M:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if y != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak
W:
	Fn27978(m, d)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	R = aR - 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(A) < 257 {
		goto e
	}
	if base.F64_ge(base.F64_convert_i64_u(R), base.F64_mul(base.F64_convert_i32_u(A), float64(0.01))) != 0 {
		goto e
	}
	l = int32(uint32(A) >> 1)
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != B {
		goto X
	}
Y:
	ar = 1
Z:
	if ar != 0 {
		goto e
	}
	goto n
V:
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ak
	goto W
X:
	C = Fn27979(m, l, 4)
	a = m.M
	if C == 0 {
		goto aa
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if aS == 0 {
		goto o
	}
	if B == 0 {
		goto o
	}
	D = 0
ab:
	an = *(*int32)(unsafe.Add(a, uint32(am+D<<2)))
	if an != 0 {
		goto ac
	}
ad:
	aq = D + 1
	if aq != B {
		D = aq
		goto ab
	}
o:
	Fn27978(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	goto Y
aa:
	al = 0
	Fn27552(m, u, 14, al)
	a = m.M
	ar = al
	goto Z
ac:
	j = an
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+24))
	be = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bf = base.I32_rem_u_s(be, l)
	ap = C + bf<<2
	bg = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bg
	*(*int32)(unsafe.Add(a, uint32(ap))) = j
	if ao != 0 {
		j = ao
		goto ae
	}
	goto ad
N:
	at = c
	goto O
P:
	Fn27552(m, n, 18, 0)
	a = m.M
	goto b
p:
	goto b
f:
	Fn27552(m, n, 9, 0)
	a = m.M
	goto p
Q:
	G = 5381
	goto S
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aJ != 0 {
		H = aJ
		J = e
		e = H
		I = J
		goto T
	}
	goto f
U:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if I != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aB
ag:
	Fn27978(m, e)
	a = m.M
	aV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	S = aV - 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(K) < 257 {
		goto b
	}
	if base.F64_ge(base.F64_convert_i64_u(S), base.F64_mul(base.F64_convert_i32_u(K), float64(0.01))) != 0 {
		goto b
	}
	o = int32(uint32(K) >> 1)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if o != L {
		goto ah
	}
ai:
	aI = 1
aj:
	if aI != 0 {
		goto b
	}
	goto p
af:
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = aB
	goto ag
ah:
	N = Fn27979(m, o, 4)
	a = m.M
	if N == 0 {
		goto ak
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if aW == 0 {
		goto q
	}
	if L == 0 {
		goto q
	}
	O = 0
al:
	aE = *(*int32)(unsafe.Add(a, uint32(aD+O<<2)))
	if aE != 0 {
		goto am
	}
an:
	aH = O + 1
	if aH != L {
		O = aH
		goto al
	}
q:
	Fn27978(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	goto ai
ak:
	aC = 0
	Fn27552(m, n, 14, aC)
	a = m.M
	aI = aC
	goto aj
am:
	k = aE
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bo = base.I32_rem_u_s(bn, o)
	aG = N + bo<<2
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(aG))) = k
	if aF != 0 {
		k = aF
		goto ao
	}
	goto an
B:
	Fn27536(m, P)
	a = m.M
	Fn27978(m, P)
	a = m.M
	goto C
}
