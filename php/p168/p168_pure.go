//go:build !arm64 && !amd64

package p168

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p167"
	"math"
	"unsafe"
)

func Fn131(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, A, b, B, n, C, c, D, E, o, F, G, d, H, I, p int32
	var J, K, e, L, q, r, N, O, f, g, s, t, u, v, P, Q int32
	var h, w, x, i, j int32
	var k, y, z, R, S, T int64
	l = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 3 {
		goto h
	}
	c = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 4 {
		goto i
	}
	o = 1
	F = Fn9548(m, c, b+12, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		f = c
		g = o
		goto b
	}
j:
	d = l0 - -64
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if H == 4 {
		goto k
	}
	p = 2
	J = Fn9548(m, d, b+8, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		f = d
		g = p
		goto b
	}
l:
	e = l0 + 80
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if L == 4 {
		goto m
	}
	r = 3
	N = Fn9548(m, e, b+4, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto n
	}
	f = e
	g = r
b:
	s = f
	t = g
	u = 9
o:
	v = 0
	Fn9525(m, u, t, v, v, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
d:
	if 4294934529 <= uint32(h-32768) {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = Q
	goto d
h:
	n = 3
	Fn9524(m, n, n)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		s = l
		t = l
		u = 1
		goto o
	}
a:
	return
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	goto l
m:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	h = q
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
p:
	k = base.I64_extend_i32_u(h)
	y = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	z = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	w = 0
	if uint64(y-13) < 18446744073709551604 {
		j = w
		goto e
	}
	if z <= 0 {
		j = w
		goto e
	}
	if k&3 == 0 {
		goto s
	}
f:
	i = 9365664
g:
	T = int64(*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(y)<<2))))
	j = base.B2i32(z <= T)
e:
	if j != 0 {
		goto r
	}
	goto q
s:
	x = 9365600
	R = base.I64_rem_s(k, int64(100))
	if R != 0 {
		i = x
		goto g
	}
	S = base.I64_rem_s(k, int64(400))
	if S == 0 {
		i = x
		goto g
	}
	goto f
	goto f
}
func Fn148(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, Q, c, o, R, p, S, f, T, q, U, V, r, s, t, u int32
	var W, v, X, w, Y, Z, aa, e, g, ab, b, ac, h, x, y, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am int32
	var i, j, z, A, B, C, D, k, E, F, G, d, an, ao, H, ap int64
	var l, aq, ar, I, J, K, L, N, O, P, as int64
	var at float64
	n = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	o = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != o {
		goto e
	}
	f = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T&254 == 4 {
		goto f
	}
	q = 1
	U = Fn9552(m, f, c+28, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	r = f
	s = 9
	t = q
	u = 22
g:
	Fn9525(m, s, t, 0, u, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	if v != 0 {
		goto h
	}
	w = X
i:
	Y = Fn9569(m, c+8, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aa - 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 4 {
		goto j
	}
	at = *(*float64)(unsafe.Add(a, uint32(g)))
	aj = Fn139(m, e, at)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	Fn11796(m, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		r = n
		s = o
		t = n
		u = 0
		goto g
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	goto c
h:
	w = v
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto b
j:
	i = int64(*(*int32)(unsafe.Add(a, uint32(g))))
	b = Fn319(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	j = 86400
	z = base.I64_div_s(i, j)
	A = i - z*j
	B = A >> 63
	C = B&j + A
	x = base.I32_wrap_i64(C)
	y = 60
	ad = base.I32_rem_u_s(x, y)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ad)
	ae = base.I32_div_u_s(x, int32(3600))
	D = base.I64_extend_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	af = base.I32_div_s(base.I32_wrap_i64(D*4294963696+C), y)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(af)
	k = z + B
	E = k + 719468
	if k < -719468 {
		goto k
	}
	F = E
l:
	G = base.I64_div_s(F, int64(146097))
	d = G*-146097 + E
	an = base.I64_div_u_s(d, int64(36524))
	ao = base.I64_div_u_s(d, int64(146096))
	H = 1460
	ap = base.I64_div_u_s(d, H)
	l = d + an - (ao + ap)
	aq = base.I64_div_u_s(l, H)
	ar = base.I64_div_u_s(l, int64(36500))
	I = base.I64_div_u_s(l, int64(365))
	J = d - aq + ar + I*-365
	K = J*5 + 2
	if uint64(K) < 1530 {
		goto m
	}
	L = -9
n:
	N = 153
	O = base.I64_div_u_s(K, N)
	P = L + O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	as = base.I64_div_u_s(O*N+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J - as + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(base.B2i32(P < 3)) + (I + G*400)
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn338(m, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ai)+48)) = 0
	goto d
k:
	F = k + 573372
	goto l
m:
	L = 3
	goto n
}
func Fn151(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, Q, c, o, R, p, S, f, T, q, U, V, r, s, t, u int32
	var W, v, X, w, Y, Z, aa, e, g, ab, b, ac, h, x, y, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am int32
	var i, j, z, A, B, C, D, k, E, F, G, d, an, ao, H, ap int64
	var l, aq, ar, I, J, K, L, N, O, P, as int64
	var at float64
	n = 0
	Q = m.G0
	c = Q - 32
	m.G0 = c
	o = 1
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if R != o {
		goto e
	}
	f = l0 + 48
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if T&254 == 4 {
		goto f
	}
	q = 1
	U = Fn9552(m, f, c+28, q)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if U != 0 {
		goto c
	}
	r = f
	s = 9
	t = q
	u = 22
g:
	Fn9525(m, s, t, 0, u, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	if v != 0 {
		goto h
	}
	w = X
i:
	Y = Fn9569(m, c+8, w)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y != 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = aa - 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ab == 4 {
		goto j
	}
	at = *(*float64)(unsafe.Add(a, uint32(g)))
	aj = Fn139(m, e, at)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	Fn11796(m, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		r = n
		s = o
		t = n
		u = 0
		goto g
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	goto c
h:
	w = v
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = am
	goto b
j:
	i = int64(*(*int32)(unsafe.Add(a, uint32(g))))
	b = Fn319(m)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	j = 86400
	z = base.I64_div_s(i, j)
	A = i - z*j
	B = A >> 63
	C = B&j + A
	x = base.I32_wrap_i64(C)
	y = 60
	ad = base.I32_rem_u_s(x, y)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(ad)
	ae = base.I32_div_u_s(x, int32(3600))
	D = base.I64_extend_i32_u(ae)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	af = base.I32_div_s(base.I32_wrap_i64(D*4294963696+C), y)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_s(af)
	k = z + B
	E = k + 719468
	if k < -719468 {
		goto k
	}
	F = E
l:
	G = base.I64_div_s(F, int64(146097))
	d = G*-146097 + E
	an = base.I64_div_u_s(d, int64(36524))
	ao = base.I64_div_u_s(d, int64(146096))
	H = 1460
	ap = base.I64_div_u_s(d, H)
	l = d + an - (ao + ap)
	aq = base.I64_div_u_s(l, H)
	ar = base.I64_div_u_s(l, int64(36500))
	I = base.I64_div_u_s(l, int64(365))
	J = d - aq + ar + I*-365
	K = J*5 + 2
	if uint64(K) < 1530 {
		goto m
	}
	L = -9
n:
	N = 153
	O = base.I64_div_u_s(K, N)
	P = L + O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	as = base.I64_div_u_s(O*N+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J - as + 1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(base.B2i32(P < 3)) + (I + G*400)
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn338(m, ag, 0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(ai)+48)) = 0
	goto d
k:
	F = k + 573372
	goto l
m:
	L = 3
	goto n
}
func Fn174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, p, z, c, A, d, b, B, C, e, D, q, E, i, j, r int32
	var s, t, f, u, g, v, F, k, G, H, I, J, l, K, n, o int32
	var L, N, h, O, P, Q, w, R, S, T, U, V, x, W, X int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 1 {
		goto e
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 8 {
		goto f
	}
	k = b
g:
	if k == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9525(m, 3, 1, H+16, 0, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		return
	}
a:
	return
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = Fn83(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = l - 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h-8))))
	if O == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(h-16)))
	R = *(*int32)(unsafe.Add(a, uint32(h-12)))
	if R == 2 {
		goto k
	}
	U = Fn352(m, o, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	x = U
l:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn320(m, W)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return
f:
	if b == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if e == b {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto m
	}
	t = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(f == b)
	if f == b {
		g = u
		goto c
	}
	if f != 0 {
		t = f
		goto n
	}
	g = u
c:
	v = g
o:
	if v != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	k = F
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = E
	j = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto q
	}
	g = s
	goto c
p:
	v = 0
	goto o
h:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
i:
	L = *(*int32)(unsafe.Add(a, uint32(l)+16))
	Fn146(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
j:
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn146(m, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto d
k:
	S = Fn353(m, o, w)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	x = S
	goto l
}
func Fn426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, e, i, j, k, f, l, n, o, p, b, q, r, s, t, u int32
	var v, w, x, y, z, A, B, c, C, D, d, E, g, F, G, H int32
	var I, J, K int32
	_, _, _, _, _ = o, s, x, A, G
	h = m.G0
	e = h - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = k - 8
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == 0 {
		goto d
	}
	b = Fn14229(m, 23329356)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	v = Fn13609(m, b, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto f
	}
	c = Fn14237(m, b, 3, 0, e+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = Fn9485(m, c&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto g
	}
h:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(F)
	G = Fn14230(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn11253(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	Fn9576(m, l1, 8698426, 3, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
c:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto b
	}
a:
	return
d:
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = Fn9980(m, n, 8891476, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = Fn9980(m, r, 8665336, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	x = Fn14230(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = Fn9980(m, z, 8665336, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, g, D, c)
	goto h
}
func Fn574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, g, h, r, s, t, u, l, c, d, v, w, x, y int32
	var n, z, A, B, C, D, e, o, E, f, F, G, i, H, I, j int32
	var J, K, k, L, N int32
	_ = w
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	g = Fn15808(m, l0+24, q)
	a = m.M
	if g == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+800))
	*(*int32)(unsafe.Add(a, uint32(l1)+800)) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 265
	t = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = m.G0
	l = 16
	c = u - l
	m.G0 = c
	d = b + l
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = Fn9569(m, d, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(y-8))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	n = c + 12
	if n != 0 {
		goto d
	}
e:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9652(m, A, B, 8893217, 2, l1+588, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	m.G0 = c + 16
	e = *(*int32)(unsafe.Add(a, uint32(h)+96))
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o)+6)))
	if E&4 == 0 {
		j = o
		goto c
	}
	f = Fn9469(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, f, G, int32(156))
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if H&64 != 0 {
		j = f
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I + 1
	j = f
c:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = 0
	Fn10032(m, j, J, K, k, 2, b, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn11796(m, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return 0
a:
	return 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	*(*int32)(unsafe.Add(a, uint32(n))) = z
	goto e
}
func Fn704(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, c, o, p, q, d, r, f, s, t, u, v, w, x, e int32
	var g, y, h, i, j, z, k, A, l, B, C, D, E, F, G, H int32
	var I int32
	_ = w
	n = m.G0
	b = n - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 24
	p = Fn9560(m, o, 9051863, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	d = c - 72
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if r == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = Fn9569(m, l1, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(e-12))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
	h = 16
	i = e - h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = c - 68
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = Fn19912(m, z, k+h, A, i, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		goto e
	}
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(e-8))) = uint8(H)
	Fn11514(m, c-32, b+28)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	f = 0
	Fn11869(m, f, 8915167, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = Fn19928(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn692(m, d, l, 8570040, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn1036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, l, n, g, o, h, p, d, q, r, e, s, t, f, u int32
	var v, i, w, x, j, y, z, A, B, k, C, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c != 0 {
		goto e
	}
f:
	if b != 0 {
		goto g
	}
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+456)))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(o)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if p&4 == 0 {
		f = h
		goto c
	}
	d = Fn9469(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, d, r, int32(156))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if s&64 != 0 {
		f = d
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	f = d
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 0
	Fn10032(m, f, u, v, l2, l3, l4, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	j = x - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	if b == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D&-1008 != 0 {
		goto d
	}
	Fn11207(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(g)
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	goto f
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	goto h
a:
	return
i:
	Fn11591(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	Fn11591(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(g)
	return
}
func Fn1054(m *base.Module, l0 int32) {
	a := m.M
	var x, e, l, y, f, n, o, g, h, p, q, z, A, r, i, s int32
	var j, t, k, B, C, D, d, E, b, F, u, G, H, I, J, c int32
	var K, v, L, N, O, P int32
	var w int64
	x = m.G0
	e = x - 16
	m.G0 = e
	l = l0 - 56
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if y == 0 {
		goto d
	}
	f = l0 - 52
	n = e + 12
	if n != 0 {
		goto e
	}
	o = f + 24
f:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	if g != 0 {
		goto g
	}
	h = 0
h:
	if h != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn21632(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11516(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = l0 - 24
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	if b == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	u = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H&-1008 != 0 {
		goto c
	}
	Fn11207(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	Fn9622(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	if c == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	v = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	w = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(d))) = w
d:
	Fn11595(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	m.G0 = e + 16
	return
e:
	o = n
	goto f
g:
	h = g + 8
	goto h
i:
	p = h
m:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	if z&2 == 0 {
		goto n
	}
o:
	r = e + 12
	if r != 0 {
		goto p
	}
	i = f + 24
q:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s == 0 {
		goto r
	}
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto s
	}
	t = 0
t:
	k = t
u:
	if k != 0 {
		p = k
		goto m
	}
	goto j
n:
	Fn981(m, q-504, 0)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		goto o
	}
a:
	return
p:
	i = r
	goto q
r:
	k = 0
	goto u
s:
	t = j + 8
	goto t
k:
	Fn11591(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
l:
	Fn11591(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, d, e, s, t, u, v, w, x int32
	var y, z, c, A, f, B, C, D, E, F, g, G, h, H, I, J int32
	var i, K, j, L int32
	_ = x
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	n = Fn9560(m, l, 9066092, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if q < 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = d - 16
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[7]))
	x = Fn9569(m, l1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn9462(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn11252(m, c, f, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	D = *(*int32)(unsafe.Add(a, uint32(d-12)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+25)))
	Fn1578(m, c, C+16, base.B2i32(E<<8 == 256))
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = z - 16
	G = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if G == 0 {
		goto e
	}
	i = 0
	Fn1444(m, e, g, i, i, i, 9906464)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+42)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
b:
	m.G0 = b + 32
	return
a:
	return
c:
	Fn9533(m, 1, 8750366, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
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
e:
	h = 0
	Fn1444(m, e, g, h, h, h, 9906608)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn11312(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9482(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, d, g, v, w, x, y, z, c, A, B, h int32
	var i, j, C, D, e, k, E, l, F, G, n, o, p, H, f, q int32
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 39
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	t = Fn9560(m, s, 8990640, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d-16)))
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = Fn12483(m, y, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(d-12)))
	if h != 0 {
		goto g
	}
h:
	j = 9908232
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	Fn1201(m, 8, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	Fn11869(m, 0, 9034556, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(d-12)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+40))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if E == 1 {
		goto k
	}
	if k != 2 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Fn12556(m, F, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
c:
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p = 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if H == p {
		goto m
	}
	f = 3
n:
	if uint32(f) < uint32(o) {
		goto o
	}
	q = f
p:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	goto b
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if B != 16 {
		goto j
	}
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i != 0 {
		j = i
		goto i
	}
	goto h
k:
	l = 2
	if k != l {
		n = l
		goto l
	}
	goto c
m:
	f = p
	goto n
o:
	q = o
	goto p
}
func Fn1363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, h, i, o, b, p, f, j, q, r, s, g, t, d, e int32
	var u, k, v, w, x, c, y int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto e
	}
	h = 0
	if l0 == h {
		b = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		b = h
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	b = o
d:
	if b == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(f) <= 18 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	c = 0
a:
	y = m.G0
	m.G0 = y + 32
	return c
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1201(m, 11, 1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -1
		goto a
	}
b:
	return 0
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn12456(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	c = 0
	goto a
c:
	Fn1557(m, b, l1, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = 0
	goto a
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j)+24)))
	if q != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	c = 0
	goto a
g:
	if int32(1)<<(uint(f)%32)&412 != 0 {
		goto c
	}
	if f == 1 {
		goto k
	}
	if f == 18 {
		goto i
	}
	goto h
j:
	d = Fn27955(m, g)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	k = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[w].(func(*base.Module, int32))(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = 0
	goto a
l:
	base.MemoryCopy(m, k, g, d)
	goto m
}
func Fn1544(m *base.Module, l0 int32) {
	a := m.M
	var q, r, e, s, t, f, u, g, b, v, h, c, w, i, j, x int32
	var y, z, A, k, B, l, C, D, E, F, n, d, G, o, p, H int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto g
	}
	e = m.G0
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(e) <= uint32(s) {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		goto b
	}
	b = g
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch v - 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		b = p
		goto d
	}
b:
	m.G0 = e
	H = m.G0
	m.G0 = H + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	if t != 0 {
		goto b
	}
	f = 0
	Fn11869(m, f, 9136863, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto b
	}
a:
	return
i:
	Fn1544(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if n == 0 {
		goto c
	}
	d = n
k:
	Fn1544(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if o != 0 {
		d = o
		goto k
	}
	goto c
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h == 0 {
		goto e
	}
	c = h
l:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 3 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if j != 0 {
		goto m
	}
n:
	Fn12449(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 0 {
		goto o
	}
p:
	if i != 0 {
		c = i
		goto l
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k != 0 {
		goto q
	}
r:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn12449(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto s
	}
f:
	if l == 0 {
		goto b
	}
	b = l
	goto d
m:
	Fn12476(m, b, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto n
o:
	Fn12410(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if B != 0 {
		goto c
	}
	goto r
s:
	Fn12410(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1584(m *base.Module, l0 int32) {
	a := m.M
	var o, t, b, u, v, g, w, x, y, z, A, c, h, i, j, p int32
	var B, q, d, C, r, D, E, F, e, G, H, I, k, J, K, s int32
	var f, L, N, O, P, l, n, Q, R, S, T, U, V int32
	o = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = Fn12483(m, v, 8513853, o)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == 0 {
		goto c
	}
	y = Fn398(m, g, b+14)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c == h {
		goto h
	}
	if c == 0 {
		goto i
	}
	if h == 0 {
		goto j
	}
	i = c
	j = h
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p != B {
		goto l
	}
	q = 1
	if p != 0 {
		i = i + q
		j = j + q
		goto k
	}
	d = 1
b:
	if d != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	r = C + 1
	if r != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn9438(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn11312(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn11252(m, l0, e, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	k = Fn12483(m, I, 8513853, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if k != 0 {
		goto o
	}
p:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	l = e
	n = s
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	if Q != 1 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[R].(func(*base.Module, int32))(m, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+14)))
	if T == 1 {
		goto q
	}
f:
	m.G0 = b + 16
	return
c:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(A)
	c = o
	goto g
a:
	return
h:
	d = 1
	goto b
i:
	d = 0
	goto b
j:
	d = 0
	goto b
l:
	d = 0
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = r
	goto n
r:
	f = Fn398(m, k, b+15)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if f == 0 {
		goto s
	}
	Fn1578(m, l0, f, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn9494(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	l = O
	n = f
	goto e
o:
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if K != 0 {
		goto r
	}
	goto p
s:
	l = e
	n = 0
	goto e
q:
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, i, k, c, q, l, n, e, r, s, o, t, u, j, v, w int32
	var f, g, x, d, y, z, p, A, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if k == 0 {
		e = i
		goto a
	}
	c = k
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch q - 1 {
	case 0:
		goto e
	case 1, 2:
		goto c
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	return c
a:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	o = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if o == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1122
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if j != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = w
	g = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn2963(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if g != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if z == 1 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	h = d
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	return h
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if n != 0 {
		c = n
		goto b
	}
	e = c
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if l != 0 {
		c = l
		goto b
	}
	goto c
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = u
		return i
	}
	return 0
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	h = j
	goto m
i:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	goto k
l:
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if p != 0 {
		f = p
		g = d
		goto h
	}
	goto d
	goto d
}
func Fn1833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, e, f, n, o, s, p, g, h, i, a, j, c, k, q, r int32
	var t, l int32
	d = l0 + 16
	e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	f = d + e
	if e != 0 {
		goto e
	}
	g = f
f:
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if h == 46 {
		goto g
	}
	i = l1 & 1048576
	if i == 0 {
		goto c
	}
	if base.B2i32(uint32(h-48) < 10)|base.B2i32(uint32(h|32-97) < 26) != 0 {
		goto c
	}
	return 0
e:
	n = f - 1
	o = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	s = base.B2i32(o == 46)
	if 253 < uint32(e-s) {
		goto h
	}
	if o == 46 {
		goto i
	}
	p = f
j:
	g = p
	goto f
h:
	return 0
i:
	p = n
	goto j
g:
	return 0
c:
	if uint32(g) <= uint32(d) {
		goto k
	}
	a = l0 + 17
	j = 1
l:
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a-1))))
	if c == 46 {
		goto m
	}
	if 63 < uint32(j&255) {
		goto n
	}
	if i == 0 {
		goto a
	}
	if c == 45 {
		goto o
	}
d:
	if base.B2i32(uint32(c-48) < 10)|base.B2i32(uint32(c|32-97) < 26) != 0 {
		goto a
	}
	return 0
k:
	return 1
p:
	return 1
b:
	if a != g {
		a = a + 1
		j = l
		goto l
	}
	goto p
m:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if k == 46 {
		goto q
	}
	q = 1
	if i == 0 {
		l = q
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint32(a-2))))
	if base.B2i32(uint32(r-48) < 10)|base.B2i32(uint32(r|32-97) < 26) == 0 {
		goto r
	}
	if base.B2i32(uint32(k-48) < 10)|base.B2i32(uint32(k|32-97) < 26) != 0 {
		l = q
		goto b
	}
	return 0
q:
	return 0
r:
	return 0
n:
	return 0
a:
	l = j + 1
	goto b
o:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, q, r, s, t, u, g, v, w, x, y, z, c, A, B, h int32
	var C, d, i, j, b, e, k, l, f, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	if l2 < p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if q < l2 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
	if l1 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if s < l1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if t != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x+l2<<2)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+l1))))
	c = z
d:
	if c == l3 {
		goto a
	}
	if l4 != 0 {
		goto e
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	h = 2
	C = *(*int32)(unsafe.Add(a, uint32(B+l2<<(uint(h)%32))))
	d = 255
	i = l3 & d
	j = (c&d - i) * l4
	b = 8
	e = 128
	k = int32(uint32(l3)>>(uint(b)%32)) & d
	l = (int32(uint32(c)>>(uint(b)%32))&d - k) * l4
	f = 16
	n = int32(uint32(l3)>>(uint(f)%32)) & d
	o = (int32(uint32(c)>>(uint(f)%32))&d - n) * l4
	*(*int32)(unsafe.Add(a, uint32(C+l1<<(uint(h)%32)))) = (j+j>>(uint(b)%32)+e)>>(uint(b)%32) + i + (l+k<<(uint(b)%32)+l>>(uint(b)%32)+e)&-256 + (int32(uint32(o+int32(uint32(o)>>(uint(b)%32))+e)>>(uint(b)%32))+n)<<(uint(f)%32)
a:
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	g = 2
	v = *(*int32)(unsafe.Add(a, uint32(u+l2<<(uint(g)%32))))
	w = *(*int32)(unsafe.Add(a, uint32(v+l1<<(uint(g)%32))))
	c = w
	goto d
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	if c == A {
		goto a
	}
	goto b
	goto b
}
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float32) int32 {
	a := m.M
	var B, b, e, f, g, h, i, j, c, C, d, D, k, E, F, l int32
	var G, H, n, I, J, o, p, q, r, s, t, u, v, w, x, y int32
	var z int32
	var A float32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if B != 0 {
		b = 255
		e = 24
		f = 127
		g = 8
		h = 16
		o = int32(uint32(l2)>>(uint(h)%32)) & b
		p = l2 & b
		q = l1 & b
		r = int32(uint32(l1)>>(uint(g)%32)) & b
		s = int32(uint32(l2)>>(uint(e)%32)) & f
		t = int32(uint32(l1)>>(uint(e)%32)) & f
		u = int32(uint32(l2)>>(uint(g)%32)) & b
		v = int32(uint32(l1)>>(uint(h)%32)) & b
	} else {
		i = l0 + 6200
		j = 2
		c = l2 << (uint(j) % 32)
		C = *(*int32)(unsafe.Add(a, uint32(i+c)))
		d = l1 << (uint(j) % 32)
		D = *(*int32)(unsafe.Add(a, uint32(i+d)))
		k = l0 + 2064
		E = *(*int32)(unsafe.Add(a, uint32(k+c)))
		F = *(*int32)(unsafe.Add(a, uint32(d+k)))
		l = l0 + 1040
		G = *(*int32)(unsafe.Add(a, uint32(l+c)))
		H = *(*int32)(unsafe.Add(a, uint32(d+l)))
		n = l0 + 16
		I = *(*int32)(unsafe.Add(a, uint32(n+c)))
		J = *(*int32)(unsafe.Add(a, uint32(n+d)))
		o = I
		p = E
		q = F
		r = H
		s = C
		t = D
		u = G
		v = J
	}
	A = base.F32_div(l3, float32(100))
	w = r - u
	x = v - o
	y = q - p
	z = (t - s) << 1
	return base.B2i32(w*w+x*x+y*y+z*z <= base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_mul(A, A), float32(260100))))
}
func Fn2736(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, v, w, d, i, x, j, e, k, y, l, b, z, A int32
	var f, B, n, c, C, o, D, E, g, F, p, G, H, I, h, q int32
	var J, K, r, L int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	Fn2371(m, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = d - 40
	Fn2371(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = d - 32
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto f
	}
	l = 0
	b = d - 36
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+80))
	f = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, l, l, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	if 1073741823 < uint32(f) {
		goto g
	}
	n = f << 2
h:
	c = Fn12113(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+80))
	g = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, c, f, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < p {
		goto i
	}
	H = Fn11256(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if 0 < g {
		goto j
	}
c:
	Fn27978(m, c)
	a = m.M
b:
	L = m.G0
	m.G0 = L + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	k = 0
	Fn11869(m, k, 8586021, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
g:
	n = -1
	goto h
i:
	Fn2377(m, i, p, 8538845)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Fn27978(m, c)
	a = m.M
	goto b
j:
	h = c
	q = g
k:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn9586(m, l1, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = q - 1
	if r != 0 {
		h = h + 4
		q = r
		goto k
	}
	goto c
	goto c
}
func Fn2840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, A, c, B, o, C, p, D, k, E, F, q, G, H, r, s int32
	var t, u, I, l, J, g, v, K, w, i, L, f, N, x, h, O int32
	var P, Q, R, S, d, j, y, b, T, U, V, W, X, Y, Z, aa int32
	var z, e, ab int32
	n = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	Fn2371(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != o {
		goto g
	}
	k = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 4 {
		goto h
	}
	q = 1
	G = Fn9548(m, k, c+12, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto e
	}
	r = k
	s = 9
	t = q
i:
	u = 0
	Fn9525(m, s, t, u, u, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	m.G0 = c + 16
	return
a:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn2371(m, l-16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l-8)))
	if g == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = l - 12
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L <= 0 {
		goto k
	}
l:
	j = 0
f:
	if j != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = y
	b = *(*int32)(unsafe.Add(a, uint32(i)))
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
	z = 9005711
w:
	e = z
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn8924(m, 0, 2, 8579862, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
g:
	p = 1
	Fn9524(m, p, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	s = o
	t = n
	goto i
h:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	goto e
j:
	v = 0
	Fn11869(m, v, 8604678, v)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
k:
	if g == 0 {
		goto x
	}
	f = 3
	N = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if N != 944111087 {
		d = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if x == 0 {
		j = g
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	if h == 0 {
		d = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if O != 944111087 {
		d = f
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if P != 2 {
		d = f
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+5)))
	if Q != 0 {
		d = f
		goto c
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h)+6)))
	if R != 0 {
		d = f
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h)+7)))
	if S == 0 {
		j = g
		goto f
	}
	d = f
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	goto l
x:
	d = 1
	goto c
m:
	if w&-1073807360 != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
z:
	goto n
y:
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto z
o:
	T = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[19])))
	e = T
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[20])))
	e = U
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[21])))
	e = V
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[22])))
	e = W
	goto b
s:
	X = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	e = X
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	e = Y
	goto b
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	e = Z
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	z = aa
	goto w
}
func Fn2851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, r, b, s, t, f, u, c, g, v, h, w, x, y, e, z int32
	var A, i, B, C, j, k, l, n, o, p, q, D, E, F, G, H int32
	var I, J, K, L int32
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	Fn2371(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto e
	}
	c = l0 + 48
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g != 6 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
b:
	e = l0 - -64
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if z == 4 {
		goto g
	}
	i = 2
	B = Fn9548(m, e, b+8, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	j = e
	k = i
	l = 0
h:
	n = l
	o = j
	p = k
	q = 9
i:
	Fn9525(m, q, p, 0, n, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	G = Fn2850(m, b+12, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = Fn26712(m, I, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = K
	goto d
e:
	f = 2
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 0
	o = d
	p = d
	q = 1
	goto i
f:
	if g == 4 {
		goto k
	}
	h = 1
	w = Fn9555(m, c, b+4, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto b
	}
	j = c
	k = h
	l = 28
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
}
func Fn2871(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, f, d, k, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn2847(m, l0, b+12)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = 0
	d = Fn26718(m, e, f, f, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	c = Fn9488(m, 2, d+1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn26718(m, e, c, d, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q <= 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[18])) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t <= 0 {
		goto c
	}
	Fn2372(m, 0, 8803580)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	l = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	v = Fn2365(m, c, o, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9438(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[18])) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if !(0 < z) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		goto b
	}
	Fn2372(m, 0, 9161501)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2897(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var n, c, o, p, q, f, a, g, h, r, i, s, t, u, d, v int32
	var e, j, k, l int32
	n = m.G0
	c = n - 16
	m.G0 = c
	Fn2371(m, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = Fn2847(m, l0, c+12)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto d
	}
	f = 0
	a = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if a <= 159 {
		goto e
	}
	if uint32(a) <= 55295 {
		goto f
	}
	if uint32(a) <= 65535 {
		goto g
	}
	if 1114111 < uint32(a) {
		d = 4756
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>10)&4194302)+uint32(_consts[28]))))
	u = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&126+t<<1)+uint32(_consts[29]))))
	d = a&31 + u<<2
a:
	v = int32(*(*uint16)(unsafe.Add(b, uint32(d<<1)+uint32(_consts[29]))))
	e = base.B2i32(v&31 == 16)
c:
	j = e
h:
	if j != 0 {
		goto i
	}
	k = 2
j:
	l = k
k:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = l
	m.G0 = c + 16
	return
b:
	return
d:
	l = 1
	goto k
e:
	if 159 < uint32(a) {
		e = f
		goto c
	}
	g = a - 32
	if uint32(g) < 95 {
		e = f
		goto c
	}
	h = 14
	j = base.B2i32(uint32(g) < 4294967273) | base.B2i32(uint32(a-h) < uint32(h))
	goto h
f:
	r = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454)+uint32(_consts[29]))))
	d = a&31 + r<<2
	goto a
g:
	if uint32(a) < 56320 {
		goto l
	}
	i = 0
m:
	s = int32(*(*uint16)(unsafe.Add(b, uint32(int32(uint32(a)>>4)&268435454+i)+uint32(_consts[29]))))
	d = a&31 + s<<2
	goto a
l:
	i = 640
	goto m
i:
	k = 3
	goto j
}
func Fn3074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, k, l, d, e, f, n, o, g, p, h, q, i, r, c, j int32
	var s, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if uint32(b) < uint32(k) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = l + b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch d - 2 {
	case 0, 21:
		goto d
	default:
	case 19:
		c = 22
		goto b
	case 20, 24:
		goto e
	case 22:
		goto f
	case 23:
		goto g
	case 25:
		f = 2145
		goto c
	}
a:
	return l1
b:
	j = Fn3011(m, l0, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	if j != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = t + 1
	goto a
d:
	c = 24
	goto b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if h == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = q - 4
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if r != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = h - 1
	return l1
j:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = o - 4
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 24 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = e - 1
	return l1
c:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+49)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = b
	return l0 + 48
f:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if e != 0 {
		goto j
	}
	f = 2148
	goto c
g:
	c = 26
	goto b
h:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = j
	return 0
}
func Fn3238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(344))
	d = p*12 + 20909788
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20909776
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20913932
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20913920
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(345))
	d = p*12 + 20918060
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20918048
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(407))
	d = p*12 + 20922220
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20922208
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(344))
	d = p*12 + 20927116
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20927104
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(413))
	d = p*12 + 20931260
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20931248
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(368))
	d = p*12 + 20936236
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20936224
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20940668
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20940656
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20944796
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20944784
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20948924
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20948912
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20953052
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20953040
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(344))
	d = p*12 + 20957180
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20957168
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(347))
	d = p*12 + 20961324
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20961312
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(486))
	d = p*12 + 20965500
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20965488
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(380))
	d = p*12 + 20971356
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20971344
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 20975932
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20975920
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(432))
	d = p*12 + 20980156
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20980144
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(362))
	d = p*12 + 20985356
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20985344
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(373))
	d = p*12 + 20989724
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20989712
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(354))
	d = p*12 + 20994220
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20994208
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(354))
	d = p*12 + 20998492
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 20998480
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(467))
	d = p*12 + 21002764
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21002752
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(343))
	d = p*12 + 21008380
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21008368
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(355))
	d = p*12 + 21012668
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21012656
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(405))
	d = p*12 + 21016940
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21016928
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(359))
	d = p*12 + 21021820
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21021808
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, e, n, o, p, d, q, i, j, r, f, k, s, t int32
	var u, g, v, w, x, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(h) < uint32(l2) {
		goto c
	}
d:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 15
c:
	b = h
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(c) <= 127 {
		goto f
	}
	p = base.I32_rem_u_s(c, int32(373))
	d = p*12 + 21026140
g:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q == c {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		d = i*12 + 21026128
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(r) < uint32(f+k) {
		goto a
	}
	if f != 0 {
		goto j
	}
k:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t + u
b:
	l = b + 4
	if uint32(l) < uint32(l2) {
		b = l
		goto e
	}
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*uint8)(unsafe.Add(a, uint32(o+e))) = uint8(c)
	goto b
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == v {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*uint8)(unsafe.Add(a, uint32(w+g))) = uint8(x)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	return 1
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+k, j, f)
	goto k
}
func Fn3355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, E, k, F, G, e, o, f, l, p, q, n, r, s, t int32
	var u, v, g, c, w, h, x, i, y, j, z, A, B, H, C, D int32
	_ = F
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	k = d - (b + E)
	F = Fn2990(m, l1, l2, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e == 0 {
		return 2
	}
	if uint32(b) < uint32(d) {
		o = (d - b) & 3
		if o == 0 {
			u = e
			v = b
		} else {
			f = e
			l = b
			p = o
			for {
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
				if q != 0 {
					*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(q)
					n = f + 1
				} else {
					n = f
				}
				r = 1
				s = l + r
				t = p - r
				if t != 0 {
					f = n
					l = s
					p = t
					continue
				}
				break
				break
			}
			u = n
			v = s
		}
		if uint32(b-d) <= 4294967292 {
			g = u
			c = v
			for {
				w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
				if w != 0 {
					*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
					h = g + 1
				} else {
					h = g
				}
				x = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
				if x != 0 {
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(x)
					i = h + 1
				} else {
					i = h
				}
				y = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
				if y != 0 {
					*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
					j = i + 1
				} else {
					j = i
				}
				z = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
				if z != 0 {
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(z)
					A = j + 1
				} else {
					A = j
				}
				B = c + 4
				if B != d {
					g = A
					c = B
					continue
				}
				break
				break
			}
		} else {
		}
		H = *(*int32)(unsafe.Add(a, uint32(l1)))
		C = H
	} else {
		C = e
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k
	return D
}
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var C, s, a, i, t, D, E, b, j, f, d, u, g, k, h, F int32
	var v, G, H, I, e, w, l, x, y, n, z, o, p, q, A, J int32
	var K, r, B int32
	if l3 != 0 {
		goto e
	}
	C = m.G0
	s = 4096
	a = C - s
	m.G0 = a
	i = l0 + l1<<2
	t = a + s
	if l1 == 0 {
		goto f
	}
	b = a
	j = l0
	f = a
	d = t
g:
	u = *(*int32)(unsafe.Add(c, uint32(j)))
	if uint32(u) <= 127 {
		goto h
	}
	o = b
	p = f
	q = d
i:
	A = j + 4
	if uint32(A) < uint32(i) {
		b = o
		j = A
		f = p
		d = q
		goto g
	}
	J = Fn3533(m, l0, i, p, o, q, a, l2)
	c = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = J
c:
	m.G0 = a + 4096
	B = r
j:
	return B
e:
	B = l3
	goto j
f:
	D = Fn3533(m, l0, i, a, a, t, a, l2)
	c = m.M
	E = m.ExcPending
	if E == 0 {
		r = D
		goto c
	}
a:
	return 0
h:
	if uint32(f) < uint32(d) {
		goto k
	}
	g = d - b
	k = g << 1
	if b == a {
		goto l
	}
	v = Fn3530(m, b, k)
	c = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 0 {
		e = v
		goto b
	}
	H = Fn3532(m, b)
	c = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	w = b
	l = H
	x = d
m:
	if l != 0 {
		y = w
		n = l
		z = x
		goto d
	}
n:
	r = 2
	goto c
d:
	*(*uint8)(unsafe.Add(c, uint32(n))) = uint8(u)
	o = y
	p = n + 1
	q = z
	goto i
k:
	y = b
	n = f
	z = d
	goto d
b:
	w = e
	l = e + g
	x = e + k
	goto m
l:
	h = Fn3529(m, k)
	c = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if h == 0 {
		goto n
	}
	if g == 0 {
		e = h
		goto b
	}
	base.MemoryCopy(m, h, b, g)
	e = h
	goto b
}
func Fn3962(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, g, e, s, c, t, u, v int32
	var h, w, d, x, y, z, A, B, C, D, E, i, j, F, G, H int32
	_ = D
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	if n == 8 {
		goto d
	}
	f = 0
e:
	p = Fn9561(m, l, f, 9067766, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	e = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if e == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(s) < 2 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	t = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	v = *(*int32)(unsafe.Add(a, uint32(c)+60))
	h = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+84))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn9571(m, b+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn3961(m, b+24, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn11302(m, C, d, b+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = d + 1
	if h != i {
		d = i
		goto h
	}
b:
	m.G0 = b + 48
	return
d:
	f = l0 + 16
	goto e
a:
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(g)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	Fn11869(m, 0, j, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	j = 8914978
	goto c
g:
	j = 8893983
	goto c
}
func Fn3964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, h, q, r, s, d, e, t, u, v, w, x int32
	var y, z, c, A, i, B, C, D, E, j, F, f, g, G, H, k int32
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if o == 8 {
		goto c
	}
	h = 0
d:
	q = Fn9561(m, n, h, 9067766, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(w) <= 1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+96))
	i = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		goto g
	}
	C = Fn11253(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	E = *(*int32)(unsafe.Add(a, uint32(c)+60))
	j = m.T0[E].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	f = i
	g = 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9580(m, l1, g, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = g + 1
	if j != k {
		f = f + 4
		g = k
		goto h
	}
b:
	m.G0 = b + 48
	return
c:
	h = l0 + 16
	goto d
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+16))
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
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4001(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, g, o, p, q, d, e, r, s, t, u, v int32
	var w, x, y, h, z, A, B, i, C, D, j int32
	var f int64
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if l == 8 {
		goto c
	}
	g = 0
d:
	o = Fn9561(m, k, g, 9067766, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) <= 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+84))
	f = m.T0[A].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if uint64(f) <= 2147483646 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	i = Fn11845(m, 0, 8429339, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11869(m, 0, 8914978, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(f)
	goto b
h:
	j = 6
	goto i
}
func Fn4004(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, g, o, p, q, d, e, r, s, t, u, v int32
	var w, x, y, h, z, A, B, i, C, D, j int32
	var f int64
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if l == 8 {
		goto c
	}
	g = 0
d:
	o = Fn9561(m, k, g, 9067766, c+-16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(u) <= 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+92))
	f = m.T0[A].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if uint64(f) <= 2147483646 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	i = Fn11845(m, 0, 8429339, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&64 != 0 {
		goto h
	}
	j = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b - -64
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11869(m, 0, 8914978, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(f)
	goto b
h:
	j = 6
	goto i
}
func Fn4009(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, b, k, l, n, f, o, p, q, c, d, r, s, t, u int32
	var v, w, x, y, g, z, A, B, h, C, D, E, F, G, i int32
	e = 0
	j = m.G0
	b = j - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	if l == 8 {
		goto c
	}
	f = e
d:
	o = Fn9561(m, k, f, 8719011, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if u == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+856))
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, h, C)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto h
	}
	i = 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
b:
	m.G0 = b + 80
	return
c:
	f = l0 + 16
	goto d
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn11869(m, 0, 8914978, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	Fn11869(m, 0, 8893983, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
h:
	i = 2
	goto i
}
func Fn4128(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	_, _, _ = h, l, q
	c = m.G0
	a = c - 160
	m.G0 = a
	Fn7596(m)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = 8928772
	*(*int32)(unsafe.Add(b, uint32(a)+112)) = 8447587
	Fn7598(m, 2, a+112)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+100)) = 9210321
	*(*int32)(unsafe.Add(b, uint32(a)+96)) = 8668824
	Fn7598(m, 2, a+96)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, _consts[33]))
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = g
	h = Fn9111(m, a+128, 32, 8961680, a+80)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 8533686
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 128
	Fn7598(m, 2, a - -64)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[34]))
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = k
	l = Fn9111(m, a+128, 32, 8961680, a+48)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 8533660
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 128
	Fn7598(m, 2, a+32)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[35]))
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = p
	q = Fn9111(m, a+128, 32, 8961680, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = 8533710
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 128
	Fn7598(m, 2, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn7599(m)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn9028(m, l0)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 160
		return
	}
a:
	return
}
func Fn4203(m *base.Module, l0 int32) {
	a := m.M
	var q, r, s, d, e, t, f, u, g, h, i, c, j, v, b, w int32
	var x, k, y, z, l, A, B, C, D, n, E, o, p, F int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if s&64 != 0 {
		goto e
	}
	h = l0
	i = l0 + 8
f:
	c = h
g:
	j = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if j&4194304 != 0 {
		goto h
	}
	if j&16777216 == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, _consts[36]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+264)))
	if x == 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = Fn4223(m, b, B+17)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[36]))
	E = *(*int32)(unsafe.Add(a, uint32(n)+288))
	*(*int32)(unsafe.Add(a, uint32(n)+288)) = C + E
k:
	o = b
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
a:
	p = c + 8
	if uint32(p) < uint32(i) {
		c = p
		goto g
	}
	F = m.G0
	m.G0 = F + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, _consts[36]))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	f = t << 3
	u = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(d)+288)) = f + u + 8
	g = e + 4
	h = g
	i = g + f
	goto f
h:
	Fn4203(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto a
	}
b:
	return
i:
	k = *(*int32)(unsafe.Add(a, _consts[37]))
	y = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if uint32(y) <= uint32(b) {
		goto m
	}
c:
	l = Fn4238(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if l != b {
		o = l
		goto l
	}
	goto j
m:
	z = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if uint32(b) < uint32(z) {
		goto k
	}
	goto c
	goto c
}
func Fn4297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, q, b, g, h, r, d, s, t, i, u, v, j, k, l, n int32
	var w, e, x, y, z, A, o, p, B, c, C, D, E, F, G int32
	f = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-4) <= 4294967292 {
		goto d
	}
	if g == 1 {
		goto b
	}
	d = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 4 {
		goto e
	}
	i = 2
	u = Fn9548(m, d, b+12, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto b
	}
	j = d
	k = i
	l = 9
f:
	n = 0
	Fn9525(m, l, k, n, n, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	m.G0 = b + 16
	return
b:
	e = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto h
	}
	z = Fn11633(m, e, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = z
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = Fn12046(m, b+8)
	a = m.M
	if p < 0 {
		goto j
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C != 0 {
		goto l
	}
	Fn11797(m, c+8)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	goto g
d:
	h = 1
	Fn9524(m, h, 3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = 0
		k = f
		l = h
		goto f
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	o = y
	goto i
j:
	B = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[39])) = B
	goto k
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn9634(m, c, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4371(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, r, b, h, i, s, d, t, u, j, v, w, k, l, n, o int32
	var x, c, p, y, z, A, B, e, C, D, f, q, E, F, G, H int32
	var I, J, K int32
	g = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto e
	}
	if h == 0 {
		goto b
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto f
	}
	j = 1
	v = Fn9548(m, d, b+12, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto b
	}
	k = 9
	l = d
	n = j
g:
	o = 0
	Fn9525(m, k, n, o, o, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = c - 24
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if y == 0 {
		goto h
	}
	e = c - 80
	C = int32(*(*uint16)(unsafe.Add(a, _consts[40])))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(C)
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	f = c - 88
	q = 0
	E = Fn4367(m, f, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4368(m, f, l1, J, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
e:
	i = 1
	Fn9524(m, 0, i)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		k = i
		l = 0
		n = g
		goto g
	}
a:
	return
f:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	goto b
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
	goto c
i:
	G = Fn27948(m, e, 9209722)
	a = m.M
	if G != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
j:
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	Fn4327(m, H, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, p, e, q, r, s, t, u, v, w, f, x, y, z int32
	var A, g, B, C, D, E, F, h, G, H, I, J, K, L, i, N int32
	var O, d, P, Q, R, S, T, j, U, V, W, X, Y, Z, k, c int32
	var aa int32
	var l int64
	_ = R
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = *(*int32)(unsafe.Add(a, uint32(e)+856))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, e, l1+16, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(f)+856))
	y = *(*int32)(unsafe.Add(a, uint32(x)+124))
	l = m.T0[y].(func(*base.Module, int32) int64)(m, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != -1 {
		goto f
	}
	Fn4423(m, l0, 0, 8978037, 269)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if Z != 0 {
		goto g
	}
	k = 0
h:
	c = k
b:
	aa = m.G0
	m.G0 = aa + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	Fn4423(m, l0, 0, 8978037, 264)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(g)+856))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto c
	}
i:
	c = base.I32_wrap_i64(l)
	goto b
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(h)+856))
	H = *(*int32)(unsafe.Add(a, uint32(G)+32))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(i)+856))
	O = *(*int32)(unsafe.Add(a, uint32(N)+28))
	d = m.T0[O].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if d != 0 {
		goto k
	}
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+856))
	V = *(*int32)(unsafe.Add(a, uint32(U)+36))
	W = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto c
	}
	goto i
j:
	Fn4423(m, l0, 0, 8978037, 277)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = -1
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+108))
	R = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, d, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto l
g:
	k = -1
	goto h
}
func Fn4444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, d, f, w, i, l, n, x, b, g, o, p, q, j, y int32
	var z, A, B, C, D, E, F, h, G, H, r, k, s, I, J, t int32
	var u, e int32
	c = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == c {
		e = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i <= l1 {
		e = c
		goto a
	}
	l = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if x != 0 {
		e = l
		goto a
	}
	if i <= 0 {
		e = l
		goto a
	}
	b = n
	g = c
	o = i
	p = c
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = q + g
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if z&16 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if G&64 == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	r = q
	k = o
f:
	s = r + g
	I = *(*int32)(unsafe.Add(a, uint32(s+76)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = I
	J = *(*int32)(unsafe.Add(a, uint32(s+40)))
	*(*int32)(unsafe.Add(a, uint32(b+4))) = J
	t = 1
	u = p + t
	if u < k {
		b = b + 12
		g = g + 96
		o = k
		p = u
		goto b
	}
	e = t
a:
	m.G0 = d + 16
	return e
c:
	A = *(*int32)(unsafe.Add(a, uint32(j+20)))
	B = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	C = Fn11845(m, 0, 8562329, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = C
		E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		F = *(*int32)(unsafe.Add(a, uint32(f)+8))
		r = F
		k = E
		goto f
	}
	return 0
d:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	goto e
}
func Fn4617(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, C, c, D, d, n, h, b, e, E, o, F, i, j, p, q int32
	var r, f, s, g, t, G, k, u, v, H, I, w, x, J, K, L int32
	var y, z, N, O, A, P, B, Q int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(l) {
		goto f
	}
	if l == 0 {
		goto c
	}
	d = l0 + 48
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if n == 8 {
		goto g
	}
	w = n
h:
	if w&255 == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	if x == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Fn9525(m, 4, 1, K+16, 0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
f:
	Fn9524(m, 0, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
j:
	B = 0
	Fn11869(m, B, 8479551, B)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
d:
	Fn27180(m, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
c:
	y = *(*int32)(unsafe.Add(a, _consts[43]))
	z = 0
	Fn8924(m, z, 8192, 8910371, z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if y == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(y-16)))
	A = O
	goto d
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, _consts[42]))
	if b == 0 {
		k = h
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto k
	}
	r = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto l
	}
	g = s
b:
	t = g
m:
	if t == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	k = G
e:
	u = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if u != 0 {
		A = u
		goto d
	}
	v = 0
	Fn11869(m, v, 8915501, v)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
n:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	w = I
	goto h
k:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = F
	j = o - 1
p:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto p
	}
	g = q
	goto b
o:
	t = 0
	goto m
i:
	Fn9525(m, 9, 1, 0, 19, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
}
func Fn4646(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, r, C, e, D, f, b, E, j, g, F, s, G, k, l, t int32
	var u, v, h, w, i, x, H, n, o, I, p, J, K, L, y, z int32
	var q, c, d, N, A, O int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 1 {
		goto d
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[44]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto e
	}
	p = b
f:
	if p == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, K+16, 0, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
d:
	r = 1
	Fn9524(m, r, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
h:
	if o == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if y != 0 {
		goto j
	}
	z = 9355702
k:
	q = z
l:
	c = Fn27955(m, q)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	A = d + 16
	if c != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+A))) = uint8(O)
	return
e:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		n = j
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if g == b {
		n = j
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if F&1 != 0 {
		goto o
	}
	v = g
p:
	h = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = base.B2i32(h == b)
	if h == b {
		i = w
		goto b
	}
	if h != 0 {
		v = h
		goto p
	}
	i = w
b:
	x = i
q:
	if x == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	n = H
c:
	o = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if o != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
r:
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	p = I
	goto f
o:
	s = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if s == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = G
	l = s - 1
t:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = base.B2i32(t == b)
	if t == b {
		i = u
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto t
	}
	i = u
	goto b
s:
	x = 0
	goto q
g:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
i:
	q = 9355702
	goto l
j:
	z = y
	goto k
m:
	base.MemoryCopy(m, A, q, c)
	goto n
}
func Fn4917(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, c, w, i, x, f, y, e, z, A, B, j, C, D, k, l int32
	var E, n, o, F, G, H, p, b, I, J, d, K, g, L, N, q int32
	var r, s, O, h, P, t, u, Q int32
	_ = L
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 1 {
		goto i
	}
	e = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch z - 4 {
	case 0:
		goto j
	default:
	case 5:
		goto k
	}
	C = Fn9548(m, e, c+28, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if k == 10 {
		goto l
	}
	n = e
	o = k
m:
	switch o&255 - 2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto s
	case 6:
		goto t
	case 7:
		goto u
	case 8, 9, 13, 15:
		goto v
	case 10:
		goto w
	case 11:
		goto x
	case 12:
		goto y
	case 14:
		goto z
	case 16:
		goto A
	case 17:
		goto B
	default:
		p = 8710061
	}
C:
	b = p
a:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	Fn8924(m, 0, 2, 8681033, c+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 32
	return
i:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	f = 0
	Fn9525(m, 1, f, f, f, f)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto c
	}
b:
	return
f:
	if d < 0 {
		goto D
	}
	g = 0
	L = base.B2i32(d < g)
	if d < g {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, _consts[45]))
	if N <= d {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, _consts[46]))
	if q == 0 {
		goto E
	}
	r = q + d*20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 <= s {
		h = s
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if O != 1 {
		h = d
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	u = 0
F:
	if u != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	Q = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[47])) = Q
	goto c
e:
	J = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = J
	goto f
j:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	d = j
	goto f
k:
	A = Fn4916(m, e, c+28)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
A:
	p = 8704188
	goto C
o:
	b = 8779819
	goto a
n:
	b = 8799752
	goto a
v:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b = 8493834
	goto a
z:
	b = 8894789
	goto a
y:
	b = 8890053
	goto a
s:
	b = 8414624
	goto a
x:
	b = 8837936
	goto a
w:
	b = 8838188
	goto a
u:
	b = 8868385
	goto a
r:
	b = 8757634
	goto a
q:
	b = 8493975
	goto a
p:
	b = 8459706
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b = H + 16
	goto a
l:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	n = l + 8
	o = E
	goto m
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 2147483647
	Fn8924(m, 0, 2, 8958235, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	*(*int32)(unsafe.Add(a, _consts[47])) = 8
	goto c
h:
	u = t
	goto F
d:
	P = Fn27737(m, h)
	a = m.M
	t = P
	goto h
g:
	if d < g {
		t = g
		goto h
	}
	h = d
	goto d
E:
	h = d
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
}
func Fn4919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, v, b, w, j, x, c, y, k, l, z, n, d, o, A, B int32
	var p, f, C, D, q, E, F, g, h, i, r, s, t, u, G, H int32
	var I, J int32
	e = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 2 {
		goto f
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n != 0 {
		d = n
		goto b
	}
	p = 0
h:
	f = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto i
	}
	q = 2
	E = Fn9548(m, f, b+12, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	g = f
	h = q
	i = 0
d:
	r = g
	s = h
	t = i
	u = 9
j:
	Fn9525(m, u, s, 0, t, r)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	H = Fn8904(m, p+16, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 52
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	J = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[47])) = J
	goto e
f:
	j = 2
	Fn9524(m, j, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		r = e
		s = e
		t = e
		u = 1
		goto j
	}
a:
	return
b:
	o = 16
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn27955(m, d+o)
	a = m.M
	if A == B {
		p = d
		goto h
	}
	g = c
	h = 1
	i = o
	goto d
g:
	k = 1
	l = Fn9542(m, c, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto b
	}
	g = c
	h = k
	i = 16
	goto d
i:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto e
}
func Fn4943(m *base.Module) {
	a := m.M
	var G, ao, h, ap, aq, ar, as, p, q, r, f, s, g, t, u, v int32
	var w, x, y, z, A, H, I, J, K, L, at, b, N, au, i, O int32
	var d, P, Q, av, R, B, S, T, j, U, V, aw, k, W, X, ax int32
	var Y, Z, ay, C, aa, c, D, az, ab, ac, l, aA, ad, ae, e, af int32
	var E, aB, ag, n, ah, ai, F, aj, ak, aC, o, al, am, aD, an, aE int32
	var aF int64
	G = 0
	ao = m.G0
	h = ao - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	ap = Fn4936(m, h+12, 4, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		goto c
	}
	aF = Fn4975(m, 25545718)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = base.I32_wrap_i64(aF)
d:
	*(*int32)(unsafe.Add(a, _consts[48])) = p
	r = p
	s = 4
	t = 25545772
	v = 1
	q = r
	f = s
	g = t
	u = v
e:
	w = 30
	x = 1812433253
	y = f + (int32(uint32(q)>>(uint(w)%32))^q)*x - 3
	*(*int32)(unsafe.Add(a, uint32(g-12))) = y
	z = f + (int32(uint32(y)>>(uint(w)%32))^y)*x - 2
	*(*int32)(unsafe.Add(a, uint32(g-8))) = z
	A = f + (int32(uint32(z)>>(uint(w)%32))^z)*x - 1
	*(*int32)(unsafe.Add(a, uint32(g-4))) = A
	if f != 624 {
		goto f
	}
	J = 25545748
	*(*int32)(unsafe.Add(a, _consts[49])) = 624
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[48]))
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	if at != 0 {
		goto g
	}
	b = K
	N = L
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = au ^ int32(uint32(i&2147483646|N&-2147483648)>>(uint(O)%32)) ^ (0-i&O)&-1727483681
	if b == 904 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = ay ^ int32(uint32(C&2147483646|i&-2147483648)>>(uint(aa)%32)) ^ (0-C&aa)&-1727483681
	b = b + 8
	N = C
	goto h
a:
	return
c:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+12))
	p = ar
	goto d
f:
	H = (int32(uint32(A)>>30) ^ A) * 1812433253
	*(*int32)(unsafe.Add(a, uint32(g))) = f + H
	I = 4
	r = H + (u + 3)
	s = f + I
	t = g + 16
	v = u + I
	q = r
	f = s
	g = t
	u = v
	goto e
j:
	m.G0 = h + 16
	return
b:
	*(*int32)(unsafe.Add(a, _consts[49])) = 0
	goto j
g:
	c = K
	D = L
k:
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	ab = 0
	ac = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = az ^ (ab-D&ac)&-1727483681 ^ int32(uint32(l&2147483646|D&-2147483648)>>(uint(ac)%32))
	if base.B2i32(c == 904) == ab {
		goto l
	}
	e = J + c - 896
	af = -396
	E = l
m:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = 0
	n = 1
	ah = -1727483681
	ai = e + 912
	F = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = 2147483646
	ak = -2147483648
	*(*int32)(unsafe.Add(a, uint32(e+908))) = aB ^ (ag-E&n)&ah ^ int32(uint32(F&aj|E&ak)>>(uint(n)%32))
	aC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	o = *(*int32)(unsafe.Add(a, uint32(e+916)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aC ^ (ag-F&n)&ah ^ int32(uint32(o&aj|F&ak)>>(uint(n)%32))
	al = e + 8
	am = af + 2
	if am != 0 {
		e = al
		af = am
		E = o
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	an = 1
	aE = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(e+916))) = aD ^ (0-o&an)&-1727483681 ^ int32(uint32(aE&2147483646|o&-2147483648)>>(uint(an)%32))
	goto b
i:
	d = J + b - 896
	P = -396
	Q = i
n:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	R = d + 912
	B = *(*int32)(unsafe.Add(a, uint32(R)))
	S = 2147483646
	T = -2147483648
	j = 1
	U = 0
	V = -1727483681
	*(*int32)(unsafe.Add(a, uint32(d+908))) = av ^ int32(uint32(B&S|Q&T)>>(uint(j)%32)) ^ (U-B&j)&V
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = *(*int32)(unsafe.Add(a, uint32(d+916)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aw ^ int32(uint32(k&S|B&T)>>(uint(j)%32)) ^ (U-k&j)&V
	W = d + 8
	X = P + 2
	if X != 0 {
		d = W
		P = X
		Q = k
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, _consts[48]))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(d+916))) = ax ^ int32(uint32(Y&2147483646|k&-2147483648)>>(uint(Z)%32)) ^ (0-Y&Z)&-1727483681
	goto b
l:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	ad = 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = aA ^ (0-l&ad)&-1727483681 ^ int32(uint32(ae&2147483646|l&-2147483648)>>(uint(ad)%32))
	c = c + 8
	D = ae
	goto k
}
func Fn5335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, t, b, h, u, i, v, j, w, k, l, n, o, x, c, y int32
	var f, z, p, A, B, q, C, D, d, r, E, F, s, G, H, g int32
	e = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	j = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 7 {
		goto e
	}
	k = j
	l = 6
	n = 9
	o = 1
f:
	Fn9525(m, n, o, 0, l, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = -1
b:
	m.G0 = b + 16
	return g
e:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y == 0 {
		g = -1
		goto b
	}
	f = Fn9493(m, 1, 80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	A = Fn27955(m, l2)
	a = m.M
	Fn5440(m, b, p, l2, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q != 0 {
		goto g
	}
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l4))) = H
	*(*int32)(unsafe.Add(a, uint32(l6))) = f
	g = 0
	goto b
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		k = e
		l = e
		n = h
		o = 0
		goto f
	}
a:
	return 0
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = D
	r = q
i:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if E != 0 {
		goto j
	}
c:
	s = r - 1
	if s != 0 {
		d = d + (C<<1&8 ^ 24)
		r = s
		goto i
	}
	goto h
j:
	Fn5482(m, b, d, l1, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, h, F, G, H, I, c, d, n, J, o, K, e, L, p int32
	var N, i, f, j, q, r, s, O, t, u, v, w, x, k, y, z int32
	var A, B, P, C, l, D, g int32
	E = m.G0
	b = E - 4112
	m.G0 = b
	h = -1
	F = Fn5444(m, l0, b+16, 4095, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F < 0 {
		g = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch H - 42 {
	case 0:
		goto f
	default:
		g = h
	case 3:
		goto g
	}
a:
	m.G0 = b + 4112
	return g
b:
	return 0
f:
	i = b + 16 | 1
d:
	f = i + 1
	j = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	q = j & 255
	if q == 32 {
		i = f
		goto d
	}
	if 4294967290 < uint32(j-14) {
		i = f
		goto d
	}
	r = 1
	switch q - 43 {
	case 0:
		s = r
		goto e
	default:
	case 2:
		goto h
	}
	t = f - 1
	u = j
	v = r
i:
	w = 0
	x = u - 48
	if uint32(x) <= 9 {
		goto j
	}
	l = w
k:
	if v != 0 {
		goto l
	}
	D = l
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	g = 0
	goto a
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = I - 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if d != 0 {
		goto n
	}
o:
	if c <= 0 {
		g = h
		goto a
	}
	e = Fn9485(m, c&2147483640+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	p = e + 16
	if c != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = e
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(N)
	g = h
	goto a
n:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if n&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	if n&128 != 0 {
		goto r
	}
	Fn9438(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto o
r:
	Fn27978(m, d)
	a = m.M
	goto c
p:
	base.MemoryCopy(m, p, b+16|1, c)
	goto q
e:
	O = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	t = f
	u = O
	v = s
	goto i
h:
	s = 0
	goto e
j:
	k = t + 1
	y = x
	z = w
s:
	A = 10
	B = z*A - y
	P = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	C = P - 48
	if uint32(C) < uint32(A) {
		k = k + 1
		y = C
		z = B
		goto s
	}
	l = B
	goto k
l:
	D = 0 - l
	goto m
}
func Fn5522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, b, o, p, q, g, h, d, r, s, t, u, v, w, x int32
	var y, z, A, B, i, C, D, E, e, F, G, j, H, k, I, J int32
	var l, K, c int32
	f = 0
	n = m.G0
	b = n - 32
	m.G0 = b
	if l1 <= f {
		goto e
	}
	o = Fn5456(m, l0, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o < 0 {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 2 {
		e = f
		goto c
	}
	g = -1
	h = l1
f:
	d = Fn5458(m, l0, b+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		c = g
		goto b
	}
	s = Fn5456(m, l0, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		l = d
		goto d
	}
	u = Fn11253(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = Fn5520(m, l0, w, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9579(m, l2, d, z, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = h - 1
	if i == 0 {
		goto h
	}
	C = Fn5456(m, l0, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 0 {
		e = d
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E == 2 {
		h = i
		goto f
	}
	e = d
c:
	if e != 0 {
		l = e
		goto d
	}
	c = -1
b:
	m.G0 = b + 32
	return c
e:
	c = f
	goto b
d:
	Fn9438(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = -1
	goto b
g:
	Fn9438(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if G == 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		c = g
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11795(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	c = g
	goto b
h:
	c = 0
	goto b
a:
	return 0
}
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.M
	var e, f, g int64
	var h, a, i, d, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, c, A int32
	e = 0
	h = m.G0
	a = h - 528
	m.G0 = a
	if l2&-9223372036854775807 != e {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+8)))
	if i != 7 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	c = 0
b:
	m.G0 = a + 528
	return c
d:
	Fn11865(m, 1, 8589218, 0)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = e
g:
	d = -1
	j = Fn5451(m, l0, a+12, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j < 0 {
		c = d
		goto b
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if l != 43 {
		c = d
		goto b
	}
	n = Fn5444(m, l0, a+272, 256, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		c = d
		goto b
	}
	p = Fn5451(m, l0, a+12, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p < 0 {
		c = d
		goto b
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+12))
	switch r - 43 {
	case 0:
		goto h
	default:
		c = d
		goto b
	case 15:
		goto i
	}
j:
	goto f
a:
	return 0
c:
	g = f + 2
	if g < l2 {
		f = g
		goto g
	}
	goto j
i:
	x = *(*int32)(unsafe.Add(b, uint32(a)+8))
	y = *(*int32)(unsafe.Add(b, uint32(a)))
	Fn9572(m, l1, a+272, x, y)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	s = Fn5444(m, l0, a+16, 256, a+4)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		c = d
		goto b
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+8))
	v = *(*int32)(unsafe.Add(b, uint32(a)+4))
	Fn9578(m, l1, a+272, u, a+16, v)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, f, b, l, n, o, g, p, q, h, r, s, d, c, t, u int32
	var i, v, e, w, j, x int32
	k = m.G0
	f = 16
	b = k - f
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto b
	}
	g = 0
c:
	p = Fn9561(m, l, g, 9067766, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if p == -1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r == 8 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 16
	return
b:
	g = l0 + f
	goto c
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)+24))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	if t != 10 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if j&65280 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if d != 0 {
		goto h
	}
	goto g
i:
	u = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if i&65280 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	goto a
}
func Fn5595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, f, b, l, n, o, g, p, q, h, r, s, d, c, t, u int32
	var i, v, e, w, j, x int32
	k = m.G0
	f = 16
	b = k - f
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto b
	}
	g = 0
c:
	p = Fn9561(m, l, g, 9067766, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	if p == -1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if r == 8 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = b + 16
	return
b:
	g = l0 + f
	goto c
d:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(d)+40))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if t != 10 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if j&65280 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	d = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if d != 0 {
		goto h
	}
	goto g
i:
	u = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if i&65280 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	goto a
}
func Fn5846(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, b, j, k, l, n, c, o, e, p, q, f, r, s, d int32
	var t, u, g, v, w, x, y, z, A, B, C, D, E, F int32
	_ = z
	h = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(b)+39)) = uint8(h)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 39
	l = Fn9560(m, k, 8989332, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto c
	}
	c = j - 83312
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = Fn5837(m, c, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if e < 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+39)))
	if q == 1 {
		goto e
	}
	d = 0
	t = Fn5471(m, d, d, b+44, l2, 9355702, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = Fn5909(m, c, e, v, g, 43)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto g
	}
	Fn5932(m, l0, l1, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 9126372
	f = 0
	r = Fn5471(m, f, f, b+44, l2, 8580241, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto f
g:
	y = *(*int32)(unsafe.Add(a, _consts[56]))
	z = Fn9980(m, y, 8851153, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9438(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var i, w, b, d, e, f, x, y, z, A, B, j, C, c, h, D int32
	var E, F, G, H, k, I, J, l, K, n, L, N, O, P, o, p int32
	var q, r, s int32
	var t, g, u, v int64
	var Q float64
	i = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	if base.I32_wrap_i64(l2)&1 != 0 {
		goto d
	}
	if l2 != 0 {
		goto e
	}
f:
	s = 0
g:
	m.G0 = b + 32
	return s
d:
	s = -1
	goto g
e:
	t = l2
	g = 0
	d = i
	e = i
h:
	f = Fn5458(m, l0, b+28)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	u = g
	q = d
	r = e
j:
	v = t - 1
	if v != 0 {
		t = v
		g = u
		d = q
		e = r
		goto h
	}
	goto f
a:
	return 0
i:
	if base.I32_wrap_i64(g)&1 == 0 {
		goto k
	}
	Fn5459(m, l0, d, e, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if A == 6 {
		goto l
	}
	j = Fn11646(m, b+8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = j
	h = j
m:
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = Fn27926(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn9575(m, l1, h+16, D, Q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	k = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if J == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	n = K - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn11795(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	Fn9438(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	o = d
	p = e
n:
	u = g + 1
	q = o
	r = p
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = f
	p = y
	goto n
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = 0
	h = B
	goto m
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, f, r, s, t, u int32
	var v, w, x, c, y, d, z, g, A, B, C, D, E int32
	var F int64
	_ = D
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn11253(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[58])))
	n = Fn5524(m, k, l, base.B2i32(l3 == -559038242), b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[59])))
	D = Fn11300(m, C, b)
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
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if p == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+120)))
	if u != 1 {
		goto f
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if g&65280 != 0 {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
g:
	F = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A + 1
	goto i
}
func Fn6071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, g, q, r, h, s, t, i, d, c, u int32
	var v, w, x, y, z, A, e, B, j int32
	var k, C, D int64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = *(*int32)(unsafe.Add(a, uint32(p-16)))
	if f == 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	k = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(k)
	i = base.I32_wrap_i64(int64(uint64(k) >> 32))
	if t != 0 {
		goto f
	}
	d = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d&2097152 != 0 {
		goto h
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	z = Fn9850(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B&64 != 0 {
		goto i
	}
	j = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
b:
	m.G0 = b + 16
	return
d:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if g != 0 {
		goto k
	}
l:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[60]))
	if q == r {
		goto b
	}
	goto l
f:
	d = i & -3
	goto g
h:
	if d&2 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[61]))
		y = *(*int32)(unsafe.Add(a, uint32(x)+228))
		e = y
		goto c
	}
	c = Fn9460(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(v)
	C = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	w = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(w)
	e = c
	goto c
i:
	j = 6
	goto j
}
func Fn6093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, q, r, g, k, s, t, l, u, b, v, h, i, j, f, w int32
	var n, c, d, e, x, o, y, z, A int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if g == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if v&12582912 == 4194304 {
		goto a
	}
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = 0
	if i == j {
		c = j
		goto b
	}
	f = i
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+(h-1)))))
	if 92 != w {
		goto h
	}
	c = h + f - 1
b:
	if c == 0 {
		goto a
	}
	d = h + i + (c ^ -1)
	e = Fn9485(m, d&-8+24)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	o = e + 16
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(d+o))) = uint8(y)
	return
e:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return
	}
c:
	return
d:
	return
f:
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	if k != 0 {
		goto k
	}
l:
	l = 0
	Fn11869(m, l, 8491073, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = *(*int32)(unsafe.Add(a, _consts[60]))
	if s == t {
		goto d
	}
	goto l
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	goto d
h:
	n = f - 1
	if n != 0 {
		f = n
		goto g
	}
	c = j
	goto b
i:
	base.MemoryCopy(m, o, c+1, d)
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6218(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, e, f, o, p, g, q, c, h, d, r, s int32
	var i, t, u, v, w int32
	var x, y, z int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(n-16)))
	if e == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if h == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if r&2 != 0 {
		goto g
	}
	if d == 0 {
		goto c
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+28))
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t&33554431 == 0 {
		goto i
	}
	y = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	Fn6054(m, b+16, l1, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
d:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto a
	}
b:
	return
e:
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	if f != 0 {
		goto j
	}
k:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)+16))
	p = *(*int32)(unsafe.Add(a, _consts[60]))
	if o == p {
		goto a
	}
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v&33554431 == 0 {
		goto l
	}
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn6054(m, b+8, l1, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
g:
	if d != 0 {
		goto h
	}
	x = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn6054(m, b+24, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
}
func Fn6224(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, o, E, c, F, d, b, G, h, e, H, p, I, i, j, q int32
	var r, s, f, t, g, u, J, k, K, v, w, L, N, x, O, P int32
	var l, Q, R, S, y, z, A, B, T, U, C, n int32
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != 1 {
		goto f
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[65]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	l = b
h:
	if l == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, R+16, 0, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
f:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
c:
	return
j:
	y = 2
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if z == 0 {
		n = y
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if A == 0 {
		n = y
		goto d
	}
	B = 2
	T = *(*int32)(unsafe.Add(a, uint32(k-8)))
	U = *(*int32)(unsafe.Add(a, uint32(A+base.B2i32(T != 1)<<(uint(B)%32))))
	if U != 0 {
		goto k
	}
	C = B
l:
	n = C
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	goto c
g:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H&1 != 0 {
		goto m
	}
	s = e
n:
	f = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(f == b)
	if f == b {
		g = t
		goto b
	}
	if f != 0 {
		s = f
		goto n
	}
	g = t
b:
	u = g
o:
	if u == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	k = J
e:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(K-16)))
	if v != 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	if w != 0 {
		goto q
	}
r:
	x = 0
	Fn11869(m, x, 8491073, x)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
p:
	P = *(*int32)(unsafe.Add(a, _consts[65]))
	l = P
	goto h
m:
	p = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if p == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = I
	j = p - 1
t:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	r = base.B2i32(q == b)
	if q == b {
		g = r
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto t
	}
	g = r
	goto b
s:
	u = 0
	goto o
q:
	L = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	if L == N {
		goto c
	}
	goto r
i:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
k:
	C = 3
	goto l
}
func Fn6713(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, d, v, w, h, x, i, y, n, j, k, l, z, f, o, p int32
	var q, r, b, e, A, s, B, c, C, D, g, E, t, F int32
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(h-4148)))
	if x != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-4128)))
	if i == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y != 23125776 {
		goto a
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	j = d + 12
	k = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if k == n {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if l == 0 {
		goto b
	}
	if j == 0 {
		q = l
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)+60))
	o = z
	p = l
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	q = p
g:
	r = q
i:
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto c
	}
	e = Fn9485(m, b&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	s = e + 16
	if b != 0 {
		goto k
	}
l:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b+s))) = uint8(B)
	g = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if E&64 != 0 {
		goto m
	}
	t = 262
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
e:
	m.G0 = d + 16
	return
f:
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto e
	}
j:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	F = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto e
a:
	c = *(*int32)(unsafe.Add(a, uint32(h-4160)))
	if c == 0 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		g = c
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
	g = c
	goto d
b:
	f = 0
	if j == f {
		r = f
		goto i
	}
	o = f
	p = f
	goto h
k:
	base.MemoryCopy(m, s, r, b)
	goto l
m:
	t = 6
	goto n
}
func Fn6773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, b, n, e, o, f, g, h, p, q, r, i, c, s, t int32
	var u, v, w, d, x, j, y int32
	_ = q
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b-4128)))
	if n == 0 {
		goto e
	}
	f = b - 4096
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto f
	}
	c = g
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b-4144))))
	if s&8 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if u&64 != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
d:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
e:
	e = 0
	Fn11869(m, e, 8894106, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	return
c:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
a:
	d = *(*int32)(unsafe.Add(a, uint32(b-4112)))
	x = *(*int32)(unsafe.Add(a, uint32(b-4108)))
	j = *(*int32)(unsafe.Add(a, uint32(b-4104)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if j&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	return
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if w == 0 {
		goto k
	}
	goto a
f:
	h = b - 4104
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p != 0 {
		goto a
	}
	q = Fn6768(m, l0+16, b-4168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto l
	}
	c = i
	goto g
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b-4104))))
	if t != 0 {
		goto a
	}
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, d, s, t, u, v, w, h, e, x, i, j, k, y, l int32
	var f, n, o, p, z, g, q, A, c, B int32
	var C int64
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	u = Fn9560(m, t, 9287642, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if w == 1 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 <= e {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
a:
	m.G0 = b + 16
	return
b:
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(d-88)))
	if j == 0 {
		goto h
	}
	l = j + i*40
	f = l + 8
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if n&65280 == 0 {
		c = f
		goto d
	}
	if n&255 == 10 {
		goto i
	}
	g = f
j:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
	c = g
d:
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	goto a
e:
	h = *(*int32)(unsafe.Add(a, uint32(d-84)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = h
	goto c
f:
	x = *(*int32)(unsafe.Add(a, uint32(d-84)))
	if e <= x {
		i = e
		goto c
	}
	goto g
h:
	k = 0
	Fn11869(m, k, 8922423, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	p = o + 8
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+17)))
	if z == 0 {
		c = p
		goto d
	}
	g = p
	goto j
}
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, l, e, n, o, b, p, f, q, i, r, s, t, c, u int32
	var v, j, w, g, x, h int32
	var y int64
	k = m.G0
	d = k - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = Fn11304(m, l0, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if o != 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	c = Fn9459(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	if l2 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	h = c
c:
	m.G0 = d + 16
	return h
a:
	return 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	if l2 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
g:
	Fn11796(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = b
	goto c
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if i&65280 == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	Fn11796(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = b
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	if j&65280 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	goto b
}
func Fn7172(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, g, h, i, o, c, p, q, r, b, d, s, j, t, u, e int32
	var v, f, w int32
	var k, l, x float64
	var y, z, A int64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch n - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	q = Fn11676(m, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q < 0 {
		goto f
	}
	b = l2
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if j&65280 != 0 {
		goto h
	}
i:
	return
b:
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(l, x) != 0 {
		goto j
	}
	f = l2
k:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < u {
		goto m
	}
	e = l2
n:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
d:
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 5 {
		l = k
		goto b
	}
	if i != 4 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(k, base.F64_convert_i32_s(o)) != 0 {
		goto o
	}
	c = l2
p:
	y = *(*int64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h == 4 {
		goto l
	}
	if h != 5 {
		goto a
	}
	l = base.F64_convert_i32_s(g)
	goto b
o:
	c = l1
	goto p
e:
	return
f:
	b = l1
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto i
m:
	e = l1
	goto n
j:
	f = l1
	goto k
}
func Fn7174(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, g, h, i, o, c, p, q, r, b, d, s, j, t, u, e int32
	var v, f, w int32
	var k, l, x float64
	var y, z, A int64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch n - 4 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	q = Fn11676(m, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto e
	}
	if q < 0 {
		goto f
	}
	b = l1
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if j&65280 != 0 {
		goto h
	}
i:
	return
b:
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(l, x) != 0 {
		goto j
	}
	f = l2
k:
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	return
l:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < u {
		goto m
	}
	e = l1
n:
	z = *(*int64)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
d:
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if i == 5 {
		l = k
		goto b
	}
	if i != 4 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(k, base.F64_convert_i32_s(o)) != 0 {
		goto o
	}
	c = l2
p:
	y = *(*int64)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if h == 4 {
		goto l
	}
	if h != 5 {
		goto a
	}
	l = base.F64_convert_i32_s(g)
	goto b
o:
	c = l1
	goto p
e:
	return
f:
	b = l2
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto i
m:
	e = l2
	goto n
j:
	f = l1
	goto k
}
func Fn7360(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, E, l, F, e, G, H, n, o, I, p, q, r, s, J int32
	var f, b, t, u, c, g, v, K, w, d, L, x, y, N, O, h int32
	var z, A, B, i, P, Q, C, D int32
	j = 0
	k = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != k {
		goto c
	}
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto d
	}
	n = 1
	o = Fn9542(m, e, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o != 0 {
		f = o
		goto b
	}
	p = e
	q = 9
	r = n
	s = 4
e:
	Fn9525(m, q, r, 0, s, p)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b != 0 {
		goto f
	}
	D = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	return
c:
	l = 1
	Fn9524(m, l, l)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		p = j
		q = k
		r = j
		s = 0
		goto e
	}
a:
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	f = H
	goto b
f:
	t = f + 16
	u = -1
	if b != 1 {
		goto h
	}
	B = t
	i = u
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	Q = *(*int32)(unsafe.Add(a, uint32((P^i)&255<<2)+uint32(_consts[66])))
	C = Q ^ int32(uint32(i)>>8)
j:
	D = C ^ -1
	goto g
h:
	c = t
	g = u
	v = b & -2
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = 255
	d = 2
	L = *(*int32)(unsafe.Add(a, uint32((K^g)&w<<(uint(d)%32))+uint32(_consts[66])))
	x = 8
	y = L ^ int32(uint32(g)>>(uint(x)%32))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	O = *(*int32)(unsafe.Add(a, uint32((y^N)&w<<(uint(d)%32))+uint32(_consts[66])))
	h = O ^ int32(uint32(y)>>(uint(x)%32))
	z = c + d
	A = v - d
	if A != 0 {
		c = z
		g = h
		v = A
		goto k
	}
	if b&1 == 0 {
		C = h
		goto j
	}
	B = z
	i = h
	goto i
}
func Fn7402(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, u, b, j, v, k, w, x, d, y, z, A, B, l, n, o int32
	var p, e, q, C, D, r, E, F, G, H, s, t, I, J, f, g int32
	var h, i, K int32
	c = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto d
	}
	k = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 9 {
		goto e
	}
f:
	l = 1
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	if n != 0 {
		goto g
	}
	o = 9
h:
	if n != 0 {
		goto i
	}
	p = 14
j:
	f = k
	g = o
	h = l
	i = p
b:
	Fn9525(m, g, h, 0, i, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
k:
	m.G0 = b + 16
	return
d:
	Fn9524(m, 2, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = c
		g = 1
		h = c
		i = c
		goto b
	}
a:
	return
c:
	e = l0 - -64
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 4 {
		goto l
	}
	r = 2
	E = Fn9548(m, e, b+12, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		f = e
		g = 9
		h = r
		i = c
		goto b
	}
m:
	Fn9208(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = 2
	if j != s {
		goto n
	}
	t = 0
o:
	Fn7401(m, q, H, s, t, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9211(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
e:
	x = *(*int32)(unsafe.Add(a, _consts[67]))
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == A {
		goto c
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto f
g:
	o = l
	goto h
i:
	p = 0
	goto j
l:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	goto m
n:
	t = l0 + 80
	goto o
}
func Fn7443(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, t, b, l, u, n, v, e, w, o, p, x, y, g, q, z int32
	var r, A, h, i, j, k, B, C, D, E, F, c, d, G, s, H int32
	f = 0
	t = m.G0
	b = t - 4096
	m.G0 = b
	l = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != l {
		goto d
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w != 6 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	g = y
f:
	q = 16
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = g + q
	A = Fn27955(m, r)
	a = m.M
	if z == A {
		goto g
	}
	h = e
	i = 9
	j = q
	k = 1
c:
	Fn9525(m, i, k, 0, j, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 4096
	return
g:
	C = Fn11807(m, r, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		h = f
		i = l
		j = f
		k = f
		goto c
	}
a:
	return
e:
	o = 1
	p = Fn9542(m, e, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if p != 0 {
		g = p
		goto f
	}
	h = e
	i = 9
	j = 16
	k = o
	goto c
h:
	E = Fn8907(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto i
	}
	c = Fn27955(m, b)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(H)
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	base.MemoryCopy(m, s, b, c)
	goto k
}
func Fn7566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, c, i, j, x, d, k, y, f, z, l, A, g, n, B, o int32
	var C, D, e, p, E, q, r, F, s, t, G, H, I, u, b, J int32
	var v, h int32
	w = m.G0
	c = w - 32
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[70]))) = uint8(v)
	h = v
d:
	m.G0 = c + 32
	return h
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i == 10 {
		goto f
	}
	d = l0
	k = i
g:
	switch k&255 - 4 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if q == 10 {
		goto j
	}
	s = d
	t = q
k:
	switch t&255 - 2 {
	case 0:
		goto l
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
	case 7:
		goto s
	case 8, 9, 13, 15:
		goto t
	case 10:
		goto u
	case 11:
		goto v
	case 12:
		goto w
	case 14:
		goto x
	case 16:
		goto y
	case 17:
		goto z
	default:
		u = 8710061
	}
A:
	b = u
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11873(m, 8463459, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	h = -1
	goto d
b:
	p = l1 << 3
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69]))) = e
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[70]))) = uint8(E)
	h = 0
	goto d
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	f = Fn11417(m, y, c+28)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l == 0 {
		e = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	Fn11863(m, 2, 9036597, c+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if n&64 != 0 {
		e = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	o = B - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		e = f
		goto b
	}
	if n&128 != 0 {
		goto B
	}
	Fn9438(m, g)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	e = f
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	d = j + 8
	k = x
	goto g
c:
	return 0
B:
	Fn27978(m, g)
	a = m.M
	e = f
	goto b
y:
	u = 8704188
	goto A
m:
	b = 8779819
	goto a
l:
	b = 8799752
	goto a
t:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = 8493834
	goto a
x:
	b = 8894789
	goto a
w:
	b = 8890053
	goto a
q:
	b = 8414624
	goto a
v:
	b = 8837936
	goto a
u:
	b = 8838188
	goto a
s:
	b = 8868385
	goto a
p:
	b = 8757634
	goto a
o:
	b = 8493975
	goto a
n:
	b = 8459706
	goto a
r:
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b = I + 16
	goto a
j:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	s = r + 8
	t = F
	goto k
}
func Fn7600(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, a, i, j, k, c, d, e, l, f, n, g int32
	h = m.G0
	a = h - 416
	m.G0 = a
	i = Fn12062(m, a+26)
	b = m.M
	if i == -1 {
		goto c
	}
	switch l0 - 109 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 5:
		goto f
	case 6:
		c = a + 26
		goto a
	case 9:
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 286
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 221
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 156
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = a + 91
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 26
	j = Fn11845(m, 0, 8564058, a)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	g = j
h:
	m.G0 = a + 416
	return g
a:
	d = Fn27955(m, c)
	b = m.M
	e = Fn9485(m, d&-8+24)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(e))) = 94489280513
	f = e + 16
	if d != 0 {
		goto i
	}
j:
	n = 0
	*(*uint8)(unsafe.Add(b, uint32(d+f))) = uint8(n)
	g = e
	goto h
c:
	c = 9191600
	goto a
f:
	c = a + 156
	goto a
d:
	c = a + 286
	goto a
g:
	c = a + 221
	goto a
e:
	c = a + 91
	goto a
b:
	return 0
i:
	base.MemoryCopy(m, f, c, d)
	goto j
}
func Fn7656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, c, n, o, p, e, d, q, r, s, f, i, j, g, t int32
	var u, v, h, k int32
	_, _, _ = o, r, u
	l = m.G0
	b = l - 16
	m.G0 = b
	c = Fn27892(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if c == -1 {
		goto a
	}
	if 0 < l1 {
		goto c
	}
d:
	if l2 != 0 {
		goto e
	}
f:
	d = Fn27892(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if d == -1 {
		goto a
	}
	if 0 < l1 {
		goto g
	}
h:
	if l2 != 0 {
		goto i
	}
j:
	i = c<<8&65280 | d&255 - 2
	if i == 0 {
		goto a
	}
	j = i
k:
	g = Fn27892(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if g == -1 {
		goto a
	}
	if base.B2i32(l1 <= 0) == 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
o:
	k = j - 1
	if k != 0 {
		j = k
		goto k
	}
a:
	m.G0 = b + 16
	return
b:
	return
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(c)
	o = Fn8985(m, b+13, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto d
e:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(e) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(c)
	goto f
g:
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(d)
	r = Fn8985(m, b+14, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	goto j
l:
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	u = Fn8985(m, b+15, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto m
n:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(l3) <= uint32(h) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(g)
	goto o
}
func Fn7857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, h, C, l, D, E, F, r, G, s, H, I, i, e, f int32
	var d, J, c, n, o, j, p, t, u, K, q, v, L, w, N, k int32
	var O, x, P, y, z, Q, R, g, A, S int32
	B = m.G0
	b = B - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if C == 6 {
		i = l1
		e = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if l&65280 != 0 {
		goto d
	}
	r = l
e:
	if r&255 == 6 {
		goto f
	}
	s = Fn9554(m, b, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if s != 0 {
		i = b
		e = s
		goto c
	}
	Fn9530(m, 1, 4, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = b
g:
	Fn11796(m, A)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = Fn9485(m, f&-8+24)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	c = d + 16
	if f != 0 {
		goto i
	}
j:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(f+c))) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o == n {
		goto k
	}
	j = c + o
	p = n
l:
	t = p + (j - 1)
	if uint32(t) < uint32(c) {
		goto m
	}
	u = p - 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if K == 47 {
		p = u
		goto l
	}
	q = u
n:
	v = q + (j - 1)
	if uint32(v) < uint32(c) {
		goto o
	}
	w = q - 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if N != 47 {
		q = w
		goto n
	}
	k = w
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k+j))))
	if O != 47 {
		goto q
	}
	x = k - 1
	if uint32(c) <= uint32(j+x) {
		k = x
		goto p
	}
	P = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(P)
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	if i != b {
		goto h
	}
	A = i
	goto g
d:
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	r = F
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	i = b
	e = G
	goto c
a:
	return
i:
	base.MemoryCopy(m, c, e+16, f)
	goto j
k:
	g = 0
	goto b
m:
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(R)
	g = 1
	goto b
o:
	L = 46
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(L)
	g = 1
	goto b
q:
	y = o + k
	z = 1
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(y+c+z))) = uint8(Q)
	g = y + z
	goto b
}
func Fn7977(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, d, l, H, I, n, J, u, i, v, o, K, e, L, w, N int32
	var p, O, P, f, j, x, q, y, z, r, A, B, c, C, b, Q int32
	var R, S, T, U, V, D, E, k, s, W, g, X, F, Y, t, Z int32
	var aa, h, ab int32
	_ = S
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if l1 != 0 {
		goto f
	}
	l = 25552900
g:
	Fn11315(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn9495(m, l0+16, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 9225967
	i = d + 12
	if n != 0 {
		o = n
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		o = v
		goto e
	}
	f = 0
b:
	if f != 0 {
		goto h
	}
i:
	Fn9438(m, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = d + 16
	return
f:
	l = 25552764
	goto g
a:
	return
e:
	K = Fn27962(m, o, u)
	a = m.M
	e = K + o
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if L == 0 {
		goto j
	}
	N = Fn27950(m, e, u)
	a = m.M
	p = N + e
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if O != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	f = e
	goto b
j:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	f = w
	goto b
k:
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	f = e
	goto b
h:
	j = f
l:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if x == 0 {
		goto c
	}
	q = 0
	y = x
m:
	z = q + j
	r = y & 255
	if uint32(r-65) < 26 {
		goto n
	}
	A = r
o:
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	B = 1
	c = q + B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(z+B))))
	if C != 0 {
		q = c
		y = C
		goto m
	}
	b = Fn9436(m, c&-8+24)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	if c != 0 {
		goto p
	}
q:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(R)
	S = Fn11297(m, l, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if U&64 != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	D = V - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto c
	}
	Fn27978(m, b)
	a = m.M
c:
	E = 9225967
	k = d + 12
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s != 0 {
		goto r
	}
	h = 0
d:
	if h != 0 {
		j = h
		goto l
	}
	goto i
n:
	A = r | 32
	goto o
p:
	base.MemoryCopy(m, b+16, j, c)
	goto q
r:
	W = Fn27962(m, s, E)
	a = m.M
	g = W + s
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if X == 0 {
		goto s
	}
	Y = Fn27950(m, g, E)
	a = m.M
	t = Y + g
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if Z != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	h = g
	goto d
s:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	h = F
	goto d
t:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(k))) = t + 1
	h = g
	goto d
}
func Fn8072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, k, l, g, f, n, o, b, p, h, q, r, s, d, t int32
	var i, u, c int32
	_ = r
	j = m.G0
	e = j - 16
	m.G0 = e
	if l1 == 1 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	d = Fn9499(m, l1, 1, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if l1 != 0 {
		goto f
	}
g:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(u)
	c = d
a:
	m.G0 = e + 16
	return c
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	l = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[71])))
	c = l
	goto a
d:
	g = Fn11250(m, l2, l0, l1)
	a = m.M
	if g != 0 {
		goto h
	}
	b = Fn9499(m, l1, 1, 24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if b == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	h = b + 16
	if l1 != 0 {
		goto j
	}
k:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+h))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	r = Fn11284(m, l2, b, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = b
	goto a
h:
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if n&64 != 0 {
		c = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto a
b:
	return 0
i:
	c = 0
	goto a
j:
	base.MemoryCopy(m, h, l0, l1)
	goto k
e:
	c = 0
	goto a
f:
	base.MemoryCopy(m, i, l0, l1)
	goto g
}
func Fn8080(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, A, d, B, i, C, D, o, E, F, p, e, q, j, b, f int32
	var G, r, H, k, l, s, t, u, g, v, h, w, I, J, x, y int32
	var K, L, N, c, z, O int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto e
	}
	i = l0 + 48
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 6 {
		goto f
	}
	o = Fn9542(m, i, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto d
	}
	Fn9525(m, 9, 1, 0, 4, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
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
		return
	}
a:
	return
d:
	if n == 1 {
		c = 0
		goto b
	}
	e = l0 - -64
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 8 {
		goto g
	}
	x = q
h:
	if x&255 == 1 {
		c = 0
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[72]))
	if y == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9525(m, 4, 2, L+16, 0, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
f:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	p = D
	goto d
b:
	if c != 0 {
		goto j
	}
	z = 0
k:
	Fn8077(m, l0, l1, p, z, l2, l2, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, _consts[72]))
	if b == 0 {
		c = j
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		c = j
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if G&1 != 0 {
		goto l
	}
	u = f
m:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == b)
	if g == b {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto m
	}
	h = v
c:
	w = h
n:
	if w != 0 {
		goto o
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	x = J
	goto h
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = H
	l = r - 1
q:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = base.B2i32(s == b)
	if s == b {
		h = t
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto q
	}
	h = t
	goto c
p:
	w = 0
	goto n
o:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	c = I
	goto b
i:
	Fn9525(m, 9, 2, 0, 19, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
j:
	z = c - 8
	goto k
}
func Fn8284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, j, d, o, p, q, r, s, e, h, t, u, v, f, k int32
	var w, i, x, l, y, c int32
	var g, z, A int64
	n = m.G0
	b = n - 144
	m.G0 = b
	j = 2
	if l1 == 0 {
		c = j
		goto a
	}
	if l2 == 0 {
		c = j
		goto a
	}
	if l3 == 0 {
		goto f
	}
	d = 0
	if l3 == d {
		e = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == 0 {
		e = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if p == 0 {
		e = d
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		e = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if r == 0 {
		e = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	e = base.B2i32(s != 0)
b:
	if e == 1 {
		h = l3
		goto c
	}
	c = 10
a:
	m.G0 = b + 144
	return c
c:
	if uint32(l2) <= uint32(l1) {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t|32 != 118 {
		goto d
	}
	c = 1
	goto a
f:
	h = 25489312
	goto c
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	u = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(u)
	v = 12079
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(v)
	f = l2 - l1
	if 39 < uint32(f) {
		c = 1
		goto a
	}
	k = b + 96 | 3
	if f != 0 {
		goto g
	}
h:
	w = 93
	*(*uint16)(unsafe.Add(a, uint32(f+k))) = uint16(w)
	i = Fn8268(m, b+12, b+96, f+b+100, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	if i != 0 {
		c = i
		goto a
	}
	if l0 != 0 {
		goto i
	}
j:
	Fn8267(m, b+12, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto e
	}
	c = i
	goto a
g:
	base.MemoryCopy(m, k, l1, f)
	goto h
e:
	return 0
i:
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	goto j
}
func Fn8323(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, f, o, p, q, r, c, s, g, t, u, v, w, x int32
	var h, y, i, d, z, e, A int32
	var j, B, k int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto e
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	if base.I32_wrap_i64(k) == 25637016 {
		goto g
	}
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
d:
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p&-1008 != 0 {
		goto b
	}
	Fn11207(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn9622(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u&-1008 != 0 {
		goto c
	}
	Fn11207(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
k:
	Fn11591(m, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
l:
	Fn11591(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
g:
	h = Fn9469(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, h, i, int32(156))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	goto j
}
func Fn8403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, q, b, r, s, t, u, e, c, v, w, f, g, x, y, z int32
	var A, B, h, i, C, j, k, D, l, E, n, F, o, G, H, p int32
	var I int32
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	s = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	t = Fn9560(m, r, 9289602, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e != 0 {
		goto c
	}
	h = d
	i = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(C-16)))
	if j != 0 {
		goto e
	}
	p = 0
	Fn11869(m, p, 8763990, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(c)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	f = c - w
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		B = *(*int32)(unsafe.Add(a, uint32(A)+32))
		h = B
		i = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	Fn8924(m, 0, 2, 9034556, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	k = Fn12731(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	n = Fn12463(m, k, h, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	Fn1506(m, n, l1, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	l = 0
	Fn8924(m, l, 2, 8764027, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	o = 0
	Fn8924(m, o, 8, 8813489, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn8412(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, u, g, h, v, c, i, j int32
	var d, w, e, k, x, y, z, A, B, C, D, l int32
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 60
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9561(m, o, f, 9287062, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12257(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(w&255 != 0)
c:
	k = e
h:
	if k != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = Fn13140(m, g, z, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto j
	}
	l = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11869(m, h, 8490453, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8826257
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	Fn9533(m, 3, 8683396, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	l = 2
	goto k
}
func Fn8416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, f, r, s, t, u, g, h, v, c, i, j int32
	var d, w, e, k, x, y, z, A, B, C, D, l int32
	n = m.G0
	b = n - 80
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	q = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b+36))) = b - -64
	*(*int32)(unsafe.Add(a, uint32(b+40))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b+44))) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 60
	if p == 8 {
		goto d
	}
	f = 0
e:
	r = Fn9561(m, o, f, 9287062, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if g == 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c == 0 {
		goto g
	}
	i = 1
	j = 0
	d = Fn12257(m, c, -1, j)
	a = m.M
	if d == j {
		e = i
		goto c
	}
	if c == d {
		e = i
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = base.B2i32(w&255 != 0)
c:
	k = e
h:
	if k != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C = Fn13139(m, g, z, A, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == -1 {
		goto j
	}
	l = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
b:
	m.G0 = b + 80
	return
d:
	f = l0 + 16
	goto e
a:
	return
f:
	h = 0
	Fn11869(m, h, 8490453, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	k = -1
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8825227
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	Fn9533(m, 3, 8683396, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	l = 2
	goto k
}
func Fn8505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, j, b, k, l, n, d, e, o, p, q, f, g, r, h, s int32
	var t, u, v, w, i int32
	var x, y int64
	c = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 8192
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	l = Fn9560(m, k, 8710514, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if p == 0 {
		goto e
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = q - 32
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g)+14)))
	if r != 1 {
		goto c
	}
	h = 0
	Fn11869(m, h, 8915667, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
a:
	return
d:
	Fn9538(m, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + 16
	goto f
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	y = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = Fn8503(m, f, d+16, t, x, y, -1, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto g
	}
	i = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto b
g:
	i = 2
	goto h
}
func Fn8525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, t, u, v, k, f, w, l, x, y, h, c, z, A, n int32
	var B, o, p, C, i, q, D, j, g, E, e, r int32
	var s, F int64
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + -12
	u = Fn9560(m, t, 8701631, d+-32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u == -1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k < 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f <= -2 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 65536 <= uint32(l) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(y-32)))
	if h != 0 {
		goto h
	}
i:
	Fn11873(m, 8490889, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
a:
	m.G0 = b - -64
	return
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 2, 8957745, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
	Fn9533(m, 3, 8432833, d+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if A == 1 {
		goto k
	}
	s = base.I64_extend_i32_u(k)
	F = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(F) <= uint64(s) {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o&2 != 0 {
		goto m
	}
	if o&8 != 0 {
		goto n
	}
	if f != 0 {
		goto o
	}
	p = 1
p:
	if p == 0 {
		goto q
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i = C + base.I32_wrap_i64(s)<<4
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if q != 0 {
		g = q
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Fn27535(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	if j != 0 {
		g = j
		goto d
	}
	Fn27552(m, c+8, 14, 0)
	a = m.M
	e = -1
c:
	if e != 0 {
		goto r
	}
	r = 3
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto a
h:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto j
	}
	goto i
k:
	n = 0
	Fn11869(m, n, 8915667, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
l:
	Fn27552(m, c+8, 18, 0)
	a = m.M
	e = -1
	goto c
m:
	Fn27552(m, c+8, 25, 0)
	a = m.M
	e = -1
	goto c
n:
	Fn27552(m, c+8, 34, 0)
	a = m.M
	e = -1
	goto c
o:
	p = base.B2i32(f&65535 == 8) | base.B2i32(4294967293 < uint32(f))
	goto p
q:
	Fn27552(m, c+8, 16, 0)
	a = m.M
	e = -1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+80)) = l & 65535
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E | 1
	e = 0
	goto c
r:
	r = 2
	goto s
}
func Fn9071(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, w, h, q, x, r, y, j, k, b, c, d, s, t, u, v int32
	var l, n, o, p, z, A, e, f, g, B, C int32
	_ = B
	i = 0
	w = m.G0
	h = w - 16
	m.G0 = h
	q = Fn11253(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	y = *(*int32)(unsafe.Add(a, _consts[76]))
	if r != 0 {
		goto e
	}
	j = y
f:
	if j == 0 {
		goto d
	}
	k = j
	b = i
	c = i
	d = i
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	switch s - 67 {
	case 0, 32:
		goto h
	case 1, 2, 3, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 37, 38, 39, 40, 41, 42, 43, 44:
		e = b
		f = c
		g = d
		goto a
	case 4, 36:
		goto i
	case 13, 45:
		goto j
	default:
	}
	if s == 0 {
		goto d
	}
	e = b
	f = c
	g = d
a:
	k = k + 1
	b = e
	c = f
	d = g
	goto g
b:
	return 0
d:
	B = Fn11285(m, 25636192, l0, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	m.G0 = h + 16
	return 0
e:
	j = r
	goto f
c:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn9074(m, q, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = n
	f = o
	g = p
	goto a
h:
	v = 1
	if b != 0 {
		e = v
		f = c
		g = d
		goto a
	}
	l = 25633672
	n = v
	o = c
	p = d
	goto c
j:
	u = 1
	if c == 0 {
		l = 25633640
		n = b
		o = u
		p = d
		goto c
	}
	e = b
	f = u
	g = d
	goto a
i:
	t = 1
	if d == 0 {
		l = 25633656
		n = b
		o = c
		p = t
		goto c
	}
	e = b
	f = c
	g = t
	goto a
}
func Fn9213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var n, c, o, b, p, q, r, g, h, e, f, i, s, t, j, k int32
	var l, d, u, v, w int32
	_ = q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, _consts[77]))
	if o == 0 {
		goto b
	}
	Fn9214(m, l5, l0, l6, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
b:
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	if 1000 <= uint32(b) {
		goto d
	}
	if uint32(b) <= 7 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, _consts[80]))
	h = b - 8
	e = *(*int32)(unsafe.Add(a, _consts[81]))
	if uint32(e) <= uint32(h) {
		goto f
	}
	j = b
	k = g
g:
	l = j
	d = k + h*12
h:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	*(*int32)(unsafe.Add(a, _consts[78])) = l + 1
i:
	Fn9214(m, l5, l0, l6, l2, l3, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9209(m, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn8924(m, 0, 2, 8667735, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		q = 25561360
		r = *(*int32)(unsafe.Add(a, _consts[79]))
		*(*int32)(unsafe.Add(a, _consts[79])) = r + 1
		goto i
	}
a:
	return
e:
	l = b
	d = b*12 + 25561372
	goto h
f:
	if e != 0 {
		goto j
	}
	f = 8
k:
	i = Fn9486(m, g, f*12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = f
	*(*int32)(unsafe.Add(a, _consts[80])) = i
	t = *(*int32)(unsafe.Add(a, _consts[78]))
	j = t
	k = i
	goto g
j:
	f = e << 1
	goto k
}
func Fn9224(m *base.Module) int32 {
	a := m.M
	var b, g, h, e, f, d, x, i, y, j, k, l, n, c, o, z int32
	var p, A, q, r, s, B, t, C, u, v, w int32
	b = *(*int32)(unsafe.Add(a, _consts[82]))
	if b == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[83]))
		h = 1
		e = g<<(uint(h)%32)&8 ^ 24
		f = *(*int32)(unsafe.Add(a, _consts[68]))
		d = *(*int32)(unsafe.Add(a, _consts[84]))
		if b&h != 0 {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if x == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				y = *(*int32)(unsafe.Add(a, uint32(i)+12))
				if y != f {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(i)+16))
					k = 0
					*(*int32)(unsafe.Add(a, uint32(j)+100)) = k
					*(*int32)(unsafe.Add(a, uint32(j)+88)) = k
				}
			}
			l = d + e
			n = b - 1
		} else {
			l = d
			n = b
		}
		if b == 1 {
		} else {
			c = l
			o = n
			for {
				z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
				if z == 0 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(c)))
					A = *(*int32)(unsafe.Add(a, uint32(p)+12))
					if A != f {
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(p)+16))
						r = 0
						*(*int32)(unsafe.Add(a, uint32(q)+100)) = r
						*(*int32)(unsafe.Add(a, uint32(q)+88)) = r
					}
				}
				s = c + (0 - g<<1&8)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(s+32))))
				if B == 0 {
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(s+24)))
					C = *(*int32)(unsafe.Add(a, uint32(t)+12))
					if C != f {
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(t)+16))
						v = 0
						*(*int32)(unsafe.Add(a, uint32(u)+100)) = v
						*(*int32)(unsafe.Add(a, uint32(u)+88)) = v
					}
				}
				w = o - 2
				if w != 0 {
					c = c + e + e
					o = w
					continue
				}
				break
				break
			}
		}
	}
	return 0
}
func Fn9326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, c, d, l, n, e, o, p, f, q, r, g, s, t, h int32
	var u, v, i, w, x, j int32
	if l2 < l3 {
		goto b
	}
a:
	return 0
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = k + l2*36
	c = l3 - l2
c:
	d = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if d < 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	n = *(*int32)(unsafe.Add(a, uint32(l+d<<5)))
	if n == l1 {
		return 1
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e < 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = *(*int32)(unsafe.Add(a, uint32(o+e<<5)))
	if p == l1 {
		return 1
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if f < 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(q+f<<5)))
	if r == l1 {
		return 1
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g < 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, uint32(s+g<<5)))
	if t == l1 {
		return 1
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h < 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	v = *(*int32)(unsafe.Add(a, uint32(u+h<<5)))
	if v == l1 {
		return 1
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i < 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	x = *(*int32)(unsafe.Add(a, uint32(w+i<<5)))
	if x == l1 {
		return 1
	}
i:
	j = c - 1
	if j != 0 {
		b = b + 36
		c = j
		goto c
	}
	goto a
	goto a
}
func Fn9365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, c, q, r, s, t, u, e, v, f, g, h, w, x, y int32
	var z, i, A, B, j, k, d, C, l, D, n, E, F, o, G, H int32
	_, _, _, _ = q, s, w, A
	p = m.G0
	b = p - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[85]))
	if 0 <= l2 {
		goto c
	}
	s = Fn27911(m, 9224228, 3, 1, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if uint32(l4) < uint32(u) {
		goto e
	}
	e = l3
f:
	Fn9364(m, l0, e, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l2 < 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if f == 0 {
		goto b
	}
	g = l2 << 5
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f+g)+28)))
	if h&1 != 0 {
		goto g
	}
	i = h
h:
	if i&48 == 16 {
		goto i
	}
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if j == 0 {
		goto b
	}
	k = l2 * 24
	d = j + k
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if l != 0 {
		goto k
	}
	n = 0
l:
	Fn9366(m, C, l, n, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = F + k
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if G&1 == 0 {
		goto b
	}
	Fn9367(m, o+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	q = Fn27900(m, c, 9223746, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	return
e:
	e = 8
	goto f
g:
	w = Fn27911(m, 9082751, 6, 1, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+g)+28)))
	i = z
	goto h
i:
	A = Fn27911(m, 9125802, 6, 1, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto j
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = int32(uint32(D&2) >> 1)
	goto l
}
func Fn9441(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, b, d, e, o, h, p, q, r, i, s, t, f, u, v int32
	var w, x, j, g, y, z int32
	var k, l int64
	_ = v
	n = m.G0
	c = n - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[86]))
	d = *(*int32)(unsafe.Add(a, uint32(b)+148))
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if base.B2i32(uint32(e) <= uint32(d))&base.B2i32(uint32(l0) <= uint32(d-e)) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+152))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	if base.B2i32(uint32(o-e) < uint32(l0))&base.B2i32(h&1 == 0) != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, _consts[87]))
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn9442(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	i = r
g:
	if i == 0 {
		goto c
	}
	g = 0
d:
	m.G0 = c + 32
	return g
h:
	Fn9445(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9444(m, b, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if k == 0 {
		goto b
	}
	l = k - 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = l
	if l != 0 {
		goto b
	}
	s = Fn9443(m, b, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != -1 {
		goto b
	}
	g = 0
	goto d
f:
	i = h
	goto g
a:
	return 0
b:
	f = Fn27977(m, l0)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	u = *(*int32)(unsafe.Add(a, uint32(b)+228))
	v = Fn11299(m, u, int32(uint32(f)>>3), c+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = x + l0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	g = f
	goto d
}
func Fn9676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, g, e, h, i, f, c, t, b, u, v, j, k, l, n int32
	var w, o, p, q, r, x int32
	s = l0
	d = *(*int32)(unsafe.Add(a, _consts[88]))
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 32 <= uint32(g-e) {
		goto a
	}
	h = 48
	i = g - d
	if uint32(i) <= uint32(h) {
		goto b
	}
	f = i
c:
	c = Fn9485(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[88])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + f
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 48
	b = c + 16
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(u)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(s)
	if l1 != 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	x = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 32
	b = e
	goto e
b:
	f = h
	goto c
d:
	return 0
f:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if v&65534 == 64 {
		goto h
	}
	j = 4
i:
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(k) < uint32(l) {
		goto j
	}
	n = l
k:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	return b
h:
	j = 20
	goto i
j:
	n = k
	goto k
g:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if w&65534 == 64 {
		goto l
	}
	o = 4
m:
	p = *(*int32)(unsafe.Add(a, uint32(l2+o)))
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(p) < uint32(q) {
		goto n
	}
	r = q
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	return b
l:
	o = 20
	goto m
n:
	r = p
	goto o
}
func Fn9734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, t, b, f, g, u, h, c, i, j, k, v, w, l, n, o int32
	var p, x, q, y, d, z, r, A, B, C, D, s, E int32
	_ = B
	e = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto g
	}
	if f == 0 {
		goto c
	}
	c = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 6 {
		goto h
	}
	if i == 4 {
		goto i
	}
	k = 1
	v = Fn9555(m, c, b+12, b+8, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto j
	}
	l = 9
	n = c
	o = k
	p = 28
k:
	Fn9525(m, l, o, 0, p, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
b:
	Fn10005(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[90])) = s
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[91]))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d+16, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	if D != 0 {
		goto d
	}
	goto b
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = z
	goto e
f:
	if d != 0 {
		goto l
	}
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = y
	goto f
h:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	d = q
	goto f
g:
	g = 1
	Fn9524(m, 0, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = 0
		l = g
		n = h
		o = e
		p = h
		goto k
	}
a:
	return
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	s = j
	goto e
}
func Fn9885(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, i, j, k, f, p, l, q, r, n, o, s, t, d int32
	var u, v, w, g, h int32
	var x int64
	b = *(*int32)(unsafe.Add(a, _consts[92]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c + 1
	e = *(*int32)(unsafe.Add(a, _consts[93]))
	if uint32(e) <= uint32(c) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+124))
	n = r
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if s != 6 {
		g = o
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	d = m.T0[t].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if v&64 == 0 {
		g = d
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(w)
	g = d
a:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+4))
	h = n + c<<4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	return c
b:
	i = e
	j = e << 4
e:
	k = j + 256
	f = i + 16
	if uint32(f) <= uint32(c) {
		i = f
		j = k
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[93])) = f
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	l = Fn9486(m, p, k)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
		n = l
		goto c
	}
d:
	return 0
}
func Fn9968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, k, l, b, n, o, d, p, q, e, r, s, t int32
	var f, g, u, v, w, x, y, z, A int32
	_ = x
	h = m.G0
	c = h - 336
	m.G0 = c
	base.MemoryFill(m, c+4, int32(0), int32(332))
	i = Fn27955(m, l0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[95]))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = 23221520
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	b = Fn9616(m, c+4, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = l1
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o | 268435456
	if l1 == 0 {
		goto c
	}
	d = Fn9436(m, 44)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn11252(m, d, 0, 1104, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if e == 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if r != 2 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[96]))
	t = *(*int32)(unsafe.Add(a, uint32(s+e)))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
d:
	f = 23141840
	g = 25637612
e:
	Fn9967(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[97]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+76)))
	x = Fn9603(m, b, f, b+44, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	Fn9618(m, b, 1, c)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+240)) = 25637616
		m.G0 = c + 336
		return b
	}
a:
	return 0
c:
	f = 23141776
	g = 25637608
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = d
	goto d
}
func Fn10094(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, h, i, j, k, l, n, f, d, o, p, q, t, b, c, u int32
	var v, w, x, y, z, A, B, r, C, s, D, g int32
	var E int64
	_ = y
	e = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h&e == 0 {
		goto d
	}
	i = h & -2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		g = e
		goto c
	}
	k = i + 8
	l = k
	n = k + j<<2
e:
	f = l
f:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if o&128 != 0 {
		goto g
	}
	p = o & 33554431
h:
	if p == 0 {
		goto i
	}
	t = m.G0
	b = t - 32
	m.G0 = b
	E = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	c = Fn9850(m, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = Fn9852(m, x, b+28, b+24, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	Fn11871(m, 9034975, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r&64 != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	s = C - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	if r&128 != 0 {
		goto j
	}
	Fn9438(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	g = 0
c:
	return g
d:
	l = l0 + 24
	n = l0 + 28
	goto e
g:
	p = 0
	goto h
i:
	q = f + 4
	if uint32(q) < uint32(n) {
		f = q
		goto f
	}
	g = e
	goto c
a:
	return 0
j:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn10273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, p, f, q, r, b, s, t, g, u, v, w, x, j, y int32
	var e, z, d, A, k, B, C, D, h, E, F, i, G, l, H, n int32
	var I, J, K int32
	var L, N int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = o + l0
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if q == 12 {
		goto e
	}
	b = f
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s == 0 {
		h = b
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 10 {
		goto g
	}
	e = b
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = L
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C&-1008 != 0 {
		goto a
	}
	Fn11207(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + F
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if G == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	n = H - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	return K + 28
e:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	b = r
	goto f
c:
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(h))) = N
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if u != 0 {
		goto j
	}
	j = g + 8
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if y == 0 {
		h = j
		goto c
	}
	e = j
	goto h
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Fn10100(m, b, c, 2, int32(uint32(w)>>31))
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto a
	}
b:
	return 0
i:
	Fn11795(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn10474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, E, F, G, n, o, p, q, H, c, h, r, I, s, i int32
	var t, e, f, J, u, K, L, v, j, w, k, g, x, l, N, y int32
	var z, O, A, P, Q, R, B, C, S, T, U, V, d, W, X, Y int32
	_ = E
	D = m.G0
	b = D - 16
	m.G0 = b
	E = 25636284
	F = *(*int32)(unsafe.Add(a, _consts[98]))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + G
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	o = *(*int32)(unsafe.Add(a, _consts[98]))
	if o&-4438 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = o & 4437
	p = *(*int32)(unsafe.Add(a, _consts[99]))
	if p == 0 {
		goto f
	}
	l = p
g:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+38)))
	if N != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[100]))
	if y == 0 {
		goto h
	}
	B = l
	C = y
i:
	S = *(*int32)(unsafe.Add(a, _consts[61]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	U = Fn11283(m, C, T, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	if U == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[99]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+38)) = uint8(W)
	X = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	*(*uint8)(unsafe.Add(a, uint32(d)+37)) = uint8(Y)
a:
	m.G0 = b + 16
	return l1 + 28
f:
	q = *(*int32)(unsafe.Add(a, _consts[101]))
	H = *(*int32)(unsafe.Add(a, _consts[61]))
	c = *(*int32)(unsafe.Add(a, uint32(H)+80))
	h = *(*int32)(unsafe.Add(a, uint32(q)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = *(*int32)(unsafe.Add(a, uint32(h+(r|I)<<2)))
	if s == -1 {
		goto j
	}
	i = s + h
	t = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if t == c {
		k = i
		goto d
	}
	e = i
	f = t
k:
	J = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if J != r {
		goto b
	}
	if f == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if u != K {
		goto b
	}
	L = Fn27942(m, f+16, c+16, u)
	a = m.M
	if L == 0 {
		k = e
		goto d
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v == -1 {
		goto l
	}
	j = v + h
	w = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if w != c {
		e = j
		f = w
		goto k
	}
	k = j
d:
	g = k
e:
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, _consts[99])) = x
	l = x
	goto g
j:
	g = 0
	goto e
l:
	g = 0
	goto e
h:
	z = Fn9462(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = z
	A = 0
	Fn11252(m, z, 8, A, A)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[100]))
		R = *(*int32)(unsafe.Add(a, _consts[99]))
		B = R
		C = Q
		goto i
	}
c:
	return 0
}
func Fn10565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, s, c, g, h, t, u, i, d, v, w, e, x, b int32
	var j, k, y, z, A, B, C, l, D, E, f, F, n, G, o, H int32
	var I, J, K int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + s
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if g == 8 {
		i = c
		goto c
	}
	if g != 10 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	switch t {
	case 0:
		goto f
	default:
	case 8:
		i = h + 8
		goto c
	}
a:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11795(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = m.G0
	m.G0 = K + 32
	return J + 28
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = l0 + r
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 6 {
		goto g
	}
	e = Fn11641(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if e == 0 {
		goto a
	}
	b = e
	j = e
h:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)+44))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, k, j, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	l = C - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
f:
	Fn10091(m, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto a
	}
b:
	return 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	b = 0
	j = w
	goto h
}
func Fn10868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, p, b, h, i, q, j, d, k, r, s, e, t, u int32
	var c, v, w, x, y, z, f, A, B, l, C, D, E, F int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + p
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 8 {
		goto e
	}
	j = b
f:
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = r + s
	t = *(*int32)(unsafe.Add(a, uint32(d)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+36))
	c = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, k, 2, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w != 15 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+x)+8)) = 1
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = m.G0
	m.G0 = F + 32
	return E + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10862(m, d, k, e, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if B&33554431 != 0 {
		goto j
	}
	l = 0
k:
	Fn10428(m, c, l, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	Fn10314(m, b, g, l1, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	Fn10091(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
e:
	switch h {
	case 0:
		goto l
	default:
		goto c
	case 10:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if q != 8 {
		goto c
	}
	j = i + 8
	goto f
a:
	return 0
i:
	Fn10428(m, c, 0, l1, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	l = f
	goto k
}
func Fn10911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, l, n, e, o, p, f, g, q, r, s, t, h, u int32
	var v, i, j, w, x, y, z, b int32
	_, _ = o, u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + k
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if uint32(d) < 2 {
		goto b
	}
	if d == 10 {
		goto d
	}
e:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if e != 34 {
		goto f
	}
	o = 25491588
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	f = p - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f == 0 {
		goto g
	}
h:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if q != 1 {
		b = g
		goto a
	}
	r = Fn10119(m, l0, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	return r
i:
	return l1 + 56
a:
	return b
b:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if h == 34 {
		goto i
	}
	if h == 18 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = 2
	b = l1 + 28
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if n == 1 {
		goto b
	}
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+t)+8)) = 3
	return l1 + 28
f:
	if e != 18 {
		goto k
	}
	return l1 + 56
g:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto h
c:
	return 0
j:
	u = 25491588
	v = *(*int32)(unsafe.Add(a, _consts[102]))
	i = v - 1
	*(*int32)(unsafe.Add(a, _consts[102])) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if i == 0 {
		goto l
	}
m:
	w = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if w != 1 {
		b = j
		goto a
	}
	x = Fn10119(m, l0, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	return x
l:
	*(*int32)(unsafe.Add(a, _consts[102])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto m
}
func Fn10939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, p, q, r, s, g, h, i, t, u, d, j, v, c, e int32
	var w, f, x, y, k, l, z, A, B, n int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if o&2 != 0 {
		goto c
	}
	Fn11796(m, b+56)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn11796(m, b+72)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + g
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if i == 0 {
		goto d
	}
	d = h
	j = i
e:
	if j&255 == 10 {
		goto f
	}
	c = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	if f&65280 != 0 {
		goto h
	}
	k = f
i:
	if k&255 != 4 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l <= z {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
b:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	p = Fn10924(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		return p
	}
a:
	return 0
d:
	Fn10097(m, g, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	d = 25636024
	j = u
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	c = v + 8
	goto g
h:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	k = y
	goto i
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = l0 + B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	goto k
}
func Fn11219(m *base.Module, l0 int32) {
	a := m.M
	var s, c, h, e, d, t, i, j, u, v, w, k, l, n, f, x int32
	var g, y, z, b, o, A, p, q, B, r, C, D, E int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = s
	h = 0
a:
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	i = e + t + 3
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if v != 1 {
		goto b
	}
	n = i
c:
	f = n << 4
	x = *(*int32)(unsafe.Add(a, _consts[105]))
	g = *(*int32)(unsafe.Add(a, _consts[106]))
	if uint32(x-g) < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = g + f
	b = g
	o = j & -262145
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	A = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = A << 4
	if p != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	B = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	r = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if r != 0 {
		c = r
		h = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	Fn9438(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(d)+60))
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(k) < uint32(e) {
		goto i
	}
	l = e
j:
	n = w + i - l
	goto c
i:
	l = k
	goto j
d:
	y = Fn10053(m, f)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		b = y
		o = j | 262144
		goto e
	}
h:
	return
f:
	q = 48
	base.MemoryCopy(m, b+q, c+q, p)
	goto g
}
func Fn11230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, b, u, v, w, x, y, z, i, j, c, k, l, n, f int32
	var A, B, C, d, D, E, g, o, p, q, F, h, r, G, e, H int32
	var I int64
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w != 0 {
		goto a
	}
	Fn11227(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	z = y | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(z)
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i == 0 {
		d = b
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if j == 0 {
		goto g
	}
	f = j
h:
	A = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if A != 0 {
		d = f
		goto c
	}
	B = Fn11226(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = B
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto d
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	if E == 0 {
		goto d
	}
	g = d + 56
	o = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if o&65280 == 0 {
		e = g
		goto e
	}
	if o&255 == 10 {
		goto i
	}
	h = g
j:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	e = h
e:
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l1))) = I
d:
	return
f:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
b:
	return
g:
	c = i
k:
	k = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if k != 0 {
		c = k
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	f = c
	goto h
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l)+140)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = n
	goto m
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = p + 8
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+17)))
	if F == 0 {
		e = q
		goto e
	}
	h = q
	goto j
}
func Fn11287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bP, u, bQ, au, j, S, bR, av, bS, bT, bU, bV, bW, bX, bY, I int32
	var aw, ax, bZ, ay, az, b0, b1, b2, T, b3, b4, aA, b5, aB, aC, b6 int32
	var aD, b7, aE, U, V, aF, aG, b8, aH, J, aI, b9, aJ, aK, aL, aM int32
	var c, ca, cb, cc, cd, aN, ce, aO, aP, cf, v, w, cg, aQ, K, aR int32
	var aS, ch, ci, aT, cj, ck, cl, aU, cm, cn, L, aV, W, co, cp, aW int32
	var cq, cr, cs, X, Y, aX, ct, b, d, x, cu, aY, k, aZ, Z, l int32
	var h, a0, a1, cv, cw, a2, cx, cy, cz, a3, cA, aa, ab, a4, a5, a6 int32
	var y, ac, a7, a8, cB, cC, ad, a9, ba, bb, bc, ae, n, z, cD, af int32
	var bd, be, A, cE, ag, bf, bg, ah, bh, ai, bi, i, bj, B, C, e int32
	var o, bk, bl, cF, cG, bm, cH, cI, cJ, bn, cK, f, N, D, aj, bo int32
	var bp, ak, cL, bq, E, cM, cN, cO, O, p, cP, br, cQ, cR, bs, cS int32
	var bt, g, al, cT, am, bu, bv, an, P, F, q, cU, ao, bw, bx, G int32
	var cV, ap, by, bz, aq, bA, bB, Q, r, bC, bD, bE, ar, bF, as, bG int32
	var H, R, cW, bH, s, at, bI, bJ, cX, cY, cZ, bK, t, c0, bL, c1 int32
	var c2, bM, c3, bN, bO int32
	var c4, c5 int64
	bP = m.G0
	u = bP - 16
	m.G0 = u
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(int32(uint32(au)>>5)+au) < uint32(bQ) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(j) <= 33554431 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 103079215132
	*(*int32)(unsafe.Add(a, uint32(u))) = j << 1
	Fn9433(m, l1, 9228268, u)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto b
	}
s:
	bO = -1
t:
	m.G0 = u + 16
	return bO
c:
	T = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b3 == T {
		goto u
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aO = ce << 2
	aP = 0 - aO
	if aP != 0 {
		goto v
	}
w:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w == cg {
		goto x
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if cn == 0 {
		goto y
	}
	L = 0
	aV = T
z:
	W = L + v
	co = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(W+16)))
	aW = (co | cp) << 2
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(aW+cq)))
	*(*int32)(unsafe.Add(a, uint32(W+12))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cs+aW))) = L
	X = aV + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(Y) <= uint32(X) {
		goto A
	}
	aX = L + 24
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(W+32))))
	if ct != 0 {
		L = aX
		aV = X
		goto z
	}
	b = Y
	d = X
	x = aX + v
B:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cu == 0 {
		goto C
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[107]))
	if a6 == 0 {
		ai = b
		goto g
	}
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	ac = 12
	a7 = a6 * ac
	a8 = a7 - ac
	cB = base.I32_div_u_s(a8, ac)
	if cB&1 == 0 {
		goto D
	}
	bc = y
	ae = b
E:
	if uint32(a8) < 12 {
		ai = ae
		goto g
	}
	n = bc
	z = ae
F:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if l0 == cD {
		goto G
	}
	A = z
H:
	cE = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if l0 == cE {
		goto I
	}
	ah = A
J:
	bh = n + 24
	if bh != y+a7 {
		n = bh
		z = ah
		goto F
	}
	ai = ah
g:
	bi = d + 1
	if uint32(b) <= uint32(bi) {
		H = d
		goto d
	}
	i = x
	bj = b
	B = bi
	C = ai
	e = d
	o = x
K:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if bk != 0 {
		goto L
	}
	bE = i
	ar = bj
	bF = C
	as = e
M:
	bG = B + 1
	if uint32(bG) < uint32(ar) {
		i = bE
		bj = ar
		B = bG
		C = bF
		e = as
		o = o + 24
		goto K
	}
	H = as
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = H
	R = H
N:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cW == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, _consts[107]))
	if bH == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	at = 12
	bI = bH * at
	bJ = bI - at
	cX = base.I32_div_u_s(bJ, at)
	if cX&1 == 0 {
		goto O
	}
	bK = s
P:
	if uint32(bJ) < 12 {
		goto a
	}
	t = bK
Q:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if c0 != l0 {
		goto h
	}
	bL = t + 4
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if c1 != w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = R
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if c2 != l0 {
		goto i
	}
	bM = t + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if c3 != w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = R
i:
	bN = t + 24
	if bN != bI+s {
		t = bN
		goto Q
	}
a:
	bO = 0
	goto t
r:
	S = j << 6
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bS&128 != 0 {
		goto R
	}
	if l1 != 0 {
		goto S
	}
	bX = Fn9485(m, S)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto b
	}
	I = bX
j:
	if I == 0 {
		goto s
	}
	aw = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0 - j<<(uint(aw)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j << 1
	ax = I + j<<4
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ax
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ay = bZ * 24
	if ay != 0 {
		goto T
	}
U:
	az = bR<<(uint(aw)%32) + av
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b0&128 != 0 {
		goto V
	}
	Fn9438(m, az)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto b
	}
	goto c
R:
	bT = Fn9436(m, S)
	a = m.M
	bU = m.ExcPending
	if bU == 0 {
		I = bT
		goto j
	}
b:
	return 0
S:
	bV = Fn9497(m, S)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto b
	}
	I = bV
	goto j
T:
	base.MemoryCopy(m, ax, av, ay)
	goto U
V:
	Fn27978(m, az)
	a = m.M
	goto c
u:
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b4&8 != 0 {
		goto a
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = b5 << 2
	aC = aA - aB
	if aC != 0 {
		goto W
	}
X:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aD
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if b7 == aD {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, _consts[107]))
	if aE == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, _consts[108]))
	V = 12
	aF = aE * V
	aG = aF - V
	b8 = base.I32_div_u_s(aG, V)
	aH = (b8 + 1) & 3
	if aH != 0 {
		goto Y
	}
	aM = U
Z:
	if uint32(aG) < 36 {
		goto a
	}
	c = aM
aa:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if l0 == ca {
		goto ab
	}
ac:
	cb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l0 == cb {
		goto ad
	}
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if l0 == cc {
		goto af
	}
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if l0 == cd {
		goto ah
	}
ai:
	aN = c + 48
	if aN != aF+U {
		c = aN
		goto aa
	}
	goto a
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, b6+aB, int32(255), aC)
	goto X
Y:
	J = U
	aI = aH * 12
aj:
	b9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if l0 == b9 {
		goto ak
	}
al:
	aJ = 12
	aK = J + aJ
	aL = aI - aJ
	if aL != 0 {
		J = aK
		aI = aL
		goto aj
	}
	aM = aK
	goto Z
ak:
	*(*int32)(unsafe.Add(a, uint32(J+4))) = 0
	goto al
ab:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 0
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 0
	goto ai
v:
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryFill(m, cf+aO, int32(255), aP)
	goto w
x:
	aQ = 0
	K = aQ
	aR = aQ
am:
	aS = K + v
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	aT = (ch | ci) << 2
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(aT+cj)))
	*(*int32)(unsafe.Add(a, uint32(aS+12))) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cl+aT))) = K
	aU = aR + 1
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(aU) < uint32(cm) {
		K = K + 24
		aR = aU
		goto am
	}
	goto a
A:
	R = Y
	goto N
y:
	b = w
	d = T
	x = v
	goto B
C:
	aY = d + 1
	if uint32(b) <= uint32(aY) {
		H = d
		goto d
	}
	k = x + 24
	aZ = b
	Z = aY
	l = d
	h = x
an:
	a0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a0 != 0 {
		goto ao
	}
	aa = aZ
	ab = l
	a4 = h
ap:
	a5 = Z + 1
	if uint32(a5) < uint32(aa) {
		k = k + 24
		aZ = aa
		Z = a5
		l = ab
		h = a4
		goto an
	}
	H = ab
	goto d
ao:
	c4 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a0
	*(*int64)(unsafe.Add(a, uint32(h))) = c4
	a1 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = a1
	cv = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a2 = (a1 | cw) << 2
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(a2+cx)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cz+a2))) = l * 24
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(a3) <= uint32(l) {
		goto k
	}
	if uint32(Z) < uint32(a3) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l
k:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = cA
	ab = l + 1
	a4 = h + 24
	goto ap
D:
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if l0 == cC {
		goto aq
	}
	bb = b
ar:
	bc = y + 12
	ae = bb
	goto E
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(ad) < uint32(b) {
		goto as
	}
	a9 = b
at:
	if uint32(d) < uint32(ad) {
		goto au
	}
	ba = b
av:
	bb = ba
	goto ar
as:
	a9 = ad
	goto at
au:
	ba = a9
	goto av
G:
	af = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if uint32(af) < uint32(z) {
		goto aw
	}
	bd = z
ax:
	if uint32(d) < uint32(af) {
		goto ay
	}
	be = z
az:
	A = be
	goto H
aw:
	bd = af
	goto ax
ay:
	be = bd
	goto az
I:
	ag = *(*int32)(unsafe.Add(a, uint32(n+16)))
	if uint32(ag) < uint32(A) {
		goto aA
	}
	bf = A
aB:
	if uint32(d) < uint32(ag) {
		goto aC
	}
	bg = A
aD:
	ah = bg
	goto J
aA:
	bf = ag
	goto aB
aC:
	bg = bf
	goto aD
L:
	c5 = *(*int64)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(i))) = c5
	bl = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bl
	cF = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bm = (bl | cG) << 2
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(bm+cH)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(cJ+bm))) = e * 24
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(bn) <= uint32(e) {
		goto l
	}
	if uint32(B) < uint32(bn) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
l:
	if uint32(B) < uint32(C) {
		goto aE
	}
	f = *(*int32)(unsafe.Add(a, _consts[108]))
	N = 12
	D = f + N
	aj = *(*int32)(unsafe.Add(a, _consts[107]))
	bo = aj * N
	bp = f + bo
	ak = bo - N
	cL = base.I32_div_u_s(ak, N)
	bq = cL & 1
	E = C
aF:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if cM == 0 {
		goto m
	}
	if aj == 0 {
		goto aG
	}
	if bq != 0 {
		O = f
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if cN != l0 {
		O = D
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cO != E {
		O = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	O = D
e:
	if uint32(ak) < 12 {
		goto m
	}
	p = O
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if cP != l0 {
		goto n
	}
	br = p + 4
	cQ = *(*int32)(unsafe.Add(a, uint32(br)))
	if cQ != E {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = e
n:
	cR = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cR != l0 {
		goto o
	}
	bs = p + 16
	cS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if cS != E {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = e
o:
	bt = p + 24
	if bt != bp {
		p = bt
		goto aH
	}
m:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aj == 0 {
		goto aI
	}
	al = E + 1
	if bq != 0 {
		an = f
		P = g
		goto p
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if cT != l0 {
		an = D
		P = g
		goto p
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(am) < uint32(g) {
		goto aJ
	}
	bu = g
aK:
	if uint32(am) < uint32(al) {
		goto aL
	}
	bv = bu
aM:
	an = D
	P = bv
p:
	if uint32(ak) < 12 {
		Q = g
		r = P
		goto f
	}
	F = P
	q = an
aN:
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if l0 == cU {
		goto aO
	}
	G = F
aP:
	cV = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if l0 == cV {
		goto aQ
	}
	aq = G
aR:
	bA = q + 24
	if bA != bp {
		F = aq
		q = bA
		goto aN
	}
	Q = g
	r = aq
f:
	if uint32(r) <= uint32(B) {
		E = r
		goto aF
	}
	bC = Q
	bD = r
aS:
	bE = i + 24
	ar = bC
	bF = bD
	as = e + 1
	goto M
aE:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bC = cK
	bD = C
	goto aS
aG:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bB
	r = bB
	goto f
aI:
	Q = g
	r = g
	goto f
aJ:
	bu = am
	goto aK
aL:
	bv = g
	goto aM
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(ao) < uint32(F) {
		goto aT
	}
	bw = F
aU:
	if uint32(ao) < uint32(al) {
		goto aV
	}
	bx = bw
aW:
	G = bx
	goto aP
aT:
	bw = ao
	goto aU
aV:
	bx = F
	goto aW
aQ:
	ap = *(*int32)(unsafe.Add(a, uint32(q+16)))
	if uint32(ap) < uint32(G) {
		goto aX
	}
	by = G
aY:
	if uint32(ap) < uint32(al) {
		goto aZ
	}
	bz = by
a0:
	aq = bz
	goto aR
aX:
	by = ap
	goto aY
aZ:
	bz = G
	goto a0
O:
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if cY != l0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if cZ != w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = R
q:
	bK = s + 12
	goto P
}
func Fn11503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, k, e, l, n, N, O, aN, aO, aP, P, aQ, Q, R, S int32
	var T, o, U, aR, V, f, aS, p, q, r, W, X, aT, aU, aV, Y int32
	var aW, s, Z, aa, ab, ac, aX, t, ad, aY, aZ, u, g, v, w, ae int32
	var af, a0, a1, a2, ag, a3, ah, ai, aj, ak, x, al, a4, am, h, a5 int32
	var y, z, A, an, ao, a6, a7, a8, ap, a9, B, aq, ar, as, at, ba int32
	var C, au, bb, av, bc, bd, D, i, E, F, aw, ax, be, bf, bg, ay int32
	var bh, az, aA, aB, aC, G, aD, bi, aE, j, bj, H, I, J, aF, aG int32
	var bk, bl, bm, aH, bn, K, aI, aJ, aK, aL, bo, L, aM, bp, c int32
	d = m.G0
	b = d + -64
	m.G0 = b
	if l0 == 0 {
		goto o
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aZ != 9 {
		goto p
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	bc = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bc == l2 {
		goto q
	}
	D = 0
	if l1 == D {
		c = D
		goto a
	}
	i = d + -4
	E = *(*int32)(unsafe.Add(a, _consts[109]))
	if E == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aw != 1 {
		goto s
	}
	aC = F
t:
	G = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if i != 0 {
		goto u
	}
v:
	if G == 0 {
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)+4))
	j = bi + 16
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[109]))
	if I == H {
		L = H
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aF == 1 {
		aL = J
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+24)))
	if bk&252 == 204 {
		goto x
	}
	K = J
	aI = aF
y:
	switch aI - 1 {
	case 0:
		aL = K
		goto g
	case 1:
		goto z
	default:
		L = H
	}
f:
	aM = L
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn11871(m, 8868114, d+-48)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto e
	}
	c = D
a:
	m.G0 = b - -64
	return c
o:
	k = 0
	if l1 == k {
		c = k
		goto a
	}
	e = d + -4
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	if l == 0 {
		goto B
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N != 1 {
		goto C
	}
	T = n
D:
	o = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if e != 0 {
		goto E
	}
F:
	if o == 0 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f = aR + 16
c:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	if q == p {
		t = p
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if W == 1 {
		ac = r
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(X)+24)))
	if aT&252 == 204 {
		goto H
	}
	s = r
	Z = W
I:
	switch Z - 1 {
	case 0:
		ac = s
		goto i
	case 1:
		goto J
	default:
		t = p
	}
h:
	ad = t
K:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn11871(m, 8929842, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto e
	}
	c = k
	goto a
j:
	V = 9355702
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	f = V
	goto c
B:
	if e != 0 {
		goto j
	}
	f = 9355702
	goto c
L:
	if e != 0 {
		goto j
	}
	f = 9355702
	goto c
C:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(O)+24)))
	if aN&252 == 204 {
		goto M
	}
	Q = n
	R = N
N:
	S = 1
	if uint32(S) < uint32((R-S)&255) {
		goto L
	}
	T = Q
	goto D
M:
	aO = *(*int32)(unsafe.Add(a, _consts[110]))
	aP = *(*int32)(unsafe.Add(a, uint32(O)+16))
	P = *(*int32)(unsafe.Add(a, uint32(aO+aP<<2)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	Q = P
	R = aQ
	goto N
E:
	if o != 0 {
		goto O
	}
	U = 9355702
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	goto F
O:
	U = 9158084
	goto P
G:
	f = 9355702
	goto c
i:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	t = aX + 16
	goto h
J:
	aa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aa != 0 {
		goto Q
	}
	ab = 8675452
R:
	ad = ab
	goto K
H:
	aU = *(*int32)(unsafe.Add(a, _consts[110]))
	aV = *(*int32)(unsafe.Add(a, uint32(X)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(aU+aV<<2)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	s = Y
	Z = aW
	goto I
Q:
	ab = aa + 16
	goto R
e:
	return 0
p:
	u = 0
	if l1 == u {
		c = u
		goto a
	}
	g = d + -4
	v = *(*int32)(unsafe.Add(a, _consts[109]))
	if v == 0 {
		goto S
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ae != 1 {
		goto T
	}
	ak = w
U:
	x = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if g != 0 {
		goto V
	}
W:
	if x == 0 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = a4 + 16
d:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	if z == y {
		C = y
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if an == 1 {
		at = A
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(z)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+24)))
	if a6&252 == 204 {
		goto Y
	}
	B = A
	aq = an
Z:
	switch aq - 1 {
	case 0:
		at = B
		goto l
	case 1:
		goto aa
	default:
		C = y
	}
k:
	au = C
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn11871(m, 8868059, d+-32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto e
	}
	c = u
	goto a
m:
	am = 9355702
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	h = am
	goto d
S:
	if g != 0 {
		goto m
	}
	h = 9355702
	goto d
ac:
	if g != 0 {
		goto m
	}
	h = 9355702
	goto d
T:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+24)))
	if a0&252 == 204 {
		goto ad
	}
	ah = w
	ai = ae
ae:
	aj = 1
	if uint32(aj) < uint32((ai-aj)&255) {
		goto ac
	}
	ak = ah
	goto U
ad:
	a1 = *(*int32)(unsafe.Add(a, _consts[110]))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(a1+a2<<2)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	ah = ag
	ai = a3
	goto ae
V:
	if x != 0 {
		goto af
	}
	al = 9355702
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	goto W
af:
	al = 9158084
	goto ag
X:
	h = 9355702
	goto d
l:
	ba = *(*int32)(unsafe.Add(a, uint32(at)+8))
	C = ba + 16
	goto k
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if ar != 0 {
		goto ah
	}
	as = 8675452
ai:
	au = as
	goto ab
Y:
	a7 = *(*int32)(unsafe.Add(a, _consts[110]))
	a8 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(a7+a8<<2)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	B = ap
	aq = a9
	goto Z
ah:
	as = ar + 16
	goto ai
q:
	bd = *(*int32)(unsafe.Add(a, uint32(av)+16))
	c = bd
	goto a
n:
	aE = 9355702
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	j = aE
	goto b
r:
	if i != 0 {
		goto n
	}
	j = 9355702
	goto b
aj:
	if i != 0 {
		goto n
	}
	j = 9355702
	goto b
s:
	ax = *(*int32)(unsafe.Add(a, uint32(E)))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+24)))
	if be&252 == 204 {
		goto ak
	}
	az = F
	aA = aw
al:
	aB = 1
	if uint32(aB) < uint32((aA-aB)&255) {
		goto aj
	}
	aC = az
	goto t
ak:
	bf = *(*int32)(unsafe.Add(a, _consts[110]))
	bg = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(bf+bg<<2)))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	az = ay
	aA = bh
	goto al
u:
	if G != 0 {
		goto am
	}
	aD = 9355702
an:
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	goto v
am:
	aD = 9158084
	goto an
w:
	j = 9355702
	goto b
g:
	bo = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	L = bo + 16
	goto f
z:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aJ != 0 {
		goto ao
	}
	aK = 8675452
ap:
	aM = aK
	goto A
x:
	bl = *(*int32)(unsafe.Add(a, _consts[110]))
	bm = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(bl+bm<<2)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	K = aH
	aI = bn
	goto y
ao:
	aK = aJ + 16
	goto ap
}
func Fn11639(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, b, v, k, l, e, g, n, o, w, h, x, y, f, p, i int32
	var q, r, z, j, d, c, A, s, B, t int32
	u = m.G0
	b = u - 16
	m.G0 = b
	if uint32(l0) <= 9 {
		goto a
	}
	k = b + 15
	if l0 < 0 {
		goto b
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(y)
	f = l0
	p = k
c:
	i = p - 1
	q = 10
	r = base.I32_div_u_s(f, q)
	z = f - r*q | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	if 9 < uint32(f) {
		f = r
		p = i
		goto c
	}
	j = i
d:
	d = k - j
	c = Fn9485(m, d&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	s = c + 16
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 534
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+s))) = uint8(B)
	t = c
h:
	m.G0 = b + 16
	return t
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[111])))
	t = v
	goto h
b:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(l)
	e = l - l0
	g = b + 14
i:
	n = 10
	o = base.I32_div_u_s(e, n)
	w = e - o*n | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(w)
	h = g - 1
	if 9 < uint32(e) {
		e = o
		g = h
		goto i
	}
	x = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(x)
	j = h
	goto d
e:
	return 0
f:
	base.MemoryCopy(m, s, j, d)
	goto g
}
func Fn11658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, v, w, i, j, h, k, c, l, x, y, n, z, A, B, C int32
	var o, d, e, p, q, r, f, s, D, E, t, F, G, H, I, g int32
	var u, J int32
	b = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < b {
		goto i
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	switch i - 2 {
	case 0:
		d = l1
		e = b
		goto b
	case 1:
		o = l1
		goto d
	default:
		c = l1
		l = i
	case 8:
		goto j
	}
k:
	if l != 8 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+20))
	n = *(*int32)(unsafe.Add(a, uint32(y)+92))
	if n == 0 {
		goto e
	}
	z = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, c, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto f
	}
e:
	B = Fn11659(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = c
	e = B
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	switch p - 2 {
	case 0:
		g = b
		goto c
	case 1:
		goto g
	default:
		f = l2
		s = p
	case 8:
		goto l
	}
m:
	if s != 8 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	t = *(*int32)(unsafe.Add(a, uint32(E)+92))
	if t == 0 {
		goto h
	}
	F = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, 15, l0, d, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto f
	}
h:
	H = Fn11659(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	g = H
c:
	if e == g {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
f:
	J = m.G0
	m.G0 = J + 32
	return 0
i:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = o
	e = 1
	goto b
j:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = j + 8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	switch k - 2 {
	case 0:
		d = h
		e = b
		goto b
	case 1:
		o = h
		goto d
	default:
		c = h
		l = k
		goto k
	}
a:
	return 0
g:
	g = 1
	goto c
l:
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	switch r - 2 {
	case 0:
		g = b
		goto c
	case 1:
		goto g
	default:
	}
	f = q + 8
	s = r
	goto m
n:
	u = 2
	goto o
}
func Fn11710(m *base.Module, l0 int64) int32 {
	a := m.M
	var v, d, w, x, k, l, g, y, h, e, n, i, o, p, z, q int32
	var r, c, b, A, B, s int32
	var f, t, j, u int64
	v = m.G0
	d = v - 32
	m.G0 = d
	if uint64(l0) <= 9 {
		goto a
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(x)
	k = d + 20
	if 4294967296 <= uint64(l0) {
		goto b
	}
	u = l0
	h = k
c:
	e = base.I32_wrap_i64(u)
	n = d - h + 20
	i = h - 1
d:
	o = 10
	p = base.I32_div_u_s(e, o)
	z = e - p*o | 48
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(z)
	q = 1
	r = i - q
	c = n + q
	if 9 < uint32(e) {
		e = p
		n = c
		i = r
		goto d
	}
	b = Fn9485(m, c&-8+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	if c != 0 {
		goto f
	}
g:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c+16))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 534
	s = b
h:
	m.G0 = d + 32
	return s
a:
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0)<<2)+uint32(_consts[111])))
	s = w
	goto h
b:
	f = l0
	l = k
i:
	g = l - 1
	t = 10
	j = base.I64_div_u_s(f, t)
	y = base.I32_wrap_i64(f-j*t) | 48
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	if 42949672959 < uint64(f) {
		f = j
		l = g
		goto i
	}
	u = j
	h = g
	goto c
e:
	return 0
f:
	base.MemoryCopy(m, b+16, r+1, c)
	goto g
}
func Fn11718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, g, c, H, h, ag, i, j, k, I, J, K, l, L, n, N int32
	var d, O, o, ah, P, p, q, r, Q, R, S, s, T, t, e, U int32
	var u, ai, V, v, w, x, W, X, Y, y, Z, z, f, aa, A, aj int32
	var ab, B, C, D, ac, ad, ae, E, af, F, b int32
	if l1 != 0 {
		goto j
	}
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto b
	}
	O = 1
	if l2 == d {
		b = O
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if o != ah {
		goto b
	}
	P = 16
	p = 0
	if o == p {
		t = p
		goto c
	}
	q = d + P
	r = l2 + P
	Q = o
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if R == S {
		goto m
	}
	t = R - S
c:
	if t == 0 {
		b = O
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto d
	}
	U = 1
	if l2 == e {
		b = U
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if u != ai {
		goto d
	}
	V = 16
	v = 0
	if u == v {
		z = v
		goto e
	}
	w = e + V
	x = l2 + V
	W = u
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if X == Y {
		goto o
	}
	z = X - Y
e:
	if z == 0 {
		b = U
		goto a
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto f
	}
	aa = 1
	if l2 == f {
		b = aa
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if A != aj {
		goto f
	}
	ab = 16
	B = 0
	if A == B {
		F = B
		goto g
	}
	C = f + ab
	D = l2 + ab
	ac = A
p:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ad == ae {
		goto q
	}
	F = ad - ae
g:
	if F == 0 {
		b = aa
		goto a
	}
f:
	b = 0
a:
	return b
j:
	G = l1
	g = l0 + 12
r:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto h
	}
	H = 1
	if l2 == c {
		b = H
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if h != ag {
		goto h
	}
	i = 0
	if h == i {
		n = i
		goto i
	}
	j = c + 16
	k = l2 + 16
	I = h
s:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if J == K {
		goto t
	}
	n = J - K
i:
	if n == 0 {
		b = H
		goto a
	}
h:
	N = G - 1
	if N != 0 {
		G = N
		g = g + 4
		goto r
	}
	goto k
t:
	l = 1
	L = I - l
	if L != 0 {
		j = j + l
		k = k + l
		I = L
		goto s
	}
	n = i
	goto i
m:
	s = 1
	T = Q - s
	if T != 0 {
		q = q + s
		r = r + s
		Q = T
		goto l
	}
	t = p
	goto c
o:
	y = 1
	Z = W - y
	if Z != 0 {
		w = w + y
		x = x + y
		W = Z
		goto n
	}
	z = v
	goto e
q:
	E = 1
	af = ac - E
	if af != 0 {
		C = C + E
		D = D + E
		ac = af
		goto p
	}
	F = B
	goto g
}
func Fn11918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, d, q, c, r, s, e, f, t, g, u, v, h, w int32
	var i, x, y, z, A, B int32
	var j, k, l, n, C, D, E, F, G int64
	_, _, _ = r, y, A
	o = m.G0
	b = o - 160
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[112]))
	if p < l0 {
		goto a
	}
	d = b + 144
	q = m.G0
	c = q - 16
	m.G0 = c
	if d != 0 {
		goto d
	}
e:
	m.G0 = c + 16
	e = b + 96
	n = *(*int64)(unsafe.Add(a, uint32(b+144)))
	if 18310926899920143615 <= uint64(n-67908586878892801) {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[38])) = 61
	g = 0
h:
	if g != 0 {
		goto i
	}
j:
	D = *(*int64)(unsafe.Add(a, _consts[113]))
	*(*int64)(unsafe.Add(a, uint32(b)+55)) = D
	E = *(*int64)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, _consts[116]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
c:
	i = *(*int32)(unsafe.Add(a, _consts[85]))
	x = *(*int32)(unsafe.Add(a, _consts[117]))
	if 2 <= x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	A = Fn27900(m, i, 9311856, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
a:
	m.G0 = b + 160
	return
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	r = Fn27713(m, 0, 1000, c+8)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	s = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(s)
	goto e
l:
	h = Fn27955(m, b+32)
	a = m.M
	if h != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 31093567915781749
	goto c
f:
	f = 0
	Fn27785(m, b+128, b+132, f, b+136)
	a = m.M
	C = int64(*(*int32)(unsafe.Add(a, uint32(e)+36)))
	t = Fn27782(m, n+C, e)
	a = m.M
	if f <= t {
		g = e
		goto h
	}
	goto g
i:
	u = Fn27781(m, b+96, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if u != 0 {
		goto l
	}
	goto j
b:
	return
m:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(h+b+31))) = uint8(w)
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 42
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	y = Fn27900(m, i, 9311850, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12062(m *base.Module, l0 int32) int32 {
	a := m.M
	var ad, b, ae, af, G, H, I, J, ag, ah, j, ai, K, h, q, L int32
	var r, N, s, O, t, P, u, Q, R, v, S, w, T, c, d, f int32
	var i, aj, x, k, l, y, U, z, V, W, A, n, o, B, X, Y int32
	var Z, C, p, D, aa, E, ab, ac, F, e, g, ak int32
	ad = m.G0
	b = ad - 512
	m.G0 = b
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(ae)
	af = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	G = *(*int32)(unsafe.Add(a, _consts[120]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = G
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = H
	I = *(*int32)(unsafe.Add(a, _consts[122]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = I
	J = int32(*(*uint16)(unsafe.Add(a, _consts[123])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = I
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(J)
	ag = *(*int32)(unsafe.Add(a, _consts[124]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = ag
	ah = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = H
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = G
	j = m.Gophper.Host_name(m, b+256, int32(255))
	a = m.M
	if j < 0 {
		goto e
	}
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(b+256+j))) = uint8(ai)
	K = j + 1
	if K != 0 {
		goto f
	}
g:
	h = l0 + 65
	q = 64
	if (h^b)&3 != 0 {
		goto h
	}
	if b&3 == 0 {
		goto i
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(L)
	if L == 0 {
		goto j
	}
	r = l0 + 66
	N = 63
	s = b + 1
	if s&3 == 0 {
		goto k
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(O)
	if O == 0 {
		e = N
		g = r
		goto a
	}
	t = l0 + 67
	P = 62
	u = b + 2
	if u&3 == 0 {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(Q)
	if Q == 0 {
		e = P
		g = t
		goto a
	}
	R = 3
	v = l0 + 68
	S = 61
	w = b + R
	if w&R == 0 {
		goto m
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(T)
	if T == 0 {
		e = S
		g = v
		goto a
	}
	c = 60
	d = l0 + 69
	f = b + 4
	i = 1
b:
	if i == 0 {
		F = d
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aj == 0 {
		goto n
	}
	if uint32(c) < 4 {
		n = c
		o = d
		B = f
		goto d
	}
	x = c
	k = d
	l = f
o:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	U = -2139062144
	if (16843008-y|y)&U != U {
		X = x
		Y = k
		Z = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	z = 4
	V = k + z
	W = l + z
	A = x - z
	if 3 < uint32(A) {
		x = A
		k = V
		l = W
		goto o
	}
	n = A
	o = V
	B = W
d:
	if n == 0 {
		F = o
		goto c
	}
	X = n
	Y = o
	Z = B
p:
	C = X
	p = Y
	D = Z
q:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aa)
	if aa == 0 {
		goto r
	}
	E = 1
	ab = p + E
	ac = C - E
	if ac != 0 {
		C = ac
		p = ab
		D = D + E
		goto q
	}
	F = ab
c:
	e = 0
	g = F
a:
	if e != 0 {
		goto s
	}
t:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+129)) = uint8(ak)
u:
	m.G0 = b + 512
	return 0
e:
	*(*int32)(unsafe.Add(a, _consts[38])) = 0 - j
	goto u
f:
	base.MemoryCopy(m, b, b+256, K)
	goto g
h:
	n = q
	o = h
	B = b
	goto d
i:
	c = q
	d = h
	f = b
	i = 1
	goto b
j:
	e = q
	g = h
	goto a
k:
	c = N
	d = r
	f = s
	i = 1
	goto b
l:
	c = P
	d = t
	f = u
	i = 1
	goto b
m:
	c = S
	d = v
	f = w
	i = 1
	goto b
n:
	e = c
	g = d
	goto a
r:
	e = C
	g = p
	goto a
s:
	base.MemoryFill(m, g, int32(0), e)
	goto t
}
func Fn12257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, U, f, D, E, g, j, o, p, V, W, X, F, Y, u, Z int32
	var G, aa, ab, H, ac, I, ad, v, k, J, b, K, w, ae, e, q int32
	var r, af, c, L, x, d, y, N, O, h, l, s, t, ag, ah, ai int32
	var P, aj, z, ak, Q, al, am, R, an, S, ao, A, n, T, ap, B int32
	var i int32
	C = 0
	U = m.G0
	f = U - 16
	m.G0 = f
	D = (C - l2&1) & 58
	E = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	if E < C {
		goto o
	}
	J = E & 255
	if D == J {
		i = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	b = J
p:
	K = 2
	w = int32(uint32(l2)>>(uint(K)%32)) & 1
	if l2&K != 0 {
		goto q
	}
	if w == 0 {
		goto r
	}
	switch b - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto s
	default:
	}
	if b == 32 {
		goto e
	}
s:
	if b <= 255 {
		goto t
	}
	r = 1
	af = Fn12241(m, b, 23246836)
	a = m.M
	if af != 0 {
		c = r
		goto a
	}
	if b == 12295 {
		c = r
		goto a
	}
	if uint32(b-19968) < 20902 {
		c = r
		goto a
	}
	if uint32(b-12321) < 9 {
		c = r
		goto a
	}
e:
	c = 0
a:
	L = c
u:
	if L == 0 {
		i = l0
		goto d
	}
v:
	x = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(l1) < uint32(x) {
		goto j
	}
	d = l0 + x
	y = l1 - x
w:
	N = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if 0 <= N {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	h = f + 12
	if d == 0 {
		goto k
	}
	if h == 0 {
		goto k
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	s = l & 255
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 <= l {
		goto y
	}
	if t < 2 {
		goto b
	}
	ag = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -65 < ag {
		goto b
	}
	if uint32(l) <= 4294967263 {
		goto z
	}
	if t == 2 {
		goto b
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -65 < ai {
		goto b
	}
	if uint32(l) <= 4294967279 {
		goto A
	}
	if uint32(t) < 4 {
		goto b
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < al {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 4
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	R = s<<18&1835008 | am&63<<12
	if uint32(R-1114112) < 4293918720 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	S = 63
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	n = an&S | ao&S<<6 | R
f:
	if n < 0 {
		i = d
		goto d
	}
	T = n
B:
	ap = Fn12258(m, T, w)
	a = m.M
	if ap == 0 {
		i = d
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(y) < uint32(B) {
		goto j
	}
	d = d + B
	y = y - B
	goto w
d:
	m.G0 = f + 16
	return i
o:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	g = f + 12
	if l0 == 0 {
		goto l
	}
	if g == 0 {
		goto l
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	o = j & 255
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 <= j {
		goto C
	}
	if p < 2 {
		goto c
	}
	V = int32(*(*int8)(unsafe.Add(a, uint32(l0)+1)))
	if -65 < V {
		goto c
	}
	if uint32(j) <= 4294967263 {
		goto D
	}
	if p == 2 {
		goto c
	}
	X = int32(*(*int8)(unsafe.Add(a, uint32(l0)+2)))
	if -65 < X {
		goto c
	}
	if uint32(j) <= 4294967279 {
		goto E
	}
	if uint32(p) < 4 {
		goto c
	}
	aa = int32(*(*int8)(unsafe.Add(a, uint32(l0)+3)))
	if -65 < aa {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	H = o<<18&1835008 | ab&63<<12
	if uint32(H-1114112) < 4293918720 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	I = 63
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	k = ac&I | ad&I<<6 | H
g:
	if 0 <= k {
		b = k
		goto p
	}
	i = l0
	goto d
h:
	k = v
	goto g
m:
	v = -1
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto m
l:
	if g == 0 {
		goto m
	}
	goto c
C:
	if p <= 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	k = o
	goto g
D:
	if uint32(j) < 4294967234 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 2
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	k = o<<6&1984 | W&63
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = 3
	F = o << 12 & 61440
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	u = F | Y&63<<6
	if uint32(u) < 2048 {
		goto c
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	G = u | Z&63
	if uint32(u) < 55296 {
		v = G
		goto h
	}
	if uint32(F) < 57344 {
		goto c
	}
	v = G
	goto h
q:
	ae = Fn12258(m, b, w)
	a = m.M
	if ae != 0 {
		goto v
	}
	i = l0
	goto d
r:
	switch b - 47 {
	case 0, 15:
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto F
	default:
	}
	if b == 32 {
		goto e
	}
F:
	e = 1
	if uint32(b&-33-65) < 26 {
		c = e
		goto a
	}
	if b == 58 {
		c = e
		goto a
	}
	if b == 95 {
		c = e
		goto a
	}
	if uint32(b-65536) < 917504 {
		c = e
		goto a
	}
	if uint32(b-65008) < 526 {
		c = e
		goto a
	}
	if uint32(b-63744) < 1232 {
		c = e
		goto a
	}
	if uint32(b-12289) < 43007 {
		c = e
		goto a
	}
	if uint32(b-11264) < 1008 {
		c = e
		goto a
	}
	if uint32(b-8304) < 288 {
		c = e
		goto a
	}
	if b&-2 == 8204 {
		c = e
		goto a
	}
	if uint32(b-895) < 7297 {
		c = e
		goto a
	}
	if uint32(b-880) < 14 {
		c = e
		goto a
	}
	if uint32(b-248) < 520 {
		c = e
		goto a
	}
	if uint32(b-192) < 23 {
		c = e
		goto a
	}
	if 31 <= uint32(b-216) {
		goto e
	}
	c = e
	goto a
t:
	q = 1
	if uint32(b-192) < 23 {
		c = q
		goto a
	}
	if uint32(b&-33-65) < 26 {
		c = q
		goto a
	}
	if 247 < b {
		c = q
		goto a
	}
	if uint32(b-216) < 31 {
		c = q
		goto a
	}
	L = base.B2i32(b == 95) | base.B2i32(b == 58)
	goto u
j:
	i = 0
	goto d
x:
	O = N & 255
	if D == O {
		i = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 1
	T = O
	goto B
i:
	n = A
	goto f
n:
	A = -1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto n
k:
	if h == 0 {
		goto n
	}
	goto b
y:
	if t <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	n = s
	goto f
z:
	if uint32(l) < 4294967234 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	n = s<<6&1984 | ah&63
	goto f
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	P = s << 12 & 61440
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	z = P | aj&63<<6
	if uint32(z) < 2048 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Q = z | ak&63
	if uint32(z) < 55296 {
		A = Q
		goto i
	}
	if uint32(P) < 57344 {
		goto b
	}
	A = Q
	goto i
}
func Fn12371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, y, b, h, i, z, e, j, k, l, n, o, p, q, r, A int32
	var B, C, g, D, f, s, E, t, u, v, w, F, x, G, H, I int32
	var J, K, L, N, O, P, c int32
	d = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if l0 == d {
		c = d
		goto b
	}
	if l2 != 0 {
		goto c
	}
	x = d
d:
	G = Fn12345(m, l0, x, l1, 2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[J].(func(*base.Module, int32))(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = G
b:
	m.G0 = b + 16
	return c
e:
	Fn12329(m, l0, 114, 8750976)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[O].(func(*base.Module, int32))(m, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	c = 0
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h != 0 {
		goto f
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	e = z
h:
	if l2 == 0 {
		goto i
	}
	j = Fn27955(m, l2)
	a = m.M
	k = 0
	if k < j {
		goto j
	}
	l = k
k:
	n = l
l:
	if n <= 2000 {
		goto m
	}
n:
	Fn12329(m, l0, 114, 8750976)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if i != 0 {
		e = i
		goto h
	}
	goto g
o:
	B = Fn12513(m, l2, e, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto p
	}
	if g == 0 {
		goto q
	}
	t = Fn27955(m, g)
	a = m.M
	u = 0
	if u < t {
		goto r
	}
	v = u
s:
	w = v
t:
	if 2000 < w {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = F
	goto d
i:
	n = 0
	goto l
j:
	l = j
	goto k
m:
	if e == 0 {
		goto u
	}
	o = Fn27955(m, e)
	a = m.M
	p = 0
	if p < o {
		goto v
	}
	q = p
w:
	r = q
x:
	if r < 2001 {
		goto o
	}
	goto n
u:
	r = 0
	goto x
v:
	q = o
	goto w
a:
	return 0
p:
	if B < 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	f = 0
	s = 1
	Fn12326(m, l0, s, 91, s, l2, f, f, f, 9312879, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = f
	goto b
y:
	Fn12324(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto b
q:
	w = 0
	goto t
r:
	v = t
	goto s
}
func Fn12394(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 8813
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 8814
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 8796
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8795
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = -554844497
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 8803
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8781
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 8801
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 8786
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 8785
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8784
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8783
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8782
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8790
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 8789
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8787
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 8802
	b = 8798
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 8797
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 8794
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 8793
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 8792
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 8791
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 8788
	c = 8779
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 8778
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 8800
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 8799
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b
	return
}
func Fn12588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, d int64
	var e, u, v, k, w, l, b, x, y, z, A, B, C, D, E, f int32
	var g, F, G, n, o, p, H, c, I, q, J, K, h, L, N, r int32
	var O, s, P, i, Q, R int32
	_, _, _, _ = y, C, J, R
	if l2&8 == 0 {
		goto c
	}
	j = Fn27723(m, l1)
	a = m.M
	e = Fn12034(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == -1 {
		goto h
	}
	b = Fn13307(m, e, 8990680)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	if b != 0 {
		goto j
	}
	f = 0
k:
	if f == 0 {
		goto f
	}
	if j < 0 {
		goto f
	}
	g = 0
	F = base.B2i32(l1 < g)
	if l1 < g {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[45]))
	if G <= l1 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[46]))
	if n == 0 {
		goto l
	}
	o = n + l1*20
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 <= p {
		c = p
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if H != 1 {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8
	d = -1
d:
	if 0 <= d {
		goto m
	}
f:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.B2i32(f == q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8832
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8833
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return q
c:
	h = Fn12034(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == -1 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, _consts[127]))
	i = m.T0[P].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8834
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8835
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	return 0
a:
	return 0
h:
	v = *(*int32)(unsafe.Add(a, _consts[38]))
	k = v - 2
	if uint32(k) <= 73 {
		goto p
	}
	l = 1500
q:
	return l
p:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[126]))))
	l = w
	goto q
i:
	y = Fn12021(m, e)
	a = m.M
	goto c
m:
	J = Fn13306(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z != 7247 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != 0 {
		goto e
	}
	C = Fn13312(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = base.B2i32(E == 1)
	goto k
b:
	I = Fn12000(m, c)
	a = m.M
	if I != 0 {
		goto r
	}
	t = Fn27710(m, c, j, g)
	a = m.M
	d = t
	goto d
g:
	if F == 0 {
		c = l1
		goto b
	}
	d = -1
	goto d
l:
	c = l1
	goto b
r:
	*(*int32)(unsafe.Add(a, _consts[38])) = 70
	d = -1
	goto d
n:
	N = *(*int32)(unsafe.Add(a, _consts[38]))
	r = N - 2
	if uint32(r) <= 73 {
		goto s
	}
	s = 1500
t:
	return s
s:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[126]))))
	s = O
	goto t
o:
	R = Fn12021(m, h)
	a = m.M
	return 2
}
func Fn12619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, i, g, j, k, l, n, o, h, p, q, r, s, z, A, f int32
	var c, t, u, B, C, D, E, v, F, G, d, H, I, J, w, K int32
	var L, e, N, O, P, x, Q, R, b, S, T int32
	_, _, _, _, _, _, _, _, _ = z, B, D, F, H, K, N, Q, S
	if l0 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if y != 0 {
		goto c
	}
	if l1 == 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if i == 0 {
		goto d
	}
	g = l1
	j = i
g:
	if 34 == j {
		goto h
	}
	k = g + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if l != 0 {
		g = k
		j = l
		goto g
	}
d:
	n = 0
i:
	if n != 0 {
		goto j
	}
	e = 9286291
	N = Fn12586(m, l0, 1, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if l1 == 0 {
		b = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if P != 0 {
		b = e
		goto a
	}
	x = Fn27955(m, l1)
	a = m.M
	if x <= 0 {
		b = e
		goto a
	}
	Q = Fn12586(m, l0, x, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	b = e
a:
	S = Fn12586(m, l0, 1, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
c:
	return
h:
	n = g
	goto i
j:
	if l1 == 0 {
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if o == 0 {
		goto e
	}
	h = l1
	p = o
k:
	if 39 == p {
		goto l
	}
	q = h + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r != 0 {
		h = q
		p = r
		goto k
	}
e:
	s = 0
m:
	if s != 0 {
		goto n
	}
	d = 9272111
	H = Fn12586(m, l0, 1, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if l1 == 0 {
		b = d
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		b = d
		goto a
	}
	w = Fn27955(m, l1)
	a = m.M
	if w <= 0 {
		b = d
		goto a
	}
	K = Fn12586(m, l0, w, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	b = d
	goto a
l:
	s = h
	goto m
n:
	z = Fn12586(m, l0, 1, 9286291)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	f = l1
o:
	c = 0
p:
	t = f + c
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u != 0 {
		goto q
	}
	v = 9286291
	if c == 0 {
		b = v
		goto a
	}
	F = Fn12586(m, l0, c, f)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		b = v
		goto a
	}
b:
	return
q:
	if u != 34 {
		c = c + 1
		goto p
	}
	if c != 0 {
		goto r
	}
f:
	D = Fn12586(m, l0, 6, 9155422)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	f = t + 1
	goto o
r:
	B = Fn12586(m, l0, c, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn12654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, b, i, d, s, t, u, v, j, k, l, n, o, p, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, q, L int32
	var N, e, O, f, P, Q, R, S, T, U, V, W, X, Y, Z, c int32
	var aa, g int32
	_, _, _, _, _, _, _ = u, z, C, G, J, T, Y
	h = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	if l1 != 0 {
		goto e
	}
	i = h
f:
	if i == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = Fn12618(m, t, 9298503)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k == 0 {
		goto h
	}
	l = Fn27955(m, k)
	a = m.M
	n = 0
	if n < l {
		goto i
	}
	o = n
j:
	p = o
k:
	if p <= 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = Fn12618(m, w, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = Fn12618(m, B, 9158226)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = Fn12618(m, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = Fn12618(m, I, 9284093)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = Fn12422(m, L, N, q)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if e != 0 {
		goto l
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Y = Fn12618(m, X, 9286291)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	g = q
d:
	m.G0 = b + 16
	return g
e:
	i = l0
	goto f
g:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	Fn12644(m, l1, d, 115, d, 9303953, b)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		g = h
		goto d
	}
a:
	return 0
h:
	p = 0
	goto k
i:
	o = l
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 2
	c = 0
	Fn12202(m, c, c, c, 21, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = 0
	goto d
l:
	f = Fn12651(m, e, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[Q].(func(*base.Module, int32))(m, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if f == 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	T = Fn12618(m, S, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[V].(func(*base.Module, int32))(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, o, g, j, d, w, k, x, p, y, z, q, r, h int32
	var A, s, B, t, i, e, f, l, C, D, E, n, F, G, H, c int32
	var I, J int32
	u = m.G0
	b = u - 112
	m.G0 = b
	Fn12395(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	if l0 == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryFill(m, b+16, int32(0), int32(96))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	if l4 != 0 {
		goto g
	}
	o = 9164328
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	if l3 != 0 {
		goto i
	}
	g = 32
j:
	j = *(*int32)(unsafe.Add(a, _consts[128]))
	if j == 0 {
		goto d
	}
	d = Fn27955(m, j)
	a = m.M
	if uint32(d-61) < 4294967236 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	w = base.I32_div_u_s(int32(60), d&255)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	k = 0
k:
	if d != 0 {
		goto l
	}
m:
	p = k + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if p < y {
		k = p
		goto k
	}
d:
	if g&1 != 0 {
		goto n
	}
o:
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	if z != 0 {
		goto p
	}
	q = g
q:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if l1 == 0 {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 0 {
		goto s
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	t = B
u:
	i = t
v:
	if i == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+56))
	f = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if e|f == 0 {
		c = -1
		goto a
	}
	if f != 0 {
		goto w
	}
x:
	if e != 0 {
		goto y
	}
f:
	c = 0
a:
	if c <= 0 {
		goto e
	}
	Fn12708(m, b+12, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
c:
	m.G0 = b + 112
	return
b:
	return
g:
	o = l4
	goto h
i:
	g = 33
	goto j
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	base.MemoryCopy(m, b+36+x*k, j, d)
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	goto o
p:
	q = g | 4
	goto q
e:
	Fn12709(m, b+12, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
r:
	i = 0
	goto v
s:
	h = r
z:
	A = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if A == 14 {
		t = h
		goto u
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if s != 0 {
		h = s
		goto z
	}
	goto t
w:
	l = 1
	C = Fn12625(m, f, 9074237)
	a = m.M
	if C != 0 {
		c = l
		goto a
	}
	D = Fn12625(m, f, 9074202)
	a = m.M
	if D != 0 {
		c = l
		goto a
	}
	E = Fn12625(m, f, 9074308)
	a = m.M
	if E != 0 {
		c = l
		goto a
	}
	goto x
y:
	n = 1
	F = Fn12625(m, e, 8875906)
	a = m.M
	if F != 0 {
		c = n
		goto a
	}
	G = Fn12625(m, e, 8875854)
	a = m.M
	if G != 0 {
		c = n
		goto a
	}
	H = Fn12625(m, e, 8876015)
	a = m.M
	if H != 0 {
		c = n
		goto a
	}
	goto f
	goto f
}
func Fn12767(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, n, o, e, f, r, g, s, t, u, b, j, v, w, h, p int32
	var x, y, z, q, A, k, l, B, C, i, D, E, F, G, H, I int32
	var c int32
	d = 0
	if l0 == d {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if n == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if o != 0 {
		goto f
	}
	e = n
g:
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 18 < uint32(f) {
		c = d
		goto a
	}
	if int32(1)<<(uint(f)%32)&408 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+40))
	c = I
a:
	return c
f:
	e = o
	goto g
h:
	if f != 2 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if s != 3 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+40))
	return u
i:
	if f != 18 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	return r
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if b == 0 {
		goto j
	}
	if b == 0 {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if w&7 != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h == 0 {
		goto d
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + (x - h)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(p)
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	q = z
k:
	Fn12420(m, q, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	l = 0
	if k == l {
		i = l
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if B&3 != 0 {
		i = l
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	i = C
e:
	if i != 0 {
		c = i
		goto a
	}
	Fn12732(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn12135(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = Fn12132(m, 50)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = G
	return 0
j:
	j = Fn12132(m, 50)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j
	if j != 0 {
		q = j
		goto k
	}
	c = d
	goto a
b:
	return 0
}
func Fn12774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, n, o, b, p, e, q, r, s, g, t, f, u, v, w int32
	var x, h, y, z, i, j, k, d int32
	c = 0
	if l0 == c {
		d = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l == 0 {
		goto c
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[127]))
	b = m.T0[o].(func(*base.Module, int32) int32)(m, 92)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if b == 0 {
		d = c
		goto a
	}
	e = 0
	base.MemoryFill(m, b+12, e, int32(80))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if q == e {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 0 < g {
		goto g
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	j = i
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	d = b
a:
	return d
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		d = c
		goto a
	}
	goto d
b:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	goto f
g:
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	f = m.T0[t].(func(*base.Module, int32) int32)(m, g<<3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = x << 3
	if h != 0 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = y + z<<2
	goto h
i:
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	return 0
j:
	base.MemoryFill(m, f, int32(0), h)
	goto k
}
func Fn13169(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var j, k, l, n, o, p, g, q, h float64
	var r, b, e, f, s, t, u, v, i, w, x, y, c, d, z, A int32
	var B, C, D, E, F int32
	if l1 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch r {
	case 0:
		goto e
	case 1, 9:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	default:
		h = float64(0)
	case 8:
		goto j
	}
k:
	return h
d:
	j = *(*float64)(unsafe.Add(a, _consts[130]))
	return j
j:
	q = *(*float64)(unsafe.Add(a, _consts[130]))
	h = q
	goto k
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if F != 0 {
		goto l
	}
	g = float64(0)
m:
	return g
h:
	p = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	return p
i:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = Fn13170(m, E)
	a = m.M
	return o
f:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f != 0 {
		goto n
	}
b:
	s = Fn12622(m, 9355702)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = s
o:
	if c == 0 {
		goto p
	}
	n = Fn13170(m, c)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return n
e:
	k = *(*float64)(unsafe.Add(a, _consts[130]))
	return k
n:
	if 2 <= e {
		goto q
	}
	i = f
r:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = Fn12456(m, w)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		c = x
		goto o
	}
a:
	return float64(0)
q:
	Fn13158(m, f, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = v
	goto r
p:
	if l0 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+132))
	A = *(*int32)(unsafe.Add(a, uint32(d)+128))
	Fn12202(m, z, 0, A, 12, d+136)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	l = *(*float64)(unsafe.Add(a, _consts[130]))
	return l
l:
	g = float64(1)
	goto m
}
func Fn13513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, e, f, b, q, r, s, g, h, i, t, u, j, c, v, w int32
	var x, k, l, n, y, z, o, A, B, C, d int32
	if l0 == 0 {
		return base.B2i32(l1 <= 0)
	}
	if 0 < l1 {
		d = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	switch e - 1 {
	case 0:
		d = e
		goto a
	case 1:
		goto b
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f == 3 {
		goto e
	}
	j = f
f:
	if j == 2 {
		goto g
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = z - 4
	if uint32(o) < 5 {
		goto i
	}
c:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A&2 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if B != 0 {
		goto b
	}
	return 6
a:
	return d
d:
	return 1
i:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[131]))))
	d = C
	goto a
b:
	return 5
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if q&1 != 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r&2 != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if s&4 != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = u
	goto f
j:
	return 2
k:
	return 3
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g == 3 {
		goto m
	}
	h = 5
n:
	if g == 2 {
		goto o
	}
	i = h
p:
	return i
m:
	h = 8
	goto n
o:
	i = 7
	goto p
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	v = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if v&2 != 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if w&1 != 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if x&4 != 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != 0 {
		goto c
	}
	goto h
q:
	return 3
r:
	return 2
s:
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k == 3 {
		goto t
	}
	l = 5
u:
	if k == 2 {
		goto v
	}
	n = l
w:
	return n
t:
	l = 8
	goto u
v:
	n = 7
	goto w
}
func Fn13597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, p, q, r, s, k, t, u, b, v, c, d, f, g, l int32
	var w, h, j, n, x, y, i int32
	e = 0
	if l1 == e {
		i = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if o == 0 {
		i = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q == 1) == 0 {
		i = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = Fn15738(m, s, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = Fn15737(m, u, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+796))
	if c == 0 {
		h = b
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if d == 0 {
		h = b
		goto c
	}
	f = l0 + 32
	g = l0 + 36
	if g == c {
		goto h
	}
	if d == f {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+792)) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+796)) = c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+796)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+788)) = 0
	h = b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+664)) = 1
	j = h
j:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n != 0 {
		goto k
	}
e:
	Fn13588(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = base.B2i32(j != 0)
b:
	return i
f:
	j = e
	goto j
a:
	return 0
g:
	h = 0
	goto c
h:
	if d != f {
		*(*int32)(unsafe.Add(a, uint32(d)+796)) = g
		*(*int32)(unsafe.Add(a, uint32(g))) = d
		goto d
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+792)) = f
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto d
k:
	m.T0[n].(func(*base.Module, int32, int32))(m, l0, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, k, l, n, d, o, e, f, p, q, r, s, t int32
	var g, h, u, v int32
	if l1 == -1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if s != 12 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if t != 50 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+64))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[h].(func(*base.Module, int32, int32))(m, u, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	return 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if i&-2 != 50 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[c].(func(*base.Module, int32, int32))(m, j, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if l != 3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 7
	return 1
b:
	return 0
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l1 != 0 {
		goto g
	}
	if d != 50 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2720))
	if e == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if f == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2728))
	m.T0[f].(func(*base.Module, int32, int32))(m, p, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	if l1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if r != 3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = 7
	return 1
g:
	if d&-2 != 50 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if o != 4 {
		goto h
	}
	goto a
	goto a
}
func Fn14001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, p, q, r, s, g, t, u, v, k, c, e, w, x, y int32
	var b, h, z, A, B, C, D, l, E, n, F, G, H, I, i, J int32
	var K, L, j, N, f int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = Fn15871(m, l2, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto f
	}
	if l1 == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if u&2 != 0 {
		goto c
	}
	if l1 == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = v
h:
	if k <= 0 {
		goto c
	}
	c = 0
i:
	e = 0
	if l1 == e {
		b = e
		goto d
	}
	if c < 0 {
		b = e
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w <= c {
		b = e
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x+c<<2)))
	b = y
d:
	if b == 0 {
		goto b
	}
	h = Fn16986(m, b, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if h < 0 {
		goto b
	}
	A = Fn15869(m, l2, h, d+12, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = Fn16986(m, b, d+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != h {
		goto b
	}
	l = c + 1
	if l1 == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = E
k:
	if l < n {
		c = l
		goto i
	}
c:
	F = Fn15872(m, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		f = 1
		goto e
	}
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2783, 8546707)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = 0
	Fn13931(m, l0, 80, 786691, i, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = i
e:
	m.G0 = d + 16
	return f
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2759, 8546707)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 80, 786691, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = g
	goto e
b:
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8987079, 2776, 8546707)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = 0
	Fn13931(m, l0, 80, 786691, j, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = j
	goto e
g:
	k = -1
	goto h
j:
	n = -1
	goto k
}
func Fn14097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, c, h, p, q, b, r, s, t, i, u, j, v, k, l, e int32
	var w, x, y, z, n, A, f, B, C, D, g, E, F, G, d int32
	o = m.G0
	c = o - 16
	m.G0 = c
	h = Fn14096(m, 0, l0, l1, l2, l3, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		d = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	b = Fn14112(m, 0, c+12, l2, 23328568)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	if b == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	i = t
e:
	if i == 6 {
		goto f
	}
	if b == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	j = u
h:
	if j == 4 {
		goto i
	}
	if b == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	k = v
k:
	if k != 3 {
		goto l
	}
	l = 0
	e = Fn14101(m, c+12, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn16460(m, b, 9395)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto m
	}
	f = Fn15415(m, e, l3, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14103(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f == 0 {
		d = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if l0 != 0 {
		goto n
	}
o:
	d = f
b:
	m.G0 = c + 16
	return d
a:
	return 0
c:
	Fn16460(m, b, 9395)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn14095(m, g, l0, l1, l2, l3, l4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = F
	goto b
d:
	i = -1
	goto e
f:
	g = 116
	goto c
g:
	j = -1
	goto h
i:
	g = 408
	goto c
j:
	k = -1
	goto k
l:
	g = 6
	goto c
m:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8977907, 210, 8412705)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 13, 167, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = l
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	goto o
}
func Fn14408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, g, f, b, o, h, c, d, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, i, e int32
	var j, k, l int64
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(n == 1) == 0 {
		e = 0
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		e = g
		goto b
	}
	f = 0
	b = Fn15838(m, 76, 8975389, 231)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		e = f
		goto b
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	c = b + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	d = b + 40
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	p = Fn14406(m, b, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(w == 1) == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	i = b
g:
	e = i
b:
	return e
a:
	return 0
d:
	Fn14337(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14337(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14337(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if u&1 == 0 {
		e = f
		goto b
	}
	Fn15841(m, b, 8975389, 257)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
e:
	Fn14337(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14337(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14337(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if A&1 == 0 {
		e = f
		goto b
	}
	Fn15841(m, b, 8975389, 257)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
f:
	Fn14337(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14337(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14337(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if G&1 != 0 {
		goto h
	}
c:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = I
	goto g
h:
	Fn15841(m, b, 8975389, 257)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, c, b, aA, aB, h, i, bg, H, bh, bi, bj, bk, bl, I, aC int32
	var aD, aE, J, bm, aF, aG, bn, K, bo, L, N, aH, bp, bq, br, bs int32
	var bt, j, k, bu, O, bv, bw, bx, by, bz, P, aI, aJ, aK, Q, bA int32
	var aL, aM, bB, R, bC, S, T, aN, bD, bE, bF, bG, l, r, U, aO int32
	var aP, bH, V, bI, d, n, bJ, W, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var X, s, Y, t, bS, bT, bU, bV, u, Z, bW, bX, bY, bZ, b0, b1 int32
	var aQ, b2, b3, e, o, b4, aa, b5, b6, b7, b8, b9, ca, cb, cc, ab int32
	var v, ac, w, cd, ce, cf, cg, x, ad, ch, ci, cj, ck, cl, cm, aR int32
	var cn, co, f, p, cp, ae, cq, cr, cs, ct, cu, cv, cw, cx, af, y int32
	var ag, z, cy, cz, cA, cB, A, ah, cC, cD, cE, cF, cG, cH, aS, cI int32
	var cJ, cK, g, q, cL, ai, cM, cN, cO, cP, cQ, cR, cS, cT, aj, B int32
	var ak, C, cU, cV, cW, cX, D, al, cY, cZ, c0, c1, c2, c3 int32
	var c4, am, c5, el, c6, em, an, c7, en, c8, eo, c9, da, db, E, dc int64
	var ep, dd, de, df, eq, dg, er, ao, dh, es, di, et, dj, dk, ap, dl int64
	var eu, dm, ev, aq, dn, ew, do, ex, dp, aT, dq, F, dr, ey, ds, aU int64
	var dt, ez, du, eA, ar, dv, eB, dw, eC, dx, dy, aV, dz, as, dA, eD int64
	var eE, dB, eF, eG, at, dC, eH, eI, dD, eJ, eK, dE, aW, aX, aY, eL int64
	var eM, dF, aZ, dG, eN, eO, dH, eP, dI, eQ, dJ, dK, a0, dL, au, dM int64
	var eR, eS, dN, eT, eU, av, dO, eV, eW, dP, eX, eY, dQ, a1, a2, a3 int64
	var eZ, e0, dR, a4, dS, e1, e2, dT, e3, dU, e4, dV, dW, a5, dX, aw int64
	var dY, e5, e6, dZ, e7, e8, ax, d0, e9, fa, d1, fb, fc, d2, a6, a7 int64
	var a8, fd, fe, d3, a9, d4, ff, fg, d5, fh, d6, fi, d7, d8, ba, d9 int64
	var ay, ea, fj, fk, eb, fl, fm, az, ec, fn, fo, ed, fp, fq, ee, bb int64
	var bc, bd, fr, fs, ef, be, eg, ft, fu, eh, fv, ei, fw, ej, ek, bf int64
	if l4 <= l2 {
		goto h
	}
	G = l2
	c = l3
	b = l4
	aA = l1
i:
	if G <= 0 {
		goto j
	}
	bs = l0 + b<<2
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	dk = 0
	if b <= 0 {
		goto k
	}
	if 4 <= uint32(b) {
		goto l
	}
	aI = l0
	aJ = c
	aK = b
	dq = dk
m:
	F = base.I64_extend_i32_u(bt)
	Q = 0
	dr = dq
	bA = aK
n:
	ey = int64(*(*uint32)(unsafe.Add(a, uint32(aJ+Q))))
	ds = ey*F + dr
	*(*uint32)(unsafe.Add(a, uint32(aI+Q))) = uint32(ds)
	aL = Q + 4
	aU = int64(uint64(ds) >> 32)
	aM = bA - 1
	if aM != 0 {
		Q = aL
		dr = aU
		bA = aM
		goto n
	}
	if uint32(aK) < 4 {
		aV = aU
		goto c
	}
	bB = 0
	R = bB
	bC = bB
	dt = aU
o:
	S = R + (aI + aL)
	T = R + (aJ + aL)
	ez = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	du = ez*F + dt
	*(*uint32)(unsafe.Add(a, uint32(S))) = uint32(du)
	aN = 4
	eA = int64(*(*uint32)(unsafe.Add(a, uint32(T+aN))))
	ar = 32
	dv = eA*F + int64(uint64(du)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(S+aN))) = uint32(dv)
	bD = 8
	eB = int64(*(*uint32)(unsafe.Add(a, uint32(T+bD))))
	dw = eB*F + int64(uint64(dv)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(S+bD))) = uint32(dw)
	bE = 12
	eC = int64(*(*uint32)(unsafe.Add(a, uint32(T+bE))))
	dx = eC*F + int64(uint64(dw)>>(uint(ar)%64))
	*(*uint32)(unsafe.Add(a, uint32(S+bE))) = uint32(dx)
	dy = int64(uint64(dx) >> (uint(ar) % 64))
	bF = bC + aN
	if aM != bF {
		R = R + 16
		bC = bF
		dt = dy
		goto o
	}
	aV = dy
c:
	bG = base.I32_wrap_i64(aV)
p:
	*(*int32)(unsafe.Add(a, uint32(bs))) = bG
	if G == 1 {
		goto a
	}
	l = G
	r = 0
q:
	U = r + bs
	aO = 4
	aP = l0 + r
	bH = aP + aO
	V = r + aA
	bI = *(*int32)(unsafe.Add(a, uint32(V+aO)))
	dz = 0
	if b <= 0 {
		goto r
	}
	if 4 <= uint32(b) {
		goto s
	}
	s = bH
	Y = c
	t = b
	aX = dz
t:
	aY = base.I64_extend_i32_u(bI)
	if t&1 != 0 {
		goto u
	}
	bT = s
	bU = Y
	aZ = aX
	bV = t
v:
	if t == 1 {
		a0 = aZ
		goto d
	}
	u = bT
	Z = bU
	dG = aZ
	bW = bV
w:
	eN = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	eO = int64(*(*uint32)(unsafe.Add(a, uint32(Z))))
	dH = dG + eN + eO*aY
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(dH)
	bX = 4
	bY = u + bX
	eP = int64(*(*uint32)(unsafe.Add(a, uint32(bY))))
	dI = 32
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(Z+bX))))
	dJ = eP + int64(uint64(dH)>>(uint(dI)%64)) + eQ*aY
	*(*uint32)(unsafe.Add(a, uint32(bY))) = uint32(dJ)
	dK = int64(uint64(dJ) >> (uint(dI) % 64))
	bZ = 8
	b0 = bW - 2
	if b0 != 0 {
		u = u + bZ
		Z = Z + bZ
		dG = dK
		bW = b0
		goto w
	}
	a0 = dK
d:
	b1 = base.I32_wrap_i64(a0)
x:
	*(*int32)(unsafe.Add(a, uint32(U+aO))) = b1
	if l == 2 {
		goto a
	}
	aQ = 8
	b2 = aP + aQ
	b3 = *(*int32)(unsafe.Add(a, uint32(V+aQ)))
	dL = 0
	if b <= 0 {
		goto y
	}
	if 4 <= uint32(b) {
		goto z
	}
	v = b2
	ac = c
	w = b
	a2 = dL
A:
	a3 = base.I64_extend_i32_u(b3)
	if w&1 != 0 {
		goto B
	}
	ce = v
	cf = ac
	a4 = a2
	cg = w
C:
	if w == 1 {
		a5 = a4
		goto e
	}
	x = ce
	ad = cf
	dS = a4
	ch = cg
D:
	e1 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	e2 = int64(*(*uint32)(unsafe.Add(a, uint32(ad))))
	dT = dS + e1 + e2*a3
	*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(dT)
	ci = 4
	cj = x + ci
	e3 = int64(*(*uint32)(unsafe.Add(a, uint32(cj))))
	dU = 32
	e4 = int64(*(*uint32)(unsafe.Add(a, uint32(ad+ci))))
	dV = e3 + int64(uint64(dT)>>(uint(dU)%64)) + e4*a3
	*(*uint32)(unsafe.Add(a, uint32(cj))) = uint32(dV)
	dW = int64(uint64(dV) >> (uint(dU) % 64))
	ck = 8
	cl = ch - 2
	if cl != 0 {
		x = x + ck
		ad = ad + ck
		dS = dW
		ch = cl
		goto D
	}
	a5 = dW
e:
	cm = base.I32_wrap_i64(a5)
E:
	*(*int32)(unsafe.Add(a, uint32(U+aQ))) = cm
	if uint32(l) < 4 {
		goto a
	}
	aR = 12
	cn = aP + aR
	co = *(*int32)(unsafe.Add(a, uint32(V+aR)))
	dX = 0
	if b <= 0 {
		goto F
	}
	if 4 <= uint32(b) {
		goto G
	}
	y = cn
	ag = c
	z = b
	a7 = dX
H:
	a8 = base.I64_extend_i32_u(co)
	if z&1 != 0 {
		goto I
	}
	cz = y
	cA = ag
	a9 = a7
	cB = z
J:
	if z == 1 {
		ba = a9
		goto f
	}
	A = cz
	ah = cA
	d4 = a9
	cC = cB
K:
	ff = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	fg = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	d5 = d4 + ff + fg*a8
	*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(d5)
	cD = 4
	cE = A + cD
	fh = int64(*(*uint32)(unsafe.Add(a, uint32(cE))))
	d6 = 32
	fi = int64(*(*uint32)(unsafe.Add(a, uint32(ah+cD))))
	d7 = fh + int64(uint64(d5)>>(uint(d6)%64)) + fi*a8
	*(*uint32)(unsafe.Add(a, uint32(cE))) = uint32(d7)
	d8 = int64(uint64(d7) >> (uint(d6) % 64))
	cF = 8
	cG = cC - 2
	if cG != 0 {
		A = A + cF
		ah = ah + cF
		d4 = d8
		cC = cG
		goto K
	}
	ba = d8
f:
	cH = base.I32_wrap_i64(ba)
L:
	*(*int32)(unsafe.Add(a, uint32(U+aR))) = cH
	if l == 4 {
		goto a
	}
	aS = 16
	cI = r + aS
	cJ = cI + l0
	cK = *(*int32)(unsafe.Add(a, uint32(V+aS)))
	d9 = 0
	if b <= 0 {
		goto M
	}
	if 4 <= uint32(b) {
		goto N
	}
	B = cJ
	ak = c
	C = b
	bc = d9
O:
	bd = base.I64_extend_i32_u(cK)
	if C&1 != 0 {
		goto P
	}
	cV = B
	cW = ak
	be = bc
	cX = C
Q:
	if C == 1 {
		bf = be
		goto g
	}
	D = cV
	al = cW
	eg = be
	cY = cX
R:
	ft = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	fu = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	eh = eg + ft + fu*bd
	*(*uint32)(unsafe.Add(a, uint32(D))) = uint32(eh)
	cZ = 4
	c0 = D + cZ
	fv = int64(*(*uint32)(unsafe.Add(a, uint32(c0))))
	ei = 32
	fw = int64(*(*uint32)(unsafe.Add(a, uint32(al+cZ))))
	ej = fv + int64(uint64(eh)>>(uint(ei)%64)) + fw*bd
	*(*uint32)(unsafe.Add(a, uint32(c0))) = uint32(ej)
	ek = int64(uint64(ej) >> (uint(ei) % 64))
	c1 = 8
	c2 = cY - 2
	if c2 != 0 {
		D = D + c1
		al = al + c1
		eg = ek
		cY = c2
		goto R
	}
	bf = ek
g:
	c3 = base.I32_wrap_i64(bf)
S:
	*(*int32)(unsafe.Add(a, uint32(U+aS))) = c3
	if 5 < uint32(l) {
		l = l - 4
		r = cI
		goto q
	}
a:
	return
h:
	G = l4
	c = l1
	b = l2
	aA = l3
	goto i
j:
	aB = 0
	c4 = 0
	if b <= aB {
		goto b
	}
	if 4 <= uint32(b) {
		goto T
	}
	aC = l0
	aD = c
	aE = b
	db = c4
U:
	E = base.I64_extend_i32_u(aB)
	J = 0
	dc = db
	bm = aE
V:
	ep = int64(*(*uint32)(unsafe.Add(a, uint32(aD+J))))
	dd = ep*E + dc
	*(*uint32)(unsafe.Add(a, uint32(aC+J))) = uint32(dd)
	aF = J + 4
	de = int64(uint64(dd) >> 32)
	aG = bm - 1
	if aG != 0 {
		J = aF
		dc = de
		bm = aG
		goto V
	}
	if uint32(aE) < 4 {
		goto b
	}
	bn = 0
	K = bn
	bo = bn
	df = de
W:
	L = K + (aC + aF)
	N = K + (aD + aF)
	eq = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	dg = eq*E + df
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(dg)
	aH = 4
	er = int64(*(*uint32)(unsafe.Add(a, uint32(N+aH))))
	ao = 32
	dh = er*E + int64(uint64(dg)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(L+aH))) = uint32(dh)
	bp = 8
	es = int64(*(*uint32)(unsafe.Add(a, uint32(N+bp))))
	di = es*E + int64(uint64(dh)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(L+bp))) = uint32(di)
	bq = 12
	et = int64(*(*uint32)(unsafe.Add(a, uint32(N+bq))))
	dj = et*E + int64(uint64(di)>>(uint(ao)%64))
	*(*uint32)(unsafe.Add(a, uint32(L+bq))) = uint32(dj)
	br = bo + aH
	if aG != br {
		K = K + 16
		bo = br
		df = int64(uint64(dj) >> (uint(ao) % 64))
		goto W
	}
b:
	return
T:
	am = base.I64_extend_i32_u(aB)
	h = l0
	i = c
	bg = b
	c5 = c4
X:
	el = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	c6 = el*am + c5
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(c6)
	H = 4
	em = int64(*(*uint32)(unsafe.Add(a, uint32(i+H))))
	an = 32
	c7 = em*am + int64(uint64(c6)>>(uint(an)%64))
	*(*uint32)(unsafe.Add(a, uint32(h+H))) = uint32(c7)
	bh = 8
	en = int64(*(*uint32)(unsafe.Add(a, uint32(i+bh))))
	c8 = en*am + int64(uint64(c7)>>(uint(an)%64))
	*(*uint32)(unsafe.Add(a, uint32(h+bh))) = uint32(c8)
	bi = 12
	eo = int64(*(*uint32)(unsafe.Add(a, uint32(i+bi))))
	c9 = eo*am + int64(uint64(c8)>>(uint(an)%64))
	*(*uint32)(unsafe.Add(a, uint32(h+bi))) = uint32(c9)
	da = int64(uint64(c9) >> (uint(an) % 64))
	bj = 16
	bk = h + bj
	bl = i + bj
	I = bg - H
	if uint32(H) <= uint32(I) {
		h = bk
		i = bl
		bg = I
		c5 = da
		goto X
	}
	if I == 0 {
		goto b
	}
	aC = bk
	aD = bl
	aE = I
	db = da
	goto U
k:
	bG = 0
	goto p
l:
	ap = base.I64_extend_i32_u(bt)
	j = l0
	k = c
	bu = b
	dl = dk
Y:
	eu = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	dm = eu*ap + dl
	*(*uint32)(unsafe.Add(a, uint32(j))) = uint32(dm)
	O = 4
	ev = int64(*(*uint32)(unsafe.Add(a, uint32(k+O))))
	aq = 32
	dn = ev*ap + int64(uint64(dm)>>(uint(aq)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+O))) = uint32(dn)
	bv = 8
	ew = int64(*(*uint32)(unsafe.Add(a, uint32(k+bv))))
	do = ew*ap + int64(uint64(dn)>>(uint(aq)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+bv))) = uint32(do)
	bw = 12
	ex = int64(*(*uint32)(unsafe.Add(a, uint32(k+bw))))
	dp = ex*ap + int64(uint64(do)>>(uint(aq)%64))
	*(*uint32)(unsafe.Add(a, uint32(j+bw))) = uint32(dp)
	aT = int64(uint64(dp) >> (uint(aq) % 64))
	bx = 16
	by = j + bx
	bz = k + bx
	P = bu - O
	if uint32(O) <= uint32(P) {
		j = by
		k = bz
		bu = P
		dl = aT
		goto Y
	}
	if P == 0 {
		aV = aT
		goto c
	}
	aI = by
	aJ = bz
	aK = P
	dq = aT
	goto m
r:
	b1 = 0
	goto x
s:
	as = base.I64_extend_i32_u(bI)
	d = bH
	n = c
	bJ = b
	dA = dz
Z:
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	eE = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	dB = dA + eD + eE*as
	*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(dB)
	W = 4
	bK = d + W
	eF = int64(*(*uint32)(unsafe.Add(a, uint32(bK))))
	eG = int64(*(*uint32)(unsafe.Add(a, uint32(n+W))))
	at = 32
	dC = eF + eG*as + int64(uint64(dB)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(bK))) = uint32(dC)
	bL = 8
	bM = d + bL
	eH = int64(*(*uint32)(unsafe.Add(a, uint32(bM))))
	eI = int64(*(*uint32)(unsafe.Add(a, uint32(n+bL))))
	dD = eH + eI*as + int64(uint64(dC)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(bM))) = uint32(dD)
	bN = 12
	bO = d + bN
	eJ = int64(*(*uint32)(unsafe.Add(a, uint32(bO))))
	eK = int64(*(*uint32)(unsafe.Add(a, uint32(n+bN))))
	dE = eJ + eK*as + int64(uint64(dD)>>(uint(at)%64))
	*(*uint32)(unsafe.Add(a, uint32(bO))) = uint32(dE)
	aW = int64(uint64(dE) >> (uint(at) % 64))
	bP = 16
	bQ = d + bP
	bR = n + bP
	X = bJ - W
	if uint32(W) <= uint32(X) {
		d = bQ
		n = bR
		bJ = X
		dA = aW
		goto Z
	}
	if X == 0 {
		a0 = aW
		goto d
	}
	s = bQ
	Y = bR
	t = X
	aX = aW
	goto t
u:
	eL = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	eM = int64(*(*uint32)(unsafe.Add(a, uint32(Y))))
	dF = aX + eL + eM*aY
	*(*uint32)(unsafe.Add(a, uint32(s))) = uint32(dF)
	bS = 4
	bT = s + bS
	bU = Y + bS
	aZ = int64(uint64(dF) >> 32)
	bV = t - 1
	goto v
y:
	cm = 0
	goto E
z:
	au = base.I64_extend_i32_u(b3)
	e = b2
	o = c
	b4 = b
	dM = dL
aa:
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(e))))
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	dN = dM + eR + eS*au
	*(*uint32)(unsafe.Add(a, uint32(e))) = uint32(dN)
	aa = 4
	b5 = e + aa
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(b5))))
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(o+aa))))
	av = 32
	dO = eT + eU*au + int64(uint64(dN)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(b5))) = uint32(dO)
	b6 = 8
	b7 = e + b6
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(b7))))
	eW = int64(*(*uint32)(unsafe.Add(a, uint32(o+b6))))
	dP = eV + eW*au + int64(uint64(dO)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(b7))) = uint32(dP)
	b8 = 12
	b9 = e + b8
	eX = int64(*(*uint32)(unsafe.Add(a, uint32(b9))))
	eY = int64(*(*uint32)(unsafe.Add(a, uint32(o+b8))))
	dQ = eX + eY*au + int64(uint64(dP)>>(uint(av)%64))
	*(*uint32)(unsafe.Add(a, uint32(b9))) = uint32(dQ)
	a1 = int64(uint64(dQ) >> (uint(av) % 64))
	ca = 16
	cb = e + ca
	cc = o + ca
	ab = b4 - aa
	if uint32(aa) <= uint32(ab) {
		e = cb
		o = cc
		b4 = ab
		dM = a1
		goto aa
	}
	if ab == 0 {
		a5 = a1
		goto e
	}
	v = cb
	ac = cc
	w = ab
	a2 = a1
	goto A
B:
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
	e0 = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	dR = a2 + eZ + e0*a3
	*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(dR)
	cd = 4
	ce = v + cd
	cf = ac + cd
	a4 = int64(uint64(dR) >> 32)
	cg = w - 1
	goto C
F:
	cH = 0
	goto L
G:
	aw = base.I64_extend_i32_u(co)
	f = cn
	p = c
	cp = b
	dY = dX
ab:
	e5 = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	e6 = int64(*(*uint32)(unsafe.Add(a, uint32(p))))
	dZ = dY + e5 + e6*aw
	*(*uint32)(unsafe.Add(a, uint32(f))) = uint32(dZ)
	ae = 4
	cq = f + ae
	e7 = int64(*(*uint32)(unsafe.Add(a, uint32(cq))))
	e8 = int64(*(*uint32)(unsafe.Add(a, uint32(p+ae))))
	ax = 32
	d0 = e7 + e8*aw + int64(uint64(dZ)>>(uint(ax)%64))
	*(*uint32)(unsafe.Add(a, uint32(cq))) = uint32(d0)
	cr = 8
	cs = f + cr
	e9 = int64(*(*uint32)(unsafe.Add(a, uint32(cs))))
	fa = int64(*(*uint32)(unsafe.Add(a, uint32(p+cr))))
	d1 = e9 + fa*aw + int64(uint64(d0)>>(uint(ax)%64))
	*(*uint32)(unsafe.Add(a, uint32(cs))) = uint32(d1)
	ct = 12
	cu = f + ct
	fb = int64(*(*uint32)(unsafe.Add(a, uint32(cu))))
	fc = int64(*(*uint32)(unsafe.Add(a, uint32(p+ct))))
	d2 = fb + fc*aw + int64(uint64(d1)>>(uint(ax)%64))
	*(*uint32)(unsafe.Add(a, uint32(cu))) = uint32(d2)
	a6 = int64(uint64(d2) >> (uint(ax) % 64))
	cv = 16
	cw = f + cv
	cx = p + cv
	af = cp - ae
	if uint32(ae) <= uint32(af) {
		f = cw
		p = cx
		cp = af
		dY = a6
		goto ab
	}
	if af == 0 {
		ba = a6
		goto f
	}
	y = cw
	ag = cx
	z = af
	a7 = a6
	goto H
I:
	fd = int64(*(*uint32)(unsafe.Add(a, uint32(y))))
	fe = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	d3 = a7 + fd + fe*a8
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(d3)
	cy = 4
	cz = y + cy
	cA = ag + cy
	a9 = int64(uint64(d3) >> 32)
	cB = z - 1
	goto J
M:
	c3 = 0
	goto S
N:
	ay = base.I64_extend_i32_u(cK)
	g = cJ
	q = c
	cL = b
	ea = d9
ac:
	fj = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	fk = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	eb = ea + fj + fk*ay
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(eb)
	ai = 4
	cM = g + ai
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(cM))))
	fm = int64(*(*uint32)(unsafe.Add(a, uint32(q+ai))))
	az = 32
	ec = fl + fm*ay + int64(uint64(eb)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(cM))) = uint32(ec)
	cN = 8
	cO = g + cN
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(cO))))
	fo = int64(*(*uint32)(unsafe.Add(a, uint32(q+cN))))
	ed = fn + fo*ay + int64(uint64(ec)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(cO))) = uint32(ed)
	cP = 12
	cQ = g + cP
	fp = int64(*(*uint32)(unsafe.Add(a, uint32(cQ))))
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(q+cP))))
	ee = fp + fq*ay + int64(uint64(ed)>>(uint(az)%64))
	*(*uint32)(unsafe.Add(a, uint32(cQ))) = uint32(ee)
	bb = int64(uint64(ee) >> (uint(az) % 64))
	cR = 16
	cS = g + cR
	cT = q + cR
	aj = cL - ai
	if uint32(ai) <= uint32(aj) {
		g = cS
		q = cT
		cL = aj
		ea = bb
		goto ac
	}
	if aj == 0 {
		bf = bb
		goto g
	}
	B = cS
	ak = cT
	C = aj
	bc = bb
	goto O
P:
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
	fs = int64(*(*uint32)(unsafe.Add(a, uint32(ak))))
	ef = bc + fr + fs*bd
	*(*uint32)(unsafe.Add(a, uint32(B))) = uint32(ef)
	cU = 4
	cV = B + cU
	cW = ak + cU
	be = int64(uint64(ef) >> 32)
	cX = C - 1
	goto Q
}
func Fn14505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, B, p, i, q, j, r, s, t, g, e, C, u, v, k int32
	var w, l, x, y, z, f, b, D, c, E, n, o, F, G, H, A int32
	h = 0
	if l0 == h {
		g = h
		goto b
	}
	d = Fn15852(m, l0, 8985010, 893)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p == 0 {
		g = d
		goto b
	}
	i = d
	q = p
f:
	j = base.I32_extend8_s(q)
	if uint32(j-65) < 26 {
		goto g
	}
	r = j
h:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(r)
	s = i + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t != 0 {
		i = s
		q = t
		goto f
	}
	g = d
b:
	if l1 == 0 {
		f = h
		goto c
	}
	e = Fn15852(m, l1, 8985010, 899)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		goto i
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if v == 0 {
		f = e
		goto c
	}
	k = e
	w = v
j:
	l = base.I32_extend8_s(w)
	if uint32(l-65) < 26 {
		goto k
	}
	x = l
l:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(x)
	y = k + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if z != 0 {
		k = y
		w = z
		goto j
	}
	f = e
c:
	b = Fn15838(m, 12, 8985010, 904)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn16447(m, 9543)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if c != 0 {
		goto n
	}
o:
	if c != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if c != 0 {
		A = b
		goto r
	}
	n = b
	o = f
d:
	Fn15841(m, g, 8985010, 914)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15841(m, o, 8985010, 915)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15841(m, n, 8985010, 916)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	A = 0
r:
	return A
a:
	return 0
g:
	r = j ^ 32
	goto h
i:
	u = 0
	n = u
	o = u
	goto d
k:
	x = l ^ 32
	goto l
m:
	n = 0
	o = f
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 9544
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9541
	goto q
}
func Fn14567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, v, k, w, x, l, y, z, n, A, B, C, o, f, p, D int32
	var g, h, E, e, j, i, F, G, H, b, I, q, r, J, K, L int32
	var N, O, P, s, t, u, c int32
	d = 0
	if l1 == d {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = Fn16077(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	switch k - 22 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if k == 1059 {
		goto i
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8986778, 590, 8552385)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 46, 152, n, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	return c
c:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	g = D
k:
	h = Fn16445(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if h == 0 {
		c = d
		goto b
	}
	if g <= 0 {
		c = 1
		goto b
	}
	e = 0
n:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 0
	if j == i {
		b = i
		goto d
	}
	if e < 0 {
		b = i
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F <= e {
		b = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+e<<2)))
	b = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = r + 1
	if 0 < r {
		goto o
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn16460(m, O, 221)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	return s
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if o == 0 {
		c = d
		goto b
	}
	f = o + 4
	goto c
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = B + 16
	goto c
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if l == 0 {
		c = d
		goto b
	}
	f = l + 4
	goto c
a:
	return 0
j:
	g = -1
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 9550
	goto m
p:
	c = t
	goto b
e:
	t = 1
	u = e + t
	if g != u {
		e = u
		goto n
	}
	goto p
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = Fn16457(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto e
	}
	goto f
	goto f
}
func Fn14662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, b, p, q, r, s, g, t, h, u, v int32
	var w, x, i, y, z, c, d, A, B, j, C, D int32
	if l0 == 0 {
		goto d
	}
	b = l0
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if p != 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if q != 0 {
		goto h
	}
	h = Fn15852(m, l1, 8987018, 238)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		goto i
	}
j:
	c = 134
	d = 112
b:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8987018, c, 8937045)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 37, d, j, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l0 == 0 {
		goto k
	}
c:
	return 0
d:
	e = Fn14660(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	b = e
	goto e
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8987018, 112, 8937045)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 37, 524325, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	c = 125
	d = 110
	goto b
g:
	c = 139
	d = 111
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn15841(m, v, 8987018, 241)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if i == 0 {
		goto m
	}
	y = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto n
	}
	c = 147
	d = 103
	goto b
h:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8987018, 234, 8823127)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 37, 110, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto j
m:
	c = 143
	d = 108
	goto b
n:
	return b
k:
	Fn14661(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, r, b, s, t, u, d, e, v, j, k, w, f, l, x, y int32
	var n, z, g, h, A, o, B, p, C, D, E, q, F, i int32
	c = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 < s {
		i = c
		goto b
	}
	t = Fn14345(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8979105, 180, 8894806)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 3, 524291, q, q)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = c
b:
	m.G0 = b + 16
	return i
a:
	return 0
d:
	if l1 == 0 {
		goto c
	}
	if l1 != 1 {
		goto e
	}
	h = c
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = (h - A) >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = B + h<<2
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C & o
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	i = 1
	goto b
e:
	d = c
	e = 4
g:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = 31
	k = (d - v) >> (uint(j) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = w + e
	l = f - 4
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x & k
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = (d - y + 1) >> (uint(j) % 32)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n & z
	g = d + 2
	if l1&-2 != g {
		d = g
		e = e + 8
		goto g
	}
	if l1&1 == 0 {
		goto c
	}
	h = g
	goto f
}
func Fn15072(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, w, x, y, z, l, A, B, C, h, D, n, o, E int32
	var p, F, G, H, e, q, j, r, I, s, t, u, J, K, k, L int32
	var i, v, N, O, P, Q, R, S, c int32
	var f int64
	g = 0
	d = m.G0
	b = d + -64
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if x == g {
		goto e
	}
	B = Fn15107(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == l1 {
		c = 1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		e = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+112))
	if D == 0 {
		e = g
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if o == n {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+108))
	p = E
g:
	F = *(*int32)(unsafe.Add(a, uint32(h)+112))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, n, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
c:
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		goto d
	}
	j = e
	r = q
h:
	I = Fn27948(m, 8685433, r)
	a = m.M
	if I == 0 {
		goto i
	}
	s = j + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		j = s
		r = t
		goto h
	}
d:
	u = 0
j:
	if u == 0 {
		goto k
	}
	i = d + -48
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(i))) = 8685433
	v = 0
	N = Fn15909(m, d+-48, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		c = v
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	R = Fn15423(m, P, Q, d+-48)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= 0 {
		c = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l1
	c = 1
b:
	m.G0 = b - -64
	return c
e:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8986275, 880, 8734942)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 122, l, l)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		c = g
		goto b
	}
a:
	return 0
f:
	p = 0
	goto g
i:
	u = j
	goto j
k:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8986275, 891, 8734942)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 130, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = k
	goto b
}
func Fn15604(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, d, g, s, t, u, v, h, w, x, i, y, z, A, B int32
	var j, k, l, n, C, D, o, e, b, p, q, E, F, G, H, I int32
	var J, K, c int32
	f = 0
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if l0 == f {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if s != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = d + 16
	return c
e:
	c = f
	goto a
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if t == 0 {
		c = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v == 1) == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		c = 0
		goto a
	}
	if h != 0 {
		c = h
		goto a
	}
	i = 0
	y = Fn15588(m, d+12, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y == 0 {
		e = i
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if base.B2i32(B == 1) == 0 {
		e = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 0 {
		goto g
	}
	n = j
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 1 {
		goto i
	}
	o = 0
j:
	e = o
d:
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		c = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p - q
	if q < p {
		c = e
		goto a
	}
	Fn15593(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	Fn15812(m, 17, b, b+40)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn16043(m, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn16460(m, I, 10050)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn15841(m, b, 8986999, 1769)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	c = e
	goto a
f:
	c = 0
	goto a
b:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	n = l
	goto h
i:
	o = n
	goto j
}
func Fn15729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, o, b, f, g, d, c, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, h, E, i, F, G, H, I, j, J, k int32
	var K, L, N, l, O, P, n int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	f = Fn27955(m, l5)
	a = m.M
	g = Fn27955(m, l8)
	a = m.M
	d = f + (l2 + l4 + l7 + l10) + g + 9
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn15838(m, d, 8981337, 366)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	q = Fn15874(m, b, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15882(m, b, base.I64_extend_i32_u(l2), 2)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = Fn15884(m, b, 23445777, 7)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = Fn15884(m, b, l5, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn15884(m, b, l6, l7)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = Fn15884(m, b, l8, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	C = Fn15884(m, b, l9, l10)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		goto b
	}
	h = b + 28
	if h == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	i = 1
e:
	if i == 0 {
		goto b
	}
	F = Fn15880(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto f
	}
b:
	Fn14959(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14960(m, 8981337, 380, 8884221)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 106, j, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	l = e
g:
	Fn15888(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15841(m, c, 8981337, 388)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	n = l
h:
	m.G0 = b + 32
	return n
a:
	return 0
c:
	n = e
	goto h
f:
	k = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = Fn15727(m, l0, l1, l2, 2, k, k, l3, l4, c, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	l = L
	goto g
d:
	i = 0
	goto e
}
func Fn15885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, j, k, b, l, n, e, o, p, q, r, s, t, u, v int32
	var f, d, w, g, x, y, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == 0 {
		goto a
	}
	if l3 != 0 {
		goto d
	}
e:
	b = Fn15839(m, 20, 8976472, 380)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + l3
	if l3 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	o = Fn15868(m, l0, l3, c+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q + l3
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r + l3
g:
	if l2 == 0 {
		goto c
	}
	s = Fn15868(m, l0, l2, c+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + l2
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v + l2
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
	base.MemoryCopy(m, f, l1, l2)
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w == 0 {
		goto a
	}
	g = 1
	x = Fn15870(m, l0, d, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 0 {
		h = g
		goto h
	}
a:
	h = 0
h:
	m.G0 = c + 16
	return h
d:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if k&1 != 0 {
		goto a
	}
	goto e
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto g
}
func Fn16056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, p, q, b, r, s, t, u, v, c, w, i, x, l, d int32
	var j, e, y, z, A, f, B, C, D, E, F, G, n, H, I, J int32
	var k, g int32
	h = 0
	o = Fn16044(m, 25699232, 10192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		g = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[132]))
	if q == 0 {
		g = h
		goto b
	}
	b = Fn15838(m, 16, 8977382, 200)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		g = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1 & 32768
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 & -32769
	s = *(*int32)(unsafe.Add(a, _consts[133]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	c = Fn15736(m, v, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	n = 0
	H = *(*int32)(unsafe.Add(a, _consts[134]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	if I == n {
		goto h
	}
	Fn15841(m, b, 8977382, 232)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = n
d:
	g = k
b:
	return g
a:
	return 0
f:
	Fn15841(m, b, 8977382, 210)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
g:
	i = *(*int32)(unsafe.Add(a, _consts[135]))
	if i == 0 {
		goto e
	}
	if i == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	l = x
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= d {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[135]))
	e = 0
	if j == e {
		f = e
		goto c
	}
	if d < 0 {
		f = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y <= d {
		f = e
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+d<<2)))
	f = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.T0[E].(func(*base.Module, int32, int32, int32))(m, B, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
e:
	Fn15841(m, c, 8977382, 228)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = 1
	goto d
i:
	l = -1
	goto j
h:
	k = 1
	goto d
}
func Fn16203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, b, o, p, q, f, r, s, t, u, v, g, w, h, d int32
	var x, y, z, i, A, B, C, D, E, j, F, G, H, k, I, J int32
	var K, L, l, N, O, P, e int32
	_, _ = t, O
	n = m.G0
	c = n + -64
	m.G0 = c
	b = Fn14229(m, 23371980)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn16076(m, c, 50, s, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l2 == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = v
f:
	if l2 == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = w
h:
	d = Fn15034(m, g, c, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if d == 0 {
		goto i
	}
	B = Fn14237(m, b, 111, 0, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B <= 0 {
		goto j
	}
	Fn15012(m, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto k
	}
	I = Fn14252(m, k, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		e = 1
		goto c
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8976244, 127, 8445102)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 33, 524320, l, l)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	O = Fn14230(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = c - -64
	return e
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8976244, 104, 8445102)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 33, 524320, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	g = 0
	goto f
g:
	h = 0
	goto h
i:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8976244, 114, 8445102)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 33, 109, i, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8976244, 119, 8445102)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 33, 524320, j, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15012(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = 1
	goto c
}
func Fn16235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, b, e, j, k, l, n, f, o, p, q, r, g, s, t int32
	var u, v, h, w, x, y, z, d int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == c {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k == 1) == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn16028(m, l, 10296, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+20))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p == 1) == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Fn16028(m, q, 10296, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		d = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+36))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(g)+32))
	Fn16028(m, u, 10296, b+8)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == 0 {
		d = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+52))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if base.B2i32(x == 1) == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	y = *(*int32)(unsafe.Add(a, uint32(h)+48))
	Fn16028(m, y, 10296, b+8)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	d = 1
a:
	m.G0 = b + 16
	return d
b:
	return 0
}
func Fn16613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var e, f, r, s, l, b, g, a, t, u, n, h, i, o, p, j int32
	var k, q, v, d int32
	e = 0
	if l2 == e {
		b = e
		goto c
	}
	f = e
d:
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l0+f))))
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l1+f))))
	if r != s {
		b = f
		goto c
	}
	l = f + 1
	if l2 != l {
		f = l
		goto d
	}
	b = l2
c:
	g = -1
	if l2 == 0 {
		goto e
	}
	a = l2 - 1
f:
	t = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
	if t != 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(l1+a))))
	if u != 255 {
		goto h
	}
	n = 1
	if 2 <= a+n {
		a = a - n
		goto f
	}
	h = -1
	i = e
b:
	if b < h {
		d = g
		goto a
	}
	if i <= b {
		goto i
	}
	o = int32(*(*uint8)(unsafe.Add(c, uint32(l1+b))))
	p = int32(*(*uint8)(unsafe.Add(c, uint32(l0+b))))
	j = o ^ p
	k = base.I32_rotl(j-1, int32(31))
	if 63 < uint32(k) {
		d = g
		goto a
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(-9223372034707259253))>>(uint(base.I64_extend_i32_u(k))%64)))&1 == 0 {
		d = g
		goto a
	}
	if p&j&255 != 0 {
		d = g
		goto a
	}
	q = 255
	if j&o&q != j&q {
		d = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(c, uint32(k)+uint32(_consts[136]))))
	d = v | b<<3
a:
	return d
e:
	h = -1
	i = e
	goto b
g:
	h = a
	i = a + 1
	goto b
h:
	h = a
	i = a + 1
	goto b
i:
	return b << 3
}
func Fn16666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, d, p, q, i, e, f, r, s, t, b, j, u, v, w int32
	var x, y, z, k, A, l, B, C, n, D, E, F, G, H, I, J int32
	var h, K, g int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = Fn14131(m, 23556592)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	Fn14959(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14960(m, 8977048, 67, 9037742)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 34, 524301, h, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	g = h
b:
	m.G0 = c + 16
	return g
a:
	return 0
e:
	if l2 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = q
g:
	if i <= 0 {
		g = d
		goto b
	}
	e = 0
h:
	f = 0
	if l2 == f {
		b = f
		goto c
	}
	if e < 0 {
		b = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r <= e {
		b = f
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s+e<<2)))
	b = t
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = Fn27948(m, j, 8393059)
	a = m.M
	if u == 0 {
		goto i
	}
	x = Fn27948(m, j, 8685900)
	a = m.M
	if x != 0 {
		goto j
	}
	y = Fn16795(m, b, d+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto d
	}
k:
	k = e + 1
	if l2 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = A
m:
	if k < l {
		e = k
		goto h
	}
	g = d
	goto b
f:
	i = -1
	goto g
d:
	Fn14126(m, d, 23556592)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	goto b
j:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8977048, 79, 9037742)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 34, 106, n, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = 9155195
	Fn14957(m, 4, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
i:
	v = Fn16794(m, b, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto k
	}
	goto d
l:
	l = -1
	goto m
}
func Fn16748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, x, o, p, y, z, q, A, B, C, c, r, b, D, s, t int32
	var f, E, F, G, H, g, h, I, u, e, J, d, K, L, N, i int32
	var j, k, l, O, P, v, Q, R, S, w int32
	if l0 != 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8979824, 431, 8712837)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 34, 125, q, q)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return 0
b:
	return w
c:
	r = -1
i:
	b = Fn16953(m, c, 48, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if b < 0 {
		goto d
	}
	if l2 != 0 {
		goto d
	}
	s = 524301
	t = 453
	f = 0
	if c == f {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = Fn16461(m, E)
	a = m.M
	if b < 0 {
		g = f
		goto e
	}
	if F <= b {
		g = f
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	H = Fn16462(m, G, b)
	a = m.M
	g = H
e:
	h = g
k:
	if h == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = I
m:
	e = Fn14082(m, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	d = Fn14131(m, 23550984)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if d == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	L = Fn16457(m, l1, d)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		r = b
		goto i
	}
	i = d
	j = 0
	k = 524303
	l = 460
f:
	Fn14959(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn14960(m, 8979824, l, 8712837)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	Fn14961(m, 34, k, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn16555(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14084(m, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return 0
p:
	C = *(*int32)(unsafe.Add(a, uint32(p)+16))
	c = C
	goto c
q:
	B = *(*int32)(unsafe.Add(a, uint32(o)+40))
	c = B
	goto c
g:
	n = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x&n != 0 {
		w = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o != 0 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if p != 0 {
		goto p
	}
	goto h
a:
	return 0
d:
	w = int32(uint32(b) >> 31)
	goto b
j:
	h = 0
	goto k
l:
	u = 0
	goto m
n:
	i = 0
	j = e
	k = s
	l = t
	goto f
o:
	i = 0
	j = e
	k = s
	l = t
	goto f
}
func Fn16803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, w, c, f, g, x, y, z, h, i, j, o, p, q, k, r int32
	var l, e, A, B, s, C, t, n, D, E, u, F, G, v, H, I int32
	var J, K, L, b int32
	d = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == d {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = d
		goto a
	}
	if 0 < l1 {
		goto f
	}
	n = Fn14061(m, c+12, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if 0 <= n {
		goto g
	}
d:
	b = -1
a:
	m.G0 = c + 16
	return b
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != x {
		b = d
		goto a
	}
	if l1 == 22 {
		goto h
	}
	if l5 != g {
		b = d
		goto a
	}
	h = 0
	if l5 == h {
		l = h
		goto e
	}
	i = f
	j = l4
	o = l5
i:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p == q {
		goto j
	}
	l = p - q
e:
	e = base.B2i32(l == 0)
k:
	if l6 == 0 {
		b = e
		goto a
	}
	if e <= 0 {
		b = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = Fn15853(m, A, B, 8980752, 841)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = s
	if s != 0 {
		goto l
	}
	t = -1
m:
	b = t
	goto a
h:
	y = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, g, l4, l5, l3)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		e = y
		goto k
	}
b:
	return 0
j:
	k = 1
	r = o - k
	if r != 0 {
		i = i + k
		j = j + k
		o = r
		goto i
	}
	l = h
	goto e
l:
	t = e
	goto m
c:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, K, 8980752, 864)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	b = u
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = m.T0[l2].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, E, n, l4, l5, l3)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if l6 == 0 {
		goto c
	}
	if u <= 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn15853(m, G, n, 8980752, 858)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = v
	if v != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn15841(m, I, 8980752, 860)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn16860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, s, t, c, u, j, d, f, v, w, x, e, y, k, z, l int32
	var b, A, n, B, C, D, E, F, o, G, H, I, J, K, L, g int32
	var N, p, q, O, P, r, h, Q int32
	i = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < i {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	j = u
i:
	if 0 < j {
		goto j
	}
k:
	b = Fn15839(m, 20, 8974803, 24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if b != 0 {
		goto l
	}
m:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8974803, 314, 8624648)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 11, 524299, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
c:
	Q = m.G0
	m.G0 = Q + 32
	return h
g:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = r
	goto c
h:
	j = -1
	goto i
j:
	d = i
n:
	f = 0
	if c == f {
		e = f
		goto b
	}
	if d < 0 {
		e = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if v <= d {
		e = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w+d<<2)))
	e = x
b:
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l1 == y {
		r = e
		goto d
	}
	k = d + 1
	if c == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	l = z
p:
	if k < l {
		d = k
		goto n
	}
	goto k
o:
	l = -1
	goto p
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	I = Fn16457(m, H, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto q
	}
	Fn14959(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn14960(m, 8974803, 322, 8624648)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 11, 524303, g, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q == 0 {
		goto f
	}
	m.T0[q].(func(*base.Module, int32))(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
f:
	Fn15841(m, b, 8974803, 43)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		r = g
		goto d
	}
a:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n == 0 {
		goto e
	}
	B = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	Fn15841(m, b, 8974803, 31)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto m
q:
	h = b
	goto c
}
func Fn17087(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, e, f, c, l, n, d, o, p, g, q, h, r, s int32
	var t, u, v, w, x, y, z, i, A int32
	var B, C, D, E, F int64
	b = Fn15839(m, 44, 8986340, 349)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	return 0
a:
	return 0
e:
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = f + 1
	if 0 < f {
		goto b
	}
	i = 355
g:
	Fn15841(m, b, 8986340, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto f
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l == 0 {
		goto h
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if d == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if o == 0 {
		goto i
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = Fn15855(m, g, q, 8986340, 373)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	if h != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn16378(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15012(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15012(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15841(m, y, 8986340, 336)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = 338
	goto g
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n + 1
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = p + 1
	goto d
j:
	return b
k:
	return b
}
func Fn17577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, c, e, l, f, h, i, n, t, o, g, p, q, u, v int32
	var w, x, j, y, r, z, A, k, B, C, D, E, b int32
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == d {
		b = d
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		b = e
		goto b
	}
	f = l1
	h = l
	i = d
	n = d
c:
	t = Fn27948(m, 8773817, h)
	a = m.M
	if t != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	o = f
	g = f
f:
	p = f + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		f = p
		h = q
		i = o
		n = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	u = Fn15912(m, g, c+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r-33) <= 4294967263 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+120))) = uint8(r)
	b = e
b:
	m.G0 = c + 16
	return b
e:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8963997, 75, 8612017)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = 0
	goto b
d:
	o = i
	g = n
	goto f
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8974421, 192, 8529276)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 103, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = j
	goto b
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8974421, 192, 8529276)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 218, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = k
	goto b
}
func Fn17588(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, c, e, l, f, h, i, n, t, o, g, p, q, u, v int32
	var w, x, j, y, r, z, A, k, B, C, D, E, b int32
	d = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	if l0 == d {
		b = d
		goto b
	}
	e = 1
	if l1 == 0 {
		b = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		b = e
		goto b
	}
	f = l1
	h = l
	i = d
	n = d
c:
	t = Fn27948(m, 8773817, h)
	a = m.M
	if t != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	o = f
	g = f
f:
	p = f + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		f = p
		h = q
		i = o
		n = g
		goto c
	}
	if g == 0 {
		b = e
		goto b
	}
	u = Fn15912(m, g, c+12)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r-65) <= 4294967231 {
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+232))) = uint8(r)
	b = e
b:
	m.G0 = c + 16
	return b
e:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8963997, 75, 8612017)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = 0
	goto b
d:
	o = i
	g = n
	goto f
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8974421, 193, 8529870)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 103, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = j
	goto b
h:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8974421, 193, 8529870)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 218, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = k
	goto b
}
func Fn18032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, r, h, j, s, e, t, k, l, u, f, n, v, w, i int32
	var o, p, g, x, q, y, z, A, B, C, D, E, b, F int32
	var G, H, I, J, K, L int64
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = m.G0
	e = s - 16
	m.G0 = e
	if j == c {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = t
d:
	l = h - 1454
	if uint32(l) <= 2 {
		goto e
	}
	f = 0
f:
	if f == 0 {
		b = c
		goto a
	}
	n = h - 1454
	if 2 < uint32(n) {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l1 != v+22 {
		b = c
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[138])))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	o = 8
	I = *(*int64)(unsafe.Add(a, uint32(d+o)))
	J = *(*int64)(unsafe.Add(a, uint32(i+o)))
	p = 14
	K = *(*int64)(unsafe.Add(a, uint32(d+p)))
	L = *(*int64)(unsafe.Add(a, uint32(i+p)))
	if G^H|(I^J)|(K^L) != 0 {
		b = c
		goto a
	}
	g = Fn17910(m, k, l2+4, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		b = c
		goto a
	}
	q = 22
	y = Fn17916(m, d+q, l1-q, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn14960(m, 8977582, 258, 9009937)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	Fn14961(m, 57, 141, 9088435, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn17911(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = c
a:
	m.G0 = e + 16
	if b != 0 {
		goto h
	}
i:
	return b
c:
	k = 0
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[137])))
	f = u
	goto f
b:
	return 0
g:
	b = g
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + l1
	goto i
}
func Fn18041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, r, h, j, s, e, t, k, l, u, f, n, v, w, i int32
	var o, p, g, x, q, y, z, A, B, C, D, E, b, F int32
	var G, H, I, J, K, L int64
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+260))
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = m.G0
	e = s - 16
	m.G0 = e
	if j == c {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = t
d:
	l = h - 1457
	if uint32(l) <= 2 {
		goto e
	}
	f = 0
f:
	if f == 0 {
		b = c
		goto a
	}
	n = h - 1457
	if 2 < uint32(n) {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+52))
	if l1 != v+22 {
		b = c
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[140])))
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	o = 8
	I = *(*int64)(unsafe.Add(a, uint32(d+o)))
	J = *(*int64)(unsafe.Add(a, uint32(i+o)))
	p = 14
	K = *(*int64)(unsafe.Add(a, uint32(d+p)))
	L = *(*int64)(unsafe.Add(a, uint32(i+p)))
	if G^H|(I^J)|(K^L) != 0 {
		b = c
		goto a
	}
	g = Fn17673(m, k, l2+4, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if g == 0 {
		b = c
		goto a
	}
	q = 22
	y = Fn17650(m, g, d+q, l1-q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y != 0 {
		goto g
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	Fn14960(m, 8977638, 131, 9009960)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	Fn14961(m, 57, 141, 9088435, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn17675(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = c
a:
	m.G0 = e + 16
	if b != 0 {
		goto h
	}
i:
	return b
c:
	k = 0
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[139])))
	f = u
	goto f
b:
	return 0
g:
	b = g
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + l1
	goto i
}
func Fn18058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, q, b, g, r, h, s, t, c, d, u, e, l, v, w, f int32
	var n, x, o, y, i, z, A, B, C, j int32
	var D, E, F, G, H, I, p, J, K int64
	k = 0
	q = m.G0
	b = q - 144
	m.G0 = b
	g = Fn15434(m, l5, 9100176, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		j = k
		goto b
	}
	h = Fn15430(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15436(m, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h == 0 {
		j = k
		goto b
	}
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8473094
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8512440
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	D = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = E
	e = b + 12
	l = 9201853
	v = Fn27955(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8445505
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	f = b + 12
	n = 0
	if l6 == n {
		o = n
		goto c
	}
	x = Fn27955(m, l6)
	a = m.M
	o = x
c:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8549431
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	H = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = I
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = z
	J = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	A = Fn15432(m, h, l0, 20, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15431(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	j = A
b:
	m.G0 = b + 144
	return j
a:
	return 0
}
func Fn18491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, o, b, p, h, q, r, s, i, t, j, k, u, v, w, g int32
	var e, x, y, z, l, n, A, B, C, D, d int32
	var f int64
	c = 0
	o = m.G0
	b = o - 48
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	if l3 == c {
		d = c
		goto b
	}
	if l4 == 0 {
		d = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch p {
	case 0:
		goto d
	case 1:
		goto e
	default:
		d = c
	}
b:
	m.G0 = b + 48
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	e = Fn15838(m, g, 8982832, 604)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	y = Fn18489(m, l0, e, b+44, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l4 == l {
		goto f
	}
	n = 0
g:
	if n == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 8539679
	B = m.T0[l3].(func(*base.Module, int32, int32, int32) int32)(m, l2, 2, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15843(m, e, l4, 8982832, 618)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = B
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = w
	goto c
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto i
	}
j:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8982832, 446, 8777777)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 128, i, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = c
	goto b
k:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if k == j {
		g = j
		goto c
	}
	u = Fn14801(m, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = int32(uint32(u+7) >> 3)
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto k
	}
	goto j
a:
	return 0
f:
	n = y
	goto g
h:
	Fn15843(m, e, l, 8982832, 609)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn18509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, d, b, h, j, k, r, s, t, u, l, n, v, w, x int32
	var o, y, c, z, A, p, B, i, C, D, E, q int32
	var e int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = m.G0
	b = d + -64
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	if g == f {
		c = f
		goto b
	}
	h = d + -48
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + -52
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(h))) = 8773817
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if k != 0 {
		goto e
	}
	l = j
f:
	n = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if n == 0 {
		c = f
		goto b
	}
	v = m.T0[n].(func(*base.Module, int32) int32)(m, d+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != 0 {
		goto g
	}
	o = 0
h:
	c = o
b:
	m.G0 = b - -64
	if l1 != 0 {
		goto i
	}
	q = c
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	return 1
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = m.T0[k].(func(*base.Module, int32, int32) int32)(m, r, d+-48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	l = u
	goto f
a:
	return 0
g:
	o = x
	goto h
c:
	return 0
i:
	if c == -1 {
		goto l
	}
	if uint32(c) <= uint32(l3) {
		i = c
		goto d
	}
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8982924, 117, 8778032)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 57, 106, p, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = Fn15432(m, C, l1, i, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D <= 0 {
		goto c
	}
	q = i
	goto j
l:
	i = l3
	goto d
}
func Fn18633(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x, e int32
	var f, d, g, y, z, h, A, i, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O int32
	var c int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15839(m, 40, 8984127, 75)
	a = m.M
	k = m.ExcPending
	if k != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn17078(m, l, n, b+12, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = Fn17078(m, q, r, b+20, b+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	w = Fn17078(m, u, v, b+32, b+36)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	e = 4
	f = b + e
	d = l0 + e
	g = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if g != 0 {
		goto e
	}
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	i = 1
g:
	if i != 0 {
		B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
		*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(B)
		return b
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn17071(m, b+4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15843(m, E, F, 8984127, 98)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn15843(m, H, I, 8984127, 99)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15843(m, K, L, 8984127, 100)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn15841(m, b, 8984127, 88)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
e:
	y = Fn15020(m, g)
	a = m.M
	if y != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(d)+4))
		h = z
		goto f
	}
	i = 0
	goto g
}
func Fn18883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, e, f, l, g, n, h, i, t, b, o, p, q, u, v int32
	var w, j, x, y, k, z, r, A, B, C, D, E, c int32
	d = 0
	s = m.G0
	e = s - 16
	m.G0 = e
	if l0 == d {
		c = d
		goto a
	}
	f = 1
	if l1 == 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l == 0 {
		c = f
		goto a
	}
	g = l1
	n = d
	h = l
	i = d
c:
	t = Fn27948(m, 8426733, h)
	a = m.M
	if t != 0 {
		goto d
	}
	if i != 0 {
		goto e
	}
	b = g
	o = g
f:
	p = g + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q != 0 {
		g = p
		n = b
		h = q
		i = o
		goto c
	}
	if b == 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u != 5 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn15838(m, y, 8975701, 429)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	if k == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	c = f
a:
	m.G0 = e + 16
	return c
e:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn14960(m, 8964295, 310, 8614286)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	Fn14961(m, 57, 252, 8908320, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = 0
	goto a
d:
	b = n
	o = i
	goto f
g:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	Fn14960(m, 8975701, 426, 8644136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = 0
	Fn14961(m, 57, 524550, j, j)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		c = j
		goto a
	}
b:
	return 0
h:
	c = 0
	goto a
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	base.MemoryCopy(m, k, A, r)
	goto j
}
func Fn19106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, p, i, k, j, f, d, e, q, r, s, l, t, u, v, b int32
	var c, n, o, w, x, y, z, A, B, C, D, g int32
	h = 0
	p = m.G0
	i = p - 16
	m.G0 = i
	if l0 == h {
		g = h
		goto b
	}
	if l1 == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto c
	}
	j = l1
	f = k
	d = h
	e = h
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch q - 98 {
	case 0:
		goto h
	default:
		b = d
		c = e
	case 17:
		goto i
	}
d:
	n = j + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		j = n
		f = o
		d = b
		e = c
		goto g
	}
	if b == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Fn15914(m, b, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto e
	}
	g = 0
b:
	m.G0 = i + 16
	return g
c:
	g = 1
	goto b
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8963720, l, 8613580)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	Fn14961(m, 57, 252, 8908320, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	goto b
i:
	s = Fn27948(m, 8774342, f+1)
	a = m.M
	if s != 0 {
		b = d
		c = e
		goto d
	}
	if d == 0 {
		b = j
		c = e
		goto d
	}
	l = 129
	goto f
h:
	r = Fn27948(m, 8773001, f+1)
	a = m.M
	if r != 0 {
		b = d
		c = e
		goto d
	}
	if e == 0 {
		b = d
		c = j
		goto d
	}
	l = 105
	goto f
a:
	return 0
e:
	if c == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn15110(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn15909(m, c, A)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	g = 0
	goto b
}
func Fn19177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, l, t, g, u, v, h, w, x, c, i, y, z, A, B int32
	var n, o, C, D, E, F, G, H, I, J, K, L, N, j, p, O int32
	var P, d, Q, q, r, s, e, R, S, k int32
	_, _, _, _ = u, y, D, K
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l == f {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = t
f:
	u = Fn14963(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		c = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if w != 4 {
		c = f
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = x
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if A == 4 {
		goto h
	}
i:
	D = Fn14964(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn17074(m, b, F, G, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto b
	}
	return 0
e:
	g = 0
	goto f
a:
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto j
	}
k:
	R = Fn19146(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
d:
	return k
g:
	y = Fn14966(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	Fn15012(m, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn14966(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn17075(m, b, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto m
	}
	n = 8472249
n:
	o = Fn15034(m, g, B, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		goto l
	}
	goto i
m:
	n = c
	goto n
j:
	p = 0
	O = Fn19147(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		k = p
		goto d
	}
	d = Fn15111(m, j)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if d <= 0 {
		k = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if 32 < uint32(d) {
		goto o
	}
	q = 55
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = q
	r = 256
	s = d << 3 & -64
	if uint32(r) <= uint32(s) {
		goto q
	}
	e = s
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = int32(uint32(e) >> 4)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = int32(uint32(e) >> 3)
	goto k
o:
	q = 111
	goto p
q:
	e = r
	goto r
}
func Fn19188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, e, f, t, u, i, v, w, q, x, y, z, k, g, l, d int32
	var n, r, o, A, B, C, D, E, F, p, G, H, I, J, h, K int32
	var L, s, j, N, O, b int32
	c = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == c {
		goto d
	}
	if l4 == 0 {
		goto d
	}
	f = 0
	t = Fn19187(m, l0, f, l3, l4, f, f, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		b = c
		goto b
	}
	i = 0
	v = Fn19187(m, l0, 1, l3, l4, i, i, i, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		b = c
		goto b
	}
d:
	q = l0 + 16
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = Fn15490(m, e, q, x, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto c
	}
	k = l0 + 80
	l = l1
	n = l2
	o = k
	g = l
	d = n
	r = o
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	B = Fn15491(m, e, r, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(D) < uint32(d) {
		goto f
	}
	I = Fn15492(m, e, k, 0, 64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		b = c
		goto b
	}
	if d != 0 {
		goto g
	}
h:
	h = 0
	K = Fn19187(m, l0, h, l3, l4, h, h, h, h)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto c
	}
	s = 1
	if l4 == 0 {
		b = s
		goto b
	}
	j = 0
	N = Fn19187(m, l0, 1, l3, l4, j, j, j, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		b = s
		goto b
	}
c:
	b = 0
b:
	return b
a:
	return 0
f:
	E = Fn15492(m, e, g, 0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		b = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = Fn15490(m, e, q, p, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		l = g + p
		n = d - p
		o = g
		g = l
		d = n
		r = o
		goto e
	}
	b = c
	goto b
g:
	base.MemoryCopy(m, g, k, d)
	goto h
}
func Fn19220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, A, B, f, g, c, h, i, j, k, l, n, o, p, q, r int32
	var s, t, d, C, u, D, E, v, w, x, y, z, b int32
	e = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(A) < uint32(l3) {
		b = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if uint32(C-u) < uint32(l2) {
		b = e
		goto a
	}
	if l2 != 0 {
		goto d
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = E + l2
	return 1
a:
	return b
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = w<<13 ^ w
	y = int32(uint32(x)>>17) ^ x
	z = y<<5 ^ y
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = z
	*(*uint8)(unsafe.Add(a, uint32(l1+v))) = uint8(z)
	b = f
	goto a
c:
	f = 1
	if l2 == 0 {
		b = f
		goto a
	}
	g = 0
	if l2 == 1 {
		v = g
		goto b
	}
	c = g
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = 13
	j = h<<(uint(i)%32) ^ h
	k = 17
	l = int32(uint32(j)>>(uint(k)%32)) ^ j
	n = 5
	o = l<<(uint(n)%32) ^ l
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	p = l1 + c
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	r = q<<(uint(i)%32) ^ q
	s = int32(uint32(r)>>(uint(k)%32)) ^ r
	t = s<<(uint(n)%32) ^ s
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(t)
	d = c + 2
	if l2&-2 != d {
		c = d
		goto f
	}
	if l2&1 != 0 {
		v = d
		goto b
	}
	return 1
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	base.MemoryCopy(m, l1, D+u, l2)
	goto e
}
func Fn19368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, t, b, o, c, e, f, g, j, k, u, v, w, p, x, y int32
	var z, l, n, h, i, q, r, A, B, s int32
	d = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	if l0 == d {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l1 == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		goto d
	}
	c = l1
	e = o
	f = d
	g = d
	j = d
	k = d
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch u - 99 {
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
b:
	q = c + 20
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != 0 {
		c = q
		e = r
		f = l
		g = n
		j = h
		k = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
d:
	A = Fn19380(m, l0, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	s = A
j:
	m.G0 = b + 16
	return s
c:
	s = 0
	goto j
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8966035, p, 8612289)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
k:
	if g == 0 {
		l = f
		n = c
		h = j
		i = c
		goto b
	}
	p = 110
	goto e
f:
	l = f
	n = g
	h = j
	i = k
	goto b
i:
	w = Fn27948(m, 8871771, e+1)
	a = m.M
	if w == 0 {
		goto k
	}
	goto f
h:
	v = Fn27948(m, 8754946, e+1)
	a = m.M
	if v != 0 {
		goto f
	}
	if f == 0 {
		l = c
		n = g
		h = c
		i = k
		goto b
	}
	p = 99
	goto e
a:
	return 0
}
func Fn19826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, X, b, B, C, Y, Z, aa, D, c, ab, ac, k, e, l, ad int32
	var n, ae, E, F, af, G, f, o, ag, p, ah, H, I, ai, J, g int32
	var q, aj, r, ak, K, L, al, N, am, an, s, h, t, ao, u, ap int32
	var O, P, aq, Q, i, v, ar, w, as, R, S, at, T, j, x, au int32
	var y, av, U, V, aw, W, d int32
	var z int64
	A = 0
	X = m.G0
	b = X - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	if l0 == A {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if C == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 44
	Y = m.T0[C].(func(*base.Module, int32, int32) int32)(m, B, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto d
	}
	if Y == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = base.B2i32(aa != -1)
f:
	if D == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ab != 49 {
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ac != 0 {
		goto c
	}
	d = 1
b:
	m.G0 = b + 48
	return d
a:
	d = 1
	goto b
d:
	return 0
e:
	D = 0
	goto f
c:
	k = 1
	e = c
	l = 8537793
g:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = Fn15801(m, ad)
	a = m.M
	ae = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	E = Fn15801(m, ae)
	a = m.M
	if n != E {
		G = E
		goto h
	}
	F = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if af != 0 {
		e = e + F
		l = l + F
		goto g
	}
	G = n
h:
	if n-G == 0 {
		d = k
		goto b
	}
	f = c
	o = 8779819
i:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	p = Fn15801(m, ag)
	a = m.M
	ah = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	H = Fn15801(m, ah)
	a = m.M
	if p != H {
		J = H
		goto j
	}
	I = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ai != 0 {
		f = f + I
		o = o + I
		goto i
	}
	J = p
j:
	if p-J == 0 {
		d = k
		goto b
	}
	g = c
	q = 8673057
k:
	aj = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = Fn15801(m, aj)
	a = m.M
	ak = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	K = Fn15801(m, ak)
	a = m.M
	if r != K {
		N = K
		goto l
	}
	L = 1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al != 0 {
		g = g + L
		q = q + L
		goto k
	}
	N = r
l:
	if r-N == 0 {
		d = k
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am != 48 {
		goto m
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if an == 0 {
		d = 0
		goto b
	}
m:
	s = 0
	h = c
	t = 8633733
n:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	u = Fn15801(m, ao)
	a = m.M
	ap = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	O = Fn15801(m, ap)
	a = m.M
	if u != O {
		Q = O
		goto o
	}
	P = 1
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aq != 0 {
		h = h + P
		t = t + P
		goto n
	}
	Q = u
o:
	if u-Q == 0 {
		d = s
		goto b
	}
	i = c
	v = 8799752
p:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	w = Fn15801(m, ar)
	a = m.M
	as = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	R = Fn15801(m, as)
	a = m.M
	if w != R {
		T = R
		goto q
	}
	S = 1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if at != 0 {
		i = i + S
		v = v + S
		goto p
	}
	T = w
q:
	if w-T == 0 {
		d = s
		goto b
	}
	j = c
	x = 8770542
r:
	au = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	y = Fn15801(m, au)
	a = m.M
	av = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	U = Fn15801(m, av)
	a = m.M
	if y != U {
		W = U
		goto s
	}
	V = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw != 0 {
		j = j + V
		x = x + V
		goto r
	}
	W = y
s:
	if y-W == 0 {
		d = s
		goto b
	}
	goto a
	goto a
}
func Fn20026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int32 {
	a := m.M
	var h, g, n, f, o, b, p, q, r, s, i, t, u, v, w, x int32
	var d, y, j, z, k, A, B, C, c, l, D, E, F, G, H, e int32
	h = l1 - 1
	g = Fn20025(m, l0, h)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
	if 4294967293 < uint32(l4-1) {
		e = g
		goto b
	}
	m.T0[l4].(func(*base.Module, int32))(m, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = g
b:
	return e
a:
	return 0
e:
	f = 0
	if l2 == f {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = o + h*40
	switch l5 - 1 {
	case 0:
		goto f
	default:
	case 15:
		goto g
	}
	i = Fn19921(m, b, l2, l3, l5, l4)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l5 != 0 {
		d = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+84)))
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(v)
	c = i
d:
	if c == 0 {
		e = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = c
	Fn19925(m, l, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = Fn19916(m, E, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return F
c:
	if l5 == 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y)+84)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&2 == 0 {
		goto h
	}
	k = j & 255
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if k == A {
		e = f
		goto b
	}
	B = Fn19998(m, b, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto d
f:
	w = Fn19996(m, b, l2, l3, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
	goto c
g:
	p = Fn19996(m, b, l2, l3, l4)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	s = r | 512
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(s)
	d = p
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(j)
	return 0
}
func Fn20111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, x, y, i, j, k, l, n, o, p, b, z, A, c, e int32
	var q, B, C, r, f, s, t, u, v, d, D, E, w int32
	g = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if h != 0 {
		goto d
	}
	j = l0 + 436
	k = l0 + 440
e:
	l = 25702500
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n == 0 {
		f = l
		goto a
	}
	o = k
	p = n
f:
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if z != -1458796171 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = 0
g:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+A))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))))
	if e == q {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[142]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[142]))))
	if B != C {
		goto b
	}
i:
	c = c + 1
	goto g
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	y = base.I32_rem_u_s(int32(-1458796171), x)
	i = h + y<<3
	j = i
	k = i + 4
	goto e
a:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = 20
	if s != 0 {
		goto j
	}
	u = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v != 0 {
		goto l
	}
c:
	return
m:
	f = l
	goto a
b:
	r = p - 1
	if r != 0 {
		o = b
		p = r
		goto f
	}
	goto m
h:
	if e != 0 {
		goto i
	}
	f = b
	goto a
j:
	u = s + g*t - t
	goto k
l:
	d = v
n:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+152)))
	E = D&65532 | 2
	*(*uint16)(unsafe.Add(a, uint32(d)+152)) = uint16(E)
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w != 0 {
		d = w
		goto n
	}
	goto c
	goto c
}
func Fn20148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, k, l, e, n, o, b, f, p, q, r, g, s, h, i, j int32
	var c, t int32
	_ = q
	d = l1
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if n != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[144]))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, e, 511)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if g < 0 {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	j = g
f:
	c = j
a:
	t = m.G0
	m.G0 = t + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(d)
	o = m.G0
	b = o - 48
	m.G0 = b
	f = Fn27732(m, e, b+44, 25709156, 25709160, 1)
	a = m.M
	if f == -1 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[143]))
	q = Fn27727(m, f, p, 0)
	a = m.M
h:
	m.G0 = b + 48
	c = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[38])) = 44
	goto h
d:
	return 0
e:
	h = *(*int32)(unsafe.Add(a, _consts[38]))
	switch h - 2 {
	case 0, 4, 8, 18, 25, 44, 71:
		j = 5
		goto f
	default:
	case 61:
		i = 3
		goto i
	}
	i = 3850
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	c = i
	goto a
}
func Fn20420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, e, o, b, p, q, r, g, s, h, d, t, i, j, f int32
	var u, k, v, w, x, y, z int32
	var c int64
	l = l1
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, o, 52)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
c:
	if l3 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, y, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return b
a:
	return 0
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	q = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if l3 != 0 {
		goto g
	}
	h = 0
	d = 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if l2 == 0 {
		f = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	t = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h | t&4194824
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if i < d {
		f = d
		goto d
	}
	j = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = j
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if f <= k {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	Fn19917(m, l0, 9242617, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	r = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	g = r & 4194824
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	s = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	h = g
	d = s + 1
	goto h
f:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn19857(m, w, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, o, g, h, p, i, q, r, e, s, t, u, v int32
	var w, j, k, x, y, z, A, B, C, D, l, E, F, d int32
	n = m.G0
	b = n - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f == 176 {
		goto d
	}
	g = f
e:
	h = g & 255
	if h != 177 {
		goto f
	}
	i = c
g:
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if s&16 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+20))
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == e {
		goto i
	}
	k = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if x != 0 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn19917(m, l0, 8958400, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	d = k
a:
	m.G0 = b + 32
	return d
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	g = o
	goto e
f:
	if h != 139 {
		e = 1
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = p
	goto g
c:
	if e == 1 {
		goto j
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if z&16 != 0 {
		goto k
	}
	Fn19917(m, l0, 8913025, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
l:
	d = 1
	goto a
i:
	d = 0
	goto a
b:
	return 0
j:
	d = 0
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if A != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn19917(m, l0, 8958400, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	d = l
	goto a
}
func Fn20886(m *base.Module, l0 int32) {
	a := m.M
	var i, t, u, v, w, b, c, x, y, z, d, A, B, C, e, D int32
	var E, F int32
	var f, j, g, G, k, h, l, n, o, p, q, H, r, I, s int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(i)+16)))
	if 0 <= t {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b = w
d:
	if b == 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if f <= 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)))
	g = base.I64_div_s(j, f)
	if base.I32_wrap_i64(g) == 0 {
		goto e
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+16))
	l = base.I64_extend32_s(g)
	n = j - l*f
	o = 32
	p = (g<<(uint(o)%64) + 4294967296) >> (uint(o) % 64)
	q = n * p
	if h < q {
		goto f
	}
	I = base.I64_div_s(h-q, l)
	s = n + I + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	if D&144 != 0 {
		goto g
	}
	F = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(F)
	*(*int64)(unsafe.Add(a, uint32(e))) = s
b:
	return
c:
	u = Fn20016(m, l0, 24)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto d
	}
a:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k = G + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	if x&144 == 0 {
		z = 4
		*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(z)
		*(*int64)(unsafe.Add(a, uint32(c))) = k
		return
	}
	Fn19920(m, c, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
f:
	H = base.I64_div_s(h, p)
	r = H + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if A&144 == 0 {
		C = 4
		*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(C)
		*(*int64)(unsafe.Add(a, uint32(d))) = r
		return
	}
	Fn19920(m, d, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
g:
	Fn19920(m, e, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn21081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, p, f, w, x, y, i, z, q, A, j, B, C, r, D int32
	var E, d, e, F, G, k, H, I, J, K, l, s, L, t, N, n int32
	var O, o, u, P, v, Q, R int32
	var h, g, S, T, U int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p != 0 {
		goto g
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != 0 {
		goto h
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+24))
	g = *(*int64)(unsafe.Add(a, uint32(c)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x == 0 {
		goto i
	}
	if h < g {
		goto j
	}
	if g < h {
		goto c
	}
	j = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != 0 {
		d = j
		e = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = m.T0[C].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, c, 0, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	if r == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = r
	e = E
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = U
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 0 {
		goto k
	}
l:
	return d
g:
	d = 0
	e = p
	goto a
h:
	d = 0
	e = f
	goto a
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i = m.T0[y].(func(*base.Module, int32, int32, int32, int64) int32)(m, l0, b, 1, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q|A != 0 {
		goto m
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if S != T {
		d = i
		e = f
		goto a
	}
	j = i
	goto d
n:
	if h < g {
		goto c
	}
	j = 0
	goto d
i:
	if h <= g {
		goto n
	}
	d = 0
	e = f
	goto a
j:
	d = 0
	e = f
	goto a
e:
	return 0
m:
	d = i
	e = q
	goto a
k:
	k = 0
	H = m.G0
	m.G0 = H - 32
	I = m.G0
	if I < k {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	switch J - 4 {
	case 0, 5:
		goto p
	default:
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if K <= 0 {
		goto b
	}
	l = b + 40
	s = k
q:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	Fn21097(m, L)
	a = m.M
	t = s + 1
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t < N {
		l = l + 4
		s = t
		goto q
	}
b:
	R = m.G0
	m.G0 = R + 32
	goto l
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+32))
	O = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if O <= 0 {
		goto b
	}
	o = n + 12
	u = k
r:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	v = u + 1
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if v < Q {
		o = o + 4
		u = v
		goto r
	}
	goto b
	goto b
}
func Fn21184(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, n, o, p, c, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K int32
	_, _, _, _, _, _ = j, l, u, w, E, G
	d = m.G0
	m.G0 = d - 32
	e = m.G0
	if e < 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
d:
	K = m.G0
	m.G0 = K + 32
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if b != 0 {
		goto e
	}
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if c != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, _consts[145]))
	if A != 0 {
		goto i
	}
j:
	I = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
e:
	f = *(*int32)(unsafe.Add(a, _consts[145]))
	if f != 0 {
		goto k
	}
l:
	o = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[o].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
k:
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	h = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		j = 25702016
		k = *(*int32)(unsafe.Add(a, _consts[147]))
		*(*int32)(unsafe.Add(a, _consts[147])) = k - h
		l = 25702052
		n = *(*int32)(unsafe.Add(a, _consts[148]))
		*(*int32)(unsafe.Add(a, _consts[148])) = n - 1
		goto l
	}
a:
	return
g:
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	if q != 0 {
		goto m
	}
n:
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	m.T0[y].(func(*base.Module, int32))(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
m:
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = 25702016
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = v - s
	w = 25702052
	x = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = x - 1
	goto n
i:
	B = *(*int32)(unsafe.Add(a, _consts[146]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25702016
	F = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = F - C
	G = 25702052
	H = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[148])) = H - 1
	goto j
}
func Fn21236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, p, q, c, j, g, k, r, s, l, t, u, v, d, n int32
	var o, h, w, x, y, z, b, e int32
	var A, B, C, D, E, F, G, H, I int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if f != 0 {
		c = l0 + 40
		goto b
	}
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == i {
		c = i
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = q
b:
	j = 0
	g = l0 + (j-f)<<2 + 68
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == j {
		goto c
	}
	d = 0
	n = k
d:
	if d != 0 {
		e = d
		goto a
	}
	if c == 0 {
		e = d
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	h = *(*int32)(unsafe.Add(a, uint32(n)+24))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h)+3)))
	if uint32(w<<8|x) <= uint32(o) {
		e = 4
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+23)))
	b = h + z*o
	B = int64(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	E = int64(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	F = int64(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	G = int64(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	I = int64(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	*(*int64)(unsafe.Add(a, uint32(l1))) = B<<48 | C<<56 | D<<40 | E<<32 | F<<24 | G<<16 | H<<8 + I
	e = 0
a:
	return e
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 1 {
		goto e
	}
	l = l0 + 48
f:
	A = *(*int64)(unsafe.Add(a, uint32(l)))
	t = Fn21229(m, r, A, 0, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	d = t
	n = v
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = s + 8
	goto f
g:
	return 0
}
func Fn21252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, z, A, c, B, h, i, j, C, e, f, k, g, l, n, o int32
	var D, E, p, q, r, F int32
	var b, s, t, u, v, w, x, y int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	c = z<<8 | A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	i = base.I32_div_s(B-4, h)
	if c < i {
		j = d + h*c
		b = *(*int64)(unsafe.Add(a, uint32(l2)))
		s = 56
		t = 65280
		u = 40
		v = 16711680
		w = 24
		x = 4278190080
		y = 8
		*(*int64)(unsafe.Add(a, uint32(j+4))) = b<<(uint(s)%64) | b&t<<(uint(u)%64) | (b&v<<(uint(w)%64) | b&x<<(uint(y)%64)) | (int64(uint64(b)>>(uint(y)%64))&x | int64(uint64(b)>>(uint(w)%64))&v | (int64(uint64(b)>>(uint(u)%64))&t | int64(uint64(b)>>(uint(s)%64))))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
		if C != 0 {
			e = j + 12
			f = l2 + 8
			k = 0
			for {
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				l = 8
				*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(l)%32)) ^ base.I32_rotr(g, l)
				n = 4
				o = k + 1
				D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
				if uint32(o) < uint32(D) {
					e = e + n
					f = f + n
					k = o
					continue
				}
				break
				break
			}
		} else {
		}
		E = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		p = 1
		q = c + p
		r = 8
		F = q<<(uint(r)%32) | int32(uint32(q&65280)>>(uint(r)%32))
		*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(F)
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = p
	} else {
	}
	return base.B2i32(c == i)
}
func Fn21348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var p, q, c, f, r, b, s, g, h, i, t, e, u, j, k, d int32
	var l, n, v, w, x, y, z, o int32
	var A, B, C, D, E, F, G, H int64
	p = l4
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	if l6 != 0 {
		goto c
	}
	g = 43
d:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	d = h
	l = g
	n = f
e:
	v = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[v].(func(*base.Module, int32))(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if d != 0 {
		goto f
	}
b:
	o = l
g:
	m.G0 = c + 16
	return o
h:
	i = 0
	base.MemoryFill(m, b, i, int32(240))
	Fn21688(m, b, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = -1
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l6)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l6)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l6)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	e = Fn21302(m, c+12, 25518200, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e != 0 {
		goto i
	}
	k = j
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if e == 0 {
		o = i
		goto g
	}
	d = b
	l = e
	n = j
	goto e
c:
	r = *(*int32)(unsafe.Add(a, _consts[150]))
	b = m.T0[r].(func(*base.Module, int32, int32) int32)(m, 1, 240)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	g = 27
	goto d
a:
	return 0
i:
	k = 0
	goto j
f:
	Fn21687(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[y].(func(*base.Module, int32))(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn21807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, B, h, e, C, q, j, k, l, n, r, s, D, E, t, b int32
	var F, u, v, G, H, o, I, w, p, J, K, f, c, L, N, x int32
	var y, O, z, g, A, P, Q, R, S, d int32
	i = 0
	B = m.G0
	h = B - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == i {
		d = i
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+204)))
	if C&1 != 0 {
		d = i
		goto a
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q == 0 {
		goto f
	}
	k = q
	n = e
	j = k
	l = n
g:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r != 0 {
		k = r
		n = j
		j = k
		l = n
		goto g
	}
	s = Fn21807(m, l0, l1, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if s != 0 {
		d = s
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	if E == 0 {
		goto e
	}
	d = 0
a:
	m.G0 = h + 16
	return d
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b = e + 4
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 0 {
		goto h
	}
	u = 2
	if t != u {
		goto c
	}
	v = u
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = Fn21809(m, l0, l1, v, G, H, h+12)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if o != 0 {
		goto j
	}
	w = 0
k:
	if w != 0 {
		d = o
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == J {
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = f - p
	if uint32(f) < uint32(c) {
		goto m
	}
	if c == f {
		goto n
	}
	if c == 0 {
		goto o
	}
	if c != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(O+c))) = uint8(z)
	g = z
d:
	if g != 0 {
		d = g
		goto a
	}
c:
	A = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if P != 0 {
		d = A
		goto a
	}
	Fn21905(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[R].(func(*base.Module, int32))(m, e)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		d = A
		goto a
	}
b:
	return 0
h:
	v = t
	goto i
j:
	w = base.B2i32(o != 81)
	goto k
l:
	Fn21905(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto c
m:
	g = 43
	goto d
n:
	g = 0
	goto d
o:
	if f != 0 {
		goto r
	}
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	g = x
	goto d
r:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(N)
	goto s
p:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	base.MemoryCopy(m, y, y+(f-c), c)
	goto q
}
func Fn22103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, g, e, b, t, u, v, h, c, l, n, o, p, f, q int32
	var w, i, x, y, z, A, j, B, r, s int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn27955(m, l1)
	a = m.M
	g = k + d
	e = g + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b) < uint32(e) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto c
	}
	n = 32
	if uint32(e) <= uint32(n) {
		goto d
	}
	o = e
e:
	if uint32(b) < 32 {
		goto f
	}
	p = o
g:
	f = p
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != h {
		goto i
	}
	j = q
j:
	if d != 0 {
		goto k
	}
	r = j
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r+g))) = uint8(s)
	return s
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		return 100
	}
a:
	return 0
c:
	c = h
m:
	if uint32(c) < uint32(e) {
		c = c << 1
		goto m
	}
	if uint32(c) < uint32(b) {
		goto n
	}
	l = b
o:
	f = l
	goto h
n:
	l = c
	goto o
d:
	o = n
	goto e
f:
	p = b
	goto g
i:
	w = *(*int32)(unsafe.Add(a, _consts[152]))
	i = m.T0[w].(func(*base.Module, int32, int32) int32)(m, q, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		j = i
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return 27
k:
	if d != 0 {
		goto p
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = B
	goto l
p:
	base.MemoryCopy(m, j+k, l1, d)
	goto q
}
func Fn22186(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	_ = u
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto b
	}
	Fn22149(m, b, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	Fn22149(m, b, l1)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	Fn22163(m, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+764))
	Fn22180(m, b, f)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+764)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+836))
	Fn22180(m, b, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+820))
	Fn22180(m, b, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+820)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+664))
	Fn22180(m, b, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+668))
	Fn22180(m, b, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+420))
	Fn22180(m, b, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+580))
	Fn22180(m, b, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = 0
	u = Fn13293(m, b+232)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+620))
	Fn22180(m, b, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+804))
	Fn22180(m, b, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+804)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+728))
	Fn22180(m, b, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+740))
	Fn22180(m, b, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = 0
	Fn22179(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	return
a:
	return
}
func Fn22341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, c, k, l, n, o, d, p, q, r, e, s, t int32
	var u, f, v, w, g, x, y, z int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 2 <= j {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if k != 1 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	switch l1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 4
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = m.G0
	m.G0 = z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14997
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14996
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 14995
	goto b
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto o
	}
a:
	return
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto m
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, b, j, c, k, l, n, o, d, p, q, r, e, s, t int32
	var u, f, v, w, g, x, y, z int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if 2 <= j {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if k != 1 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
c:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	switch l1 {
	case 0:
		goto h
	default:
	case 2:
		goto i
	case 3:
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 4
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = m.G0
	m.G0 = z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15001
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15000
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 14999
	goto b
n:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	m.T0[p].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto o
	}
a:
	return
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 4
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto m
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn22721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, c, o, p, q, r, e, d, s, t, u, v, f, w, x int32
	var y, b, z, A, B, C, g, D, h, E, i, j, k, F int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if 1000000001 <= uint32(l2) {
		goto c
	}
d:
	e = (l2 + 7) & -8
	d = e + 19
	if 1000000001 <= uint32(d) {
		goto e
	}
f:
	if 2 <= uint32(l1) {
		goto g
	}
h:
	b = Fn27977(m, d)
	a = m.M
	if b == 0 {
		goto i
	}
j:
	g = c + l1<<2 + 60
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	E = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = E + d
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	i = b + 12
	j = i & 7
	if j != 0 {
		goto k
	}
	k = h
l:
	F = m.G0
	m.G0 = F + 32
	return i + k
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = 34359738422
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto d
	}
a:
	return 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(s)+20)) = 12884901942
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 14
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = 17179869238
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
k:
	k = 8 - j
	goto l
}
func Fn22933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, E, c, F, b, G, H, I, J, K, L, k, l, n, g, o int32
	var p, N, q, h int32
	var i, r, e, O, P, Q, R, s, t, u, v, w, x, j, d, S float64
	var T, y, z, A, U, B, C, V, W float64
	var D int64
	f = 0
	E = m.G0
	c = E - 80
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if f < F {
		h = f
		goto a
	}
	i = base.F64_mul(base.F64_convert_i32_s(l1), float64(8.64e+07))
	b = c + 8
	if l0 != 0 {
		goto b
	}
	r = base.F64_add(i, float64(-2.88e+07))
c:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*float64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+56)) = uint8(k)
	e = math.Float64frombits(uint64(0x7ff8000000000000))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = e
	l = c + 24
	O = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(O)&9223372036854775807) {
		goto d
	}
e:
	V = *(*float64)(unsafe.Add(a, uint32(l)))
	W = *(*float64)(unsafe.Add(a, _consts[153]))
	n = 12
	g = base.I32_rem_s(base.I32_trunc_sat_f64_s(base.F64_div(base.F64_mul(V, float64(6)), W))+2, n)
	if g <= 0 {
		goto f
	}
	o = g
g:
	p = 0
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N <= p {
		goto h
	}
	q = p
i:
	h = q
a:
	m.G0 = c + 80
	return h
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+24))
	m.T0[H].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, l0, i, 0, c+8, c+76, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < J {
		h = f
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+76))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = base.F64_sub(i, base.F64_convert_i32_s(K+L))
	goto c
j:
	return 0
d:
	P = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(9218868437227405312 < uint64(base.I64_reinterpret_f64(P)&9223372036854775807)) == 0 {
		goto k
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)))
	s = base.F64_div(base.F64_add(R, float64(2.1086676e+14)), float64(8.64e+07))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = s
	t = s
l:
	u = base.F64_mul(base.F64_add(t, float64(-2.4478915e+06)), float64(0.017202791632524146))
	v = float64(6.283185307179586)
	w = float64(-6.283185307179586)
	x = base.F64_add(base.F64_add(base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(u, v)), w), u), float64(4.87650757829735)), float64(-4.935239984568769))
	j = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(x, v)), w), x)
	*(*float64)(unsafe.Add(a, uint32(c+32))) = j
	d = j
m:
	S = Fn27830(m, d)
	a = m.M
	T = Fn27852(m, d)
	a = m.M
	y = float64(-0.016713)
	z = base.F64_sub(base.F64_add(base.F64_mul(T, y), d), j)
	A = base.F64_sub(d, base.F64_div(z, base.F64_add(base.F64_mul(S, y), float64(1))))
	if base.F64_gt(base.F64_abs(z), float64(1e-05)) != 0 {
		d = A
		goto m
	}
	U = Fn27855(m, base.F64_mul(A, float64(0.5)))
	a = m.M
	B = Fn27824(m, base.F64_mul(U, float64(1.016855026112798)))
	a = m.M
	C = base.F64_add(base.F64_add(B, B), float64(4.935239984568769))
	*(*float64)(unsafe.Add(a, uint32(l))) = base.F64_add(base.F64_mul(base.F64_floor(base.F64_div(C, float64(6.283185307179586))), float64(-6.283185307179586)), C)
	goto e
k:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+8))
	t = Q
	goto l
f:
	o = g + n
	goto g
h:
	q = o
	goto i
}
func Fn23072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, p, q, r, c, s, g, d, h, f, t, j, u, v, w int32
	var x, k, y, i, z, l, A, B, C, D, E, F, G int32
	var e, n int64
	_, _, _, _ = s, B, D, F
	o = m.G0
	b = o - 416
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if q == 0 {
		goto d
	}
	c = b + 24
	*(*int32)(unsafe.Add(a, uint32(c))) = 23895680
	s = Fn23205(m, b+28)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(c)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b + 176
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23911364
	d = b + 312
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23908372
	f = b + 376
	t = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(t)
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = 9355702
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn23568(m, d, b+8, l4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23587(m, v+752, c, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l3 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < x {
		goto c
	}
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = Fn23241(m, b+392, l3, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if k < 0 {
		goto e
	}
	l = k >> 5
f:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	Fn23232(m, c, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn23242(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 24307336
	D = Fn23228(m, c, b+392, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn23760(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 416
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26629(m, l2)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto b
	}
a:
	return 0
e:
	l = y
	goto f
}
func Fn23315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	b := m.M
	var o, f, p, q, r, H, g int64
	var I, c, J, h, s, K, t, L, e, u, N, O, v, i, w, d int32
	var a, x, P, Q, j, y, R, S, k, T, z, U, V, W, A, l int32
	var B, C int32
	var D, n, E, F, G float64
	o = 0
	I = m.G0
	c = I - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	J = *(*int32)(unsafe.Add(b, uint32(l4)))
	if 0 < J {
		g = o
		goto a
	}
	if 12 <= uint32(l2) {
		goto d
	}
	v = l1
	i = l2
e:
	w = 1
	if i == 12 {
		goto f
	}
	d = i + w
g:
	a = v + 78
	if a&3 == 0 {
		goto h
	}
i:
	j = 22
	n = float64(30)
b:
	f = base.I64_extend_i32_s(a) - 1
	p = f * 365
	if 0 < a {
		goto j
	}
	k = 0 - a
	T = base.I32_div_u_s(k, int32(400))
	z = -1
	U = base.I32_div_u_s(k, int32(100))
	q = base.I64_extend_i32_s(1721422-int32(uint32(k)>>2)) + base.I64_extend_i32_s(T^z) + p
	r = base.I64_extend_i32_s(U ^ z)
k:
	if a&3 != 0 {
		l = 0
		goto c
	}
	V = base.I32_rem_s(a, int32(100))
	if V != 0 {
		l = 12
		goto c
	}
	W = base.I32_rem_s(a, int32(400))
	if W != 0 {
		goto l
	}
	A = 12
m:
	l = A
c:
	H = int64(*(*int16)(unsafe.Add(b, uint32(l<<1)+uint32(_consts[154]))))
	E = base.F64_add(base.F64_convert_i64_s(H+(base.I64_extend_i32_s(j)+q-r)-2440586+2440588), float64(-0.5))
	if d != 1 {
		goto n
	}
	G = E
o:
	g = base.I64_trunc_sat_f64_s(G)
a:
	m.G0 = c + 16
	return g
p:
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	g = o
	goto a
d:
	h = 12
	s = c + 8
	if 0 <= l2 {
		goto q
	}
	t = 1
	L = base.I32_div_s(l2+t, h)
	e = L - t
r:
	if s != 0 {
		goto s
	}
t:
	u = l1 + e
	*(*int32)(unsafe.Add(b, uint32(c+12))) = u
	if base.B2i32(e < 0)^base.B2i32(u < l1) != 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(b, uint32(c)+8))
	O = *(*int32)(unsafe.Add(b, uint32(c)+12))
	v = O
	i = N
	goto e
q:
	K = base.I32_div_s(l2, h)
	e = K
	goto r
s:
	*(*int32)(unsafe.Add(b, uint32(s))) = l2 - h*e
	goto t
f:
	d = w
	goto g
h:
	D = float64(31)
	x = 21
	P = base.I32_rem_s(a, int32(100))
	if P != 0 {
		j = x
		n = D
		goto b
	}
	Q = base.I32_rem_s(a, int32(400))
	if Q == 0 {
		j = x
		n = D
		goto b
	}
	goto i
j:
	y = base.I32_wrap_i64(f)
	R = base.I32_div_u_s(y, int32(400))
	S = base.I32_div_u_s(y, int32(100))
	q = base.I64_extend_i32_u(R) + (p + int64(uint64(f)>>2)&1073741823) + 1721423
	r = base.I64_extend_i32_u(S)
	goto k
l:
	A = 0
	goto m
n:
	if 7 < d {
		goto u
	}
	F = math.Float64frombits(uint64(0x8000000000000000))
v:
	B = 7
	if B <= d {
		goto w
	}
	C = d
x:
	G = base.F64_add(F, base.F64_add(base.F64_add(n, E), base.F64_convert_i32_s(C*31-62)))
	goto o
u:
	F = base.F64_convert_i32_u(d*30 - 210)
	goto v
w:
	C = B
	goto x
}
func Fn23428(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, l, h, d, b, n, o, e, p, q, r, f, s, t, u, i int32
	var g, j, v, w, x, y, k, z int32
	var A int64
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0 + 20
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	h = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if h != 0 {
		goto e
	}
	d = 9355702
f:
	b = Fn27955(m, d)
	a = m.M
	if b == 0 {
		goto g
	}
	Fn24872(m, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = Fn25405(m, b+1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	if e != 0 {
		goto h
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if q == 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	return
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = A
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u <= 0 {
		goto d
	}
	i = 0
	g = i
	j = i
j:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(v+g)))
	x = Fn23433(m, l0+4, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	k = j + 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k < z {
		g = g + 4
		j = k
		goto j
	}
	goto d
h:
	if b != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(r+b))) = uint8(f)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if base.B2i32(s == f)^base.B2i32(t == f) != 0 {
		goto c
	}
	goto b
e:
	d = h
	goto f
g:
	Fn24872(m, 0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		goto i
	}
a:
	return
k:
	base.MemoryCopy(m, e, d, b)
	goto l
}
func Fn23504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, d, s, b, t, g, c, h, f, u, j, v, w, x, y, z int32
	var A, B, k, i, C, D, E, l, n, o, F, p, q, G, H, I int32
	var J, K, L int32
	var e int64
	_, _, _, _ = t, G, I, K
	r = m.G0
	d = r - 432
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if s <= 0 {
		goto d
	}
e:
	m.G0 = d + 432
	return l2
d:
	b = d - -64
	*(*int32)(unsafe.Add(a, uint32(b))) = 23895680
	t = Fn23205(m, b+4)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b + 152
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23911364
	c = b + 288
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(h)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	f = b + 352
	u = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(u)
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9355702
	Fn23194(m, l1, c, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < w {
		goto b
	}
	Fn23587(m, l0+80, b, l4)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < y {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	z = Fn23231(m, b, l3, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if k < 0 {
		goto f
	}
	i = k >> 5
g:
	if i == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = C + i
	D = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if l < 0 {
		goto h
	}
	n = l >> 5
i:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = D + n
c:
	Fn23220(m, d, b+4)
	a = m.M
	o = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if p < o {
		goto j
	}
	q = p >> 5
k:
	G = Fn26686(m, l2, d, o, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn26647(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	K = Fn23760(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto e
	}
a:
	return 0
f:
	i = B
	goto g
h:
	n = E
	goto i
j:
	q = F
	goto k
}
func Fn23513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, j, y, z, k, d, f, l, n, c, o, p, q, r, s int32
	var t, g, h, u, v, w, x, i, A int32
	e = 0
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if b == e {
		goto a
	}
	j = base.I32_div_s(l1, int32(28))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	z = j + y
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(z)
	if 128 <= b {
		goto b
	}
	if b <= 0 {
		goto a
	}
	k = 28
	d = l1 - j*k
	f = k - d
	l = l0 + 4
	n = 0
	if b != 1 {
		goto c
	}
	u = n
	v = e
d:
	w = l + v<<2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = int32(int64(x<<(uint(d)%32))+int64(u)) & 268435455
	i = int32(uint32(x) >> (uint(f) % 32))
e:
	if i == 0 {
		goto a
	}
	A = b + 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(l+b<<2))) = i
a:
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = l0 + 8
	o = n
	p = e
f:
	q = c - 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 268435455
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(int64(r<<(uint(d)%32))+int64(o)) & s
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(int64(t<<(uint(d)%32))+int64(int32(uint32(r)>>(uint(f)%32)))) & s
	g = int32(uint32(t) >> (uint(f) % 32))
	h = p + 2
	if b&32766 != h {
		c = c + 8
		o = g
		p = h
		goto f
	}
	if b&1 == 0 {
		i = g
		goto e
	}
	u = g
	v = h
	goto d
}
func Fn23576(m *base.Module, l0 int32) {
	a := m.M
	var e, d, h, i, j, c, f, k, l, n, o, p, q, g, r, s int32
	var t, u, v, w, x int32
	var b int64
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto b
	}
c:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+48)) = uint8(c)
	b = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = 1
	Fn26629(m, l0+108)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn26629(m, l0+172)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn26629(m, l0+236)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn26629(m, l0+300)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+364)) = uint8(p)
	Fn26629(m, l0+372)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = 2
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+448)) = uint16(g)
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+440)) = uint8(r)
	*(*uint16)(unsafe.Add(a, uint32(l0)+436)) = uint16(g)
	Fn26629(m, l0+456)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn26629(m, l0+520)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn26629(m, l0+584)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn26629(m, l0+648)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+732)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+728)) = -1
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+720)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(l0)+712)) = 0
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.T0[i].(func(*base.Module, int32))(m, d)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto c
	}
a:
	return
}
func Fn23601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, b, i, c, j, k, l, n, o, p, y, e, z, d, A, B int32
	var C, D, q, E, F, G, H, f, I, r, g, s, t, J, u, K int32
	var L, h, v, N, O, P, Q, R, S, T, U, w int32
	var V, W int64
	_ = T
	x = m.G0
	b = x - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto d
	}
	w = i
e:
	m.G0 = b + 176
	return w
d:
	c = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto f
	}
	n = -1
	o = int32(*(*int8)(unsafe.Add(a, uint32(l0)+10)))
	if o < 0 {
		e = n
		goto b
	}
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if p < 0 {
		e = n
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[155])))
	e = y + p
b:
	z = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[156])))
	d = z
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto h
	}
	A = Fn27955(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
i:
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn23602(m, b+24, b+8, l2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn23603(m, b+112, b+24, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	q = 4
	Fn23604(m, l1+q, b+112|q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	Fn24872(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = H
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = W
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	Fn24872(m, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if 0 < r {
		goto j
	}
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if N != 0 {
		goto l
	}
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if Q != 0 {
		goto n
	}
c:
	T = Fn23371(m, b+36)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = l1
	goto e
f:
	k = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if k != 0 {
		goto o
	}
	l = 9355702
p:
	d = l
	goto g
o:
	l = k
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto i
a:
	return 0
j:
	g = f
	s = r
	t = 0
q:
	J = *(*int32)(unsafe.Add(a, uint32(b)+120))
	u = *(*int32)(unsafe.Add(a, uint32(J+g)))
	if u != 0 {
		goto r
	}
	h = s
s:
	v = t + 1
	if v < h {
		g = g + 4
		s = h
		t = v
		goto q
	}
	goto k
r:
	Fn24872(m, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = L
	goto s
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn25407(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto m
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn25407(m, R)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, d, b, D, E, g, F, G, c, H, k, I, l, J, K, L int32
	var N, O, e, s, P, Q, n, j, t, R, f, o, p, S, h, T int32
	var U, V, W, X, Y, Z, aa, ab int32
	var u, i, v, w, x, y, z, A, B, q, r int64
	var ac float64
	_, _ = Y, aa
	C = m.G0
	d = C - 112
	m.G0 = d
	b = Fn23174(m, d+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	E = m.G0
	g = E - 16
	m.G0 = g
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < F {
		goto c
	}
	Fn23177(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn25405(m, 64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = 23908372
	v = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	Fn23568(m, c, g, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	N = Fn23569(m, c, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ac = Fn23553(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = ac
c:
	m.G0 = g + 16
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	Y = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, b, l2, l3, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn23181(m, b)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		m.G0 = d + 112
		return l2
	}
a:
	return 0
d:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.T0[K].(func(*base.Module, int32))(m, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = 0
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+44))
	n = P + Q
	j = s + n - 1
	if 0 <= j {
		goto g
	}
	q = w
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if T&1 != 0 {
		goto i
	}
	r = q
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	if uint64(r+2147483648) <= 4294967295 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	goto c
g:
	t = 2
	x = *(*int64)(unsafe.Add(a, uint32(e)+48))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+56)))
	f = j - n
	y = w
	o = j<<(uint(t)%32) - n<<(uint(t)%32)
	z = base.I64_extend_i32_u(j) + 1
l:
	if R&1 != 0 {
		goto m
	}
	if 15 < uint32(f) {
		h = 0
		goto b
	}
	h = base.I32_wrap_i64(int64(uint64(x)>>(uint(base.I64_extend_i32_u(o))%64))) & 15
b:
	A = base.I64_extend8_s(base.I64_extend_i32_u(h)) + y*10
	B = z - 1
	if 0 < B {
		f = f - 1
		y = A
		o = o - 4
		z = B
		goto l
	}
	q = A
	goto h
m:
	p = 0
	if f < p {
		h = p
		goto b
	}
	if s <= f {
		h = p
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_wrap_i64(x)))))
	h = S
	goto b
i:
	r = 0 - q
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	goto c
}
func Fn23980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n int64
	var d, o, p, e, q, r, f, s, t, u, v, g, w, x, y, z int32
	var h, A, B, C, D, b, i, j, c, E, F, G, H int32
	_, _ = o, q
	k = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = k
	d = 12
	o = Fn26655(m, l0+d, l1+d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 76
	q = Fn26655(m, l0+e, l1+e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+148))
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+140))
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = n
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if f != 0 {
		goto c
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+156))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+156)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if g != 0 {
		goto e
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if h != 0 {
		goto g
	}
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+164)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if b != 0 {
		goto i
	}
j:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+168)) = 0
	return l0
a:
	return 0
c:
	s = Fn26540(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn24872(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	w = Fn26540(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn24872(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	A = Fn26540(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn24872(m, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	i = b - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto k
	}
b:
	Fn24872(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
k:
	c = j<<6 + b + -64
l:
	E = Fn26647(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != E {
		c = c + -64
		goto l
	}
	goto b
	goto b
}
func Fn24132(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, c, w, x, y, b, j, z, A, o, p, g, k, B, d, C int32
	var D, E, F, h, q, G, H, I, r, l, J, K, L, s, N, O int32
	var n, P, e, Q, R, S, T, i, t, U, V, W, u, X, Y, Z int32
	var aa, ab int32
	var f, ac, ad int64
	_, _ = N, aa
	v = m.G0
	c = v - 80
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < w {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if x == 0 {
		goto f
	}
	b = c + 8
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(j)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23908372
	Fn23566(m, b, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn23549(m, b, -20, 4, l5)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o < p {
		goto g
	}
	g = p
h:
	if g < 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24103(m, X, 0, l2, Y+l3, l4, l5)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
e:
	aa = Fn23530(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
d:
	m.G0 = c + 80
	return
f:
	Fn24120(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	return
g:
	g = o
	goto h
i:
	k = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = g - B
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if C == 1 {
		goto j
	}
	if 15 < uint32(d) {
		h = k
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+48))
	h = base.I32_wrap_i64(int64(uint64(ac)>>(uint(base.I64_extend_i32_u(d<<2))%64))) & 15
b:
	q = base.I32_extend8_s(h)
k:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24103(m, G, base.I64_extend_i32_s(q), l2, H+l3, l4, l5)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	r = g + 1
	if r == 0 {
		goto e
	}
	l = r
l:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if J != 0 {
		goto m
	}
n:
	n = 0
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = l - P
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if Q == 1 {
		goto o
	}
	if 15 < uint32(e) {
		i = n
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	i = base.I32_wrap_i64(int64(uint64(ad)>>(uint(base.I64_extend_i32_u(e<<2))%64))) & 15
c:
	t = base.I32_extend8_s(i)
p:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24103(m, U, base.I64_extend_i32_s(t), l2, V+l3, l4, l5)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	u = l + 1
	if u != 0 {
		l = u
		goto l
	}
	goto e
j:
	if d < 0 {
		h = k
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D <= d {
		h = k
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+48))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+d))))
	q = base.I32_extend8_s(F)
	goto k
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = 32
	*(*uint16)(unsafe.Add(a, uint32(c)+78)) = uint16(L)
	s = 0
	N = Fn26644(m, l2, l3+K, s, c+78, s, 1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto n
o:
	if e < 0 {
		i = n
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R <= e {
		i = n
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+e))))
	t = base.I32_extend8_s(T)
	goto p
}
func Fn24765(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, u, b, e, v, d, w, f, i, j, x, k, l, n, y, z int32
	var A, B, o, C, D, E, F, G, H, p, I, J, g, K, h, q int32
	var L, r, s, t, N, O int32
	var P int64
	_, _ = I, N
	c = 0
	u = m.G0
	b = u - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if d != 0 {
		goto b
	}
	l = c
	n = c
c:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Fn26687(m, b+24, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 38
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(z)
	A = Fn26628(m, b+24, b+88, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C = Fn26628(m, A, o, 0, -1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 35
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(E)
	F = Fn26628(m, C, b+88, 0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if H != 0 {
		goto d
	}
	p = 83
e:
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(p)
	I = Fn26628(m, F, b+88, 0, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	g = b + 24
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if h&2 != 0 {
		goto f
	}
	q = K
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 0 {
		goto h
	}
	r = h >> 5
i:
	s = Fn26908(m, q, r)
	a = m.M
	if uint32(s) <= 1 {
		goto j
	}
	t = s
k:
	N = Fn26647(m, b+24)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	m.G0 = b + 96
	return t
b:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if w == 0 {
		goto l
	}
	f = d + 2
	i = c
m:
	j = i + 1
	x = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if x != 0 {
		f = f + 2
		i = j
		goto m
	}
	k = j
n:
	l = d
	n = k
	goto c
l:
	k = c
	goto n
a:
	return 0
d:
	p = 76
	goto e
f:
	q = b + 30
	goto g
h:
	r = L
	goto i
j:
	t = 1
	goto k
}
func Fn25031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, q, b, r, d, s, k, e, t, u, v, w, x, c, y, z int32
	var l, A, B, g, C, D, n, h, E, i, F, o, G, p, H, I int32
	var J, K, j int32
	var L int64
	_, _ = H, J
	f = 0
	q = m.G0
	b = q - 160
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l5)))
	if r <= f {
		goto h
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < y {
		j = f
		goto d
	}
	if l2 < -1 {
		goto e
	}
	if l4 < 0 {
		goto e
	}
	if l3 == 0 {
		goto f
	}
	if l4 != 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	j = f
d:
	m.G0 = b + 160
	return j
h:
	if l0 == 0 {
		goto i
	}
	d = 3
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s != 944111087 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != 944111087 {
		c = d
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if u != 2 {
		c = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if v != 0 {
		c = d
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if w != 0 {
		c = d
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if x == 0 {
		goto c
	}
	c = d
a:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	goto c
i:
	c = 1
	goto a
f:
	if l2 < 0 {
		goto j
	}
	l = l2
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l1
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn26649(m, b+96, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 24307284
	g = Fn25029(m, l0, b+96, b+24, l5)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l5)))
	if D <= 0 {
		goto l
	}
	p = f
m:
	H = Fn26647(m, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = Fn26647(m, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	j = p
	goto d
j:
	z = Fn27955(m, l1)
	a = m.M
	l = z
	goto k
b:
	return 0
l:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	h = int32(*(*int16)(unsafe.Add(a, uint32(b)+28)))
	if h&17 != 0 {
		i = n
		goto g
	}
	if h&2 != 0 {
		i = g + 6
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i = E
g:
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 0 {
		goto n
	}
	o = h >> 5
o:
	Fn26912(m, l3, l4, b+20, i, o, -1, l5)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	p = G
	goto m
n:
	o = F
	goto o
}
func Fn25229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, q, d, i, j, k, r, e, s, t, u, f, v, w, x int32
	var l, g, y, z, A, h, B, C, D, E, n, F, o, b, G int32
	c = l1
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < 0 {
		goto f
	}
	if c != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int8)(unsafe.Add(a, uint32(l0)+24)))
	if 0 <= r {
		g = k
		goto b
	}
	e = k
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e <= s {
		o = -1
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+40))
	f = m.T0[u].(func(*base.Module, int32, int32) int32)(m, d, e-1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	if f < 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(f) < 65536 {
		goto j
	}
	l = -2
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x + l
	b = f
a:
	G = m.G0
	m.G0 = G + 32
	return b
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b = o
	goto a
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g < y {
		goto l
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(F)
	o = -1
	goto c
f:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	e = i
	goto h
g:
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(c)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	g = j
	goto b
d:
	return 0
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	b = -1
	goto a
j:
	l = -1
	goto k
l:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+40))
	h = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	if h < 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < 65536 {
		goto n
	}
	n = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E + n
	b = h
	goto a
m:
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	b = -1
	goto a
n:
	n = 1
	goto o
}
func Fn25513(m *base.Module) int32 {
	a := m.M
	var c, f, d, g, h, i, j, e, p, q, k, l, b, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, G, H, n, o int32
	var I int32
	_, _, _, _, _, _, _, _, _ = p, r, t, v, x, z, B, D, F
	c = *(*int32)(unsafe.Add(a, _consts[157]))
	if c != 0 {
		goto c
	}
d:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[158])) = n
	*(*int32)(unsafe.Add(a, _consts[157])) = n
	o = *(*int32)(unsafe.Add(a, _consts[159]))
	if o != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, _consts[160])) = 0
	return 1
c:
	f = c - 4
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto b
	}
	g = c + d*36
	h = d & 7
	if h != 0 {
		goto g
	}
	l = g
h:
	if uint32((d-1)&1073741823) < 7 {
		goto b
	}
	b = l - 288
i:
	r = Fn25523(m, b+252)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn25523(m, b+216)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25523(m, b+180)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn25523(m, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn25523(m, b+108)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn25523(m, b+72)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn25523(m, b+36)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn25523(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b != c {
		b = b - 288
		goto i
	}
b:
	Fn24872(m, f)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto d
g:
	i = g
	j = h
j:
	e = i - 36
	p = Fn25523(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = j - 1
	if k != 0 {
		i = e
		j = k
		goto j
	}
	l = e
	goto h
a:
	return 0
e:
	Fn26371(m, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = 0
	goto f
}
func Fn25577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, ac, c, ad, F, G, H, g, I, j, k, J, l, ae, af, K int32
	var n, L, o, p, N, ag, q, r, s, h, t, ah, ai, O, P, u int32
	var v, w, x, Q, y, R, aj, S, ak, al, T, e, am, an, ao, ap int32
	var i, z, aq, ar, as, at, A, d, B, C, au, U, D, V, W, av int32
	var X, aw, ax, Y, E, Z, ay, az, aA, aB, aC, aD, aE, aa, ab, aF int32
	var b int32
	f = 0
	ac = m.G0
	c = ac - 32
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, uint32(l6)))
	if f < ad {
		b = f
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if G != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if N <= 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = N
	s = F
j:
	h = int32(uint32(r+s) >> 1)
	t = *(*int32)(unsafe.Add(a, uint32(ag+h<<2)))
	if 0 <= t {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+12))
	O = ai + t&2147483647
l:
	P = Fn27948(m, l2, O)
	a = m.M
	if P < 0 {
		goto m
	}
	if P == 0 {
		w = h
		x = q
		goto d
	}
	u = r
	v = h + 1
n:
	if v < u {
		r = u
		s = v
		goto j
	}
	e = 0
c:
	if e == 0 {
		goto o
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+40))
	m.T0[an].(func(*base.Module, int32, int32, int32))(m, c+16, l3, l6)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ap {
		b = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l5))) = i
	if i == 0 {
		goto p
	}
	if i <= 0 {
		goto e
	}
	z = Fn25405(m, i<<2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if z == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn25407(m, ar)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = z
	at = *(*int32)(unsafe.Add(a, uint32(l5)))
	if at <= 0 {
		b = 1
		goto a
	}
	A = z
	d = 0
q:
	B = c + 16
	C = 0
	if d < C {
		E = C
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if au <= d {
		E = C
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U != 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+d<<2)))
	Y = ax
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = Y
	E = 1
f:
	if E != 0 {
		goto t
	}
g:
	aa = 1
	ab = d + aa
	aF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if ab < aF {
		A = A + 4
		d = ab
		goto q
	}
	b = aa
a:
	m.G0 = c + 32
	return b
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q != 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(ak+w<<2)))
	T = al
v:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = T
	e = 1
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if H <= 0 {
		goto w
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I = *(*int32)(unsafe.Add(a, uint32(g)+20))
	j = H
	k = F
x:
	J = j + k
	l = int32(*(*uint16)(unsafe.Add(a, uint32(G+J&-2))))
	if l < I {
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = af + l + (0 - I)
z:
	n = int32(uint32(J) >> 1)
	L = Fn27948(m, l2, K)
	a = m.M
	if L < 0 {
		goto A
	}
	if L == 0 {
		w = n
		x = g
		goto d
	}
	o = j
	p = n + 1
B:
	if p < o {
		j = o
		k = p
		goto x
	}
	e = 0
	goto c
w:
	e = 0
	goto c
y:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = ae + l
	goto z
A:
	o = n
	p = k
	goto B
i:
	e = 0
	goto c
k:
	ah = *(*int32)(unsafe.Add(a, uint32(q)+4))
	O = ah + t
	goto l
m:
	u = h
	v = s
	goto n
u:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(Q+w<<1))))
	R = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if R <= y {
		goto C
	}
	S = y
D:
	T = S | 1610612736
	goto v
C:
	aj = *(*int32)(unsafe.Add(a, uint32(x)+28))
	S = aj + (y - R)
	goto D
o:
	b = 1
	goto a
b:
	return 0
p:
	b = 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	b = f
	goto a
r:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(U+d<<1))))
	V = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if W <= D {
		goto E
	}
	X = D
F:
	Y = X | 1610612736
	goto s
E:
	av = *(*int32)(unsafe.Add(a, uint32(V)+28))
	X = av + (D - W)
	goto F
t:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	ay = *(*int32)(unsafe.Add(a, uint32(l3)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, l3, c+12, l6)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	aC = Fn25561(m, l0+4, aA, l6)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	aE = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < aE {
		b = Z
		goto a
	}
	goto g
	goto g
}
func Fn25671(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, e, C, j, d, D, n, o, b, p, E, c, F, G, H, I int32
	var J, f, K, q, L, r, s, k, t, u, N, l, v, w, O, x int32
	var P, y, Q, g, z, A, B, h int32
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) <= uint32(C) {
		h = i
	} else {
		j = e - 2
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j
		d = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
		if d&64512 != 56320 {
			b = d
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			if uint32(j) <= uint32(D) {
				b = d
			} else {
				n = e - 4
				o = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
				if o&64512 != 55296 {
					b = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n
					b = d + o<<10 - 56613888
				}
			}
		}
		if b&-1024 == 55296 {
			h = i
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)))
			E = int32(*(*uint16)(unsafe.Add(a, uint32(p)+6)))
			if uint32(b) < uint32(E) {
				h = i
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(p)+32))
				F = *(*int32)(unsafe.Add(a, uint32(c)+4))
				if uint32(b) <= 65535 {
					G = *(*int32)(unsafe.Add(a, uint32(c)))
					H = int32(*(*uint16)(unsafe.Add(a, uint32(G+int32(uint32(b)>>5)&134217726))))
					g = H + b&63
				} else {
					if uint32(b) <= 1114111 {
						I = *(*int32)(unsafe.Add(a, uint32(c)+16))
						if I <= b {
							J = *(*int32)(unsafe.Add(a, uint32(c)+12))
							g = J - 2
						} else {
							f = *(*int32)(unsafe.Add(a, uint32(c)))
							K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+22)))
							if K != 0 {
								q = 128
							} else {
								q = 2040
							}
							L = int32(*(*uint16)(unsafe.Add(a, uint32(f+b>>14<<1+q))))
							r = int32(*(*int16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>8)&62+L<<1))))
							s = r & 65535
							k = int32(uint32(b) >> 4)
							t = k & 31
							if 0 <= r {
								u = 1
								N = int32(*(*uint16)(unsafe.Add(a, uint32(f+t<<(uint(u)%32)+s<<(uint(u)%32)))))
								y = N
							} else {
								l = 1
								v = 2
								w = f + s&32767<<(uint(l)%32) + k&24<<(uint(l)%32) + int32(uint32(t)>>(uint(v)%32))&6
								O = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
								x = k & 7 << (uint(l) % 32)
								P = int32(*(*uint16)(unsafe.Add(a, uint32(w+x)+2)))
								y = O<<(uint(x+v)%32)&196608 | P
							}
							g = y + b&15
						}
					} else {
						Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
						g = Q - 1
					}
				}
				z = 1
				A = int32(*(*uint16)(unsafe.Add(a, uint32(F+g<<(uint(z)%32)))))
				if 64511 < uint32(A) {
					B = int32(uint32(A) >> (uint(z) % 32))
				} else {
					B = 0
				}
				h = B
			}
		}
	}
	return h & 255
}
func Fn25931(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, p, d, b, q, c, r, s, t, j, u, k, l, e, h, v int32
	var w, x, f, y, z, n, A, B, C, o, D, E, F, G, H, I int32
	var i int32
	var J int64
	g = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	b = Fn25405(m, 144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		i = g
		goto b
	}
	c = d + 12
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	*(*int32)(unsafe.Add(a, uint32(b))) = 24041400
	J = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = J
	s = Fn26999(m, b+116, 15796, 0, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if j < u {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < k {
		goto f
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
c:
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F <= 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	i = g
b:
	m.G0 = d + 16
	return i
a:
	return 0
f:
	l = l0 + 116
	e = 0
i:
	h = 0
	if e < h {
		f = h
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v <= e {
		f = h
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w+e<<2)))
	f = x
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	n = m.T0[z].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if n != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < B {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
e:
	Fn27005(m, s, n, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = e + 1
	if k != o {
		e = o
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < D {
		goto c
	}
	goto g
h:
	i = b
	goto b
}
func Fn26013(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, d, j, k, l, b, e, f, c, g, h, n int32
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
	k = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[161]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+k<<1)+uint32(_consts[162]))))
	b = l0&31 + l<<2
a:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[162]))))
	if e&768 == 0 {
		goto b
	}
	f = base.I32_extend16_s(e) >> 13
	if f != -4 {
		goto e
	}
	c = -156
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163])))
	h = g & 2097151
	if h == l0 {
		goto g
	}
	if l0 < h {
		goto b
	}
	if c != 0 {
		c = c + 4
		goto f
	}
b:
	return l0
e:
	return l0 + f
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[162]))))
	b = l0&31 + i<<2
	goto a
d:
	if uint32(l0) < 56320 {
		goto h
	}
	d = 0
i:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+d)+uint32(_consts[162]))))
	b = l0&31 + j<<2
	goto a
h:
	d = 640
	goto i
g:
	n = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>19)&8188)+uint32(_consts[164])))
	return n & 2097151
}
func Fn26498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, aj, ak, al, d, am, C, an, D, E, e, ao, F, G, c, H int32
	var ap, aq, ar, I, k, J, K, L, l, N, f, as, n, at, O, o int32
	var p, P, g, q, r, Q, R, s, t, S, T, U, h, u, V, au int32
	var W, v, w, X, Y, x, Z, aa, ab, i, y, j, ac, z, ad, A int32
	var ae, av, aw, ax, b, ay, af, az, ag, ah, ai int32
	B = 0
	if l4 == B {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if aj <= 0 {
		goto j
	}
	ai = B
k:
	return ai
i:
	return 0
j:
	if 3 < l1 {
		goto e
	}
	if l3 < 0 {
		goto e
	}
	if l2 != 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	return 0
f:
	if uint32(l0) <= 1114111 {
		goto l
	}
m:
	d = 0
	if l4 == d {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < am {
		goto b
	}
	if d < l3 {
		goto n
	}
	if l3 == d {
		goto o
	}
	D = 15
p:
	E = D
q:
	*(*int32)(unsafe.Add(a, uint32(l4))) = E
b:
	return d
r:
	e = *(*int32)(unsafe.Add(a, _consts[165]))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = e + ao
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G != 0 {
		goto s
	}
t:
	if l1 == 2 {
		goto u
	}
	aw = Fn26500(m, e, l0, l1, l2, l3&65535)
	a = m.M
	b = aw
c:
	if l4 == 0 {
		goto a
	}
	if b < 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ay {
		goto a
	}
	if b < l3 {
		goto v
	}
	if l3 == b {
		goto w
	}
	ag = 15
x:
	ah = ag
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ah
a:
	ai = b
	goto k
l:
	ak = Fn26499(m, l4)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto z
	}
	if ak != 0 {
		goto r
	}
	goto m
z:
	return 0
n:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+d))) = uint8(C)
	an = *(*int32)(unsafe.Add(a, uint32(l4)))
	if an == -124 {
		E = C
		goto q
	}
	goto b
o:
	D = -124
	goto p
A:
	ax = Fn26502(m, c, l0, l1, l2, l3&65535)
	a = m.M
	b = ax
	goto c
s:
	c = F + 4
	H = G
B:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ap) <= uint32(l0) {
		goto C
	}
D:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	I = H - 1
	if I != 0 {
		c = c + ar
		H = I
		goto B
	}
	goto t
C:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(l0) <= uint32(aq) {
		goto A
	}
	goto D
u:
	k = l3 & 65535
	J = Fn26500(m, e, l0, 2, l2, k)
	a = m.M
	if J != 0 {
		b = J
		goto c
	}
	if l0 < 64976 {
		goto g
	}
	K = 30
	if uint32(l0) < 65008 {
		f = K
		goto d
	}
	if 1114111 < uint32(l0) {
		goto g
	}
	L = 65534
	if l0&L == L {
		f = K
		goto d
	}
g:
	l = Fn26041(m, l0)
	a = m.M
	if l == 18 {
		goto E
	}
	if 32 < uint32(l) {
		n = 8640610
		goto F
	}
	f = l
d:
	as = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[166])))
	n = as
F:
	if k != 0 {
		goto G
	}
	o = l2
	p = 0
H:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if P != 0 {
		goto I
	}
	h = o
	u = p
	V = 3
J:
	if u&65535 != 0 {
		goto K
	}
	v = h
	w = 0
L:
	if l0 != 0 {
		goto M
	}
	i = 4
N:
	if w&65535 == 0 {
		goto h
	}
	y = l0
	j = i
	ac = w
O:
	z = y & 15
	if uint32(z) < 10 {
		goto P
	}
	ad = z + 55
Q:
	*(*uint8)(unsafe.Add(a, uint32(j+(v-1)))) = uint8(ad)
	A = ac - 1
	ae = y >> 4
	if base.B2i32(ae == 0)&base.B2i32(j < 2) != 0 {
		goto R
	}
	if A&65535 != 0 {
		y = ae
		j = j - 1
		ac = A
		goto O
	}
R:
	if A&65535 == 0 {
		goto h
	}
	av = 62
	*(*uint8)(unsafe.Add(a, uint32(v+i))) = uint8(av)
h:
	b = (i + V) & 65535
	goto c
E:
	if l0&-1024 == 55296 {
		goto S
	}
	N = 32
T:
	f = N
	goto d
S:
	N = 31
	goto T
G:
	at = 60
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(at)
	O = 1
	o = l2 + O
	p = k - O
	goto H
I:
	g = o
	q = p
	r = 1
	Q = P
U:
	if q&65535 != 0 {
		goto V
	}
	s = g
	t = 0
W:
	S = 1
	T = r + S
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n+T&65535-S))))
	if U != 0 {
		g = s
		q = t
		r = T
		Q = U
		goto U
	}
	h = s
	u = t
	V = r + 3
	goto J
V:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Q)
	R = 1
	s = g + R
	t = q - R
	goto W
K:
	au = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(au)
	W = 1
	v = h + W
	w = u - W
	goto L
M:
	X = 0
	Y = l0
X:
	x = X + 1
	Z = Y >> 4
	if Z != 0 {
		X = x
		Y = Z
		goto X
	}
	aa = 4
	if uint32(x) <= uint32(aa) {
		goto Y
	}
	ab = x
Z:
	i = ab
	goto N
Y:
	ab = aa
	goto Z
P:
	ad = z | 48
	goto Q
v:
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+b))) = uint8(af)
	az = *(*int32)(unsafe.Add(a, uint32(l4)))
	if az == -124 {
		ah = af
		goto y
	}
	goto a
w:
	ag = -124
	goto x
}
func Fn26689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, C, b, D, f, l, d, E, n, o, g, p, q, r, s int32
	var F, t, e, u, v, h, w, i, x, y, z, j, A, B, G, H int32
	var I int32
	_ = G
	if l2 <= l1 {
		goto c
	}
	k = l2 - l1
	c = Fn25405(m, k<<1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if 0 <= l1 {
		goto d
	}
	d = 0
e:
	if l2 < 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = b >> 5
	if b < 0 {
		goto g
	}
	g = o
h:
	if l2 < g {
		goto i
	}
	p = g
j:
	q = o
	r = n
	s = p
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b&2 != 0 {
		goto l
	}
	t = F
m:
	if b < 0 {
		goto n
	}
	e = q
o:
	if d < e {
		goto p
	}
	u = e
q:
	v = 0
	if v <= d {
		goto r
	}
	h = v
s:
	w = t + h<<1
	if w == c {
		goto b
	}
	i = s - d
	x = e - h
	if i < x {
		goto t
	}
	y = x
u:
	z = 0
	if z <= i {
		goto v
	}
	j = z
w:
	if j <= 0 {
		goto b
	}
	A = j << 1
	if A == 0 {
		goto b
	}
	base.MemoryCopy(m, c, w, A)
b:
	B = 0
	G = Fn26644(m, l0, l3, B, c, B, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn25407(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < 0 {
		goto x
	}
	f = b >> 5
y:
	if l1 < f {
		goto z
	}
	l = f
A:
	d = l
	goto e
x:
	f = D
	goto y
z:
	l = l1
	goto A
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = b >> 5
	r = E
	s = 0
	goto k
g:
	g = n
	goto h
i:
	p = l2
	goto j
l:
	t = l0 + 6
	goto m
n:
	e = r
	goto o
p:
	u = d
	goto q
r:
	h = u
	goto s
t:
	y = i
	goto u
v:
	j = y
	goto w
}
func Fn27208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, r, s, t, j, u, f, v, g, e, k, l, w, c, n int32
	var h, i, x, o, y, d int32
	var p, z, A, B int64
	q = m.G0
	b = q - 32
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	r = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	t = *(*int32)(unsafe.Add(a, _consts[167]))
	j = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, 1, l0, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if 0 < j {
		goto e
	}
	if j != 0 {
		goto f
	}
	n = 9237927
g:
	h = n
c:
	i = 0
	Fn27161(m, l0, h, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		d = i
		goto b
	}
	m.T0[o].(func(*base.Module, int32, int32))(m, l0, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = i
b:
	m.G0 = b + 32
	return d
a:
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f != 0 {
		goto h
	}
	c = Fn27977(m, 24)
	a = m.M
	if c == 0 {
		h = 8397341
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = 18285
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = 18286
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	d = 1
	goto b
h:
	v = Fn27955(m, f)
	a = m.M
	g = v + 1
	e = Fn27977(m, g)
	a = m.M
	if e == 0 {
		goto d
	}
	if g == 0 {
		goto d
	}
	base.MemoryCopy(m, e, f, g)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = e
	if e == 0 {
		h = 8397341
		goto c
	}
	k = 1
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l == 0 {
		d = k
		goto b
	}
	m.T0[l].(func(*base.Module, int32, int32))(m, l0, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = k
	goto b
f:
	n = 8922654
	goto g
}
func Fn27266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var i, j, f, b, g, k, a, l, n, y, o, p, z, A, q, d int32
	var h, B, r, e, s, t, u, v, w, x, C int32
	i = 0
	if l2 <= i {
		goto c
	}
	f = l0
	b = l1
	g = i
	k = l2 + 1
d:
	a = *(*int32)(unsafe.Add(c, uint32(f)))
	if a != 0 {
		goto e
	}
	w = b
	x = g
f:
	C = 0
	*(*uint8)(unsafe.Add(c, uint32(w))) = uint8(C)
	return x
c:
	j = 0
	*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(j)
	return j
e:
	if uint32(a) <= 127 {
		goto g
	}
	if uint32(a) <= 2047 {
		goto h
	}
	if uint32(a) <= 65535 {
		goto i
	}
	o = 63
	p = 128
	z = int32(uint32(a)>>6)&o | p
	*(*uint8)(unsafe.Add(c, uint32(b)+2)) = uint8(z)
	A = int32(uint32(a)>>12)&o | p
	*(*uint8)(unsafe.Add(c, uint32(b)+1)) = uint8(A)
	q = int32(uint32(a)>>18)&7 | -16
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(q)
	d = q
	h = 3
a:
	B = a&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(h+b))) = uint8(B)
	if d&224 == 192 {
		e = 2
		goto b
	}
	if d&240 == 224 {
		goto j
	}
	r = 4
k:
	e = r
b:
	s = e + b
	t = e + g
	u = 1
	v = k - u
	if u < v {
		f = f + 4
		b = s
		g = t
		k = v
		goto d
	}
	w = s
	x = t
	goto f
g:
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(a)
	e = 1
	goto b
h:
	l = int32(uint32(a)>>6) | -64
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(l)
	d = l
	h = 1
	goto a
i:
	n = int32(uint32(a)>>12) | -32
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(n)
	y = int32(uint32(a)>>6)&63 | 128
	*(*uint8)(unsafe.Add(c, uint32(b)+1)) = uint8(y)
	d = n
	h = 2
	goto a
j:
	r = 3
	goto k
}
func Fn27431(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, i, j, k, l, n, o, p, e, z, q, A, r, B, s int32
	var C, t, D, u, E, v, F, w, x, G, y, g, h, f, d int32
	c = 0
	a = c
	i = c
	j = c
	k = c
	l = c
	n = c
	o = c
	p = c
	for {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+a))))
		z = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[168]))))
		q = i | (e ^ z)
		A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[169]))))
		r = p | (e ^ A)
		B = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[170]))))
		s = o | (e ^ B)
		C = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[171]))))
		t = n | (e ^ C)
		D = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[172]))))
		u = l | (e ^ D)
		E = int32(*(*uint8)(unsafe.Add(b, uint32(a+24423952 - -64))))
		v = k | (e ^ E)
		F = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[173]))))
		w = j | (e ^ F)
		x = a + 1
		if x != 31 {
			a = x
			i = q
			j = w
			k = v
			l = u
			n = t
			o = s
			p = r
			continue
		}
		break
		break
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(l0+31))))
	y = 127
	g = G & y
	h = g ^ y
	f = 255
	d = 1
	return int32(uint32((r|h)&f-d|((h|s)&f-d|((h|t)&f-d|((u|(g^122))&f-d|((v|(g^5))&f-d|((g|w)&f-d|((g|q)&f-d)))))))>>8) & d
}
func Fn27467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, o, p, E, q, r, d, h, s, F, G, H, i, t int32
	var u, e, j, v, I, J, K, k, w, L, f, N, l, g, x, n int32
	var y, z, b, O, A, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+228))))
	if D == 0 {
		goto a
	}
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return 0
a:
	o = l0 + 224
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p - 167 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		r = p
	}
g:
	d = l0 + (r + 0)
	h = l0 + 229
	s = 1
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	i = 1
	t = s - i
	if t != 0 {
		d = d + i
		h = h + i
		s = t
		goto h
	}
	u = 128
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	e = l0 + 167
	j = c + 15
	v = 1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = I ^ J
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		j = j + k
		v = w
		goto j
	}
	Fn27368(m, l0)
	a = m.M
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+228))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	goto b
f:
	Fn27368(m, l0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = q
	goto g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+229))))
	u = E ^ -128
	goto i
c:
	f = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	l = N
	g = 0
k:
	if l == 168 {
		goto l
	}
	n = l
m:
	y = 168 - n
	z = l2 - g
	if uint32(y) < uint32(z) {
		goto n
	}
	b = z
o:
	if b != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	A = O + b
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = g + b
	if uint32(B) < uint32(l2) {
		l = A
		g = B
		goto k
	}
	goto d
l:
	Fn27368(m, l0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	n = x
	goto m
n:
	b = y
	goto o
p:
	base.MemoryCopy(m, l1+g, l0+n, b)
	goto q
}
func Fn27470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, o, p, E, q, r, d, h, s, F, G, H, i, t int32
	var u, e, j, v, I, J, K, k, w, L, f, N, l, g, x, n int32
	var y, z, b, O, A, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+228))))
	if D == 0 {
		goto a
	}
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return 0
a:
	o = l0 + 224
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p - 135 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		r = p
	}
g:
	d = l0 + (r + 0)
	h = l0 + 229
	s = 1
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	i = 1
	t = s - i
	if t != 0 {
		d = d + i
		h = h + i
		s = t
		goto h
	}
	u = 128
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	e = l0 + 135
	j = c + 15
	v = 1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = I ^ J
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		j = j + k
		v = w
		goto j
	}
	Fn27368(m, l0)
	a = m.M
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+228))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	goto b
f:
	Fn27368(m, l0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = q
	goto g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+229))))
	u = E ^ -128
	goto i
c:
	f = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	l = N
	g = 0
k:
	if l == 136 {
		goto l
	}
	n = l
m:
	y = 136 - n
	z = l2 - g
	if uint32(y) < uint32(z) {
		goto n
	}
	b = z
o:
	if b != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	A = O + b
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = g + b
	if uint32(B) < uint32(l2) {
		l = A
		g = B
		goto k
	}
	goto d
l:
	Fn27368(m, l0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	n = x
	goto m
n:
	b = y
	goto o
p:
	base.MemoryCopy(m, l1+g, l0+n, b)
	goto q
}
func Fn27471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, o, p, E, q, r, d, h, s, F, G, H, i, t int32
	var u, e, j, v, I, J, K, k, w, L, f, N, l, g, x, n int32
	var y, z, b, O, A, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+228))))
	if D == 0 {
		goto a
	}
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return 0
a:
	o = l0 + 224
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p - 167 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		r = p
	}
g:
	d = l0 + (r + 0)
	h = l0 + 229
	s = 1
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	i = 1
	t = s - i
	if t != 0 {
		d = d + i
		h = h + i
		s = t
		goto h
	}
	u = 128
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	e = l0 + 167
	j = c + 15
	v = 1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = I ^ J
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		j = j + k
		v = w
		goto j
	}
	Fn27371(m, l0)
	a = m.M
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+228))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	goto b
f:
	Fn27371(m, l0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = q
	goto g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+229))))
	u = E ^ -128
	goto i
c:
	f = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	l = N
	g = 0
k:
	if l == 168 {
		goto l
	}
	n = l
m:
	y = 168 - n
	z = l2 - g
	if uint32(y) < uint32(z) {
		goto n
	}
	b = z
o:
	if b != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	A = O + b
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = g + b
	if uint32(B) < uint32(l2) {
		l = A
		g = B
		goto k
	}
	goto d
l:
	Fn27371(m, l0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	n = x
	goto m
n:
	b = y
	goto o
p:
	base.MemoryCopy(m, l1+g, l0+n, b)
	goto q
}
func Fn27472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, c, D, o, p, E, q, r, d, h, s, F, G, H, i, t int32
	var u, e, j, v, I, J, K, k, w, L, f, N, l, g, x, n int32
	var y, z, b, O, A, B int32
	C = m.G0
	c = C - 16
	m.G0 = c
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+228))))
	if D == 0 {
		goto a
	}
b:
	if l2 != 0 {
		goto c
	}
d:
	m.G0 = c + 16
	return 0
a:
	o = l0 + 224
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	switch p - 135 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		r = p
	}
g:
	d = l0 + (r + 0)
	h = l0 + 229
	s = 1
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	H = F ^ G
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	i = 1
	t = s - i
	if t != 0 {
		d = d + i
		h = h + i
		s = t
		goto h
	}
	u = 128
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(u)
	e = l0 + 135
	j = c + 15
	v = 1
j:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	K = I ^ J
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(K)
	k = 1
	w = v - k
	if w != 0 {
		e = e + k
		j = j + k
		v = w
		goto j
	}
	Fn27371(m, l0)
	a = m.M
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+228))) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = 0
	goto b
f:
	Fn27371(m, l0)
	a = m.M
	q = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	r = q
	goto g
e:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+229))))
	u = E ^ -128
	goto i
c:
	f = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	l = N
	g = 0
k:
	if l == 136 {
		goto l
	}
	n = l
m:
	y = 136 - n
	z = l2 - g
	if uint32(y) < uint32(z) {
		goto n
	}
	b = z
o:
	if b != 0 {
		goto p
	}
q:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	A = O + b
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	B = g + b
	if uint32(B) < uint32(l2) {
		l = A
		g = B
		goto k
	}
	goto d
l:
	Fn27371(m, l0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	n = x
	goto m
n:
	b = y
	goto o
p:
	base.MemoryCopy(m, l1+g, l0+n, b)
	goto q
}
func Fn27609(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64 {
	a := m.M
	var q, b, e, i, j, k, r, s, t, f, l, n, o, u, v, g int32
	var h, w, x int32
	var y, z, A, c, B, C, p, d int64
	q = m.G0
	b = q - 16
	m.G0 = b
	y = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if base.I32_wrap_i64(int64(uint64(y)>>(uint(base.I64_extend_i32_u(l3))%64)))&1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto d
	}
	A = m.T0[j].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, k, i, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = A
e:
	if 0 <= c {
		d = c
		goto a
	}
	switch l3 - 4 {
	case 0, 10:
		d = c
		goto a
	default:
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t&16 == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto g
	}
	C = m.T0[n].(func(*base.Module, int32, int32, int32, int64, int32) int64)(m, o, l, b+8, 8, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	p = C
h:
	if 0 <= p {
		goto i
	}
j:
	g = l0 + 12
	if g != 0 {
		goto k
	}
l:
	d = c
a:
	m.G0 = b + 16
	return d
c:
	e = l0 + 12
	if e != 0 {
		goto m
	}
n:
	d = -1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = 28
	goto n
d:
	z = m.T0[j].(func(*base.Module, int32, int32, int64, int32) int64)(m, i, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = z
		goto e
	}
b:
	return 0
i:
	h = l0 + 12
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		goto o
	}
p:
	d = c
	goto a
f:
	f = l0 + 12
	if f != 0 {
		goto q
	}
r:
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 28
	goto r
g:
	B = m.T0[n].(func(*base.Module, int32, int32, int64, int32) int64)(m, l, b+8, 8, 4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	p = B
	goto h
k:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = 20
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	goto p
}
func Fn27707(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, V, b, W, n, o, p, X, c, j, q, Y, f, Z, r, s int32
	var aa, ab, ac, t, u int32
	var d, e, v, g, w, x, k, y, z, A, h, B, C, D, E, F int64
	var G, ad, ae, H, af, ag, I, J, K, l, L, N, O, P, Q, R int64
	var S, T, i int64
	U = 0
	d = 0
	V = m.G0
	b = V - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(U)
	W = *(*int32)(unsafe.Add(a, _consts[174]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 999999999 < uint32(n) {
		u = 28
		goto d
	}
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	if e < 0 {
		i = d
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = b + 20
	X = m.G0
	c = X - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if e|int64(-9223372036854775807-1) == 0 {
		goto b
	}
	if uint64(e) < 2 {
		goto c
	}
	j = 16
	q = c + j
	Y = m.G0
	f = Y - j
	m.G0 = f
	Z = m.G0
	r = Z - j
	m.G0 = r
	v = 3087900671
	g = 3671234140
e:
	if 4294967295 < uint64(g) {
		goto f
	}
	k = g
g:
	y = -4 - k*-1266874889709551616
	z = 4000000000
	A = base.I64_div_u_s(y, z)
	h = A
	B = y - A*z
h:
	if 4294967295 < uint64(h) {
		goto i
	}
	E = h
j:
	F = E + k<<32
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	G = 9223372036
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	s = 16
	m.G0 = r + s
	*(*int64)(unsafe.Add(a, uint32(q))) = F
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = G
	m.G0 = f + s
	ad = *(*int64)(unsafe.Add(a, uint32(c)+24))
	ae = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(ad == 0)&base.B2i32(uint64(ae) < uint64(e)) != 0 {
		goto b
	}
c:
	H = 0
	Fn27987(m, c, 1000000000, H, e, H)
	a = m.M
	af = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	m.G0 = c + 48
	I = -1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = 0
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	l = J - K&1
	if aa|base.B2i32(l^K != J) != 0 {
		i = I
		goto a
	}
	if l < 0 {
		i = I
		goto a
	}
	L = -1
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	O = N + base.I64_extend_i32_u(n)
	P = 0
	Q = base.I64_extend_i32_u(base.B2i32(uint64(O) < uint64(N))) + l
	R = P - Q&1
	if R < P {
		goto k
	}
	S = O
l:
	if R^Q != 0 {
		goto m
	}
	T = S
n:
	i = T
a:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	ab = Fn27719(m, b - -64, b+24, 1, b+60)
	a = m.M
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (ab|ac)&65535 != 0 {
		goto o
	}
	t = 0
p:
	u = t
d:
	m.G0 = b + 112
	return u
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	goto c
f:
	w = g - 1
	x = v + 4000000000
	if uint64(x) < 4294967296 {
		v = x
		g = w
		goto e
	}
	k = w
	goto g
i:
	C = h - 1
	D = B + 4000000000
	if uint64(D) < 4294967296 {
		h = C
		B = D
		goto h
	}
	E = C
	goto j
k:
	S = L
	goto l
m:
	T = L
	goto n
o:
	t = 58
	goto p
}
