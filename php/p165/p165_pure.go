//go:build !arm64 && !amd64

package p165

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p164"
	"unsafe"
)

func Fn144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, n, D, i, E, o, F, G, t, H, I, p, g, h, c, u int32
	var b, J, j, K, v, L, q, r, w, x, y, k, z, l, A, N int32
	var B, C, O, P, Q, d, e, f, R, S, T int32
	_ = S
	s = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(n) {
		goto e
	}
	if n == 0 {
		goto f
	}
	o = l0 + 48
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 6 {
		goto g
	}
	t = Fn9542(m, o, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t != 0 {
		p = t
		goto d
	}
	Fn9525(m, 9, 1, 0, 4, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
e:
	Fn9524(m, 0, 2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = 0
	Fn9525(m, 1, i, i, i, i)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return
	}
a:
	return
b:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	S = Fn138(m, R-8, e, f, 0, d, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
f:
	d = 0
	e = s
	f = s
	goto b
d:
	g = p + 16
	h = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if n != 2 {
		goto h
	}
	c = l0 - -64
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if u == 8 {
		goto i
	}
	B = u
j:
	if B&255 == 1 {
		d = 0
		e = g
		f = h
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if C == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(C)+4))
	Fn9525(m, 4, 2, P+16, 0, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	p = G
	goto d
h:
	d = 0
	e = g
	f = h
	goto b
i:
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if b == j {
		goto m
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if K&1 != 0 {
		goto n
	}
	y = j
o:
	k = *(*int32)(unsafe.Add(a, uint32(y)+8))
	z = base.B2i32(k == b)
	if k == b {
		l = z
		goto c
	}
	if k != 0 {
		y = k
		goto o
	}
	l = z
c:
	A = l
p:
	if A != 0 {
		goto q
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	B = N
	goto j
l:
	d = c
	e = g
	f = h
	goto b
m:
	d = c
	e = g
	f = h
	goto b
n:
	v = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if v == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+288))
	q = L
	r = v - 1
s:
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	x = base.B2i32(w == b)
	if w == b {
		l = x
		goto c
	}
	if r != 0 {
		q = q + 4
		r = r - 1
		goto s
	}
	l = x
	goto c
r:
	A = 0
	goto p
q:
	d = c
	e = g
	f = h
	goto b
k:
	Fn9525(m, 9, 2, 0, 19, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
}
func Fn187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, t, b, u, k, v, d, w, x, l, y, z, e, A, B, n int32
	var C, D, f, E, F, o, G, H, g, h, p, q, r, s, I, J int32
	var i, K, c, L, N, O int32
	var P, Q, R int64
	j = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 3 {
		goto e
	}
	d = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 4 {
		goto f
	}
	l = 1
	y = Fn9548(m, d, b+12, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		g = d
		h = l
		goto b
	}
g:
	e = l0 - -64
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A == 4 {
		goto h
	}
	n = 2
	C = Fn9548(m, e, b+8, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C == 0 {
		g = e
		h = n
		goto b
	}
i:
	f = l0 + 80
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if E == 4 {
		goto j
	}
	o = 3
	G = Fn9548(m, f, b+4, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto c
	}
	g = f
	h = o
b:
	p = g
	q = h
	r = 9
k:
	s = 0
	Fn9525(m, r, q, s, s, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = Fn83(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if c == 0 {
		goto m
	}
	P = int64(*(*int32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	Q = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+12)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	Fn338(m, c, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	goto l
e:
	k = 3
	Fn9524(m, k, k)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		p = j
		q = j
		r = 1
		goto k
	}
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	goto g
h:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	goto c
m:
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	Fn146(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn220(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, x, b, g, h, y, d, z, A, i, j, B, e, C, f, D int32
	var E, k, F, G, l, n, o, p, q, r, s, H, t, I, u, J int32
	var K, v, w, L, N, O, P, Q, R int32
	c = 0
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(g-3) <= 4294967293 {
		goto e
	}
	d = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 6 {
		goto f
	}
	i = 1
	j = Fn9542(m, d, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j != 0 {
		e = j
		goto d
	}
	l = d
	n = i
	o = 4
g:
	p = 9
	q = o
	r = l
	s = n
h:
	Fn9525(m, p, s, 0, q, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	if t != 0 {
		goto i
	}
	u = I
j:
	J = Fn9569(m, l1, u)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(v-24))) = 0
	w = v - 32
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	N = Fn221(m, w, L, e+16, C, b+12)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn222(m, w, P, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
e:
	h = 1
	Fn9524(m, h, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		p = h
		q = 0
		r = c
		s = c
		goto h
	}
a:
	return
d:
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if g == 1 {
		goto c
	}
	f = l0 - -64
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if D == 4 {
		goto k
	}
	k = 2
	F = Fn9548(m, f, b+8, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto c
	}
	l = f
	n = k
	o = 0
	goto g
f:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	e = A
	goto d
k:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = E
	goto c
i:
	u = t
	goto j
}
func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, p, q, r, s, f, t, g, u, e, h, i, j int32
	var d, v, w, x, y, k, z, l, A, B int32
	_, _ = r, x
	n = m.G0
	b = n - 32
	m.G0 = b
	if 2147483656 < uint32(l2-2147483640) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o != 0 {
		goto c
	}
	c = Fn10019(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2147483640
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = Fn10001(m, q, 0, 8956271, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f&64 != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	g = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	if f&128 != 0 {
		goto d
	}
	Fn9438(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
c:
	e = 1
	h = int32(uint32(l1)>>(uint(e)%32)) & e
	*(*uint8)(unsafe.Add(a, uint32(l0)+26)) = uint8(h)
	i = (l1 ^ -1) & e
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(i)
	j = l2 + h + i
	if 2147483640 <= j {
		goto e
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	goto a
b:
	return
d:
	Fn27978(m, c)
	a = m.M
	goto a
e:
	d = Fn10019(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 2147483640
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = Fn10001(m, w, 0, 9230395, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k&64 != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	l = z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	if k&128 != 0 {
		goto f
	}
	Fn9438(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
f:
	Fn27978(m, d)
	a = m.M
	goto a
}
func Fn257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, h, v, i, w, j, k, x, l, n, o, p, y, b, z int32
	var A, B, C, D, q, r, d, e, s, E, f, F, G, H, I, J int32
	var K, L, N, t, O, P int32
	var g, Q int64
	_, _ = H, O
	u = m.G0
	c = u - 16
	m.G0 = c
	h = 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != h {
		goto e
	}
	k = l0 + 48
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 7 {
		goto f
	}
	l = k
	n = 9
	o = 6
	p = 1
g:
	Fn9525(m, n, p, 0, o, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
c:
	m.G0 = c + 16
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn9568(m, b, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+40)))
	if C == 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if D == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if q == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if r < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 999999999 < uint32(d) {
		goto a
	}
	e = b - 16
	g = base.I64_extend_i32_u(r)
	if 9223372035 < uint64(g) {
		goto h
	}
	if 999999999 < uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(e))) = g
	s = 0
	E = (base.B2i32(d != s) | base.B2i32(g != 0)) & base.B2i32(q == 3)
	*(*uint8)(unsafe.Add(a, uint32(e)+12)) = uint8(E)
	f = s
d:
	if f != 0 {
		goto j
	}
	Q = *(*int64)(unsafe.Add(a, uint32(e)))
	if 2147483648 <= uint64(Q) {
		goto k
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if J == base.B2i32(K == 3) {
		goto c
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+16))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 16
	t = 0
	O = Fn10001(m, t, t, 8490157, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto c
e:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = 0
		l = j
		n = h
		o = 0
		p = j
		goto g
	}
b:
	return
h:
	f = 10
	goto d
i:
	f = 11
	goto d
j:
	Fn258(m, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
k:
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	H = Fn9980(m, G, 9230319, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn340(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var c, g, h, z, A, B int32
	var d, i, j, k, l, n, e, o, p, q, b, C, D, r, E, f int64
	var F, G, s, t, u, v, w, x, y, H int64
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+212)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+204)) = 4294967297
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	d = 86400
	i = base.I64_div_s(l1, d)
	j = l1 - i*d
	k = j >> 63
	l = k&d + j
	g = base.I32_wrap_i64(l)
	h = 60
	z = base.I32_rem_u_s(g, h)
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = base.I64_extend_i32_u(z)
	A = base.I32_div_u_s(g, int32(3600))
	n = base.I64_extend_i32_u(A)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	B = base.I32_div_s(base.I32_wrap_i64(n*4294963696+l), h)
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = base.I64_extend_i32_s(B)
	e = i + k
	o = e + 719468
	if e < -719468 {
		p = e + 573372
	} else {
		p = o
	}
	q = base.I64_div_s(p, int64(146097))
	b = q*-146097 + o
	C = base.I64_div_u_s(b, int64(36524))
	D = base.I64_div_u_s(b, int64(146096))
	r = 1460
	E = base.I64_div_u_s(b, r)
	f = b + C - (D + E)
	F = base.I64_div_u_s(f, r)
	G = base.I64_div_u_s(f, int64(36500))
	s = base.I64_div_u_s(f, int64(365))
	t = b - F + G + s*-365
	u = t*5 + 2
	if uint64(u) < 1530 {
		v = 3
	} else {
		v = -9
	}
	w = 153
	x = base.I64_div_u_s(u, w)
	y = v + x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	H = base.I64_div_u_s(x*w+2, int64(5))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t - H + 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = base.I64_extend_i32_u(base.B2i32(y < 3)) + (s + q*400)
	return
}
func Fn351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, V, b, q, W, X, Y, r, Z, aa, ab, ac, ad, ae, af, e int32
	var s, t, u, v, f, ag, c, j, ah, ai, aj, w, d, k, ak, al int32
	var am, x, y int32
	var z, A, B, C, an, l, D, ao, ap, g, E, F, n, aq, ar, as int64
	var o, G, at, au, h, H, I, p, av, aw, J, K, ax, ay int64
	var L, N, O, P, Q, R, az, aA, S, T, U float64
	_ = ag
	i = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	if q != W {
		e = i
		goto a
	}
	switch q - 1 {
	case 0, 1:
		goto b
	case 2:
		goto c
	default:
		e = i
	}
a:
	s = e
d:
	if s != 0 {
		goto e
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	S = base.F64_abs(base.F64_div(base.F64_convert_i64_s(ax-ay), float64(86400)))
	T = float64(2.147483647e+09)
	if base.F64_le(S, T) != 0 {
		goto f
	}
	U = T
g:
	y = base.I32_trunc_sat_f64_s(U)
h:
	m.G0 = b + 16
	return y
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = Fn27948(m, ac, ae)
	a = m.M
	if af != 0 {
		e = i
		goto a
	}
	e = 1
	goto a
b:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	r = 3600
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	s = base.B2i32(X+Y*r == Z+aa*r)
	goto d
e:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+176))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if z == A {
		goto i
	}
	if z < A {
		goto j
	}
	u = 1
k:
	v = u
l:
	f = v
m:
	ag = base.B2i32(f < 0)
	if f < 0 {
		goto n
	}
	c = l1
o:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	w = b + 8
	L = base.F64_div(base.F64_convert_i32_s(aj), float64(3.6e+09))
	N = base.F64_div(base.F64_convert_i32_s(ai), float64(3600))
	O = base.F64_div(base.F64_convert_i32_s(ah), float64(60))
	if 0 <= j {
		goto p
	}
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(j), O), N), L)
q:
	if f < 0 {
		goto r
	}
	d = l0
s:
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = *(*int32)(unsafe.Add(a, uint32(d)+40))
	am = *(*int32)(unsafe.Add(a, uint32(d)+48))
	P = base.F64_div(base.F64_convert_i32_s(am), float64(3.6e+09))
	Q = base.F64_div(base.F64_convert_i32_s(al), float64(3600))
	R = base.F64_div(base.F64_convert_i32_s(ak), float64(60))
	if 0 <= k {
		goto t
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_sub(base.F64_sub(base.F64_sub(base.F64_convert_i32_s(k), R), Q), P)
u:
	an = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 2 < l {
		goto v
	}
	D = 9
w:
	ao = base.I64_div_s((D+l)*153+2, int64(5))
	ap = *(*int64)(unsafe.Add(a, uint32(l0)))
	g = ap - base.I64_extend_i32_u(base.B2i32(l < 3))
	if g < 0 {
		goto x
	}
	E = g
y:
	F = base.I64_div_s(E, int64(400))
	n = F*-400 + g
	aq = base.I64_div_s(n, int64(4))
	ar = base.I64_div_s(n, int64(-100))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 2 < o {
		goto z
	}
	G = 9
A:
	at = base.I64_div_s((G+o)*153+2, int64(5))
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	h = au - base.I64_extend_i32_u(base.B2i32(o < 3))
	if h < 0 {
		goto B
	}
	H = h
C:
	I = base.I64_div_s(H, int64(400))
	p = I*-400 + h
	av = base.I64_div_s(p, int64(4))
	aw = base.I64_div_s(p, int64(-100))
	J = an + ao + F*146097 + aq + n*365 + ar - 719469 - (as + at + I*146097 + av + p*365 + aw - 719469)
	K = J >> 63
	x = base.I32_wrap_i64(J ^ K - K)
	az = *(*float64)(unsafe.Add(a, uint32(b)))
	aA = *(*float64)(unsafe.Add(a, uint32(b)+8))
	y = x - base.B2i32(0 < x)&base.F64_lt(az, aA)
	goto h
i:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	C = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	if B == C {
		v = 0
		goto l
	}
	if B < C {
		goto D
	}
	t = 1
E:
	f = t
	goto m
D:
	t = -1
	goto E
j:
	u = -1
	goto k
n:
	c = l0
	goto o
p:
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_add(base.F64_add(base.F64_add(O, base.F64_convert_i32_u(j)), N), L)
	goto q
r:
	d = l1
	goto s
t:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_add(base.F64_add(R, base.F64_convert_i32_u(k)), Q), P)
	goto u
v:
	D = -3
	goto w
x:
	E = g - 399
	goto y
z:
	G = -3
	goto A
B:
	H = h - 399
	goto C
f:
	U = S
	goto g
}
func Fn381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, x, h, i, j, k, l, y, n, o, p, q, z, A, r int32
	var B, C, s, d, t, u, D, E, F, G, e, H, b, I, v, c int32
	var w int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(f) {
		goto f
	}
	if f == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i == 3 {
		goto g
	}
	switch i - 1 {
	case 0:
		goto c
	case 1:
		goto h
	default:
	}
	j = 1
	k = l0 + 48
	l = Fn9545(m, k, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 2 {
		goto i
	}
	n = k
	o = 9
	p = j
	q = 3
j:
	Fn9525(m, o, p, 0, q, n)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	if c != 0 {
		goto k
	}
	w = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	return
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 0
	*(*int32)(unsafe.Add(a, _consts[8])) = 179
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	if H != 0 {
		c = e
		goto b
	}
	b = Fn9460(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = b
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 180
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = e
	goto b
g:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	e = base.B2i32(G == 179)
	goto d
e:
	t = 0
	*(*int32)(unsafe.Add(a, _consts[7])) = t
	*(*int32)(unsafe.Add(a, _consts[8])) = t
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	if u == 0 {
		c = d
		goto b
	}
	Fn11516(m, u)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn9438(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = 0
	c = d
	goto b
i:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	s = base.B2i32(C == 179)
	if l != 0 {
		e = s
		goto d
	}
	d = s
	goto e
h:
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	d = base.B2i32(B == 179)
	goto e
c:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A == 179 {
		goto m
	}
	r = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = r
	return
f:
	g = 1
	Fn9524(m, 0, g)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		h = 0
		n = h
		o = g
		p = h
		q = 0
		goto j
	}
a:
	return
m:
	r = 3
	goto n
k:
	w = 3
	goto l
}
func Fn499(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, l, c, n, o, p, q, r, s, f, t, b, g, u, h, i int32
	var v, w, x, y, z, A, B, j, d, C, D, E, k, F, G, H int32
	e = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(e)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	o = Fn9560(m, n, 8989366, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != -1 {
		goto c
	}
d:
	m.G0 = c + 16
	return
a:
	return
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	r = Fn11253(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if q != 0 {
		goto e
	}
	f = 306
f:
	t = m.G0
	b = t - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if g == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	h = u
h:
	i = Fn15743(m, h, 4, 8977382, 338)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	if i != 0 {
		goto i
	}
j:
	m.G0 = b + 32
	goto d
e:
	f = 305
	goto f
g:
	h = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10195
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 8
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn15740(m, w, 10193, 10194, b+20)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn27931(m, y, z, 4, 10196)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < B {
		goto k
	}
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15841(m, G, 8977382, 349)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto j
k:
	j = 0
	d = e
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C+d)))
	m.T0[f].(func(*base.Module, int32, int32))(m, D, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = j + 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k < F {
		j = k
		d = d + 4
		goto l
	}
	goto b
	goto b
}
func Fn610(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var a, b, e, h, i, n, f, c, d, j, o, k, l int32
	a = l0
	b = 0
c:
	e = *(*int32)(unsafe.Add(g, uint32(a)))
	h = int32(uint32(e) >> 16)
	switch h - 32768 {
	case 0:
		f = 0
		goto b
	case 1:
		goto d
	case 2, 8, 15, 16, 17, 18, 19, 20, 21, 26, 34, 35, 36, 37, 38, 39, 40:
		goto e
	case 3:
		goto f
	default:
	case 13:
		goto g
	case 24:
		goto h
	case 25:
		goto i
	case 41, 45, 47, 49, 51:
		goto j
	}
	if e < 0 {
		c = a
		d = b
		goto a
	}
	k = a
	l = b
k:
	a = k + 4
	b = l
	goto c
a:
	j = h & 32767
	if 63 < uint32(j) {
		goto l
	}
	o = int32(*(*uint8)(unsafe.Add(g, uint32(j)+uint32(_consts[11]))))
	k = c + o<<2
	l = d
	goto k
b:
	return f
g:
	if l1 != 1 {
		c = a
		d = b
		goto a
	}
	f = a
	goto b
i:
	if b == 0 {
		goto m
	}
	c = a
	d = b - 1
	goto a
d:
	if l1|b != 0 {
		c = a
		d = b
		goto a
	}
	f = a
	goto b
e:
	c = a
	d = b + 1
	goto a
j:
	n = *(*int32)(unsafe.Add(g, uint32(a)+4))
	c = a + n<<2
	d = b
	goto a
h:
	switch e&65535 - 15 {
	case 0, 1:
		goto n
	default:
		c = a
		d = b
		goto a
	case 12, 13:
		goto o
	}
f:
	if 9 < uint32(e&65534) {
		goto p
	}
	i = 0
q:
	c = a + i
	d = b
	goto a
p:
	i = 4
	goto q
o:
	c = a + 8
	d = b
	goto a
n:
	c = a + 4
	d = b
	goto a
m:
	return a
l:
	return 0
}
func Fn629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, i, j, H, t, a, u, v, k, l, w, I, x, n, y int32
	var z, o, A, B, c, C, d, e, f, J, K, L, N, p, D, E int32
	var q, r, F, s, G, O, P int32
	g = 0
	h = *(*int32)(unsafe.Add(b, _consts[12]))
	if h <= g {
		q = l0
		r = g
		goto a
	}
	i = g
	j = 9768032
b:
	H = *(*int32)(unsafe.Add(b, uint32(j)))
	if l0 <= H {
		a = i
		goto c
	}
	t = i + 1
	if h != t {
		i = t
		j = j + 4
		goto b
	}
	a = h
c:
	u = l1 + a
	if a <= 0 {
		F = l0
		s = a
		G = u
		goto d
	}
	v = a & 3
	if v == 0 {
		goto e
	}
	k = l0
	l = a
	w = v
f:
	I = k&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l1+l))) = uint8(I)
	x = 1
	n = l - x
	y = int32(uint32(k) >> 6)
	z = w - x
	if z != 0 {
		k = y
		l = n
		w = z
		goto f
	}
	o = y
	A = n
	B = l1 + n
g:
	if uint32(a) < 4 {
		q = o
		r = a
		goto a
	}
	c = o
	C = A + 4
	d = B
h:
	e = 63
	f = 128
	J = c&e | f
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(J)
	K = int32(uint32(c)>>6)&e | f
	*(*uint8)(unsafe.Add(b, uint32(d-1))) = uint8(K)
	L = int32(uint32(c)>>12)&e | f
	*(*uint8)(unsafe.Add(b, uint32(d-2))) = uint8(L)
	N = int32(uint32(c)>>18)&e | f
	*(*uint8)(unsafe.Add(b, uint32(d-3))) = uint8(N)
	p = 4
	D = int32(uint32(c) >> 24)
	E = C - p
	if p < E {
		c = D
		C = E
		d = d - p
		goto h
	}
	q = D
	r = a
a:
	F = q
	s = r
	G = l1
d:
	O = *(*int32)(unsafe.Add(b, uint32(s<<2)+uint32(_consts[13])))
	P = O | F
	*(*uint8)(unsafe.Add(b, uint32(G))) = uint8(P)
	return s + 1
e:
	o = l0
	A = a
	B = u
	goto g
}
func Fn647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, h, q, P, d, b, Q, f, R, S, T, U, V, r, W, s int32
	var X, t, Y, u, Z, v, w, aa, ab, ac, ad, ae, af, x, i, e int32
	var c, ag, g, ah, ai, aj, ak, al, y, am, z, an, A, ao, B, ap int32
	var C, D, aq, ar, as, at, au, av, E, j, k, aw, F, ax, G, ay int32
	var az, H, o, aA, aB, I, l, n, aC, J, aD, aE, aF, K, L, p int32
	var N int32
	O = m.G0
	h = O - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q == 0 {
		goto f
	}
	N = q
g:
	m.G0 = h + 16
	return N
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = h + 8
	if b != 0 {
		goto h
	}
	i = 4
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = h + 12
	if c != 0 {
		goto i
	}
	j = 4
d:
	k = 0
	aw = base.B2i32(i < k)
	if base.B2i32(aw == k)&base.B2i32(k <= j) == k {
		goto j
	}
	G = Fn9493(m, P+1, 4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = l0
	o = az
k:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	I = o + 2
	l = Fn27955(m, I)
	a = m.M
	n = Fn9485(m, l&-8+24)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 94489280513
	J = n + 16
	if l != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(G+aA<<10+aB<<2))) = n
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l+J))) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	K = aE + aF
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	L = H - 1
	if L != 0 {
		H = L
		o = K
		goto k
	}
	p = G
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	N = p
	goto g
h:
	if d == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if Q != 1346589253 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if f&1 == 0 {
		goto q
	}
	switch int32(19) {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	case 16:
		goto H
	case 17:
		goto I
	case 18:
		goto J
	case 19:
		goto K
	case 20:
		goto L
	case 21:
		goto M
	case 22:
		goto N
	case 23:
		goto O
	case 24:
		goto P
	case 25:
		goto Q
	case 26:
		goto R
	default:
		x = -34
	}
S:
	i = x
	goto c
o:
	i = -51
	goto c
p:
	i = -31
	goto c
q:
	i = -32
	goto c
a:
	x = 0
	goto S
N:
	af = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	goto a
L:
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(d)+98)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	goto a
K:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 112
	goto a
I:
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+110)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	goto a
J:
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(d)+108)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	goto a
H:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+102)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	goto a
G:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d)+100)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	goto a
F:
	w = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != -1 {
		goto a
	}
	i = -55
	goto c
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>13) & 1
	goto a
C:
	if f&128 != 0 {
		goto T
	}
	v = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>7) & 1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>10) & 1
	goto a
Q:
	u = *(*int32)(unsafe.Add(a, uint32(d)+76))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != -1 {
		goto a
	}
	i = -55
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>11) & 1
	goto a
O:
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(f)>>22) & 1
	goto a
P:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y<<3 + 88
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = (d + 20) & (f << 25 >> 31)
	goto a
w:
	if f&16 != 0 {
		goto V
	}
	t = 0
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	goto a
x:
	if f&16 != 0 {
		goto X
	}
	s = int32(uint32(f)>>8) & 2
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	goto a
R:
	W = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	goto a
M:
	r = *(*int32)(unsafe.Add(a, uint32(d)+84))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != -1 {
		goto a
	}
	i = -55
	goto c
v:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+104)))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	goto a
u:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(d)+96)))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	goto a
t:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+106)))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	goto a
s:
	S = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	goto a
r:
	R = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	goto a
X:
	s = 1
	goto Y
V:
	X = *(*int32)(unsafe.Add(a, uint32(d)+88))
	t = X
	goto W
T:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+92))
	v = Z
	goto U
i:
	if e == 0 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ag != 1346589253 {
		goto aa
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if g&1 == 0 {
		goto ab
	}
	switch int32(18) {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8:
		goto ak
	case 9:
		goto al
	case 10:
		goto am
	case 11:
		goto an
	case 12:
		goto ao
	case 13:
		goto ap
	case 14:
		goto aq
	case 15:
		goto ar
	case 16:
		goto as
	case 17:
		goto at
	case 18:
		goto au
	case 19:
		goto av
	case 20:
		goto aw
	case 21:
		goto ax
	case 22:
		goto ay
	case 23:
		goto az
	case 24:
		goto aA
	case 25:
		goto aB
	case 26:
		goto aC
	default:
		E = -34
	}
aD:
	j = E
	goto d
Z:
	j = -51
	goto d
aa:
	j = -31
	goto d
ab:
	j = -32
	goto d
b:
	E = 0
	goto aD
ay:
	av = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto b
aw:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(e)+98)))
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 112
	goto b
at:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(e)+110)))
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	goto b
au:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(e)+108)))
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	goto b
as:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(e)+102)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	goto b
ar:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+100)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	goto b
aq:
	D = *(*int32)(unsafe.Add(a, uint32(e)+80))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != -1 {
		goto b
	}
	j = -55
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>13) & 1
	goto b
an:
	if g&128 != 0 {
		goto aE
	}
	C = 0
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>7) & 1
	goto b
am:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>10) & 1
	goto b
aB:
	B = *(*int32)(unsafe.Add(a, uint32(e)+76))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != -1 {
		goto b
	}
	j = -55
	goto d
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>11) & 1
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32(g)>>22) & 1
	goto b
aA:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ao<<3 + 88
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = (e + 20) & (g << 25 >> 31)
	goto b
ah:
	if g&16 != 0 {
		goto aG
	}
	A = 0
aH:
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	goto b
ai:
	if g&16 != 0 {
		goto aI
	}
	z = int32(uint32(g)>>8) & 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	goto b
aC:
	am = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	goto b
ax:
	y = *(*int32)(unsafe.Add(a, uint32(e)+84))
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != -1 {
		goto b
	}
	j = -55
	goto d
ag:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(e)+104)))
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	goto b
af:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+96)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	goto b
ae:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+106)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	goto b
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	goto b
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	goto b
aI:
	z = 1
	goto aJ
aG:
	an = *(*int32)(unsafe.Add(a, uint32(e)+88))
	A = an
	goto aH
aE:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+92))
	C = ap
	goto aF
j:
	if i < k {
		goto aK
	}
	F = j
aL:
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	Fn8924(m, 0, 2, 8954820, h)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto e
	}
	p = 0
	goto n
aK:
	F = i
	goto aL
e:
	return 0
l:
	base.MemoryCopy(m, J, I, l)
	goto m
}
func Fn724(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, j, u, v, c, w, x, k, y, b, l, z, n, A, d, e int32
	var o, p, f, B, C, D, E, F, g, h, q, r, G, H, I, i int32
	var s, J, K, L int32
	t = m.G0
	j = t - 16
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c-12)))
	if w != 0 {
		goto d
	}
e:
	k = 0
	Fn11869(m, k, 8915167, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = j + 16
	return
c:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto b
	}
a:
	return
f:
	b = *(*int32)(unsafe.Add(a, uint32(c-16)))
	if b == 0 {
		goto g
	}
	n = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	if 0 < n {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if G != 0 {
		goto j
	}
k:
	i = c - 4
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if x != 0 {
		goto f
	}
	goto e
g:
	l = 0
	Fn11869(m, l, 8915007, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d = 16
	e = A
	o = 0
	p = n
n:
	f = d + e
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if B&144 == 0 {
		goto o
	}
p:
	Fn19982(m, f-16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = int32(*(*int16)(unsafe.Add(a, uint32(b)+16)))
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = F
	h = E
q:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(d+g))) = uint16(q)
	r = o + q
	if r < h {
		d = d + 40
		e = g
		o = r
		p = h
		goto n
	}
	goto i
o:
	C = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if C == 0 {
		g = e
		h = p
		goto q
	}
	goto p
j:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b)+152)))
	I = H&65532 | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+152)) = uint16(I)
	goto k
l:
	Fn11312(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9482(m, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto m
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var C, D, E, c, l, F, f, g, n, o, p, q, r, s, h, G int32
	var t, b, i, u, H, I, J, K, L, N, O, j, P, v, Q, R int32
	var d, k, S, T, w, U, e, x, V, y, z, W, X, A, B int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C != 0 {
		goto f
	}
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 0 {
		goto g
	}
	h = c
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if G != 0 {
		goto i
	}
	t = h
j:
	b = t
c:
	if l5 != 0 {
		goto k
	}
	if b == 0 {
		goto d
	}
l:
	j = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(l4)))
	v = Fn897(m, l0, b, l2, P)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if v != 0 {
		goto m
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	w = S + T
	U = int32(*(*uint8)(unsafe.Add(a, uint32(w+k-1))))
	if U != 0 {
		goto b
	}
	e = k - 1
n:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	x = e - 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	if V != 0 {
		goto b
	}
	if e != 0 {
		e = x
		goto n
	}
b:
	if j != 0 {
		goto o
	}
p:
	return 0
f:
	if l6 != 0 {
		goto q
	}
	Fn9533(m, 1, 8450525, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return -1
q:
	Fn11873(m, 8450525, 0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return -1
	}
a:
	return 0
g:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = c
	g = F
	n = l
r:
	if 214748364 < f {
		b = c
		goto c
	}
	o = f * 10
	p = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if p^2147483647 < o {
		b = c
		goto c
	}
	q = 1
	r = o + p
	s = n - q
	if s != 0 {
		f = r
		g = g + q
		n = s
		goto r
	}
	h = r
	goto h
i:
	t = 0 - h
	goto j
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(J) <= 1 {
		goto s
	}
t:
	if l6 != 0 {
		goto u
	}
	Fn9533(m, 1, 8843530, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return -1
v:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	goto d
k:
	if 0 < b {
		goto w
	}
	if 0 <= b {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l3 + 10
	if uint32(l3) < 2147483638 {
		j = 1
		goto e
	}
	Fn11873(m, 8843552, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return -1
w:
	i = l3 * b
	*(*int32)(unsafe.Add(a, uint32(l4))) = i
	u = 0
	if base.B2i32(uint32(l3) <= uint32(i))&base.B2i32(u <= i) != 0 {
		j = u
		goto e
	}
	Fn11873(m, 8843552, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return -1
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if L == 0 {
		goto l
	}
	goto t
u:
	Fn11873(m, 8843530, 0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return -1
m:
	Fn847(m, v, l6^1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return -1
o:
	y = *(*int32)(unsafe.Add(a, uint32(l4)))
	z = 10
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	A = y - X
	if uint32(z) <= uint32(A) {
		goto x
	}
	B = A
y:
	*(*int32)(unsafe.Add(a, uint32(l4))) = y - B
	goto p
x:
	B = z
	goto y
}
func Fn993(m *base.Module, l0 int32) {
	a := m.M
	var i, j, k, l, n, o, p, q, c, g, r, f, d, s, e, h int32
	var t, u int32
	var b int64
	i = Fn9493(m, 1, 100)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = i
	k = Fn9493(m, 1, 56)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	n = Fn9493(m, 1, 56)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	p = Fn9493(m, 1, 48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+140)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = b
	g = Fn9457(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+460)) = g
	f = 0
	base.MemoryFill(m, l0+192, f, int32(264))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 633
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	e = s + 28
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 634
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	Fn11252(m, t+56, 4, 635, 0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+472)) = 0
		return
	}
a:
	return
}
func Fn1007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, o, A, d, B, e, b, C, j, f, D, p, E, k int32
	var l, q, r, s, g, t, h, u, F, i, G, H, c, I, J, K int32
	var v, L, N, n, O, P, Q, R, S, T, w, U, V int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 1 {
		goto g
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto h
	}
	n = b
i:
	if n == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, P+16, 0, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
b:
	V = m.G0
	m.G0 = V + 32
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = 1
	Fn9524(m, o, o)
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
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
c:
	Fn9978(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	w = 0
	Fn8924(m, w, 2, 8834655, w)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R&-1008 != 0 {
		goto c
	}
	Fn11207(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		i = j
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		i = j
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if D&1 != 0 {
		goto m
	}
	s = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == b)
	if g == b {
		h = t
		goto d
	}
	if g != 0 {
		s = g
		goto n
	}
	h = t
d:
	u = h
o:
	if u == 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	i = F
e:
	G = *(*int32)(unsafe.Add(a, uint32(i)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c = m.T0[H].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	if J == 0 {
		goto k
	}
	if c == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	v = K - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto l
	}
	Fn11591(m, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
p:
	N = *(*int32)(unsafe.Add(a, _consts[14]))
	n = N
	goto i
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = E
	l = p - 1
r:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto r
	}
	h = r
	goto d
q:
	u = 0
	goto o
j:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, q, r, n, s, t, u, v, w, b, x, c, d, g, h, y int32
	var o, z, A, B, C, i, D, E, p, e, F, G, H, I, j, k int32
	var J, K, L, l, N, O int32
	_ = u
	f = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < f {
		goto d
	}
	n = l0 - -64
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if s == 0 {
		goto e
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(n)))
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	O = m.G0
	m.G0 = O + 32
	return 0
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[15]))
	u = Fn9569(m, n, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = w - 72
	x = m.G0
	c = x - 16
	m.G0 = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y + o
	z = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z + o
	Fn11252(m, b, d, d, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	i = Fn12483(m, C, 8513853, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if i != 0 {
		goto g
	}
h:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(p)
	j = p
	k = f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+15)))
	if J == 1 {
		goto i
	}
c:
	m.G0 = c + 16
	goto f
a:
	return 0
j:
	e = Fn398(m, i, c+15)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	Fn1578(m, b, e, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9494(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = e
	k = H
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if E != 0 {
		goto j
	}
	goto h
k:
	j = 0
	k = f
	goto b
i:
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[K].(func(*base.Module, int32))(m, j)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, s, t, u, e, h, v, w, x, y, z, A, d, B, C int32
	var i, j, k, D, E, f, l, F, n, G, H, o, p, q, I, g int32
	var r int32
	c = m.G0
	b = c + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -12
	t = Fn9560(m, s, 8990402, c+-48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if h == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = Fn12483(m, y, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if i != 0 {
		goto g
	}
h:
	k = 9908232
i:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+9)))
	Fn1201(m, 8, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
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
	f = *(*int32)(unsafe.Add(a, uint32(e-12)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+47)))
	if F == 1 {
		goto k
	}
	if l != 2 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Fn12556(m, G, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
l:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = o
c:
	if f == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = 2
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if I == q {
		goto m
	}
	g = 3
n:
	if uint32(g) < uint32(p) {
		goto o
	}
	r = g
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = r
	goto b
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if C != 16 {
		goto j
	}
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j != 0 {
		k = j
		goto i
	}
	goto h
k:
	n = 2
	if l != n {
		o = n
		goto l
	}
	goto c
m:
	g = q
	goto n
o:
	r = p
	goto p
}
func Fn1361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, l, j, n, f, o, c, w, k, p, q, x, r, s, y int32
	var z, A, d, B, t, C, g, h, u, i, D, E, v int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn27955(m, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if j == 0 {
		goto a
	}
	n = 1
	f = Fn27955(m, j)
	a = m.M
	o = f + n
	c = Fn9488(m, n, b, o&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	k = b + o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = c + 16
	if f != 0 {
		goto e
	}
f:
	q = f + p
	x = 58
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(x)
	r = b + 1
	if r == 0 {
		goto g
	}
	base.MemoryCopy(m, q+1, e, r)
	g = c
	h = k
c:
	if l1 != 0 {
		goto h
	}
i:
	return g
a:
	if b == 1 {
		goto j
	}
	d = Fn9485(m, b&-8+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	t = d + 16
	if b != 0 {
		goto k
	}
l:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(C)
	g = d
	h = b
	goto c
b:
	return 0
e:
	base.MemoryCopy(m, p, j, f)
	goto f
g:
	g = c
	h = k
	goto c
j:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if l1 == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[18])))
		return A
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[17]))))
	z = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[18])))
	return z
k:
	base.MemoryCopy(m, t, e, b)
	goto l
h:
	u = g + 16
	if h != 0 {
		goto m
	}
d:
	goto i
m:
	i = u
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[17]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(E)
	v = i + 1
	if uint32(v) < uint32(u+h) {
		i = v
		goto n
	}
	goto d
	goto d
}
func Fn1763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, l, n, o, d, p, q, h, i, r, s, t, u, v int32
	var w, f, x, j, y, z, A, B, g, C, D, E, e int32
	c = 0
	if l0 == c {
		goto e
	}
	k = m.G0
	b = k - 320
	m.G0 = b
	base.MemoryFill(m, b+176, int32(0), int32(144))
	l = Fn1750(m, l0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		e = c
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	d = Fn9485(m, o+129)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		e = c
		goto b
	}
	q = m.G0
	h = 192
	i = q - h
	m.G0 = i
	m.G0 = i + h
	*(*int32)(unsafe.Add(a, _consts[19])) = 0
	r = Fn9242(m, l1, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if 0 <= r {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if t&2 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn1744(m, l0, u, 9259641, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = c
d:
	Fn9438(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == 0 {
		e = c
		goto b
	}
	D = Fn1751(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = D
b:
	m.G0 = b + 320
	return e
e:
	return 0
a:
	return 0
c:
	base.MemoryCopy(m, b+176, b+32, int32(144))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	f = Fn9235(m, l1, d, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f < 0 {
		goto f
	}
	base.MemoryFill(m, f+d, int32(0), int32(129))
	A = Fn1749(m, l0, l1, b+176, d, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	g = base.B2i32(A != -1)
	goto d
f:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn1744(m, l0, y, 9260451, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = j
	goto d
}
func Fn2095(m *base.Module, l0 int32) {
	a := m.M
	var o, b, G, H, I, p, c, h, q, r, d, e, s, J, K, t int32
	var u, v, w, L, i, x, y, N, z, f, j, O, A, g, k, B int32
	var P, Q, l, C, D, R, n, E, F int32
	o = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if G != 0 {
		if b <= 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
			p = b
			c = H
			h = o
			for {
				if 2 <= c {
					q = 2
					r = *(*int32)(unsafe.Add(a, uint32(I+h<<(uint(q)%32))))
					d = r
					e = r + c<<(uint(q)%32) - 4
					s = 0
					for {
						J = *(*int32)(unsafe.Add(a, uint32(d)))
						K = *(*int32)(unsafe.Add(a, uint32(e)))
						*(*int32)(unsafe.Add(a, uint32(d))) = K
						*(*int32)(unsafe.Add(a, uint32(e))) = J
						t = 4
						u = 1
						v = s + u
						w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if v < w>>(uint(u)%32) {
							d = d + t
							e = e - t
							s = v
							continue
						}
						break
						break
					}
					L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					i = L
					x = w
				} else {
					i = p
					x = c
				}
				y = h + 1
				if y < i {
					p = i
					c = x
					h = y
					continue
				}
				break
				break
			}
		}
	} else {
		if b <= 0 {
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			z = b
			f = N
			j = o
			for {
				if 2 <= f {
					O = *(*int32)(unsafe.Add(a, uint32(l0)))
					A = *(*int32)(unsafe.Add(a, uint32(O+j<<2)))
					g = A + f - 1
					k = 0
					for {
						B = k + A
						P = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
						Q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
						*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Q)
						*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(P)
						l = 1
						C = k + l
						D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if C < D>>(uint(l)%32) {
							g = g - l
							k = C
							continue
						}
						break
						break
					}
					R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					n = R
					E = D
				} else {
					n = z
					E = f
				}
				F = j + 1
				if F < n {
					z = n
					f = E
					j = F
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn2096(m *base.Module, l0 int32) {
	a := m.M
	var d, e, ak, al, B, o, p, f, q, C, am, an, D, b, E, F int32
	var ao, ap, aq, ar, G, H, as, r, I, J, at, au, K, s, g, L int32
	var c, N, t, av, O, aw, ax, ay, az, aA, aB, aC, P, Q, aD, u int32
	var R, S, aE, h, aF, aG, aH, T, i, v, U, V, j, k, W, aI int32
	var aJ, X, Y, Z, aa, aK, w, ab, ac, aL, ad, l, x, aM, ae, n int32
	var y, af, aN, aO, z, ag, ah, aP, A, ai, aj int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if ak != 0 {
		if e < 2 {
		} else {
			al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
			o = e
			p = al
			f = d
			for {
				if 0 < p {
					q = 2
					C = B + (f^-1)<<(uint(q)%32)
					am = *(*int32)(unsafe.Add(a, uint32(C+o<<(uint(q)%32))))
					an = *(*int32)(unsafe.Add(a, uint32(B+f<<(uint(q)%32))))
					D = 0
					b = D
					E = D
					for {
						F = b + an
						ao = *(*int32)(unsafe.Add(a, uint32(F)))
						ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						aq = *(*int32)(unsafe.Add(a, uint32(C+ap<<2)))
						ar = *(*int32)(unsafe.Add(a, uint32(aq+b)))
						*(*int32)(unsafe.Add(a, uint32(F))) = ar
						*(*int32)(unsafe.Add(a, uint32(b+am))) = ao
						G = E + 1
						H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if G < H {
							b = b + 4
							E = G
							continue
						}
						break
						break
					}
					as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					r = as
					I = H
				} else {
					r = o
					I = p
				}
				J = f + 1
				at = base.I32_div_s(r, int32(2))
				if J < at {
					o = r
					p = I
					f = J
					continue
				}
				break
				break
			}
		}
	} else {
		if e < 2 {
		} else {
			au = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			K = e
			s = au
			g = d
			for {
				if 0 < s {
					L = (g ^ -1) << 2
					c = 0
					for {
						N = *(*int32)(unsafe.Add(a, uint32(l0)))
						t = 2
						av = *(*int32)(unsafe.Add(a, uint32(N+g<<(uint(t)%32))))
						O = av + c
						aw = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
						ax = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						ay = *(*int32)(unsafe.Add(a, uint32(N+ax<<(uint(t)%32)+L)))
						az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+c))))
						*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(az)
						aA = *(*int32)(unsafe.Add(a, uint32(l0)))
						aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
						aC = *(*int32)(unsafe.Add(a, uint32(aA+aB<<(uint(t)%32)+L)))
						*(*uint8)(unsafe.Add(a, uint32(aC+c))) = uint8(aw)
						P = c + 1
						Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if P < Q {
							c = P
							continue
						}
						break
						break
					}
					aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					u = aD
					R = Q
				} else {
					u = K
					R = s
				}
				S = g + 1
				aE = base.I32_div_s(u, int32(2))
				if S < aE {
					K = u
					s = R
					g = S
					continue
				}
				break
				break
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[20])))
	if aF != 0 {
		if h <= 0 {
		} else {
			aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
			T = h
			i = aG
			v = d
			for {
				if 2 <= i {
					U = 2
					V = *(*int32)(unsafe.Add(a, uint32(aH+v<<(uint(U)%32))))
					j = V
					k = V + i<<(uint(U)%32) - 4
					W = 0
					for {
						aI = *(*int32)(unsafe.Add(a, uint32(j)))
						aJ = *(*int32)(unsafe.Add(a, uint32(k)))
						*(*int32)(unsafe.Add(a, uint32(j))) = aJ
						*(*int32)(unsafe.Add(a, uint32(k))) = aI
						X = 4
						Y = 1
						Z = W + Y
						aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if Z < aa>>(uint(Y)%32) {
							j = j + X
							k = k - X
							W = Z
							continue
						}
						break
						break
					}
					aK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					w = aK
					ab = aa
				} else {
					w = T
					ab = i
				}
				ac = v + 1
				if ac < w {
					T = w
					i = ab
					v = ac
					continue
				}
				break
				break
			}
		}
	} else {
		if h <= 0 {
		} else {
			aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			ad = h
			l = aL
			x = d
			for {
				if 2 <= l {
					aM = *(*int32)(unsafe.Add(a, uint32(l0)))
					ae = *(*int32)(unsafe.Add(a, uint32(aM+x<<2)))
					n = ae + l - 1
					y = 0
					for {
						af = y + ae
						aN = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
						aO = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
						*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(aO)
						*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aN)
						z = 1
						ag = y + z
						ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
						if ag < ah>>(uint(z)%32) {
							n = n - z
							y = ag
							continue
						}
						break
						break
					}
					aP = *(*int32)(unsafe.Add(a, uint32(l0)+8))
					A = aP
					ai = ah
				} else {
					A = ad
					ai = l
				}
				aj = x + 1
				if aj < A {
					ad = A
					l = ai
					x = aj
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn2304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, F, e, G, H, n, o, I, p, f, J, K, q, r, L int32
	var g, N, s, t, u, v, w, O, c, x, y, P, Q, h, i, R int32
	var z, A, j, k, l, B, C, D, E, S int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d-5) <= 4294967292 {
		goto g
	}
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto h
	}
	n = 1
	o = Fn9542(m, e, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		z = e
		A = n
		goto c
	}
	p = o
i:
	f = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto j
	}
	q = 2
	r = Fn9542(m, f, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		z = f
		A = q
		goto c
	}
	g = r
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 2 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s == 3 {
		c = 1
		goto d
	}
	t = 2
	if s != t {
		goto m
	}
	c = 0
d:
	x = 4
	if d != x {
		h = c
		i = 0
		goto e
	}
	y = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P != 7 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	h = c
	i = Q
e:
	Fn2305(m, l1, p, g+16, N, h, 0, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
f:
	Fn9525(m, E, D, 0, C, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	Fn9524(m, 2, 4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		B = b
		C = b
		D = b
		E = 1
		goto f
	}
a:
	return
b:
	B = j
	C = k
	D = l
	E = 9
	goto f
c:
	j = z
	k = 4
	l = A
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	p = H
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	goto k
l:
	h = b
	i = 0
	goto e
m:
	u = 3
	v = l0 + 80
	w = Fn9545(m, v, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 2 {
		j = v
		k = t
		l = u
		goto b
	}
	c = base.B2i32(w != 0)
	goto d
n:
	j = y
	k = 6
	l = x
	goto b
}
func Fn2306(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, F, e, G, H, n, o, I, p, f, J, K, q, r, L int32
	var g, N, s, t, u, v, w, O, c, x, y, P, Q, h, i, R int32
	var z, A, j, k, l, B, C, D, E, S int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d-5) <= 4294967292 {
		goto g
	}
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto h
	}
	n = 1
	o = Fn9542(m, e, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if o == 0 {
		z = e
		A = n
		goto c
	}
	p = o
i:
	f = l0 - -64
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if J == 6 {
		goto j
	}
	q = 2
	r = Fn9542(m, f, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if r == 0 {
		z = f
		A = q
		goto c
	}
	g = r
k:
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 2 {
		goto l
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if s == 3 {
		c = 1
		goto d
	}
	t = 2
	if s != t {
		goto m
	}
	c = 0
d:
	x = 4
	if d != x {
		h = c
		i = b
		goto e
	}
	y = l0 + 96
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+104)))
	if P != 7 {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	h = c
	i = Q
e:
	Fn2305(m, l1, p, g+16, N, h, 1, i)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
f:
	Fn9525(m, E, D, 0, C, B)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
g:
	Fn9524(m, 2, 4)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		B = b
		C = b
		D = b
		E = 1
		goto f
	}
a:
	return
b:
	B = j
	C = k
	D = l
	E = 9
	goto f
c:
	j = z
	k = 4
	l = A
	goto b
h:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	p = H
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	g = K
	goto k
l:
	h = b
	i = b
	goto e
m:
	u = 3
	v = l0 + 80
	w = Fn9545(m, v, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if w == 2 {
		j = v
		k = t
		l = u
		goto b
	}
	c = base.B2i32(w != 0)
	goto d
n:
	j = y
	k = 6
	l = x
	goto b
}
func Fn2346(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, y, z, A, e, f, g, n, h, B, i, C, j, D, k int32
	var o, E, l, p, q, F, G, r, s, t, u, v, H, w, I, J int32
	var K, x, d int32
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -12
	z = Fn9560(m, y, 9286854, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != -1 {
		goto f
	}
g:
	m.G0 = b - -64
	return
a:
	return
f:
	e = 2
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		d = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if n == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(F) < 64 {
		r = n
		s = f
		t = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 64
	Fn8924(m, 0, 2, 8518105, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = e
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	goto g
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	v = 16
	H = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = Fn2345(m, c+-20, u+v, H, s+v, t, 0, r, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2340(m, w, 20812000, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if w != 0 {
		d = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if x == -1 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	d = 4
	goto b
h:
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	if h != 0 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if i != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, _consts[24]))
	if j != 0 {
		goto m
	}
d:
	k = 9164328
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+48))
	E = *(*int32)(unsafe.Add(a, uint32(o)+12))
	l = k
	p = o
	q = E
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	r = l
	s = p
	t = q
	goto c
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if B != 0 {
		l = h
		p = f
		q = g
		goto n
	}
	goto j
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C != 0 {
		k = i
		goto e
	}
	goto l
m:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D != 0 {
		k = j
		goto e
	}
	goto d
	goto d
}
func Fn2372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, g, q, b, r, s, t, i, u, v, w, j, x, c, d, y int32
	var k, z, e, l, A, n, B, C, D, h, f, E, F, o, G int32
	p = m.G0
	g = p - 16
	m.G0 = g
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	return
f:
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	if q != 0 {
		goto h
	}
	c = Fn27955(m, l1)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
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
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(z)
	e = d
b:
	if l0 != 0 {
		h = l0
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[26]))
	if l != 0 {
		goto k
	}
e:
	n = 25536356
	B = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if B != 1 {
		h = n
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[28]))
	Fn10002(m, C, e, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = n
d:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	o = F - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn9438(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	goto g
h:
	b = Fn10019(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = Fn27955(m, l1)
	a = m.M
	i = Fn11779(m, b+16, s, 9297485, 4, l1, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		e = i
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	j = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		e = i
		goto b
	}
	Fn9438(m, b)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		e = i
		goto b
	}
a:
	return
i:
	base.MemoryCopy(m, k, l1, c)
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	Fn8924(m, 0, l, 8580213, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, q, b, f, g, r, s, t, u, h, v, w, x, y, i, z int32
	var A, c, j, B, k, l, C, n, o, D, d, E, F, p, G, H int32
	var I, J, K int32
	e = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2371(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if t == 8 {
		goto c
	}
	h = 0
d:
	v = Fn9561(m, s, h, 8719011, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(x) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	j = c - 16
	Fn2371(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if k == 0 {
		goto f
	}
	n = 1
	o = k + f>>(uint(n)%32)
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	d = c - 12
	if f&n != 0 {
		goto g
	}
	p = g
h:
	G = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, o, D, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, _consts[30])) = I
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
b:
	m.G0 = b + 32
	return
a:
	return
c:
	h = l1 + 16
	goto d
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if y == 8 {
		goto j
	}
	i = 2
k:
	Fn9533(m, i, 8888814, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	i = 1
	goto k
f:
	l = 0
	Fn11869(m, l, 8621991, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(E+g)))
	p = F
	goto h
i:
	Fn2379(m, j, 8923226)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
}
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, q, b, e, f, r, s, t, u, g, v, w, x, y, h, z int32
	var A, c, i, B, j, k, C, l, n, D, E, F, o, G, H, p int32
	var I, J, K int32
	d = 0
	q = m.G0
	b = q - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	Fn2371(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	if t == 8 {
		goto c
	}
	g = 0
d:
	v = Fn9561(m, s, g, 8719011, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 24 <= uint32(x) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	c = *(*int32)(unsafe.Add(a, uint32(A)))
	i = c - 16
	Fn2371(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if j == 0 {
		goto f
	}
	l = 1
	n = j + e>>(uint(l)%32)
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if e&l != 0 {
		goto g
	}
	o = f
h:
	G = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, D)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = c - 12
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, _consts[30])) = I
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if 0 < J {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
b:
	m.G0 = b + 32
	return
a:
	return
c:
	g = l1 + 16
	goto d
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	if y == 8 {
		goto j
	}
	h = 2
k:
	Fn9533(m, h, 8888814, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	h = 1
	goto k
f:
	k = 0
	Fn11869(m, k, 8621991, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
g:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(E+f)))
	o = F
	goto h
i:
	Fn2379(m, i, 8923226)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 2
	goto b
}
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, h, c, p, i, q, r, s, t, u, v, j, w, k, f int32
	var x, y, l, z, g, n, o, A, B, d int32
	e = m.G0
	b = e + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	c = Fn9485(m, l4&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if l4 != 0 {
		goto c
	}
d:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(i+l4))) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e + -16
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	r = Fn10030(m, l0, l0+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto e
	}
	Fn11796(m, e+-16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if y == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	g = 1
	n = z - g
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		d = g
		goto b
	}
	o = g
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9438(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = o
b:
	m.G0 = b - -64
	return d
a:
	return 0
c:
	base.MemoryCopy(m, i, l3, l4)
	goto d
e:
	*(*int32)(unsafe.Add(a, _consts[30])) = 5
	Fn2372(m, 0, 8925200)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11796(m, e+-16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if v == 0 {
		d = 0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	f = 0
	if k == f {
		o = f
		goto g
	}
	d = f
	goto b
f:
	d = 1
	goto b
}
func Fn2953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, u, v, i, w, j, c, x, y, k, l, d, n, z, A int32
	var o, B, p, e, C, D, q, r, s, t, f, E, F, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(l1) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(b) < uint32(z) {
		goto e
	}
	if 4294967263 < uint32(b) {
		goto f
	}
	o = 2
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = b + 32
	e = Fn3530(m, B, p<<(uint(o)%32))
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = D
	r = e
g:
	s = (q - l1) << 2
	if s != 0 {
		goto h
	}
i:
	f = 1
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(E+l1<<2))) = l2
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F + f
	g = 0
b:
	return g
d:
	h = l1 - b
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l1) < uint32(u) {
		goto j
	}
	if uint32(-2-h) < uint32(b) {
		goto k
	}
	i = 2
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = l1 + 1
	c = Fn3530(m, w, j<<(uint(i)%32))
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if c == 0 {
		g = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = y
	l = c
l:
	d = h + 1
	n = d << 2
	if n == 0 {
		f = d
		goto c
	}
	base.MemoryFill(m, l+k<<2, int32(0), n)
	f = d
	goto c
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = b
	l = v
	goto l
k:
	return 2
a:
	return 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = b
	r = A
	goto g
f:
	return 2
h:
	t = r + l1<<2
	base.MemoryCopy(m, t+4, t, s)
	goto i
}
func Fn3090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, l, p, q, r, s, C, D, E, F, t, G, H, I, h, n int32
	var u, v, i, j, e, J, w, x, f, K, o, y, z, d, c, A int32
	var b, g, L, N, B int32
	var O float64
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch k - 43 {
	case 0, 2:
		goto i
	default:
	}
	if uint32((k-48)&255) < 10 {
		goto f
	}
	q = k
	r = l2
j:
	if q&255 != 46 {
		goto c
	}
	s = r + 1
	if uint32(l3) <= uint32(s) {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if 9 < uint32((C-48)&255) {
		goto c
	}
f:
	D = Fn3087(m, l0, l1, l2+1, l3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto g
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(F)
	O = *(*float64)(unsafe.Add(a, uint32(l1)+16))
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(O)
	return D
c:
	t = l2 + 3
	if uint32(l3) < uint32(t) {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if G != 45 {
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if H != 62 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 17
	return t
i:
	l = l2 + 1
	if uint32(l3) <= uint32(l) {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if 10 <= uint32((p-48)&255) {
		q = p
		r = l
		goto j
	}
	goto f
g:
	return 0
d:
	I = m.G0
	h = I - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	if uint32(l3) <= uint32(l2) {
		goto k
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	u = base.I32_extend8_s(n)
	if 0 <= u {
		goto l
	}
	d = 1
	c = Fn3078(m, h+12, l3)
	a = m.M
	if c == 2097151 {
		b = d
		goto a
	}
	if uint32(c) <= 12271 {
		goto m
	}
	if uint32(c) < 12289 {
		goto b
	}
	if uint32(c) <= 64975 {
		goto n
	}
	if uint32(c) < 65008 {
		goto b
	}
	if uint32(c) < 65534 {
		b = d
		goto a
	}
	if uint32(c-65536) < 1048576 {
		b = d
		goto a
	}
b:
	A = c - 8204
	if 53 <= uint32(A) {
		goto o
	}
	b = base.I32_wrap_i64(int64(base.Ui64(int64(6755399441055747)) >> (uint(base.I64_extend_i32_u(A)) % 64)))
a:
	m.G0 = h + 16
	if b&1 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 45
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	B = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = B
	return l2 + B
k:
	b = 0
	goto a
l:
	if n != 92 {
		goto q
	}
	o = 1
	y = l2 + o
	if uint32(l3) <= uint32(y) {
		b = o
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 14 <= uint32(z) {
		b = o
		goto a
	}
	b = int32(base.Ui32(int32(3071)) >> (uint(z) % 32))
	goto a
q:
	if n != 45 {
		f = u
		goto e
	}
	v = l2 + 1
	if uint32(l3) <= uint32(v) {
		goto r
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	j = base.I32_extend8_s(i)
	if j < 0 {
		f = j
		goto e
	}
	if j == 45 {
		goto s
	}
	e = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))))
	if J == e {
		b = e
		goto a
	}
	if i == 0 {
		b = e
		goto a
	}
	if i != 92 {
		f = j
		goto e
	}
	w = l2 + 2
	if uint32(l3) <= uint32(w) {
		b = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if 13 < uint32(x) {
		b = e
		goto a
	}
	if int32(1)<<(uint(x)%32)&13312 == 0 {
		b = e
		goto a
	}
	f = 92
e:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f&255)+uint32(_consts[31]))))
	b = base.B2i32(f == 0) | base.B2i32(K == 1)
	goto a
r:
	b = 0
	goto a
s:
	b = 1
	goto a
m:
	if uint32(c) <= 8191 {
		goto t
	}
	if uint32(c) < 8304 {
		goto b
	}
	if 4294964624 <= uint32(c-11264) {
		goto b
	}
	b = d
	goto a
t:
	if 894 < uint32(c) {
		b = d
		goto a
	}
	if 645 <= uint32(c-248) {
		goto b
	}
	b = d
	goto a
n:
	if 4294960896 <= uint32(c-63744) {
		goto b
	}
	b = d
	goto a
o:
	b = 0
	goto a
p:
	g = Fn3083(m, l0, l1, l2, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto g
	}
	if g == 0 {
		goto u
	}
	if uint32(l3) <= uint32(g) {
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N != 40 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 2
	return g + 1
u:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 1
	return g
}
func Fn3119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, q, r, c, s, k, d, t, f, u, g, v, w, e int32
	var x, h, y, z, A, B, i, C, D, E, F, G, j, l, H, n int32
	var I, J, K, L, N, O int32
	_, _ = J, N
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	b = Fn2982(m, o, 76)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 2
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	c = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l0 == s {
		h = c
		goto d
	}
	if c != 37 {
		goto f
	}
	k = 0
g:
	if 36 < uint32(c) {
		goto h
	}
	d = c*40 + 20860576
i:
	if d == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(t) < 37 {
		h = c
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if 17 <= uint32(f) {
		goto j
	}
	g = d
k:
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	w = *(*int32)(unsafe.Add(a, _consts[32]))
	e = Fn2973(m, v, w, g, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	y = Fn3142(m, b, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if A == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	i = Fn2982(m, B, 8)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	if i == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	F = Fn2997(m, i, D, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3143(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	if n != 0 {
		goto m
	}
e:
	L = *(*int32)(unsafe.Add(a, uint32(l)+84))
	N = Fn2984(m, L, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto c
f:
	k = c
	goto g
h:
	d = k
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	g = u
	goto k
l:
	return b
m:
	I = *(*int32)(unsafe.Add(a, uint32(l)+88))
	J = Fn2984(m, I, n)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, c, j, g, h, k, l, n, i, o, p, q, e, d int32
	_ = j
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = int32(*(*int8)(unsafe.Add(b, uint32(a))))
	c = f & 255
	if 0 <= f {
		goto b
	}
	if c&224 == 192 {
		goto c
	}
	if c&240 == 224 {
		goto d
	}
	if c&248 == 240 {
		goto e
	}
	d = a + 1
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = d
	return 2097151
b:
	j = base.B2i32(l1-a <= 0)
	if l1-a <= 0 {
		goto f
	}
	g = a + 1
g:
	*(*int32)(unsafe.Add(b, uint32(l0))) = g
	if l1-a <= 0 {
		goto h
	}
	h = c
i:
	return h
f:
	g = l1
	goto g
h:
	h = 2097151
	goto i
c:
	if l1-a < 2 {
		d = l1
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + 2
	return c<<6&1984 | k&127
d:
	if l1-a < 3 {
		d = l1
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + 3
	i = 127
	return n&i | (c<<12&61440 | l&i<<6)
e:
	if l1-a < 4 {
		d = l1
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	p = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a)+3)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + 4
	e = 127
	return q&e | (c<<18&1835008 | o&e<<12 | p&e<<6)
}
func Fn3412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, j, d, e, k, b, r, f, s, l, n, g, h, o, c, t int32
	var i, u, p, v int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch q - 45 {
	case 0:
		goto b
	default:
	case 15:
		goto c
	case 17:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2562
	return l1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 2
	return l2
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2554
	return l1
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(n) < uint32(g+1) {
		goto g
	}
	i = g
h:
	u = 60
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(u)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = i + p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2561
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l1
	return l1 + p
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if uint32(j) < uint32(d+1) {
		goto i
	}
	f = d
j:
	s = 45
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s)
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = f + l
	return l1 + l
i:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = j - e + 4097
	b = Fn3530(m, e, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = b + k
	f = b + (d - e)
	goto j
a:
	return 0
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = n - h + 4097
	c = Fn3530(m, h, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c + o
	i = c + (g - h)
	goto h
}
func Fn3680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var S, b, r, c, s, e, f, t, T, u, U, v, g, w, h, x int32
	var y, z, i, j, A, V, B, W, C, k, D, l, E, X, d, F int32
	var G, n, o, H, Y, I, Z, J, p, K, q, L, aa, N, O, P int32
	var Q, ab, ac, ad int32
	var R int64
	S = m.G0
	b = S - 16
	m.G0 = b
	if l1 != 0 {
		goto f
	}
	R = 270582939649
	*(*int64)(unsafe.Add(a, _consts[33])) = R
	*(*int64)(unsafe.Add(a, _consts[34])) = R
a:
	m.G0 = b + 16
	return 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r != 4 {
		d = r
		goto b
	}
	c = l1 + 16
	s = 8817096
	if c == s {
		goto g
	}
	e = c
	f = s
	t = 4
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[35]))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[35]))))
	if u == v {
		goto i
	}
	h = u - v
c:
	if h == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if y != 4 {
		d = y
		goto b
	}
	z = 8750993
	if c == z {
		goto k
	}
	i = c
	j = z
	A = 4
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[35]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[35]))))
	if B == C {
		goto m
	}
	l = B - C
d:
	if l == 0 {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = X
b:
	if d == 6 {
		goto o
	}
	N = d
p:
	O = 1
	*(*int32)(unsafe.Add(a, _consts[34])) = O
	*(*int32)(unsafe.Add(a, _consts[33])) = O
	if N == 0 {
		goto a
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	Q = Fn27940(m, l1+16, b+12, P)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = Q
	*(*int32)(unsafe.Add(a, _consts[37])) = Q
	goto a
g:
	h = 0
	goto c
r:
	h = 0
	goto c
i:
	g = 1
	w = t - g
	if w != 0 {
		e = e + g
		f = f + g
		t = w
		goto h
	}
	goto r
j:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = x
	*(*int32)(unsafe.Add(a, _consts[33])) = x
	goto a
k:
	l = 0
	goto d
s:
	l = 0
	goto d
m:
	k = 1
	D = A - k
	if D != 0 {
		i = i + k
		j = j + k
		A = D
		goto l
	}
	goto s
n:
	E = 2
	*(*int32)(unsafe.Add(a, _consts[34])) = E
	*(*int32)(unsafe.Add(a, _consts[33])) = E
	goto a
o:
	F = l1 + 16
	G = 8392822
	if F == G {
		goto t
	}
	n = F
	o = G
	H = 6
u:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[35]))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[35]))))
	if I == J {
		goto v
	}
	q = I - J
e:
	if q == 0 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = aa
	goto p
t:
	q = 0
	goto e
x:
	q = 0
	goto e
v:
	p = 1
	K = H - p
	if K != 0 {
		n = n + p
		o = o + p
		H = K
		goto u
	}
	goto x
w:
	L = 3
	*(*int32)(unsafe.Add(a, _consts[34])) = L
	*(*int32)(unsafe.Add(a, _consts[33])) = L
	goto a
q:
	return 0
}
func Fn3728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, e, f, c, g, h, i, p, j, q, d, k, l, n int32
	if uint32(l0-10153) <= 184 {
		goto a
	}
	if uint32(l0-10529) <= 171 {
		goto b
	}
	if uint32(l0-10905) <= 156 {
		goto c
	}
	n = 0
d:
	return n
a:
	if base.B2i32(l0 != 10263)&base.B2i32(9 < uint32(l0-10275)) == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[38]))))
	if 57344 < uint32(b) {
		goto f
	}
	e = b
g:
	if 61440 < uint32(b) {
		goto h
	}
	f = e
i:
	return f
e:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[38]))))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return 8419
f:
	e = b | 983040
	goto g
h:
	f = b | 65536
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[39]))))
	if 57344 < uint32(c) {
		goto j
	}
	g = c
k:
	if 61440 < uint32(c) {
		goto l
	}
	h = g
m:
	return h
j:
	g = c | 983040
	goto k
l:
	h = c | 65536
	goto m
c:
	if uint32(l0-11010) <= 9 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[42]))))
	if 57344 < uint32(d) {
		goto o
	}
	k = d
p:
	if 61440 < uint32(d) {
		goto q
	}
	l = k
r:
	n = l
	goto d
n:
	i = l0 << 1
	p = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[40]))))
	j = 127397
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + j
	q = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[41]))))
	return q + j
o:
	k = d | 983040
	goto p
q:
	l = d | 65536
	goto r
}
func Fn3927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, e, j, k, l, n, o, p, q, r, g, s, t, u int32
	var v, w, x, h, i, y, z, A, B, C, D, E, F, G, H, I int32
	var J, b, K int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d != 1 {
		goto c
	}
	if c == 63 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = 63
d:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	b = I
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d
	K = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = K + 1
	return b
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = 0
	switch d - 1 {
	case 0:
		goto d
	case 1:
	case 2:
		goto e
	default:
		b = 0
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l0 != -1 {
		goto f
	}
	F = m.T0[h].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	b = F
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l0 != -1 {
		goto g
	}
	w = m.T0[f].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
	goto a
g:
	e = -1
	j = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 38, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if j < 0 {
		b = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 35, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if n < 0 {
		b = e
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 120, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q < 0 {
		b = e
		goto a
	}
	g = Fn3928(m, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if g < 0 {
		b = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, 59, l1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u >> 31
		goto a
	}
b:
	return 0
f:
	i = -1
	y = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 85, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	if y < 0 {
		b = i
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = m.T0[A].(func(*base.Module, int32, int32) int32)(m, 43, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B < 0 {
		b = i
		goto a
	}
	D = Fn3928(m, l0, l1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	b = D
	goto a
}
func Fn3996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, k, l, n, g, o, p, q, e, f, r, s, t, u, v int32
	var w, x, y, h, z, A, B, i, C, D, j int32
	var d int64
	c = m.G0
	b = c + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[43]))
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
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	f = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(u) <= 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	h = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+88))
	d = m.T0[A].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == -1 {
		goto g
	}
	if uint64(d) <= 2147483646 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	i = Fn11845(m, 0, 8429339, c+-32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if D&64 != 0 {
		goto i
	}
	j = 262
j:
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
	r = *(*int32)(unsafe.Add(a, uint32(e)+16))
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
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(d)
	goto b
i:
	j = 6
	goto j
}
func Fn4054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, d, e, s, t, u, v, w int32
	var x, y, h, i, z, A, B, C, D, E, F, f, G, c, H, I int32
	var j, J int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 44
	if n == 8 {
		goto d
	}
	g = 0
e:
	p = Fn9561(m, l, g, 9067766, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	e = *(*int32)(unsafe.Add(a, uint32(d-8)))
	if e == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= 1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z)+104))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
d:
	g = l0 + 16
	goto e
a:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	Fn11869(m, 0, 8914978, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	Fn11869(m, 0, 8893983, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
i:
	c = Fn9493(m, 1, 12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	I = *(*int32)(unsafe.Add(a, _consts[44]))
	j = Fn4117(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(j-8))) = c
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	f = Fn4103(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if f != 0 {
		goto i
	}
	goto c
	goto c
}
func Fn4113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, b, l, u, I, J, n, o, K, v, p, w, g, h, L, x int32
	var N, O, y, q, z, r, i, d, s, P, Q, R, A, S, B, T int32
	var C, D, U, V, e, j, E, W, k, X, F, Y, Z, aa, ab, c int32
	var ac, G, ad, t, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, f int32
	_, _, _ = I, al, aq
	H = m.G0
	b = H - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if l == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u == 0 {
		goto k
	}
	n = u
l:
	o = *(*int32)(unsafe.Add(a, uint32(l)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l)+12))
	v = *(*int32)(unsafe.Add(a, uint32(o+(K|n)<<2)))
	if v == -1 {
		goto m
	}
	p = v + o
	w = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if w == l1 {
		r = p
		goto g
	}
	g = p
	h = w
n:
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if L != n {
		goto d
	}
	if h == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x != N {
		goto d
	}
	O = Fn27942(m, h+16, l1+16, x)
	a = m.M
	if O == 0 {
		r = g
		goto g
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y == -1 {
		goto o
	}
	q = y + o
	z = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if z != l1 {
		g = q
		h = z
		goto n
	}
	r = q
g:
	i = r
h:
	if i == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if P == 0 {
		goto p
	}
	A = l0 - 8
	S = m.G0
	B = S - 16
	m.G0 = B
	T = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if T != 0 {
		goto q
	}
r:
	D = 0
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if U != 0 {
		c = D
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if V == 0 {
		c = D
		goto a
	}
	c = -1
a:
	m.G0 = B + 16
	if c == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ac&33554431 == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ad
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	if G&65280 != 0 {
		goto s
	}
t:
	af = *(*int32)(unsafe.Add(a, _consts[25]))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ai = Fn10065(m, c, b+16, int32(uint32(ah)>>31))
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto b
	}
	if ai != 0 {
		goto u
	}
	Fn11796(m, b+16)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto b
	}
	f = 25636040
c:
	m.G0 = b + 32
	return f
f:
	as = Fn11554(m, l0, l1, l2, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto b
	}
	f = as
	goto c
k:
	I = Fn11765(m, l1)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = J
	goto l
m:
	i = 0
	goto h
o:
	i = 0
	goto h
p:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	Fn11869(m, 0, 9031263, b)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		f = 25636040
		goto c
	}
b:
	return 0
i:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aq = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, A, l2)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	f = l2
	goto c
v:
	e = *(*int32)(unsafe.Add(a, uint32(C)))
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j&14 == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[45]))
	if E == 0 {
		goto w
	}
	k = E
x:
	X = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if X == k {
		goto e
	}
	if j&8 != 0 {
		goto y
	}
z:
	if j&4 != 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	ab = Fn11543(m, aa, k)
	a = m.M
	if ab == 0 {
		goto j
	}
e:
	c = e
	goto a
q:
	C = Fn11323(m, d+88, l1)
	a = m.M
	if C != 0 {
		goto v
	}
	goto r
j:
	c = -1
	goto a
w:
	W = Fn10026(m)
	a = m.M
	k = W
	goto x
y:
	F = Fn11542(m, k, d, l1)
	a = m.M
	if F != 0 {
		goto B
	}
	if j&1 != 0 {
		goto e
	}
	goto z
B:
	c = F
	goto a
A:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if Y != d {
		c = 0
		goto a
	}
	goto j
s:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ae + 1
	goto t
u:
	ak = *(*int32)(unsafe.Add(a, uint32(s)+4))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, A, b+16)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto b
	}
	Fn11796(m, b+16)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	f = l2
	goto c
}
func Fn4340(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, r, c, s, g, t, u, b, e, v, w, h, x, y, z, A int32
	var B, i, d, C, j, D, E, F, G, H, I, J, K, k, L, N int32
	var O, l, n, o, p, q, P int32
	f = 0
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 2 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(u-8)))
	e = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 4 {
		goto f
	}
	h = 1
	x = Fn9548(m, e, c+12, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		n = e
		o = 9
		p = h
		goto b
	}
g:
	z = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(z)
	A = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B != 0 {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto j
	}
	k = 2
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = Fn4329(m, b, L, l0 - -64, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto k
	}
	l = k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
c:
	m.G0 = c + 16
	return
b:
	q = 0
	Fn9525(m, o, p, q, q, n)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
e:
	g = 2
	Fn9524(m, g, g)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		n = f
		o = 1
		p = f
		goto b
	}
a:
	return
f:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	goto g
h:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	j = C - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == i {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if E&-1008 != 0 {
		goto d
	}
	Fn11207(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto i
m:
	Fn11591(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 16
	Fn11869(m, 0, 8893807, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
k:
	l = 3
	goto l
}
func Fn4344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, f, p, q, h, g, r, s, t, u, i, j, b, c, v, k int32
	var w, x, l, d, e, y, n, z int32
	o = m.G0
	f = o - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(h-8)))
	r = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if r == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if i != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	if x == 0 {
		goto f
	}
	l = g + 32
	d = Fn27955(m, l)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(z)
a:
	m.G0 = f + 16
	return
c:
	Fn9523(m)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto a
	}
b:
	return
d:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 16
	Fn11869(m, 0, 8893807, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
e:
	j = i + 8
	b = Fn27955(m, j)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	k = c + 16
	if b != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b+k))) = uint8(w)
	goto a
i:
	base.MemoryCopy(m, k, j, b)
	goto j
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto a
g:
	base.MemoryCopy(m, n, l, d)
	goto h
}
func Fn4388(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, e, l, n, c, g, o, p, q, r, d, s, h, t, b, i int32
	var u, j, v, w, x, y, z, A, B, C, D, E, f, F, G, H int32
	var I, J, K, L, N, O, P int32
	k = m.G0
	e = k - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = c - 24
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 0 {
		goto f
	}
	d = c - 74
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if s&16 != 0 {
		goto g
	}
	b = c - 88
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if u == 0 {
		goto c
	}
	f = c - 80
	F = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(F)
	G = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+40))
	I = m.T0[H].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto h
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	P = O & 65534
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = e + 16
	return
e:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 16
	Fn11869(m, 0, 8893807, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
g:
	h = 0
	Fn11869(m, h, 8759153, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
c:
	j = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+36))
	if A != 0 {
		goto i
	}
j:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	E = D & 65534
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
i:
	B = Fn4387(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto c
	}
	goto j
h:
	K = Fn27948(m, f, 9209722)
	a = m.M
	if K != 0 {
		goto k
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
k:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn4327(m, L, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, f, b, p, q, r, s, t, u, v, g, d, w int32
	var h, x, y, z, A, B, i, C, j, D, E, k, e, F, G, H int32
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(f-8)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(b)+36)) = uint16(t)
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v != 0 {
		goto g
	}
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	i = Fn27141(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
	e = 0
	Fn4465(m, b, e, 7, e, e, 8978074, 1144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn27948(m, b+32, 9209722)
	a = m.M
	if G != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = c + 32
	return
e:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 16
	Fn11869(m, 0, 8893807, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h == g {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y&-1008 != 0 {
		goto d
	}
	Fn11207(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto h
k:
	Fn11591(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	j = Fn11845(m, 0, 8433155, c+16)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	E = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if E&64 != 0 {
		goto l
	}
	k = 262
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	goto b
l:
	k = 6
	goto m
j:
	Fn4327(m, b, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn4827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, z, d, q, r, A, B, f, C, s, t, D, g, h, i, u int32
	var v, w, j, x, k, c, E, l, F, G, H, y, I, J, n, e int32
	var o, K, b int32
	_ = I
	p = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	if l6 != 0 {
		goto f
	}
g:
	if l2 == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = Fn4877(m, l0, l1, l2+16, B, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	if f == 0 {
		goto i
	}
	s = 1
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if D != l1 {
		e = s
		goto d
	}
	g = 0
	if l1 == g {
		k = g
		goto e
	}
	h = t + 16
	i = l0
	u = l1
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if v == w {
		goto k
	}
	k = v - w
e:
	if k != 0 {
		e = s
		goto d
	}
	c = f
l:
	if l3 != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if E != 0 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c)+228)))
	if l&8 != 0 {
		goto a
	}
	if l&64 == 0 {
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if G != 1 {
		goto a
	}
n:
	H = Fn11250(m, c+36, 8629342, 14)
	a = m.M
	if H != 0 {
		goto a
	}
	y = -1
	if l6 == 0 {
		b = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	I = Fn11843(m, l6, 0, 8778519, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	b = y
b:
	m.G0 = d + 16
	return b
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	goto g
d:
	if l5 != 0 {
		goto o
	}
p:
	o = -1
	if base.B2i32(e == 0)|int32(uint32(l4&8)>>3) != 0 {
		b = o
		goto b
	}
	if l6 == 0 {
		b = o
		goto b
	}
	Fn9438(m, l6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	b = o
	goto b
h:
	q = 0
	r = Fn4877(m, l0, l1, q, q, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if r != 0 {
		c = r
		goto l
	}
	e = p
	goto d
c:
	return 0
i:
	e = p
	goto d
k:
	j = 1
	x = u - j
	if x != 0 {
		h = h + j
		i = i + j
		u = x
		goto j
	}
	k = g
	goto e
a:
	n = 0
	if l5 == n {
		b = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	b = n
	goto b
m:
	if l&32 == 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	if F&1 != 0 {
		goto n
	}
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto p
}
func Fn4873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, t, l, n, i, g, u, v, e, w, x, o, y, c, p int32
	var b, q, z, A, B, C, D, h, E, F, G, r, f, H, d, I int32
	var J, K, j int32
	k = Fn4871(m, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if k == 0 {
		goto f
	}
	if l2 != 0 {
		goto g
	}
	b = l0
h:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b)+106)))
	if q&8 != 0 {
		j = 0
		goto d
	}
	if q&256 != 0 {
		goto i
	}
	r = b + 56
j:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	switch l1 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	default:
		d = 0
	}
c:
	if d < f {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I+f < d {
		j = -1
		goto d
	}
	J = Fn9248(m, k, d, 0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	j = J
d:
	return j
a:
	return 0
f:
	return -1
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if t == 0 {
		c = l0
		goto b
	}
	l = l0
	n = l0
o:
	i = 0
	g = Fn4870(m, l)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if g == 0 {
		c = i
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+92))
	if v == 0 {
		goto p
	}
	e = Fn4870(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		c = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if x == 0 {
		goto q
	}
	o = Fn4870(m, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if o != e {
		l = e
		n = o
		goto o
	}
	c = i
b:
	if c != 0 {
		goto r
	}
	p = l0
s:
	b = p
	goto h
p:
	c = g
	goto b
q:
	c = e
	goto b
r:
	p = c
	goto s
i:
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	B = *(*int32)(unsafe.Add(a, uint32(A)+224))
	C = *(*int32)(unsafe.Add(a, uint32(z+B*12)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h = C + D<<3
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
e:
	r = h + 4
	goto j
k:
	d = f
	goto c
l:
	d = f
	goto c
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	d = H + f
	goto c
n:
	return -1
}
func Fn4967(m *base.Module, l0 int32, l1 int64) int64 {
	a := m.M
	var e, k, t, d, f, u, l, n, v, g, o, w, c int64
	var x, b, p, q, h, y, z, A, B, r, i, j, C, D, E, F int32
	var s, G, H int32
	e = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	k = e
d:
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[y].(func(*base.Module, int32, int32))(m, b+16, p)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	if A != 0 {
		c = e
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	d = t<<(uint(base.I64_extend_i32_u(h<<3))%64) | k
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = B + h
	if uint32(r) < 8 {
		h = r
		k = d
		goto d
	}
	if l1 == -1 {
		goto e
	}
	f = l1 + 1
	if f&l1 == 0 {
		goto f
	}
	u = base.I64_rem_u_s(int64(-1), f)
	l = -2 - u
	if uint64(d) <= uint64(l) {
		o = d
		goto c
	}
	i = 1
g:
	j = 0
	n = 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	m.T0[C].(func(*base.Module, int32, int32))(m, b+16, p)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	if E != 0 {
		c = e
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	g = v<<(uint(base.I64_extend_i32_u(j<<3))%64) | n
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = F + j
	if uint32(s) < 8 {
		j = s
		n = g
		goto h
	}
	if uint64(g) <= uint64(l) {
		o = g
		goto c
	}
	if i != 50 {
		i = i + 1
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 50
	G = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn11869(m, G, 8501776, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	c = e
a:
	m.G0 = b + 32
	return c
b:
	return 0
e:
	c = d
	goto a
f:
	c = l1 & d
	goto a
c:
	w = base.I64_rem_u_s(o, f)
	c = w
	goto a
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, u, b, j, v, e, w, x, k, l, y, n, o, p, q, r int32
	var s, z, f, g, h, i, A, c, B, C, D, E, F, G, t int32
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j&-2 != 2 {
		goto f
	}
	e = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto g
	}
	k = 1
	l = Fn9542(m, e, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l != 0 {
		n = l
		goto c
	}
	f = e
	g = k
	h = 4
	i = 9
d:
	Fn9525(m, i, g, 0, h, f)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	t = -1
h:
	m.G0 = b + 16
	return t
b:
	Fn5440(m, b, c|2, 9130042, 4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn5481(m, b, n, l1, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn5478(m, b, l0 - -64, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if c != 0 {
		goto i
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	t = 0
	goto h
j:
	c = base.B2i32(s != 0)
	goto b
k:
	c = 0
	goto b
f:
	Fn9524(m, 2, 3)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		f = d
		g = d
		h = d
		i = 1
		goto d
	}
a:
	return 0
c:
	if j == 2 {
		c = 0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if o == 3 {
		c = 1
		goto b
	}
	p = 2
	if o == p {
		goto k
	}
	q = 3
	r = l0 + 80
	s = Fn9545(m, r, q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if s != 2 {
		goto j
	}
	f = r
	g = q
	h = p
	i = 9
	goto d
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	n = x
	goto c
i:
	Fn5441(m, b, 9016338, 3)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn5429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, c, d, s, g, h, t, u int32
	var v, e, f, w, i, x int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = Fn9560(m, k, 8580241, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+108))
	if o != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = Fn9485(m, e&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 94489280513
	i = f + 16
	if e != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(x)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	p = Fn5473(m, l2, b+12, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = Fn9485(m, c&-8+24)
	a = m.M
	s = m.ExcPending
	if s != 0 {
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
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(h)
	if p == h {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	base.MemoryCopy(m, g, r, c)
	goto h
e:
	base.MemoryCopy(m, i, v, e)
	goto f
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, d, l, n, c, e, o, h, p, q, r, s, g, t int32
	var i, u, v, w, x, y, z, j int32
	_ = x
	k = m.G0
	b = k - 32
	m.G0 = b
	if 0 < l2 {
		goto e
	}
f:
	m.G0 = b + 32
	return
e:
	f = 0
g:
	d = Fn5458(m, l0, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if d == 0 {
		goto h
	}
	switch l3 - 1 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto b
	default:
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 2 <= uint32(c) {
		goto k
	}
	if c == 0 {
		goto l
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	s = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[18])))
	g = s
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if t&64 != 0 {
		goto m
	}
	i = 262
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
o:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = Fn11301(m, w, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn9438(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
p:
	j = f + 1
	if l2 != j {
		f = j
		goto g
	}
	goto f
a:
	return
h:
	Fn9588(m, l1, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto p
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5459(m, l0, d, u, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto o
i:
	if f&1 == 0 {
		goto b
	}
	goto c
j:
	if f&1 == 0 {
		goto c
	}
	goto b
k:
	e = Fn9488(m, c, 1, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	h = e + 16
	if c != 0 {
		goto q
	}
r:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c+h))) = uint8(p)
	g = e
	goto d
q:
	base.MemoryCopy(m, h, d, c)
	goto r
l:
	q = *(*int32)(unsafe.Add(a, _consts[51]))
	g = q
	goto d
m:
	i = 6
	goto n
}
func Fn5535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, b, j, k, l, e, n, o, p, d, q, h, r, f, s, t int32
	var u, v, g, w, x, y, z, A, B, C, D, E, F, G, c int32
	var H int64
	_ = z
	i = m.G0
	b = i - 32
	m.G0 = b
	switch l4 + 559038242 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
	if l4 != 0 {
		goto g
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+158)))
	k = Fn5464(m, l1, l2, 0, j, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
b:
	m.G0 = b + 32
	return c
g:
	F = Fn5537(m, l1, l2, l3, 4163)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto b
f:
	D = Fn5537(m, l1, l2, l3, 4162)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	c = D
	goto b
e:
	B = Fn5463(m, b, l1, l2, l3, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = B
	goto b
d:
	f = Fn5458(m, l2, b+28)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn5459(m, l2, f, t, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn9438(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
i:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if w == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = Fn11301(m, y, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	c = g
	goto b
c:
	e = Fn5458(m, l2, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto k
	}
	d = 0
l:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if q == 0 {
		goto m
	}
	Fn9588(m, l3, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
n:
	c = d - 1
	goto b
a:
	return 0
k:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Fn9438(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = base.B2i32(o == 43)
	goto l
m:
	if d != 0 {
		goto o
	}
	h = 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = h
	goto n
o:
	h = 3
	goto p
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	g = -1
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
	c = g
	goto b
}
func Fn5548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, f, v, w, c, g, h int32
	var x, d, y, z, A, B, C, i, j, k, D, E, F, G, e int32
	var H int64
	_ = F
	l = m.G0
	b = l - 48
	m.G0 = b
	n = Fn5456(m, l2, b+44)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto c
	}
d:
	Fn11312(m, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn9482(m, l4)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if t == 0 {
		goto e
	}
	Fn9588(m, l3, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = -1
b:
	m.G0 = b + 48
	return e
f:
	f = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	if f != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if D == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = Fn11301(m, E, b+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
j:
	e = 0
	goto b
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if p == q {
		goto f
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	e = -1
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	c = w
	g = f
k:
	h = c + 8
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x != 0 {
		goto l
	}
m:
	k = g - 1
	if k != 0 {
		c = c + (v<<1&8 ^ 24)
		g = k
		goto k
	}
	goto h
l:
	d = Fn5458(m, l2, b+40)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto n
	}
	i = 2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = i
o:
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5459(m, l2, d, z, b+8)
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
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = C
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = l4
	goto j
}
func Fn5597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, e, p, q, f, r, s, c, t, u, g, v int32
	var h, d, i, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var j, J, K int32
	_ = H
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	if n == 8 {
		goto d
	}
	e = 0
e:
	p = Fn9561(m, l, e, 9067766, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if r != 8 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	c = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if c == 0 {
		goto b
	}
	t = Fn11253(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if g == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == 0 {
		goto c
	}
	h = 0
	d = h
	i = h
f:
	w = Fn11253(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(z+d+4)))
	Fn9572(m, b+8, 8418649, 5, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+80))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D+d)))
	Fn9572(m, b+8, 8783615, 5, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn11300(m, G, b+8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(j) < uint32(K) {
		d = d + 8
		i = j
		goto f
	}
c:
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
d:
	e = l0 + 16
	goto e
a:
	return
}
func Fn5963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, d, f, n, o, p, q, r, s, g, t, h, u int32
	var v, w, x, y, z, A, c, B, e, C, i, D, E, F, G, H int32
	var I int64
	_ = G
	j = m.G0
	b = j - 16
	m.G0 = b
	k = Fn11253(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = n
	o = *(*int32)(unsafe.Add(a, uint32(f)+96))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	p = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	q = Fn5520(m, d, p, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q < 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z)+120)))
	if A != 1 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	G = Fn11300(m, F, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if s == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	h = t - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w)+120)))
	if x != 1 {
		goto f
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 10 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if i&65280 != 0 {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	goto i
}
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, c, r, d, s, e, t int32
	var u, v, w, x, y, f, z, g, A, B, C, D, E int32
	var F, G, H int64
	_ = w
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[56])))
	if i != 42 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	if F < 0 {
		goto b
	}
	j = Fn11253(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	n = Fn5529(m, l, b, G)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if y == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	g = z - 1
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if g != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D != 1 {
		goto e
	}
	Fn9588(m, l2+81952, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	m.G0 = b + 16
	return
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p)+120)))
	if q != 1 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	w = Fn11300(m, v, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if r != 10 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if e&65280 != 0 {
		goto h
	}
i:
	Fn11796(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn6014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, e, u, g, v, w, h, x, y, i, z, j, A int32
	var B, k, l, n, c, C, o, D, E, F, f, p, d, G, H, q int32
	_ = E
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(e-16)))
	if u == 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e-24))))
	if y == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e-32)))
	z = *(*int32)(unsafe.Add(a, uint32(i)+20))
	j = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if j == 0 {
		goto a
	}
	A = m.T0[j].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, b+12, b+8, b+4, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l == 0 {
		goto e
	}
	c = l
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if C&268435456 != 0 {
		goto g
	}
	o = 25549336
h:
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = Fn9569(m, l1, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(f-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(f-16))) = c
	*(*int32)(unsafe.Add(a, uint32(f-12))) = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = d
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if G&64 != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	q = 262
j:
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = q
a:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto a
	}
b:
	return
d:
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	if g != 0 {
		goto k
	}
l:
	h = 0
	Fn11869(m, h, 8491073, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(g)+16))
	w = *(*int32)(unsafe.Add(a, _consts[57]))
	if v == w {
		goto a
	}
	goto l
e:
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if n == 0 {
		goto a
	}
	c = n
	goto f
g:
	o = 25549332
	goto h
i:
	q = 6
	goto j
}
func Fn6355(m *base.Module) {
	a := m.M
	var e, l, b, f, n, o, c, p, g, q, h, r, s, t, u, i int32
	var v, w, x, d, y, z, j, A, k, B, C int32
	var D, E, F, G int64
	_ = B
	e = 0
	l = m.G0
	b = l - 1264
	m.G0 = b
	base.MemoryFill(m, b+560, e, int32(144))
	f = *(*int32)(unsafe.Add(a, _consts[58]))
	if f == e {
		goto b
	}
	n = Fn12064(m, f, b+560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, uint32(b)+39)) = D
	E = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	c = b + 704
	F = *(*int64)(unsafe.Add(a, uint32(b+648)))
	p = Fn27782(m, F, c)
	a = m.M
	if p < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 24458854
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	g = c
d:
	if g == 0 {
		goto e
	}
	h = b + 32 | 15
	r = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = r
	G = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = base.I64_rotl(G, int64(32))
	s = *(*int32)(unsafe.Add(a, uint32(b)+716))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+724))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 1900
	u = *(*int32)(unsafe.Add(a, uint32(b)+728))
	i = 2
	v = *(*int32)(unsafe.Add(a, uint32(u<<(uint(i)%32))+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+720))
	x = *(*int32)(unsafe.Add(a, uint32(w<<(uint(i)%32))+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	d = Fn9109(m, b+752, 512, 9024848, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if d != 0 {
		goto f
	}
g:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(h+d))) = uint8(z)
h:
	j = b + 32
	A = Fn27955(m, j)
	a = m.M
	k = 1
	B = Fn9095(m, j, A, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	m.G0 = b + 1264
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[19])) = 61
	g = 0
	goto d
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(q)
	goto h
f:
	base.MemoryCopy(m, h, b+752, d)
	goto g
}
func Fn6360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, h, c, s, i, t, u, v, w, x, y, d, z, j, A, B int32
	var k, l, C, e, n, o, p, D, f, q, g, E, F, G, H, b int32
	r = m.G0
	h = 16
	c = r - h
	m.G0 = c
	if l5 != h {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if s&1 == 0 {
		goto d
	}
	i = 0
	Fn11869(m, i, 8689123, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	b = -1
a:
	m.G0 = c + 16
	return b
d:
	u = *(*int32)(unsafe.Add(a, _consts[63]))
	if u == 2 {
		goto f
	}
	if l5 == 8 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if w&1 == 0 {
		goto e
	}
	Fn6315(m, 8462013)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		b = -1
		goto a
	}
b:
	return 0
f:
	Fn6317(m, 2, 8775968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	b = -1
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = l1 + 16
	z = Fn27955(m, d)
	a = m.M
	if y != z {
		goto g
	}
	switch l5 - 16 {
	case 0, 16:
		goto h
	default:
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	b = 0
	goto a
g:
	j = -1
	if l5 == 8 {
		b = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	Fn8924(m, 0, 2, 8540698, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	b = j
	goto a
h:
	k = 59
	l = Fn27947(m, d, k)
	a = m.M
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if C == k {
		goto i
	}
	e = 0
j:
	if e != 0 {
		goto k
	}
	g = d
l:
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	if E == 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		goto c
	}
	G = Fn8907(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if G != 0 {
		b = -1
		goto a
	}
	goto c
i:
	e = l
	goto j
k:
	n = e + 1
	o = 59
	p = Fn27947(m, n, o)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if D == o {
		goto m
	}
	f = 0
n:
	if f != 0 {
		goto o
	}
	q = n
p:
	g = q
	goto l
m:
	f = p
	goto n
o:
	q = f + 1
	goto p
}
func Fn6367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var h, b, i, e, j, k, l, n, o, f, p, q, d, r, s, t int32
	var u, g, v, w, x, y, z, c int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l5 != 16 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if i&1 == 0 {
		goto c
	}
	e = 0
	Fn11869(m, e, 8689123, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 32
	return c
c:
	k = *(*int32)(unsafe.Add(a, _consts[63]))
	if k == 2 {
		goto f
	}
	if l5 == 8 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	if n&1 == 0 {
		goto d
	}
	Fn6315(m, 8462013)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = -1
		goto b
	}
a:
	return 0
f:
	Fn6317(m, 2, 8775968)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = -1
	goto b
d:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1)+16)))
	if 57 < p {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = 0
	r = Fn11629(m, l1+16, q, b+28, d, d, b+24, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 4 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1073741822
	Fn8924(m, 0, 2, 8958103, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = -1
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 1073741823 <= uint32(w) {
		goto h
	}
	y = Fn11426(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
	goto b
e:
	g = 0
	Fn8924(m, g, 2, 8459597, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1073741822
	Fn8924(m, 0, 2, 8958103, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = -1
	goto b
}
func Fn6857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, f, e, x, g, y, z, A, B, C, h, k, D, E, i int32
	var F, G, H, l, I, n, J, o, K, p, q, b, L, r, s, N int32
	var O, c, d, j, P, Q, R, S, T, t, U, u int32
	_, _ = F, R
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = Fn11536(m, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = f - 16
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	A = Fn11256(m, y+z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < C {
		goto e
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if o != 0 {
		goto g
	}
h:
	return
d:
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
e:
	h = 0
	k = 0
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(f-12)))
	i = E + h
	F = Fn11300(m, D, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if H != 0 {
		goto j
	}
k:
	n = k + 1
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if n < J {
		h = h + 16
		k = n
		goto i
	}
	goto f
j:
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
	goto k
g:
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p = o
	q = 0
	b = K
l:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if L&4 != 0 {
		goto m
	}
	r = b + 24
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if N != 12 {
		c = b
		d = s
		j = r
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	c = O
	d = s
	j = r
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if P == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = Fn11284(m, Q, d, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if T == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
b:
	u = p - 1
	if u != 0 {
		p = u
		q = d
		b = j
		goto l
	}
	goto h
m:
	c = b
	d = q
	j = b + 16
	goto c
}
func Fn6859(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, i, f, w, g, x, b, y, z, d, A, B, C, j, c int32
	var k, l, n, o, p, D, q, r, E, s, F, h, G, H, e, t int32
	var I int32
	var J int64
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = i - 12
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	return
c:
	Fn9523(m)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I + (e - t)
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = h + d
	t = H
	goto b
d:
	g = i - 16
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	b = Fn11256(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	Fn11262(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+20))
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A <= 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	j = 0
	c = j
	k = j
	l = C
g:
	n = c + l
	J = *(*int64)(unsafe.Add(a, uint32(n)))
	o = c + (B + d<<4)
	p = 8
	D = *(*int32)(unsafe.Add(a, uint32(n+p)))
	*(*int32)(unsafe.Add(a, uint32(o+p))) = D
	*(*int64)(unsafe.Add(a, uint32(o))) = J
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = q + c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+9))))
	if E != 0 {
		goto h
	}
i:
	h = k + 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < G {
		c = c + 16
		k = h
		l = q
		goto g
	}
	goto e
f:
	e = d
	t = d
	goto b
h:
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	goto i
}
func Fn7184(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, d, h, p, q, i, f, r, s, t, b, u, v, w, j int32
	var x, k, y, l, z, A, B, C, D, n, E, F, e, g, G, H int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if q&8 == 0 {
		goto d
	}
	i = 10
e:
	f = 0
	Fn9525(m, i, d, f, f, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+27)))
	if t&2 != 0 {
		goto f
	}
	l = l0 + 48
	z = Fn10050(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if B == 7 {
		goto g
	}
	n = d
h:
	E = Fn11256(m, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	e = 1
	g = l
i:
	G = Fn7185(m, z, l1, g, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto b
	}
	if e != d {
		e = e + 1
		g = g + 16
		goto i
	}
	goto b
c:
	h = 1
	Fn9524(m, h, -1)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		i = h
		goto e
	}
a:
	return
f:
	b = Fn10019(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	Fn11869(m, 0, 8403319, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&64 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	k = x - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto b
	}
	if j&128 != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
j:
	Fn27978(m, b)
	a = m.M
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	n = D
	goto h
}
func Fn7278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, n, o, f, p, q, r, g, h, b, i, s, t, c, d int32
	var u, e, j int32
	k = *(*int32)(unsafe.Add(a, _consts[25]))
	if k != 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, _consts[68]))
	if h != 0 {
		goto g
	}
h:
	if l1 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto c
	}
	switch l5 - 2 {
	case 0, 6:
		c = b
		goto d
	case 1, 2, 3, 4, 5:
		goto i
	default:
	}
	if l5 == 64 {
		c = b
		goto d
	}
i:
	i = 0
	Fn8924(m, i, 8192, 8911050, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = t
d:
	d = Fn9436(m, c+1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto j
	}
k:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(j)
	return j
b:
	return 0
f:
	l = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if l != 0 {
		goto l
	}
m:
	if l1 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if o == 0 {
		goto b
	}
	switch l5 - 2 {
	case 0, 6:
		goto e
	case 1, 2, 3, 4, 5:
		goto n
	default:
	}
	if l5 == 64 {
		goto e
	}
n:
	f = 0
	Fn8924(m, f, 8192, 8911050, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, _consts[69])) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if q&64 != 0 {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
	g = 262
p:
	*(*int32)(unsafe.Add(a, _consts[67])) = g
	return 0
l:
	Fn11796(m, 25551864)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[67])) = 0
		goto m
	}
a:
	return 0
o:
	g = 6
	goto p
g:
	Fn27978(m, h)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, _consts[68])) = 0
	goto b
j:
	base.MemoryCopy(m, d, l1+16, e)
	goto k
}
func Fn7369(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, w, g, h, i, x, b, y, z, A, B, j, k, l, n int32
	var o, p, q, r, C, s, t, D, u, E, F, c, G, H, d, I int32
	var v, J int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(e) {
		goto f
	}
	if e == 0 {
		goto b
	}
	h = l0 + 48
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if i != 9 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == y {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[71]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if z == A {
		goto c
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	j = 1
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	if k != 0 {
		goto i
	}
	l = 9
j:
	if k != 0 {
		goto k
	}
	n = 15
l:
	o = l
	p = h
	q = j
	r = n
m:
	Fn9525(m, o, q, 0, r, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if G&64 == 0 {
		goto n
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+88))
	Fn11499(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	if v == d {
		goto o
	}
p:
	return
b:
	t = 0
	Fn8924(m, t, 8192, 8934267, t)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[72]))
	if u == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c = F
	goto d
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if s != 0 {
		c = s
		goto d
	}
	goto b
f:
	f = 1
	Fn9524(m, 0, f)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		g = 0
		o = f
		p = g
		q = 0
		r = g
		goto m
	}
a:
	return
g:
	if i != 1 {
		goto h
	}
	goto b
i:
	l = j
	goto j
k:
	n = 0
	goto l
q:
	Fn11871(m, 8929876, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
n:
	Fn9532(m, 1, 8868024, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return
o:
	if d != 0 {
		goto r
	}
e:
	*(*int32)(unsafe.Add(a, _consts[72])) = 0
	goto p
r:
	Fn11497(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn7447(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, v, b, j, w, k, x, c, y, l, n, z, A, e, o, B int32
	var p, C, f, g, h, i, D, E, F, G, H, q, r, s, t, u int32
	var I, J, K, L int32
	d = 0
	v = m.G0
	b = v - 4208
	m.G0 = b
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto d
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	e = A
f:
	o = 16
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = e + o
	C = Fn27955(m, p)
	a = m.M
	if B == C {
		goto g
	}
	f = c
	g = 9
	h = o
	i = 1
c:
	Fn9525(m, g, i, 0, h, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 4208
	return
g:
	E = Fn8905(m, p, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	G = Fn8907(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 52
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	if r == 0 {
		goto j
	}
	t = r
k:
	if uint32(q) <= 76 {
		goto l
	}
	u = 0
m:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[74]))))
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	K = Fn27816(m, I+24457136, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = d
		g = j
		h = d
		i = d
		goto c
	}
a:
	return
e:
	l = 1
	n = Fn9542(m, c, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto f
	}
	f = c
	g = 9
	h = 16
	i = l
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	s = 25709480
	*(*int32)(unsafe.Add(a, _consts[73])) = s
	t = s
	goto k
l:
	u = q
	goto m
}
func Fn7448(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, v, b, j, w, k, x, c, y, l, n, z, A, e, o, B int32
	var p, C, f, g, h, i, D, E, F, G, H, q, r, s, t, u int32
	var I, J, K, L int32
	d = 0
	v = m.G0
	b = v - 4208
	m.G0 = b
	j = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != j {
		goto d
	}
	c = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y != 6 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	e = A
f:
	o = 16
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	p = e + o
	C = Fn27955(m, p)
	a = m.M
	if B == C {
		goto g
	}
	f = c
	g = 9
	h = o
	i = 1
c:
	Fn9525(m, g, i, 0, h, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	m.G0 = b + 4208
	return
g:
	E = Fn8905(m, p, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto h
	}
	G = Fn8907(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 52
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	r = *(*int32)(unsafe.Add(a, _consts[73]))
	if r == 0 {
		goto j
	}
	t = r
k:
	if uint32(q) <= 76 {
		goto l
	}
	u = 0
m:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[74]))))
	J = *(*int32)(unsafe.Add(a, uint32(t)+20))
	K = Fn27816(m, I+24457136, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	Fn8924(m, 0, 2, 8580213, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
d:
	k = 1
	Fn9524(m, k, k)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = d
		g = j
		h = d
		i = d
		goto c
	}
a:
	return
e:
	l = 1
	n = Fn9542(m, c, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto f
	}
	f = c
	g = 9
	h = 16
	i = l
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
j:
	s = 25709480
	*(*int32)(unsafe.Add(a, _consts[73])) = s
	t = s
	goto k
l:
	u = q
	goto m
}
func Fn7650(m *base.Module, l0 int32) {
	a := m.M
	var p, q, f, c, g, r, s, d, h, t, e, i, b, u, v, w int32
	var j, x, y, k, z, A, B, l, n, C, o, D, E, F, G, H int32
	_ = v
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	f = l0 - 12
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if g == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = s
	h = g
f:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if t != 0 {
		goto g
	}
h:
	l = h - 1
	if l != 0 {
		d = d + (r<<1&8 ^ 24)
		h = l
		goto f
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if n != 0 {
		goto i
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o != 0 {
		goto k
	}
c:
	Fn11595(m, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = m.G0
	m.G0 = H + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	i = e - 8
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	v = Fn11311(m, u, base.I32_rotl(e-56, int32(29)))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	x = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if x != 0 {
		goto d
	}
	Fn11312(m, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if z&1 != 0 {
		goto l
	}
	Fn9438(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
d:
	*(*int64)(unsafe.Add(a, uint32(e-16))) = -4294967296
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e-24))) = uint8(B)
	goto h
a:
	return
l:
	Fn27978(m, k)
	a = m.M
	goto m
i:
	Fn9127(m, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
k:
	Fn11312(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn9438(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7887(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, u, i, v, f, w, x, j, k, y, l, n, o, p, z int32
	var b, c, A, q, r, B, C, d, D, s, E, e, F, t int32
	g = 0
	h = 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != h {
		goto d
	}
	f = l0 + 48
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if w == 6 {
		goto e
	}
	j = 1
	k = Fn9542(m, f, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if k != 0 {
		b = k
		goto b
	}
	l = f
	n = 9
	o = j
	p = 4
f:
	Fn9525(m, n, o, 0, p, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto g
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(b)+16)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q&255)+uint32(_consts[35]))))
	if r == q {
		goto h
	}
	d = Fn9485(m, c&-8+24)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	s = d + 16
	if c != 0 {
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(r)
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(E)
	e = d
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if F&64 != 0 {
		goto k
	}
	t = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	return
d:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		l = g
		n = h
		o = g
		p = 0
		goto f
	}
a:
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	b = x
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	return
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if B&64 == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
		e = b
		goto c
	}
	e = b
	goto c
i:
	base.MemoryCopy(m, s, b+16, c)
	goto j
k:
	t = 6
	goto l
}
func Fn7963(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, d, k, A, l, n, o, p, q, r, B, s, t, g, C int32
	var D, h, e, u, f, E, F, i, v, G, c, H, I, J, K, w int32
	var L, x, j, y int32
	z = m.G0
	b = z - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d-4) <= 4294967292 {
		goto e
	}
	l = l0 + 48
	n = 1
	if d == n {
		u = 0
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if o == 3 {
		h = d
		e = n
		goto b
	}
	p = 2
	if o == p {
		goto f
	}
	q = l0 - -64
	r = Fn9545(m, q, 2)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if r != 2 {
		goto g
	}
	s = 9
	t = q
	g = p
h:
	Fn9525(m, s, g, 0, g, t)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	m.G0 = b + 16
	return
c:
	if j != 0 {
		goto j
	}
	y = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = y
	goto i
l:
	i = 0
	v = Fn9626(m, l, i, e, b+12, i, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if H != 0 {
		goto m
	}
	Fn11797(m, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if L&64 != 0 {
		goto n
	}
	x = 262
o:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	j = v
	goto c
d:
	f = 0
	E = Fn9626(m, l, f, u, f, f, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = E
	goto c
b:
	if 3 <= uint32(h) {
		goto l
	}
	u = e
	goto d
f:
	h = d
	e = 0
	goto b
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = D
	e = base.B2i32(r != 0)
	goto b
e:
	k = 1
	Fn9524(m, k, 3)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		s = k
		t = 0
		g = 0
		goto h
	}
a:
	return
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9637(m, c, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = v
	goto c
n:
	x = 6
	goto o
j:
	y = 3
	goto k
}
func Fn8426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, i, v, w, x, y, c, j, z, k, f, A int32
	var l, B, n, o, C, D, e, E, g, F, G, p, H, I, J, h int32
	var d, q int32
	r = m.G0
	b = r - 32
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	if t == 8 {
		goto e
	}
	i = 0
f:
	v = Fn9561(m, s, i, 8556645, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == -1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	c = *(*int32)(unsafe.Add(a, uint32(y-8)))
	if c == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = Fn13142(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == -1 {
		d = -1
		goto b
	}
	if k != 0 {
		goto h
	}
	n = f
i:
	if c == 0 {
		d = -1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	e = D
k:
	if e == 0 {
		d = -1
		goto b
	}
	if e == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = E
m:
	if g == 0 {
		d = -1
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if F != 6 {
		d = -1
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = Fn12618(m, G, 9154432)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if p < 0 {
		h = -1
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn12525(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = p + n
d:
	d = h
b:
	if d == -1 {
		goto n
	}
	q = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
c:
	m.G0 = b + 32
	return
e:
	i = l0 + 16
	goto f
a:
	return
g:
	j = 0
	Fn11869(m, j, 8490453, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto c
h:
	l = Fn13135(m, c, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l == -1 {
		h = -1
		goto d
	}
	n = l + f
	goto i
j:
	e = 0
	goto k
l:
	g = 0
	goto m
n:
	q = 2
	goto o
}
func Fn8439(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, v, w, x, j, y, z, A, B, e, k, C, g, l, n int32
	var h, D, i, o, p, E, f, q, r, F, s, G, t, H, d, u int32
	c = m.G0
	b = c + -64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if w == 8 {
		goto e
	}
	j = 0
f:
	y = Fn9561(m, v, j, 8514384, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if e == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g == 0 {
		goto h
	}
	l = 1
	n = 0
	h = Fn12257(m, g, -1, n)
	a = m.M
	if h == n {
		i = l
		goto d
	}
	if g == h {
		i = l
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = base.B2i32(D&255 != 0)
d:
	o = i
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto j
	}
	f = -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		d = f
		goto b
	}
	r = Fn13144(m, e, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == -1 {
		d = f
		goto b
	}
	s = Fn13135(m, e, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == -1 {
		d = f
		goto b
	}
	t = Fn13130(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t == -1 {
		d = f
		goto b
	}
	d = s + r + t
b:
	if d == -1 {
		goto k
	}
	u = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
c:
	m.G0 = b - -64
	return
e:
	j = l0 + 16
	goto f
a:
	return
g:
	k = 0
	Fn11869(m, k, 8490453, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	o = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 8825227
	Fn9533(m, 2, 8683396, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
k:
	u = 2
	goto l
}
func Fn8442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, v, w, x, j, y, z, A, B, e, k, C, g, l, n int32
	var h, D, i, o, p, E, f, q, r, F, s, G, t, H, d, u int32
	c = m.G0
	b = c + -64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(c+-32))) = c + -8
	*(*int32)(unsafe.Add(a, uint32(c+-28))) = c + -16
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -20
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c + -4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c + -12
	if w == 8 {
		goto e
	}
	j = 0
f:
	y = Fn9561(m, v, j, 8514384, c+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == -1 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+44))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	e = *(*int32)(unsafe.Add(a, uint32(B-8)))
	if e == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g == 0 {
		goto h
	}
	l = 1
	n = 0
	h = Fn12257(m, g, -1, n)
	a = m.M
	if h == n {
		i = l
		goto d
	}
	if g == h {
		i = l
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = base.B2i32(D&255 != 0)
d:
	o = i
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o != 0 {
		goto j
	}
	f = -1
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if q == 0 {
		d = f
		goto b
	}
	r = Fn13145(m, e, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if r == -1 {
		d = f
		goto b
	}
	s = Fn13135(m, e, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if s == -1 {
		d = f
		goto b
	}
	t = Fn13131(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if t == -1 {
		d = f
		goto b
	}
	d = s + r + t
b:
	if d == -1 {
		goto k
	}
	u = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
c:
	m.G0 = b - -64
	return
e:
	j = l0 + 16
	goto f
a:
	return
g:
	k = 0
	Fn11869(m, k, 8490453, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	o = -1
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = 8825227
	Fn9533(m, 2, 8683396, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
k:
	u = 2
	goto l
}
func Fn8508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, k, e, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	f = m.G0
	b = f - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	h = Fn9560(m, g, 8701671, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-32)))
	if c != 0 {
		goto c
	}
d:
	Fn11873(m, 8490889, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	p = Fn27663(m, d, e+16, o, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto g
	}
	r = Fn11253(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn9577(m, l1, 8826753, 4, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9572(m, l1, 8418649, 5, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn9572(m, l1, 8962458, 3, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9572(m, l1, 8773817, 4, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn9572(m, l1, 8819286, 5, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn9572(m, l1, 8772641, 9, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+76)))
	Fn9572(m, l1, 8878781, 11, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto e
	}
	goto d
f:
	Fn9538(m, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn8522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, r, b, s, t, u, v, j, e, w, x, y, z, A, k, l int32
	var f, B, g, n, C, o, D, h, c, d, E, p, F int32
	var q int64
	i = 0
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	t = Fn9560(m, s, 8701594, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(v-32)))
	if j != 0 {
		goto d
	}
e:
	Fn11873(m, 8490889, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if x == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = Fn27593(m, e, z, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if q&2147483648 != 0 {
		goto h
	}
	k = b + 20
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	B = m.G0
	g = B - 16
	m.G0 = g
	n = Fn27541(m, e, q&2147483647, l, f)
	a = m.M
	if n == f {
		h = f
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)+56))
	o = Fn27671(m, C, g+12, l, e+8)
	a = m.M
	if o == 0 {
		h = f
		goto c
	}
	if k != 0 {
		goto i
	}
j:
	h = o
c:
	m.G0 = g + 16
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = Fn9485(m, c&-8+24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	p = d + 16
	if c != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(F)
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e != 0 {
		goto f
	}
	goto e
g:
	Fn9538(m, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	goto j
k:
	base.MemoryCopy(m, p, h, c)
	goto l
}
func Fn8524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, r, s, t, u, v, w, x, y, z, A, h, c, B, C int32
	var l, D, E, F, g, G, n, o, H, i, p, I, j, f, J, e int32
	var q int32
	var k, K int64
	d = m.G0
	b = d + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + -8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d + -4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + -12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d + -16
	s = Fn9560(m, r, 8701611, d+-32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == -1 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if w <= -2 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 65536 <= uint32(y) {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(A-32)))
	if h != 0 {
		goto h
	}
i:
	Fn11873(m, 8490889, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
e:
	Fn9538(m, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9533(m, 2, 8957745, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 65535
	Fn9533(m, 3, 8432833, d+-48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
j:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if C == 1 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = Fn27593(m, c, E, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k < 0 {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G = *(*int32)(unsafe.Add(a, uint32(b)+48))
	K = *(*int64)(unsafe.Add(a, uint32(c)+48))
	if uint64(K) <= uint64(k) {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n&2 != 0 {
		goto n
	}
	if n&8 != 0 {
		goto o
	}
	if g != 0 {
		goto p
	}
	o = 1
q:
	if o == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i = H + base.I32_wrap_i64(k)<<4
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if p != 0 {
		f = p
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = Fn27535(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	if j != 0 {
		f = j
		goto d
	}
	Fn27552(m, c+8, 14, 0)
	a = m.M
	e = -1
c:
	if e != 0 {
		goto s
	}
	q = 3
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	goto b
h:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto j
	}
	goto i
k:
	l = 0
	Fn11869(m, l, 8915667, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
m:
	Fn27552(m, c+8, 18, 0)
	a = m.M
	e = -1
	goto c
n:
	Fn27552(m, c+8, 25, 0)
	a = m.M
	e = -1
	goto c
o:
	Fn27552(m, c+8, 34, 0)
	a = m.M
	e = -1
	goto c
p:
	o = base.B2i32(g&65535 == 8) | base.B2i32(4294967293 < uint32(g))
	goto q
r:
	Fn27552(m, c+8, 16, 0)
	a = m.M
	e = -1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = G & 65535
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J | 1
	e = 0
	goto c
s:
	q = 2
	goto t
}
func Fn8755(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, x, y, f, b, z, e, A, k, B, l, C, D, E, g, n int32
	var F, G, c, o, p, h, q, r, H, s, I, J, K, i, t, L int32
	var u, N, O, P, v, Q, R, S, w, d, T int32
	_ = C
	j = 0
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < j {
		goto d
	}
	f = 1
	if l0 == 0 {
		d = f
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		d = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == 0 {
		d = f
		goto a
	}
	e = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if A == e {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 3 {
		goto e
	}
	g = k
f:
	if 4 <= uint32(g) {
		goto g
	}
	w = g
h:
	if uint32(w) < 2 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	d = e
a:
	T = m.G0
	m.G0 = T + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = l
	C = m.T0[l].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = E
		goto f
	}
b:
	return 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = *(*int32)(unsafe.Add(a, uint32(n)+64))
	m.T0[F].(func(*base.Module, int32))(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p != 0 {
		goto i
	}
	u = o
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+140))
	m.T0[O].(func(*base.Module, int32, int32))(m, l0, u)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+104))
	m.T0[Q].(func(*base.Module, int32))(m, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = S
	goto h
i:
	h = 0
	q = p
	r = j
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = H + h
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if I == 1 {
		goto l
	}
	i = q
m:
	t = r + 1
	if uint32(t) < uint32(i) {
		h = h + 24
		q = i
		r = t
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+36))
	u = L
	goto j
l:
	Fn11796(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = K
	goto m
}
func Fn8981(m *base.Module, l0 int32) {
	a := m.M
	var e, o, p, g, q, h, r, s, b, c, t, i, u, v, w, x int32
	var d, y, j, z, A, B, C, D, k, l, E int32
	var n, f int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if o&64 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	g = p - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g != 0 {
		goto c
	}
	Fn9438(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		goto f
	}
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if s&1 != 0 {
		goto h
	}
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l == 0 {
		goto e
	}
	m.T0[k].(func(*base.Module, int32))(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	return
a:
	return
f:
	Fn9438(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto g
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	i = t - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v&-1008 != 0 {
		goto d
	}
	Fn11207(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	Fn9622(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto b
	}
	Fn11207(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn9438(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	Fn11591(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
k:
	Fn11591(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9098(m *base.Module, l0 int32) {
	a := m.M
	var o, c, p, d, q, r, s, e, b, t, i, j, k, u, v, w int32
	var x, y, z, f, g, A, B, l, h, n, C int32
	var D, E int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto d
	}
	c = l0
e:
	p = m.G0
	d = p - 16
	m.G0 = d
	q = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if q == 1 {
		goto f
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = Fn9436(m, e&-8+24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 644245094401
	i = b + 16
	if e != 0 {
		goto h
	}
i:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e+i))) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	k = Fn11283(m, 25634616, b, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k != 0 {
		goto j
	}
	g = -1
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A&64 != 0 {
		h = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	l = B - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		h = g
		goto b
	}
	Fn27978(m, b)
	a = m.M
	h = g
b:
	m.G0 = d + 16
	if h != -1 {
		goto l
	}
c:
	return
d:
	return
f:
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	if r != 0 {
		h = -1
		goto b
	}
	goto g
a:
	return
h:
	base.MemoryCopy(m, i, s, e)
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	if v&128 != 0 {
		goto m
	}
	y = Fn9458(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	D = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	g = 0
	goto k
m:
	w = Fn9436(m, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = w
	goto n
l:
	n = c + 16
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if C != 0 {
		c = n
		goto e
	}
	goto c
	goto c
}
func Fn9509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, u, v, w, x, y, z, d, e, f, k, l, A, g, n int32
	var o, h, i, B, C, p, D, j, q, E, r, F, s, t int32
	c = 0
	b = *(*int32)(unsafe.Add(a, _consts[78]))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != 0 {
		goto d
	}
	d = c
	e = c
	f = c
	k = c
	l = c
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+233)))
	if A == 1 {
		goto f
	}
g:
	Fn9440(m, b, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if l0 == 0 {
		goto h
	}
i:
	return
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+224))
	w = *(*int32)(unsafe.Add(a, uint32(b)+220))
	x = *(*int32)(unsafe.Add(a, uint32(b)+216))
	y = *(*int32)(unsafe.Add(a, uint32(b)+208))
	z = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d = z
	e = x
	f = y
	k = w
	l = v
	goto e
f:
	g = c
j:
	n = g << 2
	o = *(*int32)(unsafe.Add(a, uint32(b+20+n)))
	if o == 0 {
		goto b
	}
	h = o
k:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	p = h + C - 4
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	j = B ^ D ^ p
	q = 8
	if int32(uint32((j^base.I32_rotr(j, int32(16)))&-16711936)>>(uint(q)%32))^base.I32_rotr(j, q) == i {
		h = i
		goto k
	}
	Fn9435(m, 8903246)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto g
b:
	r = g + 1
	if r != 30 {
		g = r
		goto j
	}
	goto l
a:
	return
h:
	if e != 0 {
		goto c
	}
	if d != 0 {
		goto c
	}
	s = 0
	if f == s {
		t = s
		goto m
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f
	t = 1
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	goto i
}
func Fn9516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, E, d, i, j, e, f, k, l, F, n, o, p, q, r, s int32
	var t, b, c, u, v, G, w, x, H, y, z, I, A, B, J, C int32
	var D, g int32
	var K, L, N, O, P int64
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	E = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if uint32(E) < uint32(l0) {
		g = -1
	} else {
		d = 0
		if l0 == d {
			g = d
		} else {
			i = h + 48
			j = l0 & 3
			if j == 0 {
				r = l1
				s = i
				t = l0
			} else {
				e = l1
				f = i
				k = j
				for {
					K = *(*int64)(unsafe.Add(a, uint32(f)))
					l = 8
					F = *(*int32)(unsafe.Add(a, uint32(f+l)))
					*(*int32)(unsafe.Add(a, uint32(e+l))) = F
					*(*int64)(unsafe.Add(a, uint32(e))) = K
					n = 16
					o = f + n
					p = e + n
					q = k - 1
					if q != 0 {
						e = p
						f = o
						k = q
						continue
					}
					break
					break
				}
				r = p
				s = o
				t = l0 & -4
			}
			if uint32(l0) < 4 {
				g = d
			} else {
				b = r
				c = s
				u = t
				for {
					L = *(*int64)(unsafe.Add(a, uint32(c)))
					v = 8
					G = *(*int32)(unsafe.Add(a, uint32(c+v)))
					*(*int32)(unsafe.Add(a, uint32(b+v))) = G
					*(*int64)(unsafe.Add(a, uint32(b))) = L
					w = 16
					N = *(*int64)(unsafe.Add(a, uint32(c+w)))
					x = 24
					H = *(*int32)(unsafe.Add(a, uint32(c+x)))
					*(*int32)(unsafe.Add(a, uint32(b+x))) = H
					*(*int64)(unsafe.Add(a, uint32(b+w))) = N
					y = 32
					O = *(*int64)(unsafe.Add(a, uint32(c+y)))
					z = 40
					I = *(*int32)(unsafe.Add(a, uint32(c+z)))
					*(*int32)(unsafe.Add(a, uint32(b+z))) = I
					*(*int64)(unsafe.Add(a, uint32(b+y))) = O
					A = 48
					P = *(*int64)(unsafe.Add(a, uint32(c+A)))
					B = 56
					J = *(*int32)(unsafe.Add(a, uint32(c+B)))
					*(*int32)(unsafe.Add(a, uint32(b+B))) = J
					*(*int64)(unsafe.Add(a, uint32(b+A))) = P
					C = -64
					D = u - 4
					if D != 0 {
						b = b - C
						c = c - C
						u = D
						continue
					}
					break
					break
				}
				g = d
			}
		}
	}
	return g
}
func Fn9670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, e, h, f, i, j, g, d, l, c, n, o, p, q, b, r int32
	k = l0
	e = *(*int32)(unsafe.Add(a, _consts[80]))
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 24 <= uint32(h-f) {
		goto b
	}
	i = 40
	j = h - e
	if uint32(j) <= uint32(i) {
		goto c
	}
	g = j
d:
	d = Fn9485(m, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, _consts[80])) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + g
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 40
	c = d + 16
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(n)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	if l1 != 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	if l3 == 0 {
		b = 25635608
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	switch q + -64 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	b = l3 + 4
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 24
	c = f
	goto f
c:
	g = i
	goto d
e:
	return 0
g:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	switch o + -64 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	b = l1 + 4
	goto a
l:
	b = l1 + 20
	goto a
k:
	b = l1 + 20
	goto a
h:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	switch p + -64 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	b = l2 + 4
	goto a
n:
	b = l2 + 20
	goto a
m:
	b = l2 + 20
	goto a
j:
	b = l3 + 20
	goto a
i:
	b = l3 + 20
	goto a
}
func Fn9846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, T, e, B, C, U, c, V, D, W, X, E, Y, Z, l, F int32
	var d, G, aa, ab, n, o, ac, H, p, I, g, h, ad, J, ae, af int32
	var K, q, L, r, s, ag, ah, ai, aj, ak, al, am, i, an, ao, ap int32
	var aq, b, t, N, ar, as, u, v, at, O, w, P, j, k, au, Q int32
	var av, aw, R, x, S, y, z, ax, ay, az, aA, aB, aC, f int32
	_, _, _, _ = aa, ar, az, aB
	A = 0
	T = m.G0
	e = T - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, _consts[81]))
	U = *(*int32)(unsafe.Add(a, _consts[82]))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	D = base.B2i32(U&32768 == A) & int32(uint32(V)>>2)
	if D == A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	E = Fn11283(m, C, B, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if E == 0 {
		l = 0
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	l = Z
e:
	if l == 0 {
		goto l
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ai&8 != 0 {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11377(m, c, l2, am)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	if i != 0 {
		goto n
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, _consts[81]))
	if D == 0 {
		goto o
	}
	aB = Fn11308(m, t, b)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
f:
	f = 0
b:
	m.G0 = e + 16
	return f
k:
	W = Fn11305(m, C, l0, B)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		l = W
		goto e
	}
a:
	return 0
l:
	F = *(*int32)(unsafe.Add(a, _consts[81]))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G == 0 {
		goto p
	}
	n = G
q:
	o = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(F)+12))
	H = *(*int32)(unsafe.Add(a, uint32(o+(ac|n)<<2)))
	if H == -1 {
		goto r
	}
	p = H + o
	I = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if I == d {
		r = p
		goto g
	}
	g = p
	h = I
s:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad != n {
		goto c
	}
	if h == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if J != ae {
		goto c
	}
	af = Fn27942(m, h+16, d+16, J)
	a = m.M
	if af == 0 {
		r = g
		goto g
	}
c:
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if K == -1 {
		goto t
	}
	q = K + o
	L = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if L != d {
		g = q
		h = L
		goto s
	}
	r = q
g:
	s = r
h:
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	Fn9540(m, 64, ag)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	goto f
p:
	aa = Fn11765(m, d)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = ab
	goto q
r:
	s = 0
	goto h
t:
	s = 0
	goto h
m:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if aj != 1 {
		f = c
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11607(m, c, ak)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	f = c
	goto b
n:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if ao != 1 {
		f = i
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn11607(m, i, ap)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	f = i
	goto b
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N == 0 {
		goto u
	}
	u = N
v:
	v = *(*int32)(unsafe.Add(a, uint32(t)+16))
	at = *(*int32)(unsafe.Add(a, uint32(t)+12))
	O = *(*int32)(unsafe.Add(a, uint32(v+(at|u)<<2)))
	if O == -1 {
		goto w
	}
	w = O + v
	P = *(*int32)(unsafe.Add(a, uint32(w)+20))
	if P == b {
		y = w
		goto i
	}
	j = w
	k = P
x:
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if au != u {
		goto d
	}
	if k == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)+12))
	av = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != av {
		goto d
	}
	aw = Fn27942(m, k+16, b+16, Q)
	a = m.M
	if aw == 0 {
		y = j
		goto i
	}
d:
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if R == -1 {
		goto y
	}
	x = R + v
	S = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if S != b {
		j = x
		k = S
		goto x
	}
	y = x
i:
	z = y
j:
	ax = *(*int32)(unsafe.Add(a, _consts[81]))
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = Fn11305(m, ax, z, ay)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	goto f
u:
	ar = Fn11765(m, b)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = as
	goto v
w:
	z = 0
	goto j
y:
	z = 0
	goto j
}
func Fn10107(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, s, t, u, v, w, x, b, y, g, z, A, l, e, d, n int32
	var h, o, p, i, c, B, q, C, f, j, r, D int32
	k = *(*int32)(unsafe.Add(a, _consts[84]))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if s == 92 {
		goto c
	}
	w = Fn11251(m, k, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = w
d:
	if b == 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y != 2 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if g&1 == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	A = *(*int32)(unsafe.Add(a, uint32(z+g)))
	if A != 0 {
		goto a
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = (l + 7) & -8
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(e) <= uint32(n-h) {
		goto g
	}
	o = e + 16
	p = n - d
	if uint32(p) < uint32(o) {
		goto h
	}
	i = p
i:
	c = Fn9485(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[86])) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + c
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q + e
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = q
	j = C
j:
	if j != 0 {
		goto k
	}
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if r&1 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
a:
	return b
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = Fn11249(m, k, l0+17, t-1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto d
	}
b:
	return 0
e:
	if g == 0 {
		goto f
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + e
	f = h
	j = l
	goto j
h:
	i = o
	goto i
k:
	base.MemoryFill(m, f, int32(0), j)
	goto l
m:
	D = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(D+r))) = f
	return b
}
func Fn10194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, o, p, h, i, j, q, r, s, t, u, v, w int32
	var x, y, z, A, k, B, c, C, D, l int32
	var d, E, n float64
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f == 3 {
		k = 2
		goto d
	}
	if uint32(f) < 4 {
		k = 3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = e
f:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != 10 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	b = y + 8
	goto f
e:
	return l + 28
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = D
	goto e
b:
	c = 3
	goto c
d:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+B)+8)) = k
	l = l1
	goto e
a:
	c = 2
	goto c
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if A == 0 {
		goto b
	}
	goto a
g:
	switch g - 3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
	case 5:
		goto l
	case 6:
		goto m
	default:
		goto b
	}
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if x == 0 {
		goto b
	}
	goto a
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if t == 3283 {
		goto a
	}
	u = Fn11660(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto n
	}
	if u == 0 {
		goto b
	}
	goto a
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if 1 < uint32(i) {
		goto a
	}
	j = 3
	if i == 0 {
		c = j
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if q != 48 {
		goto a
	}
	c = j
	goto c
j:
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(d, d) != 0 {
		goto o
	}
	n = d
p:
	if base.F64_eq(n, float64(0)) != 0 {
		goto b
	}
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o != 0 {
		goto a
	}
	goto b
o:
	Fn11636(m, 18)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(b)))
		n = E
		goto p
	}
n:
	return 0
}
func Fn10223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, c, o, p, x, y, z, q, A, B, d, e, C, D, f int32
	var E, r, g, h, i, s, t, u, j, v, k, F, G, H, I, J int32
	var K int32
	var L, N, O, P, l, n float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != z {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	return l1 + 28
c:
	I = Fn10216(m, l0, l1, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	return I
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 2
	return l1 + 28
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if C <= 57 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != E {
		goto a
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto f
	}
	h = d + r
	i = e + r
	s = f
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
f:
	if k == 0 {
		goto b
	}
	goto a
d:
	if base.F64_eq(n, l) != 0 {
		goto b
	}
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto o
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	l = O
	n = P
	goto d
g:
	switch o - 5 {
	case 0:
		goto n
	case 1:
		goto i
	default:
		goto c
	}
h:
	if p != 5 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(x)
	n = L
	goto d
o:
	if q != 4 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = N
	n = base.F64_convert_i32_s(A)
	goto d
p:
	F = Fn11707(m, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	if F != 0 {
		goto b
	}
	goto a
j:
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if D < 58 {
		goto p
	}
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto f
e:
	return 0
}
func Fn10240(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, w, c, o, p, x, y, z, q, A, B, d, e, C, D, f int32
	var E, r, g, h, i, s, t, u, j, v, k, F, G, H, I, J int32
	var K int32
	var L, N, O, P, l, n float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + w
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if y == z {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+K)+8)) = 3
	return l1 + 28
c:
	I = Fn10233(m, l0, l1, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	return I
a:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = 2
	return l1 + 28
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if B != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if C <= 57 {
		goto j
	}
k:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != E {
		goto b
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto f
	}
	h = d + r
	i = e + r
	s = f
l:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto m
	}
	k = t - u
f:
	if k != 0 {
		goto b
	}
	goto a
d:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
n:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto o
	}
	O = *(*float64)(unsafe.Add(a, uint32(c)))
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	l = O
	n = P
	goto d
g:
	switch o - 5 {
	case 0:
		goto n
	case 1:
		goto i
	default:
		goto c
	}
h:
	if p != 5 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	L = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(x)
	n = L
	goto d
o:
	if q != 4 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = N
	n = base.F64_convert_i32_s(A)
	goto d
p:
	F = Fn11707(m, d, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	if F == 0 {
		goto b
	}
	goto a
j:
	D = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if D < 58 {
		goto p
	}
	goto k
m:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto l
	}
	k = g
	goto f
e:
	return 0
}
func Fn10350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, i, j, b, s, e, k, t, u, v, c, w, x, y int32
	var z, d, A, f, B, C, g, l, D, E, h, F, n, G, o, H int32
	var I, J, K int32
	_ = y
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + r
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + j
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch s {
	case 0:
		goto f
	default:
		c = b
	case 10:
		goto g
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[87])))
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, c, c, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = c
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if A == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + C
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if l&65280 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D + 1
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = l0 + E
	F = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if F == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	o = G - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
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
f:
	Fn10097(m, j, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = b
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	k = e + 8
	t = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if t == 0 {
		c = k
		goto b
	}
	Fn10346(m, e, i, l1, l0)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		d = k
		goto h
	}
a:
	return 0
}
func Fn10453(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, b, h, p, q, i, j, k, r, s, t, u, v, w int32
	var x, y, z, A, B, l, C, c, D, E, n int32
	var d, F, o float64
	e = 3
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == e {
		l = e
		goto d
	}
	if uint32(g) < 4 {
		l = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = f
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if h != 10 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	b = z + 8
	goto f
e:
	return n + 28
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = E
	goto e
b:
	c = 2
	goto c
d:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = l
	n = l1
	goto e
a:
	c = 3
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	if B == 0 {
		goto b
	}
	goto a
g:
	switch h - 3 {
	case 0:
		goto a
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
	case 5:
		goto l
	case 6:
		goto m
	default:
		goto b
	}
	goto h
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto b
	}
	goto a
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+72))
	if u == 3283 {
		goto a
	}
	v = Fn11660(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto n
	}
	if v == 0 {
		goto b
	}
	goto a
k:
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if r != 48 {
		goto a
	}
	c = k
	goto c
j:
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(d, d) != 0 {
		goto o
	}
	o = d
p:
	if base.F64_eq(o, float64(0)) != 0 {
		goto b
	}
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p != 0 {
		goto a
	}
	goto b
o:
	Fn11636(m, 18)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		F = *(*float64)(unsafe.Add(a, uint32(b)))
		o = F
		goto p
	}
n:
	return 0
}
func Fn10476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, G, H, s, t, I, d, j, u, J, v, k, w, f, g, K int32
	var x, L, N, y, l, z, n, h, O, P, e, Q, o, R, S, A int32
	var T, U, V, c, i, W, B, X, Y, C, D, E, p, Z, q, aa int32
	var ab, b, F, ac int32
	r = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(G+H)))
	if s == r {
		goto f
	}
	c = s
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(c)+44))
	B = i + W + 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if X != 1 {
		goto h
	}
	E = B
i:
	p = E << 4
	Z = *(*int32)(unsafe.Add(a, _consts[88]))
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(Z-q) < uint32(p) {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = q + p
	b = q
	F = r
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac
	return l1 + 28
f:
	t = *(*int32)(unsafe.Add(a, _consts[84]))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(a, uint32(I)+16))
	j = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(j+(u|J)<<2)))
	if v == -1 {
		goto l
	}
	k = v + j
	w = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if w == d {
		n = k
		goto b
	}
	f = k
	g = w
m:
	K = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if K != u {
		goto a
	}
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != L {
		goto a
	}
	N = Fn27942(m, g+16, d+16, x)
	a = m.M
	if N == 0 {
		n = f
		goto b
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == -1 {
		goto n
	}
	l = y + j
	z = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if z != d {
		f = l
		g = z
		goto m
	}
	n = l
b:
	h = n
c:
	if h == 0 {
		goto o
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q != 2 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if o&1 != 0 {
		goto p
	}
	A = o
q:
	if A != 0 {
		goto d
	}
	Fn10109(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(U+V))) = e
	c = e
	goto g
l:
	h = 0
	goto c
n:
	h = 0
	goto c
o:
	O = Fn10477(m, l0, l1)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return O
	}
e:
	return 0
p:
	R = *(*int32)(unsafe.Add(a, _consts[85]))
	S = *(*int32)(unsafe.Add(a, uint32(R+o)))
	A = S
	goto q
h:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+60))
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(C) < uint32(i) {
		goto r
	}
	D = i
s:
	E = Y + B - D
	goto i
r:
	D = C
	goto s
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	aa = Fn10053(m, p)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	b = aa
	F = 262144
	goto k
}
func Fn10537(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, o, i, p, d, q, r, s, t, g, j, u, e, v int32
	var k, w, c, x, y, z, A, B, C, l, D, n, E, F, G int32
	var H int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + h
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if o&1 != 0 {
		goto d
	}
	if f == 0 {
		goto e
	}
	g = b
	j = f
f:
	if j&255 == 10 {
		goto g
	}
	e = g
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if v == 0 {
		c = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = e
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	z = Fn11300(m, y, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto c
	}
	Fn10086(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if C == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	n = D - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G + 28
d:
	switch f {
	case 0:
		goto i
	default:
	case 10:
		goto j
	}
k:
	d = Fn9460(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	c = b
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto k
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	c = b
	goto b
a:
	return 0
e:
	Fn10097(m, h, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	g = 25636024
	j = t
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	e = u + 8
	goto h
}
func Fn10791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, x, y, z, c, l, d, h, n, A, e, i, o, j, B, C int32
	var f, D, E, F, p, q, G, H, I, r, J, K, L, N, g, s int32
	var t, u, k, O, b, v, P int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto d
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y == 0 {
		goto e
	}
	c = l1
f:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if l != 8 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(r)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)+48))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, r, c, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	b = base.B2i32(L == 0)
a:
	v = b
h:
	P = m.G0
	m.G0 = P + 32
	return v
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10093(m, l2)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		c = 25636024
		goto f
	}
b:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if g < 0 {
		goto i
	}
	k = g
j:
	if uint32(t) <= uint32(k) {
		b = d
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(k+s)+16)))
	v = base.B2i32(O == 48)
	goto h
g:
	d = 1
	if l != 6 {
		b = d
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != 4 {
		goto k
	}
	q = c
l:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	g = G
	goto c
m:
	H = Fn11633(m, e, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	g = H
	goto c
k:
	if h == 10 {
		goto n
	}
	e = c
	i = h
o:
	o = i & 255
	if 6 <= uint32(o) {
		goto p
	}
	p = i
q:
	if p&255 != 4 {
		goto m
	}
	q = e
	goto l
n:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	e = n + 8
	i = A
	goto o
p:
	if o != 6 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	B = int32(*(*int8)(unsafe.Add(a, uint32(j)+16)))
	if 57 < B {
		b = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = 0
	D = Fn11629(m, j+16, C, f, f, f, f, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D != 4 {
		b = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	p = F
	goto q
i:
	u = t + g
	if u < 0 {
		b = d
		goto a
	}
	k = u
	goto j
}
func Fn10917(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, d, B, e, g, j, C, c, k, l, n, D, o, p, E, F int32
	var G, q, b, H, I, r, J, h, K, s, L, t, N, O, P, u int32
	var Q, v, R, S, f, T, U, w, V, i, W, x, X, y, Y, Z int32
	var aa, z int32
	A = m.G0
	d = A - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + B
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if g == 8 {
		u = e
		goto c
	}
	if g == 10 {
		goto f
	}
	c = e
	k = g
g:
	if k&255 == 8 {
		u = c
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if l == 10 {
		goto h
	}
	o = c
	p = l
i:
	switch p&255 - 2 {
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
		q = 8710061
	}
y:
	b = q
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	Fn11871(m, 8566236, d)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0+I)+8)) = r
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = l0 + J
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if K == r {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	if t != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn11795(m, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = P
z:
	m.G0 = d + 16
	return z
c:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = l0 + Q
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(v))) = f
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if T&64 != 0 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
	w = 262
B:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + V
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if W == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	y = X - 1
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	if y != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, Y)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto b
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = aa + 28
	goto z
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	c = j + 8
	k = C
	goto g
w:
	q = 8704188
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
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+16))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b = G + 16
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	o = n + 8
	p = D
	goto i
b:
	return 0
A:
	w = 6
	goto B
}
func Fn11383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, d, r, s, t, u, c, v, w, x, f, g, y, R, z, S int32
	var A, h, B, i, T, U, b, C, D, V, E, F, G, j, k, H int32
	var W, I, X, J, l, K, n, Y, L, e, Z, N, aa, ab, O, o int32
	var ac, p, ad, q, ae, af, P, ag, ah int32
	_ = ag
	Q = m.G0
	d = Q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, _consts[91]))
	if r == 0 {
		goto a
	}
	if l0 == r {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+260))
	c = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s == c {
		goto g
	}
	b = s
	C = t
h:
	D = *(*int32)(unsafe.Add(a, uint32(C)+264))
	V = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if V == b {
		goto i
	}
j:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y == 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[91]))
	e = *(*int32)(unsafe.Add(a, uint32(L)+180))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	N = 136
	if Z&N != N {
		goto k
	}
	if e == 0 {
		goto l
	}
	P = e
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	ag = Fn11283(m, P, l1, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
a:
	m.G0 = d + 16
	return
g:
	v = 16
	w = l1 + v
	x = u + v
	if w == x {
		goto n
	}
	if c == 0 {
		goto c
	}
	f = w
	g = x
	y = c
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[35]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[35]))))
	if z == A {
		goto p
	}
	i = z - A
d:
	if i == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[92]))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = U
	C = T
	goto h
n:
	i = 0
	goto d
c:
	i = base.B2i32(uint32(c) < uint32(c)) - base.B2i32(uint32(c) < uint32(c))
	goto d
p:
	h = 1
	B = y - h
	if B != 0 {
		f = f + h
		g = g + h
		y = B
		goto o
	}
	goto c
i:
	E = 16
	F = l1 + E
	G = D + E
	if F == G {
		goto q
	}
	if b == 0 {
		goto e
	}
	j = F
	k = G
	H = b
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[35]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[35]))))
	if I == J {
		goto s
	}
	n = I - J
f:
	if n == 0 {
		goto a
	}
	goto j
q:
	n = 0
	goto f
e:
	n = base.B2i32(uint32(b) < uint32(b)) - base.B2i32(uint32(b) < uint32(b))
	goto f
s:
	l = 1
	K = H - l
	if K != 0 {
		j = j + l
		k = k + l
		H = K
		goto r
	}
	goto e
k:
	if e != 0 {
		goto t
	}
	o = L
u:
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	ac = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac & -8388609
	goto a
t:
	Fn11312(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	Fn9482(m, e)
	a = m.M
	ab = m.ExcPending
	if ab == 0 {
		O = *(*int32)(unsafe.Add(a, _consts[91]))
		*(*int32)(unsafe.Add(a, uint32(O)+180)) = 0
		o = O
		goto u
	}
b:
	return
l:
	p = Fn9462(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	q = 0
	Fn11252(m, p, q, q, q)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, uint32(af)+180)) = p
	P = p
	goto m
}
func Fn11504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, l, e, n, o, O, P, aO, aP, aQ, Q, aR, R, S, T int32
	var U, p, V, aS, W, f, aT, q, r, s, X, Y, aU, aV, aW, Z int32
	var aX, t, aa, ab, ac, ad, aY, u, ae, aZ, a0, v, g, w, x, af int32
	var ag, a1, a2, a3, ah, a4, ai, aj, ak, al, y, am, a5, an, h, a6 int32
	var z, A, B, ao, ap, a7, a8, a9, aq, ba, C, ar, as, at, au, bb int32
	var D, av, bc, k, aw, bd, be, E, i, F, G, ax, ay, bf, bg, bh int32
	var az, bi, aA, aB, aC, aD, H, aE, bj, aF, j, bk, I, J, K, aG int32
	var aH, bl, bm, bn, aI, bo, L, aJ, aK, aL, aM, bp, N, aN, bq, c int32
	d = m.G0
	b = d + -64
	m.G0 = b
	if l0 == 0 {
		goto p
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a0 != 9 {
		goto q
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if aw == l2 {
		goto r
	}
	if l3 != aw {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = be
a:
	m.G0 = b - -64
	return c
p:
	l = 0
	if l1 == l {
		c = l
		goto a
	}
	e = d + -4
	n = *(*int32)(unsafe.Add(a, _consts[25]))
	if n == 0 {
		goto s
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if O != 1 {
		goto t
	}
	U = o
u:
	p = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if e != 0 {
		goto v
	}
w:
	if p == 0 {
		goto x
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aS + 16
b:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	if r == q {
		u = q
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if X == 1 {
		ad = s
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+24)))
	if aU&252 == 204 {
		goto y
	}
	t = s
	aa = X
z:
	switch aa - 1 {
	case 0:
		ad = t
		goto h
	case 1:
		goto A
	default:
		u = q
	}
g:
	ae = u
B:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn11871(m, 8929842, b)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto e
	}
	c = l
	goto a
i:
	W = 9355702
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	f = W
	goto b
s:
	if e != 0 {
		goto i
	}
	f = 9355702
	goto b
C:
	if e != 0 {
		goto i
	}
	f = 9355702
	goto b
t:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(P)+24)))
	if aO&252 == 204 {
		goto D
	}
	R = o
	S = O
E:
	T = 1
	if uint32(T) < uint32((S-T)&255) {
		goto C
	}
	U = R
	goto u
D:
	aP = *(*int32)(unsafe.Add(a, _consts[93]))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(aP+aQ<<2)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	R = Q
	S = aR
	goto E
v:
	if p != 0 {
		goto F
	}
	V = 9355702
G:
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	goto w
F:
	V = 9158084
	goto G
x:
	f = 9355702
	goto b
h:
	aY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	u = aY + 16
	goto g
A:
	ab = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ab != 0 {
		goto H
	}
	ac = 8675452
I:
	ae = ac
	goto B
y:
	aV = *(*int32)(unsafe.Add(a, _consts[93]))
	aW = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(aV+aW<<2)))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	t = Z
	aa = aX
	goto z
H:
	ac = ab + 16
	goto I
e:
	return 0
q:
	v = 0
	if l1 == v {
		c = v
		goto a
	}
	g = d + -4
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	if w == 0 {
		goto J
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if af != 1 {
		goto K
	}
	al = x
L:
	y = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if g != 0 {
		goto M
	}
N:
	if y == 0 {
		goto O
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = a5 + 16
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[25]))
	if A == z {
		D = z
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ao == 1 {
		au = B
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+24)))
	if a7&252 == 204 {
		goto P
	}
	C = B
	ar = ao
Q:
	switch ar - 1 {
	case 0:
		au = C
		goto k
	case 1:
		goto R
	default:
		D = z
	}
j:
	av = D
S:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	Fn11871(m, 8868059, d+-32)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto e
	}
	c = v
	goto a
l:
	an = 9355702
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	h = an
	goto c
J:
	if g != 0 {
		goto l
	}
	h = 9355702
	goto c
T:
	if g != 0 {
		goto l
	}
	h = 9355702
	goto c
K:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+24)))
	if a1&252 == 204 {
		goto U
	}
	ai = x
	aj = af
V:
	ak = 1
	if uint32(ak) < uint32((aj-ak)&255) {
		goto T
	}
	al = ai
	goto L
U:
	a2 = *(*int32)(unsafe.Add(a, _consts[93]))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(a2+a3<<2)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	ai = ah
	aj = a4
	goto V
M:
	if y != 0 {
		goto W
	}
	am = 9355702
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	goto N
W:
	am = 9158084
	goto X
O:
	h = 9355702
	goto c
k:
	bb = *(*int32)(unsafe.Add(a, uint32(au)+8))
	D = bb + 16
	goto j
R:
	as = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if as != 0 {
		goto Y
	}
	at = 8675452
Z:
	av = at
	goto S
P:
	a8 = *(*int32)(unsafe.Add(a, _consts[93]))
	a9 = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(a8+a9<<2)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	C = aq
	ar = ba
	goto Q
Y:
	at = as + 16
	goto Z
f:
	E = 0
	if l1 == E {
		c = E
		goto a
	}
	i = d + -4
	F = *(*int32)(unsafe.Add(a, _consts[25]))
	if F == 0 {
		goto aa
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ax != 1 {
		goto ab
	}
	aD = G
ac:
	H = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if i != 0 {
		goto ad
	}
ae:
	if H == 0 {
		goto af
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)+4))
	j = bj + 16
d:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+60))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[25]))
	if J == I {
		N = I
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if aG == 1 {
		aM = K
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+24)))
	if bl&252 == 204 {
		goto ag
	}
	L = K
	aJ = aG
ah:
	switch aJ - 1 {
	case 0:
		aM = L
		goto n
	case 1:
		goto ai
	default:
		N = I
	}
m:
	aN = N
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	Fn11871(m, 8868114, d+-48)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto e
	}
	c = E
	goto a
r:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = bd
	goto a
o:
	aF = 9355702
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	j = aF
	goto d
aa:
	if i != 0 {
		goto o
	}
	j = 9355702
	goto d
ak:
	if i != 0 {
		goto o
	}
	j = 9355702
	goto d
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+24)))
	if bf&252 == 204 {
		goto al
	}
	aA = G
	aB = ax
am:
	aC = 1
	if uint32(aC) < uint32((aB-aC)&255) {
		goto ak
	}
	aD = aA
	goto ac
al:
	bg = *(*int32)(unsafe.Add(a, _consts[93]))
	bh = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	az = *(*int32)(unsafe.Add(a, uint32(bg+bh<<2)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aA = az
	aB = bi
	goto am
ad:
	if H != 0 {
		goto an
	}
	aE = 9355702
ao:
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	goto ae
an:
	aE = 9158084
	goto ao
af:
	j = 9355702
	goto d
n:
	bp = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	N = bp + 16
	goto m
ai:
	aK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if aK != 0 {
		goto ap
	}
	aL = 8675452
aq:
	aN = aL
	goto aj
ag:
	bm = *(*int32)(unsafe.Add(a, _consts[93]))
	bn = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(bm+bn<<2)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	L = aI
	aJ = bo
	goto ah
ap:
	aL = aK + 16
	goto aq
}
func Fn11656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, e, f, b, g, p, c, h, i, q, j, d int32
	var k, r, s, l float64
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	e = n | o<<4&240
	if e != 68 {
		goto c
	}
	f = 1
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch b + f {
	case 0:
		goto d
	case 1:
		d = f
		goto b
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = p
e:
	h = base.I32_div_s(c, b)
	if c == h*b {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(c), base.F64_convert_i32_s(b))
a:
	j = 5
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	d = 0
b:
	return d
h:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(l, float64(0)) != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_convert_i32_s(q), l)
	goto a
j:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto k
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(s, base.F64_convert_i32_s(i))
	goto a
l:
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(k, float64(0)) != 0 {
		goto m
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(r, k)
	goto a
c:
	switch e - 69 {
	case 0:
		goto h
	default:
		d = 2
		goto b
	case 15:
		goto j
	case 16:
		goto l
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g != -2147483648 {
		c = g
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4746794007248502784
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	j = 4
	goto g
m:
	return 1
k:
	return 1
i:
	return 1
}
func Fn11671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, S, f, T, q, C, g, h, U, r, s, t, u, D, E, F int32
	var v, G, i, j, V, W, H, I, J, X, Y, k, b, c, l, K int32
	var n, o, Z, w, x, y, z, L, N, O, A, P, p, d, aa, ab int32
	var Q, ac, ad, ae, R, af, e int32
	B = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if S == 6 {
		goto g
	}
	j = Fn11646(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if W == 6 {
		goto h
	}
	H = j
	I = j
i:
	J = Fn11646(m, l1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	k = H
	b = I
	c = J
	l = J
j:
	if k == l {
		goto k
	}
	K = 16
	n = *(*int32)(unsafe.Add(a, uint32(k)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Z = base.B2i32(uint32(n) < uint32(o))
	if uint32(n) < uint32(o) {
		goto l
	}
	w = o
m:
	x = 0
	if w == x {
		p = x
		goto d
	}
	y = k + K
	z = l + K
	L = w
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if N == O {
		goto o
	}
	p = N - O
d:
	if p != 0 {
		d = p
		goto e
	}
	d = base.B2i32(uint32(o) < uint32(n)) - Z
e:
	if b == 0 {
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa&64 != 0 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = ab - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto c
	}
	Fn9438(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
c:
	if c == 0 {
		e = d
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ad&64 != 0 {
		e = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	R = ae - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		e = d
		goto b
	}
	Fn9438(m, c)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	e = d
b:
	return e
h:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = j
	b = j
	c = B
	l = Y
	goto j
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if T != 6 {
		H = f
		I = 0
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == f {
		goto p
	}
	C = 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = *(*int32)(unsafe.Add(a, uint32(q)+12))
	U = base.B2i32(uint32(g) < uint32(h))
	if uint32(g) < uint32(h) {
		goto q
	}
	r = h
r:
	s = 0
	if r == s {
		i = s
		goto f
	}
	t = f + C
	u = q + C
	D = r
s:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if E == F {
		goto t
	}
	i = E - F
f:
	if i != 0 {
		e = i
		goto b
	}
	return base.B2i32(uint32(h) < uint32(g)) - U
p:
	return 0
q:
	r = g
	goto r
t:
	v = 1
	G = D - v
	if G != 0 {
		t = t + v
		u = u + v
		D = G
		goto s
	}
	i = s
	goto f
a:
	return 0
k:
	d = B
	goto e
l:
	w = n
	goto m
o:
	A = 1
	P = L - A
	if P != 0 {
		y = y + A
		z = z + A
		L = P
		goto n
	}
	p = x
	goto d
}
func Fn11681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, c, j, k, d, e, l, n, o, f, p, q, r, s int32
	var t, u, v, w, x, y, z, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch i - 1 {
	case 0, 1:
		goto d
	case 2:
		goto e
	default:
		g = l0
	case 5:
		goto f
	case 7:
		goto g
	case 8:
		goto h
	}
i:
	m.G0 = b + 16
	return g
a:
	g = l1
	goto i
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+72))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, f, l1, 19)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r == -1 {
		goto j
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	if y == 0 {
		goto l
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*int8)(unsafe.Add(a, uint32(c)+16)))
	if j < 58 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto a
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = 0
	e = Fn11629(m, c+16, k, l1, l1, 1, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	if e != 0 {
		goto a
	}
	goto n
b:
	return 0
j:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11863(m, 2, 8565717, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z&254 == 4 {
		goto a
	}
	goto c
	goto c
}
func Fn11722(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, g, h, d, i, j, e, k, l, a, n, o, f, p, q int32
	if l0 <= 127 {
		goto c
	}
	if l0 <= 4095 {
		goto d
	}
	if 32767 < l0 {
		goto e
	}
	if l0 == 4096 {
		goto f
	}
	a = 232
a:
	n = *(*int32)(unsafe.Add(b, _consts[92]))
	o = *(*int32)(unsafe.Add(b, uint32(n+a)))
	f = Fn9663(m, o)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	q = 1
	*(*uint16)(unsafe.Add(b, uint32(f)+2)) = uint16(q)
	return f
g:
	a = 244
	goto a
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = Fn9669(m, 1)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = 15
	*(*uint16)(unsafe.Add(b, uint32(e)+2)) = uint16(l)
	return e
j:
	d = Fn9669(m, 1)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = 7
	*(*uint16)(unsafe.Add(b, uint32(d)+2)) = uint16(j)
	return d
f:
	c = Fn9669(m, 1)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	h = 12
	*(*uint16)(unsafe.Add(b, uint32(c)+2)) = uint16(h)
	return c
k:
	a = 252
	goto a
e:
	if l0 == 32768 {
		goto i
	}
	a = 236
	goto a
l:
	a = 212
	goto a
m:
	a = 120
	goto a
n:
	a = 220
	goto a
o:
	a = 216
	goto a
p:
	a = 240
	goto a
c:
	switch l0 - 3 {
	case 0, 2, 3, 4, 6, 7, 8, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60:
		goto h
	case 1:
		goto p
	case 5:
		goto g
	case 9:
		goto l
	case 13:
		goto o
	case 29:
		goto n
	case 61:
		goto m
	default:
		a = 248
		goto a
	}
d:
	if l0 == 128 {
		goto j
	}
	if l0 != 256 {
		goto k
	}
	a = 16
	goto a
b:
	return 0
}
func Fn11724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, g, z, l, A, c, b, B, C, D, h, n, o, E, F int32
	var p, G, H, i, I, d, q, J, j, e, r, s, k, t, u, f int32
	var K, L, v, w, N int32
	x = m.G0
	m.G0 = x - 32
	y = m.G0
	if y < 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(z) < 1073741824 {
		c = g
		goto b
	}
	l = Fn11492(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if l != 0 {
		c = l
		goto b
	}
	w = 0
e:
	N = m.G0
	m.G0 = N + 32
	return w
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = Fn9469(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn11458(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = D + h
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(base.B2i32(l2 != n))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 23222940
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 776
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	o = Fn11723(m, c, h, h, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	F = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*uint8)(unsafe.Add(a, uint32(b)+73)) = uint8(base.B2i32(F == 0))
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	G = *(*int32)(unsafe.Add(a, uint32(p)+20))
	H = *(*int32)(unsafe.Add(a, uint32(G)+56))
	i = m.T0[H].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(d)
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if q == d {
		f = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)+16))
	j = J + 8
	e = d
	r = q * 24
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s != 0 {
		goto g
	}
	k = e
h:
	t = 24
	u = r - t
	if u != 0 {
		j = j + t
		e = k
		r = u
		goto f
	}
	f = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	K = Fn11274(m, i, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		v = 0
		*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
		w = b
		goto e
	}
a:
	return 0
g:
	if s != 12 {
		f = e
		goto c
	}
	k = e + 1
	goto h
}
func Fn11766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, C, D, E, F, G, H, I, J, e, q, r int32
	var s, f, c, t, d, K, g, u, L, h, v, N, i, w, O, j int32
	var x, P, k, y, Q, z, A, R, B int32
	l = 5381
	if 8 <= uint32(l1) {
		goto g
	}
	c = l0
	t = l1
	d = l
h:
	switch t - 1 {
	case 0:
		z = c
		A = d
		goto a
	case 1:
		k = c
		y = d
		goto b
	case 2:
		j = c
		x = d
		goto c
	case 3:
		i = c
		w = d
		goto d
	case 4:
		h = c
		v = d
		goto e
	case 5:
		g = c
		u = d
		goto f
	case 6:
		goto i
	default:
		B = d
	}
j:
	return B | -2147483648
g:
	b = l0
	n = l1
	o = l
k:
	p = 7
	C = int32(*(*int8)(unsafe.Add(a, uint32(b+p))))
	D = int32(*(*int8)(unsafe.Add(a, uint32(b+6))))
	E = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	F = int32(*(*int8)(unsafe.Add(a, uint32(b+4))))
	G = int32(*(*int8)(unsafe.Add(a, uint32(b+3))))
	H = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	I = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	J = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = 33
	q = C + (D+(E+(F+(G+(H+(I+(J+o*e)*e)*e)*e)*e)*e)*e)*e
	r = 8
	s = b + r
	f = n - r
	if uint32(p) < uint32(f) {
		b = s
		n = f
		o = q
		goto k
	}
	c = s
	t = f
	d = q
	goto h
a:
	R = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	B = R + A*33
	goto j
b:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	z = k + 1
	A = Q + y*33
	goto a
c:
	P = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	k = j + 1
	y = P + x*33
	goto b
d:
	O = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	j = i + 1
	x = O + w*33
	goto c
e:
	N = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	i = h + 1
	w = N + v*33
	goto d
f:
	L = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	h = g + 1
	v = L + u*33
	goto e
i:
	K = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	g = c + 1
	u = K + d*33
	goto f
}
func Fn11817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, U, V, b, q, W, X, Y, r, Z, s, aa, t, u, e, ab int32
	var ac, v, j, f, w, c, x, ad, g, y, ae, z, d, A, af, ag int32
	var ah, B, ai, C, aj, D, E, h, ak, al, F, k, l, G, am, an int32
	var ao, H, ap, aq, I, J, K, ar, as, at, L, au, N, av, O, P int32
	var i, aw, ax, Q, n, o, R, ay, az, aA, S, aB, aC, T, aD int32
	_ = V
	p = 25637248
	U = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[96])) = U
	V = 25637200
	b = int32(uint32(l0) >> 3)
	q = 0
	W = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	if W&4 != 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, _consts[98]))
	aa = *(*int32)(unsafe.Add(a, _consts[99]))
	t = *(*int32)(unsafe.Add(a, uint32(s+(aa|b)<<2)))
	if t == -1 {
		j = q
		goto b
	}
	u = t
m:
	e = u + s
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ab != b {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if ac != 0 {
		goto e
	}
	f = e
f:
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	c = w & -4
	switch w&3 - 1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	T = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	aD = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (aD - T) >> 4
	return
b:
	f = j
	goto f
l:
	X = *(*int32)(unsafe.Add(a, _consts[100]))
	if uint32(b) < uint32(X) {
		goto p
	}
q:
	f = 0
	goto f
p:
	Y = *(*int32)(unsafe.Add(a, _consts[98]))
	r = Y + b<<4
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if Z != 0 {
		j = r
		goto b
	}
	goto q
r:
	j = q
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if v != -1 {
		u = v
		goto m
	}
	goto r
n:
	K = 0
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ar&4 != 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(N+(av|b)<<2)))
	if O == -1 {
		n = K
		goto c
	}
	P = O
t:
	i = P + N
	aw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aw != b {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if ax != 0 {
		goto g
	}
	o = i
h:
	R = *(*int32)(unsafe.Add(a, _consts[96]))
	ay = *(*int32)(unsafe.Add(a, _consts[101]))
	if R == ay {
		goto u
	}
	S = R
v:
	*(*int32)(unsafe.Add(a, uint32(S))) = o
	aB = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = 13
	aC = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = aC + 16
	goto a
o:
	x = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if x == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = ad
	y = x * 24
w:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if ae == 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z&3 != 1 {
		goto i
	}
	d = z & -4
	A = 0
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if af&4 != 0 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(C+(aj|b)<<2)))
	if D == -1 {
		k = A
		goto d
	}
	E = D
y:
	h = E + C
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ak != b {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if al != 0 {
		goto j
	}
	l = h
k:
	G = *(*int32)(unsafe.Add(a, _consts[96]))
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	if G == am {
		goto z
	}
	H = G
A:
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	ap = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 13
	aq = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, _consts[96])) = aq + 16
i:
	I = 24
	J = y - I
	if J != 0 {
		g = g + I
		y = J
		goto w
	}
	goto a
d:
	l = k
	goto k
x:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(b) < uint32(ag) {
		goto B
	}
C:
	l = 0
	goto k
B:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = ah + b<<4
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ai != 0 {
		k = B
		goto d
	}
	goto C
D:
	k = A
	goto d
j:
	F = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if F != -1 {
		E = F
		goto y
	}
	goto D
z:
	Fn11217(m, p)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		ao = *(*int32)(unsafe.Add(a, _consts[96]))
		H = ao
		goto A
	}
E:
	return
c:
	o = n
	goto h
s:
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(b) < uint32(as) {
		goto F
	}
G:
	o = 0
	goto h
F:
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = at + b<<4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if au != 0 {
		n = L
		goto c
	}
	goto G
H:
	n = K
	goto c
g:
	Q = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if Q != -1 {
		P = Q
		goto t
	}
	goto H
u:
	Fn11217(m, p)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto E
	}
	aA = *(*int32)(unsafe.Add(a, _consts[96]))
	S = aA
	goto v
}
func Fn11930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, b, c, h, i, t, u, v, w, x, y, z, A, B, C int32
	var j, k, d, l, D, E, F, G, H, n, o, e, p, q, I, f int32
	var J, K, r int32
	var L int64
	_ = B
	g = 0
	s = m.G0
	b = s - 224
	m.G0 = b
	c = g
	h = -1
	i = g
c:
	if h != 1 {
		goto d
	}
	d = c
	l = i
e:
	if l == 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, _consts[102])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn11761(m, b+180)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	F = *(*int32)(unsafe.Add(a, _consts[103]))
	Fn11931(m, l1, F, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
h:
	m.G0 = b + 224
	return r
a:
	H = int32(m.ExcTag)
	L = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto i
	}
	m.ExcPending = 1
j:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	t = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	u = Fn27955(m, t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if u != v {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	Fn11754(m, b+180, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+209)) = uint8(A)
	B = 25636280
	C = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = b + 16
	j = b + 16
	k = b + 12
	if k == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	d = C
	l = 0
	goto e
k:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	w = Fn11928(m, l0, l1, 400)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	r = w
	goto h
l:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d
	Fn8944(m, b+180)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
i:
	n = int32(L)
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	p = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if q == 0 {
		goto b
	}
	if p == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if I == p {
		goto m
	}
	f = 0
n:
	if f != 0 {
		goto o
	}
	Fn12098(m, e, o)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f = q
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+220))
	c = J
	h = f
	i = o
	goto c
}
func Fn11954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, d, i, j, k, u, v, w, b, c, l, n, o, x, y, z int32
	var e, h, p, q, r, A, B, C, s, D, t, f int32
	_ = D
	g = 0
	if uint32(l1) < uint32(l2) {
		goto b
	}
c:
	f = 1
a:
	return f
b:
	d = l1
d:
	i = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	j = i & 255
	if 0 <= i {
		goto e
	}
	k = d + 4
	if uint32(l2) <= uint32(k) {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	b = u | (j<<24&2130706432 | v<<16 | w<<8)
	c = k
g:
	if uint32(l2) <= uint32(c) {
		f = g
		goto a
	}
	l = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	n = l & 255
	if 0 <= l {
		goto h
	}
	o = c + 4
	if uint32(l2) <= uint32(o) {
		f = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = o
	h = x | (n<<24&2130706432 | y<<16 | z<<8)
i:
	p = b + h
	if uint32(l2-e) < uint32(p) {
		f = g
		goto a
	}
	if 3 <= uint32(b) {
		goto j
	}
	s = b
k:
	D = Fn11955(m, l0+8268, s, e, b, b+e, h)
	a = m.M
	t = e + p
	if uint32(t) < uint32(l2) {
		d = t
		goto d
	}
	goto c
e:
	b = j
	c = d + 1
	goto g
f:
	return 0
h:
	e = c + 1
	h = n
	goto i
j:
	q = e + b
	r = 2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(q-r))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q-1))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	s = b + A<<4 + (B+C)<<(uint(r)%32)
	goto k
}
func Fn11995(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, n, b, j, x, y, o, z, d, A, p, B, C, D, e int32
	var E, q, F, G, H, f, I, r, J, K, L, g, N, s, O, P int32
	var Q, h, R, t, S, T, U, i, V, u, W, X, k, Y, Z, v int32
	var l int32
	w = m.G0
	c = w - 16
	m.G0 = c
	n = Fn27955(m, l0)
	a = m.M
	if uint32(n) < 6 {
		goto a
	}
	b = l0 + n
	j = b - 6
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(j+4))))
	if x^1482184792|(y^22616) != 0 {
		goto a
	}
	o = 100
c:
	z = m.G0
	d = z - 16
	m.G0 = d
d:
	A = Fn27721(m, d+12, 4)
	a = m.M
	if A != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(p) < 4 {
		goto d
	}
	m.G0 = d + 16
	B = base.I32_rem_u_s(p, int32(62))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	D = m.G0
	e = D - 16
	m.G0 = e
f:
	E = Fn27721(m, e+12, 4)
	a = m.M
	if E != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(q) < 4 {
		goto f
	}
	m.G0 = e + 16
	F = base.I32_rem_u_s(q, int32(62))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(b-5))) = uint8(G)
	H = m.G0
	f = H - 16
	m.G0 = f
h:
	I = Fn27721(m, f+12, 4)
	a = m.M
	if I != 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(r) < 4 {
		goto h
	}
	m.G0 = f + 16
	J = base.I32_rem_u_s(r, int32(62))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(b-4))) = uint8(K)
	L = m.G0
	g = L - 16
	m.G0 = g
j:
	N = Fn27721(m, g+12, 4)
	a = m.M
	if N != 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(s) < 4 {
		goto j
	}
	m.G0 = g + 16
	O = base.I32_rem_u_s(s, int32(62))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(b-3))) = uint8(P)
	Q = m.G0
	h = Q - 16
	m.G0 = h
l:
	R = Fn27721(m, h+12, 4)
	a = m.M
	if R != 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if uint32(t) < 4 {
		goto l
	}
	m.G0 = h + 16
	S = base.I32_rem_u_s(t, int32(62))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(b-2))) = uint8(T)
	U = m.G0
	i = U - 16
	m.G0 = i
n:
	V = Fn27721(m, i+12, 4)
	a = m.M
	if V != 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(u) < 4 {
		goto n
	}
	m.G0 = i + 16
	W = base.I32_rem_u_s(u, int32(62))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[104]))))
	*(*uint8)(unsafe.Add(a, uint32(b-1))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(c))) = 384
	k = Fn12033(m, l0, 335564800, c)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto p
	}
	if 0 <= k {
		l = k
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	if Z != 20 {
		l = k
		goto b
	}
	v = o - 1
	if v != 0 {
		o = v
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = 20
q:
	l = -1
b:
	m.G0 = c + 16
	return l
a:
	*(*int32)(unsafe.Add(a, _consts[19])) = 28
	goto q
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	return 0
}
func Fn12172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, b, y, z, d, e, A, f, g, B, h, i, C, j int32
	var k, D, l, n, E, o, p, F, q, G, r, H, c, s, t, I int32
	var u, J int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[105]))
	b = m.T0[x].(func(*base.Module, int32) int32)(m, 80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	t = 0
f:
	u = t
g:
	J = m.G0
	m.G0 = J + 32
	return u
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn12165(m, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		u = 0
		goto g
	}
a:
	return 0
e:
	base.MemoryFill(m, b, int32(0), int32(80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	z = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto h
	}
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f != 0 {
		goto j
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if h != 0 {
		goto l
	}
m:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l != 0 {
		goto p
	}
q:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if o != 0 {
		goto r
	}
s:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q != 0 {
		goto t
	}
u:
	t = b
	goto f
h:
	e = Fn12622(m, d)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 0 {
		goto b
	}
	goto i
j:
	g = Fn12622(m, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	if g == 0 {
		goto b
	}
	goto k
l:
	i = Fn12622(m, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	if i == 0 {
		goto b
	}
	goto m
n:
	k = Fn12622(m, j)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		goto b
	}
	goto o
p:
	n = Fn12622(m, l)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	if n == 0 {
		goto b
	}
	goto q
r:
	p = Fn12622(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	if p == 0 {
		goto b
	}
	goto s
t:
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = Fn12455(m, q, G, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	c = r
v:
	if c != 0 {
		goto w
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	goto u
w:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s != 0 {
		c = s
		goto v
	}
	goto c
	goto c
}
func Fn12263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var l, f, d, c, h, e, g, n, o, i, j, p, q, r, k, s int32
	var a int32
	l = m.G0
	f = l - 16
	m.G0 = f
	d = int32(*(*int8)(unsafe.Add(b, uint32(l1)+1)))
	if -65 < d {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32(c) <= 223 {
		goto d
	}
	h = int32(*(*int8)(unsafe.Add(b, uint32(l1)+2)))
	if -65 < h {
		goto b
	}
	if uint32(c) <= 239 {
		goto e
	}
	o = int32(*(*int8)(unsafe.Add(b, uint32(l1)+3)))
	if -65 < o {
		goto b
	}
	if c == 240 {
		goto f
	}
	i = 4
	if uint32(c) < 244 {
		a = i
		goto a
	}
	if c != 244 {
		goto b
	}
	if uint32(d) < 4294967184 {
		a = i
		goto a
	}
b:
	j = 0
	p = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(p)+52)))
	if q&32 != 0 {
		a = j
		goto a
	}
	Fn12325(m, l0, 81)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	s = *(*int32)(unsafe.Add(b, uint32(k)+52))
	*(*int32)(unsafe.Add(b, uint32(k)+52)) = s | 32
	a = j
a:
	m.G0 = f + 16
	return a
d:
	if uint32(c) < 194 {
		goto b
	}
	a = 2
	goto a
e:
	e = 3
	switch c - 224 {
	case 0:
		goto g
	default:
		a = e
		goto a
	case 13:
		goto h
	case 15:
	}
	if d != -65 {
		a = e
		goto a
	}
	if uint32(h) < 4294967230 {
		a = e
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(f))) = l2
	g = 0
	Fn12326(m, l0, 1, 9, 3, g, g, g, g, 8580213, f)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	a = e
	goto a
h:
	if 4294967199 < uint32(d) {
		goto b
	}
	a = e
	goto a
g:
	if uint32(d) < 4294967200 {
		goto b
	}
	a = e
	goto a
c:
	return 0
f:
	if uint32(d) < 4294967184 {
		goto b
	}
	a = 4
	goto a
}
func Fn12309(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, p, d, F, q, e, j, r, G, s, t, f, u, k, v int32
	var b, c, w, x, y, z, H, g, h, I, A, i, B, C, l, D int32
	var E, J int32
	_ = I
	n = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	o = n - l1
	if 0 < l1 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = o
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+484))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	q = n
d:
	e = q - 1
	j = F + e*20
	r = *(*int32)(unsafe.Add(a, uint32(p+e<<3)))
	if r == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = t & (f - 1)
	k = s + u<<3
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if v == 0 {
		goto f
	}
	b = k
	c = 0
	w = u
	x = v
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 2147483647 {
		goto h
	}
	if x != t {
		g = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(p+y<<3)))
	if H == r {
		E = b
		goto i
	}
	g = c
a:
	h = w + 1
	I = base.B2i32(h == f)
	if h == f {
		goto j
	}
	A = h
k:
	if h == f {
		goto l
	}
	i = b + 8
m:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B != 0 {
		b = i
		c = g
		w = A
		x = B
		goto g
	}
	C = i
	l = g
n:
	if l != 0 {
		goto o
	}
	D = C
p:
	E = D
i:
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = J
q:
	if o < e {
		q = e
		goto d
	}
	goto c
e:
	G = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	goto q
f:
	C = k
	l = 0
	goto n
h:
	if c != 0 {
		goto r
	}
	z = b
s:
	g = z
	goto a
r:
	z = c
	goto s
j:
	A = 0
	goto k
l:
	i = s
	goto m
o:
	D = l
	goto p
}
func Fn12404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, C, D, E, F, b, G, u, H, v, I, f, j, k, l, n int32
	var w, J, x, c, K, g, d, o, p, q, r, y, L, z, e, N int32
	var A, O, P, B, Q, R, S, T, s, h, U int32
	var t int64
	i = 0
	C = m.G0
	m.G0 = C - 32
	D = m.G0
	if D < i {
		goto i
	}
	if l0 != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, _consts[105]))
	b = m.T0[F].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b == 0 {
		s = i
		goto f
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	if l1 != 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto n
	}
o:
	if l0 == 0 {
		goto p
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
		goto q
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == k {
		goto r
	}
	if j == 0 {
		goto s
	}
	if k == 0 {
		goto t
	}
	l = j
	n = k
u:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if w != J {
		goto v
	}
	x = 1
	if w != 0 {
		l = l + x
		n = n + x
		goto u
	}
	c = 1
b:
	if c != 0 {
		goto w
	}
x:
	g = f
g:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto y
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == p {
		goto z
	}
	if o == 0 {
		goto A
	}
	if p == 0 {
		goto B
	}
	q = o
	r = p
C:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if y != L {
		goto D
	}
	z = 1
	if y != 0 {
		q = q + z
		r = r + z
		goto C
	}
	e = 1
c:
	if e == 0 {
		g = d
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		g = d
		goto g
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto E
	}
F:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto G
	}
h:
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[S].(func(*base.Module, int32))(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	s = 0
f:
	h = s
e:
	U = m.G0
	m.G0 = U + 32
	return h
i:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	h = b
	goto e
j:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != 1 {
		s = i
		goto f
	}
	goto k
a:
	return 0
l:
	u = Fn12622(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	if u == 0 {
		goto d
	}
	goto m
n:
	v = Fn12622(m, l2)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	if v == 0 {
		goto d
	}
	goto o
p:
	h = b
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	h = b
	goto e
r:
	c = 1
	goto b
s:
	c = 0
	goto b
t:
	c = 0
	goto b
v:
	c = 0
	goto b
w:
	K = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if K != 0 {
		goto d
	}
	goto x
z:
	e = 1
	goto c
A:
	e = 0
	goto c
B:
	e = 0
	goto c
D:
	e = 0
	goto c
E:
	O = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[O].(func(*base.Module, int32))(m, A)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto F
G:
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[Q].(func(*base.Module, int32))(m, B)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn12539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, q, r, s, b, t, u, e, f, v, g, h, w, i, j, x int32
	var y, z, A, B, k, C, D, l, E, F, n, G, H, I, o, p int32
	var J int32
	var c int64
	d = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < d {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	o = d
f:
	p = o
g:
	J = m.G0
	m.G0 = J + 32
	return p
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto h
	}
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g != 0 {
		goto j
	}
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	p = b
	goto g
b:
	Fn12449(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12535(m, z, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 0 {
		goto n
	}
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if l != 0 {
		goto p
	}
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n != 0 {
		goto r
	}
c:
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[H].(func(*base.Module, int32))(m, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	o = 0
	goto f
h:
	f = Fn12622(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f == 0 {
		goto b
	}
	goto i
j:
	h = Fn12622(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	if h == 0 {
		goto b
	}
	goto k
l:
	j = Fn12536(m, 0, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if j == 0 {
		goto b
	}
	goto m
n:
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto o
p:
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[E].(func(*base.Module, int32))(m, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto q
r:
	Fn12801(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12543(m *base.Module, l0 int32) {
	a := m.M
	var q, L, c, N, r, d, s, O, P, Q, R, S, b, t, e, u int32
	var f, T, v, w, n, x, U, V, W, g, y, h, z, i, X, A int32
	var B, o, C, Y, Z, aa, j, D, k, E, l, ab, F, G, p, H int32
	var ac, ad, ae, af, ag, I, ah, ai, J, aj, ak, K, al, am, an, ao int32
	if l0 != 0 {
		goto i
	}
j:
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if q != 0 {
		goto k
	}
	c = 0
l:
	Fn12449(m, l0)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if r != 0 {
		goto m
	}
n:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto o
	}
	if b != 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if I != 0 {
		goto r
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if J == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[aj].(func(*base.Module, int32))(m, J)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if K != 0 {
		goto t
	}
c:
	an = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[an].(func(*base.Module, int32))(m, l0)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(q)+80))
	c = L
	goto l
a:
	return
m:
	d = r
u:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[P].(func(*base.Module, int32))(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[R].(func(*base.Module, int32))(m, d)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if s != 0 {
		d = s
		goto u
	}
	goto n
o:
	if b == 0 {
		goto d
	}
	t = -1
	if b == 0 {
		n = t
		goto e
	}
	e = c
v:
	if e == 0 {
		n = t
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if u != 0 {
		goto w
	}
x:
	w = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if w != 0 {
		e = w
		goto v
	}
	n = 0
e:
	x = n
y:
	if x != 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	V = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[V].(func(*base.Module, int32))(m, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto f
	}
	y = -1
	if g == 0 {
		o = y
		goto g
	}
	h = c
z:
	if h == 0 {
		o = y
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if z != 0 {
		goto A
	}
B:
	B = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if B != 0 {
		h = B
		goto z
	}
	o = 0
g:
	C = o
C:
	if C != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Z = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[Z].(func(*base.Module, int32))(m, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == 0 {
		goto b
	}
	D = -1
	if j == 0 {
		p = D
		goto h
	}
	k = c
D:
	if k == 0 {
		p = D
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if E != 0 {
		goto E
	}
F:
	G = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if G != 0 {
		k = G
		goto D
	}
	p = 0
h:
	H = p
G:
	if H != 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ad = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[ad].(func(*base.Module, int32))(m, ac)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto b
w:
	f = u
H:
	if uint32(b) < uint32(f+20) {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(uint32(T) < uint32(b)) {
		x = 1
		goto y
	}
I:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		f = v
		goto H
	}
	goto x
A:
	i = z
J:
	if uint32(g) < uint32(i+20) {
		goto K
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if !(uint32(X) < uint32(g)) {
		C = 1
		goto C
	}
K:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A != 0 {
		i = A
		goto J
	}
	goto B
E:
	l = E
L:
	if uint32(j) < uint32(l+20) {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(uint32(ab) < uint32(j)) {
		H = 1
		goto G
	}
M:
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if F != 0 {
		l = F
		goto L
	}
	goto F
p:
	af = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[af].(func(*base.Module, int32))(m, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto q
r:
	ah = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[ah].(func(*base.Module, int32))(m, I)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto s
t:
	al = *(*int32)(unsafe.Add(a, _consts[16]))
	m.T0[al].(func(*base.Module, int32))(m, K)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bB, i, j, am, an, b, ao, k, r, bC, s, bD, ap, aq, ar int32
	var as, D, at, au, av, E, aw, ax, ay, az, t, F, aA, G, aB, aC int32
	var aD, H, aE, aF, I, J, K, aG, aH, L, N, O, aI, bE, bF, bG int32
	var d, aJ, l, u, v, bH, w, bI, aK, aL, aM, aN, P, aO, aP, aQ int32
	var Q, aR, aS, aT, aU, x, R, aV, S, aW, aX, aY, T, aZ, a0, U int32
	var V, W, a1, a2, X, Y, Z, a3, bJ, bK, bL, e, a4, n, y, o int32
	var bM, z, bN, a5, a6, a7, a8, aa, a9, ba, bb, ab, bc, bd, be, bf int32
	var bg, ac, bh, bi, ad, ae, af, bj, bO, bP, bQ, f, bk, p, A, q int32
	var bR, B, bS, bl, bm, bn, bo, ag, bp, bq, br, ah, bs, bt, bu, bv int32
	var bw, ai, bx, by, aj, ak, al, bz, bT, bU, bV, g, bA, C, bW, bX int32
	var c int32
	_ = bW
	h = 0
	bB = m.G0
	i = bB - 16
	m.G0 = i
	if l0 == h {
		c = h
		goto a
	}
	if l1 == 0 {
		c = h
		goto a
	}
	if l2 == 0 {
		c = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j == 0 {
		c = h
		goto a
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = am
	an = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if an == am {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if b == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ao == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(ao)+40))
	if k == 0 {
		goto h
	}
	r = 0
	bC = m.G0
	s = bC - 16
	m.G0 = s
	if k == r {
		d = r
		goto c
	}
	if j == 0 {
		d = r
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if bD == 0 {
		d = r
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aq = base.I32_rotl(ap, int32(15))
	ar = ap ^ 15104
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as != 0 {
		goto l
	}
	ay = aq
	az = ar
m:
	t = az * 9
	F = base.I32_rotl(ay+t, int32(7)) * 5
	if b == 0 {
		I = F
		J = t
		goto i
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aA == 0 {
		I = F
		J = t
		goto i
	}
	G = b + 1
	aB = aA
	aC = F
	aD = t
n:
	H = (aD + aB&255) * 9
	aE = base.I32_rotl(H+aC, int32(7)) * 5
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aF != 0 {
		G = G + 1
		aB = aF
		aC = aE
		aD = H
		goto n
	}
	I = aE
	J = H
i:
	K = 0
	aG = J * 9
	aH = 5
	L = base.I32_rotl(I+aG, int32(7)) * aH
	N = L ^ aG + base.I32_rotl(L, int32(14))
	O = N ^ L + base.I32_rotl(N, int32(26))
	aI = O ^ N + base.I32_rotl(O, aH)
	bE = Fn12225(m, k, j, b, K, aI^O+base.I32_rotl(aI, int32(24)), s+12)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if bF == K {
		d = K
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	d = bG
c:
	m.G0 = s + 16
	if d != 0 {
		c = d
		goto a
	}
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aJ == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(aJ)+40))
	if l == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = 0
	bH = m.G0
	w = bH - 16
	m.G0 = w
	if l == v {
		e = v
		goto d
	}
	if u == 0 {
		e = v
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if bI == 0 {
		e = v
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aL = base.I32_rotl(aK, int32(15))
	aM = aK ^ 15104
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aN != 0 {
		goto o
	}
	aT = aL
	aU = aM
p:
	x = aU * 9
	R = base.I32_rotl(aT+x, int32(7)) * 5
	if b == 0 {
		U = R
		V = x
		goto j
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aV == 0 {
		U = R
		V = x
		goto j
	}
	S = b + 1
	aW = aV
	aX = R
	aY = x
q:
	T = (aY + aW&255) * 9
	aZ = base.I32_rotl(T+aX, int32(7)) * 5
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if a0 != 0 {
		S = S + 1
		aW = a0
		aX = aZ
		aY = T
		goto q
	}
	U = aZ
	V = T
j:
	W = 0
	a1 = V * 9
	a2 = 5
	X = base.I32_rotl(U+a1, int32(7)) * a2
	Y = X ^ a1 + base.I32_rotl(X, int32(14))
	Z = Y ^ X + base.I32_rotl(Y, int32(26))
	a3 = Z ^ Y + base.I32_rotl(Z, a2)
	bJ = Fn12225(m, l, u, b, W, a3^Z+base.I32_rotl(a3, int32(24)), w+12)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if bK == W {
		e = W
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	e = bL
d:
	m.G0 = w + 16
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = e
a:
	m.G0 = i + 16
	return c
b:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if a4 == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(a4)+40))
	if n == 0 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = 0
	bM = m.G0
	z = bM - 16
	m.G0 = z
	if n == o {
		f = o
		goto e
	}
	if y == 0 {
		f = o
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if bN == 0 {
		f = o
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a6 = base.I32_rotl(a5, int32(15))
	a7 = a5 ^ 15104
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a8 != 0 {
		goto r
	}
	be = a6
	bf = a7
s:
	bg = bf * 9
	ac = 0
	bh = bg * 9
	bi = 5
	ad = base.I32_rotl(base.I32_rotl(be+bg, int32(7))*5+bh, int32(7)) * bi
	ae = ad ^ bh + base.I32_rotl(ad, int32(14))
	af = ae ^ ad + base.I32_rotl(ae, int32(26))
	bj = af ^ ae + base.I32_rotl(af, bi)
	bO = Fn12225(m, n, y, o, ac, bj^af+base.I32_rotl(bj, int32(24)), z+12)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if bP == ac {
		f = ac
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	f = bQ
e:
	m.G0 = z + 16
	if f != 0 {
		c = f
		goto a
	}
k:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if bk == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(bk)+40))
	if p == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = 0
	bR = m.G0
	B = bR - 16
	m.G0 = B
	if p == q {
		g = q
		goto f
	}
	if A == 0 {
		g = q
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if bS == 0 {
		g = q
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bm = base.I32_rotl(bl, int32(15))
	bn = bl ^ 15104
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bo != 0 {
		goto t
	}
	bu = bm
	bv = bn
u:
	bw = bv * 9
	ai = 0
	bx = bw * 9
	by = 5
	aj = base.I32_rotl(base.I32_rotl(bu+bw, int32(7))*5+bx, int32(7)) * by
	ak = aj ^ bx + base.I32_rotl(aj, int32(14))
	al = ak ^ aj + base.I32_rotl(ak, int32(26))
	bz = al ^ ak + base.I32_rotl(al, by)
	bT = Fn12225(m, p, A, q, ai, bz^al+base.I32_rotl(bz, int32(24)), B+12)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if bU == ai {
		g = ai
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(bT)+16))
	g = bV
f:
	m.G0 = B + 16
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	c = g
	goto a
l:
	D = j + 1
	at = as
	au = aq
	av = ar
v:
	E = (av + at&255) * 9
	aw = base.I32_rotl(E+au, int32(7)) * 5
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ax != 0 {
		D = D + 1
		at = ax
		au = aw
		av = E
		goto v
	}
	ay = aw
	az = E
	goto m
o:
	P = u + 1
	aO = aN
	aP = aL
	aQ = aM
w:
	Q = (aQ + aO&255) * 9
	aR = base.I32_rotl(Q+aP, int32(7)) * 5
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aS != 0 {
		P = P + 1
		aO = aS
		aP = aR
		aQ = Q
		goto w
	}
	aT = aR
	aU = Q
	goto p
r:
	aa = y + 1
	a9 = a8
	ba = a6
	bb = a7
x:
	ab = (bb + a9&255) * 9
	bc = base.I32_rotl(ab+ba, int32(7)) * 5
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if bd != 0 {
		aa = aa + 1
		a9 = bd
		ba = bc
		bb = ab
		goto x
	}
	be = bc
	bf = ab
	goto s
g:
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = bA
	C = 0
	bW = Fn12533(m, l0, l2, 534, 2, bA, C, C, C, 9309384, i)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto y
	}
	c = C
	goto a
t:
	ag = A + 1
	bp = bo
	bq = bm
	br = bn
z:
	ah = (br + bp&255) * 9
	bs = base.I32_rotl(ah+bq, int32(7)) * 5
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bt != 0 {
		ag = ag + 1
		bp = bt
		bq = bs
		br = ah
		goto z
	}
	bu = bs
	bv = ah
	goto u
y:
	return 0
}
func Fn12574(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, A, d, c, B, f, p, C, q, r, s, D, E, t, u, g int32
	var F, G, b, v, h, j, k, w, H, I, J, K, L, i, l, x int32
	var y, n, z, e int32
	_ = F
	o = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	if l0 == o {
		goto e
	}
	c = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if B <= 0 {
		e = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
		e = c
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		b = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if C != 4 {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if q == 0 {
		b = c
		goto a
	}
	r = 0
	s = Fn12776(m, q, r, r)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	if 0 < s {
		b = c
		goto a
	}
	if s == -5 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	g = 0
	F = Fn12533(m, l0, t, 504, 2, u, g, g, g, 9316042, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	b = g
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v <= 0 {
		e = b
		goto b
	}
	h = v - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	k = j + h*12
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	if w == 0 {
		i = h
		l = j
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if H != 4 {
		i = h
		l = j
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Fn12775(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = K
	l = L
d:
	x = 12
	y = l + i*x
	n = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	if n < i {
		goto g
	}
	z = n
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = z
	e = b
b:
	m.G0 = d + 16
	return e
e:
	e = o
	goto b
c:
	return 0
f:
	Fn12530(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	b = 0
	goto a
g:
	z = y - x
	goto h
}
func Fn12641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, n, u, f, o, p, q, F, v, w, g, x, h, r, i, j int32
	var s, k, t, G, y, z, d, A, B, C, D, E, e, H, l, I int32
	var J, b int32
	a = 0
	if l0 == a {
		b = a
		goto a
	}
	if l1|l2 < 0 {
		b = a
		goto a
	}
	if 0 < l1 {
		goto d
	}
	h = l0
e:
	if l2 < 0 {
		b = a
		goto a
	}
	if l2 != 0 {
		goto f
	}
	e = 0
g:
	H = *(*int32)(unsafe.Add(c, _consts[105]))
	l = m.T0[H].(func(*base.Module, int32) int32)(m, e+1)
	c = m.M
	I = m.ExcPending
	if I != 0 {
		goto h
	}
	if l == 0 {
		b = a
		goto a
	}
	if e != 0 {
		goto i
	}
j:
	J = 0
	*(*uint8)(unsafe.Add(c, uint32(e+l))) = uint8(J)
	b = l
a:
	return b
d:
	n = l0
	u = a
k:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(n))))
	if f == 0 {
		b = a
		goto a
	}
	o = n + 1
	if 0 <= base.I32_extend8_s(f) {
		g = o
		goto c
	}
	if f&64 == 0 {
		g = o
		goto c
	}
	p = o
	q = f
l:
	F = int32(*(*uint8)(unsafe.Add(c, uint32(p))))
	if F == 0 {
		b = a
		goto a
	}
	v = 1
	w = p + v
	if q&32 != 0 {
		p = w
		q = q << (uint(v) % 32)
		goto l
	}
	g = w
c:
	x = u + 1
	if x != l1 {
		n = g
		u = x
		goto k
	}
	h = g
	goto e
f:
	r = l2
	i = h
m:
	j = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if j == 0 {
		B = i
		goto n
	}
	s = i + 1
	if 0 <= base.I32_extend8_s(j) {
		d = s
		goto b
	}
	if j&64 == 0 {
		d = s
		goto b
	}
	k = s
	t = j
o:
	G = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if G == 0 {
		d = k
		goto b
	}
	y = 1
	z = k + y
	if t&32 != 0 {
		k = z
		t = t << (uint(y) % 32)
		goto o
	}
	d = z
b:
	A = 1
	if A < r {
		r = r - A
		i = d
		goto m
	}
	B = d
n:
	C = B - h
	D = 0
	if D < C {
		goto p
	}
	E = D
q:
	e = E
	goto g
p:
	E = C
	goto q
h:
	return 0
i:
	base.MemoryCopy(m, l, h, e)
	goto j
}
func Fn12659(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, g, n, h, o, p, q, r, s, t, d, e, u, i, z int32
	var b, c, f, v, w, A, B, j, x, y, C int32
	if l0 == 0 {
		goto d
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 0 {
		goto a
	}
	l = 1
	g = l0 + l
	n = k
	h = l
e:
	o = 0
	p = n & 255
	q = p - 9
	if 23 < uint32(q) {
		goto f
	}
	r = 1
	if r<<(uint(q)%32)&8388627 == 0 {
		d = r
		e = o
		goto b
	}
	s = base.B2i32(h == 0) & base.B2i32(p == 32)
	if s != 0 {
		goto g
	}
	t = h
h:
	d = s
	e = t
b:
	if d != 0 {
		goto i
	}
j:
	if d == 0 {
		goto a
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	return 0
a:
	i = Fn12622(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto k
	}
	b = l0
	c = i
	f = 0
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch v {
	case 0:
		goto l
	default:
	case 9, 10, 13, 32:
		goto m
	}
	if f != 0 {
		goto n
	}
	j = c
	x = v
o:
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(x)
	y = 1
	b = b + y
	c = j + y
	f = 0
	goto c
f:
	d = 1
	e = o
	goto b
g:
	t = 1
	goto h
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if u&255 != 0 {
		g = g + 1
		n = u
		h = e
		goto e
	}
	goto j
k:
	return 0
l:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	return i
m:
	if c != i {
		goto p
	}
	w = f
q:
	b = b + 1
	f = w
	goto c
p:
	w = 1
	goto q
n:
	A = 32
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = c + 1
	x = B
	goto o
}
func Fn12789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, q, r, i, d, b, s, j, t, u, f, k, v, e, c, l int32
	var g, n, o, w, x, y, z, A, B, C, p, D, E int32
	h = 0
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < h {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(i+l1<<2)))
	if d == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(i+l2<<2)))
	if b == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(s-1) < 2 {
		goto a
	}
	j = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == j {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if u <= 0 {
		goto a
	}
	f = 12
	k = h
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = v + f
	c = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if c < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e-4)))
	if l < 0 {
		goto h
	}
	g = l
i:
	n = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if n == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	Fn12788(m, l0, d, n, B, g, -1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
b:
	p = k + 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p < D {
		f = f + 20
		k = p
		goto g
	}
a:
	E = m.G0
	m.G0 = E + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	goto f
h:
	g = l3
	goto i
j:
	if l1 == c {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= o {
		goto k
	}
	Fn12789(m, l0, l1, c, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	goto b
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w+c<<2)))
	Fn12788(m, l0, d, 0, x, -1, o)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto b
	}
c:
	return
}
func Fn13059(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, p, I, v, w, J, K, x, y, L, z, d, N, O, A int32
	var e, f, P, Q, B, k, l, C, R, q, S, T, g, r, U, V int32
	var h, s, t, D, W, E, i, F, X, G, H, Y, Z, aa, n, ab int32
	var u, ac, o, j int32
	b = l0
	c = l1
j:
	if b == 0 {
		goto k
	}
	p = 0
	if b == p {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	v = I
m:
	w = Fn13090(m, v)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if c == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	x = K
o:
	y = Fn13090(m, x)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	z = 0
	if w == z {
		e = z
		goto d
	}
	d = w
p:
	N = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if N == 46 {
		e = d
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+49)))
	if O&64 != 0 {
		e = d
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if A != 0 {
		d = A
		goto p
	}
	e = 0
d:
	if y == 0 {
		k = p
		goto e
	}
	f = y
q:
	P = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if P == 46 {
		goto r
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+49)))
	if Q&64 != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if B != 0 {
		f = B
		goto q
	}
	k = p
e:
	l = 0
	if k != e {
		j = l
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if C != 1 {
		goto t
	}
u:
	q = 0
	if b == q {
		g = q
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	switch S - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto v
	default:
		g = q
	}
f:
	r = 0
	if c == r {
		h = r
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	switch U - 1 {
	case 0, 1, 15, 16, 17, 19, 21, 22, 23, 25, 28, 45:
		goto w
	default:
		h = r
	}
g:
	if g == h {
		goto x
	}
	if g == 0 {
		goto y
	}
	if h == 0 {
		goto z
	}
	s = g
	t = h
A:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if D != W {
		goto B
	}
	E = 1
	if D != 0 {
		s = s + E
		t = t + E
		goto A
	}
	i = 1
b:
	if i == 0 {
		j = l
		goto a
	}
C:
	if b == 0 {
		goto D
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = ab
E:
	if c == 0 {
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ac
G:
	if u != 0 {
		goto H
	}
	j = base.B2i32(o == 0)
a:
	return j
k:
	return 0
l:
	v = 0
	goto m
c:
	return 0
n:
	x = 0
	goto o
r:
	k = f
	goto e
s:
	k = f
	goto e
h:
	F = -2
	if b == 0 {
		n = F
		goto i
	}
	if c == 0 {
		n = F
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	G = 0
	H = 1
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = Fn13109(m, X, b, G, H, Y, c, G, H)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto c
	}
	n = Z
i:
	if n == 0 {
		goto C
	}
	if n != -2 {
		j = l
		goto a
	}
	return -1
t:
	if C != 46 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R != 1 {
		goto h
	}
	goto u
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = T
	goto f
w:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = V
	goto g
x:
	i = 1
	goto b
y:
	i = 0
	goto b
z:
	i = 0
	goto b
B:
	i = 0
	goto b
D:
	u = 0
	goto E
F:
	o = 0
	goto G
H:
	if o != 0 {
		b = u
		c = o
		goto j
	}
	j = l
	goto a
}
func Fn13236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, p, i, f, d, j, q, r, k, s, b, t, g int32
	var u, v, w, h, x int32
	var e int64
	l = m.G0
	c = l - 32
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o < 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if f == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto c
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r - j
	h = d
d:
	Fn13167(m, l0, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503715
	Fn13163(m, l0, 12, 9313814, c+16)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8591548
	Fn13163(m, l0, 23, 9313814, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	k = 0
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		h = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+132))
	v = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12202(m, u, 0, v, 12, g+136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = k
	goto d
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	h = b
	goto d
}
func Fn13237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, p, i, f, d, j, q, r, k, s, b, t, g int32
	var u, v, w, h, x int32
	var e int64
	l = m.G0
	c = l - 32
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o < 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+200))
	if f == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if d == 0 {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	q = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	r = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r - 1
	h = d
d:
	Fn13167(m, l0, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	m.G0 = c + 32
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8503715
	Fn13163(m, l0, 12, 9313814, c+16)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8591548
	Fn13163(m, l0, 23, 9313814, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	k = 0
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == 0 {
		h = k
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+132))
	v = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12202(m, u, 0, v, 12, g+136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = k
	goto d
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	h = b
	goto d
}
func Fn13306(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, e, r, s, t, u, v, w, x, f, y, z, A, B, g, h int32
	var i, b, j, C, k, D, E, F, c, G, H, I, l, J, K, L int32
	var N, O, P, n, Q, R, S, T, o, p, d int32
	var U int64
	_, _ = t, L
	if l0 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 7247 {
		goto f
	}
	j = -2
	if l0 == 0 {
		d = j
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C != 31153 {
		d = j
		goto b
	}
	k = 0
	U = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if U == 0 {
		c = k
		goto c
	}
	D = Fn13316(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != -1 {
		c = k
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	c = F
c:
	G = Fn13317(m, l0, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == -1 {
		goto g
	}
	l = c
h:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if J != 0 {
		goto i
	}
j:
	n = 0
	Fn13308(m, l0, n, n)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn27978(m, R)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = Fn12021(m, S)
	a = m.M
	Fn27978(m, l0)
	a = m.M
	o = -1
	if T == o {
		goto k
	}
	p = l
l:
	d = p
b:
	return d
e:
	return -2
f:
	e = -2
	if l0 == 0 {
		b = e
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 7247 {
		b = e
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 0 {
		goto m
	}
n:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	f = 0
	Fn13308(m, l0, f, f)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn27978(m, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = Fn12021(m, A)
	a = m.M
	Fn27978(m, l0)
	a = m.M
	g = -5
	if x == g {
		goto o
	}
	h = 0
p:
	if B != 0 {
		goto q
	}
	i = h
r:
	b = i
d:
	return b
m:
	t = Fn13293(m, l0+112)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		v = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		Fn27978(m, v)
		a = m.M
		w = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		Fn27978(m, w)
		a = m.M
		goto n
	}
a:
	return 0
o:
	h = g
	goto p
q:
	i = -1
	goto r
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	l = I
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if K == 0 {
		goto s
	}
t:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn27978(m, P)
	a = m.M
	goto j
s:
	L = Fn13278(m, l0+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Fn27978(m, O)
	a = m.M
	goto t
k:
	p = o
	goto l
}
func Fn13311(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, d, o, p, q, r, s, t, u, c, v, g, w, h, x, y int32
	var e, i, j, k, z, b, A, l, B, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if o != 0 {
		goto c
	}
	p = Fn13313(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == -1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if t != 0 {
		b = d
		goto a
	}
	Fn13308(m, l0, -5, 8832238)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	b = d
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l = f - A
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	B = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B - l
	if b == 1 {
		goto f
	}
	if b != 0 {
		goto g
	}
	n = 0
h:
	return n
c:
	c = Fn13291(m, l0+112, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(g) < uint32(f) {
		goto i
	}
j:
	switch c + 4 {
	case 0:
		goto k
	case 1:
		goto l
	case 2, 6:
		goto m
	default:
	}
	if g == 0 {
		b = c
		goto a
	}
	if c != 1 {
		d = c
		goto d
	}
	b = c
	goto a
b:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	b = r
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto j
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y == 1 {
		goto n
	}
	i = -3
	j = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if j != 0 {
		goto o
	}
	k = 8592229
p:
	Fn13308(m, l0, i, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = i
	goto a
k:
	h = -4
	Fn13308(m, l0, h, 8397341)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	b = h
	goto a
m:
	Fn13308(m, l0, -2, 8452796)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = c
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 1
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	b = e
	goto a
o:
	k = j
	goto p
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	return 0
g:
	n = -1
	goto h
}
func Fn13359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, p, g, q, r, s, h, t, i, u, v, w, d, x int32
	var y, z, j, A, e, B, C, f, D, E, F, G, H, I, J, K int32
	var L, N, k, O, l, P, Q, R, b int32
	_ = Q
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	g = Fn14237(m, p, 3, 0, c+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g <= 0 {
		goto e
	}
	i = Fn15015(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = i
	if i == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = Fn13382(m, l0)
	a = m.M
	j = z & 255
	if uint32(j) <= 14 {
		goto g
	}
	e = 0
h:
	if e == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	F = Fn15022(m, E, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto j
	}
d:
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8986388, 104, 8552929)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 80, 786691, k, k)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = 0
b:
	m.G0 = c + 16
	return b
c:
	l = 1
	if l1 != 0 {
		b = l
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	Q = Fn14230(m, P)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+292)) = 0
		b = l
		goto b
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8986388, 86, 8552929)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, 80, 332, h, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	b = 0
	goto b
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8986388, 92, 8552929)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	Fn13931(m, l0, 80, 524294, d, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = d
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(y+j<<2)+840))
	e = A
	goto h
i:
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8986388, 99, 8552929)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 80, 297, f, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = f
	goto b
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = Fn15023(m, H, I, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn13598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, n, s, t, i, u, v, j, e, w, x, y, f, z, A int32
	var B, C, b, D, k, E, c, o, F, G, H, I, J, K, L, l int32
	var N, O, p, P, g, q, Q, R, S, T, h int32
	_ = B
	d = 0
	if l0 == d {
		h = d
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		h = d
		goto b
	}
	if l1 != 0 {
		goto h
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	if s == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if t&1 != 0 {
		goto c
	}
	i = 0
	if l0 == i {
		j = i
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u != 0 {
		j = i
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	j = v
f:
	if j != 0 {
		goto c
	}
	e = 0
	if l0 == e {
		f = e
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 0 {
		f = e
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if x != 0 {
		f = e
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	f = base.B2i32(y == 0)
d:
	if f != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	B = Fn13597(m, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == D {
		goto g
	}
	k = 0
	if l0 == k {
		g = k
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		g = k
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == c {
		q = 1
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == G {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	J = *(*int32)(unsafe.Add(a, uint32(b)+28))
	K = m.T0[J].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = K
l:
	N = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if N == o {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if o != O {
		g = l
		goto e
	}
	p = 40
n:
	P = *(*int32)(unsafe.Add(a, uint32(p+b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = P
	g = l
e:
	q = g
j:
	if q != 0 {
		goto g
	}
	Fn13588(m, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return 0
b:
	return h
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+800))
	*(*int32)(unsafe.Add(a, uint32(l1)+800)) = n + 1
	if n <= 0 {
		h = d
		goto b
	}
	goto i
a:
	return 0
g:
	if l1 != 0 {
		goto o
	}
p:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	Fn13588(m, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1896)) = l1
	h = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	l = 1
	goto l
m:
	p = 44
	goto n
o:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+680))
	*(*int32)(unsafe.Add(a, uint32(l0)+1992)) = R
	goto p
}
func Fn13628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, d, g, h, q, e, i, r, j, k, s, t, l, b, u, v int32
	var w, x, y, n, c, z, f, A, B, o int32
	p = m.G0
	d = p - 16
	m.G0 = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+980))
	if h == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+976))
	e = q + 12
	i = h
d:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e+4))))
	if l1 != r {
		goto e
	}
	k = 8
	s = l1<<(uint(k)%32) | int32(uint32(l1)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(d)+14)) = uint16(s)
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	l = 0
	if l1 == l {
		f = l
		goto c
	}
	b = 0
f:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))))
	if u == l1 {
		goto g
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	if v == l1 {
		goto h
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))))
	if w == l1 {
		goto i
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))))
	if x == l1 {
		goto j
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))))
	if y == l1 {
		goto k
	}
	n = b + 40
	if n != 360 {
		b = n
		goto f
	}
	f = 0
c:
	A = Fn13422(m, l0, l2, t, f, d+14)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto l
	}
	o = A
m:
	m.G0 = d + 16
	return o
b:
	o = 0
	goto m
e:
	j = i - 1
	if j != 0 {
		e = e + 40
		i = j
		goto d
	}
	goto b
a:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	f = z
	goto c
h:
	c = b + 23321688
	goto a
i:
	c = b + 23321696
	goto a
j:
	c = b + 23321704
	goto a
k:
	c = b + 23321712
	goto a
g:
	c = b + 23321680
	goto a
l:
	return 0
}
func Fn13716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32) int32 {
	a := m.M
	var l, e, n, f, o, b, p, q, r, s, g, t, h, c, u, i int32
	var v, w, x, j, y, k, z, A, B, d int32
	_, _ = p, A
	l = l6
	e = Fn13742(m, l0, l1, l2, l3, l4, l5, l15, l16, l18, l21, l22, l23, l26, l27, l28, l29, l31)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 1 {
		d = e
		goto b
	}
	f = Fn13348(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l31)))
	*(*int32)(unsafe.Add(a, uint32(b)+2616)) = f
	if f == 0 {
		goto d
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b)+2656)) = h
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	switch l2 - 65277 {
	case 0, 2:
		goto e
	case 1:
		goto c
	default:
	}
	if l2 == 131071 {
		c = 23324800
		goto f
	}
	if l2 != 256 {
		goto c
	}
e:
	c = 23324484
f:
	*(*int32)(unsafe.Add(a, uint32(b)+2684)) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	i = m.T0[u].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, b, l5, l9, l10, l11, l12, l13, l14, l15, l16, l17, l18, l19)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i == 1 {
		d = 1
		goto b
	}
	k = i
g:
	z = *(*int32)(unsafe.Add(a, uint32(l31)))
	A = Fn13717(m, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l31))) = 0
	d = k
b:
	return d
a:
	return 0
d:
	p = Fn13717(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l31))) = 0
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8982350, 603, 8595511)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 20, 524308, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return -2
c:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8982350, 622, 8595511)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 20, 786691, j, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = -2
	goto g
}
func Fn14069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, g, q, r, h, s, t, c, i, j, k, u, v, w, l int32
	var x, y, d, n, z, A, B, o, C, D, e, f int32
	p = m.G0
	b = p - 16
	m.G0 = b
	if l2 != 0 {
		goto f
	}
	g = 0
g:
	if g == 0 {
		goto h
	}
	if l1 == 6 {
		goto i
	}
	n = Fn14082(m, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if n == 0 {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch A - 1 {
	case 0, 4:
		e = l0
		goto c
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 0 {
		e = l0
		goto c
	}
	o = 0
	Fn14129(m, b+12, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = D
c:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
j:
	f = 1
b:
	m.G0 = b + 16
	return f
f:
	g = base.B2i32(l1 != 1)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch q - 1 {
	case 0, 4:
		c = l0
		goto d
	default:
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r == 0 {
		c = l0
		goto d
	}
	h = 0
	Fn14129(m, b+4, h, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = t
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if l2 != 0 {
		goto k
	}
	i = 0
l:
	if l1 == 1 {
		goto m
	}
	j = l2
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	f = 1
	goto b
a:
	return 0
k:
	i = 255
	goto l
m:
	j = i
	goto n
i:
	k = Fn16084(m, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if k == 0 {
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch v - 1 {
	case 0, 4:
		d = l0
		goto e
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		d = l0
		goto e
	}
	l = 0
	Fn14129(m, b+8, l, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = y
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = 6
	goto j
}
func Fn14766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, aM, aN, ce, cf, cg, c, ch, b, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, f, aO, aP, y, j, cs, g, aQ, aR, aS, ct, cu int32
	var z, A, aT, aU, aV, aW, aX, k, l, cv, cw, h, aY, aZ, B, n int32
	var cx, i, a0, a1, a2, cy, cz, C, D, a3, a4, a5, a6, a7, o, p int32
	var cA, a8, cB, E, F, G, cC, a9, cD, H, q, ba, bb, bc, I, bd int32
	var be, J, K, bf, bg, L, N, bh, O, P, bi, Q, R, bj, bk, bl int32
	var bm, bn, bo, bp, bq, cE, S, br, bs, T, bt, U, V, bu, W, X int32
	var bv, Y, Z, bw, bx, aa, ab, ac, ad, cF, by, cG, ae, r, bz, bA int32
	var bB, af, bC, bD, ag, ah, bE, bF, ai, aj, bG, ak, al, bH, am, an int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, cH, ao, bQ, bR, ap, bS, aq, ar int32
	var bT, as, at, bU, au, av, bV, bW, aw, bX, cI, bY, ax, cJ, s, bZ int32
	var t, ay, az, b0, b1, cK, cL, aA, aB, aC, b2, cM, cN, aD, cO, cP int32
	var b3, b4, b5, cQ, b6, aE, cR, u, b7, v, aF, aG, b8, b9, cS, cT int32
	var aH, aI, aJ, ca, cU, cV, aK, cW, cX, cb, cc, cY, cZ, c0, c1, d int32
	var e, c2, c3, aL, c4, cd int32
	w = 786690
	x = 458
	if l0 == 0 {
		d = x
		e = w
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aM == 0 {
		d = x
		e = w
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aN == 0 {
		d = x
		e = w
		goto c
	}
	ce = Fn14808(m, aM, aN)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	if ce != 0 {
		goto s
	}
	Fn14317(m, l1)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	c = Fn14319(m, l1)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	b = Fn14319(m, l1)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cl = Fn14807(m, cj, ck, c, b, l1)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	if cl == 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 406 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a8 = Fn14801(m, cA)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = F - 1
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cC&4 != 0 {
		goto u
	}
	if F == 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*int32)(unsafe.Add(a, uint32(cE+G<<2)))
	br = 0
	bs = 16
	T = int32(uint32(S) >> (uint(bs) % 32))
	if T != 0 {
		goto w
	}
	bt = br
x:
	if T != 0 {
		goto y
	}
	U = S
z:
	V = int32(uint32(U) >> 8)
	if V != 0 {
		goto A
	}
	bu = 0
B:
	if V != 0 {
		goto C
	}
	W = U
D:
	X = int32(uint32(W) >> 4)
	if X != 0 {
		goto E
	}
	bv = 0
F:
	if X != 0 {
		goto G
	}
	Y = W
H:
	Z = int32(uint32(Y) >> 2)
	if Z != 0 {
		goto I
	}
	bw = 0
J:
	if Z != 0 {
		goto K
	}
	bx = Y
L:
	aa = G<<5 | base.B2i32(S != br) | bt | bu | bv | bw + base.B2i32(1 < uint32(bx))
h:
	if a8 < aa {
		goto b
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = ac - 1
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cF&4 != 0 {
		goto M
	}
	if ac == 0 {
		goto N
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = *(*int32)(unsafe.Add(a, uint32(cH+ad<<2)))
	bQ = 0
	bR = 16
	ap = int32(uint32(ao) >> (uint(bR) % 32))
	if ap != 0 {
		goto O
	}
	bS = bQ
P:
	if ap != 0 {
		goto Q
	}
	aq = ao
R:
	ar = int32(uint32(aq) >> 8)
	if ar != 0 {
		goto S
	}
	bT = 0
T:
	if ar != 0 {
		goto U
	}
	as = aq
V:
	at = int32(uint32(as) >> 4)
	if at != 0 {
		goto W
	}
	bU = 0
X:
	if at != 0 {
		goto Y
	}
	au = as
Z:
	av = int32(uint32(au) >> 2)
	if av != 0 {
		goto aa
	}
	bV = 0
ab:
	if av != 0 {
		goto ac
	}
	bW = au
ad:
	aw = ad<<5 | base.B2i32(ao != bQ) | bS | bT | bU | bV + base.B2i32(1 < uint32(bW))
i:
	if aw <= a8 {
		goto j
	}
b:
	if l1 != 0 {
		goto ae
	}
k:
	d = 470
	e = 146
c:
	Fn14959(m)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	Fn14960(m, 8972899, d, 8723113)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aL = 0
	Fn14961(m, 16, e, aL, aL)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	cd = aL
af:
	return cd
a:
	return 0
s:
	d = 464
	e = 106
	goto c
j:
	if l1 != 0 {
		goto ag
	}
l:
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c0 = Fn14806(m, cY, cZ, l1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	if 0 < c0 {
		cd = 1
		goto af
	}
	d = 476
	e = 107
	goto c
t:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cq != 0 {
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	if f != 0 {
		goto ah
	}
	aO = 0
ai:
	if aO == 0 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y != 0 {
		goto ak
	}
	j = 1
al:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y != cs {
		k = j
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aQ < g {
		k = j
		goto d
	}
	if y != 0 {
		goto am
	}
	aR = -1
an:
	if g < aQ {
		goto m
	}
	if g <= 0 {
		goto ao
	}
	aS = g<<2 - 4
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	z = aS + ct
	A = cu + aS
	aT = g + 1
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(aV) < uint32(aU) {
		k = j
		goto d
	}
	if uint32(aU) < uint32(aV) {
		goto m
	}
	aW = 4
	aX = aT - 1
	if 2 <= aX {
		z = z - aW
		A = A - aW
		aT = aX
		goto ap
	}
	l = 0
f:
	if 0 <= l {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cv != 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(cw)+40))
	if h != 0 {
		goto aq
	}
	aY = 0
ar:
	if aY == 0 {
		goto as
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B != 0 {
		goto at
	}
	n = 1
au:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if B != cx {
		o = n
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if a0 < i {
		o = n
		goto e
	}
	if B != 0 {
		goto av
	}
	a1 = -1
aw:
	if i < a0 {
		goto n
	}
	if i <= 0 {
		goto ax
	}
	a2 = i<<2 - 4
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	C = a2 + cy
	D = cz + a2
	a3 = i + 1
ay:
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(a5) < uint32(a4) {
		o = n
		goto e
	}
	if uint32(a4) < uint32(a5) {
		goto n
	}
	a6 = 4
	a7 = a3 - 1
	if 2 <= a7 {
		C = C - a6
		D = D - a6
		a3 = a7
		goto ay
	}
	p = 0
g:
	if 0 <= p {
		goto b
	}
	goto j
ah:
	aO = c
	goto ai
aj:
	if c != 0 {
		goto az
	}
	aP = base.B2i32(f != 0)
aA:
	l = aP
	goto f
az:
	aP = -1
	goto aA
ak:
	j = -1
	goto al
d:
	l = k
	goto f
am:
	aR = 1
	goto an
m:
	k = aR
	goto d
ao:
	l = 0
	goto f
aq:
	aY = b
	goto ar
as:
	if b != 0 {
		goto aB
	}
	aZ = base.B2i32(h != 0)
aC:
	p = aZ
	goto g
aB:
	aZ = -1
	goto aC
at:
	n = -1
	goto au
e:
	p = o
	goto g
av:
	a1 = 1
	goto aw
n:
	o = a1
	goto e
ax:
	p = 0
	goto g
u:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < a9 {
		goto aD
	}
	bp = E
aE:
	if F != 0 {
		goto aF
	}
	bq = 0
aG:
	aa = bq
	goto h
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	H = cD
	q = G
	ba = E
	bb = a9
	bc = E
aH:
	if q != 0 {
		goto aI
	}
	I = -1
aJ:
	bd = 0
	be = 16
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	K = int32(uint32(J) >> (uint(be) % 32))
	if K != 0 {
		goto aK
	}
	bf = bd
aL:
	bg = 0
	if K != 0 {
		goto aM
	}
	L = J
aN:
	N = int32(uint32(L) >> 8)
	if N != 0 {
		goto aO
	}
	bh = bg
aP:
	if N != 0 {
		goto aQ
	}
	O = L
aR:
	P = int32(uint32(O) >> 4)
	if P != 0 {
		goto aS
	}
	bi = 0
aT:
	if P != 0 {
		goto aU
	}
	Q = O
aV:
	R = int32(uint32(Q) >> 2)
	if R != 0 {
		goto aW
	}
	bj = 0
aX:
	if R != 0 {
		goto aY
	}
	bk = Q
aZ:
	if q != 0 {
		goto a0
	}
	bl = bf | base.B2i32(J != bg) | bh | bi | bj + base.B2i32(1 < uint32(bk))
a1:
	bm = (I^-1)&32 + ba + bl
	bn = 1
	bo = bb - bn
	if bo != 0 {
		H = H + 4
		q = q - bn
		ba = bm
		bb = bo
		bc = I
		goto aH
	}
	bp = bm
	goto aE
aI:
	I = bc
	goto aJ
aK:
	bf = be
	goto aL
aM:
	L = K
	goto aN
aO:
	bh = 8
	goto aP
aQ:
	O = N
	goto aR
aS:
	bi = 4
	goto aT
aU:
	Q = P
	goto aV
aW:
	bj = 2
	goto aX
aY:
	bk = R
	goto aZ
a0:
	bl = bd
	goto a1
aF:
	bq = bp
	goto aG
v:
	aa = 0
	goto h
w:
	bt = bs
	goto x
y:
	U = T
	goto z
A:
	bu = 8
	goto B
C:
	W = V
	goto D
E:
	bv = 4
	goto F
G:
	Y = X
	goto H
I:
	bw = 2
	goto J
K:
	bx = Z
	goto L
M:
	by = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 0 < by {
		goto a2
	}
	bO = ab
a3:
	if ac != 0 {
		goto a4
	}
	bP = 0
a5:
	aw = bP
	goto i
a2:
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	ae = cG
	r = ad
	bz = ab
	bA = by
	bB = ab
a6:
	if r != 0 {
		goto a7
	}
	af = -1
a8:
	bC = 0
	bD = 16
	ag = *(*int32)(unsafe.Add(a, uint32(ae)))
	ah = int32(uint32(ag) >> (uint(bD) % 32))
	if ah != 0 {
		goto a9
	}
	bE = bC
ba:
	bF = 0
	if ah != 0 {
		goto bb
	}
	ai = ag
bc:
	aj = int32(uint32(ai) >> 8)
	if aj != 0 {
		goto bd
	}
	bG = bF
be:
	if aj != 0 {
		goto bf
	}
	ak = ai
bg:
	al = int32(uint32(ak) >> 4)
	if al != 0 {
		goto bh
	}
	bH = 0
bi:
	if al != 0 {
		goto bj
	}
	am = ak
bk:
	an = int32(uint32(am) >> 2)
	if an != 0 {
		goto bl
	}
	bI = 0
bm:
	if an != 0 {
		goto bn
	}
	bJ = am
bo:
	if r != 0 {
		goto bp
	}
	bK = bE | base.B2i32(ag != bF) | bG | bH | bI + base.B2i32(1 < uint32(bJ))
bq:
	bL = (af^-1)&32 + bz + bK
	bM = 1
	bN = bA - bM
	if bN != 0 {
		ae = ae + 4
		r = r - bM
		bz = bL
		bA = bN
		bB = af
		goto a6
	}
	bO = bL
	goto a3
a7:
	af = bB
	goto a8
a9:
	bE = bD
	goto ba
bb:
	ai = ah
	goto bc
bd:
	bG = 8
	goto be
bf:
	ak = aj
	goto bg
bh:
	bH = 4
	goto bi
bj:
	am = al
	goto bk
bl:
	bI = 2
	goto bm
bn:
	bJ = an
	goto bo
bp:
	bK = bC
	goto bq
a4:
	bP = bO
	goto a5
N:
	aw = 0
	goto i
O:
	bS = bR
	goto P
Q:
	aq = ap
	goto R
S:
	bT = 8
	goto T
U:
	as = ar
	goto V
W:
	bU = 4
	goto X
Y:
	au = at
	goto Z
aa:
	bV = 2
	goto ab
ac:
	bW = av
	goto ad
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if bX != 0 {
		goto br
	}
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bY = cI - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = bY
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	s = *(*int32)(unsafe.Add(a, uint32(cJ+bY<<2)))
	if uint32(ax) <= uint32(s) {
		goto o
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ax - s
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bZ - t
	ay = 1
	az = (bZ - ay) & 15
	if t&ay == 0 {
		aA = t
		aB = az
		goto p
	}
	b0 = 1
	b1 = t - b0
	if az != 0 {
		aA = b1
		aB = az - b0
		goto p
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cL
	aA = b1
	aB = 15
p:
	if ax == s+ay {
		goto o
	}
	aC = aB
	b2 = aA
bs:
	if aC == 0 {
		goto bt
	}
	aD = aC - 1
bu:
	if aD != 0 {
		goto bv
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cP
	b3 = 15
bw:
	b4 = b2 - 2
	if b4 != 0 {
		aC = b3
		b2 = b4
		goto bs
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = s
	goto k
br:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bX - 1
	goto k
bt:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cN
	aD = 15
	goto bu
bv:
	b3 = aD - 1
	goto bw
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if b5 != 0 {
		goto bx
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	b6 = cQ - 1
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = b6
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(cR+b6<<2)))
	if uint32(aE) <= uint32(u) {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	v = aE - u
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b7 - v
	aF = 1
	aG = (b7 - aF) & 15
	if v&aF == 0 {
		aH = v
		aI = aG
		goto r
	}
	b8 = 1
	b9 = v - b8
	if aG != 0 {
		aH = b9
		aI = aG - b8
		goto r
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cT
	aH = b9
	aI = 15
r:
	if aE == u+aF {
		goto q
	}
	aJ = aI
	ca = aH
by:
	if aJ == 0 {
		goto bz
	}
	aK = aJ - 1
bA:
	if aK != 0 {
		goto bB
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cX
	cb = 15
bC:
	cc = ca - 2
	if cc != 0 {
		aJ = cb
		ca = cc
		goto by
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = u
	goto l
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = b5 - 1
	goto l
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+320))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cV
	aK = 15
	goto bA
bB:
	cb = aK - 1
	goto bC
}
func Fn14984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, s, f, t, u, v, w, g, x int32
	var d, h, y, z, A, B, C, i, j, D, E, F, G, H, I, k int32
	var J, K, L, c int32
	_, _ = y, K
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 512 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = Fn14963(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l1 != 0 {
		goto g
	}
	i = 0
h:
	j = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, A, l1, l2, i, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < j {
		goto c
	}
	E = Fn14965(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8978202, 240, 8451676)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto i
	}
	k = 9355702
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn14961(m, 6, 232, 8560469, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = Fn14966(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8978202, 222, 8451676)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 150, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -2
		goto b
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8978202, 227, 8451676)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 151, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
	goto b
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8978202, 232, 8451676)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 150, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = -2
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = C
	goto h
i:
	k = h
	goto j
}
func Fn14986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, n, o, e, p, q, r, s, f, t, u, v, w, g, x int32
	var d, h, y, z, A, B, C, i, j, D, E, F, G, H, I, k int32
	var J, K, L, c int32
	_, _ = y, K
	l = m.G0
	b = l - 16
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 1024 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if u == 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = Fn14963(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if l1 != 0 {
		goto g
	}
	i = 0
h:
	j = m.T0[B].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, A, l1, l2, i, l3, l4)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < j {
		goto c
	}
	E = Fn14965(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8978202, 284, 8452437)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if h != 0 {
		goto i
	}
	k = 9355702
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	Fn14961(m, 6, 232, 8560483, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	K = Fn14966(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	c = j
b:
	m.G0 = b + 16
	return c
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8978202, 265, 8452437)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 6, 150, e, e)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		c = -2
		goto b
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8978202, 270, 8452437)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 6, 151, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = -1
	goto b
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8978202, 275, 8452437)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 150, g, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = -2
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = C
	goto h
i:
	k = h
	goto j
}
func Fn15050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var p, aY, n, A, q, aZ, B, K, aj, a0, ak, al, am, k, C, a1 int32
	var a2, L, i, r, N, O, an, ao, ap, aq, a3, a4, D, a5, a6, P int32
	var Q, a7, a8, a9, ar, b, f, s, as, ba, at, bb, bc, R, bd, S int32
	var T, be, bf, bg, au, av, aw, ax, bh, bi, bj, E, bk, U, V, bl int32
	var bm, bn, ay, d, g, bo, az, aA, F, t, W, aB, G, u, v, bp int32
	var aC, aD, aE, l, H, bq, br, aF, X, j, w, Y, Z, aG, aH, aI int32
	var aJ, bs, bt, I, bu, bv, aa, ab, bw, bx, by, aK, x, y, aL, aM int32
	var aN, bz, c, z, o, aO, aP, bA, bB, ac, bC, ad, ae, bD, bE, bF int32
	var aQ, aR, aS, aT, bG, bH, bI, J, bJ, af, ag, bK, bL, bM, aU, e int32
	var h, bN, ah, aV, aW, aX, ai int32
	p = 0
	aY = m.G0
	n = aY - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	if l4 <= p {
		ai = p
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		q = 48 - A
		if l4 < q {
			if l4 != 0 {
				base.MemoryCopy(m, l0+A+4, l3, l4)
			} else {
			}
			aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = aZ + l4
			ai = 1
		} else {
			if A == 0 {
				F = l1
				t = l3
				W = l4
				aB = p
			} else {
				B = l0 + 4
				if q != 0 {
					base.MemoryCopy(m, A+B, l3, q)
				} else {
				}
				K = 0
				*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
				aj = 48
				if l0 == K {
					k = 23375088
					C = 23374832
				} else {
					a0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
					ak = a0 & 2
					if ak != 0 {
						al = 23374576
					} else {
						al = 23375088
					}
					if ak != 0 {
						am = 23374320
					} else {
						am = 23374832
					}
					k = al
					C = am
				}
				a1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
				a2 = base.I32_div_s(a1, int32(4))
				L = a2 * 3
				i = l1
				r = 0
				N = K
				for {
					O = B + r
					an = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
					ao = 2
					ap = int32(*(*uint8)(unsafe.Add(a, uint32(O+ao))))
					aq = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
					a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C+aq))))
					*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(a3)
					a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k+ap))))
					*(*uint8)(unsafe.Add(a, uint32(i)+3)) = uint8(a4)
					D = 4
					a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k+aq<<(uint(D)%32)&48+int32(uint32(an)>>(uint(D)%32))))))
					*(*uint8)(unsafe.Add(a, uint32(i)+1)) = uint8(a5)
					a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+an<<(uint(ao)%32)&60+int32(uint32(ap)>>6)))))
					*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(a6)
					P = N + D
					Q = i + D
					if l0 == 0 {
						b = Q
						f = P
					} else {
						a7 = base.I32_rem_s(r+(L+3), int32(48))
						if a7 != 0 {
							b = Q
							f = P
						} else {
							a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
							if a8&1 != 0 {
								b = Q
								f = P
							} else {
								a9 = 10
								*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(a9)
								ar = 5
								b = i + ar
								f = N + ar
							}
						}
					}
					s = r + 3
					if r+5 < aj {
						i = b
						r = s
						N = f
						continue
					}
					break
					break
				}
				as = 45
				ba = base.I32_rem_u_s(as, int32(3))
				switch s ^ -1 + aj {
				case 0:
					at = int32(*(*uint8)(unsafe.Add(a, uint32(B+s))))
					bb = 15677
					*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(bb)
					bc = int32(*(*uint8)(unsafe.Add(a, uint32(at+C))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bc)
					R = 4
					bd = int32(*(*uint8)(unsafe.Add(a, uint32(k+at<<(uint(R)%32)&48))))
					*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bd)
					S = f + R
					T = b + R
					if l0 == 0 {
						d = S
						g = T
					} else {
						be = base.I32_rem_s(s+L+1, int32(48))
						if be != 0 {
							d = S
							g = T
						} else {
							bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
							if bf&1 != 0 {
								d = S
								g = T
							} else {
								bg = 10
								*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bg)
								au = 5
								d = f + au
								g = b + au
							}
						}
					}
				case 1:
					av = B + s
					aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
					ax = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
					bh = 61
					*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(bh)
					bi = int32(*(*uint8)(unsafe.Add(a, uint32(ax+C))))
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(bi)
					bj = int32(*(*uint8)(unsafe.Add(a, uint32(k+aw<<2&60))))
					*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(bj)
					E = 4
					bk = int32(*(*uint8)(unsafe.Add(a, uint32(k+ax<<(uint(E)%32)&48+int32(uint32(aw)>>(uint(E)%32))))))
					*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(bk)
					U = f + E
					V = b + E
					if l0 == 0 {
						d = U
						g = V
					} else {
						bl = base.I32_rem_s(as-ba+5+L, int32(48))
						if bl != 0 {
							d = U
							g = V
						} else {
							bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
							if bm&1 != 0 {
								d = U
								g = V
							} else {
								bn = 10
								*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(bn)
								ay = 5
								d = f + ay
								g = b + ay
							}
						}
					}
				default:
					d = f
					g = b
				}
				bo = 0
				*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bo)
				az = 0
				*(*int32)(unsafe.Add(a, uint32(l0))) = az
				aA = l1 + d
				*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(az)
				F = aA
				t = l3 + q
				W = l4 - q
				aB = d
			}
			G = 0
			*(*int32)(unsafe.Add(a, uint32(n)+8)) = G
			u = base.I32_rem_s(W, int32(48))
			v = W - u
			if l0 == G {
				l = 23375088
				H = 23374832
			} else {
				bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
				aC = bp & 2
				if aC != 0 {
					aD = 23374576
				} else {
					aD = 23375088
				}
				if aC != 0 {
					aE = 23374320
				} else {
					aE = 23374832
				}
				l = aD
				H = aE
			}
			bq = *(*int32)(unsafe.Add(a, uint32(n+8)))
			br = base.I32_div_s(bq, int32(4))
			aF = 3
			X = br * aF
			if v < aF {
				c = F
				z = 0
				o = G
				aO = 2
			} else {
				j = F
				w = 0
				Y = G
				for {
					Z = t + w
					aG = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
					aH = 2
					aI = int32(*(*uint8)(unsafe.Add(a, uint32(Z+aH))))
					aJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
					bs = int32(*(*uint8)(unsafe.Add(a, uint32(H+aJ))))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bs)
					bt = int32(*(*uint8)(unsafe.Add(a, uint32(l+aI))))
					*(*uint8)(unsafe.Add(a, uint32(j)+3)) = uint8(bt)
					I = 4
					bu = int32(*(*uint8)(unsafe.Add(a, uint32(l+aJ<<(uint(I)%32)&48+int32(uint32(aG)>>(uint(I)%32))))))
					*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(bu)
					bv = int32(*(*uint8)(unsafe.Add(a, uint32(l+aG<<(uint(aH)%32)&60+int32(uint32(aI)>>6)))))
					*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(bv)
					aa = Y + I
					ab = j + I
					if l0 == 0 {
						x = ab
						y = aa
					} else {
						bw = base.I32_rem_s(w+(X+3), int32(48))
						if bw != 0 {
							x = ab
							y = aa
						} else {
							bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
							if bx&1 != 0 {
								x = ab
								y = aa
							} else {
								by = 10
								*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(by)
								aK = 5
								x = j + aK
								y = Y + aK
							}
						}
					}
					aL = w + 3
					if w+5 < v {
						j = x
						w = aL
						Y = y
						continue
					}
					break
					break
				}
				aM = 3
				aN = v - aM
				bz = base.I32_rem_u_s(aN, aM)
				c = x
				z = aL
				o = y
				aO = aN - bz + 5
			}
			switch z ^ -1 + v {
			case 0:
				aP = int32(*(*uint8)(unsafe.Add(a, uint32(t+z))))
				bA = 15677
				*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(bA)
				bB = int32(*(*uint8)(unsafe.Add(a, uint32(aP+H))))
				*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bB)
				ac = 4
				bC = int32(*(*uint8)(unsafe.Add(a, uint32(l+aP<<(uint(ac)%32)&48))))
				*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bC)
				ad = o + ac
				ae = c + ac
				if l0 == 0 {
					e = ad
					h = ae
				} else {
					bD = base.I32_rem_s(z+X+1, int32(48))
					if bD != 0 {
						e = ad
						h = ae
					} else {
						bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
						if bE&1 != 0 {
							e = ad
							h = ae
						} else {
							bF = 10
							*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bF)
							aQ = 5
							e = o + aQ
							h = c + aQ
						}
					}
				}
			case 1:
				aR = t + z
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+1)))
				aT = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
				bG = 61
				*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bG)
				bH = int32(*(*uint8)(unsafe.Add(a, uint32(aT+H))))
				*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bH)
				bI = int32(*(*uint8)(unsafe.Add(a, uint32(l+aS<<2&60))))
				*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bI)
				J = 4
				bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+aT<<(uint(J)%32)&48+int32(uint32(aS)>>(uint(J)%32))))))
				*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bJ)
				af = o + J
				ag = c + J
				if l0 == 0 {
					e = af
					h = ag
				} else {
					bK = base.I32_rem_s(aO+X, int32(48))
					if bK != 0 {
						e = af
						h = ag
					} else {
						bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
						if bL&1 != 0 {
							e = af
							h = ag
						} else {
							bM = 10
							*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bM)
							aU = 5
							e = o + aU
							h = c + aU
						}
					}
				}
			default:
				e = o
				h = c
			}
			bN = 0
			*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bN)
			ah = 0
			*(*uint8)(unsafe.Add(a, uint32(F+e))) = uint8(ah)
			aV = e + aB
			if ah <= aV {
				if u == 0 {
				} else {
					if u == 0 {
					} else {
						base.MemoryCopy(m, l0+4, t+v, u)
					}
				}
				*(*int32)(unsafe.Add(a, uint32(l0))) = u
				aW = 1
				aX = aV
			} else {
				aW = ah
				aX = p
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = aX
			ai = aW
		}
	}
	m.G0 = n + 16
	return ai
}
func Fn15217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, c, o, p, q, g, r, h, s, t, u, v, w, e int32
	var x, y, i, z, A, f, B, j, C, D, E, F, k, G, H, I int32
	var J, K, L, N, O, P, Q, R, l int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = Fn14083(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	h = c + 8
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 23381612 {
		goto d
	}
	v = Fn15204(m, d, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	e = v
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e <= 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+68))
	f = Fn14034(m, A, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f == 0 {
		goto b
	}
	j = Fn14143(m, f, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14084(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if j <= 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = Fn16067(m, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = Fn17010(m, l0, J, 16, c, L, j)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		l = 1
		goto h
	}
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, P, 8982155, 152)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn14084(m, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	l = 0
h:
	m.G0 = b + 16
	return l
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8982155, 124, 8864405)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 5, 524301, g, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
d:
	t = Fn15206(m, d, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = t
	goto e
f:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8982155, 129, 8864405)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 5, 524301, i, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	Fn14959(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn14960(m, 8982155, 143, 8864405)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 5, 524301, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var f, o, a, h, c, i, p, q, g, r, s, j, k, d, t, u int32
	var v, w, l, x, y, n, z, A, e int32
	f = 0
	o = m.G0
	a = o - 176
	m.G0 = a
	if f < l4 {
		goto e
	}
	g = f
f:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1
	r = Fn14268(m, l0, 8580213, a+16)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		e = f
		goto b
	}
	if l3 == 0 {
		goto c
	}
	j = g + 4
	k = 1
	d = 0
g:
	if d&15 != 0 {
		goto d
	}
	t = 10
	*(*uint8)(unsafe.Add(b, uint32(a)+32)) = uint8(t)
	if j != 0 {
		goto h
	}
i:
	u = Fn14242(m, l0, a+32, g+5)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 0 < u {
		goto d
	}
	e = 0
b:
	m.G0 = a + 176
	return e
e:
	h = 128
	if uint32(h) <= uint32(l4) {
		goto j
	}
	c = l4
k:
	if c != 0 {
		goto l
	}
m:
	p = Fn14242(m, l0, a+32, c)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p <= 0 {
		e = f
		goto b
	}
	g = c
	goto f
j:
	c = h
	goto k
l:
	i = 32
	base.MemoryFill(m, a+i, i, c)
	goto m
a:
	return 0
c:
	z = Fn14242(m, l0, 9355080, 1)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = base.B2i32(0 < z)
	goto b
n:
	e = 0
	goto b
d:
	w = int32(*(*uint8)(unsafe.Add(b, uint32(l2+d))))
	if d == l3-k {
		goto o
	}
	l = 9158226
p:
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(a))) = w
	x = Fn14268(m, l0, 8558181, a)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if 0 < x {
		goto q
	}
	goto n
h:
	base.MemoryFill(m, a+32|k, int32(32), j)
	goto i
o:
	l = 9355702
	goto p
q:
	n = d + 1
	if l3 == n {
		goto c
	}
	d = n
	goto g
}
func Fn15385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, b, h, i, p, q, j, r, k, s, l, c, e, t, u int32
	var v, n, w, x, y, z, A, B, C, D, E, F, G, H, f, I int32
	var d int32
	g = 0
	o = m.G0
	b = o - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if h != 0 {
		goto d
	}
e:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8982276, 106, 8854535)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 16, 123, j, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = g
b:
	m.G0 = b + 32
	return d
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	k = 32
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(s)))
	switch l - 1034 {
	case 0:
		c = k
		goto c
	case 1:
		goto g
	default:
	}
	if l == 1087 {
		c = k
		goto c
	}
	c = 57
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	e = Fn14139(m, b+16, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e < 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = Fn16067(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = Fn14104(m, l0, z, -1, 0, B, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		d = 1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, E, e, 8982276, 122)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8982276, 123, 8854535)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 16, 524301, f, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = f
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if i != 0 {
		goto f
	}
	goto e
a:
	return 0
g:
	c = 56
	goto c
h:
	Fn14959(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14960(m, 8982276, 116, 8854535)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 16, 524301, n, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	goto b
}
func Fn15415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, b, f, o, p, c, q, r, s, g, t, u, v, w, x int32
	var y, z, A, B, C, D, E, h, i, F, G, j, H, I, J, K int32
	var k, L, N, O, l, P, Q, d int32
	_ = A
	e = 0
	n = m.G0
	b = n - 112
	m.G0 = b
	f = b + 108
	if f != 0 {
		goto d
	}
e:
	c = Fn15594(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	v = Fn16077(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn15595(m, c, v)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(h)+160))
	if i != 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if j != 0 {
		goto i
	}
	Fn14959(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn14960(m, 8972772, 56, 8412659)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 6, 144, l, l)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	Fn15598(m, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	d = e
c:
	m.G0 = b + 112
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	goto e
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8972772, 36, 8412659)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 524294, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = e
	goto c
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	A = Fn14042(m, b+16, 80, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8972772, 42, 8412659)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	Fn14961(m, 6, 118, 8560376, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	F = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l0, l1, l2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	d = c
	goto c
i:
	H = m.T0[j].(func(*base.Module, int32, int32) int32)(m, c, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8972772, 52, 8412659)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 145, k, k)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
j:
	d = c
	goto c
}
func Fn15530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, n, o, h, p, q, r, s, t, d, u, v, i, w, x int32
	var e, y, f, b, z, j, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, k, c int32
	g = Fn15524(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g <= 0 {
		c = g
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
c:
	b = Fn15523(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b <= 0 {
		c = b
		goto b
	}
	switch l0 - 2 {
	case 0:
		goto h
	default:
		c = b
	case 5:
		goto i
	}
b:
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = f
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if i != 0 {
		goto j
	}
	e = 9355702
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	y = Fn27955(m, e)
	a = m.M
	f = y
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch n - 1 {
	case 0:
		goto l
	case 1:
	default:
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h == 0 {
		goto m
	}
	s = Fn15109(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
	u = Fn27955(m, d)
	a = m.M
	f = u
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	f = 50
	goto d
m:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	q = Fn16069(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto n
j:
	w = Fn15109(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = k
	c = b
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H != 2 {
		c = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = Fn15506(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	k = 0
	goto e
h:
	j = 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A != j {
		c = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = Fn15506(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	k = j
	goto e
}
func Fn15542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, l, n, o, h, p, q, r, s, t, d, u, v, i, w, x int32
	var e, y, f, b, z, j, A, B, C, D, E, F, G, H, I, J int32
	var K, L, N, k, c int32
	g = Fn15524(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g <= 0 {
		c = g
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
c:
	b = Fn15523(m, l0, l1, l2)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if b <= 0 {
		c = b
		goto b
	}
	switch l0 - 2 {
	case 0:
		goto h
	default:
		c = b
	case 5:
		goto i
	}
b:
	return c
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = f
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if v != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if i != 0 {
		goto j
	}
	e = 9355702
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
	y = Fn27955(m, e)
	a = m.M
	f = y
	goto d
f:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	switch n - 1 {
	case 0:
		goto l
	case 1:
	default:
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if h == 0 {
		goto m
	}
	s = Fn15108(m, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = s
n:
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
	u = Fn27955(m, d)
	a = m.M
	f = u
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = l2 + 40
	f = 50
	goto d
m:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	q = Fn16069(m, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
	goto n
j:
	w = Fn15108(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = w
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = k
	c = b
	goto b
i:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if H != 2 {
		c = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	L = Fn15503(m, J, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = L
	k = 0
	goto e
h:
	j = 1
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A != j {
		c = b
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	E = Fn15503(m, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	k = j
	goto e
}
func Fn15614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, A, b, k, l, n, B, C, D, o, p, g, E, F, q, G int32
	var d, r, s, t, e, u, v, H, I, c, J, w, K, h, i, L int32
	var N, O, P, Q, R, x, S, T, y, U, V, W, X, f, z, Y int32
	var Z int32
	_, _, _ = I, L, Q
	if l0 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if z == 0 {
		goto f
	}
	Y = m.T0[z].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, 0, l1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	return Y
d:
	return 0
e:
	A = m.G0
	b = A - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == 0 {
		goto g
	}
	l = 0
	base.MemoryFill(m, b, l, int32(80))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == l {
		goto h
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	p = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if p == o {
		goto i
	}
	g = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, 3, 0, b+92)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if g <= 0 {
		c = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	q = Fn16069(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
j:
	r = b + d
	s = q + d
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t == 0 {
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(t)
	e = d + 1
	if 79 != e {
		d = e
		goto j
	}
	u = b + e
	v = q + e
l:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(H)
	I = Fn27955(m, v)
	a = m.M
	c = g
b:
	if 0 < c {
		goto m
	}
n:
	f = c
c:
	m.G0 = b + 96
	return f
g:
	f = 0
	goto c
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	C = Fn15456(m, k, B, b, 80)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		c = C
		goto b
	}
a:
	return 0
i:
	c = -2
	goto b
k:
	u = r
	v = s
	goto l
m:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	w = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if w == 0 {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(w)+40))
	h = K
p:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	L = Fn14963(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn15034(m, h, b, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn14964(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = Fn15787(m, h)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15012(m, O)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	y = Fn15786(m, x, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if y == 0 {
		f = i
		goto c
	}
	V = Fn15785(m, x, y, 10052, b+92)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		f = i
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l1))) = X
	goto n
o:
	h = 0
	goto p
f:
	return -2
}
func Fn15653(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, u, j, v, k, w, x, y, z, A, f, B, l, C, n int32
	var D, E, F, G, H, g, I, o, J, p, K, L, N, O, P, h int32
	var Q, q, R, r, S, T, U, V, W, c, i, X, s, Y, t, Z int32
	var aa, ab, ac, ad, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&2048 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if u == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+108))
	k = v
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, w, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	return z
b:
	if b&49648 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+124))
	if B == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if l == 0 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)+108))
	n = C
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+124))
	G = m.T0[F].(func(*base.Module, int32, int32) int32)(m, D, n)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return G
g:
	k = 0
	goto h
a:
	return 0
c:
	if b&1536 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+60))
	if I == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if o == 0 {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+108))
	p = J
l:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	N = *(*int32)(unsafe.Add(a, uint32(L)+60))
	O = m.T0[N].(func(*base.Module, int32, int32) int32)(m, K, p)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return O
i:
	n = 0
	goto j
d:
	if b&6 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if Q == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if q == 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+108))
	r = R
n:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+76))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, S, r)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return V
k:
	p = 0
	goto l
e:
	c = 0
	if b&12288 == c {
		d = c
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		d = c
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if X == 0 {
		d = c
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if s == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+108))
	t = Y
p:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	ac = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, Z, t)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	d = ac
f:
	return d
m:
	r = 0
	goto n
o:
	t = 0
	goto p
}
func Fn15710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, a1, b, cF, cG, e, c, cH, cI, i, p, q, cJ, a2, cK, r int32
	var j, a3, a4, a5, s, a6, a7, t, u, a8, a9, v, w, ba, x, y int32
	var bb, z, A, bc, bd, be, bf, bg, bh, bi, bj, cL, B, bk, bl, C int32
	var bm, D, E, bn, F, G, bo, H, I, bp, bq, J, f, K, L, N int32
	var cM, br, cN, O, k, bs, bt, bu, P, bv, bw, Q, R, bx, by, S int32
	var T, bz, U, V, bA, W, X, bB, bC, bD, bE, bF, bG, bH, bI, cO int32
	var Y, bJ, bK, Z, bL, aa, ab, bM, ac, ad, bN, ae, af, bO, bP, ag int32
	var cP, cQ, cR, l, ah, ai, cS, bQ, cT, aj, n, bR, bS, bT, ak, bU int32
	var bV, al, am, bW, bX, an, ao, bY, ap, aq, bZ, ar, as, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, cU, at, b8, b9, au, ca, av, aw, cb, ax, ay int32
	var cc, az, aA, cd, ce, aB, g, aC, aD, aE, cV, cf, cW, aF, o, cg int32
	var ch, ci, aG, cj, ck, aH, aI, cl, cm, aJ, aK, cn, aL, aM, co, aN int32
	var aO, cp, cq, cr, cs, ct, cu, cv, cw, cX, aP, cx, cy, aQ, cz, aR int32
	var aS, cA, aT, aU, cB, aV, aW, cC, cD, aX, cY, cZ, cE, c0, c1, c2 int32
	var aY, c3, aZ, c4, a0 int32
	var d int64
	h = 0
	a1 = m.G0
	b = a1 + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	if l1 == h {
		a0 = h
		goto c
	}
	cF = Fn15699(m, b, l1)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	if cF == 0 {
		a0 = h
		goto c
	}
	if l3 != 0 {
		goto i
	}
	e = a1 + -4
j:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if cH&4 != 0 {
		goto k
	}
	if c == 0 {
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cR == 0 {
		goto b
	}
	l = 0
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = ah - 1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cS&4 != 0 {
		goto l
	}
	if ah == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	at = *(*int32)(unsafe.Add(a, uint32(cU+ai<<2)))
	b8 = 0
	b9 = 16
	au = int32(uint32(at) >> (uint(b9) % 32))
	if au != 0 {
		goto n
	}
	ca = b8
o:
	if au != 0 {
		goto p
	}
	av = at
q:
	aw = int32(uint32(av) >> 8)
	if aw != 0 {
		goto r
	}
	cb = 0
s:
	if aw != 0 {
		goto t
	}
	ax = av
u:
	ay = int32(uint32(ax) >> 4)
	if ay != 0 {
		goto v
	}
	cc = 0
w:
	if ay != 0 {
		goto x
	}
	az = ax
y:
	aA = int32(uint32(az) >> 2)
	if aA != 0 {
		goto z
	}
	cd = 0
A:
	if aA != 0 {
		goto B
	}
	ce = az
C:
	aB = ai<<5 | base.B2i32(at != b8) | ca | cb | cc | cd + base.B2i32(1 < uint32(ce))
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aE = aD - 1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if cV&4 != 0 {
		goto D
	}
	if aD == 0 {
		goto E
	}
	cX = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(cX+aE<<2)))
	cx = 0
	cy = 16
	aQ = int32(uint32(aP) >> (uint(cy) % 32))
	if aQ != 0 {
		goto F
	}
	cz = cx
G:
	if aQ != 0 {
		goto H
	}
	aR = aP
I:
	aS = int32(uint32(aR) >> 8)
	if aS != 0 {
		goto J
	}
	cA = 0
K:
	if aS != 0 {
		goto L
	}
	aT = aR
M:
	aU = int32(uint32(aT) >> 4)
	if aU != 0 {
		goto N
	}
	cB = 0
O:
	if aU != 0 {
		goto P
	}
	aV = aT
Q:
	aW = int32(uint32(aV) >> 2)
	if aW != 0 {
		goto R
	}
	cC = 0
S:
	if aW != 0 {
		goto T
	}
	cD = aV
U:
	aX = aE<<5 | base.B2i32(aP != cx) | cz | cA | cB | cC + base.B2i32(1 < uint32(cD))
e:
	cY = Fn15703(m, l0, b, l, l2, aB, aX, e, 0)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	cE = cY
V:
	if cE == 0 {
		goto b
	}
	aZ = 1
f:
	Fn15690(m, b)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a0 = aZ
c:
	m.G0 = b - -64
	return a0
a:
	return 0
i:
	e = l3
	goto j
b:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if c0&8 == 0 {
		goto W
	}
	Fn14959(m)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	Fn14960(m, 8984517, 125, 8792674)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aY = 0
	Fn14961(m, 5, 120, aY, aY)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aZ = aY
	goto f
k:
	if c != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = 2048
	goto b
Z:
	i = 0
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = p - 1
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if cJ&4 != 0 {
		goto aa
	}
	if p == 0 {
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)))
	B = *(*int32)(unsafe.Add(a, uint32(cL+q<<2)))
	bk = 0
	bl = 16
	C = int32(uint32(B) >> (uint(bl) % 32))
	if C != 0 {
		goto ac
	}
	bm = bk
ad:
	if C != 0 {
		goto ae
	}
	D = B
af:
	E = int32(uint32(D) >> 8)
	if E != 0 {
		goto ag
	}
	bn = 0
ah:
	if E != 0 {
		goto ai
	}
	F = D
aj:
	G = int32(uint32(F) >> 4)
	if G != 0 {
		goto ak
	}
	bo = 0
al:
	if G != 0 {
		goto am
	}
	H = F
an:
	I = int32(uint32(H) >> 2)
	if I != 0 {
		goto ao
	}
	bp = 0
ap:
	if I != 0 {
		goto aq
	}
	bq = H
ar:
	J = q<<5 | base.B2i32(B != bk) | bm | bn | bo | bp + base.B2i32(1 < uint32(bq))
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	N = L - 1
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if cM&4 != 0 {
		goto as
	}
	if L == 0 {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = *(*int32)(unsafe.Add(a, uint32(cO+N<<2)))
	bJ = 0
	bK = 16
	Z = int32(uint32(Y) >> (uint(bK) % 32))
	if Z != 0 {
		goto au
	}
	bL = bJ
av:
	if Z != 0 {
		goto aw
	}
	aa = Y
ax:
	ab = int32(uint32(aa) >> 8)
	if ab != 0 {
		goto ay
	}
	bM = 0
az:
	if ab != 0 {
		goto aA
	}
	ac = aa
aB:
	ad = int32(uint32(ac) >> 4)
	if ad != 0 {
		goto aC
	}
	bN = 0
aD:
	if ad != 0 {
		goto aE
	}
	ae = ac
aF:
	af = int32(uint32(ae) >> 2)
	if af != 0 {
		goto aG
	}
	bO = 0
aH:
	if af != 0 {
		goto aI
	}
	bP = ae
aJ:
	ag = N<<5 | base.B2i32(Y != bJ) | bL | bM | bN | bO + base.B2i32(1 < uint32(bP))
h:
	cP = Fn15706(m, l0, b, i, J, ag, e, 0)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	cE = cP
	goto V
X:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if cI != 0 {
		goto Z
	}
	goto Y
aa:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < a2 {
		goto aK
	}
	bi = i
aL:
	if p != 0 {
		goto aM
	}
	bj = 0
aN:
	J = bj
	goto g
aK:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	r = cK
	j = q
	a3 = i
	a4 = a2
	a5 = i
aO:
	if j != 0 {
		goto aP
	}
	s = -1
aQ:
	a6 = 0
	a7 = 16
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	u = int32(uint32(t) >> (uint(a7) % 32))
	if u != 0 {
		goto aR
	}
	a8 = a6
aS:
	a9 = 0
	if u != 0 {
		goto aT
	}
	v = t
aU:
	w = int32(uint32(v) >> 8)
	if w != 0 {
		goto aV
	}
	ba = a9
aW:
	if w != 0 {
		goto aX
	}
	x = v
aY:
	y = int32(uint32(x) >> 4)
	if y != 0 {
		goto aZ
	}
	bb = 0
a0:
	if y != 0 {
		goto a1
	}
	z = x
a2:
	A = int32(uint32(z) >> 2)
	if A != 0 {
		goto a3
	}
	bc = 0
a4:
	if A != 0 {
		goto a5
	}
	bd = z
a6:
	if j != 0 {
		goto a7
	}
	be = a8 | base.B2i32(t != a9) | ba | bb | bc + base.B2i32(1 < uint32(bd))
a8:
	bf = (s^-1)&32 + a3 + be
	bg = 1
	bh = a4 - bg
	if bh != 0 {
		r = r + 4
		j = j - bg
		a3 = bf
		a4 = bh
		a5 = s
		goto aO
	}
	bi = bf
	goto aL
aP:
	s = a5
	goto aQ
aR:
	a8 = a7
	goto aS
aT:
	v = u
	goto aU
aV:
	ba = 8
	goto aW
aX:
	x = w
	goto aY
aZ:
	bb = 4
	goto a0
a1:
	z = y
	goto a2
a3:
	bc = 2
	goto a4
a5:
	bd = A
	goto a6
a7:
	be = a6
	goto a8
aM:
	bj = bi
	goto aN
ab:
	J = 0
	goto g
ac:
	bm = bl
	goto ad
ae:
	D = C
	goto af
ag:
	bn = 8
	goto ah
ai:
	F = E
	goto aj
ak:
	bo = 4
	goto al
am:
	H = G
	goto an
ao:
	bp = 2
	goto ap
aq:
	bq = I
	goto ar
as:
	br = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 0 < br {
		goto a9
	}
	bH = K
ba:
	if L != 0 {
		goto bb
	}
	bI = 0
bc:
	ag = bI
	goto h
a9:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	O = cN
	k = N
	bs = K
	bt = br
	bu = K
bd:
	if k != 0 {
		goto be
	}
	P = -1
bf:
	bv = 0
	bw = 16
	Q = *(*int32)(unsafe.Add(a, uint32(O)))
	R = int32(uint32(Q) >> (uint(bw) % 32))
	if R != 0 {
		goto bg
	}
	bx = bv
bh:
	by = 0
	if R != 0 {
		goto bi
	}
	S = Q
bj:
	T = int32(uint32(S) >> 8)
	if T != 0 {
		goto bk
	}
	bz = by
bl:
	if T != 0 {
		goto bm
	}
	U = S
bn:
	V = int32(uint32(U) >> 4)
	if V != 0 {
		goto bo
	}
	bA = 0
bp:
	if V != 0 {
		goto bq
	}
	W = U
br:
	X = int32(uint32(W) >> 2)
	if X != 0 {
		goto bs
	}
	bB = 0
bt:
	if X != 0 {
		goto bu
	}
	bC = W
bv:
	if k != 0 {
		goto bw
	}
	bD = bx | base.B2i32(Q != by) | bz | bA | bB + base.B2i32(1 < uint32(bC))
bx:
	bE = (P^-1)&32 + bs + bD
	bF = 1
	bG = bt - bF
	if bG != 0 {
		O = O + 4
		k = k - bF
		bs = bE
		bt = bG
		bu = P
		goto bd
	}
	bH = bE
	goto ba
be:
	P = bu
	goto bf
bg:
	bx = bw
	goto bh
bi:
	S = R
	goto bj
bk:
	bz = 8
	goto bl
bm:
	U = T
	goto bn
bo:
	bA = 4
	goto bp
bq:
	W = V
	goto br
bs:
	bB = 2
	goto bt
bu:
	bC = X
	goto bv
bw:
	bD = bv
	goto bx
bb:
	bI = bH
	goto bc
at:
	ag = 0
	goto h
au:
	bL = bK
	goto av
aw:
	aa = Z
	goto ax
ay:
	bM = 8
	goto az
aA:
	ac = ab
	goto aB
aC:
	bN = 4
	goto aD
aE:
	ae = ad
	goto aF
aG:
	bO = 2
	goto aH
aI:
	bP = af
	goto aJ
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 0 < bQ {
		goto by
	}
	b6 = l
bz:
	if ah != 0 {
		goto bA
	}
	b7 = 0
bB:
	aB = b7
	goto d
by:
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = cT
	n = ai
	bR = l
	bS = bQ
	bT = l
bC:
	if n != 0 {
		goto bD
	}
	ak = -1
bE:
	bU = 0
	bV = 16
	al = *(*int32)(unsafe.Add(a, uint32(aj)))
	am = int32(uint32(al) >> (uint(bV) % 32))
	if am != 0 {
		goto bF
	}
	bW = bU
bG:
	bX = 0
	if am != 0 {
		goto bH
	}
	an = al
bI:
	ao = int32(uint32(an) >> 8)
	if ao != 0 {
		goto bJ
	}
	bY = bX
bK:
	if ao != 0 {
		goto bL
	}
	ap = an
bM:
	aq = int32(uint32(ap) >> 4)
	if aq != 0 {
		goto bN
	}
	bZ = 0
bO:
	if aq != 0 {
		goto bP
	}
	ar = ap
bQ:
	as = int32(uint32(ar) >> 2)
	if as != 0 {
		goto bR
	}
	b0 = 0
bS:
	if as != 0 {
		goto bT
	}
	b1 = ar
bU:
	if n != 0 {
		goto bV
	}
	b2 = bW | base.B2i32(al != bX) | bY | bZ | b0 + base.B2i32(1 < uint32(b1))
bW:
	b3 = (ak^-1)&32 + bR + b2
	b4 = 1
	b5 = bS - b4
	if b5 != 0 {
		aj = aj + 4
		n = n - b4
		bR = b3
		bS = b5
		bT = ak
		goto bC
	}
	b6 = b3
	goto bz
bD:
	ak = bT
	goto bE
bF:
	bW = bV
	goto bG
bH:
	an = am
	goto bI
bJ:
	bY = 8
	goto bK
bL:
	ap = ao
	goto bM
bN:
	bZ = 4
	goto bO
bP:
	ar = aq
	goto bQ
bR:
	b0 = 2
	goto bS
bT:
	b1 = as
	goto bU
bV:
	b2 = bU
	goto bW
bA:
	b7 = b6
	goto bB
m:
	aB = 0
	goto d
n:
	ca = b9
	goto o
p:
	av = au
	goto q
r:
	cb = 8
	goto s
t:
	ax = aw
	goto u
v:
	cc = 4
	goto w
x:
	az = ay
	goto y
z:
	cd = 2
	goto A
B:
	ce = aA
	goto C
D:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cf {
		goto bX
	}
	cv = aC
bY:
	if aD != 0 {
		goto bZ
	}
	cw = 0
b0:
	aX = cw
	goto e
bX:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = cW
	o = aE
	cg = aC
	ch = cf
	ci = aC
b1:
	if o != 0 {
		goto b2
	}
	aG = -1
b3:
	cj = 0
	ck = 16
	aH = *(*int32)(unsafe.Add(a, uint32(aF)))
	aI = int32(uint32(aH) >> (uint(ck) % 32))
	if aI != 0 {
		goto b4
	}
	cl = cj
b5:
	cm = 0
	if aI != 0 {
		goto b6
	}
	aJ = aH
b7:
	aK = int32(uint32(aJ) >> 8)
	if aK != 0 {
		goto b8
	}
	cn = cm
b9:
	if aK != 0 {
		goto ca
	}
	aL = aJ
cb:
	aM = int32(uint32(aL) >> 4)
	if aM != 0 {
		goto cc
	}
	co = 0
cd:
	if aM != 0 {
		goto ce
	}
	aN = aL
cf:
	aO = int32(uint32(aN) >> 2)
	if aO != 0 {
		goto cg
	}
	cp = 0
ch:
	if aO != 0 {
		goto ci
	}
	cq = aN
cj:
	if o != 0 {
		goto ck
	}
	cr = cl | base.B2i32(aH != cm) | cn | co | cp + base.B2i32(1 < uint32(cq))
cl:
	cs = (aG^-1)&32 + cg + cr
	ct = 1
	cu = ch - ct
	if cu != 0 {
		aF = aF + 4
		o = o - ct
		cg = cs
		ch = cu
		ci = aG
		goto b1
	}
	cv = cs
	goto bY
b2:
	aG = ci
	goto b3
b4:
	cl = ck
	goto b5
b6:
	aJ = aI
	goto b7
b8:
	cn = 8
	goto b9
ca:
	aL = aK
	goto cb
cc:
	co = 4
	goto cd
ce:
	aN = aM
	goto cf
cg:
	cp = 2
	goto ch
ci:
	cq = aO
	goto cj
ck:
	cr = cj
	goto cl
bZ:
	cw = cv
	goto b0
E:
	aX = 0
	goto e
F:
	cz = cy
	goto G
H:
	aR = aQ
	goto I
J:
	cA = 8
	goto K
L:
	aT = aS
	goto M
N:
	cB = 4
	goto O
P:
	aV = aU
	goto Q
R:
	cC = 2
	goto S
T:
	cD = aW
	goto U
W:
	aZ = 0
	goto f
}
func Fn16126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, f, t, k, l, d, u, e, v, c, w, n, o, g, p int32
	var h, x, y, z, A, B, C, D, i, E, q, F, G, r, H, I int32
	var s int32
	if l3 != 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	f = 0
e:
	t = 25699296
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	if k != 0 {
		goto f
	}
	l = 0
g:
	if k != 0 {
		goto h
	}
	d = 9157628
i:
	u = m.G0
	e = u - 1024
	m.G0 = e
	v = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	c = Fn16492(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	n = -1
	if v != 0 {
		goto k
	}
	o = d
l:
	if d != 0 {
		goto m
	}
	g = o
n:
	p = 1023
	if p <= l1 {
		goto o
	}
	h = l1
p:
	x = Fn16495(m, c, g, 0, l0, f, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x < 0 {
		i = n
		goto b
	}
	if l2 != 0 {
		goto q
	}
r:
	B = Fn16498(m, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15844(m, e, 1024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	i = B
b:
	Fn16494(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = i
s:
	m.G0 = e + 1024
	if q != 0 {
		goto t
	}
	I = Fn27955(m, l0)
	a = m.M
	s = I
u:
	return s
c:
	j = Fn27955(m, l3)
	a = m.M
	if j < l1 {
		goto v
	}
	b = l1
w:
	if b == 0 {
		s = b
		goto u
	}
	base.MemoryCopy(m, l0, l3, b)
	return b
v:
	b = j
	goto w
d:
	f = 4
	goto e
f:
	l = t
	goto g
h:
	d = l
	goto i
a:
	return 0
j:
	q = -1
	goto s
k:
	o = 25699296
	goto l
m:
	g = d
	goto n
o:
	h = p
	goto p
q:
	z = Fn16497(m, c, g, 0, e, f, h, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z < 0 {
		i = n
		goto b
	}
	goto r
t:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8987103, 64, 8724284)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 9, 109, r, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if l1 != 0 {
		goto x
	}
y:
	return -1
x:
	base.MemoryFill(m, l0, int32(0), l1)
	goto y
}
func Fn16177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var k, l, f, n, o, p, q, r, s, t, u, v, w, x, g, y int32
	var z, A, B, C, D, E, b, F, G, h, H, e, I, J, K, i int32
	var L, c, N, O, d, P, j int32
	_, _, _ = q, u, B
	if l0 == -1 {
		goto d
	}
	q = Fn14963(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn15125(m, l0, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto e
	}
	B = Fn14964(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn15509(m, l0, l4, l6)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	b = D
b:
	if b == 0 {
		goto f
	}
	e = Fn16170(m, b, 23327772, l2, l3, l5, l6)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	c = Fn15839(m, 8, 8985489, 83)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	d = c
c:
	if d != 0 {
		goto i
	}
	Fn14172(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 0
j:
	return j
d:
	if l1 == 0 {
		goto k
	}
	o = Fn14574(m, l1, l4, -1, l6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto b
k:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8985489, 27, 8419315)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 35, 786690, f, f)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
a:
	return 0
e:
	u = Fn14966(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l1 == 0 {
		goto l
	}
	z = Fn14574(m, l1, l4, l0, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	b = z
	goto b
l:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8985489, 37, 8419315)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 35, 786690, g, g)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8985489, 48, 8419315)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 35, 524301, h, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	return 0
g:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8985489, 79, 8420365)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 35, 103, i, i)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = 0
	goto c
h:
	Fn14084(m, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	d = 0
	goto c
i:
	j = d
	goto j
}
func Fn16342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, w, x, c, y, d, z, A, f, B, C, D, E, F, G int32
	var g, H, I, h, i, J, K, j, k, L, l, n, N, o, p, O int32
	var q, P, Q, R, S, T, U, V, W, r, X, Y, Z, s, t, aa int32
	var ab, e int32
	var u, ac, ad, ae, af, ag, ah, ai, aj int64
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = Fn16377(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if c == d {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = C & -61441
	D = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = D | l2
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = Fn16359(m, b+8, b+4, l0, E)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto b
	}
	if l2 != 4096 {
		goto f
	}
	i = b + 8
	if i == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+24)))
	K = *(*int32)(unsafe.Add(a, _consts[112]))
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	ah = *(*int64)(unsafe.Add(a, _consts[113]))
	ai = *(*int64)(unsafe.Add(a, uint32(b+16)))
	aj = *(*int64)(unsafe.Add(a, _consts[114]))
	j = base.B2i32(base.I64_extend_i32_u(J^K)|(ag^ah|(ai^aj)) == 0)
h:
	if j != 0 {
		goto c
	}
	k = b + 8
	if k == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	l = L
j:
	n = b + 8
	if n == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	o = N
l:
	p = b + 8
	if p == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(p)+12))
	q = O
n:
	P = Fn16069(m, l)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn15505(m, P)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn16069(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn15505(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = Fn16315(m, R, V, q)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = r
	if r == 0 {
		goto b
	}
c:
	Y = Fn16355(m, c, l0, 1)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if Y == 0 {
		goto b
	}
	if l2 != 0 {
		goto o
	}
	s = 6
p:
	t = Fn15603(m, w, s, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if t != 0 {
		e = t
		goto d
	}
b:
	Fn16378(m, c)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = 0
d:
	m.G0 = b + 32
	return e
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8982197, 862, 8694136)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 5, 524292, f, f)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	goto d
f:
	if l2 != 0 {
		goto b
	}
	g = b + 8
	if g == 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+24)))
	I = *(*int32)(unsafe.Add(a, _consts[112]))
	ac = *(*int64)(unsafe.Add(a, uint32(g)))
	ad = *(*int64)(unsafe.Add(a, _consts[113]))
	ae = *(*int64)(unsafe.Add(a, uint32(b+16)))
	af = *(*int64)(unsafe.Add(a, _consts[114]))
	h = base.B2i32(base.I64_extend_i32_u(H^I)|(ac^ad|(ae^af)) == 0)
r:
	if h != 0 {
		goto c
	}
	goto b
q:
	h = 1
	goto r
g:
	j = 1
	goto h
i:
	l = 64
	goto j
k:
	o = 64
	goto l
m:
	q = 20
	goto n
o:
	if l2 != 4096 {
		goto b
	}
	s = 912
	goto p
}
func Fn16489(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, e, n, f, o, c, p, g, q, r, s, h, d, i, t int32
	var u, v, w, x, j, y, z, A, k, B, C, D int32
	_, _ = q, y
	l = m.G0
	a = l - 4160
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))) = 0
b:
	e = Fn14950(m, 0, a+4152, a+4140, a+4144, a+4148, a+4136)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e != 0 {
		goto c
	}
d:
	m.G0 = a + 4160
	return
a:
	return
c:
	f = 0
	base.MemoryFill(m, a+32, f, int32(4096))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))))
	if o&2 == f {
		goto e
	}
f:
	c = Fn15862(m, a+4156, 4, 0)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto g
	}
	g = 9139326
h:
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	q = Fn14270(m, a+32, 4096, 9157064, a+16)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[117])))
	h = a + 32
	d = Fn27955(m, h)
	b = m.M
	i = d + h
	Fn14953(m, e, s, i, 4096-d)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn27955(m, i)
	b = m.M
	v = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(b, uint32(a))) = v
	w = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = w
	x = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = x
	j = u + d
	y = Fn14270(m, j+(a+32), 4096-j, 9308535, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15841(m, c, 8979020, 41)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = a + 32
	B = Fn27955(m, k)
	b = m.M
	C = m.T0[l0].(func(*base.Module, int32, int32, int32) int32)(m, k, B, l1)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto b
	}
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[120]))) = 9355702
	goto f
g:
	g = c
	goto h
}
func Fn16559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, v, b, w, q, j, c, h, x, y, z, g, A, d, B, C int32
	var D, r, E, i, F, G, H, e, I, J, K, L, N, O, s, k int32
	var P, Q, R, S, T, U, t, V, u, l, W, n, o, X, f int32
	_, _ = J, R
	p = 0
	v = m.G0
	b = v - 96
	m.G0 = b
	if l1 == p {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = w
g:
	if 0 < q {
		goto h
	}
	if l2 != 0 {
		f = l2
		goto b
	}
	l = Fn16444(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if l != 0 {
		goto i
	}
j:
	f = l
b:
	m.G0 = b + 96
	return f
e:
	o = 0
	if l2 != 0 {
		f = o
		goto b
	}
	if n == 0 {
		f = o
		goto b
	}
	Fn16460(m, n, 9587)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	f = o
	goto b
f:
	q = -1
	goto g
h:
	j = l2
	c = p
k:
	h = 0
	if l1 == h {
		g = h
		goto c
	}
	if c < 0 {
		g = h
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if x <= c {
		g = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y+c<<2)))
	g = z
c:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = Fn16746(m, A, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if d == 0 {
		goto l
	}
	i = 0
	if d == i {
		e = i
		goto d
	}
	if c < 0 {
		e = i
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F <= c {
		e = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+c<<2)))
	e = H
d:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	J = Fn14042(m, b+16, 80, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn27955(m, b+16)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(e)+4))
	O = Fn27955(m, N)
	a = m.M
	s = L + O + 4
	k = Fn15838(m, s, 8978974, 84)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if k == 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 16
	R = Fn14270(m, k, s, 8578749, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn15841(m, T, 8978974, 88)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	t = c + 1
	if l1 == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = V
o:
	if t < u {
		j = d
		c = t
		goto k
	}
	f = d
	goto b
a:
	return 0
l:
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8978974, 77, 9039034)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = 0
	Fn14961(m, 34, 524301, r, r)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = j
	goto e
m:
	n = d
	goto e
n:
	u = -1
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 10452
	goto j
}
func Fn16763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, b, s, t, u, v, w, j, x, y, k, z, l, c, d, g int32
	var A, B, C, e, D, h, E, F, G, H, I, J, K, n, o, p int32
	var L, q, i int32
	var r int64
	_, _, _, _ = v, x, F, J
	f = m.G0
	b = f + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = Fn14029(m, f+-8, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	v = Fn14268(m, l2, 9139833, f+-48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if k == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	l = z
h:
	if l <= 0 {
		i = 1
		goto c
	}
	c = 0
i:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == d {
		e = d
		goto b
	}
	if c < 0 {
		e = d
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A <= c {
		e = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B+c<<2)))
	e = C
b:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	h = Fn16791(m, d, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if h == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	F = Fn14268(m, l2, 9295894, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15841(m, h, 8976449, 84)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = Fn16526(m, l2, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	n = 1
	o = c + n
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	q = L
l:
	if o < q {
		c = o
		goto i
	}
	i = n
c:
	m.G0 = b - -64
	return i
m:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 9355702
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	j = base.I32_wrap_i64(r)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j + 1
	x = Fn14268(m, l2, 9243769, f+-32)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto f
	}
a:
	return 0
d:
	r = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 18446744069414584320 < uint64(r-2147483647) {
		goto m
	}
	goto e
g:
	l = -1
	goto h
j:
	i = 0
	goto c
k:
	q = -1
	goto l
}
func Fn16918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, J, B, b, C, D, K, c, L, N, O, p, q, E, P, d int32
	var e, Q, j, R, S, k, T, U, r, V, W, s, t, F, X, f int32
	var Y, Z, u, aa, g, ab, l, ac, ad, n, ae, af, v, w int32
	var G, ag, ah, ai, aj, ak, h, H, x, y, al, am, an, ao, i, I int64
	var z, A int64
	_ = L
	o = 0
	J = m.G0
	B = 16
	b = J - B
	m.G0 = b
	C = 8
	D = b + C
	K = m.G0
	c = K - B
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	G = 1000000000
	L = Fn27713(m, o, G, c+C)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ah = base.I64_div_u_s(ag, G)
	if D != 0 {
		goto k
	}
l:
	m.G0 = c + 16
	if l0 == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if N&64 != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch O - 23 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
d:
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	s = m.G0
	t = s + -64
	m.G0 = t
	*(*int64)(unsafe.Add(a, uint32(t)+56)) = am
	F = s + -56
	an = *(*int64)(unsafe.Add(a, uint32(s+-8)))
	X = Fn14514(m, an, F)
	a = m.M
	if X != 0 {
		goto o
	}
	f = 0
p:
	if f == 0 {
		goto q
	}
	if l1 == 0 {
		goto e
	}
	g = 0
	ab = m.G0
	l = ab - 16
	m.G0 = l
	ac = Fn14513(m, f, l+8)
	a = m.M
	if ac == g {
		n = g
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l)+8))
	i = ao + base.I64_extend_i32_s(g)*86400
	if 0 < i {
		goto r
	}
	z = base.I64_extend_i32_s(l1)
	if i == 0 {
		A = z
		goto f
	}
	if z < int64(-9223372036854775807-1)-i {
		n = g
		goto b
	}
	A = z
f:
	ad = Fn14514(m, i+A, f)
	a = m.M
	n = ad
b:
	m.G0 = l + 16
	if n != 0 {
		goto e
	}
	v = 0
g:
	m.G0 = t - -64
	w = v
h:
	m.G0 = b + 16
	return w
k:
	*(*int64)(unsafe.Add(a, uint32(D))) = ah
	goto l
n:
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	V = Fn14518(m, l0, al, 0, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	w = V
	goto h
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	p = m.G0
	q = p + -64
	m.G0 = q
	*(*int64)(unsafe.Add(a, uint32(q)+56)) = ai
	E = p + -56
	aj = *(*int64)(unsafe.Add(a, uint32(p+-8)))
	P = Fn14514(m, aj, E)
	a = m.M
	if P != 0 {
		goto s
	}
	d = 0
t:
	if d == 0 {
		r = o
		goto i
	}
	if l1 != 0 {
		goto u
	}
v:
	T = Fn14523(m, l0, d, 23)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	r = T
i:
	m.G0 = q - -64
	w = r
	goto h
s:
	d = E
	goto t
u:
	e = 0
	Q = m.G0
	j = Q - 16
	m.G0 = j
	R = Fn14513(m, d, j+8)
	a = m.M
	if R == e {
		k = e
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(j)+8))
	h = ak + base.I64_extend_i32_s(e)*86400
	if 0 < h {
		goto w
	}
	x = base.I64_extend_i32_s(l1)
	if h == 0 {
		y = x
		goto j
	}
	if x < int64(-9223372036854775807-1)-h {
		k = e
		goto c
	}
	y = x
j:
	S = Fn14514(m, h+y, d)
	a = m.M
	k = S
c:
	m.G0 = j + 16
	if k == 0 {
		r = o
		goto i
	}
	goto v
w:
	H = base.I64_extend_i32_s(l1)
	if H <= h^9223372036854775807 {
		y = H
		goto j
	}
	k = e
	goto c
a:
	return 0
o:
	f = F
	goto p
q:
	Fn14959(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn14960(m, 8984906, 320, 8725850)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	u = 0
	Fn14961(m, 13, 173, u, u)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	v = u
	goto g
e:
	ae = Fn14523(m, l0, f, -1)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	v = ae
	goto g
r:
	I = base.I64_extend_i32_s(l1)
	if I <= i^9223372036854775807 {
		A = I
		goto f
	}
	n = g
	goto b
}
func Fn17466(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, F, b, e, q, f, j, r, k, G, d, s, t, u, H, I int32
	var J, K, g, l, L, n, N, v, w, O, x, P, h, o, Q, p int32
	var R, y, z, S, A, B, T, U, V, C, D, W, X, E, Y, c int32
	i = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	if l0 == i {
		goto c
	}
	e = 1
	if l1 == 0 {
		c = e
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		c = e
		goto b
	}
	f = l1
	j = q
	r = i
	k = i
e:
	G = Fn27948(m, 8877873, j)
	a = m.M
	if G != 0 {
		goto f
	}
	if k != 0 {
		goto g
	}
	d = f
	s = f
h:
	t = f + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u != 0 {
		f = t
		j = u
		r = d
		k = s
		goto e
	}
	if d == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 4 {
		goto c
	}
	I = Fn15941(m, d, b+12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = K
	l = 9130157
j:
	L = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	n = Fn15801(m, L)
	a = m.M
	N = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	v = Fn15801(m, N)
	a = m.M
	if n != v {
		x = v
		goto k
	}
	w = 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if O != 0 {
		g = g + w
		l = l + w
		goto j
	}
	x = n
k:
	if n-x != 0 {
		goto l
	}
	B = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = B
	c = e
b:
	m.G0 = b + 16
	return c
c:
	c = 0
	goto b
d:
	Fn14959(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	Fn14960(m, 8976684, D, 8529194)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = 0
	Fn14961(m, 57, C, E, E)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto c
g:
	Fn14959(m)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn14960(m, 8964748, 38, 8610959)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	c = 0
	goto b
f:
	d = r
	s = k
	goto h
a:
	return 0
i:
	C = 103
	D = 220
	goto d
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = P
	o = 9114834
n:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	p = Fn15801(m, Q)
	a = m.M
	R = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = Fn15801(m, R)
	a = m.M
	if p != y {
		A = y
		goto o
	}
	z = 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S != 0 {
		h = h + z
		o = o + z
		goto n
	}
	A = p
o:
	if p-A == 0 {
		B = 1
		goto m
	}
	C = 104
	D = 228
	goto d
}
func Fn17667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, w, b, x, y, z, A, B, C, l, e, n, g, o, D, E int32
	var h, p, q, i, r, F, f, s, t, j, u, v, c, G int32
	var H, k int64
	d = 0
	w = m.G0
	b = w - 144
	m.G0 = b
	x = Fn15018(m, l3, l4, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x != 1 {
		c = d
		goto a
	}
	z = Fn15023(m, l3, l1, l2)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if z != 1 {
		c = d
		goto a
	}
	B = Fn15028(m, l3, b, 136)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 1 {
		c = d
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	base.MemoryFill(m, l0, int32(0), int32(1024))
	l = 256 - l5
	if 255 < uint32(l) {
		c = 1
		goto a
	}
	e = l
	n = 8
	k = H
c:
	g = n
d:
	if g == 136 {
		goto e
	}
	h = g
f:
	p = h + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+b))))
	if uint32(e) < uint32(q) {
		g = p
		goto d
	}
	i = 2
	r = l0 + q<<(uint(i)%32)
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(l0+e<<(uint(i)%32)))) = F
	f = 1
	s = base.I32_wrap_i64(k) << (uint(f) % 32) & i
	t = f - s
	j = t >> 31
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	u = j ^ -1
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(r))) = u&t | j&(s^8380418)
	v = e + f
	if v != 256 {
		e = v
		n = p
		k = int64(uint64(k) >> 1)
		goto c
	}
	c = f
a:
	Fn15844(m, b, 136)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 144
		return c
	}
b:
	return 0
e:
	o = 0
	D = Fn15028(m, l3, b, 136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	if D == 0 {
		c = o
		goto a
	}
	h = o
	goto f
}
func Fn18071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, t, b, p, d, g, h, i, k, l, u, v, w, q, x, y int32
	var z, n, o, e, f, r, s, A, B, C, D, j int32
	c = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	if l0 == c {
		j = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		goto c
	}
	d = l1
	g = p
	h = c
	i = c
	k = c
	l = c
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch u - 100 {
	case 0:
		goto i
	default:
		n = h
		o = i
		e = k
		f = l
	case 12:
		goto j
	}
d:
	r = d + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		d = r
		g = s
		h = n
		i = o
		k = e
		l = f
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 36
	if e == 0 {
		goto e
	}
	A = Fn15924(m, e, b+12, 256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto e
	}
	j = 0
b:
	m.G0 = b + 16
	return j
c:
	j = 1
	goto b
f:
	n = h
	o = i
	e = k
	f = l
	goto d
g:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8965072, q, 8611022)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	goto b
j:
	w = Fn27948(m, 8549525, g+1)
	a = m.M
	if w != 0 {
		goto f
	}
	if i == 0 {
		n = h
		o = d
		e = d
		f = l
		goto d
	}
	q = 55
	goto g
i:
	v = Fn27948(m, 8802119, g+1)
	a = m.M
	if v != 0 {
		goto f
	}
	if h == 0 {
		n = d
		o = i
		e = k
		f = d
		goto d
	}
	q = 44
	goto g
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	if f == 0 {
		goto c
	}
	C = Fn15924(m, f, b+12, 32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C != 0 {
		goto c
	}
	j = 0
	goto b
}
func Fn18494(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, s, t, c, g, j, u, d, h, k, v, l, e, w, x int32
	var y, n, o, p, q, z, r, i, A, B, C, D, E, F, G, H int32
	var I int32
	var J, K, L, N int64
	f = 0
	b = Fn15839(m, 36, 8982832, 205)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	r = f
e:
	return r
b:
	Fn14757(m, i)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14757(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15012(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15843(m, F, G, 8982832, 192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn15841(m, b, 8982832, 194)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		return 0
	}
a:
	return 0
d:
	J = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	t = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != 0 {
		goto f
	}
	d = f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto h
	}
	l = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e != 0 {
		goto j
	}
	n = 0
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p == 0 {
		goto c
	}
	q = Fn15855(m, o, p, 8982832, 238)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	if q == 0 {
		i = d
		goto b
	}
c:
	r = b
	goto e
f:
	j = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j + 1
	if base.B2i32(0 < j) == 0 {
		i = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = u
	goto g
h:
	k = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k + 1
	if base.B2i32(0 < k) == 0 {
		i = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = v
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if w == 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = y
	goto k
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x + 1
	goto m
}
func Fn18511(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, n, o, d, p, q, r, b, s, f, t, u, v, w int32
	var g, x, y, z, A, B, C, D, e, h, E, F, i, G int32
	var H, j int64
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	c = Fn15839(m, 12, 8982924, 149)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	i = 0
f:
	G = m.G0
	m.G0 = G + 32
	return i
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if r == 0 {
		goto b
	}
	b = Fn15838(m, 8, 8987247, 63)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	f = base.I32_wrap_i64(j)
	t = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t + 1
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+24))
	g = m.T0[w].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if g != 0 {
		e = b
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	m.T0[z].(func(*base.Module, int32))(m, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15436(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15841(m, b, 8987247, 53)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	e = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e != 0 {
		goto h
	}
	Fn15841(m, c, 8982924, 157)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto e
h:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E + 1
	i = c
	goto f
}
func Fn18683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32) int32 {
	a := m.M
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, g, z int32
	var A, B, C, D, E, F, G, b, h, i, j, c, H, I, J, K int32
	var d, e, L, N, O, P, Q, R, S, T, f int32
	if l1 != 0 {
		goto g
	}
	n = Fn15878(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		return 0
	}
h:
	p = Fn18672(m, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto i
	}
	if l13 == 0 {
		goto c
	}
	r = Fn18668(m, l0, 3, l13, l14)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto c
	}
	return 0
g:
	k = Fn15875(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto h
	}
	return 0
a:
	return 0
i:
	return 0
c:
	if l11 == 0 {
		goto j
	}
	t = Fn18668(m, l0, 2, l11, l12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		return 0
	}
j:
	if l15 == 0 {
		goto k
	}
	v = Fn18669(m, l0, 2, l15)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		return 0
	}
k:
	if l9 == 0 {
		goto l
	}
	x = Fn18668(m, l0, 1, l9, l10)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		return 0
	}
l:
	if l7 != 0 {
		goto m
	}
n:
	if l5 == 0 {
		goto d
	}
	B = Fn18667(m, l0, -1, l5, l6)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto d
	}
	return 0
b:
	return f
m:
	g = 0
	z = Fn18668(m, l0, g, l7, l8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		f = g
		goto b
	}
	goto n
d:
	D = Fn18672(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto o
	}
	F = Fn18669(m, l0, -1, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto p
	}
	if l16 == 0 {
		goto e
	}
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h == b {
		goto q
	}
	c = h
r:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H&1 != 0 {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = c + K
f:
	e = d
t:
	*(*int32)(unsafe.Add(a, uint32(l16))) = e
	if e != 0 {
		goto e
	}
	return 0
o:
	return 0
p:
	return 0
e:
	L = Fn18667(m, l0, -1, l3, l4)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if L == 0 {
		goto u
	}
	O = Fn18673(m, l0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O == 0 {
		goto v
	}
	Q = Fn18673(m, l0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == 0 {
		f = 0
		goto b
	}
	S = Fn15880(m, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	f = base.B2i32(S != 0)
	goto b
q:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
		d = b
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j == 0 {
		d = b
		goto f
	}
	c = j
	goto r
s:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = c + I - J
	goto t
u:
	return 0
v:
	return 0
}
func Fn19093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, r, h, k, i, f, d, e, s, t, u, l, v, w, x, b int32
	var c, n, o, y, z, A, B, C, p, D, E, q, F, G, g int32
	j = 0
	r = m.G0
	h = r - 16
	m.G0 = h
	if l0 == j {
		goto g
	}
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k == 0 {
		goto b
	}
	i = l1
	f = k
	d = j
	e = j
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch s - 98 {
	case 0:
		goto i
	default:
		b = d
		c = e
	case 17:
		goto j
	}
c:
	n = i + 20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		i = n
		f = o
		d = b
		e = c
		goto h
	}
	if c == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = Fn15714(m, y)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn15914(m, c, z)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto e
	}
	g = 0
d:
	m.G0 = h + 16
	return g
g:
	g = 0
	goto d
b:
	g = 1
	goto d
f:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8963765, l, 8613613)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	Fn14961(m, 57, 252, 8908320, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = 0
	goto d
j:
	u = Fn27948(m, 8774342, f+1)
	a = m.M
	if u != 0 {
		b = d
		c = e
		goto c
	}
	if e == 0 {
		b = d
		c = i
		goto c
	}
	l = 74
	goto f
i:
	t = Fn27948(m, 8773001, f+1)
	a = m.M
	if t != 0 {
		b = d
		c = e
		goto c
	}
	if d == 0 {
		b = i
		c = e
		goto c
	}
	l = 50
	goto f
a:
	return 0
e:
	if b == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != 0 {
		goto k
	}
	q = 0
l:
	F = Fn15909(m, b, q)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		g = 0
		goto d
	}
	goto b
k:
	D = Fn15110(m, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	q = D
	goto l
}
func Fn19139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, q, e, r, s, h, i, t, u, v, w, f, x int32
	var y, z, j, A, B, C, D, k, l, E, F, G, g, H, d int32
	var c int64
	n = m.G0
	b = n - 48
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if o == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 8734798
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto b
	}
	t = m.T0[i].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto b
	}
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8983602, 70, 8462575)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 182, f, f)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8983602, 97, 8734606)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 57, 201, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = f
c:
	m.G0 = b + 48
	return d
e:
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8983602, 91, 8734606)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 199, e, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = e
		goto c
	}
a:
	return 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, s, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if l == 0 {
		goto d
	}
	m.T0[l].(func(*base.Module, int32))(m, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	if C != 0 {
		d = 1
		goto c
	}
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8983602, 103, 8734606)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 199, g, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = g
	goto c
}
func Fn19144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, p, c, q, r, s, d, t, u, v, e, w, x, y int32
	var f, z, A, B, g, C, D, E, h, F, G, H, i, I, J, K int32
	var j, L, N, O, k, P, Q, l, R, S int32
	var T, U int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	o = Fn15909(m, b, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		return 0
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	r = Fn15909(m, c, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto b
	}
	return 0
a:
	return 0
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	u = Fn15914(m, d, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		return 0
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	x = Fn15914(m, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		return 0
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if f == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	A = Fn15914(m, f, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		return 0
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	D = Fn15914(m, g, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		return 0
	}
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	G = Fn15914(m, h, F)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		return 0
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if i == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	J = Fn15914(m, i, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J == 0 {
		return 0
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if j == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	N = Fn15914(m, j, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		return 0
	}
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if k == 0 {
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	P = Fn15920(m, k, T)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if P == 0 {
		return 0
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if l == 0 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	R = Fn15920(m, l, U)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R == 0 {
		return 0
	}
l:
	return 1
}
func Fn19574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, b, u, v, w, x, y, z, A, o, B, C, D, p, E int32
	var F, g, G, H, I, J, K, L, e, N, O, P, h, Q, d, i int32
	var q, r, s, j, R, S, T, U, k, l, V, n, W, X, Y, Z int32
	var f int32
	c = 0
	t = m.G0
	b = t - 32
	m.G0 = b
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(v)
	w = Fn19570(m, l0, l2, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		f = c
		goto c
	}
	y = Fn19575(m, l0, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		f = c
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if A == 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 0
	p = l0 + 63
	E = Fn15875(m, b+4, p, 256)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 0 {
		goto e
	}
	g = b + 4
	if D != 1143 {
		e = c
		goto d
	}
	G = Fn18672(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		e = c
		goto d
	}
	I = Fn18667(m, g, -1, 23719088, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		e = c
		goto d
	}
	K = Fn18673(m, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = base.B2i32(K != 0)
d:
	if e == 0 {
		goto e
	}
	N = Fn15880(m, b+4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto i
	}
e:
	Fn15888(m, b+4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	Y = Fn15018(m, W, X, l3)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	f = base.B2i32(Y != 0)
c:
	m.G0 = b + 32
	return f
a:
	return 0
g:
	o = Fn15015(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = o
	if o == 0 {
		f = c
		goto c
	}
	goto h
i:
	h = l0 + 320
	if h == 0 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+4)+12))
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
j:
	d = b + 4
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q == i {
		goto k
	}
	j = q
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(d)+24)))
	if R&1 != 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = j + U
f:
	l = k
n:
	Fn15888(m, b+4)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	base.MemoryCopy(m, p, l, n)
	goto b
k:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 0 {
		k = i
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		k = i
		goto f
	}
	j = s
	goto l
m:
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = j + S - T
	goto n
}
func Fn19807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, n, o, p, h, i, q, r, d, s, e, t, u, v, w int32
	var x, j, k, y, z, f, A, g, B, c int32
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	if l2 == 0 {
		c = b
		goto a
	}
	l = Fn27948(m, l2, 8512440)
	a = m.M
	if l == 0 {
		goto d
	}
	u = Fn27948(m, l2, 8473094)
	a = m.M
	if u != 0 {
		c = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15843(m, v, w, 8988793, 186)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if j == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto c
	}
	f = Fn15838(m, j, 8988793, 194)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	if f == 0 {
		c = b
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if g != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
c:
	c = 1
a:
	return c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn15843(m, n, o, 8988793, 186)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 0 {
		goto c
	}
	d = Fn15838(m, h, 8988793, 194)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	if d == 0 {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
	goto c
b:
	return 0
h:
	i = Fn15838(m, 1, 8988793, 191)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	if i != 0 {
		goto c
	}
	c = b
	goto a
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, d, t, e)
	goto j
e:
	k = Fn15838(m, 1, 8988793, 191)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	if k != 0 {
		goto c
	}
	c = b
	goto a
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, f, B, g)
	goto g
}
func Fn19890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aD, h, aE, E, k, aF, aG, aH, d, F, l, G, aI, H, I, r int32
	var aJ, J, K, s, aK, L, t, aL, N, O, u, aM, P, Q, v, aN int32
	var R, w, aO, S, T, U, x, aP, V, e, f, aQ, aR, i, aS, y int32
	var n, W, z, X, c, A, Y, Z, aa, ab, ac, ad, ae, af, ag, aT int32
	var ah, aU, aV, B, g, aW, aX, o, C, ai, aj, ak, aY, al, p, am int32
	var aZ, a0, an, ao, ap, a1, aq, D, ar int32
	var j, q, as, at, au, av, aw, ax, ay, az, aA, aB, b, aC int64
	aD = m.G0
	h = aD - 16
	m.G0 = h
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 246 <= uint32((aE-58)&255) {
		goto j
	}
	aV = Fn27955(m, l0)
	a = m.M
	B = aV & 1073741823
	g = 0
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))))
	if B != aW {
		goto e
	}
	if B != 0 {
		goto l
	}
g:
	if l1 == 0 {
		goto f
	}
	if uint32(g) <= 5 {
		goto f
	}
e:
	aq = g + 1
	if aq != 8 {
		g = aq
		goto k
	}
	D = l2
h:
	m.G0 = h + 16
	return D & 255
j:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	j = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 45 {
		goto m
	}
	switch k - 43 {
	case 0:
		goto n
	default:
		y = l0
		n = k
		as = j
	case 5:
		goto o
	}
p:
	if uint32((n-58)&255) < 246 {
		goto c
	}
	if n&255 == 48 {
		goto q
	}
	c = y
	A = n
r:
	if 10 <= uint32((A-48)&255) {
		b = j
		goto a
	}
	at = base.I64_extend_i32_u(A) & 15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((Y-48)&255) {
		b = at
		goto a
	}
	au = at*10 + base.I64_extend_i32_u(Y)&15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((Z-48)&255) {
		b = au
		goto a
	}
	av = au*10 + base.I64_extend_i32_u(Z)&15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 9 < uint32((aa-48)&255) {
		b = av
		goto a
	}
	aw = av*10 + base.I64_extend_i32_u(aa)&15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 9 < uint32((ab-48)&255) {
		b = aw
		goto a
	}
	ax = aw*10 + base.I64_extend_i32_u(ab)&15
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 9 < uint32((ac-48)&255) {
		b = ax
		goto a
	}
	ay = ax*10 + base.I64_extend_i32_u(ac)&15
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((ad-48)&255) {
		b = ay
		goto a
	}
	az = ay*10 + base.I64_extend_i32_u(ad)&15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 9 < uint32((ae-48)&255) {
		b = az
		goto a
	}
	aA = az*10 + base.I64_extend_i32_u(ae)&15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 9 < uint32((af-48)&255) {
		b = aA
		goto a
	}
	aB = aA*10 + base.I64_extend_i32_u(af)&15
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((ag-48)&255) {
		b = aB
		goto a
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if uint32((aT-48)&255) < 10 {
		goto c
	}
	b = aB*10 + base.I64_extend_i32_u(ag)&15
a:
	if 2147483647 < b+as {
		goto c
	}
	if k == 45 {
		goto s
	}
	aC = b
t:
	ah = base.I32_wrap_i64(aC)
u:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = ah
c:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	D = aU
	goto h
d:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	y = i
	n = aS
	as = q
	goto p
m:
	i = l0 + 1
	q = -1
	goto d
n:
	i = l0 + 1
	q = j
	goto d
o:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aF|32 != 120 {
		i = l0
		q = j
		goto d
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[122]))))
	if aH&8 == 0 {
		i = l0
		q = j
		goto d
	}
	d = l0
v:
	F = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if l == 48 {
		d = F
		goto v
	}
	G = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[122]))))
	if aI&8 == G {
		e = G
		f = E
		goto b
	}
	H = 1
	I = (int32(uint32(base.I32_extend8_s(l<<(uint(H)%32)))>>7)&9 + l) & 15
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[122]))))
	if aJ&8 == 0 {
		e = I
		f = H
		goto b
	}
	J = 4
	K = (int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15 | I<<(uint(J)%32)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[122]))))
	if aK&8 == 0 {
		goto w
	}
	L = (int32(uint32(base.I32_extend8_s(s<<1))>>7)&9+s)&15 | K<<4
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[122]))))
	if aL&8 == 0 {
		e = L
		f = 3
		goto b
	}
	N = 4
	O = (int32(uint32(base.I32_extend8_s(t<<1))>>7)&9+t)&15 | L<<(uint(N)%32)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[122]))))
	if aM&8 == 0 {
		e = O
		f = N
		goto b
	}
	P = 7
	Q = (int32(uint32(base.I32_extend8_s(u<<1))>>(uint(P)%32))&9+u)&15 | O<<4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+P))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[122]))))
	if aN&8 == 0 {
		goto x
	}
	R = (int32(uint32(base.I32_extend8_s(v<<1))>>7)&9+v)&15 | Q<<4
	ar = 8
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+ar))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[122]))))
	if aO&ar == 0 {
		e = R
		f = 6
		goto b
	}
	S = 7
	T = 9
	U = (int32(uint32(base.I32_extend8_s(w<<1))>>(uint(S)%32))&T+w)&15 | R<<4
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d+T))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[122]))))
	if aP&8 == 0 {
		e = U
		f = S
		goto b
	}
	V = U << 4
	if V < 0 {
		goto c
	}
	e = V | (int32(uint32(base.I32_extend8_s(x<<1))>>7)&9+x)&15
	f = 8
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F+f+1))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[122]))))
	if aR&8 == 0 {
		ah = e
		goto u
	}
	goto c
w:
	e = K
	f = 2
	goto b
x:
	e = Q
	f = 5
	goto b
q:
	W = y
y:
	z = W + 1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X == 48 {
		W = z
		goto y
	}
	c = z
	A = X
	goto r
s:
	aC = 0 - b
	goto t
f:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[123]))))
	D = a1
	goto h
i:
	if an != ao {
		goto e
	}
	ap = 0
	if base.B2i32(l1 == ap)|base.B2i32(uint32(g) < 6) == ap {
		goto e
	}
	goto f
z:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[124]))))
	an = 0
	ao = a0
	goto i
l:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))))
	o = l0
	C = aX + 23784816
	ai = B + 1
A:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aj == 0 {
		goto z
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[124]))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+uint32(_consts[124]))))
	if ak != al {
		an = ak
		ao = al
		goto i
	}
	p = 1
	am = ai - p
	if uint32(p) < uint32(am) {
		o = o + p
		C = C + p
		ai = am
		goto A
	}
	goto g
	goto g
}
func Fn19933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, n, o, p, d, q, e, r, s, t, u, v, f, w, x int32
	var y, z, A, g, B, h, C, i, j, c, D, k int32
	l = m.G0
	b = l - 112
	m.G0 = b
	n = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 70
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19866(m, b+8, l1, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(e)
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r == e {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if s&4 != 0 {
		goto c
	}
	t = Fn19879(m, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = t
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if w != 7 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if x != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if y != 0 {
		goto a
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+87)) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if 0 < A {
		goto e
	}
f:
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(g)
	B = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = B + 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	if h == g {
		goto a
	}
	Fn19917(m, h, 8397341, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 7
	j = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if j == 0 {
		goto a
	}
	c = j
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 7
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = D + 1
	k = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if k != 0 {
		c = k
		goto g
	}
a:
	m.G0 = b + 112
	return f
b:
	return 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = v
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 1
	goto f
}
func Fn20091(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, j, c, g, d, e, k, h, l, n, o, i, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int32
	_, _, _ = l, B, D
	b = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if b != 0 {
		goto e
	}
f:
	return
e:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+408)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if f < j {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(q) <= uint32(b) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(r) <= uint32(b) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(t) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+384)) = 0
	goto f
g:
	c = b
	g = 0
j:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(k+l1)))
	if h == 0 {
		goto d
	}
	l = m.T0[h].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	Fn19954(m, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = g + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+384))
	if i < p {
		c = c + 4
		g = i
		goto j
	}
	goto h
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if v != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[126]))
	if x != 0 {
		goto l
	}
m:
	F = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[F].(func(*base.Module, int32))(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	goto b
k:
	Fn19856(m, l0, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
l:
	y = *(*int32)(unsafe.Add(a, _consts[128]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 25702016
	C = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = C - z
	D = 25702052
	E = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = E - 1
	goto m
}
func Fn20118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, g, b, d, l, e, c, n, o, p, q, r, s, t, u, v int32
	var h, w, x, i, y, j, z, f, A, B, C int32
	var D, E int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k != 0 {
		goto f
	}
g:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto h
	}
i:
	if l1 != 0 {
		f = l1
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto j
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, _consts[131]))
	i = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, w, 1, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if i == 0 {
		f = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if j != 0 {
		goto k
	}
l:
	f = 1
a:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	B = *(*int32)(unsafe.Add(a, _consts[132]))
	m.T0[B].(func(*base.Module, int32, int32))(m, A, f+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto g
h:
	b = g
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if uint32(l) <= uint32(l1) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b == n {
		goto n
	}
o:
	if d == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = e
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	q = p&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(q)
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if D != 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+52))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, _consts[133]))
	m.T0[u].(func(*base.Module, int32, int32, int32))(m, s, t, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	if d != 0 {
		b = d
		goto m
	}
	goto i
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = d
	goto e
q:
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	if e == 0 {
		goto q
	}
	goto d
b:
	return
j:
	f = 0
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	base.MemoryFill(m, z, int32(0), j)
	goto l
}
func Fn20226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, c, b, i, e, g, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, C, D, d, h int32
	_, _ = y, A
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 0 {
		goto g
	}
h:
	return
g:
	c = l1
	b = f
i:
	if l2 < 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != l2 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e < 0 {
		goto b
	}
	if 31 < uint32(e) {
		goto d
	}
	if int32(uint32(l3)>>(uint(e)%32))&1 != 0 {
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		goto j
	}
k:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l0 == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(n) <= uint32(b) {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(o) <= uint32(b) {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(b) < uint32(q) {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = b
	d = c
a:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h != 0 {
		c = d
		b = h
		goto i
	}
	goto h
b:
	d = b + 16
	goto a
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[g].(func(*base.Module, int32))(m, j)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto k
	}
c:
	return
e:
	u = *(*int32)(unsafe.Add(a, _consts[126]))
	if u != 0 {
		goto m
	}
n:
	C = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	d = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+528))
	if s == 0 {
		goto e
	}
	Fn19856(m, l0, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	d = c
	goto a
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = b
	d = c
	goto a
m:
	v = *(*int32)(unsafe.Add(a, _consts[128]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = B - 1
	goto n
}
func Fn20245(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, i, j, d, k, l, e, n, o, p, f, q, g, r, s, t int32
	var u, v, w, x int32
	var c float64
	var h int64
	_ = t
	if 67 <= l1 {
		goto d
	}
	if l1 != 66 {
		goto a
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if d&2 != 0 {
		goto b
	}
	if d&44 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 32 <= k {
		goto e
	}
	n = Fn19918(m, l0, 32, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	if n != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = p
g:
	Fn20238(m, f, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(g)
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	s = r&64977 | 514
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(s)
	if l2 == g {
		goto b
	}
	t = Fn19998(m, l0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
b:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	x = w & 65491
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(x)
a:
	return
d:
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	if b&4 != 0 {
		goto a
	}
	if b&40 == 0 {
		goto h
	}
	if 69 < uint32(l1) {
		goto a
	}
	if b&32 == 0 {
		goto i
	}
j:
	j = b&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(j)
	return
h:
	if b&2 == 0 {
		goto a
	}
	Fn20043(m, l0, 1)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
c:
	return
i:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_gt(base.F64_abs(c), float64(9.223372036854775e+18)) != 0 {
		goto a
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto a
	}
	h = base.I64_trunc_sat_f64_s(c)
	if 18446744073709551613 < uint64(h+9223372036854775807) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto j
f:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+18)) = uint8(v)
	goto b
e:
	l = d & 45
	*(*uint16)(unsafe.Add(a, uint32(l0)+16)) = uint16(l)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = e
	goto g
}
func Fn20295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, o, h, p, i, q, j, r, g, b, s, t, u, k, l int32
	var v, d, w, e, x, y, z, f int32
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if uint32(o) < uint32(l1) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(i)+220))
	j = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, i, l1, c+12, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if j != 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != l1 {
		goto f
	}
g:
	l = Fn20219(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if w&32 != 0 {
		goto h
	}
	Fn19910(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = l
b:
	m.G0 = c + 16
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 75617
	*(*int32)(unsafe.Add(a, uint32(c))) = 8645452
	h = 11
	Fn19851(m, h, 9005116, c)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		f = h
		goto b
	}
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = j
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	f = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	if l1 == 1 {
		goto j
	}
	k = 0
k:
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(k)
	goto g
j:
	k = 100
	goto k
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = *(*int32)(unsafe.Add(a, uint32(e)+144))
	*(*int32)(unsafe.Add(a, uint32(e)+144)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = y - 1
	goto i
}
func Fn20357(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, s, c, t, h, u, i, d, b, j, v, w, k, l, n, o int32
	var p, e, q, r, x, f int32
	g = 0
	s = m.G0
	c = s - 16
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4607182418800017408
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if t == g {
		f = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < h {
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 2147483647
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4746794007244308480
	return 0
a:
	return f
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = 20
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = 4626322717216342016
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	o = n + l<<3
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(o-4))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(o-8))) = p
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == e {
		f = e
		goto a
	}
	r = n + q<<3
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(r-4))) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(r-8))) = 2
	f = e
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	d = 0
	b = u
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j < i {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if v != 2 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if w == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+8+(j-i)<<2))) = d + 1
b:
	k = d + 1
	if h != k {
		d = k
		b = b + 12
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto e
	}
	goto d
g:
	return 19
}
func Fn20571(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, k, g, d, h, e, l, n, o, p, q, r, s, t int32
	var u, v, w, x, y, z, A, B, i, C, f, D, E int32
	b = l0
a:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = j
g:
	switch c - 139 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 30, 32, 34, 35, 36, 37:
		goto b
	case 29:
		goto i
	case 31:
		goto j
	case 33:
		goto k
	case 38:
		goto c
	case 39:
		goto l
	default:
	}
	if c == 36 {
		goto m
	}
b:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(b)+5)))
	if A&1056 != 0 {
		goto n
	}
	if c == 176 {
		goto o
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	f = C
e:
	return base.I32_extend8_s(f)
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = Fn20414(m, D, 0)
	a = m.M
	return base.I32_extend8_s(E)
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b = z
	goto a
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if x != 88 {
		goto b
	}
	goto c
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = *(*int32)(unsafe.Add(a, uint32(t)+20))
	v = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<4+8)))
	b = w
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(p)+20))
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	b = r
	goto a
f:
	h = 68
	e = int32(*(*int16)(unsafe.Add(a, uint32(b)+32)))
	if e < 0 {
		f = h
		goto e
	}
	l = int32(*(*int16)(unsafe.Add(a, uint32(d)+34)))
	if l <= e {
		f = h
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+e*12)+5)))
	return base.I32_extend8_s(o)
j:
	g = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if g == 0 {
		goto b
	}
	d = g
	goto f
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = k
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b = B
	goto a
o:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if i != 176 {
		c = i
		goto g
	}
	goto d
	goto d
}
func Fn20597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, p, d, h, q, b, r, i, s, t, u, j, v, w, k, x int32
	var l, f, y, n, z, o, A, B, e int32
	var c int64
	g = l2
	p = m.G0
	d = p - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if h != 177 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = x + g<<4 + 8
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if 2 <= uint32(y) {
		goto e
	}
	if f != 0 {
		n = f
		goto c
	}
f:
	e = 0
a:
	m.G0 = d + 16
	return e
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 0
	A = Fn20498(m, z, n, o, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = A
	goto a
d:
	if h != 139 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, q, 52)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	s = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(s)
	t = 178
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(u)+132))
	if j <= i {
		goto h
	}
	k = 131072
i:
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	e = b
	goto a
g:
	n = l1
	goto c
b:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	Fn19917(m, l0, 9242617, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = w | 131072
	goto i
e:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	e = f
	goto a
}
func Fn20951(m *base.Module, l0 int32) {
	a := m.M
	var k, l, d, n, o, b, p, g, h, c, q, r, s, t, u, e int32
	var i, j, v, w, x, y, z, A, f, B, C, D, E, F, G, H int32
	var I, J, K, L int32
	_, _ = F, H
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(n) <= uint32(o) {
		goto b
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(d)+48))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	if p != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = q - 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+56))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	u = base.I32_rem_u_s(s, t)
	e = r + u<<2
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = i + 16
	if b != i {
		e = j
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	w = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w - 1
	Fn20954(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(z) < uint32(y) {
		goto e
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if f == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	if B != 0 {
		goto g
	}
h:
	J = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[J].(func(*base.Module, int32))(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 0
c:
	L = m.G0
	m.G0 = L + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	C = *(*int32)(unsafe.Add(a, _consts[128]))
	D = m.T0[C].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 25702016
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = G - D
	H = 25702052
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = I - 1
	goto h
}
func Fn21063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, g, p, q, d, r, s, b, t, j, e, c, u, v, k int32
	var l, n, h, w, x, y, z, A, B, C, D, E, F, i int32
	_, _ = A, C
	f = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(o)+16))
	p = base.I32_div_s(g+3, int32(2))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 0 {
		goto c
	}
	d = p << 3
	r = Fn19861(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto e
	}
f:
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 7
c:
	if l1 != 0 {
		h = f
		goto b
	}
	i = f
d:
	return i
b:
	w = *(*int32)(unsafe.Add(a, _consts[126]))
	if w != 0 {
		goto g
	}
h:
	E = *(*int32)(unsafe.Add(a, _consts[127]))
	m.T0[E].(func(*base.Module, int32))(m, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	i = h
	goto d
i:
	if d != 0 {
		goto j
	}
k:
	if g <= 0 {
		goto l
	}
	j = 4
	e = 0
	c = f
m:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c < u {
		goto n
	}
o:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
	*(*int32)(unsafe.Add(a, uint32(b+j+k<<2))) = e
	l = c
p:
	n = e + 1
	if g != n {
		e = n
		c = l
		goto m
	}
	h = b
	goto b
a:
	return 0
e:
	b = Fn19863(m, base.I64_extend_i32_u(d))
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto i
	}
	goto f
j:
	base.MemoryFill(m, b, int32(0), d)
	goto k
l:
	if l1 != 0 {
		h = b
		goto b
	}
	i = b
	goto d
q:
	l = c + 1
	goto p
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1+j+c<<2)))
	if e == v {
		goto q
	}
	goto o
g:
	x = *(*int32)(unsafe.Add(a, _consts[128]))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = 25702016
	B = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[129])) = B - y
	C = 25702052
	D = *(*int32)(unsafe.Add(a, _consts[130]))
	*(*int32)(unsafe.Add(a, _consts[130])) = D - 1
	goto h
}
func Fn21122(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, d, y, z, A, B, C, D, l, n, o, E, F, p, q int32
	var r, f, b, g, s, G, c, e, t, u, H, h, v, i, w int32
	var I, x, J, K int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	I = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	x = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	if x+base.I64_extend_i32_s(d) <= I {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn21140(m, j, l1, A, l0+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = D
	return
e:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	l = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d <= 0 {
		i = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	o = n + 4
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	p = F + base.I32_wrap_i64(x)
	q = o
	r = 0
	f = p
	b = l
	g = 0
f:
	s = f + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	c = r + G - 2
	e = q
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t < c {
		goto h
	}
	if c == t {
		goto i
	}
	h = b
	v = g
j:
	if uint32(s) < uint32(p+d) {
		q = e
		r = c
		f = s
		b = h
		g = v
		goto f
	}
	i = h
a:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i - w
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if d <= z {
		goto e
	}
	goto c
d:
	return
h:
	u = e + 4
	if u != o+E<<2 {
		e = u
		goto g
	}
	i = b
	goto a
i:
	H = c - g + 2
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(H)
	h = b + 1
	v = c
	goto j
}
func Fn21205(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, B, C, D, q, r, h, E, b, d, F, i, j, k, l, s int32
	var t, u, n, v, e, w, o, G, x, H, y, I, J, p, K, L int32
	var z, A, N, f int32
	var c int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if B != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+72))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+4)))
	q = g + D*104
	r = *(*int32)(unsafe.Add(a, uint32(q)+152))
	if r != 0 {
		goto f
	}
	h = 0
g:
	E = *(*int32)(unsafe.Add(a, uint32(q)+156))
	b = E - 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if d < 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b < d {
		goto h
	}
	i = d
i:
	j = 0
	if i == j {
		e = j
		goto c
	}
	k = F
	l = h
	s = i
j:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if t == u {
		goto k
	}
	e = t - u
c:
	if 0 <= e {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
a:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = w
	if b == w {
		f = 0
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(b) <= uint32(o) {
		goto n
	}
	if o != 0 {
		goto o
	}
	x = 64
p:
	c = base.I64_extend_i32_s(x)
q:
	if uint64(c) < uint64(base.I64_extend_i32_u(b)) {
		c = c << 1
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = 7
	I = Fn19861(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I != 0 {
		f = y
		goto b
	}
	p = Fn19865(m, H, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if p == 0 {
		f = y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = p
	*(*uint32)(unsafe.Add(a, uint32(l0)+64)) = uint32(c)
	L = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	z = p
	A = L
r:
	if b != 0 {
		goto s
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = N + b
u:
	f = 0
b:
	return f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	goto u
f:
	h = r + 1
	goto g
h:
	i = b
	goto i
k:
	n = 1
	v = s - n
	if v != 0 {
		k = k + n
		l = l + n
		s = v
		goto j
	}
	e = j
	goto c
l:
	if e != 0 {
		goto a
	}
	if b <= d {
		goto a
	}
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = G
	A = 0
	goto r
o:
	x = o
	goto p
d:
	return 0
s:
	base.MemoryCopy(m, z+A, h, b)
	goto t
}
func Fn21283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, C, c, r, d, s, t, D, e, E, F, u, f, j, k, G int32
	var H, v, w, l, x, g, b, n, o, y, h, z, p, I, A, B int32
	var i int32
	q = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == q {
		goto a
	}
	d = r
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(t) <= uint32(s) {
		goto f
	}
	u = d
	f = s
	j = t
g:
	if uint32(j) <= uint32(f) {
		goto a
	}
	k = Fn21301(m, l1, u+f+16, j-f, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if k != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + l
	g = l
j:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == o {
		p = 0
		goto d
	}
	y = n - o
	if uint32(y) < uint32(g) {
		goto k
	}
	h = g
l:
	z = h + o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	if z != n {
		p = h
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	p = h
d:
	Fn21280(m, l0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	A = g - p
	if A != 0 {
		g = A
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		d = B
		goto e
	}
a:
	i = 0
c:
	m.G0 = c + 16
	return i
f:
	Fn21280(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = e
	f = F
	j = E
	goto g
b:
	return 0
h:
	if k != 81 {
		i = k
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != 0 {
		goto m
	}
	v = 81
n:
	i = v
	goto c
m:
	v = 0
	goto n
i:
	if w != 0 {
		goto o
	}
	x = 81
p:
	i = x
	goto c
o:
	x = 0
	goto p
k:
	h = y
	goto l
}
func Fn21377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, s, t, u, c, j, f, k, l, v, h, w, n, x, g, o int32
	var i, y, d, p, z, A, B, C, D, q, r, E, F, G, H, e int32
	var I int32
	_ = G
	b = 0
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < b {
		goto f
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if u&1 != 0 {
		e = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if l2 != 259 {
		goto g
	}
	if j == 0 {
		e = b
		goto a
	}
	g = c + 36
	o = b
h:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	y = m.G0
	d = y - 16
	m.G0 = d
	if i == 0 {
		goto e
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+52))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, i, l1, 16, d+12, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B != 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = base.B2i32(D != 0)
i:
	m.G0 = d + 16
	if q == 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = Fn21310(m, F, l1, 1, 259, l3, l4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
c:
	e = 0
a:
	I = m.G0
	m.G0 = I + 32
	return e
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j == 0 {
		e = b
		goto a
	}
	f = c + 40
	k = b
k:
	l = *(*int32)(unsafe.Add(a, uint32(f-4)))
	if l == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		goto d
	}
	h = Fn21310(m, l, l1, 0, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if h == 81 {
		goto d
	}
	if h != 0 {
		e = h
		goto a
	}
d:
	n = k + 1
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(n) < uint32(x) {
		f = f + 28
		k = n
		goto k
	}
	goto c
b:
	return 0
e:
	q = 0
	goto i
j:
	r = o + 1
	E = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if uint32(r) < uint32(E) {
		g = g + 28
		o = r
		goto h
	}
	goto c
	goto c
}
func Fn21716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, S, T, j, k, t, U, V, W, X, Y, l, Z, aa, ab, ac int32
	var ad, ae, u, v, w, c, d, af, b, ag, e, x, y, z, A, B int32
	var C, D, n, E, F, G, H, f, g, I, ah, ai, aj, ak, al, am int32
	var J, K, h, an int32
	var L, N, ao, ap, o, p, q, r, O, i, P, Q, s int64
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(T)+216))
	L = *(*int64)(unsafe.Add(a, uint32(l0)+944))
	if L == 0 {
		goto h
	}
	N = L
i:
	k = l0 + 1056
	Fn22133(m, k)
	a = m.M
	t = l1 + 16
	ao = *(*int64)(unsafe.Add(a, uint32(k)))
	ap = *(*int64)(unsafe.Add(a, uint32(t)))
	o = ao - ap
	if 9223372036854774 < o {
		goto j
	}
	if o < -9223372036854774 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = base.I32_div_s(U-V, int32(1000))
	p = base.I64_extend_i32_s(W) + o*1000
e:
	q = N - p
	X = Fn21693(m, l0)
	a = m.M
	r = Fn21381(m, l0, X)
	a = m.M
	if q < r {
		goto l
	}
	O = r
m:
	if r == 0 {
		goto n
	}
	i = O
o:
	if i <= 0 {
		goto p
	}
	l = 1
	Z = Fn21322(m, l0, 0)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		g = l
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if ab != 0 {
		g = l
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 0 {
		goto q
	}
	ad = Fn21322(m, l0, 0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if ad != 0 {
		g = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 0 {
		goto r
	}
	v = -1
s:
	if u != 0 {
		goto t
	}
	w = j
u:
	c = v
	d = w
v:
	P = 1000
	if uint64(P) <= uint64(i) {
		goto w
	}
	Q = i
x:
	if l2 != 0 {
		goto y
	}
	s = 0
z:
	af = m.G0
	b = af - 32
	m.G0 = b
	if d&c == -1 {
		goto A
	}
	if d == -1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 513
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = 1
C:
	if c != -1 {
		goto D
	}
	y = e
E:
	z = Fn21789(m, b, y, s)
	a = m.M
	if z <= 0 {
		f = z
		goto c
	}
	if d == -1 {
		goto F
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	C = base.B2i32(B&12289 != 0)
	if B&16896 != 0 {
		goto G
	}
	D = C
H:
	n = D
	E = 1
I:
	if c == -1 {
		f = n
		goto c
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+E<<3)+6)))
	G = n | F&2
	if F&29184 != 0 {
		goto J
	}
	H = G
K:
	f = H
c:
	m.G0 = b + 32
	g = f
b:
	if l2 != 0 {
		goto L
	}
M:
	switch g + 1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	al = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l0, aj)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	h = al
d:
	an = m.G0
	m.G0 = an + 32
	return h
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = 60000
	goto i
j:
	p = 9223372036854775807
	goto e
k:
	p = int64(-9223372036854775807 - 1)
	goto e
l:
	O = q
	goto m
n:
	i = q
	goto o
p:
	Fn21447(m, l0, 8437527, 0)
	a = m.M
	Y = m.ExcPending
	if Y == 0 {
		h = 28
		goto d
	}
a:
	return 0
q:
	c = j
	d = -1
	goto v
r:
	v = j
	goto s
t:
	w = -1
	goto u
w:
	Q = P
	goto x
y:
	s = Q
	goto z
A:
	ag = Fn22137(m, s)
	a = m.M
	f = ag
	goto c
B:
	e = 0
	goto C
D:
	x = b + e<<3
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 514
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	y = e + 1
	goto E
F:
	A = 0
	n = A
	E = A
	goto I
G:
	D = C | 4
	goto H
J:
	H = G | 4
	goto K
f:
	h = K
	goto d
L:
	I = Fn21708(m, l0)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if I != 0 {
		K = I
		goto f
	}
	goto M
O:
	if l3 != 0 {
		goto P
	}
	J = 0
Q:
	K = J
	goto f
N:
	Fn21447(m, l0, 8590412, 0)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	h = 27
	goto d
P:
	J = 28
	goto Q
}
func Fn21717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, v, l, g, w, b, x, c, y, z, A, n, B, o, h, p int32
	var C, D, E, e, q, i, j, F, G, r, H, s, t, k, d, u int32
	var I, J int64
	f = 0
	v = m.G0
	l = 16
	g = v - l
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	w = m.G0
	b = w - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if x == f {
		goto c
	}
	c = l1 + 32
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	n = Fn21617(m, c, l2, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if n == 2 {
		goto f
	}
	o = 27
g:
	if n != 0 {
		goto h
	}
	h = 0
i:
	if h != 0 {
		d = h
		goto a
	}
	p = Fn22102(m, c, 9350794, 2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if p != 0 {
		d = p
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+80)))
	E = D | 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+80)) = uint8(E)
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = Fn21330(m, l0, q, i, e, q, b+12)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if j != 81 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	r = f
k:
	Fn21446(m, l0, 2, i, r)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != e {
		goto l
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	k = l0 + 1056
	Fn22133(m, k)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = J
	d = t
a:
	u = 16
	m.G0 = b + u
	m.G0 = g + u
	return d
c:
	d = 55
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(A)
	goto e
b:
	return 0
f:
	o = 100
	goto g
h:
	h = o
	goto i
j:
	if j != 0 {
		d = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = G
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e - s
	d = 0
	goto a
}
func Fn21754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, b, c, e, f, g, h, n, i, o, j, p, q, r, s int32
	var t, u, v, w, k, x, y int32
	l = m.G0
	d = 32
	b = l - d
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	if c&544 == d {
		goto f
	}
	f = c
g:
	g = int32(uint32(f^-1)>>9) & 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g*5 + 23804447
	h = Fn21717(m, l0, l1, 8580213, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = g
	if l0 == 0 {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if i == 32 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if o&8 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if j != 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, _consts[134]))
	if r <= 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9016486
	s = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn21459(m, l0, 9005384, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	u = 32
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(u)
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if w&8 == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if k != 0 {
		goto k
	}
e:
	Fn21450(m, l0, 8403557, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.G0 = b + 32
	return h
f:
	e = c | 512
	*(*int32)(unsafe.Add(a, uint32(l2)+440)) = e
	f = e
	goto g
c:
	return 0
d:
	v = 32
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(v)
	if l0 == 0 {
		goto a
	}
	goto j
h:
	p = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if p <= 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[134]))
	if 0 < q {
		goto i
	}
	goto b
k:
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if x <= 0 {
		goto a
	}
	goto e
	goto e
}
func Fn21774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, c, C, D, E, F, G, o, H, I, d int32
	var J, K, L, p, N, O, P, Q, g, R, S, e, T, h, i, U int64
	var V, j, q, r, W, k, s, l, f, n, t, u, v, w, x, y int64
	_ = F
	z = m.G0
	b = z - 16
	m.G0 = b
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if A&1 != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto b
	}
	B = m.G0
	c = B - 32
	m.G0 = c
	C = Fn27705(m, 24457104, c+16)
	a = m.M
	if C == 0 {
		goto d
	}
	F = Fn27704(m, c)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = L
	o = G
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	m.G0 = c + 32
	N = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	if N == O {
		goto f
	}
g:
	d = l0 + 56
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	Q = *(*int64)(unsafe.Add(a, uint32(d)))
	g = P - Q
	if 9223372036853 < g {
		goto h
	}
	if g < -9223372036853 {
		goto i
	}
	R = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	S = int64(*(*int32)(unsafe.Add(a, uint32(d)+8)))
	e = R + g*1000000 - S
c:
	if e < 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	h = T + e
	i = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if h < i {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	j = base.I64_div_s(h, i)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = h - j*i
	q = 9223372036854775807
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	W = base.I64_div_s(q, j)
	if W < r {
		goto j
	}
	k = r * j
k:
	s = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	l = k + s
	if base.B2i32(s < 0)^base.B2i32(l < k) != 0 {
		goto l
	}
	f = l
m:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if f < n {
		goto n
	}
	t = n
o:
	if n == 0 {
		goto p
	}
	u = t
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = u
a:
	v = int64(-9223372036854775807 - 1)
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	x = base.I64_extend_i32_u(l1)
	if w <= x|v {
		goto r
	}
	y = w - x
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = y
b:
	m.G0 = b + 16
	return
d:
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(c)+24))
	E = base.I32_div_s(D, int32(1000))
	p = K
	o = E
	goto e
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == I {
		goto a
	}
	goto g
h:
	e = 9223372036854775807
	goto c
i:
	e = int64(-9223372036854775807 - 1)
	goto c
j:
	k = q
	goto k
l:
	f = l>>63 ^ int64(-9223372036854775807-1)
	goto m
n:
	t = f
	goto o
p:
	u = f
	goto q
r:
	y = v
	goto s
}
func Fn21896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) {
	a := m.M
	var f, g, h, c, b, i, j, d, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, e, E, F, G, H int32
	var I, J int32
	f = l1
	g = l2
	h = m.G0
	c = h - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(b)+453)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+452)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = l3
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = *(*int32)(unsafe.Add(a, uint32(j)+52))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	l = k & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(l)
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+277)))
	o = n&65534 | base.B2i32(d != 0)
	*(*uint16)(unsafe.Add(a, uint32(l0)+277)) = uint16(o)
	if l3 <= 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	if 0 <= l3 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = 0
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	s = r & -5
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(s)
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if v == 0 {
		goto e
	}
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+452)))
	if x != 255 {
		goto g
	}
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+453)))
	if A == 255 {
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	C = B | 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(C)
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if D&8 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, _consts[136]))
	if G <= 0 {
		goto a
	}
j:
	H = int32(*(*int8)(unsafe.Add(a, uint32(b)+452)))
	I = int32(*(*int8)(unsafe.Add(a, uint32(b)+453)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	Fn21455(m, l0, 8949932, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto k
	}
a:
	m.G0 = c + 16
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+1192)) = l3
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1524)))
	q = p | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+1524)) = uint8(q)
	goto b
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	if w&1 != 0 {
		goto c
	}
	goto f
g:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+199)))
	z = y | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+199)) = uint8(z)
	goto h
i:
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if E <= 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[136]))
	if 0 < F {
		goto j
	}
	goto a
k:
	return
}
func Fn22060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, b, c, l, n, o, p, f, g, q, h, r, s, i, t int32
	var u, v, w, x, j, y, z, A, e, B, C int32
	var D, E, F int64
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 - 256 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	}
a:
	m.G0 = d + 16
	return 0
b:
	if e != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = 30
	*(*uint8)(unsafe.Add(a, uint32(B)+456)) = uint8(C)
	goto a
e:
	e = 104 - f
	goto b
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if u&1 == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	if v&8 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 25519148 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if D == 0 {
		goto f
	}
g:
	j = b + 48
	E = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(d))) = F
	Fn21701(m, l1, 6, d)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto h
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+124)))
	A = z | 8
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(A)
	goto a
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c == 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if l != 0 {
		goto a
	}
	n = Fn27948(m, 9205069, c)
	a = m.M
	if n == 0 {
		goto i
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 104 {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if g != 50 {
		goto j
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	h = 0 - q
k:
	if h == 0 {
		goto l
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if i != 51 {
		goto m
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	e = 0 - t
	goto b
i:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = 11
	*(*uint8)(unsafe.Add(a, uint32(o)+456)) = uint8(p)
	goto a
j:
	h = 50 - g
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = 20
	*(*uint8)(unsafe.Add(a, uint32(r)+456)) = uint8(s)
	goto a
m:
	e = 51 - i
	goto b
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto a
	}
	goto g
h:
	return 0
}
func Fn22063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, d, p, q, r, h, s, b, t, u, i, j, c, v, w int32
	var x, k, y, z, A, l, B, C, D, E, F, G, H, I, J, K int32
	var L, f, g int32
	var n int64
	e = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l2)+440))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2068)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2065)))
	h = 27
	s = *(*int32)(unsafe.Add(a, _consts[137]))
	b = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 1, 128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		f = h
		g = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[138]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if r&1 != 0 {
		goto c
	}
	i = 23808884
d:
	if int32(uint32(q&8)>>3) != 0 {
		goto e
	}
	j = 23808884
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p << 15 >> 31 & j
	c = b + 68
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 65536
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, _consts[137]))
	k = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	if k == 0 {
		goto g
	}
	l = Fn21302(m, d+12, 25519148, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l != 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = 0
	g = L
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = d + 16
	return f
a:
	return 0
c:
	i = 23808848
	goto d
e:
	j = i
	goto f
g:
	z = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = h
	g = e
	goto b
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn21272(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[H].(func(*base.Module, int32))(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = l
	g = e
	goto b
}
func Fn22294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, C, n, c, o, p, f, g, h, q, r, i, b, e, s, D int32
	var t, E, u, v, F, w, G, j, x, y, k, l, z, H, A, B int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = n << 1
	o = 3
	p = d & o
	f = l1
	g = l3
	h = l4
b:
	q = *(*int32)(unsafe.Add(a, uint32(C+g<<2)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 0
	if base.B2i32(uint32(d) < 4) == i {
		goto c
	}
	x = r
	y = i
d:
	k = q + y<<1
	l = x
	z = p
e:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(H)
	A = z - 1
	if A != 0 {
		k = k + 2
		l = c + l
		z = A
		goto e
	}
f:
	B = 1
	if 2 <= h {
		f = f + 4
		g = g + B
		h = h - B
		goto b
	}
a:
	return
c:
	b = q
	e = r
	s = i
g:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(D)
	t = c + e
	E = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(b+2))) = uint16(E)
	u = 4
	v = c + t
	F = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	*(*uint16)(unsafe.Add(a, uint32(b+u))) = uint16(F)
	w = c + v
	G = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(G)
	j = s + u
	if d&-4 != j {
		b = b + 8
		e = c + w
		s = j
		goto g
	}
	if p == 0 {
		goto f
	}
	x = n<<(uint(o)%32) + e
	y = j
	goto d
}
func Fn22339(m *base.Module, l0 int32) {
	a := m.M
	var g, w, b, h, x, d, i, j, y, z, e, k, A, l, n, o int32
	var B, p, C, D, f, q, E, r, s, t, F, u, G, H, v, I int32
	var c int64
	g = 0
	w = m.G0
	b = w - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+364))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if g < x {
		goto b
	}
c:
	m.G0 = b + 32
	return
b:
	d = l0 + 248
	i = g
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	z = *(*int32)(unsafe.Add(a, uint32(j)+20))
	e = z << 2
	k = e + (b + 16)
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if A == 0 {
		goto e
	}
f:
	f = y << 2
	q = b + f
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if E == 0 {
		goto g
	}
h:
	v = i + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	if v < I {
		d = d + 4
		i = v
		goto d
	}
	goto c
e:
	l = e + (l0 + 88)
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto i
	}
	p = n
j:
	C = *(*int32)(unsafe.Add(a, uint32(e+(h+84))))
	Fn22335(m, l0, p, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto f
i:
	o = Fn22409(m, l0)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l))) = o
		p = o
		goto j
	}
a:
	return
g:
	r = f + (l0 + 104)
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto k
	}
	u = s
l:
	G = *(*int32)(unsafe.Add(a, uint32(f+(h+100))))
	Fn22335(m, l0, u, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	goto h
k:
	t = Fn22409(m, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = t
	u = t
	goto l
}
func Fn22357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, H, I, c, n, o, p, q, r, s, f, g, h, i, t, u int32
	var v, w, x, y, b, z, j, d, A, B, k, C, D, E, J, F int32
	var l, K, G, L, N, O int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = e - H
	I = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	c = l5 - 1
	if c == 0 {
	} else {
		n = c & 3
		if n != 0 {
			o = l2
			p = c
			q = l4
			r = n
			s = e
			for {
				f = q + 4
				g = 1
				h = o + g
				i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
				*(*int32)(unsafe.Add(a, uint32(f))) = i - s
				t = p - g
				u = r - g
				if u != 0 {
					o = h
					p = t
					q = f
					r = u
					s = i
					continue
				}
				break
				break
			}
			v = h
			w = t
			x = f
			y = i
		} else {
			v = l2
			w = c
			x = l4
			y = e
		}
		if uint32(l5-2) < 3 {
		} else {
			b = x + 16
			z = y
			j = 0
			for {
				d = v + j
				A = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = A - z
				B = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
				*(*int32)(unsafe.Add(a, uint32(b-8))) = B - A
				k = 4
				C = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
				*(*int32)(unsafe.Add(a, uint32(b-k))) = C - B
				D = int32(*(*uint8)(unsafe.Add(a, uint32(d+k))))
				*(*int32)(unsafe.Add(a, uint32(b))) = D - C
				E = j + k
				if w != E {
					b = b + 16
					z = D
					j = E
					continue
				}
				break
				break
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if J == 0 {
	} else {
		F = I + l1<<2
		l = F + 52
		K = *(*int32)(unsafe.Add(a, uint32(l)))
		G = K - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = G
		if G != 0 {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			N = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			O = base.I32_div_u_s(L, N)
			*(*int32)(unsafe.Add(a, uint32(l))) = O
			*(*int32)(unsafe.Add(a, uint32(F+12))) = 15010
		}
	}
	return
}
func Fn22540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, z, e, p, q, b, f, A, B, r, c, s, t, u, v, w int32
	var d, g, h, i, C, j, D, k, n, E, F, o, G, H, l, I int32
	var J, x int32
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = (y + z) & 65535
	e = l5 - 1
	if e == 0 {
	} else {
		p = e & 3
		if p != 0 {
			q = e
			b = 0
			for {
				f = 4
				A = *(*int32)(unsafe.Add(a, uint32(l2+b+f)))
				B = *(*int32)(unsafe.Add(a, uint32(l3+b+f)))
				*(*int32)(unsafe.Add(a, uint32(l4+b+f))) = (A + B) & 65535
				r = q - 1
				c = b + f
				if p<<2 != c {
					q = r
					b = c
					continue
				}
				break
				break
			}
			s = r
			t = l2 + c
			u = l3 + c
			v = l4 + c
		} else {
			s = e
			t = l2
			u = l3
			v = l4
		}
		if uint32(l5-2) < 3 {
		} else {
			w = s
			d = 0
			for {
				g = v + d
				h = 4
				i = t + d
				C = *(*int32)(unsafe.Add(a, uint32(i+h)))
				j = u + d
				D = *(*int32)(unsafe.Add(a, uint32(j+h)))
				k = 65535
				*(*int32)(unsafe.Add(a, uint32(g+h))) = (C + D) & k
				n = 8
				E = *(*int32)(unsafe.Add(a, uint32(i+n)))
				F = *(*int32)(unsafe.Add(a, uint32(j+n)))
				*(*int32)(unsafe.Add(a, uint32(g+n))) = (E + F) & k
				o = 12
				G = *(*int32)(unsafe.Add(a, uint32(i+o)))
				H = *(*int32)(unsafe.Add(a, uint32(j+o)))
				*(*int32)(unsafe.Add(a, uint32(g+o))) = (G + H) & k
				l = 16
				I = *(*int32)(unsafe.Add(a, uint32(i+l)))
				J = *(*int32)(unsafe.Add(a, uint32(j+l)))
				*(*int32)(unsafe.Add(a, uint32(g+l))) = (I + J) & k
				x = w - h
				if x != 0 {
					w = x
					d = d + l
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn23294(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var x, g, y, z, h, A, i int32
	var j, e, k, B, l, C, f, n, o, a, d, p, q, r, s, t int64
	var u, v, w, b int64
	Fn24923(m, 10, 15901)
	c = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	g = Fn22893(m, 25703148, l0, l1)
	c = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(c, uint32(l1)))
	if z <= 0 {
		goto e
	}
f:
	i = 0
g:
	return i
b:
	return 0
e:
	if g != 0 {
		i = g
		goto g
	}
	j = base.I64_extend_i32_s(l0)
	e = j*235 - 234
	k = 19
	if 0 <= e {
		goto h
	}
	l = 1
	C = base.I64_div_s(e+l, k)
	f = C - l
i:
	n = f*13753 + 12084
	o = base.I64_div_s(n, int64(25920))
	a = o + f*29
	d = base.I64_rem_s(a, int64(7))
	if 6 < uint64(d) {
		goto c
	}
	if int64(1)<<(uint(d)%64)&84 == 0 {
		goto c
	}
	b = a + 1
a:
	if uint64(b+2147483648) <= 4294967295 {
		goto j
	}
	*(*int32)(unsafe.Add(c, uint32(l1))) = 1
	goto f
c:
	p = n - o*25920
	if p < 16405 {
		goto d
	}
	if d != 1 {
		goto d
	}
	q = 12
	r = base.I64_rem_s(j*q+17, int64(19))
	if r < 0 {
		goto k
	}
	s = q
l:
	if r < s {
		goto m
	}
	t = a
n:
	b = t
	goto a
h:
	B = base.I64_div_s(e, k)
	f = B
	goto i
d:
	if p < 23270 {
		b = a
		goto a
	}
	if d != 0 {
		b = a
		goto a
	}
	u = 12
	v = base.I64_rem_s(base.I64_extend_i32_s(l0-1)*u+17, int64(19))
	if v < 0 {
		goto o
	}
	w = u
p:
	b = a + base.I64_extend_i32_u(base.B2i32(w <= v))
	goto a
k:
	s = -7
	goto l
m:
	t = a + 2
	goto n
o:
	w = -7
	goto p
j:
	h = base.I32_wrap_i64(b)
	Fn22894(m, 25703148, l0, h, l1)
	c = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return h
}
func Fn23514(m *base.Module, l0 int32) {
	a := m.M
	var l, n, D, o, p, E, q, r, e, s, F, t, f, g, u int64
	var h, b, i, c, v, w, x, j, y, z, A, B, k, C, d int32
	l = 0
	h = 0
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if b == h {
		goto a
	}
	if base.I32_extend16_s(b) <= 0 {
		goto a
	}
	i = base.I32_extend16_s(b)
	if b != 1 {
		goto b
	}
	s = l
	y = h
c:
	z = l0 + 4 + y<<2
	F = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
	t = F*10 + s
	*(*int32)(unsafe.Add(a, uint32(z))) = base.I32_wrap_i64(t) & 268435455
	f = int64(uint64(t) >> 28)
d:
	if f == 0 {
		goto a
	}
	if uint32(b) <= 127 {
		goto e
	}
f:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	n = l
	c = l0 + 8
	v = h
g:
	w = c - 4
	D = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	o = 10
	p = D*o + n
	x = 268435455
	*(*int32)(unsafe.Add(a, uint32(w))) = base.I32_wrap_i64(p) & x
	E = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	q = 28
	r = E*o + int64(uint64(p)>>(uint(q)%64))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.I32_wrap_i64(r) & x
	e = int64(uint64(r) >> (uint(q) % 64))
	j = v + 2
	if i&32766 != j {
		n = e
		c = c + 8
		v = j
		goto g
	}
	if b&1 == 0 {
		f = e
		goto d
	}
	s = e
	y = j
	goto c
e:
	A = 128
	if uint32(b) <= uint32(A) {
		goto h
	}
	B = b
i:
	g = f
	k = i<<2 + l0 + 4
	C = i
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(g) & 268435455
	d = C + 1
	u = int64(uint64(g) >> 28)
	if u == 0 {
		goto k
	}
	if d != B {
		g = u
		k = k + 4
		C = d
		goto j
	}
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	goto f
h:
	B = A
	goto i
k:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(d)
	return
}
func Fn23619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b, c, P, Q, R, S, T, U, V, W, k, v, X, w, l, x int32
	var y, Y, z, Z, aa, A, B, d, ab, ac, ad, ae, af, e, ag, C int32
	var f, D, n, ah, ai, h, aj, E, o, ak, al, g, i, F, p, G int32
	var am, H, an, ao, I, ap, aq, ar, as, at, au, av, j, q, aw, ax int32
	var ay, az, r, s, aA, J, t, K, L, aB, N, aC, aD, O, u int32
	var aE int64
	b = m.G0
	c = b + -64
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+40))
	m.T0[Q].(func(*base.Module, int32, int32, int32))(m, b+-16, l2, l4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < S {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+56))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if V+W <= U {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 8
a:
	m.G0 = c - -64
	return
b:
	return
e:
	k = b + -16
	v = 0
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if X <= v {
		B = v
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+0)))
	A = aa
h:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = A
	B = 1
f:
	if B == 0 {
		goto a
	}
	d = 1
i:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+44))
	m.T0[ac].(func(*base.Module, int32, int32, int32))(m, b+-40, l2, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ae {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if af != 1 {
		goto j
	}
	e = b + -40
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ag <= 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E = 0
	o = *(*int32)(unsafe.Add(a, uint32(aj+E)))
	if E <= o {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g = h
	i = al + o&2147483647
c:
	*(*int32)(unsafe.Add(a, uint32(b+-44))) = i
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F != 0 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(an+0)))
	I = ao
o:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = I
k:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l2, b+-48, l4)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(at+au<<2))) = ar
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = b + -56
	q = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	if q == 0 {
		goto p
	}
	aw = Fn27955(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
q:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aE
	Fn25364(m, av, c, ax, l4)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = az + 1
	r = b + -16
	s = 0
	if d < s {
		u = s
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if aA <= d {
		u = s
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if J != 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+d<<2)))
	O = aD
s:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = O
	u = 1
d:
	if u != 0 {
		d = d + 1
		goto i
	}
	goto a
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(w+0))))
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if y <= l {
		goto t
	}
	z = l
u:
	A = z | 1610612736
	goto h
t:
	Y = *(*int32)(unsafe.Add(a, uint32(x)+28))
	z = Y + (l - y)
	goto u
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 3
	goto a
l:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(C+0))))
	if !(n < D) {
		ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
		g = f
		i = ai + n - D
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = f
	i = ah + n
	goto c
m:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = h
	i = ak + o
	goto c
n:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(F+0))))
	G = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if G <= p {
		goto v
	}
	H = p
w:
	I = H | 1610612736
	goto o
v:
	am = *(*int32)(unsafe.Add(a, uint32(g)+28))
	H = am + (p - G)
	goto w
p:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
	goto q
r:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(J+d<<1))))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+32))
	if L <= t {
		goto x
	}
	N = t
y:
	O = N | 1610612736
	goto s
x:
	aB = *(*int32)(unsafe.Add(a, uint32(K)+28))
	N = aB + (t - L)
	goto y
}
func Fn23838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, f, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w, g, x, y, z, A, B, C, e, D, c, E int32
	var d, F, G, H, I, J int64
	h = m.G0
	b = h - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.T0[j].(func(*base.Module, int32, int32, int32, int32))(m, f, l1, l2, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = l2 + 212
b:
	m.G0 = b + 48
	return
a:
	return
f:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if v == 0 {
		goto g
	}
	B = Fn23832(m, l2+96, l1, l0+4, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0 - B
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+200)) = l0
	*(*int32)(unsafe.Add(a, uint32(l2)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(l2)+188)) = l2 + 192
	D = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = D + e
	c = b + 8
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(E)
	F = *(*int64)(unsafe.Add(a, uint32(b)+37))
	*(*int64)(unsafe.Add(a, uint32(l2)+125)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l2)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l2)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l2)+96)) = J
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto f
	}
	goto e
g:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if w != 1 {
		goto h
	}
	g = l2 + 96
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == 3 {
		y = int32(*(*int16)(unsafe.Add(a, uint32(g)+12)))
		z = int32(*(*int8)(unsafe.Add(a, uint32(l0)+8)))
		*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 0 - (y - z)
		e = 0
		goto c
	}
h:
	Fn23833(m, l2+96, l1, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = 0
	goto c
}
func Fn23843(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v int32
	_, _, _, _, _, _, _, _, _ = d, f, h, j, l, o, q, s, u
	c = m.G0
	b = c - 48
	m.G0 = b
	switch l0 {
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
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
c:
	u = Fn26628(m, l1, 23913624, 0, -1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 23913624
	goto a
k:
	s = Fn26628(m, l1, 23913886, 0, -1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 23913886
	goto a
j:
	q = Fn26628(m, l1, 23913858, 0, -1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 23913858
	goto a
i:
	o = Fn26628(m, l1, 23913802, 0, -1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 23913802
	goto a
h:
	l = Fn26628(m, l1, 23913768, 0, -1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 23913768
	goto a
g:
	j = Fn26628(m, l1, 23913722, 0, -1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 23913722
	goto a
f:
	h = Fn26628(m, l1, 23913690, 0, -1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 23913690
	goto a
e:
	f = Fn26628(m, l1, 23913668, 0, -1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 23913668
	goto a
d:
	d = Fn26628(m, l1, 23913644, 0, -1)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23913644
		goto a
	}
b:
	return
}
func Fn23964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, w, b, i, x, n, j, y, z, A, o, B, C, p, D, E int32
	var F, G, c, H, k, I, g, q, r, J, K, L, N, O, P, Q int32
	var R, S, T, U, s, V, W, t, X, Y, Z, aa, d, ab, l, ac int32
	var h, u, v, ad, ae, af, ag, ah, e int32
	_, _, _, _ = K, N, ae, ag
	f = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	i = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if x != i {
		j = i
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if n&64 != 0 {
		j = i
		goto c
	}
	j = int32(uint32(n&128) >> 7)
c:
	if j == 0 {
		goto d
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+140)))
	if P&1 == 0 {
		e = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if Q == 0 {
		e = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = Fn23965(m, R, l2+72)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	if S == 0 {
		e = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, l1, l2, l3)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U == Y {
		e = t
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	d = b + 12
	ab = 8
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(d))) = 24307284
	l = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if l == 0 {
		goto e
	}
	h = Fn26892(m, l)
	a = m.M
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if h <= 1023 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	v = u | -32
g:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 1
h:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	ae = Fn26655(m, l2+136, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto b
	}
	ag = Fn26647(m, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	e = t
a:
	m.G0 = b + 80
	return e
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+76)))
	if y&1 == 0 {
		e = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if z == 0 {
		e = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	p = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, o, l1, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A == E {
		e = p
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(F)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	c = b + 12
	H = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	k = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if k == 0 {
		goto i
	}
	g = Fn26892(m, k)
	a = m.M
	q = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if g <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	r = q | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 1
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = Fn26655(m, l2+72, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = Fn26647(m, c)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		e = p
		goto a
	}
b:
	return 0
i:
	I = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(I)
	goto l
j:
	r = q&31 | g<<5
	goto k
e:
	ac = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ac)
	goto h
f:
	v = u&31 | h<<5
	goto g
}
func Fn24370(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var i, o int64
	var j, c, k, b, p, e, f, l, q, r, s, t, g, u, d, n int32
	var v, h int32
	i = int64(uint64(l1) >> 32)
	j = base.I32_wrap_i64(i)
	c = base.I32_wrap_i64(l1)
	if l1&281470698455295 != 0 {
		goto d
	}
	k = int32(uint32(c)>>8)&255 | int32(uint32(c)>>16) | j
	if k != 1 {
		h = k
		goto a
	}
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if 0 < b {
		goto e
	}
f:
	if -1 <= b {
		goto g
	}
h:
	r = Fn27035(m, l0+40, b+1, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto i
	}
	if r == 0 {
		d = b
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	g = t
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = g + 1
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int64)(unsafe.Add(a, uint32(u+g<<3))) = l1
	d = b
c:
	n = 0
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n < v {
		h = n
		goto a
	}
	if 524288 <= d {
		goto k
	}
	h = d<<13 | 454
a:
	return h
d:
	if l1&1099511627775 == 83887360 {
		goto l
	}
	if i != 0 {
		goto b
	}
	if c&255 != 0 {
		goto b
	}
	return c | 194
l:
	return j | 193
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = p
	f = 0
m:
	o = *(*int64)(unsafe.Add(a, uint32(e)))
	if o == l1 {
		goto n
	}
	l = f + 1
	if b != l {
		e = e + 8
		f = l
		goto m
	}
	goto f
n:
	d = f
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b < q {
		g = b
		goto j
	}
	goto h
i:
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 15
	return 0
}
func Fn24385(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, G, p, q, H, r, g, b, c, h, i, s, t, I, d, e int32
	var j, k, u, v, J, w, x, y, K, l, n, z, o, A, B, C int32
	var D, E, F int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if f < G {
		goto a
	}
	F = -1
b:
	return F
a:
	p = l0 + f<<4
	q = p + 56
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	r = H - 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	g = p + 44
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = c << 3
	i = 32 - h
	s = int32(uint32(b)>>(uint(i)%32)) & 255
	t = l0 + c<<2
	I = *(*int32)(unsafe.Add(a, uint32(t+24)))
	if uint32(s) < uint32(I) {
		goto d
	}
	d = t + 20
	e = i
	j = h
	k = c
	u = b
e:
	v = 4
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	w = j - 8
	x = k - 1
	if k < v {
		goto f
	}
	y = 0
g:
	K = *(*int32)(unsafe.Add(a, uint32(d-16)))
	l = int32(int64(int32(int64(int32(-256)<<(uint(e)%32))|int64(y))&u) | int64(K<<(uint(e)%32)))
	n = e + 8
	z = int32(uint32(l)>>(uint(n)%32)) & 255
	if uint32(J) <= uint32(z) {
		d = d - v
		e = n
		j = w
		k = x
		u = l
		goto e
	}
	o = n
	A = w
	B = x
	C = z
	D = l
h:
	if B < 4 {
		goto i
	}
	E = 0
j:
	*(*int32)(unsafe.Add(a, uint32(g))) = int32(int64(int32(int64(int32(-256)<<(uint(o)%32))|int64(E))&D) | int64((C+1)<<(uint(o)%32)))
	F = b
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = f + 1
	return b
d:
	o = i
	A = h
	B = c
	C = s
	D = b
	goto h
f:
	y = int32(base.Ui32(int32(-1)) >> (uint(j) % 32))
	goto g
i:
	E = int32(base.Ui32(int32(-1)) >> (uint(A) % 32))
	goto j
}
func Fn24451(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, k, l, n, e, g, o, p, b, q, r, s, h, i, t int32
	var u, c, v, w, d, x, y, z, A, B, C, D, E, F, G, H int32
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < j {
		goto b
	}
	if l1 == 0 {
		goto e
	}
	f = Fn12103(m, l1, 23941040, 23941120, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	n = *(*int32)(unsafe.Add(a, _consts[140]))
	if l != n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if e == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s < 2 {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 27
d:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.T0[G].(func(*base.Module, int32))(m, l1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
g:
	return
b:
	if l1 == 0 {
		goto g
	}
	goto d
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.T0[D].(func(*base.Module, int32))(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32))(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
c:
	Fn27005(m, d, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(y)
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if h != 0 {
		d = h
		goto c
	}
	i = Fn25405(m, 24)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if i == 0 {
		goto j
	}
	c = Fn26999(m, i, 15796, 0, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	d = c
	goto c
a:
	return
f:
	g = Fn25405(m, 24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto k
	}
	b = Fn26999(m, g, 15796, 0, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < r {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	d = b
	goto c
k:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < p {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto d
j:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < u {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
}
func Fn24835(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, q, c, r, s, t, d, u, v, k, l, w, x, y, n, o int32
	var h, f, z, i, A, B, j, C, D, b, E, F, G, p, H, I int32
	var J, g int32
	var K, L, N int64
	_, _ = A, I
	e = 0
	q = m.G0
	c = q + -64
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < r {
		g = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == 0 {
		goto d
	}
	j = e
e:
	C = Fn24714(m, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	b = Fn25405(m, 32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if b == 0 {
		goto f
	}
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(F)
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	if j != 0 {
		goto g
	}
	p = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(p)
	Fn26378(m, l0, C, b, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = b
b:
	m.G0 = c - -64
	return g
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	g = 0
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	I = Fn26647(m, d)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	g = 0
	goto b
d:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	d = Fn24847(m, l2, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if k < 0 {
		goto j
	}
	l = k >> 5
k:
	if l <= 0 {
		i = e
		goto c
	}
	w = Fn26680(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if n < 0 {
		goto l
	}
	o = n >> 5
m:
	h = o<<1 + 2
	f = Fn25405(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto i
	}
	if h == 0 {
		i = f
		goto c
	}
	base.MemoryCopy(m, f, w, h)
	i = f
c:
	A = Fn26647(m, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		j = i
		goto e
	}
a:
	return 0
j:
	l = v
	goto k
l:
	o = y
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	p = 1
	goto h
}
func Fn25396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, u, k, b, l, c, v, n, o, d, e, w, x, y, z, p int32
	var q, f, A, r, s, g, h, B, C, D, E, t, i int32
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j < u {
		i = j
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l1 <= k {
		i = 1
		goto b
	}
	if l2 != 0 {
		goto h
	}
	b = l1 + k
i:
	if b <= l1 {
		goto c
	}
	if b <= 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = Fn25405(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	if l < 0 {
		goto d
	}
	n = l + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n < o {
		goto j
	}
	d = o
k:
	if d < b {
		goto l
	}
	e = b
m:
	if e == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, c, w, e)
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if x != 0 {
		goto n
	}
o:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return p
b:
	return i
c:
	if l1 <= 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = Fn25405(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	if q < 0 {
		goto f
	}
	r = q + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if r < s {
		goto p
	}
	g = s
q:
	if g < l1 {
		goto r
	}
	h = l1
s:
	if h == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, f, B, h)
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if C != 0 {
		goto t
	}
g:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return t
h:
	b = l2
	goto i
a:
	return 0
j:
	d = n
	goto k
l:
	e = d
	goto m
n:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn25407(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto o
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	i = 0
	goto b
p:
	g = r
	goto q
r:
	h = g
	goto s
t:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn25407(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn25710(m *base.Module, l0 int32, l1 int32) int32 {
	t := m.M
	var g, h, i, e, j, a, n, b, f, k, l, c, o, d, p, q int32
	var r, s int32
	g = l0
	h = l1
e:
	i = g
	e = 256
f:
	j = int32(*(*uint8)(unsafe.Add(t, uint32(i))))
	a = base.I32_extend8_s(j)
	switch j - 32 {
	case 0, 13:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto g
	default:
	}
	if j == 95 {
		goto a
	}
g:
	if 4 < uint32((a-9)&255) {
		goto h
	}
a:
	i = i + 1
	e = e + 256
	goto f
i:
	return s
h:
	if a != 0 {
		goto j
	}
	b = e
k:
	f = 256
	k = h
l:
	l = int32(*(*uint8)(unsafe.Add(t, uint32(k))))
	c = base.I32_extend8_s(l)
	switch l - 32 {
	case 0, 13:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12:
		goto m
	default:
	}
	if l == 95 {
		goto b
	}
m:
	if 4 < uint32((c-9)&255) {
		goto n
	}
b:
	f = f + 256
	k = k + 1
	goto l
j:
	if uint32((a-65)&255) < 26 {
		goto o
	}
	n = a
p:
	b = n&255 + e
	goto k
o:
	n = a | 32
	goto p
n:
	if c != 0 {
		goto q
	}
	d = f
r:
	if (d|b)&255 == 0 {
		goto s
	}
	if d != b {
		goto t
	}
c:
	r = 8
	g = g + b>>(uint(r)%32)
	h = h + d>>(uint(r)%32)
	goto e
q:
	if uint32((c-65)&255) < 26 {
		goto u
	}
	o = c
v:
	d = o&255 + f
	goto r
u:
	o = c | 32
	goto v
d:
	goto i
s:
	s = 0
	goto d
t:
	p = 255
	q = b&p - d&p
	if q != 0 {
		s = q
		goto d
	}
	goto c
	goto c
}
func Fn25823(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, q, c, r, s, t int32
	var d, u, e, v, w, x, y, z, A, B, C, D int32
	var E int64
	_, _ = x, z
	f = m.G0
	b = f - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 45472 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
a:
	m.G0 = b + 80
	return
e:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if k != 0 {
		goto f
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if n != 0 {
		goto h
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	c = Fn26315(m, 0, -1, l1+p, q, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < s {
		goto a
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+23)))
	if t&-3 != 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e = l1 + u
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	v = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn26649(m, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = Fn26655(m, l0+36, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = Fn26647(m, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+48))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = int32(uint32(D) >> 2)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1 + C
	goto a
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i == 6 {
		goto e
	}
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1 + l
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + o
	goto i
b:
	return
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	goto a
}
func Fn26143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, u, c, v, w, f, b, x, g, h, y, z, i, A, j, B int32
	var k, C, l, D, n, E, o, F, p, G, q, H, r, I, s, J int32
	var t, K, d int32
	e = 0
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if e < v {
		d = e
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if w == 0 {
		goto d
	}
	f = l1 + 520
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, f, b, int32(104))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+34)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if g != 0 {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 0 {
		goto i
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l != 0 {
		goto k
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 0 {
		goto m
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto o
	}
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if p != 0 {
		goto q
	}
r:
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != 0 {
		goto s
	}
t:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != 0 {
		goto u
	}
v:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s != 0 {
		goto w
	}
x:
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if t != 0 {
		goto y
	}
c:
	d = l1
b:
	m.G0 = c + 16
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 624
	d = e
	goto b
e:
	h = 260
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	y = Fn26127(m, g, l1+h, c+12, l3)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+560)) = y
	i = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if i < A {
		d = i
		goto b
	}
	goto f
a:
	return 0
g:
	Fn26158(m, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto h
i:
	Fn26158(m, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto j
k:
	Fn26158(m, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto l
m:
	Fn26158(m, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto n
o:
	Fn26158(m, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto p
q:
	Fn26158(m, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto r
s:
	Fn26158(m, q)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto t
u:
	Fn26158(m, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto v
w:
	Fn26158(m, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto x
y:
	Fn26158(m, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn26300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, b, h, p, i, q, r, s, t, u, d, e, v, w, x int32
	var y, g, z, A, B, f, C, D, j, k, l, n, E, F, G int32
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+66)))
	if p == 0 {
		goto a
	}
	i = b + 66
	q = *(*int32)(unsafe.Add(a, uint32(h)+224))
	if q != 0 {
		goto e
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(b)+112)))
	if 256 <= uint32(s) {
		goto a
	}
	d = i
	e = 1
b:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+67)) = uint8(v)
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h)+200)))
	if w == 12 {
		goto f
	}
	l = e
	n = d
g:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E <= 0 {
		goto h
	}
c:
	m.G0 = c + 16
	return
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = int32(*(*int8)(unsafe.Add(a, uint32(b)+61)))
	d = t
	e = u
	goto b
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+67)))
	if r == 0 {
		goto a
	}
	d = i
	e = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto c
f:
	switch e - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		goto i
	}
d:
	k = c + 12
	l = j - k
	n = k
	goto g
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if uint32(A) <= 1 {
		goto l
	}
	f = c + 12
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(D)
	j = f + 2
	goto d
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 2 {
		goto n
	}
	g = c + 12
o:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(z)
	j = g + 1
	goto d
n:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1
	y = 15
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(y)
	g = c + 13
	goto o
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	B = 14
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(B)
	f = c + 13
	goto m
h:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn26168(m, F, n, l, l0+16, G, l0+24, l1, l2)
	a = m.M
	goto c
}
func Fn26309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b int32
	if uint32(l0-192) <= 127 {
		goto c
	}
	if uint32(l0-592) < 128 {
		goto d
	}
	if uint32(l0-880) < 128 {
		goto e
	}
	if uint32(l0-1328) < 128 {
		goto f
	}
	if uint32(l0-12352) < 128 {
		goto g
	}
	if uint32(l0-12448) < 128 {
		goto h
	}
	if uint32(l0-65376) < 128 {
		goto i
	}
	c = -1
	if uint32(l0) < 128 {
		b = c
		goto a
	}
	if uint32(l0-118784) < 12288 {
		goto b
	}
	if uint32(l0) < 13312 {
		goto b
	}
	if l0&-16384 != 65536 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 & 130944
	return int32(uint32(l0) >> 7)
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 192
	return 249
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 592
	return 250
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 880
	return 251
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1328
	return 252
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12352
	return 253
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 12448
	return 254
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 65376
	return 255
a:
	return b
j:
	if l0 == 65279 {
		b = c
		goto a
	}
	if 8175 < uint32(l0-57344) {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0 & 65408
	b = int32(uint32(l0-44032) >> 7)
	goto a
}
func Fn26376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, b, w, x, y, p, i, q, j, c, d, k, l, r, g, z int32
	var s, A, B, C, n, e, f, t, D, o, u, h, E int32
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	x = m.T0[w].(func(*base.Module, int32) int32)(m, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = x & 2147483647
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = base.I32_rem_s(i^67108864, q)
	c = j
	d = -1
	k = q
	l = 0
d:
	r = p + c*12
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if i == g {
		goto e
	}
	if 0 <= g {
		e = d
		f = k
		goto c
	}
	if d < 0 {
		goto f
	}
	n = d
g:
	if g == -2147483647 {
		h = n
		goto a
	}
	e = n
	f = k
c:
	if l == 0 {
		goto h
	}
	o = l
i:
	u = base.I32_rem_s(c+o, f)
	if u != j {
		c = u
		d = e
		k = f
		l = o
		goto d
	}
	if 0 <= e {
		h = e
		goto a
	}
	if g == -2147483647 {
		h = j
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
a:
	E = *(*int32)(unsafe.Add(a, uint32(p+h*12)+4))
	m.G0 = b + 32
	return E
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	A = m.T0[z].(func(*base.Module, int32, int32) int32)(m, b+12, b+8)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if A == 0 {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		e = d
		f = C
		goto c
	}
	h = c
	goto a
f:
	n = c
	goto g
h:
	t = 1
	D = base.I32_rem_s(i, f-t)
	o = D + t
	goto i
}
func Fn26434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, q, d, f, r, g, s, h, t, i, e, u, v, j, k int32
	var w, l, x, n, o, y int32
	var p int64
	c = m.G0
	b = c + -64
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < q {
		goto a
	}
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(d)
	if l1 != 0 {
		goto b
	}
c:
	if l2 != 0 {
		goto d
	}
e:
	if l3 != 0 {
		goto f
	}
g:
	if l4 == 0 {
		goto h
	}
	e = c + -48
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = 23948564
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(u)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	j = e
	k = v
i:
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if w != 0 {
		goto j
	}
	l = 0
k:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if x != 0 {
		goto l
	}
	n = 0
m:
	if k&1 != 0 {
		goto n
	}
	o = 0
o:
	Fn26430(m, b, l, n, o, j, l5, l6)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto p
	}
a:
	m.G0 = b - -64
	return
b:
	f = c + -12
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = 23948564
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(r)
	goto c
d:
	g = c + -24
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(g))) = 23948564
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(s)
	goto e
f:
	h = c + -36
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(h))) = 23948564
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	goto g
h:
	i = 0
	j = i
	k = base.B2i32(l3 != i)
	goto i
j:
	l = c + -12
	goto k
l:
	n = c + -24
	goto m
n:
	o = c + -36
	goto o
p:
	return
}
func Fn26552(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, I, l, x, y, J, n, o, K, p, c, z, d, q, A, L int32
	var N, O, B, P, b, C, h, r, D, s, Q, R, S, T, t, U int32
	var u, e, V, E, F, i, G, v, W, j, k, H, f, w int32
	_ = W
	g = 0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < g {
		goto f
	}
	x = l >> 5
g:
	switch x - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
j:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if A == 0 {
		w = g
		goto c
	}
	L = Fn27013(m, A, l1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	return base.B2i32(0 <= L)
c:
	return w
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == 0 {
		goto k
	}
	s = C
l:
	Q = *(*int32)(unsafe.Add(a, uint32(s)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	S = m.T0[R].(func(*base.Module, int32, int32) int32)(m, s, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto d
	}
	return S
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if l&2 != 0 {
		goto m
	}
	B = O
n:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	b = P
	goto e
i:
	y = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if n < y {
		goto o
	}
	o = n >> 5
p:
	if uint32(o) <= uint32(y) {
		d = 65535
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n&2 != 0 {
		goto q
	}
	p = K
r:
	c = int32(*(*uint16)(unsafe.Add(a, uint32(p+0))))
	if c&63488 != 55296 {
		d = c
		goto a
	}
	if c&1024 == 0 {
		goto s
	}
	d = c
a:
	q = d
t:
	if 65535 < q {
		b = q
		goto e
	}
	goto j
f:
	x = I
	goto g
o:
	o = J
	goto p
q:
	p = l1 + 6
	goto r
s:
	if 1 == o {
		d = c
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p+2))))
	if z&64512 != 56320 {
		d = c
		goto a
	}
	q = c<<10 + z - 56613888
	goto t
d:
	return 0
m:
	B = l1 + 6
	goto n
u:
	if 1114111 < uint32(b) {
		w = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if b < U {
		f = g
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+16))
	e = u - 1
	if u < 2 {
		f = e
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(t+u<<2-8)))
	if V <= b {
		f = e
		goto b
	}
	E = int32(uint32(e) >> 1)
	if E == 0 {
		f = e
		goto b
	}
	F = 0
	i = E
	G = e
v:
	v = *(*int32)(unsafe.Add(a, uint32(t+i<<2)))
	W = base.B2i32(b < v)
	if b < v {
		goto w
	}
	j = i
x:
	if b < v {
		goto y
	}
	k = G
z:
	H = int32(uint32(j+k) >> 1)
	if j != H {
		F = j
		i = H
		G = k
		goto v
	}
	f = k
b:
	w = f & 1
	goto c
k:
	h = l0
A:
	r = *(*int32)(unsafe.Add(a, uint32(h)+48))
	if r == 0 {
		goto u
	}
	D = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if D == 0 {
		h = r + 4
		goto A
	}
	s = D
	goto l
w:
	j = F
	goto x
y:
	k = i
	goto z
}
func Fn26624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var f, g, w, x, k, e, c, l, y, n, o, z, p, i, A, q int32
	var r, s, j, h, t, B, u, a, b, C, D, v int32
	f = int32(*(*int8)(unsafe.Add(d, uint32(l1))))
	g = f & 255
	if 0 <= f {
		goto c
	}
	e = 1
	c = 65533
	if l2 == e {
		a = e
		b = c
		goto a
	}
	if 4294967264 <= uint32(f) {
		goto d
	}
	if uint32(f) < 4294967234 {
		a = e
		b = c
		goto a
	}
	h = e
	t = g & 31
e:
	B = int32(*(*uint8)(unsafe.Add(d, uint32(l1+h))))
	u = (B ^ -128) & 255
	if 63 < uint32(u) {
		a = h
		b = c
		goto a
	}
	a = h + 1
	b = t<<6 | u
a:
	C = Fn26551(m, l0, b)
	d = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C != 0 {
		goto f
	}
	v = 0 - a
g:
	return v
c:
	w = Fn26551(m, l0, g)
	d = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto h
	}
	k = -1
i:
	return k
b:
	return 0
h:
	k = 1
	goto i
d:
	if uint32(f) <= 4294967279 {
		goto j
	}
	if 4294967284 < uint32(f) {
		a = e
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+1)))
	z = int32(*(*int8)(unsafe.Add(d, uint32(int32(uint32(o)>>4))+uint32(_consts[142]))))
	p = g - 240
	if int32(uint32(z)>>(uint(p)%32))&1 == 0 {
		a = e
		b = c
		goto a
	}
	i = 2
	if l2 == i {
		a = i
		b = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+2)))
	q = A ^ -128
	if 63 < uint32(q&255) {
		a = i
		b = c
		goto a
	}
	r = q
	s = o&63 | p<<6
	j = 3
k:
	if j == l2 {
		goto l
	}
	h = j
	t = r&255 | s<<6
	goto e
j:
	l = g & 15
	y = int32(*(*uint8)(unsafe.Add(d, uint32(l)+uint32(_consts[141]))))
	n = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+1)))
	if int32(uint32(y)>>(uint(int32(uint32(n)>>5))%32))&1 == 0 {
		a = e
		b = c
		goto a
	}
	r = n & 63
	s = l
	j = 2
	goto k
l:
	a = l2
	b = c
	goto a
f:
	v = a
	goto g
}
func Fn26872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var e, u, f, v, l, i, n, w, g, o, x, j, y, z, d, k int32
	var c, A, B, p, C, b, q, r, s, t, h int32
	e = 0
	u = m.G0
	f = u - 608
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(l6)))
	if e < v {
		h = e
		goto e
	}
	if l2 < 0 {
		goto f
	}
	l = 0
	if base.B2i32(l1 == l)&base.B2i32(l2 != l) != 0 {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	if -2 < l4 {
		goto i
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	h = e
e:
	m.G0 = f + 608
	return h
i:
	if l4 == -1 {
		goto j
	}
	g = l4
k:
	if l1 == 0 {
		goto g
	}
	if base.B2i32(uint32(l3) < uint32(l1+l2<<1))&base.B2i32(uint32(l1) <= uint32(l3)) == 0 {
		goto l
	}
m:
	if uint32(l2) < 301 {
		d = f
		goto h
	}
	o = Fn25405(m, l2<<1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if o != 0 {
		d = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = 7
	h = e
	goto e
j:
	i = 0
n:
	n = i + 2
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l3+i))))
	if w != 0 {
		i = n
		goto n
	}
	g = (n - 2) >> 1
	goto k
c:
	if l6 == 0 {
		goto d
	}
	if b < 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < q {
		goto d
	}
	if b < l2 {
		goto o
	}
	if l2 == b {
		goto p
	}
	s = 15
q:
	t = s
r:
	*(*int32)(unsafe.Add(a, uint32(l6))) = t
d:
	h = b
	goto e
h:
	k = 0
	c = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, k, k, d, l2, l3, g, k, l6)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	if l1 == d {
		b = c
		goto c
	}
	if l2 < c {
		goto a
	}
	if c <= 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < B {
		goto a
	}
	if c <= 0 {
		goto a
	}
	p = c << 1
	if p == 0 {
		goto a
	}
	base.MemoryCopy(m, l1, d, p)
a:
	if d == f {
		b = c
		goto c
	}
	Fn25407(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	b = c
	goto c
g:
	j = 0
	y = m.T0[l5].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, j, l1, l2, l3, g, j, l6)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	b = y
	goto c
l:
	if uint32(l1) < uint32(l3) {
		goto g
	}
	if uint32(l3+g<<1) <= uint32(l1) {
		goto g
	}
	goto m
b:
	return 0
o:
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l1+b<<1))) = uint16(r)
	if q == -124 {
		t = r
		goto r
	}
	goto d
p:
	s = -124
	goto q
}
func Fn26878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, F, G, H, I, r, J, K, b, L, N, O, P, s, i, j int32
	var t, Q, u, k, v, w, R, x, S, y, T, U, z, A, l, B int32
	var n, c, V, d, C, W, o, e, p, D, f, X, E, Y, Z, g int32
	var q, aa int32
	_, _ = L, Y
	h = 0
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < h {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+28))
	r = m.T0[I].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r == 0 {
		g = h
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		g = h
		goto b
	}
	b = l0 + 4
	L = Fn26653(m, b, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if s < 0 {
		goto g
	}
	i = s >> 5
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if j <= i {
		goto i
	}
j:
	if l1 != 0 {
		goto k
	}
l:
	l = 0
	B = 2147483647
	n = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	V = m.G0
	d = V - 16
	m.G0 = d
	if c < l {
		goto c
	}
	if c != 0 {
		goto m
	}
	C = 1
n:
	if C == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if o < 0 {
		goto o
	}
	e = o >> 5
p:
	if l < e {
		goto q
	}
	p = e
r:
	D = e - p
	if B < D {
		goto s
	}
	f = D
t:
	if f <= c {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Y = Fn26907(m, n, c, f, d+12)
	a = m.M
c:
	m.G0 = d + 16
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	g = Z
b:
	q = g
d:
	aa = m.G0
	m.G0 = aa + 32
	return q
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
f:
	q = 0
	goto d
g:
	i = P
	goto h
i:
	t = i + 1
	Q = base.I32_div_s(j, int32(2))
	u = Q + j
	if u < t {
		goto w
	}
	k = u
x:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	w = l0 + 68
	if v != w {
		goto y
	}
z:
	x = Fn25405(m, k)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = x
	if x == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = k
	y = 0
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y < T {
		g = y
		goto b
	}
	goto j
w:
	k = t
	goto x
y:
	Fn25407(m, v)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	q = 0
	goto d
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if z < 0 {
		goto B
	}
	A = z >> 5
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	goto l
B:
	A = U
	goto C
m:
	C = n
	goto n
o:
	e = W
	goto p
q:
	p = l
	goto r
s:
	f = B
	goto t
u:
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o&2 != 0 {
		goto D
	}
	E = X
E:
	Fn26399(m, p<<1+E, n, f)
	a = m.M
	goto v
D:
	E = l0 + 10
	goto E
}
func Fn27042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, d, p, q, r, s, e, f, t, g, u, h, b, i, v, j int32
	var c, k, w, l, x, n, y, z, A int32
	_, _ = p, u
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+707)))
	if o != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if d != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+716))
	if f == 0 {
		goto b
	}
	Fn17028(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+716)) = 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if g != -1 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = -1
	if l1 != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+660)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if h != 0 {
		goto i
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+320)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if j != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+508))
	if l != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+512)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+504)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	if n != 0 {
		goto o
	}
p:
	return
c:
	p = Fn13497(m, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	Fn13466(m, r)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = 0
		*(*uint16)(unsafe.Add(a, uint32(l0)+707)) = uint16(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+712)) = e
		goto d
	}
a:
	return
e:
	u = Fn12021(m, g)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+648)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+640)) = 0
	goto h
i:
	b = h
q:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn27978(m, v)
	a = m.M
	Fn27978(m, b)
	a = m.M
	if i != 0 {
		b = i
		goto q
	}
	goto j
k:
	c = j
r:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn27978(m, w)
	a = m.M
	Fn27978(m, c)
	a = m.M
	if k != 0 {
		c = k
		goto r
	}
	goto l
m:
	m.T0[l].(func(*base.Module, int32))(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = 0
	goto n
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.T0[z].(func(*base.Module, int32))(m, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = 0
	goto p
}
func Fn27814(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var s, j, e, k, b, l, n, c, f, h, o, t, p, q, r, i int32
	var g, u, v, w, a int32
	if l0 == 14 {
		goto e
	}
	e = l0 >> 16
	k = 65535
	b = l0 & k
	if b != k {
		goto c
	}
	if 5 < e {
		goto c
	}
	l = *(*int32)(unsafe.Add(d, uint32(l1+e<<2)))
	if l != 0 {
		goto f
	}
	n = 9128942
g:
	return n
e:
	s = *(*int32)(unsafe.Add(d, uint32(l1)))
	if s != 0 {
		goto h
	}
	j = 9088660
i:
	return j
h:
	j = 9164328
	goto i
c:
	c = 9355702
	switch e - 1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
		a = c
	case 3:
		goto l
	case 4:
		goto m
	}
a:
	return a
f:
	n = l + 8
	goto g
d:
	u = int32(*(*uint8)(unsafe.Add(d, uint32(g))))
	if u == 0 {
		a = g
		goto a
	}
	v = *(*int32)(unsafe.Add(d, uint32(l1+e<<2)))
	w = Fn27816(m, g, v)
	d = m.M
	a = w
	goto a
b:
	if b != 0 {
		goto n
	}
	i = f
o:
	if e == 1 {
		a = i
		goto a
	}
	g = i
	goto d
m:
	if 3 < uint32(b) {
		a = c
		goto a
	}
	f = 24599504
	goto b
l:
	if b == 0 {
		g = c
		goto d
	}
	a = c
	goto a
k:
	if 49 < uint32(b) {
		a = c
		goto a
	}
	f = 24599184
	goto b
j:
	if 1 < uint32(b) {
		a = c
		goto a
	}
	f = 24599172
	goto b
n:
	h = f
	o = b
p:
	t = Fn27955(m, h)
	d = m.M
	p = 1
	q = t + h + p
	r = o - p
	if r != 0 {
		h = q
		o = r
		goto p
	}
	i = q
	goto o
}
func Fn27873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, n, e, i, f, j, o, p, c, g, u, q, k, l, v int32
	var h, r, w, s, x, d int32
	t = m.G0
	b = t - 16
	m.G0 = b
	n = l2 & 8
	if l2&1 != 0 {
		goto f
	}
	if n == 0 {
		goto c
	}
	h = 0
g:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+h))))
	if r != 47 {
		goto h
	}
	w = Fn27875(m, l0, -1, l1, h, l2)
	a = m.M
	if w != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 16
	return d
f:
	e = l0
	i = l1
i:
	f = 0
j:
	j = i + f
	o = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if o != 0 {
		goto k
	}
	p = 0
l:
	if p != 0 {
		goto m
	}
	c = e
n:
	g = Fn27874(m, c, -1, b+12, l2)
	a = m.M
	if g == 0 {
		goto d
	}
	if g == 47 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = c + u
	goto n
k:
	p = base.B2i32(o != 47)
	goto l
m:
	f = f + 1
	goto j
o:
	q = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if g == q {
		goto e
	}
	k = 0
	if base.B2i32(n == k)|base.B2i32(q == k) == k {
		goto e
	}
	d = 1
	goto a
d:
	goto o
e:
	l = Fn27875(m, e, c-e, i, f, l2)
	a = m.M
	if g == 0 {
		d = l
		goto a
	}
	if l != 0 {
		d = l
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = c + v
	i = j + 1
	goto i
c:
	s = -1
	x = Fn27875(m, l0, s, l1, s, l2)
	a = m.M
	d = x
	goto a
b:
	h = h + 1
	goto g
h:
	if r == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn27881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, d, g, o, C, D, i, j, p, q, c, e, k, r, s int32
	var E, F, f, G, t, h, u, v, H, w, x, I, y, J, z, A int32
	var l, K, n int32
	_ = D
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = g - d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	D = base.B2i32(d == g)
	if d == g {
		goto b
	}
	i = b
c:
	if d == g {
		goto d
	}
	j = 2
e:
	p = Fn12019(m, C, i, j)
	a = m.M
	q = l2 + o
	if p != q {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l + K
	n = l2
a:
	m.G0 = b + 16
	return n
b:
	i = b | 8
	goto c
d:
	j = 1
	goto e
f:
	c = p
	e = i
	k = j
	r = q
h:
	if c < 0 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G = base.B2i32(uint32(f) < uint32(c))
	if uint32(f) < uint32(c) {
		goto j
	}
	t = 0
k:
	h = e + t
	if uint32(f) < uint32(c) {
		goto l
	}
	u = 0
m:
	v = c - u
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = v + H
	if uint32(f) < uint32(c) {
		goto n
	}
	w = 4
o:
	x = e + w
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = I - v
	y = r - c
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = k - G
	A = Fn12019(m, J, h, z)
	a = m.M
	if y != A {
		c = A
		e = h
		k = z
		r = y
		goto h
	}
	goto g
i:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E | 32
	if k == 2 {
		n = s
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = l2 - F
	goto a
j:
	t = 8
	goto k
l:
	u = f
	goto m
n:
	w = 12
	goto o
}
func Fn27911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, V, W, X, Y, Z, aa, u, b, v, y, z, l, A, B, f int32
	var C, w, D, d, ab, g, E, ac, ad, ae, af, F, ag, ah, ai, n int32
	var G, o, H, c, I, J, K, x, aj, L, ak, N, p, al, am, an int32
	var O, ao, i, ap, P, q, aq, Q, ar, as, r, s, t, e, at, j int32
	var R, k, S, T, au, U, av int32
	_ = ah
	h = 0
	V = m.G0
	m.G0 = V - 32
	W = m.G0
	if W < h {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if X < 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	Z = 25709512
	aa = *(*int32)(unsafe.Add(a, _consts[143]))
	if aa != Z {
		goto g
	}
h:
	u = *(*int32)(unsafe.Add(a, _consts[144]))
	if Y&-1073741825 == u {
		o = 0
		goto b
	}
	b = l3 + 68
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != 0 {
		goto i
	}
	y = u
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = 1
	if v == 0 {
		o = z
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	A = u | 1073741824
	if l != 0 {
		goto k
	}
	B = A
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if l == 0 {
		o = z
		goto b
	}
	f = l
m:
	if f&1073741824 == 0 {
		goto n
	}
	d = f
o:
	ab = m.G0
	g = ab - 16
	m.G0 = g
	E = -100
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)))
	if ad != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	if ae != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if af != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	F = E + 4
	if F != 0 {
		E = F
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if ag != d {
		goto a
	}
q:
	ah = Fn27966(m, b, d, 0)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if ai == d {
		goto q
	}
a:
	m.G0 = g + 16
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto s
	}
	G = A
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if n != 0 {
		f = n
		goto m
	}
	o = 1
b:
	H = base.B2i32(o == 0)
u:
	c = l1 * l2
	I = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if I != 0 {
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	*(*int32)(unsafe.Add(a, uint32(l3)+64)) = J - 1 | J
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	if K&8 != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = x
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = x + aj
	L = 0
x:
	if L != 0 {
		j = h
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	N = ak
y:
	p = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(N-p) < uint32(c) {
		goto z
	}
	if c == 0 {
		r = l0
		s = h
		t = p
		e = c
		goto d
	}
	O = 0
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	if ao < O {
		r = l0
		s = h
		t = p
		e = c
		goto d
	}
	i = O
A:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(i+(l0+c)-1))))
	if ap == 10 {
		goto B
	}
	P = i - 1
	if c+P != 0 {
		i = P
		goto A
	}
	r = l0
	s = h
	t = p
	e = c
d:
	if e != 0 {
		goto C
	}
D:
	at = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = at + e
	j = e + s
c:
	if H == 0 {
		goto E
	}
F:
	if c == j {
		goto G
	}
	au = base.I32_div_u_s(j, l1)
	U = au
H:
	av = m.G0
	m.G0 = av + 32
	return U
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = 1
	goto u
g:
	Fn27768(m)
	a = m.M
	goto h
i:
	y = v
	goto j
k:
	B = l
	goto l
n:
	C = f | 1073741824
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == w {
		goto I
	}
	D = w
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if f != w {
		goto r
	}
	d = C
	goto o
I:
	D = C
	goto J
s:
	G = n
	goto t
v:
	N = I
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(l3))) = K | 32
	L = -1
	goto x
z:
	al = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, c)
	a = m.M
	an = m.ExcPending
	if an == 0 {
		j = am
		goto c
	}
K:
	return 0
B:
	q = i + c
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	Q = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, q)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto K
	}
	if uint32(Q) < uint32(q) {
		j = Q
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	r = l0 + q
	s = q
	t = as
	e = 0 - i
	goto d
C:
	base.MemoryCopy(m, t, r, e)
	goto D
E:
	R = l3 + 68
L:
	k = *(*int32)(unsafe.Add(a, uint32(R)))
	if k != k {
		goto M
	}
	S = 0
N:
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	if k != k {
		goto L
	}
	goto F
M:
	S = k
	goto N
G:
	if l1 != 0 {
		goto O
	}
	T = 0
P:
	U = T
	goto H
O:
	T = l2
	goto P
}
