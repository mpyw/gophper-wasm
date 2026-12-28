//go:build !arm64 && !amd64

package p163

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p162"
	"unsafe"
)

func Fn114(m *base.Module, l0 int32) {
	a := m.M
	var t, b, n, c, u, v, w, x, y, z, o, A, f, B, g, d int32
	var C, p, D, q, h, i, E, j, F, r, k, l, s, G, H, e int32
	var I, J, K int32
	t = m.G0
	b = t - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == 0 {
		goto d
	}
	c = n
e:
	Fn7596(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 8928772
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8446878
	Fn7598(m, 2, b - -64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9187207
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8669752
	Fn7598(m, 2, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8670722
	Fn7598(m, 2, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8801432
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z != 0 {
		goto f
	}
	o = 8716829
g:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	Fn7598(m, 2, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	if g == 0 {
		goto j
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H != 0 {
		e = g
		goto c
	}
b:
	e = 9125756
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 8816614
	Fn7598(m, 2, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn7599(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn9028(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	m.G0 = b + 80
	return
d:
	c = 9748244
	goto e
a:
	return
f:
	o = 8716161
	goto g
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if B != 0 {
		e = f
		goto c
	}
	goto i
j:
	d = Fn11250(m, 25634036, 8816600, 14)
	a = m.M
	if d == 0 {
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if C != 6 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if D == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if q != 0 {
		goto k
	}
l:
	s = 0
m:
	if s == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	e = G + 16
	goto c
k:
	h = 0
	i = q - 1
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = int32(uint32(h+i) >> 1)
	F = *(*int32)(unsafe.Add(a, uint32(E+j<<3)))
	r = Fn333(m, p+16, F)
	a = m.M
	if r < 0 {
		goto o
	}
	if r == 0 {
		goto p
	}
	k = j + 1
	l = i
q:
	if k <= l {
		h = k
		i = l
		goto n
	}
	goto l
o:
	k = h
	l = j - 1
	goto q
p:
	s = 1
	goto m
}
func Fn139(m *base.Module, l0 int32, l1 float64) int32 {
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
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn9536(m, X, 1, 8681674, c)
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
	b = Fn319(m)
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
	Fn338(m, af, 0)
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
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn9536(m, Z, 1, 8681674, c+16)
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
func Fn179(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, e, c, o, p, q, f, r, s, t, g, h, i, u, v, w int32
	var x, y, z, d, b, j, A, B, C, D, k, l, E, F, G, H int32
	var I int32
	var J, K int64
	_ = y
	n = m.G0
	e = 16
	c = n - e
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9561(m, o, f, 9067766, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	h = g - 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+212))
	if w != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 16
	return
d:
	f = l0 + e
	goto e
b:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn146(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
g:
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = Fn9569(m, l1, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = b - 24
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if A != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b-20)))
	if B != 2 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b-8)))
	Fn9438(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
c:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(d)+216))
	*(*int32)(unsafe.Add(a, uint32(b-20))) = l
	switch l - k {
	case 0:
		goto h
	case 1:
	case 2:
		goto i
	default:
		goto a
	}
	K = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	*(*int64)(unsafe.Add(a, uint32(b-16))) = K
	F = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b-4))) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+60))
	H = Fn9494(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b-8))) = H
	goto a
h:
	J = int64(*(*int32)(unsafe.Add(a, uint32(d)+56)))
	*(*int64)(unsafe.Add(a, uint32(b-16))) = J
	goto a
i:
	E = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b-16))) = E
	goto a
}
func Fn231(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn11253(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	c = 9365856
c:
	q = Fn11253(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn9574(m, b+16, 8445902, 3, base.B2i32(s != 0))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	J = *(*float32)(unsafe.Add(a, uint32(c+8)))
	Fn9572(m, b+16, 8480698, 6, base.I32_trunc_sat_f32_s(J))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e != 0 {
		goto d
	}
	Fn9573(m, b+16, 8892732, 11)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Fn27955(m, f)
	a = m.M
	d = Fn11250(m, x, f, y)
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
	G = Fn11300(m, i, b+16)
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
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto h
	}
a:
	return
d:
	Fn9577(m, b+16, 8892732, 11, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto e
f:
	z = Fn11253(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	B = Fn27955(m, g)
	a = m.M
	Fn9579(m, l1, g, B, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	i = D
	goto g
}
func Fn427(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, k, n, 0, l, j)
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
	d = Fn11250(m, A, 8698426, 3)
	a = m.M
	if d != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	D = Fn9980(m, C, 8996580, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	g = 1
	Fn9524(m, g, g)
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
	Fn11869(m, p, 8665707, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e = Fn14289(m, q+16, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if e == 0 {
		goto j
	}
	c = Fn13608(m, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn14230(m, e)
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
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9652(m, S, T, 8893217, 2, c+588, U)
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
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	I = Fn9980(m, H, 8665306, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
k:
	O = *(*int32)(unsafe.Add(a, _consts[7]))
	P = Fn9980(m, O, 8665306, 0)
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
func Fn456(m *base.Module, l0 int32, l1 int32) {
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
	C = Fn516(m, 0, U, 1)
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
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = Fn9569(m, l1, W)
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
	Fn9524(m, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		return
	}
a:
	return
b:
	D = 0
	Fn8924(m, D, 2, 8897616, D)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, _consts[9]))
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
	n = Fn516(m, h, 0, 1)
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
	w = Fn17029(m, n)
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
	Fn8924(m, x, 2, 8908929, x)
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
	z = Fn9542(m, c, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if z == 0 {
		goto p
	}
	B = Fn516(m, 0, z, 1)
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
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	if A == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Fn9525(m, 5, 1, R+16, 0, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
q:
	Fn9525(m, 9, 1, 0, 34, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
}
func Fn492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, h, u, i, j, v, b, k, w, g, x, y, l int32
	var z, d, n, A, o, p, B, e, f, C, q, D int32
	r = m.G0
	c = r - 256
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto c
	}
	h = Fn14949(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, _consts[10]))
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 256
	return
c:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
d:
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	if i == 0 {
		goto h
	}
	b = i
i:
	k = h
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g = base.I32_rem_s(w+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == g {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+g<<2))) = k
	l = Fn14949(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		k = l
		goto j
	}
	goto e
h:
	j = Fn9514(m, 1, 72)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = j
	b = j
	goto i
k:
	y = base.I32_rem_s(base.I32_extend8_s(g+1), int32(16))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	goto l
m:
	o = base.I32_rem_s(n+1, int32(16))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = o
	p = *(*int32)(unsafe.Add(a, uint32(d+o<<2)))
	if p != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)+68))
	A = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if n != A {
		goto m
	}
	goto g
n:
	Fn14955(m, p, c, 256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = Fn27955(m, c)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	q = f + 16
	if e != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(D)
	goto b
o:
	base.MemoryCopy(m, q, c, e)
	goto p
}
func Fn523(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, w, d, b, x, y, g, p, z, A, e, q, B, h, C, D int32
	var r, E, i, F, G, s, j, H, I, t, J, k, K, L, u, N int32
	var O, l, n, v, P, Q, R, f, S, T, U, c int32
	o = 0
	w = m.G0
	d = w - 16
	m.G0 = d
	b = Fn16444(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	if b == 0 {
		c = o
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if y == 7 {
		goto i
	}
	j = Fn517(m, l0, d+15, 5, 0, 8501414)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if I == 0 {
		goto k
	}
	k = j
l:
	K = Fn16457(m, b, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K <= 0 {
		u = k
		goto c
	}
	c = b
b:
	m.G0 = d + 16
	return c
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 303
	goto h
d:
	Fn441(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = b
	goto b
c:
	Fn17028(m, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn441(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	l = 0
	if b == l {
		f = l
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == 0 {
		f = l
		goto f
	}
	v = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.B2i32(P != 0) | base.B2i32(n < 3)
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q+v<<2)))
	f = R
f:
	if f != 0 {
		goto m
	}
	Fn16448(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	c = o
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if p == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = A
	q = p
o:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if B != 0 {
		goto p
	}
q:
	s = q - 1
	if s != 0 {
		e = e + (z<<1&8 ^ 24)
		q = s
		goto o
	}
	c = b
	goto b
n:
	c = b
	goto b
p:
	h = Fn517(m, e, d+15, 5, 1, 8501414)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if h == 0 {
		goto r
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if D == 0 {
		goto s
	}
	i = h
t:
	F = Fn16457(m, b, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F <= 0 {
		u = i
		goto c
	}
	goto q
r:
	c = b
	goto b
s:
	r = Fn17029(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	i = r
	goto t
j:
	c = b
	goto b
k:
	t = Fn17029(m, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if t == 0 {
		goto d
	}
	k = t
	goto l
m:
	Fn17028(m, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn580(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, n, e, o, v, p, h, i, w, q, x, y, c, d, z int32
	var r, s, f, t, A, g, B, C, j, D, E, k, F, G, l, H int32
	var I int32
	u = m.G0
	b = u - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	if n < 0 {
		goto d
	}
	p = n
e:
	h = Fn15808(m, l0+152, p)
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
	d = Fn9485(m, c&-8+24)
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
	g = Fn9469(m)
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
	Fn10032(m, k, F, G, l, 2, b, l, l)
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
b:
	m.G0 = b + 48
	return
d:
	e = 0
	o = Fn15806(m, 1, e, e, e, e)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, _consts[11])) = o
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
func Fn592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, i, t, g, u, j, c, d, v, k, w int32
	var l, e, f, x, n, y, h int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	q = Fn9560(m, p, 8701652, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto c
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 7
	t = base.I32_rem_s(s, i)
	g = base.I32_rem_u_s((t+8)&255, i)
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch u - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = 4
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[13])))
	e = Fn27955(m, l)
	a = m.M
	f = Fn9485(m, e&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	n = f + 16
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(y)
	h = 262
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[12])))
	c = Fn27955(m, j)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	k = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(w)
	h = 262
	goto b
i:
	base.MemoryCopy(m, k, j, c)
	goto j
g:
	base.MemoryCopy(m, n, l, e)
	goto h
}
func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn9438(m, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = Fn9485(m, l3&-8+24)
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
	e = Fn9485(m, l3&-8+24)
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
	Fn1036(m, l4, l4+120, i, 3, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn11796(m, b+32)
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
func Fn1128(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9542(m, d, l)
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
	q = Fn9542(m, e, p)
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
	g = Fn12257(m, c, -1, w)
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
	B = Fn12429(m, U, 0, c, s)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if B == 0 {
		goto q
	}
	Fn1506(m, B, l1, t)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9525(m, E, G, 0, H, F)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto b
f:
	k = 1
	Fn9524(m, k, 2)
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
	Fn11869(m, 0, 9034556, b)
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
	A = 9908232
t:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A)+9)))
	Fn1201(m, 5, W)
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
	Fn1201(m, 11, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = 9154517
i:
	S = m.G0
	c = S - 32
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if l != 0 {
		goto j
	}
k:
	U = Fn27947(m, l1, base.I32_extend8_s(l))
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
	av = Fn12586(m, l0, R, Q)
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
	g = 9298509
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
	Y = Fn12586(m, l0, I, H)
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
	ar = Fn27947(m, e, base.I32_extend8_s(u))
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
	an = Fn12586(m, l0, 5, 9155583)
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
	al = Fn12586(m, l0, 5, 9155599)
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
	aj = Fn12586(m, l0, 4, 9155565)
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
	ah = Fn12586(m, l0, 6, 9155422)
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
	af = Fn12586(m, l0, 4, 9155434)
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
	ad = Fn12586(m, l0, 4, 9155429)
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
	ab = Fn12586(m, l0, 5, 9155486)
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
func Fn1751(m *base.Module, l0 int32) int32 {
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
	h = Fn27955(m, g)
	a = m.M
	if 1073741824 <= uint32(h) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = h<<2 | 1
	f = Fn9486(m, z, n)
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
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn1744(m, l0, x, 8539958, c)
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
	B = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn1744(m, l0, B, 8539958, c+16)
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
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, r, g, h, e, i, s, t, c, j, k, l, u, n, b int32
	var d, v, w, x, y, z, A, B, o, C, f, D, E, F int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if r == 7 {
		goto f
	}
	Fn1803(m, l0, l1, l2, l3)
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h&32 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h | 32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if i != 0 {
		goto g
	}
	f = e
h:
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = D & -33
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = t
	j = i
i:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	switch k {
	case 0:
		goto c
	default:
		n = k
		b = c
	case 10:
		goto j
	}
k:
	if n&255 == 7 {
		goto l
	}
	Fn1803(m, b, l1, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	o = j - 1
	if o != 0 {
		c = c + (s<<1&8 ^ 24)
		j = o
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = C
	goto h
j:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = u
	b = l + 8
	goto k
l:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(v) < 2 {
		goto d
	}
	w = Fn11278(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if y&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z - 1
d:
	Fn1807(m, b, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto c
	}
a:
	return
}
func Fn2402(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, e, o, f, p, q, c, r, s, t, u, i, h, v, b, w int32
	var j, x, g, k, y, l, z, d int32
	var A, B, C, D, E int64
	n = m.G0
	e = n - 16
	m.G0 = e
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 6 {
		goto c
	}
	c = Fn11641(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = Fn2364(m, c+16, s, e+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < i {
		goto e
	}
	g = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if k&64 != 0 {
		d = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = g
		goto a
	}
	if k&128 != 0 {
		goto g
	}
	Fn9438(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = g
a:
	m.G0 = e + 16
	return d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p&64 != 0 {
		d = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	d = f
	goto a
b:
	return 0
d:
	d = 0
	goto a
e:
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	Fn2371(m, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	b = Fn9464(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(j)
	A = *(*int64)(unsafe.Add(a, _consts[16]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 188978561024
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	g = j
	goto f
g:
	Fn27978(m, c)
	a = m.M
	d = g
	goto a
}
func Fn2467(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9542(m, d, q)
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
	Fn9525(m, g, i, 0, j, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	y = Fn2468(m, J, K, e+16, D, c)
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
	Fn2380(m, b-8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = b - 52
	l = c
	goto b
i:
	Fn2380(m, b-8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = c
	l = b - 52
	goto b
j:
	Fn2380(m, b-8)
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
	Fn9524(m, p, 2)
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
	f = Fn9545(m, u, 2)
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
func Fn2608(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2371(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if w == 8 {
		goto c
	}
	i = 0
d:
	x = Fn9561(m, v, i, 9066408, b)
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
	Fn2371(m, j)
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
	*(*int32)(unsafe.Add(a, _consts[23])) = K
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
	Fn11869(m, l, 8621991, l)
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
	Fn9536(m, 0, o, 8893817, 0)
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
	Fn2379(m, j, 8879369)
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
func Fn2612(m *base.Module, l0 int32, l1 int32) {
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
	Fn2371(m, e)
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
	o = *(*int32)(unsafe.Add(b, _consts[22]))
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
	p = Fn9561(m, l, c, 9287631, a)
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
	Fn2371(m, g-16)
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
	Fn22828(m, d, B, C, D, E, F, G)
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
	Fn11869(m, h, 8621991, h)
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
	Fn22827(m, d, v, w, x, y, z)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, g, h, i, s, f, t, d, u int32
	var e, v, j, w, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn2847(m, l0, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto b
	}
	k = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	m.G0 = b + 16
	return
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) <= 127 {
		goto d
	}
	if uint32(c) <= 2047 {
		goto e
	}
	if uint32(c) <= 65535 {
		goto f
	}
	r = int32(uint32(c)>>12)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	g = b + 9
	h = int32(uint32(c)>>18) | -16
	i = 3
g:
	s = int32(uint32(c)>>6)&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(h)
	f = i
h:
	t = c&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(b+7+f))) = uint8(t)
	d = f + 1
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(d+(b+7)))) = uint8(u)
	e = Fn9459(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(w)
	k = 262
	goto c
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(c)
	d = 1
	goto i
e:
	q = int32(uint32(c)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(q)
	f = 1
	goto h
f:
	g = b + 8
	h = int32(uint32(c)>>12) | -32
	i = 2
	goto g
j:
	base.MemoryCopy(m, j, b+7, d)
	goto k
}
func Fn3278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = 25403840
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
	e = 25337536
	f = -15486
	goto b
h:
	e = 25335648
	f = -328
	goto b
f:
	v = j | 64
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(v)
	goto g
}
func Fn3318(m *base.Module, l0 int32, l1 int32) int32 {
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
	R = Fn3141(m, b, l1)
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
	P = Fn3131(m, b, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = P
	goto b
m:
	N = Fn3134(m, b, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = N
	goto b
l:
	K = Fn3128(m, b, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = K
	goto b
k:
	I = Fn3147(m, b, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	d = I
	goto b
j:
	G = Fn3149(m, b, l1)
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
	v = *(*int32)(unsafe.Add(a, uint32(f<<5+e<<2)+uint32(_consts[24])))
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
	h = Fn3142(m, c, l1, 0)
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
	E = Fn3138(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = E
	goto b
c:
	y = Fn3136(m, b)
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
	t = Fn3336(m, b)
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
	j = Fn3119(m, B, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if j == 0 {
		l = 2
		goto t
	}
	Fn3137(m, c, j)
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
func Fn3475(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn3527(m, l0, 181, e+12)
	a = m.M
	j = Fn3527(m, l0, 178, e+8)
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
	c = Fn3317(m, ai, o, o)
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
	Fn2992(m, l1, aA)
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
	ar = Fn2990(m, H, ap, aq)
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
	ax = Fn2995(m, H, au, av, aw)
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
func Fn3520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, h, i, C, D, E, F, G, j, k, H, d, l, n, I int32
	var J, o, K, e, L, p, q, r, N, O, P, Q, f, s, t, R int32
	var S, u, T, g, U, v, w, x, V, W, X, Y, y, z, Z, b int32
	var c, aa int32
	A = m.G0
	m.G0 = A - 32
	B = m.G0
	if B < 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch h - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	switch h - 161 {
	case 0:
		goto h
	default:
	case 12:
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if z == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = z - 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = Z
j:
	b = 1
a:
	c = b
b:
	aa = m.G0
	m.G0 = aa + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if s == 0 {
		goto k
	}
	t = s - 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	S = *(*int32)(unsafe.Add(a, uint32(R+t<<2)))
	u = S
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = T
	g = 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(U)+136))
	if v == 0 {
		b = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		b = g
		goto a
	}
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = x
	if x == 0 {
		b = g
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if W == 0 {
		goto m
	}
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = 3
	c = 1
	goto b
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto o
	}
	n = l - 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	J = *(*int32)(unsafe.Add(a, uint32(I+n<<2)))
	o = J
p:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = K
	e = 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(L)+136))
	if p == 0 {
		b = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q == 0 {
		b = e
		goto a
	}
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = r
	if r == 0 {
		b = e
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if O == 0 {
		goto q
	}
r:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(Q)+144)) = 3
	c = 1
	goto b
f:
	Fn3467(m, l0, l1, 28)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = k - 1
s:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = H
	c = 0
	goto b
g:
	i = Fn3474(m, l0, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = i
	if i == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto t
	}
u:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+144)) = 3
	c = 1
	goto b
c:
	return 0
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto u
o:
	o = 0
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto r
k:
	u = 0
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto n
	goto d
}
func Fn3667(m *base.Module, l0 int32, l1 int32) int32 {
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
	D = Fn3668(m, f, l1)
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
	Fn8924(m, l, 2, 8552143, l)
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
	K = Fn3667(m, J, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	c = K & d
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = Fn3668(m, G, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	c = H & d
	goto a
}
func Fn3699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3932(m, p, 2729, l2)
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
	q = Fn9502(m, B, C, G, 17)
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
	l = Fn9502(m, r, s, w, 17)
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
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3932(m, p, 2849, l2)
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
	q = Fn9502(m, B, C, G, 17)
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
	l = Fn9502(m, r, s, w, 17)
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
func Fn3820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3932(m, p, 2850, l2)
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
	q = Fn9502(m, B, C, G, 17)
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
	l = Fn9502(m, r, s, w, 17)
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
func Fn3921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3932(m, p, 2951, l2)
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
	q = Fn9502(m, B, C, G, 17)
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
	l = Fn9502(m, r, s, w, 17)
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
func Fn3979(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, c, d, s, t, u, v, w int32
	var x, y, z, g, A, B, C, h, D, E, F, i, G, H, j int32
	var e int64
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 76
	if n == 8 {
		goto c
	}
	f = 0
d:
	p = Fn9561(m, l, f, 9067766, b - -64)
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
	i = Fn11845(m, 0, 8429339, b+48)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, b+16)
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
	Fn11869(m, 0, 8893983, b+32)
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
func Fn3986(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, n, o, p, g, q, r, s, e, f, t, u, v, w, x int32
	var y, z, d, h, A, i, B, C, D, E, F, j, G, H, k int32
	var I, l int64
	c = m.G0
	b = c + -64
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if o == 8 {
		goto d
	}
	g = 0
e:
	q = Fn9561(m, n, g, 9067766, c+-16)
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
	Fn11869(m, i, 8853752, i)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, c+-48)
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
	j = Fn11845(m, 0, 8429339, c+-32)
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
func Fn3998(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -8
	if p == 8 {
		goto d
	}
	g = 0
e:
	r = Fn9561(m, o, g, 8719011, c+-32)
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
	Fn11869(m, n, 8467332, n)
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
	Fn9533(m, i, 9211118, 0)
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
	Fn11869(m, 0, 8914978, b)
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
	Fn11869(m, 0, 8893983, c+-48)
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
	Fn11869(m, l, 8467401, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4602(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto g
	}
	n = b
h:
	if n != 0 {
		goto i
	}
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
f:
	Fn9524(m, 1, 2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto b
	}
a:
	return
c:
	P = Fn4601(m, l1, e, i, j, 1)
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
	Fn9525(m, 3, 1, L+16, 0, e)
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
	G = *(*int32)(unsafe.Add(a, _consts[28]))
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
	I = Fn9548(m, o, c+12, 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	Fn9525(m, 9, 2, 0, 1, o)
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
func Fn4683(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn9525(m, 3, 1, P+16, 0, h)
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
	Fn9524(m, r, r)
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
	S = Fn9548(m, q, f+12, 2)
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
	N = *(*int32)(unsafe.Add(a, _consts[29]))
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
	Fn9525(m, 9, 1, 0, 18, h)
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
	Fn9525(m, 9, 2, z, z, q)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(f))) = 2147483647
	Fn9533(m, 2, 8957879, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
n:
	A = 0
	Fn11869(m, A, 8915501, A)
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
func Fn4782(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9560(m, o, 8389964, b+32)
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
	w = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if w != 1 {
		goto c
	}
	if g&128 != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	h = 0
	y = Fn10001(m, x, h, 8401616, h)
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
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	f = 0
	u = Fn10001(m, t, f, 8490495, f)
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
	A = Fn4880(m, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	E = Fn10001(m, D, 0, 8787063, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H = Fn4783(m, j+200, G)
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
	N = Fn4818(m, L, b+44)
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
	P = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = Fn10001(m, P, 0, 8580213, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = 8629322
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
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 22782304
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 22780336
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 22780320
	*(*int32)(unsafe.Add(a, uint32(b+16))) = h
	l = j + i + 6643
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 22779568
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 22777584
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 22777568
	q = Fn11845(m, l, 8558266, b)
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
	u = Fn11843(m, l2, o, 8896115, b+48)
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
	s = Fn11843(m, l2, n, 8896012, b - -64)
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
func Fn4851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, p, q, r, s, e, t, b, f, g, h, u, v, w, c int32
	var i, x, y, z, j, A, B, k, C, D, l, E, F, n, G, H int32
	var I int32
	_, _ = u, x
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[33])) = uint8(d)
	o = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if o == d {
		goto c
	}
d:
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[35])) = uint8(I)
	return 0
c:
	p = 0
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(p)
	Fn11312(m, 25545380)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[37])) = 8
	Fn11312(m, 25545332)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	Fn11312(m, 25545288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 8
	*(*int32)(unsafe.Add(a, _consts[40])) = 0
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if e != 0 {
		goto e
	}
f:
	F = 0
	*(*uint8)(unsafe.Add(a, _consts[34])) = uint8(F)
	n = *(*int32)(unsafe.Add(a, _consts[42]))
	if n != 0 {
		goto g
	}
b:
	*(*int64)(unsafe.Add(a, _consts[42])) = 0
	H = 0
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(H)
	goto d
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	if t != 0 {
		goto h
	}
	l = e
i:
	Fn9438(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	goto f
h:
	b = 8
	f = 0
j:
	g = *(*int32)(unsafe.Add(a, _consts[41]))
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
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = f + 1
	C = *(*int32)(unsafe.Add(a, _consts[44]))
	if uint32(k) < uint32(C) {
		b = b + 12
		f = k
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	l = D
	goto i
k:
	u = Fn9230(m, h, 3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[41]))
	c = w
	goto l
m:
	x = Fn9230(m, i, 3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[41]))
	j = z
	goto n
g:
	Fn9438(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4957(m *base.Module, l0 int32, l1 int32) {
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
	Fn10032(m, w, i, x, g, h, h, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[45]))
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
	C = *(*int32)(unsafe.Add(a, _consts[46]))
	Fn11869(m, C, 8754968, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = 8
	f = 0
a:
	Fn11796(m, g)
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
func Fn5004(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, q, s, 0, r, p)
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
	U = Fn9980(m, z, 8490397, z)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
e:
	l = 1
	Fn9524(m, l, l)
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
	J = Fn9980(m, t, 8490397, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
m:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9568(m, c, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[45]))
	if Y != 0 {
		goto n
	}
	B = c - 16
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = Fn9654(m, ab, c, 8818487, 6, 1, 0)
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
	i = Fn4968(m)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-12))) = i
	*(*int32)(unsafe.Add(a, uint32(B))) = 22788396
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	C = Fn11250(m, ah+44, 8789405, 8)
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
	Z = Fn9980(m, A, 8490397, A)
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
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, x, d, y, z, f, e int32
	var A, h, c, i int32
	var B, C, D, E, j, g, k, l, n int64
	o = m.G0
	b = o - 192
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	m.G0 = b + 192
	return
d:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+139)) = uint8(q)
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+139)))
	if r != 0 {
		goto c
	}
	s = Fn4935(m, b+160, 32, b, 128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	g = B
i:
	k = *(*int64)(unsafe.Add(a, uint32(b)+176))
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	n = *(*int64)(unsafe.Add(a, uint32(b)+160))
	if n != 0 {
		goto b
	}
	if l != 0 {
		goto b
	}
	if k != 0 {
		goto b
	}
	if g == 0 {
		goto h
	}
b:
	d = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	goto e
c:
	C = Fn4975(m, b+139)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = Fn4975(m, b+139)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = Fn4975(m, b+139)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	j = Fn4975(m, b+139)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
		g = j
		goto i
	}
a:
	return
f:
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	f = l1
	e = l2
j:
	m.T0[z].(func(*base.Module, int32, int32))(m, b, l0+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 8
	if uint32(h) <= uint32(e) {
		goto k
	}
	c = e
l:
	if c != 0 {
		goto m
	}
n:
	i = e - c
	if i != 0 {
		f = c + f
		e = i
		goto j
	}
	goto g
k:
	c = h
	goto l
m:
	base.MemoryCopy(m, f, b, c)
	goto n
}
func Fn5008(m *base.Module, l0 int32) {
	a := m.M
	var b, t, g, u, c, v, i, h, j, w, d, k, x, l, y, n int32
	var z, e, o, A, p, B, C, D, q, E, f, r, F, s, G, H int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b != 0 {
		goto e
	}
f:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		goto g
	}
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	s = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto a
	}
	if r&128 != 0 {
		goto i
	}
	Fn9438(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, H)
	a = m.M
	Fn27978(m, b)
	a = m.M
	goto f
g:
	g = 0
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = u + g*24
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v != 0 {
		goto k
	}
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o&64 != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	p = A - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto c
	}
	if o&128 != 0 {
		goto m
	}
	Fn9438(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn27978(m, C)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn27978(m, D)
	a = m.M
	q = g + 1
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(q) < uint32(E) {
		g = q
		goto j
	}
	goto h
k:
	i = 0
	h = i
	j = i
n:
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = *(*int32)(unsafe.Add(a, uint32(w+h)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	l = x - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto d
	}
	if k&128 != 0 {
		goto o
	}
	Fn9438(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
d:
	n = j + 1
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(n) < uint32(z) {
		h = h + 8
		j = n
		goto n
	}
	goto l
o:
	Fn27978(m, d)
	a = m.M
	goto d
b:
	return
m:
	Fn27978(m, e)
	a = m.M
	goto c
i:
	Fn27978(m, f)
	a = m.M
	goto a
}
func Fn5314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, z, b, A, g, B, e, C, D, h, i, E, j, f, F, G int32
	var k, l, H, n, o, p, q, r, s, I, t, J, K, L, u, v int32
	var N, O, P, w, Q, x, y, R, S, T, c int32
	d = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto e
	}
	e = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto f
	}
	h = 1
	i = Fn9542(m, e, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if i == 0 {
		n = e
		o = h
		goto g
	}
	j = i
h:
	f = l0 - -64
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if F == 6 {
		goto i
	}
	k = 2
	l = Fn9542(m, f, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l != 0 {
		t = l
		goto c
	}
	n = f
	o = k
g:
	p = 4
	q = n
	r = o
	s = 9
j:
	Fn9525(m, s, r, 0, p, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 32
	return c
c:
	J = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, 2, l2, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn5481(m, b+16, j, l1, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	u = 0
	if l5 != 0 {
		goto k
	}
	v = u
l:
	Fn5481(m, b+16, t, l1, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if l5 == 0 {
		goto d
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if O == P {
		goto d
	}
	w = 0
	Fn8924(m, w, 2, 8454651, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y == 0 {
		c = x
		goto b
	}
	Fn9438(m, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = x
	goto b
e:
	g = 2
	Fn9524(m, g, g)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		p = 0
		q = d
		r = d
		s = 1
		goto j
	}
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	j = D
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	t = G
	goto c
k:
	v = b + 14
	goto l
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = T
	c = u
	goto b
}
func Fn5331(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = 8769098
	if w == x {
		goto o
	}
	f = w
	g = x
	y = 4
p:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+uint32(_consts[48]))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[48]))))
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
	E = 8769103
	if D == E {
		goto r
	}
	k = D
	l = E
	F = 4
s:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[48]))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[48]))))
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
	L = 8769104
	if K == L {
		goto u
	}
	r = K
	s = L
	N = 3
v:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[48]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[48]))))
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
	Fn5479(m, l0, ao)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	goto a
i:
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	Fn5475(m, l0, as)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn5476(m, l0, W)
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
	ab = Fn11629(m, c+16, aa, b+12, b, e, e, e)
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
	Fn5475(m, l0, at)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	goto a
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, l0, ad)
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
	Fn8924(m, R, 2, 9265989, R)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	S = -1
	goto l
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, y, b, d, g, z, e, A, B, h, i, C, j, f, D, E int32
	var k, F, G, l, n, o, p, q, r, s, H, t, u, I, J, K int32
	var v, L, N, w, O, P, x int32
	c = 0
	y = m.G0
	b = y - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if uint32(d-3) <= 4294967293 {
		goto d
	}
	e = l0 + 48
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if A == 6 {
		goto e
	}
	h = 1
	i = Fn9542(m, e, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		j = i
		goto c
	}
	l = e
	n = h
	o = 4
f:
	p = 9
	q = l
	r = o
	s = n
g:
	Fn9525(m, p, s, 0, r, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	x = -1
h:
	m.G0 = b + 32
	return x
b:
	t = 2
	if d == t {
		goto i
	}
	u = 1
j:
	I = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b+16, u, l2, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn5481(m, b+16, j, l1, l5)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 0
	if d == 2 {
		goto k
	}
	w = v
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = P
	*(*int32)(unsafe.Add(a, uint32(l6))) = w
	x = v
	goto h
d:
	g = 1
	Fn9524(m, g, 2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = g
		q = c
		r = c
		s = c
		goto g
	}
a:
	return 0
c:
	if d == 1 {
		goto b
	}
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto m
	}
	k = 2
	F = Fn9548(m, f, b+12, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	l = f
	n = k
	o = 0
	goto f
e:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	j = B
	goto c
m:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto b
i:
	u = t
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5476(m, b+16, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = -559038242
	goto l
}
func Fn6064(m *base.Module, l0 int32, l1 int32) {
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
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
b:
	H = *(*int32)(unsafe.Add(a, _consts[49]))
	k = 0
	I = Fn10001(m, H, k, 8780831, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
c:
	return
g:
	h = *(*int32)(unsafe.Add(a, _consts[45]))
	if h != 0 {
		goto k
	}
l:
	i = 0
	Fn11869(m, i, 8491073, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return
k:
	p = *(*int32)(unsafe.Add(a, uint32(h)+16))
	q = *(*int32)(unsafe.Add(a, _consts[49]))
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
	F = Fn10028(m, l1, E)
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
	v = Fn9660(m, l1, u)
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
func Fn6079(m *base.Module, l0 int32, l1 int32) {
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
	A = Fn9560(m, z, 9287517, b)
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
	O = *(*int32)(unsafe.Add(a, _consts[50]))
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
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	if l != 0 {
		goto j
	}
k:
	n = 0
	Fn11869(m, n, 8491073, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
j:
	D = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = *(*int32)(unsafe.Add(a, _consts[49]))
	if D == E {
		goto a
	}
	goto k
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9828(m, l1, c, o, o, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
g:
	Fn9533(m, 1, 8553388, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
l:
	T = *(*int32)(unsafe.Add(a, _consts[49]))
	U = Fn9980(m, T, 8676124, 0)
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
	Fn9828(m, l1, c, R, k, f)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn6234(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn11253(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	i = *(*int32)(unsafe.Add(a, _consts[51]))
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
	E = *(*int32)(unsafe.Add(a, _consts[52]))
	F = Fn9569(m, b, E)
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
	L = Fn11285(m, J, K, b)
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
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	if g != 0 {
		goto i
	}
j:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	if v == w {
		goto b
	}
	goto j
g:
	o = 6
	goto h
}
func Fn6235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, f, g, v, w, h, x, y, z, i, j, A int32
	var d, k, B, C, c, D, e, E, l, n, o, F, G, H, I, J int32
	var K, p, q int32
	_ = J
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(u-16)))
	if f == 0 {
		goto f
	}
	y = Fn11253(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	i = *(*int32)(unsafe.Add(a, _consts[53]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if j == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d = A
	k = j * 24
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+84))
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C != int32(uint32(D)>>8) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if l&65280 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n&15 != 8 {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	Fn11800(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = Fn11285(m, H, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	p = 24
	q = k - p
	if q != 0 {
		d = d + p
		k = q
		goto g
	}
b:
	m.G0 = b + 16
	return
e:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	if g != 0 {
		goto k
	}
l:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, _consts[49]))
	if v == w {
		goto b
	}
	goto l
h:
	o = n & 128
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	goto d
}
func Fn6362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	A = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if A&1 == 0 {
		goto e
	}
	p = 0
	Fn11869(m, p, 8689123, p)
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
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	if C == 2 {
		goto h
	}
	if l5 == 8 {
		goto f
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if E&1 == 0 {
		goto f
	}
	Fn6315(m, 8462013)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		b = -1
		goto a
	}
b:
	return 0
h:
	Fn6317(m, 2, 8775968)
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
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	if c != 0 {
		goto j
	}
k:
	v = i + 4
	if v != 0 {
		i = v
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	Fn8924(m, 0, x, 8881386, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = w
	goto a
c:
	Q = 25549612
	R = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, _consts[60])) = R
	*(*int32)(unsafe.Add(a, _consts[59])) = n
	b = 0
	goto a
n:
	if c != 22852072 {
		n = c
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if O&1 != 0 {
		n = c
		goto c
	}
	if l5 == 16 {
		goto o
	}
	y = 1
p:
	Fn8924(m, 0, y, 9251446, 0)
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
	G = Fn27806(m, e)
	a = m.M
	H = Fn27806(m, l)
	a = m.M
	if G == H {
		goto g
	}
	g = d
	h = e
d:
	I = Fn27806(m, h)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	K = Fn27806(m, J)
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
func Fn6490(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9560(m, g, 8514385, b)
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
	c = Fn9466(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn6476(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
d:
	n = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9536(m, n, 1, 8747392, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9536(m, q, 2, 8747610, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6506(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9560(m, i, 8514385, b)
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
	c = Fn9466(m)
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
	Fn27447(m, e, b+32, s, z, t)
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
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn6476(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9536(m, p, 2, 8747444, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
e:
	Fn9438(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[62]))
	w = Fn9980(m, v, 8773492, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6531(m *base.Module, l0 int32, l1 int32) {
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
	k = Fn9560(m, j, 8495951, b)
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
	c = Fn9485(m, d&2147483640+24)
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
	u = Fn27476(m, h, d, r, s, t, b+32, b+44)
	a = m.M
	if u == g {
		goto d
	}
e:
	Fn9438(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	Fn9536(m, z, 1, 8756120, 0)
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
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	Fn6476(m, n)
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
	Fn9438(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[62]))
	D = Fn9980(m, C, 8424405, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6798(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9560(m, r, 8719175, b)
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
	Fn6767(m, f, g)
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
	A = Fn6768(m, f, g)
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
	Fn11796(m, c-4112)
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
	Fn11869(m, e, 8894106, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	Fn9533(m, 1, 9211118, 0)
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
	Fn9438(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	goto j
}
func Fn7099(m *base.Module, l0 int32, l1 int32) {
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
	aI = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn10032(m, aM, d, ae, n, v, v, v, v)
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
	Fn11207(m, d)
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
	Fn11796(m, n)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn9523(m)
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
	Fn11591(m, d)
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
func Fn7334(m *base.Module, l0 int32, l1 int32) {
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
		d = 9206203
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
	l = Fn9545(m, k, j)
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
	Fn9525(m, o, p, 0, q, n)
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
	b = Fn9461(m)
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
	Fn11409(m, b, d, 1)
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
	Fn9438(m, b)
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
	r = 9212211
k:
	d = r
	goto c
g:
	d = 9212211
	goto c
f:
	x = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	c = x
	goto b
d:
	g = 1
	Fn9524(m, 0, g)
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
	r = 9206203
	goto k
}
func Fn7514(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Fn9525(m, d, f, 0, g, e)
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
	b = Fn7509(m, j+16, K, w, k, 2)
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
	Fn9524(m, 2, -1)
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
	u = Fn9542(m, c, t)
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
	Fn9532(m, 1, 8868169, 0)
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
	O = Fn9240(m, E, b+16, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q
	Fn9438(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8279(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8287(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8294(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8342(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, c, r, s, f, t, u, g, v, h int32
	var i, d, e, w, j, x, y int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	o = Fn9560(m, l, 8719011, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == -1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	switch r - 1 {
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
	default:
	}
	Fn9533(m, 2, 8470174, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
b:
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(c-276)))
	d = Fn27955(m, i)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	j = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(x)
	goto a
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c-9))))
	if v != 0 {
		goto j
	}
	h = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c-11))))
	if u != 0 {
		goto l
	}
	g = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(c-28)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	goto a
c:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if s != 0 {
		goto n
	}
	f = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	goto a
n:
	f = 3
	goto o
l:
	g = 3
	goto m
j:
	h = 3
	goto k
h:
	base.MemoryCopy(m, j, i, d)
	goto i
}
func Fn8446(m *base.Module, l0 int32, l1 int32) {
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
	Z = Fn9560(m, Y, 8631466, b)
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
	ae = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[70])))
	t = Fn8447(m, ae, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if t == 0 {
		goto h
	}
	o = Fn13123(m, t)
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
	e = *(*int32)(unsafe.Add(a, _consts[71]))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h = Fn9485(m, (aj-int32(uint32(ak^-1)>>30)&1)<<4+56)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	p = h + 8
	Fn11593(m, p, e)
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
	ao = *(*int32)(unsafe.Add(a, _consts[72]))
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
	Fn9538(m, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
h:
	u = 0
	Fn8924(m, u, 2, 8738171, u)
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
	Fn13124(m, v)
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
func Fn8490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, e, b, d, j, q, r, s, t, k, u, f, v, w, x int32
	var y, g, l, z, A, B, C, c, n, D, o, E, i, F, G, H int32
	var I int32
	h = 0
	p = m.G0
	e = p - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == h {
		g = h
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		g = h
		goto c
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	q = Fn27526(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 0
	g = j
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l != 0 {
		goto f
	}
g:
	if b == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto h
	}
i:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	*(*uint16)(unsafe.Add(a, uint32(b)+13)) = uint16(i)
	G = Fn8457(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G|F&1 == 0 {
		goto d
	}
	Fn11853(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	s = Fn27667(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	k = 0
	Fn8924(m, k, 2, 8580213, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = d + 8
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Fn27978(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	Fn27545(m, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = k
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn7451(m, 1, l, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9438(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto g
d:
	m.G0 = e + 16
	return g
h:
	if l1 != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	o = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	if n&128 != 0 {
		goto k
	}
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
k:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn8517(m *base.Module, l0 int32, l1 int32) {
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
	al = Fn9560(m, ak, 8533136, c)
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
	Fn11873(m, 8490889, 0)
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
	at = Fn27664(m, b, aR, 0, c+16)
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
	Q = Fn27541(m, b, n, P, o)
	a = m.M
	if Q == o {
		q = o
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+56))
	R = Fn27671(m, aw, p+12, P, b+8)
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
	aJ = Fn27541(m, b, n, h, h)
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
	aN = Fn27669(m, ah, h)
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
	J = Fn27535(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	if J != 0 {
		v = J
		goto m
	}
	Fn27552(m, b+8, 14, 0)
	a = m.M
	Fn27670(m, h)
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
	Fn11869(m, N, 8915667, N)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto b
x:
	Fn9533(m, 2, 8541821, 0)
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
	az = Fn27541(m, b, n, r, r)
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
	Fn27552(m, b+8, 18, 0)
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
	Fn27552(m, b+8, 25, 0)
	a = m.M
	i = -1
	goto d
J:
	Fn27552(m, b+8, 34, 0)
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
	j = Fn27673(m, z, f, Z, b+8)
	a = m.M
	if j == Z {
		k = W
		goto c
	}
	aA = Fn27679(m, j, 0)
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
	aE = Fn27669(m, ad, g)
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
	G = Fn27535(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	if G != 0 {
		t = G
		goto s
	}
	Fn27552(m, b+8, 14, 0)
	a = m.M
	Fn27670(m, g)
	a = m.M
	i = -1
	goto d
K:
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+56))
	Fn27670(m, aC)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aD & -5
	ab = s
	goto L
r:
	Fn27670(m, g)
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
	Fn27537(m, H)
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
	Fn27552(m, b+8, 25, 0)
	a = m.M
	l = -1
	goto f
F:
	Fn27552(m, b+8, 34, 0)
	a = m.M
	l = -1
	goto f
G:
	aL = *(*int32)(unsafe.Add(a, uint32(af)+56))
	Fn27670(m, aL)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+56)) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aM & -5
	goto H
l:
	Fn27670(m, h)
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
	Fn27537(m, K)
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
func Fn8521(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9560(m, n, 8701576, b)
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
	Fn11873(m, 8490889, 0)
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
	s = Fn27664(m, e, J, 0, b+24)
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
	f = Fn27541(m, e, K, u, j)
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
	Fn11797(m, c+8)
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
	Fn11797(m, d+8)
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
	Fn9634(m, c, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9634(m, d, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8616(m *base.Module, l0 int32) int32 {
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
	k = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if k != 1 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn8924(m, 0, 2, 8951843, d)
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
func Fn8668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, c, I, q, r, i, d, j, e, k, J, K, l, s, t int32
	var u, g, h, L, N, O, v, w, x, P, Q, R, n, S, y, z int32
	var T, o, A, B, U, C, V, W, D, E, X, p, Y, F, G, Z int32
	var H, aa, ab, ac, ad int32
	f = m.G0
	b = f + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	I = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if I != 9 {
		goto d
	}
	q = 8438660
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r != 0 {
		goto h
	}
	u = q
i:
	g = u
	h = 0
b:
	L = Fn27806(m, h)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	O = Fn27806(m, N)
	a = m.M
	if L-O != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = 15
	w = 8722629
	*(*int32)(unsafe.Add(a, uint32(l3))) = w
	x = w
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	P = Fn11843(m, l0, 0, 8561940, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l5))) = uint8(R)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
c:
	m.G0 = b - -64
	return
d:
	if l4 != 0 {
		goto l
	}
	n = 3306
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if S != 91 {
		goto n
	}
	D = 93
	E = Fn27947(m, c, D)
	a = m.M
	X = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if X == D {
		goto o
	}
	p = 0
p:
	if p == 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if Y == 58 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	ac = Fn11843(m, l0, 0, 8430628, f+-48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	goto c
h:
	i = c + 1
	d = q
	j = 8
	e = r
q:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k == 0 {
		g = d
		h = e
		goto b
	}
	if j == 0 {
		g = d
		h = e
		goto b
	}
	if e != k {
		goto r
	}
s:
	l = 1
	s = d + l
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t != 0 {
		i = i + l
		d = s
		j = j - l
		e = t
		goto q
	}
	u = s
	goto i
r:
	J = Fn27806(m, e)
	a = m.M
	K = Fn27806(m, k)
	a = m.M
	if J != K {
		g = d
		h = e
		goto b
	}
	goto s
j:
	x = v
	goto k
a:
	return
l:
	n = l4
	goto m
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	aa = Fn11843(m, l0, 0, 8561958, f+-32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aa
	goto c
g:
	F = 58
	G = Fn27947(m, c, F)
	a = m.M
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if Z == F {
		goto t
	}
	H = 0
u:
	if H == 0 {
		goto e
	}
	goto f
n:
	y = 58
	z = Fn27947(m, c, y)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if T == y {
		goto v
	}
	o = 0
w:
	if o == 0 {
		goto g
	}
	A = 58
	B = Fn27947(m, o+1, A)
	a = m.M
	U = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if U == A {
		goto x
	}
	C = 0
y:
	if C == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	V = Fn11843(m, l0, 0, 8431150, f+-16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = V
	goto c
v:
	o = z
	goto w
x:
	C = B
	goto y
o:
	p = E
	goto p
t:
	H = G
	goto u
}
func Fn8673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var n, b, o, i, p, j, q, k, l, r, s, d, t, f, u, v int32
	var w, x, c, y, z, g, A, B, h, C, D, E, e int32
	var F, G, H, I, J int64
	_, _ = w, B
	n = m.G0
	b = n - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	if l1 != 0 {
		goto d
	}
	i = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	if l2 != 0 {
		goto f
	}
	j = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l8
	if l8 != 0 {
		goto h
	}
	k = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	if l0 != 0 {
		c = l0
		goto c
	}
	l = 0
	r = 25490404
	s = *(*int32)(unsafe.Add(a, _consts[75]))
	d = m.T0[s].(func(*base.Module, int32, int32) int32)(m, r, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		e = l
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		c = d
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+856))
	v = *(*int32)(unsafe.Add(a, uint32(u)+244))
	w = m.T0[v].(func(*base.Module, int32, int32) int32)(m, f, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = d
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	g = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, b+32, b+24, b+16, b+8, l7, b, l9)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = base.B2i32(g != 1)
	if g != 1 {
		goto j
	}
	h = 0
k:
	if l0 != 0 {
		e = h
		goto b
	}
	if g != 1 {
		e = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 80
	return e
d:
	o = Fn27955(m, l1)
	a = m.M
	i = o
	goto e
f:
	p = Fn27955(m, l2)
	a = m.M
	j = p
	goto g
h:
	q = Fn27955(m, l8)
	a = m.M
	k = q
	goto i
a:
	return 0
j:
	h = c
	goto k
}
func Fn8803(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, z, b, A, o, f, g, p, B, h, C, q, D, r, E, F int32
	var G, d, s, H, I, J, K, L, i, N, t, O, P, j, u, k int32
	var e, l, Q, R, S, v, T, w, x, y, U, n int32
	c = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if A == 1 {
		goto e
	}
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = m.T0[I].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, b+8, 0, b+15)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		n = c
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if L&1 == 0 {
		n = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = *(*int32)(unsafe.Add(a, _consts[76]))
	t = m.T0[N].(func(*base.Module, int32) int32)(m, i<<2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
c:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(U)
	n = t
b:
	m.G0 = b + 16
	return n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto h
	}
i:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(H)
	goto f
h:
	f = c
	g = o
	p = c
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = B + f
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if C == 0 {
		d = g
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	r = D - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	if r != 0 {
		d = g
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = G
d:
	s = p + 1
	if uint32(s) < uint32(d) {
		f = f + 16
		g = d
		p = s
		goto j
	}
	goto i
a:
	return 0
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = 0
	u = i
	k = t
	e = P
k:
	l = j + e
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l+8))))
	switch Q - 1 {
	case 0:
		w = 0
		x = e
		goto l
	default:
	case 5:
		v = e
		goto m
	}
	Fn11638(m, l)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = S
m:
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	w = T + 16
	x = v
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	y = u - 1
	if y != 0 {
		j = j + 16
		u = y
		k = k + 4
		e = x
		goto k
	}
	goto c
	goto c
}
func Fn8961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[77]))
	if uint32(j) < uint32(g) {
		l = g
		n = j
		goto b
	}
	f = g
g:
	u = Fn9503(m, f)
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
	w = *(*int32)(unsafe.Add(a, _consts[78]))
	x = *(*int32)(unsafe.Add(a, uint32(w+140)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn11863(m, 2, 9230831, b+16)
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
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	B = Fn11250(m, A, 8475402, 16)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	o = *(*int32)(unsafe.Add(a, uint32(C)+20))
	c = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = Fn9436(m, c&-8+24)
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
	F = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[80])) = F
	h = p
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn11863(m, 2, 9231110, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = Fn11420(m, l1, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[77]))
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
	*(*int32)(unsafe.Add(a, _consts[80])) = f
	h = 0
	goto d
h:
	base.MemoryCopy(m, q, o+16, c)
	goto i
}
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, A, B, e, b, C, c, h, k, d, D, E, F, l, f int32
	var n, o, p, G, H, q, i, r, I, g, J, s, t, u, v, w int32
	var j, K, L, x, N, O, P int32
	var Q int64
	_ = J
	if l2 != 0 {
		goto e
	}
	A = Fn9470(m)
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
	b = Fn9228(m, 25491440, e, l2, l1)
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
	Q = Fn27723(m, L)
	a = m.M
	x = base.I32_wrap_i64(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x != -1 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, _consts[14]))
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
	y = Fn9436(m, 168)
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
	p = Fn12035(m, o, c+24)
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
	F = Fn27882(m, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if F == 0 {
		f = l
		goto d
	}
	Fn27883(m, d)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = 8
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
func Fn9187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, g, k, h, q, r, s, c, d, t, u, v, l, w, x int32
	var n, y, z, A, B, C, D, E, e, F, G, H, o, i, I, J int32
	var f, K, j, L int32
	p = m.G0
	b = p - 272
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 0 <= k {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	D = Fn27905(m, l1, 1, l2, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if F < 0 {
		goto h
	}
	H = Fn27882(m, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if H == 0 {
		i = o
		goto c
	}
	Fn27883(m, e)
	a = m.M
	i = o
c:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	J = int32(uint32(i)>>4)&1<<3&8 | I&65527
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(J)
	f = D
b:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if K == 1 {
		goto i
	}
d:
	m.G0 = b + 272
	return f
g:
	h = Fn12017(m, k, l1, l2)
	a = m.M
	if h != -1 {
		c = h
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	if q != 27 {
		c = h
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = Fn12017(m, r, l1, l2)
	a = m.M
	c = s
e:
	if c < 0 {
		goto j
	}
	if c != 0 {
		f = c
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	B = A | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(B)
	f = 0
	goto b
j:
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	if d == 6 {
		f = 0
		goto b
	}
	if d == 27 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if t&1 != 0 {
		goto k
	}
	u = Fn8972(m, d, b+16, 256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	l = 0
	Fn9216(m, l0, l, 8, l, 3, 8568704, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[14]))
	n = x
l:
	if n == 8 {
		goto f
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	z = y | 8
	*(*uint16)(unsafe.Add(a, uint32(l0)+64)) = uint16(z)
f:
	f = c
	goto b
k:
	n = d
	goto l
a:
	return 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	i = G
	goto c
i:
	j = 0
	Fn7451(m, j, j, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9207(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, o, p, q, f, r, d, s, g, e, t, u int32
	var v, w, x, y, z, A, B, C, D, E, h, i, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, j int32
	_, _ = p, Q
	k = m.G0
	b = k - 32
	m.G0 = b
	l = Fn11253(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	if l1 != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
a:
	return
b:
	c = l1
d:
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	p = Fn9569(m, b, o)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(f-1) <= 77 {
		goto e
	}
	d = 0
f:
	s = *(*int32)(unsafe.Add(a, _consts[83]))
	if d != 0 {
		goto g
	}
	g = 8968422
h:
	e = Fn9970(m, s, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	v = *(*int32)(unsafe.Add(a, _consts[82]))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9645(m, v, w, 8866045, 4, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn11796(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[82]))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9650(m, z, A, 8848424, 7, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[82]))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h != 0 {
		goto i
	}
	i = 9355702
j:
	Fn9651(m, D, E, 8827313, 11, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[82]))
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn9649(m, G, H, 8393205, 8, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[82]))
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	Fn9648(m, K, L, 8752534, 11, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = Fn11301(m, P, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j != 0 {
		c = j
		goto d
	}
	goto c
e:
	r = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[84])))
	d = r
	goto f
g:
	g = d
	goto h
i:
	i = h
	goto j
}
func Fn9324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn11703(m, S, 0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto g
	}
	if l0 == 0 {
		goto h
	}
	z = Fn11323(m, l0+204, b)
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
	Fn9438(m, b)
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
	Q = Fn9324(m, l0, l1, l2, j+8)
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
	V = *(*int32)(unsafe.Add(a, _consts[85]))
	o = Fn11323(m, V, b)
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
	af = Fn11669(m, D+E, p, b+E, p)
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
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if Y&16 != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[87]))
	aa = *(*int32)(unsafe.Add(a, _consts[88]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	ac = base.I32_div_s(o-ab, int32(24))
	if uint32(ac) < uint32(Z) {
		c = e
		goto a
	}
	goto u
n:
	Fn27978(m, b)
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
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, c, n, z, i, t, A, B, C, D, E, F, G, H, I, j int32
	var J, K, u, f, o, L, N, O, P, Q, R, e, p, g, S, q int32
	var T, v, U, h, V, w, r, W, X, k, Y, Z, aa, l, x, ab int32
	var ac, ad, b int32
	var d, ae, s float64
	y = m.G0
	c = y - 16
	m.G0 = c
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if base.B2i32(n != 253)&base.B2i32(n != 7) == 0 {
		goto h
	}
	h = -1
	if l3 == 0 {
		b = h
		goto a
	}
	if n != 6 {
		b = h
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch V - 4 {
	case 0:
		goto i
	default:
		b = h
	case 2:
		goto j
	}
a:
	m.G0 = c + 16
	return b
c:
	b = -1
	goto a
h:
	z = m.G0
	i = z - 16
	m.G0 = i
	t = -1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch A - 2 {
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
		p = t
	}
e:
	m.G0 = i + 16
	if p != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if S == 254 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if v&65280 != 0 {
		goto p
	}
q:
	b = 0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	p = 0
	goto e
o:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = int32(*(*int8)(unsafe.Add(a, uint32(f)+16)))
	if 57 < o {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o <= 47 {
		goto r
	}
s:
	O = Fn11341(m, f+16, L, i+12)
	a = m.M
	if O == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Q = Fn11325(m, u, P)
	a = m.M
	e = Q
	goto b
n:
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		goto t
	}
	if base.F64_lt(d, float64(-2.147483648e+09))|base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto u
	}
	j = base.I32_trunc_sat_f64_s(d)
	s = d
f:
	if base.F64_ne(s, base.F64_convert_i32_s(j)) != 0 {
		p = t
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11325(m, J, j)
	a = m.M
	e = K
	goto b
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	H = Fn11325(m, F, G)
	a = m.M
	e = H
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = Fn11325(m, D, 1)
	a = m.M
	e = E
	goto b
k:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn11325(m, B, 0)
	a = m.M
	e = C
	goto b
t:
	j = 0
	s = d
	goto f
u:
	I = Fn11714(m, d)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = I
	s = ae
	goto f
d:
	R = Fn11323(m, u, f)
	a = m.M
	e = R
	goto b
r:
	if o != 45 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if uint32((N-58)&255) < 246 {
		goto d
	}
	goto s
p:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = U + 1
	goto q
g:
	if l < 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(ab) <= uint32(l) {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x+l)+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	b = 0
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = int32(*(*int8)(unsafe.Add(a, uint32(r)+16)))
	if 57 < W {
		b = h
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+12))
	k = 0
	Y = Fn11629(m, r+16, X, c+8, k, k, k, k)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto v
	}
	if Y != 4 {
		b = h
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = aa
	goto g
i:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	l = w
	goto g
v:
	return 0
}
func Fn9525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn9531(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto e
	}
	goto p
m:
	Fn9530(m, l1, l3, l4)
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
	af = *(*int32)(unsafe.Add(a, _consts[45]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[45]))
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
	R = *(*int32)(unsafe.Add(a, _consts[45]))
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
	J = *(*int32)(unsafe.Add(a, _consts[45]))
	if J == 0 {
		goto w
	}
x:
	m.G0 = f + 16
	return
h:
	Fn9529(m, l1, l2, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	return
g:
	Fn9528(m, l1, l2, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	return
o:
	Fn9527(m, l1, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	return
f:
	Fn9526(m, l1, l2)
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
		o = 8710061
	}
P:
	b = o
a:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	Fn9532(m, l1, 8680474, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto e
	}
	goto x
N:
	o = 8704188
	goto P
B:
	b = 8779819
	goto a
A:
	b = 8799752
	goto a
I:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b = 8493834
	goto a
M:
	b = 8894789
	goto a
L:
	b = 8890053
	goto a
F:
	b = 8414624
	goto a
K:
	b = 8837936
	goto a
J:
	b = 8838188
	goto a
H:
	b = 8868385
	goto a
E:
	b = 8757634
	goto a
D:
	b = 8493975
	goto a
C:
	b = 8459706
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
		t = 8710061
	}
ah:
	c = t
b:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	Fn9532(m, l1, 8680285, g)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto e
	}
	goto v
af:
	t = 8704188
	goto ah
T:
	c = 8779819
	goto b
S:
	c = 8799752
	goto b
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	c = 8493834
	goto b
ae:
	c = 8894789
	goto b
ad:
	c = 8890053
	goto b
X:
	c = 8414624
	goto b
ac:
	c = 8837936
	goto b
ab:
	c = 8838188
	goto b
Z:
	c = 8868385
	goto b
W:
	c = 8757634
	goto b
V:
	c = 8493975
	goto b
U:
	c = 8459706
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
		y = 8710061
	}
az:
	d = y
c:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h))) = l2
	Fn9532(m, l1, 8677801, h)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto e
	}
	goto t
ax:
	y = 8704188
	goto az
al:
	d = 8779819
	goto c
ak:
	d = 8799752
	goto c
as:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	d = 8493834
	goto c
aw:
	d = 8894789
	goto c
av:
	d = 8890053
	goto c
ap:
	d = 8414624
	goto c
au:
	d = 8837936
	goto c
at:
	d = 8838188
	goto c
ar:
	d = 8868385
	goto c
ao:
	d = 8757634
	goto c
an:
	d = 8493975
	goto c
am:
	d = 8459706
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
		D = 8710061
	}
aR:
	e = D
d:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	Fn9532(m, l1, 8680080, i)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto e
	}
	goto r
aP:
	D = 8704188
	goto aR
aD:
	e = 8779819
	goto d
aC:
	e = 8799752
	goto d
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	e = 8493834
	goto d
aO:
	e = 8894789
	goto d
aN:
	e = 8890053
	goto d
aH:
	e = 8414624
	goto d
aM:
	e = 8837936
	goto d
aL:
	e = 8838188
	goto d
aJ:
	e = 8868385
	goto d
aG:
	e = 8757634
	goto d
aF:
	e = 8493975
	goto d
aE:
	e = 8459706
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
func Fn9730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, aK, d, b, aL, ah, B, o, aM, aN, C, D, aO, ai, aP, E int32
	var F, aQ, aj, G, p, q, f, aR, ak, aS, H, I, aT, al, aU, J int32
	var K, aV, am, s, an, g, L, ao, t, ap, aW, u, aX, aY, N, aZ int32
	var a0, O, v, a1, a2, a3, a4, a5, a6, aq, a7, ar, as, at, a8, a9 int32
	var P, Q, ba, au, R, av, w, x, bb, aw, bc, bd, ax, S, ay, T int32
	var y, be, az, c, h, bf, aA, bg, U, V, bh, aB, bi, W, X, bj int32
	var aC, e, aD, bk, bl, Y, Z, bm, aE, aa, ab, bn, aF, i, j, r int32
	var k, bo, aG, bp, ac, ad, bq, aH, br, ae, af, bs, aI, z, aJ, l int32
	var ag, n int32
	_ = a8
	A = 0
	aK = m.G0
	d = aK - 32
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, _consts[90]))
	if b == A {
		n = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if aL&64 != 0 {
		goto r
	}
	ah = 262
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	B = d + 12
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if aM&4 != 0 {
		goto t
	}
	if o != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
h:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ak = aR & 4
	if ak != 0 {
		goto v
	}
	if uint32(q) <= uint32(f) {
		g = p
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = f
	K = aU + f*24 + 8
w:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aV != 0 {
		s = J
		goto i
	}
	am = J + 1
	if q != am {
		J = am
		K = K + 24
		goto w
	}
	g = p
b:
	L = g
x:
	if L == 0 {
		goto y
	}
	ao = L
z:
	t = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+6)))
	if aW&4 == 0 {
		O = ap
		goto j
	}
	u = Fn9469(m)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	base.MemoryCopy(m, u, aY, int32(156))
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+4)))
	if aZ&64 != 0 {
		O = u
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a0 + 1
	O = u
j:
	v = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	Fn10032(m, O, a1, a2, v, 1, d+16, v, v)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a4 != 0 {
		n = v
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if a5&32 == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[91]))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(a6) <= uint32(int32(uint32(aq-1)>>2)) {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[72]))
	ar = *(*int32)(unsafe.Add(a, uint32(a7+aq)))
	if ar != 0 {
		n = ar
		goto a
	}
l:
	as = *(*int32)(unsafe.Add(a, _consts[88]))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if at == 0 {
		goto A
	}
	P = at
B:
	Q = *(*int32)(unsafe.Add(a, uint32(as)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(as)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Q+(ba|P)<<2)))
	if au == -1 {
		goto C
	}
	R = au + Q
	av = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if av == l1 {
		T = R
		goto m
	}
	w = R
	x = av
D:
	bb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bb != P {
		goto f
	}
	if x == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aw != bc {
		goto f
	}
	bd = Fn27942(m, x+16, l1+16, aw)
	a = m.M
	if bd == 0 {
		T = w
		goto m
	}
f:
	ax = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ax == -1 {
		goto E
	}
	S = ax + Q
	ay = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if ay != l1 {
		w = S
		x = ay
		goto D
	}
	T = S
m:
	y = T
n:
	if y != 0 {
		goto F
	}
	az = d + 12
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = bf & 4
	if aA != 0 {
		goto G
	}
	if uint32(c) <= uint32(h) {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = h
	X = bi + h*24 + 8
H:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bj != 0 {
		e = W
		goto o
	}
	aC = W + 1
	if c != aC {
		W = aC
		X = X + 24
		goto H
	}
c:
	j = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aG = bo & 4
	if aG != 0 {
		goto I
	}
	if uint32(r) <= uint32(k) {
		l = j
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ae = k
	af = br + k*24 + 8
J:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bs != 0 {
		z = ae
		goto p
	}
	aI = ae + 1
	if r != aI {
		ae = aI
		af = af + 24
		goto J
	}
	l = j
d:
	ag = l
K:
	if ag != 0 {
		ao = ag
		goto z
	}
	n = j
a:
	m.G0 = d + 32
	return n
r:
	ah = 6
	goto s
g:
	*(*int32)(unsafe.Add(a, uint32(B))) = G
	goto h
q:
	G = o
	goto g
u:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = 0
	F = aP + 8
L:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aQ != 0 {
		G = E
		goto g
	}
	aj = E + 1
	if o != aj {
		E = aj
		F = F + 24
		goto L
	}
	goto q
M:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = 0
	D = aN + 8
N:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if aO != 0 {
		G = C
		goto g
	}
	ai = C + 1
	if o != ai {
		C = ai
		D = D + 16
		goto N
	}
	goto q
t:
	if o != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto h
i:
	if uint32(q) <= uint32(s) {
		g = p
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ak != 0 {
		goto O
	}
	g = an + s*24
	goto b
v:
	if uint32(q) <= uint32(f) {
		g = p
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = f
	I = aS + f<<4 + 8
P:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aT != 0 {
		s = H
		goto i
	}
	al = H + 1
	if q != al {
		H = al
		I = I + 16
		goto P
	}
	g = p
	goto b
O:
	L = an + s<<4
	goto x
y:
	n = A
	goto a
k:
	return 0
A:
	a8 = Fn11765(m, l1)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = a9
	goto B
C:
	y = 0
	goto n
E:
	y = 0
	goto n
F:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	n = be
	goto a
o:
	if uint32(c) <= uint32(e) {
		goto c
	}
	aD = c - 1
	if aA != 0 {
		goto Q
	}
	if e == aD {
		i = c
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = bl + e*24 + 32
	ab = e + 1
R:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bn == 0 {
		goto S
	}
	i = ab
e:
	*(*int32)(unsafe.Add(a, uint32(az))) = i
	goto c
G:
	if uint32(c) <= uint32(h) {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	U = h
	V = bg + h<<4 + 8
T:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bh != 0 {
		e = U
		goto o
	}
	aB = U + 1
	if c != aB {
		U = aB
		V = V + 16
		goto T
	}
	goto c
U:
	Y = bk + e<<4 + 24
	Z = e + 1
V:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bm == 0 {
		goto W
	}
	i = Z
	goto e
Q:
	if e == aD {
		i = c
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto U
W:
	aE = Z + 1
	if aE != c {
		Y = Y + 16
		Z = aE
		goto V
	}
	i = c
	goto e
S:
	aF = ab + 1
	if aF != c {
		aa = aa + 24
		ab = aF
		goto R
	}
	i = c
	goto e
p:
	if uint32(r) <= uint32(z) {
		l = j
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aG != 0 {
		goto X
	}
	l = aJ + z*24
	goto d
I:
	if uint32(r) <= uint32(k) {
		l = j
		goto d
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ac = k
	ad = bp + k<<4 + 8
Y:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bq != 0 {
		z = ac
		goto p
	}
	aH = ac + 1
	if r != aH {
		ac = aH
		ad = ad + 16
		goto Y
	}
	l = j
	goto d
X:
	ag = aJ + z<<4
	goto K
}
func Fn9840(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[92])))
	b = h
c:
	*(*int32)(unsafe.Add(c, uint32(d)+4)) = b
	i = *(*int32)(unsafe.Add(c, uint32(l1<<2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(c, uint32(d))) = i
	f = 0
	j = *(*int32)(unsafe.Add(c, _consts[94]))
	k = Fn10001(m, j, f, 8568908, d)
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
	b = 8720397
	goto c
h:
	e = 4
	if l0 != e {
		a = e
		goto a
	}
	goto b
d:
	b = 8469969
	goto c
k:
	switch l0 {
	case 0, 3:
		a = 4096
		goto a
	case 1:
		b = 8879568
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
		b = 8879568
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
		b = 8879568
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
		b = 8879568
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
func Fn10099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn10098(m, t, b, l3)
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
	Fn11795(m, B)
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
	Fn11207(m, e)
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
	Fn11796(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn9481(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
j:
	Fn11795(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10163(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn11668(m, l0+G, h, r)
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
	c = Fn9485(m, j&-8+24)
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
	Fn10093(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 25636024
	goto d
}
func Fn10167(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn11668(m, l0+G, r, h)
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
	c = Fn9485(m, j&-8+24)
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
	Fn10091(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 25636024
	goto d
}
func Fn10357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, c, f, F, ac, d, q, j, ad, r, s, g, G, t, H, u int32
	var I, v, J, K, L, w, ae, N, x, O, P, k, af, e, ag, ah int32
	var ai, aj, ak, b, Q, al, am, y, z, an, R, A, S, l, n, ao int32
	var T, ap, aq, U, B, V, C, o, ar, as, h, at, au, av, W, aw int32
	var X, ax, Y, Z, p, ay, az, aa, D, aA, E, aB, aC, i int32
	_ = al
	ab = m.G0
	c = ab - 16
	m.G0 = c
	f = l1
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if F != 4 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if at&4 != 0 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X+(ax|h)<<2)))
	if Y != -1 {
		goto n
	}
g:
	D = 0
o:
	if D != 0 {
		i = D
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = aA
h:
	aB = Fn10079(m, l0, E)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto d
	}
	i = aB
b:
	m.G0 = c + 16
	return i
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto p
	}
	y = Q
q:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(z+(an|y)<<2)))
	if R == -1 {
		goto r
	}
	A = R + z
	S = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if S == b {
		C = A
		goto i
	}
	l = A
	n = S
s:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ao != y {
		goto e
	}
	if n == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if T != ap {
		goto e
	}
	aq = Fn27942(m, n+16, b+16, T)
	a = m.M
	if aq == 0 {
		C = l
		goto i
	}
e:
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if U == -1 {
		goto t
	}
	B = U + z
	V = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if V != b {
		l = B
		n = V
		goto s
	}
	C = B
i:
	o = C
j:
	if o != 0 {
		i = o
		goto b
	}
	ar = Fn10081(m, l0, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto d
	}
	i = ar
	goto b
u:
	ah = Fn10090(m, l0, f, c, l2)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto d
	}
	switch ah - 4 {
	case 0:
		goto v
	default:
	case 2:
		goto w
	}
	i = 0
	goto b
x:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	f = ag + 8
	goto k
y:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	q = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if 57 < q {
		b = d
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q <= 47 {
		goto z
	}
A:
	r = d + 16
	s = c + 12
	g = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	t = base.B2i32(G == 45)
	H = r + t
	u = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if base.B2i32(u == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		e = g
		goto a
	}
	I = j - t
	if 10 < I {
		e = g
		goto a
	}
	if base.B2i32(I == 10)&base.B2i32(51 <= u) != 0 {
		e = g
		goto a
	}
	v = u - 48
	*(*int32)(unsafe.Add(a, uint32(s))) = v
	if G == 45 {
		goto B
	}
	J = 1
C:
	if j != J {
		goto D
	}
	k = v
E:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if af == 45 {
		goto F
	}
	if k < 0 {
		e = g
		goto a
	}
G:
	e = 1
a:
	if e != 0 {
		goto f
	}
	b = d
	goto c
l:
	switch F - 6 {
	case 0:
		goto y
	default:
		goto u
	case 4:
		goto x
	}
z:
	if q != 45 {
		b = d
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if uint32((ad-58)&255) < 246 {
		b = d
		goto c
	}
	goto A
B:
	J = 2
	goto C
D:
	K = t ^ -1 + j
	L = v
	w = H + 1
H:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	N = (ae - 48) & 255
	if 9 < uint32(N) {
		e = g
		goto a
	}
	x = L*10 + N
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	O = 1
	P = K - O
	if P != 0 {
		K = P
		L = x
		w = w + O
		goto H
	}
	k = x
	goto E
F:
	if k-1 < 0 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 0 - k
	goto G
v:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	goto f
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	b = aj
	goto c
d:
	return 0
p:
	al = Fn11765(m, b)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = am
	goto q
r:
	o = 0
	goto j
t:
	o = 0
	goto j
m:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(au) <= uint32(h) {
		E = h
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	W = av + h<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(W)+8)))
	if aw == 0 {
		E = h
		goto h
	}
	i = W
	goto b
n:
	Z = Y
I:
	p = Z + X
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ay != h {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if az == 0 {
		D = p
		goto o
	}
J:
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aa != -1 {
		Z = aa
		goto I
	}
	goto g
	goto g
}
func Fn10426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, e, i, p, q, d, r, j, k, s, t, u, c, v, w, x int32
	var y, l, b, z, f, A, B, g, n, C int32
	var o float64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 4 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if r&1 == 0 {
		goto g
	}
	k = d - 1
	if k < d {
		l = k
		goto c
	}
	o = float64(-2.147483649e+09)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	if l1 == 0 {
		b = l0
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if s&32 != 0 {
		b = l0
		goto a
	}
	t = Fn11175(m, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	b = l0
a:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+27)))
	if z == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = l3 + B
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if n&65280 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
d:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	b = l0
	goto a
e:
	if l1 != 0 {
		goto i
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if w&1 == 0 {
		goto j
	}
	Fn11695(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = c
	goto a
f:
	if h != 10 {
		c = l0
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = e + 8
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if p == 0 {
		c = i
		goto e
	}
	Fn11174(m, e, 0, l2, l3)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		b = i
		goto a
	}
b:
	return
g:
	j = d + 1
	if d <= j {
		l = j
		goto c
	}
	o = float64(2.147483648e+09)
	goto h
i:
	Fn11176(m, l1, c, 0, l2, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = c
	goto a
j:
	Fn11693(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = c
	goto a
}
func Fn10449(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn9460(m)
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
	Fn11863(m, 8, 8870537, i)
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
	Fn9481(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	c = l1
	goto a
}
func Fn10816(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10085(m, e, i)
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
	d = Fn9460(m)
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
	Fn11795(m, G)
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
func Fn10867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, b, k, l, n, s, t, o, e, f, u, g, v, w, c int32
	var h, x, y, d, z, A, B, i, C, D, p, E, F, G, H, q int32
	var I, J int32
	j = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = l0 + k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if n == j {
		goto e
	}
	o = n
	e = l
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o&255 == 6 {
		goto g
	}
	g = Fn11641(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g != 0 {
		c = g
		h = g
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return J + 28
e:
	Fn10097(m, k, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		t = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
		o = t
		e = 25636024
		goto f
	}
a:
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(f)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	d = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, 2, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto h
	}
	Fn10862(m, f, h, b, l1, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	q = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	c = 0
	h = u
	goto d
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 15 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if D&33554431 != 0 {
		goto k
	}
	p = 0
l:
	Fn10428(m, d, p, l1, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
i:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = 1
	goto c
j:
	Fn10428(m, d, 0, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
k:
	p = i
	goto l
}
func Fn10896(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[45]))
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
	A = 25491588
	B = *(*int32)(unsafe.Add(a, _consts[96]))
	j = B - 1
	*(*int32)(unsafe.Add(a, _consts[96])) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if j == 0 {
		goto i
	}
j:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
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
	G = Fn10119(m, l0, o)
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
	D = 25491588
	E = *(*int32)(unsafe.Add(a, _consts[96]))
	l = E - 1
	*(*int32)(unsafe.Add(a, _consts[96])) = l
	n = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if l == 0 {
		goto m
	}
n:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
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
	*(*int32)(unsafe.Add(a, _consts[96])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto j
l:
	b = l1 + 56
	goto a
m:
	*(*int32)(unsafe.Add(a, _consts[96])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto n
}
func Fn10929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, n, o, p, q, r, s, t, u, f, v, w, c, d, x int32
	var g, y, z, e, A, h, B, i, C, D, E, j, F, G, H, k int32
	var I int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if l&2 != 0 {
		goto d
	}
	Fn11796(m, b+56)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	if s&16 != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + u
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + w
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if g&65280 != 0 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	i = B - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	if E != 4 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j <= F {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
c:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
d:
	n = Fn10924(m, l0, l1)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return n
	}
a:
	return 0
e:
	Fn11863(m, 8, 8870686, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
g:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = l0 + H
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	goto j
}
func Fn11015(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11013(m, i, e, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
g:
	y = *(*int32)(unsafe.Add(a, _consts[45]))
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
	B = 25491588
	C = *(*int32)(unsafe.Add(a, _consts[96]))
	n = C - 1
	*(*int32)(unsafe.Add(a, _consts[96])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto k
	}
l:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if D == 1 {
		r = o
		goto c
	}
	d = o
d:
	return d
b:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	w = Fn11012(m, v, e, l0)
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
	H = Fn10119(m, l0, r)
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
	E = 25491588
	F = *(*int32)(unsafe.Add(a, _consts[96]))
	p = F - 1
	*(*int32)(unsafe.Add(a, _consts[96])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto o
	}
p:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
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
	*(*int32)(unsafe.Add(a, _consts[96])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[96])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, g, o, d, p, h, q, r, e, i, j, s, t, c int32
	var u, v, w, x, y, z, k, A, f, B int32
	var C, D, E, F, G, H, I, J int64
	l = m.G0
	b = l - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if n != 1 {
		goto c
	}
	h = l0 + 48
	q = Fn9627(m, h, b+32, b+12, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto d
	}
	Fn9622(m, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if u == 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn11869(m, w, 8872095, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
c:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto g
	}
	i = 9
h:
	if e != 0 {
		goto i
	}
	j = 12
j:
	Fn9525(m, i, 1, e, j, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	i = 2
	goto h
i:
	j = 0
	goto j
k:
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = J
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+129)))
	if z != 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if f == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	goto b
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if v == 0 {
		goto k
	}
	goto f
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)+120))
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	goto m
}
func Fn11191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, g, c, k, l, n, o, p, q, r, s, t, h, u, v int32
	var w, i, x, f, y, z, A, B, d, C int32
	var e int64
	j = m.G0
	b = j - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g) <= 1 {
		goto c
	}
	Fn9524(m, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	c = *(*int32)(unsafe.Add(a, _consts[99]))
	if c == 0 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if n&4 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[100]))
	if q != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+184))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(t)+32)) = h
	u = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = u
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = h
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if g != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
h:
	Fn11188(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn11869(m, k, 8619025, 0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn11869(m, o, 8618986, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn11869(m, r, 8434147, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if i&65280 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	Fn11188(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11346(m *base.Module) {
	a := m.M
	var l, b, d, f, n, g, h, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, i, D, E, F, e, G, H, I, J, K int32
	var L, N, j, O, k, P, Q, R, c int32
	_, _, _, _, _ = p, u, B, E, J
	l = m.G0
	b = l - 16
	m.G0 = b
	d = 0
c:
	f = Fn11481(m, b, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = f - 392
	switch g {
	case 0, 1:
		c = d
		goto b
	case 2, 3, 4, 6:
		goto e
	case 5:
		goto f
	case 7:
		goto g
	default:
	}
	if f == 0 {
		goto h
	}
e:
	e = 0
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	H = *(*int32)(unsafe.Add(a, _consts[104]))
	I = *(*int32)(unsafe.Add(a, _consts[105]))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, G, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if uint32(g) < 6 {
		c = e
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L != 6 {
		c = e
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if N == 0 {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	k = O - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = e
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = c
	goto c
h:
	Fn9978(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	m.G0 = b + 16
	return
g:
	r = *(*int32)(unsafe.Add(a, _consts[103]))
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	t = *(*int32)(unsafe.Add(a, _consts[105]))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, r, s)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn11481(m, b, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 397 {
		goto i
	}
d:
	i = 1
	D = *(*int32)(unsafe.Add(a, _consts[105]))
	E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, 9355080, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	d = i
	goto c
f:
	h = 1
	if d != 0 {
		c = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[105]))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 9298503, 1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		c = h
		goto b
	}
a:
	return
i:
	y = *(*int32)(unsafe.Add(a, _consts[103]))
	z = *(*int32)(unsafe.Add(a, _consts[104]))
	A = *(*int32)(unsafe.Add(a, _consts[105]))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, y, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn11353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, A, l, B, C, f, D, E, F, b, G, n, H, o, p int32
	var I, g, J, K, q, L, N, O, P, Q, R, S, d, r, T, s int32
	var t, u, h, i, v, U, w, V, x, j, y, k, c int32
	_ = L
	z = m.G0
	e = z - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, _consts[106]))
	l = A & 32768
	B = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if B != 0 {
		goto e
	}
	if l != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[85]))
	f = Fn11251(m, C, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if l2 == 0 {
		c = f
		goto a
	}
	if f != 0 {
		c = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	Fn11865(m, 64, 9034759, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return c
e:
	b = Fn10036(m, l1, 0, 1152)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	n = 0
	H = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	if base.B2i32(l == n)&base.B2i32(H == 1) == n {
		goto h
	}
	if b == 0 {
		goto f
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O == 1 {
		goto i
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if Q&32 == 0 {
		c = b
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+320))
	S = *(*int32)(unsafe.Add(a, _consts[108]))
	if R == S {
		c = b
		goto a
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if d != T {
		goto c
	}
	s = 16
	t = r + s
	u = l1 + s
	if t == u {
		goto j
	}
	if d == 0 {
		goto d
	}
	h = t
	i = u
	v = d
k:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[48]))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[48]))))
	if w == x {
		goto l
	}
	k = w - x
g:
	if k == 0 {
		c = l0
		goto a
	}
c:
	c = 0
	goto a
b:
	return 0
h:
	if b != 0 {
		c = b
		goto a
	}
	if l2 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	if o != 0 {
		goto m
	}
	p = Fn9462(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = p
	g = 0
	Fn11252(m, p, g, g, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	q = K
n:
	L = Fn11297(m, q, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto c
m:
	q = o
	goto n
i:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
	if P&16 != 0 {
		goto f
	}
	c = b
	goto a
j:
	k = 0
	goto g
d:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto g
l:
	j = 1
	y = v - j
	if y != 0 {
		h = h + j
		i = i + j
		v = y
		goto k
	}
	goto d
	goto d
}
func Fn11375(m *base.Module, l0 int32) {
	a := m.M
	var v, w, k, l, x, e, n, f, c, o, g, p, q, h, b, y int32
	var r, d, z, s, t, i, A, u, j, B, C, D int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k&4194304 != 0 {
		goto d
	}
	if k&16777216 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if B&64 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
a:
	D = m.G0
	m.G0 = D + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	e = x << 3
	n = e | 4
	f = e + 8
	c = *(*int32)(unsafe.Add(a, _consts[110]))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(f) <= uint32(o-g) {
		goto e
	}
	p = e + 24
	q = o - c
	if uint32(q) < uint32(p) {
		goto f
	}
	h = q
g:
	b = Fn9485(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + b
	r = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = r + f
	d = r
h:
	if n != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z&-30408705 | 5242880
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s == 0 {
		goto a
	}
	t = d + 4
	i = t
k:
	Fn11375(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	u = i + 8
	if uint32(u) < uint32(t+s<<3) {
		i = u
		goto k
	}
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + f
	d = g
	goto h
f:
	h = p
	goto g
b:
	return
i:
	base.MemoryCopy(m, d, l, n)
	goto j
}
func Fn11411(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var c, f, b float64
	var g, d, h, e, i int32
	c = float64(0)
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	d = Fn11250(m, g, l0, l1)
	a = m.M
	if d == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if e == 0 {
		b = c
		goto a
	}
	f = Fn11780(m, e+16, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	b = f
a:
	return b
b:
	return float64(0)
}
func Fn11451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, n, o, x, g, h, p, y, q, z, A, B, d, r, i int32
	var s, t, j, b, C, c, u, D, k, f, v, E, F, G, H int32
	var l int64
	w = m.G0
	e = w - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, _consts[111]))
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
	Fn11865(m, 1, 8820322, e)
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
	d = *(*int32)(unsafe.Add(a, _consts[110]))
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
	b = Fn9485(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	c = b + 16
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+244)) = c
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	u = Fn11250(m, l1+44, 8584837, 11)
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
	A = Fn9436(m, 24)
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
func Fn11519(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, z, l, e, f, n, A, B, o, p, c, q, r, g, d int32
	var h, C, s, D, i, E, t, F, u, v, j, G, w, H, x, y int32
	var I, J, K int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto b
	}
c:
	return
b:
	b = Fn9485(m, k<<2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn11744(m, b, A, 4, l1, 8537)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 0
	p = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 2 <= uint32(c) {
		goto f
	}
	x = p
g:
	y = b + x<<2 - 4
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	Fn9438(m, b)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto c
	}
a:
	return
d:
	e = l
	f = b
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n != 0 {
		e = n
		f = f + 4
		goto h
	}
	goto e
f:
	if c != 2 {
		goto i
	}
	v = p
j:
	j = b + v<<2
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	w = *(*int32)(unsafe.Add(a, uint32(j-4)))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = w
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(w))) = H
k:
	x = c
	goto g
i:
	q = 1
	r = c - q
	g = 0
	d = b
l:
	h = d + 4
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(s))) = D
	i = d + 8
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = t
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(t))) = F
	u = g + 2
	if r&-2 != u {
		g = u
		d = i
		goto l
	}
	if r&q == 0 {
		goto k
	}
	v = g + 3
	goto j
}
func Fn11545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, H, c, I, J, K, L, g, b, N, s, O, j, P, t, Q int32
	var u, v, R, S, h, k, w, T, l, U, x, V, W, X, Y, d int32
	var Z, aa, y, ab, n, ac, z, ad, ae, A, af, ag, o, ah, B, ai int32
	var C, D, aj, ak, i, p, E, al, q, am, F, an, ao, ap, aq, e int32
	var ar, G, f int32
	_ = J
	r = 0
	H = m.G0
	c = H - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if I == r {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = m.G0
	B = ah - 16
	m.G0 = B
	ai = *(*int32)(unsafe.Add(a, uint32(o)+112))
	if ai != 0 {
		goto k
	}
l:
	D = 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aj != 0 {
		e = D
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ak == 0 {
		e = D
		goto b
	}
	e = -1
b:
	m.G0 = B + 16
	switch e + 1 {
	case 0:
		f = e
		goto a
	case 1:
		goto m
	default:
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = 1
	f = ar&G - G
a:
	m.G0 = c + 16
	return f
j:
	if l2 != 0 {
		f = r
		goto a
	}
	J = Fn9852(m, l1, c+12, c+8, c+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn9485(m, g&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	s = b + 16
	if g != 0 {
		goto n
	}
o:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g+s))) = uint8(O)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	P = m.G0
	t = P - 16
	m.G0 = t
	Q = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if Q != 0 {
		goto p
	}
q:
	v = 0
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if R != 0 {
		d = v
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if S == 0 {
		d = v
		goto c
	}
	d = -1
c:
	m.G0 = t + 16
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Z&64 != 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	y = aa - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto h
	}
	Fn9438(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto d
	}
h:
	n = -1
	if 4294967293 < uint32(d-1) {
		f = n
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = ac & 4
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae != 42 {
		goto r
	}
	if z != 0 {
		f = n
		goto a
	}
s:
	f = 0
	goto a
d:
	return 0
n:
	base.MemoryCopy(m, s, L, g)
	goto o
t:
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	k = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if k&14 == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[112]))
	if w == 0 {
		goto u
	}
	l = w
v:
	U = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if U == l {
		goto e
	}
	if k&8 != 0 {
		goto w
	}
x:
	if k&4 != 0 {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+32))
	X = *(*int32)(unsafe.Add(a, uint32(W)+20))
	Y = Fn11543(m, X, l)
	a = m.M
	if Y == 0 {
		goto i
	}
e:
	d = h
	goto c
p:
	u = Fn11323(m, j+88, b)
	a = m.M
	if u != 0 {
		goto t
	}
	goto q
i:
	d = -1
	goto c
u:
	T = Fn10026(m)
	a = m.M
	l = T
	goto v
w:
	x = Fn11542(m, l, j, b)
	a = m.M
	if x != 0 {
		goto z
	}
	if k&1 != 0 {
		goto e
	}
	goto x
z:
	d = x
	goto c
y:
	V = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if V != j {
		d = 0
		goto c
	}
	goto i
r:
	if z == 0 {
		f = n
		goto a
	}
	A = 17
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = Fn27948(m, l1+A, af+A)
	a = m.M
	if ag == 0 {
		goto s
	}
	f = n
	goto a
m:
	f = 0
	goto a
A:
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p&14 == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[112]))
	if E == 0 {
		goto B
	}
	q = E
C:
	am = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if am == q {
		goto f
	}
	if p&8 != 0 {
		goto D
	}
E:
	if p&4 != 0 {
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	aq = Fn11543(m, ap, q)
	a = m.M
	if aq == 0 {
		goto g
	}
f:
	e = i
	goto b
k:
	C = Fn11323(m, o+88, l1)
	a = m.M
	if C != 0 {
		goto A
	}
	goto l
g:
	e = -1
	goto b
B:
	al = Fn10026(m)
	a = m.M
	q = al
	goto C
D:
	F = Fn11542(m, q, o, l1)
	a = m.M
	if F != 0 {
		goto G
	}
	if p&1 != 0 {
		goto f
	}
	goto E
G:
	e = F
	goto b
F:
	an = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if an != o {
		e = 0
		goto b
	}
	goto g
	goto g
}
func Fn11680(m *base.Module, l0 float64, l1 int32) int32 {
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
	I = Fn11629(m, q, H, b+12, b, h, h, h)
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
	w = *(*int32)(unsafe.Add(a, _consts[113]))
	if uint32(w) <= uint32(v) {
		goto h
	}
	x = w
i:
	L = Fn11793(m, l0, x, 46, 69, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = Fn27955(m, b+16)
	a = m.M
	d = Fn9485(m, c&-8+24)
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
	Fn9438(m, d)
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
func Fn11735(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9438(m, p)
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
	Fn27978(m, p)
	a = m.M
	goto j
}
func Fn11935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	f = Fn9491(m, b, 1, e, 24)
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
	d = Fn9436(m, l2&-8+24)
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
	c = Fn9436(m, e&-8+24)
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
func Fn12233(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn12454(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn12462(m, l0, l, a+108)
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
	p = Fn27917(m, a+48, 50, 8557533, a+32)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
e:
	r = Fn12453(m, l0, a+48, a+108)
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
	B = Fn12404(m, l0, A, a+48)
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
	w = Fn27917(m, a+48, 50, 8949489, a+16)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
c:
	y = Fn12453(m, l0, a+48, a+108)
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
	u = Fn27917(m, a+48, 50, 8949465, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn12477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, u, B, P, h, i, j, k, Q, C, c, d, b, l, v, D int32
	var n, R, o, w, x, E, S, F, e, G, H, y, T, I, U, V int32
	var W, X, Y, p, J, K, L, q, r, s, N, f, z, A, O, t int32
	g = 0
	u = 1
	if l1 == g {
		t = u
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	if l0 == B {
		t = u
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if P == 18 {
		t = u
		goto b
	}
	h = l0
	i = g
	j = g
	k = g
g:
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if Q != 1 {
		f = i
		z = j
		A = k
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if C == 0 {
		f = i
		z = j
		A = k
		goto c
	}
	c = i
	d = j
	b = k
	l = C
h:
	if 0 < d {
		goto i
	}
j:
	if d < b {
		goto k
	}
	if b <= 0 {
		goto l
	}
	if 536870911 < uint32(b) {
		goto m
	}
	H = 1
	y = int32(uint32(b+H)>>(uint(H)%32)) + b
n:
	T = *(*int32)(unsafe.Add(a, _consts[114]))
	I = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, y<<2+4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	if I != 0 {
		p = I
		J = y
		goto f
	}
	V = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[V].(func(*base.Module, int32))(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
o:
	t = -1
b:
	return t
p:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return base.B2i32(f == 0)
c:
	O = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if O != 0 {
		h = O
		i = f
		j = z
		k = A
		goto g
	}
	goto p
q:
	f = q
	z = r
	A = s
	goto c
e:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N != 0 {
		c = q
		d = r
		b = s
		l = N
		goto h
	}
	goto q
i:
	v = c
	D = d
r:
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	o = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if n == o {
		q = c
		r = d
		s = b
		goto e
	}
	if n == o {
		goto s
	}
	if n == 0 {
		goto t
	}
	if o == 0 {
		goto u
	}
	w = n
	x = o
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if E != S {
		goto w
	}
	F = 1
	if E != 0 {
		w = w + F
		x = x + F
		goto v
	}
	e = 1
a:
	if e != 0 {
		q = c
		r = d
		s = b
		goto e
	}
	G = D - 1
	if G != 0 {
		v = v + 4
		D = G
		goto r
	}
	goto j
s:
	e = 1
	goto a
t:
	e = 0
	goto a
u:
	e = 0
	goto a
w:
	e = 0
	goto a
f:
	K = 2
	*(*int32)(unsafe.Add(a, uint32(p+d<<(uint(K)%32)))) = l
	L = d + 1
	*(*int32)(unsafe.Add(a, uint32(p+L<<(uint(K)%32)))) = 0
	q = p
	r = L
	s = J
	goto e
k:
	p = c
	J = b
	goto f
m:
	X = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[X].(func(*base.Module, int32))(m, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto d
	}
	goto o
l:
	y = 10
	goto n
d:
	return 0
}
func Fn12529(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn12796(m)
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
	B = Fn12531(m, z, l0, A)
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
	h = Fn12815(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if h == 0 {
		goto i
	}
	H = Fn12791(m, h)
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
	Fn12532(m, i, 5000, J, 1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	K = Fn12533(m, l0, l1, 505, 2, q, i, d, d, 9312789, b)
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
	Fn12800(m, N)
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
	u = Fn12791(m, k)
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
	Fn12530(m, l0)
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
	Fn12530(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = o
	goto c
}
func Fn12714(m *base.Module, l0 int32, l1 int32) {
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
	J = Fn12586(m, e, 1, 9298503)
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
	L = Fn12618(m, e, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = Fn12586(m, e, 1, 9158226)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = Fn12618(m, e, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	T = Fn12586(m, e, 2, 9284093)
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
		c = 8630554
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
	ag = Fn12618(m, e, af)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
q:
	aj = Fn12586(m, e, 1, 9286291)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
f:
	return
j:
	B = Fn12586(m, e, 1, 9355080)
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
	G = Fn12586(m, E, F*q, l0+24)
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
	Fn12715(m, l0, l1)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
	goto q
a:
	ae = Fn12628(m, d+1, c)
	a = m.M
	g = base.B2i32(ae == 0)
	goto c
e:
	c = k
	d = b
	goto a
p:
	k = 8907443
	goto e
o:
	k = 8401880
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
		c = 8770851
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
	k = 8829085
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
		c = 8928131
		d = b + 1
		goto a
	}
k:
	y = b + 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch Z | 32 - 104 {
	case 0:
		c = 8929413
		d = y
		goto a
	default:
		g = f
		goto c
	case 7:
	}
	c = 8493571
	d = y
	goto a
x:
	z = b + 2
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch ab | 32 - 99 {
	case 0:
		c = 8806962
		d = z
		goto a
	default:
		g = f
		goto c
	case 3:
	}
	c = 8619087
	d = z
	goto a
w:
	c = 8630371
	d = h
	goto a
v:
	c = 8867781
	d = h
	goto a
u:
	c = 8772241
	d = h
	goto a
}
func Fn12721(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, i, s, t, j, u, v, w, k, x, y, e, z, A int32
	var f, l, B, n, o, C, D, p, E, F, q, G, H, g, I, J int32
	var r, K, L, N int32
	var d int64
	if l0 != 0 {
		goto d
	}
e:
	return
d:
	b = l0
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 0 {
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	d = -1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	L = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[L].(func(*base.Module, int32))(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto f
	}
	goto e
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto n
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != 0 {
		goto p
	}
q:
	v = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[v].(func(*base.Module, int32))(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
n:
	s = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[s].(func(*base.Module, int32))(m, i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto o
	}
a:
	return
p:
	Fn12153(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto q
i:
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[x].(func(*base.Module, int32))(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 0 {
		g = e
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A <= 0 {
		g = e
		goto c
	}
	f = 8
	l = 0
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = B + f
	o = *(*int32)(unsafe.Add(a, uint32(n-4)))
	if o != 0 {
		goto s
	}
t:
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if p != 0 {
		goto u
	}
v:
	q = l + 1
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if q < G {
		f = f + 12
		l = q
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = H
c:
	I = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[I].(func(*base.Module, int32))(m, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
s:
	C = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[C].(func(*base.Module, int32))(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto t
u:
	E = *(*int32)(unsafe.Add(a, _consts[115]))
	m.T0[E].(func(*base.Module, int32))(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto v
m:
	Fn12153(m, r)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, n, b, o, g, p, q, r, s, i, h, j, t, d, u, v int32
	var k, w, x, l, y, z, A, B, e int32
	var c int64
	f = 0
	if l0 == f {
		e = f
		goto b
	}
	if l1 == 0 {
		e = f
		goto b
	}
	if l3 == 0 {
		e = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[116]))
	b = m.T0[n].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	if l4 != 0 {
		goto d
	}
e:
	r = Fn12622(m, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	l = r
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	y = Fn12806(m, l0, l1, l2, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y < 0 {
		goto g
	}
	if l2 != 0 {
		e = l2
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = B
b:
	return e
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	g = 0
	Fn12202(m, g, g, g, 14, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
h:
	i = Fn27955(m, l4)
	a = m.M
	h = Fn27955(m, l3)
	a = m.M
	j = i + h
	t = *(*int32)(unsafe.Add(a, _consts[116]))
	d = m.T0[t].(func(*base.Module, int32) int32)(m, j+2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	if h != 0 {
		goto j
	}
k:
	k = d + h
	w = 124
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(w)
	if i != 0 {
		goto l
	}
m:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d+j+1))) = uint8(x)
	l = d
	goto f
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if q != 0 {
		goto h
	}
	goto e
i:
	Fn12792(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
j:
	base.MemoryCopy(m, d, l3, h)
	goto k
l:
	base.MemoryCopy(m, k+1, l4, i)
	goto m
g:
	Fn12792(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
}
func Fn12969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	w = Fn12969(m, n, l1, l2, l3)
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
func Fn13310(m *base.Module, l0 int32) int32 {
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
	Fn13308(m, l0, -2, 8452874)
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
	J = Fn13311(m, l0)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = e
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
	g = Fn12017(m, y, f+x, n)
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
	t = Fn13312(m, l0)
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
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	if i == 6 {
		goto o
	}
p:
	o = *(*int32)(unsafe.Add(a, _consts[117]))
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
	B = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[118]))))
	C = *(*int32)(unsafe.Add(a, uint32(q)+20))
	D = Fn27816(m, B+24457136, C)
	a = m.M
	Fn13308(m, l0, -1, D)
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
	p = 25709480
	*(*int32)(unsafe.Add(a, _consts[117])) = p
	q = p
	goto r
s:
	r = i
	goto t
}
func Fn13452(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, r, s, d, e, t, f, g, h, u, i, v, j, w, x, k int32
	var l, y, c, n, z, A, o, p, q, B, C int32
	var D int64
	if l0 == 0 {
		goto c
	}
	b = Fn15839(m, 56, 8981437, 82)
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
	j = Fn15855(m, v, i*6, 8981437, 98)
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
	q = Fn15855(m, o, p, 8981437, 118)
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
	Fn13449(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
d:
	e = Fn15852(m, d, 8981437, 87)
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
	h = Fn15855(m, g, f, 8981437, 93)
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
	l = Fn16442(m, k, 9054, 9051)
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
func Fn14074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b, e, p, h, q, r, f, s, i, n, o, t, u, v, g int32
	var w, j, k, l, x, y, z, A, d int32
	_, _, _ = p, s, w
	a = l2
	if l0 != 0 {
		goto c
	}
	if 128 <= uint32(a) {
		b = 4
		goto b
	}
	return 1
b:
	if uint32(a) <= 2047 {
		goto d
	}
	if uint32(a) <= 65535 {
		goto e
	}
	if 1114111 < uint32(a) {
		goto f
	}
	g = 4
	w = base.B2i32(uint32(b) < uint32(g))
	if uint32(b) < uint32(g) {
		goto g
	}
	j = g
h:
	if l0 == 0 {
		d = j
		goto a
	}
	if uint32(b) < uint32(g) {
		d = j
		goto a
	}
	k = 63
	l = 128
	x = a&k | l
	*(*uint8)(unsafe.Add(c, uint32(l0)+3)) = uint8(x)
	y = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(y)
	z = int32(uint32(a)>>6)&k | l
	*(*uint8)(unsafe.Add(c, uint32(l0)+2)) = uint8(z)
	A = int32(uint32(a)>>12)&k | l
	*(*uint8)(unsafe.Add(c, uint32(l0)+1)) = uint8(A)
	d = 4
a:
	return d
i:
	if 127 < uint32(a) {
		b = l1
		goto b
	}
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(a)
	return 1
c:
	if 0 < l1 {
		goto i
	}
	return -1
d:
	e = 2
	p = base.B2i32(uint32(b) < uint32(e))
	if uint32(b) < uint32(e) {
		goto j
	}
	h = e
k:
	if l0 == 0 {
		d = h
		goto a
	}
	if uint32(b) < uint32(e) {
		d = h
		goto a
	}
	q = a&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(l0)+1)) = uint8(q)
	r = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(r)
	return 2
j:
	h = -1
	goto k
e:
	if a&63488 == 55296 {
		goto l
	}
	f = 3
	s = base.B2i32(uint32(b) < uint32(f))
	if uint32(b) < uint32(f) {
		goto m
	}
	i = f
n:
	if l0 == 0 {
		d = i
		goto a
	}
	if uint32(b) < uint32(f) {
		d = i
		goto a
	}
	n = 63
	o = 128
	t = a&n | o
	*(*uint8)(unsafe.Add(c, uint32(l0)+2)) = uint8(t)
	u = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(c, uint32(l0))) = uint8(u)
	v = int32(uint32(a)>>6)&n | o
	*(*uint8)(unsafe.Add(c, uint32(l0)+1)) = uint8(v)
	return 3
l:
	return -2
m:
	i = -1
	goto n
f:
	return -2
g:
	j = -1
	goto h
}
func Fn14107(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn15842(m, w, n, h, 8977772, 165)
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
func Fn14336(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, Y, y, Z, f, b, z, A, B, g, C, D, h, i int32
	var E, F, j, k, G, l, n, H, o, p, I, J, K, L, N, O int32
	var P, Q, aa, q, R, S, r, T, s, t, U, u, v, V, w, x int32
	var W, X int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = d - 1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if Y&4 != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if 0 < y {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)))
			f = Z
			b = e
			z = c
			A = y
			B = c
			for {
				if b != 0 {
					g = B
				} else {
					g = -1
				}
				C = 0
				D = 16
				h = *(*int32)(unsafe.Add(a, uint32(f)))
				i = int32(uint32(h) >> (uint(D) % 32))
				if i != 0 {
					E = D
				} else {
					E = C
				}
				F = 0
				if i != 0 {
					j = i
				} else {
					j = h
				}
				k = int32(uint32(j) >> 8)
				if k != 0 {
					G = 8
				} else {
					G = F
				}
				if k != 0 {
					l = k
				} else {
					l = j
				}
				n = int32(uint32(l) >> 4)
				if n != 0 {
					H = 4
				} else {
					H = 0
				}
				if n != 0 {
					o = n
				} else {
					o = l
				}
				p = int32(uint32(o) >> 2)
				if p != 0 {
					I = 2
				} else {
					I = 0
				}
				if p != 0 {
					J = p
				} else {
					J = o
				}
				if b != 0 {
					K = C
				} else {
					K = E | base.B2i32(h != F) | G | H | I + base.B2i32(1 < uint32(J))
				}
				L = (g^-1)&32 + z + K
				N = 1
				O = A - N
				if O != 0 {
					f = f + 4
					b = b - N
					z = L
					A = O
					B = g
					continue
				}
				break
				break
			}
			P = L
		} else {
			P = c
		}
		if d != 0 {
			Q = P
		} else {
			Q = 0
		}
		return Q
	}
	if d == 0 {
		return 0
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(aa+e<<2)))
	R = 0
	S = 16
	r = int32(uint32(q) >> (uint(S) % 32))
	if r != 0 {
		T = S
	} else {
		T = R
	}
	if r != 0 {
		s = r
	} else {
		s = q
	}
	t = int32(uint32(s) >> 8)
	if t != 0 {
		U = 8
	} else {
		U = 0
	}
	if t != 0 {
		u = t
	} else {
		u = s
	}
	v = int32(uint32(u) >> 4)
	if v != 0 {
		V = 4
	} else {
		V = 0
	}
	if v != 0 {
		w = v
	} else {
		w = u
	}
	x = int32(uint32(w) >> 2)
	if x != 0 {
		W = 2
	} else {
		W = 0
	}
	if x != 0 {
		X = x
	} else {
		X = w
	}
	return e<<5 | base.B2i32(q != R) | T | U | V | W + base.B2i32(1 < uint32(X))
}
func Fn14371(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14668(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = g<<4 + 23350512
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c+28))) = p
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = r
	s = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = t
	u = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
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
func Fn15113(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, l, n, o, p, E, F, i, G, q, H, r, I int32
	var J, K, L, N, g, c, s, j, t, O, u, v, w, h, P, Q int32
	var x, y, z, A, B, R, S, C, T, U, k int32
	var D int64
	d = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	if l0 == d {
		g = d
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(l != 256)&base.B2i32(l != 128) != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if n == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+132))
	if o == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if p == 0 {
		goto a
	}
	E = m.T0[o].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	c = E
h:
	if c == 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto e
	}
	j = c
	t = s
i:
	O = Fn27948(m, 8773817, t)
	a = m.M
	if O == 0 {
		goto j
	}
	u = j + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		j = u
		t = v
		goto i
	}
e:
	w = 0
k:
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = e + -48
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e + -52
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8773817
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = D
	P = Fn15036(m, l0, e+-48)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	x = -1
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y <= 0 {
		goto l
	}
	z = y
m:
	if P != 1 {
		goto n
	}
	A = z
o:
	k = A
f:
	m.G0 = b - -64
	return k
d:
	if l0 != 0 {
		goto p
	}
g:
	Fn14959(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	Fn14960(m, 8986888, 796, 8772433)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	C = 0
	Fn14961(m, 6, 159, C, C)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	k = -1
	goto f
c:
	c = g
	goto h
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		g = d
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if G == 0 {
		g = d
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if q == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)+108))
	r = H
r:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+100))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, I, r)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		g = L
		goto c
	}
b:
	return 0
q:
	r = 0
	goto r
j:
	w = j
	goto k
l:
	z = x
	goto m
n:
	A = x
	goto o
s:
	U = *(*int32)(unsafe.Add(a, uint32(B)+8))
	k = U
	goto f
p:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto s
	}
	goto g
	goto g
}
func Fn15192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bn = Fn14249(m, l0, l3, 128)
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
	i = 9355702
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
	d = Fn15838(m, a8, 8972679, 75)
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
	a9 = 9355702
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9
	bD = Fn14268(m, l0, 9308215, h+-32)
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
	af = Fn14336(m, l2)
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
	bI = Fn15191(m, l0, d, l, l3+4)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	ai = bI
f:
	Fn15843(m, d, a8, 8972679, 88)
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
	bq = Fn14268(m, l0, 9337991, h+-16)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	g = base.B2i32(0 < bq)
	goto b
j:
	i = 9225772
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
	bw = Fn14268(m, l0, 9343361, b)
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
	a9 = 9236699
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
func Fn15215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	x = Fn14249(m, l0, l2, 128)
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
	z = Fn14336(m, o)
	a = m.M
	p = z
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if l3 == 1 {
		goto i
	}
	q = 8517508
j:
	if l3 == 2 {
		goto k
	}
	r = q
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	A = Fn14268(m, l0, 9343581, c+16)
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
	C = Fn15192(m, l0, 9156724, g, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		b = d
		goto b
	}
	E = Fn15192(m, l0, 9156737, h, e)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = d
		goto b
	}
	G = Fn15702(m, l0, l1+8, e)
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
	J = Fn14249(m, l0, e, 128)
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
	N = Fn14268(m, l0, 9305973, c)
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
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8982155, 297, 8456997)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 5, b, j, j)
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
	q = 8411313
	goto j
k:
	r = 8411298
	goto l
}
func Fn15447(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8507795
	d = b + 12
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 8507695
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 8397626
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 8772979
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
	s = Fn15470(m, q, r, b+32)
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
func Fn15485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, c, n, o, g, p, h, q, r, f, s, t, u, d, v int32
	var i, w, x, y, z, j, A, B, C, D, E, F, k, G, H, I int32
	var J, K, L, N, e int32
	_, _ = w, H
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h&2048 != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if t != 256 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if u == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if d == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+100))
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h | 2048
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = Fn14963(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	z = *(*int32)(unsafe.Add(a, uint32(d)+100))
	j = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, y, l1, l2, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 0 < j {
		goto d
	}
	B = Fn14965(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8978150, 570, 8404953)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto g
	}
	k = 9355702
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	Fn14961(m, 6, 234, 8560388, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = Fn14966(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = j
c:
	m.G0 = b + 16
	return e
e:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8978150, 549, 8404953)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 134, g, g)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		e = -1
		goto c
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8978150, 554, 8404953)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 188, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = f
	goto c
b:
	J = Fn15481(m, l0, l3, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto i
	}
	L = Fn15484(m, l0, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto c
g:
	k = i
	goto h
i:
	e = -1
	goto c
}
func Fn15727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var q, b, h, i, e, r, c, f, s, d, g, t, j, k, u, v int32
	var w, l, n, x, y, o, z int32
	var A, B, C, D, E, F, p, G, H int64
	q = m.G0
	b = q - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l3
	h = b + 32
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = 8854400
	i = b + 52
	if l4 != 0 {
		goto c
	}
	c = i
d:
	if l6 != 0 {
		goto e
	}
	d = c
f:
	if l8 != 0 {
		goto g
	}
	j = d
h:
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(k))) = p
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	G = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(j))) = H
	v = Fn15432(m, l0, l1, l2, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = 0
	n = base.B2i32(l < v)
	if n == l {
		goto i
	}
b:
	m.G0 = b + 144
	return n
c:
	e = b + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8473094
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	c = b + 72
	goto d
e:
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l7
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(f))) = 8410788
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = D
	d = c + 20
	goto f
g:
	g = b + 12
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l9
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(g))) = 8636211
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	E = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	j = d + 20
	goto h
a:
	return 0
i:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8981337, 269, 8778032)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 164, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, q, b, e, r, k, l, h, n, f, i, o, s, t, j, p int32
	var g, u, v, w, x, y, z, d int32
	c = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	if l3 <= c {
		d = c
		goto a
	}
	if l3 == 1 {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 48 {
		d = c
		goto a
	}
	k = 2
	l = l3 - k
	h = e + k
	n = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	f = n & 255
	if 0 <= n {
		goto d
	}
	switch f - 129 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		d = c
	}
a:
	m.G0 = b + 16
	return d
b:
	u = Fn15749(m, b+4, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	if u == 0 {
		d = c
		goto a
	}
	w = Fn15749(m, b+4, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	if w == 0 {
		d = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y != 0 {
		d = c
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	d = g - z
	goto a
d:
	if uint32(l) < uint32(f) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = f + h
	goto b
f:
	if uint32(l3) < 4 {
		d = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	j = s | t<<8
	if uint32(l3-4) < uint32(j) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	p = e + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	g = j + p
	goto b
e:
	if l == 0 {
		d = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32(l3-3) < uint32(i) {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	o = e + 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	g = i + o
	goto b
c:
	return 0
}
func Fn15762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, n, o, p, q, g, r, h, c, s, i, j, e, b int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, f int32
	d = 0
	if l0 != 0 {
		b = l0
		goto b
	}
	k = Fn16044(m, 25696244, 10066)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if k == 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	if n == 0 {
		c = d
		goto a
	}
	o = Fn16044(m, 25696252, 10067)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	if o == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[128]))
	if q == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[129]))
	if uint32(g) <= 255 {
		goto e
	}
	h = 0
f:
	c = h
a:
	s = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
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
	r = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[131])))
	h = r
	goto f
g:
	j = 25696076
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
func Fn15895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn15839(m, 40, 8985780, 55)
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
	Fn14959(m)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	Fn14960(m, 8985780, 265, 9074557)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	Fn14961(m, 15, 524556, 9059741, 0)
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
	Fn14959(m)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	Fn14960(m, 8985780, 272, 9074557)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ad = 0
	Fn14961(m, 15, 115, ad, ad)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	return 0
A:
	Fn14959(m)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	Fn14960(m, 8985780, 276, 9074557)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	ae = 0
	Fn14961(m, 15, 116, ae, ae)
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
	aB = Fn16457(m, aA, b)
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
	Fn15841(m, b, 8985780, 68)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	return 0
}
func Fn16257(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, z, A, l, d, B, j, n, o, C, p, q, D, b, c, f int32
	var k, r, s, t, u, v, w, e, g, h, E, x, y int32
	var F, G, H int64
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = z + A
	d = Fn15838(m, (l-base.B2i32(l != i))*24+32, 8984578, 549)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if d != 0 {
		goto c
	}
d:
	return d
b:
	return 0
c:
	j = 8
	n = l1 + j
	o = l0 + j
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	p = C & -2
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 0
	c = i
	f = d + j
	k = i
	r = p
e:
	if D <= c {
		goto f
	}
	if q <= b {
		goto g
	}
	s = 24
	t = o + c*s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = n + b*s
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if u <= w {
		goto h
	}
	e = v
	g = b + 1
	h = c
a:
	F = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	x = 1
	y = E&x | r
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(y)
	b = g
	c = h
	f = f + 24
	k = k + x
	r = y
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	goto d
f:
	if q <= b {
		goto i
	}
	e = n + b*24
	g = b + 1
	h = c
	goto a
g:
	e = o + c*24
	g = b
	h = c + 1
	goto a
h:
	e = t
	g = b + base.B2i32(u == w)
	h = c + 1
	goto a
}
func Fn16590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	A = Fn14268(m, l2, 9335871, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
a:
	m.G0 = b + 80
	return 1
d:
	Fn16582(m, l2, c, l3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	h = Fn14268(m, l2, 9307252, b - -64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	k = Fn14268(m, l2, 9307311, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	o = Fn14268(m, l2, 9327001, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto k
l:
	Fn16583(m, l2, 8523719, d, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	s = Fn14268(m, l2, 9307279, b+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn16804(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn27947(m, l1, v)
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
	W = Fn15799(m, base.I32_extend8_s(B))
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
	T = Fn14645(m, l1, 58, y, 10677, d+4)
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
	aa = Fn15799(m, base.I32_extend8_s(E))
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
	ae = Fn15799(m, base.I32_extend8_s(G))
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
	ai = Fn15799(m, base.I32_extend8_s(K))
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
func Fn17419(m *base.Module, l0 int32, l1 int32) {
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
	Fn15844(m, l0, 240)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		return
	}
	return
}
func Fn17671(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn15844(m, b+12, 1024)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		return
	}
	m.G0 = b + 1040
	return
}
func Fn17882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, d, j, o, b, c, k, f, p, l, q, r, s, t, u, v int32
	var g, h, w, x, y, z, A, B, C, D, i, E, F, G, H, I int32
	var J, K, n, L int32
	_, _, _, _, _, _ = x, z, B, F, H, J
	e = m.G0
	d = e + -64
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(j)+144))
	b = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	base.MemoryCopy(m, c, k, int32(400))
	x = Fn17787(m, c, d, 32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn17787(m, c, l1, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn17788(m, c, e+-32, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.T0[l].(func(*base.Module, int32, int32))(m, l3, g)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
c:
	m.T0[p].(func(*base.Module, int32, int32))(m, l3, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.MemoryCopy(m, c, k, int32(400))
	F = Fn17787(m, c, l3, 32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn17787(m, c, e+-32, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn17788(m, c, e+-32, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = i + 1
	if n != 15 {
		i = n
		goto c
	}
	if b != 0 {
		goto d
	}
e:
	if g != b<<1+2 {
		g = g + 1
		h = h + b
		goto b
	}
	Fn15844(m, e+-32, 32)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = d - -64
		return 1
	}
a:
	return 0
d:
	base.MemoryCopy(m, h, e+-32, b)
	goto e
}
func Fn18095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, r, b, g, s, l, t, u, n, e, v, w, x, y, z, A int32
	var B, o, C, p, c, D, E, F, G, H, I, J, K, L, q, N int32
	var h, i, O, P, Q, d, R, j, S, f int32
	var T, U, V, W int64
	k = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	g = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l = s & 61440
	if l != 4096 {
		goto e
	}
	if g == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	u = *(*int32)(unsafe.Add(a, _consts[132]))
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	U = *(*int64)(unsafe.Add(a, _consts[133]))
	V = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	W = *(*int64)(unsafe.Add(a, _consts[134]))
	n = base.B2i32(base.I64_extend_i32_u(t^u)|(T^U|(V^W)) == 0)
g:
	if n != 0 {
		goto h
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	v = Fn15878(m, b+4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		j = e
		goto d
	}
	x = Fn19818(m, b+4, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		d = e
		goto b
	}
	z = Fn15880(m, b+4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		d = e
		goto b
	}
	if b == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	o = 1
j:
	if o == 0 {
		d = e
		goto b
	}
	Fn15888(m, b+4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		goto k
	}
	c = Fn15838(m, p, 8972491, 951)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c == 0 {
		d = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = Fn15875(m, b+4, c, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		d = c
		goto b
	}
	H = Fn19818(m, b+4, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		d = c
		goto b
	}
	J = Fn15880(m, b+4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		d = c
		goto b
	}
	if b == 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	q = 1
m:
	if q == 0 {
		d = c
		goto b
	}
	Fn15888(m, b+4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = c
n:
	i = Fn14083(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i == 0 {
		j = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn14085(m, i, h, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	f = 1
c:
	m.G0 = b + 32
	return f
e:
	if l != 0 {
		f = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 5
	f = 1
	goto c
f:
	n = 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	f = 1
	goto c
d:
	Fn15841(m, j, 8972491, 984)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		f = k
		goto c
	}
a:
	return 0
b:
	Fn15888(m, b+4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	j = d
	goto d
i:
	o = 0
	goto j
k:
	h = 0
	goto n
l:
	q = 0
	goto m
}
func Fn18125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1530, 8863936)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 524550, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1530, 8863936)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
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
	c = Fn17066(m, r, l1)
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
	w = Fn16134(m, 11818, l0, 9010629, c, l2, v, 10246, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(0 < w)
b:
	y = Fn14230(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return d
f:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	t = Fn15952(m, l0+16, l5, l6)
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
	b = Fn17066(m, D, l1)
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
	I = Fn16134(m, 11820, l0, 9040180, b, l2, H, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14230(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(0 < I)
i:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	F = Fn14230(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
}
func Fn18127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1532, 8863974)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 524550, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1532, 8863974)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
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
	c = Fn17066(m, r, l1)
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
	w = Fn16134(m, 11818, l0, 9010863, c, l2, v, 10246, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(0 < w)
b:
	y = Fn14230(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return d
f:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	t = Fn15952(m, l0+16, l5, l6)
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
	b = Fn17066(m, D, l1)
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
	I = Fn16134(m, 11820, l0, 9040209, b, l2, H, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14230(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(0 < I)
i:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	F = Fn14230(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
}
func Fn18135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, b, i, q, r, s, t, u, v, j, k, d, w, x, y, z int32
	var A, B, C, D, E, F, l, n, f, G, g, H, I, h, o, J int32
	var K, L, e, N, c int32
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	i = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	q = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if q != 0 {
		goto d
	}
	if l4 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	C = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, B, b+4, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = E
	n = F
g:
	f = Fn18391(m, l1, l2, n, l, l5, l6)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto h
	}
	h = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	switch J - 6 {
	case 0:
		goto i
	default:
		e = h
	case 10:
		goto j
	}
c:
	Fn14103(m, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = e
b:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	if l4 != 0 {
		goto k
	}
	j = i
	k = 0
l:
	d = Fn18390(m, l1, l2, k, j, l5, l6)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto m
	}
	y = Fn16144(m, l0, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn16143(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = y
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	s = m.T0[l4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, r, b+12, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = u
	k = v
	goto l
a:
	return 0
n:
	c = 0
	goto b
m:
	Fn16143(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = 0
	goto b
e:
	l = -1
	n = 0
	goto g
f:
	c = 0
	goto b
h:
	g = 0
	H = Fn16133(m, 10245, 9010890, l0, f, g, g, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = H
	goto c
j:
	Fn14084(m, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = h
	goto c
i:
	Fn14046(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	e = h
	goto c
}
func Fn18353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1740, 8864055)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 524550, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1740, 8864055)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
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
	c = Fn17066(m, r, l1)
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
	w = Fn16134(m, 11818, l0, 9010629, c, l2, v, 10246, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(0 < w)
b:
	y = Fn14230(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return d
f:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	t = Fn15952(m, l0+16, l5, l6)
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
	b = Fn17066(m, D, l1)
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
	I = Fn16134(m, 11820, l0, 9040180, b, l2, H, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14230(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(0 < I)
i:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	F = Fn14230(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
}
func Fn18363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1760, 8864142)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 524550, j, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1760, 8864142)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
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
	c = Fn17066(m, r, l1)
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
	w = Fn16134(m, 11818, l0, 9010629, c, l2, v, 10246, l0+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = base.B2i32(0 < w)
b:
	y = Fn14230(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return d
f:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 786690, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
g:
	t = Fn15952(m, l0+16, l5, l6)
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
	b = Fn17066(m, D, l1)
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
	I = Fn16134(m, 11820, l0, 9040180, b, l2, H, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14230(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return base.B2i32(0 < I)
i:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8972491, 1247, 8854502)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 786690, h, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
j:
	F = Fn14230(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
}
func Fn18420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, c, i, n, o, d, p, j, q, e, r, s, t, f, u int32
	var k, v, w, x, y, z, A, B, C, D, g, E, F, G, H, I int32
	var J, b int32
	h = 0
	l = m.G0
	c = l - 32
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	i = h
e:
	if i == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if uint32(j) <= 3 {
		goto g
	}
	e = h
h:
	if l2&1 != 0 {
		goto i
	}
	if l2&2 == 0 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if B&1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	F = Fn14268(m, l0, 9336486, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		goto c
	}
	b = 0
b:
	m.G0 = c + 32
	return b
d:
	i = l0
	goto e
f:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8974891, 395, 8435555)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 786690, d, d)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = d
		goto b
	}
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[135])))
	e = q
	goto h
c:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	I = Fn15133(m, l0, 9157923, l1+9, H)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	b = base.B2i32(I != 0)
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if r == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	k = 0
	v = Fn14268(m, l0, 9336466, c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		b = k
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	z = Fn15133(m, l0, 9156766, x, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		b = k
		goto b
	}
	goto c
k:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8974891, 416, 8435555)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 221, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = f
	goto b
j:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8974891, 427, 8435555)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 220, g, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = g
	goto b
}
func Fn18642(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, e, f, o, p, q, r, s, t, u, v, w, x, y int32
	var z, A, g, h, d, i, B, C, j, D, k, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var T, c int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 48, 8983966, 334)
	a = m.M
	n = m.ExcPending
	if n != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = Fn17078(m, p, q, b+24, b+28)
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
	v = Fn17078(m, t, u, b+32, b+36)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = Fn17078(m, x, y, b+16, b+20)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto b
	}
	g = 8
	h = b + g
	d = l0 + g
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto g
	}
	j = 0
h:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	k = 1
i:
	if k != 0 {
		T = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
		return b
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15487(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn17071(m, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, I, J, 8983966, 374)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15843(m, L, N, 8983966, 375)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15843(m, P, Q, 8983966, 376)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	Fn15841(m, b, 8983966, 387)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto d
e:
	f = Fn15488(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	if f == 0 {
		goto b
	}
	goto f
g:
	B = Fn15020(m, i)
	a = m.M
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(d)+4))
		j = C
		goto h
	}
	k = 0
	goto i
}
func Fn18840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn15367(m, b, J)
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
	Fn14959(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	Fn14960(m, 8975800, 966, 8792593)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	t = 0
	Fn14961(m, 57, 173, t, t)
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
	ac = Fn15370(m, A, b, z, y)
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
	aa = Fn15339(m, A, b, z, y)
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
	Fn15340(m, b, J)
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
func Fn18879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, w, b, p, q, f, e, c, g, j, k, x, y, z, r, A int32
	var s, B, t, C, D, E, l, n, h, i, u, v, F, G, o int32
	d = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	if l0 == d {
		o = d
		goto c
	}
	if l1&1 == 0 {
		o = d
		goto c
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	if l2 == p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == 0 {
		goto e
	}
	f = 0
	e = l2
	c = q
	g = d
	j = d
	k = d
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x != 112 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if y != 114 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	switch z - 105 {
	case 0:
		goto h
	default:
		l = f
		n = g
		h = j
		i = k
	case 6:
		goto i
	}
d:
	u = e + 20
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v != 0 {
		f = l
		e = u
		c = v
		g = n
		j = h
		k = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
e:
	F = Fn18875(m, l0, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	o = F
c:
	m.G0 = b + 32
	return o
a:
	l = f
	n = g
	h = j
	i = k
	goto d
f:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn14960(m, 8964295, t, 8610586)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	o = 0
	goto c
i:
	B = Fn27948(m, 8549527, c+3)
	a = m.M
	if B != 0 {
		goto a
	}
	if g == 0 {
		l = f
		n = e
		h = j
		i = e
		goto d
	}
	t = 63
	goto f
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if r != 118 {
		goto j
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	s = A
k:
	if s != 0 {
		goto a
	}
	if f == 0 {
		l = e
		n = g
		h = e
		i = k
		goto d
	}
	t = 52
	goto f
j:
	s = 118 - r
	goto k
b:
	return 0
}
func Fn18923(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn27948(m, 8407714, h)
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
	u = Fn15943(m, g, b+12, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 1 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8975846, 670, 8530855)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 158, k, k)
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
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8964446, 320, 8614374)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	Fn14961(m, 57, 252, 8908320, b)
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
	G = Fn17916(m, F, j, l0)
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
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8975846, 679, 8530855)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 57, 178, 8907472, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = r
	goto b
}
func Fn18948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn15642(m, i, l1, l0)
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
	K = Fn15642(m, p, l1, l0)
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
func Fn18958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, p, f, q, d, h, l, b, r, s, g, t, n, u, i, o int32
	var v, w, j, x, y, z, k, A, B, C, D, E, c int32
	e = 0
	p = m.G0
	f = p - 16
	m.G0 = f
	if l0 == e {
		c = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q&3 == 2 {
		c = e
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l) <= 4 {
		goto d
	}
e:
	Fn15841(m, d, 8975754, 108)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = e
b:
	m.G0 = f + 16
	return c
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	g = l * 28
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	n = t - 1454
	if uint32(n) <= 2 {
		goto g
	}
	i = 0
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 23698192
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if v&3 == o {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Fn15119(m, h, d, w, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	k = Fn15119(m, h, d, z, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	if j == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	c = b
	goto b
d:
	b = Fn15838(m, 28, 8975754, 95)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[139])))
	i = u
	goto h
i:
	c = b
	goto b
c:
	Fn15841(m, d, 8975754, 80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15598(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15598(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15841(m, b, 8975754, 83)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	goto b
}
func Fn19073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, F, k, t, f, g, d, e, h, G, H, I, u, J, K, L int32
	var i, b, c, v, w, x, N, l, O, y, p, z, P, q, A, Q int32
	var R, B, S, n, T, C, r, D, U, s, E, V, W, o int32
	j = 0
	F = m.G0
	k = F - 16
	m.G0 = k
	if l0 == j {
		goto e
	}
	if l1 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t == 0 {
		goto c
	}
	f = l1
	g = t
	d = j
	e = j
	h = j
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch G - 98 {
	case 0:
		goto j
	default:
		i = d
		b = e
		c = h
	case 17:
		goto k
	}
b:
	v = f + 20
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		f = v
		g = w
		d = i
		e = b
		h = c
		goto i
	}
	if b != 0 {
		goto l
	}
m:
	if c == 0 {
		goto c
	}
	B = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	if n == B {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	C = T
o:
	if C != 0 {
		goto p
	}
	E = 0
q:
	V = Fn15914(m, c, E)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		o = B
		goto d
	}
c:
	o = 1
d:
	m.G0 = k + 16
	return o
e:
	o = 0
	goto d
f:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8963855, u, 8613641)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	Fn14961(m, 57, 252, 8908320, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
k:
	I = Fn27948(m, 8774342, g+1)
	a = m.M
	if I != 0 {
		i = d
		b = e
		c = h
		goto b
	}
	if e == 0 {
		i = d
		b = f
		c = h
		goto b
	}
	u = 74
	goto f
j:
	H = Fn27948(m, 8773001, g+1)
	a = m.M
	if H != 0 {
		i = d
		b = e
		c = h
		goto b
	}
	if d == 0 {
		i = f
		b = e
		c = f
		goto b
	}
	u = 50
	goto f
a:
	return 0
l:
	x = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == x {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	y = O
s:
	if y != 0 {
		goto t
	}
	A = 0
u:
	Q = Fn15914(m, b, A)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		o = x
		goto d
	}
	goto m
r:
	y = 0
	goto s
t:
	p = 0
	if l == p {
		q = p
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if z == 0 {
		q = p
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = P
g:
	A = q
	goto u
n:
	C = 0
	goto o
p:
	r = 0
	if n == r {
		s = r
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if D == 0 {
		s = r
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+4))
	s = U
h:
	E = s
	goto q
}
func Fn19248(m *base.Module, l0 int32) int32 {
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
	b = Fn15855(m, l0, 352, 8983510, 644)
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
	o = Fn15855(m, n, z, 8983510, 668)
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
	Fn15016(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn15012(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn15841(m, F, 8983510, 630)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, H, 8983510, 631)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15255(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15841(m, b, 8983510, 633)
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
	j = Fn15029(m, i)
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
	l = Fn15852(m, k, 8983510, 665)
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
func Fn19813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, o, p, q, r, f, s, t, u, v, g, w, d, x, y, h int32
	var z, i, A, B, C, j, D, E, F, k, G, b, H, e, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, c, V, l int32
	n = Fn19814(m, l0, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	l = 0
d:
	return l
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if t == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		goto g
	}
	i = Fn15111(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if i <= 0 {
		goto h
	}
	if uint32(l2) < uint32(i) {
		goto i
	}
	b = Fn15015(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto j
	}
	e = 0
	I = Fn15022(m, b, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		c = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = Fn15023(m, b, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = Fn15023(m, b, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		c = e
		goto b
	}
	T = Fn15025(m, b, l1, 0)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	c = base.B2i32(T != 0)
b:
	Fn15016(m, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = c
	goto d
e:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8984087, 148, 8777806)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 130, f, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8984087, 153, 8777806)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 131, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
g:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8984087, 159, 8777806)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 122, h, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
h:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8984087, 164, 8777806)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 142, j, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return 0
i:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8984087, 168, 8777806)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 202, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return 0
j:
	c = 0
	goto b
}
func Fn19915(m *base.Module, l0 int32) int32 {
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
	l = Fn19913(m, l0)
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
	g = Fn19981(m, l0)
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
	w = *(*int32)(unsafe.Add(a, _consts[140]))
	if w != 0 {
		goto o
	}
p:
	E = *(*int32)(unsafe.Add(a, _consts[142]))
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
	Fn19856(m, b, c)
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
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25702016
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = B - y
	C = 25702052
	D = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = D - 1
	goto p
}
func Fn19944(m *base.Module, l0 int32) {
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
	Fn19953(m, d)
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
	Fn19954(m, n)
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
	Fn19955(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn19971(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, n, o, g, p, q, r, e, h, s, i, j, t, u, b int32
	var k, c, v, w, x, l, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _ = E, G
	if l0 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if q != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i != 0 {
		goto h
	}
	b = g
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k != 101 {
		goto j
	}
	c = 0
k:
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	if c == 0 {
		goto l
	}
m:
	Fn19925(m, b, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = x
n:
	Fn19929(m, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[140]))
	if A != 0 {
		goto o
	}
p:
	I = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	Fn19929(m, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return c
c:
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p - 1
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	e = r + 96
q:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if l0 != h {
		e = h + 48
		goto q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	goto g
h:
	j = 0
	Fn19972(m, i, j, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = u
		goto i
	}
a:
	return 0
j:
	c = k
	goto k
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	l = b
	goto n
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if v == 0 {
		goto r
	}
	goto m
o:
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25702016
	F = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = F - C
	G = 25702052
	H = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = H - 1
	goto p
}
func Fn20004(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) {
	a := m.M
	var n, o, d, e, p, q, r, s, t, b, f, u, g, h, v, w int32
	var x, i, y, z, A, j, k, B, C, D, E, F, G int32
	var c, l int64
	_ = r
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	switch l4 - 1 {
	case 0, 15:
		c = l2
		e = l4
		goto e
	default:
	}
	if l4 == 4 {
		goto f
	}
	d = l4
g:
	c = l2 & -2
	e = d
e:
	if 2147483648 <= uint64(c) {
		goto h
	}
	Fn19995(m, l0, l1, base.I32_wrap_i64(c), e, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if f&25090 != 2 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if u != 1 {
		goto a
	}
	if f&4096 != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B <= k {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(D)
c:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	F = E | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(F)
a:
	G = m.G0
	m.G0 = G + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = 2
	goto g
h:
	if uint32(l3-1) <= 4294967293 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 18
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = Fn19921(m, q, 8765921, -1, 1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
j:
	m.T0[l3].(func(*base.Module, int32))(m, l1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto k
	}
b:
	return
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g == 14029 {
		goto l
	}
	j = g
m:
	if j == 14030 {
		goto c
	}
	goto a
l:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h != 0 {
		goto n
	}
	l = 0
o:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint64(base.I64_extend_i32_s(i+1)) <= uint64(l) {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = A
	goto m
n:
	v = *(*int32)(unsafe.Add(a, _consts[141]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = base.I64_extend_i32_s(w)
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(y+i))) = uint8(z)
	goto c
}
func Fn20199(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20254(m *base.Module, l0 int32, l1 int64) {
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
	j = Fn20059(m, b, 1016)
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
func Fn20284(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, d, l, n, h, o, p, q, r, f, s, e, t, u, v int32
	var w, x, y, z, g, A, c, B, i, j, C int32
	_, _, _ = n, q, y
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = *(*int32)(unsafe.Add(a, _consts[145]))
	if k < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[146]))
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[146])) = l
	n = 25702476
	h = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = h - 1
	o = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[149])) = base.B2i32(h <= o)
	p = *(*int32)(unsafe.Add(a, _consts[150]))
	if uint32(p) < uint32(b) {
		goto d
	}
e:
	q = 25702020
	r = *(*int32)(unsafe.Add(a, _consts[151]))
	f = r + 1
	*(*int32)(unsafe.Add(a, _consts[151])) = f
	s = *(*int32)(unsafe.Add(a, _consts[152]))
	if uint32(f) <= uint32(s) {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = f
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
	e = Fn19863(m, base.I64_extend_i32_s(b))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	if e == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, _consts[141]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[150]))
	if uint32(x) < uint32(b) {
		goto g
	}
h:
	y = 25702024
	z = *(*int32)(unsafe.Add(a, _consts[153]))
	g = z + v
	*(*int32)(unsafe.Add(a, _consts[153])) = g
	A = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(g) <= uint32(A) {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[154])) = g
	c = e
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	goto e
c:
	return 0
g:
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	goto h
}
func Fn20366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, B, h, n, C, b, i, c, d, o, p, q, D, E, e, f int32
	var r, s, F, t, G, H, j, u, v, w, k, x, y, z, I, l int32
	var A int32
	g = 0
	B = m.G0
	h = B - 16
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = -1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < n {
		C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		b = C
		i = g
		c = g
		d = g
		for {
			o = *(*int32)(unsafe.Add(a, uint32(b)))
			if o < 8 {
				e = c
				f = d
			} else {
				p = o - 8
				q = int32(1) << (uint(p) % 32)
				D = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
				if D == 0 {
					e = c
					f = int32(int64(q) | int64(d))
				} else {
					E = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
					if E != 2 {
						e = c
						f = d
					} else {
						*(*int32)(unsafe.Add(a, uint32(h+8+p<<2))) = i
						e = int32(int64(q) | int64(c))
						f = d
					}
				}
			}
			r = i + 1
			if n != r {
				b = b + 12
				i = r
				c = e
				d = f
				continue
			}
			break
			break
		}
		s = base.B2i32(f&(e^-1) == 0)
	} else {
		s = 1
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F <= 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		if 0 <= G {
		} else {
			H = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
			if H != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1)+32)) = 1
			}
		}
	}
	if s != 0 {
		j = 0
		u = *(*int32)(unsafe.Add(a, uint32(h)+8))
		if u < j {
			l = j
		} else {
			*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
			v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			w = v + u<<3
			k = 1
			*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(k)
			*(*int32)(unsafe.Add(a, uint32(w))) = k
			x = *(*int32)(unsafe.Add(a, uint32(h)+12))
			if x < 0 {
				l = k
			} else {
				y = 3
				z = v + x<<(uint(y)%32)
				I = 1
				*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(I)
				*(*int32)(unsafe.Add(a, uint32(z))) = 2
				l = y
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = l
		A = j
	} else {
		A = 19
	}
	return A
}
func Fn20421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, u, e, b, v, d, c, j, k, w, f, x, l, g, h, i int32
	var n, o, y, p, q, r, z, A, B int32
	var s int64
	t = l1
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = Fn19876(m, u, base.I64_extend_i32_u(e+53))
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
	x = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))))
	if x < k {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if uint32(A) < 2 {
		goto b
	}
	Fn20439(m, l0, b, l2)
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
func Fn20624(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn19935(m, b)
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
	Fn20625(m, l0, l1, f, k, k)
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
	Fn20626(m, l0, A, 0, f, y+1, z)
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
	p = Fn20048(m, l0)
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
	J = Fn20060(m, c, 152, l1, q, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
}
func Fn20983(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, k, f, g, h, l, n, o, i, p, q, r, j, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var e int32
	var J, K int64
	_, _ = D, F
	d = m.G0
	b = d + -64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(d+-12))) = g
	*(*int32)(unsafe.Add(a, uint32(d+-16))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	h = Fn20984(m, k, 0, 9156347, d+-32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if h != 0 {
		e = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if n != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q == 0 {
		goto e
	}
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn20980(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn20981(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn20982(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[140]))
	if z != 0 {
		goto g
	}
h:
	H = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b - -64
	return e
a:
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	i = Fn20984(m, o, 0, 9156451, d+-48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if i != 0 {
		e = i
		goto b
	}
	goto d
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	K = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	j = Fn20984(m, r, 0, 9156156, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto b
	}
	goto f
g:
	A = *(*int32)(unsafe.Add(a, _consts[141]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = 25702016
	E = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = E - B
	F = 25702052
	G = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = G - 1
	goto h
}
func Fn21020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, an, ao, ap, C, i, aq, q, D, h, ar, E, as, d, e, r int32
	var F, G, H, s, I, j, J, l, K, t, L, N, u, n, O, P int32
	var Q, R, S, T, at, U, c, au, v, b, w, av, f, x, V, W int32
	var X, y, Y, k, Z, o, aa, z, ab, ac, A, p, ad, ae, af, ag int32
	var ah, ai, aw, aj, g, ak, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, al, am, aJ int32
	_, _ = aC, aE
	B = 0
	an = m.G0
	m.G0 = an - 32
	ao = m.G0
	if ao < B {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == 0 {
		goto f
	}
	am = B
g:
	aJ = m.G0
	m.G0 = aJ + 32
	return am
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	q = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	D = q << 3
	if D != 0 {
		goto h
	}
i:
	h = Fn21093(m, i, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if E == 0 {
		goto j
	}
	if h == 0 {
		al = E
		goto k
	}
c:
	ay = *(*int32)(unsafe.Add(a, _consts[140]))
	if ay != 0 {
		goto l
	}
m:
	aG = *(*int32)(unsafe.Add(a, _consts[142]))
	m.T0[aG].(func(*base.Module, int32))(m, h)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)+44))
	al = aI
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	am = al
	goto g
h:
	base.MemoryFill(m, C, int32(0), D)
	goto i
d:
	return 0
j:
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if as == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = l0 + 16
	r = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= r {
		goto n
	}
	F = 255
	G = r & F
	H = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	s = H & F
	if 0 <= H {
		goto o
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	j = (I&127 | G<<14) & 2080895
	if 0 <= I {
		goto p
	}
	J = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	l = (s<<14 | J&127) & 2080895
	if 0 <= J {
		goto q
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	t = K | j<<14
	L = base.I32_extend8_s(K)
	if 0 <= L {
		goto r
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	u = N&255 | l<<14
	n = l | j<<7
	if 0 <= N {
		goto s
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	P = O&255 | t<<14
	if 0 <= O {
		goto t
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	S = R&255 | u<<14
	T = P & 2080895
	if 0 <= R {
		goto u
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	U = 15
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(S<<8&532709120|(at|T<<(uint(U)%32))) | base.I64_extend_i32_u(int32(uint32(L)>>3)&U|n<<4)<<32
	c = 9
a:
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if au <= c {
		goto c
	}
	if q <= 0 {
		goto c
	}
	v = c
	b = C
	w = 1
v:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	f = av + v
	x = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if 0 <= x {
		goto w
	}
	V = 255
	W = x & V
	X = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	y = X & V
	if 0 <= X {
		goto x
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	k = (Y&127 | W<<14) & 2080895
	if 0 <= Y {
		goto y
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	o = (y<<14 | Z&127) & 2080895
	if 0 <= Z {
		goto z
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	z = aa | k<<14
	ab = base.I32_extend8_s(aa)
	if 0 <= ab {
		goto A
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	A = ac&255 | o<<14
	p = o | k<<7
	if 0 <= ac {
		goto B
	}
	ad = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	ae = ad&255 | z<<14
	if 0 <= ad {
		goto C
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ah = ag&255 | A<<14
	ai = ae & 2080895
	if 0 <= ag {
		goto D
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	aj = 15
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ah<<8&532709120|(aw|ai<<(uint(aj)%32))) | base.I64_extend_i32_u(int32(uint32(ab)>>3)&aj|p<<4)<<32
	g = 9
b:
	ak = g + v
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ax <= ak {
		goto c
	}
	if w < q {
		v = ak
		b = b + 8
		w = w + 1
		goto v
	}
	goto c
n:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(r) & 255
	c = 1
	goto a
o:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(G<<7&16256 | s)
	c = 2
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(j | s<<7&16256)
	c = 3
	goto a
q:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(l | j<<7)
	c = 4
	goto a
r:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(t|l<<7) | base.I64_extend_i32_u(int32(uint32(j)>>18))<<32
	c = 5
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(u|t<<7&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>18))<<32
	c = 6
	goto a
t:
	Q = 7
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(P&-266354561|u<<(uint(Q)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(n)>>11))<<32
	c = Q
	goto a
u:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(S&-266354561|T<<7) | base.I64_extend_i32_u(int32(uint32(n)>>4))<<32
	c = 8
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(x) & 255
	g = 1
	goto b
x:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(W<<7&16256 | y)
	g = 2
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(k | y<<7&16256)
	g = 3
	goto b
z:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(o | k<<7)
	g = 4
	goto b
A:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(z|o<<7) | base.I64_extend_i32_u(int32(uint32(k)>>18))<<32
	g = 5
	goto b
B:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(A|z<<7&266354560) | base.I64_extend_i32_u(int32(uint32(p)>>18))<<32
	g = 6
	goto b
C:
	af = 7
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ae&-266354561|A<<(uint(af)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(p)>>11))<<32
	g = af
	goto b
D:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(ah&-266354561|ai<<7) | base.I64_extend_i32_u(int32(uint32(p)>>4))<<32
	g = 8
	goto b
l:
	az = *(*int32)(unsafe.Add(a, _consts[141]))
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto d
	}
	aC = 25702016
	aD = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = aD - aA
	aE = 25702052
	aF = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = aF - 1
	goto m
}
func Fn21187(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[156]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(u)+uint32(_consts[157]))))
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
	d = int32(*(*uint16)(unsafe.Add(a, uint32(y&-2)+uint32(_consts[158]))))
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
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[159]))))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[158]))))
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
func Fn21238(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn19881(m, 9062669, b+32)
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
	h = Fn19904(m, k, c, -1, 128, g, b+44, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[140]))
	if n != 0 {
		goto d
	}
e:
	v = *(*int32)(unsafe.Add(a, _consts[142]))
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
	D = Fn19926(m, d, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn19926(m, d, l1+1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	I = Fn19881(m, 9231962, b+16)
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
	K = Fn19911(m, e)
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
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25702016
	s = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = s - p
	t = 25702052
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = u - 1
	goto e
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = x
	f = h
	goto b
g:
	y = Fn19926(m, d, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	B = Fn19881(m, 8562303, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = B
	goto h
}
func Fn21342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, q, f, h, g, l, c, r, s, n, t, u, v, w, d, x int32
	var y, o, z, A, B, e, C, D, p, E, F, G, i, j, H, I int32
	var b int32
	k = 0
	q = m.G0
	f = q - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(h)+80))
	if g == -1 {
		b = k
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h)+237)))
	if l&2 != 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if w&1 == 0 {
		goto f
	}
	if l&16 != 0 {
		b = k
		goto a
	}
	e = Fn21798(m, l1, l2, g, 1, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if l1 == 0 {
		b = e
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if D&8 == 0 {
		b = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if p != 0 {
		goto g
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if G <= 0 {
		b = e
		goto a
	}
	i = e
	j = 8951470
d:
	H = *(*int32)(unsafe.Add(a, uint32(h)+80))
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	Fn21452(m, l1, l0, j, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	b = i
a:
	m.G0 = f + 16
	return b
e:
	c = Fn21798(m, l1, l2, g, 1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if l1 == 0 {
		b = c
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if s&8 == 0 {
		b = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if n != 0 {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v <= 0 {
		b = c
		goto a
	}
	i = c
	j = 8951430
	goto d
b:
	return 0
h:
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if t <= 0 {
		b = c
		goto a
	}
	goto i
f:
	d = Fn21798(m, l1, l2, g, 2, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if l1 == 0 {
		b = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if y&8 == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if o != 0 {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if B <= 0 {
		b = d
		goto a
	}
	i = d
	j = 8951359
	goto d
j:
	z = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if z <= 0 {
		b = d
		goto a
	}
	goto k
g:
	E = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if E <= 0 {
		b = e
		goto a
	}
	goto c
	goto c
}
func Fn21763(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, h, i, j, d, k, e, l, g, n, f, a int32
	b = 0
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+4)))
	i = int32(*(*uint8)(unsafe.Add(c, uint32(h)+uint32(_consts[160]))))
	if i != 115 {
		a = b
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+2)))
	d = int32(*(*uint8)(unsafe.Add(c, uint32(j)+uint32(_consts[160]))))
	k = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
	e = int32(*(*uint8)(unsafe.Add(c, uint32(k)+uint32(_consts[160]))))
	l = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	g = int32(*(*uint8)(unsafe.Add(c, uint32(l)+uint32(_consts[160]))))
	n = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+3)))
	f = int32(*(*uint8)(unsafe.Add(c, uint32(n)+uint32(_consts[160]))))
	if f == 112 {
		goto b
	}
	switch g - 109 {
	case 0:
		goto c
	default:
		a = b
	case 3:
		goto d
	case 6:
		goto e
	}
a:
	return a
b:
	switch g - 104 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		a = b
		goto a
	case 4:
		goto h
	case 11:
	}
	if e != 109 {
		a = b
		goto a
	}
	if d != 116 {
		a = b
		goto a
	}
	return 23805232
g:
	if e != 109 {
		a = b
		goto a
	}
	if d != 97 {
		a = b
		goto a
	}
	return 23804816
h:
	if e != 100 {
		a = b
		goto a
	}
	if d != 97 {
		a = b
		goto a
	}
	return 23804880
f:
	if e != 116 {
		a = b
		goto a
	}
	if d != 116 {
		a = b
		goto a
	}
	return 23804752
e:
	if e != 111 {
		a = b
		goto a
	}
	if d != 99 {
		a = b
		goto a
	}
	if f != 107 {
		a = b
		goto a
	}
	a = 23805264
	goto a
c:
	if e != 113 {
		a = b
		goto a
	}
	if d != 116 {
		a = b
		goto a
	}
	if f != 116 {
		a = b
		goto a
	}
	return 23804944
d:
	if e != 111 {
		a = b
		goto a
	}
	if d != 112 {
		a = b
		goto a
	}
	if f != 51 {
		a = b
		goto a
	}
	return 23805008
}
func Fn22194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn22187(m, l0, b, 4)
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
	Fn22171(m, l0, 8592297)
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
	Fn22187(m, l0, b, c)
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
	y = Fn13275(m, x, b, c)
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
	Fn22187(m, l0, b, 4)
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
	Fn22172(m, l0, 8592297)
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
func Fn22223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	t = Fn22194(m, l0, f, f)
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
	Fn22187(m, l0, b+7, 9)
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
	s = Fn13275(m, r, b+7, 9)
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
func Fn22316(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14961
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14960
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14959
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
func Fn22320(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14965
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14964
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14963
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
func Fn22322(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14969
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14968
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if u != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 14967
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
func Fn22361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(D+12))) = 15010
		}
	}
	return
}
func Fn22372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(E+12))) = 15021
		}
	}
	return
}
func Fn22382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(E+12))) = 15032
		}
	}
	return
}
func Fn22434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, H, o, r, I, J, c, K int32
	var s, L, N, O, P, t, u int32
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
					*(*uint8)(unsafe.Add(a, uint32(b+o))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 3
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
func Fn22490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, e, d, v, w, x, y, f, g, h, i, z, A, B, C, D int32
	var E, F, j, b, k, l, q, G, n, o, H, r, I, J, c, K int32
	var s, L, N, O, P, t, u int32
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
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
					t = q - c
					if t != 0 {
						j = j + c
						b = b + 3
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
func Fn23070(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32) int32 {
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[161]))))
	if u&1 == 0 {
		goto d
	}
	Fn23063(m, l0, base.I32_wrap_i64(l1), base.I32_wrap_i64(int64(uint64(l1)>>63)), l2)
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
	Fn26629(m, l2)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto c
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23895680
	w = Fn23205(m, b+4)
	a = m.M
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = i
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23911364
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	h = b + 352
	x = 17
	*(*uint8)(unsafe.Add(a, uint32(h)+10)) = uint8(x)
	l = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+8)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9355702
	Fn23546(m, c, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23587(m, z+752, b, l4)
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
	D = Fn23231(m, b, l3, l4)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 23895828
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
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = 24307336
	H = Fn23228(m, b, b+368, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn23760(m, b)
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
func Fn23242(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, d, e, j, b, c, r, f, h, s, k, t, l, u, v int32
	var w, x, y, z, n, A, g, i, B, C, D, o, E int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23895856
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto g
	}
h:
	E = m.G0
	m.G0 = E + 32
	return l0
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = l0 + 16
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto a
	}
	if 0 < j {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto i
	}
	if c&3 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
l:
	goto h
c:
	goto l
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	if g != 0 {
		goto o
	}
	o = -1
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	goto c
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	n = 0
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if n < A {
		goto c
	}
	g = n
	goto d
e:
	if b == 0 {
		goto c
	}
	goto k
a:
	if j <= 0 {
		g = b
		goto d
	}
	goto e
q:
	f = r + 12
	h = 2
r:
	if h+1 < c {
		goto s
	}
	k = 0
t:
	t = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if t < k {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	goto e
j:
	if c < 3 {
		g = b
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto q
s:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	k = s
	goto t
u:
	l = h + 4
	if c <= l {
		goto a
	}
	f = f + 16
	h = l
	goto r
b:
	return 0
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.T0[C].(func(*base.Module, int32))(m, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto n
o:
	o = 0
	goto p
}
func Fn23472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, c, h, u, i, v, d, w, j, k, x, y, z, A, B int32
	var C, l, n, D, E, F, o, G, p, e, q, H, f, I, r, J int32
	var K, L, N, O, P, s, t, Q, R int32
	_, _, _, _ = z, E, L, Q
	g = m.G0
	b = g + -64
	m.G0 = b
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+4)))
	if 32 <= uint32(c) {
		goto e
	}
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	E = Fn23201(m, l1, l2, b, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if G <= o {
		goto f
	}
g:
	Q = Fn26647(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
e:
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < u {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&17 != 0 {
		d = h
		goto c
	}
	if c&2 != 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	d = v
c:
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = base.I32_extend16_s(c)
	if j < 0 {
		goto i
	}
	k = j >> 5
j:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, i, d, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if l < 0 {
		goto k
	}
	n = l >> 5
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B + n
	goto b
h:
	d = l3 + 6
	goto c
i:
	k = w
	goto j
a:
	return
k:
	n = C
	goto l
f:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	e = base.I32_extend16_s(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&17 != 0 {
		f = o
		goto d
	}
	if e&2 != 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e < 0 {
		goto n
	}
	r = e >> 5
o:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+20))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, q, f, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if s < 0 {
		goto p
	}
	t = s >> 5
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O + t
	goto g
m:
	f = g + -58
	goto d
n:
	r = I
	goto o
p:
	t = P
	goto q
}
func Fn23674(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, j, k, l, c, z, A, B, C, D, E, n, o, d int32
	var p, q, F, e, G, H, I, J, f, r, K, L, N, s, t, g int32
	var u, v, O, h, P, Q, R, S, i, w, T, U, V, W int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23910064
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b != 0 {
		goto d
	}
e:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+108)))
	if C != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 0 < n {
		goto h
	}
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+64)))
	if K != 0 {
		goto j
	}
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 0 < s {
		goto l
	}
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if T != 0 {
		goto n
	}
b:
	W = m.G0
	m.G0 = W + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = b - 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		goto o
	}
p:
	Fn24872(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto e
o:
	l = 12
	c = k*l + b - l
q:
	z = Fn23435(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != z {
		c = c - 12
		goto q
	}
	goto p
a:
	return 0
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn25407(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
h:
	o = 0
	d = o
	p = o
	q = n
r:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(F+d)))
	if e != 0 {
		goto s
	}
	f = q
t:
	r = p + 1
	if r < f {
		d = d + 4
		p = r
		q = f
		goto r
	}
	goto i
s:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = J
	goto t
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Fn25407(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	t = 0
	g = t
	u = t
	v = s
u:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(O+g)))
	if h != 0 {
		goto v
	}
	i = v
w:
	w = u + 1
	if w < i {
		g = g + 4
		u = w
		v = i
		goto u
	}
	goto m
v:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, h)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = S
	goto w
n:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn25407(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23786(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	z = Fn26640(m, l0, y+388)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
c:
	w = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23911884
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn26687(m, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
d:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23911884
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn26687(m, l0, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	Fn23682(m, l0, l1+40, s, b+20)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	Fn23681(m, l0, l1+40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	Fn23787(m, l0, l1, b+20)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	o = Fn26640(m, l0, n+772)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	k = Fn26640(m, l0, j+196)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
j:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	h = Fn26640(m, l0, g+1796)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = Fn26640(m, l0, d+452)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto a
	}
b:
	return
}
func Fn24081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	x = Fn26496(m, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto d
	}
	Fn24077(m, l0, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = A
	Fn26497(m, k)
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
func Fn24096(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = Fn26805(m, d, 8551342, l2)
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
	l = Fn25397(m, b+24, 9212384, -1, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch o {
	case 0:
		f = 9355702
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
	p = Fn25397(m, b+24, g, -1, l2)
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
	t = Fn26785(m, c, s, b+20, b+16)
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
	x = Fn25397(m, b+24, 9212377, -1, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25404(m, b+24, t, z, l2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23920836
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn26790(m, c, C, b+8, l2)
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
	Fn25407(m, F)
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
	Fn26767(m, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24328000
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23927864
	k = Fn26996(m, l0+112, l2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 15796
	if l1 != 0 {
		goto f
	}
g:
	f = Fn25405(m, 64)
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
	Fn27005(m, k, f, l2)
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
	w = Fn26646(m, g)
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
	Fn27005(m, k, w, l2)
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
	C = 23927650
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23927650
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23927650
	ae = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn26687(m, f, b+8)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn24386(m *base.Module, l0 int32, l1 int32) int64 {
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
func Fn24639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var u, b, v, w, f, g, x, h, i, j, e, y, z, A, B, C int32
	var k, D, E, F, l, n, d, o, G, p, q, r, H, s, t, c int32
	var I, J int32
	_, _ = D, I
	u = m.G0
	b = u + -64
	m.G0 = b
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	if l2|l3 < 0 {
		c = l2
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if f < 0 {
		goto d
	}
	g = f >> 5
e:
	if g < l2 {
		c = l2
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	h = int32(*(*int16)(unsafe.Add(a, uint32(l0)+96)))
	if h < 0 {
		goto f
	}
	i = h >> 5
g:
	if i < l3 {
		c = l2
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if j == 0 {
		goto c
	}
	e = Fn12103(m, j, 23915624, 23892336, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e == 0 {
		goto c
	}
	if l4 != 0 {
		goto h
	}
	B = Fn23085(m, e, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	k = B
i:
	D = Fn26653(m, b, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l < 0 {
		goto j
	}
	n = l >> 5
k:
	if n <= 0 {
		c = l2
		goto a
	}
	d = Fn24646(m, b, l0+92, l3)
	a = m.M
	o = Fn24646(m, b, l1, l2)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if p < 0 {
		goto l
	}
	q = p >> 5
m:
	r = Fn24646(m, b, l1, l2-q)
	a = m.M
	if base.B2i32(o == d)&base.B2i32(0 <= o|d) != 0 {
		c = l2
		goto a
	}
	if r != d {
		c = l2
		goto a
	}
	if r|d < 0 {
		c = l2
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if s < 0 {
		goto n
	}
	t = s >> 5
o:
	c = l2 - t
a:
	I = Fn26647(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	m.G0 = b - -64
	return c
d:
	g = w
	goto e
f:
	i = x
	goto g
b:
	return 0
h:
	z = Fn23087(m, e, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = z
	goto i
j:
	n = F
	goto k
l:
	q = G
	goto m
n:
	t = H
	goto o
}
func Fn24658(m *base.Module, l0 int32, l1 int32) {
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
	d = Fn25528(m, b+24, l0+284)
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
	h = 8621774
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	t = Fn27955(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	c = b - -64
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e == 0 {
		goto c
	}
	u = Fn27955(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
d:
	T = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	Fn25548(m, d, b+16, b+8, b+60)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = Fn24581(m, d, b+60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 0 < y {
		goto e
	}
	Fn22998(m, l0, l1)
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
	R = Fn25523(m, d)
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
	D = Fn24590(m, i)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn24872(m, D)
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
func Fn24663(m *base.Module, l0 int32) int32 {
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
	p = Fn27948(m, b, 8633157)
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
	h = Fn27948(m, b, 8606890)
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
	g = Fn27948(m, b, 8400885)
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
func Fn25003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int64 {
	a := m.M
	var o, p, q, r, s, b, t, u, v, w, e, f, x, y, z, A int32
	var B int32
	var g, i, j, k, l, n, c, d, h int64
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < o {
		h = 9223372036854775807
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	q = Fn24197(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	b = Fn24198(m, s, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	v = Fn24197(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if b == -1 {
		goto h
	}
	g = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	switch e {
	case 0:
		j = g
		k = g
		goto i
	case 1:
		i = g
		goto j
	default:
	}
	i = base.I64_extend_i32_u(b << 16 & 16711680)
j:
	j = base.I64_extend_i32_u(int32(uint32(b)>>8)&255) << 32
	k = i
i:
	f = int32(uint32(b) >> 16)
	l = base.I64_extend_i32_u(f)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+280)))
	if x == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+284))
	if uint32(b) < uint32(y) {
		goto k
	}
c:
	if f != 0 {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+281)))
	if z == 0 {
		goto d
	}
	c = 0
e:
	if c == 0 {
		goto g
	}
	d = c
f:
	if l1 != 0 {
		goto l
	}
m:
	if l2 == 0 {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	h = d
b:
	return h
a:
	return 0
h:
	d = 9223372036854775807
	goto f
d:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(B)
	if 2 < e {
		goto n
	}
	n = 0
o:
	c = j | (l<<48 | n) | k
	goto e
k:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+281)) = uint8(A)
	if 2 < e {
		d = l
		goto f
	}
	c = 0
	goto e
n:
	n = 65535
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	goto m
}
func Fn25780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn26919(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	ad = Fn26918(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26921(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = base.I32_wrap_i64(ad)
	j = Fn26918(m, l1)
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
	G = Fn26915(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26921(m, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = Fn26918(m, l1)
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
	R = Fn27028(m, l4, i, l6)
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
	Fn27024(m, l4, c<<1+h)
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
	Fn27024(m, l4, c+s)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn26919(m, l1, base.I64_extend32_s(e))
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
func Fn26187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = *(*int32)(unsafe.Add(a, _consts[162]))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if ag != 0 {
		goto v
	}
	O = l0
w:
	ar = *(*int32)(unsafe.Add(a, _consts[163]))
	aZ = *(*int32)(unsafe.Add(a, _consts[164]))
	a0 = *(*int32)(unsafe.Add(a, _consts[165]))
	a1 = *(*int32)(unsafe.Add(a, _consts[166]))
	u = int32(uint32(ar) >> 1)
	as = ar
	at = 0
x:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(a0+u<<1))))
	if ag == 0 {
		goto y
	}
	ba = Fn27948(m, O, a1+au<<1)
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
	bb = *(*int32)(unsafe.Add(a, _consts[167]))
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
	aT = Fn27955(m, l0)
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k&255)+uint32(_consts[168]))))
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[168]))))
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
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(H)+uint32(_consts[168]))))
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
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[168]))))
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
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[168]))))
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
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[168]))))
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
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y&255)+uint32(_consts[168]))))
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
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[168]))))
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
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[168]))))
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
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(A&255)+uint32(_consts[168]))))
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
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[168]))))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[168]))))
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
func Fn26333(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = 24297632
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
	x = Fn26805(m, 8581621, 24297552, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	f = Fn26792(m, x, 24297648, x, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < S {
		l = 24297632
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
	p = Fn26792(m, f, b+12, D, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if X <= 0 {
		goto s
	}
	E = Fn26792(m, f, 24297661, 0, l1)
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
		e = 24297632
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
	L = 24297632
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
	e = 24297632
c:
	if d == 0 {
		l = e
		goto d
	}
	Fn26767(m, d)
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
	Fn26767(m, f)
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
	T = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[169])))
	if int32(uint32(T)>>(uint(g)%32))&1 != 0 {
		y = g
		goto k
	}
	goto j
m:
	U = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[169])))
	if int32(uint32(U)>>(uint(j)%32))&1 != 0 {
		A = j
		goto o
	}
	goto n
p:
	V = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[169])))
	if int32(uint32(V)>>(uint(k)%32))&1 != 0 {
		B = k
		goto r
	}
	goto q
s:
	c = p
	goto v
t:
	Fn26767(m, p)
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
	q = 24325656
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
	v = 24297632
	goto B
}
func Fn26388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, z, q, h, r, i, f, c, j, k, l, g, A int32
	var s, B, C, D, n, d, e, t, E, o, u, p, v, F int32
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
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = y & 2147483647
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = base.I32_rem_s(h^67108864, r)
	f = i
	c = -1
	j = r
	k = 0
d:
	l = q + f*12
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
	u = base.I32_rem_s(f+o, e)
	if u != i {
		f = u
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
	v = q + p*12
k:
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	m.G0 = b + 32
	return int32(uint32(F^-1) >> 31)
a:
	return 0
j:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, b+12, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		v = l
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
	t = 1
	E = base.I32_rem_s(h, e-t)
	o = E + t
	goto i
}
func Fn26389(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26447(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, v, b, w, x, f, y, l, g, c, z, h, A, n, o, d int32
	var B, p, i, q, r, j, C, s, t, u, D, e, E, F, G int32
	var H int64
	k = 0
	v = m.G0
	b = v - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	if l0 == k {
		goto e
	}
	f = l0
f:
	y = Fn27955(m, f)
	a = m.M
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 29
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(l)
	g = b + 80
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(g))) = 23948564
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	c = 0
	Fn26430(m, b+8, g, c, c, c, c, b+76)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	h = 9355702
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 < A {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = 9004313
	d = 24298260
g:
	B = Fn27948(m, n, o)
	a = m.M
	if B == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	i = d + 4
	if p != 0 {
		o = p
		d = i
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if q == 0 {
		e = h
		goto a
	}
	r = q
	j = i
i:
	C = Fn27948(m, n, r)
	a = m.M
	if C == 0 {
		u = j
		goto c
	}
	s = j + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		r = t
		j = s
		goto i
	}
	e = h
a:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if E != 0 {
		goto j
	}
d:
	m.G0 = b + 96
	return e
e:
	w = Fn25518(m)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = w
		goto f
	}
b:
	return 0
c:
	D = *(*int32)(unsafe.Add(a, uint32((u-24298256)<<14>>16<<2)+uint32(_consts[170])))
	e = D
	goto a
h:
	u = d - 4
	goto c
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn25407(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn26731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, d, p, q, r, e, f, g, h, s, i, j, t, k, l int32
	var u, v, b, w, c int32
	if 55296 <= uint32(l1) {
		goto c
	}
	e = 1
	f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[171]))))
	g = 31
	h = l1 & g
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3+h<<(uint(e)%32))+uint32(_consts[171]))))
	if s&g == 12 {
		c = e
		goto a
	}
	b = f<<2 + h
b:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[171]))))
	c = int32(base.Ui32(int32(-323586)) >> (uint(w) % 32))
a:
	return c & 1
d:
	if uint32(l1) < 56320 {
		goto e
	}
	i = 0
f:
	j = int32(uint32(l1)>>4)&268435454 + i
	t = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[171]))))
	k = 31
	l = l1 & k
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<3+l<<1)+uint32(_consts[171]))))
	if u&k == 12 {
		c = 1
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[171]))))
	b = v<<2 + l
	goto b
c:
	if uint32(l1) < 65536 {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto g
	}
	d = 4756
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[171]))))
	if p&31 == 12 {
		c = 1
		goto a
	}
	if 1114111 < uint32(l1) {
		b = 4756
		goto b
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[172]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+q<<1)+uint32(_consts[171]))))
	b = l1&31 + r<<2
	goto b
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[172]))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+n<<1)+uint32(_consts[171]))))
	d = l1&31 + o<<2
	goto h
e:
	i = 640
	goto f
}
func Fn26866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, k, l, v, c, n, o, h, p, d, q, e, r, s, i int32
	var t, f, u, b int32
	g = l1
	if g < 0 {
		goto c
	}
	if g != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	if 0 <= v {
		e = l
		goto b
	}
	c = l
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c <= n {
		goto f
	}
	o = 1
	h = c - o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(p+h<<(uint(o)%32)))))
	if h <= n {
		b = d
		goto a
	}
	if d&64512 != 56320 {
		b = d
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p+c<<1-4))))
	if q&64512 != 55296 {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c - 2
	return d + q<<10 - 56613888
a:
	return b
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r <= e {
		goto g
	}
	s = 1
	i = e + s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(t+e<<(uint(s)%32)))))
	if f&64512 != 55296 {
		b = f
		goto a
	}
	if r == i {
		b = f
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t+i<<1))))
	if u&64512 != 56320 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 2
	b = f<<10 + u - 56613888
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	c = j
	goto e
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(g)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	e = k
	goto b
f:
	return -1
g:
	return -1
}
func Fn26947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, g, h, i, o, j, p, q, r int64
	var b, z, A, B, C, D, s, t, c, E, d, e, f, F, u, G int32
	var v, H, w, I, x, k, l, J, y, K, L int32
	n = 0
	b = Fn26933(m, l0, l1, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < A {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	g = m.T0[C].(func(*base.Module, int32) int64)(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	t = base.I32_wrap_i64(g)
	c = Fn25405(m, t<<1+2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	h = base.I64_extend32_s(g)
	if h <= 0 {
		goto c
	}
	i = g & 3
	if 4 <= uint64(h) {
		goto e
	}
	p = n
f:
	x = base.I32_wrap_i64(p) << 1
	k = x + c
	l = s + x
	q = i
g:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(J)
	y = 2
	r = q - 1
	if r != 0 {
		k = k + y
		l = l + y
		q = r
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(c+t<<1))) = uint16(K)
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L | 32
b:
	return b
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return b
e:
	d = 0
	o = n
h:
	e = c + d
	f = d + s
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	u = 2
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f+u))))
	*(*uint16)(unsafe.Add(a, uint32(e+u))) = uint16(G)
	v = 4
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+v))))
	*(*uint16)(unsafe.Add(a, uint32(e+v))) = uint16(H)
	w = 6
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f+w))))
	*(*uint16)(unsafe.Add(a, uint32(e+w))) = uint16(I)
	j = o + 4
	if h-i != j {
		d = d + 8
		o = j
		goto h
	}
	if i == 0 {
		goto c
	}
	p = j
	goto f
}
func Fn27084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, t, d, u, v, w, x, y, g, j, k, z, A, b, B, l int32
	var n, C, D, E, o, F, G, e, H, I, J, K, p, L, N, q int32
	var O, r, P, h, i, Q, R, S, s, T, c int32
	f = 0
	t = m.G0
	d = t - 16
	m.G0 = d
	u = Fn27085(m, l0, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		c = f
		goto b
	}
	if l1 == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	if x != 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if g == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = A
	b = g
h:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	B = 81
	l = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	n = l + 5
	C = Fn27147(m, n, l0)
	a = m.M
	if C != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	*(*uint8)(unsafe.Add(a, uint32(D+E))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+664)) = l + 1
	o = 0
j:
	if o < 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	G = Fn27955(m, l1)
	a = m.M
	e = G + 1
	H = Fn27147(m, F+e, l0)
	a = m.M
	if H != 0 {
		goto k
	}
	if e != 0 {
		goto l
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	*(*int32)(unsafe.Add(a, uint32(l0)+668)) = K + e
	p = 0
n:
	if p < 0 {
		goto c
	}
	L = Fn27157(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if 0 <= L {
		goto o
	}
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = b
	c = 0
b:
	m.G0 = d + 16
	return c
a:
	return 0
e:
	Fn27161(m, l0, 8598704, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = f
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 8399496
	Fn27161(m, l0, 8853451, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = f
	goto b
g:
	j = Fn27977(m, 12)
	a = m.M
	if j != 0 {
		b = j
		goto h
	}
	k = 0
	Fn27161(m, l0, 8397341, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = k
	goto b
o:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	P = Fn27955(m, l1)
	a = m.M
	h = P + 1
	i = Fn27977(m, h)
	a = m.M
	if i == r {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryCopy(m, i, l1, h)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	Q = Fn27162(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if 0 <= Q {
		goto s
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 0 {
		goto t
	}
u:
	T = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	goto r
i:
	o = -1
	goto j
k:
	p = -1
	goto n
l:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+652))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+668))
	base.MemoryCopy(m, I+J, l1, e)
	goto m
p:
	Fn27978(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto q
s:
	Fn27086(m, l0, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	c = 1
	goto b
t:
	Fn27978(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto u
}
func Fn27217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, j, c, f, o, d, i, p, q, r, s, e, b, g, k, l int32
	var t, u, v, n, w int32
	if 0 < l1 {
		goto b
	}
	l = l2
c:
	return l - l2
a:
	if l3 != 0 {
		goto d
	}
e:
	return -1
f:
	if l3 < b-l2+4 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>18))+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>12)&63)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(u)
	if g == 0 {
		goto g
	}
	n = 61
h:
	w = 61
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(n)
	return b + 4 - l2
b:
	h = l0
	j = 0
	c = l2
	f = 2
i:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	d = int32(int64(o<<(uint(f<<3)%32)) | int64(j))
	if 0 < f {
		goto j
	}
	if l3 < c+(4-l2) {
		goto a
	}
	i = 63
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d&i)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(p)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>18))+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>6)&i)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(r)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>12)&i)+uint32(_consts[173]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
	e = 0
	b = c + 4
	g = 2
k:
	k = h + 1
	if uint32(k) < uint32(l0+l1) {
		h = k
		j = e
		c = b
		f = g
		goto i
	}
	if g != 2 {
		goto f
	}
	l = b
	goto c
j:
	e = d
	b = c
	g = f - 1
	goto k
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e)>>6)&63)+uint32(_consts[173]))))
	n = v
	goto h
d:
	base.MemoryFill(m, l2, int32(0), l3)
	goto e
}
func Fn27862(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(b, _consts[117]))
	if f != 0 {
		goto f
	}
	g = 25709480
	*(*int32)(unsafe.Add(b, _consts[117])) = g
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
	*(*int32)(unsafe.Add(b, _consts[14])) = 25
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
	*(*int32)(unsafe.Add(b, _consts[14])) = 25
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
