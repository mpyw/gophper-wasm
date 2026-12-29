//go:build !arm64 && !amd64

package p169

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p168"
	"math"
	"unsafe"
)

func Fn153(m *base.Module, l0 int32, l1 int32) {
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
	U = Fn9557(m, f, c+28, q)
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
	Fn9530(m, s, t, 0, u, r)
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
	Y = Fn9574(m, c+8, w)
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
	aj = Fn144(m, e, at)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	Fn11805(m, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	p = 1
	Fn9529(m, p, p)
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
	b = Fn324(m)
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
	Fn343(m, ag, 0)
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
func Fn156(m *base.Module, l0 int32, l1 int32) {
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
	U = Fn9557(m, f, c+28, q)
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
	Fn9530(m, s, t, 0, u, r)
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
	Y = Fn9574(m, c+8, w)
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
	aj = Fn144(m, e, at)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != 0 {
		goto d
	}
	Fn11805(m, c+8)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	goto b
e:
	p = 1
	Fn9529(m, p, p)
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
	b = Fn324(m)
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
	Fn343(m, ag, 0)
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
func Fn178(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, g, q, r, s, h, d, e, t, u, v int32
	var c, w, x, y, i, z, A, B, C, D, j, E, F, G, f, H int32
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if n == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9566(m, l, g, 9067960, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto e
	}
f:
	m.G0 = b + 32
	return
c:
	g = l0 + 16
	goto d
a:
	return
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	d = h - 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if w == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c-16)))
	z = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if z == 2 {
		goto i
	}
	C = Fn357(m, e, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = C
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn325(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	goto f
g:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn151(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn151(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	A = Fn358(m, e, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = A
	goto j
}
func Fn189(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, j, b, k, l, n, f, g, o, p, q, h, i, c, r, s int32
	var t, u, v, e, w int32
	var x, y, z, A int64
	d = 0
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b+f))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 36
	if l == 8 {
		goto c
	}
	g = d
d:
	o = Fn9566(m, k, g, 8709956, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto e
	}
f:
	m.G0 = b + 48
	return
c:
	g = l0 + f
	goto d
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	i = h - 8
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		goto g
	}
	x = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
	y = int64(*(*int32)(unsafe.Add(a, uint32(b)+32)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
	z = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
	A = int64(*(*int32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	Fn343(m, c, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn346(m, u)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn151(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, o, b, p, q, e, f, g, r, s, t, h, i, u, v, w int32
	var x, j, k, y, z, A, B, C, D, c, E, F, l, G, H, n int32
	_ = C
	d = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b+e))) = b + 23
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(d)
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	if q == 8 {
		goto c
	}
	g = d
d:
	r = Fn9566(m, p, g, 8990916, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	i = h - 8
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	k = j - 8
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = Fn9574(m, l1, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	l = Fn354(m, E, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c-16))) = l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+23)))
	if H == 1 {
		goto g
	}
h:
	n = 1
	*(*int32)(unsafe.Add(a, uint32(c-12))) = n
	*(*uint8)(unsafe.Add(a, uint32(c-8))) = uint8(n)
b:
	m.G0 = b + 32
	return
c:
	g = l0 + e
	goto d
a:
	return
e:
	v = *(*int32)(unsafe.Add(a, uint32(h)+16))
	Fn151(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	z = *(*int32)(unsafe.Add(a, uint32(j)+16))
	Fn151(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = 0
	goto h
}
func Fn272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, q, r, s, t, b, j, c, e, f, u, k, v, d, w int32
	var x, y, z, g, A, h, B, C, D, E, l int32
	var i, n int64
	_, _ = s, y
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	s = Fn9574(m, l1, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 16
	c = b - j
	e = q - j
	i = *(*int64)(unsafe.Add(a, uint32(e)))
	if 9223372035 < uint64(i) {
		d = 10
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 999999999 < uint32(f) {
		d = 11
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	k = 0
	v = (base.B2i32(f != k) | base.B2i32(i != 0)) & (u ^ 1)
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(v)
	d = k
b:
	if d != 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(c)))
	if 2147483648 <= uint64(n) {
		goto e
	}
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	*(*uint32)(unsafe.Add(a, uint32(b)+32)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = -4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A & h
	B = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C & h
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D & h
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b-g))))
	if E != 0 {
		goto f
	}
	l = 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	return
c:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return
	}
a:
	return
d:
	Fn263(m, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn9987(m, x, 9231871, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
f:
	l = 3
	goto g
}
func Fn290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, o, e, f, g, h, i, b int32
	var j, k, l, n int64
	c = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if o == c {
		goto b
	}
	if d&1 != 0 {
		b = c
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	if uint64(l) < uint64(n) {
		goto c
	}
	if uint64(n) < uint64(l) {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(h) < uint32(i) {
		b = -1
		goto a
	}
	b = base.B2i32(uint32(i) < uint32(h))
a:
	return b
b:
	e = -1
	if d&1 == 0 {
		b = e
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(j) < uint64(k) {
		b = e
		goto a
	}
	if uint64(k) < uint64(j) {
		b = 1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(f) < uint32(g) {
		b = -1
		goto a
	}
	return base.B2i32(uint32(g) < uint32(f))
c:
	return -1
}
func Fn300(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, g, s, t, u, d, D, v, w, h, c, E, e, f, x int32
	var i, j, k, l, n, y, F, z, G, A, o, B, p, H, q, C int32
	var I int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = r
	g = r
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch s - 9 {
	case 0, 23, 36, 37, 38:
		goto e
	default:
	}
	if uint32((s&223-65)&255) <= 25 {
		goto f
	}
	w = b
g:
	h = w - g
	c = Fn9498(m, 1, h+1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h != 0 {
		goto h
	}
i:
	e = 9387096
	f = 8688917
	x = 0
j:
	i = Fn28022(m, c)
	a = m.M
	j = Fn28022(m, f)
	a = m.M
	if c == f {
		goto k
	}
	if uint32(i) < uint32(j) {
		goto l
	}
	k = j
m:
	if k == 0 {
		goto b
	}
	l = c
	n = f
	y = k
n:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[6]))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[6]))))
	if z == A {
		goto o
	}
	p = z - A
c:
	if p == 0 {
		goto p
	}
	q = x
q:
	C = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if C != 0 {
		e = e + 12
		f = C
		x = q
		goto j
	}
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return q
e:
	t = 1
	u = b + t
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	b = u
	g = g + t
	goto d
f:
	d = b + 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = d + 1
	if uint32((D&223-65)&255) < 26 {
		d = v
		goto r
	}
	w = v - 1
	goto g
a:
	return 0
h:
	base.MemoryCopy(m, c, b, h)
	goto i
k:
	p = 0
	goto c
b:
	p = i - j
	goto c
l:
	k = i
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
	goto b
p:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	q = H
	goto q
}
func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, q, c, e, r, s, t, u, f, v, w, x, y, g, z, k int32
	var A, b, B, C, l, D, n, E, F, o, G, h, p, i, H, I int32
	var J, K, d int32
	j = 0
	q = m.G0
	c = q - 4096
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(e) < 8 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0+19)))
	if r^1701603686|(s^791624293) != 0 {
		goto c
	}
	t = Fn447(m, l0+16, e, c, l1, 1, l2, l3, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = j
		goto b
	}
	f = Fn14348(m, c, 8623239)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	x = Fn555(m, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = f
	i = x
g:
	H = Fn14297(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto h
	}
d:
	if i != 0 {
		d = i
		goto b
	}
i:
	Fn446(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = c + 4096
	return d
c:
	g = Fn14356(m, l0+16, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if g == 0 {
		goto i
	}
	k = 0
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	l = Fn17098(m, B, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	if l == 0 {
		h = k
		goto e
	}
	n = 0
	E = Fn16206(m, 312, 9106755, g, b+12, n, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != 0 {
		goto j
	}
	Fn17095(m, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = k
e:
	m.G0 = b + 16
	p = g
	i = h
	goto g
a:
	return 0
f:
	Fn446(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = j
	goto b
j:
	h = o
	goto e
h:
	Fn446(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, g, h, r, s, t, u, l, c, d, v, w, x, y int32
	var n, z, A, B, C, D, e, o, E, f, F, G, i, H, I, j int32
	var J, K, k, L, N int32
	_ = w
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	g = Fn15875(m, l0+24, q)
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
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	w = Fn9574(m, d, v)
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
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9658(m, A, B, 8894451, 2, l1+588, C)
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
	f = Fn9474(m)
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
	Fn10039(m, j, J, K, k, 2, b, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn11805(m, d)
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
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var J, K, b, g, h, i, p, q, r, s, j, t, u, L, N, O int32
	var v, k, w, x, y, c, P, d, e, Q, z, R, S, f, A, T int32
	var U, V, B, C, l, n, D, E, F, G, o, H, I, W int32
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if J != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 153
	P = *(*int32)(unsafe.Add(a, uint32(l5)+28))
	*(*int32)(unsafe.Add(a, uint32(l5)+84)) = l0 - P
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = 1
	e = y
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l5)+136))
	z = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = R | S<<8
	if 32 <= uint32(f) {
		goto g
	}
	A = z << (uint(f) % 32)
h:
	*(*int32)(unsafe.Add(a, uint32(l5)+136)) = Q | A
	T = *(*int32)(unsafe.Add(a, uint32(l5)+132))
	if uint32(T) < uint32(f) {
		goto i
	}
j:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(U) <= uint32(d+c) {
		goto a
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	B = e + V
	C = B + 2
	if l1 != 0 {
		goto k
	}
l:
	I = 0
m:
	if I != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1+C))))
	if W == 0 {
		d = d + 1
		e = B
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(l5)+36))
	b = K
	g = 0
n:
	if l1 != 0 {
		goto o
	}
p:
	u = 0
q:
	if u != 0 {
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1+b+2))))
	if L != 0 {
		goto b
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	x = N
	y = b
	c = g
r:
	if uint32(c) < uint32(x&65535) {
		goto e
	}
	goto d
b:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+90)))
	v = b + O
	k = g + 1
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l5)+88)))
	if uint32(k) < uint32(w) {
		b = v
		g = k
		goto n
	}
	x = w
	y = v
	c = k
	goto r
o:
	h = l0
	i = b + 2
	p = l1
s:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != r {
		goto t
	}
	j = 1
	t = p - j
	if t != 0 {
		h = h + j
		i = i + j
		p = t
		goto s
	}
	goto p
t:
	if uint32(r) < uint32(q) {
		goto u
	}
	s = -1
v:
	u = s
	goto q
u:
	s = 1
	goto v
g:
	A = z
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(l5)+132)) = f
	goto j
k:
	l = l0
	n = C
	D = l1
w:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if E != F {
		goto x
	}
	o = 1
	H = D - o
	if H != 0 {
		l = l + o
		n = n + o
		D = H
		goto w
	}
	goto l
x:
	if uint32(F) < uint32(E) {
		goto y
	}
	G = -1
z:
	I = G
	goto m
y:
	G = 1
	goto z
}
func Fn746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, i, v, f, w, x, j, y, c, k, l, n, g, h int32
	var o, z, d, A, B, p, C, D, e, q, E, r, F, s, G, H int32
	var I, J, K, L, N, O int32
	_ = N
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = b - 24
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if v != 0 {
		goto e
	}
f:
	j = 0
	Fn11878(m, j, 8916423, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
d:
	Fn9528(m)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return
	}
a:
	return
g:
	c = b - 8
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 0 {
		goto h
	}
i:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(b-12))) = -1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b-16))))
	if G == s {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = Fn19974(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
e:
	f = b - 20
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if x != 0 {
		goto g
	}
	goto f
h:
	l = b - 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < n {
		goto k
	}
	r = k
l:
	Fn9443(m, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
k:
	g = 0
	h = n
	o = 0
m:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(z+g)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		e = h
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	p = B - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		e = h
		goto c
	}
	Fn9443(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	e = D
c:
	q = o + 1
	if q < e {
		g = g + 4
		h = e
		o = q
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	r = E
	goto l
j:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11523(m, H+40, I, 368)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, I, d, J, s, K, h, b, L, N, e, O, t, P, i, j int32
	var u, v, w, f, x, g, y, Q, k, z, l, R, A, B, S, T int32
	var U, C, V, W, X, D, Y, E, F, G, H, n, o, p, q, r int32
	var Z int32
	c = 0
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 3 {
		goto f
	}
	h = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[11]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if L == 8 {
		goto g
	}
	k = b
h:
	z = 1
	if k != 0 {
		goto i
	}
	n = 9
	o = h
	p = z
	q = c
	r = 18
d:
	Fn9530(m, n, p, q, r, o)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
j:
	m.G0 = d + 16
	return
f:
	s = 3
	Fn9529(m, s, s)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		n = 1
		o = c
		p = c
		q = c
		r = 0
		goto d
	}
a:
	return
e:
	n = H
	o = E
	p = F
	q = G
	r = 0
	goto d
i:
	Y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = h
	F = z
	G = Y + 16
	H = 3
	goto e
b:
	l = l0 - -64
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if R == 4 {
		goto k
	}
	B = 2
	S = Fn9553(m, l, d+12, B)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = U
m:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	W = Fn1014(m, V-504, C, l0+80, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if W != 0 {
		goto n
	}
	D = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	goto j
g:
	if b == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if e == b {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if O&1 != 0 {
		goto p
	}
	w = e
q:
	f = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(f == b)
	if f == b {
		g = x
		goto c
	}
	if f != 0 {
		w = f
		goto q
	}
	g = x
c:
	y = g
r:
	if y != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	k = Q
	goto h
p:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = P
	j = t - 1
t:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	v = base.B2i32(u == b)
	if u == b {
		g = v
		goto c
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto t
	}
	g = v
	goto c
s:
	y = 0
	goto r
k:
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	C = A
	goto m
l:
	E = l
	F = B
	G = c
	H = 9
	goto e
n:
	D = 2
	goto o
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	d = Fn9474(m)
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
	Fn10039(m, f, u, v, l2, l3, l4, i, i)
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
	Fn11215(m, c)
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
	Fn11215(m, b)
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
	Fn11600(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	Fn11600(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+456)) = uint8(g)
	return
}
func Fn1059(m *base.Module, l0 int32) {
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
	Fn21699(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn11524(m, f)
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
	Fn11215(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	Fn9628(m, d)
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
	Fn11215(m, c)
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
	Fn11604(m, l0)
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
	Fn986(m, q-504, 0)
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
	Fn11600(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
l:
	Fn11600(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1259(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, e, d, s, h, t, j, b, u, v, w, x, f, i, k, y int32
	var c, z, A, l, B, C, n, D, o, E, F, g, G, p, q, H int32
	var I, J, K, L int32
	_ = K
	r = m.G0
	e = r - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if s&8 != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = j - 16
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto f
	}
	if d != 0 {
		goto g
	}
	f = 0
h:
	i = 0
	if b == i {
		c = i
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		c = i
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	c = y
c:
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto j
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+24)))
	if C&65535 == 2 {
		goto k
	}
	n = 25535640
l:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	o = D
m:
	E = Fn1497(m, f, d, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	p = G + 1
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
d:
	q = Fn1491(m, g, c, f, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = Fn1493(m, I, q, c, J)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = e + 16
	return
e:
	h = 0
	Fn9530(m, 10, d, h, h, h)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto b
	}
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(j)+16))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	Fn11878(m, 0, 9036108, e)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	f = l0 + 48
	goto h
i:
	Fn1496(m, b, f, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
j:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	o = B
	goto m
k:
	n = 25535688
	goto l
}
func Fn1420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, E, c, o, F, p, G, f, H, I, q, r, J, s, t, u int32
	var v, K, g, w, x, L, N, O, P, d, Q, y, e, R, z, h int32
	var A, B, S, i, j, k, l, C, T, D, b int32
	n = 0
	E = m.G0
	c = E - 16
	m.G0 = c
	o = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != o {
		goto g
	}
	f = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto h
	}
	q = 1
	r = Fn9547(m, f, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		g = r
		goto e
	}
	s = 9
	t = f
	u = q
	v = 4
i:
	Fn9530(m, s, u, 0, v, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w-16)))
	if x == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if P == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch Q - 9 {
	case 0, 4:
		goto k
	default:
		A = d
	}
l:
	B = Fn12546(m, A, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(B)+8))
	j = g + 16
	if i == j {
		goto m
	}
	if i == 0 {
		goto n
	}
	if j == 0 {
		goto o
	}
	k = i
	l = j
p:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C != T {
		goto q
	}
	D = 1
	if C != 0 {
		k = k + D
		l = l + D
		goto p
	}
	b = 1
c:
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
g:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		s = o
		t = n
		u = n
		v = 0
		goto i
	}
a:
	return
h:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	g = I
	goto e
j:
	L = *(*int32)(unsafe.Add(a, uint32(w)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	Fn11878(m, 0, 9036108, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 0 {
		goto f
	}
	e = y
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R == 1 {
		goto s
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if z != 0 {
		e = z
		goto r
	}
f:
	h = 0
t:
	if h != 0 {
		A = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
s:
	h = e
	goto t
m:
	b = 1
	goto c
n:
	b = 0
	goto c
o:
	b = 0
	goto c
q:
	b = 0
	goto c
}
func Fn1448(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, v, b, w, x, j, f, k, y, d, l, n, e, o, z, p int32
	var q, g, A, c, B, r, s, C, D, E, F, G, h, H, I, J int32
	var i, t, K int32
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+36))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+20)))
	if x != 1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 0
	if j == f {
		d = f
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = f
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	d = y
c:
	if d == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, 4))
	if q == 0 {
		goto a
	}
	g = q
d:
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -1
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+36))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	h = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+20)))
	if J != 1 {
		i = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = h
f:
	t = i
m:
	K = m.G0
	m.G0 = K + 32
	return t
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = 0
	goto m
j:
	e = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if e == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if o != z {
		g = e
		goto d
	}
	if o == -1 {
		g = e
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p < 0 {
		goto b
	}
	i = p
	goto f
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = B - 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	s = c + 16
	if r == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if D&-1008 != 0 {
		goto g
	}
	Fn11215(m, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	goto l
n:
	Fn11600(m, s)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto g
	}
e:
	return 0
}
func Fn1727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, b, c, k, h, d, g, e, i, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	_, _, _, _, _, _, _, _, _, _ = l, o, q, s, u, w, y, A, C, E
	j = m.G0
	f = j - 16
	m.G0 = f
	b = l1
	c = l2
a:
	switch c + 1 {
	case 0:
		goto d
	case 1:
		goto c
	default:
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = c - 1
	g = k
e:
	e = b + 1
	i = base.I32_extend8_s(g)
	if uint32((g-32)&255) <= 94 {
		goto f
	}
	o = Fn27970(m, 92, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	switch g - 7 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i & 255
	E = Fn27967(m, l0, 8640965, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	b = e
	c = d
	goto a
c:
	m.G0 = f + 16
	return
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != 0 {
		d = -1
		g = h
		goto e
	}
	goto c
f:
	l = Fn27970(m, i, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		b = e
		c = d
		goto a
	}
b:
	return
k:
	C = Fn27970(m, 118, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	b = e
	c = d
	goto a
i:
	A = Fn27970(m, 116, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = e
	c = d
	goto a
m:
	y = Fn27970(m, 114, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = e
	c = d
	goto a
j:
	w = Fn27970(m, 110, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = e
	c = d
	goto a
l:
	u = Fn27970(m, 102, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = e
	c = d
	goto a
h:
	s = Fn27970(m, 98, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = e
	c = d
	goto a
g:
	q = Fn27970(m, 97, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	b = e
	c = d
	goto a
}
func Fn1838(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, z, b, A, l, B, C, D, e, g, n, E, F, G, h, H int32
	var o, I, c, J, K, p, q, i, r, s, t, u, v, f, w, L int32
	var N, O, P, Q, R, S, T, U, x, j, V, y, d int32
	k = 0
	z = m.G0
	b = z - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = int32(uint32(A+7) >> 3)
	B = Fn2058(m, b+12, l, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != l {
		goto e
	}
	e = -1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if 11 < uint32(g) {
		d = e
		goto a
	}
	n = int32(1) << (uint(g) % 32)
	if n&514 == 0 {
		goto f
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = F - G
	if h < 0 {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H <= h {
		d = e
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if o == 0 {
		d = e
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(o+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I
	d = 1
a:
	m.G0 = b + 16
	return d
b:
	return 0
e:
	Fn2108(m, 9327790, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	d = -1
	goto a
c:
	d = 1
	goto a
g:
	c = b + 12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+33)))
	p = b + 8
	switch J - 15 {
	case 0, 1:
		goto h
	default:
		x = 0
	case 9:
		goto i
	case 17:
		goto j
	}
k:
	j = x
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if V == 0 {
		goto c
	}
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(y)
	d = y
	goto a
f:
	if n&1028 != 0 {
		goto g
	}
	if int32(1)<<(uint(g)%32)&2056 == 0 {
		d = e
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E * 65793
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	x = R | ((S^-1)&254<<23 | T<<16 | U<<8)
	goto k
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	j = O | (P<<8 | Q<<16)
	goto d
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = 31
	s = base.I32_div_u_s(int32(uint32(i)>>2)&r*255, r)
	if K != 0 {
		goto l
	}
	v = s << 16
m:
	f = 31
	w = 255
	L = base.I32_div_u_s(int32(uint32(q|i<<8)>>5)&f*w, f)
	N = base.I32_div_u_s(q&f*w, f)
	j = v + L<<8 + N
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	t = 0
	if t <= base.I32_extend8_s(i) {
		goto n
	}
	u = t
o:
	v = s<<16 + u
	goto m
n:
	u = 2130706432
	goto o
}
func Fn2129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, q, r, s, t, u, g, v, w, x, y, z, c, A, B, h int32
	var C, d, i, j, b, e, k, l, f, n, o int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[13])))
	if l2 < p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[14])))
	if q < l2 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[15])))
	if l1 < r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16])))
	if s < l1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	g = 2
	v = *(*int32)(unsafe.Add(a, uint32(u+l2<<(uint(g)%32))))
	w = *(*int32)(unsafe.Add(a, uint32(v+l1<<(uint(g)%32))))
	c = w
	goto d
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[19])))
	if c == A {
		goto a
	}
	goto b
	goto b
}
func Fn2609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, t, h, u, v, c int32
	var i, w, d, j, x, y, z, e, A, B, C, D, E, F int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	Fn2376(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9566(m, n, g, 8713218, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(s) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c - 16
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = c - 12
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+28))
	m.T0[B].(func(*base.Module, int32, int32, int32, int32))(m, d, y, z, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[21])) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 2
i:
	Fn9538(m, h, 8890048, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 1
	goto i
f:
	j = 0
	Fn11878(m, j, 8622578, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn2384(m, i, 8927497)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, t, h, u, v, c int32
	var i, w, d, j, x, y, e, z, A, B, C, D, E, F int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2376(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9566(m, n, g, 8719932, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(s-8) <= 4294967288 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c - 16
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = c - 12
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+96))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, d, y, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[21])) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 2
i:
	Fn9538(m, h, 8723105, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 1
	goto i
f:
	j = 0
	Fn11878(m, j, 8622578, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn2384(m, i, 8924711)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, o, p, g, q, r, s, t, h, u, v, c int32
	var i, w, d, j, x, y, e, z, A, B, C, D, E, F int32
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	Fn2376(m, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	p = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if o == 8 {
		goto c
	}
	g = 0
d:
	q = Fn9566(m, n, g, 8719932, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(s-8) <= 4294967288 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	i = c - 16
	Fn2376(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if d == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = c - 12
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+100))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, d, y, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, _consts[21])) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < E {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l0 + 16
	goto d
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if t == 8 {
		goto h
	}
	h = 2
i:
	Fn9538(m, h, 8723105, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
h:
	h = 1
	goto i
f:
	j = 0
	Fn11878(m, j, 8622578, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn2384(m, i, 8880535)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn2845(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, A, c, B, o, C, p, D, k, E, F, q, G, H, r, s int32
	var t, u, I, l, J, g, v, K, w, i, L, f, N, x, h, O int32
	var P, Q, R, S, d, j, y, b, T, U, V, W, X, Y, Z, aa int32
	var z, e, ab int32
	n = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	Fn2376(m, n)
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
	G = Fn9553(m, k, c+12, q)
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
	Fn9530(m, s, t, u, u, r)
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
	Fn2376(m, l-16)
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
	*(*int32)(unsafe.Add(a, _consts[21])) = y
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
	z = 9007263
w:
	e = z
b:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn8929(m, 0, 2, 8580322, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto d
g:
	p = 1
	Fn9529(m, p, p)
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
	Fn11878(m, v, 8605265, v)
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
	T = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[22])))
	e = T
	goto b
p:
	U = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[23])))
	e = U
	goto b
q:
	V = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	e = V
	goto b
r:
	W = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[25])))
	e = W
	goto b
s:
	X = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
	e = X
	goto b
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[27])))
	e = Y
	goto b
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[28])))
	e = Z
	goto b
v:
	aa = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
	z = aa
	goto w
}
func Fn2854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, s, b, t, u, f, v, c, g, w, h, x, y, z, e, A int32
	var B, i, C, D, j, k, l, n, o, p, q, E, F, G, H, I int32
	var J, K, L, N, r int32
	d = 0
	s = m.G0
	b = s - 16
	m.G0 = b
	Fn2376(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 2 {
		goto e
	}
	c = l0 + 48
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g != 6 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
b:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto g
	}
	i = 2
	C = Fn9553(m, e, b+8, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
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
	Fn9530(m, q, p, 0, n, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
a:
	return
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	H = Fn2855(m, b+12, F, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == -1 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	L = Fn26776(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L != 0 {
		goto k
	}
	r = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	goto d
e:
	f = 2
	Fn9529(m, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	o = d
	p = d
	q = 1
	goto i
f:
	if g == 4 {
		goto m
	}
	h = 1
	x = Fn9560(m, c, b+4, b, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto b
	}
	j = c
	k = h
	l = 28
	goto h
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	goto b
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto d
k:
	r = 3
	goto l
}
func Fn2876(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, e, f, d, k, l, c, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	g = m.G0
	b = g - 16
	m.G0 = b
	Fn2376(m, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn2852(m, l0, b+12)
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
	d = Fn26785(m, e, f, f, b+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	c = Fn9493(m, 2, d+1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	o = Fn26785(m, e, c, d, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q <= 0 {
		goto c
	}
	Fn9443(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[21])) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t <= 0 {
		goto c
	}
	Fn2377(m, 0, 8804501)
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
	l = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	v = Fn2370(m, c, o, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, _consts[21])) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if !(0 < z) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		*(*int32)(unsafe.Add(a, uint32(l1))) = v
		goto b
	}
	Fn2377(m, 0, 9163053)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn3057(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, s, t, c, g, d, u, k, l, n, h, b, v, w int32
	var i, e, j, x, o, y, z, A, B, C, D, p, E, F int32
	f = Fn3071(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if t == 1 {
		goto d
	}
	p = 12
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = p
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+51)) = uint8(F)
	return p
a:
	return 0
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+52))
	return s
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+24))
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		h = d&261632 + 512 | d&-261633
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 262144 <= uint32(d) {
		goto e
	}
	l = 512
	if k != 1 {
		goto f
	}
	n = d&511 | l
g:
	h = n
b:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
h:
	b = Fn3033(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if b == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if e != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	o = i
k:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = Fn3116(m, f, b+8, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn3072(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return B
e:
	if k != 1 {
		goto h
	}
	h = d&-261633 | 512
	goto b
f:
	n = l
	goto g
i:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
j:
	j = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if j != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = b
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = x
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = b
	goto m
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = Fn3016(m, l0, c)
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
func Fn3163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3173(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, t, c, d, n, u, o, p, q, v, w, x int32
	var r, y, e, s, f, z, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(i) {
		goto b
	}
	b = i
c:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	k = j & 255
	if 0 <= j {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(k*12)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	d = b + 1
	if c == 2097151 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(y) <= uint32(r) {
		g = d
		goto a
	}
	e = d
	s = c
	f = r
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(z+f<<2))) = s
	h = e
g:
	if uint32(h) < uint32(l2) {
		b = h
		goto c
	}
	return 0
b:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return 15
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) <= uint32(l) {
		g = b
		goto a
	}
	e = b + 1
	s = k
	f = l
	goto f
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(u) < uint32(o+p) {
		g = b
		goto a
	}
	q = o << 2
	if q != 0 {
		goto i
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w + x
	h = d
	goto g
h:
	return 1
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+p<<2, n, q)
	goto j
}
func Fn3478(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, E, r, c, s, d, b, e, F, G, h, i, j, t, u int32
	var v, k, l, n, w, x, y, f, o, z, H, I, J, A, B, K int32
	var L, N, C, O, P, Q, D, g int32
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)+100))
	r = *(*int32)(unsafe.Add(a, uint32(q)+96))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 37 {
		goto e
	}
	s = p
f:
	if 36 < uint32(c) {
		goto g
	}
	d = c*40 + 20862240
h:
	b = p
i:
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	if e != F {
		goto d
	}
	if 17 <= uint32(e) {
		goto j
	}
	h = d
k:
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	u = base.B2i32(j == t)
	if j == 0 {
		f = u
		goto a
	}
	if j != t {
		f = u
		goto a
	}
	v = 1
	k = i + v
	l = h + v
l:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	x = base.B2i32(n == w)
	if n == 0 {
		f = x
		goto a
	}
	y = 1
	if n == w {
		k = k + y
		l = l + y
		goto l
	}
	f = x
a:
	if f == 0 {
		goto d
	}
	if b != 216 {
		goto m
	}
n:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = Q
o:
	g = 0
b:
	return g
e:
	s = c
	goto f
g:
	d = s
	goto h
d:
	D = b + 24
	if D != 264 {
		b = D
		goto i
	}
	goto o
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	h = G
	goto k
m:
	o = 1
	z = Fn3126(m, r, i, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if z == 0 {
		g = o
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(z)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	B = Fn3128(m, r, J, e+(A^-1))
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	if B == 0 {
		g = o
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(B)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L
	N = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[63])))
	C = Fn3533(m, E, N, A)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if C == 0 {
		g = o
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	goto n
c:
	return 0
}
func Fn3967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, g, e, s, c, t, u, v int32
	var h, w, d, x, y, z, A, B, C, D, E, i, j, F, G, H int32
	_ = D
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	if n == 8 {
		goto d
	}
	f = 0
e:
	p = Fn9566(m, l, f, 9069318, b+16)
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
	t = Fn11261(m)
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
	Fn9576(m, b+24)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn3966(m, b+24, y)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = Fn11310(m, C, d, b+24)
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
	Fn11878(m, 0, j, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	j = 8916315
	goto c
g:
	j = 8895217
	goto c
}
func Fn4014(m *base.Module, l0 int32, l1 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 72
	if l == 8 {
		goto c
	}
	f = e
d:
	o = Fn9566(m, k, f, 8719932, b+48)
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
	Fn11878(m, 0, 8916315, b)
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
	Fn11878(m, 0, 8895217, b+16)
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
	Fn11878(m, 0, 8895217, b+32)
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
func Fn4071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, g, h, s, t, u, v, i, j, w, k, l, x, y int32
	var z, n, A, B, o, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	h = -1
	if l2 != 0 {
		b = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11878(m, 0, 8916315, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+72))
	o = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = Fn28022(m, o)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	j = 0
	Fn11878(m, j, 8479556, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = i
	goto a
g:
	l = -1
	if l2 != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l
	goto a
h:
	base.MemoryCopy(m, q, o, d)
	goto i
}
func Fn4072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, d, w, l, n, x, e, y, z, A, B, o, p, q, f int32
	var g, c, C, D, E, F, r, G, H, I, J, K, L, N, O, P int32
	var s, h, t, i, u, j, k int32
	_ = K
	v = m.G0
	b = v - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto d
	}
e:
	l = -1
	if l2 != 0 {
		k = l
		goto b
	}
	n = 0
	Fn11878(m, n, 8479556, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = l
b:
	m.G0 = b + 32
	return k
f:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23161624
c:
	k = 0
	goto b
d:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 < uint32(w) {
		goto f
	}
	goto e
a:
	return 0
g:
	y = Fn11261(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	o = *(*int32)(unsafe.Add(a, uint32(B)+128))
	p = b + 28
	if p != 0 {
		goto h
	}
	q = o + 548
i:
	f = *(*int32)(unsafe.Add(a, uint32(o+524)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	if f != 0 {
		goto j
	}
	g = 0
k:
	if g == 0 {
		goto c
	}
	c = g
l:
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn9577(m, b+8, 8634146, 5, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 8
	Fn9582(m, b+r, 8789245, r, c+4)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn9582(m, b+8, 8592962, 5, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = Fn11308(m, J, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+128))
	s = b + 28
	if s != 0 {
		goto m
	}
	h = P + 548
n:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto p
	}
	u = 0
q:
	j = u
r:
	if j != 0 {
		c = j
		goto l
	}
	goto c
h:
	q = p
	goto i
j:
	g = f + 8
	goto k
m:
	h = s
	goto n
o:
	j = 0
	goto r
p:
	u = i + 8
	goto q
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, g, h, s, t, u, v, i, j, w, k, l, x, y int32
	var z, n, A, B, o, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	h = -1
	if l2 != 0 {
		b = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11878(m, 0, 8916315, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+100))
	o = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = Fn28022(m, o)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	j = 0
	Fn11878(m, j, 8479556, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = i
	goto a
g:
	l = -1
	if l2 != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l
	goto a
h:
	base.MemoryCopy(m, q, o, d)
	goto i
}
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, g, h, s, t, u, v, i, j, w, k, l, x, y int32
	var z, n, A, B, o, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	h = -1
	if l2 != 0 {
		b = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11878(m, 0, 8916315, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+92))
	o = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = Fn28022(m, o)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	j = 0
	Fn11878(m, j, 8479556, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = i
	goto a
g:
	l = -1
	if l2 != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l
	goto a
h:
	base.MemoryCopy(m, q, o, d)
	goto i
}
func Fn4079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, c, f, g, h, s, t, u, v, i, j, w, k, l, x, y int32
	var z, n, A, B, o, C, d, e, D, p, q, E, b int32
	r = m.G0
	c = r - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto c
	}
d:
	h = -1
	if l2 != 0 {
		b = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	Fn11878(m, 0, 8916315, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = h
a:
	m.G0 = c + 32
	return b
e:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(v) <= 1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	A = *(*int32)(unsafe.Add(a, uint32(n)+856))
	B = *(*int32)(unsafe.Add(a, uint32(A)+76))
	o = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	d = Fn28022(m, o)
	a = m.M
	e = Fn9490(m, d&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	p = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	q = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(E)
	b = p
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g != 0 {
		goto e
	}
	goto d
b:
	return 0
f:
	i = -1
	if l2 != 0 {
		b = i
		goto a
	}
	j = 0
	Fn11878(m, j, 8479556, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = i
	goto a
g:
	l = -1
	if l2 != 0 {
		b = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	Fn11878(m, 0, 8895217, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = l
	goto a
h:
	base.MemoryCopy(m, q, o, d)
	goto i
}
func Fn4174(m *base.Module, l0 int32) {
	a := m.M
	var q, e, g, r, f, b, h, s, i, t, c, j, u, k, v, d int32
	var l, w, n, x, o, y, z, A, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if q != 0 {
		goto e
	}
f:
	return
e:
	e = 8
	g = 0
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	f = r + e
	b = *(*int32)(unsafe.Add(a, uint32(f-8)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto h
	}
	Fn9443(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(f-4)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	k = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto i
	}
	Fn9443(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	n = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	if l&128 != 0 {
		goto j
	}
	Fn9443(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = g + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+272))
	if uint32(o) < uint32(y) {
		e = e + 16
		g = o
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	Fn9443(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = p
	goto f
h:
	Fn28045(m, b)
	a = m.M
	goto b
a:
	return
i:
	Fn28045(m, c)
	a = m.M
	goto c
j:
	Fn28045(m, d)
	a = m.M
	goto d
}
func Fn4208(m *base.Module, l0 int32) {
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
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+264)))
	if x == 0 {
		goto i
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = Fn4228(m, b, B+17)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[66]))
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
	d = *(*int32)(unsafe.Add(a, _consts[66]))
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
	Fn4208(m, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto a
	}
b:
	return
i:
	k = *(*int32)(unsafe.Add(a, _consts[67]))
	y = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if uint32(y) <= uint32(b) {
		goto m
	}
c:
	l = Fn4243(m, b)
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
func Fn4265(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, B, d, C, D, n, E, o, F, c, e, G, p, q int32
	var b, H, f, I, g, h, i, r, s, t, j, u, k, v, l, w int32
	var J, x, K int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if y == 0 {
		goto e
	}
f:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if B != 1 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[67]))
	C = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if uint32(C) <= uint32(l0) {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == 0 {
		goto j
	}
	c = d
	e = n
k:
	G = *(*int32)(unsafe.Add(a, uint32(c)+120))
	p = *(*int32)(unsafe.Add(a, uint32(c+G&e)+144))
	if p == 0 {
		goto l
	}
	q = p
m:
	b = c + 120 + q<<3
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != I {
		goto a
	}
	g = 0
	if f == g {
		k = g
		goto b
	}
	h = b + 16
	i = l0 + 16
	r = f
n:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if s == t {
		goto o
	}
	k = s - t
b:
	if k == 0 {
		l = b
		goto c
	}
a:
	v = *(*int32)(unsafe.Add(a, uint32(b-4)))
	if v != 0 {
		q = v
		goto m
	}
	return l0
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Fn11775(m, l0+16, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	goto f
g:
	return l0
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w&64 != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = J - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	if x != 0 {
		goto d
	}
	if w&128 != 0 {
		goto p
	}
	Fn9443(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto q
	}
d:
	return l
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)+132))
	if uint32(l0) < uint32(D) {
		l = l0
		goto c
	}
	goto i
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = Fn11775(m, l0+16, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	F = *(*int32)(unsafe.Add(a, _consts[67]))
	c = F
	e = o
	goto k
l:
	return l0
o:
	j = 1
	u = r - j
	if u != 0 {
		h = h + j
		i = i + j
		r = u
		goto n
	}
	k = g
	goto b
p:
	Fn28045(m, l0)
	a = m.M
	return l
q:
	return 0
}
func Fn4311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, i, C, j, D, f, E, k, l, F, G, n, o, p, q int32
	var H, I, c, r, s, t, J, K, u, L, N, O, v, P, w, Q int32
	var x, y, e, R, S, z, g, d, h, T, A, U int32
	_ = K
	B = m.G0
	b = B - 16
	m.G0 = b
	i = 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C != i {
		goto g
	}
	f = l0 + 48
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 4 {
		goto h
	}
	l = 1
	F = Fn9553(m, f, b+12, l)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if F != 0 {
		goto i
	}
	n = l
	o = f
	p = 9
j:
	q = 0
	Fn9530(m, p, n, q, q, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
d:
	r = 0
	s = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	if base.B2i32(r < c)&base.B2i32(c < s) == r {
		goto k
	}
	K = 25546112
	u = 0
	L = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	if L&4 != 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[71]))
	Q = *(*int32)(unsafe.Add(a, _consts[72]))
	x = *(*int32)(unsafe.Add(a, uint32(w+(Q|c)<<2)))
	if x == -1 {
		g = u
		goto c
	}
	y = x
m:
	e = y + w
	R = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if R != c {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if S != 0 {
		goto e
	}
	d = e
f:
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = I
	goto d
g:
	j = 1
	Fn9529(m, j, j)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 0
		o = 0
		p = i
		goto j
	}
b:
	return
h:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	c = k
	goto d
k:
	t = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s - t
	Fn9538(m, t, 8959405, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto a
c:
	d = g
	goto f
l:
	N = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(c) < uint32(N) {
		goto o
	}
p:
	d = 0
	goto f
o:
	O = *(*int32)(unsafe.Add(a, _consts[71]))
	v = O + c<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if P != 0 {
		g = v
		goto c
	}
	goto p
q:
	g = u
	goto c
e:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if z != -1 {
		y = z
		goto m
	}
	goto q
n:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if A&65280 == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U + 1
	goto a
}
func Fn4593(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, t, T, e, U, f, b, V, k, g, W, u, X, l, n, v int32
	var w, x, h, y, i, z, Y, o, c, A, Z, aa, p, ab, ac, ad int32
	var ae, B, af, C, ag, ah, j, d, q, D, E, F, ai, G, H, I int32
	var J, K, r, L, N, O, P, aj, Q, s, R int32
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if S != 1 {
		goto f
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[74]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if V == 8 {
		goto g
	}
	p = b
h:
	if p == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9530(m, 3, 1, ac+16, 0, f)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	return
f:
	t = 1
	Fn9529(m, t, t)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		return
	}
a:
	return
j:
	switch l2 - 2 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	if c == 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	B = ae
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
		o = k
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if g == b {
		o = k
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if W&1 != 0 {
		goto o
	}
	x = g
p:
	h = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = base.B2i32(h == b)
	if h == b {
		i = y
		goto b
	}
	if h != 0 {
		x = h
		goto p
	}
	i = y
b:
	z = i
q:
	if z == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	o = Y
c:
	c = *(*int32)(unsafe.Add(a, uint32(o-12)))
	if c != 0 {
		goto j
	}
	A = 0
	Fn11878(m, A, 8916769, A)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return
r:
	aa = *(*int32)(unsafe.Add(a, _consts[74]))
	p = aa
	goto h
o:
	u = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if u == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+288))
	l = X
	n = u - 1
t:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = base.B2i32(v == b)
	if v == b {
		i = w
		goto b
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto t
	}
	i = w
	goto b
s:
	z = 0
	goto q
i:
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	return
l:
	ag = Fn27187(m, c)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	j = ag
d:
	d = j + 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	D = q & 255
	if D == 32 {
		j = d
		goto d
	}
	if 4294967290 < uint32(q-14) {
		j = d
		goto d
	}
	E = 1
	switch D - 43 {
	case 0:
		F = E
		goto e
	default:
	case 2:
		goto u
	}
	G = d - 1
	H = q
	I = E
v:
	J = 0
	K = H - 48
	if uint32(K) <= 9 {
		goto w
	}
	s = J
x:
	if I != 0 {
		goto y
	}
	R = s
z:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	return
k:
	if c == 0 {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = af
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
m:
	B = 0
	goto n
A:
	C = 0
	goto B
e:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	G = d
	H = ai
	I = F
	goto v
u:
	F = 0
	goto e
w:
	r = G + 1
	L = K
	N = J
C:
	O = 10
	P = N*O - L
	aj = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	Q = aj - 48
	if uint32(Q) < uint32(O) {
		r = r + 1
		L = Q
		N = P
		goto C
	}
	s = P
	goto x
y:
	R = 0 - s
	goto z
}
func Fn4626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, z, o, A, d, B, e, b, C, j, f, D, p, E, k int32
	var l, q, r, s, g, t, h, u, F, i, v, w, G, H, n, I int32
	var J, K, x, L, N, O, P, Q int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 1 {
		goto e
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[75]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, J+16, 0, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	o = 1
	Fn9529(m, o, o)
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
i:
	x = i - 4
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	N = Fn27204(m, v, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		i = j
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		i = j
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto k
	}
	s = f
l:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == b)
	if g == b {
		h = t
		goto c
	}
	if g != 0 {
		s = g
		goto l
	}
	h = t
c:
	u = h
m:
	if u == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	i = F
d:
	v = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if v != 0 {
		goto i
	}
	w = 0
	Fn11878(m, w, 8916811, w)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
n:
	H = *(*int32)(unsafe.Add(a, _consts[75]))
	n = H
	goto g
k:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = E
	l = p - 1
p:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto p
	}
	h = r
	goto c
o:
	u = 0
	goto m
h:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
j:
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	Fn8929(m, 0, 2, 8956020, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn4651(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, r, C, e, D, f, b, E, j, g, F, s, G, k, l, t int32
	var u, v, h, w, i, x, H, n, o, I, p, J, K, L, y, z int32
	var q, c, d, N, A, O int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 1 {
		goto d
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn9530(m, 3, 1, K+16, 0, f)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
d:
	r = 1
	Fn9529(m, r, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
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
	z = 9357320
k:
	q = z
l:
	c = Fn28022(m, q)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
	I = *(*int32)(unsafe.Add(a, _consts[74]))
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
	Fn9530(m, 9, 1, 0, 18, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
i:
	q = 9357320
	goto l
j:
	z = y
	goto k
m:
	base.MemoryCopy(m, A, q, c)
	goto n
}
func Fn4796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, e, r, s, c, t, f, u, v, w, x int32
	var g, d, y, h, z, i, A, j, B, k, C, D int32
	_, _ = u, C
	l = m.G0
	b = l - 16
	m.G0 = b
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 11
	p = Fn9565(m, o, 9289260, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = *(*int32)(unsafe.Add(a, uint32(e-s)))
	if c == 0 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	if w == 1 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 4096 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if z&4096 != 0 {
		goto f
	}
	i = 2
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
a:
	m.G0 = b + 16
	return
b:
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	f = 0
	u = Fn10008(m, t, f, 8491104, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if x&61440 != 0 {
		goto h
	}
	g = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	goto a
h:
	g = 3
	goto i
j:
	B = *(*int32)(unsafe.Add(a, _consts[76]))
	k = 0
	C = Fn10008(m, B, k, 8932442, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A&8192 != 0 {
		goto l
	}
	j = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	goto a
e:
	if d == 8192 {
		goto k
	}
	if d != 9021976 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y&61440 != 0 {
		goto n
	}
	h = 2
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto a
n:
	h = 3
	goto o
f:
	i = 3
	goto g
l:
	j = 3
	goto m
}
func Fn4948(m *base.Module) {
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
	ap = Fn4941(m, h+12, 4, G)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	if ap != -1 {
		goto c
	}
	aF = Fn4980(m, 25547750)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	p = base.I32_wrap_i64(aF)
d:
	*(*int32)(unsafe.Add(a, _consts[77])) = p
	r = p
	s = 4
	t = 25547804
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
	J = 25547780
	*(*int32)(unsafe.Add(a, _consts[78])) = 624
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	at = *(*int32)(unsafe.Add(a, _consts[79]))
	if at != 0 {
		goto g
	}
	b = K
	N = L
h:
	au = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = au ^ int32(uint32(i&2147483646|N&-2147483648)>>(uint(O)%32)) ^ (0-i&O)&-1727483681
	if b == 904 {
		goto i
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82])))
	C = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83])))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = ay ^ int32(uint32(C&2147483646|i&-2147483648)>>(uint(aa)%32)) ^ (0-C&aa)&-1727483681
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
	*(*int32)(unsafe.Add(a, _consts[78])) = 0
	goto j
g:
	c = K
	D = L
k:
	az = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	ab = 0
	ac = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = az ^ (ab-D&ac)&-1727483681 ^ int32(uint32(l&2147483646|D&-2147483648)>>(uint(ac)%32))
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
	aE = *(*int32)(unsafe.Add(a, _consts[77]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[77]))
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(d+916))) = ax ^ int32(uint32(Y&2147483646|k&-2147483648)>>(uint(Z)%32)) ^ (0-Y&Z)&-1727483681
	goto b
l:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	ad = 1
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = aA ^ (0-l&ad)&-1727483681 ^ int32(uint32(ae&2147483646|l&-2147483648)>>(uint(ad)%32))
	c = c + 8
	D = ae
	goto k
}
func Fn5340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn9530(m, n, o, 0, l, k)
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
	f = Fn9498(m, 1, 80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l2
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	A = Fn28022(m, l2)
	a = m.M
	Fn5445(m, b, p, l2, A)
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
	Fn9529(m, i, i)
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
	Fn5487(m, b, d, l1, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, h, F, G, H, I, c, d, n, J, o, K, e, L, p int32
	var N, i, f, j, q, r, s, O, t, u, v, w, x, k, y, z int32
	var A, B, P, C, l, D, g int32
	E = m.G0
	b = E - 4112
	m.G0 = b
	h = -1
	F = Fn5449(m, l0, b+16, 4095, b+12)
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
	e = Fn9490(m, c&2147483640+24)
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
	Fn9443(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = 0
	goto o
r:
	Fn28045(m, d)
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
func Fn5506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var e, j, k int64
	var E, c, F, G, H, l, I, J, K, n, o, L, p, N, O, f int32
	var d, g, q, r, s, P, t, u, v, w, x, h, y, z, A, B int32
	var Q, C, i, D, R, b int32
	e = l3
	E = m.G0
	c = E - 4112
	m.G0 = c
	if l4 == 0 {
		goto e
	}
	if l2 != 42 {
		goto f
	}
	G = Fn11261(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	l = 0
	if e <= 0 {
		b = l
		goto a
	}
	j = e
g:
	I = Fn5449(m, l1, c+16, 4096, c+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if I < 0 {
		goto h
	}
	f = c + 16 | 1
c:
	d = f + 1
	g = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	q = g & 255
	if q == 32 {
		f = d
		goto c
	}
	if 4294967290 < uint32(g-14) {
		f = d
		goto c
	}
	r = 1
	switch q - 43 {
	case 0:
		s = r
		goto d
	default:
	case 2:
		goto i
	}
	t = d - 1
	u = g
	v = r
j:
	w = 0
	x = u - 48
	if uint32(x) <= 9 {
		goto k
	}
	i = w
l:
	if v != 0 {
		goto m
	}
	D = i
n:
	Fn9591(m, l0, D)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	k = j - 1
	if k != 0 {
		j = k
		goto g
	}
	b = l
a:
	m.G0 = c + 4112
	return b
e:
	if l2 == 58 {
		goto o
	}
	if l2 != 36 {
		b = -1
		goto a
	}
o:
	if 0 <= e {
		goto p
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+158)))
	if F == 1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(e)
	b = 0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	b = 0
	goto a
f:
	b = -1
	goto a
b:
	return 0
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if K == 0 {
		goto r
	}
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	p = L - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		b = n
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	b = n
	goto a
r:
	b = -1
	goto a
d:
	P = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	t = d
	u = P
	v = s
	goto j
i:
	s = 0
	goto d
k:
	h = t + 1
	y = x
	z = w
s:
	A = 10
	B = z*A - y
	Q = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	C = Q - 48
	if uint32(C) < uint32(A) {
		h = h + 1
		y = C
		z = B
		goto s
	}
	i = B
	goto l
m:
	D = 0 - i
	goto n
}
func Fn5525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, k, b, l, n, o, i, c, p, q, r, e, s, t, u, v int32
	var w, x, y, z, A, j, B, C, D, d, h, E, f int32
	g = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	if l1 <= g {
		goto e
	}
	l = Fn5461(m, l0, b+12)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l < 0 {
		d = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o != 2 {
		d = g
		goto b
	}
	i = l1
g:
	c = Fn5463(m, l0, b+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		f = -1
		goto c
	}
	q = Fn5461(m, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		h = c
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if base.B2i32(0 < e)&(e&1) != 0 {
		h = c
		goto d
	}
	if e < 0 {
		goto h
	}
	u = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	Fn5462(m, l0, b+16, e, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn5511(m, b+16, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9584(m, l2, c, y, b+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	Fn9443(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = i - 1
	if j == 0 {
		goto e
	}
	B = Fn5461(m, l0, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B < 0 {
		d = c
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D == 2 {
		i = j
		goto g
	}
	d = c
b:
	if d != 0 {
		h = d
		goto d
	}
	f = -1
c:
	m.G0 = b + 32
	return f
d:
	Fn9443(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = -1
	goto c
e:
	f = 0
	goto c
a:
	return 0
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9578(m, l2, c, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn5461(m, l0, b+12)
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
	d = Fn5463(m, l0, b+4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		c = g
		goto b
	}
	s = Fn5461(m, l0, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s < 0 {
		l = d
		goto d
	}
	u = Fn11261(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = Fn5525(m, l0, w, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn9584(m, l2, d, z, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9443(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = h - 1
	if i == 0 {
		goto h
	}
	C = Fn5461(m, l0, b+12)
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
	Fn9443(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = -1
	goto b
g:
	Fn9443(m, d)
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
	Fn11804(m, I)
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
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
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
	Fn11874(m, 1, 8589805, 0)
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
	j = Fn5456(m, l0, a+12, a)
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
	n = Fn5449(m, l0, a+272, 256, a+8)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n < 0 {
		c = d
		goto b
	}
	p = Fn5456(m, l0, a+12, a)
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
	Fn9577(m, l1, a+272, x, y)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	s = Fn5449(m, l0, a+16, 256, a+4)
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
	Fn9583(m, l1, a+272, u, a+16, v)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn5599(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, f, b, l, n, o, g, p, q, h, r, s, d, c, t, u int32
	var i, v, e, w, j, x int32
	k = m.G0
	f = 16
	b = k - f
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto b
	}
	g = 0
c:
	p = Fn9566(m, l, g, 9069318, b)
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
func Fn5600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, f, b, l, n, o, g, p, q, h, r, s, d, c, t, u int32
	var i, v, e, w, j, x int32
	k = m.G0
	f = 16
	b = k - f
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if n == 8 {
		goto b
	}
	g = 0
c:
	p = Fn9566(m, l, g, 9069318, b)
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
func Fn5851(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	l = Fn9565(m, k, 8990884, b+16)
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
	e = Fn5842(m, c, o)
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
	t = Fn5476(m, d, d, b+44, l2, 9357320, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = t
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = Fn5914(m, c, e, v, g, 43)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w < 0 {
		goto g
	}
	Fn5937(m, l0, l1, c, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, E)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 9127924
	f = 0
	r = Fn5476(m, f, f, b+44, l2, 8580701, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = r
	goto f
g:
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	z = Fn9987(m, y, 8852319, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn9443(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, p, q, r, s, t, u, c int32
	var v, w, x, y, z, A, B int32
	var e, C, D, f, g, E int64
	_ = z
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch i - 36 {
	case 0:
		goto e
	default:
	case 6:
		goto f
	case 7:
		goto g
	case 22:
		goto h
	}
	Fn9593(m, l2, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
f:
	if l1 == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if 0 <= C {
		goto c
	}
	Fn9592(m, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
e:
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 0 <= e {
		goto i
	}
	Fn9592(m, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto j
	}
	Fn9593(m, l2, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn9591(m, l2, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto b
	}
a:
	return
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn9598(m, l2, d, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn9598(m, l2, p, base.I32_wrap_i64(e))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
c:
	t = Fn11261(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if 0 < D {
		goto k
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = Fn11308(m, y, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
k:
	c = 0
	f = 0
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = *(*int32)(unsafe.Add(a, uint32(v+c)))
	Fn5960(m, w, l1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f + 1
	E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if g < E {
		c = c + 4
		f = g
		goto l
	}
	goto d
	goto d
}
func Fn5974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, c, r, d, s, f int32
	var t, u, v, w, x int32
	var g, y int64
	_ = w
	h = m.G0
	b = h - 16
	m.G0 = b
	g = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[86])))
	if g < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[87])))
	n = Fn5536(m, l, b, g, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(p)+120)))
	if n != 0 {
		goto d
	}
	if e&65535 != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[88])))
	w = Fn11308(m, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i)+120)))
	if j != 1 {
		goto f
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
b:
	return
d:
	if e&65535 != 1 {
		goto g
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 10 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 != 0 {
		goto i
	}
j:
	Fn11805(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
h:
	y = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto j
}
func Fn5975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, f, r, s, t, u int32
	var v, w, x, c, y, d, z, g, A, B, C, D, E int32
	var F int64
	_ = D
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn11261(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[87])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[86])))
	n = Fn5531(m, k, b, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[88])))
	D = Fn11308(m, C, b)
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
	Fn11804(m, r)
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
	Fn9593(m, l2+81952, 0)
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
	Fn11805(m, b)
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
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, e, q, f, r, s, t, u int32
	var v, w, x, c, y, d, z, g, A, B, C, D, E int32
	var F int64
	_ = D
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn11261(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	k = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[87])))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[86])))
	n = Fn5541(m, k, b, l)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[88])))
	D = Fn11308(m, C, b)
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
	Fn11804(m, r)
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
	Fn9593(m, l2+81952, 0)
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
	Fn11805(m, b)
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
func Fn6076(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9856(m, b)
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
	Fn9528(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
e:
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	if g != 0 {
		goto k
	}
l:
	h = 0
	Fn11878(m, h, 8491231, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
k:
	q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	r = *(*int32)(unsafe.Add(a, _consts[90]))
	if q == r {
		goto b
	}
	goto l
f:
	d = i & -3
	goto g
h:
	if d&2 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[91]))
		y = *(*int32)(unsafe.Add(a, uint32(x)+228))
		e = y
		goto c
	}
	c = Fn9465(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 38654705664
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(v)
	C = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	w = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(w)
	e = c
	goto c
i:
	j = 6
	goto j
}
func Fn6098(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn9490(m, d&-8+24)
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
	Fn9528(m)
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
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	if k != 0 {
		goto k
	}
l:
	l = 0
	Fn11878(m, l, 8491231, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(k)+16))
	t = *(*int32)(unsafe.Add(a, _consts[90]))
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
func Fn6352(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, r, L, N, c, k, s, O, e, P, t, Q, l, n, u int32
	var v, w, f, x, g, y, z, R, S, A, T, U, V, B, d, o int32
	var C, W, h, X, D, Y, p, q, E, F, G, i, H, j, I, J int32
	var Z, aa, ab int32
	K = m.G0
	b = K - 32
	m.G0 = b
	r = l1 + 44
	L = Fn11258(m, r, 8891099, 10)
	a = m.M
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if N != 0 {
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = 16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S + A
	Fn11872(m, 2, 9211489, b+A)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
a:
	U = Fn11258(m, r, 8893326, 10)
	a = m.M
	if U != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if V != 0 {
		goto h
	}
i:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 16
	Fn11872(m, 2, 9211604, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
b:
	m.G0 = b + 32
	return 0
f:
	c = *(*int32)(unsafe.Add(a, _consts[94]))
	k = 0
	s = 0
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	e = *(*int32)(unsafe.Add(a, uint32(O+k)))
	if e == c {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if P&1 != 0 {
		goto k
	}
	w = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = base.B2i32(f == c)
	if f == c {
		g = x
		goto c
	}
	if f != 0 {
		w = f
		goto l
	}
	g = x
c:
	y = g
m:
	if y != 0 {
		goto a
	}
	z = s + 1
	R = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if uint32(z) < uint32(R) {
		k = k + 4
		s = z
		goto j
	}
	goto g
k:
	t = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if t == 0 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+288))
	l = Q
	n = t - 1
o:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = base.B2i32(u == c)
	if u == c {
		g = v
		goto c
	}
	if n != 0 {
		l = l + 4
		n = n - 1
		goto o
	}
	g = v
	goto c
n:
	y = 0
	goto m
e:
	return 0
h:
	B = 0
	d = *(*int32)(unsafe.Add(a, _consts[95]))
	o = B
	C = B
p:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+288))
	h = *(*int32)(unsafe.Add(a, uint32(W+o)))
	if h == d {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if X&1 != 0 {
		goto q
	}
	G = h
r:
	i = *(*int32)(unsafe.Add(a, uint32(G)+8))
	H = base.B2i32(i == d)
	if i == d {
		j = H
		goto d
	}
	if i != 0 {
		G = i
		goto r
	}
	j = H
d:
	I = j
s:
	if I != 0 {
		goto b
	}
	J = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+272))
	if uint32(J) < uint32(Z) {
		o = o + 4
		C = J
		goto p
	}
	goto i
q:
	D = *(*int32)(unsafe.Add(a, uint32(h)+272))
	if D == 0 {
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+288))
	p = Y
	q = D - 1
u:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	F = base.B2i32(E == d)
	if E == d {
		j = F
		goto d
	}
	if q != 0 {
		p = p + 4
		q = q - 1
		goto u
	}
	j = F
	goto d
t:
	I = 0
	goto s
}
func Fn6612(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, c, K, L, N, O, P, Q, R, S, n, u, T, z, f, U int32
	var V, b, v, e, o, W, X, Y, Z, A, w, p, aa, ab, ac, ad int32
	var B, x, q, ae, af, ag, ah, C, y, D, d, ai, j, g, aj, r int32
	var ak, al, am, E, F, an, k, h, ao, s, ap, aq, ar, G, as, at int32
	var au, av, aw, ax, ay, H, az, l, i, aA, t, aB, aC, aD, I int32
	var aE, aF, aG, aH, aI, aJ, aK, aL int64
	_ = at
	J = m.G0
	c = J - 1136
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	L = Fn9565(m, K, 8580701, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L == -1 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != 1184 {
		goto e
	}
	n = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = m.G0
	z = 32
	f = T - z
	m.G0 = f
	Fn27541(m, f, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	V = m.G0
	b = V - 1664
	m.G0 = b
	Fn27450(m, b+128, u)
	a = m.M
	v = 0
f:
	e = -1
	o = b + 128 + v
	W = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if 3328 < uint32(W) {
		d = e
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(o+2))))
	if 3328 < uint32(X) {
		d = e
		goto a
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(o+4))))
	if 3328 < uint32(Y) {
		d = e
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(o+6))))
	if 3328 < uint32(Z) {
		d = e
		goto a
	}
	A = v + 8
	if A != 512 {
		v = A
		goto f
	}
	w = 0
g:
	p = b + 128 + w
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(p+512))))
	if 3328 < uint32(aa) {
		d = e
		goto a
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(p+514))))
	if 3328 < uint32(ab) {
		d = e
		goto a
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(p+516))))
	if 3328 < uint32(ac) {
		d = e
		goto a
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(p+518))))
	if 3328 < uint32(ad) {
		d = e
		goto a
	}
	B = w + 8
	if B != 512 {
		w = B
		goto g
	}
	x = 0
h:
	q = b + 128 + x
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(q+1024))))
	if 3328 < uint32(ae) {
		d = e
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(q+1026))))
	if 3328 < uint32(af) {
		d = e
		goto a
	}
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(q+1028))))
	if 3328 < uint32(ag) {
		d = e
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(q+1030))))
	if 3328 < uint32(ah) {
		d = e
		goto a
	}
	C = x + 8
	if C != 512 {
		x = C
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aH
	Fn27442(m, b+96, u)
	a = m.M
	y = b - -64
	Fn27443(m, b, y, 64)
	a = m.M
	Fn27451(m, c+48, y, u, b+32)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(n))) = aL
	D = 64
	Fn27550(m, y, D)
	a = m.M
	Fn27550(m, b, D)
	a = m.M
	d = 0
a:
	m.G0 = b + 1664
	ai = m.G0
	j = ai - 16
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	g = 0
i:
	aj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(aj+g))) = uint8(r)
	ak = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(ak+g+1))) = uint8(r)
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(al+g+2))) = uint8(r)
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*uint8)(unsafe.Add(a, uint32(am+g+3))) = uint8(r)
	E = g + 4
	if 32 != E {
		g = E
		goto i
	}
	m.G0 = f + 32
	if d != 0 {
		goto j
	}
	av = Fn11261(m)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = av
	Fn9598(m, l1, c+48, 1088)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	Fn9598(m, l1, c+16, 32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	H = 16
	az = m.G0
	l = az - H
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c + H
	i = 0
k:
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(aA+i))) = uint8(t)
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aB+i+1))) = uint8(t)
	aC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aC+i+2))) = uint8(t)
	aD = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+i+3))) = uint8(t)
	I = i + 4
	if 32 != I {
		i = I
		goto k
	}
c:
	m.G0 = c + 1136
	return
b:
	return
d:
	O = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn6481(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
e:
	R = *(*int32)(unsafe.Add(a, _consts[96]))
	Fn9541(m, R, 1, 8748739, 0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	goto c
j:
	F = 16
	an = m.G0
	k = an - F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c + F
	h = 0
l:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+h))) = uint8(s)
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap+h+1))) = uint8(s)
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(aq+h+2))) = uint8(s)
	ar = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*uint8)(unsafe.Add(a, uint32(ar+h+3))) = uint8(s)
	G = h + 4
	if 32 != G {
		h = G
		goto l
	}
	as = *(*int32)(unsafe.Add(a, _consts[96]))
	at = Fn9987(m, as, 8591181, 0)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6718(m *base.Module, l0 int32, l1 int32) {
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
	if y != 23127440 {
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
	e = Fn9490(m, b&-8+24)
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
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto e
	}
j:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	F = *(*int32)(unsafe.Add(a, _consts[30]))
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
func Fn6778(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
b:
	return
e:
	e = 0
	Fn11878(m, e, 8895340, e)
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
	q = Fn6773(m, l0+16, b-4168)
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
func Fn7358(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, f, p, q, d, g, r, b, h, s, i, t, u, c, j int32
	var v, k, w, l, x, n, y, z int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto d
	}
e:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(z)
	return
d:
	Fn11320(m, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 != 0 {
		goto f
	}
	Fn9443(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 != 0 {
		goto j
	}
	Fn9443(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto e
a:
	return
f:
	Fn28045(m, f)
	a = m.M
	goto g
h:
	d = 4
	g = 0
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(r+d-4)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h&64 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = s - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	if h&128 != 0 {
		goto m
	}
	Fn9443(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(u+d)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j&64 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	k = v - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	if j&128 != 0 {
		goto n
	}
	Fn9443(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	l = g + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l) < uint32(x) {
		d = d + 8
		g = l
		goto l
	}
	goto i
m:
	Fn28045(m, b)
	a = m.M
	goto b
n:
	Fn28045(m, c)
	a = m.M
	goto c
j:
	Fn28045(m, n)
	a = m.M
	goto k
}
func Fn7365(m *base.Module, l0 int32, l1 int32) {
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
	o = Fn9547(m, e, n)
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
	Fn9530(m, q, r, 0, s, p)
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
	Fn9529(m, l, l)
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
	Q = *(*int32)(unsafe.Add(a, uint32((P^i)&255<<2)+uint32(_consts[97])))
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
	L = *(*int32)(unsafe.Add(a, uint32((K^g)&w<<(uint(d)%32))+uint32(_consts[97])))
	x = 8
	y = L ^ int32(uint32(g)>>(uint(x)%32))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	O = *(*int32)(unsafe.Add(a, uint32((y^N)&w<<(uint(d)%32))+uint32(_consts[97])))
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
func Fn7384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, v, b, l, w, n, x, c, y, o, p, z, q, d, r, A int32
	var B, f, g, h, i, C, j, D, s, E, F, G, t, k, H, I int32
	var u, J int32
	_ = I
	e = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	l = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != l {
		goto e
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q != 0 {
		d = q
		goto d
	}
	j = 0
g:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	if D == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if 4096 <= uint32(F) {
		goto i
	}
	t = 2
	k = Fn7385(m, j+16, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = base.B2i32(k == -1)
	if k == -1 {
		goto j
	}
	u = 3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	if k == -1 {
		goto b
	}
	J = 1
	*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(J)
b:
	m.G0 = b + 16
	return
c:
	Fn9530(m, g, i, 0, h, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = e
		g = l
		h = e
		i = e
		goto c
	}
a:
	return
d:
	r = 16
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn28022(m, d+r)
	a = m.M
	if A == B {
		j = d
		goto g
	}
	f = c
	g = 9
	h = r
	i = 1
	goto c
f:
	o = 1
	p = Fn9547(m, c, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto d
	}
	f = c
	g = 9
	h = 16
	i = o
	goto c
h:
	s = 0
	Fn8929(m, s, 2, 8930154, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = 4096
	Fn8929(m, 0, 2, 8518394, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	u = t
	goto k
}
func Fn7571(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*uint8)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[101]))) = uint8(v)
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
		u = 8710982
	}
A:
	b = u
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11882(m, 8463617, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	h = -1
	goto d
b:
	p = l1 << 3
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100]))) = e
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[101]))) = uint8(E)
	h = 0
	goto d
h:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	e = D
	goto b
i:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	f = Fn11425(m, y, c+28)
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
	Fn11872(m, 2, 9038149, c+16)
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
	Fn9443(m, g)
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
	Fn28045(m, g)
	a = m.M
	e = f
	goto b
y:
	u = 8705109
	goto A
m:
	b = 8780740
	goto a
l:
	b = 8800673
	goto a
t:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	b = 8493992
	goto a
x:
	b = 8896023
	goto a
w:
	b = 8891287
	goto a
q:
	b = 8414685
	goto a
v:
	b = 8839066
	goto a
u:
	b = 8839331
	goto a
s:
	b = 8869551
	goto a
p:
	b = 8758555
	goto a
o:
	b = 8494133
	goto a
n:
	b = 8459864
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
func Fn7605(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, a, i, j, k, c, d, e, l, f, n, g int32
	h = m.G0
	a = h - 416
	m.G0 = a
	i = Fn12071(m, a+26)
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
	j = Fn11854(m, 0, 8564329, a)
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
	d = Fn28022(m, c)
	b = m.M
	e = Fn9490(m, d&-8+24)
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
	c = 9193152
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
func Fn7727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, u, b, v, g, w, d, x, y, h, z, A, e, B, i, j int32
	var C, D, k, l, n, o, p, q, E, F, c, G, r, H, I, s int32
	var J, t, K, L, N int32
	_, _ = H, K
	f = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 2 {
		goto e
	}
	d = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 4 {
		goto f
	}
	h = 1
	z = Fn9553(m, d, b+12, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		k = d
		l = h
		goto g
	}
h:
	e = l0 - -64
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 4 {
		goto i
	}
	j = 2
	C = Fn9553(m, e, b+8, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto j
	}
	k = e
	l = j
g:
	n = k
	o = l
	p = 9
k:
	q = 0
	Fn9530(m, p, o, q, q, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if c == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != -1 {
		goto d
	}
	if s != -2147483648 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[102]))
	t = 0
	K = Fn10008(m, J, t, 8608605, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = F
	goto c
e:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		n = f
		o = f
		p = 1
		goto k
	}
a:
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	goto h
i:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	c = i
	goto c
l:
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	r = 0
	H = Fn10008(m, G, r, 8633463, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	N = base.I32_div_s(s, c)
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	goto b
}
func Fn7862(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9559(m, b, 1)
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
	Fn9535(m, 1, 4, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	A = b
g:
	Fn11805(m, A)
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
	d = Fn9490(m, f&-8+24)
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
func Fn7906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, x, g, y, d, z, A, h, i, B, b, e, C, D, j, k int32
	var E, l, n, o, p, q, r, F, f, s, G, t, H, I, u, v int32
	var J, K, w int32
	c = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 2 {
		goto c
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto d
	}
	h = 1
	i = Fn9547(m, d, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if i == 0 {
		l = d
		n = h
		goto e
	}
	b = i
f:
	e = l0 - -64
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if C == 6 {
		goto g
	}
	j = 2
	k = Fn9547(m, e, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if k != 0 {
		f = k
		goto b
	}
	l = e
	n = j
e:
	o = 4
	p = l
	q = n
	r = 9
h:
	Fn9530(m, r, q, 0, o, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if t == 0 {
		goto j
	}
	u = 16
	v = Fn7907(m, b+u, s, f+u, t)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	K = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if K&64 != 0 {
		goto k
	}
	w = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	return
c:
	g = 2
	Fn9529(m, g, g)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		o = c
		p = c
		q = c
		r = 1
		goto h
	}
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	b = A
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = D
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	G = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = I + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
k:
	w = 6
	goto l
}
func Fn7982(m *base.Module, l0 int32, l1 int32) {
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
	l = 25554932
g:
	Fn11323(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn9500(m, l0+16, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 9227519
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
	Fn9443(m, n)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	m.G0 = d + 16
	return
f:
	l = 25554796
	goto g
a:
	return
e:
	K = Fn28029(m, o, u)
	a = m.M
	e = K + o
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if L == 0 {
		goto j
	}
	N = Fn28017(m, e, u)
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
	b = Fn9441(m, c&-8+24)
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
	S = Fn11305(m, l, b)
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
	Fn28045(m, b)
	a = m.M
c:
	E = 9227519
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
	W = Fn28029(m, s, E)
	a = m.M
	g = W + s
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if X == 0 {
		goto s
	}
	Y = Fn28017(m, g, E)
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
func Fn8085(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn9547(m, i, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o != 0 {
		p = o
		goto d
	}
	Fn9530(m, 9, 1, 0, 4, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
e:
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
	y = *(*int32)(unsafe.Add(a, _consts[104]))
	if y == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9530(m, 4, 2, L+16, 0, e)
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
	Fn8082(m, l0, l1, p, z, l2, l2, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, _consts[104]))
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
	Fn9530(m, 9, 2, 0, 19, e)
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
func Fn8141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, D, o, E, i, F, G, p, q, H, r, s, t, u, I int32
	var d, v, J, w, e, f, K, g, b, j, L, N, O, x, y, z int32
	var c, h, P, Q, R, A, B, S, T, k, U, C, V int32
	_ = Q
	l = 0
	n = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if D != n {
		goto g
	}
	i = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto h
	}
	p = 1
	q = Fn9547(m, i, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		d = q
		goto e
	}
	r = 9
	s = i
	t = p
	u = 4
i:
	Fn9530(m, r, t, 0, u, s)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
c:
	return
e:
	v = 0
	J = m.G0
	w = 16
	e = J - w
	m.G0 = e
	f = d + w
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = f + K
	if f == v {
		goto j
	}
	if g == 0 {
		goto k
	}
	if uint32(g) <= uint32(f) {
		c = 1
		goto b
	}
	b = f
l:
	j = 0
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch L - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		x = b
		goto f
	default:
		c = j
	case 4:
		goto m
	}
b:
	h = c
d:
	if h == 0 {
		goto n
	}
	A = v
o:
	m.G0 = e + 16
	if A == -1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Fn9656(m, S, B, 8739308, 4, d)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if C&65280 == 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V + 1
	goto c
g:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		r = n
		s = l
		t = l
		u = 0
		goto i
	}
a:
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	d = G
	goto e
j:
	h = 0
	goto d
k:
	h = 0
	goto d
p:
	c = y
	goto b
f:
	y = 1
	z = x + y
	if uint32(z) < uint32(g) {
		b = z
		goto l
	}
	goto p
m:
	if g-b < 3 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	switch N - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		goto r
	default:
		c = j
		goto b
	}
q:
	h = 0
	goto d
r:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	switch O - 48 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 17, 18, 19, 20, 21, 22, 49, 50, 51, 52, 53, 54:
		x = b + 2
		goto f
	default:
		c = j
		goto b
	}
n:
	*(*int32)(unsafe.Add(a, uint32(e))) = 8739308
	P = *(*int32)(unsafe.Add(a, _consts[105]))
	Q = Fn10008(m, P, 0, 8923221, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	A = -1
	goto o
}
func Fn8408(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	t = Fn9565(m, r, 9291220, b+16)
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
	Fn11878(m, p, 8764911, p)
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
	Fn8929(m, 0, 2, 9036108, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	k = Fn12798(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	n = Fn12530(m, k, h, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if n == 0 {
		goto g
	}
	Fn1511(m, n, l1, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
f:
	l = 0
	Fn8929(m, l, 2, 8764948, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
g:
	o = 0
	Fn8929(m, o, 8, 8814410, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn8453(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, w, d, l, x, n, y, b, z, o, p, A, B, e, q, r int32
	var s, C, f, g, h, i, D, E, t, F, G, j, H, u, I, J int32
	var k, K, L, v, N int32
	c = 0
	w = m.G0
	d = w - 4112
	m.G0 = d
	l = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != l {
		goto d
	}
	b = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z != 6 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	e = B
f:
	q = 16
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = e + q
	C = Fn28022(m, s)
	a = m.M
	if r == C {
		goto g
	}
	f = 9
	g = 1
	h = b
	i = q
c:
	Fn9530(m, f, g, 0, i, h)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = d + 4112
	return
g:
	if r == 0 {
		goto h
	}
	t = Fn8452(m, s, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	j = Fn13190(m, t)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = 0
	K = Fn9575(m, l1, J, k, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	Fn13191(m, j)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = l
		g = c
		h = c
		i = c
		goto c
	}
a:
	return
e:
	o = 1
	p = Fn9547(m, b, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if p != 0 {
		e = p
		goto f
	}
	f = 9
	g = o
	h = b
	i = 16
	goto c
h:
	Fn9543(m, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	Fn9538(m, 1, 8739120, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
j:
	u = 0
	Fn11878(m, u, 8600228, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(v-4))) = 0
	*(*int32)(unsafe.Add(a, uint32(v-8))) = j
	goto b
}
func Fn8530(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9565(m, t, 8702552, d+-32)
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
	Fn11882(m, 8491047, 0)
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
	Fn9538(m, 2, 8959271, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
	Fn9538(m, 3, 8432941, d+-48)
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
	j = Fn27602(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	if j != 0 {
		g = j
		goto d
	}
	Fn27619(m, c+8, 14, 0)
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
	Fn11878(m, n, 8917025, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto a
l:
	Fn27619(m, c+8, 18, 0)
	a = m.M
	e = -1
	goto c
m:
	Fn27619(m, c+8, 25, 0)
	a = m.M
	e = -1
	goto c
n:
	Fn27619(m, c+8, 34, 0)
	a = m.M
	e = -1
	goto c
o:
	p = base.B2i32(f&65535 == 8) | base.B2i32(4294967293 < uint32(f))
	goto p
q:
	Fn27619(m, c+8, 16, 0)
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
func Fn8650(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, k, l, n, o, e, p, q, r, b, s, t, u int32
	var v, c, w, x, y, z, A, d, B, C, D, f, E, F, G, H int32
	var I, J int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	j = *(*int32)(unsafe.Add(a, uint32(i)+148))
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	n = *(*int32)(unsafe.Add(a, uint32(l)+152))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if e != 0 {
		goto d
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if f != 0 {
		goto l
	}
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	H = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[H].(func(*base.Module, int32, int32))(m, l0, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(e)+556))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.T0[q].(func(*base.Module, int32))(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if b != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)+32))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, b, s, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto n
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if c != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto i
o:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+60))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, c, w, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto p
j:
	if d != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto k
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = *(*int32)(unsafe.Add(a, _consts[106]))
	m.T0[C].(func(*base.Module, int32, int32))(m, d, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto r
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+860)))
	Fn8834(m, f, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8819(m *base.Module, l0 int32) {
	a := m.M
	var c, s, t, u, j, d, e, k, v, f, w, l, x, n, y, z int32
	var A, b, o, B, g, C, D, E, h, F, p, G, q, H, i, I int32
	var J, K, L, r, N, O, P int32
	c = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < c {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if u == 1 {
		goto e
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g != 0 {
		goto g
	}
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)+20))
	m.T0[I].(func(*base.Module, int32))(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn8580(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	P = m.G0
	m.G0 = P + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j != 0 {
		goto j
	}
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(B)
	goto f
j:
	d = c
	e = j
	k = c
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = v + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if w == 0 {
		b = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		b = e
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = A
c:
	o = k + 1
	if uint32(o) < uint32(b) {
		d = d + 16
		e = b
		k = o
		goto l
	}
	goto k
a:
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+28))
	m.T0[D].(func(*base.Module, int32))(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto h
i:
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		goto m
	}
	q = 0
n:
	m.T0[F].(func(*base.Module, int32, int32))(m, h, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto b
m:
	G = *(*int32)(unsafe.Add(a, uint32(p)+780))
	q = G
	goto n
}
func Fn9439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, r, j, s, k, l, G, t, H, f, u, n, v int32
	var g, o, I, w, h, J, K, L, N, x, p, O, i, P, Q, R int32
	var q, y, S, T, c, z, U, V, d, e, W, A, B, X, Y, C int32
	_ = U
	D = m.G0
	b = D - 1024
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, _consts[107]))
	if E == 0 {
		goto f
	}
g:
	m.G0 = b + 1024
	return
f:
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	if F != 0 {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	if P == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, _consts[110]))
	R = *(*int32)(unsafe.Add(a, _consts[111]))
	q = Q
	y = R
j:
	if q != 0 {
		c = q
		z = y
		goto k
	}
i:
	S = *(*int32)(unsafe.Add(a, _consts[91]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+44))
	c = T
	z = 0
k:
	U = Fn27990(m, b, 1024, l0, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	d = Fn28022(m, b)
	a = m.M
	e = Fn9441(m, d&-8+24)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 644245094401
	A = e + 16
	if d != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[112])) = e
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(d+A))) = uint8(B)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if X&64 == B {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[113])) = z
	*(*int32)(unsafe.Add(a, _consts[114])) = c
	C = 1
	*(*int32)(unsafe.Add(a, _consts[107])) = C
	*(*uint8)(unsafe.Add(a, _consts[115])) = uint8(C)
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	if r != 0 {
		f = r
		goto a
	}
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[108]))
	if s == j {
		f = j
		goto a
	}
	k = s
p:
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l != 0 {
		goto q
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(k)+32))
	if t != 0 {
		k = t
		goto p
	}
	f = j
a:
	u = *(*int32)(unsafe.Add(a, _consts[117]))
	if u != -1 {
		i = u
		goto b
	}
	n = 0
	v = *(*int32)(unsafe.Add(a, _consts[108]))
	if v == n {
		i = n
		goto b
	}
	g = v
s:
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o != 0 {
		goto t
	}
u:
	w = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if w != 0 {
		g = w
		goto s
	}
	i = n
b:
	q = f
	y = i
	goto j
v:
	H = *(*int32)(unsafe.Add(a, uint32(l)+104))
	f = H
	goto a
q:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if G != 1 {
		goto v
	}
	goto r
w:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto x
	}
	K = *(*int32)(unsafe.Add(a, _consts[89]))
	if K == 0 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if L != 149 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if N != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[118]))
	if x != 0 {
		p = x
		goto e
	}
c:
	p = h
e:
	O = *(*int32)(unsafe.Add(a, uint32(p)+20))
	i = O
	goto b
t:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if I != 1 {
		goto w
	}
	goto u
x:
	J = *(*int32)(unsafe.Add(a, uint32(o)+68))
	p = J
	goto e
d:
	return
l:
	base.MemoryCopy(m, A, b, d)
	goto m
n:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	goto o
}
func Fn9446(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, b, d, e, o, h, p, q, r, i, s, t, f, u, v int32
	var w, x, j, g, y, z int32
	var k, l int64
	_ = v
	n = m.G0
	c = n - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[119]))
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
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn9447(m, c)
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
	Fn9450(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9449(m, b, l0)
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
	s = Fn9448(m, b, l0)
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
	f = Fn28044(m, l0)
	a = m.M
	if f == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	u = *(*int32)(unsafe.Add(a, uint32(b)+228))
	v = Fn11307(m, u, int32(uint32(f)>>3), c+16)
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
func Fn9682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, d, g, e, h, i, f, c, t, b, u, v, j, k, l, n int32
	var w, o, p, q, r, x int32
	s = l0
	d = *(*int32)(unsafe.Add(a, _consts[120]))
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
	c = Fn9490(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[120])) = c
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
	x = *(*int32)(unsafe.Add(a, _consts[111]))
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
	l = *(*int32)(unsafe.Add(a, _consts[111]))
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
	q = *(*int32)(unsafe.Add(a, _consts[111]))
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
func Fn9740(m *base.Module, l0 int32, l1 int32) {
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
	v = Fn9560(m, c, b+12, b+8, k)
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
	Fn9530(m, l, o, 0, p, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	m.G0 = b + 16
	return
b:
	Fn10012(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[121])) = s
	goto b
l:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[122]))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d+16, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[89]))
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
	Fn9529(m, 0, g)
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
func Fn9858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, s, f, t, u, e, g, l, b, v, w, x, n, o, p int32
	var h, q, r, i, j, k int32
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0 + 16
	if l3 != 0 {
		i = d
		j = c
		goto a
	}
	k = c
b:
	return k
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	k = j
	goto b
g:
	f = l0 + 16
	if 3 <= uint32(d) {
		goto h
	}
i:
	Fn11872(m, 8, 8827463, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l3 != 0 {
		goto d
	}
	return -1
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 0 {
		goto g
	}
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	n = b + g + 1
	o = e - b
	p = Fn28008(m, n, 0, o)
	a = m.M
	if p != 0 {
		goto k
	}
	h = o
l:
	if h+b+2 != d {
		goto m
	}
	q = 0
n:
	r = q + b
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + r + 2
	if l3 == 0 {
		k = c
		goto b
	}
	i = e - r
	j = c
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = x
	j = -1
	goto a
o:
	e = d - 2
	g = l0 + 17
	l = Fn28008(m, g, 0, e)
	a = m.M
	if l != 0 {
		goto p
	}
	b = e
q:
	if uint32(b) < uint32(e) {
		goto r
	}
s:
	Fn11872(m, 8, 8827434, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l3 != 0 {
		goto d
	}
	return -1
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if t != 0 {
		goto o
	}
	goto i
c:
	return 0
p:
	b = l - g
	goto q
r:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+f+1))))
	if v == 0 {
		goto j
	}
	goto s
k:
	h = p - n
	goto l
m:
	q = h + 1
	goto n
}
func Fn10823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, c, b, h, i, e, j, p, k, q, r, s, t, l, u int32
	var d, v, w, f, x, n, y, z int32
	var A int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = g + o
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = h - 1
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(j) <= uint32(i) {
		goto d
	}
	k = i
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+k*20)+11)))
	if r&2 == 0 {
		goto a
	}
	Fn10093(m, e, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if t != 0 {
		goto f
	}
g:
	d = Fn9465(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149697
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(c))) = d
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if n&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	goto c
d:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if p&64 == 0 {
		goto a
	}
	k = j
	goto e
b:
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
	goto g
}
func Fn10876(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10870(m, d, k, e, l1, l0)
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
	Fn10436(m, c, l, l1, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
c:
	Fn10322(m, b, g, l1, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	Fn10099(m, l0)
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
	Fn10436(m, c, 0, l1, l0)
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
func Fn10936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, p, q, r, s, f, t, c, d, u, e int32
	var v, w, g, h, x, y, z, i int32
	var A int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if j&2 != 0 {
		goto c
	}
	Fn11805(m, b+56)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11805(m, b+72)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	if q&16 != 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + s
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	if e&65280 != 0 {
		goto f
	}
	g = e
g:
	if g&255 != 4 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if h <= x {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if y != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return 1
c:
	k = Fn10932(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return k
	}
a:
	return 0
d:
	Fn11872(m, 8, 8871852, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	g = w
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1
	goto i
}
func Fn11227(m *base.Module, l0 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[123]))
	g = *(*int32)(unsafe.Add(a, _consts[124]))
	if uint32(x-g) < uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[124])) = g + f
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
	Fn9443(m, D)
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
	y = Fn10060(m, f)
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
func Fn11462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, w, d, i, f, j, k, g, b, x, c, h, e, l, y int32
	var n, o, z, p, q, A, r, s, B, t int32
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[125]))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 16 <= uint32(i-f) {
		goto c
	}
	j = 32
	k = i - d
	if uint32(k) <= uint32(j) {
		goto d
	}
	g = k
e:
	b = Fn9490(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[125])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	c = b + 16
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = c
	h = 0
	e = l1 + 44
	l = Fn11258(m, e, 8485665, 9)
	a = m.M
	if l != 0 {
		goto g
	}
	n = h
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	o = Fn11258(m, e, 8499765, 12)
	a = m.M
	if o != 0 {
		goto i
	}
	p = h
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	q = Fn11258(m, e, 8479929, 9)
	a = m.M
	if q != 0 {
		goto k
	}
	r = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	s = Fn11258(m, e, 8480166, 11)
	a = m.M
	if s != 0 {
		goto m
	}
	t = h
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	return 0
b:
	v = Fn9441(m, 16)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		c = v
		goto a
	}
f:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 16
	c = f
	goto a
d:
	g = j
	goto e
g:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	n = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	p = z
	goto j
k:
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	r = A
	goto l
m:
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	t = B
	goto n
}
func Fn11561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var T, e, U, C, D, V, W, p, q, X, E, r, F, g, h, Y int32
	var G, Z, aa, H, s, I, t, i, ab, ac, ad, f, c, J, K, u int32
	var v, w, ae, L, x, b, af, j, N, k, O, y, ag, ah, d, z int32
	var ai, aj, A, P, Q, l, R, n, B, S, ak, o, al, am int32
	_ = V
	T = m.G0
	e = T - 16
	m.G0 = e
	U = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if U != 0 {
		goto m
	}
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if ab != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if ac == 0 {
		goto a
	}
	Fn11549(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto d
	}
a:
	m.G0 = e + 16
	return
o:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if c&14 == 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[126]))
	if J == 0 {
		goto p
	}
	b = J
q:
	af = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if af == b {
		goto e
	}
	if c&8 != 0 {
		goto r
	}
s:
	if c&4 != 0 {
		goto t
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+32))
	A = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if b == 0 {
		goto u
	}
	P = 1
	if A == b {
		B = P
		goto g
	}
	Q = A
v:
	l = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if l != 0 {
		goto w
	}
x:
	if l != 0 {
		B = P
		goto g
	}
	R = b
y:
	n = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if A != n {
		goto z
	}
h:
	B = base.B2i32(n != 0)
g:
	S = B
A:
	if S != 0 {
		o = c
		goto b
	}
B:
	Fn11552(m, f, l0, l1)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto d
	}
	goto a
m:
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 0 {
		goto C
	}
	p = D
D:
	q = *(*int32)(unsafe.Add(a, uint32(C)+16))
	X = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = *(*int32)(unsafe.Add(a, uint32(q+(X|p)<<2)))
	if E == -1 {
		goto E
	}
	r = E + q
	F = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if F == l1 {
		t = r
		goto i
	}
	g = r
	h = F
F:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if Y != p {
		goto f
	}
	if h == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G != Z {
		goto f
	}
	aa = Fn28009(m, h+16, l1+16, G)
	a = m.M
	if aa == 0 {
		t = g
		goto i
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if H == -1 {
		goto G
	}
	s = H + q
	I = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if I != l1 {
		g = s
		h = I
		goto F
	}
	t = s
i:
	i = t
j:
	if i != 0 {
		goto o
	}
	goto n
C:
	V = Fn11774(m, l1)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = W
	goto D
E:
	i = 0
	goto j
G:
	i = 0
	goto j
d:
	return
b:
	if o&16 == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	Fn11872(m, 8, 8969644, e)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto d
	}
	goto a
e:
	o = c
	goto b
p:
	K = *(*int32)(unsafe.Add(a, _consts[108]))
	if K != 0 {
		goto H
	}
I:
	x = 0
k:
	b = x
	goto q
H:
	u = K
J:
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v != 0 {
		goto K
	}
L:
	L = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if L != 0 {
		u = L
		goto J
	}
	goto I
K:
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ae != 1 {
		x = w
		goto k
	}
	if w != 0 {
		x = w
		goto k
	}
	goto L
r:
	j = 0
	if b == j {
		d = j
		goto c
	}
	if b == l0 {
		d = j
		goto c
	}
	N = l0
M:
	k = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if k != 0 {
		goto N
	}
O:
	if k == 0 {
		d = j
		goto c
	}
	O = Fn11331(m, b+88, l1)
	a = m.M
	if O == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(O)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	if ag&4 == 0 {
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if ah == b {
		d = y
		goto c
	}
l:
	d = 0
c:
	if d != 0 {
		goto P
	}
Q:
	if c&1 != 0 {
		goto e
	}
	goto s
N:
	if b != k {
		N = k
		goto M
	}
	goto O
P:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if c&16 != 0 {
		o = z
		goto b
	}
	if z&16 == 0 {
		o = z
		goto b
	}
	goto Q
t:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ai != l0 {
		goto a
	}
	goto B
u:
	S = 0
	goto A
w:
	if b != l {
		Q = l
		goto v
	}
	goto x
z:
	if n != 0 {
		R = n
		goto y
	}
	goto h
	goto h
}
func Fn11579(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, f, q, c, r, g, s, t, u, v, d, w, e, x int32
	var h, y, z, b, i, A, j, B, k, l, C, D int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 1 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+68))
	u = *(*int32)(unsafe.Add(a, uint32(g)+20))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	d = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, t, l0+48, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if h&65280 == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(z)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	j = A - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto f
	}
	Fn9443(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 25639048 {
		goto g
	}
	Fn9443(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	D = m.G0
	m.G0 = D + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = 1
	Fn9529(m, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto c
	}
a:
	return
f:
	Fn28045(m, b)
	a = m.M
	goto b
g:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = l
	*(*int32)(unsafe.Add(a, _consts[128])) = l
	goto h
}
func Fn11648(m *base.Module, l0 int32) int32 {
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
	c = Fn9490(m, d&-8+24)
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
	v = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[129])))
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
func Fn11719(m *base.Module, l0 int64) int32 {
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
	b = Fn9490(m, c&-8+24)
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
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l0)<<2)+uint32(_consts[129])))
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
func Fn11927(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, d, q, c, r, s, e, f, t, g, u, v, h, w int32
	var i, x, y, z, A, B int32
	var j, k, l, n, C, D, E, F, G int64
	_, _, _ = r, y, A
	o = m.G0
	b = o - 160
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[130]))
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
	*(*int32)(unsafe.Add(a, _consts[131])) = 61
	g = 0
h:
	if g != 0 {
		goto i
	}
j:
	D = *(*int64)(unsafe.Add(a, _consts[132]))
	*(*int64)(unsafe.Add(a, uint32(b)+55)) = D
	E = *(*int64)(unsafe.Add(a, _consts[133]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, _consts[135]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
c:
	i = *(*int32)(unsafe.Add(a, _consts[136]))
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	if 2 <= x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	A = Fn27967(m, i, 9313474, b+16)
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
	r = Fn27780(m, 0, 1000, c+8)
	a = m.M
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = 1000000000
	l = base.I64_div_u_s(j, k)
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	s = base.I32_div_u_s(base.I32_wrap_i64(j-l*k), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(s)
	goto e
l:
	h = Fn28022(m, b+32)
	a = m.M
	if h != 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 31093567915781749
	goto c
f:
	f = 0
	Fn27852(m, b+128, b+132, f, b+136)
	a = m.M
	C = int64(*(*int32)(unsafe.Add(a, uint32(e)+36)))
	t = Fn27849(m, n+C, e)
	a = m.M
	if f <= t {
		g = e
		goto h
	}
	goto g
i:
	u = Fn27848(m, b+96, b+32)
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
	y = Fn27967(m, i, 9313468, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var i, s, b, t, j, d, k, c, l, n, o, h, e, f, u, p int32
	var q, r, v, w, x, y, z, A, B, g int32
	var C, D int64
	i = 0
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l6))) = i
	if l2 != 0 {
		goto c
	}
	j = i
d:
	d = m.Gophper.User_get(m, l0, l1, l2, j, l4, l5)
	a = m.M
	if uint32(l5) < uint32(d) {
		goto e
	}
	k = d
f:
	if d < 0 {
		goto g
	}
	c = k
h:
	if c < 0 {
		goto i
	}
	o = 29
	if c == 0 {
		g = o
		goto a
	}
	h = b
	e = l4
	f = 0
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	u = Fn28022(m, e)
	a = m.M
	if 5 < uint32(f) {
		goto k
	}
	p = 1
	q = u + e + p
	if uint32(q) < uint32(c+l4) {
		h = h + 4
		e = q
		f = f + p
		goto j
	}
k:
	if uint32(f) < 6 {
		g = o
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	r = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = Fn28006(m, v, r, 10)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = Fn28006(m, y, 0, 10)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l6))) = l3
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = B
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = D
	g = r
a:
	m.G0 = b + 32
	return g
c:
	t = Fn28022(m, l2)
	a = m.M
	j = t
	goto d
e:
	k = -68
	goto f
g:
	c = d
	goto h
i:
	l = 0
	if c != -44 {
		goto l
	}
	n = l
m:
	g = n
	goto a
l:
	n = l - c
	goto m
b:
	return 0
}
func Fn12145(m *base.Module) {
	a := m.M
	var e, z, b, n, o, p, q, r, f, s, g, h, c, d, i, t int32
	var A, B, j, u, C, D, E, F, v, w, k, x, y, G, l, H int32
	var I int64
	_ = A
	e = 0
	z = m.G0
	b = z - 192
	m.G0 = b
	n = -1
	o = e
	p = e
	q = e
c:
	if n != 1 {
		goto d
	}
	r = 1
e:
	f = r
	s = o
	g = p
	h = q
a:
	if f == 0 {
		goto f
	}
	if s != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+88))
	Fn11507(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, _consts[138])) = h
	f = 0
	goto a
d:
	r = 0
	goto e
i:
	m.G0 = b + 192
	return
f:
	c = *(*int32)(unsafe.Add(a, _consts[139]))
	if c == 0 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = d
k:
	if d != 0 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(t)
	A = 25638312
	B = *(*int32)(unsafe.Add(a, _consts[138]))
	j = b + 16
	*(*int32)(unsafe.Add(a, _consts[138])) = j
	u = b + 12
	if u == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	f = 1
	s = t
	g = c
	h = B
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	goto m
n:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = int32(m.ExcTag)
	I = int64(m.ExcVals[0])
	m.ExcPending = 0
	if F == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
o:
	v = int32(I)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	k = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 12
	y = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if y == 0 {
		goto b
	}
	if x == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == x {
		goto q
	}
	l = 0
r:
	if l == 0 {
		goto s
	}
	n = l
	o = w
	p = g
	q = h
	goto c
b:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	l = y
	goto r
s:
	Fn12165(m, k, w)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, k, b, l, n, g, o, h, e, p, c, q, r, i, s, f int32
	var t, u, j, v, w, x int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = 1
	k = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if k&4 != 0 {
		goto e
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	if e != 1 {
		goto b
	}
	if l1 == -4 {
		goto f
	}
g:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c != 0 {
		goto h
	}
i:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f
	Fn11878(m, f, 8523693, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != 0 {
		goto j
	}
k:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = h
	return h
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	g = n - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto k
a:
	return 0
b:
	u = e | base.B2i32(l1 != -4)
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(u)
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = j | 128
	v = Fn12113(m, l1, l2, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(e)
	x = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = x&-129 | j&128
	return v
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if p&4 == 0 {
		goto b
	}
	goto g
h:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	i = r - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto i
}
func Fn12324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	af = Fn12308(m, b, 23248868)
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
	ap = Fn12325(m, T, w)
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
	ae = Fn12325(m, b, w)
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
func Fn12565(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, d, p, q, e, r, s, f, t, u, g int32
	var v, w, h, x, y, i, z, A, j, B, C int32
	if l0 != 0 {
		goto c
	}
d:
	return
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto u
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	goto d
e:
	k = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto f
	}
a:
	return
g:
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[n].(func(*base.Module, int32))(m, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto h
i:
	p = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[p].(func(*base.Module, int32))(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto j
k:
	r = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[r].(func(*base.Module, int32))(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto l
m:
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[t].(func(*base.Module, int32))(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto n
o:
	v = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[v].(func(*base.Module, int32))(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
q:
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[x].(func(*base.Module, int32))(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto r
s:
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[z].(func(*base.Module, int32))(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto t
u:
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[B].(func(*base.Module, int32))(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn12640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, u, c, d, v, e, k, w, l, n, f, x, y, h, o, z int32
	var p, q, r, s, g, A, B, i, t, b int32
	_, _ = x, A
	j = 0
	u = m.G0
	c = u - 32
	m.G0 = c
	if l0 == j {
		b = j
		goto a
	}
	d = 1
	if l2 <= 0 {
		b = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v <= 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e == 0 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k == 0 {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+36))
	switch w {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	case 4:
		goto e
	}
a:
	m.G0 = c + 32
	return b
e:
	h = l1
	o = l2
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	p = z - 9
	if int32(1)<<(uint(p)%32)&8388627 != 0 {
		goto g
	}
	q = 0
h:
	if q == 0 {
		goto i
	}
	i = 1
	t = o - i
	if t != 0 {
		h = h + i
		o = t
		goto f
	}
	b = i
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	f = 0
	x = Fn12600(m, l0, l, 528, 2, n, f, f, f, 9305196, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	b = f
	goto a
c:
	b = 0
	goto a
b:
	return 0
g:
	q = base.B2i32(uint32(p) <= 23)
	goto h
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = s
	g = 0
	A = Fn12600(m, l0, r, 504, 2, s, g, g, g, 9324286, c+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = g
	goto a
}
func Fn12655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, d int64
	var e, u, v, k, w, l, b, x, y, z, A, B, C, D, E, f int32
	var g, F, G, n, o, p, H, c, I, q, J, K, h, L, N, r int32
	var O, s, P, i, Q, R int32
	_, _, _, _ = y, C, J, R
	if l2&8 == 0 {
		goto c
	}
	j = Fn27790(m, l1)
	a = m.M
	e = Fn12043(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if e == -1 {
		goto h
	}
	b = Fn13374(m, e, 8992232)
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
	G = *(*int32)(unsafe.Add(a, _consts[144]))
	if G <= l1 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[145]))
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
	*(*int32)(unsafe.Add(a, _consts[131])) = 8
	d = -1
d:
	if 0 <= d {
		goto m
	}
f:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = base.B2i32(f == q)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8855
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8856
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return q
c:
	h = Fn12043(m, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if h == -1 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, _consts[143]))
	i = m.T0[P].(func(*base.Module, int32) int32)(m, 4)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8857
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 8858
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	return 0
a:
	return 0
h:
	v = *(*int32)(unsafe.Add(a, _consts[131]))
	k = v - 2
	if uint32(k) <= 73 {
		goto p
	}
	l = 1500
q:
	return l
p:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[142]))))
	l = w
	goto q
i:
	y = Fn12030(m, e)
	a = m.M
	goto c
m:
	J = Fn13373(m, b)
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
	C = Fn13379(m, b)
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
	I = Fn12009(m, c)
	a = m.M
	if I != 0 {
		goto r
	}
	t = Fn27777(m, c, j, g)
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
	*(*int32)(unsafe.Add(a, _consts[131])) = 70
	d = -1
	goto d
n:
	N = *(*int32)(unsafe.Add(a, _consts[131]))
	r = N - 2
	if uint32(r) <= 73 {
		goto s
	}
	s = 1500
t:
	return s
s:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[142]))))
	s = O
	goto t
o:
	R = Fn12030(m, h)
	a = m.M
	return 2
}
func Fn12686(m *base.Module, l0 int32, l1 int32) {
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
	e = 9287909
	N = Fn12653(m, l0, 1, e)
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
	x = Fn28022(m, l1)
	a = m.M
	if x <= 0 {
		b = e
		goto a
	}
	Q = Fn12653(m, l0, x, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	b = e
a:
	S = Fn12653(m, l0, 1, b)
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
	d = 9273729
	H = Fn12653(m, l0, 1, d)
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
	w = Fn28022(m, l1)
	a = m.M
	if w <= 0 {
		b = d
		goto a
	}
	K = Fn12653(m, l0, w, l1)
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
	z = Fn12653(m, l0, 1, 9287909)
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
	v = 9287909
	if c == 0 {
		b = v
		goto a
	}
	F = Fn12653(m, l0, c, f)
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
	D = Fn12653(m, l0, 6, 9156974)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	f = t + 1
	goto o
r:
	B = Fn12653(m, l0, c, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto f
	goto f
}
func Fn12703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, n, o, c, d, p, e, q, r, s, t, h, u, v, k, i int32
	var l, w, f, x, y, z, A, j, b, B int32
	g = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < g {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	if l0 != 0 {
		goto f
	}
	d = Fn28022(m, l1)
	a = m.M
	if d < 0 {
		j = g
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[143]))
	e = m.T0[p].(func(*base.Module, int32) int32)(m, d+1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if e == 0 {
		j = g
		goto c
	}
	if d != 0 {
		goto g
	}
h:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(r)
	b = e
a:
	B = m.G0
	m.G0 = B + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = l0
	goto a
c:
	b = j
	goto a
i:
	if c < 0 {
		goto j
	}
	h = Fn28022(m, l0)
	a = m.M
	if c^2147483647 < h {
		goto k
	}
	k = 0
	if k < h {
		goto l
	}
	i = k
m:
	l = i + c
	w = *(*int32)(unsafe.Add(a, _consts[146]))
	f = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l+1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if f == 0 {
		goto n
	}
	if c != 0 {
		goto o
	}
p:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f+l))) = uint8(A)
	j = f
	goto c
f:
	c = Fn28022(m, l1)
	a = m.M
	if c != 0 {
		goto i
	}
	b = l0
	goto a
b:
	return 0
g:
	base.MemoryCopy(m, e, l1, d)
	goto h
j:
	s = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = 0
	goto a
k:
	u = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = 0
	goto a
l:
	i = h
	goto m
n:
	y = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = 0
	goto a
o:
	base.MemoryCopy(m, f+i, l1, c)
	goto p
}
func Fn12721(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn12685(m, t, 9300121)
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
	l = Fn28022(m, k)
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
	z = Fn12685(m, w, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	C = Fn12685(m, B, 9159778)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = Fn12685(m, E, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	J = Fn12685(m, I, 9285711)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	q = 1
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = Fn12489(m, L, N, q)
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
	Y = Fn12685(m, X, 9287909)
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
	Fn12711(m, l1, d, 115, d, 9305571, b)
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
	Fn12269(m, c, c, c, 21, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	g = 0
	goto d
l:
	f = Fn12718(m, e, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, _consts[141]))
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
	T = Fn12685(m, S, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[V].(func(*base.Module, int32))(m, f)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = *(*int32)(unsafe.Add(a, _consts[143]))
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
	t = *(*int32)(unsafe.Add(a, _consts[143]))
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
	v = *(*int32)(unsafe.Add(a, _consts[141]))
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
func Fn13088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, f, g, r, s, b, h, i, j, k, l, t, u, v, w int32
	var x, y, e, z, A, n, d, B, C, D, c, E, o, F int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto f
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if base.B2i32(i != -1)&base.B2i32(i <= h) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if k&32 != 0 {
		goto g
	}
h:
	l = 3
	t = Fn13062(m, b, l, l1, l2, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != -1 {
		goto a
	}
	v = Fn12689(m, 9299373)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn12703(m, v, 9252519)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = Fn12703(m, x, 9344683)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	switch A - 1 {
	case 0:
		goto i
	case 1:
		n = 1818
		goto d
	default:
	}
j:
	if e != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	E = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if E != 0 {
		goto a
	}
	o = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	F = m.G0
	m.G0 = F + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k & -33
	goto h
d:
	d = 0
	Fn12997(m, b, 2, n, d, d, e, 8655487, d, d, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto j
i:
	n = 3069
	goto d
k:
	C = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[C].(func(*base.Module, int32))(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13089(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, f, g, r, s, b, h, i, j, k, l, t, u, v, w int32
	var x, y, e, z, A, n, d, B, C, D, c, E, o, F int32
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto f
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if g == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, r, l1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if base.B2i32(i != -1)&base.B2i32(i <= h) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if k&32 != 0 {
		goto g
	}
h:
	l = 3
	t = Fn13062(m, b, l, l1, l2, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if t != -1 {
		goto a
	}
	v = Fn12689(m, 9299373)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn12703(m, v, 9252519)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	e = Fn12703(m, x, 9344683)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	switch A - 1 {
	case 0:
		goto i
	case 1:
		n = 1818
		goto d
	default:
	}
j:
	if e != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	E = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if E != 0 {
		goto a
	}
	o = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	F = m.G0
	m.G0 = F + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k & -33
	goto h
d:
	d = 0
	Fn12997(m, b, 2, n, d, d, e, 8655487, d, d, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	goto j
i:
	n = 3069
	goto d
k:
	C = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[C].(func(*base.Module, int32))(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13090(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, f, g, q, r, b, h, i, j, k, s, t, u, v, w int32
	var x, e, y, z, l, d, A, B, C, c, D, n, E int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto f
	}
	if l0 == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+100))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, q, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if h < 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if base.B2i32(i != -1)&base.B2i32(i <= h) != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if k&32 != 0 {
		goto g
	}
h:
	s = Fn13062(m, b, 4, l1, l2, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if s != -1 {
		goto a
	}
	u = Fn12689(m, 9299373)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = Fn12703(m, u, 9252519)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	e = Fn12703(m, w, 9344683)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	switch z - 1 {
	case 0:
		goto i
	case 1:
		l = 1818
		goto d
	default:
	}
j:
	if e != 0 {
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = 2
	D = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if D != 0 {
		goto a
	}
	n = 111
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	E = m.G0
	m.G0 = E + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = k & -33
	goto h
d:
	d = 0
	Fn12997(m, b, 2, l, d, d, e, 8655487, d, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto j
i:
	l = 3069
	goto d
k:
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[B].(func(*base.Module, int32))(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn13232(m *base.Module, l0 int32) {
	a := m.M
	var r, b, h, i, e, f, j, s, c, t, k, u, l, v, w, n int32
	var x, y, z, A, B, d, o, C, p, D, E, q, g, F, G, H int32
	var I int32
	if l0 != 0 {
		goto f
	}
g:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch r - 1 {
	case 0, 8:
		goto h
	default:
	case 3:
		goto i
	}
c:
	H = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto g
d:
	F = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[F].(func(*base.Module, int32))(m, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q == 0 {
		goto c
	}
	g = q
	goto d
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		g = b
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 0 < i {
		goto j
	}
	p = h
k:
	D = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[D].(func(*base.Module, int32))(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = b
	goto d
j:
	e = i
	f = 0
	j = 0
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(s+f)))
	if c == 0 {
		d = e
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 18 {
		d = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		d = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if u == 18 {
		d = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto m
	}
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto o
	}
e:
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[z].(func(*base.Module, int32))(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	d = B
b:
	o = j + 1
	if o < d {
		e = d
		f = f + 4
		j = o
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = C
	goto k
m:
	v = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[v].(func(*base.Module, int32))(m, l)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto n
	}
a:
	return
o:
	x = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[x].(func(*base.Module, int32))(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, e, n, o, f, p, q, d int32
	var c, g, h float64
	i = m.G0
	b = i - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k <= 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n == 3 {
		d = e
		goto d
	}
	Fn13262(m, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 3 {
		d = f
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, b+32)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8592135
	Fn13230(m, l0, 23, 9315432, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	goto a
d:
	c = *(*float64)(unsafe.Add(a, uint32(d)+16))
	if base.F64_ge(c, float64(-0.5)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(0.5)) != 0 {
		*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_copysign(float64(0), c)
		goto a
	}
g:
	g = base.F64_floor(c)
	if base.F64_ge(base.F64_sub(c, g), float64(0.5)) != 0 {
		goto h
	}
	h = g
i:
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = h
	goto a
h:
	h = base.F64_add(g, float64(1))
	goto i
}
func Fn13580(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[147]))))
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
func Fn13649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var l, w, b, x, h, n, o, f, i, p, y, j, k, q, r, c int32
	var e, s, t, z, A, g, B, C, u, v, d int32
	l = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	if l0 != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 80
	d = -1
a:
	m.G0 = b + 16
	return d
f:
	h = 0
	if l6 != 0 {
		goto g
	}
	n = h
h:
	if n != 0 {
		d = h
		goto a
	}
	o = b + 8
	f = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	i = *(*int32)(unsafe.Add(a, uint32(l0)+720))
	if i == f {
		j = f
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if p == 0 {
		j = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	j = 1
c:
	if j == 0 {
		d = h
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	*(*int32)(unsafe.Add(a, uint32(l4))) = k
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q == k {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r <= 0 {
		goto b
	}
	c = q
	e = r
i:
	if e == 0 {
		goto j
	}
	if uint32(e) < 6 {
		goto b
	}
	if e&-2 == 6 {
		goto b
	}
	s = 8
	t = e - s
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	g = z | A<<(uint(s)%32)
	if uint32(t) < uint32(g) {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	u = 8
	v = c + u
	if C|B<<(uint(u)%32) != l1 {
		c = v + g
		e = t - g
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	d = 1
	goto a
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x == 0 {
		goto f
	}
	goto e
g:
	n = l2 & 4096
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(l7))) = 80
	d = -1
	goto a
j:
	d = 0
	goto a
}
func Fn13987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, s, d, e, b, t, u, f, v, g, h, w, x, i, y, j int32
	var z, c, k, l, A, n, o, p, B, C, D, q, E int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[148])))
	if r == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto d
	}
e:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2426, 8808816)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 50, 110, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
c:
	s = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2282)) = uint16(s)
	return 1
f:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
	h = e + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + b
	if b == g {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[149])))
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[148])))
	c = z
	k = j
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = Fn28008(m, h, l, b)
	a = m.M
	if A == 0 {
		goto i
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+2283)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l0)+2282)) = uint8(l)
	return p
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if d-1 == b {
		goto f
	}
	goto e
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2431, 8808816)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn13998(m, l0, 50, 110, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	B = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+2283)) = uint8(B)
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8979220, 2446, 8808816)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	Fn13998(m, l0, 43, 110, q, q)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
i:
	n = 1
	o = k - n
	if o != 0 {
		c = c + n
		k = o
		goto h
	}
	goto b
	goto b
}
func Fn14002(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var I, d, b, e, J, p, K, q, L, r, N, s, O, t, P, u int32
	var Q, v, w, f, x, y, z, A, B, l, n, C, D, E, F, G int32
	var i, j, g, c, h, k, R, H, S, o int32
	I = m.G0
	d = I - 16
	m.G0 = d
	if l1 != 0 {
		goto f
	}
g:
	o = 1
e:
	m.G0 = d + 16
	return o
f:
	b = l0
	e = l1
h:
	switch l2 - 4097 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
	if e <= 0 {
		goto l
	}
	w = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	f = w & 255
	if 0 <= w {
		i = f
		j = 1
		goto c
	}
	if f&224 == 192 {
		goto m
	}
	if f&240 == 224 {
		goto n
	}
	if f&248 != 240 {
		goto o
	}
	if uint32(e) < 4 {
		goto p
	}
	n = -3
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if C&192 != 128 {
		g = n
		goto b
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < D {
		g = n
		goto b
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	if -65 < E {
		g = n
		goto b
	}
	F = C<<12&258048 | f<<18&1835008
	if uint32(F-1114112) < 4293918720 {
		goto q
	}
	G = 63
	i = E&G | D&G<<6 | F
	j = 4
c:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = i
	g = j
b:
	c = g
a:
	if c < 0 {
		goto r
	}
	h = e - c
	k = b + c
d:
	if l3 != 0 {
		goto s
	}
t:
	if h != 0 {
		b = k
		e = h
		goto h
	}
	goto g
k:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = N << 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	t = O<<16 | s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	u = P<<8 | t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u | Q
	v = 4
	h = e - v
	k = b + v
	goto d
j:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = K << 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q | L
	r = 2
	h = e - r
	k = b + r
	goto d
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = J
	p = 1
	h = e - p
	k = b + p
	goto d
l:
	c = 0
	goto a
m:
	if e == 1 {
		goto u
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if x&192 != 128 {
		goto v
	}
	y = f << 6 & 1984
	if uint32(y) < 128 {
		goto w
	}
	i = x&63 | y
	j = 2
	goto c
u:
	c = -1
	goto a
v:
	c = -3
	goto a
w:
	c = -4
	goto a
n:
	if uint32(e) < 3 {
		goto x
	}
	z = -3
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if A&192 != 128 {
		g = z
		goto b
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	if -65 < B {
		g = z
		goto b
	}
	l = A<<6&4032 | f<<12&61440
	if uint32(l) < 2048 {
		goto y
	}
	if l&63488 != 55296 {
		goto z
	}
	c = -2
	goto a
x:
	c = -1
	goto a
y:
	c = -4
	goto a
z:
	i = l | B&63
	j = 3
	goto c
o:
	c = -2
	goto a
p:
	c = -1
	goto a
q:
	c = -4
	goto a
r:
	o = -1
	goto e
s:
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = m.T0[l3].(func(*base.Module, int32, int32) int32)(m, R, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto A
	}
	if H <= 0 {
		o = H
		goto e
	}
	goto t
A:
	return 0
}
func Fn14295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, g, h, q, r, s, c, i, d, e, t, u, v, w, x int32
	var j, k, y, z, f, l, n, o, A, B, C, D, E int32
	_, _, _, _, _, _ = r, t, w, y, A, D
	p = m.G0
	b = p - 80
	m.G0 = b
	if 0 < l3 {
		goto c
	}
d:
	m.G0 = b + 80
	return
c:
	g = 1
	h = l3 - g
	if l3 == g {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	r = Fn14335(m, l0, 9159498, b - -64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = 1
	if h != c {
		goto e
	}
	o = c
f:
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	A = Fn14335(m, l0, 8558373, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+h))))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = Fn14335(m, l0, 9016332, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		goto d
	}
a:
	return
e:
	i = l3 - 2
	d = c
	e = l2 + 1
g:
	if d == 0 {
		goto h
	}
i:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	w = Fn14335(m, l0, 9159498, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = d + 1
	if 16 <= j {
		goto j
	}
	f = j
k:
	l = 1
	n = i - l
	if n != 0 {
		i = n
		d = f
		e = e + l
		goto g
	}
	o = f
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	t = Fn14335(m, l0, 8558373, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
j:
	k = 0
	y = Fn14335(m, l0, 9356698, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = k
	goto k
}
func Fn14409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, d, n, e, o, p, f, q, r, s, t, u, b, c int32
	var g, h, v, i, w, x, y int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j < l1 {
		goto d
	}
e:
	return l0
d:
	if 16777216 <= l1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e&2 != 0 {
		goto g
	}
	if e&8 != 0 {
		goto h
	}
	t = Fn15811(m, l1, 4, 8988612, 279)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
i:
	if b == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g <= 0 {
		goto c
	}
	h = g << 2
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, b, c, h)
c:
	if c == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = v << 2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if w&8 != 0 {
		goto k
	}
	Fn15910(m, c, i, 8988612, 207)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto e
f:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8988612, 269, 8717627)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 3, 114, d, d)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
g:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8988612, 273, 8717627)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 3, 105, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
h:
	r = Fn15811(m, l1, 4, 8988612, 277)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = r
	goto i
j:
	return 0
k:
	Fn15915(m, c, i, 8988612, 205)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b = Fn15905(m, 76, 8976915, 231)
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
	p = Fn14473(m, b, l2, l3)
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
	Fn14404(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14404(m, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14404(m, d)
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
	Fn15908(m, b, 8976915, 257)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
e:
	Fn14404(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14404(m, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14404(m, d)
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
	Fn15908(m, b, 8976915, 257)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
f:
	Fn14404(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14404(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14404(m, d)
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
	Fn15908(m, b, 8976915, 257)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn14478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn14612(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, p, q, r, s, t, u, v, w, x, y int32
	var g, h, i, z, A, B, j, d, C, D, E, F, G, H, I, J int32
	var K, f, L, N, O, P, c int32
	_, _ = D, L
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l != 0 {
		goto f
	}
g:
	e = 1
	p = Fn15679(m, l0, 9093927)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		c = e
		goto b
	}
	r = Fn15679(m, l0, 9014704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		c = e
		goto b
	}
	t = Fn15679(m, l0, 9134417)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto h
	}
	v = Fn15679(m, l0, 9129200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		c = e
		goto b
	}
	x = Fn15679(m, l0, 9134332)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if h == 0 {
		goto c
	}
	i = 8
	z = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, 0, b+i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z <= 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = B
b:
	m.G0 = b + 16
	return c
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = P
	goto b
f:
	n = Fn15692(m, l0, 8809597, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	goto g
a:
	return 0
h:
	c = -1
	goto b
i:
	c = 0
	goto b
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	d = Fn15715(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if d != 0 {
		goto j
	}
k:
	Fn15712(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
j:
	D = Fn15030(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn15046(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 0 < F {
		f = j
		goto e
	}
	H = Fn15494(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		goto l
	}
	J = Fn15509(m, d, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J <= 0 {
		goto m
	}
	f = 5
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
m:
	L = Fn15031(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
l:
	f = 1
	goto e
}
func Fn14618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, h, y, z, i, j, k, l, c, b, A, n, B, d int32
	var C, o, e, D, E, p, F, G, H, q, f, I, r, J, s, g int32
	var K, t, L, N, O, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch v - 1 {
	case 0:
		i = l0
		j = 24
		k = 28
		goto b
	default:
	case 4:
		goto d
	}
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1496, 8474205)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 46, 155, h, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	l = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l+k)))
	b = *(*int32)(unsafe.Add(a, uint32(l+j)))
	if b == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	n = A
f:
	if n != 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	u = 0
i:
	return u
d:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = z
	j = 40
	k = 44
	goto b
a:
	return 0
e:
	n = 0
	goto f
g:
	if b == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	d = B
k:
	if d == 0 {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = C & 983047
m:
	return base.B2i32(o == 65538)
j:
	d = 0
	goto k
l:
	o = 0
	goto m
h:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e <= 0 {
		goto n
	}
	G = Fn15169(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 44 {
		f = 8630685
		goto c
	}
	if uint32(e) < 17 {
		f = 8630777
		goto c
	}
	if uint32(e) < 25 {
		goto o
	}
	q = 8630827
p:
	f = q
c:
	if c == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	r = I
r:
	if c == 0 {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = J
t:
	g = Fn15145(m, r, f, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if g == 0 {
		goto u
	}
	t = 0
	L = Fn15137(m, b, g, t, t)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn15124(m, g)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = L
	goto i
n:
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8976183, 1511, 8474205)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 46, 118, p, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return 0
o:
	q = 8630885
	goto p
q:
	r = 0
	goto r
s:
	s = 0
	goto t
u:
	return 0
}
func Fn14744(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn14412(m, l0, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8980631, 180, 8896040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 3, 524291, q, q)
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
func Fn15139(m *base.Module, l0 int32, l1 int32) int32 {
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
	B = Fn15174(m, l0)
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
	I = Fn28015(m, 8686214, r)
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
	*(*int32)(unsafe.Add(a, uint32(i))) = 8686214
	v = 0
	N = Fn15976(m, d+-48, l1)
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
	R = Fn15490(m, P, Q, d+-48)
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
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8987827, 880, 8735863)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 122, l, l)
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
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8987827, 891, 8735863)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 130, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = k
	goto b
}
func Fn15196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, b, p, q, h, r, e, s, t, u, v, w, i, j, f int32
	var k, l, x, y, z, A, g, B, C, D, E, d, F, G, n int32
	_ = F
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l2 == c {
		goto d
	}
	e = Fn14296(m, 23331388)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	t = Fn15194(m, l0, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		d = c
		goto b
	}
	v = Fn14304(m, e, 115, 0, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		d = c
		goto b
	}
	if l1 != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = E
c:
	d = 1
b:
	F = Fn14297(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	n = d
f:
	m.G0 = b + 16
	return n
d:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8988370, 128, 8997004)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 59, 786690, h, h)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		n = c
		goto f
	}
a:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+12))
		B = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(l1))) = B
		C = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = C
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(j) < uint32(k) {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j - k
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + A
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	base.MemoryCopy(m, i, x, l)
	goto h
}
func Fn15258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, k, b, l, n, o, g, p, q, h, d, f, i, r, s, t int32
	var u, v, j, w, x, y, z, c int32
	e = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	if l2 == e {
		goto c
	}
	l = Fn14316(m, l0, l3, 128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		c = e
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l2-1 != 0 {
		goto d
	}
	g = 9357320
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = Fn14335(m, l0, 8558377, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		c = e
		goto b
	}
	if l2 == 1 {
		goto c
	}
	h = 1
	d = 0
f:
	f = d + 1
	if f&15 == 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+(l1+h)))))
	if d == l2-2 {
		goto i
	}
	j = 9159778
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = Fn14335(m, l0, 8558377, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if 0 < w {
		goto k
	}
	c = 0
b:
	m.G0 = b + 32
	return c
c:
	y = Fn14309(m, l0, 9356698, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = base.B2i32(0 < y)
		goto b
	}
a:
	return 0
d:
	g = 9159778
	goto e
g:
	i = 0
	r = Fn14312(m, l0, 9356698)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		c = i
		goto b
	}
	t = Fn14316(m, l0, l3, 128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = i
		goto b
	}
	goto h
i:
	j = 9357320
	goto j
k:
	if l2-h == f {
		goto c
	}
	d = f
	goto f
}
func Fn15523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, B, b, o, i, c, d, C, j, D, E, F, p, G, q, H int32
	var r, I, s, J, t, u, v, e, f, w, x, y, g, k, l, K int32
	var z, L, n int32
	var N, O, A, P, Q int64
	_ = L
	h = 0
	B = m.G0
	b = B - 320
	m.G0 = b
	o = b + 144
	i = 100
	base.MemoryFill(m, o, h, i)
	base.MemoryFill(m, b+32, h, i)
	c = b + 256
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445334
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 100
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(d))) = 8445317
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = C
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = O
	j = b + 12
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	A = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(j))) = A
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = D
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = Q
	E = Fn15537(m, l0, l1, b+256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto c
	}
	if E == 0 {
		n = h
		goto a
	}
	p = b + 276
	if p == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = base.B2i32(G != -1)
e:
	if q != 0 {
		goto f
	}
	r = b + 256
	if r == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+16))
	s = base.B2i32(I != -1)
h:
	if s == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+272))
	t = b + 144
	u = 1
	v = J
j:
	if uint32(v) < 2 {
		goto k
	}
	e = t
l:
	if 2 <= uint32(l3) {
		goto m
	}
	if l3 == 0 {
		z = e
		goto n
	}
	k = l2
	l = e
b:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(K)
	z = l
n:
	L = Fn28022(m, z)
	a = m.M
	n = u
a:
	m.G0 = b + 320
	return n
c:
	return 0
d:
	q = 0
	goto e
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+292))
	t = b + 32
	u = 2
	v = H
	goto j
g:
	s = 0
	goto h
i:
	n = -2
	goto a
k:
	e = 9101669
	goto l
m:
	f = 0
o:
	w = l2 + f
	x = e + f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y == 0 {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(y)
	g = f + 1
	if l3-1 != g {
		f = g
		goto o
	}
	k = l2 + g
	l = e + g
	goto b
p:
	k = w
	l = x
	goto b
}
func Fn15707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, p, q, i, r, j, e, s, t, u, k, v, b, f, c, d int32
	var w, x, y, z, A, B, C, l, D, E, F, n, g, G, h int32
	if l0 != 0 {
		goto f
	}
g:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8981214, 314, 8996008)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 150, i, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -2
h:
	if l1 == 0 {
		h = -1
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		b = j
		f = 0
		goto c
	}
	e = Fn15661(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if e != 0 {
		b = e
		f = e
		goto c
	}
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8981214, 325, 8996008)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 524294, k, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return -1
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o&8 != 0 {
		goto h
	}
	goto g
a:
	return 0
b:
	return h
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn15533(m, c, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	x = Fn15539(m, c, d, l2, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto d
	}
	if b == 0 {
		goto e
	}
	if c == 0 {
		goto e
	}
	z = Fn15657(m, b, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto i
	}
e:
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8988284, 65, 8405967)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 6, 786691, l, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	Fn15534(m, c, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
j:
	if n != 0 {
		goto k
	}
	g = 0
	if f == g {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	Fn15665(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = g
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	Fn15514(m, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	n = d
	goto j
k:
	return 1
}
func Fn15749(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, aK, r, aL, T, U, aM, V, c, s, aN, t, aO, W, X int32
	var aP, Y, d, u, aQ, v, aR, Z, aa, aS, ab, e, w, aT, x, aU int32
	var ac, ad, aV, ae, f, y, aW, z, aX, af, ag, aY, ah, g, A, aZ int32
	var B, a0, ai, aj, a1, ak, h, C, a2, D, a3, al, am, a4, an, i int32
	var E, a5, F, a6, ao, ap, a7, aq, j, G, a8, H, a9, ar, as, ba int32
	var at, k, I, bb, J, bc, au, av, bd, aw, l, K, be, L, bf, ax int32
	var ay, bg, az, n, N, bh, O, bi, aA, aB, bj, aC, o, P, bk, Q int32
	var bl, aD, aE, bm, aF, p, R, bn, S, bo, aG, aH, bp, aI, aJ int32
	b = 9163866
	q = l0
a:
	aK = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	r = Fn15868(m, aK)
	a = m.M
	aL = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	T = Fn15868(m, aL)
	a = m.M
	if r != T {
		V = T
		goto b
	}
	U = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aM != 0 {
		b = b + U
		q = q + U
		goto a
	}
	V = r
b:
	if r-V == 0 {
		goto c
	}
	c = 9192416
	s = l0
d:
	aN = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	t = Fn15868(m, aN)
	a = m.M
	aO = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	W = Fn15868(m, aO)
	a = m.M
	if t != W {
		Y = W
		goto e
	}
	X = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aP != 0 {
		c = c + X
		s = s + X
		goto d
	}
	Y = t
e:
	if t-Y == 0 {
		goto f
	}
	d = 9168193
	u = l0
g:
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	v = Fn15868(m, aQ)
	a = m.M
	aR = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	Z = Fn15868(m, aR)
	a = m.M
	if v != Z {
		ab = Z
		goto h
	}
	aa = 1
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aS != 0 {
		d = d + aa
		u = u + aa
		goto g
	}
	ab = v
h:
	if v-ab == 0 {
		goto i
	}
	e = 9182591
	w = l0
j:
	aT = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	x = Fn15868(m, aT)
	a = m.M
	aU = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	ac = Fn15868(m, aU)
	a = m.M
	if x != ac {
		ae = ac
		goto k
	}
	ad = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aV != 0 {
		e = e + ad
		w = w + ad
		goto j
	}
	ae = x
k:
	if x-ae == 0 {
		goto l
	}
	f = 9192192
	y = l0
m:
	aW = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	z = Fn15868(m, aW)
	a = m.M
	aX = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	af = Fn15868(m, aX)
	a = m.M
	if z != af {
		ah = af
		goto n
	}
	ag = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aY != 0 {
		f = f + ag
		y = y + ag
		goto m
	}
	ah = z
n:
	if z-ah == 0 {
		goto o
	}
	g = 9173840
	A = l0
p:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	B = Fn15868(m, aZ)
	a = m.M
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	ai = Fn15868(m, a0)
	a = m.M
	if B != ai {
		ak = ai
		goto q
	}
	aj = 1
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if a1 != 0 {
		g = g + aj
		A = A + aj
		goto p
	}
	ak = B
q:
	if B-ak == 0 {
		goto r
	}
	h = 9163876
	C = l0
s:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	D = Fn15868(m, a2)
	a = m.M
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	al = Fn15868(m, a3)
	a = m.M
	if D != al {
		an = al
		goto t
	}
	am = 1
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if a4 != 0 {
		h = h + am
		C = C + am
		goto s
	}
	an = D
t:
	if D-an == 0 {
		goto u
	}
	i = 9192426
	E = l0
v:
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	F = Fn15868(m, a5)
	a = m.M
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	ao = Fn15868(m, a6)
	a = m.M
	if F != ao {
		aq = ao
		goto w
	}
	ap = 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a7 != 0 {
		i = i + ap
		E = E + ap
		goto v
	}
	aq = F
w:
	if F-aq == 0 {
		goto x
	}
	j = 9168203
	G = l0
y:
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	H = Fn15868(m, a8)
	a = m.M
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	ar = Fn15868(m, a9)
	a = m.M
	if H != ar {
		at = ar
		goto z
	}
	as = 1
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ba != 0 {
		j = j + as
		G = G + as
		goto y
	}
	at = H
z:
	if H-at == 0 {
		goto A
	}
	k = 9182601
	I = l0
B:
	bb = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	J = Fn15868(m, bb)
	a = m.M
	bc = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	au = Fn15868(m, bc)
	a = m.M
	if J != au {
		aw = au
		goto C
	}
	av = 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bd != 0 {
		k = k + av
		I = I + av
		goto B
	}
	aw = J
C:
	if J-aw == 0 {
		goto D
	}
	l = 9192202
	K = l0
E:
	be = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	L = Fn15868(m, be)
	a = m.M
	bf = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	ax = Fn15868(m, bf)
	a = m.M
	if L != ax {
		az = ax
		goto F
	}
	ay = 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bg != 0 {
		l = l + ay
		K = K + ay
		goto E
	}
	az = L
F:
	if L-az == 0 {
		goto G
	}
	n = 9209130
	N = l0
H:
	bh = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	O = Fn15868(m, bh)
	a = m.M
	bi = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aA = Fn15868(m, bi)
	a = m.M
	if O != aA {
		aC = aA
		goto I
	}
	aB = 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bj != 0 {
		n = n + aB
		N = N + aB
		goto H
	}
	aC = O
I:
	if O-aC == 0 {
		goto J
	}
	o = 9182908
	P = l0
K:
	bk = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	Q = Fn15868(m, bk)
	a = m.M
	bl = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	aD = Fn15868(m, bl)
	a = m.M
	if Q != aD {
		aF = aD
		goto L
	}
	aE = 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bm != 0 {
		o = o + aE
		P = P + aE
		goto K
	}
	aF = Q
L:
	if Q-aF == 0 {
		goto M
	}
	p = 9169144
	R = l0
N:
	bn = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	S = Fn15868(m, bn)
	a = m.M
	bo = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	aG = Fn15868(m, bo)
	a = m.M
	if S != aG {
		aI = aG
		goto O
	}
	aH = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bp != 0 {
		p = p + aH
		R = R + aH
		goto N
	}
	aI = S
O:
	if S-aI != 0 {
		goto P
	}
	aJ = 23447724
Q:
	return aJ
c:
	return 23447360
f:
	return 23447388
i:
	return 23447416
l:
	return 23447444
o:
	return 23447472
r:
	return 23447500
u:
	return 23447528
x:
	return 23447556
A:
	return 23447584
D:
	return 23447612
G:
	return 23447640
J:
	return 23447668
M:
	return 23447696
P:
	aJ = 0
	goto Q
}
func Fn15795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var e, o, b, f, g, d, c, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, h, C, i, D, E, F, G, j, H, I, k, J int32
	var K, l, L, N, O, P, n int32
	e = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	f = Fn28022(m, l5)
	a = m.M
	g = Fn28022(m, l8)
	a = m.M
	d = f + (l7 + l10) + g + 7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	c = Fn15905(m, d, 8982889, 316)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	q = Fn15941(m, b, c, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	s = Fn15951(m, b, 23447809, 7)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = Fn15951(m, b, l5, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = Fn15951(m, b, l6, l7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn15951(m, b, l8, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = Fn15951(m, b, l9, l10)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto b
	}
	h = b + 28
	if h == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	i = 1
e:
	if i == 0 {
		goto b
	}
	D = Fn15947(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto f
	}
b:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8982889, 329, 8493195)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 106, j, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = e
g:
	Fn15955(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15911(m, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15908(m, c, 8982889, 338)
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
	I = *(*int32)(unsafe.Add(a, uint32(b)+28))
	k = 0
	J = Fn15794(m, l0, l1, l2, 1, l3, l4, c, I, k, k)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = J
	goto g
d:
	i = 0
	goto e
}
func Fn15980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, n, e, o, p, q, r, s, b, f, d, g, t, h, i int32
	var u, v, j, w, x, y, k, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch p - 1 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8978721, 244, 8457009)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 15, 124, k, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8978721, 237, 8457009)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 15, 786690, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(b) < uint32(l2) {
		goto f
	}
	if l2 == b {
		goto b
	}
	d = l2 + c
	g = b - l2
g:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if t == 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15027(m, 8978721, 156, 8608522)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 15, 126, j, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	return 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = Fn15984(m, l1, l2, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return r
f:
	f = l2 - b
	if f != 0 {
		goto i
	}
j:
	if b != 0 {
		goto k
	}
l:
	return 1
i:
	base.MemoryFill(m, l1+b, int32(0), f)
	goto j
k:
	base.MemoryCopy(m, l1, c, b)
	goto l
b:
	if l2 != 0 {
		goto m
	}
n:
	return 1
h:
	h = 1
	i = g - h
	if i != 0 {
		d = d + h
		g = i
		goto g
	}
	goto b
m:
	base.MemoryCopy(m, l1, c, l2)
	goto n
}
func Fn16123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, p, q, b, r, s, t, u, v, c, w, i, x, l, d int32
	var j, e, y, z, A, f, B, C, D, E, F, G, n, H, I, J int32
	var k, g int32
	h = 0
	o = Fn16111(m, 25701632, 10215)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		g = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[150]))
	if q == 0 {
		g = h
		goto b
	}
	b = Fn15905(m, 16, 8978908, 200)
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
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[152]))
	c = Fn15803(m, v, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	n = 0
	H = *(*int32)(unsafe.Add(a, _consts[152]))
	I = *(*int32)(unsafe.Add(a, uint32(H)+56))
	if I == n {
		goto h
	}
	Fn15908(m, b, 8978908, 232)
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
	Fn15908(m, b, 8978908, 210)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
g:
	i = *(*int32)(unsafe.Add(a, _consts[153]))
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
	j = *(*int32)(unsafe.Add(a, _consts[153]))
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
	Fn15908(m, c, 8978908, 228)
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
func Fn16302(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn16095(m, l, 10319, b+8)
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
	Fn16095(m, q, 10319, b+8)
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
	Fn16095(m, u, 10319, b+8)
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
	Fn16095(m, y, 10319, b+8)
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
func Fn16391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, b, h, l, i, n, o, d, p, e, q, r, s, f, t int32
	var u, v, w, x, y, z, A, B, C, D, E, F, j, G, H, I int32
	var J, K, c int32
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if l&61440 != 4096 {
		d = 5
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if i == 0 {
		d = -1
		goto c
	}
	n = Fn14159(m, i, 23546596, b+8)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	d = 16
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = Fn16416(m, p, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e <= 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn16134(m, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = Fn14171(m, l0, y, d, A, B, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8983749, 164, 8855732)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 4, 524301, j, j)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14151(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, J, e, 8983749, 166)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
b:
	m.G0 = b + 16
	return c
d:
	c = 0
	goto b
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8983749, 157, 8855732)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 4, 524301, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14151(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = f
	goto b
f:
	c = 1
	goto b
}
func Fn16815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, x, o, p, y, z, q, A, B, C, c, r, b, D, s, t int32
	var f, E, F, G, H, g, h, I, u, e, J, d, K, L, N, i int32
	var j, k, l, O, P, v, Q, R, S, w int32
	if l0 != 0 {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8981350, 431, 8713758)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 34, 125, q, q)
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
	b = Fn17020(m, c, 48, r)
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
	F = Fn16528(m, E)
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
	H = Fn16529(m, G, b)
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
	e = Fn14149(m, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if e == 0 {
		goto n
	}
	d = Fn14198(m, 23553016)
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
	L = Fn16524(m, l1, d)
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
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8981350, l, 8713758)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	v = 0
	Fn15028(m, 34, k, v, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn16622(m, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn14151(m, j)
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
func Fn16954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, D, o, p, d, q, k, f, E, F, G, g, r, H, s int32
	var t, I, u, l, J, v, w, e, x, n, h, K, L, N, i, y int32
	var O, z, A, P, B, C, Q, R, S, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+200))
	if c == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j == 0 {
		goto f
	}
	if j == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	o = D
i:
	if o <= 0 {
		goto f
	}
	p = 0
	d = p
j:
	q = 2
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = 0
	if k == f {
		g = f
		goto b
	}
	if d < 0 {
		g = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E <= d {
		g = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F+d<<2)))
	g = G
b:
	r = Fn16144(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if r == l0 {
		b = q
		goto a
	}
	if base.B2i32(l2&16 == p)|base.B2i32(r != 910) == 0 {
		b = q
		goto a
	}
	s = d + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	u = I
l:
	if s < u {
		d = s
		goto j
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == 0 {
		goto e
	}
	if l == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	v = J
n:
	if v <= 0 {
		goto o
	}
	w = 0
	e = w
p:
	x = 1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 0
	if n == h {
		i = h
		goto d
	}
	if e < 0 {
		i = h
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if K <= e {
		i = h
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L+e<<2)))
	i = N
d:
	y = Fn16144(m, i)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto c
	}
	if y == l0 {
		b = x
		goto a
	}
	if base.B2i32(l2&16 == w)|base.B2i32(y != 910) == 0 {
		b = x
		goto a
	}
	z = e + 1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	B = P
r:
	if z < B {
		e = z
		goto p
	}
	return 2
a:
	return b
e:
	C = 3
	if l2&8 == 0 {
		b = C
		goto a
	}
	Q = Fn16787(m, l1, -1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	if Q != 1 {
		b = C
		goto a
	}
	if l2&4 == 0 {
		goto s
	}
g:
	b = 3
	goto a
h:
	o = -1
	goto i
c:
	return 0
k:
	u = -1
	goto l
m:
	v = -1
	goto n
o:
	return 2
q:
	B = -1
	goto r
s:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+133)))
	if S&32 != 0 {
		b = 1
		goto a
	}
	goto g
	goto g
}
func Fn17644(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn28015(m, 8774738, h)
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
	u = Fn15979(m, g, c+12)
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
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8965523, 75, 8612604)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn15028(m, 57, 252, 8909657, c)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8975947, 192, 8529472)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 103, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = j
	goto b
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8975947, 192, 8529472)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 218, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = k
	goto b
}
func Fn17655(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn28015(m, 8774738, h)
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
	u = Fn15979(m, g, c+12)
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
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8965523, 75, 8612604)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Fn15028(m, 57, 252, 8909657, c)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8975947, 193, 8530066)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 103, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	b = j
	goto b
h:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8975947, 193, 8530066)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 218, k, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = k
	goto b
}
func Fn18125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, q, b, g, r, h, s, t, c, d, u, e, l, v, w, f int32
	var n, x, o, y, i, z, A, B, C, j int32
	var D, E, F, G, H, I, p, J, K int64
	k = 0
	q = m.G0
	b = q - 144
	m.G0 = b
	g = Fn15501(m, l5, 9101728, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		j = k
		goto b
	}
	h = Fn15497(m, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15503(m, g)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8473252
	d = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8512598
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	D = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = E
	e = b + 12
	l = 9203405
	v = Fn28022(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8445663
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
	x = Fn28022(m, l6)
	a = m.M
	o = x
c:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8549627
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
	A = Fn15499(m, h, l0, 20, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15498(m, h)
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
func Fn18182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, p, e, f, h, b, q, r, s, i, t, u, j, v, w, c int32
	var x, y, z, k, A, l, B, C, D, n, E, F, g, d, G int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto e
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == e {
		g = e
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if h == 0 {
		goto d
	}
	b = Fn16134(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		g = e
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if r&1 == 0 {
		goto d
	}
	if b == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = s
g:
	if i == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 6
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
i:
	g = 1
c:
	d = g
b:
	G = m.G0
	m.G0 = G + 32
	return d
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = Fn14150(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	l = Fn14800(m, l0, c+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l <= 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = c
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	goto i
a:
	return 0
f:
	i = 0
	goto g
h:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8974017, 713, 8531526)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 57, 209, j, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14113(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	goto b
j:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8974017, 672, 8530830)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524301, k, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
	goto b
k:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8974017, 678, 8530830)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 524301, n, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14151(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn18576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 8774738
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
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8984476, 117, 8778953)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 57, 106, p, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto c
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = Fn15499(m, C, l1, i, 0)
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
func Fn18766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, o, b, p, i, c, q, r, s, t, u, v, w, x, y, d int32
	var z, j, k, A, e, B, C, D, E, F, l, G, H, f, g, I int32
	var J, n int32
	h = 0
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if p != 0 {
		goto c
	}
	i = 9160650
d:
	c = Fn15790(m, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(l3) < uint32(r) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn15797(m, 9101737, w, x, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	k = 8
	A = j<<(uint(k)%32) | int32(uint32(j)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(A)
	e = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	C = Fn15795(m, d, b+16, B, e, e, 23686748, b+14, 2, 8720731, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		f = d
		g = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = 0
	G = Fn15796(m, d, l1, E, b+16, F, 23686748, b+14, 2, 8720709, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = d
	g = base.B2i32(G != 0)
b:
	Fn15911(m, b+16, 64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15498(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	n = g
g:
	m.G0 = b + 80
	return n
c:
	i = 9163828
	goto d
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8981544, 342, 8788579)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn15028(m, 57, 230, 8427698, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	g = h
	goto b
f:
	n = h
	goto g
}
func Fn18950(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn28015(m, 8426841, h)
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
	k = Fn15905(m, y, 8977227, 429)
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
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	Fn15027(m, 8965821, 310, 8614873)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	Fn15028(m, 57, 252, 8909657, e)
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
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	Fn15027(m, 8977227, 426, 8644841)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	j = 0
	Fn15028(m, 57, 524550, j, j)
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
func Fn19041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var j, t, b, h, k, u, v, l, n, d, o, p, q, w, g, x int32
	var y, z, e, f, r, A, s, B, C, D, i, E int32
	var c, F, G int64
	j = 0
	t = m.G0
	b = t - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	k = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if k == l4 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = l7
	n = (1 - k) * l6
	d = v
	o = h
	p = l3 + 20
d:
	q = 0
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	g = Fn15710(m, l0, w, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		i = q
		goto b
	}
	y = Fn15706(m, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y <= 0 {
		i = q
		goto b
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l5 + n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = l2
	if d != 0 {
		goto e
	}
f:
	C = Fn15707(m, g, p, 5, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = base.B2i32(0 < C)
b:
	Fn15712(m, g)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	m.G0 = b + 96
	return i
c:
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	l = l6
	n = l4 * l7
	d = j
	o = u
	p = l3 + 16
	goto d
a:
	return 0
e:
	f = b + 12
	r = 0
	if d == r {
		s = r
		goto g
	}
	A = Fn28022(m, d)
	a = m.M
	s = A
g:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8624902
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	F = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = G
	goto f
}
func Fn19173(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = Fn15981(m, b, w)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8965246, l, 8614167)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	Fn15028(m, 57, 252, 8909657, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
	goto b
i:
	s = Fn28015(m, 8775263, f+1)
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
	r = Fn28015(m, 8773922, f+1)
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
	A = Fn15177(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = Fn15976(m, c, A)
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
func Fn19244(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn15030(m)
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
	D = Fn15031(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn17141(m, b, F, G, g)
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
	R = Fn19213(m, l0, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = R
d:
	return k
g:
	y = Fn15033(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
l:
	Fn15079(m, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn15033(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn17142(m, b, o)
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
	n = 8472407
n:
	o = Fn15101(m, g, B, n)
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
	O = Fn19214(m, j)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		k = p
		goto d
	}
	d = Fn15178(m, j)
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
func Fn19287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
func Fn19435(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn19447(m, l0, b+8)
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
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8967561, p, 8612876)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn15028(m, 57, 252, 8909657, b)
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
	w = Fn28015(m, 8872937, e+1)
	a = m.M
	if w == 0 {
		goto k
	}
	goto f
h:
	v = Fn28015(m, 8755867, e+1)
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
func Fn19956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, e, f, i, c, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, g, z, A, B, C, d int32
	_, _, _, _ = n, q, x, B
	h = m.G0
	b = h - 192
	m.G0 = b
	if l2 != 0 {
		goto e
	}
	e = 420
f:
	f = 20480
b:
	i = *(*int32)(unsafe.Add(a, _consts[154]))
	c = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if c < 0 {
		goto g
	}
	if 2 < uint32(c) {
		goto h
	}
	if base.B2i32(l1&f != f) == 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Fn19918(m, 28, 8956074, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[154]))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, 8710500, 67108864, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 <= u {
		goto b
	}
	d = -1
c:
	m.G0 = b + 192
	return d
e:
	e = l2
	goto f
h:
	if l2 != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	g = *(*int32)(unsafe.Add(a, _consts[156]))
	z = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 1, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z | 1
	B = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, 2, b)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		d = c
		goto c
	}
a:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, _consts[131]))
	if k == 27 {
		goto b
	}
	d = c
	goto c
i:
	l = *(*int32)(unsafe.Add(a, _consts[157]))
	n = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto j
k:
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, c, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn20001(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, b, e, c, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z int32
	_, _ = t, v
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 281474976710656
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	z = m.G0
	m.G0 = z + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = d
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(h) <= uint32(b) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(i) <= uint32(b) {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if uint32(b) < uint32(k) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
a:
	if e != 0 {
		b = e
		goto h
	}
	goto g
c:
	p = *(*int32)(unsafe.Add(a, _consts[159]))
	if p != 0 {
		goto j
	}
k:
	x = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if n == 0 {
		goto c
	}
	Fn19923(m, c, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	goto a
b:
	return
j:
	q = *(*int32)(unsafe.Add(a, _consts[161]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = 25704416
	u = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = u - r
	v = 25704452
	w = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = w - 1
	goto k
}
func Fn20193(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, b, n, e, o, p, f, q, c, d, r int32
	var s, t, u, v, w, x, y, z, A, B, C int32
	_, _, _ = k, v, x
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn19958(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn20194(m, l0, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if n != 0 {
		goto d
	}
	if b == 0 {
		goto b
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	f = p - 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if f != 0 {
		goto b
	}
	Fn20195(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = c
g:
	if c != 0 {
		goto h
	}
i:
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	if r != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	Fn20196(m, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G0
	m.G0 = C + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	o = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = c
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	goto i
j:
	s = *(*int32)(unsafe.Add(a, _consts[161]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25704416
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = w - t
	x = 25704452
	y = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = y - 1
	goto k
}
func Fn20196(m *base.Module, l0 int32) {
	a := m.M
	var n, b, f, o, p, q, g, d, h, i, j, k, r, s, t, l int32
	var u, e, v, w, x, y, z, A, B, C, D, E int32
	var c int64
	_, _ = z, B
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 0 <= f {
		goto b
	}
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
b:
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = -1
	goto c
a:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, _consts[131]))
	h = *(*int32)(unsafe.Add(a, _consts[165]))
	if h == 0 {
		goto h
	}
	j = h
i:
	if uint32(d) <= 76 {
		goto j
	}
	k = 0
k:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[166]))))
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = Fn27883(m, r+24459168, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = t
	if g != 0 {
		goto l
	}
	l = 9357320
m:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8799028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 42509
	Fn19918(m, 4106, 8579304, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
h:
	i = 25711880
	*(*int32)(unsafe.Add(a, _consts[165])) = i
	j = i
	goto i
j:
	k = d
	goto k
l:
	l = g
	goto m
d:
	v = *(*int32)(unsafe.Add(a, _consts[159]))
	if v != 0 {
		goto n
	}
o:
	D = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[D].(func(*base.Module, int32))(m, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
n:
	w = *(*int32)(unsafe.Add(a, _consts[161]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25704416
	A = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = A - x
	B = 25704452
	C = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = C - 1
	goto o
}
func Fn20304(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, c int32
	var B int64
	_, _ = v, x
	if l1 != 0 {
		goto c
	}
	g = Fn19943(m, l0, l2)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	return g
b:
	b = Fn19944(m, l0, l1, l2)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	c = b
e:
	return c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(d) <= uint32(l1) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(e) <= uint32(l1) {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(f) {
		goto b
	}
	B = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint64(B) < uint64(l2) {
		goto b
	}
	return l1
f:
	if 129 <= uint64(l2) {
		goto b
	}
	return l1
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(j) <= uint32(l1) {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(k) <= uint32(l1) {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if !(uint32(l1) < uint32(n)) {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		*(*int32)(unsafe.Add(a, uint32(l1))) = o
		*(*int32)(unsafe.Add(a, uint32(l0)+336)) = l1
		return 0
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if p != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, _consts[159]))
	if r != 0 {
		goto j
	}
k:
	z = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[z].(func(*base.Module, int32))(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = 0
	goto e
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = l1
	return 0
i:
	Fn19923(m, l0, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return 0
j:
	s = *(*int32)(unsafe.Add(a, _consts[161]))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = 25704416
	w = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = w - t
	x = 25704452
	y = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = y - 1
	goto k
}
func Fn20487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, n, e, o, b, p, q, r, g, s, h, d, t, i, j, f int32
	var u, k, v, w, x, y, z int32
	var c int64
	l = l1
	n = m.G0
	e = n - 16
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19943(m, o, 52)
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
	Fn19924(m, y, l3)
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
	Fn19984(m, l0, 9244169, e)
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
	Fn19924(m, w, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn20544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, f, k, l, n, o, c, g, d, i, p, q, r, s, j int32
	var e, t, u, v, w int32
	h = l1
	b = l6
	f = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k <= f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = o + f*20
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(g)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(g)
	d = f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if p != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if d < 0 {
		goto f
	}
	j = d
g:
	e = r + j*20
	if b < 0 {
		goto h
	}
i:
	Fn20118(m, l0, e, l5, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	return d
c:
	l = Fn20127(m, l0, h, l2, l3, l4)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = l
		goto d
	}
b:
	return 0
a:
	return d
e:
	if b == -12 {
		goto a
	}
	Fn20131(m, i, b, l5)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	return d
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	j = s - 1
	goto g
j:
	if b == -3 {
		goto k
	}
	if l5 == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l5
	if b != -12 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = w + 1
	goto a
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if t == 0 {
		goto j
	}
	goto i
k:
	v = 253
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l5
	return d
}
func Fn20558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, n, g, c, o, p, q, r, d, h, b, s, i, j, t, u int32
	var v, w, x, y, z, A, k, B, C, e int32
	var l int64
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if o <= g {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l&-69 | 64
	Fn20583(m, l0, l1, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if r != 0 {
		e = f
		goto b
	}
	d = l1
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if h != 0 {
		d = h
		goto e
	}
	b = Fn19943(m, c, 80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		e = f
		goto b
	}
	i = b + 4
	j = 0
	base.MemoryFill(m, i, j, int32(76))
	t = 200
	*(*uint16)(unsafe.Add(a, uint32(b)+38)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	Fn20743(m, l0, u, b+34, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn20744(m, l0, b, d, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(x)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if y != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = C - 1
	e = b
b:
	return e
d:
	Fn19984(m, l0, 8630311, 0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		return 0
	}
a:
	return 0
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if z == 0 {
		goto g
	}
c:
	Fn19920(m, c, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = A - 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	if k != 0 {
		e = 0
		goto b
	}
	goto c
	goto c
}
func Fn20644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, h, e, i, j, k, f, c, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, g, F int32
	_, _ = x, z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn20625(m, l0, l1)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if i != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+104))
	E = *(*int32)(unsafe.Add(a, uint32(d)+108))
	g = D + E*20
	*(*int32)(unsafe.Add(a, uint32(g-4))) = b
	F = 247
	*(*uint8)(unsafe.Add(a, uint32(g-19))) = uint8(F)
b:
	return
a:
	return
c:
	j = *(*int32)(unsafe.Add(a, uint32(e)+528))
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	f = k - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if uint32(l) <= uint32(b) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+348))
	if uint32(n) <= uint32(b) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+352))
	if !(uint32(b) < uint32(p)) {
		q = *(*int32)(unsafe.Add(a, uint32(c)+336))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+336)) = b
		return
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[159]))
	if t != 0 {
		goto g
	}
h:
	B = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = b
	return
f:
	Fn19923(m, c, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return
g:
	u = *(*int32)(unsafe.Add(a, _consts[161]))
	v = m.T0[u].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = 25704416
	y = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = y - v
	z = 25704452
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = A - 1
	goto h
}
func Fn20711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var F, G, H, q, I, J, K, r, L, d, N, O, i, b, P, g int32
	var Q, s, j, t, k, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, u, ah, l, ai, aj, f, c, ak, h, al, v int32
	var n, w, o, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, x, aC, p, aD, aE, e, y, z, A, B, C, aF, aG int32
	var aH, D, E, aI, aJ int32
	_ = aG
	F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if F != 0 {
		goto g
	}
	if l8 != 0 {
		goto r
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if J&2 != 0 {
		d = l1
		goto a
	}
	if l2 != 0 {
		goto s
	}
t:
	r = Fn20153(m, l0, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	if r != 0 {
		i = r
		goto h
	}
	d = l2
a:
	N = Fn20153(m, l0, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	i = N
h:
	b = l2
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	g = P
u:
	switch g - 139 {
	case 0:
		goto v
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto e
	case 29:
		goto w
	case 31:
		goto x
	case 33:
		goto y
	case 38:
		goto i
	case 39:
		goto z
	default:
	}
	if g == 36 {
		goto A
	}
e:
	af = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if af&1056 != 0 {
		goto B
	}
	if g == 176 {
		goto C
	}
D:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	l = ah
j:
	f = base.I32_extend8_s(l)
k:
	c = l1
d:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = ak
E:
	switch h - 139 {
	case 0:
		goto F
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto f
	case 29:
		goto G
	case 31:
		goto H
	case 33:
		goto I
	case 38:
		goto l
	case 39:
		goto J
	default:
	}
	if h == 36 {
		goto K
	}
f:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+5)))
	if aA&1056 != 0 {
		goto L
	}
	if h == 176 {
		goto M
	}
N:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	p = aC
m:
	e = base.I32_extend8_s(p)
n:
	if f < 65 {
		goto o
	}
	if e < 65 {
		goto o
	}
	y = 67
	if 66 < uint32(e) {
		goto O
	}
	z = 65
P:
	if 66 < uint32(f) {
		goto Q
	}
	A = z
R:
	C = A
S:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = Fn20544(m, aF, l3, l5, l6, l4, i, -2)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	E = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if E <= 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)+104))
	aJ = (C | l7) & 255
	*(*uint16)(unsafe.Add(a, uint32(aI+E*20-18))) = uint16(aJ)
g:
	return
r:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if G&2 != 0 {
		d = l2
		goto a
	}
	if l1 != 0 {
		goto T
	}
U:
	q = Fn20153(m, l0, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if q == 0 {
		d = l1
		goto a
	}
	i = q
	goto h
T:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if H&2 != 0 {
		d = l1
		goto a
	}
	goto U
b:
	return
s:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	if K&2 != 0 {
		d = l2
		goto a
	}
	goto t
A:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = Fn20481(m, ai, 0)
	a = m.M
	f = base.I32_extend8_s(aj)
	goto k
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	b = ae
	goto c
y:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ac != 88 {
		goto e
	}
	goto i
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aa = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	ab = *(*int32)(unsafe.Add(a, uint32(Z+aa<<4+8)))
	b = ab
	goto c
v:
	U = *(*int32)(unsafe.Add(a, uint32(b)+20))
	V = *(*int32)(unsafe.Add(a, uint32(U)+20))
	W = *(*int32)(unsafe.Add(a, uint32(V+8)))
	b = W
	goto c
p:
	t = 68
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if k < 0 {
		l = t
		goto j
	}
	R = int32(*(*int16)(unsafe.Add(a, uint32(j)+34)))
	if R <= k {
		l = t
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+k*12)+5)))
	f = base.I32_extend8_s(T)
	goto k
x:
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if s == 0 {
		goto e
	}
	j = s
	goto p
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	j = Q
	goto p
B:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = ag
	goto c
C:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if u != 176 {
		g = u
		goto u
	}
	goto D
K:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = Fn20481(m, aD, 0)
	a = m.M
	e = base.I32_extend8_s(aE)
	goto n
l:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay+8)))
	c = az
	goto d
I:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ax != 88 {
		goto f
	}
	goto l
J:
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = *(*int32)(unsafe.Add(a, uint32(as)+20))
	au = *(*int32)(unsafe.Add(a, uint32(at)+20))
	av = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	aw = *(*int32)(unsafe.Add(a, uint32(au+av<<4+8)))
	c = aw
	goto d
F:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+8)))
	c = ar
	goto d
q:
	w = 68
	o = int32(*(*int16)(unsafe.Add(a, uint32(c)+32)))
	if o < 0 {
		p = w
		goto m
	}
	am = int32(*(*int16)(unsafe.Add(a, uint32(n)+34)))
	if am <= o {
		p = w
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+o*12)+5)))
	e = base.I32_extend8_s(ao)
	goto n
H:
	v = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if v == 0 {
		goto f
	}
	n = v
	goto q
G:
	al = *(*int32)(unsafe.Add(a, uint32(c)+44))
	n = al
	goto q
L:
	aB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c = aB
	goto d
M:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if x != 176 {
		h = x
		goto E
	}
	goto N
o:
	if e < 65 {
		goto V
	}
	B = e
W:
	C = B | 64
	goto S
O:
	z = y
	goto P
Q:
	A = y
	goto R
V:
	B = f
	goto W
}
func Fn20847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, l, n, o, p, q, r, s, t, u, v, f, g, h int32
	var w, x, y, z, A, B, C, c, i, d, D, E, F, G, j, H int32
	var I int32
	_ = F
	k = m.G0
	b = k - 32
	m.G0 = b
	e = int32(*(*int16)(unsafe.Add(a, uint32(l2)+32)))
	if 0 <= e {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = Fn20114(m, s, 8890748, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 2579
	g = u
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto e
	}
	c = h
f:
	if l1 == 2 {
		goto g
	}
h:
	F = Fn20544(m, c, 72, f, l1, 0, g, -7)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < j {
		goto i
	}
j:
	m.G0 = b + 32
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o+e*12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	q = Fn20114(m, l, 8562526, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = 1555
		g = q
		goto d
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+80)))
	if y&8 != 0 {
		goto b
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+27)))
	A = z | 128
	*(*uint16)(unsafe.Add(a, uint32(l0)+27)) = uint16(A)
b:
	B = Fn20115(m, l0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto f
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if i != 0 {
		goto k
	}
	d = l0
l:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	E = D | 2
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(E)
	goto h
k:
	d = i
	goto l
i:
	H = *(*int32)(unsafe.Add(a, uint32(c)+104))
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(H+j*20-18))) = uint16(I)
	goto j
}
func Fn20922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, l, o, p, i, q, r, d, s, j, e, t, u, v, w, x int32
	var y, n, f, z, k, g, A, c, h, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if l != 168 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if u != v {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if w&3 != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if x != y {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(n)+280))
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 == z {
		c = f
		h = n + 280
		goto b
	}
	k = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if g == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A != l1 {
		k = g
		goto d
	}
	if b == 0 {
		goto a
	}
	c = g
	h = k + 12
b:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = c
a:
	return 0
c:
	if l != 78 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if o != p {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+124))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != r {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(i)+280))
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == s {
		c = d
		h = i + 280
		goto b
	}
	j = d
e:
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t != l1 {
		j = e
		goto e
	}
	if b == 0 {
		goto a
	}
	c = e
	h = j + 12
	goto b
}
func Fn20953(m *base.Module, l0 int32) {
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
	u = Fn20083(m, l0, 24)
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
	Fn19987(m, c, k)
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
	Fn19987(m, d, r)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
g:
	Fn19987(m, e, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn20983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, i, d, q, j, r, s, t, u, v, k, w, x int32
	var y, l, z, e, A, B, C int32
	var f, c, D, g, E, h int64
	n = m.G0
	b = n - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	o = 91
	*(*uint8)(unsafe.Add(a, uint32(b)+26)) = uint8(o)
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(p)
	if l1 <= 0 {
		h = f
		goto c
	}
	i = l1
	d = l2
	c = f
d:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = q + base.I32_wrap_i64(c)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j-1))))
	if r&223 == 91 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(D) <= uint64(c) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c + 1
	t = 44
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(t)
a:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn20984(m, b, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	k = i - 1
	if k != 0 {
		i = k
		d = d + 4
		c = g
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(g) < uint64(E) {
		h = g
		goto c
	}
	Fn20471(m, b, 93)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
f:
	l = 0
	Fn20469(m, b, l, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 74
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(A)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	C = B | 2048
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(C)
	m.G0 = b + 128
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 93
	*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(h)))) = uint8(y)
	goto f
e:
	Fn20471(m, b, 44)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto a
	}
b:
	return
}
func Fn21098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, d, p, e, q, f, r, s, t, u, v, c, g int32
	var w, x, y, z, A, B, C, D, E, F, h, i, j, k int32
	_, _ = A, C
	l = m.G0
	b = l - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	n = Fn19928(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if i == h {
		goto b
	}
	j = i
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(j))) = k
b:
	m.G0 = b + 112
	return
a:
	return
d:
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+q))) = uint8(f)
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r == f {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if s&4 != 0 {
		goto c
	}
	t = Fn19946(m, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if g != 0 {
		j = g
		k = c
		goto e
	}
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[159]))
	if w != 0 {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = v
	goto f
g:
	x = *(*int32)(unsafe.Add(a, _consts[161]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25704416
	B = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = B - y
	C = 25704452
	D = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = D - 1
	goto h
}
func Fn21148(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn21164(m, L)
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
func Fn21298(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, e, o, f, g, p, q, r, h, s, c, i, t int32
	var u, v, w, x, y, z, A, B, C, D, d, E int32
	var F, j int64
	_, _ = y, A
	b = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < b {
		goto c
	}
	if l1 == 0 {
		d = b
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = n - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e
	if e != 0 {
		d = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = o - 1
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if F == 1 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto f
	}
g:
	q = Fn21315(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = q
h:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto i
	}
j:
	u = *(*int32)(unsafe.Add(a, _consts[159]))
	if u != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, _consts[160]))
	m.T0[C].(func(*base.Module, int32))(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = h
b:
	E = m.G0
	m.G0 = E + 32
	return d
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = -1
	goto e
f:
	g = Fn21298(m, l0, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		h = g
		goto h
	}
	goto g
a:
	return 0
i:
	s = base.I32_rem_u_s(base.I32_wrap_i64(j), int32(97))
	c = l0 + s<<2 + 112
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != i {
		c = i + 28
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = 0
	goto j
k:
	v = *(*int32)(unsafe.Add(a, _consts[161]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 25704416
	z = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, _consts[162])) = z - w
	A = 25704452
	B = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = B - 1
	goto l
}
func Fn21303(m *base.Module, l0 int32, l1 int32) int32 {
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
	t = Fn21296(m, r, A, 0, g)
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
func Fn21512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, g, j, q, b, r, s, h, i, d, t, u, v, w, c, x int32
	var y, z, k, A, B, C, l, D, E, F, G, H, I, n, J, K int32
	var L, e, o, f int32
	p = m.G0
	g = p - 16
	m.G0 = g
	j = 2
	if l1 == 0 {
		f = j
		goto b
	}
	if uint32(l2-20) < 4294967286 {
		f = j
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[167]))
	b = m.T0[q].(func(*base.Module, int32, int32) int32)(m, 1, 128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	Fn21755(m, b, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	h = b + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 16384
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	i = b + 20
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	d = b + 48
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(t)
	Fn22166(m, b+64, 4096)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+50)))
	v = u&252 | 3
	*(*uint8)(unsafe.Add(a, uint32(d)+50)) = uint8(v)
	w = *(*int32)(unsafe.Add(a, _consts[167]))
	c = m.T0[w].(func(*base.Module, int32, int32) int32)(m, 1, 8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	z = y&254 | l3
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(z)
	k = Fn21369(m, g+12, 25520736, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	l = k
f:
	Fn21754(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn21972(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn21972(m, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn21615(m, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	f = l
b:
	m.G0 = g + 16
	return f
a:
	return 0
c:
	f = 27
	goto b
e:
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = n
g:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(K)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != 0 {
		e = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = J
	f = 0
	goto b
d:
	l = 27
	goto f
}
func Fn21665(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, g, c, n, ac, o, p, ad, ba, bb, bc, ae, af, ag, ah int32
	var bd, q, r, ai, s, t, aj, be, bf, bg, ak, al, am, an, bh, u int32
	var j, v, ao, w, x, ap, bi, bj, bk, aq, ar, as, at, bl, y, d int32
	var z, au, A, B, av, bm, bn, bo, aw, ax, ay, az, bp, C, D, aA int32
	var E, F, aB, bq, br, bs, aC, aD, aE, aF, bt, G, e, H, aG, I int32
	var J, aH, bu, bv, bw, aI, aJ, aK, aL, bx, K, L, aM, N, O, aN int32
	var by, bz, bA, aO, aP, aQ, aR, bB, P, k, Q, aS, R, S, aT, bC int32
	var bD, bE, aU, aV, aW, aX, bF, T, f, U, aY, V, W, aZ, bG, bH int32
	var bI, a0, a1, a2, a3, bJ, X, Y, a4, Z, aa, a5, bK, bL, bM, a6 int32
	var a7, a8, a9, bN, ab, b, bO, l int32
	h = 0
	if l0 == h {
		l = h
		goto b
	}
	i = Fn28022(m, l0)
	a = m.M
	if uint32(i) < 4 {
		l = h
		goto b
	}
	g = l0 + i
	c = g - 4
	n = 8771188
	if c == 0 {
		goto o
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ac != 0 {
		goto p
	}
	ah = n
q:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	q = base.B2i32(bd == 0)
c:
	if q != 0 {
		b = 23805024
		goto a
	}
	r = 8746373
	if c == 0 {
		goto r
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != 0 {
		goto s
	}
	an = r
t:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	u = base.B2i32(bh == 0)
d:
	if u != 0 {
		b = 23805032
		goto a
	}
	if i == 4 {
		goto e
	}
	j = g - 5
	v = 8767113
	if j == 0 {
		goto u
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ao != 0 {
		goto v
	}
	at = v
w:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	y = base.B2i32(bl == 0)
f:
	if y == 0 {
		goto e
	}
	b = 23805040
a:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = bO
b:
	return l
o:
	q = base.B2i32(c|n == 0)
	goto c
p:
	o = c + 1
	p = n
	ad = ac
x:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[169]))))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[169]))))
	if ba != bc {
		goto y
	}
	ae = 1
	af = p + ae
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag != 0 {
		o = o + ae
		p = af
		ad = ag
		goto x
	}
	ah = af
	goto q
y:
	q = 0
	goto c
r:
	u = base.B2i32(c|r == 0)
	goto d
s:
	s = c + 1
	t = r
	aj = ai
z:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[169]))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+uint32(_consts[169]))))
	if be != bg {
		goto A
	}
	ak = 1
	al = t + ak
	am = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if am != 0 {
		s = s + ak
		t = al
		aj = am
		goto z
	}
	an = al
	goto t
A:
	u = 0
	goto d
e:
	d = g - 4
	z = 8746773
	if d == 0 {
		goto B
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if au != 0 {
		goto C
	}
	az = z
D:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	C = base.B2i32(bp == 0)
g:
	if C != 0 {
		b = 23805048
		goto a
	}
	D = 8745687
	if d == 0 {
		goto E
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aA != 0 {
		goto F
	}
	aF = D
G:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	G = base.B2i32(bt == 0)
h:
	if G != 0 {
		b = 23805056
		goto a
	}
	e = g - 4
	H = 8433433
	if e == 0 {
		goto H
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aG != 0 {
		goto I
	}
	aL = H
J:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	K = base.B2i32(bx == 0)
i:
	if K != 0 {
		b = 23805064
		goto a
	}
	L = 8693879
	if e == 0 {
		goto K
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aM != 0 {
		goto L
	}
	aR = L
M:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	P = base.B2i32(bB == 0)
j:
	if P != 0 {
		b = 23805072
		goto a
	}
	if i == 4 {
		goto k
	}
	k = g - 5
	Q = 8709581
	if k == 0 {
		goto N
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aS != 0 {
		goto O
	}
	aX = Q
P:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	T = base.B2i32(bF == 0)
l:
	if T == 0 {
		goto k
	}
	b = 23805080
	goto a
u:
	y = base.B2i32(j|v == 0)
	goto f
v:
	w = j + 1
	x = v
	ap = ao
Q:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[169]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+uint32(_consts[169]))))
	if bi != bk {
		goto R
	}
	aq = 1
	ar = x + aq
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if as != 0 {
		w = w + aq
		x = ar
		ap = as
		goto Q
	}
	at = ar
	goto w
R:
	y = 0
	goto f
B:
	C = base.B2i32(d|z == 0)
	goto g
C:
	A = d + 1
	B = z
	av = au
S:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[169]))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[169]))))
	if bm != bo {
		goto T
	}
	aw = 1
	ax = B + aw
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ay != 0 {
		A = A + aw
		B = ax
		av = ay
		goto S
	}
	az = ax
	goto D
T:
	C = 0
	goto g
E:
	G = base.B2i32(d|D == 0)
	goto h
F:
	E = d + 1
	F = D
	aB = aA
U:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[169]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[169]))))
	if bq != bs {
		goto V
	}
	aC = 1
	aD = F + aC
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aE != 0 {
		E = E + aC
		F = aD
		aB = aE
		goto U
	}
	aF = aD
	goto G
V:
	G = 0
	goto h
H:
	K = base.B2i32(e|H == 0)
	goto i
I:
	I = e + 1
	J = H
	aH = aG
W:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[169]))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[169]))))
	if bu != bw {
		goto X
	}
	aI = 1
	aJ = J + aI
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aK != 0 {
		I = I + aI
		J = aJ
		aH = aK
		goto W
	}
	aL = aJ
	goto J
X:
	K = 0
	goto i
K:
	P = base.B2i32(e|L == 0)
	goto j
L:
	N = e + 1
	O = L
	aN = aM
Y:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[169]))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[169]))))
	if by != bA {
		goto Z
	}
	aO = 1
	aP = O + aO
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aQ != 0 {
		N = N + aO
		O = aP
		aN = aQ
		goto Y
	}
	aR = aP
	goto M
Z:
	P = 0
	goto j
k:
	f = g - 4
	U = 8772076
	if f == 0 {
		goto aa
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aY != 0 {
		goto ab
	}
	a3 = U
ac:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	X = base.B2i32(bJ == 0)
m:
	if X != 0 {
		b = 23805088
		goto a
	}
	Y = 8706074
	if f == 0 {
		goto ad
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a4 != 0 {
		goto ae
	}
	a9 = Y
af:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	ab = base.B2i32(bN == 0)
n:
	if ab == 0 {
		l = h
		goto b
	}
	b = 23805096
	goto a
N:
	T = base.B2i32(k|Q == 0)
	goto l
O:
	R = k + 1
	S = Q
	aT = aS
ag:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[169]))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[169]))))
	if bC != bE {
		goto ah
	}
	aU = 1
	aV = S + aU
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aW != 0 {
		R = R + aU
		S = aV
		aT = aW
		goto ag
	}
	aX = aV
	goto P
ah:
	T = 0
	goto l
aa:
	X = base.B2i32(f|U == 0)
	goto m
ab:
	V = f + 1
	W = U
	aZ = aY
ai:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[169]))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+uint32(_consts[169]))))
	if bG != bI {
		goto aj
	}
	a0 = 1
	a1 = W + a0
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if a2 != 0 {
		V = V + a0
		W = a1
		aZ = a2
		goto ai
	}
	a3 = a1
	goto ac
aj:
	X = 0
	goto m
ad:
	ab = base.B2i32(f|Y == 0)
	goto n
ae:
	Z = f + 1
	aa = Y
	a5 = a4
ak:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[169]))))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[169]))))
	if bK != bM {
		goto al
	}
	a6 = 1
	a7 = aa + a6
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if a8 != 0 {
		Z = Z + a6
		aa = a7
		a5 = a8
		goto ak
	}
	a9 = a7
	goto af
al:
	ab = 0
	goto n
}
func Fn21874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn21874(m, l0, l1, l)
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
	o = Fn21876(m, l0, l1, v, G, H, h+12)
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
	Fn21972(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[168]))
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
	Fn21972(m, b)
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
func Fn22000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	_ = f
	b = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if c == 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+442)))
	if e&32 != 0 {
		goto b
	}
	f = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	Fn21362(m, l0, l1, 0)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	Fn21362(m, l0, l1, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn21754(m, l1+180)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn21754(m, l1+168)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn21625(m, l1+184)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn21625(m, l1+172)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn21625(m, l1+28)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn21754(m, l1+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+432))
	r = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+432)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1)+436))
	u = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+436)) = 0
	Fn22147(m, l1+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn22147(m, l1+352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	z = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[z].(func(*base.Module, int32))(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = 0
	Fn21552(m, l1+44)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn21754(m, l1+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn21754(m, l1+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn21754(m, l1+20)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn21754(m, l1+24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[168]))
	m.T0[G].(func(*base.Module, int32))(m, l1)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		return
	}
a:
	return
}
func Fn22170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, g, e, b, t, u, v, h, c, l, n, o, p, f, q int32
	var w, i, x, y, z, A, j, B, r, s int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn28022(m, l1)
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
	u = *(*int32)(unsafe.Add(a, _consts[168]))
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
	w = *(*int32)(unsafe.Add(a, _consts[170]))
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
	z = *(*int32)(unsafe.Add(a, _consts[168]))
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
func Fn22408(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15020
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15019
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15018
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
func Fn22412(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15024
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15023
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o != 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15022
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
func Fn23130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, D, n, o, f, E, p, q, r, e, c, g int32
	var s, h, t, u, i, j, v, w, x, k, l, F, G, H, I, y int32
	var J, d, K, L int32
	_, _ = C, K
	z = m.G0
	b = z - 48
	m.G0 = b
	if l2 != 0 {
		goto c
	}
	n = l1
d:
	o = b + 42
	f = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	E = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))))
	if E <= 0 {
		d = o
		goto a
	}
	p = 1
	q = int32(*(*int8)(unsafe.Add(a, uint32(f)+uint32(_consts[172]))))
	if q <= p {
		goto e
	}
	r = q
f:
	e = n
	c = o
	g = 0
	s = f
	h = 0
g:
	if base.B2i32(e == 0)&base.B2i32(uint32(r&255) <= uint32(h&255)) != 0 {
		d = c
		goto a
	}
	if g&255 != 3 {
		i = c
		j = g + 1
		goto b
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s)+uint32(_consts[173]))))
	if t == 0 {
		i = c
		j = 4
		goto b
	}
	u = c - 2
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(t)
	i = u
	j = 1
b:
	v = b + 8
	w = 10
	x = base.I32_div_s(e, w)
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e - x*w
	k = i - 2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[174]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	H = F + G
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = base.I32_extend8_s(h + 1)
	J = int32(*(*int8)(unsafe.Add(a, uint32(l)+uint32(_consts[171]))))
	if y < J {
		e = I
		c = k
		g = j
		s = l
		h = y
		goto g
	}
	d = k
a:
	K = Fn26695(m, l3, d, 0, 13-(d-(b+16))>>1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	m.G0 = b + 48
	return
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A)+uint32(_consts[175]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(B)
	C = Fn26695(m, l3, b+16, 0, 1)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		n = 0 - l1
		goto d
	}
h:
	return
e:
	r = p
	goto f
}
func Fn23382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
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
	H = int64(*(*int16)(unsafe.Add(b, uint32(l<<1)+uint32(_consts[176]))))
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
func Fn23580(m *base.Module, l0 int32, l1 int32) {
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
func Fn23592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, j, k, o, l, i, n, g, h, p, d, q, e, r, b int32
	_, _ = o, q
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto g
	}
	c = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	j = 48
	k = l2 + j
	if base.B2i32(uint32(c-j) <= 9)&base.B2i32(uint32(c) < uint32(k)) != 0 {
		goto c
	}
	o = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto d
	}
	if c < 97 {
		goto d
	}
	if uint32(c) < uint32(l2+87) {
		goto c
	}
d:
	if uint32(l2) < 11 {
		goto e
	}
	if c < 65 {
		goto e
	}
	if uint32(c) < uint32(l2+55) {
		goto c
	}
e:
	e = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = base.B2i32(e == r)
a:
	return b
g:
	e = f + 1
	goto b
c:
	l = 1
	i = f + l
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i == n {
		b = l
		goto a
	}
	g = 0
	h = f + 2
	if h == n {
		b = g
		goto a
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if p != l1 {
		b = g
		goto a
	}
	d = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(uint32(d-48) <= 9)&base.B2i32(uint32(d) < uint32(k)) != 0 {
		e = h
		goto b
	}
	q = base.B2i32(uint32(l2) < 11)
	if uint32(l2) < 11 {
		goto f
	}
	if d < 97 {
		goto f
	}
	if uint32(d) < uint32(l2+87) {
		e = h
		goto b
	}
f:
	if uint32(l2) < 11 {
		b = g
		goto a
	}
	if d < 65 {
		b = g
		goto a
	}
	if uint32(l2+55) <= uint32(d) {
		b = g
		goto a
	}
	e = h
	goto b
}
func Fn23669(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, e, k, l, n, o, p, q, r, f, s, g, t, h, i int32
	var u, b, c int32
	var v int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[177]))
	if l == 2 {
		goto b
	}
	n = Fn26563(m, 25706436)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	Fn23661(m, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, _consts[178])) = q
	Fn26564(m, 25706436)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto c
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = v
	t = *(*int32)(unsafe.Add(a, _consts[179]))
	b = t
g:
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 40
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(l0)+36)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l0 + 37
	return
d:
	b = 23911394
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = l0 + 4
	e = 9357320
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	k = Fn28022(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	h = l0 + 4
	i = 9357320
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	u = Fn28022(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto d
b:
	f = *(*int32)(unsafe.Add(a, _consts[178]))
	if f <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	goto c
a:
	return
}
func Fn23955(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, f, b, c, n, o, p, q, r, d, s, e, t, u, v, w int32
	var g, h, x, j, k, y, z, A int32
	var l, B int64
	_ = n
	i = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + -47
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_wrap_i64(int64(uint64(l) >> 32))
	n = Fn25464(m, f+-56, base.I32_wrap_i64(l), c, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c <= 34 {
		goto e
	}
	d = Fn25472(m, c+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = B
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if u != 0 {
		goto g
	}
h:
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	g = c
	h = d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = g
	Fn23942(m, h, q, l0+60)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if j&1 != 0 {
		goto i
	}
	if j == 0 {
		goto b
	}
	k = 16
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
b:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y != 0 {
		goto k
	}
d:
	m.G0 = b - -64
	return
a:
	return
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 34
	h = r
	goto c
f:
	g = c
	h = e
	goto c
g:
	Fn25474(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto h
i:
	k = 65808
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn23970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn23241(m, d+16)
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
	Fn23244(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = Fn25472(m, 64)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 23910404
	v = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	Fn23635(m, c, g, l4)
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
	N = Fn23636(m, c, 0)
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
	ac = Fn23620(m, U)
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
	aa = Fn23248(m, b)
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
func Fn24054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, q, b, r, s, t, h, u, i, j, v, w, c, x, y, z int32
	var d, A, B, C, D, E, F, G, H, I, J, K, k, e, L, N int32
	var l, n, f, O, o, P, Q, R, p, S, T, U, V, W int32
	_ = H
	g = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if r <= g {
		goto d
	}
e:
	m.G0 = b + 16
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = s & 1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
	if i < h {
		goto f
	}
	j = i >> 5
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + l2
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w <= 0 {
		goto a
	}
	c = g
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x-y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(z+c<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, d, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto i
	}
	e = c + 1
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e < L {
		c = e
		goto h
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < N {
		goto k
	}
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if T != 0 {
		goto l
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+68)))
	if U&1 != 0 {
		V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
		W = V ^ 1
		*(*uint8)(unsafe.Add(a, uint32(l3)+16)) = uint8(W)
	}
l:
	goto e
f:
	j = u
	goto g
b:
	return
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, b, l3, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < J {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if E == K {
		goto m
	}
	k = 0
n:
	e = k
	goto j
m:
	k = c + 1
	goto n
k:
	l = 0
	n = l
	f = l
o:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(O+f)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	m.T0[Q].(func(*base.Module, int32, int32))(m, o, l3)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	p = n + 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p < S {
		n = p
		f = f + 4
		goto o
	}
	goto c
	goto c
}
func Fn24308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, c, p, q, d, r, s, e, t, u, v, f, w, g, x int32
	var y, h, z, i, A, j, B, C, k, D, l, b, E int32
	_, _, _ = p, r, t
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23929736
	c = 4
	p = Fn26707(m, l0+c, l1+c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 0
	d = 76
	r = Fn26707(m, l0+d, l1+d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 140
	t = Fn26707(m, l0+e, l1+e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+204)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+204)) = uint16(v)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = f
	if 0 < f {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if w == 0 {
		goto c
	}
	g = Fn25472(m, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	h = Fn24329(m, g, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 0 < i {
		b = i
		goto d
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if A == 0 {
		goto b
	}
	j = Fn25472(m, 212)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	k = Fn24308(m, j, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	l = *(*int32)(unsafe.Add(a, uint32(k)+208))
	if l <= 0 {
		goto b
	}
	b = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = b
b:
	E = m.G0
	m.G0 = E + 32
	return l0
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	b = 7
	goto d
}
func Fn24426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, G, H, c, b, I, f, J, s, K, L, N, O, P, Q, g int32
	var R, t, S, T, U, u, V, W, X, v, Y, Z, h, aa, ab, e int32
	var ac, ad, ae, af, ag, ah, w, l, ai, aj, i, ak, x, n, o, al int32
	var am, an, d, y, z, ao, ap, A, aq, ar, j, B, C, as, at, D int32
	var au, E, k, av, F, aw, p, q int32
	r = 0
	G = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r < G {
		q = r
		goto d
	}
	if l1&256 != 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	x = ak + 60
	n = int32(uint32(l1) >> 13)
	o = 0
	if n < o {
		d = o
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if al <= n {
		d = o
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(x)+12))
	an = *(*int32)(unsafe.Add(a, uint32(am+n<<2)))
	d = an
e:
	if d == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	z = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if z != 1 {
		goto j
	}
k:
	A = Fn24427(m, y, d, l2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = A
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ar == 15 {
		goto l
	}
	E = A
m:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	av = *(*int32)(unsafe.Add(a, uint32(k)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = av
	F = int32(*(*uint16)(unsafe.Add(a, uint32(k)+240)))
	if F&17 != 0 {
		p = 0
		goto g
	}
	if F&2 != 0 {
		p = k + 242
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+252))
	p = aw
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = p
	q = E
d:
	return q
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	c = *(*int32)(unsafe.Add(a, uint32(H)+16))
	b = int32(uint32(l1) >> 13)
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 0 {
		goto o
	}
	if 1114112 <= uint32(b) {
		goto p
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	if ac <= b {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	if b&2096128 == 55296 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+int32(uint32(b)>>9)&8388604)))
	w = ah + int32(uint32(b)>>5)&63
s:
	l = 2
	ai = *(*int32)(unsafe.Add(a, uint32(e+w<<(uint(l)%32)+2176)))
	aj = *(*int32)(unsafe.Add(a, uint32(ag+ai<<(uint(l)%32)+b&31<<(uint(l)%32))))
	i = aj
a:
	return i
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) <= 55295 {
		goto t
	}
	if uint32(b) <= 65535 {
		goto u
	}
	if 1114112 <= uint32(b) {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if N <= b {
		goto w
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>10)&4194302)+uint32(_consts[180]))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>4)&126+P<<1))))
	g = b&31 + Q<<2
b:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f+g<<1))))
	i = R
	goto a
t:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f+int32(uint32(b)>>4)&268435454))))
	g = b&31 + J<<2
	goto b
u:
	if uint32(b) < 56320 {
		goto x
	}
	s = 0
y:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f+s+int32(uint32(b)>>4)&268435454))))
	g = b&31 + K<<2
	goto b
x:
	s = 640
	goto y
v:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = L + 128
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = O
	goto b
o:
	if uint32(b) <= 55295 {
		goto z
	}
	if uint32(b) <= 65535 {
		goto A
	}
	if 1114111 < uint32(b) {
		h = 128
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if W <= b {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(v+int32(uint32(b)>>10)&4194302)+uint32(_consts[180]))))
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(v+int32(uint32(b)>>4)&126+Y<<1))))
	h = b&31 + Z<<2
c:
	aa = *(*int32)(unsafe.Add(a, uint32(t+h<<2)))
	i = aa
	goto a
z:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(S+int32(uint32(b)>>4)&268435454))))
	h = b&31 + T<<2
	goto c
A:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(b) < 56320 {
		goto C
	}
	u = 0
D:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+u+int32(uint32(b)>>4)&268435454))))
	h = b&31 + V<<2
	goto c
C:
	u = 640
	goto D
B:
	X = *(*int32)(unsafe.Add(a, uint32(c)+36))
	h = X
	goto c
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = ab
	goto a
q:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	af = *(*int32)(unsafe.Add(a, uint32(ad+ae<<2-16)))
	i = af
	goto a
r:
	w = int32(uint32(b)>>5) + 320
	goto s
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	return 0
j:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+300))
	if ao == ap {
		q = z
		goto d
	}
	goto k
f:
	return 0
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(j)+240)))
	if B&1 != 0 {
		goto E
	}
	C = B & 30
F:
	*(*uint16)(unsafe.Add(a, uint32(j)+240)) = uint16(C)
	as = *(*int32)(unsafe.Add(a, uint32(j)+300))
	*(*int32)(unsafe.Add(a, uint32(j)+300)) = as + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+376))
	D = Fn24427(m, at, d, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = D
	E = D
	goto m
E:
	C = 2
	goto F
}
func Fn24462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	a := m.M
	var h, l, c, b, n, o, p, q, d, r, i, s, t, u, v, w int32
	var x, y, z, A, e int32
	var j, B, f, k, C, g int64
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < l {
		e = h
		goto a
	}
	c = l0 + 472
	b = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if -1 <= b {
		goto g
	}
h:
	o = Fn27102(m, c, b+1, l4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto i
	}
	if o == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	d = q
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	*(*int64)(unsafe.Add(a, uint32(r+d<<3))) = base.I64_extend_i32_s(l2<<8) | (l3 | base.I64_extend_i32_s(l1)<<28)
j:
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i < s {
		e = i
		goto a
	}
	j = 0
	if l1 < 0 {
		f = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if t <= l1 {
		f = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	B = *(*int64)(unsafe.Add(a, uint32(u+l1<<3)))
	f = B & -268435201
b:
	if l1 < 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v <= l1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(w+l1<<3))) = f | base.I64_extend_i32_s(b<<8)
c:
	if l2 != 0 {
		goto l
	}
d:
	e = b
a:
	return e
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+480))
	if b < n {
		d = b
		goto k
	}
	goto h
i:
	return 0
l:
	k = 0
	if l2 < 0 {
		g = k
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+476))
	if x <= l2 {
		g = k
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+488))
	C = *(*int64)(unsafe.Add(a, uint32(y+l2<<3)))
	g = C & -281474708275201
e:
	if l2 < 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z <= l2 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(A+l2<<3))) = g | base.I64_extend_i32_s(b)<<28
f:
	goto d
	goto d
}
func Fn24655(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, p, q, r, s, t, b, u, v, w, x, y, z, A, B, C int32
	var g, c, h, i, D, d, j, E, F, G, e, k, H, I, J, l int32
	var K, n, L, o, N, O int32
	_, _, _, _ = s, x, z, B
	f = 0
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23938436
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 16889
	s = Fn26714(m, l0+376)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if b != 0 {
		goto d
	}
e:
	x = Fn26714(m, l0+308)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26714(m, l0+244)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn27067(m, l0+220)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if 0 < g {
		goto f
	}
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if H != 0 {
		goto h
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if l != 0 {
		goto j
	}
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n != 0 {
		goto l
	}
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != 0 {
		goto n
	}
b:
	O = m.G0
	m.G0 = O + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	c = 0
	h = g
	i = f
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	d = *(*int32)(unsafe.Add(a, uint32(D+c)))
	if d != 0 {
		goto p
	}
	e = h
q:
	k = i + 1
	if k < e {
		c = c + 4
		h = e
		i = k
		goto o
	}
	goto g
p:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto r
	}
s:
	Fn24939(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	e = G
	goto q
r:
	Fn26438(m, j)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto s
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	Fn25474(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
j:
	Fn26438(m, l)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
l:
	Fn26438(m, n)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto m
n:
	Fn26438(m, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var W, b, X, Y, Z, aa, d, B, ab, C, e, D, q, ac, ad, k int32
	var ae, E, r, af, ag, f, l, F, s, G, ah, H, ai, aj, I, J int32
	var K, ak, g, al, am, an, L, N, t, u, v, O, n, P, ao, h int32
	var c, w, ap, Q, i, R, x, aq, ar, o, as, y, at, au, j, p int32
	var S, z, T, av, U, aw, ax, V, A int32
	W = m.G0
	b = W - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+44))
	m.T0[Y].(func(*base.Module, int32, int32, int32))(m, b+4, l2, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aa {
		goto d
	}
	d = b + 4
	B = 0
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ab <= B {
		J = B
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = 0
	r = *(*int32)(unsafe.Add(a, uint32(ae+E)))
	if E <= r {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f = k
	l = ag + r&2147483647
b:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if F != 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+0)))
	I = aj
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = I
	J = 1
h:
	if J == 0 {
		goto d
	}
	K = 0
m:
	ak = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ak {
		n = -1
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if al != 115 {
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if am != 101 {
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if an != 116 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if L == 0 {
		goto a
	}
	N = 0
	t = L
	u = g + 4
n:
	if 9 < uint32((t-48)&255) {
		goto a
	}
	v = N*10 + t&255 - 48
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != 0 {
		N = v
		t = O
		u = u + 1
		goto n
	}
	if v != 0 {
		n = v
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	n = -1
e:
	P = *(*int32)(unsafe.Add(a, _consts[184]))
	ao = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if ao < n {
		goto o
	}
p:
	h = b + 4
	c = K + 1
	w = 0
	if c < w {
		A = w
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ap <= c {
		A = w
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q != 0 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = *(*int32)(unsafe.Add(a, uint32(as+c<<2)))
	if 0 <= y {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)+12))
	j = o
	p = au + y&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = p
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S != 0 {
		goto s
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+c<<2)))
	V = ax
t:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = V
	A = 1
f:
	if A != 0 {
		K = c
		goto m
	}
d:
	m.G0 = b + 32
	return
g:
	return
i:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(C+0))))
	if !(q < D) {
		ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
		f = e
		l = ad + q - D
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = e
	l = ac + q
	goto b
j:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = k
	l = af + r
	goto b
k:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(F+0))))
	G = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if G <= s {
		goto u
	}
	H = s
v:
	I = H | 1610612736
	goto l
u:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+28))
	H = ah + (s - G)
	goto v
o:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = n
	goto p
q:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = *(*int32)(unsafe.Add(a, uint32(i)+20))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(Q+c<<1))))
	if !(x < R) {
		ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
		j = i
		p = ar + x - R
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = i
	p = aq + x
	goto c
r:
	at = *(*int32)(unsafe.Add(a, uint32(o)+4))
	j = o
	p = at + y
	goto c
s:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(S+c<<1))))
	T = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if T <= z {
		goto w
	}
	U = z
x:
	V = U | 1610612736
	goto t
w:
	av = *(*int32)(unsafe.Add(a, uint32(j)+28))
	U = av + (z - T)
	goto x
}
func Fn24786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, b, p, q, r, J, h, K, s, e, f, t, L, i, g, j int32
	var u, v, w, c, N, x, O, k, l, y, z, n, A, o, B, C int32
	var D, E, F, d, P, Q, R, S, T, U, G, H, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _ = P, ab
	I = m.G0
	b = I - 32
	m.G0 = b
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if p&1 != 0 {
		goto d
	}
	q = p & 30
e:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(q)
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(r)
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r < J {
		goto a
	}
	h = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < h {
		goto f
	}
	e = s >> 5
g:
	f = 11
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if t&1 != 0 {
		d = 255
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = base.I32_extend16_s(t)
	if i < 0 {
		goto h
	}
	g = i >> 5
i:
	if h < g {
		goto j
	}
	j = g
k:
	u = g - j
	if e < u {
		goto l
	}
	v = u
m:
	w = 0
	if w <= e {
		goto n
	}
	c = w
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = 23940576
	O = base.B2i32(c < f)
	k = base.B2i32(f < c) - O
	if c < f {
		goto p
	}
	l = f
q:
	if l <= 0 {
		d = k
		goto b
	}
	if i&2 != 0 {
		goto r
	}
	y = N
s:
	z = j<<1 + y
	if z == x {
		d = k
		goto b
	}
	n = z
	A = l + 1
	o = x
t:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if B == C {
		goto u
	}
	d = int32(uint32(B-C)>>15) | 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23940576
	if base.I32_extend8_s(d) == 0 {
		goto v
	}
	Fn25390(m, l0, l1, l3)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	if T <= 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	G = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if G&1 != 0 {
		goto x
	}
	H = G & 30
y:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(H)
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < V {
		goto a
	}
	W = Fn24767(m, l0, b+28, b+24, b+20, b+16)
	a = m.M
	if W != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = b + 32
	return l1
d:
	q = 2
	goto e
f:
	e = K
	goto g
h:
	g = L
	goto i
j:
	j = h
	goto k
l:
	v = e
	goto m
n:
	c = v
	goto o
p:
	l = c
	goto q
r:
	y = l0 + 6
	goto s
u:
	D = 2
	E = 1
	F = A - E
	if E < F {
		n = n + D
		A = F
		o = o + D
		goto t
	}
	d = k
	goto b
v:
	P = Fn26721(m, l1, l0)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		R = 0
		*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(R)
		goto a
	}
c:
	return 0
w:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(U)
	goto a
x:
	H = 2
	goto y
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = Fn24768(m, X, Y, Z, int32(uint32(aa)>>31), l1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn24798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, P, c, q, Q, r, d, R, s, h, S, t, e, i, u, T int32
	var j, v, w, x, k, y, f, U, z, A, g, B, V, W, C, D int32
	var X, l, E, F, G, n, H, Y, I, J, Z, K, aa, ab, L, ac int32
	var ad, o, N, ae, p, O int32
	_, _, _ = V, aa, ac
	b = 0
	P = m.G0
	c = P - 16
	m.G0 = c
	q = 39
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if r < b {
		goto e
	}
	d = r >> 5
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if s&2 != 0 {
		goto g
	}
	h = R
h:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = base.I32_extend16_s(s)
	if t < 0 {
		goto i
	}
	e = t >> 5
j:
	if b < e {
		goto k
	}
	i = e
l:
	u = 0
	T = m.G0
	j = T - 16
	m.G0 = j
	*(*uint16)(unsafe.Add(a, uint32(j)+14)) = uint16(q)
	v = e - i
	if d < v {
		goto m
	}
	w = v
n:
	x = 0
	if x <= d {
		goto o
	}
	k = x
p:
	if k <= 0 {
		g = u
		goto a
	}
	y = k << 1
	f = h + i<<1
q:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if q == U {
		goto r
	}
	z = 2
	A = y - z
	if A != 0 {
		y = A
		f = f + z
		goto q
	}
	g = u
a:
	m.G0 = j + 16
	if g != 0 {
		goto s
	}
	B = -1
t:
	if B < 0 {
		goto u
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if C&1 != 0 {
		goto v
	}
	D = C & 30
w:
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(D)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if l < 0 {
		goto x
	}
	E = l >> 5
y:
	if E <= 0 {
		goto b
	}
	F = l
	G = b
	n = b
	H = b
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F&2 != 0 {
		goto A
	}
	I = Y
B:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(I+n))))
	if J == 39 {
		goto C
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(J)
	L = 0
	ac = Fn26695(m, l1, c+14, L, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto c
	}
	o = L
d:
	N = H + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if p < 0 {
		goto D
	}
	O = p >> 5
E:
	if N < O {
		F = p
		G = o
		n = n + 2
		H = N
		goto z
	}
b:
	m.G0 = c + 16
	return
e:
	d = Q
	goto f
g:
	h = l0 + 6
	goto h
i:
	e = S
	goto j
k:
	i = b
	goto l
m:
	w = d
	goto n
o:
	k = w
	goto p
r:
	g = f
	goto a
s:
	B = (g - h) >> 1
	goto t
u:
	V = Fn26708(m, l1, l0, 0)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		goto b
	}
c:
	return
v:
	D = 2
	goto w
x:
	E = X
	goto y
A:
	I = l0 + 6
	goto B
C:
	if G == 0 {
		o = 1
		goto d
	}
	Z = 39
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(Z)
	K = 0
	aa = Fn26695(m, l1, c+12, K, 1)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto c
	}
	o = K
	goto d
D:
	O = ae
	goto E
}
func Fn25367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, o, p, q, r, s, t, d, e, b, f, u, v, w, x, y int32
	var g, h, i, z, A, j, k, c, B, C, D, E, l, F, G, H int32
	var I int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < p {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+32))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e < d {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if b < e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if f < b {
		goto b
	}
	if f <= s {
		goto f
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
g:
	I = m.G0
	m.G0 = I + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto g
a:
	return
f:
	if l3 != 0 {
		goto h
	}
	c = b
i:
	if 0 < c {
		goto j
	}
d:
	l = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+48))
	m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, l, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
h:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	m.T0[v].(func(*base.Module, int32, int32, int32, int32))(m, l1, b, b, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if g < 0 {
		goto k
	}
	h = g >> 5
l:
	i = x + h
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = i
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if j < 0 {
		goto m
	}
	k = j >> 5
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = z + k
	c = i
	goto i
k:
	h = y
	goto l
m:
	k = A
	goto n
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+36))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, l1, c-1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D&64512 == 55296 {
		goto c
	}
	goto d
	goto d
}
func Fn25442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, h, q, r, s, i, t, f, u, c, g, j, b, d, v int32
	var w, x, k, e, y, z, l, n, A, B, C, D, E, F, G, H int32
	var I, J int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+20))
	m.T0[r].(func(*base.Module, int32, int32))(m, h, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if i == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = f + u
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g < c {
		goto d
	}
	l = g
	n = i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = c
	if f == 0 {
		goto b
	}
	base.MemoryCopy(m, n+(l-c), t, f)
b:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+48))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+60))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l1, C+E-1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	J = m.G0
	m.G0 = J + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	j = g
f:
	b = j << 1
	if b <= c {
		j = b
		goto f
	}
	d = Fn25472(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if e != 0 {
		goto h
	}
i:
	Fn25474(m, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d
	l = b
	n = d
	goto e
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn25474(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = 0
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	base.MemoryCopy(m, d+(b-e), k+(y-e), e)
	goto i
}
func Fn25644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	P = Fn28015(m, l2, O)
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
	z = Fn25472(m, i<<2)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	if z == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l4)))
	Fn25474(m, ar)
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
	L = Fn28015(m, l2, K)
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
	aC = Fn25628(m, l0+4, aA, l6)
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
func Fn25696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, B, C, n, D, f, E, o, p, F, q, G, r, s, H int32
	var I, J, t, u, K, L, N, v, c, O, g, h, P, w, d, Q int32
	var e, i, R, k, l, x, j, y, S int32
	var z int64
	A = m.G0
	b = A - 48
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto f
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if n&17 != 0 {
		goto c
	}
	if l1 == l2 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto g
	}
	f = D
h:
	if f != 0 {
		goto i
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	Fn26696(m, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return l2
f:
	Fn26696(m, l2)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto b
	}
a:
	return 0
i:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if o&1 != 0 {
		goto j
	}
	p = o & 30
k:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(p)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = z
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if r < q {
		goto l
	}
	s = r >> 5
m:
	H = Fn25737(m, b+12, s, l3)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto n
	}
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if v == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = (O - v) >> 1
	if g < -1 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if h&16 == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = h & 2
	if w != 0 {
		goto p
	}
	d = P
q:
	if g == -1 {
		goto r
	}
	if g < d {
		goto s
	}
	x = d
t:
	j = x
u:
	if j <= 1023 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	y = h | -32
w:
	S = y & 65519
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(S)
d:
	goto b
g:
	f = l1 + 6
	goto h
j:
	p = 2
	goto k
l:
	s = G
	goto m
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if t < 0 {
		goto x
	}
	u = t >> 5
y:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, uint32(K)+72))
	m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, f, f+u<<1, b+12, l3)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto o
x:
	u = J
	goto y
p:
	d = 29
	goto q
r:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if w != 0 {
		goto z
	}
	e = Q
A:
	if d <= 0 {
		l = e
		goto e
	}
	i = e
B:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if R == 0 {
		l = i
		goto e
	}
	k = i + 2
	if uint32(k) < uint32(e+d<<1) {
		i = k
		goto B
	}
	l = k
e:
	j = (l - e) >> 1
	goto u
z:
	e = c + 6
	goto A
s:
	x = g
	goto t
v:
	y = h&31 | j<<5
	goto w
}
func Fn25743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, d, E, F, G, b, H, r, s, c, g, I, t, e, J, f int32
	var h, K, k, l, u, i, v, L, n, w, N, O, o, p, x, j int32
	var P, y, z, Q, R, A, B, C, S, T, D, U int32
	if l1 != l2 {
		goto d
	}
e:
	return 1
d:
	q = l2 - l1
	d = q >> 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d <= E {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = H - r
	c = s >> 1
	if c < -1 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if g&16 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = g & 2
	if t != 0 {
		goto g
	}
	e = I
h:
	if c == -1 {
		goto i
	}
	if c < e {
		goto j
	}
	u = e
k:
	i = u
l:
	if i <= 1023 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	v = g | -32
n:
	L = v & 65519
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(L)
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = d + c
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if O&2 != 0 {
		goto o
	}
	o = N << 1
p:
	if o < w {
		goto q
	}
	p = o
r:
	if p <= 256 {
		goto s
	}
	x = p
t:
	j = Fn26718(m, n, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	if j == 0 {
		goto v
	}
	y = j + s
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + (G - r)
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(z)+12))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if R&2 != 0 {
		goto w
	}
	A = Q
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A - c
	B = y
y:
	if d <= 0 {
		goto b
	}
	C = d << 1
	if C == 0 {
		goto b
	}
	base.MemoryCopy(m, B, l1, C)
b:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(S)
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = T + q
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = D
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U - d
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	goto e
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = F
	goto y
g:
	e = 29
	goto h
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t != 0 {
		goto z
	}
	f = J
A:
	if e <= 0 {
		l = f
		goto c
	}
	h = f
B:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if K == 0 {
		l = h
		goto c
	}
	k = h + 2
	if uint32(k) < uint32(f+e<<1) {
		h = k
		goto B
	}
	l = k
c:
	i = (l - f) >> 1
	goto l
z:
	f = b + 6
	goto A
j:
	u = c
	goto k
m:
	v = g&31 | i<<5
	goto n
o:
	o = 58
	goto p
q:
	p = w
	goto r
s:
	x = 256
	goto t
u:
	return 0
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return 0
w:
	A = 29
	goto x
}
func Fn25998(m *base.Module, l0 int32) int32 {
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
	b = Fn25472(m, 144)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	*(*int32)(unsafe.Add(a, uint32(b))) = 24043432
	J = *(*int64)(unsafe.Add(a, uint32(l0)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = J
	s = Fn27066(m, b+116, 15819, 0, c)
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
	Fn27072(m, s, n, c)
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
func Fn26055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, A, r, c, h, i, B, C, D, E, b, s, j, k, F int32
	var G, H, I, d, e, t, l, f, u, n, J, K, L, N, o, p int32
	var O, P, Q, R, q, v, w, g, x, S int32
	y = m.G0
	m.G0 = y - 32
	z = m.G0
	if z < 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto e
	}
	x = l1
f:
	S = m.G0
	m.G0 = S + 32
	return x
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	r = l0 + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h = c - 1
	i = *(*int32)(unsafe.Add(a, uint32(r+h<<2)))
	if i != 0 {
		goto g
	}
	b = l1
h:
	if c < 2 {
		g = b
		goto b
	}
	if h&1 == 0 {
		d = b
		e = h
		goto c
	}
	s = 2
	j = c - s
	k = *(*int32)(unsafe.Add(a, uint32(r+j<<(uint(s)%32))))
	if k == 0 {
		d = b
		e = j
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, k, b-1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = H
	e = j
c:
	if c == 2 {
		g = d
		goto b
	}
	t = 2
	l = d
	f = e<<(uint(t)%32) + l0 + 12
	u = e + t
i:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n != 0 {
		goto j
	}
	o = l
k:
	p = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if p != 0 {
		goto l
	}
	q = o
m:
	v = 2
	w = u - v
	if v < w {
		l = q
		f = f - 8
		u = w
		goto i
	}
	g = q
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	x = g
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	D = m.T0[C].(func(*base.Module, int32, int32) int32)(m, i, l1)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		b = D
		goto h
	}
a:
	return 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = m.T0[K].(func(*base.Module, int32, int32) int32)(m, n, l-1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = L
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = m.T0[P].(func(*base.Module, int32, int32) int32)(m, p, o-1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	q = Q
	goto m
}
func Fn26080(m *base.Module, l0 int32) int32 {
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
	k = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[185]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+k<<1)+uint32(_consts[186]))))
	b = l0&31 + l<<2
a:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[186]))))
	if e&768 == 0 {
		goto b
	}
	f = base.I32_extend16_s(e) >> 13
	if f != -4 {
		goto e
	}
	c = -156
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187])))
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
	i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[186]))))
	b = l0&31 + i<<2
	goto a
d:
	if uint32(l0) < 56320 {
		goto h
	}
	d = 0
i:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+d)+uint32(_consts[186]))))
	b = l0&31 + j<<2
	goto a
h:
	d = 640
	goto i
g:
	n = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>19)&8188)+uint32(_consts[188])))
	return n & 2097151
}
func Fn26756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, c, C, b, D, f, l, d, E, n, o, g, p, q, r, s int32
	var F, t, e, u, v, h, w, i, x, y, z, j, A, B, G, H int32
	var I int32
	_ = G
	if l2 <= l1 {
		goto c
	}
	k = l2 - l1
	c = Fn25472(m, k<<1)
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
	G = Fn26711(m, l0, l3, B, c, B, k)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn25474(m, c)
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
func Fn26806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, a int32
	if l1 < 178 {
		goto b
	}
	b = 1
	if uint32(l1) < 180 {
		a = b
		goto a
	}
	if uint32(l1) < 185 {
		goto b
	}
	if l1 == 185 {
		a = b
		goto a
	}
	if uint32(l1) < 8304 {
		goto b
	}
	if l1 == 8304 {
		a = b
		goto a
	}
	if uint32(l1) < 8308 {
		goto b
	}
	if uint32(l1) < 8319 {
		a = b
		goto a
	}
	if l1 == 8319 {
		goto b
	}
	if uint32(l1) < 8335 {
		a = b
		goto a
	}
	if uint32(l1) < 8706 {
		goto b
	}
	if l1 <= 120596 {
		goto c
	}
	if l1 <= 120686 {
		goto d
	}
	if l1 <= 120744 {
		goto e
	}
	if l1 == 120745 {
		a = b
		goto a
	}
	if l1 == 120771 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
c:
	if l1 <= 120512 {
		goto f
	}
	if l1 == 120513 {
		a = b
		goto a
	}
	if l1 == 120539 {
		a = b
		goto a
	}
	if l1 != 120571 {
		goto b
	}
	a = b
	goto a
f:
	c = l1 - 8706
	if 28 < uint32(c) {
		goto b
	}
	if int32(1)<<(uint(c)%32)&268435489 == 0 {
		goto b
	}
	a = b
	goto a
d:
	if l1 == 120597 {
		a = b
		goto a
	}
	if l1 == 120629 {
		a = b
		goto a
	}
	if l1 != 120655 {
		goto b
	}
	a = b
	goto a
e:
	if l1 == 120687 {
		a = b
		goto a
	}
	if l1 != 120713 {
		goto b
	}
	a = b
	goto a
}
func Fn26996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, b, l, n, g, c, o, p, h, q, f, r, i, d int32
	var e int64
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if k&1 == 0 {
		goto a
	}
	b = Fn26993(m, l0, 0, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n <= 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return l0
a:
	c = Fn26993(m, l0, 0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p <= 0 {
		goto f
	}
g:
	return c
b:
	return 0
d:
	g = 24330500
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 24330504
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 24330436
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if h&17 != 0 {
		f = 0
		goto c
	}
	if h&2 != 0 {
		f = l1 + 6
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	f = q
c:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	if i < 0 {
		goto h
	}
	d = i >> 5
i:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_s(d)
	goto g
h:
	d = r
	goto i
}
func Fn27264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, G, c, H, I, b, J, K, L, N, l, n, e, h, i, o int32
	var t, u, v, p, f, w, O, P, x, y, q, r, g, j, k, s int32
	var z, A, B, C, D, Q, E, d int32
	F = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	c = *(*int32)(unsafe.Add(a, uint32(F+G*20)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	if c != 0 {
		goto e
	}
f:
	Fn27228(m, l0, 8932720, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	return -1
g:
	b = Fn28044(m, l2+1)
	a = m.M
	if b == 0 {
		goto h
	}
	if l2 != 0 {
		goto i
	}
j:
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+b))) = uint8(K)
	L = Fn28022(m, b)
	a = m.M
	if L != l2 {
		goto k
	}
	l = b
	n = c
l:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if e == h {
		t = e
		goto c
	}
	if uint32((e-65)&255) < 26 {
		goto m
	}
	i = e
n:
	if uint32((h-65)&255) < 26 {
		goto o
	}
	o = h
p:
	if i == o {
		t = i
		goto c
	}
	v = i - o
q:
	if v == 0 {
		goto r
	}
	p = Fn28022(m, b)
	a = m.M
	f = 0
	w = Fn28022(m, c)
	a = m.M
	if p < 3 {
		d = f
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O != 42 {
		d = f
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if P != 46 {
		d = f
		goto a
	}
	if w < p {
		d = f
		goto a
	}
	x = 1
	y = w + c - p
	q = b + x
	r = y + x
s:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if g == j {
		z = g
		goto d
	}
	if uint32((g-65)&255) < 26 {
		goto t
	}
	k = g
u:
	if uint32((j-65)&255) < 26 {
		goto v
	}
	s = j
w:
	if k == s {
		z = k
		goto d
	}
	B = k - s
x:
	if B != 0 {
		d = f
		goto a
	}
	C = 46
	D = Fn28014(m, c, C)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if Q == C {
		goto y
	}
	E = 0
z:
	d = base.B2i32(uint32(y) <= uint32(E))
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return d
e:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H != 0 {
		goto g
	}
	goto f
b:
	return 0
h:
	Fn27228(m, l0, 8397351, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	return -1
i:
	base.MemoryCopy(m, b, l1, l2)
	goto j
k:
	Fn28045(m, b)
	a = m.M
	Fn27228(m, l0, 8710941, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	return -1
A:
	v = 0
	goto q
c:
	u = 1
	if t != 0 {
		l = l + u
		n = n + u
		goto l
	}
	goto A
m:
	i = e | 32
	goto n
o:
	o = h | 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return 1
B:
	B = 0
	goto x
d:
	A = 1
	if z != 0 {
		q = q + A
		r = r + A
		goto s
	}
	goto B
t:
	k = g | 32
	goto u
v:
	s = j | 32
	goto w
y:
	E = D
	goto z
}
func Fn27279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, e, j, k, h, l, n, o, p, q, r, s, t, u int32
	var v, f, g, w, x, y, c int32
	d = 0
	i = m.G0
	b = i - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == d {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		c = d
		goto a
	}
	if e != 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o != 0 {
		goto f
	}
	if l2 != 1 {
		goto g
	}
	v = Fn28022(m, l1)
	a = m.M
	f = v + 1
	g = Fn28044(m, f)
	a = m.M
	if g == 0 {
		goto c
	}
	if f == 0 {
		goto c
	}
	base.MemoryCopy(m, g, l1, f)
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	c = d
a:
	m.G0 = b + 48
	return c
d:
	Fn27259(m, l0+4, 8491565, 0)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0))) = k
		c = 23
		goto a
	}
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	Fn27259(m, l0+4, 8754659, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	c = 23
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	Fn27259(m, l0+4, 8910241, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	c = 23
	goto a
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn27259(m, l0+4, 8758159, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	c = 23
	goto a
h:
	c = 16
	goto a
}
func Fn27328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, c, e, d, f, v, o, w, p, x, y, q, z, r int32
	var A, i, j, k, s, t, u, g, h int32
	l = 0
	if l2 <= l {
		goto c
	}
	b = l0
	c = l1
	e = l2
	d = l
d:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch f - 142 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	if f == 0 {
		g = c
		h = d
		goto a
	}
	if base.I32_extend8_s(f) < 0 {
		goto g
	}
	i = f
	j = -1
	k = b + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	s = d + 1
	t = c + 4
	u = e + j
	if 0 < u {
		b = k
		c = t
		e = u
		d = s
		goto d
	}
	g = t
	h = s
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	return h
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return n
f:
	if uint32(e) < 3 {
		g = c
		h = d
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = y<<8 | 9371648
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	i = q | z
	j = -3
	k = b + 3
	goto b
e:
	if uint32(e) < 4 {
		g = c
		h = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	o = v<<16 | -1912602624
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	p = w<<8 | o
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	i = p | x
	j = -4
	k = b + 4
	goto b
g:
	if e == 1 {
		g = c
		h = d
		goto a
	}
	r = f << 8
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	i = r | A
	j = -2
	k = b + 2
	goto b
}
func Fn27333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
