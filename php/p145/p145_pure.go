//go:build !arm64 && !amd64

package p145

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p144"
	"math"
	"unsafe"
)

func Fn127(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, R, b, o, p, S, j, T, U, q, r, V, f, s, k, t int32
	var u, W, v, X, Y, w, x, y, z, A, B, C, Z, g, aa, l int32
	var ab, c, ac, D, n, ad, d, ae, af, ag, ah, E, F, e, ai, G int32
	var aj, ak, al, am, an, ao, h, H, I, J, ap, aq, ar, K, as int32
	var at, L, N, O, au, P, Q int64
	_ = ae
	i = 0
	R = m.G0
	b = R - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto e
	}
	j = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T == 6 {
		goto f
	}
	q = 1
	r = Fn9542(m, j, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto d
	}
	w = j
	x = 4
	y = q
g:
	z = 9
	A = w
	B = x
	C = y
h:
	Fn9525(m, z, C, 0, B, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aa == 0 {
		goto i
	}
	l = Fn117(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	c = Fn319(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l
	if g == 0 {
		goto j
	}
	D = 16
	n = b + D
	ad = m.G0
	d = ad - D
	m.G0 = d
	if n != 0 {
		goto k
	}
l:
	m.G0 = d + 16
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	P = au
m:
	Fn342(m, c, P)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if E != 0 {
		goto n
	}
	F = 9748244
o:
	e = Fn288(m, f+16, ah, b+12, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(G)+8))
	Fn329(m, G)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto p
	}
	Fn306(m, e, c, 2)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	Fn338(m, e, l)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = b + 16
	Q = *(*int64)(unsafe.Add(a, uint32(e)+176))
	if uint64(Q-2147483648) <= 18446744069414584319 {
		goto q
	}
	if h != 0 {
		goto r
	}
s:
	I = base.I32_wrap_i64(Q)
t:
	J = I
u:
	Fn320(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn320(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ar != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	goto b
w:
	g = 0
	goto c
e:
	p = 1
	Fn9524(m, p, 2)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		z = p
		A = i
		B = i
		C = i
		goto h
	}
a:
	return
d:
	s = 1
	if o == s {
		g = s
		goto c
	}
	k = l0 - -64
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t != 4 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = W
	g = 0
	goto c
f:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	f = U
	goto d
y:
	v = 2
	X = Fn9548(m, k, b+8, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto w
	}
	w = k
	x = u
	y = v
	goto g
x:
	u = 1
	if t != u {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = 1
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	at = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	P = at
	goto m
k:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	ae = Fn27713(m, 0, 1000, d+8)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(d)+8))
	N = 1000000000
	O = base.I64_div_u_s(L, N)
	*(*int64)(unsafe.Add(a, uint32(n))) = O
	af = base.I32_div_u_s(base.I32_wrap_i64(L-O*N), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(af)
	goto l
n:
	F = E
	goto o
p:
	Fn320(m, c)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	Fn320(m, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	H = 0
	if h == H {
		I = H
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	J = 0
	goto u
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto s
v:
	K = 0
	Fn8924(m, K, 2, 8608460, K)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, G, b, d, H, u, I, J, v, w, K, L, g, k, l, e int32
	var N, x, O, P, y, z, Q, R, h, n, o, f, S, A, T, U int32
	var B, V, W, p, q, r, C, X, i, j, D, E, F, Y, s, t int32
	var Z, aa int32
	c = 0
	G = m.G0
	b = G - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch H - 6 {
	case 0:
		g = l1
		k = d
		l = c
		goto b
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if u&65280 != 0 {
		goto h
	}
i:
	v = b + 32
	w = Fn9554(m, v, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 0 {
		g = v
		k = w
		l = c
		goto b
	}
	Fn9530(m, 1, 26, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	D = b + 32
	E = l2
	F = l3
j:
	Fn11796(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	s = E
	t = F
k:
	if b+16 == s {
		goto l
	}
m:
	if t == b {
		goto n
	}
e:
	m.G0 = b + 48
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch N - 6 {
	case 0:
		h = l2
		n = e
		o = c
		goto c
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	if x&65280 != 0 {
		goto p
	}
q:
	y = b + 16
	z = Fn9554(m, y, 2)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if z != 0 {
		h = y
		n = z
		o = c
		goto c
	}
	Fn9530(m, 2, 26, b+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	i = b + 16
	j = l3
f:
	if g != b+32 {
		s = i
		t = j
		goto k
	}
	D = g
	E = i
	F = j
	goto j
g:
	g = l1
	k = 0
	l = d
	goto b
h:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = J + 1
	goto i
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch S - 6 {
	case 0:
		p = l3
		q = f
		r = c
		goto d
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if A&65280 != 0 {
		goto s
	}
t:
	B = Fn9554(m, b, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if B != 0 {
		p = b
		q = B
		r = 0
		goto d
	}
	Fn9530(m, 3, 26, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = h
	j = b
	goto f
o:
	h = l2
	n = 0
	o = e
	goto c
p:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	goto q
d:
	C = 0
	Fn657(m, l0, l, k, o, n, r, q, -1, C, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = h
	j = p
	goto f
r:
	p = l3
	q = 0
	r = f
	goto d
s:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
	goto t
l:
	Fn11796(m, s)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto m
n:
	Fn11796(m, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1913(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, e, D, p, E, f, F, g, d, G, H, h, I, q, J, k int32
	var l, r, s, t, i, u, j, v, K, n, L, N, O, o, P, w int32
	var Q, R, x, S, T, b, U, c, V, W, X, Y, Z, aa, y, ab int32
	var ac, ad, z, ae, af, ag, A, ah, ai, aj, B, ak, al int32
	C = m.G0
	e = C - 16
	m.G0 = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 2 {
		goto f
	}
	g = l0 + 48
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	n = d
h:
	if n == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, N+16, 0, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
f:
	p = 2
	Fn9524(m, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto b
	}
a:
	return
c:
	o = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto j
	}
	Q = Fn9548(m, o, e+12, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = T
l:
	if b < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	c = *(*int32)(unsafe.Add(a, uint32(U-8)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if V == 0 {
		goto m
	}
n:
	X = Fn11253(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if Z != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+b<<2)+16))
	y = aa
p:
	Fn9572(m, l1, 8918739, 3, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if ac != 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+b<<2)+1040))
	z = ad
r:
	Fn9572(m, l1, 8687488, 5, z)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if af != 0 {
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+b<<2)+2064))
	A = ag
t:
	Fn9572(m, l1, 8780127, 4, A)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	if ai != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+b<<2)+uint32(_consts[3])))
	B = aj
v:
	Fn9572(m, l1, 9003234, 5, B)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
g:
	if d == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if h == d {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if I&1 != 0 {
		goto w
	}
	t = h
x:
	i = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(i == d)
	if i == d {
		j = u
		goto d
	}
	if i != 0 {
		t = i
		goto x
	}
	j = u
d:
	v = j
y:
	if v != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	n = K
	goto h
w:
	q = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if q == 0 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+288))
	k = J
	l = q - 1
A:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == d)
	if r == d {
		j = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto A
	}
	j = s
	goto d
z:
	v = 0
	goto y
i:
	Fn9525(m, 9, 1, 0, 18, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	b = w
	goto l
k:
	x = 0
	Fn9525(m, 9, 2, x, x, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	Fn9533(m, 2, 8844894, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W <= b {
		goto e
	}
	goto n
o:
	y = int32(uint32(b)>>16) & 255
	goto p
q:
	z = int32(uint32(b)>>8) & 255
	goto r
s:
	A = b & 255
	goto t
u:
	B = int32(uint32(b) >> 24)
	goto v
}
func Fn2516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, n, b, o, p, q, r, s, h, t, u, v, f, d, w, i int32
	var x, j, y, z, A, c, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, k, Q, R, S, T, U, l, g, V, W, X, Y int32
	var Z, aa int32
	_, _, _, _ = B, V, X, Z
	e = 0
	n = m.G0
	b = n - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+156)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	Fn2371(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 220
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 216
	if r == 8 {
		goto d
	}
	h = 0
e:
	t = Fn9561(m, q, h, 8556645, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	d = f - 16
	Fn2371(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = f - 8
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if x == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+220))
	A = *(*int32)(unsafe.Add(a, uint32(b)+216))
	c = f - 12
	B = Fn2390(m, b+152, z, A, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[5])) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < E {
		goto g
	}
	Fn23135(m, b+84, b+152)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[5])) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < I {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn23140(m, b+20, K, b+84, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[5])) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < O {
		goto i
	}
	k = Fn2391(m, b+20, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[5])) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < S {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if U&64 != 0 {
		goto k
	}
	l = 262
l:
	g = l
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	V = Fn26647(m, b+20)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
m:
	X = Fn26647(m, b+84)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	Z = Fn26647(m, b+152)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		m.G0 = b + 224
		return
	}
a:
	return
d:
	h = l0 + 16
	goto e
f:
	j = 0
	Fn11869(m, j, 8587144, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	Fn2379(m, d, 8757351)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Fn2379(m, d, 8642852)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto m
i:
	Fn2379(m, d, 8642108)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	g = 2
	goto c
j:
	Fn2379(m, d, 9163862)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	g = 2
	goto c
k:
	l = 6
	goto l
}
func Fn2610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, e, f, g, q, i, r, s, t, h, d, u, v, w int32
	var x, j, y, c, k, z, l, A, n, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	o = m.G0
	b = o - 80
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e == 8 {
		goto e
	}
	f = 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = base.B2i32(e != 8)
	i = g - q
	if e != 8 {
		h = g
		goto d
	}
	if i < 3 {
		h = g
		goto d
	}
	Fn11863(m, 8192, 8946616, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[7]))
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = t
d:
	d = b + 48
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d | 8
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d | 12
	*(*int32)(unsafe.Add(a, uint32(b+24))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+28))) = b + 68
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	v = Fn9561(m, h, f, 8710521, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn2371(m, j-16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if c == 0 {
		goto g
	}
	switch i - 2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn22828(m, c, Q, R, S, T, U, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 80
	return
a:
	return
e:
	f = l0 + 16
	goto f
g:
	k = 0
	Fn11869(m, k, 8621991, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+48))
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn22827(m, c, J, K, L, N, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
j:
	Fn11872(m, 8517263, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn22826(m, c, E, F, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 24 <= uint32(l) {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn22825(m, c, l, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if A == 8 {
		goto m
	}
	n = 2
n:
	Fn9533(m, n, 8888814, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
m:
	n = 1
	goto n
}
func Fn3492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, s, t, ae, H, f, u, v, g, b, af, ag, ah, ai, h, aj int32
	var ak, al, am, an, ao, w, x, I, i, J, K, L, y, z, N, A int32
	var O, l, n, d, B, P, Q, e, ap, aq, ar, as, at, au, o, R int32
	var C, S, av, aw, ax, ay, T, U, V, W, c, p, X, q, r, Y int32
	var j, Z, k, D, E, aa, ab, ac, az, ad, aA, F, aB, aC int32
	_ = aB
	G = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if t == G {
		F = s
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	H = t - 1
	f = H
	u = ae + t<<2 - 4
	v = H
	g = G
g:
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if b != 25538056 {
		goto h
	}
	j = f
	Z = g
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Z) < 3 {
		F = k
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(j) < uint32(D) {
		goto j
	}
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = aA
d:
	aB = Fn2951(m, F, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto l
	}
	return
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if af != ag {
		q = f
		r = g
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ah != ai {
		q = f
		r = g
		goto e
	}
	h = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aj != ak {
		c = h
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if al != am {
		c = h
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if an != ao {
		c = h
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	x = 0
	I = base.B2i32(w != x)
	i = *(*int32)(unsafe.Add(a, uint32(b)+64))
	J = base.B2i32(i != x)
	if i == x {
		l = J
		n = I
		goto c
	}
	if w == 0 {
		l = J
		n = I
		goto c
	}
	K = i
	L = w
m:
	y = *(*int32)(unsafe.Add(a, uint32(L)+68))
	z = 0
	N = base.B2i32(y != z)
	A = *(*int32)(unsafe.Add(a, uint32(K)+68))
	O = base.B2i32(A != z)
	if A == z {
		l = O
		n = N
		goto c
	}
	if y != 0 {
		K = A
		L = y
		goto m
	}
	l = O
	n = N
c:
	if l != 0 {
		c = h
		goto a
	}
	if n != 0 {
		c = h
		goto a
	}
	if i == 0 {
		p = 1
		goto f
	}
	d = i
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	P = 0
	Q = base.B2i32(B != P)
	if B == P {
		c = Q
		goto a
	}
	e = B
o:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ap != aq {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ar != as {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+56))
	au = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if at != au {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+60))
	R = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if C == R {
		U = base.B2i32(o == R)
		goto p
	}
	if o == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(C)+4))
	av = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if S != av {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	ax = *(*int32)(unsafe.Add(a, uint32(o)))
	ay = Fn27942(m, aw, ax, S)
	a = m.M
	if ay == 0 {
		T = 1
		goto q
	}
b:
	T = 0
q:
	U = T
p:
	if U != 0 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if V != 0 {
		e = V
		goto o
	}
	p = 0
f:
	if p != 0 {
		goto s
	}
	X = f
t:
	q = X
	r = p + g
e:
	Y = v - 1
	if Y != -1 {
		f = q
		u = u - 4
		v = Y
		g = r
		goto g
	}
	j = q
	Z = r
	goto i
a:
	p = c
	goto f
u:
	c = Q
	goto a
r:
	W = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if W != 0 {
		d = W
		goto n
	}
	goto u
s:
	X = v
	goto t
j:
	E = j + 1
	if uint32(E) < uint32(D) {
		goto v
	}
	ad = j
w:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	goto k
v:
	aa = (D - E) << 2
	if aa != 0 {
		goto x
	}
y:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ad = az - 1
	goto w
x:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	ac = 2
	base.MemoryCopy(m, ab+j<<(uint(ac)%32), ab+E<<(uint(ac)%32), aa)
	goto y
l:
	return
}
func Fn3946(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, p, b, q, r, s, g, t, u, v, d, e, w, x, y, z int32
	var A, B, C, c, h, D, E, F, i, G, H, I, J, K, L, N int32
	var O, P, Q, j, R, S, T, U, V, k, W, X, Y, Z, aa, l int32
	var ab, ac, ad, ae, af, n, ag, ah, ai, aj, ak, o int32
	f = 0
	p = m.G0
	b = p - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(b - -64))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b+68))) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b+72))) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b+76))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b + 92
	if r == 8 {
		goto d
	}
	g = f
e:
	t = Fn9561(m, q, g, 9287006, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	K = *(*int32)(unsafe.Add(a, uint32(i)+856))
	L = *(*int32)(unsafe.Add(a, uint32(K)+64))
	N = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, G, H, I, 0, J)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if P&1 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)+856))
	S = *(*int32)(unsafe.Add(a, uint32(R)+68))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(k)+856))
	X = *(*int32)(unsafe.Add(a, uint32(W)+76))
	Y = m.T0[X].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+856))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+68))
	ad = m.T0[ac].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+856))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn4094(m, Y, ad, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	if N != 0 {
		goto i
	}
	o = 3
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
b:
	m.G0 = b + 112
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11869(m, 0, 8914978, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	o = 2
	goto j
}
func Fn4022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, t, u, v, h, w, x, y, e, f, z, A, B, C, D int32
	var E, F, c, i, G, H, I, j, J, K, k, L, l, N, n, O int32
	var P, Q, R, S, o, T, U, V, W, X, p, Y, Z, aa, ab, ac int32
	var q, ad, ae, af, ag, ah, ai, r, aj, ak, al, am, an, g, ao, ap int32
	var s, aq int32
	d = m.G0
	b = d + -64
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + -4
	if u == 8 {
		goto e
	}
	h = 0
f:
	w = Fn9561(m, t, h, 9067766, d+-16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(C) <= 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(j)+856))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	k = m.T0[K].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	if k == 0 {
		goto j
	}
	if l&4 != 0 {
		goto k
	}
c:
	g = Fn9493(m, 1, 12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	s = Fn4117(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	*(*int32)(unsafe.Add(a, uint32(s-8))) = g
b:
	m.G0 = b - -64
	return
e:
	h = l0 + 16
	goto f
a:
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn11869(m, 0, 8914978, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn11869(m, 0, 8893983, d+-48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
i:
	G = *(*int32)(unsafe.Add(a, uint32(e)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn11869(m, 0, 8893983, d+-32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	if l&1 == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(n)+856))
	P = *(*int32)(unsafe.Add(a, uint32(O)+68))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(o)+856))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+856))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+68))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+856))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+72))
	af = m.T0[ae].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	Fn4094(m, V, aa, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+856))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+136))
	al = m.T0[ak].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn4095(m, 8399337, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, C, b, D, E, F, n, G, H, I, g, h, J, K, L, N int32
	var O, P, Q, o, R, p, S, i, T, U, V, W, q, X, Y, Z int32
	var aa, r, ab, s, ac, ad, c, e, t, ae, af, ag, u, ah, v, ai int32
	var w, x, f, aj, ak, y, j, d, k, al, z, am, an, A, ao, B int32
	var ap, aq int32
	l = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 52
	if E == 8 {
		goto g
	}
	n = l
h:
	G = Fn9561(m, D, n, 8701677, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(I)))
	h = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if h == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(N) <= 1 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if o < 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+60))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if uint32(U) <= uint32(o) {
		goto l
	}
	Fn4132(m, b+56, i, 2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if Z != 7 {
		goto m
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ae&4 != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+(ai|e)<<2)))
	if w == -1 {
		j = t
		goto c
	}
	x = w
o:
	f = x + v
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aj != e {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ak != 0 {
		goto d
	}
	d = f
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if z&65280 != 0 {
		goto p
	}
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if an == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	B = ao - 1
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	if B != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
g:
	n = l0 + 16
	goto h
a:
	return
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn11869(m, 0, 8914978, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(g)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if R == 8 {
		goto r
	}
	p = 2
s:
	Fn9533(m, p, 9211118, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
r:
	p = 1
	goto s
l:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if W == 8 {
		goto t
	}
	q = 2
u:
	Fn9533(m, q, 8481998, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
t:
	q = 1
	goto u
m:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	if aa == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	s = ab - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn11795(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	d = j
	goto e
n:
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) < uint32(af) {
		goto v
	}
w:
	d = 0
	goto e
v:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u = ag + e<<4
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if ah != 0 {
		j = u
		goto c
	}
	goto w
x:
	j = t
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != -1 {
		x = y
		goto o
	}
	goto x
p:
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = am + 1
	goto q
}
func Fn4238(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, g, I, J, r, K, s, L, c, f, t, N, u, h, v, d int32
	var O, i, P, j, k, l, w, x, y, n, z, o, A, Q, b, R int32
	var S, T, B, U, V, p, C, D, e, W, E, X, F, Y, G, Z int32
	var q int32
	H = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if H != 0 {
		q = l0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	I = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if uint32(I) <= uint32(l0) {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto h
	}
	c = g
	f = r
i:
	t = c + 120
	N = *(*int32)(unsafe.Add(a, uint32(c)+120))
	u = c + N&f
	h = *(*int32)(unsafe.Add(a, uint32(u)+144))
	if h != 0 {
		goto j
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+136))
	b = *(*int32)(unsafe.Add(a, uint32(c)+132))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(Q-b) < uint32((R+28)&-8) {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+124))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = T + B
	*(*int32)(unsafe.Add(a, uint32(b-4))) = h
	U = base.I32_div_s(b-t, int32(8))
	*(*int32)(unsafe.Add(a, uint32(u+144))) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V&512 | 342
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	C = p + B
	if C != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = b + (p+28)&-8
	e = b
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if W&32 == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E&32 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E | 32
	*(*int32)(unsafe.Add(a, uint32(e))) = X
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F&64 != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Y - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	if G != 0 {
		goto a
	}
	if F&128 != 0 {
		goto p
	}
	Fn9438(m, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto q
	}
a:
	q = e
b:
	return q
f:
	J = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if uint32(l0) < uint32(J) {
		q = l0
		goto b
	}
	goto g
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = Fn11766(m, l0+16, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	c = L
	f = s
	goto i
j:
	v = h
r:
	d = t + v<<3
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if O != f {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != P {
		goto d
	}
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = d + 16
	l = l0 + 16
	w = i
s:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if x == y {
		goto t
	}
	o = x - y
e:
	if o == 0 {
		e = d
		goto o
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if A != 0 {
		v = A
		goto r
	}
	goto k
t:
	n = 1
	z = w - n
	if z != 0 {
		k = k + n
		l = l + n
		w = z
		goto s
	}
	o = j
	goto e
l:
	Fn4139(m, 2, 8424108, 0)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		return l0
	}
q:
	return 0
m:
	D = 16
	base.MemoryCopy(m, b+D, l0+D, C)
	goto n
p:
	Fn27978(m, l0)
	a = m.M
	goto a
}
func Fn4347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, A, c, B, b, i, j, C, e, D, E, k, l, F, n, f int32
	var G, H, o, I, J, p, q, r, s, t, u, v, K, L, N, O int32
	var P, Q, R, S, T, w, d, U, x, V, W, X, Y, y, Z, aa int32
	var g, ab, ac, ad, ae, z int32
	h = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(B-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto g
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto d
	}
	p = e
	q = k
	r = 4
h:
	s = r
	t = 9
	u = p
	v = q
i:
	Fn9525(m, t, v, 0, s, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto j
	}
	R = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T != 0 {
		goto k
	}
l:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if y == 0 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, b, n, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ae&64 != 0 {
		goto o
	}
	z = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	goto b
f:
	j = 1
	Fn9524(m, j, 2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		s = 0
		t = j
		u = h
		v = h
		goto i
	}
a:
	return
d:
	if i == 1 {
		goto c
	}
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto q
	}
	o = 2
	I = Fn9548(m, f, c+12, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto c
	}
	p = f
	q = o
	r = 0
	goto h
g:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	n = E
	goto d
q:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 16
	Fn11869(m, 0, 8893807, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
k:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	x = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x == w {
		goto r
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if W&-1008 != 0 {
		goto e
	}
	Fn11207(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto l
r:
	Fn11591(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
m:
	Fn4326(m, b, 0, 9204058, 8751901)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	ac = Fn27948(m, b+32, 9209722)
	a = m.M
	if ac != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	Fn4327(m, b, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto t
o:
	z = 6
	goto p
}
func Fn4404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, e, w, h, g, n, x, i, y, z, c, o, A, B, p, q int32
	var j, C, D, E, F, G, H, I, J, K, L, d, N, r, O, s int32
	var P, Q, R, S, T, U, f, V, k, W, X, Y, t, Z, b int32
	var l, aa, u float64
	v = m.G0
	e = v - 16
	m.G0 = e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch w - 4 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	f = Fn11641(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if f == 0 {
		goto g
	}
	k = Fn4399(m, l0, f, l2, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if X&64 != 0 {
		b = k
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	t = Y - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		b = k
		goto a
	}
	Fn9438(m, f)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	b = k
a:
	m.G0 = e + 16
	return b
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = Fn4399(m, l0, S, l2, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	b = T
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 == 0 {
		goto h
	}
	i = 0
	if g < i {
		b = i
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if y <= g {
		b = i
		goto a
	}
	Fn4368(m, h, e, g, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = e
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 10 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	c = R + 8
	goto i
h:
	n = 0
	if g < n {
		b = n
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b = base.B2i32(g < x)
	goto a
b:
	return 0
j:
	switch o - 3 {
	case 0:
		goto d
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
q:
	d = 0
c:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if N == 0 {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(r)))
	s = O - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		b = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	b = d
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d = base.B2i32(L != 0)
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if H == 3283 {
		goto r
	}
	I = Fn11660(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = I
	goto c
n:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+24))
	d = base.B2i32(E != 0)
	goto c
d:
	d = 1
	goto c
m:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if 1 < uint32(q) {
		goto d
	}
	j = 0
	if q == j {
		d = j
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if C == 48 {
		d = j
		goto c
	}
	goto d
l:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_ne(l, l) != 0 {
		goto s
	}
	u = l
t:
	if base.F64_ne(u, float64(0)) != 0 {
		goto d
	}
	goto q
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.B2i32(A != 0)
	goto c
s:
	Fn11636(m, 18)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	aa = *(*float64)(unsafe.Add(a, uint32(c)))
	u = aa
	goto t
r:
	d = 1
	goto c
g:
	b = 0
	goto a
}
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, y, z, l, n, o, A, p, q, h, r, s, b, B, t, i int32
	var u, C, f, D, j, E, F, G, H, v, I, J, K, L, N, c int32
	var O, g, P, Q, d, R, S, e, T, w, U, V, x, W int32
	k = 0
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < k {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = 3
	o = l2 & n
	if o != n {
		goto e
	}
	h = 10
	r = k
f:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = Fn9488(m, 2, s, (h+24)&56)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s<<1 + h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	t = 16
	i = l1 + t
	u = b + t
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	f = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+856))
	j = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if r != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 3 {
		goto h
	}
	K = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+17, i, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 39
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(N)
	c = K
b:
	O = 39
	*(*uint16)(unsafe.Add(a, uint32(c+u+1))) = uint16(O)
	g = c + 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P&64 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if Q != 1 {
		goto c
	}
	d = Fn9490(m, b, 1, g, 24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S & -513
	x = d
i:
	W = m.G0
	m.G0 = W + 32
	return x
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	p = base.B2i32(l2&536870912 == 0) & (A | int32(uint32(l2&1073741824)>>30))
	if p != 0 {
		goto j
	}
	q = 3
k:
	h = q
	r = p
	goto f
j:
	q = 4
	goto k
a:
	return 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+18, i, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 10062
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(H)
	c = F + 1
	goto b
h:
	I = m.T0[j].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, b+24, i, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2844430402450973279
	c = I + 7
	goto b
c:
	e = Fn9485(m, g&-8+24)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	w = c + 3
	if w != 0 {
		goto l
	}
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if U&64 == 0 {
		goto n
	}
o:
	x = e
	goto i
l:
	base.MemoryCopy(m, e+16, u, w)
	goto m
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V - 1
	goto o
}
func Fn4623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, q, G, d, H, e, b, I, J, f, K, r, L, k, l int32
	var s, t, u, g, v, h, w, N, n, O, o, P, Q, x, R, S int32
	var T, U, i, p, y, V, W, X, Y, z, j, Z, aa, ab, ac, A int32
	var B, C, D, ad, ae, E, af int32
	F = m.G0
	c = F - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q&-2 != 2 {
		goto h
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[15]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto i
	}
	n = b
j:
	if n != 0 {
		goto k
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
h:
	Fn9524(m, 2, 3)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
e:
	if q == 2 {
		goto f
	}
	p = l0 + 80
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y != 4 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	j = z
m:
	if j < 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j <= aa {
		A = j
		goto g
	}
	Fn9533(m, 3, 9236515, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, T+16, 0, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
c:
	o = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 6 {
		goto o
	}
	x = Fn9542(m, o, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto e
	}
	Fn9525(m, 9, 2, 0, 4, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
i:
	if b == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if f == b {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto p
	}
	u = f
q:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == b)
	if g == b {
		h = v
		goto d
	}
	if g != 0 {
		u = g
		goto q
	}
	h = v
d:
	w = h
r:
	if w != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[15]))
	n = N
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = L
	l = r - 1
t:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = base.B2i32(s == b)
	if s == b {
		h = t
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto t
	}
	h = t
	goto d
s:
	w = 0
	goto r
o:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	i = Q
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if C == 0 {
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(B-4)))
	E = Fn27139(m, C, ae, i+16, A)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if E == -1 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
f:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	A = ac
	goto g
l:
	if y == 1 {
		goto w
	}
	V = Fn9548(m, p, c+12, 3)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = Y
	goto m
w:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto f
x:
	Fn9525(m, 9, 3, 0, 1, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
n:
	Fn9533(m, 3, 9211118, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
u:
	D = 0
	Fn11869(m, D, 8915453, D)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4811(m *base.Module, l0 int32) {
	a := m.M
	var l, d, e, n, o, b, p, q, r, g, s, f, t, u, v, w int32
	var x, y, z, A, c, h, B, i, C, D, E, F, j, G, H, k int32
	var I, J, K, L int32
	var N int64
	_, _ = G, I
	l = m.G0
	d = l - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if f != 0 {
		goto h
	}
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if v&8 == 0 {
		goto j
	}
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+132)))
	if x&8 == 0 {
		goto l
	}
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z&8 == 0 {
		goto n
	}
o:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if c != 0 {
		goto p
	}
q:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if D != 0 {
		goto r
	}
s:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if j != 0 {
		goto t
	}
u:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if k != 0 {
		goto v
	}
w:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if K&1 != 0 {
		goto x
	}
	Fn9438(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
y:
	m.G0 = d + 16
	return
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if n&1 != 0 {
		goto z
	}
	Fn9438(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto e
z:
	Fn27978(m, e)
	a = m.M
	goto A
a:
	return
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+228)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	if q&256 != 0 {
		goto B
	}
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
B:
	Fn27978(m, b)
	a = m.M
	goto b
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+229)))
	if t&1 != 0 {
		goto C
	}
	Fn9438(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+196)) = 0
	goto i
C:
	Fn27978(m, f)
	a = m.M
	goto D
j:
	Fn11312(m, l0+36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 8
	goto k
l:
	Fn11312(m, l0+124)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 8
	goto m
n:
	Fn11312(m, l0+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 8
	goto o
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	i = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	if h&128 != 0 {
		goto E
	}
	Fn9438(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = 0
	goto q
E:
	Fn27978(m, c)
	a = m.M
	goto c
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = E
	N = *(*int64)(unsafe.Add(a, uint32(l0)+200))
	*(*int64)(unsafe.Add(a, uint32(d))) = N
	Fn11796(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto s
t:
	G = Fn9230(m, j, 3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = 0
	goto u
v:
	I = Fn9230(m, k, 3)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = 0
	goto w
x:
	Fn27978(m, l0)
	a = m.M
	goto y
}
func Fn5663(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5397(m, l0, l1, h, 9037432, b, b+8, b+6, b+12)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	c = Fn9459(m)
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
func Fn5700(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5397(m, l0, l1, h, 9099567, b, b+8, b+6, b+12)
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
	v = Fn5927(m, f, s, t, u)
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
	Fn9438(m, y)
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
	Fn9438(m, A)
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
	Fn5941(m, l0, l1, f, R)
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
	c = Fn9459(m)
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
func Fn6266(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, c, l, D, E, n, F, G, H, I, o, J int32
	var p, q, K, L, e, r, N, d, s, O, f, P, g, Q, t, R int32
	var S, T, i, U, j, u, V, W, X, k, v, Y, h, Z, aa, w int32
	var ab, ac, ad, x, y int32
	_, _ = S, ac
	z = m.G0
	b = z - 16
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if c == 0 {
		goto g
	}
	G = Fn11253(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if I&1 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if o == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(J+o)))
	if p != 0 {
		goto h
	}
i:
	K = Fn9563(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = K
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if r == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = N
	s = r * 24
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if O == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if P&64 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+308))
	if Q != 0 {
		goto k
	}
	t = 25549544
l:
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	S = Fn9569(m, b, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(i-8))) = 7
	*(*int32)(unsafe.Add(a, uint32(i-16))) = f
	U = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(i-12))) = U
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = g
	u = 6
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if V&64 == 0 {
		goto m
	}
	k = j
	v = u
n:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = v
	Y = *(*int32)(unsafe.Add(a, uint32(f)+24))
	h = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = h
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Z&64 != 0 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aa + 1
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = w
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = Fn11301(m, ab, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
e:
	x = 24
	y = s - x
	if y != 0 {
		d = d + x
		s = y
		goto j
	}
b:
	m.G0 = b + 16
	return
f:
	Fn9523(m)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
g:
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	if l != 0 {
		goto q
	}
r:
	n = 0
	Fn11869(m, n, 8491073, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
q:
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = *(*int32)(unsafe.Add(a, _consts[17]))
	if D == E {
		goto b
	}
	goto r
c:
	e = c + 132
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q != 0 {
		e = q
		goto d
	}
	goto i
k:
	t = 25549548
	goto l
m:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	k = X
	v = 262
	goto n
o:
	w = u
	goto p
}
func Fn6486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, U, V, W, X, Y, t, y, z, A, Z, d, B, aa, ab int32
	var o, ac, ad, h, i, ae, C, af, ag, D, ah, ai, aj, u, ak, al int32
	var am, an, c, E, ao, v, j, ap, F, G, p, w, H, k, x, I int32
	var aq, ar, J, as, K, L, at, l, f, au, q, av, aw, ax, N, ay int32
	var az, aA, O, aB, n, g, aC, r, aD, aE, aF, P int32
	var Q, s, R, S, aG, T int64
	_, _ = am, az
	e = m.G0
	b = (e - 448) & -64
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 60
	V = Fn9560(m, U, 8496025, b+32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if y == 10 {
		goto c
	}
	d = t
	B = y
d:
	if B&255 != 6 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ac != 0 {
		goto f
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(o)+12))
	i = Fn9485(m, h&-8+24)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 94489280513
	C = i + 16
	if h != 0 {
		goto h
	}
i:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(h+C))) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if ag != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 262
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	u = aj
l:
	ak = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if ak != 384 {
		goto m
	}
	c = b - -64
	E = u + 16
	base.MemoryCopy(m, c, E, int32(384))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	if Q != 0 {
		goto n
	}
o:
	L = 0
p:
	if L != 0 {
		goto q
	}
	O = b - -64
	base.MemoryCopy(m, E, O, int32(384))
	aB = m.G0
	n = aB - 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	g = 0
r:
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+g))) = uint8(r)
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+g+1))) = uint8(r)
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+g+2))) = uint8(r)
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*uint8)(unsafe.Add(a, uint32(aF+g+3))) = uint8(r)
	P = g + 4
	if 384 != P {
		g = P
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	m.G0 = e
	return
a:
	return
b:
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn6476(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = e
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	A = z + 8
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	d = A
	B = Z
	goto d
e:
	aa = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9536(m, aa, 1, 8789120, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = e
	return
f:
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(ad) < 2 {
		u = o
		goto l
	}
	goto g
h:
	base.MemoryCopy(m, C, o+16, h)
	goto i
j:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ah - 1
	goto k
m:
	al = *(*int32)(unsafe.Add(a, _consts[18]))
	am = Fn9980(m, al, 8736657, 0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	m.G0 = e
	return
n:
	v = c + 96
	j = c + 352
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	F = c - -64
	G = c + 72
	p = ao
	s = Q
	w = ap
s:
	H = v + w
	k = 256 - w
	R = base.I64_extend_i32_u(k)
	if uint64(s) <= uint64(R) {
		goto t
	}
	if k != 0 {
		goto u
	}
v:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ar + k
	S = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F))) = S + 128
	aG = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(G))) = aG + base.I64_extend_i32_u(base.B2i32(18446744073709551487 < uint64(S)))
	Fn27348(m, c, v)
	a = m.M
	J = 128
	base.MemoryCopy(m, v, c+224, J)
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	K = as - J
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	T = s - R
	if T != 0 {
		p = p + k
		s = T
		w = K
		goto s
	}
	goto o
t:
	x = base.I32_wrap_i64(s)
	if x != 0 {
		goto w
	}
x:
	I = c + 352
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + x
	L = 0
	goto p
w:
	base.MemoryCopy(m, H, p, x)
	goto x
u:
	base.MemoryCopy(m, H, p, k)
	goto v
q:
	at = m.G0
	l = at - 16
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b - -64
	f = 0
y:
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(au+f))) = uint8(q)
	av = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(av+f+1))) = uint8(q)
	aw = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aw+f+2))) = uint8(q)
	ax = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(ax+f+3))) = uint8(q)
	N = f + 4
	if 384 != N {
		f = N
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, _consts[18]))
	az = Fn9980(m, ay, 8590594, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	m.G0 = e
	return
}
func Fn6512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aW, b, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, j, y, d int32
	var a8, z, A, B, C, a9, k, e, ba, c, D, bb, E, bc, F, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, G, l, H, I, J, K, L int32
	var n, o, p, N, O, P, Q, R, S, T, U, f, V, W, g, X int32
	var Y, h, Z, aa, i, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, q, r, ay, az int32
	var aA, aB, aC, aD, aE, aF, s, t, aG, aH, aI, aJ, aK, aL, aM, u int32
	var v, aN, aO, aP, aQ, aR, aS, w, x, aT, aU, bn, bo, aV, bp, bq int32
	var br, bs, bt, bu int32
	var bv, bw int64
	_ = br
	aW = m.G0
	b = aW - 80
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 72
	aY = Fn9560(m, aX, 8531987, b+16)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a2 != 24 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 != 32 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = j&-8 + 24
	if uint32(y) < uint32(j) {
		goto g
	}
	d = Fn9485(m, y)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = 16
	B = d + A
	C = B + j
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(z)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bw = int64(*(*int32)(unsafe.Add(a, uint32(b)+64)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = m.G0
	c = ba - 32
	m.G0 = c
	D = 12
	bb = *(*int32)(unsafe.Add(a, uint32(k+D)))
	E = 8
	bc = *(*int32)(unsafe.Add(a, uint32(k+E)))
	F = 4
	bd = *(*int32)(unsafe.Add(a, uint32(k+F)))
	be = *(*int32)(unsafe.Add(a, uint32(e+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(e+A)))
	bi = *(*int32)(unsafe.Add(a, uint32(e+D)))
	bj = *(*int32)(unsafe.Add(a, uint32(e+E)))
	bk = *(*int32)(unsafe.Add(a, uint32(e+F)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	G = bl
	l = bm
	H = 857760878
	I = 1634760805
	J = 2036477234
	K = bb
	L = bd
	n = bi
	o = bj
	p = bk
	N = be
	O = bf
	P = bh
	Q = 1797285236
	R = bc
	S = bg
	T = 10
h:
	U = l + I
	f = 16
	V = base.I32_rotl(G^U, f)
	W = V + P
	g = 12
	X = base.I32_rotl(W^l, g)
	Y = X + U
	h = 8
	Z = base.I32_rotl(Y^V, h)
	aa = Z + W
	i = 7
	ab = base.I32_rotl(aa^X, i)
	ac = n + Q
	ad = base.I32_rotl(K^ac, f)
	ae = ad + N
	af = base.I32_rotl(ae^n, g)
	ag = af + ac
	ah = ab + ag
	ai = J + o
	aj = base.I32_rotl(R^ai, f)
	ak = aj + O
	al = base.I32_rotl(ak^o, g)
	am = al + ai
	an = base.I32_rotl(am^aj, h)
	ao = base.I32_rotl(ah^an, f)
	ap = H + p
	aq = base.I32_rotl(L^ap, f)
	ar = aq + S
	as = base.I32_rotl(ar^p, g)
	at = as + ap
	au = base.I32_rotl(at^aq, h)
	av = au + ar
	aw = ao + av
	ax = base.I32_rotl(aw^ab, g)
	q = ax + ah
	r = base.I32_rotl(q^ao, h)
	ay = r + aw
	az = base.I32_rotl(ad^ag, h)
	aA = az + ae
	aB = base.I32_rotl(aA^af, i)
	aC = aB + am
	aD = base.I32_rotl(aC^au, f)
	aE = aD + aa
	aF = base.I32_rotl(aE^aB, g)
	s = aF + aC
	t = base.I32_rotl(s^aD, h)
	aG = t + aE
	aH = ak + an
	aI = base.I32_rotl(aH^al, i)
	aJ = aI + at
	aK = base.I32_rotl(aJ^Z, f)
	aL = aK + aA
	aM = base.I32_rotl(aL^aI, g)
	u = aM + aJ
	v = base.I32_rotl(u^aK, h)
	aN = v + aL
	aO = base.I32_rotl(as^av, i)
	aP = aO + Y
	aQ = base.I32_rotl(aP^az, f)
	aR = aQ + aH
	aS = base.I32_rotl(aR^aO, g)
	w = aS + aP
	x = base.I32_rotl(w^aQ, h)
	aT = x + aR
	aU = T - 1
	if aU != 0 {
		G = v
		l = base.I32_rotl(ay^ax, i)
		H = u
		I = w
		J = s
		K = x
		L = t
		n = base.I32_rotl(aG^aF, i)
		o = base.I32_rotl(aN^aM, i)
		p = base.I32_rotl(aT^aS, i)
		N = aN
		O = aT
		P = aG
		Q = q
		R = r
		S = ay
		T = aU
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, uint32(c+28))) = x
	*(*int32)(unsafe.Add(a, uint32(c+24))) = r
	*(*int32)(unsafe.Add(a, uint32(c+20))) = t
	*(*int32)(unsafe.Add(a, uint32(c+16))) = v
	*(*int32)(unsafe.Add(a, uint32(c+12))) = q
	*(*int32)(unsafe.Add(a, uint32(c+8))) = s
	*(*int32)(unsafe.Add(a, uint32(c+4))) = u
	bn = Fn27449(m, B, a9, bv, k+16, bw, c)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	m.G0 = c + 32
	if bn != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bt)
b:
	m.G0 = b + 80
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn11865(m, 1, 9230632, b)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn6476(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
e:
	a3 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9536(m, a3, 2, 8748975, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
f:
	a6 = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9536(m, a6, 3, 8747333, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
i:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aV&64 != 0 {
		goto c
	}
	if aV&128 != 0 {
		goto j
	}
	Fn9438(m, d)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	bq = *(*int32)(unsafe.Add(a, _consts[18]))
	br = Fn9980(m, bq, 8590594, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
j:
	Fn27978(m, d)
	a = m.M
	goto c
}
func Fn6552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, y, b, z, A, B, C, D, e, E, F, h, G, H, I, J int32
	var f, o, i, j, p, k, q, r, c, s, t, u, K, v, L, N int32
	var O, P, Q, g, d, R, l, w, x int32
	_ = O
	n = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	A = Fn9560(m, z, 8702431, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == -1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e <= 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(h) < uint32(e) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = m.G0
	f = J - 16
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	if uint32(e-1) < uint32(h) {
		goto f
	}
	v = -1
g:
	if v == 0 {
		goto h
	}
i:
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	O = Fn9980(m, N, 8764208, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn6476(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
d:
	E = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9536(m, E, 2, 9211844, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	G = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9536(m, G, 1, 8773648, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = Fn9485(m, g&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	l = d + 16
	if g != 0 {
		goto k
	}
l:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*uint8)(unsafe.Add(a, uint32(x+l))) = uint8(w)
	goto b
f:
	o = h - 1
	i = I + o
	j = 0
	p = n
	k = n
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = 1
	s = int32(uint32((r^128-c)&((q-c)&(j-c)))>>8) & c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q | (0-s)&k
	t = p | s
	u = k + c
	if e != u {
		i = i - c
		j = j | r
		p = t
		k = u
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = o - K
	v = t - 1
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if 0 <= L {
		goto j
	}
	goto i
k:
	base.MemoryCopy(m, l, Q, g)
	goto l
}
func Fn6557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, d, v, w, x, y, z, j, l, n, o, A, e, p, B, C int32
	var i, D, E, f, g, F, q, G, H, r, I, J, K, h, L, N int32
	var O, P, Q, k, b, c, s, t int32
	var R, S, T, U, V, W, X, Y, Z, aa int64
	_ = O
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	w = Fn9560(m, v, 8389964, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if l == 10 {
		goto d
	}
	e = j
	p = l
e:
	if p&255 != 6 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if D != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	g = Fn9485(m, f&-8+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	q = g + 16
	if f != 0 {
		goto i
	}
j:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f+q))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if H != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 262
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	h = K
m:
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L != 52 {
		goto n
	}
	Q = m.G0
	k = 48
	b = Q - k
	m.G0 = b
	c = h + 16
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	s = h + 52
	V = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	t = h + k
	Fn27453(m, b, b, t, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(s))) = aa
	m.G0 = b + k
b:
	m.G0 = d + 16
	return
a:
	return
c:
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn6476(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	o = n + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	e = o
	p = A
	goto e
f:
	B = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn9536(m, B, 1, 8789120, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(E) < 2 {
		h = i
		goto m
	}
	goto h
i:
	base.MemoryCopy(m, q, i+16, f)
	goto j
k:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = I - 1
	goto l
n:
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	O = Fn9980(m, N, 8736657, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, X, b, z, Y, A, Z, aa, ab, ac, B, C, ad, D, ae, af int32
	var p, ag, ah, E, ai, aj, e, ak, al, am, an, ao, c, F, ap, aq int32
	var q, r, ar, G, s, H, i, j, as, I, at, au, J, t, K, u int32
	var h, av, k, aw, ax, L, ay, l, N, az, aA, aB, O, aC, P, aD int32
	var Q, R, n, aE, aF, S, v, w, d, T, U, aG, V, aH, aI, W int32
	var f, aJ, aK, aL, x, o, aM, g int32
	_ = ap
	y = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	if l0 == y {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1-16)))
	if z == 0 {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	A = 0
	Fn10032(m, z, l1, Y, b+16, 1, l2, A, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn11659(m, b+16)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if aa == 0 {
		g = y
		goto b
	}
	if l3 == 0 {
		g = 1
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1-24)))
	if B == 0 {
		goto d
	}
	if l2 == 0 {
		goto m
	}
	C = l2
n:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = 0
	Fn10032(m, B, l1, ad, b+16, 1, C, D, D)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if af != 0 {
		goto o
	}
	p = 25636024
p:
	ag = Fn11659(m, p)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	x = p
	o = ag
h:
	if x != b+16 {
		g = o
		goto b
	}
	Fn11796(m, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	g = o
b:
	m.G0 = b + 48
	return g
d:
	E = l1 - 56
	ai = Fn6635(m, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = Fn6636(m, b+4, E, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	if ak == -1 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = 0
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if az&4 != 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+(aD|l)<<2)))
	if Q == -1 {
		v = N
		goto e
	}
	R = Q
t:
	n = R + P
	aE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aE != l {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if aF != 0 {
		goto i
	}
	w = n
j:
	d = w
c:
	if d == 0 {
		goto u
	}
	if l3 == 2 {
		goto v
	}
	if l0 == 0 {
		f = d
		goto f
	}
	if l3 == 0 {
		f = d
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1-24)))
	if T == 0 {
		f = d
		goto f
	}
	if l2 == 0 {
		goto w
	}
	U = l2
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = 0
	Fn10032(m, T, l1, aG, b+16, 1, U, V, V)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if aI != 0 {
		goto y
	}
	W = 25636024
z:
	f = W
f:
	if l3 != 0 {
		goto A
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	x = f
	o = base.B2i32(aL != 1)
	goto h
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	C = b + 32
	goto n
o:
	p = b + 16
	goto p
q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Fn11870(m, an, l2, 3)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	g = 0
	goto b
r:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if F == 0 {
		goto B
	}
	q = F
C:
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(r+(ar|q)<<2)))
	if G == -1 {
		goto D
	}
	s = G + r
	H = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if H == c {
		u = s
		goto k
	}
	i = s
	j = H
E:
	as = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if as != q {
		goto g
	}
	if j == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+12))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if I != at {
		goto g
	}
	au = Fn27942(m, j+16, c+16, I)
	a = m.M
	if au == 0 {
		u = i
		goto k
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if J == -1 {
		goto F
	}
	t = J + r
	K = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if K != c {
		i = t
		j = K
		goto E
	}
	u = t
k:
	h = u
l:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if av != 1 {
		d = h
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if aw&64 != 0 {
		d = h
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		d = h
		goto c
	}
	Fn9438(m, k)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	d = h
	goto c
B:
	ap = Fn11765(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = aq
	goto C
D:
	h = 0
	goto l
F:
	h = 0
	goto l
e:
	w = v
	goto j
s:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(l) < uint32(aA) {
		goto G
	}
H:
	w = 0
	goto j
G:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	O = aB + l<<4
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if aC != 0 {
		v = O
		goto e
	}
	goto H
I:
	v = N
	goto e
i:
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if S != -1 {
		R = S
		goto t
	}
	goto I
u:
	g = 0
	goto b
v:
	g = 1
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	U = b + 32
	goto x
y:
	W = b + 16
	goto z
A:
	aJ = Fn11659(m, f)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	x = f
	o = aJ
	goto h
}
func Fn6645(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, c, E, af, p, ag, ah, F, ai, i, aj, ak, al, am, an, ao int32
	var ap, b, e, G, aq, ar, q, r, as, H, s, I, l, n, at, J int32
	var au, av, K, t, L, u, j, aw, k, ax, ay, az, aA, aB, N, O int32
	var aC, aD, P, aE, Q, R, d, g, aF, S, aG, v, w, aH, T, aI int32
	var x, y, aJ, U, f, V, aK, aL, z, A, aM, W, B, C, aN, X int32
	var h, Y, Z, D, aa, ab, ac, aO, aP, aQ, aR, aS, aT, aU, aV, o int32
	var aW, aX, ad, aY, aZ, a0, a1 int32
	_, _, _, _ = aq, aP, aT, a0
	ae = m.G0
	c = ae - 32
	m.G0 = c
	if l0 == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1-12)))
	if E == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	p = 0
	Fn10032(m, E, l1, af, p, 1, l2, p, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
g:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1-28))))
	if ah != 0 {
		goto l
	}
	i = l1 - 56
	aj = Fn6636(m, c+20, i, l2)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj == -1 {
		goto m
	}
	ao = Fn6635(m, i)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(ao)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if e != 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = Fn11311(m, b, aZ)
	a = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto b
	}
a:
	return
l:
	F = 0
	Fn11869(m, F, 8904310, F)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto b
m:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	Fn11870(m, am, l2, 5)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto b
n:
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if G == 0 {
		goto o
	}
	q = G
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(r+(as|q)<<2)))
	if H == -1 {
		goto q
	}
	s = H + r
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I == e {
		u = s
		goto h
	}
	l = s
	n = I
r:
	at = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if at != q {
		goto e
	}
	if n == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J != au {
		goto e
	}
	av = Fn27942(m, n+16, e+16, J)
	a = m.M
	if av == 0 {
		u = l
		goto h
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if K == -1 {
		goto s
	}
	t = K + r
	L = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if L != e {
		l = t
		n = L
		goto r
	}
	u = t
h:
	j = u
i:
	if j == 0 {
		goto f
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if aw == 12 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = Fn11308(m, b, aS)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
f:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if aV != 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if aW&64 != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	ad = aX - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto b
	}
	Fn9438(m, o)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto b
o:
	aq = Fn11765(m, e)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = ar
	goto p
q:
	j = 0
	goto i
s:
	j = 0
	goto i
t:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if ax == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	az = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB | 32
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	N = l1 - 36
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == -1 {
		goto u
	}
	P = O
v:
	aE = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = 4
	R = aE + P*12 + Q
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = aF & Q
	if S != 0 {
		goto w
	}
	if uint32(d) <= uint32(g) {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = g
	y = aI + g*24 + 8
x:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aJ != 0 {
		f = x
		goto j
	}
	U = x + 1
	if d != U {
		x = U
		y = y + 24
		goto x
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l1-32)))
	if Y&33554432 != 0 {
		goto y
	}
	ab = l1
	ac = Y
z:
	if ac&16777216 == 0 {
		goto A
	}
k:
	aP = Fn6647(m, i, b)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
B:
	Fn11796(m, c)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto f
u:
	Fn6646(m, b, i)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(N)))
	P = aD
	goto v
j:
	if uint32(d) <= uint32(f) {
		goto c
	}
	V = d - 1
	if S != 0 {
		goto C
	}
	if f == V {
		h = d
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = aL + f*24 + 32
	C = f + 1
D:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aN == 0 {
		goto E
	}
	h = C
d:
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	goto c
w:
	if uint32(d) <= uint32(g) {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = g
	w = aG + g<<4 + 8
F:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aH != 0 {
		f = v
		goto j
	}
	T = v + 1
	if d != T {
		v = T
		w = w + 16
		goto F
	}
	goto c
G:
	z = aK + f<<4 + 24
	A = f + 1
H:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aM == 0 {
		goto I
	}
	h = A
	goto d
C:
	if f == V {
		h = d
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto G
I:
	W = A + 1
	if W != d {
		z = z + 16
		A = W
		goto H
	}
	h = d
	goto d
E:
	X = C + 1
	if X != d {
		B = B + 24
		C = X
		goto D
	}
	h = d
	goto d
y:
	Z = i
J:
	D = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(D-32)))
	if aa&33554432 != 0 {
		Z = D - 56
		goto J
	}
	ab = D
	ac = aa
	goto z
A:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(ab-48))))
	if aO != 8 {
		goto B
	}
	goto k
	goto k
}
func Fn6646(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, w, x, f, g, y, q, z, h, i, A, r, d, s, B int32
	var C, t, j, e, D, E, k, l, F, u, G, n, o, H, v, p int32
	var I, J int32
	_ = I
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if w&4 != 0 {
		goto f
	}
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = z + b*24 + 8
	i = b
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if A != 0 {
		d = i
		goto a
	}
	r = i + 1
	if c != r {
		h = h + 24
		i = r
		goto g
	}
h:
	d = c
a:
	s = Fn11274(m, l0, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = s
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	t = 4
	j = C + s*12 + t
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if D&t != 0 {
		goto i
	}
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
d:
	I = Fn6647(m, l1, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	return
f:
	if uint32(c) <= uint32(b) {
		d = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = x + b<<4 + 8
	g = b
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != 0 {
		d = g
		goto a
	}
	q = g + 1
	if c != q {
		f = f + 16
		g = q
		goto k
	}
	goto h
c:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	goto d
e:
	p = e
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = 0
	o = G + 8
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if H != 0 {
		p = n
		goto b
	}
	v = n + 1
	if e != v {
		n = v
		o = o + 24
		goto l
	}
	goto e
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	l = E + 8
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if F != 0 {
		p = k
		goto b
	}
	u = k + 1
	if e != u {
		k = u
		l = l + 16
		goto n
	}
	goto e
i:
	if e != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto d
}
func Fn6647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aY, d, ag, ah, ai, aj, ak, al, am, aZ, an, a0, a1, ao, x, ap int32
	var aq, a2, ar, g, s, h, a3, as, C, a4, D, E, a5, at, F, a6 int32
	var G, H, a7, au, y, av, a8, aw, ax, a9, i, ay, t, u, j, ba int32
	var az, bb, I, J, bc, aA, bd, K, L, be, aB, z, aC, k, A, bf int32
	var bg, bh, aD, bi, bj, e, f, bk, aE, bl, N, O, bm, aF, aG, bn int32
	var P, Q, bo, aH, l, bp, R, bq, br, aI, v, aJ, b, n, bs, aK int32
	var bt, S, T, bu, aL, bv, U, V, bw, aM, c, aN, bx, by, W, X int32
	var bz, aO, Y, Z, bA, aP, o, aQ, w, p, bB, aR, aa, bC, ab, ac int32
	var bD, aS, ad, bE, ae, af, bF, aT, B, aU, bG, aV, aW, bH, q, aX int32
	var r int32
	_ = bp
	aY = m.G0
	d = aY - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag&33554432 != 0 {
		goto o
	}
	al = l0
	am = ag
p:
	if am&16777216 != 0 {
		goto i
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(al)+8)))
	if aZ == 8 {
		goto i
	}
	r = -1
a:
	m.G0 = d + 16
	return r
o:
	ah = l0
q:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = ai - 56
	ak = *(*int32)(unsafe.Add(a, uint32(ai-32)))
	if ak&33554432 != 0 {
		ah = aj
		goto q
	}
	al = aj
	am = ak
	goto p
i:
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if an == -1 {
		goto r
	}
	ao = an
s:
	x = 0
	ap = 12
	aq = d + 8
	a2 = *(*int32)(unsafe.Add(a, _consts[19]))
	ar = 4
	g = a2 + ao*ap + ar
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = a3 & ar
	if as != 0 {
		goto t
	}
	F = 3
	if uint32(s) <= uint32(h) {
		i = F
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = h
	H = a6 + h*24 + 8
u:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a7 != 0 {
		y = G
		av = F
		goto j
	}
	au = G + 1
	if s != au {
		G = au
		H = H + 24
		goto u
	}
	i = F
b:
	ay = i
v:
	if ay != 1 {
		r = x
		goto a
	}
w:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = ba & 4
	if az != 0 {
		goto x
	}
	if uint32(u) <= uint32(j) {
		k = t
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = j
	L = bd + j*24 + 8
y:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if be != 0 {
		z = K
		goto k
	}
	aB = K + 1
	if u != aB {
		K = aB
		L = L + 24
		goto y
	}
	k = t
c:
	A = k
z:
	if A == 0 {
		goto l
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if bf != 12 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+8)))
	if bh == 0 {
		goto A
	}
l:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bi == 0 {
		r = x
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+16)))
	if bj != 0 {
		r = x
		goto a
	}
A:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = bk & 4
	if aE == 0 {
		goto B
	}
	aG = 3
	if uint32(e) <= uint32(f) {
		v = aG
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	P = f
	Q = bn + f<<4 + 8
C:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bo != 0 {
		l = P
		goto h
	}
	aH = P + 1
	if e != aH {
		P = aH
		Q = Q + 16
		goto C
	}
	v = aG
g:
	aJ = v
D:
	if aJ == 3 {
		goto E
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aK = bs & 4
	if aK != 0 {
		goto F
	}
	if uint32(b) <= uint32(n) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = n
	V = bv + n*24 + 8
G:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bw != 0 {
		c = U
		goto m
	}
	aM = U + 1
	if b != aM {
		U = aM
		V = V + 24
		goto G
	}
d:
	aQ = d + 8
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = bB & 4
	if aR != 0 {
		goto H
	}
	ad = 3
	if uint32(w) <= uint32(p) {
		q = ad
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = p
	af = bE + p*24 + 8
I:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bF != 0 {
		B = ae
		aU = ad
		goto n
	}
	aT = ae + 1
	if w != aT {
		ae = aT
		af = af + 24
		goto I
	}
	q = ad
e:
	aX = q
J:
	if aX == 1 {
		goto w
	}
	r = x
	goto a
r:
	Fn6646(m, l1, l0)
	a = m.M
	a0 = m.ExcPending
	if a0 == 0 {
		a1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		ao = a1
		goto s
	}
	return 0
j:
	if uint32(s) <= uint32(y) {
		i = av
		goto b
	}
	if as != 0 {
		goto K
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = a8 + y*24
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+20))
	if ax != 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9
M:
	i = 2
	goto b
t:
	C = 3
	if uint32(s) <= uint32(h) {
		i = C
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = h
	E = a4 + h<<4 + 8
N:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if a5 != 0 {
		y = D
		av = C
		goto j
	}
	at = D + 1
	if s != at {
		D = at
		E = E + 16
		goto N
	}
	i = C
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(aq))) = y
	goto M
L:
	*(*int32)(unsafe.Add(a, uint32(d+ap))) = ax
	ay = 1
	goto v
k:
	if uint32(u) <= uint32(z) {
		k = t
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if az != 0 {
		goto O
	}
	k = aC + z*24
	goto c
x:
	if uint32(u) <= uint32(j) {
		k = t
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	I = j
	J = bb + j<<4 + 8
P:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bc != 0 {
		z = I
		goto k
	}
	aA = I + 1
	if u != aA {
		I = aA
		J = J + 16
		goto P
	}
	k = t
	goto c
O:
	A = aC + z<<4
	goto z
h:
	bp = base.B2i32(uint32(e) <= uint32(l))
	if uint32(e) <= uint32(l) {
		goto Q
	}
	R = 2
R:
	if aE != 0 {
		v = R
		goto g
	}
	if uint32(e) <= uint32(l) {
		v = R
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	br = *(*int32)(unsafe.Add(a, uint32(bq+l*24)+20))
	if br != 0 {
		goto S
	}
	aI = 2
T:
	v = aI
	goto g
B:
	if uint32(e) <= uint32(f) {
		l = f
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = f
	O = bl + f*24 + 8
U:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bm != 0 {
		l = N
		goto h
	}
	aF = N + 1
	if e != aF {
		N = aF
		O = O + 24
		goto U
	}
	aJ = 3
	goto D
Q:
	R = 3
	goto R
S:
	aI = 1
	goto T
E:
	r = -1
	goto a
m:
	if uint32(b) <= uint32(c) {
		goto d
	}
	aN = b - 1
	if aK != 0 {
		goto V
	}
	if c == aN {
		o = b
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = by + c*24 + 32
	Z = c + 1
W:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bA == 0 {
		goto X
	}
	o = Z
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	goto d
F:
	if uint32(b) <= uint32(n) {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	S = n
	T = bt + n<<4 + 8
Y:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bu != 0 {
		c = S
		goto m
	}
	aL = S + 1
	if b != aL {
		S = aL
		T = T + 16
		goto Y
	}
	goto d
Z:
	W = bx + c<<4 + 24
	X = c + 1
aa:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bz == 0 {
		goto ab
	}
	o = X
	goto f
V:
	if c == aN {
		o = b
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	goto Z
ab:
	aO = X + 1
	if aO != b {
		W = W + 16
		X = aO
		goto aa
	}
	o = b
	goto f
X:
	aP = Z + 1
	if aP != b {
		Y = Y + 24
		Z = aP
		goto W
	}
	o = b
	goto f
n:
	if uint32(w) <= uint32(B) {
		q = aU
		goto e
	}
	if aR != 0 {
		goto ac
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aV = bG + B*24
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+20))
	if aW != 0 {
		goto ad
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH
ae:
	q = 2
	goto e
H:
	aa = 3
	if uint32(w) <= uint32(p) {
		q = aa
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ab = p
	ac = bC + p<<4 + 8
af:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if bD != 0 {
		B = ab
		aU = aa
		goto n
	}
	aS = ab + 1
	if w != aS {
		ab = aS
		ac = ac + 16
		goto af
	}
	q = aa
	goto e
ac:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = B
	goto ae
ad:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aW
	aX = 1
	goto J
}
func Fn6718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, N, b, h, O, P, Q, p, i, z, R, S, q, T, A, r int32
	var s, t, U, j, B, C, D, E, c, V, f, W, F, X, Y, d int32
	var u, Z, g, e, v, k, G, H, l, I, w, aa, J, ab, x, ac int32
	var n, o, ad, ae, K, af, ag, L int32
	y = 0
	N = m.G0
	b = N - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	P = Fn9560(m, O, 8495975, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto d
	}
	p = h - 4152
	i = *(*int32)(unsafe.Add(a, uint32(p)))
	if i == 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(h-4148)))
	if S != 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(h-4128)))
	if q == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)))
	if T != 23125776 {
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	r = b + 28
	s = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if s == A {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if t == 0 {
		goto e
	}
	if r == 0 {
		D = t
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)+60))
	B = U
	C = t
j:
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	D = C
i:
	E = D
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c == 0 {
		goto l
	}
	f = Fn9485(m, c&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	F = f + 16
	if c != 0 {
		goto m
	}
n:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(c+F))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	g = Y
	e = f
	v = 22
f:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	H = base.B2i32(k != 0) & base.B2i32(uint32(k) < uint32(G))
	if H != 0 {
		goto o
	}
	l = g + 16
p:
	if H != 0 {
		goto q
	}
	I = 0
r:
	w = G + I
	if v&64 != 0 {
		n = w
		o = l
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	J = aa - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		n = w
		o = l
		goto c
	}
	Fn9438(m, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	n = w
	o = l
c:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = Fn7854(m, o, n, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	ag = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ag&64 != 0 {
		goto s
	}
	L = 262
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
d:
	m.G0 = b + 32
	return
a:
	return
h:
	z = 0
	Fn11869(m, z, 8894106, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
g:
	ac = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = ac
	o = x + 16
	goto c
b:
	d = *(*int32)(unsafe.Add(a, uint32(h-4160)))
	if d == 0 {
		x = i
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if u&64 != 0 {
		g = i
		e = d
		v = u
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = Z + 1
	g = i
	e = d
	v = u
	goto f
e:
	j = 0
	if r == j {
		E = j
		goto k
	}
	B = j
	C = j
	goto j
l:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	x = V
	goto g
m:
	base.MemoryCopy(m, F, E, c)
	goto n
o:
	l = g + k + 17
	goto p
q:
	I = k ^ -1
	goto r
s:
	L = 6
	goto t
}
func Fn6774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, c, w, x, y, z, A, B, C, D, E, e, F, G, k, H int32
	var I, J, h, K, L, N, l, O, i, P, Q, R, S, T, U, j int32
	var n, o, V, p, q, W, X, Y, r, b, Z, aa, f, ab, ac, ad int32
	var ae, af, s, ag, t, ah, ai, g, aj, ak, al, am, u, an, ao, d int32
	_ = P
	v = m.G0
	c = v - 32
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if w&8 != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, _consts[20]))
	if D != E {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	u = 0
	an = Fn6772(m, l1, 1, base.B2i32(am != u), u)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	d = an
c:
	m.G0 = c + 32
	return d
g:
	x = int32(*(*int8)(unsafe.Add(a, uint32(l1)+108)))
	y = int32(*(*int8)(unsafe.Add(a, uint32(l1)+109)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	A = Fn6783(m, l1, x, y, z, 0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		d = A
		goto c
	}
b:
	return 0
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if e != 0 {
		goto i
	}
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if I != 0 {
		goto k
	}
l:
	h = -1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	L = Fn9237(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		d = h
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(l)+16))
	i = 0
	P = Fn11432(m, l, O, l1+104, 8818792, 14, c+16, i, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	switch R {
	case 0:
		d = h
		goto c
	default:
	case 6:
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	j = c + 16
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if n == 10 {
		goto n
	}
	p = j
	q = n
o:
	switch q&255 - 2 {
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
	case 8, 9, 13, 15:
		goto x
	case 10:
		goto y
	case 11:
		goto z
	case 12:
		goto A
	case 14:
		goto B
	case 16:
		goto C
	case 17:
		goto D
	default:
		r = 8710061
	}
E:
	b = r
a:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	Fn11871(m, 8920168, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	Fn11796(m, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	d = h
	goto c
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	k = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto d
	}
	Fn9438(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = 0
	goto j
k:
	Fn11796(m, l1+56)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
	goto l
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if f == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = ad + 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if ae&64 != 0 {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	s = af - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto e
	}
	Fn9438(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
e:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = t
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ah == t {
		goto f
	}
G:
	Fn11796(m, l1+56)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if aj&64 == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = g
	Fn11796(m, c+16)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = 0
	goto c
C:
	r = 8704188
	goto E
q:
	b = 8779819
	goto a
p:
	b = 8799752
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b = 8493834
	goto a
B:
	b = 8894789
	goto a
A:
	b = 8890053
	goto a
u:
	b = 8414624
	goto a
z:
	b = 8837936
	goto a
y:
	b = 8838188
	goto a
w:
	b = 8868385
	goto a
t:
	b = 8757634
	goto a
s:
	b = 8493975
	goto a
r:
	b = 8459706
	goto a
v:
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b = Y + 16
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = V
	goto o
F:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ab == 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = ac + 1
	goto G
H:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak + 1
	goto I
}
func Fn6856(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, D, E, F, o, G, j, H, e, g, I, p, k, q, r int32
	var s, t, u, b, c, v, w, J, K, h, x, i, y, L, z, N int32
	var l, O, n, A, P, B, C, Q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = Fn11536(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 0 {
		goto d
	}
	o = d - 16
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G != 0 {
		goto b
	}
	j = d - 8
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= H {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if 0 < e {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	*(*int32)(unsafe.Add(a, uint32(d-12))) = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if w != 0 {
		goto f
	}
g:
	Fn11315(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	return
a:
	return
d:
	Fn9523(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	g = Fn9499(m, e, 16, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d-12))) = g
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = e & 7
	if p != 0 {
		goto h
	}
	u = g
i:
	if uint32((e-1)&268435455) < 7 {
		goto c
	}
	b = u
j:
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b+120))) = c
	*(*int32)(unsafe.Add(a, uint32(b+104))) = c
	*(*int32)(unsafe.Add(a, uint32(b+88))) = c
	*(*int32)(unsafe.Add(a, uint32(b+72))) = c
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c
	*(*int32)(unsafe.Add(a, uint32(b+40))) = c
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	v = b + 128
	if v != g+e<<4 {
		b = v
		goto j
	}
	goto c
h:
	k = g
	q = p
k:
	r = 1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = r
	s = k + 16
	t = q - r
	if t != 0 {
		k = s
		q = t
		goto k
	}
	u = s
	goto i
f:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	h = K
	x = w
	i = 0
l:
	y = h + 8
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if L != 0 {
		goto m
	}
	B = i
n:
	C = x - 1
	if C != 0 {
		h = h + (J<<1&8 ^ 24)
		x = C
		i = B
		goto l
	}
	goto g
m:
	z = 4
	N = *(*int32)(unsafe.Add(a, uint32(h+z)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(d-12)))
	n = O + i<<(uint(z)%32)
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if A&65280 != 0 {
		goto o
	}
p:
	B = i + 1
	goto n
o:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P + 1
	goto p
}
func Fn6965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, g, i, j, k, x, y, l, z, n, A, B, C int32
	var D, f, E, F, G, H, d, e, I, c, J, K, h, L, N, O int32
	var P, Q, o, R, p, S, q, T, r, U, s, V, t, W, X int32
	var Y int64
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = g - 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(g-84)))
	l = *(*int32)(unsafe.Add(a, uint32(j+y*40)))
	z = *(*int32)(unsafe.Add(a, uint32(l)+64))
	n = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if n != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g-76))))
	if B&8 != 0 {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if D == 6 {
		goto l
	}
	G = Fn11646(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
f:
	e = Fn6960(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(g-8)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if J&64 == 0 {
		goto m
	}
n:
	h = 16
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = Fn11779(m, e+h, L, d+h, N, c+h, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o&64 != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	p = R - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	if o&128 != 0 {
		goto o
	}
	Fn9438(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	r = T - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto c
	}
	if q&128 != 0 {
		goto p
	}
	Fn9438(m, e)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&64 != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	t = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	if s&128 != 0 {
		goto q
	}
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	Fn11796(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
e:
	m.G0 = b + 16
	return
g:
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto e
	}
a:
	return
h:
	k = 0
	Fn11869(m, k, 8922423, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
i:
	m.T0[n].(func(*base.Module, int32, int32))(m, l, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	Y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Y
	goto e
l:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		d = f
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	d = f
	goto f
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	goto n
o:
	Fn27978(m, d)
	a = m.M
	goto b
p:
	Fn27978(m, e)
	a = m.M
	goto c
q:
	Fn27978(m, c)
	a = m.M
	goto d
}
func Fn6986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, t, u, b, v, j, w, k, x, l, y, z, A, B, C int32
	var D, n, o, E, e, F, G, f, H, I, g, J, K, p, L, N int32
	var d, q, O, P, h, i, Q, r, R int32
	var S, T, U int64
	s = m.G0
	c = s - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if v == -1 {
		goto e
	}
	k = b - 80
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 48
	return
d:
	Fn9523(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	return
e:
	j = 0
	Fn11869(m, j, 8922423, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
h:
	z = *(*int32)(unsafe.Add(a, uint32(b-84)))
	A = *(*int32)(unsafe.Add(a, uint32(b-88)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	S = *(*int64)(unsafe.Add(a, uint32(b-72)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	D = *(*int32)(unsafe.Add(a, uint32(b-120)))
	T = *(*int64)(unsafe.Add(a, uint32(b-116)))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	n = b - 40
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if E&4 == 0 {
		g = o
		goto c
	}
	e = Fn9469(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, e, G, int32(156))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if H&64 != 0 {
		g = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
	g = e
c:
	J = *(*int32)(unsafe.Add(a, uint32(b-28)))
	K = *(*int32)(unsafe.Add(a, uint32(b-32)))
	p = 0
	Fn10032(m, g, J, K, l1, 3, c, p, p)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch N {
	case 0:
		goto i
	default:
		goto a
	case 10:
		goto j
	}
f:
	l = b + -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if y != 0 {
		goto h
	}
	goto g
j:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q - 1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if r&65280 == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
k:
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l1))) = U
	Fn9481(m, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, c, C, D, k, l, n, d, E, F, o, p, G, H, e int32
	var I, q, J, K, L, f, g, N, O, r, s, t, h, P, Q, u int32
	var v, R, S, T, U, V, W, X, i, w, x, y, Y, Z, aa, ab int32
	var j, z, A int32
	_, _ = G, R
	B = m.G0
	b = B - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto d
	}
	k = 262
e:
	l = c
	n = k
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto h
	}
	o = 262
i:
	p = o
j:
	*(*int32)(unsafe.Add(a, _consts[21])) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, _consts[22])) = b + 16
	*(*int32)(unsafe.Add(a, _consts[23])) = b
	G = Fn10030(m, 25552224, 25552272)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e&254 != 2 {
		y = e
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if I == 0 {
		goto k
	}
	f = e
l:
	if f&255 != 2 {
		y = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g == 0 {
		goto m
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if O&64 != 0 {
		goto n
	}
	r = 262
o:
	s = g
	t = r
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if Q&64 != 0 {
		goto r
	}
	u = 262
s:
	v = u
t:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	R = Fn10030(m, 25552224, 25552272)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T == 4 {
		goto u
	}
	V = Fn11633(m, b, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	i = V
v:
	if 0 <= i {
		goto w
	}
	w = 1
x:
	if i != 0 {
		goto y
	}
	x = 0
z:
	A = x
A:
	m.G0 = b + 48
	return A
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = C
	n = 4
	goto f
d:
	k = 6
	goto e
g:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E
	p = 4
	goto j
h:
	o = 6
	goto i
a:
	return 0
b:
	if y&255 == 4 {
		goto B
	}
	Z = Fn11633(m, b, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	j = Z
C:
	z = 0
	A = base.B2i32(z < j) - base.B2i32(j < z)
	goto A
k:
	q = 0
	Fn8924(m, q, 8192, 8632865, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 1
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	f = L
	goto l
m:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	s = N
	t = 4
	goto p
n:
	r = 6
	goto o
q:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	v = 4
	goto t
r:
	u = 6
	goto s
u:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	i = U
	goto v
w:
	w = -1
	goto x
y:
	x = w
	goto z
B:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	j = Y
	goto C
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, N, s, e, t, u, b, v, g, w, x, h, i, f, y int32
	var z, A, c, B, q, O, C, D, P, E, Q, R, F, S, G, T int32
	var U, H, V, W, j, I, J, r, K, k, l, p, L, X, n, Y int32
	o = 0
	d = Fn9485(m, l1&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = d + 16
	if l1 == s {
		n = o
		goto a
	}
	t = l0
	u = l1
	b = o
	v = o
	g = o
h:
	w = t
	x = u
	h = v
i:
	i = w
	f = 1 - x
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y == 61 {
		goto k
	}
	c = int32(*(*int16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[25]))))
	if l2 == 0 {
		goto l
	}
	if c == -1 {
		goto e
	}
	if c == -2 {
		goto b
	}
	B = 0
	if h == B {
		q = B
		goto f
	}
b:
	Fn9438(m, d)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		return 0
	}
g:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(Y)
	return d
c:
	if p&3 == 1 {
		goto m
	}
	L = 0
n:
	if L != 0 {
		goto b
	}
	if l2 == 0 {
		n = k
		goto a
	}
	if l == 0 {
		n = k
		goto a
	}
	if 2 < uint32(l) {
		goto b
	}
	if (l+p)&3 == 0 {
		n = k
		goto a
	}
	goto b
o:
	k = b
	l = h
	p = g
	goto c
k:
	z = 1
	A = h + z
	if f != 0 {
		w = i + z
		x = 0 - f
		h = A
		goto i
	}
	k = b
	l = A
	p = g
	goto c
e:
	r = 1
	K = f + r
	if K != r {
		i = i + r
		f = K
		goto j
	}
	goto o
f:
	switch g&3 - 1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
	}
	O = c << 2
	*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(O)
	j = b
d:
	I = 1
	J = g + I
	if f != 0 {
		t = i + I
		u = 0 - f
		b = j
		v = q
		g = J
		goto h
	}
	k = j
	l = q
	p = J
	goto c
s:
	q = h
	goto f
l:
	if 0 <= c {
		goto s
	}
	goto e
r:
	H = b + e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	W = V | c
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(W)
	j = b + 1
	goto d
q:
	F = b + 1
	S = c << 6
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(S)
	G = b + e
	T = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	U = T | int32(uint32(c)>>2)
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(U)
	j = F
	goto d
p:
	C = b + 1
	D = 4
	P = c << (uint(D) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(P)
	E = b + e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	R = Q | int32(uint32(c)>>(uint(D)%32))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(R)
	j = C
	goto d
m:
	L = l2
	goto n
}
func Fn7346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, ab, c, ac, A, ad, d, ae, B, C, af, D, e, E, ag, ah int32
	var b, f, ai, F, G, aj, H, g, I, ak, al, q, r, J, am, an int32
	var s, t, ao, K, u, L, h, i, ap, N, aq, ar, O, v, P, w int32
	var x, j, as, at, y, au, av, Q, aw, ax, R, S, T, U, V, ay int32
	var az, aA, aB, aC, aD, aE, z, W, aF, aG, aH, aI, aJ, X, aK, Y int32
	var Z, aa, k, l, n, o, aL int32
	_, _, _, _ = am, av, aG, aI
	p = 0
	ab = m.G0
	c = ab - 32
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ac != 2 {
		goto k
	}
	d = l0 + 48
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ae != 6 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 0 {
		e = D
		goto e
	}
	b = 0
m:
	f = l0 - -64
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ai != 6 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H != 0 {
		g = H
		goto f
	}
	q = 0
o:
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto q
	}
	s = J
r:
	t = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	K = *(*int32)(unsafe.Add(a, uint32(t+(ao|s)<<2)))
	if K == -1 {
		goto s
	}
	u = K + t
	L = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if L == b {
		w = u
		goto g
	}
	h = u
	i = L
t:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ap != s {
		goto d
	}
	if i == 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if N != aq {
		goto d
	}
	ar = Fn27942(m, i+16, b+16, N)
	a = m.M
	if ar == 0 {
		w = h
		goto g
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if O == -1 {
		goto u
	}
	v = O + t
	P = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if P != b {
		h = v
		i = P
		goto t
	}
	w = v
g:
	x = w
h:
	if x == 0 {
		goto v
	}
	j = q + 16
	as = Fn8907(m, j)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	if as != 0 {
		goto w
	}
	y = b + 16
	au = Fn27748(m, y, j)
	a = m.M
	if au == 0 {
		goto x
	}
	aC = Fn7435(m, y, j, 1024, 0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto y
	}
	aE = m.G0
	z = aE - 16
	m.G0 = z
	W = Fn27732(m, y, z+12, 25709156, 25709160, 1)
	a = m.M
	if W == -1 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, _consts[27]))
	aG = Fn27728(m, W, aF)
	a = m.M
A:
	m.G0 = z + 16
i:
	aH = *(*int32)(unsafe.Add(a, _consts[26]))
	aI = Fn11308(m, aH, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	Y = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = Y
b:
	m.G0 = c + 32
	return
c:
	Fn9525(m, o, n, 0, l, k)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto b
k:
	A = 2
	Fn9524(m, A, A)
	a = m.M
	ad = m.ExcPending
	if ad == 0 {
		k = p
		l = p
		n = p
		o = 1
		goto c
	}
a:
	return
j:
	k = Z
	l = 16
	n = aa
	o = 9
	goto c
e:
	E = 16
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = Fn27955(m, e+E)
	a = m.M
	if ag == ah {
		b = e
		goto m
	}
	k = d
	l = E
	n = 1
	o = 9
	goto c
l:
	B = 1
	C = Fn9542(m, d, B)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C != 0 {
		e = C
		goto e
	}
	Z = d
	aa = B
	goto j
f:
	I = 16
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = Fn27955(m, g+I)
	a = m.M
	if ak == al {
		q = g
		goto o
	}
	k = f
	l = I
	n = 2
	o = 9
	goto c
n:
	F = 2
	G = Fn9542(m, f, F)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if G == 0 {
		Z = f
		aa = F
		goto j
	}
	g = G
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
q:
	am = Fn11765(m, b)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = an
	goto r
s:
	x = 0
	goto h
u:
	x = 0
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	X = 2
	Fn8924(m, 0, X, 9283630, c+16)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Y = X
	goto B
x:
	av = 25492672
	Q = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = 63
	*(*int32)(unsafe.Add(a, _consts[28])) = Q & 511
	aw = Fn12067(m, j, (Q^-1)&438)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != -1 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[29]))
	S = *(*int32)(unsafe.Add(a, _consts[30]))
	if S == 0 {
		goto C
	}
	U = S
D:
	if uint32(R) <= 76 {
		goto E
	}
	V = 0
F:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[31]))))
	az = *(*int32)(unsafe.Add(a, uint32(U)+20))
	aA = Fn27816(m, ay+24457136, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	Fn8924(m, 0, 2, 8580213, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto i
C:
	T = 25709480
	*(*int32)(unsafe.Add(a, _consts[30])) = T
	U = T
	goto D
E:
	V = R
	goto F
z:
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	goto A
}
func Fn7409(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, K, g, L, q, r, N, s, h, t, O, P, u, o, Q int32
	var R, v, w, S, x, y, z, A, B, C, T, f, D, E, F, G int32
	var b, c, d, e, U, V, W, X, Y, i, Z, H, I, aa, j, p int32
	var J, k, ab, ac, ad, ae, af int32
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-5) <= 4294967292 {
		goto h
	}
	g = l0 + 48
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L != 6 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		h = s
		goto e
	}
	u = 0
j:
	o = l0 - -64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto k
	}
	v = 2
	w = Fn9542(m, o, v)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if w != 0 {
		x = w
		goto f
	}
	b = o
	c = 9
	d = 4
	e = v
b:
	Fn9525(m, c, e, 0, d, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return
c:
	J = 16
	k = Fn9264(m, u+J, x+J, p|8, 0, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn9209(m, j)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if k == 0 {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(l1))) = ad
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(k)+64)))
	af = ae | 16
	*(*uint16)(unsafe.Add(a, uint32(k)+64)) = uint16(af)
	return
d:
	Fn9208(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	if H != 0 {
		j = H
		p = i
		goto c
	}
	I = Fn9266(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = I
	j = I
	p = i
	goto c
m:
	Fn9208(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, _consts[33]))
	X = Fn11503(m, E, 8435288, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	j = X
	p = f
	goto c
h:
	Fn9524(m, 2, 4)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = l
		c = 1
		d = l
		e = l
		goto b
	}
a:
	return
e:
	t = 16
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	P = Fn27955(m, h+t)
	a = m.M
	if O == P {
		u = h
		goto j
	}
	b = g
	c = 9
	d = t
	e = 1
	goto b
i:
	q = 1
	r = Fn9542(m, g, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto e
	}
	b = g
	c = 9
	d = 16
	e = q
	goto b
f:
	if n == 2 {
		goto n
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y == 3 {
		f = 1
		goto g
	}
	z = 2
	if y != z {
		goto o
	}
	f = 0
g:
	D = 4
	if n != D {
		i = f
		goto d
	}
	E = l0 + 96
	F = 9
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if G == F {
		goto m
	}
	if G == 1 {
		i = f
		goto d
	}
	b = E
	c = F
	d = 15
	e = D
	goto b
k:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	x = R
	goto f
n:
	i = 0
	goto d
o:
	A = 3
	B = l0 + 80
	C = Fn9545(m, B, A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if C != 2 {
		f = base.B2i32(C != 0)
		goto g
	}
	b = B
	c = 9
	d = z
	e = A
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn7911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, F, b, d, G, u, H, I, v, w, J, K, g, k, l, e int32
	var L, x, N, O, y, z, P, Q, h, n, o, f, R, A, S, T int32
	var B, U, V, p, q, r, W, i, j, C, D, E, X, s, t, Y int32
	var Z int32
	c = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch G - 6 {
	case 0:
		g = l1
		k = d
		l = c
		goto b
	case 1:
		goto g
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if u&65280 != 0 {
		goto h
	}
i:
	v = b + 32
	w = Fn9554(m, v, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if w != 0 {
		g = v
		k = w
		l = c
		goto b
	}
	Fn9530(m, 1, 26, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	C = b + 32
	D = l2
	E = l3
j:
	Fn11796(m, C)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	s = D
	t = E
k:
	if b+16 == s {
		goto l
	}
m:
	if t == b {
		goto n
	}
e:
	m.G0 = b + 48
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch L - 6 {
	case 0:
		h = l2
		n = e
		o = c
		goto c
	case 1:
		goto o
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	if x&65280 != 0 {
		goto p
	}
q:
	y = b + 16
	z = Fn9554(m, y, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z != 0 {
		h = y
		n = z
		o = c
		goto c
	}
	Fn9530(m, 2, 26, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = b + 16
	j = l3
f:
	if g != b+32 {
		s = i
		t = j
		goto k
	}
	C = g
	D = i
	E = j
	goto j
g:
	g = l1
	k = 0
	l = d
	goto b
h:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I + 1
	goto i
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	switch R - 6 {
	case 0:
		p = l3
		q = f
		r = c
		goto d
	case 1:
		goto r
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	S = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if A&65280 != 0 {
		goto s
	}
t:
	B = Fn9554(m, b, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B != 0 {
		p = b
		q = B
		r = 0
		goto d
	}
	Fn9530(m, 3, 26, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = h
	j = b
	goto f
o:
	h = l2
	n = 0
	o = e
	goto c
p:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = O + 1
	goto q
d:
	Fn7910(m, l0, l, k, o, n, r, q, 0, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	i = h
	j = p
	goto f
r:
	p = l3
	q = 0
	r = f
	goto d
s:
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T + 1
	goto t
l:
	Fn11796(m, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
n:
	Fn11796(m, t)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7938(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, E, c, l, F, n, G, j, H, I, o, p, J, q, r, s int32
	var t, K, k, f, b, L, u, v, w, x, y, z, N, A, O, d int32
	var B, P, Q, R, g, S, T, e, U, C, V, W, h, X, D int32
	i = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	l = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != l {
		goto e
	}
	j = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto f
	}
	o = 1
	p = Fn9542(m, j, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p != 0 {
		k = p
		goto c
	}
	q = j
	r = 9
	s = o
	t = 4
g:
	Fn9525(m, r, s, 0, t, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	m.G0 = c + 16
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	b = Fn9485(m, f&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	if f != 0 {
		goto i
	}
	d = i
j:
	B = b + 16
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(B+d))) = uint8(P)
	if uint32(f) <= uint32(d) {
		goto k
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Q&64 != 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R != 1 {
		goto d
	}
	g = Fn9490(m, b, 1, d, 24)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T & -513
	h = g
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if X&64 != 0 {
		goto l
	}
	D = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto h
e:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		q = i
		r = l
		s = i
		t = 0
		goto g
	}
a:
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	k = I
	goto c
i:
	u = 16
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	v = Fn7543(m, 0, k+u, f, c+12, c+8)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	y = 63
	if 255 < uint32(v) {
		goto o
	}
	z = v
p:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if N == -1 {
		goto q
	}
	A = z
r:
	*(*uint8)(unsafe.Add(a, uint32(w+(b+u)))) = uint8(A)
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(O) < uint32(f) {
		goto n
	}
	d = x
	goto j
o:
	z = y
	goto p
q:
	A = y
	goto r
k:
	h = b
	goto b
d:
	e = Fn9485(m, d&-8+24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	C = d + 1
	if C != 0 {
		goto s
	}
t:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V&64 != 0 {
		h = e
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = W - 1
	h = e
	goto b
s:
	base.MemoryCopy(m, e+16, B, C)
	goto t
l:
	D = 6
	goto m
}
func Fn7970(m *base.Module, l0 int32) {
	a := m.M
	var g, b, w, x, l, y, h, n, i, c, z, A, o, B, p, d int32
	var C, D, q, E, r, j, e, F, G, s, H, t, k, f, I, J int32
	var u, K, v int32
	if l0 != 0 {
		goto g
	}
	g = 944
h:
	b = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	if b != 0 {
		goto i
	}
j:
	if l0 != 0 {
		goto k
	}
	h = 912
l:
	if l0 != 0 {
		goto m
	}
	n = 25552844
n:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if l0 != 0 {
		goto o
	}
	i = 936
p:
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if c != 0 {
		goto q
	}
r:
	if l0 != 0 {
		goto s
	}
	p = 25552836
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	if d != 0 {
		goto u
	}
v:
	if l0 != 0 {
		goto w
	}
	r = 25552812
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if l0 != 0 {
		goto y
	}
	j = 920
z:
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	if e != 0 {
		goto A
	}
B:
	if l0 != 0 {
		goto C
	}
	t = 25552820
D:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if l0 != 0 {
		goto E
	}
	k = 984
F:
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	if f != 0 {
		goto G
	}
H:
	if l0 != 0 {
		goto I
	}
	v = 25552884
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	return
g:
	g = 808
	goto h
i:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34]))) = 0
	goto j
a:
	return
k:
	h = 776
	goto l
m:
	n = 25552708
	goto n
o:
	i = 800
	goto p
q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	o = A - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = 0
	goto r
s:
	p = 25552700
	goto t
u:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if C&64 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto d
	}
	Fn9438(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))) = 0
	goto v
w:
	r = 25552676
	goto x
y:
	j = 784
	goto z
A:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	s = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto e
	}
	Fn9438(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = 0
	goto B
C:
	t = 25552684
	goto D
E:
	k = 848
	goto F
G:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if I&64 != 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	u = J - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto f
	}
	Fn9438(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))) = 0
	goto H
I:
	v = 25552748
	goto J
}
func Fn7975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, W, c, X, k, Y, e, A, Z, aa, q, ab, B, ac, C, l int32
	var D, r, ad, f, ae, E, af, s, ag, ah, g, d, F, G, ai, n int32
	var aj, H, t, I, u, J, v, K, L, N, h, b, ak, O, P, Q int32
	var al, R, am, o, an, ao, ap, aq, ar, w, as, at, S, T, p, x int32
	var au, i, av, U, aw, y, ax, ay, j, az, V int32
	z = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = Fn9495(m, l0+16, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if l1 != 0 {
		goto h
	}
	e = 1000
i:
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if A != 0 {
		goto j
	}
	q = Fn27977(m, 44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = q
	if q != 0 {
		B = q
		goto e
	}
	Fn9438(m, k)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	V = -1
k:
	m.G0 = c + 32
	return V
a:
	return 0
e:
	Fn11252(m, B, 0, 6341, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	C = 9225967
	l = c + 12
	if k != 0 {
		r = k
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if D != 0 {
		r = D
		goto f
	}
	g = 0
b:
	if g != 0 {
		goto l
	}
m:
	Fn9438(m, k)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	V = z
	goto k
h:
	e = 864
	goto i
j:
	Fn11312(m, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	B = aa
	goto e
f:
	ad = Fn27962(m, r, C)
	a = m.M
	f = ad + r
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ae == 0 {
		goto n
	}
	af = Fn27950(m, f, C)
	a = m.M
	s = af + f
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ag != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	g = f
	goto b
n:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	g = E
	goto b
o:
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
	g = f
	goto b
l:
	d = g
p:
	F = 61
	G = Fn27947(m, d, F)
	a = m.M
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ai == F {
		goto q
	}
	n = 0
r:
	if n == 0 {
		goto c
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aj)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H != 0 {
		goto s
	}
	L = d
t:
	N = n + 1
	h = L - d
	b = Fn9436(m, h&-8+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	O = b + 16
	if h != 0 {
		goto u
	}
v:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(h+O))) = uint8(P)
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	al = Fn27955(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	R = Fn11283(m, Q, b, c+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if R == 0 {
		goto g
	}
	o = al + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if an&128 != 0 {
		goto w
	}
	aq = Fn9485(m, o)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	w = aq
x:
	*(*int32)(unsafe.Add(a, uint32(R))) = w
	if o == 0 {
		goto g
	}
	base.MemoryCopy(m, w, N, o)
g:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as&64 != 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	S = at - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto c
	}
	Fn27978(m, b)
	a = m.M
c:
	T = 9225967
	p = c + 12
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x != 0 {
		goto y
	}
	j = 0
d:
	if j != 0 {
		d = j
		goto p
	}
	goto m
q:
	n = G
	goto r
s:
	t = d
	I = H
z:
	u = I & 255
	if uint32(u-65) < 26 {
		goto A
	}
	J = u
B:
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(J)
	v = t + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if K != 0 {
		t = v
		I = K
		goto z
	}
	L = v
	goto t
A:
	J = u | 32
	goto B
u:
	base.MemoryCopy(m, O, d, h)
	goto v
w:
	ao = Fn9436(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	w = ao
	goto x
y:
	au = Fn27962(m, x, T)
	a = m.M
	i = au + x
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if av == 0 {
		goto C
	}
	aw = Fn27950(m, i, T)
	a = m.M
	y = aw + i
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ax != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	j = i
	goto d
C:
	U = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	j = U
	goto d
D:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	j = i
	goto d
}
func Fn8054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, r, j, ar, as, s, w, at, t, au, av, aw, ax, ay, az, aA int32
	var aB, aC, be, c, aD, aE, aF, bf, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var d, x, y, z, A, B, C, D, E, aO, F, e, f, b, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, n, bg int32
	var bh, X, aP, Y, aQ, o, Z, u, aa, p, ab, aR, ac, k, ad, v int32
	var ae, aS, af, l, ag, q, ah, bi, bj, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, ai, h int32
	var i, g, aj, ak, al, am, an, ao, ap int32
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	j = aq + r
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(j) < uint32(aq) {
		as = ar + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = as
		s = as
	} else {
		s = ar
	}
	w = l0 + 44
	at = 56
	if uint32(r) < uint32(at) {
		t = at
	} else {
		t = 120
	}
	au = t - r
	if au != 0 {
		base.MemoryCopy(m, w+r, int32(23088656), au)
	} else {
	}
	av = w + t
	aw = 5
	ax = 65280
	ay = 11
	az = 16711680
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = int32(uint32(j)>>21)&255 | (int32(uint32(j)>>(uint(aw)%32))&ax | (j<<(uint(ay)%32)&az | j<<27))
	aA = s << 3
	aB = 24
	*(*int32)(unsafe.Add(a, uint32(av))) = int32(uint32(s)>>(uint(aw)%32))&ax | (s<<(uint(ay)%32)&az | (aA|int32(uint32(j)>>29))<<(uint(aB)%32)) | int32(uint32(aA)>>(uint(aB)%32))
	aC = t + 8
	be = m.G0
	c = be - 256
	m.G0 = c
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aE = aD + aC
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aE
	aF = int32(uint32(aC) >> 2)
	if uint32(aE) < uint32(aD) {
		bf = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bf + 1
	} else {
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aF != 0 {
		d = w
		x = aG
		y = aH
		z = aI
		A = aJ
		B = aK
		C = aL
		D = aM
		E = aN
		aO = aF
		for {
			F = *(*int32)(unsafe.Add(a, uint32(d)))
			e = 16
			f = -16711936
			b = 8
			*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((F^base.I32_rotr(F, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(F, b)
			G = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32((G^base.I32_rotr(G, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(G, b)
			H = *(*int32)(unsafe.Add(a, uint32(d)+8))
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = int32(uint32((H^base.I32_rotr(H, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(H, b)
			I = *(*int32)(unsafe.Add(a, uint32(d)+12))
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = int32(uint32((I^base.I32_rotr(I, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(I, b)
			J = *(*int32)(unsafe.Add(a, uint32(d)+16))
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = int32(uint32((J^base.I32_rotr(J, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(J, b)
			K = *(*int32)(unsafe.Add(a, uint32(d)+20))
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = int32(uint32((K^base.I32_rotr(K, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(K, b)
			L = *(*int32)(unsafe.Add(a, uint32(d)+24))
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = int32(uint32((L^base.I32_rotr(L, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(L, b)
			N = *(*int32)(unsafe.Add(a, uint32(d)+28))
			*(*int32)(unsafe.Add(a, uint32(c)+28)) = int32(uint32((N^base.I32_rotr(N, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(N, b)
			O = *(*int32)(unsafe.Add(a, uint32(d)+32))
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = int32(uint32((O^base.I32_rotr(O, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(O, b)
			P = *(*int32)(unsafe.Add(a, uint32(d)+36))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = int32(uint32((P^base.I32_rotr(P, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(P, b)
			Q = *(*int32)(unsafe.Add(a, uint32(d)+40))
			*(*int32)(unsafe.Add(a, uint32(c)+40)) = int32(uint32((Q^base.I32_rotr(Q, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(Q, b)
			R = *(*int32)(unsafe.Add(a, uint32(d)+44))
			*(*int32)(unsafe.Add(a, uint32(c)+44)) = int32(uint32((R^base.I32_rotr(R, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(R, b)
			S = *(*int32)(unsafe.Add(a, uint32(d)+48))
			*(*int32)(unsafe.Add(a, uint32(c)+48)) = int32(uint32((S^base.I32_rotr(S, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(S, b)
			T = *(*int32)(unsafe.Add(a, uint32(d)+52))
			*(*int32)(unsafe.Add(a, uint32(c)+52)) = int32(uint32((T^base.I32_rotr(T, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(T, b)
			U = *(*int32)(unsafe.Add(a, uint32(d)+56))
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = int32(uint32((U^base.I32_rotr(U, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(U, b)
			V = *(*int32)(unsafe.Add(a, uint32(d)+60))
			*(*int32)(unsafe.Add(a, uint32(c)+60)) = int32(uint32((V^base.I32_rotr(V, e))&f)>>(uint(b)%32)) ^ base.I32_rotr(V, b)
			W = 0
			for {
				n = c + W
				bg = *(*int32)(unsafe.Add(a, uint32(n)))
				bh = *(*int32)(unsafe.Add(a, uint32(n+36)))
				X = *(*int32)(unsafe.Add(a, uint32(n+56)))
				aP = 4
				Y = *(*int32)(unsafe.Add(a, uint32(n+aP)))
				*(*int32)(unsafe.Add(a, uint32(n - -64))) = bg + (bh + (base.I32_rotl(X, int32(15)) ^ base.I32_rotl(X, int32(13)) ^ int32(uint32(X)>>10))) + (base.I32_rotl(Y, int32(25)) ^ base.I32_rotl(Y, int32(14)) ^ int32(uint32(Y)>>3))
				aQ = W + aP
				if aQ != 192 {
					W = aQ
					continue
				}
				break
				break
			}
			Z = D
			aa = z
			ab = C
			ac = B
			ad = A
			ae = 0
			af = x
			ag = E
			ah = y
			o = Z
			u = aa
			p = ab
			aR = ac
			k = ad
			v = ae
			aS = af
			l = ag
			q = ah
			for {
				bi = *(*int32)(unsafe.Add(a, uint32(c+v)))
				bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
				aT = bi + (bj + (aS + (q ^ (q^u)&k) + (base.I32_rotl(k, int32(26)) ^ base.I32_rotl(k, int32(21)) ^ base.I32_rotl(k, int32(7)))))
				aU = aT + (base.I32_rotl(l, int32(30)) ^ base.I32_rotl(l, int32(19)) ^ base.I32_rotl(l, int32(10)) + (l&(o^p) ^ o&p))
				aV = aT + aR
				aW = v + 4
				if aW != 256 {
					Z = l
					aa = k
					ab = o
					ac = p
					ad = aV
					ae = aW
					af = q
					ag = aU
					ah = u
					o = Z
					u = aa
					p = ab
					aR = ac
					k = ad
					v = ae
					aS = af
					l = ag
					q = ah
					continue
				}
				break
				break
			}
			aX = x + q
			aY = y + u
			aZ = k + z
			a0 = aV + A
			a1 = p + B
			a2 = o + C
			a3 = l + D
			a4 = E + aU
			a5 = aO - 16
			if a5 != 0 {
				d = d - -64
				x = aX
				y = aY
				z = aZ
				A = a0
				B = a1
				C = a2
				D = a3
				E = a4
				aO = a5
				continue
			}
			break
			break
		}
		a6 = aX
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = a2
		bc = a3
		bd = a4
	} else {
		a6 = aG
		a7 = aH
		a8 = aI
		a9 = aJ
		ba = aK
		bb = aL
		bc = aM
		bd = aN
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = a6
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(l0))) = bd
	m.G0 = c + 256
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 16
	i = -16711936
	g = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((ai^base.I32_rotr(ai, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(ai, g)
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32((aj^base.I32_rotr(aj, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(aj, g)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = int32(uint32((ak^base.I32_rotr(ak, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(ak, g)
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(uint32((al^base.I32_rotr(al, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(al, g)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = int32(uint32((am^base.I32_rotr(am, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(am, g)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32((an^base.I32_rotr(an, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(an, g)
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = int32(uint32((ao^base.I32_rotr(ao, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(ao, g)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = int32(uint32((ap^base.I32_rotr(ap, h))&i)>>(uint(g)%32)) ^ base.I32_rotr(ap, g)
	return l1
}
func Fn8076(m *base.Module, l0 int32) {
	a := m.M
	var b, i, x, j, y, c, k, z, l, A, d, n, B, o, C, e int32
	var p, D, q, E, f, r, F, s, G, g, t, H, u, I, h, v int32
	var J, w, K, L, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto i
	}
	Fn9438(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	if k&128 != 0 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	if n&128 != 0 {
		goto k
	}
	Fn9438(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if p&64 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	q = D - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	if p&128 != 0 {
		goto l
	}
	Fn9438(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	s = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	if r&128 != 0 {
		goto m
	}
	Fn9438(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	u = H - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	if t&128 != 0 {
		goto n
	}
	Fn9438(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v&64 != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	w = J - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		goto h
	}
	if v&128 != 0 {
		goto o
	}
	Fn9438(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	Fn9438(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
i:
	Fn27978(m, b)
	a = m.M
	goto b
a:
	return
j:
	Fn27978(m, c)
	a = m.M
	goto c
k:
	Fn27978(m, d)
	a = m.M
	goto d
l:
	Fn27978(m, e)
	a = m.M
	goto e
m:
	Fn27978(m, f)
	a = m.M
	goto f
n:
	Fn27978(m, g)
	a = m.M
	goto g
o:
	Fn27978(m, h)
	a = m.M
	Fn9438(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
}
func Fn8195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, g, o, e, h, p, q, D, i, E, F, f, r, j int32
	var s, t, G, k, H, I, J, K, L, N, u, v, d, O, l, P int32
	var Q, R, S, w, x, n, T, U, V, W, X, Y, Z, aa, ab, y int32
	var ac, ad, c, z, ae, A int32
	_, _ = U, Y
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 4 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9355702
e:
	Fn3554(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = 0
	O = m.G0
	l = O - 32
	m.G0 = l
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch P {
	case 0, 5:
		c = d
		goto b
	case 1:
		goto f
	case 2:
		goto g
	default:
	}
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if S == 7 {
		c = d
		goto b
	}
	if v != 0 {
		goto h
	}
	w = 0
i:
	if w == 0 {
		goto j
	}
	n = Fn3557(m, 25632212, l0, 0, u, v, 13, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if l != 25632200 {
		c = n
		goto b
	}
	U = 25632220
	V = *(*int32)(unsafe.Add(a, _consts[37]))
	W = Fn2986(m, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = W
	Y = 25632224
	Z = *(*int32)(unsafe.Add(a, _consts[38]))
	aa = Fn3539(m, Z, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = aa
	y = *(*int32)(unsafe.Add(a, _consts[39]))
	if y == 0 {
		c = n
		goto b
	}
	ac = Fn3532(m, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = ac
	c = n
b:
	m.G0 = l + 32
	z = 0
	if c == z {
		A = z
		goto k
	}
	Fn8192(m, l2, 8448181)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
l:
	A = -1
k:
	m.G0 = b + 32
	return A
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < 0 {
		goto m
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(F)
	f = g
	r = b + 31
n:
	j = r - 1
	s = 10
	t = base.I32_div_u_s(f, s)
	G = f - t*s | 48
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(G)
	if 9 < uint32(f) {
		f = t
		r = j
		goto n
	}
	k = j
o:
	H = *(*int32)(unsafe.Add(a, _consts[36]))
	I = Fn27955(m, k)
	a = m.M
	J = Fn2991(m, b+8, H, k, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto e
	}
	Fn9513(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
m:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(o)
	e = o - g
	h = b + 30
p:
	p = 10
	q = base.I32_div_u_s(e, p)
	D = e - q*p | 48
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	i = h - 1
	if 9 < uint32(e) {
		e = q
		h = i
		goto p
	}
	E = 45
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(E)
	k = i
	goto o
a:
	return 0
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if R == 0 {
		c = d
		goto b
	}
	goto c
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if Q != 0 {
		goto c
	}
	c = d
	goto b
h:
	w = u
	goto i
j:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+50)) = uint8(x)
	*(*uint16)(unsafe.Add(a, uint32(l0)+48)) = uint16(x)
	c = d
	goto b
}
func Fn8514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, c, C, D, E, F, j, b, G, H, r, I, s, f, k, g int32
	var l, J, n, o, K, L, N, h, O, p, d, P, Q, t, u, R int32
	var v, e, w, q, i, x int32
	var y, z, A int64
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	D = Fn9560(m, C, 8712409, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == -1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(F-32)))
	if j != 0 {
		goto g
	}
h:
	Fn11873(m, 8490889, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
b:
	return
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j)+14)))
	if H == 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 4 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if s != 0 {
		goto l
	}
	l = g & (f ^ -1)
m:
	if l != g {
		goto n
	}
o:
	i = 0
d:
	if i != 0 {
		goto p
	}
	x = 3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	goto c
g:
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b != 0 {
		goto i
	}
	goto h
j:
	r = 0
	Fn11869(m, r, 8915667, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto c
k:
	k = b + 8
	if k != 0 {
		goto r
	}
s:
	i = -1
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 18
	goto s
l:
	l = g | f
	goto m
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if J&2 != 0 {
		goto t
	}
	if s == 0 {
		goto a
	}
	if f&2 == 0 {
		goto a
	}
	if g&2 != 0 {
		goto a
	}
	o = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if K == o {
		goto u
	}
v:
	h = 1
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if y != 0 {
		goto w
	}
	w = h
x:
	if w == 0 {
		goto a
	}
	q = b + 8
	if q != 0 {
		goto y
	}
z:
	i = -1
	goto d
t:
	n = b + 8
	if n != 0 {
		goto A
	}
B:
	i = -1
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 25
	goto B
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	goto o
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if L&8 == 0 {
		h = o
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if N&4 != 0 {
		h = o
		goto f
	}
	goto v
w:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = h
	d = O + 12
	z = y
C:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = *(*int32)(unsafe.Add(a, uint32(d-4)))
	if Q != 0 {
		goto D
	}
	t = 1
	if P&t != 0 {
		e = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if u == 0 {
		e = p
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if R != 0 {
		goto E
	}
	v = p
F:
	e = v
e:
	A = z - 1
	if A != 0 {
		p = e
		d = d + 16
		z = A
		goto C
	}
	w = e
	goto x
D:
	e = 1
	goto e
E:
	v = 1
	goto F
y:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = 15
	goto z
p:
	x = 2
	goto q
}
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, e, b, I, i, c, x, J, K, L, N, O, h, d, j, P int32
	var y, Q, z, R, f, A, B, C, S, k, l, n, T, U, V, o int32
	var p, q, r, s, t, u, D, W, X, E, F, Y, Z, G int32
	var v, w, H, aa float64
	g = 0
	v = float64(0)
	e = m.G0
	b = e + -64
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = -2
	if l2 == g {
		h = i
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(x) <= 250 {
		goto h
	}
	switch x - 251 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	if uint32(l2) < 9 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 9
	O = *(*int32)(unsafe.Add(a, uint32(c)+1))
	h = O
a:
	d = h
b:
	if d == 0 {
		goto l
	}
	if l2 == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(d) <= uint32(l2+(I-P)) {
		goto e
	}
	y = 0
	Fn8924(m, y, 2, 8485387, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
d:
	m.G0 = b - -64
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(u-1) <= 5 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e+-12))) = o
	*(*int32)(unsafe.Add(a, uint32(e+-16))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	F = Fn11845(m, 0, 8430118, e+-32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	Z = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if Z&64 != 0 {
		goto n
	}
	G = 262
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = J
	goto b
k:
	if uint32(l2) < 4 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 4
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	d = L | N<<16
	goto b
j:
	if uint32(l2) < 3 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 3
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	d = K
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + 1
	d = -1
	goto b
l:
	j = 0
	o = j
	p = j
	q = j
	H = v
	r = g
	s = g
	t = j
	goto f
e:
	if uint32(d) <= 3 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if uint32(d) < 7 {
		goto q
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if uint32(d) < 11 {
		w = v
		k = C
		l = B
		n = A
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+7))
	w = base.F64_convert_i32_u(S)
	k = C
	l = B
	n = A
g:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	V = int32(*(*int16)(unsafe.Add(a, uint32(f))))
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + d
	o = n
	p = k
	q = T
	H = w
	r = U
	s = V
	t = l
	goto f
c:
	return
p:
	z = 0
	Fn8924(m, z, 2, 8813677, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto d
q:
	w = v
	k = g
	l = g
	n = g
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(e+-40))) = u
	*(*int32)(unsafe.Add(a, uint32(e+-44))) = o
	*(*int32)(unsafe.Add(a, uint32(e+-48))) = t
	aa = Fn27848(m, float64(10), base.F64_convert_i32_u(6-u))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+-36))) = base.I32_trunc_sat_f64_u(base.F64_div(H, aa))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	D = Fn11845(m, 0, 8430254, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	X = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if X&64 != 0 {
		goto r
	}
	E = 262
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	goto d
r:
	E = 6
	goto s
n:
	G = 6
	goto o
}
func Fn8794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, b, V, W, X, Y, Z, aa, e, w, x, y, ab, ac, ad, ae int32
	var af, z, A, B, ag, ah, ai, aj, C, D, E, F, ak, al, am, G int32
	var an, f, j, g, ao, ap, k, l, d, H, n, I, o, J, p, K int32
	var L, N, q, aq, O, r, P, Q, h, ar, c, s, R, as, t, S int32
	var at, u, au, T, av, v, aw, i int32
	U = m.G0
	b = U - 592
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(V)+40))
	m.T0[W].(func(*base.Module, int32))(m, b+8)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if Z != 0 {
		goto i
	}
j:
	u = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if T == u {
		i = u
		goto c
	}
	m.T0[T].(func(*base.Module, int32))(m, b+8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	i = u
c:
	m.G0 = b + 592
	return i
a:
	return 0
d:
	m.T0[v].(func(*base.Module, int32))(m, b+8)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	i = 1
	goto c
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 0
	w = aa
	x = 0
k:
	y = e + w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(y+88))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, l1, b+8)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 1 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if A != 0 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = D + e
	F = *(*int32)(unsafe.Add(a, uint32(E+84)))
	ak = *(*int32)(unsafe.Add(a, uint32(F*12)+uint32(_consts[40])))
	if ak != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn8924(m, 0, 2, 8518639, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if G != 0 {
		v = G
		goto d
	}
e:
	i = 1
	goto c
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = *(*int32)(unsafe.Add(a, uint32(an)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < j {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 47 < j {
		goto g
	}
	if j != 45 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if 245 < uint32((ao-58)&255) {
		goto g
	}
f:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(E+4))) = uint8(ap)
	t = D
h:
	S = x + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(S) < uint32(at) {
		e = e + 96
		w = t
		x = S
		goto k
	}
	goto j
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if z != 0 {
		v = z
		goto d
	}
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	ag = *(*int32)(unsafe.Add(a, uint32(B)+556))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	m.T0[ah].(func(*base.Module, int32, int32, int32, int32))(m, B, A, b+545, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if C == 0 {
		goto e
	}
	v = C
	goto d
g:
	k = f + 16
	l = b + 4
	d = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	n = base.B2i32(H == 45)
	I = k + n
	o = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(o == 48)&base.B2i32(2 <= uint32(g)) != 0 {
		c = d
		goto b
	}
	J = g - n
	if 10 < J {
		c = d
		goto b
	}
	if base.B2i32(J == 10)&base.B2i32(51 <= o) != 0 {
		c = d
		goto b
	}
	p = o - 48
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	if H == 45 {
		goto o
	}
	K = 1
p:
	if g != K {
		goto q
	}
	h = p
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ar == 45 {
		goto s
	}
	if h < 0 {
		c = d
		goto b
	}
t:
	c = 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = s + e
	*(*uint8)(unsafe.Add(a, uint32(R+4))) = uint8(c)
	if c == 0 {
		t = s
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(R+8))) = as
	t = s
	goto h
o:
	K = 2
	goto p
q:
	L = n ^ -1 + g
	N = p
	q = I + 1
u:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	O = (aq - 48) & 255
	if 9 < uint32(O) {
		c = d
		goto b
	}
	r = N*10 + O
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	P = 1
	Q = L - P
	if Q != 0 {
		L = Q
		N = r
		q = q + P
		goto u
	}
	h = r
	goto r
s:
	if h-1 < 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0 - h
	goto t
}
func Fn8801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, u, v, w, x, y, i, d, z, f, A, b, B int32
	var C, D, g, E, j, h, F, k, G, H, I, J, K, c, l, n int32
	var L, N, O, o, P, Q, R, p, S, T, U, V, W, e, X int32
	var Y, Z, aa, ab int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+856))
	t = *(*int32)(unsafe.Add(a, uint32(s)+164))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	w = *(*int32)(unsafe.Add(a, uint32(l1)+696))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	m.T0[x].(func(*base.Module, int32, int32))(m, l1+692, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	z = *(*int32)(unsafe.Add(a, _consts[41]))
	f = z<<2 + 648
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f != 0 {
		goto e
	}
f:
	Fn8603(m, b+52, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	D = *(*int32)(unsafe.Add(a, _consts[42]))
	g = m.T0[D].(func(*base.Module) int32)(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	if l2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6998
	h = i << 2
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = m.T0[F].(func(*base.Module, int32, int32) int32)(m, d, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if h == 0 {
		goto c
	}
	base.MemoryFill(m, k, int32(0), h)
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l0, H, b+24, base.B2i32(l2 != 0))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J == 1 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ab = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ab
	e = l0
b:
	X = m.G0
	m.G0 = X + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	base.MemoryFill(m, b, int32(0), f)
	goto f
g:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6997
	goto c
h:
	if c != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	S = *(*int32)(unsafe.Add(a, _consts[43]))
	T = *(*int32)(unsafe.Add(a, uint32(p)+556))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.T0[U].(func(*base.Module, int32, int32, int32, int32))(m, p, 2008, 9209277, S)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	e = 0
	goto b
i:
	l = *(*int32)(unsafe.Add(a, uint32(c)+572))
	if l != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	P = *(*int32)(unsafe.Add(a, uint32(o)+556))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	m.T0[Q].(func(*base.Module, int32))(m, o)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = 0
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	L = *(*int32)(unsafe.Add(a, uint32(n)+556))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32, int32, int32, int32))(m, n, l, c+565, c+52)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	e = 0
	goto b
}
func Fn8888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, d, h, i, y, z, A, b, B, C, D, c, p, q, j, E int32
	var F, r, k, G, H, s, I, J, l, t, n, u, f, g, v, K int32
	var L, N, O, o, P, w, Q, R, e int32
	x = m.G0
	d = x - 32
	m.G0 = d
	h = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	B = *(*int32)(unsafe.Add(a, uint32(i)+4))
	C = Fn8872(m, l1, i, y, z, A, l0+692, b, B, 11)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		e = h
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		o = 1925
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(p)
	if c == 1 {
		o = 1930
		goto d
	}
	q = 255
	if p&q == q {
		goto f
	}
	if c == 9 {
		goto e
	}
	if 11 < uint32(c) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	Fn11863(m, 2, 8432858, d+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	e = h
a:
	m.G0 = d + 32
	return e
b:
	return 0
g:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = R
	e = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	Fn8924(m, 0, 2, 9228565, d)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	w = 0
	Fn8924(m, w, 2, 8906626, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	e = h
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+552)) = 2000
	j = 0
	E = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(l1)+545)) = E
	F = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+549)) = uint8(F)
	r = l1 + 32
	k = c - 1
	if uint32(k) < 3 {
		g = j
		goto c
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+552)) = G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if H != 35 {
		goto h
	}
	if uint32(k) < 8 {
		g = j
		goto c
	}
	s = l1 + 545
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(s)+4)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	l = b + 9
i:
	t = 0
	n = b + 1 - l + k
	if n == t {
		g = t
		goto c
	}
	u = 512
	if u <= n {
		goto j
	}
	f = n
k:
	if f == 0 {
		g = f
		goto c
	}
	base.MemoryCopy(m, r, l, f)
	g = f
c:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+550)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(g+r))) = uint8(v)
	e = j
	goto a
h:
	l = b + 3
	goto i
j:
	f = u
	goto k
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+1))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = L
	N = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = N
	O = int32(*(*uint16)(unsafe.Add(a, uint32(b)+7)))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = O
	if uint32(c) < 10 {
		goto l
	}
	if 12 <= uint32(c) {
		goto g
	}
	o = 1963
	goto d
l:
	e = 0
	goto a
}
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, w, b, x, y, z, n, o, p, q, A, B, C, D, r, c int32
	var E, F, G, s, h, d, H, I, J, i, K, L, N, t, O, u int32
	var j, P, k, Q, R, S, T, U, V, f, g, W, X, v, Y, e int32
	l = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch x - 1 {
	case 0:
		goto d
	default:
	case 5:
		goto e
	}
c:
	r = 0
	c = Fn9493(m, 1, 20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9626(m, l0, r, r, b+12, c, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
	Fn9438(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	Fn8924(m, 8703817, 2, 8580213, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		e = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if W&64 != 0 {
		e = f
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	v = X - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		e = f
		goto b
	}
	Fn9438(m, g)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = f
b:
	m.G0 = b + 16
	return e
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if o == 0 {
		goto c
	}
	p = Fn11250(m, 25633892, n+16, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(q)+12))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	C = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, q+16, A, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto b
d:
	y = Fn8997(m, 23125264, 22, 7147, l1, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto b
	}
a:
	return 0
f:
	s = 1
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = Fn9493(m, s, 44)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if I&64 == 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2&-61456 | s
	if l1 != 0 {
		goto j
	}
	i = 16384
k:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	K = Fn9485(m, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 25637016 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c
	f = d
	goto g
h:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J + 1
	goto i
j:
	i = (l1 + 4095) & -4096
	goto k
l:
	t = Fn9469(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, t, u, int32(156))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	goto m
n:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
	goto o
p:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q + 1
	goto q
}
func Fn9027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, h, i, x, c, d, y, z, g, e, f, j, A, B, C, k int32
	var l, D, E, n, F, G, H, I, J, o, p, K, L, q, N, O int32
	var P, Q, r, R, S, T, s, U, V, W, X, t, Y, Z, aa, u int32
	var v, ab, ac, ad, ae, af, w, ag, ah int32
	b = Fn27955(m, l1)
	a = m.M
	h = 61
	i = Fn27947(m, l1, h)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == h {
		goto c
	}
	c = 0
d:
	if c != 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = Fn9492(m, W, b+X+4)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if b != 0 {
		goto f
	}
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = aa + b
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + v
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(ab+u))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = 49
	*(*uint8)(unsafe.Add(a, uint32(ad+ae))) = uint8(af)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + 2
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = 10
	*(*uint8)(unsafe.Add(a, uint32(w+ag+v))) = uint8(ah)
	return
c:
	c = i
	goto d
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 26) != 0 {
		goto b
	}
	switch d - 34 {
	case 0, 5:
		goto b
	case 1, 2, 3, 4:
		goto h
	default:
	}
	if d == 0 {
		goto b
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = c + 1
	e = g + (l1 ^ -1)
	f = l1 + b - g
	j = Fn9492(m, y, z+(e+f)+5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if e != 0 {
		goto i
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = C + e
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k + l
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = 61
	*(*uint8)(unsafe.Add(a, uint32(D+k))) = uint8(E)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + l
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = 34
	*(*uint8)(unsafe.Add(a, uint32(n+F))) = uint8(G)
	if f != 0 {
		goto k
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = J + f
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + p
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 34
	*(*uint8)(unsafe.Add(a, uint32(K+o))) = uint8(L)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q + p
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = 10
	*(*uint8)(unsafe.Add(a, uint32(q+N))) = uint8(O)
	return
b:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = Fn9492(m, P, b+Q+2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if b != 0 {
		goto m
	}
n:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = T + b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 10
	*(*uint8)(unsafe.Add(a, uint32(U+s))) = uint8(V)
	return
a:
	return
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, j+B, l1, e)
	goto j
k:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, H+I, g, f)
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, r+S, l1, b)
	goto n
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, t+Z, l1, b)
	goto g
}
func Fn9055(m *base.Module, l0 int32) {
	a := m.M
	var S, c, n, y, o, b, z, A, B, T, d, p, C, D, q, e int32
	var h, U, E, V, W, X, Y, k, i, Z, F, r, aa, s, g, G int32
	var t, H, u, I, v, J, K, L, w, ab, N, x, O, P, l, ac int32
	var f, ad, ae, af, ag, j, ah, ai, aj, ak, Q, al, R int32
	_ = ae
	S = m.G0
	c = S - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	if n == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if y == 0 {
		goto e
	}
	o = n
	b = y
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 61
	B = Fn27947(m, b, A)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if T == A {
		goto h
	}
	d = 0
i:
	if d == 0 {
		goto a
	}
	if b == d {
		goto a
	}
	if uint32(b) < uint32(d) {
		goto j
	}
k:
	q = d + 1
	e = Fn27955(m, q)
	a = m.M
	if 2 <= uint32(e) {
		goto l
	}
	if e == 0 {
		goto m
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	Y = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[47])))
	k = Y
f:
	i = d - b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Z&64 != 0 {
		goto n
	}
	F = 262
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	r = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 57 < r {
		goto d
	}
	if r <= 47 {
		goto p
	}
q:
	s = c + 12
	g = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = base.B2i32(G == 45)
	H = b + t
	u = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(i)) != 0 {
		f = g
		goto b
	}
	I = i - t
	if 10 < I {
		f = g
		goto b
	}
	if base.B2i32(I == 10)&base.B2i32(51 <= u) != 0 {
		f = g
		goto b
	}
	v = u - 48
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if G == 45 {
		goto r
	}
	J = 1
s:
	if i != J {
		goto t
	}
	l = v
u:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ac == 45 {
		goto v
	}
	if l < 0 {
		f = g
		goto b
	}
w:
	f = 1
b:
	if f == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = Fn11302(m, z, ad, c+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
a:
	R = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if R != 0 {
		o = o + 4
		b = R
		goto g
	}
e:
	m.G0 = c + 32
	return
h:
	d = B
	goto i
j:
	p = b
x:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch C - 32 {
	case 0, 14:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto y
	default:
	}
	if C == 91 {
		goto a
	}
y:
	D = p + 1
	if D != d {
		p = D
		goto x
	}
	goto k
l:
	h = Fn9488(m, e, 1, 24)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	E = h + 16
	if e != 0 {
		goto z
	}
A:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(V)
	k = h
	goto f
c:
	return
z:
	base.MemoryCopy(m, E, q, e)
	goto A
m:
	W = *(*int32)(unsafe.Add(a, _consts[48]))
	k = W
	goto f
n:
	F = 6
	goto o
d:
	ag = *(*int32)(unsafe.Add(a, _consts[49]))
	j = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, b, i, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto c
	}
	Fn11286(m, z, j, c+16)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if aj&64 != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	Q = ak - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	if Q != 0 {
		goto a
	}
	Fn9438(m, j)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto c
	}
	goto a
p:
	if r != 45 {
		goto d
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if uint32((aa-58)&255) < 246 {
		goto d
	}
	goto q
r:
	J = 2
	goto s
t:
	K = t ^ -1 + i
	L = v
	w = H + 1
B:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	N = (ab - 48) & 255
	if 9 < uint32(N) {
		f = g
		goto b
	}
	x = L*10 + N
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	O = 1
	P = K - O
	if P != 0 {
		K = P
		L = x
		w = w + O
		goto B
	}
	l = x
	goto u
v:
	if l-1 < 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - l
	goto w
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, i, q, r, d, e, s, j, t, f, g, u, k, v, c int32
	var w, x, y, z, A, B, C, D, E, l, F, G, H, I, J, K int32
	var L, n, h, N, o int32
	p = m.G0
	b = p - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9297(m, i, l4, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if r == 0 {
		goto d
	}
	d = Fn27955(m, l1)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto e
	}
f:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	f = Fn27955(m, l2)
	a = m.M
	g = Fn9485(m, f&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 94489280513
	k = g + 16
	if f != 0 {
		goto g
	}
h:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	c = Fn9459(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(x)
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	z = int32(*(*uint16)(unsafe.Add(a, _consts[51])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = Fn10034(m, A, c, b - -64, 2, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if D&64 != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	Fn11796(m, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn11796(m, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if B == -1 {
		goto i
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if n&254 != 2 {
		h = 0
		goto c
	}
	h = base.B2i32(n == 3)
c:
	Fn11796(m, b - -64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = h
j:
	m.G0 = b + 80
	return o
a:
	return 0
d:
	o = 0
	goto j
e:
	base.MemoryCopy(m, j, l1, d)
	goto f
g:
	base.MemoryCopy(m, k, l2, f)
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 16
	Fn9215(m, l0, l4, 8, 2, 1, 39, 9289219, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	h = 0
	goto c
}
func Fn9426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, f, l, c, D, E, F, g, G, h, n, H, o, I, J, K int32
	var L, d, i, p, q, e, r, s, N, O, P, Q, j, t, u, R int32
	var S, v, w, T, x, b, U, V, y, W, z, X, k, Y, A, Z int32
	var B int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = C + l1<<5
	l = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if l == 0 {
		goto a
	}
	c = l
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D < 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+56))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	d = 1
	i = L
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)+64))
	q = 0
	if d != 1 {
		goto f
	}
	t = q
g:
	u = t << 2
	R = *(*int32)(unsafe.Add(a, uint32(p+u)))
	if R != l1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(S+u))) = 0
c:
	if i != 0 {
		c = i
		goto d
	}
a:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if v <= w {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	return
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g = *(*int32)(unsafe.Add(a, uint32(E+F*56)+20))
	if g == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = 0
	n = g
j:
	H = *(*int32)(unsafe.Add(a, uint32(h+G)))
	if H == l1 {
		goto k
	}
	o = n - 1
	if o != 0 {
		h = h + 4
		n = o
		goto j
	}
	d = g
	i = 0
	goto b
k:
	I = *(*int32)(unsafe.Add(a, uint32(c)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I+h)))
	d = g
	i = J
	goto b
f:
	e = 0
	r = q
l:
	s = e + p
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if l1 == N {
		goto m
	}
n:
	P = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if l1 == P {
		goto o
	}
p:
	j = r + 2
	if d&-2 != j {
		e = e + 8
		r = j
		goto l
	}
	if d&1 == 0 {
		goto c
	}
	t = j
	goto g
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(O+e))) = 0
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(Q+e+4))) = 0
	goto p
h:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	x = w
q:
	b = T + x*36
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != U {
		goto r
	}
	z = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	k = X
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 == Y {
		goto t
	}
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l1 == Z {
		goto v
	}
w:
	if 0 <= k {
		x = k
		goto q
	}
	goto i
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V == l1 {
		goto x
	}
	y = 32
y:
	W = *(*int32)(unsafe.Add(a, uint32(b+y)))
	k = W
	goto s
x:
	y = 28
	goto y
t:
	A = -1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	goto u
v:
	B = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto w
}
func Fn9605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, H, I, J, K, h, L, N, O, P, r, i, s, j, d, t int32
	var u, Q, k, v, w, x, l, y, n, z, A, R, o, S, T, B int32
	var U, V, W, C, X, Y, Z, aa, e, ab, b, f, ac, D, E, ad int32
	var c, ae, F, G, af, ag, ah, g, ai, aj int32
	var p int64
	if l2 == 0 {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	i = r
b:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	p = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	j = base.I32_wrap_i64(int64(uint64(p) >> 32))
	if j&8388608 == s {
		g = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j & -8388609
	d = base.I32_wrap_i64(p)
	t = 124
	u = Fn27947(m, d, t)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if Q == t {
		goto e
	}
	k = 0
f:
	if k != 0 {
		goto g
	}
h:
	S = Fn27955(m, d)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	B = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, d, S, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11879(m, B)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = W | 16777216
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	g = C
c:
	if g&2097152 != 0 {
		goto i
	}
j:
	return
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn27955(m, q)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[49]))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, q, H, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		i = 0
		goto b
	}
	L = Fn27955(m, h)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[49]))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, h, L, l3)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		i = O
		goto b
	}
a:
	return
k:
	if l3 != 0 {
		goto l
	}
	Z = Fn9485(m, l)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Z
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ab&-29622273 | 4456448
	b = d
	f = e + 8
n:
	ac = *(*int32)(unsafe.Add(a, _consts[49]))
	D = 124
	E = Fn27947(m, b, D)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ad == D {
		goto o
	}
	c = 0
p:
	if c != 0 {
		goto q
	}
	ae = Fn27955(m, b)
	a = m.M
	F = ae
r:
	G = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, b, F, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn11879(m, G)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16777216
	*(*int32)(unsafe.Add(a, uint32(f-4))) = G
	if c != 0 {
		b = c + 1
		f = f + 8
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = ah
	goto c
e:
	k = u
	goto f
g:
	v = 1
	w = k
	x = 12
s:
	l = x + 8
	y = 1
	n = v + y
	z = 124
	A = Fn27947(m, w+y, z)
	a = m.M
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if R == z {
		goto t
	}
	o = 0
u:
	if o != 0 {
		v = n
		w = o
		x = l
		goto s
	}
	if n != 1 {
		goto k
	}
	goto h
t:
	o = A
	goto u
l:
	X = Fn9436(m, l)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto m
o:
	c = E
	goto p
q:
	F = c - b
	goto r
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g | 16777344
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aj
	goto j
}
func Fn9762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, o, G, H, p, q, I, J, d, r, K, L, c, s int32
	var i, j, t, k, u, v, l, N, e, O, w, P, Q, n, x, R int32
	var S, f, T, g, y, h, U, z, A, B, V, W, X, Y, Z, aa int32
	var ab, ac, C, D int32
	_ = ab
	E = m.G0
	b = E - 16
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+19)))
	if F&2 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	if o == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	H = *(*int32)(unsafe.Add(a, uint32(G+o)))
	p = H
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if q == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	d = I
	r = q * 24
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+20)))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&2 != 0 {
		goto k
	}
	e = s
l:
	if e&4 != 0 {
		goto m
	}
	if e&512 != 0 {
		goto a
	}
n:
	w = e & 16
	if l2 == 0 {
		goto f
	}
	if w == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	n = P + Q<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if x != 12 {
		g = n
		y = x
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	f = R
p:
	if f == 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	g = f
	y = T
o:
	if y&255 == 0 {
		goto q
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if z&65280 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A&15 != 8 {
		goto r
	}
	B = 0
s:
	if B == 0 {
		goto t
	}
	Fn11800(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
b:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if X == 11 {
		goto u
	}
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l3)))
	ab = Fn11284(m, aa, L, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
a:
	C = 24
	D = r - C
	if D != 0 {
		d = d + C
		r = D
		goto j
	}
e:
	m.G0 = b + 16
	return
d:
	p = l1 + 32
	goto i
k:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i != 0 {
		goto v
	}
w:
	if l0 == 0 {
		goto x
	}
	k = l0
y:
	u = base.B2i32(i == k)
	if u == 0 {
		goto z
	}
A:
	l = u
h:
	if l == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = N
	goto l
v:
	j = i
B:
	if l0 == j {
		goto C
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t != 0 {
		j = t
		goto B
	}
	goto w
C:
	l = 1
	goto h
x:
	l = 0
	goto h
z:
	v = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if v != 0 {
		k = v
		goto y
	}
	goto A
m:
	if e&512 != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if O == l0 {
		goto n
	}
	goto a
f:
	if l2 != 0 {
		goto a
	}
	if w != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	f = J + (S-32)&-16
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto b
r:
	B = A & 128
	goto s
t:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V + 1
	goto b
c:
	return
u:
	Y = Fn10028(m, b, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto c
	}
	if Y != 0 {
		goto e
	}
	goto g
	goto g
}
func Fn9848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, c, j, e, z, A, n, B, C, D, E, o, F, p, G int32
	var g, q, d, r, H, h, I, s, J, t, K, b, L, N, u, O int32
	var P, i, Q, v, R, w, S, f, x, T, y, U int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto g
	}
	l = l1 + 4
	c = 0
	j = l
h:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		goto i
	}
	n = 16
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = Fn11779(m, c+n, B, 9272114, 1, e+n, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o&64 != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	p = F - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto d
	}
	if o&128 != 0 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	g = D
e:
	q = j + 8
	if uint32(q) < uint32(l+k<<3) {
		c = g
		j = q
		goto h
	}
	d = g
k:
	if l2 == 0 {
		goto l
	}
	r = 1
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = Fn11779(m, 9258762, r, d+16, H, 9258561, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s&64 != 0 {
		b = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	t = J - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		b = h
		goto c
	}
	if s&128 != 0 {
		goto m
	}
	Fn9438(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = h
c:
	if l0 == 0 {
		goto n
	}
	u = 16
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn11779(m, l0+u, O, 8389058, 1, b+u, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v&64 != 0 {
		f = i
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = R - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	if w != 0 {
		f = i
		goto b
	}
	if v&128 != 0 {
		goto o
	}
	Fn9438(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = i
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x&64 != 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	y = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto f
	}
	if x&128 != 0 {
		goto p
	}
	Fn9438(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
f:
	return f
g:
	d = 0
	goto k
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if z&64 != 0 {
		g = e
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	g = e
	goto e
a:
	return 0
j:
	Fn27978(m, c)
	a = m.M
	goto d
l:
	b = d
	goto c
m:
	Fn27978(m, d)
	a = m.M
	b = h
	goto c
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if L&64 != 0 {
		f = b
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
	f = b
	goto b
o:
	Fn27978(m, l0)
	a = m.M
	f = i
	goto b
p:
	Fn27978(m, b)
	a = m.M
	return f
}
func Fn9908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, b, F, G, t, H, I, J, K, L, N, O, P, Q, c, f int32
	var R, u, e, v, S, T, o, p, U, w, q, x, i, j, V, y int32
	var W, X, z, r, A, s, k, B, l, Y, Z, aa, ab, ac, ad, n int32
	var ae, af, d, g, h, C, ag, ah, D, ai, aj, ak, al int32
	var am, an, ao int64
	_ = S
	E = m.G0
	b = E - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(F) < uint32(b) {
		goto h
	}
	Fn9876(m)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	G = *(*int32)(unsafe.Add(a, _consts[54]))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn9904(m, b+8, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9905(m, G, b+8, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if J != 1 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if K == 6 {
		goto e
	}
	Fn11638(m, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	if l3 != 0 {
		goto i
	}
	P = Fn9860(m, l0, 80, b+8, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = P
j:
	f = 4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if R != 1 {
		d = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v == 0 {
		goto k
	}
	o = v
l:
	p = *(*int32)(unsafe.Add(a, uint32(u)+16))
	U = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p+(U|o)<<2)))
	if w == -1 {
		goto m
	}
	q = w + p
	x = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if x == e {
		s = q
		goto f
	}
	i = q
	j = x
n:
	V = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if V != o {
		goto d
	}
	if j == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if y != W {
		goto d
	}
	X = Fn27942(m, j+16, e+16, y)
	a = m.M
	if X == 0 {
		s = i
		goto f
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == -1 {
		goto o
	}
	r = z + p
	A = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if A != e {
		i = r
		j = A
		goto n
	}
	s = r
f:
	k = s
g:
	if k != 0 {
		goto p
	}
	if l2 != 0 {
		d = f
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ad != 1 {
		d = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if ae != 20 {
		d = f
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(n)+16))
	an = *(*int64)(unsafe.Add(a, uint32(n+24)))
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(n+32))))
	if am^8315178041243628648|(an^7307195284741582704)|(ao^1919247457) != 0 {
		d = f
		goto b
	}
	Fn11863(m, 8192, 8944874, 0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	d = f
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if g == 173 {
		goto q
	}
	h = 3
r:
	switch l2 - 1 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	default:
	}
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(C)
c:
	m.G0 = b + 32
	return c
a:
	return 0
i:
	N = Fn9921(m, l0, 80, b+8, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = N
	goto j
k:
	S = Fn11765(m, e)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = T
	goto l
m:
	k = 0
	goto g
o:
	k = 0
	goto g
p:
	B = 2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y != 1 {
		d = B
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = m.T0[aa].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l)+9)) = uint8(ab)
	d = B
	goto b
q:
	h = 1
	goto r
w:
	ak = h*5 + g
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ak)
	goto c
v:
	aj = h<<2 + g
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(aj)
	goto c
u:
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(D)
	ai = h*3 + g
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ai)
	goto c
t:
	ah = h<<1 + g
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ah)
	goto c
s:
	ag = g + h
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ag)
	goto c
}
func Fn10353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, s, b, t, u, v, d, e, l, n, w, x, c, y, z, g int32
	var A, B, C, D, E, F, G, H, I, J, K, h, o, L, i, N int32
	var O, P, f, Q, R, S, T, U, V, W, j, X, p, Y, q, Z int32
	var aa, ab, r, ac int32
	k = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	if l1 == k {
		goto h
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if u != 0 {
		d = l1
		goto d
	}
	Fn10093(m, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = 25636024
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if l&6 != 0 {
		goto i
	}
	switch l - 1 {
	case 0:
		goto j
	default:
		c = k
	case 7:
		goto k
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	g = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, 0, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	Fn11869(m, 0, 8413814, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = f + 16
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if T == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+U)+8)) = 1
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+53)))
	if V&6 == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	j = l3 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if X == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Y - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = ab - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r == 0 {
		goto m
	}
f:
	m.G0 = b + 32
	return
h:
	d = 0
	goto d
a:
	return
i:
	c = l3 + e
	goto b
k:
	n = l3 + e
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w != 0 {
		c = n
		goto b
	}
	Fn10097(m, e, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 25636024
	goto b
j:
	c = e
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[56])))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, b, g, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto n
	}
o:
	if b+16 == g {
		goto p
	}
q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if J == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = l3 + K
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if o&65280 == 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = N + 1
g:
	Fn11796(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto e
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+32))
	m.T0[G].(func(*base.Module, int32, int32, int32))(m, l0, d, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto o
p:
	Fn11796(m, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto q
m:
	Fn11591(m, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn10597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, k, l, n, o, C, D, f, p, E, g, F, G, c, q int32
	var r, H, I, J, b, K, L, N, s, O, P, t, u, v, Q, h int32
	var w, R, e, S, x, T, U, d, y, V, W, i, j, X, z, Y int32
	var Z, aa int32
	var ab, ac int64
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto g
	}
	f = n
	p = o
h:
	if p&255 == 6 {
		goto i
	}
	g = Fn11641(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if g != 0 {
		c = g
		q = g
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+G)+8)) = 0
a:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = m.G0
	m.G0 = aa + 32
	return Z + 28
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10097(m, l, l0)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		D = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
		f = 25636024
		p = D
		goto h
	}
b:
	return 0
d:
	r = 0
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(k)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+20))
	b = m.T0[J].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, q, r, r, l0+H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if L&64 != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
c:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+P != b {
		goto j
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if U != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if z&65280 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Y + 1
	goto a
i:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	q = E
	goto d
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t&65280 == 0 {
		e = b
		goto e
	}
	if t&255 == 10 {
		goto l
	}
	h = b
m:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
	e = h
e:
	ab = *(*int64)(unsafe.Add(a, uint32(e)))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + S
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(x))) = ab
	goto a
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = u + 8
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if Q == 0 {
		e = v
		goto e
	}
	h = v
	goto m
k:
	ac = *(*int64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn9481(m, d)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, x, g, o, p, y, z, f, A, B, b, q, r, C, s int32
	var h, D, E, t, F, d, j, G, H, k, I, J, K, e, L, N int32
	var i, O, P, Q, R, S, l, u, n, T, U, V, W, v, X, Y int32
	var Z int32
	var aa int64
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + x
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = l0 + o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if y == 0 {
		goto f
	}
	f = p
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + B
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if q != 8 {
		goto h
	}
	s = g
i:
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if D == 6 {
		goto j
	}
	t = Fn11646(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = t
	j = t
k:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	k = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 1, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if k == 0 {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S != 15 {
		l = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
a:
	if d == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if V&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return Z + 28
f:
	Fn10097(m, o, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		f = 25636024
		goto g
	}
b:
	return 0
e:
	Fn10314(m, g, f, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	u = A & 3
	if u == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if T&33554431 == 0 {
		goto a
	}
	Fn10096(m, b, l, n, u)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
h:
	if q != 10 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if C != 8 {
		goto e
	}
	s = r + 8
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	d = 0
	j = E
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	e = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, 1, c, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if b == e {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	if R == 0 {
		l = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto a
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N != 10 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 1 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	Fn9481(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, c, x, y, z, b, f, g, o, p, A, q, h, B, C int32
	var D, E, r, F, d, j, G, H, k, I, J, K, e, L, N, i int32
	var O, P, Q, R, S, s, T, U, t, V, W, l, X, u, Y, v int32
	var Z, aa, ab int32
	var ac int64
	n = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	b = l0 + z
	f = l0 + y
	g = l0 + x
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o != 8 {
		goto g
	}
	q = g
h:
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if B != 6 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	d = n
	j = C
j:
	G = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+36))
	k = m.T0[H].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if k == 0 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if S != 15 {
		s = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
b:
	if d == 0 {
		goto c
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if T&64 != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	t = U - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn9438(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
c:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if X == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	v = Y - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, Z)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return ab + 28
i:
	r = Fn11646(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = r
	j = r
	goto j
d:
	Fn10314(m, g, f, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto c
l:
	Fn10091(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
g:
	switch o {
	case 0:
		goto l
	default:
		goto d
	case 10:
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if A != 8 {
		goto d
	}
	q = p + 8
	goto h
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	e = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, h, j, 2, c, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b == e {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	if R == 0 {
		s = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15
	goto b
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if N != 10 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != 1 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(i)+8))
	P = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(e))) = ac
	Fn9481(m, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, k, l, n, o, B, C, f, p, D, g, E, F, c, q int32
	var G, H, I, b, J, K, L, r, N, O, s, t, u, P, h, v int32
	var Q, e, R, w, S, T, d, x, U, V, i, j, W, y, X, Y int32
	var Z int32
	var aa, ab int64
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if o == 0 {
		goto g
	}
	f = n
	p = o
h:
	if p&255 == 6 {
		goto i
	}
	g = Fn11641(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if g != 0 {
		c = g
		q = g
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+F)+8)) = 0
a:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = m.G0
	m.G0 = Z + 32
	return Y + 28
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10097(m, l, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		C = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
		f = 25636024
		p = C
		goto h
	}
b:
	return 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = *(*int32)(unsafe.Add(a, uint32(k)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H)+20))
	b = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, k, q, 3, 0, l0+G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if K&64 != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+O != b {
		goto j
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if T != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x == 1 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = x - 1
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if y&65280 == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X + 1
	goto a
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	c = 0
	q = D
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s&65280 == 0 {
		e = b
		goto e
	}
	if s&255 == 10 {
		goto l
	}
	h = b
m:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
	e = h
e:
	aa = *(*int64)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	w = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(w))) = aa
	goto a
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = t + 8
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t)+17)))
	if P == 0 {
		e = u
		goto e
	}
	h = u
	goto m
k:
	ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn9481(m, d)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, aa, c, f, ab, ac, g, B, C, D, ad, ae, af, E, F, ag int32
	var ah, h, G, d, s, H, ai, I, t, J, i, j, aj, K, ak, al int32
	var L, u, N, v, k, O, e, w, P, am, Q, x, R, l, n, an int32
	var S, ao, ap, T, y, U, z, o, V, b, aq, ar, as, at, p, au int32
	var av, q, W, X, Y, aw, ax, A, ay, az, aA, aB, aC, aD, r int32
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(Z+aa)))
	if c == 0 {
		goto f
	}
	if c&1 != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + ac
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if B&65280 == 0 {
		r = l1
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if C&15 != 8 {
		goto m
	}
	D = 0
n:
	if D == 0 {
		goto o
	}
	Fn11800(m, g)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	r = l1
b:
	return r + 28
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = 16
	F = af + E
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = m.G0
	h = ah - E
	m.G0 = h
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	s = *(*int32)(unsafe.Add(a, uint32(G)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(s+(H|ai)<<2)))
	if I == -1 {
		goto p
	}
	t = I + s
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if J == d {
		v = t
		goto g
	}
	i = t
	j = J
q:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aj != H {
		goto c
	}
	if j == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != ak {
		goto c
	}
	al = Fn27942(m, j+16, d+16, K)
	a = m.M
	if al == 0 {
		v = i
		goto g
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto r
	}
	u = L + s
	N = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if N != d {
		i = u
		j = N
		goto q
	}
	v = u
g:
	k = v
h:
	if k == 0 {
		goto s
	}
	V = k
t:
	b = *(*int32)(unsafe.Add(a, uint32(V)))
	if b != 0 {
		goto u
	}
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	Fn11869(m, 0, 9283085, h)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+at)+8)) = 0
d:
	m.G0 = h + 16
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = aD
	goto b
m:
	D = C & 128
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
	r = l1
	goto b
a:
	return 0
u:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = l0 + av
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if W&65280 == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if X&15 != 8 {
		goto v
	}
	Y = 0
w:
	if Y == 0 {
		goto x
	}
	Fn11800(m, q)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A&4 != 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(aB+aC))) = b
	goto d
p:
	k = 0
	goto h
r:
	k = 0
	goto h
s:
	if ag&2048 == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, _consts[58]))
	e = *(*int32)(unsafe.Add(a, uint32(F)+16))
	w = *(*int32)(unsafe.Add(a, uint32(O)+16))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	am = *(*int32)(unsafe.Add(a, uint32(O)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(w+(P|am)<<2)))
	if Q == -1 {
		goto z
	}
	x = Q + w
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R == e {
		z = x
		goto k
	}
	l = x
	n = R
A:
	an = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if an != P {
		goto e
	}
	if n == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if S != ao {
		goto e
	}
	ap = Fn27942(m, n+16, e+16, S)
	a = m.M
	if ap == 0 {
		z = l
		goto k
	}
e:
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if T == -1 {
		goto B
	}
	y = T + w
	U = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if U != e {
		l = y
		n = U
		goto A
	}
	z = y
k:
	o = z
l:
	if o == 0 {
		goto i
	}
	V = o
	goto t
z:
	o = 0
	goto l
B:
	o = 0
	goto l
v:
	Y = X & 128
	goto w
x:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aw + 1
	goto j
y:
	if A&16 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A | 16
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn10078(m, b, ay)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA & -17
	goto d
}
func Fn10789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, e, Y, Z, aa, ab, ac, g, ad, ae, af, y, ag, z, ah, d int32
	var A, ai, aj, ak, B, al, C, am, D, E, h, an, ao, F, n, o int32
	var ap, aq, ar, p, as, at, au, G, av, aw, f, q, H, ax, I, r int32
	var J, i, j, ay, K, az, aA, L, s, N, t, u, aB, O, aC, aD int32
	var k, P, aE, aF, aG, Q, aH, R, aI, S, T, l, aJ, aK, U, v int32
	var w, aL, aM, aN, c int32
	var b, V, x, W float64
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch Y {
	case 0:
		goto s
	case 1:
		goto h
	case 2:
		d = 0
		goto c
	case 3:
		goto t
	default:
	case 5:
		goto u
	case 9:
		goto v
	}
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+184))
	Fn11870(m, aM, l1, 3)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
w:
	c = 0
b:
	m.G0 = e + 16
	return c
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	Fn11863(m, 2, 9241943, e)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	P = 0
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aE&4 != 0 {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+(aI|k)<<2)))
	if S == -1 {
		v = P
		goto d
	}
	T = S
y:
	l = T + R
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aJ != k {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aK != 0 {
		goto i
	}
	w = l
j:
	c = w
	goto b
h:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aq&64 == 0 {
		goto z
	}
A:
	p = 0
	Fn11863(m, 8192, 8940111, p)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if at&64 != 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = au - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	if G != 0 {
		goto k
	}
	Fn11314(m, l0)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	c = p
	goto b
s:
	Fn10093(m, l2)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto h
c:
	A = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ai&4 != 0 {
		goto B
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+(am|d)<<2)))
	if D == -1 {
		n = A
		goto e
	}
	E = D
C:
	h = E + C
	an = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if an != d {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if ao != 0 {
		goto l
	}
	o = h
m:
	c = o
	goto b
t:
	d = 1
	goto c
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Z&64 == 0 {
		goto D
	}
E:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto F
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto G
	}
	g = base.I32_trunc_sat_f64_s(b)
n:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		goto f
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto f
	}
	if base.F64_eq(b, base.F64_convert_i32_s(g)) != 0 {
		goto f
	}
	Fn11643(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
f:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ae&64 != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = af - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	if y != 0 {
		goto o
	}
	Fn11314(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto w
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa + 1
	goto E
F:
	Fn11644(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		g = 0
		goto n
	}
a:
	return 0
G:
	Fn11644(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	V = float64(4.294967296e+09)
	x = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), V)), b)
	if base.F64_lt(x, float64(0)) != 0 {
		goto H
	}
	W = x
I:
	g = base.I32_trunc_sat_f64_u(W)
	goto n
H:
	W = base.F64_add(base.F64_ceil(x), V)
	goto I
o:
	z = 0
	ah = *(*int32)(unsafe.Add(a, _consts[7]))
	if ah == z {
		d = g
		goto c
	}
	c = z
	goto b
e:
	o = n
	goto m
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) < uint32(aj) {
		goto J
	}
K:
	o = 0
	goto m
J:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = ak + d<<4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if al != 0 {
		n = B
		goto e
	}
	goto K
L:
	n = A
	goto e
l:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != -1 {
		E = F
		goto C
	}
	goto L
z:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ar + 1
	goto A
k:
	aw = *(*int32)(unsafe.Add(a, _consts[7]))
	if aw != 0 {
		c = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[48]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = *(*int32)(unsafe.Add(a, uint32(q+(H|ax)<<2)))
	if I == -1 {
		goto M
	}
	r = I + q
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J == f {
		t = r
		goto p
	}
	i = r
	j = J
N:
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ay != H {
		goto g
	}
	if j == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K != az {
		goto g
	}
	aA = Fn27942(m, j+16, f+16, K)
	a = m.M
	if aA == 0 {
		t = i
		goto p
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if L == -1 {
		goto O
	}
	s = L + q
	N = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if N != f {
		i = s
		j = N
		goto N
	}
	t = s
p:
	u = t
q:
	c = u
	goto b
M:
	u = 0
	goto q
O:
	u = 0
	goto q
d:
	w = v
	goto j
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(k) < uint32(aF) {
		goto P
	}
Q:
	w = 0
	goto j
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = aG + k<<4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if aH != 0 {
		v = Q
		goto d
	}
	goto Q
r:
	v = P
	goto d
i:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U != -1 {
		T = U
		goto y
	}
	goto r
	goto r
}
func Fn10840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, b, H, q, I, J, r, c, s, t, K, k, u, v, f, L int32
	var N, w, O, P, g, h, x, l, Q, R, y, S, T, z, U, i int32
	var A, V, B, j, C, W, D, E, n, F, o, X, d, e, Y, p int32
	G = m.G0
	b = G - 16
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if q == 0 {
		goto b
	}
	I = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b+8, b+12, b+4, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s&4194304 != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto f
	}
	g = 33554432
	h = r
c:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x == 2 {
		goto g
	}
	i = c
	A = x
h:
	V = *(*int32)(unsafe.Add(a, uint32(i)+44))
	B = l1 + V + 3
	if A&255 == 1 {
		n = i
		F = B
		goto i
	}
	j = i
	C = B
j:
	W = *(*int32)(unsafe.Add(a, uint32(j)+60))
	D = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(D) < uint32(l1) {
		goto k
	}
	E = l1
l:
	n = j
	F = W + C - E
i:
	o = F << 4
	X = *(*int32)(unsafe.Add(a, _consts[59]))
	d = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(X-d) < uint32(o) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = d + o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	p = d
d:
	m.G0 = b + 16
	return p
f:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P + 1
	g = 35652360
	h = f
	goto c
b:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	w = 0
	Fn11869(m, w, 8838123, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		p = w
		goto d
	}
a:
	return 0
e:
	t = c - 48
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto n
	}
	u = 37748736
o:
	if k != 0 {
		goto p
	}
	v = r
q:
	g = s&8388608 | u
	h = v
	goto c
n:
	u = 37749512
	goto o
p:
	v = k
	goto q
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l&1 != 0 {
		goto r
	}
	y = l
s:
	if y != 0 {
		goto t
	}
	Fn10109(m, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	i = z
	A = U
	goto h
r:
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+l)))
	y = R
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)+44))
	j = c
	C = l1 + S + 3
	goto j
k:
	E = D
	goto l
m:
	e = Fn10053(m, o)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = g | 262144
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	p = e
	goto d
}
func Fn10863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, d, C, g, o, p, D, e, q, r, s, E, t, h int32
	var F, G, i, H, I, J, c, j, K, L, f, N, O, P, k, Q int32
	var R, u, S, T, U, V, v, W, X, l, Y, w, Z, x, aa, ab int32
	var ac, n, ad, y, ae, z, af, ag, ah int32
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + C
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if o == 12 {
		goto h
	}
	e = g
	q = o
i:
	r = q & 255
	if r != 8 {
		goto j
	}
	t = e
k:
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F == 6 {
		goto l
	}
	i = Fn11641(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i != 0 {
		c = i
		j = i
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 0
b:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if Y == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	Z = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Z - 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	if x != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11795(m, aa)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = l0 + ac
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if ad == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ae - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn11795(m, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return ah + 28
d:
	K = *(*int32)(unsafe.Add(a, uint32(h)+20))
	L = *(*int32)(unsafe.Add(a, uint32(K)+36))
	f = m.T0[L].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, j, 2, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if f != 0 {
		goto m
	}
	Fn10862(m, h, j, b, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if U&64 != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	v = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
g:
	Fn10314(m, e, d, l1, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	e = p
	q = D
	goto i
j:
	if r != 10 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if E != 8 {
		goto g
	}
	t = s + 8
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	c = 0
	j = G
	goto d
a:
	return 0
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if O == 15 {
		goto n
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto o
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if R&33554431 != 0 {
		goto p
	}
	u = 0
q:
	Fn10428(m, f, u, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
n:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+P)+8)) = 1
	goto c
o:
	Fn10428(m, f, 0, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
p:
	u = k
	goto q
}
func Fn10912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, g, t, h, i, d, u, v, w, x, y, z, A, B, C int32
	var D, E, F, c, G, H, j, I, k, J, K, l, n, L, N, O int32
	var o, p, P, q, Q, R, e int32
	var f, S, r float64
	_, _ = J, N
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = l0 + s
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 10 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	b = E + 8
	goto f
a:
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G != 0 {
		goto h
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if j != 18 {
		goto i
	}
	if c == 0 {
		goto j
	}
	J = 25491588
	K = *(*int32)(unsafe.Add(a, _consts[61]))
	l = K - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto k
	}
l:
	L = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if L == 1 {
		q = n
		goto c
	}
	e = n
d:
	return e
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	c = base.B2i32(F != 0)
	goto a
g:
	switch g - 3 {
	case 0:
		goto b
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
		goto r
	default:
	}
s:
	c = 0
	goto a
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = base.B2i32(D != 0)
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if z == 3283 {
		goto t
	}
	A = Fn11660(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	c = A
	goto a
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	c = base.B2i32(w != 0)
	goto a
b:
	c = 1
	goto a
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(i) {
		goto b
	}
	d = 0
	if i == d {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if u == 48 {
		c = d
		goto a
	}
	goto b
n:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto u
	}
	r = f
v:
	if base.F64_ne(r, float64(0)) != 0 {
		goto b
	}
	goto s
u:
	Fn11636(m, 18)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		S = *(*float64)(unsafe.Add(a, uint32(b)))
		r = S
		goto v
	}
e:
	return 0
t:
	c = 1
	goto a
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	return H
c:
	Q = Fn10119(m, l0, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto e
	}
	e = Q
	goto d
w:
	if c != 0 {
		goto x
	}
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[61]))
	o = O - 1
	*(*int32)(unsafe.Add(a, _consts[61])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto y
	}
z:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if P != 1 {
		e = p
		goto d
	}
	q = p
	goto c
i:
	if j == 34 {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto A
	}
	k = 3
B:
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = k
	return l1 + 28
A:
	k = 2
	goto B
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
x:
	return l1 + 56
y:
	*(*int32)(unsafe.Add(a, _consts[61])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto z
}
func Fn10945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, n, w, x, y, c, h, i, k, z, o, A, B, e int32
	var p, q, r, C, l, s, D, j, E, F, d, G, H, t, I, J int32
	var u, K, L, v, N, O, P, Q int32
	var R, S, T int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if g&6 != 0 {
		goto g
	}
	switch g - 1 {
	case 0:
		i = f
		goto h
	default:
		c = 0
		h = g
	case 7:
		goto i
	}
c:
	if h&3 == 0 {
		goto j
	}
	i = c
h:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
	if A != 1 {
		goto a
	}
	if o&65280 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	N = *(*int32)(unsafe.Add(a, _consts[63]))
	if v == N {
		goto k
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, _consts[64])) = P
	Fn11220(m, b, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	return 1
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if F == 10 {
		goto m
	}
	T = *(*int64)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	goto a
e:
	p = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if p&65280 == 0 {
		j = e
		goto f
	}
	if p&255 == 10 {
		goto n
	}
	l = e
o:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	j = l
f:
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	goto a
j:
	if h&255 != 8 {
		goto l
	}
	e = c
	goto e
g:
	c = l0 + f
	h = g
	goto c
i:
	n = l0 + f
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if w != 0 {
		e = n
		goto e
	}
	Fn10097(m, f, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		c = 25636024
		h = y
		goto c
	}
b:
	return 0
n:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = q + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if C == 0 {
		j = r
		goto f
	}
	l = r
	goto o
m:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int64)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	t = H - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t == 0 {
		goto p
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if J == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K + 1
	goto a
p:
	Fn9481(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
k:
	Fn11604(m, v, b+88)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn11035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, q, e, r, s, i, t, h, u, v, w, x, f, y, j int32
	var z, A, B, C, d, D, k, E, F, G, H, I, J, b, l, K int32
	var n, o, L, N, O, p, P, Q, R, S int32
	var T int64
	_, _, _ = J, L, Q
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != -1 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn9829(m, l0+A, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if C&32 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F&-1008 != 0 {
		goto c
	}
	Fn11207(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+26)))
	if I&4 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = c
b:
	return l1 + 28
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(q+g)))
	if e != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = Fn11304(m, 25637356, base.I32_rotl(t, int32(26)))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v == 1 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	j = l0 + x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(z+g))) = f
	goto d
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	i = l0 + r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	goto d
a:
	return 0
j:
	Fn9829(m, h, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto k
g:
	Fn11591(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
h:
	J = 25636336
	b = *(*int32)(unsafe.Add(a, _consts[65]))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[65])) = l
	T = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, _consts[60])) = T
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = K - b
	if n == 16384 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, _consts[68]))
	if 31 < uint32(p) {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	if n != P {
		goto e
	}
	Q = 25637460
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, _consts[68])) = p + 1
	*(*int32)(unsafe.Add(a, _consts[70])) = b
	goto b
l:
	o = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(o) <= 31 {
		goto m
	}
	Fn9438(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
m:
	L = 25637468
	N = *(*int32)(unsafe.Add(a, _consts[67]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int32)(unsafe.Add(a, _consts[66])) = o + 1
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	goto b
e:
	Fn9438(m, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, C, D, E, F, i, f, j, G, c, H, k, I, l, J, n int32
	var K, o, p, L, q, r, N, O, P, s, e, Q, t, R, S, T int32
	var U, V, h, W, u, X, Y, Z, g, v, aa, d, ab, w, ac, x int32
	var ad, y, ae, z, A, af, B, ag, ah int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b != 0 {
		goto f
	}
g:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if C&16 != 0 {
		goto h
	}
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(F)+60))
	if i != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r&134217728 != 0 {
		goto l
	}
	s = r
m:
	if s&2097152 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	t = Q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S&-1008 != 0 {
		goto d
	}
	Fn11207(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
d:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	if U == 1 {
		goto o
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+26)))
	if V&8 != 0 {
		goto p
	}
q:
	if l1 == 0 {
		goto r
	}
e:
	Fn9438(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn10105(m, D)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto i
	}
a:
	return
j:
	f = b + 57
	j = i
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f-9)))
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == 0 {
		goto t
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == 26 {
		goto u
	}
	o = c
	p = l
v:
	if p&-1008 != 0 {
		goto b
	}
	Fn11207(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	q = j - 1
	if q != 0 {
		f = f + 16
		j = q
		goto s
	}
	goto k
t:
	Fn11795(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
u:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if J&2 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = n
	p = K
	goto v
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10114(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = P
	goto m
n:
	Fn11591(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	return
p:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	W = *(*int32)(unsafe.Add(a, uint32(h)+60))
	u = 4
	X = *(*int32)(unsafe.Add(a, uint32(h)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = b + W<<(uint(u)%32) + X<<(uint(u)%32) + 48
	v = Y - Z
w:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if aa == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	w = ab - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x == 26 {
		goto y
	}
	z = d
	A = x
z:
	if A&-1008 != 0 {
		goto c
	}
	Fn11207(m, z)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
c:
	B = v + 1
	if B != 0 {
		g = g + 16
		v = B
		goto w
	}
	goto q
x:
	Fn11795(m, d)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if ad&2 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = y
	A = ae
	goto z
r:
	Fn11221(m, l0, b, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn11292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, b, y, z, A, ae, af, ag, ah, ai, aj, ak, al, e, B, C int32
	var D, j, c, E, d, am, k, F, an, l, G, ao, n, H, ap, o int32
	var I, aq, p, J, ar, K, L, as, N, i, O, at, P, au, Q, R int32
	var f, av, q, aw, r, s, t, S, T, U, u, V, v, W, X, ax int32
	var ay, az, aA, aB, aC, aD, aE, w, Y, aF, Z, aa, aG, aH, ab, aI int32
	var aJ, aK, aL, g, h, ac, aM, aN, aO, aP, ad, aQ, aR, aS int32
	var aT, aU int64
	_, _ = az, aD
	x = 5381
	if 8 <= uint32(l2) {
		goto l
	}
	c = l1
	E = l2
	d = x
m:
	switch E - 1 {
	case 0:
		K = c
		L = d
		goto c
	case 1:
		p = c
		J = d
		goto d
	case 2:
		o = c
		I = d
		goto e
	case 3:
		n = c
		H = d
		goto f
	case 4:
		l = c
		G = d
		goto g
	case 5:
		k = c
		F = d
		goto h
	case 6:
		goto n
	default:
		N = d
	}
o:
	i = N | -2147483648
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O&12 != 0 {
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P+(au|i)<<2)))
	if Q == -1 {
		goto i
	}
	R = Q
q:
	f = R + P
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if av != i {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if q == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aw != l2 {
		goto b
	}
	r = 0
	if l2 == r {
		v = r
		goto j
	}
	s = q + 16
	t = l1
	S = l2
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if T == U {
		goto s
	}
	v = T - U
j:
	if v == 0 {
		goto t
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W != -1 {
		R = W
		goto q
	}
i:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(aB) < uint32(aC) {
		goto k
	}
	aD = Fn11287(m, l0, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + Y
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aF + Y
	Z = 24
	aa = l2&-8 + Z
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = aH & 128
	if ab != 0 {
		goto u
	}
	aK = Fn9485(m, aa)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	g = aK
v:
	h = w*Z + aG
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ab | 22
	ac = g + 16
	if l2 != 0 {
		goto w
	}
x:
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+ac))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = i
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN & -17
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	aU = *(*int64)(unsafe.Add(a, uint32(l3)))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aO
	*(*int64)(unsafe.Add(a, uint32(h))) = aU
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = (aP | i) << 2
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(ad+aQ)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(aS+ad))) = w * 24
	return h
l:
	b = l1
	y = l2
	z = x
y:
	A = 7
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+A))))
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	B = ae + (af+(ag+(ah+(ai+(aj+(ak+(al+z*e)*e)*e)*e)*e)*e)*e)*e
	C = 8
	D = b + C
	j = y - C
	if uint32(A) < uint32(j) {
		b = D
		y = j
		z = B
		goto y
	}
	c = D
	E = j
	d = B
	goto m
c:
	as = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = as + L*33
	goto o
d:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	K = p + 1
	L = ar + J*33
	goto c
e:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	p = o + 1
	J = aq + I*33
	goto d
f:
	ap = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = n + 1
	I = ap + H*33
	goto e
g:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	n = l + 1
	H = ao + G*33
	goto f
h:
	an = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	l = k + 1
	G = an + F*33
	goto g
n:
	am = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	k = c + 1
	F = am + d*33
	goto h
z:
	az = Fn11266(m, l0, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto i
p:
	if O&8 == 0 {
		goto z
	}
	Fn11264(m, l0)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto k
	}
a:
	return 0
t:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if X != 0 {
		goto A
	}
B:
	aT = *(*int64)(unsafe.Add(a, uint32(l3)))
	ay = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(f))) = aT
	return f
s:
	u = 1
	V = S - u
	if V != 0 {
		s = s + u
		t = t + u
		S = V
		goto r
	}
	v = r
	goto j
A:
	m.T0[X].(func(*base.Module, int32))(m, f)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto B
u:
	aI = Fn9436(m, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	g = aI
	goto v
w:
	base.MemoryCopy(m, ac, l1, l2)
	goto x
}
func Fn11401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, b, o, p, q, r, s, h, I, t, J, K, L, u, v int32
	var i, w, e, f, N, O, P, Q, R, S, T, x, j, y, z, A int32
	var c, U, B, V, C, W, X, D, E, k, F, G, Y, l, Z, aa int32
	var ab, ac, g, ad, ae, n int32
	var af int64
	_ = K
	d = 0
	H = m.G0
	b = H - 192
	m.G0 = b
	o = l0 + 38
	p = d
	q = d
	r = -1
	s = d
	h = d
f:
	if r != 1 {
		goto g
	}
	i = p
	w = q
	e = s
	f = h
h:
	if w == 0 {
		goto i
	}
	x = 1
j:
	*(*int32)(unsafe.Add(a, _consts[72])) = f
	j = i
	y = x
	z = e
	A = f
k:
	if l1 != 16 {
		goto b
	}
	if y == 0 {
		goto b
	}
	n = -1
c:
	m.G0 = b + 192
	return n
l:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(g)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ad
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+37)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	n = g
	goto c
a:
	goto l
d:
	X = int32(m.ExcTag)
	af = int64(m.ExcVals[0])
	m.ExcPending = 0
	if X == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return 0
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if I != 1 {
		n = 0
		goto c
	}
	t = l0 + 4
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J == 0 {
		goto o
	}
	K = 25636280
	L = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = b + 16
	u = b + 16
	v = b + 12
	if v == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	i = o
	w = 0
	e = t
	f = L
	goto h
o:
	j = o
	y = 1
	z = t
	A = h
	goto k
p:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = m.T0[N].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, O, P, Q, R, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	x = base.B2i32(S == -1)
	goto j
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == U {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B&64 != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	C = V - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto a
	}
	if B&128 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	Fn9438(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	goto a
q:
	Fn27978(m, c)
	a = m.M
	goto a
m:
	D = int32(af)
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	F = b + 12
	G = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if G == 0 {
		goto e
	}
	if F == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y == F {
		goto r
	}
	l = 0
s:
	if l != 0 {
		goto t
	}
	Fn12098(m, k, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	l = G
	goto s
t:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+180))
	p = Z
	q = E
	r = l
	s = aa
	h = ab
	goto f
}
func Fn11578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, b, D, E, ab, ac, o, p, ad, F, q, G, f, g, ae, H int32
	var af, ag, I, r, J, s, h, c, t, K, L, u, v, w, ah, N int32
	var x, ai, i, e, aj, ak, y, O, P, j, Q, k, z, R, S, al int32
	var A, am, T, an, ao, ap, aq, l, U, ar, as, V, at, W, B, X int32
	var au, av, Y, aw, C, ax, ay, n, az, aA, aB, aC, Z, aD, aE, aF int32
	var aG, aH, d int32
	_ = ab
	aa = m.G0
	b = aa - 48
	m.G0 = b
	D = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto l
	}
	o = E
m:
	p = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = *(*int32)(unsafe.Add(a, uint32(p+(ad|o)<<2)))
	if F == -1 {
		goto n
	}
	q = F + p
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G == l1 {
		s = q
		goto f
	}
	f = q
	g = G
o:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ae != o {
		goto c
	}
	if g == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if H != af {
		goto c
	}
	ag = Fn27942(m, g+16, l1+16, H)
	a = m.M
	if ag == 0 {
		s = f
		goto f
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if I == -1 {
		goto p
	}
	r = I + p
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if J != l1 {
		f = r
		g = J
		goto o
	}
	s = r
f:
	h = s
g:
	if h == 0 {
		goto q
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&1 != 0 {
		A = t
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[73]))
	if K == 0 {
		goto r
	}
	i = t
	e = K
s:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aj == e {
		A = i
		goto d
	}
	if i&4 == 0 {
		goto t
	}
u:
	S = 0
	if l2 == 3 {
		d = S
		goto a
	}
	Fn11544(m, c, l0, l1)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
	d = S
a:
	m.G0 = b + 48
	return d
v:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ao&16 != 0 {
		goto h
	}
	ap = Fn9565(m, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if ap == 0 {
		goto h
	}
	d = 0
	goto a
i:
	if l2 == 3 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	T = 0
	Fn11869(m, T, 9031892, b)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	d = T
	goto a
l:
	ab = Fn11765(m, l1)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = ac
	goto m
n:
	h = 0
	goto g
p:
	h = 0
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto i
d:
	if A&16 != 0 {
		goto v
	}
	goto i
r:
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	if L != 0 {
		goto x
	}
y:
	x = 0
j:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ai
	e = x
	goto s
x:
	u = L
z:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto A
	}
B:
	N = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if N != 0 {
		u = N
		goto z
	}
	goto y
A:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ah != 1 {
		x = w
		goto j
	}
	if w != 0 {
		x = w
		goto j
	}
	goto B
t:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+32))
	y = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if e == 0 {
		goto C
	}
	O = 1
	if y == e {
		z = O
		goto k
	}
	P = y
D:
	j = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if j != 0 {
		goto E
	}
F:
	if j != 0 {
		z = O
		goto k
	}
	Q = e
G:
	k = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if y != k {
		goto H
	}
I:
	z = base.B2i32(k != 0)
k:
	R = z
J:
	if R != 0 {
		A = i
		goto d
	}
	goto u
C:
	R = 0
	goto J
E:
	if e != j {
		P = j
		goto D
	}
	goto F
H:
	if k != 0 {
		Q = k
		goto G
	}
	goto I
b:
	return 0
w:
	d = 0
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = l & 1
	if U != 0 {
		goto K
	}
	V = l
L:
	if V != 0 {
		goto M
	}
	Fn11577(m, l0)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = W
	X = W & 1
N:
	if X != 0 {
		goto O
	}
	Y = B
P:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Y + aw<<4
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if ax == 12 {
		goto Q
	}
	n = C
R:
	if l2&-3 != 0 {
		goto e
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if az != 0 {
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if aA&33554431 == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	Z = 0
	Fn11869(m, Z, 8656453, b+32)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	d = Z
	goto a
K:
	ar = *(*int32)(unsafe.Add(a, _consts[16]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+l)))
	V = as
	goto L
M:
	B = l
	X = U
	goto N
O:
	au = *(*int32)(unsafe.Add(a, _consts[16]))
	av = *(*int32)(unsafe.Add(a, uint32(au+B)))
	Y = av
	goto P
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(C)))
	n = ay
	goto R
e:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aE&2 == 0 {
		d = n
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	Fn11863(m, 8192, 8476694, b+16)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	d = n
	goto a
}
func Fn11602(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, X, b, k, s, t, l, Y, Z, u, aa, v, ab, d, e, c int32
	var w, n, f, x, g, ac, ad, y, z, A, B, o, p, C, D, E int32
	var F, h, i, ae, af, G, H, I, J, K, L, N, ag, q, ah, O int32
	var ai, P, aj, ak, al, Q, R, am, S, r, T, U, an, V, W int32
	_ = ak
	j = 0
	X = m.G0
	b = X - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[74]))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == j {
		goto c
	}
	K = s
d:
	L = 2
	N = k << (uint(L) % 32)
	ag = *(*int32)(unsafe.Add(a, uint32(l1+N)))
	if ag != L {
		goto e
	}
	R = K
f:
	m.T0[R].(func(*base.Module, int32))(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if k == 1 {
		goto a
	}
	S = 4
	r = l1 + S
	T = N - S
g:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if U == 0 {
		goto a
	}
	m.T0[U].(func(*base.Module, int32))(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	V = 4
	W = T - V
	if W != 0 {
		r = r + V
		T = W
		goto g
	}
a:
	m.G0 = b + 16
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(t)+36))
	if l&1 != 0 {
		goto h
	}
	u = l
i:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aa == 1 {
		goto j
	}
	v = 25641160
k:
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	d = 2
	e = u + ab<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	c = e + k<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	w = *(*int32)(unsafe.Add(a, _consts[75]))
	if w != 0 {
		goto l
	}
	D = c
	E = j
m:
	F = D - 4
	if uint32(c) < uint32(F) {
		goto n
	}
o:
	if E == 0 {
		goto p
	}
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 3 {
		goto a
	}
	K = J
	goto d
h:
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+l)))
	u = Z
	goto i
j:
	v = 25641164
	goto k
l:
	n = w
	f = c
	x = j
	g = e
r:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	m.T0[ac].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto s
	}
	z = x
	A = g
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto u
	}
	o = f
	p = z
v:
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		n = C
		f = o
		x = p
		g = A
		goto r
	}
	D = o
	E = p
	goto m
b:
	return
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	z = 1
	A = g + 4
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	o = f + 4
	p = 1
	goto v
n:
	h = c
	i = F
w:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i))) = af
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	G = 4
	H = h + G
	I = i - G
	if uint32(H) < uint32(I) {
		h = H
		i = I
		goto w
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto q
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ah == 1 {
		goto x
	}
	O = q + 60
y:
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	P = 4
	aj = *(*int32)(unsafe.Add(a, uint32(q)+44))
	ak = 25636356
	al = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, uint32(l0+ai<<(uint(P)%32)+aj<<(uint(P)%32)+32))) = al
	*(*int32)(unsafe.Add(a, _consts[63])) = l0
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q == 2 {
		goto a
	}
	R = Q
	goto f
x:
	O = l0 + 28
	goto y
}
func Fn11712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, G, b, u, c, l, d, v, w, x, f, n, j, H, g, y int32
	var I, J, z, K, A, o, p, q, r, B, L, s, C, t, e, i int32
	var N, O, D, E, P, Q, F, h int32
	k = 0
	G = m.G0
	b = G - 1024
	m.G0 = b
	u = l2 - 1
	if uint32(l3-l0) <= uint32(u) {
		goto b
	}
	c = l2 + 1
	l = -1024
c:
	d = b + l
	*(*int32)(unsafe.Add(a, uint32(d+1052))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1048))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1044))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1036))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1032))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1028))) = c
	*(*int32)(unsafe.Add(a, uint32(d+1024))) = c
	v = l + 32
	if v != 0 {
		l = v
		goto c
	}
	w = 3
	x = l2 & w
	if uint32(w) <= uint32(u) {
		goto d
	}
	p = k
e:
	q = l2 - p
	r = l1 + p
	B = x
f:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*int32)(unsafe.Add(a, uint32(b+L<<2))) = q
	s = 1
	C = B - s
	if C != 0 {
		q = q - s
		r = r + s
		B = C
		goto f
	}
g:
	t = l3 - l2
	if uint32(t) < uint32(l0) {
		goto h
	}
	e = l0
i:
	i = 0
j:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+i))))
	if N != O {
		goto k
	}
	D = i + 1
	if l2 != D {
		i = D
		goto j
	}
	h = e
a:
	m.G0 = b + 1024
	return h
b:
	h = k
	goto a
d:
	f = l2
	n = k
l:
	j = l1 + n
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	g = 2
	*(*int32)(unsafe.Add(a, uint32(b+H<<(uint(g)%32)))) = f
	y = 1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j+y))))
	*(*int32)(unsafe.Add(a, uint32(b+I<<(uint(g)%32)))) = f - y
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+g))))
	*(*int32)(unsafe.Add(a, uint32(b+J<<(uint(g)%32)))) = f - g
	z = 3
	K = int32(*(*uint8)(unsafe.Add(a, uint32(j+z))))
	*(*int32)(unsafe.Add(a, uint32(b+K<<(uint(g)%32)))) = f - z
	A = 4
	o = n + A
	if l2&-4 != o {
		f = f - A
		n = o
		goto l
	}
	if x == 0 {
		goto g
	}
	p = o
	goto e
h:
	h = 0
	goto a
m:
	h = E
	goto a
k:
	if l2 == i {
		goto n
	}
	E = 0
	if e == t {
		h = E
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+l2))))
	Q = *(*int32)(unsafe.Add(a, uint32(b+P<<2)))
	F = e + Q
	if uint32(F) <= uint32(t) {
		e = F
		goto i
	}
	goto m
n:
	h = e
	goto a
}
func Fn11937(m *base.Module, l0 int32) {
	a := m.M
	var L, c, j, N, b, O, t, P, Q, k, l, R, u, n, v, f int32
	var g, S, w, T, U, x, o, y, p, h, V, z, W, A, q, B int32
	var X, Y, C, e, Z, D, r, E, aa, d, ab, F, ac, ad, G, ae int32
	var af, s, ag, ah, ai, aj, ak, al, am, H, i, an, ao, I int32
	var ap, aq, J, K int64
	_, _, _ = P, ae, aj
	L = m.G0
	c = L - 16
	m.G0 = c
	j = l0 + 108
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b = Fn11703(m, N, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto h
	}
	k = t
i:
	l = *(*int32)(unsafe.Add(a, uint32(j)+16))
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l+(R|k)<<2)))
	if u == -1 {
		goto j
	}
	n = u + l
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v == b {
		p = n
		goto d
	}
	f = n
	g = v
k:
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if S != k {
		goto b
	}
	if g == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w != T {
		goto b
	}
	U = Fn27942(m, g+16, b+16, w)
	a = m.M
	if U == 0 {
		p = f
		goto d
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if x == -1 {
		goto l
	}
	o = x + l
	y = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if y != b {
		f = o
		g = y
		goto k
	}
	p = o
d:
	h = p
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if V == 10 {
		goto m
	}
	J = 1
n:
	if h != 0 {
		goto o
	}
	K = 0
p:
	if K == 0 {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(q)+12))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	C = Y + 2
	e = Fn9489(m, 1, B, C&-8+24)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B + C
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	D = e + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if r != 0 {
		goto r
	}
s:
	E = D + r
	aa = 8236
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(aa)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = ab + 1
	if F != 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if ac&64 != 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ad - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto c
	}
	Fn27978(m, d)
	a = m.M
c:
	ae = Fn11285(m, j, b, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if ag&64 == 0 {
		goto v
	}
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aj = Fn11285(m, l0+152, ai, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if al&64 != 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	H = am - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto f
	}
	Fn27978(m, b)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if an&64 != 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	I = ao - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	Fn27978(m, i)
	a = m.M
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.G0 = c + 16
	return
a:
	return
h:
	P = Fn11765(m, b)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = Q
	goto i
j:
	h = 0
	goto e
l:
	h = 0
	goto e
m:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aq = int64(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	J = ap ^ 7741528756228220275 | (aq ^ 25961)
	goto n
o:
	K = J
	goto p
q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	W = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if W&64 != 0 {
		goto x
	}
	A = 262
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	goto c
x:
	A = 6
	goto y
r:
	base.MemoryCopy(m, D, q+16, r)
	goto s
t:
	base.MemoryCopy(m, E+2, d+16, F)
	goto u
v:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah + 1
	goto w
}
func Fn11986(m *base.Module, l0 int32) {
	a := m.M
	var L, b, N, O, c, P, Q, R, S, v, w, d, T, U, V, W int32
	var X, x, y, h, i, z, o, Y, p, A, q, r, Z, B, aa, C int32
	var e, D, f, j, s, g, E, t, ab, ac, F, k, G, H, I, J int32
	var l, n, ad, ae, af, ag, ah, ai, aj, ak, u, K, al, am, an, ao int32
	var ap, aq int32
	L = m.G0
	b = L - 16
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if P == 1 {
		goto f
	}
	if c != 0 {
		goto g
	}
	u = 9355702
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	K = Fn27955(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	al = *(*int32)(unsafe.Add(a, _consts[79]))
	am = m.T0[al].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9099408, b+8, K, b+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9059(m, 9099408, ao, ap, l0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
f:
	Q = Fn11950(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto i
	}
	h = 9067148
	i = 0
	Fn27733(m)
	a = m.M
	z = Fn27947(m, h, 61)
	a = m.M
	if h == z {
		goto j
	}
	o = z - h
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[80]))))
	if Y != 0 {
		e = i
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if p == 0 {
		e = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if A == 0 {
		e = i
		goto b
	}
	q = A
	r = p + 4
k:
	Z = Fn27958(m, h, q, o)
	a = m.M
	if Z == 0 {
		goto l
	}
m:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C != 0 {
		q = C
		r = r + 4
		goto k
	}
	e = i
b:
	D = e
n:
	f = D
o:
	if f != 0 {
		goto p
	}
	if c != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 9355702
	J = 0
r:
	l = J
	n = 1
d:
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, 5, 9099408, b+8, l, b+12)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if ae != 0 {
		goto s
	}
t:
	if n != 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9438(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
i:
	S = *(*int32)(unsafe.Add(a, _consts[81]))
	v = 9
	w = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[82])))
	if w != 0 {
		goto u
	}
v:
	y = 0
w:
	f = y
	goto o
u:
	d = w
x:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if T != 1733 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if U != v {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = Fn27942(m, V, 9067148, v)
	a = m.M
	if W == 0 {
		X = *(*int32)(unsafe.Add(a, uint32(d)+16))
		y = X
		goto w
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if x != 0 {
		d = x
		goto x
	}
	goto v
j:
	D = 0
	goto n
y:
	e = B + 1
	goto b
l:
	B = q + o
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aa == 61 {
		goto y
	}
	goto m
p:
	j = Fn27955(m, f)
	a = m.M
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		l = j
		n = 1
		goto d
	}
	s = Fn27955(m, c)
	a = m.M
	g = s + j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	E = g + 1
	t = base.B2i32(uint32(E) < 32769)
	if t == 0 {
		goto z
	}
	F = b - (g+16)&-16
	m.G0 = F
	k = F
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	G = s + 1
	if G != 0 {
		goto B
	}
C:
	H = j + 1
	if H == 0 {
		l = g
		n = t
		goto d
	}
	base.MemoryCopy(m, k+s, f, H)
	l = g
	n = t
	goto d
z:
	ab = Fn9485(m, E)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	k = ab
	goto A
B:
	base.MemoryCopy(m, k, c, G)
	goto C
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	I = Fn27955(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = I
	goto r
s:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9059(m, 9099408, ag, ah, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto t
g:
	u = c
	goto h
}
func Fn12009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, e, c, O, o, P, v, g, Q, l, w, x, p, y, h, R int32
	var z, S, A, T, U, V, W, B, C, D, X, q, f, Y, Z, E int32
	var aa, F, ab, i, ac, ad, ae, b, G, af, ag, r, ah, ai, s, t int32
	var H, n, aj, ak, al, I, am, J, an, ao, K, ap, aq, k, L, u int32
	var ar, d int32
	var as, j int64
	_, _, _, _ = U, ao, aq, ar
	N = m.G0
	e = N - 176
	m.G0 = e
	c = Fn12033(m, 8484008, 67108864, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto f
	}
	if c < 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[83]))
	if c < o {
		goto h
	}
	if o != 0 {
		goto i
	}
	v = 64
j:
	g = v
k:
	if g <= c {
		g = g << 1
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, _consts[84]))
	l = Fn27980(m, Q, g*12)
	a = m.M
	if l == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[83]))
	x = (g - w) * 12
	if x != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, _consts[83])) = g
	*(*int32)(unsafe.Add(a, _consts[84])) = l
	p = l
o:
	y = 12
	h = p + c*y
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(R)
	z = p + l0*y
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	A = m.Gophper.Sock_accept(m, l0, c, S)
	a = m.M
	if A != 0 {
		goto p
	}
	as = *(*int64)(unsafe.Add(a, uint32(z)+4))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = as
	V = int32(uint32(l3)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+1)) = uint8(V)
	if l1 == 0 {
		d = c
		goto a
	}
	if l2 == 0 {
		d = c
		goto a
	}
	if c < 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, _consts[85]))
	if W <= c {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, _consts[86]))
	if B == 0 {
		goto s
	}
	C = B + c*20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 0 <= D {
		q = D
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if X != 1 {
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[29])) = 8
	q = -1
c:
	f = q
b:
	if f < 0 {
		d = c
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[83]))
	if f < Y {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[29])) = 57
	d = c
a:
	m.G0 = e + 176
	return d
f:
	return 0
g:
	d = -1
	goto a
l:
	ar = Fn27712(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = 48
	d = -1
	goto a
h:
	P = *(*int32)(unsafe.Add(a, _consts[84]))
	p = P
	goto o
i:
	v = o
	goto j
m:
	base.MemoryFill(m, l+w*12, int32(0), x)
	goto n
p:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(T)
	U = Fn27712(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[29])) = A
	d = -1
	goto a
q:
	f = c
	goto b
r:
	f = c
	goto b
s:
	f = c
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	F = m.Gophper.Sock_name(m, f, int32(1), e+16, int32(159), e+12)
	a = m.M
	if F != 0 {
		goto w
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = e + 16
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(ab+i))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ae = m.G0
	b = ae - 96
	m.G0 = b
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	if ad == 3 {
		goto x
	}
	r = Fn27961(m, i, 58)
	a = m.M
	if r == 0 {
		goto y
	}
	ai = Fn27927(m, r+1)
	a = m.M
	s = r - i
	t = ai
z:
	H = 47
	if uint32(H) <= uint32(s) {
		goto A
	}
	n = s
B:
	if n != 0 {
		goto C
	}
D:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(n+b))) = uint8(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ak == 91 {
		goto E
	}
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(K)
	ap = Fn1795(m, t&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(ap)
	aq = Fn27767(m, K, b, b+48|4)
	a = m.M
	k = 16
d:
	if l1 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(k) < uint32(L) {
		goto F
	}
	u = L
G:
	if u != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
e:
	m.G0 = b + 96
	d = c
	goto a
t:
	Z = *(*int32)(unsafe.Add(a, _consts[84]))
	E = Z + f*12
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aa != 0 {
		goto v
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, _consts[29])) = F
	d = c
	goto a
x:
	G = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(G)
	af = Fn27959(m, b+48|2, i, 107)
	a = m.M
	ag = Fn27955(m, af)
	a = m.M
	k = ag + G
	goto d
y:
	ah = Fn27955(m, i)
	a = m.M
	s = ah
	t = 0
	goto z
A:
	n = H
	goto B
C:
	base.MemoryCopy(m, b, i, n)
	goto D
E:
	al = Fn27955(m, b)
	a = m.M
	I = 1
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(al+b-I))) = uint8(am)
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(J)
	an = Fn1795(m, t&65535)
	a = m.M
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(an)
	ao = Fn27767(m, J, b|I, b+48|8)
	a = m.M
	k = 32
	goto d
F:
	u = k
	goto G
H:
	base.MemoryCopy(m, l1, b+48, u)
	goto I
}
func Fn12056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, Q, c, R, u, v, e, w, b, x, y, z, A, f, g, l int32
	var S, B, C, D, h, i, n, E, F, G, H, I, j, J, o, p int32
	var q, r, K, L, T, k, U, N, O, V, s, P, W, X, Y, Z int32
	var d int32
	var aa int64
	t = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l3))) = t
	if l2 != 0 {
		goto c
	}
	u = 0
d:
	v = 8192
	e = m.Gophper.User_get(m, l0, l1, l2, u, int32(25669520), v)
	a = m.M
	if uint32(v) < uint32(e) {
		goto e
	}
	w = e
f:
	if e < 0 {
		goto g
	}
	b = w
h:
	if b < 0 {
		goto i
	}
	z = 29
	if b == 0 {
		d = z
		goto a
	}
	A = 25669520
	f = A
	g = t
	l = c
j:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	S = Fn27955(m, f)
	a = m.M
	if 2 < uint32(g) {
		goto k
	}
	B = 1
	C = S + f + B
	if uint32(C) < uint32(b+A) {
		f = C
		g = g + B
		l = l + 4
		goto j
	}
k:
	if uint32(g) < 3 {
		d = z
		goto a
	}
	D = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i != 0 {
		goto l
	}
	I = D
m:
	j = (b + 25669523) & -4
	J = 2
	if 25685904 < uint32(j+I<<(uint(J)%32)+base.B2i32(i != 0)<<(uint(J)%32)+4) {
		d = 68
		goto a
	}
	o = 0
	if i == o {
		s = o
		goto b
	}
	p = h
	q = 1
	r = j
n:
	*(*int32)(unsafe.Add(a, uint32(r))) = p
	K = 44
	L = Fn27947(m, p, K)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if T == K {
		goto o
	}
	k = 0
p:
	if k == 0 {
		s = q
		goto b
	}
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(U)
	N = 1
	O = q + N
	V = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if V != 0 {
		p = k + N
		q = O
		r = r + 4
		goto n
	}
	s = O - 1
b:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(j+s<<2))) = P
	aa = *(*int64)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = Fn27939(m, W, P, 10)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = j
	*(*int32)(unsafe.Add(a, _consts[88])) = X
	Z = 25669504
	*(*int64)(unsafe.Add(a, _consts[89])) = aa
	*(*int32)(unsafe.Add(a, uint32(l3))) = Z
	d = o
a:
	m.G0 = c + 16
	return d
c:
	R = Fn27955(m, l2)
	a = m.M
	u = R
	goto d
e:
	w = -68
	goto f
g:
	b = e
	goto h
i:
	x = 0
	if b != -44 {
		goto r
	}
	y = x
s:
	d = y
	goto a
r:
	y = x - b
	goto s
l:
	n = h + 1
	E = D
	F = i
t:
	G = E + base.B2i32(F&255 == 44)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if H != 0 {
		n = n + 1
		E = G
		F = H
		goto t
	}
	I = G
	goto m
o:
	k = L
	goto p
q:
	return 0
}
func Fn12078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, a, e, f, c, d, h, i int64
	var k, l, g, n, o, p, q int32
	j = 0
	if 62 < uint32(l0-1) {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	switch l0 - 9 {
	case 0, 10:
		goto a
	default:
	}
d:
	if l2 != 0 {
		goto e
	}
f:
	if l1 == 0 {
		goto g
	}
	l = 136
	base.MemoryCopy(m, l0*l+25686048, l1, l)
	g = 25686320
	a = 1
	e = j
	f = j
h:
	n = *(*int32)(unsafe.Add(b, uint32(g-136)))
	if n == 3205 {
		goto i
	}
	if n == 0 {
		c = e
		d = f
		goto b
	}
	c = int64(1)<<(uint(a)%64) | e
	d = f
b:
	if a != 63 {
		goto j
	}
	m.Gophper.Sig_watch(m, c, d)
	b = m.M
	p = *(*int32)(unsafe.Add(b, _consts[90]))
	if p != 8634 {
		goto k
	}
	q = 0
l:
	return q
a:
	*(*int32)(unsafe.Add(b, _consts[29])) = 28
	return -1
e:
	k = 136
	base.MemoryCopy(m, l2, l0*k+25686048, k)
	goto f
g:
	return 0
i:
	c = e
	d = f | int64(1)<<(uint(a)%64)
	goto b
j:
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if o != 3205 {
		goto m
	}
	h = c
	i = d | int64(2)<<(uint(a)%64)
c:
	g = g + 272
	a = a + 2
	e = h
	f = i
	goto h
m:
	if o == 0 {
		h = c
		i = d
		goto c
	}
	h = int64(2)<<(uint(a)%64) | c
	i = d
	goto c
k:
	*(*int32)(unsafe.Add(b, _consts[90])) = 8634
	*(*int32)(unsafe.Add(b, _consts[91])) = p
	q = 0
	goto l
}
func Fn12269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, p, g, y, z, A, i, q, B, h, C, c, j, k int32
	var r, l, D, E, F, G, n, H, e, I, J, K, L, N, O, P int32
	var Q, s, R, t, o, u, v, d, S, T, U, f, V, W int32
	w = m.G0
	b = w - 32
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if x&524288 != 0 {
		goto f
	}
	p = 20
g:
	if p <= l2 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+72)))
	if z&8 != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	B = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if B != 0 {
		goto j
	}
	h = 6
k:
	if q == 0 {
		f = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if 1 < C {
		f = i
		goto b
	}
	c = i
l:
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != 38 {
		goto m
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if E == 35 {
		goto n
	}
	n = Fn12265(m, l0, b+28)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	e = Fn12266(m, l0, n, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[J].(func(*base.Module, int32))(m, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if L == 6 {
		d = c
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if h != N&h {
		goto o
	}
p:
	s = -1
	R = *(*int32)(unsafe.Add(a, uint32(e)+76))
	t = c + R
	if uint32(t) < uint32(c) {
		goto q
	}
	o = t
r:
	u = o + 20
	if uint32(u) < uint32(o) {
		goto s
	}
	v = u
t:
	d = v
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if S < 2 {
		c = d
		goto l
	}
	f = d
b:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if V == 0 {
		goto u
	}
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = W | h
e:
	m.G0 = b + 32
	return
f:
	p = 40
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8935055
	g = 0
	Fn12326(m, l0, 1, 114, 3, g, g, g, g, 8580213, b+16)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto e
	}
a:
	return
i:
	Fn12329(m, l0, 89, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
j:
	h = 4
	goto k
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	f = c
	goto b
d:
	goto w
m:
	if k != 60 {
		goto x
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	l = 0
	Fn12326(m, l0, 1, 38, 3, r, l, l, l, 9307154, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j + 1
	d = c
	goto c
x:
	if k != 0 {
		goto y
	}
	f = c
	goto b
n:
	F = Fn12264(m, l0, b+28)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		d = c
		goto c
	}
	goto d
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = O | 8
	Fn12269(m, l0, e, l2+1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = Q & -9
	goto p
q:
	o = s
	goto r
s:
	v = s
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = f
	goto v
}
func Fn12554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, o, d, ag, J, x, y, K, ah, L, p, ai, N, z, A int32
	var B, O, aj, P, q, C, Q, D, E, R, ak, S, r, s, T, al int32
	var am, an, U, V, W, ao, F, ap, X, aq, t, Y, Z, aa, ar, as int32
	var c, u, at, g, ab, h, G, i, au, v, av, aw, ac, ax, ay, az int32
	var aA, e, H, ad, j, I, k, aB, w, aC, aD, ae, aE, aF, aG, aH int32
	var l, n, aI, aJ, aK, aL, b int32
	f = 0
	af = m.G0
	o = af + -64
	m.G0 = o
	if l2 == f {
		b = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		b = f
		goto a
	}
	if l0 == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag != 13 {
		goto j
	}
	J = 8893217
	if J == d {
		goto q
	}
	if d == 0 {
		goto r
	}
	x = J
	y = d
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if K != ah {
		goto t
	}
	L = 1
	if K != 0 {
		x = x + L
		y = y + L
		goto s
	}
	p = 1
f:
	if p != 0 {
		goto k
	}
	if l1 == 0 {
		b = f
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ai != 1 {
		b = f
		goto a
	}
	N = 8826753
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == z {
		goto u
	}
	if z == 0 {
		goto v
	}
	A = N
	B = z
w:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if O != aj {
		goto x
	}
	P = 1
	if O != 0 {
		A = A + P
		B = B + P
		goto w
	}
	q = 1
g:
	if q == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = 9004428
	if C == Q {
		goto y
	}
	if C == 0 {
		goto z
	}
	D = C
	E = Q
A:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if R != ak {
		goto B
	}
	S = 1
	if R != 0 {
		D = D + S
		E = E + S
		goto A
	}
	r = 1
h:
	if r == 0 {
		goto b
	}
k:
	b = 1
a:
	m.G0 = o - -64
	return b
b:
	b = 0
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if s == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if T == 0 {
		goto c
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if al != 105 {
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if am != 100 {
		goto c
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if an != 0 {
		goto c
	}
	U = Fn27948(m, T, 8708488)
	a = m.M
	V = 0
	W = base.B2i32(U == V)
	if l0 == V {
		b = W
		goto a
	}
	if U != 0 {
		goto l
	}
	b = W
	goto a
q:
	p = 1
	goto f
r:
	p = 0
	goto f
t:
	p = 0
	goto f
u:
	q = 1
	goto g
v:
	q = 0
	goto g
x:
	q = 0
	goto g
y:
	r = 1
	goto h
z:
	r = 0
	goto h
B:
	r = 0
	goto h
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ao == 0 {
		goto C
	}
	if l1 == 0 {
		goto b
	}
D:
	X = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aq != 1 {
		b = X
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		b = X
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if Y == 0 {
		c = t
		u = s
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if Z == 0 {
		c = t
		u = s
		goto m
	}
	aa = Fn12397(m, t, Z, o, 50)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto n
	}
	if aa == 0 {
		goto E
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	c = aa
	u = as
m:
	if u != 0 {
		goto F
	}
	g = 0
G:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ab == 0 {
		goto o
	}
	h = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	if h == 0 {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = 0
	au = m.G0
	v = au - 16
	m.G0 = v
	if h == i {
		e = i
		goto d
	}
	if G == 0 {
		e = i
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if av == 0 {
		e = i
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ac = 0
	ax = Fn12224(m, aw, G, g, c, ac)
	a = m.M
	ay = Fn12225(m, h, G, g, c, ax, v+12)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if az == ac {
		e = i
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	e = aA
d:
	m.G0 = v + 16
	if e != 0 {
		n = e
		goto i
	}
o:
	H = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ad == H {
		n = H
		goto i
	}
	j = *(*int32)(unsafe.Add(a, uint32(ad)+44))
	if j == 0 {
		n = H
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = 0
	aB = m.G0
	w = aB - 16
	m.G0 = w
	if j == k {
		l = k
		goto e
	}
	if I == 0 {
		l = k
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aC == 0 {
		l = k
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ae = 0
	aE = Fn12224(m, aD, I, g, c, ae)
	a = m.M
	aF = Fn12225(m, j, I, g, c, aE, w+12)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aG == ae {
		l = k
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	l = aH
e:
	m.G0 = w + 16
	n = l
i:
	if c == o {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == aI {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[aJ].(func(*base.Module, int32))(m, c)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto n
	}
p:
	if n == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if aL != 2 {
		goto b
	}
	goto k
c:
	if l0 == 0 {
		goto b
	}
	goto l
C:
	F = 0
	if l1 == F {
		b = F
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ap == 0 {
		b = F
		goto a
	}
	goto D
n:
	return 0
E:
	b = -1
	goto a
F:
	at = *(*int32)(unsafe.Add(a, uint32(u)+12))
	g = at
	goto G
}
func Fn13042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, u, v, b, J, i, w, j, k, x, K, y, f, z, A, L int32
	var N, O, l, P, g, Q, R, S, c, h, B, n, o, C, D, p int32
	var q, r, E, d, F, s, G, T, H, U, I, V, W, X, Y, Z int32
	var aa, e int32
	t = 0
	u = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if v == t {
		e = u
		goto b
	}
	b = v
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if J == 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z != 0 {
		b = z
		goto e
	}
	e = u
b:
	return e
h:
	A = Fn12456(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if A == 0 {
		goto i
	}
	l = A
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	g = Fn12158(m, P, l, -1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[R].(func(*base.Module, int32))(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if g != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, X, Y, Z, 16, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return 1
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = 8514425
	if i == w {
		goto l
	}
	if i == 0 {
		goto m
	}
	j = i
	k = w
n:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if x != K {
		goto o
	}
	y = 1
	if x != 0 {
		j = j + y
		k = k + y
		goto n
	}
	f = 1
c:
	if f != 0 {
		goto h
	}
	goto g
l:
	f = 1
	goto c
m:
	f = 0
	goto c
o:
	f = 0
	goto c
a:
	return 0
i:
	N = Fn12622(m, 9355702)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = N
	goto j
k:
	c = g
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h {
	case 0:
		goto q
	default:
	case 9, 10, 13, 32:
		goto r
	}
	if uint32((h-48)&255) <= 9 {
		goto s
	}
	E = c
	d = 0
	F = h
t:
	s = E + 1
	G = F
u:
	switch G {
	case 0:
		goto v
	default:
	case 9, 10, 13, 32:
		goto w
	}
d:
	H = 0
	Fn12950(m, l0, 3037, b, H, l3, g, H)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
x:
	e = 1
	goto b
r:
	c = c + 1
	goto p
q:
	I = 0
	Fn12950(m, l0, 3037, b, I, l3, g, I)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto x
s:
	B = c
	n = h
	o = t
y:
	if o <= 214748364 {
		goto z
	}
	p = 2147483647
A:
	q = B + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if uint32((r-48)&255) < 10 {
		B = q
		n = r
		o = p
		goto y
	}
	E = q
	d = p
	F = r
	goto t
z:
	C = o * 10
	if -2147483601-n < C {
		goto B
	}
	D = n + C - 48
C:
	p = D
	goto A
B:
	D = 2147483647
	goto C
v:
	if d < 0 {
		goto d
	}
	if l2 == -1 {
		e = d
		goto b
	}
	if d <= l2 {
		e = d
		goto b
	}
	goto d
w:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	s = s + 1
	G = T
	goto u
}
func Fn13141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, D, g, c, E, p, n, o, F, G, q, H, r, s, t, u int32
	var I, d, J, K, v, L, N, j, O, k, P, w, Q, x, y, R int32
	var S, z, T, l, U, h, V, W, e, X, Y, A, Z, aa, f, ab int32
	var ac, ad, ae, af, ag, ah, ai, B, aj, ak, al, C, am, an, b int32
	_, _, _, _ = J, X, ab, ag
	i = 0
	D = m.G0
	g = D - 48
	m.G0 = g
	c = -1
	if l0 == i {
		b = c
		goto a
	}
	if l1 == 0 {
		b = c
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 0 {
		b = c
		goto a
	}
	p = 8708488
	if l1 != p {
		goto e
	}
f:
	t = 0
g:
	u = t
h:
	if u == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	j = N
k:
	if j == 0 {
		l = i
		goto c
	}
	if j == 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = O
m:
	if k == 0 {
		l = i
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	switch P {
	case 0, 3, 7:
		l = i
		goto c
	case 1:
		x = i
		goto d
	case 2:
		goto n
	case 4, 5:
		goto o
	default:
		b = c
	}
a:
	m.G0 = g + 48
	return b
e:
	if l1 == 0 {
		goto p
	}
	n = l1
	o = p
q:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[93]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[93]))))
	r = G - H
	if r != 0 {
		t = r
		goto g
	}
	s = 1
	if q != 0 {
		n = n + s
		o = o + s
		goto q
	}
	goto f
p:
	u = -1
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g))) = 9348978
	d = 0
	J = Fn12213(m, d, d, d, I, d, 25, 1, 3, d, d, d, d, d, 8580213, g)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		b = c
		goto a
	}
b:
	return 0
o:
	Fn13122(m, l0, 1, 9349327)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	b = c
	goto a
c:
	U = *(*int32)(unsafe.Add(a, _consts[94]))
	h = m.T0[U].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	if h == 0 {
		goto r
	}
	A = Fn12622(m, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = Fn12526(m, af, h)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = Fn12618(m, ai, 9137938)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if B < 0 {
		b = c
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	C = Fn12618(m, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if C < 0 {
		b = c
		goto a
	}
	b = B + l + C
	goto a
j:
	j = 0
	goto k
l:
	k = 0
	goto m
d:
	y = Fn13129(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if y < 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = Fn12618(m, S, 9154849)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if z < 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 3
	l = y + x + z
	goto c
n:
	w = Fn13138(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if w < 0 {
		b = c
		goto a
	}
	x = w
	goto d
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 9348132
	e = 0
	X = Fn12213(m, e, e, e, W, e, 25, 2, 3, e, e, e, e, e, 8580213, g+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	b = c
	goto a
s:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 9348132
	f = 0
	ab = Fn12213(m, f, f, f, aa, f, 25, 2, 3, f, f, f, f, f, 8580213, g+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ad].(func(*base.Module, int32))(m, h)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	b = c
	goto a
}
func Fn13174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, d, J, K, k, l, h, t, L, i, N, O, n, o, p, q int32
	var u, P, v, g, Q, e, w, x, f, y, z, A, B, r, R, S int32
	var C, T, U, V, W, b, X, D, E, Y, Z, aa, F, G, ab, ac int32
	var ad, ae, af, ag, H, I, ah, c int32
	var s int64
	j = 0
	d = -1
	if l1 == j {
		c = d
		goto a
	}
	if l0 == 0 {
		c = d
		goto a
	}
	if l2 == 0 {
		c = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if J != 18 {
		c = d
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K != 1 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < k {
		goto i
	}
	x = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f <= x {
		goto k
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if U != 18 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if V == 18 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, _consts[94]))
	b = m.T0[W].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if b == 0 {
		c = d
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto e
	}
	E = Fn12622(m, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	if E != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[Z].(func(*base.Module, int32))(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	return -1
a:
	return c
f:
	c = 0
	goto a
i:
	l = j
	h = k
	t = j
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(L+l)))
	if i == 0 {
		e = h
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if N != 18 {
		e = h
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if O != l1 {
		e = h
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n == o {
		goto o
	}
	if n == 0 {
		goto p
	}
	if o == 0 {
		goto q
	}
	p = n
	q = o
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if u != P {
		goto s
	}
	v = 1
	if u != 0 {
		p = p + v
		q = q + v
		goto r
	}
	g = 1
c:
	if g != 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Q
d:
	w = t + 1
	if w < e {
		l = l + 4
		h = e
		t = w
		goto n
	}
	x = e
	goto j
o:
	g = 1
	goto c
p:
	g = 0
	goto c
q:
	g = 0
	goto c
s:
	g = 0
	goto c
k:
	if f <= 0 {
		goto t
	}
	if 9999999 < uint32(f) {
		c = d
		goto a
	}
	y = 10000000
	z = 1
	A = int32(uint32(f+z) >> (uint(z) % 32))
	if uint32(y-A) < uint32(f) {
		goto u
	}
	B = A + f
v:
	r = B
w:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	S = *(*int32)(unsafe.Add(a, _consts[95]))
	C = m.T0[S].(func(*base.Module, int32, int32) int32)(m, R, r<<2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if C == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto l
t:
	r = 10
	goto w
u:
	B = y
	goto v
b:
	return 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ah+I<<2))) = H
	goto f
m:
	H = l2
	goto g
e:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if F == 0 {
		goto h
	}
	G = Fn12622(m, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if G != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[ad].(func(*base.Module, int32))(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[af].(func(*base.Module, int32))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	return -1
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	H = b
	goto g
}
func Fn13297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, z, h, i, j, A, k, B, C, l, n, D, o, f, e int32
	var p, q, E, r, F, G, s, H, g, I, t, c, J, u, K, v int32
	var L, w, N, x, y, O, P, Q, R, S int32
	b = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	if 14 <= d {
		z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))))
		h = int32(int64(z) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = uint16(h)
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		j = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + j
		A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(h)
		k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k + j
		B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
		*(*uint8)(unsafe.Add(a, uint32(k+B))) = uint8(C)
		l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
		n = int32(uint32(l3&65535) >> (uint(16-l) % 32))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = uint16(n)
		f = n
		e = l - 13
	} else {
		D = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))))
		o = int32(int64(D) | int64(l3<<(uint(d)%32)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = uint16(o)
		f = o
		e = d + 3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))) = e
	if 9 <= e {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		q = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + q
		E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*uint8)(unsafe.Add(a, uint32(p+E))) = uint8(f)
		r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + q
		F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))))
		*(*uint8)(unsafe.Add(a, uint32(r+F))) = uint8(G)
	} else {
		if e <= 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 1
			H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			*(*uint8)(unsafe.Add(a, uint32(s+H))) = uint8(f)
		}
	}
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = uint16(g)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))) = g
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t + c
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = (I-c)&7 + c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(t+J))) = uint8(b)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u + c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = 8
	L = int32(uint32(b) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u+K))) = uint8(L)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + c
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = b ^ 65535
	*(*uint8)(unsafe.Add(a, uint32(w+N))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + c
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = int32(uint32(x) >> (uint(v) % 32))
	*(*uint8)(unsafe.Add(a, uint32(y+O))) = uint8(P)
	if b == g {
	} else {
		if b == 0 {
		} else {
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			R = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			base.MemoryCopy(m, Q+R, l1, b)
		}
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S + b
	return
}
func Fn13435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aC, b, e, O, P, g, s, aD, t, aE, Q, R, aF, S, T, h int32
	var u, aG, v, aH, U, V, aI, W, X, i, w, aJ, x, aK, Y, Z int32
	var aL, aa, ab, j, y, aM, z, aN, ac, ad, aO, ae, af, k, A, aP int32
	var B, aQ, ag, ah, aR, ai, aj, l, C, aS, D, aT, ak, al, aU, am int32
	var an, n, E, aV, F, aW, ao, ap, aX, aq, ar, o, G, aY, H, aZ int32
	var as, at, a0, au, I, av, p, J, a1, K, a2, aw, ax, a3, ay, L int32
	var c, a4, az, f, q, a5, a6, a7, r, a8, a9, aA, ba, aB, bb, bc int32
	var bd, be, N, bf, d int32
	aC = m.G0
	b = aC - 80
	m.G0 = b
	e = 1
	if 79 < l1 {
		d = e
		goto b
	}
	if l0 == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		d = e
		goto b
	}
	if l1 != 0 {
		goto h
	}
i:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, _consts[100]))
	if P == O {
		goto e
	}
	g = b
	s = P
j:
	aD = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	t = Fn15801(m, aD)
	a = m.M
	aE = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	Q = Fn15801(m, aE)
	a = m.M
	if t != Q {
		S = Q
		goto k
	}
	R = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aF != 0 {
		g = g + R
		s = s + R
		goto j
	}
	S = t
k:
	if t-S != 0 {
		goto e
	}
	c = 25496672
a:
	if c == 0 {
		d = e
		goto b
	}
	if l2 == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	az = a4
m:
	if az <= 0 {
		goto f
	}
	f = 0
n:
	q = 0
	if l2 == q {
		r = q
		goto d
	}
	if f < 0 {
		r = q
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if a5 <= f {
		r = q
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+f<<2)))
	r = a7
d:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a8 != a9 {
		goto o
	}
	d = e
b:
	m.G0 = b + 80
	return d
h:
	base.MemoryCopy(m, b, l0, l1)
	goto i
e:
	T = *(*int32)(unsafe.Add(a, _consts[101]))
	if T == 0 {
		goto p
	}
	h = b
	u = T
q:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	v = Fn15801(m, aG)
	a = m.M
	aH = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	U = Fn15801(m, aH)
	a = m.M
	if v != U {
		W = U
		goto r
	}
	V = 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aI != 0 {
		h = h + V
		u = u + V
		goto q
	}
	W = v
r:
	if v-W == 0 {
		c = 25496736
		goto a
	}
p:
	X = *(*int32)(unsafe.Add(a, _consts[102]))
	if X == 0 {
		goto s
	}
	i = b
	w = X
t:
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	x = Fn15801(m, aJ)
	a = m.M
	aK = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	Y = Fn15801(m, aK)
	a = m.M
	if x != Y {
		aa = Y
		goto u
	}
	Z = 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aL != 0 {
		i = i + Z
		w = w + Z
		goto t
	}
	aa = x
u:
	if x-aa == 0 {
		c = 25496800
		goto a
	}
s:
	ab = *(*int32)(unsafe.Add(a, _consts[103]))
	if ab == 0 {
		goto v
	}
	j = b
	y = ab
w:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	z = Fn15801(m, aM)
	a = m.M
	aN = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ac = Fn15801(m, aN)
	a = m.M
	if z != ac {
		ae = ac
		goto x
	}
	ad = 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aO != 0 {
		j = j + ad
		y = y + ad
		goto w
	}
	ae = z
x:
	if z-ae == 0 {
		c = 25496864
		goto a
	}
v:
	af = *(*int32)(unsafe.Add(a, _consts[104]))
	if af == 0 {
		goto y
	}
	k = b
	A = af
z:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	B = Fn15801(m, aP)
	a = m.M
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ag = Fn15801(m, aQ)
	a = m.M
	if B != ag {
		ai = ag
		goto A
	}
	ah = 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aR != 0 {
		k = k + ah
		A = A + ah
		goto z
	}
	ai = B
A:
	if B-ai == 0 {
		c = 25496928
		goto a
	}
y:
	aj = *(*int32)(unsafe.Add(a, _consts[105]))
	if aj == 0 {
		goto B
	}
	l = b
	C = aj
C:
	aS = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	D = Fn15801(m, aS)
	a = m.M
	aT = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	ak = Fn15801(m, aT)
	a = m.M
	if D != ak {
		am = ak
		goto D
	}
	al = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aU != 0 {
		l = l + al
		C = C + al
		goto C
	}
	am = D
D:
	if D-am == 0 {
		c = 25496992
		goto a
	}
B:
	an = *(*int32)(unsafe.Add(a, _consts[106]))
	if an == 0 {
		goto E
	}
	n = b
	E = an
F:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	F = Fn15801(m, aV)
	a = m.M
	aW = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ao = Fn15801(m, aW)
	a = m.M
	if F != ao {
		aq = ao
		goto G
	}
	ap = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aX != 0 {
		n = n + ap
		E = E + ap
		goto F
	}
	aq = F
G:
	if F-aq == 0 {
		c = 25497056
		goto a
	}
E:
	ar = *(*int32)(unsafe.Add(a, _consts[107]))
	if ar == 0 {
		goto H
	}
	o = b
	G = ar
I:
	aY = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	H = Fn15801(m, aY)
	a = m.M
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	as = Fn15801(m, aZ)
	a = m.M
	if H != as {
		au = as
		goto J
	}
	at = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if a0 != 0 {
		o = o + at
		G = G + at
		goto I
	}
	au = H
J:
	if H-au == 0 {
		c = 25497120
		goto a
	}
H:
	I = 0
	av = *(*int32)(unsafe.Add(a, _consts[108]))
	if av == I {
		L = I
		goto g
	}
	p = b
	J = av
K:
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	K = Fn15801(m, a1)
	a = m.M
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	aw = Fn15801(m, a2)
	a = m.M
	if K != aw {
		ay = aw
		goto L
	}
	ax = 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if a3 != 0 {
		p = p + ax
		J = J + ax
		goto K
	}
	ay = K
L:
	if K-ay != 0 {
		L = I
		goto g
	}
	L = 25497184
g:
	c = L
	goto a
f:
	bb = Fn16457(m, l2, c)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto c
	}
	if bb != 0 {
		d = e
		goto b
	}
	Fn14959(m)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto c
	}
	Fn14960(m, 8982751, 1259, 8993016)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto c
	}
	N = 0
	Fn14961(m, 20, 786691, N, N)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto c
	}
	d = N
	goto b
l:
	az = -1
	goto m
o:
	aA = f + 1
	if l2 == 0 {
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l2)))
	aB = ba
N:
	if aA < aB {
		f = aA
		goto n
	}
	goto f
M:
	aB = -1
	goto N
c:
	return 0
}
func Fn13461(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, o, p, q, r, s, t, u, v, w, x, b, y, z, A int32
	var h, B, C, D, i, E, F, c, G, H, I, J, K, L, N, O int32
	var f, P, Q, R, j, S, T, U, V, W, X, g, Y, Z, aa, ab int32
	var d, k, ac int32
	var l int64
	e = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < e {
		goto c
	}
	if l0 == 0 {
		d = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		d = e
		goto b
	}
	q = Fn13599(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+1900))
	Fn13588(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1900)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+1904))
	Fn15841(m, w, 8987124, 583)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+1856)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+1904)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1964)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+952)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	if y != 0 {
		goto f
	}
	Fn13927(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l0)+2036)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	E = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	Fn14433(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2612)) = -1
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2032)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2260)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+2268)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+2276)) = c
	G = *(*int32)(unsafe.Add(a, uint32(l0)+2636))
	Fn15016(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+984)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+2636)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+976))
	Fn17028(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+972)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+956))
	Fn16948(m, K, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110])))
	Fn15841(m, N, 8987124, 627)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != P {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+32))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W == 0 {
		d = c
		goto b
	}
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if g != 0 {
		goto i
	}
j:
	aa = Fn13699(m, l0+2708)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = base.B2i32(aa != 0)
b:
	k = d
k:
	ac = m.G0
	m.G0 = ac + 32
	return k
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13588(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = 0
	goto e
f:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8987124, 594, 8480962)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 20, 786691, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	goto k
g:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	S = *(*int32)(unsafe.Add(a, uint32(j)+28))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto h
	}
	d = c
	goto b
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+92)))
	Z = Y & 247
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(Z)
	goto j
}
func Fn14168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, u, b, l, i, n, o, p, e, q, v, w, x, y, z, A int32
	var B, C, D, E, F, f, g, h, r, G, s, H, I, j, J, K int32
	var L, k, N, O, P, Q, R, S, t, T, U, V, W, X, c int32
	d = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l1 == d {
		c = d
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 6 < uint32(l) {
		goto e
	}
	i = 1
	if i<<(uint(l)%32)&70 == 0 {
		goto e
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == n {
		f = l1
		g = i
		h = n
		goto c
	}
	p = 0
	e = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if e == p {
		f = l1
		g = i
		h = p
		goto c
	}
	q = 0
	v = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 14, b+44, l0, q)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto d
	}
	x = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 16, b+44, l0, b+28)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, 17, b+44, l0, b+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = B
	g = 0
	h = e
c:
	r = Fn14121(m, f, b+40, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 <= r {
		goto g
	}
f:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8978523, 79, 8624794)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 13, 524301, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 48
	return c
e:
	f = l1
	g = 1
	h = 0
	goto c
d:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8978523, 98, 8624794)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	Fn14961(m, 13, 100, 8560312, b+16)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		c = q
		goto b
	}
a:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = Fn14111(m, 0, b+36, r, l0, K, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn15841(m, O, 8978523, 84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if base.B2i32(k == 0)|g != 0 {
		c = k
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	R = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, b+32, l0, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R != 0 {
		c = t
		goto b
	}
	Fn14126(m, t, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8978523, 91, 8624794)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	Fn14961(m, 13, 100, 8560312, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = 0
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if s != 0 {
		goto h
	}
	goto f
	goto f
}
func Fn14245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, z, b, A, B, o, C, p, D, E, F, q, G, h, r, f int32
	var H, I, s, J, K, i, L, N, O, t, P, Q, R, d, S, e int32
	var u, j, v, k, T, U, l, w, V, W, x, X, n, y, Y, Z int32
	var c int32
	var aa int64
	g = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if l0 == g {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto e
	}
f:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8987039, 522, 8499405)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 32, 121, q, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = -2
b:
	m.G0 = b + 16
	return c
g:
	n = 0
	if n < e {
		goto h
	}
	y = e
i:
	Y = m.T0[v].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 132, l1, n, n, y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = Y
	goto b
c:
	c = -1
	goto b
d:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987039, 518, 8499405)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 32, 786690, o, o)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto c
	}
a:
	return 0
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if r == 0 {
		goto k
	}
	if h == 0 {
		goto l
	}
m:
	f = 0
	H = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 4, l1, f, f, f, 1, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = H
n:
	if i <= 0 {
		c = i
		goto b
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	d = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if d <= 0 {
		goto q
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = aa + base.I64_extend_i32_u(d)
	e = 1
	u = d
r:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto s
	}
	if j == 0 {
		goto g
	}
t:
	k = 0
	T = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, 132, l1, k, k, k, e, b+12)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = T
u:
	if l <= 0 {
		c = l
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= w {
		c = w
		goto b
	}
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8987039, 551, 8499405)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	x = 0
	Fn14961(m, 32, 102, x, x)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
e:
	D = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if D != 0 {
		goto j
	}
	goto f
l:
	s = 0
	J = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, 4, l1, s, s, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = J
	goto n
k:
	if h != 0 {
		goto m
	}
	goto o
p:
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8987039, 533, 8499405)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 32, 120, t, t)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
q:
	e = d
	u = g
	goto r
s:
	if j != 0 {
		goto t
	}
	l = e
	goto u
h:
	y = u
	goto i
}
func Fn14365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, F, j, G, c, b, k, H, l, I, n, J, o, K, p, L int32
	var q, r, e, d, s, N, t, u, O, v, g, P, w, x, y, Q int32
	var z, h, A, B, i, R, C, D, E, S int32
	f = 0
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = m.G0
	c = G - 16
	if l0 != 0 {
		goto b
	}
	b = f
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	k = b & (j ^ F)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j ^ k
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = H ^ k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	n = b & (l ^ I)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = l ^ n
	J = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = J ^ n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	p = b & (o ^ K) & 4
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = o ^ p
	L = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = L ^ p
	if l3 <= 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l3 != 1 {
		goto d
	}
	A = f
e:
	B = A << 2
	i = q + B
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	C = B + r
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	E = b & (D ^ R)
	*(*int32)(unsafe.Add(a, uint32(C))) = D ^ E
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = S ^ E
a:
	return
b:
	b = -1
	goto c
d:
	e = r
	d = q
	s = f
f:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	u = b & (t ^ N)
	*(*int32)(unsafe.Add(a, uint32(e))) = t ^ u
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O ^ u
	v = 4
	g = d + v
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	w = e + v
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	y = b & (x ^ P)
	*(*int32)(unsafe.Add(a, uint32(w))) = x ^ y
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q ^ y
	z = 8
	h = s + 2
	if l3&2147483646 != h {
		e = e + z
		d = d + z
		s = h
		goto f
	}
	if l3&1 == 0 {
		goto a
	}
	A = h
	goto e
}
func Fn14414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, h, i, bs, dP, bt, dQ, bu, dR, bv, I, dS, t, bw, u, J int32
	var K, bx, by, dT, dU, L, N, O, bz, dV, dW, P, dX, dY, bA, bB int32
	var f, dZ, d0, bC, d1, bD, Q, d2, v, bE, w, R, S, bF, bG, d3 int32
	var d4, T, U, V, bH, d5, d6, W, d7, d8, bI, bJ, g, b, c, bK int32
	var bL, bM, X, Y, bN, bO, Z, aa, ab, bP, bQ, ac, ad, ae, af, bR int32
	var bS, ag, ah, ai, aj, ak, bT, bU, al, am, an, ao, ap, aq, bV, bW int32
	var ar, as, at, au, av, aw, ax, bX, bY, ay, az, aA, aB, aC, aD, bZ int32
	var b0, aE, aF, aG, aH, aI, b1, b2, aJ, aK, aL, aM, b3, b4, aN, aO int32
	var aP, b5, b6, aQ, aR, b7, b8, aS, b9, x, ca, y, cb, cc, aT, cd int32
	var aU, aV, ce, aW, aX, cf, aY, aZ, cg, ch, q, d9, ci, a0, j, cj int32
	var ea, eb, ec, ed, ee, ef, eg, eh, ck, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, cl, es, cm, a1, et, z, cn, A, a2, a3, co, cp, eu int32
	var ev, a4, a5, a6, cq, ew, ex, a7, ey, ez, cr, cs, r, ct, cu, B int32
	var l, k, a8, eA, cv, eB, eC, n, s, C, a9, ba, D, eD, eE, bb int32
	var eF, eG, bc, eH, eI, bd, cw, eJ, eK, eL, eM, eN, eO, cx, eP, cy int32
	var be, eQ, E, cz, F, bf, bg, cA, cB, eR, eS, bh, bi, bj, cC, eT int32
	var eU, bk, eV, eW, cD, cE, o, cF, eX, cG, bl, eY, G, cH, H, bm int32
	var bn, cI, cJ, eZ, e0, bo, bp, bq, cK, e1, e2, br, e3, e4, cL, cM int32
	var e5, e6, cN, e7, e8, e9, fa, d, cO, e, cP, fb, fc, fd, fe, ff int64
	var fg, cQ, cR, cS, fh, fi, fj, fk, fl, fm, fn, fo, cT, cU, cV, cW int64
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, cX, cY, cZ, c0, c1, fz int64
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, c2, c3, c4, c5, c6 int64
	var c7, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, c8 int64
	var c9, da, db, dc, dd, de, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, df, dg, dh, di, dj, dk, dl, dm, gf, gg int64
	var gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, dn, do, dp, dq int64
	var dr, ds, dt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, du int64
	var dv, dw, dx, dy, dz, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, dA int64
	var dB, dC, dD, dE, gQ, gR, gS, gT, gU, gV, gW, gX, dF, dG, dH, dI int64
	var gY, gZ, g0, g1, g2, g3, dJ, dK, dL, g4, g5, g6, g7, dM, dN, g8 int64
	var g9, dO int64
	_ = eA
	p = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != 0 {
		goto x
	}
y:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bs
	return 1
z:
	Fn14317(m, l3)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	if l0 != l1 {
		goto A
	}
B:
	bt = Fn14319(m, l3)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if bt != 0 {
		f = bt
		goto f
	}
	if l3 != 0 {
		goto C
	}
g:
	return 0
x:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if i != 0 {
		goto z
	}
	goto y
a:
	return 0
f:
	if h != 8 {
		goto h
	}
	if i != 8 {
		goto h
	}
	dZ = Fn14345(m, f, 16)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if dZ == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	cN = e5 * e6
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(cN)
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	d = 32
	cO = e9*fa + int64(uint64(cN)>>(uint(d)%64))
	e = 4294967295
	cP = e7*e8 + cO&e
	*(*uint32)(unsafe.Add(a, uint32(g)+4)) = uint32(cP)
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	bK = base.I32_wrap_i64(int64(uint64(cP) >> (uint(d) % 64)))
	bL = bK + base.I32_wrap_i64(int64(uint64(cO)>>(uint(d)%64)))
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	cQ = base.I64_extend_i32_u(bL) + ff*fg
	cR = fd*fe + cQ&e
	cS = fb*fc + cR&e
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(cS)
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	bM = base.I32_wrap_i64(int64(uint64(cQ) >> (uint(d) % 64)))
	X = bM + base.B2i32(uint32(bL) < uint32(bK))
	Y = X + base.I32_wrap_i64(int64(uint64(cR)>>(uint(d)%64)))
	bN = Y + base.I32_wrap_i64(int64(uint64(cS)>>(uint(d)%64)))
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	cT = base.I64_extend_i32_u(bN) + fn*fo
	cU = fl*fm + cT&e
	cV = fj*fk + cU&e
	cW = fh*fi + cV&e
	*(*uint32)(unsafe.Add(a, uint32(g)+12)) = uint32(cW)
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bO = base.B2i32(uint32(X) < uint32(bM)) + base.B2i32(uint32(Y) < uint32(X)) + base.B2i32(uint32(bN) < uint32(Y))
	Z = bO + base.I32_wrap_i64(int64(uint64(cT)>>(uint(d)%64)))
	aa = Z + base.I32_wrap_i64(int64(uint64(cU)>>(uint(d)%64)))
	ab = aa + base.I32_wrap_i64(int64(uint64(cV)>>(uint(d)%64)))
	bP = ab + base.I32_wrap_i64(int64(uint64(cW)>>(uint(d)%64)))
	fx = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	cX = base.I64_extend_i32_u(bP) + fx*fy
	cY = fv*fw + cX&e
	cZ = ft*fu + cY&e
	c0 = fr*fs + cZ&e
	c1 = fp*fq + c0&e
	*(*uint32)(unsafe.Add(a, uint32(g)+16)) = uint32(c1)
	fz = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fA = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fE = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	bQ = base.B2i32(uint32(Z) < uint32(bO)) + base.B2i32(uint32(aa) < uint32(Z)) + base.B2i32(uint32(ab) < uint32(aa)) + base.B2i32(uint32(bP) < uint32(ab))
	ac = bQ + base.I32_wrap_i64(int64(uint64(cX)>>(uint(d)%64)))
	ad = ac + base.I32_wrap_i64(int64(uint64(cY)>>(uint(d)%64)))
	ae = ad + base.I32_wrap_i64(int64(uint64(cZ)>>(uint(d)%64)))
	af = ae + base.I32_wrap_i64(int64(uint64(c0)>>(uint(d)%64)))
	bR = af + base.I32_wrap_i64(int64(uint64(c1)>>(uint(d)%64)))
	fJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	fK = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	c2 = base.I64_extend_i32_u(bR) + fJ*fK
	c3 = fH*fI + c2&e
	c4 = fF*fG + c3&e
	c5 = fD*fE + c4&e
	c6 = fB*fC + c5&e
	c7 = fz*fA + c6&e
	*(*uint32)(unsafe.Add(a, uint32(g)+20)) = uint32(c7)
	fL = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	fM = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	fN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	fO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	fP = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	fQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	fR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fS = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	fU = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	fV = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	fW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	bS = base.B2i32(uint32(ac) < uint32(bQ)) + base.B2i32(uint32(ad) < uint32(ac)) + base.B2i32(uint32(ae) < uint32(ad)) + base.B2i32(uint32(af) < uint32(ae)) + base.B2i32(uint32(bR) < uint32(af))
	ag = bS + base.I32_wrap_i64(int64(uint64(c2)>>(uint(d)%64)))
	ah = ag + base.I32_wrap_i64(int64(uint64(c3)>>(uint(d)%64)))
	ai = ah + base.I32_wrap_i64(int64(uint64(c4)>>(uint(d)%64)))
	aj = ai + base.I32_wrap_i64(int64(uint64(c5)>>(uint(d)%64)))
	ak = aj + base.I32_wrap_i64(int64(uint64(c6)>>(uint(d)%64)))
	bT = ak + base.I32_wrap_i64(int64(uint64(c7)>>(uint(d)%64)))
	fX = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	fY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	c8 = base.I64_extend_i32_u(bT) + fX*fY
	c9 = fV*fW + c8&e
	da = fT*fU + c9&e
	db = fR*fS + da&e
	dc = fP*fQ + db&e
	dd = fN*fO + dc&e
	de = fL*fM + dd&e
	*(*uint32)(unsafe.Add(a, uint32(g)+24)) = uint32(de)
	fZ = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	f0 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	f2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	f3 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	f4 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	f5 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	f6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	ga = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	gb = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gc = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	bU = base.B2i32(uint32(ag) < uint32(bS)) + base.B2i32(uint32(ah) < uint32(ag)) + base.B2i32(uint32(ai) < uint32(ah)) + base.B2i32(uint32(aj) < uint32(ai)) + base.B2i32(uint32(ak) < uint32(aj)) + base.B2i32(uint32(bT) < uint32(ak))
	al = bU + base.I32_wrap_i64(int64(uint64(c8)>>(uint(d)%64)))
	am = al + base.I32_wrap_i64(int64(uint64(c9)>>(uint(d)%64)))
	an = am + base.I32_wrap_i64(int64(uint64(da)>>(uint(d)%64)))
	ao = an + base.I32_wrap_i64(int64(uint64(db)>>(uint(d)%64)))
	ap = ao + base.I32_wrap_i64(int64(uint64(dc)>>(uint(d)%64)))
	aq = ap + base.I32_wrap_i64(int64(uint64(dd)>>(uint(d)%64)))
	bV = aq + base.I32_wrap_i64(int64(uint64(de)>>(uint(d)%64)))
	gd = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	ge = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
	df = base.I64_extend_i32_u(bV) + gd*ge
	dg = gb*gc + df&e
	dh = f9*ga + dg&e
	di = f7*f8 + dh&e
	dj = f5*f6 + di&e
	dk = f3*f4 + dj&e
	dl = f1*f2 + dk&e
	dm = fZ*f0 + dl&e
	*(*uint32)(unsafe.Add(a, uint32(g)+28)) = uint32(dm)
	gf = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gg = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	gh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gi = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	gj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	gk = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	gl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gm = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gn = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	gp = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	gq = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	gr = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	bW = base.B2i32(uint32(al) < uint32(bU)) + base.B2i32(uint32(am) < uint32(al)) + base.B2i32(uint32(an) < uint32(am)) + base.B2i32(uint32(ao) < uint32(an)) + base.B2i32(uint32(ap) < uint32(ao)) + base.B2i32(uint32(aq) < uint32(ap)) + base.B2i32(uint32(bV) < uint32(aq))
	ar = bW + base.I32_wrap_i64(int64(uint64(df)>>(uint(d)%64)))
	as = ar + base.I32_wrap_i64(int64(uint64(dg)>>(uint(d)%64)))
	at = as + base.I32_wrap_i64(int64(uint64(dh)>>(uint(d)%64)))
	au = at + base.I32_wrap_i64(int64(uint64(di)>>(uint(d)%64)))
	av = au + base.I32_wrap_i64(int64(uint64(dj)>>(uint(d)%64)))
	aw = av + base.I32_wrap_i64(int64(uint64(dk)>>(uint(d)%64)))
	ax = aw + base.I32_wrap_i64(int64(uint64(dl)>>(uint(d)%64)))
	bX = ax + base.I32_wrap_i64(int64(uint64(dm)>>(uint(d)%64)))
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
	gt = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dn = base.I64_extend_i32_u(bX) + gs*gt
	do = gq*gr + dn&e
	dp = gn*gp + do&e
	dq = gl*gm + dp&e
	dr = gj*gk + dq&e
	ds = gh*gi + dr&e
	dt = gf*gg + ds&e
	*(*uint32)(unsafe.Add(a, uint32(g)+32)) = uint32(dt)
	gu = int64(*(*uint32)(unsafe.Add(a, uint32(c)+8)))
	gv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	gw = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	gx = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	gy = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	gA = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	gB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gC = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	bY = base.B2i32(uint32(ar) < uint32(bW)) + base.B2i32(uint32(as) < uint32(ar)) + base.B2i32(uint32(at) < uint32(as)) + base.B2i32(uint32(au) < uint32(at)) + base.B2i32(uint32(av) < uint32(au)) + base.B2i32(uint32(aw) < uint32(av)) + base.B2i32(uint32(ax) < uint32(aw)) + base.B2i32(uint32(bX) < uint32(ax))
	ay = bY + base.I32_wrap_i64(int64(uint64(dn)>>(uint(d)%64)))
	az = ay + base.I32_wrap_i64(int64(uint64(do)>>(uint(d)%64)))
	aA = az + base.I32_wrap_i64(int64(uint64(dp)>>(uint(d)%64)))
	aB = aA + base.I32_wrap_i64(int64(uint64(dq)>>(uint(d)%64)))
	aC = aB + base.I32_wrap_i64(int64(uint64(dr)>>(uint(d)%64)))
	aD = aC + base.I32_wrap_i64(int64(uint64(ds)>>(uint(d)%64)))
	bZ = aD + base.I32_wrap_i64(int64(uint64(dt)>>(uint(d)%64)))
	gE = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	du = base.I64_extend_i32_u(bZ) + gE*gF
	dv = gC*gD + du&e
	dw = gA*gB + dv&e
	dx = gy*gz + dw&e
	dy = gw*gx + dx&e
	dz = gu*gv + dy&e
	*(*uint32)(unsafe.Add(a, uint32(g)+36)) = uint32(dz)
	gG = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	gI = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	gK = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	gL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	gM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gN = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	b0 = base.B2i32(uint32(ay) < uint32(bY)) + base.B2i32(uint32(az) < uint32(ay)) + base.B2i32(uint32(aA) < uint32(az)) + base.B2i32(uint32(aB) < uint32(aA)) + base.B2i32(uint32(aC) < uint32(aB)) + base.B2i32(uint32(aD) < uint32(aC)) + base.B2i32(uint32(bZ) < uint32(aD))
	aE = b0 + base.I32_wrap_i64(int64(uint64(du)>>(uint(d)%64)))
	aF = aE + base.I32_wrap_i64(int64(uint64(dv)>>(uint(d)%64)))
	aG = aF + base.I32_wrap_i64(int64(uint64(dw)>>(uint(d)%64)))
	aH = aG + base.I32_wrap_i64(int64(uint64(dx)>>(uint(d)%64)))
	aI = aH + base.I32_wrap_i64(int64(uint64(dy)>>(uint(d)%64)))
	b1 = aI + base.I32_wrap_i64(int64(uint64(dz)>>(uint(d)%64)))
	gO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	gP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dA = base.I64_extend_i32_u(b1) + gO*gP
	dB = gM*gN + dA&e
	dC = gK*gL + dB&e
	dD = gI*gJ + dC&e
	dE = gG*gH + dD&e
	*(*uint32)(unsafe.Add(a, uint32(g)+40)) = uint32(dE)
	gQ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	gR = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	gS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	gT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	gU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	gV = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	b2 = base.B2i32(uint32(aE) < uint32(b0)) + base.B2i32(uint32(aF) < uint32(aE)) + base.B2i32(uint32(aG) < uint32(aF)) + base.B2i32(uint32(aH) < uint32(aG)) + base.B2i32(uint32(aI) < uint32(aH)) + base.B2i32(uint32(b1) < uint32(aI))
	aJ = b2 + base.I32_wrap_i64(int64(uint64(dA)>>(uint(d)%64)))
	aK = aJ + base.I32_wrap_i64(int64(uint64(dB)>>(uint(d)%64)))
	aL = aK + base.I32_wrap_i64(int64(uint64(dC)>>(uint(d)%64)))
	aM = aL + base.I32_wrap_i64(int64(uint64(dD)>>(uint(d)%64)))
	b3 = aM + base.I32_wrap_i64(int64(uint64(dE)>>(uint(d)%64)))
	gW = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	dF = base.I64_extend_i32_u(b3) + gW*gX
	dG = gU*gV + dF&e
	dH = gS*gT + dG&e
	dI = gQ*gR + dH&e
	*(*uint32)(unsafe.Add(a, uint32(g)+44)) = uint32(dI)
	gY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	gZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	g0 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	g1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	b4 = base.B2i32(uint32(aJ) < uint32(b2)) + base.B2i32(uint32(aK) < uint32(aJ)) + base.B2i32(uint32(aL) < uint32(aK)) + base.B2i32(uint32(aM) < uint32(aL)) + base.B2i32(uint32(b3) < uint32(aM))
	aN = b4 + base.I32_wrap_i64(int64(uint64(dF)>>(uint(d)%64)))
	aO = aN + base.I32_wrap_i64(int64(uint64(dG)>>(uint(d)%64)))
	aP = aO + base.I32_wrap_i64(int64(uint64(dH)>>(uint(d)%64)))
	b5 = aP + base.I32_wrap_i64(int64(uint64(dI)>>(uint(d)%64)))
	g2 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+20)))
	g3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	dJ = base.I64_extend_i32_u(b5) + g2*g3
	dK = g0*g1 + dJ&e
	dL = gY*gZ + dK&e
	*(*uint32)(unsafe.Add(a, uint32(g)+48)) = uint32(dL)
	g4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+24)))
	g5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	b6 = base.B2i32(uint32(aN) < uint32(b4)) + base.B2i32(uint32(aO) < uint32(aN)) + base.B2i32(uint32(aP) < uint32(aO)) + base.B2i32(uint32(b5) < uint32(aP))
	aQ = b6 + base.I32_wrap_i64(int64(uint64(dJ)>>(uint(d)%64)))
	aR = aQ + base.I32_wrap_i64(int64(uint64(dK)>>(uint(d)%64)))
	b7 = aR + base.I32_wrap_i64(int64(uint64(dL)>>(uint(d)%64)))
	g6 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	g7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+24)))
	dM = base.I64_extend_i32_u(b7) + g6*g7
	dN = g4*g5 + dM&e
	*(*uint32)(unsafe.Add(a, uint32(g)+52)) = uint32(dN)
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+28)))
	g9 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	b8 = base.B2i32(uint32(aQ) < uint32(b6)) + base.B2i32(uint32(aR) < uint32(aQ)) + base.B2i32(uint32(b7) < uint32(aR))
	aS = b8 + base.I32_wrap_i64(int64(uint64(dM)>>(uint(d)%64)))
	b9 = aS + base.I32_wrap_i64(int64(uint64(dN)>>(uint(d)%64)))
	dO = g8*g9 + base.I64_extend_i32_u(b9)
	*(*uint32)(unsafe.Add(a, uint32(g)+56)) = uint32(dO)
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = base.I32_wrap_i64(int64(uint64(dO)>>(uint(d)%64))) + (base.B2i32(uint32(aS) < uint32(b8)) + base.B2i32(uint32(b9) < uint32(aS)))
d:
	eL = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = eL ^ eM
	if l0 == f {
		goto i
	}
	eN = Fn14344(m, l0, f)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	if eN != 0 {
		goto i
	}
	if l3 != 0 {
		goto E
	}
j:
	return 0
A:
	if l2 != l0 {
		f = l0
		goto f
	}
	goto B
C:
	bu = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if bu != 0 {
		goto F
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	bv = dR - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = bv
	I = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	t = *(*int32)(unsafe.Add(a, uint32(dS+bv<<2)))
	if uint32(I) <= uint32(t) {
		goto k
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	u = I - t
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bw - u
	J = 1
	K = (bw - J) & 15
	if u&J == 0 {
		L = u
		N = K
		goto l
	}
	bx = 1
	by = u - bx
	if K != 0 {
		L = by
		N = K - bx
		goto l
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dU
	L = by
	N = 15
l:
	if I == t+J {
		goto k
	}
	O = N
	bz = L
G:
	if O == 0 {
		goto H
	}
	P = O - 1
I:
	if P != 0 {
		goto J
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dY
	bA = 15
K:
	bB = bz - 2
	if bB != 0 {
		O = bA
		bz = bB
		goto G
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = t
	goto g
F:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = bu - 1
	goto g
H:
	dV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = dW
	P = 15
	goto I
J:
	bA = P - 1
	goto K
b:
	if l3 != 0 {
		goto L
	}
m:
	return o
h:
	x = h + i
	if h < 16 {
		goto e
	}
	if i < 16 {
		goto e
	}
	ca = h - i
	if 2 < uint32(ca+1) {
		goto e
	}
	if ca < 0 {
		goto M
	}
	y = h
N:
	cb = 0
	cc = 16
	aT = int32(uint32(y) >> (uint(cc) % 32))
	if aT != 0 {
		goto O
	}
	cd = cb
P:
	if aT != 0 {
		goto Q
	}
	aU = y
R:
	aV = int32(uint32(aU) >> 8)
	if aV != 0 {
		goto S
	}
	ce = 0
T:
	if aV != 0 {
		goto U
	}
	aW = aU
V:
	aX = int32(uint32(aW) >> 4)
	if aX != 0 {
		goto W
	}
	cf = 0
X:
	if aX != 0 {
		goto Y
	}
	aY = aW
Z:
	aZ = int32(uint32(aY) >> 2)
	if aZ != 0 {
		goto aa
	}
	cg = 0
ab:
	if aZ != 0 {
		goto ac
	}
	ch = aY
ad:
	q = Fn14319(m, l3)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	if q == 0 {
		o = p
		goto b
	}
	ci = 1
	a0 = base.B2i32(y != cb) | cd | ce | cf | cg + base.B2i32(1 < uint32(ch)) - ci
	j = ci << (uint(a0) % 32)
	if base.B2i32(h <= j)&base.B2i32(i <= j) == 0 {
		goto ae
	}
	ck = int32(4) << (uint(a0) % 32)
	ei = Fn14345(m, q, ck)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei == 0 {
		o = p
		goto b
	}
	ek = Fn14345(m, f, ck)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	if ek == 0 {
		o = p
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(l2)))
	ep = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn14410(m, em, en, eo, j, h-j, i-j, ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	goto d
D:
	if l3 != 0 {
		goto af
	}
n:
	return 0
af:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if bC != 0 {
		goto ag
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	bD = d1 - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = bD
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	d2 = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	v = *(*int32)(unsafe.Add(a, uint32(d2+bD<<2)))
	if uint32(Q) <= uint32(v) {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	w = Q - v
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = bE - w
	R = 1
	S = (bE - R) & 15
	if w&R == 0 {
		T = w
		U = S
		goto p
	}
	bF = 1
	bG = w - bF
	if S != 0 {
		T = bG
		U = S - bF
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d4
	T = bG
	U = 15
p:
	if Q == v+R {
		goto o
	}
	V = U
	bH = T
ah:
	if V == 0 {
		goto ai
	}
	W = V - 1
aj:
	if W != 0 {
		goto ak
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d8
	bI = 15
al:
	bJ = bH - 2
	if bJ != 0 {
		V = bI
		bH = bJ
		goto ah
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = v
	goto n
ag:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = bC - 1
	goto n
ai:
	d5 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d6
	W = 15
	goto aj
ak:
	bI = W - 1
	goto al
e:
	eq = Fn14345(m, f, x)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i <= h {
		goto an
	}
	B = h
	l = cu
	k = i
	a8 = ct
ao:
	if B <= 0 {
		goto ap
	}
	cv = r + k<<2
	eB = *(*int32)(unsafe.Add(a, uint32(a8)))
	eC = Fn14322(m, r, l, k, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv))) = eC
	if B == 1 {
		goto c
	}
	n = B
	s = 0
aq:
	C = s + cv
	a9 = 4
	ba = r + s
	D = s + a8
	eD = *(*int32)(unsafe.Add(a, uint32(D+a9)))
	eE = Fn14321(m, ba+a9, l, k, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+a9))) = eE
	if n == 2 {
		goto c
	}
	bb = 8
	eF = *(*int32)(unsafe.Add(a, uint32(D+bb)))
	eG = Fn14321(m, ba+bb, l, k, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+bb))) = eG
	if uint32(n) < 4 {
		goto c
	}
	bc = 12
	eH = *(*int32)(unsafe.Add(a, uint32(D+bc)))
	eI = Fn14321(m, ba+bc, l, k, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+bc))) = eI
	if n == 4 {
		goto c
	}
	bd = 16
	cw = s + bd
	eJ = *(*int32)(unsafe.Add(a, uint32(D+bd)))
	eK = Fn14321(m, cw+r, l, k, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C+bd))) = eK
	if 5 < uint32(n) {
		n = n - 4
		s = cw
		goto aq
	}
c:
	goto d
M:
	y = i
	goto N
O:
	cd = cc
	goto P
Q:
	aU = aT
	goto R
S:
	ce = 8
	goto T
U:
	aW = aV
	goto V
W:
	cf = 4
	goto X
Y:
	aY = aX
	goto Z
aa:
	cg = 2
	goto ab
ac:
	ch = aZ
	goto ad
ae:
	cj = int32(8) << (uint(a0) % 32)
	ea = Fn14345(m, q, cj)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	if ea == 0 {
		o = p
		goto b
	}
	ec = Fn14345(m, f, cj)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	if ec == 0 {
		o = p
		goto b
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)))
	eg = *(*int32)(unsafe.Add(a, uint32(l2)))
	eh = *(*int32)(unsafe.Add(a, uint32(q)))
	Fn14412(m, ee, ef, eg, j, h-j, i-j, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	goto d
am:
	if l3 != 0 {
		goto ar
	}
q:
	return 0
ar:
	cl = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cl != 0 {
		goto as
	}
	es = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cm = es - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = cm
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	et = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	z = *(*int32)(unsafe.Add(a, uint32(et+cm<<2)))
	if uint32(a1) <= uint32(z) {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	A = a1 - z
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cn - A
	a2 = 1
	a3 = (cn - a2) & 15
	if A&a2 == 0 {
		a4 = A
		a5 = a3
		goto s
	}
	co = 1
	cp = A - co
	if a3 != 0 {
		a4 = cp
		a5 = a3 - co
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ev
	a4 = cp
	a5 = 15
s:
	if a1 == z+a2 {
		goto r
	}
	a6 = a5
	cq = a4
at:
	if a6 == 0 {
		goto au
	}
	a7 = a6 - 1
av:
	if a7 != 0 {
		goto aw
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ez
	cr = 15
ax:
	cs = cq - 2
	if cs != 0 {
		a6 = cr
		cq = cs
		goto at
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = z
	goto q
as:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = cl - 1
	goto q
au:
	ew = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ex
	a7 = 15
	goto av
aw:
	cr = a7 - 1
	goto ax
an:
	B = i
	l = ct
	k = h
	a8 = cu
	goto ao
ap:
	eA = Fn14322(m, r, l, k, 0)
	a = m.M
	goto c
i:
	o = 1
	goto b
E:
	cx = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cx != 0 {
		goto ay
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cy = eP - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = cy
	be = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	E = *(*int32)(unsafe.Add(a, uint32(eQ+cy<<2)))
	if uint32(be) <= uint32(E) {
		goto t
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = be - E
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cz - F
	bf = 1
	bg = (cz - bf) & 15
	if F&bf == 0 {
		bh = F
		bi = bg
		goto u
	}
	cA = 1
	cB = F - cA
	if bg != 0 {
		bh = cB
		bi = bg - cA
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = eS
	bh = cB
	bi = 15
u:
	if be == E+bf {
		goto t
	}
	bj = bi
	cC = bh
az:
	if bj == 0 {
		goto aA
	}
	bk = bj - 1
aB:
	if bk != 0 {
		goto aC
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = eW
	cD = 15
aD:
	cE = cC - 2
	if cE != 0 {
		bj = cD
		cC = cE
		goto az
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = E
	goto j
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = cx - 1
	goto j
aA:
	eT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = eU
	bk = 15
	goto aB
aC:
	cD = bk - 1
	goto aD
L:
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	if cF != 0 {
		goto aE
	}
	eX = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	cG = eX - 1
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = cG
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	eY = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	G = *(*int32)(unsafe.Add(a, uint32(eY+cG<<2)))
	if uint32(bl) <= uint32(G) {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	H = bl - G
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = cH - H
	bm = 1
	bn = (cH - bm) & 15
	if H&bm == 0 {
		bo = H
		bp = bn
		goto w
	}
	cI = 1
	cJ = H - cI
	if bn != 0 {
		bo = cJ
		bp = bn - cI
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e0
	bo = cJ
	bp = 15
w:
	if bl == G+bm {
		goto v
	}
	bq = bp
	cK = bo
aF:
	if bq == 0 {
		goto aG
	}
	br = bq - 1
aH:
	if br != 0 {
		goto aI
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e4
	cL = 15
aJ:
	cM = cK - 2
	if cM != 0 {
		bq = cL
		cK = cM
		goto aF
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+32)) = G
	goto m
aE:
	*(*int32)(unsafe.Add(a, uint32(l3)+36)) = cF - 1
	goto m
aG:
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+320))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = e2
	br = 15
	goto aH
aI:
	cL = br - 1
	goto aJ
}
func Fn14597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, z, f, A, B, r, C, s, D, E, i, F, G, t, H, h int32
	var I, J, u, K, L, o, N, p, O, v, k, P, w, Q, R, b int32
	var g, j, S, T, U, x, V, W, X, Y, l, Z, aa, ab, ac, q int32
	var ad, n, ae, af, ag, ah, ai, y, aj, d, e, ak, al int32
	_, _, _ = D, Q, ak
	c = 0
	z = m.G0
	f = z - 4096
	m.G0 = f
	if l0 == c {
		goto h
	}
	if l2&1 == 0 {
		h = l0
		goto d
	}
	r = Fn14229(m, 23329356)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = 0
	D = Fn14237(m, r, 130, s, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = r
i:
	if i == 0 {
		goto j
	}
	if l0 == i {
		h = i
		goto d
	}
	b = i
	g = c
c:
	j = Fn14239(m, l1, f, 4096)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if j <= 0 {
		goto k
	}
	X = Fn14242(m, b, f, j)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X == j {
		goto c
	}
e:
	d = b
	e = 0
b:
	if l0 != d {
		goto l
	}
f:
	m.G0 = f + 4096
	return e
m:
	Fn14959(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn14960(m, 8984962, 66, 8460102)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	y = 0
	Fn14961(m, 46, 524320, y, y)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = h
	e = c
	goto b
d:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 522 {
		b = h
		g = c
		goto c
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	K = Fn14237(m, l1, 129, u, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		b = h
		g = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		b = h
		g = c
		goto c
	}
	if o == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N
o:
	if p == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+16))
	v = O
q:
	if v&2097152 == 0 {
		b = h
		g = c
		goto c
	}
	k = Fn14229(m, 23329356)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	w = 0
	Q = Fn14237(m, k, 130, w, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = k
	g = k
	goto c
h:
	A = Fn14229(m, 23329468)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		i = A
		goto i
	}
a:
	return 0
j:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8984962, 44, 8460102)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 0
	Fn14961(m, 46, 524334, t, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = 0
	e = c
	goto b
n:
	p = 0
	goto o
p:
	v = 0
	goto q
g:
	l = 1
	if l2&l != 0 {
		goto r
	}
	if g == 0 {
		d = b
		e = l
		goto b
	}
s:
	n = Fn14239(m, g, f, 4096)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if n < 0 {
		goto e
	}
	if n == 0 {
		d = b
		e = l
		goto b
	}
	af = Fn14242(m, l0, f, n)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == n {
		goto s
	}
	goto e
t:
	if j < 0 {
		d = b
		e = c
		goto b
	}
	goto g
k:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 522 {
		goto t
	}
	x = 0
	V = Fn14237(m, l1, 113, x, x)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if j != 0 {
		d = b
		e = c
		goto b
	}
	if 0 < V {
		goto g
	}
	d = b
	e = c
	goto b
r:
	Z = Fn14508(m, b, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		d = b
		e = l
		goto b
	}
	Fn14959(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn14960(m, 8984962, 94, 8460102)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 46, 140, q, q)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = b
	e = q
	goto b
l:
	ak = Fn14230(m, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn14675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, aD, q, aE, aF, aG, U, aH, aI, r, s, t, aJ, V, aK, u int32
	var l, W, X, Y, v, Z, aa, w, x, ab, ac, y, z, ad, A, B int32
	var ae, C, D, af, ag, ah, ai, aj, ak, al, am, aL, E, an, ao, F int32
	var ap, G, H, aq, I, J, ar, K, L, as, at, i, au, b, aM, N int32
	var n, o, av, aN, aO, c, f, aw, O, g, ax, P, j, p, k, ay int32
	var az, Q, R, aA, aP, aQ, aR, S, aB, d, e, aS, aT, aC, aU, T int32
	var aV int32
	h = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aD == h {
		goto g
	}
	if uint32(l1-8) < 4294967289 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	U = 54
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aI == 0 {
		d = h
		e = U
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = s - 1
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aJ&4 != 0 {
		goto j
	}
	if s == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(aL+t<<2)))
	an = 0
	ao = 16
	F = int32(uint32(E) >> (uint(ao) % 32))
	if F != 0 {
		goto l
	}
	ap = an
m:
	if F != 0 {
		goto n
	}
	G = E
o:
	H = int32(uint32(G) >> 8)
	if H != 0 {
		goto p
	}
	aq = 0
q:
	if H != 0 {
		goto r
	}
	I = G
s:
	J = int32(uint32(I) >> 4)
	if J != 0 {
		goto t
	}
	ar = 0
u:
	if J != 0 {
		goto v
	}
	K = I
w:
	L = int32(uint32(K) >> 2)
	if L != 0 {
		goto x
	}
	as = 0
y:
	if L != 0 {
		goto z
	}
	at = K
A:
	i = t<<5 | base.B2i32(E != an) | ap | aq | ar | as + base.B2i32(1 < uint32(at))
d:
	au = i + 1
	b = Fn15838(m, au, 8979105, 59)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	if b == 0 {
		goto B
	}
	N = 1
	n = N << (uint(l1) % 32)
	o = int32(2) << (uint(l1) % 32)
	av = o - N
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	c = aO & av
	f = h
C:
	if c == 0 {
		goto D
	}
	if c&1 != 0 {
		goto E
	}
	aw = c
F:
	p = aw
	k = 0
c:
	if aG != 0 {
		goto G
	}
	ay = k
H:
	*(*uint8)(unsafe.Add(a, uint32(b+f))) = uint8(ay)
	az = f + 1
	Q = az + l1
	R = 0
	if Q < R {
		S = R
		goto e
	}
	aA = int32(uint32(Q) >> 5)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aP <= aA {
		S = R
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+aA<<2)))
	S = int32(uint32(aR)>>(uint(Q)%32)) & 1
e:
	aB = int32(int64(S<<(uint(l1)%32)) + int64(p>>1))
	if aB <= o {
		c = aB
		f = az
		goto C
	}
	d = b
	e = 121
a:
	Fn14959(m)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	Fn14960(m, 8979105, e, 9100325)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	aC = 0
	Fn14961(m, 3, 786691, aC, aC)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	T = d
f:
	Fn15841(m, T, 8979105, 134)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	return 0
g:
	q = Fn15838(m, 1, 8979105, 32)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	if q == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aF)
	return q
b:
	return 0
I:
	T = h
	goto f
h:
	d = h
	e = 42
	goto a
i:
	d = h
	e = U
	goto a
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < V {
		goto J
	}
	al = r
K:
	if s != 0 {
		goto L
	}
	am = 0
M:
	i = am
	goto d
J:
	aK = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = aK
	l = t
	W = r
	X = V
	Y = r
N:
	if l != 0 {
		goto O
	}
	v = -1
P:
	Z = 0
	aa = 16
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	x = int32(uint32(w) >> (uint(aa) % 32))
	if x != 0 {
		goto Q
	}
	ab = Z
R:
	ac = 0
	if x != 0 {
		goto S
	}
	y = w
T:
	z = int32(uint32(y) >> 8)
	if z != 0 {
		goto U
	}
	ad = ac
V:
	if z != 0 {
		goto W
	}
	A = y
X:
	B = int32(uint32(A) >> 4)
	if B != 0 {
		goto Y
	}
	ae = 0
Z:
	if B != 0 {
		goto aa
	}
	C = A
ab:
	D = int32(uint32(C) >> 2)
	if D != 0 {
		goto ac
	}
	af = 0
ad:
	if D != 0 {
		goto ae
	}
	ag = C
af:
	if l != 0 {
		goto ag
	}
	ah = ab | base.B2i32(w != ac) | ad | ae | af + base.B2i32(1 < uint32(ag))
ah:
	ai = (v^-1)&32 + W + ah
	aj = 1
	ak = X - aj
	if ak != 0 {
		u = u + 4
		l = l - aj
		W = ai
		X = ak
		Y = v
		goto N
	}
	al = ai
	goto K
O:
	v = Y
	goto P
Q:
	ab = aa
	goto R
S:
	y = x
	goto T
U:
	ad = 8
	goto V
W:
	A = z
	goto X
Y:
	ae = 4
	goto Z
aa:
	C = B
	goto ab
ac:
	af = 2
	goto ad
ae:
	ag = D
	goto af
ag:
	ah = Z
	goto ah
L:
	am = al
	goto M
k:
	i = 0
	goto d
l:
	ap = ao
	goto m
n:
	G = F
	goto o
p:
	aq = 8
	goto q
r:
	I = H
	goto s
t:
	ar = 4
	goto u
v:
	K = J
	goto w
x:
	as = 2
	goto y
z:
	at = L
	goto A
B:
	T = 0
	goto f
ai:
	if uint32(au) < uint32(f) {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	return b
E:
	if c&n == 0 {
		goto ak
	}
	if uint32(l1+f+1) < uint32(i) {
		goto al
	}
	O = c & int32(uint32(av)>>(uint(N)%32))
am:
	g = O
	ax = base.B2i32(O&1 == 0)
an:
	P = 98
	if g <= 0-n {
		d = b
		e = P
		goto a
	}
	if n <= g {
		d = b
		e = P
		goto a
	}
	if ax != 0 {
		d = b
		e = P
		goto a
	}
	j = c - g
	if j == 0 {
		goto ao
	}
	if j == o {
		p = j
		k = g
		goto c
	}
	if j == n {
		p = j
		k = g
		goto c
	}
	d = b
	e = 110
	goto a
D:
	if uint32(i) <= uint32(l1+f+1) {
		goto ai
	}
	aw = 0
	goto F
ak:
	g = c
	ax = 0
	goto an
al:
	O = c - o
	goto am
ao:
	p = 0
	k = g
	goto c
aj:
	d = b
	e = 127
	goto a
G:
	ay = 0 - k
	goto H
}
func Fn14751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, al, b, D, l, E, am, F, G, n, an, ao, ap, H, g, I int32
	var aq, ar, as, at, o, au, av, aw, ax, J, p, K, ay, L, N, q int32
	var az, aA, aB, aC, O, P, r, Q, aD, R, S, s, aE, aF, T, U int32
	var V, t, W, aG, X, Y, f, e, aH, u, aI, aJ, aK, aL, v, aM int32
	var Z, h, i, w, aN, x, aO, aa, ab, aP, ac, j, y, aQ, z, aR int32
	var ad, ae, aS, af, k, A, aT, B, aU, ag, ah, aV, ai, C, aj, ak int32
	var aW, aX, aY, aZ, c int32
	d = 0
	al = m.G0
	b = al - 16
	m.G0 = b
	if l0 == d {
		c = d
		goto a
	}
	if l1 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if D == 0 {
		goto d
	}
	l = l1
	E = D
l:
	am = Fn27948(m, 8766830, E)
	a = m.M
	if am == 0 {
		goto m
	}
	F = l + 20
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		l = F
		E = G
		goto l
	}
d:
	n = 0
n:
	if n == 0 {
		goto c
	}
	an = Fn15907(m, n, b+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	if an == 0 {
		c = d
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 1 < uint32(H) {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if g == 0 {
		c = d
		goto a
	}
	I = 0
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aq != 1 {
		o = I
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 1 {
		o = I
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = base.B2i32(at == 0)
e:
	if o != 0 {
		goto c
	}
	if H == 1 {
		goto o
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw & -4097
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ax + 1
c:
	if l1 == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto f
	}
	p = l1
	K = J
p:
	ay = Fn27948(m, 8968795, K)
	a = m.M
	if ay == 0 {
		goto q
	}
	L = p + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		p = L
		K = N
		goto p
	}
f:
	q = 0
r:
	if q != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	if l1 == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if P == 0 {
		goto g
	}
	r = l1
	Q = P
u:
	aD = Fn27948(m, 8494271, Q)
	a = m.M
	if aD == 0 {
		goto v
	}
	R = r + 20
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		r = R
		Q = S
		goto u
	}
g:
	s = 0
w:
	if s != 0 {
		goto x
	}
y:
	if l1 == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	if V == 0 {
		goto h
	}
	t = l1
	W = V
z:
	aG = Fn27948(m, 8723623, W)
	a = m.M
	if aG == 0 {
		goto A
	}
	X = t + 20
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		t = X
		W = Y
		goto z
	}
h:
	f = 0
B:
	if f == 0 {
		c = 1
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch aH - 4 {
	case 0:
		goto C
	default:
		c = e
	case 2:
		goto D
	}
a:
	m.G0 = b + 16
	return c
m:
	n = l
	goto n
b:
	return 0
o:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = au | 4096
	av = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = av + 1
	goto c
q:
	q = p
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	az = Fn15907(m, q, b+12)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az == 0 {
		c = d
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 0 {
		goto E
	}
	O = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aB&-3 | O
	goto t
E:
	O = 0
	goto F
i:
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW & -24577
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aX + 1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aY | ak
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aZ + 1
	c = 1
	goto a
j:
	i = h
	w = 8472682
G:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	x = Fn15801(m, aN)
	a = m.M
	aO = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	aa = Fn15801(m, aO)
	a = m.M
	if x != aa {
		ac = aa
		goto H
	}
	ab = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aP != 0 {
		i = i + ab
		w = w + ab
		goto G
	}
	ac = x
H:
	if x-ac == 0 {
		C = 23370080
		goto k
	}
	j = h
	y = 8922278
I:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	z = Fn15801(m, aQ)
	a = m.M
	aR = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	ad = Fn15801(m, aR)
	a = m.M
	if z != ad {
		af = ad
		goto J
	}
	ae = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aS != 0 {
		j = j + ae
		y = y + ae
		goto I
	}
	af = z
J:
	if z-af == 0 {
		C = 23370088
		goto k
	}
	k = h
	A = 8441058
K:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	B = Fn15801(m, aT)
	a = m.M
	aU = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ag = Fn15801(m, aU)
	a = m.M
	if B != ag {
		ai = ag
		goto L
	}
	ah = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aV != 0 {
		k = k + ah
		A = A + ah
		goto K
	}
	ai = B
L:
	if B-ai != 0 {
		c = e
		goto a
	}
	C = 23370096
k:
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	if aj == -1 {
		c = e
		goto a
	}
	ak = aj
	goto i
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Z != 0 {
		h = Z
		goto j
	}
	ak = 0
	goto i
N:
	Fn14959(m)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	Fn14960(m, 8985643, 534, 8994409)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	v = 0
	Fn14961(m, 16, 104, v, v)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
	c = v
	goto a
v:
	s = r
	goto w
x:
	aE = Fn14752(m, s, b+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	if aE == 0 {
		goto N
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if U != 0 {
		goto O
	}
P:
	goto y
O:
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = T
	goto P
A:
	f = t
	goto B
D:
	aI = Fn15932(m, f, b+12)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI != 0 {
		goto M
	}
	c = e
	goto a
C:
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	if u == 0 {
		c = e
		goto a
	}
	h = u
	goto j
}
func Fn15052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, u, aH, bH, aI, aJ, bI, aK, z, bJ, aL, k, l, aa, aM int32
	var e, O, f, P, A, ab, n, aN, aO, ac, B, bK, g, o, v, aP int32
	var bL, ad, C, aQ, bM, D, ae, af, Q, aR, R, aS, bN, ag, aT, bO int32
	var ah, aU, aV, bP, ai, aW, bQ, aj, ak, aX, bR, aY, bS, bT, aZ, al int32
	var p, E, a0, a1, a2, bU, am, a3, bV, an, a4, a5, bW, S, a6, bX int32
	var T, a7, a8, a9, ba, bb, ao, bc, ap, bY, bZ, b0, F, w, bd, aq int32
	var ar, as, be, bf, G, h, x, j, U, bg, bh, b1, i, q, H, bi int32
	var b2, at, I, bj, b3, y, J, au, av, V, bk, W, bl, b4, aw, bm int32
	var b5, ax, bn, bo, b6, ay, bp, b7, az, aA, bq, b8, br, b9, ca, bs int32
	var aB, r, K, bt, bu, bv, cb, aC, bw, cc, aD, bx, by, cd, X, bz int32
	var ce, Y, bA, bB, bC, bD, bE, aE, bF, aF, cf, cg, ch, L, N, Z int32
	var aG, bG, b, c, d int32
	s = 0
	t = l0 + 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= s {
		z = s
		goto d
	}
	aH = u + t
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aH-1))))
	if bH != 61 {
		z = 0
		goto d
	}
	aI = 1
	if u == aI {
		z = aI
		goto d
	}
	aJ = 2
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(aH-aJ))))
	if bI == 61 {
		goto r
	}
	aK = 1
s:
	z = aK
d:
	if l4 == 0 {
		goto t
	}
	if l4 <= 0 {
		goto u
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bJ&2 != 0 {
		goto v
	}
	aL = 23375472
w:
	k = -1
	l = l1
	aa = l3
	aM = l4
	e = u
	O = z
	f = s
x:
	P = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if P < 0 {
		b = e
		c = f
		d = k
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(P+aL))))
	if A == 255 {
		b = e
		c = f
		d = k
		goto a
	}
	if P == 61 {
		goto y
	}
	if O <= 0 {
		goto z
	}
	if A&236 != 224 {
		b = e
		c = f
		d = k
		goto a
	}
	ab = O
A:
	if 2 < ab {
		b = e
		c = f
		d = k
		goto a
	}
	n = ab
B:
	aN = 242
	aO = base.B2i32(A != aN)
	if A == aN {
		G = l
		h = e
		x = n
		j = f
		U = aO
		goto f
	}
	if A&236 != 224 {
		goto C
	}
	ac = e
D:
	if ac == 64 {
		goto E
	}
	aq = l
	ar = ac
	as = f
F:
	be = 1
	bf = aM - be
	if bf != 0 {
		l = aq
		aa = aa + be
		aM = bf
		e = ar
		O = n
		f = as
		goto x
	}
	G = aq
	h = ar
	x = n
	j = as
	U = aO
f:
	if h <= 0 {
		Z = h
		aG = j
		goto g
	}
	if h&3 == 0 {
		goto G
	}
	if U == 0 {
		b = h
		c = j
		d = -1
		goto a
	}
	Z = h
	aG = j
g:
	bG = 0
	b = Z
	c = aG
	d = U & (base.B2i32(x == bG) | base.B2i32(Z != bG))
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return d
r:
	aK = aJ
	goto s
t:
	b = u
	c = s
	d = s
	goto a
u:
	G = l1
	h = u
	x = z
	j = s
	U = 1
	goto f
v:
	aL = 23375344
	goto w
y:
	ab = O + 1
	goto A
z:
	n = 0
	goto B
C:
	if 63 < e {
		b = e
		c = f
		d = k
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e+t))) = uint8(P)
	ac = e + 1
	goto D
E:
	B = 0
	if l0 != 0 {
		goto H
	}
I:
	g = 23375472
J:
	o = 64
	v = t
K:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if aP < 0 {
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aP+g))))
	if bL != 224 {
		goto h
	}
	ad = 1
	if ad < o {
		o = o - ad
		v = v + ad
		goto K
	}
	w = 0
i:
	if w < 0 {
		b = B
		c = f
		d = k
		goto a
	}
	bd = 0
	if base.B2i32(w == bd)&base.B2i32(bd < n) != 0 {
		b = B
		c = f
		d = k
		goto a
	}
	aq = l + w
	ar = B
	as = w + f
	goto F
H:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if bK&2 != 0 {
		g = 23375344
		goto J
	}
	goto I
b:
	w = F
	goto i
j:
	ae = -1
	if D&3 != 0 {
		F = ae
		goto b
	}
	if D == 0 {
		goto L
	}
	if 5 <= D {
		goto M
	}
	p = l
	E = v
	a0 = 3
N:
	a1 = 255
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if 0 <= a2 {
		goto O
	}
	am = a1
P:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(E)+1)))
	if 0 <= a3 {
		goto Q
	}
	an = a1
R:
	a4 = 255
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(E)+2)))
	if 0 <= a5 {
		goto S
	}
	S = a4
T:
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E)+3)))
	if 0 <= a6 {
		goto U
	}
	T = a4
V:
	if base.I32_extend8_s(am|an|S|T) < 0 {
		F = ae
		goto b
	}
	a7 = 255
	a8 = an&a7<<12 | am&a7<<18
	a9 = S << 6 & 16320
	if n == -1 {
		goto W
	}
	ao = n
X:
	bc = a8 | a9
	ap = int32(uint32(a8) >> 16)
	switch ao - 1 {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ap)
	bZ = T | a9
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(bZ)
	b0 = int32(uint32(bc) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(b0)
k:
	F = a0 - ao
	goto b
h:
	if uint32(o) < 4 {
		goto aa
	}
	C = 0
ab:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(l0+68-1+C))))
	if aQ < 0 {
		goto l
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+g))))
	if bM&236 != 224 {
		goto l
	}
	if 4 < o+C {
		C = C - 1
		goto ab
	}
	F = -1
	goto b
aa:
	D = o
	goto j
ac:
	D = o + C
	goto j
l:
	goto ac
L:
	w = 0
	goto i
M:
	af = B
	Q = B
ad:
	aR = 255
	R = v + af
	aS = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if 0 <= aS {
		goto ae
	}
	ag = aR
af:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(R+1))))
	if 0 <= aT {
		goto ag
	}
	ah = aR
ah:
	aU = 255
	aV = int32(*(*int8)(unsafe.Add(a, uint32(R+2))))
	if 0 <= aV {
		goto ai
	}
	ai = aU
aj:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(R+3))))
	if 0 <= aW {
		goto ak
	}
	aj = aU
al:
	if base.I32_extend8_s(ag|ah|ai|aj) < 0 {
		F = ae
		goto b
	}
	ak = l + Q
	aX = ai << 6
	bR = aj | aX
	*(*uint8)(unsafe.Add(a, uint32(ak+2))) = uint8(bR)
	aY = ah << 12
	bS = int32(uint32(aY|aX&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(ak+1))) = uint8(bS)
	bT = int32(uint32(aY&983040|ag<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(bT)
	aZ = Q + 3
	al = af + 4
	if al < D-4 {
		af = al
		Q = aZ
		goto ad
	}
	p = l + aZ
	E = v + al
	a0 = Q + 6
	goto N
ae:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aS+g))))
	ag = bN
	goto af
ag:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aT+g))))
	ah = bO
	goto ah
ai:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g+aV))))
	ai = bP
	goto aj
ak:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aW+g))))
	aj = bQ
	goto al
O:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(a2+g))))
	am = bU
	goto P
Q:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a3+g))))
	an = bV
	goto R
S:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(g+a5))))
	S = bW
	goto T
U:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a6+g))))
	T = bX
	goto V
W:
	ba = 255
	bb = 61
	ao = base.B2i32(T&ba == bb) + base.B2i32(S&ba == bb)
	goto X
Y:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ap)
	bY = int32(uint32(bc) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(bY)
	goto k
Z:
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ap)
	goto k
G:
	bg = -1
	bh = 0
	if l0 != 0 {
		goto am
	}
an:
	i = 23375472
ao:
	if h <= 0 {
		goto ap
	}
	q = h
	H = t
aq:
	bi = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if bi < 0 {
		goto m
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+i))))
	if b2 != 224 {
		goto m
	}
	at = 1
	if at < q {
		q = q - at
		H = H + at
		goto aq
	}
	N = 0
n:
	if N < 0 {
		goto ar
	}
	if x <= 0 {
		goto o
	}
	if N != 0 {
		goto o
	}
	b = 0
	c = j
	d = bg
	goto a
am:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if b1&2 != 0 {
		i = 23375344
		goto ao
	}
	goto an
c:
	N = L
	goto n
e:
	au = -1
	if y&3 != 0 {
		L = au
		goto c
	}
	if y == 0 {
		goto as
	}
	if 5 <= y {
		goto at
	}
	r = G
	K = J
	bt = 3
au:
	bu = 255
	bv = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	if 0 <= bv {
		goto av
	}
	aC = bu
aw:
	bw = int32(*(*int8)(unsafe.Add(a, uint32(K)+1)))
	if 0 <= bw {
		goto ax
	}
	aD = bu
ay:
	bx = 255
	by = int32(*(*int8)(unsafe.Add(a, uint32(K)+2)))
	if 0 <= by {
		goto az
	}
	X = bx
aA:
	bz = int32(*(*int8)(unsafe.Add(a, uint32(K)+3)))
	if 0 <= bz {
		goto aB
	}
	Y = bx
aC:
	if base.I32_extend8_s(aC|aD|X|Y) < 0 {
		L = au
		goto c
	}
	bA = 255
	bB = aD&bA<<12 | aC&bA<<18
	bC = X << 6 & 16320
	if x == -1 {
		goto aD
	}
	aE = x
aE:
	bF = bB | bC
	aF = int32(uint32(bB) >> 16)
	switch aE - 1 {
	case 0:
		goto aF
	case 1:
		goto aG
	default:
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	cg = Y | bC
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(cg)
	ch = int32(uint32(bF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(ch)
p:
	L = bt - aE
	goto c
ap:
	y = h
	J = t
	goto e
m:
	if uint32(q) < 4 {
		goto aH
	}
	I = 0
aI:
	bj = int32(*(*int8)(unsafe.Add(a, uint32(t+h-1+I))))
	if bj < 0 {
		goto q
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj+i))))
	if b3&236 != 224 {
		goto q
	}
	if 4 < q+I {
		I = I - 1
		goto aI
	}
	L = -1
	goto c
aH:
	y = q
	J = H
	goto e
aJ:
	y = q + I
	J = H
	goto e
q:
	goto aJ
as:
	N = 0
	goto n
at:
	av = bh
	V = bh
aK:
	bk = 255
	W = J + av
	bl = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if 0 <= bl {
		goto aL
	}
	aw = bk
aM:
	bm = int32(*(*int8)(unsafe.Add(a, uint32(W+1))))
	if 0 <= bm {
		goto aN
	}
	ax = bk
aO:
	bn = 255
	bo = int32(*(*int8)(unsafe.Add(a, uint32(W+2))))
	if 0 <= bo {
		goto aP
	}
	ay = bn
aQ:
	bp = int32(*(*int8)(unsafe.Add(a, uint32(W+3))))
	if 0 <= bp {
		goto aR
	}
	az = bn
aS:
	if base.I32_extend8_s(aw|ax|ay|az) < 0 {
		L = au
		goto c
	}
	aA = G + V
	bq = ay << 6
	b8 = az | bq
	*(*uint8)(unsafe.Add(a, uint32(aA+2))) = uint8(b8)
	br = ax << 12
	b9 = int32(uint32(br|bq&16128) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(aA+1))) = uint8(b9)
	ca = int32(uint32(br&983040|aw<<18) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ca)
	bs = V + 3
	aB = av + 4
	if aB < y-4 {
		av = aB
		V = bs
		goto aK
	}
	r = G + bs
	K = J + aB
	bt = V + 6
	goto au
aL:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(bl+i))))
	aw = b4
	goto aM
aN:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(bm+i))))
	ax = b5
	goto aO
aP:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+bo))))
	ay = b6
	goto aQ
aR:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+i))))
	az = b7
	goto aS
av:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(bv+i))))
	aC = cb
	goto aw
ax:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(bw+i))))
	aD = cc
	goto ay
az:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i+by))))
	X = cd
	goto aA
aB:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(bz+i))))
	Y = ce
	goto aC
aD:
	bD = 255
	bE = 61
	aE = base.B2i32(Y&bD == bE) + base.B2i32(X&bD == bE)
	goto aE
aF:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	cf = int32(uint32(bF) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(r)+1)) = uint8(cf)
	goto p
aG:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aF)
	goto p
ar:
	b = 0
	c = j
	d = bg
	goto a
o:
	Z = 0
	aG = N + j
	goto g
}
func Fn15120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, b, t, o, u, v, i, w, c, x, y, z, j, A, e, B int32
	var C, D, k, E, p, F, G, H, I, l, J, K, L, N, O, P int32
	var Q, R, S, T, d, U, V, W, X, n, Y, q, Z, aa, ab, ac int32
	var r, ad, ae, f, af, g, h, ag int32
	var ah, ai, aj, ak, al, am, an int64
	s = m.G0
	b = s - 96
	m.G0 = b
	if l0 == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = t
g:
	if o == 0 {
		goto h
	}
	c = Fn14072(m, 23375784, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	e = Fn15107(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e < 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p == 0 {
		goto e
	}
	F = Fn14031(m, b+32, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto k
	}
l:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8975213, 280, 8419838)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 123, l, l)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = l
c:
	if e == 0 {
		g = c
		h = f
		goto b
	}
	Fn15844(m, b+32, e)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	g = c
	h = f
b:
	Fn14126(m, g, 23375784)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	m.G0 = b + 96
	return h
f:
	o = 0
	goto g
h:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8975213, 254, 8419838)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 131, i, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = i
		h = 0
		goto b
	}
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8975213, 263, 8419838)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 6, 114, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = j
	h = 0
	goto b
j:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8975213, 269, 8419838)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 130, k, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = c
	h = k
	goto b
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = Fn14031(m, b+8, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = Fn14031(m, b+16, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = Fn14031(m, b+24, R)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto d
	}
	d = 0
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+24))
	U = Fn15629(m, d, d, d, d, ai, aj, ak, d, d, l7, l8)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto m
	}
d:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8975213, 291, 8419838)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 171, n, n)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	f = n
	goto c
k:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if ah == base.I64_extend_i32_u(e) {
		goto e
	}
	goto l
m:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	am = *(*int64)(unsafe.Add(a, uint32(b)+16))
	an = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ab = Fn15629(m, l1, l2, Z, aa, al, am, an, b+32, e, l7, l8)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab == 0 {
		f = d
		goto c
	}
	r = 0
	ad = Fn15060(m, l0, r, b+32, r, l6)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	f = ad
	goto c
}
func Fn15384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, d, o, p, h, q, r, s, t, g, u, v, w, x, y int32
	var i, z, j, e, A, B, C, D, E, F, G, H, k, I, l, f int32
	var J, K, c int32
	n = m.G0
	b = n - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = Fn16070(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if l3 != 0 {
		goto f
	}
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	E = Fn14268(m, l0, 9336483, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 < E {
		goto e
	}
	c = 0
b:
	m.G0 = b + 96
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	G = Fn14268(m, l0, 9337462, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto h
	}
	k = 32
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(I)))
	switch l - 1034 {
	case 0:
		f = k
		goto c
	case 1:
		goto i
	default:
	}
	if l == 1087 {
		f = k
		goto c
	}
	f = 57
c:
	J = Fn15191(m, l0, d+9, f, l2+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = base.B2i32(J != 0)
	goto b
f:
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
	s = Fn14268(m, l0, 9335883, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = base.B2i32(0 < s)
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l2
	g = 0
	u = Fn14268(m, l0, 9336463, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	w = Fn14268(m, l0, 9336543, b - -64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		c = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i = 32
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	switch j - 1034 {
	case 0:
		e = i
		goto d
	case 1:
		goto m
	default:
	}
	if j == 1087 {
		e = i
		goto d
	}
	e = 57
d:
	A = Fn15191(m, l0, y, e, l2+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = g
		goto b
	}
	goto e
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if r != 0 {
		goto l
	}
	goto k
m:
	e = 56
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	C = Fn14268(m, l0, 9335909, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = base.B2i32(0 < C)
	goto b
h:
	c = 0
	goto b
i:
	f = 56
	goto c
}
func Fn15601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, b, w, x, i, e, y, z, A, B, C, D, E, j, F, G int32
	var H, I, k, J, l, K, L, d, N, O, P, n, Q, o, R, S int32
	var h, p, T, U, q, V, W, f, g, X, Y, r, Z, c, s, t int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var u int64
	_, _, _ = z, D, K
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if l1 != 0 {
		goto f
	}
	w = Fn16069(m, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
g:
	e = Fn15643(m, l0, i, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	z = Fn14963(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn15639(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 1 {
		goto h
	}
	K = Fn14964(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = Fn15594(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if d == 0 {
		goto i
	}
	o = 0
	R = Fn15589(m, d, o, l1, -1, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = d
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h == 0 {
		c = d
		goto c
	}
	if l5 != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if q == 0 {
		goto k
	}
	V = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, d, l3, l4)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto d
	}
	f = 180
	g = 489
e:
	Fn14959(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn14960(m, 8986999, g, 8458734)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 6, f, r, r)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	c = d
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s - t
	if t < s {
		goto b
	}
	Fn15593(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn15812(m, 17, c, c+40)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn16043(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn16460(m, ae, 10050)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn15841(m, c, 8986999, 1769)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
d:
	Fn15645(m, e)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.G0 = b + 48
	return ai
f:
	i = l1
	goto g
a:
	return 0
h:
	D = Fn14966(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l5 != 0 {
		goto l
	}
	j = 8990353
m:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = u
	F = Fn15640(m, e, b+44, 135, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 1 {
		goto d
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8986999, 445, 8458734)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 180, k, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l != 0 {
		c = l
		goto c
	}
	goto b
l:
	j = 8426733
	goto m
i:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8986999, 460, 8458734)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 6, 524294, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if p == 0 {
		goto n
	}
	T = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, l3, l4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto d
	}
	f = 180
	g = 479
	goto e
n:
	f = 150
	g = 474
	goto e
k:
	f = 150
	g = 484
	goto e
}
func Fn15619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, A, b, B, d, l, h, C, n, D, E, F, G, H, I, o int32
	var J, K, L, p, N, q, f, i, g, O, e, j, P, r, Q, R int32
	var S, T, U, V, s, W, X, Y, t, Z, u, aa, v, w, x, ab int32
	var c int32
	var y, ac, ad, z, ae, af int64
	k = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	if l0 == k {
		c = k
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if B != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+92))
	if w == 0 {
		goto b
	}
	x = m.T0[w].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 10, 0, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if 0 < x {
		c = x
		goto c
	}
b:
	c = 0
c:
	m.G0 = b + 80
	return c
e:
	d = b + 32
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8407714
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	y = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(h))) = y
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ad
	n = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if n != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto g
	}
	K = Fn15526(m, l0, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		goto b
	}
h:
	p = b + 32
	if p == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = base.B2i32(N != -1)
j:
	if q == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == -1 {
		goto b
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	g = Fn15838(m, f, 8986999, 1409)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if g == 0 {
		c = i
		goto c
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8407714
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	z = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(j))) = z
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ae = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r != 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if T == 0 {
		goto l
	}
	X = Fn15526(m, l0, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X <= 0 {
		goto d
	}
m:
	t = b + 32
	if t == 0 {
		goto n
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = base.B2i32(Z != -1)
o:
	if u != 0 {
		goto p
	}
d:
	Fn15841(m, g, 8986999, 1416)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = i
	goto c
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	E = Fn15470(m, n, D, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if 0 < E {
		goto h
	}
	goto b
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8986999, 2389, 8531095)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 6, 163, o, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
i:
	q = 0
	goto j
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	c = f
	goto c
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	R = Fn15470(m, r, Q, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if 0 < R {
		goto m
	}
	goto d
l:
	Fn14959(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn14960(m, 8986999, 2389, 8531095)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	s = 0
	Fn14961(m, 6, 163, s, s)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto d
n:
	u = 0
	goto o
}
func Fn16692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, ac, f, c, ad, ae, E, af, ag, F, ah, g, o, ai, aj, ak int32
	var h, b, G, H, t, d, u, i, I, v, J, K, p, q, L, N int32
	var al, am, O, P, w, e, x, j, Q, y, R, S, r, s, T, U int32
	var an, ao, V, z, ap, k, aq, ar, as, A, at, au, av, aw, ax, ay int32
	var W, az, X, l, aA, Y, aB, aC, Z, aD, aa, aE, aF, ab, aG, aH int32
	var aI, B, aJ, n, aK, aL, C int32
	D = 0
	ac = m.G0
	f = ac - 16
	m.G0 = f
	c = Fn14131(m, 23558572)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if c != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	Fn14960(m, 8977097, 159, 9037774)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	F = 0
	Fn14961(m, 34, 524301, F, F)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	n = D
b:
	Fn14126(m, c, 23558572)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	Fn14126(m, n, 23558476)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	C = 0
f:
	m.G0 = f + 16
	return C
k:
	g = D
l:
	o = 0
	if l2 == o {
		h = o
		goto c
	}
	if g < 0 {
		h = o
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai <= g {
		h = o
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+g<<2)))
	h = ak
c:
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = 8898041
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if H == 0 {
		goto m
	}
	t = b + 1
	d = G
	u = 8
	i = H
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if i != I {
		p = d
		q = i
		goto d
	}
	if I == 0 {
		p = d
		q = i
		goto d
	}
	if u == 0 {
		p = d
		q = i
		goto d
	}
	v = 1
	J = d + v
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K != 0 {
		t = t + v
		d = J
		u = u - v
		i = K
		goto n
	}
	p = J
	q = 0
d:
	L = p
	N = q
o:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if N-al != 0 {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if am == 0 {
		goto g
	}
	V = 10
	z = c
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + V
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ap
	k = Fn14131(m, 23558476)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if k == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	av = Fn16749(m, au, l1, f+4, 1)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 0 {
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)))
	if X == 0 {
		goto s
	}
	Y = X
t:
	aB = Fn16457(m, Y, k)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB == 0 {
		goto h
	}
	Z = g + 1
	if l2 == 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = aD
v:
	if aa <= Z {
		C = c
		goto f
	}
	g = Z
	goto l
a:
	return 0
j:
	if l2 == 0 {
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = ae
x:
	if E <= 0 {
		C = c
		goto f
	}
	goto k
w:
	E = -1
	goto x
i:
	Fn14959(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Fn14960(m, 8977097, 171, 9037774)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	B = 0
	Fn14961(m, 34, 143, B, B)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	n = B
	goto b
y:
	Fn14959(m)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn14960(m, 8977097, 187, 9037774)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	ab = 0
	Fn14961(m, 34, 524303, ab, ab)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	n = k
	goto b
g:
	O = 8933193
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P == 0 {
		goto z
	}
	w = b + 1
	e = O
	x = 7
	j = P
A:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j != Q {
		r = e
		s = j
		goto e
	}
	if Q == 0 {
		r = e
		s = j
		goto e
	}
	if x == 0 {
		r = e
		s = j
		goto e
	}
	y = 1
	R = e + y
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S != 0 {
		w = w + y
		e = R
		x = x - y
		j = S
		goto A
	}
	r = R
	s = 0
e:
	T = r
	U = s
B:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if U-an != 0 {
		goto i
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ao == 0 {
		goto i
	}
	V = 9
	z = c + 4
	goto p
m:
	L = G
	N = 0
	goto o
z:
	T = O
	U = 0
	goto B
q:
	Fn14959(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	Fn14960(m, 8977097, 177, 9037774)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	A = 0
	Fn14961(m, 34, 524301, A, A)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	n = A
	goto b
r:
	Fn14959(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn14960(m, 8977097, 181, 9037774)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	W = 0
	Fn14961(m, 34, 524322, W, W)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	n = k
	goto b
h:
	goto y
s:
	l = Fn16444(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if l != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	if l == 0 {
		goto h
	}
	Y = l
	goto t
C:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10589
	goto D
u:
	aa = -1
	goto v
}
func Fn17853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, g, z, h, u, i, v, j, w, x, f, k, A, l, c, d int32
	var b, n, o, p, q, r, s, t, y int32
	if 32 <= uint32(l3) {
		goto a
	}
	y = 0
b:
	return y
a:
	e = l0 + 40
	g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	z = 128
	*(*uint8)(unsafe.Add(a, uint32(e+g))) = uint8(z)
	h = g + 1
	if uint32(h) < 57 {
		goto c
	}
	u = 63 - g
	if u != 0 {
		goto d
	}
e:
	Fn17851(m, l0, e, 1)
	a = m.M
	i = 0
f:
	v = 56 - i
	if v != 0 {
		goto g
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = 16
	x = -16711936
	f = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = int32(uint32((j^base.I32_rotr(j, w))&x)>>(uint(f)%32)) ^ base.I32_rotr(j, f)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = int32(uint32((k^base.I32_rotr(k, w))&x)>>(uint(f)%32)) ^ base.I32_rotr(k, f)
	Fn17851(m, l0, e, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	Fn15844(m, e, 64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = 16
	d = -16711936
	b = 8
	*(*int32)(unsafe.Add(a, uint32(l1))) = int32(uint32((l^base.I32_rotr(l, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(l, b)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = int32(uint32((n^base.I32_rotr(n, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(n, b)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = int32(uint32((o^base.I32_rotr(o, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(o, b)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = int32(uint32((p^base.I32_rotr(p, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(p, b)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = int32(uint32((q^base.I32_rotr(q, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(q, b)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = int32(uint32((r^base.I32_rotr(r, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(r, b)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = int32(uint32((s^base.I32_rotr(s, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(s, b)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = int32(uint32((t^base.I32_rotr(t, c))&d)>>(uint(b)%32)) ^ base.I32_rotr(t, b)
	*(*int32)(unsafe.Add(a, uint32(l2))) = 32
	y = 1
	goto b
c:
	i = h
	goto f
d:
	base.MemoryFill(m, e+h, int32(0), u)
	goto e
g:
	base.MemoryFill(m, i+e, int32(0), v)
	goto h
i:
	return 0
}
func Fn18075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, c, y, o, z, A, B, C, D, E, p, F, q, g int32
	var G, r, H, I, J, K, L, N, s, O, P, Q, f, h, d, R int32
	var i, S, t, T, e, U, j, V, W, X, k, l, Y, Z, aa, ab int32
	var ac, ad, u int32
	var n, ae, af, ag, ah, v, ai, aj int64
	_, _, _, _ = I, K, P, Y
	w = m.G0
	b = w - 128
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17066(m, x, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c != 0 {
		goto f
	}
	u = 0
g:
	m.G0 = b + 128
	return u
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l2
	if l2&1 != 0 {
		goto h
	}
	o = l2
i:
	if o != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if A == 0 {
		goto b
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	B = Fn15952(m, b+32, l5, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto j
	}
k:
	k = c
	l = 0
c:
	Y = Fn14230(m, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	m.T0[ac].(func(*base.Module, int32))(m, aa)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	u = l
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	s = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if s != 0 {
		goto m
	}
d:
	P = Fn14230(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 2
	f = b + 32
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = 8814154
	h = 0
	d = b + 8
	R = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	i = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if i == h {
		t = h
		goto n
	}
	S = Fn27955(m, i)
	a = m.M
	t = S
n:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8808780
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = af
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8870992
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	j = b + 8
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	v = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = aj
	W = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, b+32, l4)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = h
	l = W
	goto c
b:
	K = Fn14230(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	k = 0
	l = 1
	goto c
h:
	o = 0
	goto i
e:
	if g != 0 {
		goto l
	}
	goto b
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = F
p:
	g = m.T0[E].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, c, 11791, b+32, q, l0+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	r = Fn14952(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if r&-8388608 != 75497472 {
		goto e
	}
	switch r&8388607 - 101 {
	case 0, 3:
		goto q
	default:
		goto e
	}
o:
	q = 0
	goto p
q:
	I = Fn14966(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
m:
	m.T0[s].(func(*base.Module, int32, int32))(m, g, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn18950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, z, b, r, s, e, h, i, j, k, l, A, B, C, t, D int32
	var E, F, n, o, f, g, u, v, G, H, p, I, J, K, L, N int32
	var w, O, P, Q, x, R, S, T, U, V, W, q, X, Y, y, Z int32
	var aa, c int32
	d = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l0 == d {
		c = d
		goto b
	}
	r = 1
	if l1 == 0 {
		c = r
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		c = r
		goto b
	}
	e = l1
	h = 0
	i = s
	j = d
	k = d
	l = d
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	switch A - 101 {
	case 0:
		goto g
	default:
		n = h
		o = j
		f = k
		g = l
	case 11:
		goto h
	}
c:
	u = e + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		e = u
		h = n
		i = v
		j = o
		k = f
		l = g
		goto f
	}
	if g != 0 {
		goto i
	}
j:
	if f == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K != 0 {
		goto l
	}
	P = Fn15943(m, f, b+12, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if x != S+U {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = 0
	Z = Fn18951(m, l0, Y, x, y, y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	c = Z
b:
	m.G0 = b + 16
	return c
d:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8964350, t, 8614102)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = 0
	goto b
o:
	if j == 0 {
		n = h
		o = e
		f = k
		g = e
		goto c
	}
	t = 267
	goto d
e:
	n = h
	o = j
	f = k
	g = l
	goto c
h:
	C = Fn27948(m, 8549525, i+1)
	a = m.M
	if C == 0 {
		goto o
	}
	goto e
g:
	B = Fn27948(m, 8407715, i+1)
	a = m.M
	if B != 0 {
		goto e
	}
	if h == 0 {
		n = e
		o = j
		f = e
		g = l
		goto c
	}
	t = 256
	goto d
a:
	return 0
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15841(m, G, 8975754, 601)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	I = Fn15924(m, g, l0+4, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		c = p
		goto b
	}
	goto j
k:
	c = 1
	goto b
l:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8975754, 612, 8530836)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = 0
	Fn14961(m, 57, 178, 8907479, w)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = w
	goto b
m:
	c = 0
	goto b
n:
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn14960(m, 8975754, 622, 8530836)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 57, 158, q, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	c = q
	goto b
}
func Fn19126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, d, C, c, D, E, F, f, g, e, G, H, I, h, J, K int32
	var L int32
	var az, N, i, j, k, O, P, l, Q, n, R, S, T, U, V, W int64
	var X, Y, o, Z, aa, ab, ac, ad, ae, p, q, r, s, af, t, u int64
	var v, ag, ah, w, ai, x, aj, ak, al, am, an, ao, ap, aq, y, ar int64
	var as, z, at, A, B, au, av, aw, ax, ay int64
	if l2 != 0 {
		goto b
	}
c:
	return 1
b:
	a = l0 + 8
	az = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(a))) = az + base.I64_extend_i32_u(l2)
	N = *(*int64)(unsafe.Add(b, uint32(a)+32))
	i = *(*int64)(unsafe.Add(b, uint32(a)+24))
	j = *(*int64)(unsafe.Add(b, uint32(a)+16))
	k = *(*int64)(unsafe.Add(b, uint32(a)+8))
	d = *(*int32)(unsafe.Add(b, uint32(a)+40))
	if d != 0 {
		goto d
	}
	f = l1
	g = l2
	p = N
	q = k
	r = j
	s = i
e:
	e = g & 7
	G = g & -8
	H = f + G
	if G != 0 {
		goto f
	}
	av = p
	aw = q
	ax = r
	ay = s
g:
	if e == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+64, H, e)
a:
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aw
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
h:
	goto c
d:
	C = d + a + 56
	c = 8 - d
	if uint32(l2) < uint32(c) {
		goto i
	}
	if c != 0 {
		goto j
	}
k:
	O = *(*int64)(unsafe.Add(b, uint32(a)+56))
	P = O ^ N
	D = *(*int32)(unsafe.Add(b, uint32(a)+48))
	if D != 0 {
		goto l
	}
	ab = P
	ac = k
	ad = j
	ae = i
m:
	f = l1 + c
	g = l2 - c
	p = ab
	q = ac ^ O
	r = ad
	s = ae
	goto e
i:
	if l2 != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d + l2
	goto h
n:
	base.MemoryCopy(m, C, l1, l2)
	goto o
j:
	base.MemoryCopy(m, C, l1, c)
	goto k
l:
	E = D
	l = P
	Q = k
	n = j
	R = i
p:
	S = l + R
	T = Q + n
	U = T ^ base.I64_rotl(n, int64(13))
	V = S + U
	W = V ^ base.I64_rotl(U, int64(17))
	X = base.I64_rotl(l, int64(16)) ^ S
	Y = 32
	o = X + base.I64_rotl(T, Y)
	Z = base.I64_rotl(X, int64(21)) ^ o
	aa = base.I64_rotl(V, Y)
	F = E - 1
	if F != 0 {
		E = F
		l = Z
		Q = o
		n = W
		R = aa
		goto p
	}
	ab = Z
	ac = o
	ad = W
	ae = aa
	goto m
f:
	I = *(*int32)(unsafe.Add(b, uint32(a)+48))
	h = f
	af = p
	t = q
	u = r
	v = s
q:
	ag = *(*int64)(unsafe.Add(b, uint32(h)))
	ah = ag ^ af
	if I != 0 {
		goto r
	}
	z = ah
	at = t
	A = u
	B = v
s:
	au = at ^ ag
	L = h + 8
	if L != H {
		h = L
		af = z
		t = au
		u = A
		v = B
		goto q
	}
	av = z
	aw = au
	ax = A
	ay = B
	goto g
r:
	J = I
	w = ah
	ai = t
	x = u
	aj = v
t:
	ak = w + aj
	al = ai + x
	am = al ^ base.I64_rotl(x, int64(13))
	an = ak + am
	ao = an ^ base.I64_rotl(am, int64(17))
	ap = base.I64_rotl(w, int64(16)) ^ ak
	aq = 32
	y = ap + base.I64_rotl(al, aq)
	ar = base.I64_rotl(ap, int64(21)) ^ y
	as = base.I64_rotl(an, aq)
	K = J - 1
	if K != 0 {
		J = K
		w = ar
		ai = y
		x = ao
		aj = as
		goto t
	}
	z = ar
	at = y
	A = ao
	B = as
	goto s
}
func Fn19992(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, s, t, u, v, w, x, j, y, z, A, g, B, C, D, E int32
	var F, h, G, H, I, i, J, K, k, L, b, e, l, N, O, P int32
	var Q, R, d, n, S int32
	var o, p, q, r, f, T, U int64
	_ = H
	c = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < c {
		goto f
	}
	if l0 == 0 {
		d = c
		goto b
	}
	u = Fn19861(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		d = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[111]))
	if w != 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	k = m.T0[K].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if k == 0 {
		d = c
		goto b
	}
	b = k
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	l = e & 61439
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(l)
	if e&18 != 0 {
		goto h
	}
	if l&1 == 0 {
		goto e
	}
	R = e & 58861
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(R)
e:
	d = b
b:
	n = d
i:
	S = m.G0
	m.G0 = S + 32
	return n
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	x = *(*int32)(unsafe.Add(a, _consts[113]))
	j = m.T0[x].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(z) <= 39 {
		goto j
	}
k:
	o = *(*int64)(unsafe.Add(a, _consts[115]))
	if o <= 0 {
		goto c
	}
	p = base.I64_extend_i32_s(j)
	q = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	if o-p <= q {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 0
c:
	A = *(*int32)(unsafe.Add(a, _consts[112]))
	g = m.T0[A].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if g == 0 {
		d = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[118]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[116]))
	h = D + F
	*(*int32)(unsafe.Add(a, _consts[116])) = h
	G = *(*int32)(unsafe.Add(a, _consts[119]))
	if uint32(G) < uint32(h) {
		goto m
	}
n:
	H = 25702052
	I = *(*int32)(unsafe.Add(a, _consts[120]))
	i = I + 1
	*(*int32)(unsafe.Add(a, _consts[120])) = i
	J = *(*int32)(unsafe.Add(a, _consts[121]))
	if uint32(i) <= uint32(J) {
		b = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = i
	b = g
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[114])) = 40
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[117])) = 1
	r = *(*int64)(unsafe.Add(a, _consts[122]))
	if r == 0 {
		goto c
	}
	if q < r-p {
		goto c
	}
	d = c
	goto b
m:
	*(*int32)(unsafe.Add(a, _consts[119])) = h
	goto n
h:
	N = e&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(N)
	O = Fn19993(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto e
	}
	Fn19980(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	goto i
}
func Fn20143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, d, t, g, e, h, u, v, w, x, y, z, c, A, B int32
	var C, D, E, F, G, H, I, i, j, J, f, k, l, n, o, K int32
	var L, N, O, p, q, P, Q, R, S, r int32
	_, _ = D, R
	s = m.G0
	b = s - 640
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	d = Fn19882(m, 512, b+112, 8580213, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = Fn27955(m, d)
	a = m.M
	if g <= 0 {
		goto c
	}
	e = g
d:
	h = b + 112 + e
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if u != 47 {
		goto e
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(v)
b:
	z = *(*int32)(unsafe.Add(a, _consts[123]))
	c = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, d, 67108864, 420)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c < 0 {
		goto f
	}
	if 2 < uint32(c) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[124]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	Fn19851(m, 28, 8954548, b+80)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[123]))
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, 8709579, 67108864, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 <= H {
		goto b
	}
	i = -1
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 44090
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8831612
	j = 14
	Fn19851(m, j, 9005116, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[29]))
	k = *(*int32)(unsafe.Add(a, _consts[30]))
	if k == 0 {
		goto i
	}
	n = k
j:
	if uint32(f) <= 76 {
		goto k
	}
	o = 0
l:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[31]))))
	L = *(*int32)(unsafe.Add(a, uint32(n)+20))
	N = Fn27816(m, K+24457136, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8396824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = 44090
	Fn19851(m, 14, 8578844, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	r = j
m:
	m.G0 = b + 640
	return r
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if w != 47 {
		goto n
	}
o:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(y)
	goto b
a:
	return 0
e:
	if base.B2i32(e < 2) == 0 {
		e = e - 1
		goto d
	}
	goto c
n:
	x = 46
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	goto o
g:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int32)(unsafe.Add(a, _consts[125]))
	P = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P | 1
	R = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, 2, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = p
	goto m
f:
	B = *(*int32)(unsafe.Add(a, _consts[29]))
	if B == 27 {
		goto b
	}
	i = c
	goto h
i:
	l = 25709480
	*(*int32)(unsafe.Add(a, _consts[30])) = l
	n = l
	goto j
k:
	o = f
	goto l
}
func Fn20547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, E, b, F, n, G, f, H, c, d, o, g, p, q, r, s int32
	var I, J, K, h, t, u, e, v, i, w, x, y, z, L, N, O int32
	var j, A, P, Q, B, k, R, S, C, T, U, D int32
	_, _, _ = I, L, R
	l = 0
	E = m.G0
	b = E - 32
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = F | 131072
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = n
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l < G {
		goto e
	}
	D = n
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = D & -131073
	m.G0 = b + 32
	return
e:
	f = l
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(H+f*24)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o <= 0 {
		goto b
	}
	g = d + 8
	p = o
	q = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14097
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14096
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	if r != 0 {
		goto i
	}
	h = p
j:
	t = q + 1
	if t < h {
		g = g + 16
		p = h
		q = t
		goto h
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if e == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v <= 0 {
		goto a
	}
	i = e + 8
	w = v
	x = 0
k:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14097
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14096
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if y != 0 {
		goto l
	}
	j = w
m:
	A = x + 1
	if A < j {
		i = i + 16
		w = j
		x = A
		goto k
	}
a:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if P&1 == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = *(*int32)(unsafe.Add(a, uint32(Q)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 14097
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14096
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14101
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if B == k {
		goto c
	}
	R = Fn20461(m, b+4, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
c:
	C = f + 1
	T = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if C < T {
		f = C
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	D = U
	goto f
i:
	I = Fn20461(m, b+4, r)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, uint32(d)))
		h = K
		goto j
	}
d:
	return
l:
	L = Fn20461(m, b+4, y)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	j = O
	goto m
}
func Fn20595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, C, k, l, c, D, n, E, v, o, q, f, d, b, e, F int32
	var r, G, H, w, x, s, I, J, K, L, g, N, O, P, Q, t int32
	var y, R, S, T, z, A, u, p, U, V, W, X, Y, h, i, B int32
	_ = J
	j = 0
	C = m.G0
	k = C - 16
	m.G0 = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if D&128 == j {
		o = j
		goto d
	}
	if l == 0 {
		goto e
	}
	n = l
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(n)+55)))
	if E&3 == 2 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if v != 0 {
		n = v
		goto g
	}
	o = j
d:
	if l == 0 {
		goto e
	}
	q = l4
	f = l3
	d = j
	b = l
	e = -1
i:
	if l4 != 0 {
		goto j
	}
	if b == o {
		h = d
		i = e
		goto a
	}
k:
	if f == l5 {
		h = d
		i = e
		goto a
	}
	r = Fn20619(m, l0, b, l2, 0, 1, k+12, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if H&8 != 0 {
		goto l
	}
	w = 52
m:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b+w))))
	s = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if I <= s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = s + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+104))
	g = L + s*20
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = 142
o:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if O != 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	t = P + Q*20
	y = t - 19
	R = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if R != 0 {
		goto p
	}
	T = 250
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(t-4))) = b
f:
	z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if z == 0 {
		goto c
	}
	A = z ^ -1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(u)+12))
	U = *(*int32)(unsafe.Add(a, uint32(p)+64))
	V = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if U+V < 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+72))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+108))
	*(*int32)(unsafe.Add(a, uint32(X+A<<2))) = Y
c:
	h = b
	i = r
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B != 0 {
		q = q + 4
		f = f + 1
		d = h
		b = B
		e = i
		goto i
	}
e:
	m.G0 = k + 16
	return
h:
	o = n
	goto d
j:
	if b == o {
		h = d
		i = e
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if F != 0 {
		goto k
	}
	h = d
	i = e
	goto a
b:
	return
l:
	w = 50
	goto m
n:
	J = Fn20060(m, c, 142, f, r, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto o
p:
	Fn20051(m, c, t-20, b, -6)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto f
q:
	Fn20617(m, p, u, A)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn20654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, e, B, C, c, o, p, D, E, F, G, H, I, J, q, K int32
	var L, N, d, O, r, P, s, t, Q, R, j, S, T, U, V, f int32
	var W, g, u, v, h, w, X, Y, x, k, y, l, Z, aa, n, ab int32
	var ac, ad, ae, i, z, af, ag, b int32
	A = m.G0
	e = A - 16
	m.G0 = e
	B = Fn20651(m, l0, l1, l2, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		goto d
	}
	c = l1
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if o == 43 {
		goto h
	}
	q = o
i:
	if q&255 == 52 {
		goto j
	}
k:
	d = 0
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O - 158 {
	case 0:
		goto l
	default:
		b = d
	case 14:
		goto m
	}
a:
	m.G0 = e + 16
	return b
d:
	b = 1
	goto a
b:
	return 0
h:
	p = 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	E = Fn20654(m, l0, c, D, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E != 0 {
		b = p
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	H = Fn20654(m, l0, c, G, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H != 0 {
		b = p
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	q = J
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	L = Fn20664(m, l0, c, K, l3, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto d
	}
	goto k
e:
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	switch W - 2 {
	case 0:
		i = f
		goto c
	case 1:
		goto n
	default:
		b = d
		goto a
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if V == 0 {
		goto e
	}
	b = d
	goto a
m:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if P|32 != 105 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if s == 0 {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+84)))
	j = Fn20098(m, t, r, Q, R, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if j == 0 {
		b = d
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	if T&64 == 0 {
		b = d
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if U != 5 {
		b = d
		goto a
	}
	goto e
o:
	b = d
	goto a
p:
	b = d
	goto a
c:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	af = Fn20651(m, l0, z, l2, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	if af != 0 {
		c = z
		goto g
	}
	goto d
n:
	g = *(*int32)(unsafe.Add(a, uint32(f)+40))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u == 122 {
		i = f
		goto c
	}
	if u == 171 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	n = 0
	ab = Fn20569(m, g, e+12, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	if ab == 0 {
		b = n
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if ad != 0 {
		b = n
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = ae
	goto c
q:
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v&532480 == 0 {
		l = g
		goto f
	}
	h = g
	w = v
s:
	if w&524288 != 0 {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Y != 114 {
		l = h
		goto f
	}
	x = h + 12
u:
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y&532480 != 0 {
		h = k
		w = y
		goto s
	}
	l = k
f:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	if aa != 0 {
		i = f
		goto c
	}
	goto r
t:
	X = *(*int32)(unsafe.Add(a, uint32(h)+20))
	x = X + 8
	goto u
}
func Fn20967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, t, b, o, u, v, w, x, y, z, p, A, B, C, c, h int32
	var i, D, E, q, e, F, G, H, I, r, f, J, K, L, N, O int32
	var P, Q, g, R, S, T, s, j, U, d, V, W, X, Y int32
	var Z, aa, k int64
	var l float64
	_, _, _ = v, B, I
	n = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l3 != 1 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	y = Fn20040(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l4)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if h&36 != 0 {
		goto i
	}
	if h&8 != 0 {
		goto j
	}
	i = 0
	if h&18 == i {
		f = i
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		f = i
		goto d
	}
	E = m.G0
	q = 16
	e = E - q
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	I = Fn20042(m, F, e+8, G, H)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(e)+8))
	m.G0 = e + q
	k = aa
e:
	r = base.I32_wrap_i64(k)
	if r < 0 {
		goto f
	}
	f = r
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f < K {
		goto k
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 25
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if O&1 == 0 {
		goto b
	}
	Fn19995(m, l2, 8844663, -1, 1, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
g:
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	v = Fn19921(m, u, 9255235, -1, o, -1)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
h:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = Fn19921(m, A, 9255291, -1, p, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, f, b+12, b+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if g != 0 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn19995(m, l2, W, X, 1, -1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto b
i:
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	k = Z
	goto e
j:
	l = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.F64_lt(l, float64(-9.223372036854775e+18)) != 0 {
		f = 0
		goto d
	}
	if base.F64_gt(l, float64(9.223372036854775e+18)) != 0 {
		goto f
	}
	k = base.I64_trunc_sat_f64_s(l)
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = g
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if T&1 == 0 {
		goto b
	}
	switch g - 100 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if g == 516 {
		d = 9086583
		goto c
	}
	s = 8589549
	j = g & 255
	if 28 < uint32(j) {
		d = s
		goto c
	}
	if int32(1)<<(uint(j)%32)&21037060 != 0 {
		d = s
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[126])))
	d = U
c:
	Fn19995(m, l2, d, -1, 1, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
n:
	d = 8838729
	goto c
m:
	d = 8838418
	goto c
}
func Fn21066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, G, H, I, J, K, n, v, L, N, w, O, o, b, x, y int32
	var z, A, B, c, d, f, p, P, C, q, D, r, Q, s, i, j int32
	var k, t, E, R, S, F, T, e, U, V, g, W, u, X, h, Y int32
	l = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < l {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch J - 4 {
	case 0, 5:
		goto f
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if K <= 0 {
		goto a
	}
	n = l1 + 40
	v = l
g:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn21066(m, l0, L, l2, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	w = v + 1
	O = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w < O {
		n = n + 4
		v = w
		goto g
	}
a:
	Y = m.G0
	m.G0 = Y + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	b = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if b != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)))
	if R != 0 {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = 2
	T = base.I32_div_s(S+F, F)
	e = T << 3
	U = Fn19861(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		goto k
	}
l:
	if e == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
	h = 0
b:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = h
	goto a
c:
	return
h:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y <= x {
		goto n
	}
	z = 4
	A = b + z
	B = 0
	c = B
	d = B
	f = x
	p = y
o:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < P {
		goto p
	}
	t = d
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto a
	}
r:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto r
p:
	C = 2
	q = *(*int32)(unsafe.Add(a, uint32(A+f<<(uint(C)%32))))
	D = *(*int32)(unsafe.Add(a, uint32(l2+z+c<<(uint(C)%32))))
	if q == D {
		goto s
	}
	if D < q {
		goto t
	}
	s = c
	i = d
	j = f + 1
	k = p
d:
	if j < k {
		c = s
		d = i
		f = j
		p = k
		goto o
	}
	t = i
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(A+d<<2))) = q
	r = 1
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	s = c + r
	i = d + r
	j = f + r
	k = Q
	goto d
t:
	s = c + 1
	i = d
	j = f
	k = p
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	goto a
j:
	h = l
	goto b
u:
	u = 0
	X = base.B2i32(e == u)
	if X == u {
		goto v
	}
w:
	if e == u {
		h = g
		goto b
	}
	base.MemoryCopy(m, g, l2, e)
	h = g
	goto b
k:
	g = Fn19863(m, base.I64_extend_i32_u(e))
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if g != 0 {
		goto u
	}
	goto l
m:
	h = 0
	goto b
v:
	base.MemoryFill(m, g, int32(0), e)
	goto w
}
func Fn21090(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, R, i, S, e, j, o, p, T, U, V, k, W, l, q, n int32
	var r, s, c, X, f, g, t, u, h, v, w, x, y, z, A, B int32
	var C, b, D, E, F, G, H int32
	var I, J, K, Y, Z, L, d, aa, ab, ac, ad, ae, N, O, af, ag int64
	var ah, ai, aj, ak, al, P int64
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	i = l0 + R*104
	S = *(*int32)(unsafe.Add(a, uint32(i)+92))
	if S == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+112))
	if e == 0 {
		goto a
	}
	j = i + 80
	I = *(*int64)(unsafe.Add(a, uint32(j)+88))
	J = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	K = base.I64_rem_u_s(I, J)
	o = e + base.I32_wrap_i64(K)<<2 + 8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	l = p
	L = J
	d = I
c:
	aa = base.I64_div_u_s(d, L)
	q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if r == 4 {
		goto d
	}
	s = 3
e:
	if q <= 16 {
		goto f
	}
	c = int32(uint32(q-8) >> (uint(s) % 32))
g:
	ab = base.I64_rem_u_s(aa, base.I64_extend_i32_u(c))
	if d == 0 {
		goto h
	}
	f = base.I32_wrap_i64(ab)
	g = n + 8
	if r == 4 {
		goto i
	}
	C = g + f<<3
	N = *(*int64)(unsafe.Add(a, uint32(C)))
	if N == 0 {
		goto a
	}
	b = C
	D = f
	E = c + 1
	O = N
j:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	ai = int64(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	al = int64(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if d == af+(ag<<48|O<<56|ah<<40|ai<<32|aj<<24|ak<<16|al<<8) {
		goto k
	}
	F = E - 1
	if F == 0 {
		goto a
	}
	G = base.I32_rem_u_s(D+1, c)
	H = g + G<<3
	P = *(*int64)(unsafe.Add(a, uint32(H)))
	if P != 0 {
		b = H
		D = G
		E = F
		O = P
		goto j
	}
a:
	return 0
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	k = Fn21093(m, T, base.I64_extend32_s(K)+base.I64_extend_i32_u(V+65536)<<37)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	if k == 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(j)+88))
	Z = int64(*(*int32)(unsafe.Add(a, uint32(e)+4)))
	l = k
	L = Z
	d = Y
	goto c
l:
	return 0
d:
	s = 2
	goto e
f:
	c = 1
	goto g
h:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	return X
i:
	t = g + f<<2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto a
	}
	h = t
	v = f
	w = u
	x = c + 1
m:
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ac|(base.I64_extend_i32_u(w<<24)|ad<<16|ae<<8) == d {
		goto n
	}
	y = x - 1
	if y == 0 {
		goto a
	}
	z = base.I32_rem_u_s(v+1, c)
	A = g + z<<2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B != 0 {
		h = A
		v = z
		w = B
		x = y
		goto m
	}
	goto a
n:
	return 1
k:
	return 1
}
func Fn21111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, D, u, E, F, G, d, b, v, f, g, j, k, l, H, e int32
	var n, I, w, J, c, o, K, L, N, x, p, O, P, Q, R, q int32
	var y, z, S, T, U, A, V int32
	var h, r, W, X, Y, B, C, s, t, Z int64
	_ = I
	i = 0
	D = m.G0
	u = D - 16
	m.G0 = u
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if i < E {
		goto f
	}
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if A != 0 {
		goto h
	}
b:
	m.G0 = u + 16
	return
f:
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r < h {
		s = r
		t = h
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if F <= 0 {
		s = r
		t = h
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if G == 0 {
		goto i
	}
	B = h
j:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	s = C
	t = B
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[T].(func(*base.Module, int32, int64, int32, int32))(m, l0, t-s, l2, l1+28)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = Z
	goto g
i:
	d = l1 + 28
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = b * 12
	f = 1
	g = b
	j = 4
	k = i
	l = i
k:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if H != 0 {
		goto l
	}
m:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	B = Y
	goto j
l:
	e = b * l
	n = e + b
	I = base.B2i32(b <= 0)
	if b <= 0 {
		p = e
		goto d
	}
	if f < g {
		goto n
	}
	w = f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = J + k
	o = e
p:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if K == 0 {
		goto q
	}
	x = o + 1
	if x < n {
		c = c + 12
		o = x
		goto p
	}
	p = w
d:
	if p != n {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.T0[P].(func(*base.Module, int32, int32, int32, int32))(m, l0, d, b, O+e*12)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if b <= 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = R + j
	y = e
r:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	z = y + 1
	if z < n {
		q = q + 12
		y = z
		goto r
	}
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if S == 0 {
		f = b + f
		g = b + g
		j = j + v
		k = k + v
		l = l + 1
		goto k
	}
	goto m
n:
	w = g
	goto o
q:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = X
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 0
	p = o
	goto d
a:
	return
h:
	Fn21138(m, l0, A, l2, l3, l4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21394(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, e, h, u, i, v, w, x, y, z, A, j, k, B int32
	var C, D, g, E, F, l, G, H, I, J, n, K, L, N, f, o int32
	var p, q, O, P, Q, R, d, S, r, T, U, V, W, X, c, Y int32
	var Z int32
	var aa int64
	_, _ = B, O
	s = m.G0
	b = s - 32
	m.G0 = b
	Fn21644(m, l0, l1, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if e&2097152 == 0 {
		goto f
	}
g:
	if l2 != 0 {
		goto h
	}
i:
	if l0 == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if F&8 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if l != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[127]))
	if I <= 0 {
		goto b
	}
k:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	if J&4194304 != 0 {
		goto l
	}
	n = 9293022
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn21455(m, l0, 8885566, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	Fn21295(m, l0, l1, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn21295(m, l0, l1, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+444))
	if o == 0 {
		goto d
	}
	p = o - 1
	*(*int32)(unsafe.Add(a, uint32(f)+444)) = p
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if q != 0 {
		goto n
	}
o:
	Fn21933(m, l0, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d != 0 {
		goto p
	}
q:
	m.G0 = b + 32
	return
a:
	return
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if h == 0 {
		g = e
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(u)+44))
	if i == 0 {
		g = e
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2078)))
	if v&2 != 0 {
		goto r
	}
	j = i
	k = e
s:
	B = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, int32(uint32(k&524288)>>19))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	g = D
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+440)) = g | 2097152
	goto g
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+920)) = 2000
	Fn21702(m, l0, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	j = z
	k = A
	goto s
h:
	Fn21393(m, l0, l1, b+31)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if G <= 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[127]))
	if 0 < H {
		goto k
	}
	goto b
l:
	n = 9355702
	goto m
n:
	O = Fn21666(m, q, l0, l1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn21940(m, l1, 8522976)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto o
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if S&8 == 0 {
		c = d
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if r != 0 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, _consts[127]))
	if V <= 0 {
		c = d
		goto c
	}
u:
	Fn21455(m, l0, 8932343, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = X
c:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+488)))
	Z = Y | 4
	*(*uint16)(unsafe.Add(a, uint32(c)+488)) = uint16(Z)
	goto q
t:
	T = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if T <= 0 {
		c = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[127]))
	if 0 < U {
		goto u
	}
	c = d
	goto c
}
func Fn21780(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, l, z, d, g, A, B, n, C, D, E, h, o, e, p int32
	var F, G, H, i, I, q, J, K, L, j, N, O, r, P, Q, R int32
	var S, T, U, s, k, t, V, W, u, X, v, w, Y, Z, aa, f int32
	var ab, ac, x, ad, ae, af, ag, ah, c int32
	y = m.G0
	b = y - 16
	m.G0 = b
	l = 2
	if l0 == 0 {
		c = l
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		c = l
		goto b
	}
	d = l0 + 212
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	B = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = base.B2i32(uint32(B) <= uint32(A))
j:
	if n == 0 {
		goto k
	}
	P = Fn21897(m, l0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = int32(*(*int8)(unsafe.Add(a, uint32(R)+453)))
	T = Fn21327(m, l0, S)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = T
b:
	m.G0 = b + 16
	return c
c:
	ag = Fn21782(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = ag
	goto b
e:
	c = 81
	goto b
d:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	if s&96 == 32 {
		goto l
	}
	u = s
m:
	if u&352 != 96 {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if X&8 == 0 {
		goto c
	}
	v = 2
	if l0 == 0 {
		f = v
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if w == 0 {
		f = v
		goto f
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(w)+453)))
	Z = Fn21296(m, l0, Y, b+12)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	f = Z
f:
	if f != 0 {
		goto o
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if af == 1 {
		goto c
	}
	goto e
i:
	n = 1
	goto j
k:
	C = Fn21281(m, d, b+12, b+8)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto g
	}
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if uint32(o) < uint32(h) {
		goto q
	}
	e = h
r:
	p = Fn21781(m, l0, E, h, e, b+4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		c = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn21282(m, d, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto s
	}
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(i) < uint32(J) {
		goto g
	}
	K = Fn21281(m, d, b+12, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto p
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = base.B2i32(uint32(O) <= uint32(N))
v:
	if r == 0 {
		goto e
	}
	goto d
a:
	return 0
q:
	e = o
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if uint32(e) < uint32(i) {
		goto w
	}
	q = i
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = I - q
	goto t
w:
	q = e
	goto x
u:
	r = 1
	goto v
l:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	t = Fn21781(m, l0, b+8, k, k, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto b
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	u = W
	goto m
n:
	c = 0
	goto b
o:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if ab&16 == 0 {
		c = f
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if ac&8 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if x != 0 {
		goto y
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn21450(m, l0, 9218746, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto c
y:
	ad = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if ad <= 0 {
		goto c
	}
	goto h
	goto h
}
func Fn21989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, h, D, p, e, q, E, r, s, F, G, H, t, I, u int32
	var v, f, i, g, j, J, K, L, k, N, O, l, w, P, Q, n int32
	var R, S, o, x, T, U, y, V, d, W, z, X, Y, Z, aa, A int32
	var ab, B, ac, c int32
	C = m.G0
	b = C - 304
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if D&8 == 0 {
		goto c
	}
	e = h + 128
g:
	q = 43
	if l1 == 0 {
		c = q
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	if E == 0 {
		c = q
		goto a
	}
	r = b + 296
	s = l1 + 37
	F = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+34)))
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	t = b + 28 | 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+296))
	u = 254
	v = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if uint32(u) <= uint32(v) {
		goto h
	}
	f = v
i:
	if f == 0 {
		goto d
	}
	i = t
	g = I
	j = f - 1
j:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[128]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(K)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L == 0 {
		goto d
	}
	k = 1
	if j != 0 {
		i = i + k
		g = g + k
		j = j - k
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	N = Fn21616(m, f+t, 7, 8431160, b+16)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	l = N + f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if w == 0 {
		n = l
		goto e
	}
	if e != w+128 {
		n = l
		goto e
	}
	Fn21431(m, l0, 3)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+292))
	n = Q
e:
	R = Fn21482(m, e, b+28, n, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if y == 0 {
		goto f
	}
	if e != y+128 {
		goto f
	}
	Fn21433(m, l0, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
f:
	d = 0
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if W&8 == d {
		c = d
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if z != 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, _consts[129]))
	if Z <= 0 {
		c = d
		goto a
	}
m:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+35)))
	if uint32(A) <= 7 {
		goto n
	}
	B = 9137611
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn21458(m, l0, 8559942, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	c = d
a:
	m.G0 = b + 304
	return c
p:
	c = 2
	goto a
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto p
	}
	e = p + 164
	goto g
h:
	f = u
	goto i
b:
	return 0
k:
	o = 27
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x == 0 {
		c = o
		goto a
	}
	if e != x+128 {
		c = o
		goto a
	}
	Fn21433(m, l0, 3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	c = o
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if X <= 0 {
		c = d
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[129]))
	if 0 < Y {
		goto m
	}
	c = d
	goto a
n:
	ab = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[130])))
	B = ab
	goto o
}
func Fn22209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, l, n, C, o, D, E, h, i, F, c, e, G, p, q int32
	var H, r, I, J, K, L, N, f, g, s, t, u, O, j, P, v int32
	var k, w, x, y, z, Q, R, S, T, d, U, V, W, X, A, Y int32
	var Z int32
	_, _ = L, V
	B = m.G0
	b = B - 1536
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if l&2 != 0 {
		goto e
	}
	if l&4 != 0 {
		d = 8874738
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if n&2 == 0 {
		goto f
	}
	C = base.I32_rem_u_s(l2, int32(3))
	o = 8891348
	if 768 < uint32(l2) {
		d = o
		goto b
	}
	if C != 0 {
		d = o
		goto b
	}
	if n != 3 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+440)))
	h = int32(1) << (uint(E) % 32)
h:
	i = 3
	F = base.I32_div_u_s(l2&65535, i)
	if uint32(h*i) < uint32(l2) {
		goto i
	}
	c = F
j:
	e = c * 3
	Fn22187(m, l0, b+768, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	q = 768
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if H&32 != 0 {
		goto k
	}
	r = base.B2i32(p&2048 == 0)
l:
	if r == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	J = Fn13275(m, I, b+768, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = J
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	L = Fn22194(m, l0, l2-e, base.B2i32(K != 3))
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = 0
	if c != 1 {
		goto m
	}
	w = f
	x = f
n:
	y = b + x*3
	z = b + 768 + w
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32(z+1))))
	*(*uint16)(unsafe.Add(a, uint32(y)+1)) = uint16(R)
d:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = S | 2
	Fn22237(m, l0, l1, b, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	A = i
o:
	m.G0 = b + 1536
	return A
p:
	Fn22193(m, l0, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn22171(m, l0, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+439)))
	if U == 3 {
		goto p
	}
	V = Fn22194(m, l0, l2, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn22175(m, l0, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = 0
	goto o
e:
	d = 8793235
	goto b
f:
	d = 9093946
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if D&67108896 != 0 {
		d = 8874738
		goto b
	}
	h = 256
	goto h
i:
	c = h
	goto j
a:
	return 0
k:
	r = base.B2i32(p&q != q)
	goto l
m:
	g = f
	s = f
q:
	t = g + b
	u = b + 768 + g
	O = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(O)
	j = 2
	P = *(*int32)(unsafe.Add(a, uint32(u+j)))
	*(*int32)(unsafe.Add(a, uint32(t+j))) = P
	v = g + 6
	k = s + j
	if c&-2 != k {
		g = v
		s = k
		goto q
	}
	if c&1 == 0 {
		goto d
	}
	w = v
	x = k
	goto n
}
func Fn22337(m *base.Module, l0 int32) {
	a := m.M
	var N, b, c, A, j, f, p, B, q, g, r, O, C, D, s, t int32
	var e, k, P, u, E, F, l, G, H, h, i, v, w, d, I, x int32
	var Q, R, S, T, U, y, z, J, K, V, W, n, o, L int32
	var X, Y, Z, aa int64
	N = m.G0
	b = N - 528
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	X = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	f = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 511 < uint32(f) {
		goto c
	}
	p = b + 16
d:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if 24 < q {
		goto e
	}
	g = p
	r = 40 - q
f:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(O)
	C = int32(uint32(B) >> (uint(r-16) % 32))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(C)
	D = 255
	if C&D == D {
		goto g
	}
	s = g + 1
h:
	t = r - 8
	if 15 < t {
		g = s
		r = t
		goto f
	}
	e = s
	k = t - 8
i:
	if k != 0 {
		goto j
	}
	l = e
k:
	G = c + 28
	if uint32(f) <= 511 {
		goto l
	}
	n = f + j - l
	o = l
a:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(L))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	Z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(G))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = aa
	m.G0 = b + 528
	return
c:
	p = j
	goto d
e:
	e = p
	k = 32 - q
	goto i
g:
	s = g + 2
	goto h
j:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(P)
	u = 255
	E = int32(int64(B<<(uint(8-k)%32)) | int64(int32(uint32(u)>>(uint(k)%32))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(E)
	if E&u == u {
		goto m
	}
	F = e + 1
n:
	l = F
	goto k
m:
	F = e + 2
	goto n
o:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 24
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	m.T0[V].(func(*base.Module, int32))(m, l0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	n = 0
	o = I
	goto a
l:
	H = l - (b + 16)
	if H == 0 {
		n = f
		o = j
		goto a
	}
	h = H
	i = f
	v = j
	w = b + 16
p:
	if uint32(h) < uint32(i) {
		goto q
	}
	d = i
r:
	if d != 0 {
		goto s
	}
t:
	I = d + v
	if uint32(h) < uint32(i) {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = *(*int32)(unsafe.Add(a, uint32(x)+12))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if R == 0 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	U = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = T
	z = U
v:
	J = h - d
	if J != 0 {
		h = J
		i = z
		v = y
		w = d + w
		goto p
	}
	n = z
	o = y
	goto a
q:
	d = h
	goto r
s:
	base.MemoryCopy(m, v, w, d)
	goto t
u:
	y = I
	z = i - d
	goto v
b:
	return
}
func Fn22416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, y, b, z, A, B, C, D, E, F, G, d, g, H, h int32
	var i, I, J, K, j, L, k, e, l, c, n, N, O, o, P, p int32
	var Q, q, R, r, s, S, T, U, V, t, W, X, u, v, Y, w int32
	var Z int32
	var aa, ab int64
	f = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < f {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn22422(m, b, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if 0 < G {
		goto d
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(X))) = ab
	u = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if u != 0 {
		goto f
	}
g:
	Z = m.G0
	m.G0 = Z + 32
	return 1
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	d = 0
	g = f
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0+d+276)))
	h = H << 2
	i = b + 52 + h
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	K = int32(*(*int16)(unsafe.Add(a, uint32(J))))
	j = K >> (uint(B) % 32)
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	L = *(*int32)(unsafe.Add(a, uint32(h+(l0+248))))
	k = j - I
	e = k >> 31
	l = k ^ e - e
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))))
	if A+3 < c {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(L)+20))
	P = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if P != 0 {
		goto k
	}
	r = 2
	s = *(*int32)(unsafe.Add(a, uint32(b+92+o<<(uint(r)%32))))
	S = *(*int32)(unsafe.Add(a, uint32(s+c<<(uint(r)%32))))
	T = int32(*(*int8)(unsafe.Add(a, uint32(c+s)+1024)))
	Fn22423(m, b, S, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
l:
	if c != 0 {
		goto m
	}
n:
	t = g + 1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if t < W {
		d = d + 4
		g = t
		goto h
	}
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 6
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[N].(func(*base.Module, int32))(m, l0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto j
k:
	p = 2
	Q = *(*int32)(unsafe.Add(a, uint32(b+108+o<<(uint(p)%32))))
	q = Q + c<<(uint(p)%32)
	R = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = R + 1
	goto l
m:
	Fn22423(m, b, e^l, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto n
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if v != 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = (Y + 1) & 7
	w = u
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w - 1
	goto g
o:
	w = v
	goto p
}
func Fn22602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, W, p, X, q, Y, r, s, b, c, t, u, v, w, x, y int32
	var d, e, j, k, z, Z, f, A, aa, ab, B, ac, C, l, ad, ae int32
	var D, af, ag, E, ah, g, n, ai, h, F, aj, G, H, ak, al, am int32
	var I, J, K, L, N, O, P, Q, R, o, an, S, T, ao, ap, U int32
	var aq, ar, V, as, at, au, av, aw int32
	i = l2 << 2
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i+W)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(X+i)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(Y+i)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	u = *(*int32)(unsafe.Add(a, uint32(c)+48))
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = int32(uint32(x) >> 1)
	if y != 0 {
		d = r
		e = s
		j = p
		k = q
		z = y
		for {
			Z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
			f = 2
			A = Z << (uint(f) % 32)
			aa = *(*int32)(unsafe.Add(a, uint32(u+A)))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			B = ab << (uint(f) % 32)
			ac = *(*int32)(unsafe.Add(a, uint32(t+B)))
			C = b + (aa+ac)>>16
			l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			ad = int32(*(*uint8)(unsafe.Add(a, uint32(C+l))))
			ae = *(*int32)(unsafe.Add(a, uint32(B+v)))
			D = b + ae
			af = int32(*(*uint8)(unsafe.Add(a, uint32(D+l))))
			ag = *(*int32)(unsafe.Add(a, uint32(A+w)))
			E = b + ag
			ah = int32(*(*uint8)(unsafe.Add(a, uint32(E+l))))
			g = 1
			n = int32(*(*uint8)(unsafe.Add(a, uint32(d+g))))
			ai = int32(*(*uint8)(unsafe.Add(a, uint32(C+n))))
			h = 3
			F = 2016
			aj = int32(*(*uint8)(unsafe.Add(a, uint32(n+E))))
			G = 8
			H = 63488
			ak = int32(*(*uint8)(unsafe.Add(a, uint32(n+D))))
			al = ai<<(uint(h)%32)&F | aj<<(uint(G)%32)&H | int32(uint32(ak)>>(uint(h)%32))
			*(*uint16)(unsafe.Add(a, uint32(e+f))) = uint16(al)
			am = ad<<(uint(h)%32)&F | ah<<(uint(G)%32)&H | int32(uint32(af)>>(uint(h)%32))
			*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(am)
			I = d + f
			J = e + 4
			K = j + g
			L = k + g
			N = z - g
			if N != 0 {
				d = I
				e = J
				j = K
				k = L
				z = N
				continue
			}
			break
			break
		}
		O = I
		P = J
		Q = K
		R = L
	} else {
		O = r
		P = s
		Q = p
		R = q
	}
	if x&1 != 0 {
		o = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
		an = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		S = 2
		T = an << (uint(S) % 32)
		ao = *(*int32)(unsafe.Add(a, uint32(u+T)))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
		U = ap << (uint(S) % 32)
		aq = *(*int32)(unsafe.Add(a, uint32(t+U)))
		ar = int32(*(*uint8)(unsafe.Add(a, uint32(o+(b+(ao+aq)>>16)))))
		V = 3
		as = *(*int32)(unsafe.Add(a, uint32(T+w)))
		at = int32(*(*uint8)(unsafe.Add(a, uint32(b+as+o))))
		au = *(*int32)(unsafe.Add(a, uint32(U+v)))
		av = int32(*(*uint8)(unsafe.Add(a, uint32(b+au+o))))
		aw = ar<<(uint(V)%32)&2016 | at<<8&63488 | int32(uint32(av)>>(uint(V)%32))
		*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(aw)
	} else {
	}
	return
}
func Fn22632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, J, c, K, b, r, L, N, h, O, P, Q, R, S, T, i int32
	var s, t, U, j, V, d, k, u, v, w, x, W, l, e, y, n int32
	var z, X, Y, Z, aa, A, f, B, o, ab, ac, C, ad, ae, af, ag int32
	var ah, D, p, E, F, G, H, I, ai, g int32
	q = 0
	J = m.G0
	c = J - 32
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if r == q {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if L != 0 {
		d = r
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	O = *(*int32)(unsafe.Add(a, uint32(h)+24))
	P = base.I32_div_s(N, int32(8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = O + P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	if R == 0 {
		g = q
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if 0 < T {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	V = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if V != 0 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	d = j
a:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if 0 < W {
		goto g
	}
	D = w
	p = k
	E = d
	F = u
	G = x
	H = v
h:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	I = 1
	if E == 0 {
		g = I
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ai - 1
	g = I
b:
	m.G0 = c + 32
	return g
d:
	d = 0
	goto a
c:
	return 0
e:
	i = b + 32
	s = 0
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	t = s + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if t < U {
		i = i + 4
		s = t
		goto i
	}
	goto f
g:
	l = l1
	e = w
	y = 0
	n = x
j:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if e <= 0 {
		goto k
	}
	A = e
	f = n
l:
	B = 1
	o = A - B
	if int32(uint32(f)>>(uint(o)%32))&B != 0 {
		goto m
	}
n:
	C = y + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if C < ad {
		l = l + 4
		e = o
		y = C
		n = f
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = o
	p = ah
	E = ae
	F = ag
	G = f
	H = af
	goto h
k:
	X = Fn22553(m, c+12, n, e, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X != 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
		aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
		A = aa
		f = Z
		goto l
	}
	g = 0
	goto b
m:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	ac = int32(int64(ab) | int64(int32(1)<<(uint(K)%32)))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(ac)
	goto n
}
func Fn23034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aJ, b, aK, aL, aM, h, aa, aN, ab, i, ac, G, aO, aP, v, aQ int32
	var ad, H, aR, aS, j, w, ae, I, af, aT, ag, aU, aV, ah, ai, aj int32
	var ak, J, aW, aX, aY, aZ, a0, a1, k, al, a2, am, l, an, K, a3 int32
	var a4, x, a5, ao, L, a6, a7, n, y, ap, N, aq, a8, ar, a9, ba int32
	var as, at, au, d, av, O, bb, bc, bd, o, z, be, P, bf, bg, bh int32
	var bi, bj, c, e, bk, A, bl, bm, bn, bo, bp, g, B, aw, bq, br int32
	var bs, bt, bu, p, Q, bv, ax, q, ay, R, bw, bx, C, by, S, bz int32
	var bA, r, D, az, T, aA, bB, aB, bC, bD, aC, U, s, f, V, bE int32
	var aD, t, aE, W, bF, bG, E, bH, X, bI, bJ, u, F, aF, Y, aG int32
	var bK, aH, bL, bM, aI, Z int32
	_, _ = br, bt
	aJ = m.G0
	b = aJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+44))
	m.T0[aL].(func(*base.Module, int32, int32, int32))(m, b+92, l2, l4)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	h = b + 92
	aa = 0
	aN = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if aN <= aa {
		ai = aa
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab != 0 {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ad = 0
	H = *(*int32)(unsafe.Add(a, uint32(aQ+ad)))
	if ad <= H {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = v
	w = aS + H&2147483647
b:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = w
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ae != 0 {
		goto r
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+0)))
	ah = aV
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = ah
	ai = 1
o:
	if ai != 0 {
		goto t
	}
u:
	m.G0 = b + 128
	return
a:
	return
p:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+20))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(ab+0))))
	if !(G < ac) {
		aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		w = aP + G - ac
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	w = aO + G
	goto b
q:
	aR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = v
	w = aR + H
	goto b
r:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ae+0))))
	af = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if af <= I {
		goto v
	}
	ag = I
w:
	ah = ag | 1610612736
	goto s
v:
	aT = *(*int32)(unsafe.Add(a, uint32(j)+28))
	ag = aT + (I - af)
	goto w
t:
	aj = 0
x:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+116))
	J = Fn27948(m, ak, 23891765)
	a = m.M
	if J == 0 {
		goto y
	}
	aX = Fn27948(m, ak, 23891780)
	a = m.M
	if aX != 0 {
		goto g
	}
	aY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(aY)
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+44))
	m.T0[a0].(func(*base.Module, int32, int32, int32))(m, b+68, l2, l4)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	k = b + 68
	al = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if a2 <= al {
		at = al
		goto A
	}
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	if am != 0 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ao = 0
	L = *(*int32)(unsafe.Add(a, uint32(a5+ao)))
	if ao <= L {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	n = x
	y = a7 + L&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = y
	ap = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ap != 0 {
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+0)))
	as = ba
E:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = as
	at = 1
A:
	if at == 0 {
		goto g
	}
	if J != 0 {
		goto F
	}
	au = 2040
G:
	d = 1
H:
	av = 0
	O = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bb = Fn27948(m, O, 23891794)
	a = m.M
	if bb == av {
		o = av
		goto h
	}
	bc = Fn27948(m, O, 23891808)
	a = m.M
	if bc == 0 {
		o = 1
		goto h
	}
	bd = Fn27948(m, O, 23891825)
	a = m.M
	if bd != 0 {
		goto i
	}
	o = 2
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < be {
		P = z + 1860
		goto j
	}
	if J == 0 {
		P = z + o<<6 + 2040
		goto j
	}
	P = z + o<<6 + 2232
j:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(P)+4)))
	if 31 < uint32(bf) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+16))
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+124, l4)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bi
	c = b + 4
	e = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bk = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bk)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	A = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if A == 0 {
		goto I
	}
	if e < -1 {
		goto d
	}
	if 0&base.B2i32(e == -1) != 0 {
		goto d
	}
	if e == -1 {
		goto J
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(A+e<<1))))
	if bm != 0 {
		goto d
	}
	g = e
	B = 8
k:
	if g <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	aw = B | -32
L:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 1
l:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = Fn26653(m, z+au+o<<6, c)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = Fn26647(m, c)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
i:
	p = b + 68
	Q = 0
	if d < Q {
		U = Q
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if bv <= d {
		U = Q
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if ax != 0 {
		goto M
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = *(*int32)(unsafe.Add(a, uint32(by+d<<2)))
	if 0 <= S {
		goto N
	}
	bA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	r = C
	D = bA + S&2147483647
e:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = D
	az = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if az != 0 {
		goto O
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+d<<2)))
	aC = bD
P:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aC
	U = 1
m:
	if U != 0 {
		d = d + 1
		goto H
	}
g:
	s = b + 92
	f = aj + 1
	V = 0
	if f < V {
		Z = V
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if bE <= f {
		Z = V
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if aD != 0 {
		goto Q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bH+f<<2)))
	if 0 <= X {
		goto R
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = E
	F = bJ + X&2147483647
f:
	*(*int32)(unsafe.Add(a, uint32(b+116))) = F
	aF = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aF != 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+f<<2)))
	aI = bM
T:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = aI
	Z = 1
n:
	if Z != 0 {
		aj = f
		goto x
	}
	goto u
y:
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aW)
	goto z
B:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l)+20))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(am+0))))
	if !(K < an) {
		a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
		n = l
		y = a4 + K - an
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = l
	y = a3 + K
	goto c
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	n = x
	y = a6 + L
	goto c
D:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(ap+0))))
	aq = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if aq <= N {
		goto U
	}
	ar = N
V:
	as = ar | 1610612736
	goto E
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ar = a8 + (N - aq)
	goto V
F:
	au = 2232
	goto G
I:
	bl = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bl)
	goto l
J:
	if e != -1 {
		g = e
		B = 8
		goto k
	}
	bo = Fn26892(m, A)
	a = m.M
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	g = bo
	B = bp
	goto k
d:
	bn = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bn)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto l
K:
	aw = B&31 | g<<5
	goto L
M:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+20))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(ax+d<<1))))
	if !(R < ay) {
		bx = *(*int32)(unsafe.Add(a, uint32(q)+12))
		r = q
		D = bx + R - ay
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = q
	D = bw + R
	goto e
N:
	bz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	r = C
	D = bz + S
	goto e
O:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(az+d<<1))))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aA <= T {
		goto W
	}
	aB = T
X:
	aC = aB | 1610612736
	goto P
W:
	bB = *(*int32)(unsafe.Add(a, uint32(r)+28))
	aB = bB + (T - aA)
	goto X
Q:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(t)+20))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aD+f<<1))))
	if !(W < aE) {
		bG = *(*int32)(unsafe.Add(a, uint32(t)+12))
		u = t
		F = bG + W - aE
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = t
	F = bF + W
	goto f
R:
	bI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	u = E
	F = bI + X
	goto f
S:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(aF+f<<1))))
	aG = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if aG <= Y {
		goto Y
	}
	aH = Y
Z:
	aI = aH | 1610612736
	goto T
Y:
	bK = *(*int32)(unsafe.Add(a, uint32(u)+28))
	aH = bK + (Y - aG)
	goto Z
}
func Fn23565(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, q, r, d, s, t, J, K, u, L, N, i, v, w, x, j int64
	var k, y, z, O, A, B, l int64
	var c, b, e, n, P, Q, C, R, g, D, o, S, E, F, T, U int32
	var G, h, V, W, H, I, p, X int32
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b <= 16 {
		goto e
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if Q == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b <= g {
		goto a
	}
	D = b << 1
	o = Fn25405(m, D)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto g
	}
h:
	F = b - g
	if F != 0 {
		goto i
	}
j:
	Fn25407(m, E)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
a:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(U)
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G <= 0 {
		p = G
		goto c
	}
	h = 0
k:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+c+9))))
	*(*uint8)(unsafe.Add(a, uint32(V+h))) = uint8(W)
	H = h + 1
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if H < I {
		h = H
		goto k
	}
	p = I
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = p
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = X
	return
e:
	if b <= 0 {
		goto l
	}
	q = base.I64_extend_i32_u(b)
	r = q & 3
	if 4 <= uint32(b) {
		goto m
	}
	x = f
	j = f
n:
	n = base.I32_wrap_i64(j) + c + 9
	k = j << 2
	y = x
	z = r
o:
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = O<<(uint(k)%64) | y
	B = z - 1
	if B != 0 {
		n = n + 1
		k = k + 4
		y = A
		z = B
		goto o
	}
	l = A
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = l
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	p = P
	goto c
l:
	l = f
	goto d
m:
	e = c + 12
	d = 0
	s = f
	t = f
p:
	J = int64(*(*uint8)(unsafe.Add(a, uint32(e-3))))
	K = int64(*(*uint8)(unsafe.Add(a, uint32(e-2))))
	u = 4
	L = int64(*(*uint8)(unsafe.Add(a, uint32(e-1))))
	N = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = J<<(uint(d)%64) | s | K<<(uint(d+u)%64) | L<<(uint(d+8)%64) | N<<(uint(d+12)%64)
	v = t + u
	w = d + 16
	if q<<2&8589934576 != w {
		e = e + 4
		d = w
		s = i
		t = v
		goto p
	}
	if r == 0 {
		l = i
		goto d
	}
	x = i
	j = v
	goto n
f:
	C = Fn25405(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = C
	if b == 0 {
		goto a
	}
	base.MemoryFill(m, C, int32(0), b)
	goto a
b:
	return
g:
	base.MemoryCopy(m, o, E, g)
	goto h
i:
	base.MemoryFill(m, g+o, int32(0), F)
	goto j
}
func Fn24584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, w, h, x, y, l, z, A, n, B, b, C, c, d, e, o int32
	var j, i, p, D, q, E, F, r, G, H, I, J, K, L, s, N int32
	var k, t, O, u, P, f, Q, R, v int32
	_, _, _ = H, K, Q
	g = 0
	w = m.G0
	h = w - 128
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x <= g {
		goto d
	}
	v = g
e:
	m.G0 = h + 128
	return v
d:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = Fn26638(m, h - -64, y, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	n = Fn26376(m, A, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	b = Fn25405(m, 644)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	f = g
b:
	Q = Fn26647(m, l)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		v = f
		goto e
	}
a:
	return 0
g:
	if o <= 0 {
		f = e
		goto b
	}
	k = e
	t = 0
h:
	Fn26629(m, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = t + 1
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if u < P {
		k = k - -64
		t = u
		goto h
	}
	f = e
	goto b
f:
	c = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+584)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+520)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+456)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+392)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+328)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+200)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+72)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	d = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = b + 4
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == 0 {
		goto g
	}
	if o <= 0 {
		f = e
		goto b
	}
	j = 23936672
	i = e
	p = g
i:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	q = Fn26638(m, h, D, -1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	r = Fn26376(m, F, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if r != 0 {
		goto j
	}
	Fn26629(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = Fn26647(m, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = p + 1
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < N {
		j = j + 4
		i = i - -64
		p = s
		goto i
	}
	f = e
	goto b
j:
	H = Fn26654(m, i, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn24753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, w, x, y, z, d, A, i, j, e, B, k, C, D, l int32
	var E, n, f, F, G, H, I, J, o, K, L, N, O, P, g, Q int32
	var p, h, R, S, c, T, U, V, q, W, X, Y, Z, aa, ab, r int32
	var ac, s, t, ad, ae, af, ag, ah int32
	var u int64
	_ = ad
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	w = *(*int32)(unsafe.Add(a, _consts[132]))
	if w == 2 {
		goto b
	}
	x = Fn26496(m, 25704952)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	Fn24923(m, 15, 16935)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = Fn25405(m, 32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23939836
	*(*int32)(unsafe.Add(a, _consts[133])) = d
	e = Fn24710(m, b+12)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < k {
		g = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	l = m.T0[D].(func(*base.Module, int32, int32) int32)(m, e, b+12)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if l != 0 {
		goto f
	}
g:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32))(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = P
c:
	*(*int32)(unsafe.Add(a, _consts[134])) = g
	Fn26497(m, 25704952)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn26629(m, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S <= 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
j:
	m.G0 = b + 16
	return l2
b:
	p = *(*int32)(unsafe.Add(a, _consts[134]))
	if p <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto d
a:
	return 0
e:
	i = 7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, _consts[133])) = 0
	g = i
	goto c
f:
	n = l
k:
	f = Fn24714(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if f != 0 {
		goto l
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	o = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o != 0 {
		n = o
		goto k
	}
	goto g
l:
	G = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn24817(m, G, f, f, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto m
n:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aa&1 != 0 {
		goto o
	}
p:
	r = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if s < r {
		goto q
	}
	t = s >> 5
r:
	ad = Fn26644(m, l2, r, t, Z, 0, -1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	m.T0[ag].(func(*base.Module, int32))(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q + h
	goto j
h:
	c = Fn25405(m, 12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
t:
	U = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn24820(m, U, l0, h, c, b+12)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < q {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto i
s:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23939176
	goto t
o:
	ab = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(ab)
	goto p
q:
	t = ac
	goto r
}
func Fn25263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, h, r, c, s, i, t, u, v, w, x, g, y, z, k int32
	var f, A, j, B, C, D, E, F, d, G, l, n, H, I, J, K int32
	var L, e, N, o, p, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, aa, ab, ac, ad, ae int32
	_, _, _, _, _, _, _, _, _ = H, J, O, Q, T, V, Y, aa, ac
	q = m.G0
	b = q - 336
	m.G0 = b
	h = Fn25405(m, 220)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if h != 0 {
		goto e
	}
f:
	m.G0 = b + 336
	return h
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = 23946578
	c = b + 272
	s = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	i = *(*int32)(unsafe.Add(a, uint32(b+268)))
	if i == 0 {
		goto g
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(i+4))))
	if u != 0 {
		goto h
	}
	w = 72
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 3
b:
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+208)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 24307284
	g = Fn25405(m, 220)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
j:
	e = Fn25293(m, h, l0, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+144)) = uint16(o)
	p = 24307284
	*(*int32)(unsafe.Add(a, uint32(e)+140)) = p
	*(*uint16)(unsafe.Add(a, uint32(e)+80)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(e))) = 23946460
	O = Fn26653(m, e+76, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn26653(m, e+140, b+204)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+216)) = g
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+212)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(e)+204)) = 17179869200
	if g != 0 {
		goto k
	}
c:
	aa = Fn26647(m, b+204)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn26647(m, c)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	goto f
g:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	goto b
h:
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(v)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto b
i:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+144)) = uint16(z)
	k = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 23946584
	f = b + 76
	A = 8
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	j = *(*int32)(unsafe.Add(a, uint32(b+72)))
	if j == 0 {
		goto l
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if C != 0 {
		goto m
	}
	E = 72
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 3
d:
	F = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	d = Fn25293(m, g, b+140, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+144)) = uint16(l)
	n = 24307284
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+80)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 23946460
	H = Fn26653(m, d+76, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn26653(m, d+140, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+216)) = 0
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+212)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(d)+204)) = 34359738384
	goto j
l:
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(B)
	goto d
m:
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(D)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto d
k:
	T = Fn26647(m, b+8)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn26647(m, b+76)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	Y = Fn26647(m, b+140)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn25681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, al, p, am, L, N, an, b, q, ao, ap, aq, O, P, ar, as int32
	var C, at, au, Q, g, av, aw, ax, ay, az, aA, aB, w, r, aC, D int32
	var aD, h, aE, aF, R, i, aG, aH, j, aI, aJ, aK, aL, aM, aN, x int32
	var aO, d, S, T, aP, aQ, aR, aS, U, V, W, X, Y, aT, s, E int32
	var y, F, G, H, c, aU, aV, Z, k, aW, aX, aY, aZ, a0, a1, a2 int32
	var z, t, a3, I, a4, l, a5, a6, aa, n, a7, a8, o, a9, ba, bb int32
	var bc, bd, be, A, bf, e, ab, ac, bg, bh, bi, bj, ad, ae, af, ag int32
	var ah, bk, u, J, v, bl, bm, bn, ai, bo, K, aj, ak, bp, f, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	B = 0
	al = m.G0
	p = al - 16
	m.G0 = p
	am = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = 1
	N = Fn26320(m, am, B, L, L, B, p+12)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if 0 <= N {
		goto p
	}
q:
	f = 44032
r:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[br].(func(*base.Module, int32, int32))(m, bq, f)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bu].(func(*base.Module, int32, int32))(m, bt, f+1)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if 55175 < uint32(f) {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bx].(func(*base.Module, int32, int32))(m, bw, f+28)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bA].(func(*base.Module, int32, int32))(m, bz, f+29)
	a = m.M
	bB = m.ExcPending
	if bB == 0 {
		f = f + 56
		goto r
	}
a:
	return
p:
	b = B
	q = N
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[ap].(func(*base.Module, int32, int32))(m, ao, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if b == q {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	P = O & 65535
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(P) < uint32(ar) {
		goto b
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(as) <= uint32(P) {
		goto b
	}
	if uint32(O&6) < 3 {
		goto b
	}
	C = 0
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if b < at {
		y = C
		goto g
	}
	if uint32(b) <= 65535 {
		goto t
	}
u:
	if b&-1024 != 55296 {
		goto v
	}
	D = 1
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(D) < uint32(aD) {
		d = D
		goto e
	}
	h = D
w:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(aE) <= uint32(h) {
		s = 0
		goto c
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(aF) <= uint32(h) {
		d = h
		goto e
	}
	R = h & 6
	if 3 <= uint32(R) {
		goto x
	}
	E = int32(uint32(R) >> 1)
n:
	y = E
g:
	if q <= b {
		goto b
	}
	F = b
	G = y
y:
	H = 0
	c = F + 1
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if c < aU {
		v = H
		goto h
	}
	if F <= 65534 {
		goto z
	}
A:
	if c&-1024 != 55296 {
		goto B
	}
	I = 1
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(I) < uint32(a4) {
		e = I
		goto f
	}
	l = I
C:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+30)))
	if uint32(a5) <= uint32(l) {
		u = 0
		goto d
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(a6) <= uint32(l) {
		e = l
		goto f
	}
	aa = l & 6
	if 3 <= uint32(aa) {
		goto D
	}
	J = int32(uint32(aa) >> 1)
o:
	v = J
h:
	if G&65535 != v {
		goto E
	}
	ai = G
F:
	if c != q {
		F = c
		G = ai
		goto y
	}
b:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = 1
	aj = q + K
	ak = Fn26320(m, bo, aj, K, K, 0, p+12)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	if 0 <= ak {
		b = aj
		q = ak
		goto s
	}
	goto q
t:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(b)>>8)))))
	if Q == 0 {
		y = C
		goto g
	}
	if int32(1)<<(uint(int32(uint32(b)>>5)&7)%32)&Q == 0 {
		y = C
		goto g
	}
	goto u
c:
	E = s
	goto n
e:
	S = 0
	T = d & 65535
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(T) <= uint32(aP) {
		s = S
		goto c
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if T == aQ|1 {
		s = S
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(d&65535) < uint32(U) {
		goto G
	}
	V = aS + (d - U)
H:
	W = aR + V&65534
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	Y = int32(uint32(X) >> 8)
	if X&128 == 0 {
		s = Y
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(W-1))))
	s = aT<<8 | Y
	goto c
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(b) <= 65535 {
		goto I
	}
	if uint32(b) <= 1114111 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = aB - 1
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(av+w<<1))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(r) < uint32(aC) {
		d = r
		goto e
	}
	if uint32(r) < 64512 {
		h = r
		goto w
	}
	E = int32(uint32(r)>>1) & 255 * 257
	goto n
I:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(aw+int32(uint32(b)>>5)&134217726))))
	w = ax + b&63
	goto i
J:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if !(ay <= b) {
		aA = Fn26316(m, g, b)
		a = m.M
		w = aA
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = az - 2
	goto i
x:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	j = b + int32(uint32(h)>>3) - aH
	if uint32(j) <= 65535 {
		goto K
	}
	if uint32(j) <= 1114111 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	x = aN - 1
j:
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aG+x<<1))))
	d = aO
	goto e
K:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aI+int32(uint32(j)>>5)&134217726))))
	x = aJ + j&63
	goto j
L:
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if !(aK <= j) {
		aM = Fn26316(m, i, j)
		a = m.M
		x = aM
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)+12))
	x = aL - 2
	goto j
G:
	V = d
	goto H
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(c)>>8)))))
	if Z == 0 {
		v = H
		goto h
	}
	if int32(1)<<(uint(int32(uint32(c)>>5)&7)%32)&Z == 0 {
		v = H
		goto h
	}
	goto A
d:
	J = u
	goto o
f:
	ab = 0
	ac = e & 65535
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+10)))
	if uint32(ac) <= uint32(bg) {
		u = ab
		goto d
	}
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if ac == bh|1 {
		u = ab
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	if uint32(e&65535) < uint32(ad) {
		goto M
	}
	ae = bj + (e - ad)
N:
	af = bi + ae&65534
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	ah = int32(uint32(ag) >> 8)
	if ag&128 == 0 {
		u = ah
		goto d
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(af-1))))
	u = bk<<8 | ah
	goto d
B:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(c) <= 65535 {
		goto O
	}
	if uint32(c) <= 1114111 {
		goto P
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = a2 - 1
k:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(aW+z<<1))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+22)))
	if uint32(t) < uint32(a3) {
		e = t
		goto f
	}
	if uint32(t) < 64512 {
		l = t
		goto C
	}
	J = int32(uint32(t)>>1) & 255 * 257
	goto o
O:
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(aX+int32(uint32(c)>>5)&134217726))))
	z = aY + c&63
	goto k
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if !(aZ <= c) {
		a1 = Fn26316(m, k, c)
		a = m.M
		z = a1
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = a0 - 2
	goto k
D:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	o = c + int32(uint32(l)>>3) - a8
	if uint32(o) <= 65535 {
		goto Q
	}
	if uint32(o) <= 1114111 {
		goto R
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = be - 1
l:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(a7+A<<1))))
	e = bf
	goto f
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(a9+int32(uint32(o)>>5)&134217726))))
	A = ba + o&63
	goto l
R:
	bb = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if !(bb <= o) {
		bd = Fn26316(m, n, o)
		a = m.M
		A = bd
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = bc - 2
	goto l
M:
	ae = e
	goto N
E:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bm].(func(*base.Module, int32, int32))(m, bl, c)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	ai = v
	goto F
m:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.T0[bD].(func(*base.Module, int32, int32))(m, bC, 55204)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	m.G0 = p + 16
	return
	goto m
}
func Fn25996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	var y, z, a, b, A, B, j, k, e, f, l, r, n, s, C, D int32
	var o, p, t, q, u, g, v, E, F, w, x, d, c, G, H, h int32
	var i, I int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto e
	}
	a = l1
	b = l2
f:
	if b <= a+9 {
		goto g
	}
	B = base.I32_div_s(a+b, int32(2))
	j = 0
	k = base.B2i32(l3 == j)
	if k == j {
		goto h
	}
i:
	e = a
	f = b
j:
	l = l0
	r = e
k:
	n = r + 1
	s = l3 + l
	C = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l5, l+l3*e, l6)
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 0 {
		l = s
		r = n
		goto k
	}
	o = 1
	p = n - o
	t = s + l3*(e-o)
	q = l0
	u = f
l:
	g = u - 1
	v = q + (0 - l3)
	E = m.T0[l4].(func(*base.Module, int32, int32, int32) int32)(m, l5, l6, q+l3*(f-o))
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E < 0 {
		q = v
		u = g
		goto l
	}
	w = g + 1
	if w <= p {
		goto m
	}
	if g <= p {
		goto b
	}
	if k == 0 {
		goto n
	}
o:
	x = v + l3*f
	if k == 0 {
		goto p
	}
q:
	if l3 == j {
		goto b
	}
	base.MemoryCopy(m, x, l7, l3)
b:
	d = g
	c = n
r:
	if c < d {
		e = c
		f = d
		goto j
	}
	if d-a < b-c {
		goto s
	}
	if c < b-1 {
		goto t
	}
c:
	h = a
	i = d
d:
	if h < i-1 {
		a = h
		b = i
		goto f
	}
u:
	I = m.G0
	m.G0 = I + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn25995(m, l0+a*l3, b-a, l3, l4, l5, l6)
	A = m.ExcPending
	if A == 0 {
		goto u
	}
a:
	return
h:
	base.MemoryCopy(m, l6, l0+l3*B, l3)
	goto i
m:
	d = w
	c = p
	goto r
n:
	base.MemoryCopy(m, l7, t, l3)
	goto o
p:
	base.MemoryCopy(m, t, x, l3)
	goto q
s:
	if d-1 <= a {
		goto v
	}
	Fn25996(m, l0, a, d, l3, l4, l5, l6, l7)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = c
	i = b
	goto d
v:
	h = c
	i = b
	goto d
t:
	Fn25996(m, l0, c, b, l3, l4, l5, l6, l7)
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, I, J, K, L, b, N, d, O, P, Q, c, g, e, h int32
	var f, n, R, o, i, S, p, j, q, T, r, U, V, W, X, s int32
	var Y, Z, k, t, aa, u, v, ab, w, x, l, y, ac, z, A, ad int32
	var B, C, ae, D, E, F, af int32
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if G|H != 0 {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if I&1 != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn26568(m, l0, J, K, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d != 0 {
		goto e
	}
f:
	Fn27001(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	return
a:
	return
c:
	return
g:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < g {
		goto h
	}
i:
	m.G0 = c + 16
	goto a
e:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O != 0 {
		goto g
	}
	goto f
h:
	e = g
	h = g << 2
j:
	f = e - 1
	n = f << 2
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+R)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if S != 0 {
		goto k
	}
	if i <= 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Z
	t = i
l:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == o {
		goto b
	}
	u = t - 1
	if u != 0 {
		k = k + 4
		t = u
		goto l
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v < e {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(ab+n)))
	x = v - 1
	if uint32(f) < uint32(x) {
		goto m
	}
	E = x
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	if w == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F == 0 {
		goto b
	}
	m.T0[F].(func(*base.Module, int32))(m, w)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
b:
	if 1 < e {
		e = f
		h = h - 4
		goto j
	}
	goto i
k:
	if i <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	p = 0
	j = p
	q = p
o:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(T+j)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	W = m.T0[U].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if W != 0 {
		goto b
	}
	s = q + 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s < Y {
		j = j + 4
		q = s
		goto o
	}
	goto d
m:
	l = h
	y = f
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = ac + l
	A = 4
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z-A))) = ad
	B = 1
	C = y + B
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = ae - B
	if C < D {
		l = l + A
		y = C
		goto p
	}
	E = D
	goto n
}
func Fn26570(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, G, H, I, J, K, L, N, O, b, P, d, Q, R, c, S int32
	var g, T, p, f, U, q, V, h, i, W, r, j, k, X, s, Y int32
	var Z, aa, ab, t, ac, ad, l, e, u, ae, v, w, x, n, af, y int32
	var z, ag, A, B, ah, C, D, E, ai, F, aj, ak int32
	o = 0
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < o {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if I|J != 0 {
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if K&1 != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn26568(m, l0, L, N, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q == 0 {
		goto b
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 < S {
		goto f
	}
g:
	m.G0 = c + 16
b:
	ak = m.G0
	m.G0 = ak + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
f:
	g = o
h:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(T+g<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if U != 0 {
		goto i
	}
	if f <= 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	i = V
j:
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W == p {
		l = f
		e = h
		goto d
	}
	r = h + 1
	if f != r {
		h = r
		i = i + 4
		goto j
	}
a:
	F = g + 1
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if F < aj {
		g = F
		goto h
	}
	goto g
d:
	if l <= e {
		goto a
	}
	u = e << 2
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u+ae)))
	w = l - 1
	if uint32(e) < uint32(w) {
		goto k
	}
	D = w
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if v == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if E == 0 {
		goto a
	}
	m.T0[E].(func(*base.Module, int32))(m, v)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto a
m:
	j = q
	k = q
n:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(X+k)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	aa = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c+4, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	if aa != 0 {
		goto o
	}
	t = j + 1
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t < ac {
		j = t
		k = k + 4
		goto n
	}
	goto a
i:
	if f <= 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	q = 0
	goto m
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = ad
	e = j
	goto d
k:
	x = e
	n = u
p:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = af + n
	z = 4
	ag = *(*int32)(unsafe.Add(a, uint32(y+z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	A = 1
	B = x + A
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = ah - A
	if B < C {
		x = B
		n = n + z
		goto p
	}
	D = C
	goto l
}
func Fn26889(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, t, i, j, u, v, w, P, b, x, y, z, A, k, Q, l int32
	var n, f, B, C, D, c, R, o, g, p, E, F, d, h, q, S int32
	var T, G, U, H, I, V, J, r, s, K, L, W, N, X int32
	var O int64
	e = l2
	t = 0
	i = l0
c:
	j = 10
	u = base.I32_div_u_s(e, j)
	v = e - u*j
	if v < j {
		goto d
	}
	w = 55
e:
	P = w + v
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(P)
	b = t + 1
	x = i + 2
	if uint32(e) < 10 {
		goto f
	}
	if b < l1 {
		e = u
		t = b
		i = x
		goto c
	}
f:
	if 0 <= b {
		c = b
		goto a
	}
	y = 0 - b
	if y&7 != 0 {
		goto g
	}
	n = b
h:
	if uint32(y-1) < 7 {
		c = 0
		goto a
	}
	f = l0 + n<<1
	B = n
i:
	O = 13511005043687472
	*(*int64)(unsafe.Add(a, uint32(f))) = O
	C = 8
	*(*int64)(unsafe.Add(a, uint32(f+C))) = O
	D = B + C
	if D != 0 {
		f = f + 16
		B = D
		goto i
	}
	c = 0
a:
	if c < l1 {
		goto j
	}
k:
	if uint32(c) < 2 {
		goto b
	}
	o = l0 + c<<1
	g = 0
	if g <= b {
		goto l
	}
	p = g
m:
	E = 1
	F = int32(uint32(p) >> (uint(E) % 32))
	if F != E {
		goto n
	}
	s = g
o:
	K = 1
	L = o + (s^-1)<<(uint(K)%32)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	N = l0 + s<<(uint(K)%32)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(W)
b:
	return
d:
	w = 48
	goto e
g:
	z = 0
	A = z
	k = x
p:
	Q = 48
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(Q)
	l = A - 1
	if z-(b-1^-1)&7 != l {
		A = l
		k = k + 2
		goto p
	}
	n = b - l
	goto h
j:
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(l0+c<<1))) = uint16(R)
	goto k
l:
	p = b
	goto m
n:
	d = l0
	h = o - 2
	q = g
q:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(S)
	G = o + (q^2147483646)<<1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	H = 2
	I = d + H
	V = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	*(*uint16)(unsafe.Add(a, uint32(G))) = uint16(V)
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(U)
	J = 4
	r = q + H
	if F&2147483646 != r {
		d = d + J
		h = h - J
		q = r
		goto q
	}
	if p&2 == 0 {
		goto b
	}
	s = r
	goto o
}
func Fn27064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, d, p, q, i, r, s, t, c, e, f, u, v, g int32
	var j, h, k, w, D, x, l, E, n, y, z, F, G, A, H, I int32
	var o int32
	B = m.G0
	b = B - 48
	m.G0 = b
	C = Fn27955(m, l0)
	a = m.M
	d = Fn27977(m, C+1)
	a = m.M
	if d != 0 {
		goto h
	}
	A = 0
	Fn27166(m, l1, 8397341, A)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	o = A
c:
	m.G0 = b + 48
	return o
a:
	Fn27978(m, d)
	a = m.M
	o = 0
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	Fn27166(m, l1, 9281491, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 32 {
		goto i
	}
	s = l0
	t = p
j:
	c = s
	e = t
	f = d
k:
	u = e & 255
	switch u - 32 {
	case 0:
		goto l
	case 1, 2, 3, 4:
		goto m
	case 5:
		goto n
	default:
	}
	if u == 0 {
		z = e
		goto e
	}
m:
	x = e
	l = c + 1
o:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(x)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	c = l
	e = E
	f = f + 1
	goto k
i:
	q = l0
p:
	i = q + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r == 32 {
		q = i
		goto p
	}
	s = i
	t = r
	goto j
e:
	if z&255 != 0 {
		goto q
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(G)
	o = d
	goto c
l:
	n = c + 1
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y == 32 {
		n = n + 1
		goto r
	}
	z = y
	goto e
n:
	v = -48
	g = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((g-48)&255) < 10 {
		j = v
		goto f
	}
	if uint32((g-65)&255) < 6 {
		j = -55
		goto f
	}
	if 5 < uint32((g-97)&255) {
		goto d
	}
	j = -87
f:
	h = int32(*(*int8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((h-48)&255) < 10 {
		k = v
		goto g
	}
	if uint32((h-65)&255) < 6 {
		goto s
	}
	if 6 <= uint32((h-97)&255) {
		goto d
	}
	k = -87
g:
	w = h + k | (g+j)<<4
	if w == 0 {
		goto t
	}
	x = w
	l = c + 3
	goto o
s:
	k = -55
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn27166(m, l1, 9281550, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		goto a
	}
b:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Fn27166(m, l1, 8942991, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn27386(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, f, g, i, n, N, h, o, O, p, d, b, c, q, r int32
	var s, P, Q, t, R, u, S, T, v, w, U, V, x, W, k, y int32
	var l, z, X, A, Y, B, C, D, E, Z, F, aa, G, ab, H, ac int32
	var ad, I, J, ae, af, K, ag, L int32
	e = 0
	j = 24422704
	for {
		f = l0 + e
		g = l2 + e
		i = 2
		n = g + i
		N = int32(*(*int16)(unsafe.Add(a, uint32(n))))
		h = l1 + e
		o = h + i
		O = int32(*(*int16)(unsafe.Add(a, uint32(o))))
		p = N * O
		d = -218038272
		b = 16
		c = -3329
		q = int32(*(*int16)(unsafe.Add(a, uint32(j))))
		r = (p*d>>(uint(b)%32)*c + p) >> (uint(b) % 32) * q
		s = int32(uint32(r*d>>(uint(b)%32)*c+r) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(s)
		P = int32(*(*int16)(unsafe.Add(a, uint32(g))))
		Q = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		t = P * Q
		R = s + int32(uint32(t*d>>(uint(b)%32)*c+t)>>(uint(b)%32))
		*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(R)
		u = f + i
		S = int32(*(*int16)(unsafe.Add(a, uint32(n))))
		T = int32(*(*int16)(unsafe.Add(a, uint32(h))))
		v = S * T
		w = int32(uint32(v*d>>(uint(b)%32)*c+v) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(w)
		U = int32(*(*int16)(unsafe.Add(a, uint32(g))))
		V = int32(*(*int16)(unsafe.Add(a, uint32(o))))
		x = U * V
		W = int32(uint32(x*d>>(uint(b)%32)*c+x)>>(uint(b)%32)) + w
		*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(W)
		k = 4
		y = f + k
		l = 6
		z = g + l
		X = int32(*(*int16)(unsafe.Add(a, uint32(z))))
		A = h + l
		Y = int32(*(*int16)(unsafe.Add(a, uint32(A))))
		B = X * Y
		C = q * ((B*d>>(uint(b)%32)*c + B) >> (uint(b) % 32))
		D = int32(uint32(C*218038272>>(uint(b)%32)*c-C) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(D)
		E = g + k
		Z = int32(*(*int16)(unsafe.Add(a, uint32(E))))
		F = h + k
		aa = int32(*(*int16)(unsafe.Add(a, uint32(F))))
		G = Z * aa
		ab = D + int32(uint32(G*d>>(uint(b)%32)*c+G)>>(uint(b)%32))
		*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(ab)
		H = f + l
		ac = int32(*(*int16)(unsafe.Add(a, uint32(z))))
		ad = int32(*(*int16)(unsafe.Add(a, uint32(F))))
		I = ac * ad
		J = int32(uint32(I*d>>(uint(b)%32)*c+I) >> (uint(b) % 32))
		*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(J)
		ae = int32(*(*int16)(unsafe.Add(a, uint32(E))))
		af = int32(*(*int16)(unsafe.Add(a, uint32(A))))
		K = ae * af
		ag = int32(uint32(K*d>>(uint(b)%32)*c+K)>>(uint(b)%32)) + J
		*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(ag)
		L = e + 8
		if L != 512 {
			e = L
			j = j + i
			continue
		}
		break
		break
	}
	return
}
func Fn27765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, e, G, f, g, H, c, h, i, I, j, k, x, J, l int32
	var y, K, n, o, z, L, p, N, O, A, q, B, P, r, C, D int32
	var E, s, t, u, v, w, b int32
	F = m.G0
	d = F - 16
	m.G0 = d
	e = Fn27939(m, l0, d+12, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l0 == f {
		goto d
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 46 {
		goto c
	}
	if g == 0 {
		goto c
	}
	b = 0
a:
	m.G0 = d + 16
	return b
b:
	return 0
d:
	b = 0
	goto a
c:
	H = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if 9 < uint32(H-48) {
		goto e
	}
	if g != 0 {
		goto f
	}
	r = e & 16777215
	C = int32(uint32(e) >> 24)
g:
	D = int32(uint32(r) >> 16)
	E = C
	s = r & 65535
h:
	t = int32(uint32(s) >> 8)
	u = s & 255
	v = D
	w = E
i:
	if 255 < uint32(w) {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(w)
	if 255 < uint32(v) {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(v)
	if 255 < uint32(t) {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(t)
	if 255 < uint32(u) {
		b = 0
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(u)
	b = 1
	goto a
e:
	b = 0
	goto a
f:
	c = 0
	h = f + 1
	i = Fn27939(m, h, d+12, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == h {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k != 0 {
		goto m
	}
	x = 0
n:
	if x != 0 {
		b = c
		goto a
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if 9 < uint32(J-48) {
		b = c
		goto a
	}
	if k == 0 {
		goto o
	}
	l = j + 1
	y = Fn27939(m, l, d+12, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if n == l {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if o != 0 {
		goto p
	}
	z = 0
q:
	if z != 0 {
		b = c
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if 9 < uint32(L-48) {
		b = c
		goto a
	}
	if o == 0 {
		D = i
		E = e
		s = y
		goto h
	}
	p = n + 1
	N = Fn27939(m, p, d+12, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == p {
		b = c
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if q != 0 {
		goto r
	}
	B = 0
s:
	if B != 0 {
		b = c
		goto a
	}
	P = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if 9 < uint32(P-48) {
		b = c
		goto a
	}
	if q == 0 {
		t = y
		u = N
		v = i
		w = e
		goto i
	}
	b = c
	goto a
m:
	x = base.B2i32(k != 46)
	goto n
o:
	r = i
	C = e
	goto g
p:
	z = base.B2i32(o != 46)
	goto q
r:
	B = base.B2i32(q != 46)
	goto s
j:
	b = 0
	goto a
k:
	b = 0
	goto a
l:
	b = 0
	goto a
}
func Fn27824(m *base.Module, l0 float64) float64 {
	o := m.M
	var h int64
	var d, e, i int32
	var c, a, f, b, j, k, p, q, l, n, g float64
	h = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1141899264 <= uint32(d) {
		goto c
	}
	if uint32(d) <= 1071382527 {
		goto d
	}
	c = base.F64_abs(l0)
	if uint32(d) <= 1072889855 {
		goto e
	}
	if uint32(d) <= 1073971199 {
		goto f
	}
	a = base.F64_div(float64(-1), c)
	e = 3
a:
	f = base.F64_mul(a, a)
	b = base.F64_mul(f, f)
	j = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	k = base.F64_mul(f, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(d) <= 1071382527 {
		goto g
	}
	i = e << 3
	p = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[135])))
	q = *(*float64)(unsafe.Add(o, uint32(i)+uint32(_consts[136])))
	l = base.F64_sub(p, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(j, k)), q), a))
	if h < 0 {
		goto h
	}
	n = l
i:
	g = n
b:
	return g
c:
	if base.F64_ne(l0, l0) != 0 {
		g = l0
		goto b
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
d:
	if 1044381696 <= uint32(d) {
		a = l0
		e = -1
		goto a
	}
	g = l0
	goto b
e:
	if !(uint32(d) <= 1072037887) {
		a = base.F64_div(base.F64_add(c, float64(-1)), base.F64_add(c, float64(1)))
		e = 1
		goto a
	}
	a = base.F64_div(base.F64_add(base.F64_add(c, c), float64(-1)), base.F64_add(c, float64(2)))
	e = 0
	goto a
f:
	a = base.F64_div(base.F64_add(c, float64(-1.5)), base.F64_add(base.F64_mul(c, float64(1.5)), float64(1)))
	e = 2
	goto a
g:
	return base.F64_sub(a, base.F64_mul(a, base.F64_add(j, k)))
h:
	n = base.F64_neg(l)
	goto i
}
func Fn27844(m *base.Module, l0 float64) float64 {
	var a, k, l, d int64
	var n, e, f, o int32
	var p, q, b, g, h, r, s, t, i, j, c, u, v float64
	a = base.I64_reinterpret_f64(l0)
	if a <= 4503599627370495 {
		goto c
	}
	if 9218868437227405311 < uint64(a) {
		v = l0
		goto b
	}
	n = -1023
	k = int64(uint64(a) >> 32)
	if k != 1072693248 {
		goto d
	}
	if base.I32_wrap_i64(a) != 0 {
		d = a
		e = n
		f = 1072693248
		goto a
	}
	return float64(0)
b:
	return v
a:
	o = f + 614242
	p = base.F64_convert_i32_s(int32(uint32(o)>>20) + e)
	q = base.F64_mul(p, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(d&4294967295|base.I64_extend_i32_u(o&1048575+1072079006)<<32), float64(-1))
	g = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	h = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, g)) & -4294967296)
	r = float64(0.4342944818781689)
	s = base.F64_mul(h, r)
	t = base.F64_add(q, s)
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(i, base.F64_add(g, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(b, h), g))
	v = base.F64_add(t, base.F64_add(base.F64_add(s, base.F64_sub(q, t)), base.F64_add(base.F64_mul(u, r), base.F64_add(base.F64_mul(p, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(u, h), float64(2.5082946711645275e-11))))))
	goto b
e:
	l = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	d = l
	e = -1077
	f = base.I32_wrap_i64(int64(uint64(l) >> 32))
	goto a
c:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto f
	}
	if 0 <= a {
		goto e
	}
	return base.F64_div(base.F64_sub(l0, l0), float64(0))
f:
	return math.Float64frombits(uint64(0xfff0000000000000))
d:
	d = a
	e = n
	f = base.I32_wrap_i64(k)
	goto a
}
