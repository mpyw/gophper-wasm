//go:build !arm64 && !amd64

package p179

import (
	base "github.com/mpyw/gophper-wasm/php/base"
	_ "github.com/mpyw/gophper-wasm/php/p178"
	"math"
	"unsafe"
)

func Fn99(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, T, U, d, V, i, W, q, j, o, X, r, Y, Z, s, k int32
	var t, aa, f, g, u, ab, p, v, w, ac, x, ad, y, z, A, l int32
	var B, n, C, D, E, F, G, H, b, c, I, J, K, L, N, O int32
	var P, Q, ae, af, ag, h, ah, ai, aj, R, ak, al int32
	var S, am, an, ao, ap, aq, ar, as, at, au, av int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+24))
	U = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d = Fn9490(m, (T-int32(uint32(U^-1)>>30)&1)<<4 - -64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(d))) = S
	i = d + 16
	Fn11602(m, i, e)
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
	Fn11608(m, i, l0)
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
	ak = Fn330(m, R)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	goto l
}
func Fn173(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, e, c, p, q, r, s, t int32
	var f, u, v, g int32
	h = m.G0
	b = h - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 20
	if j == 8 {
		goto c
	}
	d = 0
d:
	l = Fn9566(m, i, d, 8556841, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	c = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if c == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+24))
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(c)+212))
	f = Fn125(m, r, s, c, base.B2i32(t != 0))
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if v&64 != 0 {
		goto f
	}
	g = 262
g:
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
	p = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Fn151(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	g = 6
	goto g
}
func Fn177(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, b, f, q, g, r, c, s, t, h, i, u, j, k, l int32
	var n, v, d, w, x, o, y, z, A, B int32
	e = 0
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
	if s == 6 {
		goto e
	}
	h = 1
	i = Fn9547(m, c, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if i != 0 {
		d = i
		goto c
	}
	j = 9
	k = c
	l = h
	n = 4
f:
	Fn9530(m, j, l, 0, n, k)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = Fn88(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	z = Fn175(m, b, d+16, w, 1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 776
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	goto b
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = f
		k = e
		l = e
		n = 0
		goto f
	}
a:
	return
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	d = t
	goto c
g:
	Fn11805(m, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn266(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9553(m, d, b+12, 1)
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
	Fn9538(m, h, 9212670, 0)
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
	Fn9530(m, k, l, n, n, j)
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
	Fn265(m, l1, p, c-p*o)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	f = 1
	Fn9529(m, f, f)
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
func Fn267(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9553(m, d, b+12, 1)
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
	Fn9538(m, h, 9212670, 0)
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
	Fn9530(m, k, l, n, n, j)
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
	Fn265(m, l1, p, (c-p*o)*1000)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	f = 1
	Fn9529(m, f, f)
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
func Fn268(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn9553(m, d, b+12, 1)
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
	Fn9538(m, h, 9212670, 0)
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
	Fn9530(m, k, l, n, n, j)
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
	Fn265(m, l1, p, (c-p*o)*1000000)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	f = 1
	Fn9529(m, f, f)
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
func Fn307(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, y, p, q, c, z, e, d, f, g, h, i, j, r int32
	var A, s, B, t, k, u, l, v, w, x, C int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 0
c:
	o = b + n
	y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	switch y {
	case 0, 9, 32, 40, 41, 44, 45, 46, 47, 58, 59:
		goto d
	default:
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + p
	b = b + p
	goto c
d:
	q = 1
	c = Fn9498(m, q, b+q)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto e
	}
	if b != 0 {
		goto f
	}
g:
	e = 9386384
	d = 8532117
h:
	f = Fn28022(m, c)
	a = m.M
	g = Fn28022(m, d)
	a = m.M
	if c == d {
		goto i
	}
	if uint32(f) < uint32(g) {
		goto j
	}
	h = g
k:
	if h == 0 {
		goto a
	}
	i = c
	j = d
	r = h
l:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[2]))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[2]))))
	if s == t {
		goto m
	}
	l = s - t
b:
	if l == 0 {
		x = e
		goto n
	}
	v = e + 12
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w != 0 {
		e = v
		d = w
		goto h
	}
	x = 0
n:
	Fn9443(m, c)
	a = m.M
	C = m.ExcPending
	if C == 0 {
		return x
	}
e:
	return 0
f:
	base.MemoryCopy(m, c, n, b)
	goto g
i:
	l = 0
	goto b
a:
	l = f - g
	goto b
j:
	h = f
	goto k
m:
	k = 1
	u = r - k
	if u != 0 {
		i = i + k
		j = j + k
		r = u
		goto l
	}
	goto a
	goto a
}
func Fn728(m *base.Module, l0 int32, l1 int32) {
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
	Fn11878(m, f, 8916504, f)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	Fn9528(m)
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
	u = Fn19974(m, g)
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
	Fn11878(m, h, 8916344, h)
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
	y = Fn20170(m, j)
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
	B = Fn19995(m, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	Fn697(m, w, y, 8570284, b)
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
func Fn770(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, f, c, g, h, b, i, j, k, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	switch f - 15 {
	case 0:
		goto c
	default:
	case 16:
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	return
b:
	Fn9528(m)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
c:
	b = Fn9464(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 30064771072
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(b)+19)) = l
	return
d:
	c = Fn9464(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1885960807
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	return
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, e, f, c, g, h, r, d, i, j, k, l, s int32
	var t, u, n, v int32
	o = m.G0
	b = o - 32
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+85)))
	if p&1 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	f = b + 28
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == e {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if base.B2i32(g != 31153)&base.B2i32(g != 7247) != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if f != 0 {
		goto c
	}
d:
	if h != -4 {
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if r != -1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	i = *(*int32)(unsafe.Add(a, _consts[7]))
	if i == 0 {
		goto e
	}
	k = i
f:
	if uint32(d) <= 76 {
		goto g
	}
	l = 0
h:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[8]))))
	t = *(*int32)(unsafe.Add(a, uint32(k)+20))
	u = Fn27883(m, s+24459168, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	n = 0
	Fn9221(m, l0, n, 8, n, 3, 8568915, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto i
	}
a:
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	goto d
e:
	j = 25711880
	*(*int32)(unsafe.Add(a, _consts[7])) = j
	k = j
	goto f
g:
	l = d
	goto h
i:
	return
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, f, h, l, d, n, e, o, p, b, c, q, i, r, s int32
	var t, g, u int32
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < 0 {
		goto d
	}
	f = 0
	if l0 == f {
		d = f
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		d = f
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	d = l
b:
	if d == 0 {
		goto e
	}
	e = Fn12552(m, d, l2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if e == 0 {
		goto f
	}
	b = Fn28022(m, e)
	a = m.M
	c = Fn9490(m, b&-8+24)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	i = c + 16
	if b != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b+i))) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[s].(func(*base.Module, int32))(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = 0
c:
	u = m.G0
	m.G0 = u + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1206(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		g = -1
		goto c
	}
a:
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 6
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	g = 0
	goto c
g:
	base.MemoryCopy(m, i, e, b)
	goto h
}
func Fn1255(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, d, x, y, i, c, z, A, B, C, j, f, k, D, b, E int32
	var l, n, F, o, g, G, p, q, H, r, I, e, s, t, u, J int32
	var K, h, L, v, N int32
	w = m.G0
	d = w - 16
	m.G0 = d
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = i - 16
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z == 0 {
		goto h
	}
	j = 7
	f = 0
	if c == f {
		b = f
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		b = f
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	b = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l = E - 5
	if uint32(l) <= 13 {
		goto i
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	o = base.B2i32(F == 0)
k:
	if o != 0 {
		e = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if g == 0 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = G - 5
	if uint32(p) <= 13 {
		goto m
	}
n:
	H = *(*int32)(unsafe.Add(a, uint32(g)+32))
	r = base.B2i32(H == 0)
o:
	if r != 0 {
		e = j
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I != 0 {
		goto p
	}
	e = 8
a:
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 0 {
		goto q
	}
e:
	u = 9909848
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u)+9)))
	Fn1206(m, e, J)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
c:
	m.G0 = d + 16
	return
g:
	Fn9528(m)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto c
	}
b:
	return
h:
	A = *(*int32)(unsafe.Add(a, uint32(i)+16))
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	Fn11878(m, 0, 9036108, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto c
p:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if h == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	v = L + 1
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = v
f:
	Fn12516(m, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	goto c
i:
	n = 1
	if int32(base.Ui32(int32(16035))>>(uint(l)%32))&n != 0 {
		o = n
		goto k
	}
	goto j
l:
	e = 8
	goto a
m:
	q = 1
	if int32(base.Ui32(int32(16035))>>(uint(p)%32))&q != 0 {
		r = q
		goto o
	}
	goto n
q:
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t != 0 {
		u = t
		goto r
	}
	goto e
	goto e
}
func Fn1320(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ac = Fn12692(m, ab, s)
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
	J = 8709582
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
	x = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ah = Fn12692(m, ag, x)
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
	R = 8411944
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
	U = 8481218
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
	Fn1544(m, c, l1, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto h
	}
	return 0
k:
	Fn1206(m, 11, 1)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		return -1
	}
h:
	return 0
a:
	Fn1544(m, k, l1, l0)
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
	Fn1544(m, c, l1, l0)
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
func Fn1344(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, p, b, f, q, g, r, c, s, h, i, t, u, j, k, l int32
	var n, v, w, d, x, y, o, z, A, B int32
	e = 0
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
	t = Fn9553(m, c, b+12, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto f
	}
	j = c
	k = 9
	l = i
g:
	n = 0
	Fn9530(m, k, l, n, n, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = b + 16
	return
c:
	if d < 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(y-16)))
	z = *(*int32)(unsafe.Add(a, uint32(o)+36))
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, o, d, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto b
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = w
	goto c
d:
	g = 1
	Fn9529(m, g, g)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		j = e
		k = f
		l = e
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 2147483647
	Fn9538(m, 1, 8959838, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1385(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1206(m, 11, 1)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return -1
	}
e:
	return 0
d:
	c = Fn28022(m, f)
	a = m.M
	d = Fn9490(m, c&-8+24)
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
func Fn1393(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1457(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1458(m, c+4, l0, b, l1)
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
	g = Fn1548(m, b, f, u, v, w, c+12, x)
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
	Fn1511(m, g, l2, z)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn1459(m, l0, g, l1, l2)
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
func Fn1517(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, b, d, c, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D int32
	_, _, _ = k, z, B
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto d
	}
	Fn11604(m, l0)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	b = l0 - 16
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch h - 9 {
	case 0, 4:
		goto e
	default:
	case 3:
		goto f
	}
	Fn402(m, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
c:
	D = m.G0
	m.G0 = D + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	z = Fn398(m, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = Fn400(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
f:
	i = Fn398(m, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn400(m, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if i != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[o].(func(*base.Module, int32))(m, n)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+52))
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+56))
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[w].(func(*base.Module, int32))(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, x, j, y, k, b, z, c, e, l, A, B, C, n, D, o int32
	var E, p, q, f, F, G, r, g, d, s, H, I, J, K, L, t int32
	var h, u, i, v, N, O int32
	w = m.G0
	m.G0 = w - 32
	x = m.G0
	if x < 0 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if y == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto a
	}
	b = k
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 1 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c != 0 {
		goto i
	}
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 0 {
		b = t
		goto d
	}
e:
	h = b
k:
	u = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if u != 0 {
		b = u
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == l1 {
		goto a
	}
	if i != 0 {
		h = i
		goto k
	}
	v = 0
	Fn11878(m, v, 9225340, v)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
a:
	O = m.G0
	m.G0 = O + 32
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = base.I32_rotl(b, int32(29))
	l = 0
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if A&4 != 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(o+(E|e)<<2)))
	if p == -1 {
		g = l
		goto c
	}
	q = p
m:
	f = q + o
	F = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if F != e {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if G != 0 {
		goto f
	}
	d = f
g:
	if d != 0 {
		goto n
	}
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L != 1 {
		goto e
	}
	goto j
c:
	d = g
	goto g
l:
	B = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(e) < uint32(B) {
		goto p
	}
q:
	d = 0
	goto g
p:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n = C + e<<4
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if D != 0 {
		g = n
		goto c
	}
	goto q
r:
	g = l
	goto c
f:
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if r != -1 {
		q = r
		goto m
	}
	goto r
n:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	Fn11315(m, H, d)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	Fn1575(m, l0, s)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	Fn12477(m, s)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto o
	}
b:
	return
}
func Fn1624(m *base.Module, l0 int32) {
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
	Fn11320(m, o)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn9443(m, z)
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
	Fn11320(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn9443(m, b)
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
	Fn9443(m, t)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto j
	}
a:
	return
}
func Fn1721(m *base.Module, l0 int32) {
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
	Fn9443(m, l0)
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
	Fn9443(m, d)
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
	if e == 9937512 {
		goto b
	}
	if e == 0 {
		goto n
	}
	k = e
o:
	Fn9443(m, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	Fn9443(m, b)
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
	Fn9443(m, i)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto q
	}
a:
	return
i:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 9937512 {
		goto c
	}
	if f == 0 {
		goto r
	}
	o = f
s:
	Fn9443(m, o)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	Fn9443(m, c)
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
	Fn9443(m, l)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn11805(m, l0)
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
	Fn1822(m, l0, l1)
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
	i = Fn1823(m, l0, b)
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
func Fn1929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, D, l, E, F, G int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, D, l, E, F, G int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1949(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, D, l, E, F, G int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	D = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn1975(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, n, v, c, w, d, b, x, h, e, y, o, z, i, j, p int32
	var q, r, f, s, g, t, A, k, B, C, D, l, E, F, G int32
	u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if u != 1 {
		goto d
	}
	d = l0 + 48
	b = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, 3, 1, F+16, 0, d)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	return
d:
	n = 1
	Fn9529(m, n, n)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = 0
	Fn9530(m, 1, c, c, c, c)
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
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	return
k:
	D = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn9530(m, 9, 1, 0, 18, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return
}
func Fn2207(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn2228(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2228(m, l0, l1+d)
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
func Fn2231(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn2232(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2232(m, l0, l1+d)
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
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn2236(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2236(m, l0, l1+d)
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
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn2240(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2240(m, l0, l1+d)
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
func Fn2243(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn2244(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn2244(m, l0, l1+d)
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
func Fn2370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, b, g, h, c, l, e, i, n, o, p, j, q, f int32
	d = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	Fn26979(m, d, d, b+12, l0, l1, -1, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(g != 15)&base.B2i32(g != -124) != 0 {
		f = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn9490(m, h&-8+24)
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
	Fn26979(m, i, n, e, l0, l1, -1, l2)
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
	Fn9443(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	f = e
	goto a
}
func Fn2399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, b, j, k, l, n, e, o, p, q, c, f, r, g, s int32
	var t, h, u, v, w int32
	d = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Fn2376(m, d)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	if l == 8 {
		goto c
	}
	e = 0
d:
	o = Fn9566(m, k, e, 9069318, b)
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
	Fn2376(m, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if g == 0 {
		goto e
	}
	v = Fn24996(m, g)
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
	*(*int32)(unsafe.Add(a, _consts[15])) = s
	Fn2384(m, f, 8895340)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 0
	Fn11878(m, h, 8895340, h)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, j, e, k, l, n, o, p, f, q, c int32
	var r float64
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if h != 6 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	l = Fn2414(m, e+16, int32(uint32(k)>>1), b+12, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	switch l {
	case 0:
		goto e
	default:
		c = l1
	case 4:
		goto f
	case 5:
		goto g
	}
b:
	m.G0 = b + 16
	return c
a:
	c = l0
	goto b
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	goto a
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if p == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 5
	r = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = r
	c = l1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	c = l1
	goto b
d:
	return 0
}
func Fn2684(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, k, l, n, b, o, p, d, e, q, r, s, t, f, u int32
	var g, v, w, x, h, y, i, z int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+252))
	b = m.T0[n].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn11608(m, b, l0)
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
	Fn11878(m, i, 8598334, i)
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
	r = Fn9500(m, d, q)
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
	v = Fn25038(m, g, c+12)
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
	Fn11878(m, h, 8598301, h)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, f, n, d, o, g, p, q, e, h, i, r, s int32
	var c, t, u int32
	j = m.G0
	b = j - 80
	m.G0 = b
	Fn2376(m, 0)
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
	p = Fn9633(m, g, b+32, b+12, b+8)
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
	Fn27041(m, 24108424, 17833, 17834, c+8)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	m.G0 = c + 16
	Fn9628(m, b+12)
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
	Fn9529(m, f, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	Fn9530(m, 1, d, d, d, d)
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
	Fn9530(m, h, 1, e, i, g)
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
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	v = Fn11745(m, l0, i, 0)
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
	A = Fn11745(m, l0, d, 0)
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
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn3302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, c, d, g, n, h, o, i, j, k, l, e int32
	b = l3
	f = 254
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) < uint32(c+2) {
		e = f
		goto a
	}
	if uint32(b) <= 65535 {
		goto b
	}
	if uint32(l2) < uint32(c+4) {
		e = f
		goto a
	}
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + d
	g = b - 65536
	n = int32(uint32(g) >> 10)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + d
	o = int32(uint32(g)>>18) | 216
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(o)
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + d
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(b)
	j = int32(uint32(b)>>8)&3 | 220
	k = 4
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(j)
	e = k
a:
	return base.I32_extend8_s(e)
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	j = int32(uint32(b) >> 8)
	k = 2
	goto c
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn3367(m, p, l1, l2)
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
	s = Fn3135(m, r)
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
	y = Fn3344(m, c)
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
	u = Fn3135(m, e)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	goto f
g:
	w = Fn3324(m, g)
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
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, e, o, p, f, g, c, h, i, q, r, j, k, d, s, t int32
	var b, u, l int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l3-1))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = *(*int32)(unsafe.Add(a, _consts[17]))
	p = base.I32_rem_u_s(n*(e*e)+l3, o)
	f = p << 4
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if g == 0 {
		goto a
	}
	c = f + 21186112
	h = g
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l3 == i {
		goto c
	}
	if uint32(l3) < uint32(i) {
		goto a
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = r << 4
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if k != 0 {
		c = j + 21186096
		h = k
		goto b
	}
a:
	d = 0
e:
	if d != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	b = Fn2978(m, l0, t, l2, l3)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto g
	}
	if b != 0 {
		goto h
	}
	l = 0
i:
	return l
c:
	q = Fn28009(m, h, l2, l3)
	a = m.M
	if base.B2i32(q == 0) == 0 {
		goto d
	}
	d = c
	goto e
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	return s
g:
	return 0
h:
	if l1 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
k:
	l = b
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b
	goto k
}
func Fn3583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, l, f, g, n, o, p, h, d, q, r, s, t int32
	var u, v, w, x, y, z, i, A, B, b int32
	_, _, _ = r, s, t
	j = m.G0
	c = j - 32
	m.G0 = c
	e = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2997(m, e, k)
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
	d = Fn3562(m, 25634244, l0, 0, l1+h, l2-h, 20, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 25634232 {
		b = d
		goto b
	}
	r = 25634260
	s = 25634256
	t = 25634252
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	v = Fn2991(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = v
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	y = Fn3544(m, x, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = y
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if i == 0 {
		b = d
		goto b
	}
	A = Fn3537(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = A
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
	Fn2997(m, e, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, l, f, g, n, o, p, h, d, q, r, s, t int32
	var u, v, w, x, y, z, i, A, B, b int32
	_, _, _ = r, s, t
	j = m.G0
	c = j - 32
	m.G0 = c
	e = l0 + 76
	k = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	Fn2997(m, e, k)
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
	d = Fn3562(m, 25634244, l0, 0, l1+h, l2-h, 21, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if c != 25634232 {
		b = d
		goto b
	}
	r = 25634260
	s = 25634256
	t = 25634252
	u = *(*int32)(unsafe.Add(a, _consts[21]))
	v = Fn2991(m, u)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = v
	x = *(*int32)(unsafe.Add(a, _consts[22]))
	y = Fn3544(m, x, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = y
	i = *(*int32)(unsafe.Add(a, _consts[23]))
	if i == 0 {
		b = d
		goto b
	}
	A = Fn3537(m, i)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = A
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
	Fn2997(m, e, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = 0
	goto b
}
func Fn3658(m *base.Module, l0 int32, l1 int32) {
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
	i = Fn9547(m, b, h)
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
	Fn9530(m, k, l, 0, n, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	return
c:
	p = Fn3621(m, o, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	A = Fn11261(m)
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
	Fn9597(m, l1, r)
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
	Fn9529(m, g, g)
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
func Fn3871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var o, p, d, j, q, k, r, l, n, t, e, s, g, a, b, h int32
	var i, f int32
	o = 0
	p = base.B2i32(l3 != o)
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	j = *(*int32)(unsafe.Add(c, uint32(l1)))
	q = j & -2
	k = d + q
	if q == o {
		goto c
	}
	if l3 == 0 {
		a = l2
		b = d
		h = p
		goto a
	}
	r = l2 + l3<<2
	l = l2
	n = d
d:
	t = int32(*(*uint16)(unsafe.Add(c, uint32(n))))
	*(*int32)(unsafe.Add(c, uint32(l))) = t
	e = l + 4
	s = base.B2i32(uint32(e) < uint32(r))
	g = n + 2
	if uint32(k) <= uint32(g) {
		a = e
		b = g
		h = s
		goto a
	}
	if uint32(e) < uint32(r) {
		l = e
		n = g
		goto d
	}
	a = e
	b = g
	h = s
a:
	if b != k {
		i = a
		f = b
		goto b
	}
	if j&1 == 0 {
		i = a
		f = b
		goto b
	}
	if h == 0 {
		i = a
		f = b
		goto b
	}
	*(*int32)(unsafe.Add(c, uint32(a))) = -1
	i = a + 4
	f = k + 1
b:
	*(*int32)(unsafe.Add(c, uint32(l0))) = f
	*(*int32)(unsafe.Add(c, uint32(l1))) = d + j - f
	return (i - l2) >> 2
c:
	a = l2
	b = d
	h = p
	goto a
}
func Fn4066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, f, g, l, n, o, h, p, q, r, i, s, t int32
	var b int32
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
	Fn11878(m, g, 8479556, g)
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
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(h)+856))
	q = *(*int32)(unsafe.Add(a, uint32(p)+124))
	d = m.T0[q].(func(*base.Module, int32) int64)(m, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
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
	s = Fn11854(m, i, 8429447, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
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
func Fn4086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, f, l, n, o, p, g, h, q, i, r, s, j, t int32
	var u, c int32
	var e int64
	k = m.G0
	b = k - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(p) <= 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(i)+56))
	e = m.T0[r].(func(*base.Module, int32) int64)(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	if uint64(e) <= 2147483646 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	j = 0
	t = Fn11854(m, j, 8429447, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 262
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	c = j
a:
	m.G0 = b + 32
	return c
c:
	f = -1
	if l2 != 0 {
		c = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	Fn11878(m, 0, 8916315, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		c = f
		goto a
	}
b:
	return 0
d:
	g = -1
	if l2 != 0 {
		c = g
		goto a
	}
	h = 0
	Fn11878(m, h, 8479556, h)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	c = g
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 4
	*(*uint32)(unsafe.Add(a, uint32(l1))) = uint32(e)
	c = 0
	goto a
}
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11878(m, g, 8479556, g)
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
	r = Fn11854(m, i, 8429447, c)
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
func Fn4320(m *base.Module, l0 int32, l1 int32) {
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
	j = Fn9550(m, i, h)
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
	Fn9530(m, l, n, 0, o, k)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	return
a:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	if v != 0 {
		goto h
	}
	q = 2
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q
	*(*uint8)(unsafe.Add(a, _consts[24])) = uint8(b)
	return
f:
	b = base.B2i32(j != 0)
	goto a
e:
	b = 0
	goto a
b:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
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
	Fn9529(m, e, d)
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
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4494(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, d, f, r, c, g, s, t, u, v, w, x, h int32
	var i, y, j, z, A, e, B, C, k, l, D, n, E, F, G, H int32
	var I int32
	o = m.G0
	m.G0 = o - 32
	p = m.G0
	if p < 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto d
	}
e:
	Fn4471(m, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = m.G0
	m.G0 = I + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	f = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if f != 0 {
		goto f
	}
	j = d
g:
	Fn11323(m, j)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	e = Fn27164(m, A, 9051949)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if e == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+28))
	k = C
i:
	if k == 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)+256))
	n = D
k:
	if n != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn27129(m, E)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	Fn27143(m, e)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c = r + 20
	g = f * 24
l:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c-12))))
	if s != 0 {
		goto m
	}
n:
	h = 24
	i = g - h
	if i != 0 {
		c = c + h
		g = i
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = y
	goto g
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = Fn27171(m, t, u+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn27143(m, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto n
	}
a:
	return
h:
	k = 7
	goto i
j:
	n = 1
	goto k
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn11852(m, b+12, 0, 8479591, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn4470(m, o, l0, 0, 9210829, p, 8977092, 964)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9443(m, r)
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
func Fn4869(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4915(m *base.Module, l0 int32, l1 int32) {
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
	t = Fn9553(m, c, b+12, i)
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
	Fn9530(m, l, j, n, n, k)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 71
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
	Fn9529(m, g, g)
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
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[25])) = x
	goto b
}
func Fn5315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, o, c int32
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+48))) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = Fn9565(m, e, 8532184, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	c = -1
c:
	m.G0 = a + 80
	return c
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+76))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+68))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+60))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = k
	l = *(*int32)(unsafe.Add(b, uint32(a)+72))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l
	n = Fn5476(m, l1, l4, l2, 9115976, 8554137, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	c = 0
	goto c
}
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, o, c int32
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+48))) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = Fn9565(m, e, 8703260, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	c = -1
c:
	m.G0 = a + 80
	return c
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+60))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+76))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+68))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+72))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = k
	l = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l
	n = Fn5476(m, l1, l4, l2, 9013300, 8703320, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	c = 0
	goto c
}
func Fn5359(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, c int32
	var o float64
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+48))) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = Fn9565(m, e, 8877361, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	c = -1
c:
	m.G0 = a + 80
	return c
a:
	return 0
b:
	o = *(*float64)(unsafe.Add(b, uint32(a)+56))
	*(*float64)(unsafe.Add(b, uint32(a+16))) = o
	h = *(*int32)(unsafe.Add(b, uint32(a)+76))
	*(*int32)(unsafe.Add(b, uint32(a))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+68))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+72))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = k
	l = Fn5476(m, l1, l4, l2, 9031023, 8769088, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l
	c = 0
	goto c
}
func Fn5373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	i = Fn9565(m, h, 8992957, a+16)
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
	p = Fn5476(m, l1, l4, l2, 9028380, 8887335, a)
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
	Fn8929(m, f, 2, 9249685, f)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = d
	goto b
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, o, c int32
	d = m.G0
	a = d - 80
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	*(*int32)(unsafe.Add(b, uint32(a+48))) = a + 60
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = a - -64
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 72
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = a + 68
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = a + 76
	f = Fn9565(m, e, 8389599, a+32)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f != -1 {
		goto b
	}
	c = -1
c:
	m.G0 = a + 80
	return c
a:
	return 0
b:
	h = *(*int32)(unsafe.Add(b, uint32(a)+60))
	*(*int32)(unsafe.Add(b, uint32(a+16))) = h
	i = *(*int32)(unsafe.Add(b, uint32(a)+76))
	*(*int32)(unsafe.Add(b, uint32(a))) = i
	j = *(*int32)(unsafe.Add(b, uint32(a)+68))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = j
	k = *(*int32)(unsafe.Add(b, uint32(a)+72))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = k
	l = *(*int32)(unsafe.Add(b, uint32(a)+64))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l
	n = Fn5476(m, l1, l4, l2, 9014315, 8426008, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = n
	c = 0
	goto c
}
func Fn5458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, j, k, l, n, o, p, q, r, d int32
	var s int64
	_ = q
	e = m.G0
	b = e - 32
	m.G0 = b
	f = Fn5461(m, l2, b+28)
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
	j = Fn11264(m, c)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	Fn5462(m, l2, b+8, c, 0)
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
	q = Fn11309(m, p, b+8)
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
	Fn9593(m, l3, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 23161624
	goto e
f:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = s
	goto g
}
func Fn5641(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, V, W, d, X, Y, Z, aa, o, ab, p, ac, q, ad, r, ae int32
	var s, af, t, g, k, ag, u, ah, ai, v, h, w, aj, e, f, x int32
	var ak, l, y, z, al, A, am, B, C, D, i, E, j, F, G, H int32
	var I, J, K, b, c, L, N, O, P, Q, R, S, T, U int32
	var an, ao, ap, aq, ar, as, at, au, av, aw int64
	n = 1
	V = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = Fn9498(m, n, (V-int32(uint32(W^-1)>>30)&n)<<4+83360)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[26]))) = uint16(Y)
	Z = Fn9498(m, 1, 176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	o = Fn9467(m)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	p = 0
	Fn11260(m, o, p, 4217, p)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	q = Fn9467(m)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = q
	r = 0
	Fn11260(m, q, r, 4218, r)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	s = d + 83312
	Fn11602(m, s, l0)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))) = t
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
	U = 25551148
	base.MemoryCopy(m, U, int32(23223184), int32(104))
	*(*int32)(unsafe.Add(a, _consts[29])) = 4219
	*(*int32)(unsafe.Add(a, _consts[30])) = 83312
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))) = U
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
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
func Fn5835(m *base.Module, l0 int32, l1 int32) {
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
	c = Fn9116(m, b+16, 255, 8953744, b)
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
	d = Fn9490(m, c&-8+24)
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
func Fn5926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, g, n, o, b, h, p, f, q, r, s, c, i, t, u, d int32
	var j, v, w, x, y, z, k, l int32
	_, _ = r, y
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[27])))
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
	r = Fn5452(m, q, l1, 1)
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
	y = Fn5452(m, x, l1, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6196(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return
	}
f:
	return
b:
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	if e != 0 {
		goto g
	}
h:
	f = 0
	Fn11878(m, f, 8491231, f)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto f
	}
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(e)+16))
	l = *(*int32)(unsafe.Add(a, _consts[34]))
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
func Fn6303(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, l, c, n, d, e, o, p, f, q, r, s int32
	var t, u, v, w, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = Fn9565(m, i, 9041110, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[35]))
	if l != 2 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, _consts[36]))
	if d == 0 {
		goto d
	}
	p = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if p == 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, _consts[38]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	v = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int32)(m, 25551652, r, s, t)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v != 0 {
		goto f
	}
	g = 3
g:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g
b:
	m.G0 = b + 16
	return
a:
	return
c:
	c = 0
	Fn11878(m, c, 8776714, c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto b
d:
	e = 0
	Fn11878(m, e, 8604912, e)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
e:
	f = 0
	Fn8929(m, f, 2, 8685738, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 2
	goto b
f:
	g = 2
	goto g
}
func Fn6324(m *base.Module) {
	a := m.M
	var b, e, f, g, h, i, j, k, c, l, n, o, p, q, d, r int32
	b = Fn9465(m)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 5642809480346686303
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(b))) = 94489280513
	Fn10056(m, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if h != 0 {
		goto d
	}
b:
	j = Fn11261(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = Fn9465(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, _consts[39])) = 778
	n = 25551872
	*(*int32)(unsafe.Add(a, _consts[40])) = c
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	Fn11294(m, 25638224, b, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if p&64 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	d = q - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto c
	}
	Fn9443(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	Fn11805(m, 25551872)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6395(m *base.Module, l0 int32) int32 {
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
	O = *(*int32)(unsafe.Add(a, _consts[33]))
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
		x = 8710982
	}
z:
	d = x
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	Fn11880(m, 8921434, e)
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
	H = *(*int32)(unsafe.Add(a, _consts[33]))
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
		s = 8710982
	}
S:
	c = s
b:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	Fn8929(m, 0, 8192, 8921434, e+32)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto e
	}
	f = n
	goto d
A:
	B = *(*int32)(unsafe.Add(a, _consts[33]))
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
		l = 8710982
	}
ak:
	b = l
c:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
	Fn8929(m, 0, 8192, 8921434, e+16)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	f = g
	goto d
ai:
	l = 8705109
	goto ak
W:
	b = 8780740
	goto c
V:
	b = 8800673
	goto c
ad:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	b = 8493992
	goto c
ah:
	b = 8896023
	goto c
ag:
	b = 8891287
	goto c
aa:
	b = 8414685
	goto c
af:
	b = 8839066
	goto c
ae:
	b = 8839331
	goto c
ac:
	b = 8869551
	goto c
Z:
	b = 8758555
	goto c
Y:
	b = 8494133
	goto c
X:
	b = 8459864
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
	s = 8705109
	goto S
E:
	c = 8780740
	goto b
D:
	c = 8800673
	goto b
L:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	c = 8493992
	goto b
P:
	c = 8896023
	goto b
O:
	c = 8891287
	goto b
I:
	c = 8414685
	goto b
N:
	c = 8839066
	goto b
M:
	c = 8839331
	goto b
K:
	c = 8869551
	goto b
H:
	c = 8758555
	goto b
G:
	c = 8494133
	goto b
F:
	c = 8459864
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
	x = 8705109
	goto z
l:
	d = 8780740
	goto a
k:
	d = 8800673
	goto a
s:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	d = 8493992
	goto a
w:
	d = 8896023
	goto a
v:
	d = 8891287
	goto a
p:
	d = 8414685
	goto a
u:
	d = 8839066
	goto a
t:
	d = 8839331
	goto a
r:
	d = 8869551
	goto a
o:
	d = 8758555
	goto a
n:
	d = 8494133
	goto a
m:
	d = 8459864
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
func Fn6605(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c, o, p int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9565(m, e, 8580701, b)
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
	c = Fn9481(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn6481(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9541(m, k, 1, 8749236, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c, o, p int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	f = Fn9565(m, e, 8580701, b)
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
	c = Fn9481(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn6481(m, h)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto b
d:
	k = *(*int32)(unsafe.Add(a, _consts[41]))
	Fn9541(m, k, 1, 8749286, 0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6712(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9253(m, f, d, d)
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
	Fn9528(m)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return
	}
a:
	return
e:
	g = 0
	Fn11878(m, g, 8895340, g)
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
	Fn9443(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto g
j:
	Fn28045(m, b)
	a = m.M
	goto b
h:
	t = Fn9268(m, k, c-4104)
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
func Fn6798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, b, c, j, k, l, n, f, o, d, g, p, q, r, s int32
	var h, t, u, v, w, x, y int32
	e = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	k = Fn9565(m, j, 9227697, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == -1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c-4128)))
	if n == 0 {
		goto c
	}
	d = 0
	g = c - 4096
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = Fn6777(m, c-4168, d, base.B2i32(p != d), d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == -1 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	h = 16
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	w = Fn7774(m, s+h, t+h, u, v, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != -3 {
		goto b
	}
	Fn9522(m)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
a:
	return
c:
	f = 0
	Fn11878(m, f, 8895340, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6822(m *base.Module, l0 int32, l1 int32) {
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
	Fn9443(m, b)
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
	Fn9528(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	r = Fn9987(m, q, 8802880, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6823(m *base.Module, l0 int32, l1 int32) {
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
	Fn9443(m, b)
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
	Fn9528(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	r = Fn9987(m, q, 8802840, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn6911(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[42]))
	t = Fn9987(m, s, 8631297, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
c:
	Fn9528(m)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		return
	}
a:
	return
d:
	o = *(*int32)(unsafe.Add(a, _consts[42]))
	p = Fn9987(m, o, 9224305, 0)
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
func Fn7021(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto a
	}
b:
	return
d:
	e = 0
	Fn11878(m, e, 8923822, e)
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
	p = *(*int32)(unsafe.Add(a, _consts[43]))
	q = Fn10008(m, p, 0, 9231555, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn7031(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, p, e, q, f, r, g, s, t, b, u, h, i, j int32
	var v, d, k, w, c, x, y int32
	var z int64
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(e-48)))
	if q == -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(e-96)))
	s = *(*int32)(unsafe.Add(a, uint32(g)+64))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b = m.T0[t].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if b != 0 {
		goto g
	}
a:
	y = m.G0
	m.G0 = y + 32
	return
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9528(m)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		goto a
	}
b:
	return
f:
	f = 0
	Fn11878(m, f, 8923822, f)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if h&65280 == 0 {
		c = b
		goto c
	}
	if h&255 == 10 {
		goto h
	}
	d = b
i:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	c = d
c:
	z = *(*int64)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	j = i + 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if v == 0 {
		c = j
		goto c
	}
	d = j
	goto i
}
func Fn7051(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[44]))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = a + 56
	*(*int32)(unsafe.Add(b, uint32(a))) = a + 108
	h = Fn9565(m, f, 9289293, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == -1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+108))
	l = Fn7046(m, k, 5444, a+24)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn9628(m, c)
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
	Fn9628(m, c)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7102(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, ao, T, b, f, n, ap, aq, v, w, ar, U, as, x, y, at int32
	var V, z, o, p, g, au, W, av, A, B, aw, X, ax, C, D, ay int32
	var Y, t, Z, h, E, az, aa, aA, d, aB, ab, aC, aD, q, aE, aF int32
	var ac, aG, aH, aI, c, i, aJ, ad, aK, F, G, aL, ae, aM, H, I int32
	var aN, af, e, ag, aO, aP, J, K, aQ, ah, L, N, aR, ai, j, r int32
	var s, k, aS, aj, aT, O, P, aU, ak, aV, Q, R, aW, al, u, am int32
	var l, S, aX int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = T + -64
	f = T - 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ap&4 != 0 {
		goto o
	}
	if n != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
h:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = au & 4
	if W != 0 {
		goto q
	}
	if uint32(p) <= uint32(g) {
		h = o
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = g
	D = ax + g*24 + 8
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ay != 0 {
		t = C
		goto i
	}
	Y = C + 1
	if p != Y {
		C = Y
		D = D + 24
		goto r
	}
	h = o
a:
	E = h
s:
	if E == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	if az != 0 {
		goto e
	}
	aa = E
t:
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)+244))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+20))
	q = 0
	Fn10039(m, aD, d, ab, q, q, q, q, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH&-1008 != 0 {
		goto j
	}
	Fn11215(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = aJ & 4
	if ad != 0 {
		goto v
	}
	if uint32(c) <= uint32(i) {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = i
	I = aM + i*24 + 8
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aN != 0 {
		e = H
		goto k
	}
	af = H + 1
	if c != af {
		H = af
		I = I + 24
		goto w
	}
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = aS & 4
	if aj != 0 {
		goto x
	}
	if uint32(s) <= uint32(k) {
		l = r
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = k
	R = aV + k*24 + 8
y:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aW != 0 {
		u = Q
		goto l
	}
	al = Q + 1
	if s != al {
		Q = al
		R = R + 24
		goto y
	}
	l = r
c:
	S = l
z:
	if S == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	if aX == 0 {
		aa = S
		goto t
	}
e:
	return
n:
	Fn9528(m)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		return
	}
f:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	goto h
m:
	z = n
	goto g
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = 0
	y = as + 8
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if at != 0 {
		z = x
		goto g
	}
	V = x + 1
	if n != V {
		x = V
		y = y + 24
		goto A
	}
	goto m
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = 0
	w = aq + 8
C:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ar != 0 {
		z = v
		goto g
	}
	U = v + 1
	if n != U {
		v = U
		w = w + 16
		goto C
	}
	goto m
o:
	if n != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto h
i:
	if uint32(p) <= uint32(t) {
		h = o
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W != 0 {
		goto D
	}
	h = Z + t*24
	goto a
q:
	if uint32(p) <= uint32(g) {
		h = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = g
	B = av + g<<4 + 8
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aw != 0 {
		t = A
		goto i
	}
	X = A + 1
	if p != X {
		A = X
		B = B + 16
		goto E
	}
	h = o
	goto a
D:
	E = Z + t<<4
	goto s
u:
	Fn11600(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto f
	}
	goto j
k:
	if uint32(c) <= uint32(e) {
		goto b
	}
	ag = c - 1
	if ad != 0 {
		goto F
	}
	if e == ag {
		j = c
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = aP + e*24 + 32
	N = e + 1
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aR == 0 {
		goto H
	}
	j = N
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	goto b
v:
	if uint32(c) <= uint32(i) {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = i
	G = aK + i<<4 + 8
I:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aL != 0 {
		e = F
		goto k
	}
	ae = F + 1
	if c != ae {
		F = ae
		G = G + 16
		goto I
	}
	goto b
J:
	J = aO + e<<4 + 24
	K = e + 1
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aQ == 0 {
		goto L
	}
	j = K
	goto d
F:
	if e == ag {
		j = c
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto J
L:
	ah = K + 1
	if ah != c {
		J = J + 16
		K = ah
		goto K
	}
	j = c
	goto d
H:
	ai = N + 1
	if ai != c {
		L = L + 24
		N = ai
		goto G
	}
	j = c
	goto d
l:
	if uint32(s) <= uint32(u) {
		l = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aj != 0 {
		goto M
	}
	l = am + u*24
	goto c
x:
	if uint32(s) <= uint32(k) {
		l = r
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = k
	P = aT + k<<4 + 8
N:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aU != 0 {
		u = O
		goto l
	}
	ak = O + 1
	if s != ak {
		O = ak
		P = P + 16
		goto N
	}
	l = r
	goto c
M:
	S = am + u<<4
	goto z
}
func Fn7103(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var an, ao, T, b, f, n, ap, aq, v, w, ar, U, as, x, y, at int32
	var V, z, o, p, g, au, W, av, A, B, aw, X, ax, C, D, ay int32
	var Y, t, Z, h, E, az, aa, aA, d, aB, ab, aC, aD, q, aE, aF int32
	var ac, aG, aH, aI, c, i, aJ, ad, aK, F, G, aL, ae, aM, H, I int32
	var aN, af, e, ag, aO, aP, J, K, aQ, ah, L, N, aR, ai, j, r int32
	var s, k, aS, aj, aT, O, P, aU, ak, aV, Q, R, aW, al, u, am int32
	var l, S, aX int32
	an = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if an != 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = T + -64
	f = T - 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if ap&4 != 0 {
		goto o
	}
	if n != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
h:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = au & 4
	if W != 0 {
		goto q
	}
	if uint32(p) <= uint32(g) {
		h = o
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = g
	D = ax + g*24 + 8
r:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ay != 0 {
		t = C
		goto i
	}
	Y = C + 1
	if p != Y {
		C = Y
		D = D + 24
		goto r
	}
	h = o
a:
	E = h
s:
	if E == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	if az != 0 {
		goto e
	}
	aa = E
t:
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(ab)+244))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	q = 0
	Fn10039(m, aD, d, ab, q, q, q, q, q)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = aF - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	if ac == 0 {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if aH&-1008 != 0 {
		goto j
	}
	Fn11215(m, d)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto f
	}
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = aJ & 4
	if ad != 0 {
		goto v
	}
	if uint32(c) <= uint32(i) {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	H = i
	I = aM + i*24 + 8
w:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aN != 0 {
		e = H
		goto k
	}
	af = H + 1
	if c != af {
		H = af
		I = I + 24
		goto w
	}
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = aS & 4
	if aj != 0 {
		goto x
	}
	if uint32(s) <= uint32(k) {
		l = r
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = k
	R = aV + k*24 + 8
y:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aW != 0 {
		u = Q
		goto l
	}
	al = Q + 1
	if s != al {
		Q = al
		R = R + 24
		goto y
	}
	l = r
c:
	S = l
z:
	if S == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, _consts[33]))
	if aX == 0 {
		aa = S
		goto t
	}
e:
	return
n:
	Fn9528(m)
	a = m.M
	ao = m.ExcPending
	if ao == 0 {
		return
	}
f:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	goto h
m:
	z = n
	goto g
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = 0
	y = as + 8
A:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if at != 0 {
		z = x
		goto g
	}
	V = x + 1
	if n != V {
		x = V
		y = y + 24
		goto A
	}
	goto m
B:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = 0
	w = aq + 8
C:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ar != 0 {
		z = v
		goto g
	}
	U = v + 1
	if n != U {
		v = U
		w = w + 16
		goto C
	}
	goto m
o:
	if n != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto h
i:
	if uint32(p) <= uint32(t) {
		h = o
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if W != 0 {
		goto D
	}
	h = Z + t*24
	goto a
q:
	if uint32(p) <= uint32(g) {
		h = o
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A = g
	B = av + g<<4 + 8
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aw != 0 {
		t = A
		goto i
	}
	X = A + 1
	if p != X {
		A = X
		B = B + 16
		goto E
	}
	h = o
	goto a
D:
	E = Z + t<<4
	goto s
u:
	Fn11600(m, d)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto f
	}
	goto j
k:
	if uint32(c) <= uint32(e) {
		goto b
	}
	ag = c - 1
	if ad != 0 {
		goto F
	}
	if e == ag {
		j = c
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	L = aP + e*24 + 32
	N = e + 1
G:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aR == 0 {
		goto H
	}
	j = N
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	goto b
v:
	if uint32(c) <= uint32(i) {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F = i
	G = aK + i<<4 + 8
I:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aL != 0 {
		e = F
		goto k
	}
	ae = F + 1
	if c != ae {
		F = ae
		G = G + 16
		goto I
	}
	goto b
J:
	J = aO + e<<4 + 24
	K = e + 1
K:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aQ == 0 {
		goto L
	}
	j = K
	goto d
F:
	if e == ag {
		j = c
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	goto J
L:
	ah = K + 1
	if ah != c {
		J = J + 16
		K = ah
		goto K
	}
	j = c
	goto d
H:
	ai = N + 1
	if ai != c {
		L = L + 24
		N = ai
		goto G
	}
	j = c
	goto d
l:
	if uint32(s) <= uint32(u) {
		l = r
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aj != 0 {
		goto M
	}
	l = am + u*24
	goto c
x:
	if uint32(s) <= uint32(k) {
		l = r
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = k
	P = aT + k<<4 + 8
N:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if aU != 0 {
		u = O
		goto l
	}
	ak = O + 1
	if s != ak {
		O = ak
		P = P + 16
		goto N
	}
	l = r
	goto c
M:
	S = am + u<<4
	goto z
}
func Fn7322(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, e, f, j, g, k, l, d, n, o, p, q, r, b, s int32
	var h, t, u, v int32
	var w, x, y int64
	i = m.G0
	c = i - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[45]))
	if e == 0 {
		goto c
	}
	d = e
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if n&128 != 0 {
		goto e
	}
	q = Fn9465(m)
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
	h = Fn11308(m, d, c)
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
	Fn9443(m, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = c + 16
	return base.B2i32(h != 0)
c:
	f = Fn9467(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = f
	g = 0
	Fn11260(m, f, g, 5667, g)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[45]))
		d = l
		goto d
	}
a:
	return 0
e:
	o = Fn9441(m, 28)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = o
	goto f
g:
	Fn28045(m, b)
	a = m.M
	goto b
}
func Fn7345(m *base.Module, l0 int32) {
	a := m.M
	var e, k, d, f, l, n, g, o, p, q, b, r, h, s, t, u int32
	var v, c, w, i, x, y, z int32
	var j int64
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k != 0 {
		goto d
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn9443(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	h = r - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t&-1008 != 0 {
		goto c
	}
	Fn11215(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	Fn9628(m, l0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	i = w - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y&-1008 != 0 {
		goto b
	}
	Fn11215(m, c)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	return
d:
	d = e
	f = e
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn11805(m, l+d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(g) < uint32(o) {
		d = d + 16
		f = g
		goto h
	}
	goto e
a:
	return
f:
	Fn11600(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
g:
	Fn11600(m, c)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7401(m *base.Module, l0 int32, l1 int32) {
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
	y = Fn28022(m, b+i)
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
	Fn9530(m, n, q, 0, p, o)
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
	Fn9529(m, f, f)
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
	h = Fn9547(m, d, g)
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
	r = Fn7400(m, b)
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
func Fn7406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn11806(m, b+8)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
c:
	i = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[46])))
	j = Fn9243(m, l0, 6, i|l1&4, 0)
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
	Fn9538(m, l2, 9069629, 0)
	a = m.M
	e = m.ExcPending
	if e == 0 {
		return
	}
a:
	return
e:
	Fn9640(m, b, 0)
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
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	if l != 6 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if n != 0 {
		goto g
	}
	Fn11806(m, c+8)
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
	Fn9640(m, c, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7424(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn9530(m, l, n, 0, j, k)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	return
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9213(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = 0
	B = Fn9253(m, o, p, p)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn9216(m, o)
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
	Fn9529(m, d, d)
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
	u = *(*int32)(unsafe.Add(a, _consts[47]))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == v {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if w == x {
		goto b
	}
	Fn9537(m, 1, 8869335, 0)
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
func Fn7491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, t, c, k, l, b, f, n, g, o, d, p, q, u, v, w int32
	var x, y, z, r, h, i, A, B, C, D, s, E, e int32
	j = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l != 0 {
		goto e
	}
	h = j
f:
	if l5&2 != 0 {
		goto g
	}
h:
	if l4 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = D
	e = 2
b:
	m.G0 = c + 16
	return e
c:
	Fn9152(m, s)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	e = 0
	goto b
e:
	b = l
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != 0 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if o == 0 {
		d = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	d = g
d:
	if d == 0 {
		goto l
	}
	q = d
m:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = f
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	x = Fn7492(m, k, l0, l3, u, v, c+12, w&1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x != 0 {
		s = b
		goto c
	}
	Fn9152(m, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r != 0 {
		b = r
		goto j
	}
	h = b
	goto f
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	d = n
	goto d
l:
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 0 {
		goto n
	}
	q = p
	goto m
a:
	return 0
o:
	if h == 0 {
		e = i
		goto b
	}
	s = h
	goto c
g:
	i = 0
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+64)))
	B = Fn7492(m, k, l0, l3, i, i, c+12, A&1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	if B != 0 {
		goto o
	}
	goto h
i:
	e = 2
	goto b
}
func Fn7596(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, e, d, i, c, j, k, f, l, n, o, g, p, q int32
	h = m.G0
	b = h - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto a
	}
	d = Fn11258(m, e, 8829164, 27)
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
	Fn11878(m, 0, 8649995, b+f)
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
	Fn9443(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	m.G0 = b + 32
	return
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8641315
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn11878(m, 0, 8649995, b)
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
func Fn7652(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, j, k, l, f, n, o, g, p, q, r, c, s, h int32
	var i, t, u, v, w, x int32
	_ = k
	d = l0 - 56
	e = l0 - 8
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+136))
	k = Fn11319(m, j, base.I32_rotl(d, int32(29)))
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	n = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if n != 0 {
		goto b
	}
	Fn11320(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+136))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if p&1 != 0 {
		goto d
	}
	Fn9443(m, g)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
b:
	Fn11805(m, l0-40)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = s - 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	i = c + 8
	if h == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v&-1008 != 0 {
		goto c
	}
	Fn11215(m, i)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	Fn11604(m, l0)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		return
	}
a:
	return
d:
	Fn28045(m, g)
	a = m.M
	goto e
f:
	Fn11600(m, i)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn11604(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return
}
func Fn7778(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn7776(m, l0, i)
		a = m.M
		if uint32(c^127) < uint32(l2) {
			d = b
			for {
				Fn7776(m, l0, l1+d)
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
func Fn7872(m *base.Module, l0 int32, l1 int32) {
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
	p = Fn9547(m, c, o)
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
	r = Fn9547(m, e, q)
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
	Fn9530(m, x, w, 0, v, u)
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
	Fn9529(m, n, n)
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
func Fn7992(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, c, a, h, i, q, d, e, l, n, r, f, j, o, p, k int32
	var s int32
	if l1 != 0 {
		goto c
	}
	k = l0
d:
	s = 0
	*(*uint8)(unsafe.Add(b, uint32(k))) = uint8(s)
	return k - l0
c:
	g = l1
	c = l0
	a = l0
e:
	h = g - 1
	i = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if i == 43 {
		goto f
	}
	if uint32(h) < 2 {
		goto a
	}
	if i != 37 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a)+1)))
	if base.B2i32(uint32(d-48) < 10)|base.B2i32(uint32(d|32-97) < 6) == 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(a)+2)))
	if base.B2i32(uint32(e-48) < 10)|base.B2i32(uint32(e|32-97) < 6) == 0 {
		goto a
	}
	l = 6
	n = 9
	r = int32(uint32(e)>>(uint(l)%32))*n + (e&15 | (int32(uint32(d)>>(uint(l)%32))*n+d)<<4)
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(r)
	f = g - 3
	j = a + 2
b:
	o = 1
	p = c + o
	if f != 0 {
		g = f
		c = p
		a = j + o
		goto e
	}
	k = p
	goto d
f:
	q = 32
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(q)
	f = h
	j = a
	goto b
a:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(i)
	f = h
	j = a
	goto b
}
func Fn8022(m *base.Module, l0 int32) int32 {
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
	b = Fn9482(m, 4088)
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
func Fn8108(m *base.Module, l0 int32, l1 int32) {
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
	s = Fn9553(m, c, b+28, 1)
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
	Fn9530(m, k, d, 0, d, j)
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
	Fn8167(m, l0, l1, 4, b+8)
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
	Fn9529(m, g, g)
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
func Fn8145(m *base.Module, l0 int32, l1 int32) {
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
	Fn9528(m)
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
	Fn11603(m, b, c)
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
func Fn8151(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn9547(m, b, g)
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
	Fn9530(m, i, k, 0, l, j)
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
	Fn9656(m, w, o, 8739308, 4, n)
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
	Fn9529(m, f, f)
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
func Fn8172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn8286(m, l0, e, e+j)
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
	w = *(*int32)(unsafe.Add(a, _consts[50]))
	if w != 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, _consts[51]))
	z = Fn9987(m, y, 8438966, 0)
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
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	u = Fn9987(m, t, 8923121, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
g:
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	r = Fn9987(m, q, 8635995, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
h:
	n = *(*int32)(unsafe.Add(a, _consts[49]))
	o = Fn9987(m, n, 8448294, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
c:
	c = 0
	h = Fn8286(m, l0, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto d
	}
a:
	return 0
i:
	Fn9518(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8272(m, g, l3)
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
	Fn8272(m, b, l3)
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
	e = Fn8265(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
}
func Fn8277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn8272(m, g, l3)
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
	Fn8272(m, b, l3)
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
	e = Fn8265(m, l0, l1, l2, l3)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	return e
}
func Fn8532(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, B, h, c, C, D, k, E, F, d, G, H int32
	var I, l, n, J, o, K, f, i, L, p, N, O, q, j, e, r int32
	var P, s, g, t, u int32
	var v, w, Q int64
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	z = Fn9565(m, y, 8702552, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	if z == -1 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(B-32)))
	if h != 0 {
		goto f
	}
g:
	Fn11882(m, 8491047, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
d:
	m.G0 = b + 32
	return
c:
	return
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+14)))
	if D == 1 {
		goto i
	}
	v = int64(*(*int32)(unsafe.Add(a, uint32(b)+28)))
	w = int64(*(*int32)(unsafe.Add(a, uint32(b)+24)))
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = w
	G = Fn27609(m, w, d+4, c+8)
	a = m.M
	if G < 0 {
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	l = d + 8
	n = 0
	J = Fn27608(m, c, v, n, n)
	a = m.M
	if J != 0 {
		goto k
	}
	s = -1
l:
	g = s
a:
	t = g
m:
	m.G0 = d + 16
	if t != 0 {
		goto n
	}
	u = 3
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u
	goto d
f:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c != 0 {
		goto h
	}
	goto g
i:
	k = 0
	Fn11878(m, k, 8917025, k)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto c
	}
	goto d
j:
	t = -1
	goto m
k:
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if o&2 != 0 {
		goto p
	}
	if o&8 != 0 {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f = K + base.I32_wrap_i64(v)<<4
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if i == 0 {
		goto b
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(i)+84)))
	if L != 1 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if p != 0 {
		goto r
	}
s:
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O != 0 {
		goto b
	}
	Fn27619(m, c+8, 28, 0)
	a = m.M
	g = -1
	goto a
p:
	Fn27619(m, c+8, 25, 0)
	a = m.M
	g = -1
	goto a
q:
	Fn27619(m, c+8, 34, 0)
	a = m.M
	g = -1
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if q != 0 {
		e = q
		goto e
	}
	j = Fn27602(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	if j != 0 {
		e = j
		goto e
	}
	Fn27619(m, c+8, 14, 0)
	a = m.M
	g = -1
	goto a
r:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if N&64 != 0 {
		goto b
	}
	goto s
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+22)) = uint16(I)
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(H)
	if l != 0 {
		goto t
	}
	r = 0
u:
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(r)
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = P | 32
	s = 0
	goto l
t:
	Q = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+96)) = Q
	r = 1
	goto u
n:
	u = 2
	goto o
}
func Fn8560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, n, o, p, q, b, r, c, f, g, h, i, j, k, l int32
	var s, t int64
	d = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if d != 0 {
		goto b
	}
	e = l0
c:
	if l1 != 0 {
		goto d
	}
	p = Fn9490(m, e)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if r != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[54]))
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
	n = Fn9441(m, e)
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
func Fn8562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, n, o, p, q, b, r, c, f, g, h, i, j, k, l int32
	var s, t int64
	d = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if d != 0 {
		goto b
	}
	e = l1
c:
	if l2 != 0 {
		goto d
	}
	p = Fn9498(m, l0, e)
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
	r = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if r != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[54]))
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
	n = Fn9519(m, l0, e)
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
func Fn8566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, o, d, i, j, p, e, q, b, f, g, k, l, n int32
	var r, s int64
	c = 0
	h = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	Fn9443(m, j)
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if q != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn28045(m, j)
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
func Fn8674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var e, b, c, f, g, h, i, j, d, k, l, n, o, p, q, r int32
	var s, t int32
	var u, v, w, x, y int64
	_, _ = h, o
	e = m.G0
	b = e - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+856))
	g = *(*int32)(unsafe.Add(a, uint32(f)+240))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, 33, 8824704, 8884271)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if j != 0 {
		goto c
	}
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)+856))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	s = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, c, b+40, b+32, b+24, b+16, l5, b+8, l7)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = b + 48
		return s
	}
a:
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(d)+856))
	n = *(*int32)(unsafe.Add(a, uint32(l)+240))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, 33, 8438798, k)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn8691(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, j, c, k, l, n, o, p, b, q, d, r, e, s int32
	var f, t, u, v, w, x, y, z, A int32
	g = m.G0
	m.G0 = g - 32
	h = m.G0
	if h < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[55]))
	j = *(*int32)(unsafe.Add(a, _consts[56]))
	c = m.T0[j].(func(*base.Module, int32, int32) int32)(m, 1, i<<2+8)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[57]))
	n = m.T0[l].(func(*base.Module) int32)(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	p = *(*int32)(unsafe.Add(a, _consts[56]))
	b = m.T0[p].(func(*base.Module, int32, int32) int32)(m, 1, 704)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	d = b + 84
	Fn8608(m, d, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = b + 48
	Fn8605(m, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 4096
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	t = *(*int32)(unsafe.Add(a, _consts[58]))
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
func Fn8692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[55]))
	f = j << 2
	g = (f + 20) & -8
	k = *(*int32)(unsafe.Add(a, _consts[59]))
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
	n = *(*int32)(unsafe.Add(a, _consts[60]))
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
func Fn8873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, n, o, p, d, q, c, r, e int32
	var s, t int32
	f = m.G0
	b = f - 32
	m.G0 = b
	switch l1 - 4 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	}
	n = *(*int32)(unsafe.Add(a, uint32(l5)+556))
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.T0[o].(func(*base.Module, int32, int32, int32, int32))(m, l5, 2027, 9210829, 8485616)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = 1
	Fn8929(m, 0, d, 8652925, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = d
b:
	if l2 != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l5)+520))
	if r != 2027 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	e = 2
	s = *(*int32)(unsafe.Add(a, uint32(l3<<(uint(e)%32))+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Fn8929(m, 0, e, 8953320, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	m.G0 = b + 32
	return c
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l5, l6)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = k
	goto b
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l5, l6, l4, l7)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = h
		goto b
	}
a:
	return 0
}
func Fn8902(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn28022(m, e)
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
	C = Fn11745(m, l1, h, 0)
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
	k = Fn28022(m, c)
	a = m.M
	o = k
	h = k
	p = c
	goto g
d:
	x = Fn11745(m, l1, b, 0)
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
func Fn8963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn8929(m, 0, f, 9274602, b)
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
func Fn9039(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j, k, l, n, c, o, p, q int32
	_, _ = e, o
	d = m.G0
	a = d - 4304
	m.G0 = a
	base.MemoryFill(m, a+4160, int32(0), int32(144))
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = 47
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	e = Fn9116(m, a - -64, 4096, 8559870, a)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = Fn12073(m, a - -64, a+4160)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[62])))
	if i&61440 != 32768 {
		goto b
	}
	j = Fn27962(m, a - -64, 8623239)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn11762(m, a+24, j, a - -64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+24))
	if n != 0 {
		goto d
	}
c:
	Fn11770(m, a+24)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 4304
	return
a:
	return
d:
	c = 0
	*(*uint8)(unsafe.Add(b, _consts[63])) = uint8(c)
	*(*int32)(unsafe.Add(b, _consts[64])) = c
	o = Fn11396(m, a+24, 1, c, 7156, l2)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn9248(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn28008(m, c, 10, b)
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
	f = Fn28008(m, c, 13, b)
	a = m.M
	d = Fn28008(m, c, 10, b)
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
	l = Fn28008(m, c, 13, b)
	a = m.M
	return l
}
func Fn9274(m *base.Module, l0 int32) {
	a := m.M
	var i, f, j, c, d, k, l, n, o, p, b, q, g, r, s, t int32
	var u, e, h, v, w, x int32
	_ = w
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = 8703260
	j = Fn28022(m, f)
	a = m.M
	c = Fn11258(m, i, f, j)
	a = m.M
	if c != 0 {
		goto d
	}
e:
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k) < 2 {
		goto a
	}
	l = Fn11286(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 775
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if o&64 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p - 1
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(q) < 2 {
		goto f
	}
	g = Fn11286(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 775
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if s&64 != 0 {
		e = g
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t - 1
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	e = u
c:
	h = 8825010
	v = Fn28022(m, h)
	a = m.M
	w = Fn11318(m, e, h, v)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		goto e
	}
b:
	return
f:
	e = b
	goto c
}
func Fn9377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, d, p, q, h, i, b, j, k, e, r, s, t, u, v int32
	var w, f, g, l, n, x, y int32
	_, _, _ = p, s, x
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = *(*int32)(unsafe.Add(a, _consts[65]))
	p = Fn27967(m, d, 8389263, c)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if h != 0-i {
		goto c
	}
d:
	x = Fn27978(m, 9301560, 2, 1, d)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		m.G0 = c + 16
		return
	}
a:
	return
c:
	b = 0
	j = h
	k = i
	e = 1
e:
	r = *(*int32)(unsafe.Add(a, uint32(l2+int32(uint32(b)>>3)&536870908)))
	if int32(uint32(r)>>(uint(b)%32))&1 != 0 {
		goto f
	}
	f = j
	g = k
	l = e
g:
	n = b + 1
	if uint32(n) < uint32(f+g) {
		b = n
		j = f
		k = g
		e = l
		goto e
	}
	goto d
f:
	if e == 0 {
		goto h
	}
b:
	Fn9369(m, l0, 8, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	f = w
	g = v
	l = 0
	goto g
h:
	s = Fn27978(m, 9299655, 2, 1, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9462(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto h
	}
	u = Fn9452(m, b, 0)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
b:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 8)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto b
	}
a:
	return 0
f:
	i = h
	goto g
i:
	Fn9440(m, 8904480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = s ^ (t ^ (c + 4))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9463(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c != 0 {
		goto h
	}
	u = Fn9452(m, b, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
b:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 16)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto b
	}
a:
	return 0
f:
	i = h
	goto g
i:
	Fn9440(m, 8904480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = s ^ (t ^ (c + 12))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9464(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if c != 0 {
		goto h
	}
	u = Fn9452(m, b, 2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
b:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto b
	}
a:
	return 0
f:
	i = h
	goto g
i:
	Fn9440(m, 8904480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = s ^ (t ^ (c + 20))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9465(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if c != 0 {
		goto h
	}
	u = Fn9452(m, b, 3)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
b:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 32)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto b
	}
a:
	return 0
f:
	i = h
	goto g
i:
	Fn9440(m, 8904480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = s ^ (t ^ (c + 28))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9466(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if c != 0 {
		goto h
	}
	u = Fn9452(m, b, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
b:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto b
	}
a:
	return 0
f:
	i = h
	goto g
i:
	Fn9440(m, 8904480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+36))
	f = s ^ (t ^ (c + 36))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9467(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 48
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if c != 0 {
		goto h
	}
	u = Fn9452(m, b, 5)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
b:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 48)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto b
	}
a:
	return 0
f:
	i = h
	goto g
i:
	Fn9440(m, 8904480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f = s ^ (t ^ (c + 44))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9468(m *base.Module) int32 {
	a := m.M
	var k, l, b, n, o, p, q, r, d, h, i, c, e, s, t, f int32
	var j, u, v, w, g, x int32
	k = m.G0
	m.G0 = k - 32
	l = m.G0
	if l < 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = r + 56
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(d) < uint32(h) {
		goto f
	}
	i = d
g:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != 0 {
		goto h
	}
	u = Fn9452(m, b, 6)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = u
b:
	x = m.G0
	m.G0 = x + 32
	return g
d:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+208))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, 56)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		g = p
		goto b
	}
a:
	return 0
f:
	i = h
	goto g
i:
	Fn9440(m, 8904480)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto j
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	g = c
	goto b
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(c)+52))
	f = s ^ (t ^ (c + 52))
	j = 8
	if e != int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32))^base.I32_rotr(f, j) {
		goto i
	}
	goto c
	goto c
}
func Fn9529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, d, c, n, o, f, g, e, h, p, i, q, j, r int32
	_ = o
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	d = *(*int32)(unsafe.Add(a, uint32(l)+28))
	c = Fn10026(m)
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
	f = 8438641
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
	h = 8580701
j:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	Fn11881(m, 8682930, b)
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
	Fn9443(m, c)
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
	f = 8446306
	goto d
e:
	g = 8401197
	goto f
g:
	e = l0
	goto h
i:
	h = 9357320
	goto j
k:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn9655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, c, h, i, b, j, d, e, k, l, n, o, p, q, f, r int32
	_, _ = h, n
	g = m.G0
	c = g - 16
	m.G0 = c
	h = 25638380
	i = *(*int32)(unsafe.Add(a, _consts[68]))
	*(*int32)(unsafe.Add(a, _consts[68])) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	b = Fn9490(m, l3&-8+24)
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
	Fn9443(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[68])) = i
	m.G0 = c + 16
	return
a:
	return
c:
	base.MemoryCopy(m, d, l2, l3)
	goto d
}
func Fn9710(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[69]))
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
	ag = Fn11678(m, d+D, h, C+D, h)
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
	H = 8486279
	if G == H {
		goto m
	}
	n = G
	o = H
	I = 3
n:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[70]))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[70]))))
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
	P = 8483396
	if O == P {
		goto q
	}
	r = O
	s = P
	Q = 3
r:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[70]))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[70]))))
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
	Y = Fn11678(m, d+y, k, x+y, k)
	a = m.M
	if Y != 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[69]))
		aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
		e = aa
		l = Z
		goto g
	}
	i = 1
	goto b
h:
	A = 16
	ac = Fn11678(m, d+A, e, z+A, e)
	a = m.M
	if ac != 0 {
		ad = *(*int32)(unsafe.Add(a, _consts[69]))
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
func Fn9775(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9774(m, l0, l1, c)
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
	Fn11805(m, e)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	m.G0 = b + 16
	return
c:
	Fn9774(m, l0, l1, h)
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
	g = Fn9559(m, b, 2)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if g != 0 {
		h = g
		goto c
	}
	Fn9535(m, 2, 4, b)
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
func Fn9805(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, b, h, i, j, k, l, n, o, c, p, q, r, s, t int32
	var e, u, f, v, w int32
	_ = s
	d = 0
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	i = Fn9565(m, h, 8709994, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i != -1 {
		goto c
	}
d:
	m.G0 = b + 32
	return
a:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn9806(m, b+8, 1, k, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn10002(m, o, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, _consts[71]))
	s = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c+16, q)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e&64 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	f = u - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto b
	}
	if e&128 != 0 {
		goto e
	}
	Fn9443(m, c)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	Fn11805(m, b+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto d
e:
	Fn28045(m, c)
	a = m.M
	goto b
}
func Fn9871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, H, b, I, J, e, K, t, L, N, c, f, g, O, i, u int32
	var j, k, v, w, P, l, x, y, n, z, o, p, A, B, Q, q int32
	var C, d, D, R, r, S, T, U, V, E, W, h, s, X, F, Y int32
	_ = T
	G = l2
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(G)
	Fn9872(m, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Fn9873(m, l1, b+31)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if K != 64 {
		goto d
	}
	h = e
e:
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	F = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if F&65280 != 0 {
		goto f
	}
g:
	m.G0 = b + 32
	return
a:
	return
d:
	t = 0
	L = m.G0
	m.G0 = L - 32
	N = m.G0
	if N < t {
		goto h
	}
	c = e
	f = t
i:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if g != 3 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c = O
	f = f + 24
	goto i
k:
	r = Fn9490(m, D+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = Fn9689(m, e, r+8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r))) = 115964116993
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 267
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	Fn9690(m, U)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	E = Fn9668(m, b+8)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	h = E
	goto e
h:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G0
	m.G0 = R + 32
	goto k
b:
	D = d + f
	goto c
l:
	d = 12
	goto b
m:
	D = f + 24
	goto c
n:
	if g&128 != 0 {
		goto o
	}
	y = 8
	n = int32(uint32(g) >> (uint(y) % 32))
	z = n<<2 + y
	if n == 0 {
		d = z
		goto b
	}
	o = c + 8
	p = z
	A = n
p:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if B != 0 {
		goto q
	}
	q = p
r:
	C = A - 1
	if C != 0 {
		o = o + 4
		p = q
		A = C
		goto p
	}
	d = q
	goto b
j:
	switch g + -64 {
	case 0, 1:
		goto m
	case 2:
		goto l
	default:
	}
	goto n
o:
	i = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = i<<2 + 12
	if i == 0 {
		d = u
		goto b
	}
	j = c + 12
	k = u
	v = i
s:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w != 0 {
		goto t
	}
	l = k
u:
	x = v - 1
	if x != 0 {
		j = j + 4
		k = l
		v = x
		goto s
	}
	d = l
	goto b
t:
	P = Fn9688(m, w)
	a = m.M
	l = P + k
	goto u
q:
	Q = Fn9688(m, B)
	a = m.M
	q = Q + p
	goto r
f:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
	goto g
}
func Fn10022(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, o, p, q, g, r, h, i, j, k, d, l, s int32
	var n int32
	b = *(*int32)(unsafe.Add(a, _consts[67]))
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
	n = 9357320
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	return n
b:
	if l0 != 0 {
		goto a
	}
	return 9357320
h:
	if l0 != 0 {
		goto a
	}
	return 9357320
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
	p = *(*int32)(unsafe.Add(a, _consts[72]))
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
	l = 9357320
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto f
k:
	l = 9159636
	goto l
g:
	return 9357320
}
func Fn10026(m *base.Module) int32 {
	a := m.M
	var f, e, j, g, k, l, n, o, d, b, h, p, q, r, s, t int32
	var c, u, v, i int32
	f = *(*int32)(unsafe.Add(a, _consts[67]))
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
	l = *(*int32)(unsafe.Add(a, _consts[72]))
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
	c = Fn9464(m)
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
	q = Fn9849(m, p, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return q
	}
e:
	return 0
}
func Fn10089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, i, j, k, l, n, d, o, p, q, r, b, e, s int32
	var f, t int32
	c = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if g&64 == c {
		goto e
	}
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if i&64 == 0 {
		goto g
	}
h:
	Fn10090(m, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if l&64 != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = n - 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	switch d {
	case 0:
		goto i
	case 1:
		goto c
	default:
		b = c
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if e&64 != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s - 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if f != 0 {
		goto d
	}
	if e&128 != 0 {
		goto j
	}
	Fn9443(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	return b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	goto f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	goto h
a:
	return 0
c:
	p = *(*int32)(unsafe.Add(a, _consts[33]))
	if p != 0 {
		b = c
		goto b
	}
	q = Fn11292(m, l0, l1, 25638056)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = q
	goto b
i:
	Fn11322(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = c
	goto b
j:
	Fn28045(m, l1)
	a = m.M
	return b
}
func Fn10112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, d, j, e, f, k, g, h, c, l, n, o, p int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&1 == 0 {
		goto c
	}
	b = i & -2
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 1 {
		goto d
	}
	e = b + 8
	if d == 0 {
		h = e
		goto a
	}
	f = e
e:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == l1 {
		h = f
		goto a
	}
	g = f + 4
	if uint32(g) < uint32(e+d<<2) {
		f = g
		goto e
	}
	h = g
a:
	c = d - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	l = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if uint32(c) < 4 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != c<<2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c << 1
	o = Fn9491(m, b, c<<3+8)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o | 1
b:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
d:
	Fn9443(m, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
f:
	return
}
func Fn10117(m *base.Module, l0 int32) {
	a := m.M
	var i, d, c, j, f, k, l, g, b, p, n, q, h, e, o, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = (i + 7) & -8
	c = *(*int32)(unsafe.Add(a, _consts[73]))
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
	b = Fn9490(m, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, _consts[73])) = b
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
func Fn10398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, f, o, p, c, q, r, s, d, t, g, u, h int32
	var v, w, x, e, y, i, z, j, A, B, C int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if l == 12 {
		goto d
	}
	f = b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c = l0 + p
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if q == 0 {
		goto f
	}
g:
	Fn10397(m, f, l0+o, c, l1, l0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = l0 + s
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if t == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	h = u - 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if h != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn11804(m, v)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = l0 + x
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if y == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	j = z - 1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn11804(m, A)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	return C + 56
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	f = n
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto g
a:
	return 0
}
func Fn10421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, e, h, l, n, o, c, p, d, q, f, r, s, g int32
	var i, t, u int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch k {
	case 0:
		goto d
	default:
		c = b
	case 10:
		goto e
	}
a:
	Fn11702(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = c
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if i&65280 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	return u + 28
d:
	Fn10099(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = b
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	h = e + 8
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l == 0 {
		c = h
		goto a
	}
	Fn11182(m, e, 0, l1, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = h
		goto f
	}
b:
	return 0
}
func Fn10427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, e, h, l, n, o, c, p, d, q, f, r, s, g int32
	var i, t, u int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = l0 + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	switch k {
	case 0:
		goto d
	default:
		c = b
	case 10:
		goto e
	}
a:
	Fn11704(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	d = c
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+27)))
	if q == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = l0 + s
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if i&65280 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
c:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	return u + 28
d:
	Fn10099(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	c = b
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	h = e + 8
	l = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l == 0 {
		c = h
		goto a
	}
	Fn11182(m, e, 0, l1, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = h
		goto f
	}
b:
	return 0
}
func Fn10464(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn9490(m, f&-8+24)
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
func Fn10511(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn9465(m)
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
func Fn10571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, e, f, g, o, p, c, h, q, d, r, b, i, j, s int32
	var t, u, v, w, k, x, y, z int32
	l = m.G0
	m.G0 = l - 32
	n = m.G0
	if n < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = l0 + e
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if g == 0 {
		goto d
	}
	c = f
	h = g
e:
	if h&255 == 6 {
		goto f
	}
	d = Fn11650(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if d == 0 {
		goto a
	}
	b = d
	i = d
g:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(j)+20))
	t = *(*int32)(unsafe.Add(a, uint32(s)+44))
	m.T0[t].(func(*base.Module, int32, int32, int32))(m, j, i, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	if b == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if v&64 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	k = w - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	Fn9443(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = m.G0
	m.G0 = z + 32
	return y + 28
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10105(m, e, l0)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
		c = 25638056
		h = p
		goto e
	}
b:
	return 0
f:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	b = 0
	i = q
	goto g
}
func Fn10688(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn10590(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10612(m, l0, l1)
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
	Fn9486(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10590(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10689(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9486(m, c)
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
func Fn10691(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn10616(m, l0, l1)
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
	Fn9486(m, c)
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
func Fn10702(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn10600(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10621(m, l0, l1)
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
	Fn9486(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10600(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10703(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn10601(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10622(m, l0, l1)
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
	Fn9486(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10601(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10704(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn10602(m, l0, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	return u
c:
	j = Fn10623(m, l0, l1)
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
	Fn9486(m, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn10602(m, l0, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return q
}
func Fn10767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, h, b, e, f, i, j, c, k, l, g, n, o, p int32
	var q int64
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b = l0 + h
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if e != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	if d == 0 {
		goto b
	}
d:
	c = Fn9465(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 111669149698
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 778
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	g = c
e:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 778
	*(*int32)(unsafe.Add(a, uint32(d))) = g
b:
	Fn10763(m, l0, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn10491(m, l0, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
c:
	if d == 0 {
		goto b
	}
	if e != 10 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	g = j
	goto e
a:
	return 0
}
func Fn10873(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10870(m, c, f, d, l1, l0)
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
	Fn10436(m, b, g, l1, l0)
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
	Fn10436(m, b, 0, l1, l0)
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
func Fn10922(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn11872(m, 8, 8783958, 0)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn10731(m, b, f, 2, l1, l0)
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
	Fn11804(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	return z + 28
b:
	Fn10613(m, g, h, 2, l1, l0)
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
func Fn11018(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn10105(m, f, l0)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = 25638056
		goto b
	}
p:
	return 0
l:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = Fn11519(m, E)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[69]))
	if F != 0 {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+192))
	h = H
	goto m
k:
	C = *(*int32)(unsafe.Add(a, _consts[69]))
	D = *(*int32)(unsafe.Add(a, uint32(C)+16))
	b = D
	goto a
j:
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	B = *(*int32)(unsafe.Add(a, uint32(A)+184))
	b = B
	goto a
i:
	y = *(*int32)(unsafe.Add(a, _consts[69]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+120))
	b = z
	goto a
h:
	w = *(*int32)(unsafe.Add(a, _consts[69]))
	x = *(*int32)(unsafe.Add(a, uint32(w)+180))
	b = x
	goto a
g:
	u = *(*int32)(unsafe.Add(a, _consts[69]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+176))
	b = v
	goto a
f:
	s = *(*int32)(unsafe.Add(a, _consts[69]))
	t = *(*int32)(unsafe.Add(a, uint32(s)+172))
	b = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, _consts[69]))
	r = *(*int32)(unsafe.Add(a, uint32(q)+168))
	b = r
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(g)+188))
	b = G
	goto a
n:
	c = Fn9465(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 51539607552
	*(*int64)(unsafe.Add(a, uint32(c))) = 94489280513
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(K)
	O = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = O
	L = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	i = 262
	j = c
	goto o
}
func Fn11061(m *base.Module, l0 int32, l1 int32) int32 {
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
	s = *(*int32)(unsafe.Add(a, _consts[78]))
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	if uint32(s-d) < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = d + c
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
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+16))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = *(*int32)(unsafe.Add(a, uint32(o+q*24)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = h
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	t = Fn10060(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		b = t
		j = 262144
		goto d
	}
	return 0
}
func Fn11251(m *base.Module, l0 int32) int32 {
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
	P = Fn11251(m, O)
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
func Fn11265(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, d, h, i, e int32
	f = m.G0
	c = f - 16
	m.G0 = c
	b = Fn9502(m, 44)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	e = 0
d:
	m.G0 = c + 16
	return e
a:
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1104
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23161624
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -8589934584
	*(*int64)(unsafe.Add(a, uint32(b))) = 30064771073
	if 9 <= uint32(l0) {
		goto e
	}
	d = 8
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	e = b
	goto d
g:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 103079215128
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	Fn9438(m, 1, 9229820, c)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	Fn9443(m, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto c
e:
	if 33554432 < uint32(l0) {
		goto g
	}
	d = int32(2) << (uint(base.I32_clz(l0-1)^31) % 32)
	goto f
}
func Fn11280(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, d, h, n, o, r, s, t, u, i, j, p, b, f, v int32
	var w, x, e, y, z, A, g, q, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if l == 0 {
		k = c
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		h = 24
		n = l * h
		o = n - h
		r = base.I32_div_u_s(o, h)
		if r&1 != 0 {
			j = c
			p = d
		} else {
			s = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
			if s != 12 {
				i = c
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(d)))
				u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
				if u != 0 {
					i = c
				} else {
					i = c - 1
				}
			}
			j = i
			p = d + 24
		}
		if uint32(o) < 24 {
			k = j
		} else {
			b = p
			f = j
			for {
				v = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
				if v != 12 {
					e = f
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(b)))
					x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
					if x != 0 {
						e = f
					} else {
						e = f - 1
					}
				}
				y = int32(*(*uint8)(unsafe.Add(a, uint32(b+32))))
				if y != 12 {
					g = e
				} else {
					z = *(*int32)(unsafe.Add(a, uint32(b+24)))
					A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
					if A != 0 {
						g = e
					} else {
						g = e - 1
					}
				}
				q = b + 48
				if q != d+n {
					b = q
					f = g
					continue
				}
				break
				break
			}
			k = g
		}
	}
	return k
}
func Fn11290(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, d, f, g, l, n, o, h, c, p, i, q, r, j, s int32
	var k int32
	e = *(*int32)(unsafe.Add(a, _consts[80]))
	if e == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[81]))
		d = 12
		f = e * d
		g = f - d
		l = base.I32_div_u_s(g, d)
		if l&1 == 0 {
			n = *(*int32)(unsafe.Add(a, uint32(b)))
			if n != l0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b)+4))
				if o != l1 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
				}
			}
			h = b + 12
		} else {
			h = b
		}
		if uint32(g) < 12 {
		} else {
			c = h
			for {
				p = *(*int32)(unsafe.Add(a, uint32(c)))
				if p != l0 {
				} else {
					i = c + 4
					q = *(*int32)(unsafe.Add(a, uint32(i)))
					if q != l1 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(i))) = l2
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c+12)))
				if r != l0 {
				} else {
					j = c + 16
					s = *(*int32)(unsafe.Add(a, uint32(j)))
					if s != l1 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(j))) = l2
					}
				}
				k = c + 24
				if k != b+f {
					c = k
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn11430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d, e, c, j, k, l, n, o, p, q, r, f int32
	var s, t, u, v, w int32
	_, _, _, _ = l, q, t, v
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 1 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if h != 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = i
d:
	c = e + 16
	j = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if j == 1 {
		goto e
	}
	o = Fn28022(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[71]))
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
a:
	m.G0 = b + 16
	return
f:
	f = *(*int32)(unsafe.Add(a, _consts[71]))
	s = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if s == 1 {
		goto g
	}
	v = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 8782457, 8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto f
	}
	e = d
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = *(*int32)(unsafe.Add(a, _consts[83]))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, 9140592, b)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		goto a
	}
b:
	return
g:
	t = m.T0[f].(func(*base.Module, int32, int32) int32)(m, 9140896, 15)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn10039(m, l, g, n, b+16, c, c, c, c)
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
	r = *(*int32)(unsafe.Add(a, _consts[33]))
	if r != 0 {
		f = c
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	i = 0
	t = Fn10008(m, i, i, 8586980, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = c
d:
	Fn11805(m, b+16)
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
func Fn11578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, b, j, d, k, l, c, e, n, f int32
	g = *(*int32)(unsafe.Add(a, _consts[84]))
	if g != 0 {
		goto a
	}
	b = 25639048
b:
	*(*int64)(unsafe.Add(a, uint32(b))) = 1125899906842625
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if l1 != 0 {
		goto c
	}
	d = 8486277
d:
	k = Fn11788(m, 9274008, 1, l2+16, j, d, 5)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25642976
	return b
a:
	h = Fn9498(m, 1, 92)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		b = h
		goto b
	}
e:
	return 0
c:
	d = 8481856
	goto d
f:
	f = 8547
	goto g
}
func Fn11601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, j, b, e, k, f, l, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if d != 0 {
		goto b
	}
c:
	i = 0
d:
	return i
b:
	j = *(*int32)(unsafe.Add(a, uint32(c)+104))
	b = j
	e = d * 24
e:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if k != 0 {
		goto f
	}
a:
	g = 24
	h = e - g
	if h != 0 {
		b = b + g
		e = h
		goto e
	}
	goto c
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == l1-l0 {
		i = f
		goto d
	}
	goto a
	goto a
}
func Fn11603(m *base.Module, l0 int32, l1 int32) {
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
	Fn10112(m, C+24, d)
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
	Fn11215(m, q)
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
	Fn11804(m, b)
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
func Fn11718(m *base.Module, l0 int32) int32 {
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
	b = Fn9490(m, c&-8+24)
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
	o = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[85])))
	l = o
	goto f
c:
	return 0
d:
	base.MemoryCopy(m, b+16, f, c)
	goto e
}
func Fn11745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	s = Fn9492(m, c, d, j)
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
	n = Fn9490(m, i)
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
	k = Fn9502(m, i)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		b = k
		goto j
	}
a:
	return 0
c:
	q = Fn9506(m, c, d, j)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = q
	goto d
}
func Fn11752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	var a, b, c, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, x, y int32
	a = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	b = m.ExcPending
	if b != 0 {
		goto a
	}
	if a <= 0 {
		goto d
	}
	i = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l2, l1)
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i <= 0 {
		goto e
	}
	m.T0[l5].(func(*base.Module, int32, int32))(m, l0, l1)
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n <= 0 {
		goto b
	}
	m.T0[l5].(func(*base.Module, int32, int32))(m, l1, l2)
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	q = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l2, l3)
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q <= 0 {
		goto c
	}
	m.T0[l5].(func(*base.Module, int32, int32))(m, l2, l3)
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t <= 0 {
		goto c
	}
	m.T0[l5].(func(*base.Module, int32, int32))(m, l1, l2)
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w <= 0 {
		goto c
	}
	m.T0[l5].(func(*base.Module, int32, int32))(m, l0, l1)
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	return
a:
	return
d:
	c = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if c <= 0 {
		goto b
	}
	m.T0[l5].(func(*base.Module, int32, int32))(m, l1, l2)
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	if f <= 0 {
		goto b
	}
	m.T0[l5].(func(*base.Module, int32, int32))(m, l0, l1)
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	goto b
e:
	m.T0[l5].(func(*base.Module, int32, int32))(m, l0, l2)
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11954(m *base.Module, l0 int32, l1 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn8929(m, 0, 2, 8571758, b)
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
	Fn9528(m)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
b:
	return
}
func Fn11996(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, e, c, d, j, k, l, n, o, p, q, r int32
	var s int32
	_, _ = o, r
	f = m.G0
	b = f - 32
	m.G0 = b
	g = Fn11959(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if g == 0 {
		goto c
	}
	i = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if i&1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[88]))
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[65]))
	o = Fn27967(m, n, 9315432, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 32
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	q = *(*int32)(unsafe.Add(a, _consts[65]))
	r = Fn27967(m, q, 9315432, b+16)
	a = m.M
	s = m.ExcPending
	if s == 0 {
		goto b
	}
a:
	return
d:
	c = Fn28022(m, l0)
	a = m.M
	d = Fn28044(m, c+2)
	a = m.M
	if c != 0 {
		goto e
	}
f:
	j = 10
	*(*uint16)(unsafe.Add(a, uint32(c+d))) = uint16(j)
	k = Fn11966(m, e, 7, d, c+1)
	a = m.M
	Fn28045(m, d)
	a = m.M
	if 0 <= k {
		goto b
	}
	Fn8950(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto b
e:
	base.MemoryCopy(m, d, l0, c)
	goto f
}
func Fn11999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, t, b, l, n, g, u, h, o, i, j, v, p, w, q, d int32
	var c, x, f, y, z, A, B, k, r, C, D, E, F, G, H, s int32
	var I, J, K, L, N int32
	_, _, _, _, _ = C, E, H, I, K
	e = 0
	t = m.G0
	b = t - 176
	m.G0 = b
	l = -1
	Fn27800(m)
	a = m.M
	n = Fn28014(m, l0, 61)
	a = m.M
	if l0 == n {
		goto e
	}
	g = n - l0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	if u != 0 {
		d = e
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[89]))
	if h == 0 {
		d = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		d = e
		goto b
	}
	i = o
	j = h + 4
f:
	v = Fn28025(m, l0, i, g)
	a = m.M
	if v == 0 {
		goto g
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q != 0 {
		i = q
		j = j + 4
		goto f
	}
	d = e
b:
	c = d
i:
	if c == 0 {
		k = l
		goto c
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if x == 0 {
		k = l
		goto c
	}
	f = Fn12042(m, c, l1|4, 0)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if f < 0 {
		goto j
	}
	z = Fn12044(m, f, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z != 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B&61440 != 4096 {
		goto d
	}
	k = f
c:
	m.G0 = b + 176
	return k
d:
	H = Fn12030(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	s = *(*int32)(unsafe.Add(a, _consts[65]))
	I = Fn27967(m, s, 9316395, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn27955(m, s)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Fn11862(m)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	r = *(*int32)(unsafe.Add(a, _consts[65]))
	C = Fn27967(m, r, 9311797, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn27955(m, r)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn11862(m)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 0
	goto i
k:
	d = p + 1
	goto b
g:
	p = i + g
	w = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if w == 61 {
		goto k
	}
	goto h
a:
	return 0
}
func Fn12023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var s, j, k, l, t, d, b, n, u, v, w, e, f, x, g, o int32
	var p, q, y, h, r, i, c int32
	if l0 < 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	if s <= l0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, _consts[91]))
	if j == 0 {
		goto h
	}
	k = j + l0*20
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 <= l {
		d = l
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if t != 1 {
		d = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8
	d = -1
c:
	b = d
b:
	if b < 0 {
		c = -1
		goto a
	}
	n = 57
	u = *(*int32)(unsafe.Add(a, _consts[92]))
	if u <= b {
		i = n
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[93]))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+b*12))))
	if w != 1 {
		i = n
		goto d
	}
	if l1 == 2147483647 {
		goto i
	}
	g = 0
	if l1 != 6 {
		c = g
		goto a
	}
	if l2 != 1 {
		c = g
		goto a
	}
	o = g
	p = 3
j:
	q = 0
	if l3 == q {
		h = q
		goto e
	}
	if uint32(l4) < 4 {
		h = 0
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = y
e:
	r = m.Gophper.Sock_setopt(m, b, p, h)
	a = m.M
	if r == 0 {
		c = o
		goto a
	}
	i = r
d:
	*(*int32)(unsafe.Add(a, _consts[6])) = i
	c = -1
a:
	return c
f:
	b = l0
	goto b
g:
	b = l0
	goto b
h:
	b = l0
	goto b
i:
	e = 0
	f = l2 - 2
	if 7 < uint32(f) {
		c = e
		goto a
	}
	if int32(base.Ui32(int32(241))>>(uint(f)%32))&1 == 0 {
		c = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))))
	o = e
	p = x
	goto j
}
func Fn12069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, h, A, l, n, o, B, i, b, c, p, C, q, r, s, D int32
	var e, t, u, v, E, f, g, F, w, j, x, k, y, G, H, d int32
	_ = C
	z = m.G0
	h = z - 16
	m.G0 = h
	if l0 < 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[90]))
	if A <= l0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[91]))
	if l == 0 {
		goto i
	}
	n = l + l0*20
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 <= o {
		i = o
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if B != 1 {
		i = l0
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8
	i = -1
e:
	b = i
d:
	if b < 0 {
		goto j
	}
	c = 0
	p = *(*int32)(unsafe.Add(a, _consts[90]))
	C = base.B2i32(b < c)
	if b < c {
		goto f
	}
	if p <= b {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, _consts[91]))
	if q == 0 {
		goto k
	}
	r = q + b*20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 <= s {
		e = s
		goto c
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if D != 1 {
		e = b
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8
	g = 0
l:
	if g == 0 {
		goto m
	}
	F = Fn28022(m, g)
	a = m.M
	w = m.Gophper.File_lock(m, b, g, F, l1)
	a = m.M
	if w != 0 {
		goto n
	}
	j = 0
	if 1023 < uint32(b) {
		d = j
		goto a
	}
	x = int32(1) << (uint(b&7) % 32)
	k = int32(uint32(b) >> 3)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))))
	if l1&8 != 0 {
		goto o
	}
	H = int32(int64(x) | int64(y))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))) = uint8(H)
	d = j
a:
	m.G0 = h + 16
	return d
g:
	b = l0
	goto d
h:
	b = l0
	goto d
i:
	b = l0
	goto d
j:
	d = -1
	goto a
b:
	g = f
	goto l
c:
	if p <= e {
		f = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[91]))
	if t == 0 {
		f = c
		goto b
	}
	u = t + e*20
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if v == 0 {
		f = c
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = E
	f = v
	goto b
f:
	if b < c {
		f = c
		goto b
	}
	e = b
	goto c
k:
	e = b
	goto c
m:
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	d = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, _consts[6])) = w
	d = -1
	goto a
o:
	G = y & int32(int64(x)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[95]))) = uint8(G)
	d = j
	goto a
}
func Fn12096(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, d, i, j, e, k, l, n, o, c, p, q, r, s int32
	var f int32
	var t int64
	g = m.G0
	b = g - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	if h == 0 {
		goto b
	}
c:
	j = Fn28022(m, l1)
	a = m.M
	e = Fn11258(m, 25696792, l1, j)
	a = m.M
	if e != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 8784536
	l = Fn9520(m, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn12097(m, b+4, l, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	c = Fn9519(m, 1, 20)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	Fn9611(m, c, b, 0, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	Fn11299(m, 25696792, l1, r, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = c
e:
	t = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 32
	return
b:
	d = 1
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(d)
	Fn11260(m, 25696792, 8, 0, d)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto c
	}
a:
	return
d:
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	f = k
	goto e
}
func Fn12108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, v, b, k, w, d, l, x, n, g, y, z, A, c, B, o int32
	var C, h, i, p, q, r, e, s, f, t, D, E, u, F int32
	j = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[97]))
	if k == j {
		g = j
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[98]))
	d = w
	l = k
d:
	x = *(*int32)(unsafe.Add(a, uint32(d+68)))
	if x == l0 {
		g = d
		goto c
	}
	n = l - 1
	if n != 0 {
		d = d + 176
		l = n
		goto d
	}
	g = 0
c:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if y != 2 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if z&1 != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	if A&8 != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto e
	}
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + u
	*(*int32)(unsafe.Add(a, uint32(b))) = D + u
	Fn11874(m, 1, 8689823, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return 0
e:
	if l0 == c {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B&1 != 0 {
		goto h
	}
	r = c
i:
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	s = base.B2i32(e == l0)
	if e == l0 {
		f = s
		goto b
	}
	if e != 0 {
		r = e
		goto i
	}
	f = s
b:
	t = f
j:
	if t != 0 {
		goto a
	}
	goto f
h:
	o = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if o == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+288))
	h = C
	i = o - 1
l:
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	q = base.B2i32(p == l0)
	if p == l0 {
		f = q
		goto b
	}
	if i != 0 {
		h = h + 4
		i = i - 1
		goto l
	}
	f = q
	goto b
k:
	t = 0
	goto j
g:
	return 0
}
func Fn12386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, c, l, n, d, b, e, o, f, g, h, p, q, r, i int32
	if l0 == 0 {
		goto c
	}
	Fn12380(m, l0)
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
	h = Fn12411(m, l0, l1)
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
	Fn12222(m, d, 0)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+364)) = 0
h:
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = 8834
	goto j
f:
	q = Fn12383(m, l0, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = q
	goto g
}
func Fn12455(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, e, s, c, d, t, f, g int32
	var h, i int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn12501(m, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch n - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e != 0 {
		c = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = s
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto a
	}
	g = 65535
	h = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(g) <= uint32(h) {
		goto i
	}
	i = h
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(i)
a:
	return
c:
	return
d:
	Fn12391(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	c = r
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+44))
	c = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	goto h
i:
	i = g
	goto j
}
func Fn12458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, e, s, c, d, t, f, g int32
	var h, i int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn12495(m, j, l1, l2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch n - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e != 0 {
		c = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = s
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto a
	}
	g = 65535
	h = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(g) <= uint32(h) {
		goto i
	}
	i = h
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(i)
a:
	return
c:
	return
d:
	Fn12391(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	c = r
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+44))
	c = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	goto h
i:
	i = g
	goto j
}
func Fn12459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, e, s, c, d, t, f, g int32
	var h, i int32
	if l0 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = Fn12504(m, j, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if b == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	switch n - 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e != 0 {
		c = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = s
b:
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if f == 0 {
		goto a
	}
	g = 65535
	h = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if uint32(g) <= uint32(h) {
		goto i
	}
	i = h
j:
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(i)
a:
	return
c:
	return
d:
	Fn12391(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	return
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	c = r
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(o)+44))
	c = p
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	goto h
i:
	i = g
	goto j
}
func Fn12493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, e, f, i, j, k, l, d, n, o, p, q, r int32
	var c int64
	if l1 != 0 {
		goto c
	}
d:
	return 0
c:
	g = *(*int32)(unsafe.Add(a, _consts[99]))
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
	i = Fn12225(m, f, l1, -1)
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
	Fn12481(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
b:
	k = Fn12689(m, l1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = k
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	n = *(*int32)(unsafe.Add(a, _consts[100]))
	if n == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, _consts[101]))
	if o == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, _consts[101]))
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
func Fn12569(m *base.Module, l0 int32, l1 int32) int32 {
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
									i = int32(*(*uint8)(unsafe.Add(d, uint32(h)+uint32(_consts[102]))))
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
											j = int32(*(*uint8)(unsafe.Add(d, uint32(b)+uint32(_consts[103]))))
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
func Fn12619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn12617(m, l3, l2, b+12)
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
	u = Fn12600(m, l0, t, 513, 2, l2, e, e, e, 9325371, b)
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
	Fn12269(m, c, c, c, 23, c)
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
	Fn12269(m, h, p, q, 23, h)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12391(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn12700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, f, g, h, l, n, b, i, o, c, p, q, j, r, k int32
	e = 0
	if l0 == e {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = Fn28022(m, l1)
	a = m.M
	if d <= 0 {
		goto c
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 0 {
		goto a
	}
	g = 0
	if g < d {
		goto d
	}
	h = g
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[104]))))
	b = l0
	i = f
f:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(i&255)+uint32(_consts[104]))))
	if o != n {
		goto b
	}
	if b == l1 {
		goto g
	}
	c = 0
h:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b+c))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[104]))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+c))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[104]))))
	if q != r {
		goto b
	}
	if c == h-1 {
		goto i
	}
	if j != 0 {
		c = c + 1
		goto h
	}
	return b
a:
	return e
c:
	return l0
d:
	h = d
	goto e
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if k != 0 {
		b = b + 1
		i = k
		goto f
	}
	goto a
g:
	return b
i:
	return b
}
func Fn12763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, j, B, k, l, al, am, C, an, D, E, F, G, H, b, d int32
	var n, ao, o, I, p, q, ap, aq, J, ar, K, L, N, O, r, P int32
	var s, t, as, at, Q, au, R, S, T, U, f, u, V, v, w, av int32
	var aw, W, ax, X, Y, Z, aa, i, ay, az, x, ab, y, z, aA, aB int32
	var ac, aC, ad, ae, af, ag, ah, e, c, ai, A, aj, ak, g int32
	h = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = 8995615
	if j != B {
		goto c
	}
d:
	F = 0
e:
	G = F
f:
	if G != 0 {
		g = h
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if H == 0 {
		g = h
		goto b
	}
	b = H
	d = h
	n = h
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ao != 0 {
		e = d
		c = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = 8480112
	if o != I {
		goto h
	}
i:
	N = 0
j:
	O = N
k:
	if O == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = 8460466
	if r != P {
		goto m
	}
n:
	T = 0
o:
	U = T
p:
	if U != 0 {
		goto q
	}
	f = b
r:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	V = 8426702
	if u != V {
		goto s
	}
t:
	Z = 0
u:
	aa = Z
v:
	if aa != 0 {
		e = d
		c = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i == 0 {
		e = d
		c = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if ay != 3 {
		e = d
		c = f
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if az != 0 {
		e = d
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ab = 8816243
	if x != ab {
		goto w
	}
x:
	af = 0
y:
	ag = af
z:
	if ag != 0 {
		goto A
	}
	ah = 1
B:
	e = ah
	c = f
a:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ai != 0 {
		b = ai
		d = e
		n = c
		goto g
	}
	A = 0
	if e == A {
		g = A
		goto b
	}
	if c == 0 {
		g = A
		goto b
	}
	aj = 1
	ak = c
C:
	*(*int32)(unsafe.Add(a, uint32(l1))) = aj
	g = ak
b:
	return g
c:
	if j == 0 {
		goto D
	}
	k = j
	l = B
E:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[104]))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[104]))))
	D = am - an
	if D != 0 {
		F = D
		goto e
	}
	E = 1
	if C != 0 {
		k = k + E
		l = l + E
		goto E
	}
	goto d
D:
	G = -1
	goto f
h:
	if o == 0 {
		goto F
	}
	p = o
	q = I
G:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[104]))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[104]))))
	K = aq - ar
	if K != 0 {
		N = K
		goto j
	}
	L = 1
	if J != 0 {
		p = p + L
		q = q + L
		goto G
	}
	goto i
F:
	O = -1
	goto k
l:
	aj = 0
	ak = b
	goto C
m:
	if r == 0 {
		goto H
	}
	s = r
	t = P
I:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[104]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[104]))))
	R = at - au
	if R != 0 {
		T = R
		goto o
	}
	S = 1
	if Q != 0 {
		s = s + S
		t = t + S
		goto I
	}
	goto n
H:
	U = -1
	goto p
q:
	f = n
	goto r
s:
	if u == 0 {
		goto J
	}
	v = u
	w = V
K:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[104]))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[104]))))
	X = aw - ax
	if X != 0 {
		Z = X
		goto u
	}
	Y = 1
	if W != 0 {
		v = v + Y
		w = w + Y
		goto K
	}
	goto t
J:
	aa = -1
	goto v
w:
	if x == 0 {
		goto L
	}
	y = x
	z = ab
M:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[104]))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[104]))))
	ad = aB - aC
	if ad != 0 {
		af = ad
		goto y
	}
	ae = 1
	if ac != 0 {
		y = y + ae
		z = z + ae
		goto M
	}
	goto x
L:
	ag = -1
	goto z
A:
	ah = d
	goto B
}
func Fn12838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, c, g, e, n, h, o, i, j, f, p, k, l, b int32
	d = 0
	c = -1
	if l0 == d {
		b = c
		goto a
	}
	if l1|l2 == 0 {
		b = c
		goto a
	}
	if l1 != 0 {
		goto d
	}
e:
	if l2 != 0 {
		goto f
	}
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+36))
	if e == 0 {
		goto b
	}
	if l1 != 0 {
		goto h
	}
i:
	h = 0
	if l2 == h {
		b = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	return 0
a:
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto g
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if i == 0 {
		b = c
		goto a
	}
	if l2 == 0 {
		f = d
		goto c
	}
	j = Fn12532(m, i, 0)
	a = m.M
	if j <= 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	f = d
c:
	if l1 != 0 {
		goto k
	}
l:
	b = f
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	goto i
j:
	f = -1
	goto c
k:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	k = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if k == 0 {
		b = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if l == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	goto l
}
func Fn12874(m *base.Module, l0 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Fn12269(m, e, e, e, 14, e)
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
	Fn12269(m, c, c, c, 14, c)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return -1
}
func Fn13022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, e, s, h, i, c, t, f, g int32
	var d, u, v, j, w, x, y, z int32
	_ = l
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	l = Fn13005(m, b+28, l2, l3)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn12689(m, 9297417)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn12703(m, o, l4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = Fn12703(m, q, 9344683)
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
	Fn13013(m, l0, g, l1, 2, d, d, d, e, b)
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
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[w].(func(*base.Module, int32))(m, j)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto m
n:
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[y].(func(*base.Module, int32))(m, e)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn13046(m *base.Module, l0 int32, l1 int32) int32 {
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
	u = Fn13046(m, l0, O)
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
	t = Fn13046(m, l0, L)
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
	B = Fn13046(m, l0, W)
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
	A = Fn13046(m, l0, U)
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
func Fn13112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u int32
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[99]))
	b = m.T0[c].(func(*base.Module, int32) int32)(m, 28)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int64)(unsafe.Add(a, uint32(b))) = 25
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(a, uint32(j)+16))
	l = Fn13035(m, k+48, 10, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if 0 <= l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, p, q, r, 16, 0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[t].(func(*base.Module, int32))(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	return 0
b:
	return 0
a:
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12269(m, f, g, h, 16, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
d:
	return b
}
func Fn13119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v int32
	var c int64
	d = *(*int32)(unsafe.Add(a, _consts[99]))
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
	n = Fn13035(m, l+48, 10, b)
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
	Fn12269(m, q, r, s, 16, 0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[9]))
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
	Fn12269(m, g, h, i, 16, 0)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return 0
c:
	return b
}
func Fn13173(m *base.Module, l0 int32) int32 {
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
	o = Fn28022(m, a)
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
	q = Fn12688(m, a, d-l0-b)
	e = m.M
	r = m.ExcPending
	if r == 0 {
		goto j
	}
	return 0
}
func Fn13302(m *base.Module, l0 int32, l1 int32) {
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
	Fn13267(m, l0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, b+32)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8592135
	Fn13230(m, l0, 23, 9315432, b)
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
func Fn13307(m *base.Module, l0 int32, l1 int32) {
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
	Fn13262(m, l0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, b+32)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8592135
	Fn13230(m, l0, 23, 9315432, b)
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
func Fn13308(m *base.Module, l0 int32, l1 int32) {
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
	Fn13262(m, l0, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8814681
	Fn13230(m, l0, 11, 9315432, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	m.G0 = b + 48
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8503873
	Fn13230(m, l0, 12, 9315432, b+32)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto a
	}
b:
	return
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8592135
	Fn13230(m, l0, 23, 9315432, b)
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
func Fn13333(m *base.Module, l0 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[9]))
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
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[t].(func(*base.Module, int32))(m, j)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto h
	}
c:
	return
i:
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	m.T0[v].(func(*base.Module, int32))(m, k)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn13357(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, d, e, f, g, k, l, b, n, h, i, o, p, q, r, c int32
	j = int32(*(*uint8)(unsafe.Add(a, _consts[106])))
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
	i = Fn13355(m, l0, 15)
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
	f = 8990
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	g = f
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 8991
	goto g
a:
	return 0
h:
	return -4
}
func Fn13692(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, f, g, h, i, d, j, k, l, n, o int32
	c = 0
	if l0 == c {
		goto b
	}
	a = c
c:
	e = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[107]))))
	if l0 != e {
		goto d
	}
	j = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[108])))
	return j
b:
	return 0
a:
	return l0 | 16777216
e:
	o = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[109])))
	return o
f:
	n = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[110])))
	return n
g:
	l = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[111])))
	return l
h:
	k = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[112])))
	return k
d:
	f = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[113]))))
	if f == l0 {
		goto e
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[114]))))
	if g == l0 {
		goto f
	}
	h = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[115]))))
	if h == l0 {
		goto g
	}
	i = int32(*(*uint16)(unsafe.Add(b, uint32(a)+uint32(_consts[116]))))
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
func Fn13781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, g, h, i, j, k, l, n, o, p, q, r, e, s, t, f int32
	var b, u, v, w, x, y, c int32
	var z, A int64
	*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+2492))
	h = Fn15949(m, l1, base.I64_extend_i32_u(l3), 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto b
	}
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	j = Fn15949(m, l1, z, 2)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		goto b
	}
	A = int64(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	l = Fn15949(m, l1, A, 2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = Fn15951(m, l1, l0+2454, 6)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o == 0 {
		goto b
	}
	q = Fn15938(m, l1, 2)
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
	u = Fn15935(m, l1, b, l4)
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
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8983902, 663, 8616621)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Fn13798(m, l0, 80, 786691)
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
	s = Fn15934(m, l1, e, 0)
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
func Fn13893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn13848(m, l0, l1)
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
	n = Fn15949(m, l1, 12, 2)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		goto b
	}
	p = Fn15938(m, l1, 2)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto b
	}
	r = Fn15938(m, l1, 1)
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
	t = Fn28022(m, f)
	a = m.M
	u = Fn15951(m, l1, f, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto b
	}
	w = Fn15939(m, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w == 0 {
		goto b
	}
	y = Fn15939(m, l1)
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
	Fn15026(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Fn15027(m, 8976935, 177, 8626018)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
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
func Fn13910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = Fn13848(m, l0, l1)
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
	k = Fn15949(m, l1, 44, 2)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto c
	}
	n = Fn15938(m, l1, 2)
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
	r = Fn15952(m, l1, p, q, 2)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r == 0 {
		goto c
	}
	t = Fn15939(m, l1)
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
	Fn15026(m)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn15027(m, 8976935, 969, 8843149)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	b = 0
	Fn13998(m, l0, 80, 786691, b, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = b
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+2240))
	Fn15908(m, y, 8976935, 975)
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
func Fn14033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn15934(m, l1, k, f+k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		d = e
		goto b
	}
	s = Fn15948(m, l1)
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
	n = Fn15949(m, l1, 1, i)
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
func Fn14064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, e, i, j, f, k, l, g, d, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, c int32
	h = m.G0
	b = h - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 254
	if l1 == 0 {
		goto d
	}
	g = l1
e:
	d = 0
	n = Fn13423(m, l0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n == 0 {
		c = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	q = Fn13425(m, l0, b+12, 4)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		c = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	t = Fn13425(m, l0, g, s)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t == 0 {
		c = d
		goto b
	}
	if l3 != 0 {
		goto f
	}
c:
	c = 1
b:
	m.G0 = b + 96
	return c
d:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	i = Fn13426(m, l0, e)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i == 0 {
		c = e
		goto b
	}
	f = b + 16
	k = Fn13597(m, l0, f, 64, b+92)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		c = e
		goto b
	}
	g = f
	goto e
a:
	return 0
f:
	v = Fn13425(m, l0, l3, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if v == 0 {
		c = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	A = Fn13425(m, l0, y, z+4)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		c = d
		goto b
	}
	goto c
	goto c
}
func Fn14088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn15949(m, l2, z, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if h == 0 {
		goto c
	}
	n = Fn16166(m, l1, b+12)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = Fn15952(m, l2, p, n, 3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, x, 8979249, 4677)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4663, 8411439)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	f = 0
	Fn13998(m, l0, 80, 786691, f, f)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = e
	goto b
d:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8979249, 4672, 8411439)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = 0
	Fn13998(m, l0, 80, 786691, c, c)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn15908(m, v, 8979249, 4673)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = c
	goto b
}
func Fn14249(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = Fn15168(m, l1, 9203405)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		e = f
		goto c
	}
	p = Fn14246(m, b+12, l1)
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
	r = Fn14159(m, g, 23330696, b+8)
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
	j = Fn14241(m, 911, 16, i)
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
	Fn14151(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn14193(m, g, 23330696)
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
func Fn14363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, i, d, j, e, k, l, n, f int32
	var o, p int64
	b = Fn15906(m, 8, 8981483, 111)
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
	c = Fn15906(m, 16, 8979752, 35)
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
	d = Fn15906(m, 16, 8981483, 119)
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
	Fn15908(m, b, 8981483, 116)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	return 0
g:
	Fn14500(m, e)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15908(m, b, 8981483, 121)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
}
func Fn14370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = Fn12026(m, g, l1, l2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h & -16
	e = 1
	if uint32(e) < uint32(b+e) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[6]))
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
func Fn14458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, z, c, A, B, C, D, E, F, G, o, H, I, J, p, K int32
	var L, N, O, P, Q, q, b, r, R, s, g, S, d, t, e, h int32
	var i, u, v, T, U, j, k, l, w, V, W, n, X, Y, x, y int32
	f = 0
	Fn14384(m, l4)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	c = Fn14386(m, l4)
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
	D = Fn14480(m, c, l1, l2, l4)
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
	I = Fn14396(m, 0, l0, c, l3, l4)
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
	P = Fn14447(m, l0, l0, l3)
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
	B = Fn14490(m, c, l1, l4)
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
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8987085, 22, 8879638)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	o = 0
	Fn15028(m, 3, 524550, o, o)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto c
j:
	N = Fn14450(m, l0, l0, l3)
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
func Fn14461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, bi, b, k, l, n, bj, ai, bk, o, d, aj, ak, al, p, am int32
	var an, q, r, ao, ap, s, t, aq, u, v, ar, w, x, as, at, au int32
	var av, aw, ax, ay, az, bl, y, aA, aB, z, aC, A, B, aD, C, D int32
	var aE, E, F, aF, aG, e, G, H, I, bm, aH, bn, J, f, aI, aJ int32
	var aK, K, aL, aM, L, N, aN, aO, O, P, aP, Q, R, aQ, S, T int32
	var aR, aS, aT, aU, aV, aW, aX, aY, bo, U, aZ, a0, V, a1, W, X int32
	var a2, Y, Z, a3, aa, ab, a4, a5, g, ac, bp, bq, a6, br, ad, bs int32
	var bt, bu, bv, ae, a7, a8, af, h, bw, c, a9, ba, bb, bx, by, ag int32
	var ah, bc, bd, be, bf, bg, i, j, bz, bA int32
	if l0 == l1 {
		goto h
	}
	bh = Fn14411(m, l0, l1)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	if bh == 0 {
		return 0
	}
h:
	if 0 < l2 {
		goto i
	}
j:
	return 1
a:
	return 0
i:
	b = l2
k:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	n = l - 1
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if bj&4 != 0 {
		goto l
	}
	if l == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l3)))
	y = *(*int32)(unsafe.Add(a, uint32(bl+n<<2)))
	aA = 0
	aB = 16
	z = int32(uint32(y) >> (uint(aB) % 32))
	if z != 0 {
		goto n
	}
	aC = aA
o:
	if z != 0 {
		goto p
	}
	A = y
q:
	B = int32(uint32(A) >> 8)
	if B != 0 {
		goto r
	}
	aD = 0
s:
	if B != 0 {
		goto t
	}
	C = A
u:
	D = int32(uint32(C) >> 4)
	if D != 0 {
		goto v
	}
	aE = 0
w:
	if D != 0 {
		goto x
	}
	E = C
y:
	F = int32(uint32(E) >> 2)
	if F != 0 {
		goto z
	}
	aF = 0
A:
	if F != 0 {
		goto B
	}
	aG = E
C:
	e = n<<5 | base.B2i32(y != aA) | aC | aD | aE | aF + base.B2i32(1 < uint32(aG))
d:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = H - 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if bm&4 != 0 {
		goto D
	}
	if H == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = *(*int32)(unsafe.Add(a, uint32(bo+I<<2)))
	aZ = 0
	a0 = 16
	V = int32(uint32(U) >> (uint(a0) % 32))
	if V != 0 {
		goto F
	}
	a1 = aZ
G:
	if V != 0 {
		goto H
	}
	W = U
I:
	X = int32(uint32(W) >> 8)
	if X != 0 {
		goto J
	}
	a2 = 0
K:
	if X != 0 {
		goto L
	}
	Y = W
M:
	Z = int32(uint32(Y) >> 4)
	if Z != 0 {
		goto N
	}
	a3 = 0
O:
	if Z != 0 {
		goto P
	}
	aa = Y
Q:
	ab = int32(uint32(aa) >> 2)
	if ab != 0 {
		goto R
	}
	a4 = 0
S:
	if ab != 0 {
		goto T
	}
	a5 = aa
U:
	g = I<<5 | base.B2i32(U != aZ) | a1 | a2 | a3 | a4 + base.B2i32(1 < uint32(a5))
e:
	ac = e - g
	if ac < 0 {
		goto V
	}
	if e != g {
		goto W
	}
	bu = Fn14484(m, l0, l0)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	if bu == 0 {
		goto X
	}
	ae = b - 1
Y:
	if l3 != 0 {
		goto Z
	}
	a7 = 0
aa:
	if a7 == 0 {
		goto ab
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if af != 0 {
		goto ac
	}
	h = 1
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if af != bw {
		i = h
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if a9 < c {
		i = h
		goto b
	}
	if af != 0 {
		goto ae
	}
	ba = -1
af:
	if c < a9 {
		goto f
	}
	if c <= 0 {
		goto ag
	}
	bb = c<<2 - 4
	bx = *(*int32)(unsafe.Add(a, uint32(l0)))
	by = *(*int32)(unsafe.Add(a, uint32(l3)))
	ag = bb + bx
	ah = by + bb
	bc = c + 1
ah:
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(be) < uint32(bd) {
		i = h
		goto b
	}
	if uint32(bd) < uint32(be) {
		goto f
	}
	bf = 4
	bg = bc - 1
	if 2 <= bg {
		ag = ag - bf
		ah = ah - bf
		bc = bg
		goto ah
	}
	j = 0
c:
	if j < 0 {
		goto g
	}
	bz = Fn14450(m, l0, l0, l3)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	if bz != 0 {
		goto g
	}
	return 0
l:
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 0 < ai {
		goto ai
	}
	ay = k
aj:
	if l != 0 {
		goto ak
	}
	az = 0
al:
	e = az
	goto d
ai:
	bk = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = bk
	d = n
	aj = k
	ak = ai
	al = k
am:
	if d != 0 {
		goto an
	}
	p = -1
ao:
	am = 0
	an = 16
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	r = int32(uint32(q) >> (uint(an) % 32))
	if r != 0 {
		goto ap
	}
	ao = am
aq:
	ap = 0
	if r != 0 {
		goto ar
	}
	s = q
as:
	t = int32(uint32(s) >> 8)
	if t != 0 {
		goto at
	}
	aq = ap
au:
	if t != 0 {
		goto av
	}
	u = s
aw:
	v = int32(uint32(u) >> 4)
	if v != 0 {
		goto ax
	}
	ar = 0
ay:
	if v != 0 {
		goto az
	}
	w = u
aA:
	x = int32(uint32(w) >> 2)
	if x != 0 {
		goto aB
	}
	as = 0
aC:
	if x != 0 {
		goto aD
	}
	at = w
aE:
	if d != 0 {
		goto aF
	}
	au = ao | base.B2i32(q != ap) | aq | ar | as + base.B2i32(1 < uint32(at))
aG:
	av = (p^-1)&32 + aj + au
	aw = 1
	ax = ak - aw
	if ax != 0 {
		o = o + 4
		d = d - aw
		aj = av
		ak = ax
		al = p
		goto am
	}
	ay = av
	goto aj
an:
	p = al
	goto ao
ap:
	ao = an
	goto aq
ar:
	s = r
	goto as
at:
	aq = 8
	goto au
av:
	u = t
	goto aw
ax:
	ar = 4
	goto ay
az:
	w = v
	goto aA
aB:
	as = 2
	goto aC
aD:
	at = x
	goto aE
aF:
	au = am
	goto aG
ak:
	az = ay
	goto al
m:
	e = 0
	goto d
n:
	aC = aB
	goto o
p:
	A = z
	goto q
r:
	aD = 8
	goto s
t:
	C = B
	goto u
v:
	aE = 4
	goto w
x:
	E = D
	goto y
z:
	aF = 2
	goto A
B:
	aG = F
	goto C
D:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 0 < aH {
		goto aH
	}
	aX = G
aI:
	if H != 0 {
		goto aJ
	}
	aY = 0
aK:
	g = aY
	goto e
aH:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = bn
	f = I
	aI = G
	aJ = aH
	aK = G
aL:
	if f != 0 {
		goto aM
	}
	K = -1
aN:
	aL = 0
	aM = 16
	L = *(*int32)(unsafe.Add(a, uint32(J)))
	N = int32(uint32(L) >> (uint(aM) % 32))
	if N != 0 {
		goto aO
	}
	aN = aL
aP:
	aO = 0
	if N != 0 {
		goto aQ
	}
	O = L
aR:
	P = int32(uint32(O) >> 8)
	if P != 0 {
		goto aS
	}
	aP = aO
aT:
	if P != 0 {
		goto aU
	}
	Q = O
aV:
	R = int32(uint32(Q) >> 4)
	if R != 0 {
		goto aW
	}
	aQ = 0
aX:
	if R != 0 {
		goto aY
	}
	S = Q
aZ:
	T = int32(uint32(S) >> 2)
	if T != 0 {
		goto a0
	}
	aR = 0
a1:
	if T != 0 {
		goto a2
	}
	aS = S
a3:
	if f != 0 {
		goto a4
	}
	aT = aN | base.B2i32(L != aO) | aP | aQ | aR + base.B2i32(1 < uint32(aS))
a5:
	aU = (K^-1)&32 + aI + aT
	aV = 1
	aW = aJ - aV
	if aW != 0 {
		J = J + 4
		f = f - aV
		aI = aU
		aJ = aW
		aK = K
		goto aL
	}
	aX = aU
	goto aI
aM:
	K = aK
	goto aN
aO:
	aN = aM
	goto aP
aQ:
	O = N
	goto aR
aS:
	aP = 8
	goto aT
aU:
	Q = P
	goto aV
aW:
	aQ = 4
	goto aX
aY:
	S = R
	goto aZ
a0:
	aR = 2
	goto a1
a2:
	aS = T
	goto a3
a4:
	aT = aL
	goto a5
aJ:
	aY = aX
	goto aK
E:
	g = 0
	goto e
F:
	a1 = a0
	goto G
H:
	W = V
	goto I
J:
	a2 = 8
	goto K
L:
	Y = X
	goto M
N:
	a3 = 4
	goto O
P:
	aa = Z
	goto Q
R:
	a4 = 2
	goto S
T:
	a5 = ab
	goto U
V:
	Fn15026(m)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	Fn15027(m, 8987085, 307, 8724014)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	a6 = 0
	Fn15028(m, 3, 110, a6, a6)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	return 0
W:
	if uint32(ac) < uint32(b) {
		goto a6
	}
	ad = b
a7:
	bs = Fn14486(m, l0, l0, ad)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	if bs == 0 {
		goto a8
	}
	ae = b - ad
	goto Y
a6:
	ad = ac
	goto a7
a8:
	return 0
X:
	return 0
g:
	if 0 < ae {
		b = ae
		goto k
	}
	goto j
Z:
	a7 = l0
	goto aa
ab:
	if l0 != 0 {
		goto a9
	}
	a8 = base.B2i32(l3 != 0)
ba:
	j = a8
	goto c
a9:
	a8 = -1
	goto ba
ac:
	h = -1
	goto ad
b:
	j = i
	goto c
ae:
	ba = 1
	goto af
f:
	i = ba
	goto b
ag:
	j = 0
	goto c
}
func Fn14484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, s, t, u, v, f, w, x, y, z, g, h, A, i, c, d int32
	var j, k, l, n, o, p, q, B, e, r, C int32
	b = 0
	if l0 != l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = Fn14412(m, l0, w+1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = z
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = b
	c = A
	d = h
	j = b
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i | k<<(uint(l)%32)
	n = 4
	o = d + n
	p = int32(uint32(k) >> 31)
	q = j + l
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if q < B {
		i = p
		c = c + n
		d = o
		j = q
		goto f
	}
	e = p
	r = o
g:
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C + e
	return 1
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = Fn14412(m, l0, t+1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if u == 0 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	g = f
	goto d
a:
	return 0
h:
	return 0
c:
	return 0
e:
	e = b
	r = h
	goto g
}
func Fn14674(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, i, j, d, e, k, l, n, o, p, q, r, s, t int32
	var u, f, v, g int32
	c = Fn16511(m)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	if c != 0 {
		goto d
	}
e:
	if c == 0 {
		goto b
	}
	b = Fn15905(m, 12, 8983477, 193)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	j = Fn28022(m, l1)
	a = m.M
	d = j + 1
	e = Fn15905(m, d, 8983477, 196)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e == 0 {
		goto c
	}
	if d != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = Fn15803(m, l, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if n != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)+56))
	if q <= 0 {
		g = b
		goto h
	}
c:
	Fn16515(m, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn15908(m, s, 8983477, 211)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = b
i:
	Fn15908(m, f, 8983477, 212)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = 0
h:
	return g
b:
	Fn16515(m, c)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = 0
		goto i
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 9587
	goto e
f:
	base.MemoryCopy(m, e, l1, d)
	goto g
}
func Fn14834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, i, j, q, r, s, t, e, u, c, v, w, k int32
	var x, y, z, A, B, C, D, E, f, g, F, G, h, H, l, I int32
	var d int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	b = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = Fn14833(m, l0, l1)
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
	c = Fn14857(m, u)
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
	A = Fn14879(m, y, c, 0, z, k, l1)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = Fn14875(m, C, c)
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
	Fn15026(m)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Fn15027(m, 8974425, f, 8724466)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 16, g, h, h)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	l = h
i:
	Fn14854(m, c)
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
func Fn14853(m *base.Module, l0 int32) {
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
	Fn14472(m, l)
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
	Fn14406(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn14406(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	Fn15908(m, v, 8988868, 136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	Fn15908(m, x, 8988868, 137)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn15908(m, l0, 8988868, 138)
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
	Fn14887(m, j)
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
	Fn15908(m, b, 8988868, 780)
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
func Fn14857(m *base.Module, l0 int32) int32 {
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
	b = Fn15906(m, 24, 8988868, 755)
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8988868, 747, 8425370)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 16, 786690, d, d)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		c = 0
		goto b
	}
a:
	return 0
e:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8988868, 751, 8425370)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 16, 786689, e, e)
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
	Fn15908(m, b, 8988868, 763)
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
func Fn15021(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, i, j, k, l, n, o, e, p, q, r, s, f, t int32
	var g, u, c int32
	d = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = Fn16111(m, 25698460, 9773)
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
	k = *(*int32)(unsafe.Add(a, _consts[117]))
	if k == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	l = *(*int32)(unsafe.Add(a, _consts[118]))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 1 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 & 8388607
	q = *(*int32)(unsafe.Add(a, _consts[118]))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r == 1) == 0 {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	f = Fn15805(m, s, b+8)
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
	o = *(*int32)(unsafe.Add(a, _consts[119]))
	e = Fn15805(m, o, b+8)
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
func Fn15095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, d, j, k, e, l, n, o, p, f, q, h, r, s, g int32
	var t, u, v, w, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if n == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if h == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = m.T0[h].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, l1, b+12, l2)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	c = v
b:
	m.G0 = b + 16
	return c
c:
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8976636, 387, 8775417)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 6, 218, e, e)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = e
		goto b
	}
a:
	return 0
d:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8976636, 392, 8775417)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 6, 148, f, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = f
	goto b
e:
	Fn15026(m)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn15027(m, 8976636, 397, 8775417)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = 0
	Fn15028(m, 6, 144, g, g)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = g
	goto b
}
func Fn15123(m *base.Module, l0 int32) int32 {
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
	Fn15908(m, n, 8987827, 1569)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn16042(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	Fn15908(m, b, 8987827, 1572)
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
func Fn15213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15910(m, q, r, 8986163, 29)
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
	v = Fn15905(m, 1, 8986163, 44)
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8986163, 38, 8800937)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	f = 0
	Fn15028(m, 15, 786690, f, f)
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
	Fn15910(m, n, o, 8986163, 21)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto g
h:
	t = Fn15922(m, l1, l2, 8986163, 43)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = t
	goto i
}
func Fn15335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, c, l, n, o, d, e, p, f, g, q, r, h int32
	var s, t, u int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if i != 23383808 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	b = Fn15321(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	if l1&4 != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	if l1&3 != 0 {
		goto b
	}
c:
	h = 84
	s = Fn15877(m, 7, b+h, l0+h)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if s == 0 {
		goto b
	}
	return b
d:
	return 0
a:
	return 0
b:
	Fn15322(m, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
f:
	c = 8
	l = Fn15766(m, b+c, l0+c)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	if l1&2 == 0 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d == 0 {
		goto e
	}
	e = Fn14410(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	if e == 0 {
		goto b
	}
e:
	if l1&1 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f == 0 {
		goto c
	}
	g = Fn14410(m, f)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	if g == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn15353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = Fn15311(m, c, b+12, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if d != 0 {
		goto e
	}
	A = Fn14312(m, l0, 9356698)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	if A <= 0 {
		goto f
	}
	C = Fn16599(m, l0, l2, l3)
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
	j = Fn14312(m, l0, 9356698)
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
	r = Fn14309(m, l0, 9356698, 1)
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
	u = Fn15259(m, l0, 9299962, t, l3)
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
	x = Fn15259(m, l0, 9299956, w, l3)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = base.B2i32(x != 0)
c:
	Fn15310(m, d)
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
func Fn15437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ai = Fn15435(m, l0, d+320, 57, l2, l3)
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
	Fn15424(m, d+256, d+320, 57)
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
	as = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	Y = base.I64_extend_i32_u(as&k) + (X + aG)
	*(*uint32)(unsafe.Add(a, uint32(l))) = uint32(Y)
	q = l + 4
	at = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	ad = base.I64_extend_i32_u(ax&n) + (ac + aI)
	*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(ad)
	G = o + 4
	ay = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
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
	aA = *(*int32)(unsafe.Add(a, _consts[122]))
	Fn15427(m, d, aA, d+256)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	Fn15429(m, l1, d)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	Fn15423(m, d+256)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	Fn15430(m, d)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto a
	}
	Fn15911(m, d+320, 57)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	W = -1
	goto c
}
func Fn15555(m *base.Module, l0 int32) int32 {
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
	b = Fn15905(m, 8, 8988887, 57)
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
	Fn15565(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn15908(m, b, 8988887, 47)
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
func Fn15899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, k, l, n, f, o, p, g, h, d, b, i, j, q, r, c int32
	var s int32
	e = 0
	if l1 == e {
		goto a
	}
	k = Fn16111(m, 25699556, 10128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	if k == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[123]))
	if n == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[124]))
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
	Fn15908(m, b, 8987696, 383)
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
func Fn15916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, z, f, b, A, B, g, l, C, h, n, D, i, c, o int32
	var E, F, p, q, r, G, s, t, d, u, v, w, e, x, y, H int32
	var I, J int32
	_, _, _ = D, E, I
	if l1 != 0 {
		goto d
	}
	j = 0
e:
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != 0 {
		goto g
	}
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4104)))
	b = Fn28044(m, f)
	a = m.M
	if b == 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b-4))))
	if A&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), f)
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	if b == 0 {
		goto h
	}
	B = m.G0
	g = B - 16
	m.G0 = g
	l = Fn27799(m, l1, g+12, 25711556, 25711560, 1)
	a = m.M
	if l == -1 {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, _consts[125]))
	h = Fn27792(m, l, C, 67117060)
	a = m.M
	if h == -1 {
		i = 0
		goto b
	}
	n = Fn12049(m, h)
	a = m.M
	if n != 0 {
		i = n
		goto b
	}
	D = Fn12030(m, h)
	a = m.M
	i = 0
b:
	c = i
j:
	m.G0 = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	if c != 0 {
		q = c
		goto c
	}
	E = 25711524
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn28045(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[6])) = F
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	return p
d:
	j = l0
	goto e
f:
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	return 0
c:
	r = Fn27765(m, q)
	a = m.M
	if r == 0 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = G + 4
	t = r + 9
	d = 0
l:
	u = s + d
	v = t + d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == 0 {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(w)
	e = d + 1
	if 4096 != e {
		d = e
		goto l
	}
	x = s + e
	y = t + e
n:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(H)
	I = Fn28022(m, y)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	return J + 4
g:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	q = z
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[6])) = 48
	return 0
i:
	*(*int32)(unsafe.Add(a, _consts[6])) = 44
	c = 0
	goto j
k:
	return 0
m:
	x = u
	y = v
	goto n
}
func Fn15928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, g, k, l, h, n, f, c, o, p, q, i, r, s int32
	var t, u, d int32
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	g = Fn28022(m, l0)
	a = m.M
	if uint32(g) <= 1 {
		goto d
	}
	f = int32(uint32(g) >> 1)
	c = Fn15905(m, f, 8979343, 274)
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
	r = Fn15927(m, c, f, b+12, l0)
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
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8979343, 270, 8630093)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 15, 121, h, h)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		d = e
		goto b
	}
a:
	return 0
c:
	Fn15908(m, c, 8979343, 285)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = e
	goto b
e:
	p = Fn15927(m, c, f, b+12, l0)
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
func Fn16011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, i, j, k, l, d, n, o, p, e, q, r, b, s int32
	var f int32
	if l0 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch j - 5 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	Fn15026(m)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1721, 8581625)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	b = 0
	Fn15028(m, 15, 129, b, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = b
e:
	return f
b:
	Fn15026(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1712, 8581625)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 15, 786690, c, c)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		return 0
	}
a:
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		f = 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	return 1
c:
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = Fn15995(m, l0, l1, l2, 5)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return o
f:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8978721, 1454, 8755176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 15, 786690, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	return 0
}
func Fn16308(m *base.Module, l0 int32) int32 {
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
	Fn16094(m, j)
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
	Fn16094(m, o)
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
	Fn16094(m, s)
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
	Fn16094(m, w)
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
func Fn16386(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn14159(m, f, 23546596, b+8)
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
	g = Fn16418(m, n, b+12)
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
	Fn14151(m, z)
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
	r = Fn16134(m, q)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = Fn17077(m, l0, r, c, t, u, g)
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
	Fn15908(m, x, 8983749, 71)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn16559(m *base.Module) int32 {
	a := m.M
	var b, i, c, j, k, l, d, n, e, f, g, o, p, q, r, s int32
	var t, u, v, w, x, y, z, h, A int32
	b = Fn15906(m, 28, 8988715, 25)
	a = m.M
	i = m.ExcPending
	if i != 0 {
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
	c = Fn16108(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[126]))
	if e != 0 {
		goto f
	}
	f = 23552304
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	g = b + 12
	o = Fn15876(m, 11, b, g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if o != 0 {
		goto h
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if q&2 != 0 {
		goto i
	}
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn16527(m, v, 10428)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15879(m, 11, b, g)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn16110(m, y)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 81
j:
	Fn15908(m, b, 8988715, h)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto d
e:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	Fn15027(m, 8988715, 32, 8879933)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 0
	Fn15028(m, 40, 524303, d, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	h = 33
	goto j
f:
	f = e
	goto g
h:
	return b
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+28))
	m.T0[t].(func(*base.Module, int32, int32))(m, b, r)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn16875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, u, j, b, e, v, w, x, c, f, d, k, l, y, n, g int32
	var o, p, z, A, q, B, C, r, s, D, t, h int32
	i = 0
	if l0 == i {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = u
f:
	if j <= 0 {
		h = 1
		goto b
	}
	b = i
g:
	e = 0
	if l1 == e {
		c = e
		goto a
	}
	if b < 0 {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= b {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w+b<<2)))
	c = x
a:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = f + 1
h:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d-1))))
	l = k - 44
	if 14 < uint32(l) {
		goto c
	}
	if int32(1)<<(uint(l)%32)&16389 == 0 {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y != 0 {
		goto i
	}
	n = f
j:
	g = n
k:
	o = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = base.B2i32(p == 43)
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 43 {
		goto l
	}
	q = o
m:
	B = Fn17023(m, l0, g+z, 4097, A, q)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto n
	}
	if B == 0 {
		h = o
		goto b
	}
	r = 1
	s = b + r
	if l1 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = D
p:
	if s < t {
		b = s
		goto g
	}
	h = r
b:
	return h
d:
	return 0
e:
	j = -1
	goto f
c:
	if k == 0 {
		g = f
		goto k
	}
	d = d + 1
	goto h
i:
	n = d
	goto j
l:
	q = -1
	goto m
n:
	return 0
o:
	t = -1
	goto p
}
func Fn16976(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, r, k, b, c, s, t, u, d, g, v, w, x, l, y, z int32
	var A, n, B, o, C, D, p, E, h, i, e, F, G, H, f, I int32
	var J, K, L, q int32
	j = 0
	if l0 == j {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = r
f:
	if 0 < k {
		goto g
	}
h:
	Fn15026(m)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Fn15027(m, 8974116, 2600, 8516542)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	p = 0
	Fn15028(m, 11, 107, p, p)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	return 0
b:
	return 1
i:
	h = b + 1
j:
	i = h - 2
	e = 0
	if l0 == e {
		f = e
		goto c
	}
	if i < 0 {
		f = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F <= i {
		f = e
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G+i<<2)))
	f = H
c:
	I = Fn16901(m, f)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = Fn15654(m, I, g)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	if K != 0 {
		goto k
	}
	return 0
e:
	k = -1
	goto f
g:
	b = j
l:
	c = 0
	if l0 == c {
		d = c
		goto d
	}
	if b < 0 {
		d = c
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s <= b {
		d = c
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t+b<<2)))
	d = u
d:
	g = Fn16901(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if g == 0 {
		goto m
	}
	z = Fn15664(m, g)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	if z == 0 {
		goto n
	}
	n = b + 1
	if l0 == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = B
p:
	if n < o {
		b = n
		goto l
	}
	goto h
a:
	return 0
m:
	Fn15026(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn15027(m, 8974116, 2592, 8516542)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = 0
	Fn15028(m, 11, 108, l, l)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	return 0
n:
	if b == 0 {
		goto b
	}
	goto i
o:
	o = -1
	goto p
k:
	q = h - 1
	if 2 <= q {
		h = q
		goto j
	}
	goto b
	goto b
}
func Fn17099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d = Fn14179(m, l0, b+12, l2, 23567732)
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
	Fn14193(m, d, 23567732)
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
	p = Fn14179(m, d+200, b+12, h, 23567848)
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
func Fn17146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn15026(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	Fn15027(m, 8983130, 54, 8488486)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn15028(m, 57, 786691, 8962128, b)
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
	Fn15026(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn15027(m, 8983130, 47, 8488486)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn15028(m, 57, 178, 8962136, b+16)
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
func Fn17374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, d, e, f, k, l, g, n, h, i, o, j, p, q, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)+624))
	if d == b {
		c = b
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if e == 0 {
		c = b
		goto a
	}
	if uint32(l5) < 16 {
		c = b
		goto a
	}
	if l4 == 0 {
		c = b
		goto a
	}
	if l1 == 0 {
		c = b
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	if f&4 == 0 {
		c = b
		goto a
	}
	if 16777217 <= uint32(l5) {
		goto d
	}
	h = l0 + 32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if i != 0 {
		goto e
	}
	j = 1
	p = Fn17368(m, l0+624, h, l4, l1, l5, int32(uint32(f)>>(uint(j)%32))&j)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	if p != 0 {
		c = b
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l5
	c = 1
a:
	return c
d:
	Fn15026(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn15027(m, 8978159, 201, 8607593)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	g = 0
	Fn15028(m, 57, 148, g, g)
	a = m.M
	n = m.ExcPending
	if n == 0 {
		return 0
	}
b:
	return 0
e:
	m.T0[i].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l4, l1, l5, d, e, h)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn17484(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, ac, ad, f, B, C, ae, D, af, E, ag, ba, bb, bc, bd, be int32
	var ah, d, ai, aj, ak, al, am, an, ao, ap, h, F, G, aq, i, j int32
	var ar, H, I, as, J, at, K, au, av, aw, k, l, n, ax, L, N int32
	var ay, O, az, P, aA, bf, bg, bh, bi, bj, aB, e, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, o, Q, R, aK, p, q, aL, S, T, aM, U, aN int32
	var V, aO, aP, aQ, aR int32
	var aS, W, aT, X, r, bk, bl, bm, aU, b, aV, aW, Y, s, t, u int64
	var v, aX, aY, aZ, a0, a1, Z, a2, aa, w, bn, bo, bp, a3, c, a4 int64
	var a5, ab, x, y, z, A, a6, a7, a8, a9 int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if g != 0 {
		goto a
	}
	k = l1
	l = l2
b:
	n = l & 15
	if 16 <= uint32(l) {
		goto c
	}
	aR = k
d:
	if n == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
		return
	}
	if n != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = n
	return
g:
	if l2 != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = l2 + g
	return
a:
	ac = l0 + 208
	ad = ac + g
	f = 16 - g
	if uint32(l2) < uint32(f) {
		goto g
	}
	if f != 0 {
		goto j
	}
k:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	C = 2
	ae = int32(uint32(B)>>(uint(C)%32)) + B
	D = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	af = int32(uint32(D)>>(uint(C)%32)) + D
	aS = base.I64_extend_i32_u(af)
	E = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ag = int32(uint32(E)>>(uint(C)%32)) + E
	W = base.I64_extend_i32_u(ag)
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = base.I64_extend_i32_u(D)
	X = base.I64_extend_i32_u(B)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = base.I64_extend_i32_u(ah)
	d = ac
	ai = 16
	aj = bb
	ak = ba
	al = be
	am = bc
	an = bd
l:
	bk = int64(*(*uint32)(unsafe.Add(a, uint32(d+12))))
	bl = int64(*(*uint32)(unsafe.Add(a, uint32(d+8))))
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = ao + al
	bm = int64(*(*uint32)(unsafe.Add(a, uint32(d+4))))
	aU = base.I64_extend_i32_u(base.B2i32(uint32(ap) < uint32(ao))) + (bm + base.I64_extend_i32_u(an))
	b = 32
	aV = bl + base.I64_extend_i32_u(am) + int64(uint64(aU)>>(uint(b)%64))
	aW = bk + base.I64_extend_i32_u(aj) + int64(uint64(aV)>>(uint(b)%64))
	h = 1 + ak + base.I32_wrap_i64(int64(uint64(aW)>>(uint(b)%64)))
	Y = 4294967295
	s = aU & Y
	t = base.I64_extend_i32_u(ap)
	u = aV & Y
	v = aW & Y
	aX = s*W + t*r + u*aS + v*base.I64_extend_i32_u(ae)
	aY = base.I64_extend_i32_u(h*ae) + (s*r + t*X + u*W + v*aS + int64(uint64(aX)>>(uint(b)%64)))
	aZ = base.I64_extend_i32_u(h*af) + (s*X + t*aT + u*r + v*W) + int64(uint64(aY)>>(uint(b)%64))
	a0 = base.I64_extend_i32_u(h*ag) + (s*aT + t*base.I64_extend_i32_u(E) + u*X + v*r) + int64(uint64(aZ)>>(uint(b)%64))
	F = h*ah + base.I32_wrap_i64(int64(uint64(a0)>>(uint(b)%64)))
	G = int32(uint32(F)>>2) + F&-4
	aq = base.I32_wrap_i64(aX)
	i = G + aq
	j = 31
	ar = base.I32_wrap_i64(aY)
	H = int32(uint32(i^G|(G^aq)^i)>>(uint(j)%32)) + ar
	I = -1
	as = base.I32_wrap_i64(aZ)
	J = int32(uint32((H^I)&ar)>>(uint(j)%32)) + as
	at = base.I32_wrap_i64(a0)
	K = int32(uint32((J^I)&as)>>(uint(j)%32)) + at
	au = int32(uint32((K^I)&at)>>(uint(j)%32)) + F&3
	av = 16
	aw = ai - av
	if 15 < uint32(aw) {
		d = d + av
		ai = aw
		aj = K
		ak = au
		al = i
		am = J
		an = H
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	k = l1 + f
	l = l2 - f
	goto b
j:
	base.MemoryCopy(m, ad, l1, f)
	goto k
c:
	ax = l & -16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	N = 2
	ay = int32(uint32(L)>>(uint(N)%32)) + L
	O = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	az = int32(uint32(O)>>(uint(N)%32)) + O
	a1 = base.I64_extend_i32_u(az)
	P = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aA = int32(uint32(P)>>(uint(N)%32)) + P
	Z = base.I64_extend_i32_u(aA)
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	a2 = base.I64_extend_i32_u(O)
	aa = base.I64_extend_i32_u(L)
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = base.I64_extend_i32_u(aB)
	e = k
	aC = ax
	aD = bg
	aE = bf
	aF = bj
	aG = bh
	aH = bi
m:
	bn = int64(*(*uint32)(unsafe.Add(a, uint32(e+12))))
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(e+8))))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = aI + aF
	bp = int64(*(*uint32)(unsafe.Add(a, uint32(e+4))))
	a3 = base.I64_extend_i32_u(base.B2i32(uint32(aJ) < uint32(aI))) + (bp + base.I64_extend_i32_u(aH))
	c = 32
	a4 = bo + base.I64_extend_i32_u(aG) + int64(uint64(a3)>>(uint(c)%64))
	a5 = bn + base.I64_extend_i32_u(aD) + int64(uint64(a4)>>(uint(c)%64))
	o = 1 + aE + base.I32_wrap_i64(int64(uint64(a5)>>(uint(c)%64)))
	ab = 4294967295
	x = a3 & ab
	y = base.I64_extend_i32_u(aJ)
	z = a4 & ab
	A = a5 & ab
	a6 = x*Z + y*w + z*a1 + A*base.I64_extend_i32_u(ay)
	a7 = base.I64_extend_i32_u(o*ay) + (x*w + y*aa + z*Z + A*a1 + int64(uint64(a6)>>(uint(c)%64)))
	a8 = base.I64_extend_i32_u(o*az) + (x*aa + y*a2 + z*w + A*Z) + int64(uint64(a7)>>(uint(c)%64))
	a9 = base.I64_extend_i32_u(o*aA) + (x*a2 + y*base.I64_extend_i32_u(P) + z*aa + A*w) + int64(uint64(a8)>>(uint(c)%64))
	Q = o*aB + base.I32_wrap_i64(int64(uint64(a9)>>(uint(c)%64)))
	R = int32(uint32(Q)>>2) + Q&-4
	aK = base.I32_wrap_i64(a6)
	p = R + aK
	q = 31
	aL = base.I32_wrap_i64(a7)
	S = int32(uint32(p^R|(R^aK)^p)>>(uint(q)%32)) + aL
	T = -1
	aM = base.I32_wrap_i64(a8)
	U = int32(uint32((S^T)&aL)>>(uint(q)%32)) + aM
	aN = base.I32_wrap_i64(a9)
	V = int32(uint32((U^T)&aM)>>(uint(q)%32)) + aN
	aO = int32(uint32((V^T)&aN)>>(uint(q)%32)) + Q&3
	aP = 16
	aQ = aC - aP
	if 15 < uint32(aQ) {
		e = e + aP
		aC = aQ
		aD = V
		aE = aO
		aF = p
		aG = U
		aH = S
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = aO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	aR = k + ax
	goto d
h:
	base.MemoryCopy(m, ad, l1, l2)
	goto i
e:
	base.MemoryCopy(m, l0+208, aR, n)
	goto f
}
func Fn17489(m *base.Module, l0 int32) int32 {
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
	p = Fn17458(m, f, e, e, b, 16, e)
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
	n = Fn17456(m, f, d, d, b, 16, d)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = n
		goto c
	}
b:
	return 0
}
func Fn17580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
			Fn17576(m, d, c, 8, a, l0+128, l0+256, l0+384, l0+32, int32(uint32(o)>>(uint(g)%32))&g)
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
		Fn17576(m, l, k, 8, f, l0+128, l0+256, l0+384, l0+32, int32(uint32(p)>>(uint(n)%32))&n)
		b = m.M
	} else {
	}
	return 1
}
func Fn17669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			Fn17670(m, l0, j, 64)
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
			Fn17670(m, l0, f, l)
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
func Fn17689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, d, o, g, h, e, i, p, q, r, s, j, t, c, f int32
	var u, v, w, x, y, k int32
	var l, z, A int64
	_ = o
	n = m.G0
	b = n - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+544))
	o = base.B2i32(d == 128)
	if d == 128 {
		goto c
	}
	g = 9169352
d:
	if d == 128 {
		goto e
	}
	h = 9173031
f:
	if l1 != 0 {
		goto g
	}
	e = h
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i != 0 {
		goto i
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = Fn15101(m, r, e, s)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	if j != 0 {
		goto b
	}
	k = 0
k:
	m.G0 = b + 80
	return k
c:
	g = 9164362
	goto d
e:
	h = 9164460
	goto f
g:
	e = g
	goto h
b:
	c = b + 32
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = -4294967292
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 548
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = 8686696
	f = b + 12
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f))) = l
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	z = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = Fn15085(m, v, w, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = x
	goto k
i:
	p = Fn15168(m, i, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p != 0 {
		goto b
	}
	goto j
a:
	return 0
}
func Fn17943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, i, j, k, l, f, n, o, g, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == 0 {
		goto b
	}
	c = Fn15922(m, b, 400, 8984233, 456)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if c == 0 {
		return 0
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == 0 {
		goto d
	}
e:
	g = Fn15905(m, 400, 8984233, 471)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 400
	return 1
a:
	return 0
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	return 1
c:
	e = Fn15922(m, d, 400, 8984233, 461)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	if e != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15908(m, k, 8984233, 463)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	return f
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	goto e
f:
	return 0
}
func Fn17990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var p, h, c, q, r, f, g, b, a, i, d, j, k, s, l, t int32
	var n, o, u int32
	p = m.G0
	h = 128
	c = p - h
	m.G0 = c
	q = Fn18000(m, c, h, l1, l2, l3)
	e = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto b
	}
	f = l0
	g = 0
c:
	b = 1
	a = int32(*(*uint8)(unsafe.Add(e, uint32(g+c))))
	i = 4
	d = 31
	j = int32(uint32(a)>>5)&b - int32(uint32(a)>>7) + int32(uint32(a)>>(uint(i)%32))&b + a<<25>>(uint(d)%32)
	k = 3329
	s = j>>(uint(d)%32)&k + j
	*(*uint16)(unsafe.Add(e, uint32(f+2))) = uint16(s)
	l = a&b + a<<28>>(uint(d)%32) + a<<29>>(uint(d)%32) + int32(uint32(a)>>(uint(b)%32))&b
	t = l>>(uint(d)%32)&k + l
	*(*uint16)(unsafe.Add(e, uint32(f))) = uint16(t)
	n = g + b
	if n != 128 {
		f = f + i
		g = n
		goto c
	}
	o = b
d:
	Fn15911(m, c, 128)
	e = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = c + 128
		return o
	}
a:
	return 0
b:
	o = 0
	goto d
}
func Fn18091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, n, d, o, b, p, h, q, r, s, t, u, i, v, e, w int32
	var j, k, l, f, x, y, g int32
	c = 0
	n = m.G0
	d = n - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	b = Fn17074(m, d+12, l1, c, c, 1)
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
	Fn15665(m, b)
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
	r = Fn15676(m, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 408 {
		goto e
	}
	e = Fn15671(m, b)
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
	Fn15665(m, b)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn15027(m, 8974776, 79, 8459328)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 6, 142, i, i)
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
func Fn18175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = Fn14150(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	if b == 0 {
		goto c
	}
	d = Fn15331(m, l0, b+8)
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
	Fn15026(m)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	Fn15027(m, 8974017, 572, 8531544)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 0
	Fn15028(m, 57, 524301, c, c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	return 0
d:
	Fn15026(m)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn15027(m, 8974017, 579, 8531544)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 0
	Fn15028(m, 57, 524301, e, e)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn14151(m, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	return 0
}
func Fn18559(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn14379(m, k)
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
	q = Fn14869(m, f, g, c)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
c:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn15027(m, 8984384, 155, 8531416)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = 0
	Fn15028(m, 57, 203, i, i)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn14383(m, c)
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
	Fn15026(m)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn15027(m, 8984384, 148, 8531416)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 0
	Fn15028(m, 57, 524291, h, h)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	return 0
e:
	Fn14383(m, c)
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
	Fn14824(m, x)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	d = 1
	goto b
}
func Fn18637(m *base.Module, l0 int32) {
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
	Fn15554(m, e)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Fn15910(m, g, h, 8985757, 158)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	Fn15910(m, j, k, 8985757, 159)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn15910(m, n, o, 8985757, 160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	Fn15910(m, q, r, 8985757, 161)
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
	Fn15908(m, l0, 8985757, 148)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		goto c
	}
a:
	return
}
func Fn18656(m *base.Module, l0 int32) {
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
	Fn17138(m, f)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn15908(m, l, 8990090, 131)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn15910(m, o, p, 8990090, 133)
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
	i = 9203405
	s = Fn28022(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 8445663
	t = Fn17141(m, f, d+12, 0, h)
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
	Fn17138(m, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn18698(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = Fn28015(m, 8775263, d+1)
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
	r = Fn15981(m, b, q)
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
	Fn15026(m)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Fn15027(m, 8967945, 179, 8613477)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	Fn15028(m, 57, 252, 8909657, c)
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
func Fn18777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, i, j, k, l, d, e, n, f, o, p, q, r, s, t, u int32
	var g, h, v, w, b int32
	c = 0
	if l1 == 8192 {
		goto d
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn15439(m, j)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if l != 0 {
		goto f
	}
	d = 9160650
g:
	e = Fn15790(m, d)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 9101737
	f = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	*(*int32)(unsafe.Add(a, uint32(l2)+80)) = f + 1
	if base.B2i32(0 < f) == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	if l3 != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	v = Fn18769(m, l0, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	b = v
a:
	return b
d:
	i = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if i == 0 {
		b = c
		goto a
	}
	goto e
b:
	return 0
f:
	d = 9163828
	goto g
h:
	return -2
i:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+76))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if o != p {
		b = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+72))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if q != r {
		b = c
		goto a
	}
	if l1 == 4096 {
		goto k
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn15439(m, t)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l3)+80))
	*(*int32)(unsafe.Add(a, uint32(l3)+80)) = h + 1
	if base.B2i32(g < h) == 0 {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	goto j
k:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+68))
	if s == 0 {
		b = c
		goto a
	}
	goto c
	goto c
}
func Fn18985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = Fn17977(m, j, l1, l2)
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
	k = Fn19892(m, l0, 8809003, 8695354)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = Fn19893(m, l0, 8934265)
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
	C = Fn19893(m, l0, 8934227)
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
	e = 8695354
k:
	F = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	f = Fn15868(m, F)
	a = m.M
	G = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	o = Fn15868(m, G)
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
	g = 8896051
n:
	J = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	h = Fn15868(m, J)
	a = m.M
	K = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	r = Fn15868(m, K)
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
func Fn19003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ak, i, al, c, d, am, an, s, T, g, ao, U, t, u, v, V int32
	var e, j, k, W, X, w, x, Y, ap, y, Z, z, aa, aq, A, B int32
	var C, ab, f, l, n, ac, ad, D, E, ae, ar, as, h, o, F, at int32
	var p, au, b, q, r, G, H, I, J, af, ag, ah, K, ai, L, av int32
	var aw, ax, ay, az, aA, aB, aC, aj int32
	var N, O, P, Q, R, S, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int64
	var aN, aO int64
	ak = m.G0
	i = ak - 16
	m.G0 = i
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = Fn15905(m, c, 8977372, 371)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	if d == 0 {
		goto g
	}
	s = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if T == s {
		G = s
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if c != ao {
		G = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if 0 < U {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)+24))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = as
	o = d + ar
	F = g
c:
	at = *(*int32)(unsafe.Add(a, uint32(F)+24))
	p = o + at
	aD = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(p))) = aG
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b = o + au
	q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aH = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(q)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aK
	r = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aL = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aO
	G = 1
b:
	if G != 0 {
		goto i
	}
	Fn15910(m, d, c, 8977372, 377)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
j:
	Fn15026(m)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	Fn15027(m, 8977372, 382, 8969094)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	Fn15028(m, 57, 158, 8934451, i)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
k:
	Fn17975(m, l1)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	aj = 0
l:
	m.G0 = i + 16
	return aj
a:
	return 0
g:
	Fn15910(m, 0, c, 8977372, 377)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	goto k
h:
	t = T
	u = U
	v = d
m:
	V = 0
	e = V
	N = 0
	j = v
	k = V
n:
	W = e + 12
	O = int64(*(*uint16)(unsafe.Add(a, uint32(t+k))))
	if e <= 51 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(j))) = O<<(uint(base.I64_extend_i32_u(e))%64) | N
	X = j + 8
	if W == 64 {
		goto p
	}
	P = int64(uint64(O) >> (uint(base.I64_extend_i32_u(64-e)) % 64))
	w = X
	x = e - 52
d:
	if uint32(k) < 510 {
		e = x
		N = P
		j = w
		k = k + 2
		goto n
	}
	Y = 1
	if Y < u {
		t = t + 512
		u = u - Y
		v = v + 384
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+24))
	y = d + ap
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+40))
	if aa <= 0 {
		h = Z
		o = y
		F = z
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	A = aq
	B = aa
	C = y
q:
	ab = 0
	f = ab
	Q = 0
	l = C
	n = ab
r:
	ac = f + 12
	R = int64(*(*uint16)(unsafe.Add(a, uint32(A+n))))
	if f <= 51 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = R<<(uint(base.I64_extend_i32_u(f))%64) | Q
	ad = l + 8
	if ac == 64 {
		goto t
	}
	S = int64(uint64(R) >> (uint(base.I64_extend_i32_u(64-f)) % 64))
	D = ad
	E = f - 52
e:
	if uint32(n) < 510 {
		f = E
		Q = S
		l = D
		n = n + 2
		goto r
	}
	ae = 1
	if ae < B {
		A = A + 512
		B = B - ae
		C = C + 384
		goto q
	}
	h = Z
	o = y
	F = z
	goto c
o:
	P = O<<(uint(base.I64_extend_i32_u(e))%64) | N
	w = j
	x = W
	goto d
p:
	P = 0
	w = X
	x = 0
	goto d
s:
	S = R<<(uint(base.I64_extend_i32_u(f))%64) | Q
	D = l
	E = ac
	goto e
t:
	S = 0
	D = ad
	E = 0
	goto e
i:
	H = 0
	if c == H {
		L = H
		goto f
	}
	I = d
	J = l0
	af = c
u:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ag == ah {
		goto v
	}
	L = ag - ah
f:
	Fn15910(m, d, c, 8977372, 377)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	if L != 0 {
		goto j
	}
	aj = 1
	goto l
v:
	K = 1
	ai = af - K
	if ai != 0 {
		I = I + K
		J = J + K
		af = ai
		goto u
	}
	L = H
	goto f
}
func Fn19271(m *base.Module, l0 int32) int32 {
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
func Fn19302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	y = Fn19303(m, l0, l1, l2, l3, l4, l5)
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
	r = Fn15090(m, q, l4, l5)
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
	t = Fn15092(m, g, b+16, b+12)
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
	w = Fn19303(m, l0, l1, l2, l3, b+16, v)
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
	l = Fn15312(m, k)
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
	o = Fn15178(m, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn19497(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, k, d, l, e, n, f, g, o, p, q, r, s, t int32
	var h, u, c, v int32
	i = m.G0
	m.G0 = i - 32
	j = m.G0
	if j < 0 {
		goto d
	}
	b = Fn15922(m, l0, 596, 8984963, 121)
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
	e = Fn15922(m, d, l, 8984963, 127)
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
	Fn15908(m, b, 8984963, h)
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
	g = Fn15096(m, f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = g
	if g != 0 {
		goto i
	}
	Fn15083(m, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Fn15911(m, b+268, q)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+588))
	Fn15908(m, s, 8984963, 82)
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
func Fn19676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, b, i, d, g, j, h, p, e, k, l, n, q, r, s int32
	var t, u, f int32
	c = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	if l0 == c {
		f = c
		goto c
	}
	if l1 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i == 0 {
		goto a
	}
	d = l1
	g = i
	j = c
	h = c
d:
	p = Fn28015(m, 8803039, g)
	a = m.M
	if p != 0 {
		goto e
	}
	if h != 0 {
		goto f
	}
	e = d
	k = d
g:
	l = d + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		d = l
		g = n
		j = e
		h = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 4
	if e == 0 {
		goto a
	}
	q = Fn15991(m, e, b+12, 32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if q != 0 {
		goto a
	}
	f = 0
c:
	m.G0 = b + 16
	return f
f:
	Fn15026(m)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	Fn15027(m, 8967142, 38, 8612025)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	Fn15028(m, 57, 252, 8909657, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = 0
	goto c
a:
	f = 1
	goto c
e:
	e = j
	k = h
	goto g
b:
	return 0
}
func Fn20089(m *base.Module, l0 int32, l1 int32) float64 {
	a := m.M
	var e, f, n, g, h, o, b, d, p, i, j, k, q, r, s, l int32
	var t, u, c float64
	var v int64
	e = 23768744
	if l0 == 0 {
		b = e
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if f == 0 {
		goto c
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+144)))
	if uint32(n) <= uint32(l1) {
		goto c
	}
	b = f + l1*40
b:
	d = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if d&8 != 0 {
		goto f
	}
	if d&36 != 0 {
		goto g
	}
	if d&18 == 0 {
		c = float64(0)
		goto a
	}
	u = Fn19936(m, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	c = u
a:
	if l0 != 0 {
		goto h
	}
i:
	return c
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 25
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = h
	Fn19992(m, g, h)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		b = e
		goto b
	}
d:
	return float64(0)
f:
	t = *(*float64)(unsafe.Add(a, uint32(b)))
	c = t
	goto a
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	c = base.F64_convert_i64_s(v)
	goto a
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == 0 {
		goto j
	}
e:
	r = Fn19983(m, i, j)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	l = r
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
	goto i
j:
	k = 0
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if q == k {
		l = k
		goto k
	}
	goto e
	goto e
}
func Fn20214(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, i, j, d, k, l, b, n, o, p, q, r int32
	var s, t, u, v, w, x, y int32
	_, _ = r, t
	e = m.G0
	m.G0 = e - 32
	f = m.G0
	if f < 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if g != 0 {
		goto d
	}
	b = c
e:
	if b != 0 {
		goto f
	}
g:
	Fn20196(m, l0)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = m.G0
	m.G0 = y + 32
	return 0
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = *(*int32)(unsafe.Add(a, _consts[127]))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	if i < 0 {
		goto h
	}
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(k)
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	b = l
	goto e
a:
	return 0
h:
	d = *(*int32)(unsafe.Add(a, _consts[6]))
	if d == 44 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	goto b
f:
	n = *(*int32)(unsafe.Add(a, _consts[128]))
	if n != 0 {
		goto i
	}
j:
	v = *(*int32)(unsafe.Add(a, _consts[130]))
	m.T0[v].(func(*base.Module, int32))(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
i:
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	p = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = 25704416
	s = *(*int32)(unsafe.Add(a, _consts[131]))
	*(*int32)(unsafe.Add(a, _consts[131])) = s - p
	t = 25704452
	u = *(*int32)(unsafe.Add(a, _consts[132]))
	*(*int32)(unsafe.Add(a, _consts[132])) = u - 1
	goto j
}
func Fn20287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 8972599
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 74816
	*(*int32)(unsafe.Add(a, uint32(b))) = 8646157
	Fn19918(m, 11, 9006668, b)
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
	Fn20285(m, n, int32(uint32((c^base.I32_rotr(c, int32(16)))&-16711936)>>(uint(f)%32))^base.I32_rotr(c, f), 3, p, l3)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn20393(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	k = Fn20286(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	if k != 0 {
		d = k
		goto c
	}
	l = Fn20366(m, l1)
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
	z = Fn20284(m, l1)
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
func Fn20507(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = Fn19943(m, l0, base.I64_extend_i32_u(d)+1)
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
	s = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[133]))))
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
func Fn20739(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn19943(m, l0, base.I64_extend_i32_u(p<<2+4))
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
	r = Fn28022(m, f)
	a = m.M
	g = r + 1
	o = base.I64_extend_i32_u(g)
	if l0 != 0 {
		goto g
	}
	u = Fn19930(m, o)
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
	s = Fn19943(m, l0, o)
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
func Fn20747(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn20830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, t, o, p, i, q, r, c, d, e, j, u, s, b, f, v int32
	var k, g, h, l, w int32
	n = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if t != 118 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if p == 0 {
		goto e
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	if i != 0 {
		goto f
	}
	q = 63
g:
	if i != 0 {
		goto h
	}
	r = 42
i:
	c = o
	d = p
	e = n
j:
	j = c + 1
	if i != 0 {
		goto c
	}
	if d != 91 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if u != 0 {
		goto k
	}
	s = j
l:
	b = s
m:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f == 0 {
		k = b
		g = f
		h = e
		goto b
	}
	if f == 93 {
		k = b
		g = f
		h = e
		goto b
	}
	b = b + 1
	goto m
a:
	return 0
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l <= w {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	goto a
e:
	l = n
	goto d
f:
	q = 95
	goto g
h:
	r = 37
	goto i
n:
	l = h
	goto d
b:
	if g != 0 {
		c = k
		d = g
		e = h
		goto j
	}
	goto n
c:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	k = j
	g = v
	h = e + base.B2i32(r != d)&base.B2i32(d != q)
	goto b
k:
	s = c + 2
	goto l
}
func Fn20857(m *base.Module, l0 int32, l1 int32) {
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
	Fn20062(m, l0, 9357320, e, 1, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	Fn19940(m, l1)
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
		c = 8839561
		goto b
	case 1:
		goto f
	default:
	}
	d = 8590136
	if 28 < uint32(b) {
		c = d
		goto b
	}
	if int32(1)<<(uint(b)%32)&21037060 != 0 {
		c = d
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[134])))
	c = h
b:
	Fn20062(m, l0, c, -1, 1, 0)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	Fn19940(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	return
f:
	c = 8839872
	goto b
a:
	return
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn20062(m, l0, l, n, 1, 14054)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	return
}
func Fn20882(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, e, l, n, h, o, p, q, i, c, d, j, k, r, s int32
	var t, u, f, v int32
	g = 0
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if e&2 == g {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if l != 1 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = b
	d = n
a:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	k = 514
	if j&k != k {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	if r != 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = s
f:
	if f == 0 {
		goto b
	}
	Fn20881(m, l0, l1-1, l2+4, d, f)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
b:
	return
d:
	if e&16 != 0 {
		goto g
	}
	if e&1 != 0 {
		c = b
		d = g
		goto a
	}
	p = Fn20054(m, b, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i == 0 {
		goto b
	}
	c = i
	d = p
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&1024 == 0 {
		c = b
		d = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	c = b
	d = o + h
	goto a
c:
	return
e:
	if j&1 != 0 {
		goto b
	}
	t = Fn19937(m, c, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	f = t
	goto f
}
func Fn21026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[135]))))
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
func Fn21029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, e, k, l, c, b, n, f, g, h, o, d int32
	var i, p int64
	j = Fn28022(m, l1)
	a = m.M
	e = 7
	k = Fn19928(m)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		d = e
		goto b
	}
	c = j + 1
	i = base.I64_extend_i32_u(c) + 48
	b = Fn19930(m, i)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if b == 0 {
		d = e
		goto b
	}
	f = base.I32_wrap_i64(i)
	if f != 0 {
		goto c
	}
d:
	g = b + 48
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	if h == 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 14176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 14174
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 14175
	d = 0
b:
	return d
a:
	return 0
c:
	base.MemoryFill(m, b, int32(0), f)
	goto d
e:
	base.MemoryCopy(m, g, l1, c)
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	goto h
}
func Fn21128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, e, n, f, o, p, q, r, s int32
	var d int32
	g = m.G0
	b = g - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto d
	}
e:
	m.G0 = b + 112
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = Fn19928(m)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j != 0 {
		d = 0
		goto c
	}
	c = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 32
	Fn19933(m, b+8, l1, i)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(e+n))) = uint8(f)
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == f {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	if p&4 != 0 {
		goto b
	}
	q = Fn19946(m, b+8)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = q
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto e
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = s
	goto c
}
func Fn21428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bg = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	bH = *(*int32)(unsafe.Add(a, _consts[136]))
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
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[137]))))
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
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[137]))))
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
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[137]))))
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
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(L)+uint32(_consts[137]))))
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
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[137]))))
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
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[137]))))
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
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[137]))))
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
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[137]))))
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
func Fn21481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, c, q, r, s, d, t, u, v, w, h, e, x, y, z, i int32
	var f, A, B, C, j, g, k, l, n, D, E, o, F, G, H, I int32
	var b int32
	p = m.G0
	c = p - 128
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q != 0 {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
k:
	d = Fn27960(m, c, 128, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	if d == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if A < 0 {
		goto m
	}
	C = Fn27949(m, l1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C == 0 {
		g = j
		goto c
	}
	Fn27950(m, l1)
	a = m.M
	g = j
c:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(int32(uint32(g)>>4)&1 != k))
	l = Fn28022(m, d)
	a = m.M
	if l == k {
		goto d
	}
	n = Fn22169(m, l0, d, l)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if n != 0 {
		b = n
		goto a
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o == 0 {
		goto e
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(o+E-1))))
	if F != 10 {
		goto e
	}
	b = 0
a:
	m.G0 = c + 128
	return b
i:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(s)
	goto j
f:
	H = Fn22169(m, l0, 9356698, 1)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		b = H
		goto a
	}
b:
	return 0
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if u < 0 {
		goto n
	}
	w = Fn27949(m, l1)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w == 0 {
		e = h
		goto g
	}
	Fn27950(m, l1)
	a = m.M
	e = h
g:
	if int32(uint32(e)>>5)&1 != 0 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if x < 0 {
		goto p
	}
	z = Fn27949(m, l1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z == 0 {
		f = i
		goto h
	}
	Fn27950(m, l1)
	a = m.M
	f = i
h:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(base.B2i32(int32(uint32(f)>>4)&1 != 0))
	goto d
n:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = v
	goto g
o:
	b = 26
	goto a
p:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = y
	goto h
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = B
	goto c
e:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if G != 1 {
		goto k
	}
	goto f
	goto f
}
func Fn21496(m *base.Module, l0 int32) {
	a := m.M
	var f, ac, b, ad, ae, k, g, x, y, af, ag, ah, z, A, B, C int32
	var l, D, n, o, E, c, F, ai, aj, ak, al, p, h, G, H, am int32
	var an, ao, I, J, K, L, q, N, r, s, O, d, P, Q, ap, aq int32
	var ar, i, as, at, R, t, j, S, T, au, av, aw, U, V, W, X int32
	var u, Y, v, w, Z, e, aa, ab, ax, ay, az int32
	_, _, _ = ad, ak, as
	f = 0
	if l0 == f {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ac != 2115074590 {
		goto a
	}
	b = l0 + 12
	ad = Fn27844(m, b)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	x = g & 128
	y = g & 15
	if y == k {
		n = k
		o = k
		goto b
	}
	af = 25711912
	ag = *(*int32)(unsafe.Add(a, _consts[138]))
	if ag != af {
		goto q
	}
r:
	ah = *(*int32)(unsafe.Add(a, _consts[139]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ah != z&1073741823 {
		goto g
	}
	if g&3 != 1 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if A == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A - 1
s:
	if 1 < uint32(ae) {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if ai == 0 {
		i = f
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if aj == 0 {
		i = f
		goto c
	}
	ak = Fn27844(m, b)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	p = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	G = h & 128
	H = h & 15
	if H == p {
		r = p
		s = p
		goto d
	}
	am = 25711912
	an = *(*int32)(unsafe.Add(a, _consts[138]))
	if an != am {
		goto t
	}
u:
	ao = *(*int32)(unsafe.Add(a, _consts[139]))
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ao != I&1073741823 {
		goto i
	}
	if h&3 != 1 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if J == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J - 1
v:
	if al == 0 {
		i = f
		goto c
	}
	Q = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	m.T0[aq].(func(*base.Module, int32, int32, int32, int32))(m, 0, Q, 2, ap)
	a = m.M
	ar = m.ExcPending
	if ar != 0 {
		goto e
	}
	i = Q
c:
	as = Fn27844(m, b)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = at - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	t = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	S = j & 128
	T = j & 15
	if T == t {
		v = t
		w = t
		goto f
	}
	au = 25711912
	av = *(*int32)(unsafe.Add(a, _consts[138]))
	if av != au {
		goto w
	}
x:
	aw = *(*int32)(unsafe.Add(a, _consts[139]))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aw != U&1073741823 {
		goto k
	}
	if j&3 != 1 {
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if V == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V - 1
y:
	if i == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if ab == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.T0[ab].(func(*base.Module, int32, int32, int32))(m, 0, 1, ax)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto e
	}
m:
	if R != 0 {
		goto a
	}
	Fn21494(m, l0)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto e
	}
a:
	return
g:
	goto s
b:
	E = l0 + 16
z:
	c = *(*int32)(unsafe.Add(a, uint32(E)))
	if c == c {
		goto A
	}
	F = c
B:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	if c != c {
		goto z
	}
	if y == 0 {
		goto n
	}
	if x == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = 0
n:
	goto g
q:
	Fn27835(m)
	a = m.M
	goto r
h:
	if x != 0 {
		goto C
	}
D:
	B = z << 1 & (g << 29) >> 31 & 2147483647
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	D = 25711912
	if l == 25711984 {
		n = B
		o = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = C
	n = B
	o = D
	goto b
C:
	*(*int32)(unsafe.Add(a, _consts[140])) = l0 + 28
	goto D
A:
	F = n
	goto B
i:
	goto v
d:
	O = l0 + 16
E:
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	if d == d {
		goto F
	}
	P = d
G:
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	if d != d {
		goto E
	}
	if H == 0 {
		goto o
	}
	if G == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = 0
o:
	goto i
t:
	Fn27835(m)
	a = m.M
	goto u
j:
	if G != 0 {
		goto H
	}
I:
	K = I << 1 & (h << 29) >> 31 & 2147483647
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	N = 25711912
	if q == 25711984 {
		r = K
		s = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q-4))) = L
	r = K
	s = N
	goto d
H:
	*(*int32)(unsafe.Add(a, _consts[140])) = l0 + 28
	goto I
F:
	P = r
	goto G
e:
	return
k:
	goto y
f:
	Z = l0 + 16
J:
	e = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e == e {
		goto K
	}
	aa = e
L:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if e != e {
		goto J
	}
	if T == 0 {
		goto p
	}
	if S == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 0
p:
	goto k
w:
	Fn27835(m)
	a = m.M
	goto x
l:
	if S != 0 {
		goto M
	}
N:
	W = U << 1 & (j << 29) >> 31 & 2147483647
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(X))) = u
	Y = 25711912
	if u == 25711984 {
		v = W
		w = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = X
	v = W
	w = Y
	goto f
M:
	*(*int32)(unsafe.Add(a, _consts[140])) = l0 + 28
	goto N
K:
	aa = v
	goto L
}
func Fn21709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, i, j, t, u, k, c, l, d, v, w, n, x, y int32
	var z, o, A, B, C, D, E, F, G, H, I, p, q, g, e, f int32
	var J, K, r, L int32
	var N, O, P int64
	s = m.G0
	b = s - 16
	m.G0 = b
	h = l0 + 60
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(uint32(i) >> 6)
	t = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(j) < uint32(t) {
		goto d
	}
e:
	c = l0 + 36
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = int32(uint32(l) >> 6)
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(v) <= uint32(d) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	n = w + d<<3
	O = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = O | int64(1)<<(uint(base.I64_extend_i32_u(l))%64)
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(x) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 3 {
		goto f
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if q == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if g == -1 {
		goto a
	}
	e = q + 48
	f = int32(uint32(g) >> 6)
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(J) <= uint32(f) {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	r = K + f<<3
	P = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = P | int64(1)<<(uint(base.I64_extend_i32_u(g))%64)
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(L) <= uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
a:
	m.G0 = b + 16
	return
d:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	k = u + j<<3
	N = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = N & base.I64_rotl(int64(-2), base.I64_extend_i32_u(i))
	goto e
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1032)))
	if z&8 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+2024))
	if o != 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, _consts[141]))
	if C <= 0 {
		goto b
	}
i:
	D = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	Fn21522(m, l1, 9006941, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto j
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 3
	F = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	*(*int32)(unsafe.Add(a, uint32(l1)+1896)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+296))
	*(*int32)(unsafe.Add(a, uint32(l1)+1900)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+2076))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2075)))
	if I == 4 {
		goto k
	}
	p = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+2076)) = H&-65537 | p
	goto g
h:
	A = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if A <= 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	if 0 < B {
		goto i
	}
	goto b
j:
	return
k:
	p = 65536
	goto l
}
func Fn21808(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, i, e, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, d int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = Fn22008(m, g, 8673860)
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
	l = *(*int32)(unsafe.Add(a, _consts[143]))
	if l <= 0 {
		goto b
	}
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+152)))
	o = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	Fn21526(m, l0, 9252972, b)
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
	v = Fn21785(m, l0, c, l1)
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
	k = *(*int32)(unsafe.Add(a, _consts[143]))
	if 0 < k {
		goto e
	}
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = *(*int32)(unsafe.Add(a, uint32(r)+216))
	t = Fn21865(m, l0, l1, s, 1, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	d = t
	goto c
}
func Fn21824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, d, h, e, i, j, k, l, n, o int32
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 9119517
	c = Fn21784(m, l0, l1, 8580673, b+16)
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
	k = *(*int32)(unsafe.Add(a, _consts[143]))
	if k <= 0 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9119517
	l = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn21526(m, l0, 9006936, b)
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
	j = *(*int32)(unsafe.Add(a, _consts[143]))
	if 0 < j {
		goto f
	}
	goto a
	goto a
}
func Fn22159(m *base.Module, l0 int32) {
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
	Fn21498(m, l0, 4)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto e
	}
	b = j
d:
	c = b + 20
	G = Fn27844(m, c)
	a = m.M
	H = 25711912
	I = *(*int32)(unsafe.Add(a, _consts[138]))
	if I != H {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 25711912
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
	L = 25711912
	N = *(*int32)(unsafe.Add(a, _consts[138]))
	if N != L {
		goto n
	}
o:
	O = *(*int32)(unsafe.Add(a, _consts[139]))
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
	Fn21514(m, l0, 8931095, f)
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
	Fn27835(m)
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
	Fn27835(m)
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
	x = 25711912
	if l == 25711984 {
		n = v
		o = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l-4))) = w
	n = v
	o = x
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[140])) = b + 36
	goto u
r:
	z = n
	goto s
}
func Fn22251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn22232(m, l0, 8964357)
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
	o = Fn28044(m, i)
	e = m.M
	b = o
	goto h
d:
	return 0
i:
	base.MemoryFill(m, b+f, int32(0), k)
	goto j
}
func Fn22269(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn22334(m *base.Module, l0 int32, l1 int32) {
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
	Fn22234(m, l0, 8721969)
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
	Fn22325(m, l0, 1950960965, b+9, 7)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto d
	}
c:
	return
}
func Fn22421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn22883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	ai = Fn26583(m, l3)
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
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23888708
	al = Fn25595(m, j+-36, l0)
	a = m.M
	am = m.ExcPending
	if am != 0 {
		goto a
	}
	Fn22875(m, ai, j+-48, 0, j+-52, l3)
	a = m.M
	an = m.ExcPending
	if an != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 23888708
	ao = Fn25590(m, al)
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
	Fn26018(m, aw)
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
func Fn22886(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn22997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, j, k, l, f, n, b, o, e, p, d, g, h, q, r int32
	var s, t, u, v, w, x int32
	_ = s
	i = m.G0
	c = i - 80
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[145]))
	if j == 2 {
		goto b
	}
	k = Fn26563(m, 25705388)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		goto b
	}
	f = Fn25472(m, 136)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 23891004
	b = c + 16
	o = 8
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b))) = 24309316
	e = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if e == 0 {
		goto d
	}
	d = Fn26959(m, e)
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
	q = Fn24623(m, f, 28800000, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[146])) = q
	s = Fn26714(m, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
h:
	Fn24990(m, 9, 15630)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn26564(m, 25705388)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25705372
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25705368
	x = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = c + 80
	return
a:
	return
c:
	*(*int32)(unsafe.Add(a, _consts[146])) = 0
	goto h
d:
	p = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(p)
	goto g
e:
	h = g&31 | d<<5
	goto f
}
func Fn23107(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, c, n, o, p, q, r, E, s, d, h, F, t, e, u int32
	var i, G, H, I, v, w, x, y, z, J, A, f, j, K, B, g int32
	var C, L, N, k, O, P, Q, l, R, S, T int32
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23893880
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 0 {
		goto g
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto i
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	m.G0 = b + 16
	return l0
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = b + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = p + 1
	r = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if r <= q {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	s = 12
	d = E + p*s + s
	h = q
k:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 <= F {
		goto l
	}
	t = h + 1
	if t < r {
		d = d + 12
		h = t
		goto k
	}
	e = 0
c:
	if e != 0 {
		goto m
	}
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C != 0 {
		goto o
	}
p:
	Fn24939(m, c)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto f
j:
	e = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	e = d
	goto c
m:
	u = e
q:
	i = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if i != 0 {
		goto r
	}
s:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	w = b + 12
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = x + 1
	z = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if z <= y {
		goto t
	}
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	A = 12
	f = J + x*A + A
	j = y
u:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 <= K {
		goto v
	}
	B = j + 1
	if B < z {
		f = f + 12
		j = B
		goto u
	}
	g = 0
d:
	if g != 0 {
		u = g
		goto q
	}
	goto n
r:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.T0[H].(func(*base.Module, int32))(m, i)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto s
	}
a:
	return 0
t:
	g = 0
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	g = f
	goto d
o:
	Fn26438(m, C)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto p
g:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.T0[P].(func(*base.Module, int32))(m, k)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto h
i:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.T0[S].(func(*base.Module, int32))(m, l)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23150(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn28009(m, l, k, e<<1)
	a = m.M
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = v
b:
	w = Fn26720(m, d+464, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23113(m, l0, c+12)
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
func Fn23153(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn28009(m, l, k, e<<1)
	a = m.M
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = v
b:
	w = Fn26720(m, d+592, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23113(m, l0, c+12)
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
func Fn23155(m *base.Module, l0 int32, l1 int32) {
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
	u = Fn28009(m, l, k, e<<1)
	a = m.M
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d = v
b:
	w = Fn26720(m, d+244, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn23113(m, l0, c+12)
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
func Fn23199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn28022(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = Fn25464(m, b+24, j, k, l2)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = Fn25467(m, b+24, 95, l2)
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
	q = Fn28022(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = Fn25464(m, b+24, r, s, l2)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[147]))
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn26443(m, v, w)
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
	y = *(*int32)(unsafe.Add(a, _consts[147]))
	z = Fn26443(m, y, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	g = z
	goto h
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn25474(m, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23368(m *base.Module) {
	a := m.M
	var e, r, b, j, s, t, u, v, w, c, x, k, d, y, f, z int32
	var l, n, A, B, h, C, D, E, F, G, H, I, J, K int32
	var L, N, o, O int64
	var g, p, q, i, P float64
	_, _, _ = u, y, J
	e = 0
	r = m.G0
	b = r - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	j = Fn25594(m, b+12, 8424872, e, e, e)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn23353(m, b+48, j, b+284)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = Fn25590(m, j)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if w <= 0 {
		goto e
	}
f:
	J = Fn22872(m, b+48)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		m.G0 = b + 288
		return
	}
a:
	return
e:
	c = b + 48
	x = m.G0
	k = 16
	d = x - k
	m.G0 = d
	y = Fn27771(m, d)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(d)))
	N = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + k
	o = 1000
	O = base.I64_div_s(N, o)
	g = base.F64_convert_i64_s(L*o + O)
	f = b + 284
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z <= 0 {
		goto g
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if E <= 0 {
		goto h
	}
c:
	P = Fn22885(m, b+48, b+284)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, _consts[148])) = P
	H = Fn22890(m, b+48, 1, b+284)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[149])) = H
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
g:
	p = float64(1.838821689216e+17)
	if base.F64_gt(g, p) != 0 {
		goto j
	}
	q = float64(-1.84303902528e+17)
	if base.F64_lt(g, q) != 0 {
		goto k
	}
	A = Fn25785(m, g)
	a = m.M
	if A != 0 {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	i = g
	h = B
d:
	*(*float64)(unsafe.Add(a, uint32(c)+128)) = i
	C = h&240 | 9
	*(*uint8)(unsafe.Add(a, uint32(c)+140)) = uint8(C)
	base.MemoryFill(m, b+52, int32(0), int32(120))
	D = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(D)
	goto b
j:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if l&16 != 0 {
		i = p
		h = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
k:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if n&16 != 0 {
		i = q
		h = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	goto b
h:
	Fn22907(m, b+48, 1, -80, b+284)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn23399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int64 {
	a := m.M
	var d, p, c int64
	var q, b, r, g, e, h, i, j, k, l, n, o, f, s, t, u int32
	var v, w, x, y, z int32
	d = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	r = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < r {
		c = d
		goto a
	}
	if 12 <= l2 {
		goto d
	}
	if 0 <= l2 {
		f = l2
		goto b
	}
	i = -1
	j = l2 ^ i
	k = 12
	l = base.I32_div_u_s(j, k)
	n = l ^ i
	o = l1 + n
	*(*int32)(unsafe.Add(a, uint32(b+k))) = o
	if base.B2i32(n < 0)^base.B2i32(o < l1) != 0 {
		goto e
	}
	f = l*12 - j + 11
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = *(*int32)(unsafe.Add(a, uint32(t)+232))
	p = m.T0[u].(func(*base.Module, int32, int32, int32, int32) int64)(m, l0, s, f, l4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(w)+236))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto c
	}
	c = p + base.I64_extend_i32_s(y) - 1
a:
	m.G0 = b + 16
	return c
d:
	g = 12
	e = base.I32_div_u_s(l2, g)
	h = l1 + e
	*(*int32)(unsafe.Add(a, uint32(b+g))) = h
	if base.B2i32(e < 0)^base.B2i32(h < l1) == 0 {
		f = l2 - e*12
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	c = d
	goto a
c:
	return 0
}
func Fn23477(m *base.Module, l0 int32) int32 {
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
func Fn23481(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, b, g, h, i, j, k, l, n, o, p, q, d, r, s int32
	var e, t, u, v, w, x, y int32
	_, _, _, _, _, _ = n, p, r, t, v, x
	f = m.G0
	c = f - 144
	m.G0 = c
	b = Fn25472(m, 280)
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
	i = Fn26707(m, c+80, l0+8)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = Fn26707(m, c+12, l0+76)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904972
	n = Fn26707(m, b+8, i)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = Fn26707(m, b+76, k)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = 23904832
	d = 148
	r = Fn26707(m, b+d, l0+d)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 216
	t = Fn26707(m, b+e, l0+e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = Fn26020(m, c+8)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26020(m, c+76)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn23646(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = 23905156
	e = l0 + 28
	i = 17
	*(*uint8)(unsafe.Add(a, uint32(e)+10)) = uint8(i)
	g = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(e))) = 23905156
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
	l = Fn25592(m, l0+184)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	return
}
func Fn23648(m *base.Module, l0 int32, l1 int32) {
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
	Fn23496(m, l0+b, l1+b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	c = 28
	Fn23496(m, l0+c, l1+c)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 40
	base.MemoryCopy(m, l0+d, l1+d, int32(69))
	e = 112
	Fn23920(m, l0+e, l1+e)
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
	Fn23810(m, l0+f, l1+f)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = 148
	Fn23927(m, l0+g, l1+g)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = 160
	Fn23927(m, l0+h, l1+h)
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
	s = Fn25598(m, l0+i, l1+i)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		return
	}
a:
	return
}
func Fn23723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, f, k, l, n, o, p, e, g, q, h, r, s, t, u int32
	var v, w, c, d, i, x, y, z, A, B, C int32
	_, _, _, _ = n, s, v, B
	j = m.G0
	b = j - 112
	m.G0 = b
	f = Fn25595(m, b+12, l1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	Fn23717(m, b+48, f, l2, l5)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = Fn25590(m, f)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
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
	B = Fn26714(m, b+48)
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
	v = Fn26707(m, l0, l4+640)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto a
h:
	s = Fn26707(m, l0, l3+640)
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24309316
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
func Fn23732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, j, k, e, l, n, o, p, c, d, f, q, g, r, s, t int32
	var u, h, v, w, x, i, y, z, A, B int32
	b = 0
	j = m.G0
	m.G0 = j - 32
	k = m.G0
	if k < b {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	m.T0[n].(func(*base.Module, int32, int32, int32, int32))(m, e, l1, l2, l3)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if 0 < p {
		goto d
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l3)))
	if w <= 0 {
		goto f
	}
b:
	B = m.G0
	m.G0 = B + 32
	return
c:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	i = *(*int32)(unsafe.Add(a, uint32(x+d)))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	m.T0[z].(func(*base.Module, int32, int32, int32, int32))(m, i, l1, l2, l3)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
d:
	c = 0
	d = b
	f = b
h:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	g = q + c
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+16))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, g, l2+336)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if t != 0 {
		goto g
	}
	h = f + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if h < v {
		c = c + 12
		d = d + 4
		f = h
		goto h
	}
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 5
	goto b
}
func Fn23733(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	_, _, _, _, _, _, _, _ = b, d, f, h, j, l, o, q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 23911864
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23911840
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = 23912744
	b = Fn26714(m, l0+684)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = 23912744
	d = Fn26714(m, l0+588)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+488)) = 23912744
	f = Fn26714(m, l0+492)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+392)) = 23912744
	h = Fn26714(m, l0+396)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+296)) = 23912744
	j = Fn26714(m, l0+300)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = 23912744
	l = Fn26714(m, l0+204)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 23912744
	o = Fn26714(m, l0+108)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 23912744
	q = Fn26714(m, l0+12)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		return l0
	}
a:
	return 0
}
func Fn24239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, h, o, p, q, r, s, d, t, u, v, w, x, y, z int32
	var A, B, e, f, g, i, j, b int32
	var k, l int64
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	o = *(*int32)(unsafe.Add(a, uint32(n-h)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(q-h)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if p != s {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d != t {
		b = c
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+360))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+360))
	if u != v {
		b = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	x = *(*int32)(unsafe.Add(a, uint32(l1)+368))
	if w != x {
		b = c
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+372)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+372)))
	if y != z {
		b = c
		goto a
	}
	if d <= 0 {
		b = 1
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	e = B
	f = A
	g = d - 1
b:
	k = *(*int64)(unsafe.Add(a, uint32(e)))
	l = *(*int64)(unsafe.Add(a, uint32(f)))
	i = base.B2i32(k == l)
	if k != l {
		b = i
		goto a
	}
	j = 8
	if g != 0 {
		e = e + j
		f = f + j
		g = g - 1
		goto b
	}
	b = i
a:
	return b
}
func Fn24258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, d, x, y, e, o, k, b, z, p, f, q, r, l, A, g int32
	var h, s, c, B, t, u, i, C, D, E, F, v, j, G, H, I int32
	var J, K, w, L, N, O, P int32
	_, _ = A, L
	n = int32(*(*int8)(unsafe.Add(a, uint32(l0)+17)))
	if n == 0 {
		goto b
	}
	if n < 0 {
		goto e
	}
	d = l0 + 20
	if l1 == l2 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o <= l1 {
		goto g
	}
	t = o
h:
	u = base.B2i32(l2 < t)
i:
	if u != 0 {
		goto b
	}
	i = l0 + 172
	C = Fn26630(m, i, l1, l2)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Fn26637(m, C, d)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = base.I32_div_s(F, int32(2))
	if v <= 0 {
		goto d
	}
	j = 0
j:
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = *(*int32)(unsafe.Add(a, uint32(G+j<<3)))
	I = *(*int32)(unsafe.Add(a, uint32(i)+8))
	J = *(*int32)(unsafe.Add(a, uint32(I+j<<3+4)))
	Fn24259(m, l0, H, J-1, l3)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = j + 1
	if v != w {
		j = w
		goto j
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	return base.B2i32(P <= 0)
b:
	Fn24259(m, l0, l1, l2, l3)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto d
k:
	L = Fn26597(m, l0+20, l1, l2)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	if l3 != 192 {
		goto k
	}
	return 1
f:
	x = Fn26618(m, d, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	if x == 0 {
		goto b
	}
	return 1
a:
	return 0
g:
	k = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b = k - 1
	if k < 2 {
		c = b
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+k<<2-8)))
	if z <= l1 {
		c = b
		goto c
	}
	p = int32(uint32(b) >> 1)
	if p == 0 {
		c = b
		goto c
	}
	f = p
	q = 0
	r = b
l:
	l = *(*int32)(unsafe.Add(a, uint32(e+f<<2)))
	A = base.B2i32(l1 < l)
	if l1 < l {
		goto m
	}
	g = f
n:
	if l1 < l {
		goto o
	}
	h = r
p:
	s = int32(uint32(g+h) >> 1)
	if g != s {
		f = s
		q = g
		r = h
		goto l
	}
	c = h
c:
	if c&1 != 0 {
		u = 0
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+c<<2)))
	t = B
	goto h
m:
	g = q
	goto n
o:
	h = f
	goto p
}
func Fn24299(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = 9357320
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
	ar = Fn26726(m, l0+120, K, r)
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
	ak = Fn28015(m, p, q)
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
	C = 9357320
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
	E = 9357320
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
func Fn24360(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0))) = 23930556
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
	Fn26423(m, n)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	Fn26834(m, p)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	Fn27039(m, r)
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
	Fn26438(m, w)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = 0
	y = Fn25590(m, l0+88)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = Fn26714(m, l0+24)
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
	Fn26018(m, c)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
		goto e
	}
a:
	return 0
f:
	Fn24939(m, d)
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
	t = Fn26607(m, e)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn24939(m, t)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn24496(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 23910404
	Fn23633(m, b, l1)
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
	Fn23616(m, b, 0-r, u, l4)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	D = Fn23620(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = Fn23597(m, b)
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
	Fn24173(m, l2, d, l3, h, 0, l4)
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
	Fn24494(m, l0, i, l3, l4)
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
func Fn24567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, o, g, h, i, e, d, c, p, f, q, j, r, s, t int32
	var k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if n == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = 1
	h = o << (uint(g) % 32)
	i = l2 + l1<<(uint(g)%32)
	if i < h {
		goto d
	}
	e = i
e:
	if e <= 200 {
		goto f
	}
	d = e
g:
	c = Fn25472(m, d)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if c != 0 {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	if c != 0 {
		goto j
	}
	l = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	return base.B2i32(c != 0)
c:
	return 0
d:
	e = h
	goto e
f:
	d = 200
	goto g
a:
	return 0
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l2 <= 0 {
		goto b
	}
	if l2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f < 0 {
		goto l
	}
	j = b + 12
m:
	base.MemoryCopy(m, c, j, l2)
b:
	if f < 0 {
		goto n
	}
	k = f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k | -2147483648
	goto i
l:
	j = q
	goto m
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn25474(m, r)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = t
	goto o
j:
	l = d
	goto k
}
func Fn24648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, b, i, j, k, g, l, n, o, p, q, r, f, s, h int32
	var t, u, v, w, d int32
	_ = p
	e = 0
	c = m.G0
	b = c + -64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn26583(m, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < k {
		d = e
		goto b
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23938752
	l = Fn25595(m, c+-36, l0)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	Fn22875(m, i, c+-48, 0, c+-52, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 23938752
	p = Fn25590(m, l)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < r {
		d = e
		goto b
	}
	f = Fn25472(m, 564)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto c
	}
	Fn26018(m, h)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	d = 0
b:
	m.G0 = b - -64
	return d
a:
	return 0
c:
	Fn24656(m, f, h+16)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn26018(m, u)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	d = f
	goto b
}
func Fn24708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var t, b, H, i, u, j, ac, c, n, ad, v, ae, I, J, w, af int32
	var x, o, ag, K, L, ah, N, ai, y, p, O, aj, P, ak, al, f int32
	var am, z, A, Q, B, d, R, k, l, an, e, q, ao, C, ap, S int32
	var T, D, aq, E, r, ar, U, V, as, W, at, F, s, X, au, Y int32
	var av, aw, g, ax, G, h, Z, aa, ay, az, aA, aB, ab, aC int32
	_, _, _, _ = ah, am, as, ax
	t = 0
	if l4 <= t {
		goto c
	}
	b = l2
	H = -1
	i = t
	u = t
h:
	j = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	n = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if n&17 != 0 {
		v = j
		goto d
	}
	if n&2 != 0 {
		v = l0 + 6
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	v = ad
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n < 0 {
		goto i
	}
	I = n >> 5
j:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	w = base.I32_extend16_s(J)
	if J&17 != 0 {
		x = j
		goto e
	}
	if w&2 != 0 {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = af
e:
	o = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w < o {
		goto l
	}
	K = w >> 5
m:
	L = 0
	ah = Fn26940(m, v+l1<<1, I-l1, x, K, L, c+8, c+4, c+12)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if y < L {
		goto n
	}
	p = y >> 5
o:
	if N != p {
		goto p
	}
q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = al
a:
	m.G0 = c + 16
	am = base.B2i32(i < f)
	if i < f {
		goto r
	}
	z = i
s:
	if i < f {
		goto t
	}
	A = H
u:
	Q = u + 1
	if l4 != Q {
		b = b - -64
		H = A
		i = z
		u = Q
		goto h
	}
	B = 0
	d = l3
	R = A
	k = z
v:
	l = 0
	an = m.G0
	e = an - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	q = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if q&17 != 0 {
		C = l
		goto f
	}
	if q&2 != 0 {
		C = l0 + 6
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	C = ao
f:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q < 0 {
		goto w
	}
	S = q >> 5
x:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = base.I32_extend16_s(T)
	if T&17 != 0 {
		E = l
		goto g
	}
	if D&2 != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	E = aq
g:
	r = 0
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D < r {
		goto z
	}
	U = D >> 5
A:
	V = 0
	as = Fn26940(m, C+l1<<1, S-l1, E, U, V, e+8, e+4, e+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if F < V {
		goto B
	}
	s = F >> 5
C:
	if W != s {
		goto D
	}
E:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = aw
b:
	m.G0 = e + 16
	ax = base.B2i32(k < g)
	if k < g {
		goto F
	}
	G = k
G:
	if k < g {
		goto H
	}
	h = R
I:
	Z = B + 1
	if l4 != Z {
		B = Z
		d = d - -64
		R = h
		k = G
		goto v
	}
	if h < 0 {
		goto c
	}
	if h == 13 {
		goto J
	}
	aa = h
K:
	ay = *(*int32)(unsafe.Add(a, uint32(l5)))
	az = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aB = *(*int32)(unsafe.Add(a, _consts[150]))
	if aA == aB {
		goto L
	}
	ab = h
M:
	Fn22892(m, l5, 2, ab)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto N
	}
	return l1 + G
c:
	return 0 - l1
i:
	I = ae
	goto j
k:
	x = b + 6
	goto e
l:
	K = ag
	goto m
n:
	p = ai
	goto o
p:
	if p == 0 {
		f = o
		goto a
	}
	O = p - 1
	if N != O {
		f = o
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if y&2 != 0 {
		goto O
	}
	P = aj
P:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1+P))))
	if ak != 46 {
		f = o
		goto a
	}
	goto q
O:
	P = b + 6
	goto P
r:
	z = f
	goto s
t:
	A = u
	goto u
w:
	S = ap
	goto x
y:
	E = d + 6
	goto g
z:
	U = ar
	goto A
B:
	s = at
	goto C
D:
	if s == 0 {
		g = r
		goto b
	}
	X = s - 1
	if W != X {
		g = r
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if F&2 != 0 {
		goto Q
	}
	Y = au
R:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1+Y))))
	if av != 46 {
		g = r
		goto b
	}
	goto E
Q:
	Y = d + 6
	goto R
F:
	G = g
	goto G
H:
	h = B
	goto I
J:
	aa = 6
	goto K
L:
	ab = aa
	goto M
N:
	return 0
}
func Fn24770(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, q, b, g, h, r, s, i, j, k, c, d, t, l, u, n int32
	var v, o, w, x, y, z, A, e, B, C, D, E, p int32
	_ = B
	f = 0
	q = m.G0
	b = q - 192
	m.G0 = b
	g = b + 80
	h = 96
	base.MemoryFill(m, g, f, h)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	r = Fn25613(m, l0, 8817630, g, h, b+76)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i != -124 {
		goto c
	}
	j = 0
d:
	k = 0
	if i <= k {
		goto e
	}
	c = k
f:
	if 0 < c {
		goto g
	}
	D = Fn24769(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = D
h:
	m.G0 = b + 192
	return p
a:
	return 0
c:
	j = r
	goto d
e:
	c = j
	goto f
g:
	d = Fn26705(m, b+12, b+80, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	l = Fn24765(m, d, b+188)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if l != 0 {
		e = l
		goto b
	}
	n = Fn24766(m, d)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if n != 0 {
		e = n
		goto b
	}
	o = Fn24758(m)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+48))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = z
b:
	B = Fn26714(m, d)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	p = e
	goto h
}
func Fn24943(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = Fn28009(m, n, l, d<<1)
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
func Fn24968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, i, h, d, j, e, f, k, l, g, n int32
	b = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if c == 0 {
		goto b
	}
	if c == b {
		goto b
	}
	Fn25474(m, c)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	if 33 <= l2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = b
	e = b
	f = l2 << 3
e:
	if f != 0 {
		goto f
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l2
	Fn26061(m, e, l2, 8, 17068, 0, 1, l3)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l {
		goto h
	}
i:
	return
a:
	return
d:
	h = l2 << 3
	d = Fn25472(m, h)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	if d != 0 {
		e = d
		f = h
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	return
f:
	base.MemoryCopy(m, e, l1, f)
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if g == 0 {
		goto c
	}
	if g == b {
		goto c
	}
	Fn25474(m, g)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto i
}
func Fn25262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, k, b, e, l, n, o, f, i, p, q, r, s, t, u int32
	var v, w, g, x, y, z, j, A, B, C, c int32
	h = 0
	d = l0 + 140
	k = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if h < k {
		goto d
	}
e:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+308)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+310)))
	if uint32(r) <= uint32(q) {
		goto f
	}
	Fn27071(m, d, l1, l2)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < w {
		goto g
	}
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+308)))
	A = j + 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+308)) = uint16(A)
	c = j
a:
	return c & 65535
h:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B)+1110)))
	c = C + b
	goto a
d:
	b = h
i:
	e = 0
	if b < e {
		f = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l <= b {
		f = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = *(*int32)(unsafe.Add(a, uint32(n+b<<2)))
	f = o
c:
	if f == l1 {
		goto h
	}
	i = b + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if i < p {
		b = i
		goto i
	}
	goto e
f:
	if l1 != 0 {
		goto j
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65565
	c = 0
	goto a
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m.T0[t].(func(*base.Module, int32))(m, l1)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto k
	}
b:
	return 0
g:
	g = 0
	if l1 == g {
		c = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m.T0[y].(func(*base.Module, int32))(m, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	c = g
	goto a
}
func Fn25453(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, c, p, b, i, j, d, q, r, s, t, e, k, u int32
	var l, v, n, w, o, x int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if f != 0 {
		goto b
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n != 0 {
		goto d
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o != 0 {
		goto f
	}
g:
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if 0 < g {
		goto h
	}
	l = f
i:
	Fn25474(m, l)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = 0
	goto c
h:
	h = g
	c = 0
j:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b = *(*int32)(unsafe.Add(a, uint32(p+c<<2)))
	if b != 0 {
		goto k
	}
	e = h
l:
	k = c + 1
	if k < e {
		h = e
		c = k
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = u
	goto i
k:
	i = b - 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto m
	}
n:
	Fn24939(m, i)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = t
	goto l
m:
	d = b + j<<6 + -64
o:
	q = Fn26714(m, d)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != b {
		d = d + -64
		goto o
	}
	goto n
a:
	return
d:
	Fn25474(m, n)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	goto e
f:
	Fn25474(m, o)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = 0
	goto g
}
func Fn25473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, c, d, j, k, l, n, e, o, p, f, q, r, s, t int32
	var g, b, u int32
	h = m.G0
	m.G0 = h - 32
	i = m.G0
	if i < 0 {
		goto c
	}
	c = 23951056
	if l0 == c {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[153]))
	if f != 0 {
		goto f
	}
	t = Fn28047(m, l0, l1)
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
	d = *(*int32)(unsafe.Add(a, _consts[151]))
	if d == 0 {
		n = Fn28044(m, l1)
		a = m.M
		b = n
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[152]))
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
	e = *(*int32)(unsafe.Add(a, _consts[154]))
	if e == 0 {
		Fn28045(m, l0)
		a = m.M
		b = 23951056
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[152]))
	m.T0[e].(func(*base.Module, int32, int32))(m, o, l0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	b = 23951056
	goto a
f:
	q = *(*int32)(unsafe.Add(a, _consts[152]))
	r = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, q, l0, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	b = r
	goto a
}
func Fn25719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, v, b, w, x, y, z, A, d, B, k, C, l, n, f int32
	var o, p, D, g, q, r, E, s, F, t, G, e, H, u, h, I int32
	var J, K, i int32
	j = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if l1 < v {
		i = j
	} else {
		if l1&-1024 != 55296 {
			b = *(*int32)(unsafe.Add(a, uint32(c)+32))
			w = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if uint32(l1) <= 65535 {
				x = *(*int32)(unsafe.Add(a, uint32(b)))
				y = int32(*(*uint16)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>5)&134217726))))
				e = y + l1&63
			} else {
				if uint32(l1) <= 1114111 {
					z = *(*int32)(unsafe.Add(a, uint32(b)+16))
					if z <= l1 {
						A = *(*int32)(unsafe.Add(a, uint32(b)+12))
						e = A - 2
					} else {
						d = *(*int32)(unsafe.Add(a, uint32(b)))
						B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+22)))
						if B != 0 {
							k = 128
						} else {
							k = 2040
						}
						C = int32(*(*uint16)(unsafe.Add(a, uint32(d+l1>>14<<1+k))))
						l = int32(*(*int16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>8)&62+C<<1))))
						n = l & 65535
						f = int32(uint32(l1) >> 4)
						o = f & 31
						if 0 <= l {
							p = 1
							D = int32(*(*uint16)(unsafe.Add(a, uint32(d+o<<(uint(p)%32)+n<<(uint(p)%32)))))
							t = D
						} else {
							g = 1
							q = 2
							r = d + n&32767<<(uint(g)%32) + f&24<<(uint(g)%32) + int32(uint32(o)>>(uint(q)%32))&6
							E = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
							s = f & 7 << (uint(g) % 32)
							F = int32(*(*uint16)(unsafe.Add(a, uint32(r+s)+2)))
							t = E<<(uint(s+q)%32)&196608 | F
						}
						e = t + l1&15
					}
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(b)+12))
					e = G - 1
				}
			}
			H = int32(*(*uint16)(unsafe.Add(a, uint32(w+e<<1))))
			u = H
		} else {
			u = 1
		}
		h = u & 65535
		I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+18)))
		if uint32(h) < uint32(I) {
			i = j
		} else {
			J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+26)))
			K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
			i = base.B2i32(uint32(h) < uint32(J)) & base.B2i32(uint32(K) <= uint32(h))
		}
	}
	return i
}
func Fn25793(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, d, D, V, E, W, h, i, F, n, X, o, G, p, q, Y int32
	var H, Z, I, e, r, c, j, J, s, aa, t, K, u, v, ab, L int32
	var ac, N, f, w, k, l, O, x, ad, y, P, z, A, ae, Q, af int32
	var R, g, B, b, S, ag, T, ah, U int32
	if uint32(l0-1) < 4 {
		goto d
	}
	C = 0
	d = Fn27885(m, l0, C)
	a = m.M
	if d == C {
		goto f
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if D != 67 {
		goto g
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	E = 0 - V
h:
	if E == 0 {
		goto f
	}
	W = Fn28015(m, 9014355, d)
	a = m.M
	if W != 0 {
		b = d
		goto e
	}
f:
	h = 9083303
	i = 0
	Fn27800(m)
	a = m.M
	F = Fn28014(m, h, 61)
	a = m.M
	if h == F {
		goto i
	}
	n = F - h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[155]))))
	if X != 0 {
		e = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	if o == 0 {
		e = i
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G == 0 {
		e = i
		goto a
	}
	p = G
	q = o + 4
j:
	Y = Fn28025(m, h, p, n)
	a = m.M
	if Y == 0 {
		goto k
	}
l:
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	if I != 0 {
		p = I
		q = q + 4
		goto j
	}
	e = i
a:
	r = e
m:
	if r != 0 {
		b = r
		goto e
	}
	if l0 == 5 {
		goto n
	}
	c = 9109478
o:
	j = 0
	Fn27800(m)
	a = m.M
	J = Fn28014(m, c, 61)
	a = m.M
	if c == J {
		goto p
	}
	s = J - c
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c+s))))
	if aa != 0 {
		f = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[89]))
	if t == 0 {
		f = j
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K == 0 {
		f = j
		goto b
	}
	u = K
	v = t + 4
q:
	ab = Fn28025(m, c, u, s)
	a = m.M
	if ab == 0 {
		goto r
	}
s:
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	if N != 0 {
		u = N
		v = v + 4
		goto q
	}
	f = j
b:
	w = f
t:
	if w != 0 {
		b = w
		goto e
	}
	k = 9099278
	l = 0
	Fn27800(m)
	a = m.M
	O = Fn28014(m, k, 61)
	a = m.M
	if k == O {
		goto u
	}
	x = O - k
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[156]))))
	if ad != 0 {
		g = l
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	if y == 0 {
		g = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P == 0 {
		g = l
		goto c
	}
	z = P
	A = y + 4
v:
	ae = Fn28025(m, k, z, x)
	a = m.M
	if ae == 0 {
		goto w
	}
x:
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	if R != 0 {
		z = R
		A = A + 4
		goto v
	}
	g = l
c:
	B = g
y:
	if B == 0 {
		goto d
	}
	b = B
e:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if S != 67 {
		goto z
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	T = 0 - ag
A:
	if T == 0 {
		goto d
	}
	ah = Fn28015(m, 9014355, b)
	a = m.M
	if ah != 0 {
		U = b
		goto B
	}
d:
	U = 9014349
B:
	return U
g:
	E = 67 - D
	goto h
i:
	r = 0
	goto m
C:
	e = H + 1
	goto a
k:
	H = p + n
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if Z == 61 {
		goto C
	}
	goto l
n:
	c = 9051687
	goto o
p:
	w = 0
	goto t
D:
	f = L + 1
	goto b
r:
	L = u + s
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ac == 61 {
		goto D
	}
	goto s
u:
	B = 0
	goto y
E:
	g = Q + 1
	goto c
w:
	Q = z + x
	af = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if af == 61 {
		goto E
	}
	goto x
z:
	T = 67 - S
	goto A
}
func Fn25796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	Fn26986(m, l1, base.I64_extend_i32_s(l2))
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	I = Fn26985(m, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = Fn26988(m, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = Fn26985(m, l1)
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
	t = Fn26618(m, i, q)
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
	v = Fn26982(m, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = Fn26988(m, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = Fn26985(m, l1)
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
	A = Fn26618(m, i, x)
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
	Fn26986(m, l1, base.I64_extend32_s(c))
	a = m.M
	G = m.ExcPending
	if G == 0 {
		j = E
		goto e
	}
a:
	return 0
}
func Fn25904(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn25472(m, 120)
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
	h = Fn25892(m, g, l1, l)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+712))
	*(*int32)(unsafe.Add(a, uint32(l0+o<<2+312))) = h
	return h
}
func Fn25918(m *base.Module, l0 int32, l1 int32) {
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
	Fn25918(m, l0, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn25918(m, l0, s)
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
	Fn25918(m, l0, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn25918(m, l0, H)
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
func Fn26022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, k, b, l, h, c, i, n, d, j, o, e, p, q, f, r int32
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g < l {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	c = base.I32_extend16_s(h)
	i = h & 17
	if i != 0 {
		d = g
		goto b
	}
	if c&2 != 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = n
b:
	j = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c < j {
		goto f
	}
	e = c >> 5
g:
	if e == 0 {
		goto c
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(p) < 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
a:
	m.G0 = b + 16
	return
e:
	d = l0 + 10
	goto b
c:
	if i != 0 {
		f = j
		goto d
	}
	if c&2 != 0 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = q
d:
	Fn26023(m, f, e, b+12, l2, 0, 1, l3)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto i
	}
	goto a
f:
	e = o
	goto g
h:
	f = l0 + 10
	goto d
i:
	return
}
func Fn26054(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn26068(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = Fn25473(m, c, b<<4)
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
	f = Fn25472(m, 80)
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
func Fn26114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, b, i, j, d int32
	if l1 <= 2 {
		if uint32(l0) <= 55295 {
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[157]))))
			b = l0&31 + e<<2
		} else {
			if uint32(l0) <= 65535 {
				if uint32(l0) < 56320 {
					c = 640
				} else {
					c = 0
				}
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[157]))))
				b = l0&31 + f<<2
			} else {
				if 1114111 < uint32(l0) {
					b = 6052
				} else {
					g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[158]))))
					h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+g<<1)+uint32(_consts[157]))))
					b = l0&31 + h<<2
				}
			}
		}
		i = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[157]))))
		j = *(*int32)(unsafe.Add(a, uint32(l1<<2+i<<2)+uint32(_consts[159])))
		d = j
	} else {
		d = 0
	}
	return d
}
func Fn26118(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, e, f, g, b, h int32
	if uint32(l0) <= 159 {
		return base.B2i32(l0 == 9) | base.B2i32(l0 == 32)
	}
	if uint32(l0) <= 55295 {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454)+uint32(_consts[160]))))
		b = l0&31 + d<<2
	} else {
		if uint32(l0) <= 65535 {
			if uint32(l0) < 56320 {
				c = 640
			} else {
				c = 0
			}
			e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&268435454+c)+uint32(_consts[160]))))
			b = l0&31 + e<<2
		} else {
			if 1114111 < uint32(l0) {
				b = 4756
			} else {
				f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>10)&4194302)+uint32(_consts[161]))))
				g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>4)&126+f<<1)+uint32(_consts[160]))))
				b = l0&31 + g<<2
			}
		}
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[160]))))
	return base.B2i32(h&31 == 12)
}
func Fn26153(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn25474(m, u)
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
	d = Fn25472(m, h<<2)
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
	Fn25474(m, s)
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
func Fn26387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	c = Fn26388(m, l0, l1, l4, f)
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
	i = Fn26388(m, l0, l1, l4, l5)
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
	n = Fn26388(m, l0, a+1, l4, e+8)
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
func Fn26561(m *base.Module, l0 int32) {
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
	b = 25710004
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
	B = *(*int32)(unsafe.Add(a, _consts[162]))
	if B != -1 {
		goto i
	}
j:
	c = *(*int32)(unsafe.Add(a, _consts[163]))
	Fn26557(m, c)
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
	G = 25711912
	H = *(*int32)(unsafe.Add(a, _consts[138]))
	if H != G {
		goto m
	}
n:
	I = *(*int32)(unsafe.Add(a, _consts[139]))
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
	Fn26557(m, k)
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
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 18065
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	Fn26553(m, d+8)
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
	E = 25709920
	F = *(*int32)(unsafe.Add(a, _consts[164]))
	*(*int32)(unsafe.Add(a, _consts[164])) = b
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
	Fn27835(m)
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
	x = 25711912
	if h == 25711984 {
		i = v
		j = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h-4))) = w
	i = v
	j = x
	goto a
s:
	*(*int32)(unsafe.Add(a, _consts[140])) = c + 16
	goto t
q:
	z = i
	goto r
}
func Fn26668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, c, d, j, k, l, n, o, p int32
	var q int64
	_ = o
	e = m.G0
	b = e - 112
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < f {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if g|h != 0 {
		goto d
	}
	i = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+52)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 24309316
	c = b + 28
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 18104
	q = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn26677(m, l0, c, l4, b+48, l3, b+8, d, l5)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < k {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l != 0 {
		goto e
	}
	Fn26671(m, l0, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = Fn26714(m, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	m.G0 = b + 112
	return l0
d:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 30
	goto b
a:
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 65538
	goto c
}
func Fn26678(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = Fn26654(m, l0, l1&-3, b+31, b+24)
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
	f = Fn26654(m, l0, l1&-7, b+31, b+24)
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
func Fn26727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.M
	var l, B, d, c, n, o, e, p, q, r, a, C, s, f, g, t int32
	var D, u, v, w, h, i, j, E, F, x, y, z, A, k int32
	l = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if l&1 != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	d = base.I32_extend16_s(l)
	if d < 0 {
		goto d
	}
	c = d >> 5
e:
	if l1 < c {
		goto f
	}
	n = c
g:
	o = 0
	if o <= l1 {
		goto h
	}
	e = o
i:
	p = c - e
	if l2 < p {
		goto j
	}
	q = p
k:
	r = 0
	if r <= l2 {
		goto l
	}
	a = r
m:
	if l3 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	s = l4 << 1
	f = l3 + s
	if l5 < 0 {
		goto o
	}
	u = l5
p:
	if u != a {
		goto q
	}
	v = 1
	if a == 0 {
		k = v
		goto a
	}
	if d&2 != 0 {
		goto r
	}
	w = C
s:
	h = e<<1 + w
	if h == f {
		k = v
		goto a
	}
	if 0 < a {
		goto t
	}
b:
	A = 0
u:
	k = base.B2i32(A == 0)
a:
	return k
c:
	return 0
d:
	c = B
	goto e
f:
	n = l1
	goto g
h:
	e = n
	goto i
j:
	q = l2
	goto k
l:
	a = q
	goto m
n:
	return base.B2i32(a == 0)
o:
	g = 0
v:
	t = g + 2
	D = int32(*(*uint16)(unsafe.Add(b, uint32(f+s+g))))
	if D != 0 {
		g = t
		goto v
	}
	u = (t - 2) >> 1
	goto p
q:
	return 0
r:
	w = l0 + 6
	goto s
t:
	i = h
	j = f
w:
	E = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	F = int32(*(*uint16)(unsafe.Add(b, uint32(j))))
	x = E - F
	if x != 0 {
		A = x
		goto u
	}
	y = 2
	z = i + y
	if uint32(z) < uint32(h+a<<1) {
		i = z
		j = j + y
		goto w
	}
	goto b
	goto b
}
func Fn26731(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var k, d, e, l, f, g, a, h, i, j, b int32
	k = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	d = int32(*(*int16)(unsafe.Add(c, uint32(l0)+4)))
	if d < 0 {
		goto b
	}
	e = d >> 5
c:
	if uint32(e) <= uint32(l1) {
		b = 65535
		goto a
	}
	l = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	if d&2 != 0 {
		goto d
	}
	f = l
e:
	g = f + l1<<1
	a = int32(*(*uint16)(unsafe.Add(c, uint32(g))))
	if a&63488 != 55296 {
		b = a
		goto a
	}
	if a&1024 == 0 {
		goto f
	}
	if l1 <= 0 {
		b = a
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(c, uint32(g-2))))
	if j&64512 != 55296 {
		b = a
		goto a
	}
	b = a + j<<10 - 56613888
a:
	return b
b:
	e = k
	goto c
d:
	f = l0 + 6
	goto e
f:
	h = l1 + 1
	if h == e {
		b = a
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(c, uint32(f+h<<1))))
	if i&64512 != 56320 {
		b = a
		goto a
	}
	return a<<10 + i - 56613888
}
func Fn26805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var b, c, a int32
	if l1 < 8706 {
		a = 0
		goto a
	}
	b = 1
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
func Fn26819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, d, g, h, i, b, c, e int32
	if uint32(l1) <= 55295 {
		f = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454)+uint32(_consts[160]))))
		b = l1&31 + f<<2
	} else {
		if uint32(l1) <= 65535 {
			if uint32(l1) < 56320 {
				d = 640
			} else {
				d = 0
			}
			g = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&268435454+d)+uint32(_consts[160]))))
			b = l1&31 + g<<2
		} else {
			if 1114111 < uint32(l1) {
				b = 4756
			} else {
				h = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>10)&4194302)+uint32(_consts[161]))))
				i = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l1)>>4)&126+h<<1)+uint32(_consts[160]))))
				b = l1&31 + i<<2
			}
		}
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b<<1)+uint32(_consts[160]))))
	if uint32(c) < 64 {
		return 0
	}
	if uint32(c) < 704 {
		return 1
	}
	if uint32(c) < 1344 {
		e = 2
	} else {
		e = 3
	}
	return e
}
func Fn27031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, h, A, d, e, i, B, q, j, r, b, s, f, C, t int32
	var u, c, v, g, D, k, l, E, w, F, n, G, x, y, z int32
	o = 0
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	h = base.I32_extend16_s(p)
	if p&17 != 0 {
		d = o
		goto b
	}
	if h&2 != 0 {
		d = l0 + 6
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = A
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = d + e<<1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h < 0 {
		goto c
	}
	q = h >> 5
d:
	j = q - e
	if j <= 0 {
		c = i
		goto a
	}
	r = 1
	b = i
	s = j + r
e:
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if 256 <= uint32(f) {
		goto f
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))))
	if C&4 == 0 {
		c = b
		goto a
	}
g:
	t = 1
	u = s - t
	if t < u {
		b = b + 2
		s = u
		goto e
	}
	c = i + j<<(uint(r)%32)
a:
	v = c - d
	g = v >> 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if k < 0 {
		goto h
	}
	l = k >> 5
i:
	if l != g {
		goto j
	}
	y = o
	z = e
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	return y
c:
	q = B
	goto d
f:
	if uint32((f-8234)&65535) < 65508 {
		c = b
		goto a
	}
	if 24 <= uint32((f-8208)&65535) {
		goto g
	}
	c = b
	goto a
h:
	l = D
	goto i
j:
	if uint32(g) < uint32(l) {
		goto l
	}
	n = 65535
m:
	G = base.B2i32(n == l2)
	if n == l2 {
		goto n
	}
	x = e
o:
	y = G
	z = x
	goto k
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k&2 != 0 {
		goto p
	}
	w = E
q:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(w+v))))
	n = F
	goto m
p:
	w = l0 + 6
	goto q
n:
	x = g + 1
	goto o
}
func Fn27032(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, r, e, f, l, g, b, h, n, s, o, p, t, i, j int32
	var q, k int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if e < d {
		goto b
	}
	f = e >> 5
c:
	if base.B2i32(f <= c)|base.B2i32(uint32(f) <= uint32(c)) != 0 {
		k = d
		goto a
	}
	l = 1
	g = c << (uint(l) % 32)
	b = c + l
	h = d
	n = e
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n&2 != 0 {
		goto e
	}
	o = s
f:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o+g))))
	if 9 < uint32((p-48)&65535) {
		k = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = int32(*(*int16)(unsafe.Add(a, uint32(l0)+4)))
	if i < 0 {
		goto g
	}
	j = i >> 5
h:
	q = h*10 + p - 48
	if base.B2i32(b < j)&base.B2i32(uint32(b) < uint32(j)) != 0 {
		g = g + 2
		b = b + 1
		h = q
		n = i
		goto d
	}
	k = q
a:
	return k
b:
	f = r
	goto c
e:
	o = l0 + 6
	goto f
g:
	j = t
	goto h
}
func Fn27072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, e, b, f, g, p, i, c, q, h, r, d, s, t, j, k int32
	var l, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o <= 0 {
		goto d
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.T0[s].(func(*base.Module, int32))(m, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l+k<<2))) = l1
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j
	l = h
	n = j + 1
	goto c
d:
	e = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b < -1 {
		d = e
		goto a
	}
	f = b + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b < g {
		goto g
	}
	if 1073741823 < g {
		d = e
		goto a
	}
	i = g << 1
	if f < i {
		goto h
	}
	c = f
i:
	if 536870911 < uint32(c) {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = Fn25473(m, q, c<<2)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	if h != 0 {
		goto f
	}
	d = 7
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	goto e
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = b
	l = p
	n = f
	goto c
h:
	c = i
	goto i
b:
	return
}
func Fn27167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var c, i, e, j, k, l, n, o, p, q, r, f, d, s, t, g int32
	var h, u, b int32
	c = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	j = Fn27165(m, l0)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	if j == 0 {
		b = c
		goto b
	}
	l = Fn27152(m, l0, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if l == 0 {
		b = c
		goto b
	}
	if l1 == 0 {
		goto c
	}
	if 65536 <= uint32(l2) {
		goto d
	}
	q = Fn27156(m, l0, l1, 9357320, l2, l3, l4, l5, l6)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		b = c
		goto b
	}
	f = 0
e:
	d = Fn27163(m, l0)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	Fn27143(m, f)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if int32(1)<<(uint(g)%32)&280 != 0 {
		goto g
	}
	h = 0
h:
	if h != 0 {
		b = d
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	if u != 1 {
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
	Fn27228(m, l0, 8599291, 0)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	b = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65535
	Fn27228(m, l0, 8959486, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = c
	goto b
f:
	b = f
	goto b
g:
	h = base.B2i32(uint32(g) <= 8)
	goto h
}
func Fn27169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, j, e, k, l, n, o, p, q, g, r, s, f, d, t, u int32
	var h, i, v, b int32
	c = 0
	j = m.G0
	e = j - 16
	m.G0 = e
	k = Fn27165(m, l0)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k == 0 {
		b = c
		goto b
	}
	n = Fn27152(m, l0, 1)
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
	r = Fn27156(m, l0, g, l1, l2, g, l3, l4, l5)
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
	d = Fn27163(m, l0)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if d == 0 {
		goto f
	}
	Fn27143(m, f)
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
	Fn27228(m, l0, 8599324, 0)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	b = c
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = 65535
	Fn27228(m, l0, 8959486, e)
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
func Fn27258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = Fn28047(m, E, i)
	a = m.M
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w != 24332176 {
		goto i
	}
j:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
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
	b = Fn27375(m, B+e, k, l1, l2)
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
	if l != 24332176 {
		goto q
	}
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	return 1
q:
	Fn28045(m, l)
	a = m.M
	goto r
o:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D + b
	return 1
p:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 24332176 {
		goto s
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	return 1
s:
	Fn28045(m, n)
	a = m.M
	goto t
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 24332176 {
		goto u
	}
v:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = 24332176
	y = q
	goto k
u:
	Fn28045(m, p)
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
	Fn28045(m, w)
	a = m.M
	goto j
}
func Fn27263(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, f, l, b, i, n, o, j, p, g, q, h, e, k, r, c int32
	d = 0
	f = Fn12060(m)
	a = m.M
	l = m.G0
	b = l - 1088
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = d
	i = Fn12063(m, f, b+1060, b+32, 1024, b+1056)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	if i != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	if j == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		c = d
		goto a
	}
	q = Fn28022(m, g)
	a = m.M
	h = q + 1
	e = Fn28044(m, h)
	a = m.M
	if e == 0 {
		goto c
	}
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, e, g, h)
c:
	if l0 == 0 {
		c = e
		goto a
	}
	if e != 0 {
		c = e
		goto a
	}
	k = 0
	Fn27233(m, l0, 8397351, k)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	c = k
a:
	m.G0 = b + 1088
	return c
b:
	return 0
d:
	*(*int32)(unsafe.Add(a, _consts[6])) = i
	if l0 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	Fn27233(m, l0, 8702410, b+16)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	c = d
	goto a
e:
	if l0 == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	Fn27233(m, l0, 8440376, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	c = d
	goto a
}
func Fn27321(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, g, h, j, d, k, l, e, i, n, c, a int32
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	switch f - 142 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	e = -1
	i = base.I32_extend8_s(f)
	if 0 <= i {
		goto e
	}
	if l1 < 2 {
		a = e
		goto a
	}
	if 93 < uint32((i+95)&255) {
		a = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if 93 < uint32((n+95)&255) {
		a = e
		goto a
	}
	c = 2
b:
	a = c
a:
	return a
d:
	d = -1
	if l1 < 3 {
		a = d
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if 93 < uint32((k+95)&255) {
		a = d
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if 94 <= uint32((l+95)&255) {
		a = d
		goto a
	}
	c = 3
	goto b
c:
	g = 2
	h = -1
	if l1 < g {
		a = h
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if 193 <= uint32((j+32)&255) {
		c = g
		goto b
	}
	a = h
	goto a
e:
	c = 1
	goto b
}
func Fn27367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, c, h, i, j, k, e, l, n, o, f, a, d int32
	g = m.G0
	c = g - 16
	m.G0 = c
	if l0 == 0 {
		d = -1
		goto d
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	switch h {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	default:
	}
a:
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = Fn15780(m, i, l1, c+12)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	if 0 < j {
		d = 0
		goto d
	}
	e = Fn15016(m)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	if e != 0 {
		goto k
	}
	f = 0
l:
	*(*int32)(unsafe.Add(b, uint32(l0)+12)) = f
	a = 2
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = a
	d = -1
d:
	m.G0 = c + 16
	return d
j:
	if 64 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
i:
	if 48 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
h:
	if 32 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
g:
	if 28 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
f:
	if 20 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
e:
	if 16 <= uint32(l2) {
		goto a
	}
	a = 1
	goto b
c:
	return 0
k:
	n = Fn15021(m, e)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	f = n
	goto l
}
func Fn27443(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var p, Z, b, aa, q, r, h, x, y, ab, z, i, A, B, C, c int32
	var s, D, j, f, ac, k, ad, ae, E, F, af, ag, ah, G, H, ai int32
	var aj, ak, I, J, al, am, an, t, u, l, v, K, ao, ap, aq, w int32
	var L, ar, N, O, as, d, at, P, Q, R, S, T, au, n, U, av int32
	var aw, V, ax, ay, W, X, az, aA, aB, g, e, aC, o, aD, aE, aF int32
	var Y int32
	p = 0
	Z = m.G0
	b = Z - 256
	m.G0 = b
	base.MemoryFill(m, b, p, int32(200))
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 64
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 309237645312
	q = base.I32_wrap_i64(l2)
	if q != 0 {
		goto b
	}
c:
	as = m.G0
	d = as - 16
	m.G0 = d
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b+236))))
	if at != 0 {
		goto d
	}
	P = b + 224
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = b + 228
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if Q == S {
		goto e
	}
	n = Q
	U = S
f:
	if U-1 == n {
		goto g
	}
	aw = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aw)
	V = 1
	Fn27436(m, b, d+15, n, V)
	a = m.M
	ax = 128
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(b+228)))
	W = ay - V
h:
	Fn27436(m, b, d+15, W, 1)
	a = m.M
	Fn27435(m, b)
	a = m.M
i:
	X = 0
	az = *(*int32)(unsafe.Add(a, uint32(b+232)))
	Fn27437(m, b, l0, X, az)
	a = m.M
	aA = 1
	*(*uint8)(unsafe.Add(a, uint32(b+236))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b+224))) = X
	m.G0 = d + 16
	aB = m.G0
	g = aB - 16
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	e = 0
j:
	aC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(aC+e))) = uint8(o)
	aD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aD+e+1))) = uint8(o)
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aE+e+2))) = uint8(o)
	aF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*uint8)(unsafe.Add(a, uint32(aF+e+3))) = uint8(o)
	Y = e + 4
	if 256 != Y {
		e = Y
		goto j
	}
	m.G0 = b + 256
	return
b:
	r = p
	h = p
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if x == r {
		goto l
	}
	z = x
	i = r
m:
	A = l1 + h
	B = z - i
	C = q - h
	if uint32(B) < uint32(C) {
		goto n
	}
	c = C
o:
	s = 0
	if c == s {
		goto a
	}
	D = c & 3
	if 4 <= uint32(c) {
		goto p
	}
	u = s
q:
	l = b + (i + u)
	v = A + u
	K = D
r:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	aq = ao ^ ap
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aq)
	w = 1
	L = K - w
	if L != 0 {
		l = l + w
		v = v + w
		K = L
		goto r
	}
a:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+224))
	N = ar + c
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = N
	O = c + h
	if uint32(O) < uint32(q) {
		r = N
		h = O
		goto k
	}
	goto c
l:
	Fn27435(m, b)
	a = m.M
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = y
	ab = *(*int32)(unsafe.Add(a, uint32(b)+228))
	z = ab
	i = y
	goto m
n:
	c = B
	goto o
p:
	j = s
s:
	f = j + (b + i)
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = A + j
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	ae = ac ^ ad
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ae)
	E = 1
	F = f + E
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k+E))))
	ah = af ^ ag
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(ah)
	G = 2
	H = f + G
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(k+G))))
	ak = ai ^ aj
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ak)
	I = 3
	J = f + I
	al = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k+I))))
	an = al ^ am
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(an)
	t = j + 4
	if c&-4 != t {
		j = t
		goto s
	}
	if D == 0 {
		goto a
	}
	u = t
	goto q
d:
	Fn27435(m, b)
	a = m.M
	goto i
e:
	Fn27435(m, b)
	a = m.M
	T = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = T
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	n = T
	U = au
	goto f
g:
	av = 134
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(av)
	W = n
	goto h
}
func Fn27474(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = base.I32_wrap_i64(l1)
	if b != 0 {
		base.MemoryFill(m, l0, int32(0), b)
	} else {
	}
	if 4294967296 <= uint64(l1) {
		*(*int32)(unsafe.Add(a, _consts[6])) = 22
		return -1
	}
	if uint64(l1) <= 15 {
		*(*int32)(unsafe.Add(a, _consts[6])) = 28
		return -1
	}
	if base.B2i32(uint32(l6) < 2147483649)&base.B2i32(uint64(l3|l5) <= 4294967295) == 0 {
		*(*int32)(unsafe.Add(a, _consts[6])) = 22
		return -1
	}
	if base.B2i32(8191 < uint32(l6))&base.B2i32(l5 != 0) == 0 {
		*(*int32)(unsafe.Add(a, _consts[6])) = 28
		return -1
	}
	if l0 == l2 {
		*(*int32)(unsafe.Add(a, _consts[6])) = 28
		return -1
	}
	c = 0
	e = Fn27472(m, base.I32_wrap_i64(l5), int32(uint32(l6)>>10), 1, l2, base.I32_wrap_i64(l3), l4, 16, l0, b, c, c, 2)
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
func Fn27477(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var s, t, j, b, k, d, u, l, v, w, f, g, x, y, I, n int32
	var J, z, A, B, o, c, p, e, C, q, D, E, h, i, F, G int32
	var K, r, L, H int32
	s = 9273883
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
	A = 9273855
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	return -1
f:
	x = s
	y = 0
	goto h
i:
	if 4294967296 <= uint64(l2) {
		goto n
	}
	n = Fn27473(m, l0, l1, base.I32_wrap_i64(l2), 2)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
d:
	z = -1
o:
	return z
n:
	*(*int32)(unsafe.Add(a, _consts[6])) = 22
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
	r = Fn27473(m, l0, l1, base.I32_wrap_i64(l2), 1)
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
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
e:
	H = -1
q:
	return H
p:
	*(*int32)(unsafe.Add(a, _consts[6])) = 22
	goto e
}
func Fn27601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, e, I, f, t, J, u, v, h, d, K, i, b, w, L, N int32
	var x, j, y, O, P, Q, z, R, S, A, k, T, U, B, V, W int32
	var l, X, c, C, n, D, Y, Z, g int32
	var o, E, p, aa, q, F, ab, r, s, ac, ad, G int64
	H = l0
	e = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	t = Fn27738(m, l1, f+12, 64, e)
	a = m.M
	if t == e {
		g = e
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = J + 5
	if 65536 <= uint32(u) {
		goto j
	}
	v = 0
	o = base.I64_extend_i32_u(u)
	if 4294967295 < uint64(o) {
		i = v
		goto b
	}
	h = Fn28044(m, base.I32_wrap_i64(o))
	a = m.M
	if h == 0 {
		i = v
		goto b
	}
	d = Fn28044(m, 24)
	a = m.M
	if d != 0 {
		goto k
	}
	Fn28045(m, h)
	a = m.M
	b = 0
l:
	if b == 0 {
		goto m
	}
	w = 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if L != w {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	p = E + 1
	if p == 0 {
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(p) <= uint64(aa) {
		goto n
	}
c:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(N)
d:
	j = 0
	y = Fn13342(m, j, j, j)
	a = m.M
	if l1 != 0 {
		goto o
	}
	z = y
p:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if R != 1 {
		goto e
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 18446744073709551611 < uint64(q) {
		goto e
	}
	F = q + 4
	ab = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(F) <= uint64(ab) {
		goto q
	}
e:
	S = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
f:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if T != 1 {
		goto g
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	s = r + base.I64_extend_i32_u(k)
	if uint64(s) < uint64(r) {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if uint64(s) <= uint64(ac) {
		goto r
	}
g:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(U)
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V == 0 {
		goto s
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if W == 1 {
		goto t
	}
	G = 0
u:
	l = base.I32_wrap_i64(G) & 65535
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = Fn28044(m, 16)
	a = m.M
	if c == 0 {
		goto v
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 768
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	if l != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
x:
	n = c
i:
	D = n
y:
	if b != 0 {
		goto z
	}
A:
	g = D
a:
	m.G0 = f + 16
	return g
j:
	if l2 != 0 {
		goto B
	}
C:
	g = e
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 18
	goto C
b:
	b = i
	goto l
k:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(int32(1))
	i = d
	goto b
m:
	if l2 != 0 {
		goto D
	}
E:
	g = e
	goto a
D:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 14
	goto E
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*uint8)(unsafe.Add(a, uint32(x+base.I32_wrap_i64(E)))) = uint8(w)
	goto d
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	Q = Fn13342(m, y, O, P)
	a = m.M
	z = Q
	goto p
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if A == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(A+base.I32_wrap_i64(q)))) = z
	goto f
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	if k != 0 {
		goto F
	}
G:
	goto h
F:
	base.MemoryCopy(m, B+base.I32_wrap_i64(r), t, k)
	goto G
s:
	if l2 != 0 {
		goto H
	}
I:
	D = e
	goto y
H:
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = 20
	goto I
t:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	G = ad
	goto u
v:
	n = 0
	goto i
w:
	C = Fn27659(m, X, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	if C != 0 {
		goto x
	}
	Fn28045(m, c)
	a = m.M
	n = 0
	goto i
z:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if Y == 1 {
		goto J
	}
K:
	Fn28045(m, b)
	a = m.M
	goto A
J:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn28045(m, Z)
	a = m.M
	goto K
}
func Fn27718(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	a := m.M
	var i, d, b, e, j, f, g, k, l, n, c int64
	var o, p, h, q, r, s, t, u int32
	i = -1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if o != 0 {
		c = i
		goto a
	}
	if l2 < 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
b:
	h = l0 + 12
	if h != 0 {
		goto d
	}
e:
	return -1
a:
	return c
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+53)))
	if q != 0 {
		c = i
		goto a
	}
	d = 0
	if l2 == d {
		c = d
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
	if r&1 != 0 {
		c = d
		goto a
	}
	b = d
f:
	e = Fn27676(m, l0, l1+base.I32_wrap_i64(b), l2-b, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto g
	}
	if e < 0 {
		goto h
	}
	if e != 0 {
		goto i
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+52)) = uint8(u)
	g = b
j:
	k = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	l = k + g
	if uint64(l) < uint64(k) {
		goto k
	}
	n = l
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = n
	c = g
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = 18
	goto e
g:
	return 0
h:
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+53)) = uint8(t)
	if b == 0 {
		goto m
	}
	j = b
n:
	return j
m:
	j = -1
	goto n
i:
	f = b + e
	if uint64(l2) <= uint64(f) {
		g = f
		goto j
	}
	b = f
	goto f
k:
	n = -1
	goto l
}
func Fn27733(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn27825(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, K, g, L, h, N, O, i, P, c, x, Q, y, R, S, T int32
	var z, A, U, B, V, n, W, b, o, p, an, ao, q, X, j, d int32
	var C, Y, Z, D, e, E, k, aa, F, ab, ac, r, s, ad, ae, ap int32
	var af, aq, ag, t, ar, f, l, ah, ai, u, aj, G, as, ak, H, v int32
	var I, al, am, w int32
	J = 0
	if l0&3 == 0 {
		c = l0
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K == 0 {
		goto j
	}
	if K != 61 {
		goto k
	}
	o = l0
f:
	if l0 != o {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, _consts[6])) = 28
	return -1
n:
	ao = *(*int32)(unsafe.Add(a, _consts[89]))
	if ao == -1 {
		goto o
	}
p:
	q = *(*int32)(unsafe.Add(a, _consts[89]))
	if q == 0 {
		w = J
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X == 0 {
		w = J
		goto c
	}
	j = q
	d = X
	C = q
q:
	if p == 0 {
		goto r
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y == 0 {
		goto s
	}
	Z = 1
	D = l0 + Z
	e = d
	E = p - Z
	k = Y
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k != aa {
		r = e
		s = k
		goto d
	}
	if aa == 0 {
		r = e
		s = k
		goto d
	}
	if E == 0 {
		r = e
		s = k
		goto d
	}
	F = 1
	ab = e + F
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ac != 0 {
		D = D + F
		e = ab
		E = E - F
		k = ac
		goto t
	}
	r = ab
	s = 0
d:
	ad = r
	ae = s
u:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = ae - ap
v:
	if af != 0 {
		goto g
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if aq != 61 {
		goto g
	}
	ag = 0
	t = *(*int32)(unsafe.Add(a, _consts[166]))
	if t != 0 {
		goto w
	}
	G = ag
x:
	if G == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, _consts[167]))
	ak = t << 2
	H = Fn28047(m, as, ak+4)
	a = m.M
	if H == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[167])) = H
	*(*int32)(unsafe.Add(a, _consts[166])) = t + 1
	*(*int32)(unsafe.Add(a, uint32(H+ak))) = G
e:
	v = j
y:
	I = C + 4
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if al != 0 {
		j = v
		d = al
		C = I
		goto q
	}
	am = 0
	if v == I {
		w = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = am
c:
	return w
a:
	o = b
	goto f
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = -2139062144
	if (16843008-x|x)&Q != Q {
		B = c
		goto h
	}
	y = c
	R = x
z:
	S = R ^ 1027423549
	T = -2139062144
	if (16843008-S|S)&T != T {
		B = y
		goto h
	}
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	U = -2139062144
	if (16843008-A|A)&U == U {
		y = z
		R = A
		goto z
	}
	B = z
h:
	V = B - 1
A:
	n = V + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W == 0 {
		b = n
		goto a
	}
	if W != 61 {
		V = n
		goto A
	}
	b = n
	goto a
k:
	g = l0 + 1
	if g&3 == 0 {
		goto B
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L == 0 {
		b = g
		goto a
	}
	if L == 61 {
		b = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		goto C
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 0 {
		b = h
		goto a
	}
	if N == 61 {
		b = h
		goto a
	}
	O = 3
	i = l0 + O
	if i&O == 0 {
		goto D
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P == 0 {
		b = i
		goto a
	}
	if P == 61 {
		b = i
		goto a
	}
	c = l0 + 4
	goto b
j:
	o = l0
	goto f
B:
	c = g
	goto b
C:
	c = h
	goto b
D:
	c = i
	goto b
l:
	p = o - l0
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	if an == 0 {
		goto n
	}
	goto m
o:
	Fn27801(m)
	a = m.M
	goto p
g:
	if j != C {
		goto E
	}
F:
	v = j + 4
	goto y
r:
	af = 0
	goto v
s:
	ad = d
	ae = 0
	goto u
w:
	ar = *(*int32)(unsafe.Add(a, _consts[167]))
	f = ag
	l = ar
	ah = t
G:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == ai {
		goto H
	}
	if ai != 0 {
		u = f
		goto i
	}
	if f == 0 {
		u = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	u = 0
i:
	aj = ah - 1
	if aj != 0 {
		f = u
		l = l + 4
		ah = aj
		goto G
	}
	G = u
	goto x
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	Fn28045(m, d)
	a = m.M
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	goto F
}
func Fn28017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, n, S, e, y, z, T, f, A, g, B, C, h, D, d int32
	var o, E, p, F, G, H, q, r, I, s, J, i, K, c, j, t int32
	var u, L, U, N, O, P, v, w, V, x, Q, k int32
	var l int64
	R = m.G0
	b = R - 32
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n != 0 {
		goto f
	}
g:
	e = base.I32_extend8_s(n)
	y = e & 255
	if y != 0 {
		goto h
	}
	T = Fn28022(m, l0)
	a = m.M
	j = T + l0
c:
	k = j
d:
	m.G0 = b + 32
	return k - l0
i:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	t = l1 + 1
	u = n
j:
	L = b + int32(uint32(u)>>3)&28
	U = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(U) | int64(N<<(uint(u)%32)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		t = t + N
		u = O
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P == 0 {
		k = l0
		goto d
	}
	v = l0
	w = P
k:
	V = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>3)&28)))
	if int32(uint32(V)>>(uint(w)%32))&1 != 0 {
		k = v
		goto d
	}
	x = v + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Q != 0 {
		v = x
		w = Q
		goto k
	}
	k = x
	goto d
f:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if S != 0 {
		goto i
	}
	goto g
a:
	j = c
	goto c
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	E = -2139062144
	if (16843008-o|o)&E != E {
		s = d
		goto e
	}
	p = d
	F = o
l:
	G = F ^ y*16843009
	H = -2139062144
	if (16843008-G|G)&H != H {
		s = p
		goto e
	}
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	I = -2139062144
	if (16843008-r|r)&I == I {
		p = q
		F = r
		goto l
	}
	s = q
e:
	J = s - 1
m:
	i = J + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		c = i
		goto a
	}
	if K != e&255 {
		J = i
		goto m
	}
	c = i
	goto a
n:
	f = l0 + 1
	if f&3 == 0 {
		goto o
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		c = f
		goto a
	}
	if A == e&255 {
		c = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		goto p
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B == 0 {
		c = g
		goto a
	}
	if B == e&255 {
		c = g
		goto a
	}
	C = 3
	h = l0 + C
	if h&C == 0 {
		goto q
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 0 {
		c = h
		goto a
	}
	if D == e&255 {
		c = h
		goto a
	}
	d = l0 + 4
	goto b
h:
	if l0&3 == 0 {
		d = l0
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z == 0 {
		goto r
	}
	if z != e&255 {
		goto n
	}
	j = l0
	goto c
r:
	j = l0
	goto c
o:
	d = f
	goto b
p:
	d = g
	goto b
q:
	d = h
	goto b
}
