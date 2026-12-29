//go:build !arm64 && !amd64

package p163

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p162"
	"math"
	"unsafe"
)

func Fn144(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var u, W, c, X, Y, g, v, d, w, x, Z, aa, l, n, b, ab int32
	var o, y, z, ac, ad, ae, af, ag, ah, p int32
	var e, h, i, j, A, k, B, C, D float64
	var E, q, r, F, G, H, I, J, s, K, L, N, f, ai, aj, O int64
	var ak, t, al, am, P, Q, R, S, T, U, V, an int64
	u = 0
	W = m.G0
	c = W - 32
	m.G0 = c
	e = base.F64_trunc(l1)
	if base.F64_ne(e, e) != 0 {
		goto b
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) == 0 {
		goto f
	}
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = 9223372034707292160
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = l1
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn9541(m, X, 1, 8682455, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	p = u
c:
	m.G0 = c + 32
	return p
f:
	g = base.I32_trunc_sat_f64_s(e)
	h = base.F64_mul(base.F64_copysign(base.F64_sub(l1, e), l1), float64(1e+06))
	E = base.I64_reinterpret_f64(h)
	v = base.I32_wrap_i64(int64(uint64(E)>>52)) & 2047
	if uint32(v) <= 1074 {
		goto g
	}
	C = h
h:
	D = C
i:
	d = base.I32_trunc_sat_f64_s(D)
	w = d >> 31
	if d^w-w == 1000000 {
		goto j
	}
	if 0 <= d {
		l = d
		n = g
		goto d
	}
	if g == -2147483648 {
		goto k
	}
	l = d + 1000000
	n = g - 1
d:
	b = Fn324(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	q = base.I64_extend_i32_s(n)
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	r = 86400
	F = base.I64_div_s(q, r)
	G = q - F*r
	H = G >> 63
	I = H&r + G
	y = base.I32_wrap_i64(I)
	z = 60
	ac = base.I32_rem_u_s(y, z)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ac)
	ad = base.I32_div_u_s(y, int32(3600))
	J = base.I64_extend_i32_u(ad)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	ae = base.I32_div_s(base.I32_wrap_i64(J*4294963696+I), z)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(ae)
	s = F + H
	K = s + 719468
	if s < -719468 {
		goto l
	}
	L = K
m:
	N = base.I64_div_s(L, int64(146097))
	f = N*-146097 + K
	ai = base.I64_div_u_s(f, int64(36524))
	aj = base.I64_div_u_s(f, int64(146096))
	O = 1460
	ak = base.I64_div_u_s(f, O)
	t = f + ai - (aj + ak)
	al = base.I64_div_u_s(t, O)
	am = base.I64_div_u_s(t, int64(36500))
	P = base.I64_div_u_s(t, int64(365))
	Q = f - al + am + P*-365
	R = Q*5 + 2
	if uint64(R) < 1530 {
		goto n
	}
	S = -9
o:
	T = 153
	U = base.I64_div_u_s(R, T)
	V = S + U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	an = base.I64_div_u_s(U*T+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q - an + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(base.B2i32(V < 3)) + (P + N*400)
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn343(m, af, 0)
	a = m.M
	ag = m.ExcPending
	if ag == 0 {
		ah = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(ah)+48)) = base.I64_extend_i32_s(l)
		p = 1
		goto c
	}
a:
	return 0
g:
	if uint32(v) <= 1021 {
		goto p
	}
	i = base.F64_abs(h)
	j = base.F64_sub(base.F64_add(base.F64_add(i, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), i)
	if base.F64_gt(j, float64(0.5)) != 0 {
		goto q
	}
	A = base.F64_add(i, j)
	if base.F64_le(j, float64(-0.5)) == 0 {
		k = A
		goto e
	}
	k = base.F64_add(A, float64(1))
e:
	if E < 0 {
		goto r
	}
	B = k
s:
	C = B
	goto h
p:
	D = base.F64_mul(h, float64(0))
	goto i
q:
	k = base.F64_add(base.F64_add(i, j), float64(-1))
	goto e
r:
	B = base.F64_neg(k)
	goto s
j:
	if d <= 0 {
		goto t
	}
	x = 1
u:
	l = 0
	n = x + g
	goto d
t:
	x = -1
	goto u
k:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 9223372034707292160
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l1
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn9541(m, Z, 1, 8682455, c+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	p = u
	goto c
l:
	L = s + 573372
	goto m
n:
	S = 3
	goto o
}
func Fn236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, c, q, r, s, t, u, e, v, w, x int32
	var f, y, d, z, A, g, B, C, D, h, E, F, i, G, H, j int32
	var I int32
	var J float32
	_ = G
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto b
	}
	o = Fn11261(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	c = 9367472
c:
	q = Fn11261(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn9579(m, b+16, 8446060, 3, base.B2i32(s != 0))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	J = *(*float32)(unsafe.Add(a, uint32(c+8)))
	Fn9577(m, b+16, 8480856, 6, base.I32_trunc_sat_f32_s(J))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e != 0 {
		goto d
	}
	Fn9578(m, b+16, 8893966, 11)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Fn28022(m, f)
	a = m.M
	d = Fn11258(m, x, f, y)
	a = m.M
	if d == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = h
g:
	G = Fn11308(m, i, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	j = c + 16
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I != 0 {
		c = j
		goto c
	}
h:
	m.G0 = b + 32
	return
b:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto h
	}
a:
	return
d:
	Fn9582(m, b+16, 8893966, 11, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
f:
	z = Fn11261(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	B = Fn28022(m, g)
	a = m.M
	Fn9584(m, l1, g, B, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	i = D
	goto g
}
func Fn432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, f, t, g, u, h, i, v, j, k, l, n, w, x, o int32
	var y, p, z, A, d, B, C, D, E, q, F, e, G, H, I, J int32
	var c, K, L, N, O, P, Q, r, R, S, T, U, V int32
	_, _, _, _ = D, I, L, P
	s = m.G0
	b = s - 16
	m.G0 = b
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto c
	}
	i = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 7 {
		goto d
	}
	j = i
	k = 9
	l = 6
	n = 1
e:
	Fn9530(m, k, n, 0, l, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = x - 8
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if y != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	d = Fn11258(m, A, 8699284, 3)
	a = m.M
	if d != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn9987(m, C, 8998132, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = 0
		j = h
		k = f
		l = 0
		n = h
		goto e
	}
a:
	return
f:
	p = 0
	Fn11878(m, p, 8666462, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = Fn14356(m, q+16, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	c = Fn13675(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn14297(m, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = b + 12
	if r != 0 {
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9658(m, S, T, 8894451, 2, c+588, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if B == 6 {
		goto i
	}
	goto h
j:
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn9987(m, H, 8666061, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
k:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn9987(m, O, 8666061, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)+584))
	*(*int32)(unsafe.Add(a, uint32(r))) = R
	goto m
}
func Fn461(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, o, F, d, G, c, p, j, b, e, H, q, I, k, l, r int32
	var s, t, f, u, g, v, J, h, n, K, w, L, x, N, O, y int32
	var z, P, A, Q, R, S, B, T, U, C, V, i, W, X, Y, Z int32
	var D, aa int32
	_ = X
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto f
	}
	c = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 8 {
		goto g
	}
	y = p
h:
	if y&255 != 6 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	C = Fn521(m, 0, U, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	i = C
c:
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	X = Fn9574(m, l1, W)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(Z-8))) = i
	return
f:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
b:
	D = 0
	Fn8929(m, D, 2, 8898850, D)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	if b == 0 {
		h = j
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if e == b {
		h = j
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H&1 != 0 {
		goto j
	}
	t = e
k:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto d
	}
	if f != 0 {
		t = f
		goto k
	}
	g = u
d:
	v = g
l:
	if v == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	h = J
e:
	n = Fn521(m, h, 0, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	if h == 0 {
		i = n
		goto c
	}
	w = Fn17096(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w != 0 {
		i = w
		goto c
	}
	x = 0
	Fn8929(m, x, 2, 8910266, x)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	y = O
	goto h
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	k = I
	l = q - 1
o:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto o
	}
	g = s
	goto d
n:
	v = 0
	goto l
i:
	z = Fn9547(m, c, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto p
	}
	B = Fn521(m, 0, z, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if B != 0 {
		i = B
		goto c
	}
	goto b
p:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if A == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9530(m, 5, 1, R+16, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
q:
	Fn9530(m, 9, 1, 0, 34, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
}
func Fn585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, n, e, o, v, p, h, i, w, q, x, y, c, d, z int32
	var r, s, f, t, A, g, B, C, j, D, E, k, F, G, l, H int32
	var I int32
	u = m.G0
	b = u - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	if n < 0 {
		goto d
	}
	p = n
e:
	h = Fn15875(m, l0+152, p)
	a = m.M
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if w == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	q = b + 44
	if q != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 265
	y = *(*int32)(unsafe.Add(a, uint32(h)+88))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = Fn9490(m, c&-8+24)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	r = d + 16
	if c != 0 {
		goto h
	}
i:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	f = *(*int32)(unsafe.Add(a, uint32(i)+96))
	t = *(*int32)(unsafe.Add(a, uint32(f)+44))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if A&4 == s {
		k = t
		goto c
	}
	g = Fn9474(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+44))
	base.MemoryCopy(m, g, C, int32(156))
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if D&64 != 0 {
		k = g
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	k = g
c:
	F = *(*int32)(unsafe.Add(a, uint32(f)+56))
	G = *(*int32)(unsafe.Add(a, uint32(f)+52))
	l = 0
	Fn10039(m, k, F, G, l, 2, b, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn11805(m, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	e = 0
	o = Fn15873(m, 1, e, e, e, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, _consts[4])) = o
		p = o
		goto e
	}
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	goto g
h:
	base.MemoryCopy(m, r, l1+588, c)
	goto i
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, u, f, A, l, v, w, x, c, n, o, p, B, C, j, q int32
	var y, k, r, e, d, s, z, g, h, i, t int32
	_ = B
	b = 0
	u = 65535
	*(*int32)(unsafe.Add(a, uint32(l4))) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 < b {
		goto c
	}
	if uint32(l1) <= uint32(f) {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch A - 43 {
	case 0:
		goto g
	default:
		c = f
		n = u
		o = b
		p = b
	case 2:
		goto h
	}
d:
	B = base.B2i32(uint32(l1) <= uint32(c))
	if uint32(l1) <= uint32(c) {
		t = b
		goto e
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 9 < uint32((C-48)&255) {
		t = b
		goto e
	}
	if uint32(l1) <= uint32(c) {
		e = c
		d = b
		goto b
	}
	j = c
	q = b
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if 9 < uint32((y-48)&255) {
		e = j
		d = q
		goto b
	}
	k = q*10 + y - 48
	if uint32(k) <= uint32(n) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 161
	g = j + 1
	h = k
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	t = i
e:
	return t
f:
	c = w
	n = u
	o = x
	p = b
	goto d
c:
	w = f
	x = 0
	goto f
h:
	v = 1
	w = f + v
	x = v
	goto f
g:
	l = 1
	c = f + l
	n = 65535 - l2
	o = l
	p = l
	goto d
b:
	s = 1
	if o == 0 {
		g = e
		h = d
		i = s
		goto a
	}
	if d == 0 {
		goto k
	}
	if p != 0 {
		goto l
	}
	if l2 < d {
		goto m
	}
	g = e
	h = l2 - d + 1
	i = s
	goto a
j:
	r = j + 1
	if uint32(l1) <= uint32(r) {
		e = r
		d = k
		goto b
	}
	j = r
	q = k
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 126
	z = 0
	g = e
	h = z
	i = z
	goto a
l:
	g = e
	h = l2 + d
	i = s
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 115
	g = e
	h = d
	i = 0
	goto a
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, b, c, k, l, f, n, d, o, g, p, q, r, e, s, h int32
	var i, t, u, v int32
	j = m.G0
	b = j - 48
	m.G0 = b
	if l1 == 2 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l4)+120))
	if q != 0 {
		goto e
	}
f:
	m.G0 = b + 48
	return 0
c:
	c = *(*int32)(unsafe.Add(a, uint32(l4)+188))
	if c == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if k&64 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = l - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = Fn9490(m, l3&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if l3 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l4)+188)) = d
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+g))) = uint8(p)
	goto d
a:
	return 0
g:
	base.MemoryCopy(m, g, l2, l3)
	goto h
e:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+504))
	*(*int32)(unsafe.Add(a, uint32(l4)+504)) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = l4 + 504
	e = Fn9490(m, l3&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if l3 != 0 {
		goto i
	}
j:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(h+l3))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn1041(m, l4, l4+120, i, 3, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11805(m, b)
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
	goto f
i:
	base.MemoryCopy(m, h, l2, l3)
	goto j
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	K = Fn9565(m, J, 8533332, b+16)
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
	c = 9357320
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
	C = 9909848
u:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+9)))
	Fn1206(m, 1, U)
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
	Fn11878(m, 0, 9036108, b)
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
	G = Fn12707(m, c, h)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	H = Fn12708(m, c, h, l-h)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn12540(m, j, G)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12543(m, j, ab)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	Fn12543(m, j, H)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[ae].(func(*base.Module, int32))(m, G)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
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
	F = 9909848
x:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	Fn1206(m, 1, W)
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
	var i, I, b, j, k, J, d, K, L, l, n, N, o, e, O, P int32
	var p, q, Q, r, s, f, t, u, R, S, T, U, c, v, w, g int32
	var V, h, x, y, z, A, W, X, B, Y, Z, aa, C, D, E, F int32
	var G, H, ab int32
	i = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j-3) <= 4294967293 {
		goto f
	}
	d = l0 + 48
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if K == 6 {
		goto g
	}
	l = 1
	n = Fn9547(m, d, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if n == 0 {
		C = d
		D = l
		goto c
	}
	o = n
h:
	if j == 1 {
		goto i
	}
	e = l0 - -64
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if O == 6 {
		goto j
	}
	p = 2
	q = Fn9547(m, e, p)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == 0 {
		C = e
		D = p
		goto c
	}
	r = q
k:
	s = r + 16
l:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = f - 16
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	c = o + 16
	if c == 0 {
		goto n
	}
	v = 1
	w = 0
	g = Fn12324(m, c, -1, w)
	a = m.M
	if g == w {
		h = v
		goto d
	}
	if c == g {
		h = v
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = base.B2i32(V&255 != 0)
d:
	x = h
o:
	if x != 0 {
		goto p
	}
	B = Fn12496(m, U, 0, c, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if B == 0 {
		goto q
	}
	Fn1511(m, B, l1, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9530(m, E, G, 0, H, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
f:
	k = 1
	Fn9529(m, k, 2)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		E = k
		F = i
		G = i
		H = 0
		goto e
	}
a:
	return
c:
	E = 9
	F = C
	G = D
	H = 4
	goto e
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	o = L
	goto h
i:
	s = 0
	goto l
j:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	r = P
	goto k
m:
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	Fn11878(m, 0, 9036108, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
n:
	x = -1
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(f-12)))
	if y != 0 {
		goto r
	}
s:
	A = 9909848
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	Fn1206(m, 5, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
r:
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if z != 0 {
		A = z
		goto t
	}
	goto s
q:
	Fn1206(m, 11, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1138(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, d, g, h, t, u, v, i, j, w, x, y int32
	var e, k, l, f, c, z, A, n, B, C, o, D, E, F, G int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	r = Fn9565(m, q, 8580701, b+16)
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
	c = Fn28008(m, f, 93, l+1-f)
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
	o = Fn12503(m, i, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	Fn1511(m, o, l1, g)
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
	Fn11878(m, 0, 9036108, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
j:
	Fn1205(m, 5, 8654244, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
e:
	Fn1205(m, 9, 8504283, 1)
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
	Fn1206(m, 11, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, S, c, l, T, U, n, o, B, V, C, D, E, p, q, W int32
	var r, F, h, s, G, X, H, t, I, d, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, e, ap, f, u, aq int32
	var ar, v, w, J, as, K, L, N, x, y, at, z, O, i, A, P int32
	var au, Q, R, av, aw, b int32
	var j, k int64
	if l1 == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	g = 9156069
i:
	S = m.G0
	c = S - 32
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l != 0 {
		goto j
	}
k:
	U = Fn28014(m, l1, base.I32_extend8_s(l))
	a = m.M
	h = U
d:
	m.G0 = c + 32
	s = h - l1
	G = l1 + s
	X = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if X != 0 {
		goto l
	}
	Q = l1
	R = s
m:
	av = Fn12653(m, l0, R, Q)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	b = av
b:
	return b
g:
	return 0
h:
	g = 9300127
	goto i
n:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	n = g + 1
	o = l
o:
	B = c + int32(uint32(o)>>3)&28
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(V) | int64(C<<(uint(o)%32)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D != 0 {
		n = n + C
		o = D
		goto o
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E == 0 {
		h = l1
		goto d
	}
	p = l1
	q = E
p:
	W = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(q)>>3)&28)))
	if int32(uint32(W)>>(uint(q)%32))&1 != 0 {
		h = p
		goto d
	}
	r = p + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F != 0 {
		p = r
		q = F
		goto p
	}
	h = r
	goto d
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if T != 0 {
		goto n
	}
	goto k
l:
	H = l1
	t = G
	I = s
q:
	d = -1
	Y = Fn12653(m, l0, I, H)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y < 0 {
		b = d
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	switch aa - 9 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	case 4:
		goto t
	case 25:
		goto u
	case 29:
		goto v
	case 51:
		goto w
	case 53:
		goto x
	}
c:
	e = t + 1
	ap = m.G0
	f = ap - 32
	m.G0 = f
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u != 0 {
		goto y
	}
f:
	ar = Fn28014(m, e, base.I32_extend8_s(u))
	a = m.M
	i = ar
e:
	m.G0 = f + 32
	A = i - e
	P = A + e
	au = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if au != 0 {
		H = e
		t = P
		I = A
		goto q
	}
	Q = e
	R = A
	goto m
a:
	return 0
t:
	an = Fn12653(m, l0, 5, 9157135)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	if an < 0 {
		b = d
		goto b
	}
	goto c
s:
	al = Fn12653(m, l0, 5, 9157151)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if 0 <= al {
		goto c
	}
	b = d
	goto b
r:
	aj = Fn12653(m, l0, 4, 9157117)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if 0 <= aj {
		goto c
	}
	b = d
	goto b
u:
	ah = Fn12653(m, l0, 6, 9156974)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	if 0 <= ah {
		goto c
	}
	b = d
	goto b
x:
	af = Fn12653(m, l0, 4, 9156986)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if 0 <= af {
		goto c
	}
	b = d
	goto b
w:
	ad = Fn12653(m, l0, 4, 9156981)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if 0 <= ad {
		goto c
	}
	b = d
	goto b
v:
	ab = Fn12653(m, l0, 5, 9157038)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	if 0 <= ab {
		goto c
	}
	b = d
	goto b
z:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	v = g + 1
	w = u
A:
	J = f + int32(uint32(w)>>3)&28
	as = *(*int32)(unsafe.Add(a, uint32(J)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = int32(int64(as) | int64(K<<(uint(w)%32)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if L != 0 {
		v = v + K
		w = L
		goto A
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if N == 0 {
		i = e
		goto e
	}
	x = e
	y = N
B:
	at = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(y)>>3)&28)))
	if int32(uint32(at)>>(uint(y)%32))&1 != 0 {
		i = x
		goto e
	}
	z = x + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O != 0 {
		x = z
		y = O
		goto B
	}
	i = z
	goto e
y:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aq != 0 {
		goto z
	}
	goto f
	goto f
}
func Fn1756(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, u, c, v, g, w, h, x, y, z, n, f, A, B, C, o int32
	var p, b, e, i, D, E, j, F, G, q, H, I, J, k, r, s int32
	var t, K, L, d int32
	l = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if v&1 != 0 {
		d = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if w&1 != 0 {
		goto c
	}
	if g == 0 {
		d = l
		goto a
	}
	h = Fn28022(m, g)
	a = m.M
	if 1073741824 <= uint32(h) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = h<<2 | 1
	f = Fn9491(m, z, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p != 0 {
		goto f
	}
	t = f
g:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = L
a:
	m.G0 = c + 32
	return d
c:
	d = g
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn1749(m, l0, x, 8540154, c)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		d = 0
		goto a
	}
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = n
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn1749(m, l0, B, 8540154, c+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = 0
	goto a
f:
	b = f
	e = o
	i = p
h:
	if uint32((i-32)&255) <= 94 {
		goto i
	}
	D = 92
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = 48
	F = int32(uint32(E)>>6) | j
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = 7
	H = int32(uint32(G)>>3)&q | j
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = I&q | j
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(J)
	k = b + 4
j:
	r = e + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if s != 0 {
		b = k
		e = r
		i = s
		goto h
	}
	t = k
	goto g
i:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	k = b + 1
	goto j
}
func Fn2126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn2318(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 1052
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 1044
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 1048
	s = Fn9565(m, q, 9289008, b)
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if j != 0 {
		d = j
		goto c
	}
	k = Fn9271(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = k
	d = k
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+1044))
	c = Fn9269(m, B+16, 8992232, 8, 0, d)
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
	Fn9537(m, 1, 8435270, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
e:
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = Fn11511(m, i, 8435396, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto c
f:
	e = Fn9240(m, c, b+16, 1024)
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
	J = Fn9235(m, c, 3)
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
	f = Fn9240(m, c, b+16, 1024)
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
func Fn2467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, D, f, E, k, g, l, n, o, F, p, q, b, h, r int32
	var s, t, u, G, v, w, d, e, H, I, J, K, L, i, N, O int32
	var P, Q, x, y, z, A, B, C, R int32
	_, _, _ = H, K, P
	c = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2376(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(f) {
		goto g
	}
	k = 9165248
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
	H = 25538400
	I = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(J)
	K = 25538396
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, _consts[11])) = 0
	i = j - 56
	N = Fn2460(m, i, i, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, _consts[11])) = L
	*(*uint8)(unsafe.Add(a, _consts[10])) = uint8(I)
	return
a:
	return
e:
	Fn9530(m, C, B, 0, A, z)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
g:
	Fn9529(m, 0, 2)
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
	e = 9165248
	goto b
i:
	n = 1
	if l == n {
		b = c
		goto c
	}
	o = Fn9547(m, g, 1)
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
	u = Fn9547(m, h, t)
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
	P = Fn2460(m, i, j-52, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2472(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, z, b, d, A, B, q, r, C, e, c, D, s, t int32
	var u, f, E, g, h, i, j, F, G, v, w, x, H, I, k, l int32
	var J, K, y, L int32
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(o-3) <= 4294967293 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto g
	}
	q = 1
	r = Fn9547(m, d, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if r != 0 {
		e = r
		goto c
	}
	g = 9
	h = d
	i = q
	j = 4
d:
	Fn9530(m, g, i, 0, j, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	y = Fn2473(m, J, K, e+16, D, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if y != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
e:
	Fn2385(m, b-8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = b - 52
	l = c
	goto b
i:
	Fn2385(m, b-8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = c
	l = b - 52
	goto b
j:
	Fn2385(m, b-8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	v = b - 52
	if f != 0 {
		goto k
	}
	w = c
l:
	if f != 0 {
		goto m
	}
	x = v
n:
	k = x
	l = w
	goto b
f:
	p = 1
	Fn9529(m, p, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		g = p
		h = n
		i = n
		j = 0
		goto d
	}
a:
	return
c:
	c = b - 56
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == 1 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 3 {
		goto i
	}
	t = 2
	if s == t {
		goto e
	}
	u = l0 - -64
	f = Fn9550(m, u, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if f != 2 {
		goto j
	}
	g = 9
	h = u
	i = 2
	j = t
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	e = B
	goto c
k:
	w = v
	goto l
m:
	x = c
	goto n
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	return
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, t, b, f, g, u, v, w, h, i, x, y, z, c, j, A int32
	var k, l, B, C, D, n, E, o, F, p, q, d, G, H, r, I int32
	var J, K, L, N, s int32
	e = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2376(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if w == 8 {
		goto c
	}
	i = 0
d:
	x = Fn9566(m, v, i, 9067960, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	j = c - 16
	Fn2376(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if k == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	n = *(*int32)(unsafe.Add(a, uint32(D-8)))
	if n == 0 {
		goto f
	}
	p = 1
	q = k + f>>(uint(p)%32)
	d = c - 12
	if f&p != 0 {
		goto g
	}
	r = g
h:
	I = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, q, n, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[13])) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < L {
		goto i
	}
	if I != 0 {
		goto j
	}
	s = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s
b:
	m.G0 = b + 32
	return
a:
	return
c:
	i = l1 + 16
	goto d
e:
	l = 0
	Fn11878(m, l, 8622578, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if E == 8 {
		goto l
	}
	o = 2
m:
	Fn9541(m, 0, o, 8895051, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
l:
	o = 1
	goto m
g:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	H = *(*int32)(unsafe.Add(a, uint32(G+g)))
	r = H
	goto h
i:
	Fn2384(m, j, 8880535)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
j:
	s = 3
	goto k
}
func Fn2617(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, i, a, j, k, l, n, f, o, c, p, q, r, g, s, d int32
	var h, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	e = 0
	i = m.G0
	a = i - 80
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	j = 1
	*(*uint8)(unsafe.Add(b, uint32(a)+55)) = uint8(j)
	Fn2376(m, e)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a + 55
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a - -64
	f = 16
	*(*int32)(unsafe.Add(b, uint32(a+f))) = a + 68
	o = *(*int32)(unsafe.Add(b, _consts[12]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = o
	if n == 8 {
		goto c
	}
	c = 0
d:
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 48
	p = Fn9566(m, l, c, 9289249, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+48))
	g = *(*int32)(unsafe.Add(b, uint32(r)))
	Fn2376(m, g-16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(g-8)))
	if d == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+55)))
	if u == 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(b, uint32(a)+76))
	C = *(*int32)(unsafe.Add(b, uint32(a)+72))
	D = *(*int32)(unsafe.Add(b, uint32(a)+68))
	E = *(*int32)(unsafe.Add(b, uint32(a)+64))
	F = *(*int32)(unsafe.Add(b, uint32(a)+60))
	G = *(*int32)(unsafe.Add(b, uint32(a)+56))
	Fn22895(m, d, B, C, D, E, F, G)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = a + 80
	return
a:
	return
c:
	c = l0 + f
	goto d
e:
	h = 0
	Fn11878(m, h, 8622578, h)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(b, uint32(a)+76))
	w = *(*int32)(unsafe.Add(b, uint32(a)+72))
	x = *(*int32)(unsafe.Add(b, uint32(a)+68))
	y = *(*int32)(unsafe.Add(b, uint32(a)+64))
	z = *(*int32)(unsafe.Add(b, uint32(a)+60))
	Fn22894(m, d, v, w, x, y, z)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, b, q, r, K, d, s, L, N, e, t, f, O, g, P, Q int32
	var u, R, v, h, w, S, x, y, T, z, A, i, j, U, c, k int32
	var B, l, n, V, o, C, D, W, X, E, Y, F, p, G, H, I int32
	var Z int32
	_, _ = P, W
	J = Fn28022(m, l2)
	a = m.M
	b = Fn11258(m, l1, l2, J)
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
	L = Fn28015(m, l2, 8847876)
	a = m.M
	if L == 0 {
		goto a
	}
	N = Fn28015(m, l2, 8919626)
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
	P = Fn11745(m, l0, g, 0)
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
	W = Fn11745(m, l0, o, 0)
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
func Fn3283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, k, l, d, n, o, t, e, f, g, h, p, q, r, s, u int32
	var i, j, v, w, c int32
	b = l3
	if uint32(b) <= 127 {
		goto c
	}
	d = 255
	if b == 58853 {
		c = d
		goto a
	}
	if b == 8364 {
		goto d
	}
	if 65510 < uint32(b) {
		c = d
		goto a
	}
	if uint32(b) <= 40891 {
		goto e
	}
	if uint32(b) < 57344 {
		c = d
		goto a
	}
	if b == 65510 {
		c = d
		goto a
	}
	e = 25405872
	f = -114688
b:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f+(e+b<<1)))))
	if g == 65535 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(h+2) {
		c = 254
		goto a
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + p
	q = 65535
	r = 190
	s = base.I32_div_u_s(g&q, r)
	u = s - 127
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(u)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + p
	j = g - s*r
	if uint32(j&q) <= 62 {
		goto f
	}
	w = j + 65
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(w)
g:
	c = 2
a:
	return base.I32_extend8_s(c)
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + l
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b)
	return l
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + o
	t = 128
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(t)
	return o
e:
	if uint32(b-164) < 942 {
		goto h
	}
	if uint32(b) <= 7742 {
		c = d
		goto a
	}
	e = 25339568
	f = -15486
	goto b
h:
	e = 25337680
	f = -328
	goto b
f:
	v = j | 64
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(v)
	goto g
}
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, b, s, e, f, t, u, v, w, x, y, z, c, h int32
	var A, i, B, g, j, C, D, k, l, n, E, F, G, H, I, J int32
	var K, L, N, O, P, Q, R, S, o, d, T int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto f
	}
	if l0 == 0 {
		goto g
	}
	b = l0
h:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	switch s - 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	}
	R = Fn3146(m, b, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	o = R
o:
	d = o
b:
	T = m.G0
	m.G0 = T + 32
	return d
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b = r
	goto h
n:
	P = Fn3136(m, b, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
	goto b
m:
	N = Fn3139(m, b, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto b
l:
	K = Fn3133(m, b, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	goto b
k:
	I = Fn3152(m, b, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	goto b
j:
	G = Fn3154(m, b, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = G
	goto b
i:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 198 <= uint32(f) {
		goto p
	}
	if 7 < uint32(e) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(f<<5+e<<2)+uint32(_consts[14])))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
d:
	if c == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	h = Fn3147(m, c, l1, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if h != 0 {
		goto r
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if i != 0 {
		goto s
	}
e:
	l = 0
t:
	n = l
u:
	if n == 0 {
		o = c
		goto o
	}
	E = Fn3143(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto b
c:
	y = Fn3141(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto d
p:
	if e-2 != 0 {
		goto c
	}
	t = Fn3341(m, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		c = t
		goto d
	}
a:
	return 0
q:
	d = 0
	goto b
r:
	n = h
	goto u
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = i
v:
	j = Fn3124(m, B, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		l = 2
		goto t
	}
	Fn3142(m, c, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if k != 0 {
		g = k
		goto v
	}
	goto e
	goto e
}
func Fn3474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, t, i, u, J, e, v, w, x, K, L, f, N, O, P, y int32
	var z, j, Q, R, S, A, T, U, V, W, X, B, C, Y, Z, aa int32
	var g, d, ab, ac, ad, b, ae, af, D, l, ag, E, n, ah, F, k int32
	var o, ai, c, aj, G, ak, al, p, am, q, r, s, H, an, ao, ap int32
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, h int32
	var aC int64
	I = m.G0
	t = 16
	i = I - t
	m.G0 = i
	u = i + 12
	J = m.G0
	e = J - t
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == v {
		f = v
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	L = *(*int32)(unsafe.Add(a, uint32(K+x<<2-4)))
	f = L
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if N != 1 {
		g = f
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O != 2 {
		d = f
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = P - 178
	if 11 < uint32(y) {
		d = f
		goto c
	}
	if int32(1)<<(uint(y)%32)&2371 == 0 {
		d = f
		goto c
	}
	z = Fn3532(m, l0, 181, e+12)
	a = m.M
	j = Fn3532(m, l0, 178, e+8)
	a = m.M
	if z != 0 {
		goto l
	}
	if j != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if T == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	g = V
b:
	if g != 0 {
		d = g
		goto c
	}
	b = 0
d:
	m.G0 = e + 16
	if b == 0 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ae == 3 {
		goto o
	}
p:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if D == 1 {
		goto q
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n == 0 {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ah == 2 {
		goto r
	}
	F = 0
s:
	k = F
t:
	if k != 0 {
		goto u
	}
g:
	o = 2
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn3322(m, ai, o, o)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto e
	}
	if c == 0 {
		h = o
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aC
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G != 0 {
		goto v
	}
w:
	if D == 1 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if s != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	h = 0
a:
	m.G0 = i + 16
	return h
c:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ab != 181 {
		b = d
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac != 2 {
		b = d
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+92))
	b = ad
	goto d
f:
	W = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if W != 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = X - 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(Y) <= uint32(B) {
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+B<<2)))
	g = aa
	goto b
l:
	if j != 0 {
		goto C
	}
D:
	S = *(*int32)(unsafe.Add(a, uint32(z)+92))
	b = S
	goto d
C:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(Q) <= uint32(R) {
		goto f
	}
	goto D
m:
	g = 0
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	g = j
	goto b
B:
	g = 0
	goto b
n:
	h = 1
	goto a
h:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+88))
	Fn2997(m, l1, aA)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto e
	}
	h = 0
	goto a
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af == 2 {
		goto h
	}
	goto p
u:
	H = k + 52
	an = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if an != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = Fn2995(m, H, ap, aq)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto e
	}
	if ar != 0 {
		goto i
	}
	h = 2
	goto a
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if ag == 2 {
		goto E
	}
	E = 0
F:
	k = E
	goto t
E:
	E = l
	goto F
r:
	F = n
	goto s
e:
	return 0
v:
	ak = *(*int32)(unsafe.Add(a, uint32(G)+32))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = al
	goto w
x:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto G
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = c
	r = q
j:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	h = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = am
	goto j
H:
	r = 0
	goto j
y:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = c
	goto z
i:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+88))
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = Fn3000(m, H, au, av, aw)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	if ax != 0 {
		goto h
	}
	h = 2
	goto a
}
func Fn3618(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9547(m, f, j)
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
	Fn9530(m, r, u, 0, t, s)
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
	Fn9529(m, i, i)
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
	n = Fn11261(m)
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
	Fn11806(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = c
i:
	h = Fn9500(m, g+16, B)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(J)
	K = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	Q = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	p = Fn3699(m, b+8, o, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = p
	if p != 0 {
		goto j
	}
	q = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	if h == 0 {
		goto b
	}
	Fn9443(m, h)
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
	G = Fn9646(m, d, n)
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
func Fn3672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, v, w, e, l, x, n, o, p, y, d, q, r, b, z, A int32
	var f, s, B, C, g, D, E, F, G, H, I, J, K, L, c, t int32
	var u, N, i, j, k, O int32
	h = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < h {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e&32 != 0 {
		goto f
	}
	if e&64 == 0 {
		goto g
	}
	o = e
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 1
	q = h
	r = p
	b = y
j:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if z&4 != 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = A
	s = b + 24
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch B {
	case 0:
		c = d
		goto a
	default:
		g = b
	case 10:
		goto m
	}
n:
	if f == 0 {
		goto c
	}
	D = Fn3673(m, f, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 0 {
		goto c
	}
	u = 0
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = N
	j = u
p:
	if i&64 != 0 {
		k = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i & -97
	k = j
d:
	O = m.G0
	m.G0 = O + 32
	return k & 1
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 0
	Fn8929(m, l, 2, 8552339, l)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		k = h
		goto d
	}
b:
	return 0
g:
	n = e | 32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	o = n
	goto h
i:
	i = o
	j = 1
	goto p
k:
	f = q
	s = b + 16
	goto l
a:
	t = r - 1
	if t != 0 {
		d = c
		q = f
		r = t
		b = s
		goto j
	}
	u = c
	goto o
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	g = C + 8
	goto n
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	switch F - 1 {
	case 0, 1, 2, 3, 4:
		c = d
		goto a
	case 5:
		goto q
	case 6:
		goto r
	default:
	}
	c = 0
	goto a
r:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	K = Fn3672(m, J, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = K & d
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = Fn3673(m, G, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = H & d
	goto a
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, r, s, t, u, v, w, l, K, L, x, y, z, A, n int32
	var d, o, e, p, N, f, g, B, C, D, E, F, G, q, O, P int32
	var H, I, h, i, J, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b-c) < uint32(l1) {
		goto d
	}
	if l1 == 0 {
		j = b
		k = c
		goto a
	}
	z = b
	A = c
e:
	n = l0
	d = l1 - 1
	o = z
	e = A
f:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(p) <= 127 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, p, 2729, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d) <= uint32(f-g) {
		h = f
		i = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = 1
	D = f - B - 16
	E = int32(uint32(D) >> (uint(C) % 32))
	if uint32(d) < uint32(E) {
		goto h
	}
	F = d
i:
	G = F + D
	q = Fn9507(m, B, C, G, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if q == 0 {
		j = f
		k = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	H = 16
	I = q + H
	h = I + G
	i = I + (g - P) - H
c:
	J = d - 1
	if J != -1 {
		n = n + 4
		d = J
		o = h
		e = i
		goto f
	}
	j = h
	k = i
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	s = 1
	t = b - r - 16
	u = int32(uint32(t) >> (uint(s) % 32))
	if uint32(l1) < uint32(u) {
		goto j
	}
	v = l1
k:
	w = v + t
	l = Fn9507(m, r, s, w, 17)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if l == 0 {
		j = b
		k = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l
	x = 16
	y = l + x
	z = y + w
	A = y + (c - L) - x
	goto e
j:
	v = u
	goto k
b:
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	h = o
	i = e + 1
	goto c
h:
	F = E
	goto i
}
func Fn3823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, r, s, t, u, v, w, l, K, L, x, y, z, A, n int32
	var d, o, e, p, N, f, g, B, C, D, E, F, G, q, O, P int32
	var H, I, h, i, J, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b-c) < uint32(l1) {
		goto d
	}
	if l1 == 0 {
		j = b
		k = c
		goto a
	}
	z = b
	A = c
e:
	n = l0
	d = l1 - 1
	o = z
	e = A
f:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(p) <= 127 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, p, 2849, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d) <= uint32(f-g) {
		h = f
		i = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = 1
	D = f - B - 16
	E = int32(uint32(D) >> (uint(C) % 32))
	if uint32(d) < uint32(E) {
		goto h
	}
	F = d
i:
	G = F + D
	q = Fn9507(m, B, C, G, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if q == 0 {
		j = f
		k = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	H = 16
	I = q + H
	h = I + G
	i = I + (g - P) - H
c:
	J = d - 1
	if J != -1 {
		n = n + 4
		d = J
		o = h
		e = i
		goto f
	}
	j = h
	k = i
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	s = 1
	t = b - r - 16
	u = int32(uint32(t) >> (uint(s) % 32))
	if uint32(l1) < uint32(u) {
		goto j
	}
	v = l1
k:
	w = v + t
	l = Fn9507(m, r, s, w, 17)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if l == 0 {
		j = b
		k = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l
	x = 16
	y = l + x
	z = y + w
	A = y + (c - L) - x
	goto e
j:
	v = u
	goto k
b:
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	h = o
	i = e + 1
	goto c
h:
	F = E
	goto i
}
func Fn3825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, r, s, t, u, v, w, l, K, L, x, y, z, A, n int32
	var d, o, e, p, N, f, g, B, C, D, E, F, G, q, O, P int32
	var H, I, h, i, J, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b-c) < uint32(l1) {
		goto d
	}
	if l1 == 0 {
		j = b
		k = c
		goto a
	}
	z = b
	A = c
e:
	n = l0
	d = l1 - 1
	o = z
	e = A
f:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(p) <= 255 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, p, 2850, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d) <= uint32(f-g) {
		h = f
		i = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = 1
	D = f - B - 16
	E = int32(uint32(D) >> (uint(C) % 32))
	if uint32(d) < uint32(E) {
		goto h
	}
	F = d
i:
	G = F + D
	q = Fn9507(m, B, C, G, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if q == 0 {
		j = f
		k = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	H = 16
	I = q + H
	h = I + G
	i = I + (g - P) - H
c:
	J = d - 1
	if J != -1 {
		n = n + 4
		d = J
		o = h
		e = i
		goto f
	}
	j = h
	k = i
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	s = 1
	t = b - r - 16
	u = int32(uint32(t) >> (uint(s) % 32))
	if uint32(l1) < uint32(u) {
		goto j
	}
	v = l1
k:
	w = v + t
	l = Fn9507(m, r, s, w, 17)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if l == 0 {
		j = b
		k = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l
	x = 16
	y = l + x
	z = y + w
	A = y + (c - L) - x
	goto e
j:
	v = u
	goto k
b:
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	h = o
	i = e + 1
	goto c
h:
	F = E
	goto i
}
func Fn3926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, r, s, t, u, v, w, l, K, L, x, y, z, A, n int32
	var d, o, e, p, N, f, g, B, C, D, E, F, G, q, O, P int32
	var H, I, h, i, J, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b-c) < uint32(l1) {
		goto d
	}
	if l1 == 0 {
		j = b
		k = c
		goto a
	}
	z = b
	A = c
e:
	n = l0
	d = l1 - 1
	o = z
	e = A
f:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(p) <= 255 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	Fn3937(m, p, 2951, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d) <= uint32(f-g) {
		h = f
		i = g
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	C = 1
	D = f - B - 16
	E = int32(uint32(D) >> (uint(C) % 32))
	if uint32(d) < uint32(E) {
		goto h
	}
	F = d
i:
	G = F + D
	q = Fn9507(m, B, C, G, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if q == 0 {
		j = f
		k = g
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = q
	H = 16
	I = q + H
	h = I + G
	i = I + (g - P) - H
c:
	J = d - 1
	if J != -1 {
		n = n + 4
		d = J
		o = h
		e = i
		goto f
	}
	j = h
	k = i
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	s = 1
	t = b - r - 16
	u = int32(uint32(t) >> (uint(s) % 32))
	if uint32(l1) < uint32(u) {
		goto j
	}
	v = l1
k:
	w = v + t
	l = Fn9507(m, r, s, w, 17)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if l == 0 {
		j = b
		k = c
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l
	x = 16
	y = l + x
	z = y + w
	A = y + (c - L) - x
	goto e
j:
	v = u
	goto k
b:
	return
g:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(p)
	h = o
	i = e + 1
	goto c
h:
	F = E
	goto i
}
func Fn3956(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if n == 8 {
		goto c
	}
	g = 0
d:
	p = Fn9566(m, l, g, 8719932, c+-32)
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
	Fn9538(m, i, 9212670, 0)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, c+-48)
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
	Fn11878(m, k, 8854977, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
l:
	j = 0
	Fn11878(m, j, 8855037, j)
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
func Fn3984(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, c, d, s, t, u, v, w int32
	var x, y, z, g, A, B, C, h, D, E, F, i, G, H, j int32
	var e int64
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 76
	if n == 8 {
		goto c
	}
	f = 0
d:
	p = Fn9566(m, l, f, 9069318, b - -64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(v) <= 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+856))
	E = *(*int32)(unsafe.Add(a, uint32(D)+120))
	e = m.T0[E].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if uint64(e) <= 2147483646 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	i = Fn11854(m, 0, 8429447, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if H&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 80
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11878(m, 0, 8916315, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn11878(m, 0, 8895217, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	Fn11878(m, 0, 8895217, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(e)
	goto b
i:
	j = 6
	goto j
}
func Fn3991(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, g, q, r, s, e, f, t, u, v, w, x int32
	var y, z, d, h, A, i, B, C, D, E, F, j, G, H, k int32
	var I, l int64
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto d
	}
	g = 0
e:
	q = Fn9566(m, n, g, 9069318, c+-16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(w) <= 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if h == 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+56)))
	if A != 0 {
		goto c
	}
	i = 0
	Fn11878(m, i, 8854918, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	Fn11878(m, 0, 8916315, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
c:
	C = *(*int32)(unsafe.Add(a, uint32(d)+56))
	I = m.T0[C].(func(*base.Module, int32) int64)(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+56))
	l = m.T0[E].(func(*base.Module, int32) int64)(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if uint64(I) <= 2147483646 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	j = Fn11854(m, 0, 8429447, c+-32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	H = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if H&64 != 0 {
		goto i
	}
	k = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(l)
	goto b
i:
	k = 6
	goto j
}
func Fn4003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, o, p, q, g, r, s, h, t, i, u, v, d, e, w int32
	var x, y, z, A, B, C, D, f, j, k, E, F, l, G, n, H int32
	var I, J, K, L int32
	_ = K
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if p == 8 {
		goto d
	}
	g = 0
e:
	r = Fn9566(m, o, g, 8719932, c+-32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h < 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(z) <= 1 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(D)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if k == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if E != 0 {
		goto i
	}
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if F == 8 {
		goto j
	}
	n = 0
	Fn11878(m, n, 8467490, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto k
	}
	i = 2
l:
	Fn9538(m, i, 9212670, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
k:
	i = 1
	goto l
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn11878(m, 0, 8916315, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn11878(m, 0, 8895217, c+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
i:
	I = *(*int32)(unsafe.Add(a, uint32(f)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+36))
	K = m.T0[J].(func(*base.Module, int32, int64) int32)(m, f, base.I64_extend_i32_u(h))
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	l = 0
	Fn11878(m, l, 8467559, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4054(m *base.Module, l0 int32, l1 int32) int32 {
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
	P = Fn9498(m, O+1, 4)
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
		K = 8710982
	}
y:
	b = K
a:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b
	Fn9537(m, v, 8681163, c+32)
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
	e = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn11878(m, 0, 8916315, c)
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
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	k = -1
	goto c
w:
	K = 8705109
	goto y
k:
	b = 8780740
	goto a
j:
	b = 8800673
	goto a
r:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b = 8493992
	goto a
v:
	b = 8896023
	goto a
u:
	b = 8891287
	goto a
o:
	b = 8414685
	goto a
t:
	b = 8839066
	goto a
s:
	b = 8839331
	goto a
q:
	b = 8869551
	goto a
n:
	b = 8758555
	goto a
m:
	b = 8494133
	goto a
l:
	b = 8459864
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
func Fn4183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[22]))
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if uint32(d) < uint32(z) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if uint32(A) <= uint32(d) {
		goto c
	}
	B = Fn4181(m, d, l2)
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
func Fn4385(m *base.Module, l0 int32, l1 int32) {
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
	x = Fn9553(m, e, b+12, i)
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
	F = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, _consts[24]))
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
	L = Fn28015(m, f, 9211274)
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
	Fn9530(m, q, p, r, r, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
e:
	h = 2
	Fn9529(m, h, h)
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
	Fn11878(m, 0, 8895041, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
i:
	Fn4331(m, k, d, 9205610, 8542486)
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
	Fn4332(m, N, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4607(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, p, A, d, B, e, b, C, D, f, E, q, F, k, l int32
	var r, s, t, g, u, h, v, G, n, H, o, w, x, y, I, J int32
	var K, L, N, O, i, j, P, Q int32
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(p-3) <= 4294967293 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[25]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto g
	}
	n = b
h:
	if n != 0 {
		goto i
	}
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	Fn9529(m, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
c:
	P = Fn4606(m, l1, e, i, j, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = O
	j = 0
	goto c
i:
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, L+16, 0, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	if p == 1 {
		goto k
	}
	o = l0 - -64
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w != 4 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	i = y
	j = 0
	goto c
g:
	if b == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if f == b {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto m
	}
	t = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto e
	}
	if g != 0 {
		t = g
		goto n
	}
	h = u
e:
	v = h
o:
	if v != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[25]))
	n = G
	goto h
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = F
	l = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto e
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto q
	}
	h = s
	goto e
p:
	v = 0
	goto o
k:
	i = 0
	j = 1
	goto c
r:
	I = Fn9553(m, o, c+12, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	Fn9530(m, 9, 2, 0, 1, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
l:
	if w != 1 {
		goto r
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	i = x
	j = 1
	goto c
}
func Fn4669(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn9530(m, 3, 1, N+16, 0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
f:
	r = 1
	Fn9529(m, r, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	U = Fn27193(m, c)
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
	Fn11878(m, y, 8916859, y)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
q:
	K = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
t:
	A = Fn27193(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = Fn27191(m, c, 0)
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
	Fn8929(m, B, 8, 8854430, B)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	q = A
	goto d
k:
	R = Fn27191(m, c, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R != -1 {
		goto t
	}
	z = 0
	Fn8929(m, z, 8, 8854349, z)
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
func Fn4688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, f, F, r, G, g, H, h, b, I, J, i, K, s, L, n int32
	var o, t, u, v, j, w, k, x, N, p, O, P, Q, q, R, y int32
	var S, T, z, U, V, l, W, X, c, A, Y, d, Z, B, aa, ab int32
	var ac, C, e, D int32
	E = m.G0
	f = E - 16
	m.G0 = f
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto f
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[26]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	p = b
h:
	if p == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9530(m, 3, 1, P+16, 0, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	m.G0 = f + 16
	return
f:
	r = 2
	Fn9529(m, r, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn9530(m, 1, g, g, g, g)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto c
	}
a:
	return
d:
	q = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto j
	}
	S = Fn9553(m, q, f+12, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = V
l:
	if l <= 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	c = *(*int32)(unsafe.Add(a, uint32(X-16)))
	if c == 0 {
		goto n
	}
	d = 0
	if c == d {
		e = d
		goto b
	}
	if l <= 0 {
		e = d
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if Z != 1 {
		e = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if B == 0 {
		e = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1 < uint32(aa) {
		e = d
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+680))
	if ab != 0 {
		e = d
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+684)))
	if ac != 0 {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = l
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+280)) = uint16(C)
	e = C
b:
	if e == 1 {
		goto o
	}
	D = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto c
g:
	if b == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if i == b {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto q
	}
	v = i
r:
	j = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(j == b)
	if j == b {
		k = w
		goto e
	}
	if j != 0 {
		v = j
		goto r
	}
	k = w
e:
	x = k
s:
	if x != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[26]))
	p = N
	goto h
q:
	s = *(*int32)(unsafe.Add(a, uint32(i)+272))
	if s == 0 {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+288))
	n = L
	o = s - 1
u:
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(t == b)
	if t == b {
		k = u
		goto e
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto u
	}
	k = u
	goto e
t:
	x = 0
	goto s
i:
	Fn9530(m, 9, 1, 0, 18, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	l = y
	goto l
k:
	z = 0
	Fn9530(m, 9, 2, z, z, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2147483647
	Fn9538(m, 2, 8959405, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
n:
	A = 0
	Fn11878(m, A, 8916859, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
o:
	D = 3
	goto p
}
func Fn4787(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, e, r, s, c, d, t, f, u, v, g, w int32
	var x, h, y, z, A, B, i, C, D, E, F, j, G, H, I, k int32
	var J, K, L, N, O, l, P, Q, R, S, T int32
	_, _, _, _, _ = u, y, E, N, Q
	n = m.G0
	b = n - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 40
	p = Fn9565(m, o, 8389974, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = e - s
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+228)))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if w != 1 {
		goto c
	}
	if g&128 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[27]))
	h = 0
	y = Fn10008(m, x, h, 8401626, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	f = 0
	u = Fn10008(m, t, f, 8490653, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
c:
	if g&256 == 0 {
		j = d
		goto d
	}
	A = Fn4885(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if A != -1 {
		j = i
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int32)(unsafe.Add(a, _consts[29]))
	E = Fn10008(m, D, 0, 8787984, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = Fn4788(m, j+200, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(k)+228)))
	K = J | 2
	*(*uint16)(unsafe.Add(a, uint32(k)+228)) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = Fn4823(m, L, b+44)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	P = *(*int32)(unsafe.Add(a, _consts[29]))
	Q = Fn10008(m, P, 0, 8580673, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, f, g, d, h, i, e, j, k, l, q, r, n, s, t int32
	var o, u, v, c int32
	_, _ = s, u
	p = m.G0
	b = p - 80
	m.G0 = b
	if l2 != 0 {
		goto c
	}
d:
	f = 9
	g = 8629909
	if l0 != 0 {
		goto e
	}
	h = g
	i = f
f:
	if l1 != 0 {
		goto g
	}
	j = f
	k = g
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 22783968
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 22782000
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 22781984
	*(*int32)(unsafe.Add(a, uint32(b+16))) = h
	l = j + i + 6643
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22781232
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 22779248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 22779232
	q = Fn11854(m, l, 8558462, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = q
a:
	m.G0 = b + 80
	return c
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto d
i:
	if l2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	o = 0
	u = Fn11852(m, l2, o, 8897349, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	c = o
	goto a
k:
	if l2 == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	n = 0
	s = Fn11852(m, l2, n, 8897246, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	c = n
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 401 <= uint32(d) {
		goto k
	}
	h = l0 + 16
	i = d
	goto f
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if 401 <= uint32(e) {
		goto i
	}
	j = e
	k = l1 + 16
	goto h
b:
	return 0
l:
	c = 0
	goto a
j:
	c = 0
	goto a
}
func Fn4856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, p, q, r, s, e, t, b, f, g, h, u, v, w, c int32
	var i, x, y, z, j, A, B, k, C, D, l, E, F, n, G, H int32
	var I int32
	_, _ = u, x
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[30])) = uint8(d)
	o = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if o == d {
		goto c
	}
d:
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[32])) = uint8(I)
	return 0
c:
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(p)
	Fn11320(m, 25547412)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 8
	Fn11320(m, 25547364)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 8
	Fn11320(m, 25547320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 8
	*(*int32)(unsafe.Add(a, _consts[37])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[38]))
	if e != 0 {
		goto e
	}
f:
	F = 0
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(F)
	n = *(*int32)(unsafe.Add(a, _consts[39]))
	if n != 0 {
		goto g
	}
b:
	*(*int64)(unsafe.Add(a, _consts[39])) = 0
	H = 0
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(H)
	goto d
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[41]))
	if t != 0 {
		goto h
	}
	l = e
i:
	Fn9443(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 0
	goto f
h:
	b = 8
	f = 0
j:
	g = *(*int32)(unsafe.Add(a, _consts[38]))
	h = *(*int32)(unsafe.Add(a, uint32(g+b-8)))
	if h != 0 {
		goto k
	}
	c = g
l:
	i = *(*int32)(unsafe.Add(a, uint32(b+c-4)))
	if i != 0 {
		goto m
	}
	j = c
n:
	A = *(*int32)(unsafe.Add(a, uint32(j+b)))
	Fn9443(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = f + 1
	C = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(k) < uint32(C) {
		b = b + 12
		f = k
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	l = D
	goto i
k:
	u = Fn9235(m, h, 3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	c = w
	goto l
m:
	x = Fn9235(m, i, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[38]))
	j = z
	goto n
g:
	Fn9443(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, v, g, w, i, x, y, z, A, B, j, c, b, k, d, C int32
	var D, e, E, l int32
	var n, F, o, G, p, H, q, I, r, J, s, K, t, L, f, u int64
	h = 0
	v = m.G0
	g = v - 16
	m.G0 = g
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn10039(m, w, i, x, g, h, h, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[42]))
	if z != 0 {
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if A == 10 {
		goto d
	}
	j = g
e:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn11878(m, C, 8755889, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = 8
	f = 0
a:
	Fn11805(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	l = e
	u = f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = g + 16
	return
b:
	return
c:
	l = 8
	u = 0
	goto g
d:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	j = B + 8
	goto e
f:
	k = 8
	if uint32(k) <= uint32(b) {
		goto h
	}
	d = b
i:
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if b == 1 {
		e = d
		f = n
		goto a
	}
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	o = F<<8 | n
	if b == 2 {
		e = d
		f = o
		goto a
	}
	G = int64(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	p = G<<16 | o
	if b == 3 {
		e = d
		f = p
		goto a
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	q = H<<24 | p
	if b == 4 {
		e = d
		f = q
		goto a
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	r = I<<32 | q
	if b == 5 {
		e = d
		f = r
		goto a
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	s = J<<40 | r
	if b == 6 {
		e = d
		f = s
		goto a
	}
	K = int64(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
	t = K<<48 | s
	if b == 7 {
		e = d
		f = t
		goto a
	}
	L = int64(*(*uint8)(unsafe.Add(a, uint32(c)+23)))
	e = d
	f = L<<56 | t
	goto a
h:
	d = k
	goto i
}
func Fn5009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, E, l, F, n, o, G, p, q, r, s, H, b, I, t int32
	var J, K, c, d, L, N, O, u, P, v, Q, w, x, f, R, S int32
	var y, h, e, T, z, U, V, W, X, Y, A, Z, aa, B, ab, ac int32
	var ad, g, ae, af, i, ag, ah, C, ai, D, aj int32
	var ak int64
	_, _, _ = J, U, Z
	j = 0
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != k {
		goto e
	}
	o = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 7 {
		goto f
	}
	p = o
	q = 9
	r = 6
	s = 1
g:
	Fn9530(m, q, s, 0, r, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if I != 1 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L&4 != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v+(Q|d)<<2)))
	if w == -1 {
		h = d
		goto b
	}
	x = w
j:
	f = x + v
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if R != d {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if S != 0 {
		goto c
	}
	e = f
d:
	if e != 0 {
		goto k
	}
l:
	z = 0
	U = Fn9987(m, z, 8490555, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
e:
	l = 1
	Fn9529(m, l, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		n = 0
		p = n
		q = k
		r = j
		s = n
		goto g
	}
a:
	return
h:
	t = 0
	J = Fn9987(m, t, 8490555, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
m:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9573(m, c, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	if Y != 0 {
		goto n
	}
	B = c - 16
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = Fn9660(m, ab, c, 8819408, 6, 1, 0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+16))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 1 {
		goto o
	}
	i = Fn4973(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-12))) = i
	*(*int32)(unsafe.Add(a, uint32(B))) = 22790060
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = Fn11258(m, ah+44, 8790326, 8)
	a = m.M
	if C != 0 {
		goto p
	}
	D = j
q:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	aj = 1
	*(*uint8)(unsafe.Add(a, uint32(c-8))) = uint8(aj)
	return
b:
	e = h
	goto d
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(d) < uint32(N) {
		goto r
	}
s:
	e = 0
	goto d
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = O + 0
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if P != 0 {
		h = u
		goto b
	}
	goto s
t:
	h = d
	goto b
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != -1 {
		x = y
		goto j
	}
	goto t
k:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if T == 7 {
		goto m
	}
	goto l
n:
	A = 0
	Z = Fn9987(m, A, 8490555, A)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	return
o:
	ak = *(*int64)(unsafe.Add(a, uint32(g-8)))
	*(*int64)(unsafe.Add(a, uint32(B))) = ak
	return
p:
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	D = ai
	goto q
}
func Fn5336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var T, b, U, V, W, X, Y, c, Z, aa, e, ab, ac, ad, ae, af int32
	var ag, d, v, w, x, f, g, y, ah, z, ai, A, h, B, i, j int32
	var C, D, E, k, l, F, aj, G, ak, H, n, I, o, J, al, p int32
	var q, K, L, r, s, N, am, O, an, P, t, Q, u, ao, ap, aq int32
	var R, ar, S int32
	var as, at float64
	T = m.G0
	b = T - 16
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch V - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	default:
	}
a:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(aq) <= uint32(U) {
		goto k
	}
	S = 0
l:
	m.G0 = b + 16
	return S
j:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if Z <= 57 {
		goto m
	}
	d = c
n:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 4 {
		p = d
		q = v
		goto c
	}
	w = d + 16
	x = 8770019
	if w == x {
		goto o
	}
	f = w
	g = x
	y = 4
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[44]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[44]))))
	if z == A {
		goto q
	}
	i = z - A
d:
	if i == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if C != 4 {
		p = j
		q = C
		goto c
	}
	D = j + 16
	E = 8770024
	if D == E {
		goto r
	}
	k = D
	l = E
	F = 4
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[44]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[44]))))
	if G == H {
		goto t
	}
	o = G - H
f:
	if o == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(J)+12))
	p = J
	q = al
c:
	if q != 3 {
		goto a
	}
	K = p + 16
	L = 8770025
	if K == L {
		goto u
	}
	r = K
	s = L
	N = 3
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[44]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[44]))))
	if O == P {
		goto w
	}
	u = O - P
g:
	if u != 0 {
		goto a
	}
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn5484(m, l0, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
i:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	Fn5480(m, l0, as)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn5481(m, l0, W)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto a
	}
b:
	return 0
m:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = 0
	ab = Fn11638(m, c+16, aa, b+12, b, e, e, e)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto b
	}
	switch ab - 4 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = ag
	goto n
y:
	at = *(*float64)(unsafe.Add(a, uint32(b)))
	Fn5480(m, l0, at)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5481(m, l0, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto a
o:
	i = 0
	goto d
z:
	i = 0
	goto d
q:
	h = 1
	B = y - h
	if B != 0 {
		f = f + h
		g = g + h
		y = B
		goto p
	}
	goto z
r:
	o = 0
	goto f
A:
	o = 0
	goto f
t:
	n = 1
	I = F - n
	if I != 0 {
		k = k + n
		l = l + n
		F = I
		goto s
	}
	goto A
u:
	u = 0
	goto g
B:
	u = 0
	goto g
w:
	t = 1
	Q = N - t
	if Q != 0 {
		r = r + t
		s = s + t
		N = Q
		goto v
	}
	goto B
k:
	R = 0
	Fn8929(m, R, 2, 9267607, R)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	S = -1
	goto l
}
func Fn5378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn9547(m, d, h)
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
	l = Fn9547(m, e, k)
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
	Fn5445(m, b+16, 3, 9102972, 5)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn5486(m, b+16, j, l1, l4)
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
	Fn5486(m, b+16, n, l1, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn5483(m, b+16, l0+80, l1)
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
	Fn8929(m, q, 2, 9288265, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9443(m, O)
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
	Fn9530(m, w, v, 0, t, u)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	f = -1
	goto d
f:
	g = 3
	Fn9529(m, g, g)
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
func Fn5474(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, _consts[45]))
	j = Fn9987(m, i, b+16, 0)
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
func Fn5538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, c, f, o, p, q, b, r, s, i, t, d, u, j, e, v int32
	var k, g, w, l, x, y, z, A, B, C, h int32
	var D int64
	_ = B
	n = m.G0
	c = n - 32
	m.G0 = c
	f = Fn5463(m, l2, c+12)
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
	Fn9443(m, f)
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
	B = Fn11309(m, A, c+16)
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
	Fn9593(m, l3, 0)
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
	e = Fn9490(m, b&-8+24)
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
	r = Fn2935(m, c+16, f, b, 1, 512)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != -1 {
		goto g
	}
	i = 0
	Fn8929(m, i, 2, 8542623, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = Fn9490(m, b&-8+24)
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
func Fn6042(m *base.Module, l0 int32, l1 int32) {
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
	D = *(*int32)(unsafe.Add(a, _consts[46]))
	E = Fn9565(m, C, 8702610, c)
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
	*(*int32)(unsafe.Add(a, _consts[46])) = u
	y = 0
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9806(m, l1, y, R, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)+48))
	*(*int32)(unsafe.Add(a, uint32(T)+32)) = w
	*(*int32)(unsafe.Add(a, _consts[46])) = D
	U = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = x
b:
	m.G0 = c + 16
	return
a:
	return
c:
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	H = Fn9987(m, G, 8587858, 0)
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
	O = Fn11234(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = O
	goto h
}
func Fn6069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, b, h, p, q, i, r, e, s, t, u, v, w, x int32
	var y, c, f, z, d, g, A, j, B, C, D, E, F, G, H, k int32
	var I, J int32
	_, _ = F, I
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(o-16)))
	if b == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s == 1 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+68))
	c = y
i:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	if base.B2i32(2 <= uint32(f-63))&base.B2i32(f != 164) == 0 {
		goto j
	}
e:
	c = c + 28
	goto i
f:
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
b:
	H = *(*int32)(unsafe.Add(a, _consts[47]))
	k = 0
	I = Fn10008(m, H, k, 8781752, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	return
g:
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	Fn11878(m, i, 8491231, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
k:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = *(*int32)(unsafe.Add(a, _consts[47]))
	if p == q {
		goto c
	}
	goto l
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C != 11 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = Fn10035(m, l1, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if t&4 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = Fn9666(m, l1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != -1 {
		goto d
	}
	goto b
m:
	if f != 64 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	if j&65280 == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z == x+1 {
		goto m
	}
	goto e
	goto e
}
func Fn6084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, B, C, c, l, D, E, n, F, G, o, H, p int32
	var I, q, e, d, J, r, K, i, j, s, t, u, g, v, h, w int32
	var L, x, N, k, f, O, P, Q, R, S, T, U, V int32
	_ = U
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	A = Fn9565(m, z, 9289135, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == -1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if c == 0 {
		goto e
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&16 != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != d {
		goto h
	}
	k = e
	f = q
i:
	O = *(*int32)(unsafe.Add(a, _consts[48]))
	if k != O {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if P&4 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
a:
	m.G0 = b + 16
	return
b:
	return
e:
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	if l != 0 {
		goto j
	}
k:
	n = 0
	Fn11878(m, n, 8491231, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = *(*int32)(unsafe.Add(a, _consts[47]))
	if D == E {
		goto a
	}
	goto k
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9834(m, l1, c, o, o, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
g:
	Fn9538(m, 1, 8553584, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
l:
	T = *(*int32)(unsafe.Add(a, _consts[47]))
	U = Fn9987(m, T, 8676905, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto a
h:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if J&1 != 0 {
		goto m
	}
	u = e
n:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == d)
	if g == d {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto n
	}
	h = v
c:
	w = h
o:
	if w == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(x)+16))
	k = N
	f = x
	goto i
m:
	r = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if r == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = K
	j = r - 1
q:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	t = base.B2i32(s == d)
	if s == d {
		h = t
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	h = t
	goto c
p:
	w = 0
	goto o
d:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9834(m, l1, c, R, k, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6108(m *base.Module, l0 int32, l1 int32) {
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
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	E = Fn9574(m, l1, D)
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
	Fn9528(m)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[42]))
	if i != 0 {
		goto j
	}
k:
	j = 0
	Fn11878(m, j, 8491231, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	u = *(*int32)(unsafe.Add(a, _consts[47]))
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
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	A = Fn10008(m, z, 0, 8808165, b)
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
func Fn6239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, f, g, v, w, h, x, y, z, i, j, A int32
	var d, k, B, c, C, D, E, F, G, l, n, e, H, I, o, J int32
	var K, L, N, p, q int32
	_, _ = F, L
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if f == 0 {
		goto e
	}
	y = Fn11261(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	i = *(*int32)(unsafe.Add(a, _consts[50]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if j == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = A
	k = j * 24
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if B == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if C != 1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if D != f {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[51]))
	F = Fn9574(m, b, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l-16))) = c
	*(*int64)(unsafe.Add(a, uint32(l-12))) = 4294967296
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if H&64 != 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
	o = 262
h:
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = o
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = Fn11293(m, J, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	p = 24
	q = k - p
	if q != 0 {
		d = d + p
		k = q
		goto f
	}
b:
	m.G0 = b + 16
	return
d:
	Fn9528(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[42]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, _consts[47]))
	if v == w {
		goto b
	}
	goto j
g:
	o = 6
	goto h
}
func Fn6367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var z, o, f, A, p, B, C, D, E, F, i, c, q, j, r, k int32
	var d, e, l, G, H, s, t, u, g, h, I, J, K, v, L, w int32
	var x, N, O, y, P, n, Q, R, b int32
	_ = Q
	z = m.G0
	o = 16
	f = z - o
	m.G0 = f
	if l5 != o {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if A&1 == 0 {
		goto e
	}
	p = 0
	Fn11878(m, p, 8689981, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = -1
a:
	m.G0 = f + 16
	return b
e:
	C = *(*int32)(unsafe.Add(a, _consts[53]))
	if C == 2 {
		goto h
	}
	if l5 == 8 {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if E&1 == 0 {
		goto f
	}
	Fn6320(m, 8462171)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = -1
		goto a
	}
b:
	return 0
h:
	Fn6322(m, 2, 8776889)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = -1
	goto a
f:
	i = -128
i:
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	if c != 0 {
		goto j
	}
k:
	v = i + 4
	if v != 0 {
		i = v
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if L != 1 {
		n = 0
		goto c
	}
	w = -1
	if l5 == 8 {
		b = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	if l5 == 16 {
		goto l
	}
	x = 1
m:
	Fn8929(m, 0, x, 8882573, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = w
	goto a
c:
	Q = 25551644
	R = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, _consts[58])) = R
	*(*int32)(unsafe.Add(a, _consts[57])) = n
	b = 0
	goto a
n:
	if c != 22853736 {
		n = c
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if O&1 != 0 {
		n = c
		goto c
	}
	if l5 == 16 {
		goto o
	}
	y = 1
p:
	Fn8929(m, 0, y, 9252998, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	b = -1
	goto a
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if r == j {
		g = q
		h = j
		goto d
	}
	k = l1 + 17
	d = q
	e = r
q:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == 0 {
		goto r
	}
	if e == l {
		goto g
	}
	G = Fn27873(m, e)
	a = m.M
	H = Fn27873(m, l)
	a = m.M
	if G == H {
		goto g
	}
	g = d
	h = e
d:
	I = Fn27873(m, h)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = Fn27873(m, J)
	a = m.M
	if I-K == 0 {
		goto n
	}
	goto k
s:
	g = t
	h = j
	goto d
r:
	g = d
	h = e
	goto d
g:
	s = 1
	t = d + s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if u != 0 {
		k = k + s
		d = t
		e = u
		goto q
	}
	goto s
l:
	x = 2
	goto m
o:
	y = 2
	goto p
}
func Fn6495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, r, c, s, d int32
	var e, t int32
	var u, v, w, x, y, z, A, B int64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	h = Fn9565(m, g, 8514543, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l != 32 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p != 32 {
		goto e
	}
	c = Fn9471(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = x
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	A = *(*int64)(unsafe.Add(a, uint32(e)+16))
	B = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = y
b:
	m.G0 = b + 32
	return
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6481(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9541(m, n, 1, 8748313, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9541(m, q, 2, 8748531, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6511(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, c, r, e, s, t, u int32
	var v, w, x, f, y int32
	var d, z, g int64
	_ = w
	h = m.G0
	b = h - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	j = Fn9565(m, i, 8514543, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 64 {
		goto d
	}
	c = Fn9471(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 274877906944
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = d
	e = c + 16
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(b)+28)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn27514(m, e, b+32, s, z, t)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if uint64(g-65) <= 18446744073709551551 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	f = base.I32_wrap_i64(g)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+e))) = uint8(y)
b:
	m.G0 = b + 48
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6481(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9541(m, p, 2, 8748365, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	Fn9443(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	w = Fn9987(m, v, 8774413, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6536(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, i, b, j, k, l, n, o, p, d, c, q, g, h, r, s int32
	var t, u, v, w, x, y, z, A, e, B, C, D, E, F int32
	_ = D
	f = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	k = Fn9565(m, j, 8496109, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = int32(uint32(p) >> 1)
	c = Fn9490(m, d&2147483640+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = Fn27543(m, h, d, r, s, t, b+32, b+44)
	a = m.M
	if u == g {
		goto d
	}
e:
	Fn9443(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9541(m, z, 1, 8757041, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6481(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if uint32(d) < uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(F)
	goto b
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if v == w+x {
		goto f
	}
	goto e
g:
	Fn9443(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[60]))
	D = Fn9987(m, C, 8424513, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6548(m *base.Module, l0 int32, l1 int32) {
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
	q = Fn9565(m, p, 8514543, b)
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
	d = Fn9468(m)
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
	Fn27400(m, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn27422(m, c, y, K)
	a = m.M
	C = m.G0
	j = -64
	f = C + j
	m.G0 = f
	Fn27424(m, c, f)
	a = m.M
	k = c + 208
	Fn27422(m, k, f, 64)
	a = m.M
	Fn27424(m, k, c+416)
	a = m.M
	Fn27550(m, f, 64)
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
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6481(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
d:
	v = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9541(m, v, 2, 8747724, 0)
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
func Fn6573(m *base.Module, l0 int32, l1 int32) {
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
	bS = Fn9565(m, bR, 8580701, q)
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
	L = Fn9468(m)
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
	bU = *(*int32)(unsafe.Add(a, _consts[42]))
	Fn6481(m, bU)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	goto b
d:
	bX = *(*int32)(unsafe.Add(a, _consts[60]))
	Fn9541(m, bX, 1, 8749609, 0)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6803(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, c, r, s, t, u, e, v, w, x, f, g, y, z, h int32
	var A, B, i, j, C, k, D, l, E, n, d, F, G, o, H, p int32
	var I, J int32
	q = m.G0
	b = q - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	s = Fn9565(m, r, 8720096, b)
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
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w < 0 {
		goto e
	}
	f = l0 + 16
	g = c - 4168
	Fn6772(m, f, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z <= 0 {
		goto b
	}
	h = 0
f:
	A = Fn6773(m, f, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != -1 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = C
h:
	if k <= 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c-4144))))
	if D&2 != 0 {
		goto b
	}
	l = c - 4088
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E + 1
	n = c - 4096
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d != 0 {
		goto i
	}
j:
	p = c - 4104
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if I == 0 {
		goto b
	}
	Fn11805(m, c-4112)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
b:
	m.G0 = b + 16
	return
a:
	return
d:
	e = 0
	Fn11878(m, e, 8895340, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	Fn9538(m, 1, 9212670, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	i = h + 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i < j {
		h = i
		goto f
	}
	k = j
	goto h
i:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if F&64 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	Fn9443(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto j
}
func Fn6832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, d, k, l, x, y, z, A, n, e, h, o int32
	var f, c, B, C, i, p, q, r, D, j, s, E, g, F int32
	var G int64
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	v = Fn9565(m, u, 8720096, b)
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
	y = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn9541(m, y, 1, 8846060, 0)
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
	B = *(*int32)(unsafe.Add(a, _consts[61]))
	Fn9541(m, B, 1, 8480791, 0)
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
func Fn7104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var au, n, av, aw, t, ax, V, b, f, o, ay, az, x, y, aA, W int32
	var aB, z, A, aC, X, B, Y, p, q, g, aD, Z, aE, C, D, aF int32
	var aa, aG, E, F, aH, ab, u, ac, h, G, aI, ad, aJ, d, aK, ae int32
	var aL, aM, v, aN, aO, af, aP, aQ, aR, ag, aS, ah, ai, c, i, aT int32
	var aj, aU, H, I, aV, ak, aW, J, K, aX, al, e, am, aY, aZ, L int32
	var N, a0, an, O, P, a1, ao, j, r, s, k, a2, ap, a3, Q, R int32
	var a4, aq, a5, S, T, a6, ar, w, as, l, U, a7, at int32
	au = m.G0
	n = au - 16
	m.G0 = n
	av = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if av != 0 {
		goto o
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(t-40)))
	if ax == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(t-12)))
	b = t + -64
	f = t - 16
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ay&4 != 0 {
		goto q
	}
	if o != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
i:
	Y = V & 1
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Z = aD & 4
	if Z != 0 {
		goto s
	}
	if uint32(q) <= uint32(g) {
		h = p
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = g
	F = aG + g*24 + 8
t:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aH != 0 {
		u = E
		goto j
	}
	ab = E + 1
	if q != ab {
		E = ab
		F = F + 24
		goto t
	}
	h = p
a:
	G = h
u:
	if G == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, _consts[42]))
	if aI != 0 {
		goto f
	}
	ad = G
v:
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)+244))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	v = 0
	Fn10039(m, aM, d, ae, n, v, v, v, v)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	af = aO - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af == 0 {
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aQ&-1008 != 0 {
		goto k
	}
	Fn11215(m, d)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto e
	}
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if ag == 0 {
		goto x
	}
	Fn11805(m, n)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto e
	}
	ah = base.B2i32(ag == 3)
y:
	if ah != Y {
		goto z
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = aT & 4
	if aj != 0 {
		goto A
	}
	if uint32(c) <= uint32(i) {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = i
	K = aW + i*24 + 8
B:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aX != 0 {
		e = J
		goto l
	}
	al = J + 1
	if c != al {
		J = al
		K = K + 24
		goto B
	}
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ap = a2 & 4
	if ap != 0 {
		goto C
	}
	if uint32(s) <= uint32(k) {
		l = r
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	S = k
	T = a5 + k*24 + 8
D:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a6 != 0 {
		w = S
		goto m
	}
	ar = S + 1
	if s != ar {
		S = ar
		T = T + 24
		goto D
	}
	l = r
c:
	U = l
E:
	if U == 0 {
		goto f
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[42]))
	if a7 == 0 {
		ad = U
		goto v
	}
f:
	if Y != 0 {
		goto F
	}
	at = 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = at
g:
	m.G0 = n + 16
	return
o:
	Fn9528(m)
	a = m.M
	aw = m.ExcPending
	if aw == 0 {
		goto g
	}
e:
	return
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto i
n:
	B = o
	goto h
r:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = 0
	A = aB + 8
H:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aC != 0 {
		B = z
		goto h
	}
	X = z + 1
	if o != X {
		z = X
		A = A + 24
		goto H
	}
	goto n
I:
	az = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = 0
	y = az + 8
J:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aA != 0 {
		B = x
		goto h
	}
	W = x + 1
	if o != W {
		x = W
		y = y + 16
		goto J
	}
	goto n
q:
	if o != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto i
j:
	if uint32(q) <= uint32(u) {
		h = p
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z != 0 {
		goto K
	}
	h = ac + u*24
	goto a
s:
	if uint32(q) <= uint32(g) {
		h = p
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = g
	D = aE + g<<4 + 8
L:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aF != 0 {
		u = C
		goto j
	}
	aa = C + 1
	if q != aa {
		C = aa
		D = D + 16
		goto L
	}
	h = p
	goto a
K:
	G = ac + u<<4
	goto u
w:
	Fn11600(m, d)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto e
	}
	goto k
x:
	ah = 0
	goto y
z:
	if V&1 != 0 {
		goto M
	}
	ai = 3
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	goto g
M:
	ai = 2
	goto N
l:
	if uint32(c) <= uint32(e) {
		goto b
	}
	am = c - 1
	if aj != 0 {
		goto O
	}
	if e == am {
		j = c
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = aZ + e*24 + 32
	P = e + 1
P:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if a1 == 0 {
		goto Q
	}
	j = P
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	goto b
A:
	if uint32(c) <= uint32(i) {
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = i
	I = aU + i<<4 + 8
R:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aV != 0 {
		e = H
		goto l
	}
	ak = H + 1
	if c != ak {
		H = ak
		I = I + 16
		goto R
	}
	goto b
S:
	L = aY + e<<4 + 24
	N = e + 1
T:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if a0 == 0 {
		goto U
	}
	j = N
	goto d
O:
	if e == am {
		j = c
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto S
U:
	an = N + 1
	if an != c {
		L = L + 16
		N = an
		goto T
	}
	j = c
	goto d
Q:
	ao = P + 1
	if ao != c {
		O = O + 24
		P = ao
		goto P
	}
	j = c
	goto d
m:
	if uint32(s) <= uint32(w) {
		l = r
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ap != 0 {
		goto V
	}
	l = as + w*24
	goto c
C:
	if uint32(s) <= uint32(k) {
		l = r
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = k
	R = a3 + k<<4 + 8
W:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a4 != 0 {
		w = Q
		goto m
	}
	aq = Q + 1
	if s != aq {
		Q = aq
		R = R + 16
		goto W
	}
	l = r
	goto c
V:
	U = as + w<<4
	goto E
F:
	at = 3
	goto G
}
func Fn7121(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn10096(m)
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
	Fn8929(m, i, 2, 8907198, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[42]))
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
	u = Fn7121(m, H)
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
func Fn7297(m *base.Module, l0 int32, l1 int32) {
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
	cE = Fn28022(m, i)
	a = m.M
	if cD == cE {
		goto o
	}
	X = z
	Y = 9
	Z = aE
	aa = 1
g:
	Fn9530(m, Y, aa, 0, Z, X)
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
	aH = Fn28014(m, i, aG)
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
	aJ = Fn28014(m, i, aI)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 5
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
	y = Fn9490(m, o&16+24)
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
	Fn9529(m, aB, aB)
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
	aD = Fn9547(m, z, aC)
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
func Fn7339(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, t, h, u, i, j, k, l, v, n, o, p, q, w, x int32
	var r, d, e, b, y, z, A, B, C, D, s, E, c int32
	var F, G int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto d
	}
	if f == 0 {
		goto e
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 3 {
		d = 9207755
		goto c
	}
	switch i - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	j = 1
	k = l0 + 48
	l = Fn9550(m, k, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l != 2 {
		goto h
	}
	n = k
	o = 9
	p = j
	q = 3
i:
	Fn9530(m, o, p, 0, q, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = c & 255
	return
c:
	e = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	b = Fn9466(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 73014444032
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(z)
	F = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	A = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(A)
	Fn11417(m, b, d, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		c = e
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	s = D - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		c = e
		goto b
	}
	Fn9443(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = e
	goto b
h:
	if l != 0 {
		goto j
	}
	r = 9213763
k:
	d = r
	goto c
g:
	d = 9213763
	goto c
f:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	c = x
	goto b
d:
	g = 1
	Fn9529(m, 0, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		h = 0
		n = h
		o = g
		p = h
		q = 0
		goto i
	}
a:
	return
e:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	c = u
	goto b
j:
	r = 9207755
	goto k
}
func Fn7441(m *base.Module, l0 int32, l1 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn9530(m, f, e, 0, h, g)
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
	Fn9213(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn9241(m, r, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9216(m, r)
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
	Fn9529(m, j, j)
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
	G = Fn9553(m, d, b+12, t)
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
	A = *(*int32)(unsafe.Add(a, _consts[67]))
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == B {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == D {
		goto e
	}
	Fn9537(m, 1, 8869335, 0)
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
	Fn9538(m, 2, 9213396, 0)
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
func Fn7519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, h, x, o, y, z, i, A, B, C, D, p, q, r, s int32
	var c, E, F, G, t, u, H, j, k, I, v, d, e, f, g, J int32
	var K, w, b, L, N, O, P, Q, R int32
	_ = O
	l = 0
	n = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(h) <= uint32(n) {
		goto f
	}
	o = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 9 {
		goto g
	}
h:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	if q != 0 {
		goto i
	}
	r = 9
j:
	if q != 0 {
		goto k
	}
	s = 14
l:
	d = r
	e = o
	f = p
	g = s
b:
	Fn9530(m, d, f, 0, g, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
m:
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k != 0 {
		goto n
	}
	w = 0
o:
	b = Fn7514(m, j+16, K, w, k, 2)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if b != 0 {
		goto p
	}
c:
	return
f:
	Fn9529(m, 2, -1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		d = n
		e = l
		f = l
		g = 0
		goto b
	}
a:
	return
d:
	c = l0 - -64
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 6 {
		goto q
	}
	t = 2
	u = Fn9547(m, c, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if u != 0 {
		j = u
		goto e
	}
	d = 9
	e = c
	f = t
	g = 4
	goto b
g:
	z = *(*int32)(unsafe.Add(a, _consts[67]))
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z == A {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[68]))
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if B == C {
		goto d
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	r = p
	goto j
k:
	s = 0
	goto l
e:
	k = h - 2
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if I&8 == 0 {
		goto m
	}
	if k != 0 {
		goto r
	}
	v = 2
s:
	d = 10
	e = c
	f = v
	g = 0
	goto b
q:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	j = G
	goto e
r:
	v = h
	goto s
n:
	w = l0 + 80
	goto o
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = Fn9245(m, E, b+16, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	Fn9443(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7537(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9547(m, f, q)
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
	Fn9530(m, i, l, 0, k, j)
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
	O = Fn9101(m, d^1, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
f:
	o = 1
	Fn9529(m, o, 3)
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
	K = Fn9553(m, h, b+8, x)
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
	w = Fn9550(m, v, 2)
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
func Fn7670(m *base.Module, l0 int32, l1 int32) {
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
	b = Fn9500(m, y, d)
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
	ac = Fn8912(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	if ac != 0 {
		goto p
	}
	af = Fn12074(m, y, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	if af == -1 {
		goto q
	}
	Fn9443(m, b)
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
	Fn9530(m, k, j, 0, n, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
f:
	r = 1
	Fn9529(m, r, r)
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
	R = Fn28022(m, f+v)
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
	t = Fn9547(m, e, s)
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
	Fn9543(m, 1)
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
	Fn9443(m, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
q:
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, _consts[69]))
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
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[70]))))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+20))
	aj = Fn27883(m, ah+24459168, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	Fn8929(m, 0, 2, 8580673, c)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto c
r:
	H = 25711880
	*(*int32)(unsafe.Add(a, _consts[69])) = H
	I = H
	goto s
t:
	J = F
	goto u
}
func Fn7804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, c, k, d, l, r, s, f, b, t, u, v, w, n, x, o int32
	var g, y, h, z, e, A, p, i, B, C, D, E, F, G, H, I int32
	var J, K, j int32
	q = m.G0
	c = q - 16
	m.G0 = c
	k = Fn11258(m, l1, 8664846, 12)
	a = m.M
	if k != 0 {
		goto c
	}
d:
	p = 0
	i = Fn11258(m, l1, 8524441, 7)
	a = m.M
	if i == p {
		j = p
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if B == 7 {
		goto e
	}
	Fn11880(m, 8600984, 0)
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
	Fn9537(m, 1, 8579335, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9443(m, J)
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
	b = Fn9464(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn9632(m, k, f, f, f, b, c+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == 25639048 {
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
	e = Fn332(m)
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
	Fn9443(m, d)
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
	n = Fn9474(m)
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
	D = Fn7801(m, l0, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = D
	goto b
}
func Fn7805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	g = Fn9474(m)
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
	Fn10039(m, i, A, B, j, 6, b, j, j)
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
	Fn9443(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
d:
	c = Fn28022(m, l3)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
func Fn8003(m *base.Module, l0 int32, l1 int32) {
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
	Fn9530(m, j, l, 0, i, k)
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
	A = *(*int32)(unsafe.Add(a, _consts[71]))
	n = Fn11510(m, z, 8869006, A)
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
	c = Fn9150(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[72]))
	E = Fn11508(m, c, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 265
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	G = *(*int32)(unsafe.Add(a, _consts[73]))
	H = Fn9574(m, l1, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(p)+16))
	Fn9651(m, J, p, 8484010, 6, b)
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
	Fn9658(m, N, r, 8999763, 4, O, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(s)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9655(m, R, s, 8686770, 7, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(t)+16))
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9655(m, U, t, 8738217, 10, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
d:
	e = 1
	Fn9529(m, e, e)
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
func Fn8118(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn9530(m, 3, O, Q, 0, P)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
i:
	Fn9529(m, 1, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
d:
	Fn9530(m, 9, R, 0, 18, S)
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
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	w = ah
	goto e
f:
	Fn8119(m, l0, l1, q-8, L)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
n:
	i = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[74]))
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
func Fn8132(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[76]))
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
	Fn9530(m, 3, O, Q, 0, P)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
i:
	Fn9529(m, 1, 2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
d:
	Fn9530(m, 9, R, 0, 18, S)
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
	ah = *(*int32)(unsafe.Add(a, _consts[75]))
	w = ah
	goto e
f:
	Fn8119(m, l0, l1, q-8, L)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	return
n:
	i = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Z = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn8256(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8284(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, h, i, j, e, f, g, b int32
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	if uint32(l1) <= uint32(l0) {
		b = 1
		goto a
	}
	a = l0
e:
	c = 0
	h = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	switch h - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		e = a
		goto b
	default:
		b = c
	case 4:
		goto f
	}
a:
	return b
c:
	return 0
d:
	return 0
g:
	b = f
	goto a
b:
	f = 1
	g = e + f
	if uint32(g) < uint32(l1) {
		a = g
		goto e
	}
	goto g
f:
	if l1-a < 3 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto i
	default:
		b = c
		goto a
	}
h:
	return 0
i:
	j = int32(*(*uint8)(unsafe.Add(d, uint32(a)+2)))
	switch j - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		e = a + 2
		goto b
	default:
		b = c
		goto a
	}
}
func Fn8292(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, h, i, j, e, f, g, b int32
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	if uint32(l1) <= uint32(l0) {
		b = 1
		goto a
	}
	a = l0
e:
	c = 0
	h = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	switch h - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		e = a
		goto b
	default:
		b = c
	case 4:
		goto f
	}
a:
	return b
c:
	return 0
d:
	return 0
g:
	b = f
	goto a
b:
	f = 1
	g = e + f
	if uint32(g) < uint32(l1) {
		a = g
		goto e
	}
	goto g
f:
	if l1-a < 3 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto i
	default:
		b = c
		goto a
	}
h:
	return 0
i:
	j = int32(*(*uint8)(unsafe.Add(d, uint32(a)+2)))
	switch j - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		e = a + 2
		goto b
	default:
		b = c
		goto a
	}
}
func Fn8299(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, h, i, j, e, f, g, b int32
	if l0 == 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	if uint32(l1) <= uint32(l0) {
		b = 1
		goto a
	}
	a = l0
e:
	c = 0
	h = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	switch h - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		e = a
		goto b
	default:
		b = c
	case 4:
		goto f
	}
a:
	return b
c:
	return 0
d:
	return 0
g:
	b = f
	goto a
b:
	f = 1
	g = e + f
	if uint32(g) < uint32(l1) {
		a = g
		goto e
	}
	goto g
f:
	if l1-a < 3 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
	switch i - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto i
	default:
		b = c
		goto a
	}
h:
	return 0
i:
	j = int32(*(*uint8)(unsafe.Add(d, uint32(a)+2)))
	switch j - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		e = a + 2
		goto b
	default:
		b = c
		goto a
	}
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
	c = Fn9474(m)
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
	Fn10039(m, e, I, J, f, 3, b, f, f)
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
	Fn9443(m, O)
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
	Fn9443(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	v = Fn28022(m, l1)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = Fn8311(m, l1, v, w)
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
	z = Fn28022(m, l2)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = Fn8311(m, l2, z, A)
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
func Fn8451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var X, b, s, Y, Z, aa, ab, i, ac, ad, ae, t, af, u, ag, o int32
	var ah, v, ai, e, aj, ak, h, al, p, am, w, j, q, an, x, ao int32
	var ap, y, k, z, aq, f, g, A, ar, r, B, C, as, D, at, E int32
	var F, G, l, H, n, I, J, K, L, N, O, c, d, P, Q, R int32
	var S, T, U, V, W int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	X = m.G0
	b = X - 4128
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 4124
	Z = Fn9565(m, Y, 8632053, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z == -1 {
		goto b
	}
	if s&255 == 8 {
		goto e
	}
	i = 0
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ac == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	t = Fn8452(m, ae, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	o = Fn13190(m, t)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if o == 0 {
		goto i
	}
	if s&255 == 8 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, _consts[78]))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = Fn9490(m, (aj-int32(uint32(ak^-1)>>30)&1)<<4+56)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	p = h + 8
	Fn11602(m, p, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = w
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == w {
		goto c
	}
	q = h + 40
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if an&2 == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if x == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, _consts[79]))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+x)))
	y = ap
k:
	k = *(*int32)(unsafe.Add(a, uint32(y)))
	z = k + j<<4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aq != 1 {
		goto l
	}
	G = j & 3
	if G != 0 {
		goto m
	}
	N = q
	O = k
n:
	if uint32((j-1)&268435455) < 3 {
		goto c
	}
	c = N
	d = O
o:
	aw = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	P = 24
	ay = *(*int64)(unsafe.Add(a, uint32(d+P)))
	*(*int64)(unsafe.Add(a, uint32(c+P))) = ay
	Q = 16
	az = *(*int64)(unsafe.Add(a, uint32(d+Q)))
	*(*int64)(unsafe.Add(a, uint32(c+Q))) = az
	R = 40
	aA = *(*int64)(unsafe.Add(a, uint32(d+R)))
	*(*int64)(unsafe.Add(a, uint32(c+R))) = aA
	S = 32
	aB = *(*int64)(unsafe.Add(a, uint32(d+S)))
	*(*int64)(unsafe.Add(a, uint32(c+S))) = aB
	T = 48
	aC = *(*int64)(unsafe.Add(a, uint32(d+T)))
	*(*int64)(unsafe.Add(a, uint32(c+T))) = aC
	U = 56
	aD = *(*int64)(unsafe.Add(a, uint32(d+U)))
	*(*int64)(unsafe.Add(a, uint32(c+U))) = aD
	V = -64
	W = d - V
	if W != z {
		c = c - V
		d = W
		goto o
	}
c:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
b:
	m.G0 = b + 4128
	return
a:
	return
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = ab - 8
	goto f
g:
	Fn9543(m, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	u = 0
	Fn8929(m, u, 2, 8739092, u)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
p:
	Fn13191(m, v)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto q
d:
	y = e + 32
	goto k
l:
	f = q
	g = k
r:
	A = 4
	ar = *(*int32)(unsafe.Add(a, uint32(g+A)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	B = 8
	C = *(*int32)(unsafe.Add(a, uint32(g+B)))
	*(*int32)(unsafe.Add(a, uint32(f+B))) = C
	*(*int32)(unsafe.Add(a, uint32(f+A))) = ar
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if C&65280 != 0 {
		goto s
	}
t:
	D = 12
	at = *(*int32)(unsafe.Add(a, uint32(g+D)))
	*(*int32)(unsafe.Add(a, uint32(f+D))) = at
	E = 16
	F = g + E
	if F != z {
		f = f + E
		g = F
		goto r
	}
	goto c
s:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	goto t
m:
	l = q
	H = G
	n = k
u:
	au = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = av
	I = 16
	J = l + I
	K = n + I
	L = H - 1
	if L != 0 {
		l = J
		H = L
		n = K
		goto u
	}
	N = J
	O = K
	goto n
}
func Fn8522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, c, ak, al, am, an, y, b, ao, ap, N, aq, ar, as, at, au int32
	var f, z, O, P, o, av, p, Q, aw, R, ax, q, ay, A, B, C int32
	var S, T, U, D, V, E, r, W, az, X, Y, Z, j, aA, g, aB int32
	var d, aa, aC, s, aD, ab, ac, ad, aE, aF, F, aG, G, t, aH, u int32
	var H, aI, k, i, h, aJ, ae, aK, e, af, aL, I, aM, ag, ah, aN int32
	var ai, aO, J, v, aP, w, K, aQ, x, l, L int32
	var aR, n int64
	aj = m.G0
	c = aj - 96
	m.G0 = c
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 80
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 88
	al = Fn9565(m, ak, 8533332, c)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if al == -1 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(an-32)))
	if y != 0 {
		goto t
	}
u:
	Fn11882(m, 8491047, 0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
b:
	m.G0 = c + 96
	return
a:
	return
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(y)+14)))
	if ap == 1 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if 65536 <= uint32(ar) {
		goto x
	}
	aR = int64(*(*int32)(unsafe.Add(a, uint32(c)+88)))
	at = Fn27731(m, b, aR, 0, c+16)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at != 0 {
		goto y
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+84))
	z = *(*int32)(unsafe.Add(a, uint32(c)+80))
	n = int64(*(*int32)(unsafe.Add(a, uint32(c)+88)))
	O = c + 92
	P = 64
	o = 0
	av = m.G0
	p = av - 16
	m.G0 = p
	Q = Fn27608(m, b, n, P, o)
	a = m.M
	if Q == o {
		q = o
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	R = Fn27738(m, aw, p+12, P, b+8)
	a = m.M
	if R == 0 {
		q = o
		goto h
	}
	if O != 0 {
		goto z
	}
A:
	q = R
h:
	m.G0 = p + 16
	if q == 0 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ay != f {
		goto i
	}
	A = 0
	if f == A {
		E = A
		goto j
	}
	B = q
	C = z
	S = f
B:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if T == U {
		goto C
	}
	E = T - U
j:
	if E == 0 {
		goto g
	}
i:
	if f != 0 {
		goto D
	}
	h = 0
	aJ = Fn27608(m, b, n, h, h)
	a = m.M
	if aJ == h {
		x = -1
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ae&2 != 0 {
		goto E
	}
	if ae&8 != 0 {
		goto F
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	e = aK + base.I32_wrap_i64(n)<<4
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af != 0 {
		goto G
	}
H:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if ag == 0 {
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	if ah == 0 {
		goto k
	}
	aN = Fn27736(m, ah, h)
	a = m.M
	if aN != 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ai != 0 {
		v = ai
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	J = Fn27602(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	if J != 0 {
		v = J
		goto m
	}
	Fn27619(m, b+8, 14, 0)
	a = m.M
	Fn27737(m, h)
	a = m.M
	l = -1
f:
	if l == 0 {
		goto g
	}
	L = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	goto b
t:
	b = *(*int32)(unsafe.Add(a, uint32(y)))
	if b != 0 {
		goto v
	}
	goto u
w:
	N = 0
	Fn11878(m, N, 8917025, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
x:
	Fn9538(m, 2, 8542017, 0)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	L = 3
	goto n
z:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(O))) = ax
	goto A
C:
	D = 1
	V = S - D
	if V != 0 {
		B = B + D
		C = C + D
		S = V
		goto B
	}
	E = A
	goto j
D:
	r = 0
	W = -1
	az = Fn27608(m, b, n, r, r)
	a = m.M
	if az == r {
		k = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if X&2 != 0 {
		goto I
	}
	if X&8 != 0 {
		goto J
	}
	if z != 0 {
		goto o
	}
	if f == 0 {
		goto o
	}
	Fn27619(m, b+8, 18, 0)
	a = m.M
	i = -1
d:
	if i == 0 {
		goto g
	}
	L = 2
	goto n
c:
	i = k
	goto d
I:
	Fn27619(m, b+8, 25, 0)
	a = m.M
	i = -1
	goto d
J:
	Fn27619(m, b+8, 34, 0)
	a = m.M
	i = -1
	goto d
o:
	Y = 0
	if f == Y {
		g = r
		goto p
	}
	Z = 0
	j = Fn27740(m, z, f, Z, b+8)
	a = m.M
	if j == Z {
		k = W
		goto c
	}
	aA = Fn27746(m, j, 0)
	a = m.M
	if aA != 3 {
		g = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 2
	g = j
p:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = aB + base.I32_wrap_i64(n)<<4
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aa != 0 {
		goto K
	}
	ab = Y
L:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if ac == 0 {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	if ad == 0 {
		goto q
	}
	aE = Fn27736(m, ad, g)
	a = m.M
	if aE != 0 {
		goto r
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = aF
M:
	if F != 0 {
		t = F
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	G = Fn27602(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if G != 0 {
		t = G
		goto s
	}
	Fn27619(m, b+8, 14, 0)
	a = m.M
	Fn27737(m, g)
	a = m.M
	i = -1
	goto d
K:
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	Fn27737(m, aC)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aD & -5
	ab = s
	goto L
r:
	Fn27737(m, g)
	a = m.M
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H == u {
		k = u
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if aI != 0 {
		k = u
		goto c
	}
	Fn27604(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	k = u
	goto c
q:
	if g == 0 {
		goto r
	}
	F = ab
	goto M
s:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = g
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aH | 4
	i = 0
	goto d
e:
	l = x
	goto f
E:
	Fn27619(m, b+8, 25, 0)
	a = m.M
	l = -1
	goto f
F:
	Fn27619(m, b+8, 34, 0)
	a = m.M
	l = -1
	goto f
G:
	aL = *(*int32)(unsafe.Add(a, uint32(af)+56))
	Fn27737(m, aL)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aM & -5
	goto H
l:
	Fn27737(m, h)
	a = m.M
	w = 0
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K == w {
		x = w
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if aQ != 0 {
		x = w
		goto e
	}
	Fn27604(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	x = w
	goto e
k:
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aP | 4
	l = 0
	goto f
}
func Fn8526(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, g, e, r, s, t, u, h, i, j, f int32
	var v, w, k, x, c, y, z, A, B, C, D, d, E, F, G, H int32
	var I int32
	var J, K int64
	l = m.G0
	b = l - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 100
	o = Fn9565(m, n, 8702497, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(q-32)))
	if g != 0 {
		goto d
	}
e:
	Fn11882(m, 8491047, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return
a:
	return
f:
	J = int64(*(*int32)(unsafe.Add(a, uint32(b)+100)))
	s = Fn27731(m, e, J, 0, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	K = int64(*(*int32)(unsafe.Add(a, uint32(b)+100)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h = b + 95
	i = b + 88
	j = 0
	f = Fn27608(m, e, K, u, j)
	a = m.M
	if f == j {
		goto h
	}
	if h != 0 {
		goto i
	}
j:
	if i != 0 {
		goto k
	}
l:
	k = 0
m:
	if k < 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y != 0 {
		goto o
	}
	Fn11806(m, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E != 0 {
		goto q
	}
	Fn11806(m, d+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 4
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != 0 {
		goto f
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	k = -1
	goto m
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(v)
	goto j
k:
	w = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	Fn9640(m, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9640(m, d, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8621(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, g, o, p, q, h, r, s, t, u, i, v, w, x, c int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, j int32
	var k, e, O, f, P, b int32
	var l, Q, R, S int64
	_ = K
	n = m.G0
	d = n - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	o = *(*int32)(unsafe.Add(a, uint32(g)+556))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	m.T0[p].(func(*base.Module, int32))(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	h = l0 + 692
	r = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != 5 {
		b = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	v = *(*int32)(unsafe.Add(a, uint32(i)+24))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	m.T0[w].(func(*base.Module, int32))(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	z = *(*int32)(unsafe.Add(a, uint32(y)+160))
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 1 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+700))
	if N != 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = *(*int64)(unsafe.Add(a, uint32(j)+8))
	if l == 0 {
		b = c
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if k != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	if e == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O == 43 {
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(e)+352))
	*(*int64)(unsafe.Add(a, uint32(e)+352)) = Q + l
c:
	if k == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if f == 0 {
		b = c
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P == 43 {
		b = c
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(f)+352))
	S = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+352)) = R + S
	b = c
a:
	m.G0 = d + 16
	return b
b:
	return 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	D = *(*int32)(unsafe.Add(a, uint32(C)+520))
	if D != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 42
	Fn8929(m, 0, 2, 8953369, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32, int32))(m, h, 6)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	J = *(*int32)(unsafe.Add(a, uint32(I)+180))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	b = 1
	goto a
e:
	b = 1
	goto a
}
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, b, s, e, t, i, g, j, f, u, v, k, w, x, y, l int32
	var n, z, A, B, C, o, c, d, D, p, q, E, F, h int32
	r = m.G0
	b = r - 32
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	g = 1073741824
	j = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(j) < uint32(g) {
		l = g
		n = j
		goto b
	}
	f = g
g:
	u = Fn9508(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l5 == 8 {
		goto c
	}
	k = -1
	if u != k {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[83]))
	x = *(*int32)(unsafe.Add(a, uint32(w+140)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11872(m, 2, 9232383, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = k
d:
	m.G0 = b + 32
	return h
e:
	A = *(*int32)(unsafe.Add(a, _consts[84]))
	B = Fn11258(m, A, 8475560, 16)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	o = *(*int32)(unsafe.Add(a, uint32(C)+20))
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = Fn9441(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	q = d + 16
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(E)
	F = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[85])) = F
	h = p
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11872(m, 2, 9232662, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn11428(m, l1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(e) <= uint32(i) {
		f = e
		goto g
	}
	if e == -1 {
		goto e
	}
	l = e
	n = i
	goto b
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, _consts[85])) = f
	h = 0
	goto d
h:
	base.MemoryCopy(m, q, o+16, c)
	goto i
}
func Fn9171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn9189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, B, e, b, C, c, h, k, d, D, E, F, l, f int32
	var n, o, p, G, H, q, i, r, I, g, J, s, t, u, v, w int32
	var j, K, L, x, N, O, P int32
	var Q int64
	_ = J
	if l2 != 0 {
		goto e
	}
	A = Fn9475(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = A
f:
	base.MemoryFill(m, e, int32(0), int32(168))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 34359738400
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
	b = Fn9233(m, 25493472, e, l2, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k < 0 {
		j = h
		goto c
	}
	if h&4 == 0 {
		goto g
	}
	r = h
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)+48))
	g = I & 61440
	J = base.B2i32(g == 4096)
	if g == 4096 {
		goto i
	}
	s = 0
j:
	t = 0
	if g != 8192 {
		goto k
	}
	u = t
l:
	if g == 4096 {
		goto m
	}
	v = u
n:
	w = r&-35 | s | v
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	j = w
c:
	if j&32 == 0 {
		goto o
	}
	if l3 != 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = Fn27790(m, L)
	a = m.M
	x = base.I32_wrap_i64(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x != -1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	if N != 70 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O | 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P & -33
b:
	return b
e:
	y = Fn9441(m, 168)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto f
	}
a:
	return 0
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto q
	}
	o = k
r:
	p = Fn12044(m, o, c+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != 0 {
		goto s
	}
	q = 4
t:
	i = H&-5 | q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	if p != 0 {
		j = i
		goto c
	}
	r = i
	goto h
q:
	D = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if D < 0 {
		goto u
	}
	F = Fn27949(m, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if F == 0 {
		f = l
		goto d
	}
	Fn27950(m, d)
	a = m.M
	f = l
d:
	if f < 0 {
		goto v
	}
	n = f
w:
	o = n
	goto r
u:
	E = *(*int32)(unsafe.Add(a, uint32(d)+56))
	f = E
	goto d
v:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8
	n = -1
	goto w
s:
	q = 0
	goto t
i:
	s = 2
	goto j
k:
	u = 32
	goto l
m:
	v = t
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = -1
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K | 1
	return b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	return b
}
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, j, t, k, u, v, P, w, x, f, y, Q, R, S, b, T int32
	var z, U, V, o, W, A, e, X, Y, Z, aa, ab, ac, ad, B, g int32
	var C, D, ae, p, E, af, ag, c, d, F, ah, G, ai, h, aj, ak int32
	var H, al, q, r, I, J, K, l, L, n, s, N, i int32
	var am int64
	O = m.G0
	j = O - 16
	m.G0 = j
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	k = t & 524288
	if t&4194304 != 0 {
		goto i
	}
	w = l3
	x = l3 + 8
j:
	f = w
k:
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if y&4194304 != 0 {
		goto l
	}
	if y&16777216 == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	b = Fn11712(m, S, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	if l0 == 0 {
		goto h
	}
	z = Fn11331(m, l0+204, b)
	a = m.M
	if z == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	d = U
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F&64 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	G = ah - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto d
	}
	if F&128 != 0 {
		goto n
	}
	Fn9443(m, b)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto g
	}
d:
	if d != 0 {
		goto o
	}
p:
	if k == 0 {
		goto b
	}
	i = 0
c:
	m.G0 = j + 16
	return i
i:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	v = u + 4
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	w = v
	x = v + P<<3
	goto j
q:
	i = int32(uint32(k) >> 19)
	goto c
l:
	am = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = am
	Q = Fn9329(m, l0, l1, l2, j+8)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		i = Q
		goto c
	}
g:
	return 0
b:
	N = f + 8
	if uint32(N) < uint32(x) {
		f = N
		goto k
	}
	goto q
h:
	V = *(*int32)(unsafe.Add(a, _consts[86]))
	o = Fn11331(m, V, b)
	a = m.M
	if o == 0 {
		goto e
	}
	if l1 != 0 {
		goto r
	}
	A = 0
s:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if X&4 != 0 {
		goto t
	}
u:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ad != 2 {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if B == 0 {
		goto e
	}
	if B == A {
		c = e
		goto a
	}
e:
	g = 0
	if l1 == g {
		c = g
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if C == 0 {
		c = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(D)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae != p {
		c = g
		goto a
	}
	E = 16
	af = Fn11678(m, D+E, p, b+E, p)
	a = m.M
	if af != 0 {
		c = g
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = ag
a:
	d = c
	goto m
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	A = W
	goto s
t:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if Y&16 != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	aa = *(*int32)(unsafe.Add(a, _consts[89]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = base.I32_div_s(o-ab, int32(24))
	if uint32(ac) < uint32(Z) {
		c = e
		goto a
	}
	goto u
n:
	Fn28045(m, b)
	a = m.M
	goto d
v:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ak&1 != 0 {
		goto w
	}
	K = h
x:
	l = *(*int32)(unsafe.Add(a, uint32(K)+8))
	L = base.B2i32(l == d)
	if l == d {
		n = L
		goto f
	}
	if l != 0 {
		K = l
		goto x
	}
	n = L
f:
	s = n
y:
	if s^base.B2i32(k != 0) != 0 {
		i = s
		goto c
	}
	goto b
o:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if d == h {
		goto z
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aj&8 != 0 {
		goto v
	}
	goto p
z:
	if k != 0 {
		goto b
	}
	i = 1
	goto c
w:
	H = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if H == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+288))
	q = al
	r = H - 1
B:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = base.B2i32(I == d)
	if I == d {
		n = J
		goto f
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto B
	}
	n = J
	goto f
A:
	s = 0
	goto y
}
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, F, G, H, I, f, J, j, k, K, l, n, L, N, O, o int32
	var b, P, Q, g, R, p, q, S, r, s, T, U, V, t, c, W int32
	var X, h, Y, u, v, Z, w, x, aa, ab, ac, y, d, ad, ae, i int32
	var af, z, A, ag, B, C, ah, ai, aj, D, e, ak, al, am int32
	switch l0 - 2 {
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
	default:
	}
p:
	return
n:
	Fn9536(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	goto p
m:
	Fn9535(m, l1, l3, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto e
	}
	return
l:
	ae = m.G0
	i = ae - 16
	m.G0 = i
	af = *(*int32)(unsafe.Add(a, _consts[42]))
	if af == 0 {
		goto q
	}
r:
	m.G0 = i + 16
	return
k:
	X = m.G0
	h = X - 16
	m.G0 = h
	Y = *(*int32)(unsafe.Add(a, _consts[42]))
	if Y == 0 {
		goto s
	}
t:
	m.G0 = h + 16
	return
j:
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = *(*int32)(unsafe.Add(a, _consts[42]))
	if R == 0 {
		goto u
	}
v:
	m.G0 = g + 16
	return
i:
	I = m.G0
	f = I - 16
	m.G0 = f
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	if J == 0 {
		goto w
	}
x:
	m.G0 = f + 16
	return
h:
	Fn9534(m, l1, l2, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	return
g:
	Fn9533(m, l1, l2, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	return
o:
	Fn9532(m, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	return
f:
	Fn9531(m, l1, l2)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
e:
	return
w:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if j == 10 {
		goto y
	}
	l = l4
	n = j
z:
	switch n&255 - 2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto F
	case 6:
		goto G
	case 7:
		goto H
	case 8, 9, 13, 15:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	case 12:
		goto L
	case 14:
		goto M
	case 16:
		goto N
	case 17:
		goto O
	default:
		o = 8710982
	}
P:
	b = o
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	Fn9537(m, l1, 8681255, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	goto x
N:
	o = 8705109
	goto P
B:
	b = 8780740
	goto a
A:
	b = 8800673
	goto a
I:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b = 8493992
	goto a
M:
	b = 8896023
	goto a
L:
	b = 8891287
	goto a
F:
	b = 8414685
	goto a
K:
	b = 8839066
	goto a
J:
	b = 8839331
	goto a
H:
	b = 8869551
	goto a
E:
	b = 8758555
	goto a
D:
	b = 8494133
	goto a
C:
	b = 8459864
	goto a
G:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b = O + 16
	goto a
y:
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	l = k + 8
	n = K
	goto z
u:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if p == 10 {
		goto Q
	}
	r = l4
	s = p
R:
	switch s&255 - 2 {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto V
	case 4:
		goto W
	case 5:
		goto X
	case 6:
		goto Y
	case 7:
		goto Z
	case 8, 9, 13, 15:
		goto aa
	case 10:
		goto ab
	case 11:
		goto ac
	case 12:
		goto ad
	case 14:
		goto ae
	case 16:
		goto af
	case 17:
		goto ag
	default:
		t = 8710982
	}
ah:
	c = t
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	Fn9537(m, l1, 8681066, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	goto v
af:
	t = 8705109
	goto ah
T:
	c = 8780740
	goto b
S:
	c = 8800673
	goto b
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	c = 8493992
	goto b
ae:
	c = 8896023
	goto b
ad:
	c = 8891287
	goto b
X:
	c = 8414685
	goto b
ac:
	c = 8839066
	goto b
ab:
	c = 8839331
	goto b
Z:
	c = 8869551
	goto b
W:
	c = 8758555
	goto b
V:
	c = 8494133
	goto b
U:
	c = 8459864
	goto b
Y:
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+16))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c = V + 16
	goto b
Q:
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	r = q + 8
	s = S
	goto R
s:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if u == 10 {
		goto ai
	}
	w = l4
	x = u
aj:
	switch x&255 - 2 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	case 7:
		goto ar
	case 8, 9, 13, 15:
		goto as
	case 10:
		goto at
	case 11:
		goto au
	case 12:
		goto av
	case 14:
		goto aw
	case 16:
		goto ax
	case 17:
		goto ay
	default:
		y = 8710982
	}
az:
	d = y
c:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	Fn9537(m, l1, 8678582, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	goto t
ax:
	y = 8705109
	goto az
al:
	d = 8780740
	goto c
ak:
	d = 8800673
	goto c
as:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	d = 8493992
	goto c
aw:
	d = 8896023
	goto c
av:
	d = 8891287
	goto c
ap:
	d = 8414685
	goto c
au:
	d = 8839066
	goto c
at:
	d = 8839331
	goto c
ar:
	d = 8869551
	goto c
ao:
	d = 8758555
	goto c
an:
	d = 8494133
	goto c
am:
	d = 8459864
	goto c
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d = ac + 16
	goto c
ai:
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	w = v + 8
	x = Z
	goto aj
q:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+8)))
	if z == 10 {
		goto aA
	}
	B = l4
	C = z
aB:
	switch C&255 - 2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	case 3:
		goto aF
	case 4:
		goto aG
	case 5:
		goto aH
	case 6:
		goto aI
	case 7:
		goto aJ
	case 8, 9, 13, 15:
		goto aK
	case 10:
		goto aL
	case 11:
		goto aM
	case 12:
		goto aN
	case 14:
		goto aO
	case 16:
		goto aP
	case 17:
		goto aQ
	default:
		D = 8710982
	}
aR:
	e = D
d:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	Fn9537(m, l1, 8680861, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	goto r
aP:
	D = 8705109
	goto aR
aD:
	e = 8780740
	goto d
aC:
	e = 8800673
	goto d
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	e = 8493992
	goto d
aO:
	e = 8896023
	goto d
aN:
	e = 8891287
	goto d
aH:
	e = 8414685
	goto d
aM:
	e = 8839066
	goto d
aL:
	e = 8839331
	goto d
aJ:
	e = 8869551
	goto d
aG:
	e = 8758555
	goto d
aF:
	e = 8494133
	goto d
aE:
	e = 8459864
	goto d
aI:
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e = aj + 16
	goto d
aA:
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	B = A + 8
	C = ag
	goto aB
}
func Fn9846(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, d, e, h, b, i, f, j, k, l, a int32
	_ = k
	g = m.G0
	d = g - 16
	m.G0 = d
	switch l1 - 321 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		a = 32
		goto a
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	default:
	}
e:
	if 4 <= uint32(l0) {
		goto b
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[90])))
	b = h
c:
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = b
	i = *(*int32)(unsafe.Add(c, uint32(l1<<2)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(c, uint32(d))) = i
	f = 0
	j = *(*int32)(unsafe.Add(c, _consts[92]))
	k = Fn10008(m, j, f, 8569244, d)
	c = m.M
	l = m.ExcPending
	if l != 0 {
		goto o
	}
	a = f
a:
	m.G0 = d + 16
	return a
b:
	b = 8721318
	goto c
h:
	e = 4
	if l0 != e {
		a = e
		goto a
	}
	goto b
d:
	b = 8470127
	goto c
k:
	switch l0 {
	case 0, 3:
		a = 4096
		goto a
	case 1:
		b = 8880734
		goto c
	case 2:
		goto d
	default:
		goto b
	}
l:
	switch l0 {
	case 0, 3:
		a = 2048
		goto a
	case 1:
		b = 8880734
		goto c
	case 2:
		goto d
	default:
		goto b
	}
m:
	switch l0 {
	case 0, 3:
		a = 1024
		goto a
	case 1:
		b = 8880734
		goto c
	case 2:
		goto d
	default:
		goto b
	}
f:
	if 2 <= uint32(l0) {
		goto e
	}
	a = 16
	goto a
g:
	if 2 <= uint32(l0) {
		goto e
	}
	a = 64
	goto a
n:
	switch l0 {
	case 0, 3:
		a = 128
		goto a
	case 1:
		b = 8880734
		goto c
	case 2:
		goto d
	default:
		goto b
	}
i:
	if l0 == 4 {
		goto b
	}
	a = 2
	goto a
j:
	if l0 == 4 {
		goto b
	}
	a = 1
	goto a
o:
	return 0
}
func Fn10107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, b, q, h, c, d, g, r, i, s, t, u, v, f, j, w int32
	var x, y, z, k, A, l, B, C, D, n, E, F, G, e, H, o int32
	var I, J, K int32
	var L int64
	p = m.G0
	b = p - 16
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if q == 10 {
		goto d
	}
	c = l1
	d = 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if i&65280 != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Fn10106(m, t, b, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = f + 8
	if u != 0 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if z == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
c:
	if l2&6 == 0 {
		goto a
	}
	if d != 0 {
		goto i
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if G == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	o = H - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if J&-1008 != 0 {
		goto a
	}
	Fn11215(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return j
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = h + 8
	d = h
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	goto g
b:
	return 0
h:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if w != 0 {
		goto k
	}
l:
	L = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = L
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	goto c
k:
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = x
	goto l
i:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	Fn11805(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn9486(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
j:
	Fn11804(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, t, d, u, b, e, i, v, f, w, x, y, z, A, j, c int32
	var B, k, g, C, l, D, n, o, p, q, E, F, r, G, H, I int32
	var J, s int32
	_ = H
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u == 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E == 0 {
		goto c
	}
	r = d
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = Fn11677(m, l0+G, h, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = J
e:
	return s + 28
b:
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = A + i
	c = Fn9490(m, j&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	k = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = C + 1
	if l != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y&z&512 | 22
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + D
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	o = n
k:
	p = o
	q = 262
l:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	s = l1
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + v
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		p = f
		q = 6
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	o = f
	goto k
a:
	return 0
g:
	base.MemoryCopy(m, k, b+16, g)
	goto h
i:
	base.MemoryCopy(m, k+g, e+16, l)
	goto j
c:
	Fn10101(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 25638056
	goto d
}
func Fn10175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, t, d, u, b, e, i, v, f, w, x, y, z, A, j, c int32
	var B, k, g, C, l, D, n, o, p, q, E, F, r, G, H, I int32
	var J, s int32
	_ = H
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if u == 6 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E == 0 {
		goto c
	}
	r = d
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	H = Fn11677(m, l0+G, r, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = J
e:
	return s + 28
b:
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = A + i
	c = Fn9490(m, j&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	k = c + 16
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = C + 1
	if l != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y&z&512 | 22
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + D
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	o = n
k:
	p = o
	q = 262
l:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	s = l1
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = l0 + v
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if w&64 != 0 {
		p = f
		q = 6
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	o = f
	goto k
a:
	return 0
g:
	base.MemoryCopy(m, k, e+16, g)
	goto h
i:
	base.MemoryCopy(m, k+g, b+16, l)
	goto j
c:
	Fn10099(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 25638056
	goto d
}
func Fn10374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	if o != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[93])))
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
	Fn11805(m, b)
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
	Fn11215(m, l0)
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
	Fn11215(m, l0)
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
	Fn11600(m, l0)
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
	Fn11805(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	Fn11600(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, g, n, b, o, p, q, h, r, s, t, u, v, f, w int32
	var x, i, y, z, e, A, B, C, j, D, E, k, F, c int32
	var G, H, I, J int64
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + l
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = g + n
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = q<<1 + 6
	if int32(uint32(p)>>(uint(h)%32))&3 != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 10 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	c = l1
a:
	return c + 28
c:
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if s == 10 {
		c = l1
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if int32(uint32(v)>>(uint(h)%32))&2 != 0 {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = Fn9465(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 111669149697
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn11872(m, 8, 8871703, i)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = z
		goto a
	}
b:
	return 0
d:
	I = *(*int64)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if E == 0 {
		c = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = F + 1
	c = l1
	goto a
e:
	Fn9486(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = l1
	goto a
}
func Fn10515(m *base.Module, l0 int32, l1 int32) int32 {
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
	at = *(*int32)(unsafe.Add(a, _consts[94]))
	y = *(*int32)(unsafe.Add(a, _consts[95]))
	if uint32(at-y) < uint32(x) {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[95])) = y + x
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
	B = *(*int32)(unsafe.Add(a, _consts[96]))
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
	ad = Fn28009(m, h+16, d+16, G)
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
	J = *(*int32)(unsafe.Add(a, _consts[96]))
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
	ah = Fn28009(m, k+16, e+16, O)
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
	ai = Fn10485(m, l0, l1)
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
	Fn10117(m, f)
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
	al = *(*int32)(unsafe.Add(a, _consts[79]))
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
	au = Fn10060(m, x)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto c
	}
	b = au
	X = 262144
	goto o
}
func Fn10824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, c, s, b, i, j, e, k, t, l, u, v, w, x, n int32
	var y, d, z, A, f, B, o, C, D, g, E, p, F, q, G, H int32
	var I int32
	var J int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = h + r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = i - 1
	e = *(*int32)(unsafe.Add(a, uint32(h)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(k) <= uint32(j) {
		goto e
	}
	l = j
f:
	u = *(*int32)(unsafe.Add(a, uint32(e)+28))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+l*20)+11)))
	if v&2 == 0 {
		goto b
	}
	Fn10093(m, e, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if x != 0 {
		goto g
	}
h:
	d = Fn9465(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + D
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if E == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	q = F - 1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn11804(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	return I + 28
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if o&65280 == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	goto c
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if t&64 == 0 {
		goto b
	}
	l = k
	goto f
a:
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	goto h
}
func Fn10869(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10870(m, e, q, f, l1, l0)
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
	Fn11804(m, P)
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
	Fn10322(m, b, i, l1, l0)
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
	Fn10436(m, c, r, l1, l0)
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
	Fn10436(m, c, 0, l1, l0)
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
func Fn10874(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn11650(m, f)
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
	Fn11804(m, L)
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
	Fn10870(m, e, h, b, l1, l0)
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
	Fn9443(m, c)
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
	Fn10436(m, d, l, l1, l0)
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
	Fn10436(m, d, 0, l1, l0)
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
func Fn10904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, f, r, s, g, c, t, u, v, d, w, x, y, h, z int32
	var i, A, B, j, k, C, D, E, l, n, F, o, G, H, e, b int32
	var I int32
	_, _ = A, D
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = g & 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = *(*int32)(unsafe.Add(a, uint32(f)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+40))
	d = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, s, c, t+g&-2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	if x != 0 {
		goto f
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h != 18 {
		goto g
	}
	if d != c {
		goto h
	}
	A = 25493620
	B = *(*int32)(unsafe.Add(a, _consts[97]))
	j = B - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto i
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if C == 1 {
		o = k
		goto c
	}
	e = k
d:
	b = e
a:
	I = m.G0
	m.G0 = I + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = y
	goto a
c:
	G = Fn10127(m, l0, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	e = G
	goto d
k:
	if d == c {
		goto l
	}
	D = 25493620
	E = *(*int32)(unsafe.Add(a, _consts[97]))
	l = E - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if F != 1 {
		e = n
		goto d
	}
	o = n
	goto c
g:
	if h == 34 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == c {
		goto o
	}
	i = 3
p:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = i
	b = l1 + 28
	goto a
o:
	i = 2
	goto p
h:
	b = l1 + 56
	goto a
i:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
l:
	b = l1 + 56
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, d, l, n, c, o, e, p, g, h, q, r, s, t, i int32
	var f, u, v, b int32
	if l0&65536 != 0 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+25)))
		k = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[99])))
		d = k
	} else {
		d = 0
	}
	if l0&131072 != 0 {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+26)))
		n = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[99])))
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
			p = *(*int32)(unsafe.Add(a, _consts[100]))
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
					s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[99])))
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
								v = *(*int32)(unsafe.Add(a, _consts[100]))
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
func Fn11023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, s, b, f, g, h, t, i, u, j, v, w, x, c, y, z int32
	var k, A, l, B, C, n, o, D, E, F, p, q, G, r, H, I int32
	var d int32
	_, _ = B, E
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + s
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
	Fn11021(m, i, e, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
g:
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	if y != 0 {
		goto h
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if k != 18 {
		goto i
	}
	if c != 0 {
		goto j
	}
	B = 25493620
	C = *(*int32)(unsafe.Add(a, _consts[97]))
	n = C - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto k
	}
l:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if D == 1 {
		r = o
		goto c
	}
	d = o
d:
	return d
b:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = Fn11020(m, v, e, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto g
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = g + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if t == 7 {
		j = h
		goto b
	}
	i = h
	goto f
a:
	return 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z
c:
	H = Fn10127(m, l0, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	goto d
m:
	if c == 0 {
		goto n
	}
	E = 25493620
	F = *(*int32)(unsafe.Add(a, _consts[97]))
	p = F - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto o
	}
p:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if G != 1 {
		d = q
		goto d
	}
	r = q
	goto c
i:
	if k == 34 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto q
	}
	l = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+A)+8)) = l
	return l1 + 28
q:
	l = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11029(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11021(m, i, e, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
g:
	z = *(*int32)(unsafe.Add(a, _consts[42]))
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
	C = 25493620
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	n = D - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto k
	}
l:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if E == 1 {
		r = o
		goto c
	}
	d = o
d:
	return d
b:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	x = Fn11020(m, w, e, l0)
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
	I = Fn10127(m, l0, r)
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
	F = 25493620
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	p = G - 1
	*(*int32)(unsafe.Add(a, _consts[97])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto o
	}
p:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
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
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[97])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k int32
	var l int64
	c = m.G0
	b = c - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	l = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	e = Fn9853(m, b+24, d)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn11874(m, 64, 9037081, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn11459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, n, o, x, g, h, p, y, q, z, A, B, d, r, i int32
	var s, t, j, b, C, c, u, D, k, f, v, E, F, G, H int32
	var l int64
	w = m.G0
	e = w - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, _consts[101]))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if o == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	g = x
	h = o - 1
f:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	y = base.B2i32(p == n)
	if p == n {
		goto g
	}
	if h != 0 {
		g = g + 4
		h = h - 1
		goto f
	}
g:
	q = y
h:
	if q == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	Fn11874(m, 1, 8821243, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = 0
	goto h
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z == 1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, _consts[102]))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 24 <= uint32(r-i) {
		goto k
	}
	s = 40
	t = r - d
	if uint32(t) <= uint32(s) {
		goto l
	}
	j = t
m:
	b = Fn9490(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[102])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	c = b + 16
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = c
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	u = Fn11258(m, l1+44, 8585365, 11)
	a = m.M
	if u != 0 {
		goto n
	}
	k = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	f = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	if f == 3179 {
		goto a
	}
	if f == 0 {
		goto a
	}
	if f == 8496 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(v)+256))
	if E != f {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if F != l1 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = 8496
b:
	m.G0 = e + 16
	return 0
j:
	A = Fn9441(m, 24)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		c = A
		goto d
	}
c:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 24
	c = i
	goto d
l:
	j = s
	goto m
n:
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	k = D
	goto o
}
func Fn11689(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var F, b, q, G, H, h, I, J, K, r, s, t, u, v, w, x int32
	var L, N, c, d, O, i, P, e, Q, j, k, l, n, y, z, A int32
	var o, B, f, g, R, C, p int32
	var D, E float64
	_ = L
	F = m.G0
	b = F - 1104
	m.G0 = b
	q = l1 + 16
	G = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < G {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = 0
	I = Fn11638(m, q, H, b+12, b, h, h, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	switch I - 4 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
e:
	v = 1
	w = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(w) <= uint32(v) {
		goto h
	}
	x = w
i:
	L = Fn11802(m, l0, x, 46, 69, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = Fn28022(m, b+16)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	i = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 534
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(P)
	if l1 == d {
		g = 0
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = base.B2i32(uint32(c) < uint32(e))
	if uint32(c) < uint32(e) {
		goto l
	}
	j = e
m:
	k = 0
	if j == k {
		f = k
		goto c
	}
	l = i
	n = q
	y = j
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if z == A {
		goto o
	}
	f = z - A
c:
	if f != 0 {
		g = f
		goto b
	}
	g = base.B2i32(uint32(e) < uint32(c)) - Q
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	Fn9443(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	C = 0
	p = base.B2i32(C < g) - base.B2i32(g < C)
d:
	m.G0 = b + 1104
	return p
g:
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(l0, E) != 0 {
		goto p
	}
	t = 1
q:
	if base.F64_ne(l0, E) != 0 {
		goto r
	}
	u = 0
s:
	p = u
	goto d
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = base.F64_convert_i32_s(K)
	if base.F64_lt(l0, D) != 0 {
		goto t
	}
	r = 1
u:
	if base.F64_ne(l0, D) != 0 {
		goto v
	}
	s = 0
w:
	p = s
	goto d
a:
	return 0
t:
	r = -1
	goto u
v:
	s = r
	goto w
p:
	t = -1
	goto q
r:
	u = t
	goto s
h:
	x = v
	goto i
j:
	base.MemoryCopy(m, i, b+16, c)
	goto k
l:
	j = c
	goto m
o:
	o = 1
	B = y - o
	if B != 0 {
		l = l + o
		n = n + o
		y = B
		goto n
	}
	f = k
	goto c
}
func Fn11744(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, d, i, s, t, u, j, e, c, k, v, w, x, y, z int32
	var A, B, C, D, E, F, G, l, n, f, o, g, H, p, I, J int32
	var q, r, K int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b <= 0 {
		goto b
	}
	h = b & 3
	if h == 0 {
		goto d
	}
	d = b<<2 - 4
	i = h
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s+d)))
	m.T0[l1].(func(*base.Module, int32))(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = i - 1
	if j != 0 {
		d = d - 4
		i = j
		goto e
	}
	e = b & -4
f:
	if uint32(b) < 4 {
		goto b
	}
	c = e<<2 - 8
	k = e + 4
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v+c+4)))
	m.T0[l1].(func(*base.Module, int32))(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y+c)))
	m.T0[l1].(func(*base.Module, int32))(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(B+c-4)))
	m.T0[l1].(func(*base.Module, int32))(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E+c-8)))
	m.T0[l1].(func(*base.Module, int32))(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = 4
	n = k - l
	if l < n {
		c = c - 16
		k = n
		goto g
	}
b:
	if l2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f <= 0 {
		goto c
	}
	o = f + 1
	g = f<<2 - 4
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(H+g)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if I == 1 {
		goto i
	}
	Fn9443(m, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
j:
	q = 1
	r = o - q
	if uint32(q) < uint32(r) {
		o = r
		g = g - 4
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	return
d:
	e = b
	goto f
a:
	return
i:
	Fn28045(m, p)
	a = m.M
	goto j
}
func Fn11944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, p, d, q, i, r, j, e, s, t, f, u, v, c, w int32
	var x, k, l, y, z, g, n, A, o int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if b == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = j + l2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != 1 {
		goto b
	}
	f = Fn9496(m, b, 1, e, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v & -513
	g = f
c:
	n = g + 16
	if l2 != 0 {
		goto e
	}
f:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(n+e))) = uint8(A)
	o = g
g:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = o
	return 0
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = p
	d = Fn9441(m, l2&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 644245094401
	i = d + 16
	if l2 != 0 {
		goto h
	}
i:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+i))) = uint8(r)
	o = d
	goto g
a:
	return 0
h:
	base.MemoryCopy(m, i, l1, l2)
	goto i
b:
	c = Fn9441(m, e&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 644245094401
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = x + 1
	if k != 0 {
		goto j
	}
k:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		g = c
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z - 1
	g = c
	goto c
j:
	l = 16
	base.MemoryCopy(m, c+l, b+l, k)
	goto k
e:
	base.MemoryCopy(m, j+n, l1, l2)
	goto f
}
func Fn12187(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn12188(m, l0)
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
	p = Fn12188(m, l0)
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
	j = Fn12188(m, l0)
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
func Fn12300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, z, A, i, c, j, B, k, l, d, C, n, b, o, D, p int32
	var E, F, q, G, H, r, s, t, u, v, e, I, f, g, J, K int32
	var w, L, x, y, N, O int32
	h = 0
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < h {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = c + i*20
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		goto f
	}
	k = c
g:
	l = k + 20
	if uint32(l) < uint32(j) {
		goto h
	}
	d = c
i:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		k = d
		goto g
	}
	n = d
j:
	b = n
	o = h
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, p, l2, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto a
	}
	r = q
	s = E
	t = F
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != e {
		goto m
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != t {
		goto n
	}
	if f == s {
		goto a
	}
	g = f
d:
	m.T0[l1].(func(*base.Module, int32, int32, int32))(m, u, l2, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K != 0 {
		r = e
		s = g
		t = v
		goto l
	}
a:
	w = b + 20
	if uint32(j) <= uint32(w) {
		goto o
	}
	x = w
p:
	y = o + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(y) < uint32(N) {
		b = x
		o = y
		goto k
	}
b:
	O = m.G0
	m.G0 = O + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = c
	goto j
h:
	d = l
	goto i
c:
	return
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = I
	goto d
n:
	g = f
	goto d
o:
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = L
	goto p
}
func Fn12521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, i, a, j, k, l, n, o, f, g, p, q, r, s, e, t int32
	var h, u, v, w, x, y, z, A, B, C, c int32
	_, _, _ = p, u, w
	d = 0
	i = m.G0
	a = i - 112
	m.G0 = a
	if l1 == d {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if j != 1 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if k != 18 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	n = Fn12529(m, l0, l, a+108)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n < 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+108))
	if f != 0 {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	p = Fn27984(m, a+48, 50, 8557729, a+32)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
e:
	r = Fn12520(m, l0, a+48, a+108)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r < 0 {
		goto f
	}
	e = 1
g:
	t = *(*int32)(unsafe.Add(b, uint32(a)+108))
	if t != 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	B = Fn12471(m, l0, A, a+48)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	c = B
a:
	m.G0 = a + 112
	return c
b:
	return 0
d:
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = 32770348699510116
	goto e
f:
	c = 0
	goto a
h:
	if e == 1001 {
		goto i
	}
	h = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = h
	w = Fn27984(m, a+48, 50, 8951015, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	y = Fn12520(m, l0, a+48, a+108)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if 0 <= y {
		e = e + 1
		goto g
	}
	c = 0
	goto a
i:
	c = 0
	goto a
j:
	*(*int32)(unsafe.Add(b, uint32(a))) = e
	u = Fn27984(m, a+48, 50, 8950991, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, r, b, s, j, t, k, u, v, l, f, w, x, y, n, o int32
	var z, A, B, C, D, p, E, h, F, G, H, I, d, i, J, q int32
	var K, L, g, N, O, c int32
	_ = K
	e = 0
	r = m.G0
	b = r - 5024
	m.G0 = b
	if l0 == e {
		c = e
		goto b
	}
	if l1 == 0 {
		c = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if s != 15 {
		c = e
		goto b
	}
	j = 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if t != 4 {
		c = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if k != 0 {
		goto e
	}
	f = Fn12863(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f
	if f == 0 {
		goto f
	}
	if f == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = y
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n
	o = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Fn12598(m, z, l0, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		g = o
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto d
	}
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 2
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = Fn12882(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if h == 0 {
		goto i
	}
	H = Fn12858(m, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 1 {
		g = 1
		goto c
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	i = b + 16
	J = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn12599(m, i, 5000, J, 1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	K = Fn12600(m, l0, l1, 505, 2, q, i, d, d, 9314407, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	g = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn12867(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	c = g
b:
	m.G0 = b + 5024
	return c
e:
	u = Fn12858(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		c = j
		goto b
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	c = l
	goto b
a:
	return 0
f:
	Fn12597(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
g:
	n = 0
	goto h
i:
	Fn12597(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = o
	goto c
}
func Fn12706(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12746(m *base.Module, l0 int32) {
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
	R = Fn12398(m, l0)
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
	J = Fn12398(m, l0)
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
func Fn12781(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, A, B, C, n, D, i, o, j, E, F, p, q, G, H int32
	var r, s, I, t, J, K, u, v, L, N, O, P, Q, R, S, T int32
	var U, V, W, w, x, X, b, f, Y, y, Z, aa, z, ab, ac, h int32
	var ad, k, c, d, ae, g, af, ag, ah, ai, aj, ak int32
	_, _, _, _, _, _, _, _, _ = B, G, J, L, O, R, T, ag, aj
	l = 0
	if l1 == l {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A == 2 {
		goto j
	}
	J = Fn12653(m, e, 1, 9300121)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if u == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		goto h
	}
	L = Fn12685(m, e, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn12653(m, e, 1, 9159778)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = Fn12685(m, e, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = Fn12653(m, e, 2, 9285711)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if V&16 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if W != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+40))
	if x == 0 {
		goto i
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if X != 0 {
		goto d
	}
i:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 0
	if b == f {
		g = f
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch Y | 32 - 99 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		g = f
	case 6:
		c = 8631141
		d = b
		goto a
	case 10:
		goto m
	case 11:
		goto n
	case 15:
		goto o
	case 16:
		goto p
	}
c:
	if g == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = Fn12685(m, e, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
q:
	aj = Fn12653(m, e, 1, 9287909)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
f:
	return
j:
	B = Fn12653(m, e, 1, 9356698)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n < -1 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	i = D
	o = n + 2
	j = l
r:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	p = o - j
	if p < i {
		goto s
	}
	q = i
t:
	G = Fn12653(m, E, F*q, l0+24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	s = r + j
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = I + 2
	if s < t {
		i = r
		o = t
		j = s
		goto r
	}
	goto g
b:
	return
s:
	q = p
	goto t
d:
	Fn12782(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto q
a:
	ae = Fn12695(m, d+1, c)
	a = m.M
	g = base.B2i32(ae == 0)
	goto c
e:
	c = k
	d = b
	goto a
p:
	k = 8908739
	goto e
o:
	k = 8401890
	goto e
n:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ac&223 != 79 {
		g = f
		goto c
	}
	h = b + 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch ad | 32 - 104 {
	case 0:
		c = 8771772
		d = h
		goto a
	default:
		g = f
		goto c
	case 10:
		goto u
	case 11:
		goto v
	case 15:
		goto w
	}
m:
	k = 8830215
	goto e
l:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch aa | 32 - 101 {
	case 0:
		goto x
	default:
		g = f
		goto c
	case 4:
		c = 8929616
		d = b + 1
		goto a
	}
k:
	y = b + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Z | 32 - 104 {
	case 0:
		c = 8930898
		d = y
		goto a
	default:
		g = f
		goto c
	case 7:
	}
	c = 8493729
	d = y
	goto a
x:
	z = b + 2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch ab | 32 - 99 {
	case 0:
		c = 8807883
		d = z
		goto a
	default:
		g = f
		goto c
	case 3:
	}
	c = 8619674
	d = z
	goto a
w:
	c = 8630958
	d = h
	goto a
v:
	c = 8868947
	d = h
	goto a
u:
	c = 8773162
	d = h
	goto a
}
func Fn12853(m *base.Module, l0 int32) {
	a := m.M
	var f, w, x, g, y, z, h, i, c, j, k, A, b, l, B, C int32
	var n, D, E, F, G, H, d, o, I, p, J, K, q, L, r, e int32
	var s, N, O, P, t, Q, R, u, S, T, v, U, V, W, X, Y int32
	f = 0
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto d
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h != 0 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		goto h
	}
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if v != 0 {
		goto j
	}
b:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[W].(func(*base.Module, int32))(m, l0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = m.G0
	m.G0 = Y + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[y].(func(*base.Module, int32))(m, g)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto e
	}
a:
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < i {
		goto k
	}
	p = h
l:
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[J].(func(*base.Module, int32))(m, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto g
k:
	c = 0
	j = i
	k = f
m:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = *(*int32)(unsafe.Add(a, uint32(A+c)))
	if b != 0 {
		goto n
	}
	d = j
o:
	o = k + 1
	if o < d {
		c = c + 4
		j = d
		k = o
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = I
	goto l
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if n != 0 {
		goto r
	}
s:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = H
	goto o
p:
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[B].(func(*base.Module, int32))(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto q
r:
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[D].(func(*base.Module, int32))(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto s
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if 0 < L {
		goto t
	}
	u = q
u:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[S].(func(*base.Module, int32))(m, u)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
t:
	r = 0
	e = r
	s = r
v:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	O = *(*int32)(unsafe.Add(a, uint32(N+e)))
	Fn12859(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	t = s + 1
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t < Q {
		e = e + 4
		s = t
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = R
	goto u
j:
	U = *(*int32)(unsafe.Add(a, _consts[5]))
	m.T0[U].(func(*base.Module, int32))(m, v)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, g, o, B, h, p, b, C, D, E, F, G, H, I, q int32
	var r, J, i, d, K, L, N, j, s, O, k, t, c, P, Q, R int32
	var S, T, U, V, u, v, W, l, n, X, w, x, Y, e, Z, y int32
	var aa, f, ab int32
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto k
	}
	if l0 == 0 {
		goto e
	}
	if l2 == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if o <= 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	h = B
	p = o
l:
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != l1 {
		goto a
	}
	switch l1 - 4 {
	case 0, 1:
		goto m
	default:
		f = 0
	case 12:
		goto n
	case 13:
		goto o
	}
c:
	ab = m.G0
	m.G0 = ab + 32
	return f
k:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 0
	goto c
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J | 1
	i = r
p:
	d = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if d == 0 {
		goto i
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if K&1 != 0 {
		goto i
	}
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < 0 {
		goto q
	}
	if d == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if j == 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if s <= 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O
	t = s
r:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P != l1 {
		goto b
	}
	switch l1 - 4 {
	case 0, 1:
		goto s
	default:
		e = 0
	case 12:
		goto t
	case 13:
		goto u
	}
d:
	Z = m.G0
	m.G0 = Z + 32
	if e != 0 {
		f = e
		goto c
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y != 0 {
		i = y
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa ^ 1
	goto e
a:
	q = p - 1
	if q != 0 {
		h = h + 4
		p = q
		goto l
	}
	goto g
n:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != l2 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I == l3 {
		f = b
		goto c
	}
	goto a
o:
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if F != l2 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if G != l3 {
		goto a
	}
	f = b
	goto c
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != l2 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E != l3 {
		goto a
	}
	f = b
	goto c
q:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = 0
	goto d
h:
	v = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if v == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W | 1
	l = v
v:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if n == 0 {
		goto j
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if X&1 != 0 {
		goto j
	}
	w = Fn13036(m, n, l1, l2, l3)
	a = m.M
	if w != 0 {
		e = w
		goto d
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if x != 0 {
		l = x
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y ^ 1
	goto f
b:
	u = t - 1
	if u != 0 {
		k = k + 4
		t = u
		goto r
	}
	goto h
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U != l2 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if V == l3 {
		e = c
		goto d
	}
	goto b
u:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if S != l2 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if T != l3 {
		goto b
	}
	e = c
	goto d
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != l2 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if R != l3 {
		goto b
	}
	e = c
	goto d
}
func Fn13113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	y = 9003429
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
	Fn13006(m, b+12, l0, f)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = Fn12703(m, ab, 8467251)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	J = Fn12703(m, I, 9344683)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	v = 3004
	j = 0
	Fn12997(m, l0, 2, v, f, j, J, l3, j, j, j)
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
	af = *(*int32)(unsafe.Add(a, _consts[5]))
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
	Fn13006(m, b+8, l0, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = Fn12703(m, U, 8467133)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	G = Fn12703(m, F, 9344683)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	u = 3004
	g = 0
	Fn12997(m, l0, 2, u, f, g, G, g, g, g, g)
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
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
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
func Fn13377(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, s, t, u, v, e, w, j, x, f, y, k, l, n, g, z int32
	var h, i, A, o, p, q, r, B, C, D, E, F, G, H, I, J int32
	var K, b, L, N, O, c int32
	d = 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	switch s {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	Fn13375(m, l0, -2, 8453032)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return -1
i:
	return c
b:
	goto i
d:
	b = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L != 0 {
		c = b
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if N == 0 {
		d = b
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if O != 0 {
		d = b
		goto c
	}
	c = b
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = I << 1
	J = Fn13378(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == -1 {
		c = -1
		goto b
	}
	goto d
g:
	e = 0
	*(*int32)(unsafe.Add(a, _consts[6])) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = w << 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f = d
j:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = 1073741824
	l = j - f
	if uint32(k) <= uint32(l) {
		goto k
	}
	n = l
l:
	g = Fn12026(m, y, f+x, n)
	a = m.M
	if 0 < g {
		goto m
	}
	if g < 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	return 0
f:
	t = Fn13379(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		c = -1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if v != 0 {
		goto d
	}
	return 0
a:
	return 0
k:
	n = k
	goto l
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = z + g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if uint32(h) < uint32(j) {
		f = h
		goto j
	}
	goto e
n:
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	if i == 6 {
		goto o
	}
p:
	o = *(*int32)(unsafe.Add(a, _consts[69]))
	if o == 0 {
		goto q
	}
	q = o
r:
	if uint32(i) <= 76 {
		goto s
	}
	r = 0
t:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[70]))))
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	D = Fn27883(m, B+24459168, C)
	a = m.M
	Fn13375(m, l0, -1, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return -1
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A != 0 {
		goto e
	}
	goto p
q:
	p = 25711880
	*(*int32)(unsafe.Add(a, _consts[69])) = p
	q = p
	goto r
s:
	r = i
	goto t
}
func Fn13519(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, s, d, e, t, f, g, h, u, i, v, j, w, x, k int32
	var l, y, c, n, z, A, o, p, q, B, C int32
	var D int64
	if l0 == 0 {
		goto c
	}
	b = Fn15906(m, 56, 8982989, 82)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(s)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = Fn15922(m, v, i*6, 8982989, 98)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	if j == 0 {
		goto b
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(x)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto h
	}
i:
	D = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if o == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	q = Fn15922(m, o, p, 8982989, 118)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	if q == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	Fn13516(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
d:
	e = Fn15919(m, d, 8982989, 87)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto b
	}
	goto e
f:
	h = Fn15922(m, g, f, 8982989, 93)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	if h == 0 {
		goto b
	}
	goto g
h:
	l = Fn16509(m, k, 9077, 9074)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	if l == 0 {
		goto b
	}
	goto i
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n + 1
	if base.B2i32(0 < n) == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	goto k
l:
	return b
}
func Fn13725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	Fn15027(m, 8989007, 3594, 8536782)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	u = 0
	Fn15028(m, 20, 118, u, u)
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
	z = Fn13711(m, l0, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z == 0 {
		goto l
	}
	J = int64(*(*uint16)(unsafe.Add(a, uint32(e))))
	B = Fn15949(m, l1, J, 2)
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
func Fn14012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	Fn15027(m, 8976964, 953, 8848360)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 236, b, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 24
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9378
	return 1
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9377
	return 1
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 67
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9376
	return 1
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9375
	return 1
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9374
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9373
	return 1
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return 1
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9372
	return 1
b:
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = 9371
	return d
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+116))
	k = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 257
	if k&8 != 0 {
		goto l
	}
	c = 9370
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return 1
a:
	return 0
l:
	c = 9369
	goto m
}
func Fn14174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, v, n, g, o, w, h, e, x, p, i, q, r, y, s, z int32
	var t, A, c, j, f, k, l, u, B, b int32
	d = 0
	if l1 < d {
		b = d
		goto a
	}
	if l0 == 0 {
		b = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v & -16
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(uint32(l1) >> 3)
	if g < n {
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = g + 1
	e = Fn15909(m, w, n, h, 8979298, 165)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if e == 0 {
		b = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = h - p
	if i <= 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryFill(m, e+p, int32(0), i)
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	q = e
f:
	r = q + g
	y = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	s = l1 & 7
	z = y&(int32(-129)>>(uint(s)%32)) | int32(base.Ui32(int32(128))>>(uint(s)%32))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(z)
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 0 {
		b = 1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = t - 1
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	if j == 0 {
		goto h
	}
	k = j & (0 - j)
	if k&15 != 0 {
		goto i
	}
	l = 7
j:
	if k&51 != 0 {
		goto k
	}
	u = l
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u - base.B2i32(k&85 != 0) | B&-16 | 8
	b = 1
a:
	return b
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		q = o
		goto f
	}
	goto d
e:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	f = 1
	if f < c+f {
		c = c - f
		goto g
	}
	b = f
	goto a
i:
	l = 3
	goto j
k:
	u = l - 2
	goto l
}
func Fn14438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, x, b, y, d, j, z, e, p, k, q, r, f, l, s, A int32
	var g, t, B, h, n, u, v, w, C, i, c int32
	o = 0
	x = m.G0
	b = x - 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if y != 0 {
		c = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		c = o
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == l1 {
		goto b
	}
	e = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e ^ -1
	p = 1
	k = e & p
	if d < 2 {
		c = k
		goto a
	}
	if d != 2 {
		goto d
	}
	v = k
	w = p
e:
	C = *(*int32)(unsafe.Add(a, uint32(j+w<<2)))
	if C != 0 {
		goto f
	}
	i = -1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i ^ -1
	c = i & v
a:
	return c
b:
	e = -1
	goto c
d:
	q = 1
	r = d - q
	f = j + 8
	l = 0
	s = k
h:
	A = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if A != 0 {
		goto i
	}
	g = -1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	t = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g ^ t
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B != 0 {
		goto k
	}
	h = t
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h ^ -1
	n = h & (s & g)
	u = l + 2
	if r&-2 != u {
		f = f + 8
		l = u
		s = n
		goto h
	}
	if r&q == 0 {
		c = n
		goto a
	}
	v = n
	w = l + 3
	goto e
i:
	g = 0
	goto j
k:
	h = 0
	goto l
f:
	i = 0
	goto g
}
func Fn14491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14384(m, l2)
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
	o = Fn14386(m, l2)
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
	dL = Fn14412(m, h, s)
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
	dU = Fn14412(m, o, s)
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
	Fn14492(m, dW, dX, i, dY)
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
	dI = Fn14386(m, l2)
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
	Fn14492(m, dN, dO, i, r)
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
	dP = Fn14412(m, o, int32(4)<<(uint(bu)%32))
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
	Fn14493(m, dR, dS, i, dT)
	a = m.M
	goto c
D:
	dZ = Fn14411(m, l0, h)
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
func Fn14502(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn15909(m, z, k, e, 8979752, 132)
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
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979752, 125, 8689633)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 7, 524550, n, n)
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
	b = Fn15905(m, e, 8979752, 60)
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
	Fn15915(m, f, g, 8979752, 64)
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
func Fn14735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, j, k, b, c, p, q, r, s, t, u, v, w, l int32
	var g, e, f, n, x, y, o int32
	h = 0
	if l0 == h {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	i = 82
	if uint32(i) <= uint32(l1) {
		goto b
	}
	d = l1
c:
	j = 3
	k = d & j
	if uint32(j) <= uint32(d-1) {
		goto d
	}
	g = h
e:
	e = g<<4 + 23352544
	f = l0 + g<<3
	n = k
f:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	y = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f+4))) = y
	o = n - 1
	if o != 0 {
		e = e + 16
		f = f + 8
		n = o
		goto f
	}
a:
	return 82
b:
	d = i
	goto c
d:
	b = 0
	c = l0
g:
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = p
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	l = b - -64
	if d<<4&-64 != l {
		b = l
		c = c + 32
		goto g
	}
	if k == 0 {
		goto a
	}
	g = d & -4
	goto e
}
func Fn14941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn14384(m, l2)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	b = Fn14386(m, l2)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	e = Fn14386(m, l2)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	Fn15027(m, 8982627, 1438, 8543237)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	N = 0
	Fn15028(m, 16, 524291, N, N)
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
	ac = Fn15030(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = Fn14748(m, b, ae, l2)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ag = Fn15031(m)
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
func Fn15259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, bm, bn, bo, bp, bq, br, i, n, o, p, bs, aj, bt, q int32
	var j, ak, al, am, r, an, ao, s, t, ap, aq, u, v, ar, w, x int32
	var as, y, z, at, au, av, aw, ax, ay, az, aA, bu, A, aB, aC, B int32
	var aD, C, D, aE, E, F, aF, G, H, aG, aH, I, bv, aI, bw, bx int32
	var c, J, K, by, aJ, bz, L, k, aK, aL, aM, N, aN, aO, O, P int32
	var aP, aQ, Q, R, aR, S, T, aS, U, V, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, bA, W, a1, a2, X, a3, Y, Z, a4, aa, ab, a5, ac, ad int32
	var a6, a7, ae, a8, d, bB, bC, a9, bD, bE, ba, af, e, bb, bc, bd int32
	var bF, be, ag, f, ah, bf, bg, bG, bH, bh, bi, bj, bk, bl, l, bI int32
	var bJ, ai, bK, g int32
	h = m.G0
	b = h + -64
	m.G0 = b
	if l2 == 0 {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	bn = Fn14316(m, l0, l3, 128)
	a = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	if bn == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if bp == 0 {
		goto i
	}
	if bm != 0 {
		goto j
	}
	i = 9357320
k:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = o - 1
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if bs&4 != 0 {
		goto l
	}
	if o == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(bu+p<<2)))
	aB = 0
	aC = 16
	B = int32(uint32(A) >> (uint(aC) % 32))
	if B != 0 {
		goto n
	}
	aD = aB
o:
	if B != 0 {
		goto p
	}
	C = A
q:
	D = int32(uint32(C) >> 8)
	if D != 0 {
		goto r
	}
	aE = 0
s:
	if D != 0 {
		goto t
	}
	E = C
u:
	F = int32(uint32(E) >> 4)
	if F != 0 {
		goto v
	}
	aF = 0
w:
	if F != 0 {
		goto x
	}
	G = E
y:
	H = int32(uint32(G) >> 2)
	if H != 0 {
		goto z
	}
	aG = 0
A:
	if H != 0 {
		goto B
	}
	aH = G
C:
	I = p<<5 | base.B2i32(A != aB) | aD | aE | aF | aG + base.B2i32(1 < uint32(aH))
d:
	if I <= 32 {
		goto D
	}
	c = 0
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = J - 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if by&4 != 0 {
		goto E
	}
	if J == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = *(*int32)(unsafe.Add(a, uint32(bA+K<<2)))
	a1 = 0
	a2 = 16
	X = int32(uint32(W) >> (uint(a2) % 32))
	if X != 0 {
		goto G
	}
	a3 = a1
H:
	if X != 0 {
		goto I
	}
	Y = W
J:
	Z = int32(uint32(Y) >> 8)
	if Z != 0 {
		goto K
	}
	a4 = 0
L:
	if Z != 0 {
		goto M
	}
	aa = Y
N:
	ab = int32(uint32(aa) >> 4)
	if ab != 0 {
		goto O
	}
	a5 = 0
P:
	if ab != 0 {
		goto Q
	}
	ac = aa
R:
	ad = int32(uint32(ac) >> 2)
	if ad != 0 {
		goto S
	}
	a6 = 0
T:
	if ad != 0 {
		goto U
	}
	a7 = ac
V:
	ae = K<<5 | base.B2i32(W != a1) | a3 | a4 | a5 | a6 + base.B2i32(1 < uint32(a7))
e:
	a8 = base.I32_div_s(ae+7, int32(8))
	d = Fn15905(m, a8, 8974205, 75)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if d == 0 {
		ai = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bC == 45 {
		goto W
	}
	a9 = 9357320
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	bD = Fn14335(m, l0, 9309833, h+-32)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	if bD <= 0 {
		ai = c
		goto f
	}
	ba = 0
	af = Fn14403(m, l2)
	a = m.M
	e = base.I32_div_s(af+7, int32(8))
	bb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bb == ba {
		goto Y
	}
	if uint32(af+14) < 15 {
		goto Z
	}
	bc = 1
	bd = 0
	bF = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	be = 2
	ag = bd - bF<<(uint(be)%32)
	f = bd
	ah = e
	bf = ba
aa:
	bg = 31
	bG = *(*int32)(unsafe.Add(a, uint32(l2)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+f&-4)))
	bh = 255
	bi = ag >> (uint(bg) % 32) & int32(uint32(bH)>>(uint(f<<3)%32)) & bh
	bj = bi + bf
	*(*uint8)(unsafe.Add(a, uint32(ah+(d-bc)))) = uint8(bj)
	bk = 1
	bl = ah - bk
	if bl != 0 {
		ag = ag + bk
		f = int32(uint32(f+(bc-bb<<(uint(be)%32)))>>(uint(bg)%32)) + f
		ah = bl
		bf = base.B2i32(uint32(bj&bh) < uint32(bi))
		goto aa
	}
ab:
	l = e
c:
	bI = Fn15258(m, l0, d, l, l3+4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ai = bI
f:
	Fn15910(m, d, a8, 8974205, 88)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	g = ai
b:
	m.G0 = b - -64
	return g
g:
	g = 1
	goto b
a:
	return 0
h:
	g = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	bq = Fn14335(m, l0, 9339609, h+-16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	g = base.B2i32(0 < bq)
	goto b
j:
	i = 9227324
	goto k
l:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < aj {
		goto ac
	}
	az = n
ad:
	if o != 0 {
		goto ae
	}
	aA = 0
af:
	I = aA
	goto d
ac:
	bt = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = bt
	j = p
	ak = n
	al = aj
	am = n
ag:
	if j != 0 {
		goto ah
	}
	r = -1
ai:
	an = 0
	ao = 16
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	t = int32(uint32(s) >> (uint(ao) % 32))
	if t != 0 {
		goto aj
	}
	ap = an
ak:
	aq = 0
	if t != 0 {
		goto al
	}
	u = s
am:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto an
	}
	ar = aq
ao:
	if v != 0 {
		goto ap
	}
	w = u
aq:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto ar
	}
	as = 0
as:
	if x != 0 {
		goto at
	}
	y = w
au:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto av
	}
	at = 0
aw:
	if z != 0 {
		goto ax
	}
	au = y
ay:
	if j != 0 {
		goto az
	}
	av = ap | base.B2i32(s != aq) | ar | as | at + base.B2i32(1 < uint32(au))
aA:
	aw = (r^-1)&32 + ak + av
	ax = 1
	ay = al - ax
	if ay != 0 {
		q = q + 4
		j = j - ax
		ak = aw
		al = ay
		am = r
		goto ag
	}
	az = aw
	goto ad
ah:
	r = am
	goto ai
aj:
	ap = ao
	goto ak
al:
	u = t
	goto am
an:
	ar = 8
	goto ao
ap:
	w = v
	goto aq
ar:
	as = 4
	goto as
at:
	y = x
	goto au
av:
	at = 2
	goto aw
ax:
	au = z
	goto ay
az:
	av = an
	goto aA
ae:
	aA = az
	goto af
m:
	I = 0
	goto d
n:
	aD = aC
	goto o
p:
	C = B
	goto q
r:
	aE = 8
	goto s
t:
	E = D
	goto u
v:
	aF = 4
	goto w
x:
	G = F
	goto y
z:
	aG = 2
	goto A
B:
	aH = H
	goto C
D:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	aI = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(h+-48))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	bw = Fn14335(m, l0, 9344979, b)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	g = base.B2i32(0 < bw)
	goto b
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < aJ {
		goto aB
	}
	aZ = c
aC:
	if J != 0 {
		goto aD
	}
	a0 = 0
aE:
	ae = a0
	goto e
aB:
	bz = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = bz
	k = K
	aK = c
	aL = aJ
	aM = c
aF:
	if k != 0 {
		goto aG
	}
	N = -1
aH:
	aN = 0
	aO = 16
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	P = int32(uint32(O) >> (uint(aO) % 32))
	if P != 0 {
		goto aI
	}
	aP = aN
aJ:
	aQ = 0
	if P != 0 {
		goto aK
	}
	Q = O
aL:
	R = int32(uint32(Q) >> 8)
	if R != 0 {
		goto aM
	}
	aR = aQ
aN:
	if R != 0 {
		goto aO
	}
	S = Q
aP:
	T = int32(uint32(S) >> 4)
	if T != 0 {
		goto aQ
	}
	aS = 0
aR:
	if T != 0 {
		goto aS
	}
	U = S
aT:
	V = int32(uint32(U) >> 2)
	if V != 0 {
		goto aU
	}
	aT = 0
aV:
	if V != 0 {
		goto aW
	}
	aU = U
aX:
	if k != 0 {
		goto aY
	}
	aV = aP | base.B2i32(O != aQ) | aR | aS | aT + base.B2i32(1 < uint32(aU))
aZ:
	aW = (N^-1)&32 + aK + aV
	aX = 1
	aY = aL - aX
	if aY != 0 {
		L = L + 4
		k = k - aX
		aK = aW
		aL = aY
		aM = N
		goto aF
	}
	aZ = aW
	goto aC
aG:
	N = aM
	goto aH
aI:
	aP = aO
	goto aJ
aK:
	Q = P
	goto aL
aM:
	aR = 8
	goto aN
aO:
	S = R
	goto aP
aQ:
	aS = 4
	goto aR
aS:
	U = T
	goto aT
aU:
	aT = 2
	goto aV
aW:
	aU = V
	goto aX
aY:
	aV = aN
	goto aZ
aD:
	a0 = aZ
	goto aE
F:
	ae = 0
	goto e
G:
	a3 = a2
	goto H
I:
	Y = X
	goto J
K:
	a4 = 8
	goto L
M:
	aa = Z
	goto N
O:
	a5 = 4
	goto P
Q:
	ac = ab
	goto R
S:
	a6 = 2
	goto T
U:
	a7 = ad
	goto V
W:
	a9 = 9238251
	goto X
Y:
	if uint32(af+14) < 15 {
		goto a0
	}
	if e == 0 {
		goto ab
	}
	base.MemoryFill(m, d, int32(0), e)
	l = e
	goto c
a0:
	l = 0
	goto c
Z:
	l = 0
	goto c
}
func Fn15282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, t, c, u, l, v, g, h, n, i, w, d, x, y, o, z int32
	var p, q, r, A, B, e, C, D, E, F, G, H, s, I, J, K int32
	var L, N, O, b, P, Q, j, R, k int32
	f = 0
	t = m.G0
	c = t - 32
	m.G0 = c
	if l3 == 2 {
		goto e
	}
	if l3 != 0 {
		l = f
		goto c
	}
	g = f
	h = f
	n = 0
f:
	i = 786690
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		b = i
		goto b
	}
	if base.B2i32(g == 0)&base.B2i32(l3 == 2) != 0 {
		b = i
		goto b
	}
	if n&base.B2i32(h == 0) != 0 {
		b = i
		goto b
	}
	d = 524295
	x = Fn14316(m, l0, l2, 128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		b = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o == 0 {
		goto g
	}
	z = Fn14403(m, o)
	a = m.M
	p = z
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if l3 == 1 {
		goto i
	}
	q = 8517666
j:
	if l3 == 2 {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	A = Fn14335(m, l0, 9345199, c+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		b = d
		goto b
	}
	e = l2 + 4
	C = Fn15259(m, l0, 9158276, g, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = d
		goto b
	}
	E = Fn15259(m, l0, 9158289, h, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = d
		goto b
	}
	G = Fn15769(m, l0, l1+8, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		b = d
		goto b
	}
	s = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if I == 0 {
		k = s
		goto d
	}
	J = Fn14316(m, l0, e, 128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		b = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	N = Fn14335(m, l0, 9307591, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if 0 < N {
		k = s
		goto d
	}
	b = d
b:
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8983707, 297, 8457155)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 5, b, j, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	k = j
d:
	m.G0 = c + 32
	return k
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	g = l
	h = v
	n = 1
	goto f
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	l = u
	goto c
a:
	return 0
g:
	p = -1
	goto h
i:
	q = 8411323
	goto j
k:
	r = 8411308
	goto l
}
func Fn15514(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, g, c, d, l, e, n, f, o, h, p, q, r, s int32
	var t, u, v, w, x int32
	var y, z, A, B, C, D, i, E, F int64
	j = m.G0
	b = j - 160
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = 8507953
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8507853
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	y = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = z
	e = b + 12
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = 8397636
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	f = b + 12
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 144
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = 8773900
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = D
	h = b + 12
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	i = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(h))) = i
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	E = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	s = Fn15537(m, q, r, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = x
a:
	m.G0 = b + 160
	return
b:
	return
}
func Fn15829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, n, o, p, q, g, r, h, c, s, i, j, e, b int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, f int32
	d = 0
	if l0 != 0 {
		b = l0
		goto b
	}
	k = Fn16111(m, 25698644, 10089)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[112]))
	if n == 0 {
		c = d
		goto a
	}
	o = Fn16111(m, 25698652, 10090)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	if q == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[114]))
	if uint32(g) <= 255 {
		goto e
	}
	h = 0
f:
	c = h
a:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[115])))
	i = s & 1
	if i != 0 {
		goto g
	}
	j = c
h:
	if c != 0 {
		goto i
	}
	e = j
j:
	if c != 0 {
		b = e
		goto b
	}
	if i == 0 {
		f = d
		goto d
	}
	b = e
b:
	switch l1 {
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
	case 5:
		goto p
	case 6:
		goto q
	default:
		f = d
	case 10:
		goto r
	case 11:
		goto s
	case 12:
		goto t
	case 14:
		goto u
	case 15:
		goto v
	case 16:
		goto w
	case 17:
		goto x
	case 18:
		goto y
	case 20:
		goto z
	case 21:
		goto A
	case 22:
		goto B
	case 23:
		goto C
	}
d:
	return f
c:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[116])))
	h = r
	goto f
g:
	j = 25698476
	goto h
i:
	e = c
	goto j
C:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = K
	goto d
A:
	return b + 152
B:
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	return J
t:
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	return I
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	return H
r:
	G = *(*int32)(unsafe.Add(a, uint32(b)+136))
	return G
z:
	F = *(*int32)(unsafe.Add(a, uint32(b)+132))
	return F
s:
	E = *(*int32)(unsafe.Add(a, uint32(b)+128))
	return E
y:
	D = *(*int32)(unsafe.Add(a, uint32(b)+124))
	return D
x:
	C = *(*int32)(unsafe.Add(a, uint32(b)+120))
	return C
w:
	B = *(*int32)(unsafe.Add(a, uint32(b)+116))
	return B
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	return A
p:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	return z
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	return y
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	return x
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	return w
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	return v
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	return u
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	return t
}
func Fn15949(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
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
	y = Fn15935(m, l0, l2, e+12)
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
func Fn15962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ai, aj, ak, al, e, f, g, am, D, an, h, c, E, F, G, i int32
	var H, I, j, k, J, K, l, n, L, o, p, N, q, r, O, P int32
	var Q, R, S, T, U, V, ao, s, W, X, t, Y, u, v, Z, w int32
	var x, aa, y, z, ab, ac, d, ap, aq, ad, ar, as, at, au, ae, av int32
	var af, ag, aw, A, B, b, ax, C, ay, az, aA, aB, aC, aD, ah int32
	if l2 != 0 {
		goto d
	}
	A = l3
	B = 0
e:
	b = Fn15906(m, 40, 8987332, 55)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	ah = 0
g:
	return ah
d:
	if l4 != 2 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if base.B2i32(ai != 0) == 0 {
		goto b
	}
	Fn15026(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn15027(m, 8987332, 265, 9076109)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn15028(m, 15, 524556, 9061293, 0)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	return 0
b:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	g = f - 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if am&4 != 0 {
		goto h
	}
	if f == 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = *(*int32)(unsafe.Add(a, uint32(ao+g<<2)))
	W = 0
	X = 16
	t = int32(uint32(s) >> (uint(X) % 32))
	if t != 0 {
		goto j
	}
	Y = W
k:
	if t != 0 {
		goto l
	}
	u = s
m:
	v = int32(uint32(u) >> 8)
	if v != 0 {
		goto n
	}
	Z = 0
o:
	if v != 0 {
		goto p
	}
	w = u
q:
	x = int32(uint32(w) >> 4)
	if x != 0 {
		goto r
	}
	aa = 0
s:
	if x != 0 {
		goto t
	}
	y = w
u:
	z = int32(uint32(y) >> 2)
	if z != 0 {
		goto v
	}
	ab = 0
w:
	if z != 0 {
		goto x
	}
	ac = y
y:
	d = g<<5 | base.B2i32(s != W) | Y | Z | aa | ab + base.B2i32(1 < uint32(ac))
c:
	if d <= -15 {
		goto z
	}
	as = base.I32_div_s(d+7, int32(8))
	if uint32(l3) < uint32(as) {
		goto A
	}
	af = 1
	if uint32(l3) <= uint32(af) {
		goto B
	}
	ag = l3
C:
	aw = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	A = ag
	B = base.B2i32(aw&8 == 8)
	goto e
a:
	return 0
h:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 0 < D {
		goto D
	}
	U = e
E:
	if f != 0 {
		goto F
	}
	V = 0
G:
	d = V
	goto c
D:
	an = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = an
	c = g
	E = e
	F = D
	G = e
H:
	if c != 0 {
		goto I
	}
	i = -1
J:
	H = 0
	I = 16
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	k = int32(uint32(j) >> (uint(I) % 32))
	if k != 0 {
		goto K
	}
	J = H
L:
	K = 0
	if k != 0 {
		goto M
	}
	l = j
N:
	n = int32(uint32(l) >> 8)
	if n != 0 {
		goto O
	}
	L = K
P:
	if n != 0 {
		goto Q
	}
	o = l
R:
	p = int32(uint32(o) >> 4)
	if p != 0 {
		goto S
	}
	N = 0
T:
	if p != 0 {
		goto U
	}
	q = o
V:
	r = int32(uint32(q) >> 2)
	if r != 0 {
		goto W
	}
	O = 0
X:
	if r != 0 {
		goto Y
	}
	P = q
Z:
	if c != 0 {
		goto aa
	}
	Q = J | base.B2i32(j != K) | L | N | O + base.B2i32(1 < uint32(P))
ab:
	R = (i^-1)&32 + E + Q
	S = 1
	T = F - S
	if T != 0 {
		h = h + 4
		c = c - S
		E = R
		F = T
		G = i
		goto H
	}
	U = R
	goto E
I:
	i = G
	goto J
K:
	J = I
	goto L
M:
	l = k
	goto N
O:
	L = 8
	goto P
Q:
	o = n
	goto R
S:
	N = 4
	goto T
U:
	q = p
	goto V
W:
	O = 2
	goto X
Y:
	P = r
	goto Z
aa:
	Q = H
	goto ab
F:
	V = U
	goto G
i:
	d = 0
	goto c
j:
	Y = X
	goto k
l:
	u = t
	goto m
n:
	Z = 8
	goto o
p:
	w = v
	goto q
r:
	aa = 4
	goto s
t:
	y = x
	goto u
v:
	ab = 2
	goto w
x:
	ac = z
	goto y
z:
	Fn15026(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn15027(m, 8987332, 272, 9076109)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ad = 0
	Fn15028(m, 15, 115, ad, ad)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return 0
A:
	Fn15026(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn15027(m, 8987332, 276, 9076109)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ae = 0
	Fn15028(m, 15, 116, ae, ae)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	return 0
B:
	ag = af
	goto C
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	C = int32(uint32(A+7) >> 3)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	if B != 0 {
		goto ac
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = az + C
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = Fn16524(m, aA, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	if aB <= 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	ah = 1
	goto g
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ay + C
	goto ad
ae:
	Fn15908(m, b, 8987332, 68)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 0
}
func Fn15977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8978721, 227, 8458936)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 15, 124, n, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	return 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Fn15984(m, c, z, l1, l2)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8978721, 156, 8608522)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 15, 126, l, l)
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
func Fn16657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, k, l, n, o, p, d, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	_, _, _, _, _ = h, k, o, s, A
	e = m.G0
	b = e - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < g {
		goto f
	}
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < j {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 < n {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto l
	}
m:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 0 < r {
		goto n
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 0 < v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 0 < w {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if 0 < x {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if 0 < z {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	A = Fn14335(m, l2, 9337489, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
a:
	m.G0 = b + 80
	return 1
d:
	Fn16649(m, l2, c, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	h = Fn14335(m, l2, 9308870, b - -64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	k = Fn14335(m, l2, 9308929, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	o = Fn14335(m, l2, 9328619, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto k
l:
	Fn16650(m, l2, 8523915, d, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	s = Fn14335(m, l2, 9308897, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn16871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, R, d, v, w, S, x, y, T, U, h, e, z, b, V, j int32
	var A, B, W, X, l, C, r, Y, Z, D, i, E, aa, ab, n, s int32
	var ac, ad, F, k, G, ae, af, o, H, t, ag, I, ah, J, K, p int32
	var ai, aj, q, L, u, ak, c, N, O, P, Q, f int32
	var al, am int64
	g = 0
	R = m.G0
	d = R - 32
	m.G0 = d
	v = 58
	w = Fn28014(m, l1, v)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if S == v {
		goto j
	}
	x = g
k:
	if x != 0 {
		goto l
	}
	b = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	j = l1
	A = b
	B = V
m:
	W = Fn15866(m, base.I32_extend8_s(B))
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	l = X + A*10 - 48
	if 255 < uint32(l) {
		c = b
		goto a
	}
	C = j + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if r == 0 {
		goto d
	}
	if r == 46 {
		goto d
	}
	if l != 0 {
		j = C
		A = l
		B = r
		goto m
	}
	c = b
a:
	if c != 0 {
		goto n
	}
	N = b
o:
	f = N
b:
	m.G0 = d + 32
	return f
e:
	al = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	f = 16
	goto b
c:
	if e < 0 {
		goto e
	}
	if e != 0 {
		goto p
	}
q:
	O = l0 + e
	P = 16 - h
	if P != 0 {
		goto r
	}
s:
	if h == e {
		goto f
	}
	Q = h - e
	if Q == 0 {
		goto f
	}
	base.MemoryCopy(m, O-h+16, d+4+e, Q)
f:
	f = 16
	goto b
j:
	x = w
	goto k
l:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = -4294967296
	T = Fn14712(m, l1, 58, y, 10700, d+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto t
	}
	if T == 0 {
		f = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if e == -1 {
		goto u
	}
	if h == 16 {
		f = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if 3 < z {
		f = g
		goto b
	}
	switch z - 2 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
	if e == 0 {
		f = g
		goto b
	}
	if h == e {
		f = g
		goto b
	}
	goto c
t:
	return 0
u:
	if h != 16 {
		f = g
		goto b
	}
	goto e
w:
	if h <= 0 {
		goto c
	}
	f = g
	goto b
v:
	if e == 0 {
		goto c
	}
	if h == e {
		goto c
	}
	f = g
	goto b
x:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	if Y != 46 {
		c = b
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(j+2))))
	D = 0
	i = j + 4
	E = Z
y:
	aa = Fn15866(m, base.I32_extend8_s(E))
	a = m.M
	if aa == 0 {
		c = b
		goto a
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(i-2))))
	n = ab + D*10 - 48
	if 255 < uint32(n) {
		c = b
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	if s == 0 {
		goto g
	}
	if s == 46 {
		goto g
	}
	if n != 0 {
		D = n
		i = i + 1
		E = s
		goto y
	}
	c = b
	goto a
d:
	goto x
z:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(n)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i-1))))
	if ac != 46 {
		c = b
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = 0
	k = i
	G = ad
A:
	ae = Fn15866(m, base.I32_extend8_s(G))
	a = m.M
	if ae == 0 {
		c = b
		goto a
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	o = af + F*10 - 48
	if 255 < uint32(o) {
		c = b
		goto a
	}
	H = k + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if t == 0 {
		goto h
	}
	if t == 46 {
		goto h
	}
	if o != 0 {
		F = o
		k = H
		G = t
		goto A
	}
	c = b
	goto a
g:
	goto z
B:
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(o)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if ag != 46 {
		c = b
		goto a
	}
	I = k + 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = 0
	K = ah
	p = I
C:
	ai = Fn15866(m, base.I32_extend8_s(K))
	a = m.M
	if ai == 0 {
		c = b
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	q = aj + J*10 - 48
	if 255 < uint32(q) {
		c = b
		goto a
	}
	L = p + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if u == 0 {
		goto i
	}
	if u == 46 {
		goto i
	}
	if q != 0 {
		J = q
		K = u
		p = L
		goto C
	}
	c = b
	goto a
h:
	goto B
D:
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(q)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	c = base.B2i32(ak == 0)
	goto a
i:
	goto D
n:
	N = 4
	goto o
p:
	base.MemoryCopy(m, l0, d+4, e)
	goto q
r:
	base.MemoryFill(m, O, int32(0), P)
	goto s
}
func Fn17270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = Fn17272(m, l0, l2, l1, l3)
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
	w = Fn17271(m, l0, c, c, c)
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
	z = Fn17272(m, l0, d, d, d)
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
	i = Fn15907(m, I, h, 8974973, 129)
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
	Fn15908(m, G, 8974973, 119)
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
	Q = Fn17271(m, l0, l2, l1, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return Q
}
func Fn17486(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, D, E, F, q, r, G, s, H, t, I, aw, ax, ay, az, aA int32
	var J, c, K, L, N, O, P, Q, R, S, f, u, v, T, g, h int32
	var U, w, x, V, y, W, z, X, Y, Z, aB, aC, aa, ab, ac, ad int32
	var ae, i, j, af, aD, ag, aE int32
	var ah, A, ai, B, k, aF, aG, aH, aj, b, ak, al, C, l, n, o int64
	var p, am, an, ao, ap, aI, aJ, aq, d, ar, as, at, au, av int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if e != 0 {
		D = l0 + 208
		E = 1
		*(*uint8)(unsafe.Add(a, uint32(D+e))) = uint8(E)
		if 15 < uint32(e+E) {
		} else {
			F = 15 - e
			if F == 0 {
			} else {
				base.MemoryFill(m, l0+e+209, int32(0), F)
			}
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		r = 2
		G = int32(uint32(q)>>(uint(r)%32)) + q
		s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		H = int32(uint32(s)>>(uint(r)%32)) + s
		ah = base.I64_extend_i32_u(H)
		t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		I = int32(uint32(t)>>(uint(r)%32)) + t
		A = base.I64_extend_i32_u(I)
		aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		ay = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		aA = *(*int32)(unsafe.Add(a, uint32(l0)))
		ai = base.I64_extend_i32_u(s)
		B = base.I64_extend_i32_u(q)
		J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		k = base.I64_extend_i32_u(J)
		c = D
		K = 16
		L = ax
		N = aw
		O = aA
		P = ay
		Q = az
		for {
			aF = int64(*(*uint32)(unsafe.Add(a, uint32(c+12))))
			aG = int64(*(*uint32)(unsafe.Add(a, uint32(c+8))))
			R = *(*int32)(unsafe.Add(a, uint32(c)))
			S = R + O
			aH = int64(*(*uint32)(unsafe.Add(a, uint32(c+4))))
			aj = base.I64_extend_i32_u(base.B2i32(uint32(S) < uint32(R))) + (aH + base.I64_extend_i32_u(Q))
			b = 32
			ak = aG + base.I64_extend_i32_u(P) + int64(uint64(aj)>>(uint(b)%64))
			al = aF + base.I64_extend_i32_u(L) + int64(uint64(ak)>>(uint(b)%64))
			f = 0 + N + base.I32_wrap_i64(int64(uint64(al)>>(uint(b)%64)))
			C = 4294967295
			l = aj & C
			n = base.I64_extend_i32_u(S)
			o = ak & C
			p = al & C
			am = l*A + n*k + o*ah + p*base.I64_extend_i32_u(G)
			an = base.I64_extend_i32_u(f*G) + (l*k + n*B + o*A + p*ah + int64(uint64(am)>>(uint(b)%64)))
			ao = base.I64_extend_i32_u(f*H) + (l*B + n*ai + o*k + p*A) + int64(uint64(an)>>(uint(b)%64))
			ap = base.I64_extend_i32_u(f*I) + (l*ai + n*base.I64_extend_i32_u(t) + o*B + p*k) + int64(uint64(ao)>>(uint(b)%64))
			u = f*J + base.I32_wrap_i64(int64(uint64(ap)>>(uint(b)%64)))
			v = int32(uint32(u)>>2) + u&-4
			T = base.I32_wrap_i64(am)
			g = v + T
			h = 31
			U = base.I32_wrap_i64(an)
			w = int32(uint32(g^v|(v^T)^g)>>(uint(h)%32)) + U
			x = -1
			V = base.I32_wrap_i64(ao)
			y = int32(uint32((w^x)&U)>>(uint(h)%32)) + V
			W = base.I32_wrap_i64(ap)
			z = int32(uint32((y^x)&V)>>(uint(h)%32)) + W
			X = int32(uint32((z^x)&W)>>(uint(h)%32)) + u&3
			Y = 16
			Z = K - Y
			if 15 < uint32(Z) {
				c = c + Y
				K = Z
				L = z
				N = X
				O = g
				P = y
				Q = w
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = X
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = z
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
	} else {
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+200)))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+196)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = base.I64_extend_i32_u(ad) + 5
	d = 32
	ar = base.I64_extend_i32_u(ac) + int64(uint64(aq)>>(uint(d)%64))
	as = base.I64_extend_i32_u(ab) + int64(uint64(ar)>>(uint(d)%64))
	at = base.I64_extend_i32_u(aa) + int64(uint64(as)>>(uint(d)%64))
	ae = int32(uint32(aC+base.I32_wrap_i64(int64(uint64(at)>>(uint(d)%64)))) >> 2)
	i = ae - 1
	j = 0 - ae
	af = i&ad | j&base.I32_wrap_i64(aq)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	ag = af + aD
	*(*int32)(unsafe.Add(a, uint32(l1))) = ag
	au = base.I64_extend_i32_u(base.B2i32(uint32(ag) < uint32(af))) + (aJ + base.I64_extend_i32_u(i&ac|j&base.I32_wrap_i64(ar)))
	*(*uint32)(unsafe.Add(a, uint32(l1)+4)) = uint32(au)
	av = aI + base.I64_extend_i32_u(i&ab|j&base.I32_wrap_i64(as)) + int64(uint64(au)>>(uint(d)%64))
	*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.I32_wrap_i64(int64(uint64(av)>>(uint(d)%64))) + (aB + (i&aa | j&base.I32_wrap_i64(at)))
	Fn15911(m, l0, 240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		return
	}
	return
}
func Fn17738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, N, b, O, p, P, q, r, Q, s, t, f, g, u, h, i int32
	var R, S, v, c, j, w, x, k, y, z, T, d, A, U, V, l int32
	var B, C, n, D, E, F, G, H, W, I, o, J, K, X int32
	var Y, Z, L int64
	e = 0
	N = m.G0
	b = N - 1040
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p == e {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		q = P << 10
		if q == 0 {
		} else {
			base.MemoryFill(m, p, int32(0), q)
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		s = Q
		t = r
		f = O
		g = e
		u = e
		for {
			if s == 0 {
				I = 0
				o = t
				J = f
			} else {
				h = f
				i = 0
				for {
					R = *(*int32)(unsafe.Add(a, uint32(l1)))
					S = m.G0
					v = S - 16
					c = 0
					for {
						Y = int64(*(*uint32)(unsafe.Add(a, uint32(R+i<<10+c))))
						Z = int64(*(*uint32)(unsafe.Add(a, uint32(h+c))))
						L = Y * Z
						j = base.I32_wrap_i64(int64(uint64(L*4236238847&4294967295*8380417+L) >> 32))
						w = j - 8380417
						x = -1
						k = w & (j ^ x) >> 31
						*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
						y = k ^ x
						*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
						*(*int32)(unsafe.Add(a, uint32(b+12+c))) = w&y | j&k
						z = c + 4
						if z != 1024 {
							c = z
							continue
						}
						break
						break
					}
					T = *(*int32)(unsafe.Add(a, uint32(l2)))
					d = 0
					for {
						A = d + (T + g)
						U = *(*int32)(unsafe.Add(a, uint32(A)))
						V = *(*int32)(unsafe.Add(a, uint32(b+12+d)))
						l = U + V
						B = l - 8380417
						C = -1
						n = B & (l ^ C) >> 31
						*(*int32)(unsafe.Add(a, uint32(b)+1036)) = n
						D = n ^ C
						*(*int32)(unsafe.Add(a, uint32(b)+1036)) = D
						*(*int32)(unsafe.Add(a, uint32(A))) = D&B | l&n
						E = d + 4
						if E != 1024 {
							d = E
							continue
						}
						break
						break
					}
					F = h + 1024
					G = i + 1
					H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					if uint32(G) < uint32(H) {
						h = F
						i = G
						continue
					}
					break
					break
				}
				W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				I = H
				o = W
				J = F
			}
			K = u + 1
			if uint32(K) < uint32(o) {
				s = I
				t = o
				f = J
				g = g + 1024
				u = K
				continue
			}
			break
			break
		}
	} else {
	}
	Fn15911(m, b+12, 1024)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		return
	}
	m.G0 = b + 1040
	return
}
func Fn17957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	x = Fn17779(m, b, d, 22)
	a = m.M
	y = Fn17779(m, b, l1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	z = Fn17781(m, e+-32, b)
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
	D = Fn17779(m, b, l3, 22)
	a = m.M
	E = Fn17779(m, b, e+-32, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	F = Fn17781(m, e+-32, b)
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
	Fn15911(m, e+-32, 32)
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
func Fn17999(m *base.Module, l0 int32) {
	a := m.M
	var k, l, b, e, f, n, G, c, o, p, q, r, s, t, u, g int32
	var v, w, H, x, h, y, z, I, i, A, d, B, J, C, D, j int32
	var E, F, K int32
	k = 23650080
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
func Fn18192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, g, r, c, s, t, u, v, w int32
	var x, d, y, z, A, B, h, C, D, b, E, F, G, H, i, I int32
	var J, K, L, N, O, j, P int32
	_, _, _ = y, F, K
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1530, 8865102)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 524550, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1530, 8865102)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	if l2 == 0 {
		goto f
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17133(m, r, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto b
	}
	if l5 != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn16201(m, 11841, l0, 9012181, c, l2, v, 10269, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(0 < w)
b:
	y = Fn14297(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return d
f:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	t = Fn16019(m, l0+16, l5, l6)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = g
		goto b
	}
	goto h
e:
	if l2 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, D, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
	I = Fn16201(m, 11843, l0, 9041732, b, l2, H, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14297(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(0 < I)
i:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	F = Fn14297(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
}
func Fn18194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, g, r, c, s, t, u, v, w int32
	var x, d, y, z, A, B, h, C, D, b, E, F, G, H, i, I int32
	var J, K, L, N, O, j, P int32
	_, _, _ = y, F, K
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1532, 8865140)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 524550, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1532, 8865140)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	if l2 == 0 {
		goto f
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17133(m, r, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto b
	}
	if l5 != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn16201(m, 11841, l0, 9012415, c, l2, v, 10269, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(0 < w)
b:
	y = Fn14297(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return d
f:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	t = Fn16019(m, l0+16, l5, l6)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = g
		goto b
	}
	goto h
e:
	if l2 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, D, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
	I = Fn16201(m, 11843, l0, 9041761, b, l2, H, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14297(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(0 < I)
i:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	F = Fn14297(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
}
func Fn18420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, g, r, c, s, t, u, v, w int32
	var x, d, y, z, A, B, h, C, D, b, E, F, G, H, i, I int32
	var J, K, L, N, O, j, P int32
	_, _, _ = y, F, K
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1740, 8865221)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 524550, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1740, 8865221)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	if l2 == 0 {
		goto f
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17133(m, r, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto b
	}
	if l5 != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn16201(m, 11841, l0, 9012181, c, l2, v, 10269, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(0 < w)
b:
	y = Fn14297(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return d
f:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	t = Fn16019(m, l0+16, l5, l6)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = g
		goto b
	}
	goto h
e:
	if l2 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, D, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
	I = Fn16201(m, 11843, l0, 9041732, b, l2, H, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14297(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(0 < I)
i:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	F = Fn14297(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
}
func Fn18430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, g, r, c, s, t, u, v, w int32
	var x, d, y, z, A, B, h, C, D, b, E, F, G, H, i, I int32
	var J, K, L, N, O, j, P int32
	_, _, _ = y, F, K
	if l3 != 0 {
		goto c
	}
	if l4&1 != 0 {
		goto d
	}
	if l4&132 != 0 {
		goto e
	}
	Fn15026(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1760, 8865308)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 524550, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1760, 8865308)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
d:
	if l2 == 0 {
		goto f
	}
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn17133(m, r, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		d = g
		goto b
	}
	if l5 != 0 {
		goto g
	}
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = Fn16201(m, 11841, l0, 9012181, c, l2, v, 10269, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(0 < w)
b:
	y = Fn14297(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return d
f:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	t = Fn16019(m, l0+16, l5, l6)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = g
		goto b
	}
	goto h
e:
	if l2 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn17133(m, D, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = 0
	I = Fn16201(m, 11843, l0, 9041732, b, l2, H, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14297(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(0 < I)
i:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8974017, 1247, 8855668)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	F = Fn14297(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
}
func Fn18907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, T, b, U, s, V, W, t, X, Y, u, v, w, x, Z, d int32
	var y, z, A, aa, ab, ac, ad, B, h, e, i, C, D, ae, E, af int32
	var F, ag, ah, l, n, o, G, ai, aj, H, I, J, ak, al, K, j int32
	var f, k, L, N, am, O, an, P, ao, ap, p, q, r, Q, aq, ar int32
	var R, S, c int32
	g = 0
	T = m.G0
	b = T + -64
	m.G0 = b
	U = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	s = l1 & 3
	if s == g {
		goto d
	}
	if l3 != U {
		goto e
	}
	if l1&2 != 0 {
		goto f
	}
	x = 1
	if l1&x == 0 {
		d = x
		goto c
	}
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	d = base.B2i32(Z != 0)
c:
	if s != 3 {
		goto h
	}
	if 2 <= uint32(l2) {
		goto i
	}
	if d == 0 {
		c = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if l2&1 == 0 {
		goto j
	}
	Fn15434(m, b, J)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto b
	}
k:
	K = l0 + 9
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	f = 0
	if j == f {
		goto l
	}
	if j != 1 {
		goto m
	}
	r = f
	Q = f
n:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K+r))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	R = Q | (aq ^ ar)
o:
	S = R
p:
	c = base.B2i32(S == 0)
a:
	m.G0 = b - -64
	return c
d:
	c = 1
	goto a
e:
	Fn15026(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn15027(m, 8977326, 966, 8793514)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	t = 0
	Fn15028(m, 57, 173, t, t)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		c = g
		goto a
	}
b:
	return 0
f:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	u = 1
	v = Y & u
	if l1&u == 0 {
		d = v
		goto c
	}
	w = 0
	if v == w {
		d = w
		goto c
	}
	goto g
h:
	c = d
	goto a
i:
	if d == 0 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l2 == 2 {
		goto q
	}
	ac = Fn15437(m, A, b, z, y)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac == 0 {
		c = 0
		goto a
	}
r:
	B = l0 + 9
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	e = 0
	if h == e {
		goto s
	}
	if h != 1 {
		goto t
	}
	o = e
	G = e
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B+o))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b+o))))
	H = G | (ai ^ aj)
v:
	I = H
w:
	c = base.B2i32(I == 0)
	goto a
q:
	aa = Fn15406(m, A, b, z, y)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	if aa != 0 {
		goto r
	}
	c = 0
	goto a
s:
	I = 0
	goto w
t:
	i = e
	C = e
x:
	D = B + i
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	E = b + i
	af = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D+F))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E+F))))
	l = C | (ae ^ af) | (ag ^ ah)
	n = i + 2
	if h&-2 != n {
		i = n
		C = l
		goto x
	}
	if h&1 == 0 {
		H = l
		goto v
	}
	o = n
	G = l
	goto u
j:
	Fn15407(m, b, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto k
l:
	S = 0
	goto p
m:
	k = f
	L = f
y:
	N = K + k
	am = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	O = b + k
	an = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	P = 1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(N+P))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O+P))))
	p = L | (am ^ an) | (ao ^ ap)
	q = k + 2
	if j&-2 != q {
		k = q
		L = p
		goto y
	}
	if j&1 == 0 {
		R = p
		goto o
	}
	r = q
	Q = p
	goto n
}
func Fn18908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	I = Fn15443(m, l0, r, q, l1&1)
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
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8965924, x, 8615439)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	Fn15028(m, 57, 252, 8909657, i)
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
func Fn18955(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8965821, s, 8615272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	Fn15028(m, 57, 252, 8909657, i)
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
	C = Fn28015(m, 8426842, d+1)
	a = m.M
	if C == 0 {
		goto p
	}
	goto h
k:
	B = Fn28015(m, 8608071, d+1)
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
	H = Fn15969(m, w, p, 8426841, v, G)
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
	J = Fn15175(m, x)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn15968(m, y, q, 8608060, J)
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
func Fn18990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, b, e, l, f, h, n, i, t, g, o, p, q, u, v int32
	var j, w, x, y, z, k, A, B, C, D, r, E, F, G, H, I int32
	var J, K, c int32
	d = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if l0 == d {
		c = d
		goto b
	}
	e = 1
	if l1 == 0 {
		c = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		c = e
		goto b
	}
	f = l1
	h = l
	n = d
	i = d
c:
	t = Fn28015(m, 8407724, h)
	a = m.M
	if t != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	g = f
	o = f
f:
	p = f + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		f = p
		h = q
		n = g
		i = o
		goto c
	}
	if g == 0 {
		c = e
		goto b
	}
	u = Fn16010(m, g, b+12, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 1 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8977372, 670, 8531051)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 158, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 16
	return c
e:
	Fn15026(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15027(m, 8965972, 320, 8614961)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
	goto b
d:
	g = n
	o = i
	goto f
i:
	if j == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if B != 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = Fn17983(m, F, j, l0)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		c = G
		goto b
	}
a:
	return 0
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if j == x {
		goto i
	}
	goto h
j:
	c = e
	goto b
k:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8977372, 679, 8531051)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	Fn15028(m, 57, 178, 8908768, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = r
	goto b
}
func Fn19015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, d, q, r, s, t, u, g, h, v, w, x, i, j, y int32
	var z, A, b, k, B, C, l, n, D, E, F, e, G, H, I, o int32
	var p, J, K, L int32
	var N int64
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if f == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	g = 1 - f
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g * v
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w * g
	x = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	i = x
	j = c + 12
c:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y
	z = Fn15709(m, i, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if k != 1 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = N
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	o = e + 4
	p = I
f:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	K = Fn15709(m, p, l1, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(K != 0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = s
	j = d + 4
	goto c
a:
	return 0
d:
	return 0
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	l = 1 - k
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l * D
	E = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = E * l
	F = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	o = b + 12
	p = F
	goto f
}
func Fn19315(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, d, f, t, g, c, u, v, w, h, i, j, x int32
	var k, l, y, n, z, o, A, B, C, D, E, F, G, H, I, J int32
	var K, L, e, N int32
	var p int64
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	b = Fn15922(m, l0, 352, 8985062, 644)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	e = 0
c:
	N = m.G0
	m.G0 = N + 32
	return e
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto g
	}
	g = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if c != 0 {
		goto i
	}
	h = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if i != 0 {
		goto k
	}
l:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if n == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	o = Fn15922(m, n, z, 8985062, 668)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = o
	if o != 0 {
		e = b
		goto c
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+340))
	Fn15083(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn15079(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn15908(m, F, 8985062, 630)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, H, 8985062, 631)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15322(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15908(m, b, 8985062, 633)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = f + 1
	if base.B2i32(0 < f) == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = t
	goto h
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u == 0 {
		goto p
	}
q:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	h = w
	goto j
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v + 1
	goto q
k:
	j = Fn15096(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = j
	if j == 0 {
		goto b
	}
	goto l
m:
	l = Fn15919(m, k, 8985062, 665)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if l == 0 {
		goto b
	}
	goto n
o:
	e = b
	goto c
}
func Fn19814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gO = Fn17695(m, N, i)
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
	gR = Fn17695(m, N, i)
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
	Fn17693(m, i, af, cz)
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
	Fn17693(m, i, aw, 1)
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
	Fn17693(m, i, ai, cG)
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
	Fn17693(m, i, ax, 1)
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
	in = Fn17695(m, t, e)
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
	iq = Fn17695(m, t, e)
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
	Fn17693(m, e, an, fb)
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
	Fn17693(m, e, bM, 1)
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
	Fn17693(m, e, aq, fi)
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
	Fn17693(m, e, bN, 1)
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
	Fn17693(m, e, au, fw)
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
	Fn17693(m, e, bO, 1)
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
func Fn19961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, p, q, r, e, s, c, f, g, h, i, t, u, v int32
	var w, x, y, j, z, A, k, B, C, l, d int32
	n = m.G0
	b = n - 4192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = l3
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o != 47 {
		goto c
	}
d:
	Fn19962(m, b+4172, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+j))) = uint8(z)
	if 2 <= j {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 47227
	*(*int32)(unsafe.Add(a, uint32(b))) = 8832742
	k = 14
	Fn19918(m, k, 9006668, b)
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
	p = *(*int32)(unsafe.Add(a, _consts[121]))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, b - -64, 4096)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto g
	}
	Fn19962(m, b+4172, b - -64)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto d
	}
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 47221
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8832742
	e = 14
	Fn19918(m, e, 9006668, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[6]))
	f = *(*int32)(unsafe.Add(a, _consts[69]))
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
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[70]))))
	u = *(*int32)(unsafe.Add(a, uint32(h)+20))
	v = Fn27883(m, t+24459168, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+32))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8876891
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 47221
	Fn19918(m, 14, 8579304, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = e
	goto b
h:
	g = 25711880
	*(*int32)(unsafe.Add(a, _consts[69])) = g
	h = g
	goto i
j:
	i = c
	goto k
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if C != 0 {
		goto m
	}
	l = 0
n:
	d = l
	goto b
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if A == 0 {
		goto l
	}
	goto f
m:
	l = 512
	goto n
}
func Fn19982(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, c, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I int32
	_, _, _, _ = g, l, A, C
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+151)))
	if f == 2 {
		goto g
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if j == 0 {
		goto i
	}
j:
	l = Fn19980(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	I = m.G0
	m.G0 = I + 32
	return G & H
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = Fn20048(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto h
	}
a:
	return 0
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	goto c
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if k == 0 {
		goto m
	}
	goto j
k:
	if b == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(p) <= uint32(c) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(q) <= uint32(c) {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(s) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	goto l
d:
	w = *(*int32)(unsafe.Add(a, _consts[123]))
	if w != 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if u == 0 {
		goto d
	}
	Fn19923(m, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto b
o:
	x = *(*int32)(unsafe.Add(a, _consts[124]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25704416
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = B - y
	C = 25704452
	D = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = D - 1
	goto p
}
func Fn20011(m *base.Module, l0 int32) {
	a := m.M
	var f, b, o, c, p, g, v, w, h, x, y, i, q, j, z, A int32
	var k, r, l, B, d, C, D, E, F, G, e, s, H, t, n, u int32
	var I, J, K int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f < b {
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = H & -18
	t = *(*int32)(unsafe.Add(a, uint32(l0)+412))
	if t != 0 {
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if J == 0 {
		goto i
	}
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 1 {
		goto j
	}
	q = f
k:
	j = *(*int32)(unsafe.Add(a, uint32(o+q<<4)+4))
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = A
b:
	k = 12
	r = 0
	l = b
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(B+k)))
	if d == 0 {
		e = l
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto m
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d)+78)))
	G = F | 8
	*(*uint16)(unsafe.Add(a, uint32(d)+78)) = uint16(G)
	e = l
c:
	s = r + 1
	if s < e {
		k = k + 16
		r = s
		l = e
		goto l
	}
	goto f
j:
	c = o + 20
	p = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if g != 0 {
		goto o
	}
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != 0 {
		goto q
	}
r:
	i = p + 2
	if b&2147483646 != i {
		c = c + 32
		p = i
		goto n
	}
	if b&1 == 0 {
		goto b
	}
	q = i
	goto k
o:
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = w
	goto p
q:
	x = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	goto r
m:
	Fn20020(m, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		e = E
		goto c
	}
d:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+412)) = 0
	n = t
s:
	u = *(*int32)(unsafe.Add(a, uint32(n)+24))
	Fn20021(m, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	if u != 0 {
		n = u
		goto s
	}
	goto h
i:
	Fn20022(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn20110(m *base.Module, l0 int32, l1 int32) {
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
	T = Fn20108(m, l0, n+8)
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
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[128]))))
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
	L = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[129]))))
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
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[128]))))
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
func Fn20266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, A, b, c, w, d, B, C, D, x, y, z int32
	e = int32(*(*int8)(unsafe.Add(a, uint32(l1)+4)))
	f = e & 255
	if 0 <= e {
		b = f
		c = 4
	} else {
		g = int32(*(*int8)(unsafe.Add(a, uint32(l1)+5)))
		h = f<<7&16256 | g&127
		if 0 <= g {
			b = h
			c = 5
		} else {
			i = int32(*(*int8)(unsafe.Add(a, uint32(l1)+6)))
			j = i&127 | h<<7
			if 0 <= i {
				b = j
				c = 6
			} else {
				k = int32(*(*int8)(unsafe.Add(a, uint32(l1)+7)))
				l = 7
				n = k&127 | j<<(uint(l)%32)
				if 0 <= k {
					b = n
					c = l
				} else {
					o = int32(*(*int8)(unsafe.Add(a, uint32(l1)+8)))
					p = o&127 | n<<7
					if 0 <= o {
						b = p
						c = 8
					} else {
						q = int32(*(*int8)(unsafe.Add(a, uint32(l1)+9)))
						r = q&127 | p<<7
						if 0 <= q {
							b = r
							c = 9
						} else {
							s = int32(*(*int8)(unsafe.Add(a, uint32(l1)+10)))
							t = s&127 | r<<7
							if 0 <= s {
								b = t
								c = 10
							} else {
								u = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
								v = u&127 | t<<7
								if 0 <= u {
									b = v
									c = 11
								} else {
									A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
									b = A&127 | v<<7
									c = 12
								}
							}
						}
					}
				}
			}
		}
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if uint32(b) <= uint32(w) {
		z = b + c + 1
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
		B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		C = *(*int32)(unsafe.Add(a, uint32(B)+40))
		D = base.I32_rem_u_s(b-d, C-4)
		x = d + D
		if uint32(w) < uint32(x) {
			y = d
		} else {
			y = x
		}
		z = c + y + 5
	}
	return z & 65535
}
func Fn20321(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var i, b, l, n, o, p, e, q, f, r, s, j, t, u, g, k int32
	var v, d, w, x, c, h, y, z int32
	var A int64
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	if i == 0 {
		goto e
	}
	u = i - 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(u)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g + 16
	if g == 0 {
		goto a
	}
	c = g
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
a:
	return
b:
	w = 62
	*(*uint16)(unsafe.Add(a, uint32(l0)+24)) = uint16(w)
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d + 24
	c = d + 8
	goto f
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = v + 1
	d = k
	goto b
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+308)))
	if uint32(l) <= 1015 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if e != 0 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if f != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = s + 1
d:
	j = Fn20126(m, b, 1016)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto l
	}
	if j == 0 {
		goto a
	}
	d = j
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if n == 0 {
		goto m
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if p == 0 {
		goto d
	}
	goto a
m:
	o = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = o + 1
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = q
	k = e
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = r
	k = f
	goto c
l:
	return
g:
	A = *(*int64)(unsafe.Add(a, uint32(h)))
	if l1 <= A {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	goto h
n:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+26)))
	z = y & 65534
	*(*uint16)(unsafe.Add(a, uint32(l0)+26)) = uint16(z)
	goto o
}
func Fn20351(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, d, l, n, h, o, p, q, r, f, s, e, t, u, v int32
	var w, x, y, z, g, A, c, B, i, j, C int32
	_, _, _ = n, q, y
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, _consts[130]))
	if k < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[131]))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[131])) = l
	n = 25704876
	h = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = h - 1
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, _consts[134])) = base.B2i32(h <= o)
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	if uint32(p) < uint32(b) {
		goto d
	}
e:
	q = 25704420
	r = *(*int32)(unsafe.Add(a, _consts[136]))
	f = r + 1
	*(*int32)(unsafe.Add(a, _consts[136])) = f
	s = *(*int32)(unsafe.Add(a, _consts[137]))
	if uint32(f) <= uint32(s) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[137])) = f
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = B + 4
	return 0
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	base.MemoryFill(m, j, i, int32(200))
	return 7
b:
	e = Fn19930(m, base.I64_extend_i32_s(b))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[124]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[135]))
	if uint32(x) < uint32(b) {
		goto g
	}
h:
	y = 25704424
	z = *(*int32)(unsafe.Add(a, _consts[138]))
	g = z + v
	*(*int32)(unsafe.Add(a, _consts[138])) = g
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	if uint32(g) <= uint32(A) {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = g
	c = e
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	goto e
c:
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	goto h
}
func Fn20488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, e, b, v, d, c, j, k, w, f, x, l, g, h, i int32
	var n, o, y, p, q, r, z, A, B int32
	var s int64
	t = l1
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = Fn19943(m, u, base.I64_extend_i32_u(e+53))
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8388608
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(d)
	c = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e != 0 {
		goto c
	}
d:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c))) = uint8(k)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j - w
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+52)))
	x = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[128]))))
	if x < k {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(A) < 2 {
		goto b
	}
	Fn20506(m, l0, b, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	return b
a:
	return 0
c:
	base.MemoryCopy(m, c, j, e)
	goto d
e:
	if f == 34 {
		goto g
	}
	l = 75497472
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if f == 91 {
		goto i
	}
	g = f
j:
	h = c
	i = 1
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i+c))))
	if g == n {
		goto l
	}
	p = i
	q = n
m:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(q)
	r = 1
	h = h + r
	i = p + r
	goto k
g:
	l = 75497600
	goto h
i:
	g = 93
	goto j
n:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	goto f
l:
	o = i + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+o))))
	if y != g {
		goto n
	}
	p = o
	q = g
	goto m
}
func Fn20691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, s, t, i, b, j, e, u, v, w, f, k, x, l, y, z int32
	var g, A, B, n, o, C, D, E, F, G, p, H, c, h, I, q int32
	var J, K, L, d int32
	_, _ = u, J
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s+l1<<4)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i != 0 {
		goto d
	}
	b = l0
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = int32(1) << (uint(l1) % 32)
	if j&e != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = int32(int64(e) | int64(j))
	if l1 != 1 {
		goto b
	}
	u = Fn20002(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = int32(int64(w) | int64(e))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f + 3
	k = 0
	Fn20692(m, l0, l1, f, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if l != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto h
	}
	c = o
i:
	h = *(*int32)(unsafe.Add(a, uint32(c)+108))
	I = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if I <= h {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = h + 1
	L = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d = L + h*20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = 152
k:
	return
d:
	b = i
	goto e
a:
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = l
l:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Fn20693(m, l0, A, 0, f, y+1, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != 0 {
		g = n
		goto l
	}
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+80)))
	if E&8 != 0 {
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	G = F | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(G)
c:
	p = Fn20115(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p == 0 {
		goto k
	}
	c = p
	goto i
j:
	q = 0
	J = Fn20127(m, c, 152, l1, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
}
func Fn20701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = Fn20114(m, l0, 8558284, f)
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
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[140]))))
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
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(t&255)+uint32(_consts[128]))))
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
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+uint32(_consts[128]))))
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
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+uint32(_consts[128]))))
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
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[128]))))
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
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+uint32(_consts[140]))))
	if 2 < uint32(bV) {
		j = v
		goto c
	}
	R = c + 2
	bj = 1
aq:
	g = bj + 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[140]))))
	if uint32(bW) < 3 {
		R = R + 1
		bj = g
		goto aq
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[128]))))
	if bX&70 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_wrap_i64(g)-1))))
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+uint32(_consts[141]))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[141]))))
	cB = base.I64_rem_s(g^(cz*3^cA<<2), int64(127))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(cB))+uint32(_consts[142]))))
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[128]))))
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
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[128]))))
	if bO&8 == 0 {
		goto i
	}
	K = c + 3
	am = 3
aE:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[128]))))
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
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[128]))))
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
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[128]))))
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
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[143]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	goto q
as:
	aP = aO
a8:
	z = aP & 255
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[144]))))
	if g != cC {
		goto h
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[145]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[146]))))
	if aN&223 != bZ {
		goto h
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[147]))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b0 != b1&223 {
		goto h
	}
	if g < 3 {
		goto w
	}
	bk = g - 2
	T = c + 2
	U = S + 23764818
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[148]))))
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
	cp = *(*int32)(unsafe.Add(a, _consts[123]))
	if cp != 0 {
		goto bl
	}
bm:
	cx = *(*int32)(unsafe.Add(a, _consts[125]))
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
	Fn19923(m, l0, e)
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
	cq = *(*int32)(unsafe.Add(a, _consts[124]))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto g
	}
	ct = 25704416
	cu = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = cu - cr
	cv = 25704452
	cw = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = cw - 1
	goto bm
}
func Fn20912(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, K, L, v, h, l, N, O, P, Q, w, i, n, R, S, T int32
	var x, o, p, y, g, U, V, W, X int32
	var Y, Z, b, z, aa, ab, j, ac, A, B, d, q, r, C, D, E float64
	var s, t, e, F, G, k, ad, ae, f float64
	var af, ag, c, H, I, u int64
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = Fn20107(m, J)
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
	Z = Fn19936(m, h)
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
	ae = Fn27910(m, b)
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
	P = Fn20107(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	w = 1
	if uint32(w) < uint32(P-w) {
		goto a
	}
	z = Fn27910(m, b)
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
	ab = Fn19936(m, i)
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
	ac = Fn27910(m, j)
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
	ad = Fn27913(m, b)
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
	Fn19989(m, g)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn21254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, u, v, w, c, h, i, x, y, j, d, G, e, k, l, n int32
	var z, A, B, C, D, b, H, E, I, o, p, F, q, f, J, r int32
	var s, t int32
	_, _ = G, J
	g = 0
	if 1048575 < uint32(l1) {
		b = g
		goto a
	}
	u = int32(uint32(l1)>>15) & 131070
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[149]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[150]))))
	if uint32(v) <= uint32(w) {
		b = g
		goto a
	}
	c = l1 & 65535
	h = v
	i = w
	x = -1
c:
	y = h + i
	j = int32(uint32(y) >> 1)
	d = int32(*(*uint16)(unsafe.Add(a, uint32(y&-2)+uint32(_consts[151]))))
	G = base.B2i32(uint32(c) < uint32(d))
	if uint32(c) < uint32(d) {
		goto d
	}
	e = j
e:
	if uint32(c) < uint32(d) {
		goto f
	}
	k = h
g:
	if uint32(c) < uint32(d) {
		goto h
	}
	l = j + 1
i:
	if l < k {
		h = k
		i = l
		x = e
		goto c
	}
	n = 0
	if e < n {
		b = n
		goto a
	}
	z = e << 1
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[152]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[151]))))
	if uint32(int32(uint32(A)>>5)+B) <= uint32(c) {
		b = n
		goto a
	}
	C = A & 31
	if C != 30 {
		b = C
		goto a
	}
	if (l1-B)&1 != 0 {
		goto j
	}
	D = 9
k:
	b = D
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b+(l0+148)))))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if E <= 0 {
		t = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	o = E - 1
	p = 0
l:
	F = 1
	q = int32(uint32(o+p) >> (uint(F) % 32))
	f = *(*int32)(unsafe.Add(a, uint32(I+q<<2)))
	if l1 == f {
		t = F
		goto b
	}
	J = base.B2i32(f < l1)
	if f < l1 {
		goto m
	}
	r = q - 1
n:
	if f < l1 {
		goto o
	}
	s = p
p:
	if s <= r {
		o = r
		p = s
		goto l
	}
	t = 0
b:
	return H ^ t
d:
	e = x
	goto e
f:
	k = j
	goto g
h:
	l = i
	goto i
j:
	D = 5
	goto k
m:
	r = o
	goto n
o:
	s = q + 1
	goto p
}
func Fn21305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, k, g, h, l, n, o, p, q, r, s, t, u int32
	var v, w, x, d, y, z, A, B, C, D, E, F, G, H, I, J int32
	var e, f, K, L int32
	var N int64
	_, _, _ = r, t, K
	i = m.G0
	b = i - 48
	m.G0 = b
	N = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	c = Fn19948(m, 9064221, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = 0
	h = Fn19971(m, k, c, -1, 128, g, b+44, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	if n != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[125]))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l1 == 0 {
		goto g
	}
	D = Fn19993(m, d, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn19993(m, d, l1+1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	I = Fn19948(m, 9233514, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
h:
	e = d
	f = 19
b:
	K = Fn19978(m, e)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 48
		return f
	}
a:
	return 0
c:
	e = 0
	f = 7
	goto b
d:
	o = *(*int32)(unsafe.Add(a, _consts[124]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = u - 1
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = x
	f = h
	goto b
g:
	y = Fn19993(m, d, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = Fn19948(m, 8562500, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	goto h
}
func Fn22049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[153]))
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
	Fn21755(m, h, l2)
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
	x = *(*int32)(unsafe.Add(a, _consts[154]))
	if x <= 0 {
		goto b
	}
h:
	if uint32(d) <= 7 {
		goto i
	}
	k = 9139163
j:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+20)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	Fn21525(m, l1, 8422180, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	e = Fn21369(m, c+28, 25521112, b)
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
	Fn21754(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn22058(m, l1, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[155]))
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
	w = *(*int32)(unsafe.Add(a, _consts[154]))
	if 0 < w {
		goto h
	}
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[156])))
	k = y
	goto j
k:
	l = 0
	goto l
}
func Fn22261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, d, g, c, h, v, i, j, w, k, x, y, l, n, o int32
	var z, p, q, A, r, B, s, C, e, t, D, E, F, G, f, H int32
	u = m.G0
	b = u - 1024
	m.G0 = b
	if l1 != 0 {
		goto h
	}
i:
	if l2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if l&2048 != 0 {
		goto c
	}
	p = l
	q = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 129
	Fn22254(m, l0, b, 4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	r = 768
	if p&r == r {
		goto d
	}
	s = q
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	t = 8
	if C == int32(uint32((e^base.I32_rotr(e, int32(16)))&-16711936)>>(uint(t)%32))^base.I32_rotr(e, t) {
		f = 0
		goto b
	}
	if s != 0 {
		goto l
	}
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+221)))
	if E&2 == 0 {
		goto f
	}
m:
	Fn22238(m, l0, 8592884)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d = l1
n:
	g = 1024
	if uint32(g) <= uint32(d) {
		goto o
	}
	c = d
p:
	h = d - c
	if l0 != 0 {
		goto q
	}
r:
	if h != 0 {
		d = h
		goto n
	}
	goto i
o:
	c = g
	goto p
q:
	Fn22254(m, l0, b, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	j = 768
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if w&32 != 0 {
		goto s
	}
	k = base.B2i32(i&2048 == 0)
t:
	if k == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	y = Fn13342(m, x, b, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = y
g:
	goto r
a:
	return 0
s:
	k = base.B2i32(i&j != j)
	goto t
b:
	m.G0 = b + 1024
	return f
d:
	f = 0
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+832)) = 129
	Fn22254(m, l0, b, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if n&2048 == 0 {
		s = o
		goto k
	}
	goto d
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	o = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if z&32 == 0 {
		goto u
	}
	p = n
	q = o
	goto j
f:
	Fn22239(m, l0, 8592884)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	f = 1
	goto b
v:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+221)))
	if F&4 == 0 {
		goto m
	}
	goto f
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if D&32 == 0 {
		goto v
	}
	goto e
	goto e
}
func Fn22286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, z, h, i, c, A, d, b, B, j, k, C, l, D, E, e int32
	var n, o, p, q, F, G, r, H, I, J, s, t, K, L, N, O int32
	var u, f, g, v, P, Q, w, R, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+388))
	if y != z {
		*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 8923659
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
	t = Fn13358(m, i, s)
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
	Fn22254(m, l0, l1, b)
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
	E = Fn13342(m, D, l1, b)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = 9237872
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
	x = 8866910
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = x
	goto u
x:
	R = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[157])))
	x = R
	goto y
}
func Fn22290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, p, c, d, q, e, r, s, f, t, u, g, h, v, w int32
	var x, y, z, A, i, j, k, B, C, D, E, F, G, l, H, I int32
	var n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 != 0 {
		goto c
	}
d:
	f = 0
	t = Fn22261(m, l0, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
	n = 0
f:
	m.G0 = b + 16
	return n
c:
	Fn22254(m, l0, b+7, 9)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	d = 768
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+391)))
	if q&32 != 0 {
		goto g
	}
	e = base.B2i32(c&2048 == 0)
h:
	if e == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	s = Fn13342(m, r, b+7, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = s
i:
	goto d
a:
	return 0
g:
	e = base.B2i32(c&d != d)
	goto h
e:
	g = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	h = g & 255
	if g < 0 {
		goto j
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	i = y | (z<<16 | h<<24 | A<<8)
k:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+11)))
	k = j & 255
	if j < 0 {
		goto l
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	l = E | (F<<16 | k<<24 | G<<8)
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+148)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = i
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = I | 256
b:
	n = 3
	goto f
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	i = 0 - (v*2147418112-(w|(x<<8|h<<24)))&2147483647
	goto k
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	l = 0 - (B*2147418112-(C|(D<<8|k<<24)))&2147483647
	goto m
}
func Fn22383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, c, p, d, q, r, s, t, u, e int32
	var v, w, x, f, y, z, A, g, B, C, h, D, E, F int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if l1 == 2 {
		goto f
	}
	c = b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 2 <= p {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(q) < uint32(r-1) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
c:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	switch l1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 3:
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = m.G0
	m.G0 = F + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		c = o
		goto g
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if A == 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14984
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14983
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14982
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto q
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22387(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, c, p, d, q, r, s, t, u, e int32
	var v, w, x, f, y, z, A, g, B, C, h, D, E, F int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if l1 == 2 {
		goto f
	}
	c = b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 2 <= p {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(q) < uint32(r-1) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
c:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	switch l1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 3:
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = m.G0
	m.G0 = F + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		c = o
		goto g
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if A == 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14988
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14987
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14986
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto q
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, b, k, l, n, o, c, p, d, q, r, s, t, u, e int32
	var v, w, x, f, y, z, A, g, B, C, h, D, E, F int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if l1 == 2 {
		goto f
	}
	c = b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 2 <= p {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(q) < uint32(r-1) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = t
c:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	switch l1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	case 3:
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 4
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	F = m.G0
	m.G0 = F + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+344))
		c = o
		goto g
	}
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	goto c
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = s
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if A == 0 {
		goto m
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14992
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14991
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14990
	goto b
p:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto q
n:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 4
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22416(m *base.Module, l0 int32) {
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
func Fn22428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var f, g, F, h, l, i, n, o, p, q, r, s, t, u, b, c int32
	var d, v, w, x, e, y, z, A, B, j, C, G, D, k, H, E int32
	var I, J, K int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = f - g
	F = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	h = l5 - 1
	if h == 0 {
	} else {
		if h&1 == 0 {
			o = l2
			p = l3
			q = l4
			r = h
			s = f
			t = g
		} else {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+1)))
			i = 1
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - ((l-g)>>(uint(i)%32) + f)
			o = l2 + i
			p = l3 + i
			q = l4 + 4
			r = l5 - 2
			s = n
			t = l
		}
		if l5 == 2 {
		} else {
			u = 2
			b = o + u
			c = p + u
			d = q + 8
			v = r
			w = s
			x = t
			for {
				e = 1
				y = int32(*(*uint8)(unsafe.Add(a, uint32(b-e))))
				z = int32(*(*uint8)(unsafe.Add(a, uint32(c-e))))
				*(*int32)(unsafe.Add(a, uint32(d-4))) = y - (w + (z-x)>>(uint(e)%32))
				A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
				B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = A - (y + (B-z)>>(uint(e)%32))
				j = 2
				C = v - j
				if C != 0 {
					b = b + j
					c = c + j
					d = d + 8
					v = C
					w = A
					x = B
					continue
				}
				break
				break
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if G == 0 {
	} else {
		D = F + l1<<2
		k = D + 52
		H = *(*int32)(unsafe.Add(a, uint32(k)))
		E = H - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = E
		if E != 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			J = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			K = base.I32_div_u_s(I, J)
			*(*int32)(unsafe.Add(a, uint32(k))) = K
			*(*int32)(unsafe.Add(a, uint32(D+12))) = 15033
		}
	}
	return
}
func Fn22439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, f, G, g, l, n, h, o, p, q, r, s, t, u, b, c int32
	var d, v, w, x, i, j, y, z, A, B, C, D, H, E, k, I int32
	var F, J, K, L int32
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2))))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - f
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	g = l5 - 1
	if g == 0 {
	} else {
		if g&1 == 0 {
			o = l2
			p = l3
			q = l4
			r = g
			s = e
			t = f
		} else {
			l = int32(*(*int16)(unsafe.Add(a, uint32(l3)+2)))
			n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+2)))
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - ((l-f)>>1 + e)
			h = 2
			o = l2 + h
			p = l3 + h
			q = l4 + 4
			r = l5 - h
			s = n
			t = l
		}
		if l5 == 2 {
		} else {
			u = 4
			b = o + u
			c = p + u
			d = q + 8
			v = r
			w = s
			x = t
			for {
				i = 4
				j = 2
				y = int32(*(*int16)(unsafe.Add(a, uint32(b-j))))
				z = int32(*(*int16)(unsafe.Add(a, uint32(c-j))))
				A = 1
				*(*int32)(unsafe.Add(a, uint32(d-i))) = y - (w + (z-x)>>(uint(A)%32))
				B = int32(*(*int16)(unsafe.Add(a, uint32(b))))
				C = int32(*(*int16)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = B - (y + (C-z)>>(uint(A)%32))
				D = v - j
				if D != 0 {
					b = b + i
					c = c + i
					d = d + 8
					v = D
					w = B
					x = C
					continue
				}
				break
				break
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if H == 0 {
	} else {
		E = G + l1<<2
		k = E + 52
		I = *(*int32)(unsafe.Add(a, uint32(k)))
		F = I - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = F
		if F != 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			K = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			L = base.I32_div_u_s(J, K)
			*(*int32)(unsafe.Add(a, uint32(k))) = L
			*(*int32)(unsafe.Add(a, uint32(E+12))) = 15044
		}
	}
	return
}
func Fn22449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, f, G, g, l, n, h, o, p, q, r, s, t, u, b, c int32
	var d, v, w, x, i, j, y, z, A, B, C, D, H, E, k, I int32
	var F, J, K, L int32
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - f
	G = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	g = l5 - 1
	if g == 0 {
	} else {
		if g&1 == 0 {
			o = l2
			p = l3
			q = l4
			r = g
			s = e
			t = f
		} else {
			l = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+2)))
			n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+2)))
			*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n - ((l-f)>>1 + e)
			h = 2
			o = l2 + h
			p = l3 + h
			q = l4 + 4
			r = l5 - h
			s = n
			t = l
		}
		if l5 == 2 {
		} else {
			u = 4
			b = o + u
			c = p + u
			d = q + 8
			v = r
			w = s
			x = t
			for {
				i = 4
				j = 2
				y = int32(*(*uint16)(unsafe.Add(a, uint32(b-j))))
				z = int32(*(*uint16)(unsafe.Add(a, uint32(c-j))))
				A = 1
				*(*int32)(unsafe.Add(a, uint32(d-i))) = y - (w + (z-x)>>(uint(A)%32))
				B = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
				C = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
				*(*int32)(unsafe.Add(a, uint32(d))) = B - (y + (C-z)>>(uint(A)%32))
				D = v - j
				if D != 0 {
					b = b + i
					c = c + i
					d = d + 8
					v = D
					w = B
					x = C
					continue
				}
				break
				break
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if H == 0 {
	} else {
		E = G + l1<<2
		k = E + 52
		I = *(*int32)(unsafe.Add(a, uint32(k)))
		F = I - 1
		*(*int32)(unsafe.Add(a, uint32(k))) = F
		if F != 0 {
		} else {
			J = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			K = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			L = base.I32_div_u_s(J, K)
			*(*int32)(unsafe.Add(a, uint32(k))) = L
			*(*int32)(unsafe.Add(a, uint32(E+12))) = 15055
		}
	}
	return
}
func Fn22501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, Y, Z, h, c, n, s, t, u, o, v, p, aa, ab, w, x int32
	var y, z, A, B, C, d, e, D, E, i, ac, ad, F, ae, af, G int32
	var ag, ah, H, ai, aj, I, J, K, j, ak, L, f, b, N, g, O int32
	var P, k, al, Q, am, an, R, ao, ap, S, aq, ar, T, as, q, U int32
	var r, V, at, W, au, X int32
	l = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h <= l {
		goto b
	}
	n = 0
	s = l2 + n
	t = l3 + n
	u = h & 3
	if u == n {
		goto c
	}
	o = s
	v = u
	p = t
d:
	if c != 0 {
		goto e
	}
f:
	w = 4
	x = p + w
	y = o + w
	z = v - 1
	if z != 0 {
		o = y
		v = z
		p = x
		goto d
	}
	A = h & -4
	B = y
	C = x
g:
	if uint32(h) < 4 {
		goto b
	}
	d = B
	e = C
	D = A + 4
h:
	E = 0
	i = base.B2i32(c == E)
	if i == E {
		goto i
	}
j:
	if i == 0 {
		goto k
	}
l:
	if i == 0 {
		goto m
	}
n:
	if i == 0 {
		goto o
	}
p:
	I = 16
	J = 4
	K = D - J
	if J < K {
		d = d + I
		e = e + I
		D = K
		goto h
	}
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if j <= 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if Z != 0 {
		goto q
	}
	L = 3
r:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	b = ak<<(uint(L)%32) - f
	if b <= 0 {
		goto a
	}
	N = j & 3
	if 4 <= uint32(j) {
		goto s
	}
	U = l
t:
	r = l3 + U<<2
	V = N
u:
	if b != 0 {
		goto v
	}
w:
	X = V - 1
	if X != 0 {
		r = r + 4
		V = X
		goto u
	}
a:
	return
c:
	A = h
	B = s
	C = t
	goto g
e:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	base.MemoryCopy(m, aa, ab, c)
	goto f
i:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, ac, ad, c)
	goto j
k:
	F = 4
	ae = *(*int32)(unsafe.Add(a, uint32(e+F)))
	af = *(*int32)(unsafe.Add(a, uint32(d+F)))
	base.MemoryCopy(m, ae, af, c)
	goto l
m:
	G = 8
	ag = *(*int32)(unsafe.Add(a, uint32(e+G)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+G)))
	base.MemoryCopy(m, ag, ah, c)
	goto n
o:
	H = 12
	ai = *(*int32)(unsafe.Add(a, uint32(e+H)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+H)))
	base.MemoryCopy(m, ai, aj, c)
	goto p
q:
	L = 0
	goto r
s:
	g = l3
	O = l
x:
	P = 0
	k = base.B2i32(b == P)
	if k == P {
		goto y
	}
z:
	if k == 0 {
		goto A
	}
B:
	if k == 0 {
		goto C
	}
D:
	if k == 0 {
		goto E
	}
F:
	q = O + 4
	if j&2147483644 != q {
		g = g + 16
		O = q
		goto x
	}
	if N == 0 {
		goto a
	}
	U = q
	goto t
y:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = al + f
	am = int32(*(*uint8)(unsafe.Add(a, uint32(Q-1))))
	base.MemoryFill(m, Q, am, b)
	goto z
A:
	an = *(*int32)(unsafe.Add(a, uint32(g+4)))
	R = an + f
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(R-1))))
	base.MemoryFill(m, R, ao, b)
	goto B
C:
	ap = *(*int32)(unsafe.Add(a, uint32(g+8)))
	S = ap + f
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(S-1))))
	base.MemoryFill(m, S, aq, b)
	goto D
E:
	ar = *(*int32)(unsafe.Add(a, uint32(g+12)))
	T = ar + f
	as = int32(*(*uint8)(unsafe.Add(a, uint32(T-1))))
	base.MemoryFill(m, T, as, b)
	goto F
v:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	W = at + f
	au = int32(*(*uint8)(unsafe.Add(a, uint32(W-1))))
	base.MemoryFill(m, W, au, b)
	goto w
}
func Fn23137(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, b, r, k, s, t, u, v, w, i, c, j, h, x, l, y int32
	var z, A, B, n, C, D, E, d, e, o, f, F, p, G, H, I int32
	var J, K int32
	var g int64
	_, _, _ = w, H, J
	q = m.G0
	b = q - 384
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < r {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if t != -1 {
		goto d
	}
	if 4294967294 < uint64(l1+2147483647) {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[158]))))
	if u&1 == 0 {
		goto d
	}
	Fn23130(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	m.G0 = b + 384
	return l2
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26696(m, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897712
	w = Fn23272(m, b+4)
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
	x = 17
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(x)
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9357320
	Fn23613(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, z+752, b, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < B {
		goto b
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	D = Fn23298(m, b, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if n < 0 {
		goto f
	}
	d = n >> 5
g:
	if d == 0 {
		goto b
	}
	if D == 0 {
		goto b
	}
	e = b + 368
	o = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(e))) = 23897860
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	if d == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if F == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if p == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + p
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G + d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 24309368
	H = Fn23295(m, b, b+368, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn23827(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
f:
	d = C
	goto g
}
func Fn23187(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn23032(m, b+28, b+24, l2)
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
	Fn23036(m, B+20, c)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(ad)
	e = Fn25472(m, 2436)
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
	Fn23093(m, e, c+12, l2)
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
	Fn23113(m, l0, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
c:
	av = Fn23502(m, c)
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
	d = Fn23033(m, b+4, j+20)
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
	S = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[159])))
	f = S + r
f:
	T = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[160])))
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
	U = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[159])))
	g = U + y
g:
	V = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[160])))
	z = V
v:
	W = Fn28015(m, s, z)
	a = m.M
	h = base.B2i32(W == 0)
h:
	X = Fn23502(m, d)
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
	o = 9357320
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
	v = 9357320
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
	Fn26967(m, A, l1, 3)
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
	aj = Fn23097(m, e, ah)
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
func Fn23853(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	var B, C int64
	_, _, _, _, _ = e, h, k, o, z
	c = m.G0
	b = c - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	switch l2 + 10 {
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
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
l:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = Fn26707(m, l0, y+388)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
c:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23913916
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn26754(m, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
d:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23913916
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn26754(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	Fn23749(m, l0, l1+40, s, b+20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	Fn23748(m, l0, l1+40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	Fn23854(m, l0, l1, b+20)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = Fn26707(m, l0, n+772)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = Fn26707(m, l0, j+196)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = Fn26707(m, l0, g+1796)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = Fn26707(m, l0, d+452)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
b:
	return
}
func Fn24148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, c, v, w, k, x, y, z, A, B, l, d, C, D, n, o int32
	var p, f, e, q, r, g, h, s, b, i, t, E, F, G, H, I int32
	var j int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < v {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if w == 2 {
		goto d
	}
	k = l0 + 148
	x = Fn26563(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto d
	}
	Fn24144(m, l0, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = A
	Fn26564(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
f:
	d = 0
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d < C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	n = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if n == 0 {
		b = d
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o <= 0 {
		b = d
		goto c
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+140)))
	if p <= 0 {
		b = d
		goto c
	}
	f = n
	e = d
	q = p
g:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r != 0 {
		goto h
	}
	h = e
i:
	s = q - 1
	if s != 0 {
		f = f + 4
		e = h
		q = s
		goto g
	}
	b = h
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if i == 0 {
		j = b
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t <= b {
		j = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t - b
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+72))
	m.T0[F].(func(*base.Module, int32, int32, int32, int32, int32))(m, i, c+12, l2+b<<2, c+8, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = I + b
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
a:
	m.G0 = c + 16
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if l <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	goto a
b:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l2+e<<2))) = r
	g = e + 1
	if o <= g {
		b = g
		goto c
	}
	h = g
	goto i
}
func Fn24163(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, i, b, c, j, k, e, l, n, o, f, g, p, q, r, s int32
	var t, u, v, h, w, x, y, z, A, B, C, D, E, F, G, H int32
	_, _, _ = l, p, x
	d = 0
	i = m.G0
	b = i - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 12
	c = Fn26872(m, d, 8551538, l2)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 33
	l = Fn25464(m, b+24, 9213936, -1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch o {
	case 0:
		f = 9357320
		goto d
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	if c != 0 {
		goto i
	}
e:
	m.G0 = b + 80
	return
f:
	p = Fn25464(m, b+24, g, -1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	t = Fn26852(m, c, s, b+20, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if 0 < v {
		goto c
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(h)
	x = Fn25464(m, b+24, 9213929, -1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25471(m, b+24, t, z, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < B {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23922868
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn26857(m, c, C, b+8, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25474(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
d:
	g = f
	goto f
g:
	f = l1 + 5
	goto d
h:
	g = l1 + 5
	goto f
i:
	Fn26834(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, u, b, O, k, P, Q, v, c, g, w, R, S, T, U, l int32
	var V, x, h, i, y, W, n, j, o, z, A, B, d, X, C, Y int32
	var p, q, D, E, r, F, s, G, H, I, J, K, e, t, L, f int32
	var Z, aa, ab, ac, ad int32
	var ae int64
	N = m.G0
	u = 32
	b = N - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = u
	O = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330032
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929896
	k = Fn27063(m, l0+112, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 15819
	if l1 != 0 {
		goto f
	}
g:
	f = Fn25472(m, 64)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < ac {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	Fn27072(m, k, f, l2)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return l0
a:
	return 0
f:
	v = 1
	c = l1
i:
	g = c + 4
	w = Fn26713(m, g)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if w != 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < S {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
e:
	Fn27072(m, k, w, l2)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < U {
		goto c
	}
	l = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = int32(*(*int16)(unsafe.Add(a, uint32(c)+8)))
	if x < l {
		goto j
	}
	h = x >> 5
k:
	i = 5
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if y&1 != 0 {
		e = 255
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = base.I32_extend16_s(y)
	if n < 0 {
		goto l
	}
	j = n >> 5
m:
	if l < j {
		goto n
	}
	o = j
o:
	z = j - o
	if h < z {
		goto p
	}
	A = z
q:
	B = 0
	if B <= h {
		goto r
	}
	d = B
s:
	X = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = 23929682
	Y = base.B2i32(d < i)
	p = base.B2i32(i < d) - Y
	if d < i {
		goto t
	}
	q = i
u:
	if q <= 0 {
		e = p
		goto b
	}
	if n&2 != 0 {
		goto v
	}
	D = X
w:
	E = o<<1 + D
	if E == C {
		e = p
		goto b
	}
	r = E
	F = q + 1
	s = C
x:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if G == H {
		goto y
	}
	e = int32(uint32(G-H)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23929682
	if base.I32_extend8_s(e) != 0 {
		goto z
	}
	t = 0
A:
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if L != 0 {
		v = t
		c = L
		goto i
	}
	if t&255 == 0 {
		goto c
	}
	goto g
j:
	h = V
	goto k
l:
	j = W
	goto m
n:
	o = l
	goto o
p:
	A = h
	goto q
r:
	d = A
	goto s
t:
	q = d
	goto u
v:
	D = c + 10
	goto w
y:
	I = 2
	J = 1
	K = F - J
	if J < K {
		r = r + I
		F = K
		s = s + I
		goto x
	}
	e = p
	goto b
z:
	t = v
	goto A
h:
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(aa)
	*(*int32)(unsafe.Add(a, uint32(f))) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23929682
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn26754(m, f, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24453(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var G, s, t, c, j, u, b, d, v, f, k, w, x, l, n, y int32
	var z, A, o, p, B, C, g, e, H, h, q, i, D, I, r, E int32
	var F int32
	_ = H
	if l1 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = 1
	t = G - s
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t <= j+s {
		i = j
		goto a
	}
	u = 4
	b = j
	d = t
e:
	v = 2
	f = base.I32_div_s(b+d, v)
	k = f << (uint(v) % 32)
	w = *(*int32)(unsafe.Add(a, uint32(c+k)))
	if w&128 == 0 {
		g = f
		e = w
		goto b
	}
	x = f + 1
	if x == d {
		goto c
	}
	l = k + (c + u)
	n = x
f:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if y&128 != 0 {
		goto g
	}
	g = n
	e = y
b:
	H = base.B2i32(uint32(l1) < uint32(e&-256))
	if uint32(l1) < uint32(e&-256) {
		goto h
	}
	h = g
i:
	if uint32(l1) < uint32(e&-256) {
		goto j
	}
	q = d
k:
	if h+1 < q {
		b = h
		d = q
		goto e
	}
	i = h
a:
	D = c + i<<2
	I = *(*int32)(unsafe.Add(a, uint32(D)))
	if I&-256 != l1 {
		goto l
	}
	F = l1
m:
	return base.I64_extend_i32_u(F)<<32 | 83887360
d:
	return 0
c:
	A = f - 1
	if A == b {
		i = b
		goto a
	}
	o = k + (c - u)
	p = A
n:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B&128 == 0 {
		g = p
		e = B
		goto b
	}
	C = p - 1
	if C != b {
		o = o - 4
		p = C
		goto n
	}
	i = b
	goto a
g:
	z = n + 1
	if z != d {
		l = l + 4
		n = z
		goto f
	}
	goto c
h:
	h = b
	goto i
j:
	q = g
	goto k
l:
	r = D + 4
o:
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E&128 != 0 {
		r = r + 4
		goto o
	}
	F = E
	goto m
}
func Fn24455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn24725(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, p, q, r, e, s, f, h, t, c, u, v, w, x int32
	var y, z, A, B, C, i, D, E, F, g, G, H, j, I, k, J int32
	var K, L, l, N, O, P, Q, n, R, S int32
	var T, U int64
	var V float64
	_ = R
	o = m.G0
	b = o - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	d = Fn25595(m, b+24, l0+284)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+92))
	e = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = b + 72
	h = 8622361
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	t = Fn28022(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	c = b - -64
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto c
	}
	u = Fn28022(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
d:
	T = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn25615(m, d, b+16, b+8, b+60)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn24648(m, d, b+60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < y {
		goto e
	}
	Fn23065(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if i != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if g == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+208))
	j = m.T0[H].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+352)) = uint8(j)
	if j != 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+328)) = 4503599627370496
	n = -1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = n
b:
	R = Fn25590(m, d)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 80
		return
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32))(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	D = Fn24657(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn24939(m, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+212))
	V = m.T0[K].(func(*base.Module, int32) float64)(m, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(l0)+328)) = V
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+216))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = P
	goto i
}
func Fn24730(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	b = l0 + 1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch c - 48 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	case 13:
		goto d
	case 54:
		goto e
	case 61:
		goto f
	case 63:
		goto g
	case 68:
		goto h
	case 74:
		goto i
	}
a:
	return -1
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u != 0 {
		goto a
	}
	return 7
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t != 0 {
		goto a
	}
	return 6
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch q - 48 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		goto a
	}
i:
	p = Fn28015(m, b, 8633793)
	a = m.M
	if p != 0 {
		goto a
	}
	return 0
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l != 119 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if n != 111 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if o != 0 {
		goto a
	}
	return 2
g:
	h = Fn28015(m, b, 8607477)
	a = m.M
	if h == 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i != 110 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if j != 101 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k != 0 {
		goto a
	}
	return 1
f:
	g = Fn28015(m, b, 8400895)
	a = m.M
	if g != 0 {
		goto a
	}
	return 4
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d != 101 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if e != 119 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if f != 0 {
		goto a
	}
	return 3
l:
	return 5
k:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if s != 0 {
		goto a
	}
	return 7
j:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if r != 0 {
		goto a
	}
	return 6
}
func Fn25847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var u, v, l, w, x, y, z, A, n, B, f, o, C, D, E, F int32
	var G, H, I, J, K, g, p, L, N, O, P, b, c, h, i, Q int32
	var R, S, q, T, U, r, V, W, X, s, Y, t, Z, aa, ab, d int32
	var ac int32
	var ad, j, k, e int64
	_, _ = G, R
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto e
	}
	l = 0
	w = *(*int32)(unsafe.Add(a, uint32(l6)))
	if l < w {
		d = l
		goto b
	}
	Fn26986(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ad = Fn26985(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26988(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = base.I32_wrap_i64(ad)
	j = Fn26985(m, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = base.I32_wrap_i64(j)
	if l3 <= f {
		e = j
		b = f
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, o, z)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		e = j
		b = f
		goto c
	}
f:
	G = Fn26982(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26988(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = Fn26985(m, l1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = base.I32_wrap_i64(k)
	if l3 <= g {
		e = k
		b = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+16))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, p, I)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto f
	}
	e = k
	b = g
c:
	c = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	h = b - n + 1
	i = c + h
	if 0 <= i {
		goto g
	}
d:
	R = Fn27095(m, l4, i, l6)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	q = 0
	T = *(*int32)(unsafe.Add(a, uint32(l6)))
	if q < T {
		d = q
		goto b
	}
	Fn27091(m, l4, c<<1+h)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	s = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, r, l1, n, b, V+c<<2, h, l6)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	t = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	if t < Z {
		d = t
		goto b
	}
	Fn27091(m, l4, c+s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn26986(m, l1, base.I64_extend32_s(e))
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	d = s
b:
	ac = m.G0
	m.G0 = ac + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if i <= Q {
		goto h
	}
	goto d
	goto d
}
func Fn26062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn26254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, v, af, ag, aT, ah, ai, F, k, aj, w, l, ak, al, aU, G int32
	var H, aV, am, I, t, B, J, an, K, aW, ao, aX, L, N, h, n int32
	var o, ap, aq, C, aY, O, ar, aZ, a0, a1, u, as, at, au, av, D int32
	var E, P, Q, i, p, aw, ax, a2, R, S, a3, ay, T, az, x, y int32
	var q, aA, U, a4, aB, a5, V, aC, b, d, e, j, aD, r, aE, aF int32
	var a6, W, X, a7, aG, Y, aH, z, A, s, aI, Z, a8, aJ, a9, aa int32
	var aK, c, f, g, aL, aM, aN, ba, ab, bb, aO, ac, bc, bd, be, aP int32
	var ad, ae, aQ, aR int32
	aS = m.G0
	v = aS + -64
	m.G0 = v
	af = *(*int32)(unsafe.Add(a, _consts[161]))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if ag != 0 {
		goto v
	}
	O = l0
w:
	ar = *(*int32)(unsafe.Add(a, _consts[162]))
	aZ = *(*int32)(unsafe.Add(a, _consts[163]))
	a0 = *(*int32)(unsafe.Add(a, _consts[164]))
	a1 = *(*int32)(unsafe.Add(a, _consts[165]))
	u = int32(uint32(ar) >> 1)
	as = ar
	at = 0
x:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(a0+u<<1))))
	if ag == 0 {
		goto y
	}
	ba = Fn28015(m, O, a1+au<<1)
	a = m.M
	ab = ba
z:
	if ab < 0 {
		ad = u
		ae = at
		goto f
	}
	if ab != 0 {
		ad = as
		ae = u
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, _consts[166]))
	aO = bb + u<<1
	ac = int32(*(*int16)(unsafe.Add(a, uint32(aO))))
	if ac < 0 {
		goto A
	}
B:
	if l1 != 0 {
		goto C
	}
	aP = ac
D:
	aR = aP & 4095
E:
	m.G0 = v - -64
	return aR
g:
	aR = -1
	goto E
v:
	aT = Fn28022(m, l0)
	a = m.M
	if 60 <= uint32(aT) {
		goto F
	}
	ah = 0
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai == ah {
		C = v
		goto d
	}
	F = l0
	k = ai
	aj = ah
	w = v
G:
	l = F + 1
	if base.I32_extend8_s(k) < 0 {
		goto h
	}
	ak = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k&255)+uint32(_consts[167]))))
	switch al {
	case 0:
		goto h
	case 1:
		goto H
	case 2:
		h = l
		n = k
		o = ak
		goto c
	default:
	}
	h = l
	n = al
	o = 0
c:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(n)
	ap = w + 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aq != 0 {
		F = h
		k = aq
		aj = o
		w = ap
		goto G
	}
	C = ap
d:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aY)
	O = v
	goto w
F:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	goto g
e:
	h = t
	n = B
	o = N
	goto c
I:
	N = 1
	goto e
i:
	if I&255 == 0 {
		C = w
		goto d
	}
	t = F + 2
	B = I
J:
	if base.I32_extend8_s(B) < 0 {
		goto j
	}
	J = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[167]))))
	switch an {
	case 0:
		goto j
	case 1:
		goto K
	case 2:
		goto I
	default:
		h = t
		n = an
		o = J
		goto c
	}
H:
	if aj&255 != 0 {
		h = l
		n = k
		o = ak
		goto c
	}
	G = 0
	H = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if H < G {
		h = l
		n = k
		o = G
		goto c
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[167]))))
	am = 1
	if uint32(am) < uint32((aV-am)&255) {
		h = l
		n = k
		o = G
		goto c
	}
	I = H
	goto i
h:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	I = aU
	goto i
L:
	C = w
	goto d
k:
	if L&255 != 0 {
		t = t + 1
		B = L
		goto J
	}
	goto L
j:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	L = aX
	goto k
K:
	K = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if K < 0 {
		N = J
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[167]))))
	ao = 1
	if uint32((aW-ao)&255) <= uint32(ao) {
		L = K
		goto k
	}
	N = J
	goto e
y:
	av = 0
	D = O
	E = aZ + au<<1
	P = av
	Q = av
M:
	i = D + 1
	p = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if p == 0 {
		goto N
	}
	if p < 0 {
		goto l
	}
	aw = 1
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[167]))))
	switch ax {
	case 0:
		goto l
	case 1:
		goto O
	case 2:
		b = p
		d = i
		e = aw
		goto a
	default:
	}
	b = ax
	d = i
	e = 0
a:
	j = E + 1
	aD = 0
	r = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if r == aD {
		goto P
	}
	if r < 0 {
		goto m
	}
	aE = 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[167]))))
	switch aF {
	case 0:
		goto m
	case 1:
		goto Q
	case 2:
		c = r
		f = j
		g = aE
		goto b
	default:
	}
	c = aF
	f = j
	g = 0
b:
	if (c|b)&255 != 0 {
		goto R
	}
	aN = aD
S:
	ab = aN
	goto z
N:
	b = 0
	d = i
	e = P
	goto a
n:
	b = y
	d = q
	e = x
	goto a
T:
	b = y
	d = q
	e = 1
	goto a
o:
	az = D + 2
	x = 0
	if T&255 == x {
		goto U
	}
	y = T
	q = az
V:
	if base.I32_extend8_s(y) < 0 {
		goto p
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y&255)+uint32(_consts[167]))))
	switch aA {
	case 0:
		goto p
	case 1:
		goto W
	case 2:
		goto T
	default:
		b = aA
		d = q
		e = x
		goto a
	}
O:
	if P&255 != 0 {
		b = p
		d = i
		e = aw
		goto a
	}
	R = 0
	S = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if S < R {
		b = p
		d = i
		e = R
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[167]))))
	ay = 1
	if uint32(ay) < uint32((a3-ay)&255) {
		b = p
		d = i
		e = R
		goto a
	}
	T = S
	goto o
l:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	T = a2
	goto o
U:
	b = 0
	d = az
	e = x
	goto a
X:
	b = 0
	d = aC
	e = x
	goto a
q:
	aC = q + 1
	if V&255 != 0 {
		y = V
		q = aC
		goto V
	}
	goto X
p:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	V = a5
	goto q
W:
	U = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if U < 0 {
		goto n
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[167]))))
	aB = 1
	if uint32(aB) < uint32((a4-aB)&255) {
		goto n
	}
	V = U
	goto q
P:
	c = 0
	f = j
	g = Q
	goto b
r:
	c = A
	f = s
	g = z
	goto b
Y:
	c = A
	f = s
	g = 1
	goto b
s:
	aH = E + 2
	z = 0
	if Y&255 == z {
		goto Z
	}
	A = Y
	s = aH
aa:
	if base.I32_extend8_s(A) < 0 {
		goto t
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A&255)+uint32(_consts[167]))))
	switch aI {
	case 0:
		goto t
	case 1:
		goto ab
	case 2:
		goto Y
	default:
		c = aI
		f = s
		g = z
		goto b
	}
Q:
	if Q&255 != 0 {
		c = r
		f = j
		g = aE
		goto b
	}
	W = 0
	X = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if X < W {
		c = r
		f = j
		g = W
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[167]))))
	aG = 1
	if uint32(aG) < uint32((a7-aG)&255) {
		c = r
		f = j
		g = W
		goto b
	}
	Y = X
	goto s
m:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	Y = a6
	goto s
Z:
	c = 0
	f = aH
	g = z
	goto b
ac:
	c = 0
	f = aK
	g = z
	goto b
u:
	aK = s + 1
	if aa&255 != 0 {
		A = aa
		s = aK
		goto aa
	}
	goto ac
t:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aa = a9
	goto u
ab:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if Z < 0 {
		goto r
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[167]))))
	aJ = 1
	if uint32(aJ) < uint32((a8-aJ)&255) {
		goto r
	}
	aa = Z
	goto u
R:
	aL = 255
	aM = b&aL - c&aL
	if aM == 0 {
		D = d
		E = f
		P = e
		Q = g
		goto M
	}
	aN = aM
	goto S
f:
	aQ = int32(uint32(ad+ae) >> 1)
	if u != aQ {
		u = aQ
		as = ad
		at = ae
		goto x
	}
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = -122
	goto B
C:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	bd = base.B2i32(bc == 0) | int32(uint32(ac&16384)>>14)
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(bd)
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	aP = be
	goto D
}
func Fn26400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, O, w, P, x, Q, f, R, S, g, T, y, h, i, z int32
	var j, U, A, k, V, B, o, C, D, p, W, X, E, Y, Z, aa int32
	var c, F, G, ab, ac, H, I, ad, q, ae, J, r, K, s, t, af int32
	var L, u, ag, v, d, e, ah, l, ai, n int32
	_, _ = af, ag
	N = m.G0
	b = N - 16
	m.G0 = b
	if l0 != 0 {
		goto f
	}
g:
	w = 24299664
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < P {
		n = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	n = w
b:
	m.G0 = b + 16
	return n
h:
	x = Fn26872(m, 8582081, 24299584, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = Fn26859(m, x, 24299680, x, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < S {
		l = 24299664
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(g) <= 127 {
		goto i
	}
j:
	y = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(y)
	h = l0 + 2
	i = b + 13
	z = 4
l:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto m
	}
n:
	A = 0
o:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(A)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto p
	}
q:
	B = 0
r:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(B)
	o = 2
	C = z - o
	if o < C {
		h = h + 4
		i = i + o
		z = C
		goto l
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(D)
	p = Fn26859(m, f, b+12, D, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X <= 0 {
		goto s
	}
	E = Fn26859(m, f, 24299693, 0, l1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if p != 0 {
		goto t
	}
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < aa {
		d = E
		e = 24299664
		goto c
	}
	c = E
v:
	F = b + 4
	G = 0
	if l1 != 0 {
		goto w
	}
x:
	s = 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = base.B2i32(t == 4)
	if t == 4 {
		goto y
	}
	L = 24299664
z:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = base.B2i32(0 < u)
	if 0 < u {
		goto A
	}
	v = L
B:
	if 0 < u {
		d = c
		e = v
		goto c
	}
	if t == 4 {
		d = c
		e = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 3
	d = c
	e = 24299664
c:
	if d == 0 {
		l = e
		goto d
	}
	Fn26834(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	l = e
d:
	if f == 0 {
		n = l
		goto b
	}
	Fn26834(m, f)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	n = l
	goto b
f:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if O != 0 {
		goto h
	}
	goto g
a:
	return 0
i:
	T = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[168])))
	if int32(uint32(T)>>(uint(g)%32))&1 != 0 {
		y = g
		goto k
	}
	goto j
m:
	U = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[168])))
	if int32(uint32(U)>>(uint(j)%32))&1 != 0 {
		A = j
		goto o
	}
	goto n
p:
	V = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[168])))
	if int32(uint32(V)>>(uint(k)%32))&1 != 0 {
		B = k
		goto r
	}
	goto q
s:
	c = p
	goto v
t:
	Fn26834(m, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto u
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ab {
		s = G
		goto e
	}
	if c != 0 {
		goto C
	}
	K = 1
D:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto x
C:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if H&-268435456 == -536870912 {
		goto E
	}
	J = 0
	r = G
F:
	if F != 0 {
		goto G
	}
H:
	if r != 0 {
		s = r
		goto e
	}
	K = 17
	goto D
E:
	I = H & 268435455
	if I != 0 {
		goto I
	}
	q = 24327688
J:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	J = ae
	r = q + 4
	goto F
I:
	ad = *(*int32)(unsafe.Add(a, uint32(ac+20)+4))
	q = ad + I<<2
	goto J
G:
	*(*int32)(unsafe.Add(a, uint32(F))) = J
	goto H
y:
	L = s
	goto z
A:
	v = 24299664
	goto B
}
func Fn26444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn26456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, z, A, B, r, h, s, i, f, c, j, k, l, g, C int32
	var t, D, E, F, n, d, e, u, G, o, v, p, q, H, w, x int32
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	A = m.T0[z].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = A & 2147483647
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
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	m.G0 = b + 32
	w = 0
	if w <= H {
		goto l
	}
	x = w
m:
	return x
a:
	return 0
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, b+12, b+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		q = l
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = c
	e = F
	goto b
f:
	n = f
	goto g
h:
	u = 1
	G = base.I32_rem_s(h, e-u)
	o = G + u
	goto i
l:
	x = q
	goto m
}
func Fn27025(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = int32(*(*uint8)(unsafe.Add(c, uint32(int32(uint32(d)>>4))+uint32(_consts[169]))))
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
	i = int32(uint32(g&240)>>4) + 24330649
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
	i = b&15 + 9211293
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
	n = int32(uint32(b)>>4) + 24330649
	o = d & 7
	goto c
e:
	if 239 < uint32(d) {
		goto h
	}
	n = d&15 + 9211293
	o = int32(uint32(b) >> 5)
	goto c
}
func Fn27250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, b, t, u, v, e, f, w, x, g, h, i, j, k, l, y int32
	var z, n, A, B, C, D, d, o, p, E, F, q, r, s int32
	_, _, _, _ = t, w, y, E
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	t = Fn27383(m, l0, 9356783, c+-16)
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
	f = 8421587
d:
	w = Fn27383(m, l0, 0+f, c+-32)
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
	f = 8990880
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
	y = Fn27383(m, l0, 9285342, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	A = Fn28022(m, l2+n)
	a = m.M
	d = A + n + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+l2))))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if uint32((o-32)&255) < 95 {
		goto i
	}
	p = 8421587
j:
	E = Fn27383(m, l0, p, b)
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
	B = Fn27383(m, l0, 9283531, c+-48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = B + D - 2
	goto h
i:
	p = 8990880
	goto j
}
func Fn27929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, c, k int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	return k
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[69]))
	if f != 0 {
		goto f
	}
	g = 25711880
	*(*int32)(unsafe.Add(b, _consts[69])) = g
	h = g
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
	*(*int32)(unsafe.Add(b, _consts[6])) = 25
l:
	c = -1
a:
	k = c
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	h = f
	goto g
h:
	if a&-128 == 57216 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[6])) = 25
	goto l
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn27955(m *base.Module, l0 int32) int32 {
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
	aR = 25711912
	aS = *(*int32)(unsafe.Add(a, _consts[170]))
	if aS != aR {
		goto l
	}
m:
	A = *(*int32)(unsafe.Add(a, _consts[171]))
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
	aZ = Fn28033(m, c, f, 0)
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
	ar = *(*int32)(unsafe.Add(a, _consts[172]))
	if ar != 0 {
		goto B
	}
	t = G
C:
	av = *(*int32)(unsafe.Add(a, _consts[173]))
	if av != 0 {
		goto D
	}
	u = t
E:
	H = *(*int32)(unsafe.Add(a, _consts[174]))
	if H != 0 {
		goto F
	}
	W = u
G:
	an = W
	goto A
B:
	as = *(*int32)(unsafe.Add(a, _consts[172]))
	at = Fn27955(m, as)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		t = at
		goto C
	}
c:
	return 0
D:
	aw = *(*int32)(unsafe.Add(a, _consts[173]))
	ax = Fn27955(m, aw)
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
	aB = 25711912
	aC = *(*int32)(unsafe.Add(a, _consts[170]))
	if aC != aB {
		goto J
	}
K:
	w = *(*int32)(unsafe.Add(a, _consts[171]))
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
	aJ = Fn28033(m, b, e, 0)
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
	Fn27835(m)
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
	aN = Fn27955(m, d)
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
	Fn27835(m)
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
