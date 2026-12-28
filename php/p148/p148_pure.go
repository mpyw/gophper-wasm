//go:build !arm64 && !amd64

package p148

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p147"
	"math"
	"unsafe"
)

func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, b, C, D, E, f, i, F, G, H, d, e, j, k, l int32
	var n, o, p, q, I, J, K, r, L, s, t, u, N, O, P, Q int32
	var R, v, S, T, U, V, W, X, w, Y, Z, x, y, z, aa, ab int32
	var ac, ad, ae, af, A, g, ag, B, ah int32
	_, _ = P, Y
	h = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	D = Fn9560(m, C, 8719172, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(f-16)))
	if i == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	e = f - 12
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if j != 0 {
		goto e
	}
f:
	l = 9908232
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y = 25695184
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	x = 2
	y = 1
	*(*int32)(unsafe.Add(a, _consts[0])) = int32(uint32(w)>>(uint(x)%32)) & y
	if n&y != 0 {
		goto i
	}
	z = 32
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, w&x|z, aa)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	A = Z
	g = ae
k:
	*(*int32)(unsafe.Add(a, _consts[0])) = A
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
b:
	m.G0 = b - -64
	return
a:
	return
d:
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11869(m, 0, 9034556, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k != 0 {
		l = k
		goto g
	}
	goto f
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if q == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if d != L {
		goto n
	}
	P = 25695184
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = 1
	*(*int32)(unsafe.Add(a, _consts[0])) = int32(uint32(R)>>2) & v
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, r, n&v, S)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	A = Q
	g = W
	goto k
m:
	I = *(*int32)(unsafe.Add(a, uint32(p)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	Fn11869(m, 0, 9034556, c+-48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != 0 {
		goto o
	}
p:
	u = 9908232
q:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	Fn1201(m, 4, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		u = t
		goto q
	}
	goto p
i:
	z = 33
	goto j
l:
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	if ag == 0 {
		goto r
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	B = 0
	Fn8924(m, B, 2, 8464649, B)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1949(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, d, ag, ah, ai, aj, ak, b, al, B, C, am, D, an, o, E int32
	var j, k, f, ao, ap, p, l, aq, ar, as, at, F, g, G, H, c int32
	var I, au, h, q, r, av, J, s, i, K, t, u, aw, L, e, v int32
	var w, n, x, ax, ay, N, az, O, aA, P, aB, Q, R, S, T, U int32
	var V, y, W, X, z, Y, Z, aa, aC, ab, A, ac, ad, ae int32
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	ah = Fn9560(m, 1, 9067766, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != -1 {
		goto c
	}
d:
	m.G0 = d + 16
	return
a:
	return
c:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	b = *(*int32)(unsafe.Add(a, uint32(ak-8)))
	if b != 0 {
		goto e
	}
	ad = 0
f:
	if ad == 1 {
		goto g
	}
	ae = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	goto d
e:
	al = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B < C {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = al
	ad = 1
	goto f
i:
	am = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if am != 0 {
		goto k
	}
	D = 1343
l:
	an = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = an
	E = C
	j = 0
m:
	if 0 < o {
		goto n
	}
	ab = o
	A = E
o:
	ac = j + 1
	if ac < A {
		o = ab
		E = A
		j = ac
		goto m
	}
	goto j
k:
	D = 1342
	goto l
n:
	k = 0
p:
	f = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, k, j)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if ap != 0 {
		goto q
	}
	l = f << 2
	aq = *(*int32)(unsafe.Add(a, uint32(b+6200+l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l+(b+2064))))
	as = *(*int32)(unsafe.Add(a, uint32(l+(b+1040))))
	at = *(*int32)(unsafe.Add(a, uint32(l+(b+16))))
	F = ar
	g = aq
	G = as
	H = at
r:
	c = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(base.F64_convert_i32_s(F), float64(0.114)), base.F64_add(base.F64_mul(base.F64_convert_i32_s(H), float64(0.299)), base.F64_mul(base.F64_convert_i32_s(G), float64(0.587)))))
	I = 0
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if au == I {
		goto s
	}
	t = c<<8 + c<<16 + c + g<<24
t:
	if t == -1 {
		goto u
	}
	Y = t
v:
	Fn2115(m, b, k, j, Y)
	a = m.M
	Z = k + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Z < aa {
		k = Z
		goto p
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ab = aa
	A = aC
	goto o
q:
	p = 255
	F = f & p
	g = int32(uint32(f)>>24) & 127
	G = int32(uint32(f)>>8) & p
	H = int32(uint32(f)>>16) & p
	goto r
s:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < h {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 1
	s = h
y:
	i = b + s<<2
	*(*int32)(unsafe.Add(a, uint32(i+1040))) = c
	*(*int32)(unsafe.Add(a, uint32(i+16))) = c
	*(*int32)(unsafe.Add(a, uint32(i+2064))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = g
	*(*int32)(unsafe.Add(a, uint32(i+3088))) = 0
	K = s
z:
	t = K
	goto t
w:
	q = b + 3088
	r = I
A:
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if av != 0 {
		goto B
	}
	J = r + 1
	if h != J {
		q = q + 4
		r = J
		goto A
	}
	if h == 256 {
		K = -1
		goto z
	}
	goto x
B:
	s = r
	goto y
u:
	u = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if aw == u {
		goto C
	}
	z = c<<8 + c<<16 + c + g<<24
b:
	Y = z
	goto v
D:
	e = b + 6200
	v = 1
	w = -1
	n = u
	x = u
E:
	ax = *(*int32)(unsafe.Add(a, uint32(e-3112)))
	if ax == 0 {
		goto F
	}
	V = v
	y = w
	W = n
G:
	X = x + 1
	if L != X {
		e = e + 4
		v = V
		w = y
		n = W
		x = X
		goto E
	}
	z = y
	goto b
C:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < L {
		goto D
	}
	z = -1
	goto b
F:
	ay = *(*int32)(unsafe.Add(a, uint32(e-5160)))
	N = ay - c
	az = *(*int32)(unsafe.Add(a, uint32(e-6184)))
	O = az - c
	aA = *(*int32)(unsafe.Add(a, uint32(e-4136)))
	P = aA - c
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = aB - g
	R = N*N + O*O + P*P + Q*Q
	S = v | base.B2i32(R < n)
	if S != 0 {
		goto H
	}
	T = n
I:
	if S != 0 {
		goto J
	}
	U = w
K:
	V = 0
	y = U
	W = T
	goto G
H:
	T = R
	goto I
J:
	U = x
	goto K
g:
	ae = 3
	goto h
}
func Fn3088(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var P, j, p, w, x, k, l, h, Q, y, z, i, R, q, A, B int32
	var f, C, e, d, r, D, E, n, F, s, G, H, g, I, o, J int32
	var K, L, N, t, u, v, a, O, b int32
	P = m.G0
	j = P - 16
	m.G0 = j
	*(*int32)(unsafe.Add(c, uint32(j)+12)) = l0
	if uint32(l1) <= uint32(l0) {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	w = base.I32_extend8_s(p)
	if 0 <= w {
		goto h
	}
	f = 1
	C = j + 12
	e = *(*int32)(unsafe.Add(c, uint32(C)))
	d = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	if uint32(d) <= 223 {
		goto i
	}
	if uint32(d) <= 239 {
		goto j
	}
	g = 2097151
	if 244 < uint32(d) {
		a = g
		goto b
	}
	I = e + 3
	if uint32(l1) <= uint32(I) {
		a = g
		goto b
	}
	o = int32(*(*int8)(unsafe.Add(c, uint32(e)+1)))
	switch d - 240 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	}
	if -65 < o {
		a = g
		goto b
	}
e:
	J = int32(*(*int8)(unsafe.Add(c, uint32(e)+2)))
	if -65 < J {
		a = g
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(c, uint32(I))))
	if -65 < K {
		a = g
		goto b
	}
	L = 6
	N = 63
	t = K
	u = 4
	v = (d<<(uint(L)%32)&448|o&N)<<12 | J&N<<(uint(L)%32)
f:
	*(*int32)(unsafe.Add(c, uint32(C))) = u + e
	a = v | t&63
b:
	if a == 2097151 {
		b = f
		goto a
	}
	if uint32(a) <= 12271 {
		goto m
	}
	if uint32(a) < 12289 {
		goto c
	}
	if uint32(a) <= 64975 {
		goto n
	}
	if uint32(a) < 65008 {
		goto c
	}
	if uint32(a) < 65534 {
		b = f
		goto a
	}
	if uint32(a-65536) < 1048576 {
		b = f
		goto a
	}
c:
	O = a - 8204
	if 53 <= uint32(O) {
		goto o
	}
	b = base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747)) >> (uint(base.I64_extend_i32_u(O)) % 64)))
a:
	m.G0 = j + 16
	return b & 1
g:
	b = 0
	goto a
h:
	if p != 92 {
		goto p
	}
	q = 1
	A = l0 + q
	if uint32(l1) <= uint32(A) {
		b = q
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(c, uint32(A))))
	if 14 <= uint32(B) {
		b = q
		goto a
	}
	b = int32(base.Ui32(int32(3071)) >> (uint(B) % 32))
	goto a
p:
	if p != 45 {
		i = w
		goto d
	}
	x = l0 + 1
	if uint32(l1) <= uint32(x) {
		goto q
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(x))))
	l = base.I32_extend8_s(k)
	if l < 0 {
		i = l
		goto d
	}
	if l == 45 {
		goto r
	}
	h = 1
	Q = int32(*(*uint8)(unsafe.Add(c, uint32(k)+uint32(_consts[6]))))
	if Q == h {
		b = h
		goto a
	}
	if k == 0 {
		b = h
		goto a
	}
	if k != 92 {
		i = l
		goto d
	}
	y = l0 + 2
	if uint32(l1) <= uint32(y) {
		b = h
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(c, uint32(y))))
	if 13 < uint32(z) {
		b = h
		goto a
	}
	if int32(1)<<(uint(z)%32)&13312 == 0 {
		b = h
		goto a
	}
	i = 92
d:
	R = int32(*(*uint8)(unsafe.Add(c, uint32(i&255)+uint32(_consts[6]))))
	b = base.B2i32(i == 0) | base.B2i32(R == 1)
	goto a
q:
	b = 0
	goto a
r:
	b = 1
	goto a
i:
	r = 2097151
	if uint32(d) < 194 {
		a = r
		goto b
	}
	D = e + 1
	if uint32(l1) <= uint32(D) {
		a = r
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(c, uint32(D))))
	if -65 < E {
		a = r
		goto b
	}
	t = E
	u = 2
	v = d << 6 & 1984
	goto f
j:
	n = 2097151
	F = e + 2
	if uint32(l1) <= uint32(F) {
		a = n
		goto b
	}
	s = int32(*(*int8)(unsafe.Add(c, uint32(e)+1)))
	if d == 224 {
		goto s
	}
	if -65 < s {
		a = n
		goto b
	}
t:
	G = int32(*(*int8)(unsafe.Add(c, uint32(F))))
	if -65 < G {
		a = n
		goto b
	}
	H = 6
	t = G
	u = 3
	v = (d<<(uint(H)%32)&960 | s&63) << (uint(H) % 32)
	goto f
s:
	if 224 <= uint32((s - -64)&255) {
		goto t
	}
	a = n
	goto b
l:
	if o <= -113 {
		goto e
	}
	a = g
	goto b
k:
	if 208 <= uint32((o - -64)&255) {
		goto e
	}
	a = g
	goto b
m:
	if uint32(a) <= 8191 {
		goto u
	}
	if uint32(a) < 8304 {
		goto c
	}
	if 4294964624 <= uint32(a-11264) {
		goto c
	}
	b = f
	goto a
u:
	if 894 < uint32(a) {
		b = f
		goto a
	}
	if 645 <= uint32(a-248) {
		goto c
	}
	b = f
	goto a
n:
	if 4294960896 <= uint32(a-63744) {
		goto c
	}
	b = f
	goto a
o:
	b = 0
	goto a
}
func Fn3822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22724752
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2851, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22724944
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2852, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22725136
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2853, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22725328
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2854, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22725520
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2855, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22725712
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2856, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22725904
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2857, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726096
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2858, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726288
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2859, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726480
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2860, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726672
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2861, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22726864
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2862, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 160 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727056
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 99 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2863, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k - 96
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727248
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2864, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727568
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2866, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22727824
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2867, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22728080
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2868, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22728336
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2869, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn3860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, u, v, w, x, y, z, q, P, Q, A, B, C, D, r int32
	var E, g, s, h, b, c, d, R, S, T, U, F, V, i, j, G int32
	var H, I, J, K, L, t, W, X, N, O, k, Y, l, n, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(e-f) < uint32(l1) {
		goto e
	}
	if l1 == 0 {
		o = f
		p = e
		goto b
	}
	C = f
	D = e
f:
	r = l0
	E = l1
	g = C
	s = D
g:
	h = E - 1
	b = *(*int32)(unsafe.Add(a, uint32(r)))
	if 128 <= uint32(b) {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(b)
i:
	l = g + 1
	n = s
d:
	if h != 0 {
		r = r + 4
		E = h
		g = l
		s = n
		goto g
	}
	o = l
	p = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	v = 1
	w = e - u - 16
	x = int32(uint32(w) >> (uint(v) % 32))
	if uint32(l1) < uint32(x) {
		goto j
	}
	y = l1
k:
	z = y + w
	q = Fn9502(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	if q == 0 {
		o = f
		p = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	A = 16
	B = q + A
	C = B + (f - Q) - A
	D = B + z
	goto f
j:
	y = x
	goto k
c:
	return
h:
	c = 22728592
	d = 3
l:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if b == R {
		goto m
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+2))))
	if b == S {
		goto n
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+4))))
	if b == T {
		goto o
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+6))))
	if b == U {
		k = d
		goto a
	}
	F = d + 4
	if F != 131 {
		c = c + 8
		d = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	Fn3932(m, b, 2870, l2)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(h) <= uint32(i-j) {
		l = j
		n = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	H = 1
	I = i - G - 16
	J = int32(uint32(I) >> (uint(H) % 32))
	if uint32(h) < uint32(J) {
		goto p
	}
	K = h
q:
	L = K + I
	t = Fn9502(m, G, H, L, 17)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	if t == 0 {
		o = j
		p = i
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	N = 16
	O = t + N
	l = O + (j - X) - N
	n = O + L
	goto d
a:
	Y = k | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Y)
	goto i
o:
	k = d - 1
	goto a
n:
	k = d - 2
	goto a
m:
	k = d - 3
	goto a
p:
	K = J
	goto q
}
func Fn4103(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, aS, b, aT, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, a4 int32
	var H, I, w, J, x, a5, a6, K, L, a7, ar, a8, N, O, a9, as int32
	var P, h, at, c, k, ba, au, bb, Q, R, bc, av, bd, S, T, be int32
	var aw, f, ax, bf, bg, U, V, bh, ay, W, X, bi, az, l, n, y int32
	var z, o, bj, aA, bk, Y, Z, bl, aB, bm, aa, ab, bn, aC, D, aD int32
	var p, E, bo, bp, bq, br, aE, i, aF, d, q, bs, aG, bt, ac, ad int32
	var bu, aH, bv, ae, af, bw, aI, g, aJ, bx, by, ag, ah, bz, aK, ai int32
	var aj, bA, aL, r, s, A, B, t, bB, aM, bC, ak, al, bD, aN, bE int32
	var am, an, bF, aO, F, aP, u, G, e, bG, ao, bH, ap, bI, bJ, v int32
	var bK, bL, aq, bM, bN, bO, bP, aQ, bQ, bR, bS, bT, aR int32
	_ = bS
	C = 0
	aS = m.G0
	b = aS - 16
	m.G0 = b
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aV = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, l0, 9045050, 13)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if aV == 0 {
		goto o
	}
	aR = C
p:
	m.G0 = b + 16
	return aR
a:
	return 0
o:
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+24))
	j = m.T0[aY].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+48))
	m.T0[a0].(func(*base.Module, int32, int32, int32))(m, j, 2, b)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if a2 == 7 {
		goto q
	}
	aQ = C
r:
	Fn11796(m, b)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)+108))
	bS = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, j, 0)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aR = aQ
	goto p
q:
	a3 = *(*int32)(unsafe.Add(a, _consts[7]))
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	H = C
	I = C
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	J = w + 32
	x = *(*int32)(unsafe.Add(a, uint32(w)+20))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if a5&4 != 0 {
		goto t
	}
	if x != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	at = h + 32
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	k = *(*int32)(unsafe.Add(a, uint32(at)))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = ba & 4
	if au != 0 {
		goto v
	}
	if uint32(c) <= uint32(k) {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	S = k
	T = bd + k*24 + 8
w:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if be != 0 {
		f = S
		goto j
	}
	aw = S + 1
	if c != aw {
		S = aw
		T = T + 24
		goto w
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n+32)))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = bj & 4
	if aA != 0 {
		goto x
	}
	if uint32(z) <= uint32(o) {
		p = y
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = o
	ab = bm + o*24 + 8
y:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bn != 0 {
		D = aa
		goto k
	}
	aC = aa + 1
	if z != aC {
		aa = aC
		ab = ab + 24
		goto y
	}
	p = y
c:
	E = p
z:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if bo == 4 {
		goto A
	}
	bq = Fn11633(m, E, 0)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	aE = bq
B:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = i + 32
	d = *(*int32)(unsafe.Add(a, uint32(i)+20))
	q = *(*int32)(unsafe.Add(a, uint32(aF)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = bs & 4
	if aG != 0 {
		goto C
	}
	if uint32(d) <= uint32(q) {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ae = q
	af = bv + q*24 + 8
D:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bw != 0 {
		g = ae
		goto l
	}
	aI = ae + 1
	if d != aI {
		ae = aI
		af = af + 24
		goto D
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(s)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s+32)))
	bB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aM = bB & 4
	if aM != 0 {
		goto E
	}
	if uint32(B) <= uint32(t) {
		u = A
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)+16))
	am = t
	an = bE + t*24 + 8
F:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if bF != 0 {
		F = am
		goto m
	}
	aO = am + 1
	if B != aO {
		am = aO
		an = an + 24
		goto F
	}
	u = A
e:
	G = u
G:
	e = Fn9493(m, 1, 40)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G)))
	bH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ap&65280 != 0 {
		goto H
	}
I:
	if ap&255 != 6 {
		goto J
	}
K:
	v = Fn9459(m)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 21474836480
	*(*int64)(unsafe.Add(a, uint32(v))) = 94489280513
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+21)) = uint8(bL)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = a3
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(a4)
	if I != 0 {
		goto L
	}
M:
	if H != 0 {
		goto N
	}
	aq = e
O:
	Fn11796(m, b)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(j)+48))
	m.T0[bN].(func(*base.Module, int32, int32, int32))(m, j, 2, b)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bP == 7 {
		H = aq
		I = e
		goto s
	}
	aQ = aq
	goto r
h:
	*(*int32)(unsafe.Add(a, uint32(J))) = P
	goto i
n:
	P = x
	goto h
u:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = 0
	O = a8 + 8
P:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if a9 != 0 {
		P = N
		goto h
	}
	as = N + 1
	if x != as {
		N = as
		O = O + 24
		goto P
	}
	goto n
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	K = 0
	L = a6 + 8
R:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a7 != 0 {
		P = K
		goto h
	}
	ar = K + 1
	if x != ar {
		K = ar
		L = L + 16
		goto R
	}
	goto n
t:
	if x != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	goto i
j:
	if uint32(c) <= uint32(f) {
		goto b
	}
	ax = c - 1
	if au != 0 {
		goto S
	}
	if f == ax {
		l = c
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	W = bg + f*24 + 32
	X = f + 1
T:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if bi == 0 {
		goto U
	}
	l = X
f:
	*(*int32)(unsafe.Add(a, uint32(at))) = l
	goto b
v:
	if uint32(c) <= uint32(k) {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Q = k
	R = bb + k<<4 + 8
V:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bc != 0 {
		f = Q
		goto j
	}
	av = Q + 1
	if c != av {
		Q = av
		R = R + 16
		goto V
	}
	goto b
W:
	U = bf + f<<4 + 24
	V = f + 1
X:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bh == 0 {
		goto Y
	}
	l = V
	goto f
S:
	if f == ax {
		l = c
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	goto W
Y:
	ay = V + 1
	if ay != c {
		U = U + 16
		V = ay
		goto X
	}
	l = c
	goto f
U:
	az = X + 1
	if az != c {
		W = W + 24
		X = az
		goto T
	}
	l = c
	goto f
k:
	if uint32(z) <= uint32(D) {
		p = y
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aA != 0 {
		goto Z
	}
	p = aD + D*24
	goto c
x:
	if uint32(z) <= uint32(o) {
		p = y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)+16))
	Y = o
	Z = bk + o<<4 + 8
aa:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bl != 0 {
		D = Y
		goto k
	}
	aB = Y + 1
	if z != aB {
		Y = aB
		Z = Z + 16
		goto aa
	}
	p = y
	goto c
Z:
	E = aD + D<<4
	goto z
A:
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	aE = bp
	goto B
l:
	if uint32(d) <= uint32(g) {
		goto d
	}
	aJ = d - 1
	if aG != 0 {
		goto ab
	}
	if g == aJ {
		r = d
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ai = by + g*24 + 32
	aj = g + 1
ac:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if bA == 0 {
		goto ad
	}
	r = aj
g:
	*(*int32)(unsafe.Add(a, uint32(aF))) = r
	goto d
C:
	if uint32(d) <= uint32(q) {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ac = q
	ad = bt + q<<4 + 8
ae:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bu != 0 {
		g = ac
		goto l
	}
	aH = ac + 1
	if d != aH {
		ac = aH
		ad = ad + 16
		goto ae
	}
	goto d
af:
	ag = bx + g<<4 + 24
	ah = g + 1
ag:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bz == 0 {
		goto ah
	}
	r = ah
	goto g
ab:
	if g == aJ {
		r = d
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	goto af
ah:
	aK = ah + 1
	if aK != d {
		ag = ag + 16
		ah = aK
		goto ag
	}
	r = d
	goto g
ad:
	aL = aj + 1
	if aL != d {
		ai = ai + 24
		aj = aL
		goto ac
	}
	r = d
	goto g
m:
	if uint32(B) <= uint32(F) {
		u = A
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if aM != 0 {
		goto ai
	}
	u = aP + F*24
	goto e
E:
	if uint32(B) <= uint32(t) {
		u = A
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ak = t
	al = bC + t<<4 + 8
aj:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bD != 0 {
		F = ak
		goto m
	}
	aN = ak + 1
	if B != aN {
		ak = aN
		al = al + 16
		goto aj
	}
	u = A
	goto e
ai:
	G = aP + F<<4
	goto G
H:
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI + 1
	goto I
J:
	Fn11638(m, e)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = e
	goto M
N:
	aq = H
	goto O
}
func Fn4241(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, U, e, h, j, B, k, V, C, l, n, o, D, E, F, p int32
	var G, q, W, X, c, Y, r, s, Z, H, t, u, v, I, J, K int32
	var w, L, x, y, aa, ab, N, ac, b, O, ad, ae, P, af, z, ag int32
	var ah, ai, Q, aj, ak, al, R, am, f, i, an, ao, ap, S, aq, T int32
	var ar, d int32
	var as, at, au, g, av, aw int64
	A = 0
	U = m.G0
	e = U - 48
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if h != 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	c = m.T0[X].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == c {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == Z {
		goto k
	}
l:
	y = -1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aa&64 != 0 {
		d = y
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	N = ab - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = y
		goto a
	}
	Fn9438(m, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	d = y
a:
	m.G0 = e + 48
	return d
d:
	as = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if as == 0 {
		goto m
	}
	z = 0
	at = Fn4239(m, l1, z)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	au = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if at == au {
		goto n
	}
	if b != 0 {
		goto o
	}
p:
	f = e + 8
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(f))) = g
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if an&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ap
	S = 0
	av = Fn4239(m, e+8, S)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l0)+256))
	if av != aw {
		goto s
	}
	T = S
t:
	Fn11761(m, e+8)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	d = T
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == h {
		b = A
		goto d
	}
	B = -1
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k != V {
		d = B
		goto a
	}
	C = 16
	l = 0
	if k == l {
		q = l
		goto e
	}
	n = j + C
	o = h + C
	D = k
u:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if E == F {
		goto v
	}
	q = E - F
e:
	if q == 0 {
		b = A
		goto d
	}
	d = B
	goto a
v:
	p = 1
	G = D - p
	if G != 0 {
		n = n + p
		o = o + p
		D = G
		goto u
	}
	q = l
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c
	b = c
	goto d
b:
	return 0
k:
	H = 16
	t = 0
	if s == t {
		x = t
		goto f
	}
	u = r + H
	v = c + H
	I = s
w:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if J == K {
		goto x
	}
	x = J - K
f:
	if x == 0 {
		goto c
	}
	goto l
x:
	w = 1
	L = I - w
	if L != 0 {
		u = u + w
		v = v + w
		I = L
		goto w
	}
	x = t
	goto f
m:
	O = -1
	if b == 0 {
		d = O
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ad&64 != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	P = ae - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto g
	}
	Fn9438(m, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	d = O
	goto a
n:
	if b == 0 {
		d = z
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ah&64 != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ai - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	d = z
	goto a
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ak&64 != 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	R = al - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto i
	}
	Fn9438(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto p
q:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ao + 1
	goto r
s:
	T = -1
	goto t
}
func Fn4285(m *base.Module, l0 int32) {
	a := m.M
	var I, ah, s, c, b, t, ai, J, K, aj, d, L, ak, al, u, v int32
	var am, N, w, O, j, k, an, P, ao, ap, Q, x, R, y, z, A int32
	var l, aq, S, T, ar, e, U, as, at, B, C, au, V, D, W, n int32
	var o, av, X, aw, ax, Y, E, Z, F, p, ay, aa, az, aA, aB, G int32
	var g, aC, h, i, ab, ac, ad, ae, q, r, aD, H, af, aE, f, ag int32
	_, _ = ak, as
	I = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if I != 0 {
		goto k
	}
l:
	return
k:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	s = 0
	c = 0
m:
	b = s + ah
	t = b + 24
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch ai - 141 {
	case 0:
		goto n
	case 1:
		goto o
	default:
		f = c
	case 3, 4:
		goto p
	}
a:
	ag = s + 28
	if I*28 != ag {
		s = ag
		c = f
		goto m
	}
	goto l
o:
	af = b + 8
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aE - c
	f = c
	goto a
n:
	l = b + 8
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aq - c
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = b + 4
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U == 0 {
		goto q
	}
	B = U
r:
	C = *(*int32)(unsafe.Add(a, uint32(S)+16))
	au = *(*int32)(unsafe.Add(a, uint32(S)+12))
	V = *(*int32)(unsafe.Add(a, uint32(C+(au|B)<<2)))
	if V == -1 {
		goto s
	}
	D = V + C
	W = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if W == e {
		F = D
		goto e
	}
	n = D
	o = W
t:
	av = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if av != B {
		goto b
	}
	if o == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X != aw {
		goto b
	}
	ax = Fn27942(m, o+16, e+16, X)
	a = m.M
	if ax == 0 {
		F = n
		goto e
	}
b:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if Y == -1 {
		goto u
	}
	E = Y + C
	Z = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if Z != e {
		n = E
		o = Z
		goto t
	}
	F = E
e:
	p = F
f:
	if p == 0 {
		f = c
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa+az<<2)))
	if ay != aA {
		f = c
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	G = aB - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = G
	if G == 0 {
		goto v
	}
	g = Fn9485(m, G<<2)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	i = *(*int32)(unsafe.Add(a, uint32(l)))
	if i == 0 {
		goto h
	}
	ab = i << 2
	if ab == 0 {
		goto h
	}
	base.MemoryCopy(m, g, h, ab)
h:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ac == i {
		q = g
		r = h
		goto c
	}
	ad = (ac - i) << 2
	if ad == 0 {
		q = g
		r = h
		goto c
	}
	ae = i << 2
	base.MemoryCopy(m, g+ae, ae+h+4, ad)
	q = g
	r = h
c:
	Fn9438(m, r)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = q
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(T))) = -1
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	f = c + 1
	goto a
p:
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	K = b + 4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	d = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if L == 0 {
		goto w
	}
	u = L
x:
	v = *(*int32)(unsafe.Add(a, uint32(J)+16))
	am = *(*int32)(unsafe.Add(a, uint32(J)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v+(am|u)<<2)))
	if N == -1 {
		goto y
	}
	w = N + v
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O == d {
		y = w
		goto i
	}
	j = w
	k = O
z:
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if an != u {
		goto d
	}
	if k == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if P != ao {
		goto d
	}
	ap = Fn27942(m, k+16, d+16, P)
	a = m.M
	if ap == 0 {
		y = j
		goto i
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Q == -1 {
		goto A
	}
	x = Q + v
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R != d {
		j = x
		k = R
		goto z
	}
	y = x
i:
	z = y
j:
	if z != 0 {
		f = c
		goto a
	}
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(K))) = -1
	*(*uint8)(unsafe.Add(a, uint32(b+25))) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(b+26))) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -1
	f = c
	goto a
w:
	ak = Fn11765(m, d)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = al
	goto x
y:
	z = 0
	goto j
A:
	z = 0
	goto j
q:
	as = Fn11765(m, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = at
	goto r
s:
	p = 0
	goto f
u:
	p = 0
	goto f
v:
	q = 0
	r = aa
	goto c
g:
	return
}
func Fn4432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, c, s, t, g, u, v, w, x, y, e, f, h, z, A int32
	var B, i, C, D, E, F, j, G, H, I, k, J, K, L, N, O int32
	var l, P, Q, R, S, T, n, U, V, W, X, Y, o, Z, aa, ab int32
	var p, ac, ad, ae, af, q, ag, b int32
	d = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	switch l1 {
	case 0:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 18, 19:
		b = d
		goto a
	case 14:
		goto d
	case 17:
		goto e
	case 20:
		goto f
	case 21:
		goto g
	default:
	}
	if l1 != 1000 {
		b = d
		goto a
	}
	s = Fn4339(m, c+11, l2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	w = u&251 | v<<2
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(w)
	b = 1
a:
	m.G0 = c + 16
	return b
e:
	X = Fn4339(m, c+11, l2)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	if X == 0 {
		b = d
		goto a
	}
	o = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Z ^ o
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+856))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+144))
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, p, 201, c+4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	if ae == 0 {
		b = o
		goto a
	}
	q = 0
	Fn4423(m, l0, q, 8978037, 478)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	b = q
	goto a
d:
	S = Fn4339(m, c+11, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		b = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	W = U&239 | V<<4
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(W)
	b = 1
	goto a
f:
	N = Fn4339(m, c+11, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N == 0 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	R = P&247 | Q<<3
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(R)
	b = 1
	goto a
g:
	H = Fn4338(m, c+12, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if H == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = J&254 | base.B2i32(K == 1073741824)
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(L)
	b = 1
	goto a
c:
	x = Fn4339(m, c+11, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		b = d
		goto a
	}
	e = 1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+11)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f == int32(uint32(h)>>(uint(e)%32))&e {
		b = e
		goto a
	}
	z = h&253 | f<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+856))
	D = *(*int32)(unsafe.Add(a, uint32(C)+192))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, i, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if E == 0 {
		b = e
		goto a
	}
	j = 0
	Fn4423(m, l0, j, 8978037, 410)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = j
		goto a
	}
b:
	return 0
}
func Fn4659(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, c, r, H, g, I, h, b, J, K, i, L, s, N, l, n int32
	var t, u, v, j, w, k, x, O, o, P, Q, p, R, S, y, T int32
	var U, z, A, B, C, V, W, d, D, X, Y, Z, E, q, e, f int32
	var aa, F, ab, ac int32
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(r-3) <= 4294967293 {
		goto f
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 8 {
		goto g
	}
	o = b
h:
	if o == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+4))
	z = 1
	A = h
	B = 3
	C = Q + 16
j:
	Fn9525(m, B, z, C, 0, A)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	Fn9524(m, 1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn9525(m, 1, g, g, g, g)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto b
	}
a:
	return
c:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(W-12)))
	if d == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch Y - 1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	Fn9533(m, 2, 9094659, 0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
d:
	if r == 1 {
		goto c
	}
	p = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto n
	}
	y = 2
	T = Fn9548(m, p, c+12, y)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto c
	}
	z = y
	A = p
	B = 9
	C = 0
	goto j
g:
	if b == 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if i == b {
		goto d
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if L&1 != 0 {
		goto o
	}
	v = i
p:
	j = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(j == b)
	if j == b {
		k = w
		goto e
	}
	if j != 0 {
		v = j
		goto p
	}
	k = w
e:
	x = k
q:
	if x != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	o = O
	goto h
o:
	s = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if s == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)+288))
	l = N
	n = s - 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(t == b)
	if t == b {
		k = u
		goto e
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto s
	}
	k = u
	goto e
r:
	x = 0
	goto q
i:
	Fn9525(m, 9, 1, 0, 18, h)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
n:
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
	goto c
k:
	D = 0
	Fn11869(m, D, 8915411, D)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
m:
	if d != 0 {
		goto t
	}
	q = 0
u:
	e = Fn27955(m, q)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	F = f + 16
	if e != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(e+F))) = uint8(ab)
	goto b
l:
	if d == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	E = Z
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	goto b
x:
	E = 7
	goto y
t:
	q = d + 32
	goto u
v:
	base.MemoryCopy(m, F, q, e)
	goto w
}
func Fn5646(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5348(m, l0, p, b, b+8, b+6, b+12)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4222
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
func Fn5649(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5311(m, l0, p, 9062544, b, b+8, b+6)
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
func Fn5659(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5309(m, l0, p, 9013264, b, b+8, b+6)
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
	Fn5932(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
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
func Fn5660(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5309(m, l0, p, 9013256, b, b+8, b+6)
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
	Fn5932(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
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
func Fn5661(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5311(m, l0, p, 9012764, b, b+8, b+6)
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
func Fn5662(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5311(m, l0, p, 9027387, b, b+8, b+6)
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
	Fn5929(m, l0, l1, f, R)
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
func Fn5670(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5309(m, l0, p, 9027520, b, b+8, b+6)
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
	Fn5932(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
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
	q = Fn5339(m, l0, p, 9090646, b, b+8, b+6)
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
func Fn5675(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5339(m, l0, p, 9090635, b, b+8, b+6)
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
func Fn5676(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5345(m, l0, p, 9064095, b, b+8, b+6)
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
func Fn5677(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5345(m, l0, p, 9064075, b, b+8, b+6)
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
func Fn5678(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5311(m, l0, p, 9013133, b, b+8, b+6)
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
func Fn5679(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5311(m, l0, p, 9013140, b, b+8, b+6)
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
func Fn5681(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5315(m, l0, p, 9013471, b, b+8, b+6)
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
	Fn5929(m, l0, l1, f, R)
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
func Fn5683(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5314(m, l0, p, 9090642, b, b+8, b+6)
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
	Fn5929(m, l0, l1, f, R)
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
func Fn5685(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5369(m, l0, p, 9101427, b, b+8, b+6)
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
	Fn5929(m, l0, l1, f, R)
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
func Fn5686(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5369(m, l0, p, 9101426, b, b+8, b+6)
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
	Fn5929(m, l0, l1, f, R)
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
func Fn5692(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5339(m, l0, p, 9124709, b, b+8, b+6)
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
func Fn5694(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5339(m, l0, p, 9076829, b, b+8, b+6)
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
func Fn5698(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5328(m, l0, p, 9118614, b, b+8, b+6)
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
func Fn5703(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5318(m, l0, p, 9019378, b, b+8, b+6)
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
func Fn5709(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5381(m, l0, p, b, b+8, b+6, b+12)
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
	Fn5945(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4238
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
func Fn5711(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5313(m, l0, p, 9106964, b, b+8, b+6)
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
func Fn5727(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5396(m, l0, p, 9107008, b, b+8, b+6)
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
	Fn5953(m, l0, l1, f, R)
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
func Fn5728(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5396(m, l0, p, 9106999, b, b+8, b+6)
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
	Fn5953(m, l0, l1, f, R)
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
func Fn5729(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5396(m, l0, p, 9029665, b, b+8, b+6)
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
	Fn5953(m, l0, l1, f, R)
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
func Fn5730(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5396(m, l0, p, 9029654, b, b+8, b+6)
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
	Fn5953(m, l0, l1, f, R)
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
func Fn5735(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5392(m, l0, p, 9019377, b, b+8, b+6)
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
	Fn5953(m, l0, l1, f, R)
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
	q = Fn5393(m, l0, p, b, b+8, b+6, b+12)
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
	Fn5980(m, l0, l1, f, R)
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
func Fn5741(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5395(m, l0, p, b, b+8, b+6, b+12)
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
	Fn5980(m, l0, l1, f, R)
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
func Fn5745(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5315(m, l0, p, 9011749, b, b+8, b+6)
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
func Fn5747(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5315(m, l0, p, 9011756, b, b+8, b+6)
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
func Fn5748(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5320(m, l0, p, 9029472, b, b+8, b+6)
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
	Fn5931(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4236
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
func Fn5749(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5320(m, l0, p, 9029484, b, b+8, b+6)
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
	Fn5931(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4236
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
func Fn5750(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5415(m, l0, p, 9107009, b, b+8, b+6)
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
func Fn5751(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5415(m, l0, p, 9029666, b, b+8, b+6)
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
func Fn5752(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5415(m, l0, p, 9107000, b, b+8, b+6)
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
func Fn5753(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5415(m, l0, p, 9029655, b, b+8, b+6)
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
func Fn5756(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5311(m, l0, p, 9119383, b, b+8, b+6)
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
func Fn5770(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5317(m, l0, p, 9076583, b, b+8, b+6)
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
	Fn5932(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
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
	q = Fn5317(m, l0, p, 9085632, b, b+8, b+6)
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
	q = Fn5312(m, l0, p, 9090922, b, b+8, b+6)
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
	q = Fn5314(m, l0, p, 9111323, b, b+8, b+6)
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
	Fn5932(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4228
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
func Fn5775(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5314(m, l0, p, 9012774, b, b+8, b+6)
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
func Fn5785(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5333(m, l0, p, 9106638, b, b+8, b+6)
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
func Fn5791(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5333(m, l0, p, 9106614, b, b+8, b+6)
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
func Fn5792(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5328(m, l0, p, 9118603, b, b+8, b+6)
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
func Fn5793(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5339(m, l0, p, 9076819, b, b+8, b+6)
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
func Fn5798(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5337(m, l0, p, 9013308, b, b+8, b+6)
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
func Fn5801(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5345(m, l0, p, 9014507, b, b+8, b+6)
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
func Fn5802(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5345(m, l0, p, 9073132, b, b+8, b+6)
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
	q = Fn5338(m, l0, p, 9082827, b, b+8, b+6)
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
func Fn5813(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5338(m, l0, p, 9134866, b, b+8, b+6)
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
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var U, b, V, j, W, X, p, Y, c, q, Z, g, aa, r, ab, k int32
	var s, t, l, n, u, v, ac, w, x, y, z, A, B, C, d, e int32
	var D, E, ad, F, G, ae, H, I, af, J, K, ag, L, N, o, ah int32
	var O, ai, aj, P, ak, h, Q, al, i, am, an, ao, ap, f, aq, ar int32
	var R, as, S, at, T, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, aH int32
	var aI, aJ, aK, aL, aM int64
	_ = az
	U = m.G0
	b = U - 16
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = V - 83312
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W)+120)))
	if X == 1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c <= 0 {
		goto g
	}
	g = Fn9485(m, c<<4)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if uint32(ab) < uint32(c) {
		o = -1
		goto c
	}
	k = 0
	if c == k {
		o = k
		goto c
	}
	s = r + 48
	t = c & 3
	if t == 0 {
		goto h
	}
	l = g
	n = s
	u = t
i:
	aI = *(*int64)(unsafe.Add(a, uint32(n)))
	v = 8
	ac = *(*int32)(unsafe.Add(a, uint32(n+v)))
	*(*int32)(unsafe.Add(a, uint32(l+v))) = ac
	*(*int64)(unsafe.Add(a, uint32(l))) = aI
	w = 16
	x = n + w
	y = l + w
	z = u - 1
	if z != 0 {
		l = y
		n = x
		u = z
		goto i
	}
	A = y
	B = x
	C = c & -4
j:
	if uint32(c) < 4 {
		o = k
		goto c
	}
	d = A
	e = B
	D = C
k:
	aJ = *(*int64)(unsafe.Add(a, uint32(e)))
	E = 8
	ad = *(*int32)(unsafe.Add(a, uint32(e+E)))
	*(*int32)(unsafe.Add(a, uint32(d+E))) = ad
	*(*int64)(unsafe.Add(a, uint32(d))) = aJ
	F = 16
	aK = *(*int64)(unsafe.Add(a, uint32(e+F)))
	G = 24
	ae = *(*int32)(unsafe.Add(a, uint32(e+G)))
	*(*int32)(unsafe.Add(a, uint32(d+G))) = ae
	*(*int64)(unsafe.Add(a, uint32(d+F))) = aK
	H = 32
	aL = *(*int64)(unsafe.Add(a, uint32(e+H)))
	I = 40
	af = *(*int32)(unsafe.Add(a, uint32(e+I)))
	*(*int32)(unsafe.Add(a, uint32(d+I))) = af
	*(*int64)(unsafe.Add(a, uint32(d+H))) = aL
	J = 48
	aM = *(*int64)(unsafe.Add(a, uint32(e+J)))
	K = 56
	ag = *(*int32)(unsafe.Add(a, uint32(e+K)))
	*(*int32)(unsafe.Add(a, uint32(d+K))) = ag
	*(*int64)(unsafe.Add(a, uint32(d+J))) = aM
	L = -64
	N = D - 4
	if N != 0 {
		d = d - L
		e = e - L
		D = N
		goto k
	}
	o = k
c:
	if o == -1 {
		goto l
	}
	O = Fn5837(m, j, g)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if O < 0 {
		goto m
	}
	P = c - 1
	Fn5440(m, b, P, l2, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if c != 1 {
		goto n
	}
o:
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = Fn5909(m, j, O, au, av, -1)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw < 0 {
		goto p
	}
	Fn5953(m, l0, l1, j, 0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, aF)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	p = 0
	Fn8924(m, p, 2, 8854041, p)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
		goto b
	}
a:
	return
g:
	q = 0
	Fn8924(m, q, 2, 8851195, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	A = g
	B = s
	C = c
	goto j
l:
	Fn9438(m, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	Fn9438(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	h = g + 16
	Q = P
q:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(h+8))))
	if al == 6 {
		goto r
	}
	ao = Fn11646(m, h)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	f = ao
e:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn5441(m, b, f+16, aq)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R&64 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	S = as - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		goto d
	}
	if R&128 != 0 {
		goto s
	}
	Fn9438(m, f)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
d:
	T = Q - 1
	if T != 0 {
		h = h + 16
		Q = T
		goto q
	}
	goto o
r:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if am&64 != 0 {
		f = i
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = an + 1
	f = i
	goto e
s:
	Fn27978(m, f)
	a = m.M
	goto d
p:
	ay = *(*int32)(unsafe.Add(a, _consts[14]))
	az = Fn9980(m, ay, 8850857, 0)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, aB)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn9438(m, g)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5883(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5311(m, l0, p, 9076824, b, b+8, b+6)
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
func Fn5890(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn5409(m, l0, p, b, b+8, b+6, b+12)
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
	Fn5965(m, l0, l1, f, R)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 4261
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
func Fn6106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, c, w, x, h, j, k, y, z, l, A, n, B, o, C, D int32
	var p, E, F, i, G, H, b, d, I, J, K, e, L, N, f, O int32
	var q, r, s, t, P, Q, R, g, S, u int32
	v = m.G0
	c = v - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if j == 0 {
		goto f
	}
	n = h + 32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+40)))
	switch B {
	case 0:
		goto g
	default:
		p = n
	case 10:
		goto h
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn6107(m, c+8, E, j, 9355702)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i != 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	g = R
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S&64 != 0 {
		goto k
	}
	u = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
b:
	m.G0 = c + 16
	return
e:
	Fn9523(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto b
	}
a:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if k != 0 {
		goto m
	}
n:
	l = 0
	Fn11869(m, l, 8491073, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
m:
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	if y == z {
		goto b
	}
	goto n
h:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	p = D + 8
	goto i
g:
	o = 0
	Fn11869(m, o, 8656224, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(i+G)+16)) = uint8(H)
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(I) <= uint32(d) {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if J&64 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K != 1 {
		goto d
	}
	e = Fn9490(m, b, 1, d, 24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N & -513
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = e
	goto c
o:
	g = b
	goto c
d:
	f = Fn9485(m, d&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(q) {
		goto p
	}
	r = q
q:
	s = r + 1
	if s != 0 {
		goto r
	}
s:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P&64 == 0 {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = f
	goto c
p:
	r = d
	goto q
r:
	t = 16
	base.MemoryCopy(m, f+t, b+t, s)
	goto s
t:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q - 1
	goto u
k:
	u = 6
	goto l
}
func Fn6125(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, c, i, x, y, j, z, A, B, C, D int32
	var E, d, F, G, k, l, n, H, g, o, I, e, J, p, K, L int32
	var N, q, O, P, Q, R, S, f, h, T, r, U int32
	var V int64
	_, _ = C, R
	s = m.G0
	b = s - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 40
	u = Fn9560(m, t, 8389284, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if c == 0 {
		goto e
	}
	A = Fn9565(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto a
	}
	C = 25636348
	D = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, _consts[17])) = c
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn11579(m, c, E, 3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[17])) = D
	if d != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if q != 0 {
		f = q
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	R = Fn10001(m, Q, 0, 8440368, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
b:
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if i != 0 {
		goto g
	}
h:
	j = 0
	Fn11869(m, j, 8491073, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
g:
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	y = *(*int32)(unsafe.Add(a, _consts[15]))
	if x == y {
		goto a
	}
	goto h
c:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if r&65280 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	goto a
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if G != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p != 0 {
		f = p
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	Fn11869(m, 0, 8656385, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k&65280 == 0 {
		e = d
		goto d
	}
	if k&255 == 10 {
		goto j
	}
	g = d
k:
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I + 1
	e = g
d:
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l1))) = V
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = l + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if H == 0 {
		e = n
		goto d
	}
	g = n
	goto k
}
func Fn6239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, l, n, E, F, o, G, f, H, I, J, c int32
	var K, g, L, N, p, h, q, r, O, i, s, t, P, e, d, Q int32
	var j, k, u, v, w, x, R, S, y, T, U, z, V int32
	_ = R
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(D-16)))
	if l == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if f == 0 {
		goto e
	}
	H = Fn11253(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == 0 {
		goto b
	}
	c = f
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	g = (K - 1) & 255
	if 2 < uint32(g) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[18])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))))
	p = L
	h = N
h:
	q = c + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		goto i
	}
	i = h
j:
	s = c + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		goto k
	}
	e = i
l:
	d = Fn9485(m, e&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(q)))
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	if k != 0 {
		goto m
	}
	u = 9355702
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if k != 0 {
		goto o
	}
	v = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if j != 0 {
		goto q
	}
	w = 9355702
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if j != 0 {
		goto s
	}
	x = 9355702
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	R = Fn9111(m, d+16, e+1, 8558473, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Fn27955(m, y)
	a = m.M
	Fn9576(m, l1, y, T, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	z = c + 16
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if V != 0 {
		c = z
		goto f
	}
b:
	m.G0 = b + 32
	return
c:
	Fn9523(m)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n != 0 {
		goto u
	}
v:
	o = 0
	Fn11869(m, o, 8491073, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
u:
	E = *(*int32)(unsafe.Add(a, uint32(n)+16))
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	if E == F {
		goto b
	}
	goto v
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto b
g:
	p = 8593245
	h = 5
	goto h
i:
	O = Fn27955(m, r)
	a = m.M
	i = O + h + 1
	goto j
k:
	P = Fn27955(m, t)
	a = m.M
	e = P + i + 1
	goto l
m:
	u = k
	goto n
o:
	v = 9298503
	goto p
q:
	w = j
	goto r
s:
	x = 9298503
	goto t
}
func Fn6408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, h, i, o, p, j, B, q, k, r, l, s int32
	var C, D, E, t, F, G, d, e, c, f, n, H, I, J, K, L int32
	var N, u, O, P, Q, R, v, S, T, U, V, W, X, Y, Z, aa int32
	var ab, ac, g, ad, w int32
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	z = Fn9560(m, y, 9287431, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = h - 72
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if o != 0 {
		goto e
	}
f:
	j = 0
	Fn11869(m, j, 8893834, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = j
g:
	k = *(*int32)(unsafe.Add(a, uint32(h-44)))
	if k != 0 {
		goto h
	}
	d = q
i:
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
e:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		q = p
		goto g
	}
	goto f
j:
	e = *(*int32)(unsafe.Add(a, uint32(h-68)))
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto l
	}
	if f == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if S != 9 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+60))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, c, 0, T)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	g = W
m:
	if g == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ad&64 != 0 {
		goto o
	}
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != 0 {
		goto q
	}
r:
	s = 0
	Fn11869(m, s, 8893834, s)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto k
s:
	if uint32(k) <= 3 {
		goto t
	}
	t = l
u:
	F = Fn6401(m, i, t, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto i
q:
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	if l != 0 {
		goto s
	}
	goto r
t:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))))
	E = *(*int32)(unsafe.Add(a, uint32(l+D)))
	t = E
	goto u
l:
	if f == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if H != 9 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+60))
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32, int32) int32)(m, n, c, 0, I)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	v = L
v:
	if v == -1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	u = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = *(*int32)(unsafe.Add(a, uint32(O)+8))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, c, d, u, u)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	v = Q
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
c:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, d, 0, Y)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = ab
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	w = 6
	goto p
}
func Fn6511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, k, z, e int32
	var a8, A, B, C, D, a9, l, f, ba, c, E, bb, F, bc, G, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, H, n, I, J, K, L, N int32
	var o, p, q, O, P, Q, R, S, T, U, V, g, W, X, h, Y int32
	var Z, i, aa, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, r, s, az, aA int32
	var aB, aC, aD, aE, aF, aG, t, u, aH, aI, aJ, aK, aL, aM, aN, v int32
	var w, aO, aP, aQ, aR, aS, aT, x, y, aU, aV, bn, bo, aW, bp, bq int32
	var br, bs, bt, bu int32
	var bv int64
	_ = br
	d = m.G0
	b = d + -64
	m.G0 = b
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d+-28))) = d + -16
	*(*int32)(unsafe.Add(a, uint32(d+-32))) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d + -24
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d + -20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + -8
	aY = Fn9560(m, aX, 8509548, d+-48)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if aY == -1 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a2 != 24 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a5 != 32 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = k&-8 + 24
	if uint32(z) < uint32(k) {
		goto g
	}
	e = Fn9485(m, z)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	A = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	B = 16
	C = e + B
	D = C + k
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(A)
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(b)+44)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ba = m.G0
	c = ba - 32
	m.G0 = c
	E = 12
	bb = *(*int32)(unsafe.Add(a, uint32(l+E)))
	F = 8
	bc = *(*int32)(unsafe.Add(a, uint32(l+F)))
	G = 4
	bd = *(*int32)(unsafe.Add(a, uint32(l+G)))
	be = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(f+24)))
	bg = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bh = *(*int32)(unsafe.Add(a, uint32(f+B)))
	bi = *(*int32)(unsafe.Add(a, uint32(f+E)))
	bj = *(*int32)(unsafe.Add(a, uint32(f+F)))
	bk = *(*int32)(unsafe.Add(a, uint32(f+G)))
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	H = bl
	n = bm
	I = 857760878
	J = 1634760805
	K = 2036477234
	L = bb
	N = bd
	o = bi
	p = bj
	q = bk
	O = be
	P = bf
	Q = bh
	R = 1797285236
	S = bc
	T = bg
	U = 10
h:
	V = n + J
	g = 16
	W = base.I32_rotl(H^V, g)
	X = W + Q
	h = 12
	Y = base.I32_rotl(X^n, h)
	Z = Y + V
	i = 8
	aa = base.I32_rotl(Z^W, i)
	ab = aa + X
	j = 7
	ac = base.I32_rotl(ab^Y, j)
	ad = o + R
	ae = base.I32_rotl(L^ad, g)
	af = ae + O
	ag = base.I32_rotl(af^o, h)
	ah = ag + ad
	ai = ac + ah
	aj = K + p
	ak = base.I32_rotl(S^aj, g)
	al = ak + P
	am = base.I32_rotl(al^p, h)
	an = am + aj
	ao = base.I32_rotl(an^ak, i)
	ap = base.I32_rotl(ai^ao, g)
	aq = I + q
	ar = base.I32_rotl(N^aq, g)
	as = ar + T
	at = base.I32_rotl(as^q, h)
	au = at + aq
	av = base.I32_rotl(au^ar, i)
	aw = av + as
	ax = ap + aw
	ay = base.I32_rotl(ax^ac, h)
	r = ay + ai
	s = base.I32_rotl(r^ap, i)
	az = s + ax
	aA = base.I32_rotl(ae^ah, i)
	aB = aA + af
	aC = base.I32_rotl(aB^ag, j)
	aD = aC + an
	aE = base.I32_rotl(aD^av, g)
	aF = aE + ab
	aG = base.I32_rotl(aF^aC, h)
	t = aG + aD
	u = base.I32_rotl(t^aE, i)
	aH = u + aF
	aI = al + ao
	aJ = base.I32_rotl(aI^am, j)
	aK = aJ + au
	aL = base.I32_rotl(aK^aa, g)
	aM = aL + aB
	aN = base.I32_rotl(aM^aJ, h)
	v = aN + aK
	w = base.I32_rotl(v^aL, i)
	aO = w + aM
	aP = base.I32_rotl(at^aw, j)
	aQ = aP + Z
	aR = base.I32_rotl(aQ^aA, g)
	aS = aR + aI
	aT = base.I32_rotl(aS^aP, h)
	x = aT + aQ
	y = base.I32_rotl(x^aR, i)
	aU = y + aS
	aV = U - 1
	if aV != 0 {
		H = w
		n = base.I32_rotl(az^ay, j)
		I = v
		J = x
		K = t
		L = y
		N = u
		o = base.I32_rotl(aH^aG, j)
		p = base.I32_rotl(aO^aN, j)
		q = base.I32_rotl(aU^aT, j)
		O = aO
		P = aU
		Q = aH
		R = r
		S = s
		T = az
		U = aV
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c+28))) = y
	*(*int32)(unsafe.Add(a, uint32(c+24))) = s
	*(*int32)(unsafe.Add(a, uint32(c+20))) = u
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	*(*int32)(unsafe.Add(a, uint32(c+8))) = t
	*(*int32)(unsafe.Add(a, uint32(c+4))) = v
	bn = Fn27449(m, C, a9, bv, l+16, 0, c)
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(bt)
b:
	m.G0 = b - -64
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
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
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn6476(m, a0)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	goto b
e:
	a3 = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn9536(m, a3, 2, 8748975, 0)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	goto b
f:
	a6 = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn9536(m, a6, 3, 8747333, 0)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	goto b
i:
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aW&64 != 0 {
		goto c
	}
	if aW&128 != 0 {
		goto j
	}
	Fn9438(m, e)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
c:
	bq = *(*int32)(unsafe.Add(a, _consts[21]))
	br = Fn9980(m, bq, 8590594, 0)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	goto b
j:
	Fn27978(m, e)
	a = m.M
	goto c
}
func Fn7216(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, L, d, w, x, N, j, y, O, k, P, z, A, Q, R, l int32
	var n, o, p, S, T, B, U, V, W, X, Y, q, C, Z, c, D int32
	var E, i, aa, ab, ac, F, g, G, H, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, e, am, r, an, ao, ap, I, aq, b, ar, f, s, as, t int32
	var at, J, au, u, v, K int32
	h = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(w-3) <= 4294967293 {
		goto i
	}
	j = l0 + 48
	y = 9
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if O != 7 {
		goto j
	}
	if w == 1 {
		goto d
	}
	k = l0 - -64
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if P == 4 {
		goto k
	}
	A = 2
	Q = Fn9548(m, k, d+12, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto l
	}
	l = k
	n = A
	o = y
	p = 0
e:
	Fn9525(m, o, n, 0, p, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = d + 16
	return
d:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+24))
	X = Fn11256(m, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if C == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c = Z
	D = 0
	E = C
	i = h
m:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if aa&4 != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = ac
	g = ab
	G = i
	H = c + 24
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ad != 0 {
		goto p
	}
q:
	K = E - 1
	if K != 0 {
		c = H
		D = g
		E = K
		i = G
		goto m
	}
	goto b
f:
	if uint32(B) < 2 {
		goto d
	}
	Fn9533(m, 2, 9059140, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = T
	goto f
i:
	x = 1
	Fn9524(m, x, 2)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		l = h
		n = h
		o = x
		p = 0
		goto e
	}
a:
	return
j:
	l = j
	n = 1
	o = y
	p = 6
	goto e
k:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	B = z
	goto f
n:
	F = i
	g = D
	G = i + 1
	H = c + 16
	goto o
p:
	if g == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ah == 1 {
		goto s
	}
	ak = Fn11703(m, g, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = ak
t:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11285(m, am, e, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ao&64 != 0 {
		b = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	I = ap - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		b = r
		goto c
	}
	Fn9438(m, e)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	b = r
c:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if ar == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if as != 10 {
		goto u
	}
	if s != 1 {
		goto v
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(f)+12))
	J = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if J&65280 == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	u = au
	v = t
h:
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
g:
	goto q
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = Fn11299(m, ae, F, c)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	b = af
	goto c
s:
	ai = Fn11704(m, g)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = ai
	goto t
u:
	u = s
	v = f
	goto h
v:
	u = s
	v = f
	goto h
}
func Fn7347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, F, b, i, u, G, g, H, v, w, I, x, h, y, J, K int32
	var c, z, A, B, C, D, L, j, k, N, O, E, P, Q, l, n int32
	var o, p, q, r, s, R, S, T, U, t, d, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	var e int64
	f = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(i-4) <= 4294967292 {
		goto j
	}
	g = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x != 0 {
		h = x
		goto d
	}
	c = 0
l:
	z = 1
	if i == z {
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 3 {
		j = z
		goto e
	}
	B = 2
	if A != B {
		goto n
	}
	j = 0
e:
	if i != 3 {
		goto b
	}
	k = l0 + 80
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if N == 4 {
		goto o
	}
	E = 3
	P = Fn9548(m, k, b+44, E)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	l = k
	n = 0
	o = E
f:
	p = 9
	q = l
	r = n
	s = o
g:
	Fn9525(m, p, s, 0, r, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
h:
	m.G0 = b + 48
	return
c:
	d = b + 4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 == 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	X = Fn11253(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aa = Fn11388(m, b+4, 0, Z, t, l1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto r
	}
s:
	Fn11761(m, b+4)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto h
t:
	if j == 0 {
		t = 5672
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 0
	t = 5673
	goto c
i:
	Fn9538(m, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
b:
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 0 {
		goto t
	}
	goto i
m:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S == 0 {
		goto i
	}
	t = 5672
	goto c
j:
	u = 1
	Fn9524(m, u, 3)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		p = u
		q = f
		r = f
		s = f
		goto g
	}
a:
	return
d:
	y = 16
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = Fn27955(m, h+y)
	a = m.M
	if J == K {
		c = h
		goto l
	}
	l = g
	n = y
	o = 1
	goto f
k:
	v = 1
	w = Fn9542(m, g, v)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if w != 0 {
		h = w
		goto d
	}
	l = g
	n = 16
	o = v
	goto f
n:
	C = l0 - -64
	D = Fn9545(m, C, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if D != 2 {
		j = base.B2i32(D != 0)
		goto e
	}
	p = 9
	q = C
	r = B
	s = 2
	goto g
o:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	goto b
p:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
	goto q
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11314(m, ac)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto s
}
func Fn7417(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, H, b, p, I, q, J, K, g, L, N, O, P, r, s, t int32
	var u, h, v, Q, R, w, x, S, i, c, j, y, z, A, T, U int32
	var B, C, D, k, l, n, o, V, E, W, d, F, e, X, G, Y int32
	var Z int32
	f = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p&-2 != 2 {
		goto i
	}
	q = l0 + 48
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if J == 9 {
		goto j
	}
k:
	r = 1
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if s != 0 {
		goto l
	}
	t = 9
m:
	if s != 0 {
		goto n
	}
	u = 14
o:
	k = t
	l = q
	n = u
	o = r
d:
	Fn9525(m, k, o, 0, n, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
p:
	Fn9208(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	G = Fn9240(m, v, i+16, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn9211(m, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if G < 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto b
c:
	if e != 0 {
		goto p
	}
	goto e
f:
	if d <= 0 {
		goto e
	}
	if uint32(d) < uint32(c) {
		goto r
	}
	F = c
s:
	e = F
	goto c
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = W
	goto f
u:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	d = E
	goto f
i:
	Fn9524(m, 2, 3)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		k = 1
		l = f
		n = 0
		o = f
		goto d
	}
a:
	return
g:
	h = l0 - -64
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Q == 6 {
		goto v
	}
	w = 2
	x = Fn9542(m, h, w)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if x != 0 {
		i = x
		goto h
	}
	B = h
	C = 4
	D = w
w:
	k = 9
	l = B
	n = C
	o = D
	goto d
j:
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == L {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[24]))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if N == O {
		goto g
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto k
l:
	t = r
	goto m
n:
	u = 0
	goto o
h:
	c = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if p == 2 {
		e = c
		goto c
	}
	j = l0 + 80
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y == 4 {
		goto u
	}
	z = 1
	if y == z {
		goto x
	}
	A = 3
	T = Fn9548(m, j, b+12, A)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T != 0 {
		goto t
	}
	B = j
	C = z
	D = A
	goto w
v:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	i = R
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = c
	goto c
r:
	F = d
	goto s
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn7861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, G, ao, z, ap, aq, H, I, ar, A, B, as, at, J, K, au int32
	var q, L, N, O, P, Q, av, r, R, c, s, f, d, S, T, U int32
	var V, W, e, X, Y, aw, g, Z, aa, l, t, ab, ac, ad, ae, ax int32
	var ay, b, u, v, af, w, az, aA, aB, aC, ag, aD, h, aE, i, ah int32
	var ai, x, aj, j, k, n, aF, ak, aG, o, p, aH, al, aI, am, an int32
	var C, D, E, F, aJ int32
	y = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G&-2 != 2 {
		goto h
	}
	z = l0 + 48
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ap == 6 {
		goto i
	}
	H = 1
	I = Fn9542(m, z, H)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if I == 0 {
		am = z
		an = H
		goto f
	}
	A = I
j:
	B = l0 - -64
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if as == 6 {
		goto k
	}
	J = 2
	K = Fn9542(m, B, J)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if K == 0 {
		am = B
		an = J
		goto f
	}
	q = K
l:
	if G == 2 {
		r = 0
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 3 {
		r = 1
		goto c
	}
	N = 2
	if L != N {
		goto m
	}
	r = 0
c:
	R = 16
	c = A + R
	s = q + R
	f = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if d != 0 {
		goto n
	}
	aj = c
o:
	j = aj
d:
	if j == 0 {
		goto p
	}
	k = j - c
	if r != 0 {
		goto q
	}
	o = f - k
	p = Fn9485(m, o&-8+24)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 94489280513
	al = p + 16
	if o != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(o+al))) = uint8(aI)
	return
e:
	Fn9525(m, F, E, 0, D, C)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	return
h:
	Fn9524(m, 2, 3)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		C = y
		D = y
		E = y
		F = 1
		goto e
	}
a:
	return
f:
	C = am
	D = 4
	E = an
	F = 9
	goto e
i:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	A = aq
	goto j
k:
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	q = at
	goto l
t:
	r = base.B2i32(Q != 0)
	goto c
m:
	O = 3
	P = l0 + 80
	Q = Fn9545(m, P, O)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if Q != 2 {
		goto t
	}
	C = P
	D = N
	E = O
	F = 9
	goto e
n:
	if uint32(f) < uint32(d) {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[25]))))
	U = base.I32_extend8_s(T)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[26]))))
	W = base.I32_extend8_s(V)
	e = Fn27941(m, c, W, f)
	a = m.M
	if V != T {
		goto u
	}
	g = 0
v:
	if uint32(e) < uint32(g) {
		goto w
	}
	Z = g
x:
	if e != 0 {
		goto y
	}
	aa = g
z:
	if g != 0 {
		goto A
	}
	l = e
B:
	if d == 1 {
		goto C
	}
	if l == 0 {
		goto b
	}
	t = c + f - d
	if uint32(t) < uint32(l) {
		goto b
	}
	ab = q + 17
	ac = ab + d - 2
	ad = d - 1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(s+ad))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[26]))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[25]))))
	b = l
	u = g
	v = e
D:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+ad))))
	if base.B2i32(af != ax)&base.B2i32(af != ay) != 0 {
		goto g
	}
	if uint32(ac) <= uint32(ab) {
		goto E
	}
	w = 1
F:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(s+w))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[26]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(w+b))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[26]))))
	if aA != aC {
		goto g
	}
	ag = w + 1
	if uint32(s+ag) < uint32(ac) {
		w = ag
		goto F
	}
	j = b
	goto d
b:
	aj = 0
	goto o
u:
	if e != 0 {
		goto G
	}
	X = f
H:
	if d == 1 {
		goto I
	}
	Y = f
J:
	aw = Fn27941(m, c, U, Y)
	a = m.M
	g = aw
	goto v
G:
	X = e - c
	goto H
I:
	Y = X
	goto J
w:
	Z = e
	goto x
y:
	aa = Z
	goto z
A:
	l = aa
	goto B
C:
	j = l
	goto d
g:
	if b == v {
		goto K
	}
	h = v
L:
	if b == u {
		goto M
	}
	i = u
N:
	if uint32(h) < uint32(i) {
		goto O
	}
	ah = i
P:
	if h != 0 {
		goto Q
	}
	ai = i
R:
	if i != 0 {
		goto S
	}
	x = h
T:
	if x == 0 {
		goto b
	}
	if uint32(x) <= uint32(t) {
		b = x
		u = i
		v = h
		goto D
	}
	goto b
E:
	j = b
	goto d
K:
	aD = Fn27941(m, v+1, W, t-b)
	a = m.M
	h = aD
	goto L
M:
	aE = Fn27941(m, u+1, U, t-b)
	a = m.M
	i = aE
	goto N
O:
	ah = h
	goto P
Q:
	ai = ah
	goto R
S:
	x = ai
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
q:
	n = Fn9485(m, k&-8+24)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	ak = n + 16
	if k != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	aG = 0
	*(*uint8)(unsafe.Add(a, uint32(k+ak))) = uint8(aG)
	return
U:
	base.MemoryCopy(m, ak, c, k)
	goto V
r:
	base.MemoryCopy(m, al, j, o)
	goto s
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32) int32 {
	a := m.M
	var B, e, o, C, b, d, D, E, F, G, p, H, I, J, q, K int32
	var g, L, r, h, s, N, O, i, P, Q, t, u, j, v, R, S int32
	var k, f, l, n, w, T, x, y, U, V, W, c int32
	var z, X, Y, A int64
	_ = P
	B = m.G0
	e = B - 4240
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto f
	}
	b = 0
g:
	d = -1
	D = Fn8907(m, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		c = d
		goto b
	}
	F = Fn8905(m, l1, e+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto h
	}
	I = Fn9261(m, e+144, 2, e, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	if l6&1073741824 != 0 {
		goto j
	}
	t = e + 144
	u = 0
	if b == u {
		k = u
		goto c
	}
	j = b + 8
	if -3 < l4 {
		goto k
	}
	v = 0
l:
	if v == 0 {
		goto m
	}
	R = Fn27626(m, t, 0, l3, l4, 25525128, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
c:
	if k == 0 {
		c = d
		goto b
	}
	f = k
	l = l6
n:
	if 0 <= l5 {
		goto o
	}
	A = Fn27567(m, b, l2, f, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	if 0 <= A {
		goto d
	}
	Fn27633(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	c = d
b:
	m.G0 = e + 4240
	return c
f:
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	b = C
	goto g
a:
	return 0
h:
	p = 0
	Fn8924(m, p, 2, 8395825, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	c = d
	goto b
i:
	q = 0
	Fn8924(m, q, 2, 8395825, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = d
	goto b
j:
	g = Fn27895(m, e+144, 8990680)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if g == 0 {
		c = d
		goto b
	}
	r = 0
	if b == r {
		i = r
		goto e
	}
	h = b + 8
	if -3 < l4 {
		goto p
	}
	s = 0
q:
	if s == 0 {
		goto r
	}
	N = Fn27626(m, 0, g, l3, l4, 25525076, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	i = N
e:
	if i != 0 {
		goto s
	}
	P = Fn27885(m, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	c = d
	goto b
p:
	s = g
	goto q
r:
	if h != 0 {
		goto t
	}
u:
	i = 0
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	goto u
s:
	f = i
	l = l6 & -1073741825
	goto n
k:
	v = t
	goto l
m:
	if j != 0 {
		goto v
	}
w:
	k = 0
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 18
	goto w
d:
	if b != 0 {
		goto x
	}
y:
	c = 0
	goto b
o:
	z = base.I64_extend_i32_u(l5)
	if f != 0 {
		goto z
	}
A:
	n = b + 8
	if n != 0 {
		goto B
	}
C:
	y = -1
D:
	if 0 <= y {
		goto d
	}
	Fn27633(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = d
	goto b
E:
	w = 0
	Y = Fn27572(m, b, z, w, f, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if Y == -1 {
		goto F
	}
	x = w
G:
	y = x
	goto D
z:
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint64(z) < uint64(X) {
		goto E
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = 18
	goto C
F:
	x = -1
	goto G
x:
	Fn27550(m, b+8)
	a = m.M
	goto y
}
func Fn9289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, f, i, j, k, c, p, q, r, s, t, u, v, w, l int32
	var x, d, y, z, A, B, C, D, E, F, g, G, H, I, J, n int32
	var K, L, N, O, P, Q, R, e, S, h, T int32
	var U int64
	o = m.G0
	b = o - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i | 128
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	j = 3
	if (l1-j)&-3 != 0 {
		goto e
	}
	k = j
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	c = Fn9460(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(q)
	U = *(*int64)(unsafe.Add(a, _consts[27]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = r
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = Fn10034(m, s, c, b - -64, 1, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	d = -1
	if t == d {
		goto g
	}
	C = Fn11659(m, b - -64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		e = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[23]))
	F = *(*int32)(unsafe.Add(a, _consts[24]))
	g = Fn11504(m, b - -64, 8701267, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	if l0 == g {
		goto i
	}
	Q = Fn9138(m, g, l1, l2, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	e = Q
b:
	Fn11796(m, b - -64)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = e
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T&-129 | i&128
	m.G0 = b + 80
	return h
e:
	k = 0
	goto f
a:
	return 0
g:
	if l2 == 0 {
		h = d
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9288796, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = d
	goto d
h:
	if l2 == 0 {
		e = d
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	n = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + n
	Fn9216(m, l0, 0, 2, 1, 77, 8868201, b+n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = d
	goto b
i:
	if l2 == 0 {
		e = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 16
	Fn9216(m, l0, 0, 2, 1, 77, 8769894, b+32)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = d
	goto b
}
func Fn9694(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, p, c, K, d, L, N, q, O, r, s, t, u, P, Q int32
	var R, S, T, e, v, f, U, g, V, W, w, X, x, y, z, A int32
	var Y, Z, aa, ab, h, B, i, ac, j, ad, ae, C, af, D, E, F int32
	var G, ag, ah, ai, H, aj, ak, al, k, am, l, an, n, ao, ap, aq int32
	var I, o, ar, as int32
	var at, au int64
	_, _, _, _ = L, V, ad, ao
	J = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if J != 0 {
		goto b
	}
c:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if T != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = B + 3
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(i) < uint32(ac) {
		D = h
		E = i
		F = B
		goto g
	}
	j = i
h:
	ad = Fn11736(m, l0, j, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = C
	E = j
	F = af
g:
	G = D + F
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	*(*uint8)(unsafe.Add(a, uint32(G)+18)) = uint8(ag)
	ah = int32(*(*uint16)(unsafe.Add(a, _consts[32])))
	*(*uint16)(unsafe.Add(a, uint32(G)+16)) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = E
	H = 1
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	Fn9692(m, l0, aj, l2+H)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9693(m, l0, l2)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto i
	}
	n = H
j:
	ao = Fn11736(m, l0, n, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aq
	o = n
k:
	ar = 125
	*(*uint8)(unsafe.Add(a, uint32(I+o+15))) = uint8(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = o
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = p + 9
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(K) {
		r = b
		s = c
		t = p
		goto m
	}
	d = c
n:
	L = Fn11736(m, l0, d, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	O = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = q
	s = d
	t = O
m:
	u = r + t
	P = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(P)
	at = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = at
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = s
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn9699(m, l0, R, l2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
l:
	d = 9
	goto n
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto o
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = v + 12
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(f) < uint32(U) {
		x = e
		y = f
		z = v
		goto p
	}
	g = f
q:
	V = Fn11736(m, l0, g, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(w)+12))
	x = w
	y = g
	z = X
p:
	A = x + z
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = Y
	au = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = au
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = y
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Fn9688(m, l0, aa, 0, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto e
o:
	g = 12
	goto q
f:
	j = 3
	goto h
i:
	am = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = am + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(an) {
		I = k
		o = l
		goto k
	}
	n = l
	goto j
}
func Fn9925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, f, c, r, s, b, t, u, v, w, g, h, i, d, j int32
	var x, y, z, A, B, k, C, l, n, o, D, E, F, G, H, p int32
	var I, J, K int32
	var L, N, O, P, Q, R int64
	q = m.G0
	e = q - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	s = *(*int32)(unsafe.Add(a, _consts[35]))
	b = Fn9870(m, c, r, e+15, 1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 24 {
		goto e
	}
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(f)+2)))
	if v == 2 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if w != 24 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(c)+16))
	Q = *(*int64)(unsafe.Add(a, uint32(c+24)))
	R = *(*int64)(unsafe.Add(a, uint32(c+32)))
	if P^5497013113154920287|(Q^6869199174917640773)|(R^6872304213117257295) != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[36]))
	if g != 0 {
		i = g
		goto d
	}
a:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	D = Fn9871(m, l0+8, b, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	if D != 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[37]))
	Fn9927(m, l0, b, (o^-1)&base.B2i32(J != 0), l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
b:
	m.G0 = e + 16
	return
d:
	d = i
h:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if j != 132 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+8+l<<2)))
	if n != 0 {
		d = n
		goto h
	}
	goto a
j:
	h = *(*int32)(unsafe.Add(a, _consts[36]))
	if h == 0 {
		goto a
	}
	i = h
	goto d
c:
	return
e:
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	N = *(*int64)(unsafe.Add(a, uint32(b+24)))
	O = *(*int64)(unsafe.Add(a, uint32(b+32)))
	if L^5497013113154920287|(N^6869199174917640773)|(O^6872304213117257295) == 0 {
		goto j
	}
	goto f
i:
	if j != 281 {
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	goto b
g:
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	p = H - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn10221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, c, p, q, G, H, I, r, J, K, d, e, L, N int32
	var g, O, s, h, i, j, t, u, v, k, w, l, P, Q, f, R int32
	var x, S, y, T, U, V, z, W, A, X, Y, Z, aa, ab, ac, B int32
	var C, ad, ae, af, D int32
	var ag, ah, ai, aj, n, o float64
	_ = ab
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + F
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != I {
		goto c
	}
f:
	return l1 + 56
g:
	return D
c:
	ab = 25491588
	ac = *(*int32)(unsafe.Add(a, _consts[38]))
	B = ac - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ad != 1 {
		D = C
		goto g
	}
	ae = Fn10119(m, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
b:
	Z = Fn10216(m, l0, l1, c, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Z
	goto g
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if L <= 57 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != O {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto s
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if R == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	y = S - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if V == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto u
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	aj = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ai
	o = aj
	goto e
k:
	switch p - 5 {
	case 0:
		goto t
	case 1:
		goto o
	default:
		goto b
	}
l:
	if q != 5 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(G)
	o = ag
	goto e
u:
	if r != 4 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ah
	o = base.F64_convert_i32_s(J)
	goto e
v:
	P = Fn11707(m, d, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto d
p:
	N = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if N < 58 {
		goto v
	}
	goto q
s:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto r
	}
	l = h
	goto h
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, c, p, q, G, H, I, r, J, K, d, e, L, N int32
	var g, O, s, h, i, j, t, u, v, k, w, l, P, Q, f, R int32
	var x, S, y, T, U, V, z, W, A, X, Y, Z, aa, ab, ac, B int32
	var C, ad, ae, af, D int32
	var ag, ah, ai, aj, n, o float64
	_ = ab
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + F
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != I {
		goto c
	}
f:
	ab = 25491588
	ac = *(*int32)(unsafe.Add(a, _consts[38]))
	B = ac - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ad != 1 {
		D = C
		goto g
	}
	ae = Fn10119(m, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
g:
	return D
b:
	Z = Fn10216(m, l0, l1, c, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Z
	goto g
c:
	return l1 + 56
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if L <= 57 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != O {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto s
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if R == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	y = S - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if V == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	if f != 0 {
		goto f
	}
	goto c
e:
	if base.F64_eq(o, n) != 0 {
		goto f
	}
	goto c
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto u
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	aj = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ai
	o = aj
	goto e
k:
	switch p - 5 {
	case 0:
		goto t
	case 1:
		goto o
	default:
		goto b
	}
l:
	if q != 5 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(G)
	o = ag
	goto e
u:
	if r != 4 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ah
	o = base.F64_convert_i32_s(J)
	goto e
v:
	P = Fn11707(m, d, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto d
p:
	N = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if N < 58 {
		goto v
	}
	goto q
s:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto r
	}
	l = h
	goto h
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, c, p, q, G, H, I, r, J, K, d, e, L, N int32
	var g, O, s, h, i, j, t, u, v, k, w, l, P, Q, f, R int32
	var x, S, y, T, U, V, z, W, A, X, Y, Z, aa, ab, ac, B int32
	var C, ad, ae, af, D int32
	var ag, ah, ai, aj, n, o float64
	_ = ab
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + F
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 4 {
		goto k
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 4 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == I {
		goto c
	}
f:
	ab = 25491588
	ac = *(*int32)(unsafe.Add(a, _consts[38]))
	B = ac - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if B == 0 {
		goto m
	}
n:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if ad != 1 {
		D = C
		goto g
	}
	ae = Fn10119(m, l0, C)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	return ae
g:
	return D
b:
	Z = Fn10233(m, l0, l1, c, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	D = Z
	goto g
c:
	return l1 + 56
o:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K != 6 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		f = 1
		goto d
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if L <= 57 {
		goto p
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != O {
		f = 0
		goto d
	}
	s = 16
	h = 0
	if g == h {
		l = h
		goto h
	}
	i = d + s
	j = e + s
	t = g
r:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if u == v {
		goto s
	}
	l = u - v
h:
	f = base.B2i32(l == 0)
d:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if R == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	y = S - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9438(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
i:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if V == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	A = W - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, X)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	if f == 0 {
		goto f
	}
	goto c
e:
	if base.F64_ne(o, n) != 0 {
		goto f
	}
	goto c
t:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 5 {
		goto u
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	aj = *(*float64)(unsafe.Add(a, uint32(b)))
	n = ai
	o = aj
	goto e
k:
	switch p - 5 {
	case 0:
		goto t
	case 1:
		goto o
	default:
		goto b
	}
l:
	if q != 5 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*float64)(unsafe.Add(a, uint32(b)))
	n = base.F64_convert_i32_s(G)
	o = ag
	goto e
u:
	if r != 4 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	n = ah
	o = base.F64_convert_i32_s(J)
	goto e
v:
	P = Fn11707(m, d, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = P
	goto d
p:
	N = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if N < 58 {
		goto v
	}
	goto q
s:
	k = 1
	w = t - k
	if w != 0 {
		i = i + k
		j = j + k
		t = w
		goto r
	}
	l = h
	goto h
a:
	return 0
m:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, C, j, k, l, n, D, E, e, o, F, f, G, H, g int32
	var I, p, J, q, K, L, N, O, b, r, P, Q, c, R, S, T int32
	var s, U, V, t, u, v, W, h, w, X, d, Y, x, Z, aa, i int32
	var ab, y, ac, z, ad, ae, af, ag int32
	var ah int64
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == 0 {
		goto i
	}
	e = l
	o = n
j:
	if o&255 == 6 {
		goto k
	}
	f = Fn11641(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		b = f
		r = f
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	g = l0 + H
	I = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if I == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	q = J - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if N&6 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = m.G0
	m.G0 = ag + 32
	return af + 56
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn10097(m, k, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
		e = 25636024
		o = E
		goto j
	}
a:
	return 0
d:
	P = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+24))
	c = m.T0[Q].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, r, l0+C, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S&64 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	s = T - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V == 0 {
		goto f
	}
	if c == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t&65280 == 0 {
		d = c
		goto g
	}
	if t&255 == 10 {
		goto l
	}
	h = c
m:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
	d = h
g:
	ah = *(*int64)(unsafe.Add(a, uint32(d)))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = l0 + Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(x))) = ah
f:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = l0 + aa
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if ab == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	z = ac - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	r = F
	goto d
l:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = u + 8
	W = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	if W == 0 {
		d = v
		goto g
	}
	h = v
	goto m
}
func Fn10431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, g, t, u, h, i, v, b, j, w, k, l, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, d, K, n, L, o, N int32
	var O, P, Q, R, S, p, T, q, U, V, e int32
	var f, W, r float64
	_, _ = t, R
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 3 {
		goto h
	}
	if uint32(g) <= 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = c
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	b = F + 8
	goto j
h:
	return l1 + 28
c:
	return e
e:
	U = Fn10119(m, l0, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	e = U
	goto c
i:
	t = 25491588
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	h = u - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto l
	}
m:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if v == 1 {
		q = i
		goto e
	}
	e = i
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if K == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	o = L - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if P != 0 {
		goto n
	}
	R = 25491588
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	p = S - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = p
	if p == 0 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if T != 1 {
		e = d
		goto c
	}
	q = d
	goto e
a:
	d = l1 + 28
	goto f
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = J
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto a
	}
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
k:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto q
	case 2:
		goto s
	case 3:
		goto t
	case 4:
	case 5:
		goto u
	case 6:
		goto v
	default:
		goto b
	}
	goto r
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 3283 {
		goto a
	}
	B = Fn11660(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B != 0 {
		goto a
	}
	goto b
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if x != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	r = f
x:
	if base.F64_ne(r, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11636(m, 18)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		W = *(*float64)(unsafe.Add(a, uint32(b)))
		r = W
		goto x
	}
d:
	return 0
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Q
o:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, g, t, u, h, i, v, b, j, w, k, l, x, y, z int32
	var A, B, C, D, E, F, G, H, I, J, d, K, n, L, o, N int32
	var O, P, Q, R, S, p, T, q, U, V, e int32
	var f, W, r float64
	_, _ = t, R
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == 3 {
		goto h
	}
	if uint32(g) <= 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = c
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	b = F + 8
	goto j
c:
	return e
e:
	U = Fn10119(m, l0, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	e = U
	goto c
h:
	t = 25491588
	u = *(*int32)(unsafe.Add(a, _consts[38]))
	h = u - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto l
	}
m:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if v == 1 {
		q = i
		goto e
	}
	e = i
	goto c
l:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
i:
	return l1 + 28
f:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if K == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	o = L - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto d
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	if P != 0 {
		goto n
	}
	R = 25491588
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	p = S - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = p
	if p == 0 {
		goto o
	}
p:
	T = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if T != 1 {
		e = d
		goto c
	}
	q = d
	goto e
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = J
	goto f
b:
	d = l1 + 28
	goto f
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto a
	}
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if H == 0 {
		goto b
	}
	goto a
k:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto q
	case 2:
		goto s
	case 3:
		goto t
	case 4:
	case 5:
		goto u
	case 6:
		goto v
	default:
		goto b
	}
	goto r
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 0 {
		goto a
	}
	goto b
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+20))
	A = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if A == 3283 {
		goto a
	}
	B = Fn11660(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if B != 0 {
		goto a
	}
	goto b
t:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if x != 48 {
		goto a
	}
	goto b
s:
	f = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(f, f) != 0 {
		goto w
	}
	r = f
x:
	if base.F64_ne(r, float64(0)) != 0 {
		goto a
	}
	goto b
w:
	Fn11636(m, 18)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		W = *(*float64)(unsafe.Add(a, uint32(b)))
		r = W
		goto x
	}
d:
	return 0
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	return Q
o:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, s, t, h, i, u, b, j, v, k, l, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, c, L, N int32
	var O, P, n, Q, o, R, S, d int32
	var e, T, p float64
	_, _ = s, O
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	b = E + 8
	goto i
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 3
	return l1 + 28
c:
	return d
d:
	R = Fn10119(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	d = R
	goto c
h:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 2
	s = 25491588
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	h = t - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if u == 1 {
		o = i
		goto d
	}
	d = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
f:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if L != 0 {
		goto m
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[38]))
	n = P - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = n
	if n == 0 {
		goto n
	}
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Q != 1 {
		d = c
		goto c
	}
	o = c
	goto d
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	c = l1 + 28
	goto f
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 2
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = J
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		goto a
	}
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto p
	case 2:
		goto r
	case 3:
		goto s
	case 4:
	case 5:
		goto t
	case 6:
		goto u
	default:
		goto b
	}
	goto q
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D != 0 {
		goto a
	}
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if z == 3283 {
		goto a
	}
	A = Fn11660(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	if A != 0 {
		goto a
	}
	goto b
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if w != 48 {
		goto a
	}
	goto b
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	p = e
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11636(m, 18)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		T = *(*float64)(unsafe.Add(a, uint32(b)))
		p = T
		goto w
	}
e:
	return 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
n:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, q, r, s, h, i, t, u, b, j, v, k, l, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, c, L, N int32
	var O, P, n, Q, o, R, S, d int32
	var e, T, p float64
	_, _ = r, O
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 3 {
		goto g
	}
	if uint32(g) <= 3 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j != 10 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	b = E + 8
	goto i
c:
	return d
d:
	R = Fn10119(m, l0, o)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto e
	}
	d = R
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+q)+8)) = 3
	r = 25491588
	s = *(*int32)(unsafe.Add(a, _consts[38]))
	h = s - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 0 {
		goto k
	}
l:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if t == 1 {
		o = i
		goto d
	}
	d = i
	goto c
k:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = 2
	return l1 + 28
f:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if L != 0 {
		goto m
	}
	O = 25491588
	P = *(*int32)(unsafe.Add(a, _consts[38]))
	n = P - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = n
	if n == 0 {
		goto n
	}
o:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Q != 1 {
		d = c
		goto c
	}
	o = c
	goto d
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+J)+8)) = 3
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = K
	goto f
b:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = 2
	c = l1 + 28
	goto f
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 0 {
		goto a
	}
	goto b
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if G == 0 {
		goto b
	}
	goto a
j:
	switch j - 3 {
	case 0:
		goto a
	case 1:
		goto p
	case 2:
		goto r
	case 3:
		goto s
	case 4:
	case 5:
		goto t
	case 6:
		goto u
	default:
		goto b
	}
	goto q
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D != 0 {
		goto a
	}
	goto b
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+72))
	if z == 3283 {
		goto a
	}
	A = Fn11660(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto e
	}
	if A != 0 {
		goto a
	}
	goto b
s:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if 1 < uint32(l) {
		goto a
	}
	if l == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if w != 48 {
		goto a
	}
	goto b
r:
	e = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(e, e) != 0 {
		goto v
	}
	p = e
w:
	if base.F64_ne(p, float64(0)) != 0 {
		goto a
	}
	goto b
v:
	Fn11636(m, 18)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		T = *(*float64)(unsafe.Add(a, uint32(b)))
		p = T
		goto w
	}
e:
	return 0
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N
n:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn10586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, g, o, U, h, v, w, x, V, y, b, e, z, W, X, Y int32
	var Z, aa, ab, ac, A, ad, B, ae, d, p, C, af, D, q, E, i int32
	var j, ag, F, ah, ai, G, r, H, s, k, aj, f, ak, al, am, I int32
	var an, J, ao, K, L, l, ap, aq, N, t, ar, c, O, P, Q, as int32
	var u, R, at, n, au, S, av, aw int32
	var ax int64
	T = m.G0
	g = T - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + U
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v != 7 {
		goto k
	}
	y = h
l:
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	e = o
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z != 4 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	f = W
o:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ak&4 != 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J+(ao|f)<<2)))
	if K != -1 {
		goto q
	}
r:
	t = 0
s:
	if t != 0 {
		c = t
		goto a
	}
d:
	Fn10080(m, f)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	c = 25636024
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O&65280 == 0 {
		n = c
		goto e
	}
	if O&255 == 10 {
		goto t
	}
	u = c
u:
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	n = u
e:
	ax = *(*int64)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = l0 + au
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(S))) = ax
v:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = g + 16
	return aw + 28
f:
	c = 25636024
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p+(C|af)<<2)))
	if D == -1 {
		goto w
	}
	q = D + p
	E = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if E == d {
		s = q
		goto h
	}
	i = q
	j = E
x:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ag != C {
		goto c
	}
	if j == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F != ah {
		goto c
	}
	ai = Fn27942(m, j+16, d+16, F)
	a = m.M
	if ai == 0 {
		s = i
		goto h
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if G == -1 {
		goto y
	}
	r = G + p
	H = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if H != d {
		i = r
		j = H
		goto x
	}
	s = r
h:
	k = s
i:
	if k != 0 {
		c = k
		goto a
	}
	Fn10082(m, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	goto f
j:
	ad = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ad == 1 {
		goto z
	}
	B = 0
A:
	Fn10583(m, A, o+B, l1, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto v
k:
	if v != 10 {
		A = h
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	x = w + 8
	V = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if V != 7 {
		A = x
		goto j
	}
	y = x
	goto l
B:
	Z = Fn10089(m, b, e, g+8, l0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	switch Z - 4 {
	case 0:
		goto C
	default:
		goto f
	case 2:
		goto D
	}
E:
	goto B
F:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	e = Y + 8
	goto m
G:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	d = X
	goto g
n:
	switch z - 6 {
	case 0:
		goto G
	default:
		goto E
	case 4:
		goto F
	}
C:
	ac = *(*int32)(unsafe.Add(a, uint32(g)+8))
	f = ac
	goto o
D:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d = ab
	goto g
b:
	return 0
z:
	B = 16
	goto A
w:
	k = 0
	goto i
y:
	k = 0
	goto i
p:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(al) <= uint32(f) {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = am + f<<4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I)+8)))
	if an == 0 {
		goto d
	}
	c = I
	goto a
q:
	L = K
H:
	l = L + J
	ap = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ap != f {
		goto I
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if aq == 0 {
		t = l
		goto s
	}
I:
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if N != -1 {
		L = N
		goto H
	}
	goto r
t:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = P + 8
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P)+17)))
	if as == 0 {
		n = Q
		goto e
	}
	u = Q
	goto u
}
func Fn10897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, y, e, z, A, f, B, b, i, j, C, k, D, E, F int32
	var G, H, I, l, J, d, K, g, L, n, N, o, O, P, Q, R int32
	var p, S, q, T, U, r, s, V, W, X, t, u, Y, v, Z, aa int32
	var h, c, ab int32
	_, _ = T, W
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if z == 6 {
		goto h
	}
	f = Fn11641(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		d = 1
		goto i
	}
	b = f
	i = f
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	k = C & 1
	D = *(*int32)(unsafe.Add(a, uint32(j)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+40))
	F = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, j, i, k, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	l = I - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	d = base.B2i32(F == k)
i:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if L == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	o = N - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11795(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	if Q != 0 {
		goto k
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if p != 18 {
		goto l
	}
	if d == 0 {
		goto m
	}
	T = 25491588
	U = *(*int32)(unsafe.Add(a, _consts[38]))
	r = U - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto n
	}
o:
	V = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if V == 1 {
		v = s
		goto e
	}
	h = s
f:
	c = h
b:
	ab = m.G0
	m.G0 = ab + 32
	return c
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	i = A
	goto j
a:
	return 0
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = R
	goto b
e:
	Z = Fn10119(m, l0, v)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	h = Z
	goto f
p:
	if d != 0 {
		goto q
	}
	W = 25491588
	X = *(*int32)(unsafe.Add(a, _consts[38]))
	t = X - 1
	*(*int32)(unsafe.Add(a, _consts[38])) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t == 0 {
		goto r
	}
s:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if Y != 1 {
		h = u
		goto f
	}
	v = u
	goto e
l:
	if p == 34 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto t
	}
	q = 3
u:
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = q
	c = l1 + 28
	goto b
t:
	q = 2
	goto u
m:
	c = l1 + 56
	goto b
n:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
q:
	c = l1 + 56
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[38])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto s
}
func Fn11001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, b, V, f, W, X, Y, d, Z, t, aa, ab, ac, u, v, w int32
	var x, ad, k, l, y, ae, z, af, A, ag, e, B, ah, ai, n, o int32
	var aj, C, p, D, g, h, ak, E, al, am, F, q, G, r, i, an int32
	var H, ao, ap, j, aq, ar, I, as, at, au, av, aw, ax, ay, J, az int32
	var aA, K, L, aB, N, O, aC, aD, aE, P, c, Q, aF, aG, R, aH int32
	var aI, s, aJ, S, aK, T, aL, aM, aN int32
	_ = ah
	U = m.G0
	b = U - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch W - 7 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if K == 10 {
		goto m
	}
	N = f
	O = K
n:
	switch O&255 - 2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto u
	case 7:
		goto v
	case 8, 9, 13, 15:
		goto w
	case 10:
		goto x
	case 11:
		goto y
	case 12:
		goto z
	case 14:
		goto A
	case 16:
		goto B
	case 17:
		goto C
	default:
		P = 8710061
	}
D:
	c = P
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	if aA != 0 {
		goto E
	}
	Q = 8456438
F:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn11871(m, 8677385, b)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
c:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = l0 + aG
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	aH = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(R))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = l0 + aI
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if aJ == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aK - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn11795(m, aL)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto b
	}
e:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 32
	return aN + 28
k:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = *(*int32)(unsafe.Add(a, uint32(Z)+76))
	if t == 0 {
		goto f
	}
	aa = m.T0[t].(func(*base.Module, int32, int32) int32)(m, d, b+28)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if ac == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
j:
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	goto c
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	x = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if x == u {
		goto G
	}
	ad = *(*int32)(unsafe.Add(a, uint32(v)+288))
	k = ad
	l = x - 1
H:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = base.B2i32(y == w)
	if y == w {
		goto I
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto H
	}
I:
	z = ae
J:
	if z == 0 {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = af + 44
	ag = *(*int32)(unsafe.Add(a, _consts[42]))
	e = *(*int32)(unsafe.Add(a, uint32(ag)+304))
	B = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if B == 0 {
		goto K
	}
	n = B
L:
	o = *(*int32)(unsafe.Add(a, uint32(A)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(o+(aj|n)<<2)))
	if C == -1 {
		goto M
	}
	p = C + o
	D = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if D == e {
		r = p
		goto g
	}
	g = p
	h = D
N:
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ak != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != al {
		goto d
	}
	am = Fn27942(m, h+16, e+16, E)
	a = m.M
	if am == 0 {
		r = g
		goto g
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if F == -1 {
		goto O
	}
	q = F + o
	G = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if G != e {
		g = q
		h = G
		goto N
	}
	r = q
g:
	i = r
h:
	if i != 0 {
		goto P
	}
	H = u
Q:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = 0
	Fn10032(m, H, d, ap, b+8, j, j, j, j)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	I = ar - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I == 0 {
		goto R
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if at&-1008 != 0 {
		goto i
	}
	Fn11207(m, d)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
i:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if av == 4 {
		goto S
	}
	ax = Fn11633(m, b+8, 0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	J = ax
T:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	Fn11796(m, b+8)
	a = m.M
	az = m.ExcPending
	if az == 0 {
		goto c
	}
b:
	return 0
G:
	z = 0
	goto J
K:
	ah = Fn11765(m, e)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = ai
	goto L
M:
	i = 0
	goto h
O:
	i = 0
	goto h
P:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	H = an
	goto Q
R:
	Fn11591(m, d)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto i
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = aw
	goto T
B:
	P = 8704188
	goto D
p:
	c = 8779819
	goto a
o:
	c = 8799752
	goto a
w:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c = 8493834
	goto a
A:
	c = 8894789
	goto a
z:
	c = 8890053
	goto a
t:
	c = 8414624
	goto a
y:
	c = 8837936
	goto a
x:
	c = 8838188
	goto a
v:
	c = 8868385
	goto a
s:
	c = 8757634
	goto a
r:
	c = 8493975
	goto a
q:
	c = 8459706
	goto a
u:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	c = aE + 16
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	N = L + 8
	O = aB
	goto n
E:
	Q = 8768677
	goto F
}
func Fn12194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var Q, d, i, j, r, R, s, t, b, e, c, S, u, T, f, v int32
	var w, x, y, k, z, U, l, A, B, C, V, D, W, X, Y, n int32
	var g, Z, E, F, aa, G, H, I, o, p, q, J, K, L, N, O int32
	var P, h int32
	_, _, _ = S, T, W
	Q = m.G0
	d = Q - 48
	m.G0 = d
	i = -1
	if l1 == 0 {
		h = i
		goto a
	}
	if l2 == 0 {
		h = i
		goto a
	}
	if l4 == 0 {
		h = i
		goto a
	}
	if l3 == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r <= 0 {
		p = l1
		q = l3
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = l1 + R
	t = l3 + r
	b = l1
	e = l3
f:
	c = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= c {
		goto g
	}
	S = base.B2i32(uint32(c) < 4294967280)
	if uint32(c) < 4294967280 {
		goto h
	}
	u = 4
i:
	T = base.B2i32(uint32(c) < 4294967264)
	if uint32(c) < 4294967264 {
		goto j
	}
	f = u
k:
	if t-e < f {
		p = b
		q = e
		goto b
	}
	if uint32(c) < 4294967280 {
		goto l
	}
	v = 7
m:
	if uint32(c) < 4294967264 {
		goto n
	}
	w = v
o:
	x = 1
	y = c & 255 & w
	k = e + x
	z = (f - x) & 3
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	l = U&63 | y<<6
	A = 1
	B = z - A
	if B != 0 {
		y = l
		k = k + A
		z = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l
	C = Fn27929(m, d+44, 23249024, 253, 12, 8853)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if C == 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = Y
r:
	g = Fn27955(m, n)
	a = m.M
	if s-b < g+2 {
		goto d
	}
	Z = 38
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	E = b + 1
	if g != 0 {
		goto s
	}
t:
	F = g + E
	aa = 59
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	G = F
	H = f
u:
	I = G + 1
	o = e + H
	if uint32(o) < uint32(t) {
		b = I
		e = o
		goto f
	}
	p = I
	q = o
b:
	J = p - l1
	K = q
	L = J
	N = J
v:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	O = N
	P = K - l3
w:
	*(*int32)(unsafe.Add(a, uint32(l4))) = P
	h = O
a:
	m.G0 = d + 48
	return h
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	O = j
	P = j
	goto w
d:
	K = e
	L = b - l1
	N = -3
	goto v
g:
	if uint32(s) <= uint32(b) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(c)
	G = b
	H = 1
	goto u
h:
	u = 3
	goto i
j:
	f = 2
	goto k
l:
	v = 15
	goto m
n:
	w = 31
	goto o
c:
	return 0
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	D = 16
	W = Fn27917(m, d+D, D, 8431307, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	n = d + 16
	goto r
s:
	base.MemoryCopy(m, E, n, g)
	goto t
}
func Fn14938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, c, P, l, Q, u, v, R, w, n, x, S, y, z, o, p int32
	var T, U, V, W, X, g, A, q, B, Y, C, D, d, Z, E, F int32
	var G, aa, r, e, s, h, ab, ac, ad, b, ae, af, H, ag, ah, ai int32
	var I, aj, ak, al, f, am, an, J, K, ao, ap, aq, ar, as, t, at int32
	var au, i, j, av, L, aw, ax, N, ay, az, aA, aB, k int32
	_ = ap
	O = m.G0
	c = O - 16
	m.G0 = c
	if l0 == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = P
j:
	if l0 == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = Q
l:
	v = Fn14915(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l1 == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto d
	}
	n = l1
	x = w
m:
	S = Fn27948(m, 8808780, x)
	a = m.M
	if S == 0 {
		goto n
	}
	y = n + 20
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		n = y
		x = z
		goto m
	}
d:
	o = 0
o:
	if o != 0 {
		goto p
	}
q:
	g = 0
	if l1 == g {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == 0 {
		goto e
	}
	q = l1
	B = A
r:
	Y = Fn27948(m, 8870992, B)
	a = m.M
	if Y == 0 {
		goto s
	}
	C = q + 20
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 0 {
		q = C
		B = D
		goto r
	}
e:
	d = 0
t:
	if d == 0 {
		k = g
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z != 5 {
		k = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if G == 0 {
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	r = aa
v:
	if 0 < r {
		goto w
	}
x:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	al = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = Fn15463(m, aj, ak, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if v == an {
		t = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J != 0 {
		goto y
	}
	K = 135
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	ao = *(*int32)(unsafe.Add(a, uint32(l)+56))
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, u, F, E, 9749, c+4)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = f
	j = ar
A:
	if j == 0 {
		goto B
	}
	L = Fn15448(m, i, j)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if L != 0 {
		N = L
		goto C
	}
	Fn15467(m, i, j)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
D:
	N = 0
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(ay))) = N
	Fn15461(m, i)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
f:
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	k = base.B2i32(aB != 0)
b:
	m.G0 = c + 16
	return k
i:
	l = 0
	goto j
k:
	u = 0
	goto l
a:
	return 0
n:
	o = n
	goto o
p:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	T = Fn15924(m, o, c+4, p)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		k = p
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	Fn15841(m, V, 8972736, 100)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = X
	goto q
s:
	d = q
	goto t
g:
	at = Fn15469(m, t, F, E)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	i = t
	j = at
	goto A
E:
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as + 1
	if b == 0 {
		goto f
	}
	t = b
	goto g
u:
	r = -1
	goto v
w:
	e = g
F:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = 0
	if s == h {
		b = h
		goto c
	}
	if e < 0 {
		b = h
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	if ab <= e {
		b = h
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+e<<2)))
	b = ad
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v != ae {
		goto h
	}
	if b != 0 {
		goto G
	}
	H = 0
H:
	if H == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ah = Fn15464(m, b, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah != 0 {
		goto E
	}
h:
	I = e + 1
	if r != I {
		e = I
		goto F
	}
	goto x
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	H = base.B2i32(af != 0)
	goto H
y:
	K = J
	goto z
B:
	av = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(av)+52)) = 1
	goto D
}
func Fn15778(m *base.Module, l0 int32) {
	a := m.M
	var t, u, h, e, b, v, i, j, w, f, x, k, y, g, l, z int32
	var c, A, B, C, D, n, o, E, F, p, G, q, H, r, I, d int32
	var J, K, L, N, O, P, Q, R, S, s, T, U, V, W, X, Y int32
	if l0 != 0 {
		goto f
	}
g:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == 0 {
		goto h
	}
i:
	u = m.G0
	h = 16
	e = u - h
	m.G0 = e
	b = Fn15839(m, h, 8985144, 316)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	if b == 0 {
		d = 0
		goto b
	}
	i = b + 4
	j = Fn15745(m, 16, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if j != 0 {
		g = j
		goto c
	}
	f = Fn15743(m, 16, 64, 8985144, 166)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	if f != 0 {
		g = f
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	Fn15841(m, b, 8985144, 323)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = k
b:
	m.G0 = e + 16
	J = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if J != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	if K != 0 {
		goto j
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if O != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn16043(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn16036(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if d != 0 {
		goto l
	}
	Fn15777(m, s)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
e:
	Fn15841(m, l0, 8985144, 385)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto i
a:
	return
c:
	l = 0
	base.MemoryFill(m, g, l, int32(1024))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 15
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if z == l {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 16
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	r = H
n:
	Fn15777(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 1
	goto b
m:
	c = Fn16038(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		goto o
	}
	n = l0 + 36
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	E = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = 16
	F = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if F != 0 {
		r = o
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 10076
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	d = q
	goto b
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, B, 8985144, 332)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15841(m, b, 8985144, 333)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	goto b
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn16037(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	T = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Fn15841(m, T, 8985144, 380)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15841(m, V, 8985144, 381)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn16614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, G, d, g, r, H, s, I, t, u, J, K, L, h, v, i int32
	var j, w, N, O, P, e, k, x, Q, y, R, z, A, S, T, U int32
	var l, B, V, n, o, C, W, X, p, q, D, E, Y, Z, aa, f int32
	var F, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch G {
	case 0:
		goto f
	case 1:
		goto g
	default:
		c = b
	}
a:
	return c
b:
	F = l3 - f
	if F != 0 {
		goto h
	}
i:
	c = 1
	goto a
c:
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		f = D
		goto b
	}
	E = l2 + D - 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	Z = Y | int32(base.Ui32(int32(255))>>(uint(8-q)%32))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	f = aa
	goto b
g:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(l3) < uint32(k) {
		c = b
		goto a
	}
	x = 0
	if k == x {
		l = x
		goto d
	}
	if k != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	z = R & 7
	if z == 0 {
		l = y
		goto d
	}
	A = l1 + y - 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	T = S & (int32(-1) << (uint(z) % 32))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(T)
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	l = U
d:
	B = l3 - l
	if B != 0 {
		goto l
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(l3) < uint32(o) {
		c = b
		goto a
	}
	C = 0
	if o == C {
		f = C
		goto b
	}
	if o != 0 {
		goto n
	}
o:
	X = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = n
	q = X & 7
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(l3) < uint32(g) {
		c = b
		goto a
	}
	r = 0
	if g == r {
		h = r
		goto e
	}
	if g != 0 {
		goto p
	}
q:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = I & 7
	if t == 0 {
		h = s
		goto e
	}
	u = l1 + s - 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	K = J & (int32(-1) << (uint(t) % 32))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	h = L
e:
	v = l3 - h
	if v != 0 {
		goto r
	}
s:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(l3) < uint32(j) {
		c = b
		goto a
	}
	w = 0
	if j == w {
		f = w
		goto b
	}
	if j != 0 {
		goto t
	}
u:
	O = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = i
	q = O & 7
	goto c
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, l1, H, g)
	goto q
r:
	base.MemoryFill(m, l1+h, int32(0), v)
	goto s
t:
	N = *(*int32)(unsafe.Add(a, uint32(i)+8))
	base.MemoryCopy(m, l2, N, j)
	goto u
j:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	base.MemoryCopy(m, l1, Q, k)
	goto k
l:
	base.MemoryFill(m, l1+l, int32(0), B)
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(n)+8))
	base.MemoryCopy(m, l2, W, o)
	goto o
h:
	base.MemoryFill(m, l2+f, int32(255), F)
	goto i
}
func Fn16913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, i, l, ac, j, ad, G, ae, k, af, ag, H, c, d, ah, n int32
	var ai, aj, ak, x, al, am, an, I, J, ao, K, ap, aq, ar, as, e int32
	var L, y, o, at, au, av, p, N, O, aw, ax, ay, P, z, q, az int32
	var aA, aB, r, Q, R, aC, aD, aE, f, g, aF, s, aG, aH, aI, A int32
	var aJ, aK, aL, S, T, aM, U, aN, aO, aP, aQ, h, B, C, t, aR int32
	var aS, aT, u, V, aU, aV, aW, D, E, v, aX, aY, aZ, w, W, a0 int32
	var a1, a2, b int32
	var X, a3, a4, a5, Y, a6, a7, Z, F, a8, aa int64
	_, _ = ad, af
	ab = m.G0
	i = ab - 16
	m.G0 = i
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if G&2 != 0 {
		goto n
	}
	ae = m.G0
	k = ae - 16
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	Y = 1000000000
	af = Fn27713(m, 0, Y, k+8)
	a = m.M
	a6 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	a7 = base.I64_div_u_s(a6, Y)
	m.G0 = k + 16
	ag = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Z = a7
	H = ag
o:
	if H&2097152 != 0 {
		goto d
	}
	F = Z
p:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = 0
	ah = m.G0
	n = ah - 48
	m.G0 = n
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch ai - 23 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		e = d
	}
b:
	m.G0 = n + 48
	if e == 0 {
		goto s
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(i)))
	if a8 <= F {
		goto j
	}
	P = 0
	if l2 < P {
		b = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	if l1 == 0 {
		goto t
	}
	Q = l1
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Q
	R = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aD = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, R, l0)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto e
	}
	if aD == 0 {
		b = R
		goto a
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = 0
	aF = m.G0
	s = aF - 48
	m.G0 = s
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	switch aG - 23 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		h = g
	}
c:
	m.G0 = s + 48
	if h == 0 {
		goto x
	}
	aa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if aa == 253402300799 {
		goto d
	}
	if F <= aa {
		goto d
	}
	D = 0
	if l2 < D {
		b = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	if l1 == 0 {
		goto y
	}
	W = l1
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = W
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto e
	}
	if a1 == 0 {
		b = D
		goto a
	}
d:
	b = 1
a:
	m.G0 = i + 16
	return b
m:
	ac = m.G0
	j = ac - 16
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	X = 1000000000
	ad = Fn27713(m, 0, X, j+8)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	a4 = base.I64_div_u_s(a3, X)
	m.G0 = j + 16
	F = a4
	goto p
n:
	a5 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	Z = a5
	H = G
	goto o
k:
	x = d
A:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+x))))
	an = Fn15799(m, am)
	a = m.M
	if an == 0 {
		e = d
		goto b
	}
	I = 1
	J = x + I
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	K = ao - I
	if J < K {
		x = J
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap+K))))
	if aq != 90 {
		e = d
		goto b
	}
	ar = Fn14524(m, c, n)
	a = m.M
	if ar == 0 {
		e = d
		goto b
	}
	as = Fn14513(m, n, i)
	a = m.M
	e = base.B2i32(as != 0)
	goto b
r:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak != 15 {
		e = d
		goto b
	}
	goto k
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj == 13 {
		goto k
	}
	e = d
	goto b
s:
	L = 0
	if l2 < L {
		b = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	if l1 == 0 {
		goto B
	}
	N = l1
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 13
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = N
	O = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ax = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, O, l0)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	if ax != 0 {
		goto j
	}
	b = O
	goto a
B:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	o = 0
	if y == o {
		p = o
		goto f
	}
	if l2 < 0 {
		p = o
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if at <= l2 {
		p = o
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(y)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au+l2<<2)))
	p = av
f:
	N = p
	goto C
e:
	return 0
t:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = 0
	if z == q {
		r = q
		goto g
	}
	if l2 < 0 {
		r = q
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if az <= l2 {
		r = q
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+l2<<2)))
	r = aB
g:
	Q = r
	goto u
l:
	A = g
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+A))))
	aL = Fn15799(m, aK)
	a = m.M
	if aL == 0 {
		h = g
		goto c
	}
	S = 1
	T = A + S
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	U = aM - S
	if T < U {
		A = T
		goto D
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN+U))))
	if aO != 90 {
		h = g
		goto c
	}
	aP = Fn14524(m, f, s)
	a = m.M
	if aP == 0 {
		h = g
		goto c
	}
	aQ = Fn14513(m, s, i+8)
	a = m.M
	h = base.B2i32(aQ != 0)
	goto c
w:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if aI != 15 {
		h = g
		goto c
	}
	goto l
v:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if aH == 13 {
		goto l
	}
	h = g
	goto c
x:
	B = 0
	if l2 < B {
		b = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = l2
	if l1 == 0 {
		goto E
	}
	V = l1
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 14
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = V
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aV = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, 0, l0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto e
	}
	if aV != 0 {
		goto d
	}
	b = B
	goto a
E:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	t = 0
	if C == t {
		u = t
		goto h
	}
	if l2 < 0 {
		u = t
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(C)))
	if aR <= l2 {
		u = t
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+l2<<2)))
	u = aT
h:
	V = u
	goto F
y:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = 0
	if E == v {
		w = v
		goto i
	}
	if l2 < 0 {
		w = v
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX <= l2 {
		w = v
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+l2<<2)))
	w = aZ
i:
	W = w
	goto z
}
func Fn17176(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, l, d, e, q, n, f, g, r, s, i, t, j, u int64
	var o, k, v, w, p, x int64
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b
	l = 63
	d = 1
	e = b<<(uint(l)%64) | int64(uint64(c)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = c ^ e
	q = int64(uint64(b) >> (uint(d) % 64))
	n = -2233785415175766016
	f = q ^ (h-c&d)&n
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = f
	g = q<<(uint(l)%64) | int64(uint64(e)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = b ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = c ^ g
	r = g ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = r
	s = int64(uint64(f) >> (uint(d) % 64))
	i = s ^ (h-e&d)&n
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = c ^ r
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b ^ i
	t = f ^ i
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = t
	j = s<<(uint(l)%64) | int64(uint64(g)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = b ^ t
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = c ^ j
	u = j ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = u
	o = g ^ j
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = o
	k = (h-g&d)&n ^ int64(uint64(i)>>(uint(d)%64))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+216)) = c ^ u
	*(*int64)(unsafe.Add(a, uint32(l0)+184)) = c ^ o
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = k ^ b
	v = o ^ e
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = v
	w = k ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = w
	p = k ^ i
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = c ^ v
	*(*int64)(unsafe.Add(a, uint32(l0)+208)) = b ^ w
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = b ^ p
	x = p ^ f
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = x ^ b
	return
}
func Fn17657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, c, G, H, d, e, j, t, f, g, k, h, u, v, l int32
	var w, n, x, o, y, p, z, q, A, r, B, s, i, C, D, I int32
	var E int32
	F = m.G0
	b = F - 16
	m.G0 = b
	c = 0
a:
	G = Fn15867(m, l1, 9, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G == 0 {
		goto c
	}
	d = 131072
	e = l0 + c
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	t = d - j
	f = 8511490
	g = 31
	k = t & (j - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	h = -1
	u = k ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = 4
	l = *(*int32)(unsafe.Add(a, uint32(e+v)))
	w = d - l
	n = w & (l - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	x = n ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = d - o
	p = y & (o - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	z = p ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	A = d - q
	r = A & (q - f) >> (uint(g) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	B = r ^ h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = 8511489
	C = w&x | n&(i-l)
	*(*int32)(unsafe.Add(a, uint32(s))) = t&u | k&(i-j) | C<<18
	D = A&B | r&(i-q)
	I = int32(uint32(D) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(I)
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = (y&z|p&(i-o))<<(uint(v)%32) | int32(uint32(C)>>14) | D<<22
	if uint32(c) < 1008 {
		c = c + 16
		goto a
	}
	E = 1
d:
	m.G0 = b + 16
	return E
c:
	E = 0
	goto d
b:
	return 0
}
func Fn18124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, r, g, s, t, u, h, v, i, w, c, x, y, z, A, B int32
	var C, d, D, E, F, G, j, H, k, I, e, J, K, L, N, l int32
	var O, P, f, Q, R, S, T, n, U, V, b, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, p, ag int32
	_, _, _, _ = D, Q, X, ac
	if l3 != 0 {
		goto d
	}
	if l4&1 != 0 {
		goto e
	}
	if l4&2 != 0 {
		goto f
	}
	if l4&132 != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1527, 8863904)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 524550, p, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1527, 8863904)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
e:
	if l2 == 0 {
		goto h
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17066(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		d = i
		goto b
	}
	if l5 != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16134(m, 11814, l0, 9010660, c, l2, A, 10246, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(0 < B)
b:
	D = Fn14230(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return d
h:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 786690, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
i:
	y = Fn15952(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = i
		goto b
	}
	goto j
f:
	if l2 == 0 {
		goto k
	}
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17066(m, I, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		f = k
		goto c
	}
	if l5 != 0 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	O = Fn16134(m, 11815, l0, 9011324, e, l2, N, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = base.B2i32(0 < O)
c:
	Q = Fn14230(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return f
k:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 786690, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
l:
	K = Fn15952(m, l0+16, l5, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		f = k
		goto c
	}
	goto m
g:
	if l2 == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	aa = Fn16134(m, 11816, l0, 9040194, b, l2, Z, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn14230(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return base.B2i32(0 < aa)
n:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 786690, n, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
o:
	X = Fn14230(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
}
func Fn18351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var q, r, g, s, t, u, h, v, i, w, c, x, y, z, A, B int32
	var C, d, D, E, F, G, j, H, k, I, e, J, K, L, N, l int32
	var O, P, f, Q, R, S, T, n, U, V, b, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, p, ag int32
	_, _, _, _ = D, Q, X, ac
	if l3 != 0 {
		goto d
	}
	if l4&1 != 0 {
		goto e
	}
	if l4&2 != 0 {
		goto f
	}
	if l4&132 != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1736, 8864097)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 524550, p, p)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1736, 8864097)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 524550, g, g)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		return 0
	}
a:
	return 0
e:
	if l2 == 0 {
		goto h
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17066(m, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		d = i
		goto b
	}
	if l5 != 0 {
		goto i
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn16134(m, 11814, l0, 9010660, c, l2, A, 10246, l0+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = base.B2i32(0 < B)
b:
	D = Fn14230(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return d
h:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 786690, h, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
i:
	y = Fn15952(m, l0+16, l5, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		d = i
		goto b
	}
	goto j
f:
	if l2 == 0 {
		goto k
	}
	k = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn17066(m, I, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		f = k
		goto c
	}
	if l5 != 0 {
		goto l
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = 0
	O = Fn16134(m, 11815, l0, 9011324, e, l2, N, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = base.B2i32(0 < O)
c:
	Q = Fn14230(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return f
k:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 786690, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
l:
	K = Fn15952(m, l0+16, l5, l6)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		f = k
		goto c
	}
	goto m
g:
	if l2 == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17066(m, V, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = 0
	aa = Fn16134(m, 11816, l0, 9040194, b, l2, Z, o, o)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	ac = Fn14230(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return base.B2i32(0 < aa)
n:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 786690, n, n)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	return 0
o:
	X = Fn14230(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return 0
}
func Fn19071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, c, B, q, k, r, C, b, s, l, t, e, u, f, D, E int32
	var F, G, H, I, n, g, J, K, L, v, w, N, x, y, z, h int32
	var A, i, O, P, Q, R, S, T, o, j, U, V, W, X, Y, Z int32
	var aa, d int32
	p = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if B == -1 {
		d = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 0
	if q == k {
		b = k
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
		b = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b = C
c:
	if b == 0 {
		d = p
		goto b
	}
	if l2 != 0 {
		goto f
	}
g:
	s = 1
	if l1 == 0 {
		d = s
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if l == b {
		goto h
	}
	v = c + 100
	w = v + l
	N = 128
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(N)
	x = b - l
	if x < 2 {
		goto d
	}
	y = x - 1
	if y == 0 {
		goto d
	}
	base.MemoryFill(m, w+1, int32(0), y)
d:
	if b <= 0 {
		goto a
	}
	z = 0
	if b != 1 {
		goto i
	}
	j = z
j:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c+36+j))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j+v))))
	W = U ^ V
	*(*uint8)(unsafe.Add(a, uint32(l1+j))) = uint8(W)
a:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = Fn15104(m, X, l1, l1, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto e
	}
	if 0 < Y {
		d = s
		goto b
	}
	Fn15844(m, l1, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	d = 0
b:
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	goto g
h:
	if b <= 0 {
		goto a
	}
	t = 0
	if b != 1 {
		goto k
	}
	g = t
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+g))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+100+g))))
	L = J ^ K
	*(*uint8)(unsafe.Add(a, uint32(l1+g))) = uint8(L)
	goto a
k:
	e = t
m:
	u = l1 + e
	f = e + c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f+100))))
	F = D ^ E
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+101))))
	I = G ^ H
	*(*uint8)(unsafe.Add(a, uint32(u+1))) = uint8(I)
	n = e + 2
	if b&2147483646 != n {
		e = n
		goto m
	}
	if b&1 == 0 {
		goto a
	}
	g = n
	goto l
i:
	h = z
n:
	A = l1 + h
	i = h + c
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i+36))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+100))))
	Q = O ^ P
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+37))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+101))))
	T = R ^ S
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(T)
	o = h + 2
	if b&2147483646 != o {
		h = o
		goto n
	}
	if b&1 == 0 {
		goto a
	}
	j = o
	goto j
e:
	return 0
}
func Fn19875(m *base.Module, l0 int64, l1 int32) float64 {
	a := m.M
	var A, e float64
	var aC, f, B, C, k, l, g, D, E, n, F, G, H, I, o, J int32
	var K, aD, L, N, O, P, Q, R, p, S, aE, T int32
	var U, aF, aG, V, W, aH, q, X, c, r, b, Y, Z, s, aa, ab int64
	var ac, ad, ae, t, af, u, ag, ah, h, ai, d, aj, ak, i, v, al int64
	var w, am, an, x, y, ao, ap, aq, ar, as, at, au, j, av, aw, z int64
	var ax, ay, az, aA, aB int64
	A = float64(0)
	aC = m.G0
	f = aC - 16
	m.G0 = f
	if l1 < -348 {
		e = A
		goto a
	}
	if 347 < l1 {
		goto d
	}
	U = base.I64_clz(l0)
	B = base.I32_wrap_i64(U)
	C = l1 * 108853 >> 15
	k = B - C - 11
	if 1075 <= k {
		goto e
	}
	l = k
f:
	g = f + 12
	if l1 < 0 {
		goto g
	}
	if uint32(l1) <= 26 {
		goto h
	}
	H = 27
	I = base.I32_div_u_s(l1, H)
	o = I + 13
	V = *(*int64)(unsafe.Add(a, uint32(o<<3)+uint32(_consts[43])))
	J = l1 - I*H
	if J != 0 {
		N = J
		q = V
		O = o
		goto c
	}
	W = V
	K = o
i:
	aD = *(*int32)(unsafe.Add(a, uint32(K<<2)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	h = W
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = h + base.I64_extend_i32_u(base.B2i32(p != 0))
	d = 32
	aj = int64(uint64(ai) >> (uint(d) % 64))
	ak = l0 << (uint(U) % 64)
	i = 4294967295
	v = ak & i
	al = aj * v
	w = int64(uint64(ak) >> (uint(d) % 64))
	am = ai & i
	an = am * w
	x = al&i + int64(uint64(am*v)>>(uint(d)%64)) + an&i
	y = int64(uint64(al)>>(uint(d)%64)) + aj*w + int64(uint64(an)>>(uint(d)%64)) + int64(uint64(x)>>(uint(d)%64))
	ao = -1
	ap = base.I64_extend_i32_u(B - (l + C) - 3)
	if y&(ao<<(uint(ap)%64)^ao) != 0 {
		goto j
	}
	if p != 0 {
		goto k
	}
	S = 0
l:
	aq = base.I64_extend_i32_u(S)
	ar = 32
	as = int64(uint64(int64(uint64(v*aq)>>(uint(ar)%64))+aq*w) >> (uint(ar) % 64))
	at = y - base.I64_extend_i32_u(base.B2i32(uint64(x&4294967295) < uint64(as)))
	au = base.I64_extend_i32_u(base.B2i32(1 < uint32(base.I32_wrap_i64(x)-base.I32_wrap_i64(as))))
m:
	j = int64(uint64(at) >> (uint(ap) % 64))
	aE = base.B2i32(36028797018963965 < uint64(j))
	T = l - aE
	if T < -971 {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	av = j | au
	aw = 1
	if 36028797018963965 < uint64(j) {
		goto n
	}
	z = av
o:
	ax = 2
	ay = 1
	az = z + int64(uint64(z)>>(uint(ax)%64))&ay + ay
	aA = int64(uint64(az) >> (uint(ax) % 64))
	if az&18014398509481984 != 0 {
		goto p
	}
	aB = aA
q:
	e = base.F64_reinterpret_i64(aB)
a:
	m.G0 = f + 16
	return e
d:
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
e:
	if 1129 < uint32(k) {
		e = A
		goto a
	}
	l = 1074
	goto f
c:
	X = *(*int64)(unsafe.Add(a, uint32(N<<3)+uint32(_consts[44])))
	c = 4294967295
	r = X & c
	b = 32
	Y = int64(uint64(q) >> (uint(b) % 64))
	Z = r * Y
	s = int64(uint64(X) >> (uint(b) % 64))
	aa = q & c
	ab = s * aa
	ac = aa * r
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(O<<2)+uint32(_consts[45]))))
	ae = s * ad
	t = Z&c + ab&c + int64(uint64(ac)>>(uint(b)%64)) + int64(uint64(ae)>>(uint(b)%64)) + int64(uint64(ac&c+ae&c+int64(uint64(r*ad)>>(uint(b)%64)))>>(uint(b)%64))
	P = base.I32_wrap_i64(t)
	af = s * Y
	u = af&c + int64(uint64(Z)>>(uint(b)%64)) + int64(uint64(ab)>>(uint(b)%64)) + af&-4294967296 + int64(uint64(t)>>(uint(b)%64))
	if 0 <= u {
		goto r
	}
	ah = u
	R = P
s:
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	h = ah
	goto b
t:
	L = 12 - n
	aH = *(*int64)(unsafe.Add(a, uint32(L<<3)+uint32(_consts[43])))
	N = 27 - F
	q = aH
	O = L
	goto c
g:
	if l1 == -1 {
		goto u
	}
	D = 0 - l1
	E = 27
	n = base.I32_div_u_s(D, E)
	F = D - n*E
	if F != 0 {
		goto t
	}
	G = 13 - n
	aF = *(*int64)(unsafe.Add(a, uint32(G<<3)+uint32(_consts[43])))
	W = aF
	K = G
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(g))) = -858993460
	h = -3689348814741910324
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	aG = *(*int64)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[44])))
	h = aG
	goto b
r:
	ag = 1
	Q = 1
	ah = int64(uint64(t)>>31)&ag | u<<(uint(ag)%64)
	R = P<<(uint(Q)%32) | Q
	goto s
j:
	at = y
	au = 1
	goto m
k:
	S = p ^ -1
	goto l
n:
	z = av&aw | int64(uint64(j)>>(uint(aw)%64))
	goto o
p:
	aB = aA&4607182418800017407 | base.I64_extend_i32_u(1075-T)<<52
	goto q
}
func Fn19939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, q, i, r, g, h, s, f, j, k, l, c, t, u, v int32
	var w, x, y, n, z, A, o, B, C, D, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, p, T, U, V, W, d int32
	_, _, _, _, _, _ = v, x, z, F, L, O
	e = l2
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = i - r
	if e == g {
		goto e
	}
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if s&2 != 0 {
		d = 8
		goto a
	}
	if g < e {
		goto g
	}
	f = g
h:
	if 65024 < uint32(l1-512) {
		goto b
	}
	if (l1+131071)&l1 != 0 {
		goto b
	}
	if 32 < f {
		goto i
	}
	j = l1
j:
	if l1 == 512 {
		goto k
	}
	k = l1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if l == 0 {
		goto b
	}
	c = l - 4
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(c) < uint32(t) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(u) <= uint32(c) {
		goto d
	}
	v = 25702472
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	*(*int32)(unsafe.Add(a, _consts[48])) = c
	x = 25702020
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	n = 1
	*(*int32)(unsafe.Add(a, _consts[49])) = y - n
	z = 25702476
	A = *(*int32)(unsafe.Add(a, _consts[50]))
	o = A + n
	*(*int32)(unsafe.Add(a, _consts[50])) = o
	B = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, _consts[52])) = base.B2i32(o < B)
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	p = Fn20117(m, S, b+36, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U - f&65535
	if l3 == 0 {
		d = p
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	W = V | 2
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(W)
	d = p
a:
	return d
e:
	h = 0
	if l1 == h {
		d = h
		goto a
	}
	if l1 == i {
		d = h
		goto a
	}
	goto f
g:
	f = e
	goto h
i:
	j = 1024
	goto j
k:
	k = j
	goto l
d:
	C = *(*int32)(unsafe.Add(a, _consts[53]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	F = 25702024
	G = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, _consts[54])) = G - D
	H = *(*int32)(unsafe.Add(a, _consts[55]))
	if H != 0 {
		goto n
	}
o:
	Q = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[Q].(func(*base.Module, int32))(m, c)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		goto m
	}
c:
	return 0
n:
	I = *(*int32)(unsafe.Add(a, _consts[53]))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	L = 25702016
	N = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = N - J
	O = 25702052
	P = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = P - 1
	goto o
}
func Fn19973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, s, j, b, k, l, t, n, u, v, w, x, y, z, A int32
	var e, o, B, p, c, g, C, D, E, F, G, H, I, J, K, L int32
	var N, O, q, h, P, Q, R, S, T, U, V, W, X, Y, Z, aa int32
	var r, d int32
	_, _, _, _ = G, I, T, V
	f = 0
	if l0 == f {
		d = f
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j == 0 {
		d = f
		goto b
	}
	b = j
e:
	if l2 == 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if k&1 != 0 {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch l {
	case 0, 2:
		goto f
	default:
	}
d:
	Fn20213(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r != 0 {
		b = r
		goto e
	}
	d = 0
b:
	return d
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	Z = 4
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto d
f:
	if k&64 != 0 {
		goto i
	}
	if l == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
k:
	n = Fn20212(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if n == 0 {
		goto l
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	A = z & 241
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
	e = n
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if p == 0 {
		d = e
		goto b
	}
	c = p
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	N = 4
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn20213(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if q != 0 {
		c = q
		goto n
	}
	d = e
	goto b
i:
	e = 2835
	goto m
j:
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	goto k
a:
	return 0
l:
	Fn20213(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 3
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	y = x & 241
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	goto d
o:
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	if C != 0 {
		goto q
	}
r:
	K = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[K].(func(*base.Module, int32))(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
q:
	D = *(*int32)(unsafe.Add(a, _consts[53]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = 25702016
	H = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = H - E
	I = 25702052
	J = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = J - 1
	goto r
g:
	P = *(*int32)(unsafe.Add(a, _consts[55]))
	if P != 0 {
		goto s
	}
t:
	X = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[X].(func(*base.Module, int32))(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto h
s:
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 25702016
	U = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = U - R
	V = 25702052
	W = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = W - 1
	goto t
}
func Fn20449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var n, o, p, q, h, r, s, t, d, u, v, w, x, y, e, z int32
	var A, B, f, C, D, E, F, g, G, H, I, J, K, b int32
	var i, j, k, l, c int64
	_ = A
	if l0 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[55]))
	if p != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, _consts[59]))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = E
h:
	if g != 0 {
		b = g
		goto b
	}
d:
	if l1 != 0 {
		goto i
	}
j:
	if l2 != 0 {
		goto k
	}
l:
	if l3 != 0 {
		goto m
	}
n:
	if l4 != 0 {
		goto o
	}
p:
	if l5 != 0 {
		goto q
	}
e:
	return 0
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(base.B2i32(l3 != 0))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	return b
f:
	n = Fn19876(m, l0, 48)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = n
		goto h
	}
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	h = m.T0[q].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(s) <= 47 {
		goto r
	}
s:
	i = *(*int64)(unsafe.Add(a, _consts[62]))
	if i <= 0 {
		goto c
	}
	j = base.I64_extend_i32_s(h)
	k = int64(*(*uint32)(unsafe.Add(a, _consts[57])))
	if i-j <= k {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
c:
	t = *(*int32)(unsafe.Add(a, _consts[59]))
	d = m.T0[t].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[53]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[57]))
	e = w + y
	*(*int32)(unsafe.Add(a, _consts[57])) = e
	z = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(z) < uint32(e) {
		goto u
	}
v:
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[58]))
	f = B + 1
	*(*int32)(unsafe.Add(a, _consts[58])) = f
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	if uint32(f) <= uint32(C) {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = f
	b = d
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[61])) = 48
	goto s
t:
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	l = *(*int64)(unsafe.Add(a, _consts[66]))
	if l == 0 {
		goto c
	}
	if k < l-j {
		goto c
	}
	goto d
u:
	*(*int32)(unsafe.Add(a, _consts[64])) = e
	goto v
i:
	Fn20066(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	Fn19857(m, l0, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto l
m:
	Fn20066(m, l0, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto n
o:
	Fn19857(m, l0, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	Fn20412(m, l0, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, t, g, i, n, u, v, w, x, c, y, z, A, B, o, C int32
	var b, D, p, E, j, F, q, r, k, G, s, H, l, I, J, d int32
	var e, f int64
	_ = v
	h = l1
	t = m.G0
	g = t - 16
	m.G0 = g
	i = l2
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 2 <= uint32(n-173) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	i = u
	goto d
a:
	m.G0 = g + 16
	return d
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, C, 52)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if b != 0 {
		goto g
	}
	l = 0
	if l2 == l {
		d = l
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, I, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	d = l
	goto a
h:
	v = Fn20515(m, l0, 14106, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19876(m, x, 52)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if c == 0 {
		goto i
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	z = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(z)
	A = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	B = base.B2i32(h == 52)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	if h == 52 {
		goto j
	}
	o = 545261568
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	d = c
	goto a
e:
	switch n - 118 {
	case 0, 36, 37, 38:
	default:
		goto f
	}
	goto h
b:
	return 0
i:
	d = 0
	goto a
j:
	o = 276826112
	goto k
g:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	E = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(E)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	j = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	if l2 == p {
		k = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F & 4194824
	q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if q <= 0 {
		k = j
		goto c
	}
	r = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r
	k = r
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(G)+132))
	if k <= s {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	Fn19917(m, l0, 9242617, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	d = b
	goto a
}
func Fn20901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, W, X, Y, Z, aa, ab, c, ac, ad, p, q, ae, af, r int32
	var s, f, t, ag, ah, ai, u, v, aj, w, x, ak, y, al, am, an int32
	var ao, ap, z, A, aq, ar, as, B, k, C, D, E, F, l, n, G int32
	var H, d, I, at, h, au, J, av, aw, ax, ay, az, g, i, K, aA int32
	var o, aB, aC, aD, aE, aF, aG, aH, L, aI, N, O, P, Q, R, aJ int32
	var S, aK, aL, aM, aN int32
	var e, T, U, aO, aP int64
	var aQ, V float64
	j = m.G0
	b = j + -64
	m.G0 = b
	W = Fn20897(m, l0, l1, l2, j+-48)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	if W == 0 {
		goto c
	}
d:
	m.G0 = b - -64
	return
b:
	return
c:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+58)))
	if Y != 0 {
		goto e
	}
	c = j + -48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if ad == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(q-10000) < 4294952583 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = q
	s = ae
	f = af
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if t&1 == 0 {
		goto i
	}
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	ag = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ag)
j:
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+58)) = uint8(ar)
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	B = as & -2
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(B)
	aO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aP = base.I64_rem_s(aO+43200000, int64(86400000))
	k = base.I32_wrap_i64(aP)
	C = base.I32_div_s(k, int32(3600000))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	D = 60000
	E = base.I32_div_s(k, D)
	F = base.I32_rem_s(base.I32_extend16_s(E), int32(60))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_div(base.F64_convert_i32_s(k-E*D), float64(1000))
	l = C
	n = F
	G = B
k:
	H = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(H)
	d = 10
	I = base.I32_div_s(n, d)
	at = base.I32_rem_s(I, d)
	h = 48
	au = at + h
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(au)
	J = base.I32_div_s(l, d)
	av = base.I32_rem_s(J, d)
	aw = av + h
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aw)
	ax = n - I*d + h
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(ax)
	ay = l - J*d + h
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ay)
	V = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if G&4 != 0 {
		goto l
	}
	L = base.I32_trunc_sat_f64_s(V)
	aI = base.I32_div_s(L, int32(10))
	N = L
	O = 0
	P = 8
	Q = aI
m:
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(O)
	R = 10
	aJ = base.I32_rem_s(N, R)
	S = 48
	aK = aJ + S
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aK)
	aL = base.I32_rem_s(Q, R)
	aM = aL + S
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aM)
	Fn19995(m, l0, b, P, 1, -1)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	goto d
e:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = ab
	n = aa
	G = Z
	goto k
a:
	goto j
i:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(ah)
	ai = base.B2i32(f < 3)
	if f < 3 {
		goto n
	}
	u = f
o:
	v = 306001
	aj = base.I32_div_s(u*v+v, int32(10000))
	w = r - ai
	x = 100
	ak = base.I32_div_u_s(w*36525+172251900, x)
	y = (w + 4800) & 65535
	al = base.I32_div_u_s(y, x)
	am = base.I32_div_u_s(y, int32(400))
	T = base.I64_trunc_sat_f64_s(base.F64_mul(base.F64_add(base.F64_convert_i32_s(s+aj+ak-al+am+38), float64(-1524.5)), float64(8.64e+07)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if an == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aQ = *(*float64)(unsafe.Add(a, uint32(c)+32))
	U = base.I64_extend_i32_s(ao*60000+ap*3600000) + (base.I64_trunc_sat_f64_s(base.F64_add(base.F64_mul(aQ, float64(1000)), float64(0.5))) + T)
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if z == 0 {
		goto a
	}
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+41)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	aq = t&230 | 8
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(c))) = U - base.I64_extend_i32_s(z*60000)
	goto a
f:
	p = 1
	r = 2000
	s = p
	f = p
	goto h
n:
	u = f + 12
	goto o
l:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(az)
	g = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(V, float64(1000)), float64(0.5)))
	i = 10
	K = base.I32_div_s(g, i)
	aA = base.I32_rem_s(K, i)
	o = 48
	aB = aA + o
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aB)
	aC = base.I32_div_s(g, int32(100))
	aD = base.I32_rem_s(aC, i)
	aE = aD + o
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aE)
	aF = g - K*i + o
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(aF)
	aG = base.I32_div_s(g, int32(1000))
	aH = base.I32_div_s(g, int32(10000))
	N = aG
	O = 46
	P = 12
	Q = aH
	goto m
}
func Fn21052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, f, u, i, v, j, w, x, y, z, A, c int32
	var B, d, k, l, g, C, n, D, E, F, h, G, H, o, p, I int32
	var J, K, L, N, O, P, Q, R, S, T, U int32
	var e int64
	_, _ = P, R
	q = m.G0
	b = q - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	s = Fn19861(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
c:
	m.G0 = b + 112
	return
h:
	B = Fn27955(m, c)
	a = m.M
	d = B + 1
	if d == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = k + d
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) <= uint32(g) {
		goto i
	}
	if g != 0 {
		goto j
	}
	n = 64
k:
	e = base.I64_extend_i32_s(n)
l:
	if uint64(e) < uint64(base.I64_extend_i32_u(l)) {
		e = e << 1
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = Fn19861(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto e
	}
	h = Fn19865(m, D, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(e)
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = h
	p = H
m:
	if d != 0 {
		goto n
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I + d
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J - 1
	K = *(*int32)(unsafe.Add(a, _consts[55]))
	if K != 0 {
		goto p
	}
q:
	T = *(*int32)(unsafe.Add(a, _consts[56]))
	m.T0[T].(func(*base.Module, int32))(m, c)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto c
	}
a:
	return
f:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19866(m, b+8, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(i+v))) = uint8(j)
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if w == j {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if x&4 != 0 {
		goto b
	}
	y = Fn19879(m, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
r:
	if c != 0 {
		goto h
	}
	goto g
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = A
	goto r
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto d
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = C
	p = k
	goto m
j:
	n = g
	goto k
n:
	base.MemoryCopy(m, o+p, c, d)
	goto o
p:
	L = *(*int32)(unsafe.Add(a, _consts[53]))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = 25702016
	Q = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[57])) = Q - N
	R = 25702052
	S = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, _consts[58])) = S - 1
	goto q
}
func Fn21207(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, b, g, r, s, t, u, v, w, x, y, z, A int32
	var B, c, C, D, E, F, j, h, G, H, I, J, d, K, L, N int32
	var O, P, e, f, Q, R, S int32
	var k, T, l, i int64
	if l2 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(q)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	switch s {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	switch l2 - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	if g != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	l = T & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if K&144 != 0 {
		goto j
	}
	N = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(N)
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn19995(m, l1, n, o, 1, -1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 0
	}
b:
	return 0
a:
	return 0
c:
	i = *(*int64)(unsafe.Add(a, uint32(e)))
	if i <= 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if Q&144 != 0 {
		goto k
	}
	S = 4
	*(*uint16)(unsafe.Add(a, uint32(f)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(f))) = i
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = O + P<<3
	goto c
g:
	if l2 == 1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = A
	goto c
f:
	switch l2 - 1 {
	case 0:
		goto n
	case 1:
		goto l
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = x + y<<3
	goto c
n:
	if g == 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = *(*int32)(unsafe.Add(a, uint32(t+u<<2)))
	Fn19995(m, l1, v, -1, 1, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = z
	goto c
i:
	switch g {
	case 0:
		goto o
	default:
		goto a
	case 2:
		goto p
	}
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int64)(unsafe.Add(a, uint32(B)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if C&144 == 0 {
		E = 4
		*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(E)
		*(*int64)(unsafe.Add(a, uint32(c))) = k
		return 0
	}
	Fn19920(m, c, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	return 0
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G <= h {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(H+h<<2)))
	Fn19995(m, l1, I, -1, 1, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	return 0
p:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if j < 0 {
		goto a
	}
	h = j
	goto d
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = F & 2147483647
	goto d
j:
	Fn19920(m, d, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	return 0
k:
	Fn19920(m, f, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	return 0
}
func Fn21215(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) {
	a := m.M
	var r, c, h, i, j, s, k, t, b, u, v, w, d, x, y, z int32
	var A, B, l, C, D, n, E, e, F, o, G, f, H, I, J, K int32
	var L, g, N int32
	var O, p, P, q int64
	r = m.G0
	c = r - 96
	m.G0 = c
	h = l1 << 2
	i = l0 + h
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j == 0 {
		goto g
	}
	b = j
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if u != 0 {
		goto c
	}
	v = Fn20025(m, b, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if x&144 != 0 {
		goto i
	}
	z = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(d))) = l2
d:
	A = Fn19905(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	switch A - 100 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
b:
	if b == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 0 < P {
		goto m
	}
n:
	o = Fn19915(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(H)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	I = 65282
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	if o == f {
		goto o
	}
e:
	K = Fn19916(m, e, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = K
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
c:
	m.G0 = c + 96
	return
g:
	O = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = O
	s = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	k = Fn21211(m, l0, s, c+80)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(i+24))) = k
		b = k
		goto h
	}
a:
	return
i:
	Fn19920(m, d, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
j:
	p = Fn19906(m, b, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if p == l3 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = l3
	*(*int64)(unsafe.Add(a, uint32(c+56))) = l2
	if l1 != 0 {
		goto p
	}
	n = 8462597
q:
	*(*int32)(unsafe.Add(a, uint32(c+48))) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l2
	Fn21212(m, l0, 9238754, c+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
k:
	if l1 != 0 {
		goto r
	}
	l = 8462597
s:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int64)(unsafe.Add(a, uint32(c))) = l2
	Fn21212(m, l0, 8836882, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
r:
	l = 8889506
	goto s
p:
	n = 8889506
	goto q
l:
	g = 0
	goto f
m:
	Fn19914(m, e, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto n
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if J == 0 {
		g = 0
		goto f
	}
	goto e
	goto e
}
func Fn21522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, b, u, v, w, x, i, y, z, A, j, f, B, g, e, k int32
	var l, n, C, o, D, E, p, F, G, H, I, J, K, L, N, q int32
	var O, P, Q, R, r, s, h, S, T, U, V, W, c, d, X, Y int32
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	if u != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if w != 0 {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	i = 1
	y = x | i
	*(*uint8)(unsafe.Add(a, uint32(l0)+1684)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1700)))
	A = z | i
	*(*uint8)(unsafe.Add(a, uint32(l0)+1700)) = uint8(A)
	j = 0
	c = j
	d = j
a:
	X = *(*int32)(unsafe.Add(a, _consts[68]))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	m.G0 = b + 16
	return d
d:
	if l5 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	f = Fn21620(m, 8559826, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if f != 0 {
		g = f
		e = f
		goto e
	}
	c = 0
	d = 27
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	if v != 0 {
		goto d
	}
	goto j
e:
	k = l0 + 1688
	l = l0 + 1672
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+1676))
	if C != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1676)) = n
f:
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+1692))
	if D != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1692)) = o
g:
	if l6 == 0 {
		goto l
	}
m:
	p = Fn21523(m, l0, l1, k, l2, g, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if p == 0 {
		goto h
	}
	c = e
	d = p
	goto a
k:
	g = l4
	e = 0
	goto e
b:
	return 0
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2052))
	if I == 0 {
		goto n
	}
o:
	O = Fn21523(m, l0, l1, l, l2, g, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	s = Q
	h = O
p:
	if s&3 != 2 {
		goto q
	}
	switch l3 {
	case 0, 5:
		goto c
	default:
	}
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	U = T | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(U)
	c = e
	d = h
	goto a
s:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1700)))
	H = G | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1700)) = uint8(H)
	goto h
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+440))
	if E&2 == 0 {
		goto s
	}
	goto m
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1684)))
	r = R | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1684)) = uint8(r)
	s = r
	h = 0
	goto p
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1031)))
	if J&64 != 0 {
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1536))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+1540))
	N = Fn21689(m, K, L)
	a = m.M
	q = N
v:
	if q == 0 {
		goto t
	}
	goto o
u:
	q = 1
	goto v
c:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	W = V & 253
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(W)
	c = e
	d = h
	goto a
q:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1700)))
	if S&3 != 2 {
		goto c
	}
	switch l3 {
	case 0, 5:
		goto c
	default:
		goto r
	}
}
func Fn21578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, x, y, i, z, A, d, B, C, j, h, k, l, D, n, b int32
	var o, E, p, F, q, r, G, s, H, c, t, u, v, e int32
	var f, w int64
	g = 43
	if l0 == 0 {
		e = g
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 4 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto g
	}
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = d
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B & -5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0
	if l1 == d {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 0 {
		e = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if D != 0 {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 14672
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	if l2 != 0 {
		goto m
	}
	v = 14674
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = v
c:
	e = 0
b:
	return e
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if y == l1 {
		goto c
	}
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	m.T0[i].(func(*base.Module, int32))(m, z)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto h
	}
o:
	return 0
i:
	h = j
p:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if k != 0 {
		goto q
	}
r:
	if l1 == h {
		e = g
		goto b
	}
	goto j
q:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		h = l
		goto p
	}
	goto r
k:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto s
	}
	b = n
	o = 0
t:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = E << 1 & 4
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if uint32(F) <= uint32(p) {
		goto d
	}
	q = 2
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if r == 0 {
		c = q
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = m.T0[r].(func(*base.Module, int32, int64, int32) int32)(m, G, 0, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto o
	}
	switch s + 1 {
	case 0:
		c = q
		goto a
	case 1:
		goto d
	case 2, 3:
		goto u
	default:
	}
	c = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != 0 {
		b = t
		o = c
		goto t
	}
	if c != 0 {
		return 65
	}
s:
	u = l1 - -64
	w = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(u))) = w
	goto l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	c = o
	goto a
u:
	c = s
	goto a
m:
	v = 14673
	goto n
}
func Fn21731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, q, d, h, e, r, s, f, i, c, t, u, j, v, w int32
	var x, y, k, z, A, B, C, D, E, F, G, H, I, l, J, K int32
	var n, L, o, N, O, P, Q, R, S, g int32
	p = m.G0
	b = p - 48
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+440)))
	if q&32 == 0 {
		goto e
	}
	d = 0
	if l2 == d {
		c = d
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+192))
	if h == 0 {
		c = d
		goto d
	}
	e = h
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	f = int32(uint32(s&8) >> 3)
	if f != 0 {
		c = f
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i != 0 {
		e = i
		goto h
	}
	c = f
d:
	if c != 0 {
		goto e
	}
	Fn21447(m, l0, 8751989, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 8
f:
	m.G0 = b + 48
	return g
e:
	if l0 != 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	*(*int32)(unsafe.Add(a, uint32(l2)+440)) = F & -513
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn21295(m, l0, G, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = I & -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9016486
	l = Fn21717(m, l0, l1, 8580213, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if l != 0 {
		g = l
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = K + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if n == 32 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if L&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if o != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[69]))
	if P <= 0 {
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9016486
	Q = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn21459(m, l0, 9005384, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	S = 32
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(S)
	g = 0
	goto f
a:
	return 0
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if u&8 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto l
	}
m:
	Fn21450(m, l0, 9016389, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	*(*int32)(unsafe.Add(a, uint32(l2)+440)) = x & -513
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if y&8 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, _consts[69]))
	if B <= 0 {
		goto c
	}
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn21459(m, l0, 8654371, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if v <= 0 {
		goto g
	}
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if z <= 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < A {
		goto o
	}
	goto c
j:
	N = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if N <= 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[69]))
	if 0 < O {
		goto k
	}
	goto b
	goto b
}
func Fn23136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var b, f, e, g, h, d, c, i, j, D, k, l int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	if l2 != 0 {
		goto d
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+116)))
	if n != 0 {
		b = 0
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+117)))
	if o != 0 {
		b = 1
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+118)))
	if p != 0 {
		b = 2
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+119)))
	if q != 0 {
		b = 3
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+120)))
	if r != 0 {
		b = 4
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+121)))
	if s != 0 {
		b = 5
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+122)))
	if t != 0 {
		b = 6
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+123)))
	if u != 0 {
		b = 7
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+124)))
	if v != 0 {
		b = 8
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+125)))
	if w != 0 {
		b = 9
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+126)))
	if x != 0 {
		b = 10
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+127)))
	if y != 0 {
		b = 11
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+128)))
	if z != 0 {
		b = 12
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+129)))
	if A != 0 {
		b = 13
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+130)))
	if B != 0 {
		b = 14
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+131)))
	if C == 0 {
		goto f
	}
	b = 15
a:
	f = l1 + 100
	e = int32(*(*int8)(unsafe.Add(a, uint32(b+f))))
	if uint32(e-65) < 26 {
		goto g
	}
	if 25 < uint32(e-97) {
		goto h
	}
	g = -280
i:
	h = *(*int32)(unsafe.Add(a, uint32(g+l0+e&65535<<2)))
	if h != 0 {
		goto j
	}
k:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto e
f:
	return 0
g:
	g = -256
	goto i
h:
	return 0
j:
	d = h
l:
	c = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if l2 != 0 {
		goto m
	}
	N = *(*int64)(unsafe.Add(a, uint32(c)+100))
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	P = *(*int64)(unsafe.Add(a, uint32(c+108)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1+108)))
	if N^O|(P^Q) != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+116))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+116))
	k = 124
	T = *(*int64)(unsafe.Add(a, uint32(c+k)))
	U = *(*int64)(unsafe.Add(a, uint32(l1+k)))
	if R^S|(T^U) != 0 {
		goto b
	}
c:
	return d + 72
b:
	l = *(*int32)(unsafe.Add(a, uint32(d)+140))
	if l != 0 {
		d = l
		goto l
	}
	goto k
m:
	E = *(*int64)(unsafe.Add(a, uint32(c)+68))
	F = *(*int64)(unsafe.Add(a, uint32(l1)+68))
	i = 76
	G = *(*int64)(unsafe.Add(a, uint32(c+i)))
	H = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	if E^F|(G^H) != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(c)+84))
	J = *(*int64)(unsafe.Add(a, uint32(l1)+84))
	j = 92
	K = *(*int64)(unsafe.Add(a, uint32(c+j)))
	L = *(*int64)(unsafe.Add(a, uint32(l1+j)))
	if I^J|(K^L) != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+136)))
	if D == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	goto c
}
func Fn23493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, x, b, d, l, c, h, n, y, i, j, z, o, A, B, p int32
	var q, C, r, s, D, E, t, u, e, F, G, v, H, I, J, K int32
	var L, N, O, P, Q, R, k, w, g int32
	var S, T int64
	_ = O
	f = 0
	x = m.G0
	b = x - 96
	m.G0 = b
	d = f
	l = f
	c = f
	h = f
	n = f
f:
	if d != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < 0 {
		goto h
	}
	s = r >> 5
i:
	if s <= 0 {
		g = c
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	S = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn23494(m, b+16, b, l0, l5)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < D {
		g = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e == -15 {
		goto j
	}
	v = l2 + c
	if e < 0 {
		goto k
	}
	Q = Fn23212(m, l1, v, t, l4, l5)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	k = Q
d:
	w = k + c
	if 0 <= u {
		d = u
		l = e
		c = w
		h = E
		n = t
		goto f
	}
	g = w
b:
	m.G0 = b + 96
	return g
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	switch h {
	case 0:
	default:
		goto a
	case 2:
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto m
	}
	q = p >> 5
n:
	if d < q {
		goto a
	}
	g = c
	goto b
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i < 0 {
		goto o
	}
	j = i >> 5
p:
	if uint32(j) <= uint32(d) {
		goto a
	}
	if d != j-1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i&2 != 0 {
		goto q
	}
	o = z
r:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+o))))
	if A != 39 {
		goto a
	}
	g = c
	goto b
o:
	j = y
	goto p
q:
	o = l0 + 6
	goto r
m:
	q = B
	goto n
h:
	s = C
	goto i
j:
	F = Fn23212(m, l1, l2+c, 65533, 39, l5)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		k = F
		goto d
	}
c:
	return 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, b+16, l3, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if uint32(e) < 4294967281 {
		goto e
	}
	if int32(base.Ui32(int32(32737))>>(uint(e+15)%32))&1 == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))))
	L = Fn23214(m, l1, v, b+16, K, l5)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = Fn26647(m, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	k = L
	goto d
}
func Fn23995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, x, aH, P, y, aI, Q, aJ, d, R, aK, S, T, aL, z, U int32
	var aM, V, aN, aO, aP, aQ, aR, aS, aT, aU, e, f, aV, A, W, aW int32
	var X, B, aX, aY, aZ, p, Y, Z, aa, ab, a0, a1, a2, a3, g, h int32
	var a4, C, ac, a5, ad, D, a6, a7, a8, q, ae, af, ag, ah, r, E int32
	var ai, a9, aj, ak, al, i, j, ba, F, am, bb, an, G, bc, s, ao int32
	var t, H, ap, bd, aq, be, bf, b, bg, ar, bh, as, at, bi, I, u int32
	var J, au, bj, av, aw, ax, k, l, bk, K, ay, bl, az, L, bm, v int32
	var aA, w, N, aB, bn, aC, bo, bp, c, bq, aD, br, aE, aF, bs, n int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, aG, bC, bD, bE, o int32
	_, _ = aN, bv
	O = 0
	x = 1
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if aH != x {
		y = x
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if P&64 != 0 {
		y = x
		goto k
	}
	y = int32(uint32(P&128) >> 7)
k:
	if y == 0 {
		o = O
		goto e
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	if aI&8 != 0 {
		o = O
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	d = Fn24681(m, l1, l0+4, aJ)
	a = m.M
	R = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = base.B2i32(S-T == d)
	if R < 0 {
		goto l
	}
	z = R >> 5
m:
	U = aL | base.B2i32(d == z)
	if d != z {
		o = U
		goto e
	}
	if S-T == d {
		o = U
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aM + d
	V = l0 + 240
	aN = Fn24000(m, V, l1, l2, l3)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aP-aQ == 0 {
		goto b
	}
	aR = Fn25960(m, 11)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn24678(m, l1, aR)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	if aT != 0 {
		goto n
	}
	a0 = Fn25960(m, 12)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	a2 = Fn24678(m, l1, a0)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	if a2 != 0 {
		goto o
	}
	r = l0 + 312
	E = 0
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if ai&1 != 0 {
		b = E
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aj = base.I32_extend16_s(ai)
	if aj < 0 {
		goto p
	}
	ak = aj >> 5
q:
	if ak == 0 {
		b = E
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if al == i {
		b = E
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(j)+4)))
	if F < 0 {
		goto r
	}
	am = F >> 5
s:
	if uint32(am) <= uint32(i) {
		s = 65535
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if F&2 != 0 {
		goto t
	}
	an = bb
u:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1+an))))
	if G&64512 != 55296 {
		s = G
		goto g
	}
	if al <= i+1 {
		s = G
		goto g
	}
	bc = Fn26664(m, j, i)
	a = m.M
	t = bc
v:
	H = Fn26664(m, r, 0)
	a = m.M
	ap = base.B2i32(t == H)
	if t == H {
		b = ap
		goto c
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bd&1 == 0 {
		b = ap
		goto c
	}
	aq = 1
	be = Fn26039(m, t, aq)
	a = m.M
	bf = Fn26039(m, H, aq)
	a = m.M
	b = base.B2i32(be == bf)
c:
	if b != 0 {
		goto w
	}
	I = 1
	u = l0 + 376
	J = 0
	au = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if au&I != 0 {
		c = J
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	av = base.I32_extend16_s(au)
	if av < 0 {
		goto x
	}
	aw = av >> 5
y:
	if aw == 0 {
		c = J
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax == k {
		c = J
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	K = int32(*(*int16)(unsafe.Add(a, uint32(l)+4)))
	if K < 0 {
		goto z
	}
	ay = K >> 5
A:
	if uint32(ay) <= uint32(k) {
		v = 65535
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if K&2 != 0 {
		goto B
	}
	az = bl
C:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+az))))
	if L&64512 != 55296 {
		v = L
		goto h
	}
	if ax <= k+1 {
		v = L
		goto h
	}
	bm = Fn26664(m, l, k)
	a = m.M
	w = bm
D:
	N = Fn26664(m, u, 0)
	a = m.M
	aB = base.B2i32(w == N)
	if w == N {
		c = aB
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if bn&1 == 0 {
		c = aB
		goto d
	}
	aC = 1
	bo = Fn26039(m, w, aC)
	a = m.M
	bp = Fn26039(m, N, aC)
	a = m.M
	c = base.B2i32(bo == bp)
d:
	if c == 0 {
		n = I
		goto f
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	aD = Fn24681(m, l1, u, bq)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	aE = int32(*(*int16)(unsafe.Add(a, uint32(l0)+380)))
	if aE < 0 {
		goto E
	}
	aF = aE >> 5
F:
	if aD != aF {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bs + aD
	n = I
f:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bt-bu == 0 {
		goto b
	}
	bv = Fn24000(m, V, l1, l2, l3)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bx-by == 0 {
		goto b
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	bA = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(bA)
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = Fn23974(m, l0+68, l1, l2, base.I32_extend8_s(n))
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l2)+4)) = uint8(bz)
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bB != bD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	o = aG
e:
	return o
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Q
	return 1
l:
	z = aK
	goto m
a:
	return 0
n:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if A < 0 {
		goto H
	}
	W = A >> 5
I:
	if uint32(W) <= uint32(e) {
		p = 65535
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A&2 != 0 {
		goto J
	}
	X = aW
K:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1+X))))
	if B&64512 != 55296 {
		p = B
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aX <= e+1 {
		p = B
		goto i
	}
	aY = Fn26664(m, f, e)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = aY
	aa = aZ
L:
	if uint32(Z) < 65536 {
		goto M
	}
	ab = 2
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab + aa
	n = 255
	goto f
i:
	if p&63488 == 55296 {
		goto O
	}
	Y = p
P:
	Z = Y
	aa = e
	goto L
H:
	W = aV
	goto I
J:
	X = f + 6
	goto K
O:
	Y = -1
	goto P
M:
	ab = 1
	goto N
o:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if C < 0 {
		goto Q
	}
	ac = C >> 5
R:
	if uint32(ac) <= uint32(g) {
		q = 65535
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if C&2 != 0 {
		goto S
	}
	ad = a5
T:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+ad))))
	if D&64512 != 55296 {
		q = D
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if a6 <= g+1 {
		q = D
		goto j
	}
	a7 = Fn26664(m, h, g)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = a7
	ag = a8
U:
	if uint32(af) < 65536 {
		goto V
	}
	ah = 2
W:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ah + ag
	n = 1
	goto f
j:
	if q&63488 == 55296 {
		goto X
	}
	ae = q
Y:
	af = ae
	ag = g
	goto U
Q:
	ac = a4
	goto R
S:
	ad = h + 6
	goto T
X:
	ae = -1
	goto Y
V:
	ah = 1
	goto W
p:
	ak = a9
	goto q
g:
	if s&63488 == 55296 {
		goto Z
	}
	ao = s
aa:
	t = ao
	goto v
r:
	am = ba
	goto s
t:
	an = j + 6
	goto u
Z:
	ao = -1
	goto aa
w:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	ar = Fn24681(m, l1, r, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	as = int32(*(*int16)(unsafe.Add(a, uint32(l0)+316)))
	if as < 0 {
		goto ab
	}
	at = as >> 5
ac:
	if ar != at {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = bi + ar
	n = 255
	goto f
ab:
	at = bh
	goto ac
x:
	aw = bj
	goto y
h:
	if v&63488 == 55296 {
		goto ad
	}
	aA = v
ae:
	w = aA
	goto D
z:
	ay = bk
	goto A
B:
	az = l + 6
	goto C
ad:
	aA = -1
	goto ae
E:
	aF = br
	goto F
G:
	bE = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	*(*int32)(unsafe.Add(a, uint32(l2)+68)) = bE | 8
	return aG
}
func Fn24258(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, af, b, ag, B, ah, ai, p, aj, ak, al, am, an, C, ao, c int32
	var D, E, ap, q, aq, ar, r, as, at, au, av, aw, F, ax, d, s int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, e, aL, t int32
	var aM, u, aN, G, H, I, J, aO, K, i, L, N, aP, O, aQ, P int32
	var v, aR, w, Q, aS, R, aT, S, l, aU, aV, aW, aX, aY, f, aZ int32
	var x, a0, y, a1, T, U, V, W, a2, X, j, Y, Z, a3, aa, a4 int32
	var ab, z, a5, A, ac, a6, ad, a7, ae, n, a8, o, a9, ba, bb, g int32
	var bc, bd, be, h int32
	k = 0
	af = m.G0
	b = af - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 == l1 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 < ag {
		h = k
		goto b
	}
	B = Fn25405(m, 136)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if B == 0 {
		h = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = Fn24256(m, B, ai, b+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ak <= 0 {
		c = p
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	m.T0[am].(func(*base.Module, int32))(m, p)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	C = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ao <= C {
		c = C
		goto i
	}
	h = k
b:
	m.G0 = b + 16
	return h
m:
	h = 1
	goto b
a:
	return 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 0 < D {
		goto n
	}
	E = Fn25405(m, 136)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if E == 0 {
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = Fn24256(m, E, ar, b+12)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if at <= 0 {
		d = r
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	m.T0[av].(func(*base.Module, int32))(m, r)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	F = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ax <= F {
		d = F
		goto j
	}
	g = 0
c:
	if c == 0 {
		h = g
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m.T0[bd].(func(*base.Module, int32))(m, c)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	h = g
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	g = 0
	goto c
o:
	q = 0
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q < aq {
		g = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	g = q
	goto c
j:
	s = 0
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = m.T0[az].(func(*base.Module, int32, int32) int32)(m, c, b+12)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	aE = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, b+12)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aA != aE {
		o = s
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+32))
	m.T0[aH].(func(*base.Module, int32, int32))(m, c, b+12)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	e = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, b+12)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	if e != 0 {
		goto q
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	m.T0[aV].(func(*base.Module, int32, int32))(m, d, b+12)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
r:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+28))
	f = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, d, b+12)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	if f != 0 {
		goto s
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = base.B2i32(a8 <= 0)
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	m.T0[ba].(func(*base.Module, int32))(m, d)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	g = o
	goto c
q:
	t = 0
	aM = m.G0
	u = aM - 16
	m.G0 = u
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if G < t {
		goto t
	}
	H = G >> 5
u:
	I = 23927650
	J = 0
	aO = Fn26661(m, e, t, H, I, J, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = I
	if aO == J {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if K == 0 {
		l = t
		goto e
	}
	i = K
v:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	if L&1 != 0 {
		goto w
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if O&1 != 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	P = base.I32_extend16_s(L)
	if P < 0 {
		goto x
	}
	v = P >> 5
y:
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	w = base.I32_extend16_s(O)
	if w < 0 {
		goto z
	}
	Q = w >> 5
A:
	if v != Q {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w&2 != 0 {
		goto B
	}
	R = aS
C:
	aT = Fn26659(m, i+4, R, v)
	a = m.M
	if aT != 0 {
		goto k
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if S != 0 {
		i = S
		goto v
	}
	l = 0
e:
	m.G0 = u + 16
	if l != 0 {
		goto p
	}
	o = s
	goto d
t:
	H = aN
	goto u
k:
	l = 1
	goto e
w:
	N = 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if aP&N != 0 {
		l = N
		goto e
	}
	goto f
x:
	v = aQ
	goto y
z:
	Q = aR
	goto A
B:
	R = e + 6
	goto C
s:
	x = 0
	a0 = m.G0
	y = a0 - 16
	m.G0 = y
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if T < x {
		goto D
	}
	U = T >> 5
E:
	V = 23927650
	W = 0
	a2 = Fn26661(m, f, x, U, V, W, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	if a2 == W {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		n = x
		goto g
	}
	j = X
F:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(j)+8)))
	if Y&1 != 0 {
		goto G
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if aa&1 != 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ab = base.I32_extend16_s(Y)
	if ab < 0 {
		goto H
	}
	z = ab >> 5
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	A = base.I32_extend16_s(aa)
	if A < 0 {
		goto J
	}
	ac = A >> 5
K:
	if z != ac {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if A&2 != 0 {
		goto L
	}
	ad = a6
M:
	a7 = Fn26659(m, j+4, ad, z)
	a = m.M
	if a7 != 0 {
		goto l
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(j)+68))
	if ae != 0 {
		j = ae
		goto F
	}
	n = 0
g:
	m.G0 = y + 16
	if n != 0 {
		goto r
	}
	o = s
	goto d
D:
	U = a1
	goto E
l:
	n = 1
	goto g
G:
	Z = 1
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if a3&Z != 0 {
		n = Z
		goto g
	}
	goto h
H:
	z = a4
	goto I
J:
	ac = a5
	goto K
L:
	ad = f + 6
	goto M
}
func Fn24843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, q, d, W, X, b, r, y, Y, z, e, Z, s, A, aa, h int32
	var ab, t, i, u, B, C, D, j, ac, E, ad, F, G, c, ae, af int32
	var ag, ah, ai, H, aj, ak, al, I, f, k, J, am, l, an, v, n int32
	var w, K, L, N, o, ao, O, ap, P, aq, Q, ar, R, x, g, as int32
	var at, p, au, av, aw, ax, ay, S, az, T, U, aA, aB, aC, aD int32
	_, _, _, _ = af, ah, aA, aC
	V = m.G0
	q = V + -64
	m.G0 = q
	d = Fn26638(m, q, l2, -1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = m.G0
	b = X - 144
	m.G0 = b
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if y&1 == r {
		goto e
	}
f:
	Fn26629(m, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
b:
	m.G0 = b + 144
	aC = Fn26647(m, d)
	a = m.M
	aD = m.ExcPending
	if aD == 0 {
		m.G0 = q - -64
		return l3
	}
a:
	return 0
g:
	s = 0
	A = 129
	aa = m.G0
	h = aa - 16
	m.G0 = h
	if b == 0 {
		F = s
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < 0 {
		goto i
	}
	i = t >> 5
j:
	if s < i {
		goto k
	}
	u = i
l:
	B = i - u
	if e < B {
		goto m
	}
	C = B
n:
	D = 0
	if D <= e {
		goto o
	}
	j = D
p:
	if j <= A {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	ad = Fn26907(m, b, A, j, h+12)
	a = m.M
	F = ad
h:
	m.G0 = h + 16
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(F+b))) = uint8(G)
	c = Fn26805(m, G, 23947992, b+140)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = Fn26792(m, c, 23948114, c, b+140)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = Fn26792(m, c, b, c, b+140)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if 0 < H {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if I < 0 {
		goto t
	}
	f = I >> 5
u:
	if f&-2 != 2 {
		x = H
		g = 0
		goto c
	}
	k = 0
	J = 129
	am = m.G0
	l = am - 16
	m.G0 = l
	if b == 0 {
		P = k
		goto v
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if v < 0 {
		goto w
	}
	n = v >> 5
x:
	if k < n {
		goto y
	}
	w = n
z:
	K = n - w
	if f < K {
		goto A
	}
	L = K
B:
	N = 0
	if N <= f {
		goto C
	}
	o = N
D:
	if o <= J {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	ap = Fn26907(m, b, J, o, l+12)
	a = m.M
	P = ap
v:
	m.G0 = l + 16
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(P+b))) = uint8(aq)
	Q = Fn26794(m, c, b, b+136, b+140)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R != 2 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	x = k
	g = Q
c:
	if 0 < x {
		p = g
		goto d
	}
	if g != 0 {
		p = g
		goto d
	}
	as = Fn26794(m, c, 23948127, b+136, b+140)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	p = as
d:
	Fn26767(m, c)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if p == 0 {
		goto H
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ax&1 != 0 {
		goto I
	}
J:
	S = 0
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	T = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if T < S {
		goto K
	}
	U = T >> 5
L:
	aA = Fn26644(m, l3, S, U, p, 0, aw)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto b
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = base.I32_extend16_s(y)
	if z < 0 {
		goto M
	}
	e = z >> 5
N:
	if e < 129 {
		goto g
	}
	goto f
M:
	e = Y
	goto N
i:
	i = ab
	goto j
k:
	u = s
	goto l
m:
	C = e
	goto n
o:
	j = C
	goto p
q:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t&2 != 0 {
		goto O
	}
	E = ac
P:
	Fn26399(m, u<<1+E, b, j)
	a = m.M
	goto r
O:
	E = l1 + 6
	goto P
s:
	Fn26767(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn26629(m, l3)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto b
t:
	f = al
	goto u
w:
	n = an
	goto x
y:
	w = k
	goto z
A:
	L = f
	goto B
C:
	o = L
	goto D
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if v&2 != 0 {
		goto Q
	}
	O = ao
R:
	Fn26399(m, w<<1+O, b, o)
	a = m.M
	goto F
Q:
	O = d + 6
	goto R
G:
	x = R
	g = Q
	goto c
H:
	Fn26629(m, l3)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto b
I:
	ay = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(ay)
	goto J
K:
	U = az
	goto L
}
func Fn24862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, c, s, t, l, h, d, u, v, n, o, p, q, w, x int32
	var y, e, z, f, A, B, C, D, E, i, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, g, S, T, U, V, W, j, X, k, Y int32
	var Z int32
	var aa int64
	r = m.G0
	b = r - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23940124
	c = Fn25528(m, l0+4, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch t {
	case 0:
		l = 9355702
		goto d
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
b:
	m.G0 = b + 144
	return l0
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(Y+k))) = uint8(Z)
	goto b
e:
	d = Fn27955(m, h)
	a = m.M
	if d == 0 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24872(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	j = Fn25405(m, d+1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	if j == 0 {
		goto b
	}
	if d == 0 {
		k = d
		goto c
	}
	base.MemoryCopy(m, j, h, d)
	k = d
	goto c
d:
	h = l
	goto e
j:
	l = c + 14
	goto d
k:
	h = c + 23
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	switch u {
	case 0:
		p = 9355702
		goto f
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn25569(m, b+84, q, b+140)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 37
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(e)
	aa = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn26434(m, b+8, e, e, b+28, e, e, b+140)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if f == 0 {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24872(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = Fn25405(m, f+1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
	if i == 0 {
		goto h
	}
	if f != 0 {
		goto p
	}
q:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(G+f))) = uint8(H)
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+140))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if J != 0 {
		goto r
	}
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+92)))
	if N != 0 {
		goto t
	}
i:
	if I <= 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24872(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Fn25405(m, 4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = g
	if g == 0 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(T)
	U = int32(*(*uint16)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	k = 3
	goto c
f:
	q = p
	goto g
m:
	p = c + 19
	goto f
n:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if n != 0 {
		goto u
	}
	o = 9355702
v:
	q = o
	goto g
u:
	o = n
	goto v
o:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn24872(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto h
p:
	base.MemoryCopy(m, i, C, f)
	goto q
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn25407(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto s
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn25407(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn25466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, s, t, u, v, w, x, d, e, f, y, z, A, B int32
	var C, D, E, F, g, h, i, G, H, I, J, K, L, j, b, N int32
	var k, O, P, c, Q, l, R, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p <= 0 {
		goto i
	}
	o = 0
j:
	return o
i:
	switch l0 - 2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	case 4:
		goto o
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I <= 0 {
		goto p
	}
	n = 0
q:
	o = n
	goto j
o:
	G = Fn25624(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
n:
	A = *(*int32)(unsafe.Add(a, _consts[74]))
	if A == 2 {
		goto b
	}
	B = Fn26496(m, 25705756)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto b
	}
	Fn25460(m, 8967906, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[75])) = E
	Fn26497(m, 25705756)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, _consts[76]))
	if h != 0 {
		goto r
	}
	i = 0
s:
	return i
m:
	y = Fn25622(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return y
l:
	s = *(*int32)(unsafe.Add(a, _consts[74]))
	if s == 2 {
		goto d
	}
	t = Fn26496(m, 25705756)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	Fn25460(m, 8967906, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, _consts[75])) = w
	Fn26497(m, 25705756)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	e = *(*int32)(unsafe.Add(a, _consts[76]))
	if e != 0 {
		goto t
	}
	f = 0
u:
	return f
k:
	q = Fn25623(m, l1)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
a:
	return 0
d:
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	if d <= 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	goto e
t:
	f = e + 16
	goto u
b:
	g = *(*int32)(unsafe.Add(a, _consts[75]))
	if g <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	goto c
r:
	i = h + 4
	goto s
p:
	J = *(*int32)(unsafe.Add(a, _consts[77]))
	if J == 2 {
		goto f
	}
	K = Fn26496(m, 25706076)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < j {
		c = j
		goto g
	}
	b = Fn25405(m, 4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if b == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[78])) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 23968568
	Fn26125(m, 15, 17544)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = P
g:
	*(*int32)(unsafe.Add(a, _consts[79])) = c
	Fn26497(m, 25706076)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
h:
	R = *(*int32)(unsafe.Add(a, _consts[78]))
	n = R
	goto q
f:
	l = *(*int32)(unsafe.Add(a, _consts[79]))
	if l <= 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto h
v:
	k = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	c = k
	goto g
}
func Fn26513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, t, d, e, k, b, u, L, v, w, N, x, O, h, c, l int32
	var y, P, z, n, A, B, C, o, p, D, Q, E, q, F, G, r int32
	var s, H, R, I, J, K, f, g, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l5 == j {
		goto c
	}
	t = l2 + 1
	d = j
	e = 0
d:
	k = d + 1
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b == 59 {
		goto e
	}
	if uint32(l1) <= uint32(b) {
		goto f
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0+b<<1))))
	if w != 65534 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	x = N | b<<8
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0+x<<1))))
	h = x
	c = O
	l = d + 2
h:
	if c == 65535 {
		goto i
	}
	if l3 != 0 {
		goto j
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
	if G == 0 {
		goto k
	}
	r = 0
	s = G
l:
	H = int32(uint32(s)>>3) & 28
	R = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80])))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[80]))) = int32(int64(R) | int64(I<<(uint(s)%32)))
	J = r + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r+(c+t)))))
	if K != 0 {
		r = J
		s = K
		goto l
	}
	f = J
a:
	g = l
	i = f + e
b:
	if l5 != g {
		d = g
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	return e
f:
	u = int32(uint32(b)>>3) & 28
	L = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80]))) = int32(int64(L) | int64(v<<(uint(b)%32)))
	g = k
	i = e + v
	goto b
g:
	h = b
	c = w
	l = k
	goto h
i:
	y = int32(uint32(h)>>3) & 28
	P = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80])))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[80]))) = int32(int64(P) | int64(z<<(uint(h)%32)))
	g = l
	i = e + z
	goto b
j:
	n = l3 + h
	A = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		f = A
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l2+c))))
	if B == 0 {
		goto m
	}
	o = 0
	p = B
n:
	D = int32(uint32(p)>>3) & 28
	Q = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[80]))) = int32(int64(Q) | int64(E<<(uint(p)%32)))
	q = o + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o+(c+t)))))
	if F != 0 {
		o = q
		p = F
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(q)
	f = q
	goto a
m:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(C)
	f = C
	goto a
k:
	f = 0
	goto a
}
func Fn26953(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var n, D, E, t, b, e, u, f, g, d, h, F, c, G, H, I int32
	var J, v, K, L, i, N, O, P, Q, o, R, S, T, U, j, p int32
	var w, x, q, V, y, W int32
	var r, X, z, A, k, l, Y, B, s, C int64
	_ = P
	n = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < n {
		goto f
	}
	t = base.I32_wrap_i64(l1)
	if t < 0 {
		goto g
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if l1&2147483647 < r {
		goto h
	}
	b = base.I32_wrap_i64(r)
i:
	if l2 != 0 {
		goto c
	}
	if b <= 0 {
		goto c
	}
	f = b
	g = 1
	d = b - 1
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	A = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	F = base.I32_rem_s(d, int32(16))
	c = d - F
	k = base.I64_extend_i32_s(c)
	if A != k {
		goto j
	}
	C = A
k:
	q = f - base.I32_wrap_i64(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = q
	if g == 0 {
		goto l
	}
	y = base.B2i32(0 < q)
m:
	W = m.G0
	m.G0 = W + 32
	return y
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e
	g = 0
	d = e - u&base.B2i32(z == base.I64_extend_i32_s(e))
	goto a
n:
	X = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	e = n
	z = X
	u = 0
	goto d
g:
	if l2 != 0 {
		goto n
	}
	f = n
	g = 1
	d = 0
	goto a
h:
	b = t
	goto i
c:
	if l2 != 0 {
		e = b
		z = r
		u = base.B2i32(0 < b)
		goto d
	}
	f = b
	g = 1
	d = b
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if c == G {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c == I {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v == K {
		goto q
	}
	i = v
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+60))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto e
	}
	l = 0
	o = i
s:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+20))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(T)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if Y < l+k {
		j = i
		goto b
	}
	if l != 15 {
		l = l + 1
		o = o + 2
		goto s
	}
	j = i
b:
	p = 16
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
	B = base.I64_extend_i32_s(c + p)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	s = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	if s < B {
		goto t
	}
	x = p
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = x
	C = k
	goto k
o:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = H
	goto b
p:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = J
	goto b
q:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = L
	goto r
e:
	return 0
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	w = base.I32_wrap_i64(s) - c
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = w
	x = w
	goto u
l:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	y = base.B2i32(q < V)
	goto m
}
func Fn27090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, z, e, A, B, C, D, E, h, l, n, F, G, b, H, o int32
	var p, I, J, K, q, L, N, f, O, P, Q, R, r, S, T, g int32
	var U, V, W, X, s, Y, Z, t, i, aa, ab, ac, u, ad, ae, af int32
	var ag, ah, ai, v, w, aj, ak, al, x, am, an, ao, j, k, ap, aq int32
	var ar, as, at, y, au, c int32
	d = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	A = Fn27085(m, l0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if l2 == 0 {
		goto g
	}
	if 65536 <= uint32(l3) {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if h == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = G
	b = h
j:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	H = 80
	o = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	p = o + 5
	I = Fn27147(m, p, l0)
	a = m.M
	if I != 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = o + 1
	q = 0
l:
	if q < 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	N = Fn27955(m, l1)
	a = m.M
	f = N + 1
	O = Fn27147(m, L+f, l0)
	a = m.M
	if O != 0 {
		goto m
	}
	if f != 0 {
		goto n
	}
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = R + f
	r = 0
p:
	if r < 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	T = Fn27955(m, l2)
	a = m.M
	g = T + 1
	U = Fn27147(m, S+g, l0)
	a = m.M
	if U != 0 {
		goto q
	}
	if g != 0 {
		goto r
	}
s:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = X + g
	s = 0
t:
	if s < 0 {
		goto b
	}
	if l3 == 0 {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	Y = Fn27153(m, l3, 2, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		goto b
	}
	t = l3
	i = l4
u:
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = Fn27153(m, aa, 4, l0)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if ab < 0 {
		goto b
	}
	u = t - 1
	if u != 0 {
		t = u
		i = i + 4
		goto u
	}
v:
	af = Fn27157(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af < 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if ah == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ao = Fn27955(m, l2)
	a = m.M
	j = ao + 1
	k = Fn27977(m, j)
	a = m.M
	if k == 0 {
		goto e
	}
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, k, l2, j)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if ap == 1 {
		goto y
	}
z:
	ar = Fn27162(m, l0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	if ar < 0 {
		goto b
	}
A:
	Fn27086(m, l0, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	c = 1
c:
	m.G0 = e + 16
	return c
a:
	return 0
f:
	Fn27161(m, l0, 8598737, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = d
	goto c
g:
	Fn27161(m, l0, 8598704, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = d
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65535
	Fn27161(m, l0, 8957960, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = d
	goto c
i:
	l = Fn27977(m, 12)
	a = m.M
	if l != 0 {
		b = l
		goto j
	}
	n = 0
	Fn27161(m, l0, 8397341, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = n
	goto c
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 0 {
		goto B
	}
C:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = b
	c = 0
	goto c
k:
	q = -1
	goto l
m:
	r = -1
	goto p
n:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, P+Q, l1, f)
	goto o
q:
	s = -1
	goto t
r:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, V+W, l2, g)
	goto s
d:
	ad = Fn27153(m, 0, 2, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad < 0 {
		goto b
	}
	goto v
w:
	ai = 83
	v = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	w = v + 5
	aj = Fn27147(m, w, l0)
	a = m.M
	if aj != 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(ak+al))) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = v + 1
	x = 0
E:
	if x < 0 {
		goto b
	}
	am = Fn27157(m, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if am < 0 {
		goto b
	}
	goto x
D:
	x = -1
	goto E
y:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	if aq < 65536 {
		goto A
	}
	goto z
B:
	Fn27978(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto C
}
func Fn27836(m *base.Module, l0 float64) float64 {
	a := m.M
	var e, f, x, g int64
	var b, k, l int32
	var y, z, A, n, o, p, B, C, c, h, D, E, F, G, H, i float64
	var q, j, r, d, s, t, u, v, w float64
	e = base.I64_reinterpret_f64(l0)
	b = base.I32_wrap_i64(int64(uint64(e)>>52)) & 2047
	if uint32(b-969) < 63 {
		goto b
	}
	if uint32(b) < 969 {
		goto c
	}
	if uint32(b) < 1033 {
		k = 0
		goto a
	}
	if e == -4503599627370496 {
		goto d
	}
	if b == 2047 {
		goto e
	}
	if e < 0 {
		goto f
	}
	z = Fn27833(m, 0, float64(3.105036184601418e+231))
	a = m.M
	return z
a:
	A = *(*float64)(unsafe.Add(a, _consts[81]))
	n = *(*float64)(unsafe.Add(a, _consts[82]))
	o = base.F64_add(base.F64_mul(l0, A), n)
	p = base.F64_sub(o, n)
	B = *(*float64)(unsafe.Add(a, _consts[83]))
	C = *(*float64)(unsafe.Add(a, _consts[84]))
	c = base.F64_add(base.F64_mul(p, B), base.F64_add(base.F64_mul(p, C), l0))
	h = base.F64_mul(c, c)
	D = *(*float64)(unsafe.Add(a, _consts[85]))
	E = *(*float64)(unsafe.Add(a, _consts[86]))
	F = *(*float64)(unsafe.Add(a, _consts[87]))
	G = *(*float64)(unsafe.Add(a, _consts[88]))
	f = base.I64_reinterpret_f64(o)
	l = base.I32_wrap_i64(f) << 4 & 2032
	H = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	i = base.F64_add(base.F64_mul(base.F64_mul(h, h), base.F64_add(base.F64_mul(c, D), E)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(c, F), G)), base.F64_add(H, c)))
	x = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	g = x + f<<45
	if k == 0 {
		goto g
	}
	w = base.F64_reinterpret_i64(g)
	return base.F64_add(base.F64_mul(w, i), w)
b:
	k = b
	goto a
c:
	return float64(1)
d:
	return float64(0)
e:
	return base.F64_add(l0, float64(1))
f:
	y = Fn27833(m, 0, float64(1.2882297539194267e-231))
	a = m.M
	return y
g:
	if f&2147483648 == 0 {
		goto h
	}
	j = base.F64_reinterpret_i64(g + 4602678819172646912)
	r = base.F64_mul(j, i)
	d = base.F64_add(r, j)
	if base.F64_lt(d, float64(1)) != 0 {
		goto i
	}
	u = d
j:
	v = base.F64_mul(u, float64(2.2250738585072014e-308))
k:
	return v
h:
	q = base.F64_reinterpret_i64(g - 4544132024016830464)
	v = base.F64_mul(base.F64_add(base.F64_mul(q, i), q), float64(5.486124068793689e+303))
	goto k
i:
	s = float64(1)
	t = base.F64_add(d, s)
	u = base.F64_add(base.F64_add(t, base.F64_add(base.F64_add(r, base.F64_sub(j, d)), base.F64_add(d, base.F64_sub(s, t)))), float64(-1))
	goto j
}
func Fn27888(m *base.Module, l0 int32) int32 {
	a := m.M
	var G, ap, aq, ar, as, at, au, t, av, aw, ax, ay, u, H, d, v int32
	var az, aA, aB, aC, w, b, x, I, J, n, K, L, g, N, y, O int32
	var e, aD, h, P, aE, aF, aG, aH, Q, aI, aJ, aK, o, R, p, S int32
	var aL, aM, aN, aO, z, T, k, U, V, W, aP, aQ, aR, aS, A, c int32
	var B, X, Y, q, Z, aa, i, ab, C, ac, f, aT, j, ad, aU, aV int32
	var aW, aX, ae, aY, aZ, a0, r, af, s, D, a1, a2, a3, ag, a4, a5 int32
	var a6, a7, ah, ai, aj, a8, a9, E, ak, al, l, am, F, an, ba int32
	var bb, ao int64
	_, _, _, _ = aJ, aZ, a5, bb
	G = 0
	ap = m.G0
	m.G0 = ap - 32
	aq = m.G0
	if aq < G {
		goto i
	}
	if l0 == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if aP < 0 {
		goto k
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aR = 25709512
	aS = *(*int32)(unsafe.Add(a, _consts[91]))
	if aS != aR {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, _consts[92]))
	if aQ&-1073741825 == A {
		s = 0
		goto d
	}
	c = l0 + 68
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 0 {
		goto n
	}
	X = A
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	Y = 1
	if B == 0 {
		s = Y
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = A | 1073741824
	if q != 0 {
		goto p
	}
	aa = Z
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if q == 0 {
		s = Y
		goto d
	}
	i = q
r:
	if i&1073741824 == 0 {
		goto s
	}
	f = i
t:
	aT = m.G0
	j = aT - 16
	m.G0 = j
	ad = -100
u:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU != f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV != f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW != f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX != f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	ae = ad + 4
	if ae != 0 {
		ad = ae
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY != f {
		goto a
	}
v:
	aZ = Fn27966(m, c, f, 0)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0 == f {
		goto v
	}
a:
	m.G0 = j + 16
w:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r != 0 {
		goto x
	}
	af = Z
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if r != 0 {
		i = r
		goto r
	}
	s = 1
d:
	D = s
z:
	a1 = base.B2i32(D == 0)
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a2 == a3 {
		goto f
	}
	ag = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, l0, ag, ag)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a7 != 0 {
		goto f
	}
	ah = -1
	if a1 == 0 {
		ak = ah
		goto g
	}
	F = ah
h:
	an = F
A:
	ba = m.G0
	m.G0 = ba + 32
	return an
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ar = *(*int32)(unsafe.Add(a, _consts[93]))
	if ar != 0 {
		goto B
	}
	t = G
C:
	av = *(*int32)(unsafe.Add(a, _consts[94]))
	if av != 0 {
		goto D
	}
	u = t
E:
	H = *(*int32)(unsafe.Add(a, _consts[95]))
	if H != 0 {
		goto F
	}
	W = u
G:
	an = W
	goto A
B:
	as = *(*int32)(unsafe.Add(a, _consts[93]))
	at = Fn27888(m, as)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		t = at
		goto C
	}
c:
	return 0
D:
	aw = *(*int32)(unsafe.Add(a, _consts[94]))
	ax = Fn27888(m, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto c
	}
	u = ax | t
	goto E
F:
	d = H
	v = u
H:
	az = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if az < 0 {
		goto I
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	aB = 25709512
	aC = *(*int32)(unsafe.Add(a, _consts[91]))
	if aC != aB {
		goto J
	}
K:
	w = *(*int32)(unsafe.Add(a, _consts[92]))
	if aA&-1073741825 == w {
		p = 0
		goto e
	}
	b = d + 68
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 0 {
		goto L
	}
	I = w
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	J = 1
	if x == 0 {
		p = J
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	K = w | 1073741824
	if n != 0 {
		goto N
	}
	L = K
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if n == 0 {
		p = J
		goto e
	}
	g = n
P:
	if g&1073741824 == 0 {
		goto Q
	}
	e = g
R:
	aD = m.G0
	h = aD - 16
	m.G0 = h
	P = -100
S:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	if aF != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(b)))
	if aG != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	if aH != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	Q = P + 4
	if Q != 0 {
		P = Q
		goto S
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)))
	if aI != e {
		goto b
	}
T:
	aJ = Fn27966(m, b, e, 0)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if aK == e {
		goto T
	}
b:
	m.G0 = h + 16
U:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		goto V
	}
	R = K
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if o != 0 {
		g = o
		goto P
	}
	p = 1
e:
	S = p
X:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aL != aM {
		goto Y
	}
	z = v
Z:
	if base.B2i32(S == 0) == 0 {
		goto aa
	}
ab:
	V = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if V != 0 {
		d = V
		v = z
		goto H
	}
	W = z
	goto G
I:
	S = 0
	goto X
J:
	Fn27768(m)
	a = m.M
	goto K
L:
	I = x
	goto M
N:
	L = n
	goto O
Q:
	N = g | 1073741824
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == y {
		goto ac
	}
	O = y
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if g != y {
		goto U
	}
	e = N
	goto R
ac:
	O = N
	goto ad
V:
	R = o
	goto W
Y:
	aN = Fn27888(m, d)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto c
	}
	z = aN | v
	goto Z
aa:
	T = d + 68
ae:
	k = *(*int32)(unsafe.Add(a, uint32(T)))
	if k != k {
		goto af
	}
	U = 0
ag:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if k != k {
		goto ae
	}
	goto ab
af:
	U = k
	goto ag
k:
	D = 0
	goto z
l:
	Fn27768(m)
	a = m.M
	goto m
n:
	X = B
	goto o
p:
	aa = q
	goto q
s:
	ab = i | 1073741824
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == C {
		goto ah
	}
	ac = C
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if i != C {
		goto w
	}
	f = ab
	goto t
ah:
	ac = ab
	goto ai
x:
	af = r
	goto y
g:
	al = l0 + 68
aj:
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	if l != l {
		goto ak
	}
	am = 0
al:
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	if l != l {
		goto aj
	}
	F = ak
	goto h
f:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ai != aj {
		goto am
	}
an:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ao
	if D == 0 {
		F = E
		goto h
	}
	ak = E
	goto g
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bb = m.T0[a8].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(ai-aj), 1)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto c
	}
	goto an
ak:
	am = l
	goto al
}
