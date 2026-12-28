//go:build !arm64 && !amd64

package p179

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p178"
	"math"
	"unsafe"
)

func Fn94(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, T, U, d, V, i, W, q, j, o, X, r, Y, Z, s, k int32
	var t, aa, f, g, u, ab, p, v, w, ac, x, ad, y, z, A, l int32
	var B, n, C, D, E, F, G, H, b, c, I, J, K, L, N, O int32
	var P, Q, ae, af, ag, h, ah, ai, aj, R, ak, al int32
	var S, am, an, ao, ap, aq, ar, as, at, au, av int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Fn9485(m, (T-int32(uint32(U^-1)>>30)&1)<<4 - -64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	i = d + 16
	Fn11593(m, i, e)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = q
	j = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if j == q {
		goto b
	}
	o = d + 48
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e)+19)))
	if X&2 == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if r == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+r)))
	s = Z
d:
	k = *(*int32)(unsafe.Add(a, uint32(s)))
	t = k + j<<4
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if aa != 1 {
		goto e
	}
	A = j & 3
	if A != 0 {
		goto f
	}
	G = o
	H = k
g:
	if uint32((j-1)&268435455) < 3 {
		goto b
	}
	b = G
	c = H
h:
	ao = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	I = 24
	aq = *(*int64)(unsafe.Add(a, uint32(c+I)))
	*(*int64)(unsafe.Add(a, uint32(b+I))) = aq
	J = 16
	ar = *(*int64)(unsafe.Add(a, uint32(c+J)))
	*(*int64)(unsafe.Add(a, uint32(b+J))) = ar
	K = 40
	as = *(*int64)(unsafe.Add(a, uint32(c+K)))
	*(*int64)(unsafe.Add(a, uint32(b+K))) = as
	L = 32
	at = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = at
	N = 48
	au = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = au
	O = 56
	av = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = av
	P = -64
	Q = c - P
	if Q != t {
		b = b - P
		c = Q
		goto h
	}
b:
	Fn11599(m, i, l0)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0-12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0-7))))
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(ag)
	h = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	if h != 0 {
		goto i
	}
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0-8))))
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(aj)
	R = *(*int32)(unsafe.Add(a, uint32(l0-16)))
	if R != 0 {
		goto k
	}
l:
	return i
a:
	return 0
c:
	s = e + 32
	goto d
e:
	f = o
	g = k
m:
	u = 4
	ab = *(*int32)(unsafe.Add(a, uint32(g+u)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(g+v)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = w
	*(*int32)(unsafe.Add(a, uint32(f+u))) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if w&65280 != 0 {
		goto n
	}
o:
	x = 12
	ad = *(*int32)(unsafe.Add(a, uint32(g+x)))
	*(*int32)(unsafe.Add(a, uint32(f+x))) = ad
	y = 16
	z = g + y
	if z != t {
		f = f + y
		g = z
		goto m
	}
	goto b
n:
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ac + 1
	goto o
f:
	l = o
	B = A
	n = k
p:
	am = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(l))) = an
	C = 16
	D = l + C
	E = n + C
	F = B - 1
	if F != 0 {
		l = D
		B = F
		n = E
		goto p
	}
	G = D
	H = E
	goto g
i:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ah&64 == 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	goto j
q:
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ai + 1
	goto r
k:
	ak = Fn325(m, R)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	goto l
}
func Fn261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, e, r, f, s, d, t, g, u, v, w, c, h, x, i int32
	var j, k, l, n, y, o, p, z int32
	q = m.G0
	b = q - 16
	m.G0 = b
	e = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != e {
		goto b
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto c
	}
	u = Fn9548(m, d, b+12, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		i = 9
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = w
e:
	if 0 <= c {
		goto f
	}
	h = 1
	Fn9533(m, h, 9211118, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = h
d:
	j = d
	k = i
	l = 1
g:
	n = 0
	Fn9525(m, k, l, n, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
f:
	o = 1000000000
	p = base.I32_div_u_s(c, o)
	Fn260(m, l1, p, c-p*o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		k = e
		l = 0
		goto g
	}
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = g
	goto e
}
func Fn262(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, e, r, f, s, d, t, g, u, v, w, c, h, x, i int32
	var j, k, l, n, y, o, p, z int32
	q = m.G0
	b = q - 16
	m.G0 = b
	e = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != e {
		goto b
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto c
	}
	u = Fn9548(m, d, b+12, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		i = 9
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = w
e:
	if 0 <= c {
		goto f
	}
	h = 1
	Fn9533(m, h, 9211118, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = h
d:
	j = d
	k = i
	l = 1
g:
	n = 0
	Fn9525(m, k, l, n, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
f:
	o = 1000000
	p = base.I32_div_u_s(c, o)
	Fn260(m, l1, p, (c-p*o)*1000)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		k = e
		l = 0
		goto g
	}
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = g
	goto e
}
func Fn263(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, e, r, f, s, d, t, g, u, v, w, c, h, x, i int32
	var j, k, l, n, y, o, p, z int32
	q = m.G0
	b = q - 16
	m.G0 = b
	e = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != e {
		goto b
	}
	d = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 4 {
		goto c
	}
	u = Fn9548(m, d, b+12, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		i = 9
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = w
e:
	if 0 <= c {
		goto f
	}
	h = 1
	Fn9533(m, h, 9211118, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = h
d:
	j = d
	k = i
	l = 1
g:
	n = 0
	Fn9525(m, k, l, n, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
h:
	m.G0 = b + 16
	return
f:
	o = 1000
	p = base.I32_div_u_s(c, o)
	Fn260(m, l1, p, (c-p*o)*1000000)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		k = e
		l = 0
		goto g
	}
a:
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	c = g
	goto e
}
func Fn378(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, n, e, o, f, g, p, h, i, j, k, q, r, s, t int32
	var u, v, l, w, b, x int32
	c = 0
	d = 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != d {
		goto d
	}
	f = l0 + 48
	g = 9
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if p == g {
		goto e
	}
	h = g
	i = f
	j = 14
	k = 1
f:
	Fn9525(m, h, k, 0, j, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
e:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn11503(m, f, 8435288, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	if u != 0 {
		goto g
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, _consts[3])) = w
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, _consts[4])) = b
	if l&65280 == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
b:
	return
d:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		h = d
		i = c
		j = c
		k = 0
		goto f
	}
a:
	return
g:
	Fn11796(m, 25526224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, i, j, k, d, l, e, n, o, p, f, g, q, r int32
	var s, t, u int32
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	j = Fn9560(m, i, 9051863, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	d = c - 72
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c-68)))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	f = 0
	g = Fn19908(m, o, p+16, f, f, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = 0
	Fn11869(m, e, 8915167, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	Fn692(m, d, g, 8580213, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn19864(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn723(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, c, e, q, r, f, s, d, g, h, t, u, v int32
	var w, i, x, j, y, z, k, A, l, B, C, D int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 12
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if q != 0 {
		goto d
	}
e:
	f = 0
	Fn11869(m, f, 8915167, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	Fn9523(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto b
	}
a:
	return
f:
	d = c - 16
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto g
	}
	u = Fn19907(m, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto b
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c-8))))
	if r != 0 {
		goto f
	}
	goto e
g:
	h = 0
	Fn11869(m, h, 8915007, h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
h:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i == 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	j = x
j:
	y = Fn20103(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	l = A
l:
	B = Fn19928(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn692(m, w, y, 8569948, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
i:
	j = 0
	goto j
k:
	l = 0
	goto l
}
func Fn1014(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, E, F, p, G, i, H, q, j, r, I, J, s, t, b, K int32
	var c, u, L, v, N, w, x, k, d, l, f, y, n, z, A, g int32
	var h, B, C, O, P, D, o int32
	if l0 != 0 {
		goto d
	}
e:
	i = 0
f:
	if i != 0 {
		goto g
	}
	q = 9068934
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	r = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if r == 0 {
		o = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+16))
	s = 0
	t = r
	b = J
h:
	if I&4 != 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = K
	u = b + 24
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if L == 0 {
		goto a
	}
	if c == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if N != 4 {
		goto a
	}
	w = 9004983
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if x == 0 {
		goto k
	}
	k = c + 17
	d = w
	l = 7
	f = x
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != y {
		g = d
		h = f
		goto b
	}
	if y == 0 {
		g = d
		h = f
		goto b
	}
	if l == 0 {
		g = d
		h = f
		goto b
	}
	n = 1
	z = d + n
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A != 0 {
		k = k + n
		d = z
		l = l - n
		f = A
		goto l
	}
	g = z
	h = 0
b:
	B = g
	C = h
m:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if C-O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(v)))
	if P == l0 {
		goto n
	}
a:
	D = t - 1
	if D != 0 {
		s = c
		t = D
		b = u
		goto h
	}
	o = q
c:
	return o
d:
	e = 23797136
o:
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if E != l0 {
		goto p
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	if F&1 == 0 {
		i = e
		goto f
	}
p:
	p = e + 16
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if G != 0 {
		e = p
		goto o
	}
	goto e
g:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	return H
n:
	o = c + 24
	goto c
i:
	c = s
	u = b + 16
	goto j
k:
	B = w
	C = 0
	goto m
}
func Fn1024(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, l, D, E, F int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[6]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, E+16, 0, d)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&1 != 0 {
		goto h
	}
	r = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto i
	}
	g = s
b:
	t = g
j:
	if t == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(k-52)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = B
	return
k:
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	l = C
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = z
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	return
}
func Fn1048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, w, c, x, d, b, y, h, e, z, o, A, i, j, p int32
	var q, r, f, s, g, t, B, k, u, C, D, l, E, F, G int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&1 != 0 {
		goto h
	}
	r = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto i
	}
	g = s
b:
	t = g
j:
	if t == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	k = B
c:
	u = 4
	C = *(*int32)(unsafe.Add(a, uint32(k-u)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	l = D
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = A
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, n, w, c, x, d, b, y, h, e, z, o, A, i, j, p int32
	var q, r, f, s, g, t, B, k, u, C, D, l, E, F, G int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if y == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if z&1 != 0 {
		goto h
	}
	r = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto i
	}
	g = s
b:
	t = g
j:
	if t == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	k = B
c:
	u = 4
	C = *(*int32)(unsafe.Add(a, uint32(k-u)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	l = D
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = A
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, Y, e, Z, E, l, aa, F, f, s, n, g, t, G, ab int32
	var ac, H, ad, h, I, u, J, v, w, K, ae, L, o, N, c, af int32
	var x, p, i, y, O, ag, ah, P, ai, j, Q, d, R, z, A, S int32
	var aj, T, q, ak, U, B, C, V, al, W, r, am, X, k, an int32
	b = 0
	if l0 == b {
		e = b
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D == 0 {
		e = b
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	e = Y
i:
	if e == 0 {
		goto k
	}
	if e == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E == 0 {
		goto j
	}
	l = E
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aa == 1 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if F != 0 {
		l = F
		goto l
	}
j:
	f = 0
n:
	if f == 0 {
		k = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	n = 0
	g = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if g == n {
		h = n
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if s == t {
		goto o
	}
	if t&1 != 0 {
		goto p
	}
	G = t
q:
	if G != 0 {
		h = n
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = Fn12625(m, ab, s)
	a = m.M
	if ac == 0 {
		h = n
		goto b
	}
	H = 1
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if ad != 0 {
		h = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	h = H
b:
	I = h
r:
	if I == 0 {
		k = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	J = 8708661
	if u == J {
		goto s
	}
	if u == 0 {
		goto t
	}
	v = u
	w = J
u:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K != ae {
		goto v
	}
	L = 1
	if K != 0 {
		v = v + L
		w = w + L
		goto u
	}
	o = 1
d:
	if o == 0 {
		k = b
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		k = b
		goto a
	}
	c = N
w:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if af != 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	p = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if i == p {
		j = p
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if x == y {
		goto x
	}
	if y&1 != 0 {
		goto y
	}
	O = y
z:
	if O != 0 {
		j = p
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ah = Fn12625(m, ag, x)
	a = m.M
	if ah == 0 {
		j = p
		goto c
	}
	P = 1
	ai = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ai != 0 {
		j = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	j = P
c:
	Q = j
A:
	if Q == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = 8411934
	if d == R {
		goto B
	}
	if d == 0 {
		goto C
	}
	z = d
	A = R
D:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if S != aj {
		goto E
	}
	T = 1
	if S != 0 {
		z = z + T
		A = A + T
		goto D
	}
	q = 1
f:
	if q != 0 {
		goto F
	}
	U = 8481060
	if d == U {
		goto G
	}
	if d == 0 {
		goto H
	}
	B = d
	C = U
I:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if V != al {
		goto J
	}
	W = 1
	if V != 0 {
		B = B + W
		C = C + W
		goto I
	}
	r = 1
g:
	if r == 0 {
		goto e
	}
	Fn1539(m, c, l1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	return 0
k:
	Fn1201(m, 11, 1)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return -1
	}
h:
	return 0
a:
	Fn1539(m, k, l1, l0)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto h
	}
	return 0
m:
	f = l
	goto n
o:
	I = 1
	goto r
p:
	G = 0
	goto q
s:
	o = 1
	goto d
t:
	o = 0
	goto d
v:
	o = 0
	goto d
K:
	k = 0
	goto a
e:
	X = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if X != 0 {
		c = X
		goto w
	}
	goto K
x:
	Q = 1
	goto A
y:
	O = 0
	goto z
B:
	q = 1
	goto f
C:
	q = 0
	goto f
E:
	q = 0
	goto f
F:
	Fn1539(m, c, l1, l0)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto h
	}
	return 0
G:
	r = 1
	goto g
H:
	r = 0
	goto g
J:
	r = 0
	goto g
}
func Fn1380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, l, b, n, h, i, f, o, c, d, p, j, k int32
	e = 0
	if l0 == e {
		b = e
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		b = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	b = l
b:
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 18 < uint32(h) {
		goto a
	}
	if int32(1)<<(uint(h)%32)&262150 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if i == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if f != 0 {
		goto d
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	return 0
c:
	Fn1201(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -1
	}
e:
	return 0
d:
	c = Fn27955(m, f)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	j = d + 16
	if c != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(k)
	return k
f:
	base.MemoryCopy(m, j, f, c)
	goto g
}
func Fn1388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, t, b, u, v, h, w, n, c, i, o, x, d, y, z int32
	var p, f, j, q, A, e, B, C, r, s, k int32
	g = 0
	if l0 == g {
		b = g
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
		b = g
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b = t
a:
	if b != 0 {
		goto h
	}
i:
	h = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w != h {
		k = h
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if n == 0 {
		k = h
		goto b
	}
	c = n
j:
	i = 0
	if c == i {
		d = i
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		d = i
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = x
c:
	if d == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = z + 1
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p != 0 {
		goto k
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s != 0 {
		c = s
		goto j
	}
	k = 1
b:
	return k
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = v + 1
		goto i
	}
	return 0
k:
	f = p
l:
	j = 0
	if f == j {
		e = j
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		e = j
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(q)+8))
	e = A
f:
	if e == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if B != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = C + 1
g:
	r = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if r != 0 {
		f = r
		goto l
	}
	goto e
	goto e
}
func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, c, h, i, p, b, q, j, r, k, d, s, l, n, t int32
	var f, u, v, w, x, g, y, z, A, B int32
	e = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == e {
		b = e
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		b = e
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	b = p
b:
	if l1 < 0 {
		goto c
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn1453(m, c+4, l0, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j != 0 {
		f = j
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch r - 9 {
	case 0, 4:
		goto f
	default:
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = Fn1543(m, b, f, u, v, w, c+12, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if g != 0 {
		goto g
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
h:
	m.G0 = c + 16
	return
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn1506(m, g, l2, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn1454(m, l0, g, l1, l2)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		goto h
	}
a:
	return
f:
	if b == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto e
	}
	d = k
i:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 1 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != 0 {
		d = l
		goto i
	}
e:
	n = 0
k:
	f = n
	goto d
j:
	n = d
	goto k
}
func Fn1508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, d, h, b, i, f, k, l, c, n, o, p, q, j, r, g int32
	var s, t, u, v, w, x int32
	var y int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if h != 0 {
		goto d
	}
	b = 9908232
e:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i == 0 {
		goto f
	}
	c = i
g:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	*(*uint8)(unsafe.Add(a, uint32(c)+6)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(b)+7))
	*(*int32)(unsafe.Add(a, uint32(c)+7)) = p
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto h
	}
c:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(w)
	x = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x
b:
	return
d:
	b = h
	goto e
f:
	f = Fn9458(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[11]))
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
		y = *(*int64)(unsafe.Add(a, _consts[12]))
		*(*int64)(unsafe.Add(a, uint32(f))) = y
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
		c = f
		goto g
	}
a:
	return
h:
	j = Fn9462(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	g = 0
	Fn11252(m, j, g, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn11320(m, t, u, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1619(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, c, p, b, q, h, i, r, d, j, s, t, u, k int32
	var l, v, w, n, x, o, y, z, A int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if f != 0 {
		goto c
	}
	o = e
d:
	Fn11312(m, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9438(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c = g
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if p == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	h = q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if i != 0 {
		goto f
	}
g:
	Fn11312(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	n = c + 24
	if n != g+f*24 {
		c = n
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = x
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = r
	j = i << 4
h:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if s == 13 {
		goto i
	}
j:
	k = 16
	l = j - k
	if l != 0 {
		d = d + k
		j = l
		goto h
	}
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9438(m, t)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto j
	}
a:
	return
}
func Fn1716(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, b, e, i, p, j, k, q, r, s, c, f, l, t int32
	var n, o, u, v, w int32
	if l0 != 0 {
		goto e
	}
f:
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l0 != g {
		goto g
	}
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c != 0 {
		goto i
	}
j:
	Fn9438(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto f
g:
	d = g
k:
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b != 0 {
		goto l
	}
m:
	Fn9438(m, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if h != l0 {
		d = h
		goto k
	}
	goto h
l:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 9935896 {
		goto b
	}
	if e == 0 {
		goto n
	}
	k = e
o:
	Fn9438(m, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn9438(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto m
n:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i != 0 {
		goto p
	}
q:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == 0 {
		goto b
	}
	k = j
	goto o
p:
	Fn9438(m, i)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto q
	}
a:
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 9935896 {
		goto c
	}
	if f == 0 {
		goto r
	}
	o = f
s:
	Fn9438(m, o)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	Fn9438(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto j
r:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto t
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n == 0 {
		goto c
	}
	o = n
	goto s
t:
	Fn9438(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k int32
	var c int64
	_ = i
	d = m.G0
	b = d - 256
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f != 0 {
		goto c
	}
	if l1&256 == 0 {
		goto a
	}
	Fn11796(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
a:
	m.G0 = b + 256
	return 0
c:
	base.MemoryFill(m, b, int32(0), int32(256))
	Fn1817(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if l1&64 != 0 {
		goto d
	}
e:
	if l1&16 != 0 {
		goto f
	}
g:
	if l1&32 != 0 {
		goto h
	}
i:
	i = Fn1818(m, l0, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		goto a
	}
b:
	return 0
d:
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+38)) = uint8(h)
	goto e
f:
	c = 72340172838076673
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	goto g
h:
	base.MemoryFill(m, b+127, int32(1), int32(129))
	goto i
}
func Fn1924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, D, l, E, F, G int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&1 != 0 {
		goto h
	}
	r = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto i
	}
	g = s
b:
	t = g
j:
	if t == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(k-8)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	l = D
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = z
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1943(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, D, l, E, F, G int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&1 != 0 {
		goto h
	}
	r = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto i
	}
	g = s
b:
	t = g
j:
	if t == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(k-8)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	l = D
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = z
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1944(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, D, l, E, F, G int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&1 != 0 {
		goto h
	}
	r = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto i
	}
	g = s
b:
	t = g
j:
	if t == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(k-8)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	l = D
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = z
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1970(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, D, l, E, F, G int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[13]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if x == 8 {
		goto e
	}
	l = b
f:
	if l == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Fn9525(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9524(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	w = m.ExcPending
	if w == 0 {
		return
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		k = h
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if e == b {
		k = h
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if y&1 != 0 {
		goto h
	}
	r = e
i:
	f = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(f == b)
	if f == b {
		g = s
		goto b
	}
	if f != 0 {
		r = f
		goto i
	}
	g = s
b:
	t = g
j:
	if t == 0 {
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	k = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(k-8)))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[13]))
	l = D
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)+272))
	if o == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+288))
	i = z
	j = o - 1
m:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	q = base.B2i32(p == b)
	if p == b {
		g = q
		goto b
	}
	if j != 0 {
		i = i + 4
		j = j - 1
		goto m
	}
	g = q
	goto b
l:
	t = 0
	goto j
g:
	Fn9525(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bg, bU, bV, b6, aC, V, b, bh, bi, bj, bk, bW, o, aD, W, h int32
	var X, bl, aE, Y, j, Z, aF, aa, ab, bm, bn, bo, bp, ac, ad, ae int32
	var af, bq, br, bs, bt, ag, ah, ai, aj, bu, bv, bw, ak, p, q, c int32
	var r, aG, s, k, t, aH, u, v, w, x, y, z, A, B, C, D int32
	var al, bx, by, bX, d, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, bz, bY, aW, e, bA, bB, bC, bD, bZ, E, aX, am, i int32
	var an, bE, aY, ao, l, ap, aZ, aq, ar, bF, bG, bH, bI, as, at, au int32
	var av, bJ, bK, bL, bM, aw, ax, ay, az, bN, bO, bP, aA, F, G, f int32
	var H, a0, I, n, J, a1, K, L, N, O, P, Q, R, S, T, U int32
	var aB, bQ, bR, b0, g, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bS, b1, b2, b3, b4, bT, b5 int32
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bU = 3
	bV = bg + l2<<(uint(bU)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bV
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b6 + base.B2i32(uint32(bV) < uint32(bg)) + int32(uint32(l2)>>29)
	aC = int32(uint32(bg)>>(uint(bU)%32)) & 63
	V = 64 - aC
	if uint32(V) <= uint32(l2) {
		b = l0 + 24
		if V != 0 {
			base.MemoryCopy(m, b+aC, l1, V)
		} else {
		}
		bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
		bi = *(*int32)(unsafe.Add(a, uint32(b)+4))
		bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bk = *(*int32)(unsafe.Add(a, uint32(b)))
		bW = *(*int32)(unsafe.Add(a, uint32(l0)))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		aD = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		h = 3
		X = base.I32_rotl(bk+bW+(o&(aD^W)^aD), h)
		bl = *(*int32)(unsafe.Add(a, uint32(b)+16))
		aE = 7
		Y = base.I32_rotl(aD+bi+(X&(o^W)^W), aE)
		j = 11
		Z = base.I32_rotl(W+bj+(Y&(X^o)^o), j)
		aF = 19
		aa = base.I32_rotl(o+bh+(Z&(X^Y)^X), aF)
		ab = base.I32_rotl(X+bl+(aa&(Y^Z)^Y), h)
		bm = *(*int32)(unsafe.Add(a, uint32(b)+32))
		bn = *(*int32)(unsafe.Add(a, uint32(b)+28))
		bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
		bp = *(*int32)(unsafe.Add(a, uint32(b)+20))
		ac = base.I32_rotl(Y+bp+(ab&(aa^Z)^Z), aE)
		ad = base.I32_rotl(Z+bo+(ac&(aa^ab)^aa), j)
		ae = base.I32_rotl(aa+bn+(ad&(ac^ab)^ab), aF)
		af = base.I32_rotl(ab+bm+(ae&(ad^ac)^ac), h)
		bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
		br = *(*int32)(unsafe.Add(a, uint32(b)+44))
		bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
		bt = *(*int32)(unsafe.Add(a, uint32(b)+36))
		ag = base.I32_rotl(ac+bt+(af&(ad^ae)^ad), aE)
		ah = base.I32_rotl(ad+bs+(ag&(ae^af)^ae), j)
		ai = base.I32_rotl(ae+br+(ah&(ag^af)^af), aF)
		aj = base.I32_rotl(af+bq+(ai&(ag^ah)^ag), h)
		bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
		bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
		bw = *(*int32)(unsafe.Add(a, uint32(b)+52))
		ak = base.I32_rotl(ag+bw+(aj&(ah^ai)^ah), aE)
		p = base.I32_rotl(ah+bv+(ak&(ai^aj)^ai), j)
		q = base.I32_rotl(ai+bu+(p&(aj^ak)^aj), aF)
		c = 1518500249
		r = base.I32_rotl(bk+aj+(q&(p|ak)|p&ak)+c, h)
		aG = 5
		s = base.I32_rotl(ak+bl+(r&(p|q)|p&q)+c, aG)
		k = 9
		t = base.I32_rotl(p+bm+(s&(q|r)|q&r)+c, k)
		aH = 13
		u = base.I32_rotl(q+bq+(t&(s|r)|s&r)+c, aH)
		v = base.I32_rotl(bi+r+(u&(s|t)|s&t)+c, h)
		w = base.I32_rotl(s+bp+(v&(t|u)|t&u)+c, aG)
		x = base.I32_rotl(t+bt+(w&(u|v)|u&v)+c, k)
		y = base.I32_rotl(u+bw+(x&(w|v)|w&v)+c, aH)
		z = base.I32_rotl(bj+v+(y&(w|x)|w&x)+c, h)
		A = base.I32_rotl(w+bo+(z&(x|y)|x&y)+c, aG)
		B = base.I32_rotl(x+bs+(A&(y|z)|y&z)+c, k)
		C = base.I32_rotl(y+bv+(B&(A|z)|A&z)+c, aH)
		D = base.I32_rotl(bh+z+(C&(A|B)|A&B)+c, h)
		al = base.I32_rotl(A+bn+(D&(B|C)|B&C)+c, aG)
		bx = base.I32_rotl(B+br+(al&(C|D)|C&D)+c, k)
		by = base.I32_rotl(C+bu+(bx&(al|D)|al&D)+c, aH)
		bX = by ^ bx
		d = 1859775393
		aI = base.I32_rotl(bk+D+(bX^al)+d, h)
		aJ = base.I32_rotl(al+bm+(aI^bX)+d, k)
		aK = base.I32_rotl(bx+bl+(aJ^(aI^by))+d, j)
		aL = 15
		aM = base.I32_rotl(by+bq+(aJ^aI^aK)+d, aL)
		aN = base.I32_rotl(bj+aI+(aK^aJ^aM)+d, h)
		aO = base.I32_rotl(aJ+bs+(aM^aK^aN)+d, k)
		aP = base.I32_rotl(aK+bo+(aO^(aM^aN))+d, j)
		aQ = base.I32_rotl(aM+bv+(aO^aN^aP)+d, aL)
		aR = base.I32_rotl(bi+aN+(aP^aO^aQ)+d, h)
		aS = base.I32_rotl(aO+bt+(aQ^aP^aR)+d, k)
		aT = base.I32_rotl(aP+bp+(aS^(aQ^aR))+d, j)
		aU = base.I32_rotl(aQ+bw+(aS^aR^aT)+d, aL)
		aV = base.I32_rotl(bh+aR+(aT^aS^aU)+d, h)
		*(*int32)(unsafe.Add(a, uint32(l0))) = aV + bW
		bz = base.I32_rotl(aS+br+(aU^aT^aV)+d, k)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aD + bz
		bY = base.I32_rotl(aT+bn+(aU^aV^bz)+d, j)
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W + bY
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + base.I32_rotl(aU+bu+(bz^aV^bY)+d, aL)
		if uint32(aC^127) < uint32(l2) {
			aW = V
			for {
				e = l1 + aW
				bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
				bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
				bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
				bD = *(*int32)(unsafe.Add(a, uint32(e)))
				bZ = *(*int32)(unsafe.Add(a, uint32(l0)))
				E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				aX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				i = 3
				an = base.I32_rotl(bD+bZ+(E&(aX^am)^aX), i)
				bE = *(*int32)(unsafe.Add(a, uint32(e)+16))
				aY = 7
				ao = base.I32_rotl(aX+bB+(an&(E^am)^am), aY)
				l = 11
				ap = base.I32_rotl(am+bC+(ao&(an^E)^E), l)
				aZ = 19
				aq = base.I32_rotl(E+bA+(ap&(an^ao)^an), aZ)
				ar = base.I32_rotl(an+bE+(aq&(ao^ap)^ao), i)
				bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
				bG = *(*int32)(unsafe.Add(a, uint32(e)+28))
				bH = *(*int32)(unsafe.Add(a, uint32(e)+24))
				bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
				as = base.I32_rotl(ao+bI+(ar&(aq^ap)^ap), aY)
				at = base.I32_rotl(ap+bH+(as&(aq^ar)^aq), l)
				au = base.I32_rotl(aq+bG+(at&(as^ar)^ar), aZ)
				av = base.I32_rotl(ar+bF+(au&(at^as)^as), i)
				bJ = *(*int32)(unsafe.Add(a, uint32(e)+48))
				bK = *(*int32)(unsafe.Add(a, uint32(e)+44))
				bL = *(*int32)(unsafe.Add(a, uint32(e)+40))
				bM = *(*int32)(unsafe.Add(a, uint32(e)+36))
				aw = base.I32_rotl(as+bM+(av&(at^au)^at), aY)
				ax = base.I32_rotl(at+bL+(aw&(au^av)^au), l)
				ay = base.I32_rotl(au+bK+(ax&(aw^av)^av), aZ)
				az = base.I32_rotl(av+bJ+(ay&(aw^ax)^aw), i)
				bN = *(*int32)(unsafe.Add(a, uint32(e)+60))
				bO = *(*int32)(unsafe.Add(a, uint32(e)+56))
				bP = *(*int32)(unsafe.Add(a, uint32(e)+52))
				aA = base.I32_rotl(aw+bP+(az&(ax^ay)^ax), aY)
				F = base.I32_rotl(ax+bO+(aA&(ay^az)^ay), l)
				G = base.I32_rotl(ay+bN+(F&(az^aA)^az), aZ)
				f = 1518500249
				H = base.I32_rotl(bD+az+(G&(F|aA)|F&aA)+f, i)
				a0 = 5
				I = base.I32_rotl(aA+bE+(H&(F|G)|F&G)+f, a0)
				n = 9
				J = base.I32_rotl(F+bF+(I&(G|H)|G&H)+f, n)
				a1 = 13
				K = base.I32_rotl(G+bJ+(J&(I|H)|I&H)+f, a1)
				L = base.I32_rotl(bB+H+(K&(I|J)|I&J)+f, i)
				N = base.I32_rotl(I+bI+(L&(J|K)|J&K)+f, a0)
				O = base.I32_rotl(J+bM+(N&(K|L)|K&L)+f, n)
				P = base.I32_rotl(K+bP+(O&(N|L)|N&L)+f, a1)
				Q = base.I32_rotl(bC+L+(P&(N|O)|N&O)+f, i)
				R = base.I32_rotl(N+bH+(Q&(O|P)|O&P)+f, a0)
				S = base.I32_rotl(O+bL+(R&(P|Q)|P&Q)+f, n)
				T = base.I32_rotl(P+bO+(S&(R|Q)|R&Q)+f, a1)
				U = base.I32_rotl(bA+Q+(T&(R|S)|R&S)+f, i)
				aB = base.I32_rotl(R+bG+(U&(S|T)|S&T)+f, a0)
				bQ = base.I32_rotl(S+bK+(aB&(T|U)|T&U)+f, n)
				bR = base.I32_rotl(T+bN+(bQ&(aB|U)|aB&U)+f, a1)
				b0 = bR ^ bQ
				g = 1859775393
				a2 = base.I32_rotl(bD+U+(b0^aB)+g, i)
				a3 = base.I32_rotl(aB+bF+(a2^b0)+g, n)
				a4 = base.I32_rotl(bQ+bE+(a3^(a2^bR))+g, l)
				a5 = 15
				a6 = base.I32_rotl(bR+bJ+(a3^a2^a4)+g, a5)
				a7 = base.I32_rotl(bC+a2+(a4^a3^a6)+g, i)
				a8 = base.I32_rotl(a3+bL+(a6^a4^a7)+g, n)
				a9 = base.I32_rotl(a4+bH+(a8^(a6^a7))+g, l)
				ba = base.I32_rotl(a6+bO+(a8^a7^a9)+g, a5)
				bb = base.I32_rotl(bB+a7+(a9^a8^ba)+g, i)
				bc = base.I32_rotl(a8+bM+(ba^a9^bb)+g, n)
				bd = base.I32_rotl(a9+bI+(bc^(ba^bb))+g, l)
				be = base.I32_rotl(ba+bP+(bc^bb^bd)+g, a5)
				bf = base.I32_rotl(bA+bb+(bd^bc^be)+g, i)
				*(*int32)(unsafe.Add(a, uint32(l0))) = bf + bZ
				bS = base.I32_rotl(bc+bK+(be^bd^bf)+g, n)
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aX + bS
				b1 = base.I32_rotl(bd+bG+(be^bf^bS)+g, l)
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = am + b1
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = E + base.I32_rotl(be+bN+(bS^bf^b1)+g, a5)
				b2 = aW - -64
				if uint32(aW+127) < uint32(l2) {
					aW = b2
					continue
				}
				break
				break
			}
			b3 = b2
		} else {
			b3 = V
		}
		b4 = 0
		bT = b3
	} else {
		b4 = aC
		bT = 0
	}
	b5 = l2 - bT
	if b5 != 0 {
		base.MemoryCopy(m, l0+b4+24, l1+bT, b5)
	} else {
	}
	return
}
func Fn2214(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, n, f, g, c, h, o int32
	var i, j, k, l int64
	if l1 != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	return
b:
	b = Fn11250(m, l1, 8933146, 4)
	a = m.M
	if b == 0 {
		j = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d == 10 {
		goto c
	}
	f = b
	g = d
d:
	if g&255 == 4 {
		goto e
	}
	h = 0
	Fn8924(m, h, 8192, 9211569, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto a
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	f = e + 8
	g = n
	goto d
e:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	goto a
f:
	return
}
func Fn2222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, h, o, c, b, i, d, j, k, l, f, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = 3
	h = e + l2<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + base.B2i32(uint32(h) < uint32(e)) + int32(uint32(l2)>>29)
	c = int32(uint32(e)>>(uint(g)%32)) & 63
	b = 64 - c
	if uint32(b) <= uint32(l2) {
		i = l0 + 24
		if b != 0 {
			base.MemoryCopy(m, i+c, l1, b)
		} else {
		}
		Fn2223(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2223(m, l0, l1+d)
				a = m.M
				j = d - -64
				if uint32(d+127) < uint32(l2) {
					d = j
					continue
				}
				break
				break
			}
			k = j
		} else {
			k = b
		}
		l = 0
		f = k
	} else {
		l = c
		f = 0
	}
	n = l2 - f
	if n != 0 {
		base.MemoryCopy(m, l0+l+24, l1+f, n)
	} else {
	}
	return
}
func Fn2226(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, h, o, c, b, i, d, j, k, l, f, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = 3
	h = e + l2<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + base.B2i32(uint32(h) < uint32(e)) + int32(uint32(l2)>>29)
	c = int32(uint32(e)>>(uint(g)%32)) & 63
	b = 64 - c
	if uint32(b) <= uint32(l2) {
		i = l0 + 28
		if b != 0 {
			base.MemoryCopy(m, i+c, l1, b)
		} else {
		}
		Fn2227(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2227(m, l0, l1+d)
				a = m.M
				j = d - -64
				if uint32(d+127) < uint32(l2) {
					d = j
					continue
				}
				break
				break
			}
			k = j
		} else {
			k = b
		}
		l = 0
		f = k
	} else {
		l = c
		f = 0
	}
	n = l2 - f
	if n != 0 {
		base.MemoryCopy(m, l0+l+28, l1+f, n)
	} else {
	}
	return
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, h, o, c, b, i, d, j, k, l, f, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = 3
	h = e + l2<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o + base.B2i32(uint32(h) < uint32(e)) + int32(uint32(l2)>>29)
	c = int32(uint32(e)>>(uint(g)%32)) & 63
	b = 64 - c
	if uint32(b) <= uint32(l2) {
		i = l0 + 40
		if b != 0 {
			base.MemoryCopy(m, i+c, l1, b)
		} else {
		}
		Fn2231(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2231(m, l0, l1+d)
				a = m.M
				j = d - -64
				if uint32(d+127) < uint32(l2) {
					d = j
					continue
				}
				break
				break
			}
			k = j
		} else {
			k = b
		}
		l = 0
		f = k
	} else {
		l = c
		f = 0
	}
	n = l2 - f
	if n != 0 {
		base.MemoryCopy(m, l0+l+40, l1+f, n)
	} else {
	}
	return
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, h, o, c, b, i, d, j, k, l, f, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	g = 3
	h = e + l2<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o + base.B2i32(uint32(h) < uint32(e)) + int32(uint32(l2)>>29)
	c = int32(uint32(e)>>(uint(g)%32)) & 63
	b = 64 - c
	if uint32(b) <= uint32(l2) {
		i = l0 + 48
		if b != 0 {
			base.MemoryCopy(m, i+c, l1, b)
		} else {
		}
		Fn2235(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2235(m, l0, l1+d)
				a = m.M
				j = d - -64
				if uint32(d+127) < uint32(l2) {
					d = j
					continue
				}
				break
				break
			}
			k = j
		} else {
			k = b
		}
		l = 0
		f = k
	} else {
		l = c
		f = 0
	}
	n = l2 - f
	if n != 0 {
		base.MemoryCopy(m, l0+l+48, l1+f, n)
	} else {
	}
	return
}
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, h, o, c, b, i, d, j, k, l, f, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = 3
	h = e + l2<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o + base.B2i32(uint32(h) < uint32(e)) + int32(uint32(l2)>>29)
	c = int32(uint32(e)>>(uint(g)%32)) & 63
	b = 64 - c
	if uint32(b) <= uint32(l2) {
		i = l0 + 40
		if b != 0 {
			base.MemoryCopy(m, i+c, l1, b)
		} else {
		}
		Fn2239(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2239(m, l0, l1+d)
				a = m.M
				j = d - -64
				if uint32(d+127) < uint32(l2) {
					d = j
					continue
				}
				break
				break
			}
			k = j
		} else {
			k = b
		}
		l = 0
		f = k
	} else {
		l = c
		f = 0
	}
	n = l2 - f
	if n != 0 {
		base.MemoryCopy(m, l0+l+40, l1+f, n)
	} else {
	}
	return
}
func Fn2324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, e, c, d, o, f, p, q, r int32
	var s int32
	_ = r
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = Fn11253(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	n = *(*int32)(unsafe.Add(a, uint32(j-16)))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto c
	}
d:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11292(m, q, 8635029, 4, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
b:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto e
	}
a:
	return
c:
	base.MemoryCopy(m, f, e, c)
	goto d
}
func Fn2359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, c, i, j, b, f, k, g, l, d, n, o, s, t, u, v int32
	var w, x, y, z, p, h, A, B, C, q, D, e int32
	r = m.G0
	c = r - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j != 0 {
		goto f
	}
g:
	if l5 != 0 {
		goto h
	}
c:
	q = 2
	if l4 == 0 {
		e = q
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	e = q
b:
	m.G0 = c + 16
	return e
f:
	b = j
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if l == 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	d = g
d:
	if d == 0 {
		goto k
	}
	o = d
l:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if s != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	w = Fn2360(m, i, l0, l3, t, u, c+12, v&1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto e
	}
	Fn9147(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = 0
	goto b
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	d = k
	goto d
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		goto m
	}
	o = n
	goto l
e:
	Fn9147(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p != 0 {
		b = p
		goto i
	}
	goto g
a:
	return 0
h:
	h = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	B = Fn2360(m, i, l0, l3, h, h, c+12, A&1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		e = h
		goto b
	}
	goto c
	goto c
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, b, g, h, c, l, e, i, n, o, p, j, q, f int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn26912(m, d, d, b+12, l0, l1, -1, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g != 15)&base.B2i32(g != -124) != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9485(m, h&-8+24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	i = c + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26912(m, i, n, e, l0, l1, -1, l2)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < o {
		goto c
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(i+q))) = uint8(j)
	f = c
a:
	m.G0 = b + 16
	return f
b:
	return 0
c:
	Fn9438(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = e
	goto a
}
func Fn2394(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, c, f, r, g, s int32
	var t, h, u, v, w int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2371(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9561(m, k, e, 9067766, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	f = c - 16
	Fn2371(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if g == 0 {
		goto e
	}
	v = Fn24929(m, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
b:
	m.G0 = b + 16
	return
a:
	return
c:
	e = l0 + 16
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(c-12)))
	*(*int32)(unsafe.Add(a, _consts[17])) = s
	Fn2379(m, f, 8894106)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn11869(m, h, 8894106, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2577(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, e, l, n, o, p, c, d, q, f, r, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = Fn24718(m, b+12)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, _consts[17])) = n
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < o {
		goto c
	}
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	f = d + 16
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(r)
	g = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
g:
	m.G0 = b + 16
	return
a:
	return
b:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto g
c:
	Fn2372(m, 0, 8669768)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 2
	goto f
d:
	base.MemoryCopy(m, f, e, c)
	goto e
}
func Fn2679(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, n, b, o, p, d, e, q, r, s, t, f, u int32
	var g, v, w, x, h, y, i, z int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+252))
	b = m.T0[n].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11599(m, b, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0-20)))
	if d != 0 {
		goto c
	}
d:
	f = 8
	u = *(*int32)(unsafe.Add(a, uint32(l0-f)))
	*(*int32)(unsafe.Add(a, uint32(b-f))) = u
	g = *(*int32)(unsafe.Add(a, uint32(l0-24)))
	if g != 0 {
		goto e
	}
	i = 0
	Fn11869(m, i, 8597747, i)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return b
a:
	return 0
c:
	e = l0 - 16
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	r = Fn9495(m, d, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b-20))) = r
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b-16))) = t
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	v = Fn24971(m, g, c+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b-24))) = v
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if x <= 0 {
		goto b
	}
	h = 0
	Fn11869(m, h, 8597714, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, f, n, d, o, g, p, q, e, h, i, r, s int32
	var c, t, u int32
	j = m.G0
	b = j - 80
	m.G0 = b
	Fn2371(m, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	if l != 1 {
		goto c
	}
	g = l0 + 48
	p = Fn9627(m, g, b+32, b+12, b+8)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto d
	}
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2014
	Fn26974(m, 24106392, 17810, 17811, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	Fn9622(m, b+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	m.G0 = b + 80
	return
a:
	return
c:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn9525(m, 1, d, d, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 0 {
		goto e
	}
	h = 9
f:
	if e != 0 {
		goto g
	}
	i = 12
h:
	Fn9525(m, h, 1, e, i, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
e:
	h = 2
	goto f
g:
	i = 0
	goto h
}
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, t, h, u, i, v, w, x, j, y, b, k, l, c int32
	var z, d, A, B, n, C, o, p, q, r, s, D int32
	_, _ = v, A
	if l1&128 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto c
	}
	i = f
d:
	v = Fn11736(m, l0, i, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = x
e:
	if j <= 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = y
	k = 0
f:
	if b != 0 {
		goto g
	}
	d = 4
h:
	A = Fn11736(m, l0, d, 0)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = n
	p = d
	q = C
i:
	*(*int32)(unsafe.Add(a, uint32(o+q)+16)) = 538976288
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = p
	s = k + 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < D {
		b = r
		k = s
		goto f
	}
a:
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = t + f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(h) < uint32(u) {
		j = e
		goto e
	}
	i = h
	goto d
b:
	return
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = l + 4
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(c) < uint32(z) {
		o = b
		p = c
		q = l
		goto i
	}
	d = c
	goto h
}
func Fn3045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, e, l, n, o, c, p, q, f, r, s, d, b, t, u int32
	var v, w, x, g, y, h, i, z, A, B int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if j != 10 {
		c = l1
		goto b
	}
	Fn3067(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = Fn3066(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if e != 0 {
		c = e
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	return base.B2i32(o != 0)
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+51)))
	if q != 1 {
		d = c
		goto c
	}
	f = Fn3046(m, l0, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if f != 0 {
		d = f
		goto c
	}
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
a:
	return 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if t == 1 {
		goto d
	}
	h = b - 12
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	A = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = A
	return 1
e:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+160)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+164)) = 2
	return 1
d:
	u = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if u != 28 {
		goto f
	}
	g = b
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g - 12
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 2106
	return 1
f:
	v = Fn3046(m, l0, d)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = x
	goto g
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, e, f, g, d, h, i, j, k int32
	b = l2 + 1
	if uint32(l3) <= uint32(b) {
		goto b
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if uint32((c-48)&255) <= 9 {
		goto c
	}
	if c != 46 {
		goto a
	}
	d = l2 + 2
	if uint32(l3) <= uint32(d) {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 9 < uint32((h-48)&255) {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(i)
	j = Fn3087(m, l0, l1, b, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto e
	}
	return j
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 43
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	return b
c:
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+25)) = uint8(e)
	f = Fn3087(m, l0, l1, b, l3)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		return f
	}
e:
	return 0
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 43
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = 43
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = 1
	return b
}
func Fn3296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, b, n, c, f, o, g, p, h, i, q, j, k, l, d int32
	e = 254
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(b+2) {
		d = e
		goto a
	}
	if uint32(l3) <= 65535 {
		goto b
	}
	if uint32(l2) < uint32(b+4) {
		d = e
		goto a
	}
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + c
	f = l3 - 65536
	o = int32(uint32(f)>>18) | 216
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + c
	p = int32(uint32(f) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(p)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + c
	i = l3&1023 | 56320
	q = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(q)
	j = i
	k = 4
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(j)
	d = k
a:
	return base.I32_extend8_s(d)
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	n = int32(uint32(l3) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	j = l3
	k = 2
	goto c
}
func Fn3343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, n, o, p, d, q, r, s, t, e, u, v, f, g, w, x int32
	var h, i, c, j, k, y, z, A, B, l int32
	_, _, _, _ = s, u, w, y
	b = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if n == 3 {
		goto c
	}
	l = 10
d:
	return l
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	d = Fn3362(m, p, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if d == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = Fn3130(m, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 4
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e != 0 {
		goto e
	}
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g != 0 {
		goto g
	}
	i = f
h:
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if c == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == c {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto i
	}
j:
	y = Fn3339(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = B
	goto d
a:
	return 0
e:
	u = Fn3130(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto f
g:
	w = Fn3319(m, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	i = h
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = j
	goto j
}
func Fn3363(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, n, o, p, q, i, b, j, r, s, k, t, e, l int32
	var d int32
	var c int64
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	f = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, _consts[19]))
	h = g + f
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, g, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if uint32(o) < uint32(h) {
		goto c
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(q)
	i = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if i != 0 {
		d = i
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, r)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if k != 0 {
		d = e
		goto a
	}
	if e != 0 {
		d = e
		goto a
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l
	d = l
a:
	return d
b:
	return 0
}
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, l, f, g, n, o, p, h, d, q, r, s, t int32
	var u, v, w, x, y, z, i, A, B, b int32
	_, _, _ = r, s, t
	j = m.G0
	c = j - 32
	m.G0 = c
	e = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, e, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	if l2 != 0 {
		goto c
	}
	g = f
d:
	if g == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.B2i32(p == 63)
	d = Fn3557(m, 25632212, l0, 0, l1+h, l2-h, 20, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 25632200 {
		b = d
		goto b
	}
	r = 25632228
	s = 25632224
	t = 25632220
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = Fn2986(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = v
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	y = Fn3539(m, x, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = y
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	if i == 0 {
		b = d
		goto b
	}
	A = Fn3532(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = A
	b = d
b:
	m.G0 = c + 32
	return b
a:
	return 0
c:
	g = l1
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, e, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn3579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, l, f, g, n, o, p, h, d, q, r, s, t int32
	var u, v, w, x, y, z, i, A, B, b int32
	_, _, _ = r, s, t
	j = m.G0
	c = j - 32
	m.G0 = c
	e = l0 + 76
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, e, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = f
	if l2 != 0 {
		goto c
	}
	g = f
d:
	if g == 0 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	h = base.B2i32(p == 35)
	d = Fn3557(m, 25632212, l0, 0, l1+h, l2-h, 21, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 25632200 {
		b = d
		goto b
	}
	r = 25632228
	s = 25632224
	t = 25632220
	u = *(*int32)(unsafe.Add(a, _consts[20]))
	v = Fn2986(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = v
	x = *(*int32)(unsafe.Add(a, _consts[21]))
	y = Fn3539(m, x, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = y
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	if i == 0 {
		b = d
		goto b
	}
	A = Fn3532(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = A
	b = d
b:
	m.G0 = c + 32
	return b
a:
	return 0
c:
	g = l1
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2992(m, e, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn3653(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, t, g, u, b, v, w, h, i, x, j, k, l, n, y int32
	var o, p, z, A, B, c, q, r, d, C, s int32
	e = 0
	f = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != f {
		goto d
	}
	b = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto e
	}
	h = 1
	i = Fn9542(m, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i != 0 {
		o = i
		goto c
	}
	j = b
	k = 9
	l = h
	n = 4
f:
	Fn9525(m, k, l, 0, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	return
c:
	p = Fn3616(m, o, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	A = Fn11253(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	c = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto b
	}
	r = q
	d = c + 4
g:
	Fn9592(m, l1, r)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != 0 {
		r = s
		d = d + 4
		goto g
	}
	goto b
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = e
		k = f
		l = e
		n = 0
		goto f
	}
a:
	return
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	o = w
	goto c
}
func Fn4080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, n, o, c, p, h, q, b, r, i, s, t, j, u, v, w int32
	var d, e, x, y, k, l, f, z int32
	g = 0
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < g {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != 0 {
		goto f
	}
g:
	if l2 != 0 {
		l = -1
		goto b
	}
	h = 0
	Fn11869(m, h, 8479398, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = -1
c:
	z = m.G0
	m.G0 = z + 32
	return f
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = l
	goto c
h:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = m.T0[r].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != 0 {
		goto i
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	f = 0
	goto c
f:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(p) {
		goto h
	}
	goto g
a:
	return 0
j:
	v = Fn11253(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	d = j
	e = 0
k:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn9580(m, l1, e, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = e + 1
	if i != k {
		d = d + 4
		e = k
		goto k
	}
	l = g
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	j = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if j != 0 {
		goto j
	}
	goto d
	goto d
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, f, g, l, n, h, o, p, q, i, r, s, b int32
	var d int64
	j = m.G0
	c = j - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		goto c
	}
d:
	f = -1
	if l2 != 0 {
		b = f
		goto a
	}
	g = 0
	Fn11869(m, g, 8479398, g)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	b = f
a:
	m.G0 = c + 16
	return b
e:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+88))
	d = m.T0[p].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if d == -1 {
		goto f
	}
	if uint64(d) <= 2147483646 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	i = 0
	r = Fn11845(m, i, 8429339, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	b = i
	goto a
c:
	k = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 < uint32(k) {
		goto e
	}
	goto d
b:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	b = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(d)
	b = 0
	goto a
}
func Fn4237(m *base.Module, l0 int32) {
	a := m.M
	var i, d, j, k, e, l, n, o, b, p, q, r, s, c, t, u int32
	var f int32
	var g, v, w, x, h int64
	_ = t
	i = m.G0
	d = i - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, _consts[23]))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+81)))
	if k != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[24]))
	if e != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	Fn4139(m, 4, 8572138, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+80)))
	q = 256
	*(*uint16)(unsafe.Add(a, uint32(b)+80)) = uint16(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(p)
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if r != 0 {
		goto e
	}
	h = 0
	f = b
f:
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = h
a:
	m.G0 = d + 16
	return
b:
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
d:
	return
e:
	s = m.G0
	c = s - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	g = 1000000000
	t = Fn27713(m, 0, g, c+8)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+8))
	w = base.I64_div_u_s(v, g)
	m.G0 = c + 16
	x = int64(*(*int32)(unsafe.Add(a, _consts[26])))
	u = *(*int32)(unsafe.Add(a, _consts[23]))
	h = w + x
	f = u
	goto f
}
func Fn4262(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, d, c, i, j, e, k, l, n, b, o, p, q, r, s int32
	var f, t int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, _consts[27]))
	if d != 0 {
		goto c
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[30]))
	r = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto e
	}
	f = r
f:
	t = m.G0
	m.G0 = t + 32
	return f
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, _consts[28]))
	if c == 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k == 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[29]))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != n {
		goto a
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 == 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	f = 0
	goto f
a:
	*(*int64)(unsafe.Add(a, _consts[29])) = 0
	goto d
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	if i != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	if j == 0 {
		goto h
	}
	goto a
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
	goto j
e:
	return 0
}
func Fn4315(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, r, f, g, h, i, j, s, k, l, n, o, t, u int32
	var p, b, v, q int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 2 <= uint32(c) {
		goto d
	}
	if c == 0 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if g == 3 {
		b = 1
		goto a
	}
	switch g - 1 {
	case 0:
		goto b
	case 1:
		goto e
	default:
	}
	h = 1
	i = l0 + 48
	j = Fn9545(m, i, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	if j != 2 {
		goto f
	}
	k = i
	l = 9
	n = h
	o = 3
g:
	Fn9525(m, l, n, 0, o, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	return
a:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if v != 0 {
		goto h
	}
	q = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(b)
	return
f:
	b = base.B2i32(j != 0)
	goto a
e:
	b = 0
	goto a
b:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if u != 0 {
		goto j
	}
	p = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	return
d:
	d = 1
	e = 0
	Fn9524(m, e, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		f = 0
		k = e
		l = d
		n = f
		o = f
		goto g
	}
c:
	return
j:
	p = 3
	goto k
h:
	q = 3
	goto i
}
func Fn4354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, b, d, k, l, e, n, o, p, c, q, r, f, g, s int32
	var h, t, u, v, w int32
	var x int64
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0-8)))
	d = 25637248
	k = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[33])) = k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+81)))
	if l != 0 {
		goto d
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if g == 0 {
		goto a
	}
	m.T0[g].(func(*base.Module, int32, int32))(m, b, d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	t = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (t - h) >> 4
	u = Fn11536(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = m.G0
	m.G0 = w + 32
	return u
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	n = *(*int32)(unsafe.Add(a, _consts[34]))
	if e == n {
		goto f
	}
	c = e
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = r + 16
	goto e
f:
	Fn11217(m, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[33]))
		c = p
		goto g
	}
b:
	return 0
}
func Fn4445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, o, p, h, q, r, d, i, s, j, t, e, k, u, l int32
	var f, n, v, g int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if o == b {
		g = b
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p <= l1 {
		g = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	e = t + l1<<4
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	if l&65280 != 0 {
		f = k
		goto b
	}
	return 1
a:
	return g
b:
	n = 1
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v + n
	g = n
	goto a
c:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+36))
	d = r + l1*24
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if j&65280 != 0 {
		f = i
		goto b
	}
	return 1
}
func Fn4498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, e, i, f, j, g, k, l, n, o, p, q, r, s int32
	var t, c int32
	_ = l
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch l1 - 1001 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		c = 0
	}
a:
	m.G0 = b + 16
	return c
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = t
	c = 1
	goto a
c:
	e = 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if i&e != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = Fn11843(m, b+12, 0, 8479433, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4465(m, o, l0, 0, 9209277, p, 8975566, 964)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9438(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 1
	c = e
	goto a
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+156))
	g = j
g:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	c = e
	goto a
f:
	g = 0
	goto g
b:
	return 0
}
func Fn4856(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, i, j, d, k, e, f, g, l int32
	var n, b, h, o int64
	c = 0
	base.MemoryFill(m, l2, c, int32(144))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+106)))
	if i&8 == c {
		n = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
		*(*int64)(unsafe.Add(a, uint32(l2)+48)) = n
		j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		d = j&511 | 32768
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = d
		f = d
		g = l1 + 4
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		e = k&511 | 16384
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = e
		f = e
		g = l1 + 4
	}
	b = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	*(*int64)(unsafe.Add(a, uint32(l2)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l2)+72)) = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+228)))
	if l&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2)+24)) = f & 65389
	} else {
	}
	h = -1
	*(*int64)(unsafe.Add(a, uint32(l2)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 12
	o = int64(*(*uint16)(unsafe.Add(a, uint32(l1)+104)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l2)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(l2)+56)) = -1
	return
}
func Fn4864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, i, e, j, f, k int32
	var l, c, g, n int64
	if l1 == 0 {
		return -1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryFill(m, l1, int32(0), int32(144))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+106)))
	if i&8 != 0 {
		e = 16384
	} else {
		l = int64(*(*uint32)(unsafe.Add(a, uint32(b))))
		*(*int64)(unsafe.Add(a, uint32(l1)+48)) = l
		e = 32768
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = e | j&511
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f
	c = int64(*(*uint32)(unsafe.Add(a, uint32(b)+4)))
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h)+228)))
	if k&4 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = f & 49517
	} else {
	}
	g = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l1))) = 12
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = -1
	n = int64(*(*uint16)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	return 0
}
func Fn4906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, d, e, l, b, n, c, o, p, h, q, r, f, g, s int32
	var t, i, u int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	d = 0
	e = Fn12053(m, d, d)
	a = m.M
	if e < d {
		goto d
	}
	b = Fn9485(m, e<<2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = Fn12053(m, e, b)
	a = m.M
	if c < 0 {
		goto e
	}
	h = Fn11256(m, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	Fn11262(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != 0 {
		goto f
	}
b:
	Fn9438(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[36])) = l
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[36])) = o
	Fn9438(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	f = 0
	g = b
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9580(m, l1, f, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = f + 1
	if c != i {
		f = i
		g = g + 4
		goto g
	}
	goto b
	goto b
}
func Fn4910(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, f, q, g, r, c, s, h, i, t, u, j, k, l, n int32
	var v, w, d, o, e, x int32
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto d
	}
	c = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 4 {
		goto e
	}
	i = 1
	t = Fn9548(m, c, b+12, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = i
	k = c
	l = 9
g:
	n = 0
	Fn9525(m, l, j, n, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if d != 42 {
		goto h
	}
	o = 0
i:
	if o == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 71
	e = -1
k:
	if e < 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = w
	goto c
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = 0
		k = 0
		l = f
		goto g
	}
a:
	return
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = h
	goto c
h:
	o = d
	goto i
j:
	e = 42
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	x = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[36])) = x
	goto b
}
func Fn5368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var g, a, h, d, i, j, e, f, k, l, n, o, p, q, c int32
	g = m.G0
	a = g - 48
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = a + 35
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 36
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a + 44
	d = -1
	i = Fn9560(m, h, 8991405, a+16)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == -1 {
		c = d
		goto b
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+36))
	if e < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, uint32(a)+44))
	*(*int32)(unsafe.Add(b, uint32(a))) = l
	n = *(*int32)(unsafe.Add(b, uint32(a)+40))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = n
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	o = int32(*(*uint8)(unsafe.Add(b, uint32(a)+35)))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = o
	p = Fn5471(m, l1, l4, l2, 9026828, 8886101, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = p
	c = 0
b:
	m.G0 = a + 48
	return c
a:
	return 0
c:
	f = 0
	Fn8924(m, f, 2, 9248133, f)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, j, k, l, n, o, p, q, r, d int32
	var s int64
	_ = q
	e = m.G0
	b = e - 32
	m.G0 = b
	f = Fn5456(m, l2, b+28)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c <= 0 {
		goto d
	}
	j = Fn11256(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn5457(m, l2, b+8, c, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if n == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	q = Fn11301(m, p, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
g:
	d = 0
b:
	m.G0 = b + 32
	return d
a:
	return 0
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+120)))
	if h == 0 {
		goto h
	}
	Fn9588(m, l3, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = -1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	d = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23159960
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	goto g
}
func Fn5476(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, a, i, j, c, e, k, l, r, f, s, t, d, n, g, o int32
	var p, u, h, v int32
	q = m.G0
	a = q - 32
	m.G0 = a
	i = a + 31
	if l1 < 0 {
		j = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(j)
		c = j - l1
		e = a + 30
		for {
			k = 10
			l = base.I32_div_u_s(c, k)
			r = c - l*k | 48
			*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(r)
			f = e - 1
			if 9 < uint32(c) {
				c = l
				e = f
				continue
			}
			break
			break
		}
		s = 45
		*(*uint8)(unsafe.Add(b, uint32(f))) = uint8(s)
		h = f
	} else {
		t = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+31)) = uint8(t)
		d = l1
		n = i
		for {
			g = n - 1
			o = 10
			p = base.I32_div_u_s(d, o)
			u = d - p*o | 48
			*(*uint8)(unsafe.Add(b, uint32(g))) = uint8(u)
			if 9 < uint32(d) {
				d = p
				n = g
				continue
			}
			break
			break
		}
		h = g
	}
	Fn5441(m, l0, h, i-h)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		return
	}
	m.G0 = a + 32
	return
}
func Fn5636(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, V, W, d, X, Y, Z, aa, o, ab, p, ac, q, ad, r, ae int32
	var s, af, t, g, k, ag, u, ah, ai, v, h, w, aj, e, f, x int32
	var ak, l, y, z, al, A, am, B, C, D, i, E, j, F, G, H int32
	var I, J, K, b, c, L, N, O, P, Q, R, S, T, U int32
	var an, ao, ap, aq, ar, as, at, au, av, aw int64
	n = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9493(m, n, (V-int32(uint32(W^-1)>>30)&n)<<4+83360)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = uint16(Y)
	Z = Fn9493(m, 1, 176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	o = Fn9462(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	p = 0
	Fn11252(m, o, p, 4217, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = Fn9462(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38]))) = q
	r = 0
	Fn11252(m, q, r, 4218, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = d + 83312
	Fn11593(m, s, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = t
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == t {
		goto b
	}
	k = d + 83344
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ag&2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if u == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+u)))
	v = ai
d:
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	w = h + g<<4
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aj != 1 {
		goto e
	}
	D = g & 3
	if D != 0 {
		goto f
	}
	J = k
	K = h
g:
	if uint32((g-1)&268435455) < 3 {
		goto b
	}
	b = J
	c = K
h:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	L = 24
	ar = *(*int64)(unsafe.Add(a, uint32(c+L)))
	*(*int64)(unsafe.Add(a, uint32(b+L))) = ar
	N = 16
	as = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(b+N))) = as
	O = 40
	at = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(b+O))) = at
	P = 32
	au = *(*int64)(unsafe.Add(a, uint32(c+P)))
	*(*int64)(unsafe.Add(a, uint32(b+P))) = au
	Q = 48
	av = *(*int64)(unsafe.Add(a, uint32(c+Q)))
	*(*int64)(unsafe.Add(a, uint32(b+Q))) = av
	R = 56
	aw = *(*int64)(unsafe.Add(a, uint32(c+R)))
	*(*int64)(unsafe.Add(a, uint32(b+R))) = aw
	S = -64
	T = c - S
	if T != w {
		b = b - S
		c = T
		goto h
	}
b:
	U = 25549116
	base.MemoryCopy(m, U, int32(23221520), int32(104))
	*(*int32)(unsafe.Add(a, _consts[40])) = 4219
	*(*int32)(unsafe.Add(a, _consts[41])) = 83312
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = U
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
	return s
a:
	return 0
c:
	v = l0 + 32
	goto d
e:
	e = k
	f = h
i:
	x = 4
	ak = *(*int32)(unsafe.Add(a, uint32(f+x)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(f+y)))
	*(*int32)(unsafe.Add(a, uint32(e+y))) = z
	*(*int32)(unsafe.Add(a, uint32(e+x))) = ak
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if z&65280 != 0 {
		goto j
	}
k:
	A = 12
	am = *(*int32)(unsafe.Add(a, uint32(f+A)))
	*(*int32)(unsafe.Add(a, uint32(e+A))) = am
	B = 16
	C = f + B
	if C != w {
		e = e + B
		f = C
		goto i
	}
	goto b
j:
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
	goto k
f:
	i = k
	E = D
	j = h
l:
	an = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = ao
	F = 16
	G = i + F
	H = j + F
	I = E - 1
	if I != 0 {
		i = G
		E = I
		j = H
		goto l
	}
	J = G
	K = H
	goto g
}
func Fn5830(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, e, k, g, c, l, h, n, o, d, p, i, q, f int32
	j = m.G0
	b = j - 272
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(e-6))))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	g = e - 268
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	c = Fn9111(m, b+16, 255, 8952218, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == 0 {
		f = h
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e-12)))
	if o == 0 {
		f = h
		goto b
	}
	d = Fn9485(m, c&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	i = d + 16
	if c != 0 {
		goto c
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(q)
	f = 262
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.G0 = b + 272
	return
a:
	return
c:
	base.MemoryCopy(m, i, b+16, c)
	goto d
}
func Fn5833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, d, b, e, g, i, j, k, l, n, o, p, q, r, s int32
	var h, t, u, v int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = c - 1360
	d = c - 83312
	b = c - 83296
	e = 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+69)))
	if j != 1 {
		goto a
	}
	k = Fn5909(m, d, e, 9350487, 17, 43)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == -1 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+69)) = uint8(s)
a:
	h = e + 1
	if h != 16384 {
		b = b + 4
		e = h
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t)+120)))
	if u != 1 {
		goto f
	}
	Fn9588(m, f, 1)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return
	}
b:
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n)+120)))
	if o != 1 {
		goto g
	}
	Fn9588(m, f, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	return
}
func Fn5921(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, n, o, b, h, p, f, q, r, s, c, i, t, u, d int32
	var j, v, w, x, y, z, k, l int32
	_, _ = r, y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	g = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if g != 0 {
		goto d
	}
e:
	return
d:
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = o
	h = g
f:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if p == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = Fn5447(m, q, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f)+40))
	if c == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d = u
	j = i
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if v != 0 {
		goto h
	}
c:
	k = j - 1
	if k != 0 {
		d = d + (t<<1&8 ^ 24)
		j = k
		goto g
	}
a:
	l = h - 1
	if l != 0 {
		b = b + (n<<1&8 ^ 24)
		h = l
		goto f
	}
	goto e
b:
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn5447(m, x, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, b, g, h, F, G, H, n, I, J, o, K, d, c, i, p int32
	var q, r, L, s, t, u, v, w, j, x, y, z, A, N, B, k int32
	var l, C, O, P, Q, R, D, e, f int32
	_, _ = O, Q
	E = m.G0
	b = E - 4112
	m.G0 = b
	g = -1
	h = 2
	F = Fn5444(m, l2, b+16, 4095, b+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if F < 0 {
		e = g
		f = h
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	switch H - 42 {
	case 0:
		goto f
	default:
		e = g
		f = h
	case 3:
		goto g
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	m.G0 = b + 4112
	return e
a:
	return 0
f:
	o = Fn11253(m)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	d = b + 16 | 1
c:
	c = d + 1
	i = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	p = i & 255
	if p == 32 {
		d = c
		goto c
	}
	if 4294967290 < uint32(i-14) {
		d = c
		goto c
	}
	q = 1
	switch p - 43 {
	case 0:
		r = q
		goto d
	default:
	case 2:
		goto h
	}
	s = c - 1
	t = i
	u = q
i:
	v = 0
	w = t - 48
	if uint32(w) <= 9 {
		goto j
	}
	k = v
k:
	if u != 0 {
		goto l
	}
	l = k
m:
	if 0 < l {
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	e = 0
	f = 775
	goto b
g:
	n = 1
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn5445(m, l2, b+16|n, I-n)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = g
	f = h
	goto b
d:
	L = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	s = c
	t = L
	u = r
	goto i
h:
	r = 0
	goto d
j:
	j = s + 1
	x = w
	y = v
o:
	z = 10
	A = y*z - x
	N = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	B = N - 48
	if uint32(B) < uint32(z) {
		j = j + 1
		x = B
		y = A
		goto o
	}
	k = A
	goto k
l:
	l = 0 - k
	goto m
n:
	C = l
p:
	O = Fn5487(m, l0, l1, l2, l3, l4)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = Fn11300(m, o, l1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	D = C - 1
	if D != 0 {
		C = D
		goto p
	}
	goto e
	goto e
}
func Fn6191(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, d, e, k, l, f, n, g, b, o, p, c, q, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(j-16)))
	if d == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if q&64 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
e:
	return
a:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[44]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11869(m, f, 8491073, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[45]))
	if k == l {
		goto e
	}
	goto h
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if o&64 == 0 {
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6233(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, e, f, l, n, g, o, d, b, c, p, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(k-16)))
	if e == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if d == 0 {
		goto d
	}
	b = Fn27955(m, d)
	a = m.M
	c = Fn9485(m, b&-8+24)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	h = c + 16
	if b != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b+h))) = uint8(q)
g:
	return
b:
	Fn9523(m)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		return
	}
a:
	return
c:
	f = *(*int32)(unsafe.Add(a, _consts[44]))
	if f != 0 {
		goto h
	}
i:
	g = 0
	Fn11869(m, g, 8491073, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(f)+16))
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if l == n {
		goto g
	}
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
e:
	base.MemoryCopy(m, h, d, b)
	goto f
}
func Fn6276(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, b, n, f, o, p, q, g, h, d, e, r, i, c int32
	var s, t int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l-32)))
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	switch n {
	case 0, 3:
		goto a
	default:
	}
	p = *(*int32)(unsafe.Add(a, _consts[46]))
	if b != p {
		goto c
	}
	g = l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if h != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	return
b:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
g:
	return
a:
	f = 0
	Fn11869(m, f, 8907573, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto g
	}
	return
h:
	c = *(*int32)(unsafe.Add(a, uint32(e)+104))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	g = q
	goto d
e:
	d = h
j:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		goto k
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if i != 0 {
		d = i
		goto j
	}
	goto f
k:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if r != 1 {
		goto h
	}
	goto l
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	return
}
func Fn6390(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, e, g, z, A, B, h, i, C, j, k, D, E, F, l, b int32
	var G, n, H, o, p, I, q, r, J, K, L, s, c, N, O, t int32
	var u, P, v, w, Q, R, S, x, d, T, f int32
	y = m.G0
	e = y - 48
	m.G0 = e
	g = -1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch z {
	case 0, 2:
		f = g
		goto d
	default:
	case 3:
		goto f
	case 4:
		goto g
	}
h:
	O = *(*int32)(unsafe.Add(a, _consts[44]))
	if O != 0 {
		f = g
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if t == 10 {
		goto i
	}
	v = l0
	w = t
j:
	switch w&255 - 2 {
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
	case 7:
		goto r
	case 8, 9, 13, 15:
		goto s
	case 10:
		goto t
	case 11:
		goto u
	case 12:
		goto v
	case 14:
		goto w
	case 16:
		goto x
	case 17:
		goto y
	default:
		x = 8710061
	}
z:
	d = x
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	Fn11871(m, 8920035, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto e
	}
	f = g
d:
	m.G0 = e + 48
	return f
f:
	f = 0
	goto d
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch A + 1 {
	case 0:
		goto A
	case 1:
	default:
		goto h
	}
	n = 0
	H = *(*int32)(unsafe.Add(a, _consts[44]))
	if H != 0 {
		f = n
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if o == 10 {
		goto B
	}
	q = l0
	r = o
C:
	switch r&255 - 2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto G
	case 4:
		goto H
	case 5:
		goto I
	case 6:
		goto J
	case 7:
		goto K
	case 8, 9, 13, 15:
		goto L
	case 10:
		goto M
	case 11:
		goto N
	case 12:
		goto O
	case 14:
		goto P
	case 16:
		goto Q
	case 17:
		goto R
	default:
		s = 8710061
	}
S:
	c = s
b:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	Fn8924(m, 0, 8192, 8920035, e+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	f = n
	goto d
A:
	B = *(*int32)(unsafe.Add(a, _consts[44]))
	if B != 0 {
		f = g
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h == 10 {
		goto T
	}
	j = l0
	k = h
U:
	switch k&255 - 2 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8, 9, 13, 15:
		goto ad
	case 10:
		goto ae
	case 11:
		goto af
	case 12:
		goto ag
	case 14:
		goto ah
	case 16:
		goto ai
	case 17:
		goto aj
	default:
		l = 8710061
	}
ak:
	b = l
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	Fn8924(m, 0, 8192, 8920035, e+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	f = g
	goto d
ai:
	l = 8704188
	goto ak
W:
	b = 8779819
	goto c
V:
	b = 8799752
	goto c
ad:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b = 8493834
	goto c
ah:
	b = 8894789
	goto c
ag:
	b = 8890053
	goto c
aa:
	b = 8414624
	goto c
af:
	b = 8837936
	goto c
ae:
	b = 8838188
	goto c
ac:
	b = 8868385
	goto c
Z:
	b = 8757634
	goto c
Y:
	b = 8493975
	goto c
X:
	b = 8459706
	goto c
ab:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	F = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b = F + 16
	goto c
T:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	j = i + 8
	k = C
	goto U
e:
	return 0
Q:
	s = 8704188
	goto S
E:
	c = 8779819
	goto b
D:
	c = 8799752
	goto b
L:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c = 8493834
	goto b
P:
	c = 8894789
	goto b
O:
	c = 8890053
	goto b
I:
	c = 8414624
	goto b
N:
	c = 8837936
	goto b
M:
	c = 8838188
	goto b
K:
	c = 8868385
	goto b
H:
	c = 8757634
	goto b
G:
	c = 8493975
	goto b
F:
	c = 8459706
	goto b
J:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+16))
	L = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c = L + 16
	goto b
B:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	q = p + 8
	r = I
	goto C
x:
	x = 8704188
	goto z
l:
	d = 8779819
	goto a
k:
	d = 8799752
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	d = 8493834
	goto a
w:
	d = 8894789
	goto a
v:
	d = 8890053
	goto a
p:
	d = 8414624
	goto a
u:
	d = 8837936
	goto a
t:
	d = 8838188
	goto a
r:
	d = 8868385
	goto a
o:
	d = 8757634
	goto a
n:
	d = 8493975
	goto a
m:
	d = 8459706
	goto a
q:
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = S + 16
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	v = u + 8
	w = P
	goto j
}
func Fn6407(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, d, e, o, f, g, p, h, q, i, r int32
	var s, t, u int32
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	l = Fn9560(m, k, 8514385, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c-68)))
	if d == 0 {
		goto c
	}
	f = c - 60
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == 0 {
		goto d
	}
	i = g
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = Fn13183(m, i, r, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
b:
	m.G0 = b + 32
	return
a:
	return
c:
	e = 0
	Fn11869(m, e, 8893834, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	h = Fn13186(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = h
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
}
func Fn6493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c, o, p, q, r, s int32
	var t, d int32
	_ = q
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	g = Fn9560(m, f, 8580241, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 32 {
		goto d
	}
	c = Fn9463(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn27443(m, c+16, p)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t&64 != 0 {
		goto e
	}
	d = 262
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = d
b:
	m.G0 = b + 16
	return
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn6476(m, i)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
d:
	l = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, l, 1, 8747392, 0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
e:
	d = 6
	goto f
}
func Fn6600(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c, o, p int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9560(m, e, 8580241, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 1248 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9476(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 5222680231936
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	base.MemoryCopy(m, c+16, n+32, int32(1216))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1232)) = uint8(p)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn6476(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, k, 1, 8748315, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6606(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c, o, p int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9560(m, e, 8580241, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 3584 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9476(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 5085241278464
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	base.MemoryCopy(m, c+16, n+2400, int32(1184))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+1200)) = uint8(p)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	h = *(*int32)(unsafe.Add(a, _consts[44]))
	Fn6476(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[47]))
	Fn9536(m, k, 1, 8748365, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, f, p, q, r, c, s, g, h, i, t, e int32
	var j, u, d, v int32
	var w int64
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	n = Fn9560(m, l, 8389964, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn6638(m, f-56, q, r, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if c == l1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g&65280 == 0 {
		d = c
		goto c
	}
	if g&255 == 10 {
		goto d
	}
	e = c
e:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	d = e
c:
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = b + 16
	return
a:
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = h + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+17)))
	if t == 0 {
		d = i
		goto c
	}
	e = i
	goto e
}
func Fn6643(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, c, e, f, d, g, h, i, o, p, q, r int32
	var s, t int32
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	l = Fn9560(m, k, 8389964, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(c-32)))
	if e&33554432 != 0 {
		goto d
	}
	h = c
	i = e
e:
	if i&16777216 == 0 {
		goto f
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	Fn11869(m, 0, 8944507, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
d:
	f = c
g:
	d = *(*int32)(unsafe.Add(a, uint32(f-56)))
	g = *(*int32)(unsafe.Add(a, uint32(d-32)))
	if g&33554432 != 0 {
		f = d
		goto g
	}
	h = d
	i = g
	goto e
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn6640(m, 1, c, 0, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(h-48))))
	if o != 8 {
		goto h
	}
	goto c
	goto c
}
func Fn6707(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, c, e, f, g, o, d, p, q, h, b, i, r, j, s int32
	var k, t, u, v int32
	_ = p
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = c - 4128
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto e
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(c-4120))) = d
	p = Fn9248(m, f, d, d)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = c - 4152
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b != 0 {
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto h
	}
c:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c-4104))) = uint8(v)
i:
	return
d:
	Fn9523(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
e:
	g = 0
	Fn11869(m, g, 8894106, g)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	j = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto j
	}
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto g
j:
	Fn27978(m, b)
	a = m.M
	goto b
h:
	t = Fn9263(m, k, c-4104)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto i
	}
	goto c
	goto c
}
func Fn6817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, c, b, d, k, e, l, f, n, g, o, p, q, r int32
	var s int32
	var t int64
	_ = r
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-24)))
	b = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k - e
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = n - e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 0 {
		goto h
	}
c:
	return
d:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto g
h:
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	r = Fn9980(m, q, 8801959, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, j, c, b, d, k, e, l, f, n, g, o, p, q, r int32
	var s int32
	var t int64
	_ = r
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(j-24)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if d != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k - e
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l1))) = t
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = n - e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	if g != 0 {
		goto a
	}
	Fn9438(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if p == 0 {
		goto h
	}
c:
	return
d:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto g
h:
	q = *(*int32)(unsafe.Add(a, _consts[48]))
	r = Fn9980(m, q, 8801919, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, d, n, o, p, q, r, b, s, t, u, f, g, h int32
	var v, e, i, w, c, x int32
	var y int64
	_, _ = p, t
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(l-16)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if n&1 != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r != 0 {
		goto e
	}
f:
	s = *(*int32)(unsafe.Add(a, _consts[48]))
	t = Fn9980(m, s, 8630710, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
c:
	Fn9523(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	p = Fn9980(m, o, 9222753, 0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f&65280 == 0 {
		c = b
		goto b
	}
	if f&255 == 10 {
		goto h
	}
	e = b
i:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	c = e
b:
	y = *(*int64)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = y
	return
e:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b != 0 {
		goto g
	}
	goto f
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = g + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	if v == 0 {
		c = h
		goto b
	}
	e = h
	goto i
}
func Fn7016(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, c, h, i, b, j, e, k, l, n, o, p, q, r, d, s int32
	var f, t int32
	_ = q
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b-48)))
	if j == -1 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b-39))))
	if l&1 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b-16)))
	s = *(*int32)(unsafe.Add(a, uint32(b-12)))
	f = *(*int32)(unsafe.Add(a, uint32(b-8)))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if f&65280 == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
a:
	m.G0 = c + 16
	return
c:
	Fn9523(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	return
d:
	e = 0
	Fn11869(m, e, 8922423, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	q = Fn10001(m, p, 0, 9230003, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7046(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, c, g, h, i, j, k, l, n, o, p int32
	var d int64
	e = m.G0
	a = e - 112
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = a + 24 | 4
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	c = a + 32
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 0
	g = *(*int32)(unsafe.Add(b, _consts[50]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 108
	h = Fn9560(m, f, 9287675, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+108))
	l = Fn7041(m, k, 5444, a+24)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9622(m, c)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = 4
	p = *(*int32)(unsafe.Add(b, uint32(a)+24))
	*(*int32)(unsafe.Add(b, uint32(l1))) = p
b:
	m.G0 = a + 112
	return
a:
	return
c:
	Fn9622(m, c)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7317(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, e, f, j, g, k, l, d, n, o, p, q, r, b, s int32
	var h, t, u, v int32
	var w, x, y int64
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[51]))
	if e == 0 {
		goto c
	}
	d = e
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&128 != 0 {
		goto e
	}
	q = Fn9460(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	w = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	h = Fn11300(m, d, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if h != 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if u&128 != 0 {
		goto g
	}
	Fn9438(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return base.B2i32(h != 0)
c:
	f = Fn9462(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = f
	g = 0
	Fn11252(m, f, g, 5667, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[51]))
		d = l
		goto d
	}
a:
	return 0
e:
	o = Fn9436(m, 28)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto f
g:
	Fn27978(m, b)
	a = m.M
	goto b
}
func Fn7343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, f, n, c, o, g, p, q, e, h, i, r, j, s int32
	var t int32
	var d int64
	k = m.G0
	b = k - 96
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l != 1 {
		goto d
	}
	g = l0 + 48
	p = Fn9627(m, g, b+16, b - -64, b+12)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	if j != 0 {
		goto f
	}
b:
	Fn9622(m, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 96
	return
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	Fn9525(m, 1, c, c, c, c)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto c
	}
a:
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto g
	}
	h = 9
h:
	if e != 0 {
		goto i
	}
	i = 12
j:
	Fn9525(m, h, 1, e, i, g)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto c
g:
	h = 2
	goto h
i:
	i = 0
	goto j
f:
	Fn11515(m, j, b - -64, 5671)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, t, f, u, d, v, g, h, w, x, b, i, j, y, k int32
	var l, n, o, p, q, z, r, A, B, s, C int32
	c = 0
	e = 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != e {
		goto b
	}
	d = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v != 6 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	b = x
d:
	i = 16
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = Fn27955(m, b+i)
	a = m.M
	if j == y {
		goto e
	}
	k = i
	l = 1
f:
	n = 9
	o = d
	p = k
	q = l
g:
	Fn9525(m, n, q, 0, p, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
e:
	if j != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
b:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		n = e
		o = c
		p = c
		q = c
		goto g
	}
a:
	return
c:
	g = 1
	h = Fn9542(m, d, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if h != 0 {
		b = h
		goto d
	}
	k = 16
	l = g
	goto f
h:
	r = Fn7395(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if B&64 != 0 {
		goto i
	}
	s = 262
j:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = s
	return
i:
	s = 6
	goto j
}
func Fn7399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, d, l, e, n, c, o, p, f, q, r, g, h, i, j int32
	var s int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != d {
		goto c
	}
	c = l0 + 48
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if o == 4 {
		goto d
	}
	f = 1
	q = Fn9548(m, c, b+12, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != 0 {
		goto b
	}
	g = f
	h = c
	i = 9
e:
	j = 0
	Fn9525(m, i, g, j, j, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	goto f
c:
	e = 1
	Fn9524(m, e, e)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = 0
		h = 0
		i = d
		goto e
	}
a:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	goto b
}
func Fn7401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, b, f, g, h, i, j, k, l, c, n, o, p int32
	d = l1 & 3
	if d == 0 {
		goto d
	}
	if l3 == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l3)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f != 0 {
		goto e
	}
	Fn11797(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[53])))
	j = Fn9238(m, l0, 6, i|l1&4, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 3
	return
d:
	Fn9533(m, l2, 9068077, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
e:
	Fn9634(m, b, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
f:
	if l3 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	if l != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 0 {
		goto g
	}
	Fn11797(m, c+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = 2
	return
g:
	Fn9634(m, c, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, r, d, s, e, f, t, u, b, v, w, x, y, g, h, i int32
	var j, k, l, n, z, o, A, p, B, C, D, q int32
	c = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if r != c {
		goto c
	}
	f = l0 + 48
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if t == 9 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if g != 0 {
		goto f
	}
	h = 9
g:
	if g != 0 {
		goto h
	}
	i = 14
i:
	j = i
	k = f
	l = h
	n = 1
j:
	Fn9525(m, l, n, 0, j, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9208(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	B = Fn9248(m, o, p, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn9211(m, o)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if B == -1 {
		goto k
	}
	q = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	return
c:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		e = 0
		j = e
		k = 0
		l = c
		n = e
		goto j
	}
a:
	return
d:
	u = *(*int32)(unsafe.Add(a, _consts[54]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[55]))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == x {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
f:
	h = 1
	goto g
h:
	i = 0
	goto i
k:
	q = 2
	goto l
}
func Fn7426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, p, d, q, e, f, r, s, b, t, u, v, w, g, h, i int32
	var j, k, l, n, x, o, y, z, A, B int32
	c = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if p != c {
		goto c
	}
	f = l0 + 48
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if r == 9 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if g != 0 {
		goto f
	}
	h = 9
g:
	if g != 0 {
		goto h
	}
	i = 14
i:
	j = i
	k = f
	l = h
	n = 1
j:
	Fn9525(m, l, n, 0, j, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9208(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn9251(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn9211(m, o)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	return
c:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		e = 0
		j = e
		k = 0
		l = c
		n = e
		goto j
	}
a:
	return
d:
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == t {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[55]))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == v {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto e
f:
	h = 1
	goto g
h:
	i = 0
	goto i
}
func Fn7591(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, d, i, c, j, k, f, l, n, o, g, p, q int32
	h = m.G0
	b = h - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto a
	}
	d = Fn11250(m, e, 8828034, 27)
	a = m.M
	if d == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if i != 6 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if j&64 == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	f = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + f
	Fn11869(m, 0, 8649290, b+f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if n&64 != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	g = o - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	Fn9438(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8640610
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn11869(m, 0, 8649290, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto c
d:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	goto e
b:
	return
}
func Fn7773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, g, h, o, c, b, i, d, j, k, l, f, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = 3
	h = e + l2<<(uint(g)%32)
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + base.B2i32(uint32(h) < uint32(e)) + int32(uint32(l2)>>29)
	c = int32(uint32(e)>>(uint(g)%32)) & 63
	b = 64 - c
	if uint32(b) <= uint32(l2) {
		i = l0 + 28
		if b != 0 {
			base.MemoryCopy(m, i+c, l1, b)
		} else {
		}
		Fn7771(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn7771(m, l0, l1+d)
				a = m.M
				j = d - -64
				if uint32(d+127) < uint32(l2) {
					d = j
					continue
				}
				break
				break
			}
			k = j
		} else {
			k = b
		}
		l = 0
		f = k
	} else {
		l = c
		f = 0
	}
	n = l2 - f
	if n != 0 {
		base.MemoryCopy(m, l0+l+28, l1+f, n)
	} else {
	}
	return
}
func Fn7820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, q, d, r, e, f, s, t, b, u, v, w, x, g, h, i int32
	var j, k, l, n, y, o, z, A, B, p, C int32
	c = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != c {
		goto c
	}
	f = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 9 {
		goto d
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	if g != 0 {
		goto f
	}
	h = 9
g:
	if g != 0 {
		goto h
	}
	i = 14
i:
	j = i
	k = h
	l = f
	n = 1
j:
	Fn9525(m, k, n, 0, j, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9208(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn9238(m, o, 6, 0, 1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto k
	}
	p = 3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	Fn9211(m, o)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	return
c:
	d = 1
	Fn9524(m, d, d)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		e = 0
		j = e
		k = c
		l = 0
		n = e
		goto j
	}
a:
	return
d:
	t = *(*int32)(unsafe.Add(a, _consts[54]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[55]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == w {
		goto b
	}
	Fn9532(m, 1, 8868169, 0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto e
f:
	h = 1
	goto g
h:
	i = 0
	goto i
k:
	p = 2
	goto l
}
func Fn7867(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, F, n, G, c, H, I, o, p, J, d, e, K, L, q, r int32
	var N, s, t, u, v, w, x, O, f, g, P, y, h, i, j, z int32
	var A, B, k, C, l, D, E int32
	b = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if F != 2 {
		goto d
	}
	c = l0 + 48
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if H == 6 {
		goto e
	}
	o = 1
	p = Fn9542(m, c, o)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if p == 0 {
		s = c
		t = o
		goto f
	}
	d = p
g:
	e = l0 - -64
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if K == 6 {
		goto h
	}
	q = 2
	r = Fn9542(m, e, q)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	if r != 0 {
		f = r
		goto b
	}
	s = e
	t = q
f:
	u = s
	v = 4
	w = t
	x = 9
i:
	Fn9525(m, x, w, 0, v, u)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(g) <= uint32(P) {
		goto j
	}
	E = 2
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = E
	return
d:
	n = 2
	Fn9524(m, n, n)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		u = b
		v = b
		w = b
		x = 1
		goto i
	}
a:
	return
e:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	d = I
	goto g
h:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	f = L
	goto b
j:
	y = 16
	h = 0
	if g == h {
		l = h
		goto c
	}
	i = d + y
	j = f + y
	z = g
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if A == B {
		goto m
	}
	l = A - B
c:
	if l != 0 {
		goto n
	}
	D = 3
o:
	E = D
	goto k
m:
	k = 1
	C = z - k
	if C != 0 {
		i = i + k
		j = j + k
		z = C
		goto l
	}
	l = h
	goto c
n:
	D = 2
	goto o
}
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, t, g, u, b, v, w, h, i, x, c, d, y, z, j, k int32
	var A, l, n, o, p, q, r, B, e, s, C, D, E int32
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 2 {
		goto c
	}
	b = l0 + 48
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if v == 6 {
		goto d
	}
	h = 1
	i = Fn9542(m, b, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if i == 0 {
		l = b
		n = h
		goto e
	}
	c = i
f:
	d = l0 - -64
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if y == 6 {
		goto g
	}
	j = 2
	k = Fn9542(m, d, j)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if k != 0 {
		e = k
		goto b
	}
	l = d
	n = j
e:
	o = 4
	p = l
	q = n
	r = 9
h:
	Fn9525(m, r, q, 0, o, p)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	return
b:
	s = 16
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = Fn7940(m, c+s, C, e+s, D, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	return
c:
	g = 2
	Fn9524(m, g, g)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		o = 0
		p = f
		q = f
		r = 1
		goto h
	}
a:
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	c = w
	goto f
g:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	e = z
	goto b
}
func Fn8003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, e, b, n, f, o, p, g, q, d, h, r, c, s, t int32
	var u, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	if e != 0 {
		goto f
	}
	b = 25634880
g:
	if b == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n&4 != 0 {
		goto b
	}
	f = Fn11253(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	Fn11262(m, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = q + 20
	h = g * 24
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d-12))))
	if r == 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if s&64 == 0 {
		goto i
	}
j:
	Fn9591(m, l1, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	i = 24
	j = h - i
	if j != 0 {
		d = d + i
		h = j
		goto h
	}
c:
	return
e:
	Fn9523(m)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 7
	*(*int32)(unsafe.Add(a, uint32(l1))) = 23159960
	goto c
f:
	b = e
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	goto j
}
func Fn8017(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, g, k, b, r, d, s, t, c, e, l, n, o, p, h int32
	var q, i int32
	f = 0
	if l0 == f {
		i = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		i = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if g != 0 {
		goto b
	}
c:
	b = Fn9477(m, 4088)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	c = b
	e = 0
g:
	l = c + 8
	n = e
h:
	o = 4
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l+n<<(uint(o)%32))+8)) = p
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	q = h + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	*(*int32)(unsafe.Add(a, uint32(l+h<<(uint(o)%32))+12)) = p
	if h < e {
		n = q
		goto h
	}
	i = c + e<<4 + 8
a:
	return i
b:
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 255 {
		c = g
		e = k
		goto g
	}
	goto c
d:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	goto f
}
func Fn8103(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, b, f, q, g, r, c, h, i, s, t, j, k, d, u int32
	var v, l, n, o, w int32
	e = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	f = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != f {
		goto d
	}
	c = l0 + 48
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if h == 4 {
		goto e
	}
	i = 1
	if h == i {
		goto f
	}
	s = Fn9548(m, c, b+28, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto g
	}
	j = c
	k = 9
	d = i
h:
	Fn9525(m, k, d, 0, d, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
i:
	m.G0 = b + 32
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	Fn8162(m, l0, l1, 4, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = 4
	goto b
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	n = l
	goto c
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = v
	goto c
d:
	g = 1
	Fn9524(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		d = e
		goto h
	}
a:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	o = 1
	goto b
}
func Fn8140(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, b, p, f, g, c, q, h, r, d, i, j, k, e, l int32
	var s, t int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if f != 0 {
		goto b
	}
	d = b
c:
	i = 6
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = i
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if l&65280 != 0 {
		goto d
	}
e:
	return
a:
	Fn9523(m)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		return
	}
f:
	return
b:
	g = b + 32
	c = g
g:
	Fn11594(m, b, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c + 16
	if h != g+f<<4 {
		c = h
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = r
	goto c
d:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	goto e
}
func Fn8146(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, q, f, r, b, s, t, g, h, u, i, j, k, l, v int32
	var n, o, w, x, c, y, p, z int32
	d = 0
	e = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if q != e {
		goto d
	}
	b = l0 + 48
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if s == 6 {
		goto e
	}
	g = 1
	h = Fn9542(m, b, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h != 0 {
		n = h
		goto b
	}
	i = 9
	j = b
	k = g
	l = 4
f:
	Fn9525(m, i, k, 0, l, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	w = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Fn9650(m, w, o, 8738387, 4, n)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if p&65280 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	goto c
d:
	f = 1
	Fn9524(m, f, f)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		i = e
		j = d
		k = d
		l = 0
		goto f
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	n = t
	goto b
}
func Fn8167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, i, d, e, j, k, l, b, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, f int32
	_, _, _, _ = o, r, u, z
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if g == 1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	k = Fn8281(m, l0, e, e+j)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	b = k
d:
	switch b {
	case 0:
		f = b
		goto e
	case 1:
		goto f
	default:
	case 14:
		goto g
	case 15:
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[15]))
	if w != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[58]))
	z = Fn9980(m, y, 8438858, 0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	f = -1
e:
	return f
f:
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	u = Fn9980(m, t, 8921722, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, _consts[57]))
	r = Fn9980(m, q, 8635359, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	n = *(*int32)(unsafe.Add(a, _consts[57]))
	o = Fn9980(m, n, 8448136, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = 0
	h = Fn8281(m, l0, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
i:
	Fn9513(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch d - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 26, 28, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
	case 4:
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, g, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, b, l3)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		return 0
	}
a:
	return 0
c:
	return l1 + 1
d:
	e = Fn8260(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
}
func Fn8272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	if uint32(l2) <= uint32(l1) {
		goto b
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch d - 33 {
	case 0, 3, 5, 6, 7, 8, 9, 10, 11, 12, 13, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 62, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 93:
		goto c
	default:
	case 4:
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, g, l3)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn8267(m, b, l3)
	a = m.M
	c = m.ExcPending
	if c == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
		return 0
	}
a:
	return 0
c:
	return l1 + 1
d:
	e = Fn8260(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
}
func Fn8336(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, f, l, e, c, d, n, g, o int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9560(m, i, 8719175, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(f) <= 101 {
		goto c
	}
	e = 8640633
d:
	if e == 0 {
		goto b
	}
	c = Fn27955(m, e)
	a = m.M
	d = Fn9485(m, c&-8+24)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 94489280513
	g = d + 16
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(c+g))) = uint8(o)
b:
	m.G0 = b + 16
	return
a:
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[59])))
	e = l
	goto d
e:
	base.MemoryCopy(m, g, e, c)
	goto f
}
func Fn8408(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, p, c, e, q, r, f, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 31
	if j == 8 {
		goto c
	}
	d = 0
d:
	l = Fn9561(m, i, d, 8993276, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if c == 0 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+31)))
	if c == 0 {
		f = -1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	f = 0
f:
	if f != 0 {
		goto g
	}
	g = 3
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 32
	return
c:
	d = l0 + 16
	goto d
a:
	return
e:
	e = 0
	Fn11869(m, e, 8490453, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	g = 2
	goto h
}
func Fn8555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, n, o, p, q, b, r, c, f, g, h, i, j, k, l int32
	var s, t int64
	d = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if d != 0 {
		goto b
	}
	e = l0
c:
	if l1 != 0 {
		goto d
	}
	p = Fn9485(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	b = p
f:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	r = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if r != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	if c == 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	f = 66
h:
	if l1 != 0 {
		goto i
	}
	g = 65
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != h {
		goto k
	}
l:
	if h == f {
		goto a
	}
	j = c + f<<3
	t = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = t + base.I64_extend_i32_u(l0)
a:
	if d != 0 {
		goto m
	}
	k = 0
n:
	if b != 0 {
		goto o
	}
	l = 0
p:
	return b + l
b:
	e = l0 + 8
	goto c
d:
	n = Fn9436(m, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto f
	}
e:
	return 0
g:
	f = 74
	goto h
i:
	g = 73
	goto j
k:
	i = c + g<<3
	s = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = s + 1
	goto l
m:
	k = 8
	goto n
o:
	l = k
	goto p
}
func Fn8557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, n, o, p, q, b, r, c, f, g, h, i, j, k, l int32
	var s, t int64
	d = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if d != 0 {
		goto b
	}
	e = l1
c:
	if l2 != 0 {
		goto d
	}
	p = Fn9493(m, l0, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto e
	}
	b = p
f:
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	r = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if r != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[63]))
	if c == 0 {
		goto a
	}
	if l2 != 0 {
		goto g
	}
	f = 68
h:
	if l2 != 0 {
		goto i
	}
	g = 67
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if g != h {
		goto k
	}
l:
	if h == f {
		goto a
	}
	j = c + f<<3
	t = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = t + base.I64_extend_i32_u(l1)
a:
	if d != 0 {
		goto m
	}
	k = 0
n:
	if b != 0 {
		goto o
	}
	l = 0
p:
	return b + l
b:
	e = l1 + 8
	goto c
d:
	n = Fn9514(m, l0, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = n
		goto f
	}
e:
	return 0
g:
	f = 76
	goto h
i:
	g = 75
	goto j
k:
	i = c + g<<3
	s = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = s + 1
	goto l
m:
	k = 8
	goto n
o:
	l = k
	goto p
}
func Fn8561(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, o, d, i, j, p, e, q, b, f, g, k, l, n int32
	var r, s int64
	c = 0
	h = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if l0 == c {
		e = c
		goto b
	}
	if h&1 != 0 {
		goto c
	}
	d = c
	i = 0
d:
	j = i + l0
	if l1 != 0 {
		goto e
	}
	Fn9438(m, j)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	e = d
b:
	if h&1 == 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if q != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[63]))
	if b == 0 {
		goto a
	}
	if l1 != 0 {
		goto g
	}
	f = 72
h:
	if l1 != 0 {
		goto i
	}
	g = 71
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != k {
		goto k
	}
l:
	if k == f {
		goto a
	}
	n = b + f<<3
	s = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = s + base.I64_extend_i32_u(e)
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	d = o
	i = -8
	goto d
e:
	Fn27978(m, j)
	a = m.M
	e = d
	goto b
f:
	return
g:
	f = 80
	goto h
i:
	g = 79
	goto j
k:
	l = b + g<<3
	r = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = r + 1
	goto l
}
func Fn8686(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, j, c, k, l, n, o, p, b, q, d, r, e, s int32
	var f, t, u, v, w, x, y, z, A int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[64]))
	j = *(*int32)(unsafe.Add(a, _consts[65]))
	c = m.T0[j].(func(*base.Module, int32, int32) int32)(m, 1, i<<2+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[66]))
	n = m.T0[l].(func(*base.Module) int32)(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	p = *(*int32)(unsafe.Add(a, _consts[65]))
	b = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 1, 704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	d = b + 84
	Fn8603(m, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = b + 48
	Fn8600(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	t = *(*int32)(unsafe.Add(a, _consts[67]))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = u
	w = *(*int32)(unsafe.Add(a, uint32(l0)+856))
	x = *(*int32)(unsafe.Add(a, uint32(w)+164))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	A = m.G0
	m.G0 = A + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
}
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, i, j, f, g, k, b, l, c, n, d, o, p, q, r int32
	var s int32
	var t, u, v, w, x int64
	e = l0
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[64]))
	f = j << 2
	g = (f + 20) & -8
	k = *(*int32)(unsafe.Add(a, _consts[68]))
	b = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, 1, g+f+72, e)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
b:
	s = m.G0
	m.G0 = s + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	c = g + b
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	n = *(*int32)(unsafe.Add(a, _consts[69]))
	d = m.T0[n].(func(*base.Module) int32)(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = t
	u = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = u
	v = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = v
	w = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = w
	x = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = x
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+28))
	m.T0[q].(func(*base.Module, int32, int32, int32))(m, b, l1, l2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, d, k, v, b, w, x, y, z, l, A, n, e, f, g int32
	var B, o, h, p, C, D, q, E, r, i, s, t, u, F int32
	_, _ = x, C
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if c != 0 {
		goto a
	}
b:
	return 0
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = v + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(w) <= uint32(b) {
		goto d
	}
	l = d
e:
	A = 44
	*(*uint8)(unsafe.Add(a, uint32(b+l+15))) = uint8(A)
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = Fn27955(m, e)
	a = m.M
	g = b + f
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(g) < uint32(B) {
		r = b
		i = f
		s = g
		t = e
		u = n
		goto f
	}
	o = f
	h = g
	p = e
g:
	C = Fn11736(m, l1, h, 0)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = E
	i = o
	s = h
	t = p
	u = q
f:
	if i != 0 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = s
	goto b
c:
	k = Fn27955(m, c)
	a = m.M
	o = k
	h = k
	p = c
	goto g
d:
	x = Fn11736(m, l1, b, 0)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = z
		goto e
	}
h:
	return 0
i:
	base.MemoryCopy(m, r+u+16, t, i)
	goto j
}
func Fn8958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, d, e, f, o, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	switch h {
	case 0:
		goto a
	default:
	case 2:
		goto d
	case 4:
		goto e
	case 5:
		goto f
	}
b:
	d = -1
	if l5 == 8 {
		c = d
		goto c
	}
	e = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = l1 + e
	if l5 == e {
		goto g
	}
	f = 1
h:
	Fn8924(m, 0, f, 9272984, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto i
	}
	c = d
c:
	m.G0 = b + 16
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(l2+l3))) = l1
	c = 0
	goto c
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if n != 1718383203 {
		goto b
	}
	goto a
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if k == 26220 {
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+16)))
	if l == 29551 {
		goto a
	}
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	if i^1702390125|(j^100) != 0 {
		goto b
	}
	goto a
g:
	f = 2
	goto h
i:
	return 0
}
func Fn9243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, g, j, k, b, c, e, f, d, h, l, n int32
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = k
	c = l1 + 16
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if e&4 != 0 {
		goto d
	}
	if e&8 != 0 {
		goto e
	}
	n = Fn27941(m, c, 10, b)
	a = m.M
	return n
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	b = i - g
	c = j + g
	goto c
d:
	f = Fn27941(m, c, 13, b)
	a = m.M
	d = Fn27941(m, c, 10, b)
	a = m.M
	if f == 0 {
		goto a
	}
	if d == f+1 {
		goto a
	}
	if uint32(d) < uint32(f) {
		goto f
	}
	h = 0
g:
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e&-13 | 8
		return f
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e & -5
	return d
a:
	if d != 0 {
		goto h
	}
	return 0
f:
	h = d
	goto g
e:
	l = Fn27941(m, c, 13, b)
	a = m.M
	return l
}
func Fn9393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, h, d, i, j, e, b, n, f, o, p, k, q, r, s int32
	var t, l, u int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 48 <= uint32(h-d) {
		goto d
	}
	i = 64
	j = h - c
	if uint32(j) <= uint32(i) {
		goto e
	}
	e = j
f:
	b = Fn9485(m, e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + e
	*(*int32)(unsafe.Add(a, uint32(b))) = b - -64
	f = b + 16
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	Fn11252(m, f, 16, 7285, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = p
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = Fn11283(m, k, q, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+9)))
	if t == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u + 1
b:
	return
c:
	k = g
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 48
	f = d
	goto g
e:
	e = i
	goto f
a:
	return
}
func Fn9524(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, d, c, n, o, f, g, e, h, p, i, q, j, r int32
	_ = o
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[28]))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	c = Fn10019(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	o = base.B2i32(uint32(d) < uint32(l0))
	if uint32(d) < uint32(l0) {
		goto c
	}
	f = 8438533
d:
	if l0 == l1 {
		goto e
	}
	g = f
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	if uint32(d) < uint32(l0) {
		goto g
	}
	e = l1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if e == 1 {
		goto i
	}
	h = 8580241
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn11872(m, 8682149, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = q - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	if i&128 != 0 {
		goto k
	}
	Fn9438(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	f = 8446148
	goto d
e:
	g = 8401187
	goto f
g:
	e = l0
	goto h
i:
	h = 9355702
	goto j
k:
	Fn27978(m, c)
	a = m.M
	goto b
}
func Fn9646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, c, h, i, b, j, d, e, k, l, n, o, p, q, f, r int32
	_, _ = h, n
	g = m.G0
	c = g - 16
	m.G0 = c
	h = 25636348
	i = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	b = Fn9485(m, l3&-8+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[70])) = i
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn9648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, c, i, j, d, b, k, e, f, l, n, o, p, q, r, g int32
	var s int32
	_, _ = i, o
	h = m.G0
	c = h - 16
	m.G0 = c
	i = 25636348
	j = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = l0
	if l4 != 0 {
		goto c
	}
	d = 2
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	b = Fn9485(m, l3&-8+24)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	e = b + 16
	if l3 != 0 {
		goto e
	}
f:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+e))) = uint8(f)
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, f)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if q&64 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	g = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[70])) = j
	m.G0 = c + 16
	return
c:
	d = 3
	goto d
a:
	return
e:
	base.MemoryCopy(m, e, l2, l3)
	goto f
}
func Fn9649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, h, i, b, j, d, e, k, l, n, o, p, q, f, r int32
	_, _ = h, n
	g = m.G0
	c = g - 16
	m.G0 = c
	h = 25636348
	i = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, _consts[70])) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	b = Fn9485(m, l3&-8+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	d = b + 16
	if l3 != 0 {
		goto c
	}
d:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3+d))) = uint8(e)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = *(*int32)(unsafe.Add(a, uint32(k)+24))
	n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, b, c, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	f = q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[70])) = i
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn9704(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, U, V, j, W, X, g, d, v, w, x, k, y, Y, Z int32
	var aa, e, l, z, ab, A, ac, ad, ae, h, B, C, af, D, ag, E int32
	var i, ah, ai, aj, ak, F, al, G, H, n, o, I, am, J, an, K int32
	var p, L, q, N, ao, O, P, r, s, Q, ap, R, aq, S, t, T int32
	var u, b int32
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if U != 515 {
		b = c
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if V&1 != 0 {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if W != 64 {
		b = c
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if X != 6 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = *(*int32)(unsafe.Add(a, _consts[71]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+260))
	k = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if v == k {
		goto f
	}
	e = v
	l = w
g:
	z = *(*int32)(unsafe.Add(a, uint32(l)+264))
	ab = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ab == e {
		goto h
	}
	h = e
	B = l
i:
	C = *(*int32)(unsafe.Add(a, uint32(B)+84))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if af != h {
		goto j
	}
	D = 16
	ag = Fn11669(m, d+D, h, C+D, h)
	a = m.M
	if ag != 0 {
		goto k
	}
	E = 3
l:
	i = E
b:
	if i != 2 {
		b = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if ai != 64 {
		b = c
		goto a
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aj != 64 {
		b = c
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if ak != 6 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if al != 3 {
		b = c
		goto a
	}
	G = F + 16
	H = 8486121
	if G == H {
		goto m
	}
	n = G
	o = H
	I = 3
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[72]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[72]))))
	if J == K {
		goto o
	}
	q = J - K
c:
	if q == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if ao != 3 {
		b = c
		goto a
	}
	O = N + 16
	P = 8483238
	if O == P {
		goto q
	}
	r = O
	s = P
	Q = 3
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[72]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[72]))))
	if R == S {
		goto s
	}
	u = R - S
d:
	b = base.B2i32(u == 0)
a:
	return b
f:
	y = 16
	Y = Fn11669(m, d+y, k, x+y, k)
	a = m.M
	if Y != 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[71]))
		aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
		e = aa
		l = Z
		goto g
	}
	i = 1
	goto b
h:
	A = 16
	ac = Fn11669(m, d+A, e, z+A, e)
	a = m.M
	if ac != 0 {
		ad = *(*int32)(unsafe.Add(a, _consts[71]))
		ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
		h = ae
		B = ad
		goto i
	}
	i = 2
	goto b
j:
	i = 0
	goto b
k:
	E = 0
	goto l
m:
	q = 0
	goto c
t:
	q = 0
	goto c
o:
	p = 1
	L = I - p
	if L != 0 {
		n = n + p
		o = o + p
		I = L
		goto n
	}
	goto t
p:
	return 1
q:
	u = 0
	goto d
e:
	u = 0
	goto d
s:
	t = 1
	T = Q - t
	if T != 0 {
		r = r + t
		s = s + t
		Q = T
		goto r
	}
	goto e
	goto e
}
func Fn9746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, B, i, C, d, D, E, j, k, F, e, f, G, H, l, n int32
	var I, o, p, q, r, s, t, J, g, u, v, b, w, c, K, x int32
	var y, z, A int32
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if B != 2 {
		goto c
	}
	d = l0 + 48
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if D == 6 {
		goto d
	}
	j = 1
	k = Fn9542(m, d, j)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if k == 0 {
		o = d
		p = j
		goto e
	}
	e = k
f:
	f = l0 - -64
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if G == 6 {
		goto g
	}
	l = 2
	n = Fn9542(m, f, l)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if n != 0 {
		g = n
		goto b
	}
	o = f
	p = l
e:
	q = 4
	r = o
	s = p
	t = 9
h:
	Fn9525(m, t, s, 0, q, r)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	return
b:
	u = 16
	v = e + u
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = g + u
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if v == w {
		goto i
	}
	K = base.B2i32(uint32(b) < uint32(c))
	if uint32(b) < uint32(c) {
		goto j
	}
	x = c
k:
	y = Fn27942(m, v, w, x)
	a = m.M
	if y != 0 {
		goto l
	}
	z = base.B2i32(uint32(c) < uint32(b)) - K
m:
	A = z
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	return
c:
	i = 2
	Fn9524(m, i, i)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		q = 0
		r = h
		s = h
		t = 1
		goto h
	}
a:
	return
d:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	e = E
	goto f
g:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	g = H
	goto b
i:
	A = 0
	goto n
j:
	x = b
	goto k
l:
	z = y
	goto m
}
func Fn9748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, G, o, H, d, I, J, p, q, K, e, f, L, N, r, s int32
	var O, t, u, v, w, x, y, P, g, z, A, b, B, c, Q, h int32
	var i, j, C, R, D, S, E, k, F, l int32
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if G != 2 {
		goto e
	}
	d = l0 + 48
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if I == 6 {
		goto f
	}
	p = 1
	q = Fn9542(m, d, p)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if q == 0 {
		t = d
		u = p
		goto g
	}
	e = q
h:
	f = l0 - -64
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if L == 6 {
		goto i
	}
	r = 2
	s = Fn9542(m, f, r)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if s != 0 {
		g = s
		goto c
	}
	t = f
	u = r
g:
	v = 4
	w = t
	x = u
	y = 9
j:
	Fn9525(m, y, x, 0, v, w)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	return
c:
	z = 16
	A = e + z
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = g + z
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if A == B {
		goto k
	}
	Q = base.B2i32(uint32(b) < uint32(c))
	if uint32(b) < uint32(c) {
		goto l
	}
	h = c
m:
	if h == 0 {
		goto b
	}
	i = A
	j = B
	C = h
n:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[72]))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[72]))))
	if D == E {
		goto o
	}
	l = D - E
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	return
e:
	o = 2
	Fn9524(m, o, o)
	a = m.M
	H = m.ExcPending
	if H == 0 {
		v = 0
		w = n
		x = n
		y = 1
		goto j
	}
a:
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	e = J
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	g = N
	goto c
k:
	l = 0
	goto d
b:
	l = base.B2i32(uint32(c) < uint32(b)) - Q
	goto d
l:
	h = b
	goto m
o:
	k = 1
	F = C - k
	if F != 0 {
		i = i + k
		j = j + k
		C = F
		goto n
	}
	goto b
	goto b
}
func Fn9769(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, c, j, d, k, l, n, f, o, g, p, q, r, h, s int32
	var e, t int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if j != 6 {
		goto d
	}
	Fn9768(m, l0, l1, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if l2 != b {
		goto e
	}
	e = l2
b:
	Fn11796(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	Fn9768(m, l0, l1, h)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = b
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if d&65280 != 0 {
		goto f
	}
	f = d
g:
	if f&255 == 6 {
		goto h
	}
	g = Fn9554(m, b, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		h = g
		goto c
	}
	Fn9530(m, 2, 4, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = b
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	f = n
	goto g
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	h = o
	goto c
a:
	return
}
func Fn9857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, g, h, o, e, i, p, j, q, c, r, k, s, l int32
	var n, t, u int32
	f = 0
	if l1 == f {
		goto a
	}
	b = l0 + l1
	d = f
b:
	g = d + (b - 1)
	if uint32(g) < uint32(l0) {
		goto c
	}
	h = d - 1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if o == 47 {
		d = h
		goto b
	}
	e = h
d:
	i = e + (b - 1)
	if uint32(i) < uint32(l0) {
		goto e
	}
	j = e - 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if q != 47 {
		e = j
		goto d
	}
	c = j
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c+b))))
	if r != 47 {
		goto g
	}
	k = c - 1
	if uint32(l0) <= uint32(b+k) {
		c = k
		goto f
	}
	s = 47
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(s)
	return 1
a:
	return 0
c:
	u = 47
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(u)
	return 1
e:
	p = 46
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	return 1
g:
	l = l1 + c
	n = 1
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(l+l0+n))) = uint8(t)
	return l + n
}
func Fn10015(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, o, p, q, g, r, h, i, j, k, d, l, s int32
	var n int32
	b = *(*int32)(unsafe.Add(a, _consts[28]))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e != 1 {
		goto c
	}
	k = c
d:
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if l0 != 0 {
		goto e
	}
f:
	if d == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	return s + 16
a:
	n = 9355702
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return n
b:
	if l0 != 0 {
		goto a
	}
	return 9355702
h:
	if l0 != 0 {
		goto a
	}
	return 9355702
c:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+24)))
	if o&252 == 204 {
		goto i
	}
	h = c
	i = e
j:
	j = 1
	if uint32(j) < uint32((i-j)&255) {
		goto h
	}
	k = h
	goto d
i:
	p = *(*int32)(unsafe.Add(a, _consts[73]))
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = *(*int32)(unsafe.Add(a, uint32(p+q<<2)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = g
	i = r
	goto j
e:
	if d != 0 {
		goto k
	}
	l = 9355702
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto f
k:
	l = 9158084
	goto l
g:
	return 9355702
}
func Fn10019(m *base.Module) int32 {
	a := m.M
	var f, e, j, g, k, l, n, o, d, b, h, p, q, r, s, t int32
	var c, u, v, i int32
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if j == 1 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if k&252 != 204 {
		d = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[73]))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l+n<<2)))
	d = o
a:
	b = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if h != 0 {
		goto d
	}
	if b == 0 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		i = b
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 1
	return b
c:
	return i
b:
	c = Fn9459(m)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto e
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1852399981
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c
	goto c
d:
	if b == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+4))
	q = Fn9843(m, p, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
e:
	return 0
}
func Fn10109(m *base.Module, l0 int32) {
	a := m.M
	var i, d, c, j, f, k, l, g, b, p, n, q, h, e, o, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = (i + 7) & -8
	c = *(*int32)(unsafe.Add(a, _consts[74]))
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(d) <= uint32(j-f) {
		goto a
	}
	k = d + 16
	l = j - c
	if uint32(l) < uint32(k) {
		goto b
	}
	g = l
c:
	b = Fn9485(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, _consts[74])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + g
	n = b + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = n + d
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = q
	e = n
e:
	if h != 0 {
		goto f
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if o&1 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	return
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = f + d
	h = i
	e = f
	goto e
b:
	g = k
	goto c
d:
	return
f:
	base.MemoryFill(m, e, int32(0), h)
	goto g
h:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(r+o))) = e
	return
}
func Fn10385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, f, p, q, c, r, s, g, t, u, d, v, h int32
	var w, i, x, y, z, e, A, j, B, k, C, D, E int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n == 12 {
		goto d
	}
	f = b
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if r == 12 {
		goto f
	}
	g = c
g:
	Fn10386(m, f, p, g, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if v == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	if i != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = l0 + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if A == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	k = B - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	if k != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11795(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	return E + 56
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	f = o
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s
	goto g
a:
	return 0
}
func Fn10456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, d, n, o, p, f, b, q, g, e, r, h, s int32
	var i int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = o + p
	b = Fn9485(m, f&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	g = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != 0 {
		base.MemoryCopy(m, g, d+16, e)
	} else {
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = r + 1
	if h != 0 {
		base.MemoryCopy(m, g+e, c+16, h)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k&n&512 | 22
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = l0 + s
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 262
	return l1 + 28
}
func Fn10503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, b, j, d, k, l, c, n, o, e, f int32
	var p int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + i
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch j {
	case 0:
		goto a
	default:
	case 10:
		goto b
	}
c:
	c = Fn9460(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	e = c
e:
	f = g + h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	return l1 + 28
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto c
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	e = l
	goto e
d:
	return 0
}
func Fn10680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, b, n, c, f, o, p, q, r, d, e, s int32
	var g, t, u, v int32
	var w int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if i < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
b:
	u = Fn10582(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10604(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9481(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10582(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, b, n, c, f, o, p, q, r, d, e, s int32
	var g, t, u, v int32
	var w int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if i < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
b:
	u = Fn10584(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10606(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9481(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10584(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, b, n, c, f, o, p, q, r, d, e, s int32
	var g, t, u, v int32
	var w int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if i < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
b:
	u = Fn10585(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10608(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9481(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10585(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, b, n, c, f, o, p, q, r, d, e, s int32
	var g, t, u, v int32
	var w int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if i < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
b:
	u = Fn10592(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10613(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9481(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10592(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, b, n, c, f, o, p, q, r, d, e, s int32
	var g, t, u, v int32
	var w int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if i < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
b:
	u = Fn10593(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10614(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9481(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10593(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, b, n, c, f, o, p, q, r, d, e, s int32
	var g, t, u, v int32
	var w int64
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if i < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + l
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n != 10 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f - 1
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if g&65280 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
b:
	u = Fn10594(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10615(m, l0, l1)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return j
	}
a:
	return 0
d:
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn9481(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10594(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, j, f, k, l, d, n, o, b, p, q, r, e, s int32
	var t, g, u, v, w, x int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = k + l
	n = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = *(*int32)(unsafe.Add(a, uint32(n)+36))
	b = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, f, 2, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b != 0 {
		goto d
	}
	Fn10862(m, c, f, d, l1, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = m.G0
	m.G0 = x + 32
	return w + 28
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q == 15 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if t&33554431 != 0 {
		goto g
	}
	g = 0
h:
	Fn10428(m, b, g, l1, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+r)+8)) = 1
	goto b
f:
	Fn10428(m, b, 0, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
g:
	g = e
	goto h
}
func Fn10873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, c, k, d, e, l, n, o, b, p, f, q, r, s int32
	var t, u, v, w, g, x, y, z int32
	_, _ = n, r
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if k == 6 {
		goto e
	}
	b = Fn11646(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto f
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if t != 0 {
		goto c
	}
	Fn10091(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	g = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn9438(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = m.G0
	m.G0 = z + 32
	return y + 28
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[75]))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, d+16, e)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto b
	}
a:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, b+16, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, o, p, e, q, f, r, s, g, h, i, t, j, u int32
	var c, v, k, w, l, x, y, z int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + n
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if d == 12 {
		goto d
	}
	e = l1 + 8
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + q
	if d == 10 {
		g = b
		h = f
		i = e
		goto b
	}
	Fn11863(m, 8, 8783037, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn10723(m, b, f, 2, l1, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = e
e:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	c = l0 + u
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if v == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	l = w - 1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn11795(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
b:
	Fn10605(m, g, h, 2, l1, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = i
	goto e
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	g = p
	h = l0 + o
	i = l1 + 8
	goto b
a:
	return 0
}
func Fn11010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, e, l, n, o, d, p, q, r, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E, F, g, G, H, h, b, I, c, J, K int32
	var L, i, j, k, N int32
	var O int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = l0 + f
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	switch l {
	case 0:
		goto c
	default:
		d = e
	case 10:
		goto d
	}
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	switch p - 1 {
	case 0:
		goto e
	case 1, 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	default:
		h = 0
	}
m:
	b = h
a:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto n
	}
	i = 6
	j = b
o:
	k = l0 + I
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	return N + 28
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	d = o + 8
	goto b
c:
	Fn10097(m, f, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = 25636024
		goto b
	}
p:
	return 0
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Fn11511(m, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[71]))
	if F != 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+192))
	h = H
	goto m
k:
	C = *(*int32)(unsafe.Add(a, _consts[71]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	b = D
	goto a
j:
	A = *(*int32)(unsafe.Add(a, _consts[71]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+184))
	b = B
	goto a
i:
	y = *(*int32)(unsafe.Add(a, _consts[71]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+120))
	b = z
	goto a
h:
	w = *(*int32)(unsafe.Add(a, _consts[71]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	b = x
	goto a
g:
	u = *(*int32)(unsafe.Add(a, _consts[71]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	b = v
	goto a
f:
	s = *(*int32)(unsafe.Add(a, _consts[71]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+172))
	b = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, _consts[71]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+168))
	b = r
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(g)+188))
	b = G
	goto a
n:
	c = Fn9460(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(K)
	O = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	i = 262
	j = c
	goto o
}
func Fn11053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, f, g, n, o, p, q, h, i, r, c, s, d, t int32
	var u, b, j, v int32
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = k + l
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g == e {
		goto a
	}
	i = g
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, _consts[79]))
	d = *(*int32)(unsafe.Add(a, _consts[80]))
	if uint32(s-d) < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[80])) = d + c
	b = d
	j = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	return l1 + 28
a:
	n = *(*int32)(unsafe.Add(a, _consts[78]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o+q*24)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = h
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = Fn10053(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		j = 262144
		goto d
	}
	return 0
}
func Fn11241(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, h, c, i, d, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	Fn11220(m, l0, 0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+192))
	if b == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if h&64 == 0 {
		goto b
	}
	c = b - 48
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b-44)))
	if k&-1008 != 0 {
		goto b
	}
	Fn11207(m, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	Fn11796(m, l0+56)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn11796(m, l0+72)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if p != 0 {
		goto f
	}
g:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if 2 <= uint32(r) {
		goto h
	}
c:
	Fn11595(m, l0)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = m.G0
	m.G0 = x + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	Fn11591(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
f:
	Fn11796(m, l0+88)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn11312(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn9438(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn11243(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, A, B, b, c, o, p, C, j, q, D, E, d, r, F, s int32
	var G, H, I, e, f, t, u, J, k, v, K, L, g, w, N, O int32
	var P, x, h, l, Q, y, i, n, R int32
	z = m.G0
	m.G0 = z - 32
	A = m.G0
	if A < 0 {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+196)))
	if B&16 != 0 {
		goto i
	}
	b = l0
j:
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if o == c {
		i = c
		goto a
	}
	if o == 1 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if q == 0 {
		i = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = E
	r = q
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if F == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	G = m.G0
	m.G0 = G - 32
	H = m.G0
	if H < 0 {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(s)+196)))
	if I&16 != 0 {
		goto n
	}
	e = s
o:
	f = 0
	t = *(*int32)(unsafe.Add(a, uint32(e)+132))
	if t == f {
		h = f
		goto b
	}
	if t == 1 {
		goto p
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+136))
	v = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if v == 0 {
		h = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g = L
	w = v
q:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if N == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	P = Fn11243(m, O)
	a = m.M
	if P == 0 {
		goto d
	}
	l = 1
e:
	Q = m.G0
	m.G0 = Q + 32
	if l == 0 {
		goto c
	}
	n = 1
f:
	R = m.G0
	m.G0 = R + 32
	return n
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	n = 1
	goto f
a:
	n = i
	goto f
k:
	p = *(*int32)(unsafe.Add(a, uint32(b)+136))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p)+196)))
	if C&16 == 0 {
		b = p
		goto j
	}
	i = 1
	goto a
r:
	i = c
	goto a
c:
	y = r - 1
	if y != 0 {
		d = d + (D<<1&8 ^ 24)
		r = y
		goto l
	}
	goto r
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	l = 1
	goto e
b:
	l = h
	goto e
p:
	u = *(*int32)(unsafe.Add(a, uint32(e)+136))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+196)))
	if J&16 == 0 {
		e = u
		goto o
	}
	h = 1
	goto b
g:
	h = f
	goto b
d:
	x = w - 1
	if x != 0 {
		g = g + (K<<1&8 ^ 24)
		w = x
		goto q
	}
	goto g
	goto g
}
func Fn11334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, b, p, k, q, g, h, r, l, s, i, j, t, n, f int32
	var o, c int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = p & 4
	if k != 0 {
		goto c
	}
	if uint32(e) <= uint32(b) {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = b
	j = s + b*24 + 8
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if t != 0 {
		f = i
		goto b
	}
	n = i + 1
	if e != n {
		i = n
		j = j + 24
		goto d
	}
	c = d
a:
	return c
b:
	if uint32(e) <= uint32(f) {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto e
	}
	c = o + f*24
	goto a
c:
	if uint32(e) <= uint32(b) {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = b
	h = q + b<<4 + 8
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		f = g
		goto b
	}
	l = g + 1
	if e != l {
		g = l
		h = h + 16
		goto f
	}
	c = d
	goto a
e:
	return o + f<<4
}
func Fn11440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, j, b, k, l, g, n, o, p, h, d, e, q, r, s, i int32
	var t, u, v, w, f, x int32
	_ = t
	c = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+244))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Fn10032(m, l, g, n, b+16, c, c, c, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if p != 8 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if d == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+256))
	if e == 0 {
		goto b
	}
	if e != 8496 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != q {
		goto c
	}
b:
	r = *(*int32)(unsafe.Add(a, _consts[44]))
	if r != 0 {
		f = c
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	i = 0
	t = Fn10001(m, i, i, 8586393, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = c
d:
	Fn11796(m, b+16)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		m.G0 = b + 32
		return f
	}
a:
	return 0
c:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, b+16, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = v
	goto d
}
func Fn11570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, b, j, d, k, l, c, e, n, f int32
	g = *(*int32)(unsafe.Add(a, _consts[81]))
	if g != 0 {
		goto a
	}
	b = 25637016
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	d = 8486119
d:
	k = Fn11779(m, 9272390, 1, l2+16, j, d, 5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto e
	}
	c = 0
	e = base.B2i32(l1 != c)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if l1 != 0 {
		goto f
	}
	f = 8548
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25640944
	return b
a:
	h = Fn9493(m, 1, 92)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto b
	}
e:
	return 0
c:
	d = 8481698
	goto d
f:
	f = 8547
	goto g
}
func Fn11594(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, v, w, x, e, f, g, y, c, h, z, i, A, j int32
	var k, l, d, B, C, D, E, b, F, n, G, o, H, p, I, q int32
	var r, J int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if s == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t != 10 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = *(*int32)(unsafe.Add(a, uint32(w)+184))
	e = *(*int32)(unsafe.Add(a, uint32(x+(l1-l0-32)>>2)))
	if e == 0 {
		goto d
	}
	d = e
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if B&33554431 == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn10104(m, C+24, d)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
b:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if E == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	n = F - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 26 {
		goto g
	}
	q = b
	r = o
h:
	if r&-1008 != 0 {
		goto a
	}
	Fn11207(m, q)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
a:
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if g != 0 {
		goto i
	}
j:
	l = 0
k:
	d = l
	goto e
i:
	y = *(*int32)(unsafe.Add(a, uint32(f)+104))
	c = y
	h = g * 24
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if z != 0 {
		goto m
	}
n:
	j = 24
	k = h - j
	if k != 0 {
		c = c + j
		h = k
		goto l
	}
	goto j
m:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == l1-l0 {
		l = i
		goto k
	}
	goto n
c:
	return
f:
	Fn11795(m, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto c
	}
	return
g:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if H&2 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = p
	r = I
	goto h
}
func Fn11709(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, o, p, e, g, h, i, f, j, k, q, c, b, r, s int32
	var l int32
	n = m.G0
	d = n - 16
	m.G0 = d
	if uint32(l0) <= 9 {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(p)
	e = l0
	g = 0
	h = d + 15
b:
	i = 1
	f = h - i
	j = 10
	k = base.I32_div_u_s(e, j)
	q = e - k*j | 48
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(q)
	c = g + i
	if 9 < uint32(e) {
		e = k
		g = c
		h = f
		goto b
	}
	b = Fn9485(m, c&-8+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	if c != 0 {
		goto d
	}
e:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b+c+16))) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 534
	l = b
f:
	m.G0 = d + 16
	return l
a:
	o = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[82])))
	l = o
	goto f
c:
	return 0
d:
	base.MemoryCopy(m, b+16, f, c)
	goto e
}
func Fn11736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, g, c, h, e, i, k, l, n, o, b, p, j, q, r, s int32
	var t, f int32
	d = (l1 + 4112) & -4096
	g = d - 17
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = p + 16
	if l2 != 0 {
		goto c
	}
	s = Fn9487(m, c, d, j)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = s
d:
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
		return 1
	}
e:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	goto e
b:
	h = 239
	if uint32(l1) <= uint32(h) {
		goto g
	}
	e = g
h:
	i = e&-24 + 24
	if l2 != 0 {
		goto i
	}
	n = Fn9485(m, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = n
j:
	if b == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 1
g:
	e = h
	goto h
i:
	k = Fn9497(m, i)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto j
	}
a:
	return 0
c:
	q = Fn9501(m, c, d, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
	goto d
}
func Fn11814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, d, n, b, e, f, o, p, g, q, r, s, c, t, u int32
	var h, i, j, v int32
	var w int64
	k = 25637248
	l = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[33])) = l
	d = *(*int32)(unsafe.Add(a, uint32(l0-28)))
	if d != 0 {
		goto b
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	v = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(l2))) = (v - j) >> 4
	return 0
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0-32)))
	b = n
	e = d * 24
d:
	f = b + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o == 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if p == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[33]))
	q = *(*int32)(unsafe.Add(a, _consts[34]))
	if g == q {
		goto e
	}
	c = g
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = w
	u = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = u + 16
a:
	h = 24
	i = e - h
	if i != 0 {
		b = b + h
		e = i
		goto d
	}
	goto c
e:
	Fn11217(m, k)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		s = *(*int32)(unsafe.Add(a, _consts[33]))
		c = s
		goto f
	}
	return 0
}
func Fn11945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = 0
	d = m.G0
	b = d - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn8924(m, 0, 2, 8571341, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
c:
	m.G0 = b + 16
	return
a:
	Fn9523(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	return
}
func Fn11973(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, c, d, l, e, f, g, n, h, o, p, q, r, s int32
	var t, i, u, v, w, x, y, z, A, B, C, D, E, F int32
	_ = r
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[84]))
	if b == 0 {
		goto b
	}
	c = 69
	d = Fn27947(m, b, c)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l == c {
		goto e
	}
	e = 0
f:
	if e == 0 {
		goto g
	}
h:
	o = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if o != 7 {
		goto i
	}
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, _consts[87]))
	if i == u {
		goto b
	}
	Fn11314(m, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[87]))
	x = Fn11278(m, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
k:
	F = m.G0
	m.G0 = F + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = *(*int32)(unsafe.Add(a, _consts[85]))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn11950(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto l
	}
c:
	goto k
e:
	e = d
	goto f
g:
	f = 101
	g = Fn27947(m, b, f)
	a = m.M
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if n == f {
		goto m
	}
	h = 0
n:
	if h == 0 {
		goto b
	}
	goto h
m:
	h = g
	goto n
i:
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+296))
	r = Fn9854(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if t != 7 {
		goto b
	}
	goto j
a:
	return
l:
	D = *(*int32)(unsafe.Add(a, _consts[88]))
	Fn11961(m, D, 8716, l0)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn12319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, c, l, n, d, b, e, o, f, g, h, p, q, r, i int32
	if l0 == 0 {
		goto c
	}
	Fn12313(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k != 0 {
		goto d
	}
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = l2 & b
	e = int32(uint32(l2) >> (uint(b) % 32))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e & b
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = int32(uint32(l2)>>7) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = int32(uint32(l2)>>4) & b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = o&8087648 | l2&133921791
	f = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+276)) = e&6 | int32(uint32(l2)>>24)&f
	g = l2 ^ -1
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = int32(uint32(g)>>12) & b
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = int32(uint32(g)>>(uint(f)%32)) & b
e:
	h = Fn12344(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if h != 0 {
		goto f
	}
	i = 0
g:
	return i
c:
	return 0
a:
	return 0
d:
	if l0 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = 1
	c = l2 & 256
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = base.B2i32(int32(uint32(c)>>8) == 0)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	*(*int32)(unsafe.Add(a, uint32(l0)+360)) = l&6889572 | l2&74000869
	if c != 0 {
		goto i
	}
j:
	if l2&524288 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	if d == 0 {
		goto b
	}
	Fn12155(m, d, 0)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
h:
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = 8811
	goto j
f:
	q = Fn12316(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = q
	goto g
}
func Fn12326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l9
	Fn12327(m, l0, 0, l1, l2, l3, l4, l5, l6, l7, l8, l9)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn12426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, e, f, i, j, k, l, d, n, o, p, q, r int32
	var c int64
	if l1 != 0 {
		goto c
	}
d:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[g].(func(*base.Module, int32) int32)(m, 52)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	goto d
a:
	return 0
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	if l0 == e {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if f == 0 {
		goto b
	}
	i = Fn12158(m, f, l1, -1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = i
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	if d != 0 {
		goto h
	}
	Fn12414(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
b:
	k = Fn12622(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, _consts[90]))
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, _consts[91]))
	if o == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, _consts[91]))
	m.T0[p].(func(*base.Module, int32))(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return b
i:
	return b
j:
	return b
}
func Fn12460(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, k, b, l, f, n, g, o, h, p, q, i, r, s, t, u int32
	var c, j int32
	var d int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto d
	}
	j = e
e:
	return j
d:
	k = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[k].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		c = 0
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 18
	f = Fn12622(m, 8873668)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[r].(func(*base.Module, int32))(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	j = c
	goto e
a:
	return 0
f:
	g = Fn12622(m, 8708488)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[p].(func(*base.Module, int32))(m, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
h:
	c = b
	goto b
}
func Fn12502(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var f, c, b, e, g, h, i, j, a int32
	f = 0
	if l0 == f {
		a = f
	} else {
		c = 1
		b = int32(*(*uint8)(unsafe.Add(d, uint32(l1))))
		if uint32((b-48)&255) < 10 {
			a = c
		} else {
			if uint32((b&223-65)&255) < 26 {
				a = c
			} else {
				if uint32(b-45) < 2 {
					a = c
				} else {
					if b == 95 {
						a = c
					} else {
						if b == 126 {
							a = c
						} else {
							e = base.I32_extend8_s(b)
							g = *(*int32)(unsafe.Add(d, uint32(l0)+36))
							if g&1 != 0 {
								h = (e - 91) & 255
								if 35 <= uint32(h) {
									a = 0
								} else {
									i = int32(*(*uint8)(unsafe.Add(d, uint32(h)+uint32(_consts[93]))))
									a = i
								}
							} else {
								if g&4 == 0 {
									a = 0
								} else {
									if e < 33 {
										a = 1
									} else {
										if e == 33 {
											a = 0
										} else {
											j = int32(*(*uint8)(unsafe.Add(d, uint32(b)+uint32(_consts[94]))))
											a = j
										}
									}
								}
							}
						}
					}
				}
			}
		}
	}
	return a & 255
}
func Fn12552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, i, b, j, g, k, l, n, o, h, p, q, r, c, s, t int32
	var e, u, v, w, f int32
	_ = u
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	if l3 == d {
		f = d
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	if l1 != j {
		f = d
		goto c
	}
	g = Fn12550(m, l3, l2, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if g < 0 {
		goto d
	}
	if l0 == 0 {
		goto a
	}
	if g != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	e = 0
	u = Fn12533(m, l0, t, 513, 2, l2, e, e, e, 9323753, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = w
c:
	m.G0 = b + 16
	return f
b:
	return 0
d:
	if l0 != 0 {
		goto e
	}
	c = 0
	Fn12202(m, c, c, c, 23, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto a
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if l&2 != 0 {
		goto f
	}
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12202(m, h, p, q, 23, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12324(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, s, f, p, A, B, t, C, g, h, q, u, i, D, l, E int32
	var F, v, G, H, I, J, d, n, w, j, r, x, k, K, o, L int32
	var N, y, O, P, Q, R, e, z, S, b int32
	c = 0
	if l2 == c {
		b = c
		goto a
	}
	if l0 == 0 {
		goto e
	}
	f = l0
f:
	p = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if p == 0 {
		goto g
	}
h:
	if l1 == 0 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if B == 13 {
		b = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	if t != 0 {
		goto i
	}
	g = 0
j:
	if p == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(p)+44))
	if h == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = 0
	D = m.G0
	l = D - 16
	m.G0 = l
	if h == i {
		d = i
		goto b
	}
	if q == 0 {
		d = i
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if E == 0 {
		d = i
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	v = 0
	G = Fn12224(m, F, q, g, u, v)
	a = m.M
	H = Fn12225(m, h, q, g, u, G, l+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if I == v {
		d = i
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(H)+16))
	d = J
b:
	m.G0 = l + 16
	if d != 0 {
		z = d
		goto k
	}
d:
	n = 0
	w = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if w == n {
		b = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(w)+44))
	if j == 0 {
		b = n
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 0
	K = m.G0
	o = K - 16
	m.G0 = o
	if j == k {
		e = k
		goto c
	}
	if r == 0 {
		e = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if L == 0 {
		e = k
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+16))
	y = 0
	O = Fn12224(m, N, r, g, x, y)
	a = m.M
	P = Fn12225(m, j, r, g, x, O, o+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if Q == y {
		e = k
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(P)+16))
	e = R
c:
	m.G0 = o + 16
	if e == 0 {
		b = n
		goto a
	}
	z = e
k:
	S = *(*int32)(unsafe.Add(a, uint32(z)+40))
	b = base.B2i32(uint32(S-3) < 2)
a:
	return b
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	if s == 0 {
		b = c
		goto a
	}
	f = s
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if A == 0 {
		b = c
		goto a
	}
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = C
	goto j
}
func Fn12581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, l, g, n, h, i, o, e, f, j, p, k, q, r, c int32
	b = 0
	if l0 == b {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if g != 0 {
		goto g
	}
h:
	h = l0 + 36
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i == 0 {
		e = h
		goto c
	}
	Fn12233(m, i, 8831, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = h
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if j != 0 {
		goto i
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)+48))
	if k == 0 {
		goto d
	}
	Fn12233(m, k, 8831, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r
a:
	return c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if l == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	e = l0 + 36
	goto c
g:
	Fn12233(m, g, 8830, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto h
	}
b:
	return 0
i:
	Fn12233(m, j, 8830, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn12638(m *base.Module, l0 int32) int32 {
	e := m.M
	var h, i, a, b, j, k, f, s, l, n, t, o, u, c, g, p int32
	var q, r, d int32
	h = 0
	if l0 == h {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if i == 0 {
		goto d
	}
	a = l0
	b = i
	j = h
e:
	k = a + 1
	if 0 <= base.I32_extend8_s(b) {
		c = k
		goto b
	}
	f = -1
	s = int32(*(*int8)(unsafe.Add(e, uint32(k))))
	if -65 < s {
		d = f
		goto a
	}
	l = a + 2
	n = 224
	if b&n != n {
		c = l
		goto b
	}
	t = int32(*(*int8)(unsafe.Add(e, uint32(l))))
	if -65 < t {
		d = f
		goto a
	}
	o = 240
	if b&o == o {
		goto f
	}
	c = a + 3
b:
	g = j + 1
	p = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	if p != 0 {
		a = c
		b = p
		j = g
		goto e
	}
	q = 0
	if q < g {
		goto g
	}
	r = q
h:
	d = r
a:
	return d
c:
	return -1
d:
	return 0
f:
	if b&248 != 240 {
		d = f
		goto a
	}
	u = int32(*(*int8)(unsafe.Add(e, uint32(a)+3)))
	if -65 < u {
		d = f
		goto a
	}
	c = a + 4
	goto b
g:
	r = g
	goto h
}
func Fn12731(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, i, f, j, b, g, k, l, h, d, n, o, p, q, r, s int32
	var t, u, c int32
	if l0 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if e == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != 0 {
		c = e
		goto a
	}
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j == f {
		c = f
		goto a
	}
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = *(*int32)(unsafe.Add(a, uint32(g)+212))
	if 1 < k {
		c = b
		goto a
	}
	if b == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		c = b
		goto a
	}
	h = b
e:
	d = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n == 0 {
		h = d
		goto e
	}
	c = b
a:
	return c
b:
	c = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	goto b
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	return u
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)+56))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if o < p {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 3 {
		c = b
		goto a
	}
	r = Fn12730(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
	if r < 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != 3 {
		goto d
	}
	goto g
h:
	return 0
}
func Fn12807(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, k, i, f, l, n, g, o, c, p, q, j, d, e, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h < b {
		goto b
	}
	if b <= 0 {
		goto c
	}
	if 268435455 < uint32(b) {
		goto d
	}
	i = 1
	f = int32(uint32(b+i)>>(uint(i)%32)) + b
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	n = *(*int32)(unsafe.Add(a, _consts[95]))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l, f<<3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	j = g
	d = q
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d + 1
	*(*int64)(unsafe.Add(a, uint32(j+d<<3))) = -1
	return d
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	e = 0
	Fn12202(m, e, e, e, 14, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return -1
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	j = k
	d = h
	goto g
c:
	f = 4
	goto e
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 2
	c = 0
	Fn12202(m, c, c, c, 14, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return -1
}
func Fn12881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, o, b, h, p, i, j, q, r, k, s, t, l int32
	var u, d, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 < e {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = l1
	if l1 <= 0 {
		goto c
	}
d:
	return
a:
	f = e
	c = l1*24 + 20
	g = l1
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	b = o + c
	h = b - 16
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p&1 != 0 {
		goto f
	}
	d = f
g:
	n = g + 1
	if n < d {
		f = d
		c = c + 24
		g = n
		goto e
	}
	goto b
f:
	i = b - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto j
	}
k:
	l = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d = u
	goto g
h:
	q = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[q].(func(*base.Module, int32))(m, j)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto i
	}
l:
	return
j:
	s = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[s].(func(*base.Module, int32))(m, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto l
	}
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto d
}
func Fn12929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var n, b, o, e, f, c, p, d, q, r, s, g, t, u, v, h int32
	var i, j, w, k, x, y, l, z, A int32
	_ = q
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l2 != 0 {
		goto c
	}
	if l3 == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 1 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch f - 2 {
	case 0, 19, 20, 21, 22:
		goto f
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		d = e
		goto d
	case 2, 3, 12:
		c = 36
		goto b
	case 4, 5, 6:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15, 23:
		goto j
	case 24:
		goto k
	default:
	}
	if f != 2000 {
		d = e
		goto d
	}
k:
	c = 20
b:
	p = *(*int32)(unsafe.Add(a, uint32(l3+c)))
	d = p
d:
	q = Fn12938(m, b+12, l3, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = Fn12636(m, s, 9297678)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	h = d
	i = g
l:
	j = Fn12636(m, i, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	k = Fn12636(m, j, 9343065)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	Fn12930(m, l0, 2, l1, h, 0, k, l5, l6, l7, l8)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if l != 0 {
		goto m
	}
e:
	m.G0 = b + 16
	return
c:
	Fn12939(m, b+12, l0, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = l2
	i = v
	goto l
i:
	c = 32
	goto b
g:
	c = 16
	goto b
j:
	c = 24
	goto b
f:
	c = 12
	goto b
h:
	c = 52
	goto b
a:
	return
m:
	z = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[z].(func(*base.Module, int32))(m, l)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, e, s, h, i, c, t, f, g int32
	var d, u, v, j, w, x, y, z int32
	_ = l
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn12938(m, b+28, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn12622(m, 9295799)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn12636(m, o, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn12636(m, q, 9343065)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if l2 == 0 {
		g = l3
		goto c
	}
	if l3 != 0 {
		g = l3
		goto c
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	switch i - 2 {
	case 0, 19, 20, 21, 22:
		goto f
	case 1, 7, 8, 9, 10, 11, 16, 17, 18:
		f = h
		goto d
	case 2, 3, 12:
		c = 36
		goto b
	case 4, 5, 6:
		goto g
	case 13:
		goto h
	case 14:
		goto i
	case 15, 23:
		goto j
	case 24:
		goto k
	default:
	}
	if i != 2000 {
		f = h
		goto d
	}
k:
	c = 20
b:
	t = *(*int32)(unsafe.Add(a, uint32(l2+c)))
	f = t
d:
	g = f
c:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l7
	Fn12946(m, l0, g, l1, 2, d, d, d, e, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j != 0 {
		goto l
	}
m:
	if e != 0 {
		goto n
	}
e:
	m.G0 = b + 32
	return
a:
	return
i:
	c = 32
	goto b
g:
	c = 16
	goto b
j:
	c = 24
	goto b
f:
	c = 12
	goto b
h:
	c = 52
	goto b
l:
	w = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[w].(func(*base.Module, int32))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto m
n:
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[y].(func(*base.Module, int32))(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn12979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, e, b, H, n, o, p, I, J, f, c, K, q, r, s int32
	var L, t, N, O, u, v, h, i, P, Q, w, R, S, g, d, T int32
	var x, y, z, U, A, V, W, B, C, j, k, X, D, l, E, Y int32
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto g
	}
	if l1 != 0 {
		goto h
	}
i:
	l = 0
d:
	E = l
j:
	Y = m.G0
	m.G0 = Y + 32
	return E
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = l1
k:
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	switch H - 6 {
	case 0, 1, 2:
		goto l
	default:
	case 11:
		goto m
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != 0 {
		e = D
		goto k
	}
	goto i
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = m.G0
	m.G0 = R - 32
	S = m.G0
	if S < 0 {
		goto n
	}
	if w != 0 {
		goto o
	}
p:
	j = 0
e:
	k = j
q:
	X = m.G0
	m.G0 = X + 32
	if k != 0 {
		l = k
		goto d
	}
	goto a
m:
	if l0 == b {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if n&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n | 1
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	I = m.G0
	m.G0 = I - 32
	J = m.G0
	if J < 0 {
		goto s
	}
	if p != 0 {
		goto t
	}
u:
	h = 0
f:
	i = h
v:
	P = m.G0
	m.G0 = P + 32
	Q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q ^ 1
	if i == 0 {
		goto a
	}
	l = i
	goto d
r:
	E = e
	goto j
s:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	f = p
w:
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	switch K - 6 {
	case 0, 1, 2:
		goto x
	default:
	case 11:
		goto y
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if v != 0 {
		f = v
		goto w
	}
	goto u
x:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = Fn12979(m, l0, O)
	a = m.M
	if u != 0 {
		h = u
		goto f
	}
	goto b
y:
	if l0 == c {
		goto z
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if q&1 != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r == 0 {
		goto b
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q | s
	L = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = Fn12979(m, l0, L)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N ^ s
	if t == 0 {
		goto b
	}
	h = t
	goto f
z:
	i = f
	goto v
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g = w
A:
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if d == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	switch T - 6 {
	case 0, 1, 2:
		goto B
	default:
	case 11:
		goto C
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if C != 0 {
		g = C
		goto A
	}
	goto p
B:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = Fn12979(m, l0, W)
	a = m.M
	if B != 0 {
		j = B
		goto e
	}
	goto c
C:
	if l0 == d {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if x&1 != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 0 {
		goto c
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x | z
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	A = Fn12979(m, l0, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = V ^ z
	if A == 0 {
		goto c
	}
	j = A
	goto e
D:
	k = g
	goto q
}
func Fn13047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	c = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[c].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int64)(unsafe.Add(a, uint32(b))) = 2000
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = Fn12968(m, k+48, 10, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, p, q, r, 16, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		return 0
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, f, g, h, 16, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
c:
	return b
}
func Fn13052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	var c int64
	d = *(*int32)(unsafe.Add(a, _consts[89]))
	b = m.T0[d].(func(*base.Module, int32) int32)(m, 36)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = 26
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = *(*int32)(unsafe.Add(a, uint32(k)+16))
	n = Fn12968(m, l+48, 10, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 <= n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, q, r, s, 16, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[u].(func(*base.Module, int32))(m, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		return 0
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12202(m, g, h, i, 16, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	return b
}
func Fn13106(m *base.Module, l0 int32) int32 {
	e := m.M
	var g, b, a, n, h, i, o, f, j, c, p, k, l, d, q, r int32
	g = 0
	if l0 == g {
		goto d
	}
	b = g
e:
	a = l0 + b
	n = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	h = n - 9
	if int32(1)<<(uint(h)%32)&8388627 != 0 {
		goto f
	}
	i = 0
g:
	if i != 0 {
		goto h
	}
	o = Fn27955(m, a)
	e = m.M
	f = o + a
	j = f - 1
	if uint32(j) <= uint32(a) {
		d = f
		goto a
	}
	c = j
i:
	p = int32(*(*uint8)(unsafe.Add(e, uint32(c))))
	k = p - 9
	if 23 < uint32(k) {
		goto b
	}
	if int32(1)<<(uint(k)%32)&8388627 == 0 {
		goto b
	}
	l = c - 1
	if uint32(a) < uint32(l) {
		c = l
		goto i
	}
	d = a + 1
a:
	if b != 0 {
		goto c
	}
	if d != f {
		goto c
	}
	return 0
d:
	return 0
j:
	return q
f:
	i = base.B2i32(uint32(h) <= 23)
	goto g
h:
	b = b + 1
	goto e
k:
	d = c + 1
	goto a
b:
	goto k
c:
	q = Fn12621(m, a, d-l0-b)
	e = m.M
	r = m.ExcPending
	if r == 0 {
		goto j
	}
	return 0
}
func Fn13235(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, d, l, n, e, o int32
	f = m.G0
	b = f - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 2 {
		e = c
		goto d
	}
	Fn13200(m, l0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 2 {
		e = d
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, b+32)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8591548
	Fn13163(m, l0, 23, 9313814, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = base.B2i32(o == 0)
	goto a
}
func Fn13240(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, d, l, n, e int32
	var o float64
	f = m.G0
	b = f - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 3 {
		e = c
		goto d
	}
	Fn13195(m, l0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 3 {
		e = d
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, b+32)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8591548
	Fn13163(m, l0, 23, 9313814, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
d:
	o = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_floor(o)
	goto a
}
func Fn13241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, d, l, n, e int32
	var o float64
	f = m.G0
	b = f - 48
	m.G0 = b
	if l0 == 0 {
		goto a
	}
	if l1 != 1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if h <= 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 3 {
		e = c
		goto d
	}
	Fn13195(m, l0, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 3 {
		e = d
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8813760
	Fn13163(m, l0, 11, 9313814, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503715
	Fn13163(m, l0, 12, 9313814, b+32)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8591548
	Fn13163(m, l0, 23, 9313814, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto a
d:
	o = *(*float64)(unsafe.Add(a, uint32(e)+16))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = base.F64_ceil(o)
	goto a
}
func Fn13266(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, e, h, q, b, r, i, s, j, t, u, k, v, w int32
	var x, y, z, c, l, n, o, p, A int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 2 <= g {
		goto d
	}
e:
	return
d:
	d = g
	e = f
	h = f
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(q+e)))
	if b == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 18 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if s == 18 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto g
	}
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 0 {
		goto i
	}
b:
	x = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[x].(func(*base.Module, int32))(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = z
a:
	l = 1
	n = h + l
	o = c - l
	if n < o {
		d = c
		e = e + 4
		h = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(p+o<<2)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto e
g:
	t = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[t].(func(*base.Module, int32))(m, j)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto h
	}
c:
	return
i:
	v = *(*int32)(unsafe.Add(a, _consts[92]))
	m.T0[v].(func(*base.Module, int32))(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn13290(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, e, f, g, k, l, b, n, h, i, o, p, q, r, c int32
	j = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if j != 49 {
		c = -6
		goto b
	}
	if l0 == 0 {
		goto c
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if e == d {
		goto d
	}
	g = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto f
	}
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l, 1, 7120)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	h = 0
	base.MemoryFill(m, b+8, h, int32(7112))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	i = Fn13288(m, l0, 15)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if i == 0 {
		c = h
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[q].(func(*base.Module, int32, int32))(m, p, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = i
b:
	return c
c:
	return -2
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	f = 8967
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	g = f
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8968
	goto g
a:
	return 0
h:
	return -4
}
func Fn13331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, g, l, c, n, o, d, p, q, e, r, s, t, h, u int32
	var v, w, i, x, y, z, f, b, A int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto f
	}
	g = -1
	if l0 == 0 {
		f = g
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		f = g
		goto b
	}
	c = 0
	if l0 == c {
		d = c
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		d = c
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	d = o
e:
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if p != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = m.T0[q].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if e < 0 {
		goto g
	}
	if e != 0 {
		goto c
	}
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8983107, 27, 8539652)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 20, 229, h, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = -1
d:
	A = m.G0
	m.G0 = A + 32
	return b
f:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = f
	goto d
c:
	if 16385 <= uint32(l3) {
		goto h
	}
	y = Fn13693(m, l0, l1, l2, l3, l4)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		f = y
		goto b
	}
a:
	return 0
g:
	b = e
	goto d
h:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8983107, 33, 8539652)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 20, 334, i, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	b = -1
	goto d
}
func Fn13387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, f, i, o, g, j, p, k, d, q, r, s, e, t int32
	var u, v, w, x, y, z, A, l, B, C, D, E, F, h, G, H int32
	c = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	i = *(*int32)(unsafe.Add(a, uint32(f)+980))
	if i == c {
		d = c
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+976))
	g = o
	j = i
e:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	if l1 != p {
		goto f
	}
	d = g
c:
	if d == 0 {
		h = c
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = *(*int32)(unsafe.Add(a, uint32(f)+672))
	e = Fn15643(m, q, r, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if e == 0 {
		h = c
		goto d
	}
	u = Fn15632(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u <= 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = Fn15118(m, e, w)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x <= 0 {
		goto g
	}
	C = Fn15637(m, e, b+12)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if 0 < C {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15598(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	h = e
d:
	Fn15645(m, h)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return H
f:
	k = j - 1
	if k != 0 {
		g = g + 40
		j = k
		goto e
	}
	d = c
	goto c
a:
	return 0
g:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8987442, 5449, 8624131)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = 0
	Fn13931(m, l0, 80, 524294, l, l)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn13625(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	if l0 == c {
		goto b
	}
	a = c
c:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[97]))))
	if l0 != e {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[98])))
	return j
b:
	return 0
a:
	return l0 | 16777216
e:
	o = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[99])))
	return o
f:
	n = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[100])))
	return n
g:
	l = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[101])))
	return l
h:
	k = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[102])))
	return k
d:
	f = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[103]))))
	if f == l0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[104]))))
	if g == l0 {
		goto f
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[105]))))
	if h == l0 {
		goto g
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[106]))))
	if i == l0 {
		goto h
	}
	d = a + 40
	if d != 360 {
		a = d
		goto c
	}
	goto a
	goto a
}
func Fn13714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, e, s, t, f int32
	var b, u, v, w, x, y, c int32
	var z, A int64
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	h = Fn15882(m, l1, base.I64_extend_i32_u(l3), 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	j = Fn15882(m, l1, z, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	A = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	l = Fn15882(m, l1, A, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15884(m, l1, l0+2454, 6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15871(m, l1, 2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2484))
	if e != 0 {
		goto d
	}
e:
	f = 1
	if g != 0 {
		goto f
	}
	b = d
g:
	if b == 0 {
		c = f
		goto c
	}
	u = Fn15868(m, l1, b, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		c = f
		goto c
	}
b:
	Fn14959(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn14960(m, 8982350, 663, 8616034)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn13731(m, l0, 80, 786691)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	c = 0
c:
	return c
a:
	return 0
d:
	s = Fn15867(m, l1, e, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	goto e
f:
	b = d + 1024
	goto g
}
func Fn13826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, k, c, l, n, o, p, q, r, s, d, e, f, t int32
	var u, v, w, x, y, z, A, B, b, C, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	if h == 0 {
		goto e
	}
	if l2 != 128 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if k != 0 {
		goto c
	}
	c = Fn13781(m, l0, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if uint32(c) < 2 {
		g = c
		goto d
	}
c:
	n = Fn15882(m, l1, 12, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = Fn15871(m, l1, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = Fn15871(m, l1, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	e = 1
g:
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2656))
	t = Fn27955(m, f)
	a = m.M
	u = Fn15884(m, l1, f, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = Fn15872(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn15872(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	return 1
e:
	return 2
d:
	return g
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn14960(m, 8975409, 177, 8625431)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = b
	goto d
f:
	e = 0
	goto g
}
func Fn13843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, i, c, j, k, l, n, o, p, q, r, s, t, u int32
	var v, w, b, x, d, y, z, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	if f == 0 {
		goto d
	}
	if l2 != 128 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+2284))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2436))
	if i != 0 {
		goto b
	}
	c = Fn13781(m, l0, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if uint32(c) < 2 {
		e = c
		goto e
	}
b:
	k = Fn15882(m, l1, 44, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	n = Fn15871(m, l1, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+2244))
	r = Fn15885(m, l1, p, q, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	t = Fn15872(m, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		d = 1
		goto f
	}
c:
	Fn14959(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14960(m, 8975409, 969, 8841983)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	Fn13931(m, l0, 80, 786691, b, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	Fn15841(m, y, 8975409, 975)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+2240)) = 0
	e = d
e:
	return e
d:
	return 2
a:
	return 0
}
func Fn13849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, c, k, d, b, e, l, n, f, o, p, q, r, g int32
	var s, t int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + e
	if 4 <= uint32((b-e)&255) {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2252)))
	if p != b {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+1896))
	*(*uint8)(unsafe.Add(a, uint32(t)+768)) = uint8(b)
	return 1
b:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1648, 8685657)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 50, 110, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1655, 8685657)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 47, 232, f, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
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
	Fn14960(m, 8975409, 1667, 8685657)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = 0
	Fn13931(m, l0, 47, 232, g, g)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	return 0
}
func Fn13853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, j, k, b, c, l, d, n, o, e, p, q, r, s, f, t int32
	var u, v, g, h int32
	if l2 != 16384 {
		goto c
	}
	g = 1
d:
	return g
b:
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+2108)) = h
	return h
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2096))
	if i != 1 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(d)+116))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+40)))
	if o&8 == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto b
	}
g:
	Fn14959(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1797, 8443861)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 50, 110, f, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8975409, 1793, 8443861)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	b = 110
	c = 0
	Fn13931(m, l0, b, b, c, c)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
h:
	u = Fn13954(m, l0, l4, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
	goto d
f:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(772 <= e)&base.B2i32(e != 65536) != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn13872(m *base.Module, l0 int32) {
	a := m.M
	var c, f, g, b, h, i, s, d, j, t, k, u, l, v, n, o int32
	var p, e, q, w, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	f = c & 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 4 <= uint32(c) {
		goto b
	}
	p = g
c:
	e = p + 12
	q = f
d:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w & -4
	r = q - 1
	if r != 0 {
		e = e + 36
		q = r
		goto d
	}
a:
	return
b:
	b = g
	h = c & -4
e:
	i = b + 12
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	d = -4
	*(*int32)(unsafe.Add(a, uint32(i))) = s & d
	j = b + 48
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t & d
	k = b + 84
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u & d
	l = b + 120
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v & d
	n = b + 144
	o = h - 4
	if o != 0 {
		b = n
		h = o
		goto e
	}
	if f == 0 {
		goto a
	}
	p = n
	goto c
}
func Fn13966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, e, l, f, c, i, j, n, o, b, g, p, k, q, r, s int32
	var t, d int32
	h = l2
	e = 0
	l = m.G0
	f = l - 16
	m.G0 = f
	if h == 257 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int64)(unsafe.Add(a, uint32(b)+300)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(h)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+266)))
	*(*uint16)(unsafe.Add(a, uint32(b)+296)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(b)+264)) = uint16(g)
	p = g + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+266)) = uint16(p)
	k = 12
	q = Fn15867(m, l1, k, f+k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto b
	}
	s = Fn15881(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		d = e
		goto b
	}
d:
	d = 1
b:
	m.G0 = f + 16
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int64)(unsafe.Add(a, uint32(c)+300)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = 0
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+288)) = uint8(i)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+266)))
	*(*uint16)(unsafe.Add(a, uint32(c)+296)) = uint16(j)
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(j)
	n = Fn15882(m, l1, 1, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto d
	}
	d = e
	goto b
a:
	return 0
}
func Fn14011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, d, e, f, q, i, r, s, t, u, g, j, k, l, v, w int32
	var n, x, y, b, c, z, A, h, B, o int32
	p = m.G0
	d = p - 16
	m.G0 = d
	e = 400
	f = 1533
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+136))
	if i == 0 {
		b = e
		c = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	t = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, r, s, d+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		b = e
		c = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 255 < uint32(g) {
		b = e
		c = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	*(*int32)(unsafe.Add(a, uint32(j)+256)) = g
	k = 786691
	l = 1540
	v = Fn15882(m, l1, 65279, 2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		b = k
		c = l
		goto b
	}
	n = 1
	x = Fn15885(m, l1, j, g, n)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		o = n
		goto c
	}
	b = k
	c = l
b:
	Fn14959(m)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Fn14960(m, 8977723, c, 8443689)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = 0
	Fn13931(m, l0, -1, b, h, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = h
c:
	m.G0 = d + 16
	return o
a:
	return 0
}
func Fn14021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, b, h, i, j, k, f, l, n, o, p, q, r, s, t int32
	var c, u, v, w, x, y, d int32
	var z int64
	e = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	z = int64(*(*int32)(unsafe.Add(a, uint32(l0)+2096)))
	h = Fn15882(m, l2, z, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	n = Fn16099(m, l1, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn15885(m, l2, p, n, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, x, 8977723, 4677)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	d = 1
b:
	m.G0 = b + 16
	return d
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4663, 8411429)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn13931(m, l0, 80, 786691, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = e
	goto b
d:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8977723, 4672, 8411429)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn13931(m, l0, 80, 786691, c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, v, 8977723, 4673)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn14081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, f, k, c, l, d, e, n, g, o, p int32
	if l2 < 0 {
		goto c
	}
	b = l2
d:
	if 2147483647 <= uint32(b) {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(l) <= uint32(b) {
		goto f
	}
	if c != 0 {
		g = c
		goto b
	}
	d = 0
g:
	e = Fn15840(m, d, b+1, 8987468, 314)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e != 0 {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	return 0
c:
	if l1 != 0 {
		h = Fn27955(m, l1)
		a = m.M
		b = h
		goto d
	}
	return 0
e:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8987468, 305, 8481676)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 13, 223, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if l1 != 0 {
		goto h
	}
i:
	return 1
f:
	d = c
	goto g
h:
	if b != 0 {
		goto j
	}
k:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(o+b))) = uint8(p)
	goto i
j:
	base.MemoryCopy(m, g, l1, b)
	goto k
}
func Fn14182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, f, n, o, p, q, g, h, r, s, i, j, t, u int32
	var k, d, v, w, x, e int32
	c = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	f = 1
	if l1 == c {
		e = f
		goto c
	}
	n = Fn15101(m, l1, 9201853)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = f
		goto c
	}
	p = Fn14179(m, b+12, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	if p == h {
		d = h
		goto b
	}
	r = Fn14092(m, g, 23328664, b+8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		d = i
		goto b
	}
	j = Fn14174(m, 911, 16, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j == 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = k
b:
	Fn14084(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14126(m, g, 23328664)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = base.B2i32(x != 0)
c:
	m.G0 = b + 16
	return e
a:
	return 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = u
	goto b
}
func Fn14221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, i, e, j, k, f, l, g, n, o, h, p, q, c int32
	d = -1
	if l0 == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		c = d
		goto a
	}
	switch l1 - 79 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	if base.B2i32(l1 != 1)&base.B2i32(l1 != 128) == 0 {
		goto f
	}
g:
	if l0 == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e = i
i:
	if e != 0 {
		goto j
	}
	return 0
a:
	return c
j:
	if l0 == 0 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = o
l:
	p = Fn14237(m, h, l1, l2, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = p
	goto a
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	return n
d:
	g = 0
	if l2 < g {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	return 1
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15841(m, j, 8973402, 161)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l3 == 0 {
		goto m
	}
	f = Fn15852(m, l3, 8973402, 166)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	return base.B2i32(f != 0)
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	goto g
h:
	e = 0
	goto i
b:
	return 0
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	return 1
k:
	h = 0
	goto l
}
func Fn14296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, i, d, j, e, k, l, n, f int32
	var o, p int64
	b = Fn15839(m, 8, 8979957, 111)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
	f = 0
c:
	return f
a:
	return 0
b:
	c = Fn15839(m, 16, 8978226, 35)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	if c == 0 {
		goto f
	}
	d = Fn15839(m, 16, 8979957, 119)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto g
	}
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(d))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = -1
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n | 4096
	f = 1
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	goto e
f:
	Fn15841(m, b, 8979957, 116)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
g:
	Fn14433(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15841(m, b, 8979957, 121)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn14303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, g, b, h, e, i, j, k, c int32
	d = 0
	if l1 == d {
		c = d
		goto a
	}
	if l2 <= 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f & -2049
	*(*int32)(unsafe.Add(a, _consts[35])) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = Fn12017(m, g, l1, l2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h & -16
	e = 1
	if uint32(e) < uint32(b+e) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[35]))
	switch i - 6 {
	case 0, 1, 20, 21, 47, 59:
		goto c
	default:
	}
	if b != 0 {
		c = -1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = k | 2048
	c = 0
a:
	return c
b:
	return b
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = j | 9
	return b
}
func Fn14391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, z, c, A, B, C, D, E, F, G, o, H, I, J, p, K int32
	var L, N, O, P, Q, q, b, r, R, s, g, S, d, t, e, h int32
	var i, u, v, T, U, j, k, l, w, V, W, n, X, Y, x, y int32
	f = 0
	Fn14317(m, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn14319(m, l4)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if c == 0 {
		b = f
		goto b
	}
	if l1 == l2 {
		goto g
	}
	D = Fn14413(m, c, l1, l2, l4)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		b = f
		goto b
	}
h:
	if l0 == l3 {
		goto i
	}
	I = Fn14329(m, 0, l0, c, l3, l4)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 0 {
		goto c
	}
	p = 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if K == 0 {
		b = p
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if L != 0 {
		goto j
	}
	P = Fn14380(m, l0, l0, l3)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = P
k:
	if q != 0 {
		b = p
		goto b
	}
c:
	b = 0
b:
	if l4 != 0 {
		goto l
	}
d:
	return b
a:
	return 0
g:
	B = Fn14423(m, c, l1, l4)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto h
	}
	b = f
	goto b
i:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8985533, 22, 8878472)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 3, 524550, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	N = Fn14383(m, l0, l0, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	q = N
	goto k
l:
	r = *(*int32)(unsafe.Add(a, uint32(l4)+36))
	if r != 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l4)+24))
	s = R - 1
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = s
	g = *(*int32)(unsafe.Add(a, uint32(l4)+32))
	S = *(*int32)(unsafe.Add(a, uint32(l4)+20))
	d = *(*int32)(unsafe.Add(a, uint32(S+s<<2)))
	if uint32(g) <= uint32(d) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	e = g - d
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = t - e
	h = 1
	i = (t - h) & 15
	if e&h == 0 {
		j = e
		k = i
		goto f
	}
	u = 1
	v = e - u
	if i != 0 {
		j = v
		k = i - u
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = U
	j = v
	k = 15
f:
	if g == d+h {
		goto e
	}
	l = k
	w = j
n:
	if l == 0 {
		goto o
	}
	n = l - 1
p:
	if n != 0 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = Y
	x = 15
r:
	y = w - 2
	if y != 0 {
		l = x
		w = y
		goto n
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = d
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(l4)+36)) = r - 1
	goto d
o:
	V = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+320))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = W
	n = 15
	goto p
q:
	x = n - 1
	goto r
}
func Fn14752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, D, c, E, F, G, r, i, e, f, j, H, k, I, s, t int32
	var J, u, g, l, K, n, L, v, w, N, x, h, o, O, p, P int32
	var y, z, Q, A, q, B, C, d int32
	b = 0
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch E - 4 {
	case 0:
		goto e
	default:
		d = b
	case 2:
		goto f
	}
a:
	m.G0 = c + 16
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	d = 1
	goto a
c:
	f = e
	j = 8913406
g:
	H = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	k = Fn15801(m, H)
	a = m.M
	I = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	s = Fn15801(m, I)
	a = m.M
	if k != s {
		u = s
		goto h
	}
	t = 1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if J != 0 {
		f = f + t
		j = j + t
		goto g
	}
	u = k
h:
	if k-u == 0 {
		q = 23370112
		goto d
	}
	g = e
	l = 8913890
i:
	K = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	n = Fn15801(m, K)
	a = m.M
	L = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	v = Fn15801(m, L)
	a = m.M
	if n != v {
		x = v
		goto j
	}
	w = 1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if N != 0 {
		g = g + w
		l = l + w
		goto i
	}
	x = n
j:
	if n-x == 0 {
		q = 23370120
		goto d
	}
	h = e
	o = 8889939
k:
	O = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	p = Fn15801(m, O)
	a = m.M
	P = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	y = Fn15801(m, P)
	a = m.M
	if p != y {
		A = y
		goto l
	}
	z = 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if Q != 0 {
		h = h + z
		o = o + z
		goto k
	}
	A = p
l:
	if p-A != 0 {
		d = b
		goto a
	}
	q = 23370128
d:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B < 0 {
		d = b
		goto a
	}
	C = B
	goto b
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	if i == 0 {
		d = b
		goto a
	}
	e = i
	goto c
f:
	F = Fn15932(m, l0, c+12)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto m
	}
	if F == 0 {
		d = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if r != 0 {
		e = r
		goto c
	}
	C = 4
	goto b
m:
	return 0
}
func Fn14757(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, c, d, e, j, f, k, g, l, n, o, p, q, r int32
	var s, t, u, v, w, x int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto e
	}
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b - c
	if c < b {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		goto c
	}
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if g == 0 {
		goto d
	}
	m.T0[g].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	Fn15812(m, 8, l0, l0+36)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14786(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14787(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Fn14337(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	Fn15841(m, u, 8972899, 94)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15843(m, l0, 56, 8972899, 96)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = m.G0
	m.G0 = x + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn14767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, i, j, q, r, s, t, e, u, c, v, w, k int32
	var x, y, z, A, B, C, D, E, f, g, F, G, h, H, l, I int32
	var d int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = Fn14766(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		d = 0
		goto b
	}
	if b != 0 {
		goto e
	}
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = Fn14790(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if x == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = Fn14812(m, y, c, 0, z, k, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn14808(m, C, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D != 0 {
		l = 1
		goto i
	}
	f = 516
	g = 130
c:
	Fn14959(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn14960(m, 8972899, f, 8723545)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 16, g, h, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = h
i:
	Fn14787(m, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	d = l
b:
	return d
a:
	return 0
e:
	i = 1
	j = 0
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != i {
		e = j
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s != 1 {
		e = j
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = base.B2i32(t == 0)
d:
	if e != 0 {
		d = i
		goto b
	}
	goto f
g:
	f = 507
	g = 122
	goto c
h:
	f = 512
	g = 524304
	goto c
}
func Fn14786(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, c, h, i, j, k, l, n, b, o, d, p, q, r int32
	var s, t, u, v, w, x, y, z, A int32
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	if l0 != 0 {
		goto d
	}
e:
	A = m.G0
	m.G0 = A + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c != 0 {
		goto f
	}
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if i == 6 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	Fn14405(m, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b != 0 {
		goto j
	}
k:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14339(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14339(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15841(m, v, 8987316, 136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn15841(m, x, 8987316, 137)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15841(m, l0, 8987316, 138)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
f:
	m.T0[c].(func(*base.Module, int32))(m, l0)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		goto g
	}
a:
	return
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	Fn14820(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto i
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(o)+48))
	if d != 0 {
		goto l
	}
b:
	Fn15841(m, b, 8987316, 780)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto k
l:
	m.T0[d].(func(*base.Module, int32))(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn14790(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, j, d, k, l, n, o, p, e, q, b, r, f, s int32
	var t, u, v, w, c, x int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	if l0 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+44))
	if n == 0 {
		goto e
	}
	b = Fn15839(m, 24, 8987316, 755)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if b != 0 {
		goto f
	}
g:
	c = 0
b:
	x = m.G0
	m.G0 = x + 32
	return c
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8987316, 747, 8425262)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 16, 786690, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = 0
		goto b
	}
a:
	return 0
e:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8987316, 751, 8425262)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 786689, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = 0
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(f)+44))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u != 0 {
		goto h
	}
	Fn15841(m, b, 8987316, 763)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	c = b
	goto b
}
func Fn14810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, d, j, k, e, l, n, c, f, g, o, h, p, q, r, s int32
	var t, i, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if d == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != n {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != p {
		goto b
	}
c:
	q = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, l2, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
d:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8987316, 985, 8715037)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 16, 786689, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		return 0
	}
a:
	return 0
b:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8987316, 989, 8715037)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 16, 101, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c != f {
		goto f
	}
	g = 0
g:
	if g != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b != o {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h == 0 {
		goto c
	}
	if h == c {
		goto c
	}
	goto b
f:
	g = f
	goto g
}
func Fn14954(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, o, e, p, q, r, s, f, t int32
	var g, u, c int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn16044(m, 25696060, 9750)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if l0 < 0 {
		c = d
		goto a
	}
	if i == 0 {
		c = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[107]))
	if k == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[108]))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 1 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 & 8388607
	q = *(*int32)(unsafe.Add(a, _consts[108]))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r == 1) == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[109]))
	f = Fn15738(m, s, b+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if f == 0 {
		c = d
		goto a
	}
	g = f
e:
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = u
a:
	m.G0 = b + 16
	return c
b:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, _consts[109]))
	e = Fn15738(m, o, b+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if e != 0 {
		g = e
		goto e
	}
	goto c
	goto c
}
func Fn15011(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, c, d, e, k, l, b, n, f, g, o, p, q, r, s int32
	var h, t int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c != 0 {
		goto e
	}
f:
	if l1 != 0 {
		goto g
	}
h:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f - g
	if g < f {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15841(m, o, 8975110, 1011)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15975(m, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15841(m, b, 8975110, 1014)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h
	t = m.G0
	m.G0 = t + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if e == 0 {
		goto c
	}
	m.T0[e].(func(*base.Module, int32))(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l | 2
	goto f
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto h
}
func Fn15056(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, c, j, d, e, k, b, l, f, g, n, o, p, q, r int32
	var s int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto d
	}
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if j == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if d != 0 {
		goto e
	}
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f - g
	if g < f {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn15841(m, n, 8986275, 1569)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn15975(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	Fn15841(m, b, 8986275, 1572)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
b:
	base.MemoryFill(m, l0, int32(0), int32(152))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -1
a:
	s = m.G0
	m.G0 = s + 32
	return 1
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if e != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = 0
	goto f
g:
	m.T0[e].(func(*base.Module, int32))(m, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto h
	}
c:
	return 0
}
func Fn15146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, i, j, f, k, l, n, o, p, q, r, s, t, u, v int32
	var w, c, g, d int32
	var h int64
	b = l0 + 28
	if l1 != 0 {
		goto c
	}
	e = 0
d:
	if e == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 1 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, q, r, 8984611, 29)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	if l2 != 0 {
		goto h
	}
	v = Fn15838(m, 1, 8984611, 44)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = 0
	if c == g {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	d = 1
b:
	return d
c:
	e = b
	goto d
e:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8984611, 38, 8800016)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn14961(m, 15, 786690, f, f)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = 0
		goto b
	}
a:
	return 0
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn15843(m, n, o, 8984611, 21)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	t = Fn15855(m, l1, l2, 8984611, 43)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto i
}
func Fn15267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, w, b, j, g, k, x, l, n, o, d, p, q, h, r, y int32
	var s, t, e, z, A, B, C, u, v, D, E, F, G, i, H, I int32
	var J, f int32
	c = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	if l0 == c {
		f = c
		goto b
	}
	if l2 != 0 {
		goto g
	}
	d = 0
h:
	p = 1
	if l1 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q == 0 {
		goto c
	}
	h = l1
	r = q
i:
	y = Fn27948(m, 8990353, r)
	a = m.M
	if y == 0 {
		goto j
	}
	s = h + 20
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		h = s
		r = t
		goto i
	}
c:
	e = 0
k:
	if d|e == 0 {
		f = p
		goto b
	}
	if e == 0 {
		goto d
	}
	z = Fn15921(m, e, b+8)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	i = 0
e:
	Fn14337(m, i)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14339(m, I)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	f = 0
b:
	m.G0 = b + 16
	return f
g:
	if l1 == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		goto f
	}
	g = l1
	k = j
l:
	x = Fn27948(m, 8426733, k)
	a = m.M
	if x == 0 {
		goto m
	}
	l = g + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = l
		k = n
		goto l
	}
f:
	o = 0
n:
	d = o
	goto h
m:
	o = g
	goto n
j:
	e = h
	goto k
d:
	if d == 0 {
		goto o
	}
	B = Fn15921(m, d, b+12)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if B == 0 {
		i = u
		goto e
	}
	v = u
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = Fn15258(m, l0, D, v)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if E != 0 {
		f = p
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = G
	goto e
a:
	return 0
o:
	v = 0
	goto p
}
func Fn15286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, b, j, k, l, c, n, d, o, g, h, p, q, r, s, t int32
	var u, v, w, x, y, f, z, A, B, C, D, e int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l2 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = Fn15244(m, c, b+12, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	A = Fn14245(m, l0, 9355080)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto f
	}
	C = Fn16532(m, l0, l2, l3)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	e = C
b:
	m.G0 = b + 16
	return e
d:
	j = Fn14245(m, l0, 9355080)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		e = base.B2i32(0 < j)
		goto b
	}
a:
	return 0
e:
	g = b + 8
	h = b + 4
	if g != 0 {
		goto g
	}
h:
	if h != 0 {
		goto i
	}
j:
	r = Fn14242(m, l0, 9355080, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		f = c
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = Fn15192(m, l0, 9298344, t, l3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		f = c
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = Fn15192(m, l0, 9298338, w, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = base.B2i32(x != 0)
c:
	Fn15243(m, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = f
	goto b
g:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	goto h
i:
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	goto j
f:
	e = c
	goto b
}
func Fn15370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, d, ai, aj, ak, al, am, an, ao, ap, b, p, aq, ar, k, i int32
	var l, as, q, at, r, s, e, au, f, t, u, v, w, x, y, z int32
	var A, B, C, D, E, c, F, av, aw, n, j, o, ax, G, ay, H int32
	var I, g, az, h, J, K, L, N, O, P, Q, R, S, T, U, V int32
	var aA, aB, aC, aD, aE, aF, W int32
	var X, aG, Y, aH, Z, aa, ab, ac, aI, ad, aJ, ae, af, ag int64
	ah = m.G0
	d = ah - 384
	m.G0 = d
	ai = Fn15368(m, l0, d+320, 57, l2, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	if ai != 0 {
		goto b
	}
	W = 0
c:
	m.G0 = d + 384
	return base.B2i32(W == -1)
a:
	return 0
b:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d)+320)))
	al = ak & 252
	*(*uint8)(unsafe.Add(a, uint32(d)+320)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d)+375)))
	an = am | 128
	*(*uint8)(unsafe.Add(a, uint32(d)+375)) = uint8(an)
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+376)) = uint8(ao)
	Fn15357(m, d+256, d+320, 57)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	b = d + 256
	p = 0
	aq = m.G0
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	k = p - ar&1
	*(*int32)(unsafe.Add(a, uint32(aq-16)+12)) = k
	i = p
	X = 0
d:
	l = b + i
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	Y = base.I64_extend_i32_u(as&k) + (X + aG)
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(Y)
	q = l + 4
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	aH = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	Z = 32
	aa = base.I64_extend_i32_u(at&k) + (aH + int64(uint64(Y)>>(uint(Z)%64)))
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(aa)
	ab = int64(uint64(aa) >> (uint(Z) % 64))
	r = i + 8
	if r != 56 {
		i = r
		X = ab
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = 31
	au = *(*int32)(unsafe.Add(a, uint32(b)))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = s<<(uint(e)%32) | int32(uint32(au)>>(uint(f)%32))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t<<(uint(e)%32) | int32(uint32(u)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u<<(uint(e)%32) | int32(uint32(s)>>(uint(f)%32))
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v<<(uint(e)%32) | int32(uint32(t)>>(uint(f)%32))
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w<<(uint(e)%32) | int32(uint32(v)>>(uint(f)%32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x<<(uint(e)%32) | int32(uint32(w)>>(uint(f)%32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y<<(uint(e)%32) | int32(uint32(x)>>(uint(f)%32))
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z<<(uint(e)%32) | int32(uint32(y)>>(uint(f)%32))
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A<<(uint(e)%32) | int32(uint32(z)>>(uint(f)%32))
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B<<(uint(e)%32) | int32(uint32(A)>>(uint(f)%32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C<<(uint(e)%32) | int32(uint32(B)>>(uint(f)%32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D<<(uint(e)%32) | int32(uint32(C)>>(uint(f)%32))
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = base.I32_wrap_i64(ab)<<(uint(e)%32) | int32(uint32(E)>>(uint(f)%32))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E<<(uint(e)%32) | int32(uint32(D)>>(uint(f)%32))
	c = d + 256
	F = 0
	av = m.G0
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	n = F - aw&1
	*(*int32)(unsafe.Add(a, uint32(av-16)+12)) = n
	j = F
	ac = 0
e:
	o = c + j
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	ad = base.I64_extend_i32_u(ax&n) + (ac + aI)
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(ad)
	G = o + 4
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	aJ = int64(*(*uint32)(unsafe.Add(a, uint32(G))))
	ae = 32
	af = base.I64_extend_i32_u(ay&n) + (aJ + int64(uint64(ad)>>(uint(ae)%64)))
	*(*uint32)(unsafe.Add(a, uint32(G))) = uint32(af)
	ag = int64(uint64(af) >> (uint(ae) % 64))
	H = j + 8
	if H != 56 {
		j = H
		ac = ag
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = 31
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = I<<(uint(g)%32) | int32(uint32(az)>>(uint(h)%32))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J<<(uint(g)%32) | int32(uint32(K)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K<<(uint(g)%32) | int32(uint32(I)>>(uint(h)%32))
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L<<(uint(g)%32) | int32(uint32(J)>>(uint(h)%32))
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N<<(uint(g)%32) | int32(uint32(L)>>(uint(h)%32))
	O = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O<<(uint(g)%32) | int32(uint32(N)>>(uint(h)%32))
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P<<(uint(g)%32) | int32(uint32(O)>>(uint(h)%32))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Q<<(uint(g)%32) | int32(uint32(P)>>(uint(h)%32))
	R = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R<<(uint(g)%32) | int32(uint32(Q)>>(uint(h)%32))
	S = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S<<(uint(g)%32) | int32(uint32(R)>>(uint(h)%32))
	T = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = T<<(uint(g)%32) | int32(uint32(S)>>(uint(h)%32))
	U = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U<<(uint(g)%32) | int32(uint32(T)>>(uint(h)%32))
	V = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = base.I32_wrap_i64(ag)<<(uint(g)%32) | int32(uint32(V)>>(uint(h)%32))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = V<<(uint(g)%32) | int32(uint32(U)>>(uint(h)%32))
	aA = *(*int32)(unsafe.Add(a, _consts[112]))
	Fn15360(m, d, aA, d+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15362(m, l1, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15356(m, d+256)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15363(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15844(m, d+320, 57)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = -1
	goto c
}
func Fn15488(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, b, j, c, k, l, n, o, d, p, q, r, s, t int32
	var u, v, e, w int32
	var f int64
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto b
	}
	b = Fn15838(m, 8, 8987335, 57)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	c = base.I32_wrap_i64(f)
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	d = m.T0[o].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	if d != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+28))
	m.T0[r].(func(*base.Module, int32))(m, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15498(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15841(m, b, 8987335, 47)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	e = 0
e:
	w = m.G0
	m.G0 = w + 32
	return e
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	e = b
	goto e
}
func Fn15536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, e, g, h, i, j, k, d, l, n, o, p, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	e = Fn15524(m, l0, l1)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if e <= 0 {
		c = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if h != 2 {
		c = 0
		goto b
	}
	switch l0 - 1 {
	case 0:
		goto d
	default:
	case 6:
		goto e
	}
c:
	d = Fn15523(m, l0, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if l0 != 7 {
		c = d
		goto b
	}
	if d <= 0 {
		c = d
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = Fn16072(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = o
	c = d
b:
	m.G0 = b + 16
	return c
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l2)+28)) = 50
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2 + 40
	goto c
d:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	j = Fn16069(m, i)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = j
	goto c
}
func Fn15543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, b, l, s, t, u, v, w, x, y, z, c, e, A, f int32
	var B, n, o, C, p, q, D, E, g, F, h, i, j, k int32
	d = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	switch l0 - 7 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		k = d
	}
c:
	m.G0 = b + 16
	return k
a:
	*(*int32)(unsafe.Add(a, uint32(l2+i))) = h
	k = j
	goto c
f:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	v = Fn15941(m, u, b+12)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	if v == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y
	e = z
g:
	A = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = Fn15801(m, A)
	a = m.M
	B = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	n = Fn15801(m, B)
	a = m.M
	if f != n {
		p = n
		goto h
	}
	o = 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if C != 0 {
		c = c + o
		e = e + o
		goto g
	}
	p = f
h:
	if f-p != 0 {
		goto d
	}
	q = 1
	h = q
	i = 20
	j = q
	goto a
e:
	l = 0
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if t&6 != l {
		h = l
		i = 4
		j = 1
		goto a
	}
	k = d
	goto c
d:
	Fn14959(m)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	Fn14960(m, 8984482, 2071, 8420836)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	g = 0
	Fn14961(m, 6, 524550, g, g)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		h = g
		i = 20
		j = 0
		goto a
	}
b:
	return 0
}
func Fn15685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, d, u, v, aV, X, aW, w, k, Y, Z, aa, x, ab, ac, y int32
	var z, ad, ae, A, B, af, C, D, ag, E, F, ah, ai, aj, ak, al int32
	var am, an, ao, aX, G, ap, aq, H, ar, I, J, as, K, L, at, N int32
	var O, au, av, P, aw, ax, ay, l, az, e, b, aY, aZ, a0, f, aA int32
	var aB, Q, n, a1, g, aC, aD, aE, a2, a3, R, S, aF, aG, aH, aI int32
	var aJ, o, p, a4, c, a5, a6, a7, a8, aK, aL, T, q, a9, h, aM int32
	var aN, aO, ba, bb, U, V, aP, aQ, aR, aS, aT, r, s, aU, i, j int32
	var bc, W int32
	t = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = u - 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if aV&4 != 0 {
		goto m
	}
	if u == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	G = *(*int32)(unsafe.Add(a, uint32(aX+v<<2)))
	ap = 0
	aq = 16
	H = int32(uint32(G) >> (uint(aq) % 32))
	if H != 0 {
		goto o
	}
	ar = ap
p:
	if H != 0 {
		goto q
	}
	I = G
r:
	J = int32(uint32(I) >> 8)
	if J != 0 {
		goto s
	}
	as = 0
t:
	if J != 0 {
		goto u
	}
	K = I
v:
	L = int32(uint32(K) >> 4)
	if L != 0 {
		goto w
	}
	at = 0
x:
	if L != 0 {
		goto y
	}
	N = K
z:
	O = int32(uint32(N) >> 2)
	if O != 0 {
		goto A
	}
	au = 0
B:
	if O != 0 {
		goto C
	}
	av = N
D:
	P = v<<5 | base.B2i32(G != ap) | ar | as | at | au + base.B2i32(1 < uint32(av))
g:
	if l3 == 0 {
		goto h
	}
	if l2 != 0 {
		goto E
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	ax = l3 << 1
	if aw != 0 {
		goto F
	}
	ay = ax
G:
	l = ay
	az = ax
H:
	e = 0
	if l < az {
		W = e
		goto i
	}
	if P < l {
		W = e
		goto i
	}
	b = Fn14340(m)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	if b == 0 {
		goto h
	}
	aZ = Fn14419(m, b, 23344248, l)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	if aZ == 0 {
		i = e
		j = b
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto I
	}
	aA = 0
J:
	if aA == 0 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != 0 {
		goto L
	}
	n = 1
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Q != a1 {
		o = n
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aC < g {
		o = n
		goto c
	}
	if Q != 0 {
		goto N
	}
	aD = -1
O:
	if g < aC {
		goto j
	}
	if g <= 0 {
		goto P
	}
	aE = g<<2 - 4
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	R = aE + a2
	S = a3 + aE
	aF = g + 1
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(aH) < uint32(aG) {
		o = n
		goto c
	}
	if uint32(aG) < uint32(aH) {
		goto j
	}
	aI = 4
	aJ = aF - 1
	if 2 <= aJ {
		R = R - aI
		S = S - aI
		aF = aJ
		goto Q
	}
	p = 0
e:
	if 0 < p {
		goto R
	}
	c = b
k:
	a5 = Fn14681(m, l4, b, l0)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	if a5 == 0 {
		i = e
		j = b
		goto b
	}
	a7 = Fn14429(m, l4, 1)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	if a7 == 0 {
		i = e
		j = b
		goto b
	}
	if c != 0 {
		goto S
	}
	aK = 0
T:
	if aK == 0 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	if T != 0 {
		goto V
	}
	q = 1
W:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if T != a9 {
		r = q
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aM < h {
		r = q
		goto d
	}
	if T != 0 {
		goto X
	}
	aN = -1
Y:
	if h < aM {
		goto l
	}
	if h <= 0 {
		goto Z
	}
	aO = h<<2 - 4
	ba = *(*int32)(unsafe.Add(a, uint32(l4)))
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aO + ba
	V = bb + aO
	aP = h + 1
aa:
	aQ = *(*int32)(unsafe.Add(a, uint32(U)))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aR) < uint32(aQ) {
		r = q
		goto d
	}
	if uint32(aQ) < uint32(aR) {
		goto l
	}
	aS = 4
	aT = aP - 1
	if 2 <= aT {
		U = U - aS
		V = V - aS
		aP = aT
		goto aa
	}
	s = 0
f:
	if 0 <= s {
		goto k
	}
	i = 1
	j = b
b:
	Fn14339(m, j)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	W = i
i:
	return W
m:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < X {
		goto ab
	}
	an = t
ac:
	if u != 0 {
		goto ad
	}
	ao = 0
ae:
	P = ao
	goto g
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	w = aW
	k = v
	Y = t
	Z = X
	aa = t
af:
	if k != 0 {
		goto ag
	}
	x = -1
ah:
	ab = 0
	ac = 16
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	z = int32(uint32(y) >> (uint(ac) % 32))
	if z != 0 {
		goto ai
	}
	ad = ab
aj:
	ae = 0
	if z != 0 {
		goto ak
	}
	A = y
al:
	B = int32(uint32(A) >> 8)
	if B != 0 {
		goto am
	}
	af = ae
an:
	if B != 0 {
		goto ao
	}
	C = A
ap:
	D = int32(uint32(C) >> 4)
	if D != 0 {
		goto aq
	}
	ag = 0
ar:
	if D != 0 {
		goto as
	}
	E = C
at:
	F = int32(uint32(E) >> 2)
	if F != 0 {
		goto au
	}
	ah = 0
av:
	if F != 0 {
		goto aw
	}
	ai = E
ax:
	if k != 0 {
		goto ay
	}
	aj = ad | base.B2i32(y != ae) | af | ag | ah + base.B2i32(1 < uint32(ai))
az:
	ak = (x^-1)&32 + Y + aj
	al = 1
	am = Z - al
	if am != 0 {
		w = w + 4
		k = k - al
		Y = ak
		Z = am
		aa = x
		goto af
	}
	an = ak
	goto ac
ag:
	x = aa
	goto ah
ai:
	ad = ac
	goto aj
ak:
	A = z
	goto al
am:
	af = 8
	goto an
ao:
	C = B
	goto ap
aq:
	ag = 4
	goto ar
as:
	E = D
	goto at
au:
	ah = 2
	goto av
aw:
	ai = F
	goto ax
ay:
	aj = ab
	goto az
ad:
	ao = an
	goto ae
n:
	P = 0
	goto g
o:
	ar = aq
	goto p
q:
	I = H
	goto r
s:
	as = 8
	goto t
u:
	K = J
	goto v
w:
	at = 4
	goto x
y:
	N = L
	goto z
A:
	au = 2
	goto B
C:
	av = O
	goto D
h:
	aU = 0
	i = aU
	j = aU
	goto b
E:
	l = l2
	az = l3 << 1
	goto H
F:
	ay = aw
	goto G
a:
	return 0
I:
	aA = b
	goto J
K:
	if b != 0 {
		goto aA
	}
	aB = base.B2i32(f != 0)
aB:
	p = aB
	goto e
aA:
	aB = -1
	goto aB
L:
	n = -1
	goto M
c:
	p = o
	goto e
N:
	aD = 1
	goto O
j:
	o = aD
	goto c
P:
	p = 0
	goto e
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = a4
	goto k
S:
	aK = l4
	goto T
U:
	if l4 != 0 {
		goto aC
	}
	aL = base.B2i32(c != 0)
aD:
	s = aL
	goto f
aC:
	aL = -1
	goto aD
V:
	q = -1
	goto W
d:
	s = r
	goto f
X:
	aN = 1
	goto Y
l:
	r = aN
	goto d
Z:
	s = 0
	goto f
}
func Fn15832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, l, n, f, o, p, g, h, d, b, i, j, q, r, c int32
	var s int32
	e = 0
	if l1 == e {
		goto a
	}
	k = Fn16044(m, 25697156, 10105)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	if n == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[114]))
	if f == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if base.B2i32(p == 1) == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto a
	}
	h = g
	d = e
d:
	b = h
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l0 == 0 {
		goto c
	}
	if l0 == i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 0 {
		h = j
		d = b
		goto d
	}
a:
	return
b:
	return
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.T0[q].(func(*base.Module, int32))(m, i)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
g:
	Fn15841(m, b, 8986144, 383)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if c != 0 {
		b = c
		goto e
	}
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	goto g
}
func Fn15861(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, g, k, l, h, n, f, c, o, p, q, i, r, s int32
	var t, u, d int32
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	g = Fn27955(m, l0)
	a = m.M
	if uint32(g) <= 1 {
		goto d
	}
	f = int32(uint32(g) >> 1)
	c = Fn15838(m, f, 8977817, 274)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		d = e
		goto b
	}
	if l1 == 0 {
		goto e
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	r = Fn15860(m, c, f, b+12, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	d = c
b:
	m.G0 = b + 16
	return d
d:
	Fn14959(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn14960(m, 8977817, 270, 8629506)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 15, 121, h, h)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = e
		goto b
	}
a:
	return 0
c:
	Fn15841(m, c, 8977817, 285)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = e
	goto b
e:
	p = Fn15860(m, c, f, b+12, l0)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	d = c
	goto b
}
func Fn15939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, i, b, j, k, f, g, l, e, n, o, p, q, r, h, s int32
	var t, u, v, d int32
	c = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l0 != 0 {
		goto d
	}
e:
	d = 1
b:
	m.G0 = b + 16
	return d
d:
	j = Fn15940(m, l0, l1, 0, b+12)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		d = c
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto f
	}
	e = Fn15838(m, f, 8977195, 1647)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == 0 {
		d = c
		goto b
	}
	o = Fn15940(m, l0, l1, e, b+12)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		h = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15843(m, e, q, 8977195, 1653)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		d = c
		goto b
	}
a:
	return 0
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn15843(m, s, t, 8977195, 1658)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3))) = v
	goto e
f:
	g = Fn15839(m, 1, 8977195, 1641)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if g == 0 {
		d = c
		goto b
	}
	h = g
	goto c
}
func Fn16007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, o, p, b, q, r, s, e, f, t, u, v, w, c, g, x int32
	var d, y, z, A, h, i, j, B, C, k, D, E, l, F int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = Fn16297(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+92))
	if base.B2i32(s != 0) == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if f != 0 {
		goto e
	}
	c = e
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if g == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = 0
	y = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, x, l1, l2, l3, l4, d, d, d)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	h = A
	i = y
h:
	j = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if j != 0 {
		goto i
	}
c:
	k = i
j:
	l = k
k:
	F = m.G0
	m.G0 = F + 32
	return l
d:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = Fn16281(m, l1, l2, l3, l4)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		l = D
		goto k
	}
a:
	return 0
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = m.T0[f].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		k = 0
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	c = w
	goto f
g:
	h = c
	i = 0
	goto h
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m.T0[j].(func(*base.Module, int32))(m, B)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, w, l, b, c, e, x, n, y, z, f, g, h, o, p, q int32
	var i, r, j, s, t, A, u, v, B, C, D, d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = k - w
	if l != 0 {
		d = l
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch k {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
		d = 0
	}
a:
	return d
f:
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = C - D
	goto a
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		goto h
	}
	B = Fn27948(m, u, v)
	a = m.M
	return B
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto j
	}
	A = Fn27948(m, s, t)
	a = m.M
	return A
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = e - x
	if n != 0 {
		d = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = 0
	if e == f {
		j = f
		goto b
	}
	g = y
	h = z
	o = e
k:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if p == q {
		goto l
	}
	j = p - q
b:
	return j
l:
	i = 1
	r = o - i
	if r != 0 {
		g = g + i
		h = h + i
		o = r
		goto k
	}
	j = f
	goto b
i:
	return -1
j:
	return 1
g:
	return -1
h:
	return 1
}
func Fn16241(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, h, i, j, k, e, l, n, o, p, f, q, r, s, t int32
	var g, u, v, w, x, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == b {
		c = b
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i == 1) == 0 {
		c = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn16027(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		c = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if base.B2i32(n == 1) == 0 {
		c = b
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn16027(m, o)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		c = b
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+36))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r == 1) == 0 {
		c = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)+32))
	Fn16027(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		c = b
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)+52))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v == 1) == 0 {
		c = b
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+48))
	Fn16027(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 0
	c = 1
a:
	return c
b:
	return 0
}
func Fn16275(m *base.Module, l0 int32) {
	a := m.M
	var j, k, b, d, e, f, l, n, o, p, g, c, h, i, q, r int32
	var s, t, u, v, w int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	if l0 == 0 {
		goto b
	}
	b = l0
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d - e
	if e < d {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+28))
	m.T0[o].(func(*base.Module, int32))(m, l)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == g {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h - i
	if i < h {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn15841(m, q, 8985716, 73)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn15975(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15841(m, c, 8985716, 76)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	Fn15841(m, b, 8985716, 399)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if f != 0 {
		b = f
		goto e
	}
b:
	w = m.G0
	m.G0 = w + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn16319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, i, b, e, j, f, k, l, c, n, g, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, h int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if j&61440 != 4096 {
		c = 5
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if f == 0 {
		c = -1
		goto b
	}
	k = Fn14092(m, f, 23544564, b+8)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	c = 16
b:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = Fn16351(m, n, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if 0 < g {
		goto e
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn14084(m, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	h = 0
f:
	m.G0 = b + 16
	return h
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Fn16067(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = Fn17010(m, l0, r, c, t, u, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		h = 1
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15841(m, x, 8982197, 71)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, k, l, i, n, o, b, p, q, r, s, f, d, t, u int32
	var v, e, g, w, x, y, h int32
	j = m.G0
	c = j - 32
	m.G0 = c
	if l1 == 0 {
		goto e
	}
	if 9 <= uint32(l1) {
		goto f
	}
	g = l1*24 + 25509528
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, g, l0, l2)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = x
c:
	m.G0 = c + 32
	return h
e:
	k = Fn16887(m, 910, l0, l2|8)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		h = k
		goto c
	}
a:
	return 0
h:
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	d = 0
	if f == d {
		e = d
		goto b
	}
	if b < 0 {
		e = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if t <= b {
		e = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u+b<<2)))
	e = v
b:
	g = e
	goto g
f:
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	Fn16464(m, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[115]))
	b = Fn16455(m, o, c+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b < 0 {
		goto d
	}
	if uint32(b) < 2147483640 {
		goto h
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[116]))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0, l2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = r
	goto c
}
func Fn17032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, f, d, n, o, g, h, p, q, r, i, s, e int32
	var c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if l0 != 0 {
		goto c
	}
d:
	f = 0
e:
	d = Fn14112(m, l0, b+12, l2, 23565700)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if d == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = o - g + l2
	if 0 < h {
		goto g
	}
	i = g
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = d
a:
	m.G0 = b + 16
	return c
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		f = 1
		goto e
	}
	goto d
b:
	return 0
f:
	c = 0
	goto a
i:
	if f != 0 {
		goto j
	}
	Fn14126(m, d, 23565700)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	e = 0
	if l0 == e {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	c = e
	goto a
g:
	p = Fn14112(m, d+200, b+12, h, 23565816)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p == 0 {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = r
	goto h
j:
	c = 0
	goto a
}
func Fn17079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, g, b, f, h, i, j, k, l, n, o, c, d int32
	e = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	if base.I32_popcnt(l1) != 1 {
		goto e
	}
	switch base.I32_ctz(l1) - 4 {
	case 0, 10:
		goto f
	case 1, 11:
		c = e
		goto b
	case 2, 6, 9:
		f = e
		goto c
	default:
	case 5, 8:
		goto g
	}
e:
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8981578, 54, 8488328)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn14961(m, 57, 786691, 8960602, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
d:
	m.G0 = b + 32
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = 1
	goto d
f:
	c = 1
	goto b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h&61440 != 4096 {
		c = f
		goto b
	}
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8981578, 47, 8488328)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn14961(m, 57, 178, 8960610, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	goto d
g:
	f = 1
	goto c
a:
	return 0
}
func Fn17187(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, k, b, l, d, e, n, f, o, p, q, r, s, t int32
	var g, u, v, w, h, x int32
	c = 0
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < c {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k == 0 {
		goto b
	}
	b = Fn15855(m, l0, 416, 8974729, 68)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, b, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = t
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn15843(m, g, u, 8974729, 86)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15841(m, b, 8974729, 87)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	h = 0
h:
	x = m.G0
	m.G0 = x + 32
	return h
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = Fn15855(m, e, (n+15)&-16, 8974729, 76)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	if f == 0 {
		g = c
		goto g
	}
	goto e
f:
	h = b
	goto h
}
func Fn17189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, f, g, h, i, j, c, k, l, n, d, o, p, q, r, s int32
	var t, u, v, e int32
	var w int64
	b = 0
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	g = f&254 | l6
	*(*uint8)(unsafe.Add(a, uint32(l0)+408)) = uint8(g)
	if l1 == b {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h != l2 {
		goto c
	}
	if l2 == 0 {
		goto b
	}
	base.MemoryCopy(m, l0+28, l1, l2)
b:
	if l3 != 0 {
		goto d
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.T0[r].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto f
	}
	e = b
g:
	return e
c:
	Fn14959(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn14960(m, 8974729, 105, 8473874)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 105, c, c)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return 0
	}
a:
	return 0
d:
	if l4 == 12 {
		p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+148)) = p
		w = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0)+140)) = w
		goto e
	}
	Fn14959(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn14960(m, 8974729, 112, 8473874)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn14961(m, 57, 109, d, d)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return 0
f:
	u = Fn17196(m, l0, l5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
	goto g
}
func Fn17422(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, k, f, l, d, n, o, e, p, q, g, r, s int32
	var t int32
	var c, u, v int64
	h = m.G0
	b = h - 16
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+664)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+672)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+688)) = -1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+680)))
	j = i & 252
	*(*uint8)(unsafe.Add(a, uint32(l0)+680)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = u
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	f = l0 + 128
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if l&2 != 0 {
		goto a
	}
	e = 0
	p = Fn17391(m, f, e, e, b, 16, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = p
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = r
	v = *(*int64)(unsafe.Add(a, uint32(l0)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+620)) = v
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	t = s | 4
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(t)
	m.G0 = b + 16
	return g
a:
	d = 0
	n = Fn17389(m, f, d, d, b, 16, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = n
		goto c
	}
b:
	return 0
}
func Fn17513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, a, o, g, h, i, j, k, l, f, p, n int32
	if 1073741824 <= uint32(l3) {
		c = l1
		d = l2
		e = l3
		for {
			a = 1073741824
			o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			g = 1
			Fn17509(m, d, c, 8, a, l0+128, l0+256, l0+384, l0+32, int32(uint32(o)>>(uint(g)%32))&g)
			b = m.M
			h = c + a
			i = d + a
			j = e - a
			if e < a {
				c = h
				d = i
				e = j
				continue
			}
			break
			break
		}
		k = h
		l = i
		f = j
	} else {
		k = l1
		l = l2
		f = l3
	}
	if f != 0 {
		p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
		n = 1
		Fn17509(m, l, k, 8, f, l0+128, l0+256, l0+384, l0+32, int32(uint32(p)>>(uint(n)%32))&n)
		b = m.M
	} else {
	}
	return 1
}
func Fn17602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, j, f, c, k, g, l, n, h, d, i, o int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b = 64 - e
	if uint32(l2) <= uint32(b) {
		h = l1
		d = l2
		i = e
	} else {
		if e != 0 {
			j = l0 + 48
			if b != 0 {
				base.MemoryCopy(m, e+j, l1, b)
			} else {
			}
			Fn17603(m, l0, j, 64)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
			f = l1 + b
			c = l2 - b
		} else {
			f = l1
			c = l2
		}
		if uint32(c) < 65 {
			h = f
			d = c
			i = 0
		} else {
			k = c & 63
			if k != 0 {
				g = k
			} else {
				g = 64
			}
			l = c - g
			Fn17603(m, l0, f, l)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
			h = f + l
			d = g
			i = n
		}
	}
	if d != 0 {
		base.MemoryCopy(m, l0+i+48, h, d)
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = o + d
	return 1
}
func Fn18024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, d, o, b, p, h, q, r, s, t, u, i, v, e, w int32
	var j, k, l, f, x, y, g int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	b = Fn17007(m, d+12, l1, c, c, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if b == 0 {
		g = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 408 {
		goto c
	}
	if h == 1172 {
		goto c
	}
	Fn15598(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = c
b:
	m.G0 = d + 16
	return g
a:
	return 0
c:
	r = Fn15609(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 408 {
		goto e
	}
	e = Fn15604(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if e == 0 {
		f = 0
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k + 1
	if j < k {
		goto f
	}
	l = j
g:
	f = l
d:
	Fn15598(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		g = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	g = f
	goto b
e:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn14960(m, 8973250, 79, 8459170)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 6, 142, i, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	f = 0
	goto d
f:
	l = e
	goto g
}
func Fn18108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, g, h, b, i, j, k, c, l, d, n, o, p, e, q, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	b = Fn14083(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = Fn15264(m, l0, b+8)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d <= 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	*(*int32)(unsafe.Add(a, uint32(l4))) = 16
	return 1
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	return 1
a:
	return 0
c:
	Fn14959(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn14960(m, 8972491, 572, 8531348)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn14961(m, 57, 524301, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	Fn14959(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn14960(m, 8972491, 579, 8531348)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn14961(m, 57, 524301, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14084(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn18492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, k, c, l, n, o, h, p, q, r, s, t, i int32
	var u, v, w, j, x, y, d int32
	b = 0
	if l1 == b {
		d = b
		goto b
	}
	if l0 == 0 {
		d = b
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = *(*int32)(unsafe.Add(a, uint32(e)+44))
	c = Fn14312(m, k)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if c == 0 {
		goto d
	}
	if f == 0 {
		goto c
	}
	if g == 0 {
		goto c
	}
	q = Fn14802(m, f, g, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
c:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8982832, 155, 8531220)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn14961(m, 57, 203, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14316(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return 0
b:
	return d
a:
	return 0
d:
	Fn14959(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn14960(m, 8982832, 148, 8531220)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn14961(m, 57, 524291, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	Fn14316(m, c)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = j + 1
	if base.B2i32(0 < j) == 0 {
		d = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn14757(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	d = 1
	goto b
}
func Fn18570(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var b, c int64
	if l0 != 0 {
		goto b
	}
c:
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15487(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15843(m, g, h, 8984205, 158)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15843(m, j, k, 8984205, 159)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15843(m, n, o, 8984205, 160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15843(m, q, r, 8984205, 161)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	c = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 32
	Fn15841(m, l0, 8984205, 148)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
}
func Fn18589(m *base.Module, l0 int32) {
	a := m.M
	var j, g, d, e, f, k, l, n, o, p, q, r, h, c, i, s int32
	var t, u, v int32
	var b int64
	j = m.G0
	g = 32
	d = j - g
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = l0 + g
	Fn17071(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15841(m, l, 8988538, 131)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15843(m, o, p, 8988538, 133)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = r
d:
	c = d + 12
	i = 9201853
	s = Fn27955(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445505
	t = Fn17074(m, f, d+12, 0, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		goto e
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = 2048
	m.G0 = d + 32
	return
a:
	return
c:
	h = 0
	goto d
e:
	Fn17071(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, l, c, i, h, d, e, n, o, b, j, k, p, q, r, s int32
	var t, u, v, f int32
	g = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	if l0 == g {
		f = g
		goto c
	}
	if l1 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto a
	}
	h = l1
	d = i
	e = g
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n != 115 {
		b = e
		goto d
	}
	o = Fn27948(m, 8774342, d+1)
	a = m.M
	if o != 0 {
		b = e
		goto d
	}
	if e != 0 {
		goto f
	}
	b = h
d:
	j = h + 20
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		h = j
		d = k
		e = b
		goto e
	}
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	r = Fn15914(m, b, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if r != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = c + 16
	return f
f:
	Fn14959(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn14960(m, 8966419, 179, 8612890)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn14961(m, 57, 252, 8908320, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = 0
	goto c
a:
	f = 1
	goto c
b:
	return 0
}
func Fn18918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, w, j, b, x, k, y, z, A, B, l, C, D, E, n, c int32
	var e, F, f, G, o, p, H, q, I, d, g, J, h, K, r, s int32
	var L, t, u, v int32
	i = 0
	if l0 == i {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = w
d:
	b = Fn17910(m, j, l1, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
	v = i
f:
	return v
c:
	j = 0
	goto d
a:
	return 0
e:
	k = Fn19825(m, l0, 8808082, 8694496)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn19826(m, l0, 8932780)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z != 0 {
		goto g
	}
	l = 0
h:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B&-9 | l
	C = Fn19826(m, l0, 8932742)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C != 0 {
		goto i
	}
	n = 0
j:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E&-5 | n
	c = k
	e = 8694496
k:
	F = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = Fn15801(m, F)
	a = m.M
	G = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	o = Fn15801(m, G)
	a = m.M
	if f != o {
		q = o
		goto l
	}
	p = 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if H != 0 {
		c = c + p
		e = e + p
		goto k
	}
	q = f
l:
	if f-q == 0 {
		goto m
	}
	d = k
	g = 8894817
n:
	J = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15801(m, J)
	a = m.M
	K = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = Fn15801(m, K)
	a = m.M
	if h != r {
		t = r
		goto o
	}
	s = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if L != 0 {
		d = d + s
		g = g + s
		goto n
	}
	t = h
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if h-t == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u & -4
b:
	v = b
	goto f
g:
	l = 8
	goto h
i:
	n = 4
	goto j
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I | 1
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u | 2
	goto b
}
func Fn19138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, p, d, e, f, g, q, h, i, r, s, t, u, j, k int32
	var v, l, n, w, x, y, o, z int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i != 0 {
		goto d
	}
	j = h
	k = b
e:
	m.T0[j].(func(*base.Module, int32, int32, int32))(m, k, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if n == 0 {
		goto b
	}
	m.T0[n].(func(*base.Module, int32))(m, l)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	d = p
g:
	e = *(*int32)(unsafe.Add(a, _consts[117]))
	if e == 0 {
		goto h
	}
	g = e
i:
	m.T0[g].(func(*base.Module, int32, int32, int32))(m, d, l1, l2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
j:
	return
f:
	d = 0
	goto g
h:
	f = *(*int32)(unsafe.Add(a, _consts[118]))
	if f == 0 {
		goto j
	}
	g = f
	goto i
a:
	return
k:
	Fn14959(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn14960(m, 8983602, 70, 8462575)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	o = 0
	Fn14961(m, 57, 182, o, o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
d:
	r = m.T0[i].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = t
	k = u
	goto e
}
func Fn19204(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, l, f, d, n, o, p, q, j, g, e, r, s, t int32
	var u, k, c, v int32
	b = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == b {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if l != 1 {
		return 0
	}
b:
	f = b
c:
	d = f + h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if n != 0 {
		c = b
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	if o != 0 {
		c = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d+18))))
	if p != 0 {
		c = b
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+19))))
	if q != 0 {
		c = b
		goto a
	}
	j = f + 4
	if j != 64 {
		f = j
		goto c
	}
	g = 0
d:
	e = g + h
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e+80))))
	if r != 0 {
		c = b
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e+81))))
	if s != 0 {
		c = b
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e+82))))
	if t != 0 {
		c = b
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(e+83))))
	if u != 0 {
		c = b
		goto a
	}
	k = g + 4
	if k != 64 {
		g = k
		goto d
	}
	c = 1
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v == 0 {
	}
e:
	return c
	goto e
}
func Fn19235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, e, o, p, q, r, s, f, g int32
	var t, u, v, w, x, y, z, c int32
	_ = o
	d = 0
	h = m.G0
	b = h - 80
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 16384 {
		goto d
	}
	y = Fn19236(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = y
b:
	m.G0 = b + 80
	return c
d:
	if l1 == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	r = Fn15023(m, q, l4, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r <= 0 {
		c = d
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if g == f {
		c = d
		goto b
	}
	t = Fn15025(m, g, b+16, b+12)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = Fn19236(m, l0, l1, l2, l3, b+16, v)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	c = w
	goto b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	if j == 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = Fn15245(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	if e != 0 {
		goto f
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	c = 1
	goto b
a:
	return 0
f:
	o = Fn15111(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19384(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, i, d, e, f, j, p, g, k, l, n, q, r, s int32
	var t, u, h int32
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == c {
		h = c
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	if l1 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto c
	}
	d = l1
	e = i
	f = c
	j = c
d:
	p = Fn27948(m, 8754945, e)
	a = m.M
	if p != 0 {
		goto e
	}
	if f != 0 {
		goto f
	}
	g = d
	k = d
g:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		e = n
		f = k
		j = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
c:
	q = Fn19380(m, l0, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = q
b:
	m.G0 = b + 16
	return h
f:
	Fn14959(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn14960(m, 8966035, 148, 8610628)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	Fn14961(m, 57, 252, 8908320, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = 0
	goto b
e:
	g = j
	k = f
	goto g
a:
	return 0
}
func Fn19430(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, e, n, f, g, o, p, q, r, s, t int32
	var h, u, c, v int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	b = Fn15855(m, l0, 596, 8983411, 121)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b != 0 {
		goto e
	}
f:
	c = 0
b:
	v = m.G0
	m.G0 = v + 32
	return c
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return 0
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+588))
	if d == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	e = Fn15855(m, d, l, 8983411, 127)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = e
	if e != 0 {
		goto c
	}
	h = 133
g:
	Fn15841(m, b, 8983411, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto f
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if f == 0 {
		goto h
	}
	g = Fn15029(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	if g != 0 {
		goto i
	}
	Fn15016(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn15844(m, b+268, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+588))
	Fn15841(m, s, 8983411, 82)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 83
	goto g
h:
	c = b
	goto b
i:
	c = b
	goto b
}
func Fn19681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, a, o, g, h, i, j, k, l, f, p, n int32
	if 1073741824 <= uint32(l3) {
		c = l1
		d = l2
		e = l3
		for {
			a = 1073741824
			o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
			g = 1
			Fn19679(m, d, c, a, l0+128, l0+32, l0+256, l0+384, int32(uint32(o)>>(uint(g)%32))&g)
			b = m.M
			h = c + a
			i = d + a
			j = e - a
			if e < a {
				c = h
				d = i
				e = j
				continue
			}
			break
			break
		}
		k = h
		l = i
		f = j
	} else {
		k = l1
		l = l2
		f = l3
	}
	if f != 0 {
		p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+80)))
		n = 1
		Fn19679(m, l, k, f, l0+128, l0+32, l0+256, l0+384, int32(uint32(p)>>(uint(n)%32))&n)
		b = m.M
	} else {
	}
	return 1
}
func Fn19927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, f, g, p, b, h, i, q, r, s, t, c, j, k int32
	var l, u, v, w, n int32
	d = 23766712
	if l0 == 0 {
		b = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if e == 0 {
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(o) <= uint32(l1) {
		goto b
	}
	b = e + l1*40
a:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	i = 514
	if h&i != i {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if q != 1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = r
d:
	if l0 != 0 {
		goto g
	}
h:
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 25
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = g
	Fn19925(m, f, g)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = d
		goto a
	}
e:
	return 0
c:
	if h&1 != 0 {
		c = 0
		goto d
	}
	s = Fn19870(m, b, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto e
	}
	c = s
	goto d
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k == 0 {
		goto i
	}
f:
	v = Fn19916(m, j, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto e
	}
	n = v
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = n
	goto h
i:
	l = 0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if u == l {
		n = l
		goto j
	}
	goto f
	goto f
}
func Fn20220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, d, k, e, l, n, o, c, f, p, q int32
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.T0[i].(func(*base.Module, int32, int32, int32))(m, l0, l2, b+24)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(k) <= uint32(d) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if uint32(e) <= uint32(l2) {
		goto c
	}
	if uint32(l2+d) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8971073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 74816
	*(*int32)(unsafe.Add(a, uint32(b))) = 8645452
	Fn19851(m, 11, 9005116, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 11
a:
	m.G0 = b + 48
	return
b:
	return
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+42)))
	c = *(*int32)(unsafe.Add(a, uint32(l2+o-4)))
	f = 8
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn20218(m, n, int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(c, f), 3, p, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20263(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, e, c, o, f, g, p, h, q, i, r, j, b, s, t int32
	var u, v, k, w, x, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto a
	}
	c = e
e:
	if l1 != 0 {
		goto f
	}
	f = e
g:
	g = Fn19968(m, f, l1, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if g != 0 {
		l = g
		goto h
	}
a:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if q == 0 {
		goto c
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(i)
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if j == i {
		goto c
	}
	b = j
i:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s&16 == 0 {
		goto d
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(t)
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u != l1 {
		goto d
	}
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if k != 0 {
		b = k
		goto i
	}
c:
	w = Fn20290(m, d, l1, 0, l2)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = w
h:
	return l
j:
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if h != 0 {
		c = h
		goto e
	}
	goto a
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if o != l1 {
		goto j
	}
	f = c
	goto g
b:
	return 0
}
func Fn20326(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, e, o, f, p, g, q, b, r, s, c, h, t, u, i, j int32
	var v, k, w, l, x, y, z, A, d int32
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	p = *(*int32)(unsafe.Add(a, uint32(f)+40))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	b = g + q
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	c = r<<8 | s
	h = p - c
	if h != 0 {
		goto d
	}
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	i = t + u<<1
	if i != 0 {
		goto f
	}
g:
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(v)
	k = Fn20219(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto c
	}
	l = Fn20299(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if l != 0 {
		d = l
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f)+17)))
	if y == 0 {
		goto b
	}
	z = Fn20217(m, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	d = z
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
b:
	return
d:
	base.MemoryCopy(m, e+c, c+g, h)
	goto e
f:
	if o == 1 {
		goto h
	}
	j = 0
i:
	base.MemoryCopy(m, e+j, b, i)
	goto g
h:
	j = 100
	goto i
a:
	return
}
func Fn20440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, d, b, r, k, i, s, e, f, g, l, n, t, o, p int32
	var q, u, h int32
	c = 0
	if l1 == c {
		h = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j == 0 {
		h = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = Fn19876(m, l0, base.I64_extend_i32_u(d)+1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		h = c
		goto a
	}
	if d != 0 {
		goto c
	}
d:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(k)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[119]))))
	if s < k {
		goto e
	}
f:
	h = b
a:
	return h
b:
	return 0
c:
	base.MemoryCopy(m, b, j, d)
	goto d
e:
	if i == 91 {
		goto g
	}
	e = i
h:
	f = 1
	g = b
i:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+b))))
	if e == l {
		goto j
	}
	o = l
	p = f
k:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(o)
	q = 1
	f = p + q
	g = g + q
	goto i
g:
	e = 93
	goto h
l:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(u)
	goto f
j:
	n = f + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b+n))))
	if t != e {
		goto l
	}
	o = e
	p = n
	goto k
}
func Fn20508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, h, i, j, k, f, l, n, o, b, g, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e << 1
	c = e<<5 | 8
	h = *(*int32)(unsafe.Add(a, uint32(l0)+356))
	if uint32(h) <= uint32(l1) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if uint32(i) <= uint32(l1) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+352))
	if uint32(l1) < uint32(j) {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint32(c) <= uint32(k) {
		goto c
	}
a:
	f = Fn19877(m, l0, l1, base.I64_extend_i32_u(c))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if f != 0 {
		b = f
		goto d
	}
	Fn20066(m, l0, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if l2 != 0 {
		goto g
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
	d = b + g<<4
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l2
	return b
c:
	b = l1
	goto d
f:
	if 129 <= uint32(c) {
		goto a
	}
	goto c
b:
	return 0
g:
	Fn19857(m, l0, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto e
	goto e
}
func Fn20653(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, E, f, b, F, G, g, H, h, I, i, q, r, s, t, j int32
	var d, J, c, K, L, k, N, l, O, n, u, v, w, x, o, e int32
	var P, y, z, A, B, p, C, Q int32
	D = m.G0
	m.G0 = D - 32
	E = m.G0
	if E < 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if 1 < uint32((f-43)&255) {
		p = l0
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	F = m.G0
	m.G0 = F - 32
	G = m.G0
	if G < 0 {
		goto e
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 1 < uint32((g-43)&255) {
		j = b
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = Fn20653(m, H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = Fn20653(m, I)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if q&268435457 != 268435456 {
		goto f
	}
g:
	if g == 44 {
		goto h
	}
	s = i
i:
	d = s
j:
	J = m.G0
	m.G0 = J + 32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	K = m.G0
	m.G0 = K - 32
	L = m.G0
	if L < 0 {
		goto k
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 1 < uint32((k-43)&255) {
		o = c
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	l = Fn20653(m, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = Fn20653(m, O)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if u&268435457 != 268435456 {
		goto l
	}
m:
	if k == 44 {
		goto n
	}
	w = n
o:
	e = w
p:
	P = m.G0
	m.G0 = P + 32
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if y&268435457 != 268435456 {
		goto q
	}
r:
	if f == 44 {
		goto s
	}
	A = e
t:
	C = A
u:
	Q = m.G0
	m.G0 = Q + 32
	return C
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = p
	goto u
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = j
	goto j
v:
	if base.B2i32(q&536870913 != 536870912)&base.B2i32(r&268435457 != 268435456) != 0 {
		j = b
		goto b
	}
	if g == 44 {
		goto w
	}
	t = h
x:
	j = t
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r&536870913 != 536870912 {
		goto v
	}
	goto g
h:
	s = h
	goto i
w:
	t = i
	goto x
y:
	if base.B2i32(y&536870913 != 536870912)&base.B2i32(z&268435457 != 268435456) != 0 {
		p = l0
		goto a
	}
	if f == 44 {
		goto z
	}
	B = d
A:
	p = B
	goto a
k:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = o
	goto p
B:
	if base.B2i32(u&536870913 != 536870912)&base.B2i32(v&268435457 != 268435456) != 0 {
		o = c
		goto c
	}
	if k == 44 {
		goto C
	}
	x = l
D:
	o = x
	goto c
l:
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if v&536870913 != 536870912 {
		goto B
	}
	goto m
n:
	w = l
	goto o
C:
	x = n
	goto D
q:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z&536870913 != 536870912 {
		goto y
	}
	goto r
s:
	A = d
	goto t
z:
	B = e
	goto A
}
func Fn20672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, c, q, j, d, k, l, f, r, g, s, t, u, v, e int32
	var h, n, w, i int32
	var o int64
	b = 0
	if l1 == b {
		i = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn19876(m, l0, base.I64_extend_i32_u(p<<2+4))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c == 0 {
		i = b
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if 0 < j {
		goto d
	}
e:
	i = c
b:
	return i
a:
	return 0
d:
	d = 4
	k = b
f:
	l = 0
	f = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	if f == l {
		h = l
		goto c
	}
	r = Fn27955(m, f)
	a = m.M
	g = r + 1
	o = base.I64_extend_i32_u(g)
	if l0 != 0 {
		goto g
	}
	u = Fn19863(m, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = u
h:
	if e == 0 {
		h = 0
		goto c
	}
	if g != 0 {
		goto i
	}
j:
	h = e
c:
	*(*int32)(unsafe.Add(a, uint32(d+c))) = h
	n = k + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < w {
		d = d + 4
		k = n
		goto f
	}
	goto e
g:
	s = Fn19876(m, l0, o)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = s
	goto h
i:
	base.MemoryCopy(m, e, f, g)
	goto j
}
func Fn20680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, g, p, d, h, q, i, j, r, s, e, t, f, u int32
	var v int32
	var k, l, n int64
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch o - 168 {
	case 0, 2:
		goto d
	default:
	}
a:
	return 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g <= 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = c + 24
	h = g
e:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if p == q {
		goto f
	}
	i = h - 1
	if i != 0 {
		d = d + 48
		h = i
		goto e
	}
b:
	j = 2
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if k <= 0 {
		f = j
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = s
	l = k
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == r {
		goto a
	}
	n = l - 1
	if n != 0 {
		e = e + 4
		l = n
		goto g
	}
	f = j
c:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	v = u | f
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(v)
	goto a
f:
	f = 1
	goto c
}
func Fn20690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, b, h, i, j, e, k int32
	var c int64
	if l2 == 0 {
		return l1
	}
	f = Fn27955(m, l2)
	a = m.M
	d = f & 1073741823
	if d == 0 {
		return l1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = Fn19876(m, g, base.I64_extend_i32_u(d+53))
	a = m.M
	h = m.ExcPending
	if h != 0 {
		return 0
	}
	if b == 0 {
		return l1
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	i = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(i)
	j = 114
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	e = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	if d != 0 {
		base.MemoryCopy(m, e, l2, d)
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(d+e))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8704
	return b
}
func Fn20704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, k, l, d, b, e, n, o, f, g, h, i, p, q, r, s int32
	var j, t int32
	_ = p
	c = l2
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto c
	}
	if l1 == 0 {
		goto a
	}
	d = l1
d:
	b = d
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e&532480 == 0 {
		goto f
	}
	if e&524288 != 0 {
		goto g
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f != 114 {
		i = f
		goto b
	}
	g = b + 12
h:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		b = h
		goto e
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
i:
	t = m.G0
	m.G0 = t + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto a
k:
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
	if c != i&255 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn20704(m, l0, r, c)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j != 0 {
		d = j
		goto d
	}
	goto j
b:
	goto k
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	i = n
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = o + 8
	goto h
l:
	p = Fn20705(m, l0, d, 0)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		goto i
	}
m:
	return
}
func Fn20790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, d, h, c, i, j, k, l, n, o, e, p, q int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if b != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+21)))
	if k&4 != 0 {
		goto d
	}
	e = 0
	Fn19995(m, l0, 9355702, e, 1, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	Fn19873(m, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if g&1 == 0 {
		goto e
	}
	switch b - 100 {
	case 0:
		c = 8838418
		goto b
	case 1:
		goto f
	default:
	}
	d = 8589549
	if 28 < uint32(b) {
		c = d
		goto b
	}
	if int32(1)<<(uint(b)%32)&21037060 != 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[120])))
	c = h
b:
	Fn19995(m, l0, c, -1, 1, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn19873(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
f:
	c = 8838729
	goto b
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn19995(m, l0, l, n, 1, 14031)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
}
func Fn20959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, h, d, e, f, i, p, q, j, k, l, b, r, s, n int32
	var o int32
	if l1 != 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto a
	}
	b = l
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto e
	}
	n = b
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	*(*int32)(unsafe.Add(a, uint32(l3))) = b + 24
	return 0
a:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = o
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return 1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
		goto a
	}
	c = g
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		goto b
	}
	d = h
	e = l1
h:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f == i {
		goto i
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))))
	if p != q {
		goto b
	}
j:
	j = 1
	d = d + j
	e = e + j
	goto h
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k != 0 {
		c = k
		goto g
	}
	goto a
i:
	if f != 0 {
		goto j
	}
	b = c
	goto d
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = s
	goto f
}
func Fn20993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, k, c, l, f, n, g, o, p, q, r, s, d int32
	var e int32
	h = m.G0
	b = h - 112
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != 0 {
		e = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	j = Fn19861(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	e = 0
c:
	m.G0 = b + 112
	return e
a:
	return 0
d:
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19866(m, b+8, l1, l2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(f+n))) = uint8(g)
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == g {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if p&4 != 0 {
		goto b
	}
	q = Fn19879(m, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
f:
	if d != 0 {
		e = d
		goto c
	}
	goto e
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = s
	goto f
}
func Fn21277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, e, c, s, k, t, u, l, v, i, d, n, o, b, w int32
	var p, f, x, q, r, j int32
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = g
	if l2 == g {
		f = g
		goto a
	}
	h = l1
	e = l2
c:
	c = Fn21278(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	if c == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = base.B2i32(i == d)
	if i == d {
		f = n
		goto a
	}
	o = i - d
	if uint32(o) < uint32(e) {
		goto f
	}
	b = e
g:
	if b != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + d
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = w + b
	p = e - b
	if p != 0 {
		h = h + b
		e = p
		goto c
	}
	f = n
a:
	x = *(*int32)(unsafe.Add(a, uint32(l3)))
	if x != 0 {
		goto j
	}
	q = 81
k:
	if f != 0 {
		goto l
	}
	r = 0
m:
	j = r
b:
	return j
d:
	return 0
e:
	k = 27
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(t) < uint32(u) {
		j = k
		goto b
	}
	l = 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if v&l == 0 {
		f = l
		goto a
	}
	j = k
	goto b
f:
	b = o
	goto g
h:
	base.MemoryCopy(m, c+d+16, h, b)
	goto i
j:
	q = 0
	goto k
l:
	r = q
	goto m
}
func Fn21341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, i, j, k, l, n, e, o, p, q, r int32
	var s, t int32
	_ = s
	f = m.G0
	b = f - 1040
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if g&1 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if h&8 == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if d != 0 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k <= 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn21452(m, l1, l0, 8951508, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if e == -1 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+236)))
	if o != 3 {
		goto a
	}
	p = Fn22110(m, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	if p < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	s = Fn12015(m, r, b+16, 1024, 0)
	a = m.M
a:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(t)
	m.G0 = b + 1040
	return 0
d:
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i <= 0 {
		goto b
	}
	goto e
c:
	return 0
}
func Fn21361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, bl, aK, D, af, bm, d, ag, aL, E, aM, ah, F, q, r, z int32
	var aN, aO, G, aP, ai, aj, ak, al, H, am, aQ, bn, I, bo, aR, c int32
	var an, k, e, aS, aT, g, f, bp, ao, J, aU, bq, ap, K, aV, br int32
	var aq, L, aW, bs, aX, ar, as, aY, N, A, bt, at, O, bu, au, P int32
	var bv, av, Q, bw, aZ, aw, a0, R, S, s, t, u, bx, a1, a2, h int32
	var i, l, B, by, ax, a3, ay, a4, v, w, T, U, V, a5, W, a6 int32
	var X, az, aA, Y, aB, aC, a7, bz, n, Z, x, C, bA, p, y, aD int32
	var a8, aE, aa, ab, ac, a9, ba, bB, ad, bb, bC, bc, bD, bd, bE, aF int32
	var aG, aH, be, ae, bF, bG, aI, bf, b, bg, bH, j, bI, bh, bi, bJ int32
	var bK, bj, bL, aJ int32
	var bk, bM, bN int64
	o = 0
	bl = m.G0
	aK = 16
	D = bl - aK
	m.G0 = D
	af = D + 12
	bm = m.G0
	d = bm - aK
	m.G0 = d
	switch o {
	case 0:
		goto r
	case 1:
		goto s
	default:
		b = -1
	}
a:
	m.G0 = d + 16
	if b <= 0 {
		aJ = 43
		goto k
	}
	bg = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	bH = *(*int32)(unsafe.Add(a, _consts[122]))
	j = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, 1, bg+49)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto t
	}
	if j == 0 {
		aJ = 27
		goto k
	}
	bh = j + 48
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 32
	bi = bg + 1
	if bi != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 16
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 25769803777
	bJ = 1
	*(*uint16)(unsafe.Add(a, uint32(j)+32)) = uint16(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bK
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	bj = 8
	bL = (l1<<(uint(bj)%32) | int32(uint32(l1)>>(uint(bj)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(j)+34)) = uint16(bL)
	aJ = 0
k:
	m.G0 = D + 16
	return aJ
s:
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bk
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I == 0 {
		b = I
		goto a
	}
	if I == 58 {
		goto w
	}
	aR = l0
x:
	c = aR
	an = I
	k = o
	e = o
y:
	aS = 255
	aT = an & aS
	g = k + d
	if uint32((an-48)&aS) < 10 {
		goto l
	}
	f = 0
	switch aT - 46 {
	case 0:
		h = f
		i = c
		l = e
		goto b
	default:
		b = f
		goto a
	case 12:
		goto z
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto l
	}
r:
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ag)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aL == ag {
		b = ag
		goto a
	}
	E = aL
	aM = o
	ah = l0 + 1
	F = o
	q = d
	r = o
A:
	if uint32((E-48)&255) <= 9 {
		goto B
	}
	ai = 0
	if E&255 != 46 {
		b = ai
		goto a
	}
	if F == 0 {
		b = ai
		goto a
	}
	if r == 4 {
		b = ai
		goto a
	}
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+1)) = uint8(aj)
	ak = aj
	al = q + 1
	H = r
	am = aj
m:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if aQ != 0 {
		E = aQ
		aM = ak
		ah = ah + 1
		F = am
		q = al
		r = H
		goto A
	}
	if H < 4 {
		b = 0
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(af))) = bn
	b = 1
	goto a
B:
	z = 0
	aN = aM & 255
	if base.B2i32(aN == z)&base.B2i32(F != z) != 0 {
		b = z
		goto a
	}
	aO = 255
	G = aN*10 + E&aO - 48
	if uint32(aO) < uint32(G) {
		b = z
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(G)
	if F != 0 {
		ak = G
		al = q
		H = r
		am = 1
		goto m
	}
	if 3 < r {
		b = z
		goto a
	}
	aP = 1
	ak = G
	al = q
	H = r + aP
	am = aP
	goto m
g:
	bM = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(af))) = bN
	b = 1
	goto a
d:
	b = 0
	goto a
w:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bo != 58 {
		goto d
	}
	aR = l0 + 1
	goto x
h:
	if y != 0 {
		goto C
	}
	if p == 16 {
		goto g
	}
	goto d
D:
	p = k
	y = k + d
	goto h
e:
	if 14 < uint32(k) {
		goto d
	}
	bA = int32(uint32(x) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(x)
	p = k + 2
	y = C
	goto h
i:
	x = Z
	C = g
	goto e
b:
	if 12 < uint32(k) {
		b = h
		goto a
	}
	B = 0
	by = m.G0
	ax = by - 16
	*(*uint8)(unsafe.Add(a, uint32(ax)+12)) = uint8(B)
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if a3 == B {
		n = B
		goto c
	}
	ay = i + 1
	a4 = B
	v = B
	w = ax + 12
	T = o
	U = a3
E:
	if uint32((U-48)&255) <= 9 {
		goto F
	}
	X = 0
	if T == X {
		n = X
		goto c
	}
	if U != 46 {
		n = X
		goto c
	}
	if v == 4 {
		n = X
		goto c
	}
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(az)
	aA = az
	Y = v
	aB = w + 1
	aC = az
n:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if a7 != 0 {
		ay = ay + 1
		a4 = aA
		v = Y
		w = aB
		T = aC
		U = a7
		goto E
	}
	if Y < 4 {
		n = 0
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	n = 1
c:
	if n == 0 {
		b = h
		goto a
	}
	p = k + 4
	y = l
	goto h
G:
	if a0 != 46 {
		b = f
		goto a
	}
	h = f
	i = A
	l = g
	goto b
f:
	if 14 < uint32(k) {
		goto d
	}
	bx = int32(uint32(s) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(bx)
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(s)
	a1 = k + 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if a2 != 0 {
		c = t
		an = a2
		k = a1
		e = u
		goto y
	}
	p = a1
	y = u
	goto h
z:
	if e != 0 {
		b = f
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if N == 0 {
		goto D
	}
	A = c + 1
	if uint32((N-48)&255) < 10 {
		goto o
	}
	switch N&255 - 46 {
	case 0:
		h = f
		i = A
		l = g
		goto b
	default:
		b = f
		goto a
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto o
	}
l:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[123]))))
	ao = bp & 15
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if J == 0 {
		x = ao
		C = e
		goto e
	}
	if uint32((J-48)&255) < 10 {
		goto H
	}
	aU = 0
	switch J&255 - 46 {
	case 0:
		h = aU
		i = c
		l = e
		goto b
	default:
		b = aU
		goto a
	case 12:
		s = ao
		t = c + 2
		u = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
H:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[123]))))
	ap = bq&15 | ao<<4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if K == 0 {
		x = ap
		C = e
		goto e
	}
	if uint32((K-48)&255) < 10 {
		goto I
	}
	aV = 0
	switch K&255 - 46 {
	case 0:
		h = aV
		i = c
		l = e
		goto b
	default:
		b = aV
		goto a
	case 12:
		s = ap
		t = c + 3
		u = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
I:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[123]))))
	aq = br&15 | ap<<4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if L == 0 {
		x = aq
		C = e
		goto e
	}
	if uint32((L-48)&255) < 10 {
		goto J
	}
	aW = 0
	switch L&255 - 46 {
	case 0:
		h = aW
		i = c
		l = e
		goto b
	default:
		b = aW
		goto a
	case 12:
		s = aq
		t = c + 4
		u = e
		goto f
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
J:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[123]))))
	aX = bs&15 | aq<<4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if ar == 0 {
		x = aX
		C = e
		goto e
	}
	as = 0
	if uint32((ar-48)&255) < 10 {
		b = as
		goto a
	}
	aY = ar & 255
	if aY == 58 {
		goto K
	}
	if aY == 46 {
		h = as
		i = c
		l = e
		goto b
	}
	b = as
	goto a
K:
	s = aX
	t = c + 5
	u = e
	goto f
o:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[123]))))
	at = bt & 15
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if O == 0 {
		Z = at
		goto i
	}
	if uint32((O-48)&255) < 10 {
		goto p
	}
	switch O&255 - 46 {
	case 0:
		h = f
		i = A
		l = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto L
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto p
	}
j:
	s = R
	t = S
	u = g
	goto f
L:
	R = at
	S = c + 3
	goto j
p:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[123]))))
	au = bu&15 | at<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if P == 0 {
		Z = au
		goto i
	}
	if uint32((P-48)&255) < 10 {
		goto M
	}
	switch P&255 - 46 {
	case 0:
		h = f
		i = A
		l = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto N
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
	}
M:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[123]))))
	av = bv&15 | au<<4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if Q == 0 {
		Z = av
		goto i
	}
	if uint32((Q-48)&255) < 10 {
		goto q
	}
	switch Q&255 - 46 {
	case 0:
		h = f
		i = A
		l = g
		goto b
	default:
		b = f
		goto a
	case 12:
		goto O
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto q
	}
N:
	R = au
	S = c + 4
	goto j
q:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[123]))))
	aZ = bw&15 | av<<4
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if aw == 0 {
		Z = aZ
		goto i
	}
	if uint32((aw-48)&255) < 10 {
		b = f
		goto a
	}
	a0 = aw & 255
	if a0 != 58 {
		goto G
	}
	R = aZ
	S = c + 6
	goto j
O:
	R = av
	S = c + 5
	goto j
F:
	V = 0
	a5 = a4 & 255
	if T&base.B2i32(a5 == V) != 0 {
		n = V
		goto c
	}
	W = U + a5*10 - 48
	if 255 < uint32(W) {
		n = V
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(W)
	if T != 0 {
		aA = W
		Y = v
		aB = w
		aC = 1
		goto n
	}
	if 3 < v {
		n = V
		goto c
	}
	a6 = 1
	aA = W
	Y = v + a6
	aB = w
	aC = a6
	goto n
C:
	if p == 16 {
		goto d
	}
	aD = p + d - y
	if aD <= 0 {
		goto g
	}
	a8 = aD & 3
	aE = p + d
	if uint32(y-aE) <= 4294967292 {
		goto P
	}
	aG = 1
Q:
	aH = d - aG + 16
	be = a8
	ae = aE - aG
R:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bF)
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bG)
	aI = 1
	bf = be - aI
	if bf != 0 {
		aH = aH - aI
		be = bf
		ae = ae - aI
		goto R
	}
	goto g
P:
	aa = -1
S:
	ab = aa + d
	ac = aa + (aE - 4)
	a9 = 4
	ba = ac + a9
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(ab+16))) = uint8(bB)
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(ba))) = uint8(ad)
	bb = ac + 3
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(ab+15))) = uint8(bC)
	*(*uint8)(unsafe.Add(a, uint32(bb))) = uint8(ad)
	bc = ac + 2
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(ab+14))) = uint8(bD)
	*(*uint8)(unsafe.Add(a, uint32(bc))) = uint8(ad)
	bd = ac + 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(ab+13))) = uint8(bE)
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(ad)
	aF = aa - a9
	if aD&2147483644+aF != -1 {
		aa = aF
		goto S
	}
	if a8 == 0 {
		goto g
	}
	aG = 0 - aF
	goto Q
t:
	return 0
u:
	base.MemoryCopy(m, bh, l0, bi)
	goto v
}
func Fn21486(m *base.Module, l0 int32) {
	a := m.M
	var g, o, h, i, c, p, d, j, b, q, r, e, k, s, t, u int32
	var v, w, x, l, y, f, n int32
	g = 0
	if l0 == g {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = h
	c = g
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = p + c<<2
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto d
	}
	f = i
e:
	n = c + 1
	if uint32(n) < uint32(f) {
		i = f
		c = n
		goto c
	}
a:
	return
d:
	b = j
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r - 1
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 0 {
		goto g
	}
h:
	w = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l != 0 {
		b = l
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f = y
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.T0[u].(func(*base.Module, int32))(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.T0[k].(func(*base.Module, int32, int32, int32))(m, b+16, s, e)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto j
	}
b:
	return
}
func Fn21535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, c, n, d, o, h, i, p, j, e, f, q, g int32
	k = m.G0
	b = k - 16
	m.G0 = b
	if uint32(l1) <= 307199 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	j = p + l1
	if j != 0 {
		e = 307200
		f = j
		goto a
	}
	g = 0
b:
	m.G0 = b + 16
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn21447(m, l0, 8432926, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	g = 56
	goto b
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+2276))
	c = l + l1
	*(*int32)(unsafe.Add(a, uint32(l0)+2276)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	d = n + l1
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = d
	if l2 == 0 {
		goto e
	}
f:
	h = 307200
	if uint32(h) < uint32(d) {
		e = h
		f = d
		goto a
	}
	i = 6144000
	if uint32(i) < uint32(c) {
		e = i
		f = c
		goto a
	}
	g = 0
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = o + l1
	goto f
d:
	return 0
}
func Fn21741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, i, e, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, d int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Fn21941(m, g, 8673079)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c == 0 {
		d = 0
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if i&8 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[125]))
	if l <= 0 {
		goto b
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn21459(m, l0, 9251420, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	if q == 0 {
		goto f
	}
	v = Fn21718(m, l0, c, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = v
c:
	m.G0 = b + 16
	return d
a:
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if j <= 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < k {
		goto e
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+216))
	t = Fn21798(m, l0, l1, s, 1, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto c
}
func Fn21757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e, i, j, k, l, n, o int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9117965
	c = Fn21717(m, l0, l1, 8580213, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	if c == 0 {
		goto c
	}
d:
	m.G0 = b + 32
	return c
b:
	return 0
c:
	if l0 == 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+152)))
	if d == 9 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if h&8 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if e != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	if k <= 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9117965
	l = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn21459(m, l0, 9005384, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	o = 9
	*(*uint8)(unsafe.Add(a, uint32(l1)+152)) = uint8(o)
	goto d
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if i <= 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[125]))
	if 0 < j {
		goto f
	}
	goto a
	goto a
}
func Fn21819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, c, f, g, k, h, e, l, n, o, p, b, q, i, r, s int32
	var t, u, d int32
	j = m.G0
	c = j - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if f != 0 {
		e = f
		goto b
	}
	g = Fn21820(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if g != 0 {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if h != 0 {
		e = h
		goto b
	}
	b = 23
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1032)))
	if q&8 == 0 {
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+2024))
	if i != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, _consts[127]))
	if t <= 0 {
		d = b
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	Fn21457(m, l0, 8959889, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	d = b
a:
	m.G0 = c + 16
	return d
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+16))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, e, l1, l2, l3)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		b = o
		goto d
	}
c:
	return 0
e:
	r = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if r <= 0 {
		d = b
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[127]))
	if 0 < s {
		goto f
	}
	d = b
	goto a
}
func Fn21858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, n, d, e, o, f, g, p, h, q, b, r, s, t, i int32
	var j, u, c int32
	var v int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, _consts[124]))
	m.T0[l].(func(*base.Module, int32))(m, k)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if l1 == d {
		c = 0
		goto a
	}
	e = 43
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o == 0 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(f-8000001) < 4286967296 {
		c = e
		goto a
	}
	g = 12
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p&1 != 0 {
		goto d
	}
	h = g
e:
	q = *(*int32)(unsafe.Add(a, _consts[128]))
	b = m.T0[q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if b == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if t&1 == 0 {
		goto c
	}
	i = b + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	base.MemoryCopy(m, i, u, j)
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	c = 0
a:
	return c
b:
	return 0
d:
	h = f + g
	goto e
f:
	return 27
}
func Fn21911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, j, f, a, g, k, l, h, i, n, o, p, c, d int32
	var s, q, r int64
	e = 0
	j = -1
	f = l1 + 1
	a = int32(uint32(f) >> 6)
	g = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if uint32(g) <= uint32(a) {
		c = j
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	s = *(*int64)(unsafe.Add(b, uint32(k+a<<3)))
	q = int64(uint64(s) >> (uint(base.I64_extend_i32_u(f)) % 64))
	if q == 0 {
		goto b
	}
	p = f + base.I32_wrap_i64(base.I64_ctz(q))
c:
	c = p
	d = 1
a:
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	return d
d:
	h = a<<3 + k + 8
	i = l << 6
	n = l + g
e:
	r = *(*int64)(unsafe.Add(b, uint32(h)))
	if r == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_ctz(r)) - i
	goto c
b:
	if a == g-1 {
		c = j
		d = e
		goto a
	}
	l = a ^ -1
	goto d
f:
	o = n - 1
	if o != 0 {
		h = h + 8
		i = i + -64
		n = o
		goto e
	}
	c = -1
	d = e
	goto a
}
func Fn21987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, f, g, i, j, k, l, n, c, o, d, p, q, e, r int32
	var s int32
	var t, u int64
	h = m.G0
	b = h - 16
	m.G0 = b
	f = b + 4
	g = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	i = Fn27955(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	j = 65
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l3)+20)))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, _consts[122]))
	c = m.T0[n].(func(*base.Module, int32, int32) int32)(m, 1, l+40)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if c != 0 {
		goto c
	}
d:
	r = Fn21988(m, l0, c, l1, l2, 0)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		m.G0 = b + 16
		return r
	}
b:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 1
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+12)))
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(p)
	if d == 0 {
		goto a
	}
	if d == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, c+37, q, d)
a:
	e = l0 + 1056
	Fn22133(m, e)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	goto d
}
func Fn22092(m *base.Module, l0 int32) {
	a := m.M
	var A, f, g, h, p, d, B, C, q, D, j, E, F, b, c, G int32
	var H, I, J, K, k, i, r, s, L, N, O, t, u, v, w, l int32
	var x, n, o, y, e, z int32
	_ = G
	A = m.G0
	f = A - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if g != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if p == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if d == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if B != 922961 {
		q = d
		goto c
	}
	if g == 0 {
		b = d
		goto d
	}
	j = d
k:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if E&16 == 0 {
		b = j
		goto d
	}
	Fn21431(m, l0, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	b = j
d:
	c = b + 20
	G = Fn27777(m, c)
	a = m.M
	H = 25709512
	I = *(*int32)(unsafe.Add(a, _consts[129]))
	if I != H {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25709512
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	K = J | 1
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(K)
	k = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	r = i & 128
	s = i & 15
	if s == k {
		n = k
		o = k
		goto b
	}
	L = 25709512
	N = *(*int32)(unsafe.Add(a, _consts[129]))
	if N != L {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, _consts[130]))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if O != t&1073741823 {
		goto f
	}
	if i&3 != 1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u - 1
a:
	m.G0 = f + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	Fn21447(m, l0, 8929610, f)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto e
	}
	goto a
p:
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	if C == 922961 {
		j = h
		goto k
	}
	q = h
	goto c
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)+160))
	if h != 0 {
		goto p
	}
	goto j
e:
	return
l:
	Fn27768(m)
	a = m.M
	goto m
f:
	goto a
b:
	y = b + 24
q:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	if e == e {
		goto r
	}
	z = e
s:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if e != e {
		goto q
	}
	if s == 0 {
		goto h
	}
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = 0
h:
	goto f
n:
	Fn27768(m)
	a = m.M
	goto o
g:
	if r != 0 {
		goto t
	}
u:
	v = t << 1 & (i << 29) >> 31 & 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	x = 25709512
	if l == 25709584 {
		n = v
		o = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = w
	n = v
	o = x
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[131])) = b + 36
	goto u
r:
	z = n
	goto s
}
func Fn22184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.M
	var a, g, h, i, j, l, n, o, b, c, f, k, d, p int32
	a = 0
	if l2 < a {
		goto a
	}
	if l3 <= 0 {
		goto a
	}
	if l4 == 0 {
		goto a
	}
	if l2 != 0 {
		goto f
	}
	g = 1
g:
	if g == 0 {
		goto a
	}
	if uint32(l2^2147483647) < uint32(l3) {
		d = a
		goto b
	}
	h = l2 + l3
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(l4)*base.I64_extend_i32_u(h))>>32)) != 0 {
		d = a
		goto b
	}
	i = l4 * h
	if l0 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(e, uint32(l0)+756))
	if j == 0 {
		goto c
	}
	l = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, i)
	e = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	b = l
h:
	if b == 0 {
		d = a
		goto b
	}
	if l2 == 0 {
		f = a
		goto e
	}
	c = l2 * l4
	if c == 0 {
		f = c
		goto e
	}
	base.MemoryCopy(m, b, l1, c)
	f = c
e:
	k = l3 * l4
	if k != 0 {
		goto i
	}
j:
	d = b
b:
	return d
a:
	Fn22165(m, l0, 8962831)
	e = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = l1
	goto g
c:
	o = Fn27977(m, i)
	e = m.M
	b = o
	goto h
d:
	return 0
i:
	base.MemoryFill(m, b+f, int32(0), k)
	goto j
}
func Fn22202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, B, l, n, b, c, f, o, C, g, p, h, q, r, d int32
	var i, s, e, D, t, u, v, w, x, y, z, A int32
	_ = D
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = k + B
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(l)
	if 2 <= uint32(j) {
		n = 1
		b = k
		c = l1 + n
		f = l2 + n
		o = l
		for {
			C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			p = o & 255
			h = p - b
			q = 31
			r = h >> (uint(q) % 32)
			d = h ^ r - r
			i = g - b
			s = i >> (uint(q) % 32)
			e = i ^ s - s
			D = base.B2i32(uint32(d) < uint32(e))
			if uint32(d) < uint32(e) {
				t = g
			} else {
				t = p
			}
			u = i + h
			v = u >> 31
			if uint32(d) < uint32(e) {
				w = d
			} else {
				w = e
			}
			if uint32(u^v-v) < uint32(w) {
				x = b
			} else {
				x = t
			}
			y = C + x
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
			z = 1
			A = c + z
			if uint32(A) < uint32(l1+j) {
				b = g
				c = A
				f = f + z
				o = y
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, d, e, f, i, g, j, k, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if uint32((c-13)&255) < 244 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	if uint32((d-32)&255) < 225 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if 23 < uint32(e) {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if uint32(f) < 61 {
		goto b
	}
a:
	Fn22167(m, l0, 8721048)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
d:
	m.G0 = b + 16
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(g)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	k = int32(uint32(g) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(k)
	Fn22258(m, l0, 1950960965, b+9, 7)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto d
	}
c:
	return
}
func Fn22270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, c, s, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l2)))
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				b = r
				k = j
				for {
					c = 2
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 3
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, c, s, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l2)))
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				b = r
				k = j
				for {
					c = 2
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 4
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, s, c, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l2)))
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				b = r
				k = j
				for {
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 3
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, s, c, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l2)))
				q = *(*int32)(unsafe.Add(a, uint32(p+f<<2)))
				r = *(*int32)(unsafe.Add(a, uint32(e)))
				h = q
				b = r
				k = j
				for {
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					c = 2
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 4
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, c, s, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(e)))
				q = *(*int32)(unsafe.Add(a, uint32(l2)))
				r = *(*int32)(unsafe.Add(a, uint32(q+f<<2)))
				h = r
				b = p + 3
				k = j
				for {
					c = 2
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b-c))))
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b-i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 4
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, o, d, e, f, g, p, q, r, h, b, k, c, s, t, i int32
	var u, v, w, x, y, l, n int32
	if l4 <= 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if j == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+352))
			d = *(*int32)(unsafe.Add(a, uint32(o)+20))
			e = l1
			f = l3
			g = l4
			for {
				p = *(*int32)(unsafe.Add(a, uint32(e)))
				q = *(*int32)(unsafe.Add(a, uint32(l2)))
				r = *(*int32)(unsafe.Add(a, uint32(q+f<<2)))
				h = r
				b = p + 1
				k = j
				for {
					c = 2
					s = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
					t = *(*int32)(unsafe.Add(a, uint32(d+s<<(uint(c)%32))+2048))
					i = 1
					u = int32(*(*uint8)(unsafe.Add(a, uint32(b+i))))
					v = *(*int32)(unsafe.Add(a, uint32(d+u<<(uint(c)%32))+1024))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
					x = *(*int32)(unsafe.Add(a, uint32(d+w<<(uint(c)%32))))
					y = int32(uint32(t+(v+x)) >> 16)
					*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(y)
					l = k - i
					if l != 0 {
						h = h + i
						b = b + 4
						k = l
						continue
					}
					break
					break
				}
				n = 1
				if 2 <= g {
					e = e + 4
					f = f + n
					g = g - n
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn22354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, e, i, v, w, x, f, j, k, l, n, o, p, b, c int32
	var q, y, z, A, r, B, C, D, s, E, F, G, t, H, I, J int32
	var g, u int32
	h = l3 & 3
	if h != 0 {
		d = l1
		e = l2
		i = h
		for {
			v = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			w = *(*int32)(unsafe.Add(a, uint32(l0)+328))
			x = int32(uint32(v) >> (uint(w) % 32))
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(x)
			f = 1
			j = e + f
			k = d + f
			l = i - f
			if l != 0 {
				d = k
				e = j
				i = l
				continue
			}
			break
			break
		}
		n = k
		o = j
		p = l3 & -4
	} else {
		n = l1
		o = l2
		p = l3
	}
	if 3 <= uint32(l3-1) {
		b = n
		c = o
		q = p
		for {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			z = *(*int32)(unsafe.Add(a, uint32(l0)+328))
			A = int32(uint32(y) >> (uint(z) % 32))
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
			r = 1
			B = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
			C = *(*int32)(unsafe.Add(a, uint32(l0)+328))
			D = int32(uint32(B) >> (uint(C) % 32))
			*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(D)
			s = 2
			E = int32(*(*uint8)(unsafe.Add(a, uint32(b+s))))
			F = *(*int32)(unsafe.Add(a, uint32(l0)+328))
			G = int32(uint32(E) >> (uint(F) % 32))
			*(*uint8)(unsafe.Add(a, uint32(c+s))) = uint8(G)
			t = 3
			H = int32(*(*uint8)(unsafe.Add(a, uint32(b+t))))
			I = *(*int32)(unsafe.Add(a, uint32(l0)+328))
			J = int32(uint32(H) >> (uint(I) % 32))
			*(*uint8)(unsafe.Add(a, uint32(c+t))) = uint8(J)
			g = 4
			u = q - g
			if u != 0 {
				b = b + g
				c = c + g
				q = u
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, d, e, h, s, t, u, i, j, k, l, n, o, p, b, c int32
	var q, v, w, x, f, y, z, A, B, C, D, E, F, G, r int32
	g = l3 & 3
	if g != 0 {
		d = l1
		e = l2
		h = g
		for {
			s = *(*int32)(unsafe.Add(a, uint32(d)))
			t = *(*int32)(unsafe.Add(a, uint32(l0)+412))
			u = s << (uint(t) % 32)
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
			i = 1
			j = e + i
			k = d + 4
			l = h - i
			if l != 0 {
				d = k
				e = j
				h = l
				continue
			}
			break
			break
		}
		n = k
		o = j
		p = l3 & -4
	} else {
		n = l1
		o = l2
		p = l3
	}
	if 3 <= uint32(l3-1) {
		b = n
		c = o
		q = p
		for {
			v = *(*int32)(unsafe.Add(a, uint32(b)))
			w = *(*int32)(unsafe.Add(a, uint32(l0)+412))
			x = v << (uint(w) % 32)
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
			f = 4
			y = *(*int32)(unsafe.Add(a, uint32(b+f)))
			z = *(*int32)(unsafe.Add(a, uint32(l0)+412))
			A = y << (uint(z) % 32)
			*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(A)
			B = *(*int32)(unsafe.Add(a, uint32(b+8)))
			C = *(*int32)(unsafe.Add(a, uint32(l0)+412))
			D = B << (uint(C) % 32)
			*(*uint8)(unsafe.Add(a, uint32(c+2))) = uint8(D)
			E = *(*int32)(unsafe.Add(a, uint32(b+12)))
			F = *(*int32)(unsafe.Add(a, uint32(l0)+412))
			G = E << (uint(F) % 32)
			*(*uint8)(unsafe.Add(a, uint32(c+3))) = uint8(G)
			r = q - f
			if r != 0 {
				b = b + 16
				c = c + f
				q = r
				continue
			}
			break
			break
		}
	} else {
	}
	return
}
func Fn22814(m *base.Module, l0 int32, l1 float64, l2 int32) {
	a := m.M
	var h, d, e, i, b, j, k int32
	var f, g, c float64
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h <= 0 {
		goto b
	}
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
b:
	f = float64(1.838821689216e+17)
	if base.F64_gt(l1, f) != 0 {
		goto e
	}
	g = float64(-1.84303902528e+17)
	if base.F64_lt(l1, g) != 0 {
		goto f
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		goto d
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	c = l1
	b = i
a:
	*(*float64)(unsafe.Add(a, uint32(l0)+128)) = c
	j = b&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(l0)+140)) = uint8(j)
	base.MemoryFill(m, l0+4, int32(0), int32(120))
	k = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+124)) = uint8(k)
	goto c
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if d&16 != 0 {
		c = f
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
f:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if e&16 != 0 {
		c = g
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	return
}
func Fn22816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, ai, aj, ak, N, al, am, an, ao, ap, aq, ar, O, as, at int32
	var b, au, P, Q, R, u, v, k, S, w, T, x, y, l, U, z int32
	var V, n, A, o, W, B, X, C, Y, d, e, f, i, av, D, p int32
	var q, E, Z, F, aa, ab, G, r, s, H, ac, ad, ae, I, t, J int32
	var af, K, ag, ah, L, g, h, aw, ax, ay int32
	_ = ao
	j = m.G0
	c = j + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ai = Fn26516(m, l3)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ak {
		goto d
	}
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(N)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23886676
	al = Fn25528(m, j+-36, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn22808(m, ai, j+-48, 0, j+-52, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23886676
	ao = Fn25523(m, al)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < aq {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+92))
	b = m.T0[at].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	if (l1^b)&3 != 0 {
		goto j
	}
	P = 0
	Q = base.B2i32(l2 != P)
	if b&3 == P {
		goto k
	}
	if l2 == 0 {
		goto l
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(R)
	if R == 0 {
		goto m
	}
	u = 1
	v = l1 + u
	k = l2 - u
	S = 0
	w = b + u
	if w&3 == S {
		goto e
	}
	if k == 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(T)
	if T == 0 {
		g = k
		h = v
		goto b
	}
	x = 2
	y = l1 + x
	l = l2 - x
	U = 0
	z = b + x
	if z&3 == U {
		goto f
	}
	if l == 0 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(V)
	if V == 0 {
		g = l
		h = y
		goto b
	}
	n = 3
	A = l1 + n
	o = l2 - n
	W = 0
	B = b + n
	if B&n == W {
		goto g
	}
	if o == 0 {
		goto g
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(X)
	if X == 0 {
		g = o
		h = A
		goto b
	}
	C = 4
	Y = l2 - C
	d = Y
	e = l1 + C
	f = b + C
	i = base.B2i32(Y != 0)
c:
	if i == 0 {
		L = e
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if av == 0 {
		goto n
	}
	if uint32(d) < 4 {
		r = d
		s = e
		H = f
		goto i
	}
	D = d
	p = e
	q = f
o:
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = -2139062144
	if (16843008-E|E)&Z != Z {
		ac = D
		ad = p
		ae = q
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	F = 4
	aa = p + F
	ab = q + F
	G = D - F
	if 3 < uint32(G) {
		D = G
		p = aa
		q = ab
		goto o
	}
	r = G
	s = aa
	H = ab
i:
	if r == 0 {
		L = s
		goto h
	}
	ac = r
	ad = s
	ae = H
p:
	I = ac
	t = ad
	J = ae
q:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(af)
	if af == 0 {
		goto r
	}
	K = 1
	ag = t + K
	ah = I - K
	if ah != 0 {
		I = ah
		t = ag
		J = J + K
		goto q
	}
	L = ag
h:
	g = 0
	h = L
b:
	if g != 0 {
		goto s
	}
t:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn25951(m, aw)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l2-1))))
	if ay == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
d:
	m.G0 = c - -64
	return
a:
	return
j:
	r = l2
	s = l1
	H = b
	goto i
k:
	d = l2
	e = l1
	f = b
	i = Q
	goto c
l:
	d = l2
	e = l1
	f = b
	i = Q
	goto c
m:
	g = l2
	h = l1
	goto b
e:
	d = k
	e = v
	f = w
	i = base.B2i32(k != S)
	goto c
f:
	d = l
	e = y
	f = z
	i = base.B2i32(l != U)
	goto c
g:
	d = o
	e = A
	f = B
	i = base.B2i32(o != W)
	goto c
n:
	g = d
	h = e
	goto b
r:
	g = I
	h = t
	goto b
s:
	base.MemoryFill(m, h, int32(0), g)
	goto t
}
func Fn22819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, e, j, k, l, n, o, p, q, r, s, d, t int32
	var u, v, w, x, y, f, z, A, B, C, D, c, E int32
	b = 0
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < b {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = 4
	j = *(*int32)(unsafe.Add(a, uint32(i-e)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l-e)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if k != o {
		c = b
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+140)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+140)))
	if 15 < uint32(p^q) {
		c = b
		goto a
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+141)))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+141)))
	d = r ^ s
	if d&127 != 0 {
		c = b
		goto a
	}
	if d&1920 != 0 {
		c = b
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+143)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+143)))
	if t != u {
		c = b
		goto a
	}
	if d&30720 != 0 {
		c = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if v != w {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	if x != y {
		c = b
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.T0[B].(func(*base.Module, int32, int32) int32)(m, f, z)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	c = C
a:
	E = m.G0
	m.G0 = E + 32
	return c
b:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return 0
}
func Fn22875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, n, b, o, f, p, g, q, h, r, s, t, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int32
	var P, Q, R, S, T, U, V, j, c, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, k, d, ao, ap, i int32
	var aq, ar, as, at, l int32
	_, _, _, _, _ = u, y, A, aq, as
	e = 0
	n = m.G0
	b = n - 240
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o <= e {
		goto e
	}
	l = e
f:
	m.G0 = b + 240
	return l
e:
	f = Fn12103(m, l1, 24040952, 24041172, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto c
	}
	g = Fn25525(m, b+204)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	h = Fn25525(m, b+168)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+44))
	y = m.T0[x].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	A = Fn25546(m, g, 23883003, b, 157, l3)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < C {
		i = e
		goto d
	}
	D = Fn25414(m, b, 23886636)
	a = m.M
	if D == 0 {
		goto g
	}
	E = Fn25414(m, b, 8799976)
	a = m.M
	if E == 0 {
		goto h
	}
	F = Fn25414(m, b, 8443275)
	a = m.M
	if F == 0 {
		goto i
	}
	G = Fn25414(m, b, 8962804)
	a = m.M
	if G == 0 {
		goto j
	}
	H = Fn25414(m, b, 8688196)
	a = m.M
	if H == 0 {
		goto k
	}
	I = Fn25414(m, b, 8712426)
	a = m.M
	if I == 0 {
		goto l
	}
	J = Fn25414(m, b, 8968688)
	a = m.M
	if J == 0 {
		goto m
	}
	K = Fn25414(m, b, 8424774)
	a = m.M
	if K == 0 {
		goto n
	}
	L = Fn25414(m, b, 8799918)
	a = m.M
	if L == 0 {
		goto o
	}
	N = Fn25414(m, b, 8688327)
	a = m.M
	if N == 0 {
		goto p
	}
	O = Fn25414(m, b, 8967935)
	a = m.M
	if O == 0 {
		goto q
	}
	P = Fn25414(m, b, 8968540)
	a = m.M
	if P == 0 {
		goto r
	}
	Q = Fn25414(m, b, 8698513)
	a = m.M
	if Q == 0 {
		goto s
	}
	R = Fn25414(m, b, 9203847)
	a = m.M
	if R == 0 {
		goto t
	}
	S = Fn25414(m, b, 8729574)
	a = m.M
	if S == 0 {
		goto u
	}
	T = Fn25414(m, b, 9000467)
	a = m.M
	if T == 0 {
		goto v
	}
	U = Fn25414(m, b, 9002252)
	a = m.M
	if U == 0 {
		goto w
	}
	V = Fn25414(m, b, 9000067)
	a = m.M
	if V != 0 {
		goto x
	}
	j = 17
y:
	c = j
a:
	if c == -1 {
		i = e
		goto d
	}
	W = Fn25414(m, b, 23886636)
	a = m.M
	if W == 0 {
		goto z
	}
	X = Fn25414(m, b, 8799976)
	a = m.M
	if X == 0 {
		goto A
	}
	Y = Fn25414(m, b, 8443275)
	a = m.M
	if Y == 0 {
		goto B
	}
	Z = Fn25414(m, b, 8962804)
	a = m.M
	if Z == 0 {
		goto C
	}
	aa = Fn25414(m, b, 8688196)
	a = m.M
	if aa == 0 {
		goto D
	}
	ab = Fn25414(m, b, 8712426)
	a = m.M
	if ab == 0 {
		goto E
	}
	ac = Fn25414(m, b, 8968688)
	a = m.M
	if ac == 0 {
		goto F
	}
	ad = Fn25414(m, b, 8424774)
	a = m.M
	if ad == 0 {
		goto G
	}
	ae = Fn25414(m, b, 8799918)
	a = m.M
	if ae == 0 {
		goto H
	}
	af = Fn25414(m, b, 8688327)
	a = m.M
	if af == 0 {
		goto I
	}
	ag = Fn25414(m, b, 8967935)
	a = m.M
	if ag == 0 {
		goto J
	}
	ah = Fn25414(m, b, 8968540)
	a = m.M
	if ah == 0 {
		goto K
	}
	ai = Fn25414(m, b, 8698513)
	a = m.M
	if ai == 0 {
		goto L
	}
	aj = Fn25414(m, b, 9203847)
	a = m.M
	if aj == 0 {
		goto M
	}
	ak = Fn25414(m, b, 8729574)
	a = m.M
	if ak == 0 {
		goto N
	}
	al = Fn25414(m, b, 9000467)
	a = m.M
	if al == 0 {
		goto O
	}
	am = Fn25414(m, b, 9002252)
	a = m.M
	if am == 0 {
		goto P
	}
	an = Fn25414(m, b, 9000067)
	a = m.M
	if an != 0 {
		goto Q
	}
	k = 17
R:
	d = k
b:
	ao = Fn22794(m, d, h, l3)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	i = ao
d:
	aq = Fn25523(m, h)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto c
	}
	as = Fn25523(m, g)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		l = i
		goto f
	}
c:
	return 0
g:
	c = 0
	goto a
h:
	c = 1
	goto a
i:
	c = 2
	goto a
j:
	c = 3
	goto a
k:
	c = 4
	goto a
l:
	c = 5
	goto a
m:
	c = 6
	goto a
n:
	c = 7
	goto a
o:
	c = 8
	goto a
p:
	c = 9
	goto a
q:
	c = 10
	goto a
r:
	c = 11
	goto a
s:
	c = 12
	goto a
t:
	c = 13
	goto a
u:
	c = 14
	goto a
v:
	c = 15
	goto a
w:
	c = 16
	goto a
x:
	j = -1
	goto y
z:
	d = 0
	goto b
A:
	d = 1
	goto b
B:
	d = 2
	goto b
C:
	d = 3
	goto b
D:
	d = 4
	goto b
E:
	d = 5
	goto b
F:
	d = 6
	goto b
G:
	d = 7
	goto b
H:
	d = 8
	goto b
I:
	d = 9
	goto b
J:
	d = 10
	goto b
K:
	d = 11
	goto b
L:
	d = 12
	goto b
M:
	d = 13
	goto b
N:
	d = 14
	goto b
O:
	d = 15
	goto b
P:
	d = 16
	goto b
Q:
	k = -1
	goto R
}
func Fn22930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, k, l, f, n, b, o, e, p, d, g, h, q, r int32
	var s, t, u, v, w, x int32
	_ = s
	i = m.G0
	c = i - 80
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[132]))
	if j == 2 {
		goto b
	}
	k = Fn26496(m, 25702988)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	f = Fn25405(m, 136)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23888972
	b = c + 16
	o = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		goto d
	}
	d = Fn26892(m, e)
	a = m.M
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if d <= 1023 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = g | -32
f:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 1
g:
	q = Fn24556(m, f, 28800000, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = q
	s = Fn26647(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
h:
	Fn24923(m, 9, 15607)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn26497(m, 25702988)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25702972
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25702968
	x = *(*int32)(unsafe.Add(a, _consts[133]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = c + 80
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[133])) = 0
	goto h
d:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	goto g
e:
	h = g&31 | d<<5
	goto f
}
func Fn23018(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, y, h, z, A, B, C, D, i, j, k, l, E, F, n, o int32
	var d, G, H, p, q, e, I, r, J, s, K, t, f, L, g, u int32
	var v, N, w, O, P, x, Q, b int32
	c = 0
	if l0 == l1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	z = *(*int32)(unsafe.Add(a, uint32(y-h)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B-h)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A == D {
		goto d
	}
	b = c
a:
	return b & 1
d:
	i = 12
	j = l0 + i
	k = l1 + i
	l = 9355702
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	switch E {
	case 0:
		d = l
		goto b
	case 1:
		goto e
	case 2:
		goto f
	default:
	}
g:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if base.B2i32(I == 0) == 0 {
		goto i
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+52)))
	if r&1 != 0 {
		goto j
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	if s&1 != 0 {
		b = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = base.I32_extend16_s(r)
	if t < 0 {
		goto k
	}
	f = t >> 5
l:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	g = base.I32_extend16_s(s)
	if g < 0 {
		goto m
	}
	u = g >> 5
n:
	if f != u {
		b = c
		goto a
	}
	v = l0 + 48
	N = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if g&2 != 0 {
		goto o
	}
	w = N
p:
	O = *(*int32)(unsafe.Add(a, uint32(v)+16))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(v)+4)))
	if P&2 != 0 {
		goto q
	}
	x = O
r:
	Q = Fn27942(m, x, w, f<<1)
	a = m.M
	b = base.B2i32(base.B2i32(Q == 0) != 0)
	goto a
c:
	I = Fn27948(m, d, e)
	a = m.M
	goto h
s:
	e = l0 + 31
	goto c
b:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	switch G {
	case 0:
		e = l
		goto c
	case 1:
		goto s
	case 2:
		goto t
	default:
		goto g
	}
e:
	d = l1 + 31
	goto b
f:
	F = *(*int32)(unsafe.Add(a, uint32(k)+28))
	n = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if n != 0 {
		goto u
	}
	o = 9355702
v:
	d = o
	goto b
u:
	o = n
	goto v
t:
	H = *(*int32)(unsafe.Add(a, uint32(j)+28))
	p = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if p != 0 {
		goto w
	}
	q = 9355702
x:
	e = q
	goto c
w:
	q = p
	goto x
i:
	b = c
	goto a
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
	b = J
	goto a
k:
	f = K
	goto l
m:
	u = L
	goto n
o:
	w = l1 + 54
	goto p
q:
	x = l0 + 54
	goto r
}
func Fn23083(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, g, o, h, p, i, e, q, f, j, r, k, s, t int32
	var l, u, v, d, w, x, y int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g&1 != 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+468)))
	if h&1 != 0 {
		d = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_extend16_s(g)
	if i < 0 {
		goto e
	}
	e = i >> 5
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+472))
	f = base.I32_extend16_s(h)
	if f < 0 {
		goto g
	}
	j = f >> 5
h:
	if e != j {
		d = b
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if f&2 != 0 {
		goto i
	}
	k = r
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if t&2 != 0 {
		goto k
	}
	l = s
l:
	u = Fn27942(m, l, k, e<<1)
	a = m.M
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = v
b:
	w = Fn26653(m, d+464, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23046(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	return
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+468)))
	if o&1 == 0 {
		d = b
		goto b
	}
	goto a
e:
	e = p
	goto f
g:
	j = q
	goto h
i:
	k = b + 470
	goto j
k:
	l = l1 + 6
	goto l
c:
	return
}
func Fn23084(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, g, o, h, p, i, e, q, f, j, r, k, s, t int32
	var l, u, v, d, w, x, y int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g&1 != 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if h&1 != 0 {
		d = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_extend16_s(g)
	if i < 0 {
		goto e
	}
	e = i >> 5
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f = base.I32_extend16_s(h)
	if f < 0 {
		goto g
	}
	j = f >> 5
h:
	if e != j {
		d = b
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if f&2 != 0 {
		goto i
	}
	k = r
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if t&2 != 0 {
		goto k
	}
	l = s
l:
	u = Fn27942(m, l, k, e<<1)
	a = m.M
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = v
b:
	w = Fn26653(m, d+116, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23046(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	return
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+120)))
	if o&1 == 0 {
		d = b
		goto b
	}
	goto a
e:
	e = p
	goto f
g:
	j = q
	goto h
i:
	k = b + 122
	goto j
k:
	l = l1 + 6
	goto l
c:
	return
}
func Fn23086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, g, o, h, p, i, e, q, f, j, r, k, s, t int32
	var l, u, v, d, w, x, y int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g&1 != 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+596)))
	if h&1 != 0 {
		d = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_extend16_s(g)
	if i < 0 {
		goto e
	}
	e = i >> 5
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+600))
	f = base.I32_extend16_s(h)
	if f < 0 {
		goto g
	}
	j = f >> 5
h:
	if e != j {
		d = b
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+608))
	if f&2 != 0 {
		goto i
	}
	k = r
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if t&2 != 0 {
		goto k
	}
	l = s
l:
	u = Fn27942(m, l, k, e<<1)
	a = m.M
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = v
b:
	w = Fn26653(m, d+592, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23046(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	return
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+596)))
	if o&1 == 0 {
		d = b
		goto b
	}
	goto a
e:
	e = p
	goto f
g:
	j = q
	goto h
i:
	k = b + 598
	goto j
k:
	l = l1 + 6
	goto l
c:
	return
}
func Fn23088(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, g, o, h, p, i, e, q, f, j, r, k, s, t int32
	var l, u, v, d, w, x, y int32
	_ = w
	n = m.G0
	c = n - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if b == 0 {
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if g&1 != 0 {
		goto d
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b)+248)))
	if h&1 != 0 {
		d = b
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = base.I32_extend16_s(g)
	if i < 0 {
		goto e
	}
	e = i >> 5
f:
	q = *(*int32)(unsafe.Add(a, uint32(b)+252))
	f = base.I32_extend16_s(h)
	if f < 0 {
		goto g
	}
	j = f >> 5
h:
	if e != j {
		d = b
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if f&2 != 0 {
		goto i
	}
	k = r
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if t&2 != 0 {
		goto k
	}
	l = s
l:
	u = Fn27942(m, l, k, e<<1)
	a = m.M
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = v
b:
	w = Fn26653(m, d+244, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23046(m, l0, c+12)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
a:
	m.G0 = c + 16
	return
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+248)))
	if o&1 == 0 {
		d = b
		goto b
	}
	goto a
e:
	e = p
	goto f
g:
	j = q
	goto h
i:
	k = b + 250
	goto j
k:
	l = l1 + 6
	goto l
c:
	return
}
func Fn23132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, h, b, c, i, j, k, l, n, o, p, d, q, r, s, t int32
	var u, v, w, f, x, y, z, A, g, B, C, D int32
	_, _, _ = l, o, t
	e = 0
	h = m.G0
	b = h - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 40
	*(*uint16)(unsafe.Add(a, uint32(b)+32)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 33
	c = b + 16
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	if l0 == e {
		goto c
	}
	i = Fn27955(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = Fn25397(m, b+24, j, k, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn25400(m, b+24, 95, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = b + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if l1 == 0 {
		goto e
	}
	q = Fn27955(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = Fn25397(m, b+24, r, s, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[134]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn26376(m, v, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if f == 0 {
		goto g
	}
	g = f
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if B != 0 {
		goto i
	}
b:
	m.G0 = b + 80
	return g
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto d
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	goto f
g:
	y = *(*int32)(unsafe.Add(a, _consts[134]))
	z = Fn26376(m, y, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25407(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23280(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	r := m.M
	var a, d, e, f, j int64
	var g, k, l, b, n, h, o, p, q, i, c int32
	a = base.I64_extend_i32_s(l0) - 1
	d = a * 365
	if 0 < l0 {
		g = base.I32_wrap_i64(a)
		k = base.I32_div_u_s(g, int32(400))
		l = base.I32_div_u_s(g, int32(100))
		e = base.I64_extend_i32_u(k) + (d + int64(uint64(a)>>2)&1073741823) + 1721423
		f = base.I64_extend_i32_u(l)
	} else {
		b = 0 - l0
		n = base.I32_div_u_s(b, int32(400))
		h = -1
		o = base.I32_div_u_s(b, int32(100))
		e = base.I64_extend_i32_s(1721422-int32(uint32(b)>>2)) + base.I64_extend_i32_s(n^h) + d
		f = base.I64_extend_i32_s(o ^ h)
	}
	if l0&3 != 0 {
		c = 0
	} else {
		p = base.I32_rem_s(l0, int32(100))
		if p != 0 {
			c = 12
		} else {
			q = base.I32_rem_s(l0, int32(400))
			if q != 0 {
				i = 0
			} else {
				i = 12
			}
			c = i
		}
	}
	j = int64(*(*int16)(unsafe.Add(r, uint32(l1<<1+c<<1)+uint32(_consts[135]))))
	return j + (base.I64_extend_i32_s(l2) + e - f) - 2440586
}
func Fn23409(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, i, f, b, j, d, e, k, h, l, c int32
	g = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if f < g {
		goto c
	}
	b = f >> 5
d:
	if b == 0 {
		c = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f&2 != 0 {
		goto e
	}
	d = j
f:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if e != 104 {
		goto g
	}
	if b < 2 {
		goto a
	}
h:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if k|32 != 105 {
		goto a
	}
	h = 1
	if b == 2 {
		c = h
		goto b
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	switch l - 65 {
	case 0, 4, 32, 36:
		goto a
	default:
		c = h
	}
b:
	return c
c:
	b = i
	goto d
a:
	c = base.B2i32(e == 73)
	goto b
e:
	d = l0 + 6
	goto f
g:
	if base.B2i32(e == 72)&base.B2i32(2 <= b) != 0 {
		goto h
	}
	if e == 105 {
		c = 1
		goto b
	}
	goto a
	goto a
}
func Fn23410(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, i, g, c, d, j, e, f, k, l, n, a int32
	h = 0
	i = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	g = int32(*(*int16)(unsafe.Add(b, uint32(l0)+4)))
	if g < h {
		goto d
	}
	c = g >> 5
e:
	if c == 0 {
		a = h
		goto a
	}
	d = 1
	j = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if g&2 != 0 {
		goto f
	}
	e = j
g:
	f = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	switch f - 104 {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto i
	case 7:
		a = d
		goto a
	default:
	}
	if f == 56 {
		a = d
		goto a
	}
	if f == 79 {
		a = d
		goto a
	}
i:
	if base.B2i32(f == 72)&base.B2i32(2 <= c) != 0 {
		goto c
	}
	if c < 2 {
		goto b
	}
	if f != 49 {
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	if k != 49 {
		goto b
	}
	if c == 2 {
		a = d
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(b, uint32(e)+4)))
	if l == 32 {
		a = d
		goto a
	}
b:
	return 0
a:
	return a
d:
	c = i
	goto e
c:
	n = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	a = base.B2i32((n-79)&65503 == 0)
	goto a
h:
	if c < 2 {
		goto b
	}
	goto c
f:
	e = l0 + 6
	goto g
}
func Fn23414(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, h, i, j, k, l, n, o, p, q, d, r, s int32
	var e, t, u, v, w, x, y int32
	_, _, _, _, _, _ = n, p, r, t, v, x
	f = m.G0
	c = f - 144
	m.G0 = c
	b = Fn25405(m, 280)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto c
	}
b:
	m.G0 = c + 144
	return b
a:
	return 0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	i = Fn26640(m, c+80, l0+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26640(m, c+12, l0+76)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902940
	n = Fn26640(m, b+8, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26640(m, b+76, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 23902800
	d = 148
	r = Fn26640(m, b+d, l0+d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 216
	t = Fn26640(m, b+e, l0+e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn25953(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn25953(m, c+76)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, l, n, o, f, p, g, c, h, q, d, r, i, s, t int32
	var u, v, w, x, j, k, y, z int32
	_, _, _ = n, u, y
	e = m.G0
	b = e + -64
	m.G0 = b
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24307284
	n = Fn23201(m, l1, l2, b, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p <= f {
		goto c
	}
d:
	y = Fn26647(m, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	c = base.I32_extend16_s(g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g&17 != 0 {
		d = f
		goto b
	}
	if c&2 != 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = q
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c < 0 {
		goto f
	}
	i = c >> 5
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+20))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, d, i)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if j < 0 {
		goto h
	}
	k = j >> 5
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w + k
	goto d
e:
	d = e + -58
	goto b
f:
	i = r
	goto g
h:
	k = x
	goto i
}
func Fn23476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, k, l, n, c, o, p, d, g, h, e, q, r, s, f int32
	var i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
	if k != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 23988876
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+92))
	c = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, b+4, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 6
	d = 0
	if c == d {
		f = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if g != 0 {
		goto f
	}
c:
	Fn24872(m, c-8)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = d
b:
	i = f
g:
	m.G0 = b + 16
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65804
	i = 0
	goto g
a:
	return 0
e:
	f = c
	goto b
f:
	h = 96
	e = g*h + c - h
h:
	q = Fn23181(m, e)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if c != q {
		e = e - 96
		goto h
	}
	goto c
	goto c
}
func Fn23579(m *base.Module, l0 int32) {
	a := m.M
	var d, h, f, e, i, g, b, j, k, l, n int32
	var c int64
	_ = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 2
	d = l0 + 16
	h = 17
	*(*uint8)(unsafe.Add(a, uint32(d)+10)) = uint8(h)
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = 23903124
	e = l0 + 28
	i = 17
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(i)
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = 23903124
	b = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+108)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = -2
	j = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+76)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+164)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+156)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+128)) = uint8(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+112)) = c
	k = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+100)) = uint16(k)
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = c
	*(*uint16)(unsafe.Add(a, uint32(l0)+152)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = 12884901888
	l = Fn25525(m, l0+184)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	return
}
func Fn23581(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, c, l, d, e, n, f, o, g, p, h, q, r, i int32
	var s, t int32
	var u, v, w, x int64
	_ = s
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	u = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	b = 16
	Fn23429(m, l0+b, l1+b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 28
	Fn23429(m, l0+c, l1+c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 40
	base.MemoryCopy(m, l0+d, l1+d, int32(69))
	e = 112
	Fn23853(m, l0+e, l1+e)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+128))
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = w
	f = 136
	Fn23743(m, l0+f, l1+f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 148
	Fn23860(m, l0+g, l1+g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 160
	Fn23860(m, l0+h, l1+h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = r
	x = *(*int64)(unsafe.Add(a, uint32(l1)+172))
	*(*int64)(unsafe.Add(a, uint32(l0)+172)) = x
	i = 184
	s = Fn25531(m, l0+i, l1+i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
}
func Fn23605(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, b, n, o, p, q, r, s, g, h, i, d, t, j, u int32
	var v, e, k, w, x, y int32
	var l int64
	_ = n
	c = 0
	f = m.G0
	b = f + -64
	m.G0 = b
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 8
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f + -44
	n = Fn23600(m, b, l1, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn23595(m, b, l2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn23431(m, l0, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn24872(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 0 < g {
		goto c
	}
d:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if w != 0 {
		goto e
	}
b:
	m.G0 = b - -64
	return
a:
	return
c:
	h = g
	i = 0
	d = c
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(t+d)))
	if j != 0 {
		goto g
	}
	e = h
h:
	k = i + 1
	if k < e {
		h = e
		i = k
		d = d + 4
		goto f
	}
	goto d
g:
	Fn24872(m, j)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = v
	goto h
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25407(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, o, p, e, g, q, h, r, s, t, u int32
	var v, w, c, d, i, x, y, z, A, B, C int32
	_, _, _, _ = n, s, v, B
	j = m.G0
	b = j - 112
	m.G0 = b
	f = Fn25528(m, b+12, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn23650(m, b+48, f, l2, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn25523(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = int32(*(*int16)(unsafe.Add(a, uint32(b)+52)))
	if e < 0 {
		goto c
	}
	g = e >> 5
d:
	if g != 1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if e&2 != 0 {
		goto f
	}
	h = q
g:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	switch r - 48 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
e:
	c = b + 48
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	d = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(d)
	if d&2 != 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	if d < 0 {
		goto k
	}
l:
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
a:
	B = Fn26647(m, b+48)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b + 112
		return
	}
b:
	return
c:
	g = p
	goto d
i:
	if l4 == 0 {
		goto m
	}
	v = Fn26640(m, l0, l4+640)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
h:
	s = Fn26640(m, l0, l3+640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	goto a
f:
	h = b + 54
	goto g
m:
	u = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24307284
	goto a
j:
	if l0 == c {
		goto a
	}
	i = d >> 5 << 1
	if i == 0 {
		goto a
	}
	base.MemoryCopy(m, l0+6, b+54, i)
	goto a
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	goto l
}
func Fn23659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, c, k, l, n, f, d, o, p, g, q, r, h, i, s int32
	var t, e, u, v, w int32
	_, _ = s, u
	j = m.G0
	b = j - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	if c != 0 {
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+776))
	d = Fn23532(m, b, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn23833(m, l2+96, d, l3)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = 5
	if f == 0 {
		e = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < q {
		e = g
		goto b
	}
	Fn24254(m, b - -64, f, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = Fn24664(m, b - -64)
	a = m.M
	if h < 0 {
		goto e
	}
	i = h
f:
	s = Fn26647(m, b - -64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = i
b:
	u = Fn23530(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+180)) = l0 + e*96 + 8
	w = *(*int32)(unsafe.Add(a, uint32(l0)+784))
	*(*int32)(unsafe.Add(a, uint32(l2)+176)) = w
	m.G0 = b + 128
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	m.T0[l].(func(*base.Module, int32, int32, int32, int32))(m, c, l1, l2, l3)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto d
	}
a:
	return
e:
	i = 5
	goto f
}
func Fn23865(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, c, r, b, s, t, j, k, d, l, n, u, o, v int32
	var w, e, p, x, y, z, A, B, f, q, C, D, E int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g < h {
		goto c
	}
d:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if C != 0 {
		goto e
	}
b:
	return
c:
	i = h
	c = g
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(r+c<<2)))
	if b != 0 {
		goto g
	}
	f = i
h:
	q = c + 1
	if q < f {
		i = f
		c = q
		goto f
	}
	goto d
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn24872(m, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 0 < j {
		goto i
	}
j:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if x != 0 {
		goto k
	}
l:
	Fn24872(m, b)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = B
		goto h
	}
a:
	return
i:
	k = 0
	d = k
	l = j
	n = k
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(u+d)))
	if o != 0 {
		goto n
	}
	e = l
o:
	p = n + 1
	if p < e {
		d = d + 4
		l = e
		n = p
		goto m
	}
	goto j
n:
	Fn24872(m, o)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = w
	goto o
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn25407(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto l
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn25407(m, D)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, d, g, n, h, o, e, c, p, i, q, r, s, t, u int32
	var v, j, w, x, y, z, A, B, k, f, C int32
	var D int64
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	if 12 <= uint32(l2) {
		goto d
	}
	c = l1
e:
	p = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if p != 0 {
		goto f
	}
	i = 0
g:
	if c < i {
		goto b
	}
	q = Fn24085(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = Fn26551(m, q, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s != 0 {
		goto h
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	if v != 0 {
		goto i
	}
	j = 0
j:
	if c <= j {
		goto b
	}
	w = Fn24085(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn26551(m, w, c-1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if y == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = A + 23920576
c:
	C = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	m.G0 = b + 16
	return C
d:
	d = 12
	g = b + d
	if 0 <= l2 {
		goto k
	}
	h = 1
	o = base.I32_div_s(l2+h, d)
	e = o - h
l:
	if g != 0 {
		goto m
	}
n:
	c = e + l1
	goto e
k:
	n = base.I32_div_s(l2, d)
	e = n
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = l2 - d*e
	goto n
b:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = base.I64_rem_s(base.I64_extend_i32_s(c)*25+11, int64(33))
	if 7 < D {
		goto o
	}
	k = 23920576
p:
	f = B + k
	goto c
f:
	i = 1502
	goto g
a:
	return 0
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = u + 23920588
	goto c
i:
	j = 1502
	goto j
o:
	k = 23920588
	goto p
}
func Fn24092(m *base.Module) {
	a := m.M
	var e, r, c, h, s, t, u, b, v, w, x, y, z, k, d, A int32
	var f, B, l, n, C, D, i, E, F, G, H, I, J, K, L int32
	var N, O, o, P int64
	var g, p, q, j, Q float64
	_, _, _ = w, A, K
	e = 0
	r = m.G0
	c = r - 288
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = e
	h = Fn25527(m, c+12, 8688186, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = Fn24703(m, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	b = Fn22804(m, c+48, t, h, c+284)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23919956
	w = Fn25523(m, h)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+284))
	if y <= 0 {
		goto d
	}
e:
	K = Fn22805(m, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = c + 288
		return
	}
a:
	return
d:
	z = m.G0
	k = 16
	d = z - k
	m.G0 = d
	A = Fn27704(m, d)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(d)))
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	P = base.I64_div_s(O, o)
	g = base.F64_convert_i64_s(N*o + P)
	f = c + 284
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B <= 0 {
		goto f
	}
b:
	Fn22840(m, b, 1, -80, c+284)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Q = Fn22818(m, b, c+284)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[137])) = Q
	I = Fn22823(m, b, 1, c+284)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[138])) = I
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
f:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto h
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto i
	}
	C = Fn25718(m, g)
	a = m.M
	if C != 0 {
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	j = g
	i = D
c:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	E = i&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(E)
	base.MemoryFill(m, b+4, int32(0), int32(120))
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+124)) = uint8(F)
	goto b
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if l&16 != 0 {
		j = p
		i = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
i:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if n&16 != 0 {
		j = q
		i = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
}
func Fn24232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, Y, Z, aa, w, ab, ac, ad, ae, af, x, y, z, A, ag, ah int32
	var B, C, p, ai, aj, D, E, q, ak, F, g, c, h, al, am, G int32
	var an, H, ao, I, r, ap, s, J, aq, K, ar, t, as, u, at, L int32
	var au, N, k, O, i, av, j, aw, P, ax, ay, Q, az, aA, R, aB int32
	var aC, S, aD, aE, T, b, e, l, U, V, aF, aG, aH, aI, n, o int32
	var aJ, v, W, aK, aL, aM, aN, d, X, aO int32
	f = 0
	Y = m.G0
	m.G0 = Y - 32
	Z = m.G0
	if Z < f {
		goto h
	}
	if l0 == l1 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa-w)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad-w)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if base.B2i32(ac == af) == 0 {
		d = f
		goto a
	}
	x = 76
	y = l0 + x
	z = l1 + x
	A = 9355702
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	switch ag {
	case 0:
		p = A
		goto d
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G0
	m.G0 = aO + 32
	return X
i:
	X = 1
	goto f
a:
	X = d
	goto f
m:
	if base.B2i32(ak == 0) == 0 {
		d = f
		goto a
	}
	F = 112
	g = l0 + F
	c = l1 + F
	h = 0
	if g == c {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if al != am {
		b = h
		goto b
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if G&1 != 0 {
		goto o
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if H&1 != 0 {
		b = h
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	I = base.I32_extend16_s(G)
	if I < 0 {
		goto p
	}
	r = I >> 5
q:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = base.I32_extend16_s(H)
	if s < 0 {
		goto r
	}
	J = s >> 5
s:
	if r != J {
		b = h
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if s&2 != 0 {
		goto t
	}
	K = aq
u:
	ar = Fn26659(m, l0+120, K, r)
	a = m.M
	if ar == 0 {
		b = h
		goto b
	}
v:
	t = *(*int32)(unsafe.Add(a, uint32(g)+80))
	as = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if t != as {
		b = h
		goto b
	}
	u = 1
	if t <= 0 {
		b = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(g)+72))
	L = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+72))
	N = *(*int32)(unsafe.Add(a, uint32(au)))
	if L == N {
		b = u
		goto b
	}
	k = 0
	O = t
w:
	i = k + L
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	j = k + N
	aw = *(*int32)(unsafe.Add(a, uint32(j)))
	if av != aw {
		goto x
	}
	P = 4
	ax = *(*int32)(unsafe.Add(a, uint32(i+P)))
	ay = *(*int32)(unsafe.Add(a, uint32(j+P)))
	if ax != ay {
		goto y
	}
	Q = 8
	az = int32(*(*uint16)(unsafe.Add(a, uint32(i+Q))))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(j+Q))))
	if az != aA {
		goto z
	}
	R = 10
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(i+R))))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(j+R))))
	if aB != aC {
		goto A
	}
	S = 12
	aD = *(*int32)(unsafe.Add(a, uint32(i+S)))
	aE = *(*int32)(unsafe.Add(a, uint32(j+S)))
	if aD != aE {
		goto B
	}
	T = O - 1
	if T != 0 {
		k = k + 16
		O = T
		goto w
	}
	b = u
b:
	e = b
c:
	if e == 0 {
		d = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if base.B2i32(l == U) == base.B2i32(V != U) {
		d = f
		goto a
	}
	if l != 0 {
		goto C
	}
D:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	o = 0
	aJ = base.B2i32(n == o)
	v = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	W = base.B2i32(aJ^base.B2i32(v == o) == o)
	if n == o {
		d = W
		goto a
	}
	if v == 0 {
		d = W
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, n, v)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto g
	}
	d = aM
	goto a
e:
	ak = Fn27948(m, p, q)
	a = m.M
	goto m
E:
	q = l0 + 95
	goto e
d:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	switch ai {
	case 0:
		q = A
		goto e
	case 1:
		goto E
	case 2:
		goto F
	default:
		goto l
	}
j:
	p = l1 + 95
	goto d
k:
	ah = *(*int32)(unsafe.Add(a, uint32(z)+28))
	B = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if B != 0 {
		goto G
	}
	C = 9355702
H:
	p = C
	goto d
G:
	C = B
	goto H
F:
	aj = *(*int32)(unsafe.Add(a, uint32(y)+28))
	D = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if D != 0 {
		goto I
	}
	E = 9355702
J:
	q = E
	goto e
I:
	E = D
	goto J
n:
	e = 1
	goto c
o:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if an&1 != 0 {
		goto v
	}
	b = h
	goto b
p:
	r = ao
	goto q
r:
	J = ap
	goto s
t:
	K = l1 + 126
	goto u
x:
	e = 0
	goto c
y:
	e = 0
	goto c
z:
	e = 0
	goto c
A:
	e = 0
	goto c
B:
	e = 0
	goto c
C:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	aH = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, l, V)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto g
	}
	if aH == 0 {
		d = f
		goto a
	}
	goto D
g:
	return 0
}
func Fn24293(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, c, h, d, i, b, j, k, l, n, o, p, q, r, s int32
	var e, t, u, v, w, x, y, z, A, B, C int32
	_, _ = y, A
	f = m.G0
	m.G0 = f - 32
	g = m.G0
	if g < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23928524
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c != 0 {
		goto d
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if d != 0 {
		goto f
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if b != 0 {
		goto h
	}
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	Fn26356(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn26767(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn26972(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if e != 0 {
		goto j
	}
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	Fn26371(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	y = Fn25523(m, l0+88)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26647(m, l0+24)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = m.G0
	m.G0 = C + 32
	return l0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn25951(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto e
	}
a:
	return 0
f:
	Fn24872(m, d)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto g
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto i
j:
	t = Fn26540(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24872(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, f, k, l, g, n, b, o, h, i, d int32
	var c int64
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e < j {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if f == 0 {
		goto c
	}
	i = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	d = 1
a:
	return d
c:
	k = Fn25625(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g < n {
		d = g
		goto a
	}
	b = Fn25405(m, 84)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	if b == 0 {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 301989888
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = b
	i = b
	goto d
b:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = h
	return h
}
func Fn24429(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, f, l, n, o, p, e, q, r, s, t, u, v, w int32
	var x, y, z, A, g, h, B, i, C int32
	var c int64
	var D, d float64
	_ = y
	j = m.G0
	b = j + -64
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+136))
	o = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 7 {
		d = l1
		goto b
	}
	if 9218868437227405312 < uint64(base.I64_reinterpret_f64(l1)&9223372036854775807) {
		d = l1
		goto b
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		d = l1
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(e)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b))) = 23908372
	Fn23566(m, b, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+136))
	u = m.T0[t].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn23549(m, b, 0-r, u, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	D = Fn23553(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn23530(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = D
b:
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = int32(*(*int16)(unsafe.Add(a, uint32(l3)+4)))
	if g < 0 {
		goto c
	}
	h = g >> 5
d:
	Fn24106(m, l2, d, l3, h, 0, l4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if f < 0 {
		goto e
	}
	i = f >> 5
f:
	Fn24427(m, l0, i, l3, l4)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		m.G0 = b - -64
		return
	}
a:
	return
c:
	h = A
	goto d
e:
	i = k
	goto f
}
func Fn24709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, ad, d, ae, s, af, B, i, j, C, ag, t, k, u, D, E int32
	var F, e, ah, G, ai, v, w, H, I, x, J, y, K, L, N, O int32
	var P, f, g, aj, z, Q, ak, b, c, l, al, R, S, T, U, V int32
	var n, o, W, p, am, X, q, an, Y, A, Z, ao, aa, ap, ab, ac int32
	var r int32
	h = 0
	ad = m.G0
	d = ad - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(h)
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if h < ae {
		r = h
		goto c
	}
	s = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if B < s {
		goto e
	}
	i = B >> 5
f:
	j = 11
	C = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	if C&1 != 0 {
		f = 255
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = base.I32_extend16_s(C)
	if t < 0 {
		goto g
	}
	k = t >> 5
h:
	if s < k {
		goto i
	}
	u = k
j:
	D = k - u
	if i < D {
		goto k
	}
	E = D
l:
	F = 0
	if F <= i {
		goto m
	}
	e = F
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 23938544
	ai = base.B2i32(e < j)
	v = base.B2i32(j < e) - ai
	if e < j {
		goto o
	}
	w = j
p:
	if w <= 0 {
		f = v
		goto a
	}
	if t&2 != 0 {
		goto q
	}
	H = ah
r:
	I = u<<1 + H
	if I == G {
		f = v
		goto a
	}
	x = I
	J = w + 1
	y = G
s:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if K == L {
		goto t
	}
	f = int32(uint32(K-L)>>15) | 1
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 23938544
	if base.I32_extend8_s(f) != 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	r = h
c:
	m.G0 = d + 16
	return r
e:
	i = af
	goto f
g:
	k = ag
	goto h
i:
	u = s
	goto j
k:
	E = i
	goto l
m:
	e = E
	goto n
o:
	w = e
	goto p
q:
	H = l0 + 6
	goto r
t:
	N = 2
	O = 1
	P = J - O
	if O < P {
		x = x + N
		J = P
		y = y + N
		goto s
	}
	f = v
	goto a
w:
	z = 0
x:
	Q = z + 2
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(g+z))))
	if ak != 0 {
		z = Q
		goto x
	}
	b = (Q - 2) >> 1
	if b < l2 {
		goto y
	}
	c = l2
z:
	if c <= 0 {
		goto d
	}
	if c&1 != 0 {
		goto A
	}
	T = g
	U = l1
	V = c
B:
	if c == 1 {
		goto d
	}
	n = T
	o = U
	W = V + 2
C:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32(p) <= 127 {
		goto D
	}
E:
	X = 0
F:
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(X)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(n+2))))
	if uint32(q) <= 127 {
		goto G
	}
H:
	Y = 0
I:
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(Y)
	A = 2
	Z = W - A
	if A < Z {
		n = n + 4
		o = o + A
		W = Z
		goto C
	}
d:
	if l2 < b {
		goto J
	}
	if l3 == 0 {
		goto b
	}
	if b < 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < ao {
		goto b
	}
	if b < l2 {
		goto K
	}
	if l2 == b {
		goto L
	}
	ab = 15
M:
	ac = ab
N:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ac
b:
	r = b
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	g = Fn24715(m, l0, d+12)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto O
	}
	if g != 0 {
		goto w
	}
	goto v
O:
	return 0
y:
	c = b
	goto z
A:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(l) <= 127 {
		goto P
	}
Q:
	R = 0
R:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(R)
	S = 1
	T = g + 2
	U = l1 + S
	V = c - S
	goto B
P:
	al = *(*int32)(unsafe.Add(a, uint32(int32(uint32(l)>>3)&8188)+uint32(_consts[139])))
	if int32(uint32(al)>>(uint(l)%32))&1 != 0 {
		R = l
		goto R
	}
	goto Q
D:
	am = *(*int32)(unsafe.Add(a, uint32(int32(uint32(p)>>3)&8188)+uint32(_consts[139])))
	if int32(uint32(am)>>(uint(p)%32))&1 != 0 {
		X = p
		goto F
	}
	goto E
G:
	an = *(*int32)(unsafe.Add(a, uint32(int32(uint32(q)>>3)&8188)+uint32(_consts[139])))
	if int32(uint32(an)>>(uint(q)%32))&1 != 0 {
		Y = q
		goto I
	}
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 15
	r = b
	goto c
K:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(aa)
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ap == -124 {
		ac = aa
		goto N
	}
	goto b
L:
	ab = -124
	goto M
}
func Fn24876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, f, p, q, r, s, t, g, u, h, v, i, d, w, e int32
	var j, k, x, l, y, z, n, A, B, C, D, E, b int32
	c = 0
	if l0 == l1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	p = *(*int32)(unsafe.Add(a, uint32(o-f)))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r-f)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if q != t {
		b = c
		goto a
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if g&1 != 0 {
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if h&1 != 0 {
		b = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = base.I32_extend16_s(g)
	if i < 0 {
		goto d
	}
	d = i >> 5
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = base.I32_extend16_s(h)
	if e < 0 {
		goto f
	}
	j = e >> 5
g:
	if d != j {
		b = c
		goto a
	}
	k = l0 + 4
	x = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if e&2 != 0 {
		goto h
	}
	l = x
i:
	y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k)+4)))
	if z&2 != 0 {
		goto j
	}
	n = y
k:
	A = Fn27942(m, n, l, d<<1)
	a = m.M
	if base.B2i32(A == 0) == 0 {
		b = c
		goto a
	}
l:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if B != C {
		b = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b = base.B2i32(D == E)
a:
	return b
b:
	return 1
c:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if u&1 != 0 {
		goto l
	}
	b = c
	goto a
d:
	d = v
	goto e
f:
	j = w
	goto g
h:
	l = l1 + 10
	goto i
j:
	n = l0 + 10
	goto k
}
func Fn24906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, y, l, z, A, B, C, D, d, E, n, F, G, H, I, J int32
	var o, K, p, L, q, f, N, g, r, O, s, P, Q, R, S, T int32
	var b, t, U, V, h, W, X, Y, i, j, k, u, v, c int32
	var w, x float64
	e = 0
	if l0 == l1 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = 4
	z = *(*int32)(unsafe.Add(a, uint32(y-l)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B-l)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if A != D {
		c = e
		goto a
	}
	d = 0
	if l0 == l1 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 4
	F = *(*int32)(unsafe.Add(a, uint32(E-n)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(H-n)))
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if G != J {
		b = d
		goto b
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if o&1 != 0 {
		goto e
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if p&1 != 0 {
		b = d
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = base.I32_extend16_s(o)
	if q < 0 {
		goto f
	}
	f = q >> 5
g:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = base.I32_extend16_s(p)
	if g < 0 {
		goto h
	}
	r = g >> 5
i:
	if f != r {
		b = d
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if g&2 != 0 {
		goto j
	}
	s = O
k:
	P = Fn26659(m, l0+4, s, f)
	a = m.M
	if P == 0 {
		b = d
		goto b
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if Q != R {
		b = d
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	b = base.B2i32(S == T)
b:
	t = b
m:
	if t == 0 {
		c = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	if U != V {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if h != W {
		c = e
		goto a
	}
	if h <= 0 {
		c = 1
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	i = Y
	j = X
	k = h - 1
n:
	w = *(*float64)(unsafe.Add(a, uint32(i)))
	x = *(*float64)(unsafe.Add(a, uint32(j)))
	u = base.F64_eq(w, x)
	if base.F64_ne(w, x) != 0 {
		c = u
		goto a
	}
	v = 8
	if k != 0 {
		i = i + v
		j = j + v
		k = k - 1
		goto n
	}
	c = u
a:
	return c
c:
	return 1
d:
	t = 1
	goto m
e:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+8)))
	if K&1 != 0 {
		goto l
	}
	b = d
	goto b
f:
	f = L
	goto g
h:
	r = N
	goto i
j:
	s = l1 + 10
	goto k
}
func Fn24944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, c, g, n, e, o, p, q, r, s, d, f, h, t int32
	var u, i, v, w, x, j, y, z, A int32
	_ = z
	k = m.G0
	b = k - 96
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l <= 0 {
		goto g
	}
h:
	m.G0 = b + 96
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	c = b + 32
	g = base.B2i32(l3 == -1)
	n = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c))) = 24307284
	e = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if e == 0 {
		goto i
	}
	if l3 < -1 {
		goto a
	}
	if base.B2i32(g == 0)&base.B2i32(l3 == -1) != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	if l3 == -1 {
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(e+l3<<1))))
	if p != 0 {
		goto a
	}
	d = l3
	f = 8
c:
	if d <= 1023 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	h = f | -32
k:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + base.B2i32(g != 0)
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23988876
	if l4 != 0 {
		goto l
	}
	i = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v)+44))
	m.T0[w].(func(*base.Module, int32, int32, int32, int32))(m, l0, c, l1, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == -1 {
		goto n
	}
	if l4 != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 9
f:
	z = Fn26647(m, c)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
	goto h
i:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(o)
	goto d
b:
	if l3 != -1 {
		d = l3
		f = 8
		goto c
	}
	r = Fn26892(m, e)
	a = m.M
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	d = r
	f = s
	goto c
a:
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(q)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto d
j:
	h = f&31 | d<<5
	goto k
l:
	u = *(*int32)(unsafe.Add(a, uint32(l4)))
	i = u
	goto m
e:
	return
n:
	if l4 == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l4))) = y
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(l4))) = j
	goto p
}
func Fn25293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, e, i, f, j, k, l, b, d, g, n, o, p, q int32
	_ = j
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23947664
	e = Fn26640(m, l0+4, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = l2
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(f)
	j = Fn26628(m, e, c+14, f, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = int32(*(*int16)(unsafe.Add(a, uint32(l0)+8)))
	if b < 0 {
		goto d
	}
	d = b >> 5
e:
	g = d - 1
	if g != 0 {
		goto c
	}
	if b&1 == 0 {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if n&1 != 0 {
		goto f
	}
a:
	m.G0 = c + 16
	return l0
b:
	return 0
c:
	if d == 0 {
		goto a
	}
	if d <= 1024 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	q = b | 65504
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(q)
	goto a
d:
	d = l
	goto e
f:
	o = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(o)
	goto a
g:
	p = b&31 | g<<5
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(p)
	goto a
}
func Fn25302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, h, i, j, k, l, n, c, d, b, e, o, p, q, r, f int32
	var s, t, u, v int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < i {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+32))
	l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < c {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if b < d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if e < b {
		goto a
	}
	if e <= l {
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
g:
	v = m.G0
	m.G0 = v + 32
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto g
c:
	return
f:
	if b != 0 {
		goto h
	}
d:
	f = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	m.T0[t].(func(*base.Module, int32, int32, int32, int32, int32))(m, l0, l1, l2, f, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+36))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l1, b-1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	if q&64512 == 55296 {
		goto b
	}
	goto d
	goto d
}
func Fn25377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, g, h, e, f, i, b, c, o, p, q, r, j, d, s, t int32
	var k, l, u int32
	n = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g != 0 {
		goto b
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return u
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = h + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f <= h {
		goto d
	}
	k = f
	l = g
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*uint8)(unsafe.Add(a, uint32(l+(k-e)))) = uint8(n)
	goto c
d:
	i = f
f:
	b = i << 1
	if b <= e {
		i = b
		goto f
	}
	c = Fn25405(m, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d != 0 {
		goto h
	}
i:
	Fn25407(m, j)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
		k = b
		l = c
		goto e
	}
a:
	return 0
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Fn25407(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	return r
h:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	base.MemoryCopy(m, c+(b-d), j+(s-d), d)
	goto i
}
func Fn25406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, d, j, k, l, n, e, o, p, f, q, r, s, t int32
	var g, b, u int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	c = 23949024
	if l0 == c {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[142]))
	if f != 0 {
		goto f
	}
	t = Fn27980(m, l0, l1)
	a = m.M
	g = t
g:
	b = g
a:
	u = m.G0
	m.G0 = u + 32
	return b
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 == 0 {
		g = c
		goto g
	}
	d = *(*int32)(unsafe.Add(a, _consts[140]))
	if d == 0 {
		n = Fn27977(m, l1)
		a = m.M
		b = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[141]))
	k = m.T0[d].(func(*base.Module, int32, int32) int32)(m, j, l1)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto a
	}
b:
	return 0
e:
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	if e == 0 {
		Fn27978(m, l0)
		a = m.M
		b = 23949024
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[141]))
	m.T0[e].(func(*base.Module, int32, int32))(m, o, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = 23949024
	goto a
f:
	q = *(*int32)(unsafe.Add(a, _consts[141]))
	r = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, q, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = r
	goto a
}
func Fn25582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, b, f, c, g, h, i, j int32
	var d, k, l, n int64
	e = m.G0
	b = e - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < f {
		goto a
	}
	g = Fn27955(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	h = Fn27955(m, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
	i = Fn27955(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	k = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn25581(m, l0, l1, b+16, b+8, b, 1, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
a:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = d
	c = 9355702
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8882867
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = d
	goto c
b:
	return
}
func Fn25729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, k, l, n, o, p, q, r, s, d, i, t, u, v, w, x int32
	var y, z, e, A, B, b, C, D, E, F, G, j, H int32
	var I, f, g, c int64
	_ = v
	h = 0
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < h {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l6)))
	if n <= 0 {
		goto d
	}
	j = h
e:
	H = m.G0
	m.G0 = H + 32
	return j
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn26919(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = Fn26918(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26921(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = Fn26918(m, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = base.I32_wrap_i64(f)
	if l3 <= d {
		b = d
		c = f
		goto b
	}
	i = l0 + 4
	t = Fn26551(m, i, q)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		b = d
		c = f
		goto b
	}
f:
	v = Fn26915(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26921(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = Fn26918(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = base.I32_wrap_i64(g)
	if l3 <= e {
		b = e
		c = g
		goto b
	}
	A = Fn26551(m, i, x)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A != 0 {
		goto f
	}
	b = e
	c = g
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+24))
	E = m.T0[D].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, l1, base.I32_wrap_i64(I), b, l4, l5, l6)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn26919(m, l1, base.I64_extend32_s(c))
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = E
		goto e
	}
a:
	return 0
}
func Fn25837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, i, f, b, c, g, j, k, l, h, n, o, p, q, r int32
	var s int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 < i {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	if 99 <= f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+712)) = f + 1
	g = Fn25405(m, 120)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	if g != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = 7
	r = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(l0+r<<2+312))) = 0
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 66051
	b = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b == 0 {
		goto a
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(c)
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(c)
	s = *(*int64)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	return c
b:
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	h = Fn25825(m, g, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(l0+o<<2+312))) = h
	return h
}
func Fn25851(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, o, g, b, p, q, h, r, s, j, t, u, v, w, x, y int32
	var z, A, B, d, C, D, c, E, F, i, G, H, k, I, J, K int32
	var L, N, O, P, Q, R, e, S, T, l, U, V, W, X, Y, Z int32
	var aa, ab, ac, f, ad, ae int32
	n = m.G0
	m.G0 = n - 32
	o = m.G0
	if o < 0 {
		goto d
	}
	if l1 != 0 {
		goto e
	}
f:
	ae = m.G0
	m.G0 = ae + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(uint32(g) <= 6)&(int32(base.Ui32(int32(113))>>(uint(g)%32))&1) == 0 {
		goto g
	}
	f = int32(base.Ui32(int32(48)) >> (uint(g) % 32))
a:
	ad = f & 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+96)) = uint8(ad)
	goto f
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = m.G0
	m.G0 = p - 32
	q = m.G0
	if q < 0 {
		goto h
	}
	if b != 0 {
		goto i
	}
j:
	D = m.G0
	m.G0 = D + 32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = m.G0
	m.G0 = E - 32
	F = m.G0
	if F < 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
m:
	T = m.G0
	m.G0 = T + 32
	l = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch U - 8 {
	case 0:
		goto n
	case 1:
		goto o
	case 2, 4:
		f = l
		goto a
	default:
	}
	f = 0
	goto a
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if base.B2i32(uint32(h) <= 6)&(int32(base.Ui32(int32(113))>>(uint(h)%32))&1) == 0 {
		goto p
	}
	d = int32(base.Ui32(int32(48)) >> (uint(h) % 32))
b:
	C = d & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(C)
	goto j
p:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn25851(m, l0, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn25851(m, l0, s)
	a = m.M
	j = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	switch t - 8 {
	case 0:
		goto q
	case 1:
		goto r
	case 2, 4:
		d = j
		goto b
	default:
	}
	d = 0
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+96)))
	if z == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+96)))
	d = base.B2i32(B != 0)
	goto b
r:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+96)))
	if v != 0 {
		d = j
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+96)))
	d = base.B2i32(x != 0)
	goto b
s:
	d = 0
	goto b
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(uint32(i) <= 6)&(int32(base.Ui32(int32(113))>>(uint(i)%32))&1) == 0 {
		goto t
	}
	e = int32(base.Ui32(int32(48)) >> (uint(i) % 32))
c:
	S = e & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+96)) = uint8(S)
	goto m
t:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn25851(m, l0, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn25851(m, l0, H)
	a = m.M
	k = 1
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	switch I - 8 {
	case 0:
		goto u
	case 1:
		goto v
	case 2, 4:
		e = k
		goto c
	default:
	}
	e = 0
	goto c
u:
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+96)))
	if P == 0 {
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+96)))
	e = base.B2i32(R != 0)
	goto c
v:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+96)))
	if K != 0 {
		e = k
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L)+96)))
	e = base.B2i32(N != 0)
	goto c
w:
	e = 0
	goto c
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+96)))
	if aa == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+96)))
	f = base.B2i32(ac != 0)
	goto a
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+96)))
	if W != 0 {
		f = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+96)))
	f = base.B2i32(Y != 0)
	goto a
x:
	f = 0
	goto a
}
func Fn25914(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, g, F, G, k, l, n, o, p, H, q, c, h int32
	var I, r, d, s, t, u, J, i, K, L, N, O, P, v, w, x int32
	var y, z, Q, A, e, j, R, B, f int32
	_ = L
	C = m.G0
	b = C - 16
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+32))
	g = m.T0[E].(func(*base.Module, int32, int32) int32)(m, l0, l2)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	if g == 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	l = b + 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = n + 1
	p = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if p <= o {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	q = 12
	c = H + n*q + q
	h = o
f:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= I {
		goto g
	}
	r = h + 1
	if r < p {
		c = c + 12
		h = r
		goto f
	}
	d = 0
c:
	if d == 0 {
		goto b
	}
	s = d
h:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if G&1 != 0 {
		goto i
	}
	i = Fn25405(m, 64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	if i != 0 {
		goto j
	}
k:
	Fn26378(m, t, i, l0, l2)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < P {
		goto b
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	w = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if z <= y {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	A = 12
	e = Q + x*A + A
	j = y
n:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 0 <= R {
		goto o
	}
	B = j + 1
	if B < z {
		e = e + 12
		j = B
		goto n
	}
	f = 0
d:
	if f != 0 {
		s = f
		goto h
	}
b:
	m.G0 = b + 16
	return
a:
	return
e:
	d = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	d = c
	goto c
i:
	Fn26385(m, t, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto l
j:
	L = Fn26640(m, i, u)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto k
m:
	f = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	f = e
	goto d
}
func Fn25987(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, f, q, r, s, t, u, v, w, g, h, c, d, i, x int32
	var y, j, k, z, l, A, n, B, C, o, b int32
	e = 0
	if l0 == l1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	q = *(*int32)(unsafe.Add(a, uint32(p-f)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s-f)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if r != u {
		b = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if v != w {
		b = e
		goto a
	}
	g = 1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h <= 0 {
		b = g
		goto a
	}
	c = 60
	d = e
	i = h
d:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l0+c))))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(l1+c))))
	if x != y {
		goto b
	}
	j = l0 + d
	k = 40
	z = *(*int32)(unsafe.Add(a, uint32(j+k)))
	l = l1 + d
	A = *(*int32)(unsafe.Add(a, uint32(l+k)))
	if z != A {
		goto b
	}
	n = 16
	B = *(*int32)(unsafe.Add(a, uint32(j+n)))
	C = *(*int32)(unsafe.Add(a, uint32(l+n)))
	if B != C {
		goto b
	}
	o = i - 1
	if o != 0 {
		c = c + 2
		d = d + 4
		i = o
		goto d
	}
	b = g
a:
	return b
c:
	return 1
e:
	b = 0
	goto a
b:
	goto e
}
func Fn26001(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, l, g, b, c, h, d, n, o, p, i, j, k, q int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	if e == 0 {
		goto b
	}
	b = e
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	if h < b {
		goto d
	}
	d = Fn25406(m, c, b<<4)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = d
	if d == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = o << 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	i = d
	j = p
f:
	k = i + j<<3
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(k))) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	*(*int32)(unsafe.Add(a, uint32(l0)+332)) = q + 1
	return
b:
	f = Fn25405(m, 80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = f
	if f == 0 {
		goto g
	}
	g = 10
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = g
	b = g
	goto c
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	return
d:
	i = c
	j = h
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+340)) = 7
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = c
	return
}
func Fn26047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, i, j, d int32
	if l1 <= 2 {
		if uint32(l0) <= 55295 {
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[144]))))
			b = l0&31 + e<<2
		} else {
			if uint32(l0) <= 65535 {
				if uint32(l0) < 56320 {
					c = 640
				} else {
					c = 0
				}
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[144]))))
				b = l0&31 + f<<2
			} else {
				if 1114111 < uint32(l0) {
					b = 6052
				} else {
					g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[145]))))
					h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[144]))))
					b = l0&31 + h<<2
				}
			}
		}
		i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[144]))))
		j = *(*int32)(unsafe.Add(a, uint32(l1<<2+i<<2)+uint32(_consts[146])))
		d = j
	} else {
		d = 0
	}
	return d
}
func Fn26051(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 159 {
		return base.B2i32(l0 == 9) | base.B2i32(l0 == 32)
	}
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[147]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[147]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[148]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[147]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[147]))))
	return base.B2i32(h&31 == 12)
}
func Fn26084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, o, c, f, g, b, d, p, e, i, q, r, j, s, t, k int32
	var l, n, u, v, w, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if h != 0 {
		goto d
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	return x
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = o + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if f < c {
		goto f
	}
	k = h
	l = f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	if l2 <= 0 {
		goto a
	}
	n = l2 << 1
	if n == 0 {
		goto a
	}
	base.MemoryCopy(m, k+(l-c)<<1, l1, n)
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	return u
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25407(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto e
f:
	g = f
i:
	b = g << 1
	if b <= c {
		g = b
		goto i
	}
	d = Fn25405(m, g<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if d == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e <= 0 {
		goto c
	}
	j = e << 1
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, d+(b-e)<<(uint(i)%32), q+(r-e)<<(uint(i)%32), j)
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25407(m, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
		k = d
		l = b
		goto g
	}
b:
	return 0
}
func Fn26086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, f, i, c, g, h, b, d, p, e, j, q, r, k, s, t int32
	var l, n, u, v, w int32
	o = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if i == 0 {
		goto c
	}
	c = f + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g <= f {
		goto d
	}
	l = g
	n = i
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c
	*(*uint16)(unsafe.Add(a, uint32(n+(l-c)<<1))) = uint16(o)
	return c
c:
	return f
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25407(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	return w
d:
	h = g
g:
	b = h << 1
	if b <= c {
		h = b
		goto g
	}
	d = Fn25405(m, h<<2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	j = 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if e <= 0 {
		goto b
	}
	k = e << 1
	if k == 0 {
		goto b
	}
	base.MemoryCopy(m, d+(b-e)<<(uint(j)%32), q+(r-e)<<(uint(j)%32), k)
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn25407(m, s)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
		l = b
		n = d
		goto e
	}
a:
	return 0
}
func Fn26117(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, d, f, g, h, i, a, j, k, l, b int32
	e = 65535
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if d < f {
		b = e
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if g <= d {
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0)+20))
	i = h + d<<1
	a = int32(*(*uint16)(unsafe.Add(c, uint32(i))))
	if a&63488 != 55296 {
		b = a
		goto a
	}
	if a&1024 == 0 {
		goto b
	}
	if d <= f {
		b = a
		goto a
	}
	l = int32(*(*uint16)(unsafe.Add(c, uint32(i-2))))
	if l&64512 != 55296 {
		b = a
		goto a
	}
	b = a + l<<10 - 56613888
a:
	return b
b:
	j = d + 1
	if j == g {
		b = a
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(c, uint32(h+j<<1))))
	if k&64512 != 56320 {
		b = a
		goto a
	}
	return a<<10 + k - 56613888
}
func Fn26259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, j, k, l, d, n, o, e, p, q, r, s, b, c, t int32
	var u int32
	var f, g int64
	_ = k
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if j != 0 {
		goto d
	}
	d = Fn26126(m, 9086675, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= 0 {
		goto e
	}
b:
	u = m.G0
	m.G0 = u + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = Fn26162(m, 9086675, l2)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto b
	}
a:
	return
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = f
	e = *(*int32)(unsafe.Add(a, _consts[140]))
	if e != 0 {
		goto f
	}
	s = Fn27977(m, 16)
	a = m.M
	b = s
g:
	if b != 0 {
		goto h
	}
	c = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	if c != 0 {
		goto j
	}
	Fn26128(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
f:
	p = *(*int32)(unsafe.Add(a, _consts[141]))
	q = m.T0[e].(func(*base.Module, int32, int32) int32)(m, p, 16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	goto g
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	c = b
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	goto b
}
func Fn26320(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.M
	var h, e, i, j, f, c, k, a, l, n, o, p, g, b int32
	h = m.G0
	e = h - 16
	m.G0 = e
	if l2 == 0 {
		goto d
	}
	if l5 != 0 {
		goto e
	}
	f = e + 12
f:
	c = Fn26321(m, l0, l1, l4, f)
	d = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	if l2 == 2 {
		goto g
	}
	a = 56319
h:
	if a < l1 {
		b = c
		goto a
	}
	if c < 55295 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(d, uint32(f)))
	if l3 == l {
		goto i
	}
	if l1 < 55296 {
		b = 55295
		goto a
	}
	*(*int32)(unsafe.Add(d, uint32(f))) = l3
	if uint32(c) <= uint32(a) {
		goto c
	}
	b = a
a:
	m.G0 = e + 16
	return b
d:
	i = Fn26321(m, l0, l1, l4, l5)
	d = m.M
	j = m.ExcPending
	if j == 0 {
		b = i
		goto a
	}
b:
	return 0
e:
	f = l5
	goto f
g:
	a = 57343
	goto h
c:
	n = Fn26321(m, l0, a+1, l4, e+8)
	d = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(d, uint32(e)+8))
	if p == l3 {
		goto j
	}
	g = a
k:
	b = g
	goto a
i:
	if uint32(a) <= uint32(c) {
		b = c
		goto a
	}
	goto c
j:
	g = n
	goto k
}
func Fn26362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, B, C, r, e, D, b, f, E, F, G, H, I, c, J, s int32
	var l, n, d, g, K, t, u, v, w, h, i, x, j, L, y, k int32
	var N, z, o, A, p, O int32
	q = 0
	B = m.G0
	m.G0 = B - 32
	C = m.G0
	if C < q {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
g:
	p = q
b:
	O = m.G0
	m.G0 = O + 32
	return p
e:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	p = 0
	goto b
f:
	e = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	if e == 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != 0 {
		goto i
	}
	H = Fn25405(m, b+13)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	c = H
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b + 9
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = J
	l = c
k:
	n = l + 4
	d = s + 1
	if d <= 0 {
		goto c
	}
	if d&1 != 0 {
		goto l
	}
	u = e
	v = n
	w = d
m:
	if d == 1 {
		goto c
	}
	h = u
	i = v
	x = w + 2
n:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(j) <= 127 {
		goto o
	}
p:
	y = 0
q:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(y)
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(k) <= 127 {
		goto r
	}
d:
	z = 0
s:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(z)
	o = 2
	A = x - o
	if o < A {
		h = h + 4
		i = i + o
		x = A
		goto n
	}
c:
	p = n
	goto b
a:
	return 0
i:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if b < E {
		s = b
		l = f
		goto k
	}
	F = Fn25406(m, f, b+13)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	c = F
	goto j
l:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if uint32(g) <= 127 {
		goto t
	}
u:
	t = 0
v:
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(t)
	u = e + 2
	v = l + 5
	w = d - 1
	goto m
t:
	K = *(*int32)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&8188)+uint32(_consts[139])))
	if int32(uint32(K)>>(uint(g)%32))&1 != 0 {
		t = g
		goto v
	}
	goto u
o:
	L = *(*int32)(unsafe.Add(a, uint32(int32(uint32(j)>>3)&8188)+uint32(_consts[139])))
	if int32(uint32(L)>>(uint(j)%32))&1 != 0 {
		y = j
		goto q
	}
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(int32(uint32(k)>>3)&8188)+uint32(_consts[139])))
	if int32(uint32(N)>>(uint(k)%32))&1 != 0 {
		z = k
		goto s
	}
	goto d
	goto d
}
func Fn26494(m *base.Module, l0 int32) {
	a := m.M
	var A, d, b, n, o, B, C, c, D, p, E, F, q, g, f, r int32
	var s, G, H, I, t, u, v, w, h, x, i, j, y, e, z, k int32
	var J int32
	var l int64
	_ = E
	A = m.G0
	d = A - 16
	m.G0 = d
	if l0 != 0 {
		goto g
	}
	b = 25707604
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if n != 0 {
		k = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		k = o
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[149]))
	if B != -1 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, _consts[150]))
	Fn26490(m, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p == 0 {
		goto k
	}
	q = p
l:
	g = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	r = f & 128
	s = f & 15
	if s == g {
		i = g
		j = g
		goto a
	}
	G = 25709512
	H = *(*int32)(unsafe.Add(a, _consts[129]))
	if H != G {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(a, _consts[130]))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != t&1073741823 {
		goto d
	}
	if f&3 != 1 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u - 1
o:
	k = q
b:
	Fn26490(m, k)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	m.G0 = d + 16
	return
g:
	b = l0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 18042
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	Fn26486(m, d+8)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		goto j
	}
c:
	return
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	E = 25707520
	F = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b
	q = b
	goto l
d:
	goto o
a:
	y = c + 4
p:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	if e == e {
		goto q
	}
	z = e
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if e != e {
		goto p
	}
	if s == 0 {
		goto f
	}
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+80)) = 0
f:
	goto d
m:
	Fn27768(m)
	a = m.M
	goto n
e:
	if r != 0 {
		goto s
	}
t:
	v = t << 1 & (f << 29) >> 31 & 2147483647
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	x = 25709512
	if h == 25709584 {
		i = v
		j = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = w
	i = v
	j = x
	goto a
s:
	*(*int32)(unsafe.Add(a, _consts[131])) = c + 16
	goto t
q:
	z = i
	goto r
}
func Fn26574(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, b, j, k, c, l, n, o, p, q, d, e, r, s int32
	var f, t int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g|h != 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if i&1 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn26531(m, l0, n+1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	if o == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = q << 2
	if d != 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s + 1
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto a
	}
	Fn25407(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	return l0
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = k<<2 - 4
	if c != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l - 1
	goto f
g:
	base.MemoryCopy(m, b, b+4, c)
	goto h
b:
	return 0
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	base.MemoryCopy(m, e+4, e, d)
	goto e
}
func Fn26611(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, e, l, n, o, p, j, q, f, r, g, s, t, u int32
	var v, h, w, x, y, z, A, i, B, C, D, E, d int32
	c = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	e = b + 12
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	j = Fn26587(m, l0, l1&-3, b+31, b+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if uint32(j-91) <= 1 {
		goto d
	}
	i = b + 12
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = D
	E = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = E
	d = c
a:
	m.G0 = b + 32
	return d
b:
	return 0
d:
	f = Fn26587(m, l0, l1&-7, b+31, b+24)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if j != 91 {
		goto e
	}
	h = b + 12
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = w
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	if f != 58 {
		d = c
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	d = base.B2i32(A <= 0)
	goto a
e:
	g = b + 12
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = v
	switch f - 78 {
	case 0, 2:
		goto c
	case 1:
		d = c
		goto a
	default:
	}
	if f == 112 {
		goto c
	}
	d = c
	goto a
}
func Fn26740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, a int32
	if l1 < 1620 {
		goto b
	}
	b = 1
	if uint32(l1) <= 1621 {
		a = b
		goto a
	}
	if uint32(l1) < 1624 {
		goto c
	}
	if l1 == 1624 {
		a = b
		goto a
	}
	if uint32(l1) < 1756 {
		goto d
	}
	if l1 == 1756 {
		a = b
		goto a
	}
	if uint32(l1) < 1763 {
		goto e
	}
	if l1 == 1763 {
		a = b
		goto a
	}
	if uint32(l1) < 1767 {
		goto f
	}
	if uint32(l1) < 1769 {
		a = b
		goto a
	}
	if uint32(l1) < 2250 {
		goto g
	}
	if uint32(l1) < 2252 {
		a = b
		goto a
	}
	if l1 == 2252 {
		goto h
	}
	if uint32(l1) < 2256 {
		a = b
		goto a
	}
	if uint32(l1) < 2259 {
		goto i
	}
	if l1 == 2259 {
		a = b
		goto a
	}
	if uint32(l1) < 2291 {
		a = 0
		goto a
	}
	return base.B2i32(l1 == 2291)
b:
	return 0
a:
	return a
c:
	return 0
d:
	return 0
e:
	return 0
f:
	return 0
g:
	return 0
h:
	return 0
i:
	return 0
}
func Fn26985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, i, j, c, d, g, k, e, f, l, n, h, o int32
	b = Fn26982(m, l0, l1, 0, 1, l2, l3, l4)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if c < 0 {
		goto d
	}
	d = c >> 5
e:
	if d < 254 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g&4 != 0 {
		goto a
	}
	if c&17 != 0 {
		e = 0
		goto b
	}
	if c&2 != 0 {
		e = b + 6
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = k
b:
	f = e
f:
	if uint32(f) < uint32(e+d<<1) {
		goto g
	}
	if d == 254 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = g | 4
a:
	return b
c:
	return 0
d:
	d = j
	goto e
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if uint32(l) <= 127 {
		f = f + 2
		goto f
	}
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if c&2 != 0 {
		goto j
	}
	h = n
k:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(h)+506)))
	if o == 46 {
		goto a
	}
	goto i
j:
	h = b + 6
	goto k
}
func Fn27102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, j, e, k, l, n, o, p, q, g, r, s, f, d, t, u int32
	var h, i, v, b int32
	c = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	k = Fn27098(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	n = Fn27085(m, l0, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		b = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if 65536 <= uint32(l2) {
		goto d
	}
	g = 0
	r = Fn27089(m, l0, g, l1, l2, g, l3, l4, l5)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		b = c
		goto b
	}
	f = 0
e:
	d = Fn27096(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	Fn27076(m, f)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if int32(1)<<(uint(h)%32)&280 != 0 {
		goto g
	}
	i = 0
h:
	if i != 0 {
		b = d
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if v != 1 {
		f = d
		goto e
	}
	b = d
b:
	m.G0 = e + 16
	return b
a:
	return 0
c:
	Fn27161(m, l0, 8598737, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65535
	Fn27161(m, l0, 8957960, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = c
	goto b
f:
	b = f
	goto b
g:
	i = base.B2i32(uint32(h) <= 8)
	goto h
}
func Fn27177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, i, c, j, d, b, k, h, l, n, o, e, f int32
	g = 0
	i = m.G0
	c = i - 272
	m.G0 = c
	*(*int32)(unsafe.Add(a, _consts[35])) = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	d = Fn12015(m, j, l1, l2, g)
	a = m.M
	if g <= d {
		e = d
		f = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[35]))
	switch b {
	case 0:
		goto d
	case 1, 2, 3, 4, 5, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26:
		goto c
	case 6, 27:
		e = d
		f = b
		goto a
	case 15:
		goto e
	default:
	}
	if b != 64 {
		goto c
	}
e:
	Fn27161(m, l0, 9215811, 0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	e = d
	f = b
a:
	*(*int32)(unsafe.Add(a, _consts[35])) = f
	m.G0 = c + 272
	return e
c:
	l = Fn27317(m, b, c+16, 256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	Fn27161(m, l0, 8571750, c)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	e = d
	f = b
	goto a
d:
	h = 0
	e = h
	f = h
	goto a
b:
	return 0
}
func Fn27191(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, e, B, k, b, C, l, D, n, f, g, h, o, p, q, r int32
	var s, t, c, E, u, i, v, w, x, y, z, A, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(e+16) < uint32(j) {
		goto b
	}
	f = 32
c:
	g = 0
	if l0 == g {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		d = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(o^2147483647) <= uint32(f) {
		goto d
	}
	r = 1
	s = f + o + r
	if uint32(s) <= uint32(h) {
		d = r
		goto a
	}
	t = h
e:
	c = t << 1
	if uint32(c) < uint32(s) {
		t = c
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 2147483647
	if uint32(u) <= uint32(c) {
		goto f
	}
	i = c
g:
	v = Fn27980(m, E, i)
	a = m.M
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 24330144 {
		goto i
	}
j:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	y = x
k:
	z = y
	A = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z
	d = A
a:
	return base.B2i32(d == 0)
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = j - e
	b = Fn27308(m, B+e, k, l1, l2)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto m
	}
	if b < 0 {
		goto n
	}
	if uint32(b) < uint32(k) {
		goto o
	}
	if b == 2147483647 {
		goto p
	}
	f = b + 1
	goto c
m:
	return 0
n:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 24330144 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	return 1
q:
	Fn27978(m, l)
	a = m.M
	goto r
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + b
	return 1
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 24330144 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	return 1
s:
	Fn27978(m, n)
	a = m.M
	goto t
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 24330144 {
		goto u
	}
v:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24330144
	y = q
	goto k
u:
	Fn27978(m, p)
	a = m.M
	goto v
f:
	i = u
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	z = i
	A = 1
	goto l
i:
	Fn27978(m, w)
	a = m.M
	goto j
}
func Fn27264(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, f, g, j, k, l, n, e, h, i, b int32
	if l1 <= 0 {
		b = l0
		goto a
	}
	d = l1
	a = l0
c:
	f = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	g = base.I32_extend8_s(f)
	if 0 <= g {
		goto d
	}
	switch f - 142 {
	case 0:
		goto e
	case 1:
		b = a
		goto a
	default:
	}
	if d == 1 {
		b = a
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(c, uint32(a)+1)))
	if 93 < uint32((n+95)&255) {
		b = a
		goto a
	}
	e = 2
b:
	h = e + a
	i = d - e
	if 0 < i {
		d = i
		a = h
		goto c
	}
	b = h
a:
	return b - l0
d:
	if g == 0 {
		b = a
		goto a
	}
	e = 1
	goto b
e:
	if uint32(d) < 4 {
		b = a
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(a)+1)))
	if uint32((j+88)&255) < 249 {
		b = a
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint32(a)+2)))
	if 93 < uint32((k+95)&255) {
		b = a
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(c, uint32(a)+3)))
	if 94 <= uint32((l+95)&255) {
		b = a
		goto a
	}
	e = 4
	goto b
}
func Fn27373(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var r, L, s, j, d, N, t, k, e, u, v, O, f, w, x, y int32
	var z, b, l, A, g, c, P, h, Q, R, B, C, S, T, U, D int32
	var E, V, W, X, F, G, Y, Z, aa, n, o, i, p, H, ab, ac int32
	var ad, q, I, ae, J, K int32
	r = l0 + 236
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != 0 {
		goto b
	}
c:
	j = base.I32_wrap_i64(l2)
	if j != 0 {
		goto d
	}
e:
	return
b:
	Fn27368(m, l0)
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, uint32(l0+224))) = s
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	goto c
d:
	d = l0 + 224
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	t = l0 + 228
	k = N
	e = 0
f:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u == k {
		goto g
	}
	f = k
	w = u
h:
	x = l1 + e
	y = w - f
	z = j - e
	if uint32(y) < uint32(z) {
		goto i
	}
	b = z
j:
	l = 0
	if b == l {
		goto a
	}
	A = b & 3
	if 4 <= uint32(b) {
		goto k
	}
	o = l
l:
	i = l0 + (f + o)
	p = x + o
	H = A
m:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ad)
	q = 1
	I = H - q
	if I != 0 {
		i = i + q
		p = p + q
		H = I
		goto m
	}
a:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	J = ae + b
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	K = b + e
	if uint32(K) < uint32(j) {
		k = J
		e = K
		goto f
	}
	goto e
g:
	Fn27368(m, l0)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	f = v
	w = O
	goto h
i:
	b = y
	goto j
k:
	g = l
n:
	c = g + (l0 + f)
	P = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	h = x + g
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	R = P ^ Q
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(R)
	B = 1
	C = c + B
	S = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	U = S ^ T
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(U)
	D = 2
	E = c + D
	V = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	X = V ^ W
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(X)
	F = 3
	G = c + F
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(h+F))))
	aa = Y ^ Z
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aa)
	n = g + 4
	if b&-4 != n {
		g = n
		goto n
	}
	if A == 0 {
		goto a
	}
	o = n
	goto l
}
func Fn27375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, Y, b, Z, q, h, w, x, aa, y, i, z, A, B, c, r int32
	var C, j, f, ab, k, ac, ad, D, E, ae, af, ag, F, G, ah, ai int32
	var aj, H, I, ak, al, am, s, t, l, u, J, an, ao, ap, v, K int32
	var aq, L, N, ar, d, as, O, P, Q, R, S, at, n, T, au, av int32
	var U, aw, ax, V, W, ay, az, aA, g, e, aB, o, aC, aD, aE, X int32
	p = 0
	Y = m.G0
	b = Y - 256
	m.G0 = b
	base.MemoryFill(m, b, p, int32(200))
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 32
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 584115552256
	q = p
	h = p
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if w == q {
		goto c
	}
	y = w
	i = q
d:
	z = l1 + h
	A = y - i
	B = 1184 - h
	if uint32(A) < uint32(B) {
		goto e
	}
	c = B
f:
	r = 0
	if c == r {
		goto a
	}
	C = c & 3
	if 4 <= uint32(c) {
		goto g
	}
	t = r
h:
	l = b + (i + t)
	u = z + t
	J = C
i:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ap = an ^ ao
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ap)
	v = 1
	K = J - v
	if K != 0 {
		l = l + v
		u = u + v
		J = K
		goto i
	}
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+224))
	L = aq + c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = L
	N = c + h
	if uint32(N) < 1184 {
		q = L
		h = N
		goto b
	}
	ar = m.G0
	d = ar - 16
	m.G0 = d
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b+236))))
	if as != 0 {
		goto j
	}
	O = b + 224
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = b + 228
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if P == R {
		goto k
	}
	n = P
	T = R
l:
	if T-1 == n {
		goto m
	}
	av = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(av)
	U = 1
	Fn27369(m, b, d+15, n, U)
	a = m.M
	aw = 128
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(b+228)))
	V = ax - U
n:
	Fn27369(m, b, d+15, V, 1)
	a = m.M
	Fn27368(m, b)
	a = m.M
o:
	W = 0
	ay = *(*int32)(unsafe.Add(a, uint32(b+232)))
	Fn27370(m, b, l0, W, ay)
	a = m.M
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(b+236))) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = W
	m.G0 = d + 16
	aA = m.G0
	g = aA - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	e = 0
p:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(aB+e))) = uint8(o)
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aC+e+1))) = uint8(o)
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+e+2))) = uint8(o)
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+e+3))) = uint8(o)
	X = e + 4
	if 256 != X {
		e = X
		goto p
	}
	m.G0 = b + 256
	return
c:
	Fn27368(m, b)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = x
	aa = *(*int32)(unsafe.Add(a, uint32(b)+228))
	y = aa
	i = x
	goto d
e:
	c = A
	goto f
g:
	j = r
q:
	f = j + (b + i)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = z + j
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ad = ab ^ ac
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ad)
	D = 1
	E = f + D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(k+D))))
	ag = ae ^ af
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ag)
	F = 2
	G = f + F
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k+F))))
	aj = ah ^ ai
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(aj)
	H = 3
	I = f + H
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k+H))))
	am = ak ^ al
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(am)
	s = j + 4
	if c&-4 != s {
		j = s
		goto q
	}
	if C == 0 {
		goto a
	}
	t = s
	goto h
j:
	Fn27368(m, b)
	a = m.M
	goto o
k:
	Fn27368(m, b)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(O))) = S
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	n = S
	T = at
	goto l
m:
	au = 134
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(au)
	V = n
	goto n
}
func Fn27407(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = base.I32_wrap_i64(l1)
	if b != 0 {
		base.MemoryFill(m, l0, int32(0), b)
	} else {
	}
	if 4294967296 <= uint64(l1) {
		*(*int32)(unsafe.Add(a, _consts[35])) = 22
		return -1
	}
	if uint64(l1) <= 15 {
		*(*int32)(unsafe.Add(a, _consts[35])) = 28
		return -1
	}
	if base.B2i32(uint32(l6) < 2147483649)&base.B2i32(uint64(l3|l5) <= 4294967295) == 0 {
		*(*int32)(unsafe.Add(a, _consts[35])) = 22
		return -1
	}
	if base.B2i32(8191 < uint32(l6))&base.B2i32(l5 != 0) == 0 {
		*(*int32)(unsafe.Add(a, _consts[35])) = 28
		return -1
	}
	if l0 == l2 {
		*(*int32)(unsafe.Add(a, _consts[35])) = 28
		return -1
	}
	c = 0
	e = Fn27405(m, base.I32_wrap_i64(l5), int32(uint32(l6)>>10), 1, l2, base.I32_wrap_i64(l3), l4, 16, l0, b, c, c, 2)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		return 0
	}
	if e != 0 {
		d = -1
	} else {
		d = c
	}
	return d
}
func Fn27410(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var s, t, j, b, k, d, u, l, v, w, f, g, x, y, I, n int32
	var J, z, A, B, o, c, p, e, C, q, D, E, h, i, F, G int32
	var K, r, L, H int32
	s = 9272265
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 0 {
		goto f
	}
	j = l0 + 1
	b = s
	k = 9
	d = t
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d != u {
		f = b
		g = d
		goto a
	}
	if u == 0 {
		f = b
		g = d
		goto a
	}
	if k == 0 {
		f = b
		g = d
		goto a
	}
	l = 1
	v = b + l
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w != 0 {
		j = j + l
		b = v
		k = k - l
		d = w
		goto g
	}
	f = v
	g = 0
a:
	x = f
	y = g
h:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if y-I == 0 {
		goto i
	}
	A = 9272237
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B == 0 {
		goto j
	}
	o = l0 + 1
	c = A
	p = 8
	e = B
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if e != C {
		h = c
		i = e
		goto b
	}
	if C == 0 {
		h = c
		i = e
		goto b
	}
	if p == 0 {
		h = c
		i = e
		goto b
	}
	q = 1
	D = c + q
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if E != 0 {
		o = o + q
		c = D
		p = p - q
		e = E
		goto k
	}
	h = D
	i = 0
b:
	F = h
	G = i
l:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if G-K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
	return -1
f:
	x = s
	y = 0
	goto h
i:
	if 4294967296 <= uint64(l2) {
		goto n
	}
	n = Fn27406(m, l0, l1, base.I32_wrap_i64(l2), 2)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	if n == 0 {
		z = n
		goto o
	}
	if n != -35 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
d:
	z = -1
o:
	return z
n:
	*(*int32)(unsafe.Add(a, _consts[35])) = 22
	goto d
c:
	return 0
j:
	F = A
	G = 0
	goto l
m:
	if 4294967296 <= uint64(l2) {
		goto p
	}
	r = Fn27406(m, l0, l1, base.I32_wrap_i64(l2), 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto c
	}
	if r == 0 {
		H = r
		goto q
	}
	if r != -35 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = 28
e:
	H = -1
q:
	return H
p:
	*(*int32)(unsafe.Add(a, _consts[35])) = 22
	goto e
}
func Fn27456(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	a := m.M
	var c, e, bD, bE, bF, P, bG, f, Q, R, bH, bI, S, T, U, V int32
	var W, X, Y, Z, aa, ab, ac, ad, u, v, p, q, ae, r, bJ, af int32
	var d, b, w, x, y, z, A, ag, ah, ai, aj, ak, al, am, an, ao int32
	var ap, aq, ar, as, at, g, au, av, h, aw, ax, i, ay, az, j, aA int32
	var aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, B, C, D, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, E, F, G, a5, a6, a7, a8, a9, ba, bb, H, I, J, bc, bd int32
	var be, bf, bg, bh, K, L, N, bi, bj, bk, bK, bl, bL, bm, bM, bn int32
	var bN, bo, bO, bp, bP, bq, bQ, br, bR, bs, bS, bt, bT, bu, bU, bv int32
	var bV, bw, bW, bx, bX, by, bY, bZ, O, bz, s, b0, bA, bB, b1, o int32
	var n, b2, t, b3, b4, b5, bC int32
	var b6, b7, b8, b9, l, k int64
	c = m.G0
	e = c + -64
	m.G0 = e
	if l1 != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 7719281312240119090
		*(*int64)(unsafe.Add(a, uint32(e))) = 3684054920433006693
		*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
		bD = *(*int32)(unsafe.Add(a, uint32(l3)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = bD
		b6 = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(e)+52)) = b6
		b7 = *(*int64)(unsafe.Add(a, uint32(l3+4)))
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = b7
		b8 = *(*int64)(unsafe.Add(a, uint32(l3+12)))
		*(*int64)(unsafe.Add(a, uint32(e)+28)) = b8
		b9 = *(*int64)(unsafe.Add(a, uint32(l3+20)))
		*(*int64)(unsafe.Add(a, uint32(e)+36)) = b9
		bE = *(*int32)(unsafe.Add(a, uint32(l3+28)))
		*(*int32)(unsafe.Add(a, uint32(e)+44)) = bE
		bF = *(*int32)(unsafe.Add(a, uint32(l2+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+60)) = bF
		P = base.I32_wrap_i64(l1)
		if P != 0 {
			base.MemoryFill(m, l0, int32(0), P)
		} else {
		}
		bG = m.G0
		f = bG + -64
		Q = *(*int32)(unsafe.Add(a, uint32(c+-4)))
		R = *(*int32)(unsafe.Add(a, uint32(c+-8)))
		bH = *(*int32)(unsafe.Add(a, uint32(c+-12)))
		bI = *(*int32)(unsafe.Add(a, uint32(c+-16)))
		S = *(*int32)(unsafe.Add(a, uint32(c+-20)))
		T = *(*int32)(unsafe.Add(a, uint32(c+-24)))
		U = *(*int32)(unsafe.Add(a, uint32(c+-28)))
		V = *(*int32)(unsafe.Add(a, uint32(c+-32)))
		W = *(*int32)(unsafe.Add(a, uint32(c+-36)))
		X = *(*int32)(unsafe.Add(a, uint32(c+-40)))
		Y = *(*int32)(unsafe.Add(a, uint32(c+-44)))
		Z = *(*int32)(unsafe.Add(a, uint32(c+-48)))
		aa = *(*int32)(unsafe.Add(a, uint32(c+-52)))
		ab = *(*int32)(unsafe.Add(a, uint32(c+-56)))
		ac = *(*int32)(unsafe.Add(a, uint32(c+-60)))
		ad = *(*int32)(unsafe.Add(a, uint32(e)))
		u = l0
		v = l0
		l = l1
		p = bH
		q = bI
		ae = 0
		for {
			if 63 < uint64(l) {
				d = u
				b = v
				w = ae
			} else {
				k = 0
				*(*int64)(unsafe.Add(a, uint32(f)+56)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+48)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+40)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+32)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+24)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+16)) = k
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
				*(*int64)(unsafe.Add(a, uint32(f))) = k
				r = 0
				for {
					bJ = int32(*(*uint8)(unsafe.Add(a, uint32(u+r))))
					*(*uint8)(unsafe.Add(a, uint32(r+f))) = uint8(bJ)
					af = r + 1
					if uint64(base.I64_extend_i32_u(af)) < uint64(l) {
						r = af
						continue
					}
					break
					break
				}
				d = f
				b = f
				w = v
			}
			x = Y
			y = Z
			z = X
			A = W
			ag = ad
			ah = ac
			ai = ab
			aj = V
			ak = T
			al = Q
			am = p
			an = q
			ao = S
			ap = aa
			aq = U
			ar = R
			as = -20
			for {
				at = y + ag
				g = 16
				au = base.I32_rotl(at^an, g)
				av = au + aj
				h = 12
				aw = base.I32_rotl(av^y, h)
				ax = aw + at
				i = 8
				ay = base.I32_rotl(ax^au, i)
				az = ay + av
				j = 7
				aA = base.I32_rotl(az^aw, j)
				aB = A + ap
				aC = base.I32_rotl(aB^al, g)
				aD = aC + ao
				aE = base.I32_rotl(aD^A, h)
				aF = aE + aB
				aG = aA + aF
				aH = z + ai
				aI = base.I32_rotl(aH^ar, g)
				aJ = aI + ak
				aK = base.I32_rotl(aJ^z, h)
				aL = aK + aH
				aM = base.I32_rotl(aL^aI, i)
				aN = base.I32_rotl(aG^aM, g)
				aO = x + ah
				aP = base.I32_rotl(aO^am, g)
				aQ = aP + aq
				aR = base.I32_rotl(aQ^x, h)
				aS = aR + aO
				aT = base.I32_rotl(aS^aP, i)
				aU = aT + aQ
				aV = aN + aU
				aW = base.I32_rotl(aV^aA, h)
				B = aW + aG
				C = base.I32_rotl(B^aN, i)
				D = C + aV
				aX = base.I32_rotl(D^aW, j)
				aY = base.I32_rotl(aC^aF, i)
				aZ = aY + aD
				a0 = base.I32_rotl(aZ^aE, j)
				a1 = a0 + aL
				a2 = base.I32_rotl(a1^aT, g)
				a3 = a2 + az
				a4 = base.I32_rotl(a3^a0, h)
				E = a4 + a1
				F = base.I32_rotl(E^a2, i)
				G = F + a3
				a5 = base.I32_rotl(G^a4, j)
				a6 = aJ + aM
				a7 = base.I32_rotl(a6^aK, j)
				a8 = a7 + aS
				a9 = base.I32_rotl(a8^ay, g)
				ba = a9 + aZ
				bb = base.I32_rotl(ba^a7, h)
				H = bb + a8
				I = base.I32_rotl(H^a9, i)
				J = I + ba
				bc = base.I32_rotl(J^bb, j)
				bd = base.I32_rotl(aR^aU, j)
				be = bd + ax
				bf = base.I32_rotl(be^aY, g)
				bg = bf + a6
				bh = base.I32_rotl(bg^bd, h)
				K = bh + be
				L = base.I32_rotl(K^bf, i)
				N = L + bg
				bi = base.I32_rotl(N^bh, j)
				bj = as + 2
				if bj != 0 {
					x = bi
					y = aX
					z = bc
					A = a5
					ag = K
					ah = H
					ai = E
					aj = G
					ak = N
					al = L
					am = F
					an = I
					ao = J
					ap = B
					aq = D
					ar = C
					as = bj
					continue
				}
				break
				break
			}
			bk = 4
			bK = *(*int32)(unsafe.Add(a, uint32(d+bk)))
			bl = 8
			bL = *(*int32)(unsafe.Add(a, uint32(d+bl)))
			bm = 12
			bM = *(*int32)(unsafe.Add(a, uint32(d+bm)))
			bn = 16
			bN = *(*int32)(unsafe.Add(a, uint32(d+bn)))
			bo = 20
			bO = *(*int32)(unsafe.Add(a, uint32(d+bo)))
			bp = 24
			bP = *(*int32)(unsafe.Add(a, uint32(d+bp)))
			bq = 28
			bQ = *(*int32)(unsafe.Add(a, uint32(d+bq)))
			br = 32
			bR = *(*int32)(unsafe.Add(a, uint32(d+br)))
			bs = 36
			bS = *(*int32)(unsafe.Add(a, uint32(d+bs)))
			bt = 40
			bT = *(*int32)(unsafe.Add(a, uint32(d+bt)))
			bu = 44
			bU = *(*int32)(unsafe.Add(a, uint32(d+bu)))
			bv = 48
			bV = *(*int32)(unsafe.Add(a, uint32(d+bv)))
			bw = 52
			bW = *(*int32)(unsafe.Add(a, uint32(d+bw)))
			bx = 56
			bX = *(*int32)(unsafe.Add(a, uint32(d+bx)))
			by = 60
			bY = *(*int32)(unsafe.Add(a, uint32(d+by)))
			bZ = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(b))) = bZ ^ (K + ad)
			*(*int32)(unsafe.Add(a, uint32(b+by))) = bY ^ (L + Q)
			*(*int32)(unsafe.Add(a, uint32(b+bx))) = bX ^ (C + R)
			*(*int32)(unsafe.Add(a, uint32(b+bw))) = bW ^ (F + p)
			*(*int32)(unsafe.Add(a, uint32(b+bv))) = bV ^ (I + q)
			*(*int32)(unsafe.Add(a, uint32(b+bu))) = bU ^ (J + S)
			*(*int32)(unsafe.Add(a, uint32(b+bt))) = bT ^ (N + T)
			*(*int32)(unsafe.Add(a, uint32(b+bs))) = bS ^ (D + U)
			*(*int32)(unsafe.Add(a, uint32(b+br))) = bR ^ (G + V)
			*(*int32)(unsafe.Add(a, uint32(b+bq))) = bQ ^ (a5 + W)
			*(*int32)(unsafe.Add(a, uint32(b+bp))) = bP ^ (bc + X)
			*(*int32)(unsafe.Add(a, uint32(b+bo))) = bO ^ (bi + Y)
			*(*int32)(unsafe.Add(a, uint32(b+bn))) = bN ^ (aX + Z)
			*(*int32)(unsafe.Add(a, uint32(b+bm))) = bM ^ (B + aa)
			*(*int32)(unsafe.Add(a, uint32(b+bl))) = bL ^ (E + ab)
			*(*int32)(unsafe.Add(a, uint32(b+bk))) = bK ^ (H + ac)
			O = q + 1
			bz = p + base.B2i32(O == 0)
			if uint64(l) <= 64 {
				break
			}
			bB = -64
			u = d - bB
			v = b - bB
			l = l + -64
			p = bz
			q = O
			ae = w
			continue
			break
		}
		if uint64(l) <= 63 {
			s = 0
			for {
				b0 = int32(*(*uint8)(unsafe.Add(a, uint32(s+b))))
				*(*uint8)(unsafe.Add(a, uint32(s+w))) = uint8(b0)
				bA = s + 1
				if uint32(bA) < uint32(base.I32_wrap_i64(l)) {
					s = bA
					continue
				}
				break
				break
			}
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(c+-12))) = bz
		*(*int32)(unsafe.Add(a, uint32(c+-16))) = O
		b1 = m.G0
		o = b1 - 16
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
		n = 0
		for {
			b2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			t = 0
			*(*uint8)(unsafe.Add(a, uint32(b2+n))) = uint8(t)
			b3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b3+n+1))) = uint8(t)
			b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b4+n+2))) = uint8(t)
			b5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
			*(*uint8)(unsafe.Add(a, uint32(b5+n+3))) = uint8(t)
			bC = n + 4
			if 64 != bC {
				n = bC
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = e - -64
	return 0
}
func Fn27666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int64
	var h, i, j, k int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	if b&2 != 0 {
		c = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	} else {
	}
	if b&4 != 0 {
		d = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d
	} else {
	}
	if b&8 != 0 {
		e = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	} else {
	}
	if b&16 != 0 {
		f = *(*int64)(unsafe.Add(a, uint32(l1)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
	} else {
	}
	if b&32 != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	} else {
	}
	if b&64 != 0 {
		i = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+52)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+52)) = uint16(i)
	} else {
	}
	if b&128 != 0 {
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+54)))
		*(*uint16)(unsafe.Add(a, uint32(l0)+54)) = uint16(j)
	} else {
	}
	if b&256 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = k
	} else {
	}
	g = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g | b
	return 0
}
func Fn27924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c != 0 {
		if c != 0 {
			base.MemoryCopy(m, h, i, c)
		} else {
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = l
		g = k
	} else {
		f = e
		g = h
	}
	if uint32(f) < uint32(l2) {
		d = f
	} else {
		d = l2
	}
	if d != 0 {
		if d != 0 {
			base.MemoryCopy(m, g, l1, d)
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	} else {
		o = g
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
