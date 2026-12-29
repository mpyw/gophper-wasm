//go:build !arm64 && !amd64

package p160

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p159"
	"math"
	"unsafe"
)

func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y int32
	var z, A, B, C, D, E, F, G, H, c, d int64
	var e float64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	if f == 0 {
		goto d
	}
	b = l0 - 16
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch i - 1 {
	case 0:
		goto e
	default:
	case 3:
		goto f
	case 5:
		goto g
	}
b:
	v = Fn11558(m, l0, l1, l2, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	return v
d:
	g = Fn11558(m, l0, l1, l2, l3, l4)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		return g
	}
h:
	return 0
i:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 2
	return l4
c:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(d)
	return l4
a:
	if c == -9999999 {
		goto i
	}
	d = c
	goto c
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int64)(unsafe.Add(a, uint32(y)))
	c = H
	goto a
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	G = *(*int64)(unsafe.Add(a, uint32(x)+48))
	e = base.F64_div(base.F64_convert_i64_s(G), float64(1e+06))
	if base.F64_eq(e, float64(-1)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 5
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	return l4
f:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if t != 1937334628 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	F = *(*int64)(unsafe.Add(a, uint32(u)+72))
	c = F
	goto a
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1+20))))
	if q^1702260329|(r^29810) != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	E = int64(*(*int32)(unsafe.Add(a, uint32(s)+68)))
	c = E
	goto a
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	switch j - 100 {
	case 0:
		goto m
	default:
		goto b
	case 2:
		goto k
	case 4:
		goto n
	case 5:
		goto o
	case 9:
		goto p
	case 15:
	case 21:
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int64)(unsafe.Add(a, uint32(p)+40))
	c = D
	goto a
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int64)(unsafe.Add(a, uint32(o)+32))
	c = C
	goto a
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int64)(unsafe.Add(a, uint32(n)+24))
	c = B
	goto a
m:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int64)(unsafe.Add(a, uint32(l)+16))
	c = A
	goto a
p:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	c = z
	goto a
l:
	d = -1
	goto c
}
func Fn145(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, s, O, x, t, P, Q, y, z, R, u, g, h, c, A, B int32
	var b, S, j, T, C, U, v, w, D, E, F, k, G, l, H, V int32
	var I, J, K, L, W, n, o, p, q, r, X, d, e, f, Y, Z int32
	var aa, ab, N, ac, ad, ae int32
	_ = Z
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(s) {
		goto g
	}
	if s == 0 {
		goto h
	}
	t = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 6 {
		goto i
	}
	y = 1
	z = Fn9547(m, t, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if z != 0 {
		u = z
		goto e
	}
	n = 0
	o = 4
	p = t
	q = y
	r = 9
c:
	Fn9530(m, r, q, n, o, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
f:
	return
a:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = Fn9574(m, l1, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 0
	ac = Fn143(m, ab-8, e, f, N, d, N)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto f
	}
	Fn11805(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
g:
	Fn9529(m, 0, 2)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		x = 0
		n = x
		o = x
		p = i
		q = i
		r = 1
		goto c
	}
b:
	return
h:
	d = 0
	e = i
	f = i
	goto a
e:
	g = u + 16
	h = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s != 2 {
		goto j
	}
	c = l0 - -64
	A = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 8 {
		goto k
	}
	I = B
l:
	if I&255 == 1 {
		d = A
		e = g
		f = h
		goto a
	}
	J = 0
	K = 2
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if L == J {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = W + 16
	o = A
	p = c
	q = K
	r = 4
	goto c
i:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Q
	goto e
j:
	d = 0
	e = g
	f = h
	goto a
k:
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if b == j {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if T&1 != 0 {
		goto p
	}
	F = j
q:
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(k == b)
	if k == b {
		l = G
		goto d
	}
	if k != 0 {
		F = k
		goto q
	}
	l = G
d:
	H = l
r:
	if H != 0 {
		goto s
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	I = V
	goto l
n:
	d = c
	e = g
	f = h
	goto a
o:
	d = c
	e = g
	f = h
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if C == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+288))
	v = U
	w = C - 1
u:
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	E = base.B2i32(D == b)
	if D == b {
		l = E
		goto d
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto u
	}
	l = E
	goto d
t:
	H = 0
	goto r
s:
	d = c
	e = g
	f = h
	goto a
m:
	n = J
	o = 19
	p = c
	q = K
	r = 9
	goto c
}
func Fn146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, s, O, x, t, P, Q, y, z, R, u, g, h, c, A, B int32
	var b, S, j, T, C, U, v, w, D, E, F, k, G, l, H, V int32
	var I, J, K, L, W, n, o, p, q, r, X, d, e, f, Y, Z int32
	var aa, ab, N, ac, ad, ae int32
	_ = Z
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 3 <= uint32(s) {
		goto g
	}
	if s == 0 {
		goto h
	}
	t = l0 + 48
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if P == 6 {
		goto i
	}
	y = 1
	z = Fn9547(m, t, y)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	if z != 0 {
		u = z
		goto e
	}
	n = 0
	o = 4
	p = t
	q = y
	r = 9
c:
	Fn9530(m, r, q, n, o, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
f:
	return
a:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = Fn9574(m, l1, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 0
	ac = Fn143(m, ab-8, e, f, N, d, N)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto f
	}
	Fn11805(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
g:
	Fn9529(m, 0, 2)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		x = 0
		n = x
		o = x
		p = i
		q = i
		r = 1
		goto c
	}
b:
	return
h:
	d = 0
	e = i
	f = i
	goto a
e:
	g = u + 16
	h = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if s != 2 {
		goto j
	}
	c = l0 - -64
	A = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if B == 8 {
		goto k
	}
	I = B
l:
	if I&255 == 1 {
		d = A
		e = g
		f = h
		goto a
	}
	J = 0
	K = 2
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	if L == J {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = W + 16
	o = A
	p = c
	q = K
	r = 4
	goto c
i:
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Q
	goto e
j:
	d = 0
	e = g
	f = h
	goto a
k:
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == 0 {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if b == j {
		goto o
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if T&1 != 0 {
		goto p
	}
	F = j
q:
	k = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = base.B2i32(k == b)
	if k == b {
		l = G
		goto d
	}
	if k != 0 {
		F = k
		goto q
	}
	l = G
d:
	H = l
r:
	if H != 0 {
		goto s
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	I = V
	goto l
n:
	d = c
	e = g
	f = h
	goto a
o:
	d = c
	e = g
	f = h
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if C == 0 {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+288))
	v = U
	w = C - 1
u:
	D = *(*int32)(unsafe.Add(a, uint32(v)))
	E = base.B2i32(D == b)
	if D == b {
		l = E
		goto d
	}
	if w != 0 {
		v = v + 4
		w = w - 1
		goto u
	}
	l = E
	goto d
t:
	H = 0
	goto r
s:
	d = c
	e = g
	f = h
	goto a
m:
	n = J
	o = 19
	p = c
	q = K
	r = 9
	goto c
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	a := m.M
	var f, n, d, o, p, q, b, g, t, h, u, i, v, j, w, k int32
	var x, r, c, e, s, l, y, z, A int32
	var B int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32((n-58)&255) <= 245 {
		goto c
	}
	b = f
d:
	g = b + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if 9 < uint32((t-48)&255) {
		c = g
		goto a
	}
	if uint32(l1) < 2 {
		c = g
		goto a
	}
	h = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if 9 < uint32((u-48)&255) {
		c = h
		goto a
	}
	if uint32(l1) < 3 {
		c = h
		goto a
	}
	i = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if 9 < uint32((v-48)&255) {
		c = i
		goto a
	}
	if uint32(l1) < 4 {
		c = i
		goto a
	}
	j = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if 9 < uint32((w-48)&255) {
		c = j
		goto a
	}
	if uint32(l1) < 5 {
		c = j
		goto a
	}
	k = b + 5
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if 9 < uint32((x-48)&255) {
		c = k
		goto a
	}
	if uint32(l1) < 6 {
		c = k
		goto a
	}
	r = b + 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	c = r
a:
	e = c - b
	if l2 != 0 {
		goto e
	}
f:
	s = 1
	l = Fn9498(m, s, e+s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e != 0 {
		goto g
	}
h:
	B = Fn28005(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn9443(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	return B
c:
	d = f + 1
	o = n
i:
	if o&255 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	q = d + 1
	if uint32((p-58)&255) < 246 {
		d = q
		o = p
		goto i
	}
	b = q - 1
	goto d
j:
	return -9999999
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	goto f
b:
	return 0
g:
	base.MemoryCopy(m, l, b, e)
	goto h
}
func Fn408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, e, j, s, t, u, v, w, d, x, y, k, z, A, l int32
	var b, f, B, C, D, i, E, F, h, G, n, o, p, q, H, I int32
	var J, c int32
	g = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	j = Fn12771(m, 181, e+8, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j == 0 {
		c = g
		goto a
	}
	t = Fn12772(m, j, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = Fn12786(m, j)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if v|t < 0 {
		goto d
	}
	if d != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	c = J
a:
	m.G0 = e + 16
	return c
b:
	return 0
d:
	if d == 0 {
		c = g
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if x&64 != 0 {
		c = g
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		c = g
		goto a
	}
	Fn9443(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = g
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(d+A)+16)) = uint8(l)
	b = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b == l {
		c = g
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(B) <= uint32(f) {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if C&64 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != 1 {
		goto c
	}
	i = Fn9495(m, b, 1, f, 24)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = f
	F = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F & -513
	c = i
	goto a
f:
	c = b
	goto a
c:
	h = Fn9490(m, f&-8+24)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 94489280513
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f) < uint32(n) {
		goto g
	}
	o = n
h:
	p = o + 1
	if p != 0 {
		goto i
	}
j:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if H&64 != 0 {
		c = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = I - 1
	c = h
	goto a
g:
	o = f
	goto h
i:
	q = 16
	base.MemoryCopy(m, h+q, b+q, p)
	goto j
}
func Fn512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, e, q, c, r, s, t, u, v, w, h, x int32
	var y, z, A, d, B, i, j, f, C, D, E, k, g, F, G, H int32
	_ = z
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	o = Fn9565(m, n, 8389290, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e <= 0 {
		goto e
	}
	c = Fn9490(m, e&2147483640+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	s = Fn16362(m, c+16, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 0 < s {
		d = c
		goto c
	}
	Fn446(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if v&64 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto d
	}
	Fn9443(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = Fn9987(m, y, 8873853, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = 0
c:
	if d != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if F != 0 {
		goto g
	}
	Fn11806(m, g+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 2
b:
	m.G0 = b + 16
	return
a:
	return
e:
	Fn9538(m, 1, 9213396, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = 0
	goto c
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(d+B+16))) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == i {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if C != 0 {
		goto h
	}
	Fn11806(m, f+8)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 3
	goto b
h:
	Fn9639(m, f, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	Fn9639(m, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, t, e, i, u, v, l, j, w, x, y, z, A, B, f int32
	var C, D, c, E, n, b, F, G, H, o, p, I, J, g, q, K int32
	var L, r, N, h, O, P, Q, k int32
	_ = P
	d = 0
	if l0 != 0 {
		goto g
	}
	t = m.G0
	e = t - 4096
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(i) < 8 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l1+19)))
	if u^1701603686|(v^791624293) != 0 {
		goto b
	}
	l = 1
	j = 0
	w = Fn447(m, l1+16, i, e, l, l, j, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		k = d
		goto c
	}
	y = Fn14348(m, e, 8623239)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
h:
	if f == 0 {
		goto i
	}
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	b = Fn14198(m, 23567340)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if b != 0 {
		goto j
	}
k:
	g = 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	if g == 0 {
		h = d
		goto e
	}
	q = 0
	K = Fn16206(m, 10255, 9021199, f, c+12, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != 0 {
		goto l
	}
	Fn17088(m, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = d
e:
	m.G0 = c + 16
	if h == 0 {
		goto m
	}
f:
	P = Fn14297(m, f)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = h
c:
	m.G0 = e + 4096
	return k
g:
	s = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	return s
b:
	A = Fn14356(m, l1+16, i)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = A
		goto h
	}
a:
	return 0
i:
	Fn446(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = d
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15908(m, G, 8979925, 146)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	if n == o {
		g = b
		goto d
	}
	p = Fn15919(m, n, 8979925, 149)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	if p != 0 {
		g = b
		goto d
	}
	Fn14193(m, b, 23567340)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
l:
	h = r
	goto e
m:
	Fn446(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, k, l, y, n, o, z, A, c, B, C, D, E, p, q int32
	var r, s, F, d, G, t, u, H, I, e, f, g, h, J, K, i int32
	var L, v, j, N, O, w int32
	x = m.G0
	b = x - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1024
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto g
	}
	o = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if z == 9 {
		goto h
	}
i:
	p = 1
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	if q != 0 {
		goto j
	}
	r = 9
k:
	if q != 0 {
		goto l
	}
	s = 14
m:
	e = p
	f = r
	g = o
	h = s
c:
	Fn9530(m, f, e, 0, h, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	j = Fn9241(m, F, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if j == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if O&64 != 0 {
		goto o
	}
	w = 262
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	goto b
e:
	if 0 <= i {
		v = i
		goto d
	}
	Fn9538(m, 2, 9212670, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = K
	goto e
g:
	l = 1
	Fn9529(m, l, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		n = 0
		e = n
		f = l
		g = 0
		h = n
		goto c
	}
a:
	return
f:
	F = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == 1 {
		goto r
	}
	d = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto s
	}
	u = 2
	H = Fn9553(m, d, b+12, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H != 0 {
		goto q
	}
	e = u
	f = 9
	g = d
	h = 0
	goto c
h:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == B {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == D {
		goto f
	}
	Fn9537(m, 1, 8869335, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	r = p
	goto k
l:
	s = 0
	goto m
r:
	v = 1024
	goto d
s:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	i = t
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
o:
	w = 6
	goto p
}
func Fn940(m *base.Module, l0 int32, l1 int32) int32 {
	var e, f, a, g, h, i, j, k, l, n, o, p, q, r, s, b int32
	var t, u, v, w, c, x, y, z, A, B, C, D, E, F, G, H int32
	var I, d, J, K, L, M, N, O, P, Q, R, S, T, U int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e, g, i, k, n, p, r, t, v, x, z, B, D, F, H, J
	_, _, _, _, _ = L, N, P, R, T
	e = Fn9955(m, 9076421, 13, 0, 1, l1)
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	a = 1
	g = Fn9955(m, 9076548, 10, a, a, l1)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	i = Fn9955(m, 9092320, 10, 2, 1, l1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn9955(m, 9094462, 10, 3, 1, l1)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn9955(m, 9045483, 12, 4, 1, l1)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn9955(m, 9067969, 13, 0, 1, l1)
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn9955(m, 9022030, 13, 2, 1, l1)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 1
	t = Fn9955(m, 9095621, 12, b, b, l1)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn9955(m, 9022066, 25, 0, 1, l1)
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 1
	x = Fn9955(m, 9095731, 24, c, c, l1)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9955(m, 9022092, 22, 2, 1, l1)
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn9955(m, 9095756, 21, 3, 1, l1)
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn9955(m, 9092331, 16, 4, 1, l1)
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn9955(m, 9094473, 16, 5, 1, l1)
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn9955(m, 9026939, 18, 0, 1, l1)
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = 1
	J = Fn9955(m, 9076272, 16, d, d, l1)
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn9955(m, 9076393, 27, 2, 1, l1)
	M = m.ExcPending
	if M != 0 {
		goto a
	}
	N = Fn9955(m, 9076523, 24, 3, 1, l1)
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = Fn9955(m, 9092524, 28, 2, 1, l1)
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = Fn9955(m, 9078148, 21, 4, 1, l1)
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9955(m, 9078092, 25, 8, 1, l1)
	U = m.ExcPending
	if U == 0 {
		return 0
	}
a:
	return 0
}
func Fn1005(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, v, d, h, i, w, j, g, k, l, n, x, o, p, q, r int32
	var y, z, b, s, A, t, B, C, D, E, e, c, F, G, H, I int32
	var J, u, K, L, N, O, P, Q, R, S int32
	_, _ = D, N
	f = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(h) {
		goto e
	}
	if h == 0 {
		b = f
		goto b
	}
	g = l0 + 48
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if k == 6 {
		goto f
	}
	l = 1
	if k == l {
		b = f
		goto b
	}
	n = Fn9547(m, g, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if n != 0 {
		b = n
		goto b
	}
	o = g
	p = 9
	q = l
	r = 5
g:
	Fn9530(m, p, q, 0, r, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
b:
	s = Fn21536(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = Fn9574(m, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = e - 504
	Fn998(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e-496)))
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	H = *(*int32)(unsafe.Add(a, uint32(e-488)))
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = 3
	I = *(*int32)(unsafe.Add(a, uint32(e-492)))
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = 7
	Fn1006(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	if u == 0 {
		goto d
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if K == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = -1025
	N = Fn21927(m, L, 181, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = Fn1007(m, c, 10002, b+16, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto c
	}
	Fn11805(m, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	b = z
	goto b
e:
	i = 1
	Fn9529(m, 0, i)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		j = 0
		o = j
		p = i
		q = f
		r = j
		goto g
	}
a:
	return
h:
	t = 0
	Fn8929(m, t, 2, 8835746, t)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, q, B, e, C, j, b, D, E, f, F, r, G, k, l, s int32
	var t, u, g, v, h, w, H, n, I, J, K, o, L, N, x, O int32
	var P, p, y, i, Q, c, d, R, z, S, T int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if A != 2 {
		goto e
	}
	j = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[10]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, J+16, 0, j)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
e:
	q = 2
	Fn9529(m, q, q)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	e = 0
	Fn9530(m, 1, e, e, e, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return
	}
a:
	return
b:
	o = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto i
	}
	x = Fn9547(m, o, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if x != 0 {
		p = x
		goto d
	}
	Fn9530(m, 9, 2, 0, 4, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
f:
	if b == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	f = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if f == b {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if F&1 != 0 {
		goto j
	}
	u = f
k:
	g = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(g == b)
	if g == b {
		h = v
		goto c
	}
	if g != 0 {
		u = g
		goto k
	}
	h = v
c:
	w = h
l:
	if w != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	n = H
	goto g
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if r == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = G
	l = r - 1
n:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = base.B2i32(s == b)
	if s == b {
		h = t
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto n
	}
	h = t
	goto c
m:
	w = 0
	goto l
h:
	Fn9530(m, 9, 1, 0, 18, j)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return
d:
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if y < 0 {
		goto o
	}
	i = Fn21542(m, p+16, y)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if i != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
i:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
p:
	c = Fn28022(m, i)
	a = m.M
	d = Fn9490(m, c&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = d + 16
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(c+z))) = uint8(S)
	Fn21468(m, i)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
q:
	base.MemoryCopy(m, z, i, c)
	goto r
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, x, b, y, k, z, A, e, l, n, B, C, D, E, f, o int32
	var p, g, F, h, q, r, s, t, G, H, c, u, v, d, i, I int32
	var J, K, w, L, N, O int32
	j = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 44
	if l2 != 0 {
		goto e
	}
	k = 8496109
f:
	z = Fn9565(m, y, k, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = e - 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if f == 0 {
		goto h
	}
	o = 1
	p = 0
	g = Fn12324(m, f, -1, p)
	a = m.M
	if g == p {
		h = o
		goto d
	}
	if f == g {
		h = o
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = base.B2i32(F&255 != 0)
d:
	q = h
i:
	if q != 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if l2 == 0 {
		goto c
	}
	if c == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if uint32(u) < 2 {
		goto c
	}
	v = u + c
	d = c
k:
	if uint32(v-2) < uint32(d) {
		goto c
	}
	i = Fn28008(m, d, 63, v-1-d)
	a = m.M
	if i == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if I != 62 {
		d = i + 1
		goto k
	}
	Fn1205(m, 5, 8651786, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
e:
	k = 8514543
	goto f
a:
	return
g:
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	Fn11878(m, 0, 9036108, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
h:
	q = -1
	goto i
j:
	r = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if r != 0 {
		goto l
	}
m:
	t = 9909848
n:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	Fn1206(m, 5, G)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s != 0 {
		t = s
		goto n
	}
	goto m
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = Fn12495(m, E, K, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if w == 0 {
		goto o
	}
	Fn1511(m, w, l1, l)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
o:
	Fn1206(m, 11, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, Q, at, c, au, av, aw, R, f, g, S, y, z, T, ax, U int32
	var o, V, A, B, W, ay, X, p, Y, q, az, Z, i, C, r, j int32
	var D, aa, aA, aB, ab, aC, k, ac, E, ad, F, G, ae, aD, af, s int32
	var ag, e, aE, H, t, l, I, ah, aF, aG, ai, aH, n, aj, h, ak int32
	var J, K, al, aI, am, u, an, L, N, ao, aJ, ap, v, aq, d, aK int32
	var aL, O, aM, aN, aO, ar, w, aP, as, P, aQ, aR, aS, aT, aU, aV int32
	var x int32
	_, _, _ = aK, aR, aT
	b = 0
	if l0 == b {
		c = b
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q == 0 {
		c = b
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = at
n:
	if c == 0 {
		goto q
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if av == 1 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(aw-16)))
	if R == 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = 8411944
	if g == S {
		goto r
	}
	if g == 0 {
		goto s
	}
	y = g
	z = S
t:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if T != ax {
		goto u
	}
	U = 1
	if T != 0 {
		y = y + U
		z = z + U
		goto t
	}
	o = 1
h:
	if o == 0 {
		goto v
	}
w:
	if c == 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Y == 0 {
		goto o
	}
	q = Y
x:
	az = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if az == 1 {
		goto y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if Z != 0 {
		q = Z
		goto x
	}
o:
	i = 0
z:
	if i == 0 {
		d = b
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	r = 0
	j = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if j == r {
		k = r
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if C == D {
		goto A
	}
	if D&1 != 0 {
		goto B
	}
	aa = D
C:
	if aa != 0 {
		k = r
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = Fn12692(m, aA, C)
	a = m.M
	if aB == 0 {
		k = r
		goto c
	}
	ab = 1
	aC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if aC != 0 {
		k = ab
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	k = ab
c:
	ac = k
D:
	if ac == 0 {
		d = b
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = 8709582
	if E == ad {
		goto E
	}
	if E == 0 {
		goto F
	}
	F = E
	G = ad
G:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if ae != aD {
		goto H
	}
	af = 1
	if ae != 0 {
		F = F + af
		G = G + af
		goto G
	}
	s = 1
i:
	if s == 0 {
		d = b
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 0 {
		d = b
		goto b
	}
	e = ag
I:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aE != 1 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	t = 0
	l = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if l == t {
		n = t
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if H == I {
		goto J
	}
	if I&1 != 0 {
		goto K
	}
	ah = I
L:
	if ah != 0 {
		n = t
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = Fn12692(m, aF, H)
	a = m.M
	if aG == 0 {
		n = t
		goto d
	}
	ai = 1
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if aH != 0 {
		n = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	n = ai
d:
	aj = n
M:
	if aj == 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = 8411944
	if h == ak {
		goto N
	}
	if h == 0 {
		goto O
	}
	J = h
	K = ak
P:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if al != aI {
		goto Q
	}
	am = 1
	if al != 0 {
		J = J + am
		K = K + am
		goto P
	}
	u = 1
k:
	if u != 0 {
		goto R
	}
	an = 8481218
	if h == an {
		goto S
	}
	if h == 0 {
		goto T
	}
	L = h
	N = an
U:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if ao != aJ {
		goto V
	}
	ap = 1
	if ao != 0 {
		L = L + ap
		N = N + ap
		goto U
	}
	v = 1
l:
	if v == 0 {
		goto j
	}
	d = e
b:
	if d == f {
		x = b
		goto e
	}
	if d != 0 {
		goto W
	}
	if c == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar == 0 {
		goto p
	}
	w = ar
X:
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aP == 1 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if as != 0 {
		w = as
		goto X
	}
p:
	P = 0
Z:
	if P == 0 {
		goto aa
	}
	aR = Fn1152(m, f, l0, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn12514(m, P, f)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	return 0
e:
	return x
f:
	x = -1
	goto e
q:
	Fn1206(m, 11, 1)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto f
	}
a:
	return 0
g:
	Fn1205(m, 3, 8767593, 1)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto f
r:
	o = 1
	goto h
s:
	o = 0
	goto h
u:
	o = 0
	goto h
v:
	V = 8481218
	if g == V {
		goto ab
	}
	if g == 0 {
		goto ac
	}
	A = g
	B = V
ad:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if W != ay {
		goto ae
	}
	X = 1
	if W != 0 {
		A = A + X
		B = B + X
		goto ad
	}
	p = 1
m:
	if p == 0 {
		goto g
	}
	goto w
ab:
	p = 1
	goto m
ac:
	p = 0
	goto m
ae:
	p = 0
	goto m
y:
	i = q
	goto z
A:
	ac = 1
	goto D
B:
	aa = 0
	goto C
E:
	s = 1
	goto i
F:
	s = 0
	goto i
H:
	s = 0
	goto i
af:
	d = 0
	goto b
j:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aq != 0 {
		e = aq
		goto I
	}
	goto af
J:
	aj = 1
	goto M
K:
	ah = 0
	goto L
N:
	u = 1
	goto k
O:
	u = 0
	goto k
Q:
	u = 0
	goto k
R:
	d = e
	goto b
S:
	v = 1
	goto l
T:
	v = 0
	goto l
V:
	v = 0
	goto l
W:
	aK = Fn1152(m, f, l0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = Fn12517(m, d, f)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	if O == 0 {
		x = b
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	if aN != 0 {
		x = b
		goto e
	}
	Fn401(m, O)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	return 0
Y:
	P = w
	goto Z
aa:
	Fn1205(m, 3, 8468686, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1405(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, E, o, F, d, G, e, b, H, I, f, J, p, K, j int32
	var k, q, r, s, g, t, h, u, L, l, N, O, P, n, v, w int32
	var Q, R, S, x, y, T, U, V, z, A, B, W, i, X, C, Y int32
	var Z int32
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto g
	}
	l = b
h:
	if l == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, O+16, 0, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	m.G0 = c + 32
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
		goto b
	}
a:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = n - 16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(x-16)))
	if y == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(w)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if (base.B2i32(13 < uint32(B))|int32(base.Ui32(int32(5629))>>(uint(B)%32)))&1 != 0 {
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(n-12)))
	if i == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = X + 1
	if C == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = C
e:
	Fn1495(m, i, z, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn1511(m, z, l1, v)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
g:
	if b == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if f == b {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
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
	if u != 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	l = L
	goto h
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+288))
	j = K
	k = p - 1
q:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = base.B2i32(q == b)
	if q == b {
		h = r
		goto d
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto q
	}
	h = r
	goto d
p:
	u = 0
	goto o
i:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
j:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+16))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	Fn11878(m, 0, 9036108, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
k:
	T = *(*int32)(unsafe.Add(a, uint32(x)+16))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	Fn11878(m, 0, 9036108, c+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
l:
	Fn1206(m, 3, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, c, v, w, x, k, e, y, z, d, A, f, g, B, l, n int32
	var h, C, D, E, o, F, i, G, p, q, b, H, I, J, r, j int32
	var s, t, K, L int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	w = Fn9565(m, v, 8640985, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	d = Fn396(m, k)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	f = e - z
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = 1
	if uint32(l) < uint32(B-l) {
		goto d
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(g)+24)))
	h = n & 255
	if h == 0 {
		goto e
	}
	if l2 == h {
		goto e
	}
	if l2 == 2 {
		goto h
	}
	Fn9537(m, 1, 8867522, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
a:
	return
d:
	Fn9537(m, 1, 8814439, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
e:
	E = n&65280 | l2
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(E)
	if l2 != 2 {
		goto b
	}
	if h == 2 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if o == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = Fn1571(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
	p = 0
j:
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = i
	q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if q != 0 {
		goto k
	}
b:
	Fn1511(m, d, l1, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
h:
	Fn9537(m, 1, 8867565, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
i:
	p = i + 8
	goto j
k:
	b = q
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H != 1 {
		goto g
	}
	Fn1355(m, p, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if J != 1 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r != 0 {
		b = r
		goto f
	}
g:
	j = b
l:
	s = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if s != 0 {
		b = s
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if t != 0 {
		j = t
		goto l
	}
	goto b
	goto b
}
func Fn1587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, I, h, d, v, i, l, j, J, n, o, g, w, p, x, q int32
	var y, r, z, A, B, s, K, C, t, D, E, k, L, e, N, O int32
	var P, Q, f, R, S, T, U, V, W, c int32
	var b, F, u, G float64
	H = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(H)
	d = l0
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v != 10 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	d = T + 8
	goto f
a:
	m.G0 = h + 16
	return c
h:
	c = 1
	goto a
i:
	c = 0
	goto a
j:
	Fn10095(m, d)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+8))
	c = W
	goto a
g:
	switch v - 2 {
	case 0:
		goto i
	case 1:
		goto h
	case 2:
		goto k
	case 3:
		goto l
	case 4:
		goto m
	default:
	case 7:
		goto j
	}
c:
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(O)
	c = 0
	goto a
k:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	c = S
	goto a
l:
	b = *(*float64)(unsafe.Add(a, uint32(d)))
	if 18437736874454810624 <= uint64(base.I64_reinterpret_f64(b)<<1) {
		goto n
	}
	if base.F64_lt(b, float64(-2.147483648e+09))|base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		goto o
	}
	f = base.I32_trunc_sat_f64_s(b)
e:
	if base.F64_lt(b, float64(-2.147483648e+09)) != 0 {
		c = f
		goto a
	}
	if base.F64_gt(b, float64(2.147483647e+09)) != 0 {
		c = f
		goto a
	}
	if base.F64_eq(b, base.F64_convert_i32_s(f)) != 0 {
		c = f
		goto a
	}
	Fn11652(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	c = f
	goto a
m:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	l = int32(*(*int8)(unsafe.Add(a, uint32(i)+16)))
	if 57 < l {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if l <= 47 {
		goto p
	}
q:
	n = i + 16
	o = h + 12
	g = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	p = base.B2i32(w == 45)
	x = n + p
	q = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(q == 48)&base.B2i32(2 <= uint32(j)) != 0 {
		e = g
		goto b
	}
	y = j - p
	if 10 < y {
		e = g
		goto b
	}
	if base.B2i32(y == 10)&base.B2i32(51 <= q) != 0 {
		e = g
		goto b
	}
	r = q - 48
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	if w == 45 {
		goto r
	}
	z = 1
s:
	if j != z {
		goto t
	}
	k = r
u:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if L == 45 {
		goto v
	}
	if k < 0 {
		e = g
		goto b
	}
w:
	e = 1
b:
	if e == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = N
	goto a
p:
	if l != 45 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if uint32((J-58)&255) <= 245 {
		goto c
	}
	goto q
r:
	z = 2
	goto s
t:
	A = p ^ -1 + j
	B = r
	s = x + 1
x:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	C = (K - 48) & 255
	if 9 < uint32(C) {
		e = g
		goto b
	}
	t = B*10 + C
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	D = 1
	E = A - D
	if E != 0 {
		A = E
		B = t
		s = s + D
		goto x
	}
	k = t
	goto u
v:
	if k-1 < 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0 - k
	goto w
n:
	Fn11653(m, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		f = 0
		goto e
	}
d:
	return 0
o:
	Fn11653(m, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto d
	}
	F = float64(4.294967296e+09)
	u = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), F)), b)
	if base.F64_lt(u, float64(0)) != 0 {
		goto y
	}
	G = u
z:
	f = base.I32_trunc_sat_f64_u(G)
	goto e
y:
	G = base.F64_add(base.F64_ceil(u), F)
	goto z
}
func Fn1758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, d, q, e, r, g, s, t, u, h, v, f, b, w, i, j int32
	var k, x, c, y, z, A, l, B, n, C, D, E, F, G, H, o int32
	var I, J int32
	p = m.G0
	d = p - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	q = Fn28022(m, l1)
	a = m.M
	e = Fn1720(m, l1, q, 1024)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = Fn645(m, e, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if t&64 != 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	h = u - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto c
	}
	Fn9443(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	if g == 0 {
		goto e
	}
	f = Fn28022(m, 9299655)
	a = m.M
	b = Fn9490(m, f&-8+24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	i = b + 16
	if f != 0 {
		goto f
	}
g:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(f+i))) = uint8(j)
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = Fn28022(m, k)
	a = m.M
	c = Fn659(m, g, j, k, x, b, -1, d+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if z&64 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	l = A - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	if c == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n != 0 {
		goto i
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(D+E))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	o = H - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	return J
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	goto b
f:
	base.MemoryCopy(m, i, int32(9299655), f)
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, C, c+16, n)
	goto j
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, o, g, h, D, p, i, E, q, e, c, F, r, d, j int32
	var G, s, t, u, v, k, l, w, x, y, H, z, n, I, A, f int32
	var B int32
	_, _ = G, H
	C = m.G0
	b = C - 32
	m.G0 = b
	o = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	g = Fn27877(m, 20813664)
	a = m.M
	if g == o {
		goto c
	}
	h = Fn27877(m, l3)
	a = m.M
	if h == -1 {
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))))
	if uint32(D) < 216 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, _consts[15])) = 28
	c = -1
a:
	if c == -1 {
		goto g
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, _consts[15])) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	if l2 == d {
		A = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	j = 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	G = Fn27878(m, c, b+20, b+16, b+12, b+j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == j {
		n = d
		goto e
	}
	t = 0
	u = s
	v = d
h:
	k = int32(uint32(8-u)>>2) + v
	if t&1 != 0 {
		n = k
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8
	if l != 0 {
		goto i
	}
	w = 0
j:
	if l != 0 {
		goto k
	}
	x = 0
l:
	y = 8
	H = Fn27878(m, c, w, x, b+12, b+y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != y {
		t = base.B2i32(l == 0)
		u = z
		v = k
		goto h
	}
	n = k
e:
	I = *(*int32)(unsafe.Add(a, _consts[15]))
	switch I {
	case 0, 1:
		A = n
		goto d
	default:
	case 25:
		goto m
	case 28:
		f = 5
		goto b
	}
	f = 6
b:
	if c&1 == 0 {
		goto n
	}
o:
	B = f
p:
	m.G0 = b + 32
	return B
f:
	p = 1
	i = g<<(uint(p)%32) | h<<16 | p
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))))
	q = E - 202
	if 8 < uint32(q) {
		goto q
	}
	if int32(1)<<(uint(q)%32)&263 == 0 {
		goto r
	}
	e = Fn28044(m, 8)
	a = m.M
	if e == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	c = e
	goto a
q:
	c = i
	goto a
r:
	c = i
	goto a
s:
	c = -1
	goto a
g:
	F = *(*int32)(unsafe.Add(a, _consts[15]))
	if F == 28 {
		goto t
	}
	r = 1
u:
	B = r
	goto p
t:
	r = 2
	goto u
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	f = 0
	goto b
i:
	w = b + 20
	goto j
k:
	x = b + 16
	goto l
m:
	f = 4
	goto b
n:
	Fn28045(m, c)
	a = m.M
	goto o
}
func Fn2775(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, b, q, r, s, t, f, u, v, w, g, x, h, y, i int32
	var z, A, B, C, D, j, d, E, F, k, c, G, H, l, I, J int32
	var n, o, K, L, N, O, P, Q, R, S, T, U int32
	_ = B
	e = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	Fn2376(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if s == 8 {
		goto c
	}
	f = 0
d:
	u = Fn9566(m, r, f, 9069318, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn2376(m, g-16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = g - 8
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	B = Fn9574(m, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	d = j - 16
	Fn2376(m, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	k = 0
	c = j - 12
	if c == k {
		o = k
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G <= 0 {
		goto g
	}
	n = 0
h:
	o = n
f:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[17])) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < L {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2769(m, P, o, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[17])) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 0 {
		goto b
	}
	Fn2384(m, d, 8926360)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
b:
	m.G0 = b + 16
	return
a:
	return
c:
	f = l0 + 16
	goto d
e:
	i = 0
	Fn11878(m, i, 8585377, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
g:
	H = m.G0
	l = H - 80
	m.G0 = l
	I = Fn25373(m, F+4, 1, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.G0 = l + 80
	n = I
	goto h
i:
	Fn2384(m, d, 8585446)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn11805(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, p, e, f, q, r, s, t, u, v, c, w, x int32
	var y, z, A, B, C, D, d, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, g, h, R, S, T, U, b, V, W, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	switch k - 4 {
	case 0:
		goto e
	default:
	case 8:
		goto f
	case 14:
		goto g
	case 17:
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = S
	return 1
d:
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 12
	W = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+51)) = uint8(i)
	j = i
	goto d
b:
	switch b {
	case 0:
		j = 1
		goto d
	default:
		goto c
	case 2:
		goto i
	}
e:
	T = Fn3064(m, l0, l1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	b = T
	goto b
g:
	Fn3072(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = Fn3071(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+56))
	switch A - 1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
		goto c
	case 17:
		goto m
	}
h:
	Fn3072(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn3058(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if l != 46 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		q = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
		r = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
		return 1
	}
	Fn3072(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn3057(m, l0)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto b
	}
a:
	return 0
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+52))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = y
	return 1
l:
	P = Fn3063(m, l0, c, 2140)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = P
	goto b
m:
	Fn3072(m, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = Fn3071(m, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto n
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+56))
	switch I - 1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		goto c
	}
k:
	B = Fn3059(m, l0, c)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	b = B
	goto b
n:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+52))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = G
	return 1
p:
	N = Fn3062(m, l0, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = N
	goto b
o:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 2141
	K = Fn3061(m, l0, d)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	b = K
	goto b
i:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, s, l, g, b, n, o, d, e, p, h, i, q, c, j, r int32
	var f int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k != 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(b) < 129 {
		goto f
	}
	if uint32((b+95)&255) <= 62 {
		goto g
	}
	if uint32(b&255) < 160 {
		goto b
	}
	n = b & 255
	if n == 252 {
		goto b
	}
	if n != 224 {
		f = 2097151
		goto a
	}
b:
	if uint32(g) < uint32(l2) {
		o = b
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	return 3145727
a:
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = o & 255
	if uint32(p) < 160 {
		goto h
	}
	h = 193
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	if uint32(e) < 127 {
		goto j
	}
	i = 65
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	q = base.I32_extend8_s(e)
	if -3 <= q {
		goto l
	}
m:
	c = e - i + (p-h)*188
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	if 11103 < uint32(c) {
		goto d
	}
	if uint32(c-8836) <= 1879 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	if j != 2097151 {
		f = j
		goto a
	}
d:
	r = 2097151
	if q < 0 {
		f = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = r
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = k
	d = s
	goto c
f:
	return b
g:
	return b + 65216
h:
	h = 129
	goto i
j:
	i = 64
	goto k
l:
	if 62 < uint32((e+-64)&255) {
		goto d
	}
	goto m
n:
	return c + 48508
}
func Fn3458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, j, k, e, l, n, o, f, p, q, b, r, s, t int32
	var u, v, w, x, y, z, c, A int32
	var d int64
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i {
	case 0:
		goto d
	default:
	case 9, 10, 12, 13, 32:
		goto e
	case 47:
		goto f
	case 62:
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3119(m, y, l1, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	c = l1
a:
	A = m.G0
	m.G0 = A + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if u != 1 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn3119(m, v, w, 16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = l2
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if j&16 == 0 {
		goto i
	}
j:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+44)))
	if l&1 != 0 {
		goto k
	}
	f = e
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto m
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	t = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = t
	c = l1 + 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2548
	c = l1 + 1
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2547
	c = l1 + 1
	goto a
i:
	Fn3370(m, l0)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto j
	}
b:
	return 0
k:
	Fn3371(m, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = o
	goto l
m:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if s == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
		c = l2
		goto a
	}
	c = l2
	goto a
}
func Fn3501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, j, k, t, u, v, l, w, x, y, z, A, B, C, D int32
	var n, E, F, G, H, d, f, e, g, I, o, p, q, h, i, J int32
	var K, L, N, O, r, P, c int32
	var Q, R, S, T, U, V int64
	s = m.G0
	b = s - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	switch j - 1 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto c
	case 3:
		goto g
	case 4:
		goto h
	default:
	}
	if j != 101 {
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if C&1 != 0 {
		goto i
	}
	F = Fn3510(m, l0, l1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	c = F
a:
	m.G0 = b + 48
	return c
c:
	r = 0
	Fn3472(m, l0, l1, r)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2608
	c = r
	goto a
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(f) <= uint32(d) {
		goto j
	}
	e = d
	g = d
k:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	o = I - 9
	if 23 < uint32(o) {
		goto l
	}
	if int32(1)<<(uint(o)%32)&8388627 == 0 {
		goto m
	}
	p = 1
	q = e + p
	if q != f {
		e = q
		g = g + p
		goto k
	}
	h = f
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = J + (h - d)
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K != L {
		goto c
	}
	N = Fn3510(m, l0, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	c = N
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(H)+144)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	c = 1
	goto a
h:
	Fn3472(m, l0, l1, 32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	c = 1
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if t != 0 {
		goto n
	}
	l = 0
o:
	w = Fn3481(m, l0, l1, l)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w != 0 {
		goto p
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if y == 0 {
		goto q
	}
r:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+144)) = 3
	c = 1
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	l = v
	goto o
b:
	return 0
p:
	c = 1
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 16
	goto r
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 2619
		c = 1
		goto a
	}
	n = 1
	Fn3472(m, l0, l1, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	c = n
	goto a
j:
	h = d
	i = d
	goto d
l:
	h = g
	i = e
	goto d
m:
	h = g
	i = e
	goto d
}
func Fn3621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, e, b, d, x, n, o, p, h, i, q, y, r, z, s, j int32
	var t, k, A, l, B, c, C, D, f, E, u, F, v, G, H, I int32
	var J, g int32
	w = m.G0
	e = w - 16
	m.G0 = e
	if l0 != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	g = J
b:
	m.G0 = e + 16
	return g
i:
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	if b == 0 {
		goto c
	}
	if l0 != b {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[21]))
	g = A
	goto b
c:
	l = l0 + 16
	B = Fn28022(m, l)
	a = m.M
	c = Fn3940(m, l, B)
	a = m.M
	if c == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 5 < D {
		goto e
	}
	if c == 22056576 {
		f = 8942355
		goto d
	}
	if c == 22724176 {
		f = 8942251
		goto d
	}
	if c == 22724064 {
		f = 8938772
		goto d
	}
	if c != 22738016 {
		goto e
	}
	f = 8942159
d:
	Fn8929(m, 0, 8192, f, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto f
	}
e:
	if b == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u&64 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	v = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto a
	}
	if u&128 != 0 {
		goto m
	}
	Fn9443(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto f
	}
a:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if H&64 == 0 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, _consts[21])) = c
	*(*int32)(unsafe.Add(a, _consts[20])) = l0
	g = c
	goto b
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != x {
		goto c
	}
	n = 16
	o = l0 + n
	p = b + n
	if o == p {
		goto p
	}
	if d == 0 {
		goto g
	}
	h = o
	i = p
	q = d
q:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[22]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[22]))))
	if r == s {
		goto r
	}
	k = r - s
h:
	if k != 0 {
		goto c
	}
	goto k
p:
	k = 0
	goto h
g:
	k = base.B2i32(uint32(d) < uint32(d)) - base.B2i32(uint32(d) < uint32(d))
	goto h
r:
	j = 1
	t = q - j
	if t != 0 {
		h = h + j
		i = i + j
		q = t
		goto q
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	Fn9538(m, l1, 8684265, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		g = 0
		goto b
	}
f:
	return 0
m:
	Fn28045(m, b)
	a = m.M
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	goto o
}
func Fn3644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, B, c, n, C, e, D, E, o, p, F, f, g, G, H, q int32
	var I, J, h, r, s, t, K, i, j, k, u, v, w, x, L, N int32
	var d, l, O, y, P, Q, R, S, z, T, U, A int32
	b = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n&-2 != 2 {
		goto g
	}
	e = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto h
	}
	o = 1
	p = Fn9547(m, e, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p != 0 {
		f = p
		goto d
	}
	i = e
	j = o
	k = 4
e:
	u = i
	v = k
	w = j
	x = 9
i:
	Fn9530(m, x, w, 0, v, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
b:
	l = Fn3621(m, d, 3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if l == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if 8 <= uint32(y) {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, _consts[23]))
	S = *(*int32)(unsafe.Add(a, _consts[24]))
	z = Fn3696(m, y, f+16, Q, l, l, R, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	U = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if U&64 != 0 {
		goto k
	}
	A = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = A
	goto c
m:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	d = N
	goto b
g:
	Fn9529(m, 2, 3)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		u = b
		v = b
		w = b
		x = 1
		goto i
	}
a:
	return
d:
	g = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 4 {
		goto n
	}
	q = 2
	I = Fn9553(m, g, c+12, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto f
	}
	i = g
	j = q
	k = 0
	goto e
h:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	f = E
	goto d
f:
	if n == 2 {
		d = b
		goto b
	}
	h = l0 + 80
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if r == 6 {
		goto m
	}
	if r == 1 {
		d = b
		goto b
	}
	s = 3
	t = Fn9547(m, h, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t != 0 {
		d = t
		goto b
	}
	i = h
	j = s
	k = 5
	goto e
n:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	goto f
j:
	Fn9538(m, 2, 8506369, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
k:
	A = 6
	goto l
}
func Fn3817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, n, f, b, c, o, p, q, h, g, r, s, t, u, v, w int32
	var k, d, e, i, l int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = j + n
	if n == 0 {
		goto c
	}
	if uint32(l3) < 3 {
		goto c
	}
	b = l2
	c = j
h:
	o = c + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p != 61 {
		goto d
	}
	if uint32(f) <= uint32(o) {
		goto d
	}
	q = 2
	h = c + q
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = *(*int32)(unsafe.Add(a, uint32(g<<(uint(q)%32))+uint32(_consts[25])))
	if r < 0 {
		goto e
	}
	if uint32(f) <= uint32(h) {
		goto e
	}
	s = c + 3
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[25])))
	if 0 <= u {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 61
	d = s
	e = b + 12
a:
	if uint32(f) <= uint32(d) {
		i = d
		l = e
		goto f
	}
	if uint32(e) < uint32(l2+l3<<2-8) {
		b = e
		c = d
		goto h
	}
	i = d
	l = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l1))) = f - i
	return (l - l2) >> 2
c:
	i = j
	l = l2
	goto f
b:
	d = k
	e = b + 4
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	k = o
	goto b
e:
	if g != 13 {
		goto g
	}
	if uint32(f) <= uint32(h) {
		goto g
	}
	v = c + 3
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if w == 10 {
		d = v
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	k = v
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = u | r<<4
	k = s
	goto b
g:
	if g == 10 {
		d = h
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = 61
	d = h
	e = b + 8
	goto a
}
func Fn3874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, u, v, w, x, y, z, o, P, Q, A, B, p, q int32
	var r, C, b, s, f, g, D, R, h, i, E, F, G, H, I, J int32
	var t, S, T, K, L, j, k, N, O, l, n int32
	c = l1 << 2
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(d-e) < uint32(c) {
		goto d
	}
	p = d
	q = e
e:
	if l1 == 0 {
		l = p
		n = q
		goto a
	}
	r = l0
	C = l1
	b = c - 4
	s = p
	f = q
f:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if g != -1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3937(m, -1, 2900, l2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if uint32(b) <= uint32(h-i) {
		j = h
		k = i
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	F = 1
	G = h - E - 16
	H = int32(uint32(G) >> (uint(F) % 32))
	if uint32(b) < uint32(H) {
		goto h
	}
	I = b
i:
	J = I + G
	t = Fn9507(m, E, F, J, 17)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if t == 0 {
		l = h
		n = i
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = t
	K = 16
	L = t + K
	j = L + J
	k = L + (i - T) - K
c:
	N = 4
	O = C - 1
	if O != 0 {
		r = r + N
		C = O
		b = b - N
		s = j
		f = k
		goto f
	}
	l = j
	n = k
a:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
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
	o = Fn9507(m, u, v, z, 17)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	if o == 0 {
		l = d
		n = e
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o
	A = 16
	B = o + A
	p = B + z
	q = B + (e - Q) - A
	goto e
j:
	y = x
	goto k
b:
	return
g:
	D = 8
	*(*int32)(unsafe.Add(a, uint32(f))) = int32(uint32((g^base.I32_rotr(g, int32(16)))&-16711936)>>(uint(D)%32)) ^ base.I32_rotr(g, D)
	j = s
	k = f + 4
	goto c
h:
	I = H
	goto i
}
func Fn3947(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, c, e, s, t, u, v, w int32
	var x, y, z, g, A, B, C, h, D, E, F, i, G, H, j int32
	var d int64
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[26]))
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
	e = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if e == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(v) <= 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(h)+856))
	E = *(*int32)(unsafe.Add(a, uint32(D)+124))
	d = m.T0[E].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if d == -1 {
		goto h
	}
	if uint64(d) <= 2147483646 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	i = Fn11854(m, 0, 8429447, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if H&64 != 0 {
		goto j
	}
	j = 262
k:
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
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(d)
	goto b
j:
	j = 6
	goto k
}
func Fn4165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, p, G, q, H, r, g, I, J, s, t, K, u, v, w int32
	var x, L, c, f, N, h, i, O, j, k, l, y, z, A, n, B int32
	var o, P, Q, R, S, T, C, U, d, V, W, X, Y, D, Z, E int32
	var e int64
	F = m.G0
	b = F - 48
	m.G0 = b
	p = 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != p {
		goto h
	}
	g = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto i
	}
	s = 1
	t = Fn9547(m, g, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto d
	}
	u = s
	v = g
	w = 9
	x = 4
j:
	Fn9530(m, w, u, 0, x, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[27]))
	if f == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if N == 0 {
		goto c
	}
	h = Fn28022(m, f)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[28]))
	if i == 0 {
		goto e
	}
	O = Fn28022(m, i)
	a = m.M
	if uint32(O) < uint32(h) {
		goto e
	}
	j = 0
	if h == j {
		o = j
		goto f
	}
	k = i
	l = f
	y = h
k:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z == A {
		goto l
	}
	o = z - A
f:
	if o == 0 {
		goto c
	}
e:
	Fn11872(m, 2, 8776255, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	q = 1
	Fn9529(m, q, q)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		r = 0
		u = r
		v = 0
		w = p
		x = r
		goto j
	}
a:
	return
i:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	c = J
	goto d
c:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if Q != 0 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if R&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
l:
	n = 1
	B = y - n
	if B != 0 {
		k = k + n
		l = l + n
		y = B
		goto k
	}
	o = j
	goto f
g:
	S = *(*int32)(unsafe.Add(a, _consts[31]))
	if S == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, _consts[32]))
	C = m.T0[T].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if C == 0 {
		goto n
	}
	d = b + 8
	e = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(d))) = e
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if V&64 == 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	X = Fn4187(m, b+8, 1)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	if X != 0 {
		goto q
	}
	D = 2
r:
	Fn11770(m, b+8)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	E = D
s:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
n:
	E = 2
	goto s
o:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = W + 1
	goto p
q:
	D = 3
	goto r
}
func Fn4253(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, ab, j, ac, w, x, ad, y, ae, af, z, ag, ah, A, g, ai int32
	var l, B, aj, ak, C, al, am, D, n, E, F, an, ao, ap, G, aq int32
	var ar, as, at, o, H, au, p, I, J, K, av, L, N, aw, q, ax int32
	var ay, az, d, aA, aB, O, P, Q, c, aC, e, aD, R, r, aE, h int32
	var S, aF, T, aG, aH, s, U, aI, V, t, b, aJ, u, W, aK, aL int32
	var aM, aN, X, aO, Y, v, Z, aP, f, aa, i, aQ, aR, aS, aT, aU int32
	var aV, aW float64
	k = 0
	ab = m.G0
	j = ab - 16
	m.G0 = j
	ac = *(*int32)(unsafe.Add(a, _consts[33]))
	w = ac + 24
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == k {
		goto k
	}
	y = x
l:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, _consts[34]))
	z = af ^ y
	ag = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ah = base.I32_rem_u_s(z, ag)
	A = *(*int32)(unsafe.Add(a, uint32(ae+ah<<2)))
	if A == 0 {
		n = k
		goto d
	}
	g = A
m:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai != z {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if l0 != l {
		goto n
	}
o:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if al != 1 {
		n = C
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = am
p:
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[33]))
	an = *(*int32)(unsafe.Add(a, uint32(F)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if an == ao {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, _consts[35]))
	if o == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if H <= 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	p = au
	I = H
r:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if uint32(l0) < uint32(K) {
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(K+av) <= uint32(l0) {
		goto i
	}
	N = 1
s:
	if N != 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = aw + 1
	q = Fn4243(m, l0)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if l0 == q {
		goto u
	}
	if q == 0 {
		goto j
	}
	c = q
g:
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	e = aC + 24
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if aD != 1 {
		h = l1
		goto v
	}
	R = l1
w:
	r = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if aE != 0 {
		R = r
		goto w
	}
	h = r
v:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if S == 0 {
		goto x
	}
	T = S
y:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, _consts[34]))
	s = aH ^ T
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = base.I32_rem_u_s(s, U)
	V = aG + aI<<2
	t = *(*int32)(unsafe.Add(a, uint32(V)))
	if t != 0 {
		goto z
	}
A:
	v = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if U != v {
		goto B
	}
	aa = 0
C:
	i = aa
c:
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = c + 16
	Fn4144(m, 3, 9262807, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
a:
	m.G0 = j + 16
	return
k:
	ad = Fn11774(m, l0)
	a = m.M
	y = ad
	goto l
d:
	E = n
	goto p
D:
	n = k
	goto d
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D != 0 {
		g = D
		goto m
	}
	goto D
n:
	B = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if B != aj {
		goto e
	}
	ak = Fn28009(m, l+16, l0+16, B)
	a = m.M
	if ak != 0 {
		goto e
	}
	goto o
q:
	Fn4144(m, 4, 9289746, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[35]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(aq)
	aV = *(*float64)(unsafe.Add(a, _consts[36]))
	ar = *(*int32)(unsafe.Add(a, uint32(G)+12))
	as = *(*int32)(unsafe.Add(a, _consts[37]))
	if base.F64_le(aV, base.F64_div(base.F64_convert_i32_u(ar), base.F64_convert_i32_s(as))) == 0 {
		goto a
	}
	Fn4242(m, 1)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto a
	}
b:
	return
j:
	aW = *(*float64)(unsafe.Add(a, _consts[36]))
	aR = *(*int32)(unsafe.Add(a, _consts[35]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = *(*int32)(unsafe.Add(a, _consts[37]))
	if base.F64_le(aW, base.F64_div(base.F64_convert_i32_u(aS), base.F64_convert_i32_s(aT))) == 0 {
		goto a
	}
	Fn4242(m, 0)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto b
	}
	goto a
f:
	N = 0
	goto s
i:
	L = I - 1
	if L != 0 {
		p = p + 4
		I = L
		goto r
	}
	goto f
t:
	c = l0
	goto g
u:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = ay - 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = Fn4227(m, az&-8+24)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if d == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 369367187458
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aB
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = O
	P = O + 1
	if P == 0 {
		c = d
		goto g
	}
	Q = 16
	base.MemoryCopy(m, d+Q, l0+Q, P)
	c = d
	goto g
x:
	aF = Fn11774(m, c)
	a = m.M
	T = aF
	goto y
z:
	b = t
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ != s {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != u {
		goto F
	}
G:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if aM == 1 {
		goto H
	}
	if h != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = b
	goto c
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Y != 0 {
		b = Y
		goto E
	}
	goto A
F:
	W = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != aK {
		goto h
	}
	aL = Fn28009(m, u+16, c+16, W)
	a = m.M
	if aL != 0 {
		goto h
	}
	goto G
H:
	if h == 0 {
		aN = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(aN)+12)) = l1
		i = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	i = b
	goto c
I:
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aO - X
	i = b
	goto c
B:
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v + Z
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aP + v*20
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	aa = f
	goto C
}
func Fn4287(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, R, c, w, S, T, j, k, U, l, V, W, x, y, z, A int32
	var h, B, X, Y, Z, aa, ab, C, D, b, ac, i, E, ad, ae, n int32
	var F, af, o, p, G, ag, ah, e, ai, f, H, aj, I, ak, al, q int32
	var J, am, K, r, d, an, s, L, ao, ap, aq, ar, N, t, as, g int32
	var at, au, O, u, av, aw, ax, P, ay, Q, az int32
	_ = W
	v = 0
	R = m.G0
	c = R - 32
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	S = *(*int32)(unsafe.Add(a, uint32(w)+32))
	T = *(*int32)(unsafe.Add(a, uint32(w)+36))
	if S != T {
		goto f
	}
	P = 0
	Fn4146(m, P, 9220834, P)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Q = 0
	Fn4146(m, Q, 9220973, Q)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	k = Fn4211(m, l0, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = Fn4227(m, k)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = l
	if l == 0 {
		goto g
	}
	if k != 0 {
		goto h
	}
i:
	W = 25545976
	x = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, _consts[38])) = j
	if j != x {
		goto j
	}
k:
	b = Fn4226(m, l0, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		n = v
		goto c
	}
	E = i + 16
	ad = Fn28030(m, E, 8621089)
	a = m.M
	if ad == 0 {
		n = v
		goto c
	}
	ae = Fn28030(m, E, 9215678)
	a = m.M
	n = base.B2i32(ae == 0)
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(n)
	F = *(*int32)(unsafe.Add(a, uint32(b)+284))
	af = *(*int32)(unsafe.Add(a, uint32(b)+288))
	o = F + af
	p = *(*int32)(unsafe.Add(a, _consts[39]))
	if o != p {
		goto l
	}
	e = i
m:
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	f = ai + 24
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if H == 0 {
		goto n
	}
	I = H
o:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	al = *(*int32)(unsafe.Add(a, _consts[34]))
	q = al ^ I
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = base.I32_rem_u_s(q, J)
	K = ak + am<<2
	r = *(*int32)(unsafe.Add(a, uint32(K)))
	if r != 0 {
		goto p
	}
q:
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if J != t {
		goto r
	}
	O = 0
s:
	u = O
d:
	if u != 0 {
		goto t
	}
e:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+288))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = (ax + 7) & -8
	m.G0 = c + 32
	return b
a:
	return 0
h:
	base.MemoryFill(m, l, int32(0), k)
	goto i
j:
	y = 24
	z = x * y
	A = *(*int32)(unsafe.Add(a, _consts[40]))
	h = z + A - 16
	B = j*y - z
u:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if X != 0 {
		goto v
	}
w:
	C = 24
	D = B + C
	if D != 0 {
		h = h - C
		B = D
		goto u
	}
	goto k
v:
	Y = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = Y - 1
	Z = *(*int32)(unsafe.Add(a, _consts[42]))
	aa = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(A+(Z|aa)<<2))) = ab
	goto w
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i + 16
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = p
	if uint32(o) < uint32(p) {
		goto x
	}
	G = 2
y:
	Fn4144(m, G, 9303638, c+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	e = ah
	goto m
x:
	G = 1
	goto y
n:
	aj = Fn11774(m, e)
	a = m.M
	I = aj
	goto o
p:
	d = r
z:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if an != q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != s {
		goto A
	}
B:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aq == 1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	u = d
	goto d
b:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != 0 {
		d = N
		goto z
	}
	goto q
A:
	L = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != ao {
		goto b
	}
	ap = Fn28009(m, s+16, e+16, L)
	a = m.M
	if ap != 0 {
		goto b
	}
	goto B
C:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = b
	u = d
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t + 1
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = as + t*20
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = at + 1
	au = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	O = g
	goto s
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 16
	Fn4144(m, 3, 9262880, c)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4453(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, b, s, c, t, u, i, v, e, j, w, f, x, k, y int32
	var l, z, A, n, B, C, D, g, E, F, G, h, H, I, J, K int32
	var o, L, N, O, P, Q, R, S, T, U, V, W, p, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, d, ah int32
	_, _ = F, J
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c != 0 {
		goto e
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if h != 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	p = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(p)+856))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+32))
	Z = m.T0[Y].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if Z != 0 {
		goto h
	}
	af = Fn4447(m, l0)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	d = af
b:
	ah = m.G0
	m.G0 = ah + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if t != 0 {
		goto i
	}
	g = c
j:
	E = *(*int32)(unsafe.Add(a, uint32(g)+108))
	F = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto f
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	i = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if i != 0 {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9443(m, B)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		D = *(*int32)(unsafe.Add(a, uint32(b)+4))
		g = D
		goto j
	}
a:
	return 0
k:
	e = 0
	j = i
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = w + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f+9))))
	if x == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	l = y - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn11804(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	n = j - 1
	if n != 0 {
		e = e + 16
		j = n
		goto m
	}
	goto l
g:
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+32))
	J = m.T0[I].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	L = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+28))
	O = m.T0[N].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if O != 0 {
		goto n
	}
	U = Fn4446(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4428(m, Q, l0, 8977052, 348)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	T = S | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(T)
	d = 0
	goto b
h:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4428(m, ab, l0, 8977052, 355)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	ae = ad | 2
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(ae)
	d = 0
	goto b
}
func Fn4466(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, g, h, c, r, s, t, u, v int32
	var w, x, i, d, y, j, z, A, B, C, D, E, F, e, G, H int32
	var I int32
	k = m.G0
	b = k - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	n = Fn9565(m, l, 8580701, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = Fn28006(m, p, b+40, 10)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if base.B2i32(g != 68)&base.B2i32(g != 28) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
b:
	m.G0 = b + 48
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(h-8)))
	r = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if r == 0 {
		goto f
	}
	v = int32(*(*uint16)(unsafe.Add(a, _consts[43])))
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(v)
	w = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w
	x = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if x != 0 {
		goto g
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = Fn27210(m, D, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E == 1 {
		goto i
	}
	e = 0
	Fn4470(m, c, e, 7, e, e, 8979600, 1240)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn28015(m, c+32, 9211274)
	a = m.M
	if H != 0 {
		goto j
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(h)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 16
	Fn11878(m, 0, 8895041, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
g:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i
	d = *(*int32)(unsafe.Add(a, uint32(c)+92))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	j = y - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j == i {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if A&-1008 != 0 {
		goto e
	}
	Fn11215(m, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	goto h
k:
	Fn11600(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
j:
	Fn4332(m, c, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, n, A, d, B, e, b, C, D, f, E, o, F, i, j int32
	var p, q, r, g, s, h, t, G, k, H, l, I, u, J, K, v int32
	var L, N, O, P, w, Q, R, x, y, S, T, U, V, W int32
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto g
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[45]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto h
	}
	k = b
i:
	if k != 0 {
		goto j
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
g:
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
e:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(R-12)))
	if x == 0 {
		goto k
	}
	T = Fn11261(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn4611(m, x, l1, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
f:
	if w&3 != 0 {
		goto e
	}
	Fn9538(m, 2, 9090969, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = P
	goto f
j:
	N = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Fn9530(m, 3, 1, N+16, 0, e)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto b
c:
	if n == 1 {
		goto e
	}
	l = l0 - -64
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if I == 4 {
		goto m
	}
	J = Fn9553(m, l, c+12, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	v = 0
	Fn9530(m, 9, 2, v, v, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
h:
	if b == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if f == b {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if E&1 != 0 {
		goto n
	}
	r = f
o:
	g = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(g == b)
	if g == b {
		h = s
		goto d
	}
	if g != 0 {
		r = g
		goto o
	}
	h = s
d:
	t = h
p:
	if t != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[45]))
	k = G
	goto i
n:
	o = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if o == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+288))
	i = F
	j = o - 1
r:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		h = q
		goto d
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto r
	}
	h = q
	goto d
q:
	t = 0
	goto p
m:
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	w = u
	goto f
k:
	y = 0
	Fn11878(m, y, 8916769, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, o, G, d, H, e, c, I, j, f, J, p, K, k int32
	var l, q, r, s, g, t, h, u, L, i, v, w, x, N, y, O int32
	var P, n, Q, R, S, z, T, A, U, V, W, X, Y, Z, B, aa int32
	var C, D int32
	_ = V
	E = m.G0
	b = E - 8208
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 1 {
		goto f
	}
	e = l0 + 48
	c = *(*int32)(unsafe.Add(a, _consts[46]))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 8 {
		goto g
	}
	n = c
h:
	if n == 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, R+16, 0, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	m.G0 = b + 8208
	return
f:
	o = 1
	Fn9529(m, o, o)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		goto b
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
j:
	A = 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	V = Fn8990(m, b, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	B = Fn27205(m, Y, Z, b, 8192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = B
	C = A + X
	if 0 < B {
		A = C
		goto k
	}
	D = C
	goto d
l:
	z = 0
	Fn11878(m, z, 8916811, z)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
g:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		i = j
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == c {
		i = j
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if J&1 != 0 {
		goto m
	}
	s = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = base.B2i32(g == c)
	if g == c {
		h = t
		goto c
	}
	if g != 0 {
		s = g
		goto n
	}
	h = t
c:
	u = h
o:
	if u == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	i = L
e:
	v = i - 8
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto l
	}
	x = i - 4
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	y = Fn27205(m, w, N, b, 8192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = y
	if 0 < y {
		goto j
	}
	D = 0
	goto d
p:
	P = *(*int32)(unsafe.Add(a, _consts[46]))
	n = P
	goto h
m:
	p = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if p == 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = K
	l = p - 1
r:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = base.B2i32(q == c)
	if q == c {
		h = r
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto r
	}
	h = r
	goto c
q:
	u = 0
	goto o
i:
	Fn9530(m, 9, 1, 0, 18, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, E, d, F, c, b, G, H, e, I, r, J, k, l, s, t int32
	var u, f, v, g, w, K, n, L, N, O, o, x, y, P, Q, R int32
	var h, S, p, T, z, U, A, B, V, C, i, j, W, X, D, Y int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[48]))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 8 {
		goto g
	}
	n = b
h:
	if n == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9530(m, 3, 1, N+16, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
f:
	Fn9529(m, 1, 2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		return
	}
a:
	return
b:
	if q != 1 {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(U-16)))
	if A == 0 {
		goto c
	}
	i = A
	j = 0
d:
	W = Fn27166(m, i, j)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = W
	return
g:
	if b == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if e == b {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&1 != 0 {
		goto k
	}
	u = e
l:
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	v = base.B2i32(f == b)
	if f == b {
		g = v
		goto e
	}
	if f != 0 {
		u = f
		goto l
	}
	g = v
e:
	w = g
m:
	if w != 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[48]))
	n = K
	goto h
k:
	r = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if r == 0 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+288))
	k = J
	l = r - 1
o:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = base.B2i32(s == b)
	if s == b {
		g = t
		goto e
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto o
	}
	g = t
	goto e
n:
	w = 0
	goto m
i:
	Fn9530(m, 9, 1, 0, 18, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
c:
	D = 0
	Fn11878(m, D, 8916859, D)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
p:
	B = 0
	if h == B {
		i = p
		j = B
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if V != 0 {
		goto q
	}
	C = 0
r:
	i = p
	j = C
	goto d
j:
	o = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 6 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	h = R
t:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if p != 0 {
		goto p
	}
	goto c
u:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(T-16)))
	if z == 0 {
		goto c
	}
	i = z
	j = 0
	goto d
s:
	if x == 1 {
		goto u
	}
	y = Fn9547(m, o, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto t
	}
	Fn9530(m, 9, 2, 0, 5, o)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
q:
	C = h + 16
	goto r
}
func Fn5627(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, g, c, q, r, s, h, t, u, i, v, w, e, j, x, b int32
	var d, y, f, z, A, B, C, D, k, E, l, F, G, H, n, I int32
	var o, J, K int32
	_ = B
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if r == 8 {
		goto f
	}
	h = 0
g:
	t = Fn9566(m, q, h, 9069318, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if v != 8 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if e == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if j != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 16
	return
f:
	h = l0 + g
	goto g
a:
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
i:
	x = m.G0
	b = x - 32
	m.G0 = b
	d = Fn9464(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(f)
	z = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d)+19)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	B = Fn10036(m, j, b+16, b, f, f)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if D == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11804(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if H == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	o = I - 1
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if o != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto c
}
func Fn5658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var g, n, h, o, p, q, r, d, s, i, t, j, u, v, w, f int32
	var k, c, x, y, z, A, B, C, D, E, F, G, H, b, I, l int32
	var J, K, L, N, e int32
	g = l3
	n = l6
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 0
	h = l4 + 12
	o = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	q = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Fn5445(m, h, o, p, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l4)+28))
	s = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	i = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if i != 0 {
		goto c
	}
d:
	Fn11750(m, h, d)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	f = w
	k = v
e:
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = d + f
	c = Fn9463(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l5
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(n)
	y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	B = Fn5932(m, l2, g, z, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 <= B {
		goto h
	}
i:
	Fn9443(m, c)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		return -1
	}
a:
	return 0
c:
	t = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	j = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if uint32(d) < uint32(t-j) {
		f = j
		k = i
		goto e
	}
	goto d
f:
	base.MemoryCopy(m, f+k, s, d)
	goto g
j:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F)+120)))
	if G != 1 {
		goto k
	}
	b = Fn9464(m)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = l7
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+172)))
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52])))
	if L == l {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53]))) = b
b:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = e
	return e
h:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[54])))
	if D == 0 {
		goto j
	}
	goto i
k:
	m.T0[l7].(func(*base.Module, int32, int32, int32, int32))(m, l0, l1, l2, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[53]))) = b
	*(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[52]))) = b
	goto b
}
func Fn5969(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, f, c, l, n, o, p, q, r, s, t, u, v, g, w int32
	var d, x, y, h, z, i, A, B, C, D, E, e, F, j, G, H int32
	var I, J, K int32
	var L, N int64
	_ = J
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(f)+96)) = n
	L = *(*int64)(unsafe.Add(a, uint32(l2)+uint32(_consts[56])))
	if L != -1 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+158)))
	if o != 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = c
e:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(g)+120)))
	if w == 1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if x == 10 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
b:
	m.G0 = b + 16
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[57])))
	J = Fn11308(m, I, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if j&65280 != 0 {
		goto h
	}
i:
	Fn11805(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if y == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	i = z - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C)+120)))
	if D != 1 {
		goto k
	}
	Fn9593(m, l2+81952, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
c:
	p = Fn11261(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	r = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[55])))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[56])))
	t = Fn5527(m, r, s, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t < 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = v
	goto e
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G + 1
	goto i
}
func Fn6355(m *base.Module, l0 int32) {
	a := m.M
	var b, Z, aa, ab, C, ac, D, ad, E, o, g, p, q, F, r, G int32
	var s, c, d, t, ae, af, H, I, J, h, i, ag, ah, ai, K, L int32
	var N, u, aj, O, ak, P, al, Q, v, j, am, R, w, x, y, S int32
	var z, e, f, A, an, ao, T, U, V, k, l, ap, aq, ar, W, X int32
	var n, B, as, Y, at int32
	b = 0
	*(*uint16)(unsafe.Add(a, _consts[58])) = uint16(b)
	*(*int32)(unsafe.Add(a, _consts[59])) = b
	*(*uint16)(unsafe.Add(a, _consts[60])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[61])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[62])) = b
	Z = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(Z)
	*(*uint8)(unsafe.Add(a, _consts[64])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[65])) = b
	*(*int64)(unsafe.Add(a, _consts[66])) = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	aa = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[69])) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[70]))
	C = Fn11258(m, ab, 8604750, 20)
	a = m.M
	if C != 0 {
		goto g
	}
	o = b
h:
	if o != 0 {
		goto i
	}
	g = 0
j:
	if g != 0 {
		goto k
	}
l:
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	if N != 0 {
		B = N
		goto c
	}
	u = 0
	aj = *(*int32)(unsafe.Add(a, _consts[70]))
	O = Fn11258(m, aj, 8604699, 25)
	a = m.M
	if O != 0 {
		goto m
	}
	v = u
n:
	if v != 0 {
		goto o
	}
	j = 0
p:
	if j == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(a, _consts[72]))
	if R == 0 {
		n = u
		goto d
	}
	w = 25490240
	x = R
r:
	y = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if S == y {
		k = x
		l = y
		goto a
	}
	z = j + 1
	e = x
	f = S
s:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		goto t
	}
	if f == A {
		goto e
	}
	an = Fn27873(m, f)
	a = m.M
	ao = Fn27873(m, A)
	a = m.M
	if an == ao {
		goto e
	}
	k = e
	l = f
a:
	ap = Fn27873(m, l)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ar = Fn27873(m, aq)
	a = m.M
	if ap-ar == 0 {
		goto u
	}
	W = w + 12
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if X != 0 {
		w = W
		x = X
		goto r
	}
	n = u
d:
	*(*int32)(unsafe.Add(a, _consts[71])) = n
	B = n
c:
	as = *(*int32)(unsafe.Add(a, _consts[67]))
	if B != 0 {
		goto v
	}
	Y = 0
w:
	if Y == 0 {
		goto x
	}
	if l0 != 0 {
		goto y
	}
z:
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	if D != 0 {
		goto A
	}
	E = ad
B:
	o = E
	goto h
A:
	E = D
	goto B
i:
	g = o + 16
	goto j
k:
	p = -128
C:
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	if q != 0 {
		goto D
	}
E:
	K = p + 4
	if K != 0 {
		p = K
		goto C
	}
	L = 0
F:
	*(*int32)(unsafe.Add(a, _consts[67])) = L
	goto l
D:
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if G == r {
		h = F
		i = r
		goto b
	}
	s = g + 1
	c = F
	d = G
G:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t == 0 {
		goto H
	}
	if d == t {
		goto f
	}
	ae = Fn27873(m, d)
	a = m.M
	af = Fn27873(m, t)
	a = m.M
	if ae == af {
		goto f
	}
	h = c
	i = d
b:
	ag = Fn27873(m, i)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ai = Fn27873(m, ah)
	a = m.M
	if ag-ai == 0 {
		L = q
		goto F
	}
	goto E
I:
	h = I
	i = r
	goto b
H:
	h = c
	i = d
	goto b
f:
	H = 1
	I = c + H
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if J != 0 {
		s = s + H
		c = I
		d = J
		goto G
	}
	goto I
m:
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(ak+20)))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	if P != 0 {
		goto J
	}
	Q = al
K:
	v = Q
	goto n
J:
	Q = P
	goto K
o:
	j = v + 16
	goto p
q:
	am = *(*int32)(unsafe.Add(a, _consts[71]))
	B = am
	goto c
L:
	k = U
	l = y
	goto a
t:
	k = e
	l = f
	goto a
e:
	T = 1
	U = e + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if V != 0 {
		z = z + T
		e = U
		f = V
		goto s
	}
	goto L
u:
	n = w
	goto d
v:
	Y = as
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	return
y:
	Fn6321(m)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto z
	}
	return
}
func Fn6578(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, c, x, y int32
	var z, A, B, C, D, E int64
	d = m.G0
	b = d - 144
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 136
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 140
	f = Fn9565(m, e, 8514543, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j != 16 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	p = Fn27546(m, b+112, n, o)
	a = m.M
	if p != 0 {
		goto e
	}
	Fn27541(m, b+104, 8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+132))
	u = *(*int32)(unsafe.Add(a, _consts[75]))
	m.T0[u].(func(*base.Module, int32, int32, int32, int32))(m, b+80, b+112, b+104, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn27542(m, b+16, 49, b+80, 24)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = Fn9470(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 206158430208
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = E
b:
	m.G0 = b + 144
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn6481(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9541(m, k, 2, 8748008, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	q = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9541(m, q, 1, 8510929, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, p, q, r, s, t, u, v, b, w, x, y, z int32
	var A, f, i, j, e, g, B, C, h, k, D, E, F, d, G int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	o = Fn9565(m, n, 8580701, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != 3584 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, _consts[77]))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w != 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = A + 2560
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f) < uint32(i) {
		goto h
	}
	j = f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto j
	}
	D = Fn9452(m, b, 28)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = D
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 10307921510400
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	base.MemoryCopy(m, d+16, v, int32(2400))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+2416)) = uint8(G)
c:
	m.G0 = c + 16
	return
a:
	return
e:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn6481(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
f:
	t = *(*int32)(unsafe.Add(a, _consts[76]))
	Fn9541(m, t, 1, 8749286, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+208))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, 2560)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = y
	goto b
h:
	j = i
	goto i
k:
	Fn9440(m, 8904480)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != 0 {
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	d = e
	goto b
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(e)+2556))
	h = B ^ (C ^ (e + 2556))
	k = 8
	if g != int32(uint32((h^base.I32_rotr(h, int32(16)))&-16711936)>>(uint(k)%32))^base.I32_rotr(h, k) {
		goto k
	}
	goto d
	goto d
}
func Fn6852(m *base.Module, l0 int32) {
	a := m.M
	var y, c, z, k, e, l, f, n, o, b, h, p, A, q, B, C int32
	var D, r, E, F, g, s, i, t, d, u, G, H, v, I, J, w int32
	var j, K, x, L, N int32
	y = m.G0
	c = y - 16
	m.G0 = c
	Fn11604(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = l0 - 24
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != 0 {
		goto e
	}
f:
	w = l0 - 20
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+20))
	x = K - 1
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	if x != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	Fn9443(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
a:
	return
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < l {
		goto g
	}
	i = e
h:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t != 0 {
		goto i
	}
j:
	Fn9443(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto f
g:
	f = e
	n = l
	o = e + 8
k:
	b = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b == 0 {
		goto l
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	p = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = n - p
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = D - p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	if r != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	Fn11805(m, c)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < s {
		f = g
		n = s
		o = g + 8
		goto k
	}
	i = g
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto n
i:
	d = t
o:
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn11805(m, d+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = H - 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	if v == 0 {
		goto p
	}
d:
	if u != 0 {
		d = u
		goto o
	}
	goto j
p:
	Fn9443(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, v, w, b, x, i, y, j, z, k, l, c, e, A, n int32
	var B, C, f, D, E, F, G, o, H, I, d, J, g, K, p, L int32
	var h, q, N, r, O, P, Q, R, s, S int32
	t = m.G0
	m.G0 = t - 32
	u = m.G0
	if u < 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if x == -1 {
		goto g
	}
	j = b - 120
	Fn6976(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = b - 56
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	c = b - 96
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == l {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+64))
	n = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if n == 0 {
		goto c
	}
	m.T0[n].(func(*base.Module, int32))(m, e)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	Fn6976(m, j)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+64))
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(o)+64))
	I = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d = m.T0[I].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b-80))) = p
	*(*int32)(unsafe.Add(a, uint32(b-84))) = K
	*(*int32)(unsafe.Add(a, uint32(b-88))) = g
	if p&65280 == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L + 1
d:
	h = b - 72
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	N = *(*int32)(unsafe.Add(a, uint32(q)+64))
	r = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if r != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	s = 4
i:
	*(*int32)(unsafe.Add(a, uint32(b+-64))) = s
b:
	S = m.G0
	m.G0 = S + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn9528(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
g:
	i = 0
	Fn11878(m, i, 8923822, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	m.T0[r].(func(*base.Module, int32, int32))(m, q, h)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[7]))
	if P == 0 {
		goto b
	}
	Fn11805(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	goto i
}
func Fn6982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, g, h, e, s, t, u, v, i, w, x, c, y, f int32
	var z, j, A, k, B, l, C, D, E, F, n, G, H, I, d, J int32
	var K, L, N, O, P, Q, R, o, S, T, U, V, p, W int32
	_ = J
	q = m.G0
	b = q - 16
	m.G0 = b
	Fn6976(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if g == 0 {
		goto c
	}
	h = l1 + 48
	e = g
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	w = *(*int32)(unsafe.Add(a, uint32(i)+64))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c = m.T0[x].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = f
	if j&65280 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
d:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(k)+64))
	l = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if l != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = F
	n = 4
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = n
	G = *(*int32)(unsafe.Add(a, _consts[7]))
	if G != 0 {
		goto c
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	d = 0
	J = Fn11440(m, H, I, d, 8454043, 6, b, d, d, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[7]))
	if R != 0 {
		goto b
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	S = *(*int32)(unsafe.Add(a, uint32(o)+64))
	T = *(*int32)(unsafe.Add(a, uint32(S)+16))
	m.T0[T].(func(*base.Module, int32))(m, o)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn6976(m, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if p != 0 {
		e = p
		goto e
	}
c:
	Fn6976(m, l1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
a:
	return
f:
	m.T0[l].(func(*base.Module, int32, int32))(m, k, h)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	if D == 0 {
		goto h
	}
	Fn11805(m, h)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = 0
	goto g
i:
	N = Fn11668(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn11805(m, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if N != 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[7]))
	if Q == 0 {
		goto j
	}
	goto b
	goto b
}
func Fn7050(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, v, w, g, x, h, y, f, z, A, B, C, D, i, j, k int32
	var l, n, o, E, p, F, G, q, H, b, I, J, K, r, L, N int32
	var e, O, P, Q, R, S, s, T, U, V, W, t, X, c, Y, Z int32
	var u, aa int32
	d = 0
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < d {
		goto d
	}
	g = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != g {
		goto e
	}
	f = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	switch z - 7 {
	case 0:
		i = 1
		goto f
	case 1:
		goto g
	default:
	}
	i = 0
f:
	j = i
h:
	if j != 0 {
		goto i
	}
	k = 9
	l = 10
	n = f
	o = 1
j:
	Fn9530(m, k, o, 0, l, n)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
k:
	aa = m.G0
	m.G0 = aa + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F == 7 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+16))
	H = *(*int32)(unsafe.Add(a, uint32(q)+256))
	b = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, q, f, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[7]))
	if J == 0 {
		goto m
	}
	if b == 0 {
		goto c
	}
	c = d
b:
	Fn11467(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[7]))
	if Z != 0 {
		goto c
	}
	u = c
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
c:
	goto k
e:
	h = 1
	Fn9529(m, h, h)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		k = g
		l = d
		n = d
		o = 0
		goto j
	}
a:
	return
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, _consts[78]))
	D = Fn11699(m, B, C)
	a = m.M
	j = D
	goto h
l:
	G = *(*int32)(unsafe.Add(a, uint32(p)+24))
	u = G
	goto n
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	r = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if r != 0 {
		goto o
	}
p:
	e = 0
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != 0 {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	if S != 0 {
		goto s
	}
	s = 2147483647
	if e == s {
		c = s
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	V = *(*int32)(unsafe.Add(a, uint32(U)+16))
	m.T0[V].(func(*base.Module, int32))(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	t = e + 1
	X = *(*int32)(unsafe.Add(a, _consts[7]))
	if X == 0 {
		e = t
		goto q
	}
	c = t
	goto b
o:
	m.T0[r].(func(*base.Module, int32))(m, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	if N != 0 {
		c = d
		goto b
	}
	goto p
r:
	c = e
	goto b
s:
	c = e
	goto b
}
func Fn7095(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, c, s, t, h, u, v, e, w, x, i, y, j int32
	var z, A, d, k, B, f, C, D, g, E, F, l, G, n, H, I int32
	var J, K, o, L, N int32
	_ = J
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(c)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+56))
	h = m.T0[t].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h)+24))
	e = Fn11264(m, v+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11328(m, e, h, 1894)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = Fn11261(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c-44)))
	if j != 0 {
		goto c
	}
d:
	L = *(*int32)(unsafe.Add(a, _consts[79]))
	Fn6891(m, L, 8849829, 7, e, b+16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
e:
	m.G0 = b + 48
	return
b:
	Fn9528(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto e
	}
a:
	return
c:
	z = *(*int32)(unsafe.Add(a, uint32(c-56)))
	A = *(*int32)(unsafe.Add(a, uint32(c-48)))
	d = A
	k = j
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if B != 0 {
		goto g
	}
h:
	o = k - 1
	if o != 0 {
		d = d + (z<<1&8 ^ 24)
		k = o
		goto f
	}
	goto d
g:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	C = Fn11261(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn9584(m, b+32, 8726819, 3, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = f + 8
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if G != 0 {
		goto i
	}
j:
	Fn9584(m, b+32, 8770025, 3, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn11308(m, i, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto h
i:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = H + 1
	goto j
}
func Fn7197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, l, x, n, o, p, q, y, z, b, A, d, B, C, D int32
	var E, F, G, k, H, r, c, s, I, t, J, K, L, N, u, O int32
	var v, P, w, Q, R, S, f, g, h, i, T int32
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j == e {
		goto e
	}
	n = l0 + 48
	o = 1
	p = 6
	q = 9
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 10 {
		goto f
	}
	b = n
g:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if A != 7 {
		f = b
		g = q
		h = p
		i = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < 2 {
		goto c
	}
	C = Fn11286(m, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if E&64 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F - 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if G != 7 {
		f = b
		g = q
		h = p
		i = o
		goto a
	}
c:
	k = j - 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if H&8 != 0 {
		goto h
	}
	if k == 0 {
		goto d
	}
	c = l0 - -64
	s = k
i:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if I != 0 {
		goto j
	}
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	L = Fn11308(m, K, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	if L != 0 {
		goto l
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	if O != 0 {
		goto m
	}
n:
	w = 0
	Fn11878(m, w, 8930920, w)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	return
a:
	Fn9530(m, g, i, 0, h, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	return
e:
	l = 1
	Fn9529(m, l, -1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		f = e
		g = l
		h = e
		i = e
		goto a
	}
b:
	return
f:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	b = z + 8
	goto g
h:
	if k != 0 {
		goto o
	}
	r = 1
p:
	f = b
	g = 10
	h = 0
	i = r
	goto a
o:
	r = j
	goto p
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = S
	return
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	goto k
l:
	u = s - 1
	if u == 0 {
		goto d
	}
	c = c + 16
	s = u
	goto i
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = P - 1
	goto n
}
func Fn7428(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, D, E, n, o, F, d, G, p, q, H, r, e, s, I, J int32
	var t, u, v, w, f, g, h, i, K, L, N, O, x, y, P, j int32
	var Q, b, z, l, R, A, B, S, T, k, C, U, V int32
	c = 0
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < c {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(n-3) <= 4294967293 {
		goto h
	}
	d = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G != 6 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r != 0 {
		e = r
		goto e
	}
	t = 0
j:
	if n == 1 {
		goto f
	}
	u = l0 - -64
	v = 9
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w == v {
		goto k
	}
	if w == 1 {
		goto f
	}
	f = v
	g = u
	h = 2
	i = 15
b:
	Fn9530(m, f, h, 0, i, g)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
l:
	V = m.G0
	m.G0 = V + 32
	return
g:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn9213(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	b = 0
	z = t + 16
	l = Fn9264(m, z, b, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if l == 0 {
		k = b
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A == 0 {
		k = b
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)+36))
	if B == 0 {
		k = b
		goto d
	}
	S = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, l, z, 8, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	k = S
d:
	if k != 0 {
		goto m
	}
	C = 2
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	Fn9214(m, j)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto l
f:
	x = *(*int32)(unsafe.Add(a, _consts[80]))
	if x != 0 {
		j = x
		goto c
	}
	y = Fn9271(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = y
	j = y
	goto c
k:
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	N = Fn11511(m, u, 8435396, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	j = N
	goto c
h:
	o = 1
	Fn9529(m, o, 2)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		f = o
		g = c
		h = c
		i = c
		goto b
	}
a:
	return
e:
	s = 16
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = Fn28022(m, e+s)
	a = m.M
	if I == J {
		t = e
		goto j
	}
	f = 9
	g = d
	h = 1
	i = s
	goto b
i:
	p = 1
	q = Fn9547(m, d, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if q != 0 {
		e = q
		goto e
	}
	f = 9
	g = d
	h = p
	i = 16
	goto b
m:
	C = 3
	goto n
}
func Fn7942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, F, p, G, h, H, I, q, r, J, s, t, u, v, K int32
	var i, j, c, L, e, d, k, w, f, x, N, y, z, A, g, B int32
	var C, O, D, l, b, P, Q, R, E int32
	n = 0
	o = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != o {
		goto c
	}
	h = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto d
	}
	q = 1
	r = Fn9547(m, h, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if r != 0 {
		i = r
		goto b
	}
	s = h
	t = 9
	u = q
	v = 4
e:
	Fn9530(m, t, u, 0, v, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = Fn9493(m, j, 2, 24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	e = c + 16
	if j != 0 {
		goto f
	}
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(D)
	l = D
g:
	b = Fn9495(m, c, 1, l, 24)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q & -513
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if R&64 != 0 {
		goto h
	}
	E = 262
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	return
c:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		s = n
		t = o
		u = n
		v = 0
		goto e
	}
a:
	return
d:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	i = I
	goto b
f:
	d = 0
	k = i + 16
	w = j
j:
	f = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if 0 <= f {
		goto k
	}
	x = 192
	N = int32(uint32(f&x)>>6) | x
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(N)
	y = f & 191
	z = 2
	A = d + 1
l:
	*(*uint8)(unsafe.Add(a, uint32(A+e))) = uint8(y)
	g = d + z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	B = 1
	C = w - B
	if C != 0 {
		d = g
		k = k + B
		w = C
		goto j
	}
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(g+e))) = uint8(O)
	l = g
	goto g
k:
	y = f
	z = 1
	A = d
	goto l
h:
	E = 6
	goto i
}
func Fn7996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, F, p, G, h, H, I, q, r, J, s, t, u, v, K int32
	var d, w, b, L, i, x, c, e, j, y, z, f, g, A, B, N int32
	var C, k, D, E, l, O int32
	n = 0
	o = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != o {
		goto d
	}
	h = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto e
	}
	q = 1
	r = Fn9547(m, h, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	if r != 0 {
		d = r
		goto c
	}
	s = 9
	t = h
	u = q
	v = 4
f:
	Fn9530(m, s, u, 0, v, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Fn9490(m, w&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = b + 16
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if x != 0 {
		goto g
	}
	l = i
h:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l - i
	return
d:
	p = 1
	Fn9529(m, p, p)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		s = o
		t = n
		u = n
		v = 0
		goto f
	}
b:
	return
e:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	d = I
	goto c
g:
	c = d + 16
	e = i
	j = x
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = j - 1
	if uint32(z) < 2 {
		goto a
	}
	if y != 37 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.B2i32(uint32(f-48) < 10)|base.B2i32(uint32(f|32-97) < 6) == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if base.B2i32(uint32(g-48) < 10)|base.B2i32(uint32(g|32-97) < 6) == 0 {
		goto a
	}
	A = 6
	B = 9
	N = int32(uint32(g)>>(uint(A)%32))*B + (g&15 | (int32(uint32(f)>>(uint(A)%32))*B+f)<<4)
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(N)
	C = c + 2
	k = j - 3
j:
	D = 1
	E = e + D
	if k != 0 {
		c = C + D
		e = E
		j = k
		goto i
	}
	l = E
	goto h
a:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	C = c
	k = z
	goto j
}
func Fn8068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var X, Y, y, z, i, A, B, Z, aa, ab, ac, j, ad, k, l, ae int32
	var af, b, C, c, d, ag, ah, ai, D, aj, E, ak, F, G, f, al int32
	var am, H, n, o, e, p, I, an, ao, ap, J, aq, K, ar, L, N int32
	var g, as, at, O, q, r, P, Q, h, R, au, s, t, u, S, T int32
	var U, v, V, w, x, W, av, aw, ax, ay, az int32
	_ = ay
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+8)))
	if X != 0 {
		goto a
	}
	switch l0 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	return
n:
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	W = *(*int32)(unsafe.Add(a, _consts[83]))
	if x == W {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l5)))
	aw = *(*int32)(unsafe.Add(a, _consts[84]))
	ax = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ay = Fn8069(m, av, 267, x, W-x, aw, ax, 0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
	goto a
m:
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = ad << 1 & 8
	l = 24
	ae = *(*int32)(unsafe.Add(a, uint32(j)+20))
	af = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = (k^l)*ae + k + af - l
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if C == 0 {
		goto b
	}
	switch C - 7 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
b:
	b = k - l + b
	goto o
l:
	if l1 == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = *(*int32)(unsafe.Add(a, _consts[85]))
	if y == 3 {
		goto r
	}
	z = l1
s:
	if l1 == 291 {
		goto t
	}
	i = l1
u:
	if 1 < uint32(y) {
		goto v
	}
	A = i
w:
	if l1 == 59 {
		goto x
	}
	B = i
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	aa = Fn8069(m, Y, B, l3, l4, l2, Z, 0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	if aa != 0 {
		goto a
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+8)) = uint8(ac)
	return
r:
	z = 395
	goto s
t:
	i = z
	goto u
v:
	A = 396
	goto w
x:
	B = A
	goto y
e:
	return
f:
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	au = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if au != l4 {
		goto b
	}
	s = 0
	if l4 == s {
		w = s
		goto g
	}
	t = R + 16
	u = l3
	S = l4
z:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if T == U {
		goto A
	}
	w = T - U
g:
	if w != 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	return
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = P + 48
	h = P + 32
	goto f
p:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if ag&4 != 0 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(E+(ak|d)<<2)))
	if F == -1 {
		n = d
		goto c
	}
	G = F
C:
	f = G + E
	al = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if al != d {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if am != 0 {
		goto h
	}
	o = f
i:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	p = 1
	I = 0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if an&4 != 0 {
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K+(ar|p)<<2)))
	if L == -1 {
		q = I
		goto d
	}
	N = L
E:
	g = N + K
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if as != p {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if at != 0 {
		goto j
	}
	r = g
k:
	Q = r
	h = o
	goto f
c:
	o = n
	goto i
B:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(d) < uint32(ah) {
		goto F
	}
G:
	o = 0
	goto i
F:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = ai + 0
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if aj != 0 {
		n = D
		goto c
	}
	goto G
H:
	n = d
	goto c
h:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if H != -1 {
		G = H
		goto C
	}
	goto H
d:
	r = q
	goto k
D:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(p) < uint32(ao) {
		goto I
	}
J:
	r = 0
	goto k
I:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	J = ap + 16
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if aq != 0 {
		q = J
		goto d
	}
	goto J
K:
	q = I
	goto d
j:
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if O != -1 {
		N = O
		goto E
	}
	goto K
A:
	v = 1
	V = S - v
	if V != 0 {
		t = t + v
		u = u + v
		S = V
		goto z
	}
	w = s
	goto g
}
func Fn8573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var D, P, aA, aB, aC, q, aD, b, i, c, E, Q, R, aE, r, j int32
	var S, s, T, U, V, F, W, g, d, k, G, X, H, Y, aF, t int32
	var l, Z, u, aa, ab, ac, I, ad, h, e, v, ae, J, af, aG, w int32
	var n, ag, x, ah, ai, aj, K, ak, f, y, al, L, am, aH, z, o int32
	var an, A, ao, ap, aq, N, ar, B, p, aI, as, C, aJ, aK, at, au int32
	var aL, aM, aN, av, aw, aO, aP, aQ, ax, ay, aR, aS, aT, az, aU, O int32
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if uint32(l7) <= 19 {
		P = *(*int32)(unsafe.Add(a, uint32(l2)+128))
		aA = *(*int32)(unsafe.Add(a, uint32(P)+556))
		aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
		m.T0[aB].(func(*base.Module, int32, int32, int32, int32))(m, P, 2027, 9210829, 8836477)
		a = m.M
		aC = m.ExcPending
		if aC != 0 {
			return 0
		}
		return 0
	}
	if l4 == 0 {
		O = D
	} else {
		if l5 == 0 {
			O = D
		} else {
			q = Fn28044(m, 33)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l1))) = 32
			aD = m.G0
			b = aD - 176
			m.G0 = b
			i = b + 72
			*(*int64)(unsafe.Add(a, uint32(i)+32)) = 0
			*(*int64)(unsafe.Add(a, uint32(i)+24)) = 6620516960021240235
			*(*int64)(unsafe.Add(a, uint32(i)+16)) = -7276294671082564993
			*(*int64)(unsafe.Add(a, uint32(i)+8)) = -6534734903820487822
			*(*int64)(unsafe.Add(a, uint32(i))) = -4942790177982912921
			c = b + 72
			E = *(*int32)(unsafe.Add(a, uint32(c)+32))
			Q = 3
			R = E + l5<<(uint(Q)%32)
			*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
			aE = *(*int32)(unsafe.Add(a, uint32(c)+36))
			*(*int32)(unsafe.Add(a, uint32(c)+36)) = aE + base.B2i32(uint32(R) < uint32(E)) + int32(uint32(l5)>>29)
			r = int32(uint32(E)>>(uint(Q)%32)) & 63
			j = 64 - r
			if uint32(j) <= uint32(l5) {
				S = b + 112
				if j != 0 {
					base.MemoryCopy(m, S+r, l4, j)
				} else {
				}
				Fn2244(m, c, S)
				a = m.M
				if uint32(r^127) < uint32(l5) {
					s = j
					for {
						Fn2244(m, c, l4+s)
						a = m.M
						T = s - -64
						if uint32(s+127) < uint32(l5) {
							s = T
							continue
						}
						break
						break
					}
					U = T
				} else {
					U = j
				}
				V = 0
				F = U
			} else {
				V = r
				F = 0
			}
			W = l5 - F
			if W != 0 {
				base.MemoryCopy(m, c+V+40, l4+F, W)
			} else {
			}
			g = b + 72
			Fn2245(m, b+32, g)
			a = m.M
			*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
			*(*int64)(unsafe.Add(a, uint32(g)+24)) = 6620516960021240235
			*(*int64)(unsafe.Add(a, uint32(g)+16)) = -7276294671082564993
			*(*int64)(unsafe.Add(a, uint32(g)+8)) = -6534734903820487822
			*(*int64)(unsafe.Add(a, uint32(g))) = -4942790177982912921
			d = b + 72
			k = 32
			G = b + k
			X = 0
			H = *(*int32)(unsafe.Add(a, uint32(d)+32))
			Y = H + 256
			*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
			aF = *(*int32)(unsafe.Add(a, uint32(d)+36))
			*(*int32)(unsafe.Add(a, uint32(d)+36)) = aF + base.B2i32(uint32(Y) < uint32(H)) + X
			t = int32(uint32(H)>>3) & 63
			l = 64 - t
			if uint32(l) <= uint32(k) {
				Z = b + 112
				if l != 0 {
					base.MemoryCopy(m, Z+t, G, l)
				} else {
				}
				Fn2244(m, d, Z)
				a = m.M
				if uint32(t^127) < uint32(k) {
					u = l
					for {
						Fn2244(m, d, G+u)
						a = m.M
						aa = u - -64
						if uint32(u+127) < uint32(k) {
							u = aa
							continue
						}
						break
						break
					}
					ab = aa
				} else {
					ab = l
				}
				ac = 0
				I = ab
			} else {
				ac = t
				I = X
			}
			ad = k - I
			if ad != 0 {
				base.MemoryCopy(m, d+ac+40, G+I, ad)
			} else {
			}
			h = b + 72
			Fn2245(m, b, h)
			a = m.M
			*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
			*(*int64)(unsafe.Add(a, uint32(h)+24)) = 6620516960021240235
			*(*int64)(unsafe.Add(a, uint32(h)+16)) = -7276294671082564993
			*(*int64)(unsafe.Add(a, uint32(h)+8)) = -6534734903820487822
			*(*int64)(unsafe.Add(a, uint32(h))) = -4942790177982912921
			e = b + 72
			v = 32
			ae = 0
			J = *(*int32)(unsafe.Add(a, uint32(e)+32))
			af = J + 256
			*(*int32)(unsafe.Add(a, uint32(e)+32)) = af
			aG = *(*int32)(unsafe.Add(a, uint32(e)+36))
			*(*int32)(unsafe.Add(a, uint32(e)+36)) = aG + base.B2i32(uint32(af) < uint32(J)) + ae
			w = int32(uint32(J)>>3) & 63
			n = 64 - w
			if uint32(n) <= uint32(v) {
				ag = b + 112
				if n != 0 {
					base.MemoryCopy(m, ag+w, b, n)
				} else {
				}
				Fn2244(m, e, ag)
				a = m.M
				if uint32(w^127) < uint32(v) {
					x = n
					for {
						Fn2244(m, e, b+x)
						a = m.M
						ah = x - -64
						if uint32(x+127) < uint32(v) {
							x = ah
							continue
						}
						break
						break
					}
					ai = ah
				} else {
					ai = n
				}
				aj = 0
				K = ai
			} else {
				aj = w
				K = ae
			}
			ak = v - K
			if ak != 0 {
				base.MemoryCopy(m, e+aj+40, b+K, ak)
			} else {
			}
			f = b + 72
			y = 20
			al = 0
			L = *(*int32)(unsafe.Add(a, uint32(f)+32))
			am = L + 160
			*(*int32)(unsafe.Add(a, uint32(f)+32)) = am
			aH = *(*int32)(unsafe.Add(a, uint32(f)+36))
			*(*int32)(unsafe.Add(a, uint32(f)+36)) = aH + base.B2i32(uint32(am) < uint32(L)) + al
			z = int32(uint32(L)>>3) & 63
			o = 64 - z
			if uint32(o) <= uint32(y) {
				an = b + 112
				if o != 0 {
					base.MemoryCopy(m, an+z, l6, o)
				} else {
				}
				Fn2244(m, f, an)
				a = m.M
				if uint32(z^127) < uint32(y) {
					A = o
					for {
						Fn2244(m, f, l6+A)
						a = m.M
						ao = A - -64
						if uint32(A+127) < uint32(y) {
							A = ao
							continue
						}
						break
						break
					}
					ap = ao
				} else {
					ap = o
				}
				aq = 0
				N = ap
			} else {
				aq = z
				N = al
			}
			ar = y - N
			if ar != 0 {
				base.MemoryCopy(m, f+aq+40, l6+N, ar)
			} else {
			}
			Fn2245(m, q, b+72)
			a = m.M
			B = 0
			for {
				p = q + B
				aI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
				as = 32
				C = b + as + B
				aJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
				aK = aI ^ aJ
				*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(aK)
				at = 1
				au = p + at
				aL = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
				aM = int32(*(*uint8)(unsafe.Add(a, uint32(C+at))))
				aN = aL ^ aM
				*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(aN)
				av = 2
				aw = p + av
				aO = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
				aP = int32(*(*uint8)(unsafe.Add(a, uint32(C+av))))
				aQ = aO ^ aP
				*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(aQ)
				ax = 3
				ay = p + ax
				aR = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
				aS = int32(*(*uint8)(unsafe.Add(a, uint32(C+ax))))
				aT = aR ^ aS
				*(*uint8)(unsafe.Add(a, uint32(ay))) = uint8(aT)
				az = B + 4
				if az != as {
					B = az
					continue
				}
				break
				break
			}
			m.G0 = b + 176
			aU = 0
			*(*uint8)(unsafe.Add(a, uint32(q)+32)) = uint8(aU)
			O = q
		}
	}
	return O
}
func Fn8601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, c, b, s, t, u, e, g, v, w, x, y, h, z, A, B int32
	var C, i, D, E, F, G, H, I, J, j, K, L, N, d, O, k int32
	var P, Q, R, S, T, U, V, l, W, X, Y, Z, n, aa, o, p int32
	var q, ab, f int32
	_, _ = B, U
	r = l3
	c = m.G0
	b = c + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	m.T0[t].(func(*base.Module, int32))(m, c+-52)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1073741824
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l1
	e = 0
	if l1&2048 == e {
		d = e
		goto b
	}
	if l2&2048 == 0 {
		goto c
	}
	if l1&1073741824 != 0 {
		goto f
	}
	g = int32(uint32(l1)>>5) & 2
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, c+-52)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+96))
	B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, h, 21, c+-56)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+104))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 1 {
		d = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	I = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.T0[I].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	K = *(*int32)(unsafe.Add(a, uint32(j)+556))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.T0[L].(func(*base.Module, int32, int32, int32, int32))(m, j, 2002, 9210829, 9079992)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = 1
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if k != 0 {
		p = k
		q = d
		goto d
	}
	f = d
e:
	m.G0 = b - -64
	return f
a:
	return 0
d:
	m.T0[p].(func(*base.Module, int32))(m, c+-52)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	f = q
	goto e
c:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32, int32))(m, l0+692, 6)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	T = *(*int32)(unsafe.Add(a, uint32(S)+180))
	U = m.T0[T].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	W = *(*int32)(unsafe.Add(a, _consts[86]))
	X = *(*int32)(unsafe.Add(a, uint32(l)+556))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+4))
	m.T0[Y].(func(*base.Module, int32, int32, int32, int32))(m, l, 2006, 9210829, W)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	n = 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	o = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if o == 0 {
		f = n
		goto e
	}
	p = o
	q = n
	goto d
f:
	g = 1
	goto g
}
func Fn8755(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, p, b, d, q, r, s, t, u, v, i, w, j, x, y int32
	var z, A, e, k, B, C, D, l, f, E, g, F, h, G, H, I int32
	var J, K, n, L int32
	var N, O int64
	_ = H
	c = 0
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < c {
		goto g
	}
	if l0 == 0 {
		e = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		e = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q == 0 {
		e = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 3 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+645)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+696))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	i = m.T0[v].(func(*base.Module, int32) int32)(m, d+692)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if t == 0 {
		goto h
	}
	if i == 1 {
		goto f
	}
c:
	j = *(*int32)(unsafe.Add(a, uint32(d)+128))
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	y = *(*int32)(unsafe.Add(a, uint32(j)+556))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, j, 2014, 9210829, x)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	e = 0
a:
	n = e
i:
	L = m.G0
	m.G0 = L + 32
	return n
g:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	B = *(*int32)(unsafe.Add(a, uint32(k)+556))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.T0[C].(func(*base.Module, int32))(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if l != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[89]))
	if f == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 29 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(f)+240))
	*(*int64)(unsafe.Add(a, uint32(f)+240)) = N + 1
d:
	if l == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+780))
	if g == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F == 29 {
		goto e
	}
	O = *(*int64)(unsafe.Add(a, uint32(g)+240))
	*(*int64)(unsafe.Add(a, uint32(g)+240)) = O + 1
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G = *(*int32)(unsafe.Add(a, uint32(h)+40))
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, h, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+645)))
	if J == 1 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 4
	n = h
	goto i
b:
	return 0
h:
	if i != 4 {
		goto c
	}
	goto f
j:
	K = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(K))) = 6942
	goto k
}
func Fn8805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, h, i, r, s, t, j, k, d, u, e, v, b, w, x int32
	var f, y, z, l, g, A, n, B, C, c, D, E, F, G, H, o int32
	var I, J, K, L int32
	var N, O int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(h)+128))
	r = *(*int32)(unsafe.Add(a, uint32(i)+556))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.T0[s].(func(*base.Module, int32))(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if l1 != 0 {
		goto d
	}
	j = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	e = u<<2 - -64
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b = m.T0[v].(func(*base.Module, int32, int32) int32)(m, d, e)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	x = *(*int32)(unsafe.Add(a, _consts[91]))
	f = m.T0[x].(func(*base.Module) int32)(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	if l1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6998
	g = k << 2
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = m.T0[A].(func(*base.Module, int32, int32) int32)(m, d, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, n, int32(0), g)
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	C = *(*int32)(unsafe.Add(a, _consts[92]))
	c = m.T0[C].(func(*base.Module, int32) int32)(m, 604)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	F = *(*int32)(unsafe.Add(a, uint32(E)+44))
	m.T0[F].(func(*base.Module, int32))(m, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(base.B2i32(l1 != 0))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = c
	I = *(*int32)(unsafe.Add(a, uint32(o)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = K
	L = m.G0
	m.G0 = L + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	j = 3
	goto e
f:
	base.MemoryFill(m, b, int32(0), e)
	goto g
h:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 6997
	goto b
}
func Fn9033(m *base.Module, l0 int32) {
	a := m.M
	var p, c, q, g, h, i, r, d, e, j, s, b, t, u, v, w int32
	var x, y, z, A, k, B, C, D, E, F, G, H, I, J, K, L int32
	var l, N, O, P, Q, R, S, T, U, V, W, X, f, n, o, Y int32
	_, _, _, _, _, _, _, _, _, _ = x, z, C, E, H, K, O, Q, T, W
	p = m.G0
	c = p - 16
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	g = 0
f:
	h = *(*int32)(unsafe.Add(a, _consts[70]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = r
	e = 1
	j = i * 24
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if s == 0 {
		f = e
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if t != g {
		f = e
		goto c
	}
	if e&1 != 0 {
		goto h
	}
i:
	w = *(*int32)(unsafe.Add(a, _consts[93]))
	if w == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = Fn8990(m, l+16, N)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn8990(m, 9296730, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn9034(m, b, 2)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn8990(m, 9296730, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	Fn9034(m, b, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn8990(m, 9356698, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
d:
	f = 0
c:
	n = 24
	o = j - n
	if o != 0 {
		d = d + n
		e = f
		j = o
		goto g
	}
	if f&1 != 0 {
		goto b
	}
	Fn7604(m)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	g = q
	goto f
h:
	Fn7601(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8785118
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8785131
	*(*int32)(unsafe.Add(a, uint32(c))) = 8776567
	Fn7602(m, 3, c)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto i
	}
a:
	return
j:
	x = Fn8990(m, 9139992, 4)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn8990(m, 9156388, 14)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(k)+12))
	C = Fn8990(m, k+16, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn8990(m, 9156238, 19)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn9034(m, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn8990(m, 9156238, 19)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9034(m, b, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn8990(m, 9330308, 11)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9098(m *base.Module) {
	a := m.M
	var l, d, n, o, p, q, e, c, r, s, t, f, u, g, v, h int32
	var w, i, x, b, y, z, j, A, k, B, C int32
	var D int64
	_, _ = s, B
	l = m.G0
	d = l - 16384
	m.G0 = d
	Fn11524(m, 25636416)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[94]))
	if o != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, _consts[95]))
	if p == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if q&1 != 0 {
		goto b
	}
g:
	e = *(*int32)(unsafe.Add(a, _consts[97]))
	if e == 0 {
		goto b
	}
	c = m.T0[e].(func(*base.Module, int32, int32) int32)(m, d, 16384)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(t)
b:
	f = *(*int32)(unsafe.Add(a, _consts[98]))
	if f != 0 {
		goto j
	}
k:
	g = *(*int32)(unsafe.Add(a, _consts[99]))
	if g != 0 {
		goto l
	}
m:
	h = *(*int32)(unsafe.Add(a, _consts[100]))
	if h != 0 {
		goto n
	}
o:
	i = *(*int32)(unsafe.Add(a, _consts[101]))
	if i != 0 {
		goto p
	}
q:
	b = *(*int32)(unsafe.Add(a, _consts[102]))
	if b != 0 {
		goto r
	}
s:
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if k != 0 {
		goto t
	}
c:
	m.G0 = d + 16384
	return
a:
	return
e:
	*(*int32)(unsafe.Add(a, _consts[94])) = 0
	goto f
u:
	if c == 16384 {
		goto g
	}
	goto b
h:
	s = 25636464
	D = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, _consts[104])) = D + base.I64_extend_i32_u(c)
	if 16383 < uint32(c) {
		goto u
	}
	goto i
j:
	Fn9443(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = 0
	goto k
l:
	Fn9443(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[99])) = 0
	goto m
n:
	Fn9443(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = 0
	goto o
p:
	Fn9443(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[101])) = 0
	goto q
r:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if y&64 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto d
	}
	Fn9443(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, _consts[102])) = 0
	goto s
t:
	B = m.T0[k].(func(*base.Module) int32)(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9150(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, i, e, j, c, k, l, r, s, t, u, v, w, x, b, y int32
	var n, z, A, B, C, D, f, g, o, h, E, p, F, G, H, I int32
	var J int32
	var q, K, L int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	c = e
b:
	if c == 0 {
		goto f
	}
	l = c
g:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if r != 1 {
		goto c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if s == 0 {
		goto c
	}
	return l0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	c = i
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto h
	}
	l = k
	goto g
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if t == 1 {
		goto i
	}
	w = Fn9465(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = w
j:
	q = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	n = base.I32_wrap_i64(q)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	if z == 1 {
		goto k
	}
	C = Fn9490(m, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	f = C
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if o != 0 {
		goto m
	}
n:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	E = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	p = E - h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	if p == 0 {
		goto o
	}
p:
	return b
i:
	u = Fn9441(m, 28)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto j
	}
a:
	return 0
k:
	A = Fn9441(m, n)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = A
	goto l
m:
	base.MemoryCopy(m, f, g, o)
	goto n
o:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if F != 1 {
		goto d
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if G == 1 {
		goto q
	}
	Fn9443(m, g)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if I == 1 {
		goto r
	}
	Fn9443(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	Fn28045(m, g)
	a = m.M
	goto d
r:
	Fn28045(m, l0)
	a = m.M
	return b
}
func Fn9222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, r, s, t, c, u, d, v, w, x, i, y, j, k int32
	var z, A, B, l, C, n, D, f, o, E, p, F, G, H, I, J int32
	var e, K, L, N, O, q, P int32
	var Q, R, S int64
	g = m.G0
	b = g + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	h = Fn11853(m, 0, l4, l5)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l0 != 0 {
		goto b
	}
	c = 9002701
c:
	if l2&8 != 0 {
		goto d
	}
	d = Fn9498(m, 1, 28)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	if c != 0 {
		goto e
	}
	i = 0
f:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = *(*int32)(unsafe.Add(a, _consts[105]))
	if j != 0 {
		goto g
	}
	k = Fn9467(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = k
	Fn11260(m, k, 8, 7239, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[105]))
	l = B
h:
	C = Fn28022(m, c)
	a = m.M
	n = Fn11258(m, l, c, C)
	a = m.M
	if n != 0 {
		goto i
	}
	f = g + -48
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 7240
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	E = Fn28022(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[105]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if F&128 != 0 {
		goto j
	}
	I = Fn9465(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = I
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	L = Fn11300(m, p, c, E, g+-16)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(L)))
	q = O
l:
	Fn11522(m, q, g+-20)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
m:
	m.G0 = b - -64
	return
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	c = t
	goto c
d:
	Fn9218(m, c, l1, 0, 2, 1, l3, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto m
e:
	w = Fn9499(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = w
	goto f
g:
	l = j
	goto h
i:
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	q = D
	goto l
j:
	G = Fn9441(m, 28)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	e = G
	goto k
}
func Fn9387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, Y, Z, aa, ab, ac, u, ad, ae, af, ag, ah, ai, C, l, D int32
	var aj, ak, v, al, E, h, am, an, ao, ap, aq, ar, as, F, i, G int32
	var H, at, w, I, au, av, f, J, e, aw, ax, ay, az, K, j, d int32
	var aA, aB, aC, aD, aE, L, aF, N, O, aG, aH, k, n, P, aI, o int32
	var aJ, Q, aK, aL, aM, aN, g, R, S, aO, aP, x, y, aQ, T, z int32
	var U, p, q, aR, V, aS, aT, W, A, X, B, r, s, aU, aV, t int32
	var aW, b int32
	_, _ = aC, aO
	c = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+25)))
	if Y != 1 {
		b = c
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+26)))
	switch Z {
	case 0:
		goto n
	case 1:
		goto o
	default:
		b = c
	}
a:
	return b
d:
	if e == 0 {
		b = c
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if aw&2 != 0 {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	az = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = ay + az<<4
q:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(a, uint32(K)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if aA&8 == 0 {
		goto i
	}
	if j != 0 {
		goto r
	}
s:
	aC = 25638380
	aD = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = j
	aE = m.G0
	L = aE - 16
	m.G0 = L
	aF = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if aF != 0 {
		goto t
	}
u:
	O = 0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aG != 0 {
		g = O
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH == 0 {
		g = O
		goto c
	}
	g = -1
c:
	m.G0 = L + 16
	*(*int32)(unsafe.Add(a, _consts[106])) = aD
	if 2 <= uint32(g+1) {
		t = g
		goto e
	}
	b = c
	goto a
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if af&2 != 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = ah + ai<<4
w:
	l = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if l0 == 0 {
		goto j
	}
	D = Fn11331(m, l0+204, l)
	a = m.M
	if D == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	J = aj
x:
	e = J
	goto d
n:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if aa&16 != 0 {
		b = c
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch ab&15 - 1 {
	case 0, 2:
		goto y
	case 1:
	default:
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if u == 0 {
		b = c
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if ad&8 == 0 {
		b = c
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e = ae
	goto d
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = ac
	goto d
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = ag
	goto w
j:
	ak = *(*int32)(unsafe.Add(a, _consts[107]))
	v = Fn11331(m, ak, l)
	a = m.M
	if v == 0 {
		goto f
	}
	if l1 != 0 {
		goto z
	}
	E = 0
A:
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if am&4 != 0 {
		goto B
	}
C:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if as != 2 {
		f = h
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+320))
	if F == 0 {
		goto f
	}
	if F == E {
		f = h
		goto b
	}
f:
	i = 0
	if l1 == i {
		f = i
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if G == 0 {
		f = i
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	at = *(*int32)(unsafe.Add(a, uint32(H)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if at != w {
		f = i
		goto b
	}
	I = 16
	au = Fn11678(m, H+I, w, l+I, w)
	a = m.M
	if au != 0 {
		f = i
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = av
b:
	J = f
	goto x
z:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	E = al
	goto A
B:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if an&16 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[109]))
	ap = *(*int32)(unsafe.Add(a, _consts[110]))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ar = base.I32_div_s(v-aq, int32(24))
	if uint32(ar) < uint32(ao) {
		f = h
		goto b
	}
	goto C
p:
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = ax
	goto q
e:
	aW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = aW << 27 >> 31 & t
	goto a
i:
	R = e + 88
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if S == 0 {
		goto D
	}
	x = S
E:
	y = *(*int32)(unsafe.Add(a, uint32(R)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	T = *(*int32)(unsafe.Add(a, uint32(y+(aQ|x)<<2)))
	if T == -1 {
		goto F
	}
	z = T + y
	U = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if U == d {
		B = z
		goto k
	}
	p = z
	q = U
G:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aR != x {
		goto g
	}
	if q == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if V != aS {
		goto g
	}
	aT = Fn28009(m, q+16, d+16, V)
	a = m.M
	if aT == 0 {
		B = p
		goto k
	}
g:
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if W == -1 {
		goto H
	}
	A = W + y
	X = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if X != d {
		p = A
		q = X
		goto G
	}
	B = A
k:
	r = B
l:
	if r == 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if aU == j {
		t = s
		goto e
	}
	if j != 0 {
		b = c
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if aV&1 == 0 {
		b = c
		goto a
	}
	t = s
	goto e
r:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if aB&8 == 0 {
		goto i
	}
	goto s
I:
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	n = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if n&14 == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[106]))
	if P == 0 {
		goto J
	}
	o = P
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aJ == o {
		goto h
	}
	if n&8 != 0 {
		goto L
	}
M:
	if n&4 != 0 {
		goto N
	}
	aL = *(*int32)(unsafe.Add(a, uint32(k)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	aN = Fn11551(m, aM, o)
	a = m.M
	if aN == 0 {
		goto m
	}
h:
	g = k
	goto c
t:
	N = Fn11331(m, e+88, d)
	a = m.M
	if N != 0 {
		goto I
	}
	goto u
m:
	g = -1
	goto c
J:
	aI = Fn10033(m)
	a = m.M
	o = aI
	goto K
L:
	Q = Fn11550(m, o, e, d)
	a = m.M
	if Q != 0 {
		goto O
	}
	if n&1 != 0 {
		goto h
	}
	goto M
O:
	g = Q
	goto c
N:
	aK = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if aK != e {
		g = 0
		goto c
	}
	goto m
D:
	aO = Fn11774(m, d)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = aP
	goto E
F:
	r = 0
	goto l
H:
	r = 0
	goto l
}
func Fn9512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, b, d, f, q, D, E, F, r, G, s, H, t, u, g int32
	var I, J, v, j, h, K, k, i, l, n, e, L, w, N, O, P int32
	var x, Q, R, S, T, o, y, U, V, W, X, z, p, Y, Z int32
	var A, B int64
	_ = V
	C = m.G0
	c = C - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[77]))
	if l0 != 0 {
		goto h
	}
	k = 0
	i = 0
i:
	if uint32(l1) <= uint32(i) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+148))
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	e = l1 - i
	if base.B2i32(uint32(n) <= uint32(l))&base.B2i32(uint32(e) <= uint32(l-n)) != 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	if base.B2i32(uint32(L-n) < uint32(e))&base.B2i32(w&1 == 0) != 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, _consts[111]))
	if N != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn9447(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+164)))
	x = P
l:
	if x == 0 {
		goto d
	}
	p = 0
e:
	m.G0 = c + 32
	return p
m:
	Fn9450(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9449(m, b, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if k != 0 {
		goto n
	}
o:
	o = Fn28047(m, l0, l1)
	a = m.M
	if o != 0 {
		goto p
	}
	y = l1
q:
	if y != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	U = *(*int32)(unsafe.Add(a, uint32(b)+228))
	V = Fn11307(m, U, int32(uint32(o)>>3), c+16)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = X + (l1 - i)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	p = o
	goto e
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+228))
	f = int32(uint32(l0) >> 3)
	q = 0
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if D&4 != 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s+(H|f)<<2)))
	if t == -1 {
		j = q
		goto c
	}
	u = t
s:
	g = u + s
	I = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if I != f {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if J != 0 {
		goto f
	}
	h = g
g:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	k = h
	i = K
	goto i
c:
	h = j
	goto g
r:
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(f) < uint32(E) {
		goto t
	}
u:
	h = 0
	goto g
t:
	F = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = F + f<<4
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if G != 0 {
		j = r
		goto c
	}
	goto u
v:
	j = q
	goto c
f:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v != -1 {
		u = v
		goto s
	}
	goto v
d:
	A = *(*int64)(unsafe.Add(a, uint32(b)+240))
	if A == 0 {
		goto b
	}
	B = A - 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = B
	if B != 0 {
		goto b
	}
	Q = Fn9448(m, b, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto b
	}
	p = 0
	goto e
k:
	x = w
	goto l
a:
	return 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn11315(m, S, k)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto o
p:
	y = 0
	goto q
}
func Fn9549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, h, o, E, i, F, p, G, H, I, J, j, k, q, K int32
	var e, L, f, l, n, N, r, O, P, Q, R, g, S, T, s, U int32
	var c, t, u, d, V, v, w, x, y, W, z, X, A, Y, B, Z int32
	var C, aa, ab int32
	var ac int64
	D = m.G0
	b = D - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[112]))
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if E != 1 {
		goto g
	}
	k = o
h:
	q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	K = *(*int32)(unsafe.Add(a, uint32(k)+28))
	e = Fn10026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[112]))
	if l == f {
		c = f
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if N == 1 {
		g = n
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r)+24)))
	if O&252 != 204 {
		g = n
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[113]))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+16))
	R = *(*int32)(unsafe.Add(a, uint32(P+Q<<2)))
	g = R
e:
	if l1 == 0 {
		c = f
		goto b
	}
	if g == 0 {
		c = f
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if uint32(S) < uint32(l1) {
		c = f
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+28))
	s = 20
	U = *(*int32)(unsafe.Add(a, uint32(T+l1*s-s)))
	c = U + 16
b:
	t = l1 - 1
	if uint32(t) < uint32(q) {
		goto i
	}
	u = q
j:
	ac = *(*int64)(unsafe.Add(a, uint32(K+u*20)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	d = Fn9856(m, b+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	v = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	if d != 0 {
		goto m
	}
	w = l0
n:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = w
	if c != 0 {
		goto o
	}
	x = 9357320
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if c != 0 {
		goto q
	}
	y = 9357320
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11872(m, 8192, 8911253, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if z&64 != 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	A = X - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto d
	}
	if z&128 != 0 {
		goto s
	}
	Fn9443(m, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
d:
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B&64 != 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	C = Z - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	if B&128 != 0 {
		goto t
	}
	Fn9443(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, _consts[7]))
	m.G0 = b + 32
	return base.B2i32(ab == 0)
g:
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if F == 1 {
		j = i
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(p)+24)))
	if G&252 != 204 {
		j = i
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[113]))
	I = *(*int32)(unsafe.Add(a, uint32(p)+16))
	J = *(*int32)(unsafe.Add(a, uint32(H+I<<2)))
	j = J
f:
	k = j
	goto h
a:
	return 0
i:
	u = t
	goto j
k:
	v = 9260179
	goto l
m:
	w = d + 16
	goto n
o:
	x = c
	goto p
q:
	y = 9273926
	goto r
s:
	Fn28045(m, e)
	a = m.M
	goto d
t:
	Fn28045(m, d)
	a = m.M
	goto c
}
func Fn9790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, h, q, c, r, s, d, i, t, u, e, j, k, v int32
	var w, x, f, y, l, z, A, B, C, n, D, g, E int32
	_ = A
	o = m.G0
	b = o - 80
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if p != 1 {
		goto e
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 1 {
		goto f
	}
	i = l0 + 48
	t = Fn9633(m, i, b+32, b+12, b+8)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto g
	}
	j = 9
h:
	if e != 0 {
		goto i
	}
	k = 13
j:
	Fn9530(m, j, 1, e, k, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
e:
	h = 1
	Fn9529(m, h, h)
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
		goto b
	}
a:
	return
c:
	Fn9628(m, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[114])))
	if x == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	y = *(*int32)(unsafe.Add(a, _consts[116]))
	l = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if l&65280 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
d:
	A = Fn11755(m, 25638632, 25638584)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C == 0 {
		goto k
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, _consts[114])) = n
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, _consts[116])) = D
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, _consts[115])) = g
	if n&65280 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = E + 1
	goto b
f:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	goto c
g:
	j = 11
	goto h
i:
	k = 0
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[114])) = 0
	goto b
}
func Fn9816(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, C, d, D, c, b, E, F, G, H, e, I, q, J, j, k int32
	var r, s, t, f, u, g, v, K, l, L, N, O, w, x, P, Q int32
	var h, R, i, y, z, A, S, T, B, U, V, W, n, o, X int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p&-2 != 2 {
		goto e
	}
	c = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[117]))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if E == 8 {
		goto f
	}
	l = b
g:
	if l == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9530(m, 3, 1, N+16, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
e:
	Fn9529(m, 2, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		return
	}
a:
	return
b:
	w = l0 - -64
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if x != 8 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	h = Q
j:
	if p == 2 {
		goto k
	}
	i = l0 + 80
	y = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if z != 8 {
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	n = W
	o = y
d:
	Fn9817(m, l1, c, h, n, o)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	return
f:
	F = *(*int32)(unsafe.Add(a, _consts[118]))
	G = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if b == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if e == b {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if I&1 != 0 {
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
	K = *(*int32)(unsafe.Add(a, _consts[117]))
	l = K
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if q == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+288))
	j = J
	k = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(r == b)
	if r == b {
		g = s
		goto c
	}
	if k != 0 {
		j = j + 4
		k = k - 1
		goto q
	}
	g = s
	goto c
p:
	v = 0
	goto o
h:
	Fn9530(m, 9, 1, 0, 18, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
i:
	if x == 1 {
		h = 0
		goto j
	}
	Fn9530(m, 9, 2, 0, 19, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
k:
	Fn9817(m, l1, c, h, 0, G)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return
l:
	A = 0
	switch z - 1 {
	case 0:
		n = A
		o = y
		goto d
	default:
	case 5:
		goto r
	}
	B = Fn9547(m, i, 3)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if B != 0 {
		n = A
		o = B
		goto d
	}
	Fn9530(m, 9, 3, 0, 35, i)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	return
r:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn9817(m, l1, c, h, 0, S)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, B, k, s, C, D, e, E, F, G, H, I, J, K, b int32
	var t, u, L, N, l, n, O, v, o, w, f, g, P, x, Q, R int32
	var y, p, z, q, h, i, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, j, ae, af, ag, A, ah, c int32
	var ai, aj, ak int64
	_ = L
	r = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if B != 64 {
		c = r
		goto c
	}
	k = d + 8
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if C == 6 {
		goto h
	}
	H = Fn11655(m, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = m.T0[s].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	b = J
e:
	t = *(*int32)(unsafe.Add(a, _consts[120]))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto i
	}
	l = u
j:
	n = *(*int32)(unsafe.Add(a, uint32(t)+16))
	O = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = *(*int32)(unsafe.Add(a, uint32(n+(O|l)<<2)))
	if v == -1 {
		goto k
	}
	o = v + n
	w = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if w == b {
		q = o
		goto f
	}
	f = o
	g = w
l:
	P = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if P != l {
		goto d
	}
	if g == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != Q {
		goto d
	}
	R = Fn28009(m, g+16, b+16, x)
	a = m.M
	if R == 0 {
		q = f
		goto f
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if y == -1 {
		goto m
	}
	p = y + n
	z = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if z != b {
		f = p
		g = z
		goto l
	}
	q = p
f:
	h = q
g:
	if h != 0 {
		goto n
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if X != 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y != 20 {
		goto b
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aj = *(*int64)(unsafe.Add(a, uint32(b+24)))
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(b+32))))
	if ai^8315178041243628648|(aj^7307195284741582704)|(ak^1919247457) != 0 {
		goto b
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
b:
	ab = 8
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ab)
	ac = Fn9901(m, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	j = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if ae == 6 {
		c = j
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if af&64 != 0 {
		c = j
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	A = ag - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		c = j
		goto c
	}
	Fn9443(m, b)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	c = j
c:
	return c
h:
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	e = m.T0[s].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if F&64 == 0 {
		b = e
		goto e
	}
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(G)
	b = e
	goto e
a:
	return 0
i:
	L = Fn11774(m, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = N
	goto j
k:
	h = 0
	goto g
m:
	h = 0
	goto g
n:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if S != 1 {
		c = r
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+9)) = uint8(V)
	return -1
p:
	aa = 1
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(aa)
	goto b
o:
	Fn11872(m, 8192, 8946359, 0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, i, t, u, v, w, d, b, e, x, j, y, k, z int32
	var A, B, C, l, D, n, E, F, o, p, G, H, I, q, r, J int32
	var s, K, L, f int32
	_, _ = E, H
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = l0 + c
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if h != t {
		goto f
	}
	if uint32(h) < 4 {
		goto g
	}
	u = Fn11691(m, g, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = w
	b = u
b:
	e = l0 + d
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if x == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	k = y - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	if B != 0 {
		goto h
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if l != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	E = 25493620
	F = *(*int32)(unsafe.Add(a, _consts[122]))
	o = F - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if o == 0 {
		goto k
	}
l:
	G = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if G == 1 {
		s = p
		goto d
	}
	f = p
e:
	return f
f:
	d = c
	b = 0
	goto b
g:
	d = c
	b = 1
	goto b
a:
	return 0
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C
d:
	K = Fn10127(m, l0, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = K
	goto e
m:
	if b == 0 {
		goto n
	}
	H = 25493620
	I = *(*int32)(unsafe.Add(a, _consts[122]))
	q = I - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if q == 0 {
		goto o
	}
p:
	J = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if J != 1 {
		f = r
		goto e
	}
	s = r
	goto d
i:
	if l == 34 {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	n = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+D)+8)) = n
	return l1 + 28
q:
	n = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, c, o, p, A, B, C, q, D, E, d, e, F, G, f int32
	var H, r, g, h, i, s, t, u, j, v, k, I, J, K, L, N int32
	var O, w, x, P, Q, R, y int32
	var S, T, U, V, l, n float64
	_ = N
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != C {
		goto a
	}
b:
	return l1 + 56
f:
	return y
a:
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[122]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if P != 1 {
		y = x
		goto f
	}
	Q = Fn10127(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	return Q
l:
	K = Fn11716(m, d, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K != 0 {
		goto b
	}
	goto a
c:
	I = Fn10224(m, l0, l1, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	y = I
	goto f
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != H {
		goto a
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + r
	i = e + r
	s = f
p:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto q
	}
	k = t - u
g:
	if k == 0 {
		goto b
	}
	goto a
e:
	if base.F64_eq(n, l) != 0 {
		goto b
	}
	goto a
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	l = U
	n = V
	goto e
h:
	switch o - 5 {
	case 0:
		goto r
	case 1:
		goto m
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(A)
	n = S
	goto e
s:
	if q != 4 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	n = base.F64_convert_i32_s(D)
	goto e
n:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto l
	}
	goto o
q:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto p
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, c, o, p, A, B, C, q, D, E, d, e, F, G, f int32
	var H, r, g, h, i, s, t, u, j, v, k, I, J, K, L, N int32
	var O, w, x, P, Q, R, y int32
	var S, T, U, V, l, n float64
	_ = N
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if B != C {
		goto a
	}
b:
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[122]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if P != 1 {
		y = x
		goto f
	}
	Q = Fn10127(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	return Q
f:
	return y
c:
	K = Fn10224(m, l0, l1, c, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	y = K
	goto f
a:
	return l1 + 56
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != H {
		goto a
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + r
	i = e + r
	s = f
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto p
	}
	k = t - u
g:
	if k == 0 {
		goto b
	}
	goto a
e:
	if base.F64_eq(n, l) != 0 {
		goto b
	}
	goto a
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto r
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	l = U
	n = V
	goto e
h:
	switch o - 5 {
	case 0:
		goto q
	case 1:
		goto l
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(A)
	n = S
	goto e
r:
	if q != 4 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	n = base.F64_convert_i32_s(D)
	goto e
s:
	I = Fn11716(m, d, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I != 0 {
		goto b
	}
	goto a
m:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto s
	}
	goto n
p:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto o
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, o, p, B, C, D, q, E, F, d, e, G, H int32
	var f, I, r, g, h, i, s, t, u, j, v, k, J, K, L, N int32
	var O, P, w, x, Q, R, S, y int32
	var T, U, V, W, l, n float64
	_ = O
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + A
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if C != D {
		goto a
	}
b:
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[122]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if Q != 1 {
		y = x
		goto f
	}
	R = Fn10127(m, l0, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	return R
f:
	return y
c:
	L = Fn10224(m, l0, l1, c, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	y = L
	goto f
a:
	return l1 + 56
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto b
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if G <= 57 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != I {
		goto a
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + r
	i = e + r
	s = f
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto p
	}
	k = t - u
g:
	if k == 0 {
		goto b
	}
	goto a
e:
	if base.F64_eq(n, l) != 0 {
		goto b
	}
	goto a
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto r
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	l = V
	n = W
	goto e
h:
	switch o - 5 {
	case 0:
		goto q
	case 1:
		goto l
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(B)
	n = T
	goto e
r:
	if q != 4 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = U
	n = base.F64_convert_i32_s(E)
	goto e
s:
	J = Fn11716(m, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J != 0 {
		goto b
	}
	goto a
m:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H < 58 {
		goto s
	}
	goto n
p:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto o
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10249(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, c, o, p, A, B, C, q, D, E, d, e, F, G, f int32
	var H, r, g, h, i, s, t, u, j, v, k, I, J, K, L, N int32
	var O, w, x, P, Q, R, y int32
	var S, T, U, V, l, n float64
	_ = N
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == C {
		goto a
	}
b:
	return l1 + 56
f:
	return y
a:
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[122]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if P != 1 {
		y = x
		goto f
	}
	Q = Fn10127(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	return Q
l:
	K = Fn11716(m, d, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	if K == 0 {
		goto b
	}
	goto a
c:
	I = Fn10241(m, l0, l1, c, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	y = I
	goto f
m:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != H {
		goto b
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + r
	i = e + r
	s = f
p:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto q
	}
	k = t - u
g:
	if k != 0 {
		goto b
	}
	goto a
e:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto s
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	l = U
	n = V
	goto e
h:
	switch o - 5 {
	case 0:
		goto r
	case 1:
		goto m
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(A)
	n = S
	goto e
s:
	if q != 4 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	n = base.F64_convert_i32_s(D)
	goto e
n:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto l
	}
	goto o
q:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto p
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, z, c, o, p, A, B, C, q, D, E, d, e, F, G, f int32
	var H, r, g, h, i, s, t, u, j, v, k, I, J, K, L, N int32
	var O, w, x, P, Q, R, y int32
	var S, T, U, V, l, n float64
	_ = N
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + z
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == C {
		goto a
	}
b:
	N = 25493620
	O = *(*int32)(unsafe.Add(a, _consts[122]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if P != 1 {
		y = x
		goto f
	}
	Q = Fn10127(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	return Q
f:
	return y
c:
	K = Fn10241(m, l0, l1, c, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
	y = K
	goto f
a:
	return l1 + 56
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if F <= 57 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != H {
		goto b
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + r
	i = e + r
	s = f
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto p
	}
	k = t - u
g:
	if k != 0 {
		goto b
	}
	goto a
e:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto r
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	l = U
	n = V
	goto e
h:
	switch o - 5 {
	case 0:
		goto q
	case 1:
		goto l
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	S = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(A)
	n = S
	goto e
r:
	if q != 4 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	l = T
	n = base.F64_convert_i32_s(D)
	goto e
s:
	I = Fn11716(m, d, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	if I == 0 {
		goto b
	}
	goto a
m:
	G = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if G < 58 {
		goto s
	}
	goto n
p:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto o
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, o, p, B, C, D, q, E, F, d, e, G, H int32
	var f, I, r, g, h, i, s, t, u, j, v, k, J, K, L, N int32
	var O, P, w, x, Q, R, S, y int32
	var T, U, V, W, l, n float64
	_ = O
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + A
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == D {
		goto a
	}
b:
	return l1 + 56
f:
	return y
a:
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[122]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if Q != 1 {
		y = x
		goto f
	}
	R = Fn10127(m, l0, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	return R
l:
	L = Fn11716(m, d, e)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	if L == 0 {
		goto b
	}
	goto a
c:
	J = Fn10241(m, l0, l1, c, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	y = J
	goto f
m:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if G <= 57 {
		goto n
	}
o:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != I {
		goto b
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + r
	i = e + r
	s = f
p:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto q
	}
	k = t - u
g:
	if k != 0 {
		goto b
	}
	goto a
e:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto s
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	l = V
	n = W
	goto e
h:
	switch o - 5 {
	case 0:
		goto r
	case 1:
		goto m
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(B)
	n = T
	goto e
s:
	if q != 4 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = U
	n = base.F64_convert_i32_s(E)
	goto e
n:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H < 58 {
		goto l
	}
	goto o
q:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto p
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, A, c, o, p, B, C, D, q, E, F, d, e, G, H int32
	var f, I, r, g, h, i, s, t, u, j, v, k, J, K, L, N int32
	var O, P, w, x, Q, R, S, y int32
	var T, U, V, W, l, n float64
	_ = O
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = l0 + z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + A
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if o != 4 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p != 4 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if C == D {
		goto a
	}
b:
	O = 25493620
	P = *(*int32)(unsafe.Add(a, _consts[122]))
	w = P - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if Q != 1 {
		y = x
		goto f
	}
	R = Fn10127(m, l0, x)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto d
	}
	return R
f:
	return y
c:
	L = Fn10241(m, l0, l1, c, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto d
	}
	y = L
	goto f
a:
	return l1 + 56
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if F != 6 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == e {
		goto a
	}
	G = int32(*(*int8)(unsafe.Add(a, uint32(d)+16)))
	if G <= 57 {
		goto m
	}
n:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != I {
		goto b
	}
	r = 16
	g = 0
	if f == g {
		k = g
		goto g
	}
	h = d + r
	i = e + r
	s = f
o:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if t == u {
		goto p
	}
	k = t - u
g:
	if k != 0 {
		goto b
	}
	goto a
e:
	if base.F64_ne(n, l) != 0 {
		goto b
	}
	goto a
q:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 5 {
		goto r
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)))
	W = *(*float64)(unsafe.Add(a, uint32(b)))
	l = V
	n = W
	goto e
h:
	switch o - 5 {
	case 0:
		goto q
	case 1:
		goto l
	default:
		goto c
	}
i:
	if p != 5 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*float64)(unsafe.Add(a, uint32(b)))
	l = base.F64_convert_i32_s(B)
	n = T
	goto e
r:
	if q != 4 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	l = U
	n = base.F64_convert_i32_s(E)
	goto e
s:
	J = Fn11716(m, d, e)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	if J == 0 {
		goto b
	}
	goto a
m:
	H = int32(*(*int8)(unsafe.Add(a, uint32(e)+16)))
	if H < 58 {
		goto s
	}
	goto n
p:
	j = 1
	v = s - j
	if v != 0 {
		h = h + j
		i = i + j
		s = v
		goto o
	}
	k = g
	goto g
d:
	return 0
j:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, s, c, g, t, d, u, v, h, w, x, y, z, A, o, B int32
	var i, C, b, j, D, p, E, f, k, F, G, l, q, H, e, I int32
	var r, J, K, L, N int32
	n = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	d = l0 + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if u == n {
		b = d
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if v == 10 {
		goto e
	}
	i = d
f:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	b = i
b:
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if p&65280 == 0 {
		f = b
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	f = b
c:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + G
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if q&65280 != 0 {
		goto g
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	r = I - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if K&-1008 != 0 {
		goto a
	}
	Fn11215(m, e)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto d
	}
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = c + 16
	return N + 28
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if w != 0 {
		goto j
	}
	o = h + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if B == 0 {
		b = o
		goto b
	}
	i = o
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = Fn10107(m, d, g, 1, int32(uint32(y)>>31), c+12)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		f = z
		goto c
	}
d:
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = H + 1
	goto h
i:
	Fn11804(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn10289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, s, t, b, u, c, v, w, i, x, y, z, A, o, B int32
	var d, e, C, D, f, j, E, p, F, G, q, H, I, J, g, K int32
	var L, h, k, N, r, O, P int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = l0 + l
	s = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if s == 0 {
		goto d
	}
	b = n
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		g = c
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if w == 10 {
		goto f
	}
	d = c
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if C == 10 {
		goto h
	}
	f = b
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if p&65280 != 0 {
		goto j
	}
k:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	q = G - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if I&-1008 != 0 {
		goto a
	}
	Fn11215(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	return P + 28
d:
	Fn10105(m, l, l0)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		b = 25638056
		goto e
	}
b:
	return 0
c:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if K == 10 {
		goto m
	}
	h = b
n:
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	if r&65280 == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O + 1
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if x != 0 {
		goto o
	}
	o = i + 8
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if B == 0 {
		g = o
		goto c
	}
	d = o
	goto g
o:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn10108(m, c, b, 8, int32(uint32(z)>>31))
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	f = D + 8
	goto i
j:
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F + 1
	goto k
l:
	Fn11804(m, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	h = L + 8
	goto n
}
func Fn10338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, h, y, i, j, k, z, A, e, l, B, f, C, D, E int32
	var b, n, F, G, c, H, I, J, o, K, L, p, q, r, N, g int32
	var s, O, d, P, t, u, v, Q, R int32
	var S int64
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+8)))
	if k == 0 {
		goto g
	}
	e = j
	l = k
h:
	if l&255 == 6 {
		goto i
	}
	f = Fn11650(m, e)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if f != 0 {
		b = f
		n = f
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if D&6 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	u = E
	v = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0+u)+8)) = v
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = m.G0
	m.G0 = R + 32
	return Q + 56
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10105(m, i, l0)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		A = int32(*(*uint8)(unsafe.Add(a, _consts[124])))
		e = 25638056
		l = A
		goto h
	}
a:
	return 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = *(*int32)(unsafe.Add(a, uint32(F)+24))
	c = m.T0[G].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, n, y, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if I&64 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	o = J - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if L == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p&65280 == 0 {
		d = c
		goto e
	}
	if p&255 == 10 {
		goto k
	}
	g = c
l:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = O + 1
	d = g
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0+t))) = S
	u = t
	v = P
	goto j
i:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	b = 0
	n = B
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	r = q + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if N == 0 {
		d = r
		goto e
	}
	g = r
	goto l
}
func Fn10826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, d, t, u, v, w, g, x, y, z, A, B, h, i, C int32
	var D, e, E, j, F, k, G, H, I, l, J, K, L, n, o, N int32
	var p, q, O, P, Q, r, b, R, S, T, f int32
	s = m.G0
	c = s - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if t == 6 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 0 <= y {
		goto f
	}
g:
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	if L == 0 {
		goto h
	}
i:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+S)+8)) = 0
c:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = T + 28
d:
	m.G0 = c + 32
	return f
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	f = l1 + 28
	goto d
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z == 1 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if j&65280 != 0 {
		goto k
	}
l:
	k = Fn9548(m, c+16, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if k != 0 {
		goto m
	}
	Fn11805(m, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto g
j:
	Fn11872(m, 8192, 8912652, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + B
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4
	i = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	if C == i {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = D
	goto d
b:
	return 0
k:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(k)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	l = l0 + I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	Fn11805(m, c+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	goto c
h:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if n == 10 {
		goto n
	}
	p = d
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
		r = 8710982
	}
E:
	b = r
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11880(m, 8681463, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto i
C:
	r = 8705109
	goto E
q:
	b = 8780740
	goto a
p:
	b = 8800673
	goto a
x:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b = 8493992
	goto a
B:
	b = 8896023
	goto a
A:
	b = 8891287
	goto a
u:
	b = 8414685
	goto a
z:
	b = 8839066
	goto a
y:
	b = 8839331
	goto a
w:
	b = 8869551
	goto a
t:
	b = 8758555
	goto a
s:
	b = 8494133
	goto a
r:
	b = 8459864
	goto a
v:
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b = Q + 16
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	p = o + 8
	q = N
	goto o
}
func Fn10831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, u, i, v, w, x, j, y, z, k, b, d, A, e int32
	var B, l, C, n, D, E, F, G, o, H, I, J, p, q, K, L int32
	var N, r, s, O, t, P, Q, f int32
	_, _ = I, L
	c = 1
	g = 2
	h = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if int32(uint32(h)>>(uint(v)%32))&c == 0 {
		b = c
		d = g
		goto a
	}
	if h == 512 {
		goto f
	}
g:
	b = 0
	d = 3
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + A
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if B == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	n = C - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	if n != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	if F != 0 {
		goto h
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if o != 18 {
		goto i
	}
	if b == 0 {
		goto j
	}
	I = 25493620
	J = *(*int32)(unsafe.Add(a, _consts[122]))
	p = J - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto k
	}
l:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if K == 1 {
		t = q
		goto d
	}
	f = q
e:
	return f
f:
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	j = Fn11333(m, 25642860, x)
	a = m.M
	if j == 0 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	k = z
n:
	if k == 0 {
		b = c
		d = g
		goto a
	}
	goto g
m:
	k = 0
	goto n
c:
	return 0
h:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	return G
d:
	P = Fn10127(m, l0, t)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	f = P
	goto e
o:
	if b != 0 {
		goto p
	}
	L = 25493620
	N = *(*int32)(unsafe.Add(a, _consts[122]))
	r = N - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto q
	}
r:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if O != 1 {
		f = s
		goto e
	}
	t = s
	goto d
i:
	if o == 34 {
		goto o
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+H)+8)) = d
	return l1 + 28
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, q, b, e, r, f, s, t, g, u, v, w, c, h, x, y int32
	var d, z, A, B, C, i, D, E, l, F, G, H, I, n, J, K int32
	var j, L, o, N, p, O, P, Q int32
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if v&6 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+w)+8)) = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if L == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	p = N - 1
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	if p != 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11804(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.G0 = b + 16
	return Q + 28
d:
	x = *(*int32)(unsafe.Add(a, uint32(e)+20))
	y = *(*int32)(unsafe.Add(a, uint32(x)+36))
	d = m.T0[y].(func(*base.Module, int32, int32, int32, int32) int32)(m, e, h, 2, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if d != 0 {
		goto g
	}
	Fn10860(m, e, h, b, l1, l0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	if c == 0 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if H&64 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	n = I - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	Fn9443(m, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if A == 15 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == 0 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if E&33554431 != 0 {
		goto j
	}
	l = 0
k:
	Fn10434(m, d, l, l1, l0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if B == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+C)+8)) = 1
	goto c
i:
	Fn10434(m, d, 0, l1, l0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
j:
	l = i
	goto k
}
func Fn11034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, g, d, r, s, t, c, h, u, v, w, b, x, y, i int32
	var z, j, A, B, k, l, C, D, E, n, o, F, p, G, H, e int32
	_, _ = A, D
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + q
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + g
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch r {
	case 0:
		goto f
	default:
		c = d
	case 10:
		goto g
	}
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if h != u {
		b = 0
		goto b
	}
	if uint32(h) < 4 {
		b = 1
		goto b
	}
	v = Fn11691(m, f, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	b = v
b:
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	if x != 0 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	A = 25493620
	B = *(*int32)(unsafe.Add(a, _consts[122]))
	k = B - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if C == 1 {
		p = l
		goto d
	}
	e = l
e:
	return e
g:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	c = t + 8
	goto a
f:
	Fn10105(m, g, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = 25638056
		goto a
	}
c:
	return 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y
d:
	G = Fn10127(m, l0, p)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	e = G
	goto e
m:
	if b == 0 {
		goto n
	}
	D = 25493620
	E = *(*int32)(unsafe.Add(a, _consts[122]))
	n = E - 1
	*(*int32)(unsafe.Add(a, _consts[122])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto o
	}
p:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if F != 1 {
		e = o
		goto e
	}
	p = o
	goto d
i:
	if i == 34 {
		goto m
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	j = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+z)+8)) = j
	return l1 + 28
q:
	j = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[122])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11542(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, w, d, x, j, y, z, A, k, l, g, n, B, f, o, C int32
	var p, D, E, q, b, r, c, s, F, e, G, H, I, J, K, L int32
	var N, t, O, u, P, Q, R, S, T, h, v, U int32
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if w != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j = Fn11264(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if z == 0 {
		goto a
	}
	Fn11272(m, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if k <= 0 {
		goto a
	}
	l = k
	g = i
	n = i
c:
	B = *(*int32)(unsafe.Add(a, uint32(d)+184))
	f = *(*int32)(unsafe.Add(a, uint32(B+g)))
	if f != 0 {
		goto d
	}
	h = l
e:
	v = n + 1
	if v < h {
		l = h
		g = g + 4
		n = v
		goto c
	}
a:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	return U
b:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+o)+8)))
	if C == 0 {
		goto f
	}
	q = o
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 1
	c = *(*int32)(unsafe.Add(a, uint32(f)+8))
	s = r * 24
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = s + F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 12
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + q
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if G&64 != 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H & -17
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if I&64 == 0 {
		goto i
	}
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K == 0 {
		L = *(*int32)(unsafe.Add(a, uint32(c)+12))
		N = Fn11775(m, c+16, L)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	}
h:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = (t | O) << 2
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(u+P)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(R+u))) = s
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S + 1
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h = T
	goto e
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	D = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = D | 32
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	q = E
	goto g
i:
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = J + 1
	goto j
}
func Fn11965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, x, y, n, k, o, d, z, A, p, g, B, q, r, c int32
	var f, s, C, t, D, E, h, e, u, F, l, v, i, w int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if b != 0 {
		goto b
	}
	c = j
c:
	f = l0 + 44
	s = c - f
	if l1 != 0 {
		goto d
	}
	h = s
e:
	e = 0
f:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[15])) = u
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn12027(m, F, e+f, h-e)
	a = m.M
	if u < l {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[15]))
	if v == 27 {
		i = e
		goto a
	}
	if v != 0 {
		goto h
	}
	i = e
a:
	if i != h {
		e = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	return 1
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(x)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(n)
	k = 8
	o = b + k
	d = j - o
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(d)
	z = int32(uint32(n) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(z)
	A = int32(uint32(d) >> (uint(k) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(A)
	p = (d + 7) & -8
	g = p - d
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(g)
	if p != d {
		goto i
	}
	q = j
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	r = q + g
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = r
	c = r
	goto c
i:
	if g != 0 {
		goto k
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = B
	goto j
k:
	base.MemoryFill(m, d+o, int32(0), g)
	goto l
d:
	C = 769
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(C)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 2048
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(D)
	E = int32(uint32(t) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(E)
	h = s + 16
	goto e
h:
	if h == l {
		goto m
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	return w
g:
	i = e + l
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	return 1
}
func Fn12102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, F, l, G, c, n, e, f, H, o, p, g, q, I, J, r int32
	var s, K, t, L, N, u, h, O, P, v, i, w, x, y, j, Q int32
	var b, R, z, d, A, S, T, B, U, V, W, X, Y, C, Z, aa int32
	var k, D, ab, ac int32
	m.Gophper.Fn_request(m, int32(1))
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, _consts[125])))
	if E != 0 {
		goto b
	}
	F = 1
	*(*uint8)(unsafe.Add(a, _consts[125])) = uint8(F)
	l = *(*int32)(unsafe.Add(a, _consts[126]))
	if l != 0 {
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, _consts[127]))
	if x != 0 {
		goto e
	}
f:
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if ab == 0 {
		goto b
	}
	Fn27830(m, 1)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return 0
c:
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	c = G
	n = l
	e = 0
g:
	f = e << 5
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	if H != 0 {
		goto h
	}
	v = c
	i = n
i:
	w = e + 1
	if uint32(w) < uint32(i) {
		c = v
		n = i
		e = w
		goto g
	}
	goto d
h:
	o = 0
	p = c
	g = o
	q = o
j:
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	J = *(*int32)(unsafe.Add(a, uint32(p+f)+20))
	r = J + g
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	K = Fn28022(m, s)
	a = m.M
	t = Fn11257(m, I, s, K)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if t != 0 {
		goto k
	}
l:
	u = q + 1
	h = *(*int32)(unsafe.Add(a, _consts[129]))
	O = *(*int32)(unsafe.Add(a, uint32(h+f)+12))
	if uint32(u) < uint32(O) {
		p = h
		g = g + 40
		q = u
		goto j
	}
	P = *(*int32)(unsafe.Add(a, _consts[126]))
	v = h
	i = P
	goto i
a:
	return 0
k:
	Fn12110(m, t, r)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
e:
	y = x
	j = 0
m:
	Q = *(*int32)(unsafe.Add(a, _consts[131]))
	b = Q + j*176
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if R != 0 {
		goto n
	}
	k = y
o:
	D = j + 1
	if uint32(D) < uint32(k) {
		y = k
		j = D
		goto m
	}
	goto f
n:
	z = 0
	d = z
	A = z
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(T+d+4)))
	U = Fn28022(m, B)
	a = m.M
	V = Fn11257(m, S+44, B, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12110(m, V, X+d)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	C = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if uint32(C) < uint32(Z) {
		d = d + 40
		A = C
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, _consts[127]))
	k = aa
	goto o
}
func Fn12106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, y, j, b, z, c, A, B, k, C, D, E, d, l, h, F int32
	var e, G, H, n, I, J, K, L, o, p, q, r, s, N, O, t int32
	var f, u, v, w, i, x int32
	var P, Q int64
	g = 0
	y = m.G0
	j = 16
	b = y - j
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = Fn9519(m, z+1, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if C != 0 {
		goto b
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if E != 0 {
		goto d
	}
	r = g
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = O
	if N != 0 {
		goto f
	}
	u = t
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = u
	v = f & 2
	if v != 0 {
		goto h
	}
	w = 8742
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	i = 4
	if f&i != 0 {
		goto j
	}
	x = 1
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = base.I64_extend_i32_u(f<<8&2048 | (f<<(uint(i)%32)&16 | x | v<<5))
	m.G0 = b + 16
	return
a:
	return
b:
	Fn12097(m, b+8, k, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = P
	goto c
d:
	d = 0
	l = g
l:
	h = d + c
	F = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	e = F + d
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = e + 12
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn12097(m, b+8, H, I<<25&167772160)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h+20))) = Q
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if K&16 != 0 {
		goto m
	}
	o = g
n:
	*(*int32)(unsafe.Add(a, uint32(h+28))) = o
	p = l + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if uint32(p) < uint32(q) {
		d = d + 16
		l = p
		goto l
	}
	r = q
	goto e
m:
	L = *(*int32)(unsafe.Add(a, uint32(e+8)))
	o = L
	goto n
f:
	u = s
	goto g
h:
	w = 0
	goto i
j:
	x = i
	goto k
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, f, y, b, d, k, z, A, B, l, C, n, D, o, p, g int32
	var E, F, q, h, e, i, G, r, j, H, s, I, J, K, L, N int32
	var O, P, Q, R, S, t, T, u, U, V, W, v, X, Y, Z, w int32
	var aa, ab, ac, ad, c int32
	_ = ac
	x = m.G0
	f = x - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b = y + l2*20
	d = *(*int32)(unsafe.Add(a, _consts[132]))
	if d == 0 {
		goto d
	}
	k = 0
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if z&4 != 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+(D|b)<<2)))
	if o == -1 {
		h = k
		goto c
	}
	p = o
i:
	g = p + n
	E = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if E != b {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F != 0 {
		goto e
	}
	e = g
f:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	G = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = 0
	if r&65280 == j {
		c = j
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
	c = j
b:
	m.G0 = f + 16
	return c
d:
	s = -1
	I = Fn9666(m, l0, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == -1 {
		goto j
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if O != 11 {
		c = 0
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = Fn10035(m, l0, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q == -1 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, _consts[132]))
	if W == 0 {
		goto l
	}
m:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if Z != 0 {
		goto n
	}
o:
	ab = *(*int32)(unsafe.Add(a, _consts[132]))
	ac = Fn11307(m, ab, b, l0)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	c = 0
	goto b
c:
	e = h
	goto f
h:
	A = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(b) < uint32(A) {
		goto p
	}
q:
	e = 0
	goto f
p:
	B = *(*int32)(unsafe.Add(a, uint32(d)+16))
	l = B + b<<4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if C != 0 {
		h = l
		goto c
	}
	goto q
r:
	h = k
	goto c
e:
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if q != -1 {
		p = q
		goto i
	}
	goto r
a:
	return 0
j:
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	if K != 0 {
		c = s
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L + 16
	Fn11878(m, 0, 8563296, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	c = s
	goto b
k:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if S == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	u = T - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn11804(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	c = -1
	goto b
l:
	v = Fn9467(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = v
	Fn11260(m, v, 8, 1104, 0)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
n:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
	goto o
}
func Fn12520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, u, E, n, F, G, H, I, v, J, d, K, w, e, L, x int32
	var f, o, p, q, y, N, z, g, O, A, i, r, s, t, B, P int32
	var C, h, Q, D, c, R, S, T, U, j, V, W, k, b int32
	l = 1
	if l2 == 0 {
		b = l
		goto a
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	if l0 == u {
		b = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E == 18 {
		b = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == 0 {
		goto b
	}
	if n == 0 {
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if F != 120 {
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if G != 109 {
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if H != 108 {
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if I != 0 {
		goto b
	}
	v = Fn12527(m, n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	if v != 0 {
		k = v
		goto c
	}
	return -1
a:
	return b
h:
	b = 0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	goto h
b:
	d = l0
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if K != 1 {
		goto j
	}
	e = d
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if L == 1 {
		goto l
	}
m:
	c = 0
	if l1 == c {
		b = c
		goto a
	}
	if n != 0 {
		b = c
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 120 {
		b = c
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if S != 109 {
		b = c
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if T != 108 {
		b = c
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if U != 0 {
		b = c
		goto a
	}
	j = Fn12528(m)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	if j == 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = j
	k = j
	goto c
g:
	return 0
j:
	w = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if w != 0 {
		d = w
		goto i
	}
	goto h
l:
	x = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if x != 0 {
		goto o
	}
p:
	if l0 == e {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if i == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if r == l1 {
		goto q
	}
	if r == 0 {
		goto r
	}
	if l1 == 0 {
		goto s
	}
	s = r
	t = l1
t:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if B != P {
		goto u
	}
	C = 1
	if B != 0 {
		s = s + C
		t = t + C
		goto t
	}
	h = 1
d:
	if h == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if Q != 0 {
		k = i
		goto c
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if D != 0 {
		e = D
		goto k
	}
	goto m
o:
	f = x
v:
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == l1 {
		goto w
	}
	if o == 0 {
		goto x
	}
	if l1 == 0 {
		goto y
	}
	p = o
	q = l1
z:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if y != N {
		goto A
	}
	z = 1
	if y != 0 {
		p = p + z
		q = q + z
		goto z
	}
	g = 1
e:
	if g != 0 {
		goto B
	}
C:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A != 0 {
		f = A
		goto v
	}
	goto p
w:
	g = 1
	goto e
x:
	g = 0
	goto e
y:
	g = 0
	goto e
A:
	g = 0
	goto e
B:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O != 0 {
		k = f
		goto c
	}
	goto C
q:
	h = 1
	goto d
r:
	h = 0
	goto d
s:
	h = 0
	goto d
u:
	h = 0
	goto d
n:
	return -1
}
func Fn12664(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, n, G, H, I, y, J, g, K, L, o, N, O, h, P int32
	var Q, p, q, R, S, r, b, T, c, U, z, V, W, X, s, t int32
	var Y, Z, i, aa, ab, u, v, ac, ad, w, d, ae, e, af, A, ag int32
	var ah, j, B, k, f, C, x, D, l, ai int32
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto m
	}
	n = -1
	if l0 == 0 {
		k = n
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 0 {
		k = n
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if I == 0 {
		goto a
	}
n:
	y = Fn12250(m, l0, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto e
	}
	if y < 0 {
		k = n
		goto b
	}
	if y != 0 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if L == 0 {
		goto a
	}
	o = 0
	if g == o {
		h = o
		goto h
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if N&3 != 0 {
		h = o
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = O
h:
	if uint32(h) <= 2147483646 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	l = -1
f:
	ai = m.G0
	m.G0 = ai + 32
	return l
m:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	x = f + C
	if base.B2i32(C < 0)^base.B2i32(x < f) != 0 {
		goto p
	}
	D = x
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	l = f
	goto f
b:
	l = k
	goto f
i:
	if j == -1 {
		goto r
	}
	B = 0 - j
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = B
	k = j
	goto b
a:
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if X == 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = 0
	if s == t {
		i = t
		goto j
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s)+20)))
	if Y&3 != 0 {
		i = t
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+8))
	i = Z
j:
	if uint32(i) <= 2147483646 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 1
	l = -1
	goto f
e:
	return 0
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = 0
	if p == q {
		r = q
		goto k
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(p)+20)))
	if R&3 != 0 {
		r = q
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	r = S
k:
	b = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, Q, r, h)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	if b < 0 {
		j = b
		goto i
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if U&3 != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(z) < uint32(b) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z - b
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + b
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W - b
c:
	f = b
	goto g
t:
	f = 0
	goto g
u:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = 0
	if u == v {
		w = v
		goto l
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u)+20)))
	if ac&3 != 0 {
		w = v
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	w = ad
l:
	d = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, ab, w, i)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto e
	}
	if d < 0 {
		j = d
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto d
	}
	if d == 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if af&3 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(A) < uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A - d
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + d
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ah - d
d:
	f = d
	goto g
r:
	B = 1546
	goto s
p:
	D = x>>31 ^ -2147483648
	goto q
}
func Fn12744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, v, b, w, h, i, j, x, y, k, z, c, d, A, B, C int32
	var D, E, e, l, F, n, o, p, G, H, I, f, q, r, s, J int32
	var t, u int32
	g = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	if l1 == g {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	if w&67108864 != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if h == 0 {
		goto a
	}
	i = h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = 8
	x = Fn27996(m, b+j, 23258096, 249, j, 8877)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if x == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if k == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if z == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+36))
	C = *(*int32)(unsafe.Add(a, uint32(d)+16))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B + C - D
	Fn12426(m, l0, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if e <= 0 {
		goto c
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+452)) = e - l
	F = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if e != l {
		goto f
	}
	n = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+448)) = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	m.T0[p].(func(*base.Module, int32, int32))(m, G, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	if 0 < f {
		goto h
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	if u != 0 {
		i = u
		goto e
	}
a:
	m.G0 = b + 16
	return
b:
	return
f:
	n = F + e*20 - 40
	goto g
h:
	q = 1
	r = f - q
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+196))
	if f != q {
		goto j
	}
	t = g
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = t
	*(*int32)(unsafe.Add(a, uint32(s+r<<2))) = 0
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(s+f<<2-8)))
	t = J
	goto k
}
func Fn12846(m *base.Module, l0 int32) {
	a := m.M
	var j, c, b, k, d, s, t, f, u, l, v, g, w, e, x, y int32
	var z, A, h, n, B, i, C, D, E, F, G, o, p, q, H, I int32
	var r int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if 10000001 <= j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = j + 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b <= c {
		goto c
	}
	g = c
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = w + g<<4
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if 0 < h {
		goto e
	}
	r = g
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r + 1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -6
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	return
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	return
c:
	if 0 < b {
		goto i
	}
	d = 4
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, s, d<<4)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	l = (d - c) << 4
	if l != 0 {
		goto l
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = v
	goto d
i:
	if 134217727 < uint32(b) {
		goto h
	}
	k = 1
	d = int32(uint32(b+k)>>(uint(k)%32)) + b
	goto j
a:
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -5
	return
l:
	base.MemoryFill(m, f+c<<4, int32(0), l)
	goto m
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, _consts[134]))
	i = m.T0[B].(func(*base.Module, int32) int32)(m, h<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(D+E<<4)+12)) = i
	if i == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	o = i
	p = G
o:
	q = p << 2
	if q != 0 {
		goto p
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = I
	goto f
n:
	o = n
	p = h
	goto o
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	base.MemoryCopy(m, o, H, q)
	goto q
}
func Fn12865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var aa, ab, l, ac, A, ad, B, b, s, C, ae, t, D, u, E, F int32
	var G, H, af, f, ag, ah, n, ai, I, aj, J, c, v, K, ak, w int32
	var L, x, N, O, P, al, am, an, Q, ao, ap, g, R, aq, S, T int32
	var ar, as, at, h, d, U, o, au, V, av, aw, i, W, ax, p, q int32
	var y, z, X, ay, Y, j, az, aA, k, e, Z, r, aB int32
	aa = m.G0
	m.G0 = aa - 32
	ab = m.G0
	if ab < 0 {
		goto j
	}
	l = 1
	if l1 == 0 {
		r = l
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 2 {
		r = l
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if A <= 0 {
		r = l
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	B = ad & 1
	b = l
	s = 16
	C = A
k:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = ae + s
	D = t - 12
	u = *(*int32)(unsafe.Add(a, uint32(D)))
	if u < 0 {
		e = b
		goto c
	}
	if l2 == u {
		e = b
		goto c
	}
	E = t - 16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto l
	}
	av = Fn12864(m, F, l4, base.B2i32(B == 0))
	a = m.M
	if av == 0 {
		e = b
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if aw != l3 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(E)))
	if i == l4 {
		k = b
		goto d
	}
	if l4 == 0 {
		goto a
	}
	if i == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if W != ax {
		goto a
	}
	switch W - 2 {
	case 0:
		goto m
	default:
	case 3:
		goto n
	}
a:
	k = 0
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	e = k
c:
	Z = C - 1
	if Z != 0 {
		b = e
		s = s + 20
		C = Z
		goto k
	}
	r = e
h:
	aB = m.G0
	m.G0 = aB + 32
	return r
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	G = 2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	H = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(af+u<<(uint(G)%32))))
	ag = m.G0
	m.G0 = ag - 32
	ah = m.G0
	if ah < H {
		goto o
	}
	n = 1
	if f == 0 {
		o = n
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ai == 2 {
		o = n
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if I <= 0 {
		o = n
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = aj & 1
	c = n
	v = 16
	K = I
p:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+28))
	w = ak + v
	L = w - 12
	x = *(*int32)(unsafe.Add(a, uint32(L)))
	if x < 0 {
		d = c
		goto e
	}
	if l2 == x {
		d = c
		goto e
	}
	N = w - 16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto q
	}
	ao = Fn12864(m, O, l4, base.B2i32(J == 0))
	a = m.M
	if ao == 0 {
		d = c
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap != l3 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(N)))
	if g == l4 {
		h = c
		goto f
	}
	if l4 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if R != aq {
		goto b
	}
	switch R - 2 {
	case 0:
		goto r
	default:
	case 3:
		goto s
	}
b:
	h = 0
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	d = h
e:
	U = K - 1
	if U != 0 {
		c = d
		v = v + 20
		K = U
		goto p
	}
	o = d
i:
	au = m.G0
	m.G0 = au + 32
	if o != 0 {
		goto t
	}
	V = H
u:
	e = V
	goto c
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = 2
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = P
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = *(*int32)(unsafe.Add(a, uint32(al+x<<(uint(P)%32))))
	an = Fn12865(m, l0, am, l2, l3, l4)
	a = m.M
	if an != 0 {
		goto v
	}
	Q = 0
w:
	d = Q
	goto e
v:
	Q = c
	goto w
r:
	as = *(*int32)(unsafe.Add(a, uint32(g)+32))
	at = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if as == at {
		h = c
		goto f
	}
	goto b
s:
	S = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	T = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if J != 0 {
		goto x
	}
	ar = Fn12692(m, T, S)
	a = m.M
	if ar == 0 {
		goto b
	}
	h = c
	goto f
x:
	if T != S {
		goto b
	}
	h = c
	goto f
t:
	V = b
	goto u
m:
	az = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aA = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	if az == aA {
		k = b
		goto d
	}
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	q = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if B != 0 {
		goto y
	}
	if q == p {
		goto z
	}
	if q == 0 {
		goto A
	}
	if p == 0 {
		goto B
	}
	y = q
	z = p
C:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if X != ay {
		goto D
	}
	Y = 1
	if X != 0 {
		y = y + Y
		z = z + Y
		goto C
	}
	j = 1
g:
	if j == 0 {
		goto a
	}
	k = b
	goto d
y:
	if q != p {
		goto a
	}
	k = b
	goto d
z:
	j = 1
	goto g
A:
	j = 0
	goto g
B:
	j = 0
	goto g
D:
	j = 0
	goto g
}
func Fn12900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, f, aG, c, aH, U, t, u, V, aI, W, g, X, v, w, Y int32
	var aJ, Z, h, aa, x, y, ab, aK, ac, i, ad, z, A, ae, aL, af int32
	var j, ag, B, C, ah, aM, ai, k, aj, D, E, ak, aN, al, l, am int32
	var F, G, an, aO, ao, n, ap, H, I, aq, aP, ar, o, as, J, K int32
	var at, aQ, au, p, av, L, N, aw, aR, ax, q, ay, O, P, az, aS int32
	var aA, r, aB, Q, R, aC, aT, aD, s, b, aU, aV, aW, aE, aX, aY int32
	var aZ, S, a0, a1, a2, T, a3, aF, d, a4 int32
	e = -1
	if l1 == 0 {
		d = e
		goto c
	}
	if l4 == 0 {
		d = e
		goto c
	}
	f = Fn13162(m, l1, 9003429)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if f == 0 {
		d = e
		goto c
	}
	c = Fn12979(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto c
	}
	U = 8778529
	if l2 == U {
		goto q
	}
	if l2 == 0 {
		goto r
	}
	t = l2
	u = U
s:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if V != aI {
		goto t
	}
	W = 1
	if V != 0 {
		t = t + W
		u = u + W
		goto s
	}
	g = 1
d:
	if g != 0 {
		b = 1000
		goto a
	}
	X = 8778449
	if l2 == X {
		goto u
	}
	if l2 == 0 {
		goto v
	}
	v = l2
	w = X
w:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if Y != aJ {
		goto x
	}
	Z = 1
	if Y != 0 {
		v = v + Z
		w = w + Z
		goto w
	}
	h = 1
e:
	if h != 0 {
		b = 1001
		goto a
	}
	aa = 8778516
	if l2 == aa {
		goto y
	}
	if l2 == 0 {
		goto z
	}
	x = l2
	y = aa
A:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ab != aK {
		goto B
	}
	ac = 1
	if ab != 0 {
		x = x + ac
		y = y + ac
		goto A
	}
	i = 1
f:
	if i != 0 {
		b = 1002
		goto a
	}
	ad = 8778436
	if l2 == ad {
		goto C
	}
	if l2 == 0 {
		goto D
	}
	z = l2
	A = ad
E:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ae != aL {
		goto F
	}
	af = 1
	if ae != 0 {
		z = z + af
		A = A + af
		goto E
	}
	j = 1
g:
	if j != 0 {
		b = 1003
		goto a
	}
	ag = 8507579
	if l2 == ag {
		goto G
	}
	if l2 == 0 {
		goto H
	}
	B = l2
	C = ag
I:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ah != aM {
		goto J
	}
	ai = 1
	if ah != 0 {
		B = B + ai
		C = C + ai
		goto I
	}
	k = 1
h:
	if k != 0 {
		b = 1004
		goto a
	}
	aj = 8507564
	if l2 == aj {
		goto K
	}
	if l2 == 0 {
		goto L
	}
	D = l2
	E = aj
M:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ak != aN {
		goto N
	}
	al = 1
	if ak != 0 {
		D = D + al
		E = E + al
		goto M
	}
	l = 1
i:
	if l != 0 {
		b = 1005
		goto a
	}
	am = 8642830
	if l2 == am {
		goto O
	}
	if l2 == 0 {
		goto P
	}
	F = l2
	G = am
Q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if an != aO {
		goto R
	}
	ao = 1
	if an != 0 {
		F = F + ao
		G = G + ao
		goto Q
	}
	n = 1
j:
	if n != 0 {
		b = 1006
		goto a
	}
	ap = 8661076
	if l2 == ap {
		goto S
	}
	if l2 == 0 {
		goto T
	}
	H = l2
	I = ap
U:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aq != aP {
		goto V
	}
	ar = 1
	if aq != 0 {
		H = H + ar
		I = I + ar
		goto U
	}
	o = 1
k:
	if o != 0 {
		b = 1007
		goto a
	}
	as = 8875763
	if l2 == as {
		goto W
	}
	if l2 == 0 {
		goto X
	}
	J = l2
	K = as
Y:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if at != aQ {
		goto Z
	}
	au = 1
	if at != 0 {
		J = J + au
		K = K + au
		goto Y
	}
	p = 1
l:
	if p != 0 {
		b = 1008
		goto a
	}
	av = 8738019
	if l2 == av {
		goto aa
	}
	if l2 == 0 {
		goto ab
	}
	L = l2
	N = av
ac:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if aw != aR {
		goto ad
	}
	ax = 1
	if aw != 0 {
		L = L + ax
		N = N + ax
		goto ac
	}
	q = 1
m:
	if q != 0 {
		b = 1009
		goto a
	}
	ay = 8738036
	if l2 == ay {
		goto ae
	}
	if l2 == 0 {
		goto af
	}
	O = l2
	P = ay
ag:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if az != aS {
		goto ah
	}
	aA = 1
	if az != 0 {
		O = O + aA
		P = P + aA
		goto ag
	}
	r = 1
n:
	if r != 0 {
		b = 1010
		goto a
	}
	aB = 8738127
	if l2 == aB {
		goto ai
	}
	if l2 == 0 {
		goto aj
	}
	Q = l2
	R = aB
ak:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aC != aT {
		goto al
	}
	aD = 1
	if aC != 0 {
		Q = Q + aD
		R = R + aD
		goto ak
	}
	s = 1
o:
	if s == 0 {
		goto am
	}
	b = 1011
a:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	aU = Fn12993(m, c, f, 0)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 0 {
		goto an
	}
	if l5 != 0 {
		goto ao
	}
	if f == 0 {
		T = -1
		goto p
	}
	S = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+88))
	a1 = Fn13182(m, c, S, a0, l4, S, S)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	T = a1
p:
	Fn12981(m, c)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto b
	}
	if T != 0 {
		goto ap
	}
	aF = 0
aq:
	d = aF
c:
	return d
am:
	Fn12981(m, c)
	a = m.M
	a4 = m.ExcPending
	if a4 == 0 {
		return -1
	}
b:
	return 0
q:
	g = 1
	goto d
r:
	g = 0
	goto d
t:
	g = 0
	goto d
u:
	h = 1
	goto e
v:
	h = 0
	goto e
x:
	h = 0
	goto e
y:
	i = 1
	goto f
z:
	i = 0
	goto f
B:
	i = 0
	goto f
C:
	j = 1
	goto g
D:
	j = 0
	goto g
F:
	j = 0
	goto g
G:
	k = 1
	goto h
H:
	k = 0
	goto h
J:
	k = 0
	goto h
K:
	l = 1
	goto i
L:
	l = 0
	goto i
N:
	l = 0
	goto i
O:
	n = 1
	goto j
P:
	n = 0
	goto j
R:
	n = 0
	goto j
S:
	o = 1
	goto k
T:
	o = 0
	goto k
V:
	o = 0
	goto k
W:
	p = 1
	goto l
X:
	p = 0
	goto l
Z:
	p = 0
	goto l
aa:
	q = 1
	goto m
ab:
	q = 0
	goto m
ad:
	q = 0
	goto m
ae:
	r = 1
	goto n
af:
	r = 0
	goto n
ah:
	r = 0
	goto n
ai:
	s = 1
	goto o
aj:
	s = 0
	goto o
al:
	s = 0
	goto o
an:
	Fn12981(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	return -1
ao:
	aE = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l5)))
	aY = Fn13182(m, c, aE, aX, l4, l5, aE)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	T = aY
	goto p
ap:
	aF = -1
	goto aq
}
func Fn12953(m *base.Module, l0 int32) {
	a := m.M
	var k, d, l, v, n, b, o, p, f, q, w, c, e, g, h, i int32
	var r, x, s, t, u, j, y int32
	k = 0
	if l0 == k {
		goto a
	}
	d = k
e:
	l = l0 + d
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	n = v - 9
	if 23 < uint32(n) {
		goto c
	}
	if int32(1)<<(uint(n)%32)&8388627 == 0 {
		goto c
	}
	d = d + 1
	goto e
a:
	return
f:
	if d == 0 {
		goto g
	}
	c = l0
	e = l
h:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch g {
	case 0:
		j = c
		goto b
	default:
		s = g
		t = e
	case 9, 10, 13, 32:
		goto i
	}
j:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	u = 1
	c = c + u
	e = t + u
	goto h
c:
	goto f
b:
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(y)
	goto a
g:
	b = l0
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch o {
	case 0:
		goto a
	default:
	case 9, 10, 13, 32:
		goto k
	}
	b = b + 1
	goto d
k:
	p = o
	f = b
l:
	switch p & 255 {
	case 0:
		j = b
		goto b
	default:
	case 9, 10, 13, 32:
		goto m
	}
	b = f
	goto d
m:
	q = f + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	p = w
	f = q
	goto l
i:
	h = g
	i = e
n:
	switch h & 255 {
	case 0:
		j = c
		goto b
	default:
		s = h
		t = i
		goto j
	case 9, 10, 13, 32:
	}
	r = i + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	h = x
	i = r
	goto n
}
func Fn13257(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
	a := m.M
	var b, w, d, x, j, e, n, y, z, k, A, B, C, D, E, F int32
	var G, H, f, o, p, q, I, r, s, J, l, K, L, t, u, g int32
	var N, O, P, h, v, Q, c int32
	var i float64
	b = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch w - 1 {
	case 0, 8:
		goto e
	default:
		c = b
	}
b:
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		c = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if x <= 0 {
		c = b
		goto b
	}
	j = 0
	e = b
	n = b
f:
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(y+j)))
	k = Fn12523(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto h
	}
c:
	h = e
d:
	v = n + 1
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if v < Q {
		j = j + 4
		e = h
		n = v
		goto f
	}
	c = h
	goto b
a:
	return 0
g:
	B = Fn13261(m, l0, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn13234(m, l0, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[135]))
	m.T0[E].(func(*base.Module, int32))(m, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn13262(m, l0, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != 0 {
		c = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f <= 0 {
		goto i
	}
	o = 1
	p = f - o
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != o {
		goto j
	}
	r = b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	s = q + p<<2
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	l = J
l:
	i = *(*float64)(unsafe.Add(a, uint32(l)+16))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, K, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if base.F64_eq(i, i) != 0 {
		goto m
	}
	if l3 != 0 {
		goto n
	}
	u = e
o:
	h = u
	goto d
i:
	l = 0
	goto l
j:
	I = *(*int32)(unsafe.Add(a, uint32(q+f<<2-8)))
	r = I
	goto k
m:
	if l3 != 0 {
		goto p
	}
	t = base.F64_ne(l2, i)
q:
	if t != 0 {
		h = e
		goto d
	}
	return 1
p:
	t = base.F64_eq(l2, i)
	goto q
n:
	u = 1
	goto o
h:
	N = *(*int32)(unsafe.Add(a, uint32(g)+132))
	O = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12269(m, N, 0, O, 12, g+136)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13260(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, E, u, j, F, v, l, w, d, n, x, o, y, G, p, z int32
	var H, A, f, g, h, B, q, k, C, e, i, r, I, s, D, t int32
	var b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if E != 9 {
		goto g
	}
	if l0 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if u == 0 {
		goto c
	}
	j = u
h:
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F == 1 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if v != 0 {
		j = v
		goto h
	}
c:
	l = 0
j:
	if l != 0 {
		d = l
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if w == 0 {
		b = c
		goto a
	}
	d = w
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 18 < uint32(n) {
		b = c
		goto a
	}
	x = int32(1) << (uint(n) % 32)
	if x&408 == 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if p == 0 {
		b = c
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if z == 0 {
		b = c
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	return H<<8 | z
a:
	return b
g:
	d = l0
	goto d
i:
	l = j
	goto j
l:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		b = c
		goto a
	}
	f = A
	g = c
	h = 2
e:
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if 1 < uint32(B-3) {
		e = g
		i = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if q == 0 {
		e = g
		i = h
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if k == 0 {
		e = g
		i = h
		goto b
	}
	if h == 1 {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if C != 0 {
		goto n
	}
	e = k
	i = 1
b:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if r == 0 {
		goto f
	}
	switch B - 5 {
	case 0, 9:
		goto f
	default:
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if I != 17 {
		f = r
		g = e
		h = i
		goto e
	}
f:
	if f == d {
		b = e
		goto a
	}
	s = f
o:
	D = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if D != 0 {
		f = D
		g = e
		h = i
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if t == 0 {
		b = e
		goto a
	}
	if t != d {
		s = t
		goto o
	}
	b = e
	goto a
k:
	if x&6 != 0 {
		goto l
	}
	if n != 18 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o == 0 {
		b = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if y == 0 {
		b = c
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	return G<<8 | y
n:
	b = C<<8 | k
	goto a
m:
	return k<<8 + g
}
func Fn13282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, h, i, e, d, p, q, r, s, b, t, u int32
	var g, v, w, x, y, z int32
	var j float64
	var f int64
	k = m.G0
	c = k - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n < 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if 0 <= i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8774186
	Fn13230(m, l0, 13, 9315432, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, c+32)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8592135
	Fn13230(m, l0, 23, 9315432, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	j = base.F64_convert_i32_u(i)
	e = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q - 1
	Fn13234(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto i
	}
d:
	Fn13234(m, l0, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	Fn13234(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)+132))
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12269(m, v, 0, w, 12, g+136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, l, n, o, h, i, e, d, p, q, r, s, b, t, u int32
	var g, v, w, x, y, z int32
	var j float64
	var f int64
	k = m.G0
	c = k - 48
	m.G0 = c
	if l0 == 0 {
		goto b
	}
	if l1 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if n < 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if 0 <= i {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8649157
	Fn13230(m, l0, 14, 9315432, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, c+32)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8592135
	Fn13230(m, l0, 23, 9315432, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
g:
	j = base.F64_convert_i32_u(i)
	e = *(*int32)(unsafe.Add(a, uint32(h)+200))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if d == 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	p = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q - 1
	Fn13234(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	s = *(*int32)(unsafe.Add(a, _consts[134]))
	b = m.T0[s].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 15
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g != 0 {
		goto i
	}
d:
	Fn13234(m, l0, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
h:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	Fn13234(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)+132))
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12269(m, v, 0, w, 12, g+136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, t, b, u, v, w, x, y, z, d, A, h, B, C, i, j int32
	var k, D, l, n, o, p, e, f, E, F, q, G, r, s, H, c int32
	var I, J, K, L, N int32
	g = 0
	t = m.G0
	b = t - 48
	m.G0 = b
	if l0 == g {
		goto b
	}
	switch l1 {
	case 0:
		goto e
	case 1:
		goto d
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503873
	Fn13230(m, l0, 12, 9315432, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d <= 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	switch B - 1 {
	case 0, 8:
		goto h
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = Fn13281(m, l0, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn13234(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto d
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8592135
	Fn13230(m, l0, 23, 9315432, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
h:
	i = 1
	j = d - i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != i {
		goto i
	}
	l = g
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l
	n = k + j<<2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	e = 9357320
	f = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if f == p {
		c = e
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == 0 {
		c = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = 1
	if uint32(r) < uint32(G-r) {
		c = e
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if s == 0 {
		c = e
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = H
c:
	I = Fn13261(m, l0, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13234(m, l0, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13235(m, L, o)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
i:
	D = *(*int32)(unsafe.Add(a, uint32(k+d<<2-8)))
	l = D
	goto j
}
func Fn13345(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, c, x, f, d, y, e, n, z, A, B, C, g, h, o int32
	var D, E, F, G, i, j, p, H, I, J, K, k, l, q, L, N int32
	var O, P, r, s, Q, R, t, u, b, S int32
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto d
	}
	c = -2
	if l0 == 0 {
		b = c
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if x == 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y != l0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	switch e - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		b = c
		goto a
	default:
	}
	if e == 666 {
		goto c
	}
	if e != 42 {
		b = c
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if n != 0 {
		goto e
	}
	g = d
	h = f
f:
	o = *(*int32)(unsafe.Add(a, uint32(g)+68))
	if o != 0 {
		goto g
	}
	i = g
	j = h
h:
	p = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if p != 0 {
		goto i
	}
	k = i
	l = j
j:
	q = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if q != 0 {
		goto k
	}
	r = k
	s = l
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[s].(func(*base.Module, int32, int32))(m, Q, r)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = t
	if e == 113 {
		goto m
	}
	u = t
n:
	b = u
a:
	S = m.G0
	m.G0 = S + 32
	return b
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[f].(func(*base.Module, int32, int32))(m, z, n)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		g = C
		h = B
		goto f
	}
b:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[h].(func(*base.Module, int32, int32))(m, D, o)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = G
	j = F
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[j].(func(*base.Module, int32, int32))(m, H, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = K
	l = J
	goto j
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[l].(func(*base.Module, int32, int32))(m, L, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = P
	s = O
	goto l
m:
	u = -3
	goto n
}
func Fn13372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, d, A, g, e, b, h, i, p, q, j, r, s, t, B, u int32
	var v, k, l, n, C, o, f, D, E, F, G, w, H, I, J, K int32
	var x, y, c, L int32
	_ = J
	z = m.G0
	d = z - 16
	m.G0 = d
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l3
	g = d + 12
	e = m.G0
	b = e + -64
	m.G0 = b
	h = -2
	i = d + 8
	if i == 0 {
		c = h
		goto a
	}
	if g == 0 {
		c = h
		goto a
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if base.B2i32(l2 == p)&base.B2i32(q != p) != 0 {
		c = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if j != 0 {
		goto c
	}
	r = 1
d:
	if r == 0 {
		c = h
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	t = Fn13357(m, e+-56)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if t != 0 {
		c = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if l0|j != 0 {
		goto e
	}
	u = e + -4
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u
	v = 0
	k = q
	l = j
g:
	if v == 0 {
		goto h
	}
	n = l
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C == 0 {
		goto j
	}
	o = k
k:
	f = Fn13358(m, e+-56, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if f == 0 {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = G + o
	*(*int32)(unsafe.Add(a, uint32(i))) = F - w
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	I = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(g))) = H - (I + n)
	J = Fn13360(m, e+-56)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	switch f - 1 {
	case 0:
		c = 0
		goto a
	case 1:
		goto m
	default:
	}
	if w != 0 {
		goto n
	}
	x = -3
o:
	if f == -5 {
		goto p
	}
	y = f
q:
	c = y
a:
	m.G0 = b - -64
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = L
	m.G0 = d + 16
	return c
c:
	r = l0
	goto d
b:
	return 0
e:
	u = l0
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	n = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	o = 0
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	v = E
	k = o
	l = n
	goto g
m:
	c = -3
	goto a
n:
	x = f
	goto o
p:
	y = x
	goto q
}
func Fn13550(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, d, b, z, o, A, p, B, C, D, q, E, F, G, H, I int32
	var j, J, r, s, t, K, L, N, O, k, P, Q, l, h, R, S int32
	var T, i, U, V, W, X, Y, Z, aa, ab, e, ac, ad, n, ae, u int32
	var v, w, f, g, c int32
	var x int64
	_ = N
	y = m.G0
	d = y - 32
	m.G0 = d
	b = -1
	if l0 == 0 {
		c = b
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 0 {
		c = b
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	A = base.B2i32(o == 1)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = A
	if o == 1 {
		c = b
		goto b
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = p
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == p {
		goto i
	}
	F = Fn14002(m, l0, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	L = *(*int32)(unsafe.Add(a, uint32(K)+68))
	N = m.T0[L].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = 0
	if l0 == k {
		l = k
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != 0 {
		l = k
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	l = Q
e:
	if l != 0 {
		goto f
	}
	h = 0
	if l0 == h {
		i = h
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != 0 {
		i = h
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if S != 0 {
		i = h
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	i = base.B2i32(T == 0)
d:
	if i != 0 {
		goto f
	}
	e = 1
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if ac != 1 {
		c = e
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ad != 0 {
		c = e
		goto b
	}
	n = Fn15018(m)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if n == 0 {
		f = e
		g = 2
		goto c
	}
	u = 2
	if n&-8388608 == 16777216 {
		goto k
	}
	v = 1
l:
	if n < 0 {
		goto m
	}
	w = v
n:
	f = e
	g = w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = g
	c = f
b:
	m.G0 = d + 32
	return c
i:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8988676, 5169, 8842670)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	Fn15028(m, 20, 144, q, q)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		f = b
		g = 1
		goto c
	}
a:
	return 0
j:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if H != 1 {
		c = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if I != 0 {
		c = b
		goto b
	}
	j = Fn15018(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if j == 0 {
		f = b
		g = 2
		goto c
	}
	r = 2
	if j&-8388608 == 16777216 {
		goto o
	}
	s = 1
p:
	if j < 0 {
		goto q
	}
	t = s
r:
	f = b
	g = t
	goto c
o:
	s = r
	goto p
q:
	t = r
	goto r
f:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2017)))
	if U&1 == 0 {
		goto h
	}
	V = Fn14275(m)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != 0 {
		goto h
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	X = Fn13552(m, l0, d+12, 9084)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	e = X
	goto g
h:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	aa = m.T0[Z].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	e = aa
	goto g
k:
	v = u
	goto l
m:
	w = u
	goto n
}
func Fn13644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, d, l, n, o, b, p, q, r, e, s, t, u, v, w int32
	var x, y, f, z, A, B, C, D, E, F, G, H, g, I, J, K int32
	var L, N, O, P, Q, R, h, c, S, T, i, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _, _, _, _, _ = n, t, A, J, V, ab
	if l1 == 0 {
		goto c
	}
	b = Fn14296(m, 23331332)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	v = Fn14304(m, b, 108, 3, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v <= 0 {
		goto e
	}
	switch l2 - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8989168, 424, 8831208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 20, 124, g, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14297(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
c:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8989168, 400, 8831208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 20, 786690, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn14297(m, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8989168, 406, 8831208)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 20, 524295, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn14297(m, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8989168, 411, 8831208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 20, 524290, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn14297(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return 0
b:
	if c == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	Y = Fn13640(m, X, c, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15665(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn14297(m, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	return Y
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	Q = Fn16215(m, b, L, N, O, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	h = 524297
	c = Q
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+672))
	E = Fn17031(m, b, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 524301
	c = E
	goto b
h:
	Fn15026(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn15027(m, 8989168, 428, 8831208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 20, h, i, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn14297(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
}
func Fn13661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, f, q, r, s, t, u, v, e, w, g, h, x, y, i int32
	var j, k, z, c, A, B, C, D, l, E, F, n, o, G, H, d int32
	p = m.G0
	b = p - 816
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+41)))
	if q&1 == 0 {
		goto e
	}
	i = f
f:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(i)+64))
	if k == j {
		d = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, l1, l2, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if c == 0 {
		d = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+664))
	if B != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	E = *(*int32)(unsafe.Add(a, uint32(l)+108))
	*(*int32)(unsafe.Add(a, uint32(l)+108)) = E + 1
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != 0 {
		goto h
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(o)+41)))
	if G&2 != 0 {
		d = c
		goto b
	}
	Fn13662(m, o, c)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	d = c
b:
	m.G0 = b + 816
	return d
a:
	d = 0
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if 32 < uint32(l2) {
		goto a
	}
	if l2 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = l2
	s = *(*int32)(unsafe.Add(a, uint32(f)+604))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if base.B2i32(t == 1) == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	e = Fn15805(m, v, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	if e != 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	x = *(*int32)(unsafe.Add(a, uint32(h)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+92)) = x + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2596))
	i = y
	goto f
i:
	base.MemoryCopy(m, b+596, l1, l2)
	goto j
c:
	return 0
k:
	g = *(*int32)(unsafe.Add(a, uint32(e)+800))
	*(*int32)(unsafe.Add(a, uint32(e)+800)) = g + 1
	if g <= 0 {
		goto a
	}
	d = e
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 0 {
		goto a
	}
	Fn13655(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(c)+800))
	*(*int32)(unsafe.Add(a, uint32(c)+800)) = n + 1
	if n <= 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, j, s, b, t, u, v, w, x, y, d, k, l, z, A int32
	var B, C, n, D, E, F, e, o, G, g, f, p, h, H, I, J int32
	var K, L, N, c, i, O int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto f
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+2604))
	if s != 0 {
		goto g
	}
h:
	b = 1
	t = Fn15949(m, l2, base.I64_extend_i32_u(j)&255, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	d = y + 1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2500))
	if uint32(k) <= uint32(d) {
		c = b
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2676))
	if l != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2512))
	if n == 0 {
		goto k
	}
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch E - 21 {
	case 0, 1:
		goto m
	case 2:
		e = n
		goto c
	default:
		c = b
	}
b:
	i = c
d:
	O = m.G0
	m.G0 = O + 32
	return i
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j&255 != 21 {
		c = 1
		goto b
	}
	goto h
a:
	return 0
i:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8984097, 340, 8765062)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	goto d
e:
	if f == 0 {
		c = b
		goto b
	}
	p = k - d
	if uint32(f) < uint32(p) {
		goto n
	}
	h = p
o:
	H = Fn15950(m, l2, h)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if H == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = N + h
	c = b
	goto b
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+2660))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	B = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, z, A, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	f = B
	goto e
k:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2516))
	if D == 0 {
		c = b
		goto b
	}
	goto l
c:
	if e == 0 {
		c = b
		goto b
	}
	o = e - 1
	if e&o == 0 {
		goto q
	}
	G = base.I32_rem_u_s(d, e)
	g = G
r:
	if g == 0 {
		c = b
		goto b
	}
	f = e - g
	goto e
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+2516))
	e = F
	goto c
q:
	g = o & d
	goto r
n:
	h = f
	goto o
p:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8984097, 403, 8765062)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	i = 0
	goto d
}
func Fn13957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, c, b, j, k, g, l, h, v, w, n, x, d, e, o, p int32
	var f, y, z, q, A, B, C, r, D, s, t, E, F, G, H, u int32
	var I int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b != i-1 {
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	k = c + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + b
	if b == j {
		goto a
	}
	if b&1 == 0 {
		d = b
		e = k
		goto b
	}
	g = b - 1
	l = 2
	h = c + l
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch v {
	case 0:
		goto j
	case 1:
		n = l
		goto d
	default:
		d = g
		e = h
	}
b:
	o = 1
	if b != o {
		goto k
	}
l:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2224)))
	if E&1 == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2012)))
	if F&8 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+2224)) = 1
e:
	return o
a:
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	Fn15027(m, 8979220, 585, 8551856)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	u = 0
	Fn13998(m, l0, 50, 110, u, u)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	return 0
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+2224))
	*(*int32)(unsafe.Add(a, uint32(l0)+2224)) = x | n
	d = g
	e = h
	goto b
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if w&4 == 0 {
		d = g
		e = h
		goto b
	}
	n = 1
	goto d
k:
	p = d
	f = e
m:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch y {
	case 0:
		goto n
	case 1:
		q = 2
		goto f
	default:
	}
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	switch B {
	case 0:
		goto o
	case 1:
		r = 2
		goto h
	default:
	}
i:
	s = 2
	t = p - s
	if t != 0 {
		p = t
		f = f + s
		goto m
	}
	goto l
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+2224))
	*(*int32)(unsafe.Add(a, uint32(l0)+2224)) = A | q
	goto g
n:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if z&4 == 0 {
		goto g
	}
	q = 1
	goto f
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+2224))
	*(*int32)(unsafe.Add(a, uint32(l0)+2224)) = D | r
	goto i
o:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2009)))
	if C&4 == 0 {
		goto i
	}
	r = 1
	goto h
c:
	return 0
}
func Fn14344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, G, H, l, e, n, o, c, I, u, J, v, h, K, f, w int32
	var d, L, x, p, y, z, N, A, B, i, q, O, P, b, j, k int32
	var Q, C, D, r, s, E, F, g int32
	t = 0
	if l2 == t {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = l1
	e = l2
	n = H
	o = G
	c = t
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = n - o
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = n - J
	if uint32(u) < uint32(v) {
		goto e
	}
	h = v
f:
	if h == 0 {
		goto g
	}
h:
	if uint32(h) < uint32(e) {
		goto i
	}
	b = e
j:
	if b != 0 {
		goto k
	}
l:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(j-k) < uint32(b) {
		s = k
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = Q + b
	if uint32(j) < uint32(C) {
		s = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	D = b + k
	if j != D {
		goto m
	}
	r = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = r
	s = r
b:
	E = b + c
	F = e - b
	if F != 0 {
		l = l + b
		e = F
		n = j
		o = s
		c = E
		goto d
	}
	g = E
a:
	return g
c:
	return 0
e:
	h = u
	goto f
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if K&8 == 0 {
		g = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	w = e + f
	if uint32(f) < uint32(w) {
		goto o
	}
	if f == 0 {
		g = c
		goto a
	}
	q = f
p:
	O = Fn14345(m, l0+4, q)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto q
	}
	if O == 0 {
		g = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	goto h
o:
	d = f
r:
	if 2147483646 < uint32(d) {
		g = c
		goto a
	}
	if uint32(d) <= 536870911 {
		goto s
	}
	x = 2147483647
	p = 5
	y = base.I32_div_u_s(d, p)
	z = 3
	N = base.I32_div_u_s((d-y*p)<<(uint(z)%32)&248, p)
	A = y<<(uint(z)%32) + N
	if uint32(x) <= uint32(A) {
		goto t
	}
	B = A
u:
	i = B
v:
	if uint32(i) < uint32(w) {
		d = i
		goto r
	}
	q = i
	goto p
s:
	L = base.I32_div_u_s(d<<3, int32(5))
	i = L
	goto v
t:
	B = x
	goto u
q:
	return 0
i:
	b = h
	goto j
k:
	base.MemoryCopy(m, o+I, l, b)
	goto l
m:
	r = D
	goto n
}
func Fn15288(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, p, q, r, g, s, h, i, t, u, v, w, x, d int32
	var y, z, j, A, B, C, e, D, E, F, k, G, f, H, I, J int32
	var K, l, L, N, O, P, Q, R, S, T, U, V, W, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn14150(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	h = c + 8
	i = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 23383644 {
		goto d
	}
	w = Fn15271(m, i, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = w
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d <= 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+72))
	e = Fn14101(m, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	f = Fn14210(m, e, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14154(m, e)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if f <= 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = Fn16134(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = Fn14171(m, l0, P, 16, c, R, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S != 0 {
		n = 1
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, U, f, 8983707, 217)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	Fn14151(m, c)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	n = 0
i:
	m.G0 = b + 16
	return n
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8983707, 187, 8855717)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 5, 524301, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	u = Fn15273(m, i, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto e
f:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8983707, 193, 8855717)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 5, 524301, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	Fn15026(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Fn15027(m, 8983707, 202, 8855717)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 5, 106, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	Fn15026(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn15027(m, 8983707, 211, 8855717)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 5, 106, l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, p, q, r, s, g, t, h, e, u, f, v, w, x int32
	var i, y, z, A, B, j, C, D, E, F, G, H, k, I, J, K int32
	var l, n, L, N, d int32
	var O, P, Q, R, S, T, U int64
	o = m.G0
	b = o - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	p = Fn15365(m, b+16, b+12, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	h = 1
	e = b + 24
	u = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u | h
	f = Fn14799(m, e, b+20)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f <= 0 {
		goto d
	}
	A = Fn16134(m, 408)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = Fn14171(m, l0, A, j, C, D, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = h
		goto b
	}
	Fn15026(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15027(m, 8983728, 192, 8855683)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 16, 524301, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15910(m, J, f, 8983728, 193)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = j
e:
	n = 0
	if l != 16 {
		d = n
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn14151(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	d = n
b:
	m.G0 = b + 80
	return d
a:
	return 0
c:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8983728, 171, 8855683)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 16, 142, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	goto b
d:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8983728, 186, 8855683)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 16, 524304, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = z
	goto e
}
func Fn15422(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, Q, f, R, g, c, d, S, h, T, i int32
	var U, V, j, W, X, b, k, Y, Z, l, aa, ab, n, ac, ad, o int64
	var ae, af, p, ag, ah, q, ai, aj, r, ak, al, s, am, an, t, ao int64
	var ap, u, aq, ar, v, as, at, w, au, av, x, aw, ax, y, ay, az int64
	var z, aA, aB, A, aC, aD, B, aE, aF, C, aG, aH, D, aI, aJ, E int64
	var aK, aL, F, aM, aN, G, aO, aP, H, aQ, aR, I, aS, aT, J, aU int64
	var aV, K, L, aW, N, aX, O, P int64
	_ = R
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = e + Q
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	U = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	V = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+4)))
	j = U + (V + base.I64_extend_i32_u(base.B2i32(uint32(f) < uint32(e))))
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(j)
	W = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	X = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	b = 32
	k = W + (X + int64(uint64(j)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(k)
	Y = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	Z = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	l = Y + (Z + int64(uint64(k)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(l)
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+16)))
	ab = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	n = aa + (ab + int64(uint64(l)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(n)
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+20)))
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+20)))
	o = ac + (ad + int64(uint64(n)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(o)
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+24)))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+24)))
	p = ae + (af + int64(uint64(o)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(p)
	ag = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	ah = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+28)))
	q = ag + (ah + int64(uint64(p)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(q)
	ai = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+32)))
	aj = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+32)))
	r = ai + (aj + int64(uint64(q)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(r)
	ak = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+36)))
	al = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+36)))
	s = ak + (al + int64(uint64(r)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(s)
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+40)))
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+40)))
	t = am + (an + int64(uint64(s)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(t)
	ao = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+44)))
	ap = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+44)))
	u = ao + (ap + int64(uint64(t)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(u)
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+48)))
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+48)))
	v = aq + (ar + int64(uint64(u)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(v)
	as = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+52)))
	at = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+52)))
	w = as + (at + int64(uint64(v)>>(uint(b)%64)))
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(w)
	R = 23417424
	au = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	av = int64(*(*uint32)(unsafe.Add(a, _consts[136])))
	x = au - av
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(x)
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[137])))
	y = aw + x>>(uint(b)%64) - ax
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(y)
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	az = int64(*(*uint32)(unsafe.Add(a, _consts[138])))
	z = ay + y>>(uint(b)%64) - az
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(z)
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	aB = int64(*(*uint32)(unsafe.Add(a, _consts[139])))
	A = aA + z>>(uint(b)%64) - aB
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(A)
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[140])))
	B = aC + A>>(uint(b)%64) - aD
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(B)
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[141])))
	C = aE + B>>(uint(b)%64) - aF
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(C)
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+24)))
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[142])))
	D = aG + C>>(uint(b)%64) - aH
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(D)
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	aJ = int64(*(*uint32)(unsafe.Add(a, _consts[143])))
	E = aI + D>>(uint(b)%64) - aJ
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(E)
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+32)))
	aL = int64(*(*uint32)(unsafe.Add(a, _consts[144])))
	F = aK + E>>(uint(b)%64) - aL
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(F)
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+36)))
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[145])))
	G = aM + F>>(uint(b)%64) - aN
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(G)
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+40)))
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[146])))
	H = aO + G>>(uint(b)%64) - aP
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(H)
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	aR = int64(*(*uint32)(unsafe.Add(a, _consts[147])))
	I = aQ + H>>(uint(b)%64) - aR
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(I)
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+48)))
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[148])))
	J = aS + I>>(uint(b)%64) - aT
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(J)
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+52)))
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[149])))
	K = aU + J>>(uint(b)%64) - aV
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(K)
	g = base.I32_wrap_i64(int64(uint64(w)>>(uint(b)%64))) + base.I32_wrap_i64(int64(uint64(K)>>(uint(b)%64)))
	c = 0
	L = 0
	for {
		d = l0 + c
		S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
		aW = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
		N = base.I64_extend_i32_u(S&g) + (L + aW)
		*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(N)
		h = d + 4
		T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
		aX = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
		O = 32
		P = base.I64_extend_i32_u(T&g) + (aX + int64(uint64(N)>>(uint(O)%64)))
		*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(P)
		i = c + 8
		if i != 56 {
			c = i
			L = int64(uint64(P) >> (uint(O) % 64))
			continue
		}
		break
		break
	}
	return
}
func Fn15484(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, b, v, n, c, w, x, y, z, A, o, B, C, D, d int32
	var E, F, G, h, H, p, q, r, I, J, K, L, s, N, O, P int32
	var i, Q, R, S, j, T, e, f, U, k, l, V, t int32
	g = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if v != 0 {
		goto d
	}
	d = Fn14198(m, 23329804)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p != 0 {
		goto f
	}
	Fn15026(m)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15027(m, 8974298, 170, 9162858)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	j = 0
	Fn15028(m, 6, 118, j, j)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	e = j
	f = d
b:
	Fn14170(m, f)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	k = 0
	l = e
c:
	Fn15206(m, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	t = k
g:
	m.G0 = b + 16
	return t
d:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	c = Fn15214(m, l0, 135, 9062501, 8638262)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if c == 0 {
		e = c
		f = g
		goto b
	}
	x = Fn15196(m, c, b+12, b+8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		e = c
		f = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = Fn14168(m, b+4, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, C, 8974298, 149)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if o == 0 {
		e = c
		f = g
		goto b
	}
	k = o
	l = c
	goto c
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8974298, 155, 9162858)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 6, 524301, h, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	t = h
	goto g
f:
	q = *(*int32)(unsafe.Add(a, uint32(p)+40))
	if q != 0 {
		goto h
	}
	Fn15026(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Fn15027(m, 8974298, 166, 9162858)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 144, i, i)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	e = i
	f = d
	goto b
h:
	r = 0
	I = m.T0[q].(func(*base.Module, int32, int32) int32)(m, d, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		goto i
	}
	Fn15026(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Fn15027(m, 8974298, 162, 9162858)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	s = 0
	Fn15028(m, 6, 146, s, s)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = r
	f = d
	goto b
i:
	k = d
	l = r
	goto c
}
func Fn15579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var u, b, g, v, h, w, n, o, p, i, x, j, y, z, c, d int32
	var q, A, f, B, e, r, C, s, D, k, E, F, G, H, l int32
	var I, J, K, L, N, O, t, P, Q int64
	u = m.G0
	b = u - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l4
	g = Fn15176(m, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	if l0 != 0 {
		goto c
	}
	o = h
	p = 9357320
d:
	i = Fn15501(m, l8, 9191747, l9)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		l = h
		goto b
	}
	j = Fn15497(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15503(m, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if j == 0 {
		l = h
		goto b
	}
	c = b + 32
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(c))) = 8512598
	d = b + 12
	if l2|l3 != 0 {
		goto e
	}
	q = 9357320
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8473252
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	I = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = J
	f = b + 12
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b + 140
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = 8600437
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	e = b + 12
	r = 0
	if g == r {
		s = r
		goto g
	}
	C = Fn28022(m, g)
	a = m.M
	s = C
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8445663
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = O
	k = b + 12
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	t = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(k))) = t
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	F = Fn15499(m, j, l7, l6, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15498(m, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = base.B2i32(F == 1)
b:
	m.G0 = b + 144
	return l
a:
	return 0
c:
	if l1 != -1 {
		goto h
	}
	w = Fn28022(m, l0)
	a = m.M
	n = w
i:
	o = n
	p = l0
	goto d
h:
	n = l1
	goto i
e:
	q = l2
	goto f
}
func Fn15741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, b, p, q, g, r, h, s, t, i, u, j, v, w, k, x int32
	var d, l, e, n, y, z, A, B, f, C, D, E, F, G, c int32
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 32 {
		goto c
	}
	if h == 32768 {
		goto c
	}
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1130, 8404762)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 151, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = -1
b:
	m.G0 = b + 32
	return c
d:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1124, 8404762)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 786690, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = -1
		goto b
	}
a:
	return 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l != 0 {
		goto f
	}
	e = 9357320
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if n == 0 {
		goto h
	}
	f = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, j, l1, l2, l3, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if 0 < f {
		c = f
		goto b
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1150, 8404762)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn15028(m, 6, 234, 8560604, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = f
	goto b
e:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1135, 8404762)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 6, 150, k, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = -2
	goto b
f:
	e = l
	goto g
h:
	Fn15026(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15027(m, 8986183, 1142, 8404762)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn15028(m, 6, 237, 8560604, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = -2
	goto b
}
func Fn15982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, b, h, f, i, u, j, k, v, w, x, l, y, c, g int32
	var z, n, A, B, o, C, D, E, p, F, q, r, d, G, s int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto d
	}
	s = 4
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	return 1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch t - 1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	Fn15026(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn15027(m, 8978721, 262, 8456992)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 15, 124, p, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	return 0
b:
	if d != 0 {
		goto h
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = G
	goto e
c:
	r = q - 4
	if r != 0 {
		goto j
	}
k:
	d = 4
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 4 < uint32(c) {
		q = c
		goto c
	}
	if c == 4 {
		d = c
		goto b
	}
	g = c
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if z == 0 {
		goto m
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8978721, 156, 8608522)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 15, 126, o, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	return 0
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if 4 < uint32(b) {
		q = b
		goto c
	}
	h = l1 + b
	if b != 4 {
		goto n
	}
o:
	v = int32(*(*int8)(unsafe.Add(a, uint32(h-1))))
	if 0 <= v {
		d = b
		goto b
	}
p:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8978721, 156, 8608522)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 15, 126, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 4
	return 0
n:
	f = h
	i = 4 - b
q:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if u != 0 {
		goto p
	}
	j = 1
	k = i - j
	if k != 0 {
		f = f + j
		i = k
		goto q
	}
	goto o
a:
	return 0
m:
	n = g + 1
	if n != 4 {
		g = n
		goto l
	}
	d = c
	goto b
j:
	base.MemoryFill(m, e+4, int32(0), r)
	goto k
h:
	base.MemoryCopy(m, e, l1, d)
	goto i
}
func Fn16212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, s, t, b, d, j, u, k, v, e, w, x, y, l, z int32
	var A, B, n, C, f, D, g, h, o, E, F, G, i, H, I, J int32
	var K, L, N, p, O, c, P int32
	q = m.G0
	m.G0 = q - 32
	r = m.G0
	if r < 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if s != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if o != 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if G == 0 {
		goto c
	}
	i = Fn15484(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		c = 0
		goto b
	}
	I = Fn14169(m, i, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14170(m, i)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = I
b:
	P = m.G0
	m.G0 = P + 32
	return c
f:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = m.G0
	b = t - 16
	m.G0 = b
	d = 23542272
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto j
	}
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8980007, 69, 8935351)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 13, 196, n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
k:
	g = -1
d:
	m.G0 = b + 16
	c = g
	goto b
e:
	Fn15206(m, e)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if f == -1 {
		d = d + 8
		goto i
	}
	g = f
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2147483647
	if l1 != 0 {
		goto l
	}
	k = 0
m:
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = Fn15214(m, l0, 135, j, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	x = Fn15196(m, e, l1, b+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		f = l
		goto e
	}
	Fn15206(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = l ^ 2147483647
	goto d
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = u
	goto m
a:
	return 0
n:
	f = -1
	goto e
c:
	Fn15026(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn15027(m, 8980007, 127, 8704632)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 13, 167, p, p)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	c = -1
	goto b
h:
	E = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = E
	goto b
}
func Fn16320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, c, d, u, v, w, x, y, z, A, B, C, D, h int32
	var i, E, j, k, F, G, H, I, l, f, n, J, o, p, e int32
	var g, q, K, r int64
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = t - 1
	g = 0
d:
	d = c + 1
	u = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(uint32(u-48) < 10) == 0 {
		goto e
	}
	q = int64(*(*int8)(unsafe.Add(a, uint32(d))))
	K = base.I64_div_u_s(-9223372036854775761-q, int64(10))
	if K < g {
		goto f
	}
	r = g*10 + q - 48
	D = int32(*(*int8)(unsafe.Add(a, uint32(c+2))))
	if uint32(D-48) < 10 {
		c = d
		g = r
		goto d
	}
	h = c + 2
	i = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	if uint32(i) <= 127 {
		goto g
	}
	j = 0
h:
	if j != 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if k == 0 {
		goto b
	}
	if k == 44 {
		goto b
	}
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8986130, 116, 8617833)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn15028(m, 55, 105, 8560041, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	e = 0
c:
	m.G0 = b + 48
	return e
e:
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8986130, 103, 8617833)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn15028(m, 55, 105, 8560041, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = 0
		goto c
	}
a:
	return 0
f:
	Fn15026(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn15027(m, 8986130, 109, 8617833)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn15028(m, 55, 108, 8497699, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = 0
	goto c
b:
	l = d
i:
	f = l + 1
	n = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if uint32(n) <= 127 {
		goto j
	}
	o = 0
k:
	if o != 0 {
		l = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = r
	e = p
	goto c
g:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[150]))))
	j = base.B2i32(8&E != 0)
	goto h
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[150]))))
	o = base.B2i32(8&J != 0)
	goto k
}
func Fn16383(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, k, s, t, u, c, v, w, x, l, n, y, z, f, o int32
	var g, d, A, B, C, D, p, q, e, h, E, F, i, G, H, I int32
	var J, j int32
	r = m.G0
	b = r - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = Fn15723(m, l0, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn15178(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c <= 0 {
		goto b
	}
	w = Fn16466(m, l0, b+8)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		goto b
	}
	l = -1
	if l0 == 0 {
		f = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if base.B2i32(n != 912)&base.B2i32(n != 6) != 0 {
		f = l
		goto c
	}
	y = Fn15725(m, l0, -1, 49648, 4103, 0, b+4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = y
c:
	if f <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch o + 4 {
	case 0:
		goto f
	default:
		g = o
	case 3:
		goto g
	}
h:
	if 1 < uint32(g+3) {
		h = g
		goto d
	}
	d = -1
i:
	A = Fn15690(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A - c - 2
	C = Fn15652(m, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if C&7 == 1 {
		goto j
	}
	e = p
k:
	if e < 0 {
		goto b
	}
	if uint32(e) <= uint32(d) {
		h = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	h = d
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = Fn16382(m, E, F, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	H = Fn14159(m, i, 23546596, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn16413(m, i)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = H
e:
	m.G0 = b + 16
	return j
b:
	j = 0
	goto e
a:
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = c
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = -3
	d = c
	goto i
j:
	q = p - 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	e = q
	goto k
l:
	j = 0
	goto e
}
func Fn16403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var l, b, f, n, o, p, q, d, r, h, s, t, u, v, w, x int32
	var y, z, A, B, C, e, i, D, g, E, F, j, G, H, I, J int32
	var K, c int32
	var k, L, N int64
	l = m.G0
	b = l - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l3
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = Fn16463(m, f, b+212)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if p != 6 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q == 0 {
		goto h
	}
	e = b + 32
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 128
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(e))) = 8894237
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(i))) = k
	D = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	L = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = N
	g = 0
	E = Fn15719(m, f, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E <= 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if j == 0 {
		c = g
		goto b
	}
	if l3 != 0 {
		goto i
	}
j:
	if l4 != 0 {
		goto k
	}
c:
	c = 3
b:
	m.G0 = b + 224
	return c
a:
	return 0
f:
	c = 0
	goto b
g:
	c = 2
	goto b
d:
	Fn14151(m, d)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	c = 0
	goto b
h:
	d = Fn16383(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if d == 0 {
		c = 0
		goto b
	}
	if l4 == 0 {
		goto e
	}
	h = Fn14149(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	t = Fn16134(m, 912)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn14240(m, l4, t, 16, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto e
	}
	Fn14151(m, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14151(m, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
	goto b
e:
	z = Fn16134(m, 912)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn14240(m, l3, z, 16, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == 0 {
		goto d
	}
	c = 3
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 80
	G = Fn14237(m, b+220, b+12, j)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		c = g
		goto b
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 80
	I = Fn14237(m, b+216, b+12, j)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		c = g
		goto b
	}
	goto c
	goto c
}
func Fn16461(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, dR, c, dS, d, dT, dU, l, F, G, H, dV, bC, dW, I int32
	var r, bD, bE, bF, J, bG, bH, K, L, bI, bJ, N, O, bK, P, Q int32
	var bL, R, S, bM, bN, bO, bP, bQ, bR, bS, bT, dX, T, bU, bV, U int32
	var bW, V, W, bX, X, Y, bY, Z, aa, bZ, b0, ab, q, n, ac, ad int32
	var ae, dY, b1, dZ, af, s, b2, b3, b4, ag, b5, b6, ah, ai, b7, b8 int32
	var aj, ak, b9, al, am, ca, an, ao, cb, cc, cd, ce, cf, cg, ch, ci int32
	var d0, ap, cj, ck, aq, cl, ar, as, cm, at, au, cn, av, aw, co, cp int32
	var ax, cq, d1, cr, f, t, d2, d3, d4, u, v, d5, d6, d7, g, ay int32
	var az, aA, d8, cs, d9, aB, w, ct, cu, cv, aC, cw, cx, aD, aE, cy int32
	var cz, aF, aG, cA, aH, aI, cB, aJ, aK, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, ea, aL, cK, cL, aM, cM, aN, aO, cN, aP, aQ, cO, aR, aS, cP int32
	var cQ, aT, cR, cS, eb, cT, ec, cU, h, x, ed, ee, ef, y, z, eg int32
	var eh, ei, i, aU, aV, aW, ej, cV, ek, aX, A, cW, cX, cY, aY, cZ int32
	var c0, aZ, a0, c1, c2, a1, a2, c3, a3, a4, c4, a5, a6, c5, c6, c7 int32
	var c8, c9, da, db, dc, el, a7, dd, de, a8, df, a9, ba, dg, bb, bc int32
	var dh, bd, be, di, dj, bf, dk, dl, em, dm, en, dn, j, o, eo, ep int32
	var eq, B, C, er, es, et, k, bg, bh, bi, eu, do, ev, bj, D, dp int32
	var dq, dr, bk, ds, dt, bl, bm, du, dv, bn, bo, dw, bp, bq, dx, br int32
	var bs, dy, dz, dA, dB, dC, dD, dE, dF, ew, bt, dG, dH, bu, dI, bv int32
	var bw, dJ, bx, by, dK, bz, bA, dL, dM, bB, dN, dO, dP, ex, dQ, E int32
	var p, ey, ez, eA int32
	e = 0
	b = Fn16511(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
p:
	c = Fn16511(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	d = Fn16511(m)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if d != 0 {
		goto s
	}
t:
	if b == 0 {
		p = e
		goto b
	}
	if c == 0 {
		p = e
		goto b
	}
	if d == 0 {
		p = e
		goto b
	}
	Fn16460(m, l0, b, c, d)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l != 0 {
		goto u
	}
	q = e
v:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n != 0 {
		goto w
	}
	cq = e
x:
	if q < cq {
		E = e
		goto c
	}
	if c == 0 {
		goto y
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	cr = d1
z:
	if 0 < cr {
		goto A
	}
B:
	if b == 0 {
		goto C
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)))
	cU = ec
D:
	if 0 < cU {
		goto E
	}
F:
	if d == 0 {
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)))
	dn = en
H:
	if dn <= 0 {
		p = 1
		goto b
	}
	j = 0
I:
	o = 0
	if d == o {
		B = o
		goto d
	}
	if j < 0 {
		B = o
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d)))
	if eo <= j {
		B = o
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+j<<2)))
	B = eq
d:
	if B != 0 {
		goto J
	}
	dN = o
K:
	if q < dN {
		E = o
		goto c
	}
	dO = 1
	dP = j + dO
	if d == 0 {
		goto L
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	dQ = ex
M:
	if dP < dQ {
		j = dP
		goto I
	}
	p = dO
b:
	Fn16515(m, b)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn16515(m, c)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn16515(m, d)
	a = m.M
	eA = m.ExcPending
	if eA == 0 {
		return p
	}
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10394
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10394
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10394
	goto t
u:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(l)+4))
	H = G - 1
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if dV&4 != 0 {
		goto N
	}
	if G == 0 {
		goto O
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(dX+H<<2)))
	bU = 0
	bV = 16
	U = int32(uint32(T) >> (uint(bV) % 32))
	if U != 0 {
		goto P
	}
	bW = bU
Q:
	if U != 0 {
		goto R
	}
	V = T
S:
	W = int32(uint32(V) >> 8)
	if W != 0 {
		goto T
	}
	bX = 0
U:
	if W != 0 {
		goto V
	}
	X = V
W:
	Y = int32(uint32(X) >> 4)
	if Y != 0 {
		goto X
	}
	bY = 0
Y:
	if Y != 0 {
		goto Z
	}
	Z = X
aa:
	aa = int32(uint32(Z) >> 2)
	if aa != 0 {
		goto ab
	}
	bZ = 0
ac:
	if aa != 0 {
		goto ad
	}
	b0 = Z
ae:
	ab = H<<5 | base.B2i32(T != bU) | bW | bX | bY | bZ + base.B2i32(1 < uint32(b0))
j:
	q = ab
	goto v
N:
	bC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 0 < bC {
		goto af
	}
	bS = F
ag:
	if G != 0 {
		goto ah
	}
	bT = 0
ai:
	ab = bT
	goto j
af:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	I = dW
	r = H
	bD = F
	bE = bC
	bF = F
aj:
	if r != 0 {
		goto ak
	}
	J = -1
al:
	bG = 0
	bH = 16
	K = *(*int32)(unsafe.Add(a, uint32(I)))
	L = int32(uint32(K) >> (uint(bH) % 32))
	if L != 0 {
		goto am
	}
	bI = bG
an:
	bJ = 0
	if L != 0 {
		goto ao
	}
	N = K
ap:
	O = int32(uint32(N) >> 8)
	if O != 0 {
		goto aq
	}
	bK = bJ
ar:
	if O != 0 {
		goto as
	}
	P = N
at:
	Q = int32(uint32(P) >> 4)
	if Q != 0 {
		goto au
	}
	bL = 0
av:
	if Q != 0 {
		goto aw
	}
	R = P
ax:
	S = int32(uint32(R) >> 2)
	if S != 0 {
		goto ay
	}
	bM = 0
az:
	if S != 0 {
		goto aA
	}
	bN = R
aB:
	if r != 0 {
		goto aC
	}
	bO = bI | base.B2i32(K != bJ) | bK | bL | bM + base.B2i32(1 < uint32(bN))
aD:
	bP = (J^-1)&32 + bD + bO
	bQ = 1
	bR = bE - bQ
	if bR != 0 {
		I = I + 4
		r = r - bQ
		bD = bP
		bE = bR
		bF = J
		goto aj
	}
	bS = bP
	goto ag
ak:
	J = bF
	goto al
am:
	bI = bH
	goto an
ao:
	N = L
	goto ap
aq:
	bK = 8
	goto ar
as:
	P = O
	goto at
au:
	bL = 4
	goto av
aw:
	R = Q
	goto ax
ay:
	bM = 2
	goto az
aA:
	bN = S
	goto aB
aC:
	bO = bG
	goto aD
ah:
	bT = bS
	goto ai
O:
	ab = 0
	goto j
P:
	bW = bV
	goto Q
R:
	V = U
	goto S
T:
	bX = 8
	goto U
V:
	X = W
	goto W
X:
	bY = 4
	goto Y
Z:
	Z = Y
	goto aa
ab:
	bZ = 2
	goto ac
ad:
	b0 = aa
	goto ae
c:
	p = E
	goto b
w:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = ad - 1
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if dY&4 != 0 {
		goto aE
	}
	if ad == 0 {
		goto aF
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	ap = *(*int32)(unsafe.Add(a, uint32(d0+ae<<2)))
	cj = 0
	ck = 16
	aq = int32(uint32(ap) >> (uint(ck) % 32))
	if aq != 0 {
		goto aG
	}
	cl = cj
aH:
	if aq != 0 {
		goto aI
	}
	ar = ap
aJ:
	as = int32(uint32(ar) >> 8)
	if as != 0 {
		goto aK
	}
	cm = 0
aL:
	if as != 0 {
		goto aM
	}
	at = ar
aN:
	au = int32(uint32(at) >> 4)
	if au != 0 {
		goto aO
	}
	cn = 0
aP:
	if au != 0 {
		goto aQ
	}
	av = at
aR:
	aw = int32(uint32(av) >> 2)
	if aw != 0 {
		goto aS
	}
	co = 0
aT:
	if aw != 0 {
		goto aU
	}
	cp = av
aV:
	ax = ae<<5 | base.B2i32(ap != cj) | cl | cm | cn | co + base.B2i32(1 < uint32(cp))
k:
	cq = ax
	goto x
aE:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 0 < b1 {
		goto aW
	}
	ch = ac
aX:
	if ad != 0 {
		goto aY
	}
	ci = 0
aZ:
	ax = ci
	goto k
aW:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	af = dZ
	s = ae
	b2 = ac
	b3 = b1
	b4 = ac
a0:
	if s != 0 {
		goto a1
	}
	ag = -1
a2:
	b5 = 0
	b6 = 16
	ah = *(*int32)(unsafe.Add(a, uint32(af)))
	ai = int32(uint32(ah) >> (uint(b6) % 32))
	if ai != 0 {
		goto a3
	}
	b7 = b5
a4:
	b8 = 0
	if ai != 0 {
		goto a5
	}
	aj = ah
a6:
	ak = int32(uint32(aj) >> 8)
	if ak != 0 {
		goto a7
	}
	b9 = b8
a8:
	if ak != 0 {
		goto a9
	}
	al = aj
ba:
	am = int32(uint32(al) >> 4)
	if am != 0 {
		goto bb
	}
	ca = 0
bc:
	if am != 0 {
		goto bd
	}
	an = al
be:
	ao = int32(uint32(an) >> 2)
	if ao != 0 {
		goto bf
	}
	cb = 0
bg:
	if ao != 0 {
		goto bh
	}
	cc = an
bi:
	if s != 0 {
		goto bj
	}
	cd = b7 | base.B2i32(ah != b8) | b9 | ca | cb + base.B2i32(1 < uint32(cc))
bk:
	ce = (ag^-1)&32 + b2 + cd
	cf = 1
	cg = b3 - cf
	if cg != 0 {
		af = af + 4
		s = s - cf
		b2 = ce
		b3 = cg
		b4 = ag
		goto a0
	}
	ch = ce
	goto aX
a1:
	ag = b4
	goto a2
a3:
	b7 = b6
	goto a4
a5:
	aj = ai
	goto a6
a7:
	b9 = 8
	goto a8
a9:
	al = ak
	goto ba
bb:
	ca = 4
	goto bc
bd:
	an = am
	goto be
bf:
	cb = 2
	goto bg
bh:
	cc = ao
	goto bi
bj:
	cd = b5
	goto bk
aY:
	ci = ch
	goto aZ
aF:
	ax = 0
	goto k
aG:
	cl = ck
	goto aH
aI:
	ar = aq
	goto aJ
aK:
	cm = 8
	goto aL
aM:
	at = as
	goto aN
aO:
	cn = 4
	goto aP
aQ:
	av = au
	goto aR
aS:
	co = 2
	goto aT
aU:
	cp = aw
	goto aV
y:
	cr = -1
	goto z
A:
	f = 0
bl:
	t = 0
	if c == t {
		u = t
		goto e
	}
	if f < 0 {
		u = t
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d2 <= f {
		u = t
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+f<<2)))
	u = d4
e:
	if u != 0 {
		goto bm
	}
	cR = e
bn:
	if q < cR {
		E = e
		goto c
	}
	cS = f + 1
	if c == 0 {
		goto bo
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	cT = eb
bp:
	if cS < cT {
		f = cS
		goto bl
	}
	goto B
bm:
	v = 0
	if c == v {
		g = v
		goto f
	}
	if f < 0 {
		g = v
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if d5 <= f {
		g = v
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+f<<2)))
	g = d7
f:
	ay = 0
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = az - 1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if d8&4 != 0 {
		goto bq
	}
	if az == 0 {
		goto br
	}
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = *(*int32)(unsafe.Add(a, uint32(ea+aA<<2)))
	cK = 0
	cL = 16
	aM = int32(uint32(aL) >> (uint(cL) % 32))
	if aM != 0 {
		goto bs
	}
	cM = cK
bt:
	if aM != 0 {
		goto bu
	}
	aN = aL
bv:
	aO = int32(uint32(aN) >> 8)
	if aO != 0 {
		goto bw
	}
	cN = 0
bx:
	if aO != 0 {
		goto by
	}
	aP = aN
bz:
	aQ = int32(uint32(aP) >> 4)
	if aQ != 0 {
		goto bA
	}
	cO = 0
bB:
	if aQ != 0 {
		goto bC
	}
	aR = aP
bD:
	aS = int32(uint32(aR) >> 2)
	if aS != 0 {
		goto bE
	}
	cP = 0
bF:
	if aS != 0 {
		goto bG
	}
	cQ = aR
bH:
	aT = aA<<5 | base.B2i32(aL != cK) | cM | cN | cO | cP + base.B2i32(1 < uint32(cQ))
l:
	cR = aT
	goto bn
bq:
	cs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 0 < cs {
		goto bI
	}
	cI = ay
bJ:
	if az != 0 {
		goto bK
	}
	cJ = 0
bL:
	aT = cJ
	goto l
bI:
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	aB = d9
	w = aA
	ct = ay
	cu = cs
	cv = ay
bM:
	if w != 0 {
		goto bN
	}
	aC = -1
bO:
	cw = 0
	cx = 16
	aD = *(*int32)(unsafe.Add(a, uint32(aB)))
	aE = int32(uint32(aD) >> (uint(cx) % 32))
	if aE != 0 {
		goto bP
	}
	cy = cw
bQ:
	cz = 0
	if aE != 0 {
		goto bR
	}
	aF = aD
bS:
	aG = int32(uint32(aF) >> 8)
	if aG != 0 {
		goto bT
	}
	cA = cz
bU:
	if aG != 0 {
		goto bV
	}
	aH = aF
bW:
	aI = int32(uint32(aH) >> 4)
	if aI != 0 {
		goto bX
	}
	cB = 0
bY:
	if aI != 0 {
		goto bZ
	}
	aJ = aH
b0:
	aK = int32(uint32(aJ) >> 2)
	if aK != 0 {
		goto b1
	}
	cC = 0
b2:
	if aK != 0 {
		goto b3
	}
	cD = aJ
b4:
	if w != 0 {
		goto b5
	}
	cE = cy | base.B2i32(aD != cz) | cA | cB | cC + base.B2i32(1 < uint32(cD))
b6:
	cF = (aC^-1)&32 + ct + cE
	cG = 1
	cH = cu - cG
	if cH != 0 {
		aB = aB + 4
		w = w - cG
		ct = cF
		cu = cH
		cv = aC
		goto bM
	}
	cI = cF
	goto bJ
bN:
	aC = cv
	goto bO
bP:
	cy = cx
	goto bQ
bR:
	aF = aE
	goto bS
bT:
	cA = 8
	goto bU
bV:
	aH = aG
	goto bW
bX:
	cB = 4
	goto bY
bZ:
	aJ = aI
	goto b0
b1:
	cC = 2
	goto b2
b3:
	cD = aK
	goto b4
b5:
	cE = cw
	goto b6
bK:
	cJ = cI
	goto bL
br:
	aT = 0
	goto l
bs:
	cM = cL
	goto bt
bu:
	aN = aM
	goto bv
bw:
	cN = 8
	goto bx
by:
	aP = aO
	goto bz
bA:
	cO = 4
	goto bB
bC:
	aR = aQ
	goto bD
bE:
	cP = 2
	goto bF
bG:
	cQ = aS
	goto bH
bo:
	cT = -1
	goto bp
C:
	cU = -1
	goto D
E:
	h = 0
b7:
	x = 0
	if b == x {
		y = x
		goto g
	}
	if h < 0 {
		y = x
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)))
	if ed <= h {
		y = x
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+h<<2)))
	y = ef
g:
	if y != 0 {
		goto b8
	}
	dk = e
b9:
	if q < dk {
		E = e
		goto c
	}
	dl = h + 1
	if b == 0 {
		goto ca
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)))
	dm = em
cb:
	if dl < dm {
		h = dl
		goto b7
	}
	goto F
b8:
	z = 0
	if b == z {
		i = z
		goto h
	}
	if h < 0 {
		i = z
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)))
	if eg <= h {
		i = z
		goto h
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(eh+h<<2)))
	i = ei
h:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aW = aV - 1
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if ej&4 != 0 {
		goto cc
	}
	if aV == 0 {
		goto cd
	}
	el = *(*int32)(unsafe.Add(a, uint32(i)))
	a7 = *(*int32)(unsafe.Add(a, uint32(el+aW<<2)))
	dd = 0
	de = 16
	a8 = int32(uint32(a7) >> (uint(de) % 32))
	if a8 != 0 {
		goto ce
	}
	df = dd
cf:
	if a8 != 0 {
		goto cg
	}
	a9 = a7
ch:
	ba = int32(uint32(a9) >> 8)
	if ba != 0 {
		goto ci
	}
	dg = 0
cj:
	if ba != 0 {
		goto ck
	}
	bb = a9
cl:
	bc = int32(uint32(bb) >> 4)
	if bc != 0 {
		goto cm
	}
	dh = 0
cn:
	if bc != 0 {
		goto co
	}
	bd = bb
cp:
	be = int32(uint32(bd) >> 2)
	if be != 0 {
		goto cq
	}
	di = 0
cr:
	if be != 0 {
		goto cs
	}
	dj = bd
ct:
	bf = aW<<5 | base.B2i32(a7 != dd) | df | dg | dh | di + base.B2i32(1 < uint32(dj))
m:
	dk = bf
	goto b9
cc:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if 0 < cV {
		goto cu
	}
	db = aU
cv:
	if aV != 0 {
		goto cw
	}
	dc = 0
cx:
	bf = dc
	goto m
cu:
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = ek
	A = aW
	cW = aU
	cX = cV
	cY = aU
cy:
	if A != 0 {
		goto cz
	}
	aY = -1
cA:
	cZ = 0
	c0 = 16
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	a0 = int32(uint32(aZ) >> (uint(c0) % 32))
	if a0 != 0 {
		goto cB
	}
	c1 = cZ
cC:
	c2 = 0
	if a0 != 0 {
		goto cD
	}
	a1 = aZ
cE:
	a2 = int32(uint32(a1) >> 8)
	if a2 != 0 {
		goto cF
	}
	c3 = c2
cG:
	if a2 != 0 {
		goto cH
	}
	a3 = a1
cI:
	a4 = int32(uint32(a3) >> 4)
	if a4 != 0 {
		goto cJ
	}
	c4 = 0
cK:
	if a4 != 0 {
		goto cL
	}
	a5 = a3
cM:
	a6 = int32(uint32(a5) >> 2)
	if a6 != 0 {
		goto cN
	}
	c5 = 0
cO:
	if a6 != 0 {
		goto cP
	}
	c6 = a5
cQ:
	if A != 0 {
		goto cR
	}
	c7 = c1 | base.B2i32(aZ != c2) | c3 | c4 | c5 + base.B2i32(1 < uint32(c6))
cS:
	c8 = (aY^-1)&32 + cW + c7
	c9 = 1
	da = cX - c9
	if da != 0 {
		aX = aX + 4
		A = A - c9
		cW = c8
		cX = da
		cY = aY
		goto cy
	}
	db = c8
	goto cv
cz:
	aY = cY
	goto cA
cB:
	c1 = c0
	goto cC
cD:
	a1 = a0
	goto cE
cF:
	c3 = 8
	goto cG
cH:
	a3 = a2
	goto cI
cJ:
	c4 = 4
	goto cK
cL:
	a5 = a4
	goto cM
cN:
	c5 = 2
	goto cO
cP:
	c6 = a6
	goto cQ
cR:
	c7 = cZ
	goto cS
cw:
	dc = db
	goto cx
cd:
	bf = 0
	goto m
ce:
	df = de
	goto cf
cg:
	a9 = a8
	goto ch
ci:
	dg = 8
	goto cj
ck:
	bb = ba
	goto cl
cm:
	dh = 4
	goto cn
co:
	bd = bc
	goto cp
cq:
	di = 2
	goto cr
cs:
	dj = be
	goto ct
ca:
	dm = -1
	goto cb
G:
	dn = -1
	goto H
J:
	C = 0
	if d == C {
		k = C
		goto i
	}
	if j < 0 {
		k = C
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if er <= j {
		k = C
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es+j<<2)))
	k = et
i:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bi = bh - 1
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if eu&4 != 0 {
		goto cT
	}
	if bh == 0 {
		goto cU
	}
	ew = *(*int32)(unsafe.Add(a, uint32(k)))
	bt = *(*int32)(unsafe.Add(a, uint32(ew+bi<<2)))
	dG = 0
	dH = 16
	bu = int32(uint32(bt) >> (uint(dH) % 32))
	if bu != 0 {
		goto cV
	}
	dI = dG
cW:
	if bu != 0 {
		goto cX
	}
	bv = bt
cY:
	bw = int32(uint32(bv) >> 8)
	if bw != 0 {
		goto cZ
	}
	dJ = 0
c0:
	if bw != 0 {
		goto c1
	}
	bx = bv
c2:
	by = int32(uint32(bx) >> 4)
	if by != 0 {
		goto c3
	}
	dK = 0
c4:
	if by != 0 {
		goto c5
	}
	bz = bx
c6:
	bA = int32(uint32(bz) >> 2)
	if bA != 0 {
		goto c7
	}
	dL = 0
c8:
	if bA != 0 {
		goto c9
	}
	dM = bz
da:
	bB = bi<<5 | base.B2i32(bt != dG) | dI | dJ | dK | dL + base.B2i32(1 < uint32(dM))
n:
	dN = bB
	goto K
cT:
	do = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 0 < do {
		goto db
	}
	dE = bg
dc:
	if bh != 0 {
		goto dd
	}
	dF = 0
de:
	bB = dF
	goto n
db:
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	bj = ev
	D = bi
	dp = bg
	dq = do
	dr = bg
df:
	if D != 0 {
		goto dg
	}
	bk = -1
dh:
	ds = 0
	dt = 16
	bl = *(*int32)(unsafe.Add(a, uint32(bj)))
	bm = int32(uint32(bl) >> (uint(dt) % 32))
	if bm != 0 {
		goto di
	}
	du = ds
dj:
	dv = 0
	if bm != 0 {
		goto dk
	}
	bn = bl
dl:
	bo = int32(uint32(bn) >> 8)
	if bo != 0 {
		goto dm
	}
	dw = dv
dn:
	if bo != 0 {
		goto do
	}
	bp = bn
dp:
	bq = int32(uint32(bp) >> 4)
	if bq != 0 {
		goto dq
	}
	dx = 0
dr:
	if bq != 0 {
		goto ds
	}
	br = bp
dt:
	bs = int32(uint32(br) >> 2)
	if bs != 0 {
		goto du
	}
	dy = 0
dv:
	if bs != 0 {
		goto dw
	}
	dz = br
dx:
	if D != 0 {
		goto dy
	}
	dA = du | base.B2i32(bl != dv) | dw | dx | dy + base.B2i32(1 < uint32(dz))
dz:
	dB = (bk^-1)&32 + dp + dA
	dC = 1
	dD = dq - dC
	if dD != 0 {
		bj = bj + 4
		D = D - dC
		dp = dB
		dq = dD
		dr = bk
		goto df
	}
	dE = dB
	goto dc
dg:
	bk = dr
	goto dh
di:
	du = dt
	goto dj
dk:
	bn = bm
	goto dl
dm:
	dw = 8
	goto dn
do:
	bp = bo
	goto dp
dq:
	dx = 4
	goto dr
ds:
	br = bq
	goto dt
du:
	dy = 2
	goto dv
dw:
	dz = bs
	goto dx
dy:
	dA = ds
	goto dz
dd:
	dF = dE
	goto de
cU:
	bB = 0
	goto n
cV:
	dI = dH
	goto cW
cX:
	bv = bu
	goto cY
cZ:
	dJ = 8
	goto c0
c1:
	bx = bw
	goto c2
c3:
	dK = 4
	goto c4
c5:
	bz = by
	goto c6
c7:
	dL = 2
	goto c8
c9:
	dM = bA
	goto da
L:
	dQ = -1
	goto M
}
func Fn16861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, b, h, i, d, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, y, z, A, B, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto a
	}
	h = Fn28015(m, b, 9104459)
	a = m.M
	if h == 0 {
		goto b
	}
	i = Fn28015(m, b, 8780740)
	a = m.M
	if i == 0 {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d != 121 {
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if k == 0 {
		goto b
	}
e:
	l = Fn28015(m, b, 9046899)
	a = m.M
	if l == 0 {
		goto b
	}
	n = Fn28015(m, b, 8537989)
	a = m.M
	if n != 0 {
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 255
h:
	f = 1
i:
	m.G0 = c + 16
	return f
a:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	Fn15027(m, 8982278, 291, 8705014)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	e = 0
	Fn15028(m, 34, 104, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9156698
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = 9156747
	Fn15024(m, 4, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	f = e
	goto i
g:
	o = Fn28015(m, b, 9107552)
	a = m.M
	if o == 0 {
		goto c
	}
	p = Fn28015(m, b, 8800673)
	a = m.M
	if p == 0 {
		goto c
	}
	if d != 110 {
		goto j
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if t == 0 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if u != 111 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if v != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto h
f:
	if d != 89 {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if j != 0 {
		goto e
	}
	goto b
j:
	if d != 78 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if q == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if r != 79 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if s == 0 {
		goto c
	}
	goto a
d:
	return 0
}
func Fn17244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, e, j, k, l, n, o int32
	var y, z, f, g, A, p, b, B, c, C, d, D, q, E, F, r int64
	var G, s, H, t, I, u, J, v, K, w, L, x, N, O, P, Q int64
	var R, S, T, U int64
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	i = l1 + h&15<<4
	y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	z = *(*int64)(unsafe.Add(a, uint32(i)))
	f = z
	e = 14
	j = h
	g = y
	for {
		k = l1 + j&-16
		A = *(*int64)(unsafe.Add(a, uint32(k)+8))
		p = 4
		b = A ^ (f<<60 | int64(uint64(g)>>(uint(p)%64)))
		B = *(*int64)(unsafe.Add(a, uint32(k)))
		c = B ^ int64(uint64(f)>>(uint(p)%64))
		C = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&15<<2)+uint32(_consts[151]))))
		d = c ^ C<<32
		if base.B2i32(e == -1) == 0 {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
			n = 15
			o = l1 + l&n<<4
			D = *(*int64)(unsafe.Add(a, uint32(o)+8))
			q = 4
			E = *(*int64)(unsafe.Add(a, uint32(o)))
			F = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)&n<<2)+uint32(_consts[151]))))
			f = E ^ int64(uint64(d)>>(uint(q)%64)) ^ F<<32
			e = e - 1
			j = l
			g = D ^ (c<<60 | int64(uint64(b)>>(uint(q)%64)))
			continue
		}
		break
		break
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+15)) = uint8(b)
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(c)
	r = 8
	G = int64(uint64(b) >> (uint(r) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+14)) = uint8(G)
	s = 16
	H = int64(uint64(b) >> (uint(s) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+13)) = uint8(H)
	t = 24
	I = int64(uint64(b) >> (uint(t) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(I)
	u = 32
	J = int64(uint64(b) >> (uint(u) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(J)
	v = 40
	K = int64(uint64(b) >> (uint(v) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+10)) = uint8(K)
	w = 48
	L = int64(uint64(b) >> (uint(w) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+9)) = uint8(L)
	x = 56
	N = int64(uint64(b) >> (uint(x) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(N)
	O = int64(uint64(c) >> (uint(r) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(O)
	P = int64(uint64(c) >> (uint(s) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(P)
	Q = int64(uint64(c) >> (uint(t) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(Q)
	R = int64(uint64(d) >> (uint(u) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(R)
	S = int64(uint64(d) >> (uint(v) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(S)
	T = int64(uint64(d) >> (uint(w) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(T)
	U = int64(uint64(d) >> (uint(x) % 64))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	return
}
func Fn17606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var d, k, l, e, n, o, p, q, r, s, f, t, u, v, b, w int32
	var x, y, g, h, z, A, B, C, i, D, E, F, G, H, I, J int32
	var K, L, j, c, N int32
	d = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < d {
		goto d
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = e
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	o = n&237 | l6<<1
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(o)
	if l3 != 0 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if x&4 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = 2
	if uint32(g) < uint32(y-g) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if h == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+32, l0, h)
b:
	if l1 != 0 {
		goto f
	}
g:
	K = Fn17607(m, l0, l5)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	j = K
h:
	c = j
c:
	N = m.G0
	m.G0 = N + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if p == 1 {
		goto b
	}
	if uint32(l4) <= 16 {
		goto i
	}
j:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8980702, 680, 8426713)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 109, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	goto c
k:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	v = u | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(v)
	b = 0
	w = base.B2i32(l4 == b)
	if w == b {
		goto l
	}
m:
	if l4 == b {
		goto b
	}
	base.MemoryCopy(m, l0, l3, l4)
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l4 == q {
		goto k
	}
	goto j
a:
	return 0
l:
	base.MemoryCopy(m, l0+32, l3, l4)
	goto m
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if z&32 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l2
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		j = d
		goto h
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	J = I | 8
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(J)
	goto g
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l2 == A {
		goto o
	}
	Fn15026(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn15027(m, 8980702, 178, 8717213)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 105, i, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto c
}
func Fn18556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, c, q, r, s, i, t, u, f, v, j, w, x, y, g, z int32
	var k, l, A, B, d, e, C, D, E, n, o, F, G, H, I, J int32
	var K, L, N, h, O, b int32
	p = m.G0
	c = p - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch q {
	case 0:
		goto d
	case 1:
		goto e
	default:
		b = 0
	}
b:
	m.G0 = c + 16
	return b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 == 0 {
		goto f
	}
	if uint32(l3) < uint32(i) {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		goto h
	}
i:
	Fn15026(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn15027(m, 8984384, 446, 8778698)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 57, 128, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = g
	goto b
d:
	r = Fn18557(m, l0, l1, l2, l3)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		b = r
		goto b
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	b = 1
	goto b
g:
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8984384, 547, 8778860)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 57, 106, f, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	b = f
	goto b
j:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l != 0 {
		goto k
	}
	d = k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	e = Fn15905(m, d, 8984384, 552)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		b = k
		goto b
	}
	D = Fn18557(m, l0, e, c+12, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if D == 0 {
		goto m
	}
	o = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = Fn17159(m, l1, F, e, n, G, H, I, J, o)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		h = o
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	h = 1
c:
	Fn15915(m, e, n, 8984384, 569)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	b = h
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if w != 0 {
		goto j
	}
	goto i
k:
	A = Fn14868(m, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = int32(uint32(A+7) >> 3)
	goto l
m:
	h = 0
	goto c
}
func Fn18672(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, c, h, i, d, e, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	var E, F, G, H int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn15906(m, 64, 8976763, 68)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
e:
	return 0
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1074790400
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c != 0 {
		goto f
	}
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto h
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = Fn17145(m, k, l, b+16, b+20)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = Fn17145(m, p, q, b+8, b+12)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		E = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
		G = *(*int64)(unsafe.Add(a, uint32(l0)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
		H = *(*int64)(unsafe.Add(a, uint32(l0)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
		t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
		return b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15908(m, u, 8976763, 86)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn15079(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn15908(m, y, 8976763, 97)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15910(m, A, B, 8976763, 99)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1074790400
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1048576
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn15908(m, b, 8976763, 89)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto e
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h == 0 {
		goto i
	}
j:
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i + 1
	goto j
h:
	e = Fn15919(m, d, 8976763, 114)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if e == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn18893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, ad, d, ae, af, ag, ah, h, z, ai, aj, A, ak, al, e, B int32
	var C, b, D, am, an, E, ao, c, ap, aq, ar, as, F, q, i, at int32
	var f, G, H, I, au, av, r, s, J, K, L, N, O, j, k, P int32
	var Q, t, l, aw, g, R, S, T, ax, ay, u, v, U, V, W, X int32
	var Y, n, o, az, aA, aB, Z, aC, aD, w, x, aa, ab, aE, aF, p int32
	var aG, ac int32
	_ = as
	y = 0
	if l1&135 == y {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	d = Fn14379(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	if d != 0 {
		goto o
	}
	ac = y
p:
	return ac
n:
	return 1
a:
	return 0
o:
	if l1&4 != 0 {
		goto q
	}
	h = 1
r:
	if l1&2 == 0 {
		e = h
		goto b
	}
	if l2 == 1 {
		goto s
	}
	A = 0
	if h == A {
		e = A
		goto b
	}
	ak = Fn14834(m, l0, d)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	e = base.B2i32(ak != 0)
b:
	if l1&1 != 0 {
		goto t
	}
	x = e
u:
	aa = 3
	if l1&aa != aa {
		p = x
		goto e
	}
	ab = 0
	if x == ab {
		p = ab
		goto e
	}
	aE = Fn14836(m, l0, d)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	p = base.B2i32(aE != 0)
e:
	Fn14383(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	ac = p
	goto p
q:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ag = Fn14732(m, af, d)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	h = base.B2i32(ag != 0)
	goto r
s:
	z = 0
	if h == z {
		e = z
		goto b
	}
	ai = Fn14833(m, l0, d)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	e = base.B2i32(ai != 0)
	goto b
t:
	B = 0
	if e == B {
		p = B
		goto e
	}
	if l0 == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == 0 {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D != 0 {
		goto v
	}
f:
	Fn15026(m)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn15027(m, 8974535, 33, 8724348)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	E = 0
	Fn15028(m, 53, 786690, E, E)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	w = 0
j:
	x = base.B2i32(w != 0)
	goto u
v:
	c = Fn14410(m, D)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	aq = Fn14497(m, c, 1)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto a
	}
	if aq == 0 {
		goto g
	}
	as = 23346280
	if b == 0 {
		goto w
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if q != 0 {
		goto x
	}
	i = 1
y:
	at = *(*int32)(unsafe.Add(a, _consts[152]))
	if q != at {
		j = i
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = *(*int32)(unsafe.Add(a, _consts[153]))
	if G < f {
		j = i
		goto c
	}
	if q != 0 {
		goto z
	}
	H = -1
A:
	if f < G {
		goto k
	}
	if f <= 0 {
		goto B
	}
	I = f<<2 - 4
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	av = *(*int32)(unsafe.Add(a, _consts[154]))
	r = I + au
	s = av + I
	J = f + 1
C:
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(L) < uint32(K) {
		j = i
		goto c
	}
	if uint32(K) < uint32(L) {
		goto k
	}
	N = 4
	O = J - 1
	if 2 <= O {
		r = r - N
		s = s - N
		J = O
		goto C
	}
	k = 0
h:
	if k < 0 {
		goto l
	}
	if c != 0 {
		goto D
	}
	P = 0
E:
	if P == 0 {
		goto F
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 0 {
		goto G
	}
	l = 1
H:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != aw {
		n = l
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R < g {
		n = l
		goto d
	}
	if t != 0 {
		goto I
	}
	S = -1
J:
	if g < R {
		goto m
	}
	if g <= 0 {
		goto K
	}
	T = g<<2 - 4
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	u = T + ax
	v = ay + T
	U = g + 1
L:
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(W) < uint32(V) {
		n = l
		goto d
	}
	if uint32(V) < uint32(W) {
		goto m
	}
	X = 4
	Y = U - 1
	if 2 <= Y {
		u = u - X
		v = v - X
		U = Y
		goto L
	}
	o = 0
i:
	if 0 <= o {
		goto l
	}
	Fn14406(m, c)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	w = 1
	goto j
g:
	Fn14406(m, c)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	w = 0
	goto j
l:
	Fn15026(m)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn15027(m, 8974535, 43, 8724348)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Z = 0
	Fn15028(m, 53, 113, Z, Z)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto g
w:
	if b != 0 {
		goto M
	}
	F = 1
N:
	k = F
	goto h
M:
	F = -1
	goto N
x:
	i = -1
	goto y
c:
	k = j
	goto h
z:
	H = 1
	goto A
k:
	j = H
	goto c
B:
	k = 0
	goto h
D:
	P = b
	goto E
F:
	if b != 0 {
		goto O
	}
	Q = base.B2i32(c != 0)
P:
	o = Q
	goto i
O:
	Q = -1
	goto P
G:
	l = -1
	goto H
d:
	o = n
	goto i
I:
	S = 1
	goto J
m:
	n = S
	goto d
K:
	o = 0
	goto i
}
func Fn18942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, p, q, e, r, s, t, u, f, v, g, h, b, w, c int32
	var i, x, y, j, z, A, B, k, C, D, E, F, G, l, H, I int32
	var J, K, L, N, O, P, Q, n, R, S int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if z != 4 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn15908(m, D, 8977227, 217)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	l = Fn15919(m, G, 8977227, 218)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	if l != 0 {
		goto b
	}
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if o != 5 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15915(m, s, t, 8977227, 201)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 1
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(g) <= uint32(f) {
		goto h
	}
	h = g
i:
	b = Fn15905(m, h, 8977227, 205)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i != 0 {
		goto k
	}
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	goto e
g:
	Fn15026(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn15027(m, 8977227, 198, 8995924)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524550, e, e)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return 0
	}
a:
	return 0
h:
	h = f
	goto i
j:
	return 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	base.MemoryCopy(m, b, x, i)
	goto l
b:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if I == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	N = Fn17137(m, l0+16, J, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	Fn15026(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn15027(m, 8977227, 224, 8995924)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn15028(m, 57, 524550, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
f:
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8977227, 214, 8995924)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn15028(m, 57, 524550, k, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return 0
c:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return base.B2i32(S != 0)
}
func Fn19054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, am, f, g, B, h, C, an, D, E, i, ao, ap, aq, ar int32
	var F, j, G, as, H, I, k, J, l, K, at, L, N, n, O, P int32
	var au, Q, av, aw, R, ax, ay, o, az, aA, S, p, T, aB, U, V int32
	var q, r, aC, aD, aE, aF, aG, W, s, X, aH, Y, Z, t, aa, aI int32
	var aJ, ab, u, ac, aK, ad, ae, v, aL, aM, af, aN, aO, ag, w, ah int32
	var aP, ai, aj, x, aQ, aR, ak, y, aS, e, d, aT, z, aU, aV, al int32
	var aW, aX, aY, aZ, b int32
	var a0, a1, a2, a3, a4, a5, a6, a7 int64
	A = 0
	c = l0 + 48
	am = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = am & 61440
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l1 == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if B == 0 {
		goto g
	}
	h = l1
	C = B
r:
	an = Fn28015(m, 8507953, C)
	a = m.M
	if an == 0 {
		goto s
	}
	D = h + 20
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E != 0 {
		h = D
		C = E
		goto r
	}
g:
	i = 0
t:
	if i != 0 {
		goto u
	}
	if l1 == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if J == 0 {
		goto h
	}
	l = l1
	K = J
v:
	at = Fn28015(m, 8507853, K)
	a = m.M
	if at == 0 {
		goto w
	}
	L = l + 20
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N != 0 {
		l = L
		K = N
		goto v
	}
h:
	n = 0
x:
	if n == 0 {
		goto d
	}
	if g != 0 {
		O = n
		goto i
	}
	return 0
a:
	return b
d:
	if l1 == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S == 0 {
		goto j
	}
	p = l1
	T = S
y:
	aB = Fn28015(m, 8773900, T)
	a = m.M
	if aB == 0 {
		goto z
	}
	U = p + 20
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if V != 0 {
		p = U
		T = V
		goto y
	}
j:
	q = 0
A:
	if q != 0 {
		goto B
	}
C:
	if l1 == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	if W == 0 {
		goto k
	}
	s = l1
	X = W
D:
	aH = Fn28015(m, 8397636, X)
	a = m.M
	if aH == 0 {
		goto E
	}
	Y = s + 20
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		s = Y
		X = Z
		goto D
	}
k:
	t = 0
F:
	if t != 0 {
		goto G
	}
H:
	if l1 == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ab == 0 {
		goto l
	}
	u = l1
	ac = ab
I:
	aK = Fn28015(m, 8445334, ac)
	a = m.M
	if aK == 0 {
		goto J
	}
	ad = u + 20
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae != 0 {
		u = ad
		ac = ae
		goto I
	}
l:
	v = 0
K:
	if v == 0 {
		goto e
	}
	if f == 4096 {
		goto L
	}
M:
	aN = Fn15994(m, v, 9172866)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
	if aN != 0 {
		goto e
	}
	return 0
i:
	P = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = Fn14403(m, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == 1 {
		goto N
	}
O:
	ay = Fn16446(m, Q)
	a = m.M
	o = ay
m:
	az = Fn15976(m, O, o)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto b
	}
	if az != 0 {
		goto d
	}
	return 0
s:
	i = h
	goto t
u:
	if g == 0 {
		b = A
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = Fn14403(m, ao)
	a = m.M
	aq = Fn15976(m, i, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto b
	}
	if aq == 0 {
		b = A
		goto a
	}
	if l1 == 0 {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	if F == 0 {
		goto n
	}
	j = l1
	G = F
P:
	as = Fn28015(m, 8507853, G)
	a = m.M
	if as == 0 {
		goto Q
	}
	H = j + 20
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I != 0 {
		j = H
		G = I
		goto P
	}
n:
	k = 0
R:
	if k == 0 {
		goto d
	}
	O = k
	goto i
b:
	return 0
Q:
	k = j
	goto R
w:
	n = l
	goto x
N:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	R = Fn16528(m, aw)
	a = m.M
	if R <= 0 {
		o = P
		goto m
	}
	ax = Fn16471(m, Q)
	a = m.M
	if ax < R+2 {
		o = P
		goto m
	}
	goto O
z:
	q = p
	goto A
B:
	r = 0
	if g == r {
		b = r
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aD = Fn14403(m, aC)
	a = m.M
	aE = base.I32_div_s(aD+7, int32(8))
	aF = Fn15976(m, q, aE)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if aF == 0 {
		b = r
		goto a
	}
	goto C
E:
	t = s
	goto F
G:
	aa = 0
	aI = Fn15976(m, t, aa)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto b
	}
	if aI == 0 {
		b = aa
		goto a
	}
	goto H
e:
	if l1 == 0 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto o
	}
	w = l1
	ah = ag
S:
	aP = Fn28015(m, 8445317, ah)
	a = m.M
	if aP == 0 {
		goto T
	}
	ai = w + 20
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		w = ai
		ah = aj
		goto S
	}
o:
	x = 0
U:
	if x == 0 {
		goto p
	}
	if f != 4096 {
		goto p
	}
	if c == 0 {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	aR = *(*int32)(unsafe.Add(a, _consts[155]))
	a4 = *(*int64)(unsafe.Add(a, uint32(c)))
	a5 = *(*int64)(unsafe.Add(a, _consts[156]))
	a6 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	a7 = *(*int64)(unsafe.Add(a, _consts[157]))
	ak = base.B2i32(base.I64_extend_i32_u(aQ^aR)|(a4^a5|(a6^a7)) == 0)
W:
	if ak != 0 {
		goto f
	}
	y = 0
	if c == y {
		goto X
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	e = aS
Y:
	switch e - 672 {
	case 0:
		goto Z
	case 1:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	default:
	}
	switch e - 1094 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
	if e == 64 {
		d = 23547664
		goto c
	}
	z = 0
af:
	if z == 0 {
		b = y
		goto a
	}
	aU = Fn15994(m, x, z)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto b
	}
	if aU != 0 {
		goto f
	}
	b = y
	goto a
J:
	v = u
	goto K
L:
	if c == 0 {
		goto ag
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	aM = *(*int32)(unsafe.Add(a, _consts[155]))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)))
	a1 = *(*int64)(unsafe.Add(a, _consts[156]))
	a2 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	a3 = *(*int64)(unsafe.Add(a, _consts[157]))
	af = base.B2i32(base.I64_extend_i32_u(aL^aM)|(a0^a1|(a2^a3)) == 0)
ah:
	if af == 0 {
		goto e
	}
	goto M
ag:
	af = 1
	goto ah
q:
	aY = Fn16424(m, l0, 0, l1, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	b = base.B2i32(aY != 0)
	goto a
f:
	al = 0
	aW = Fn16425(m, c, al, l1)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto b
	}
	if aW == 0 {
		b = al
		goto a
	}
	goto q
p:
	if f != 4096 {
		goto q
	}
	goto f
T:
	x = w
	goto U
V:
	ak = 1
	goto W
X:
	e = 64
	goto Y
c:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = aT
	goto af
ae:
	d = 23547712
	goto c
ad:
	d = 23547704
	goto c
ab:
	d = 23547696
	goto c
aa:
	d = 23547688
	goto c
Z:
	d = 23547680
	goto c
ac:
	d = 23547672
	goto c
}
func Fn19081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, y, c, p, d, h, k, i, j, l, z, A, B, q, C, D int32
	var E, b, n, o, e, r, s, t, u, F, G, v, w, H, I, J int32
	var K, x, L, f int32
	g = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	if l0 == g {
		goto h
	}
	if l1 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p == 0 {
		goto b
	}
	d = l1
	h = p
	k = g
	i = g
	j = g
	l = g
i:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	switch z - 112 {
	case 0:
		goto j
	default:
		b = k
		n = i
		o = j
		e = l
	case 3:
		goto k
	}
d:
	r = d + 20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 0 {
		d = r
		h = s
		k = b
		i = n
		j = o
		l = e
		goto i
	}
	if e == 0 {
		goto e
	}
	t = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + t
	u = l0 + 108
	F = Fn15993(m, e, c+t, 96, u)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F != 0 {
		goto e
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	f = v
c:
	m.G0 = c + 16
	return f
h:
	f = 0
	goto c
b:
	f = 1
	goto c
f:
	b = k
	n = i
	o = j
	e = l
	goto d
g:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8966121, q, 8614930)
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
	f = 0
	goto c
k:
	B = Fn28015(m, 8934674, h+1)
	a = m.M
	if B != 0 {
		goto f
	}
	if j == 0 {
		b = k
		n = i
		o = d
		e = d
		goto d
	}
	q = 295
	goto g
j:
	A = Fn28015(m, 8549721, h+1)
	a = m.M
	if A != 0 {
		goto f
	}
	if i == 0 {
		b = d
		n = d
		o = j
		e = l
		goto d
	}
	q = 284
	goto g
a:
	return 0
e:
	if b == 0 {
		goto b
	}
	w = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if H != 4 {
		f = w
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15908(m, I, 8977606, 408)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = Fn15919(m, K, 8977606, 409)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	if x == 0 {
		f = w
		goto c
	}
	goto b
	goto b
}
func Fn19130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, h, al, am, an, H, t, I, ao, g, ap, J, K, aq, L, N int32
	var d, O, ar, P, as, at, au, av, aw, ax, Q, u, R, ay, b, az int32
	var e, aA, aB, f, v, i, j, S, k, T, l, U, V, W, aC, X int32
	var n, aD, w, Y, x, Z, aE, y, z, aa, aF, A, B, o, p, ab int32
	var q, ac, r, ad, ae, af, aG, ag, s, aH, C, ah, D, ai, aI, E int32
	var F, aj, aJ, aK, G, aL, aM, aN, c int32
	if l1 != 0 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	if l3 != 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ak == -1 {
		goto i
	}
	h = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = Fn15137(m, al, h, h, 23705568)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto b
	}
	if am == 0 {
		c = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = 0
	if H == t {
		g = t
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 0 {
		g = t
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I)+4))
	g = ao
d:
	if g == 0 {
		c = h
		goto a
	}
	if g != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
e:
	c = 1
a:
	return c
c:
	if l3 != 0 {
		goto l
	}
	if l1 == 0 {
		goto e
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = -1
	d = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	if O == d {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ar
o:
	if l2 < 0 {
		c = d
		goto a
	}
	if P == 0 {
		c = d
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	at = Fn15139(m, as, l2)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto b
	}
	if at <= 0 {
		c = d
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = Fn15137(m, av, 0, l1, 23705568)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	if aw == 0 {
		c = d
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 0
	if Q == u {
		b = u
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if R == 0 {
		b = u
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b = ay
f:
	if b < 0 {
		c = d
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = l0 + 68
	aA = Fn15171(m, az, e, 23705568, b)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto b
	}
	if aA <= 0 {
		c = d
		goto a
	}
	f = l0 + 4
	v = 0
	i = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if uint32(b) < 2 {
		y = i
		z = v
		goto g
	}
	j = b - 1
	if b != 2 {
		goto p
	}
	Y = i
	x = v
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+x)+1)))
	aE = Y<<1 | int32(uint32(Z)>>7)
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(aE)
	y = Z
	z = j
g:
	if b == 16 {
		goto r
	}
	aa = 27
s:
	aF = int32(uint32(i)>>7)&aa ^ y<<1
	*(*uint8)(unsafe.Add(a, uint32(f+z))) = uint8(aF)
	A = l0 + 36
	B = 0
	o = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if uint32(b) < 2 {
		E = o
		F = B
		goto h
	}
	p = b - 1
	if b != 2 {
		goto t
	}
	ah = o
	D = B
u:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(f+D)+1)))
	aI = ah<<1 | int32(uint32(ai)>>7)
	*(*uint8)(unsafe.Add(a, uint32(A+D))) = uint8(aI)
	E = ai
	F = p
h:
	if b == 16 {
		goto v
	}
	aj = 27
w:
	aJ = int32(uint32(o)>>7)&aj ^ E<<1
	*(*uint8)(unsafe.Add(a, uint32(A+F))) = uint8(aJ)
	Fn15911(m, e, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	G = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = Fn15137(m, aL, G, G, 23705568)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aM == 0 {
		c = G
		goto a
	}
	if b != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	goto e
i:
	return 0
b:
	return 0
j:
	base.MemoryFill(m, l0+68, int32(0), g)
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = -1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = 0
	K = Fn15137(m, ap, l3, J, J)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto b
	}
	L = 0
	N = base.B2i32(K != L)
	if l1 == L {
		c = N
		goto a
	}
	if K != 0 {
		goto m
	}
	c = N
	goto a
n:
	P = 0
	goto o
p:
	S = i
	k = v
z:
	T = f + k
	l = 1
	U = e + k
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+l))))
	W = 7
	aC = S<<(uint(l)%32) | int32(uint32(V)>>(uint(W)%32))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aC)
	X = 2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(U+X))))
	aD = V<<(uint(l)%32) | int32(uint32(n)>>(uint(W)%32))
	*(*uint8)(unsafe.Add(a, uint32(T+l))) = uint8(aD)
	w = k + X
	if j&-2 != w {
		S = n
		k = w
		goto z
	}
	if j&1 == 0 {
		y = n
		z = j
		goto g
	}
	Y = n
	x = w
	goto q
r:
	aa = -121
	goto s
t:
	ab = o
	q = B
A:
	ac = A + q
	r = 1
	ad = f + q
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+r))))
	af = 7
	aG = ab<<(uint(r)%32) | int32(uint32(ae)>>(uint(af)%32))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aG)
	ag = 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ag))))
	aH = ae<<(uint(r)%32) | int32(uint32(s)>>(uint(af)%32))
	*(*uint8)(unsafe.Add(a, uint32(ac+r))) = uint8(aH)
	C = q + ag
	if p&-2 != C {
		ab = s
		q = C
		goto A
	}
	if p&1 == 0 {
		E = s
		F = p
		goto h
	}
	ah = s
	D = C
	goto u
v:
	aj = -121
	goto w
x:
	base.MemoryFill(m, e, int32(0), b)
	goto y
}
func Fn19606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var f, b, c, e, d, n, g, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, j, k, l int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, h, X, Y, i int32
	f = 0
	b = m.G0
	c = b + -64
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(e)+148))
	if l5 == f {
		goto d
	}
	j = 1
	k = l4 << (uint(j) % 32)
	l = l5 - j
	K = Fn19606(m, l0, l1, l2, l3, k, l, b+-32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		h = f
		goto b
	}
	N = Fn19606(m, l0, l1, l2, l3, k|1, l, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N == 0 {
		h = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.T0[P].(func(*base.Module, int32, int32))(m, l3, l5)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.T0[R].(func(*base.Module, int32, int32))(m, l3, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+152))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	V = m.T0[U].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, b+-32, c, l6, 32)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	h = V
b:
	Fn15911(m, b+-32, 32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15911(m, c, 32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	i = h
c:
	m.G0 = c - -64
	return i
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+144))
	g = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = *(*int32)(unsafe.Add(a, uint32(d)+40))
	m.T0[o].(func(*base.Module, int32, int32))(m, b+-32, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m.T0[q].(func(*base.Module, int32, int32))(m, b+-32, 6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.T0[s].(func(*base.Module, int32, int32))(m, b+-32, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.T0[u].(func(*base.Module, int32, int32))(m, b+-32, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+152))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	y = m.T0[x].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l1, b+-32, c, 32)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+24))
	m.T0[B].(func(*base.Module, int32, int32))(m, l3, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.T0[D].(func(*base.Module, int32, int32))(m, l3, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+152))
	G = *(*int32)(unsafe.Add(a, uint32(F)+20))
	H = m.T0[G].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l2, l3, c, g, l6, 32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn15911(m, c, g)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		i = H
		goto c
	}
a:
	return 0
e:
	Fn15911(m, c, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = f
	goto c
}
func Fn19674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var v, b, f, n, w, o, d, g, p, x, q, y, e, z, h, k int32
	var r, A, s, B, c, j, C, i, D, E, F, l, G, H, I, J int32
	var t int32
	var K, L, N, O, P, Q, R, S, u, T, U int64
	v = m.G0
	b = v - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l1
	if l4 == 0 {
		goto b
	}
	if l3 != 0 {
		goto c
	}
	d = b + 32
d:
	if l2 != 0 {
		goto e
	}
	e = d
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if z != 0 {
		goto g
	}
	c = e
h:
	j = b + 12
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 156
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = 8815075
	C = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = C
	P = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	i = b + 12
	D = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(i))) = 8999763
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	R = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = S
	l = b + 12
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l))) = u
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	T = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = U
	H = m.T0[l5].(func(*base.Module, int32, int32) int32)(m, b+32, l6)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn14500(m, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = H
i:
	m.G0 = b + 160
	return t
b:
	t = 1
	goto i
c:
	f = b + 32
	n = 0
	if l3 == n {
		o = n
		goto j
	}
	w = Fn28022(m, l3)
	a = m.M
	o = w
j:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(f))) = 8809701
	d = b + 52
	goto d
e:
	g = b + 12
	p = 0
	if l2 == p {
		q = p
		goto k
	}
	x = Fn28022(m, l2)
	a = m.M
	q = x
k:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(g))) = 8809554
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = y
	K = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	e = d + 20
	goto f
g:
	h = b + 12
	k = l0 + 4
	r = 0
	if k == r {
		s = r
		goto l
	}
	A = Fn28022(m, k)
	a = m.M
	s = A
l:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(h))) = 8803039
	B = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	N = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = O
	c = e + 20
	goto h
a:
	return 0
}
func Fn19947(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, r, s, t, i, u, v, w, e, x, y, z, A, B, f int32
	var C, D, E, g, F, G, j, H, b, I, k, h, c int32
	var l, n, o, p int64
	_ = D
	d = 25512496
	q = Fn19928(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		c = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[158]))
	if s != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[160]))
	j = m.T0[G].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if j == 0 {
		c = d
		goto b
	}
	b = j
d:
	if l0 != 0 {
		goto f
	}
	k = 1000000000
g:
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	c = b
b:
	return c
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, _consts[159]))
	i = m.T0[t].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[161]))
	if uint32(v) <= 23 {
		goto h
	}
i:
	l = *(*int64)(unsafe.Add(a, _consts[162]))
	if l <= 0 {
		goto c
	}
	n = base.I64_extend_i32_s(i)
	o = int64(*(*uint32)(unsafe.Add(a, _consts[163])))
	if l-n <= o {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[164])) = 0
c:
	w = *(*int32)(unsafe.Add(a, _consts[160]))
	e = m.T0[w].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if e == 0 {
		c = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[165]))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[163]))
	f = z + B
	*(*int32)(unsafe.Add(a, _consts[163])) = f
	C = *(*int32)(unsafe.Add(a, _consts[166]))
	if uint32(C) < uint32(f) {
		goto k
	}
l:
	D = 25704452
	E = *(*int32)(unsafe.Add(a, _consts[167]))
	g = E + 1
	*(*int32)(unsafe.Add(a, _consts[167])) = g
	F = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(g) <= uint32(F) {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[168])) = g
	b = e
	goto d
h:
	*(*int32)(unsafe.Add(a, _consts[161])) = 24
	goto i
j:
	*(*int32)(unsafe.Add(a, _consts[164])) = 1
	p = *(*int64)(unsafe.Add(a, _consts[169]))
	if p == 0 {
		goto c
	}
	if o < p-n {
		goto c
	}
	c = d
	goto b
k:
	*(*int32)(unsafe.Add(a, _consts[166])) = f
	goto l
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	k = I
	goto g
}
func Fn19959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, z, b, A, B, C, d, i, j, k, l, D, E, F, n, o int32
	var G, H, I, J, K, L, f, p, q, r, s, N, O, P, t, u int32
	var Q, g, R, S, T, U, h, v, w, x, y, V, W, X, Y, c int32
	e = 0
	z = m.G0
	b = z - 96
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[170]))
	B = m.T0[A].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B == -1 {
		goto c
	}
	if l2&1 == 0 {
		c = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[173]))
	I = m.T0[H].(func(*base.Module, int32, int32) int32)(m, l1, b+92)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 0 {
		c = e
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = Fn12047(m, K)
	a = m.M
	if L != 0 {
		goto d
	}
	g = e
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+92))
	S = *(*int32)(unsafe.Add(a, _consts[174]))
	T = m.T0[S].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	if T == 0 {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[15]))
	v = *(*int32)(unsafe.Add(a, _consts[171]))
	if v == 0 {
		goto f
	}
	x = v
g:
	if uint32(h) <= 76 {
		goto h
	}
	y = 0
i:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[172]))))
	W = *(*int32)(unsafe.Add(a, uint32(x)+20))
	X = Fn27883(m, V+24459168, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+48))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 9357320
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8799028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 47058
	Fn19918(m, 4106, 8579304, b+32)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	c = g
b:
	m.G0 = b + 96
	return c
a:
	return 0
c:
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	if d == 44 {
		c = 5898
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[171]))
	if i == 0 {
		goto j
	}
	k = i
k:
	if uint32(d) <= 76 {
		goto l
	}
	l = 0
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[172]))))
	E = *(*int32)(unsafe.Add(a, uint32(k)+20))
	F = Fn27883(m, D+24459168, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = F
	if l1 != 0 {
		goto n
	}
	n = 9357320
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8722197
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 47046
	o = 2570
	Fn19918(m, o, 8579304, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = o
	goto b
j:
	j = 25711880
	*(*int32)(unsafe.Add(a, _consts[171])) = j
	k = j
	goto k
l:
	l = d
	goto m
n:
	n = l1
	goto o
d:
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	p = *(*int32)(unsafe.Add(a, _consts[171]))
	if p == 0 {
		goto p
	}
	r = p
q:
	if uint32(f) <= 76 {
		goto r
	}
	s = 0
s:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[172]))))
	O = *(*int32)(unsafe.Add(a, uint32(r)+20))
	P = Fn27883(m, N+24459168, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+80))) = P
	if l1 != 0 {
		goto t
	}
	t = 9357320
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 8964668
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 47056
	u = 1290
	Fn19918(m, u, 8579304, b - -64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	g = u
	goto e
p:
	q = 25711880
	*(*int32)(unsafe.Add(a, _consts[171])) = q
	r = q
	goto q
r:
	s = f
	goto s
t:
	t = l1
	goto u
f:
	w = 25711880
	*(*int32)(unsafe.Add(a, _consts[171])) = w
	x = w
	goto g
h:
	y = h
	goto i
}
func Fn20324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, c, n, o, f, p, g, q, r, s, t, u, v, h, i int32
	var w, d, e, j, x, y, z, A, k, B, C, D, E, F, G int32
	var H int64
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	n = *(*int32)(unsafe.Add(a, uint32(c)+296))
	if n != 0 {
		goto f
	}
g:
	f = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if f == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	g = p + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	q = *(*int32)(unsafe.Add(a, uint32(c)+380))
	r = base.I32_rem_u_s(g, q)
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+376))
	t = m.T0[f].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 1
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h - i
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w + i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	d = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		goto d
	}
	j = e + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if uint32(x) <= uint32(j) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	A = 10
	*(*uint8)(unsafe.Add(a, uint32(z+e))) = uint8(A)
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k != 0 {
		goto i
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn19933(m, d, l1, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if F != 7 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 7
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if G != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
c:
	m.G0 = b + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 1
	goto g
a:
	return
h:
	Fn19934(m, d, 9356698, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto d
i:
	H = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn19939(m, d, k, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20375(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, c, n, o, p, q, g, r, s, t, u, v, h, w, i int32
	var j, e, x, y, z, A, f, B, k, C, d int32
	var D int64
	l = m.G0
	b = l - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if n != 0 {
		d = 7
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = q & 7
	if g != 0 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if v&1 != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if i != 0 {
		goto g
	}
	j = 9139771
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	e = Fn20114(m, c, 9234678, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l2 == 0 {
		f = e
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if y == 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	z = Fn20114(m, c, 8579201, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 147959
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	k = 11
	Fn19918(m, k, 9006668, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	d = k
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
d:
	m.G0 = b + 80
	return
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	r = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = Fn20114(m, c, 8571555, b - -64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(u))) = s
		d = 1
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 147952
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8646157
	h = 11
	Fn19918(m, h, 9006668, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = h
	goto b
g:
	j = i
	goto h
}
func Fn20492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, d, f, t, u, v, w, x, y, b, z, A, g, B, C int32
	var D, h, e, E, F, n, o, i, p, j, G, H, q, k, l, r int32
	var I, J, K, L int32
	s = m.G0
	c = s - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+248))
	if f == 0 {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+220)))
	if t == 1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+180)))
	w = *(*int32)(unsafe.Add(a, uint32(u+v<<4)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+24)))
	if y&1 != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if b == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B <= g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	h = b + g<<4
	*(*int32)(unsafe.Add(a, uint32(h+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(h+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+8))) = l1
	e = b
d:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	E = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	if E != 0 {
		goto g
	}
	n = l3 - l2 + 1
	o = l2
h:
	i = 1
	p = n - i
	j = o + i
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[176]))))
	if H&i != 0 {
		n = p
		o = j
		goto h
	}
	q = p
	k = l3 - 1
i:
	l = 1
	r = q - l
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[176]))))
	if J&l != 0 {
		q = r
		k = k - l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	Fn20502(m, l0, e, c+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return
c:
	if l1 == 0 {
		goto b
	}
	Fn19924(m, d, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	z = Fn20509(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		e = z
		goto d
	}
a:
	return
f:
	C = Fn20575(m, d, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto d
g:
	Fn20502(m, l0, e, l0+200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, c, k, g, d, l, v, w, n, x, o, y, h, z, p int32
	var f, b, A, B, C, D, q, E, r, F, s, t, e, G, u int32
	i = l3
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto c
	}
	c = l0
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)+112))
	g = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < g {
		goto e
	}
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	h = Fn20304(m, y, k, base.I64_extend_i32_s(g<<4+16))
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = h
	if h != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if A != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+88)))
	if B != 0 {
		goto a
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+87)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if 0 < D {
		goto h
	}
i:
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+308)) = uint16(q)
	E = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = E + 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if r == q {
		goto a
	}
	Fn19984(m, r, 8397351, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+268))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	t = *(*int32)(unsafe.Add(a, uint32(s)+168))
	if t == 0 {
		goto a
	}
	e = t
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 7
	G = *(*int32)(unsafe.Add(a, uint32(e)+40))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = G + 1
	u = *(*int32)(unsafe.Add(a, uint32(e)+168))
	if u != 0 {
		e = u
		goto j
	}
a:
	return
c:
	c = j
	goto d
e:
	d = k
	l = g
k:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v != l1 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if w == l2 {
		n = d + 8
		x = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
		*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(base.B2i32(x|i != 0))
		return
	}
l:
	o = l - 1
	if o != 0 {
		d = d + 16
		l = o
		goto k
	}
	goto f
b:
	return
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = p + 1
	f = h + p<<4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l4
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 1
	goto i
}
func Fn20717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, d, k, c, l, n, b, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, e, F, h, G, H, i, I, J int32
	var j, f, K, L int32
	_, _, _ = z, B, G
	g = l4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19943(m, k, base.I64_extend_i32_u(g<<2+28))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(g)
	F = *(*int32)(unsafe.Add(a, uint32(d)+108))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	if l6 != 0 {
		goto c
	}
	h = 68
d:
	G = Fn20544(m, d, h, l1, l2, l3, c, -16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+108))
	if 0 < i {
		goto e
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if j != 0 {
		goto g
	}
	f = l0
h:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	L = K | 2
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(L)
i:
	return
a:
	return
b:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+4)))
	if n&16 == 0 {
		goto i
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(o) <= uint32(l5) {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(p) <= uint32(l5) {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if !(uint32(l5) < uint32(r)) {
		s = *(*int32)(unsafe.Add(a, uint32(b)+336))
		*(*int32)(unsafe.Add(a, uint32(l5))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+336)) = l5
		return
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if t != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	if v != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[D].(func(*base.Module, int32))(m, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(l5))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l5
	return
l:
	Fn19923(m, b, l5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
m:
	w = *(*int32)(unsafe.Add(a, _consts[165]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25704416
	A = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = A - x
	B = 25704452
	C = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = C - 1
	goto n
c:
	h = 67
	goto d
e:
	I = *(*int32)(unsafe.Add(a, uint32(d)+104))
	J = l6 & 46
	*(*uint16)(unsafe.Add(a, uint32(I+i*20-18))) = uint16(J)
	goto f
g:
	f = j
	goto h
}
func Fn20937(m *base.Module, l0 int32) int32 {
	a := m.M
	var dD, h, J, bG, bH, aj, d, b, x, dE, bI, ak, dF, bJ, dG, dH int32
	var al, dI, dJ, dK, bK, K, bL, dL, bM, dM, dN, dO, dP, dQ, bN, dR int32
	var bO, dS, bP, bQ, dT, dU, dV, am, an, dW, ao, bR, ap, dX, bS, bT int32
	var aq, dY, ar, L, bU, dZ, d0, bV, d1, d2, as, bW, d3, d4, d5, bX int32
	var bY, bZ, N, at, d6, d7, d8, au, av, d9, ea, b0, b1, eb, ec, b2 int32
	var aw, b3, ed, ax, ay, ee, ef, az, eg, eh, O, P, y, b4, b5, b6 int32
	var ei, b7, aA, z, aB, aC, b8, aD, aE, b9, aF, ca, A, cb, cc, cd int32
	var ej, aG, aH, B, ek, aI, el, em, aJ, aK, aL, Q, e, c, C, en int32
	var ce, aM, eo, cf, ep, eq, aN, er, es, et, cg, R, ch, eu, ci, ev int32
	var ew, ex, ey, ez, cj, eA, ck, eB, cl, cm, eC, eD, eE, aO, aP, eF int32
	var aQ, cn, aR, eG, co, cp, aS, eH, aT, S, cq, eI, eJ, cr, eK, eL int32
	var aU, cs, eM, eN, eO, ct, cu, cv, T, aV, eP, eQ, eR, aW, aX, eS int32
	var eT, cw, cx, eU, eV, cy, aY, cz, eW, aZ, a0, eX, eY, a1, eZ, e0 int32
	var U, V, D, cA, cB, cC, e1, cD, a2, E, a3, a4, cE, a5, a6, cF int32
	var a7, cG, F, cH, cI, cJ, e2, a8, a9, G, e3, ba, e4, e5, bb, cK int32
	var bc, W, cL, cM, bd int32
	var X, H, cN, cO, be, cP, Y, cQ, cR, bf, Z, cS, bg, cT, bh, bi int64
	var cU, cV, cW, k, r, bj, cX, cY, cZ, bk, bl, aa, bm, c0, c1, i int64
	var e6, e7, e8, e9, c2, c3, c4, ab, c5, bn, c6, c7, l, c8, c9, ac int64
	var bo, bp, da, bq, s, br, n, db, dc, t, f, ad, I, dd, de, bs int64
	var df, ae, dg, dh, bt, af, di, bu, dj, bv, bw, dk, dl, dm, o, u int64
	var bx, dn, do, dp, by, bz, ag, bA, dq, dr, j, fa, fb, fc, fd, ds int64
	var dt, du, ah, dv, bB, dw, dx, p, dy, dz, ai, bC, bD, dA, bE, v int64
	var bF, q, dB, dC, w, g int64
	dD = m.G0
	h = dD - 16
	m.G0 = h
	J = 0
U:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bG
	bH = l0 + J
	aj = bG
V:
	d = aj + bH
	b = h + 12
	X = 0
	H = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[178]))))
	switch dE {
	case 0:
		goto W
	case 1:
		goto X
	case 2, 27:
		l = H
		goto e
	case 3:
		goto s
	case 4, 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	case 8:
		goto ab
	case 9:
		goto ac
	case 10:
		goto ad
	case 11:
		goto ae
	case 12:
		goto af
	case 13:
		goto ag
	case 14:
		goto ah
	case 15:
		goto ai
	case 16:
		goto aj
	case 17:
		goto ak
	case 18:
		goto al
	case 19:
		goto am
	case 20:
		goto an
	case 21:
		goto ao
	case 22:
		goto ap
	case 23:
		goto aq
	case 24:
		goto ar
	case 25:
		goto as
	case 26:
		goto at
	default:
	case 29:
		goto au
	case 30:
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
c:
	t = 1
g:
	f = t
a:
	aJ = aj + base.I32_wrap_i64(f)
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if aK&-2 == 184 {
		aj = aJ
		goto V
	}
	if aK == 22 {
		goto aw
	}
	cM = aJ
	bd = aK
ax:
	switch bd - 19 {
	case 0, 4, 5, 6, 77, 95, 101, 102, 104, 105, 106, 107, 114:
		goto m
	case 1, 2, 3, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 96, 97, 98, 99, 100, 103, 108, 109, 110, 111, 112, 113:
		goto ay
	default:
	}
	if bd == 186 {
		goto m
	}
ay:
	J = cM + J
	goto U
az:
	m.G0 = h + 16
	return J
h:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[176]))))
	if ek&70 == 0 {
		t = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	aI = base.I32_wrap_i64(n) + d + 1
	db = n
aA:
	dc = db + 1
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[176]))))
	if em&70 != 0 {
		aI = aI + 1
		db = dc
		goto aA
	}
	t = dc
	goto g
n:
	O = 0
	ac = X
	P = bQ
	y = bP
aB:
	if uint32((P-58)&255) <= 245 {
		goto aC
	}
	b6 = y
aD:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(O+(d+1)))))
	O = O + 1
	ac = ac + 1
	P = ei
	y = b6
	goto aB
e:
	az = d + base.I32_wrap_i64(l)
	c8 = l - 1
aE:
	c9 = c8 + 1
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[176]))))
	if eh&70 != 0 {
		az = az + 1
		c8 = c9
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = c9
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 110
	goto c
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = 0
	goto a
av:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ee != 187 {
		l = H
		goto e
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if ef != 191 {
		l = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	f = 3
	goto a
W:
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ec != 39 {
		l = H
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 155
	b2 = d + 1
	c4 = 1
aF:
	ab = c4 + 1
	aw = b2 + 1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[176]))))
	if ed&8 != 0 {
		b2 = aw
		c4 = ab
		goto aF
	}
	if b3 == 39 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	ax = aw
	bn = ab
aI:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if ay == 0 {
		goto u
	}
	if ay == 39 {
		goto u
	}
	ax = ax + 1
	bn = bn + 1
	goto aI
X:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[178]))))
	if 2 < uint32(d2) {
		l = H
		goto e
	}
	as = d + 2
	c1 = 1
aJ:
	i = c1 + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[178]))))
	if uint32(d3) < 3 {
		as = as + 1
		c1 = i
		goto aJ
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[176]))))
	if d4&70 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(i)-1))))
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[179]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[179]))))
	e8 = base.I64_rem_s(i^(e6*3^e7<<2), int64(127))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(e8))+uint32(_consts[180]))))
	if bY != 0 {
		goto aL
	}
v:
	f = i
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bS == 0 {
		goto aM
	}
	bT = bS
	k = 1
	r = X
aN:
	aq = bT & 255
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[176]))))
	if dY&70 != 0 {
		goto aO
	}
	if aq != 40 {
		goto w
	}
	if r <= 0 {
		goto w
	}
	ar = d + base.I32_wrap_i64(k) + 1
	bj = k + 1
aP:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if L == 0 {
		goto aQ
	}
	cX = bj + 1
	if L != 41 {
		goto aR
	}
aS:
	if L == 41 {
		t = cX
		goto g
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = bj
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 157
	ap = d + 1
	cV = X
aT:
	cW = cV + 1
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if 246 <= uint32((dX-58)&255) {
		ap = ap + 1
		cV = cW
		goto aT
	}
	t = cW
	goto g
aU:
	ao = d + 1
	bi = 1
aV:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bR == 0 {
		goto aW
	}
	cU = bi + 1
	if bR != 93 {
		ao = ao + 1
		bi = cU
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = cU
	goto a
s:
	bP = 156
	*(*int32)(unsafe.Add(a, uint32(b))) = bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bQ != 48 {
		goto n
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dT|32 != 120 {
		goto n
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[176]))))
	if dV&8 == 0 {
		goto n
	}
	am = d + 3
	bh = 3
aX:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[176]))))
	if dW&8 == 0 {
		goto aY
	}
aZ:
	am = am + 1
	bh = bh + 1
	goto aX
at:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if 245 < uint32((dS-58)&255) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 142
	goto c
a0:
	if x == 39 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = Z
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = cT
	goto a
a2:
	bf = 1
	bN = bI
a3:
	if x == bN&255 {
		goto a4
	}
	cS = bf
a5:
	bg = cS + 1
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bg)))))
	if bO != 0 {
		bf = bg
		bN = bO
		goto a3
	}
	cT = bg
	goto x
as:
	*(*int32)(unsafe.Add(a, uint32(b))) = 115
	goto c
ar:
	*(*int32)(unsafe.Add(a, uint32(b))) = 103
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	goto c
ad:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dQ != 124 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 112
	f = 2
	goto a
ai:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dP != 61 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	f = 2
	goto a
ag:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dO - 61 {
	case 0:
		goto a8
	case 1:
		goto a9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 55
	goto c
af:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dN - 60 {
	case 0:
		goto ba
	case 1:
		goto bb
	case 2:
		goto bc
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 57
	goto c
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = 54
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dM == 61 {
		goto bd
	}
	cR = 1
be:
	f = cR
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(b))) = 111
	goto c
aj:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dK != 42 {
		goto t
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bK == 0 {
		goto t
	}
	K = d + 3
	Y = 3
	bL = bK
bf:
	if bL&255 == 42 {
		goto bg
	}
bh:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bM == 0 {
		cQ = Y
		goto y
	}
	K = K + 1
	Y = Y + 1
	bL = bM
	goto bf
ao:
	*(*int32)(unsafe.Add(a, uint32(b))) = 109
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(b))) = 107
	goto c
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(b))) = 23
	goto c
ak:
	*(*int32)(unsafe.Add(a, uint32(b))) = 22
	goto c
ae:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch dH - 45 {
	case 0:
		goto bi
	default:
	case 17:
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 108
	goto c
aa:
	ak = d + 1
	cN = X
bk:
	cO = cN + 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bJ = 1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[176]))))
	if dG&bJ != 0 {
		ak = ak + bJ
		cN = cO
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 184
	f = cO
	goto a
ab:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bI != 0 {
		goto a2
	}
	cT = 1
	goto x
ac:
	if x != 93 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	f = 1
	goto a
bj:
	*(*int32)(unsafe.Add(a, uint32(b))) = 113
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dJ == 62 {
		goto bl
	}
	cP = 2
bm:
	f = cP
	goto a
bi:
	al = d + 2
	be = 2
bn:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch dI {
	case 0, 10:
		goto bo
	default:
	}
	al = al + 1
	be = be + 1
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	f = be
	goto a
bl:
	cP = 3
	goto bm
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = 185
	f = cQ
	goto a
bp:
	cQ = Y + 1
	goto y
bg:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dL == 47 {
		goto bp
	}
	goto bh
bd:
	cR = 2
	goto be
ba:
	*(*int32)(unsafe.Add(a, uint32(b))) = 105
	f = 2
	goto a
bc:
	*(*int32)(unsafe.Add(a, uint32(b))) = 53
	f = 2
	goto a
bb:
	*(*int32)(unsafe.Add(a, uint32(b))) = 56
	f = 2
	goto a
a9:
	*(*int32)(unsafe.Add(a, uint32(b))) = 106
	f = 2
	goto a
a8:
	*(*int32)(unsafe.Add(a, uint32(b))) = 58
	f = 2
	goto a
a7:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	goto c
a6:
	*(*int32)(unsafe.Add(a, uint32(b))) = 104
	goto c
a4:
	Z = bf + 1
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(Z)))))
	if dR != x {
		goto a0
	}
	cS = Z
	goto a5
a1:
	*(*int32)(unsafe.Add(a, uint32(b))) = 118
	f = Z
	goto a
aY:
	if an != 95 {
		n = bh
		B = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 183
	goto aZ
aW:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = bi
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = 186
	f = c0
	goto a
aM:
	c0 = 1
	goto z
bq:
	if bm != 0 {
		t = aa
		goto g
	}
	c0 = aa
	goto z
o:
	goto bq
A:
	bl = cZ + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(bl)))))
	if bV != 0 {
		bT = bV
		k = bl
		r = bk
		goto aN
	}
	aa = bl
	bm = bk
	goto o
aO:
	cZ = k
	bk = r + 1
	goto A
w:
	if aq != 58 {
		aa = k
		bm = r
		goto o
	}
	cY = k + 1
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(cY)))))
	if d0 != 58 {
		aa = k
		bm = r
		goto o
	}
	cZ = cY
	bk = r
	goto A
aR:
	bU = 1
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[176]))))
	if dZ&bU == 0 {
		ar = ar + bU
		bj = cX
		goto aP
	}
	goto aS
aK:
	l = i + 1
	goto e
B:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[181]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	goto v
aL:
	bZ = bY
br:
	N = bZ & 255
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[182]))))
	if i != e9 {
		goto k
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[183]))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[184]))))
	if bX&223 != d6 {
		goto k
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[185]))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d7 != d8&223 {
		goto k
	}
	if i < 3 {
		goto B
	}
	c2 = i - 2
	au = d + 2
	av = at + 23764818
bs:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if d9 != ea&223 {
		goto k
	}
	b0 = 1
	c3 = c2 - 1
	if c3 != 0 {
		c2 = c3
		au = au + b0
		av = av + b0
		goto bs
	}
	goto B
k:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[186]))))
	if b1 != 0 {
		bZ = b1
		goto br
	}
	goto v
C:
	f = c7 + c6
	goto a
aG:
	c5 = 1
	if ab&c5 == 0 {
		c6 = ab
		c7 = c5
		goto C
	}
	goto aH
bt:
	c6 = bn
	c7 = base.I64_extend_i32_u(base.B2i32(ay != 0))
	goto C
u:
	goto bt
D:
	if (A|32)&255 != 101 {
		n = s
		B = A
		goto h
	}
	cc = d + ca
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(cc+1))))
	if uint32((cd-58)&255) <= 245 {
		goto bu
	}
bv:
	if cb == 156 {
		goto bw
	}
bx:
	aG = base.I32_wrap_i64(s) + d + 2
	br = s + 2
by:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if uint32((aH-58)&255) <= 245 {
		goto bz
	}
bA:
	aG = aG + 1
	br = br + 1
	goto by
E:
	z = b7
	bp = ac
	aC = 154
	aD = y
	aA = z
	bo = bp
	aB = aC
	b8 = aD
F:
	if aA == 0 {
		goto bB
	}
	aE = base.I32_wrap_i64(bo)
	da = bo
bC:
	b9 = aE + 1
	bq = da + 1
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+(d+1)))))
	if 245 < uint32((aF-58)&255) {
		aE = b9
		da = bq
		goto bC
	}
	if aF&255 != 95 {
		ca = b9
		s = bq
		A = aF
		cb = b8
		goto D
	}
	z = 0
	bp = bq
	aC = 183
	aA = z
	bo = bp
	aB = aC
	goto F
bD:
	b7 = 1
	goto E
aC:
	b4 = P & 255
	if b4 == 95 {
		b5 = 183
		*(*int32)(unsafe.Add(a, uint32(b))) = b5
		b6 = b5
		goto aD
	}
	if b4 != 46 {
		ca = O
		s = ac
		A = P
		cb = y
		goto D
	}
	if y != 156 {
		goto bD
	}
	b7 = 0
	goto E
bB:
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	z = 1
	aD = aB
	aA = z
	b8 = aD
	goto F
bu:
	switch cd - 43 {
	case 0, 2:
	default:
		n = s
		B = A
		goto h
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(cc+2))))
	if uint32((ej-58)&255) < 246 {
		n = s
		B = A
		goto h
	}
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(b))) = 154
	goto bx
bz:
	if aH&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 183
		goto bA
	}
	n = br
	B = aH
	goto h
m:
	goto az
aw:
	aL = aJ
	Q = 1
bE:
	e = aL + bH
	c = h + 12
	ad = 0
	I = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[178]))))
	switch en {
	case 0:
		goto bF
	case 1:
		goto bG
	case 2, 27:
		p = I
		goto f
	case 3:
		goto G
	case 4, 5:
		goto bH
	case 6:
		goto bI
	case 7:
		goto bJ
	case 8:
		goto bK
	case 9:
		goto bL
	case 10:
		goto bM
	case 11:
		goto bN
	case 12:
		goto bO
	case 13:
		goto bP
	case 14:
		goto bQ
	case 15:
		goto bR
	case 16:
		goto bS
	case 17:
		goto bT
	case 18:
		goto bU
	case 19:
		goto bV
	case 20:
		goto bW
	case 21:
		goto bX
	case 22:
		goto bY
	case 23:
		goto bZ
	case 24:
		goto b0
	case 25:
		goto b1
	case 26:
		goto b2
	default:
	case 29:
		goto b3
	case 30:
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
d:
	w = 1
i:
	g = w
b:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	switch bb - 22 {
	case 0:
		goto b5
	case 1:
		goto b6
	default:
	}
	if bb != 186 {
		bc = bb
		W = Q
		goto p
	}
	goto m
b7:
	cM = cL
	bd = bc
	goto ax
j:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(G&255)+uint32(_consts[176]))))
	if e3&70 == 0 {
		w = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	ba = base.I32_wrap_i64(q) + e + 1
	dB = q
b8:
	dC = dB + 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[176]))))
	if e5&70 != 0 {
		ba = ba + 1
		dB = dC
		goto b8
	}
	w = dC
	goto i
q:
	U = 0
	ai = ad
	V = cm
	D = cl
b9:
	if uint32((V-58)&255) <= 245 {
		goto ca
	}
	cC = D
cb:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(U+(e+1)))))
	U = U + 1
	ai = ai + 1
	V = e1
	D = cC
	goto b9
f:
	a1 = e + base.I32_wrap_i64(p)
	dy = p - 1
cc:
	dz = dy + 1
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[176]))))
	if e0&70 != 0 {
		a1 = a1 + 1
		dy = dz
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = dz
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(c))) = 110
	goto d
b3:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = 0
	goto b
b4:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eX != 187 {
		p = I
		goto f
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if eY != 191 {
		p = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	g = 3
	goto b
bF:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eV != 39 {
		p = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 155
	cy = e + 1
	du = 1
cd:
	ah = du + 1
	aY = cy + 1
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[176]))))
	if eW&8 != 0 {
		cy = aY
		du = ah
		goto cd
	}
	if cz == 39 {
		goto ce
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	aZ = aY
	bB = ah
cg:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if a0 == 0 {
		goto I
	}
	if a0 == 39 {
		goto I
	}
	aZ = aZ + 1
	bB = bB + 1
	goto cg
bG:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[178]))))
	if 2 < uint32(eL) {
		p = I
		goto f
	}
	aU = e + 2
	dr = 1
ch:
	j = dr + 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[178]))))
	if uint32(eM) < 3 {
		aU = aU + 1
		dr = j
		goto ch
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[176]))))
	if eN&70 != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(j)-1))))
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[179]))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[179]))))
	fc = base.I64_rem_s(j^(fa*3^fb<<2), int64(127))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fc))+uint32(_consts[180]))))
	if cu != 0 {
		goto cj
	}
J:
	g = j
	goto b
bH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	co = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if co == 0 {
		goto ck
	}
	cp = co
	o = 1
	u = ad
cl:
	aS = cp & 255
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[176]))))
	if eH&70 != 0 {
		goto cm
	}
	if aS != 40 {
		goto K
	}
	if u <= 0 {
		goto K
	}
	aT = e + base.I32_wrap_i64(o) + 1
	bx = o + 1
cn:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if S == 0 {
		goto co
	}
	dn = bx + 1
	if S != 41 {
		goto cp
	}
cq:
	if S == 41 {
		w = dn
		goto i
	}
co:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = bx
	goto b
bI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 157
	aR = e + 1
	dl = ad
cr:
	dm = dl + 1
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if 246 <= uint32((eG-58)&255) {
		aR = aR + 1
		dl = dm
		goto cr
	}
	w = dm
	goto i
cs:
	aQ = e + 1
	bw = 1
ct:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if cn == 0 {
		goto cu
	}
	dk = bw + 1
	if cn != 93 {
		aQ = aQ + 1
		bw = dk
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = dk
	goto b
G:
	cl = 156
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cm != 48 {
		goto q
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eC|32 != 120 {
		goto q
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[176]))))
	if eE&8 == 0 {
		goto q
	}
	aO = e + 3
	bv = 3
cv:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[176]))))
	if eF&8 == 0 {
		goto cw
	}
cx:
	aO = aO + 1
	bv = bv + 1
	goto cv
b2:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 245 < uint32((eB-58)&255) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 142
	goto d
cy:
	if C == 39 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = af
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = dj
	goto b
cA:
	bt = 1
	cj = ce
cB:
	if C == cj&255 {
		goto cC
	}
	di = bt
cD:
	bu = di + 1
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bu)))))
	if ck != 0 {
		bt = bu
		cj = ck
		goto cB
	}
	dj = bu
	goto L
b1:
	*(*int32)(unsafe.Add(a, uint32(c))) = 115
	goto d
b0:
	*(*int32)(unsafe.Add(a, uint32(c))) = 103
	goto d
bZ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25
	goto d
bM:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ez != 124 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 112
	g = 2
	goto b
bR:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ey != 61 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	g = 2
	goto b
bP:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch ex - 61 {
	case 0:
		goto cG
	case 1:
		goto cH
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 55
	goto d
bO:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch ew - 60 {
	case 0:
		goto cI
	case 1:
		goto cJ
	case 2:
		goto cK
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 57
	goto d
bQ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 54
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ev == 61 {
		goto cL
	}
	dh = 1
cM:
	g = dh
	goto b
bY:
	*(*int32)(unsafe.Add(a, uint32(c))) = 111
	goto d
bS:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if et != 42 {
		goto H
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cg == 0 {
		goto H
	}
	R = e + 3
	ae = 3
	ch = cg
cN:
	if ch&255 == 42 {
		goto cO
	}
cP:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if ci == 0 {
		dg = ae
		goto M
	}
	R = R + 1
	ae = ae + 1
	ch = ci
	goto cN
bX:
	*(*int32)(unsafe.Add(a, uint32(c))) = 109
	goto d
bW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 107
	goto d
bV:
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	goto d
bU:
	*(*int32)(unsafe.Add(a, uint32(c))) = 23
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	goto d
bN:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	switch eq - 45 {
	case 0:
		goto cQ
	default:
	case 17:
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 108
	goto d
bJ:
	aM = e + 1
	dd = ad
cS:
	de = dd + 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cf = 1
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[176]))))
	if ep&cf != 0 {
		aM = aM + cf
		dd = de
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 184
	g = de
	goto b
bK:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ce != 0 {
		goto cA
	}
	dj = 1
	goto L
bL:
	if C != 93 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	g = 1
	goto b
cR:
	*(*int32)(unsafe.Add(a, uint32(c))) = 113
	es = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if es == 62 {
		goto cT
	}
	df = 2
cU:
	g = df
	goto b
cQ:
	aN = e + 2
	bs = 2
cV:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	switch er {
	case 0, 10:
		goto cW
	default:
	}
	aN = aN + 1
	bs = bs + 1
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	g = bs
	goto b
cT:
	df = 3
	goto cU
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = 185
	g = dg
	goto b
cX:
	dg = ae + 1
	goto M
cO:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if eu == 47 {
		goto cX
	}
	goto cP
cL:
	dh = 2
	goto cM
cI:
	*(*int32)(unsafe.Add(a, uint32(c))) = 105
	g = 2
	goto b
cK:
	*(*int32)(unsafe.Add(a, uint32(c))) = 53
	g = 2
	goto b
cJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = 56
	g = 2
	goto b
cH:
	*(*int32)(unsafe.Add(a, uint32(c))) = 106
	g = 2
	goto b
cG:
	*(*int32)(unsafe.Add(a, uint32(c))) = 58
	g = 2
	goto b
cF:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	goto d
cE:
	*(*int32)(unsafe.Add(a, uint32(c))) = 104
	goto d
cC:
	af = bt + 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(af)))))
	if eA != C {
		goto cy
	}
	di = af
	goto cD
cz:
	*(*int32)(unsafe.Add(a, uint32(c))) = 118
	g = af
	goto b
cw:
	if aP != 95 {
		q = bv
		G = aP
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 183
	goto cx
cu:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = bw
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(c))) = 186
	g = dq
	goto b
ck:
	dq = 1
	goto N
cY:
	if bA != 0 {
		w = ag
		goto i
	}
	dq = ag
	goto N
r:
	goto cY
O:
	bz = dp + 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(bz)))))
	if cr != 0 {
		cp = cr
		o = bz
		u = by
		goto cl
	}
	ag = bz
	bA = by
	goto r
cm:
	dp = o
	by = u + 1
	goto O
K:
	if aS != 58 {
		ag = o
		bA = u
		goto r
	}
	do = o + 1
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(do)))))
	if eJ != 58 {
		ag = o
		bA = u
		goto r
	}
	dp = do
	by = u
	goto O
cp:
	cq = 1
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[176]))))
	if eI&cq == 0 {
		aT = aT + cq
		bx = dn
		goto cn
	}
	goto cq
ci:
	p = j + 1
	goto f
P:
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[181]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	goto J
cj:
	cv = cu
cZ:
	T = cv & 255
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[182]))))
	if j != fd {
		goto l
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[183]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[184]))))
	if ct&223 != eP {
		goto l
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[185]))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eQ != eR&223 {
		goto l
	}
	if j < 3 {
		goto P
	}
	ds = j - 2
	aW = e + 2
	aX = aV + 23764818
c0:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if eS != eT&223 {
		goto l
	}
	cw = 1
	dt = ds - 1
	if dt != 0 {
		ds = dt
		aW = aW + cw
		aX = aX + cw
		goto c0
	}
	goto P
l:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[186]))))
	if cx != 0 {
		cv = cx
		goto cZ
	}
	goto J
Q:
	g = dx + dw
	goto b
ce:
	dv = 1
	if ah&dv == 0 {
		dw = ah
		dx = dv
		goto Q
	}
	goto cf
c1:
	dw = bB
	dx = base.I64_extend_i32_u(base.B2i32(a0 != 0))
	goto Q
I:
	goto c1
R:
	if (F|32)&255 != 101 {
		q = v
		G = F
		goto j
	}
	cI = e + cG
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(cI+1))))
	if uint32((cJ-58)&255) <= 245 {
		goto c2
	}
c3:
	if cH == 156 {
		goto c4
	}
c5:
	a8 = base.I32_wrap_i64(v) + e + 2
	bF = v + 2
c6:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if uint32((a9-58)&255) <= 245 {
		goto c7
	}
c8:
	a8 = a8 + 1
	bF = bF + 1
	goto c6
S:
	E = cD
	bD = ai
	a4 = 154
	a5 = D
	a2 = E
	bC = bD
	a3 = a4
	cE = a5
T:
	if a2 == 0 {
		goto c9
	}
	a6 = base.I32_wrap_i64(bC)
	dA = bC
da:
	cF = a6 + 1
	bE = dA + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(a6+(e+1)))))
	if 245 < uint32((a7-58)&255) {
		a6 = cF
		dA = bE
		goto da
	}
	if a7&255 != 95 {
		cG = cF
		v = bE
		F = a7
		cH = cE
		goto R
	}
	E = 0
	bD = bE
	a4 = 183
	a2 = E
	bC = bD
	a3 = a4
	goto T
db:
	cD = 1
	goto S
ca:
	cA = V & 255
	if cA == 95 {
		cB = 183
		*(*int32)(unsafe.Add(a, uint32(c))) = cB
		cC = cB
		goto cb
	}
	if cA != 46 {
		cG = U
		v = ai
		F = V
		cH = D
		goto R
	}
	if D != 156 {
		goto db
	}
	cD = 0
	goto S
c9:
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	E = 1
	a5 = a3
	a2 = E
	cE = a5
	goto T
c2:
	switch cJ - 43 {
	case 0, 2:
	default:
		q = v
		G = F
		goto j
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cI+2))))
	if uint32((e2-58)&255) < 246 {
		q = v
		G = F
		goto j
	}
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint32(c))) = 154
	goto c5
c7:
	if a9&255 == 95 {
		*(*int32)(unsafe.Add(a, uint32(c))) = 183
		goto c8
	}
	q = bF
	G = a9
	goto j
p:
	cL = aL + base.I32_wrap_i64(g)
	if 0 < W {
		aL = cL
		Q = W
		goto bE
	}
	goto b7
b6:
	cK = 22
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cK
	bc = cK
	W = Q - 1
	goto p
b5:
	bc = 22
	W = Q + 1
	goto p
}
func Fn20997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, o, d, p, e, q, c, i, j, r, s, t, u, b, v, f int32
	var w, k, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var l, g, L, N, n, O, P, Q, R, S int32
	_, _, _ = y, E, G
	h = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = Fn20981(m, l0, p, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
f:
	m.G0 = d + 16
	return
a:
	return
e:
	if l1 != 2 {
		n = h
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if c == 0 {
		goto b
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	j = 514
	if i&j != j {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if r != 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b = s
g:
	if b == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if v != 36 {
		goto h
	}
	l = 0
	g = Fn20443(m, e, l, b+1, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if uint32(g) < 4294967291 {
		n = g
		goto c
	}
	if g == -2 {
		goto b
	}
	Fn20454(m, l0, b, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	Fn20477(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
c:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+n))))
	Q = *(*int32)(unsafe.Add(a, uint32(P&15<<2)+uint32(_consts[187])))
	Fn20062(m, l0, Q, -1, 1, 0)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
d:
	if i&1 != 0 {
		goto b
	}
	t = Fn19937(m, c, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	f = Fn19948(m, 9064470, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if f != 0 {
		goto i
	}
	Fn20064(m, l0)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto b
i:
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = Fn19988(m, x, f, -1, k, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[158]))
	if A != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[177]))
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
j:
	B = *(*int32)(unsafe.Add(a, _consts[165]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25704416
	F = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, _consts[163])) = F - C
	G = 25704452
	H = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = H - 1
	goto k
}
func Fn21207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, i, j, k, d, u, l, v, w, x, e, y, z, A, n int32
	var o, p, B, C, D, f, q, g, r, E, s, h, F, G int32
	var c int64
	t = m.G0
	b = t - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	k = i + j + 8
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) <= uint32(d) {
		goto e
	}
	if d != 0 {
		goto f
	}
	l = 64
g:
	c = base.I64_extend_i32_s(l)
h:
	if uint64(c) < uint64(base.I64_extend_i32_u(k)) {
		c = c << 1
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	w = Fn19928(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	e = Fn19932(m, v, c)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*uint32)(unsafe.Add(a, uint32(l3)+8)) = uint32(c)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	n = e
	o = A
	p = z
i:
	*(*int64)(unsafe.Add(a, uint32(n+o+p))) = 0
	if l2 == 0 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+68))
	if D == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	Fn21202(m, l0, l1, b, 14208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 7
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = u
	o = i
	p = j
	goto i
f:
	l = d
	goto g
a:
	return
j:
	Fn21202(m, l0, l1, l3, 14182)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q <= f {
		h = f
		goto d
	}
	g = l2 + 4
	r = q
l:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if E != 0 {
		goto m
	}
	h = 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn21202(m, l0, l1, b, 14207)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
m:
	s = r - 1
	if s != 0 {
		g = g + 4
		r = s
		goto l
	}
	h = f
	goto d
}
func Fn21562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, Z, b, aa, ab, ac, ad, w, ae, c, af, ag, ah, ai, x, g int32
	var y, aj, ak, al, z, h, A, am, B, i, C, D, j, an, ao, k int32
	var l, ap, e, E, aq, F, G, H, ar, I, J, K, L, as, N, n int32
	var o, O, P, at, d, f, Q, p, au, R, S, q, r, T, U, av int32
	var s, t, V, W, aw, X, ax, ay, az, aA, aB, aC, aD, aE, Y, aF int32
	var aG, u int32
	_, _ = aB, aF
	v = 0
	Z = m.G0
	b = Z - 192
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int32)(unsafe.Add(a, _consts[188]))
	m.T0[ab].(func(*base.Module, int32))(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[189]))
	w = m.T0[ad].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = w
	if w == 0 {
		goto h
	}
	c = Fn27962(m, l1, 8623239)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	if c == 0 {
		u = v
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ag < 0 {
		goto i
	}
	ai = Fn27949(m, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ai == 0 {
		g = x
		goto d
	}
	Fn27950(m, c)
	a = m.M
	g = x
d:
	if g < 0 {
		goto j
	}
	y = g
k:
	aj = Fn12044(m, y, b+24)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	if aj != -1 {
		goto l
	}
m:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(z)
	h = b + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 4095
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
n:
	A = Fn21481(m, b+8, c, b+7)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if A == 0 {
		goto o
	}
p:
	Fn21972(m, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = A
q:
	aF = Fn27952(m, c)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	u = Y
c:
	m.G0 = b + 192
	return u
a:
	return 0
h:
	u = 27
	goto c
i:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g = ah
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[15])) = 8
	y = -1
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if al&61440 == 16384 {
		Y = v
		goto q
	}
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	i = B
r:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(C != 32)&base.B2i32(C != 9) == 0 {
		goto s
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if an == 35 {
		goto b
	}
	ao = Fn28022(m, j)
	a = m.M
	if uint32(ao) < 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = j
	k = b + 188
	l = b + 180
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	e = 0
t:
	E = e + ap
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = 32
	if aq|F != F {
		goto u
	}
	if e == 0 {
		goto v
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	I = 0
w:
	J = I
x:
	if J != 0 {
		goto b
	}
	K = b + 188
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if as == 32 {
		goto y
	}
	N = 5
z:
	if N != 0 {
		goto b
	}
	n = b + 188
	o = b + 172
	O = 17
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if at != 34 {
		goto A
	}
	d = P
	f = 0
B:
	Q = d + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if p != 92 {
		goto C
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if au == 0 {
		q = f
		r = Q
		goto e
	}
	R = 1
	S = f + R
	if uint32(O) < uint32(S) {
		s = R
		goto f
	}
	q = S
	r = d + 2
e:
	T = 1
	U = q + T
	if uint32(U) <= uint32(O) {
		d = r
		f = U
		goto B
	}
	s = T
f:
	t = s
g:
	if t != 0 {
		goto b
	}
	V = b + 188
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	switch aw - 10 {
	case 0, 3:
		goto D
	default:
		X = 6
	}
E:
	if X != 0 {
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+180))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+184))
	az = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aB = Fn21563(m, l0, ax, ay, az, aA, 0)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
b:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if aD != 1 {
		goto n
	}
	goto p
s:
	D = i + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	i = D
	goto r
u:
	G = 1
	H = e + G
	if uint32(H) <= 2048 {
		e = H
		goto t
	}
	I = G
	goto w
v:
	J = 2
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(K))) = L + 1
	N = 0
	goto z
A:
	t = 3
	goto g
F:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(o))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(n))) = d + 2
	s = 0
	goto f
C:
	if p == 0 {
		goto G
	}
	if p == 34 {
		goto F
	}
	q = f
	r = Q
	goto e
G:
	t = 4
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	X = 0
	goto E
}
func Fn21736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, v, b, e, i, w, x, y, z, o, A, B, C, D, f, j int32
	var p, c, k, E, q, r, s, t, F, G, H, I, J, u, l, g int32
	var K, L, N, n, O, P, Q, R, S, T, U, d int32
	h = 0
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	if l2 == -1 {
		goto g
	}
	e = l0 + 256
	i = Fn21551(m, e, b+20, 4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if i == 0 {
		d = h
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i)+68)))
	if x&1 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if y == 0 {
		goto f
	}
	if l1 == 0 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if z&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if o != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[190]))
	if C <= 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21522(m, l1, 9247604, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	f = 0
	j = b + 20
	p = 16408
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(f)
	if l0 == f {
		goto d
	}
	if l0 == 0 {
		goto d
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+84)))
	if c == 0 {
		goto j
	}
	k = c << 1
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(k+(l0+84)))))
	if p == E {
		goto d
	}
	q = k - 2
	if q != 0 {
		k = q
		goto k
	}
	if 14 < uint32(c) {
		goto d
	}
	r = c
l:
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(l0+r<<(uint(s)%32))+86)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(j))) = l0
	t = c + s
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(t)
	*(*uint16)(unsafe.Add(a, uint32(j)+4)) = uint16(t)
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	G = *(*int32)(unsafe.Add(a, uint32(i)+52))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	I = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, 4, F, G)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = b + 20
	l = int32(*(*uint16)(unsafe.Add(a, uint32(u)+4)))
	if l == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	if g == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if K != 764702 {
		goto e
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(g)+84)))
	if uint32(L) < uint32(l) {
		goto e
	}
	N = l - 1
	*(*uint16)(unsafe.Add(a, uint32(g)+84)) = uint16(N)
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	n = Fn21551(m, e, b+28, 4)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if n != 0 {
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	Fn21550(m, e, b+20, 4)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if I != -1 {
		d = f
		goto c
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+488)))
	T = S | 16
	*(*uint16)(unsafe.Add(a, uint32(l0)+488)) = uint16(T)
	d = 11
c:
	m.G0 = b + 32
	return d
g:
	d = h
	goto c
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	Fn21550(m, e, b+20, 4)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	d = h
	goto c
h:
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if A <= 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[190]))
	if 0 < B {
		goto i
	}
	goto b
j:
	r = f
	goto l
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+68)))
	Q = P & 254
	*(*uint8)(unsafe.Add(a, uint32(n)+68)) = uint8(Q)
	goto n
}
func Fn21860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, d, y, z, h, A, k, b, B, e, l, C, n, o, D int32
	var E, p, F, q, G, f, H, I, r, J, s, K, L, N, O, t int32
	var P, Q, R, u, i, v, w, g, x int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 0 {
		goto d
	}
e:
	return 0
d:
	c = 0
	d = j
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+c))))
	h = z & 3
	if h == 0 {
		g = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b <= 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = B + b<<3 - 8
	l = b + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C != k {
		goto h
	}
	o = e + 4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	E = D | h
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(E)
	g = d
a:
	x = c + 1
	if uint32(x) < uint32(g) {
		c = x
		d = g
		goto f
	}
	goto e
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) < uint32(p) {
		goto i
	}
	q = p + 100
	G = *(*int32)(unsafe.Add(a, _consts[191]))
	f = m.T0[G].(func(*base.Module, int32, int32) int32)(m, q, 8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	if f == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = I << 3
	if r != 0 {
		goto k
	}
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if s&1 != 0 {
		goto m
	}
	t = s
n:
	P = t | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(P)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = f
	i = Q
	v = R
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + 1
	w = u + i<<3
	*(*uint16)(unsafe.Add(a, uint32(w)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	g = v
	goto a
h:
	n = l - 1
	if 2 <= n {
		e = e - 8
		l = n
		goto g
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = F
	i = b
	v = d
	goto o
c:
	return 0
j:
	return 27
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	base.MemoryCopy(m, f, J, r)
	goto l
m:
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = *(*int32)(unsafe.Add(a, _consts[188]))
	m.T0[L].(func(*base.Module, int32))(m, K)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	t = O
	goto n
}
func Fn21875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, w, b, x, j, y, z, A, k, e, l, B, n, o, p, C int32
	var q, f, r, D, s, t, u, E, g, F, G, c, H, h, I, v int32
	var J, K, i int32
	d = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	if l1 == d {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if x&8 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if j != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[192]))
	if A <= 0 {
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto g
	}
	p = d
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 67108864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	Fn21524(m, l1, 9242059, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto i
	}
	f = q
	r = 0
j:
	D = *(*int32)(unsafe.Add(a, uint32(f+4)+4))
	s = r + D
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t != 0 {
		f = t
		r = s
		goto j
	}
	u = s
k:
	if 67108865 <= uint32(l4+u) {
		goto l
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto c
	}
	if l2 == 3 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if F == l2 {
		v = g
		goto m
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[191]))
	c = m.T0[G].(func(*base.Module, int32, int32) int32)(m, 1, 24)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	if c == 0 {
		i = 27
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l2
	h = c + 4
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 67108864
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	v = c
m:
	J = Fn22169(m, v+4, l3, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	i = J
d:
	m.G0 = b + 16
	return i
e:
	y = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if y <= 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[192]))
	if 0 < z {
		goto f
	}
	goto a
g:
	e = k
	l = d
n:
	B = *(*int32)(unsafe.Add(a, uint32(e+4)+4))
	n = l + B
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o != 0 {
		e = o
		l = n
		goto n
	}
	p = n
	goto h
b:
	return 0
i:
	u = 0
	goto k
l:
	Fn21514(m, l1, 9115327, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	i = 100
	goto d
}
func Fn22131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, h, s, b, t, u, d, v, w, x, i, y, z, A int32
	var j, B, C, D, E, F, G, H, I, J, K, g, L, k, N, O int32
	var P, Q, l, n, R, S, T, U, e, o, V, f int32
	var p int64
	_ = P
	q = m.G0
	c = q - 96
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l1)+1033))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	h = 27
	s = *(*int32)(unsafe.Add(a, _consts[191]))
	b = m.T0[s].(func(*base.Module, int32, int32) int32)(m, 1, 128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if b == 0 {
		f = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[193]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r << 24 >> 31 & 23810916
	d = b + 68
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 65536
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = *(*int32)(unsafe.Add(a, _consts[191]))
	i = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 1, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	if i == 0 {
		goto c
	}
	j = Fn21369(m, c+16, 25521236, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if j != 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	P = m.T0[O].(func(*base.Module, int32, int32) int32)(m, c+16, 79)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	l = 0
	n = Fn22118(m, k+4, l2, l, L+352, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	Fn21361(m, c+12, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	f = n
b:
	m.G0 = c + 96
	return f
a:
	return 0
c:
	z = *(*int32)(unsafe.Add(a, _consts[188]))
	m.T0[z].(func(*base.Module, int32))(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = h
	goto b
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	D = *(*int32)(unsafe.Add(a, _consts[188]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn21339(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, _consts[188]))
	m.T0[H].(func(*base.Module, int32))(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[188]))
	m.T0[J].(func(*base.Module, int32))(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = j
	goto b
e:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = g
f:
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if o != 0 {
		e = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	f = l
	goto b
}
func Fn22358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, x, f, g, h, i, d, y, z, A, B, C, D, E, F, G int32
	var j, b, k, l, n, u, e, H, c, I, J, K, o, p, L, q int32
	var N, r, O, s, P, Q, R, S, T, U, V, W, X, v, w int32
	if l4 <= 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if t == 0 {
		} else {
			x = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			f = *(*int32)(unsafe.Add(a, uint32(x)+20))
			g = l1
			h = l3
			i = l4
			for {
				d = h << 2
				y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
				z = *(*int32)(unsafe.Add(a, uint32(d+y)))
				A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
				B = *(*int32)(unsafe.Add(a, uint32(A+d)))
				C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C+d)))
				E = *(*int32)(unsafe.Add(a, uint32(l2)))
				F = *(*int32)(unsafe.Add(a, uint32(E+d)))
				G = *(*int32)(unsafe.Add(a, uint32(g)))
				j = z
				b = G
				k = B
				l = D
				n = F
				u = t
				for {
					e = 2
					H = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
					c = 1
					I = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					K = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
					*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(K)
					o = 255
					p = f + (H^o)<<(uint(e)%32)
					L = *(*int32)(unsafe.Add(a, uint32(p)+2048))
					q = f + (I^o)<<(uint(e)%32)
					N = *(*int32)(unsafe.Add(a, uint32(q)+1024))
					r = f + (J^o)<<(uint(e)%32)
					O = *(*int32)(unsafe.Add(a, uint32(r)))
					s = 16
					P = int32(uint32(L+(N+O)) >> (uint(s) % 32))
					*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(P)
					Q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
					R = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[195])))
					S = *(*int32)(unsafe.Add(a, uint32(r)+3072))
					T = int32(uint32(Q+(R+S)) >> (uint(s) % 32))
					*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(T)
					U = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
					V = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
					W = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[194])))
					X = int32(uint32(U+(V+W)) >> (uint(s) % 32))
					*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(X)
					v = u - c
					if v != 0 {
						j = j + c
						b = b + 4
						k = k + c
						l = l + c
						n = n + c
						u = v
						continue
					}
					break
					break
				}
				w = 1
				if 2 <= i {
					g = g + 4
					h = h + w
					i = i - w
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, C, c, D, h, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l1
	k = l3
	l = l4
b:
	n = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(s+p))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + 4
		k = k + y
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	c = 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	h = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	*(*uint16)(unsafe.Add(a, uint32(f+c))) = uint16(H)
	w = b + 12
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, C, c, D, h, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l1
	k = l3
	l = l4
b:
	n = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(s+p))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + 4
		k = k + y
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	c = 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	h = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	*(*uint16)(unsafe.Add(a, uint32(f+c))) = uint16(H)
	w = b + 16
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, h, C, c, D, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l1
	k = l3
	l = l4
b:
	n = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(s+p))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + 4
		k = k + y
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	h = 4
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	c = 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	*(*uint16)(unsafe.Add(a, uint32(f+c))) = uint16(H)
	w = b + 12
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, h, C, c, D, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l1
	k = l3
	l = l4
b:
	n = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(s+p))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + 4
		k = k + y
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	h = 4
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	c = 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	*(*uint16)(unsafe.Add(a, uint32(f+c))) = uint16(H)
	w = b + 16
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, C, h, D, c, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l1
	k = l3
	l = l4
b:
	n = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	*(*uint16)(unsafe.Add(a, uint32(s+p))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + 4
		k = k + y
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	h = 4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	c = 2
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+14))))
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	*(*uint16)(unsafe.Add(a, uint32(f+c))) = uint16(H)
	w = b + 16
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, c, C, h, D, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = l1
	k = l3
	l = l4
b:
	n = k << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(i)+2)))
	*(*uint16)(unsafe.Add(a, uint32(s+p))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	*(*uint16)(unsafe.Add(a, uint32(p+r))) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(i)+6)))
	*(*uint16)(unsafe.Add(a, uint32(p+q))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + 4
		k = k + y
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	c = 2
	C = int32(*(*uint16)(unsafe.Add(a, uint32(b+c))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(C)
	h = 4
	D = int32(*(*uint16)(unsafe.Add(a, uint32(b+h))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	*(*uint16)(unsafe.Add(a, uint32(g+c))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	*(*uint16)(unsafe.Add(a, uint32(e+c))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(b+14))))
	*(*uint16)(unsafe.Add(a, uint32(f+c))) = uint16(H)
	w = b + 16
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, A, B, d, n, o, e, j, k, C, D, c, p, q, r, s int32
	var f, b, g, t, E, h, F, u, G, H, i, v, I, J, K, L int32
	var w, N, x, l, O, y, P, Q, R int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	*(*int32)(unsafe.Add(a, uint32(l4))) = z - A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	d = l5 - 1
	if d == 0 {
	} else {
		n = d & 3
		if n != 0 {
			o = l4
			e = 0
			for {
				j = o + 4
				k = 1
				C = int32(*(*uint8)(unsafe.Add(a, uint32(l2+e+k))))
				D = int32(*(*uint8)(unsafe.Add(a, uint32(l3+e+k))))
				*(*int32)(unsafe.Add(a, uint32(j))) = C - D
				c = e + k
				if n != c {
					o = j
					e = c
					continue
				}
				break
				break
			}
			p = l2 + c
			q = l3 + c
			r = j
			s = d - c
		} else {
			p = l2
			q = l3
			r = l4
			s = d
		}
		if uint32(l5-2) < 3 {
		} else {
			f = 0
			b = r + 16
			for {
				g = p + f
				t = 1
				E = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
				h = q + f
				F = int32(*(*uint8)(unsafe.Add(a, uint32(h+t))))
				*(*int32)(unsafe.Add(a, uint32(b-12))) = E - F
				u = 2
				G = int32(*(*uint8)(unsafe.Add(a, uint32(g+u))))
				H = int32(*(*uint8)(unsafe.Add(a, uint32(h+u))))
				*(*int32)(unsafe.Add(a, uint32(b-8))) = G - H
				i = 4
				v = 3
				I = int32(*(*uint8)(unsafe.Add(a, uint32(g+v))))
				J = int32(*(*uint8)(unsafe.Add(a, uint32(h+v))))
				*(*int32)(unsafe.Add(a, uint32(b-i))) = I - J
				K = int32(*(*uint8)(unsafe.Add(a, uint32(g+i))))
				L = int32(*(*uint8)(unsafe.Add(a, uint32(h+i))))
				*(*int32)(unsafe.Add(a, uint32(b))) = K - L
				w = f + i
				if s != w {
					f = w
					b = b + 16
					continue
				}
				break
				break
			}
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if N == 0 {
	} else {
		x = B + l1<<2
		l = x + 52
		O = *(*int32)(unsafe.Add(a, uint32(l)))
		y = O - 1
		*(*int32)(unsafe.Add(a, uint32(l))) = y
		if y != 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+200))
			Q = *(*int32)(unsafe.Add(a, uint32(l0)+264))
			R = base.I32_div_u_s(P, Q)
			*(*int32)(unsafe.Add(a, uint32(l))) = R
			*(*int32)(unsafe.Add(a, uint32(x+12))) = 15033
		}
	}
	return
}
func Fn22562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, f, e, v, w, x, y, z, A, B, g, h, i, j, C, D int32
	var E, F, k, l, c, n, q, G, H, d, o, I, b, r, J, K int32
	var L, s, N, O, P, Q, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(e)+32))
			w = *(*int32)(unsafe.Add(a, uint32(e)+28))
			x = *(*int32)(unsafe.Add(a, uint32(e)+24))
			y = *(*int32)(unsafe.Add(a, uint32(e)+20))
			z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l1)))
			g = l2
			h = l3
			i = l4
			for {
				j = g << 2
				C = *(*int32)(unsafe.Add(a, uint32(z+j)))
				D = *(*int32)(unsafe.Add(a, uint32(j+A)))
				E = *(*int32)(unsafe.Add(a, uint32(j+B)))
				F = *(*int32)(unsafe.Add(a, uint32(h)))
				k = C
				l = D
				c = F
				n = E
				q = p
				for {
					G = int32(*(*int16)(unsafe.Add(a, uint32(l))))
					H = int32(*(*int16)(unsafe.Add(a, uint32(n))))
					d = 1
					o = H << (uint(d) % 32)
					I = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					b = 2
					r = I << (uint(b) % 32)
					J = *(*int32)(unsafe.Add(a, uint32(y+r)))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(o+(f+J<<(uint(d)%32))))))
					*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(K)
					L = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(b) % 32)
					N = *(*int32)(unsafe.Add(a, uint32(v+s)))
					O = int32(*(*uint16)(unsafe.Add(a, uint32(f+(L+N)>>16<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(c+b))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(s+x)))
					Q = int32(*(*uint16)(unsafe.Add(a, uint32(f+P<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(Q)
					t = q - d
					if t != 0 {
						k = k + b
						l = l + b
						c = c + 6
						n = n + b
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= i {
					g = g + u
					h = h + 4
					i = i - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, C, c, D, h, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + y
		k = k + 4
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(C)
	c = 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(D)
	h = 4
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b+h))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(H)
	w = b + 12
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, z, A, B, j, k, l, n, q, r, s, t, u, e, f, b int32
	var v, g, h, C, c, D, E, F, G, H, w, o, i, x, p, I int32
	var J, K, y int32
	if l4 <= 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = l2
	k = l3
	l = l4
b:
	n = j << 2
	q = *(*int32)(unsafe.Add(a, uint32(z+n)))
	r = *(*int32)(unsafe.Add(a, uint32(n+A)))
	s = *(*int32)(unsafe.Add(a, uint32(n+B)))
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	u = 0
	if d != 1 {
		goto c
	}
	i = t
	x = u
d:
	p = x << 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s+p))))
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(I)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(p+r))))
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(J)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(p+q))))
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(K)
e:
	y = 1
	if 2 <= l {
		j = j + y
		k = k + 4
		l = l - y
		goto b
	}
a:
	return
c:
	e = r
	f = q
	b = t
	v = u
	g = s
f:
	h = 4
	C = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	*(*uint16)(unsafe.Add(a, uint32(b+h))) = uint16(C)
	c = 2
	D = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(b+c))) = uint16(D)
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(g+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+10))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+8))) = uint16(G)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f+c))))
	*(*uint16)(unsafe.Add(a, uint32(b+6))) = uint16(H)
	w = b + 12
	o = v + c
	if d&-2 != o {
		e = e + h
		f = f + h
		b = w
		v = o
		g = g + h
		goto f
	}
	if d&1 == 0 {
		goto e
	}
	i = w
	x = o
	goto d
}
func Fn22586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, f, e, v, w, x, y, z, A, B, g, h, i, j, C, D int32
	var E, F, k, l, c, n, q, G, H, d, o, I, b, r, J, K int32
	var L, s, N, O, P, Q, t, u int32
	if l4 <= 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		if p == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+456))
			v = *(*int32)(unsafe.Add(a, uint32(e)+32))
			w = *(*int32)(unsafe.Add(a, uint32(e)+28))
			x = *(*int32)(unsafe.Add(a, uint32(e)+24))
			y = *(*int32)(unsafe.Add(a, uint32(e)+20))
			z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			B = *(*int32)(unsafe.Add(a, uint32(l1)))
			g = l2
			h = l3
			i = l4
			for {
				j = g << 2
				C = *(*int32)(unsafe.Add(a, uint32(z+j)))
				D = *(*int32)(unsafe.Add(a, uint32(j+A)))
				E = *(*int32)(unsafe.Add(a, uint32(j+B)))
				F = *(*int32)(unsafe.Add(a, uint32(h)))
				k = C
				l = D
				c = F
				n = E
				q = p
				for {
					G = int32(*(*int16)(unsafe.Add(a, uint32(l))))
					H = int32(*(*int16)(unsafe.Add(a, uint32(n))))
					d = 1
					o = H << (uint(d) % 32)
					I = int32(*(*int16)(unsafe.Add(a, uint32(k))))
					b = 2
					r = I << (uint(b) % 32)
					J = *(*int32)(unsafe.Add(a, uint32(y+r)))
					K = int32(*(*uint16)(unsafe.Add(a, uint32(o+(f+J<<(uint(d)%32))))))
					*(*uint16)(unsafe.Add(a, uint32(c+4))) = uint16(K)
					L = *(*int32)(unsafe.Add(a, uint32(w+r)))
					s = G << (uint(b) % 32)
					N = *(*int32)(unsafe.Add(a, uint32(v+s)))
					O = int32(*(*uint16)(unsafe.Add(a, uint32(f+(L+N)>>16<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(c+b))) = uint16(O)
					P = *(*int32)(unsafe.Add(a, uint32(s+x)))
					Q = int32(*(*uint16)(unsafe.Add(a, uint32(f+P<<(uint(d)%32)+o))))
					*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Q)
					t = q - d
					if t != 0 {
						k = k + b
						l = l + b
						c = c + 6
						n = n + b
						q = t
						continue
					}
					break
					break
				}
				u = 1
				if 2 <= i {
					g = g + u
					h = h + 4
					i = i - u
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22778(m *base.Module, l0 int32) {
	a := m.M
	var v, e, d, b, ao, ap, aq, ar, l, p, S, w, as, x, T, y int32
	var z, at, U, au, V, n, c, av, i, A, W, B, X, C, Y, D int32
	var Z, E, aa, ab, F, ac, G, ad, f, g, j, o, aw, H, q, r int32
	var I, ae, J, af, ag, K, s, t, L, ah, ai, aj, N, u, O, ak int32
	var P, al, am, Q, h, k, ax, ay, az, aA, aB, aC, an int32
	var R int64
	v = 0
	e = m.G0
	d = e + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = v
	b = Fn28044(m, 84)
	a = m.M
	if b == v {
		goto g
	}
h:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1000000000
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 15440
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15441
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 15442
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 15443
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15445
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15446
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15447
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15448
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15449
	*(*int32)(unsafe.Add(a, uint32(b))) = 15450
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 84
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	p = 9078519
	Fn27800(m)
	a = m.M
	S = Fn28014(m, p, 61)
	a = m.M
	if p == S {
		goto i
	}
	w = S - p
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[198]))))
	if as != 0 {
		n = l
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[199]))
	if x == 0 {
		n = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if T == 0 {
		n = l
		goto b
	}
	y = T
	z = x + 4
j:
	at = Fn28025(m, p, y, w)
	a = m.M
	if at == 0 {
		goto k
	}
l:
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if V != 0 {
		y = V
		z = z + 4
		goto j
	}
	n = l
b:
	c = n
m:
	if c == 0 {
		goto c
	}
	av = Fn28022(m, c)
	a = m.M
	if uint32(av-30) < 4294967265 {
		goto c
	}
	i = e + -48
	A = 30
	if (i^c)&3 != 0 {
		goto n
	}
	if c&3 == 0 {
		goto o
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(W)
	if W == 0 {
		goto p
	}
	B = e + -47
	X = 29
	C = c + 1
	if C&3 == 0 {
		goto q
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Y)
	if Y == 0 {
		h = X
		k = B
		goto a
	}
	D = e + -46
	Z = 28
	E = c + 2
	if E&3 == 0 {
		goto r
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(aa)
	if aa == 0 {
		h = Z
		k = D
		goto a
	}
	ab = 3
	F = e + -45
	ac = 27
	G = c + ab
	if G&ab == 0 {
		goto s
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ad)
	if ad == 0 {
		h = ac
		k = F
		goto a
	}
	f = 26
	g = e + -44
	j = c + 4
	o = 1
d:
	if o == 0 {
		Q = g
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aw == 0 {
		goto t
	}
	if uint32(f) < 4 {
		s = f
		t = g
		L = j
		goto f
	}
	H = f
	q = g
	r = j
u:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = -2139062144
	if (16843008-I|I)&ae != ae {
		ah = H
		ai = q
		aj = r
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = I
	J = 4
	af = q + J
	ag = r + J
	K = H - J
	if 3 < uint32(K) {
		H = K
		q = af
		r = ag
		goto u
	}
	s = K
	t = af
	L = ag
f:
	if s == 0 {
		Q = t
		goto e
	}
	ah = s
	ai = t
	aj = L
v:
	N = ah
	u = ai
	O = aj
w:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ak)
	if ak == 0 {
		goto x
	}
	P = 1
	al = u + P
	am = N - P
	if am != 0 {
		N = am
		u = al
		O = O + P
		goto w
	}
	Q = al
e:
	h = 0
	k = Q
a:
	if h != 0 {
		goto y
	}
z:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ax == 0 {
		goto c
	}
	ay = 120
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ay)
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -4
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e + -49
	az = Fn27986(m, i, 8990550, d)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto A
	}
	if az <= 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+60))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	if aC&223 == 77 {
		goto B
	}
	an = 1000
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB * an
c:
	m.G0 = d - -64
	return
g:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(ao)+20)) = 54
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.T0[aq].(func(*base.Module, int32))(m, l0)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		goto h
	}
A:
	return
i:
	c = 0
	goto m
D:
	n = U + 1
	goto b
k:
	U = y + w
	au = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if au == 61 {
		goto D
	}
	goto l
n:
	s = A
	t = i
	L = c
	goto f
o:
	f = A
	g = i
	j = c
	o = 1
	goto d
p:
	h = A
	k = i
	goto a
q:
	f = X
	g = B
	j = C
	o = 1
	goto d
r:
	f = Z
	g = D
	j = E
	o = 1
	goto d
s:
	f = ac
	g = F
	j = G
	o = 1
	goto d
t:
	h = f
	k = g
	goto a
x:
	h = N
	k = u
	goto a
y:
	base.MemoryFill(m, k, int32(0), h)
	goto z
B:
	an = 1000000
	goto C
}
func Fn23132(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, c, u, k, v, w, x, l, b, y, g, d, h, f, z, n int32
	var A, B, C, D, o, E, i, F, p, G, H, I, J, K, L, N int32
	var q, e int64
	var r, j, s float64
	_, _, _, _ = y, H, J, L
	t = m.G0
	c = t - 400
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < u {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if k == 0 {
		goto f
	}
	if l3 != 0 {
		goto b
	}
	if base.F64_ne(l1, l1) != 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[200]))))
	if w&1 == 0 {
		goto b
	}
	q = base.I64_reinterpret_f64(l1)
	if 9218868437227405312 < uint64(q&9223372036854775807) {
		j = math.Float64frombits(uint64(0x7ff8000000000000))
		goto d
	}
	r = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(l1), r) != 0 {
		j = r
		goto d
	}
	if q < 0 {
		goto g
	}
	j = base.F64_floor(l1)
d:
	s = j
h:
	if base.F64_gt(l1, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_le(l1, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(l1, s) != 0 {
		goto b
	}
	Fn23130(m, l0, base.I32_trunc_sat_f64_s(l1), base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)), l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	m.G0 = c + 400
	return l2
f:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	Fn26696(m, l2)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		goto c
	}
a:
	return 0
b:
	l = 8
	b = c + l
	*(*int32)(unsafe.Add(a, uint32(b))) = 23897712
	y = Fn23272(m, c+12)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23913396
	d = c + 296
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23910404
	f = c + 360
	z = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(z)
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 23905156
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9357320
	Fn23633(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23654(m, B+752, b, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if l3 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < D {
		goto e
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = Fn23308(m, c+376, l3, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if o < 0 {
		goto i
	}
	p = o >> 5
j:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	Fn23299(m, b, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn23309(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 24309368
	J = Fn23295(m, b, c+376, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn23827(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
g:
	s = base.F64_ceil(l1)
	goto h
i:
	p = E
	goto j
}
func Fn23383(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, r, F, G, h, H, s, I, J, K, t, i, j, k, L, N int32
	var u, e, O, P, v, l, n, o, c, f, w, x, y, z, A, p int32
	var g, d, B int32
	var q, C, D, E, Q int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	q = base.I64_extend_i32_s(b) - 1
	C = q * 365
	if 0 < b {
		r = base.I32_wrap_i64(q)
		F = base.I32_div_u_s(r, int32(400))
		G = base.I32_div_u_s(r, int32(100))
		D = base.I64_extend_i32_u(F) + (C + int64(uint64(q)>>2)&1073741823) + 1721423
		E = base.I64_extend_i32_u(G)
	} else {
		h = 0 - b
		H = base.I32_div_u_s(h, int32(400))
		s = -1
		I = base.I32_div_u_s(h, int32(100))
		D = base.I64_extend_i32_s(1721422-int32(uint32(h)>>2)) + base.I64_extend_i32_s(H^s) + C
		E = base.I64_extend_i32_s(I ^ s)
	}
	if b&3 != 0 {
		i = 0
	} else {
		J = base.I32_rem_s(b, int32(100))
		if J != 0 {
			i = 12
		} else {
			K = base.I32_rem_s(b, int32(400))
			if K != 0 {
				t = 0
			} else {
				t = 12
			}
			i = t
		}
	}
	Q = int64(*(*int16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[201]))))
	j = base.I32_trunc_sat_f64_s(base.F64_sub(base.F64_convert_i32_s(l1), base.F64_add(base.F64_convert_i64_s(Q+(base.I64_extend_i32_s(int32(1))+D-E)-2440586+2440588), float64(-0.5))))
	if j <= 79 {
		k = b - 1
		if k&3 != 0 {
			e = 30
		} else {
			L = base.I32_rem_s(k, int32(100))
			if L != 0 {
				e = 31
			} else {
				N = base.I32_rem_s(k, int32(400))
				if N != 0 {
					u = 30
				} else {
					u = 31
				}
				e = u
			}
		}
		n = e
		o = b - 79
		c = e + j + 255
	} else {
		if b&3 != 0 {
			l = 30
		} else {
			O = base.I32_rem_s(b, int32(100))
			if O != 0 {
				l = 31
			} else {
				P = base.I32_rem_s(b, int32(400))
				if P != 0 {
					v = 30
				} else {
					v = 31
				}
				l = v
			}
		}
		n = l
		o = b - 78
		c = j - 80
	}
	if c < n {
		p = c
		g = 0
	} else {
		f = c - n
		if f <= 154 {
			w = 31
			x = base.I32_div_s(base.I32_extend16_s(f), w)
			p = base.I32_extend16_s(f - x*w)
			g = base.I32_trunc_sat_f64_s(base.F64_convert_i32_u(x&65535)) + 1
		} else {
			y = f - 155
			z = 30
			A = base.I32_div_u_s(y, z)
			p = y - A*z
			g = base.I32_trunc_sat_f64_s(base.F64_convert_i32_u(A)) + 6
		}
	}
	d = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+100)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+119)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	B = 257
	*(*uint16)(unsafe.Add(a, uint32(l0)+101)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+123)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = g
	*(*uint16)(unsafe.Add(a, uint32(l0)+105)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p + d
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c + d
	return
}
func Fn23499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, c, d, x, i, y, j, k, e, z, A, f, l, Z, B, g int32
	var C, n, aa, ab, o, p, q, D, E, F, G, H, I, J, r, h int32
	var K, L, N, O, s, t, u, ac, b, ad, ae, P, Q, v, R, S int32
	var af, T, ag, ah, w, U, ai, aj, ak, al, V, W int32
	var X int64
	Y = m.G0
	c = Y - 32
	m.G0 = c
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = 0
d:
	if d == 5 {
		goto a
	}
	x = d << 2
	i = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[202])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	if y <= i {
		goto a
	}
	j = y
	k = i
e:
	e = c + 24
	z = j + k
	A = 2
	f = base.I32_div_s(z, A)
	l = *(*int32)(unsafe.Add(a, uint32(f<<(uint(A)%32))+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto f
	}
	Z = Fn28022(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
g:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	B = c + 8
	g = 0
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if g < n {
		goto h
	}
	L = g
i:
	if L < C {
		goto j
	}
	N = g
k:
	O = N
l:
	s = O
m:
	if s < 0 {
		goto n
	}
	if s == 0 {
		goto o
	}
	t = f
	u = k
p:
	if u < t {
		j = t
		k = u
		goto e
	}
a:
	V = d + 1
	if V != 24 {
		d = V
		goto d
	}
	W = 0
q:
	m.G0 = c + 32
	return W
o:
	if z < -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1)+10)) = uint8(d)
	ac = f - i
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(ac)
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto r
	}
s:
	W = 1
	goto q
f:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto g
h:
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	o = C
	p = aa
	q = ab
	D = g
	E = n
t:
	if o == 0 {
		goto u
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	G = base.I32_extend8_s(F)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	I = base.I32_extend8_s(H)
	if I < G {
		goto v
	}
	J = D
w:
	if G < I {
		goto x
	}
	r = J
y:
	if F != H {
		O = r
		goto l
	}
	h = 1
	K = E - h
	if K != 0 {
		o = o - h
		p = p + h
		q = q + h
		D = r
		E = K
		goto t
	}
	L = n
	goto i
u:
	s = 1
	goto m
v:
	J = 1
	goto w
x:
	r = -1
	goto y
j:
	N = -1
	goto k
n:
	t = j
	u = f + 1
	goto p
r:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24939(m, ad)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < P {
		goto z
	}
A:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ai != 0 {
		goto B
	}
c:
	Fn24939(m, b)
	a = m.M
	al = m.ExcPending
	if al == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 0
		goto s
	}
b:
	return 0
z:
	Q = 0
	v = Q
	R = P
	S = Q
C:
	af = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(af+v)))
	if T != 0 {
		goto D
	}
	w = R
E:
	U = S + 1
	if U < w {
		v = v + 4
		R = w
		S = U
		goto C
	}
	goto A
D:
	Fn24939(m, T)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = ah
	goto E
B:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25474(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, x, b, y, j, k, c, f, l, n, z, g, h, o, A, p int32
	var B, C, q, r, D, s, t, i, E, F, u, v, w, G, H, d int32
	var I, J int64
	e = 0
	x = m.G0
	b = x - 48
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if j < e {
		goto d
	}
	k = j >> 5
e:
	if k == 0 {
		goto c
	}
	c = 0
	f = e
	l = e
	n = e
f:
	if c != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if s < 0 {
		goto h
	}
	t = s >> 5
i:
	if t <= 0 {
		d = 1
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn23561(m, b+32, b, l0, l2)
	a = m.M
	i = 0
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i < E {
		d = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if w == 0 {
		goto j
	}
k:
	if 0 <= v {
		c = v
		f = F
		l = u
		n = w
		goto f
	}
c:
	d = 1
b:
	m.G0 = b + 48
	return d
d:
	k = y
	goto e
g:
	switch f {
	case 0:
	default:
		goto a
	case 2:
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q < 0 {
		goto m
	}
	r = q >> 5
n:
	if c < r {
		goto a
	}
	goto c
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if g < 0 {
		goto o
	}
	h = g >> 5
p:
	if uint32(h) <= uint32(c) {
		goto a
	}
	if c != h-1 {
		goto a
	}
	o = 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g&2 != 0 {
		goto q
	}
	p = A
r:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c<<(uint(o)%32)+p))))
	if B != 39 {
		goto a
	}
	d = o
	goto b
o:
	h = z
	goto p
q:
	p = l0 + 6
	goto r
m:
	r = C
	goto n
h:
	t = D
	goto i
j:
	G = Fn26618(m, l1, u)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto s
	}
	if G == 0 {
		d = i
		goto b
	}
	goto k
s:
	return 0
}
func Fn23587(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var bD, b, an, ao, ap, bE, f, aq, ar, l, c, F, G, as, H, at int32
	var I, au, av, J, aw, ax, K, p, n, bF, o, ay, az, aA, L, aB int32
	var aC, q, aD, aE, bG, N, bH, bI, aF, r, bJ, aG, bK, O, aH, aI int32
	var P, aJ, aK, g, aL, aM, s, aN, aO, t, aP, aQ, aR, aS, i, Q int32
	var R, aT, u, S, aU, bL, aV, aW int32
	var v, aX, aY, bM, T, aZ, bN, U, a0, bO, V, a1, bP, w, x, y int64
	var a2, W, a3, z, a4, X, A, Y, bQ, a5, a6, Z, a7, a8, aa, ab int64
	var a9, ba, B, bb, j, bc, bd, be, bf, bg, ac, ad, bh, C, bi, ae int64
	var af, bj, bk, ag, ah, bl, bm, bn, bo, ai, aj, bp, D, bq, ak, al int64
	var br, am, bs, bt, bu, d, bv, bw, bx, bR int64
	var by, bS, bz, bT, bA, bU, bV, E, h, k, bB, bC, e float64
	_ = bL
	bD = m.G0
	b = bD - 80
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	an = 32
	ao = b + an
	ap = b + 72
	bE = m.G0
	f = bE - an
	m.G0 = f
	aq = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if aq == 0 {
		h = float64(0)
		goto b
	}
	ar = l1 + aq
	if 309 < ar {
		h = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if ar < -323 {
		goto i
	}
	aX = *(*int64)(unsafe.Add(a, uint32(ao)))
	l = base.I32_wrap_i64(aX)
	c = base.I32_wrap_i64(int64(uint64(aX) >> 32))
	if 15 < c {
		goto d
	}
	if 4294967274 <= uint32(l1) {
		goto j
	}
	if uint32(l1) <= 22 {
		goto k
	}
	I = 0
	if l1 < I {
		goto e
	}
	au = 15 - c
	av = l1 - au
	if 22 < av {
		goto e
	}
	if c <= 0 {
		goto l
	}
	J = I
	a0 = 0
m:
	bO = int64(*(*int8)(unsafe.Add(a, uint32(J+l))))
	V = bO + a0*10 - 48
	aw = J + 1
	if c <= aw {
		goto n
	}
	if uint64(V) < 1844674407370955161 {
		J = aw
		a0 = V
		goto m
	}
n:
	bA = base.F64_convert_i64_u(V)
o:
	ax = 3
	bU = *(*float64)(unsafe.Add(a, uint32(au<<(uint(ax)%32))+uint32(_consts[205])))
	bV = *(*float64)(unsafe.Add(a, uint32(av<<(uint(ax)%32))+uint32(_consts[205])))
	h = base.F64_mul(base.F64_mul(bA, bU), bV)
b:
	*(*float64)(unsafe.Add(a, uint32(ap))) = h
	aU = 1
p:
	m.G0 = f + 32
	k = *(*float64)(unsafe.Add(a, uint32(b)+72))
	if aU != 0 {
		e = k
		goto a
	}
	d = base.I64_reinterpret_f64(k)
	bL = base.B2i32(d&9218868437227405312 == 0)
	if d&9218868437227405312 == 0 {
		goto q
	}
	aV = base.I32_wrap_i64(int64(uint64(d)>>52))&2047 - 1076
r:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	bv = 1
	if d&9218868437227405312 == 0 {
		goto s
	}
	bw = 9007199254740993
t:
	bx = d<<(uint(bv)%64)&9007199254740990 | bw
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bx
	bR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bR
	aW = Fn23589(m, b+24, l1, b+8)
	a = m.M
	if aW < 0 {
		e = k
		goto a
	}
	if aW != 0 {
		goto u
	}
	if d&1 == 0 {
		e = k
		goto a
	}
	if d < 0 {
		goto v
	}
	e = base.F64_reinterpret_i64(d + 1)
a:
	m.G0 = b + 80
	return e
i:
	h = float64(0)
	goto b
c:
	if n != c {
		goto w
	}
	o = l1
	y = x
	a2 = 0
x:
	ay = 0
	if uint64(y) <= 18014398509481983 {
		goto y
	}
	L = ay
	z = y
z:
	if 0 <= z {
		goto A
	}
	q = L
	A = z
B:
	if o < -348 {
		h = float64(0)
		goto b
	}
	aD = 0
	Y = a2 << (uint(base.I64_extend_i32_u(aD-q)) % 64)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aD
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	aE = f + 16
	bG = base.I32_div_s(o+348, int32(8))
	N = bG << 4
	bH = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[206]))))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bH
	bQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(aE))) = bQ
	bI = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[208]))))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = bI
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aF != o {
		goto C
	}
	aG = q
	aa = A
	ab = Y
D:
	if ab == 0 {
		goto E
	}
	a9 = 9
F:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	O = aG + bK - -64
	ba = *(*int64)(unsafe.Add(a, uint32(f)+16))
	B = 4294967295
	bb = ba & B
	j = 32
	bc = int64(uint64(aa) >> (uint(j) % 64))
	bd = bb * bc
	be = int64(uint64(ba) >> (uint(j) % 64))
	bf = aa & B
	bg = be * bf
	ac = int64(uint64(bd)>>(uint(j)%64)) + be*bc + int64(uint64(bg)>>(uint(j)%64)) + int64(uint64(bd&B+int64(uint64(bf*bb)>>(uint(j)%64))+bg&B+2147483648)>>(uint(j)%64))
	if 18014398509481983 < uint64(ac) {
		goto G
	}
	aH = O
	ad = ac
H:
	aI = aH - 10
	bh = ad << 10
	if uint64(ad) < 17592186044416 {
		aH = aI
		ad = bh
		goto H
	}
	P = aI
	C = bh
I:
	if 0 <= C {
		goto J
	}
	g = P
	af = C
K:
	bj = (ab + a9) << (uint(base.I64_extend_i32_u(O-g)) % 64)
	aL = g + 1138
	if uint32(aL) <= uint32(g - -64) {
		goto L
	}
	aM = 0
M:
	if -1086 < g {
		goto N
	}
	s = aM
O:
	if 3 < uint32(s) {
		goto P
	}
	aN = 4 - s
	bk = base.I64_extend_i32_u(aN)
	aO = aN + g
	ag = int64(uint64(af) >> (uint(bk) % 64))
	ah = int64(uint64(bj)>>(uint(bk)%64)) + 9
	t = 60
Q:
	aP = aO + t
	bl = base.I64_extend_i32_u(t)
	bm = -1
	bn = ag & (bm<<(uint(bl)%64) ^ bm) << 3
	bo = int64(8) << (uint(base.I64_extend_i32_u(t-1)) % 64)
	aQ = base.B2i32(uint64(bo+ah) <= uint64(bn))
	ai = int64(uint64(ag)>>(uint(bl)%64)) + base.I64_extend_i32_u(aQ)
	if 9007199254740992 <= uint64(ai) {
		goto R
	}
	i = aP
	D = ai
S:
	if 971 < i {
		E = math.Float64frombits(uint64(0x7ff0000000000000))
		goto f
	}
	if i < -1074 {
		E = float64(0)
		goto f
	}
	bq = D & 4503599627370496
	if i == -1074 {
		goto g
	}
	if bq != 0 {
		goto g
	}
	Q = i
	ak = D
T:
	R = Q - 1
	al = ak << 1
	br = ak & 2251799813685248
	aT = base.B2i32(br == 0)
	if Q < -1072 {
		u = R
		am = al
		S = aT
		goto h
	}
	if br == 0 {
		Q = R
		ak = al
		goto T
	}
	u = R
	am = al
	S = aT
h:
	bs = base.I64_extend_i32_u(u+1075) << 52
	if S&1 != 0 {
		goto U
	}
	bt = bs
V:
	if u == -1074 {
		goto W
	}
	bu = bs
X:
	E = base.F64_reinterpret_i64(am&4503599627370495 | bu)
f:
	*(*float64)(unsafe.Add(a, uint32(ap))) = E
	aU = base.B2i32(uint64(bn) <= uint64(bo-ah)) | aQ | base.F64_eq(E, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto p
d:
	K = 0
	a1 = 0
Y:
	bP = int64(*(*int8)(unsafe.Add(a, uint32(K+l))))
	w = bP + a1*10 - 48
	p = K + 1
	if c <= p {
		n = p
		x = w
		goto c
	}
	if uint64(w) < 1844674407370955161 {
		K = p
		a1 = w
		goto Y
	}
	n = p
	x = w
	goto c
j:
	F = 0
	if c <= F {
		goto Z
	}
	G = F
	aY = 0
aa:
	bM = int64(*(*int8)(unsafe.Add(a, uint32(G+l))))
	T = bM + aY*10 - 48
	as = G + 1
	if c <= as {
		goto ab
	}
	if uint64(T) < 1844674407370955161 {
		G = as
		aY = T
		goto aa
	}
ab:
	by = base.F64_convert_i64_u(T)
ac:
	bS = *(*float64)(unsafe.Add(a, uint32((F-l1)<<3)+uint32(_consts[205])))
	h = base.F64_div(by, bS)
	goto b
Z:
	by = float64(0)
	goto ac
k:
	if c <= 0 {
		goto ad
	}
	H = 0
	aZ = 0
ae:
	bN = int64(*(*int8)(unsafe.Add(a, uint32(H+l))))
	U = bN + aZ*10 - 48
	at = H + 1
	if c <= at {
		goto af
	}
	if uint64(U) < 1844674407370955161 {
		H = at
		aZ = U
		goto ae
	}
af:
	bz = base.F64_convert_i64_u(U)
ag:
	bT = *(*float64)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[205])))
	h = base.F64_mul(bz, bT)
	goto b
ad:
	bz = float64(0)
	goto ag
e:
	if 0 < c {
		goto d
	}
	n = I
	x = 0
	goto c
l:
	bA = float64(0)
	goto o
w:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(n+l))))
	o = l1 + c - n
	y = x + base.I64_extend_i32_u(base.B2i32(52 < bF))
	a2 = 4
	goto x
y:
	az = ay
	W = y
ah:
	aA = az - 10
	a3 = W << 10
	if uint64(W) < 17592186044416 {
		az = aA
		W = a3
		goto ah
	}
	L = aA
	z = a3
	goto z
A:
	aB = L
	a4 = z
ai:
	aC = aB - 1
	X = a4 << 1
	if 0 <= X {
		aB = aC
		a4 = X
		goto ai
	}
	q = aC
	A = X
	goto B
aj:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	r = o - aF
	if 8 <= uint32(r) {
		goto aj
	}
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[209]))))
	a6 = a5 * (A & 4294967295)
	Z = 32
	a7 = 2147483648
	if 19-c < r {
		goto ak
	}
	a8 = Y
al:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[210]))))
	aG = q + bJ
	aa = int64(uint64(a6)>>(uint(Z)%64)) + int64(uint64(A)>>(uint(Z)%64))*a5 + int64(uint64(a6&a7+a7)>>(uint(Z)%64))
	ab = a8
	goto D
ak:
	a8 = Y + 4
	goto al
E:
	a9 = 8
	goto F
G:
	P = O
	C = ac
	goto I
J:
	aJ = P
	bi = C
am:
	aK = aJ - 1
	ae = bi << 1
	if 0 <= ae {
		aJ = aK
		bi = ae
		goto am
	}
	g = aK
	af = ae
	goto K
L:
	aM = aL
	goto M
N:
	s = 53
	goto O
P:
	aO = g
	ag = af
	ah = bj
	t = 64 - s
	goto Q
R:
	aR = aP
	aj = ai
an:
	aS = aR + 1
	bp = int64(uint64(aj) >> 1)
	if 18014398509481983 < uint64(aj) {
		aR = aS
		aj = bp
		goto an
	}
	i = aS
	D = bp
	goto S
g:
	u = i
	am = D
	S = base.B2i32(bq == 0)
	goto h
U:
	bt = 0
	goto V
W:
	bu = bt
	goto X
q:
	aV = -1075
	goto r
s:
	bw = bv
	goto t
u:
	if d == 9218868437227405312 {
		e = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	if !(d < 0) {
		e = base.F64_reinterpret_i64(d + 1)
		goto a
	}
	bB = float64(0)
	if base.F64_eq(k, bB) != 0 {
		e = bB
		goto a
	}
	e = base.F64_reinterpret_i64(d - 1)
	goto a
v:
	bC = float64(0)
	if base.F64_eq(k, bC) != 0 {
		e = bC
		goto a
	}
	e = base.F64_reinterpret_i64(d - 1)
	goto a
}
func Fn23717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, c, d, l, n, o, p, q, r, g, h, s, t, u, v int32
	var w, x, y, z, A, B, i, C, D, E, F, G, H, I, J, e int32
	var f, j, K, L, N, O, P, Q, R, S int32
	_, _, _, _, _, _, _ = n, p, s, v, x, z, P
	k = m.G0
	b = k - 304
	m.G0 = b
	c = b + 184
	base.MemoryFill(m, c, int32(0), int32(112))
	d = b + 72
	base.MemoryFill(m, d, int32(0), int32(112))
	Fn26873(m, c, 8544628, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26859(m, c, 9000279, c, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26859(m, c, 8525779, c, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch r {
	case 0:
		g = 9357320
		goto c
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	s = Fn26859(m, c, h, d, l3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	if u == 2 {
		goto g
	}
h:
	x = Fn26859(m, d, 8880942, d, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26859(m, d, 8615652, d, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	i = Fn26861(m, d, l2, b+300, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D <= 0 {
		goto i
	}
	Fn26696(m, b+8)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
j:
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < I {
		goto k
	}
	e = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	f = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(f)
	if f&2 != 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = L
	if f < 0 {
		goto m
	}
n:
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(O)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
b:
	P = Fn26714(m, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn26834(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn26834(m, c)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	m.G0 = b + 304
	return
c:
	h = g
	goto d
e:
	g = l1 + 5
	goto c
f:
	h = l1 + 5
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	v = Fn26859(m, c, 8454427, d, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i
	E = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn26706(m, b+8, 1, b+296, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto j
k:
	J = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
	goto b
l:
	if l0 == e {
		goto b
	}
	j = f >> 5 << 1
	if j == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+6, b+14, j)
	goto b
m:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	goto n
}
func Fn23781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, h, t, u, i, v, b, w, e, j, x, c, y, z, k, A int32
	var f, l, B, n, o, g, p, d, q, C, r, D int32
	var E int64
	_ = t
	s = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23912744
	h = 4
	t = Fn26707(m, l0+h, l1+h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(s)
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = E
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = v
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if b&17 != 0 {
		e = i
		goto a
	}
	if b&2 != 0 {
		e = l0 + 10
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = w
a:
	j = 65279
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b < 0 {
		goto d
	}
	c = b >> 5
e:
	if c == 0 {
		f = j
		goto b
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if y != 0 {
		goto f
	}
	if c == 1 {
		f = j
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b&2 != 0 {
		goto g
	}
	k = z
h:
	A = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	f = A - 256
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	return l0
c:
	return 0
f:
	if c != 1 {
		goto i
	}
	g = 65535
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = g - 256
	p = g - 253
	d = p
	q = p
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = d
	if c <= q {
		goto l
	}
	if uint32(c) <= uint32(d) {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b&2 != 0 {
		goto n
	}
	r = C
o:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1+r))))
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = D - 256
	return l0
d:
	c = x
	goto e
g:
	k = l0 + 10
	goto h
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	d = l
	q = 3
	goto k
i:
	l = 2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b&l != 0 {
		goto q
	}
	n = B
r:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n)+2)))
	if o == 0 {
		goto p
	}
	g = o
	goto j
q:
	n = l0 + 10
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	return l0
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 65279
	return l0
n:
	r = l0 + 10
	goto o
}
func Fn24186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, e, p, q, r, s, f, t, u, v, w, g, x, y int32
	var z, A, B, C, c, D, h, i, E, F, G, H, I, J, K, L int32
	var j, N, O, P, Q, R, S, d, T, k, l, U, V, W, X int32
	var Y, Z int64
	var aa float64
	_, _, _, _, _, _, _, _ = y, A, E, G, O, Q, U, W
	n = m.G0
	b = n - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < o {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
		goto b
	}
	if l1 <= 9007199254740991 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+32))
	Z = m.T0[J].(func(*base.Module, int32, int64) int64)(m, l0, l1)
	a = m.M
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 24309316
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Fn23243(m, b, Z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn23268(m, L, j, b+96, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn23248(m, j)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = 0
	T = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
	if k < d {
		goto e
	}
	l = k >> 5
f:
	U = Fn26751(m, l2, S+l3, d, b+96, d, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn26714(m, b+96)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
b:
	m.G0 = b + 160
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Y = m.T0[q].(func(*base.Module, int32, int64) int64)(m, l0, l1)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn24170(m, e, Y, l2, r+l3, l4, l5)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
d:
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+100)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 24309316
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+36))
	aa = m.T0[v].(func(*base.Module, int32, float64) float64)(m, l0, base.F64_convert_i64_s(l1))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = Fn23242(m, b, aa)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn23268(m, f, g, b+96, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn23248(m, g)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = int32(*(*int16)(unsafe.Add(a, uint32(b)+100)))
	if h < c {
		goto g
	}
	i = h >> 5
h:
	E = Fn26751(m, l2, C+l3, c, b+96, c, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26714(m, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
g:
	i = D
	goto h
e:
	l = T
	goto f
}
func Fn24269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, j, b, k, l, n, o, p, q, d, e, r, s, f, t, u int32
	var v, w, x, g, D, y, h, z, A, B, i, E, F, G, H, I int32
	var J, K, L, N, O, C int64
	c = 0
	if l2 < 2 {
		goto a
	}
	j = l2 & 3
	if 4 <= uint32(l2) {
		goto c
	}
	r = c
	s = c
d:
	f = l1 + s<<3
	t = r
	u = j
e:
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	if O&281470698455103 == 0 {
		goto f
	}
	v = 2
g:
	w = v + t
	x = u - 1
	if x != 0 {
		f = f + 8
		t = w
		u = x
		goto e
	}
	g = w
h:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = 8
	C = *(*int64)(unsafe.Add(a, uint32(l1+l2<<3-y)))
	h = base.I32_wrap_i64(C)
	z = int32(uint32(h) >> (uint(y) % 32))
	A = base.I32_wrap_i64(int64(uint64(C) >> 32))
	B = z&65280 | A<<16 | h&63
	if B == 0 {
		goto i
	}
	i = B | 192
j:
	E = Fn26443(m, D, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	if g <= E {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn26450(m, G, i, g, H)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	return
c:
	b = l1
	k = c
	l = c
k:
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	if J&281470698455103 == 0 {
		goto l
	}
	n = 2
m:
	K = *(*int64)(unsafe.Add(a, uint32(b+8)))
	if K&281470698455103 == 0 {
		goto n
	}
	o = 2
o:
	L = *(*int64)(unsafe.Add(a, uint32(b+16)))
	if L&281470698455103 == 0 {
		goto p
	}
	p = 2
q:
	N = *(*int64)(unsafe.Add(a, uint32(b+24)))
	if N&281470698455103 == 0 {
		goto r
	}
	q = 2
s:
	d = n + k + o + p + q
	e = l + 4
	if l2&2147483644 != e {
		b = b + 32
		k = d
		l = e
		goto k
	}
	if j == 0 {
		g = d
		goto h
	}
	r = d
	s = e
	goto d
l:
	n = 1
	goto m
n:
	o = 1
	goto o
p:
	p = 1
	goto q
r:
	q = 1
	goto s
f:
	v = 1
	goto g
i:
	i = z&255 | (int32(uint32(h)>>16)&65280 | A&-65536)
	goto j
b:
	return
}
func Fn24405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, ao, q, r, g, s, S, t, T, ap, U, aq, b, u, ar, v int32
	var V, w, x, as, y, z, A, h, at, au, av, aw, ax, i, j, d int32
	var e, k, ay, B, W, az, X, aA, Y, l, Z, aa, ab, ac, ad, f int32
	var aB, C, D, E, ae, af, aC, ag, aD, ah, n, ai, aj, aE, aF, F int32
	var aG, G, H, o, I, ak, J, al, aH, am, aI, c, K, aJ, L, an int32
	var N, O, aK, P, Q, R int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(p)+4)))
	if q < 0 {
		goto h
	}
	r = q >> 5
i:
	if r <= l1 {
		A = l1
		goto b
	}
	g = l1
	s = p
	S = q
	t = l1 << 1
	T = r
j:
	if uint32(g) < uint32(T) {
		goto k
	}
	b = 65535
l:
	u = 0
	if b < u {
		v = u
		goto c
	}
	if uint32(b) <= 255 {
		goto m
	}
	if 27 < uint32(b-8206) {
		v = u
		goto c
	}
	v = base.B2i32(uint32(b-8232) < 4294967272)
c:
	V = v
n:
	if V == 0 {
		A = g
		goto b
	}
	w = g + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(x)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if y < 0 {
		goto o
	}
	z = y >> 5
p:
	if w < z {
		g = w
		s = x
		S = y
		t = t + 2
		T = z
		goto j
	}
	A = w
b:
	h = Fn24406(m, l0, A, l2, l3)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < au {
		goto a
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if 31 < uint32(av) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8756770
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aw == 0 {
		goto a
	}
	ax = m.G0
	i = ax - 16
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto r
	}
s:
	m.G0 = i + 16
a:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = int32(*(*int16)(unsafe.Add(a, uint32(F)+4)))
	if G < 0 {
		goto t
	}
	H = G >> 5
u:
	if H <= h {
		R = h
		goto d
	}
	o = h
	I = F
	ak = G
	J = h << 1
	al = H
v:
	if uint32(o) < uint32(al) {
		goto w
	}
	c = 65535
x:
	K = 0
	if c < K {
		L = K
		goto e
	}
	if uint32(c) <= 255 {
		goto y
	}
	if 27 < uint32(c-8206) {
		L = K
		goto e
	}
	L = base.B2i32(uint32(c-8232) < 4294967272)
e:
	an = L
z:
	if an == 0 {
		R = o
		goto d
	}
	N = o + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = int32(*(*int16)(unsafe.Add(a, uint32(O)+4)))
	if P < 0 {
		goto A
	}
	Q = P >> 5
B:
	if N < Q {
		o = N
		I = O
		ak = P
		J = J + 2
		al = Q
		goto v
	}
	R = N
d:
	return R
h:
	r = ao
	goto i
k:
	ap = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if S&2 != 0 {
		goto C
	}
	U = ap
D:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(U+t))))
	b = aq
	goto l
C:
	U = s + 6
	goto D
m:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))))
	V = int32(uint32(ar)>>2) & 1
	goto n
o:
	z = as
	goto p
q:
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 16 {
		l = 0
		goto f
	}
	k = d - 15
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if B < 0 {
		goto E
	}
	W = B >> 5
F:
	if uint32(W) <= uint32(k) {
		l = k
		goto f
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B&2 != 0 {
		goto G
	}
	X = az
H:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1+X))))
	if aA&64512 == 56320 {
		goto I
	}
	Y = k
J:
	l = Y
f:
	Z = d - l
	aa = 8
	ab = j + aa
	Fn26735(m, e, l, Z, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(ac+Z<<1+aa))) = uint16(ad)
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	C = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if C < ad {
		goto K
	}
	D = C >> 5
L:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ae = D - E
	if ae < 16 {
		n = ae
		goto g
	}
	af = E + 14
	if uint32(D) <= uint32(af) {
		n = 15
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if C&2 != 0 {
		goto M
	}
	ag = aC
N:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1+ag))))
	if aD&64512 == 55296 {
		goto O
	}
	ah = 15
P:
	n = ah
g:
	ai = 40
	aj = ac + ai
	Fn26735(m, f, E, n, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aj
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = 0
	*(*uint16)(unsafe.Add(a, uint32(aE+n<<1+ai))) = uint16(aF)
	goto s
E:
	W = ay
	goto F
G:
	X = e + 6
	goto H
I:
	Y = d - 14
	goto J
K:
	D = aB
	goto L
M:
	ag = f + 6
	goto N
O:
	ah = 14
	goto P
t:
	H = aG
	goto u
w:
	aH = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if ak&2 != 0 {
		goto Q
	}
	am = aH
R:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(am+J))))
	c = aI
	goto x
Q:
	am = I + 6
	goto R
y:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[211]))))
	an = int32(uint32(aJ)>>2) & 1
	goto z
A:
	Q = aK
	goto B
}
func Fn24831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, u, v, w, l, x, n, o, c, h, y, i, z, A, B, j int32
	var f, C, D, E, p, F, q, G, k, H, I, d, J, r, K, L int32
	var N, O, s, t, e, P, Q, R, b, S int32
	g = 0
	u = m.G0
	m.G0 = u - 32
	v = m.G0
	if v < g {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < w {
		e = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto g
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if x == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n <= 0 {
		e = 1
		goto c
	}
	o = n
i:
	c = g
j:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+10)))
	if y != 0 {
		goto k
	}
	f = h
l:
	if f == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if C&D == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if E == 0 {
		goto n
	}
o:
	d = Fn25472(m, 12)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if d == 0 {
		goto p
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn27072(m, K, d, l3)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < N {
		e = r
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l1 <= O {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
d:
	s = 1
	t = c + s
	if o != t {
		c = t
		goto j
	}
	e = s
c:
	b = e
b:
	S = m.G0
	m.G0 = S + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.T0[Q].(func(*base.Module, int32))(m, k)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	b = 0
	goto b
g:
	b = 1
	goto b
h:
	o = 1
	goto i
k:
	i = 0
	if c < i {
		j = i
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if z <= c {
		j = i
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+c<<2)))
	j = B
e:
	f = j
	goto l
m:
	b = 1
	goto b
n:
	p = Fn25472(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == 0 {
		goto r
	}
	k = Fn27066(m, p, 16973, 0, l3)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	goto o
a:
	return 0
r:
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q < G {
		e = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	b = 0
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	b = 0
	goto b
}
func Fn24908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, q, g, r, c, s, t, j, u, v, d, w, x, e, y int32
	var h, z, A, B, i, k, C, D, E, F, b, G, H, l, I, J int32
	var K, L, N, O, P, f, Q int32
	var n int64
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < q {
		goto c
	}
	g = Fn25393(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	j = Fn25472(m, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	d = Fn27066(m, j, 0, 16976, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < x {
		goto d
	}
	e = 0
i:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e < y {
		goto j
	}
	b = Fn25472(m, 124)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if b != 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < K {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
d:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.T0[N].(func(*base.Module, int32))(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	f = 0
b:
	Q = m.G0
	m.G0 = Q + 32
	return f
f:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn24894(m, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		f = 0
		goto b
	}
a:
	return 0
g:
	c = Fn25472(m, 124)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 32
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(c))) = 24330032
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 23941888
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = n
	f = c
	goto b
h:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < v {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	f = 0
	goto b
j:
	h = 0
	if e < h {
		i = h
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z <= e {
		i = h
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A+e<<2)))
	i = B
e:
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	C = Fn27080(m, d, k)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if C < 0 {
		goto m
	}
n:
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F <= 0 {
		e = e + 1
		goto i
	}
	goto d
m:
	Fn27071(m, d, k, l2)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto n
k:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 32
	H = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24309316
	*(*int32)(unsafe.Add(a, uint32(b))) = 24330032
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 23941888
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l < J {
		goto l
	}
	f = b
	goto b
}
func Fn25041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, r, d, f, s, l, g, n, o, t, u, v, w, x, b int32
	var y, z, p, h, e, A, B, i, C, D, E, F, G, q, H, j int32
	var I float64
	_ = F
	k = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == r {
		goto e
	}
f:
	b = Fn25472(m, 80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if b != 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(H+q<<2))) = b
	j = b
b:
	return j
e:
	if c == 8 {
		goto i
	}
	d = c << 1
j:
	if d <= 0 {
		j = k
		goto b
	}
	f = Fn25472(m, d<<2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if f == 0 {
		j = k
		goto b
	}
	if c <= 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c < l {
		goto k
	}
	g = l
l:
	if g < d {
		goto m
	}
	n = d
n:
	o = n << 2
	if o == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, f, t, o)
c:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if u != 0 {
		goto o
	}
p:
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto f
i:
	d = 32
	goto j
a:
	return 0
k:
	g = c
	goto l
m:
	n = g
	goto n
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto p
g:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24309316
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		goto q
	}
	h = 9357320
r:
	e = Fn28022(m, h)
	a = m.M
	if e == 0 {
		goto s
	}
	Fn24939(m, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = Fn25472(m, e+1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	if i == 0 {
		goto d
	}
	if e != 0 {
		goto t
	}
u:
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(D+e))) = uint8(E)
d:
	I = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = I
	F = Fn26720(m, b+16, l1+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto h
q:
	h = p
	goto r
s:
	Fn24939(m, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto d
t:
	base.MemoryCopy(m, i, h, e)
	goto u
}
func Fn25053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, v, e, w, k, l, n, b, x, y, f, o, g, z, p, A int32
	var B, c, h, C, q, i, r, s, D, E, F, G, H, d, I, t int32
	var J, u, K int32
	_ = x
	j = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j < v {
		goto e
	}
f:
	return
e:
	e = j
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(w+e<<2)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = base.B2i32(b <= 0)
	if b <= 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = y
	o = b
h:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if n != z {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A + l2*l
a:
	u = e + 1
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if u < K {
		e = u
		goto g
	}
	goto f
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if B == b {
		goto j
	}
k:
	d = Fn25472(m, 8)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if d != 0 {
		goto l
	}
m:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(J+t<<2))) = d
	goto a
i:
	p = o - 1
	if p != 0 {
		f = f + 4
		o = p
		goto h
	}
	goto c
j:
	if b == 8 {
		goto n
	}
	c = b << 1
o:
	if c <= 0 {
		goto a
	}
	h = Fn25472(m, c<<2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if h == 0 {
		goto a
	}
	if b <= 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < q {
		goto p
	}
	i = q
q:
	if i < c {
		goto r
	}
	r = c
s:
	s = r << 2
	if s == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, h, D, s)
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if E != 0 {
		goto t
	}
u:
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	goto k
n:
	c = 32
	goto o
b:
	return
p:
	i = b
	goto q
r:
	r = i
	goto s
t:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25474(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto u
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2 * l
	goto m
}
func Fn25464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, h, o, p, b, g, e, i, q, j, r, s, c, k, t, u int32
	var v, w, l, x, y, z, A, B, C, D, E, F, n, G, H, d int32
	_ = t
	f = m.G0
	h = f + -64
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < o {
		d = l0
		goto a
	}
	if -1 <= l2 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	d = l0
a:
	m.G0 = h - -64
	return d
d:
	if l2 < 0 {
		goto g
	}
	b = l2
h:
	if b <= 0 {
		d = l0
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = g + e
	if i == l1 {
		goto i
	}
	if uint32(l1) < uint32(g) {
		goto c
	}
	if uint32(i) <= uint32(l1) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b < s-e {
		goto c
	}
	c = f + -56
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(c))) = f + -47
	t = Fn25464(m, c, l1, b, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	l = Fn25464(m, l0, v, w, l3)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if y == 0 {
		d = l
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn25474(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = l
	goto a
e:
	if l1 != 0 {
		goto d
	}
	if l2 == 0 {
		goto d
	}
	goto f
g:
	p = Fn28022(m, l1)
	a = m.M
	b = p
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(q-e <= b) {
		j = b + e
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
		r = 0
		*(*uint8)(unsafe.Add(a, uint32(j+g))) = uint8(r)
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	d = l0
	goto a
c:
	B = Fn25463(m, l0, b+e+1, 0, l3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if B == 0 {
		d = l0
		goto a
	}
	if b != 0 {
		goto j
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	n = F + b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(G+n))) = uint8(H)
	d = l0
	goto a
b:
	return 0
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	base.MemoryCopy(m, D+E, l1, b)
	goto k
}
func Fn25554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var o, al, b, am, A, p, an, ao, ap, aq, q, ar, B, C, r, e int32
	var s, g, D, t, E, F, i, j, G, H, as, I, at, au, J, av int32
	var u, aw, K, ax, ay, L, N, O, P, az, aA, aB, aC, v, aD, w int32
	var k, Q, l, R, x, f, S, y, z, T, aE, U, V, W, X, Y int32
	var Z, aa, c, d, ab, aF, ac, aG, ad, aH, ae, aI, n, aJ, aK, aL int32
	var aM, af, h, ag, ah, ai, aj, ak int32
	_ = aB
	o = 0
	al = m.G0
	b = al - 48
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l8)))
	if am <= o {
		goto l
	}
	ak = o
m:
	m.G0 = b + 48
	return ak
l:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	if l4 == A {
		goto n
	}
	B = 23951843
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if C == 0 {
		goto o
	}
	r = l2 + 1
	e = B
	s = 8
	g = C
p:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if g != D {
		i = e
		j = g
		goto c
	}
	if D == 0 {
		i = e
		j = g
		goto c
	}
	if s == 0 {
		i = e
		j = g
		goto c
	}
	t = 1
	E = e + t
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if F != 0 {
		r = r + t
		e = E
		s = s - t
		g = F
		goto p
	}
	i = E
	j = 0
c:
	G = i
	H = j
q:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	I = H - as
	if I != 0 {
		goto g
	}
	at = Fn28007(m, l4, 0, 10)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if at == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 2
r:
	x = Fn28022(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x
	if x < l7 {
		goto s
	}
	f = l7
t:
	if f <= 0 {
		goto h
	}
	S = f & 7
	if S == 0 {
		goto u
	}
	y = l5
	z = l6
	T = S
v:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aE)
	U = z + 2
	V = 1
	W = y + V
	X = T - V
	if X != 0 {
		y = W
		z = U
		T = X
		goto v
	}
	Y = W
	Z = U
	aa = f & -8
w:
	if uint32(f) < 8 {
		goto h
	}
	c = Y
	d = Z
	ab = aa + 8
x:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aF)
	ac = 2
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	*(*uint16)(unsafe.Add(a, uint32(d+ac))) = uint16(aG)
	ad = 4
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c+ac))))
	*(*uint16)(unsafe.Add(a, uint32(d+ad))) = uint16(aH)
	ae = 6
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	*(*uint16)(unsafe.Add(a, uint32(d+ae))) = uint16(aI)
	n = 8
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c+ad))))
	*(*uint16)(unsafe.Add(a, uint32(d+n))) = uint16(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	*(*uint16)(unsafe.Add(a, uint32(d+10))) = uint16(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+ae))))
	*(*uint16)(unsafe.Add(a, uint32(d+12))) = uint16(aL)
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	*(*uint16)(unsafe.Add(a, uint32(d+14))) = uint16(aM)
	af = ab - n
	if n < af {
		c = c + n
		d = d + 16
		ab = af
		goto x
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l8))) = -127
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l8 == 0 {
		goto b
	}
	if h < 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < ag {
		goto b
	}
	if h < l7 {
		goto y
	}
	if l7 == h {
		goto z
	}
	ai = 15
A:
	aj = ai
B:
	*(*int32)(unsafe.Add(a, uint32(l8))) = aj
b:
	ak = h
	goto m
e:
	if 0 < w {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if Q < l7 {
		goto C
	}
	l = l7
D:
	if l <= 0 {
		goto d
	}
	if k == 0 {
		goto d
	}
	if l <= 0 {
		goto i
	}
	R = l << 1
	if R == 0 {
		goto i
	}
	base.MemoryCopy(m, l6, k, R)
i:
	goto d
f:
	aD = *(*int32)(unsafe.Add(a, uint32(l8)))
	w = aD
	k = v
	goto e
n:
	p = Fn26851(m, l0, l1, l8)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ao <= 0 {
		goto E
	}
	q = o
F:
	if p == 0 {
		v = q
		goto f
	}
	Fn26834(m, p)
	a = m.M
	ar = m.ExcPending
	if ar == 0 {
		v = q
		goto f
	}
a:
	return 0
E:
	ap = Fn26861(m, p, l2, b+44, l8)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	q = ap
	goto F
g:
	J = Fn25653(m, l0, l1, l2, l3, l4, b+44, l8)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l8)))
	if I != 0 {
		w = u
		k = J
		goto e
	}
	if u <= 0 {
		w = u
		k = J
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 0
	Fn25606(m, b+8, l4)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	K = b + 8
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(K)+4)))
	switch ax {
	case 0:
		O = 9357320
		goto j
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = B
	H = 0
	goto q
k:
	az = Fn25653(m, l0, l1, l2, l3, P, b+44, l8)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	aB = Fn25590(m, b+8)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	v = az
	goto f
j:
	P = O
	goto k
G:
	O = b + 27
	goto j
H:
	ay = *(*int32)(unsafe.Add(a, uint32(K)+28))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if L != 0 {
		goto I
	}
	N = 9357320
J:
	P = N
	goto k
I:
	N = L
	goto J
C:
	l = Q
	goto D
s:
	f = x
	goto t
u:
	Y = l5
	Z = l6
	aa = f
	goto w
y:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(l6+h<<1))) = uint16(ah)
	if ag == -124 {
		aj = ah
		goto B
	}
	goto b
z:
	ai = -124
	goto A
}
func Fn25640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, z, b, A, B, C, k, D, E, F, G, H, I, l, n, o int32
	var p, c, J, K, q, f, r, L, s, d, e, t, u, v, g, N int32
	var O, h, w, P, Q, R, i, x, S, T, U, V, W int32
	var y int64
	_, _, _ = J, P, S
	j = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0 + 9
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn26494(m, b+24, l1, b+8, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < B {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = 3
	if uint32(k) < uint32(C-k) {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+24))
	E = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if base.B2i32(uint32((E&223-65)&255) < 26) == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	G = int32(*(*int8)(unsafe.Add(a, uint32(F)+1)))
	if base.B2i32(uint32((G&223-65)&255) < 26) == 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[212])))
	if H == 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = int32(*(*int8)(unsafe.Add(a, uint32(s)+1)))
	e = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if base.B2i32(uint32((e&223-65)&255) < 26) == 0 {
		goto a
	}
	if base.B2i32(uint32((d&223-65)&255) < 26) == 0 {
		goto a
	}
	if uint32((e-97)&255) < 26 {
		goto g
	}
	t = e
h:
	u = 26
	if uint32((d-97)&255) < uint32(u) {
		goto i
	}
	v = d
j:
	g = base.I32_extend8_s(t)*u + base.I32_extend8_s(v) - 1755
	if g < 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&536870908)+uint32(_consts[213])))
	if int32(uint32(N)>>(uint(g)%32))&1 == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	h = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	if uint32((h-97)&255) < 26 {
		goto k
	}
	w = h
l:
	P = Fn25467(m, l0, base.I32_extend8_s(w), l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = int32(*(*int8)(unsafe.Add(a, uint32(R)+1)))
	if uint32((i-97)&255) < 26 {
		goto m
	}
	x = i
n:
	S = Fn25467(m, l0, base.I32_extend8_s(x), l3)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
a:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if U != 0 {
		goto o
	}
c:
	m.G0 = b + 80
	return
b:
	return
e:
	*(*int32)(unsafe.Add(a, _consts[214])) = 23953300
	base.MemoryCopy(m, int32(25708348), int32(23953312), int32(88))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[215])))
	if I != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[216]))
	if l == 0 {
		goto p
	}
	o = l
q:
	p = *(*int32)(unsafe.Add(a, _consts[217]))
	if p == 32 {
		goto r
	}
	q = o
	f = p
s:
	*(*int32)(unsafe.Add(a, _consts[217])) = f + 1
	r = q + f<<2
	*(*int32)(unsafe.Add(a, uint32(r+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 17560
d:
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[212])) = uint8(L)
	goto f
p:
	n = 25711612
	*(*int32)(unsafe.Add(a, _consts[216])) = n
	o = n
	goto q
r:
	c = Fn28046(m, 260, 1)
	a = m.M
	if c == 0 {
		goto d
	}
	J = 25711600
	K = *(*int32)(unsafe.Add(a, _consts[216]))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, _consts[216])) = c
	q = c
	f = 0
	goto s
g:
	t = e - 32
	goto h
i:
	v = d - 32
	goto j
k:
	w = h - 32
	goto l
m:
	x = i - 32
	goto n
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25474(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn26386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, t, u, v, w, c, i, x, j, k, d, l, n, y, e int32
	var o, p, z, q, A, r, B, b, f, C, D, E, F, s int32
	if uint32(l1) < 128 {
		b = l1
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if g != 0 {
		goto b
	}
	h = 65535
c:
	if uint32(l1) <= uint32(h) {
		goto d
	}
	if uint32(l1) <= 1114111 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = B - 1
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	switch C {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
		s = -1
	}
i:
	return s
b:
	h = 4095
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t+int32(uint32(l1)>>5)&134217726))))
	b = u + l1&63
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v <= l1 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto k
	}
	i = 2040
l:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>13)&524286+i))))
	j = int32(*(*int16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>8)&62+x<<1))))
	k = j & 65535
	d = int32(uint32(l1) >> 4)
	l = d & 31
	if 0 <= j {
		goto m
	}
	e = 1
	o = 2
	p = c + k&32767<<(uint(e)%32) + d&24<<(uint(e)%32) + int32(uint32(l)>>(uint(o)%32))&6
	z = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	q = d & 7 << (uint(e) % 32)
	A = int32(*(*uint16)(unsafe.Add(a, uint32(p+q)+2)))
	r = z<<(uint(q+o)%32)&196608 | A
n:
	b = r + l1&15
	goto a
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = w - 2
	goto a
k:
	i = 128
	goto l
m:
	n = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+l<<(uint(n)%32)+k<<(uint(n)%32)))))
	r = y
	goto n
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+f))))
	s = F
	goto i
g:
	E = *(*int32)(unsafe.Add(a, uint32(f+b<<2)))
	return E
f:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(f+b<<1))))
	return D
}
func Fn26477(m *base.Module, l0 int32) int32 {
	b := m.M
	var l, g, h, e, d, i, c, f, n, z, o, p, A, q, k, B int32
	var r, s, t, u, v, w, j, C, x, y, a int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if l != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if h <= g {
		a = -1
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = int32(*(*int8)(unsafe.Add(b, uint32(e+g))))
	i = d & 255
	if 0 <= d {
		goto c
	}
	c = 65533
	f = g + 1
	if f == h {
		a = c
		goto a
	}
	if 4294967264 <= uint32(d) {
		goto d
	}
	if uint32(d) < 4294967234 {
		a = c
		goto a
	}
	w = f
	j = i & 31
e:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(w+e))))
	x = (C ^ -128) & 255
	if 63 < uint32(x) {
		a = c
		goto a
	}
	if uint32(j) < 1024 {
		goto f
	}
	y = int32(uint32(j)>>4) + 55232
g:
	a = y
a:
	return a
b:
	return l&1023 | 56320
c:
	return i
d:
	if uint32(d) <= 4294967279 {
		goto h
	}
	if 4294967284 < uint32(d) {
		a = c
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(f+e))))
	A = int32(*(*int8)(unsafe.Add(b, uint32(int32(uint32(p)>>4))+uint32(_consts[219]))))
	q = i - 240
	if int32(uint32(A)>>(uint(q)%32))&1 == 0 {
		a = c
		goto a
	}
	k = g + 2
	if k == h {
		a = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(k+e))))
	r = B ^ -128
	if 63 < uint32(r&255) {
		a = c
		goto a
	}
	s = r
	t = p&63 | q<<6
	u = k
i:
	v = u + 1
	if v == h {
		a = c
		goto a
	}
	w = v
	j = s&255 | t<<6
	goto e
h:
	n = i & 15
	z = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[218]))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(f+e))))
	if int32(uint32(z)>>(uint(int32(uint32(o)>>5))%32))&1 == 0 {
		a = c
		goto a
	}
	s = o & 63
	t = n
	u = f
	goto i
f:
	y = j<<6 | x
	goto g
}
func Fn27337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, b, c, f, d, e, o, y, p, z, q, A, r, B, s int32
	var C, D, t, E, u, F, i, j, k, v, w, x, g, h int32
	l = 0
	if l2 <= l {
		goto c
	}
	b = l0
	c = l1
	f = l2
	d = l
d:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e == 0 {
		g = c
		h = d
		goto a
	}
	if uint32((e+127)&255) <= 12 {
		goto e
	}
	p = e & 254
	if p == 154 {
		goto f
	}
	if uint32((e+112)&255) <= 9 {
		goto g
	}
	if p == 156 {
		goto h
	}
	i = e
	j = -1
	k = b + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	v = d + 1
	w = c + 4
	x = f + j
	if 0 < x {
		b = k
		c = w
		f = x
		d = v
		goto d
	}
	g = w
	h = v
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	return h
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	return n
e:
	if f == 1 {
		g = c
		h = d
		goto a
	}
	o = e << 16
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	i = o | y
	j = -2
	k = b + 2
	goto b
f:
	if uint32(f) < 3 {
		g = c
		h = d
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	q = z << 16
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	i = q | A
	j = -3
	k = b + 3
	goto b
g:
	if uint32(f) < 3 {
		g = c
		h = d
		goto a
	}
	r = e << 16
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = B<<8 | r
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	i = s | C
	j = -3
	k = b + 3
	goto b
h:
	if uint32(f) < 4 {
		g = c
		h = d
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	t = D << 16
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	u = E<<8 | t
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	i = u | F
	j = -4
	k = b + 4
	goto b
}
func Fn27411(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, b, n, e, f, o, g, h, p, i, j, k, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = 22
	b = 1020
	n = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(d)%32))&b)+uint32(_consts[220])))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 14
	o = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(f)%32))&b)+uint32(_consts[221])))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = 6
	p = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(h)%32))&b)+uint32(_consts[222])))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 255
	k = 2
	q = *(*int32)(unsafe.Add(a, uint32(i&j<<(uint(k)%32))+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l ^ (n ^ (o ^ (p ^ q)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[220])))
	t = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(f)%32))&b)+uint32(_consts[221])))
	u = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(h)%32))&b)+uint32(_consts[222])))
	v = *(*int32)(unsafe.Add(a, uint32(g&j<<(uint(k)%32))+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r ^ (s ^ (t ^ (u ^ v)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[220])))
	y = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(f)%32))&b)+uint32(_consts[221])))
	z = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(h)%32))&b)+uint32(_consts[222])))
	A = *(*int32)(unsafe.Add(a, uint32(e&j<<(uint(k)%32))+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w ^ (x ^ (y ^ (z ^ A)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	C = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(d)%32))&b)+uint32(_consts[220])))
	D = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(f)%32))&b)+uint32(_consts[221])))
	E = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(h)%32))&b)+uint32(_consts[222])))
	F = *(*int32)(unsafe.Add(a, uint32(c&j<<(uint(k)%32))+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B ^ (C ^ (D ^ (E ^ F)))
	return
}
func Fn27773(m *base.Module, l0 int32, l1 int64, l2 int32) {
	a := m.M
	var G, b, h, k, H, d, I, l, n int32
	var o, e, p, q, i, r, s, t, f, u, v, w, x, y, z, J int64
	var K, A, g, c, B, j, C, D, E, F, L, N int64
	G = m.G0
	b = G - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	if l1|int64(-9223372036854775807-1) == 0 {
		goto a
	}
	if uint64(l1) < 2 {
		goto b
	}
	h = 16
	k = b + h
	H = m.G0
	d = H - h
	m.G0 = d
	I = m.G0
	l = I - h
	m.G0 = l
	o = 3087900671
	e = 3671234140
c:
	if 4294967295 < uint64(e) {
		goto d
	}
	i = e
e:
	r = -4 - i*-1266874889709551616
	s = 4000000000
	t = base.I64_div_u_s(r, s)
	f = t
	u = r - t*s
f:
	if 4294967295 < uint64(f) {
		goto g
	}
	x = f
h:
	y = x + i<<32
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	z = 9223372036
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	n = 16
	m.G0 = l + n
	*(*int64)(unsafe.Add(a, uint32(k))) = y
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = z
	m.G0 = d + n
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if base.B2i32(J == 0)&base.B2i32(uint64(K) < uint64(l1)) != 0 {
		goto a
	}
b:
	A = 1000000000
	g = 0
	c = 32
	B = int64(uint64(l1) >> (uint(c) % 64))
	j = 4294967295
	C = l1 & j
	D = C * A
	E = int64(uint64(D)>>(uint(c)%64)) + C*g
	F = A*B + E&j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g + g*l1 + B*g + int64(uint64(E)>>(uint(c)%64)) + int64(uint64(F)>>(uint(c)%64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D&j | F<<(uint(c)%64)
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 48
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
d:
	p = e - 1
	q = o + 4000000000
	if uint64(q) < 4294967296 {
		o = q
		e = p
		goto c
	}
	i = p
	goto e
g:
	v = f - 1
	w = u + 4000000000
	if uint64(w) < 4294967296 {
		f = v
		u = w
		goto f
	}
	x = v
	goto h
}
func Fn27798(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, aT, h, k, w, x, S, T, aU, aV, y, U, V, aW, aX, W int32
	var aY, X, aZ, c, z, b, a0, a1, Y, Z, aa, a2, ab, a3, ac, ad int32
	var A, ae, af, d, a4, l, a5, ag, ah, B, ai, aj, C, ak, al, am int32
	var D, an, f, i, o, ao, ap, aq, E, ar, as, F, p, at, G, q int32
	var r, H, au, av, aw, ax, a6, e, a7, ay, az, aA, I, aB, aC, aD int32
	var J, aE, K, aF, L, aG, aH, g, j, s, aI, aJ, aK, N, aL, aM int32
	var O, t, aN, P, u, v, Q, aO, aP, aQ, aR, a8, a9, ba, bb, n int32
	var aS int32
	_ = a8
	R = 0
	aT = m.G0
	h = aT - 160
	m.G0 = h
	k = -1
	w = Fn27799(m, l0, h+156, 25711528, 25711532, 1)
	a = m.M
	if w == k {
		n = k
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[224]))
	S = h + 8
	T = 0
	if w != -2 {
		goto i
	}
j:
	aV = m.G0
	y = aV - 16
	m.G0 = y
	U = Fn27799(m, x, y+12, 25711556, 25711560, 1)
	a = m.M
	V = -1
	if U == V {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, _consts[225]))
	aX = Fn27793(m, U, aW, S, T)
	a = m.M
	W = aX
l:
	m.G0 = y + 16
	X = W
m:
	if X == -1 {
		n = k
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if aZ&61440 != 16384 {
		goto n
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+156))
	z = Fn28022(m, c)
	a = m.M
	b = *(*int32)(unsafe.Add(a, _consts[224]))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a0 != 46 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a1 != 0 {
		goto f
	}
	Y = 1
	Z = z + Y
	ac = Z
	ad = Z
	A = R
	ae = Y
	af = 0
o:
	d = Fn28044(m, ac+af+1)
	a = m.M
	if d == 0 {
		goto p
	}
	a4 = 47
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(a4)
	l = d + 1
	if (c^l)&3 != 0 {
		goto q
	}
	if c&3 == 0 {
		f = c
		i = l
		goto d
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ag)
	if ag == 0 {
		goto a
	}
	ah = d + 2
	B = c + 1
	if B&3 == 0 {
		goto r
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ai)
	if ai == 0 {
		goto a
	}
	aS = 3
	aj = d + aS
	C = c + 2
	if C&aS == 0 {
		goto s
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(ak)
	if ak == 0 {
		goto a
	}
	al = 3
	am = d + 4
	D = c + al
	if D&al == 0 {
		goto t
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(an)
	if an == 0 {
		goto a
	}
	f = c + 4
	i = d + 5
d:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = -2139062144
	if (16843008-o|o)&ao != ao {
		G = f
		q = o
		r = i
		goto g
	}
	ap = f
	aq = o
	E = i
u:
	*(*int32)(unsafe.Add(a, uint32(E))) = aq
	ar = 4
	as = E + ar
	F = ap + ar
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	at = -2139062144
	if (16843008-p|p)&at == at {
		ap = F
		aq = p
		E = as
		goto u
	}
	G = F
	q = p
	r = as
g:
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(q)
	if q&255 == 0 {
		goto a
	}
	H = G + 1
	au = r
v:
	av = 1
	aw = au + av
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(ax)
	if ax != 0 {
		H = H + av
		au = aw
		goto v
	}
a:
	if A != 0 {
		goto w
	}
x:
	if ae == 0 {
		goto y
	}
z:
	a8 = 25527212
	a9 = *(*int32)(unsafe.Add(a, _consts[226]))
	*(*int32)(unsafe.Add(a, _consts[226])) = d
	ba = int32(*(*uint8)(unsafe.Add(a, _consts[227])))
	if ba != 0 {
		goto A
	}
B:
	bb = 1
	*(*uint8)(unsafe.Add(a, _consts[227])) = uint8(bb)
	n = 0
c:
	m.G0 = h + 160
	return n
C:
	aY = Fn27793(m, w, x, S, T)
	a = m.M
	X = aY
	goto m
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aU != 47 {
		goto C
	}
	goto j
k:
	*(*int32)(unsafe.Add(a, _consts[15])) = 44
	W = V
	goto l
n:
	*(*int32)(unsafe.Add(a, _consts[15])) = 54
	n = k
	goto c
f:
	aa = z + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ab = base.B2i32(a2 != 0)
	a3 = Fn28022(m, b)
	a = m.M
	ac = aa + ab
	ad = aa
	A = ab
	ae = R
	af = a3
	goto o
p:
	*(*int32)(unsafe.Add(a, _consts[15])) = 48
	n = k
	goto c
q:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = c
	q = a5
	r = l
	goto g
r:
	f = B
	i = ah
	goto d
s:
	f = C
	i = aj
	goto d
t:
	f = D
	i = am
	goto d
w:
	a6 = 47
	*(*uint8)(unsafe.Add(a, uint32(d+ad))) = uint8(a6)
	goto x
y:
	e = l + z + A
	if (b^e)&3 != 0 {
		goto D
	}
	if b&3 == 0 {
		g = b
		j = e
		goto e
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ay)
	if ay == 0 {
		goto b
	}
	az = 1
	aA = e + az
	I = b + az
	if I&3 == 0 {
		goto E
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(aB)
	if aB == 0 {
		goto b
	}
	aC = 2
	aD = e + aC
	J = b + aC
	if J&3 == 0 {
		goto F
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(aE)
	if aE == 0 {
		goto b
	}
	K = 3
	aF = e + K
	L = b + K
	if L&K == 0 {
		goto G
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aG)
	if aG == 0 {
		goto b
	}
	aH = 4
	g = b + aH
	j = e + aH
e:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = -2139062144
	if (16843008-s|s)&aI != aI {
		P = g
		u = s
		v = j
		goto h
	}
	aJ = g
	aK = s
	N = j
H:
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	aL = 4
	aM = N + aL
	O = aJ + aL
	t = *(*int32)(unsafe.Add(a, uint32(O)))
	aN = -2139062144
	if (16843008-t|t)&aN == aN {
		aJ = O
		aK = t
		N = aM
		goto H
	}
	P = O
	u = t
	v = aM
h:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(u)
	if u&255 == 0 {
		goto b
	}
	Q = P + 1
	aO = v
I:
	aP = 1
	aQ = aO + aP
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(aR)
	if aR != 0 {
		Q = Q + aP
		aO = aQ
		goto I
	}
b:
	goto z
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	P = b
	u = a7
	v = e
	goto h
E:
	g = I
	j = aA
	goto e
F:
	g = J
	j = aD
	goto e
G:
	g = L
	j = aF
	goto e
A:
	Fn28045(m, a9)
	a = m.M
	goto B
}
func Fn27990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, d, f, g int32
	e = m.G0
	a = e - 144
	m.G0 = a
	if l1 != 0 {
		c = l0
	} else {
		c = a + 142
	}
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = c
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1 - base.B2i32(l1 != d)
	base.MemoryFill(m, a, d, int32(128))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(d)
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 18459
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	f = Fn28034(m, a, l2, l3)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	m.G0 = a + 144
	return f
}
func Fn28014(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var n, o, A, d, p, e, q, r, f, s, c, h, t, i, u, v int32
	var w, j, k, x, l, y, g, z, a int32
	n = l1 & 255
	if n != 0 {
		goto d
	}
	A = Fn28022(m, l0)
	b = m.M
	return A + l0
a:
	return a
b:
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	t = -2139062144
	if (16843008-h|h)&t != t {
		l = c
		goto c
	}
	i = c
	u = h
e:
	v = u ^ n*16843009
	w = -2139062144
	if (16843008-v|v)&w != w {
		l = i
		goto c
	}
	j = i + 4
	k = *(*int32)(unsafe.Add(b, uint32(j)))
	x = -2139062144
	if (16843008-k|k)&x == x {
		i = j
		u = k
		goto e
	}
	l = j
c:
	y = l - 1
f:
	g = y + 1
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if z == 0 {
		a = g
		goto a
	}
	if z != l1&255 {
		y = g
		goto f
	}
	a = g
	goto a
g:
	d = l0 + 1
	if d&3 == 0 {
		goto h
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if p == 0 {
		a = d
		goto a
	}
	if p == l1&255 {
		a = d
		goto a
	}
	e = l0 + 2
	if e&3 == 0 {
		goto i
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if q == 0 {
		a = e
		goto a
	}
	if q == l1&255 {
		a = e
		goto a
	}
	r = 3
	f = l0 + r
	if f&r == 0 {
		goto j
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if s == 0 {
		a = f
		goto a
	}
	if s == l1&255 {
		a = f
		goto a
	}
	c = l0 + 4
	goto b
d:
	if l0&3 == 0 {
		c = l0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if o == 0 {
		goto k
	}
	if o != l1&255 {
		goto g
	}
	return l0
k:
	return l0
h:
	c = d
	goto b
i:
	c = e
	goto b
j:
	c = f
	goto b
}
