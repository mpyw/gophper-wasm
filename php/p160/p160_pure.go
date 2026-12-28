//go:build !arm64 && !amd64

package p160

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p159"
	"math"
	"unsafe"
)

func Fn140(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9542(m, t, y)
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
	Fn9525(m, r, q, n, o, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
f:
	return
a:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = Fn9569(m, l1, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 0
	ac = Fn138(m, ab-8, e, f, N, d, N)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto f
	}
	Fn11796(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
g:
	Fn9524(m, 0, 2)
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
func Fn141(m *base.Module, l0 int32, l1 int32) {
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
	z = Fn9542(m, t, y)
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
	Fn9525(m, r, q, n, o, p)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
f:
	return
a:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = Fn9569(m, l1, Y)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = 0
	ac = Fn138(m, ab-8, e, f, N, d, N)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto b
	}
	if ac != 0 {
		goto f
	}
	Fn11796(m, l1)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto f
g:
	Fn9524(m, 0, 2)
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
func Fn294(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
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
	l = Fn9493(m, s, e+s)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	if e != 0 {
		goto g
	}
h:
	B = Fn27938(m, l)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	Fn9438(m, l)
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
func Fn403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, r, e, j, s, t, u, v, w, d, x, y, k, z, A, l int32
	var b, f, B, C, D, i, E, F, h, G, n, o, p, q, H, I int32
	var J, c int32
	g = 0
	r = m.G0
	e = r - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	j = Fn12704(m, 181, e+8, l2, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if j == 0 {
		c = g
		goto a
	}
	t = Fn12705(m, j, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = Fn12719(m, j)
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
	Fn9438(m, d)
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
	i = Fn9490(m, b, 1, f, 24)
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
	h = Fn9485(m, f&-8+24)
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
func Fn525(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = Fn442(m, l1+16, i, e, l, l, j, j, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		k = d
		goto c
	}
	y = Fn14281(m, e, 8622652)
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
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	b = Fn14131(m, 23565308)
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
	K = Fn16139(m, 10232, 9019647, f, c+12, q, q)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if K != 0 {
		goto l
	}
	Fn17021(m, r)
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
	P = Fn14230(m, f)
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
	A = Fn14289(m, l1+16, i)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		f = A
		goto h
	}
a:
	return 0
i:
	Fn441(m)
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
	Fn15841(m, G, 8978399, 146)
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
	p = Fn15852(m, n, 8978399, 149)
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
	Fn14126(m, b, 23565308)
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
	Fn441(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn917(m *base.Module, l0 int32, l1 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn9525(m, f, e, 0, h, g)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
d:
	j = Fn9236(m, F, v)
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
	Fn9533(m, 2, 9211118, 0)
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
	Fn9524(m, l, 2)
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
	H = Fn9548(m, d, b+12, u)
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
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if A == B {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if C == D {
		goto f
	}
	Fn9532(m, 1, 8868169, 0)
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
func Fn939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, s, t, u, i, v, j, w, k, x, d, l, y, z, A int32
	var B, n, o, C, p, e, D, E, f, g, F, q, G, r, h int32
	c = m.G0
	b = c + -64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c + -12
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c + -4
	t = Fn9560(m, s, 8710550, c+-32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 4 <= uint32(i) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if uint32(j-2147483647) <= 2147483649 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if k == 2147483647 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(i<<5)+uint32(_consts[9])))
	l = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, k, j, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if l == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = 1
	o = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, A, B+n, n)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if o != 0 {
		h = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if p == -1 {
		goto h
	}
	f = 1
	g = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, p+f, f, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g != 0 {
		goto i
	}
	q = 2380953
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 3 {
		goto k
	}
	r = g
l:
	h = r
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = h - l
b:
	m.G0 = b - -64
	return
a:
	return
d:
	Fn9533(m, 1, 9121155, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483646
	Fn9533(m, 2, 8957879, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2147483646
	Fn9533(m, 3, 8956181, c+-48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
g:
	Fn11873(m, 8793013, 0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto b
h:
	e = 1
	D = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, e, e, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = D
	goto c
i:
	q = g
	goto j
k:
	r = q
	goto l
}
func Fn1000(m *base.Module, l0 int32, l1 int32) {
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
	n = Fn9542(m, g, 1)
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
	Fn9525(m, p, q, 0, r, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	m.G0 = d + 16
	return
b:
	s = Fn21469(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if s == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = Fn9569(m, l1, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = e - 504
	Fn993(m, c)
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
	Fn1001(m, c)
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
	N = Fn21860(m, L, 181, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = Fn1002(m, c, 10002, b+16, P)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if Q != -1 {
		goto c
	}
	Fn11796(m, l1)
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
	Fn9524(m, 0, i)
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
	Fn8924(m, t, 2, 8834616, t)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto c
}
func Fn1040(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, x, P, d, Q, e, b, R, S, f, T, y, U, n, o, z int32
	var A, B, g, C, h, D, V, p, W, X, Y, i, c, Z, q, j int32
	var aa, E, ab, r, s, F, G, H, k, I, l, J, ac, t, u, ad int32
	var ae, v, af, ag, ah, w, ai, K, L, N, aj int32
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if O != 2 {
		goto f
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if R == 8 {
		goto g
	}
	p = b
h:
	if p == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Fn9525(m, 3, 1, X+16, 0, e)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	return
f:
	x = 2
	Fn9524(m, x, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	Q = m.ExcPending
	if Q == 0 {
		return
	}
a:
	return
b:
	i = l0 - -64
	c = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if Z == 8 {
		goto j
	}
	w = c
k:
	if w == 0 {
		goto l
	}
	ai = *(*int32)(unsafe.Add(a, uint32(w)+4))
	K = 0
	L = ai + 16
	N = 3
m:
	Fn9525(m, N, 2, L, K, i)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	return
g:
	if b == 0 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	f = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if f == b {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if T&1 != 0 {
		goto n
	}
	B = f
o:
	g = *(*int32)(unsafe.Add(a, uint32(B)+8))
	C = base.B2i32(g == b)
	if g == b {
		h = C
		goto c
	}
	if g != 0 {
		B = g
		goto o
	}
	h = C
c:
	D = h
p:
	if D != 0 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	p = V
	goto h
n:
	y = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if y == 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+288))
	n = U
	o = y - 1
r:
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	A = base.B2i32(z == b)
	if z == b {
		h = A
		goto c
	}
	if o != 0 {
		n = n + 4
		o = o - 1
		goto r
	}
	h = A
	goto c
q:
	D = 0
	goto p
i:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
j:
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
		t = q
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if j == c {
		t = q
		goto e
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aa&1 != 0 {
		goto s
	}
	H = j
t:
	k = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = base.B2i32(k == c)
	if k == c {
		l = I
		goto d
	}
	if k != 0 {
		H = k
		goto t
	}
	l = I
d:
	J = l
u:
	if J == 0 {
		goto v
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	t = ac
e:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(u-56)))
	ae = *(*int32)(unsafe.Add(a, uint32(t-504)))
	v = Fn21643(m, ad, ae)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = v
	if v == 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	return
v:
	ah = *(*int32)(unsafe.Add(a, _consts[10]))
	w = ah
	goto k
s:
	E = *(*int32)(unsafe.Add(a, uint32(j)+272))
	if E == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+288))
	r = ab
	s = E - 1
z:
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	G = base.B2i32(F == c)
	if F == c {
		l = G
		goto d
	}
	if s != 0 {
		r = r + 4
		s = s - 1
		goto z
	}
	l = G
	goto d
y:
	J = 0
	goto u
w:
	Fn11515(m, u-52, i, 690)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto x
l:
	K = 18
	L = 0
	N = 9
	goto m
}
func Fn1317(m *base.Module, l0 int32, l1 int32) int32 {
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
	S = 8411934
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
	C = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aB = Fn12625(m, aA, C)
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
	ad = 8708661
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
	H = *(*int32)(unsafe.Add(a, _consts[13]))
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
	aG = Fn12625(m, aF, H)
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
	ak = 8411934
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
	an = 8481060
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
	aR = Fn1147(m, f, l0, c)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = Fn12447(m, P, f)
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
	Fn1201(m, 11, 1)
	a = m.M
	au = m.ExcPending
	if au == 0 {
		goto f
	}
a:
	return 0
g:
	Fn1200(m, 3, 8766672, 1)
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
	V = 8481060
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
	aK = Fn1147(m, f, l0, c)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	O = Fn12450(m, d, f)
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
	Fn396(m, O)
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
	Fn1200(m, 3, 8468528, 1)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1400(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn9525(m, 3, 1, O+16, 0, e)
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
	Fn1490(m, i, z, A)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Fn1506(m, z, l1, v)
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
	L = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn9525(m, 9, 1, 0, 18, e)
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
	Fn11869(m, 0, 9034556, c)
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
	Fn11869(m, 0, 9034556, c+16)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto b
l:
	Fn1201(m, 3, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, E, o, F, d, G, e, p, j, b, f, H, q, I, k int32
	var l, r, s, t, g, u, h, v, J, i, w, K, L, N, O, x int32
	var y, P, Q, R, z, A, S, T, U, V, W, n, B, C int32
	D = m.G0
	c = D - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 1 {
		goto e
	}
	e = l0 + 48
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == 8 {
		goto f
	}
	x = p
g:
	if x&255 != 1 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
a:
	m.G0 = c + 32
	return
e:
	o = 1
	Fn9524(m, o, o)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		goto a
	}
b:
	return
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = *(*int32)(unsafe.Add(a, uint32(z-16)))
	if A == 0 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	n = W
k:
	if n == V {
		C = 3
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if B != 0 {
		n = B
		goto k
	}
	C = 2
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	if b == 0 {
		i = j
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if f == b {
		i = j
		goto d
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if H&1 != 0 {
		goto m
	}
	t = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto c
	}
	if g != 0 {
		t = g
		goto n
	}
	h = u
c:
	v = h
o:
	if v == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	i = J
d:
	w = *(*int32)(unsafe.Add(a, uint32(i-16)))
	if w != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	Fn11869(m, 0, 9034556, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto a
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	x = O
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(f)+272))
	if q == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+288))
	k = I
	l = q - 1
r:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		h = s
		goto c
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto r
	}
	h = s
	goto c
q:
	v = 0
	goto o
h:
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	if y == 0 {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Fn9525(m, 4, 1, Q+16, 0, e)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto a
s:
	Fn9525(m, 9, 1, 0, 19, e)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
j:
	S = *(*int32)(unsafe.Add(a, uint32(z)+16))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = T
	Fn11869(m, 0, 9034556, c+16)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, e, c, f, A, q, h, r, i, j, B, C, s, g, D, t int32
	var u, E, k, l, b, F, v, G, w, H, I, J, K, L, N, O int32
	var P, Q, R, S, x, n, y, o, p, T, d int32
	z = m.G0
	e = z - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch C - 9 {
	case 0, 4:
		goto h
	default:
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = E
i:
	if k != 0 {
		l = k
		goto c
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
	m.G0 = e + 16
	return
c:
	b = l
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto e
	}
	v = Fn12483(m, b, 8513853, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if v != 0 {
		goto j
	}
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if S != 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x != 0 {
		b = x
		goto d
	}
e:
	n = b
l:
	y = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if y != 0 {
		b = y
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if c == o {
		goto m
	}
	if o != 0 {
		n = o
		goto l
	}
	p = 0
	Fn11869(m, p, 9223788, p)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	d = p
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if A == 1 {
		goto n
	}
o:
	h = f
p:
	r = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if r != 0 {
		l = r
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if c == i {
		goto q
	}
	if i != 0 {
		h = i
		goto p
	}
	j = 0
	Fn11869(m, j, 9223788, j)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	d = j
	goto b
n:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != 0 {
		l = q
		goto c
	}
	goto o
q:
	d = 0
	goto b
a:
	return
h:
	if c == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == 0 {
		goto f
	}
	g = s
r:
	D = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if D == 1 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if t != 0 {
		g = t
		goto r
	}
f:
	u = 0
t:
	k = u
	goto i
s:
	u = g
	goto t
j:
	w = Fn398(m, v, e+15)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K)+25)))
	N = Fn1579(m, I, w, base.B2i32(L<<8 == 256))
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	if P == 1 {
		goto u
	}
v:
	if N != 0 {
		d = b
		goto b
	}
	goto k
u:
	Q = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[Q].(func(*base.Module, int32))(m, w)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto v
m:
	d = 0
	goto b
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, c, v, w, x, k, e, y, z, d, A, f, g, B, l, n int32
	var h, C, D, E, o, F, i, G, p, q, b, H, I, J, r, j int32
	var s, t, K, L int32
	u = m.G0
	c = u - 16
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	w = Fn9560(m, v, 8640280, c)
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
	d = Fn391(m, k)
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
	Fn9532(m, 1, 8866356, 0)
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
	Fn9532(m, 1, 8813518, 0)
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
	i = Fn1566(m)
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
	Fn1506(m, d, l1, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
h:
	Fn9532(m, 1, 8866399, 0)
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
	Fn1350(m, p, b)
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
func Fn1909(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, z, p, A, d, B, e, b, C, D, f, E, q, F, k int32
	var l, r, s, t, g, u, h, v, G, n, H, I, J, o, K, L int32
	var N, O, w, P, Q, i, R, x, j, S, T int32
	y = m.G0
	c = y - 16
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if z != 2 {
		goto h
	}
	e = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[16]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto i
	}
	n = b
j:
	if n == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, I+16, 0, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
a:
	m.G0 = c + 16
	return
h:
	p = 2
	Fn9524(m, p, p)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto a
	}
b:
	return
c:
	o = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 4 {
		goto l
	}
	N = Fn9548(m, o, c+12, 2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if N != 0 {
		goto e
	}
	w = 0
	Fn9525(m, 9, 2, w, w, o)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	goto a
i:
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
		goto m
	}
	t = f
n:
	g = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(g == b)
	if g == b {
		h = u
		goto d
	}
	if g != 0 {
		t = g
		goto n
	}
	h = u
d:
	v = h
o:
	if v != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[16]))
	n = G
	goto j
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
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto q
	}
	h = s
	goto d
p:
	v = 0
	goto o
k:
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(Q-8)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if R != 0 {
		goto r
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j < 0 {
		goto f
	}
	if x <= j {
		goto f
	}
	if 255 < uint32(j) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if S != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i+j<<2)+3088)) = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	Fn9533(m, 2, 8958312, c)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, E, p, F, e, G, f, b, H, I, g, J, q, K, k, l int32
	var r, s, t, h, u, i, v, L, n, N, O, P, j, o, w, Q int32
	var x, R, S, T, c, d, y, z, U, A, V, B, W, C, X, Y int32
	var Z int32
	Fn2371(m, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != 2 {
		goto e
	}
	f = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[18]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 8 {
		goto f
	}
	n = b
g:
	if n == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Fn9525(m, 3, 1, O+16, 0, f)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		return
	}
a:
	return
e:
	p = 2
	Fn9524(m, p, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
b:
	j = l0 - -64
	o = 0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if w != 8 {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	c = 0
	d = T
c:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	z = y - 16
	Fn2371(m, z)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	A = y - 8
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto j
	}
	if c|d == 0 {
		goto k
	}
	C = Fn2559(m, d, c, z, 2)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	if C == 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn22813(m, Y, C)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
f:
	if b == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if g == b {
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if J&1 != 0 {
		goto m
	}
	t = g
n:
	h = *(*int32)(unsafe.Add(a, uint32(t)+8))
	u = base.B2i32(h == b)
	if h == b {
		i = u
		goto d
	}
	if h != 0 {
		t = h
		goto n
	}
	i = u
d:
	v = i
o:
	if v != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, _consts[18]))
	n = L
	goto g
m:
	q = *(*int32)(unsafe.Add(a, uint32(g)+272))
	if q == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+288))
	k = K
	l = q - 1
q:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	s = base.B2i32(r == b)
	if r == b {
		i = s
		goto d
	}
	if l != 0 {
		k = k + 4
		l = l - 1
		goto q
	}
	i = s
	goto d
p:
	v = 0
	goto o
h:
	Fn9525(m, 9, 1, 0, 18, f)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	return
i:
	switch w - 1 {
	case 0:
		c = 0
		d = o
		goto c
	default:
	case 5:
		goto r
	}
	x = Fn9542(m, j, 2)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if x != 0 {
		c = x
		d = o
		goto c
	}
	Fn9525(m, 9, 2, 0, 35, j)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	return
r:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	c = Q
	d = o
	goto c
j:
	B = 0
	Fn11869(m, B, 8621991, B)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
}
func Fn2770(m *base.Module, l0 int32, l1 int32) {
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
	Fn2371(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if s == 8 {
		goto c
	}
	f = 0
d:
	u = Fn9561(m, r, f, 9067766, b)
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
	Fn2371(m, g-16)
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
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	B = Fn9569(m, l1, A)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	d = j - 16
	Fn2371(m, d)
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
	*(*int32)(unsafe.Add(a, _consts[20])) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 < L {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn2764(m, P, o, c)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[20])) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if S <= 0 {
		goto b
	}
	Fn2379(m, d, 8924875)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	Fn11796(m, l1)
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
	Fn11869(m, i, 8584849, i)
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
	I = Fn25306(m, F+4, 1, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.G0 = l + 80
	n = I
	goto h
i:
	Fn2379(m, d, 8584918)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	Fn11796(m, l1)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	goto b
}
func Fn2963(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, H, b, r, j, s, d, t, I, J, c, K, L, u, v int32
	var h, w, k, x, N, y, l, O, z, e, A, P, B, n, C, D int32
	var Q, i, o, R, E, F, S, T, p, U, q, G int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if H == f {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R + 1
	E = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if E == 0 {
		goto e
	}
	F = E - 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(S+F<<2)))
	p = T
f:
	if p != 0 {
		q = p
		goto c
	}
	return 0
c:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if G != 0 {
		goto g
	}
h:
	return q
i:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U + 1
	q = o
	goto c
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		i = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = (r + 3) & -4
	t = s + d
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(I) < uint32(t) {
		goto j
	}
	n = j
	C = t
	D = s
k:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = C
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	i = Q + D
a:
	o = i
l:
	if o != 0 {
		goto i
	}
	return 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if J == -1 {
		i = f
		goto a
	}
	c = Fn3531(m, 1, 20)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	if c == 0 {
		goto m
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(h) <= uint32(d^-1) {
		goto n
	}
	w = v
o:
	if uint32(h) < uint32(d) {
		goto p
	}
	k = h
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	x = Fn3529(m, k)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto r
	}
	l = Fn3532(m, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	if l == 0 {
		i = f
		goto a
	}
	e = l
	A = z
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P + 1
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = e
	C = B + d
	D = B
	goto k
b:
	return 0
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	u = 0
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = u
	o = u
	goto l
n:
	w = h
	goto o
p:
	k = w + d
	goto q
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	e = c
	A = y
	goto s
e:
	p = 0
	goto f
g:
	base.MemoryFill(m, q, int32(0), G)
	goto h
}
func Fn3273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, t, j, e, k, u, l, n, v, o, f, g, w, p, h int32
	var q, x, r, y, b, c, s int32
	if uint32(l3) <= 127 {
		goto b
	}
	if uint32(l3) <= 2047 {
		goto c
	}
	if uint32(l3) <= 65535 {
		goto d
	}
	if 1114111 < uint32(l3) {
		goto e
	}
	o = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(f+o) {
		goto f
	}
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + g
	w = int32(uint32(l3)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(w)
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + g
	h = 63
	q = 128
	x = int32(uint32(l3)>>12)&h | q
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(x)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + g
	y = int32(uint32(l3)>>6)&h | q
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(y)
	b = l3&h | -128
	c = o
a:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(b)
	return base.I32_extend8_s(c)
b:
	b = l3
	c = 1
	goto a
c:
	i = 2
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) < uint32(d+i)) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		t = int32(uint32(l3)>>6) | 192
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(t)
		b = l3&63 | -128
		c = i
		goto a
	}
	return -2
d:
	j = 3
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if !(uint32(l2) < uint32(e+j)) {
		k = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = e + k
		u = int32(uint32(l3)>>12) | 224
		*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = l + k
		n = 63
		v = int32(uint32(l3)>>6)&n | 128
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(v)
		b = l3&n | -128
		c = j
		goto a
	}
	return -2
e:
	return -1
f:
	return -2
}
func Fn3367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, p, d, g, q, r, s, h, t, u, v, f, w int32
	var x, y, i, z, A, b, B, C, D, j, e, E int32
	var F, G, c int64
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if n != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	F = *(*int64)(unsafe.Add(a, uint32(l0)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	g = d
e:
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = 4
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch q - 45 {
	case 0:
		goto f
	default:
	case 17:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2517
	j = l1
h:
	e = j
b:
	E = m.G0
	m.G0 = E + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = o
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, r, l1, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	G = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = G
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if t&16 == 0 {
		goto i
	}
	f = h
j:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if w&1 != 0 {
		goto k
	}
	i = f
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = b
	if b == 0 {
		goto m
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = D
	e = l1 + 1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2516
	e = l1 + 1
	goto b
a:
	return 0
i:
	Fn3365(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = v
	goto j
k:
	Fn3366(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	i = y
	goto l
m:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if C != 0 {
		j = l2
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	e = l2
	goto b
}
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, p, f, q, r, s, g, t, u, c int32
	var v, w, x, h, d, y int32
	var e int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	if l1 == l2 {
		goto e
	}
	b = l1
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch k - 9 {
	case 0, 1, 3, 4, 23:
		goto g
	default:
	case 25:
		goto h
	case 30:
		goto i
	case 53:
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2587
	d = b
a:
	y = m.G0
	m.G0 = y + 32
	return d
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = l1
	goto a
k:
	d = l2
	goto a
c:
	goto k
g:
	h = b + 1
	if h != l2 {
		b = h
		goto f
	}
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2511
	l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn3114(m, l, b, 21)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+120)))
	if o&16 == 0 {
		goto l
	}
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f)+44)))
	if q&1 != 0 {
		goto n
	}
	g = f
o:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = c
	if c == 0 {
		goto p
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = x
	d = b + 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2586
	d = b + 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2585
	d = b + 1
	goto a
b:
	return 0
l:
	Fn3365(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto m
n:
	Fn3366(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = s
	goto o
p:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if w != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 1
	d = l2
	goto a
}
func Fn3496(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn3505(m, l0, l1)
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
	Fn3467(m, l0, l1, r)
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
	N = Fn3505(m, l0, l1)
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
	Fn3467(m, l0, l1, 32)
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
	w = Fn3476(m, l0, l1, l)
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
	Fn3467(m, l0, l1, n)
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
func Fn3553(m *base.Module, l0 int32) int32 {
	b := m.M
	var g, h, i, c, j, k, d, a, e, l, f int32
	if 1114110 < uint32(l0) {
		a = 21196560
		goto a
	}
	if uint32(l0) <= 210041 {
		goto c
	}
	if uint32(l0) < 917505 {
		goto b
	}
	if uint32(l0) <= 983040 {
		goto d
	}
	if uint32(l0) < 1048573 {
		goto b
	}
	d = 21196784
	if uint32(l0) < 1048577 {
		a = d
		goto a
	}
	if uint32(l0) < 1114109 {
		goto b
	}
	if l0 != 1114110 {
		a = d
		goto a
	}
b:
	a = 21196560
a:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(a)+2)))
	if e != 0 {
		goto e
	}
	f = 2
f:
	return f & 255
c:
	if uint32(l0) <= 83526 {
		goto g
	}
	if uint32(l0) < 90368 {
		goto b
	}
	if uint32(l0) <= 101874 {
		goto h
	}
	if uint32(l0) < 110576 {
		goto b
	}
	c = 2
	j = *(*int32)(unsafe.Add(b, uint32(l0<<(uint(c)%32))+uint32(_consts[23])))
	a = j<<(uint(c)%32) + 21196560
	goto a
g:
	if uint32(l0) <= 57344 {
		goto i
	}
	if uint32(l0) < 63743 {
		goto b
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[22]))))
	a = h<<2 + 21196560
	goto a
i:
	g = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[21]))))
	a = g<<2 + 21196560
	goto a
h:
	i = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[24]))))
	a = i<<2 + 21196560
	goto a
d:
	if uint32(l0) <= 917999 {
		goto j
	}
	if l0 != 983040 {
		goto b
	}
	a = 21196784
	goto a
j:
	k = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<1)+uint32(_consts[25]))))
	a = k<<2 + 21196560
	goto a
e:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(e<<2)+uint32(_consts[26]))))
	f = l
	goto f
}
func Fn3616(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = *(*int32)(unsafe.Add(a, _consts[27]))
	g = J
b:
	m.G0 = e + 16
	return g
i:
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	if b == 0 {
		goto c
	}
	if l0 != b {
		goto j
	}
k:
	A = *(*int32)(unsafe.Add(a, _consts[29]))
	g = A
	goto b
c:
	l = l0 + 16
	B = Fn27955(m, l)
	a = m.M
	c = Fn3935(m, l, B)
	a = m.M
	if c == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 5 < D {
		goto e
	}
	if c == 22054912 {
		f = 8940870
		goto d
	}
	if c == 22722512 {
		f = 8940766
		goto d
	}
	if c == 22722400 {
		f = 8937287
		goto d
	}
	if c != 22736352 {
		goto e
	}
	f = 8940674
d:
	Fn8924(m, 0, 8192, f, 0)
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
	Fn9438(m, b)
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
	*(*int32)(unsafe.Add(a, _consts[29])) = c
	*(*int32)(unsafe.Add(a, _consts[28])) = l0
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[30]))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[30]))))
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
	Fn9533(m, l1, 8683484, e)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		g = 0
		goto b
	}
f:
	return 0
m:
	Fn27978(m, b)
	a = m.M
	goto a
n:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = I + 1
	goto o
}
func Fn3639(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9542(m, e, o)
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
	Fn9525(m, x, w, 0, v, u)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
c:
	m.G0 = c + 16
	return
b:
	l = Fn3616(m, d, 3)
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
	R = *(*int32)(unsafe.Add(a, _consts[31]))
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	z = Fn3691(m, y, f+16, Q, l, l, R, S)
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
	Fn9524(m, 2, 3)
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
	I = Fn9548(m, g, c+12, q)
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
	t = Fn9542(m, h, s)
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
	Fn9533(m, 2, 8506211, 0)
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
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, u, v, w, x, y, z, o, O, P, A, B, p, q int32
	var r, C, s, f, b, g, D, Q, R, h, i, E, F, G, H, I int32
	var J, t, S, T, K, L, j, k, N, l, n int32
	c = l1 << 1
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
	s = p
	f = q
	b = c - 2
f:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(g) <= 65535 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	Fn3932(m, g, 2895, l2)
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
	t = Fn9502(m, E, F, J, 17)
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
	N = C - 1
	if N != 0 {
		r = r + 4
		C = N
		s = j
		f = k
		b = b - 2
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
	o = Fn9502(m, u, v, z, 17)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if o == 0 {
		l = d
		n = e
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = o
	A = 16
	B = o + A
	p = B + z
	q = B + (e - P) - A
	goto e
j:
	y = x
	goto k
b:
	return
g:
	D = 8
	Q = g<<(uint(D)%32) | int32(uint32(g&65280)>>(uint(D)%32))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(Q)
	j = s
	k = f + 2
	goto c
h:
	I = H
	goto i
}
func Fn3869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3932(m, -1, 2900, l2)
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
	t = Fn9502(m, E, F, J, 17)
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
	o = Fn9502(m, u, v, z, 17)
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
func Fn3942(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, c, e, s, t, u, v, w int32
	var x, y, z, g, A, B, C, h, D, E, F, i, G, H, j int32
	var d int64
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	o = *(*int32)(unsafe.Add(a, _consts[33]))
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
	i = Fn11845(m, 0, 8429339, b+48)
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
func Fn3976(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, c, b, o, p, q, j, r, s, t, f, g, u, v, w, x int32
	var y, z, A, B, k, C, D, E, l, F, G, h, H, d, e, I int32
	var n, J int32
	i = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c + -4
	if p == 8 {
		goto c
	}
	j = i
d:
	r = Fn9561(m, o, j, 9067766, c+-16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == -1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+60))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	g = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if g == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(x) <= 1 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(B)))
	if k == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	F = *(*int32)(unsafe.Add(a, uint32(l)+856))
	G = *(*int32)(unsafe.Add(a, uint32(F)+108))
	h = m.T0[G].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	d = Fn27955(m, h)
	a = m.M
	e = Fn9485(m, d&-8+24)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 94489280513
	n = e + 16
	if d != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(d+n))) = uint8(J)
b:
	m.G0 = b - -64
	return
c:
	j = l0 + 16
	goto d
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(f)+16))
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	Fn11869(m, 0, 8914978, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto b
f:
	y = *(*int32)(unsafe.Add(a, uint32(f)+16))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	Fn11869(m, 0, 8893983, c+-48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	Fn11869(m, 0, 8893983, c+-32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
h:
	base.MemoryCopy(m, n, h, d)
	goto i
}
func Fn4160(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9542(m, g, s)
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
	Fn9525(m, w, u, 0, x, v)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	m.G0 = b + 48
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[34]))
	if f == 0 {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if N == 0 {
		goto c
	}
	h = Fn27955(m, f)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[35]))
	if i == 0 {
		goto e
	}
	O = Fn27955(m, i)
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
	Fn11863(m, 2, 8775334, 0)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
h:
	q = 1
	Fn9524(m, q, q)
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
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if Q != 0 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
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
	S = *(*int32)(unsafe.Add(a, _consts[38]))
	if S == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, _consts[39]))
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
	X = Fn4182(m, b+8, 1)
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
	Fn11761(m, b+8)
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
func Fn4197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, j, k, d, l, n, g, u, o, e, v, c, w, p, x int32
	var y, h, f, z, i, q, A, r, b, B, C, D, E, F, G, H int32
	s = m.G0
	m.G0 = s - 32
	t = m.G0
	if t < 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j&4194304 != 0 {
		goto e
	}
	if j&16777216 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto f
	}
	if e&1 != 0 {
		goto g
	}
	i = l2 + e
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if A != 0 {
		goto h
	}
	r = q | 320
i:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r & -33
	b = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if B == 0 {
		goto j
	}
	Fn11879(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	H = m.G0
	m.G0 = H + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn4236(m, 0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[40]))
	Fn12098(m, F, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto l
	}
	d = 0
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto b
	}
	n = d + 4
	g = n
n:
	Fn4197(m, g, l1, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	o = g + 8
	if uint32(o) < uint32(n+l<<3) {
		g = o
		goto n
	}
	goto b
l:
	d = l2 + k
	goto m
a:
	return
f:
	b = 0
	goto c
g:
	v = *(*int32)(unsafe.Add(a, _consts[41]))
	c = v + e&-2
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+264)))
	if w != 0 {
		goto o
	}
	p = Fn4238(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if p != c {
		b = p
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = y + 17
	f = Fn4222(m, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if f == 0 {
		goto k
	}
	if h != 0 {
		goto p
	}
q:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2018634629121
	b = f
	goto c
o:
	b = c
	goto c
p:
	base.MemoryCopy(m, f, c, h)
	goto q
h:
	r = q&-321 | 64
	goto i
j:
	Fn4210(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4248(m *base.Module, l0 int32, l1 int32) {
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
	ac = *(*int32)(unsafe.Add(a, _consts[42]))
	w = ac + 24
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == k {
		goto k
	}
	y = x
l:
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	af = *(*int32)(unsafe.Add(a, _consts[43]))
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
	F = *(*int32)(unsafe.Add(a, _consts[42]))
	an = *(*int32)(unsafe.Add(a, uint32(F)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(F)+36))
	if an == ao {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, _consts[44]))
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
	q = Fn4238(m, l0)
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
	aC = *(*int32)(unsafe.Add(a, _consts[42]))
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
	aH = *(*int32)(unsafe.Add(a, _consts[43]))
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
	Fn4139(m, 3, 9261189, j)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto b
	}
a:
	m.G0 = j + 16
	return
k:
	ad = Fn11765(m, l0)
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
	ak = Fn27942(m, l+16, l0+16, B)
	a = m.M
	if ak != 0 {
		goto e
	}
	goto o
q:
	Fn4139(m, 4, 9288128, 0)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(aq)
	aV = *(*float64)(unsafe.Add(a, _consts[45]))
	ar = *(*int32)(unsafe.Add(a, uint32(G)+12))
	as = *(*int32)(unsafe.Add(a, _consts[46]))
	if base.F64_le(aV, base.F64_div(base.F64_convert_i32_u(ar), base.F64_convert_i32_s(as))) == 0 {
		goto a
	}
	Fn4237(m, 1)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto a
	}
b:
	return
j:
	aW = *(*float64)(unsafe.Add(a, _consts[45]))
	aR = *(*int32)(unsafe.Add(a, _consts[44]))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	aT = *(*int32)(unsafe.Add(a, _consts[46]))
	if base.F64_le(aW, base.F64_div(base.F64_convert_i32_u(aS), base.F64_convert_i32_s(aT))) == 0 {
		goto a
	}
	Fn4237(m, 0)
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
	d = Fn4222(m, az&-8+24)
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
	aF = Fn11765(m, c)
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
	aL = Fn27942(m, u+16, c+16, W)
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
func Fn4448(m *base.Module, l0 int32) int32 {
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
	af = Fn4442(m, l0)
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
	Fn9438(m, B)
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
	Fn11795(m, z)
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
	U = Fn4441(m, l0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	d = U
	goto b
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	Fn4423(m, Q, l0, 8975526, 348)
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
	Fn4423(m, ab, l0, 8975526, 355)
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
func Fn4605(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if C == 8 {
		goto h
	}
	k = b
i:
	if k != 0 {
		goto j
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
g:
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
e:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	x = *(*int32)(unsafe.Add(a, uint32(R-12)))
	if x == 0 {
		goto k
	}
	T = Fn11253(m)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = T
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn4606(m, x, l1, V)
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
	Fn9533(m, 2, 9089417, 0)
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
	Fn9525(m, 3, 1, N+16, 0, e)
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
	J = Fn9548(m, l, c+12, 2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if J != 0 {
		goto l
	}
	v = 0
	Fn9525(m, 9, 2, v, v, l)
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
	G = *(*int32)(unsafe.Add(a, _consts[47]))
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
	Fn11869(m, y, 8915411, y)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4624(m *base.Module, l0 int32, l1 int32) {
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
	c = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Fn9525(m, 3, 1, R+16, 0, e)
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
	Fn9524(m, o, o)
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
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	goto b
j:
	A = 0
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	V = Fn8985(m, b, U)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	B = Fn27138(m, Y, Z, b, 8192)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = B
	C = A + X
	if 0 < B {
		A = C
		goto k
	}
	D = C
	goto d
l:
	z = 0
	Fn11869(m, z, 8915453, z)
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
	y = Fn27138(m, w, N, b, 8192)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = y
	if 0 < y {
		goto j
	}
	D = 0
	goto d
p:
	P = *(*int32)(unsafe.Add(a, _consts[48]))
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
	Fn9525(m, 9, 1, 0, 18, e)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn4681(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, E, d, F, c, b, G, H, e, I, r, J, k, l, s, t int32
	var u, f, v, g, w, K, n, L, N, O, o, x, y, P, Q, R int32
	var h, S, p, T, z, U, A, B, V, C, i, j, W, X, D, Y int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(q-3) <= 4294967293 {
		goto f
	}
	c = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn9525(m, 3, 1, N+16, 0, c)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
f:
	Fn9524(m, 1, 2)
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
	W = Fn27099(m, i, j)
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
	K = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn9525(m, 9, 1, 0, 18, c)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	return
c:
	D = 0
	Fn11869(m, D, 8915501, D)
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
	y = Fn9542(m, o, 2)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if y != 0 {
		h = y
		goto t
	}
	Fn9525(m, 9, 2, 0, 5, o)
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
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, b, s, i, t, d, u, v, w, j, x, g, k, y, z, e int32
	var l, c, A, B, h, f, n, o, C, D, E, F, G, H, p, I int32
	var J, K, q int32
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s != 1 {
		goto e
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	switch v - 6 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
	o = 0
	Fn8924(m, o, 2, 8756903, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	q = -1
h:
	m.G0 = b + 16
	return q
e:
	i = 1
	Fn9524(m, i, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return 0
i:
	p = 0
	Fn8924(m, p, 2, 9286787, p)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn9438(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto c
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l3))) = H
	q = 0
	goto h
f:
	Fn5440(m, b, 1, 9022556, 7)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn5481(m, b, E, l1, l4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	j = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if j == 0 {
		goto c
	}
	Fn5440(m, b, j, 9022556, 7)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	k = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if k == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = z
	l = k
	c = 65535
j:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if A == 0 {
		f = c
		goto d
	}
	Fn5482(m, b, e, l1, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if l4 == 0 {
		f = c
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l4))))
	if c == 65535 {
		f = h
		goto d
	}
	if h != c {
		goto i
	}
	f = h
d:
	n = l - 1
	if n != 0 {
		e = e + (y<<1&8 ^ 24)
		l = n
		c = f
		goto j
	}
	goto b
	goto b
}
func Fn5622(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if r == 8 {
		goto f
	}
	h = 0
g:
	t = Fn9561(m, q, h, 9067766, c)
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
	d = Fn9459(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(f)
	z = *(*int32)(unsafe.Add(a, _consts[52]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(d)+19)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	B = Fn10029(m, j, b+16, b, f, f)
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
	Fn11795(m, F)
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
	Fn11795(m, J)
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
func Fn5623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, f, c, q, r, s, g, t, u, h, v, w, i, j, x, b int32
	var d, y, e, z, A, B, C, D, k, E, l, F, G, H, n, I int32
	var o, J, K int32
	_ = B
	p = m.G0
	f = 16
	c = p - f
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	s = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	if r == 8 {
		goto f
	}
	g = 0
g:
	t = Fn9561(m, q, g, 9067766, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == -1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if v != 8 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(w-8)))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if j != 0 {
		goto i
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
c:
	m.G0 = c + 16
	return
f:
	g = l0 + f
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
	d = Fn9459(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(e)
	z = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	A = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(d)+19)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	B = Fn10029(m, j, b+16, b, e, e)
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
	Fn11795(m, F)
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
	Fn11795(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
e:
	m.G0 = b + 32
	goto c
}
func Fn5634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, n, o, p, q, d, r, f, s, t, u, v, g, w int32
	var h, x, y, z, i, A, j, B, C, D, k, E, l, F, G int32
	_ = t
	e = m.G0
	b = e + -64
	m.G0 = b
	if l3 <= 0 {
		goto b
	}
	c = Fn9459(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 25769803776
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+22)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	q = int32(*(*uint16)(unsafe.Add(a, _consts[57])))
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 262
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	d = Fn9485(m, l1&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if l1 != 0 {
		goto e
	}
f:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	t = Fn10029(m, l2, e+-16, e+-32, 2, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if v == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	h = w - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	if z == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	j = A - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11795(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+41)))
	if D == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	l = E - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn11795(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	m.G0 = b - -64
	return
a:
	return
e:
	base.MemoryCopy(m, f, l0, l1)
	goto f
}
func Fn6174(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, s, c, h, t, u, i, v, w, x, y, z, d int32
	var j, A, e, B, k, C, D, E, g, l, f, F, G, n, H, I int32
	var J, K, L, N, o, O int32
	_, _ = D, L
	p = m.G0
	b = p - 16
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(s-16)))
	if c == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if w != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
a:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto a
	}
b:
	return
d:
	h = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 0 {
		goto f
	}
g:
	i = 0
	Fn11869(m, i, 8491073, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto a
f:
	t = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = *(*int32)(unsafe.Add(a, _consts[58]))
	if t == u {
		goto a
	}
	goto g
e:
	x = Fn11253(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = x
	z = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if z == 0 {
		goto a
	}
	d = 0
	j = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)+288))
	e = *(*int32)(unsafe.Add(a, uint32(A+d)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B&268435456 != 0 {
		goto i
	}
	k = 25549336
j:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = Fn9569(m, b, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g-8))) = 0
	*(*int32)(unsafe.Add(a, uint32(g-16))) = e
	*(*int32)(unsafe.Add(a, uint32(g-12))) = e
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if F&64 != 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = G + 1
	n = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = n
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+288))
	J = *(*int32)(unsafe.Add(a, uint32(I+d)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	L = Fn11285(m, H, K, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	o = j + 1
	O = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(o) < uint32(O) {
		d = d + 4
		j = o
		goto h
	}
	goto a
i:
	k = 25549332
	goto j
k:
	n = 6
	goto l
}
func Fn6307(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, j, k, f, l, n, o, g, p, q, r, s, t, u int32
	var v, w, x, d, y, z, A, B, C, D, h, E, e int32
	var F int64
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0
	c = Fn9460(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 5642809480346686303
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	f = Fn8012(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	n = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if n == 1 {
		goto c
	}
d:
	g = Fn8018(m, b+8, b+28, l0+l1, b+4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8013(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto e
	}
f:
	t = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if t != 0 {
		goto g
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if v == 1 {
		goto i
	}
j:
	d = Fn9460(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	*(*int32)(unsafe.Add(a, _consts[60])) = 778
	z = 25549840
	*(*int32)(unsafe.Add(a, _consts[61])) = d
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
	Fn11286(m, 25636192, c, z)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if C&64 != 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	h = D - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	Fn9438(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	e = 0
	return e - base.B2i32(g == e)&base.B2i32(l1 != e)
a:
	return 0
c:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(o)
	goto d
e:
	Fn11796(m, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	goto f
g:
	Fn11796(m, 25549840)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto h
i:
	w = Fn11253(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	goto j
}
func Fn6310(m *base.Module) {
	a := m.M
	var r, I, c, J, g, K, e, s, L, N, t, O, u, v, f, h int32
	var P, Q, R, w, b, x, y, S, T, U, z, V, A, B, W, X int32
	var k, l, Y, C, n, D, i, j, Z, E, aa, ab, F, o, G, p int32
	var d, ac, q, ad, H, ae int32
	var af int64
	_ = W
	r = 0
	I = m.G0
	c = I - 32
	m.G0 = c
	J = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if J != 10 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[61]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if K != 7 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+8))
	s = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if s&65280 != 0 {
		goto f
	}
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if t != 0 {
		goto h
	}
i:
	Fn11796(m, c+16)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto j
	}
c:
	m.G0 = c + 32
	return
f:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
	goto g
h:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	u = t
	v = r
	f = O
	h = r
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if P&4 != 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	w = R
	b = Q
	x = h
	y = f + 24
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if S == 0 {
		goto a
	}
	if b == 0 {
		goto n
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if U != 10 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[61]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if V != 7 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B == 0 {
		goto o
	}
	k = B
p:
	l = *(*int32)(unsafe.Add(a, uint32(A)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(l+(Y|k)<<2)))
	if C == -1 {
		goto q
	}
	n = C + l
	D = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if D == b {
		p = n
		goto d
	}
	i = n
	j = D
r:
	Z = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if Z != k {
		goto b
	}
	if j == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if E != aa {
		goto b
	}
	ab = Fn27942(m, j+16, b+16, E)
	a = m.M
	if ab == 0 {
		p = i
		goto d
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		goto s
	}
	o = F + l
	G = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if G != b {
		i = o
		j = G
		goto r
	}
	p = o
d:
	d = p
e:
	if d == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ac != 13 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	af = *(*int64)(unsafe.Add(a, uint32(q)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
a:
	H = u - 1
	if H != 0 {
		u = H
		v = b
		f = y
		h = x
		goto k
	}
	goto i
l:
	w = h
	b = v
	x = h + 1
	y = f + 16
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	Fn8924(m, 0, 2, 8953180, c)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		goto a
	}
j:
	return
o:
	W = Fn11765(m, b)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = X
	goto p
q:
	d = 0
	goto e
s:
	d = 0
	goto e
}
func Fn6350(m *base.Module, l0 int32) {
	a := m.M
	var b, Z, aa, ab, C, ac, D, ad, E, o, g, p, q, F, r, G int32
	var s, c, d, t, ae, af, H, I, J, h, i, ag, ah, ai, K, L int32
	var N, u, aj, O, ak, P, al, Q, v, j, am, R, w, x, y, S int32
	var z, e, f, A, an, ao, T, U, V, k, l, ap, aq, ar, W, X int32
	var n, B, as, Y, at int32
	b = 0
	*(*uint16)(unsafe.Add(a, _consts[62])) = uint16(b)
	*(*int32)(unsafe.Add(a, _consts[63])) = b
	*(*uint16)(unsafe.Add(a, _consts[64])) = uint16(b)
	*(*int64)(unsafe.Add(a, _consts[65])) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[66])) = b
	Z = 1
	*(*uint8)(unsafe.Add(a, _consts[67])) = uint8(Z)
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(b)
	*(*int32)(unsafe.Add(a, _consts[60])) = b
	*(*int64)(unsafe.Add(a, _consts[68])) = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	aa = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[71])) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[72]))
	C = Fn11250(m, ab, 8604163, 20)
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
	N = *(*int32)(unsafe.Add(a, _consts[73]))
	if N != 0 {
		B = N
		goto c
	}
	u = 0
	aj = *(*int32)(unsafe.Add(a, _consts[72]))
	O = Fn11250(m, aj, 8604112, 25)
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
	R = *(*int32)(unsafe.Add(a, _consts[74]))
	if R == 0 {
		n = u
		goto d
	}
	w = 25488208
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
	an = Fn27806(m, f)
	a = m.M
	ao = Fn27806(m, A)
	a = m.M
	if an == ao {
		goto e
	}
	k = e
	l = f
a:
	ap = Fn27806(m, l)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ar = Fn27806(m, aq)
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
	*(*int32)(unsafe.Add(a, _consts[73])) = n
	B = n
c:
	as = *(*int32)(unsafe.Add(a, _consts[69]))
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
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, _consts[69])) = L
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
	ae = Fn27806(m, d)
	a = m.M
	af = Fn27806(m, t)
	a = m.M
	if ae == af {
		goto f
	}
	h = c
	i = d
b:
	ag = Fn27806(m, i)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ai = Fn27806(m, ah)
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
	am = *(*int32)(unsafe.Add(a, _consts[73]))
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
	*(*int32)(unsafe.Add(a, _consts[76])) = 0
	return
y:
	Fn6316(m)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		goto z
	}
	return
}
func Fn6555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, i, d, w int32
	var a0, x, a1, y, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, z, j int32
	var A, B, C, D, E, k, l, n, F, G, H, I, J, K, L, N int32
	var e, O, P, f, Q, R, g, S, T, h, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, o, p, ar, as, at, au, av, aw, ax, ay, q, r, az, aA, aB int32
	var aC, aD, aE, aF, s, t, aG, aH, aI, aJ, aK, aL, u, v, aM, aN int32
	var c, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl int64
	aO = m.G0
	b = aO - 96
	m.G0 = b
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 40
	aQ = Fn9560(m, aP, 8514385, b)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	if aQ == -1 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aU != 24 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if aX != 32 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = 12
	a0 = *(*int32)(unsafe.Add(a, uint32(i+w)))
	x = 8
	a1 = *(*int32)(unsafe.Add(a, uint32(i+x)))
	y = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(i+y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(d+w)))
	a8 = *(*int32)(unsafe.Add(a, uint32(d+x)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d+y)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	z = ba
	j = bb
	A = 857760878
	B = 1634760805
	C = 2036477234
	D = a0
	E = a2
	k = a7
	l = a8
	n = a9
	F = a3
	G = a4
	H = a6
	I = 1797285236
	J = a1
	K = a5
	L = 10
f:
	N = j + B
	e = 16
	O = base.I32_rotl(z^N, e)
	P = O + H
	f = 12
	Q = base.I32_rotl(P^j, f)
	R = Q + N
	g = 8
	S = base.I32_rotl(R^O, g)
	T = S + P
	h = 7
	U = base.I32_rotl(T^Q, h)
	V = k + I
	W = base.I32_rotl(D^V, e)
	X = W + F
	Y = base.I32_rotl(X^k, f)
	Z = Y + V
	aa = U + Z
	ab = C + l
	ac = base.I32_rotl(J^ab, e)
	ad = ac + G
	ae = base.I32_rotl(ad^l, f)
	af = ae + ab
	ag = base.I32_rotl(af^ac, g)
	ah = base.I32_rotl(aa^ag, e)
	ai = A + n
	aj = base.I32_rotl(E^ai, e)
	ak = aj + K
	al = base.I32_rotl(ak^n, f)
	am = al + ai
	an = base.I32_rotl(am^aj, g)
	ao = an + ak
	ap = ah + ao
	aq = base.I32_rotl(ap^U, f)
	o = aq + aa
	p = base.I32_rotl(o^ah, g)
	ar = p + ap
	as = base.I32_rotl(W^Z, g)
	at = as + X
	au = base.I32_rotl(at^Y, h)
	av = au + af
	aw = base.I32_rotl(av^an, e)
	ax = aw + T
	ay = base.I32_rotl(ax^au, f)
	q = ay + av
	r = base.I32_rotl(q^aw, g)
	az = r + ax
	aA = ad + ag
	aB = base.I32_rotl(aA^ae, h)
	aC = aB + am
	aD = base.I32_rotl(aC^S, e)
	aE = aD + at
	aF = base.I32_rotl(aE^aB, f)
	s = aF + aC
	t = base.I32_rotl(s^aD, g)
	aG = t + aE
	aH = base.I32_rotl(al^ao, h)
	aI = aH + R
	aJ = base.I32_rotl(aI^as, e)
	aK = aJ + aA
	aL = base.I32_rotl(aK^aH, f)
	u = aL + aI
	v = base.I32_rotl(u^aJ, g)
	aM = v + aK
	aN = L - 1
	if aN != 0 {
		z = t
		j = base.I32_rotl(ar^aq, h)
		A = s
		B = u
		C = q
		D = v
		E = r
		k = base.I32_rotl(az^ay, h)
		l = base.I32_rotl(aG^aF, h)
		n = base.I32_rotl(aM^aL, h)
		F = aG
		G = aM
		H = az
		I = o
		J = p
		K = ar
		L = aN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = u
	*(*int32)(unsafe.Add(a, uint32(b+72))) = v
	*(*int32)(unsafe.Add(a, uint32(b+68))) = p
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b+60))) = t
	*(*int32)(unsafe.Add(a, uint32(b+56))) = o
	*(*int32)(unsafe.Add(a, uint32(b+52))) = q
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b+76))) = 1
	bf = *(*int64)(unsafe.Add(a, uint32(i+16)))
	*(*int64)(unsafe.Add(a, uint32(b+88))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+80))) = bf
	c = Fn9465(m)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 223338299392
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+68)) = uint8(bd)
	bg = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bl
	be = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = be
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
b:
	m.G0 = b + 96
	return
a:
	return
c:
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn6476(m, aS)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto a
	}
	goto b
d:
	aV = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9536(m, aV, 1, 8748424, 0)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	goto b
e:
	aY = *(*int32)(unsafe.Add(a, _consts[77]))
	Fn9536(m, aY, 2, 8747260, 0)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6847(m *base.Module, l0 int32) {
	a := m.M
	var y, c, z, k, e, l, f, n, o, b, h, p, A, q, B, C int32
	var D, r, E, F, g, s, i, t, d, u, G, H, v, I, J, w int32
	var j, K, x, L, N int32
	y = m.G0
	c = y - 16
	m.G0 = c
	Fn11595(m, l0)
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
	Fn9438(m, L)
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
	Fn9438(m, i)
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
	Fn9438(m, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	Fn11796(m, c)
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
	Fn11796(m, d+8)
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
	Fn9438(m, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn6855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, d, v, w, x, e, y, g, i, z, j, A, k, l, f, B int32
	var n, h, o, p, q, r, s, b, c, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	w = Fn9560(m, v, 8701689, d)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	if w == -1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e < 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = g - 12
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if z != 0 {
		goto a
	}
	j = g - 8
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 0 <= A {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = -1
	k = g - 16
	l = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if e == l {
		goto a
	}
	f = Fn9499(m, e, 16, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	n = e & 7
	if n != 0 {
		goto d
	}
	s = f
e:
	if uint32((e-1)&268435455) < 7 {
		goto a
	}
	b = s
f:
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b+120))) = c
	*(*int32)(unsafe.Add(a, uint32(b+104))) = c
	*(*int32)(unsafe.Add(a, uint32(b+88))) = c
	*(*int32)(unsafe.Add(a, uint32(b+72))) = c
	*(*int32)(unsafe.Add(a, uint32(b+56))) = c
	*(*int32)(unsafe.Add(a, uint32(b+40))) = c
	*(*int32)(unsafe.Add(a, uint32(b+24))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	t = b + 128
	if t != f+e<<4 {
		b = t
		goto f
	}
a:
	m.G0 = d + 16
	return
b:
	return
c:
	Fn9533(m, 1, 9211118, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	goto a
d:
	h = f
	o = n
g:
	p = 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = p
	q = h + 16
	r = o - p
	if r != 0 {
		h = q
		o = r
		goto g
	}
	s = q
	goto e
}
func Fn6970(m *base.Module, l0 int32, l1 int32) {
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
	Fn6971(m, j)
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
	Fn6971(m, j)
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
	Fn9523(m)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		goto b
	}
a:
	return
g:
	i = 0
	Fn11869(m, i, 8922423, i)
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
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	if P == 0 {
		goto b
	}
	Fn11796(m, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	s = 0
	goto i
}
func Fn6996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, c, o, g, p, q, r, d, s, t, u, v, w int32
	var e, x, y, h, z, f, A, B, C, D, E, F, G, H, i, I int32
	var j, J, K int32
	var L int64
	_, _ = s, E
	k = m.G0
	b = k - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c-48)))
	if o == -1 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c-120)))
	r = *(*int32)(unsafe.Add(a, uint32(c-104)))
	d = 0
	s = Fn11432(m, q, r, d, 8684339, 11, b+80, d, d, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if u != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	e = *(*int32)(unsafe.Add(a, uint32(c-28)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if x&64 != 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y + 1
	h = 262
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	z = *(*int32)(unsafe.Add(a, uint32(c-24)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c-40)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c-36)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	E = Fn9570(m, l1, D, 5, b, 0)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11796(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if H == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	j = I - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9438(m, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	m.G0 = b + 96
	return
c:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto b
	}
a:
	return
d:
	g = 0
	Fn11869(m, g, 8922423, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
e:
	Fn11796(m, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	h = 6
	goto g
}
func Fn7042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, y, n, b, z, A, B, C, D, o, p, d, q, r int32
	var s, t, u, E, c, F, e, G, v, H, I, J, K, L, N, O int32
	var P, Q, w, x, R, S, f, g, h, i, T int32
	_ = R
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(k-3) <= 4294967293 {
		goto g
	}
	n = 9
	b = l0 + 48
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch z - 7 {
	case 0:
		o = 1
		goto h
	case 1:
		goto i
	default:
	}
	o = 0
h:
	p = o
j:
	if p == 0 {
		goto k
	}
	d = 1
	if k == d {
		c = d
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if q == 3 {
		c = d
		goto c
	}
	r = 2
	if q == r {
		goto l
	}
	s = 2
	t = l0 - -64
	u = Fn9545(m, t, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if u == 2 {
		f = t
		g = r
		h = s
		i = n
		goto b
	}
	c = base.B2i32(u != 0)
c:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if F != 7 {
		goto m
	}
	if c == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if v&65280 == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	return
b:
	Fn9525(m, i, h, 0, g, f)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	return
g:
	l = 1
	Fn9524(m, l, 2)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		f = 0
		g = j
		h = j
		i = l
		goto b
	}
a:
	return
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+16))
	C = *(*int32)(unsafe.Add(a, _consts[78]))
	D = Fn11690(m, B, C)
	a = m.M
	p = D
	goto j
k:
	f = b
	g = 10
	h = 1
	i = n
	goto b
e:
	return
f:
	R = Fn7041(m, b, x, l1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto e
m:
	P = Fn11253(m)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	if c != 0 {
		goto n
	}
	w = 5442
o:
	x = w
	goto f
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = Fn11321(m, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	return
l:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 7 {
		goto d
	}
	J = Fn11253(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = J
	x = 5442
	goto f
n:
	w = 5443
	goto o
}
func Fn7045(m *base.Module, l0 int32, l1 int32) {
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
	Fn9525(m, k, o, 0, l, n)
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
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J == 0 {
		goto m
	}
	if b == 0 {
		goto c
	}
	c = d
b:
	Fn11459(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn9524(m, h, h)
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
	D = Fn11690(m, B, C)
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
	S = *(*int32)(unsafe.Add(a, _consts[6]))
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
	X = *(*int32)(unsafe.Add(a, _consts[6]))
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
	N = *(*int32)(unsafe.Add(a, _consts[6]))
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
func Fn7090(m *base.Module, l0 int32, l1 int32) {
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
	e = Fn11256(m, v+1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn11320(m, e, h, 1894)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = Fn11253(m)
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
	Fn6886(m, L, 8848663, 7, e, b+16)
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
	Fn9523(m)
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
	C = Fn11253(m)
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
	Fn9579(m, b+32, 8725898, 3, b)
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
	Fn9579(m, b+32, 8769104, 3, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn11300(m, i, b+32)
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
func Fn7175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, g, t, e, u, h, v, w, b, i, d, x, y, z, A int32
	var B, j, k, C, l, n, D, E, f, o, p, F, G, H, q, I int32
	var J, r, K, L int32
	_ = K
	s = m.G0
	c = s - 80
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if g&-2 != 2 {
		goto d
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 10 {
		goto e
	}
	b = h
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i == 7 {
		goto g
	}
	k = i
h:
	if k == 8 {
		goto b
	}
	Fn9525(m, 9, 1, 0, 6, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	return
d:
	Fn9524(m, 2, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	b = w + 8
	goto f
b:
	l = l0 - -64
	n = c + 56
	D = Fn9627(m, l, c+8, n, c+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	Fn9622(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H == 8 {
		goto j
	}
k:
	if g != 2 {
		goto l
	}
	r = 0
m:
	K = Fn7176(m, c+8, b, r, 0)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(x) < 2 {
		goto b
	}
	y = Fn11278(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B - 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 7 {
		goto b
	}
	k = j
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto n
	}
	o = 9
o:
	if f != 0 {
		goto p
	}
	p = 12
q:
	Fn9525(m, o, 2, f, p, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
n:
	o = 2
	goto o
p:
	p = 0
	goto q
j:
	q = 0
	Fn8924(m, q, 8192, 8938468, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J != 0 {
		goto c
	}
	goto k
l:
	r = l0 + 80
	goto m
}
func Fn7177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, c, g, t, e, u, h, v, w, b, i, d, x, y, z, A int32
	var B, j, k, C, l, n, D, E, f, o, p, F, G, H, q, I int32
	var J, r, K, L int32
	_ = K
	s = m.G0
	c = s - 80
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	if g&-2 != 2 {
		goto d
	}
	h = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 10 {
		goto e
	}
	b = h
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if i == 7 {
		goto g
	}
	k = i
h:
	if k == 8 {
		goto b
	}
	Fn9525(m, 9, 1, 0, 6, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	m.G0 = c + 80
	return
d:
	Fn9524(m, 2, 3)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = 0
	Fn9525(m, 1, e, e, e, e)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto c
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	b = w + 8
	goto f
b:
	l = l0 - -64
	n = c + 56
	D = Fn9627(m, l, c+8, n, c+4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		goto i
	}
	Fn9622(m, n)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if H == 8 {
		goto j
	}
k:
	if g != 2 {
		goto l
	}
	r = 0
m:
	K = Fn7176(m, c+8, b, r, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto c
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(x) < 2 {
		goto b
	}
	y = Fn11278(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if A&64 != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = B - 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if j == 7 {
		goto b
	}
	k = j
	goto h
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		goto n
	}
	o = 9
o:
	if f != 0 {
		goto p
	}
	p = 12
q:
	Fn9525(m, o, 2, f, p, l)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
n:
	o = 2
	goto o
p:
	p = 0
	goto q
j:
	q = 0
	Fn8924(m, q, 8192, 8938577, q)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	if J != 0 {
		goto c
	}
	goto k
l:
	r = l0 + 80
	goto m
}
func Fn7421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, w, b, k, x, l, y, z, d, A, B, C, D, n, o, p int32
	var q, e, r, E, F, s, G, H, f, I, J, t, K, L, u, v int32
	var g, h, i, j, N, O, P, Q, R, S, T int32
	c = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k&-2 != 2 {
		goto e
	}
	l = l0 + 48
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 9 {
		goto f
	}
g:
	n = 1
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if o != 0 {
		goto h
	}
	p = 9
i:
	if o != 0 {
		goto j
	}
	q = 14
k:
	g = p
	h = l
	i = n
	j = q
c:
	Fn9525(m, g, i, 0, j, h)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
l:
	m.G0 = b + 16
	return
b:
	Fn9208(m)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = Fn9248(m, r, P, Q)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = R
	Fn9211(m, r)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto l
e:
	Fn9524(m, 2, 3)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		g = 1
		h = c
		i = c
		j = 0
		goto c
	}
a:
	return
d:
	e = l0 - -64
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if E == 4 {
		goto m
	}
	s = 2
	G = Fn9548(m, e, b+12, s)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if G == 0 {
		u = e
		v = s
		goto n
	}
o:
	if k == 2 {
		goto b
	}
	f = l0 + 80
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if I == 4 {
		goto p
	}
	t = 3
	K = Fn9548(m, f, b+8, t)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto b
	}
	u = f
	v = t
n:
	g = 9
	h = u
	i = v
	j = 0
	goto c
f:
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if z == A {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B == C {
		goto d
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto g
h:
	p = n
	goto i
j:
	q = 0
	goto k
m:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	goto o
p:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	goto b
}
func Fn7598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, q, h, e, r, d, s, t, u, i, f, b, v, j, w, c int32
	var x, k, y, l, z, A, B, C, n, D, E, F, G, H, I, J int32
	var K, L, N, o, O, P, Q, p int32
	_, _, _, _, _, _, _, _ = t, z, B, E, G, J, L, P
	g = 0
	q = m.G0
	h = 16
	e = q - h
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	r = m.G0
	d = r - h
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[80]))
	if s == g {
		goto e
	}
f:
	if 0 < l0 {
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[80]))
	if O == 0 {
		goto i
	}
c:
	p = 16
	m.G0 = d + p
	m.G0 = e + p
	return
e:
	t = Fn8985(m, 9138440, 4)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto f
	}
a:
	return
g:
	i = l0 - 1
	f = l1
	b = g
j:
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	if v == 0 {
		goto k
	}
l:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, _consts[80]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if y != 0 {
		goto n
	}
	l = k
o:
	if l == 0 {
		goto p
	}
	B = Fn8985(m, 9298503, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	I = *(*int32)(unsafe.Add(a, _consts[80]))
	if I == 0 {
		goto q
	}
	if b != i {
		goto d
	}
	L = Fn8985(m, 9355080, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
d:
	o = b + 1
	if l0 != o {
		f = f + 4
		b = o
		goto j
	}
	goto h
k:
	if b != 0 {
		goto r
	}
	j = 8875596
s:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	Fn7595(m, 9154706, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto l
r:
	j = 8427221
	goto s
n:
	n = Fn27955(m, c)
	a = m.M
	if k == 0 {
		goto t
	}
	E = Fn8985(m, c, n)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if i <= b {
		goto b
	}
	G = Fn8985(m, 9295112, 4)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto b
m:
	x = *(*int32)(unsafe.Add(a, _consts[80]))
	l = x
	goto o
p:
	z = Fn8985(m, 9139344, 15)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
t:
	Fn7609(m, c, n)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
q:
	J = Fn8985(m, 9139686, 6)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto d
i:
	P = Fn8985(m, 9328695, 6)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn7898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, K, q, L, r, g, N, O, s, t, P, u, v, w, x, Q int32
	var c, y, d, R, z, h, e, A, B, i, C, D, j, k, S, E int32
	var F, l, G, b, n, f, T, U, V, W, H, I, J, o, X int32
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if K != p {
		goto d
	}
	g = l0 + 48
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if N == 6 {
		goto e
	}
	s = 1
	t = Fn9542(m, g, s)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	if t != 0 {
		c = t
		goto b
	}
	u = s
	v = g
	w = 9
	x = 4
f:
	Fn9525(m, w, u, 0, x, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = Fn9485(m, y&-8+24)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	z = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	h = d + 16
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e <= z {
		o = h
		goto c
	}
	A = e + 16
	B = e & 3
	if B != 0 {
		goto g
	}
	l = h
	G = A
h:
	if uint32(e) < 4 {
		o = l
		goto c
	}
	b = l
	n = G + 4
i:
	f = n + c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f-5))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f-6))))
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f-7))))
	*(*uint8)(unsafe.Add(a, uint32(b+2))) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f-8))))
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(W)
	H = 4
	I = b + H
	J = n - H
	if 20 < J {
		b = I
		n = J
		goto i
	}
	o = I
c:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return
d:
	q = 1
	Fn9524(m, q, q)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		r = 0
		u = r
		v = 0
		w = p
		x = r
		goto f
	}
a:
	return
e:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	c = O
	goto b
g:
	i = h
	C = A
	D = B
j:
	j = 1
	k = C - j
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k+c))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	E = i + j
	F = D - j
	if F != 0 {
		i = E
		C = k
		D = F
		goto j
	}
	l = E
	G = k
	goto h
}
func Fn7931(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, E, n, F, e, G, H, o, p, I, q, r, s, t, J int32
	var d, f, K, c, L, u, v, w, g, h, b, x, y, i, z, A int32
	var B, C, N, j, O, D int32
	k = 0
	l = 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if E != l {
		goto d
	}
	e = l0 + 48
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if G == 6 {
		goto e
	}
	o = 1
	p = Fn9542(m, e, o)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if p != 0 {
		d = p
		goto b
	}
	q = e
	r = 9
	s = o
	t = 4
f:
	Fn9525(m, r, s, 0, t, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f == 0 {
		goto g
	}
	c = Fn9485(m, f&-8+24)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	u = c + 16
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if v != 0 {
		goto h
	}
	C = u
i:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(N)
	j = c
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	O = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if O&64 != 0 {
		goto k
	}
	D = 262
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = D
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		q = k
		r = l
		s = k
		t = 0
		goto f
	}
a:
	return
e:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	d = H
	goto b
g:
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	j = K
	goto j
h:
	w = d + 16
	g = u
	h = w
m:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if uint32((b-97)&255) <= 25 {
		goto n
	}
	if 25 < uint32((b-65)&255) {
		i = b
		goto c
	}
	if uint32(b&255) < 78 {
		goto o
	}
	y = -78
p:
	i = b + y + 65
c:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(i)
	z = 1
	A = g + z
	B = h + z
	if uint32(B) < uint32(w+v) {
		g = A
		h = B
		goto m
	}
	C = A
	goto i
n:
	if uint32(b&255) < 110 {
		goto q
	}
	x = -110
r:
	i = b + x + 97
	goto c
q:
	x = -84
	goto r
o:
	y = -52
	goto p
k:
	D = 6
	goto l
}
func Fn7937(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9542(m, h, q)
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
	Fn9525(m, t, u, 0, v, s)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = Fn9488(m, j, 2, 24)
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
	b = Fn9490(m, c, 1, l, 24)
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
	Fn9524(m, p, p)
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
func Fn7991(m *base.Module, l0 int32, l1 int32) {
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
	r = Fn9542(m, h, q)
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
	Fn9525(m, s, u, 0, v, t)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Fn9485(m, w&-8+24)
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
	Fn9524(m, p, p)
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
func Fn8045(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, w, x, n, o, p, f, b, c, g, i, q, r, s, y int32
	var z, h, j, A, e, B, t, u, k, v, C, D, E int32
	l = Fn27955(m, l0)
	a = m.M
	d = Fn9488(m, l, 2, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto f
	}
	if l == 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
	o = d + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if p != 0 {
		goto h
	}
	k = o
i:
	v = k - 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if C == 46 {
		goto j
	}
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(E)
	return d
f:
	return 0
g:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(x)
	return d
h:
	f = l0 + 1
	b = o
	c = p
	g = n
k:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b-1))))
	switch c - 43 {
	case 0, 2:
		goto l
	case 1:
		goto c
	default:
	}
	if c != 95 {
		goto c
	}
l:
	if i == 46 {
		e = b
		goto b
	}
m:
	A = 46
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	e = b + 1
b:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	t = f + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u != 0 {
		f = t
		b = e
		c = u
		g = B
		goto k
	}
	k = e
	goto i
c:
	q = 48
	r = c - q
	s = g - q
	if uint32(s) < 10 {
		goto d
	}
	if g == 46 {
		goto d
	}
	if uint32(r&255) < 10 {
		goto n
	}
d:
	if uint32(r&255) < 10 {
		goto a
	}
	if c == 46 {
		goto a
	}
	if 9 < uint32(s) {
		goto a
	}
	if g == 46 {
		goto a
	}
n:
	if i == 46 {
		h = b
		j = c
		goto e
	}
	y = 46
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = b + 1
	j = z
e:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j)
	e = h + 1
	goto b
a:
	if base.B2i32(uint32(c-48) < 10)|base.B2i32(uint32(c|32-97) < 26) != 0 {
		h = b
		j = c
		goto e
	}
	if i != 46 {
		goto m
	}
	e = b
	goto b
j:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(D)
	return d
}
func Fn8436(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, q, a, r, s, t, h, i, u, v, w, x, d, j, y, k int32
	var f, z, A, B, g, C, l, D, n, o, E, e, p int32
	c = 0
	q = m.G0
	a = q - 80
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c
	r = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+24)))
	t = *(*int32)(unsafe.Add(b, _consts[81]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = t
	h = 16
	*(*int32)(unsafe.Add(b, uint32(a+h))) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a+20))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a+24))) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a+28))) = a + 52
	*(*int32)(unsafe.Add(b, uint32(a+32))) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a+36))) = a + 48
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 44
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 76
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = a + 60
	if s == 8 {
		goto d
	}
	i = c
e:
	u = Fn9561(m, r, i, 9287312, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == -1 {
		goto c
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+44))
	x = *(*int32)(unsafe.Add(b, uint32(w)))
	d = *(*int32)(unsafe.Add(b, uint32(x-8)))
	if d == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+64))
	f = -1
	z = *(*int32)(unsafe.Add(b, uint32(a)+76))
	A = *(*int32)(unsafe.Add(b, uint32(a)+72))
	B = *(*int32)(unsafe.Add(b, uint32(a)+68))
	g = Fn13143(m, d, z, A, B)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if g == -1 {
		e = f
		goto b
	}
	if k != 0 {
		goto g
	}
	n = g
h:
	o = Fn13127(m, d)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if o == -1 {
		e = f
		goto b
	}
	e = o + n
b:
	if e == -1 {
		goto i
	}
	p = 3
j:
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = p
c:
	m.G0 = a + 80
	return
d:
	i = l0 + h
	goto e
a:
	return
f:
	j = 0
	Fn11869(m, j, 8490453, j)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
g:
	l = Fn13135(m, d, k)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if l == -1 {
		e = f
		goto b
	}
	n = l + g
	goto h
i:
	p = 2
	goto j
}
func Fn8568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
		m.T0[aB].(func(*base.Module, int32, int32, int32, int32))(m, P, 2027, 9209277, 8835347)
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
			q = Fn27977(m, 33)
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
				Fn2239(m, c, S)
				a = m.M
				if uint32(r^127) < uint32(l5) {
					s = j
					for {
						Fn2239(m, c, l4+s)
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
			Fn2240(m, b+32, g)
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
				Fn2239(m, d, Z)
				a = m.M
				if uint32(t^127) < uint32(k) {
					u = l
					for {
						Fn2239(m, d, G+u)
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
			Fn2240(m, b, h)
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
				Fn2239(m, e, ag)
				a = m.M
				if uint32(w^127) < uint32(v) {
					x = n
					for {
						Fn2239(m, e, b+x)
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
				Fn2239(m, f, an)
				a = m.M
				if uint32(z^127) < uint32(y) {
					A = o
					for {
						Fn2239(m, f, l6+A)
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
			Fn2240(m, q, b+72)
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
func Fn8750(m *base.Module, l0 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[82]))
	y = *(*int32)(unsafe.Add(a, uint32(j)+556))
	z = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, j, 2014, 9209277, x)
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
	l = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	if l != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[84]))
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
func Fn8800(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[85]))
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
	x = *(*int32)(unsafe.Add(a, _consts[86]))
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
	C = *(*int32)(unsafe.Add(a, _consts[87]))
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
func Fn8962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var y, e, z, f, A, p, B, b, q, g, j, c, C, r, s, d int32
	var k, h, t, u, D, v, w, l, x, n, o, E, i int32
	y = m.G0
	e = y - 16
	m.G0 = e
	if l1 == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn11419(m, l1, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if 99 < f {
		b = f
		goto b
	}
	p = -1
	if f == p {
		b = f
		goto b
	}
	Fn11863(m, 2, 9205392, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = p
c:
	m.G0 = e + 16
	return i
b:
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[88]))
	j = -1
	if base.B2i32(b != j)&base.B2i32(b <= 99) != 0 {
		o = j
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+148))
	C = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if uint32(c) < uint32(C) {
		o = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+156)) = b
	if b != -1 {
		d = b
		goto e
	}
	if uint32(c) < 1073741825 {
		d = 200
		goto e
	}
	r = 1073741824
	if r < c {
		goto h
	}
	s = c + r
i:
	n = s
f:
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = n
	o = 0
d:
	if l5 == 8 {
		i = q
		goto c
	}
	if o != -1 {
		i = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	Fn11863(m, 2, 8955115, e)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	i = -1
	goto c
g:
	b = -1
	goto b
a:
	return 0
e:
	k = base.I32_div_u_s(c, int32(100))
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(d)*base.I64_extend_i32_u(k))>>32)) != 0 {
		n = 2147483647
		goto f
	}
	h = 100
	t = base.I32_div_u_s(d, h)
	u = c - k*h
	D = base.I32_div_u_s((d-t*h)*u&65535, h)
	v = t*u + D
	w = v + d*k
	if uint32(w) < uint32(v) {
		goto j
	}
	l = w
k:
	if 2147483647 <= uint32(l) {
		goto l
	}
	x = l
m:
	n = x
	goto f
h:
	s = 2147483647
	goto i
j:
	l = -1
	goto k
l:
	x = 2147483647
	goto m
}
func Fn9145(m *base.Module, l0 int32) int32 {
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
	w = Fn9460(m)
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
	C = Fn9485(m, n)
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
	u = Fn9436(m, 28)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto j
	}
a:
	return 0
k:
	A = Fn9436(m, n)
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
	Fn9438(m, g)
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
	Fn9438(m, l0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto p
q:
	Fn27978(m, g)
	a = m.M
	goto d
r:
	Fn27978(m, l0)
	a = m.M
	return b
}
func Fn9293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, h, c, s, g, t, u, v, w, x, y, i, z, e, A int32
	var B, C, D, j, k, E, F, G, l, n, o, f, p, q, H, d int32
	var I int64
	r = m.G0
	b = r - 32
	m.G0 = b
	if l2 != 4097 {
		d = -1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = Fn9460(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 47244640256
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(g)
	I = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	t = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(c)+23)) = t
	u = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = Fn10034(m, u, c, b+16, g, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if x&64 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	i = y - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	e = -1
	if v == e {
		goto e
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	k = 2
	if uint32(k) <= uint32(j-k) {
		goto f
	}
	q = 0
g:
	Fn11796(m, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	d = q
b:
	m.G0 = b + 32
	return d
a:
	return 0
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 16
	Fn9216(m, l0, 0, 2, 1, 39, 9288961, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	d = e
	goto b
f:
	switch j {
	case 0:
		d = e
		goto b
	default:
	case 6:
		goto d
	}
	E = Fn11640(m, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		goto d
	}
	Fn11796(m, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	d = e
	goto b
d:
	l = 4095
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(l) <= uint32(o) {
		goto h
	}
	f = o
i:
	if f != 0 {
		goto j
	}
k:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(p)
	q = 4097
	goto g
h:
	f = l
	goto i
j:
	base.MemoryCopy(m, l1, n+16, f)
	goto k
}
func Fn9382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aC = 25636348
	aD = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, _consts[92])) = j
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
	*(*int32)(unsafe.Add(a, _consts[92])) = aD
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
	D = Fn11323(m, l0+204, l)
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
	ak = *(*int32)(unsafe.Add(a, _consts[93]))
	v = Fn11323(m, ak, l)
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
	au = Fn11669(m, H+I, w, l+I, w)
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
	an = int32(*(*uint8)(unsafe.Add(a, _consts[94])))
	if an&16 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[95]))
	ap = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aT = Fn27942(m, q+16, d+16, V)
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
	P = *(*int32)(unsafe.Add(a, _consts[92]))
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
	aN = Fn11543(m, aM, o)
	a = m.M
	if aN == 0 {
		goto m
	}
h:
	g = k
	goto c
t:
	N = Fn11323(m, e+88, d)
	a = m.M
	if N != 0 {
		goto I
	}
	goto u
m:
	g = -1
	goto c
J:
	aI = Fn10026(m)
	a = m.M
	o = aI
	goto K
L:
	Q = Fn11542(m, o, e, d)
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
	aO = Fn11765(m, d)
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
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var f, g, h, i, j, k, d, l, n, o, p, b, a, q, r, e int32
	var c, s int32
	f = 0
	if l2&1023 == f {
		e = l2
		c = f
	} else {
		g = l2<<1&2 | l2
		if l0&538968071 != 0 {
			h = 6291456
		} else {
			h = 4194304
		}
		if l0&12582912 != 0 {
			i = h
		} else {
			i = 6291456
		}
		if l3 == 0 {
			e = g
			c = i
		} else {
			if l1&572 != 0 {
				if l0&538968071 != 0 {
					j = 6291456
				} else {
					j = 4194304
				}
				if l0&12582912 != 0 {
					k = j
				} else {
					k = 6291456
				}
				d = k
			} else {
				d = 0
			}
			if l1&64 == 0 {
				b = d
			} else {
				l = d | 8388608
				if l3 == 1 {
					b = l
				} else {
					if l0&7 != 0 {
						n = 10485760
					} else {
						n = l
					}
					if l0&538968064 != 0 {
						o = 6291456
					} else {
						o = 4194304
					}
					if l0&12582912 != 0 {
						p = o
					} else {
						p = 6291456
					}
					b = n | p
				}
			}
			if l1&3 != 0 {
				a = b | 8388608
			} else {
				a = b
			}
			if a&8388608 != 0 {
				q = a | 4194304
			} else {
				q = a
			}
			if l0&2097152 != 0 {
				r = q
			} else {
				r = a
			}
			e = g
			c = r
		}
	}
	if c&14680064 != 0 {
		s = e << 10 & 1046528
	} else {
		s = 0
	}
	return c | s
}
func Fn9507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, c, b, d, f, q, D, E, F, r, G, s, H, t, u, g int32
	var I, J, v, j, h, K, k, i, l, n, e, L, w, N, O, P int32
	var x, Q, R, S, T, o, y, U, V, W, X, z, p, Y, Z int32
	var A, B int64
	_ = V
	C = m.G0
	c = C - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[88]))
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
	N = *(*int32)(unsafe.Add(a, _consts[97]))
	if N != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn9442(m, c)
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
	Fn9445(m)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn9444(m, b, e)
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
	o = Fn27980(m, l0, l1)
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
	V = Fn11299(m, U, int32(uint32(o)>>3), c+16)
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
	Q = Fn9443(m, b, e)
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
	Fn11307(m, S, k)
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
func Fn9544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, h, o, E, i, F, p, G, H, I, J, j, k, q, K int32
	var e, L, f, l, n, N, r, O, P, Q, R, g, S, T, s, U int32
	var c, t, u, d, V, v, w, x, y, W, z, X, A, Y, B, Z int32
	var C, aa, ab int32
	var ac int64
	D = m.G0
	b = D - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[98]))
	o = *(*int32)(unsafe.Add(a, uint32(h)+12))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if E != 1 {
		goto g
	}
	k = o
h:
	q = *(*int32)(unsafe.Add(a, uint32(k)+20))
	K = *(*int32)(unsafe.Add(a, uint32(k)+28))
	e = Fn10019(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[98]))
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
	P = *(*int32)(unsafe.Add(a, _consts[99]))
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
	d = Fn9850(m, b+24)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	if c != 0 {
		goto k
	}
	v = 9355702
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
	x = 9355702
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	if c != 0 {
		goto q
	}
	y = 9355702
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn11863(m, 8192, 8909916, b)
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
	Fn9438(m, e)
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
	Fn9438(m, d)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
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
	H = *(*int32)(unsafe.Add(a, _consts[99]))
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
	v = 9258561
	goto l
m:
	w = d + 16
	goto n
o:
	x = c
	goto p
q:
	y = 9272308
	goto r
s:
	Fn27978(m, e)
	a = m.M
	goto d
t:
	Fn27978(m, d)
	a = m.M
	goto c
}
func Fn9708(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, f, C, y, g, D, h, E, i, F, G, H, j, z, b int32
	var I, J, k, K, l, L, n, N, o, O, p, P, Q, R, q, A int32
	var c, S, T, r, U, s, V, B, d, t, W, X, Y, u, e, v int32
	var Z int32
	_, _, _ = F, P, W
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if x == w {
		goto c
	}
	f = w
f:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1+f+16))))
	if 31 < uint32(C) {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = D + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(E) {
		j = h
		z = g
		goto i
	}
	i = h
j:
	F = Fn11736(m, l0, i, 0)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = i
	z = H
i:
	b = 34
	*(*uint8)(unsafe.Add(a, uint32(j+z+15))) = uint8(b)
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = j
	Fn9700(m, l0, b, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		B = b
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = K + 1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(L) <= uint32(l) {
		d = l
		t = b
		goto b
	}
	u = k
	e = l
	v = b
e:
	*(*uint8)(unsafe.Add(a, uint32(u+e+15))) = uint8(v)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = e
	return
b:
	W = Fn11736(m, l0, d, 0)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = Y
	e = d
	v = t
	goto e
d:
	d = 1
	t = B
	goto b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = N + 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o) < uint32(O) {
		q = o
		A = n
		goto l
	}
	p = o
m:
	P = Fn11736(m, l0, p, 0)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = p
	A = R
l:
	c = 39
	*(*uint8)(unsafe.Add(a, uint32(q+A+15))) = uint8(c)
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = q
	Fn9709(m, l0, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		B = c
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(s) < uint32(V) {
		u = r
		e = s
		v = c
		goto e
	}
	d = s
	t = c
	goto b
g:
	y = f + 1
	if y != x {
		f = y
		goto f
	}
	goto c
h:
	i = 1
	goto j
a:
	return
k:
	p = 1
	goto m
}
func Fn9906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[100]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if C == 6 {
		goto h
	}
	H = Fn11646(m, k)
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
	t = *(*int32)(unsafe.Add(a, _consts[101]))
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
	R = Fn27942(m, g+16, b+16, x)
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
	X = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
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
	ac = Fn9895(m, b)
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
	Fn9438(m, b)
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
	L = Fn11765(m, b)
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
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(aa)
	goto b
o:
	Fn11863(m, 8192, 8944874, 0)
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
	var f, d, q, r, s, c, g, h, t, u, v, b, w, x, i, y int32
	var j, z, A, k, l, B, C, D, n, o, E, p, F, G, e int32
	_, _ = z, C
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + f
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch q {
	case 0:
		goto f
	default:
		c = d
	case 10:
		goto g
	}
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if g != t {
		b = 1
		goto b
	}
	if uint32(g) < 4 {
		b = 0
		goto b
	}
	u = Fn11682(m, c, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	b = u ^ 1
b:
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if w != 0 {
		goto h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto i
	}
	if b != 0 {
		goto j
	}
	z = 25491588
	A = *(*int32)(unsafe.Add(a, _consts[103]))
	k = A - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if B == 1 {
		p = l
		goto d
	}
	e = l
e:
	return e
g:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	c = s + 8
	goto a
f:
	Fn10097(m, f, l0)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		c = 25636024
		goto a
	}
c:
	return 0
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	return x
d:
	F = Fn10119(m, l0, p)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	e = F
	goto e
m:
	if b == 0 {
		goto n
	}
	C = 25491588
	D = *(*int32)(unsafe.Add(a, _consts[103]))
	n = D - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto o
	}
p:
	E = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if E != 1 {
		e = o
		goto e
	}
	p = o
	goto d
i:
	if i == 34 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto q
	}
	j = 2
r:
	*(*int32)(unsafe.Add(a, uint32(l0+y)+8)) = j
	return l1 + 28
q:
	j = 3
	goto r
j:
	return l1 + 56
k:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn10242(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = 25491588
	O = *(*int32)(unsafe.Add(a, _consts[103]))
	w = O - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = w
	x = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if w == 0 {
		goto j
	}
k:
	P = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if P != 1 {
		y = x
		goto f
	}
	Q = Fn10119(m, l0, x)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto d
	}
	return Q
f:
	return y
c:
	K = Fn10233(m, l0, l1, c, b)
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
	I = Fn11707(m, d, e)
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
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
}
func Fn10278(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11207(m, e)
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
	z = Fn10099(m, d, g, 1, int32(uint32(y)>>31), c+12)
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
	Fn11795(m, e)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto d
	}
	goto a
	goto a
}
func Fn10347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, k, y, d, l, n, z, e, o, f, p, A, B, b int32
	var C, D, E, F, c, G, g, H, I, h, q, J, K, i, L, r int32
	var N, s, O, P, Q, j, R, t, S, u, T, U, V, W int32
	_ = E
	v = m.G0
	m.G0 = v - 32
	w = m.G0
	if w < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = x + l0
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + y
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if l == 12 {
		goto g
	}
	e = d
	o = l
h:
	if o&255 != 10 {
		b = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	p = f + 8
	A = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if A == 0 {
		b = p
		goto b
	}
	Fn10346(m, f, k, l1, l0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = p
i:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if G == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = l0 + I
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if q&65280 == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = J + 1
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = l0 + K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	if L == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	s = N - 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	Fn11795(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = l0 + Q
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if R == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	u = S - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn11795(m, T)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
e:
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = m.G0
	m.G0 = W + 32
	return V + 28
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[105])))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, b, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	c = b
	goto i
g:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	e = n
	o = z
	goto h
a:
	return 0
}
func Fn10818(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = *(*int32)(unsafe.Add(a, _consts[6]))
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
	k = Fn9543(m, c+16, 1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	if k != 0 {
		goto m
	}
	Fn11796(m, c+16)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	goto g
j:
	Fn11863(m, 8192, 8911315, 0)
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
	C = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Fn11796(m, c+16)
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
		r = 8710061
	}
E:
	b = r
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	Fn11871(m, 8680682, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto i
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
func Fn10823(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11795(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
b:
	F = *(*int32)(unsafe.Add(a, _consts[6]))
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
	I = 25491588
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	p = J - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = p
	q = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if p == 0 {
		goto k
	}
l:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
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
	j = Fn11325(m, 25640828, x)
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
	P = Fn10119(m, l0, t)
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
	L = 25491588
	N = *(*int32)(unsafe.Add(a, _consts[103]))
	r = N - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if r == 0 {
		goto q
	}
r:
	O = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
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
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
p:
	return l1 + 56
q:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto r
}
func Fn10856(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11795(m, O)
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
	Fn10852(m, e, h, b, l1, l0)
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
	Fn9438(m, c)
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
	Fn10426(m, d, l, l1, l0)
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
	Fn10426(m, d, 0, l1, l0)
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
func Fn11020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, r, c, s, t, u, v, w, b, x, d, y, g, z, h int32
	var A, B, C, D, i, E, j, F, G, k, l, H, I, J, n, o int32
	var K, p, L, N, e int32
	_, _ = F, I
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = l0 + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if s == 7 {
		goto e
	}
	Fn11013(m, c, f, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if y == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = z - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if C != 0 {
		goto g
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if i != 18 {
		goto h
	}
	if b != 0 {
		goto i
	}
	F = 25491588
	G = *(*int32)(unsafe.Add(a, _consts[103]))
	k = G - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto j
	}
k:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if H == 1 {
		p = l
		goto c
	}
	e = l
d:
	return e
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = Fn11012(m, t, f, l0)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		b = u
		goto f
	}
a:
	return 0
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	return D
c:
	L = Fn10119(m, l0, p)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	e = L
	goto d
l:
	if b == 0 {
		goto m
	}
	I = 25491588
	J = *(*int32)(unsafe.Add(a, _consts[103]))
	n = J - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto n
	}
o:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if K != 1 {
		e = o
		goto d
	}
	p = o
	goto c
h:
	if i == 34 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b != 0 {
		goto p
	}
	j = 2
q:
	*(*int32)(unsafe.Add(a, uint32(l0+E)+8)) = j
	return l1 + 28
p:
	j = 3
	goto q
i:
	return l1 + 56
j:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto k
m:
	return l1 + 56
n:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto o
}
func Fn11026(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn11682(m, f, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	b = v
b:
	x = *(*int32)(unsafe.Add(a, _consts[6]))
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
	A = 25491588
	B = *(*int32)(unsafe.Add(a, _consts[103]))
	k = B - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = k
	l = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if k == 0 {
		goto k
	}
l:
	C = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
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
	Fn10097(m, g, l0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		c = 25636024
		goto a
	}
c:
	return 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	return y
d:
	G = Fn10119(m, l0, p)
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
	D = 25491588
	E = *(*int32)(unsafe.Add(a, _consts[103]))
	n = E - 1
	*(*int32)(unsafe.Add(a, _consts[103])) = n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if n == 0 {
		goto o
	}
p:
	F = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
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
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto l
n:
	return l1 + 56
o:
	*(*int32)(unsafe.Add(a, _consts[103])) = 65536
	m.Gophper.Yield(m)
	a = m.M
	goto p
}
func Fn11161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, C, f, l, n, o, D, i, E, c, d, F, G, H, p, I int32
	var q, J, r, s, g, K, L, t, j, e, u, v, w, N, k, x int32
	var O, h, P, y, Q, z, R, A, S, T, U, V, W, B int32
	var X int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = l0 + C
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if l != 7 {
		goto f
	}
	i = f
g:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if E != 4 {
		goto h
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F&4 != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int32)(unsafe.Add(a, uint32(q+(J|c)<<2)))
	if r != -1 {
		goto j
	}
k:
	j = 0
l:
	if j == 0 {
		goto a
	}
	e = j
m:
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if u&65280 == 0 {
		h = e
		goto d
	}
	if u&255 == 10 {
		goto n
	}
	k = e
o:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
	h = k
d:
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	y = l0 + P
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(y))) = X
	B = l1
p:
	return B + 28
b:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = W
	goto p
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+U)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10080(m, c)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto c
	}
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	Fn10579(m, i, b, 1, l1, l0)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if R == 1 {
		goto q
	}
	A = 0
r:
	Fn10583(m, z, b+A, l1, l0)
	a = m.M
	S = m.ExcPending
	if S != 0 {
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
	G = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(G) <= uint32(c) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	p = H + c<<4
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+8)))
	if I != 0 {
		e = p
		goto m
	}
	goto a
j:
	s = r
s:
	g = s + q
	K = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if K != c {
		goto t
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if L == 0 {
		j = g
		goto l
	}
t:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if t != -1 {
		s = t
		goto s
	}
	goto k
n:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	w = v + 8
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+17)))
	if N == 0 {
		h = w
		goto d
	}
	k = w
	goto o
q:
	A = 16
	goto r
c:
	return 0
}
func Fn11956(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[106])) = u
	F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn12018(m, F, e+f, h-e)
	a = m.M
	if u < l {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[106]))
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
func Fn12086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, n, e, w, x, f, g, b, h, o, p, q, r, y, i int64
	var j, s int64
	var d, t, u, v, z, A, k int32
	_ = z
	c = 1
	d = 9
	l = 0
b:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(d-8)>>3)))))
	u = 1
	if int32(uint32(t)>>(uint((d-u)&7)%32))&u != 0 {
		goto c
	}
	n = 0
d:
	e = n | l
	if c == 63 {
		goto e
	}
	if int32(uint32(t)>>(uint(d&7)%32))&1 != 0 {
		goto f
	}
	s = 0
g:
	c = c + 2
	d = d + 2
	l = s | e
	goto b
h:
	return -1
c:
	n = int64(1) << (uint(c) % 64)
	goto d
e:
	v = l1
i:
	z = 25686040
	w = m.Gophper.Sig_take(m)
	a = m.M
	x = *(*int64)(unsafe.Add(a, _consts[107]))
	f = w | x
	*(*int64)(unsafe.Add(a, _consts[107])) = f
	g = e & f
	b = 3
j:
	h = b - 2
	o = int64(1) << (uint(h) % 64)
	if g&o != 0 {
		goto k
	}
	p = int64(2) << (uint(h) % 64)
	if g&p != 0 {
		goto l
	}
	q = int64(4) << (uint(h) % 64)
	if g&q != 0 {
		i = b
		j = q
		goto a
	}
	r = b + 3
	if r != 66 {
		b = r
		goto j
	}
	y = *(*int64)(unsafe.Add(a, _consts[108]))
	if f&(y|e^-1) == 0 {
		goto m
	}
	Fn12077(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[106])) = 27
	return -1
o:
	*(*int32)(unsafe.Add(a, _consts[106])) = 6
	goto h
m:
	k = m.Gophper.Sig_wait(m, e, v)
	a = m.M
	if k < 0 {
		goto p
	}
	if k != 0 {
		v = 0
		goto i
	}
	goto o
a:
	*(*int64)(unsafe.Add(a, _consts[107])) = f & (j ^ -1)
	return base.I32_wrap_i64(i)
k:
	i = b - 2
	j = o
	goto a
l:
	i = b - 1
	j = p
	goto a
n:
	return 0
p:
	*(*int32)(unsafe.Add(a, _consts[106])) = 0 - k
	return -1
f:
	s = int64(2) << (uint(c) % 64)
	goto g
}
func Fn12453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn12460(m, n)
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
	j = Fn12461(m)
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
func Fn12798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	av = Fn12797(m, F, l4, base.B2i32(B == 0))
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
	ao = Fn12797(m, O, l4, base.B2i32(J == 0))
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
	an = Fn12798(m, l0, am, l2, l3, l4)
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
	ar = Fn12625(m, T, S)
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
func Fn12833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	f = Fn13095(m, l1, 9001877)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	if f == 0 {
		d = e
		goto c
	}
	c = Fn12912(m)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto b
	}
	if c == 0 {
		d = e
		goto c
	}
	U = 8777608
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
	X = 8777528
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
	aa = 8777595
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
	ad = 8777515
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
	ag = 8507421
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
	aj = 8507406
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
	am = 8642125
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
	ap = 8660321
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
	as = 8874597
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
	av = 8737098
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
	ay = 8737115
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
	aB = 8737206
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
	aU = Fn12926(m, c, f, 0)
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
	a1 = Fn13115(m, c, S, a0, l4, S, S)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto b
	}
	T = a1
p:
	Fn12914(m, c)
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
	Fn12914(m, c)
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
	Fn12914(m, c)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto b
	}
	return -1
ao:
	aE = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l5)))
	aY = Fn13115(m, c, aE, aX, l4, l5, aE)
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
func Fn12886(m *base.Module, l0 int32) {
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
func Fn13190(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) int32 {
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
	k = Fn12456(m, z)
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
	B = Fn13194(m, l0, k)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn13167(m, l0, B)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	m.T0[E].(func(*base.Module, int32))(m, k)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn13195(m, l0, 1)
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
	Fn13168(m, K, l)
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
	Fn12202(m, N, 0, O, 12, g+136)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn13193(m *base.Module, l0 int32) int32 {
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
func Fn13215(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8773265
	Fn13163(m, l0, 13, 9313814, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, c+32)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8591548
	Fn13163(m, l0, 23, 9313814, c)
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
	Fn13167(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	s = *(*int32)(unsafe.Add(a, _consts[109]))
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
	Fn13167(m, l0, 0)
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
	Fn13167(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)+132))
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12202(m, v, 0, w, 12, g+136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13216(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8648452
	Fn13163(m, l0, 14, 9313814, c+16)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, c+32)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8591548
	Fn13163(m, l0, 23, 9313814, c)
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
	Fn13167(m, l0, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
c:
	s = *(*int32)(unsafe.Add(a, _consts[109]))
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
	Fn13167(m, l0, 0)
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
	Fn13167(m, l0, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)+132))
	w = *(*int32)(unsafe.Add(a, uint32(g)+128))
	Fn12202(m, v, 0, w, 12, g+136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn13221(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 8503715
	Fn13163(m, l0, 12, 9313814, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8813760
	Fn13163(m, l0, 11, 9313814, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	x = Fn13214(m, l0, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn13167(m, l0, x)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto d
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8591548
	Fn13163(m, l0, 23, 9313814, b+16)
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
	e = 9355702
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
	I = Fn13194(m, l0, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn13167(m, l0, I)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn13168(m, L, o)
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
func Fn13278(m *base.Module, l0 int32) int32 {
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
func Fn13483(m *base.Module, l0 int32) int32 {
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
	F = Fn13935(m, l0, -1)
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
	n = Fn14951(m)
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
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8987124, 5169, 8841504)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	q = 0
	Fn14961(m, 20, 144, q, q)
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
	j = Fn14951(m)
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
	V = Fn14208(m)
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
	X = Fn13485(m, l0, d+12, 9061)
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
func Fn13577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, d, l, n, o, b, p, q, r, e, s, t, u, v, w int32
	var x, y, f, z, A, B, C, D, E, F, G, H, g, I, J, K int32
	var L, N, O, P, Q, R, h, c, S, T, i, U, V, W, X, Y int32
	var Z, aa, ab, ac int32
	_, _, _, _, _, _ = n, t, A, J, V, ab
	if l1 == 0 {
		goto c
	}
	b = Fn14229(m, 23329300)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	v = Fn14237(m, b, 108, 3, l1)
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
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8987616, 424, 8830078)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 20, 124, g, g)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn14230(m, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	return 0
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8987616, 400, 8830078)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 20, 786690, d, d)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn14230(m, 0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return 0
	}
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8987616, 406, 8830078)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 20, 524295, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn14230(m, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8987616, 411, 8830078)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 20, 524290, f, f)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn14230(m, b)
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
	Y = Fn13573(m, X, c, l0)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	Fn15598(m, c)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	ab = Fn14230(m, b)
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
	Q = Fn16148(m, b, L, N, O, P)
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
	E = Fn16964(m, b, C, D)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = 524301
	c = E
	goto b
h:
	Fn14959(m)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	Fn14960(m, 8987616, 428, 8830078)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 20, h, i, i)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = Fn14230(m, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	return 0
}
func Fn13594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn13595(m, o, c)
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
	e = Fn15738(m, v, b+8)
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
	Fn13588(m, c)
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
func Fn13887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, t, g, d, u, v, b, h, e, f, i, c, j, w, x, k int32
	var y, l, z, A, n, B, o, C, D, E, p, F, q, G, H, r int32
	var I int32
	s = *(*int32)(unsafe.Add(a, uint32(l0)+464))
	if s != 0 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) < 2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	b = u<<8 | v
	if g-2 != b {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	h = 2
	e = d + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + b
	if uint32(b) < uint32(h) {
		goto b
	}
	f = e
	i = b
f:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if c != 0 {
		goto g
	}
h:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977694, 477, 8642527)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = 0
	Fn13931(m, l0, 50, 110, k, k)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
b:
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8977694, 468, 8642527)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	r = 0
	Fn13931(m, l0, 50, 110, r, r)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	return 0
c:
	return q
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if t != 0 {
		q = 1
		goto c
	}
	goto e
i:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+916))
	Fn15841(m, z, 8977694, 482)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+916)) = 0
	n = 0
	Fn15841(m, n, 8744584, 487)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+916)) = 0
	o = Fn15855(m, e, b, 8744584, 496)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+916)) = o
	if o != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977694, 487, 8642527)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn13931(m, l0, 80, 786691, p, p)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	q = n
	goto c
k:
	l = j - c
	if l != 0 {
		f = c + f + 1
		i = l
		goto f
	}
	goto i
g:
	j = i - 1
	if uint32(c) <= uint32(j) {
		goto k
	}
	goto h
a:
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = b
	return 1
}
func Fn13890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	Fn14960(m, 8977694, 585, 8551660)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	u = 0
	Fn13931(m, l0, 50, 110, u, u)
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
func Fn14277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	O = Fn14278(m, l0+4, q)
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
func Fn14995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, F, e, G, H, o, p, k, q, f, I, r, J, K, L int32
	var N, s, t, u, l, g, O, v, h, P, Q, R, w, x, i, y int32
	var n, z, j, S, A, T, U, V, B, W, C, D, E, X, Y, Z int32
	var d int32
	c = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l0 == c {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = F
d:
	if b == 0 {
		d = c
		goto a
	}
	if e == 0 {
		d = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = G & -16
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = H - o
	if 0 < p {
		goto e
	}
f:
	if l1 == 0 {
		d = c
		goto a
	}
	if l2 <= 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	u = b + 32
	l = l1
	g = l2
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = 8192
	if uint32(v) <= uint32(g) {
		goto h
	}
	h = g
i:
	P = Fn15064(m, O, u, b, l, h)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	if P == 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	i = g - h
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if x < y {
		goto k
	}
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	if 0 < i {
		l = l + h
		g = i
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	X = *(*int32)(unsafe.Add(a, uint32(E)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(E)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y | Z&15
	d = l2
a:
	return d
c:
	e = 0
	goto d
e:
	k = p
	q = o
m:
	f = Fn14242(m, e, q+(b+32), k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	if f <= 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = N + f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = k - f
	if 0 < t {
		k = t
		q = s
		goto m
	}
	goto f
b:
	return 0
n:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	J = *(*int32)(unsafe.Add(a, uint32(r)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	L = *(*int32)(unsafe.Add(a, uint32(r)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = K | L&15
	return f
h:
	h = v
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = R & -16
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	return w
k:
	n = y
	z = 0
o:
	j = Fn14242(m, e, z+u, n)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if j <= 0 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = W + j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	D = n - j
	if 0 < D {
		n = D
		z = C
		goto o
	}
	goto l
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	T = *(*int32)(unsafe.Add(a, uint32(A)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	V = *(*int32)(unsafe.Add(a, uint32(A)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = U | V&15
	if l2 == i {
		goto q
	}
	B = l2 - i
r:
	return B
q:
	B = j
	goto r
}
func Fn15221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, p, q, r, g, s, h, i, t, u, v, w, x, d int32
	var y, z, j, A, B, C, e, D, E, F, k, G, f, H, I, J int32
	var K, l, L, N, O, P, Q, R, S, T, U, V, W, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn14083(m)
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
	if t == 23381612 {
		goto d
	}
	w = Fn15204(m, i, h)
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
	e = Fn14034(m, C, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	f = Fn14143(m, e, b+12)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Fn14087(m, e)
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
	P = Fn16067(m, O)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	S = Fn14104(m, l0, P, 16, c, R, f)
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
	Fn15843(m, U, f, 8982155, 217)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
b:
	Fn14084(m, c)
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
	Fn14959(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14960(m, 8982155, 187, 8854551)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 5, 524301, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
d:
	u = Fn15206(m, i, h)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = u
	goto e
f:
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8982155, 193, 8854551)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = 0
	Fn14961(m, 5, 524301, j, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	Fn14960(m, 8982155, 202, 8854551)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 5, 106, k, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto b
h:
	Fn14959(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14960(m, 8982155, 211, 8854551)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 5, 106, l, l)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn15302(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = Fn15298(m, b+16, b+12, b+24)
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
	f = Fn14732(m, e, b+20)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f <= 0 {
		goto d
	}
	A = Fn16067(m, 408)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = Fn14104(m, l0, A, j, C, D, f)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		d = h
		goto b
	}
	Fn14959(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn14960(m, 8982176, 192, 8854517)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 16, 524301, k, k)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, J, f, 8982176, 193)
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
	Fn14084(m, L)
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
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8982176, 171, 8854517)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 16, 142, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = 0
	goto b
d:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8982176, 186, 8854517)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 16, 524304, i, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = z
	goto e
}
func Fn15355(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	R = 23415392
	au = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	av = int64(*(*uint32)(unsafe.Add(a, _consts[110])))
	x = au - av
	*(*uint32)(unsafe.Add(a, uint32(l0))) = uint32(x)
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[111])))
	y = aw + x>>(uint(b)%64) - ax
	*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(y)
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	az = int64(*(*uint32)(unsafe.Add(a, _consts[112])))
	z = ay + y>>(uint(b)%64) - az
	*(*uint32)(unsafe.Add(a, uint32(l0)+8)) = uint32(z)
	aA = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	aB = int64(*(*uint32)(unsafe.Add(a, _consts[113])))
	A = aA + z>>(uint(b)%64) - aB
	*(*uint32)(unsafe.Add(a, uint32(l0)+12)) = uint32(A)
	aC = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[114])))
	B = aC + A>>(uint(b)%64) - aD
	*(*uint32)(unsafe.Add(a, uint32(l0)+16)) = uint32(B)
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+20)))
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[115])))
	C = aE + B>>(uint(b)%64) - aF
	*(*uint32)(unsafe.Add(a, uint32(l0)+20)) = uint32(C)
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+24)))
	aH = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	D = aG + C>>(uint(b)%64) - aH
	*(*uint32)(unsafe.Add(a, uint32(l0)+24)) = uint32(D)
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+28)))
	aJ = int64(*(*uint32)(unsafe.Add(a, _consts[117])))
	E = aI + D>>(uint(b)%64) - aJ
	*(*uint32)(unsafe.Add(a, uint32(l0)+28)) = uint32(E)
	aK = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+32)))
	aL = int64(*(*uint32)(unsafe.Add(a, _consts[118])))
	F = aK + E>>(uint(b)%64) - aL
	*(*uint32)(unsafe.Add(a, uint32(l0)+32)) = uint32(F)
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+36)))
	aN = int64(*(*uint32)(unsafe.Add(a, _consts[119])))
	G = aM + F>>(uint(b)%64) - aN
	*(*uint32)(unsafe.Add(a, uint32(l0)+36)) = uint32(G)
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+40)))
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[120])))
	H = aO + G>>(uint(b)%64) - aP
	*(*uint32)(unsafe.Add(a, uint32(l0)+40)) = uint32(H)
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+44)))
	aR = int64(*(*uint32)(unsafe.Add(a, _consts[121])))
	I = aQ + H>>(uint(b)%64) - aR
	*(*uint32)(unsafe.Add(a, uint32(l0)+44)) = uint32(I)
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+48)))
	aT = int64(*(*uint32)(unsafe.Add(a, _consts[122])))
	J = aS + I>>(uint(b)%64) - aT
	*(*uint32)(unsafe.Add(a, uint32(l0)+48)) = uint32(J)
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+52)))
	aV = int64(*(*uint32)(unsafe.Add(a, _consts[123])))
	K = aU + J>>(uint(b)%64) - aV
	*(*uint32)(unsafe.Add(a, uint32(l0)+52)) = uint32(K)
	g = base.I32_wrap_i64(int64(uint64(w)>>(uint(b)%64))) + base.I32_wrap_i64(int64(uint64(K)>>(uint(b)%64)))
	c = 0
	L = 0
	for {
		d = l0 + c
		S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
		aW = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
		N = base.I64_extend_i32_u(S&g) + (L + aW)
		*(*uint32)(unsafe.Add(a, uint32(d))) = uint32(N)
		h = d + 4
		T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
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
func Fn15512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var u, b, g, v, h, w, n, o, p, i, x, j, y, z, c, d int32
	var q, A, f, B, e, r, C, s, D, k, E, F, G, H, l int32
	var I, J, K, L, N, O, t, P, Q int64
	u = m.G0
	b = u - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l4
	g = Fn15109(m, l5)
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
	p = 9355702
d:
	i = Fn15434(m, l8, 9190195, l9)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		l = h
		goto b
	}
	j = Fn15430(m, i)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15436(m, i)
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 8512440
	d = b + 12
	if l2|l3 != 0 {
		goto e
	}
	q = 9355702
f:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(d))) = 8473094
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 8599850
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
	C = Fn27955(m, g)
	a = m.M
	s = C
g:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(e))) = 8445505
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
	F = Fn15432(m, j, l7, l6, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Fn15431(m, j)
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
	w = Fn27955(m, l0)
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
func Fn15674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1130, 8404752)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 151, i, i)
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
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1124, 8404752)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 6, 786690, g, g)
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
	e = 9355702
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
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1150, 8404752)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	Fn14961(m, 6, 234, 8560408, b+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = f
	goto b
e:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1135, 8404752)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 6, 150, k, k)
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
	Fn14959(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn14960(m, 8984631, 1142, 8404752)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	Fn14961(m, 6, 237, 8560408, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	c = -2
	goto b
}
func Fn15915(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn14960(m, 8977195, 262, 8456834)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 15, 124, p, p)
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
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8977195, 156, 8607935)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 15, 126, o, o)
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
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8977195, 156, 8607935)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn14961(m, 15, 126, l, l)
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
func Fn16145(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn15417(m, l0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if i == 0 {
		c = 0
		goto b
	}
	I = Fn14102(m, i, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Fn14103(m, i)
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
	d = 23540240
i:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto j
	}
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8978481, 69, 8933866)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 13, 196, n, n)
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
	Fn15139(m, e)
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
	e = Fn15147(m, l0, 135, j, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		goto k
	}
	x = Fn15129(m, e, l1, b+12)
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
	Fn15139(m, e)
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
	Fn14959(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn14960(m, 8978481, 127, 8703711)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	p = 0
	Fn14961(m, 13, 167, p, p)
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
func Fn16253(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8984578, 116, 8617246)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	Fn14961(m, 55, 105, 8559845, b+32)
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
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8984578, 103, 8617246)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	Fn14961(m, 55, 105, 8559845, b)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		e = 0
		goto c
	}
a:
	return 0
f:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8984578, 109, 8617246)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	Fn14961(m, 55, 108, 8497541, b+16)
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
	E = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[124]))))
	j = base.B2i32(8&E != 0)
	goto h
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[124]))))
	o = base.B2i32(8&J != 0)
	goto k
}
func Fn16316(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, k, s, t, u, c, v, w, x, l, n, y, z, f, o int32
	var g, d, A, B, C, D, p, q, e, h, E, F, i, G, H, I int32
	var J, j int32
	r = m.G0
	b = r - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	s = Fn15656(m, l0, b+12)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s <= 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn15111(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c <= 0 {
		goto b
	}
	w = Fn16399(m, l0, b+8)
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
	y = Fn15658(m, l0, -1, 49648, 4103, 0, b+4)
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
	A = Fn15623(m, k)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A - c - 2
	C = Fn15585(m, k)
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
	i = Fn16315(m, E, F, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if i == 0 {
		goto l
	}
	H = Fn14092(m, i, 23544564, 0)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn16346(m, i)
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
func Fn16394(m *base.Module, l0 int32) int32 {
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
	b = Fn16444(m)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	if b != 0 {
		goto o
	}
p:
	c = Fn16444(m)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	if c != 0 {
		goto q
	}
r:
	d = Fn16444(m)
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
	Fn16393(m, l0, b, c, d)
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
	Fn16448(m, b)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	Fn16448(m, c)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	Fn16448(m, d)
	a = m.M
	eA = m.ExcPending
	if eA == 0 {
		return p
	}
a:
	return 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 10371
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 10371
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 10371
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
func Fn16794(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn27948(m, b, 9102907)
	a = m.M
	if h == 0 {
		goto b
	}
	i = Fn27948(m, b, 8779819)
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
	l = Fn27948(m, b, 9045347)
	a = m.M
	if l == 0 {
		goto b
	}
	n = Fn27948(m, b, 8537793)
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
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	Fn14960(m, 8980752, 291, 8704093)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	e = 0
	Fn14961(m, 34, 104, e, e)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 9155146
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = 9155195
	Fn14957(m, 4, c)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto d
	}
	f = e
	goto i
g:
	o = Fn27948(m, b, 9106000)
	a = m.M
	if o == 0 {
		goto c
	}
	p = Fn27948(m, b, 8799752)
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
func Fn17177(m *base.Module, l0 int32, l1 int32) {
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
		C = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(g)&15<<2)+uint32(_consts[125]))))
		d = c ^ C<<32
		if base.B2i32(e == -1) == 0 {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
			n = 15
			o = l1 + l&n<<4
			D = *(*int64)(unsafe.Add(a, uint32(o)+8))
			q = 4
			E = *(*int64)(unsafe.Add(a, uint32(o)))
			F = int64(*(*uint32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b)&n<<2)+uint32(_consts[125]))))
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
func Fn17539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	K = Fn17540(m, l0, l5)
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
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8979176, 680, 8426605)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 109, f, f)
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
	Fn14959(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Fn14960(m, 8979176, 178, 8716292)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 105, i, i)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	c = 0
	goto c
}
func Fn17595(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, d, b, h, e int32
	var c, i, j, k, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y int64
	f = Fn17588(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return 0
	}
	if f != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+232)))
		b = l0 + 232
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(b))) = 16842816
		*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+36)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
		if d != 0 {
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
		} else {
		}
		base.MemoryFill(m, l0 - -64, int32(0), int32(168))
		i = *(*int64)(unsafe.Add(a, _consts[126]))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = i
		j = *(*int64)(unsafe.Add(a, _consts[127]))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = j
		k = *(*int64)(unsafe.Add(a, _consts[128]))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k
		l = *(*int64)(unsafe.Add(a, _consts[129]))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
		n = *(*int64)(unsafe.Add(a, _consts[130]))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
		o = *(*int64)(unsafe.Add(a, _consts[131]))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
		p = *(*int64)(unsafe.Add(a, _consts[132]))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		q = *(*int64)(unsafe.Add(a, _consts[133]))
		*(*int64)(unsafe.Add(a, uint32(l0))) = q
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		*(*int32)(unsafe.Add(a, uint32(l0)+228)) = h
		r = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = r ^ 7640891576956012808
		s = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s ^ -4942790177534073029
		t = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t ^ 4354685564936845355
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u ^ -6534734903238641935
		v = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v ^ 5840696475078001361
		w = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = w ^ -7276294671716946913
		x = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = x ^ 2270897969802886507
		y = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+56)) = y ^ 6620516959819538809
		e = 1
	} else {
		e = 0
	}
	return e
}
func Fn17739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E int32
	if l1 == 0 {
		goto d
	}
	if l2 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 120 <= uint32(b) {
		goto b
	}
	return 0
c:
	return 1
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 120
	goto c
d:
	if l2 != 0 {
		goto a
	}
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 3564095757214632019
	c = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = k
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = p
	q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l1)+76)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l1)+80)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l1)+92)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(l1)+96)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	*(*int32)(unsafe.Add(a, uint32(l1)+108)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	*(*int32)(unsafe.Add(a, uint32(l1)+112)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	*(*int32)(unsafe.Add(a, uint32(l1)+116)) = E
	if l2 == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn18489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8982832, 446, 8777777)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 0
	Fn14961(m, 57, 128, g, g)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	b = g
	goto b
d:
	r = Fn18490(m, l0, l1, l2, l3)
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
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8982832, 547, 8777939)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 57, 106, f, f)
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
	e = Fn15838(m, d, 8982832, 552)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if e == 0 {
		b = k
		goto b
	}
	D = Fn18490(m, l0, e, c+12, d)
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
	K = Fn17092(m, l1, F, e, n, G, H, I, J, o)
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
	Fn15848(m, e, n, 8982832, 569)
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
	A = Fn14801(m, l)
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
func Fn18875(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn15841(m, D, 8975701, 217)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)+8))
	l = Fn15852(m, G, 8975701, 218)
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
	Fn15848(m, s, t, 8975701, 201)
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
	b = Fn15838(m, h, 8975701, 205)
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
	Fn14959(m)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn14960(m, 8975701, 198, 8994372)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524550, e, e)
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
	N = Fn17070(m, l0+16, J, K, L)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if N != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Fn14960(m, 8975701, 224, 8994372)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	n = 0
	Fn14961(m, 57, 524550, n, n)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	return 0
f:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8975701, 214, 8994372)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	k = 0
	Fn14961(m, 57, 524550, k, k)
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
func Fn18987(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = Fn27948(m, 8507795, C)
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
	at = Fn27948(m, 8507695, K)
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
	aB = Fn27948(m, 8772979, T)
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
	aH = Fn27948(m, 8397626, X)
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
	aK = Fn27948(m, 8445176, ac)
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
	aN = Fn15927(m, v, 9171314)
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
	Q = Fn14336(m, au)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if av == 1 {
		goto N
	}
O:
	ay = Fn16379(m, Q)
	a = m.M
	o = ay
m:
	az = Fn15909(m, O, o)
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
	ap = Fn14336(m, ao)
	a = m.M
	aq = Fn15909(m, i, ap)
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
	as = Fn27948(m, 8507695, G)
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
	R = Fn16461(m, aw)
	a = m.M
	if R <= 0 {
		o = P
		goto m
	}
	ax = Fn16404(m, Q)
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
	aD = Fn14336(m, aC)
	a = m.M
	aE = base.I32_div_s(aD+7, int32(8))
	aF = Fn15909(m, q, aE)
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
	aI = Fn15909(m, t, aa)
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
	aP = Fn27948(m, 8445159, ah)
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
	aR = *(*int32)(unsafe.Add(a, _consts[134]))
	a4 = *(*int64)(unsafe.Add(a, uint32(c)))
	a5 = *(*int64)(unsafe.Add(a, _consts[135]))
	a6 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	a7 = *(*int64)(unsafe.Add(a, _consts[136]))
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
		d = 23545632
		goto c
	}
	z = 0
af:
	if z == 0 {
		b = y
		goto a
	}
	aU = Fn15927(m, x, z)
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
	aM = *(*int32)(unsafe.Add(a, _consts[134]))
	a0 = *(*int64)(unsafe.Add(a, uint32(c)))
	a1 = *(*int64)(unsafe.Add(a, _consts[135]))
	a2 = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	a3 = *(*int64)(unsafe.Add(a, _consts[136]))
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
	aY = Fn16357(m, l0, 0, l1, 1)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto b
	}
	b = base.B2i32(aY != 0)
	goto a
f:
	al = 0
	aW = Fn16358(m, c, al, l1)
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
	d = 23545680
	goto c
ad:
	d = 23545672
	goto c
ab:
	d = 23545664
	goto c
aa:
	d = 23545656
	goto c
Z:
	d = 23545648
	goto c
ac:
	d = 23545640
	goto c
}
func Fn19014(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = Fn15926(m, e, c+t, 96, u)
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
	Fn14959(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn14960(m, 8964595, q, 8614343)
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
	f = 0
	goto c
k:
	B = Fn27948(m, 8933189, h+1)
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
	A = Fn27948(m, 8549525, h+1)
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
	Fn15841(m, I, 8976080, 408)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = Fn15852(m, K, 8976080, 409)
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
func Fn19063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	am = Fn15070(m, al, h, h, 23703536)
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
	at = Fn15072(m, as, l2)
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
	aw = Fn15070(m, av, 0, l1, 23703536)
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
	aA = Fn15104(m, az, e, 23703536, b)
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
	Fn15844(m, e, b)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto b
	}
	G = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	aM = Fn15070(m, aL, G, G, 23703536)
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
	K = Fn15070(m, ap, l3, J, J)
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
func Fn19315(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, q, d, f, r, g, c, s, t, u, h, v, e, w int32
	var x, y, z, i, j, A, k, B, l, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S int32
	var n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if p != 0 {
		goto c
	}
	b = Fn15855(m, l0, 364, 8983363, 664)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = n
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto d
	}
	g = 0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	c = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if c != 0 {
		goto f
	}
	h = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = h
	v = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if v != 0 {
		goto h
	}
i:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		goto j
	}
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if k == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	l = Fn15855(m, k, B, 8983363, 689)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l
	if l == 0 {
		goto b
	}
	return b
c:
	return 0
a:
	return 0
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+336))
	Fn15016(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+332))
	Fn15012(m, F)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn15841(m, H, 8983363, 647)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+344))
	Fn15841(m, J, 8983363, 648)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14757(m, L)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+352))
	Fn14337(m, O)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+356))
	Fn14337(m, Q)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn15841(m, b, 8983363, 652)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
d:
	f = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f + 1
	if base.B2i32(0 < f) == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = r
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if s == 0 {
		goto m
	}
n:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	h = u
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = t + 1
	goto n
h:
	e = Fn15015(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	y = Fn15030(m, e, x)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	goto i
j:
	j = Fn15852(m, i, 8983363, 686)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j == 0 {
		goto b
	}
	goto k
l:
	return b
}
func Fn19539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	K = Fn19539(m, l0, l1, l2, l3, k, l, b+-32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K == 0 {
		h = f
		goto b
	}
	N = Fn19539(m, l0, l1, l2, l3, k|1, l, c)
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
	Fn15844(m, b+-32, 32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Fn15844(m, c, 32)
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
	Fn15844(m, c, g)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		i = H
		goto c
	}
a:
	return 0
e:
	Fn15844(m, c, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	i = f
	goto c
}
func Fn19830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, b, g, r, s, c, t, u, v, w, x, y, z, A, B int32
	var C, D, E, F, G, h, i, j, H, I, f, d, e, k, J, K int32
	var L, N, O, l, n, o, P int32
	var Q, R int64
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto d
	}
	b = l0 + 56
	if l2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = r | 64
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	c = l0 + 72
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, b, c, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q + 1
	if uint32(l2) <= 65279 {
		goto e
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	y = x ^ -1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(y)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	A = z ^ 254
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	C = B ^ int32(uint32(l2)>>24)
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	E = D ^ int32(uint32(l2)>>16)
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(E)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	G = F ^ int32(uint32(l2)>>8)
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(G)
	h = 21
	i = 6
f:
	j = b + h
	H = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	I = H ^ l2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(I)
	f = l1
	d = l2 - 1
	e = i
g:
	k = c + e
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	L = J ^ K
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(L)
	if 14 < uint32(e) {
		goto c
	}
	if d == 0 {
		goto c
	}
	n = e + 1
h:
	o = 1
	f = f + o
	d = d - o
	e = n
	goto g
d:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	P = m.G0
	m.G0 = P + 32
	return 1
a:
	goto i
b:
	return 0
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	w = v ^ int32(uint32(l2)>>8)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	h = 17
	i = 2
	goto f
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, c, c, N)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R + 1
	l = 0
	if d == l {
		goto a
	}
	n = l
	goto h
}
func Fn20257(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn19866(m, d, l1, D)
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
	Fn19867(m, d, 9355080, 1)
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
	Fn19872(m, d, k, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn20308(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	j = 9138219
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	e = Fn20047(m, c, 9233126, b+32)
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
	z = Fn20047(m, c, 8578741, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 147959
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	k = 11
	Fn19851(m, k, 9005116, b)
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
	r = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = Fn20047(m, c, 8571138, b - -64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 147952
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8645452
	h = 11
	Fn19851(m, h, 9005116, b+48)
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
func Fn20425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[138]))))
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
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[138]))))
	if J&l != 0 {
		q = r
		k = k - l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	Fn20435(m, l0, e, c+8)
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
	Fn19857(m, d, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto b
e:
	z = Fn20442(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		e = z
		goto d
	}
a:
	return
f:
	C = Fn20508(m, d, b, l1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
	goto d
g:
	Fn20435(m, l0, e, l0+200)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn20606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, h, k, l, c, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, f, E, e, i, g, j int32
	_, _ = y, A
	d = l1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+146)))
	if h == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	Fn19859(m, k, h*5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if c == 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+356))
	if uint32(n) <= uint32(c) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+348))
	if uint32(o) <= uint32(c) {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if uint32(c) < uint32(q) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = c
a:
	*(*uint16)(unsafe.Add(a, uint32(l0)+144)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(l0)+146)) = uint16(d)
	f = Fn19876(m, b, base.I64_extend_i32_u(d*200))
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = f
	if d <= 0 {
		goto e
	}
	if f == 0 {
		goto e
	}
	e = f + 24
	i = d*5 + 1
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	*(*int32)(unsafe.Add(a, uint32(e-4))) = b
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(e-8))) = uint16(g)
	j = i - g
	if uint32(g) < uint32(j) {
		e = e + 40
		i = j
		goto g
	}
e:
	return
b:
	return
c:
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	if u != 0 {
		goto h
	}
i:
	C = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[C].(func(*base.Module, int32))(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+528))
	if s == 0 {
		goto c
	}
	Fn19856(m, b, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+344))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = c
	goto a
h:
	v = *(*int32)(unsafe.Add(a, _consts[141]))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = 25702016
	z = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = z - w
	A = 25702052
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = B - 1
	goto i
}
func Fn20643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, c, b, j, t, u, k, l, v, w, x, y, z, A, h int32
	var n, B, o, p, C, d, q, D, e, i, E, f, F, G, r int32
	_ = y
	g = 0
	s = m.G0
	c = s - 32
	m.G0 = c
	if l1 == g {
		h = g
		goto c
	}
	b = l1
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if j&532480 == 0 {
		goto d
	}
	if j&524288 != 0 {
		goto g
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u != 114 {
		goto d
	}
	k = b + 12
h:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l != 0 {
		b = l
		goto f
	}
	h = g
c:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if n == 0 {
		goto i
	}
	p = n - 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(p)
	C = *(*int32)(unsafe.Add(a, uint32(l0+p&255<<2)+136))
	d = C
j:
	q = Fn20600(m, l0, h, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if d == q {
		goto k
	}
	e = 0
	if d == e {
		f = e
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if 7 < uint32(i) {
		f = e
		goto b
	}
	E = i + 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(E)
	*(*int32)(unsafe.Add(a, uint32(l0+i<<2)+136)) = d
	f = e
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	r = q
l:
	m.G0 = c + 32
	return r
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	F = Fn20646(m, l0, b, -1)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	r = F
	goto l
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if v&128 == 0 {
		goto e
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if w == 176 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 14044
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 14045
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(x)
	y = Fn20461(m, c+4, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if A != 0 {
		goto m
	}
e:
	h = b
	goto c
d:
	goto n
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = t + 8
	goto h
a:
	return 0
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	o = B + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = o
	d = o
	goto j
k:
	f = d
	goto b
}
func Fn20650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, d, k, c, l, n, b, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, e, F, h, G, H, i, I, J int32
	var j, f, K, L int32
	_, _, _ = z, B, G
	g = l4
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn19876(m, k, base.I64_extend_i32_u(g<<2+28))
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
	G = Fn20477(m, d, h, l1, l2, l3, c, -16)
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
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	if v != 0 {
		goto m
	}
n:
	D = *(*int32)(unsafe.Add(a, _consts[140]))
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
	Fn19856(m, b, l5)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
m:
	w = *(*int32)(unsafe.Add(a, _consts[141]))
	x = m.T0[w].(func(*base.Module, int32) int32)(m, l5)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 25702016
	A = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = A - x
	B = 25702052
	C = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = C - 1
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
func Fn20870(m *base.Module, l0 int32) int32 {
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
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[144]))))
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
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(B&255)+uint32(_consts[138]))))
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
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el)+uint32(_consts[138]))))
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
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[138]))))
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
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+uint32(_consts[138]))))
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
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(d1)+uint32(_consts[144]))))
	if 2 < uint32(d2) {
		l = H
		goto e
	}
	as = d + 2
	c1 = 1
aJ:
	i = c1 + 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[144]))))
	if uint32(d3) < 3 {
		as = as + 1
		c1 = i
		goto aJ
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[138]))))
	if d4&70 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 60
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_wrap_i64(i)-1))))
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(d5)+uint32(_consts[145]))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[145]))))
	e8 = base.I64_rem_s(i^(e6*3^e7<<2), int64(127))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(e8))+uint32(_consts[146]))))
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
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[138]))))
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
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU)+uint32(_consts[138]))))
	if dV&8 == 0 {
		goto n
	}
	am = d + 3
	bh = 3
aX:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[138]))))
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
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF)+uint32(_consts[138]))))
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
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[138]))))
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
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[147]))))
	*(*int32)(unsafe.Add(a, uint32(b))) = eb
	goto v
aL:
	bZ = bY
br:
	N = bZ & 255
	e9 = int64(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[148]))))
	if i != e9 {
		goto k
	}
	at = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[149]))))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[150]))))
	if bX&223 != d6 {
		goto k
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[151]))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d7 != d8&223 {
		goto k
	}
	if i < 3 {
		goto B
	}
	c2 = i - 2
	au = d + 2
	av = at + 23762786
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[152]))))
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
	en = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[144]))))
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
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(G&255)+uint32(_consts[138]))))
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
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4)+uint32(_consts[138]))))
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
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(eZ)+uint32(_consts[138]))))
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
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(cz)+uint32(_consts[138]))))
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
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+uint32(_consts[144]))))
	if 2 < uint32(eL) {
		p = I
		goto f
	}
	aU = e + 2
	dr = 1
ch:
	j = dr + 1
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[144]))))
	if uint32(eM) < 3 {
		aU = aU + 1
		dr = j
		goto ch
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+uint32(_consts[138]))))
	if eN&70 != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 60
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(j)-1))))
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(eO)+uint32(_consts[145]))))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[145]))))
	fc = base.I64_rem_s(j^(fa*3^fb<<2), int64(127))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(fc))+uint32(_consts[146]))))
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
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[138]))))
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
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(eD)+uint32(_consts[138]))))
	if eE&8 == 0 {
		goto q
	}
	aO = e + 3
	bv = 3
cv:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[138]))))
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
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+uint32(_consts[138]))))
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
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[138]))))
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
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[147]))))
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	goto J
cj:
	cv = cu
cZ:
	T = cv & 255
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[148]))))
	if j != fd {
		goto l
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[149]))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[150]))))
	if ct&223 != eP {
		goto l
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+uint32(_consts[151]))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eQ != eR&223 {
		goto l
	}
	if j < 3 {
		goto P
	}
	ds = j - 2
	aW = e + 2
	aX = aV + 23762786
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
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[152]))))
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
func Fn20930(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	e = Fn20914(m, l0, p, h)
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
	g = Fn20376(m, e, l, b+1, l)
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
	Fn20387(m, l0, b, g)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
b:
	Fn20410(m, e)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto f
c:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+n))))
	Q = *(*int32)(unsafe.Add(a, uint32(P&15<<2)+uint32(_consts[153])))
	Fn19995(m, l0, Q, -1, 1, 0)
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
	t = Fn19870(m, c, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	f = Fn19881(m, 9062918, d)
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
	Fn19997(m, l0)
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
	y = Fn19921(m, x, f, -1, k, -1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[139]))
	if A != 0 {
		goto j
	}
k:
	I = *(*int32)(unsafe.Add(a, _consts[140]))
	m.T0[I].(func(*base.Module, int32))(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto b
j:
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 25702016
	F = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = F - C
	G = 25702052
	H = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = H - 1
	goto k
}
func Fn21140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	w = Fn19861(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 0 {
		goto c
	}
	e = Fn19865(m, v, c)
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
	Fn21135(m, l0, l1, b, 14185)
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
	Fn21135(m, l0, l1, l3, 14159)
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
	Fn21135(m, l0, l1, b, 14184)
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
func Fn21278(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, r, d, s, j, t, u, b, e, v, w, k, x, h, y int32
	var z, A, l, n, o, B, i, C, D, E, c, p, g int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(j) < uint32(t) {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if u&1 != 0 {
		goto c
	}
	return 0
a:
	return g
e:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(q) < uint32(r) {
		g = f
		goto a
	}
	goto f
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
i:
	g = c
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = d
	goto b
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b != 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if 4294967275 < uint32(o) {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, _consts[154]))
	i = m.T0[B].(func(*base.Module, int32, int32) int32)(m, 1, o+20)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto d
	}
	if i == 0 {
		g = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E + 1
	c = i
	goto b
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 4294967275 < uint32(k) {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, _consts[154]))
	h = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 1, k+20)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	if h == 0 {
		g = 0
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = h
	n = A
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + 1
	c = l
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w - 1
	l = e
	n = j
	goto n
m:
	return 0
d:
	return 0
k:
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	goto i
}
func Fn21495(m *base.Module, l0 int32, l1 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[ab].(func(*base.Module, int32))(m, aa)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[156]))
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
	c = Fn27895(m, l1, 8622652)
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
	ai = Fn27882(m, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if ai == 0 {
		g = x
		goto d
	}
	Fn27883(m, c)
	a = m.M
	g = x
d:
	if g < 0 {
		goto j
	}
	y = g
k:
	aj = Fn12035(m, y, b+24)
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
	A = Fn21414(m, b+8, c, b+7)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if A == 0 {
		goto o
	}
p:
	Fn21905(m, b+8)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Y = A
q:
	aF = Fn27885(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[106])) = 8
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
	ao = Fn27955(m, j)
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
	aB = Fn21496(m, l0, ax, ay, az, aA, 0)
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
func Fn21669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn21484(m, e, b+20, 4)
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
	C = *(*int32)(unsafe.Add(a, _consts[157]))
	if C <= 0 {
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	Fn21455(m, l1, 9246052, b)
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
	n = Fn21484(m, e, b+28, 4)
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
	Fn21483(m, e, b+20, 4)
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
	Fn21483(m, e, b+20, 4)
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
	B = *(*int32)(unsafe.Add(a, _consts[157]))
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
func Fn21775(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var t, B, C, D, E, F, h, G, H, d, I, i, j, J, K, k int64
	var u, v, L, l, w, n, e, o, x, y, p, q, z, N, r, O int64
	var A, P, f, Q, R, s, S, T, g, U, c int64
	var V, b, W, X int32
	t = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if V&1 != 0 {
		c = t
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		c = t
		goto a
	}
	b = l0 + 56
	C = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	if C == D {
		goto f
	}
g:
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	h = E - F
	if 9223372036853 < h {
		goto h
	}
	if h < -9223372036853 {
		goto i
	}
	G = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	H = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	d = G + h*1000000 - H
c:
	if d < 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	i = I + d
	j = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	if i < j {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	k = base.I64_div_s(i, j)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = i - k*j
	u = 9223372036854775807
	v = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	L = base.I64_div_s(u, k)
	if L < v {
		goto j
	}
	l = v * k
k:
	w = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	n = l + w
	if base.B2i32(w < 0)^base.B2i32(n < l) != 0 {
		goto l
	}
	e = n
m:
	o = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	if e < o {
		goto n
	}
	x = o
o:
	if o == 0 {
		goto p
	}
	y = x
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = y
b:
	p = 0
	q = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	if p < q {
		c = p
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	N = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	r = z - N
	if 0 <= q {
		f = r
		goto d
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	A = base.I64_div_s(q*-100, O)
	if A == 0 {
		f = r
		goto d
	}
	P = base.I64_div_s(A*z, int64(100))
	f = P + r
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(b)))
	s = Q - R
	if 9223372036853 < s {
		goto r
	}
	if s < -9223372036853 {
		goto s
	}
	S = int64(*(*int32)(unsafe.Add(a, uint32(l1)+8)))
	T = int64(*(*int32)(unsafe.Add(a, uint32(b)+8)))
	g = S + s*1000000 - T
e:
	if f <= g {
		c = p
		goto a
	}
	U = base.I64_div_u_s(f-g+999, int64(1000))
	c = U
a:
	return c
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if W == X {
		goto b
	}
	goto g
h:
	d = 9223372036854775807
	goto c
i:
	d = int64(-9223372036854775807 - 1)
	goto c
j:
	l = u
	goto k
l:
	e = n>>63 ^ int64(-9223372036854775807-1)
	goto m
n:
	x = e
	goto o
p:
	y = e
	goto q
r:
	g = 9223372036854775807
	goto e
s:
	g = int64(-9223372036854775807 - 1)
	goto e
}
func Fn21793(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[154]))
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
	L = *(*int32)(unsafe.Add(a, _consts[155]))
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
func Fn21814(m *base.Module, l0 int32) {
	a := m.M
	var k, d, l, e, n, o, p, q, f, r, s, t, u, v, w, g int32
	var b, x, y, z, A, B, C, h, i, c, D, E, F, G, H, I int32
	var j, J, K int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+1029))
	d = k & 134217728
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+277)))
	if l&128 != 0 {
		goto e
	}
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if f != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[158]))
	if t <= 0 {
		goto c
	}
g:
	Fn21456(m, l0, 8520572, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+279)))
	w = v & 223
	*(*uint8)(unsafe.Add(a, uint32(l0)+279)) = uint8(w)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if g == 0 {
		goto b
	}
	b = g
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	m.T0[z].(func(*base.Module, int32, int32))(m, l0, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+208))
	if h != 0 {
		b = h
		goto h
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if i != 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 0
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+204)))
	K = J & 254
	*(*uint8)(unsafe.Add(a, uint32(l0)+204)) = uint8(K)
	return
e:
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e != 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, _consts[158]))
	if p <= 0 {
		goto b
	}
k:
	Fn21456(m, l0, 8615613, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n <= 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[158]))
	if 0 < o {
		goto k
	}
	goto b
a:
	return
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if r <= 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[158]))
	if 0 < s {
		goto g
	}
	goto c
i:
	c = i
l:
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = D
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	m.T0[F].(func(*base.Module, int32, int32))(m, l0, c)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[H].(func(*base.Module, int32))(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if j != 0 {
		c = j
		goto l
	}
	goto d
	goto d
}
func Fn22064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[154]))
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
	u = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r << 24 >> 31 & 23808884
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
	x = *(*int32)(unsafe.Add(a, _consts[154]))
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
	j = Fn21302(m, c+16, 25519204, b)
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
	n = Fn22051(m, k+4, l2, l, L+352, c+16)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	if n == 0 {
		goto e
	}
	Fn21294(m, c+12, l1)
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
	z = *(*int32)(unsafe.Add(a, _consts[155]))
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
	D = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[D].(func(*base.Module, int32))(m, C)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Fn21272(m, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = *(*int32)(unsafe.Add(a, _consts[155]))
	m.T0[H].(func(*base.Module, int32))(m, G)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, _consts[155]))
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
func Fn22301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
			*(*int32)(unsafe.Add(a, uint32(x+12))) = 15010
		}
	}
	return
}
func Fn22418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, A, B, f, g, c, h, i, C, O, D, j, k, E, l, n int32
	var d, F, G, o, p, e, q, r, H, P, I, s, t, J, K, u int32
	var v, w, L, N, x, y, z int32
	b = 0
	if b < l2 {
		A = 32
		if A <= l2 {
			B = A
		} else {
			B = l2
		}
		f = b
		g = b
		c = b
		h = l1
		i = l4
		C = b
		for {
			O = *(*int32)(unsafe.Add(a, uint32(h)))
			D = int32(*(*int16)(unsafe.Add(a, uint32(l0+O<<1))))
			j = D >> 31
			k = int32(uint32(D^j-j) >> (uint(l3) % 32))
			if k != 0 {
				E = 1
				l = int32(int64((j+E)<<(uint(c)%32)) | int64(f))
				n = int32(int64(g) | int64(E<<(uint(c)%32)))
			} else {
				l = f
				n = g
			}
			*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(k)
			if k == 1 {
				d = c
			} else {
				d = C
			}
			F = c + 1
			if B != F {
				f = l
				g = n
				c = F
				h = h + 4
				i = i + 2
				C = d
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l5)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(l5))) = n
		G = 0
		if l2 < 33 {
			x = G
			y = 0
			z = d
		} else {
			o = G
			p = 0
			e = 32
			q = l4 - -64
			r = l1 + 128
			H = d
			for {
				P = *(*int32)(unsafe.Add(a, uint32(r)))
				I = int32(*(*int16)(unsafe.Add(a, uint32(l0+P<<1))))
				s = I >> 31
				t = int32(uint32(I^s-s) >> (uint(l3) % 32))
				if t != 0 {
					J = 1
					K = e - 32
					u = int32(int64(o) | int64(J<<(uint(K)%32)))
					v = int32(int64((s+J)<<(uint(K)%32)) | int64(p))
				} else {
					u = o
					v = p
				}
				*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(t)
				if t == 1 {
					w = e
				} else {
					w = H
				}
				L = e + 1
				if l2 != L {
					o = u
					p = v
					e = L
					q = q + 2
					r = r + 4
					H = w
					continue
				}
				break
				break
			}
			x = u
			y = v
			z = w
		}
	} else {
		N = 0
		*(*int32)(unsafe.Add(a, uint32(l5)+8)) = N
		*(*int32)(unsafe.Add(a, uint32(l5))) = N
		x = b
		y = b
		z = b
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = x
	return z
}
func Fn22495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
func Fn22711(m *base.Module, l0 int32) {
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
	b = Fn27977(m, 84)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 15417
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15418
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 15419
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 15420
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 15421
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 15422
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 15423
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 15424
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 15425
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15426
	*(*int32)(unsafe.Add(a, uint32(b))) = 15427
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 84
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	p = 9076967
	Fn27733(m)
	a = m.M
	S = Fn27947(m, p, 61)
	a = m.M
	if p == S {
		goto i
	}
	w = S - p
	as = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[160]))))
	if as != 0 {
		n = l
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[161]))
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
	at = Fn27958(m, p, y, w)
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
	av = Fn27955(m, c)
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
	az = Fn27919(m, i, 8988998, d)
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
func Fn23065(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) int32 {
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[162]))))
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
	Fn23063(m, l0, base.I32_trunc_sat_f64_s(l1), base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>63)), l2)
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
	Fn26629(m, l2)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23895680
	y = Fn23205(m, c+12)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+148)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23911364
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23908372
	f = c + 360
	z = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+10)) = uint8(z)
	n = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+8)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 23903124
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = 9355702
	Fn23566(m, d, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	Fn23587(m, B+752, b, l4)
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
	i = Fn23241(m, c+376, l3, l4)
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
	Fn23232(m, b, i)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn23242(m, i)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = 24307336
	J = Fn23228(m, b, c+376, l4)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn23760(m, b)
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
func Fn23316(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Q = int64(*(*int16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[163]))))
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
func Fn23432(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[164])))
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[165])))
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
	l = *(*int32)(unsafe.Add(a, uint32(f<<(uint(A)%32))+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l == 0 {
		goto f
	}
	Z = Fn27955(m, l)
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
	Fn24872(m, ad)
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
	Fn24872(m, b)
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
	Fn24872(m, T)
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
	Fn25407(m, aj)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn23520(m *base.Module, l0 int32, l1 int32) float64 {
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
	bU = *(*float64)(unsafe.Add(a, uint32(au<<(uint(ax)%32))+uint32(_consts[167])))
	bV = *(*float64)(unsafe.Add(a, uint32(av<<(uint(ax)%32))+uint32(_consts[167])))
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
	aW = Fn23522(m, b+24, l1, b+8)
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
	bH = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[168]))))
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bH
	bQ = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(aE))) = bQ
	bI = int32(*(*int16)(unsafe.Add(a, uint32(N)+uint32(_consts[170]))))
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
	bS = *(*float64)(unsafe.Add(a, uint32((F-l1)<<3)+uint32(_consts[167])))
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
	bT = *(*float64)(unsafe.Add(a, uint32(l1<<3)+uint32(_consts[167])))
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
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[171]))))
	a6 = a5 * (A & 4294967295)
	Z = 32
	a7 = 2147483648
	if 19-c < r {
		goto ak
	}
	a8 = Y
al:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[172]))))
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
func Fn23650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn26806(m, c, 8544432, l3)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = Fn26792(m, c, 8998727, c, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26792(m, c, 8525583, c, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch r {
	case 0:
		g = 9355702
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
	s = Fn26792(m, c, h, d, l3)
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
	x = Fn26792(m, d, 8879776, d, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn26792(m, d, 8615065, d, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	i = Fn26794(m, d, l2, b+300, l3)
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
	Fn26629(m, b+8)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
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
	P = Fn26647(m, b+8)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	Fn26767(m, d)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	Fn26767(m, c)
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
	v = Fn26792(m, c, 8454269, d, l3)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = i
	E = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn26639(m, b+8, 1, b+296, E)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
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
func Fn23714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, h, t, u, i, v, b, w, e, j, x, c, y, z, k, A int32
	var f, l, B, n, o, g, p, d, q, C, r, D int32
	var E int64
	_ = t
	s = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23910712
	h = 4
	t = Fn26640(m, l0+h, l1+h)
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
func Fn23778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, z, b, A, B, c, f, C, p, D, E, F, g, G, q, H int32
	var d, I, J, r, K, e, h, L, s, N, O, P, Q, i, R, t int32
	var S, u, T, U, V, W, X, j, Y, Z, aa, ab, k, v, w, x int32
	var y, l, ac, ad, n, ae, af int32
	_, _ = aa, ae
	o = 0
	z = m.G0
	b = z + -64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch B {
	case 0, 3:
		goto j
	case 1, 4:
		goto k
	case 2:
		p = o
		goto f
	case 5, 6:
		goto l
	case 7, 8:
		goto m
	default:
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	g = l0 + 264
	Fn23820(m, A, 1, p, D, E, F, 0, g)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	q = l0 + 8
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	d = Fn23493(m, g, l1, l2, q, H, l4)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch K {
	case 0, 3:
		goto o
	case 1, 4:
		goto p
	case 2:
		s = r
		goto g
	case 5, 6:
		goto q
	case 7, 8:
		goto r
	default:
	}
c:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto n
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f+c))))
	p = C
	goto f
m:
	if 4 <= uint32(c) {
		goto b
	}
	f = 23912432
	goto d
l:
	if 4 <= uint32(c) {
		goto b
	}
	f = 23912428
	goto d
k:
	if 4 <= uint32(c) {
		goto b
	}
	f = 23912424
	goto d
j:
	if 4 <= uint32(c) {
		goto b
	}
	f = 23912420
	goto d
a:
	return 0
s:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	Fn23820(m, J, r, s, N, O, P, 0, g)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	i = l3 + d
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	t = Fn23493(m, g, l1, i, q, R, l4)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+40))
	V = m.T0[U].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V == 0 {
		goto t
	}
	k = o
u:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	w = i + k
	x = l2 + d
	y = w - x
	l = 0
	if d <= l {
		n = l
		goto h
	}
	if y <= 0 {
		n = l
		goto h
	}
	ac = Fn23732(m, l1, x, 0, v, l4)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	n = ac
h:
	if t <= 0 {
		goto i
	}
	if y <= 0 {
		goto i
	}
	ae = Fn23732(m, l1, n+w, 1, v, l4)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
i:
	m.G0 = b - -64
	return t + d + k
g:
	goto s
e:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+e))))
	s = L
	goto g
r:
	if 4 <= uint32(e) {
		goto c
	}
	h = 23912432
	goto e
q:
	if 4 <= uint32(e) {
		goto c
	}
	h = 23912428
	goto e
p:
	if 4 <= uint32(e) {
		goto c
	}
	h = 23912424
	goto e
o:
	if 4 <= uint32(e) {
		goto c
	}
	h = 23912420
	goto e
t:
	X = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	j = 0
	Y = Fn23216(m, l1, l2+d, i, b, j, j, j, l4)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = Fn26647(m, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	k = Y
	goto u
}
func Fn24119(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 24307284
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = Fn23176(m, b, Z)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn23201(m, L, j, b+96, l5)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn23181(m, j)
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
	U = Fn26684(m, l2, S+l3, d, b+96, d, l)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	W = Fn26647(m, b+96)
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
	Fn24103(m, e, Y, l2, r+l3, l4, l5)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 24307284
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+36))
	aa = m.T0[v].(func(*base.Module, int32, float64) float64)(m, l0, base.F64_convert_i64_s(l1))
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = Fn23175(m, b, aa)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn23201(m, f, g, b+96, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn23181(m, g)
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
	E = Fn26684(m, l2, C+l3, c, b+96, c, i)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn26647(m, b+96)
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
func Fn24202(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	E = Fn26376(m, D, i)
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
	Fn26383(m, G, i, g, H)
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
func Fn24338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h = Fn24339(m, l0, A, l2, l3)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 8755849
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
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))))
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
	Fn26668(m, e, l, Z, ab)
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
	Fn26668(m, f, E, n, aj)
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
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))))
	an = int32(uint32(aJ)>>2) & 1
	goto z
A:
	Q = aK
	goto B
}
func Fn24421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, c, L, k, N, O, l, P, Q, R, S, u, T, U, V, W int32
	var b, X, n, Y, f, v, w, Z, x, o, y, p, e, z, A, aa int32
	var B, ab, d, C, D, E, g, ac, h, F, ad, q, i, r, G, H int32
	var I, j, ae, J, af, s, ag, ah, ai, aj, ak, al, am, t, an, ao int32
	var ap, aq int32
	_, _, _, _, _, _, _ = N, af, ag, aj, al, an, ap
	K = m.G0
	c = K - 160
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < L {
		goto f
	}
	if l2 < 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	if l == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+20))
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	if R <= l2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+192))
	T = *(*int32)(unsafe.Add(a, uint32(u)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+24))
	V = m.T0[U].(func(*base.Module, int32, int32) int32)(m, u, l2)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = V
	b = c + 96
	X = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	n = *(*int32)(unsafe.Add(a, uint32(c+92)))
	if n == 0 {
		goto g
	}
	f = Fn26892(m, n)
	a = m.M
	v = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if f <= 1023 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	w = v | -32
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
j:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	y = o >> 5
	if o < 0 {
		goto k
	}
	p = y
l:
	e = p + 1
	z = 0
	if 64 <= p {
		goto m
	}
	d = c + 16
	C = o
	D = y
	E = x
n:
	if C < 0 {
		goto o
	}
	g = D
p:
	ac = m.G0
	h = ac - 16
	m.G0 = h
	if e < 0 {
		goto d
	}
	if e != 0 {
		goto q
	}
	F = 1
r:
	if F == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if q < 0 {
		goto s
	}
	i = q >> 5
t:
	if z < i {
		goto u
	}
	r = i
v:
	G = i - r
	if g < G {
		goto w
	}
	H = G
x:
	I = 0
	if I <= g {
		goto y
	}
	j = I
z:
	if j <= e {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	af = Fn26907(m, d, e, j, h+12)
	a = m.M
d:
	m.G0 = h + 16
	s = 0
	ag = Fn25527(m, l0, d, s, s, s)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto a
	}
	if c+16 != d {
		goto C
	}
e:
	aj = Fn26647(m, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
c:
	m.G0 = c + 160
	return
f:
	k = 0
	N = Fn25527(m, l0, 9355702, k, k, k)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto c
	}
a:
	return
D:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	t = 0
	an = Fn25527(m, l0, 9355702, t, t, t)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	ap = Fn26647(m, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	al = Fn25525(m, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	goto c
g:
	Y = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Y)
	goto j
h:
	w = v&31 | f<<5
	goto i
k:
	p = x
	goto l
m:
	A = Fn25405(m, e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	if A == 0 {
		goto D
	}
	B = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = A
	C = B
	D = B >> 5
	E = ab
	goto n
o:
	g = E
	goto p
q:
	F = d
	goto r
s:
	i = ad
	goto t
u:
	r = z
	goto v
w:
	H = g
	goto x
y:
	j = H
	goto z
A:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q&2 != 0 {
		goto E
	}
	J = ae
F:
	Fn26399(m, r<<1+J, d, j)
	a = m.M
	goto B
E:
	J = c + 102
	goto F
C:
	Fn25407(m, d)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn24764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	d = Fn25405(m, 12)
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
	Fn27005(m, K, d, l3)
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
	p = Fn25405(m, 24)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if p == 0 {
		goto r
	}
	k = Fn26999(m, p, 16950, 0, l3)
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
func Fn24841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = Fn25326(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if g == 0 {
		goto g
	}
	j = Fn25405(m, 24)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j == 0 {
		goto h
	}
	d = Fn26999(m, j, 0, 16953, l2)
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
	b = Fn25405(m, 124)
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
	Fn24827(m, b)
	a = m.M
	P = m.ExcPending
	if P == 0 {
		f = 0
		goto b
	}
a:
	return 0
g:
	c = Fn25405(m, 124)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(c))) = 24328000
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(c))) = 23939856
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
	C = Fn27013(m, d, k)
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
	Fn27004(m, d, k, l2)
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 24307284
	*(*int32)(unsafe.Add(a, uint32(b))) = 24328000
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = 23939856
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
func Fn24974(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn25405(m, 80)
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
	f = Fn25405(m, d<<2)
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
	Fn25407(m, v)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 24307284
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if p != 0 {
		goto q
	}
	h = 9355702
r:
	e = Fn27955(m, h)
	a = m.M
	if e == 0 {
		goto s
	}
	Fn24872(m, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = Fn25405(m, e+1)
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
	F = Fn26653(m, b+16, l1+16)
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
	Fn24872(m, 0)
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
func Fn24986(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn25405(m, 8)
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
	h = Fn25405(m, c<<2)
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
	Fn25407(m, F)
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
func Fn25097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, f, g, y, z, h, A, i, j, B, C, D int32
	var E, F, k, G, l, n, H, I, J, o, p, K, L, N, q, O int32
	var r, s, P, Q, t, R, S, T, c, d, e, U, V, W, X int32
	_, _, _, _, _ = v, B, H, P, R
	u = m.G0
	b = u - 16
	m.G0 = b
	v = Fn26653(m, l3, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if f < 0 {
		goto d
	}
	g = f >> 5
e:
	if g == 0 {
		goto f
	}
g:
	D = 45
	*(*uint16)(unsafe.Add(a, uint32(b)+10)) = uint16(D)
	E = Fn26628(m, l3, b+10, 0, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	k = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if l < k {
		goto h
	}
	n = l >> 5
i:
	H = Fn26686(m, E, l1, k, n)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	o = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if o < 0 {
		goto j
	}
	p = o >> 5
k:
	if p != 0 {
		goto l
	}
m:
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(t)
	R = Fn26628(m, l3, b+14, t, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if c < 0 {
		goto n
	}
	d = c >> 5
o:
	e = d - 1
	if e != 0 {
		goto c
	}
	if c&1 == 0 {
		goto c
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if U&1 != 0 {
		goto p
	}
b:
	m.G0 = b + 16
	return
a:
	return
d:
	g = x
	goto e
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if y&1 != 0 {
		goto q
	}
r:
	h = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if i < h {
		goto s
	}
	j = i >> 5
t:
	B = Fn26644(m, l3, h, j, 23943282, 0, 3)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto g
q:
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(z)
	goto r
s:
	j = A
	goto t
h:
	n = G
	goto i
j:
	p = J
	goto k
l:
	K = 47
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(K)
	L = Fn26628(m, l3, b+12, 0, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 0
	O = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if r < q {
		goto u
	}
	s = r >> 5
v:
	P = Fn26686(m, L, l2, q, s)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto m
u:
	s = O
	goto v
c:
	if d == 0 {
		goto b
	}
	if d <= 1024 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e
	X = c | 65504
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(X)
	goto b
n:
	d = T
	goto o
p:
	V = 2
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(V)
	goto b
w:
	W = c&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(l3)+4)) = uint16(W)
	goto b
}
func Fn25397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	t = Fn25397(m, c, l1, b, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(c)+52))
	l = Fn25397(m, l0, v, w, l3)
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
	Fn25407(m, z)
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
	p = Fn27955(m, l1)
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
	B = Fn25396(m, l0, b+e+1, 0, l3)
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
func Fn25573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn26427(m, b+24, l1, b+8, l3)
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
	H = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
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
	N = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&536870908)+uint32(_consts[175])))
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
	P = Fn25400(m, l0, base.I32_extend8_s(w), l3)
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
	S = Fn25400(m, l0, base.I32_extend8_s(x), l3)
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
	*(*int32)(unsafe.Add(a, _consts[176])) = 23951268
	base.MemoryCopy(m, int32(25705948), int32(23951280), int32(88))
	I = int32(*(*uint8)(unsafe.Add(a, _consts[177])))
	if I != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[178]))
	if l == 0 {
		goto p
	}
	o = l
q:
	p = *(*int32)(unsafe.Add(a, _consts[179]))
	if p == 32 {
		goto r
	}
	q = o
	f = p
s:
	*(*int32)(unsafe.Add(a, _consts[179])) = f + 1
	r = q + f<<2
	*(*int32)(unsafe.Add(a, uint32(r+132))) = 0
	*(*int32)(unsafe.Add(a, uint32(r+4))) = 17537
d:
	L = 1
	*(*uint8)(unsafe.Add(a, _consts[174])) = uint8(L)
	goto f
p:
	n = 25709212
	*(*int32)(unsafe.Add(a, _consts[178])) = n
	o = n
	goto q
r:
	c = Fn27979(m, 260, 1)
	a = m.M
	if c == 0 {
		goto d
	}
	J = 25709200
	K = *(*int32)(unsafe.Add(a, _consts[178]))
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	*(*int32)(unsafe.Add(a, _consts[178])) = c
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
	Fn25407(m, V)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn26291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, c, w, x, d, y, z, g, A, k, l, B, n, o, h, p int32
	var q, b, C, e, D, i, j, r, s, f, t, u int32
	if 65536 <= l1 {
		goto d
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+200)))
	switch w {
	case 0:
		goto f
	case 1:
		goto g
	default:
		u = -1
	}
h:
	return u
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if q == 0 {
		goto i
	}
	b = 0
	C = m.G0
	e = C - 16
	m.G0 = e
	D = Fn26181(m, q, l1, b, b, b, b, e+12, l3, 1)
	a = m.M
	if D < 2 {
		f = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(uint32(i)>>24) & 31
	if 3 < uint32(j) {
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i & 16777215
	r = 0
	if i < r {
		goto j
	}
	s = r - j
k:
	f = s
b:
	m.G0 = e + 16
	t = f >> 31
	u = f ^ t - t
	goto h
d:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+201)))
	if v&1 == 0 {
		goto a
	}
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	k = 2
	l = 1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>10<<(uint(l)%32)))))
	n = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>(uint(k)%32))&252+B<<(uint(k)%32))))
	o = l1 & 15
	h = int32(*(*uint16)(unsafe.Add(a, uint32(A+n<<5&2097120+o<<(uint(l)%32)))))
	if int32(uint32(n)>>(uint(o)%32))&65536 == 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	if uint32(h) < 256 {
		goto n
	}
	p = 2
o:
	return p
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	d = 1
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+l1>>10<<(uint(d)%32)))))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(c+int32(uint32(l1)>>3)&126+y<<(uint(d)%32)))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(x+l1&15<<(uint(d)%32)+z<<(uint(d)%32)))))
	if l3 != 0 {
		goto p
	}
	if uint32(g&65535) < 3072 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g & 255
	return 1
p:
	if 2047 < uint32(g&65535) {
		goto q
	}
	goto a
l:
	if l3 != 0 {
		goto c
	}
	if uint32(l1-57344) < 6400 {
		goto c
	}
	if 131071 < uint32(l1-983040) {
		goto a
	}
c:
	if h == 0 {
		goto a
	}
	goto m
n:
	p = 1
	goto o
i:
	return 0
j:
	s = j
	goto k
}
func Fn26410(m *base.Module, l0 int32) int32 {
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
	A = int32(*(*int8)(unsafe.Add(b, uint32(int32(uint32(p)>>4))+uint32(_consts[181]))))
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
	z = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[180]))))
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
func Fn26577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, A, p, q, k, h, r, c, s, d, t, b, e, u, v, i int32
	var f, w, B, g, j, l, C, D, E, F, G, H, I, x, y, z int32
	var J, K, n int32
	_ = H
	o = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if A != 0 {
		goto h
	}
	J = Fn26578(m, l0, l1, l2)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto c
	}
	n = J
f:
	return n
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p <= 0 {
		n = l1
		goto f
	}
	q = p
	k = o
	h = o
i:
	r = 1
	c = h + r
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(s+h<<(uint(r)%32)))))
	if d&64512 != 55296 {
		b = d
		e = c
		goto d
	}
	if c == q {
		b = d
		e = c
		goto d
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s+c<<1))))
	if t&64512 != 56320 {
		b = d
		e = c
		goto d
	}
	b = d<<10 + t - 56613888
	e = h + 2
d:
	if l2 != 0 {
		goto j
	}
	u = 0
	if b < 32 {
		goto k
	}
	if uint32(b) < 127 {
		i = u
		goto e
	}
	if uint32(b) < 160 {
		goto l
	}
	if uint32(b) < 55296 {
		i = u
		goto e
	}
	v = 65534
	if b&v == v {
		goto m
	}
	if uint32(b) < 57344 {
		goto n
	}
	if uint32(b-64976) < 32 {
		i = 1
		goto e
	}
	i = base.B2i32(1114111 < uint32(b))
e:
	f = i
b:
	w = f
o:
	if w != 0 {
		goto p
	}
	H = Fn26658(m, l1, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	if b == 92 {
		goto q
	}
	x = 0
r:
	y = x
s:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e < z {
		q = z
		k = y
		h = e
		goto i
	}
	n = l1
	goto f
j:
	w = base.B2i32(uint32(b-127) < 4294967201)
	goto o
k:
	f = 1
	goto b
l:
	f = 1
	goto b
m:
	f = 1
	goto b
n:
	f = 1
	goto b
p:
	if k&-2147483647 != 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if g < 0 {
		goto t
	}
	j = g >> 5
u:
	l = j - 1
	if l != 0 {
		goto g
	}
	if g&1 == 0 {
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if C&1 != 0 {
		goto v
	}
a:
	Fn26962(m, l1, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	y = 0
	goto s
g:
	if j == 0 {
		goto a
	}
	if j <= 1024 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	F = g | 65504
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(F)
	goto a
t:
	j = B
	goto u
v:
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(D)
	goto a
w:
	E = g&31 | l<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(E)
	goto a
c:
	return 0
q:
	x = k + 1
	goto r
}
func Fn26667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var z, o, p, d, l, q, g, A, e, a, r, B, s, t, h, C int32
	var u, j, v, w, n, i, x, k, D, E, y, f, c int32
	z = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	o = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	p = base.I32_extend16_s(o)
	if p < 0 {
		goto d
	}
	d = p >> 5
e:
	if l1 < d {
		goto f
	}
	l = d
g:
	q = 0
	if q <= l1 {
		goto h
	}
	g = q
i:
	A = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if o&2 != 0 {
		goto j
	}
	e = A
k:
	if 0 < l2 {
		goto l
	}
	if l2 == 0 {
		c = g
		goto a
	}
	if g <= 0 {
		c = g
		goto a
	}
	n = 0 - l2
	i = l
m:
	x = 1
	k = i - x
	D = int32(*(*uint16)(unsafe.Add(b, uint32(e+k<<(uint(x)%32)))))
	if D&64512 != 56320 {
		goto n
	}
	if uint32(i) < 2 {
		f = k
		goto b
	}
	E = int32(*(*uint16)(unsafe.Add(b, uint32(e+i<<1-4))))
	if E&64512 == 55296 {
		goto o
	}
	y = k
p:
	f = y
b:
	if n < 2 {
		c = f
		goto a
	}
	if 0 < f {
		n = n - 1
		i = f
		goto m
	}
	c = f
a:
	return c
d:
	d = z
	goto e
f:
	l = l1
	goto g
h:
	g = l
	goto i
j:
	e = l0 + 6
	goto k
l:
	a = g
	r = l2 + 1
q:
	if a < d {
		goto r
	}
	if 0 <= d {
		c = a
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(b, uint32(e+a<<1))))
	if s == 0 {
		c = a
		goto a
	}
	t = s
s:
	h = a + 1
	if t&64512 != 55296 {
		j = h
		goto c
	}
	if h == d {
		j = h
		goto c
	}
	C = int32(*(*uint16)(unsafe.Add(b, uint32(e+h<<1))))
	if C&64512 == 56320 {
		goto t
	}
	u = h
u:
	j = u
c:
	v = 1
	w = r - v
	if v < w {
		a = j
		r = w
		goto q
	}
	c = j
	goto a
r:
	B = int32(*(*uint16)(unsafe.Add(b, uint32(e+a<<1))))
	t = B
	goto s
t:
	u = a + 2
	goto u
n:
	f = k
	goto b
o:
	y = i - 2
	goto p
}
func Fn26728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, o, f, g, h, p, i, j, q, r, k, s, c, l, t, n int32
	var u, v, w, x, y, b, z, d int32
	if 55296 <= uint32(l1) {
		goto c
	}
	c = 1
	l = int32(uint32(l1)>>4) & 268435454
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[182]))))
	n = l1 & 31
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<3+n<<(uint(c)%32))+uint32(_consts[182]))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[184]))))
	if v&c != 0 {
		d = c
		goto b
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l)+uint32(_consts[185]))))
	b = w<<2 + n
a:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[185]))))
	d = base.B2i32(z&31 == 9)
b:
	return d
d:
	if 1114111 < uint32(l1) {
		b = 4756
		goto a
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[186]))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+x<<1)+uint32(_consts[185]))))
	b = l1&31 + y<<2
	goto a
c:
	if uint32(l1) <= 65535 {
		goto e
	}
	if 1114111 < uint32(l1) {
		i = 6052
		goto f
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[183]))))
	f = o
	g = int32(uint32(l1)>>5) & 63
g:
	h = 1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g<<(uint(h)%32)+f<<(uint(h)%32))+uint32(_consts[182]))))
	i = l1&31 + p<<2
f:
	j = 1
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i<<(uint(j)%32))+uint32(_consts[182]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[184]))))
	if r&j != 0 {
		d = 1
		goto b
	}
	if 65535 < uint32(l1) {
		goto d
	}
	if uint32(l1) < 56320 {
		goto h
	}
	k = 0
i:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+k)+uint32(_consts[185]))))
	b = l1&31 + s<<2
	goto a
e:
	if uint32(l1) < 56320 {
		goto j
	}
	e = 0
k:
	f = int32(uint32(l1) >> 5)
	g = e
	goto g
j:
	e = 320
	goto k
h:
	k = 640
	goto i
}
func Fn26954(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var f, G, j, d, q, H, I, J, K, g, k, b, l, r, L, N int32
	var e, O, h, s, t, u, P, v, Q, w, x, n, o, p, c, y int32
	var R, S, z, A, B, C, D int32
	var i, E, F int64
	_, _ = J, R
	f = 0
	G = *(*int32)(unsafe.Add(a, uint32(l5)))
	if G <= f {
		goto e
	}
	D = f
f:
	return D
e:
	if l4 < 0 {
		goto c
	}
	if l2 < l1 {
		goto c
	}
	j = 0
	if base.B2i32(l3 == j)&base.B2i32(l4 != j) == j {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 1
	return 0
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	i = int64(*(*int32)(unsafe.Add(a, uint32(l0)+80)))
	if l1 < i {
		goto h
	}
	E = i
i:
	if 0 <= l1 {
		goto j
	}
	q = 0
k:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+64))
	J = m.T0[I].(func(*base.Module, int32, int32) int32)(m, d, q)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l2 < i {
		goto l
	}
	F = i
m:
	if 0 <= l2 {
		goto n
	}
	k = 0
o:
	if k <= g {
		goto p
	}
	b = f
	l = g
	r = g
q:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+24))
	e = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	if uint32(e) < 65536 {
		goto r
	}
	h = 2
s:
	s = h + b
	if s <= l4 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 15
	n = s
	o = l + h
	p = r
u:
	if o < k {
		b = n
		l = o
		r = p
		goto q
	}
	c = n
	y = p
v:
	R = Fn26953(m, l0, base.I64_extend_i32_s(y), 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto b
	}
	if l5 == 0 {
		goto a
	}
	if c < 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < z {
		goto a
	}
	if c < l4 {
		goto w
	}
	if l4 == c {
		goto x
	}
	B = 15
y:
	C = B
z:
	*(*int32)(unsafe.Add(a, uint32(l5))) = C
a:
	D = c
	goto f
h:
	E = l1
	goto i
j:
	q = base.I32_wrap_i64(E)
	goto k
b:
	return 0
l:
	F = l2
	goto m
n:
	k = base.I32_wrap_i64(F)
	goto o
p:
	c = f
	y = g
	goto v
d:
	x = l + h
	n = w
	o = x
	p = x
	goto u
r:
	h = 1
	goto s
t:
	if !(uint32(e) <= 65535) {
		u = l3 + b<<1
		P = int32(uint32(e)>>10) - 10304
		*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(P)
		v = 2
		Q = e&1023 | 56320
		*(*uint16)(unsafe.Add(a, uint32(u+v))) = uint16(Q)
		w = b + v
		goto d
	}
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(l3+b<<(uint(t)%32)))) = uint16(e)
	w = b + t
	goto d
w:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(l3+c<<1))) = uint16(A)
	if z == -124 {
		C = A
		goto z
	}
	goto a
x:
	B = -124
	goto y
}
func Fn27270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn27344(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, d, b, n, e, f, o, g, h, p, i, j, k, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = 22
	b = 1020
	n = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(d)%32))&b)+uint32(_consts[187])))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = 14
	o = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(f)%32))&b)+uint32(_consts[188])))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = 6
	p = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(h)%32))&b)+uint32(_consts[189])))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 255
	k = 2
	q = *(*int32)(unsafe.Add(a, uint32(i&j<<(uint(k)%32))+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l ^ (n ^ (o ^ (p ^ q)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(d)%32))&b)+uint32(_consts[187])))
	t = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(f)%32))&b)+uint32(_consts[188])))
	u = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(h)%32))&b)+uint32(_consts[189])))
	v = *(*int32)(unsafe.Add(a, uint32(g&j<<(uint(k)%32))+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r ^ (s ^ (t ^ (u ^ v)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(d)%32))&b)+uint32(_consts[187])))
	y = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(f)%32))&b)+uint32(_consts[188])))
	z = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(h)%32))&b)+uint32(_consts[189])))
	A = *(*int32)(unsafe.Add(a, uint32(e&j<<(uint(k)%32))+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w ^ (x ^ (y ^ (z ^ A)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	C = *(*int32)(unsafe.Add(a, uint32(int32(uint32(e)>>(uint(d)%32))&b)+uint32(_consts[187])))
	D = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>(uint(f)%32))&b)+uint32(_consts[188])))
	E = *(*int32)(unsafe.Add(a, uint32(int32(uint32(i)>>(uint(h)%32))&b)+uint32(_consts[189])))
	F = *(*int32)(unsafe.Add(a, uint32(c&j<<(uint(k)%32))+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B ^ (C ^ (D ^ (E ^ F)))
	return
}
func Fn27345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	e := m.M
	var ct, I, J, E, cu, K, cv, L, N, cw, O, P, cx, o, A, j int32
	var Z, a, aa, ab, f, ac, ad, s, ae, af, ag, ah, ai, aj, ak, al int32
	var am, t, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, cy, F, cz, Q, cA, R, cB, S int32
	var cC, p, B, k, aJ, b, aK, aL, g, aM, aN, u, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, v, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, cD, G, cE, T int32
	var cF, U, cG, V, cH, q, C, l, bj, c, bk, bl, h, bm, bn, w int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, x, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var cI, H, cJ, W, cK, X, cL, Y, cM, r, D, n, bT, d, bU, bV int32
	var i, bW, bX, y, bY, bZ, b0, b1, b2, b3, b4, b5, b6, z, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs int32
	ct = *(*int32)(unsafe.Add(e, uint32(l2)))
	I = *(*int32)(unsafe.Add(e, uint32(l1)+12))
	J = 8
	E = 255
	cu = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(I)>>(uint(J)%32))&E)+uint32(_consts[191]))))
	K = *(*int32)(unsafe.Add(e, uint32(l1)))
	cv = int32(*(*uint8)(unsafe.Add(e, uint32(K&E)+uint32(_consts[191]))))
	L = *(*int32)(unsafe.Add(e, uint32(l1)+8))
	N = 16
	cw = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(L)>>(uint(N)%32))&E)+uint32(_consts[191]))))
	O = *(*int32)(unsafe.Add(e, uint32(l1)+4))
	P = 24
	cx = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(O)>>(uint(P)%32)))+uint32(_consts[191]))))
	o = cu<<(uint(J)%32) | cv | cw<<(uint(N)%32) | cx<<(uint(P)%32)
	A = int32(uint32(o) >> (uint(P) % 32))
	j = 1
	Z = A << (uint(j) % 32)
	a = 27
	aa = Z ^ o>>31&a
	ab = aa ^ A
	f = 7
	ac = ab << (uint(j) % 32)
	ad = int32(uint32(base.I32_extend8_s(ab))>>(uint(f)%32))&a ^ ac
	s = int32(uint32(o) >> (uint(N) % 32))
	ae = s << (uint(j) % 32)
	af = int32(uint32(base.I32_extend8_s(s))>>(uint(f)%32))&a ^ ae
	ag = af << (uint(j) % 32)
	ah = ag ^ int32(uint32(base.I32_extend8_s(ae))>>(uint(f)%32))&a
	ai = ah ^ s
	aj = o << (uint(j) % 32)
	ak = aj ^ int32(uint32(base.I32_extend8_s(o))>>(uint(f)%32))&a
	al = ak << (uint(j) % 32)
	am = al ^ int32(uint32(base.I32_extend8_s(aj))>>(uint(f)%32))&a
	t = int32(uint32(o) >> (uint(J) % 32))
	an = t << (uint(j) % 32)
	ao = int32(uint32(base.I32_extend8_s(t))>>(uint(f)%32))&a ^ an
	ap = ao ^ t
	aq = ap << (uint(j) % 32)
	ar = int32(uint32(base.I32_extend8_s(ap))>>(uint(f)%32))&a ^ aq
	as = ar ^ t
	at = o ^ ak
	au = at << (uint(j) % 32)
	av = int32(uint32(base.I32_extend8_s(at))>>(uint(f)%32))&a ^ au
	aw = av ^ o
	ax = ao << (uint(j) % 32)
	ay = ax ^ int32(uint32(base.I32_extend8_s(an))>>(uint(f)%32))&a
	az = ay ^ t
	aA = s ^ af
	aB = aA << (uint(j) % 32)
	aC = int32(uint32(base.I32_extend8_s(aA))>>(uint(f)%32))&a ^ aB
	aD = aa << (uint(j) % 32)
	aE = aD ^ int32(uint32(base.I32_extend8_s(Z))>>(uint(f)%32))&a
	aF = A ^ aE
	aG = s ^ aC
	aH = o ^ am
	aI = A ^ ad
	*(*int32)(unsafe.Add(e, uint32(l0))) = ct ^ (((ad^ai)<<(uint(j)%32)^(int32(uint32(base.I32_extend8_s(ac))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(al))>>(uint(f)%32))&a^am<<(uint(j)%32)))^int32(uint32(base.I32_extend8_s(ai))>>(uint(f)%32))&a^as<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(as))>>(uint(f)%32))&a^o^A^s)&E<<(uint(J)%32) | ((aw^(az^aC))<<(uint(j)%32)^(int32(uint32(base.I32_extend8_s(aB))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(aD))>>(uint(f)%32))&a^aE<<(uint(j)%32)))^int32(uint32(base.I32_extend8_s(az))>>(uint(f)%32))&a^int32(uint32(base.I32_extend8_s(aw))>>(uint(f)%32))&a^A^s^t)&E | (int32(uint32(base.I32_extend8_s(ax))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(au))>>(uint(f)%32))&a^aF<<(uint(j)%32))^ay<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aF))>>(uint(f)%32))&a^(av^aG)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aG))>>(uint(f)%32))&a^o^A^t)&E<<(uint(N)%32) | (int32(uint32(base.I32_extend8_s(aq))>>(uint(f)%32))&a^(int32(uint32(base.I32_extend8_s(ag))>>(uint(f)%32))&a^(ah^aH)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aH))>>(uint(f)%32))&a)^(aI^ar)<<(uint(j)%32)^int32(uint32(base.I32_extend8_s(aI))>>(uint(f)%32))&a^o^s^t)<<(uint(P)%32))
	cy = *(*int32)(unsafe.Add(e, uint32(l2)+4))
	F = 255
	cz = int32(*(*uint8)(unsafe.Add(e, uint32(O&F)+uint32(_consts[191]))))
	Q = 8
	cA = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(K)>>(uint(Q)%32))&F)+uint32(_consts[191]))))
	R = 16
	cB = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(I)>>(uint(R)%32))&F)+uint32(_consts[191]))))
	S = 24
	cC = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(L)>>(uint(S)%32)))+uint32(_consts[191]))))
	p = cz | cA<<(uint(Q)%32) | cB<<(uint(R)%32) | cC<<(uint(S)%32)
	B = int32(uint32(p) >> (uint(S) % 32))
	k = 1
	aJ = B << (uint(k) % 32)
	b = 27
	aK = aJ ^ p>>31&b
	aL = aK ^ B
	g = 7
	aM = aL << (uint(k) % 32)
	aN = int32(uint32(base.I32_extend8_s(aL))>>(uint(g)%32))&b ^ aM
	u = int32(uint32(p) >> (uint(R) % 32))
	aO = u << (uint(k) % 32)
	aP = int32(uint32(base.I32_extend8_s(u))>>(uint(g)%32))&b ^ aO
	aQ = aP << (uint(k) % 32)
	aR = aQ ^ int32(uint32(base.I32_extend8_s(aO))>>(uint(g)%32))&b
	aS = aR ^ u
	aT = p << (uint(k) % 32)
	aU = aT ^ int32(uint32(base.I32_extend8_s(p))>>(uint(g)%32))&b
	aV = aU << (uint(k) % 32)
	aW = aV ^ int32(uint32(base.I32_extend8_s(aT))>>(uint(g)%32))&b
	v = int32(uint32(p) >> (uint(Q) % 32))
	aX = v << (uint(k) % 32)
	aY = int32(uint32(base.I32_extend8_s(v))>>(uint(g)%32))&b ^ aX
	aZ = aY ^ v
	a0 = aZ << (uint(k) % 32)
	a1 = int32(uint32(base.I32_extend8_s(aZ))>>(uint(g)%32))&b ^ a0
	a2 = a1 ^ v
	a3 = p ^ aU
	a4 = a3 << (uint(k) % 32)
	a5 = int32(uint32(base.I32_extend8_s(a3))>>(uint(g)%32))&b ^ a4
	a6 = a5 ^ p
	a7 = aY << (uint(k) % 32)
	a8 = a7 ^ int32(uint32(base.I32_extend8_s(aX))>>(uint(g)%32))&b
	a9 = a8 ^ v
	ba = u ^ aP
	bb = ba << (uint(k) % 32)
	bc = int32(uint32(base.I32_extend8_s(ba))>>(uint(g)%32))&b ^ bb
	bd = aK << (uint(k) % 32)
	be = bd ^ int32(uint32(base.I32_extend8_s(aJ))>>(uint(g)%32))&b
	bf = B ^ be
	bg = u ^ bc
	bh = p ^ aW
	bi = B ^ aN
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = cy ^ (((aN^aS)<<(uint(k)%32)^(int32(uint32(base.I32_extend8_s(aM))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(aV))>>(uint(g)%32))&b^aW<<(uint(k)%32)))^int32(uint32(base.I32_extend8_s(aS))>>(uint(g)%32))&b^a2<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(a2))>>(uint(g)%32))&b^p^B^u)&F<<(uint(Q)%32) | ((a6^(a9^bc))<<(uint(k)%32)^(int32(uint32(base.I32_extend8_s(bb))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(bd))>>(uint(g)%32))&b^be<<(uint(k)%32)))^int32(uint32(base.I32_extend8_s(a9))>>(uint(g)%32))&b^int32(uint32(base.I32_extend8_s(a6))>>(uint(g)%32))&b^B^u^v)&F | (int32(uint32(base.I32_extend8_s(a7))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(a4))>>(uint(g)%32))&b^bf<<(uint(k)%32))^a8<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bf))>>(uint(g)%32))&b^(a5^bg)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bg))>>(uint(g)%32))&b^p^B^v)&F<<(uint(R)%32) | (int32(uint32(base.I32_extend8_s(a0))>>(uint(g)%32))&b^(int32(uint32(base.I32_extend8_s(aQ))>>(uint(g)%32))&b^(aR^bh)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bh))>>(uint(g)%32))&b)^(bi^a1)<<(uint(k)%32)^int32(uint32(base.I32_extend8_s(bi))>>(uint(g)%32))&b^p^u^v)<<(uint(S)%32))
	cD = *(*int32)(unsafe.Add(e, uint32(l2)+8))
	G = 255
	cE = int32(*(*uint8)(unsafe.Add(e, uint32(L&G)+uint32(_consts[191]))))
	T = 8
	cF = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(O)>>(uint(T)%32))&G)+uint32(_consts[191]))))
	U = 16
	cG = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(K)>>(uint(U)%32))&G)+uint32(_consts[191]))))
	V = 24
	cH = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(I)>>(uint(V)%32)))+uint32(_consts[191]))))
	q = cE | cF<<(uint(T)%32) | cG<<(uint(U)%32) | cH<<(uint(V)%32)
	C = int32(uint32(q) >> (uint(V) % 32))
	l = 1
	bj = C << (uint(l) % 32)
	c = 27
	bk = bj ^ q>>31&c
	bl = bk ^ C
	h = 7
	bm = bl << (uint(l) % 32)
	bn = int32(uint32(base.I32_extend8_s(bl))>>(uint(h)%32))&c ^ bm
	w = int32(uint32(q) >> (uint(U) % 32))
	bo = w << (uint(l) % 32)
	bp = int32(uint32(base.I32_extend8_s(w))>>(uint(h)%32))&c ^ bo
	bq = bp << (uint(l) % 32)
	br = bq ^ int32(uint32(base.I32_extend8_s(bo))>>(uint(h)%32))&c
	bs = br ^ w
	bt = q << (uint(l) % 32)
	bu = bt ^ int32(uint32(base.I32_extend8_s(q))>>(uint(h)%32))&c
	bv = bu << (uint(l) % 32)
	bw = bv ^ int32(uint32(base.I32_extend8_s(bt))>>(uint(h)%32))&c
	x = int32(uint32(q) >> (uint(T) % 32))
	bx = x << (uint(l) % 32)
	by = int32(uint32(base.I32_extend8_s(x))>>(uint(h)%32))&c ^ bx
	bz = by ^ x
	bA = bz << (uint(l) % 32)
	bB = int32(uint32(base.I32_extend8_s(bz))>>(uint(h)%32))&c ^ bA
	bC = bB ^ x
	bD = q ^ bu
	bE = bD << (uint(l) % 32)
	bF = int32(uint32(base.I32_extend8_s(bD))>>(uint(h)%32))&c ^ bE
	bG = bF ^ q
	bH = by << (uint(l) % 32)
	bI = bH ^ int32(uint32(base.I32_extend8_s(bx))>>(uint(h)%32))&c
	bJ = bI ^ x
	bK = w ^ bp
	bL = bK << (uint(l) % 32)
	bM = int32(uint32(base.I32_extend8_s(bK))>>(uint(h)%32))&c ^ bL
	bN = bk << (uint(l) % 32)
	bO = bN ^ int32(uint32(base.I32_extend8_s(bj))>>(uint(h)%32))&c
	bP = C ^ bO
	bQ = w ^ bM
	bR = q ^ bw
	bS = C ^ bn
	*(*int32)(unsafe.Add(e, uint32(l0)+8)) = cD ^ (((bn^bs)<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(bm))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bv))>>(uint(h)%32))&c^bw<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(bs))>>(uint(h)%32))&c^bC<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bC))>>(uint(h)%32))&c^q^C^w)&G<<(uint(T)%32) | ((bG^(bJ^bM))<<(uint(l)%32)^(int32(uint32(base.I32_extend8_s(bL))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bN))>>(uint(h)%32))&c^bO<<(uint(l)%32)))^int32(uint32(base.I32_extend8_s(bJ))>>(uint(h)%32))&c^int32(uint32(base.I32_extend8_s(bG))>>(uint(h)%32))&c^C^w^x)&G | (int32(uint32(base.I32_extend8_s(bH))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bE))>>(uint(h)%32))&c^bP<<(uint(l)%32))^bI<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bP))>>(uint(h)%32))&c^(bF^bQ)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bQ))>>(uint(h)%32))&c^q^C^x)&G<<(uint(U)%32) | (int32(uint32(base.I32_extend8_s(bA))>>(uint(h)%32))&c^(int32(uint32(base.I32_extend8_s(bq))>>(uint(h)%32))&c^(br^bR)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bR))>>(uint(h)%32))&c)^(bS^bB)<<(uint(l)%32)^int32(uint32(base.I32_extend8_s(bS))>>(uint(h)%32))&c^q^w^x)<<(uint(V)%32))
	cI = *(*int32)(unsafe.Add(e, uint32(l2)+12))
	H = 255
	cJ = int32(*(*uint8)(unsafe.Add(e, uint32(I&H)+uint32(_consts[191]))))
	W = 8
	cK = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(L)>>(uint(W)%32))&H)+uint32(_consts[191]))))
	X = 16
	cL = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(O)>>(uint(X)%32))&H)+uint32(_consts[191]))))
	Y = 24
	cM = int32(*(*uint8)(unsafe.Add(e, uint32(int32(uint32(K)>>(uint(Y)%32)))+uint32(_consts[191]))))
	r = cJ | cK<<(uint(W)%32) | cL<<(uint(X)%32) | cM<<(uint(Y)%32)
	D = int32(uint32(r) >> (uint(Y) % 32))
	n = 1
	bT = D << (uint(n) % 32)
	d = 27
	bU = bT ^ r>>31&d
	bV = bU ^ D
	i = 7
	bW = bV << (uint(n) % 32)
	bX = int32(uint32(base.I32_extend8_s(bV))>>(uint(i)%32))&d ^ bW
	y = int32(uint32(r) >> (uint(X) % 32))
	bY = y << (uint(n) % 32)
	bZ = int32(uint32(base.I32_extend8_s(y))>>(uint(i)%32))&d ^ bY
	b0 = bZ << (uint(n) % 32)
	b1 = b0 ^ int32(uint32(base.I32_extend8_s(bY))>>(uint(i)%32))&d
	b2 = b1 ^ y
	b3 = r << (uint(n) % 32)
	b4 = b3 ^ int32(uint32(base.I32_extend8_s(r))>>(uint(i)%32))&d
	b5 = b4 << (uint(n) % 32)
	b6 = b5 ^ int32(uint32(base.I32_extend8_s(b3))>>(uint(i)%32))&d
	z = int32(uint32(r) >> (uint(W) % 32))
	b7 = z << (uint(n) % 32)
	b8 = int32(uint32(base.I32_extend8_s(z))>>(uint(i)%32))&d ^ b7
	b9 = b8 ^ z
	ca = b9 << (uint(n) % 32)
	cb = int32(uint32(base.I32_extend8_s(b9))>>(uint(i)%32))&d ^ ca
	cc = cb ^ z
	cd = r ^ b4
	ce = cd << (uint(n) % 32)
	cf = int32(uint32(base.I32_extend8_s(cd))>>(uint(i)%32))&d ^ ce
	cg = cf ^ r
	ch = b8 << (uint(n) % 32)
	ci = ch ^ int32(uint32(base.I32_extend8_s(b7))>>(uint(i)%32))&d
	cj = ci ^ z
	ck = y ^ bZ
	cl = ck << (uint(n) % 32)
	cm = int32(uint32(base.I32_extend8_s(ck))>>(uint(i)%32))&d ^ cl
	cn = bU << (uint(n) % 32)
	co = cn ^ int32(uint32(base.I32_extend8_s(bT))>>(uint(i)%32))&d
	cp = D ^ co
	cq = y ^ cm
	cr = r ^ b6
	cs = D ^ bX
	*(*int32)(unsafe.Add(e, uint32(l0)+12)) = cI ^ (((bX^b2)<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(bW))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(b5))>>(uint(i)%32))&d^b6<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(b2))>>(uint(i)%32))&d^cc<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cc))>>(uint(i)%32))&d^r^D^y)&H<<(uint(W)%32) | ((cg^(cj^cm))<<(uint(n)%32)^(int32(uint32(base.I32_extend8_s(cl))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(cn))>>(uint(i)%32))&d^co<<(uint(n)%32)))^int32(uint32(base.I32_extend8_s(cj))>>(uint(i)%32))&d^int32(uint32(base.I32_extend8_s(cg))>>(uint(i)%32))&d^D^y^z)&H | (int32(uint32(base.I32_extend8_s(ch))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(ce))>>(uint(i)%32))&d^cp<<(uint(n)%32))^ci<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cp))>>(uint(i)%32))&d^(cf^cq)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cq))>>(uint(i)%32))&d^r^D^z)&H<<(uint(X)%32) | (int32(uint32(base.I32_extend8_s(ca))>>(uint(i)%32))&d^(int32(uint32(base.I32_extend8_s(b0))>>(uint(i)%32))&d^(b1^cr)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cr))>>(uint(i)%32))&d)^(cs^cb)<<(uint(n)%32)^int32(uint32(base.I32_extend8_s(cs))>>(uint(i)%32))&d^r^y^z)<<(uint(Y)%32))
	return
}
func Fn27706(m *base.Module, l0 int32, l1 int64, l2 int32) {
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
func Fn27726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, g, h, e, r, i, s, f int32
	var c, t, u, v, w, j, d, k, l, n, o, p, x, y, z int64
	q = m.G0
	b = q + -64
	m.G0 = b
	g = -1
	h = Fn27718(m, l0, (l3^g)&1, l1, b)
	a = m.M
	if h != 0 {
		*(*int32)(unsafe.Add(a, _consts[106])) = h
		f = g
	} else {
		c = 0
		*(*int64)(unsafe.Add(a, uint32(l2)+24)) = c
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l2)+16)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l2))) = v
		*(*int64)(unsafe.Add(a, uint32(l2)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+56)) = c
		w = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = w
		*(*int64)(unsafe.Add(a, uint32(l2)+64)) = c
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+100)) = e
		*(*int32)(unsafe.Add(a, uint32(l2)+84)) = e
		j = *(*int64)(unsafe.Add(a, uint32(b)+56))
		d = 1000000000
		k = base.I64_div_u_s(j, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+104)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+48))
		n = base.I64_div_u_s(l, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+88)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		p = base.I64_div_u_s(o, d)
		*(*int64)(unsafe.Add(a, uint32(l2)+72)) = p
		x = o - p*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+80)) = uint32(x)
		y = l - n*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+96)) = uint32(y)
		z = j - k*d
		*(*uint32)(unsafe.Add(a, uint32(l2)+112)) = uint32(z)
		*(*int32)(unsafe.Add(a, uint32(l2)+140)) = e
		*(*int64)(unsafe.Add(a, uint32(l2)+132)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+124)) = c
		*(*int64)(unsafe.Add(a, uint32(l2)+116)) = c
		r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
		i = (r - 2) & 255
		if 5 < uint32(i) {
			f = e
		} else {
			s = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[192]))))
			*(*int32)(unsafe.Add(a, uint32(l2+24))) = s
			f = e
		}
	}
	m.G0 = b - -64
	return f
}
func Fn27882(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, z, A, i, j, B, k, b, l, o, p, f, q, r, d, s int32
	var n, t, c, C, e, u, D, E, F, G, v, H, I, w, J, K int32
	var g, x, h int32
	y = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	z = 25709512
	A = *(*int32)(unsafe.Add(a, _consts[193]))
	if A != z {
		goto e
	}
f:
	k = *(*int32)(unsafe.Add(a, _consts[194]))
	if y&-1073741825 == k {
		h = 0
		goto b
	}
	b = l0 + 68
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto g
	}
	o = k
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = 1
	if l == 0 {
		h = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = k | 1073741824
	if f != 0 {
		goto i
	}
	r = q
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if f == 0 {
		h = p
		goto b
	}
	d = f
k:
	if d&1073741824 == 0 {
		goto l
	}
	c = d
m:
	C = m.G0
	e = C - 16
	m.G0 = e
	u = -100
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	v = u + 4
	if v != 0 {
		u = v
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != c {
		goto a
	}
o:
	I = m.G0
	w = I - 16
	m.G0 = w
	if 0|b&3 != 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != J {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = 25709512
	*(*int32)(unsafe.Add(a, _consts[193])) = i
	*(*int32)(unsafe.Add(a, _consts[195])) = 0
	j = 8388608
	*(*int32)(unsafe.Add(a, _consts[196])) = j
	*(*int32)(unsafe.Add(a, _consts[197])) = j
	B = *(*int32)(unsafe.Add(a, _consts[198]))
	*(*int32)(unsafe.Add(a, _consts[199])) = B
	*(*int32)(unsafe.Add(a, _consts[200])) = j
	*(*int32)(unsafe.Add(a, _consts[201])) = i
	*(*int32)(unsafe.Add(a, _consts[202])) = i
	goto f
b:
	return h
g:
	o = l
	goto h
i:
	r = f
	goto j
p:
	h = 1
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto q
	}
	x = q
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if g != 0 {
		d = g
		goto k
	}
	goto p
l:
	s = d | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == n {
		goto s
	}
	t = n
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if d != n {
		goto d
	}
	c = s
	goto m
s:
	t = s
	goto t
a:
	m.G0 = e + 16
	goto d
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K == c {
		goto o
	}
	goto a
c:
	m.G0 = w + 16
	goto u
q:
	x = g
	goto r
}
func Fn27947(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var n, o, A, d, p, e, q, r, f, s, c, h, t, i, u, v int32
	var w, j, k, x, l, y, g, z, a int32
	n = l1 & 255
	if n != 0 {
		goto d
	}
	A = Fn27955(m, l0)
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
