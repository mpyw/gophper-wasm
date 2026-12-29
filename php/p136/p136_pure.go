//go:build !arm64 && !amd64

package p136

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p135"
	"unsafe"
)

func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, c, r, s, t, u, v, w, f, x, y, z, A, B, g, C int32
	var D, E, F, G, h, H, I, J, K, L, i, N, O, P, Q, R int32
	var j, S, T, U, V, W, k, X, Y, Z, aa, ab, d, ac, ad, ae int32
	var af, ag, ah, ai, l, aj, ak, al int32
	var am, an, n, b, o, e, p float64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if q == 0 {
		goto b
	}
	c = l0 - 16
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch r - 1 {
	case 0:
		goto d
	default:
	case 5:
		goto e
	}
b:
	ak = Fn11562(m, l0, l1, l2, l3)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return ak
e:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if ad^1702260329|(ae^29810) != 0 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if af == 4 {
		goto f
	}
	ah = Fn11642(m, l2, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	l = ah
g:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = l
	return l2
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch s - 100 {
	case 0:
		goto h
	default:
		goto b
	case 2:
	case 4:
		goto i
	case 5:
		goto j
	case 9:
		goto k
	case 15:
		goto l
	case 21:
		goto m
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if Y == 5 {
		goto n
	}
	an = Fn11654(m, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = an
o:
	b = base.F64_mul(n, float64(1e+06))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto p
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto q
	}
	d = base.I32_trunc_sat_f64_s(b)
c:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(ac)+48)) = base.I64_extend_i32_s(d)
	return l2
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if T == 4 {
		goto r
	}
	V = Fn11642(m, l2, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	k = V
s:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = base.I64_extend_i32_s(k)
	return l2
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if O == 4 {
		goto t
	}
	Q = Fn11642(m, l2, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = Q
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = base.I64_extend_i32_s(j)
	return l2
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if I == 4 {
		goto v
	}
	K = Fn11642(m, l2, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = K
w:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = base.I64_extend_i32_s(i)
	return l2
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if D == 4 {
		goto x
	}
	F = Fn11642(m, l2, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = F
y:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = base.I64_extend_i32_s(h)
	return l2
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if y == 4 {
		goto z
	}
	A = Fn11642(m, l2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = A
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_s(g)
	return l2
m:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if t == 4 {
		goto B
	}
	v = Fn11642(m, l2, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
C:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(x))) = base.I64_extend_i32_s(f)
	return l2
B:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = u
	goto C
a:
	return 0
z:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = z
	goto A
x:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = E
	goto y
v:
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = J
	goto w
t:
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = P
	goto u
r:
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = U
	goto s
n:
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = am
	goto o
p:
	Fn11653(m, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	d = 0
	goto c
q:
	Fn11653(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	o = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), o)), b)
	if base.F64_lt(e, float64(0)) != 0 {
		goto D
	}
	p = e
E:
	d = base.I32_trunc_sat_f64_u(p)
	goto c
D:
	p = base.F64_add(base.F64_ceil(e), o)
	goto E
f:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = ag
	goto g
}
func Fn276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Y, g, t, Z, u, aa, ab, k, ac, v, ad, ae, af, l, w, ag int32
	var x, y, z, A, B, ah, ai, aj, ak, b, n, c, o, al, h, C int32
	var D, E, am, F, e, an, ao, ap, aq, p, ar, q, as, at, au, av int32
	var G int32
	var d, H, i, f, I, J, j, K, L, N, O, P, aw, Q, r, R int64
	var S, T, U, V, s, W, X int64
	_, _ = aj, ap
	Y = m.G0
	g = Y - 16
	m.G0 = g
	t = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != t {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = l0 + 48
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ac == 4 {
		goto e
	}
	ad = Fn9553(m, k, g+12, 1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad == 0 {
		x = 9
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = af
g:
	if 0 <= l {
		goto h
	}
	w = 1
	Fn9538(m, w, 9212670, 0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	x = w
f:
	y = k
	z = x
	A = 1
i:
	B = 0
	Fn9530(m, z, A, B, B, y)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	m.G0 = g + 16
	return
h:
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = Fn9574(m, l1, ai)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = 16
	c = b - n
	o = ab - n
	al = m.G0
	h = al - n
	m.G0 = h
	d = base.I64_extend_i32_u(l)
	if d == 0 {
		goto j
	}
	H = 0
	i = *(*int64)(unsafe.Add(a, uint32(o)))
	f = 32
	I = int64(uint64(i) >> (uint(f) % 64))
	J = int64(uint64(d) >> (uint(f) % 64))
	j = 4294967295
	K = i & j
	L = d & j
	N = K * L
	O = int64(uint64(N)>>(uint(f)%64)) + K*J
	P = L*I + O&j
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = d*H + H*i + I*J + int64(uint64(O)>>(uint(f)%64)) + int64(uint64(P)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(h))) = N&j | P<<(uint(f)%64)
	D = 13
	aw = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if aw != 0 {
		e = D
		goto b
	}
	Q = d * i
	r = 1000000000
	R = base.I64_div_u_s(d, r)
	S = int64(*(*uint32)(unsafe.Add(a, uint32(o)+8)))
	T = (d - R*r) * S
	U = base.I64_div_u_s(T, r)
	V = U + S*R
	if uint64(V^-1) < uint64(Q) {
		e = D
		goto b
	}
	s = V + Q
	if 9223372035 < uint64(s) {
		e = 10
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	W = T - U*1000000000
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(W)
	E = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+12)))
	if s|W == 0 {
		goto k
	}
	F = am
l:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(F)
	e = E
b:
	m.G0 = h + 16
	if e != 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2147483648 <= uint64(X) {
		goto n
	}
	p = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(X)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar & q
	as = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at & q
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au & q
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b-p))))
	if av != 0 {
		goto o
	}
	G = 2
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto c
d:
	u = 1
	Fn9529(m, u, u)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		y = 0
		z = t
		A = 0
		goto i
	}
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	l = v
	goto g
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(C)
	e = 0
	goto b
k:
	F = E
	goto l
m:
	Fn263(m, e)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto c
n:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = Fn9987(m, ao, 9231871, 0)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
o:
	G = 3
	goto p
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, b, t, E, j, u, v, p, f, g, k, l, n, c, F, w int32
	var q, G, H, h, I, x, J, K, L, N, O, P, Q, R, y, S int32
	var z, A, r, s, T, o, U, V, i, B, C, W, X, D int32
	var e int64
	_, _, _ = L, Q, U
	d = m.G0
	b = d + -64
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 435
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 436
	if l1 == 0 {
		goto g
	}
	t = Fn13356(m, d+-56, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if t != 0 {
		i = t
		goto b
	}
	j = l1 + 1
	if uint32(l5) < uint32(j) {
		goto h
	}
	u = j
i:
	if l5 != 0 {
		goto j
	}
	v = j
k:
	p = base.B2i32(l4 == 47)
l:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	g = v
	k = f
	l = f
	n = f
m:
	c = Fn9507(m, l, 1, g, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
	z = -4
	if l == 0 {
		o = z
		goto c
	}
	r = z
	s = l
d:
	Fn9443(m, s)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	o = r
c:
	U = Fn13360(m, d+-56)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	i = o
b:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = B
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	if uint32(i-3) < 4294967287 {
		goto o
	}
	C = 2 - i
p:
	W = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	D = -1
q:
	m.G0 = b - -64
	return D
g:
	i = -3
	goto b
a:
	return 0
h:
	u = l5
	goto i
j:
	v = u
	goto k
r:
	r = -4
	s = c
	goto d
e:
	A = 1
	if uint32(h) <= uint32(l5-1) {
		g = g + int32(uint32(g)>>3) + A
		k = h
		l = c
		n = n + A
		goto m
	}
	goto r
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + k
	w = g - k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	q = Fn13358(m, d+-56, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = w - H + k
	switch q + 5 {
	case 0:
		goto s
	default:
	case 5:
		goto t
	case 6:
		goto u
	}
	Fn9443(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if (p^-1|base.B2i32(q != -3))&1 != 0 {
		o = q
		goto c
	}
v:
	Q = Fn13360(m, d+-56)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	y = Fn13356(m, d+-56, -15)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if y == 0 {
		p = 0
		goto l
	}
	i = y
	goto b
f:
	Fn9443(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if p != 0 {
		goto v
	}
	o = -3
	goto c
u:
	x = Fn9491(m, c, h+1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(x+h))) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	L = Fn13360(m, d+-56)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	D = 0
	goto q
s:
	if uint32(n) <= 98 {
		goto e
	}
	r = -5
	s = c
	goto d
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if I == 0 {
		goto f
	}
	if 99 <= uint32(n) {
		goto f
	}
	goto e
o:
	C = 9
	goto p
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var H, b, I, x, y, d, J, K, z, L, N, q, O, r, s, A int32
	var t, u, e, v, w, j, k, o, B, P, C, f, l, g, c, Q int32
	var R, S, n, h, i, D, E, T, F, U, V, p, W, G int32
	H = m.G0
	b = H - 80
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = I + (x-base.B2i32(x != 0))*432
	d = y + l4
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J != 0 {
		goto i
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y)+160)))
	if N != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	Fn1776(m, 8811573, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
g:
	G = -1
k:
	m.G0 = b + 80
	return G
i:
	if l8 != 0 {
		goto l
	}
	z = l5
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l6
	Fn1776(m, 9261667, b - -64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto g
l:
	K = Fn28022(m, d)
	a = m.M
	z = K
	goto m
a:
	return 0
d:
	w = 0
	if e&255 == w {
		n = e
		h = w
		goto b
	}
	if l3 == 0 {
		n = e
		h = w
		goto b
	}
	j = e
	k = 0
n:
	o = j & 255
	if 0 <= base.I32_extend8_s(j) {
		goto o
	}
p:
	B = Fn28014(m, l7, o)
	a = m.M
	P = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if P == o&255 {
		goto q
	}
	C = 0
r:
	if C != 0 {
		goto h
	}
	g = j
	c = k
e:
	if c != l5 {
		n = g
		h = c
		goto b
	}
	if g&255 == 0 {
		n = g
		h = c
		goto b
	}
	if l8 != 0 {
		goto s
	}
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if R&64 == 0 {
		p = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	Fn1776(m, 8428245, b+48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	p = c
f:
	if p != 0 {
		G = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	Fn1751(m, l0, 9262564, b+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto g
u:
	r = q
	s = l2
v:
	A = r & 255
	if base.B2i32(5 <= uint32(A-9))&base.B2i32(A != 32) != 0 {
		e = r
		v = s
		goto d
	}
	t = s + 1
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if 0 < u {
		r = u
		s = t
		goto v
	}
	e = u
	v = t
	goto d
j:
	q = int32(*(*int8)(unsafe.Add(a, uint32(l2))))
	if 0 < q {
		goto u
	}
	e = q
	v = l2
	goto d
b:
	i = n & 255
	if uint32(i-9) < 5 {
		goto c
	}
	if i == 32 {
		goto c
	}
	D = base.I32_extend8_s(n)
	if 0 <= D {
		goto w
	}
x:
	E = Fn28014(m, l7, i)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if T == i&255 {
		goto y
	}
	F = 0
z:
	if F != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1776(m, 9269055, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	if l8 == 0 {
		p = h
		goto f
	}
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(V)
	p = h
	goto f
h:
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(j)
	f = k + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+(v+1)))))
	if l == 0 {
		g = l
		c = f
		goto e
	}
	if uint32(l3) <= uint32(f) {
		g = l
		c = f
		goto e
	}
	if uint32(f) < uint32(l5) {
		j = l
		k = f
		goto n
	}
	g = l
	c = f
	goto e
o:
	if base.B2i32(uint32(o-48) < 10)|base.B2i32(uint32(o|32-97) < 26) != 0 {
		goto h
	}
	goto p
q:
	C = B
	goto r
s:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(l5+d-1))) = uint8(Q)
	goto t
w:
	if base.B2i32(uint32(i-48) < 10)|base.B2i32(uint32(i|32-97) < 26) != 0 {
		goto c
	}
	goto x
y:
	F = E
	goto z
}
func Fn1842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, f, s, t, g, u, v, w, l, d, c, x, n, o, y, h int32
	var z, A, B, p, C, i, D, E, F, G, j, H, k, I, J, K int32
	var e, q, L, N, O, P, Q, R, S, T, b int32
	r = m.G0
	f = r - 16
	m.G0 = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if 321 <= uint32(t) {
		goto d
	}
	l = l1 & 1048576
	if l != 0 {
		goto e
	}
	d = 1072
f:
	c = Fn9490(m, (d+24)&1272)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	n = c + 16
	if d != 0 {
		goto g
	}
h:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(y)
	h = Fn648(m, c, f+12)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if A&64 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	if h == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = Fn649(m, G, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if j == 0 {
		goto j
	}
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(q)+12))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = Fn629(m, h, q+16, L, e, e, j, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	Fn650(m, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if 0 <= O {
		b = e
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	if R != 0 {
		b = e
		goto a
	}
	if l1&268435456 != 0 {
		goto k
	}
	Fn11805(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = e
a:
	m.G0 = f + 16
	return b
d:
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if u != 0 {
		b = g
		goto a
	}
	if l1&268435456 != 0 {
		goto m
	}
	Fn11805(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = g
	goto a
m:
	Fn11805(m, l0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
		b = -1
		goto a
	}
b:
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = g
	goto a
e:
	d = 1097
	goto f
g:
	if l != 0 {
		goto o
	}
	o = 20739280
p:
	base.MemoryCopy(m, n, o, d)
	goto h
o:
	o = 20738176
	goto p
i:
	i = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if D != 0 {
		b = i
		goto a
	}
	if l1&268435456 != 0 {
		goto q
	}
	Fn11805(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = i
	goto a
q:
	Fn11805(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = i
	goto a
j:
	k = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	if I != 0 {
		b = k
		goto a
	}
	if l1&268435456 != 0 {
		goto s
	}
	Fn11805(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if l1&134217728 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = k
	goto a
s:
	Fn11805(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = k
	goto a
k:
	Fn11805(m, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = -1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = e
	goto a
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, aE, b, aF, z, K, A, c, B, C, L, N, O, D, aG, i int32
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, E, ad int32
	var d, j, g, ae, aH, aI, af, h, e, k, ag, aJ, aK, aL, ah, aM int32
	var ai, aN, aj, ak, t, aO, aP, al, F, l, aQ, n, u, o, am, aR int32
	var aS, aT, an, aU, ao, aV, ap, aq, v, aW, aX, ar, G, p, aY, H int32
	var I, as, at, aZ, a0, au, av, aw, q, ax, a1, a2, a3, ay, a4, az int32
	var a5, aA, aB, w, a6, a7, aC, J, r, a8, aD, a9, s, x, ba, f int32
	var bb int64
	y = 0
	aE = m.G0
	b = aE - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aF != 7 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = l2
	A = y
	c = y
p:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if B == 0 {
		goto f
	}
	if B != 46 {
		goto q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+40))
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = (au - 1) & A
	if av != 0 {
		goto r
	}
	aw = 0
s:
	if a0 == aw+A {
		goto f
	}
	f = -999
a:
	m.G0 = b + 16
	return f
o:
	f = -1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	ba = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = ba
	A = s
	c = x
	goto p
t:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = 0
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if a1&4 != 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(az+(a5|c)<<2)))
	if aA == -1 {
		J = ax
		goto c
	}
	aB = aA
v:
	w = aB + az
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if a6 != c {
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if a7 != 0 {
		goto g
	}
	r = w
h:
	if r == 0 {
		goto i
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if a8 != 6 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if a9 == d {
		goto w
	}
i:
	f = -1000 - g
	goto a
f:
	f = 0
	goto a
q:
	C = b + 12
	L = b + 8
	N = b + 4
	O = 0
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aG = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[5]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	P = *(*int32)(unsafe.Add(a, uint32(L)))
	Q = P & (i - 1)
	if Q != 0 {
		goto x
	}
	R = O
y:
	*(*int32)(unsafe.Add(a, uint32(L))) = R + P
	S = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(i) < uint32(S) {
		goto z
	}
	T = i
A:
	*(*int32)(unsafe.Add(a, uint32(N))) = T
	U = D + 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if 9 < uint32((V-48)&255) {
		goto B
	}
	W = V
	X = O
	Y = U
C:
	Z = 10
	aa = 255
	ab = 48
	ac = X*Z + W&aa - ab
	E = Y + 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if uint32((ad-ab)&aa) < uint32(Z) {
		W = ad
		X = ac
		Y = E
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = E
	d = ac
D:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ae = d*j + g
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+40))
	if uint32(aI) < uint32(ae) {
		goto E
	}
	if uint32((B-65)&255) < 26 {
		goto F
	}
	if base.B2i32(j == 1)&base.B2i32(2 <= uint32(d)) != 0 {
		goto t
	}
	if d == 0 {
		s = g
		x = c
		goto b
	}
	af = d
	h = g
	e = c
G:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if aJ&4 != 0 {
		goto H
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+(aN|e)<<2)))
	if aj == -1 {
		F = ag
		goto d
	}
	ak = aj
I:
	t = ak + ai
	aO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if aO != e {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if aP != 0 {
		goto j
	}
	l = t
k:
	if l != 0 {
		goto J
	}
K:
	f = -1000 - h
	goto a
x:
	R = i - Q
	goto y
z:
	T = S
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	d = 1
	goto D
E:
	f = -999
	goto a
F:
	s = ae
	x = c
	goto b
L:
	s = as
	x = I
	goto b
M:
	n = e + 1
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if j == 8 {
		goto N
	}
	H = h + z
	switch j - 2 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(u)
l:
	I = n
Q:
	as = h + j
	at = af - 1
	if at != 0 {
		af = at
		h = as
		e = I
		goto G
	}
	goto L
d:
	l = F
	goto k
H:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if uint32(e) < uint32(aK) {
		goto R
	}
S:
	l = 0
	goto k
R:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ah = aL + e<<4
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+8)))
	if aM != 0 {
		F = ah
		goto d
	}
	goto S
T:
	F = ag
	goto d
j:
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if al != -1 {
		ak = al
		goto I
	}
	goto T
J:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if aQ == 4 {
		goto M
	}
	goto K
N:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = 0
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if aR&4 != 0 {
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+(aV|n)<<2)))
	if ap == -1 {
		G = am
		goto e
	}
	aq = ap
V:
	v = aq + ao
	aW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if aW != n {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aX != 0 {
		goto m
	}
	p = v
n:
	if p != 0 {
		goto W
	}
X:
	f = -1000 - h
	goto a
Y:
	bb = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	*(*int64)(unsafe.Add(a, uint32(h+z))) = base.I64_extend_i32_u(u) | bb<<32
	I = e + 2
	goto Q
e:
	p = G
	goto n
U:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(n) < uint32(aS) {
		goto Z
	}
aa:
	p = 0
	goto n
Z:
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = aT + n<<4
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(an)+8)))
	if aU != 0 {
		G = an
		goto e
	}
	goto aa
ab:
	G = am
	goto e
m:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if ar != -1 {
		aq = ar
		goto V
	}
	goto ab
W:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if aY == 4 {
		goto Y
	}
	goto X
P:
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	goto l
O:
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(u)
	goto l
r:
	aw = au - av
	goto s
w:
	if d != 0 {
		goto ac
	}
ad:
	s = d + g
	x = c + 1
	goto b
c:
	r = J
	goto h
u:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(c) < uint32(a2) {
		goto ae
	}
af:
	r = 0
	goto h
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ay = a3 + c<<4
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if a4 != 0 {
		J = ay
		goto c
	}
	goto af
ag:
	J = ax
	goto c
g:
	aC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aC != -1 {
		aB = aC
		goto v
	}
	goto ag
ac:
	base.MemoryCopy(m, g+z, aD+16, d)
	goto ad
}
func Fn3804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, r, s, t, u, i, v, w, x, y, j, g, h, k int32
	var l, d, z, A, B, C, n, D, E, F, G, H, I, J, K, o int32
	var L, N, O, P, Q, c, e, f, R int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto l
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	switch b&15 - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	if l0 == 126 {
		c = b + 2
		goto a
	}
	if b == 16 {
		goto o
	}
	if 127 < uint32(l0) {
		goto g
	}
	if b != 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if 0 <= t {
		goto c
	}
	f = -1
h:
	R = m.G0
	m.G0 = R + 32
	return f
l:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e
	goto h
c:
	e = 0
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = c
	goto c
n:
	if l0 != 125 {
		goto j
	}
	if b != 18 {
		goto j
	}
	c = 0
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b & -16
	if 93 < uint32(l0-33) {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if 93 < uint32(j-33) {
		goto k
	}
	g = l0 + j*192
	switch g - 6372 {
	case 0:
		d = 12539
		goto e
	default:
	case 6:
		goto p
	case 8:
		goto q
	}
	h = g - 192
	if h&32736 == 7200 {
		goto f
	}
	if uint32(h-6368) < 11 {
		goto f
	}
	k = g - 128
	if k == 6499 {
		goto f
	}
	if uint32(h-7547) < 10 {
		goto f
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[6]))))
	if l != 0 {
		d = l
		goto e
	}
f:
	d = -1
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if 0 <= B {
		goto c
	}
	f = -1
	goto h
g:
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, i, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if 0 <= x {
		goto c
	}
	e = i
	goto d
o:
	if base.B2i32(71 < uint32(l0-48))&base.B2i32(9 <= uint32(l0-33)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = l0
	c = 17
	goto a
b:
	return 0
k:
	n = -1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, n, D)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if 0 <= F {
		goto c
	}
	e = n
	goto d
q:
	d = 8741
	goto e
p:
	d = 8213
	goto e
j:
	switch l0 - 123 {
	case 0:
		goto r
	case 1, 2:
		goto i
	case 3:
		goto s
	default:
	}
	if l0 == 10 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b - 2
	o = -1
	L = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, o, L)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if 0 <= O {
		goto c
	}
	e = o
	goto d
t:
	c = b - 2
	goto a
u:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = Q - 2
	goto a
s:
	if b != 2 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, 126, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if 0 <= J {
		goto u
	}
	f = -1
	goto h
r:
	if b != 2 {
		goto i
	}
	c = 16
	goto a
}
func Fn4885(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, c, e, b, I, J, K, f, L, N, r, O, P, Q, s, R int32
	var S, T, U, V, W, X, t, Y, u, v, Z, aa, w, ab, x, d int32
	var ac, y, ad, g, h, i, ae, z, j, k, l, A, B, C, n, D int32
	var o, E, F, af, ag, ah, p, G, ai, aj, ak, al, am, an, q int32
	var ao, ap, aq, ar, as int64
	_ = am
	H = m.G0
	c = H - 48
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn9477(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.MemoryCopy(m, b, e, int32(232))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+228)))
	K = J & 65279
	*(*uint16)(unsafe.Add(a, uint32(b)+228)) = uint16(K)
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if L&64 == 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if s != 0 {
		goto j
	}
k:
	Fn4828(m, b+200)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn11260(m, c, 112, 3602, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn11328(m, c, e+36, 3712)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	Fn11326(m, c, 3713, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	ao = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = as
	t = 0
	Fn11260(m, b+124, 4, t, t)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	u = b + 80
	v = 0
	Fn11260(m, u, 4, v, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn11328(m, u, e+80, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	if w != 0 {
		goto l
	}
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	ag = Fn11291(m, 25547364, af, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if ag == 0 {
		q = -1
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[8])) = 0
	p = 0
	*(*int32)(unsafe.Add(a, _consts[9])) = p
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if G == p {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	aj = Fn11298(m, 25547412, ai, G, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = Fn11316(m, 25547364, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	q = -1
c:
	m.G0 = c + 48
	return q
a:
	return 0
f:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N + 1
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = Fn9500(m, r, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	goto i
j:
	R = Fn9499(m, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = R
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, _consts[10]))
	x = w * 24
	d = ab
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if ac == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != h {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(y))) = b
b:
	E = 24
	F = x - E
	if F != 0 {
		x = F
		d = d + E
		goto n
	}
	goto m
o:
	i = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i != ae {
		goto b
	}
	z = 16
	j = 0
	if i == j {
		o = j
		goto e
	}
	k = g + z
	l = h + z
	A = i
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if B == C {
		goto r
	}
	o = B - C
e:
	if o != 0 {
		goto b
	}
	goto p
r:
	n = 1
	D = A - n
	if D != 0 {
		k = k + n
		l = l + n
		A = D
		goto q
	}
	o = j
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	q = p
	goto c
}
func Fn4934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, A, b, B, o, C, e, D, E, p, F, G, f, H, I, q int32
	var J, K, g, L, N, r, O, P, h, i, s, t, u, v, Q, j int32
	var R, c, S, T, d, w, U, V, k, l, W int32
	var x, y, z, X, Y, Z, aa int64
	n = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 3 {
		goto g
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto h
	}
	p = 1
	F = Fn9553(m, e, b+12, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		h = e
		i = p
		goto c
	}
i:
	f = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto j
	}
	q = 2
	J = Fn9553(m, f, b+8, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		h = f
		i = q
		goto c
	}
k:
	g = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto l
	}
	r = 3
	O = Fn9553(m, g, b+4, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto d
	}
	h = g
	i = r
c:
	s = h
	t = i
	u = 9
m:
	v = 0
	Fn9530(m, u, t, v, v, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j <= -2 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c <= -2 {
		goto o
	}
	if c == -1 {
		goto e
	}
	if j <= c {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn9538(m, 2, 8956809, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
g:
	o = 3
	Fn9529(m, o, o)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		s = n
		t = n
		u = 1
		goto m
	}
a:
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto i
j:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	goto d
n:
	Fn9538(m, 2, 9206992, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
o:
	Fn9538(m, 3, 9206992, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_s(c)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_s(j)
	d = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(w) <= 15 {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 28
	l = -1
f:
	if l == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	U = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if U == 0 {
		goto r
	}
s:
	z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	X = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(X) <= uint64(z) {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, _consts[11])) = 63
	l = -1
	goto f
r:
	base.MemoryFill(m, int32(25666384), int32(255), int32(256))
	x = 1024
	*(*int64)(unsafe.Add(a, _consts[13])) = x
	*(*int64)(unsafe.Add(a, _consts[14])) = x
	y = 8388608
	*(*int64)(unsafe.Add(a, _consts[15])) = y
	*(*int64)(unsafe.Add(a, _consts[16])) = y
	V = 1
	*(*uint8)(unsafe.Add(a, _consts[12])) = uint8(V)
	goto s
v:
	Z = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[17]))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[18]))) = aa
	l = 0
	goto f
t:
	k = w << 4
	Y = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
	if uint64(z) <= uint64(Y) {
		goto v
	}
	goto u
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[19])) = W
	goto b
}
func Fn4958(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, af, b, ag, c, q, r, ah, s, h, t, u, v, ai, aj, w int32
	var x, y, z, ak, al, am, an, ao, ap, aq, d, A, B, ar, C, as int32
	var j, at, e, D, E, k, F, G, H, I, J, K, L, au, l, f int64
	var N, O, n, P, Q, R, S, T, U, V, av, o, aw, g, W, X int64
	var p, Y, Z, aa, ab, ac, ad, ae, ax int64
	_ = ao
	i = 0
	af = m.G0
	b = af - 80
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(ag-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(q) {
		goto e
	}
	if q == 0 {
		goto c
	}
	h = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t != 6 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	d = u
g:
	if d != 0 {
		goto h
	}
	A = b + 72
i:
	B = b + 16
	l = int64(*(*int32)(unsafe.Add(a, uint32(A))))
	f = 32
	N = 1132846948
	O = int64(uint64(l) >> (uint(f) % 64))
	n = 4294967295
	P = 2681009733
	Q = l & n
	R = P * Q
	S = int64(uint64(R)>>(uint(f)%64)) + P*O
	T = Q*N + S&n
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = l*2549297995355413924 + 0 + N*O + int64(uint64(S)>>(uint(f)%64)) + int64(uint64(T)>>(uint(f)%64))
	*(*int64)(unsafe.Add(a, uint32(B))) = R&n | T<<(uint(f)%64)
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	V = U - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(c))) = V
	av = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = av + base.I64_extend_i32_u(base.B2i32(uint64(V) < uint64(U))) + 5220163216168088568
a:
	m.G0 = b + 80
	return
h:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ar == 16 {
		goto j
	}
	Fn9538(m, 1, 8758492, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	goto a
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = aq
	goto g
c:
	al = Fn4941(m, b+48, 16, 1)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	if al == -1 {
		goto l
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+48))
	at = *(*int64)(unsafe.Add(a, uint32(b)+56))
	e = 32
	D = 1132846948
	E = int64(uint64(j) >> (uint(e) % 64))
	k = 4294967295
	F = 2681009733
	G = j & k
	H = F * G
	I = int64(uint64(H)>>(uint(e)%64)) + F*E
	J = G*D + I&k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j*2549297995355413924 + at*4865540595714422341 + D*E + int64(uint64(I)>>(uint(e)%64)) + int64(uint64(J)>>(uint(e)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = H&k | J<<(uint(e)%64)
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	L = K - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	au = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = au + base.I64_extend_i32_u(base.B2i32(uint64(L) < uint64(K))) + 5220163216168088568
	goto a
d:
	Fn9530(m, w, y, 0, z, x)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto a
e:
	r = 1
	Fn9529(m, 0, r)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		s = 0
		w = r
		x = s
		y = i
		z = s
		goto d
	}
b:
	return
m:
	v = 1
	ai = Fn9560(m, h, b+76, b+72, v)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		goto k
	}
	w = 9
	x = h
	y = v
	z = 29
	goto d
f:
	switch t - 1 {
	case 0:
		goto c
	default:
		goto m
	case 3:
		A = h
		goto i
	}
l:
	an = *(*int32)(unsafe.Add(a, _consts[20]))
	ao = Fn9987(m, an, 8934418, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
j:
	C = b + 32
	o = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	g = 32
	W = 1132846948
	X = int64(uint64(o) >> (uint(g) % 64))
	p = 4294967295
	Y = 2681009733
	Z = o & p
	aa = Y * Z
	ab = int64(uint64(aa)>>(uint(g)%64)) + Y*X
	ac = Z*W + ab&p
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = o*2549297995355413924 + aw*4865540595714422341 + W*X + int64(uint64(ab)>>(uint(g)%64)) + int64(uint64(ac)>>(uint(g)%64))
	*(*int64)(unsafe.Add(a, uint32(C))) = aa&p | ac<<(uint(g)%64)
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ae = ad - 6043960321096071782
	*(*int64)(unsafe.Add(a, uint32(c))) = ae
	ax = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ax + base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(ad))) + 5220163216168088568
	goto a
}
func Fn5023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = m.T0[l3].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, l2, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = l4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5353(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5502(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3819
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5314(m, l0, b, 9014816, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5314(m, l0, b, 9014808, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9014316, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9028939, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5035(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5319(m, l0, b, 9112875, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5036(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5319(m, l0, b, 9014326, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5038(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9029883, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9029883, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5545(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3824
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9084114, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5044(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5320(m, l0, b, 9013301, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5045(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5325(m, l0, b, 9031024, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5488(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3826
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5320(m, l0, b, 9013308, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5052(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9064096, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9038234, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5458(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3834
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9109507, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5489(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3835
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9120935, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5064(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5322(m, l0, b, 9115985, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5067(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5320(m, l0, b, 9028387, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9075450, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5070(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5344(m, l0, b, 9092198, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5344(m, l0, b, 9092187, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5073(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9014692, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9014685, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5076(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5377(m, l0, b, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5507(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3838
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5350(m, l0, b, 9065647, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5459(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3827
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5079(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5350(m, l0, b, 9065627, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5459(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3827
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9075457, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5374(m, l0, b, 9102978, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5082(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5374(m, l0, b, 9102979, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5322(m, l0, b, 9078135, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5320(m, l0, b, 9015023, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5495(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3822
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5322(m, l0, b, 9115994, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5459(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3827
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5344(m, l0, b, 9126261, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5089(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9120149, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5090(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5344(m, l0, b, 9078381, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5316(m, l0, b, 9062748, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9042198, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5459(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3827
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5096(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5344(m, l0, b, 9062758, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5470(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3825
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5098(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5333(m, l0, b, 9120166, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5420(m, l0, b, 9108561, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5420(m, l0, b, 9108552, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5420(m, l0, b, 9031218, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5114(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5420(m, l0, b, 9031207, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5115(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9111017, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5116(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9111004, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, c, H, I, b, J, K, L, N, O, P, s, Q, R, d, h int32
	var S, t, T, u, U, V, W, l, v, X, Y, Z, aa, w, ab, ac int32
	var ad, i, ae, x, y, n, e, o, g, z, p, A, B, j, k, C int32
	var D, af, ag, ah, q, ai, aj, f, ak, al, E, am, r, an, F, ao int32
	_, _ = K, ac
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H == 8 {
		goto f
	}
g:
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	K = Fn9987(m, J, 8413250, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	s = 0
	Q = Fn5422(m, l0, b, 9030874, 14, s, c, c+4, s)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if S&2 != 0 {
		goto k
	}
	X = Fn5451(m, b, h, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if 0 <= X {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	N = Fn5550(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 <= N {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto h
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(I-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if w == 0 {
		goto m
	}
	if w&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if t != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = W
	v = V
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+144))
	u = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(T-u) {
		l = u
		v = t
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+v, h, d)
	goto t
m:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ac = Fn5468(m, l0, l1, b, 0, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
e:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(aj)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	an = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if F&65280 == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ao + 1
	goto b
n:
	x = 9123169
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if y == 0 {
		goto v
	}
	n = i + 1
	e = x
	o = 6
	g = y
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != z {
		j = e
		k = g
		goto c
	}
	if z == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	A = e + p
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if B != 0 {
		n = n + p
		e = A
		o = o - p
		g = B
		goto w
	}
	j = A
	k = 0
c:
	C = j
	D = k
x:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	Fn9443(m, i)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if D-af == 0 {
		goto e
	}
	goto o
v:
	C = x
	D = 0
	goto x
u:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if E&65280 == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
	goto b
}
func Fn5119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5314(m, l0, b, 9029072, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5491(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3820
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5129(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9020930, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5544(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3821
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9079741, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5323(m, l0, b, 9079735, c, c+4, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5468(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3818
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5328(m, l0, b, 9108499, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5493(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3845
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5162(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5335(m, l0, b, 9060056, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5501(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3847
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5164(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5335(m, l0, b, 9074007, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5501(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3847
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5172(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5349(m, l0, b, 9065641, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5512(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3849
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5349(m, l0, b, 9065640, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5512(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3849
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5349(m, l0, b, 9065634, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5512(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3849
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5349(m, l0, b, 9065633, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5512(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3849
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5210(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5339(m, l0, b, 9119017, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5471(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3853
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5211(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5339(m, l0, b, 9119006, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5471(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3853
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5212(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5339(m, l0, b, 9119044, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5471(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3853
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5340(m, l0, b, 9119042, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5473(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3854
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5340(m, l0, b, 9119041, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5473(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3854
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5215(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5340(m, l0, b, 9119028, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5473(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3854
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5291(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, c, G, H, b, I, J, K, L, N, O, P, Q, d, h, R int32
	var s, S, t, T, U, V, l, u, W, X, Y, Z, v, aa, ab, ac int32
	var i, ad, w, x, n, e, o, g, y, p, z, A, j, k, B, C int32
	var ae, af, ag, q, ah, ai, f, aj, ak, D, al, r, am, E, an int32
	_, _ = J, ab
	F = m.G0
	c = F - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if G == 8 {
		goto f
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[21]))
	J = Fn9987(m, I, 8413250, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 16
	return
i:
	P = Fn5382(m, l0, b, 9062805, c, c+4, 0, c+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+120)))
	if R&2 != 0 {
		goto k
	}
	W = Fn5451(m, b, h, d)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if 0 <= W {
		goto d
	}
	Fn9443(m, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	L = Fn5550(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto i
	}
	Fn5017(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto h
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(H-8)))
	if b != 0 {
		goto l
	}
	goto g
a:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	Fn9443(m, h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if v == 0 {
		goto m
	}
	if v&2 != 0 {
		goto e
	}
	i = Fn5463(m, b, c+12)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s != 0 {
		goto p
	}
q:
	Fn11750(m, b+136, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	V = *(*int32)(unsafe.Add(a, uint32(b)+140))
	l = V
	u = U
r:
	if d != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d + l
	goto d
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+144))
	t = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if uint32(d) < uint32(S-t) {
		l = t
		u = s
		goto r
	}
	goto q
s:
	base.MemoryCopy(m, l+u, h, d)
	goto t
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = Fn5494(m, l0, l1, b, 0, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto b
e:
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = Fn5554(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(q))) = 3839
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	*(*uint8)(unsafe.Add(a, uint32(q)+4)) = uint8(ai)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if aj != 10 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if E&65280 == 0 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	goto b
n:
	w = 9123169
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if x == 0 {
		goto v
	}
	n = i + 1
	e = w
	o = 6
	g = x
w:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != y {
		j = e
		k = g
		goto c
	}
	if y == 0 {
		j = e
		k = g
		goto c
	}
	if o == 0 {
		j = e
		k = g
		goto c
	}
	p = 1
	z = e + p
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A != 0 {
		n = n + p
		e = z
		o = o - p
		g = A
		goto w
	}
	j = z
	k = 0
c:
	B = j
	C = k
x:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Fn9443(m, i)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if C-ae == 0 {
		goto e
	}
	goto o
v:
	B = w
	C = 0
	goto x
u:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if D&65280 == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	goto b
}
func Fn5444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, ae, f, af, ag, ah, ai, v, b, D, E, aj, F, g, ak, al int32
	var am, G, an, H, ao, I, J, k, ap, aq, K, w, l, n, L, h int32
	var ar, as, at, au, x, N, y, O, av, aw, ax, P, ay, Q, az, R int32
	var S, o, aA, aB, T, z, p, q, U, c, aC, aD, aE, aF, A, V int32
	var i, aG, aH, aI, W, aJ, X, aK, Y, Z, r, aL, aM, aa, B, s int32
	var t, ab, d, aN, aO, aP, aQ, C, aR, j, e, ac, aS, ad, aT int32
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	if l0 == u {
		goto r
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch ae - 1 {
	case 0, 1:
		goto h
	default:
	case 5:
		goto s
	case 6:
		goto t
	}
	ah = Fn11655(m, l0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	v = ah
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	return 0
r:
	return -1
h:
	return -1
t:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(D-3) <= 4294967293 {
		goto u
	}
	if D == 2 {
		goto v
	}
	V = Fn11258(m, b, 8512598, 4)
	a = m.M
	if V == 0 {
		goto w
	}
	t = V
x:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if uint32(ab-1) < 2 {
		goto b
	}
	if ab == 6 {
		goto y
	}
	aP = Fn11655(m, t)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	C = aP
z:
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	j = C
c:
	if j != 0 {
		goto A
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ac&64 != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = aS - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto d
	}
	if ac&128 != 0 {
		goto B
	}
	Fn9443(m, e)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto h
s:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if af&64 != 0 {
		v = f
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ag + 1
	v = f
	goto i
a:
	return 0
u:
	E = 0
	Fn8929(m, E, 2, 9288545, E)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return -1
b:
	aR = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = aR
	goto c
v:
	F = Fn11258(m, b, 8602770, 4)
	a = m.M
	if F == 0 {
		goto C
	}
	n = F
D:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if uint32(L-1) < 2 {
		goto j
	}
	if L == 6 {
		goto E
	}
	at = Fn11655(m, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = at
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
j:
	N = Fn11258(m, b, 8512598, 4)
	a = m.M
	if N == 0 {
		goto F
	}
	q = N
G:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if uint32(U-1) < 2 {
		goto b
	}
	if U == 6 {
		goto H
	}
	aE = Fn11655(m, q)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	A = aE
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	j = A
	goto c
C:
	g = 0
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ak&4 != 0 {
		goto J
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(H+(ao|g)<<2)))
	if I == -1 {
		w = g
		goto e
	}
	J = I
K:
	k = J + H
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if ap != g {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aq != 0 {
		goto l
	}
	l = k
m:
	if l == 0 {
		goto j
	}
	n = l
	goto D
e:
	l = w
	goto m
J:
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(g) < uint32(al) {
		goto L
	}
M:
	l = 0
	goto m
L:
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = am + 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if an != 0 {
		w = G
		goto e
	}
	goto M
N:
	w = g
	goto e
l:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K != -1 {
		J = K
		goto K
	}
	goto N
E:
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ar&64 != 0 {
		x = h
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
	x = h
	goto k
F:
	y = 1
	O = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if av&4 != 0 {
		goto O
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(Q+(az|y)<<2)))
	if R == -1 {
		z = O
		goto f
	}
	S = R
P:
	o = S + Q
	aA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aA != y {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if aB != 0 {
		goto n
	}
	p = o
o:
	if p == 0 {
		goto b
	}
	q = p
	goto G
f:
	p = z
	goto o
O:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(y) < uint32(aw) {
		goto Q
	}
R:
	p = 0
	goto o
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	P = ax + 16
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(P)+8)))
	if ay != 0 {
		z = P
		goto f
	}
	goto R
S:
	z = O
	goto f
n:
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if T != -1 {
		S = T
		goto P
	}
	goto S
H:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if aC&64 != 0 {
		A = c
		goto I
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	j = c
	goto c
w:
	i = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aG&4 != 0 {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(aK|i)<<2)))
	if Y == -1 {
		B = i
		goto g
	}
	Z = Y
U:
	r = Z + X
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aL != i {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if aM != 0 {
		goto p
	}
	s = r
q:
	if s == 0 {
		goto b
	}
	t = s
	goto x
g:
	s = B
	goto q
T:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(i) < uint32(aH) {
		goto V
	}
W:
	s = 0
	goto q
V:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = aI + 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aJ != 0 {
		B = W
		goto g
	}
	goto W
X:
	B = i
	goto g
p:
	aa = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if aa != -1 {
		Z = aa
		goto U
	}
	goto X
y:
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aN&64 != 0 {
		C = d
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	j = d
	goto c
A:
	return 0
B:
	Fn28045(m, e)
	a = m.M
	goto d
}
func Fn6110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, V, c, W, B, X, e, C, Y, D, E, Z, aa, f, g, o int32
	var ab, ac, F, G, ad, p, q, r, s, ae, b, af, H, ag, ah, ai int32
	var aj, d, t, ak, I, al, J, K, am, an, h, L, ao, ap, u, v int32
	var aq, N, w, O, i, j, ar, P, as, at, Q, x, R, y, k, au int32
	var av, aw, ax, z, S, ay, az, aA, aB, aC, aD, T, aE, aF, U, A int32
	var aG, l, aH, aI int32
	_, _, _ = ai, ao, aw
	n = 0
	V = m.G0
	c = V - 32
	m.G0 = c
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 2 {
		goto l
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C != 8 {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	g = aa
d:
	o = l0 - -64
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ab == 6 {
		goto n
	}
	F = 2
	G = Fn9547(m, o, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if G != 0 {
		b = G
		goto e
	}
	p = 4
	q = o
	r = F
	s = 9
f:
	Fn9530(m, s, r, 0, p, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
e:
	if g != 0 {
		goto o
	}
	H = Fn10044(m, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if H != 0 {
		d = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	ah = *(*int32)(unsafe.Add(a, _consts[22]))
	ai = Fn10008(m, ah, 0, 8440695, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
l:
	B = 2
	Fn9529(m, B, B)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		p = n
		q = n
		r = n
		s = 1
		goto f
	}
a:
	return
m:
	if C == 6 {
		goto p
	}
	D = 1
	E = Fn9547(m, e, D)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if E != 0 {
		f = E
		g = 0
		goto d
	}
	p = 34
	q = e
	r = D
	s = 9
	goto f
p:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	f = Y
	g = 0
	goto d
n:
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	b = ac
	goto e
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if ak&1 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+176))
	if I == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	J = *(*int32)(unsafe.Add(a, uint32(al+I)))
	if J != 0 {
		goto q
	}
r:
	am = Fn9568(m, d)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = am
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if L == 0 {
		goto s
	}
	u = L
t:
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(v+(aq|u)<<2)))
	if N == -1 {
		goto u
	}
	w = N + v
	O = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if O == b {
		y = w
		goto j
	}
	i = w
	j = O
v:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ar != u {
		goto c
	}
	if j == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+12))
	as = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if P != as {
		goto c
	}
	at = Fn28009(m, j+16, b+16, P)
	a = m.M
	if at == 0 {
		y = i
		goto j
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q == -1 {
		goto w
	}
	x = Q + v
	R = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if R != b {
		i = x
		j = R
		goto v
	}
	y = x
j:
	k = y
k:
	if k == 0 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	S = t - 16
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if ay != 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(S))) = z
	*(*int32)(unsafe.Add(a, uint32(t-8))) = 7
	aD = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(t-12))) = aD
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = b
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aE&64 != 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 1
	U = 262
B:
	*(*int32)(unsafe.Add(a, uint32(T)+40)) = U
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(z)+24))
	l = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+48)) = l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if aH&64 != 0 {
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 262
	goto b
o:
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d = af
	goto g
h:
	h = d + 132
	goto i
q:
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if K != 0 {
		h = K
		goto i
	}
	goto r
s:
	ao = Fn11774(m, b)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = ap
	goto t
u:
	k = 0
	goto k
w:
	k = 0
	goto k
x:
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	av = *(*int32)(unsafe.Add(a, _consts[22]))
	aw = Fn10008(m, av, 0, 8440414, c+16)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	goto b
y:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11805(m, az+32)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn11805(m, aB+48)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto z
A:
	U = 6
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = 6
	goto b
}
func Fn6755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aB, b, n, aC, aD, aE, o, aF, i, aG, J, aH, z, A, K, L int32
	var N, q, O, r, P, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, s, j int32
	var c, aR, d, B, C, t, D, Q, R, aS, E, S, aT, T, aU, u int32
	var aV, U, aW, V, W, aX, aY, p, e, aZ, a0, h, a1, a2, a3, F int32
	var a4, X, v, G, a5, Y, a6, a7, Z, w, aa, a8, k, l, ab, a9 int32
	var H, ac, ad, ba, ae, bb, af, ag, ah, x, ai, y, aj, ak, al, am int32
	var an, ao, f, g, ap, aq, ar, as, at, au, av, aw, ax, bc, bd, be int32
	var ay, I, bf, bg, az, bh, aA, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, bs int64
	_ = aP
	aB = m.G0
	b = aB - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	aD = Fn9565(m, aC, 9291315, b+16)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	if aD == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, _consts[24]))
	if o == i {
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if aG&1 != 0 {
		goto j
	}
	N = o
k:
	q = *(*int32)(unsafe.Add(a, uint32(N)+8))
	O = base.B2i32(q == i)
	if q == i {
		r = O
		goto e
	}
	if q != 0 {
		N = q
		goto k
	}
	r = O
e:
	P = r
l:
	if P != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	Fn9537(m, 1, 8683967, b)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	aN = *(*int32)(unsafe.Add(a, uint32(n-4148)))
	switch aN {
	case 0, 2:
		goto g
	case 1:
		goto m
	default:
		goto b
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(n-4136)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	goto d
j:
	J = *(*int32)(unsafe.Add(a, uint32(o)+272))
	if J == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+288))
	z = aH
	A = J - 1
o:
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	L = base.B2i32(K == i)
	if K == i {
		r = L
		goto e
	}
	if A != 0 {
		z = z + 4
		A = A - 1
		goto o
	}
	r = L
	goto e
n:
	P = 0
	goto l
g:
	s = *(*int32)(unsafe.Add(a, uint32(n-4152)))
	if s == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if j == 0 {
		goto b
	}
	c = Fn9490(m, j&-8+24)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = c + 16
	if j != 0 {
		goto p
	}
q:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(j+d))) = uint8(B)
	C = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if C == B {
		goto r
	}
	t = d + C
	D = B
s:
	Q = D + (t - 1)
	if uint32(Q) < uint32(d) {
		goto t
	}
	R = D - 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aS == 47 {
		D = R
		goto s
	}
	E = R
u:
	S = E + (t - 1)
	if uint32(S) < uint32(d) {
		goto v
	}
	T = E - 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if aU != 47 {
		E = T
		goto u
	}
	u = T
w:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u+t))))
	if aV != 47 {
		goto x
	}
	U = u - 1
	if uint32(d) <= uint32(t+U) {
		u = U
		goto w
	}
	aW = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aW)
	p = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = Fn9490(m, (aZ-int32(uint32(a0^-1)>>30)&1)<<4+4216)
	a = m.M
	a1 = m.ExcPending
	if a1 != 0 {
		goto a
	}
	base.MemoryFill(m, h, int32(0), int32(116))
	a2 = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a2
	a3 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a3
	F = h + 4168
	Fn11602(m, F, e)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26]))) = X
	v = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if v == X {
		goto f
	}
	G = h + 4200
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if a5&2 == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if Y == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[23]))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+Y)))
	Z = a7
y:
	w = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = w + v<<4
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if a8 != 1 {
		goto z
	}
	ah = v & 3
	if ah != 0 {
		goto A
	}
	an = G
	ao = w
B:
	if uint32((v-1)&268435455) < 3 {
		goto f
	}
	f = an
	g = ao
C:
	bl = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	ap = 24
	bn = *(*int64)(unsafe.Add(a, uint32(g+ap)))
	*(*int64)(unsafe.Add(a, uint32(f+ap))) = bn
	aq = 16
	bo = *(*int64)(unsafe.Add(a, uint32(g+aq)))
	*(*int64)(unsafe.Add(a, uint32(f+aq))) = bo
	ar = 40
	bp = *(*int64)(unsafe.Add(a, uint32(g+ar)))
	*(*int64)(unsafe.Add(a, uint32(f+ar))) = bp
	as = 32
	bq = *(*int64)(unsafe.Add(a, uint32(g+as)))
	*(*int64)(unsafe.Add(a, uint32(f+as))) = bq
	at = 48
	br = *(*int64)(unsafe.Add(a, uint32(g+at)))
	*(*int64)(unsafe.Add(a, uint32(f+at))) = br
	au = 56
	bs = *(*int64)(unsafe.Add(a, uint32(g+au)))
	*(*int64)(unsafe.Add(a, uint32(f+au))) = bs
	av = -64
	aw = g - av
	if aw != aa {
		f = f - av
		g = aw
		goto C
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	ax = *(*int32)(unsafe.Add(a, uint32(e)+188))
	bc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bd = *(*int32)(unsafe.Add(a, _consts[24]))
	if bc != bd {
		goto D
	}
	Fn6733(m, h, c)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
E:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if az&64 != 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	aA = bh - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto b
	}
	if az&128 != 0 {
		goto F
	}
	Fn9443(m, c)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto b
m:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(n-4104))))
	if aO == 0 {
		goto b
	}
	aP = Fn6726(m, n-4168)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto g
p:
	base.MemoryCopy(m, d, s+16, j)
	goto q
r:
	p = 0
	goto c
t:
	aY = 47
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aY)
	p = 1
	goto c
v:
	aT = 46
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aT)
	p = 1
	goto c
x:
	V = C + u
	W = 1
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(V+d+W))) = uint8(aX)
	p = V + W
	goto c
h:
	Z = e + 32
	goto y
z:
	k = G
	l = w
G:
	ab = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(l+ab)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	ac = 8
	ad = *(*int32)(unsafe.Add(a, uint32(l+ac)))
	*(*int32)(unsafe.Add(a, uint32(k+ac))) = ad
	*(*int32)(unsafe.Add(a, uint32(k+ab))) = a9
	*(*int32)(unsafe.Add(a, uint32(k))) = H
	if ad&65280 != 0 {
		goto H
	}
I:
	ae = 12
	bb = *(*int32)(unsafe.Add(a, uint32(l+ae)))
	*(*int32)(unsafe.Add(a, uint32(k+ae))) = bb
	af = 16
	ag = l + af
	if ag != aa {
		k = k + af
		l = ag
		goto G
	}
	goto f
H:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ba + 1
	goto I
A:
	x = G
	ai = ah
	y = w
J:
	bj = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(x))) = bk
	aj = 16
	ak = x + aj
	al = y + aj
	am = ai - 1
	if am != 0 {
		x = ak
		ai = am
		y = al
		goto J
	}
	an = ak
	ao = al
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if be&64 != 0 {
		goto K
	}
	ay = 262
L:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ay
	I = 0
	Fn10039(m, ax, F, e, I, 1, b+32, I, I)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	goto E
K:
	ay = 6
	goto L
F:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn7432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, P, h, o, Q, i, R, p, q, S, r, j, s, T, U, t int32
	var k, u, V, v, w, W, x, l, X, Y, y, z, A, B, c, d int32
	var e, f, Z, aa, ab, ac, ad, ae, C, D, af, b, E, F, g, ag int32
	var G, ah, H, ai, aj, ak, al, I, J, am, K, L, an, ao, ap, N int32
	var aq, ar, as, at, au, O, av int32
	n = 0
	P = m.G0
	h = P - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o&-2 != 2 {
		goto h
	}
	i = l0 + 48
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R != 6 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != 0 {
		j = r
		goto e
	}
	t = 0
j:
	k = l0 - -64
	u = 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V != 6 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x != 0 {
		l = x
		goto f
	}
	y = 0
l:
	if o == 2 {
		goto g
	}
	z = l0 + 80
	A = 9
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if B == A {
		goto m
	}
	if B == 1 {
		goto g
	}
	c = z
	d = A
	e = 15
	f = 3
b:
	Fn9530(m, d, f, 0, e, c)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
c:
	m.G0 = h + 16
	return
d:
	E = t + 16
	F = 0
	g = Fn9264(m, E, F, F)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if g != 0 {
		goto n
	}
o:
	Fn9214(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	H = 0
	Fn8929(m, H, 2, 8603085, H)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
g:
	Fn9213(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[27]))
	if C != 0 {
		b = C
		goto d
	}
	D = Fn9271(m)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = D
	b = D
	goto d
m:
	Fn9213(m)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, _consts[28]))
	ac = Fn11511(m, z, 8435396, ab)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	b = ac
	goto d
h:
	Fn9529(m, 2, 3)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		c = n
		d = 1
		e = n
		f = n
		goto b
	}
a:
	return
e:
	s = 16
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	U = Fn28022(m, j+s)
	a = m.M
	if T == U {
		t = j
		goto j
	}
	c = i
	d = 9
	e = s
	f = 1
	goto b
i:
	p = 1
	q = Fn9547(m, i, p)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if q != 0 {
		j = q
		goto e
	}
	c = i
	d = 9
	e = 16
	f = p
	goto b
f:
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Y = Fn28022(m, l+16)
	a = m.M
	if X == Y {
		y = l
		goto l
	}
	c = k
	d = 9
	e = u
	f = 2
	goto b
k:
	v = 2
	w = Fn9547(m, k, v)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if w != 0 {
		l = w
		goto f
	}
	c = k
	d = 9
	e = u
	f = v
	goto b
p:
	aj = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if aj == 0 {
		goto q
	}
	K = y + 16
	L = 0
	an = Fn9264(m, K, L, L)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != g {
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+28))
	at = m.T0[as].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, E, K, 8, b)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto s
	}
	O = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	Fn9214(m, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto c
n:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != 0 {
		goto p
	}
	goto o
q:
	Fn9214(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(al)+20))
	if I != 0 {
		goto u
	}
	J = 8869849
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	Fn8929(m, 0, 2, 8760761, h)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
u:
	J = I
	goto v
r:
	Fn9214(m, b)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	N = 0
	Fn8929(m, N, 2, 8544981, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
s:
	O = 3
	goto t
}
func Fn7455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, ad, b, ae, w, af, f, ag, x, y, ah, z, g, A, ai, aj int32
	var B, h, C, ak, D, al, am, n, o, p, E, F, G, H, an, ao int32
	var c, I, i, ap, J, q, d, r, e, s, aq, ar, t, K, L, N int32
	var j, k, as, at, au, O, av, P, u, Q, R, aw, ax, S, T, ay int32
	var U, az, V, W, aA, aB, aC, aD, aE, aF, X, Y, Z, aa, ab, ac int32
	var aG, aH, aI, aJ, v, aK, aL, aM int32
	l = 0
	ad = m.G0
	b = ad - 32
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ae != 2 {
		goto i
	}
	f = l0 + 48
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ag != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		g = z
		goto e
	}
	B = 0
k:
	h = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto l
	}
	if C == 4 {
		goto m
	}
	D = 2
	al = Fn9560(m, h, b+28, b+24, D)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al != 0 {
		goto c
	}
	n = h
	o = D
	p = 28
f:
	E = n
	F = o
	G = p
	H = 9
n:
	Fn9530(m, H, F, 0, G, E)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	c = B + 16
	I = 0
	i = Fn9264(m, c, I, I)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if i == 25493460 {
		goto o
	}
	if i == 0 {
		goto g
	}
p:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(av)+40))
	if P == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u != 0 {
		goto q
	}
	Q = 5
r:
	if u != 0 {
		goto s
	}
	R = b + 24
t:
	aw = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, c, Q, R, 0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if aw != 0 {
		goto u
	}
	S = 2
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	goto b
l:
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ao
	goto c
i:
	w = 2
	Fn9529(m, w, w)
	a = m.M
	af = m.ExcPending
	if af == 0 {
		E = l
		F = l
		G = l
		H = 1
		goto n
	}
a:
	return
e:
	A = 16
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = Fn28022(m, g+A)
	a = m.M
	if ai == aj {
		B = g
		goto k
	}
	n = f
	o = 1
	p = A
	goto f
j:
	x = 1
	y = Fn9547(m, f, x)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto e
	}
	n = f
	o = x
	p = 16
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	goto c
w:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL
	Fn8929(m, 0, 2, 9034974, b+16)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	aA = Fn8912(m, c)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if aA != 0 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
	aE = Fn12078(m, c, -1, W)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	X = aE
z:
	if X == -1 {
		goto A
	}
	v = 0
	Fn7456(m, v, v, v)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
B:
	U = Fn12068(m, O+16)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if U == 0 {
		goto w
	}
	V = U + 8
	goto h
g:
	T = 0
	Fn8929(m, T, 2, 8701662, T)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if J != 0 {
		goto C
	}
	N = c
D:
	j = N
	k = 0
d:
	as = Fn27873(m, k)
	a = m.M
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	au = Fn27873(m, at)
	a = m.M
	if as-au == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != 0 {
		goto B
	}
	V = b + 24
	goto h
C:
	q = 9215625
	d = c
	r = 6
	e = J
E:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		j = d
		k = e
		goto d
	}
	if r == 0 {
		j = d
		k = e
		goto d
	}
	if e != s {
		goto F
	}
G:
	t = 1
	K = d + t
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if L != 0 {
		q = q + t
		d = K
		r = r - t
		e = L
		goto E
	}
	N = K
	goto D
F:
	aq = Fn27873(m, e)
	a = m.M
	ar = Fn27873(m, s)
	a = m.M
	if aq != ar {
		j = d
		k = e
		goto d
	}
	goto G
q:
	Q = 4
	goto r
s:
	R = u + 16
	goto t
u:
	S = 3
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	aC = Fn12079(m, c, -1, W)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	X = aC
	goto z
A:
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Z = *(*int32)(unsafe.Add(a, _consts[30]))
	if Z == 0 {
		goto H
	}
	ab = Z
I:
	if uint32(Y) <= 76 {
		goto J
	}
	ac = 0
K:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[31]))))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	aI = Fn27883(m, aG+24459168, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	aa = 25711880
	*(*int32)(unsafe.Add(a, _consts[30])) = aa
	ab = aa
	goto I
J:
	ac = Y
	goto K
}
func Fn7459(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, af, b, ag, w, ah, f, ai, x, y, aj, z, g, A, ak, al int32
	var B, h, C, am, D, an, ao, n, o, p, E, F, G, H, ap, aq int32
	var c, I, i, ar, J, q, d, r, e, s, as, at, t, K, L, N int32
	var j, k, au, av, aw, O, ax, P, Q, R, u, S, T, ay, az, U int32
	var V, aA, W, aB, X, Y, aC, aD, aE, aF, aG, aH, Z, aa, ab, ac int32
	var ad, ae, aI, aJ, aK, aL, v, aM, aN, aO int32
	l = 0
	af = m.G0
	b = af - 32
	m.G0 = b
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if ag != 2 {
		goto i
	}
	f = l0 + 48
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if ai != 6 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		g = z
		goto e
	}
	B = 0
k:
	h = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto l
	}
	if C == 4 {
		goto m
	}
	D = 2
	an = Fn9560(m, h, b+28, b+24, D)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an != 0 {
		goto c
	}
	n = h
	o = D
	p = 28
f:
	E = n
	F = o
	G = p
	H = 9
n:
	Fn9530(m, H, F, 0, G, E)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	c = B + 16
	I = 0
	i = Fn9264(m, c, I, I)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if i == 25493460 {
		goto o
	}
	if i == 0 {
		goto g
	}
p:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+40))
	if P == 0 {
		goto g
	}
	Q = 3
	R = 2
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if u != 0 {
		goto q
	}
	S = Q
r:
	if u != 0 {
		goto s
	}
	T = b + 24
t:
	ay = m.T0[P].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, c, S, T, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	if ay != 0 {
		goto u
	}
	U = R
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	goto b
l:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aq
	goto c
i:
	w = 2
	Fn9529(m, w, w)
	a = m.M
	ah = m.ExcPending
	if ah == 0 {
		E = l
		F = l
		G = l
		H = 1
		goto n
	}
a:
	return
e:
	A = 16
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = Fn28022(m, g+A)
	a = m.M
	if ak == al {
		B = g
		goto k
	}
	n = f
	o = 1
	p = A
	goto f
j:
	x = 1
	y = Fn9547(m, f, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if y != 0 {
		g = y
		goto e
	}
	n = f
	o = x
	p = 16
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	am = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = am
	goto c
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	Fn8929(m, 0, 2, 9034947, b+16)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	aC = Fn8912(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if aC != 0 {
		goto x
	}
	if l2 != 0 {
		goto y
	}
	aG = Fn12078(m, c, Y, -1)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	Z = aG
z:
	if Z == -1 {
		goto A
	}
	v = 0
	Fn7456(m, v, v, v)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
B:
	W = Fn12067(m, O+16)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	if W == 0 {
		goto w
	}
	X = W + 8
	goto h
g:
	V = 0
	Fn8929(m, V, 2, 8701708, V)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if J != 0 {
		goto C
	}
	N = c
D:
	j = N
	k = 0
d:
	au = Fn27873(m, k)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aw = Fn27873(m, av)
	a = m.M
	if au-aw == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if O != 0 {
		goto B
	}
	X = b + 24
	goto h
C:
	q = 9215625
	d = c
	r = 6
	e = J
E:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s == 0 {
		j = d
		k = e
		goto d
	}
	if r == 0 {
		j = d
		k = e
		goto d
	}
	if e != s {
		goto F
	}
G:
	t = 1
	K = d + t
	L = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if L != 0 {
		q = q + t
		d = K
		r = r - t
		e = L
		goto E
	}
	N = K
	goto D
F:
	as = Fn27873(m, e)
	a = m.M
	at = Fn27873(m, s)
	a = m.M
	if as != at {
		j = d
		k = e
		goto d
	}
	goto G
q:
	S = R
	goto r
s:
	T = u + 16
	goto t
u:
	U = Q
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
y:
	aE = Fn12079(m, c, Y, -1)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	Z = aE
	goto z
A:
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = *(*int32)(unsafe.Add(a, _consts[30]))
	if ab == 0 {
		goto H
	}
	ad = ab
I:
	if uint32(aa) <= 76 {
		goto J
	}
	ae = 0
K:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(ae<<1)+uint32(_consts[31]))))
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	aK = Fn27883(m, aI+24459168, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	Fn8929(m, 0, 2, 8580673, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
H:
	ac = 25711880
	*(*int32)(unsafe.Add(a, _consts[30])) = ac
	ad = ac
	goto I
J:
	ae = aa
	goto K
}
func Fn7899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, A, n, B, C, D, E, F, G, H, o, I, J, p, K, ac int32
	var ad, q, L, ae, af, b, d, N, ag, O, e, ah, P, r, ai, f int32
	var Q, R, s, t, S, g, c, T, h, u, v, U, V, W, X, Y int32
	var i, j, w, x, k, Z, aj, y, aa, ab, l, ak int32
	z = 0
	if l4 != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto b
	}
	I = l0 + 16
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1&255)+uint32(_consts[32]))))
	p = I
	K = z
g:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[32]))))
	q = K + base.B2i32(ad == J)
	L = p + 1
	if uint32(L) < uint32(I+o) {
		p = L
		K = q
		goto g
	}
	if q != 0 {
		b = q
		d = o
		N = J
		goto c
	}
b:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ae&64 != 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af + 1
	return l0
c:
	if l5 != 0 {
		goto i
	}
j:
	if l3 != 0 {
		goto k
	}
	P = d - b
	r = Fn9490(m, P&-8+24)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = 94489280513
	f = r
	Q = P
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	R = 16
	s = f + R
	t = l0 + R
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = t + S
	if l4 != 0 {
		goto m
	}
	if S == 0 {
		l = s
		goto a
	}
	x = t
	k = s
n:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[32]))))
	if aj == N {
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Z)
	y = 1
e:
	aa = y + k
	ab = x + 1
	if uint32(ab) < uint32(g) {
		x = ab
		k = aa
		goto n
	}
	l = aa
a:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ak)
	return f
f:
	A = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn28008(m, A, l1, n)
	a = m.M
	if B == 0 {
		goto b
	}
	C = B
	D = 0
p:
	E = 1
	F = D + E
	G = C + E
	H = Fn28008(m, G, l1, A+n-G)
	a = m.M
	if H != 0 {
		C = H
		D = F
		goto p
	}
	b = F
	d = n
	N = z
	goto c
h:
	return l0
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = ag + b
	goto j
k:
	O = l3 - 1
	e = Fn9504(m, b, O, d&-8+24)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto d
	}
	if e == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	f = e
	Q = d + O*b
	goto l
d:
	return 0
q:
	return 0
m:
	c = t
	T = b
	h = s
r:
	u = Fn28008(m, c, l1, g-c)
	a = m.M
	if u != 0 {
		goto s
	}
	i = c
	j = h
t:
	if uint32(g) <= uint32(i) {
		l = j
		goto a
	}
	w = g - i
	if w != 0 {
		goto u
	}
v:
	l = w + j
	goto a
s:
	v = u - c
	if v != 0 {
		goto w
	}
x:
	U = v + h
	if l3 != 0 {
		goto y
	}
z:
	V = 1
	W = u + V
	X = l3 + U
	Y = T - V
	if Y != 0 {
		c = W
		T = Y
		h = X
		goto r
	}
	i = W
	j = X
	goto t
w:
	base.MemoryCopy(m, h, c, v)
	goto x
y:
	base.MemoryCopy(m, U, l2, l3)
	goto z
u:
	base.MemoryCopy(m, j, i, w)
	goto v
o:
	if l3 == 0 {
		y = l3
		goto e
	}
	base.MemoryCopy(m, k, l2, l3)
	y = l3
	goto e
}
func Fn8899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, j, H, I, J, b, K, L, N, d, t, e, k, O int32
	var P, u, l, Q, R, v, S, T, n, w, o, x, f, g, y, z int32
	var p, A, U, V, W, X, B, q, i, Y, C, Z, D, aa, ab, E int32
	var r, ac, F, ad, c int32
	G = m.G0
	h = G - 16
	m.G0 = h
	s = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = Fn8877(m, l1, j, H, I, J, l0+692, b, K, 15)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		c = s
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(t)
	if d == 1 {
		goto f
	}
	e = b + 1
	switch t - 254 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l1)+12)) = uint8(aa)
	if 3 <= uint32(d) {
		goto i
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(E)
	c = E
a:
	m.G0 = h + 16
	return c
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	Fn8929(m, 0, 2, 9230117, h)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	F = 0
	Fn8929(m, F, 2, 8907823, F)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	c = s
	goto a
e:
	r = 2199
	goto d
f:
	r = 2203
	goto d
g:
	z = 0
	p = Fn28008(m, e, z, d-1)
	a = m.M
	if p == z {
		goto j
	}
	A = p - e
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = A
	U = *(*int32)(unsafe.Add(a, _consts[33]))
	V = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, e, A, 0)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = V
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = p + 1
	q = X + (b - B)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = q
	i = 0
	if q == i {
		c = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[34]))
	C = m.T0[Y].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if D == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, C, B, D)
	c = i
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+560)) = 2000
	k = 0
	O = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(l1)+553)) = O
	P = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	*(*uint8)(unsafe.Add(a, uint32(l1)+557)) = uint8(P)
	u = l1 + 40
	l = d - 1
	if uint32(l) < 3 {
		g = k
		goto c
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(l1)+560)) = Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if R != 35 {
		goto k
	}
	if uint32(l) < 8 {
		g = k
		goto c
	}
	v = l1 + 553
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	n = b + 9
l:
	w = 0
	o = e - n + l
	if o == w {
		g = w
		goto c
	}
	x = 512
	if x <= o {
		goto m
	}
	f = o
n:
	if f == 0 {
		g = f
		goto c
	}
	base.MemoryCopy(m, u, n, f)
	g = f
c:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+558)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(g+u))) = uint8(y)
	c = k
	goto a
k:
	n = b + 3
	goto l
m:
	f = x
	goto n
j:
	r = 2218
	goto d
i:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l1)+13)) = uint8(ab)
	c = 0
	goto a
}
func Fn10328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, J, K, g, L, N, c, n, o, O, P, e, p, q, Q, r int32
	var s, R, h, S, T, i, U, V, W, X, Y, Z, b, t, aa, ab int32
	var u, ac, ad, v, ae, af, ag, w, ah, ai, d, x, y, z, aj, j int32
	var A, ak, f, al, B, C, D, am, k, an, E, ao, F, ap, aq, ar int32
	var l, as, G, at, H, au, av, aw, ax int32
	var ay int64
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if L == 12 {
		goto k
	}
	c = g
l:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = l0 + n
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if O == 0 {
		goto m
	}
	e = o
n:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p != 8 {
		goto o
	}
	r = c
p:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + R
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if S == 6 {
		goto q
	}
	i = Fn11650(m, h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if i != 0 {
		b = i
		t = i
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if V&6 == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = W
	D = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = D
b:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if an == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	F = ao - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if F != 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
e:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = l0 + ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l)+9)))
	if as == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	H = at - 1
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	if H != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn11804(m, au)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
f:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = m.G0
	m.G0 = ax + 32
	return aw + 56
j:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	c = N
	goto l
m:
	Fn10105(m, n, l0)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		e = 25638056
		goto n
	}
a:
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if x&65280 == 0 {
		f = d
		goto h
	}
	if x&255 == 10 {
		goto s
	}
	j = d
t:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak + 1
	f = j
h:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0+B))) = ay
	C = B
	D = al
	goto r
d:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aa == 10 {
		goto u
	}
	u = e
v:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	v = m.T0[ad].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, t, u, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if af&64 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	w = ag - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
c:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if ai == 0 {
		goto b
	}
	if v == 0 {
		goto b
	}
	d = v
	goto g
i:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn10322(m, c, l0+X, l1, l0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if Z == 0 {
		goto b
	}
	d = 25638056
	goto g
o:
	if p != 10 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if Q != 8 {
		goto i
	}
	r = q + 8
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	b = 0
	t = T
	goto d
u:
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	u = ab + 8
	goto v
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	z = y + 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+17)))
	if aj == 0 {
		f = z
		goto h
	}
	j = z
	goto t
}
func Fn10675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, E, F, f, l, n, G, o, p, q, r, s, H, I, g, t int32
	var J, K, L, N, O, h, P, Q, c, u, R, S, T, b, U, V int32
	var W, v, X, Y, w, x, y, Z, i, z, aa, e, ab, A, ac, ad int32
	var d, B, ae, af, j, k, ag, C, ah, ai, aj int32
	var ak, al int64
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + F
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 8 {
		goto g
	}
	o = f
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = l0 + q
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if s == 0 {
		goto i
	}
	g = r
	t = s
j:
	if t&255 != 6 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	c = 0
	u = J
l:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(p)+20))
	T = *(*int32)(unsafe.Add(a, uint32(S)+20))
	b = m.T0[T].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, p, u, 3, 0, l0+R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 != 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	v = W - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
c:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l0+Y != b {
		goto m
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ad != 10 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B == 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = B - 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+12))
	C = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if C&65280 == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ah + 1
a:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = m.G0
	m.G0 = aj + 32
	return ai + 28
f:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = Fn11650(m, g)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if h != 0 {
		c = h
		u = h
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+Q)+8)) = 0
	goto a
d:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+K)+8)))
	if L == 0 {
		goto o
	}
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+O)+8)) = 1
	goto a
g:
	if l != 10 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if G != 8 {
		goto d
	}
	o = n + 8
	goto h
i:
	Fn10105(m, q, l0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		I = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
		g = 25638056
		t = I
		goto j
	}
b:
	return 0
o:
	Fn10101(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto p
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w&65280 == 0 {
		e = b
		goto e
	}
	if w&255 == 10 {
		goto q
	}
	i = b
r:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
	e = i
e:
	ak = *(*int64)(unsafe.Add(a, uint32(e)))
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	A = l0 + ab
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(A))) = ak
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = x + 8
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(x)+17)))
	if Z == 0 {
		e = y
		goto e
	}
	i = y
	goto r
n:
	al = *(*int64)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn9486(m, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, d, G, g, H, q, I, J, h, K, r, L, s, N, O, P int32
	var e, t, Q, R, S, b, T, U, V, W, X, Y, i, Z, u, aa int32
	var v, ab, ac, ad, ae, j, af, ag, w, ah, ai, k, aj, x, ak, y int32
	var al, am, an, ao, z, l, f, ap, A, aq, ar, B, C, D, n, as int32
	var o, at, au, c, E, av, p int32
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = l0 + G
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if H != 6 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(e)+20))
	S = *(*int32)(unsafe.Add(a, uint32(R)+60))
	b = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, d+12, Q, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ae != 2 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j&1 != 0 {
		goto i
	}
	w = j
j:
	if w != 0 {
		goto b
	}
	Fn10117(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
b:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = l0 + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	if aj == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ak = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ak - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn11804(m, al)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
c:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if an&16 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	z = t
	l = 0
l:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	A = f + ap + 3
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aq != 1 {
		goto m
	}
	D = A
n:
	n = D << 4
	as = *(*int32)(unsafe.Add(a, _consts[38]))
	o = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(as-o) < uint32(n) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = o + n
	c = o
	E = l
p:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	av = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	p = l1 + 28
d:
	m.G0 = d + 16
	return p
g:
	q = 0
	Fn11878(m, q, 8758102, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = L - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = P
	goto d
a:
	return 0
h:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	if U == 0 {
		goto q
	}
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + Y
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if Z == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = *(*int32)(unsafe.Add(a, uint32(u)))
	v = aa - 1
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	if v != 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11804(m, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = ad
	goto d
q:
	V = *(*int32)(unsafe.Add(a, uint32(e)+16))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn10091(m, V, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto r
i:
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+j)))
	w = ag
	goto j
k:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	z = ao
	l = 776
	goto l
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(B) < uint32(f) {
		goto s
	}
	C = f
t:
	D = ar + A - C
	goto n
s:
	C = B
	goto t
o:
	at = Fn10060(m, n)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	c = at
	E = l | 262144
	goto p
}
func Fn11485(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, g, o, b, p, q, r, h, s, t, u, c, v, w, x int32
	var y, f, z, A, i, B, C, D, E, d, j, F, k, G, H, I int32
	var J int32
	var K, L, N, O, P, Q, R, l, S, T, U, V, W, X, Y int64
	_, _, _, _, _ = v, w, x, y, z
	n = m.G0
	e = n - 128
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[40]))
	o = *(*int32)(unsafe.Add(a, _consts[41]))
	b = Fn9474(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11618(m, b, l0&255, 64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = b
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r | 67108864
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	if h != 0 {
		goto b
	}
c:
	Fn9838(m, e+60)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = e + 4
	K = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = K
	L = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = L
	N = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = N
	v = 25637740
	O = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	w = 25637732
	P = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	x = 25637724
	Q = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	y = 25637716
	R = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	f = 0
	*(*uint8)(unsafe.Add(a, _consts[50])) = uint8(f)
	*(*int64)(unsafe.Add(a, _consts[46])) = -1
	*(*int64)(unsafe.Add(a, _consts[47])) = -4294967296
	*(*int64)(unsafe.Add(a, _consts[48])) = 64
	*(*uint16)(unsafe.Add(a, _consts[51])) = uint16(f)
	z = 25637720
	A = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, _consts[52])) = b
	if A != 0 {
		goto d
	}
	i = f
e:
	*(*int32)(unsafe.Add(a, _consts[49])) = i
	l = 0
	*(*int64)(unsafe.Add(a, _consts[44])) = l
	*(*int64)(unsafe.Add(a, _consts[45])) = l
	*(*int32)(unsafe.Add(a, _consts[43])) = -1
	B = *(*int32)(unsafe.Add(a, _consts[53]))
	Fn9886(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = g
	Fn9865(m, base.B2i32(l0 == 2))
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 1
	Fn11633(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = e + 4
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	if j != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[44]))
	if k != 0 {
		goto h
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, _consts[43])) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, _consts[44])) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, _consts[45])) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, _consts[46])) = V
	W = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, _consts[47])) = W
	X = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, _consts[48])) = X
	Y = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, _consts[49])) = Y
	Fn9839(m, e+60)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		*(*int32)(unsafe.Add(a, _consts[41])) = o
		m.G0 = e + 128
		return b
	}
a:
	return 0
b:
	s = *(*int32)(unsafe.Add(a, _consts[53]))
	m.T0[h].(func(*base.Module, int32))(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
d:
	i = c
	goto e
f:
	Fn9443(m, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	goto g
h:
	Fn11320(m, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn9487(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
	goto i
}
func Fn11663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, i, d, j, b, e, c, k, l, n, o, p, g, h, q int32
	var F, G, r, H, s, I, f, t int32
	var u, v, w int64
	var x, J, K, y, z, L, A, N, B, O, C, P float64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	i = D | E<<4&240
	if i != 68 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 <= d {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto i
	}
j:
	K = Fn27915(m, base.F64_convert_i32_s(q), base.F64_convert_i32_s(d))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = K
a:
	f = 5
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	t = 0
k:
	return t
l:
	C = base.F64_convert_i32_s(b)
	P = Fn27915(m, base.F64_mul(C, C), base.F64_convert_i32_u(n))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(P, base.F64_convert_i32_s(c))
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = 4
	goto b
n:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(B, float64(0)) != 0 {
		goto d
	}
	if 0 <= s {
		goto d
	}
	Fn11872(m, 8192, 8910486, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
d:
	O = Fn27915(m, B, base.F64_convert_i32_s(s))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	goto a
o:
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if r != 0 {
		goto e
	}
	if base.F64_lt(A, float64(0)) == 0 {
		goto e
	}
	Fn11872(m, 8192, 8910486, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
e:
	N = Fn27915(m, base.F64_convert_i32_s(r), A)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	goto a
p:
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ne(z, float64(0)) != 0 {
		goto f
	}
	if base.F64_lt(y, float64(0)) == 0 {
		goto f
	}
	Fn11872(m, 8192, 8910486, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
f:
	L = Fn27915(m, z, y)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = L
	goto a
g:
	switch i - 69 {
	case 0:
		goto o
	default:
		t = -1
		goto k
	case 15:
		goto n
	case 16:
		goto p
	}
h:
	if d == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto m
	}
	b = j
	e = d
	c = 1
r:
	if e&1 != 0 {
		goto s
	}
	n = int32(uint32(e) >> 1)
	v = base.I64_extend_i32_s(b)
	w = v * v
	o = base.I32_wrap_i64(w)
	if base.I32_wrap_i64(int64(uint64(w)>>32)) != o>>31 {
		goto l
	}
	p = o
	g = n
	h = c
t:
	if 0 < g {
		b = p
		e = g
		c = h
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	f = 4
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	f = 4
	goto b
s:
	k = e - 1
	u = base.I64_extend_i32_s(c) * base.I64_extend_i32_s(b)
	l = base.I32_wrap_i64(u)
	if base.I32_wrap_i64(int64(uint64(u)>>32)) != l>>31 {
		x = base.F64_convert_i32_s(b)
		J = Fn27915(m, x, base.F64_convert_i32_u(k))
		a = m.M
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(J, base.F64_mul(x, base.F64_convert_i32_s(c)))
		goto a
	}
	p = b
	g = k
	h = l
	goto t
i:
	Fn11872(m, 8192, 8910486, 0)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		goto j
	}
c:
	return 0
}
func Fn12039(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, fr, bM, B, e, fs, o, bN, aS, bO, ft, bP, aa, D, bQ, fu int32
	var aT, bR, bS, bT, ab, fv, bU, bV, aU, bW, fw, bX, ac, E, bY, fx int32
	var aV, bZ, b0, b1, ad, fy, b2, b3, aW, b4, fz, b5, ae, F, b6, fA int32
	var aX, b7, b8, b9, af, fB, ca, cb, aY, cc, fC, cd, ag, G, ce, fD int32
	var aZ, cf, cg, ch, fE, ci, fF, cj, l, r, a0, v, ck, cl, cm, cn int32
	var a1, co, cp, cq, a2, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, ah, ai, a3, aj, a4, cG, cH, fG, a5, cI, cJ, H int32
	var ak, al, a6, cK, a7, cL, cM, cN, cO, cP, w, am, cQ, f, fH, cR int32
	var fI, cS, fJ, cT, fK, cU, fL, cV, fM, cW, fN, cX, fO, fP, cY, cZ int32
	var c0, j, c1, a8, c2, fQ, c3, an, I, c4, fR, a9, c5, c6, c7, ao int32
	var fS, c8, c9, ba, da, fT, db, ap, J, dc, fU, bb, dd, de, df, aq int32
	var fV, dg, dh, bc, di, fW, dj, ar, K, dk, fX, bd, dl, dm, dn, as int32
	var fY, do, dp, be, dq, fZ, dr, at, L, ds, f0, bf, dt, du, dv, f1 int32
	var b, x, N, u, f2, C, dw, bg, dx, bh, f3, O, f4, dy, f5, bi int32
	var f6, f7, dz, au, s, bj, g, h, f8, p, dA, bk, dB, f9, dC, av int32
	var P, dD, ga, bl, dE, dF, dG, aw, gb, dH, dI, bm, dJ, gc, dK, ax int32
	var Q, dL, gd, bn, dM, dN, dO, ay, ge, dP, dQ, bo, dR, gf, dS, az int32
	var R, dT, gg, bp, dU, dV, dW, aA, gh, dX, dY, bq, dZ, gi, d0, aB int32
	var S, d1, gj, br, d2, d3, d4, gk, d5, gl, d6, n, t, bs, y, d7 int32
	var d8, d9, ea, bt, eb, ec, ed, bu, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, aC, aD, bv, aE, bw, et, eu, gm, bx int32
	var ev, ew, T, aF, aG, by, ex, bz, ey, ez, eA, eB, eC, z, aH, eD int32
	var i, gn, eE, gp, eF, gq, eG, gr, eH, gs, eI, gt, eJ, gu, eK, gv int32
	var gw, eL, eM, eN, k, eO, bA, eP, gx, eQ, aI, U, eR, gy, bB, eS int32
	var eT, eU, aJ, gz, eV, eW, bC, eX, gA, eY, aK, V, eZ, gB, bD, e0 int32
	var e1, e2, aL, gC, e3, e4, bE, e5, gD, e6, aM, W, e7, gE, bF, e8 int32
	var e9, fa, aN, gF, fb, fc, bG, fd, gG, fe, aO, X, ff, gH, bH, fg int32
	var fh, fi, gI, c, A, aP, bI, gJ, Y, gK, fj, gL, bJ, gM, gN, fk int32
	var aQ, gO, Z, fl, fm, q, fn, bK, fo, aR, fp, fq, gP, gQ, gR, bL int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fu, fx, fA, fD, fR, fU, fX, f0, ga, gd, gg, gj, gy, gB, gE, gH
	_ = gP
	d = 0
	fr = m.G0
	bM = 16
	B = fr - bM
	m.G0 = B
	e = B + 12
	fs = m.G0
	o = fs - bM
	switch d {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 5
	x = -1
c:
	if x != 1 {
		goto w
	}
	gO = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, _consts[55])) = gO
	Z = 1
x:
	fl = Z & 3
	fm = 0
	if 4 <= uint32(Z) {
		goto y
	}
	fo = fm
z:
	aR = fo << 2
	fp = fl
A:
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[56]))) = aR + 25666640
	fq = fp - 1
	if fq != 0 {
		aR = aR + 4
		fp = fq
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(Z<<2)+uint32(_consts[56]))) = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = l0
	gP = Fn27984(m, 25666800, 256, 8580673, B)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 25666720
	*(*int64)(unsafe.Add(a, _consts[58])) = 17179869185
	*(*int32)(unsafe.Add(a, _consts[59])) = 25667076
	gR = 25667056
	*(*int32)(unsafe.Add(a, _consts[60])) = 25666800
	bL = gR
i:
	m.G0 = B + 16
	return bL
a:
	x = b
	goto c
v:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ci == 58 {
		goto D
	}
	cj = l0
E:
	l = 0
	r = cj
	a0 = ci
	v = -1
F:
	ck = 0
	if base.B2i32(a0&255 == 58)&base.B2i32(v < ck) == ck {
		goto G
	}
	a2 = 1
	cr = 0
	*(*uint16)(unsafe.Add(a, uint32(o|l&7<<(uint(a2)%32)))) = uint16(cr)
	cs = r + a2
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if ct == cr {
		goto H
	}
	if l != 7 {
		cY = ct
		cZ = cs
		c0 = l
		goto j
	}
I:
	x = 0
	goto c
u:
	bN = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	aS = bN - 48
	if 9 < uint32(aS) {
		b = d
		goto a
	}
	bO = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if 9 < uint32(bO-48) {
		goto J
	}
	if bN == 48 {
		b = d
		goto a
	}
	ft = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	bP = 48
	aa = ft - bP
	D = 10
	bQ = aS*D + bO - bP
	fu = base.B2i32(uint32(aa) < uint32(D))
	if uint32(aa) < uint32(D) {
		goto K
	}
	aT = bQ
L:
	if 255 < uint32(aT) {
		b = d
		goto a
	}
	if uint32(aa) < uint32(D) {
		goto M
	}
	bR = 2
N:
	bS = aT
	bT = bR
O:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bS)
	ab = l0 + bT
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if fv != 46 {
		b = d
		goto a
	}
	bU = ab + 1
	bV = int32(*(*int8)(unsafe.Add(a, uint32(bU))))
	aU = bV - 48
	if 9 < uint32(aU) {
		b = d
		goto a
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(ab)+2)))
	if 9 < uint32(bW-48) {
		goto P
	}
	if bV == 48 {
		b = d
		goto a
	}
	fw = int32(*(*int8)(unsafe.Add(a, uint32(ab)+3)))
	bX = 48
	ac = fw - bX
	E = 10
	bY = aU*E + bW - bX
	fx = base.B2i32(uint32(ac) < uint32(E))
	if uint32(ac) < uint32(E) {
		goto Q
	}
	aV = bY
R:
	if 255 < uint32(aV) {
		b = d
		goto a
	}
	if uint32(ac) < uint32(E) {
		goto S
	}
	bZ = 2
T:
	b0 = aV
	b1 = bZ
U:
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(b0)
	ad = b1 + bU
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if fy != 46 {
		b = d
		goto a
	}
	b2 = ad + 1
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(b2))))
	aW = b3 - 48
	if 9 < uint32(aW) {
		b = d
		goto a
	}
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(ad)+2)))
	if 9 < uint32(b4-48) {
		goto V
	}
	if b3 == 48 {
		b = d
		goto a
	}
	fz = int32(*(*int8)(unsafe.Add(a, uint32(ad)+3)))
	b5 = 48
	ae = fz - b5
	F = 10
	b6 = aW*F + b4 - b5
	fA = base.B2i32(uint32(ae) < uint32(F))
	if uint32(ae) < uint32(F) {
		goto W
	}
	aX = b6
X:
	if 255 < uint32(aX) {
		b = d
		goto a
	}
	if uint32(ae) < uint32(F) {
		goto Y
	}
	b7 = 2
Z:
	b8 = aX
	b9 = b7
aa:
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(b8)
	af = b9 + b2
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if fB != 46 {
		b = d
		goto a
	}
	ca = af + 1
	cb = int32(*(*int8)(unsafe.Add(a, uint32(ca))))
	aY = cb - 48
	if 9 < uint32(aY) {
		b = d
		goto a
	}
	cc = int32(*(*int8)(unsafe.Add(a, uint32(af)+2)))
	if uint32(cc-48) <= 9 {
		goto ab
	}
	cg = aY
	ch = 1
ac:
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(cg)
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ca+ch))))
	x = base.B2i32(fE == 0)
	goto c
J:
	bS = aS
	bT = 1
	goto O
K:
	aT = aa + bQ*D
	goto L
M:
	bR = 3
	goto N
P:
	b0 = aU
	b1 = 1
	goto U
Q:
	aV = ac + bY*E
	goto R
S:
	bZ = 3
	goto T
V:
	b8 = aW
	b9 = 1
	goto aa
W:
	aX = ae + b6*F
	goto X
Y:
	b7 = 3
	goto Z
ab:
	if cb == 48 {
		b = d
		goto a
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(af)+3)))
	cd = 48
	ag = fC - cd
	G = 10
	ce = aY*G + cc - cd
	fD = base.B2i32(uint32(ag) < uint32(G))
	if uint32(ag) < uint32(G) {
		goto ad
	}
	aZ = ce
ae:
	if 255 < uint32(aZ) {
		b = d
		goto a
	}
	if uint32(ag) < uint32(G) {
		goto af
	}
	cf = 2
ag:
	cg = aZ
	ch = cf
	goto ac
ad:
	aZ = ag + ce*G
	goto ae
af:
	cf = 3
	goto ag
D:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if fF == 58 {
		cj = l0 + 1
		goto E
	}
	x = 0
	goto c
ah:
	j = 0
	c1 = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	a8 = c1 - 48
	if 9 < uint32(a8) {
		b = j
		goto a
	}
	c2 = int32(*(*int8)(unsafe.Add(a, uint32(w)+1)))
	if 9 < uint32(c2-48) {
		goto ai
	}
	if c1 == 48 {
		b = j
		goto a
	}
	fQ = int32(*(*int8)(unsafe.Add(a, uint32(w)+2)))
	c3 = 48
	an = fQ - c3
	I = 10
	c4 = a8*I + c2 - c3
	fR = base.B2i32(uint32(an) < uint32(I))
	if uint32(an) < uint32(I) {
		goto aj
	}
	a9 = c4
ak:
	if 255 < uint32(a9) {
		b = j
		goto a
	}
	if uint32(an) < uint32(I) {
		goto al
	}
	c5 = 2
am:
	c6 = a9
	c7 = c5
an:
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(c6)
	ao = w + c7
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if fS != 46 {
		b = j
		goto a
	}
	c8 = ao + 1
	c9 = int32(*(*int8)(unsafe.Add(a, uint32(c8))))
	ba = c9 - 48
	if 9 < uint32(ba) {
		b = j
		goto a
	}
	da = int32(*(*int8)(unsafe.Add(a, uint32(ao)+2)))
	if 9 < uint32(da-48) {
		goto ao
	}
	if c9 == 48 {
		b = j
		goto a
	}
	fT = int32(*(*int8)(unsafe.Add(a, uint32(ao)+3)))
	db = 48
	ap = fT - db
	J = 10
	dc = ba*J + da - db
	fU = base.B2i32(uint32(ap) < uint32(J))
	if uint32(ap) < uint32(J) {
		goto ap
	}
	bb = dc
aq:
	if 255 < uint32(bb) {
		b = j
		goto a
	}
	if uint32(ap) < uint32(J) {
		goto ar
	}
	dd = 2
as:
	de = bb
	df = dd
at:
	*(*uint8)(unsafe.Add(a, uint32(e)+13)) = uint8(de)
	aq = df + c8
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if fV != 46 {
		b = j
		goto a
	}
	dg = aq + 1
	dh = int32(*(*int8)(unsafe.Add(a, uint32(dg))))
	bc = dh - 48
	if 9 < uint32(bc) {
		b = j
		goto a
	}
	di = int32(*(*int8)(unsafe.Add(a, uint32(aq)+2)))
	if 9 < uint32(di-48) {
		goto au
	}
	if dh == 48 {
		b = j
		goto a
	}
	fW = int32(*(*int8)(unsafe.Add(a, uint32(aq)+3)))
	dj = 48
	ar = fW - dj
	K = 10
	dk = bc*K + di - dj
	fX = base.B2i32(uint32(ar) < uint32(K))
	if uint32(ar) < uint32(K) {
		goto av
	}
	bd = dk
aw:
	if 255 < uint32(bd) {
		b = j
		goto a
	}
	if uint32(ar) < uint32(K) {
		goto ax
	}
	dl = 2
ay:
	dm = bd
	dn = dl
az:
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(dm)
	as = dn + dg
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if fY != 46 {
		b = j
		goto a
	}
	do = as + 1
	dp = int32(*(*int8)(unsafe.Add(a, uint32(do))))
	be = dp - 48
	if 9 < uint32(be) {
		b = j
		goto a
	}
	dq = int32(*(*int8)(unsafe.Add(a, uint32(as)+2)))
	if uint32(dq-48) <= 9 {
		goto aA
	}
	du = be
	dv = 1
aB:
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(du)
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(do+dv))))
	b = base.B2i32(f1 == 0)
	goto a
j:
	l = l + 1
	r = cZ
	a0 = cY
	v = c0
	goto F
aC:
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+1)))
	cY = fP
	cZ = a3 + 1
	c0 = v
	goto j
e:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	f = 8
	fH = cQ<<(uint(f)%32) | int32(uint32(cQ)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(fH)
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(o)+2)))
	fI = cR<<(uint(f)%32) | int32(uint32(cR)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(fI)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	fJ = cS<<(uint(f)%32) | int32(uint32(cS)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(fJ)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(o)+6)))
	fK = cT<<(uint(f)%32) | int32(uint32(cT)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(fK)
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(o)+8)))
	fL = cU<<(uint(f)%32) | int32(uint32(cU)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(fL)
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(o)+10)))
	fM = cV<<(uint(f)%32) | int32(uint32(cV)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+10)) = uint16(fM)
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(o)+12)))
	fN = cW<<(uint(f)%32) | int32(uint32(cW)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(fN)
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(o)+14)))
	fO = cX<<(uint(f)%32) | int32(uint32(cX)>>(uint(f)%32))
	*(*uint16)(unsafe.Add(a, uint32(e)+14)) = uint16(fO)
	if am == 0 {
		goto ah
	}
	x = 1
	goto c
k:
	cK = 1
	a7 = o + a6<<(uint(cK)%32)
	cL = (H-a6)<<(uint(cK)%32) + 2
	if cL != 0 {
		goto aD
	}
aE:
	if 6 < H {
		w = ak
		am = al
		goto e
	}
	cM = 1
	cN = 7 - H
	if cN <= cM {
		goto aF
	}
	cO = cN
aG:
	cP = cO << 1
	if cP == 0 {
		w = ak
		am = al
		goto e
	}
	base.MemoryFill(m, a7, int32(0), cP)
	w = ak
	am = al
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(o|l&7<<1))) = uint16(ah)
	a3 = r + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if aj == 0 {
		goto aH
	}
	a4 = 0
	if l == 7 {
		b = a4
		goto a
	}
	if aj == 58 {
		goto aC
	}
	if aj != 46 {
		b = a4
		goto a
	}
	if base.B2i32(v < 0)&base.B2i32(uint32(l) <= 5) != 0 {
		b = a4
		goto a
	}
	cG = 1
	cH = l + cG
	fG = 0
	*(*uint16)(unsafe.Add(a, uint32(o|cH&7<<(uint(cG)%32)))) = uint16(fG)
	a5 = cH
l:
	cI = 0
	cJ = base.B2i32(aj == cI)
	if v < cI {
		w = r
		am = cJ
		goto e
	}
	H = a5
	ak = r
	al = cJ
	a6 = v
	goto k
m:
	cv = 4
	cw = cu + a1<<(uint(cv)%32)
	cx = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	cy = cx - 48
	if 10 <= uint32(cy) {
		goto aI
	}
	cA = cy
aJ:
	cB = cw<<(uint(cv)%32) + cA
	cC = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	cD = cC - 48
	if 10 <= uint32(cD) {
		goto aK
	}
	cF = cD
aL:
	ah = cB<<4 + cF
	ai = 4
	goto f
aM:
	cu = cq - 87
	goto m
G:
	cl = base.I32_extend8_s(a0)
	cm = cl - 48
	if 10 <= uint32(cm) {
		goto aN
	}
	a1 = cm
aO:
	co = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	cp = co - 48
	if uint32(cp) < 10 {
		cu = cp
		goto m
	}
	cq = co | 32
	if uint32(cq-97) <= 5 {
		goto aM
	}
	ah = a1
	ai = 1
	goto f
aN:
	cn = cl | 32
	if 5 < uint32(cn-97) {
		goto I
	}
	a1 = cn - 87
	goto aO
H:
	H = l
	ak = cs
	al = a2
	a6 = l
	goto k
aP:
	ah = cB
	ai = 3
	goto f
aQ:
	ah = cw
	ai = 2
	goto f
aI:
	cz = cx | 32
	if 5 < uint32(cz-97) {
		goto aQ
	}
	cA = cz - 87
	goto aJ
aK:
	cE = cC | 32
	if 5 < uint32(cE-97) {
		goto aP
	}
	cF = cE - 87
	goto aL
aH:
	if 0 <= v {
		a5 = l
		goto l
	}
	if l == 7 {
		a5 = l
		goto l
	}
	x = 0
	goto c
aD:
	base.MemoryCopy(m, a7-H<<1+14, a7, cL)
	goto aE
aF:
	cO = cM
	goto aG
ai:
	c6 = a8
	c7 = 1
	goto an
aj:
	a9 = an + c4*I
	goto ak
al:
	c5 = 3
	goto am
ao:
	de = ba
	df = 1
	goto at
ap:
	bb = ap + dc*J
	goto aq
ar:
	dd = 3
	goto as
au:
	dm = bc
	dn = 1
	goto az
av:
	bd = ar + dk*K
	goto aw
ax:
	dl = 3
	goto ay
aA:
	if dp == 48 {
		b = j
		goto a
	}
	fZ = int32(*(*int8)(unsafe.Add(a, uint32(as)+3)))
	dr = 48
	at = fZ - dr
	L = 10
	ds = be*L + dq - dr
	f0 = base.B2i32(uint32(at) < uint32(L))
	if uint32(at) < uint32(L) {
		goto aR
	}
	bf = ds
aS:
	if 255 < uint32(bf) {
		b = j
		goto a
	}
	if uint32(at) < uint32(L) {
		goto aT
	}
	dt = 2
aU:
	du = bf
	dv = dt
	goto aB
aR:
	bf = at + ds*L
	goto aS
aT:
	dt = 3
	goto aU
w:
	N = 1024
aV:
	u = Fn28044(m, N+1)
	a = m.M
	if u == 0 {
		goto n
	}
	f2 = Fn28022(m, l0)
	a = m.M
	C = m.Gophper.Dns_lookup(m, l0, f2, int32(4), u, N)
	a = m.M
	if base.B2i32(0 <= C)&base.B2i32(C <= N) != 0 {
		goto aW
	}
	Fn28045(m, u)
	a = m.M
	if N < C {
		N = C
		goto aV
	}
	if C != -1 {
		goto n
	}
	dw = 1
aX:
	*(*int32)(unsafe.Add(a, _consts[61])) = dw
	bL = 0
	goto i
aW:
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(u+C))) = uint8(bg)
	if u == bg {
		goto aY
	}
	bh = u
aZ:
	f3 = Fn28029(m, bh, 9356698)
	a = m.M
	O = f3 + bh
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if f4 == 0 {
		goto a0
	}
	f5 = Fn28017(m, O, 9356698)
	a = m.M
	bi = f5 + O
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if f6 != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	dz = O
a2:
	au = dz
o:
	if au != 0 {
		goto a3
	}
	Fn28045(m, u)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, _consts[61])) = 4
	bL = 0
	goto i
n:
	dw = 3
	goto aX
aY:
	dx = *(*int32)(unsafe.Add(a, _consts[62]))
	if dx == 0 {
		dz = bg
		goto a2
	}
	bh = dx
	goto aZ
a0:
	dy = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = dy
	au = dy
	goto o
a1:
	*(*int32)(unsafe.Add(a, _consts[62])) = bi + 1
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(f7)
	au = O
	goto o
a3:
	s = au
	bj = 0
a5:
	g = bj << 2
	h = 0
	f8 = m.G0
	p = f8 - 16
	switch h {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[11])) = 5
	A = -1
d:
	aP = bj + base.B2i32(A == 1)
	bI = *(*int32)(unsafe.Add(a, _consts[62]))
	if bI == 0 {
		fk = 0
		goto a8
	}
	gJ = Fn28029(m, bI, 9356698)
	a = m.M
	Y = gJ + bI
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if gK == 0 {
		goto a9
	}
	gL = Fn28017(m, Y, 9356698)
	a = m.M
	bJ = gL + Y
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if gM != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	fk = Y
a8:
	aQ = fk
p:
	if aQ == 0 {
		goto bb
	}
	if uint32(aP) < 16 {
		s = aQ
		bj = aP
		goto a5
	}
bb:
	Fn28045(m, u)
	a = m.M
	if aP == 0 {
		goto a4
	}
	Z = aP
	goto x
b:
	A = c
	goto d
a7:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if d5 == 58 {
		goto bc
	}
	d6 = s
bd:
	n = 0
	t = d6
	bs = d5
	y = -1
be:
	d7 = 0
	if base.B2i32(bs&255 == 58)&base.B2i32(y < d7) == d7 {
		goto bf
	}
	bu = 1
	ee = 0
	*(*uint16)(unsafe.Add(a, uint32(p|n&7<<(uint(bu)%32)))) = uint16(ee)
	ef = t + bu
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if eg == ee {
		goto bg
	}
	if n != 7 {
		eL = eg
		eM = ef
		eN = n
		goto q
	}
bh:
	A = 0
	goto d
a6:
	dA = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	bk = dA - 48
	if 9 < uint32(bk) {
		c = h
		goto b
	}
	dB = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	if 9 < uint32(dB-48) {
		goto bi
	}
	if dA == 48 {
		c = h
		goto b
	}
	f9 = int32(*(*int8)(unsafe.Add(a, uint32(s)+2)))
	dC = 48
	av = f9 - dC
	P = 10
	dD = bk*P + dB - dC
	ga = base.B2i32(uint32(av) < uint32(P))
	if uint32(av) < uint32(P) {
		goto bj
	}
	bl = dD
bk:
	if 255 < uint32(bl) {
		c = h
		goto b
	}
	if uint32(av) < uint32(P) {
		goto bl
	}
	dE = 2
bm:
	dF = bl
	dG = dE
bn:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))) = uint8(dF)
	aw = s + dG
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if gb != 46 {
		c = h
		goto b
	}
	dH = aw + 1
	dI = int32(*(*int8)(unsafe.Add(a, uint32(dH))))
	bm = dI - 48
	if 9 < uint32(bm) {
		c = h
		goto b
	}
	dJ = int32(*(*int8)(unsafe.Add(a, uint32(aw)+2)))
	if 9 < uint32(dJ-48) {
		goto bo
	}
	if dI == 48 {
		c = h
		goto b
	}
	gc = int32(*(*int8)(unsafe.Add(a, uint32(aw)+3)))
	dK = 48
	ax = gc - dK
	Q = 10
	dL = bm*Q + dJ - dK
	gd = base.B2i32(uint32(ax) < uint32(Q))
	if uint32(ax) < uint32(Q) {
		goto bp
	}
	bn = dL
bq:
	if 255 < uint32(bn) {
		c = h
		goto b
	}
	if uint32(ax) < uint32(Q) {
		goto br
	}
	dM = 2
bs:
	dN = bn
	dO = dM
bt:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[63]))) = uint8(dN)
	ay = dO + dH
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if ge != 46 {
		c = h
		goto b
	}
	dP = ay + 1
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(dP))))
	bo = dQ - 48
	if 9 < uint32(bo) {
		c = h
		goto b
	}
	dR = int32(*(*int8)(unsafe.Add(a, uint32(ay)+2)))
	if 9 < uint32(dR-48) {
		goto bu
	}
	if dQ == 48 {
		c = h
		goto b
	}
	gf = int32(*(*int8)(unsafe.Add(a, uint32(ay)+3)))
	dS = 48
	az = gf - dS
	R = 10
	dT = bo*R + dR - dS
	gg = base.B2i32(uint32(az) < uint32(R))
	if uint32(az) < uint32(R) {
		goto bv
	}
	bp = dT
bw:
	if 255 < uint32(bp) {
		c = h
		goto b
	}
	if uint32(az) < uint32(R) {
		goto bx
	}
	dU = 2
by:
	dV = bp
	dW = dU
bz:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = uint8(dV)
	aA = dW + dP
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if gh != 46 {
		c = h
		goto b
	}
	dX = aA + 1
	dY = int32(*(*int8)(unsafe.Add(a, uint32(dX))))
	bq = dY - 48
	if 9 < uint32(bq) {
		c = h
		goto b
	}
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(aA)+2)))
	if uint32(dZ-48) <= 9 {
		goto bA
	}
	d3 = bq
	d4 = 1
bB:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[65]))) = uint8(d3)
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dX+d4))))
	A = base.B2i32(gk == 0)
	goto d
bi:
	dF = bk
	dG = 1
	goto bn
bj:
	bl = av + dD*P
	goto bk
bl:
	dE = 3
	goto bm
bo:
	dN = bm
	dO = 1
	goto bt
bp:
	bn = ax + dL*Q
	goto bq
br:
	dM = 3
	goto bs
bu:
	dV = bo
	dW = 1
	goto bz
bv:
	bp = az + dT*R
	goto bw
bx:
	dU = 3
	goto by
bA:
	if dY == 48 {
		c = h
		goto b
	}
	gi = int32(*(*int8)(unsafe.Add(a, uint32(aA)+3)))
	d0 = 48
	aB = gi - d0
	S = 10
	d1 = bq*S + dZ - d0
	gj = base.B2i32(uint32(aB) < uint32(S))
	if uint32(aB) < uint32(S) {
		goto bC
	}
	br = d1
bD:
	if 255 < uint32(br) {
		c = h
		goto b
	}
	if uint32(aB) < uint32(S) {
		goto bE
	}
	d2 = 2
bF:
	d3 = br
	d4 = d2
	goto bB
bC:
	br = aB + d1*S
	goto bD
bE:
	d2 = 3
	goto bF
bc:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if gl == 58 {
		d6 = s + 1
		goto bd
	}
	A = 0
	goto d
bG:
	k = 0
	eO = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	bA = eO - 48
	if 9 < uint32(bA) {
		c = k
		goto b
	}
	eP = int32(*(*int8)(unsafe.Add(a, uint32(z)+1)))
	if 9 < uint32(eP-48) {
		goto bH
	}
	if eO == 48 {
		c = k
		goto b
	}
	gx = int32(*(*int8)(unsafe.Add(a, uint32(z)+2)))
	eQ = 48
	aI = gx - eQ
	U = 10
	eR = bA*U + eP - eQ
	gy = base.B2i32(uint32(aI) < uint32(U))
	if uint32(aI) < uint32(U) {
		goto bI
	}
	bB = eR
bJ:
	if 255 < uint32(bB) {
		c = k
		goto b
	}
	if uint32(aI) < uint32(U) {
		goto bK
	}
	eS = 2
bL:
	eT = bB
	eU = eS
bM:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[66]))) = uint8(eT)
	aJ = z + eU
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if gz != 46 {
		c = k
		goto b
	}
	eV = aJ + 1
	eW = int32(*(*int8)(unsafe.Add(a, uint32(eV))))
	bC = eW - 48
	if 9 < uint32(bC) {
		c = k
		goto b
	}
	eX = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+2)))
	if 9 < uint32(eX-48) {
		goto bN
	}
	if eW == 48 {
		c = k
		goto b
	}
	gA = int32(*(*int8)(unsafe.Add(a, uint32(aJ)+3)))
	eY = 48
	aK = gA - eY
	V = 10
	eZ = bC*V + eX - eY
	gB = base.B2i32(uint32(aK) < uint32(V))
	if uint32(aK) < uint32(V) {
		goto bO
	}
	bD = eZ
bP:
	if 255 < uint32(bD) {
		c = k
		goto b
	}
	if uint32(aK) < uint32(V) {
		goto bQ
	}
	e0 = 2
bR:
	e1 = bD
	e2 = e0
bS:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[67]))) = uint8(e1)
	aL = e2 + eV
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gC != 46 {
		c = k
		goto b
	}
	e3 = aL + 1
	e4 = int32(*(*int8)(unsafe.Add(a, uint32(e3))))
	bE = e4 - 48
	if 9 < uint32(bE) {
		c = k
		goto b
	}
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(aL)+2)))
	if 9 < uint32(e5-48) {
		goto bT
	}
	if e4 == 48 {
		c = k
		goto b
	}
	gD = int32(*(*int8)(unsafe.Add(a, uint32(aL)+3)))
	e6 = 48
	aM = gD - e6
	W = 10
	e7 = bE*W + e5 - e6
	gE = base.B2i32(uint32(aM) < uint32(W))
	if uint32(aM) < uint32(W) {
		goto bU
	}
	bF = e7
bV:
	if 255 < uint32(bF) {
		c = k
		goto b
	}
	if uint32(aM) < uint32(W) {
		goto bW
	}
	e8 = 2
bX:
	e9 = bF
	fa = e8
bY:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[68]))) = uint8(e9)
	aN = fa + e3
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if gF != 46 {
		c = k
		goto b
	}
	fb = aN + 1
	fc = int32(*(*int8)(unsafe.Add(a, uint32(fb))))
	bG = fc - 48
	if 9 < uint32(bG) {
		c = k
		goto b
	}
	fd = int32(*(*int8)(unsafe.Add(a, uint32(aN)+2)))
	if uint32(fd-48) <= 9 {
		goto bZ
	}
	fh = bG
	fi = 1
b0:
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[69]))) = uint8(fh)
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(fb+fi))))
	c = base.B2i32(gI == 0)
	goto b
q:
	n = n + 1
	t = eM
	bs = eL
	y = eN
	goto be
b1:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	eL = gw
	eM = bv + 1
	eN = y
	goto q
g:
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	i = 8
	gn = eD<<(uint(i)%32) | int32(uint32(eD)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[55]))) = uint16(gn)
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(p)+2)))
	gp = eE<<(uint(i)%32) | int32(uint32(eE)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = uint16(gp)
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	gq = eF<<(uint(i)%32) | int32(uint32(eF)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))) = uint16(gq)
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
	gr = eG<<(uint(i)%32) | int32(uint32(eG)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = uint16(gr)
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(p)+8)))
	gs = eH<<(uint(i)%32) | int32(uint32(eH)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = uint16(gs)
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(p)+10)))
	gt = eI<<(uint(i)%32) | int32(uint32(eI)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))) = uint16(gt)
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(p)+12)))
	gu = eJ<<(uint(i)%32) | int32(uint32(eJ)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[66]))) = uint16(gu)
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(p)+14)))
	gv = eK<<(uint(i)%32) | int32(uint32(eK)>>(uint(i)%32))
	*(*uint16)(unsafe.Add(a, uint32(g)+uint32(_consts[68]))) = uint16(gv)
	if aH == 0 {
		goto bG
	}
	A = 1
	goto d
r:
	ex = 1
	bz = p + by<<(uint(ex)%32)
	ey = (T-by)<<(uint(ex)%32) + 2
	if ey != 0 {
		goto b2
	}
b3:
	if 6 < T {
		z = aF
		aH = aG
		goto g
	}
	ez = 1
	eA = 7 - T
	if eA <= ez {
		goto b4
	}
	eB = eA
b5:
	eC = eB << 1
	if eC == 0 {
		z = aF
		aH = aG
		goto g
	}
	base.MemoryFill(m, bz, int32(0), eC)
	z = aF
	aH = aG
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(p|n&7<<1))) = uint16(aC)
	bv = t + aD
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if aE == 0 {
		goto b6
	}
	bw = 0
	if n == 7 {
		c = bw
		goto b
	}
	if aE == 58 {
		goto b1
	}
	if aE != 46 {
		c = bw
		goto b
	}
	if base.B2i32(y < 0)&base.B2i32(uint32(n) <= 5) != 0 {
		c = bw
		goto b
	}
	et = 1
	eu = n + et
	gm = 0
	*(*uint16)(unsafe.Add(a, uint32(p|eu&7<<(uint(et)%32)))) = uint16(gm)
	bx = eu
s:
	ev = 0
	ew = base.B2i32(aE == ev)
	if y < ev {
		z = t
		aH = ew
		goto g
	}
	T = bx
	aF = t
	aG = ew
	by = y
	goto r
t:
	ei = 4
	ej = eh + bt<<(uint(ei)%32)
	ek = int32(*(*int8)(unsafe.Add(a, uint32(t)+2)))
	el = ek - 48
	if 10 <= uint32(el) {
		goto b7
	}
	en = el
b8:
	eo = ej<<(uint(ei)%32) + en
	ep = int32(*(*int8)(unsafe.Add(a, uint32(t)+3)))
	eq = ep - 48
	if 10 <= uint32(eq) {
		goto b9
	}
	es = eq
ca:
	aC = eo<<4 + es
	aD = 4
	goto h
cb:
	eh = ed - 87
	goto t
bf:
	d8 = base.I32_extend8_s(bs)
	d9 = d8 - 48
	if 10 <= uint32(d9) {
		goto cc
	}
	bt = d9
cd:
	eb = int32(*(*int8)(unsafe.Add(a, uint32(t)+1)))
	ec = eb - 48
	if uint32(ec) < 10 {
		eh = ec
		goto t
	}
	ed = eb | 32
	if uint32(ed-97) <= 5 {
		goto cb
	}
	aC = bt
	aD = 1
	goto h
cc:
	ea = d8 | 32
	if 5 < uint32(ea-97) {
		goto bh
	}
	bt = ea - 87
	goto cd
bg:
	T = n
	aF = ef
	aG = bu
	by = n
	goto r
ce:
	aC = eo
	aD = 3
	goto h
cf:
	aC = ej
	aD = 2
	goto h
b7:
	em = ek | 32
	if 5 < uint32(em-97) {
		goto cf
	}
	en = em - 87
	goto b8
b9:
	er = ep | 32
	if 5 < uint32(er-97) {
		goto ce
	}
	es = er - 87
	goto ca
b6:
	if 0 <= y {
		bx = n
		goto s
	}
	if n == 7 {
		bx = n
		goto s
	}
	A = 0
	goto d
b2:
	base.MemoryCopy(m, bz-T<<1+14, bz, ey)
	goto b3
b4:
	eB = ez
	goto b5
bH:
	eT = bA
	eU = 1
	goto bM
bI:
	bB = aI + eR*U
	goto bJ
bK:
	eS = 3
	goto bL
bN:
	e1 = bC
	e2 = 1
	goto bS
bO:
	bD = aK + eZ*V
	goto bP
bQ:
	e0 = 3
	goto bR
bT:
	e9 = bE
	fa = 1
	goto bY
bU:
	bF = aM + e7*W
	goto bV
bW:
	e8 = 3
	goto bX
bZ:
	if fc == 48 {
		c = k
		goto b
	}
	gG = int32(*(*int8)(unsafe.Add(a, uint32(aN)+3)))
	fe = 48
	aO = gG - fe
	X = 10
	ff = bG*X + fd - fe
	gH = base.B2i32(uint32(aO) < uint32(X))
	if uint32(aO) < uint32(X) {
		goto cg
	}
	bH = ff
ch:
	if 255 < uint32(bH) {
		c = k
		goto b
	}
	if uint32(aO) < uint32(X) {
		goto ci
	}
	fg = 2
cj:
	fh = bH
	fi = fg
	goto b0
cg:
	bH = aO + ff*X
	goto ch
ci:
	fg = 3
	goto cj
a9:
	fj = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = fj
	aQ = fj
	goto p
ba:
	*(*int32)(unsafe.Add(a, _consts[62])) = bJ + 1
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(gN)
	aQ = Y
	goto p
y:
	q = 0
	fn = fm
ck:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[74]))) = q + 25666652
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75]))) = q + 25666648
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76]))) = q + 25666644
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56]))) = q + 25666640
	bK = fn + 4
	if Z&-4 != bK {
		q = q + 16
		fn = bK
		goto ck
	}
	if fl == 0 {
		goto B
	}
	fo = bK
	goto z
C:
	return 0
}
func Fn12170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, l, n, d, e, z, A, o, p, q, r, B, C, D, E int32
	var s, k, t, F, G, H, I, u, v, J, K, L, h, N, O, P int32
	var w, Q, x, R, y, S, T, U, V, W, c int32
	var i, j, f int64
	g = m.G0
	b = g + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l-8)))
	d = l0 + n
	e = *(*int32)(unsafe.Add(a, uint32(l-4)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if z == A {
		goto d
	}
	if l3 < 0 {
		goto c
	}
	k = l0 - l3
	if k < d {
		goto c
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = j
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 72057594037927937
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, e, g+-60, d, d, 1, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if I != 0 {
		c = k
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+51)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = f
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+59)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32))(m, e, g+-60, d, v, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	h = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+40))
	switch N {
	case 0:
		goto e
	case 1:
		goto f
	default:
		c = h
	}
a:
	m.G0 = b - -64
	return c
d:
	o = 0
	if o <= l3 {
		goto g
	}
	if l3 == -2 {
		c = o
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = i
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 72057594037927937
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l2, g+-60, d, d, 1, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if E == 1 {
		goto h
	}
	s = 0
i:
	c = s
	goto a
g:
	p = 0
	if n == p-l3 {
		goto j
	}
	q = p
k:
	c = q
	goto a
j:
	q = d
	goto k
b:
	return 0
h:
	s = d
	goto i
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if S != 1 {
		goto l
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = W
	goto a
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if P == 1 {
		goto n
	}
	w = 0
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q == 1 {
		goto p
	}
	x = 0
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if R == 1 {
		goto r
	}
	y = 0
s:
	c = y
	goto a
n:
	w = O
	goto o
p:
	x = w
	goto q
r:
	y = x
	goto s
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if T != 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 1 {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if V != 1 {
		c = h
		goto a
	}
	goto m
t:
	c = h
	goto a
u:
	c = h
	goto a
}
func Fn12950(m *base.Module, l0 int32) {
	a := m.M
	var f, U, V, W, X, Y, c, r, g, h, s, t, Z, i, u, aa int32
	var ab, ac, ad, v, ae, j, k, w, l, af, ag, ah, ai, aj, x, y int32
	var z, n, A, B, ak, o, al, am, an, ao, ap, aq, p, C, ar, D int32
	var as, at, E, au, av, b, d, F, G, H, I, J, aw, K, L, ax int32
	var e, N, O, P, Q, R, S, ay, T, az, q, aA, aB, aC, aD int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if c != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if x != 0 {
		goto i
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if E != 0 {
		goto k
	}
l:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if b != 0 {
		goto m
	}
n:
	aC = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[aC].(func(*base.Module, int32))(m, l0)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto d
e:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[X].(func(*base.Module, int32))(m, f)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		goto f
	}
a:
	return
g:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < r {
		goto o
	}
	l = c
p:
	af = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ag = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[ag].(func(*base.Module, int32))(m, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[ai].(func(*base.Module, int32))(m, l)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto h
o:
	g = 0
	h = c
	s = 0
	t = r
q:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	i = *(*int32)(unsafe.Add(a, uint32(Z+g)))
	if i != 0 {
		goto r
	}
	j = h
	k = t
s:
	w = s + 1
	if w < k {
		g = g + 4
		h = j
		s = w
		t = k
		goto q
	}
	l = j
	goto p
r:
	u = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if u != 0 {
		goto t
	}
u:
	ac = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[ac].(func(*base.Module, int32))(m, i)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	j = v
	k = ae
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[aa].(func(*base.Module, int32))(m, u)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto u
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 0 < y {
		goto v
	}
	D = x
w:
	as = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[as].(func(*base.Module, int32))(m, D)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	goto j
v:
	z = 0
	n = z
	A = y
	B = z
x:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	o = *(*int32)(unsafe.Add(a, uint32(ak+n)))
	if o != 0 {
		goto y
	}
	p = A
z:
	C = B + 1
	if C < p {
		n = n + 4
		A = p
		B = C
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	D = ar
	goto w
y:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[am].(func(*base.Module, int32))(m, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[ao].(func(*base.Module, int32))(m, o)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	p = aq
	goto z
k:
	au = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[au].(func(*base.Module, int32))(m, E)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	goto l
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if d <= 0 {
		q = b
		goto b
	}
	F = 1
	G = d - F
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = G
	H = b + G<<2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = J
	if d != F {
		goto A
	}
	K = J
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	if I == 0 {
		q = b
		goto b
	}
	L = I
C:
	Fn12842(m, L)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e <= 0 {
		goto D
	}
	N = 1
	O = e - N
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	Q = P + O<<2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(Q))) = S
	if e != N {
		goto E
	}
	T = S
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = T
	if R != 0 {
		L = R
		goto C
	}
D:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	q = az
b:
	aA = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[aA].(func(*base.Module, int32))(m, q)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	goto n
A:
	aw = *(*int32)(unsafe.Add(a, uint32(b+d<<2-8)))
	K = aw
	goto B
E:
	ay = *(*int32)(unsafe.Add(a, uint32(P+e<<2-8)))
	T = ay
	goto F
}
func Fn13007(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, y, c, z, A, B, b, C, D, E, F, G, H, o, f, I int32
	var p, J, i, K, q, g, L, N, O, P, Q, R, j, r, s, S int32
	var T, t, U, u, V, e, W, v, X, Y, d, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, k, w, al, am, x, an, ao, h, l int32
	n = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	z = Fn13152(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l0 == 0 {
		l = n
		goto e
	}
	if z < 0 {
		l = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, _consts[78]))
	b = m.T0[B].(func(*base.Module, int32) int32)(m, 84)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto g
	}
	o = 0
	base.MemoryFill(m, b, o, int32(84))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if f == o {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = I + 1
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto i
	}
	q = p
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	g = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Q = Fn13009(m, l0, g, L, N, O, P, g, g, g, c+8)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	switch Q + 1 {
	case 0:
		goto b
	case 1:
		goto k
	default:
	}
c:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aj == 0 {
		h = b
		goto d
	}
l:
	Fn12983(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	k = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w == k {
		h = k
		goto d
	}
	Fn12990(m, w)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	h = k
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	l = h
e:
	m.G0 = c + 16
	return l
a:
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto m
	}
n:
	Fn12994(m, l0, 8798278, 8917378)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	h = 0
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, E, F, G, 16, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto f
b:
	Fn12983(m, b)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto f
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i = Fn13008(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
	if i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 1
	q = i
	goto j
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto o
	}
	aa = Fn13010(m, l0, b, j)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if aa == -1 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if ac != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b
	ad = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ah = Fn13011(m, l0, ag)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah == -1 {
		goto b
	}
	goto c
o:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r != 0 {
		goto p
	}
	d = 0
	Fn12996(m, l0, 1757, d, d, 8869518, d, d, d, d)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto c
p:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	Fn13006(m, c+12, l0, s)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = Fn12703(m, T, 9263342)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	u = Fn12703(m, t, 9344683)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	e = 0
	Fn12997(m, l0, 2, 1757, e, e, u, r, e, e, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[X].(func(*base.Module, int32))(m, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
m:
	Fn12990(m, x)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto n
}
func Fn13213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, J, e, K, n, L, N, i, O, j, o, P, Q, l, R, S int32
	var T, p, U, q, g, V, h, W, X, c, Y, Z, r, aa, ab, d int32
	var ac, ad, ae, af, s, ag, ah, ai, aj, t, u, v, w, x, y, k int32
	var z, A, ak, al, am, an, B, C, D, ao, E, ap, F, aq, G, ar int32
	var H, as, I, at, b int32
	_, _, _ = Y, ac, ah
	f = 0
	J = m.G0
	e = J - 32
	m.G0 = e
	if l0 == f {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if K == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	i = N
h:
	if i == 0 {
		g = f
		goto c
	}
	if i == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	j = O
j:
	if j == 0 {
		g = f
		goto c
	}
	o = -1
	P = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch P {
	case 0, 8:
		g = f
		goto c
	default:
		b = o
	case 7:
		goto k
	}
a:
	m.G0 = e + 32
	return b
d:
	b = -1
	goto a
e:
	b = -1
	goto a
f:
	b = -1
	goto a
c:
	V = *(*int32)(unsafe.Add(a, _consts[78]))
	h = m.T0[V].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	if h == 0 {
		goto l
	}
	r = Fn12689(m, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r == 0 {
		goto m
	}
	if l1 != 0 {
		goto n
	}
	s = 13
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = Fn12593(m, ag, h)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aj != 0 {
		goto p
	}
	D = g
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = Fn12685(m, ao, 9295228)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	if E < 0 {
		goto r
	}
	F = E + D
	if l1 != 0 {
		goto s
	}
	H = F
t:
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = Fn12685(m, as, l2)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	if I < 0 {
		b = -1
		goto a
	}
	b = I + H
	goto a
g:
	i = 0
	goto h
i:
	j = 0
	goto j
k:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = Fn12685(m, Q, 9007855)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if l < 0 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if S != 0 {
		goto v
	}
	q = l
w:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8
	g = q
	goto c
b:
	return 0
u:
	b = o
	goto a
v:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = Fn12685(m, T, 9356698)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	if !(p < 0) {
		q = p + l
		goto w
	}
	b = -1
	goto a
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e))) = 9349531
	c = 0
	Y = Fn12280(m, c, c, c, X, c, 25, 2, 3, c, c, c, c, c, 8580673, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
	b = -1
	goto a
m:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 9349531
	d = 0
	ac = Fn12280(m, d, d, d, ab, d, 25, 2, 3, d, d, d, d, d, 8580673, e+16)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, _consts[77]))
	m.T0[ae].(func(*base.Module, int32))(m, h)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	b = -1
	goto a
n:
	s = 15
	goto o
p:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if t == 0 {
		goto x
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = u
	w = -1
y:
	x = w + 1
	y = *(*int32)(unsafe.Add(a, uint32(v)))
	if y != u {
		v = y
		w = x
		goto y
	}
	k = x
z:
	if k <= 0 {
		goto A
	}
	if k != 1 {
		goto B
	}
	C = f
C:
	D = g + C
	goto q
x:
	k = -1
	goto z
A:
	b = -1
	goto a
B:
	z = k - 1
	A = z
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	am = Fn12685(m, ak, al)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == -1 {
		b = -1
		goto a
	}
	B = A - 1
	if B != 0 {
		A = B
		goto D
	}
	C = z
	goto C
r:
	b = -1
	goto a
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = Fn12685(m, aq, 9299833)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if !(G < 0) {
		H = G + F
		goto t
	}
	b = -1
	goto a
}
func Fn13743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var C, b, l, D, s, E, F, t, G, n, H, I, J, K, o, L int32
	var p, N, O, P, u, Q, j, e, v, R, w, S, k, f, T, d int32
	var g, U, c, h, V, i, W, q, X, x, Y, y, Z, aa, z, ab int32
	var r, ac, A int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, B, an, ao int64
	C = m.G0
	b = C - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	l = Fn15176(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	F = *(*int32)(unsafe.Add(a, uint32(s)+672))
	t = Fn15501(m, E, 9101809, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = Fn15497(m, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15503(m, t)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	p = Fn15178(m, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if p <= 0 {
		goto d
	}
	j = b + 32
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 8855566
	e = b + 8
	v = 0
	if l == v {
		w = v
		goto e
	}
	R = Fn28022(m, l)
	a = m.M
	w = R
e:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8445663
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = ae
	k = b + 72
	if l3 != 0 {
		goto f
	}
	d = k
g:
	if l2 != 0 {
		goto h
	}
	c = d
i:
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 23326146
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(h))) = 8417391
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ak
	i = b + 8
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 23326165
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8715641
	W = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = W
	al = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = am
	q = b + 8
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	B = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(q))) = B
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = X
	an = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	x = Fn15499(m, n, l5, p, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = base.B2i32(0 < x)
	if 0 < x {
		r = y
		goto b
	}
	Fn15026(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15027(m, 8987953, 224, 8483576)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	z = 0
	Fn13998(m, l0, 80, 786691, z, z)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	r = y
b:
	Fn15498(m, n)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	A = r
j:
	m.G0 = b + 176
	return A
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8987953, 190, 8483576)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = 0
	Fn13998(m, l0, 80, 786691, o, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	A = o
	goto j
d:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8987953, 197, 8483576)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	u = 0
	Fn13998(m, l0, 80, 786691, u, u)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = 0
	goto b
f:
	f = b + 8
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 23326142
	T = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T
	af = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k))) = ag
	d = b + 92
	goto g
h:
	g = b + 8
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8473252
	U = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = U
	ah = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	c = d + 20
	goto i
}
func Fn14127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var aq, d, p, ar, as, I, at, au, av, J, aw, K, L, N, O, h int32
	var b, q, ax, P, ay, Q, az, R, aA, aB, S, aC, aD, T, j, U int32
	var V, W, X, Y, y, z, Z, aa, ab, ac, ad, r, s, l, f, t int32
	var n, ae, A, af, B, ag, e, c, g, u, aE, C, aF, aG, v, aH int32
	var D, ah, ai, aI, aJ, aK, w, aL, E, F, G, aM, aN, aO, aP, k int32
	var i, H, aj, ak, aQ, al, aR, am, an, ao, aS, ap, aT, x, o int32
	_, _, _ = aE, aH, aL
	aq = m.G0
	d = aq - 16
	m.G0 = d
	p = l2 & 7
	switch p - 2 {
	case 0:
		goto m
	default:
	case 2:
		goto n
	}
j:
	if l1 == 0 {
		o = 0
		goto e
	}
	K = -1
	if 4 < uint32(p) {
		o = K
		goto e
	}
	if p == 3 {
		o = K
		goto e
	}
	L = l0 + l1
	N = 1
	O = l3 & N
	h = l1
	b = l0
	q = 0
o:
	switch p - N {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
	if h <= 0 {
		goto s
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	j = T & 255
	if 0 <= T {
		r = j
		s = 1
		goto h
	}
	if j&224 == 192 {
		goto t
	}
	if j&240 == 224 {
		goto u
	}
	if j&248 != 240 {
		goto v
	}
	if uint32(h) < 4 {
		goto w
	}
	z = -3
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Z&192 != 128 {
		l = z
		goto f
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < aa {
		l = z
		goto f
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < ab {
		l = z
		goto f
	}
	ac = Z<<12&258048 | j<<18&1835008
	if uint32(ac-1114112) < 4293918720 {
		goto x
	}
	ad = 63
	r = ab&ad | aa&ad<<6 | ac
	s = 4
h:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = r
	l = s
f:
	f = l
a:
	if f < 0 {
		goto g
	}
	t = h - f
	n = b + f
i:
	if l0 == b {
		goto y
	}
	ae = 0
z:
	if O != 0 {
		goto A
	}
	A = 0
B:
	if L == n {
		goto C
	}
	af = A
D:
	if O != 0 {
		goto E
	}
	B = A
F:
	if l2&8 != 0 {
		goto G
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = Fn14129(m, aS, B|l3, l4, l5)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto b
	}
	if ap < 0 {
		goto g
	}
	x = ap + q
k:
	if n != L {
		h = t
		b = n
		q = x
		goto o
	}
	o = x
e:
	m.G0 = d + 16
	return o
g:
	o = -1
	goto e
m:
	if l1&1 == 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	Fn15027(m, 8974951, 156, 8768726)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto b
	}
	J = 0
	Fn15028(m, 13, 129, J, J)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	goto g
n:
	if l1&3 == 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	Fn15027(m, 8974951, 150, 8768726)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	I = 0
	Fn15028(m, 13, 133, I, I)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		o = -1
		goto e
	}
b:
	return 0
p:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aD
	t = h
	n = b + 1
	goto i
q:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S = aB << 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = S | aC
	t = h
	n = b + 2
	goto i
r:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	P = ax << 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	Q = ay<<16 | P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	R = az<<8 | Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = R | aA
	t = h
	n = b + 4
	goto i
s:
	f = 0
	goto a
t:
	if h == 1 {
		goto H
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if U&192 != 128 {
		goto I
	}
	V = j << 6 & 1984
	if uint32(V) < 128 {
		goto J
	}
	r = U&63 | V
	s = 2
	goto h
H:
	f = -1
	goto a
I:
	f = -3
	goto a
J:
	f = -4
	goto a
u:
	if uint32(h) < 3 {
		goto K
	}
	W = -3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if X&192 != 128 {
		l = W
		goto f
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < Y {
		l = W
		goto f
	}
	y = X<<6&4032 | j<<12&61440
	if uint32(y) < 2048 {
		goto L
	}
	if y&63488 != 55296 {
		goto M
	}
	f = -2
	goto a
K:
	f = -1
	goto a
L:
	f = -4
	goto a
M:
	r = y | Y&63
	s = 3
	goto h
v:
	f = -2
	goto a
w:
	f = -1
	goto a
x:
	f = -4
	goto a
y:
	ae = 32
	goto z
A:
	A = ae
	goto B
C:
	af = 64
	goto D
E:
	B = af
	goto F
G:
	ag = 6
	e = d + ag
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		goto N
	}
	if 128 <= uint32(c) {
		g = 4
		goto l
	}
	i = 1
c:
	if i < 0 {
		goto g
	}
	if i == 0 {
		x = q
		goto k
	}
	H = d + 6
	aj = i
	ak = q
O:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	al = Fn14129(m, aQ, B|l3, l4, l5)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto b
	}
	if al < 0 {
		goto g
	}
	am = 1
	an = ak + al
	ao = aj - am
	if ao != 0 {
		H = H + am
		aj = ao
		ak = an
		goto O
	}
	x = an
	goto k
l:
	if uint32(c) <= 2047 {
		goto P
	}
	if uint32(c) <= 65535 {
		goto Q
	}
	if 1114111 < uint32(c) {
		goto R
	}
	w = 4
	aL = base.B2i32(uint32(g) < uint32(w))
	if uint32(g) < uint32(w) {
		goto S
	}
	E = w
T:
	if e == 0 {
		k = E
		goto d
	}
	if uint32(g) < uint32(w) {
		k = E
		goto d
	}
	F = 63
	G = 128
	aM = c&F | G
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(aM)
	aN = int32(uint32(c)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aN)
	aO = int32(uint32(c)>>6)&F | G
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aO)
	aP = int32(uint32(c)>>12)&F | G
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aP)
	k = 4
d:
	i = k
	goto c
N:
	if 127 < uint32(c) {
		g = ag
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	i = 1
	goto c
P:
	u = 2
	aE = base.B2i32(uint32(g) < uint32(u))
	if uint32(g) < uint32(u) {
		goto U
	}
	C = u
V:
	if e == 0 {
		k = C
		goto d
	}
	if uint32(g) < uint32(u) {
		k = C
		goto d
	}
	aF = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aF)
	aG = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aG)
	i = 2
	goto c
U:
	C = -1
	goto V
Q:
	if c&63488 == 55296 {
		goto W
	}
	v = 3
	aH = base.B2i32(uint32(g) < uint32(v))
	if uint32(g) < uint32(v) {
		goto X
	}
	D = v
Y:
	if e == 0 {
		k = D
		goto d
	}
	if uint32(g) < uint32(v) {
		k = D
		goto d
	}
	ah = 63
	ai = 128
	aI = c&ah | ai
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(aI)
	aJ = int32(uint32(c)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(aJ)
	aK = int32(uint32(c)>>6)&ah | ai
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(aK)
	i = 3
	goto c
W:
	i = -2
	goto c
X:
	D = -1
	goto Y
R:
	i = -2
	goto c
S:
	E = -1
	goto T
}
func Fn14390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var J, K, L, M, q, N, r, s, O, t, u, P, v, w, Q, R int32
	var x, y, e, g, b, S, a, au, c, T, f, h, i, U, V, W int32
	var X, z, Y, A, Z, aa, ab, ac, ad, B, j, C, ae, af, D, av int32
	var ag, ah, k, l, ai, E, aw, d, n, o, aj, ak, al, am, F, an int32
	var G, ao, ap, aq, ar, as, p, H, I, at int32
	if l2 == 0 {
		goto c
	}
	if uint32(l2) <= uint32(l0) {
		goto d
	}
	J = 0
e:
	K = l0 - J
	L = 0
	M = 16
	q = int32(uint32(l2) >> (uint(M) % 32))
	if q != 0 {
		goto f
	}
	N = L
g:
	if q != 0 {
		goto h
	}
	r = l2
i:
	s = int32(uint32(r) >> 8)
	if s != 0 {
		goto j
	}
	O = 0
k:
	if s != 0 {
		goto l
	}
	t = r
m:
	u = int32(uint32(t) >> 4)
	if u != 0 {
		goto n
	}
	P = 0
o:
	if u != 0 {
		goto p
	}
	v = t
q:
	w = int32(uint32(v) >> 2)
	if w != 0 {
		goto r
	}
	Q = 0
s:
	if w != 0 {
		goto t
	}
	R = v
u:
	x = base.B2i32(l2 != L) | N | O | P | Q + base.B2i32(1 < uint32(R))
	if x != 32 {
		goto v
	}
	e = l1
	g = l2
	b = K
w:
	S = 16
	a = int32(uint32(g) >> (uint(S) % 32))
	if a != int32(uint32(b)>>(uint(S)%32)) {
		goto x
	}
	c = 65535
y:
	T = 65535
	f = g & T
	h = c * f
	i = c * a
	U = b - i
	if uint32(T) < uint32(U) {
		B = c
		j = h
		C = i
		goto a
	}
	V = 16
	if uint32(h) <= uint32(U<<(uint(V)%32)|int32(uint32(e)>>(uint(V)%32))) {
		B = c
		j = h
		C = i
		goto a
	}
	W = c - 1
	X = 0
	z = X
	Y = c
	A = X
z:
	Z = z + (b - W*a)
	aa = z + a
	ab = A - f
	ac = Y - 1
	if 65535 < uint32(Z) {
		goto A
	}
	ad = 16
	if uint32(Z<<(uint(ad)%32)|int32(uint32(e)>>(uint(ad)%32))) < uint32(A+W*f) {
		z = aa
		Y = ac
		A = ab
		goto z
	}
A:
	B = ac
	j = h + ab
	C = i - aa
a:
	ae = 16
	af = j << (uint(ae) % 32)
	D = int32(uint32(j)>>(uint(ae)%32)) + C + base.B2i32(uint32(e) < uint32(af))
	av = base.B2i32(uint32(b) < uint32(D))
	if uint32(b) < uint32(D) {
		goto B
	}
	ag = 0
C:
	ah = b - D + ag
	k = 16
	l = ah<<(uint(k)%32) | int32(uint32(e-af)>>(uint(k)%32))
	ai = 65535
	E = e << (uint(k) % 32)
	if a != ah&ai {
		goto D
	}
	d = ai
E:
	n = d * f
	o = d * a
	aj = l - o
	if 65535 < uint32(aj) {
		p = n
		H = d
		I = o
		goto b
	}
	ak = 16
	if uint32(n) <= uint32(aj<<(uint(ak)%32)|int32(uint32(E)>>(uint(ak)%32))) {
		p = n
		H = d
		I = o
		goto b
	}
	al = d - 1
	am = 0
	F = am
	an = d
	G = am
F:
	ao = F + (l - al*a)
	ap = F + a
	aq = G - f
	ar = an - 1
	if 65535 < uint32(ao) {
		goto G
	}
	as = 16
	if uint32(ao<<(uint(as)%32)|int32(uint32(E)>>(uint(as)%32))) < uint32(G+al*f) {
		F = ap
		an = ar
		G = aq
		goto F
	}
G:
	p = n + aq
	H = ar
	I = o - ap
b:
	at = 16
	return H - base.B2i32(uint32(l) < uint32(int32(uint32(p)>>(uint(at)%32))+I+base.B2i32(uint32(E) < uint32(p<<(uint(at)%32))))) | (B-av)<<(uint(k)%32)
c:
	return -1
d:
	J = l2
	goto e
f:
	N = M
	goto g
h:
	r = q
	goto i
j:
	O = 8
	goto k
l:
	t = s
	goto m
n:
	P = 4
	goto o
p:
	v = u
	goto q
r:
	Q = 2
	goto s
t:
	R = w
	goto u
v:
	y = 32 - x
	e = l1 << (uint(y) % 32)
	g = l2 << (uint(y) % 32)
	b = int32(int64(K<<(uint(y)%32)) | int64(int32(uint32(l1)>>(uint(x)%32))))
	goto w
x:
	au = base.I32_div_u_s(b, a)
	c = au
	goto y
B:
	ag = g
	goto C
D:
	aw = base.I32_div_u_s(l, a)
	d = aw
	goto E
}
func Fn14453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b5, q, b, b6, b7, aA, b8, c, aB, aC, aD, aE, r, b9, ca int32
	var aF, cb, cc, P, Q, R, S, d, T, aG, U, V, W, aH, cd, s int32
	var aI, ce, aJ, aK, aL, aM, aN, t, aO, X, e, f, g, aP, Y, aQ int32
	var aR, aS, aT, u, aU, Z, aV, aa, aW, ab, aX, ac, aY, ad, aZ, ae int32
	var af, a0, a1, a2, v, w, x, y, k, z, a3, a4, a5, ag, a6, a7 int32
	var a8, ah, a9, A, B, C, ai, ba, bb, bc, bd, aj, be, bf, bg, bh int32
	var bi, ak, bj, al, bk, D, am, bl, bm, l, n, cf, cg, bn, bo, bp int32
	var ch, bq, ci, br, an, bs, bt, bu, cj, bv, ck, bw, bx, ao, h, i int32
	var j, by, ap, bz, bA, bB, bC, E, bD, aq, bE, ar, bF, as, bG, at int32
	var bH, au, bI, bJ, av, bK, bL, bM, F, G, H, I, o, J, bN, bO int32
	var bP, aw, bQ, bR, bS, bT, bU, K, L, N, ax, bV, bW, bX, bY, ay int32
	var bZ, b0, b1, b2, az, b3, b4, cl, O int32
	p = 0
	b5 = m.G0
	q = b5 - 128
	m.G0 = q
	b = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b6 = Fn14412(m, l0, b)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto b
	}
	if b6 == 0 {
		O = p
		goto c
	}
	if 33 <= uint32(b) {
		goto e
	}
	c = q
f:
	if b != 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bx = *(*int32)(unsafe.Add(a, uint32(l3)))
	ao = 0
	if b <= ao {
		goto a
	}
	if 4 <= uint32(b) {
		goto h
	}
	G = bw
	H = c
	I = bx
	o = b
	J = ao
i:
	if o&1 != 0 {
		goto j
	}
	bQ = G
	bR = H
	bS = I
	bT = J
	bU = o
k:
	if o == 1 {
		goto a
	}
	K = bQ
	L = bR
	N = bS
	ax = bT
	bV = bU
l:
	bW = *(*int32)(unsafe.Add(a, uint32(L)))
	bX = bW - ax
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bX - bY
	ay = 4
	bZ = *(*int32)(unsafe.Add(a, uint32(L+ay)))
	b0 = base.B2i32(uint32(bX) < uint32(bY)) + base.B2i32(uint32(bW) < uint32(ax))
	b1 = bZ - b0
	b2 = *(*int32)(unsafe.Add(a, uint32(N+ay)))
	*(*int32)(unsafe.Add(a, uint32(K+ay))) = b1 - b2
	az = 8
	b3 = bV - 2
	if b3 != 0 {
		K = K + az
		L = L + az
		N = N + az
		ax = base.B2i32(uint32(b1) < uint32(b2)) + base.B2i32(uint32(bZ) < uint32(b0))
		bV = b3
		goto l
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	b4 = 1
	if c == q {
		O = b4
		goto c
	}
	Fn15908(m, c, 8987085, 98)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto b
	}
	O = b4
c:
	m.G0 = q + 128
	return O
b:
	return 0
e:
	aA = Fn15810(m, b, 4, 8987085, 66)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto b
	}
	if aA == 0 {
		O = p
		goto c
	}
	c = aA
	goto f
g:
	aB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aB != 0 {
		goto m
	}
	aC = c
n:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aD != 0 {
		goto o
	}
	aE = c
p:
	r = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aF = 1
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Q = r
	S = c
	T = r
	U = p
	W = p
	P = Q
	R = S
	d = T
	aG = U
	V = W
q:
	aH = 2
	cd = *(*int32)(unsafe.Add(a, uint32(aC+V<<(uint(aH)%32))))
	s = 31
	aI = cd & ((d + (r - ca)) >> (uint(s) % 32))
	ce = *(*int32)(unsafe.Add(a, uint32(aE+P<<(uint(aH)%32))))
	aJ = ce & ((d + (r - b9)) >> (uint(s) % 32))
	aK = aJ + aG
	aL = aI + aK
	*(*int32)(unsafe.Add(a, uint32(R))) = aL
	aM = base.B2i32(uint32(aK) < uint32(aJ)) + base.B2i32(uint32(aL) < uint32(aI))
	aN = d + 1
	if b != aN {
		Q = int32(uint32(d+(aF-cb))>>(uint(s)%32)) + P
		S = R + 4
		T = aN
		U = aM
		W = int32(uint32(d+(aF-cc))>>(uint(s)%32)) + V
		P = Q
		R = S
		d = T
		aG = U
		V = W
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(l3)))
	X = 0
	if b <= X {
		goto r
	}
	if 4 <= uint32(b) {
		goto s
	}
	w = t
	x = c
	y = aO
	k = b
	z = X
t:
	if k&1 != 0 {
		goto u
	}
	a6 = w
	a7 = x
	a8 = y
	ah = z
	a9 = k
v:
	if k == 1 {
		al = ah
		goto d
	}
	A = a6
	B = a7
	C = a8
	ai = ah
	ba = a9
w:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	bc = bb - ai
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bc - bd
	aj = 4
	be = *(*int32)(unsafe.Add(a, uint32(B+aj)))
	bf = base.B2i32(uint32(bc) < uint32(bd)) + base.B2i32(uint32(bb) < uint32(ai))
	bg = be - bf
	bh = *(*int32)(unsafe.Add(a, uint32(C+aj)))
	*(*int32)(unsafe.Add(a, uint32(A+aj))) = bg - bh
	bi = base.B2i32(uint32(bg) < uint32(bh)) + base.B2i32(uint32(be) < uint32(bf))
	ak = 8
	bj = ba - 2
	if bj != 0 {
		A = A + ak
		B = B + ak
		C = C + ak
		ai = bi
		ba = bj
		goto w
	}
	al = bi
d:
	bk = al
x:
	D = aM - bk
	am = D ^ -1
	bl = 0
	if b != 1 {
		goto y
	}
	bs = bl
z:
	bt = bs << 2
	bu = t + bt
	cj = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = bt + c
	ck = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cj&am | ck&D
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	goto a
m:
	aC = aB
	goto n
o:
	aE = aD
	goto p
r:
	bk = 0
	goto x
s:
	e = t
	f = c
	g = aO
	aP = b
	Y = X
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = aQ - Y
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aR - aS
	if uint32(aQ) < uint32(Y) {
		goto B
	}
	aT = 0
C:
	u = 4
	aU = *(*int32)(unsafe.Add(a, uint32(f+u)))
	Z = aT - base.B2i32(uint32(aR) < uint32(aS)) + aU
	aV = *(*int32)(unsafe.Add(a, uint32(g+u)))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = Z - aV
	aa = 8
	aW = *(*int32)(unsafe.Add(a, uint32(f+aa)))
	ab = aW - base.B2i32(uint32(Z) < uint32(aV)) - base.B2i32(uint32(aU) < uint32(Z))
	aX = *(*int32)(unsafe.Add(a, uint32(g+aa)))
	*(*int32)(unsafe.Add(a, uint32(e+aa))) = ab - aX
	ac = 12
	aY = *(*int32)(unsafe.Add(a, uint32(f+ac)))
	ad = aY - base.B2i32(uint32(ab) < uint32(aX)) - base.B2i32(uint32(aW) < uint32(ab))
	aZ = *(*int32)(unsafe.Add(a, uint32(g+ac)))
	*(*int32)(unsafe.Add(a, uint32(e+ac))) = ad - aZ
	ae = base.B2i32(uint32(ad) < uint32(aZ)) + base.B2i32(uint32(aY) < uint32(ad))
	af = 16
	a0 = e + af
	a1 = g + af
	a2 = f + af
	v = aP - u
	if uint32(u) <= uint32(v) {
		e = a0
		f = a2
		g = a1
		aP = v
		Y = ae
		goto A
	}
	if v == 0 {
		al = ae
		goto d
	}
	w = a0
	x = a2
	y = a1
	k = v
	z = ae
	goto t
B:
	aT = -1
	goto C
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	a4 = a3 - z
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(w))) = a4 - a5
	ag = 4
	a6 = w + ag
	a7 = x + ag
	a8 = y + ag
	ah = base.B2i32(uint32(a4) < uint32(a5)) + base.B2i32(uint32(a3) < uint32(z))
	a9 = k - 1
	goto v
y:
	bm = bl
	l = c
	n = t
D:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = cf&am | cg&D
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	bo = 4
	bp = n + bo
	ch = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = l + bo
	ci = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ch&am | ci&D
	*(*int32)(unsafe.Add(a, uint32(bq))) = bn
	br = 8
	an = bm + 2
	if b&-2 != an {
		bm = an
		l = l + br
		n = n + br
		goto D
	}
	if b&1 == 0 {
		goto a
	}
	bs = an
	goto z
h:
	h = bw
	i = c
	j = bx
	by = b
	ap = ao
E:
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = bz - ap
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bA - bB
	if uint32(bz) < uint32(ap) {
		goto F
	}
	bC = 0
G:
	E = 4
	bD = *(*int32)(unsafe.Add(a, uint32(i+E)))
	aq = bC - base.B2i32(uint32(bA) < uint32(bB)) + bD
	bE = *(*int32)(unsafe.Add(a, uint32(j+E)))
	*(*int32)(unsafe.Add(a, uint32(h+4))) = aq - bE
	ar = 8
	bF = *(*int32)(unsafe.Add(a, uint32(i+ar)))
	as = bF - base.B2i32(uint32(aq) < uint32(bE)) - base.B2i32(uint32(bD) < uint32(aq))
	bG = *(*int32)(unsafe.Add(a, uint32(j+ar)))
	*(*int32)(unsafe.Add(a, uint32(h+ar))) = as - bG
	at = 12
	bH = *(*int32)(unsafe.Add(a, uint32(i+at)))
	au = bH - base.B2i32(uint32(as) < uint32(bG)) - base.B2i32(uint32(bF) < uint32(as))
	bI = *(*int32)(unsafe.Add(a, uint32(j+at)))
	*(*int32)(unsafe.Add(a, uint32(h+at))) = au - bI
	bJ = base.B2i32(uint32(au) < uint32(bI)) + base.B2i32(uint32(bH) < uint32(au))
	av = 16
	bK = h + av
	bL = j + av
	bM = i + av
	F = by - E
	if uint32(E) <= uint32(F) {
		h = bK
		i = bM
		j = bL
		by = F
		ap = bJ
		goto E
	}
	if F == 0 {
		goto a
	}
	G = bK
	H = bM
	I = bL
	o = F
	J = bJ
	goto i
F:
	bC = -1
	goto G
j:
	bN = *(*int32)(unsafe.Add(a, uint32(H)))
	bO = bN - J
	bP = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bO - bP
	aw = 4
	bQ = G + aw
	bR = H + aw
	bS = I + aw
	bT = base.B2i32(uint32(bO) < uint32(bP)) + base.B2i32(uint32(bN) < uint32(J))
	bU = o - 1
	goto k
}
func Fn15589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, g, b, h, i, Q, s, t, R, S, T, u, v, U, w int32
	var V, x, d, j, W, k, X, y, z, Y, A, Z, B, aa, e, l int32
	var ab, n, ac, C, D, ad, E, ae, F, G, H, I, af, J, K, f int32
	var o, ag, p, ah, L, N, ai, O, P, q int32
	r = 0
	c = r
	g = r
f:
	b = l1 + c
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = -1
	Q = base.B2i32(h == i)
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if Q == base.B2i32(s != i) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if t != -1 {
		goto g
	}
h:
	if h == i {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if S == h {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if T != s {
		goto a
	}
c:
	u = l1 + g*40
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v != 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if w != 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if H == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto l
	}
d:
	J = l1 + c
	K = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if K == 0 {
		goto m
	}
	f = H
	o = K
n:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	p = Fn15868(m, ag)
	a = m.M
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	L = Fn15868(m, ah)
	a = m.M
	if p != L {
		O = L
		goto o
	}
	N = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai != 0 {
		f = f + N
		o = o + N
		goto n
	}
	O = p
o:
	if p-O == 0 {
		q = u
		goto b
	}
a:
	P = c + 40
	if l2*40 != P {
		c = P
		g = g + 1
		goto f
	}
	return 0
b:
	return q
m:
	q = J
	goto b
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R&t == 0 {
		goto a
	}
	goto h
i:
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if v != U {
		goto a
	}
	q = u
	goto b
j:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	switch V {
	case 0, 2:
	default:
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if x == 0 {
		goto e
	}
	d = w
	j = x
p:
	W = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	k = Fn15868(m, W)
	a = m.M
	X = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	y = Fn15868(m, X)
	a = m.M
	if k != y {
		A = y
		goto q
	}
	z = 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y != 0 {
		d = d + z
		j = j + z
		goto p
	}
	A = k
q:
	if k-A != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 0
	G = Z
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = G
	return b
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1+c+24)))
	if B == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = aa
	l = B
s:
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = Fn15868(m, ab)
	a = m.M
	ac = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	C = Fn15868(m, ac)
	a = m.M
	if n != C {
		E = C
		goto t
	}
	D = 1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 0 {
		e = e + D
		l = l + D
		goto s
	}
	E = n
t:
	if n-E != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = ae
	G = 0
	goto r
k:
	return 0
l:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af != I {
		goto a
	}
	goto d
	goto d
}
func Fn16746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, E, b, F, p, q, r, h, G, H, j, I, J, K, e, s int32
	var L, t, d, i, N, O, l, k, P, Q, R, f, S, T, U, V int32
	var W, X, Y, Z, g, u, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, v, n, al, am, an, ao, ap, aq, w, ar, as, x, y, z, at int32
	var A, au, av, aw, ax, ay, az, aA, B, C, aB, D, c int32
	o = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	if l1 == o {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = F
g:
	if p <= 0 {
		c = 1
		goto b
	}
	q = l3 + 8
	r = l3 + 4
	h = o
h:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	G = Fn14335(m, l2, 9338526, b - -64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G <= 0 {
		goto i
	}
	j = 0
	if l1 == j {
		e = j
		goto c
	}
	if h < 0 {
		e = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I <= h {
		e = j
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J+h<<2)))
	e = K
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L
k:
	if 0 < t {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	au = Fn14335(m, l2, 9297858, b)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if au <= 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = Fn16818(m, l2, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	if ax <= 0 {
		goto o
	}
	az = Fn14312(m, l2, 9356698)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	if az <= 0 {
		c = 0
		goto b
	}
	B = 1
	C = h + B
	if l1 == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = aB
q:
	if C < D {
		h = C
		goto h
	}
	c = B
b:
	m.G0 = b + 80
	return c
f:
	p = -1
	goto g
a:
	return 0
i:
	c = 0
	goto b
j:
	t = -1
	goto k
l:
	d = 0
	i = d
r:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	N = Fn14335(m, l2, 9338472, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N <= 0 {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	k = 0
	if l == k {
		f = k
		goto d
	}
	if i < 0 {
		f = k
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P <= i {
		f = k
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+i<<2)))
	f = R
d:
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	switch S {
	case 0:
		goto s
	case 1:
		goto t
	default:
		c = d
		goto b
	}
u:
	goto m
e:
	y = i + 1
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if z == 0 {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(z)))
	A = at
w:
	if y < A {
		i = y
		goto r
	}
	goto u
t:
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = Fn16888(m, g)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn16144(m, u)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	ad = Fn14335(m, l2, 9297198, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad <= 0 {
		c = d
		goto b
	}
	af = Fn14110(m, l2, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af <= 0 {
		c = d
		goto b
	}
	ah = Fn14312(m, l2, 9356698)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if ah <= 0 {
		c = d
		goto b
	}
	if g == 0 {
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = Fn16528(m, aj)
	a = m.M
	v = ak
y:
	if v <= 0 {
		goto e
	}
	n = 0
z:
	al = Fn16889(m, g, n)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	an = Fn17034(m, l2, ab, al, l3+12)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an <= 0 {
		c = d
		goto b
	}
	ap = Fn14312(m, l2, 9356698)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if 0 < ap {
		goto A
	}
	c = d
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	T = Fn14335(m, l2, 9298368, b+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T <= 0 {
		c = d
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	W = Fn14110(m, l2, V)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W <= 0 {
		c = d
		goto b
	}
	Y = Fn14312(m, l2, 9356698)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y <= 0 {
		c = d
		goto b
	}
	goto e
x:
	v = 0
	goto y
A:
	w = n + 1
	if g == 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = Fn16528(m, ar)
	a = m.M
	x = as
C:
	if x <= w {
		goto e
	}
	n = w
	goto z
B:
	x = 0
	goto C
v:
	A = -1
	goto w
n:
	c = 0
	goto b
o:
	c = 0
	goto b
p:
	D = -1
	goto q
}
func Fn17261(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, H, s, y, z, e, i, b, l, j, k, n, o, I, J, K int32
	var L, A, B, C, N, t, u, O, P, Q, p, c, q, r, g, h int32
	var D, E, R, S, F, T, U, V, W, X, v, Y, Z, aa, ab, ac int32
	var w, ad, G, ae, af, ag, ah, ai, x, aj, d int32
	f = 0
	H = m.G0
	s = H - 16
	m.G0 = s
	if l0 == f {
		d = f
		goto b
	}
	y = 1
	if l1 == 0 {
		d = y
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		d = y
		goto b
	}
	e = l1
	i = 0
	b = z
	l = f
	j = f
	k = f
	n = f
	o = f
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch I - 107 {
	case 0:
		goto k
	default:
		p = i
		c = l
		q = j
		r = k
		g = n
		h = o
	case 9:
		goto l
	}
d:
	D = e + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		e = D
		i = p
		b = E
		l = c
		j = q
		k = r
		n = g
		o = h
		goto j
	}
	if c == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R != 5 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	F = 5
	if S&F != F {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != 16 {
		goto g
	}
	U = Fn15996(m, c, l0+108, 16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto e
	}
g:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn15027(m, 8976255, 189, 8530334)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 57, 104, v, v)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	d = v
b:
	m.G0 = s + 16
	return d
c:
	p = i
	c = l
	q = j
	r = k
	g = n
	h = o
	goto d
f:
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8965722, u, 8613342)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	Fn15028(m, 57, 252, 8909657, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = 0
	goto b
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if K != 97 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if L != 103 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if A != 0 {
		goto m
	}
	if j == 0 {
		p = i
		c = e
		q = e
		r = k
		g = n
		h = o
		goto d
	}
	u = 78
	goto f
k:
	J = Fn28015(m, 8686215, b+1)
	a = m.M
	if J != 0 {
		goto c
	}
	if i == 0 {
		p = e
		c = l
		q = j
		r = k
		g = e
		h = o
		goto d
	}
	u = 46
	goto f
m:
	if A != 108 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B != 101 {
		goto n
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if C != 110 {
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	t = N
h:
	if t != 0 {
		goto c
	}
	if k == 0 {
		p = i
		c = l
		q = j
		r = e
		g = n
		h = e
		goto d
	}
	u = 69
	goto f
n:
	t = 101 - B
	goto h
o:
	t = 110 - C
	goto h
a:
	return 0
e:
	if h == 0 {
		goto i
	}
	Z = Fn15981(m, h, 16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	Fn15027(m, 8976255, 195, 8530334)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	w = 0
	Fn15028(m, 57, 104, w, w)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = w
	goto b
i:
	G = 1
	if g == 0 {
		d = G
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	af = Fn15981(m, g, ae)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af != 0 {
		d = G
		goto b
	}
	Fn15026(m)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	Fn15027(m, 8976255, 200, 8530334)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	x = 0
	Fn15028(m, 57, 104, x, x)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	d = x
	goto b
}
func Fn17607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, K, d, D, E, F, c, f, b, g, h, i, j, q, r, s int32
	var t, u, L, G, H, N, C, O, P, Q, R, S, T, U, V, A int32
	var W, X, Y, v, w, x, y, z, k, l, n, o, p, I, J, Z int32
	var aa, B int32
	e = 0
	K = m.G0
	d = K - 32
	m.G0 = d
	D = 1
	if l1 == e {
		B = D
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E == 0 {
		B = D
		goto e
	}
	if l0 == 0 {
		goto f
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = F
	c = l1
	f = F
	b = E
	g = e
	h = e
	i = e
	j = e
	q = e
	r = e
	s = e
	t = e
	u = e
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch L - 110 {
	case 0:
		goto i
	default:
		v = f
		w = g
		x = h
		y = i
		z = j
		k = q
		l = r
		n = s
		o = t
		p = u
	case 2:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	}
b:
	I = c + 20
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J != 0 {
		c = I
		f = v
		b = J
		g = w
		h = x
		i = y
		j = z
		q = k
		r = l
		s = n
		t = o
		u = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	Z = Fn17603(m, l0, d+8)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto d
	}
	B = Z
e:
	m.G0 = d + 32
	return B
f:
	B = 0
	goto e
c:
	Fn15026(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	Fn15027(m, 8966761, A, 8612663)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn15028(m, 57, 252, 8909657, d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto f
m:
	if j == 0 {
		v = f
		w = g
		x = h
		y = i
		z = c
		k = q
		l = r
		n = s
		o = t
		p = c
		goto b
	}
	A = 417
	goto c
a:
	v = f
	w = g
	x = h
	y = i
	z = j
	k = q
	l = r
	n = s
	o = t
	p = u
	goto b
l:
	V = Fn28015(m, 8507868, b+1)
	a = m.M
	if V == 0 {
		goto m
	}
	goto a
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if P != 108 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Q != 115 {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if R != 45 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	switch S - 109 {
	case 0:
		goto n
	default:
		v = f
		w = g
		x = h
		y = i
		z = j
		k = q
		l = r
		n = s
		o = t
		p = u
		goto b
	case 9:
		goto o
	}
j:
	O = Fn28015(m, 8765169, b+1)
	a = m.M
	if O != 0 {
		goto a
	}
	if g == 0 {
		v = f
		w = c
		x = h
		y = i
		z = j
		k = q
		l = c
		n = s
		o = t
		p = u
		goto b
	}
	A = 364
	goto c
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if G != 117 {
		goto p
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if H != 109 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	C = N
g:
	if C != 0 {
		goto a
	}
	if f == 0 {
		v = c
		w = g
		x = h
		y = i
		z = j
		k = c
		l = r
		n = s
		o = t
		p = u
		goto b
	}
	A = 353
	goto c
p:
	C = 117 - G
	goto g
q:
	C = 109 - H
	goto g
o:
	U = Fn28015(m, 8671858, b+5)
	a = m.M
	if U != 0 {
		goto a
	}
	if i == 0 {
		v = f
		w = g
		x = h
		y = c
		z = j
		k = q
		l = r
		n = s
		o = c
		p = u
		goto b
	}
	A = 402
	goto c
n:
	T = Fn28015(m, 8773937, b+5)
	a = m.M
	if T != 0 {
		goto a
	}
	if h == 0 {
		v = f
		w = g
		x = c
		y = i
		z = j
		k = q
		l = r
		n = c
		o = t
		p = u
		goto b
	}
	A = 391
	goto c
d:
	return 0
}
func Fn18538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, k, b, aW, f, Z, aa, ab, ac, ad, g, h, aX, aY, i, w int32
	var aZ, x, y, ae, a0, af, ag, ah, z, A, a1, B, ai, C, D, aj int32
	var a2, E, c, a3, a4, a5, e, F, a6, a7, G, H, ak, a8, al, am int32
	var an, I, J, a9, K, ao, n, d, ba, bb, bc, ap, o, aq, bd, be int32
	var bf, bg, ar, L, bh, as, N, at, bi, bj, bk, au, p, av, bl, bm int32
	var bn, bo, aw, O, bp, ax, P, ay, bq, br, bs, az, q, aA, bt, bu int32
	var bv, bw, aB, Q, bx, aC, R, aD, by, bz, bA, aE, r, aF, bB, bC int32
	var bD, bE, aG, S, bF, aH, T, aI, bG, bH, bI, aJ, s, aK, bJ, bK int32
	var bL, bM, aL, U, bN, aM, V, aN, bO, bP, bQ, aO, t, aP, bR, bS int32
	var bT, bU, aQ, W, bV, aR, X, aS, bW, bX, bY, bZ, j, aT, l, aU int32
	var b0, Y int32
	var u, v int64
	_, _ = aX, a4
	aV = m.G0
	k = aV - 16
	m.G0 = k
	b = Fn15811(m, 7, 8, 8979049, 45)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	if b == 0 {
		goto o
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l1 + 240
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1 + 192
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1 + 144
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1 + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1 + 48
	if l3 == f {
		Y = b
		goto e
	}
	Z = b + 40
	aa = b + 32
	ab = b + 24
	ac = b + 16
	ad = b + 8
	g = l3
	h = 0
p:
	aX = 9227513
	aY = m.G0
	i = aY - 32
	u = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	w = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if w == 0 {
		goto q
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if aZ != 0 {
		goto r
	}
	D = 0
s:
	aj = D + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(g+D))))
	if a2 == w {
		D = aj
		goto s
	}
	E = aj - 1
f:
	c = E + g
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a3 != 0 {
		goto t
	}
	if h != 0 {
		aU = h
		goto g
	}
	Fn15908(m, b, 8979049, 82)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	Fn15026(m)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	Fn15027(m, 8979049, 83, 8610565)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(k))) = l0
	Fn15028(m, 57, 245, 8930199, k)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
o:
	Y = 0
e:
	m.G0 = k + 16
	return Y
a:
	return 0
u:
	Fn27998(m, b, 6, 8, 12811)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+aU<<3))) = 0
	Y = b
	goto e
g:
	goto u
c:
	if l < 6 {
		g = d + c
		h = l
		goto p
	}
	aU = l
	goto g
b:
	aT = h + 1
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aT
	l = aT
	goto c
q:
	E = 0
	goto f
r:
	x = 9227514
	y = w
v:
	ae = i + int32(uint32(y)>>3)&28
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = int32(int64(a0) | int64(af<<(uint(y)%32)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ag != 0 {
		x = x + af
		y = ag
		goto v
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ah == 0 {
		C = g
		goto h
	}
	z = g
	A = ah
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(A)>>3)&28)))
	if int32(uint32(a1)>>(uint(A)%32))&1 == 0 {
		C = z
		goto h
	}
	B = z + 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ai != 0 {
		z = B
		A = ai
		goto w
	}
	C = B
h:
	E = C - g
	goto f
t:
	a4 = 9227513
	a5 = m.G0
	e = a5 - 32
	m.G0 = e
	F = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if F != 0 {
		goto x
	}
y:
	a7 = Fn28014(m, c, base.I32_extend8_s(F))
	a = m.M
	n = a7
d:
	m.G0 = e + 32
	d = n - c
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ba <= 0 {
		goto z
	}
A:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if bi <= 0 {
		goto B
	}
C:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bq <= 0 {
		goto D
	}
E:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if by <= 0 {
		goto F
	}
G:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bG <= 0 {
		goto H
	}
I:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if 0 < bO {
		l = h
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(Z)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aO = 0
	if d == aO {
		goto J
	}
	t = aO
K:
	aP = bQ + t
	bR = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	bS = Fn15868(m, bR)
	a = m.M
	bT = int32(*(*int8)(unsafe.Add(a, uint32(c+t))))
	bU = Fn15868(m, bT)
	a = m.M
	aQ = bS - bU
	if aQ != 0 {
		X = aQ
		goto i
	}
	W = 0
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if bV == W {
		X = W
		goto i
	}
	aR = t + 1
	if uint32(aR) < uint32(d) {
		t = aR
		goto K
	}
	X = W
i:
	aS = X
L:
	if aS == 0 {
		j = Z
		goto b
	}
	l = h
	goto c
M:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e))) = v
	G = 9227514
	H = F
N:
	ak = e + int32(uint32(H)>>3)&28
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = int32(int64(a8) | int64(al<<(uint(H)%32)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if am != 0 {
		G = G + al
		H = am
		goto N
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if an == 0 {
		n = c
		goto d
	}
	I = c
	J = an
O:
	a9 = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(J)>>3)&28)))
	if int32(uint32(a9)>>(uint(J)%32))&1 != 0 {
		n = I
		goto d
	}
	K = I + 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if ao != 0 {
		I = K
		J = ao
		goto O
	}
	n = K
	goto d
x:
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if a6 != 0 {
		goto M
	}
	goto y
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ap = 0
	if d == ap {
		goto P
	}
	o = ap
Q:
	aq = bc + o
	bd = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	be = Fn15868(m, bd)
	a = m.M
	bf = int32(*(*int8)(unsafe.Add(a, uint32(c+o))))
	bg = Fn15868(m, bf)
	a = m.M
	ar = be - bg
	if ar != 0 {
		N = ar
		goto j
	}
	L = 0
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bh == L {
		N = L
		goto j
	}
	as = o + 1
	if uint32(as) < uint32(d) {
		o = as
		goto Q
	}
	N = L
j:
	at = N
R:
	if at == 0 {
		j = b
		goto b
	}
	goto A
P:
	at = 0
	goto R
B:
	bj = *(*int32)(unsafe.Add(a, uint32(ad)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	au = 0
	if d == au {
		goto S
	}
	p = au
T:
	av = bk + p
	bl = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	bm = Fn15868(m, bl)
	a = m.M
	bn = int32(*(*int8)(unsafe.Add(a, uint32(c+p))))
	bo = Fn15868(m, bn)
	a = m.M
	aw = bm - bo
	if aw != 0 {
		P = aw
		goto k
	}
	O = 0
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bp == O {
		P = O
		goto k
	}
	ax = p + 1
	if uint32(ax) < uint32(d) {
		p = ax
		goto T
	}
	P = O
k:
	ay = P
U:
	if ay == 0 {
		j = ad
		goto b
	}
	goto C
S:
	ay = 0
	goto U
D:
	br = *(*int32)(unsafe.Add(a, uint32(ac)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	az = 0
	if d == az {
		goto V
	}
	q = az
W:
	aA = bs + q
	bt = int32(*(*int8)(unsafe.Add(a, uint32(aA))))
	bu = Fn15868(m, bt)
	a = m.M
	bv = int32(*(*int8)(unsafe.Add(a, uint32(c+q))))
	bw = Fn15868(m, bv)
	a = m.M
	aB = bu - bw
	if aB != 0 {
		R = aB
		goto l
	}
	Q = 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bx == Q {
		R = Q
		goto l
	}
	aC = q + 1
	if uint32(aC) < uint32(d) {
		q = aC
		goto W
	}
	R = Q
l:
	aD = R
X:
	if aD == 0 {
		j = ac
		goto b
	}
	goto E
V:
	aD = 0
	goto X
F:
	bz = *(*int32)(unsafe.Add(a, uint32(ab)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = 0
	if d == aE {
		goto Y
	}
	r = aE
Z:
	aF = bA + r
	bB = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	bC = Fn15868(m, bB)
	a = m.M
	bD = int32(*(*int8)(unsafe.Add(a, uint32(c+r))))
	bE = Fn15868(m, bD)
	a = m.M
	aG = bC - bE
	if aG != 0 {
		T = aG
		goto m
	}
	S = 0
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bF == S {
		T = S
		goto m
	}
	aH = r + 1
	if uint32(aH) < uint32(d) {
		r = aH
		goto Z
	}
	T = S
m:
	aI = T
aa:
	if aI == 0 {
		j = ab
		goto b
	}
	goto G
Y:
	aI = 0
	goto aa
H:
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aJ = 0
	if d == aJ {
		goto ab
	}
	s = aJ
ac:
	aK = bI + s
	bJ = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	bK = Fn15868(m, bJ)
	a = m.M
	bL = int32(*(*int8)(unsafe.Add(a, uint32(c+s))))
	bM = Fn15868(m, bL)
	a = m.M
	aL = bK - bM
	if aL != 0 {
		V = aL
		goto n
	}
	U = 0
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bN == U {
		V = U
		goto n
	}
	aM = s + 1
	if uint32(aM) < uint32(d) {
		s = aM
		goto ac
	}
	V = U
n:
	aN = V
ad:
	if aN == 0 {
		j = aa
		goto b
	}
	goto I
ab:
	aN = 0
	goto ad
J:
	aS = 0
	goto L
}
func Fn20650(m *base.Module, l0 int32) {
	a := m.M
	var o, c, p, z, e, A, B, f, q, C, r, s, D, g, t, i int32
	var u, E, F, G, H, h, I, J, K, L, N, v, O, P, Q, k int32
	var R, b, j, w, S, T, U, V, x, l, W, n, X, y int32
	var d int64
	_ = F
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = l0 + 136
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = o
d:
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(z)+16))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if q == 0 {
		goto e
	}
	s = q - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(s)
	D = *(*int32)(unsafe.Add(a, uint32(p+s&255<<2)))
	g = D
f:
	t = f + 2
	i = *(*int32)(unsafe.Add(a, uint32(c)+108))
	u = i + 7
	E = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if E <= i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = i + 1
	H = *(*int32)(unsafe.Add(a, uint32(c)+104))
	h = H + i*20
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = 56
h:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(A<<4+B)+12))
	K = *(*int32)(unsafe.Add(a, uint32(J)+72))
	Fn20545(m, l0, 0, I, K, 116)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+112))
	v = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if N < v+5 {
		goto i
	}
	k = v
j:
	R = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b = R + k*20
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+29)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+21)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 52
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+61)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 425201762304
	*(*int64)(unsafe.Add(a, uint32(b)+69)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+89)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+81)) = d
	w = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k + w
	S = 129
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	T = 130
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(T)
	U = 124
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(U)
	V = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = V + 5
	x = 1
	l = f + x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f - x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	W = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(W)
	if g == j {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(n) {
		goto c
	}
	X = n + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(p+n<<2))) = g
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y != 0 {
		e = y
		goto d
	}
a:
	return
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = C + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	g = r
	goto f
g:
	F = Fn20127(m, c, 56, t, u, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto h
	}
b:
	return
i:
	O = Fn20117(m, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if O != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+108))
	k = Q
	goto j
}
func Fn21104(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, C, D, o, b, p, E, F, G, d, h, i, q, H, r, e int32
	var s, I, J, K, L, N, O, P, Q, R, S, T, f, t, u, v int32
	var U, g, c, w, x, y, j, z, A, k, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ae, af, l, B, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar int32
	_, _, _, _, _, _ = N, P, Z, ab, ak, am
	n = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < n {
		goto c
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	E = Fn20134(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if c != 0 {
		goto f
	}
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ar = m.G0
	m.G0 = ar + 32
	return aq
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < h {
		goto h
	}
	u = h
i:
	v = u << 2
	if v != 0 {
		goto j
	}
k:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	goto e
h:
	i = n
	q = h
l:
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	r = *(*int32)(unsafe.Add(a, uint32(H+i<<2)))
	if r != 0 {
		goto m
	}
	f = q
n:
	t = i + 1
	if t < f {
		i = t
		q = f
		goto l
	}
	u = f
	goto i
m:
	e = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	I = *(*int32)(unsafe.Add(a, _consts[81]))
	if I != 0 {
		goto p
	}
q:
	R = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[R].(func(*base.Module, int32))(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s != 0 {
		e = s
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = T
	goto n
p:
	J = *(*int32)(unsafe.Add(a, _consts[83]))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = 25704416
	O = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = O - K
	P = 25704452
	Q = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = Q - 1
	goto q
j:
	U = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryFill(m, U, int32(0), v)
	goto k
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = w - x
	if w <= x {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto g
r:
	y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if 0 < y {
		goto t
	}
u:
	ag = *(*int32)(unsafe.Add(a, _consts[81]))
	if ag != 0 {
		goto v
	}
w:
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[ao].(func(*base.Module, int32))(m, c)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	goto s
t:
	j = c + 40
	z = y
	A = 0
x:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto y
	}
	l = z
z:
	B = A + 1
	if B < l {
		j = j + 12
		z = l
		A = B
		goto x
	}
	goto u
y:
	V = *(*int32)(unsafe.Add(a, _consts[81]))
	if V != 0 {
		goto A
	}
B:
	ad = *(*int32)(unsafe.Add(a, _consts[82]))
	m.T0[ad].(func(*base.Module, int32))(m, k)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	l = af
	goto z
A:
	W = *(*int32)(unsafe.Add(a, _consts[83]))
	X = m.T0[W].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = 25704416
	aa = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = aa - X
	ab = 25704452
	ac = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = ac - 1
	goto B
v:
	ah = *(*int32)(unsafe.Add(a, _consts[83]))
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = 25704416
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, _consts[84])) = al - ai
	am = 25704452
	an = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, _consts[85])) = an - 1
	goto w
}
func Fn21137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var u, L, l, N, O, v, n, o, w, P, p, x, e, f, b, Q int32
	var g, R, S, T, y, U, V, W, z, X, Y, A, Z, aa, ab, q int32
	var ac, ad, B, d, C, r, D, c, ae, af, E, ag, ah, ai, F, aj int32
	var ak, G, al, am, an, h, ao, s, i, ap, aq, H int32
	var j, I, k, t, J, K int64
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	l = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l)+40))
	if N != 0 {
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l)+36))
	if l2 != 0 {
		goto j
	}
	am = Fn21145(m, c)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	h = am
k:
	if h != 0 {
		s = h
		i = 1
		goto e
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = h
	i = base.B2i32(ao != 0)
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	if i != 0 {
		goto l
	}
	ap = Fn21146(m, l0, l1)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	H = ap
m:
	return H
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = l + 20
	n = v
	o = u
	j = 0
n:
	w = *(*int32)(unsafe.Add(a, uint32(n)+16))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if P != 0 {
		p = o
		k = j
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(w)))
	if o != 0 {
		goto o
	}
p:
	p = 1
	k = I
f:
	x = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if x != 0 {
		n = x
		o = p
		j = k
		goto n
	}
	e = 1
	f = v
q:
	b = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if Q != 0 {
		d = e
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)))
	if k != t {
		goto r
	}
	if l2 == 0 {
		goto s
	}
t:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		goto u
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
g:
	Fn21144(m, y, b, 1, l3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(y)+44))
	if V != 0 {
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X)+4)))
	J = *(*int64)(unsafe.Add(a, uint32(b+Y*104)+168))
	if base.B2i32(z == 0)&base.B2i32(l3 <= J) != 0 {
		goto c
	}
	if z == 0 {
		goto g
	}
	if l3 < J {
		goto g
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(A)+44))
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 0
	q = Z
v:
	if q != 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if ad != 0 {
		goto x
	}
	B = 0
y:
	d = B
b:
	C = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if C != 0 {
		e = d
		f = C
		goto q
	}
	r = 0
	D = d
z:
	s = r
	i = base.B2i32(r|D != 0)
	goto e
o:
	if O == base.B2i32(I < j) {
		p = 1
		k = j
		goto f
	}
	goto p
s:
	aa = Fn21145(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	q = aa
	goto v
r:
	g = 0
	if l2 == g {
		d = g
		goto b
	}
	if l3 == t {
		d = g
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if R == base.B2i32(l3 < t) {
		goto t
	}
	d = g
	goto b
u:
	Fn21143(m, b, l3)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto c
	}
a:
	return 0
w:
	r = q
	D = e
	goto z
x:
	B = e
	goto y
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ae == 0 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
h:
	Fn21144(m, E, c, 1, l3)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)+44))
	if ah != 0 {
		goto d
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ai != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+4)))
	K = *(*int64)(unsafe.Add(a, uint32(c+ak*104)+168))
	if base.B2i32(F == 0)&base.B2i32(l3 <= K) != 0 {
		goto d
	}
	if F == 0 {
		goto h
	}
	if l3 < K {
		goto h
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	al = *(*int32)(unsafe.Add(a, uint32(G)+44))
	*(*int32)(unsafe.Add(a, uint32(G)+44)) = 0
	h = al
	goto k
A:
	Fn21143(m, c, l3)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	goto d
l:
	H = s
	goto m
}
func Fn21788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aB, g, f, aC, h, aD, aE, aF, aG, d, aH, aI, aJ, b, D, E int32
	var F, aK, G, H, I, aL, aM, i, J, K, aN, j, k, L, aO, N int32
	var l, O, aP, P, Q, R, aQ, S, T, U, aR, aS, n, V, W, aT int32
	var o, p, X, aU, Y, q, Z, aa, aV, aW, ab, ac, ad, aX, ae, af int32
	var ag, aY, aZ, r, ah, ai, a0, s, t, aj, a1, ak, u, al, a2, am int32
	var an, ao, a3, ap, aq, ar, a4, a5, v, as, at, a6, w, x, au, a7 int32
	var av, y, aw, ax, a8, a9, ba, bb, bc, bd, z, ay, az, A, be, bf int32
	var bg, B, bh, bi, C, e, bj, bk, bl, aA, bm, bn, bo, bp, bq, br int32
	var c int32
	aB = m.G0
	g = aB - 16
	m.G0 = g
	f = 27
	aC = *(*int32)(unsafe.Add(a, _consts[86]))
	h = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, 1, 24)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	if h == 0 {
		c = f
		goto b
	}
	aE = Fn21538(m, l0, 8394632, h, 14728)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	if aE != 0 {
		c = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[86]))
	d = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, 1, 160)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	if d == 0 {
		c = f
		goto b
	}
	aI = Fn22006(m, l1, 8673860, d, 14729)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	if aI != 0 {
		c = f
		goto b
	}
	b = l0 + 780
	D = 34
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[87]))))
	H = G & D
	I = *(*int32)(unsafe.Add(a, uint32(F+H<<2)))
	if I == E {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = H
	J = I
	K = E
l:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i+aL))))
	if aN == D {
		l = J
		goto c
	}
	j = 0
	k = (i + 1) & G
	L = *(*int32)(unsafe.Add(a, uint32(F+k<<2)))
	if L == j {
		l = j
		goto c
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k+aM))))
	N = K + 1
	if uint32(N&255) <= uint32(aO) {
		i = k
		J = L
		K = N
		goto l
	}
	l = j
c:
	O = l
m:
	if O == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, _consts[88]))
	P = 34
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[87]))))
	T = S & P
	U = *(*int32)(unsafe.Add(a, uint32(R+T<<2)))
	if U == Q {
		goto n
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = T
	V = U
	W = Q
o:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(n+aR))))
	if aT == P {
		q = V
		goto e
	}
	o = 0
	p = (n + 1) & S
	X = *(*int32)(unsafe.Add(a, uint32(R+p<<2)))
	if X == o {
		q = o
		goto e
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(p+aS))))
	Y = W + 1
	if uint32(Y&255) <= uint32(aU) {
		n = p
		V = X
		W = Y
		goto o
	}
	q = o
e:
	Z = q
p:
	aa = m.T0[aP].(func(*base.Module, int32) int32)(m, Z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aa
	if aa != 0 {
		goto d
	}
	Fn22007(m, l1, 8673860)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	c = f
b:
	m.G0 = g + 16
	return c
a:
	return 0
d:
	ab = 35
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[87]))))
	af = ae & ab
	ag = *(*int32)(unsafe.Add(a, uint32(ad+af<<2)))
	if ag == ac {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = af
	ah = ag
	ai = ac
r:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(r+aY))))
	if a0 == ab {
		u = ah
		goto f
	}
	s = 0
	t = (r + 1) & ae
	aj = *(*int32)(unsafe.Add(a, uint32(ad+t<<2)))
	if aj == s {
		u = s
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t+aZ))))
	ak = ai + 1
	if uint32(ak&255) <= uint32(a1) {
		r = t
		ah = aj
		ai = ak
		goto r
	}
	u = s
f:
	al = u
s:
	if al == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[88]))
	am = 35
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+62)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[87]))))
	aq = ap & am
	ar = *(*int32)(unsafe.Add(a, uint32(ao+aq<<2)))
	if ar == an {
		goto t
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = aq
	as = ar
	at = an
u:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(v+a4))))
	if a6 == am {
		y = as
		goto h
	}
	w = 0
	x = (v + 1) & ap
	au = *(*int32)(unsafe.Add(a, uint32(ao+x<<2)))
	if au == w {
		y = w
		goto h
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x+a5))))
	av = at + 1
	if uint32(av&255) <= uint32(a7) {
		v = x
		as = au
		at = av
		goto u
	}
	y = w
h:
	aw = y
v:
	ax = m.T0[a2].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = ax
	if ax != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ba = *(*int32)(unsafe.Add(a, _consts[89]))
	m.T0[ba].(func(*base.Module, int32))(m, a9)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 0
	Fn22007(m, l1, 8673860)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	c = f
	goto b
k:
	O = 0
	goto m
n:
	Z = 0
	goto p
g:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+1912))
	z = bd + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	ay = Fn28022(m, z)
	a = m.M
	if uint32(ay) < 7 {
		goto i
	}
	az = ay + z
	A = az - 7
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(A+4))))
	if be^1887007803|(bf^15717) != 0 {
		goto i
	}
	bg = 0
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bg)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+2076))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(az-1))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[90]))))
	switch bi - 65 {
	case 0:
		goto w
	default:
	case 3:
		goto x
	}
	C = B & -8193
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+2076)) = C
i:
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	e = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = -1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1022)))
	*(*uint8)(unsafe.Add(a, uint32(d)+153)) = uint8(bj)
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1020)))
	*(*uint8)(unsafe.Add(a, uint32(d)+154)) = uint8(bk)
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if bl&8 == e {
		c = e
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if aA != 0 {
		goto y
	}
	bo = *(*int32)(unsafe.Add(a, _consts[91]))
	if bo <= 0 {
		c = e
		goto b
	}
z:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+152)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	Fn21526(m, l0, 8960679, g)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	c = e
	goto b
q:
	al = 0
	goto s
t:
	aw = 0
	goto v
x:
	C = B | 16384
	goto j
w:
	C = B | 8192
	goto j
y:
	bm = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bm <= 0 {
		c = e
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, _consts[91]))
	if 0 < bn {
		goto z
	}
	c = e
	goto b
}
func Fn22314(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, W, w, x, o, p, q, r, X, y, z, A, s, t, i int32
	var j, Y, B, Z, C, D, e, aa, ab, ac, ad, E, F, G, u, f int32
	var g, ae, H, af, I, ag, J, K, L, N, O, v, b, c, ah, P int32
	var ai, Q, aj, R, ak, S, al, T, am, U, V, h, k, an, ao, ap int32
	var l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = l1 + n
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	switch W - 2 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
d:
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l - l1
	goto d
f:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch ad - 8 {
	case 0:
		goto g
	default:
		goto d
	case 8:
		goto h
	}
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	switch w - 8 {
	case 0:
		goto i
	default:
		goto d
	case 8:
		goto j
	}
b:
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(aa)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(w)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ab != 4 {
		l = e
		goto a
	}
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ac)
	l = e
	goto a
j:
	A = l1 + 2
	if l2 != 0 {
		goto k
	}
	s = A
l:
	if l2 != 0 {
		goto m
	}
	t = l1 + 4
n:
	if uint32(d) <= uint32(t) {
		e = s
		goto b
	}
	i = t
	j = s
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(Y)
	B = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i+B))))
	*(*uint8)(unsafe.Add(a, uint32(j+B))) = uint8(Z)
	C = j + 2
	D = i + 4
	if uint32(D) < uint32(d) {
		i = D
		j = C
		goto o
	}
	e = C
	goto b
i:
	x = l1 + 1
	if l2 != 0 {
		goto p
	}
	o = x
q:
	if l2 != 0 {
		goto r
	}
	p = l1 + 2
s:
	if uint32(d) <= uint32(p) {
		e = o
		goto b
	}
	q = p
	r = o
t:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(X)
	y = r + 1
	z = q + 2
	if uint32(z) < uint32(d) {
		q = z
		r = y
		goto t
	}
	e = y
	goto b
p:
	o = l1
	goto q
r:
	p = x
	goto s
k:
	s = l1
	goto l
m:
	t = A
	goto n
c:
	an = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(k)
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ao != 6 {
		l = h
		goto a
	}
	ap = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ap)
	l = h
	goto a
h:
	if l2 != 0 {
		goto u
	}
	L = 6
v:
	N = l1 + L
	O = 48
	if l2 != 0 {
		goto w
	}
	v = 8
x:
	if uint32(n) <= uint32(v) {
		h = N
		k = O
		goto c
	}
	b = l1 + v
	c = N
y:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	P = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b+P))))
	*(*uint8)(unsafe.Add(a, uint32(c+P))) = uint8(ai)
	Q = 2
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	*(*uint8)(unsafe.Add(a, uint32(c+Q))) = uint8(aj)
	R = 3
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b+R))))
	*(*uint8)(unsafe.Add(a, uint32(c+R))) = uint8(ak)
	S = 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b+S))))
	*(*uint8)(unsafe.Add(a, uint32(c+S))) = uint8(al)
	T = 5
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+T))))
	*(*uint8)(unsafe.Add(a, uint32(c+T))) = uint8(am)
	U = c + 6
	V = b + 8
	if uint32(V) < uint32(d) {
		b = V
		c = U
		goto y
	}
	h = U
	k = O
	goto c
g:
	if l2 != 0 {
		goto z
	}
	E = 3
A:
	F = l1 + E
	G = 24
	if l2 != 0 {
		goto B
	}
	u = 4
C:
	if uint32(n) <= uint32(u) {
		h = F
		k = G
		goto c
	}
	f = l1 + u
	g = F
D:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ae)
	H = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	*(*uint8)(unsafe.Add(a, uint32(g+H))) = uint8(af)
	I = 2
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+I))))
	*(*uint8)(unsafe.Add(a, uint32(g+I))) = uint8(ag)
	J = g + 3
	K = f + 4
	if uint32(K) < uint32(d) {
		f = K
		g = J
		goto D
	}
	h = J
	k = G
	goto c
z:
	E = 0
	goto A
B:
	u = 1
	goto C
u:
	L = 0
	goto v
w:
	v = 2
	goto x
}
func Fn23474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var P, as, e, at, au, av, aw, ax, ay, az, aA, b, h, aB, t, aC int32
	var aD, aE, aF, aG, k, u, Q, aH, R, aI, S, v, T, U, w, aJ int32
	var V, x, H, W, aK, X, Y, Z, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var g, o, I, aT, aa, p, ab, J, aU, aV, y, aW, K, aX, aY, q int32
	var z, ac, L, ad, aZ, ae, a0, a1, af, N, r, a2, a3, a4, a5, a6 int32
	var s, a7, d, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, c, i, bi int32
	var A, bj, bk, bl, bm, bn, l, B, ag, bo, ah, bp, ai, C, aj, ak int32
	var D, bq, al, E, O, am, br, an, ao, ap, bs, bt, bu, bv, bw, bx int32
	var by, bz, aq, f, j, F, bA, bB, bC, bD, bE, n, G, ar, bF, bG int32
	var bH, bI, bJ, bK int32
	_, _, _, _, _, _ = aL, aN, bs, bu, bG, bI
	P = 0
	as = m.G0
	e = as - 112
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(l0)+260)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = l1
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	av = m.T0[au].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	if av == 3 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+44))
	m.T0[aQ].(func(*base.Module, int32, int32, int32))(m, e+16, l2, l4)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aS {
		goto b
	}
	g = P
q:
	o = e + 16
	I = 0
	if g < I {
		N = I
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aT <= g {
		N = I
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa != 0 {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aW+g<<2)))
	if 0 <= K {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	q = y
	z = aY + K&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(e+104))) = z
	ac = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ac != 0 {
		goto t
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+g<<2)))
	af = a1
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = af
	N = 1
i:
	if N == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+104))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if a2 == 50 {
		goto v
	}
w:
	a4 = Fn28015(m, r, 8885283)
	a = m.M
	if a4 == 0 {
		s = l0 + 196
		goto d
	}
	a5 = Fn28015(m, r, 8836077)
	a = m.M
	if a5 == 0 {
		s = l0 + 132
		goto d
	}
	a6 = Fn28015(m, r, 8450529)
	a = m.M
	if a6 != 0 {
		goto x
	}
	s = l0 + 68
d:
	a7 = m.G0
	d = a7 - 144
	m.G0 = d
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(s)+4)))
	if 31 < uint32(a8) {
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	bb = m.T0[ba].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == 3 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(l2)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	by = m.T0[bx].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+140, l4)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = by
	aq = 8
	f = d + aq
	j = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	F = *(*int32)(unsafe.Add(a, uint32(d+136)))
	if F == 0 {
		goto z
	}
	if j < -1 {
		goto f
	}
	if 0&base.B2i32(j == -1) != 0 {
		goto f
	}
	if j == -1 {
		goto A
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(F+j<<1))))
	if bB != 0 {
		goto f
	}
	n = j
	G = 8
j:
	if n <= 1023 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	ar = G | -32
C:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = F
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n + 1
k:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bF
	bG = Fn26722(m, s, f)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	bI = Fn26714(m, f)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
e:
	m.G0 = d + 144
x:
	bK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bK <= 0 {
		g = g + 1
		goto q
	}
b:
	m.G0 = e + 112
	return
a:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(l2)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, l2, e+16, l4)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = az
	b = e + 40
	h = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	t = *(*int32)(unsafe.Add(a, uint32(e+108)))
	if t == 0 {
		goto D
	}
	if h < -1 {
		goto g
	}
	if 0&base.B2i32(h == -1) != 0 {
		goto g
	}
	if h == -1 {
		goto E
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(t+h<<1))))
	if aD != 0 {
		goto g
	}
	k = h
	u = 8
l:
	if k <= 1023 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	Q = u | -32
G:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
m:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aH
	R = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if S < R {
		goto H
	}
	v = S >> 5
I:
	T = v & (v >> 31)
	U = Fn26742(m, b, 23905088, R, 12, T, v-T)
	a = m.M
	if 0 <= U {
		goto J
	}
K:
	aN = Fn26714(m, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	goto b
D:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aC)
	goto m
E:
	if h != -1 {
		k = h
		u = 8
		goto l
	}
	aF = Fn26959(m, t)
	a = m.M
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	k = aF
	u = aG
	goto l
g:
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto m
F:
	Q = u&31 | k<<5
	goto G
H:
	v = aI
	goto I
J:
	w = U + 12
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if V < 0 {
		goto L
	}
	x = V >> 5
M:
	if w < x {
		goto N
	}
	H = x
O:
	W = Fn26743(m, b, 47, H, x-H)
	a = m.M
	if W < 0 {
		goto P
	}
	Z = W
Q:
	aL = Fn26737(m, b, w, Z-w, l0+260, 25)
	a = m.M
	aM = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(aM)
	goto K
L:
	x = aJ
	goto M
N:
	H = w
	goto O
P:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	X = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if X < 0 {
		goto R
	}
	Y = X >> 5
S:
	Z = Y
	goto Q
R:
	Y = aK
	goto S
r:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+20))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(aa+g<<1))))
	if !(J < ab) {
		aV = *(*int32)(unsafe.Add(a, uint32(p)+12))
		q = p
		z = aV + J - ab
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	z = aU + J
	goto c
s:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	q = y
	z = aX + K
	goto c
t:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(ac+g<<1))))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+32))
	if ad <= L {
		goto T
	}
	ae = L
U:
	af = ae | 1610612736
	goto u
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ae = aZ + (L - ad)
	goto U
v:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if a3 == 0 {
		s = l0 + 4
		goto d
	}
	goto w
y:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+260)))
	if bd != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(l2)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+20))
	bg = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+8, l4)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = bg
	c = d + 72
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bi)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24309316
	A = *(*int32)(unsafe.Add(a, uint32(d+140)))
	if A == 0 {
		goto V
	}
	if i < -1 {
		goto h
	}
	if 0&base.B2i32(i == -1) != 0 {
		goto h
	}
	if i == -1 {
		goto W
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(A+i<<1))))
	if bk != 0 {
		goto h
	}
	l = i
	B = 8
n:
	if l <= 1023 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	ag = B | -32
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ag)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 1
o:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+140))
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	ah = 0
	bp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if ai < ah {
		goto Z
	}
	C = ai >> 5
aa:
	aj = C & (C >> 31)
	ak = Fn26742(m, c, 23905088, ah, 12, aj, C-aj)
	a = m.M
	if 0 <= ak {
		goto ab
	}
ac:
	bu = Fn26714(m, c)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	goto e
V:
	bj = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bj)
	goto o
W:
	if i != -1 {
		l = i
		B = 8
		goto n
	}
	bm = Fn26959(m, A)
	a = m.M
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	l = bm
	B = bn
	goto n
h:
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto o
X:
	ag = B&31 | l<<5
	goto Y
Z:
	C = bp
	goto aa
ab:
	D = ak + 12
	bq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if al < 0 {
		goto ad
	}
	E = al >> 5
ae:
	if D < E {
		goto af
	}
	O = E
ag:
	am = Fn26743(m, c, 47, O, E-O)
	a = m.M
	if am < 0 {
		goto ah
	}
	ap = am
ai:
	bs = Fn26737(m, c, D, ap-D, l0+260, 25)
	a = m.M
	bt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+284)) = uint8(bt)
	goto ac
ad:
	E = bq
	goto ae
af:
	O = D
	goto ag
ah:
	br = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if an < 0 {
		goto aj
	}
	ao = an >> 5
ak:
	ap = ao
	goto ai
aj:
	ao = br
	goto ak
z:
	bA = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bA)
	goto k
A:
	if j != -1 {
		n = j
		G = 8
		goto j
	}
	bD = Fn26959(m, F)
	a = m.M
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	n = bD
	G = bE
	goto j
f:
	bC = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(bC)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	goto k
B:
	ar = G&31 | n<<5
	goto C
}
func Fn24821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, k, e, G, l, d, H, n, I, J, o int32
	var K, h, p, L, i, N, f, q, O, P, Q, R, g, S, T, U int32
	var V, r, W, s, t, X, Y, Z, aa, u, ab, v, j, ac, ad, c int32
	var ae, af, ag, w, ah, ai, aj, ak, al, am, x, an, y, z, ao, ap int32
	var aq, ar, as int32
	var A int64
	_ = ao
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	C = *(*int32)(unsafe.Add(a, _consts[93]))
	if C == 2 {
		goto b
	}
	D = Fn26563(m, 25707360)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto b
	}
	Fn24990(m, 15, 16958)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	e = Fn24775(m, 1, k, k, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l <= 0 {
		goto g
	}
	t = l
h:
	if e == 0 {
		u = t
		goto i
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32))(m, e)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = aa
i:
	*(*int32)(unsafe.Add(a, _consts[94])) = u
	Fn26564(m, 25707360)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Fn26696(m, l2)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad <= 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
l:
	m.G0 = b + 16
	return l2
b:
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	if v <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	goto d
a:
	return 0
g:
	d = Fn25472(m, 32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if d == 0 {
		s = 7
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
		*(*int32)(unsafe.Add(a, _consts[95])) = 0
		t = s
		goto h
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d))) = 23941868
	*(*int32)(unsafe.Add(a, _consts[95])) = d
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+28))
	o = m.T0[J].(func(*base.Module, int32, int32) int32)(m, e, b+12)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if o == 0 {
		goto c
	}
	h = o
m:
	p = Fn24781(m, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	q = Fn25388(m, h, f+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if q == 0 {
		g = i
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < P {
		g = i
		goto e
	}
	Q = Fn25399(m, q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	g = Q
e:
	m.G0 = f + 16
	if p == 0 {
		goto f
	}
	if g == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn24884(m, S, g, p, b+12)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
f:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+28))
	r = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, b+12)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if r != 0 {
		h = r
		goto m
	}
	goto c
n:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if al&1 != 0 {
		goto o
	}
p:
	x = 0
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if y < x {
		goto q
	}
	z = y >> 5
r:
	ao = Fn26711(m, l2, x, z, ak, 0, -1)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	m.T0[ar].(func(*base.Module, int32))(m, c)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = j + w
	goto l
j:
	c = Fn25472(m, 12)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if c != 0 {
		goto s
	}
t:
	af = *(*int32)(unsafe.Add(a, _consts[95]))
	Fn24887(m, af, l0, j, c, b+12)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 < w {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	m.T0[ai].(func(*base.Module, int32))(m, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto k
s:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 23941208
	goto t
o:
	am = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(am)
	goto p
q:
	z = an
	goto r
}
func Fn26600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, l, b, d, P, n, e, Q, r, i, s, t, o, R, j, k int32
	var u, f, c, S, T, U, p, V, W, X, Y, v, w, g, x, y int32
	var Z, z, q, A, B, C, D, E, F, aa, G, H, ab, ac, ad, ae int32
	var I, J, af, K, ag, L, ah, N, ai, O, aj int32
	_ = R
	h = 0
	if h < l1 {
		goto f
	}
	l = h
g:
	if 1114111 <= l {
		goto h
	}
	b = l
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if P <= b {
		goto j
	}
	c = h
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if S|T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if U&1 != 0 {
		goto a
	}
	p = d + c<<2
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if V-1 == b {
		goto l
	}
	if c <= 0 {
		goto e
	}
	H = p - 4
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if b != ab {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b + 1
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if O == 0 {
		goto a
	}
	Fn25474(m, O)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	return l0
f:
	l = l1
	goto g
h:
	b = 1114111
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = n - 1
	if n < 2 {
		f = e
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+n<<2-8)))
	if Q <= b {
		f = e
		goto d
	}
	r = int32(uint32(e) >> 1)
	if r == 0 {
		f = e
		goto d
	}
	i = r
	s = e
	t = h
m:
	o = *(*int32)(unsafe.Add(a, uint32(d+i<<2)))
	R = base.B2i32(b < o)
	if b < o {
		goto n
	}
	j = i
o:
	if b < o {
		goto p
	}
	k = s
q:
	u = int32(uint32(j+k) >> 1)
	if j != u {
		i = u
		s = k
		t = j
		goto m
	}
	f = k
d:
	if f&1 != 0 {
		goto a
	}
	c = f
	goto k
n:
	j = t
	goto o
p:
	k = i
	goto q
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	if 1114111 <= l1 {
		goto r
	}
	g = d
s:
	if c <= 0 {
		goto b
	}
	x = g + c<<2
	y = x - 4
	Z = *(*int32)(unsafe.Add(a, uint32(y)))
	if b != Z {
		goto b
	}
	z = x + 4
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(z) < uint32(g+q<<2) {
		goto t
	}
	G = q
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G - 2
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = Fn26598(m, l0, W+1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto c
	}
	if X == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(w+v<<2))) = 1114112
	g = w
	goto s
c:
	return 0
t:
	A = 2
	B = c<<(uint(A)%32) + g
	C = B + 8
	D = q<<(uint(A)%32) + g
	if uint32(D) < uint32(C) {
		goto v
	}
	E = D
w:
	F = (E-B-5)&-4 + 4
	if F != 0 {
		goto x
	}
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = aa
	goto u
v:
	E = C
	goto w
x:
	base.MemoryCopy(m, y, z, F)
	goto y
e:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = Fn26598(m, l0, ac+2)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto c
	}
	if ad == 0 {
		goto a
	}
	I = 2
	J = c << (uint(I) % 32)
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = (af - c) << (uint(I) % 32)
	if K != 0 {
		goto z
	}
A:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = ah + J
	*(*int32)(unsafe.Add(a, uint32(N))) = b
	*(*int32)(unsafe.Add(a, uint32(N+4))) = b + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ai + 2
	goto b
z:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	L = ag + J
	base.MemoryCopy(m, L+8, L, K)
	goto A
}
func Fn26961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, l, t, E, e, u, n, v, b, o, g, w, x, p, h, F int32
	var y, q, z, G, i, A, B, c, j, H, k, C, I, r, D, d int32
	var J, K, f int32
	s = 0
	if l2 == s {
		goto e
	}
	if l3 < -1 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	if l1 < -1 {
		goto h
	}
	if l3 < 0 {
		goto i
	}
	e = l3
j:
	if e == 0 {
		goto k
	}
	u = 1
	n = e << (uint(u) % 32)
	v = n - 2
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l2+v))))
	o = e - u
	if o != 0 {
		goto c
	}
	if b&-2048 == 55296 {
		goto c
	}
	if l1 < 0 {
		goto l
	}
	if l1 == 0 {
		goto m
	}
	h = l1 << 1
n:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0-2+h))))
	if F == b {
		goto o
	}
	y = h - 2
	if y != 0 {
		h = y
		goto n
	}
	return 0
e:
	return l0
f:
	return l0
g:
	return 0
h:
	return 0
i:
	l = s
p:
	t = l + 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(l2+l))))
	if E != 0 {
		l = t
		goto p
	}
	e = (t - 2) >> 1
	goto j
k:
	return l0
a:
	return f
o:
	f = l0 + h - 2
	goto a
c:
	if l1 < 0 {
		goto q
	}
	i = l1
r:
	if i < e {
		goto s
	}
	if i == o {
		goto t
	}
	A = 1
	B = l0 + i<<(uint(A)%32)
	c = B
u:
	j = c - 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if H != b {
		goto b
	}
	if v != 0 {
		goto v
	}
	D = b
	d = j
w:
	if l0 == d {
		goto d
	}
	if D&64512 != 56320 {
		goto d
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d-2))))
	if J&64512 == 55296 {
		goto b
	}
d:
	if c == B {
		f = d
		goto a
	}
	if b&64512 != 55296 {
		f = d
		goto a
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if K&64512 != 56320 {
		f = d
		goto a
	}
b:
	if j != l0+o<<(uint(A)%32) {
		c = j
		goto u
	}
	return 0
l:
	g = l0
	w = 0
x:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if x == b {
		goto y
	}
	p = w
z:
	if x != 0 {
		g = g + 2
		w = p
		goto x
	}
	f = p
	goto a
y:
	p = g
	goto z
m:
	return 0
q:
	q = 0
A:
	z = q + 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l0+q))))
	if G != 0 {
		q = z
		goto A
	}
	i = (z - 2) >> 1
	goto r
s:
	return 0
t:
	return 0
v:
	k = 0
B:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+k-4))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(k+(l2+n-4)))))
	if C != I {
		goto b
	}
	r = k - 2
	if 2-n != r {
		k = r
		goto B
	}
	D = C
	d = c + r - 2
	goto w
}
func Fn27447(m *base.Module, l0 int32) {
	a := m.M
	var b, r, h, k, s, T, c, t, u, U, V, v, w, x, W, X int32
	var Y, l, y, z, d, A, i, n, B, Z, e, C, D, aa, ab, E int32
	var F, G, ac, ad, ae, o, H, I, f, J, j, p, K, af, g, L int32
	var N, ag, ah, O, P, Q, ai, aj, ak, q, R, S int32
	b = 128
	r = 1
	for {
		h = 0
		k = r
		for {
			s = 1
			T = int32(*(*int16)(unsafe.Add(a, uint32(k<<(uint(s)%32))+uint32(_consts[96]))))
			c = l0 + h<<(uint(s)%32)
			t = h
			for {
				u = c + b<<1
				U = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				V = int32(*(*int16)(unsafe.Add(a, uint32(u))))
				v = V * T
				w = 16
				x = int32(uint32(v*-218038272>>(uint(w)%32)*-3329+v) >> (uint(w) % 32))
				W = U - x
				*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(W)
				X = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				Y = X + x
				*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Y)
				l = t + 1
				if uint32(l) < uint32(b+h) {
					c = c + 2
					t = l
					continue
				}
				break
				break
			}
			y = k + 1
			z = b + l
			if uint32(z) < 256 {
				h = z
				k = y
				continue
			}
			break
			break
		}
		if 3 < uint32(b) {
			b = int32(uint32(b) >> 1)
			r = y
			continue
		}
		break
		break
	}
	d = 128
	A = 1
	for {
		i = 0
		n = A
		for {
			B = 1
			Z = int32(*(*int16)(unsafe.Add(a, uint32(n<<(uint(B)%32))+uint32(_consts[96]))))
			e = l0 + 512 + i<<(uint(B)%32)
			C = i
			for {
				D = e + d<<1
				aa = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
				ab = int32(*(*int16)(unsafe.Add(a, uint32(D))))
				E = ab * Z
				F = 16
				G = int32(uint32(E*-218038272>>(uint(F)%32)*-3329+E) >> (uint(F) % 32))
				ac = aa - G
				*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(ac)
				ad = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
				ae = ad + G
				*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ae)
				o = C + 1
				if uint32(o) < uint32(d+i) {
					e = e + 2
					C = o
					continue
				}
				break
				break
			}
			H = n + 1
			I = d + o
			if uint32(I) < 256 {
				i = I
				n = H
				continue
			}
			break
			break
		}
		if 3 < uint32(d) {
			d = int32(uint32(d) >> 1)
			A = H
			continue
		}
		break
		break
	}
	f = 128
	J = 1
	for {
		j = 0
		p = J
		for {
			K = 1
			af = int32(*(*int16)(unsafe.Add(a, uint32(p<<(uint(K)%32))+uint32(_consts[96]))))
			g = l0 + 1024 + j<<(uint(K)%32)
			L = j
			for {
				N = g + f<<1
				ag = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
				ah = int32(*(*int16)(unsafe.Add(a, uint32(N))))
				O = ah * af
				P = 16
				Q = int32(uint32(O*-218038272>>(uint(P)%32)*-3329+O) >> (uint(P) % 32))
				ai = ag - Q
				*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(ai)
				aj = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
				ak = aj + Q
				*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ak)
				q = L + 1
				if uint32(q) < uint32(f+j) {
					g = g + 2
					L = q
					continue
				}
				break
				break
			}
			R = p + 1
			S = f + q
			if uint32(S) < 256 {
				j = S
				p = R
				continue
			}
			break
			break
		}
		if 3 < uint32(f) {
			f = int32(uint32(f) >> 1)
			J = R
			continue
		}
		break
		break
	}
	return
}
func Fn27653(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, l, f, K, L, d, u, v, w, n, x, y, k, o, N int32
	var z, p, c, O, P, Q, A, b, g, B, C, D, E, h, e, R int32
	var q, F, i, G, S, T, H, U, I, j int32
	var V, W, X, r, J int64
	if l0 == 0 {
		goto d
	}
	if l1 == 0 {
		goto d
	}
	if 0 <= l2 {
		goto g
	}
d:
	if l4 != 0 {
		goto h
	}
i:
	return 0
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto j
	}
	d = s
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 0 {
		goto l
	}
	v = u
	w = 5381
	n = l1 + 1
m:
	x = w*33 + v&255
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != 0 {
		v = y
		w = x
		n = n + 1
		goto m
	}
	k = x
n:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = base.I32_rem_u_s(k, d)
	z = o + N<<2
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	if p != 0 {
		goto o
	}
p:
	b = Fn28044(m, 32)
	a = m.M
	if b == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	r = X + 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	if d < 0 {
		j = b
		goto a
	}
	if base.F64_le(base.F64_convert_i64_u(r), base.F64_mul(base.F64_convert_i32_u(d), float64(0.75))) != 0 {
		j = b
		goto a
	}
	g = d << 1
	B = 4
	C = 0
	if g == C {
		h = C
		goto e
	}
	J = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(B)
	D = base.I32_wrap_i64(J)
	if uint32(g|B) < 65536 {
		h = D
		goto e
	}
	if base.I32_wrap_i64(int64(uint64(J)>>32)) != 0 {
		goto r
	}
	E = D
s:
	h = E
e:
	e = Fn28044(m, h)
	a = m.M
	if e == 0 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e-4))))
	if R&3 == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), h)
b:
	if e == 0 {
		goto t
	}
	if r != 0 {
		goto u
	}
v:
	Fn28045(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	j = b
a:
	if l3&8 != 0 {
		goto w
	}
x:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = l2
	return 1
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 18
	goto i
t:
	if l4 != 0 {
		goto y
	}
z:
	return 0
A:
	if l4 != 0 {
		goto B
	}
C:
	return 0
j:
	t = 256
	l = base.I32_wrap_i64(base.I64_extend_i32_u(t) * base.I64_extend_i32_u(int32(4)))
	f = Fn28044(m, l)
	a = m.M
	if f == 0 {
		goto c
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f-4))))
	if K&3 == 0 {
		goto c
	}
	if l == 0 {
		goto c
	}
	base.MemoryFill(m, f, int32(0), l)
c:
	if f == 0 {
		goto A
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn28045(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 256
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	d = t
	goto k
l:
	k = 5381
	goto n
o:
	c = p
D:
	O = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if O != k {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = Fn28015(m, l1, P)
	a = m.M
	if Q != 0 {
		goto f
	}
	if l3&8 != 0 {
		goto E
	}
F:
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if W == -1 {
		j = c
		goto a
	}
G:
	if l4 != 0 {
		goto H
	}
I:
	return 0
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if A != 0 {
		c = A
		goto D
	}
	goto p
E:
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if V != -1 {
		goto G
	}
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 10
	goto I
q:
	if l4 != 0 {
		goto J
	}
K:
	return 0
J:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto K
r:
	E = -1
	goto s
u:
	q = 0
L:
	F = *(*int32)(unsafe.Add(a, uint32(o+q<<2)))
	if F != 0 {
		goto M
	}
N:
	I = q + 1
	if I != d {
		q = I
		goto L
	}
	goto v
M:
	i = F
O:
	G = *(*int32)(unsafe.Add(a, uint32(i)+24))
	S = *(*int32)(unsafe.Add(a, uint32(i)+28))
	T = base.I32_rem_u_s(S, g)
	H = e + T<<2
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	if G != 0 {
		i = G
		goto O
	}
	goto N
w:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = l2
	goto x
B:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto C
y:
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 14
	goto z
}
